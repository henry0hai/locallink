package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"locallink/internal/config"
	"locallink/internal/discovery"
	"locallink/internal/storage"

	"github.com/skip2/go-qrcode"
)

// Server represents the HTTP server
type Server struct {
	config    *config.Config
	storage   *storage.Manager
	discovery *discovery.Service
	server    *http.Server
}

// UploadResponse represents the response for upload operations
type UploadResponse struct {
	ID           string `json:"id"`
	UploadOffset int64  `json:"upload_offset"`
	Size         int64  `json:"size"`
}

// FileListResponse represents the response for file listing
type FileListResponse struct {
	Files []*storage.FileInfo `json:"files"`
}

// PeerListResponse represents the response for peer listing
type PeerListResponse struct {
	Peers []*discovery.Peer `json:"peers"`
}

// New creates a new HTTP server
func New(cfg *config.Config, storageManager *storage.Manager, discoveryService *discovery.Service) *Server {
	return &Server{
		config:    cfg,
		storage:   storageManager,
		discovery: discoveryService,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Add auth middleware wrapper
	authMux := &authHandler{mux: mux, token: s.config.AuthToken}

	// Static web UI
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/qr", s.handleQR)

	// Discovery endpoint (no auth required for discovery)
	mux.HandleFunc("/api/discover", s.handleDiscover)

	// API endpoints
	mux.HandleFunc("/api/info", s.handleServerInfo)
	mux.HandleFunc("/api/upload", s.handleUploadCreate)
	mux.HandleFunc("/api/upload/", s.handleUploadPatch) // Will handle /api/upload/{id}
	mux.HandleFunc("/api/files", s.handleFileList)
	mux.HandleFunc("/api/files/", s.handleFileDownload) // Will handle /api/files/{id}
	mux.HandleFunc("/api/peers", s.handlePeerList)

	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.config.Port),
		Handler: authMux,
	}

	log.Printf("HTTP server starting on port %d", s.config.Port)
	return s.server.ListenAndServe()
}

// authHandler wraps the mux with authentication
type authHandler struct {
	mux   *http.ServeMux
	token string
}

func (a *authHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Skip auth for discovery endpoint and QR code
	if r.URL.Path == "/api/discover" || r.URL.Path == "/qr" {
		a.mux.ServeHTTP(w, r)
		return
	}

	// Check auth token for all other requests
	token := r.Header.Get("Authorization")
	if token == "" {
		token = r.URL.Query().Get("token")
	}

	if token != a.token {
		// For the root path, show a simple auth form instead of just unauthorized
		if r.URL.Path == "/" {
			a.serveAuthForm(w, r)
			return
		}
		http.Error(w, "Unauthorized - Invalid or missing token", http.StatusUnauthorized)
		return
	}

	a.mux.ServeHTTP(w, r)
}

func (a *authHandler) serveAuthForm(w http.ResponseWriter, r *http.Request) {
	// Read the auth HTML template file
	authPath := filepath.Join("web", "auth.html")
	htmlBytes, err := os.ReadFile(authPath)
	if err != nil {
		// Fallback to simple inline form
		html := `<!DOCTYPE html>
<html>
<head>
    <title>LocalLink - Authentication Required</title>
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body>
    <div style="text-align: center; margin-top: 100px;">
        <h1>LocalLink - Authentication Required</h1>
        <form onsubmit="window.location.href='/?token='+document.getElementById('t').value; return false;">
            <input type="text" id="t" placeholder="Enter access token" required>
            <button type="submit">Access LocalLink</button>
        </form>
    </div>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write(htmlBytes)
}

// Stop stops the HTTP server
func (s *Server) Stop(ctx context.Context) error {
	if s.server != nil {
		return s.server.Shutdown(ctx)
	}
	return nil
}

// authMiddleware validates the auth token
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip auth for root path (web UI)
		if r.URL.Path == "/" || r.URL.Path == "/qr" {
			next.ServeHTTP(w, r)
			return
		}

		// Check auth token
		token := r.Header.Get("Authorization")
		if token == "" {
			token = r.URL.Query().Get("token")
		}

		if token != s.config.AuthToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// handleIndex serves the main web UI
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Read the HTML template file
	htmlPath := filepath.Join("web", "index.html")
	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		// Fallback to embedded template
		s.handleIndexFallback(w, r)
		return
	}

	// Get local IP for template
	localIP := getLocalIP()

	// Replace template variables
	html := string(htmlBytes)
	html = strings.ReplaceAll(html, "{{.ServiceName}}", s.config.ServiceName)
	html = strings.ReplaceAll(html, "{{.AuthToken}}", s.config.AuthToken)
	html = strings.ReplaceAll(html, "{{.Port}}", strconv.Itoa(s.config.Port))
	html = strings.ReplaceAll(html, "{{.LocalIP}}", localIP)

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func (s *Server) handleIndexFallback(w http.ResponseWriter, r *http.Request) {
	localIP := getLocalIP()

	// Try to read the fallback HTML template file
	fallbackPath := filepath.Join("web", "fallback.html")
	htmlBytes, err := os.ReadFile(fallbackPath)
	if err != nil {
		// Ultimate fallback - simple inline HTML
		html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>LocalLink - %s</title>
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body>
    <h1>LocalLink</h1>
    <p>Service: %s</p>
    <p>Token: %s</p>
    <p>URL: http://%s:%d?token=%s</p>
    <img src="/qr" alt="QR Code" style="max-width: 200px;" />
</body>
</html>
		`, s.config.ServiceName, s.config.ServiceName, s.config.AuthToken, localIP, s.config.Port, s.config.AuthToken)

		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
		return
	}

	// Replace template variables in the fallback HTML
	html := string(htmlBytes)
	html = strings.ReplaceAll(html, "{{.ServiceName}}", s.config.ServiceName)
	html = strings.ReplaceAll(html, "{{.AuthToken}}", s.config.AuthToken)
	html = strings.ReplaceAll(html, "{{.Port}}", strconv.Itoa(s.config.Port))
	html = strings.ReplaceAll(html, "{{.LocalIP}}", localIP)

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// handleQR generates and serves a QR code
func (s *Server) handleQR(w http.ResponseWriter, r *http.Request) {
	localIP := getLocalIP()
	url := fmt.Sprintf("http://%s:%d?token=%s", localIP, s.config.Port, s.config.AuthToken)

	// Generate QR code
	qrCode, err := qrcode.Encode(url, qrcode.Medium, 256)
	if err != nil {
		log.Printf("Failed to generate QR code: %v", err)
		// Fallback to text
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(url))
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Write(qrCode)
}

// DiscoverResponse represents discovery information (limited info for discovery)
type DiscoverResponse struct {
	ServiceName string `json:"service_name"`
	Port        int    `json:"port"`
	AuthToken   string `json:"auth_token"` // Still include for connecting
}

// handleDiscover returns limited server information for discovery (no auth required)
func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	info := DiscoverResponse{
		ServiceName: s.config.ServiceName,
		Port:        s.config.Port,
		AuthToken:   s.config.AuthToken,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

// ServerInfoResponse represents server information
type ServerInfoResponse struct {
	ServiceName string `json:"service_name"`
	LocalIP     string `json:"local_ip"`
	Port        int    `json:"port"`
	AuthToken   string `json:"auth_token"`
	URL         string `json:"url"`
}

// handleServerInfo returns server information
func (s *Server) handleServerInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	localIP := getLocalIP()
	url := fmt.Sprintf("http://%s:%d?token=%s", localIP, s.config.Port, s.config.AuthToken)

	info := ServerInfoResponse{
		ServiceName: s.config.ServiceName,
		LocalIP:     localIP,
		Port:        s.config.Port,
		AuthToken:   s.config.AuthToken,
		URL:         url,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

// handleUploadCreate creates a new upload
func (s *Server) handleUploadCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Size        int64  `json:"size"`
		ContentType string `json:"content_type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Generate ID if not provided
	if req.ID == "" {
		req.ID = generateFileID()
	}

	// Create file in storage
	fileInfo, err := s.storage.CreateFile(req.ID, req.Name, req.Size, req.ContentType)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create file: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(UploadResponse{
		ID:           fileInfo.ID,
		UploadOffset: fileInfo.UploadOffset,
		Size:         fileInfo.Size,
	})
}

// handleUploadPatch handles chunk uploads
func (s *Server) handleUploadPatch(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	id := strings.TrimPrefix(r.URL.Path, "/api/upload/")
	if id == "" {
		http.Error(w, "Missing file ID", http.StatusBadRequest)
		return
	}

	if r.Method != "PATCH" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get upload offset
	offsetStr := r.Header.Get("Upload-Offset")
	offset, err := strconv.ParseInt(offsetStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid Upload-Offset header", http.StatusBadRequest)
		return
	}

	// Write chunk
	written, err := s.storage.WriteChunk(id, offset, r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to write chunk: %v", err), http.StatusInternalServerError)
		return
	}

	// Get updated file info
	fileInfo, err := s.storage.GetFileInfo(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get file info: %v", err), http.StatusInternalServerError)
		return
	}

	// Check if upload is complete
	if fileInfo.UploadOffset >= fileInfo.Size {
		if err := s.storage.CompleteFile(id); err != nil {
			log.Printf("Failed to complete file %s: %v", id, err)
		}
	}

	w.Header().Set("Upload-Offset", strconv.FormatInt(fileInfo.UploadOffset, 10))
	w.WriteHeader(http.StatusNoContent)

	log.Printf("Received chunk for file %s: %d bytes at offset %d", id, written, offset)
}

// handleUploadHead returns upload status
func (s *Server) handleUploadHead(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	id := strings.TrimPrefix(r.URL.Path, "/api/upload/")
	if id == "" {
		http.Error(w, "Missing file ID", http.StatusBadRequest)
		return
	}

	if r.Method != "HEAD" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	fileInfo, err := s.storage.GetFileInfo(id)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Upload-Offset", strconv.FormatInt(fileInfo.UploadOffset, 10))
	w.Header().Set("Upload-Length", strconv.FormatInt(fileInfo.Size, 10))
	w.WriteHeader(http.StatusOK)
}

// handleFileList returns list of files
func (s *Server) handleFileList(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	files, err := s.storage.ListFiles()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list files: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(FileListResponse{Files: files})
}

// handleFileDownload serves file downloads with range support
func (s *Server) handleFileDownload(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	id := strings.TrimPrefix(r.URL.Path, "/api/files/")
	if id == "" {
		http.Error(w, "Missing file ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "GET":
		s.downloadFile(w, r, id)
	case "DELETE":
		s.deleteFile(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) downloadFile(w http.ResponseWriter, r *http.Request, id string) {
	fileInfo, err := s.storage.GetFileInfo(id)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	if !fileInfo.IsComplete {
		http.Error(w, "File upload not complete", http.StatusNotFound)
		return
	}

	file, err := s.storage.OpenFile(id)
	if err != nil {
		http.Error(w, "Failed to open file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Set headers
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileInfo.Name))
	w.Header().Set("Content-Type", fileInfo.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(fileInfo.Size, 10))
	w.Header().Set("Accept-Ranges", "bytes")

	// Handle range requests
	rangeHeader := r.Header.Get("Range")
	if rangeHeader != "" {
		// Parse range header
		if strings.HasPrefix(rangeHeader, "bytes=") {
			ranges := strings.TrimPrefix(rangeHeader, "bytes=")
			rangeParts := strings.Split(ranges, "-")
			if len(rangeParts) == 2 {
				start, _ := strconv.ParseInt(rangeParts[0], 10, 64)
				end := fileInfo.Size - 1
				if rangeParts[1] != "" {
					end, _ = strconv.ParseInt(rangeParts[1], 10, 64)
				}

				w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileInfo.Size))
				w.Header().Set("Content-Length", strconv.FormatInt(end-start+1, 10))
				w.WriteHeader(http.StatusPartialContent)

				file.Seek(start, io.SeekStart)
				io.CopyN(w, file, end-start+1)
				return
			}
		}
	}

	// Serve full file
	io.Copy(w, file)
}

func (s *Server) deleteFile(w http.ResponseWriter, r *http.Request, id string) {
	if err := s.storage.DeleteFile(id); err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete file: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handlePeerList returns discovered peers
func (s *Server) handlePeerList(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	peers := s.discovery.GetPeers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(PeerListResponse{Peers: peers})
}

func generateFileID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func getLocalIP() string {
	// Try to connect to a remote address to determine local IP
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		log.Printf("Failed to determine local IP: %v", err)
		return "localhost"
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

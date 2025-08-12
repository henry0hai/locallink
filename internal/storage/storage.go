package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// FileInfo represents metadata about a stored file
type FileInfo struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Size         int64      `json:"size"`
	Checksum     string     `json:"checksum"`
	CreatedAt    time.Time  `json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	IsComplete   bool       `json:"is_complete"`
	ContentType  string     `json:"content_type"`
	UploadOffset int64      `json:"upload_offset"`
}

// Manager handles file storage operations
type Manager struct {
	basePath string
	metaPath string
}

// New creates a new storage manager
func New(basePath string) *Manager {
	metaPath := filepath.Join(basePath, ".metadata")

	// Ensure directories exist
	os.MkdirAll(basePath, 0755)
	os.MkdirAll(metaPath, 0755)

	return &Manager{
		basePath: basePath,
		metaPath: metaPath,
	}
}

// CreateFile creates a new file entry
func (m *Manager) CreateFile(id, name string, size int64, contentType string) (*FileInfo, error) {
	fileInfo := &FileInfo{
		ID:           id,
		Name:         name,
		Size:         size,
		CreatedAt:    time.Now(),
		IsComplete:   false,
		ContentType:  contentType,
		UploadOffset: 0,
	}

	// Save metadata
	if err := m.saveMetadata(fileInfo); err != nil {
		return nil, fmt.Errorf("failed to save metadata: %w", err)
	}

	// Create empty file
	filePath := m.getFilePath(id)
	file, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	file.Close()

	return fileInfo, nil
}

// WriteChunk writes a chunk of data to the file
func (m *Manager) WriteChunk(id string, offset int64, data io.Reader) (int64, error) {
	filePath := m.getFilePath(id)

	// Open file for writing
	file, err := os.OpenFile(filePath, os.O_WRONLY, 0644)
	if err != nil {
		return 0, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Seek to offset
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return 0, fmt.Errorf("failed to seek: %w", err)
	}

	// Write data
	written, err := io.Copy(file, data)
	if err != nil {
		return 0, fmt.Errorf("failed to write data: %w", err)
	}

	// Update metadata
	fileInfo, err := m.GetFileInfo(id)
	if err != nil {
		return written, fmt.Errorf("failed to get file info: %w", err)
	}

	fileInfo.UploadOffset = offset + written
	if err := m.saveMetadata(fileInfo); err != nil {
		return written, fmt.Errorf("failed to update metadata: %w", err)
	}

	return written, nil
}

// CompleteFile marks a file as complete and calculates its checksum
func (m *Manager) CompleteFile(id string) error {
	fileInfo, err := m.GetFileInfo(id)
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	// Calculate checksum
	checksum, err := m.calculateChecksum(id)
	if err != nil {
		return fmt.Errorf("failed to calculate checksum: %w", err)
	}

	// Update metadata
	now := time.Now()
	fileInfo.IsComplete = true
	fileInfo.CompletedAt = &now
	fileInfo.Checksum = checksum

	return m.saveMetadata(fileInfo)
}

// GetFileInfo retrieves file metadata
func (m *Manager) GetFileInfo(id string) (*FileInfo, error) {
	metaPath := m.getMetadataPath(id)

	data, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata: %w", err)
	}

	var fileInfo FileInfo
	if err := json.Unmarshal(data, &fileInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return &fileInfo, nil
}

// OpenFile opens a file for reading
func (m *Manager) OpenFile(id string) (*os.File, error) {
	filePath := m.getFilePath(id)
	return os.Open(filePath)
}

// ListFiles returns all files in storage
func (m *Manager) ListFiles() ([]*FileInfo, error) {
	entries, err := os.ReadDir(m.metaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata directory: %w", err)
	}

	var files []*FileInfo
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			id := entry.Name()[:len(entry.Name())-5] // remove .json
			fileInfo, err := m.GetFileInfo(id)
			if err != nil {
				continue // skip corrupted metadata
			}
			files = append(files, fileInfo)
		}
	}

	return files, nil
}

// DeleteFile removes a file and its metadata
func (m *Manager) DeleteFile(id string) error {
	// Remove file
	filePath := m.getFilePath(id)
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove file: %w", err)
	}

	// Remove metadata
	metaPath := m.getMetadataPath(id)
	if err := os.Remove(metaPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove metadata: %w", err)
	}

	return nil
}

// GetFilePath returns the full path to a file
func (m *Manager) GetFilePath(id string) string {
	return m.getFilePath(id)
}

func (m *Manager) getFilePath(id string) string {
	return filepath.Join(m.basePath, id)
}

func (m *Manager) getMetadataPath(id string) string {
	return filepath.Join(m.metaPath, id+".json")
}

func (m *Manager) saveMetadata(fileInfo *FileInfo) error {
	metaPath := m.getMetadataPath(fileInfo.ID)

	data, err := json.MarshalIndent(fileInfo, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	return os.WriteFile(metaPath, data, 0644)
}

func (m *Manager) calculateChecksum(id string) (string, error) {
	file, err := m.OpenFile(id)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

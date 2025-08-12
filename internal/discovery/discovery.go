package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	ServiceType = "_locallink._tcp"
	Domain      = "local."
)

// Service handles service discovery
type Service struct {
	serviceName string
	port        int
	authToken   string
	peers       map[string]*Peer
	peerChan    chan *Peer
	mutex       sync.RWMutex
}

// Peer represents a discovered peer
type Peer struct {
	Name      string    `json:"name"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	AuthToken string    `json:"auth_token"`
	LastSeen  time.Time `json:"last_seen"`
}

// ServiceInfo represents service information for discovery
type ServiceInfo struct {
	ServiceName string `json:"service_name"`
	Port        int    `json:"port"`
	AuthToken   string `json:"auth_token"`
}

// New creates a new discovery service
func New(serviceName string, port int, authToken string) *Service {
	return &Service{
		serviceName: serviceName,
		port:        port,
		authToken:   authToken,
		peers:       make(map[string]*Peer),
		peerChan:    make(chan *Peer, 10),
	}
}

// Start begins advertising this service and browsing for peers
func (s *Service) Start(ctx context.Context) error {
	log.Printf("Discovery service started: %s on port %d", s.serviceName, s.port)

	// Start network scanning in a goroutine
	go s.scanNetwork(ctx)

	// Cleanup old peers periodically
	go s.cleanupPeers(ctx)

	return nil
}

// scanNetwork scans the local network for other LocalLink instances
func (s *Service) scanNetwork(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second) // Scan every 30 seconds
	defer ticker.Stop()

	// Do initial scan
	s.performNetworkScan()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.performNetworkScan()
		}
	}
}

func (s *Service) performNetworkScan() {
	// Get local network ranges
	networks := s.getLocalNetworks()

	for _, network := range networks {
		go s.scanNetworkRange(network)
	}
}

func (s *Service) getLocalNetworks() []string {
	var networks []string

	interfaces, err := net.Interfaces()
	if err != nil {
		log.Printf("Failed to get network interfaces: %v", err)
		return networks
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ipnet.IP.To4() != nil {
					// For IPv4, scan the /24 subnet
					ip := ipnet.IP.To4()
					network := fmt.Sprintf("%d.%d.%d", ip[0], ip[1], ip[2])
					networks = append(networks, network)
				}
			}
		}
	}

	return networks
}

func (s *Service) scanNetworkRange(networkBase string) {
	// Scan ports 8080-8090 on each IP in the range
	for i := 1; i <= 254; i++ {
		ip := fmt.Sprintf("%s.%d", networkBase, i)

		// Skip scanning our own IP
		if s.isOwnIP(ip) {
			continue
		}

		// Try common ports
		for port := 8080; port <= 8090; port++ {
			s.checkPeer(ip, port)
		}
	}
}

func (s *Service) isOwnIP(ip string) bool {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return false
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String() == ip
}

func (s *Service) checkPeer(ip string, port int) {
	// Try to connect to the peer and get service info
	url := fmt.Sprintf("http://%s:%d/api/discover", ip, port)

	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	var serviceInfo ServiceInfo
	if err := json.NewDecoder(resp.Body).Decode(&serviceInfo); err != nil {
		return
	}

	// Add peer
	s.mutex.Lock()
	defer s.mutex.Unlock()

	peerKey := fmt.Sprintf("%s:%d", ip, port)
	s.peers[peerKey] = &Peer{
		Name:      serviceInfo.ServiceName,
		Host:      ip,
		Port:      port,
		AuthToken: serviceInfo.AuthToken,
		LastSeen:  time.Now(),
	}

	log.Printf("Discovered peer: %s at %s:%d", serviceInfo.ServiceName, ip, port)
}

func (s *Service) cleanupPeers(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second) // Cleanup every minute
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.mutex.Lock()
			now := time.Now()
			for key, peer := range s.peers {
				// Remove peers not seen for 5 minutes
				if now.Sub(peer.LastSeen) > 5*time.Minute {
					delete(s.peers, key)
					log.Printf("Removed stale peer: %s", peer.Name)
				}
			}
			s.mutex.Unlock()
		}
	}
}

// Stop stops the discovery service
func (s *Service) Stop() {
	log.Println("Discovery service stopped")
}

// GetPeers returns all discovered peers
func (s *Service) GetPeers() []*Peer {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	peers := make([]*Peer, 0, len(s.peers))
	for _, peer := range s.peers {
		peers = append(peers, peer)
	}
	return peers
}

// PeerChannel returns a channel that receives newly discovered peers
func (s *Service) PeerChannel() <-chan *Peer {
	return s.peerChan
}

func getLocalIPs() ([]net.IP, error) {
	var ips []net.IP

	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, iface := range interfaces {
		// Skip loopback and down interfaces
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			// Only include IPv4 addresses for now
			if ip != nil && ip.To4() != nil {
				ips = append(ips, ip)
			}
		}
	}

	return ips, nil
}

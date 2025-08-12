package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// Config holds application configuration
type Config struct {
	Port        int
	ServiceName string
	AuthToken   string
	StoragePath string
	MaxFileSize int64 // in bytes, 0 for unlimited
	ChunkSize   int64 // chunk size for uploads
}

// Load creates and returns application configuration
func Load() *Config {
	cfg := &Config{
		Port:        getEnvInt("LOCALLINK_PORT", 8080),
		ServiceName: getEnvString("LOCALLINK_SERVICE_NAME", getDefaultServiceName()),
		AuthToken:   getEnvString("LOCALLINK_AUTH_TOKEN", generateAuthToken()),
		StoragePath: getEnvString("LOCALLINK_STORAGE_PATH", getDefaultStoragePath()),
		MaxFileSize: getEnvInt64("LOCALLINK_MAX_FILE_SIZE", 0),        // 0 = unlimited
		ChunkSize:   getEnvInt64("LOCALLINK_CHUNK_SIZE", 4*1024*1024), // 4MB default
	}

	// Ensure storage directory exists
	if err := os.MkdirAll(cfg.StoragePath, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create storage directory: %v", err))
	}

	return cfg
}

func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.ParseInt(value, 10, 64); err == nil {
			return i
		}
	}
	return defaultValue
}

func getDefaultServiceName() string {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "LocalLink"
	}
	return fmt.Sprintf("%s-LocalLink", hostname)
}

func getDefaultStoragePath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "./locallink_files"
	}
	return filepath.Join(homeDir, "LocalLink", "files")
}

func generateAuthToken() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		panic(fmt.Sprintf("Failed to generate auth token: %v", err))
	}
	return hex.EncodeToString(bytes)
}

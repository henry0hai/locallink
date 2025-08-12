package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"locallink/internal/config"
	"locallink/internal/discovery"
	"locallink/internal/server"
	"locallink/internal/storage"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize storage
	storageManager := storage.New(cfg.StoragePath)

	// Initialize discovery service
	discoveryService := discovery.New(cfg.ServiceName, cfg.Port, cfg.AuthToken)

	// Initialize HTTP server
	httpServer := server.New(cfg, storageManager, discoveryService)

	// Start services
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start discovery service
	if err := discoveryService.Start(ctx); err != nil {
		log.Fatalf("Failed to start discovery service: %v", err)
	}

	// Start HTTP server
	go func() {
		if err := httpServer.Start(); err != nil {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	log.Printf("LocalLink started on port %d", cfg.Port)
	log.Printf("Service name: %s", cfg.ServiceName)
	log.Printf("Auth token: %s", cfg.AuthToken)
	log.Printf("Storage path: %s", cfg.StoragePath)

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down LocalLink...")

	// Graceful shutdown
	discoveryService.Stop()
	httpServer.Stop(ctx)

	fmt.Println("LocalLink stopped")
}

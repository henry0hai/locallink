# LocalLink Makefile

# Build variables
BINARY_NAME=locallink
VERSION=1.0.0
BUILD_DIR=build

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build flags
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

.PHONY: all build clean test deps help

# Default target
all: build

# Build the application
build:
	@echo "Building LocalLink..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .

# Build for all platforms
build-all: build-linux build-darwin build-windows

build-linux:
	@echo "Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .

build-darwin:
	@echo "Building for macOS..."
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .

build-windows:
	@echo "Building for Windows..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .

# Run the application
run: build
	@echo "Running LocalLink..."
	./$(BUILD_DIR)/$(BINARY_NAME)

# Run with development settings
dev:
	@echo "Running LocalLink in development mode..."
	LOCALLINK_PORT=8080 LOCALLINK_STORAGE_PATH=./dev_files $(GOCMD) run .

# Install dependencies
deps:
	@echo "Installing dependencies..."
	$(GOMOD) tidy
	$(GOMOD) download

# Install optional dependencies for full functionality
deps-full:
	@echo "Installing full dependencies..."
	$(GOGET) github.com/grandcat/zeroconf
	$(GOGET) github.com/skip2/go-qrcode
	$(GOGET) github.com/gorilla/mux
	$(GOGET) github.com/gorilla/websocket
	$(GOMOD) tidy

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -rf dev_files

# Format code
fmt:
	@echo "Formatting code..."
	$(GOCMD) fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Create release packages
release: build-all
	@echo "Creating release packages..."
	@mkdir -p $(BUILD_DIR)/release
	
	# Linux
	tar -czf $(BUILD_DIR)/release/$(BINARY_NAME)-$(VERSION)-linux-amd64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)-linux-amd64 -C .. README.md
	
	# macOS
	tar -czf $(BUILD_DIR)/release/$(BINARY_NAME)-$(VERSION)-darwin-amd64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)-darwin-amd64 -C .. README.md
	
	# Windows
	zip -j $(BUILD_DIR)/release/$(BINARY_NAME)-$(VERSION)-windows-amd64.zip $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe README.md

# Install the application to GOPATH/bin
install:
	@echo "Installing LocalLink..."
	$(GOCMD) install $(LDFLAGS) .

# Show help
help:
	@echo "LocalLink Build System"
	@echo ""
	@echo "Available targets:"
	@echo "  build        Build the application for current platform"
	@echo "  build-all    Build for all platforms (Linux, macOS, Windows)"
	@echo "  run          Build and run the application"
	@echo "  dev          Run in development mode"
	@echo "  deps         Install dependencies"
	@echo "  deps-full    Install all optional dependencies"
	@echo "  test         Run tests"
	@echo "  clean        Clean build artifacts"
	@echo "  fmt          Format Go code"
	@echo "  lint         Lint Go code"
	@echo "  release      Create release packages"
	@echo "  install      Install to GOPATH/bin"
	@echo "  help         Show this help message"
	@echo ""
	@echo "Environment variables:"
	@echo "  LOCALLINK_PORT         Server port (default: 8080)"
	@echo "  LOCALLINK_SERVICE_NAME Service name for discovery"
	@echo "  LOCALLINK_AUTH_TOKEN   Authentication token"
	@echo "  LOCALLINK_STORAGE_PATH File storage directory"

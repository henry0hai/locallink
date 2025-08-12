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

# Docker variables
DOCKER_IMAGE=locallink
DOCKER_TAG=latest

.PHONY: all build clean test deps help docker-build docker-run docker-stop docker-clean docker-compose-up docker-compose-down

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

# Docker commands
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-run:
	@echo "Running LocalLink in Docker..."
	docker run -d --name locallink -p 8080:8080 -v locallink_storage:/app/storage $(DOCKER_IMAGE):$(DOCKER_TAG)

docker-stop:
	@echo "Stopping LocalLink Docker container..."
	-docker stop locallink
	-docker rm locallink

docker-clean: docker-stop
	@echo "Cleaning Docker images..."
	-docker rmi $(DOCKER_IMAGE):$(DOCKER_TAG)
	-docker volume rm locallink_storage

docker-logs:
	@echo "Showing LocalLink Docker logs..."
	docker logs -f locallink

# Docker Compose commands
docker-compose-up:
	@echo "Starting LocalLink with Docker Compose..."
	docker-compose up -d

docker-compose-down:
	@echo "Stopping LocalLink Docker Compose..."
	docker-compose down

docker-compose-logs:
	@echo "Showing Docker Compose logs..."
	docker-compose logs -f

docker-compose-restart:
	@echo "Restarting LocalLink Docker Compose..."
	docker-compose restart

# Docker Compose with testing peer
docker-compose-test:
	@echo "Starting LocalLink with test peer..."
	docker-compose --profile testing up -d

# One-click deploy
docker-deploy: docker-build docker-compose-up
	@echo "LocalLink deployed successfully."
# 	@echo "Access at: http://localhost:8080"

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
	@echo ""
	@echo "Docker targets:"
	@echo "  docker-build          Build Docker image"
	@echo "  docker-run            Run LocalLink in Docker container"
	@echo "  docker-stop           Stop and remove Docker container"
	@echo "  docker-clean          Clean Docker images and volumes"
	@echo "  docker-logs           Show Docker container logs"
	@echo "  docker-compose-up     Start with Docker Compose"
	@echo "  docker-compose-down   Stop Docker Compose"
	@echo "  docker-compose-logs   Show Docker Compose logs"
	@echo "  docker-compose-test   Start with test peer for discovery"
	@echo "  docker-deploy         One-click build and deploy"
	@echo ""
	@echo "  help         Show this help message"
	@echo ""
	@echo "Environment variables:"
	@echo "  LOCALLINK_PORT         Server port (default: 8080)"
	@echo "  LOCALLINK_SERVICE_NAME Service name for discovery"
	@echo "  LOCALLINK_AUTH_TOKEN   Authentication token"
	@echo "  LOCALLINK_STORAGE_PATH File storage directory"

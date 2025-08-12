# LocalLink

LocalLink is a Go application for secure file sharing over LAN networks without size limits. It features streaming file transfers, resumable uploads, and automatic peer discovery.

## Features

- **No size limit file transfers** - streams bytes end-to-end without buffering whole files in RAM
- **Resumable uploads** - can resume if a device sleeps or Wi-Fi hiccups
- **Cross-platform** - runs on Windows/macOS/Linux
- **Web UI** - accessible from any browser, including mobile devices
- **Peer discovery** - discovers other LocalLink instances on the LAN with network scanning
- **QR codes** - for easy mobile access
- **HTTP Range support** - for partial downloads and resume capability
- **Chunked uploads** - streams files in configurable chunks (default 4MB)
- **File management** - search, sort, and delete received files
- **Token-based security** - authentication required for all operations
- **Real-time progress** - live upload/download progress tracking

## Architecture

### Backend
- Small local server that advertises itself via mDNS/Bonjour
- RESTful API for upload/download operations
- Streaming I/O for memory efficiency
- File metadata storage with JSON
- SHA-256 checksums for integrity

### Frontend
- Lightweight web interface served by the backend
- Drag-and-drop file uploads with improved UX
- Real-time progress bars with ETA
- Device discovery and connection
- QR code generation for mobile access
- File search and sorting functionality
- Confirmation dialogs for file deletion
- Responsive design for mobile and desktop

## Quick Start

### 🐳 One-Click Docker Deploy (Easiest)

1. **Deploy with Docker:**
```bash
make docker-deploy
```

2. **Access LocalLink:**
   - Open `http://localhost:8080` in your browser
   - Use the displayed authentication token

3. **Stop when done:**
```bash
make docker-compose-down
```

### Using Docker Compose

1. **Start LocalLink:**
```bash
make docker-compose-up
```

2. **View logs:**
```bash
make docker-compose-logs
```

3. **Test with peer discovery:**
```bash
make docker-compose-test  # Starts second instance on port 8081
```

### Using Makefile (Development)

1. Install dependencies:
```bash
make deps
```

2. Build the application:
```bash
make build
```

3. Run LocalLink:
```bash
make run
```

4. Or run in development mode:
```bash
make dev
```

5. Open your browser to the displayed URL (usually `http://localhost:8080`)

### Manual Build

1. Build the application:
```bash
go build -o locallink
```

2. Run LocalLink:
```bash
./locallink
```

3. Open your browser to `http://localhost:8080` (or the displayed URL)

4. Share files by dragging them to the web interface

## Makefile Commands

The project includes a comprehensive Makefile for easy development and deployment:

### Development Commands
| Command | Description |
|---------|-------------|
| `make build` | Build for current platform |
| `make build-all` | Build for Linux, macOS, and Windows |
| `make run` | Build and run the application |
| `make dev` | Run in development mode with custom settings |
| `make deps` | Install Go dependencies |
| `make deps-full` | Install all optional dependencies |
| `make test` | Run tests |
| `make clean` | Clean build artifacts |
| `make fmt` | Format Go code |
| `make lint` | Lint Go code (requires golangci-lint) |
| `make release` | Create release packages for all platforms |
| `make install` | Install to GOPATH/bin |

### Docker Commands
| Command | Description |
|---------|-------------|
| `make docker-deploy` | **One-click build and deploy** |
| `make docker-build` | Build Docker image |
| `make docker-run` | Run LocalLink in Docker container |
| `make docker-stop` | Stop and remove Docker container |
| `make docker-clean` | Clean Docker images and volumes |
| `make docker-logs` | Show Docker container logs |
| `make docker-compose-up` | Start with Docker Compose |
| `make docker-compose-down` | Stop Docker Compose |
| `make docker-compose-logs` | Show Docker Compose logs |
| `make docker-compose-test` | Start with test peer for discovery |

### Other Commands
| Command | Description |
|---------|-------------|
| `make help` | Show all available commands |

## 🐳 Docker Deployment

LocalLink provides full Docker support for easy deployment and testing.

### Quick Deploy
```bash
# One-click deploy (builds image and starts container)
make docker-deploy

# Access at http://localhost:8080
```

### Docker Compose Features

The included `docker-compose.yaml` provides:

- **Persistent storage** with Docker volumes
- **Health checks** for container monitoring  
- **Network isolation** with custom bridge network
- **Optional peer instance** for testing discovery
- **Environment variable configuration**

### Testing Peer Discovery

Start two instances to test peer discovery:

```bash
# Start main instance + test peer
make docker-compose-test

# Access:
# - Main instance: http://localhost:8080
# - Test peer: http://localhost:8081
```

### Container Management

```bash
# View logs
make docker-compose-logs

# Restart services
docker-compose restart

# Stop all services
make docker-compose-down

# Clean everything (including volumes)
make docker-clean
```

### Docker Environment Variables

Configure the Docker container using environment variables in `docker-compose.yaml`:

```yaml
environment:
  - LOCALLINK_PORT=8080
  - LOCALLINK_SERVICE_NAME=LocalLink-Docker
  - LOCALLINK_STORAGE_PATH=/app/storage
  - LOCALLINK_MAX_FILE_SIZE=0
  - LOCALLINK_CHUNK_SIZE=4194304
```

## Configuration

LocalLink can be configured using environment variables:

- `LOCALLINK_PORT` - Server port (default: 8080)
- `LOCALLINK_SERVICE_NAME` - Service name for discovery (default: hostname-LocalLink)
- `LOCALLINK_AUTH_TOKEN` - Authentication token (auto-generated if not set)
- `LOCALLINK_STORAGE_PATH` - File storage directory (default: ~/LocalLink/files)
- `LOCALLINK_MAX_FILE_SIZE` - Maximum file size in bytes (default: 0 = unlimited)
- `LOCALLINK_CHUNK_SIZE` - Upload chunk size in bytes (default: 4MB)

Example:
```bash
LOCALLINK_PORT=9000 LOCALLINK_STORAGE_PATH=/tmp/locallink ./locallink
```

## API Endpoints

### File Upload (Resumable)
- `POST /api/upload` - Create new upload
- `PATCH /api/upload/{id}` - Upload file chunk
- `HEAD /api/upload/{id}` - Get upload status

### File Management
- `GET /api/files` - List all files
- `GET /api/files/{id}` - Download file (supports HTTP Range)
- `DELETE /api/files/{id}` - Delete file

### Discovery & Info
- `GET /api/peers` - List discovered peers
- `GET /api/info` - Get server information (requires auth)
- `GET /api/discover` - Get server info for discovery (no auth)
- `POST /api/scan` - Trigger network scan for peers

## Directory Structure

```
LocalLink/
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── Makefile               # Build automation with Docker support
├── Dockerfile             # Docker container definition
├── docker-compose.yaml    # Docker Compose configuration
├── .dockerignore          # Docker build exclusions
├── README.md              # Documentation
├── .gitignore            # Git ignore rules
├── internal/
│   ├── config/
│   │   └── config.go       # Configuration management
│   ├── discovery/
│   │   └── discovery.go    # Network scanning for peer discovery
│   ├── server/
│   │   └── server.go       # HTTP server and API handlers
│   └── storage/
│       └── storage.go      # File storage management
└── web/
    ├── index.html          # Main web interface
    ├── auth.html          # Authentication form
    └── fallback.html      # Fallback template
```

## File Storage

Files are stored in the configured storage directory with the following structure:

```
storage_path/
├── {file-id}               # Actual file content
└── .metadata/
    └── {file-id}.json      # File metadata
```

Each file's metadata includes:
- Original filename
- Size and upload progress
- Content type
- Creation/completion timestamps
- SHA-256 checksum
- Upload completion status

## Security

- **Token-based authentication** for all operations
- **Authentication form** for unauthorized access
- **Files stored with random UUIDs** (not original names)
- **LAN-only access** (no cloud services involved)
- **HTML escaping** to prevent XSS attacks
- **Discovery endpoint** separate from authenticated endpoints

## Dependencies

### Required Dependencies
```bash
github.com/skip2/go-qrcode  # QR code generation
```

### Installation
Use the Makefile to install dependencies:
```bash
make deps          # Install required dependencies
make deps-full     # Install all optional dependencies for extended features
```

### Optional Dependencies (for future enhancements)
```bash
github.com/grandcat/zeroconf      # mDNS discovery
github.com/gorilla/mux            # Enhanced HTTP routing
github.com/gorilla/websocket      # WebSocket support
```

## Development

### Building for Different Platforms

Using Makefile (recommended):
```bash
make build-all              # Build for all platforms
make build-linux           # Linux only
make build-darwin          # macOS only  
make build-windows         # Windows only
```

Manual builds:
```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o locallink.exe

# macOS
GOOS=darwin GOARCH=amd64 go build -o locallink

# Linux
GOOS=linux GOARCH=amd64 go build -o locallink
```

### Development Workflow

#### Prerequisites
- **Go 1.21+** for local development
- **Docker & Docker Compose** for containerized deployment
- **Make** for build automation

#### Local Development
1. **Setup development environment:**
   ```bash
   make deps
   ```

2. **Run in development mode:**
   ```bash
   make dev
   ```

3. **Format and lint code:**
   ```bash
   make fmt
   make lint    # Requires golangci-lint
   ```

4. **Run tests:**
   ```bash
   make test
   ```

5. **Clean build artifacts:**
   ```bash
   make clean
   ```

#### Docker Development
1. **Quick test with Docker:**
   ```bash
   make docker-deploy
   ```

2. **Development with live reload:**
   ```bash
   # Edit code, then rebuild and restart
   make docker-build && make docker-compose-restart
   ```

3. **Test peer discovery:**
   ```bash
   make docker-compose-test
   ```

4. **Clean Docker environment:**
   ```bash
   make docker-clean
   ```

## Protocol Details

### Resumable Uploads
LocalLink implements a simplified version of the tus protocol for resumable uploads:

1. Client creates upload with `POST /api/upload`
2. Server responds with upload ID and current offset
3. Client uploads chunks with `PATCH /api/upload/{id}`
4. Server writes chunks to disk and updates offset
5. Upload completes when offset reaches file size

### Chunked Streaming
- Files are uploaded in configurable chunks (default 4MB)
- Each chunk is immediately written to disk
- Memory usage remains constant regardless of file size
- Failed chunks can be retried without re-uploading entire file

### Discovery Protocol
- **Network scanning** for LocalLink instances on common ports (8080-8090)
- **HTTP-based discovery** via `/api/discover` endpoint  
- **Automatic peer detection** with configurable scan intervals
- **Device list refresh** with manual and automatic options

## Troubleshooting

### Common Issues

1. **Port already in use**: Change the port with `LOCALLINK_PORT=9000` or `make dev`
2. **Permission denied**: Ensure write access to storage directory
3. **Files not visible**: Check if upload completed successfully in the UI
4. **Discovery not working**: Click "🔄 Refresh" in Devices tab or check network connectivity
5. **Authentication required**: Make sure you're using the correct token from the URL

### Build Issues

1. **Missing dependencies**: Run `make deps` to install required packages
2. **Build fails**: Ensure Go 1.21+ is installed
3. **Cross-compilation issues**: Use `make build-all` for multi-platform builds

### Logs
LocalLink provides detailed logging for debugging:
- Service startup and configuration
- File upload progress
- Peer discovery events
- Error conditions

## License

This project is licensed under the MIT License. See LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## Future Enhancements

- [ ] Client device detection and network scanning
- [x] File management (search, sort, delete)
- [x] Improved authentication and security
- [x] Better user interface and experience
- [ ] Full mDNS/Bonjour implementation
- [ ] HTTP/3 (QUIC) support for better performance
- [ ] Background transfers on mobile
- [ ] File encryption for enhanced security
- [ ] Bandwidth throttling
- [ ] Transfer statistics and history
- [ ] Desktop notifications
- [ ] System tray integration
- [ ] Improved error handling and recovery

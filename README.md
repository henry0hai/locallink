# LocalLink

LocalLink is a Go application for secure file sharing over LAN networks without size limits. It features streaming file transfers, resumable uploads, and automatic peer discovery.

## Features

- **No size limit file transfers** - streams bytes end-to-end without buffering whole files in RAM
- **Resumable uploads** - can resume if a device sleeps or Wi-Fi hiccups
- **Cross-platform** - runs on Windows/macOS/Linux
- **Web UI** - accessible from any browser, including mobile devices
- **Peer discovery** - discovers other LocalLink instances on the LAN (mDNS/Bonjour)
- **QR codes** - for easy mobile access
- **HTTP Range support** - for partial downloads and resume capability
- **Chunked uploads** - streams files in configurable chunks (default 4MB)

## Architecture

### Backend
- Small local server that advertises itself via mDNS/Bonjour
- RESTful API for upload/download operations
- Streaming I/O for memory efficiency
- File metadata storage with JSON
- SHA-256 checksums for integrity

### Frontend
- Lightweight web interface served by the backend
- Drag-and-drop file uploads
- Real-time progress bars
- Device discovery and connection
- QR code generation for mobile access

## Quick Start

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

### Discovery
- `GET /api/peers` - List discovered peers

## Directory Structure

```
LocalLink/
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── internal/
│   ├── config/
│   │   └── config.go       # Configuration management
│   ├── discovery/
│   │   └── discovery.go    # mDNS service discovery
│   ├── server/
│   │   └── server.go       # HTTP server and handlers
│   └── storage/
│       └── storage.go      # File storage management
└── web/
    └── index.html          # Web UI template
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

- Authentication via token (included in URLs and headers)
- Files are stored with random UUIDs (not original names)
- LAN-only access (no cloud services involved)
- Optional confirmation for first-time device pairing

## Dependencies

The core application uses only Go standard library. For full functionality, you can add these optional dependencies:

```bash
go get github.com/grandcat/zeroconf      # mDNS discovery
go get github.com/skip2/go-qrcode        # QR code generation
go get github.com/gorilla/mux            # Enhanced HTTP routing
go get github.com/gorilla/websocket      # WebSocket support
```

## Development

### Building for Different Platforms

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o locallink.exe

# macOS
GOOS=darwin GOARCH=amd64 go build -o locallink

# Linux
GOOS=linux GOARCH=amd64 go build -o locallink
```

### Adding mDNS Discovery

To enable full peer discovery, add the zeroconf dependency:

```bash
go get github.com/grandcat/zeroconf
```

Then uncomment the mDNS implementation in `internal/discovery/discovery.go`.

### Adding QR Code Generation

To enable QR codes, add the dependency:

```bash
go get github.com/skip2/go-qrcode
```

Then update the QR handler in `internal/server/server.go`.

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
- Services advertise via mDNS with service type `_locallink._tcp`
- TXT records contain authentication tokens
- Clients can browse and connect to discovered services

## Troubleshooting

### Common Issues

1. **Port already in use**: Change the port with `LOCALLINK_PORT=9000`
2. **Permission denied**: Ensure write access to storage directory
3. **Files not visible**: Check if upload completed successfully
4. **Discovery not working**: Ensure mDNS is enabled on your network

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

- [ ] Separate client and server applications
- [ ] Client Devices detection
- [ ] Full mDNS/Bonjour implementation
- [ ] HTTP/3 (QUIC) support for better performance
- [ ] Background transfers on mobile
- [ ] File encryption for enhanced security
- [ ] Bandwidth throttling
- [ ] Transfer statistics and history
- [ ] Desktop notifications
- [ ] System tray integration
- [ ] Improved error handling and recovery

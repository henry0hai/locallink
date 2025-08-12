# Multi-stage build for LocalLink
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o locallink .

# Final stage - minimal runtime image
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN addgroup -S locallink && adduser -S locallink -G locallink

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/locallink .

# Copy web assets
COPY --from=builder /app/web ./web

# Create storage directory and set ownership
RUN mkdir -p /app/storage && chown -R locallink:locallink /app

# Switch to non-root user
USER locallink

# Expose default port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/discover || exit 1

# Set default environment variables
ENV LOCALLINK_PORT=8080
ENV LOCALLINK_STORAGE_PATH=/app/storage
ENV LOCALLINK_SERVICE_NAME=LocalLink-Docker

# Run the application
CMD ["./locallink"]

# RTMP Server Development Guide

## Table of Contents

1. [Development Setup](#development-setup)
2. [Project Structure](#project-structure)
3. [Building and Testing](#building-and-testing)
4. [Code Style](#code-style)
5. [Adding Features](#adding-features)
6. [Debugging](#debugging)
7. [Contributing](#contributing)

## Development Setup

### Prerequisites

- Go 1.25 or later
- Git
- Make (optional, for Makefile commands)
- Docker (for containerized testing)

### Initial Setup

```bash
# Clone the repository
git clone <repository-url>
cd rtmp-server

# Install dependencies
make deps
# Or manually: go mod download && go mod tidy

# Verify setup
go version
make build
```

### IDE Setup

Recommended IDEs:
- **VS Code** with Go extension
- **GoLand** by JetBrains
- **Vim/Neovim** with vim-go

### Environment Variables

Create a `.env` file (optional) or set environment variables:

```bash
export RTMP_PORT=1935
export METRICS_PORT=9090
```

## Project Structure

```
rtmp-server/
├── cmd/
│   └── rtmp-server/
│       └── main.go              # Application entry point
├── internal/
│   └── metrics/
│       ├── metrics.go          # Metrics collection and tracking
│       └── web.go              # Web dashboard and HTTP handlers
├── docs/                       # Documentation
│   ├── ARCHITECTURE.md
│   ├── API.md
│   ├── DEPLOYMENT.md
│   └── DEVELOPMENT.md
├── deploy/
│   └── docker/
│       └── Dockerfile.rtmp-server
├── go.mod                      # Go module definition
├── go.sum                      # Go module checksums
├── Makefile                    # Build and deployment commands
├── README.md                   # Project overview
├── LICENSE                     # License file
└── .gitignore                  # Git ignore rules
```

### Key Directories

- **`cmd/rtmp-server/`**: Main application entry point
- **`internal/metrics/`**: Metrics collection and web interface
- **`docs/`**: Comprehensive documentation
- **`deploy/`**: Deployment configurations

## Building and Testing

### Building

```bash
# Build binary
make build

# Or manually
go build -o rtmp-server ./cmd/rtmp-server
```

### Running Locally

```bash
# Run with Makefile
make run

# Or manually
./rtmp-server
```

### Testing

```bash
# Run tests
make test

# Or manually
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

### Testing RTMP Connections

Use `ffmpeg` to test RTMP connections:

```bash
# Publish a test stream
ffmpeg -re -i test-video.mp4 -c copy -f flv rtmp://localhost:1935/live/stream

# Or use a test pattern
ffmpeg -f lavfi -i testsrc=duration=10:size=1280x720:rate=30 -f flv rtmp://localhost:1935/live/test
```

### Testing Metrics

```bash
# Check health endpoint
curl http://localhost:9090/healthz

# Check Prometheus metrics
curl http://localhost:9090/metrics

# Open dashboard in browser
open http://localhost:9090/stats
```

## Code Style

### Go Conventions

Follow standard Go conventions:
- Use `gofmt` for formatting
- Follow effective Go guidelines
- Use meaningful variable and function names
- Add comments for exported functions and types

### Formatting

```bash
# Format code
go fmt ./...

# Or use goimports
goimports -w .
```

### Linting

```bash
# Install golangci-lint (if not installed)
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint run
```

### Code Organization

- **Package structure**: Keep related functionality together
- **Error handling**: Always handle errors explicitly
- **Context usage**: Use context for cancellation and timeouts
- **Goroutines**: Document goroutine lifecycle and cleanup

## Adding Features

### Adding New Metrics

1. **Define metric in `internal/metrics/metrics.go`**:

```go
var myNewMetric = promauto.NewCounter(prometheus.CounterOpts{
    Name: "rtmp_my_metric_total",
    Help: "Description of my metric",
})
```

2. **Add function to update metric**:

```go
func MyMetricInc() {
    myNewMetric.Inc()
}
```

3. **Call function where needed**:

```go
metrics.MyMetricInc()
```

4. **Update web dashboard** (if needed):

Edit `internal/metrics/web.go` to display the metric.

### Adding New HTTP Endpoints

1. **Add handler function**:

```go
func HandleMyEndpoint(w http.ResponseWriter, r *http.Request) {
    // Handler logic
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("response"))
}
```

2. **Register in main.go**:

```go
mux.HandleFunc("/my-endpoint", HandleMyEndpoint)
```

### Extending RTMP Protocol

To add RTMP protocol features:

1. **Parse RTMP chunks** in `handleRTMPConnection`
2. **Handle RTMP commands** (connect, publish, play, etc.)
3. **Track stream metadata** (stream name, duration, etc.)
4. **Add protocol-specific metrics**

Example structure:

```go
func handleRTMPConnection(conn net.Conn) {
    // ... existing handshake code ...
    
    // Parse RTMP chunks
    for {
        chunk, err := parseRTMPChunk(conn)
        if err != nil {
            return
        }
        
        // Handle different chunk types
        switch chunk.Type {
        case RTMP_CHUNK_COMMAND:
            handleCommand(chunk)
        case RTMP_CHUNK_DATA:
            handleData(chunk)
        case RTMP_CHUNK_AUDIO:
            handleAudio(chunk)
        case RTMP_CHUNK_VIDEO:
            handleVideo(chunk)
        }
    }
}
```

## Debugging

### Logging

The server uses Go's standard `log` package. Add logging:

```go
log.Printf("Debug: %v", value)
log.Printf("Error: %v", err)
```

### Debugging Connections

Add connection-level logging:

```go
func handleRTMPConnection(conn net.Conn) {
    log.Printf("[DEBUG] New connection from %s", conn.RemoteAddr())
    // ... rest of handler
}
```

### Debugging Metrics

Check metrics in real-time:

```bash
# Watch metrics
watch -n 1 'curl -s http://localhost:9090/metrics | grep rtmp_connections'

# Or use dashboard
open http://localhost:9090/stats
```

### Using Delve Debugger

```bash
# Install delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug the server
dlv debug ./cmd/rtmp-server

# Or attach to running process
dlv attach <pid>
```

### Profiling

Enable Go profiling:

```go
import _ "net/http/pprof"

// In main.go, add:
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

Then profile:

```bash
# CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile

# Memory profile
go tool pprof http://localhost:6060/debug/pprof/heap

# Goroutine profile
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

## Contributing

### Development Workflow

1. **Create a feature branch**:
```bash
git checkout -b feature/my-feature
```

2. **Make changes**:
   - Write code
   - Add tests
   - Update documentation

3. **Test your changes**:
```bash
make test
make build
make run
```

4. **Commit changes**:
```bash
git add .
git commit -m "Add feature: description"
```

5. **Push and create pull request**

### Code Review Checklist

- [ ] Code compiles without errors
- [ ] Tests pass
- [ ] Code follows Go conventions
- [ ] Documentation updated
- [ ] Metrics added (if applicable)
- [ ] Error handling implemented
- [ ] No resource leaks (goroutines, connections)

### Documentation

When adding features:
1. Update `README.md` if user-facing
2. Update `docs/API.md` if API changes
3. Update `docs/ARCHITECTURE.md` if architecture changes
4. Add code comments for complex logic

### Testing Requirements

- Unit tests for new functions
- Integration tests for new features
- Manual testing with real RTMP clients
- Performance testing for high-throughput features

## Performance Optimization

### Profiling

Regularly profile the application:

```bash
# CPU profiling
go tool pprof http://localhost:6060/debug/pprof/profile

# Memory profiling
go tool pprof http://localhost:6060/debug/pprof/heap
```

### Optimization Tips

1. **Reduce allocations**: Reuse buffers where possible
2. **Minimize goroutines**: Use worker pools for high concurrency
3. **Batch operations**: Batch metric updates if possible
4. **Connection pooling**: Reuse connections where applicable
5. **Memory management**: Monitor and optimize memory usage

## Release Process

1. **Update version** (if using versioning)
2. **Update CHANGELOG** (if maintained)
3. **Run full test suite**
4. **Build and test Docker image**
5. **Tag release**
6. **Push to registry**
7. **Update deployment manifests**

## Resources

- [Go Documentation](https://golang.org/doc/)
- [Prometheus Client Go](https://github.com/prometheus/client_golang)
- [RTMP Specification](https://www.adobe.com/devnet/rtmp.html)
- [Effective Go](https://golang.org/doc/effective_go)


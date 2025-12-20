# RTMP Server

A high-performance, production-ready RTMP (Real-Time Messaging Protocol) server implementation in Go. Features comprehensive metrics, monitoring, and extensibility for accepting and processing RTMP streams.

**Author:** Emerald Jean

**License:** See [LICENSE](LICENSE) file. This software is licensed to Emerald Jean. Any use or derivative work must acknowledge Emerald Jean as one of the authors.

## Features

- Accepts RTMP connections on port 1935 (configurable via `RTMP_PORT` environment variable)
- Performs RTMP handshake
- Logs connection and stream information
- Ready for extension to process/forward/store streams

## Quick Start

The easiest way to use this project is with the Makefile:

```bash
# Show available commands
make

# Build and run locally
make build
make run

# Deploy to Kubernetes (builds, pushes, and deploys)
make docker-deploy

# View logs
make logs

# Check status
make status
```

See the [Makefile Commands](#makefile-commands) section below for all available commands.

## Building

### Local Build

```bash
cd rtmp-server
go build -o rtmp-server ./cmd/rtmp-server
```

### Docker Build

```bash
# From project root
docker build -f deploy/docker/Dockerfile.rtmp-server -t registry.kuupo.com/rtmp-server:latest rtmp-server/
```

## Deployment to Kubernetes

### 1. Build and Push Docker Image

```bash
# Make sure you're logged into the registry
docker login registry.kuupo.com

# Build and push
./rtmp-server/build-and-push.sh
```

Or manually:
```bash
cd /home/tuomas/Projects/emberchat-service
docker build -f deploy/docker/Dockerfile.rtmp-server -t registry.kuupo.com/rtmp-server:latest rtmp-server/
docker push registry.kuupo.com/rtmp-server:latest
```

### 2. Deploy to Kubernetes

```bash
export KUBECONFIG=/home/tuomas/Projects/emberchat-service/emberchat.kubeconfig.yaml

# Apply deployment and service
kubectl apply -f deploy/k8s/rtmp-server-deployment.yaml
kubectl apply -f deploy/k8s/rtmp-server-service.yaml
```

### 3. Check Status

```bash
# Check pods
kubectl get pods -l app=rtmp-server

# Check service
kubectl get svc rtmp-server

# View logs
kubectl logs -l app=rtmp-server -f
```

## Testing

Once deployed, you can test the RTMP server using `ffmpeg`:

```bash
# Publish a stream (replace with your service IP/domain)
ffmpeg -re -i input.mp4 -c copy -f flv rtmp://<rtmp-server-service-ip>:1935/live/stream
```

## Quick Reference

### Documentation

- [Architecture](docs/ARCHITECTURE.md) - System design and components
- [API Reference](docs/API.md) - HTTP endpoints and metrics
- [Deployment Guide](docs/DEPLOYMENT.md) - Deployment instructions
- [Development Guide](docs/DEVELOPMENT.md) - Development setup
- [Troubleshooting](docs/TROUBLESHOOTING.md) - Common issues
- [Contributing](docs/CONTRIBUTING.md) - Contribution guidelines

## Makefile Commands

The project includes a comprehensive Makefile with common development and deployment tasks. Run `make` or `make help` to see all available commands.

### Development Commands

- `make build` - Build the RTMP server binary locally
- `make run` - Build and run the RTMP server locally (port 1935)
- `make test` - Run tests
- `make deps` - Download and tidy Go dependencies
- `make clean` - Remove build artifacts and binary

### Docker Commands

- `make docker-build` - Build Docker image (`registry.kuupo.com/rtmp-server:latest`)
- `make docker-push` - Build and push Docker image to registry
- `make docker-deploy` - Build, push, and deploy to Kubernetes (all-in-one)

### Kubernetes Commands

- `make deploy` - Deploy to Kubernetes (using kubeconfig from `../emberchat.kubeconfig.yaml`)
- `make restart` - Restart the RTMP server deployment
- `make logs` - Show RTMP server logs (follow mode)
- `make status` - Show deployment status (pods, service, deployment)
- `make port-forward` - Port forward RTMP server to `localhost:1935`

### Example Workflows

```bash
# Local development
make build && make run

# Full Docker workflow
make docker-deploy

# Deploy and access locally
make deploy && make port-forward

# View logs while testing
make logs
```

**Note:** Kubernetes commands automatically use `../emberchat.kubeconfig.yaml` if `KUBECONFIG` is not set.

## Metrics & Monitoring

The RTMP server includes comprehensive Prometheus-compatible metrics and a human-readable web dashboard.

### Metrics Endpoints

- **Prometheus Metrics**: `http://localhost:9090/metrics`
  - Exposes all metrics in Prometheus format
  - Compatible with Prometheus scraping
  - Includes Go runtime metrics, connection stats, throughput, etc.

- **Stats Dashboard**: `http://localhost:9090/stats`
  - Human-readable web interface
  - Auto-refreshes every 5 seconds
  - Shows real-time statistics in an easy-to-read format

- **Health Check**: `http://localhost:9090/healthz`
  - Simple health check endpoint
  - Returns `200 OK` when server is healthy

### Available Metrics

**Connection Metrics:**
- `rtmp_connections_total` - Total number of RTMP connections
- `rtmp_connections_active` - Current active connections
- `rtmp_connection_duration_seconds` - Connection duration histogram

**Handshake Metrics:**
- `rtmp_handshakes_total` - Total handshake attempts
- `rtmp_handshakes_successful_total` - Successful handshakes
- `rtmp_handshakes_failed_total` - Failed handshakes

**Stream Metrics:**
- `rtmp_streams_total` - Total number of streams
- `rtmp_streams_active` - Current active streams
- `rtmp_stream_duration_seconds` - Stream duration histogram
- `rtmp_stream_minutes_total` - Cumulative minutes streamed

**Throughput Metrics:**
- `rtmp_bytes_received_total` - Total bytes received
- `rtmp_bytes_sent_total` - Total bytes sent
- `rtmp_packets_received_total` - Total packets received
- `rtmp_packets_sent_total` - Total packets sent
- `rtmp_throughput_received_bytes_per_second` - Current receive throughput
- `rtmp_throughput_sent_bytes_per_second` - Current send throughput

**Go Runtime Metrics:**
- `go_goroutines` - Number of goroutines
- `go_memstats_alloc_bytes` - Allocated heap memory
- `go_memstats_sys_bytes` - System memory
- `go_memstats_heap_alloc_bytes` - Heap allocated memory
- `go_memstats_heap_sys_bytes` - Heap system memory
- `go_memstats_heap_inuse_bytes` - Heap in-use memory
- `go_memstats_stack_inuse_bytes` - Stack in-use memory
- `go_memstats_gc_total` - Total GC cycles
- `go_memstats_gc_duration_seconds` - GC pause duration histogram

**Error Metrics:**
- `rtmp_errors_total{type="..."}` - Errors by type (handshake, read, accept, etc.)

### Accessing Metrics in Kubernetes

```bash
# Port forward to access metrics locally
kubectl port-forward svc/rtmp-server 9090:9090

# Then access:
# - Dashboard: http://localhost:9090/stats
# - Prometheus: http://localhost:9090/metrics
```

## Configuration

- `RTMP_PORT`: RTMP server port (default: 1935)
- `METRICS_PORT`: Metrics/HTTP server port (default: 9090)

## Documentation

Comprehensive documentation is available in the `docs/` directory:

- **[Architecture](docs/ARCHITECTURE.md)** - System architecture, components, and design decisions
- **[API Reference](docs/API.md)** - HTTP API endpoints and metrics reference
- **[Deployment Guide](docs/DEPLOYMENT.md)** - Local, Docker, and Kubernetes deployment instructions
- **[Development Guide](docs/DEVELOPMENT.md)** - Development setup, code style, and contributing
- **[Troubleshooting](docs/TROUBLESHOOTING.md)** - Common issues and solutions

## Architecture

The server implements a complete RTMP handshake and connection handling system with comprehensive metrics and monitoring. See [ARCHITECTURE.md](docs/ARCHITECTURE.md) for detailed architecture documentation.

**Current Features:**
- RTMP handshake implementation
- Connection lifecycle management
- Stream tracking and metrics
- Comprehensive Prometheus metrics
- Web dashboard for monitoring
- Go runtime performance tracking

**Current Limitations:**
- **RTMP Protocol**: The server currently implements the RTMP handshake and accepts connections, but does not yet fully implement RTMP protocol commands (connect, publish, etc.). This means that while connections are accepted and data is received, some RTMP clients (like FFmpeg) may fail because they expect protocol responses. This is a foundation that can be extended with full RTMP protocol support.

**Extensibility:**
The architecture is designed for easy extension to:
- Parse RTMP chunks and commands (connect, publish, play, etc.)
- Handle stream publishing and playback
- Forward streams to other services
- Store streams to disk or object storage
- Integrate with transcoding services

See [DEVELOPMENT.md](docs/DEVELOPMENT.md) for guidance on extending the server.

## License

Copyright (c) 2024 Emerald Jean

This software is licensed under a custom license. See [LICENSE](LICENSE) for full terms.

**Important:** Any use, modification, or derivative work of this software must prominently acknowledge **Emerald Jean** as one of the authors. This acknowledgment must appear in all documentation, source code headers, and published materials.

## Contributing

Contributions are welcome! Please see [DEVELOPMENT.md](docs/DEVELOPMENT.md) for development guidelines and [CONTRIBUTING.md](docs/CONTRIBUTING.md) for contribution guidelines.

**Note:** By contributing, you agree that your contributions will be licensed under the same license, and that Emerald Jean will be acknowledged as one of the authors.


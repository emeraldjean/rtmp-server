# RTMP Server

An RTMP (Real-Time Messaging Protocol) server in Go: it takes in live audio and video and passes it on to viewers, with
Prometheus metrics and a status page.

> **Not in use by EmberChat.** It was written for EmberChat's live streams. Those now run on
> [nonchalant](https://github.com/EvilUnicornLabs/nonchalant). Nothing of ours runs this server.

| | |
|---|---|
| Who uses it | nobody we know of; anybody may try it under the [license](LICENSE) |
| Where it runs | nowhere, neither in development nor live |
| What a push or a pull request starts | `ci.yml`: build, vet and tests. Nothing is released or deployed, and tags start nothing |
| How to go back | `git revert` |
| How to run it | `make build && make run` (port 1935); tests with `go test ./...`, Go 1.26 |
| Looked after by | its author; dependency updates only |

**Author:** Emerald Jean

**License:** See [LICENSE](LICENSE) file. This software is licensed to Emerald Jean. Any use or derivative work must acknowledge Emerald Jean as one of the authors.

## Features

- **RTMP**: handshake, publishing and playback (`internal/rtmp`)
- **Live Streaming**: Real-time audio and video forwarding from publishers to viewers
- **Industry Standard Compatibility**: Tested with FFmpeg and VLC clients
- **Multi-Client Support**: Handles multiple concurrent publishers and viewers
- **Comprehensive Metrics**: Prometheus metrics with detailed connection and stream statistics
- **Health Monitoring**: Built-in health checks and status endpoints
- **Configurable**: Environment-based configuration for ports and settings

### RTMP Features

- RTMP handshake and connection management
- Stream publishing (push) support
- Stream playback (pull) support
- Real-time media forwarding between publishers and viewers
- Automatic stream management and cleanup
- Connection state tracking and error handling

## Quick Start

The easiest way to use this project is with the Makefile:

```bash
# Show available commands
make

# Build and run locally
make build
make run

```

See the [Makefile Commands](#makefile-commands) section below for all available commands.

## Testing RTMP Streaming

The server supports full RTMP live streaming. Test it with industry-standard clients:

### Terminal 1: Start RTMP Server
```bash
make run
```

### Terminal 2: Publish a Stream (using FFmpeg)
```bash
# Audio-only stream
ffmpeg -f lavfi -i "sine=frequency=1000:duration=60" -f flv rtmp://localhost:1935/live/test

# Video stream
ffmpeg -f lavfi -i "testsrc=duration=60:size=640x480:rate=30" -f flv rtmp://localhost:1935/live/test
```

### Terminal 3: Play the Stream (using FFmpeg)
```bash
ffmpeg -i "rtmp://localhost:1935/live/test" -f null -
```

### Terminal 4: Play with VLC
```bash
vlc rtmp://localhost:1935/live/test
```

### Multiple Viewers
Open multiple terminals with FFmpeg/VLC players - all will receive the same live stream simultaneously.

## Building

### Local Build

```bash
cd rtmp-server
go build -o rtmp-server ./cmd/rtmp-server
```

The Docker and Kubernetes commands in the Makefile used files of an older repository that aren't here, so they don't work
from this one.

## Testing

### Integration Testing

The project includes an integration test that verifies RTMP publish and play functionality:

```bash
# Run integration test (requires ffmpeg)
make itest

# Run full CI pipeline
make ci
```

The integration test will:
- Generate a test video (`./itest.mp4`) if missing
- Start the RTMP server
- Publish a stream via ffmpeg for ~5 seconds
- Play the stream via ffmpeg while publishing
- Verify `/healthz` and `/metrics` endpoints
- Verify metrics increment (handshakes, bytes sent/received)

**Note:** If `ffmpeg` is not available, set `ALLOW_ITEST_SKIP=1` to skip the integration test.

### Manual Testing

You can also test the RTMP server manually using `ffmpeg`:

```bash
# Publish a stream (replace with your service IP/domain)
ffmpeg -re -i input.mp4 -c copy -f flv rtmp://<rtmp-server-service-ip>:1935/live/stream

# Play a stream
ffplay rtmp://<rtmp-server-service-ip>:1935/live/stream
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

The project includes a comprehensive Makefile with common development tasks. Run `make` or `make help` to see all available commands.

### Development Commands

- `make doctor` - Check environment and tool availability
- `make fmt` - Format Go code
- `make vet` - Run go vet
- `make build` - Build the RTMP server binary to `./bin/rtmp-server`
- `make run` - Build and run the RTMP server locally (port 1935)
- `make test` - Run unit tests
- `make itest` - Run integration test (requires ffmpeg)
- `make ci` - Run full CI pipeline (doctor -> fmt -> vet -> test -> build -> itest)
- `make deps` - Download and tidy Go dependencies
- `make clean` - Remove build artifacts and binary



### Example Workflows

```bash
# Local development
make build && make run
```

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

### Opening the metrics

- Dashboard: http://localhost:9090/stats
- Prometheus: http://localhost:9090/metrics

## Configuration

- `RTMP_PORT`: RTMP server port (default: 1935)
- `METRICS_PORT`: Metrics/HTTP server port (default: 9090)

## Documentation

Comprehensive documentation is available in the `docs/` directory:

- **[Architecture](docs/ARCHITECTURE.md)** - System architecture, components, and design decisions
- **[API Reference](docs/API.md)** - HTTP API endpoints and metrics reference
- **[Deployment Guide](docs/DEPLOYMENT.md)** - older deployment notes; the Docker and Kubernetes files they name aren't here
- **[Development Guide](docs/DEVELOPMENT.md)** - Development setup, code style, and contributing
- **[Troubleshooting](docs/TROUBLESHOOTING.md)** - Common issues and solutions

## Architecture

The server implements a complete RTMP live streaming server using the go-rtmp library for protocol compliance. See [ARCHITECTURE.md](docs/ARCHITECTURE.md) for detailed architecture documentation.

### Core Components

- **RTMP Protocol Handler**: Uses go-rtmp library for full RTMP protocol support
- **Stream Manager**: Manages publishers, viewers, and stream forwarding
- **Media Forwarding**: Real-time audio/video forwarding from publishers to viewers
- **Metrics System**: Comprehensive Prometheus metrics and monitoring
- **Web Dashboard**: Real-time statistics and health monitoring

### Implemented Features

- ✅ **Full RTMP Protocol**: Complete handshake, commands, and media streaming
- ✅ **Live Streaming**: Real-time media forwarding between publishers and viewers
- ✅ **Multi-Client Support**: Multiple concurrent publishers and viewers
- ✅ **Industry Compatibility**: Tested with FFmpeg, VLC, and other RTMP clients
- ✅ **Production Monitoring**: Comprehensive metrics, health checks, and dashboards

### Stream Architecture

```
Publisher → RTMP Server → Multiple Viewers
    ↓           ↓           ↓
  OnAudio()  Forwarding  RTMP Messages
  OnVideo()   Engine     (Audio/Video chunks)
```

### Extensibility

The modular design allows easy extension for:
- Stream recording and storage
- Transcoding and format conversion
- CDN integration and distribution
- Authentication and access control
- Analytics and usage tracking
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

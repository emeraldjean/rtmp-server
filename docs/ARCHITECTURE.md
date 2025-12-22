# RTMP Server Architecture

## Overview

The RTMP Server is a high-performance, production-ready Real-Time Messaging Protocol (RTMP) server implementation written in Go. It provides a foundation for accepting RTMP streams with comprehensive monitoring, metrics, and extensibility.

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    RTMP Server                               │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────┐         ┌──────────────┐                  │
│  │ RTMP Listener│         │ HTTP Server  │                  │
│  │  Port 1935   │         │  Port 9090   │                  │
│  └──────┬───────┘         └──────┬───────┘                  │
│         │                        │                           │
│         │                        │                           │
│  ┌──────▼────────────────────────▼───────┐                  │
│  │      Connection Handler                │                  │
│  │  - Handshake Processing                │                  │
│  │  - Stream Management                   │                  │
│  │  - Data Processing                     │                  │
│  └──────┬────────────────────────┬───────┘                  │
│         │                        │                           │
│         │                        │                           │
│  ┌──────▼──────┐         ┌───────▼──────┐                    │
│  │   Metrics   │         │   Logging    │                    │
│  │  Collector │         │   System     │                    │
│  └─────────────┘         └─────────────┘                    │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## Core Components

### 1. RTMP Listener

The RTMP listener accepts incoming TCP connections on port 1935 (configurable via `RTMP_PORT` environment variable). Each connection is handled in a separate goroutine for concurrent processing.

**Key Features:**
- Non-blocking connection acceptance
- Graceful shutdown handling
- Connection lifecycle tracking

### 2. Connection Handler

Each RTMP connection goes through several stages:

1. **Connection Establishment**: TCP connection accepted
2. **RTMP Handshake**: Three-way handshake (C0/C1, S0/S1/S2, C2)
3. **Stream Processing**: Data packet reception and processing
4. **Connection Termination**: Clean shutdown and resource cleanup

### 3. RTMP Handshake Protocol

The server implements the standard RTMP handshake sequence:

```
Client                          Server
  │                               │
  ├─── C0 (version) ────────────>│
  ├─── C1 (1536 bytes) ─────────>│
  │<─── S0 (version) ────────────┤
  │<─── S1 (1536 bytes) ──────────┤
  │<─── S2 (echo C1) ─────────────┤
  ├─── C2 (echo S1) ─────────────>│
  │                               │
  │  Handshake Complete           │
```

**Handshake Metrics:**
- Total attempts
- Success/failure counts
- Success rate calculation

### 4. Metrics System

The metrics system provides comprehensive observability:

**Metrics Categories:**
- **Connection Metrics**: Total connections, active connections, duration
- **Handshake Metrics**: Attempts, successes, failures
- **Stream Metrics**: Total streams, active streams, duration, cumulative minutes
- **Throughput Metrics**: Bytes/packets in/out, real-time rates
- **Go Runtime Metrics**: Goroutines, memory usage, GC statistics
- **Error Metrics**: Error counts by type

**Metrics Endpoints:**
- `/metrics` - Prometheus-compatible metrics
- `/stats` - Human-readable web dashboard
- `/healthz` - Health check endpoint

### 5. HTTP Server

The HTTP server runs on port 9090 (configurable via `METRICS_PORT`) and provides:
- Metrics endpoint for Prometheus scraping
- Web dashboard for human-readable statistics
- Health check for Kubernetes liveness/readiness probes

## Data Flow

### Connection Lifecycle

```
1. Client connects to RTMP port (1935)
   ↓
2. Server accepts connection (new goroutine)
   ↓
3. RTMP handshake initiated
   ↓
4. Handshake completed successfully
   ↓
5. Stream processing begins
   ↓
6. Data packets received and processed
   ↓
7. Connection closed (client disconnect or error)
   ↓
8. Metrics updated, resources cleaned up
```

### Metrics Collection Flow

```
1. Event occurs (connection, handshake, data, etc.)
   ↓
2. Metrics functions called (ConnectionOpened, BytesReceived, etc.)
   ↓
3. Prometheus metrics updated atomically
   ↓
4. Internal tracking updated (for throughput calculation)
   ↓
5. HTTP endpoints serve metrics on request
```

## Concurrency Model

The server uses Go's goroutines for concurrent connection handling:

- **Main goroutine**: Accepts new connections
- **Connection goroutines**: One per active connection
- **Metrics goroutines**: Background metrics collection and updates
- **HTTP server goroutine**: Handles HTTP requests

**Synchronization:**
- Mutexes for shared state (active connection counts, throughput tracking)
- Atomic operations for Prometheus metrics
- Channels for graceful shutdown coordination

## Memory Management

The server is designed for efficient memory usage:

- **Connection buffers**: 4KB per connection (configurable)
- **Goroutine management**: Automatic cleanup on connection close
- **Metrics storage**: Efficient Prometheus metric storage
- **Go runtime**: Leverages Go's garbage collector

## Extensibility Points

The architecture is designed for easy extension:

1. **Stream Processing**: Extend `handleRTMPConnection` to parse RTMP chunks
2. **Stream Storage**: Add storage backends (disk, S3, etc.)
3. **Stream Forwarding**: Add forwarding to other RTMP servers or services
4. **Authentication**: Add connection-level authentication
5. **Transcoding**: Integrate transcoding services
6. **Custom Metrics**: Add domain-specific metrics

## Performance Considerations

- **Connection Handling**: Non-blocking I/O with goroutines
- **Metrics Collection**: Efficient Prometheus metric updates
- **Throughput Calculation**: 1-second sampling interval
- **Memory Usage**: Minimal allocations per connection
- **GC Pressure**: Designed to minimize garbage collection

## Security Considerations

- **Network Security**: Currently accepts all connections (add authentication as needed)
- **Resource Limits**: Kubernetes resource limits prevent resource exhaustion
- **Error Handling**: Comprehensive error tracking and logging
- **Graceful Shutdown**: Prevents data loss during shutdown

## Deployment Architecture

### Kubernetes Deployment

```
┌─────────────────────────────────────────┐
│         Kubernetes Cluster               │
│                                          │
│  ┌──────────────────────────────────┐   │
│  │      RTMP Server Deployment      │   │
│  │                                  │   │
│  │  ┌────────────────────────────┐ │   │
│  │  │   RTMP Server Pod          │ │   │
│  │  │  - RTMP: 1935               │ │   │
│  │  │  - Metrics: 9090            │ │   │
│  │  └────────────────────────────┘ │   │
│  │                                  │   │
│  └──────────────────────────────────┘   │
│                                          │
│  ┌──────────────────────────────────┐   │
│  │      RTMP Server Service         │   │
│  │  - ClusterIP                     │   │
│  │  - Port 1935 (RTMP)              │   │
│  │  - Port 9090 (Metrics)           │   │
│  └──────────────────────────────────┘   │
│                                          │
└──────────────────────────────────────────┘
```

## Future Enhancements

Potential areas for future development:

1. **RTMP Chunk Parsing**: Full RTMP protocol implementation
2. **Stream Recording**: Record streams to disk or object storage
3. **Stream Playback**: Serve recorded streams via RTMP
4. **Multi-Protocol Support**: HLS, DASH, WebRTC
5. **Load Balancing**: Multi-instance support with load balancing
6. **Authentication**: Token-based or key-based authentication
7. **Rate Limiting**: Per-connection or per-IP rate limiting
8. **Stream Analytics**: Advanced analytics and reporting






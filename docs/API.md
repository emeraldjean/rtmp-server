# RTMP Server API Documentation

## HTTP API Endpoints

The RTMP server exposes an HTTP API on port 9090 (configurable via `METRICS_PORT` environment variable) for metrics, monitoring, and health checks.

### Health Check

**Endpoint:** `GET /healthz`

**Description:** Simple health check endpoint for Kubernetes liveness and readiness probes.

**Response:**
- **Status Code:** `200 OK`
- **Body:** `ok`

**Example:**
```bash
curl http://localhost:9090/healthz
# Response: ok
```

### Prometheus Metrics

**Endpoint:** `GET /metrics`

**Description:** Exposes all metrics in Prometheus format for scraping by Prometheus or compatible monitoring systems.

**Response:**
- **Status Code:** `200 OK`
- **Content-Type:** `text/plain; version=0.0.4; charset=utf-8`
- **Body:** Prometheus metrics in text format

**Example:**
```bash
curl http://localhost:9090/metrics
```

**Sample Output:**
```
# HELP rtmp_connections_total Total number of RTMP connections
# TYPE rtmp_connections_total counter
rtmp_connections_total 42

# HELP rtmp_connections_active Number of active RTMP connections
# TYPE rtmp_connections_active gauge
rtmp_connections_active 3

# HELP rtmp_handshakes_total Total number of RTMP handshakes attempted
# TYPE rtmp_handshakes_total counter
rtmp_handshakes_total 40
...
```

### Statistics Dashboard

**Endpoint:** `GET /stats`

**Description:** Human-readable web dashboard displaying real-time statistics. Auto-refreshes every 5 seconds.

**Response:**
- **Status Code:** `200 OK`
- **Content-Type:** `text/html; charset=utf-8`
- **Body:** HTML page with statistics

**Example:**
```bash
# Open in browser
open http://localhost:9090/stats

# Or curl
curl http://localhost:9090/stats
```

## Metrics Reference

### Connection Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `rtmp_connections_total` | Counter | Total number of RTMP connections since server start |
| `rtmp_connections_active` | Gauge | Current number of active RTMP connections |
| `rtmp_connection_duration_seconds` | Histogram | Distribution of connection durations in seconds |

### Handshake Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `rtmp_handshakes_total` | Counter | Total number of handshake attempts |
| `rtmp_handshakes_successful_total` | Counter | Total number of successful handshakes |
| `rtmp_handshakes_failed_total` | Counter | Total number of failed handshakes |

### Stream Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `rtmp_streams_total` | Counter | Total number of streams since server start |
| `rtmp_streams_active` | Gauge | Current number of active streams |
| `rtmp_stream_duration_seconds` | Histogram | Distribution of stream durations in seconds |
| `rtmp_stream_minutes_total` | Counter | Cumulative total minutes streamed |

### Throughput Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `rtmp_bytes_received_total` | Counter | Total bytes received from all connections |
| `rtmp_bytes_sent_total` | Counter | Total bytes sent to all connections |
| `rtmp_packets_received_total` | Counter | Total packets received |
| `rtmp_packets_sent_total` | Counter | Total packets sent |
| `rtmp_throughput_received_bytes_per_second` | Gauge | Current receive throughput in bytes/second |
| `rtmp_throughput_sent_bytes_per_second` | Gauge | Current send throughput in bytes/second |

### Go Runtime Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `go_goroutines` | Gauge | Number of goroutines |
| `go_memstats_alloc_bytes` | Gauge | Bytes of allocated heap objects |
| `go_memstats_sys_bytes` | Gauge | Bytes of memory obtained from OS |
| `go_memstats_heap_alloc_bytes` | Gauge | Bytes of allocated heap objects |
| `go_memstats_heap_sys_bytes` | Gauge | Bytes of heap memory obtained from OS |
| `go_memstats_heap_inuse_bytes` | Gauge | Bytes in in-use spans |
| `go_memstats_stack_inuse_bytes` | Gauge | Bytes in stack spans |
| `go_memstats_gc_total` | Counter | Total number of GC cycles |
| `go_memstats_gc_duration_seconds` | Histogram | Duration of GC pauses in seconds |

### Error Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `rtmp_errors_total{type="..."}` | Counter | Total errors by type (handshake, read, accept, etc.) |

## RTMP Protocol

### Connection Endpoint

**Protocol:** RTMP over TCP  
**Port:** 1935 (configurable via `RTMP_PORT`)

### Handshake Sequence

1. **C0/C1**: Client sends version byte (C0) and 1536 bytes of data (C1)
2. **S0/S1/S2**: Server responds with version (S0), 1536 bytes (S1), and echoes C1 (S2)
3. **C2**: Client echoes S1 (1536 bytes)
4. **Verification**: Server verifies C2 matches S1

### Stream Processing

After successful handshake, the server:
- Accepts data packets from the client
- Tracks bytes and packets received
- Logs connection and stream information
- Updates metrics in real-time

## Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `RTMP_PORT` | `1935` | TCP port for RTMP connections |
| `METRICS_PORT` | `9090` | TCP port for HTTP metrics API |

### Example Configuration

```bash
# Set custom ports
export RTMP_PORT=1935
export METRICS_PORT=9090

# Run server
./rtmp-server
```

## Prometheus Scraping Configuration

To scrape metrics with Prometheus, add this to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'rtmp-server'
    static_configs:
      - targets: ['rtmp-server:9090']
    metrics_path: '/metrics'
    scrape_interval: 15s
```

## Grafana Dashboard

You can create Grafana dashboards using the metrics above. Example queries:

**Active Connections:**
```
rtmp_connections_active
```

**Connection Rate:**
```
rate(rtmp_connections_total[5m])
```

**Handshake Success Rate:**
```
rate(rtmp_handshakes_successful_total[5m]) / rate(rtmp_handshakes_total[5m]) * 100
```

**Throughput:**
```
rtmp_throughput_received_bytes_per_second
rtmp_throughput_sent_bytes_per_second
```

**Memory Usage:**
```
go_memstats_heap_inuse_bytes
```

## Error Handling

The server tracks errors by type:
- `handshake` - Handshake failures
- `read` - Read errors from connections
- `accept` - Connection acceptance errors

Errors are exposed via the `rtmp_errors_total` metric with a `type` label.






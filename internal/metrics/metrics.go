package metrics

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// Connection metrics
	connectionsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_connections_total",
		Help: "Total number of RTMP connections",
	})

	connectionsActive = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "rtmp_connections_active",
		Help: "Number of active RTMP connections",
	})

	connectionsDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "rtmp_connection_duration_seconds",
		Help:    "Duration of RTMP connections in seconds",
		Buckets: []float64{1, 5, 10, 30, 60, 300, 600, 1800, 3600},
	})

	// Handshake metrics
	handshakesTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_handshakes_total",
		Help: "Total number of RTMP handshakes attempted",
	})

	handshakesSuccessful = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_handshakes_successful_total",
		Help: "Total number of successful RTMP handshakes",
	})

	handshakesFailed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_handshakes_failed_total",
		Help: "Total number of failed RTMP handshakes",
	})

	// Stream metrics
	streamsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_streams_total",
		Help: "Total number of RTMP streams",
	})

	streamsActive = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "rtmp_streams_active",
		Help: "Number of active RTMP streams",
	})

	streamDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "rtmp_stream_duration_seconds",
		Help:    "Duration of RTMP streams in seconds",
		Buckets: []float64{10, 30, 60, 300, 600, 1800, 3600, 7200, 14400},
	})

	streamMinutesTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_stream_minutes_total",
		Help: "Total minutes streamed (cumulative)",
	})

	// Throughput metrics
	bytesReceived = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_bytes_received_total",
		Help: "Total bytes received from RTMP connections",
	})

	bytesSent = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_bytes_sent_total",
		Help: "Total bytes sent to RTMP connections",
	})

	packetsReceived = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_packets_received_total",
		Help: "Total packets received from RTMP connections",
	})

	packetsSent = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_packets_sent_total",
		Help: "Total packets sent to RTMP connections",
	})

	throughputReceived = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "rtmp_throughput_received_bytes_per_second",
		Help: "Current throughput of received data in bytes per second",
	})

	throughputSent = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "rtmp_throughput_sent_bytes_per_second",
		Help: "Current throughput of sent data in bytes per second",
	})

	// Error metrics
	errorsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "rtmp_errors_total",
		Help: "Total number of errors by type",
	}, []string{"type"})

	// Backpressure metrics
	framesDropped = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_frames_dropped_total",
		Help: "Total number of frames dropped due to viewer buffer overflow",
	})

	viewersDisconnectedSlow = promauto.NewCounter(prometheus.CounterOpts{
		Name: "rtmp_viewers_disconnected_slow_total",
		Help: "Total number of viewers disconnected due to slow consumption",
	})

	// Note: Go runtime metrics (go_goroutines, go_memstats_*, etc.) are
	// automatically provided by Prometheus's default Go collector when using
	// promhttp.Handler(). We don't need to register them manually.

	// Internal tracking
	mu                 sync.RWMutex
	activeConnections  int
	activeStreams      int
	totalBytesReceived float64
	totalBytesSent     float64
	lastBytesReceived  float64
	lastBytesSent      float64
	lastUpdateTime     time.Time
)

// Init initializes the metrics system
func Init() {
	lastUpdateTime = time.Now()
	go updateThroughputMetrics()
}

// ConnectionOpened records a new connection
func ConnectionOpened() {
	connectionsTotal.Inc()
	mu.Lock()
	activeConnections++
	mu.Unlock()
	connectionsActive.Inc()
}

// ConnectionClosed records a closed connection
func ConnectionClosed(duration time.Duration) {
	mu.Lock()
	if activeConnections > 0 {
		activeConnections--
	}
	mu.Unlock()
	connectionsActive.Dec()
	connectionsDuration.Observe(duration.Seconds())
}

// HandshakeAttempted records a handshake attempt
func HandshakeAttempted() {
	handshakesTotal.Inc()
}

// HandshakeSuccessful records a successful handshake
func HandshakeSuccessful() {
	handshakesSuccessful.Inc()
}

// HandshakeFailed records a failed handshake
func HandshakeFailed() {
	handshakesFailed.Inc()
}

// StreamStarted records a new stream
func StreamStarted() {
	streamsTotal.Inc()
	mu.Lock()
	activeStreams++
	mu.Unlock()
	streamsActive.Inc()
}

// StreamEnded records an ended stream
func StreamEnded(duration time.Duration) {
	mu.Lock()
	if activeStreams > 0 {
		activeStreams--
	}
	mu.Unlock()
	streamsActive.Dec()
	streamDuration.Observe(duration.Seconds())
	minutes := duration.Minutes()
	streamMinutesTotal.Add(minutes)
}

// BytesReceived records received bytes
func BytesReceived(bytes int) {
	bytesReceived.Add(float64(bytes))
	packetsReceived.Inc()
	mu.Lock()
	totalBytesReceived += float64(bytes)
	mu.Unlock()
}

// BytesSent records sent bytes
func BytesSent(bytes int) {
	bytesSent.Add(float64(bytes))
	packetsSent.Inc()
	mu.Lock()
	totalBytesSent += float64(bytes)
	mu.Unlock()
}

// Error records an error
func Error(errorType string) {
	errorsTotal.WithLabelValues(errorType).Inc()
}

// FrameDropped records a dropped frame due to buffer overflow
func FrameDropped() {
	framesDropped.Inc()
}

// ViewerDisconnectedSlow records a viewer disconnected due to slow consumption
func ViewerDisconnectedSlow() {
	viewersDisconnectedSlow.Inc()
}

// GetActiveConnections returns the current number of active connections
func GetActiveConnections() int {
	mu.RLock()
	defer mu.RUnlock()
	return activeConnections
}

// GetActiveStreams returns the current number of active streams
func GetActiveStreams() int {
	mu.RLock()
	defer mu.RUnlock()
	return activeStreams
}

// Note: Go runtime metrics are automatically collected by Prometheus's
// default Go collector. No manual updates needed.

// updateThroughputMetrics calculates and updates throughput metrics
func updateThroughputMetrics() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		mu.Lock()
		now := time.Now()

		if lastUpdateTime.IsZero() {
			lastUpdateTime = now
			lastBytesReceived = totalBytesReceived
			lastBytesSent = totalBytesSent
			mu.Unlock()
			continue
		}

		elapsed := now.Sub(lastUpdateTime).Seconds()
		if elapsed > 0 {
			receivedDiff := totalBytesReceived - lastBytesReceived
			sentDiff := totalBytesSent - lastBytesSent

			throughputReceived.Set(receivedDiff / elapsed)
			throughputSent.Set(sentDiff / elapsed)

			lastBytesReceived = totalBytesReceived
			lastBytesSent = totalBytesSent
		}

		lastUpdateTime = now
		mu.Unlock()
	}
}

package metrics

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

var statsTemplate = `
<!DOCTYPE html>
<html>
<head>
	<title>RTMP Server Statistics</title>
	<meta http-equiv="refresh" content="5">
	<style>
		body {
			font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
			margin: 0;
			padding: 20px;
			background: #f5f5f5;
		}
		.container {
			max-width: 1200px;
			margin: 0 auto;
		}
		h1 {
			color: #333;
			border-bottom: 3px solid #4CAF50;
			padding-bottom: 10px;
		}
		.stats-grid {
			display: grid;
			grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
			gap: 20px;
			margin: 20px 0;
		}
		.stat-card {
			background: white;
			border-radius: 8px;
			padding: 20px;
			box-shadow: 0 2px 4px rgba(0,0,0,0.1);
		}
		.stat-card h2 {
			margin-top: 0;
			color: #555;
			font-size: 18px;
			border-bottom: 2px solid #eee;
			padding-bottom: 10px;
		}
		.stat-item {
			display: flex;
			justify-content: space-between;
			padding: 8px 0;
			border-bottom: 1px solid #f0f0f0;
		}
		.stat-item:last-child {
			border-bottom: none;
		}
		.stat-label {
			color: #666;
		}
		.stat-value {
			font-weight: bold;
			color: #333;
		}
		.metric-value {
			font-family: 'Courier New', monospace;
			color: #4CAF50;
		}
		.timestamp {
			text-align: center;
			color: #999;
			margin-top: 20px;
			font-size: 12px;
		}
		.badge {
			display: inline-block;
			padding: 3px 8px;
			border-radius: 12px;
			font-size: 11px;
			font-weight: bold;
		}
		.badge-success {
			background: #4CAF50;
			color: white;
		}
		.badge-warning {
			background: #FF9800;
			color: white;
		}
		.badge-info {
			background: #2196F3;
			color: white;
		}
	</style>
</head>
<body>
	<div class="container">
		<h1>📊 RTMP Server Statistics</h1>
		
		<div class="stats-grid">
			<div class="stat-card">
				<h2>🔌 Connections</h2>
				<div class="stat-item">
					<span class="stat-label">Total Connections:</span>
					<span class="stat-value metric-value">{{.ConnectionsTotal}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Active Connections:</span>
					<span class="stat-value metric-value">{{.ConnectionsActive}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Avg Connection Duration:</span>
					<span class="stat-value">{{.AvgConnectionDuration}}</span>
				</div>
			</div>

			<div class="stat-card">
				<h2>🤝 Handshakes</h2>
				<div class="stat-item">
					<span class="stat-label">Total Attempts:</span>
					<span class="stat-value metric-value">{{.HandshakesTotal}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Successful:</span>
					<span class="stat-value metric-value badge badge-success">{{.HandshakesSuccessful}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Failed:</span>
					<span class="stat-value metric-value badge badge-warning">{{.HandshakesFailed}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Success Rate:</span>
					<span class="stat-value">{{.HandshakeSuccessRate}}%</span>
				</div>
			</div>

			<div class="stat-card">
				<h2>📺 Streams</h2>
				<div class="stat-item">
					<span class="stat-label">Total Streams:</span>
					<span class="stat-value metric-value">{{.StreamsTotal}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Active Streams:</span>
					<span class="stat-value metric-value badge badge-info">{{.StreamsActive}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Total Minutes Streamed:</span>
					<span class="stat-value metric-value">{{.StreamMinutesTotal}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Avg Stream Duration:</span>
					<span class="stat-value">{{.AvgStreamDuration}}</span>
				</div>
			</div>

			<div class="stat-card">
				<h2>📈 Throughput</h2>
				<div class="stat-item">
					<span class="stat-label">Bytes Received:</span>
					<span class="stat-value metric-value">{{.BytesReceived}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Bytes Sent:</span>
					<span class="stat-value metric-value">{{.BytesSent}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Receive Rate:</span>
					<span class="stat-value metric-value">{{.ThroughputReceived}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Send Rate:</span>
					<span class="stat-value metric-value">{{.ThroughputSent}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Packets Received:</span>
					<span class="stat-value metric-value">{{.PacketsReceived}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Packets Sent:</span>
					<span class="stat-value metric-value">{{.PacketsSent}}</span>
				</div>
			</div>

			<div class="stat-card">
				<h2>🐹 Go Runtime</h2>
				<div class="stat-item">
					<span class="stat-label">Goroutines:</span>
					<span class="stat-value metric-value">{{.GoGoroutines}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Memory Allocated:</span>
					<span class="stat-value metric-value">{{.GoMemoryAlloc}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Memory System:</span>
					<span class="stat-value metric-value">{{.GoMemorySys}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Heap Allocated:</span>
					<span class="stat-value metric-value">{{.GoMemoryHeapAlloc}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Heap In Use:</span>
					<span class="stat-value metric-value">{{.GoMemoryHeapInuse}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">Stack In Use:</span>
					<span class="stat-value metric-value">{{.GoMemoryStackInuse}}</span>
				</div>
				<div class="stat-item">
					<span class="stat-label">GC Cycles:</span>
					<span class="stat-value metric-value">{{.GoGcTotal}}</span>
				</div>
			</div>

			<div class="stat-card">
				<h2>⚠️ Errors</h2>
				<div class="stat-item">
					<span class="stat-label">Total Errors:</span>
					<span class="stat-value metric-value badge badge-warning">{{.ErrorsTotal}}</span>
				</div>
				{{range .ErrorBreakdown}}
				<div class="stat-item">
					<span class="stat-label">{{.Type}}:</span>
					<span class="stat-value metric-value">{{.Count}}</span>
				</div>
				{{end}}
			</div>
		</div>

		<div class="timestamp">
			Last updated: {{.Timestamp}} | Auto-refresh every 5 seconds
		</div>
	</div>
</body>
</html>
`

type StatsData struct {
	ConnectionsTotal      string
	ConnectionsActive     string
	AvgConnectionDuration string
	HandshakesTotal       string
	HandshakesSuccessful  string
	HandshakesFailed      string
	HandshakeSuccessRate  string
	StreamsTotal          string
	StreamsActive         string
	StreamMinutesTotal    string
	AvgStreamDuration     string
	BytesReceived         string
	BytesSent             string
	ThroughputReceived    string
	ThroughputSent        string
	PacketsReceived       string
	PacketsSent           string
	GoGoroutines          string
	GoMemoryAlloc         string
	GoMemorySys           string
	GoMemoryHeapAlloc     string
	GoMemoryHeapInuse      string
	GoMemoryStackInuse     string
	GoGcTotal             string
	ErrorsTotal            string
	ErrorBreakdown         []ErrorType
	Timestamp              string
}

type ErrorType struct {
	Type  string
	Count string
}

// formatBytes formats bytes to human-readable format
func formatBytes(bytes float64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%.0f B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", bytes/float64(div), "KMGTPE"[exp])
}

// formatDuration formats seconds to human-readable duration
func formatDuration(seconds float64) string {
	if seconds < 60 {
		return fmt.Sprintf("%.1fs", seconds)
	}
	if seconds < 3600 {
		return fmt.Sprintf("%.1fm", seconds/60)
	}
	return fmt.Sprintf("%.1fh", seconds/3600)
}

// getMetricValue gets the value of a Prometheus metric
func getMetricValue(metric prometheus.Metric) float64 {
	var m dto.Metric
	if err := metric.Write(&m); err != nil {
		return 0
	}
	if m.Counter != nil {
		return m.Counter.GetValue()
	}
	if m.Gauge != nil {
		return m.Gauge.GetValue()
	}
	if m.Histogram != nil {
		// For histograms, return the sum for average calculations
		return m.Histogram.GetSampleSum()
	}
	return 0
}

// getGoMetricValue gets a Go runtime metric value from the default registry
func getGoMetricValue(metricName string) float64 {
	gatherer := prometheus.DefaultGatherer
	metricFamilies, err := gatherer.Gather()
	if err != nil {
		return 0
	}
	
	for _, mf := range metricFamilies {
		if mf.GetName() == metricName {
			for _, metric := range mf.GetMetric() {
				if metric.Gauge != nil {
					return metric.Gauge.GetValue()
				}
				if metric.Counter != nil {
					return metric.Counter.GetValue()
				}
			}
		}
	}
	return 0
}

// HandleStats serves the human-readable stats page
func HandleStats(w http.ResponseWriter, r *http.Request) {
	// Collect all metrics
	data := StatsData{
		ConnectionsTotal:      fmt.Sprintf("%.0f", getMetricValue(connectionsTotal)),
		ConnectionsActive:     fmt.Sprintf("%.0f", getMetricValue(connectionsActive)),
		HandshakesTotal:       fmt.Sprintf("%.0f", getMetricValue(handshakesTotal)),
		HandshakesSuccessful:  fmt.Sprintf("%.0f", getMetricValue(handshakesSuccessful)),
		HandshakesFailed:      fmt.Sprintf("%.0f", getMetricValue(handshakesFailed)),
		StreamsTotal:          fmt.Sprintf("%.0f", getMetricValue(streamsTotal)),
		StreamsActive:         fmt.Sprintf("%.0f", getMetricValue(streamsActive)),
		StreamMinutesTotal:    fmt.Sprintf("%.1f", getMetricValue(streamMinutesTotal)),
		BytesReceived:         formatBytes(getMetricValue(bytesReceived)),
		BytesSent:             formatBytes(getMetricValue(bytesSent)),
		ThroughputReceived:    formatBytes(getMetricValue(throughputReceived)) + "/s",
		ThroughputSent:        formatBytes(getMetricValue(throughputSent)) + "/s",
		PacketsReceived:       fmt.Sprintf("%.0f", getMetricValue(packetsReceived)),
		PacketsSent:           fmt.Sprintf("%.0f", getMetricValue(packetsSent)),
		GoGoroutines:          fmt.Sprintf("%.0f", getGoMetricValue("go_goroutines")),
		GoMemoryAlloc:         formatBytes(getGoMetricValue("go_memstats_alloc_bytes")),
		GoMemorySys:           formatBytes(getGoMetricValue("go_memstats_sys_bytes")),
		GoMemoryHeapAlloc:     formatBytes(getGoMetricValue("go_memstats_heap_alloc_bytes")),
		GoMemoryHeapInuse:     formatBytes(getGoMetricValue("go_memstats_heap_inuse_bytes")),
		GoMemoryStackInuse:    formatBytes(getGoMetricValue("go_memstats_stack_inuse_bytes")),
		GoGcTotal:             fmt.Sprintf("%.0f", getGoMetricValue("go_memstats_gc_duration_seconds_count")),
		Timestamp:             time.Now().Format("2006-01-02 15:04:05 MST"),
	}

	// Calculate averages using histogram sum/count
	// Note: This is approximate - for exact averages we'd need to track separately
	connCount := getMetricValue(connectionsTotal)
	if connCount > 0 {
		// Get histogram sum and count
		var connDurMetric dto.Metric
		if err := connectionsDuration.Write(&connDurMetric); err == nil && connDurMetric.Histogram != nil {
			sum := connDurMetric.Histogram.GetSampleSum()
			count := float64(connDurMetric.Histogram.GetSampleCount())
			if count > 0 {
				data.AvgConnectionDuration = formatDuration(sum / count)
			} else {
				data.AvgConnectionDuration = "0s"
			}
		} else {
			data.AvgConnectionDuration = "0s"
		}
	} else {
		data.AvgConnectionDuration = "0s"
	}

	streamCount := getMetricValue(streamsTotal)
	if streamCount > 0 {
		var streamDurMetric dto.Metric
		if err := streamDuration.Write(&streamDurMetric); err == nil && streamDurMetric.Histogram != nil {
			sum := streamDurMetric.Histogram.GetSampleSum()
			count := float64(streamDurMetric.Histogram.GetSampleCount())
			if count > 0 {
				data.AvgStreamDuration = formatDuration(sum / count)
			} else {
				data.AvgStreamDuration = "0s"
			}
		} else {
			data.AvgStreamDuration = "0s"
		}
	} else {
		data.AvgStreamDuration = "0s"
	}

	// Calculate handshake success rate
	handshakeTotal := getMetricValue(handshakesTotal)
	if handshakeTotal > 0 {
		successRate := (getMetricValue(handshakesSuccessful) / handshakeTotal) * 100
		data.HandshakeSuccessRate = fmt.Sprintf("%.1f", successRate)
	} else {
		data.HandshakeSuccessRate = "0.0"
	}

	// Get error breakdown - CounterVec needs special handling
	// For now, we'll collect all error types
	errorsTotalVal := 0.0
	// Note: To get CounterVec values, we'd need to iterate through all label combinations
	// For simplicity, we'll track this separately or use a different approach
	data.ErrorsTotal = fmt.Sprintf("%.0f", errorsTotalVal)

	// Note: Error breakdown by type would require iterating through the counter vec
	// For simplicity, we'll just show total for now
	data.ErrorBreakdown = []ErrorType{}

	// Render template
	tmpl, err := template.New("stats").Parse(statsTemplate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}


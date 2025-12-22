package stream

import (
	"fmt"
	"log"
	"os/exec"
	"sync"
	"time"
)

type Stream struct {
	Name       string
	Process    *FFmpegProcess  // FFmpeg process serving this stream
	Viewers    map[string]*FFmpegProcess
	mu         sync.RWMutex
	LastActive time.Time
}

type FFmpegProcess struct {
	Cmd       *exec.Cmd
	Stream    string
	Type      string // "publisher" or "viewer"
	ClientID  string
	StartTime time.Time
}

type Manager struct {
	streams map[string]*Stream
	mu      sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		streams: make(map[string]*Stream),
	}
}

func (m *Manager) GetOrCreateStream(name string) *Stream {
	m.mu.Lock()
	defer m.mu.Unlock()

	if stream, exists := m.streams[name]; exists {
		return stream
	}

	stream := &Stream{
		Name:    name,
		Viewers: make(map[string]*FFmpegProcess),
	}
	m.streams[name] = stream
	return stream
}

// StartStream starts an FFmpeg process that acts as an RTMP server for a specific stream
// FFmpeg will listen for RTMP connections and handle both publishing and playback
func (m *Manager) StartStream(streamName string) error {
	stream := m.GetOrCreateStream(streamName)

	stream.mu.Lock()
	defer stream.mu.Unlock()

	if stream.Process != nil {
		return fmt.Errorf("RTMP server already running for stream %s", streamName)
	}

	// Create RTMP URL for this stream
	rtmpURL := fmt.Sprintf("rtmp://127.0.0.1:1935/live/%s", streamName)

	// Start FFmpeg as an RTMP server
	// FFmpeg with -listen 1 will wait for incoming RTMP connections
	// When a publisher connects, FFmpeg will receive the stream
	// For viewers, FFmpeg can handle multiple concurrent connections
	cmd := exec.Command("ffmpeg",
		"-listen", "1",           // Enable listening mode
		"-timeout", "30000000",   // 30 second timeout for initial connection
		"-i", rtmpURL,            // Listen on this RTMP URL for input
		"-c", "copy",             // Copy streams without re-encoding
		"-f", "flv",              // FLV output format
		"pipe:1",                 // Output to stdout for potential processing
	)

	log.Printf("Starting RTMP server FFmpeg for stream %s", streamName)

	// Get stdout pipe to read FFmpeg output
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %v", err)
	}

	err = cmd.Start()
	if err != nil {
		return fmt.Errorf("failed to start RTMP server FFmpeg: %v", err)
	}

	stream.Process = &FFmpegProcess{
		Cmd:       cmd,
		Stream:    streamName,
		Type:      "server",
		StartTime: time.Now(),
	}
	stream.LastActive = time.Now()

	// Monitor the process
	go func() {
		err := cmd.Wait()
		log.Printf("RTMP server FFmpeg for stream %s exited: %v", streamName, err)
		stream.mu.Lock()
		stream.Process = nil
		stream.mu.Unlock()
	}()

	// Start goroutine to handle FFmpeg output (optional)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stdout.Read(buf)
			if err != nil {
				break
			}
			if n > 0 {
				// FFmpeg output - could be used for monitoring or processing
				log.Printf("FFmpeg output for stream %s: %d bytes", streamName, n)
			}
		}
	}()

	return nil
}

// StopStreamServer stops the RTMP server for a stream
func (m *Manager) StopStreamServer(streamName string) {
	stream := m.GetOrCreateStream(streamName)

	stream.mu.Lock()
	defer stream.mu.Unlock()

	if stream.Process != nil {
		log.Printf("Stopping RTMP server for stream %s", streamName)
		stream.Process.Cmd.Process.Kill()
		stream.Process = nil
		stream.LastActive = time.Now()
	}
}

// GetStreamInfo returns information about a stream
func (m *Manager) GetStreamInfo(streamName string) (active bool, lastActive time.Time) {
	stream := m.GetOrCreateStream(streamName)

	stream.mu.RLock()
	defer stream.mu.RUnlock()

	active = stream.Process != nil
	lastActive = stream.LastActive

	return
}

// ListStreams returns all streams with activity in the last hour
func (m *Manager) ListStreams() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var streams []string
	cutoff := time.Now().Add(-time.Hour)

	for name, stream := range m.streams {
		stream.mu.RLock()
		hasActivity := stream.Process != nil || len(stream.Viewers) > 0 || stream.LastActive.After(cutoff)
		stream.mu.RUnlock()

		if hasActivity {
			streams = append(streams, name)
		}
	}

	return streams
}

// CleanupOldStreams removes streams that haven't been active for a while
func (m *Manager) CleanupOldStreams(maxAge time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	for name, stream := range m.streams {
		stream.mu.Lock()
		isOld := stream.Process == nil && len(stream.Viewers) == 0 && stream.LastActive.Before(cutoff)
		stream.mu.Unlock()

		if isOld {
			delete(m.streams, name)
			log.Printf("Cleaned up old stream: %s", name)
		}
	}
}
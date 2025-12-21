package stream

import (
	"log"
	"sync"
	"time"
)

const (
	// ViewerBufferSize is the maximum number of frames to buffer per viewer
	// If buffer is full, frames are dropped (overflow policy)
	ViewerBufferSize = 100
)

// Stream represents an active RTMP stream
type Stream struct {
	Name      string
	Publisher *Publisher
	Viewers   map[*Viewer]bool
	Mu        sync.RWMutex // Exported for access from main package
	CreatedAt time.Time
}

// Publisher represents a client publishing a stream
type Publisher struct {
	StreamName  string
	ChunkStream interface{} // *rtmp.ChunkStream (use interface{} to avoid circular import)
	LastData    time.Time
}

// ViewerFrame represents a frame to be sent to a viewer
type ViewerFrame struct {
	ChunkStreamID uint32
	Header        interface{} // *rtmp.ChunkMessageHeader
	Payload       []byte
}

// WriteFrameFunc is a function that writes a frame to the chunk stream
type WriteFrameFunc func(chunkStreamID uint32, header interface{}, payload []byte) error

// MediaSender interface for sending media data (avoids circular imports)
type MediaSender interface {
	SendAudio(timestamp uint32, payload []byte) error
	SendVideo(timestamp uint32, payload []byte) error
}

// Viewer represents a client viewing a stream
type Viewer struct {
	StreamName  string
	MediaSender MediaSender // Interface for sending media data
	ConnectedAt time.Time
}

// Manager manages all active streams
type Manager struct {
	streams map[string]*Stream
	mu      sync.RWMutex
}

// NewManager creates a new stream manager
func NewManager() *Manager {
	return &Manager{
		streams: make(map[string]*Stream),
	}
}

// GetOrCreateStream gets an existing stream or creates a new one
func (m *Manager) GetOrCreateStream(name string) *Stream {
	m.mu.Lock()
	defer m.mu.Unlock()

	stream, exists := m.streams[name]
	if !exists {
		stream = &Stream{
			Name:      name,
			Viewers:   make(map[*Viewer]bool),
			CreatedAt: time.Now(),
		}
		m.streams[name] = stream
	}
	return stream
}

// GetStream gets an existing stream
func (m *Manager) GetStream(name string) *Stream {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.streams[name]
}

// HasPublisher checks if a stream has a publisher
func (m *Manager) HasPublisher(streamName string) bool {
	stream := m.GetStream(streamName)
	return stream != nil && stream.Publisher != nil
}

// SetPublisher sets the publisher for a stream
func (m *Manager) SetPublisher(streamName string, publisher *Publisher) {
	stream := m.GetOrCreateStream(streamName)
	stream.Mu.Lock()
	defer stream.Mu.Unlock()
	stream.Publisher = publisher
}

// NewViewer creates a new viewer
func NewViewer(streamName string, mediaSender MediaSender) *Viewer {
	return &Viewer{
		StreamName:  streamName,
		MediaSender: mediaSender,
		ConnectedAt: time.Now(),
	}
}


// AddViewer adds a viewer to a stream
func (m *Manager) AddViewer(streamName string, viewer *Viewer) {
	stream := m.GetOrCreateStream(streamName)
	stream.Mu.Lock()
	defer stream.Mu.Unlock()
	stream.Viewers[viewer] = true
}

// RemoveViewer removes a viewer from a stream
func (m *Manager) RemoveViewer(streamName string, viewer *Viewer) {
	stream := m.GetStream(streamName)
	if stream == nil {
		return
	}
	stream.Mu.Lock()
	defer stream.Mu.Unlock()
	delete(stream.Viewers, viewer)
}

// RemovePublisher removes the publisher from a stream
func (m *Manager) RemovePublisher(streamName string) {
	stream := m.GetStream(streamName)
	if stream == nil {
		return
	}
	stream.Mu.Lock()
	defer stream.Mu.Unlock()
	stream.Publisher = nil
}

// BroadcastAudio sends audio data to all viewers of a stream
func (m *Manager) BroadcastAudio(streamName string, timestamp uint32, payload []byte) {
	log.Printf("BroadcastAudio: stream=%s, viewers=%d", streamName, len(m.GetStream(streamName).Viewers))
	stream := m.GetStream(streamName)
	if stream == nil || stream.Publisher == nil {
		log.Printf("BroadcastAudio: no stream or publisher for %s", streamName)
		return
	}

	stream.Mu.RLock()
	viewers := make([]*Viewer, 0, len(stream.Viewers))
	for viewer := range stream.Viewers {
		viewers = append(viewers, viewer)
	}
	stream.Mu.RUnlock()

	log.Printf("BroadcastAudio: sending to %d viewers", len(viewers))

	// Send audio data to all viewers
	for _, viewer := range viewers {
		if viewer.MediaSender != nil {
			log.Printf("BroadcastAudio: sending to viewer")
			if err := viewer.MediaSender.SendAudio(timestamp, payload); err != nil {
				log.Printf("Failed to send audio to viewer: %v", err)
			}
		} else {
			log.Printf("BroadcastAudio: viewer has no MediaSender")
		}
	}
}

// BroadcastVideo sends video data to all viewers of a stream
func (m *Manager) BroadcastVideo(streamName string, timestamp uint32, payload []byte) {
	stream := m.GetStream(streamName)
	if stream == nil || stream.Publisher == nil {
		return
	}

	stream.Mu.RLock()
	viewers := make([]*Viewer, 0, len(stream.Viewers))
	for viewer := range stream.Viewers {
		viewers = append(viewers, viewer)
	}
	stream.Mu.RUnlock()

	// Send video data to all viewers
	for _, viewer := range viewers {
		if viewer.MediaSender != nil {
			if err := viewer.MediaSender.SendVideo(timestamp, payload); err != nil {
				log.Printf("Failed to send video to viewer: %v", err)
			}
		}
	}
}

// GetViewerCount returns the number of viewers for a stream
func (m *Manager) GetViewerCount(streamName string) int {
	stream := m.GetStream(streamName)
	if stream == nil {
		return 0
	}
	stream.Mu.RLock()
	defer stream.Mu.RUnlock()
	return len(stream.Viewers)
}

// RemoveStream removes a stream (when publisher disconnects and no viewers)
func (m *Manager) RemoveStream(streamName string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.streams, streamName)
}

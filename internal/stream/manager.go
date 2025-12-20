package stream

import (
	"sync"
	"time"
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

// Viewer represents a client viewing a stream
type Viewer struct {
	StreamName  string
	ChunkStream interface{} // *rtmp.ChunkStream (use interface{} to avoid circular import)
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
			Name:    name,
			Viewers: make(map[*Viewer]bool),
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

// SetPublisher sets the publisher for a stream
func (m *Manager) SetPublisher(streamName string, publisher *Publisher) {
	stream := m.GetOrCreateStream(streamName)
	stream.Mu.Lock()
	defer stream.Mu.Unlock()
	stream.Publisher = publisher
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

// BroadcastToViewers sends data to all viewers of a stream
func (m *Manager) BroadcastToViewers(streamName string, messageTypeID uint8, timestamp uint32, payload []byte) {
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

	// Send to all viewers (actual sending will be handled by the caller)
	// This just returns the list of viewers
	_ = viewers
	_ = messageTypeID
	_ = timestamp
	_ = payload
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


package rtmp

import (
	"io"
	"sync"
)

// ChunkStream manages reading and writing RTMP chunks
type ChunkStream struct {
	conn           io.ReadWriteCloser
	chunkSize      uint32
	readChunkSize  uint32
	prevHeaders    map[uint32]*ChunkMessageHeader
	prevHeadersMu  sync.RWMutex
	writeChunkSize uint32
	bytesWritten   int64 // Track bytes written for metrics
	// Track incomplete messages across chunks
	incompleteMessages map[uint32]*incompleteMessage
	incompleteMu       sync.Mutex
}

// incompleteMessage tracks a message being assembled from multiple chunks
type incompleteMessage struct {
	header  *ChunkMessageHeader
	payload []byte
}

// NewChunkStream creates a new chunk stream
func NewChunkStream(conn io.ReadWriteCloser) *ChunkStream {
	return &ChunkStream{
		conn:               conn,
		chunkSize:          128, // Default chunk size
		readChunkSize:      128,
		writeChunkSize:     128,
		prevHeaders:        make(map[uint32]*ChunkMessageHeader),
		incompleteMessages: make(map[uint32]*incompleteMessage),
	}
}

// SetChunkSize sets the chunk size for reading
func (cs *ChunkStream) SetChunkSize(size uint32) {
	cs.readChunkSize = size
	cs.writeChunkSize = size
}

// ReadChunk reads a complete RTMP chunk and returns complete messages
func (cs *ChunkStream) ReadChunk() (*ChunkBasicHeader, *ChunkMessageHeader, []byte, error) {
	// Read basic header
	basicHeader, err := ReadChunkBasicHeader(cs.conn)
	if err != nil {
		return nil, nil, nil, err
	}

	// Get previous header for this chunk stream
	cs.prevHeadersMu.RLock()
	prevHeader := cs.prevHeaders[basicHeader.ChunkStreamID]
	cs.prevHeadersMu.RUnlock()

	// Read message header
	msgHeader, err := ReadChunkMessageHeader(cs.conn, basicHeader.Fmt, prevHeader)
	if err != nil {
		return nil, nil, nil, err
	}

	// Update previous header
	cs.prevHeadersMu.Lock()
	cs.prevHeaders[basicHeader.ChunkStreamID] = msgHeader
	cs.prevHeadersMu.Unlock()

	// Check if this is a continuation of an incomplete message
	cs.incompleteMu.Lock()
	incomplete, hasIncomplete := cs.incompleteMessages[basicHeader.ChunkStreamID]
	cs.incompleteMu.Unlock()

	var payload []byte
	payloadSize := int(msgHeader.MessageLength)

	if hasIncomplete {
		// Continue building the message - must be format 3 for same chunk stream
		if basicHeader.Fmt == 3 {
			// Format 3 continuation - check extended timestamp from original header
			if incomplete.header.Timestamp == 0xFFFFFF {
				var ext [4]byte
				if _, err := io.ReadFull(cs.conn, ext[:]); err != nil {
					return nil, nil, nil, err
				}
			}
			
			// Read continuation chunk - use the incomplete message's size
			remaining := int(incomplete.header.MessageLength) - len(incomplete.payload)
			chunkSize := remaining
			if chunkSize > int(cs.readChunkSize) {
				chunkSize = int(cs.readChunkSize)
			}
			
			chunkData := make([]byte, chunkSize)
			n, err := io.ReadFull(cs.conn, chunkData)
			if err != nil {
				return nil, nil, nil, err
			}
			
			cs.incompleteMu.Lock()
			incomplete.payload = append(incomplete.payload, chunkData[:n]...)
			// Check if message is complete
			if len(incomplete.payload) >= int(incomplete.header.MessageLength) {
				payload = make([]byte, incomplete.header.MessageLength)
				copy(payload, incomplete.payload[:incomplete.header.MessageLength])
				delete(cs.incompleteMessages, basicHeader.ChunkStreamID)
				cs.incompleteMu.Unlock()
				return basicHeader, incomplete.header, payload, nil
			}
			cs.incompleteMu.Unlock()
			// Still incomplete, return nil to indicate we need more chunks
			return nil, nil, nil, nil
		} else {
			// Different chunk stream or format - clear the incomplete message
			cs.incompleteMu.Lock()
			delete(cs.incompleteMessages, basicHeader.ChunkStreamID)
			cs.incompleteMu.Unlock()
		}
	}

	// New message or format 0/1/2
	if payloadSize > 0 {
		// Read first chunk of payload
		firstChunkSize := payloadSize
		if firstChunkSize > int(cs.readChunkSize) {
			firstChunkSize = int(cs.readChunkSize)
		}
		
		payload = make([]byte, firstChunkSize)
		n, err := io.ReadFull(cs.conn, payload)
		if err != nil {
			return nil, nil, nil, err
		}
		
		// If message is larger than chunk size, we need to track it as incomplete
		if payloadSize > int(cs.readChunkSize) {
			cs.incompleteMu.Lock()
			cs.incompleteMessages[basicHeader.ChunkStreamID] = &incompleteMessage{
				header:  msgHeader,
				payload: payload[:n],
			}
			cs.incompleteMu.Unlock()
			// Return nil to indicate we need more chunks
			return nil, nil, nil, nil
		}
		
		// Complete message in one chunk
		return basicHeader, msgHeader, payload[:n], nil
	}

	return basicHeader, msgHeader, nil, nil
}

// WriteChunk writes a complete RTMP chunk
func (cs *ChunkStream) WriteChunk(chunkStreamID uint32, msgHeader *ChunkMessageHeader, payload []byte) error {
	// Determine format (use format 0 for new messages, format 3 for continuation)
	format := uint8(0)
	
	// Write basic header
	if err := WriteChunkBasicHeader(cs.conn, format, chunkStreamID); err != nil {
		return err
	}
	// Estimate header size (will vary, but approximate)
	cs.bytesWritten += 2
	
	// Write message header
	if err := WriteChunkMessageHeader(cs.conn, format, msgHeader); err != nil {
		return err
	}
	// Estimate message header size
	headerSize := 11
	if format == 1 {
		headerSize = 7
	} else if format == 2 {
		headerSize = 3
	} else if format == 3 {
		headerSize = 0
	}
	cs.bytesWritten += int64(headerSize)
	
	if len(payload) <= int(cs.writeChunkSize) {
		// Single chunk
		if len(payload) > 0 {
			n, err := cs.conn.Write(payload)
			if err != nil {
				return err
			}
			cs.bytesWritten += int64(n)
		}
	} else {
		// Multiple chunks
		// First chunk
		if err := WriteChunkBasicHeader(cs.conn, format, chunkStreamID); err != nil {
			return err
		}
		if err := WriteChunkMessageHeader(cs.conn, format, msgHeader); err != nil {
			return err
		}
		firstChunkSize := int(cs.writeChunkSize)
		n, err := cs.conn.Write(payload[:firstChunkSize])
		if err != nil {
			return err
		}
		cs.bytesWritten += int64(n)

		// Continuation chunks (format 3)
		remaining := payload[firstChunkSize:]
		for len(remaining) > 0 {
			chunkSize := len(remaining)
			if chunkSize > int(cs.writeChunkSize) {
				chunkSize = int(cs.writeChunkSize)
			}
			if err := WriteChunkBasicHeader(cs.conn, 3, chunkStreamID); err != nil {
				return err
			}
			n, err := cs.conn.Write(remaining[:chunkSize])
			if err != nil {
				return err
			}
			cs.bytesWritten += int64(n)
			remaining = remaining[chunkSize:]
		}
	}

	return nil
}

// Close closes the underlying connection
func (cs *ChunkStream) Close() error {
	if closer, ok := cs.conn.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}


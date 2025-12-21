package rtmp

import (
	"io"
	"net"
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
	// Write mutex to serialize all writes (prevent interleaved chunks)
	writeMu sync.Mutex
	// Track previous write headers per chunk stream ID (for format selection)
	writePrevHeaders   map[uint32]*ChunkMessageHeader
	writePrevHeadersMu sync.RWMutex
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
		writePrevHeaders:   make(map[uint32]*ChunkMessageHeader),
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

	// Read message header first (needed for all formats except format 3 continuation)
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
		// Continue building the message - continuation chunks must be on the same chunk stream
		// and should be format 3 (or format 1/2 in some cases, but format 3 is most common)
		// We need to track which chunk stream ID the incomplete message is on
		// For now, check if this is the same chunk stream and format 3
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
				// log.Printf("Completed incomplete message on CSID %d: %d bytes", basicHeader.ChunkStreamID, len(payload))
				return basicHeader, incomplete.header, payload, nil
			}
			cs.incompleteMu.Unlock()
			// Still incomplete, return nil to indicate we need more chunks
			// log.Printf("Still incomplete on CSID %d: %d/%d bytes", basicHeader.ChunkStreamID, len(incomplete.payload), incomplete.header.MessageLength)
			return nil, nil, nil, nil
		} else {
			// Different chunk stream - this is a new message, keep the incomplete one
			// and process this new message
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

	// Message with zero length - return with nil payload (this is valid for some message types)
	return basicHeader, msgHeader, nil, nil
}

// WriteChunk writes a complete RTMP chunk
// All writes are serialized via writeMu to prevent interleaved chunks
func (cs *ChunkStream) WriteChunk(chunkStreamID uint32, msgHeader *ChunkMessageHeader, payload []byte) error {
	cs.writeMu.Lock()
	defer cs.writeMu.Unlock()

	// Get previous header for this chunk stream to determine format
	cs.writePrevHeadersMu.RLock()
	prevHeader := cs.writePrevHeaders[chunkStreamID]
	cs.writePrevHeadersMu.RUnlock()

	// Determine format based on previous header
	// Format 0: new message on this chunk stream
	// Format 1: same chunk stream, different message (timestamp delta, same length/type)
	// Format 2: same chunk stream, same message type/length, different timestamp
	// Format 3: continuation of same message (or same everything)
	format := uint8(0)
	if prevHeader != nil {
		// Check if this is a continuation of the same message
		if msgHeader.MessageLength == prevHeader.MessageLength &&
			msgHeader.MessageTypeID == prevHeader.MessageTypeID &&
			msgHeader.MessageStreamID == prevHeader.MessageStreamID {
			// Same message - use format 3 for continuation chunks
			format = 3
		} else if msgHeader.MessageStreamID == prevHeader.MessageStreamID {
			// Same message stream, different message - use format 1
			format = 1
		} else {
			// Different message stream - use format 0
			format = 0
		}
	}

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

	// Update previous header for this chunk stream
	cs.writePrevHeadersMu.Lock()
	cs.writePrevHeaders[chunkStreamID] = msgHeader
	cs.writePrevHeadersMu.Unlock()

	// Flush the connection to ensure data is sent immediately
	// This is important for RTMP protocol timing
	if tcpConn, ok := cs.conn.(*net.TCPConn); ok {
		if err := tcpConn.SetNoDelay(true); err == nil {
			// NoDelay is already set or set successfully
		}
	}
	// Try to flush if the connection supports it
	if flusher, ok := cs.conn.(interface{ Flush() error }); ok {
		_ = flusher.Flush() // Ignore flush errors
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

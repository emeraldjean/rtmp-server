package rtmp

import (
	"encoding/binary"
	"fmt"
	"io"
)

// ChunkBasicHeader represents the RTMP chunk basic header
type ChunkBasicHeader struct {
	Fmt           uint8  // 2 bits: chunk format (0-3)
	ChunkStreamID uint32 // Variable length: chunk stream ID
}

// ChunkMessageHeader represents the RTMP chunk message header
type ChunkMessageHeader struct {
	Timestamp         uint32 // 3 bytes (or 4 if extended)
	MessageLength     uint32 // 3 bytes
	MessageTypeID     uint8  // 1 byte
	MessageStreamID   uint32 // 4 bytes (little-endian)
	ExtendedTimestamp uint32 // 4 bytes (if timestamp == 0xFFFFFF)
}

// ReadChunkBasicHeader reads the chunk basic header from the reader
func ReadChunkBasicHeader(r io.Reader) (*ChunkBasicHeader, error) {
	var firstByte [1]byte
	if _, err := io.ReadFull(r, firstByte[:]); err != nil {
		return nil, err
	}

	header := &ChunkBasicHeader{}
	header.Fmt = (firstByte[0] >> 6) & 0x03
	csid := uint32(firstByte[0] & 0x3F)

	switch csid {
	case 0:
		// 2-byte chunk stream ID
		var b [1]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return nil, err
		}
		csid = uint32(b[0]) + 64
	case 1:
		// 3-byte chunk stream ID
		var b [2]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return nil, err
		}
		csid = uint32(binary.BigEndian.Uint16(b[:])) + 64
	default:
		// 1-byte chunk stream ID (already read)
	}

	header.ChunkStreamID = csid
	return header, nil
}

// WriteChunkBasicHeader writes the chunk basic header
func WriteChunkBasicHeader(w io.Writer, format uint8, chunkStreamID uint32) error {
	var firstByte byte
	firstByte = (format & 0x03) << 6

	if chunkStreamID < 64 {
		firstByte |= byte(chunkStreamID)
		if _, err := w.Write([]byte{firstByte}); err != nil {
			return err
		}
	} else if chunkStreamID < 320 {
		firstByte |= 0x00
		if _, err := w.Write([]byte{firstByte, byte(chunkStreamID - 64)}); err != nil {
			return err
		}
	} else {
		firstByte |= 0x01
		buf := make([]byte, 3)
		buf[0] = firstByte
		csid := chunkStreamID - 64
		binary.BigEndian.PutUint16(buf[1:], uint16(csid))
		if _, err := w.Write(buf); err != nil {
			return err
		}
	}
	return nil
}

// ReadChunkMessageHeader reads the chunk message header based on format
func ReadChunkMessageHeader(r io.Reader, format uint8, prevHeader *ChunkMessageHeader) (*ChunkMessageHeader, error) {
	header := &ChunkMessageHeader{}

	switch format {
	case 0: // 11 bytes
		var buf [11]byte
		if _, err := io.ReadFull(r, buf[:]); err != nil {
			return nil, err
		}
		header.Timestamp = uint32(buf[0])<<16 | uint32(buf[1])<<8 | uint32(buf[2])
		header.MessageLength = uint32(buf[3])<<16 | uint32(buf[4])<<8 | uint32(buf[5])
		header.MessageTypeID = buf[6]
		header.MessageStreamID = binary.LittleEndian.Uint32(buf[7:11])

		if header.Timestamp == 0xFFFFFF {
			var ext [4]byte
			if _, err := io.ReadFull(r, ext[:]); err != nil {
				return nil, err
			}
			header.ExtendedTimestamp = binary.BigEndian.Uint32(ext[:])
		}

	case 1: // 7 bytes
		var buf [7]byte
		if _, err := io.ReadFull(r, buf[:]); err != nil {
			return nil, err
		}
		header.Timestamp = uint32(buf[0])<<16 | uint32(buf[1])<<8 | uint32(buf[2])
		header.MessageLength = uint32(buf[3])<<16 | uint32(buf[4])<<8 | uint32(buf[5])
		header.MessageTypeID = buf[6]
		header.MessageStreamID = prevHeader.MessageStreamID

		if header.Timestamp == 0xFFFFFF {
			var ext [4]byte
			if _, err := io.ReadFull(r, ext[:]); err != nil {
				return nil, err
			}
			header.ExtendedTimestamp = binary.BigEndian.Uint32(ext[:])
		}

	case 2: // 3 bytes
		var buf [3]byte
		if _, err := io.ReadFull(r, buf[:]); err != nil {
			return nil, err
		}
		header.Timestamp = uint32(buf[0])<<16 | uint32(buf[1])<<8 | uint32(buf[2])
		header.MessageLength = prevHeader.MessageLength
		header.MessageTypeID = prevHeader.MessageTypeID
		header.MessageStreamID = prevHeader.MessageStreamID

		if header.Timestamp == 0xFFFFFF {
			var ext [4]byte
			if _, err := io.ReadFull(r, ext[:]); err != nil {
				return nil, err
			}
			header.ExtendedTimestamp = binary.BigEndian.Uint32(ext[:])
		}

	case 3: // 0 bytes (use previous header)
		if prevHeader == nil {
			return nil, fmt.Errorf("format 3 requires previous header")
		}
		header.Timestamp = prevHeader.Timestamp
		header.MessageLength = prevHeader.MessageLength
		header.MessageTypeID = prevHeader.MessageTypeID
		header.MessageStreamID = prevHeader.MessageStreamID
		header.ExtendedTimestamp = prevHeader.ExtendedTimestamp

		// Check if extended timestamp is needed
		if prevHeader.Timestamp == 0xFFFFFF {
			var ext [4]byte
			if _, err := io.ReadFull(r, ext[:]); err != nil {
				return nil, err
			}
			header.ExtendedTimestamp = binary.BigEndian.Uint32(ext[:])
		}

	default:
		return nil, fmt.Errorf("invalid chunk format: %d", format)
	}

	return header, nil
}

// WriteChunkMessageHeader writes the chunk message header
func WriteChunkMessageHeader(w io.Writer, format uint8, header *ChunkMessageHeader) error {
	timestamp := header.Timestamp
	if timestamp >= 0xFFFFFF {
		timestamp = 0xFFFFFF
	}

	switch format {
	case 0: // 11 bytes
		buf := make([]byte, 11)
		buf[0] = byte(timestamp >> 16)
		buf[1] = byte(timestamp >> 8)
		buf[2] = byte(timestamp)
		buf[3] = byte(header.MessageLength >> 16)
		buf[4] = byte(header.MessageLength >> 8)
		buf[5] = byte(header.MessageLength)
		buf[6] = header.MessageTypeID
		binary.LittleEndian.PutUint32(buf[7:], header.MessageStreamID)
		if _, err := w.Write(buf); err != nil {
			return err
		}
		if timestamp == 0xFFFFFF {
			ext := make([]byte, 4)
			binary.BigEndian.PutUint32(ext, header.ExtendedTimestamp)
			if _, err := w.Write(ext); err != nil {
				return err
			}
		}

	case 1: // 7 bytes
		buf := make([]byte, 7)
		buf[0] = byte(timestamp >> 16)
		buf[1] = byte(timestamp >> 8)
		buf[2] = byte(timestamp)
		buf[3] = byte(header.MessageLength >> 16)
		buf[4] = byte(header.MessageLength >> 8)
		buf[5] = byte(header.MessageLength)
		buf[6] = header.MessageTypeID
		if _, err := w.Write(buf); err != nil {
			return err
		}
		if timestamp == 0xFFFFFF {
			ext := make([]byte, 4)
			binary.BigEndian.PutUint32(ext, header.ExtendedTimestamp)
			if _, err := w.Write(ext); err != nil {
				return err
			}
		}

	case 2: // 3 bytes
		buf := make([]byte, 3)
		buf[0] = byte(timestamp >> 16)
		buf[1] = byte(timestamp >> 8)
		buf[2] = byte(timestamp)
		if _, err := w.Write(buf); err != nil {
			return err
		}
		if timestamp == 0xFFFFFF {
			ext := make([]byte, 4)
			binary.BigEndian.PutUint32(ext, header.ExtendedTimestamp)
			if _, err := w.Write(ext); err != nil {
				return err
			}
		}

	case 3: // 0 bytes (use previous)
		if timestamp == 0xFFFFFF {
			ext := make([]byte, 4)
			binary.BigEndian.PutUint32(ext, header.ExtendedTimestamp)
			if _, err := w.Write(ext); err != nil {
				return err
			}
		}
	}

	return nil
}

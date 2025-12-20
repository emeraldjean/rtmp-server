package rtmp

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"time"
)

// Command represents an RTMP command
type Command struct {
	Name       string
	TransactionID float64
	CommandObject map[string]interface{}
	Args       []interface{}
}

// ParseCommand parses an RTMP command from AMF0 data
func ParseCommand(payload []byte) (*Command, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("empty payload")
	}
	
	r := bytes.NewReader(payload)
	
	// Read command name
	cmdName, err := ReadAMF0(r)
	if err != nil {
		return nil, fmt.Errorf("failed to read command name: %v (remaining: %d bytes)", err, r.Len())
	}
	name, ok := cmdName.(string)
	if !ok {
		return nil, fmt.Errorf("command name is not a string, got %T", cmdName)
	}

	// Read transaction ID
	if r.Len() == 0 {
		return &Command{
			Name:          name,
			TransactionID: 0,
			CommandObject: nil,
			Args:          nil,
		}, nil
	}
	
	transID, err := ReadAMF0(r)
	if err != nil {
		// Some commands might not have transaction ID
		return &Command{
			Name:          name,
			TransactionID: 0,
			CommandObject: nil,
			Args:          nil,
		}, nil
	}
	tid, ok := transID.(float64)
	if !ok {
		return nil, fmt.Errorf("transaction ID is not a number, got %T", transID)
	}

	// Read command object (can be null, object, or missing)
	var cmdObject map[string]interface{}
	var objectParseError error
	if r.Len() > 0 {
		// Peek at the next byte to see what type it is
		peekByte, err := r.ReadByte()
		if err != nil {
			// Can't peek, no command object
		} else {
			r.UnreadByte()
			// Check if it's a valid AMF0 object type
			amf0Type := AMF0Type(peekByte)
			if amf0Type == AMF0Null || amf0Type == AMF0Object || amf0Type == AMF0ECMAArray {
				cmdObj, err := ReadAMF0(r)
				if err != nil {
					// If EOF or unexpected EOF, that's OK - no command object or incomplete
					if err == io.EOF || err == io.ErrUnexpectedEOF {
						// No command object or message incomplete
						objectParseError = err
					} else {
						// Check if it's an unsupported type error - object might be malformed
						if errStr := err.Error(); errStr != "" && len(errStr) >= 23 && 
							errStr[:23] == "unsupported AMF0 type" {
							// Object parsing failed due to invalid type - might be incomplete
							// Try to recover by reading what we can
							objectParseError = err
						} else if errStr := err.Error(); errStr != "" && (strings.Contains(errStr, "failed to read object value") || strings.Contains(errStr, "failed to read object key")) {
							// Object parsing failed but we got partial data - continue without object
							objectParseError = err
						} else {
							// Invalid type or read error - log for debugging
							remaining := r.Len()
							return nil, fmt.Errorf("failed to read command object: %v (remaining: %d bytes, type byte: 0x%02x)", err, remaining, peekByte)
						}
					}
				} else if cmdObj != nil {
					// Check if it's actually null (AMF0Null returns nil)
					if obj, ok := cmdObj.(map[string]interface{}); ok {
						cmdObject = obj
					} else if obj, ok := cmdObj.(map[string]AMF0Value); ok {
						// Convert AMF0Value map to interface{} map
						cmdObject = make(map[string]interface{})
						for k, v := range obj {
							cmdObject[k] = v
						}
					}
					// If it's nil, that's fine - it was a null object
				}
			} else {
				// Not a valid object type (might be string, number, etc. - start of arguments)
				// This is OK - some commands don't have a command object
			}
		}
	}
	
	// If object parsing had an error, we might be at the wrong position for arguments
	// In that case, don't try to read arguments
	if objectParseError != nil {
		// Object parsing failed - don't try to read arguments
		return &Command{
			Name:          name,
			TransactionID: tid,
			CommandObject: cmdObject,
			Args:          nil,
		}, nil
	}

	// Read remaining arguments (if any)
	// Note: Some commands don't have arguments, and the payload might be incomplete
	var args []interface{}
	for r.Len() > 0 {
		// Peek at next byte to see if it's a valid AMF0 type
		peekByte, err := r.ReadByte()
		if err != nil {
			break
		}
		r.UnreadByte()
		
		amf0Type := AMF0Type(peekByte)
		// Check if it's a valid AMF0 type for arguments
		isValidArgType := (amf0Type == AMF0Number || amf0Type == AMF0Boolean || 
			amf0Type == AMF0String || amf0Type == AMF0Object || amf0Type == AMF0Null ||
			amf0Type == AMF0ECMAArray || amf0Type == AMF0StrictArray || 
			amf0Type == AMF0LongString)
		
		if !isValidArgType {
			// Not a valid argument type - might be incomplete payload or malformed
			break
		}
		
		arg, err := ReadAMF0(r)
		if err == io.EOF {
			break
		}
		if err != nil {
			// Check if it's an unsupported type error
			if errStr := err.Error(); errStr != "" && len(errStr) >= 23 && 
				errStr[:23] == "unsupported AMF0 type" {
				// Invalid type - stop reading arguments
				break
			}
			// If we've consumed all data, that's OK
			if err == io.ErrUnexpectedEOF {
				break
			}
			// For other errors, log but don't fail - might be incomplete payload
			break
		}
		args = append(args, arg)
	}

	return &Command{
		Name:          name,
		TransactionID: tid,
		CommandObject: cmdObject,
		Args:          args,
	}, nil
}

// WriteCommandResponse writes a command response
func WriteCommandResponse(w io.Writer, commandName string, transactionID float64, args ...interface{}) error {
	// Write command name
	if err := WriteAMF0(w, commandName); err != nil {
		return err
	}

	// Write transaction ID
	if err := WriteAMF0(w, transactionID); err != nil {
		return err
	}

	// Write arguments
	for _, arg := range args {
		if err := WriteAMF0(w, arg); err != nil {
			return err
		}
	}

	return nil
}

// SendConnectResponse sends a connect response
func SendConnectResponse(cs *ChunkStream, transactionID float64) error {
	// Create response object
	responseObj := map[string]interface{}{
		"fmsVer":       "FMS/3,0,1,123",
		"capabilities": float64(31),
	}
	
	infoObj := map[string]interface{}{
		"level":          "status",
		"code":           "NetConnection.Connect.Success",
		"description":    "Connection succeeded.",
		"objectEncoding": float64(0),
	}

	// Write response
	var buf bytes.Buffer
	if err := WriteCommandResponse(&buf, "_result", transactionID, responseObj, infoObj); err != nil {
		return err
	}

	msgHeader := &ChunkMessageHeader{
		Timestamp:       uint32(time.Now().UnixMilli()),
		MessageLength:   uint32(buf.Len()),
		MessageTypeID:   20, // Command message (AMF0)
		MessageStreamID: 0,
	}

	return cs.WriteChunk(3, msgHeader, buf.Bytes())
}

// SendPublishResponse sends a publish response (onStatus callback)
func SendPublishResponse(cs *ChunkStream, transactionID float64, streamName string) error {
	infoObj := map[string]interface{}{
		"level":       "status",
		"code":        "NetStream.Publish.Start",
		"description": fmt.Sprintf("Started publishing %s", streamName),
	}

	// onStatus is a callback, not a response, so transaction ID should be 0
	var buf bytes.Buffer
	if err := WriteCommandResponse(&buf, "onStatus", 0, nil, infoObj); err != nil {
		return err
	}

	msgHeader := &ChunkMessageHeader{
		Timestamp:       uint32(time.Now().UnixMilli()),
		MessageLength:   uint32(buf.Len()),
		MessageTypeID:   20, // Command message (AMF0)
		MessageStreamID: 1,  // Stream ID for publish
	}

	// Use chunk stream ID 3 for command messages
	return cs.WriteChunk(3, msgHeader, buf.Bytes())
}

// SendSetChunkSize sends a set chunk size message
func SendSetChunkSize(cs *ChunkStream, size uint32) error {
	cs.SetChunkSize(size)
	
	buf := make([]byte, 4)
	buf[0] = byte(size >> 24)
	buf[1] = byte(size >> 16)
	buf[2] = byte(size >> 8)
	buf[3] = byte(size)

	msgHeader := &ChunkMessageHeader{
		Timestamp:       0,
		MessageLength:   4,
		MessageTypeID:   1, // Set Chunk Size
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}

// SendWindowAckSize sends a window acknowledgment size message
func SendWindowAckSize(cs *ChunkStream, size uint32) error {
	buf := make([]byte, 4)
	buf[0] = byte(size >> 24)
	buf[1] = byte(size >> 16)
	buf[2] = byte(size >> 8)
	buf[3] = byte(size)

	msgHeader := &ChunkMessageHeader{
		Timestamp:       0,
		MessageLength:   4,
		MessageTypeID:   5, // Window Acknowledgement Size
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}

// SendSetPeerBandwidth sends a set peer bandwidth message
func SendSetPeerBandwidth(cs *ChunkStream, bandwidth uint32, limitType uint8) error {
	buf := make([]byte, 5)
	buf[0] = byte(bandwidth >> 24)
	buf[1] = byte(bandwidth >> 16)
	buf[2] = byte(bandwidth >> 8)
	buf[3] = byte(bandwidth)
	buf[4] = limitType

	msgHeader := &ChunkMessageHeader{
		Timestamp:       0,
		MessageLength:   5,
		MessageTypeID:   6, // Set Peer Bandwidth
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}

// SendStreamBegin sends a StreamBegin user control message
func SendStreamBegin(cs *ChunkStream, streamID uint32) error {
	buf := make([]byte, 6)
	buf[0] = 0x00 // Event type: StreamBegin (0)
	buf[1] = 0x00
	binary.BigEndian.PutUint32(buf[2:], streamID)

	msgHeader := &ChunkMessageHeader{
		Timestamp:       0,
		MessageLength:   6,
		MessageTypeID:   4, // User Control Message
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}


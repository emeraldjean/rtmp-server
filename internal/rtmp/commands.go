package rtmp

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"strings"
	"time"
)

// Command represents an RTMP command
type Command struct {
	Name          string
	TransactionID float64
	CommandObject map[string]interface{}
	Args          []interface{}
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

// AMFConvertible interface for structured AMF0 encoding
type AMFConvertible interface {
	ToArgs(ty EncodingType) ([]interface{}, error)
}

// EncodingType represents AMF encoding type
type EncodingType int

const (
	EncodingTypeAMF0 EncodingType = iota
)

// NetConnectionConnectCode represents connection codes
type NetConnectionConnectCode string

const (
	NetConnectionConnectCodeSuccess NetConnectionConnectCode = "NetConnection.Connect.Success"
	NetConnectionConnectCodeFailed  NetConnectionConnectCode = "NetConnection.Connect.Failed"
	NetConnectionConnectCodeClosed  NetConnectionConnectCode = "NetConnection.Connect.Closed"
)

// NetConnectionConnectResultProperties represents connect result properties
type NetConnectionConnectResultProperties struct {
	FMSVer       string  `mapstructure:"fmsVer"`
	Capabilities float64 `mapstructure:"capabilities"`
	Mode         float64 `mapstructure:"mode"`
}

// NetConnectionConnectResultInformation represents connect result information
type NetConnectionConnectResultInformation struct {
	Level       string                 `mapstructure:"level"`
	Code        NetConnectionConnectCode `mapstructure:"code"`
	Description string                 `mapstructure:"description"`
	Data        map[string]interface{} `mapstructure:"data"`
}

// NetConnectionConnectResult represents the complete connect result
type NetConnectionConnectResult struct {
	Properties  NetConnectionConnectResultProperties
	Information NetConnectionConnectResultInformation
}

// ToArgs converts the result to AMF0 arguments (like reference implementation)
func (t *NetConnectionConnectResult) ToArgs(ty EncodingType) ([]interface{}, error) {
	return []interface{}{
		t.Properties,
		t.Information,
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
// According to RTMP spec 7.2.1.2, the connect response must use transaction ID 1
func SendConnectResponse(cs *ChunkStream, transactionID float64, chunkStreamID uint32, timestamp uint32) error {
	// Use structured format like the reference implementation
	result := &NetConnectionConnectResult{
		Properties: NetConnectionConnectResultProperties{
			FMSVer:       "FMS/3,5,7,7009",  // Common FMS version that FFmpeg recognizes
			Capabilities: 31.0,
			Mode:         1.0,
		},
		Information: NetConnectionConnectResultInformation{
			Level:       "status",
			Code:        NetConnectionConnectCodeSuccess,
			Description: "Connection succeeded.",
			Data: map[string]interface{}{
				"type":    "go-rtmp",
				"version": "master",
			},
		},
	}

	// Convert to AMF0 arguments (like reference implementation)
	args, err := result.ToArgs(EncodingTypeAMF0)
	if err != nil {
		return err
	}

	// Write response using the transaction ID from the connect command
	var buf bytes.Buffer
	if err := WriteCommandResponse(&buf, "_result", transactionID, args...); err != nil {
		return err
	}

	// Debug: log connect response bytes for troubleshooting
	// Uncomment to see exact bytes being sent
	if buf.Len() > 0 {
		log.Printf("Connect response (%d bytes): %x", buf.Len(), buf.Bytes())
	}

	msgHeader := &ChunkMessageHeader{
		Timestamp:       timestamp, // Use timestamp from connect command
		MessageLength:   uint32(buf.Len()),
		MessageTypeID:   20, // Command message (AMF0)
		MessageStreamID: 0,
	}

	return cs.WriteChunk(chunkStreamID, msgHeader, buf.Bytes())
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
func SendWindowAckSize(cs *ChunkStream, size uint32, timestamp uint32) error {
	buf := make([]byte, 4)
	buf[0] = byte(size >> 24)
	buf[1] = byte(size >> 16)
	buf[2] = byte(size >> 8)
	buf[3] = byte(size)

	msgHeader := &ChunkMessageHeader{
		Timestamp:       timestamp,
		MessageLength:   4,
		MessageTypeID:   5, // Window Acknowledgement Size
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}

// SendSetPeerBandwidth sends a set peer bandwidth message
func SendSetPeerBandwidth(cs *ChunkStream, bandwidth uint32, limitType uint8, timestamp uint32) error {
	buf := make([]byte, 5)
	buf[0] = byte(bandwidth >> 24)
	buf[1] = byte(bandwidth >> 16)
	buf[2] = byte(bandwidth >> 8)
	buf[3] = byte(bandwidth)
	buf[4] = limitType

	msgHeader := &ChunkMessageHeader{
		Timestamp:       timestamp,
		MessageLength:   5,
		MessageTypeID:   6, // Set Peer Bandwidth
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}

// SendAcknowledgement sends an acknowledgement message
func SendAcknowledgement(cs *ChunkStream, bytesReceived uint32) error {
	buf := make([]byte, 4)
	buf[0] = byte(bytesReceived >> 24)
	buf[1] = byte(bytesReceived >> 16)
	buf[2] = byte(bytesReceived >> 8)
	buf[3] = byte(bytesReceived)

	msgHeader := &ChunkMessageHeader{
		Timestamp:       0,
		MessageLength:   4,
		MessageTypeID:   3, // Acknowledgement
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}

// SendPingResponse sends a ping response to a ping request
func SendPingResponse(cs *ChunkStream, timestamp uint32) error {
	buf := make([]byte, 6)
	buf[0] = 0x00 // Event type: PingResponse (7)
	buf[1] = 0x07
	binary.BigEndian.PutUint32(buf[2:], timestamp)

	msgHeader := &ChunkMessageHeader{
		Timestamp:       0,
		MessageLength:   6,
		MessageTypeID:   4, // User Control Message
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}

// SendStreamBegin sends a StreamBegin user control message
func SendStreamBegin(cs *ChunkStream, streamID uint32, timestamp uint32) error {
	buf := make([]byte, 6)
	buf[0] = 0x00 // Event type: StreamBegin (0)
	buf[1] = 0x00
	binary.BigEndian.PutUint32(buf[2:], streamID)

	msgHeader := &ChunkMessageHeader{
		Timestamp:       timestamp,
		MessageLength:   6,
		MessageTypeID:   4, // User Control Message
		MessageStreamID: 0,
	}

	return cs.WriteChunk(2, msgHeader, buf)
}

package rtmp

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
)


// AMF0Type represents AMF0 data types
type AMF0Type byte

const (
	AMF0Number      AMF0Type = 0x00
	AMF0Boolean     AMF0Type = 0x01
	AMF0String      AMF0Type = 0x02
	AMF0Object      AMF0Type = 0x03
	AMF0Null        AMF0Type = 0x05
	AMF0Undefined   AMF0Type = 0x06
	AMF0Reference   AMF0Type = 0x07
	AMF0ECMAArray   AMF0Type = 0x08
	AMF0ObjectEnd   AMF0Type = 0x09
	AMF0StrictArray AMF0Type = 0x0A
	AMF0Date        AMF0Type = 0x0B
	AMF0LongString  AMF0Type = 0x0C
	AMF0XMLDocument AMF0Type = 0x0F
	AMF0TypedObject AMF0Type = 0x10
)

// AMF0Value represents an AMF0 value
type AMF0Value interface{}

// ECMAArray represents an AMF0 ECMA Array
type ECMAArray map[string]interface{}

// ReadAMF0 reads an AMF0 value from the reader
func ReadAMF0(r io.Reader) (AMF0Value, error) {
	var typeByte [1]byte
	if _, err := io.ReadFull(r, typeByte[:]); err != nil {
		return nil, err
	}

	switch AMF0Type(typeByte[0]) {
	case AMF0Number:
		var num [8]byte
		if _, err := io.ReadFull(r, num[:]); err != nil {
			return nil, err
		}
		bits := binary.BigEndian.Uint64(num[:])
		return math.Float64frombits(bits), nil

	case AMF0Boolean:
		var b [1]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return nil, err
		}
		return b[0] != 0, nil

	case AMF0String:
		var lenBytes [2]byte
		if _, err := io.ReadFull(r, lenBytes[:]); err != nil {
			return nil, err
		}
		length := binary.BigEndian.Uint16(lenBytes[:])
		str := make([]byte, length)
		if _, err := io.ReadFull(r, str); err != nil {
			return nil, err
		}
		return string(str), nil

	case AMF0LongString:
		var lenBytes [4]byte
		if _, err := io.ReadFull(r, lenBytes[:]); err != nil {
			return nil, err
		}
		length := binary.BigEndian.Uint32(lenBytes[:])
		str := make([]byte, length)
		if _, err := io.ReadFull(r, str); err != nil {
			return nil, err
		}
		return string(str), nil

	case AMF0Null, AMF0Undefined:
		return nil, nil

	case AMF0Object:
		obj := make(map[string]AMF0Value)
		// Check if reader has a way to tell us remaining bytes (for better error messages)
		type lenReader interface {
			Len() int
		}
		for {
			var keyLen [2]byte
			if _, err := io.ReadFull(r, keyLen[:]); err != nil {
				if err == io.EOF || err == io.ErrUnexpectedEOF {
					// Reached end of data - object might not have end marker, that's OK
					break
				}
				return nil, fmt.Errorf("failed to read object key length: %v", err)
			}
			keyLength := binary.BigEndian.Uint16(keyLen[:])
			if keyLength == 0 {
				// Object end marker
				var endMarker [1]byte
				if _, err := io.ReadFull(r, endMarker[:]); err != nil {
					if err == io.EOF || err == io.ErrUnexpectedEOF {
						// No end marker, but that's OK - we're done
						break
					}
					return nil, fmt.Errorf("failed to read object end marker: %v", err)
				}
				if endMarker[0] != byte(AMF0ObjectEnd) {
					return nil, fmt.Errorf("expected object end marker, got 0x%02x", endMarker[0])
				}
				break
			}
			key := make([]byte, keyLength)
			if _, err := io.ReadFull(r, key); err != nil {
				if err == io.EOF || err == io.ErrUnexpectedEOF {
					// Incomplete key - object is malformed, but return what we have
					break
				}
				return nil, fmt.Errorf("failed to read object key: %v", err)
			}
			// Peek at next byte to check if it's a valid AMF0 type
			// If not, it might be the start of the next key (object is malformed)
			var typeByte [1]byte
			n, err := r.Read(typeByte[:])
			if err != nil || n == 0 {
				// No more data
				break
			}

			amf0Type := AMF0Type(typeByte[0])
			// Valid AMF0 types are 0x00-0x10, but some are unused
			// Check if it's a known valid type
			isValidType := (amf0Type == AMF0Number || amf0Type == AMF0Boolean ||
				amf0Type == AMF0String || amf0Type == AMF0Object || amf0Type == AMF0Null ||
				amf0Type == AMF0Undefined || amf0Type == AMF0ECMAArray ||
				amf0Type == AMF0StrictArray || amf0Type == AMF0Date ||
				amf0Type == AMF0LongString || amf0Type == AMF0TypedObject)

			if !isValidType {
				// Not a valid type - might be start of next key (key length byte)
				// Check if it could be a key length (0x00-0xFF, but typically small)
				// If it's > 0x7F, it's definitely not a key length
				if typeByte[0] > 0x7F {
					// Definitely not a key length, object is malformed
					if unreader, ok := r.(interface{ UnreadByte() error }); ok {
						unreader.UnreadByte()
					}
					break
				}
				// Could be a key length - peek at next byte
				var nextByte [1]byte
				if n2, err2 := r.Read(nextByte[:]); err2 == nil && n2 > 0 {
					keyLenTest := uint16(typeByte[0])<<8 | uint16(nextByte[0])
					// If it looks like a reasonable key length (< 100), it's probably the next key
					if keyLenTest > 0 && keyLenTest < 100 {
						// This is probably the next key, not a value type
						if unreader, ok := r.(interface{ UnreadByte() error }); ok {
							unreader.UnreadByte()
							unreader.UnreadByte()
						}
						break
					}
					// Put both bytes back
					if unreader, ok := r.(interface{ UnreadByte() error }); ok {
						unreader.UnreadByte()
						unreader.UnreadByte()
					}
				} else {
					// Can't peek further, put back and break
					if unreader, ok := r.(interface{ UnreadByte() error }); ok {
						unreader.UnreadByte()
					}
					break
				}
			}

			// Valid type, unread and read the full value
			if unreader, ok := r.(interface{ UnreadByte() error }); ok {
				if err := unreader.UnreadByte(); err != nil {
					break
				}
			}

			value, err := ReadAMF0(r)
			if err != nil {
				// Check if it's an "unsupported type" error
				if errStr := err.Error(); errStr != "" && len(errStr) >= 23 &&
					errStr[:23] == "unsupported AMF0 type" {
					// Invalid type byte - object is malformed, return what we have
					break
				}
				if err == io.EOF || err == io.ErrUnexpectedEOF {
					// Incomplete value - object is malformed, but return what we have
					break
				}
				return nil, fmt.Errorf("failed to read object value for key '%s': %v", string(key), err)
			}
			obj[string(key)] = value
		}
		return obj, nil

	case AMF0ECMAArray:
		var countBytes [4]byte
		if _, err := io.ReadFull(r, countBytes[:]); err != nil {
			return nil, err
		}
		count := binary.BigEndian.Uint32(countBytes[:])
		obj := make(map[string]AMF0Value)
		for i := uint32(0); i < count; i++ {
			var keyLen [2]byte
			if _, err := io.ReadFull(r, keyLen[:]); err != nil {
				return nil, err
			}
			keyLength := binary.BigEndian.Uint16(keyLen[:])
			if keyLength == 0 {
				var endMarker [1]byte
				if _, err := io.ReadFull(r, endMarker[:]); err != nil {
					return nil, err
				}
				if endMarker[0] != byte(AMF0ObjectEnd) {
					return nil, fmt.Errorf("expected object end marker")
				}
				break
			}
			key := make([]byte, keyLength)
			if _, err := io.ReadFull(r, key); err != nil {
				return nil, err
			}
			value, err := ReadAMF0(r)
			if err != nil {
				return nil, err
			}
			obj[string(key)] = value
		}
		return obj, nil

	default:
		return nil, fmt.Errorf("unsupported AMF0 type: 0x%02x", typeByte[0])
	}
}

// writeAMF0Object writes an AMF0 object (helper function)
func writeAMF0Object(w io.Writer, obj map[string]AMF0Value) error {
	// Write as regular object (type 0x03)
	if _, err := w.Write([]byte{byte(AMF0Object)}); err != nil {
		return err
	}
	for key, val := range obj {
		keyLen := make([]byte, 2)
		binary.BigEndian.PutUint16(keyLen, uint16(len(key)))
		if _, err := w.Write(keyLen); err != nil {
			return err
		}
		if _, err := w.Write([]byte(key)); err != nil {
			return err
		}
		if err := WriteAMF0(w, val); err != nil {
			return err
		}
	}
	// Object end marker
	if _, err := w.Write([]byte{0x00, 0x00}); err != nil {
		return err
	}
	_, err := w.Write([]byte{byte(AMF0ObjectEnd)})
	return err
}

// writeAMF0ECMAArray writes an AMF0 ECMA array (helper function)
func writeAMF0ECMAArray(w io.Writer, arr ECMAArray) error {
	// Write as ECMA array (type 0x08)
	if _, err := w.Write([]byte{byte(AMF0ECMAArray)}); err != nil {
		return err
	}
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, uint32(len(arr))) // Associative count
	if _, err := w.Write(buf); err != nil {
		return err
	}
	for key, val := range arr {
		keyLen := make([]byte, 2)
		binary.BigEndian.PutUint16(keyLen, uint16(len(key)))
		if _, err := w.Write(keyLen); err != nil {
			return err
		}
		if _, err := w.Write([]byte(key)); err != nil {
			return err
		}
		if err := WriteAMF0(w, val); err != nil {
			return err
		}
	}
	// Object end marker
	if _, err := w.Write([]byte{0x00, 0x00}); err != nil {
		return err
	}
	_, err := w.Write([]byte{byte(AMF0ObjectEnd)})
	return err
}

// structToMap converts a struct to a map using mapstructure tags
func structToMap(s interface{}) (map[string]interface{}, error) {
	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("not a struct")
	}

	result := make(map[string]interface{})
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// Get the mapstructure tag
		tag := field.Tag.Get("mapstructure")
		if tag == "" {
			tag = strings.ToLower(field.Name)
		}

		// Skip unexported fields
		if !fieldValue.CanInterface() {
			continue
		}

		result[tag] = fieldValue.Interface()
	}

	return result, nil
}

// WriteAMF0 writes an AMF0 value to the writer
func WriteAMF0(w io.Writer, value AMF0Value) error {
	switch v := value.(type) {
	case float64:
		if _, err := w.Write([]byte{byte(AMF0Number)}); err != nil {
			return err
		}
		buf := make([]byte, 8)
		binary.BigEndian.PutUint64(buf, math.Float64bits(v))
		_, err := w.Write(buf)
		return err

	case bool:
		if _, err := w.Write([]byte{byte(AMF0Boolean)}); err != nil {
			return err
		}
		b := byte(0)
		if v {
			b = 1
		}
		_, err := w.Write([]byte{b})
		return err

	case string:
		if len(v) > 65535 {
			// Long string
			if _, err := w.Write([]byte{byte(AMF0LongString)}); err != nil {
				return err
			}
			buf := make([]byte, 4)
			binary.BigEndian.PutUint32(buf, uint32(len(v)))
			if _, err := w.Write(buf); err != nil {
				return err
			}
		} else {
			// Short string
			if _, err := w.Write([]byte{byte(AMF0String)}); err != nil {
				return err
			}
			buf := make([]byte, 2)
			binary.BigEndian.PutUint16(buf, uint16(len(v)))
			if _, err := w.Write(buf); err != nil {
				return err
			}
		}
		_, err := w.Write([]byte(v))
		return err

	case nil:
		_, err := w.Write([]byte{byte(AMF0Null)})
		return err

	case map[string]AMF0Value:
		return writeAMF0Object(w, v)

	case ECMAArray:
		return writeAMF0ECMAArray(w, v)

	case map[string]interface{}:
		// Convert to map[string]AMF0Value and write
		// Recursively convert nested maps and other types
		amf0Map := make(map[string]AMF0Value)
		for k, val := range v {
			// Convert nested maps recursively
			if nestedMap, ok := val.(map[string]interface{}); ok {
				amf0Map[k] = nestedMap // Will be handled recursively by WriteAMF0
			} else {
				amf0Map[k] = val
			}
		}
		return writeAMF0Object(w, amf0Map)

	case int:
		return WriteAMF0(w, float64(v))

	case int32:
		return WriteAMF0(w, float64(v))

	case int64:
		return WriteAMF0(w, float64(v))

	case uint:
		return WriteAMF0(w, float64(v))

	case uint32:
		return WriteAMF0(w, float64(v))

	case uint64:
		return WriteAMF0(w, float64(v))

	case float32:
		return WriteAMF0(w, float64(v))

	case NetConnectionConnectCode:
		// Encode as string
		return WriteAMF0(w, string(v))

	default:
		// Try to handle structs by converting to map
		if reflect.TypeOf(value).Kind() == reflect.Struct ||
			(reflect.TypeOf(value).Kind() == reflect.Ptr && reflect.TypeOf(value).Elem().Kind() == reflect.Struct) {
			if structMap, err := structToMap(value); err == nil {
				return WriteAMF0(w, structMap)
			}
		}
		return fmt.Errorf("unsupported AMF0 value type: %T", value)
	}
}

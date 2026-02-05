package protocol

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
)

// Codec handles length-prefixed JSON message framing.
// Format: 4-byte big-endian length + JSON payload
type Codec struct {
	r io.Reader
	w io.Writer
}

// NewCodec creates a codec for the given reader/writer pair.
func NewCodec(r io.Reader, w io.Writer) *Codec {
	return &Codec{r: r, w: w}
}

// Encode writes a length-prefixed JSON message.
func (c *Codec) Encode(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	// Write length prefix
	length := uint32(len(data))
	if err := binary.Write(c.w, binary.BigEndian, length); err != nil {
		return fmt.Errorf("write length: %w", err)
	}

	// Write payload
	if _, err := c.w.Write(data); err != nil {
		return fmt.Errorf("write payload: %w", err)
	}

	return nil
}

// Decode reads a length-prefixed JSON message.
func (c *Codec) Decode(v any) error {
	// Read length prefix
	var length uint32
	if err := binary.Read(c.r, binary.BigEndian, &length); err != nil {
		return fmt.Errorf("read length: %w", err)
	}

	// Sanity check
	if length > 10*1024*1024 { // 10MB max
		return fmt.Errorf("message too large: %d bytes", length)
	}

	// Read payload
	data := make([]byte, length)
	if _, err := io.ReadFull(c.r, data); err != nil {
		return fmt.Errorf("read payload: %w", err)
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	return nil
}

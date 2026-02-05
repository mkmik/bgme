package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
)

// I/O packet types for attach mode
const (
	PacketData   byte = 0x01 // Terminal data
	PacketResize byte = 0x02 // Window resize: cols(2) + rows(2)
	PacketDetach byte = 0x03 // Detach request
	PacketEOF    byte = 0x04 // End of stream
)

// IOCodec handles binary I/O packets for attach mode.
// Format: type(1) + length(2) + payload
type IOCodec struct {
	r io.Reader
	w io.Writer
}

// NewIOCodec creates an I/O codec for the given reader/writer pair.
func NewIOCodec(r io.Reader, w io.Writer) *IOCodec {
	return &IOCodec{r: r, w: w}
}

// WriteData sends terminal data.
func (c *IOCodec) WriteData(data []byte) error {
	return c.writePacket(PacketData, data)
}

// WriteResize sends a resize notification.
func (c *IOCodec) WriteResize(cols, rows uint16) error {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint16(buf[0:2], cols)
	binary.BigEndian.PutUint16(buf[2:4], rows)
	return c.writePacket(PacketResize, buf)
}

// WriteDetach sends a detach request.
func (c *IOCodec) WriteDetach() error {
	return c.writePacket(PacketDetach, nil)
}

// WriteEOF sends an EOF marker.
func (c *IOCodec) WriteEOF() error {
	return c.writePacket(PacketEOF, nil)
}

func (c *IOCodec) writePacket(ptype byte, payload []byte) error {
	if len(payload) > 65535 {
		return fmt.Errorf("payload too large: %d bytes", len(payload))
	}

	header := make([]byte, 3)
	header[0] = ptype
	binary.BigEndian.PutUint16(header[1:3], uint16(len(payload)))

	if _, err := c.w.Write(header); err != nil {
		return err
	}
	if len(payload) > 0 {
		if _, err := c.w.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

// Packet represents a received I/O packet.
type Packet struct {
	Type    byte
	Payload []byte
}

// ReadPacket reads the next packet.
func (c *IOCodec) ReadPacket() (*Packet, error) {
	header := make([]byte, 3)
	if _, err := io.ReadFull(c.r, header); err != nil {
		return nil, err
	}

	ptype := header[0]
	length := binary.BigEndian.Uint16(header[1:3])

	var payload []byte
	if length > 0 {
		payload = make([]byte, length)
		if _, err := io.ReadFull(c.r, payload); err != nil {
			return nil, err
		}
	}

	return &Packet{Type: ptype, Payload: payload}, nil
}

// ParseResize extracts cols and rows from a resize packet payload.
func ParseResize(payload []byte) (cols, rows uint16, err error) {
	if len(payload) < 4 {
		return 0, 0, fmt.Errorf("resize payload too short")
	}
	cols = binary.BigEndian.Uint16(payload[0:2])
	rows = binary.BigEndian.Uint16(payload[2:4])
	return cols, rows, nil
}

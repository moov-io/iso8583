package network

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"

	"github.com/moov-io/iso8583/encoding"
)

const (
	sessionControlIndicator = byte('2')
	// MaxMessageLength is the largest message length VMLH writes or reads.
	MaxMessageLength = 2048
)

// VMLH is the 4 byte Visa Message Length Header: a 2 byte big-endian message
// length followed by 2 more bytes. WriteTo writes those two bytes as zeros;
// ReadFrom sets IsSessionControl from the high nibble of the fourth byte.
// SetLength returns an error for lengths above 65535, so VMLH does not satisfy
// the Header interface.
type VMLH struct {
	Len uint16

	// When no message traffic during at least 10 seconds,
	// Visa sends a session control message (Heartbeat or Idle-Time)
	// IsSessionControl flag is set to true for such messages
	IsSessionControl bool
}

// NewVMLHeader returns an empty VMLH header.
func NewVMLHeader() *VMLH {
	return &VMLH{}
}

func (h *VMLH) SetLength(length int) error {
	if length > math.MaxUint16 {
		return fmt.Errorf("length %d exceeds max length for 2 bytes header %d", length, math.MaxUint16)
	}

	// #nosec G115 -- length is validated to be within uint16 range above
	h.Len = uint16(length)

	return nil
}

func (h *VMLH) Length() int {
	return int(h.Len)
}

func (h *VMLH) WriteTo(w io.Writer) (int, error) {
	if h.Len > MaxMessageLength {
		return 0, fmt.Errorf("length %d exceeds max length %d", h.Len, MaxMessageLength)
	}

	var buf bytes.Buffer

	err := binary.Write(&buf, binary.BigEndian, h.Len)
	if err != nil {
		return 0, fmt.Errorf("wrigint uint16 into writer: %w", err)
	}

	_, err = buf.Write([]byte{0x00, 0x00})
	if err != nil {
		return 0, fmt.Errorf("writing reserved bytes: %w", err)
	}

	n, err := w.Write(buf.Bytes())
	if err != nil {
		return 0, fmt.Errorf("writing header: %w", err)
	}

	return n, nil
}

func (h *VMLH) ReadFrom(r io.Reader) (int, error) {
	header := make([]byte, 4)

	// read full header
	read, err := io.ReadFull(r, header)
	if err != nil {
		return 0, fmt.Errorf("reading 4 bytes from reader: %w", err)
	}

	// read 2 bytes length
	err = binary.Read(bytes.NewReader(header), binary.BigEndian, &h.Len)
	if err != nil {
		return 0, fmt.Errorf("reading uint16 length from reader: %w", err)
	}

	if h.Len > MaxMessageLength {
		return 0, fmt.Errorf("length %d exceeds max length %d", h.Len, MaxMessageLength)
	}

	// read message format and platform
	indicators, _, err := encoding.BCD.Decode(header[3:], 2)
	if err != nil {
		return 0, fmt.Errorf("decoding indicators: %w", err)
	}

	h.IsSessionControl = (indicators[0] == sessionControlIndicator)

	return read, nil
}

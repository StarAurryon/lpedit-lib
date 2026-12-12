package wire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
)

// Header opens every message: message type, transport constant and
// sub-type. All three are little-endian, like the rest of the frame.
//
// Magic is a byte array and not a uint32: at offset 2 it would be
// misaligned, Go would insert two padding bytes between Type and Magic, and
// the layout would be 12 bytes instead of 8. This is enforced at compile
// time in sizes.go.
type Header struct {
	Type    uint16  // 0..2
	Magic   [4]byte // 2..6
	SubType uint16  // 6..8
}

// MagicValue reads the transport constant, little-endian.
func (h Header) MagicValue() uint32 { return binary.LittleEndian.Uint32(h.Magic[:]) }

// SetMagic writes the transport constant, little-endian.
func (h *Header) SetMagic(v uint32) { binary.LittleEndian.PutUint32(h.Magic[:], v) }

// Codec is the contract every layout implements: read a frame, produce one.
type Codec interface {
	Decode([]byte) error
	Encode() []byte
}

// decodeInto fills w from the beginning of data. The length check is
// explicit: a short frame must return an error, not panic on an
// out-of-bounds index.
func decodeInto(w any, data []byte) error {
	size := int(reflect.TypeOf(w).Elem().Size())
	if len(data) < size {
		return fmt.Errorf("%T: %d bytes wanted, %d received", w, size, len(data))
	}
	return binary.Read(bytes.NewReader(data[:size]), binary.LittleEndian, w)
}

// encodeFrom returns the bytes of the layout. Layouts only hold fixed-size
// fields, so binary.Write cannot fail.
func encodeFrom(w any) []byte {
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, w); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

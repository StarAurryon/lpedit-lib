package wire

// SetLoad loads a set: 12 bytes. The name is read past the fixed header
// (m.data[12:]), so it is empty on a nominal-size frame.
type SetLoad struct {
	Header   Header  // 0..8
	Reserved [4]byte // 8..12
}

func (m *SetLoad) Decode(data []byte) error { return decodeInto(m, data) }

func (m *SetLoad) Encode() []byte { return encodeFrom(m) }

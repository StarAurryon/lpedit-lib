package wire

// SetQuery requests a set: 12 bytes.
type SetQuery struct {
	Header Header // 0..8
	ID     uint32 // 8..12
}

func (m *SetQuery) Decode(data []byte) error { return decodeInto(m, data) }

func (m *SetQuery) Encode() []byte { return encodeFrom(m) }

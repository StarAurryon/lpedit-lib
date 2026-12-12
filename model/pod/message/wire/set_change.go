package wire

// SetChange announces the current set: 12 bytes. Only the low byte of ID is
// significant, the parser reads m.data[8].
type SetChange struct {
	Header Header // 0..8
	ID     uint32 // 8..12
}

func (m *SetChange) Decode(data []byte) error { return decodeInto(m, data) }

func (m *SetChange) Encode() []byte { return encodeFrom(m) }

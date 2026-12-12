package wire

// TypeChange changes the type of a pedalboard item: 20 bytes.
type TypeChange struct {
	Header Header // 0..8
	Pad    uint32 // 8..12, always zero
	ItemID uint32 // 12..16
	Type   uint32 // 16..20
}

func (m *TypeChange) Decode(data []byte) error { return decodeInto(m, data) }

func (m *TypeChange) Encode() []byte { return encodeFrom(m) }

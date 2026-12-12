package wire

// ActiveChange carries the active state of a pedalboard item: 20 bytes.
type ActiveChange struct {
	Header Header // 0..8
	Pad    uint32 // 8..12, always zero
	ItemID uint32 // 12..16
	Active uint32 // 16..20, non-zero means active
}

func (m *ActiveChange) Decode(data []byte) error { return decodeInto(m, data) }

func (m *ActiveChange) Encode() []byte { return encodeFrom(m) }

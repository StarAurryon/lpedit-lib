package wire

// PresetChange announces the current preset: 12 bytes. Only the low byte of
// ID is significant, the parser reads m.data[8].
type PresetChange struct {
	Header Header // 0..8
	ID     uint32 // 8..12
}

func (m *PresetChange) Decode(data []byte) error { return decodeInto(m, data) }

func (m *PresetChange) Encode() []byte { return encodeFrom(m) }

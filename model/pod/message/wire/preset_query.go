package wire

// PresetQuery requests a preset: 12 bytes.
type PresetQuery struct {
	Header   Header // 0..8
	PresetID uint16 // 8..10
	SetID    uint16 // 10..12
}

func (m *PresetQuery) Decode(data []byte) error { return decodeInto(m, data) }

func (m *PresetQuery) Encode() []byte { return encodeFrom(m) }

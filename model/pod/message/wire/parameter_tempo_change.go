package wire

// ParameterTempoChange carries the tempo value of an item, parameter 0:
// 20 bytes.
type ParameterTempoChange struct {
	Header Header // 0..8
	Pad    uint32 // 8..12, always zero
	ItemID uint32 // 12..16
	Tempo  uint32 // 16..20
}

func (m *ParameterTempoChange) Decode(data []byte) error { return decodeInto(m, data) }

func (m *ParameterTempoChange) Encode() []byte { return encodeFrom(m) }

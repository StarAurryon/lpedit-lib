package wire

// ParameterTempoChange2 carries the tempo value of an item, parameter 2:
// 20 bytes. Same layout as ParameterTempoChange, different sub-type.
type ParameterTempoChange2 struct {
	Header Header // 0..8
	Pad    uint32 // 8..12, always zero
	ItemID uint32 // 12..16
	Tempo  uint32 // 16..20
}

func (m *ParameterTempoChange2) Decode(data []byte) error { return decodeInto(m, data) }

func (m *ParameterTempoChange2) Encode() []byte { return encodeFrom(m) }

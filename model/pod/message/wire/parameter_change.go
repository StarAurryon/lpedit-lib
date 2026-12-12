package wire

// parameterChangeLayout is the body shared by the three parameter changes:
// 28 bytes. Min and Max only differ by the header sub-type and by the value
// they carry.
type parameterChangeLayout struct {
	Header    Header  // 0..8
	Pad       uint32  // 8..12, always zero
	ItemID    uint32  // 12..16
	ValueType uint32  // 16..20
	ParamID   uint32  // 20..24
	Value     [4]byte // 24..28
}

// ParameterChange changes the current value of a parameter: 28 bytes.
type ParameterChange struct {
	parameterChangeLayout
}

func (m *ParameterChange) Decode(data []byte) error { return decodeInto(m, data) }

func (m *ParameterChange) Encode() []byte { return encodeFrom(m) }

package wire

// ParameterChangeMin changes the lower bound of a parameter: 28 bytes.
type ParameterChangeMin struct {
	parameterChangeLayout
}

func (m *ParameterChangeMin) Decode(data []byte) error { return decodeInto(m, data) }

func (m *ParameterChangeMin) Encode() []byte { return encodeFrom(m) }

package wire

// ParameterChangeMax changes the upper bound of a parameter: 28 bytes.
type ParameterChangeMax struct {
	parameterChangeLayout
}

func (m *ParameterChangeMax) Decode(data []byte) error { return decodeInto(m, data) }

func (m *ParameterChangeMax) Encode() []byte { return encodeFrom(m) }

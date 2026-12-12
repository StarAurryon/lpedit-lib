package wire

// StatusQuery asks the device about a status: 12 bytes.
type StatusQuery struct {
	Header   Header // 0..8
	StatusID uint32 // 8..12
}

func (m *StatusQuery) Decode(data []byte) error { return decodeInto(m, data) }

func (m *StatusQuery) Encode() []byte { return encodeFrom(m) }

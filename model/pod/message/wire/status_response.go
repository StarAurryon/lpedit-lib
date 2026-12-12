package wire

// StatusResponse answers a StatusQuery: 20 bytes. Status identifies the
// question (preset ID, set ID, save), Value the answer.
type StatusResponse struct {
	Header Header // 0..8
	Pad    uint32 // 8..12, always zero
	Status uint32 // 12..16
	Value  uint32 // 16..20
}

func (m *StatusResponse) Decode(data []byte) error { return decodeInto(m, data) }

func (m *StatusResponse) Encode() []byte { return encodeFrom(m) }

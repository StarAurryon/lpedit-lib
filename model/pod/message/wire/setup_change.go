package wire

// SetupChange carries a single setup setting: 24 bytes. SetupType says which
// parameter is targeted, Value holds its value.
type SetupChange struct {
	Header    Header  // 0..8
	Reserved  [8]byte // 8..16
	SetupType uint32  // 16..20
	Value     [4]byte // 20..24
}

func (m *SetupChange) Decode(data []byte) error { return decodeInto(m, data) }

func (m *SetupChange) Encode() []byte { return encodeFrom(m) }

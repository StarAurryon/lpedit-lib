package wire

// PresetSet writes a whole preset: 4108 bytes. The four bytes it has over a
// PresetLoad hold the targeted preset and set, and the name sits right after
// the header.
type PresetSet struct {
	Header   Header     // 0..8
	PresetID uint16     // 8..10
	SetID    uint16     // 10..12
	Name     [16]byte   // 12..28
	Payload  [4080]byte // 28..4108, item blocks and setup settings
}

func (m *PresetSet) Decode(data []byte) error { return decodeInto(m, data) }

func (m *PresetSet) Encode() []byte { return encodeFrom(m) }

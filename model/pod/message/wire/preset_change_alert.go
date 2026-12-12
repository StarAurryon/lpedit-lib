package wire

// PresetChangeAlert precedes a preset change: 8 bytes, the header alone.
type PresetChangeAlert struct {
	Header Header // 0..8
}

func (m *PresetChangeAlert) Decode(data []byte) error { return decodeInto(m, data) }

func (m *PresetChangeAlert) Encode() []byte { return encodeFrom(m) }

package wire

// ParamSlot is one parameter slot inside an item block: 20 bytes.
type ParamSlot struct {
	ID       uint32  // 0..4
	Current  [4]byte // 4..8
	Min      [4]byte // 8..12
	Max      [4]byte // 12..16
	Reserved [4]byte // 16..20, never read today
}

// ItemBlock describes one pedalboard item inside a PresetLoad: 256 bytes,
// that is a 16-byte header and twelve parameter slots.
type ItemBlock struct {
	Type     uint32        // 0..4
	Pos      uint16        // 4..6
	PosType  uint8         // 6
	Pad      uint8         // 7
	Active   uint8         // 8, non-zero means active
	Tempos   [2]byte       // 9..11, consumed by TempoFollower parameters
	Reserved [5]byte       // 11..16
	Slots    [12]ParamSlot // 16..256
}

package wire

// PresetLoad carries a whole preset: 4104 bytes. The twelve item blocks
// follow each other from offset 48, then come widely spaced isolated
// settings, grouped in Tail.
type PresetLoad struct {
	Header   Header         // 0..8
	Name     [16]byte       // 8..24
	Reserved [24]byte       // 24..48, never read
	Items    [12]ItemBlock  // 48..3120
	Tail     PresetLoadTail // 3120..4104
}

func (m *PresetLoad) Decode(data []byte) error { return decodeInto(m, data) }

func (m *PresetLoad) Encode() []byte { return encodeFrom(m) }

// PresetLoadTail groups the settings that follow the item blocks. Reserved
// areas are kept verbatim: they are not read today, but they are part of the
// frame and the round trip must stay exact. Comments give the absolute
// offset inside the message.
type PresetLoadTail struct {
	Reserved0 [4]byte   // 3120..3124
	DT0       [3]byte   // 3124..3127 : topology, class, mode
	Reserved1 [5]byte   // 3127..3132
	DT1       [3]byte   // 3132..3135 : topology, class, mode
	Reserved2 [277]byte // 3135..3412
	Cab0ER    [4]byte   // 3412..3416
	Reserved3 [4]byte   // 3416..3420
	Cab1ER    [4]byte   // 3420..3424
	Tempo     [4]byte   // 3424..3428
	Reserved4 [118]byte // 3428..3546
	GuitarZ   [4]byte   // 3546..3550
	Reserved5 [546]byte // 3550..4096
	Cab0Mic   byte      // 4096
	Cab1Mic   byte      // 4097
	Reserved6 [4]byte   // 4098..4102
	Input1    byte      // 4102
	Input2    byte      // 4103
}

package message

// Transport constants and message identifiers shared by the two directions.
const (
	// messageRead opens the frames the device sends, messageWrite the ones sent
	// to it. The byte slicing path never checked the read constant; Parse still
	// does not, but the value documents the layout.
	messageRead  uint32 = 1073743882
	messageWrite uint32 = 134299658
)

// Status identifiers used by StatusQuery and StatusResponse.
const (
	statusSave     uint32 = 0x00
	statusIDSet    uint32 = 0x09
	statusIDPreset uint32 = 0x08
)

// CurrentPreset and CurrentSet ask for the preset or set the controller is
// currently on, instead of an explicit identifier.
const (
	CurrentSet    uint16 = 0xFFFF
	CurrentPreset uint16 = 0xFFFF
)

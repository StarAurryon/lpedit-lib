package wire

import "unsafe"

// Protocol sizes, one per message. They are enforced at compile time at the
// bottom of this file: a layout that grows or shrinks by one byte breaks the
// build, not the session on the POD.
const (
	HeaderSize = 8

	PresetChangeAlertSize = 8

	PresetChangeSize = 12
	PresetQuerySize  = 12
	SetChangeSize    = 12
	SetLoadSize      = 12
	SetQuerySize     = 12
	StatusQuerySize  = 12

	ActiveChangeSize          = 20
	TypeChangeSize            = 20
	ParameterTempoChangeSize  = 20
	ParameterTempoChange2Size = 20
	StatusResponseSize        = 20

	SetupChangeSize = 24

	ParameterChangeSize    = 28
	ParameterChangeMinSize = 28
	ParameterChangeMaxSize = 28

	ParamSlotSize  = 20
	ItemBlockSize  = 256
	ItemBlockCount = 12

	PresetLoadSize     = 4104
	PresetLoadTailSize = 984
	PresetSetSize      = 4108
)

// Each pair of assertions fails at compile time if the in-memory size of the
// layout differs from the protocol one: only one of the two lines breaks.
var (
	_ [int(unsafe.Sizeof(Header{})) - HeaderSize]byte
	_ [HeaderSize - int(unsafe.Sizeof(Header{}))]byte

	_ [int(unsafe.Sizeof(PresetChangeAlert{})) - PresetChangeAlertSize]byte
	_ [PresetChangeAlertSize - int(unsafe.Sizeof(PresetChangeAlert{}))]byte

	_ [int(unsafe.Sizeof(PresetChange{})) - PresetChangeSize]byte
	_ [PresetChangeSize - int(unsafe.Sizeof(PresetChange{}))]byte

	_ [int(unsafe.Sizeof(PresetQuery{})) - PresetQuerySize]byte
	_ [PresetQuerySize - int(unsafe.Sizeof(PresetQuery{}))]byte

	_ [int(unsafe.Sizeof(SetChange{})) - SetChangeSize]byte
	_ [SetChangeSize - int(unsafe.Sizeof(SetChange{}))]byte

	_ [int(unsafe.Sizeof(SetLoad{})) - SetLoadSize]byte
	_ [SetLoadSize - int(unsafe.Sizeof(SetLoad{}))]byte

	_ [int(unsafe.Sizeof(SetQuery{})) - SetQuerySize]byte
	_ [SetQuerySize - int(unsafe.Sizeof(SetQuery{}))]byte

	_ [int(unsafe.Sizeof(StatusQuery{})) - StatusQuerySize]byte
	_ [StatusQuerySize - int(unsafe.Sizeof(StatusQuery{}))]byte

	_ [int(unsafe.Sizeof(ActiveChange{})) - ActiveChangeSize]byte
	_ [ActiveChangeSize - int(unsafe.Sizeof(ActiveChange{}))]byte

	_ [int(unsafe.Sizeof(TypeChange{})) - TypeChangeSize]byte
	_ [TypeChangeSize - int(unsafe.Sizeof(TypeChange{}))]byte

	_ [int(unsafe.Sizeof(ParameterTempoChange{})) - ParameterTempoChangeSize]byte
	_ [ParameterTempoChangeSize - int(unsafe.Sizeof(ParameterTempoChange{}))]byte

	_ [int(unsafe.Sizeof(ParameterTempoChange2{})) - ParameterTempoChange2Size]byte
	_ [ParameterTempoChange2Size - int(unsafe.Sizeof(ParameterTempoChange2{}))]byte

	_ [int(unsafe.Sizeof(StatusResponse{})) - StatusResponseSize]byte
	_ [StatusResponseSize - int(unsafe.Sizeof(StatusResponse{}))]byte

	_ [int(unsafe.Sizeof(SetupChange{})) - SetupChangeSize]byte
	_ [SetupChangeSize - int(unsafe.Sizeof(SetupChange{}))]byte

	_ [int(unsafe.Sizeof(ParameterChange{})) - ParameterChangeSize]byte
	_ [ParameterChangeSize - int(unsafe.Sizeof(ParameterChange{}))]byte

	_ [int(unsafe.Sizeof(ParameterChangeMin{})) - ParameterChangeMinSize]byte
	_ [ParameterChangeMinSize - int(unsafe.Sizeof(ParameterChangeMin{}))]byte

	_ [int(unsafe.Sizeof(ParameterChangeMax{})) - ParameterChangeMaxSize]byte
	_ [ParameterChangeMaxSize - int(unsafe.Sizeof(ParameterChangeMax{}))]byte

	_ [int(unsafe.Sizeof(ParamSlot{})) - ParamSlotSize]byte
	_ [ParamSlotSize - int(unsafe.Sizeof(ParamSlot{}))]byte

	_ [int(unsafe.Sizeof(ItemBlock{})) - ItemBlockSize]byte
	_ [ItemBlockSize - int(unsafe.Sizeof(ItemBlock{}))]byte

	_ [int(unsafe.Sizeof(PresetLoad{})) - PresetLoadSize]byte
	_ [PresetLoadSize - int(unsafe.Sizeof(PresetLoad{}))]byte

	_ [int(unsafe.Sizeof(PresetLoadTail{})) - PresetLoadTailSize]byte
	_ [PresetLoadTailSize - int(unsafe.Sizeof(PresetLoadTail{}))]byte

	_ [int(unsafe.Sizeof(PresetSet{})) - PresetSetSize]byte
	_ [PresetSetSize - int(unsafe.Sizeof(PresetSet{}))]byte
)

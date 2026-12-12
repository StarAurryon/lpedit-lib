package message

import (
	"encoding/binary"
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// newParser is the wire based implementation of one message, covering both
// directions: reading a frame into the model, and building a frame from the
// model.
type newParser struct {
	mtype  uint16
	smtype uint16
	size   int
	apply  func([]byte, *pod.Pod) (status.St, interface{}, error)
	from   func(wire.Header, pod.PedalBoardItem) ([]byte, error)
}

// newParserList lists every protocol message with its wire based implementation.
// A message missing here is still handled by the byte slicing path only, and
// newParse ignores it.
//
// The message type and sub-type live here and nowhere else: from implementations
// receive the header instead of writing it, so the two directions cannot drift
// apart on the wire identifiers.
//
// from is only set for the messages whose generator takes a pedalboard item;
// the others have their own signature (an ID, a parameter, a preset) and are
// compared directly by the differential test.
var newParserList = []newParser{
	{0x0004, 4864, wire.ActiveChangeSize, applyActiveChange, fromActiveChange},
	{0x0004, 0x1100, wire.TypeChangeSize, applyTypeChange, fromTypeChange},
	{0x0002, 0x2700, wire.PresetChangeSize, applyPresetChange, nil},
	{0x0001, 0x2300, wire.PresetChangeAlertSize, applyPresetChangeAlert, nil},
	{1025, 256, wire.PresetLoadSize, applyPresetLoad, nil},
	{1026, 512, wire.PresetSetSize, applyPresetSet, nil},
	{0x0002, 0, wire.PresetQuerySize, applyPresetQuery, nil},
	{0x0006, 11520, wire.ParameterChangeSize, applyParameterChange, nil},
	{0x0006, 11776, wire.ParameterChangeMinSize, applyParameterChangeMin, nil},
	{0x0006, 12032, wire.ParameterChangeMaxSize, applyParameterChangeMax, nil},
	{0x0004, 5120, wire.ParameterTempoChangeSize, applyParameterTempoChange, nil},
	{0x0004, 12544, wire.ParameterTempoChange2Size, applyParameterTempoChange2, nil},
	{0x0002, 0x2C00, wire.SetChangeSize, applySetChange, nil},
	{0x0006, 10496, wire.SetLoadSize, applySetLoad, nil},
	{0x0002, 10240, wire.SetQuerySize, applySetQuery, nil},
	{0x0005, 5632, wire.SetupChangeSize, applySetupChange, nil},
	{0x0004, 0x2200, wire.StatusResponseSize, applyStatusResponse, nil},
	{0x0002, 0x2100, wire.StatusQuerySize, applyStatusQuery, nil},
}

// header returns the wire header of this message with the given transport
// constant: messageRead for frames coming from the device, messageWrite for
// frames sent to it.
func (p newParser) header(magic uint32) wire.Header {
	h := wire.Header{Type: p.mtype, SubType: p.smtype}
	h.SetMagic(magic)
	return h
}

// build encodes an item into a frame ready to be sent.
func (p newParser) build(pbi pod.PedalBoardItem) ([]byte, error) {
	if p.from == nil {
		return nil, fmt.Errorf("0x%04x_0x%04x has no item based generator", p.mtype, p.smtype)
	}
	return p.from(p.header(messageWrite), pbi)
}

func lookupNewParser(mtype, smtype uint16) (newParser, bool) {
	for _, parser := range newParserList {
		if parser.mtype == mtype && parser.smtype == smtype {
			return parser, true
		}
	}
	return newParser{}, false
}

// newParse applies a frame through the wire layouts. The last return value
// reports whether the message has a wire based implementation yet: a frame of a
// message not listed in newParserList is left to the byte slicing path.
func newParse(data []byte, p *pod.Pod) (status.St, interface{}, error, bool) {
	if len(data) < wire.HeaderSize {
		return status.Warning, nil, fmt.Errorf("frame too short: %d bytes", len(data)), false
	}

	parser, ok := lookupNewParser(
		binary.LittleEndian.Uint16(data[0:2]),
		binary.LittleEndian.Uint16(data[6:8]),
	)
	if !ok {
		return status.None, nil, nil, false
	}

	ct, obj, err := parser.apply(data, p)
	return ct, obj, err, true
}

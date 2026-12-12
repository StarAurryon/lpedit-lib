package message

import (
	"encoding/binary"
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// parser is the implementation of one message, both directions: reading a frame
// into the model, and building a frame from the model.
type parser struct {
	mtype  uint16
	smtype uint16
	size   int
	apply  func([]byte, *pod.Pod) (status.St, pod.Data, error)
	from   func(wire.Header, pod.PedalBoardItem) ([]byte, error)
}

// parserList holds the eighteen protocol messages. The message type and
// sub-type live here and nowhere else: from implementations receive the header
// instead of writing it, so the two directions cannot drift apart on the wire
// identifiers.
//
// from is only set for the messages whose generator takes a pedalboard item;
// the others have their own signature (an identifier, a parameter, a preset)
// and are wired in gen.go.
var parserList = []parser{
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
// constant.
func (p parser) header(magic uint32) wire.Header {
	h := wire.Header{Type: p.mtype, SubType: p.smtype}
	h.SetMagic(magic)
	return h
}

// build encodes an item into a frame ready to be sent.
func (p parser) build(pbi pod.PedalBoardItem) ([]byte, error) {
	if p.from == nil {
		return nil, fmt.Errorf("0x%04x_0x%04x has no item based generator", p.mtype, p.smtype)
	}
	return p.from(p.header(messageWrite), pbi)
}

// errUnknown reports a message the package does not know.
func errUnknown(mtype, smtype uint16) error {
	return fmt.Errorf("no message 0x%04x_0x%04x", mtype, smtype)
}

func lookupParser(mtype, smtype uint16) (parser, bool) {
	for _, p := range parserList {
		if p.mtype == mtype && p.smtype == smtype {
			return p, true
		}
	}
	return parser{}, false
}

// emit builds a frame of the given message, handing the outgoing header to the
// per-message generator.
func emit(mtype, smtype uint16, generate func(wire.Header) ([]byte, error)) ([]byte, error) {
	p, ok := lookupParser(mtype, smtype)
	if !ok {
		return nil, errUnknown(mtype, smtype)
	}
	return generate(p.header(messageWrite))
}

// Parse applies a frame to the model and reports what changed, the same way the
// controller consumes it. The payload is the object the change applies to, nil
// for the statuses that carry none. A message the package does not know is
// reported as a warning rather than silently ignored.
func Parse(p *pod.Pod, data []byte) (status.St, pod.Data, error) {
	if len(data) < wire.HeaderSize {
		return status.Warning, nil, fmt.Errorf("frame too short: %d bytes", len(data))
	}

	mtype := binary.LittleEndian.Uint16(data[0:2])
	smtype := binary.LittleEndian.Uint16(data[6:8])

	parser, ok := lookupParser(mtype, smtype)
	if !ok {
		return status.Warning, nil, errUnknown(mtype, smtype)
	}

	return parser.apply(data, p)
}

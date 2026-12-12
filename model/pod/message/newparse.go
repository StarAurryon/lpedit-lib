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

// newParserList lists the messages already migrated. A message missing here is
// still handled by the byte slicing path only, and newParse ignores it.
//
// The message type and sub-type live here and nowhere else: from implementations
// receive the header instead of writing it, so the two directions cannot drift
// apart on the wire identifiers.
var newParserList = []newParser{
	{0x0004, 4864, wire.ActiveChangeSize, applyActiveChange, fromActiveChange},
	{0x0004, 0x1100, wire.TypeChangeSize, applyTypeChange, fromTypeChange},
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

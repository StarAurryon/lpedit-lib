package message

import (
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyTypeChange is the wire based counterpart of TypeChange.Parse.
func applyTypeChange(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.TypeChange)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	pbi := p.GetCurrentPreset().GetItem(m.ItemID)
	if pbi == nil {
		return status.Warning, nil, fmt.Errorf("item ID %d not found", m.ItemID)
	}

	if err := pbi.SetType(m.Type); err != nil {
		return status.Warning, nil, err
	}
	return status.TypeChange, pbi, nil
}

// fromTypeChange is the wire based counterpart of GenTypeChange.
func fromTypeChange(h wire.Header, pbi pod.PedalBoardItem) ([]byte, error) {
	pbiType := pbi.GetType()
	// Disabled Amp/Cab/Pedal are sent with the high bits set.
	if pbiType&0xFFFF == 0xFFFF {
		pbiType = (pbiType & 0xFFFF) + 0x7FFF0000
	}

	m := &wire.TypeChange{Header: h}
	m.ItemID = pbi.GetID()
	m.Type = pbiType
	return m.Encode(), nil
}

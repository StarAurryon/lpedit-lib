package message

import (
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyActiveChange is the wire based counterpart of ActiveChange.Parse: it
// decodes the layout, then applies it to the model.
func applyActiveChange(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.ActiveChange)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	pbi := p.GetCurrentPreset().GetItem(m.ItemID)
	if pbi == nil {
		return status.Warning, nil, fmt.Errorf("item ID %d not found", m.ItemID)
	}

	pbi.SetActive(m.Active > 0)
	return status.ActiveChange, pbi, nil
}

// fromActiveChange is the wire based counterpart of GenActiveChange.
func fromActiveChange(h wire.Header, pbi pod.PedalBoardItem) ([]byte, error) {
	m := &wire.ActiveChange{Header: h}
	m.ItemID = pbi.GetID()
	m.Active = pbi.GetActive2()
	return m.Encode(), nil
}

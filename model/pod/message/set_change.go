package message

import (
	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applySetChange is the wire based counterpart of SetChange.Parse.
func applySetChange(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.SetChange)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	p.SetCurrentSet(uint8(m.ID))
	return status.SetChange, p.GetCurrentSet(), nil
}

// fromSetChange is the wire based counterpart of GenSetChange.
func fromSetChange(h wire.Header, setID uint8) ([]byte, error) {
	m := &wire.SetChange{Header: h}
	m.ID = uint32(setID)
	return m.Encode(), nil
}

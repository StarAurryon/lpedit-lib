package message

import (
	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applySetLoad is the wire based counterpart of SetLoad.Parse. The name is not
// part of the fixed layout: the byte slicing path reads it past the header
// (m.data[12:]), so it is read from the frame here too.
func applySetLoad(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.SetLoad)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	p.GetCurrentSet().SetName(string(data[wire.SetLoadSize:]))
	return status.SetLoad, p.GetCurrentSet(), nil
}

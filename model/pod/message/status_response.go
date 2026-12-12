package message

import (
	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyStatusResponse is the wire based counterpart of StatusResponse.Parse: the
// answer either moves the current preset or the current set.
func applyStatusResponse(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.StatusResponse)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	switch m.Status {
	case statusIDPreset:
		p.SetCurrentPreset(uint8(m.Value))
		return status.PresetChange, p.GetCurrentPreset(), nil
	case statusIDSet:
		p.SetCurrentSet(uint8(m.Value))
		return status.SetChange, p.GetCurrentSet(), nil
	}

	return status.None, nil, nil
}

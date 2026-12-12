package message

import (
	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyPresetChange is the wire based counterpart of PresetChange.Parse.
func applyPresetChange(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.PresetChange)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	p.SetCurrentPreset(uint8(m.ID))
	return status.PresetChange, p.GetCurrentPreset(), nil
}

// fromPresetChange is the wire based counterpart of GenPresetChange.
func fromPresetChange(h wire.Header, presetID uint8) ([]byte, error) {
	m := &wire.PresetChange{Header: h}
	m.ID = uint32(presetID)
	return m.Encode(), nil
}

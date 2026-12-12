package message

import (
	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyPresetChangeAlert is the wire based counterpart of
// PresetChangeAlert.Parse, which ignores the frame.
func applyPresetChangeAlert(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.PresetChangeAlert)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	return status.None, nil, nil
}

// fromPresetChangeAlert mirrors GenPresetChangeAlert, which returns a message
// without payload: nothing to send until it is implemented on both sides.
func fromPresetChangeAlert(h wire.Header) ([]byte, error) { return nil, nil }

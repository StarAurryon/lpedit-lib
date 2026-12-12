package message

import (
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyPresetQuery mirrors the byte slicing path, which has no parse function for
// this message and answers a warning.
func applyPresetQuery(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.PresetQuery)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	return status.Warning, nil, fmt.Errorf("no parse function for PresetQuery")
}

// fromPresetQuery is the wire based counterpart of GenPresetQuery.
func fromPresetQuery(h wire.Header, presetID, setID uint16) ([]byte, error) {
	m := &wire.PresetQuery{Header: h, PresetID: presetID, SetID: setID}
	return m.Encode(), nil
}

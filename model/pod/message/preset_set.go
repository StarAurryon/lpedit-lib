package message

import (
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyPresetSet mirrors the byte slicing path, which has no parse function for
// this message and answers a warning.
func applyPresetSet(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.PresetSet)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	return status.Warning, nil, fmt.Errorf("no parse function for PresetSet")
}

// fromPresetSet is the wire based counterpart of GenPresetSet. Unlike the byte
// slicing path it does not patch the loaded frame in place: the payload is built
// from a decoded copy, so saving twice cannot accumulate stale positions.
func fromPresetSet(h wire.Header, preset *pod.Preset, loaded []byte, presetID, setID uint16) ([]byte, error) {
	load := new(wire.PresetLoad)
	if err := load.Decode(loaded); err != nil {
		return nil, err
	}

	for i, id := range itemBlockOrder {
		pos, posType := preset.GetItem(id).GetPos()
		load.Items[i].Pos = pos
		load.Items[i].PosType = uint8(posType)
	}

	// A PresetSet payload is the loaded frame from byte 24 on.
	payload := load.Encode()[24:]

	m := &wire.PresetSet{Header: h, PresetID: presetID, SetID: setID}
	m.Name = preset.GetName2()
	copy(m.Payload[:], payload)
	return m.Encode(), nil
}

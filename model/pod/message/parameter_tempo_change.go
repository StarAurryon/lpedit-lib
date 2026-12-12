package message

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyParameterTempoChange is the wire based counterpart of
// ParameterTempoChange.Parse: the tempo value always targets parameter 0.
func applyParameterTempoChange(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	return applyTempoValue(data, p, 0)
}

// applyParameterTempoChange2 is the wire based counterpart of
// ParameterTempoChange2.Parse: same frame, parameter 2.
func applyParameterTempoChange2(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	return applyTempoValue(data, p, 2)
}

func applyTempoValue(data []byte, p *pod.Pod, paramID uint32) (status.St, interface{}, error) {
	m := new(wire.ParameterTempoChange)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	pbi := p.GetCurrentPreset().GetItem(m.ItemID)
	if pbi == nil {
		return status.Warning, nil, fmt.Errorf("item ID %d not found", m.ItemID)
	}

	param := pbi.GetParam(paramID)
	if param == nil {
		return status.Warning, nil, fmt.Errorf("parameter ID %d not found", paramID)
	}

	// The device sends an integer; the byte slicing path reinterprets it as a
	// float32, so 5 becomes 5.0 and not the bits of 5.
	var value [4]byte
	binary.LittleEndian.PutUint32(value[:], math.Float32bits(float32(m.Tempo)))

	param.SetBinValueCurrent(value)
	return status.ParameterChange, param, nil
}

// fromParameterTempoChange is the wire based counterpart of both
// GenParameterTempoChange and GenParameterTempoChange2, which share the same
// body and only differ by the message sub-type.
func fromParameterTempoChange(h wire.Header, p pod.Parameter) ([]byte, error) {
	m := &wire.ParameterTempoChange{Header: h}
	m.ItemID = p.GetParent().(pod.PedalBoardItem).GetID()

	current := p.GetBinValueCurrent()
	if value := math.Float32frombits(binary.LittleEndian.Uint32(current[:])); value > 1 {
		m.Tempo = uint32(math.Round(float64(value)))
	}
	return m.Encode(), nil
}

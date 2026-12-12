package message

import (
	"fmt"
	"log"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyParameterChange is the wire based counterpart of ParameterChange.Parse.
func applyParameterChange(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	ct, obj, err := applyParameterValue(data, p, pod.Parameter.SetBinValueCurrent)
	if err != nil {
		return ct, obj, err
	}
	return status.ParameterChange, obj, nil
}

// applyParameterChangeMin is the wire based counterpart of
// ParameterChangeMin.Parse.
func applyParameterChangeMin(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	ct, obj, err := applyParameterValue(data, p, pod.Parameter.SetBinValueMin)
	if err != nil {
		return ct, obj, err
	}
	return status.ParameterChangeMin, obj, nil
}

// applyParameterChangeMax is the wire based counterpart of
// ParameterChangeMax.Parse, including its quirk: the byte slicing path returns a
// nil error even when the frame was not applied (parse.go). Reproduced until both
// paths are fixed together, so the differential test keeps comparing like with
// like.
func applyParameterChangeMax(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	ct, obj, err := applyParameterValue(data, p, pod.Parameter.SetBinValueMax)
	if err != nil {
		return ct, obj, nil
	}
	return status.ParameterChangeMax, obj, nil
}

// applyParameterValue is the body shared by the three parameter changes. A setter
// error is only logged, as the byte slicing path does: the frame is still
// reported as processed.
func applyParameterValue(data []byte, p *pod.Pod, set func(pod.Parameter, [4]byte) error) (status.St, interface{}, error) {
	m := new(wire.ParameterChange)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	pbi := p.GetCurrentPreset().GetItem(m.ItemID)
	if pbi == nil {
		return status.Warning, nil, fmt.Errorf("item ID %d not found", m.ItemID)
	}

	param := pbi.GetParam(m.ParamID)
	if param == nil {
		return status.Warning, nil, fmt.Errorf("parameter ID %d not found", m.ParamID)
	}

	if err := set(param, m.Value); err != nil {
		log.Printf("TODO: Fix the parameter type on pod.%s, parameter %s: %s \n",
			pbi.GetName(), param.GetName(), err)
	}
	return status.None, param, nil
}

// fromParameterChange is the wire based counterpart of GenParameterChange.
func fromParameterChange(h wire.Header, p pod.Parameter) ([]byte, error) {
	return fromParameterValue(h, p, p.GetBinValueCurrent())
}

// fromParameterChangeMin is the wire based counterpart of
// GenParameterChangeMin.
func fromParameterChangeMin(h wire.Header, p pod.Parameter) ([]byte, error) {
	return fromParameterValue(h, p, p.GetBinValueMin())
}

// fromParameterChangeMax is the wire based counterpart of
// GenParameterChangeMax.
func fromParameterChangeMax(h wire.Header, p pod.Parameter) ([]byte, error) {
	return fromParameterValue(h, p, p.GetBinValueMax())
}

func fromParameterValue(h wire.Header, p pod.Parameter, value [4]byte) ([]byte, error) {
	m := new(wire.ParameterChange)
	m.Header = h
	m.ItemID = p.GetParent().(pod.PedalBoardItem).GetID()
	m.ValueType = p.GetBinValueType()
	m.ParamID = p.GetID()
	m.Value = value
	return m.Encode(), nil
}

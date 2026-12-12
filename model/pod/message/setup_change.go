package message

import (
	"encoding/binary"
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// setupChangeTarget says which object a SetupChange sub-type modifies: a cab
// parameter, or a preset parameter.
type setupChangeTarget struct {
	cab     int // -1 for a preset parameter
	paramID uint32
}

// setupChangeTargets is the mapping the byte slicing path spells out as a sixteen
// case switch.
var setupChangeTargets = map[uint32]setupChangeTarget{
	0x32: {0, pod.CabERID},  // cab 0 emulation
	0x33: {1, pod.CabERID},  // cab 1 emulation
	0x34: {0, pod.CabMicID}, // cab 0 microphone
	0x35: {1, pod.CabMicID}, // cab 1 microphone
	0x57: {0, pod.CabLowCutID},
	0x58: {1, pod.CabLowCutID},
	0x59: {0, pod.CabResLevelID},
	0x5a: {1, pod.CabResLevelID},
	0x5b: {0, pod.CabThumpID},
	0x5c: {1, pod.CabThumpID},
	0x5d: {0, pod.CabDecayID},
	0x5e: {1, pod.CabDecayID},
	0x36: {-1, pod.PresetInput1Source},
	0x37: {-1, pod.PresetInput2Source},
	0x55: {-1, pod.PresetGuitarInZ},
	0x17: {-1, pod.PresetTempo},
}

// cabSetupTypes maps a cab parameter to the SetupChange sub-type that carries it.
var cabSetupTypes = map[[2]uint32]uint32{
	{0, pod.CabERID}:       0x32,
	{1, pod.CabERID}:       0x33,
	{0, pod.CabMicID}:      0x34,
	{1, pod.CabMicID}:      0x35,
	{0, pod.CabLowCutID}:   0x57,
	{1, pod.CabLowCutID}:   0x58,
	{0, pod.CabResLevelID}: 0x59,
	{1, pod.CabResLevelID}: 0x5a,
	{0, pod.CabThumpID}:    0x5b,
	{1, pod.CabThumpID}:    0x5c,
	{0, pod.CabDecayID}:    0x5d,
	{1, pod.CabDecayID}:    0x5e,
}

// presetSetupTypes maps a preset parameter to the SetupChange sub-type that
// carries it.
var presetSetupTypes = map[uint32]uint32{
	pod.PresetInput1Source: 0x36,
	pod.PresetInput2Source: 0x37,
	pod.PresetGuitarInZ:    0x55,
	pod.PresetTempo:        0x17,
}

// applySetupChange is the wire based counterpart of SetupChange.Parse.
func applySetupChange(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.SetupChange)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	target, ok := setupChangeTargets[m.SetupType]
	if !ok {
		return status.None, nil, nil
	}

	preset := p.GetCurrentPreset()
	if target.cab < 0 {
		return applyPresetParameter(preset, target.paramID, m.Value)
	}
	return applyCabParameter(preset, target.cab, target.paramID, m.Value)
}

func applyCabParameter(preset *pod.Preset, cabID int, paramID uint32, value [4]byte) (status.St, interface{}, error) {
	cab := preset.GetCab(cabID)
	if cab == nil {
		return status.Warning, nil, fmt.Errorf("can't find Cab %d", cabID)
	}

	param := cab.GetParam(paramID)
	if param == nil {
		return status.Warning, nil, fmt.Errorf("can't get param %d, for Cab %d", paramID, cabID)
	}

	if err := param.SetBinValueCurrent(value); err != nil {
		return status.Warning, nil, fmt.Errorf("cant set Cab ID %d parameter ID %d value: %s", cabID, paramID, err)
	}
	return status.ParameterChange, param, nil
}

func applyPresetParameter(preset *pod.Preset, paramID uint32, value [4]byte) (status.St, interface{}, error) {
	param := preset.GetParam(paramID)
	if param == nil {
		return status.Warning, nil, fmt.Errorf("can't get PedalBoard parameter ID %d", paramID)
	}

	if err := param.SetBinValueCurrent(value); err != nil {
		return status.Warning, nil, fmt.Errorf("cant set PedalBoard parameter ID %d value: %s", paramID, err)
	}
	return status.ParameterChange, param, nil
}

// fromSetupChange builds a SetupChange frame. The value type travels in the second
// half of the reserved area, at offset 12.
func fromSetupChange(h wire.Header, setupType, valueType uint32, value [4]byte) ([]byte, error) {
	m := &wire.SetupChange{Header: h, SetupType: setupType, Value: value}
	binary.LittleEndian.PutUint32(m.Reserved[4:], valueType)
	return m.Encode(), nil
}

// fromDTTopologyChange is the wire based counterpart of GenDTTopologyChange.
func fromDTTopologyChange(h wire.Header, dt *pod.DT) ([]byte, error) {
	return fromSetupChange(h, 0x26+uint32(dt.GetID())*3, pod.Int32Type, [4]byte{dt.GetBinTopology()})
}

// fromDTModeChange is the wire based counterpart of GenDTModeChange.
func fromDTModeChange(h wire.Header, dt *pod.DT) ([]byte, error) {
	return fromSetupChange(h, 0x27+uint32(dt.GetID())*3, pod.Int32Type, [4]byte{dt.GetBinMode()})
}

// fromDTClassChange is the wire based counterpart of GenDTClassChange.
func fromDTClassChange(h wire.Header, dt *pod.DT) ([]byte, error) {
	return fromSetupChange(h, 0x28+uint32(dt.GetID())*3, pod.Int32Type, [4]byte{dt.GetBinClass()})
}

// fromParameterCabChange is the wire based counterpart of
// GenParameterCabChange. An unmatched parameter keeps sub-type zero, as the byte
// slicing path does.
func fromParameterCabChange(h wire.Header, p pod.Parameter) ([]byte, error) {
	cabID := p.GetParent().(pod.PedalBoardItem).GetID() / 2
	return fromSetupChange(h, cabSetupTypes[[2]uint32{cabID, p.GetID()}],
		p.GetBinValueType(), p.GetBinValueCurrent())
}

// fromParameterPedalBoardChange is the wire based counterpart of
// GenParameterPedalBoardChange, with the same unmatched case.
func fromParameterPedalBoardChange(h wire.Header, p pod.Parameter) ([]byte, error) {
	return fromSetupChange(h, presetSetupTypes[p.GetID()], p.GetBinValueType(), p.GetBinValueCurrent())
}

package message

import (
	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
)

// Generators: the model to frame direction, one function per message. They
// return the payload only; framing is the RawMessage layer's job.
//
// The message type and sub-type are read from parserList, so a generator can
// never announce a different message than the one Parse dispatches on.

func GenActiveChange(pbi pod.PedalBoardItem) ([]byte, error) {
	p, ok := lookupParser(0x0004, 4864)
	if !ok {
		return nil, errUnknown(0x0004, 4864)
	}
	return p.build(pbi)
}

func GenTypeChange(pbi pod.PedalBoardItem) ([]byte, error) {
	p, ok := lookupParser(0x0004, 0x1100)
	if !ok {
		return nil, errUnknown(0x0004, 0x1100)
	}
	return p.build(pbi)
}

func GenParameterChange(p pod.Parameter) ([]byte, error) {
	return emit(0x0006, 11520, func(h wire.Header) ([]byte, error) { return fromParameterChange(h, p) })
}

func GenParameterChangeMin(p pod.Parameter) ([]byte, error) {
	return emit(0x0006, 11776, func(h wire.Header) ([]byte, error) { return fromParameterChangeMin(h, p) })
}

func GenParameterChangeMax(p pod.Parameter) ([]byte, error) {
	return emit(0x0006, 12032, func(h wire.Header) ([]byte, error) { return fromParameterChangeMax(h, p) })
}

func GenParameterTempoChange(p pod.Parameter) ([]byte, error) {
	return emit(0x0004, 5120, func(h wire.Header) ([]byte, error) { return fromParameterTempoChange(h, p) })
}

func GenParameterTempoChange2(p pod.Parameter) ([]byte, error) {
	return emit(0x0004, 12544, func(h wire.Header) ([]byte, error) { return fromParameterTempoChange(h, p) })
}

func GenParameterCabChange(p pod.Parameter) ([]byte, error) {
	return emit(0x0005, 5632, func(h wire.Header) ([]byte, error) { return fromParameterCabChange(h, p) })
}

func GenParameterPedalBoardChange(p pod.Parameter) ([]byte, error) {
	return emit(0x0005, 5632, func(h wire.Header) ([]byte, error) { return fromParameterPedalBoardChange(h, p) })
}

func GenDTTopologyChange(dt *pod.DT) ([]byte, error) {
	return emit(0x0005, 5632, func(h wire.Header) ([]byte, error) { return fromDTTopologyChange(h, dt) })
}

func GenDTModeChange(dt *pod.DT) ([]byte, error) {
	return emit(0x0005, 5632, func(h wire.Header) ([]byte, error) { return fromDTModeChange(h, dt) })
}

func GenDTClassChange(dt *pod.DT) ([]byte, error) {
	return emit(0x0005, 5632, func(h wire.Header) ([]byte, error) { return fromDTClassChange(h, dt) })
}

func GenPresetChange(presetID uint8) ([]byte, error) {
	return emit(0x0002, 0x2700, func(h wire.Header) ([]byte, error) { return fromPresetChange(h, presetID) })
}

func GenPresetQuery(presetID, setID uint16) ([]byte, error) {
	return emit(0x0002, 0, func(h wire.Header) ([]byte, error) { return fromPresetQuery(h, presetID, setID) })
}

// GenPresetSet writes a preset. loaded is the payload of the last PresetLoad
// received: it carries the fields the model does not describe, and only the item
// positions are overwritten. A nil or short payload is reported as an error
// rather than patched blindly.
func GenPresetSet(preset *pod.Preset, loaded []byte, presetID, setID uint16) ([]byte, error) {
	return emit(1026, 512, func(h wire.Header) ([]byte, error) {
		return fromPresetSet(h, preset, loaded, presetID, setID)
	})
}

func GenSetChange(setID uint8) ([]byte, error) {
	return emit(0x0002, 0x2C00, func(h wire.Header) ([]byte, error) { return fromSetChange(h, setID) })
}

func GenSetQuery(id uint32) ([]byte, error) {
	return emit(0x0002, 10240, func(h wire.Header) ([]byte, error) { return fromSetQuery(h, id) })
}

func GenStatusQueryPresetID() ([]byte, error) {
	return emit(0x0002, 0x2100, func(h wire.Header) ([]byte, error) { return fromStatusQuery(h, statusIDPreset) })
}

func GenStatusQuerySetID() ([]byte, error) {
	return emit(0x0002, 0x2100, func(h wire.Header) ([]byte, error) { return fromStatusQuery(h, statusIDSet) })
}

func GenStatusQuerySave() ([]byte, error) {
	return emit(0x0002, 0x2100, func(h wire.Header) ([]byte, error) { return fromStatusQuery(h, statusSave) })
}

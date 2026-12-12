package message

import (
	"encoding/binary"
	"log"
	"math"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// itemBlockOrder is the order in which the item blocks follow each other in a
// PresetLoad: the two amps first, then the two cabs, then the eight pedals.
var itemBlockOrder = []uint32{0, 2, 1, 3, 4, 5, 6, 7, 8, 9, 10, 11}

// cabParamOrder is the order of the four parameters a cab carries in its block.
var cabParamOrder = []uint32{pod.CabLowCutID, pod.CabResLevelID, pod.CabThumpID, pod.CabDecayID}

// applyPresetLoad is the wire based counterpart of PresetLoad.Parse.
func applyPresetLoad(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.PresetLoad)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	preset := p.GetCurrentPreset()
	preset.SetName(m.Name)

	for i, id := range itemBlockOrder {
		applyItemBlock(preset, &m.Items[i], id)
	}

	applyDT(preset, m.Tail.DT0, m.Tail.DT1)
	applyCabs(preset, m.Tail)
	applySetup(preset, m.Tail)

	return status.PresetLoad, preset, nil
}

// applyItemBlock fills one item from its block. The type is applied first: it
// replaces the whole parameter set, and the loop below depends on it.
func applyItemBlock(preset *pod.Preset, block *wire.ItemBlock, id uint32) {
	pbi := preset.GetItem(id)

	// An unknown or disabled type is kept as is, as the byte slicing path does.
	_ = pbi.SetType(block.Type)
	pbi.SetPosWithoutCheck(block.Pos, pod.PedalBoardItemPosition(block.PosType))
	pbi.SetActive(block.Active == 1)

	tempos := []byte{block.Tempos[0], block.Tempos[1]}

	if _, isCab := pbi.(*pod.Cab); isCab {
		for i, paramID := range cabParamOrder {
			applyParameterCab(pbi, &block.Slots[i], paramID)
		}
		return
	}

	for i := uint16(0); i < pbi.GetParamLen(); i++ {
		applyParameterNormal(pbi, &block.Slots[i], &tempos)
	}
}

// applyParameterCab reads the single meaningful value of a cab slot: cab
// parameters are identified by the slot position, not by an ID in the frame.
func applyParameterCab(pbi pod.PedalBoardItem, slot *wire.ParamSlot, paramID uint32) {
	param := pbi.GetParam(paramID)
	if param == nil {
		log.Printf("TODO: Parameter ID %d does not exist on item type %s\n", paramID, pbi.GetName())
		return
	}

	if err := param.SetBinValueCurrent(slot.Current); err != nil {
		log.Printf("TODO: Fix the parameter type on pod.%s, parameter %s current : %s \n",
			pbi.GetName(), param.GetName(), err)
	}
}

// applyParameterNormal fills current, min and max of one parameter. Tempo
// followers take their current value from the two tempo bytes of the item block
// instead of the frame, when those bytes carry something meaningful.
func applyParameterNormal(pbi pod.PedalBoardItem, slot *wire.ParamSlot, tempos *[]byte) {
	param := pbi.GetParam(slot.ID)
	if param == nil {
		log.Printf("TODO: Parameter ID %d does not exist on pod.type %s\n", slot.ID, pbi.GetName())
		return
	}

	value := slot.Current
	if _, isTempoFollower := param.(*pod.TempoFollowerParam); isTempoFollower {
		tempo, rest := (*tempos)[0], (*tempos)[1:]
		*tempos = rest
		if tempo > 1 {
			binary.LittleEndian.PutUint32(value[:], math.Float32bits(float32(tempo)))
		}
	}

	if err := param.SetBinValueCurrent(value); err != nil {
		log.Printf("TODO: Fix the parameter type on pod.%s, parameter %s current : %s \n",
			pbi.GetName(), param.GetName(), err)
	}
	if err := param.SetBinValueMin(slot.Min); err != nil {
		log.Printf("TODO: Fix the parameter type on pod.%s, parameter %s min: %s \n",
			pbi.GetName(), param.GetName(), err)
	}
	if err := param.SetBinValueMax(slot.Max); err != nil {
		log.Printf("TODO: Fix the parameter type on pod.%s, parameter %s max: %s \n",
			pbi.GetName(), param.GetName(), err)
	}
}

// applyDT fills the two DT blocks: topology, class and mode, one byte each.
func applyDT(preset *pod.Preset, blocks ...[3]byte) {
	for i, block := range blocks {
		dt := preset.GetDT(i)
		if dt == nil {
			log.Printf("Can't find DT ID %d\n", i)
			continue
		}

		if err := dt.SetBinTopology(block[0]); err != nil {
			log.Printf("Error while setting DT ID %d Topology: %s\n", i, err)
		}
		if err := dt.SetBinClass(block[1]); err != nil {
			log.Printf("Error while setting DT ID %d Class: %s\n", i, err)
		}
		if err := dt.SetBinMode(block[2]); err != nil {
			log.Printf("Error while setting DT ID %d Mode: %s\n", i, err)
		}
	}
}

// applyCabs fills the cab settings that live outside the item blocks: cabinet
// emulation and microphone, one word each for the former, one byte for the latter.
func applyCabs(preset *pod.Preset, tail wire.PresetLoadTail) {
	cabs := []*pod.Cab{preset.GetCab(0), preset.GetCab(1)}
	emulations := [][4]byte{tail.Cab0ER, tail.Cab1ER}
	mics := []byte{tail.Cab0Mic, tail.Cab1Mic}

	for i, cab := range cabs {
		if cab == nil {
			log.Printf("Can't find Cab ID %d\n", i)
			continue
		}

		if param := cab.GetParam(pod.CabERID); param == nil {
			log.Printf("Can't find Cab ID %d, parameter %d\n", i, pod.CabERID)
		} else if err := param.SetBinValueCurrent(emulations[i]); err != nil {
			log.Printf("Can't set value Cab ID %d, parameter %d: %s\n", i, pod.CabERID, err)
		}

		if param := cab.GetParam(pod.CabMicID); param == nil {
			log.Printf("Can't find Cab ID %d, parameter %d\n", i, pod.CabMicID)
		} else if err := param.SetBinValueCurrent([4]byte{mics[i]}); err != nil {
			log.Printf("Can't set value Cab ID %d, parameter %d: %s\n", i, pod.CabMicID, err)
		}
	}
}

// applySetup fills the preset level settings: tempo, guitar in-Z and the two input
// sources.
func applySetup(preset *pod.Preset, tail wire.PresetLoadTail) {
	params := []uint32{pod.PresetTempo, pod.PresetGuitarInZ, pod.PresetInput1Source, pod.PresetInput2Source}
	values := [][4]byte{tail.Tempo, tail.GuitarZ, {tail.Input1}, {tail.Input2}}

	for i, paramID := range params {
		param := preset.GetParam(paramID)
		if param == nil {
			log.Printf("Can't find PedalBoard Parameter ID %d\n", paramID)
			continue
		}
		if err := param.SetBinValueCurrent(values[i]); err != nil {
			log.Printf("Error while setting PedalBoard Parameter ID %d: %s\n", paramID, err)
		}
	}
}

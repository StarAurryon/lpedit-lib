package message

// Fixtures shared by the characterisation and differential tests: a typed
// preset (items carrying real amp, cab and pedal types) and the PresetLoad
// frame that carries it.

import (
	"encoding/binary"
	"math"
	"math/rand"
	"sort"

	"github.com/StarAurryon/lpedit-lib/model/pod"
)

const (
	pbiOffset     = 48
	pbiSize       = 256
	paramSlotSize = 20
	presetLoadLen = 4104

	// Globals outside the item blocks, mirroring parseDT, parseCabs and parseSetup.
	dtOffset      = 3124 // topology, class, mode, per DT
	cabEROffset   = 3412 // list index, 4 bytes, cab 0 then cab 1 at +8
	cabMicOffset  = 4096 // list index, 1 byte, cab 0 then cab 1 at +1
	tempoOffset   = 3424
	guitarZOffset = 3546
	input1Offset  = 4102
	input2Offset  = 4103
)

// typedPreset returns a preset whose twelve items carry real types (amps,
// cabs and pedals taken from the model tables), drawn reproducibly.
func typedPreset(r *rand.Rand) *pod.Preset {
	preset := pod.NewPod().GetCurrentPreset()
	for _, id := range itemBlockOrder {
		assignRealType(preset.GetItem(id), r)
	}
	return preset
}

// assignRealType gives an item a type taken from the model tables and
// returns the matching code. GetPedalType returns a map, hence sorting the
// sub-types to stay reproducible.
func assignRealType(item pod.PedalBoardItem, r *rand.Rand) uint32 {
	switch typed := item.(type) {
	case *pod.Amp:
		names := pod.GetAmpType()
		typed.SetType2(names[r.Intn(len(names))], "")
	case *pod.Cab:
		names := pod.GetCabType()
		typed.SetType2(names[r.Intn(len(names))], "")
	case *pod.Pedal:
		pedals := pod.GetPedalType()
		stypes := make([]string, 0, len(pedals))
		for stype := range pedals {
			stypes = append(stypes, stype)
		}
		sort.Strings(stypes)
		stype := stypes[r.Intn(len(stypes))]
		names := pedals[stype]
		typed.SetType2(stype, names[r.Intn(len(names))])
	}
	return item.GetType()
}

// contextPayload builds the PresetLoad frame of a typed preset: real item
// types and parameter IDs, random values, stable positions.
func contextPayload(preset *pod.Preset, r *rand.Rand) []byte {
	data := make([]byte, presetLoadLen)
	r.Read(data)

	binary.LittleEndian.PutUint16(data[0:2], 1025)
	binary.LittleEndian.PutUint32(data[2:6], messageRead)
	binary.LittleEndian.PutUint16(data[6:8], 256)

	name := preset.GetName2()
	copy(data[8:24], name[:])

	for i, id := range itemBlockOrder {
		block := pbiOffset + i*pbiSize
		pbi := preset.GetItem(id)

		binary.LittleEndian.PutUint32(data[block:block+4], pbi.GetType())
		data[block+8] = 1

		// A cab only carries four parameters in its block, identified by
		// their protocol ID and not by the slot content (parseCabs).
		var paramIDs []uint32
		if _, isCab := pbi.(*pod.Cab); isCab {
			paramIDs = []uint32{pod.CabLowCutID, pod.CabResLevelID, pod.CabThumpID, pod.CabDecayID}
		} else {
			for _, param := range pbi.GetParams() {
				paramIDs = append(paramIDs, param.GetID())
			}
		}

		for j, paramID := range paramIDs {
			if j >= 12 {
				break
			}
			slot := block + 16 + j*paramSlotSize
			binary.LittleEndian.PutUint32(data[slot:slot+4], paramID)
		}
	}

	// Globals outside the item blocks are read at fixed offsets by parseDT,
	// parseCabs and parseSetup, and their setters only accept precise
	// values: 0 or 0x7f for the DTs, a list index for cabs and inputs.
	// Random bytes there are all rejected, and a shifted offset would then
	// go unnoticed.
	binary.LittleEndian.PutUint32(data[tempoOffset:tempoOffset+4], math.Float32bits(97))

	// Distinct values from one DT to the other, so an index swap shows up in
	// the golden.
	data[dtOffset], data[dtOffset+1], data[dtOffset+2] = 1, 0x7f, 0x7f
	data[dtOffset+8], data[dtOffset+9], data[dtOffset+10] = 3, 0, 0

	binary.LittleEndian.PutUint32(data[cabEROffset:cabEROffset+4], 1)
	binary.LittleEndian.PutUint32(data[cabEROffset+8:cabEROffset+12], 4)
	data[cabMicOffset] = 1
	data[cabMicOffset+1] = 4

	// Input 1 and 2 are two neighbouring bytes, but each is read as four
	// bytes (parseSetup). setBinValue masks to 8 bits, so only the low byte
	// counts and the overlap is harmless.
	data[guitarZOffset] = 2
	data[input1Offset] = 2
	data[input2Offset] = 0

	return data
}

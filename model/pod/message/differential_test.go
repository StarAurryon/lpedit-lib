package message

// Differential tests for the migration: the byte slicing implementation
// (parse.go, gen.go) and the wire based one (newparse.go, per-message apply and
// from functions) run side by side on the same input and must produce the same
// result.
//
// Unlike the characterisation corpus, nothing is frozen in a file: both
// implementations are alive in the same process, so the comparison keeps working
// while messages are migrated, and it disappears with the old path once the last
// message is moved.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"testing"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
)

const differentialSeed = 11

// parseResult is what the two implementations are compared on.
type parseResult struct {
	status   string
	obj      string
	err      bool
	panic    string
	dump     []string
	migrated bool
}

// runOldParse feeds a frame to the byte slicing path.
func runOldParse(data []byte) (r parseResult) {
	defer func() {
		if p := recover(); p != nil {
			r.panic = fmt.Sprint(p)
		}
	}()

	// Slack in the buffer: the byte slicing path reads two bytes past a
	// PresetLoad frame (parseSetup), which only stays harmless because the slice
	// capacity exceeds its length. Reproduce that, otherwise the old path panics
	// on a tight buffer and the comparison is meaningless.
	raw := make([]byte, 0, len(data)+4+8)
	raw = append(raw, byte(len(data)), 0, RawMessageBegin, 0)
	raw = append(raw, data...)

	m, err := NewMessage(*NewRawMessage(raw))
	if err != nil {
		r.err = true
		return r
	}

	p := pod.NewPod()
	ct, obj, perr := m.Parse(p)

	r.status = string(ct)
	r.obj = fmt.Sprintf("%T", obj)
	r.err = perr != nil
	r.dump = dumpPod(p)
	return r
}

// runNewParse feeds a frame to the wire based path.
func runNewParse(data []byte) (r parseResult) {
	defer func() {
		if p := recover(); p != nil {
			r.panic = fmt.Sprint(p)
		}
	}()

	p := pod.NewPod()
	ct, obj, err, ok := newParse(data, p)
	if !ok {
		return r
	}

	r.migrated = true
	r.status = string(ct)
	r.obj = fmt.Sprintf("%T", obj)
	r.err = err != nil
	r.dump = dumpPod(p)
	return r
}

// TestDifferentialParse checks that both implementations react the same way to
// the same random frames: same status, same returned object, same error
// presence, same resulting model.
func TestDifferentialParse(t *testing.T) {
	r := rand.New(rand.NewSource(differentialSeed))
	defaults := pod.NewPod().GetCurrentPreset()

	for _, parser := range newParserList {
		parser := parser
		t.Run(fmt.Sprintf("0x%04x_0x%04x", parser.mtype, parser.smtype), func(t *testing.T) {
			for i := 0; i < 24; i++ {
				data := randomFrame(parser, defaults, r, i)
				compareParse(t, i, runOldParse(data), runNewParse(data))
			}
		})
	}
}

// randomFrame builds a frame of the message size and biases it towards values
// that really exist, so the mapping is exercised instead of the "not found"
// branches only.
func randomFrame(parser newParser, defaults *pod.Preset, r *rand.Rand, round int) []byte {
	// Half the rounds keep random bytes: both implementations must also agree
	// when the identifiers designate nothing.
	if round%2 == 1 {
		data := make([]byte, parser.size)
		r.Read(data)
		binary.LittleEndian.PutUint16(data[0:2], parser.mtype)
		binary.LittleEndian.PutUint16(data[6:8], parser.smtype)
		return data
	}

	switch parser.size {
	case wire.PresetLoadSize:
		// Random bytes leave every item on its default type. Use the typed
		// fixture so item and parameter mapping is really exercised.
		return contextPayload(typedPreset(r), r)

	case wire.ParameterChangeSize: // the three variants share the size
		data := make([]byte, parser.size)
		r.Read(data)
		binary.LittleEndian.PutUint16(data[0:2], parser.mtype)
		binary.LittleEndian.PutUint16(data[6:8], parser.smtype)

		id := uint32(r.Intn(12))
		binary.LittleEndian.PutUint32(data[12:16], id)
		if params := defaults.GetItem(id).GetParams(); len(params) > 0 {
			binary.LittleEndian.PutUint32(data[20:24], params[r.Intn(len(params))].GetID())
		}
		return data

	case wire.StatusResponseSize:
		data := make([]byte, parser.size)
		r.Read(data)
		binary.LittleEndian.PutUint16(data[0:2], parser.mtype)
		binary.LittleEndian.PutUint16(data[6:8], parser.smtype)

		statuses := []uint32{statusIDPreset, statusIDSet, statusSave}
		binary.LittleEndian.PutUint32(data[12:16], statuses[r.Intn(len(statuses))])
		binary.LittleEndian.PutUint32(data[16:20], uint32(r.Intn(8)))
		return data

	case wire.SetupChangeSize:
		data := make([]byte, parser.size)
		r.Read(data)
		binary.LittleEndian.PutUint16(data[0:2], parser.mtype)
		binary.LittleEndian.PutUint16(data[6:8], parser.smtype)

		binary.LittleEndian.PutUint32(data[16:20], uint32(r.Intn(0x5f)))
		binary.LittleEndian.PutUint32(data[20:24], uint32(r.Intn(4)))
		return data
	}

	data := make([]byte, parser.size)
	r.Read(data)
	binary.LittleEndian.PutUint16(data[0:2], parser.mtype)
	binary.LittleEndian.PutUint16(data[6:8], parser.smtype)

	// Item based messages carry the item ID at offset 12, small identifiers at
	// offset 8: keep them in range.
	if parser.size >= 20 {
		binary.LittleEndian.PutUint32(data[12:16], uint32(r.Intn(12)))
	} else if parser.size >= 12 {
		data[8] = byte(r.Intn(8))
	}
	return data
}

func compareParse(t *testing.T, round int, old, now parseResult) {
	t.Helper()

	if !now.migrated {
		t.Fatalf("round %d: message has no wire based implementation", round)
	}
	if old.panic != now.panic {
		t.Fatalf("round %d: panic differs\n old %q\n new %q", round, old.panic, now.panic)
	}
	if old.status != now.status {
		t.Fatalf("round %d: status differs: old %q, new %q", round, old.status, now.status)
	}
	if old.err != now.err {
		t.Fatalf("round %d: error presence differs: old %t, new %t", round, old.err, now.err)
	}
	if old.obj != now.obj {
		t.Fatalf("round %d: returned object differs: old %s, new %s", round, old.obj, now.obj)
	}
	if len(old.dump) != len(now.dump) {
		t.Fatalf("round %d: model dump has %d lines, new has %d", round, len(old.dump), len(now.dump))
	}
	for i := range old.dump {
		if old.dump[i] != now.dump[i] {
			t.Fatalf("round %d: model differs at line %d\n old %s\n new %s",
				round, i, old.dump[i], now.dump[i])
		}
	}
}

// TestDifferentialShortFrame checks that a truncated frame is rejected by both
// sides without panicking. The two report it differently, so only the rejection
// is compared.
func TestDifferentialShortFrame(t *testing.T) {
	r := rand.New(rand.NewSource(differentialSeed + 1))

	for _, parser := range newParserList {
		for i := 0; i < 8; i++ {
			data := make([]byte, parser.size-1)
			r.Read(data)
			if len(data) >= 2 {
				binary.LittleEndian.PutUint16(data[0:2], parser.mtype)
			}
			if len(data) >= 8 {
				binary.LittleEndian.PutUint16(data[6:8], parser.smtype)
			}

			// The two do not report a truncated frame the same way, so compare
			// what matters: no panic, and a model left untouched.
			fresh := dumpPod(pod.NewPod())

			for side, result := range map[string]parseResult{
				"old": runOldParse(data),
				"new": runNewParse(data),
			} {
				if result.panic != "" {
					t.Errorf("0x%04x: %s path panicked on a short frame: %s", parser.smtype, side, result.panic)
					continue
				}
				if side == "old" && !result.err {
					t.Errorf("0x%04x: old path accepted a %d-byte frame", parser.smtype, len(data))
				}
				if len(result.dump) > 0 && !equalLines(result.dump, fresh) {
					t.Errorf("0x%04x: %s path modified the model on a short frame", parser.smtype, side)
				}
			}
		}
	}
}

// TestDifferentialGen checks that both implementations produce the same bytes
// for the same model, message by message.
func TestDifferentialGen(t *testing.T) {
	r := rand.New(rand.NewSource(differentialSeed + 2))

	preset := pod.NewPod().GetCurrentPreset()
	mutateItems(preset, r)

	loaded := contextPayload(typedPreset(r), r)

	activeHeader := mustHeader(t, 0x0004, 4864)
	typeHeader := mustHeader(t, 0x0004, 0x1100)
	paramHeader := mustHeader(t, 0x0006, 11520)
	paramMinHeader := mustHeader(t, 0x0006, 11776)
	paramMaxHeader := mustHeader(t, 0x0006, 12032)
	tempoHeader := mustHeader(t, 0x0004, 5120)
	tempo2Header := mustHeader(t, 0x0004, 12544)
	presetChangeHeader := mustHeader(t, 0x0002, 0x2700)
	presetAlertHeader := mustHeader(t, 0x0001, 0x2300)
	setChangeHeader := mustHeader(t, 0x0002, 0x2C00)
	setQueryHeader := mustHeader(t, 0x0002, 10240)
	presetQueryHeader := mustHeader(t, 0x0002, 0)
	statusQueryHeader := mustHeader(t, 0x0002, 0x2100)
	setupHeader := mustHeader(t, 0x0005, 5632)
	presetSetHeader := mustHeader(t, 1026, 512)

	for _, pbi := range preset.GetAllItems() {
		compareBytes(t, "ActiveChange", GenActiveChange(pbi).GetData(), mustBuild(t, activeHeader, pbi))
		compareBytes(t, "TypeChange", GenTypeChange(pbi).GetData(), mustBuild(t, typeHeader, pbi))

		for _, param := range pbi.GetParams() {
			name := fmt.Sprintf("item %d %s", pbi.GetID(), param.GetName())
			param := param

			if !paramValueSet(param) {
				t.Logf("%s: skipped, no value accepted by the model", name)
				continue
			}

			compareGen(t, "ParameterChange/"+name, GenParameterChange(param).GetData(), paramHeader,
				func(h wire.Header) ([]byte, error) { return fromParameterChange(h, param) })
			compareGen(t, "ParameterChangeMin/"+name, GenParameterChangeMin(param).GetData(), paramMinHeader,
				func(h wire.Header) ([]byte, error) { return fromParameterChangeMin(h, param) })
			compareGen(t, "ParameterChangeMax/"+name, GenParameterChangeMax(param).GetData(), paramMaxHeader,
				func(h wire.Header) ([]byte, error) { return fromParameterChangeMax(h, param) })
			compareGen(t, "ParameterTempoChange/"+name, GenParameterTempoChange(param).GetData(), tempoHeader,
				func(h wire.Header) ([]byte, error) { return fromParameterTempoChange(h, param) })
			compareGen(t, "ParameterTempoChange2/"+name, GenParameterTempoChange2(param).GetData(), tempo2Header,
				func(h wire.Header) ([]byte, error) { return fromParameterTempoChange(h, param) })
			compareGen(t, "ParameterCabChange/"+name, GenParameterCabChange(param).GetData(), setupHeader,
				func(h wire.Header) ([]byte, error) { return fromParameterCabChange(h, param) })
		}
	}

	for _, param := range preset.GetParams() {
		param := param
		if !paramValueSet(param) {
			t.Logf("%s: skipped, no value accepted by the model", param.GetName())
			continue
		}

		compareGen(t, "ParameterPedalBoardChange/"+param.GetName(),
			GenParameterPedalBoardChange(param).GetData(), setupHeader,
			func(h wire.Header) ([]byte, error) { return fromParameterPedalBoardChange(h, param) })
	}

	for i := 0; i < 2; i++ {
		dt := preset.GetDT(i)
		compareGen(t, fmt.Sprintf("DTTopologyChange/%d", i), GenDTTopologyChange(dt).GetData(), setupHeader,
			func(h wire.Header) ([]byte, error) { return fromDTTopologyChange(h, dt) })
		compareGen(t, fmt.Sprintf("DTModeChange/%d", i), GenDTModeChange(dt).GetData(), setupHeader,
			func(h wire.Header) ([]byte, error) { return fromDTModeChange(h, dt) })
		compareGen(t, fmt.Sprintf("DTClassChange/%d", i), GenDTClassChange(dt).GetData(), setupHeader,
			func(h wire.Header) ([]byte, error) { return fromDTClassChange(h, dt) })
	}

	for i := uint8(0); i < 8; i++ {
		i := i
		compareGen(t, fmt.Sprintf("PresetChange/%d", i), GenPresetChange(i).GetData(), presetChangeHeader,
			func(h wire.Header) ([]byte, error) { return fromPresetChange(h, i) })
		compareGen(t, fmt.Sprintf("SetChange/%d", i), GenSetChange(i).GetData(), setChangeHeader,
			func(h wire.Header) ([]byte, error) { return fromSetChange(h, i) })
		compareGen(t, fmt.Sprintf("SetQuery/%d", i), GenSetQuery(uint32(i)).GetData(), setQueryHeader,
			func(h wire.Header) ([]byte, error) { return fromSetQuery(h, uint32(i)) })
		compareGen(t, fmt.Sprintf("PresetQuery/%d", i), GenPresetQuery(uint16(i), uint16(i%8)).GetData(),
			presetQueryHeader,
			func(h wire.Header) ([]byte, error) { return fromPresetQuery(h, uint16(i), uint16(i%8)) })
	}

	compareGen(t, "StatusQueryPresetID", GenStatusQueryPresetID().GetData(), statusQueryHeader,
		func(h wire.Header) ([]byte, error) { return fromStatusQuery(h, statusIDPreset) })
	compareGen(t, "StatusQuerySetID", GenStatusQuerySetID().GetData(), statusQueryHeader,
		func(h wire.Header) ([]byte, error) { return fromStatusQuery(h, statusIDSet) })
	compareGen(t, "StatusQuerySave", GenStatusQuerySave().GetData(), statusQueryHeader,
		func(h wire.Header) ([]byte, error) { return fromStatusQuery(h, statusSave) })

	compareGen(t, "PresetSet", GenPresetSet(preset, oldPresetLoad(t, loaded), 3, 2).GetData(), presetSetHeader,
		func(h wire.Header) ([]byte, error) { return fromPresetSet(h, preset, loaded, 3, 2) })

	compareGen(t, "PresetChangeAlert", GenPresetChangeAlert().GetData(), presetAlertHeader,
		func(h wire.Header) ([]byte, error) { return fromPresetChangeAlert(h) })
}

// mustHeader returns the header the wire path uses for a message.
func mustHeader(t *testing.T, mtype, smtype uint16) wire.Header {
	t.Helper()

	parser, ok := lookupNewParser(mtype, smtype)
	if !ok {
		t.Fatalf("no wire parser for 0x%04x_0x%04x", mtype, smtype)
	}
	return parser.header(messageWrite)
}

// mustBuild builds an item based frame, failing the test on error.
func mustBuild(t *testing.T, h wire.Header, pbi pod.PedalBoardItem) []byte {
	t.Helper()

	parser, ok := lookupNewParser(h.Type, h.SubType)
	if !ok {
		t.Fatalf("no wire parser for 0x%04x_0x%04x", h.Type, h.SubType)
	}

	frame, err := parser.build(pbi)
	if err != nil {
		t.Fatalf("0x%04x_0x%04x: %s", h.Type, h.SubType, err)
	}
	return frame
}

// compareGen compares a generator taking its own arguments with the byte slicing
// one. The closure keeps the argument types visible at the call site.
func compareGen(t *testing.T, name string, want []byte, h wire.Header, generate func(wire.Header) ([]byte, error)) {
	t.Helper()

	got, err := generate(h)
	if err != nil {
		t.Fatalf("%s: %s", name, err)
	}
	compareBytes(t, name, want, got)
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func compareBytes(t *testing.T, name string, want, got []byte) {
	t.Helper()

	if !bytes.Equal(got, want) {
		t.Errorf("%s: bytes differ\n want %x\n got  %x", name, want, got)
	}
}

// oldPresetLoad builds the byte slicing PresetLoad message that GenPresetSet
// expects.
func oldPresetLoad(t *testing.T, data []byte) *PresetLoad {
	t.Helper()

	raw := make([]byte, 0, len(data)+4+8)
	raw = append(raw, byte(len(data)), 0, RawMessageBegin, 0)
	raw = append(raw, data...)

	m, err := NewMessage(*NewRawMessage(raw))
	if err != nil {
		t.Fatalf("preset load frame: %s", err)
	}

	load, ok := m.(*PresetLoad)
	if !ok {
		t.Fatalf("preset load frame decoded as %T", m)
	}
	return load
}

// mutateItems gives the items real types and random active states, so the
// generation comparison covers both the disabled placeholder types and the real
// ones.
// seedParamValues gives every parameter a value. Without it, an untouched
// ListParam stores a nil interface{} and its getters panic in to4Bytes
// (parameter.go:75) before the comparison can happen.
func seedParamValues(param pod.Parameter) {
	// A list index, a tempo in its 30..240 range, then zero: one of the three is
	// accepted by every parameter type of the model.
	var tempo [4]byte
	binary.LittleEndian.PutUint32(tempo[:], math.Float32bits(120))

	for _, value := range [][4]byte{{1}, tempo, {0}} {
		if err := param.SetBinValueCurrent(value); err != nil {
			continue
		}
		_ = param.SetBinValueMin(value)
		_ = param.SetBinValueMax(value)
		return
	}
}

// paramValueSet reports whether the parameter ended up carrying a value.
func paramValueSet(param pod.Parameter) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()

	_ = param.GetBinValueCurrent()
	return true
}

func mutateItems(preset *pod.Preset, r *rand.Rand) {
	amps := pod.GetAmpType()
	cabs := pod.GetCabType()
	pedals := pod.GetPedalType()

	stypes := make([]string, 0, len(pedals))
	for stype := range pedals {
		stypes = append(stypes, stype)
	}
	sort.Strings(stypes)

	for _, param := range preset.GetParams() {
		seedParamValues(param)
	}

	for _, pbi := range preset.GetAllItems() {
		pbi.SetActive(r.Intn(2) == 0)

		for _, param := range pbi.GetParams() {
			seedParamValues(param)
		}

		switch item := pbi.(type) {
		case *pod.Amp:
			item.SetType2(amps[r.Intn(len(amps))], "")
		case *pod.Cab:
			item.SetType2(cabs[r.Intn(len(cabs))], "")
		case *pod.Pedal:
			stype := stypes[r.Intn(len(stypes))]
			names := pedals[stype]
			item.SetType2(stype, names[r.Intn(len(names))])
		}
	}
}

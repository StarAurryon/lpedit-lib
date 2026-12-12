/*
 * Copyright (C) 2020 Nicolas SCHWARTZ
 *
 * This library is free software; you can redistribute it and/or
 * modify it under the terms of the GNU Lesser General Public
 * License as published by the Free Software Foundation; either
 * version 2 of the License, or (at your option) any later version.
 *
 * This library is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU
 * Lesser General Public License for more details.
 *
 * You should have received a copy of the GNU General Public
 * License along with this library; if not, write to the Free Software
 * Foundation, Inc., 51 Franklin St, Fifth Floor, Boston, MA 02110-1301, USA
 */

package message

// Binary to model mapping characterisation.
//
// The protocol is functional: these tests therefore do not check that the
// mapping is right, they freeze the one that exists today so that a rewrite
// (layout structures, per-message Encode/Decode) cannot move it without
// notice. They must be generated and committed BEFORE the refactor,
// otherwise they only compare the new implementation to itself.
//
// Three layers of input, all reproducible (fixed seed):
//
//   - frames drawn at random, at the nominal message size, one byte short
//     (rejection expected) and eight bytes long, plus unknown types and
//     fully random frames for the length guards;
//
//   - the same, with the identification fields (item ID, parameter ID,
//     preset ID, set ID, setup type) brought back into the range of real
//     values: without that bias, every frame falls into the "unknown ID"
//     branch and the mapping itself is never exercised;
//
//   - sequences, where a context PresetLoad (items typed with real amps,
//     cabs and pedals) comes before the frame under test. It is the only way
//     to exercise the item/parameter mapping, which assumes a loaded preset.
//
// Cases that panic today are not part of the contract: they are listed
// separately in testdata/panics.txt, without the error message, so the file
// does not break with Go runtime message changes.
//
// Regenerate with: go test ./model/pod/message -update

import (
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/StarAurryon/lpedit-lib/model/pod"
)

const (
	characterizeSeed = 20241212
	goldenPath       = "testdata/golden.txt"
	panicsPath       = "testdata/panics.txt"
)

// setupTarget says which object a SetupChange sub-type will modify: a cab
// parameter, or a preset parameter. Mirrors SetupChange.Parse.
type setupTarget struct {
	setupType uint32
	cab       int // -1 for a preset parameter
	paramID   uint32
}

var setupTargets = []setupTarget{
	{0x32, 0, pod.CabERID}, {0x33, 1, pod.CabERID},
	{0x34, 0, pod.CabMicID}, {0x35, 1, pod.CabMicID},
	{0x57, 0, pod.CabLowCutID}, {0x58, 1, pod.CabLowCutID},
	{0x59, 0, pod.CabResLevelID}, {0x5a, 1, pod.CabResLevelID},
	{0x5b, 0, pod.CabThumpID}, {0x5c, 1, pod.CabThumpID},
	{0x5d, 0, pod.CabDecayID}, {0x5e, 1, pod.CabDecayID},
	{0x36, -1, pod.PresetInput1Source}, {0x37, -1, pod.PresetInput2Source},
	{0x55, -1, pod.PresetGuitarInZ}, {0x17, -1, pod.PresetTempo},
}

// updateFlag regenerates both golden files.
var updateFlag = flag.Bool("update", false, "regenerate testdata/golden.txt and testdata/panics.txt")

func TestMain(m *testing.M) {
	// parse.go logs a lot, keep the test output clean.
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

// msgSpec is the nominal size of a message, the one that flips IsOk(). It is
// written by hand to document the protocol, and
// TestSpecTableMatchesPrototypes confronts it with message.go.
type msgSpec struct {
	name   string
	mtype  uint16
	smtype uint16
	size   int
}

var msgSpecs = []msgSpec{
	{"ActiveChange", 0x0004, 4864, 20},
	{"TypeChange", 0x0004, 0x1100, 20},
	{"PresetChange", 0x0002, 0x2700, 12},
	{"PresetChangeAlert", 0x0001, 0x2300, 8},
	{"PresetLoad", 1025, 256, presetLoadLen},
	{"PresetSet", 1026, 512, 4108},
	{"PresetQuery", 0x0002, 0, 12},
	{"ParameterChange", 0x0006, 11520, 28},
	{"ParameterChangeMin", 0x0006, 11776, 28},
	{"ParameterChangeMax", 0x0006, 12032, 28},
	{"ParameterTempoChange", 0x0004, 5120, 20},
	{"ParameterTempoChange2", 0x0004, 12544, 20},
	{"SetChange", 0x0002, 0x2C00, 12},
	{"SetLoad", 0x0006, 10496, 12},
	{"SetQuery", 0x0002, 10240, 12},
	{"SetupChange", 0x0005, 5632, 24},
	{"StatusResponse", 0x0004, 0x2200, 20},
	{"StatusQuery", 0x0002, 0x2100, 12},
}

// TestSpecTableMatchesPrototypes checks that the table above has neither hole
// nor duplicate compared to the prototypes of message.go, and that every
// declared size is indeed the accept/reject boundary of IsOk().
func TestSpecTableMatchesPrototypes(t *testing.T) {
	declared := make(map[[2]uint16]msgSpec, len(msgSpecs))
	for _, spec := range msgSpecs {
		key := [2]uint16{spec.mtype, spec.smtype}
		if _, dup := declared[key]; dup {
			t.Fatalf("msgSpecs: %s duplicates mtype=0x%x smtype=0x%x",
				spec.name, spec.mtype, spec.smtype)
		}
		declared[key] = spec
	}

	for _, m := range messages {
		key := [2]uint16{m.GetType(), m.GetSubType()}
		spec, ok := declared[key]
		if !ok {
			t.Fatalf("prototype mtype=0x%x smtype=0x%x missing from msgSpecs",
				m.GetType(), m.GetSubType())
		}

		probe := newMessage(key[0], key[1])
		probe.SetData(make([]byte, spec.size))
		if !probe.IsOk() {
			t.Errorf("%s: size %d still rejected by IsOk", spec.name, spec.size)
		}
		probe.SetData(make([]byte, spec.size-1))
		if probe.IsOk() {
			t.Errorf("%s: size %d accepted by IsOk", spec.name, spec.size-1)
		}
	}

	if len(declared) != len(messages) {
		t.Fatalf("msgSpecs declares %d messages, message.go knows %d",
			len(declared), len(messages))
	}
}

type caseFrame struct {
	payload []byte
	// non-empty label: the frame comes from another case, its hex is not
	// rewritten in the golden (the context is 8 KiB).
	label string
}

type genCase struct {
	name   string
	frames []caseFrame
	// slack is extra capacity beyond the length. The parser reads
	// data[4102:4106] on a 4104-byte frame (parseSetup): in production the
	// expression passes because the slice capacity exceeds its length, and
	// the bytes read past the frame are zeros. The "tight" cases (capacity
	// == length) document the dependency, the "slack" cases cover the full
	// layout as it runs for real.
	slack int
}

func generateCases() []genCase {
	r := rand.New(rand.NewSource(characterizeSeed))

	// typed preset: used both to build the context frame and to know which
	// item and parameter IDs are really present afterwards.
	preset := typedPreset(r)
	// probe is used for the types targeted by TypeChange: assignRealType
	// mutates it, and the reference state of the context must not move.
	probe := typedPreset(r)
	context := contextPayload(preset, r)

	// payload draws a random body then rewrites the message header. A short
	// frame does not always have room for a full header, which is exactly
	// what we test: writes are bounded.
	payload := func(mtype, smtype uint16, size int) []byte {
		if size < 0 {
			size = 0
		}
		data := make([]byte, size)
		r.Read(data)
		if len(data) >= 2 {
			binary.LittleEndian.PutUint16(data[0:2], mtype)
		}
		if len(data) >= 6 {
			// The device emits the read header; parse.go does not verify it
			// yet, hence messageRead rather than messageWrite.
			binary.LittleEndian.PutUint32(data[2:6], messageRead)
		}
		if len(data) >= 8 {
			binary.LittleEndian.PutUint16(data[6:8], smtype)
		}
		return data
	}

	known := make(map[[2]uint16]bool, len(msgSpecs))
	for _, spec := range msgSpecs {
		known[[2]uint16{spec.mtype, spec.smtype}] = true
	}

	var cases []genCase
	for _, spec := range msgSpecs {
		exact := payload(spec.mtype, spec.smtype, spec.size)
		bias(spec, exact, preset, probe, r)

		short := payload(spec.mtype, spec.smtype, spec.size-1)

		long := payload(spec.mtype, spec.smtype, spec.size+8)
		bias(spec, long, preset, probe, r)

		cases = append(cases,
			genCase{name: spec.name + "/exact", frames: []caseFrame{{payload: exact}}},
			genCase{name: spec.name + "/exact-slack", frames: []caseFrame{{payload: exact}}, slack: 8},
			genCase{name: spec.name + "/short", frames: []caseFrame{{payload: short}}},
			genCase{name: spec.name + "/long", frames: []caseFrame{{payload: long}}},
		)
	}

	for i := 0; i < 6; i++ {
		var mtype, smtype uint16
		for {
			mtype = uint16(r.Intn(0x10000))
			smtype = uint16(r.Intn(0x10000))
			if !known[[2]uint16{mtype, smtype}] {
				break
			}
		}
		size := 8 + r.Intn(56)
		cases = append(cases, genCase{
			name:   fmt.Sprintf("Unknown/rand-%02d", i),
			frames: []caseFrame{{payload: payload(mtype, smtype, size)}},
		})
	}

	for i := 0; i < 6; i++ {
		data := make([]byte, r.Intn(40))
		r.Read(data)
		cases = append(cases, genCase{
			name:   fmt.Sprintf("Garbage/rand-%02d", i),
			frames: []caseFrame{{payload: data}},
		})
	}

	// Sequences: the context frame is a typed PresetLoad, the frame under
	// test applies to the state it just loaded.
	linked := []string{
		"ActiveChange", "ParameterChange", "ParameterChangeMin",
		"ParameterChangeMax", "TypeChange", "SetupChange",
	}
	for _, name := range linked {
		for _, spec := range msgSpecs {
			if spec.name != name {
				continue
			}
			data := payload(spec.mtype, spec.smtype, spec.size)
			bias(spec, data, preset, probe, r)
			cases = append(cases, genCase{
				name: name + "/after-load",
				frames: []caseFrame{
					{payload: context, label: "PresetLoad/typed"},
					{payload: data},
				},
				slack: 8,
			})
			break
		}
	}

	// The context itself, dumped in clear only once: this is the reference
	// that the "after-load" cases cite.
	cases = append(cases, genCase{
		name:   "PresetLoad/typed",
		frames: []caseFrame{{payload: context}},
		slack:  8,
	})

	return cases
}

// bias brings the identification fields back into the range of real values.
// Without it, random bytes designate items, parameters and setup sub-types
// that do not exist, and the parser only answers "unknown ID": the mapping
// itself would not be covered.
func bias(spec msgSpec, data []byte, preset, probe *pod.Preset, r *rand.Rand) {
	if len(data) < spec.size {
		return
	}

	itemID := func() uint32 { return itemBlockOrder[r.Intn(len(itemBlockOrder))] }

	switch spec.name {
	case "ActiveChange":
		binary.LittleEndian.PutUint32(data[12:16], itemID())

	case "TypeChange":
		id := itemID()
		binary.LittleEndian.PutUint32(data[12:16], id)
		// probe is mutated by assignRealType, not the context preset.
		binary.LittleEndian.PutUint32(data[16:20], assignRealType(probe.GetItem(id), r))

	case "ParameterChange", "ParameterChangeMin", "ParameterChangeMax",
		"ParameterTempoChange", "ParameterTempoChange2":
		id, paramID := pickItemParam(preset, r, spec.name)
		binary.LittleEndian.PutUint32(data[12:16], id)
		if spec.size >= 28 {
			binary.LittleEndian.PutUint32(data[20:24], paramID)
		}

	case "PresetChange", "SetChange", "SetLoad", "PresetQuery":
		data[8] = byte(r.Intn(64))

	case "StatusResponse":
		if r.Intn(2) == 0 {
			binary.LittleEndian.PutUint32(data[12:16], 0x08) // statusIDPreset
			binary.LittleEndian.PutUint32(data[16:20], uint32(r.Intn(64)))
		} else {
			binary.LittleEndian.PutUint32(data[12:16], 0x09) // statusIDSet
			binary.LittleEndian.PutUint32(data[16:20], uint32(r.Intn(8)))
		}

	case "SetupChange":
		targets := availableSetupTargets(preset)
		if len(targets) == 0 {
			return
		}
		target := targets[r.Intn(len(targets))]
		binary.LittleEndian.PutUint32(data[16:20], target.setupType)
		// A value the target accepts: list parameters refuse an out-of-range
		// index, and that rejection is what we do not want to freeze.
		binary.LittleEndian.PutUint32(data[20:24], uint32(r.Intn(4)))

	case "PresetLoad":
		forceTypedPreset(data, preset)
	}
}

// pickItemParam picks an item carrying parameters and one of them. Cabs are
// excluded: their block only carries four parameters with a fixed protocol ID,
// not one ID per slot.
func pickItemParam(preset *pod.Preset, r *rand.Rand, msgName string) (uint32, uint32) {
	var candidates []uint32
	for _, id := range itemBlockOrder {
		pbi := preset.GetItem(id)
		if _, isCab := pbi.(*pod.Cab); isCab {
			continue
		}
		if len(pbi.GetParams()) == 0 {
			continue
		}
		candidates = append(candidates, id)
	}

	if len(candidates) == 0 {
		return 0, 0
	}

	// Tempo messages target conventional IDs (0 and 2) that
	// ParameterTempoChange reads hard-coded.
	id := candidates[r.Intn(len(candidates))]
	params := preset.GetItem(id).GetParams()
	return id, params[r.Intn(len(params))].GetID()
}

// availableSetupTargets keeps only the setup sub-types whose target really
// exists in the preset: a missing target would answer "parameter not found"
// and the mapping would not be exercised.
func availableSetupTargets(preset *pod.Preset) []setupTarget {
	var out []setupTarget
	for _, target := range setupTargets {
		var param pod.Parameter
		if target.cab >= 0 {
			if cab := preset.GetCab(target.cab); cab != nil {
				param = cab.GetParam(target.paramID)
			}
		} else {
			param = preset.GetParam(target.paramID)
		}
		if param != nil {
			out = append(out, target)
		}
	}
	return out
}

// forceTypedPreset rewrites the type of every item block with the typed
// preset one, so SetType succeeds instead of failing on a random code.
func forceTypedPreset(data []byte, preset *pod.Preset) {
	for i, id := range itemBlockOrder {
		block := pbiOffset + i*pbiSize
		if block+pbiSize > len(data) {
			return
		}
		binary.LittleEndian.PutUint32(data[block:block+4], preset.GetItem(id).GetType())
	}
}

// outcome is what the harness keeps from a case. No free text: neither error
// messages nor formatted model values may enter the golden, only stable
// derived values.
type outcome struct {
	status   string
	obj      string
	err      bool
	panicked bool
	panicMsg string
	dump     []string
}

func runCase(c genCase) (o outcome) {
	defer func() {
		if r := recover(); r != nil {
			o.panicked = true
			o.panicMsg = fmt.Sprint(r)
		}
	}()

	p := pod.NewPod()

	for _, frame := range c.frames {
		raw := make([]byte, 0, len(frame.payload)+4+c.slack)
		raw = append(raw, byte(len(frame.payload)), 0, RawMessageBegin, 0)
		raw = append(raw, frame.payload...)

		m, err := NewMessage(*NewRawMessage(raw))
		if err != nil {
			o.err = true
			o.dump = []string{"<decode: frame rejected>"}
			return o
		}

		ct, obj, perr := m.Parse(p)
		o.status = string(ct)
		o.obj = fmt.Sprintf("%T", obj)
		o.err = perr != nil
	}

	if o.status == "" {
		o.status = "-"
	}
	o.dump = dumpPod(p)
	return o
}

func (o outcome) render(c genCase) string {
	var b strings.Builder
	fmt.Fprintf(&b, "case %s\n", c.name)
	for i, frame := range c.frames {
		if frame.label != "" {
			fmt.Fprintf(&b, "input[%d] = case %s\n", i, frame.label)
			continue
		}
		fmt.Fprintf(&b, "input[%d] %s\n", i, hex.EncodeToString(frame.payload))
	}
	fmt.Fprintf(&b, "status %s\n", o.status)
	fmt.Fprintf(&b, "obj %s\n", o.obj)
	fmt.Fprintf(&b, "err %t\n", o.err)
	for _, line := range o.dump {
		fmt.Fprintf(&b, "  %s\n", line)
	}
	b.WriteString("end\n")
	return b.String()
}

func TestCharacterizeParse(t *testing.T) {
	var golden strings.Builder
	var panics []string

	for _, c := range generateCases() {
		o := runCase(c)
		if o.panicked {
			panics = append(panics, c.name)
			t.Logf("%s panics today: %s", c.name, o.panicMsg)
			continue
		}
		golden.WriteString(o.render(c))
	}

	// Deliberately short header: the file is a contract, panicking cases are
	// not part of it.
	panicsFile := "# cases that panic today, not part of the contract\n"
	for _, name := range panics {
		panicsFile += name + "\n"
	}

	compareOrUpdate(t, goldenPath, golden.String())
	compareOrUpdate(t, panicsPath, panicsFile)
}

func compareOrUpdate(t *testing.T, path, got string) {
	t.Helper()

	if *updateFlag {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("%s: %s", path, err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("%s: %s", path, err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %s (run `go test ./... -update` to generate it)", path, err)
	}
	if string(want) == got {
		return
	}
	t.Errorf("%s no longer matches the observed behaviour.\n%s", path, firstDiff(string(want), got))
}

// firstDiff renders the few lines around the first divergence, so the test
// says which field moved without dumping the whole golden.
func firstDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")

	for i := 0; i < len(w) || i < len(g); i++ {
		var a, b string
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			b = g[i]
		}
		if a == b {
			continue
		}

		from := i - 4
		if from < 0 {
			from = 0
		}

		var out strings.Builder
		fmt.Fprintf(&out, "first divergence at line %d:\n", i+1)
		for j := from; j < i; j++ {
			fmt.Fprintf(&out, "   %s\n", w[j])
		}
		fmt.Fprintf(&out, " - %s\n", a)
		fmt.Fprintf(&out, " + %s\n", b)
		return out.String()
	}

	return "the two contents differ beyond the visible lines"
}

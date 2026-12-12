package message

// Golden characterisation of Parse.
//
// The corpus is reproducible (fixed seed) and mixed on purpose: frames drawn at
// random at the nominal size, one byte short and eight bytes long; the same with
// the identification fields biased into the range of real items, parameters,
// presets and setup targets, so the mapping is exercised instead of the "not
// found" branches only; unknown types and fully random frames for the length
// guards; and sequences where a typed PresetLoad precedes the frame under test,
// the only way to reach the item and parameter mapping.
//
// The comparison is against a file: any change in what a frame does to the model
// shows up as a diff. Regenerate deliberately with:
//
//	go test ./model/pod/message -update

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
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
)

const (
	characterizeSeed = 20241212
	goldenPath       = "testdata/golden.txt"
	panicsPath       = "testdata/panics.txt"
)

var updateFlag = flag.Bool("update", false, "regenerate testdata/golden.txt and testdata/panics.txt")

func TestMain(m *testing.M) {
	// The parser logs a lot, keep the test output clean.
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

// messageNames gives the corpus readable case labels.
var messageNames = map[[2]uint16]string{
	{0x0004, 4864}:   "ActiveChange",
	{0x0004, 0x1100}: "TypeChange",
	{0x0002, 0x2700}: "PresetChange",
	{0x0001, 0x2300}: "PresetChangeAlert",
	{1025, 256}:      "PresetLoad",
	{1026, 512}:      "PresetSet",
	{0x0002, 0}:      "PresetQuery",
	{0x0006, 11520}:  "ParameterChange",
	{0x0006, 11776}:  "ParameterChangeMin",
	{0x0006, 12032}:  "ParameterChangeMax",
	{0x0004, 5120}:   "ParameterTempoChange",
	{0x0004, 12544}:  "ParameterTempoChange2",
	{0x0002, 0x2C00}: "SetChange",
	{0x0006, 10496}:  "SetLoad",
	{0x0002, 10240}:  "SetQuery",
	{0x0005, 5632}:   "SetupChange",
	{0x0004, 0x2200}: "StatusResponse",
	{0x0002, 0x2100}: "StatusQuery",
}

func messageName(mtype, smtype uint16) string {
	if name, ok := messageNames[[2]uint16{mtype, smtype}]; ok {
		return name
	}
	return fmt.Sprintf("0x%04x_0x%04x", mtype, smtype)
}

// TestLayoutsMatchRegistry checks that the size each message is dispatched with
// is the in-memory size of its layout. The layout itself is asserted against the
// protocol size at compile time in the wire package, so this closes the chain.
func TestLayoutsMatchRegistry(t *testing.T) {
	layouts := map[[2]uint16]any{
		{0x0004, 4864}:   wire.ActiveChange{},
		{0x0004, 0x1100}: wire.TypeChange{},
		{0x0002, 0x2700}: wire.PresetChange{},
		{0x0001, 0x2300}: wire.PresetChangeAlert{},
		{1025, 256}:      wire.PresetLoad{},
		{1026, 512}:      wire.PresetSet{},
		{0x0002, 0}:      wire.PresetQuery{},
		{0x0006, 11520}:  wire.ParameterChange{},
		{0x0006, 11776}:  wire.ParameterChangeMin{},
		{0x0006, 12032}:  wire.ParameterChangeMax{},
		{0x0004, 5120}:   wire.ParameterTempoChange{},
		{0x0004, 12544}:  wire.ParameterTempoChange2{},
		{0x0002, 0x2C00}: wire.SetChange{},
		{0x0006, 10496}:  wire.SetLoad{},
		{0x0002, 10240}:  wire.SetQuery{},
		{0x0005, 5632}:   wire.SetupChange{},
		{0x0004, 0x2200}: wire.StatusResponse{},
		{0x0002, 0x2100}: wire.StatusQuery{},
	}

	for _, parser := range parserList {
		name := messageName(parser.mtype, parser.smtype)

		layout, ok := layouts[[2]uint16{parser.mtype, parser.smtype}]
		if !ok {
			t.Fatalf("%s: registered without a layout", name)
		}
		if got := int(reflect.TypeOf(layout).Size()); got != parser.size {
			t.Errorf("%s: dispatched with %d bytes, layout is %d", name, parser.size, got)
		}
	}

	if len(layouts) != len(parserList) {
		t.Fatalf("%d layouts for %d registered messages", len(layouts), len(parserList))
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
}

func generateCases() []genCase {
	r := rand.New(rand.NewSource(characterizeSeed))

	// typed preset: used both to build the context frame and to know which item
	// and parameter IDs are really present afterwards.
	preset := typedPreset(r)
	// probe is used for the types targeted by TypeChange: assignRealType mutates
	// it, and the reference state of the context must not move.
	probe := typedPreset(r)
	context := contextPayload(preset, r)

	// payload draws a random body then rewrites the message header. A short frame
	// does not always have room for a full header, which is exactly what we test:
	// writes are bounded.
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
			binary.LittleEndian.PutUint32(data[2:6], messageRead)
		}
		if len(data) >= 8 {
			binary.LittleEndian.PutUint16(data[6:8], smtype)
		}
		return data
	}

	var cases []genCase
	for _, parser := range parserList {
		name := messageName(parser.mtype, parser.smtype)

		exact := payload(parser.mtype, parser.smtype, parser.size)
		bias(name, exact, preset, probe, r)

		long := payload(parser.mtype, parser.smtype, parser.size+8)
		bias(name, long, preset, probe, r)

		cases = append(cases,
			genCase{name: name + "/exact", frames: []caseFrame{{payload: exact}}},
			genCase{name: name + "/short", frames: []caseFrame{{payload: payload(parser.mtype, parser.smtype, parser.size-1)}}},
			genCase{name: name + "/long", frames: []caseFrame{{payload: long}}},
		)
	}

	known := make(map[[2]uint16]bool, len(parserList))
	for _, parser := range parserList {
		known[[2]uint16{parser.mtype, parser.smtype}] = true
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
		cases = append(cases, genCase{
			name:   fmt.Sprintf("Unknown/rand-%02d", i),
			frames: []caseFrame{{payload: payload(mtype, smtype, 8+r.Intn(56))}},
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

	// Sequences: the context frame is a typed PresetLoad, the frame under test
	// applies to the state it just loaded.
	for _, name := range []string{
		"ActiveChange", "ParameterChange", "ParameterChangeMin",
		"ParameterChangeMax", "TypeChange", "SetupChange",
	} {
		for _, parser := range parserList {
			if messageName(parser.mtype, parser.smtype) != name {
				continue
			}

			data := payload(parser.mtype, parser.smtype, parser.size)
			bias(name, data, preset, probe, r)

			cases = append(cases, genCase{
				name: name + "/after-load",
				frames: []caseFrame{
					{payload: context, label: "PresetLoad/typed"},
					{payload: data},
				},
			})
		}
	}

	// The context itself, dumped in clear only once: this is the reference that
	// the "after-load" cases cite.
	cases = append(cases, genCase{name: "PresetLoad/typed", frames: []caseFrame{{payload: context}}})

	return cases
}

// bias brings the identification fields back into the range of real values.
// Without it, random bytes designate items, parameters and setup sub-types that
// do not exist, and the parser only answers "unknown ID": the mapping itself
// would not be covered.
func bias(name string, data []byte, preset, probe *pod.Preset, r *rand.Rand) {
	itemID := func() uint32 { return itemBlockOrder[r.Intn(len(itemBlockOrder))] }

	switch name {
	case "ActiveChange":
		binary.LittleEndian.PutUint32(data[12:16], itemID())

	case "TypeChange":
		id := itemID()
		binary.LittleEndian.PutUint32(data[12:16], id)
		// A real type: a random one is rejected and never reaches the mapping.
		binary.LittleEndian.PutUint32(data[16:20], assignRealType(probe.GetItem(id), r))

	case "ParameterChange", "ParameterChangeMin", "ParameterChangeMax",
		"ParameterTempoChange", "ParameterTempoChange2":
		id, paramID := pickItemParam(preset, r)
		binary.LittleEndian.PutUint32(data[12:16], id)
		if len(data) >= 24 {
			binary.LittleEndian.PutUint32(data[20:24], paramID)
		}

	case "PresetChange", "SetChange", "SetLoad", "PresetQuery":
		if len(data) >= 12 {
			data[8] = byte(r.Intn(8))
		}

	case "StatusResponse":
		if r.Intn(2) == 0 {
			binary.LittleEndian.PutUint32(data[12:16], statusIDPreset)
			binary.LittleEndian.PutUint32(data[16:20], uint32(r.Intn(8)))
		} else {
			binary.LittleEndian.PutUint32(data[12:16], statusIDSet)
			binary.LittleEndian.PutUint32(data[16:20], uint32(r.Intn(8)))
		}

	case "SetupChange":
		targets := availableSetupTargets(preset)
		if len(targets) == 0 {
			return
		}
		binary.LittleEndian.PutUint32(data[16:20], targets[r.Intn(len(targets))])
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
func pickItemParam(preset *pod.Preset, r *rand.Rand) (uint32, uint32) {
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

	id := candidates[r.Intn(len(candidates))]
	params := preset.GetItem(id).GetParams()
	return id, params[r.Intn(len(params))].GetID()
}

// availableSetupTargets keeps only the setup sub-types whose target really exists
// in the preset: a missing target would answer "parameter not found" and the
// mapping would not be exercised. Sorted, because setupChangeTargets is a map.
func availableSetupTargets(preset *pod.Preset) []uint32 {
	var out []uint32
	for setupType, target := range setupChangeTargets {
		var param pod.Parameter
		if target.cab >= 0 {
			if cab := preset.GetCab(target.cab); cab != nil {
				param = cab.GetParam(target.paramID)
			}
		} else {
			param = preset.GetParam(target.paramID)
		}
		if param != nil {
			out = append(out, setupType)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// forceTypedPreset rewrites the type of every item block with the typed preset
// one, so SetType succeeds instead of failing on a random code.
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
// messages nor formatted model values may enter the golden, only stable derived
// values.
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
		ct, obj, err := Parse(p, frame.payload)

		o.status = ct.String()
		o.obj = fmt.Sprintf("%T", obj)
		o.err = err != nil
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

// firstDiff renders the few lines around the first divergence, so the test says
// which field moved without dumping the whole golden.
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

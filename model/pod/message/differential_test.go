package message

// Differential tests for the migration: the byte slicing implementation
// (parse.go, gen.go) and the wire based one (newparse.go, per-message apply/from)
// run side by side on the same random input and must produce the same result.
//
// Unlike the characterisation corpus, nothing is frozen in a file: both
// implementations are alive in the same process, so the comparison keeps working
// while messages are migrated one by one, and it disappears with the old path
// once the last message is moved.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand"
	"sort"
	"testing"

	"github.com/StarAurryon/lpedit-lib/model/pod"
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

	raw := make([]byte, 0, len(data)+4)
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

	for _, parser := range newParserList {
		parser := parser
		t.Run(fmt.Sprintf("0x%04x_0x%04x", parser.mtype, parser.smtype), func(t *testing.T) {
			for i := 0; i < 24; i++ {
				data := make([]byte, parser.size)
				r.Read(data)
				binary.LittleEndian.PutUint16(data[0:2], parser.mtype)
				binary.LittleEndian.PutUint16(data[6:8], parser.smtype)

				// Half the rounds target an item that really exists, the other
				// half keeps a random ID: both implementations must also agree
				// on the "item not found" path.
				if i%2 == 0 {
					binary.LittleEndian.PutUint32(data[12:16], uint32(r.Intn(12)))
				}

				compareParse(t, i, runOldParse(data), runNewParse(data))
			}
		})
	}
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
			binary.LittleEndian.PutUint16(data[0:2], parser.mtype)
			binary.LittleEndian.PutUint16(data[6:8], parser.smtype)

			old := runOldParse(data)
			if !old.err || old.panic != "" {
				t.Errorf("0x%04x: old path on a short frame: err=%t panic=%q", parser.smtype, old.err, old.panic)
			}

			now := runNewParse(data)
			if !now.err || now.panic != "" {
				t.Errorf("0x%04x: new path on a short frame: err=%t panic=%q", parser.smtype, now.err, now.panic)
			}
		}
	}
}

// TestDifferentialGen checks that both implementations produce the same bytes
// for the same model, item by item.
func TestDifferentialGen(t *testing.T) {
	r := rand.New(rand.NewSource(differentialSeed + 2))

	preset := pod.NewPod().GetCurrentPreset()
	mutateItems(preset, r)

	cases := []struct {
		name   string
		parser newParser
		old    func(pod.PedalBoardItem) []byte
	}{
		{"ActiveChange", newParserList[0], func(pbi pod.PedalBoardItem) []byte {
			return GenActiveChange(pbi).GetData()
		}},
		{"TypeChange", newParserList[1], func(pbi pod.PedalBoardItem) []byte {
			return GenTypeChange(pbi).GetData()
		}},
	}

	for _, c := range cases {
		for _, pbi := range preset.GetAllItems() {
			want := c.old(pbi)
			got, err := c.parser.build(pbi)
			if err != nil {
				t.Fatalf("%s item %d: %s", c.name, pbi.GetID(), err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s item %d: bytes differ\n want %x\n got  %x", c.name, pbi.GetID(), want, got)
			}
		}
	}
}

// mutateItems gives the items real types and random active states, so the
// generation comparison covers both the disabled placeholder types and the real
// ones.
func mutateItems(preset *pod.Preset, r *rand.Rand) {
	amps := pod.GetAmpType()
	cabs := pod.GetCabType()
	pedals := pod.GetPedalType()

	stypes := make([]string, 0, len(pedals))
	for stype := range pedals {
		stypes = append(stypes, stype)
	}
	sort.Strings(stypes)

	for _, pbi := range preset.GetAllItems() {
		pbi.SetActive(r.Intn(2) == 0)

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

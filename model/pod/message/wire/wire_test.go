package wire

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

// codecs lists the eighteen protocol messages. Any addition to the package
// must go through it, otherwise the message is not covered by the tests.
var codecs = []struct {
	name string
	size int
	new  func() Codec
}{
	{"ActiveChange", ActiveChangeSize, func() Codec { return new(ActiveChange) }},
	{"TypeChange", TypeChangeSize, func() Codec { return new(TypeChange) }},
	{"PresetChange", PresetChangeSize, func() Codec { return new(PresetChange) }},
	{"PresetChangeAlert", PresetChangeAlertSize, func() Codec { return new(PresetChangeAlert) }},
	{"PresetLoad", PresetLoadSize, func() Codec { return new(PresetLoad) }},
	{"PresetSet", PresetSetSize, func() Codec { return new(PresetSet) }},
	{"PresetQuery", PresetQuerySize, func() Codec { return new(PresetQuery) }},
	{"ParameterChange", ParameterChangeSize, func() Codec { return new(ParameterChange) }},
	{"ParameterChangeMin", ParameterChangeMinSize, func() Codec { return new(ParameterChangeMin) }},
	{"ParameterChangeMax", ParameterChangeMaxSize, func() Codec { return new(ParameterChangeMax) }},
	{"ParameterTempoChange", ParameterTempoChangeSize, func() Codec { return new(ParameterTempoChange) }},
	{"ParameterTempoChange2", ParameterTempoChange2Size, func() Codec { return new(ParameterTempoChange2) }},
	{"SetChange", SetChangeSize, func() Codec { return new(SetChange) }},
	{"SetLoad", SetLoadSize, func() Codec { return new(SetLoad) }},
	{"SetQuery", SetQuerySize, func() Codec { return new(SetQuery) }},
	{"SetupChange", SetupChangeSize, func() Codec { return new(SetupChange) }},
	{"StatusResponse", StatusResponseSize, func() Codec { return new(StatusResponse) }},
	{"StatusQuery", StatusQuerySize, func() Codec { return new(StatusQuery) }},
}

// TestSizes checks that the in-memory size of every layout is the protocol
// one. sizes.go already guarantees it at compile time; this test restates it
// at the table level, and breaks if an entry is missing there.
func TestSizes(t *testing.T) {
	for _, c := range codecs {
		got := int(reflect.TypeOf(c.new()).Elem().Size())
		if got != c.size {
			t.Errorf("%s: %d bytes in memory, %d wanted", c.name, got, c.size)
		}
	}
}

// TestRandomRoundTrip throws random bytes at every layout and checks that the
// Decode then Encode path gives them back unchanged. This is the mapping
// test: a missing field, a shifted offset or a lost reserved area breaks the
// byte-for-byte equality.
func TestRandomRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))

	for _, c := range codecs {
		t.Run(c.name, func(t *testing.T) {
			for i := 0; i < 32; i++ {
				data := make([]byte, c.size)
				r.Read(data)

				m := c.new()
				if err := m.Decode(data); err != nil {
					t.Fatalf("round %d: %s", i, err)
				}

				got := m.Encode()
				if !bytes.Equal(got, data) {
					j := firstDiff(got, data)
					t.Fatalf("round %d: round trip not exact, byte %d: %#x returned, %#x wanted",
						i, j, got[j], data[j])
				}

				// Short frame: an error, not a panic.
				if err := c.new().Decode(data[:c.size-1]); err == nil {
					t.Fatalf("round %d: %d-byte frame accepted", i, c.size-1)
				}

				// Longer frame: the surplus is ignored.
				long := append(append([]byte{}, data...), 0xde, 0xad)
				if err := c.new().Decode(long); err != nil {
					t.Fatalf("round %d: long frame rejected: %s", i, err)
				}
			}
		})
	}
}

// TestActiveChangeFields checks, offset by offset, where the fields land.
func TestActiveChangeFields(t *testing.T) {
	data := frame(ActiveChangeSize, 0x0004, 0x0801400A, 4864)
	put32(data, 12, 7)
	put32(data, 16, 1)

	m := new(ActiveChange)
	if err := m.Decode(data); err != nil {
		t.Fatal(err)
	}

	if m.Header.Type != 0x0004 || m.Header.MagicValue() != 0x0801400A || m.Header.SubType != 4864 {
		t.Errorf("header: %+v", m.Header)
	}
	if m.ItemID != 7 {
		t.Errorf("item: %d, want 7", m.ItemID)
	}
	if m.Active != 1 {
		t.Errorf("active: %d, want 1", m.Active)
	}
}

// TestParameterChangeFields covers the three variants and checks they really
// share the same layout.
func TestParameterChangeFields(t *testing.T) {
	build := func(size int, mtype, smtype uint16) []byte {
		data := frame(size, mtype, 0x0801400A, smtype)
		put32(data, 12, 3)          // item
		put32(data, 16, 1)          // value type
		put32(data, 20, 0x3F100001) // parameter
		copy(data[24:28], []byte{1, 2, 3, 4})
		return data
	}

	checks := []struct {
		name string
		msg  Codec
		data []byte
	}{
		{"ParameterChange", new(ParameterChange), build(ParameterChangeSize, 0x0006, 11520)},
		{"ParameterChangeMin", new(ParameterChangeMin), build(ParameterChangeMinSize, 0x0006, 11776)},
		{"ParameterChangeMax", new(ParameterChangeMax), build(ParameterChangeMaxSize, 0x0006, 12032)},
	}

	for _, c := range checks {
		if err := c.msg.Decode(c.data); err != nil {
			t.Fatalf("%s: %s", c.name, err)
		}
		if got := c.msg.Encode(); !bytes.Equal(got, c.data) {
			t.Errorf("%s: round trip not exact", c.name)
		}
	}

	m := new(ParameterChange)
	if err := m.Decode(build(ParameterChangeSize, 0x0006, 11520)); err != nil {
		t.Fatal(err)
	}
	if m.ItemID != 3 || m.ValueType != 1 || m.ParamID != 0x3F100001 {
		t.Errorf("fields: item=%d type=%d parameter=%#x", m.ItemID, m.ValueType, m.ParamID)
	}
	if m.Value != [4]byte{1, 2, 3, 4} {
		t.Errorf("value: %x", m.Value)
	}
}

func TestSetupChangeFields(t *testing.T) {
	data := frame(SetupChangeSize, 0x0005, 0x0801400A, 5632)
	put32(data, 16, 0x5b)
	copy(data[20:24], []byte{7, 0, 0, 0})

	m := new(SetupChange)
	if err := m.Decode(data); err != nil {
		t.Fatal(err)
	}
	if m.SetupType != 0x5b {
		t.Errorf("setup type: %#x, want 0x5b", m.SetupType)
	}
	if m.Value != [4]byte{7, 0, 0, 0} {
		t.Errorf("value: %x", m.Value)
	}
}

func TestStatusResponseFields(t *testing.T) {
	data := frame(StatusResponseSize, 0x0004, 0x0801400A, 0x2200)
	put32(data, 12, 0x08)
	put32(data, 16, 42)

	m := new(StatusResponse)
	if err := m.Decode(data); err != nil {
		t.Fatal(err)
	}
	if m.Status != 0x08 || m.Value != 42 {
		t.Errorf("status: %#x value: %d", m.Status, m.Value)
	}
}

func TestPresetQueryAndSetFields(t *testing.T) {
	query := frame(PresetQuerySize, 0x0002, 0x0801400A, 0)
	binary.LittleEndian.PutUint16(query[8:10], 12)
	binary.LittleEndian.PutUint16(query[10:12], 3)

	q := new(PresetQuery)
	if err := q.Decode(query); err != nil {
		t.Fatal(err)
	}
	if q.PresetID != 12 || q.SetID != 3 {
		t.Errorf("preset=%d set=%d", q.PresetID, q.SetID)
	}

	set := frame(PresetSetSize, 1026, 0x0801400A, 512)
	binary.LittleEndian.PutUint16(set[8:10], 12)
	binary.LittleEndian.PutUint16(set[10:12], 3)
	copy(set[12:28], "My Preset       ")
	put32(set, 28, 0xcafebabe)

	s := new(PresetSet)
	if err := s.Decode(set); err != nil {
		t.Fatal(err)
	}
	if s.PresetID != 12 || s.SetID != 3 {
		t.Errorf("preset=%d set=%d", s.PresetID, s.SetID)
	}
	if got := string(s.Name[:]); got != "My Preset       " {
		t.Errorf("name: %q", got)
	}
	if binary.LittleEndian.Uint32(s.Payload[0:4]) != 0xcafebabe {
		t.Errorf("payload: %x", s.Payload[0:4])
	}
}

// TestPresetLoadFields covers the big message: header, name, first item
// block and the isolated settings of the tail.
func TestPresetLoadFields(t *testing.T) {
	data := frame(PresetLoadSize, 1025, 0x0801400A, 256)
	copy(data[8:24], "My Preset       ")

	const block = 48
	put32(data, block, 0x0003001F)
	binary.LittleEndian.PutUint16(data[block+4:block+6], 5)
	data[block+6] = 2
	data[block+8] = 1
	data[block+9], data[block+10] = 7, 9

	const slot = block + 16 + 2*ParamSlotSize
	put32(data, slot, 0x3F100001)
	copy(data[slot+4:slot+8], []byte{0x11, 0x22, 0x33, 0x44})
	copy(data[slot+8:slot+12], []byte{1, 0, 0, 0})
	copy(data[slot+12:slot+16], []byte{2, 0, 0, 0})

	data[3124], data[3125], data[3126] = 1, 0x7f, 0x7f
	data[3132], data[3133], data[3134] = 3, 0, 0
	put32(data, 3412, 5)
	put32(data, 3420, 6)
	put32(data, 3424, math.Float32bits(97))
	put32(data, 3546, 2)
	data[4096], data[4097] = 1, 4
	data[4102], data[4103] = 2, 0

	m := new(PresetLoad)
	if err := m.Decode(data); err != nil {
		t.Fatal(err)
	}

	if m.Header.MagicValue() != 0x0801400A || m.Header.SubType != 256 {
		t.Errorf("header: %+v", m.Header)
	}
	if got := string(m.Name[:]); got != "My Preset       " {
		t.Errorf("name: %q", got)
	}

	item := m.Items[0]
	if item.Type != 0x0003001F || item.Pos != 5 || item.PosType != 2 || item.Active != 1 {
		t.Errorf("item 0: type=%#x pos=%d postype=%d active=%d",
			item.Type, item.Pos, item.PosType, item.Active)
	}
	if item.Tempos != [2]byte{7, 9} {
		t.Errorf("tempos: %x", item.Tempos)
	}
	if item.Slots[2].ID != 0x3F100001 || item.Slots[2].Current != [4]byte{0x11, 0x22, 0x33, 0x44} {
		t.Errorf("slot 2: id=%#x current=%x", item.Slots[2].ID, item.Slots[2].Current)
	}

	tail := m.Tail
	if tail.DT0 != [3]byte{1, 0x7f, 0x7f} || tail.DT1 != [3]byte{3, 0, 0} {
		t.Errorf("dt: %x %x", tail.DT0, tail.DT1)
	}
	if binary.LittleEndian.Uint32(tail.Cab0ER[:]) != 5 || binary.LittleEndian.Uint32(tail.Cab1ER[:]) != 6 {
		t.Errorf("cab er: %x %x", tail.Cab0ER, tail.Cab1ER)
	}
	if got := math.Float32frombits(binary.LittleEndian.Uint32(tail.Tempo[:])); got != 97 {
		t.Errorf("tempo: %v", got)
	}
	if tail.GuitarZ != [4]byte{2, 0, 0, 0} {
		t.Errorf("guitar in-z: %x", tail.GuitarZ)
	}
	if tail.Cab0Mic != 1 || tail.Cab1Mic != 4 || tail.Input1 != 2 || tail.Input2 != 0 {
		t.Errorf("mic: %d %d, inputs: %d %d", tail.Cab0Mic, tail.Cab1Mic, tail.Input1, tail.Input2)
	}

	if !bytes.Equal(m.Encode(), data) {
		t.Error("round trip not exact on the whole preset")
	}
}

// frame returns a zeroed frame of the right size, with its header.
func frame(size int, mtype uint16, magic uint32, smtype uint16) []byte {
	data := make([]byte, size)
	binary.LittleEndian.PutUint16(data[0:2], mtype)
	binary.LittleEndian.PutUint32(data[2:6], magic)
	binary.LittleEndian.PutUint16(data[6:8], smtype)
	return data
}

func put32(data []byte, offset int, value uint32) {
	binary.LittleEndian.PutUint32(data[offset:offset+4], value)
}

func firstDiff(a, b []byte) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return i
		}
	}
	if len(a) < len(b) {
		return len(a)
	}
	return len(b)
}

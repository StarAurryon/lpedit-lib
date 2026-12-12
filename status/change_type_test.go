package status

import (
	"encoding/json"
	"testing"
)

// TestNamesAreUnique guards against a copy and paste that would give two statuses
// the same textual form: a switch on the name would then match both.
func TestNamesAreUnique(t *testing.T) {
	seen := make(map[string]St, len(names))
	for value, name := range names {
		if name == "" {
			t.Errorf("status %d has no name", value)
			continue
		}
		if other, dup := seen[name]; dup {
			t.Errorf("%q is used by status %d and %d", name, other, value)
		}
		seen[name] = St(value)
	}
}

func TestStringAndUnmarshalText(t *testing.T) {
	for value := None; value <= Progress; value++ {
		name := value.String()
		if name == "" {
			t.Fatalf("status %d has an empty name", value)
		}

		var decoded St
		if err := decoded.UnmarshalText([]byte(name)); err != nil {
			t.Fatalf("%q: %s", name, err)
		}
		if decoded != value {
			t.Errorf("%q decoded as %d, want %d", name, decoded, value)
		}
	}

	if err := new(St).UnmarshalText([]byte("nonsense")); err == nil {
		t.Error("an unknown name was accepted")
	}
	if got := St(99).String(); got != "status(99)" {
		t.Errorf("out of range status reads %q", got)
	}
}

// TestZeroValueIsNone: a notification that was never filled must not claim to be
// an active change.
func TestZeroValueIsNone(t *testing.T) {
	var s St
	if s != None {
		t.Errorf("zero value is %v, want none", s)
	}
}

// TestJSONUsesTheName keeps the readable form in what leaves the process.
func TestJSONUsesTheName(t *testing.T) {
	got, err := json.Marshal(ParameterChange)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `"parameter_change"` {
		t.Errorf("marshals as %s", got)
	}

	var back St
	if err := json.Unmarshal([]byte(`"preset_load"`), &back); err != nil {
		t.Fatal(err)
	}
	if back != PresetLoad {
		t.Errorf("decoded as %v, want preset_load", back)
	}
}

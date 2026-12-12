package message

// Model dump shared by the characterisation and differential tests: a stable,
// ordered projection of everything a parse can modify.

import (
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
)

func dumpPod(p *pod.Pod) []string {
	var lines []string

	set := p.GetCurrentSet()
	if set == nil {
		lines = append(lines, "set <nil>")
	} else {
		lines = append(lines, fmt.Sprintf("set id=%d name=%q", set.GetID(), set.GetName()))
	}

	preset := p.GetCurrentPreset()
	if preset == nil {
		return append(lines, "preset <nil>")
	}

	name := preset.GetName2()
	lines = append(lines, fmt.Sprintf("preset id=%d name=%q",
		preset.GetID(), string(name[:])))

	for _, param := range preset.GetParams() {
		lines = append(lines, dumpParam("preset.param", param))
	}

	for _, pbi := range preset.GetAllItems() {
		pos, posType := pbi.GetPos()
		lines = append(lines, fmt.Sprintf(
			"item id=%d type=0x%08x active=%t pos=%d postype=%d name=%q params=%d",
			pbi.GetID(), pbi.GetType(), pbi.GetActive(), pos, uint8(posType),
			pbi.GetName(), pbi.GetParamLen()))
		for _, param := range pbi.GetParams() {
			lines = append(lines, dumpParam(fmt.Sprintf("item[%d].param", pbi.GetID()), param))
		}
	}

	for i := 0; i < 2; i++ {
		dt := preset.GetDT(i)
		if dt == nil {
			lines = append(lines, fmt.Sprintf("dt id=%d <nil>", i))
			continue
		}
		lines = append(lines, fmt.Sprintf("dt id=%d amp=%d topo=%d class=%d mode=%d",
			dt.GetID(), dt.GetAmpID(), dt.GetBinTopology(), dt.GetBinClass(), dt.GetBinMode()))
	}

	return lines
}

func dumpParam(prefix string, param pod.Parameter) string {
	return fmt.Sprintf("%s id=%d vtype=%d cur=%s min=%s max=%s",
		prefix, param.GetID(), param.GetBinValueType(),
		binValue(param.GetBinValueCurrent),
		binValue(param.GetBinValueMin),
		binValue(param.GetBinValueMax))
}

// binValue returns the binary value of a parameter, or "<unset>" when the
// model does not carry it yet. ListParam stores interface{} and to4Bytes(nil)
// panics (parameter.go:75): pre-existing behaviour, outside the refactor
// scope, but the harness must not trip over it.
func binValue(get func() [4]byte) (out string) {
	out = "<unset>"
	defer func() { _ = recover() }()
	return fmt.Sprintf("%x", get())
}

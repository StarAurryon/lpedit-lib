package message

import (
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applySetQuery mirrors the byte slicing path, which has no parse function for
// this message and answers a warning.
func applySetQuery(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.SetQuery)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	return status.Warning, nil, fmt.Errorf("no parse function for SetQuery")
}

// fromSetQuery is the wire based counterpart of GenSetQuery.
func fromSetQuery(h wire.Header, id uint32) ([]byte, error) {
	m := &wire.SetQuery{Header: h, ID: id}
	return m.Encode(), nil
}

package message

import (
	"fmt"

	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message/wire"
	"github.com/StarAurryon/lpedit-lib/status"
)

// applyStatusQuery mirrors the byte slicing path, which has no parse function for
// this message and answers a warning.
func applyStatusQuery(data []byte, p *pod.Pod) (status.St, interface{}, error) {
	m := new(wire.StatusQuery)
	if err := m.Decode(data); err != nil {
		return status.Warning, nil, err
	}

	return status.Warning, nil, fmt.Errorf("no parse function for StatusQuery")
}

// fromStatusQuery is the wire based counterpart of the three GenStatusQuery
// wrappers.
func fromStatusQuery(h wire.Header, statusID uint32) ([]byte, error) {
	m := &wire.StatusQuery{Header: h, StatusID: statusID}
	return m.Encode(), nil
}

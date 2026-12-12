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

package status

import "fmt"

// St identifies what a message or the controller reports.
//
// It is an integer so comparisons and switches cost nothing, and it carries its
// textual name through String and MarshalText: logs, and any encoding that would
// otherwise write the number, keep reading "active_change". None is the zero
// value, so a status that was never set reads as "nothing happened".
type St int

const (
	// Message
	None St = iota
	ActiveChange
	ParameterChange
	ParameterChangeMin
	ParameterChangeMax
	PresetChange
	PresetLoad
	SetChange
	SetLoad
	TempoChange
	TypeChange
	Warning

	// Controller
	Error
	ErrorStop
	InitDone
	NormalStop
	NormalStart
	Progress
)

// names holds the textual form, indexed by status value.
var names = [...]string{
	None:               "none",
	ActiveChange:       "active_change",
	ParameterChange:    "parameter_change",
	ParameterChangeMin: "parameter_change_min",
	ParameterChangeMax: "parameter_change_max",
	PresetChange:       "preset_change",
	PresetLoad:         "preset_load",
	SetChange:          "set_change",
	SetLoad:            "set_load",
	TempoChange:        "tempo_change",
	TypeChange:         "type_change",
	Warning:            "warning",

	Error:       "error",
	ErrorStop:   "error_stop",
	InitDone:    "init_done",
	NormalStop:  "normal_stop",
	NormalStart: "normal_start",
	Progress:    "progress",
}

// String returns the textual name of the status, or a numeric fallback for a
// value that is not part of the protocol.
func (s St) String() string {
	if s < 0 || int(s) >= len(names) || names[s] == "" {
		return fmt.Sprintf("status(%d)", int(s))
	}
	return names[s]
}

// MarshalText writes the textual name, so JSON and YAML keep the readable form
// instead of the integer. String alone would not: encoders ignore Stringer.
func (s St) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

// UnmarshalText reads back a name produced by MarshalText.
func (s *St) UnmarshalText(text []byte) error {
	for value, name := range names {
		if name == string(text) {
			*s = St(value)
			return nil
		}
	}
	return fmt.Errorf("unknown status %q", text)
}

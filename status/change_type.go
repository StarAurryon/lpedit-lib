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

type St string

const (
	// Message
	ActiveChange       St = "active_change"
	None               St = "none"
	ParameterChange    St = "parameter_change"
	ParameterChangeMin St = "parameter_change_min"
	ParameterChangeMax St = "parameter_change_max"
	PresetChange       St = "preset_change"
	PresetLoad         St = "preset_load"
	SetChange          St = "set_change"
	SetLoad            St = "set_load"
	TempoChange        St = "tempo_change"
	TypeChange         St = "type_change"
	Warning            St = "warning"

	// Controller
	Error       St = "error"
	ErrorStop   St = "error_stop"
	InitDone    St = "init_done"
	NormalStop  St = "normal_stop"
	NormalStart St = "normal_start"
	Progress    St = "progress"
)

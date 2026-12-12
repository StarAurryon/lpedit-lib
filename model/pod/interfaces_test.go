/*
 * Copyright (C) 2020 Nicolas SCHWARTZ
 *
 * This library is free software; you can redistribute it and/or
 * modify it under the terms of the GNU Lesser General Public
 * License as published by the Free Software Foundation; either
 * version 2.1 of the License, or (at your option) any later version.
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

package pod

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// PedalBoardItemPosition values are written as is in the preset message, so
// they are part of the protocol and must not change.
func TestPedalBoardItemPositionValues(t *testing.T) {
	tests := []struct {
		name string
		pos  PedalBoardItemPosition
		want uint8
	}{
		{"SingleChannelStart", SingleChannelStart, 0},
		{"SplitChannelAStart", SplitChannelAStart, 1},
		{"SplitChannelBStart", SplitChannelBStart, 2},
		{"SplitChannelAEnd", SplitChannelAEnd, 3},
		{"SplitChannelBEnd", SplitChannelBEnd, 4},
		{"SingleChannelEnd", SingleChannelEnd, 5},
		{"StaticAmpA", StaticAmpA, 7},
		{"StaticAmpB", StaticAmpB, 8},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, uint8(test.pos))
		})
	}
}

func TestPedalBoardItemPositionAllValues(t *testing.T) {
	values := PedalBoardItemPosition(0).AllValues()

	assert.Len(t, values, 8)
	assert.Equal(t, []PedalBoardItemPosition{
		SingleChannelStart,
		SplitChannelAStart,
		SplitChannelBStart,
		SplitChannelAEnd,
		SplitChannelBEnd,
		SingleChannelEnd,
		StaticAmpA,
		StaticAmpB,
	}, values)
	assert.NotContains(t, values, PedalBoardItemPosition(6), "6 is not part of the protocol")
}

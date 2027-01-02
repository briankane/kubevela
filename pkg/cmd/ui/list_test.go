/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"
)

func TestALongListShowsWhatIsTyped(t *testing.T) {
	var picked string
	f := list("package", picks(filterFrom), &picked)
	f.Init()
	for _, r := range "k-3" {
		f.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	shown := plain(f.View())
	require.Contains(t, shown, "Package")
	require.Contains(t, shown, "/k-3")
	require.Contains(t, shown, "pick-3")
	require.NotContains(t, shown, "pick-2")
}

func TestAListSaysEachKeyOnce(t *testing.T) {
	var picked string
	for n, keys := range map[int]string{2: "↑ up • ↓ down • / filter • enter submit", filterFrom: "↑ up • ↓ down • esc stop typing • enter submit"} {
		f := list("package", picks(n), &picked)
		f.Init()
		require.Contains(t, plain(f.View()), "\n"+keys)
	}
}

// plain is what is on screen, without its colours.
func plain(s string) string { return regexp.MustCompile("\x1b\\[[0-9;]*m").ReplaceAllString(s, "") }

func picks(n int) []Option {
	of := make([]Option, n)
	for i := range of {
		of[i] = Option{Value: fmt.Sprintf("pick-%d", i)}
	}
	return of
}

func TestANoteStaysOnOneLine(t *testing.T) {
	got := options([]Option{{Value: "a", Note: "short"}, {Value: "affinity", Note: strings.Repeat("schéduling ", 20)}})
	require.Equal(t, "a         short", got[0].Key)
	require.Len(t, []rune(got[1].Key), optionWidth)
	require.True(t, strings.HasSuffix(got[1].Key, "…"))
}

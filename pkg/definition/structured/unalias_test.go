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

package structured

import (
	"strings"
	"testing"

	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"github.com/stretchr/testify/require"
)

func TestUnalias(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"a field alias is a let": {
			src:  `o: {S=src: "s", copy: S}`,
			want: `o: {let S = "s", src: S, copy: S}`,
		},
		"a value alias read by field is a let per field": {
			src:  `o: V={x: 1, y: V.x + 1}`,
			want: `o: {let V_x = 1, x: V_x, y: V_x + 1}`,
		},
		// The alias is both declarations unified; a let would hold only one.
		"a field declared twice keeps its alias": {
			src:  `o: {S=src: "s", src: string, copy: S}`,
			want: `o: {S=src: "s", src: string, copy: S}`,
		},
		"a struct with an embedding keeps its aliases": {
			src:  `o: {#B, S=src: "s", copy: S}`,
			want: `o: {#B, S=src: "s", copy: S}`,
		},
		"a struct with a comprehension keeps its aliases": {
			src:  `o: {if true {src: "t"}, S=src: "s", copy: S}`,
			want: `o: {if true {src: "t"}, S=src: "s", copy: S}`,
		},
		"an optional field keeps its alias": {
			src:  `o: {S=src?: "s", copy: S}`,
			want: `o: {S=src?: "s", copy: S}`,
		},
		"a value alias read whole stays": {
			src:  `o: V={x: 1, y: V}`,
			want: `o: V={x: 1, y: V}`,
		},
		"a value alias of a field declared twice stays": {
			src:  `o: V={x: 1, x: int, y: V.x}`,
			want: `o: V={x: 1, x: int, y: V.x}`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f, err := parser.ParseFile("-", tc.src)
			require.NoError(t, err)
			unalias(f)
			got, err := format.Node(f)
			require.NoError(t, err)
			// Nodes the rewrite adds have no position, so the layout is the formatter's.
			bare := strings.NewReplacer(" ", "", "\t", "", "\n", "", ",", "")
			require.Equal(t, bare.Replace(tc.want), bare.Replace(string(got)))
		})
	}
}

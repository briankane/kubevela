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
	"testing"

	"cuelang.org/go/cue/parser"
	"github.com/stretchr/testify/require"
)

func TestFromJSON(t *testing.T) {
	cases := map[string]struct {
		doc  string
		want []string
	}{
		"helpers as an object are written at file level": {
			doc:  `{"kind": "trait", "name": "x", "helpers": {"#Port": {"$cue": "int"}, "$let base": {"a": 1}}, "spec": {}}`,
			want: []string{"\n#Port: int\nlet base = {a: 1}\n"},
		},
		"helpers as a string are CUE as is": {
			doc:  `{"kind": "trait", "name": "x", "helpers": "#Port: int", "spec": {}}`,
			want: []string{"\n#Port: int\n"},
		},
		"a key ending ? or ! is an optional or a required field": {
			doc:  `{"kind": "trait", "name": "x", "helpers": {"#Probe": {"host?": {"$cue": "string"}, "port!": {"$cue": "int"}}}, "spec": {}}`,
			want: []string{"host?: string", "port!: int"},
		},
		"a field named as a let in scope is quoted": {
			doc:  `{"kind": "trait", "name": "x", "spec": {"$let filter": {"a": 1}, "out": {"filter": {"$cue": "filter"}, "other": 1}}}`,
			want: []string{`"filter": filter`, "other: 1"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			src, err := FromJSON([]byte(tc.doc))
			require.NoError(t, err)
			for _, w := range tc.want {
				require.Contains(t, src, w)
			}
			_, err = parser.ParseFile("-", src)
			require.NoError(t, err)
		})
	}
}

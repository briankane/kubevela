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
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// An origin is kept at the CUE path of the value carrying it, through the
// document's operators, which are not fields; and the document comes out
// without them.
func TestStripOrigins(t *testing.T) {
	doc := `{"$at":"main.go:1","kind":"trait","name":"t","spec":{
		"params":{"$and":[{"x":{"type":"int","$at":"main.go:2"}}]},
		"patch":{"$if cond":{"y":{"$cue":"params.x.value","$at":"main.go:3"}}},
		"outputs":[{"$at":"main.go:4","kind":"ConfigMap"}]}}`
	o, err := ReadOrigins([]byte(doc))
	require.NoError(t, err)
	_, plain, err := stripOrigins([]byte(`{"a":{"$at":"x","b":[1,{"$at":"y","c":true}]}}`))
	require.NoError(t, err)
	require.Len(t, plain.paths, 2)
	clean, _, err := stripOrigins([]byte(`{"a":{"$at":"x","b":[1,{"$at":"y","c":true}]}}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"a":{"b":[1,{"c":true}]}}`, string(clean))

	for msg, want := range map[string]string{
		"t: _def.params.x.default: invalid value 0 (out of bound >=1)":   "main.go:2",
		"t: params.x: read, but no parameter is declared by that name":   "main.go:3",
		"t: _def.patch.y: conflicting values 1 and \"a\"":                "main.go:3",
		"t: _def.outputs.0.kind: conflicting values \"ConfigMap\" and 1": "main.go:4",
		"t: _def.status.health: invalid":                                 "main.go:1",
	} {
		require.Equal(t, want, o.Of(errors.New(msg)), msg)
	}
}

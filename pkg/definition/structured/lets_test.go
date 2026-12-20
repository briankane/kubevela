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

// CUE panicking is an error, not a crash of what loads the definition.
func TestCUEPanicIsAnError(t *testing.T) {
	err := func() (err error) {
		defer cuePanic(&err)
		panic("evaluator")
	}()
	require.ErrorContains(t, err, "CUE failed evaluating the definition: evaluator")
}

func TestUnreadLets(t *testing.T) {
	for src, want := range map[string][]string{
		`a: {let x = 1, b: x}`:                 nil,
		`a: {let x = 1, b: 2}`:                 {"x"},
		`let x = 1, a: {let y = x, b: 2}`:      {"y"},
		`a: {let x = 1, b: {let x = 2, c: x}}`: {"x"},
		`a: {let x = 1, b: "\(x)"}`:            nil,
		`a: [for v in [1] let w = v {w}]`:      nil,
		`let x = 1, a: 2`:                      {"x"},
	} {
		f, err := parser.ParseFile("-", src)
		require.NoError(t, err)
		require.Equal(t, want, unreadLets(f), src)
	}
}

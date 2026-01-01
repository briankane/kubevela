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

package cuetest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompositionRunCases(t *testing.T) {
	s := loadOne(t, "testdata/compositions/thing_test.cue")
	for i, o := range s.Evaluate(s.Cases, RunOptions{}) {
		require.Subset(t, s.Cases[i].Labels, []string{"component", "run"})
		require.Empty(t, o.Failures, s.Cases[i].Name)
	}
}

// An unmocked call fails the step even when what the engine made of it is
// what the case expects.
func TestCompositionRunRefusesUnmockedCalls(t *testing.T) {
	s := loadOne(t, "testdata/compositions/unmocked_test.cue")
	out := s.Evaluate(s.Cases, RunOptions{})
	require.Len(t, out, 1)
	require.Len(t, out[0].Failures, 1)
	require.Contains(t, out[0].Failures[0], `steps[0] (apply): unmocked call vela/http.#Get with $params {"method":"GET","url":"https://things.example.com/things/test"}`)
}

func TestCompositionRunLoadErrors(t *testing.T) {
	plain := `plain: {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: output: {apiVersion: "v1", kind: "ConfigMap"}
`
	for name, tc := range map[string]struct{ src, want string }{
		"a composition rendered": {
			src:  `test.#ComponentRender & {definition: "thing", parameter: base: "x"}`,
			want: `"thing" is a composition: test it with #CompositionRun`,
		},
		"a plain component run": {
			src:  `test.#CompositionRun & {definition: "plain", steps: [{expect: {}}]}`,
			want: `"plain" is not a composition, so #CompositionRun cannot test it`,
		},
		"a step whose wait is not a duration": {
			src:  `test.#CompositionRun & {definition: "thing", steps: [{after: "soon", expect: {}}]}`,
			want: `steps[0].after: time: invalid duration "soon"`,
		},
		"a mock that answers no calls": {
			src:  `test.#CompositionRun & {definition: "thing", steps: [{mocks: "vela/http": "#Do": {times: 0}, expect: {}}]}`,
			want: `mocks."vela/http"."#Do"[0].times: a count of 1 or more`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			def, err := os.ReadFile("testdata/compositions/thing.cue")
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(dir, "thing.cue"), def, 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "plain.cue"), []byte(plain), 0o600))
			file := filepath.Join(dir, "case_test.cue")
			require.NoError(t, os.WriteFile(file, []byte("import \"vela/test\"\n\n\"case\": "+tc.src+"\n"), 0o600))
			suites, err := Load(file)
			require.NoError(t, err)
			require.ErrorContains(t, suites[0].Err, tc.want)
		})
	}
}

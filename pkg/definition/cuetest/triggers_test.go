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

func TestTriggerCasesPass(t *testing.T) {
	s := loadOne(t, "testdata/triggers/shop_test.cue")
	require.NotEmpty(t, s.Cases)
	for i, o := range s.Evaluate(s.Cases, RunOptions{}) {
		require.Empty(t, o.Failures, s.Cases[i].Name)
		require.Contains(t, s.Cases[i].Labels, "trigger")
	}
}

func TestATriggerCaseThatExpectsWronglyFails(t *testing.T) {
	app, err := filepath.Abs("testdata/triggers/shop.yaml")
	require.NoError(t, err)
	for name, tc := range map[string]struct{ body, want string }{
		"fires when it does not": {`
	trigger: "on-rotate"
	event: update: {old: _c, new: _c & {metadata: labels: x: "y"}}
	expect: fires: true`, "fires"},
		"the wrong publishVersion": {`
	trigger: "on-release"
	event: update: {old: _r, new: _r & {data: release: "v2"}}
	expect: action: publishVersion: "v3"`, "publishVersion"},
		"no error where admission refuses": {`
	trigger: "on-deploy"
	event: create: {apiVersion: "apps/v1", kind: "Deployment", metadata: name: "api"}
	expect: fires: true`, "unexpected error"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "case_test.cue")
			require.NoError(t, os.WriteFile(file, []byte(`import "vela/test"

_c: {apiVersion: "v1", kind: "Secret", metadata: {name: "db-creds", namespace: "shop"}, data: password: *"c3RhcnQ=" | string}
_r: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "release", namespace: "shop"}, data: release: *"v1" | string}

"case": test.#Trigger & {
	application: "`+app+`"`+tc.body+`
}
`), 0o600))
			s := loadOne(t, file)
			out := s.Evaluate(s.Cases, RunOptions{})
			require.Len(t, out, 1)
			require.NotEmpty(t, out[0].Failures)
			require.Contains(t, out[0].Failures[0], tc.want)
		})
	}
}

func TestATriggerCaseIsRefusedAtLoad(t *testing.T) {
	app, err := filepath.Abs("testdata/triggers/shop.yaml")
	require.NoError(t, err)
	for name, tc := range map[string]struct{ body, want string }{
		"no Application":       {`trigger: "x", event: schedule: true`, "give the Application"},
		"a trigger it lacks":   {`application: "` + app + `", trigger: "nope", event: schedule: true`, `no trigger "nope"`},
		"a kind with no group": {`application: "` + app + `", trigger: "on-rotate", kinds: ["Secret"], event: schedule: true`, "<apiVersion>/<kind>"},
	} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "case_test.cue")
			require.NoError(t, os.WriteFile(file, []byte("import \"vela/test\"\n\n\"case\": test.#Trigger & {"+tc.body+"}\n"), 0o600))
			suites, err := Load(file)
			require.NoError(t, err)
			require.ErrorContains(t, suites[0].Err, tc.want)
		})
	}
}

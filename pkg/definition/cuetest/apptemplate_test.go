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

func TestTemplateCasesPass(t *testing.T) {
	s := loadOne(t, "testdata/templates/cache/cache_test.cue")
	require.Len(t, s.Cases, 3)
	for i, o := range s.Evaluate(s.Cases, RunOptions{}) {
		require.Empty(t, o.Failures, s.Cases[i].Name)
		require.Contains(t, s.Cases[i].Labels, "template")
		require.Equal(t, "cache", s.Cases[i].Subject.Name)
	}
}

func TestTemplateCasesFail(t *testing.T) {
	dir, err := filepath.Abs("testdata/templates/cache")
	require.NoError(t, err)
	rel := func(t *testing.T, from string) string {
		out, err := filepath.Rel(from, dir)
		require.NoError(t, err)
		return out
	}
	for name, c := range map[string]struct{ body, load, run string }{
		"a value it does not make":   {body: `parameter: owner: "me", expect: components: test: properties: memory: "2Gi"`, run: "memory"},
		"a component it hasn't":      {body: `parameter: owner: "me", expect: components: web: type: "x"`, run: "web"},
		"an error that is not there": {body: `parameter: owner: "me", expect: error: string`, run: "expected an error"},
		"a parameter it hasn't":      {body: `parameter: {owner: "me", size: 1}, expect: components: test: _`, run: "parameter.size"},
		"a context it hasn't":        {body: `parameter: owner: "me", context: install: version: "1", expect: components: test: _`, load: "version"},
		"an unknown Tenant field":    {body: `parameter: owner: "me", context: tenant: tier: "x", expect: components: test: _`, load: "tier"},
		"a parameter left open":      {body: `parameter: owner: string, expect: components: test: _`, load: "concrete"},
	} {
		t.Run(name, func(t *testing.T) {
			at := t.TempDir()
			at, err := filepath.EvalSymlinks(at)
			require.NoError(t, err)
			file := filepath.Join(at, "case_test.cue")
			require.NoError(t, os.WriteFile(file, []byte("import \"vela/test\"\n\n\"case\": test.#TemplateRender & {\n\ttemplate: \""+
				rel(t, at)+"\"\n\t"+c.body+"\n}\n"), 0o600))
			suites, err := Load(file)
			require.NoError(t, err)
			if c.load != "" {
				require.ErrorContains(t, suites[0].Err, c.load)
				return
			}
			require.NoError(t, suites[0].Err)
			out := suites[0].Evaluate(suites[0].Cases, RunOptions{})
			require.NotEmpty(t, out[0].Failures)
			require.Contains(t, out[0].Failures[0], c.run)
		})
	}

	at := t.TempDir()
	file := filepath.Join(at, "case_test.cue")
	require.NoError(t, os.WriteFile(file, []byte("import \"vela/test\"\n\"case\": test.#TemplateRender & {expect: components: _}\n"), 0o600))
	suites, err := Load(file)
	require.NoError(t, err)
	require.ErrorContains(t, suites[0].Err, "metadata.yaml", "a template is the folder the test is in, unless it says")
}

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
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/crate"
)

func TestCrateRenderCases(t *testing.T) {
	suites, err := Load("testdata/crates/toolkit/toolkit_test.cue")
	require.NoError(t, err)
	require.NoError(t, suites[0].Err)
	ran := 0
	for _, c := range suites[0].Cases {
		if c.Test != TestCrateRender {
			continue
		}
		ran++
		require.Empty(t, c.Run(), c.Name)
		require.Equal(t, "toolkit", c.Subject.Name)
		require.Contains(t, c.Labels, "crate")
		require.Contains(t, c.Labels, "render")
	}
	require.Equal(t, 13, ran)
}

func TestRenderCrateInstallsWhatTheControllerWould(t *testing.T) {
	rendered, err := RenderCrate("testdata/crates/toolkit", CrateInput{})
	require.NoError(t, err)
	require.Equal(t, map[string]bool{"v1": true, "v2": true}, rendered.Lines)
	require.Equal(t, []string{"SourceDefinition", "TraitDefinition", "WorkflowStepDefinition"}, sortedKeys(rendered.Definitions))
	require.Equal(t, []string{"toolkit-v1-gadget", "toolkit-v2-gadget"}, sortedKeys(rendered.Definitions["TraitDefinition"]))
	settings := rendered.Objects["ConfigMap"]["toolkit-settings"]
	require.Equal(t, "runtime", settings.Placement)
	require.Equal(t, "v2", settings.Line)
}

func TestRenderCrateRefusesUnmetRequirementsAsAnInstallDoes(t *testing.T) {
	_, err := RenderCrate("testdata/crates/toolkit", CrateInput{Facts: &AddonFacts{Vela: "v1.12.0", Kubernetes: "v1.27.1"}})
	require.True(t, errors.Is(err, crate.ErrRequirementNotMet), err)
}

func TestCrateCaseNeedsACrate(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a_test.cue", "import \"vela/test\"\nx: test.#CrateRender & {crate: \"missing\", expect: {}}")
	suites, err := Load(dir)
	require.NoError(t, err)
	require.ErrorContains(t, suites[0].Err, `crate "missing": no _crate.cue in`)
}

func TestCrateForm3Cases(t *testing.T) {
	testCluster(t)
	s := loadOne(t, "testdata/crates/toolkit/toolkit_test.cue")
	var run []*Case
	for _, c := range s.Cases {
		if c.Test != TestCrateRender {
			run = append(run, c)
		}
	}
	require.Len(t, run, 6)
	for i, o := range s.Evaluate(run, RunOptions{}) {
		require.Empty(t, o.Failures, run[i].Name)
	}
}

func TestForm3ReferencesOutsideTheCrate(t *testing.T) {
	for name, tc := range map[string]struct{ ref, test, want string }{
		"another crate": {
			ref: "other/v1/gadget", test: "#TraitRender & {workload: {}}",
			want: "no definition other/v1/gadget: crate other is not installed",
		},
		"a line the crate does not have": {
			ref: "toolkit/v3/gadget", test: "#TraitRender & {workload: {}}",
			want: "no definition toolkit/v3/gadget: crate toolkit has no line v3 installed (installed: v1, v2)",
		},
		"a definition the line does not have": {
			ref: "toolkit/v1/announce", test: "#WorkflowStepExec",
			want: "no definition toolkit/v1/announce: line v1 of crate toolkit has no workflow step announce",
		},
		"a definition of another kind": {
			ref: "toolkit/v2/catalog", test: "#TraitRender & {workload: {}}",
			want: "no definition toolkit/v2/catalog: line v2 of crate toolkit has no trait catalog",
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "toolkit")
			require.NoError(t, os.CopyFS(dir, os.DirFS("testdata/crates/toolkit")))
			require.NoError(t, os.Remove(filepath.Join(dir, "toolkit_test.cue")))
			write(t, dir, "tests/ref_test.cue", "import \"vela/test\"\nx: test."+tc.test+" & {definition: \""+tc.ref+"\", expect: {}}")
			suites, err := Load(filepath.Join(dir, "tests", "ref_test.cue"))
			require.NoError(t, err)
			require.ErrorContains(t, suites[0].Err, tc.want)
		})
	}
}

func TestForm3NeedsACrate(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "ref_test.cue", "import \"vela/test\"\nx: test.#TraitRender & {definition: \"toolkit/v1/gadget\", workload: {}, expect: {}}")
	suites, err := Load(dir)
	require.NoError(t, err)
	require.ErrorContains(t, suites[0].Err, `definition "toolkit/v1/gadget": toolkit/v1/gadget.cue does not exist`)
}

func TestForm3InAnAddonNamesItsInlineCrates(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "kit")
	require.NoError(t, os.CopyFS(dir, os.DirFS("testdata/addons/kit")))
	write(t, dir, "tests/gadget_test.cue", `import "vela/test"
"the inline crate's trait": test.#TraitRender & {
	definition: "kit-inline/v2/gadget"
	workload: {apiVersion: "v1", kind: "ConfigMap"}
	expect: output: metadata: labels: gadget: "true"
}
`)
	s := loadOne(t, filepath.Join(dir, "tests", "gadget_test.cue"))
	require.Empty(t, s.Cases[0].Run())
}

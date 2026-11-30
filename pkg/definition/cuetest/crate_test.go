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

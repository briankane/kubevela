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

package structured_test

import (
	"context"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// roundTrip converts a legacy definition to a member and synthesizes it back:
// the member's source, and the legacy definition it comes to.
func roundTrip(t *testing.T, legacy string) (member, synthesized string) {
	t.Helper()
	member, err := structured.FromLegacy(legacy)
	require.NoError(t, err)
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	d, ok, err := structured.Read(member, compile)
	require.NoError(t, err)
	require.True(t, ok)
	synthesized, err = structured.Synthesize(d)
	require.NoError(t, err)
	return member, synthesized
}

// A step that is safe to run again says so as idempotent, which an Operation
// reads from its WorkflowStepDefinition's attributes.
func TestStepIdempotentRoundTrips(t *testing.T) {
	member, legacy := roundTrip(t, `
"x": {type: "workflow-step", description: "x", attributes: idempotent: true}
template: {
	parameter: {}
}`)
	require.Regexp(t, `\n\tidempotent:\s+true\n`, member)
	require.Contains(t, legacy, `"idempotent":true`)
}

// The planes a component or trait needs of a cluster are its requirements.
func TestRequirementsRoundTrip(t *testing.T) {
	for _, typ := range []string{"component", "trait"} {
		t.Run(typ, func(t *testing.T) {
			body := `output: {apiVersion: "v1", kind: "ConfigMap"}`
			attrs := `workload: definition: {apiVersion: "v1", kind: "ConfigMap"}, `
			if typ == "trait" {
				body, attrs = `patch: metadata: labels: x: "y"`, `appliesToWorkloads: ["*"], `
			}
			member, legacy := roundTrip(t, `
"x": {type: "`+typ+`", description: "x", attributes: {`+attrs+`requirements: planes: ["serving"]}}
template: {
	`+body+`
	parameter: {}
}`)
			require.Contains(t, member, `requirements: {"planes": ["serving"]}`)
			require.Contains(t, legacy, `"requirements":{"planes":["serving"]}`)
		})
	}
}

func lookupString(t *testing.T, v cue.Value, path string) string {
	t.Helper()
	s, err := v.LookupPath(cue.ParsePath(path)).String()
	require.NoError(t, err, path)
	return s
}

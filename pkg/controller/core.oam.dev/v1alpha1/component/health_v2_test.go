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

package component

import (
	"context"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// A dispatched Definitions 2.0 component is judged by the snippets the hub
// writes from its program, as the hub judges it in process.
func TestAV2ComponentIsJudgedByItsSnippets(t *testing.T) {
	src, err := structured.FromLegacy(`"v2-web": {type: "component", description: "x", attributes: {
	workload: definition: {apiVersion: "v1", kind: "ConfigMap"}
	status: {
		healthPolicy: "isHealth: context.output.data.ready == \"go\""
		customStatus: "message: \"v2 says: \\(context.output.data.ready)\""
	}
}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap"}
	parameter: {}
}`)
	require.NoError(t, err)
	spec, ok, err := structured.Read(src, func(s string) (cue.Value, error) {
		return velacuex.WorkloadCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	healthPolicy, customStatus, details, err := structured.StatusSnippets(spec)
	require.NoError(t, err)
	require.NotEmpty(t, healthPolicy)

	h := newHub(t)
	h.dispatch(h.component("backend", 1, ready(h, "yes"), func(c *v1alpha1.Component) {
		c.Spec.Health.Workload = &v1alpha1.ComponentHealthSubject{HealthSnippets: v1alpha1.HealthSnippets{
			HealthPolicy: healthPolicy, CustomStatus: customStatus, Details: details,
		}}
	}))
	h.settle("backend")
	c := h.get("backend")
	require.NotNil(t, c.Status.Health)
	require.False(t, c.Status.Health.Healthy, "ready is yes, and the program wants go")
	require.Equal(t, "v2 says: yes", c.Status.Health.Message)
}

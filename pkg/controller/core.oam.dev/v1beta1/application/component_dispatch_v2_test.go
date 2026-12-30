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

package application

import (
	"context"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/definition/health"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

func v2Component(t *testing.T, status string) *v2alpha1.Definition {
	t.Helper()
	src, err := structured.FromLegacy(`"v2-web": {type: "component", description: "x", attributes: {
	workload: definition: {apiVersion: "v1", kind: "ConfigMap"}
	` + status + `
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
	return &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: "v2-web", Namespace: "vela-system"}, Spec: *spec}
}

// A dispatched Definitions 2.0 component carries its health as the snippets
// a legacy one does, each reading its slot from the program; one that says
// nothing of its status carries none.
func TestAV2ComponentIsDispatchedWithItsHealthSnippets(t *testing.T) {
	s, err := healthSubject(&appfile.Template{Definition: v2Component(t, `status: {
		healthPolicy: "isHealth: context.output.data.ready == \"go\""
		customStatus: "message: \"v2 says\""
	}`)}, &health.StatusRequest{})
	require.NoError(t, err)
	require.Contains(t, s.HealthPolicy, `"go"`)
	require.Contains(t, s.HealthPolicy, "isHealth: _def.")
	require.Contains(t, s.CustomStatus, "message: _def.")

	s, err = healthSubject(&appfile.Template{Definition: v2Component(t, "")}, &health.StatusRequest{})
	require.NoError(t, err)
	require.Empty(t, s.HealthPolicy)
	require.Empty(t, s.CustomStatus)

	s, err = healthSubject(&appfile.Template{}, &health.StatusRequest{Health: "isHealth: true"})
	require.NoError(t, err)
	require.Equal(t, "isHealth: true", s.HealthPolicy)
}

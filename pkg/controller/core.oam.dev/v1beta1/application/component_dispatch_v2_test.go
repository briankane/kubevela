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

// A dispatched Definitions 2.0 component carries the program vela-agent
// judges its health by; a legacy one, and one that says nothing of its
// status, carry none.
func TestAV2ComponentIsDispatchedWithItsHealthProgram(t *testing.T) {
	s, err := healthSubject(&appfile.Template{Definition: v2Component(t, `status: healthPolicy: "isHealth: context.output.data.ready == \"go\""`)}, &health.StatusRequest{})
	require.NoError(t, err)
	require.NotNil(t, s.Program)
	require.Contains(t, s.Program.Slots, "health")
	require.Contains(t, s.Program.Source, `"go"`)

	s, err = healthSubject(&appfile.Template{Definition: v2Component(t, "")}, &health.StatusRequest{})
	require.NoError(t, err)
	require.Nil(t, s.Program)

	s, err = healthSubject(&appfile.Template{}, &health.StatusRequest{Health: "isHealth: true"})
	require.NoError(t, err)
	require.Nil(t, s.Program)
	require.Equal(t, "isHealth: true", s.HealthPolicy)
}

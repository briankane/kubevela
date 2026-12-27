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

package reader

import (
	"context"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"

	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/platform"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

func v2(t *testing.T, ns, name, legacy string) *defv2alpha1.Definition {
	t.Helper()
	src, err := structured.FromLegacy(legacy)
	require.NoError(t, err)
	spec, ok, err := structured.Read(src, func(s string) (cue.Value, error) {
		return velacuex.WorkloadCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return &defv2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: *spec}
}

// vela/platform reads a Definitions 2.0 Definition as the legacy kind its
// role is: listed beside them, and its parameters read from its program.
func TestV2DefinitionsAreReadAsTheirKind(t *testing.T) {
	require.NoError(t, defv2alpha1.AddToScheme(scheme.Scheme))
	serve(t, component("vela-system", "web", "parameter: {}"),
		v2(t, "vela-system", "v2-web", `"v2-web": {type: "component", description: "A v2 web service.", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap"}
	parameter: {image: string, replicas: *1 | int}
}`),
		v2(t, "vela-system", "v2-label", `"v2-label": {type: "trait", description: "Labels.", attributes: appliesToWorkloads: ["*"]}
template: {
	patch: metadata: labels: x: parameter.x
	parameter: x: string
}`))

	got, err := run[platform.DefinitionsResult](t, as("vela-system"), `#Definitions & {$params: type: "component"}`)
	require.NoError(t, err)
	require.Len(t, got.Definitions, 2)
	require.Equal(t, "v2-web", got.Definitions[0].Name)
	require.Equal(t, "A v2 web service.", got.Definitions[0].Description)
	require.Equal(t, "web", got.Definitions[1].Name)

	traits, err := run[platform.DefinitionsResult](t, as("vela-system"), `#Definitions & {$params: type: "trait"}`)
	require.NoError(t, err)
	require.Len(t, traits.Definitions, 1)
	require.Equal(t, "v2-label", traits.Definitions[0].Name)

	web, err := run[platform.DefinitionResult](t, as("vela-system"), `#Definition & {$params: {type: "component", name: "v2-web"}}`)
	require.NoError(t, err)
	require.True(t, web.Found)
	require.Equal(t, "A v2 web service.", web.Description)
	require.Equal(t, []string{"image"}, web.Required)
	require.Contains(t, web.Parameters["properties"], "replicas")
}

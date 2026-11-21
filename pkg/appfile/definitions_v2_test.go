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

package appfile_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

const shippedDefs = "../../vela-templates/definitions/internal/"

// legacyDefinition applies a shipped CUE definition the way vela def apply does.
func legacyDefinition(t *testing.T, file string, into client.Object) client.Object {
	src, err := os.ReadFile(shippedDefs + file)
	require.NoError(t, err)
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, def.FromCUEString(string(src), nil))
	require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(def.Object, into))
	into.SetNamespace(oam.SystemDefinitionNamespace)
	return into
}

// v2DefinitionFile reads one port file as a Definition.
func v2DefinitionFile(t *testing.T, file, name string) *v2alpha1.Definition {
	src, err := os.ReadFile(file)
	require.NoError(t, err)
	defs, ok, err := structured.Split(string(src))
	require.NoError(t, err)
	require.True(t, ok)
	return readDefinition(t, defs[name], name)
}

func readDefinition(t *testing.T, src, name string) *v2alpha1.Definition {
	spec, ok, err := structured.Read(src, func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: oam.SystemDefinitionNamespace}, Spec: *spec}
}

// v2Definition reads a port directory and stores one definition as data.
func v2Definition(t *testing.T, dir, name string) *v2alpha1.Definition {
	defs, err := structured.LoadDir(dir)
	require.NoError(t, err)
	spec, ok, err := structured.Read(defs[name], func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return &v2alpha1.Definition{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: oam.SystemDefinitionNamespace},
		Spec:       *spec,
	}
}

func render(t *testing.T, objs ...client.Object) (*appfile.Appfile, []map[string]any) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()

	app := &v1beta1.Application{}
	require.NoError(t, json.Unmarshal([]byte(`{
		"apiVersion": "core.oam.dev/v1beta1", "kind": "Application",
		"metadata": {"name": "shop", "namespace": "default"},
		"spec": {"components": [{
			"name": "web", "type": "webservice",
			"properties": {
				"image": "nginx:1.27", "cpu": "500m", "memory": "256Mi",
				"ports": [{"port": 80, "expose": true}, {"port": 9090}],
				"env": [{"name": "MODE", "value": "prod"}],
				"readinessProbe": {"httpGet": {"path": "/ready", "port": 80}}
			},
			"traits": [{"type": "scaler", "properties": {"replicas": 3}}]
		}]}}`), app))
	af, err := appfile.NewApplicationParser(cli).GenerateAppFile(context.Background(), app)
	require.NoError(t, err)
	manifests, err := af.GenerateComponentManifests()
	require.NoError(t, err)
	var out []map[string]any
	for _, m := range manifests {
		out = append(out, m.ComponentOutput.Object)
		for _, o := range m.ComponentOutputsAndTraits {
			out = append(out, o.Object)
		}
	}
	return af, out
}

// A Definitions 2.0 component renders exactly as its legacy twin through the
// Application pipeline, with a legacy trait patching it, and reports the same
// health.
func TestDefinitionsV2RenderLikeLegacy(t *testing.T) {
	scaler := legacyDefinition(t, "trait/scaler.cue", &v1beta1.TraitDefinition{})
	legacyAF, legacy := render(t, legacyDefinition(t, "component/webservice.cue", &v1beta1.ComponentDefinition{}), scaler)
	v2AF, v2 := render(t, v2Definition(t, "../definition/structured/testdata/shipped/workloads", "webservice"), scaler)

	require.Equal(t, legacy, v2, "rendered resources")
	for _, o := range v2 {
		t.Logf("rendered %s %s", o["kind"], o["metadata"].(map[string]any)["name"])
	}
	require.EqualValues(t, 3, v2[0]["spec"].(map[string]any)["replicas"], "the legacy scaler trait patched the 2.0 workload")
	require.NotNil(t, v2AF.ParsedComponents[0].FullTemplate.Definition, "rendered by the 2.0 engine")

	for name, ready := range map[string]int{"healthy": 3, "rolling": 1} {
		t.Run("status when "+name, func(t *testing.T) {
			live := func() map[string]any {
				return map[string]any{
					"name": "web", "namespace": "default", "appName": "shop",
					"output": map[string]any{
						"apiVersion": "apps/v1", "kind": "Deployment",
						"metadata": map[string]any{"generation": 2, "annotations": map[string]any{}},
						"spec":     map[string]any{"replicas": 3},
						"status": map[string]any{"observedGeneration": 2, "replicas": 3,
							"readyReplicas": ready, "updatedReplicas": ready},
					},
					"outputs": map[string]any{},
				}
			}
			want, err := legacyAF.ParsedComponents[0].EvalStatus(live())
			require.NoError(t, err)
			got, err := v2AF.ParsedComponents[0].EvalStatus(live())
			require.NoError(t, err)
			require.Equal(t, want.Healthy, got.Healthy)
			require.Equal(t, want.Message, got.Message)
			t.Logf("healthy=%v message=%q", got.Healthy, got.Message)
		})
	}
}

// A component with no outputs renders, and a legacy trait can read it.
func TestDefinitionsV2WithoutOutputs(t *testing.T) {
	src := `import "vela/definition"
plain: definition.#Component & {
	description: "No outputs."
	params: image: {type: string, required: true}
	workload: resource: {apiVersion: "apps/v1", kind: "Deployment", spec: template: spec: containers: [{name: context.name, image: params.image.value}]}
}`
	spec, ok, err := structured.Read(src, func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	d := &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: "webservice", Namespace: oam.SystemDefinitionNamespace}, Spec: *spec}
	_, out := render(t, d, legacyDefinition(t, "trait/scaler.cue", &v1beta1.TraitDefinition{}))
	require.EqualValues(t, 3, out[0]["spec"].(map[string]any)["replicas"])
}

// A Definitions 2.0 trait patches a 2.0 component exactly as the legacy pair.
func TestDefinitionsV2Trait(t *testing.T) {
	ports := "../definition/structured/testdata/shipped/"
	_, legacy := render(t,
		legacyDefinition(t, "component/webservice.cue", &v1beta1.ComponentDefinition{}),
		legacyDefinition(t, "trait/scaler.cue", &v1beta1.TraitDefinition{}))
	af, v2 := render(t,
		v2Definition(t, ports+"workloads", "webservice"),
		v2DefinitionFile(t, ports+"scaler.cue", "scaler"))
	require.Equal(t, legacy, v2)
	require.EqualValues(t, 3, v2[0]["spec"].(map[string]any)["replicas"])
	require.NotNil(t, af.ParsedComponents[0].Traits[0].FullTemplate.Definition, "the trait rendered by the 2.0 engine")
}

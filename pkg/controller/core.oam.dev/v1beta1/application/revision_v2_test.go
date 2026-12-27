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
	"encoding/json"
	"os"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

const shippedPorts = "../../../../definition/structured/testdata/shipped/"

func shippedV2(t *testing.T, src, name string, labels map[string]string) *v2alpha1.Definition {
	spec, ok, err := structured.Read(src, func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: oam.SystemDefinitionNamespace, Labels: labels}, Spec: *spec}
}

func renderedObjects(t *testing.T, af *appfile.Appfile) []map[string]any {
	manifests, err := af.GenerateComponentManifests()
	require.NoError(t, err)
	var out []map[string]any
	for _, m := range manifests {
		out = append(out, m.ComponentOutput.Object)
		for _, o := range m.ComponentOutputsAndTraits {
			out = append(out, o.Object)
		}
	}
	return out
}

// A revision records the Definitions 2.0 components and traits it rendered,
// so a render from the revision needs nothing from the cluster, as for legacy
// definitions.
func TestRevisionRecordsV2Definitions(t *testing.T) {
	workloads, err := structured.LoadDir(shippedPorts + "workloads")
	require.NoError(t, err)
	src, err := os.ReadFile(shippedPorts + "scaler.cue")
	require.NoError(t, err)
	traits, ok, err := structured.Split(string(src))
	require.NoError(t, err)
	require.True(t, ok)
	crate := map[string]string{types.LabelDefinitionCrate: "kit", types.LabelDefinitionCrateAPIVersion: "v1", types.LabelDefinitionName: "scaler"}
	web := shippedV2(t, workloads["webservice"], "webservice", nil)
	scaler := shippedV2(t, traits["scaler"], "kit-v1-scaler", crate)

	app := &v1beta1.Application{}
	require.NoError(t, json.Unmarshal([]byte(`{
		"apiVersion": "core.oam.dev/v1beta1", "kind": "Application",
		"metadata": {"name": "shop", "namespace": "default"},
		"spec": {"components": [{
			"name": "web", "type": "webservice",
			"properties": {"image": "nginx:1.27", "ports": [{"port": 80, "expose": true}]},
			"traits": [{"type": "kit/v1/scaler", "properties": {"replicas": 3}}]
		}]}}`), app))
	live := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects([]client.Object{web, scaler}...).Build()
	af, err := appfile.NewApplicationParser(live).GenerateAppFile(context.Background(), app)
	require.NoError(t, err)
	want := renderedObjects(t, af)

	h := &AppHandler{app: app}
	appRev, _, err := h.gatherRevisionSpec(af)
	require.NoError(t, err)
	require.Contains(t, appRev.Spec.ComponentDefinitions, "webservice")
	require.Contains(t, appRev.Spec.TraitDefinitions, "kit-v1-scaler")
	require.Equal(t, "kit", appRev.Spec.TraitDefinitions["kit-v1-scaler"].Labels[types.LabelDefinitionCrate], "the crate labels are recorded")

	empty := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	again, err := appfile.NewApplicationParser(empty).GenerateAppFileFromRevision(context.Background(), appRev)
	require.NoError(t, err)
	require.Equal(t, want, renderedObjects(t, again), "the revision renders what the Definitions did")
}

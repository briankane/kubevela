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
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// A trait limited to component types keeps the limit through conversion: the
// member says appliesToComponents, and the legacy form it synthesizes does too.
func TestTraitAppliesToComponentsRoundTrips(t *testing.T) {
	converted, err := structured.FromLegacy(`
"x": {type: "trait", attributes: {appliesToWorkloads: ["*"], appliesToComponents: ["webservice", "acme/v1/web"]}}
template: {
	patch: metadata: labels: x: "y"
	parameter: {}
}`)
	require.NoError(t, err)
	require.Contains(t, converted, `appliesToComponents: ["webservice", "acme/v1/web"]`)

	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	d, ok, err := structured.Read(converted, compile)
	require.NoError(t, err)
	require.True(t, ok)
	legacy, err := structured.Synthesize(d)
	require.NoError(t, err)
	require.Contains(t, legacy, `"appliesToComponents":["webservice","acme/v1/web"]`)
}

// A parameter's +ui: hints, which VelaUX draws its form by, survive
// conversion: the member keeps them, and its synthesized parameter carries
// them as the comments the schema generator reads.
func TestParamUIHintsRoundTrip(t *testing.T) {
	converted, err := structured.FromLegacy(`
"x": {type: "trait", attributes: appliesToWorkloads: ["*"]}
template: {
	patch: metadata: labels: x: parameter.x
	parameter: {
		// +usage=The label value
		// +ui:advanced
		// +ui:requiresAddon=fluxcd
		x: string
	}
}`)
	require.NoError(t, err)
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	d, ok, err := structured.Read(converted, compile)
	require.NoError(t, err)
	require.True(t, ok)
	legacy, err := structured.Synthesize(d)
	require.NoError(t, err)
	param := legacy[strings.Index(legacy, "\nparameter: {"):]
	param = param[:strings.Index(param, "\n}")]
	require.Contains(t, param, "// +ui:advanced")
	require.Contains(t, param, "// +ui:requiresAddon=fluxcd")
	require.Equal(t, []string{"advanced", "requiresAddon=fluxcd"}, d.Params[0].UI, "the hints are parameter data")
}

// A definition replacing older names keeps them through conversion, as the
// header the legacy reader stamps its replaces labels from.
func TestReplacesRoundTrips(t *testing.T) {
	converted, err := structured.FromLegacy(`
"x": {type: "trait", replaces: ["old-x"], attributes: appliesToWorkloads: ["*"]}
template: {
	patch: metadata: labels: x: "y"
	parameter: {}
}`)
	require.NoError(t, err)
	require.Contains(t, converted, `replaces: ["old-x"]`)
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	d, ok, err := structured.Read(converted, compile)
	require.NoError(t, err)
	require.True(t, ok)
	legacy, err := structured.Synthesize(d)
	require.NoError(t, err)
	require.Contains(t, legacy, `"replaces":["old-x"]`)
}

// A v2 Definition carries what it replaces as the labels and annotation
// resolution reads, and a legacy object's stamp converts back to replaces.
func TestReplacesStampsTheObject(t *testing.T) {
	labels, annotations, err := structured.Metadata(&v2alpha1.DefinitionSpec{
		Name:   "x",
		Header: &runtime.RawExtension{Raw: []byte(`{"description":"d","replaces":["old-x","older-x"]}`)},
	})
	require.NoError(t, err)
	require.Equal(t, map[string]string{"replaces.definition.oam.dev/old-x": "true", "replaces.definition.oam.dev/older-x": "true"}, labels)
	require.Equal(t, "old-x,older-x", annotations["definition.oam.dev/replaces"])

	converted, err := structured.FromLegacyObject(`
"x": {type: "trait", attributes: appliesToWorkloads: ["*"]}
template: {
	patch: metadata: labels: x: "y"
	parameter: {}
}`, structured.ObjectMeta{
		Labels:      map[string]string{"replaces.definition.oam.dev/old-x": "true", "team": "a"},
		Annotations: map[string]string{"definition.oam.dev/replaces": "old-x"},
	})
	require.NoError(t, err)
	require.Contains(t, converted, `replaces: ["old-x"]`)
	require.NotContains(t, converted, "replaces.definition.oam.dev")
	require.NotContains(t, converted, `"definition.oam.dev/replaces"`)
}

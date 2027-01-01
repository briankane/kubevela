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

package componentdefinition

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
)

// A stored composition naming what its package does not have can have the rest of it changed, but not its template or
// its type, which picks the packages it has.
func TestAStoredCompositionNamingWhatItsPackageDoesNotHave(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableCompositions, true)
	stored := &v1beta1.ComponentDefinition{
		TypeMeta:   metav1.TypeMeta{Kind: "ComponentDefinition", APIVersion: "core.oam.dev/v1beta1"},
		ObjectMeta: metav1.ObjectMeta{Name: "stored", Namespace: "vela-system"},
		Spec: v1beta1.ComponentDefinitionSpec{
			Type:     v1beta1.ComponentTypeComposition,
			Workload: common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"},
			Schematic: &common.Schematic{CUE: &common.CUE{Template: `import "vela/http"
parameter: {}
#apply: x: http.#Nope & {}
`}},
		},
	}
	h := updateHandler(t)
	updated := stored.DeepCopy()
	updated.Spec.Version = "1.0.0"
	resp := h.Handle(context.Background(), updateRequest(t, stored, updated))
	require.True(t, resp.Allowed, "%v", resp.Result)
	require.Len(t, resp.Warnings, 1)
	require.Contains(t, resp.Warnings[0], "vela/http has no #Nope")

	updated.Spec.Schematic.CUE.Template += "\n// changed\n"
	resp = h.Handle(context.Background(), updateRequest(t, stored, updated))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "vela/http has no #Nope")

	component := stored.DeepCopy()
	component.Spec.Type = ""
	resp = h.Handle(context.Background(), updateRequest(t, component, stored))
	require.False(t, resp.Allowed, "it was not a composition before")
	require.Contains(t, resp.Result.Message, "vela/http has no #Nope")
}

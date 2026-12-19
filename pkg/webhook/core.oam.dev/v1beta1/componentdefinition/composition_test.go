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
	"encoding/json"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
)

func TestHandleJudgesCompositionsByType(t *testing.T) {
	previous := cuex.EnableExternalPackageForDefaultCompiler
	cuex.EnableExternalPackageForDefaultCompiler = false
	t.Cleanup(func() { cuex.EnableExternalPackageForDefaultCompiler = previous })
	sc := runtime.NewScheme()
	require.NoError(t, v1beta1.SchemeBuilder.AddToScheme(sc))
	h := &ValidatingHandler{Decoder: admission.NewDecoder(sc), Client: fake.NewClientBuilder().WithScheme(sc).Build()}

	request := func(typ v1beta1.ComponentType) admission.Request {
		def := &v1beta1.ComponentDefinition{
			TypeMeta:   metav1.TypeMeta{Kind: "ComponentDefinition", APIVersion: "core.oam.dev/v1beta1"},
			ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "vela-system"},
			Spec: v1beta1.ComponentDefinitionSpec{
				Type:      typ,
				Workload:  common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"},
				Schematic: &common.Schematic{CUE: &common.CUE{Template: "parameter: {name: string}\n#apply: {outputs: {}, errs: []}\n"}},
			},
		}
		raw, err := json.Marshal(def)
		require.NoError(t, err)
		return admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
			UID: "uid", Operation: admissionv1.Create,
			Resource: metav1.GroupVersionResource{Group: componentDefGVR.Group, Version: componentDefGVR.Version, Resource: componentDefGVR.Resource},
			Object:   runtime.RawExtension{Raw: raw},
		}}
	}

	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableCompositions, true)
	resp := h.Handle(context.Background(), request(""))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, `#apply makes this a composition; set attributes: type: "composition"`)
	resp = h.Handle(context.Background(), request(v1beta1.ComponentTypeComposition))
	require.True(t, resp.Allowed, resp.Result)

	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableCompositions, false)
	resp = h.Handle(context.Background(), request(v1beta1.ComponentTypeComposition))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "compositions need the EnableCompositions feature gate")
}

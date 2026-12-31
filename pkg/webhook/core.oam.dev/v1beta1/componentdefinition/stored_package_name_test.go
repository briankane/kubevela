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

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// A stored template that names what its package does not have runs as it did, so the rest of its definition can be
// changed, with a warning. A new template, or a changed one, is refused.
func TestAStoredTemplateNamingWhatItsPackageDoesNotHave(t *testing.T) {
	const template = `import "vela/kube"
parameter: on: *false | bool
output: {apiVersion: "v1", kind: "ConfigMap"}
if parameter.on {x: kube.#Nope & {}}
`
	sc := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(sc))
	require.NoError(t, v1beta1.SchemeBuilder.AddToScheme(sc))
	h := &ValidatingHandler{Decoder: admission.NewDecoder(sc), Client: fake.NewClientBuilder().WithScheme(sc).Build()}
	stored := &v1beta1.ComponentDefinition{
		TypeMeta:   metav1.TypeMeta{Kind: "ComponentDefinition", APIVersion: "core.oam.dev/v1beta1"},
		ObjectMeta: metav1.ObjectMeta{Name: "stored", Namespace: "vela-system"},
		Spec:       v1beta1.ComponentDefinitionSpec{Workload: common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"}, Schematic: &common.Schematic{CUE: &common.CUE{Template: template}}},
	}
	save := func(op admissionv1.Operation, change func(*v1beta1.ComponentDefinition)) admission.Response {
		updated := stored.DeepCopy()
		change(updated)
		raw, err := json.Marshal(updated)
		require.NoError(t, err)
		req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
			UID: "test-uid", Operation: op, Resource: metav1.GroupVersionResource(componentDefGVR), Object: runtime.RawExtension{Raw: raw},
		}}
		if op == admissionv1.Update {
			old, err := json.Marshal(stored)
			require.NoError(t, err)
			req.OldObject = runtime.RawExtension{Raw: old}
		}
		return h.Handle(context.Background(), req)
	}

	resp := save(admissionv1.Update, func(d *v1beta1.ComponentDefinition) { d.Spec.Version = "1.0.0" })
	require.True(t, resp.Allowed, "%v", resp.Result)
	require.Len(t, resp.Warnings, 1)
	require.Contains(t, resp.Warnings[0], "has no #Nope")
	require.Contains(t, resp.Warnings[0], "fix it before changing the template")

	for name, refused := range map[string]admission.Response{
		"created":          save(admissionv1.Create, func(*v1beta1.ComponentDefinition) {}),
		"template changed": save(admissionv1.Update, func(d *v1beta1.ComponentDefinition) { d.Spec.Schematic.CUE.Template += "\n// changed\n" }),
	} {
		require.False(t, refused.Allowed, name)
		require.Contains(t, refused.Result.Message, "has no #Nope", name)
	}

	resp = save(admissionv1.Update, func(d *v1beta1.ComponentDefinition) { d.Spec.Version = "one" })
	require.False(t, resp.Allowed, "every other check still applies")
	require.NotContains(t, resp.Result.Message, "#Nope")
}

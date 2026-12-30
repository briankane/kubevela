/*
Copyright 2023 The KubeVela Authors.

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
	"testing"

	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

func TestOnlyTheWebhookSaysWhoChangedAType(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	h := &MutatingHandler{skipUsers: []string{"vela-core"}, Decoder: admission.NewDecoder(s)}
	app := func(typ string, annotations map[string]string) *v1beta1.Application {
		return &v1beta1.Application{TypeMeta: metav1.TypeMeta{APIVersion: "core.oam.dev/v1beta1", Kind: "Application"},
			ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop", Annotations: annotations},
			Spec:       v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "db", Type: typ}}}}
	}
	by := func(who string) map[string]string {
		return map[string]string{oam.AnnotationComponentTypeChangedBy: `{"db":"` + who + `"}`}
	}
	for name, tc := range map[string]struct {
		who     string
		was, is *v1beta1.Application
		off     bool
		changed string
	}{
		"whoever changes it is":                   {who: "ann", was: app("a", nil), is: app("b", nil), changed: "ann"},
		"and may not name another":                {who: "ann", was: app("a", nil), is: app("b", by("bob")), changed: "ann"},
		"nor in a new Application":                {who: "ann", is: app("b", by("bob"))},
		"KubeVela keeps who it writes for":        {who: "vela-core", was: app("a", by("ann")), is: app("b", by("ann")), changed: "ann"},
		"nobody is on record with Operations off": {who: "ann", was: app("a", nil), is: app("b", nil), off: true},
	} {
		t.Run(name, func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, !tc.off)
			_, got := mutated(t, h, tc.who, tc.was, tc.is)
			require.Equal(t, tc.changed, operation.TypeChangedBy(got, "db"))
		})
	}

	t.Run("leaving the record out does not make it run as another", func(t *testing.T) {
		featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
		featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateApplication, true)
		was := app("a", by("ann"))
		was.Annotations[oam.AnnotationApplicationUsername] = "ann"
		was.Annotations[oam.AnnotationApplicationIdentitySignature] = "signed"
		is := app("a", map[string]string{oam.AnnotationApplicationUsername: "ann", oam.AnnotationApplicationIdentitySignature: "signed"})
		_, got := mutated(t, h, "bob", was, is)
		require.Equal(t, "ann", got.Annotations[oam.AnnotationApplicationUsername])
		require.Equal(t, "signed", got.Annotations[oam.AnnotationApplicationIdentitySignature])
		require.Equal(t, "ann", operation.TypeChangedBy(got, "db"))
	})
}

// mutated is what h makes of who creating is, or updating was to it.
func mutated(t *testing.T, h *MutatingHandler, who string, was, is *v1beta1.Application) (admission.Response, *v1beta1.Application) {
	raw, err := json.Marshal(is)
	require.NoError(t, err)
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Create, UserInfo: authv1.UserInfo{Username: who}, Object: runtime.RawExtension{Raw: raw}}}
	if was != nil {
		old, err := json.Marshal(was)
		require.NoError(t, err)
		req.Operation, req.OldObject = admissionv1.Update, runtime.RawExtension{Raw: old}
	}
	resp := h.Handle(context.Background(), req)
	require.True(t, resp.Allowed, resp.Result)
	if len(resp.Patches) > 0 {
		patch, err := json.Marshal(resp.Patches)
		require.NoError(t, err)
		p, err := jsonpatch.DecodePatch(patch)
		require.NoError(t, err)
		raw, err = p.Apply(raw)
		require.NoError(t, err)
	}
	got := &v1beta1.Application{}
	require.NoError(t, json.Unmarshal(raw, got))
	return resp, got
}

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
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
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
		return map[string]string{oam.AnnotationComponentTypeChangedBy: `{"db":"` + who + `"}`, oam.AnnotationComponentChangedBy: `{"db":"` + who + `"}`}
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
			require.Equal(t, tc.changed, operation.ChangedBy(got, "db"))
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

func TestOnlyTheWebhookSaysWhoTookAComponentOut(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	h := &MutatingHandler{skipUsers: []string{"vela-core"}, Decoder: admission.NewDecoder(s)}
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	claims := map[string]string{oam.AnnotationComponentRemovedBy: `{"db":{"user":"cat"}}`, oam.AnnotationPlacementChangedBy: "cat"}
	app := func(annotations map[string]string, components ...string) *v1beta1.Application {
		out := &v1beta1.Application{TypeMeta: metav1.TypeMeta{APIVersion: "core.oam.dev/v1beta1", Kind: "Application"},
			ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop", Annotations: annotations}}
		for _, name := range components {
			out.Spec.Components = append(out.Spec.Components, common.ApplicationComponent{Name: name, Type: "webservice"})
		}
		return out
	}
	_, made := mutated(t, h, "ann", nil, app(claims, "web"))
	require.NotContains(t, made.Annotations, oam.AnnotationComponentRemovedBy)
	require.NotContains(t, made.Annotations, oam.AnnotationPlacementChangedBy)

	is := app(claims, "web")
	is.Spec.Policies = []v1beta1.AppPolicy{{Name: "west", Type: "topology"}}
	_, got := mutated(t, h, "ann", app(nil, "web", "db"), is)
	require.Equal(t, "ann", operation.TakenOutBy(got, operation.Left{Component: "db"}).User)
	require.Equal(t, "ann", got.Annotations[oam.AnnotationPlacementChangedBy])

	_, kept := mutated(t, h, "vela-core", got, got.DeepCopy())
	require.Equal(t, got.Annotations, kept.Annotations)
}

func TestOnlyTheWebhookSaysWhoMovedAnAddon(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	h := &MutatingHandler{skipUsers: []string{"vela-core"}, Decoder: admission.NewDecoder(s)}
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	addon := func(version string, annotations map[string]string) *v1beta1.Application {
		return &v1beta1.Application{TypeMeta: metav1.TypeMeta{APIVersion: "core.oam.dev/v1beta1", Kind: "Application"},
			ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-kafka", Annotations: annotations, Labels: map[string]string{oam.LabelAddonVersion: version}}}
	}
	claim := map[string]string{oam.AnnotationVersionChangedBy: `{"user":"cat"}`}
	_, made := mutated(t, h, "ann", nil, addon("1.0.0", claim))
	require.Nil(t, operation.VersionChangedBy(made))
	_, moved := mutated(t, h, "ann", addon("1.0.0", nil), addon("2.0.0", claim))
	require.Equal(t, "ann", operation.VersionChangedBy(moved).User)
	require.NotNil(t, operation.VersionChangedBy(moved).Time)
	_, kept := mutated(t, h, "bob", moved, addon("2.0.0", nil))
	require.Equal(t, "ann", operation.VersionChangedBy(kept).User, "bob moved nothing")
	_, own := mutated(t, h, "vela-core", moved, addon("3.0.0", moved.Annotations))
	require.Nil(t, operation.VersionChangedBy(own), "KubeVela moved it")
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

func TestAChangeOfTypeNeedsAMigration(t *testing.T) {
	const old, now = "aws/v1/bucket", "aws/v2/bucket"
	app := func(typ string) *v1beta1.Application {
		a := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop", UID: "shop"}}
		if typ != "" {
			a.Spec.Components = []common.ApplicationComponent{{Name: "web", Type: "webservice"}, {Name: "files", Type: typ}}
		}
		return a
	}
	rev := func(name, typ string, done bool) client.Object {
		r := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: name, Labels: map[string]string{oam.LabelAppName: "shop"}}}
		r.Spec.Application = *app(typ)
		if done {
			r.Status.Succeeded = true
			r.Status.Workflow = &common.WorkflowStatus{EndTime: metav1.Now()}
		}
		return r
	}
	root := func() *v1beta1.ResourceTracker {
		rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "root", Labels: map[string]string{
			oam.LabelAppName: "shop", oam.LabelAppNamespace: "prod", oam.LabelAppUID: "shop"}}}
		rt.Spec.Type = v1beta1.ResourceTrackerTypeRoot
		return rt
	}
	deployed := root()
	mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: "files"}}
	mr.APIVersion, mr.Kind, mr.Namespace, mr.Name = "v1", "ConfigMap", "prod", "files"
	deployed.Spec.ManagedResources = []v1beta1.ManagedResource{mr}
	composed := root()
	composed.Spec.Compositions = []v1beta1.CompositionEntry{{Path: "files", Type: old, Cluster: "local"}}
	moves := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "move"}}
	moves.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "aws/v1/*", To: now, Leftovers: v2alpha1.OperationLeftoversKeep}}
	addon := app(old)
	addon.Namespace, addon.Labels = "vela-system", map[string]string{oam.LabelAddonName: "shop"}

	const refused = "a component can't change from aws/v1/bucket to aws/v2/bucket, as no migration covers it"
	for name, tc := range map[string]struct {
		was, is     *v1beta1.Application
		objs        []client.Object
		off, noRevs bool
		says        string
	}{
		"nothing covers it":                {was: app(old), is: app(now), objs: []client.Object{deployed}, says: refused},
		"nothing covers it, pinned":        {was: app(old + "@v1"), is: app(now + "@v3"), objs: []client.Object{deployed}, says: refused},
		"nothing covers it, a composition": {was: app(old), is: app(now), objs: []client.Object{composed}, says: refused},
		"a template covers it":             {was: app(old), is: app(now), objs: []client.Object{deployed, moves}},
		"another version of the same":      {was: app(old + "@v1"), is: app(old + "@v2"), objs: []client.Object{deployed}},
		"nothing of it is deployed":        {was: app(old), is: app(now)},
		"a new component":                  {was: app(""), is: app(now), objs: []client.Object{root()}},
		"removed and back before it went":  {was: app(""), is: app(now), objs: []client.Object{deployed, rev("shop-v1", old, true)}, says: refused},
		"back half way":                    {was: app(now), is: app(old), objs: []client.Object{deployed, rev("shop-v1", old, true), rev("shop-v2", now, false)}},
		"past it half way":                 {was: app("x"), is: app(now), objs: []client.Object{deployed, rev("shop-v1", old, true), rev("shop-v2", "x", false)}, says: refused},
		"Operations are off":               {was: app(old), is: app(now), objs: []client.Object{deployed}, off: true},
		"the hub keeps no revisions":       {was: app(old), is: app(now), objs: []client.Object{deployed}, noRevs: true},
		"an addon's":                       {was: addon, is: app(now), objs: []client.Object{deployed}},
	} {
		t.Run(name, func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, !tc.off)
			s := runtime.NewScheme()
			require.NoError(t, v1beta1.AddToScheme(s))
			require.NoError(t, v2alpha1.AddToScheme(s))
			var objs []client.Object
			for _, o := range tc.objs {
				objs = append(objs, o.DeepCopyObject().(client.Object))
			}
			h := &ValidatingHandler{Client: fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).Build(), KeepsNoRevisions: tc.noRevs}
			errs := h.validateTypeChanges(context.Background(), tc.is, tc.was)
			if tc.says == "" {
				require.Empty(t, errs)
				return
			}
			require.Len(t, errs, 1)
			require.Equal(t, "spec.components[1].type", errs[0].Field)
			require.Contains(t, errs[0].Detail, tc.says)
		})
	}
}

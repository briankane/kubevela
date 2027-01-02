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

package views

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	authenticationv1 "k8s.io/api/authentication/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// holds is the access of everyone who asks, as "<verb> <resource>".
type holds map[string]bool

func (h holds) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	return access.Decision{Allowed: h[r.Verb+" "+r.Resource]}, nil
}

func TestAnOperationReviewSaysWhatSomebodyMayAsk(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	ctx := context.Background()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "move-store"},
		Spec: v2alpha1.OperationSpec{Template: "copy", Clusters: []string{"local", "eu"}},
		Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system", Name: "copy"},
			Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local"}, {Cluster: "eu", Phase: workflowv1alpha1.WorkflowStateSucceeded}}}}
	writes := func(what string) error { t.Fatalf("a review must write nothing: %s", what); return nil }
	hub := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(op).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(context.Context, client.WithWatch, client.Object, ...client.CreateOption) error {
			return writes("create")
		},
		Update: func(context.Context, client.WithWatch, client.Object, ...client.UpdateOption) error {
			return writes("update")
		},
		Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
			return writes("patch")
		},
		SubResourcePatch: func(context.Context, client.Client, string, client.Object, client.Patch, ...client.SubResourcePatchOption) error {
			return writes("status")
		},
		SubResourceUpdate: func(context.Context, client.Client, string, client.Object, ...client.SubResourceUpdateOption) error {
			return writes("status")
		},
	}).Build()
	ask := func(may holds, spec views.OperationReviewSpec) (*views.OperationReview, error) {
		return (&OperationReviewer{Client: hub, Live: hub, Decider: may}).Answer(ctx, "shop", &views.OperationReview{Spec: spec}, authenticationv1.UserInfo{Username: "alice"})
	}
	reads := holds{"get operations": true}
	runs := holds{"get operations": true, "patch operations/status": true, "invoke operationtemplates": true, "operate virtualclusters": true}

	got, err := ask(runs, views.OperationReviewSpec{Operation: "move-store"})
	require.NoError(t, err)
	byAction := map[string]views.OperationReviewAction{}
	for _, a := range got.Status.Actions {
		byAction[a.Action] = a
	}
	require.Len(t, byAction, 6)
	require.Equal(t, "alice may not approve OperationTemplate vela-system/copy: no role they hold grants approve on operationtemplates vela-system.copy in shop", byAction["approve"].Reason)
	require.Equal(t, views.OperationReviewAction{Action: "suspend", Reason: "operation move-store is Failed, and only a Running one can be suspended"}, byAction["suspend"])
	restart := byAction["restart"]
	require.True(t, restart.Allowed)
	require.True(t, restart.NeedsForce)
	require.Contains(t, restart.Reason, "needs force")
	require.Equal(t, []views.OperationReviewCause{{Type: "OperationSucceeded", Cluster: "eu", Message: "it has Succeeded"}}, restart.Causes)

	got, err = ask(runs, views.OperationReviewSpec{Operation: "move-store", Request: &views.OperationReviewRequest{Action: "restart", Cluster: "local"}})
	require.NoError(t, err)
	require.Equal(t, []views.OperationReviewAction{{Action: "restart", Allowed: true}}, got.Status.Actions)

	got, err = ask(reads, views.OperationReviewSpec{Operation: "move-store"})
	require.NoError(t, err)
	require.Len(t, got.Status.Actions, 6)
	for _, a := range got.Status.Actions {
		require.False(t, a.Allowed, a.Action)
		require.Contains(t, a.Reason, "alice may not ask anything of Operation move-store")
	}

	_, hidden := ask(holds{}, views.OperationReviewSpec{Operation: "move-store"})
	require.True(t, apierrors.IsNotFound(hidden), hidden)
	_, none := ask(runs, views.OperationReviewSpec{Operation: "other"})
	require.True(t, apierrors.IsNotFound(none), none)

	for _, spec := range []views.OperationReviewSpec{{}, {Operation: "move-store", Request: &views.OperationReviewRequest{Action: "explode"}}} {
		_, err = ask(runs, spec)
		require.True(t, apierrors.IsBadRequest(err), err)
	}
}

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
package v2definition

import (
	"context"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func stepDefinition(body string) *v2alpha1.Definition {
	return &v2alpha1.Definition{
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "restart", UID: "u1"},
		Spec: v2alpha1.DefinitionSpec{Role: "#WorkflowStep", Name: "restart", Body: body,
			Header: &runtime.RawExtension{Raw: []byte(`{"type":"workflow-step","description":"Restarts."}`)}, Params: []v2alpha1.DefinitionParam{}},
	}
}

// A Definition's revisions are recorded as a legacy definition's are: one
// for each spec it has had, the newest as its latestRevision.
func TestADefinitionsRevisionsAreRecorded(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	d := stepDefinition("{}")
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(d).WithStatusSubresource(&v2alpha1.Definition{}).Build()
	r := &Reconciler{Client: cli, record: event.NewNopRecorder(), defRevLimit: 10}
	req := ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "vela-system", Name: "restart"}}
	ctx := context.Background()

	reconcile := func() *v2alpha1.Definition {
		_, err := r.Reconcile(ctx, req)
		require.NoError(t, err)
		got := &v2alpha1.Definition{}
		require.NoError(t, cli.Get(ctx, req.NamespacedName, got))
		return got
	}
	got := reconcile()
	require.NotNil(t, got.Status.LatestRevision, "%+v", got.Status.Conditions)
	require.Equal(t, "restart-v1", got.Status.LatestRevision.Name)
	rev := &v1beta1.DefinitionRevision{}
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "restart-v1"}, rev))
	require.Equal(t, common.DefinitionV2Type, rev.Spec.DefinitionType)
	require.Equal(t, "{}", rev.Spec.Definition.Spec.Body)
	require.Equal(t, "restart", rev.Labels[oam.LabelV2DefinitionName])

	require.Equal(t, "restart-v1", reconcile().Status.LatestRevision.Name, "the same spec is the same revision")

	got.Spec.Body = `{x: 1}`
	require.NoError(t, cli.Update(ctx, got))
	require.Equal(t, "restart-v2", reconcile().Status.LatestRevision.Name)
	revs := &v1beta1.DefinitionRevisionList{}
	require.NoError(t, cli.List(ctx, revs, client.InNamespace("vela-system")))
	require.Len(t, revs.Items, 2)
}

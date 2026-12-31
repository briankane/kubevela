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
package access

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

type held map[string]bool

func (h held) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	return access.Decision{Allowed: h[r.Name]}, nil
}

func TestADefinitionSaysWhatItsHomeLacks(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	schematic := &common.Schematic{CUE: &common.CUE{Template: "import \"vela/kube\"\nx: kube.#Apply & {}"}}
	at := func(ns string) metav1.ObjectMeta { return metav1.ObjectMeta{Namespace: ns, Name: "save"} }
	own := &v1beta1.WorkflowStepDefinition{ObjectMeta: at("payments-api"), Spec: v1beta1.WorkflowStepDefinitionSpec{Schematic: schematic}}
	own.Status.SetConditions(condition.ReconcileSuccess())
	hubs := &v1beta1.WorkflowStepDefinition{ObjectMeta: at("vela-system"), Spec: v1beta1.WorkflowStepDefinitionSpec{Schematic: schematic}}
	trait := &v1beta1.TraitDefinition{ObjectMeta: at("payments-api"), Spec: v1beta1.TraitDefinitionSpec{Schematic: &common.Schematic{CUE: &common.CUE{Template: "patch: {}"}}}}
	c := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithStatusSubresource(own, trait).WithObjects(own, hubs, trait,
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
	).Build()
	holds := held{}
	r := &DefinitionAccess{Client: c, Decider: holds}
	pass := func() condition.Condition {
		t.Helper()
		_, err := r.Reconcile(context.Background(), reconcile.Request{})
		require.NoError(t, err)
		got := &v1beta1.WorkflowStepDefinition{}
		require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(own), got))
		require.Equal(t, corev1.ConditionTrue, got.Status.GetCondition(condition.TypeSynced).Status, "what is not ours is left alone")
		return got.Status.GetCondition(AccessGranted)
	}

	got := pass()
	require.Equal(t, corev1.ConditionFalse, got.Status)
	require.Equal(t, "project payments/api may not use vela/kube.#Apply: ask an admin of its Tenant for access", got.Message)
	require.Equal(t, got, pass(), "said once, it is not written again")

	access.AccessMode = access.ModeAudit
	require.Equal(t, condition.ConditionReason("WouldBeRefused"), pass().Reason)
	access.AccessMode = access.ModeEnforce

	holds["vela/kube.#Apply"] = true
	got = pass()
	require.Equal(t, corev1.ConditionTrue, got.Status)
	require.Empty(t, got.Message)

	gotTrait, gotHubs := &v1beta1.TraitDefinition{}, &v1beta1.WorkflowStepDefinition{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(trait), gotTrait))
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(hubs), gotHubs))
	require.Empty(t, gotTrait.Status.Conditions, "one that never lacked any has none")
	require.Empty(t, gotHubs.Status.Conditions)
}

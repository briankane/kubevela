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

package clusterblueprint

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// exported has Operations enabled, and a template for the removal of e's cluster alone, since vela-system is every test's.
func (e *env) exported() *v2alpha1.OperationTemplate {
	e.Helper()
	ctx := context.Background()
	e.r.Operations = true
	require.NoError(e, client.IgnoreAlreadyExists(e.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}})))
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["test"] = e.ns })
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "export-" + e.ns}}
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"test": e.ns}},
		Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "offboarding"}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: operation.RemoveStepType}}}
	e.create(tmpl)
	e.Cleanup(func() { _ = admin.Delete(ctx, tmpl) })
	return tmpl
}

func (e *env) removals() []v2alpha1.Operation {
	e.Helper()
	var list v2alpha1.OperationList
	require.NoError(e, e.List(context.Background(), &list, client.InNamespace(e.ns)))
	return list.Items
}

// ends has the one Operation of the removal be in phase.
func (e *env) ends(phase v2alpha1.OperationPhase, change func(*v2alpha1.Operation)) {
	e.Helper()
	ops := e.removals()
	require.Len(e, ops, 1)
	ops[0].Status.Phase = phase
	if change != nil {
		change(&ops[0])
	}
	require.NoError(e, e.Status().Update(context.Background(), &ops[0]))
}

func (e *env) held() (metav1.ConditionStatus, string) {
	e.Helper()
	c := meta.FindStatusCondition(e.spoke().Status.Conditions, tenancy.ConditionRemovalHeld)
	if c == nil {
		return "", ""
	}
	return c.Status, c.Reason
}

func (e *env) isGone() bool {
	e.Helper()
	err := e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: e.ns}, &v1beta1.SpokeCluster{})
	require.NoError(e, client.IgnoreNotFound(err))
	return apierrors.IsNotFound(err)
}

func removing(op *v2alpha1.Operation) {
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: op.Spec.Clusters[0], Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
		StepStatus: workflowv1alpha1.StepStatus{ID: "s", Name: "remove", Type: operation.RemoveStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}}}
}

func skipped(op *v2alpha1.Operation) {
	op.Status.Skipped = &v2alpha1.OperationSkipped{By: "ann", Time: metav1.Now()}
}

// A cluster that is destroyed with its SpokeCluster keeps its planes until its Operation has got to the step that lets it go.
func TestARemovalHoldsTheClusterAndItsPlanes(t *testing.T) {
	e := provisioned(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.exported()
	e.once()
	require.Contains(t, e.spoke().Finalizers, v1beta1.SpokeClusterRemovalFinalizer)
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	for range 3 {
		e.once()
	}
	ops := e.removals()
	require.Len(t, ops, 1)
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: e.ns}, ops[0].Spec.Target)
	is := ops[0].Spec.Removal
	require.Equal(t, e.spoke().UID, is.UID)
	require.True(t, is.Cluster.Destroyed)
	require.Equal(t, e.ns, is.Cluster.Labels["test"])
	require.Equal(t, "std", is.Cluster.Blueprint.Name)
	status, reason := e.held()
	require.Equal(t, metav1.ConditionTrue, status)
	require.Equal(t, tenancy.RemovalWaitingForOperation, reason)
	require.Equal(t, "deletion blocked: waits for Operation "+e.ns+"/"+ops[0].Name, e.spoke().Status.Health.Message)
	require.Nil(t, e.cm("cni").DeletionTimestamp)

	e.ends(v2alpha1.OperationPhaseFailed, nil)
	e.once()
	_, reason = e.held()
	require.Equal(t, tenancy.RemovalOperationFailed, reason)
	require.Nil(t, e.cm("cni").DeletionTimestamp, "a failed export takes nothing down")
	require.Len(t, e.removals(), 1)

	e.ends(v2alpha1.OperationPhaseRunning, removing)
	e.once()
	require.NotContains(t, e.spoke().Finalizers, v1beta1.SpokeClusterRemovalFinalizer)
	status, _ = e.held()
	require.Equal(t, metav1.ConditionFalse, status)
	// It failed after it let go, when some of the cluster is gone.
	e.ends(v2alpha1.OperationPhaseFailed, func(op *v2alpha1.Operation) { op.Status.Workflows = nil })
	e.goes()
}

// A cluster that is only detached is held as one that is destroyed, with a blueprint or without.
func TestARemovalHoldsAClusterThatIsDetached(t *testing.T) {
	e := start(t)
	e.exported()
	e.once()
	require.Equal(t, []string{v1beta1.SpokeClusterRemovalFinalizer}, e.spoke().Finalizers)
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.False(t, e.isGone())
	require.False(t, e.removals()[0].Spec.Removal.Cluster.Destroyed)
	e.ends(v2alpha1.OperationPhaseFailed, skipped)
	e.once()
	require.True(t, e.isGone())
}

func TestWhatARemovalWaitsForBeforeItsOperation(t *testing.T) {
	e := provisioned(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.exported()
	e.once()
	e.claims = []corev1.PersistentVolumeClaim{{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}}
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.Contains(t, e.spoke().Status.Health.Message, "data would be lost")
	require.Empty(t, e.removals(), "it is not going yet")
	e.claims = nil
	e.once()
	require.Len(t, e.removals(), 1)
}

func TestARemovalNothingHolds(t *testing.T) {
	for name, tc := range map[string]struct{ change func(e *env) }{
		"no-template": {func(e *env) {
			e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["test"] = "another" })
		}},
		"never-reached": {func(e *env) { e.connected(v1beta1.ConnectionStateUnknown) }},
		"turned-off":    {func(e *env) { e.r.Operations = false }},
		"namespace-going": {func(e *env) {
			require.NoError(e, e.Delete(context.Background(), &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: e.ns}}))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			e := start(t)
			e.exported()
			e.once()
			tc.change(e)
			require.NoError(t, e.Delete(context.Background(), e.spoke()))
			e.once()
			require.True(t, e.isGone())
			require.Empty(t, e.removals())
		})
	}
}

// Only a cluster whose deletion some template is for needs KubeVela's core controller to be deleted.
func TestWhichClustersHaveTheRemovalFinalizer(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.r.Operations = true
	has := func(want bool, why string) {
		t.Helper()
		e.once()
		require.Equal(t, want, controllerutil.ContainsFinalizer(e.spoke(), v1beta1.SpokeClusterRemovalFinalizer), why)
	}
	has(false, "no template")
	tmpl := e.exported()
	require.Contains(t, e.r.heldBy(ctx, tmpl), reconcile.Request{NamespacedName: client.ObjectKeyFromObject(e.spoke())})
	has(true, "one for it")
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["test"] = "another" })
	has(false, "one for others")
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["test"] = e.ns })
	has(true, "for it again")
	e.r.Operations = false
	has(false, "Operations turned off")
	e.r.Operations = true
	has(true, "turned on")
	require.NoError(t, e.Delete(ctx, tmpl))
	has(false, "the template is gone")

	tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication
	require.Empty(t, e.r.heldBy(ctx, tmpl))
	tmpl.Spec.Attach.Scope, tmpl.Namespace = v2alpha1.OperationAttachScopeCluster, e.ns
	require.Empty(t, e.r.heldBy(ctx, tmpl))
}

func TestARemovalTwoTemplatesAreFor(t *testing.T) {
	e := start(t)
	tmpl := e.exported()
	e.once()
	again := tmpl.DeepCopy()
	again.ObjectMeta = metav1.ObjectMeta{Namespace: tmpl.Namespace, Name: "again-" + e.ns}
	e.create(again)
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	_, reason := e.held()
	require.Equal(t, tenancy.RemovalOperationRefused, reason)
	require.Contains(t, e.spoke().Status.Health.Message, "more than one OperationTemplate")
	require.NoError(t, e.Delete(context.Background(), again))
	e.once()
	require.Len(t, e.removals(), 1)
	_, reason = e.held()
	require.Equal(t, tenancy.RemovalWaitingForOperation, reason)
}

func TestWhichClusterAnOperationRemoves(t *testing.T) {
	op := operation.NewRemoval("export", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"}, v2alpha1.OperationRemoved{Namespace: "infra", Cluster: &v2alpha1.OperationRemovedCluster{}})
	require.Equal(t, client.ObjectKey{Namespace: "infra", Name: "eu"}, removedCluster(context.Background(), op)[0].NamespacedName)
	op.Spec.Removal.Cluster = nil
	require.Empty(t, removedCluster(context.Background(), op))
}

/*
 Copyright 2026. The KubeVela Authors.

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

package tenancy

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func goodbye(name string, scope v2alpha1.OperationAttachScope) *v2alpha1.OperationTemplate {
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: scope, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "offboarding"}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: operation.RemoveStepType}}}
	return tmpl
}

func (e *setupEnv) remove(o client.Object) types.UID {
	e.t.Helper()
	require.NoError(e.t, e.admin.Get(context.Background(), client.ObjectKeyFromObject(o), o))
	require.NoError(e.t, e.admin.Delete(context.Background(), o))
	e.pass()
	return o.GetUID()
}

func (e *setupEnv) gone(o client.Object) {
	e.t.Helper()
	err := e.admin.Get(context.Background(), client.ObjectKeyFromObject(o), o)
	require.True(e.t, apierrors.IsNotFound(err), "%s is still there: %v", o.GetName(), err)
}

func (e *setupEnv) held(o client.Object) *metav1.Condition {
	e.t.Helper()
	require.NoError(e.t, e.admin.Get(context.Background(), client.ObjectKeyFromObject(o), o))
	return meta.FindStatusCondition(*tenancy.RemovalConditions(o), tenancy.ConditionRemovalHeld)
}

// removal is the Operation of a removal, or nil.
func (e *setupEnv) removal(target v2alpha1.OperationTarget, uid types.UID) *v2alpha1.Operation {
	e.t.Helper()
	op := operation.NewRemoval("", target, v2alpha1.OperationRemoved{UID: uid})
	err := e.admin.Get(context.Background(), client.ObjectKeyFromObject(op), op)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(e.t, err)
	return op
}

func (e *setupEnv) say(op *v2alpha1.Operation, status v2alpha1.OperationStatus) {
	e.t.Helper()
	require.NoError(e.t, e.admin.Get(context.Background(), client.ObjectKeyFromObject(op), op))
	op.Status = status
	require.NoError(e.t, e.admin.Status().Update(context.Background(), op))
	e.pass()
}

func atRemove() v2alpha1.OperationStatus {
	step := workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "r", Name: "remove", Type: operation.RemoveStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}
	return v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: step}}}}}
}

func TestARemovalWaitsForItsOperation(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	e := startSetup(t)
	ctx := context.Background()
	tenant := func(name string) *v1alpha1.Tenant { return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}} }
	project := func(tenant, name string) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace(tenant), Name: name}}
	}
	ofTenant := func(name string) v2alpha1.OperationTarget {
		return v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: name}
	}
	ofProject := func(tenant, name string) v2alpha1.OperationTarget {
		return v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: tenant, Name: name}
	}
	terminating := func(ns string) bool { return e.namespace(ns).DeletionTimestamp != nil }

	admins := []v1alpha1.TenantAdmin{{Subject: group("leads")}}
	acme := tenant("acme")
	acme.Spec = v1alpha1.TenantSpec{AllowedDestinations: anywhere("local"), DeletionPolicy: v1alpha1.DeletionPolicyDelete, Admins: admins}
	acme.Spec.Attributes = map[string]string{"tier": "gold"}
	payments := tenant("payments")
	payments.Spec = v1alpha1.TenantSpec{Parent: "acme", AllowedDestinations: anywhere("local"), DeletionPolicy: v1alpha1.DeletionPolicyDelete, Admins: admins}
	api := project("payments", "api")
	api.Spec.AllowedDestinations = []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-api-dev"}}}
	e.create(plane("quotas", "2.0.0", `{cpu: *"20" | string}`, v1alpha1.PlaneScopes{
		Project: scope(cm("limits", `{}`)), Destination: scope(cm("quota", `{"data":{"cpu":"$(parameter.cpu)"}}`))}),
		blueprint("standard", "1.0.0", inBlueprint("quotas", "2.0.0")),
		acme, payments, api, project("payments", "web"), project("payments", "old"), project("payments", "gone"), project("payments", "lost"))
	e.follow("standard")
	e.pass()
	require.NotNil(t, e.cm("payments-api", "limits"))
	require.NotNil(t, e.cm("payments-api-dev", "quota"))

	// stands is that all that was made for payments/api is as it was.
	stands := func(t *testing.T) {
		t.Helper()
		require.False(t, terminating("payments-api"))
		require.NotEmpty(t, e.bindings("payments-api")["vela-project-admin"], "people keep their access")
		require.Contains(t, e.bindings("payments-api-dev"), tenancy.DestinationBinding("payments-api"))
		require.NotNil(t, e.cm("payments-api", "limits"), "the planes stay")
		require.NotNil(t, e.cm("payments-api-dev", "quota"))
		require.Equal(t, "payments", e.namespace("payments-api").Labels[tenancy.LabelTenant])
	}

	t.Run("with no template for it, it goes", func(t *testing.T) {
		uid := e.remove(project("payments", "gone"))
		e.gone(project("payments", "gone"))
		require.Nil(t, e.removal(ofProject("payments", "gone"), uid))
		require.True(t, terminating("payments-gone"))
	})

	e.create(goodbye("bye-project", v2alpha1.OperationAttachScopeProject), goodbye("bye-tenant", v2alpha1.OperationAttachScopeTenant))

	t.Run("nothing goes before the Tenant controller has decided", func(t *testing.T) {
		require.NoError(t, e.admin.Delete(ctx, e.project("payments/api")))
		_, err := e.setup.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Name: "payments"}})
		require.NoError(t, err)
		stands(t)
	})

	t.Run("a project is held, and stays as it is", func(t *testing.T) {
		e.pass()
		c := e.held(project("payments", "api"))
		require.NotNil(t, c)
		require.Equal(t, metav1.ConditionTrue, c.Status)
		require.Equal(t, tenancy.RemovalWaitingForOperation, c.Reason)
		stands(t)

		p := e.project("payments/api")
		op := e.removal(ofProject("payments", "api"), p.UID)
		require.NotNil(t, op)
		require.Equal(t, "bye-project", op.Spec.Template)
		require.Equal(t, []string{"acme", "payments"}, op.Spec.Removal.TenantPath)
		require.Equal(t, "payments-api", op.Spec.Removal.Namespace)
		require.Len(t, op.Spec.Removal.Projects, 1)
		require.Equal(t, "payments-api", op.Spec.Removal.Projects[0].Namespace)
	})

	t.Run("its own annotations do not let it go", func(t *testing.T) {
		for _, by := range []string{tenancy.AnnotationEndWith, tenancy.AnnotationMovedTo} {
			p := e.project("payments/api")
			p.Annotations = map[string]string{by: "Delete"}
			require.NoError(t, e.admin.Update(ctx, p))
			e.pass()
			require.Equal(t, metav1.ConditionTrue, e.held(p).Status, by)
			stands(t)
		}
		p := e.project("payments/api")
		p.Annotations = nil
		require.NoError(t, e.admin.Update(ctx, p))
	})

	t.Run("a failed Operation holds it, and one that is skipped does not", func(t *testing.T) {
		p := e.project("payments/api")
		op := e.removal(ofProject("payments", "api"), p.UID)
		e.say(op, v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed})
		c := e.held(p)
		require.Equal(t, metav1.ConditionTrue, c.Status)
		require.Equal(t, tenancy.RemovalOperationFailed, c.Reason)
		require.Contains(t, c.Message, op.Name)
		stands(t)

		now := metav1.Now()
		e.say(op, v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Skipped: &v2alpha1.OperationSkipped{By: "ann", Time: now}})
		e.gone(p)
		require.True(t, terminating("payments-api"))
		require.Nil(t, e.cm("payments-api-dev", "quota"))
	})

	t.Run("it goes at the step that removes it", func(t *testing.T) {
		uid := e.remove(project("payments", "web"))
		require.False(t, terminating("payments-web"))
		e.say(e.removal(ofProject("payments", "web"), uid), atRemove())
		e.gone(project("payments", "web"))
		require.True(t, terminating("payments-web"))
	})

	t.Run("what was let go is not held again", func(t *testing.T) {
		p := e.project("payments/old")
		p.Finalizers = append(p.Finalizers, "test.oam.dev/stay")
		require.NoError(t, e.admin.Update(ctx, p))
		uid := e.remove(project("payments", "old"))
		op := e.removal(ofProject("payments", "old"), uid)
		e.say(op, atRemove())
		require.Equal(t, metav1.ConditionFalse, e.held(p).Status)
		e.say(op, v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed})
		require.Equal(t, metav1.ConditionFalse, e.held(p).Status)
		require.Equal(t, tenancy.RemovalReleased, e.held(p).Reason)
		p.Finalizers = nil
		require.NoError(t, e.admin.Update(ctx, p))
		e.gone(p)
	})

	t.Run("an Operation that only has the name does not let it go", func(t *testing.T) {
		p := e.project("payments/lost")
		other := operation.NewRemoval("bye-project", ofProject("payments", "lost"), v2alpha1.OperationRemoved{UID: p.UID})
		other.Spec.Removal, other.Spec.Target, other.Spec.Retention = nil, nil, nil
		e.create(other)
		e.say(other, v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded})
		e.remove(p)
		require.Equal(t, tenancy.RemovalOperationRefused, e.held(p).Reason)
		require.NoError(t, e.admin.Delete(ctx, other))
		e.pass()
		require.Equal(t, tenancy.RemovalWaitingForOperation, e.held(p).Reason)
	})

	t.Run("a Tenant waits for what was deleted by itself", func(t *testing.T) {
		e.create(project("payments", "last"))
		e.pass()
		uid := e.remove(tenant("payments"))
		c := e.held(tenant("payments"))
		require.Equal(t, tenancy.RemovalWaitingForOthers, c.Reason)
		require.Contains(t, c.Message, "project lost")
		require.Nil(t, e.removal(ofTenant("payments"), uid))

		up := e.remove(tenant("acme"))
		c = e.held(tenant("acme"))
		require.Equal(t, tenancy.RemovalWaitingForOthers, c.Reason)
		require.Contains(t, c.Message, "Tenant payments")
		require.Nil(t, e.removal(ofTenant("acme"), up))

		lost := e.project("payments/lost")
		e.say(e.removal(ofProject("payments", "lost"), lost.UID), v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded})
		e.gone(lost)
		require.Equal(t, tenancy.RemovalWaitingForOperation, e.held(tenant("payments")).Reason)
		op := e.removal(ofTenant("payments"), uid)
		require.NotNil(t, op)
		require.Equal(t, "bye-tenant", op.Spec.Template)
		require.Len(t, op.Spec.Removal.Projects, 1)
		require.Equal(t, "last", op.Spec.Removal.Projects[0].Name)
		require.Nil(t, e.project("payments/last").DeletionTimestamp, "its projects stay with it")
		require.NotNil(t, e.cm("payments-last", "limits"))
		require.NotEmpty(t, e.bindings("payments-last"))
		require.Nil(t, e.removal(ofTenant("acme"), up), "the one above still waits")
	})

	t.Run("and takes its projects with it, which run none of their own", func(t *testing.T) {
		p, uid := e.project("payments/last"), e.tenant("payments").UID
		e.say(e.removal(ofTenant("payments"), uid), atRemove())
		e.pass()
		e.gone(tenant("payments"))
		e.gone(p)
		require.Nil(t, e.removal(ofProject("payments", "last"), p.UID))
		require.True(t, terminating("payments-last"))
		require.Equal(t, tenancy.RemovalWaitingForOperation, e.held(tenant("acme")).Reason, "then the one above has its turn")
		require.Equal(t, map[string]string{"tier": "gold"}, e.removal(ofTenant("acme"), e.tenant("acme").UID).Spec.Removal.TenantAttributes)
	})

	t.Run("two templates for one removal hold it until there is one", func(t *testing.T) {
		second := goodbye("bye-too", v2alpha1.OperationAttachScopeTenant)
		e.create(tenant("risk"), second)
		e.pass()
		stays := e.tenant("risk")
		stays.Finalizers = append(stays.Finalizers, "test.oam.dev/stay")
		require.NoError(t, e.admin.Update(ctx, stays))
		uid := e.remove(tenant("risk"))
		c := e.held(tenant("risk"))
		require.Equal(t, tenancy.RemovalOperationRefused, c.Reason)
		require.Contains(t, c.Message, "bye-tenant, bye-too")
		result, err := e.r.Reconcile(ctx, everything)
		require.NoError(t, err)
		require.NotZero(t, result.RequeueAfter, "nothing tells it that the template is gone")
		require.NoError(t, e.admin.Delete(ctx, second))
		e.pass()
		op := e.removal(ofTenant("risk"), uid)
		require.NotNil(t, op)

		risk := e.tenant("risk")
		e.say(op, atRemove())
		e.say(op, v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed})
		require.Equal(t, tenancy.RemovalReleased, e.held(risk).Reason, "what was let go is not held again")
		risk.Finalizers = nil
		require.NoError(t, e.admin.Update(ctx, risk))
		e.gone(risk)
	})

	t.Run("with Operations off, it goes", func(t *testing.T) {
		e.create(tenant("last"))
		e.pass()
		e.remove(tenant("last"))
		require.Equal(t, metav1.ConditionTrue, e.held(tenant("last")).Status)
		featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, false)
		e.pass()
		e.gone(tenant("last"))
	})
}

func TestAFailedRemovalIsRestartedThroughWhatIsRemoved(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	e := startSetup(t)
	ctx := context.Background()
	e.create(goodbye("bye-project", v2alpha1.OperationAttachScopeProject), goodbye("bye-tenant", v2alpha1.OperationAttachScopeTenant),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: group("leads")}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}})
	api := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace("acme"), Name: "api"},
		Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: group("owners"), Role: v1alpha1.ProjectRoleAdmin}}}}
	payments := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}}
	e.create(api)
	e.pass()
	lead, owner := e.as("lee", "leads"), e.as("olu", "owners")
	fresh := func(o client.Object) client.Object {
		require.NoError(t, e.admin.Get(ctx, client.ObjectKeyFromObject(o), o))
		return o
	}
	mark := func(c client.Client, o client.Object, by string) error {
		return c.Patch(ctx, fresh(o), client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"annotations":{"`+tenancy.AnnotationRestartRemoval+`":"`+by+`"}}}`)))
	}
	refuses := func(why string, c client.Client, o client.Object, by string) {
		t.Helper()
		eventually(t, "a refusal: "+why, func() error {
			if err := mark(c, o, by); err == nil || !strings.Contains(err.Error(), why) {
				return fmt.Errorf("got %v", err)
			}
			return nil
		})
	}
	failed := v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{
		{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "a", Name: "warn", Type: "x", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded}}},
		{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "b", Name: "export", Type: "x", Phase: workflowv1alpha1.WorkflowStepPhaseFailed, Message: "no such bucket: s3cret"}}}}}}}

	for name, tc := range map[string]struct {
		o      client.Object
		target v2alpha1.OperationTarget
	}{
		"a Tenant":  {payments, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "payments"}},
		"a project": {api, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"}},
	} {
		t.Run(name, func(t *testing.T) {
			refuses("nothing to restart", lead, tc.o, "lee")
			uid := e.remove(tc.o)
			refuses("nothing to restart", lead, tc.o, "lee")
			op := e.removal(tc.target, uid)
			e.say(op, failed)
			require.Equal(t, tenancy.RemovalOperationFailed, e.held(tc.o).Reason)

			refuses("their own name", lead, tc.o, "somebody")
			if tc.target.Kind == v2alpha1.OperationTargetProject {
				refuses("may delete", owner, tc.o, "olu")
			}
			require.Empty(t, fresh(tc.o).GetAnnotations()[tenancy.AnnotationRestartRemoval])

			require.NoError(t, tenancy.RestartRemoval(ctx, lead, tc.o))
			require.Equal(t, "lee", fresh(tc.o).GetAnnotations()[tenancy.AnnotationRestartRemoval])
			e.pass()
			require.Empty(t, fresh(tc.o).GetAnnotations()[tenancy.AnnotationRestartRemoval])
			asked := e.removal(tc.target, uid).Status.Request
			require.NotNil(t, asked)
			require.NotNil(t, asked.Time)
			asked.Time = nil
			require.Equal(t, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: "export", By: "lee"}, asked)
			require.Equal(t, tenancy.RemovalWaitingForOperation, e.held(tc.o).Reason, "it is as good as running")

			again := failed.DeepCopy()
			again.Attempts = []v2alpha1.OperationAttempt{{Action: v2alpha1.OperationActionRestart, By: "lee", Refused: "step export of s3cret is not safe"}}
			e.say(op, *again)
			c := e.held(tc.o)
			require.Equal(t, metav1.ConditionTrue, c.Status)
			require.Equal(t, tenancy.RemovalRestartRefused, c.Reason)
			require.Contains(t, c.Message, op.Name)
			require.NotContains(t, c.Message, "s3cret", "what the Operation holds is not for them")

			require.NoError(t, tenancy.RestartRemoval(ctx, lead, tc.o), "it may be asked again")
			e.pass()
			require.NotNil(t, e.removal(tc.target, uid).Status.Request)

			running := failed.DeepCopy()
			running.Phase = v2alpha1.OperationPhaseRunning
			tc.o = fresh(tc.o)
			tc.o.SetAnnotations(map[string]string{tenancy.AnnotationRestartRemoval: "lee"})
			require.NoError(t, e.admin.Update(ctx, tc.o))
			e.say(op, *running)
			require.Nil(t, e.removal(tc.target, uid).Status.Request, "one that runs is not started over")
			require.Empty(t, fresh(tc.o).GetAnnotations()[tenancy.AnnotationRestartRemoval])

			e.say(op, v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded})
			e.gone(tc.o)
		})
	}

	t.Run("one is not made with it", func(t *testing.T) {
		o := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace("acme"), Name: "new", Annotations: map[string]string{tenancy.AnnotationRestartRemoval: "lee"}}}
		require.ErrorContains(t, lead.Create(ctx, o), "nothing to restart")
	})
}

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

package application

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/testutil"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var _ = Describe("Test the removal of an Application", Serial, func() {
	ctx := context.TODO()
	system := oam.SystemDefinitionNamespace
	const team = "removal-of-applications"

	BeforeEach(func() {
		createNamespaceAndNormalWorker(ctx, system)
		createNamespaceAndNormalWorker(ctx, team)
		was := "false"
		if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
			was = "true"
		}
		Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableOperations=true")).Should(Succeed())
		DeferCleanup(func() {
			Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableOperations=" + was)).Should(Succeed())
			Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.OperationTemplate{}, client.InNamespace(system))).Should(Succeed())
			Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.Operation{}, client.InNamespace(team))).Should(Succeed())
		})
	})

	reconcile := func(key types.NamespacedName) {
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: key})
		Expect(err).Should(BeNil())
	}
	template := func(name string, change func(*v2alpha1.OperationAttach)) {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: name}}
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
		if change != nil {
			change(&tmpl.Spec.Attach)
		}
		tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: operation.RemoveStepType}}}
		Expect(k8sClient.Create(ctx, tmpl)).Should(Succeed())
	}
	tier := func(is string) func(*v2alpha1.OperationAttach) {
		return func(a *v2alpha1.OperationAttach) {
			a.Selector = &metav1.LabelSelector{MatchLabels: map[string]string{"tier": is}}
		}
	}
	// ran is the Application called name, which was deployed.
	ran := func(name string, change func(*v1beta1.Application)) *v1beta1.Application {
		app := getApp(name, team, "normal-worker")
		app.Labels = map[string]string{"tier": "production"}
		app.Spec.Components[0].Name = name
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())
		_, err := testutil.ReconcileOnceAfterFinalizer(reconciler, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})
		Expect(err).Should(BeNil())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
		if change != nil {
			change(app)
			Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		}
		return app
	}
	deleted := func(name string, change func(*v1beta1.Application)) (types.NamespacedName, types.UID) {
		app := ran(name, change)
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		reconcile(client.ObjectKeyFromObject(app))
		return client.ObjectKeyFromObject(app), app.UID
	}
	held := func(key types.NamespacedName) condition.Condition {
		app := &v1beta1.Application{}
		Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
		Expect(app.Status.Phase).Should(Equal(common.ApplicationDeleting))
		return app.Status.GetCondition(tenancy.ConditionRemovalHeld)
	}
	find := func(key types.NamespacedName, uid types.UID) (*v2alpha1.Operation, error) {
		op := operation.NewRemoval("", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: key.Name}, v2alpha1.OperationRemoved{UID: uid, Namespace: key.Namespace})
		return op, k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)
	}
	operationOf := func(key types.NamespacedName, uid types.UID) *v2alpha1.Operation {
		op, err := find(key, uid)
		Expect(err).Should(BeNil())
		return op
	}
	stands := func(key types.NamespacedName) {
		deploy := &appsv1.Deployment{}
		Expect(k8sClient.Get(ctx, key, deploy)).Should(Succeed())
		Expect(deploy.DeletionTimestamp).Should(BeNil())
	}
	gone := func(key types.NamespacedName) {
		Eventually(func(g Gomega) {
			reconcile(key)
			g.Expect(kerrors.IsNotFound(k8sClient.Get(ctx, key, &v1beta1.Application{}))).Should(BeTrue())
		}, "20s", "200ms").Should(Succeed())
	}
	goes := func(key types.NamespacedName) {
		gone(key)
		Expect(kerrors.IsNotFound(k8sClient.Get(ctx, key, &appsv1.Deployment{}))).Should(BeTrue())
	}
	gets := func(op *v2alpha1.Operation, phase workflowv1alpha1.WorkflowStepPhase) {
		op.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{
			WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "r", Name: "remove", Type: operation.RemoveStepType, Phase: phase}}}}}}}
		Expect(k8sClient.Status().Update(ctx, op)).Should(Succeed())
	}
	// runs is an Operation that somebody started on the Application key.
	runs := func(name string, key types.NamespacedName, change func(*v2alpha1.Operation)) *v2alpha1.Operation {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, Name: name}}
		op.Spec = v2alpha1.OperationSpec{Template: "restore", Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: key.Name, Name: key.Name}}
		if change != nil {
			change(op)
		}
		Expect(k8sClient.Create(ctx, op)).Should(Succeed())
		op.Status.Phase = v2alpha1.OperationPhaseRunning
		Expect(k8sClient.Status().Update(ctx, op)).Should(Succeed())
		return op
	}

	It("waits for its Operation, which stays when it goes", func() {
		template("last-backup", tier("production"))
		template("of-others", tier("dev"))
		key, uid := deleted("held", nil)
		stands(key)
		op := operationOf(key, uid)
		Expect(op.Spec.Template).Should(Equal("last-backup"))
		Expect(op.OwnerReferences).Should(BeEmpty())
		Expect(op.Spec.Removal).Should(Equal(&v2alpha1.OperationRemoved{UID: uid, Namespace: team, Application: &v2alpha1.OperationRemovedApplication{
			Components: []v2alpha1.OperationRemovedComponent{{Name: "held", Type: "normal-worker"}}, Clusters: []string{"local"}}}))
		Expect(held(key).Status).Should(Equal(corev1.ConditionTrue))
		Expect(held(key).Message).Should(Equal("waits for Operation " + team + "/" + op.Name))

		By("Failing, which leaves it held")
		op.Status.Phase = v2alpha1.OperationPhaseFailed
		Expect(k8sClient.Status().Update(ctx, op)).Should(Succeed())
		reconcile(key)
		stands(key)
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalOperationFailed))

		By("Getting to the step in which it goes")
		gets(operationOf(key, uid), workflowv1alpha1.WorkflowStepPhaseRunning)
		goes(key)
		operationOf(key, uid)
	})

	It("goes at once where nothing is for it", func() {
		template("of-others", tier("dev"))
		key, uid := deleted("free", nil)
		goes(key)
		_, err := find(key, uid)
		Expect(kerrors.IsNotFound(err)).Should(BeTrue())
	})

	It("is not held half way by a template that is written then", func() {
		app := ran("begun", nil)
		app.Status.Phase = common.ApplicationDeleting
		template("late", nil)
		now := metav1.Now()
		app.DeletionTimestamp = &now
		hold, err := reconciler.holdRemoval(ctx, app)
		Expect(err).Should(BeNil())
		Expect(hold.Held).Should(BeFalse())
	})

	It("is held while two templates match it", func() {
		template("one", nil)
		template("two", tier("production"))
		key, _ := deleted("torn", nil)
		stands(key)
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalOperationRefused))
		Expect(held(key).Message).Should(ContainSubstring("removal of Application torn: one, two"))
		Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.OperationTemplate{}, client.InNamespace(system))).Should(Succeed())
		goes(key)
	})

	It("runs nothing where its workloads stay", func() {
		template("last-backup", nil)
		key, uid := deleted("orphan", func(app *v1beta1.Application) { app.Finalizers = append(app.Finalizers, oam.FinalizerOrphanResource) })
		gone(key)
		stands(key)
		_, err := find(key, uid)
		Expect(kerrors.IsNotFound(err)).Should(BeTrue())
	})

	It("waits for what somebody started on it, before its Operation and after", func() {
		template("last-backup", nil)
		app := ran("busy", nil)
		key := client.ObjectKeyFromObject(app)
		restore := runs("restore", key, nil)
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		reconcile(key)
		stands(key)
		_, err := find(key, app.UID)
		Expect(kerrors.IsNotFound(err)).Should(BeTrue())
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalWaitingForOthers))
		Expect(held(key).Message).Should(Equal("waits for Operation " + team + "/restore to be over"))

		restore.Status.Phase = v2alpha1.OperationPhaseSucceeded
		Expect(k8sClient.Status().Update(ctx, restore)).Should(Succeed())
		reconcile(key)
		op := operationOf(key, app.UID)

		By("Starting another once it is held")
		again := runs("again", key, nil)
		gets(op, workflowv1alpha1.WorkflowStepPhaseRunning)
		reconcile(key)
		stands(key)
		Expect(held(key).Message).Should(ContainSubstring(team + "/again"))
		again.Status.Phase = v2alpha1.OperationPhaseFailed
		Expect(k8sClient.Status().Update(ctx, again)).Should(Succeed())
		goes(key)
	})

	It("ends a migration that is half way", func() {
		template("last-backup", nil)
		app := ran("moving", nil)
		key := client.ObjectKeyFromObject(app)
		move := runs("move", key, func(op *v2alpha1.Operation) {
			op.Spec.Migration = &v2alpha1.OperationMove{From: "a", To: "b", Revision: "moving-v1"}
			op.OwnerReferences = []metav1.OwnerReference{*metav1.NewControllerRef(app, v1beta1.ApplicationKindVersionKind)}
		})
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		reconcile(key)
		stands(key)
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(move), move)).Should(Succeed())
		Expect(move.Status.Request).ShouldNot(BeNil())
		Expect(move.Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(held(key).Message).Should(ContainSubstring(team + "/move"))
		move.Status.Phase, move.Status.Request = v2alpha1.OperationPhaseCancelled, nil
		Expect(k8sClient.Status().Update(ctx, move)).Should(Succeed())
		reconcile(key)
		operationOf(key, app.UID)
	})

	It("is let go when its namespace is", func() {
		const going = "removal-of-a-namespace"
		createNamespaceAndNormalWorker(ctx, going)
		template("last-backup", nil)
		app := getApp("held", going, "normal-worker")
		app.Spec.Components[0].Name = "held"
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())
		key := client.ObjectKeyFromObject(app)
		_, err := testutil.ReconcileOnceAfterFinalizer(reconciler, ctrl.Request{NamespacedName: key})
		Expect(err).Should(BeNil())
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		reconcile(key)
		stands(key)
		Expect(held(key).Status).Should(Equal(corev1.ConditionTrue))
		Expect(k8sClient.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: going}})).Should(Succeed())
		goes(key)
	})

	It("is refused as the API says", func() {
		op := operation.NewRemoval("x", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "x"}, v2alpha1.OperationRemoved{UID: "1", Namespace: team})
		Expect(k8sClient.Create(ctx, op)).Should(MatchError(ContainSubstring("it is of an addon, of an Application, of a component, of a cluster, or of a Tenant or a Project")))
		op.Spec.Removal.Application, op.Spec.Removal.Addon = &v2alpha1.OperationRemovedApplication{}, &v2alpha1.OperationRemovedAddon{}
		Expect(k8sClient.Create(ctx, op)).Should(MatchError(ContainSubstring("it is of an addon, of an Application, of a component, of a cluster, or of a Tenant or a Project")))
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: "bad"}}
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
		tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: operation.RemoveStepType}}}
		Expect(k8sClient.Create(ctx, tmpl)).Should(MatchError(ContainSubstring("hook.remove of scope Component needs allowedComponentTypes")))
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeTenant}
		Expect(k8sClient.Create(ctx, tmpl)).Should(MatchError(ContainSubstring("give hook.remove or hook.upgrade")))
	})
})

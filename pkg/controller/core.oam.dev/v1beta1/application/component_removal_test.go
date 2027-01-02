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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/testutil"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var _ = Describe("Test the removal of a component", Serial, func() {
	ctx := context.TODO()
	system := oam.SystemDefinitionNamespace
	const team = "removal-of-components"

	BeforeEach(func() {
		createNamespaceAndNormalWorker(ctx, system)
		createNamespaceAndNormalWorker(ctx, team)
		was := "false"
		if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
			was = "true"
		}
		Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableOperations=true")).Should(Succeed())
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: "last-backup"}}
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, AllowedComponentTypes: []string{"normal-worker"}, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
		tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: operation.RemoveStepType}}}
		Expect(k8sClient.Create(ctx, tmpl)).Should(Succeed())
		DeferCleanup(func() {
			Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableOperations=" + was)).Should(Succeed())
			Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.OperationTemplate{}, client.InNamespace(system))).Should(Succeed())
			Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.Operation{}, client.InNamespace(team))).Should(Succeed())
		})
	})

	reconcile := func(app *v1beta1.Application) {
		GinkgoHelper()
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})
		Expect(err).Should(BeNil())
		Expect(client.IgnoreNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app))).Should(Succeed())
	}
	// has rolls out app with components of those names.
	has := func(app *v1beta1.Application, names ...string) {
		GinkgoHelper()
		app.Spec.Components = nil
		for _, n := range names {
			c := getApp("", team, "normal-worker").Spec.Components[0]
			c.Name = n
			app.Spec.Components = append(app.Spec.Components, c)
		}
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		reconcile(app)
		reconcile(app)
	}
	ran := func(name string, names ...string) *v1beta1.Application {
		GinkgoHelper()
		app := getApp(name, team, "normal-worker")
		app.Spec.Components[0].Name = names[0]
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())
		_, err := testutil.ReconcileOnceAfterFinalizer(reconciler, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app)})
		Expect(err).Should(BeNil())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
		has(app, names...)
		return app
	}
	there := func(name string) bool {
		GinkgoHelper()
		deploy := &appsv1.Deployment{}
		err := k8sClient.Get(ctx, types.NamespacedName{Namespace: team, Name: name}, deploy)
		Expect(client.IgnoreNotFound(err)).Should(Succeed())
		return err == nil && deploy.DeletionTimestamp == nil
	}
	operationOf := func(app *v1beta1.Application) *v2alpha1.Operation {
		GinkgoHelper()
		Expect(app.Status.Leaving).Should(HaveLen(1))
		op := &v2alpha1.Operation{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: team, Name: app.Status.Leaving[0].Operation}, op)).Should(Succeed())
		return op
	}
	is := func(op *v2alpha1.Operation, phase v2alpha1.OperationPhase) {
		GinkgoHelper()
		op.Status.Phase, op.Status.Request = phase, nil
		op.Status.CompletionTime = &metav1.Time{Time: time.Now().Add(time.Second)}
		Expect(k8sClient.Status().Update(ctx, op)).Should(Succeed())
	}

	It("waits for its Operation while the rest of the Application goes on", func() {
		app := ran("shop", "held", "stays")
		was := app.Status.LatestRevision.Name
		has(app, "stays")
		Expect(there("held")).Should(BeTrue())
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(app.Status.Leaving).Should(HaveLen(1))
		left := app.Status.Leaving[0]
		Expect(left.Component).Should(Equal("held"))
		Expect(left.Type).Should(Equal("normal-worker"))
		Expect(left.Cluster + "/" + left.Namespace + " " + left.Revision).Should(Equal("local/" + team + " " + was))
		Expect(app.Status.GetCondition(tenancy.ConditionComponentRemovalHeld).Status).Should(Equal(corev1.ConditionTrue))
		op := operationOf(app)
		Expect(op.Spec.Template).Should(Equal("last-backup"))
		Expect(op.Spec.Removal.Component.Revision).Should(Equal(was))

		By("Rolling out more revisions than are kept")
		for _, n := range []string{"b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m"} {
			has(app, "stays", "with-"+n)
			Eventually(func(g Gomega) {
				list := &v2alpha1.OperationList{}
				g.Expect(k8sClient.List(ctx, list, client.InNamespace(team))).Should(Succeed())
				for i := range list.Items {
					if o := &list.Items[i]; o.Name != op.Name && !o.IsTerminal() {
						is(o, v2alpha1.OperationPhaseSucceeded)
					}
				}
				reconcile(app)
				g.Expect(app.Status.Leaving).Should(HaveLen(1))
			}, "10s", "100ms").Should(Succeed())
		}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: team, Name: was}, &v1beta1.ApplicationRevision{})).Should(Succeed())
		Expect(there("held")).Should(BeTrue())

		By("Failing, which leaves it held")
		op = operationOf(app)
		is(op, v2alpha1.OperationPhaseFailed)
		reconcile(app)
		Expect(there("held")).Should(BeTrue())
		Expect(app.Status.Leaving[0].State).Should(Equal(common.LeavingFailed))

		By("Succeeding when it is run again")
		is(op, v2alpha1.OperationPhaseSucceeded)
		reconcile(app)
		Expect(there("held")).Should(BeFalse())
		Eventually(func(g Gomega) {
			reconcile(app)
			g.Expect(app.Status.Leaving).Should(BeEmpty())
			g.Expect(app.Status.GetCondition(tenancy.ConditionComponentRemovalHeld).Status).Should(Equal(corev1.ConditionFalse))
		}, "10s", "200ms").Should(Succeed())
	})

	It("waits for its Operation when placement moves it to another cluster", func() {
		app := ran("moving", "moves", "moving-stays")
		app.Spec.Policies = []v1beta1.AppPolicy{{Name: "where", Type: v1alpha1.TopologyPolicyType, Properties: &runtime.RawExtension{Raw: []byte(`{"clusters":["local"]}`)}}}
		app.Spec.Workflow = &v1beta1.Workflow{}
		for _, n := range []string{"moves", "moving-stays"} {
			app.Spec.Workflow.Steps = append(app.Spec.Workflow.Steps, wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: n, Type: "apply-component",
				Properties: &runtime.RawExtension{Raw: []byte(`{"component":"` + n + `"}`)}}})
		}
		has(app, "moves", "moving-stays")
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		app.Status.Placements = []common.ComponentPlacement{{Component: "moves", Topology: "where", Clusters: []string{"elsewhere"}, Leaving: []string{"local"}}}
		app.Status.Services = nil
		Expect(k8sClient.Status().Update(ctx, app)).Should(Succeed())
		reconcile(app)
		Expect(app.Status.Placements[0].LeavingSince).Should(HaveKey("local"))
		Expect(there("moves")).Should(BeTrue(), "nobody was asked about it yet")
		for range 3 {
			reconcile(app)
			Expect(there("moves")).Should(BeTrue())
		}
		op := operationOf(app)
		Expect(op.Spec.Target.Name).Should(Equal("moves"))
		Expect(there("moving-stays")).Should(BeTrue())

		is(op, v2alpha1.OperationPhaseSucceeded)
		Eventually(func(g Gomega) {
			reconcile(app)
			g.Expect(there("moves")).Should(BeFalse())
			g.Expect(app.Status.Placements[0].Leaving).Should(BeEmpty())
		}, "20s", "200ms").Should(Succeed())
		Expect(there("moving-stays")).Should(BeTrue())
	})

	It("stays when it is put back, and its Operation ends", func() {
		app := ran("undone", "back", "undone-stays")
		has(app, "undone-stays")
		op := operationOf(app)
		has(app, "undone-stays", "back")
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
		Expect(op.Status.Request).ShouldNot(BeNil())
		Expect(op.Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(app.Status.Leaving).Should(BeEmpty())
		Expect(there("back")).Should(BeTrue())

		By("Leaving again, which waits for another")
		op.Status.Attempts = []v2alpha1.OperationAttempt{{Action: v2alpha1.OperationActionTerminate, By: op.Status.Request.By}}
		is(op, v2alpha1.OperationPhaseCancelled)
		has(app, "undone-stays")
		Expect(there("back")).Should(BeTrue())
		Expect(operationOf(app).Name).ShouldNot(Equal(op.Name))
	})

	It("waits when the Application is deleted, and the rest does not", func() {
		app := ran("closing", "closing-db", "closing-web")
		tmpl := &v2alpha1.OperationTemplate{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: system, Name: "last-backup"}, tmpl)).Should(Succeed())
		has(app, "closing-web")
		op := operationOf(app)
		Expect(k8sClient.Delete(ctx, tmpl)).Should(Succeed())

		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		reconcile(app)
		Expect(there("closing-web")).Should(BeFalse(), "no template is for it any more")
		Expect(there("closing-db")).Should(BeTrue())
		reconcile(app)
		Expect(operationOf(app).Name).Should(Equal(op.Name))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationDeleting))

		is(op, v2alpha1.OperationPhaseSucceeded)
		Eventually(func(g Gomega) {
			reconcile(app)
			g.Expect(kerrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), &v1beta1.Application{}))).Should(BeTrue())
		}, "20s", "200ms").Should(Succeed())
		Expect(there("closing-db")).Should(BeFalse())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed(), "it is kept")
	})

	It("waits for the Application's own Operation first", func() {
		whole := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: "sign-off"}}
		whole.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
		whole.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: operation.RemoveStepType}}}
		Expect(k8sClient.Create(ctx, whole)).Should(Succeed())
		app := ran("ordered", "ordered-db", "ordered-cache")
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		reconcile(app)
		reconcile(app)
		Expect(app.Status.Leaving).Should(BeEmpty(), "nothing leaves yet")
		first := operation.NewRemoval("", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app.Name}, v2alpha1.OperationRemoved{UID: app.UID, Namespace: team})
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(first), first)).Should(Succeed())

		By("Getting to the step in which it goes")
		first.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{
			WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "r", Name: "remove", Type: operation.RemoveStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}}}}
		Expect(k8sClient.Status().Update(ctx, first)).Should(Succeed())
		reconcile(app)
		Expect(app.Status.Leaving).Should(HaveLen(2))
		Expect(there("ordered-db")).Should(BeTrue())
		Expect(there("ordered-cache")).Should(BeTrue())
		reconcile(app)
		Expect(app.Status.Leaving).Should(HaveLen(2), "its Operations do not hold the Application's own removal")

		By("Letting one go, which does not wait for the other")
		for i, l := range app.Status.Leaving {
			op := &v2alpha1.Operation{}
			Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: team, Name: l.Operation}, op)).Should(Succeed())
			is(op, v2alpha1.OperationPhaseSucceeded)
			Eventually(func(g Gomega) {
				reconcile(app)
				g.Expect(there(l.Component)).Should(BeFalse())
			}, "20s", "200ms").Should(Succeed())
			if i == 0 {
				Expect(app.Status.Leaving).Should(HaveLen(1))
			}
		}
		Eventually(func(g Gomega) {
			reconcile(app)
			g.Expect(kerrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), &v1beta1.Application{}))).Should(BeTrue())
		}, "20s", "200ms").Should(Succeed())
	})
})

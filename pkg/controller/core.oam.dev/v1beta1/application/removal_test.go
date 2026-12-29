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

var _ = Describe("Test the removal of an addon", Serial, func() {
	ctx := context.TODO()
	system := oam.SystemDefinitionNamespace

	setOperations := func(on string) {
		Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableOperations=" + on)).Should(Succeed())
	}
	BeforeEach(func() {
		createNamespaceAndNormalWorker(ctx, system)
		was := "false"
		if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
			was = "true"
		}
		setOperations("true")
		DeferCleanup(func() {
			setOperations(was)
			Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.OperationTemplate{}, client.InNamespace(system))).Should(Succeed())
			Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.Operation{}, client.InNamespace(system))).Should(Succeed())
		})
	})

	reconcile := func(key types.NamespacedName) {
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: key})
		Expect(err).Should(BeNil())
	}
	// deleted is the Application called name, which ran and which somebody then deleted.
	deleted := func(name string, labels map[string]string) (types.NamespacedName, types.UID) {
		key := types.NamespacedName{Namespace: system, Name: name}
		app := getApp(name, system, "normal-worker")
		app.Labels = labels
		app.Spec.Components[0].Name = name
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())
		_, err := testutil.ReconcileOnceAfterFinalizer(reconciler, ctrl.Request{NamespacedName: key})
		Expect(err).Should(BeNil())
		Expect(k8sClient.Get(ctx, key, &appsv1.Deployment{})).Should(Succeed())
		Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		reconcile(key)
		return key, app.UID
	}
	addon := func(name string) map[string]string {
		return map[string]string{oam.LabelAddonName: name, oam.LabelAddonVersion: "1.2.0"}
	}
	template := func(name, addon string) *v2alpha1.OperationTemplate {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: name}}
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{Addon: addon}}}
		tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "offboarding"}
		tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: operation.RemoveStepType}}}
		return tmpl
	}
	held := func(key types.NamespacedName) condition.Condition {
		app := &v1beta1.Application{}
		Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
		return app.Status.GetCondition(tenancy.ConditionRemovalHeld)
	}
	operationOf := func(addon string, uid types.UID) *v2alpha1.Operation {
		op := operation.NewRemoval("", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: addon}, v2alpha1.OperationRemoved{UID: uid})
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
		return op
	}
	stands := func(key types.NamespacedName) {
		deploy := &appsv1.Deployment{}
		Expect(k8sClient.Get(ctx, key, deploy)).Should(Succeed())
		Expect(deploy.DeletionTimestamp).Should(BeNil())
	}
	goes := func(key types.NamespacedName) {
		Eventually(func(g Gomega) {
			reconcile(key)
			g.Expect(kerrors.IsNotFound(k8sClient.Get(ctx, key, &v1beta1.Application{}))).Should(BeTrue())
			g.Expect(kerrors.IsNotFound(k8sClient.Get(ctx, key, &appsv1.Deployment{}))).Should(BeTrue())
		}, "20s", "200ms").Should(Succeed())
	}

	It("waits for its Operation, and nothing of it goes before", func() {
		Expect(k8sClient.Create(ctx, template("offboard", "held"))).Should(Succeed())
		key, uid := deleted("addon-held", addon("held"))
		stands(key)
		op := operationOf("held", uid)
		Expect(op.Spec.Template).Should(Equal("offboard"))
		Expect(op.Spec.Removal).Should(Equal(&v2alpha1.OperationRemoved{UID: uid, Namespace: system,
			Addon: &v2alpha1.OperationRemovedAddon{Version: "1.2.0", Clusters: []string{"local"}}}))
		Expect(held(key).Status).Should(Equal(corev1.ConditionTrue))
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalWaitingForOperation))
		Expect(held(key).Message).Should(ContainSubstring(op.Name))
		waiting := &v1beta1.Application{}
		Expect(k8sClient.Get(ctx, key, waiting)).Should(Succeed())
		Expect(waiting.Status.Phase).Should(Equal(common.ApplicationDeleting))

		By("Failing, which leaves it held")
		op.Status.Phase = v2alpha1.OperationPhaseFailed
		Expect(k8sClient.Status().Update(ctx, op)).Should(Succeed())
		reconcile(key)
		stands(key)
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalOperationFailed))

		By("Losing the label that says it is an addon, which is no way past")
		app := &v1beta1.Application{}
		Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
		app.Labels = nil
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		reconcile(key)
		stands(key)

		By("Getting to the step in which it goes")
		op = operationOf("held", uid)
		op.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{
			WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "r", Name: "remove", Type: operation.RemoveStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}}}}
		Expect(k8sClient.Status().Update(ctx, op)).Should(Succeed())
		goes(key)
	})

	It("is not held again once it was let go", func() {
		Expect(k8sClient.Create(ctx, template("offboard", "sticky"))).Should(Succeed())
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: "addon-sticky", UID: "sticky", Labels: addon("sticky")}}
		now := metav1.Now()
		app.DeletionTimestamp = &now
		app.Status.SetConditions(condition.Condition{Type: tenancy.ConditionRemovalHeld, Status: corev1.ConditionFalse, Reason: tenancy.RemovalReleased})
		hold, err := reconciler.holdRemoval(ctx, app)
		Expect(err).Should(BeNil())
		Expect(hold.Held).Should(BeFalse())
		ops := &v2alpha1.OperationList{}
		Expect(k8sClient.List(ctx, ops, client.InNamespace(system))).Should(Succeed())
		Expect(ops.Items).Should(BeEmpty())
	})

	It("says why it is held where no Operation could be made", func() {
		Expect(k8sClient.Create(ctx, template("one", "torn"))).Should(Succeed())
		Expect(k8sClient.Create(ctx, template("two", "torn"))).Should(Succeed())
		key, _ := deleted("addon-torn", addon("torn"))
		stands(key)
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalOperationRefused))
		Expect(held(key).Message).Should(ContainSubstring("removal of addon torn: one, two"))

		By("Deleting both, so that nothing waits for it")
		Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.OperationTemplate{}, client.InNamespace(system))).Should(Succeed())
		goes(key)
	})

	It("goes at once where no template is for it", func() {
		Expect(k8sClient.Create(ctx, template("another", "another"))).Should(Succeed())
		key, _ := deleted("addon-free", addon("free"))
		goes(key)
		By("Being an Application that is no addon, whatever it is called")
		Expect(k8sClient.Create(ctx, template("shop", "shop"))).Should(Succeed())
		key, _ = deleted("addon-shop", nil)
		goes(key)
		By("Having Operations off")
		setOperations("false")
		key, _ = deleted("addon-another", addon("another"))
		goes(key)
	})
})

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
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	pkgaddon "github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/testutil"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var _ = Describe("Test the upgrade of an addon", Serial, func() {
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
	get := func(key types.NamespacedName) *v1beta1.Application {
		app := &v1beta1.Application{}
		Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
		return app
	}
	image := func(key types.NamespacedName) string {
		deploy := &appsv1.Deployment{}
		Expect(k8sClient.Get(ctx, key, deploy)).Should(Succeed())
		return deploy.Spec.Template.Spec.Containers[0].Image
	}
	// finish has the newest revision be one whose rollout finished.
	finish := func(key types.NamespacedName) {
		rev := &v1beta1.ApplicationRevision{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: system, Name: get(key).Status.LatestRevision.Name}, rev)).Should(Succeed())
		rev.Status.Succeeded = true
		rev.Status.Workflow = &common.WorkflowStatus{Mode: "StepByStep", StartTime: metav1.Now(), EndTime: metav1.NewTime(time.Now().Add(time.Second)), Finished: true}
		Expect(k8sClient.Status().Update(ctx, rev)).Should(Succeed())
	}
	installed := func(addon string) types.NamespacedName {
		key := types.NamespacedName{Namespace: system, Name: "addon-" + addon}
		app := getApp(key.Name, system, "normal-worker")
		app.Labels = map[string]string{oam.LabelAddonName: addon, oam.LabelAddonVersion: "1.0.0"}
		app.Annotations = map[string]string{oam.AnnotationPublishVersion: "v1"}
		app.Spec.Components[0].Name = key.Name
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())
		_, err := testutil.ReconcileOnceAfterFinalizer(reconciler, ctrl.Request{NamespacedName: key})
		Expect(err).Should(BeNil())
		Expect(image(key)).Should(Equal("busybox"))
		finish(key)
		return key
	}
	moveTo := func(key types.NamespacedName, version, img string) {
		app := get(key)
		app.Labels[oam.LabelAddonVersion] = version
		app.Annotations[oam.AnnotationPublishVersion] = "v" + version
		app.Spec.Components[0].Properties = &runtime.RawExtension{Raw: []byte(`{"cmd":["sleep","1000"],"image":"` + img + `"}`)}
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		reconcile(key)
	}
	template := func(name, addon, from, to string) *v2alpha1.OperationTemplate {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: name}}
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon, Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Addon: addon, From: from, To: to}}}
		tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "upgrades"}
		tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "upgrade", Type: operation.UpgradeStepType}}}
		return tmpl
	}
	held := func(key types.NamespacedName) condition.Condition {
		return get(key).Status.GetCondition(operation.ConditionUpgradeHeld)
	}
	operations := func(key types.NamespacedName) []v2alpha1.Operation {
		all, app := &v2alpha1.OperationList{}, get(key)
		Expect(k8sClient.List(ctx, all, client.InNamespace(system))).Should(Succeed())
		var out []v2alpha1.Operation
		for _, op := range all.Items {
			if metav1.IsControlledBy(&op, app) {
				out = append(out, op)
			}
		}
		return out
	}
	rolls := func(key types.NamespacedName, img string) {
		Eventually(func(g Gomega) {
			reconcile(key)
			deploy := &appsv1.Deployment{}
			g.Expect(k8sClient.Get(ctx, key, deploy)).Should(Succeed())
			g.Expect(deploy.Spec.Template.Spec.Containers[0].Image).Should(Equal(img))
		}, "20s", "200ms").Should(Succeed())
	}

	It("waits for its Operation, with the version there is left as it is", func() {
		Expect(k8sClient.Create(ctx, template("two", "kept", "<2.0.0", ">=2.0.0"))).Should(Succeed())
		key := installed("kept")
		first := get(key).Status.LatestRevision.Name
		Expect(operations(key)).Should(BeEmpty())
		app := get(key)
		metav1.SetMetaDataAnnotation(&app.ObjectMeta, oam.AnnotationVersionChangedBy, `{"user":"ann"}`)
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		moveTo(key, "2.0.0", "busybox:2")
		Expect(image(key)).Should(Equal("busybox"))
		Expect(get(key).Status.LatestRevision.Name).Should(Equal(first))
		Expect(get(key).Status.Phase).Should(Equal(common.ApplicationRunningWorkflow))
		ops := operations(key)
		Expect(ops).Should(HaveLen(1))
		op := &ops[0]
		Expect(op.Spec.Template).Should(Equal("two"))
		Expect(op.Spec.Upgrade).Should(Equal(&v2alpha1.OperationUpgraded{UID: get(key).UID, Namespace: system, From: "1.0.0", To: "2.0.0", Revision: first, Clusters: []string{"local"}, ChangedBy: &v2alpha1.OperationActor{User: "ann"}}))
		Expect(held(key).Status).Should(Equal(corev1.ConditionTrue))
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalWaitingForOperation))
		Expect(held(key).Message).Should(ContainSubstring(op.Name))

		By("Failing, which leaves it held, whatever becomes of the template")
		op.Status.Phase = v2alpha1.OperationPhaseFailed
		Expect(k8sClient.Status().Update(ctx, op)).Should(Succeed())
		Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.OperationTemplate{}, client.InNamespace(system))).Should(Succeed())
		reconcile(key)
		Expect(image(key)).Should(Equal("busybox"))
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalOperationFailed))

		By("Getting to the step in which it is rolled out")
		op.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{
			WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "r", Name: "upgrade", Type: operation.UpgradeStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}}}}
		Expect(k8sClient.Status().Update(ctx, op)).Should(Succeed())
		rolls(key, "busybox:2")
		Expect(held(key).Status).Should(Equal(corev1.ConditionUnknown))
		Expect(get(key).Status.LatestRevision.Name).ShouldNot(Equal(first))
	})

	It("ends the Operation of a version it no longer moves to", func() {
		Expect(k8sClient.Create(ctx, template("any", "wavers", "", ""))).Should(Succeed())
		Expect(k8sClient.Create(ctx, template("other", "steady", "", ""))).Should(Succeed())
		other := installed("steady")
		moveTo(other, "2.0.0", "busybox:2")
		key := installed("wavers")
		first := get(key)
		moveTo(key, "2.0.0", "busybox:2")
		reconcile(key)
		Expect(operations(key)).Should(HaveLen(1))
		Expect(operations(key)[0].Status.Request).Should(BeNil())

		By("Going on to another")
		moveTo(key, "3.0.0", "busybox:3")
		Expect(image(key)).Should(Equal("busybox"))
		ops := operations(key)
		Expect(ops).Should(HaveLen(2))
		for _, op := range ops {
			if op.Spec.Upgrade.To == "3.0.0" {
				Expect(op.Status.Request).Should(BeNil())
				continue
			}
			Expect(op.Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		}

		By("Going back to what it was")
		app := get(key)
		app.Labels, app.Annotations, app.Spec = first.Labels, first.Annotations, first.Spec
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		reconcile(key)
		Expect(held(key).Status).Should(Equal(corev1.ConditionUnknown))
		for _, op := range operations(key) {
			Expect(op.Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		}

		By("Trying again, with an Operation that is not one of those")
		moveTo(key, "2.0.0", "busybox:2")
		Expect(operations(key)).Should(HaveLen(3))
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalWaitingForOperation))

		By("Leaving another addon's alone")
		Expect(operations(other)).Should(HaveLen(1))
		Expect(operations(other)[0].Status.Request).Should(BeNil())
	})

	It("goes back to the version that is installed when it is cancelled", func() {
		Expect(k8sClient.Create(ctx, template("any", "undone", "", ""))).Should(Succeed())
		key := installed("undone")
		reconcile(key)
		first := get(key)
		moveTo(key, "2.0.0", "busybox:2")
		op := operations(key)[0]
		op.Status.Phase = v2alpha1.OperationPhaseFailed
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
		reconcile(key)
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalOperationFailed))

		Expect(pkgaddon.CancelUpgrade(ctx, k8sClient, "undone")).Should(Succeed())
		reconcile(key)
		Expect(held(key).Status).Should(Equal(corev1.ConditionUnknown))
		Expect(get(key).Spec).Should(Equal(first.Spec))
		Expect(get(key).Labels).Should(Equal(first.Labels))
		Expect(get(key).Annotations).Should(Equal(first.Annotations))
		Expect(get(key).Status.LatestRevision.Name).Should(Equal(first.Status.LatestRevision.Name))
		Expect(image(key)).Should(Equal("busybox"))
		Expect(pkgaddon.CancelUpgrade(ctx, k8sClient, "undone")).Should(MatchError(pkgaddon.ErrNoUpgradeHeld))

		By("Trying again, which is not told how the last one went")
		moveTo(key, "2.0.0", "busybox:2")
		Expect(operations(key)).Should(HaveLen(2))
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalWaitingForOperation))
	})

	It("has the definitions kept for it there before the new version is rendered", func() {
		key := installed("staged")
		var packed bytes.Buffer
		zip := gzip.NewWriter(&packed)
		_, err := zip.Write([]byte(`{"by":"addon:staged@2.0.0","outputs":[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"namespace":"` + system + `","name":"staged-of-two"}}]}`))
		Expect(err).ShouldNot(HaveOccurred())
		Expect(zip.Close()).Should(Succeed())
		sum := sha256.Sum256(packed.Bytes())
		digest := hex.EncodeToString(sum[:])
		secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: key.Name + "-staged-" + digest[:10]}, Data: map[string][]byte{"outputs.json.gz": packed.Bytes()}}
		Expect(k8sClient.Create(ctx, secret)).Should(Succeed())
		app := get(key)
		app.Annotations[oam.AnnotationAddonStaged] = digest
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		moveTo(key, "2.0.0", "busybox:2")
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: system, Name: "staged-of-two"}, &corev1.ConfigMap{})).Should(Succeed())
		Expect(image(key)).Should(Equal("busybox"))
		Expect(get(key).Annotations).ShouldNot(HaveKey(oam.AnnotationAddonStaged))
		Expect(kerrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(secret), secret))).Should(BeTrue())
		rolls(key, "busybox:2")
	})

	It("goes at once where nothing is for it", func() {
		Expect(k8sClient.Create(ctx, template("three", "plain", "<3.0.0", ">=3.0.0"))).Should(Succeed())
		key := installed("plain")
		moveTo(key, "2.0.0", "busybox:2")
		rolls(key, "busybox:2")
		Expect(held(key).Status).Should(Equal(corev1.ConditionUnknown))

		By("Having a template written for it once it has begun")
		Expect(k8sClient.Create(ctx, template("two", "plain", "", "2.x"))).Should(Succeed())
		reconcile(key)
		Expect(operations(key)).Should(BeEmpty())
		Expect(held(key).Status).Should(Equal(corev1.ConditionUnknown))

		By("Having Operations off")
		setOperations("false")
		moveTo(key, "3.0.0", "busybox:3")
		rolls(key, "busybox:3")
		Expect(operations(key)).Should(BeEmpty())
	})

	It("says why it is held where no Operation could be made", func() {
		Expect(k8sClient.Create(ctx, template("one", "split", "", ""))).Should(Succeed())
		Expect(k8sClient.Create(ctx, template("two", "split", "", ""))).Should(Succeed())
		key := installed("split")
		moveTo(key, "2.0.0", "busybox:2")
		Expect(image(key)).Should(Equal("busybox"))
		Expect(string(held(key).Reason)).Should(Equal(tenancy.RemovalOperationRefused))
		Expect(held(key).Message).Should(ContainSubstring("upgrade of addon split from 1.0.0 to 2.0.0: one, two"))

		By("Being removed meanwhile")
		Expect(k8sClient.Delete(ctx, get(key))).Should(Succeed())
		Eventually(func(g Gomega) {
			reconcile(key)
			g.Expect(kerrors.IsNotFound(k8sClient.Get(ctx, key, &v1beta1.Application{}))).Should(BeTrue())
		}, "20s", "200ms").Should(Succeed())
	})

	It("ends the Operation when the addon is removed", func() {
		Expect(k8sClient.Create(ctx, template("any", "leaves", "", ""))).Should(Succeed())
		drain := template("drain", "leaves", "", "")
		drain.Spec.Attach.Hook = &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{Addon: "leaves"}}
		drain.Spec.Workflow.Steps[0].Type = operation.RemoveStepType
		Expect(k8sClient.Create(ctx, drain)).Should(Succeed())
		key := installed("leaves")
		moveTo(key, "2.0.0", "busybox:2")
		Expect(k8sClient.Delete(ctx, get(key))).Should(Succeed())
		reconcile(key)
		ops := operations(key)
		Expect(ops).Should(HaveLen(1))
		Expect(ops[0].Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(image(key)).Should(Equal("busybox"))
	})
})

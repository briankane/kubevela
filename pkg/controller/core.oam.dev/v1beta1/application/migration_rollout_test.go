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
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
)

var _ = Describe("An Application whose component migrates", func() {
	ctx := context.Background()
	var (
		app *v1beta1.Application
		// ns is each spec's own.
		ns    string
		specs int
	)

	// files makes a ConfigMap both types have, one of its own, and one that is kept for good.
	files := func(name string) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
			Spec: v1beta1.ComponentDefinitionSpec{Workload: common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}},
				Schematic: &common.Schematic{CUE: &common.CUE{Template: fmt.Sprintf(`
output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name, data: {of: %[1]q, size: parameter.size}}
if parameter.size != "less" {
	outputs: own: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "%[1]s-own"}
}
if parameter.size == "broken" {
	output: data: of: "nothing"
}
outputs: kept: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "%[1]s-kept", data: of: %[1]q}
parameter: size: *"1" | string
`, name)}},
				Status: &common.Status{HealthPolicy: `isHealth: context.output.data.size != "sick"`, CustomStatus: `message: "feels \(context.output.data.size)"`}}}
	}
	get := func(obj client.Object) error { return k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), obj) }
	read := func(name string) *corev1.ConfigMap {
		cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
		err := get(cm)
		Expect(client.IgnoreNotFound(err)).Should(Succeed())
		if err != nil {
			return nil
		}
		return cm
	}
	settle := func() {
		// Enough for a rollout to finish and for what it leaves over to be collected.
		for i := 0; i < 5; i++ {
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(app)})
			Expect(err).Should(Succeed())
		}
		Expect(get(app)).Should(Succeed())
	}
	change := func(typ, size string) {
		Expect(get(app)).Should(Succeed())
		app.Spec.Components[0].Type = typ
		app.Spec.Components[0].Properties = &runtime.RawExtension{Raw: []byte(fmt.Sprintf(`{"size":%q}`, size))}
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
	}
	operations := func() []v2alpha1.Operation {
		list := &v2alpha1.OperationList{}
		Expect(k8sClient.List(ctx, list, client.InNamespace(ns))).Should(Succeed())
		return list.Items
	}
	ends := func(phase v2alpha1.OperationPhase) {
		op := operations()[0]
		op.Status.Phase = phase
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
	}

	// waits has the Operation's migrate-component step in phase, as run session of it.
	waits := func(session string, phase workflowv1alpha1.WorkflowStepPhase) {
		op := operations()[0]
		op.Status.Phase = v2alpha1.OperationPhaseRunning
		op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{
			WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{
				ID: session, Name: "migrate", Type: "migrate-component", Phase: phase}}}}}}
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
	}

	BeforeEach(func() {
		featuregatetesting.SetFeatureGateDuringTest(GinkgoTB(), utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
		specs++
		ns = fmt.Sprintf("migration-rollout-%d", specs)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).Should(Succeed())
		Expect(client.IgnoreAlreadyExists(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}}))).Should(Succeed())
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "old-to-new"}}
		tmpl.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "old-files", To: "new-files", Leftovers: v2alpha1.OperationLeftoversDelete}}
		tmpl.Spec.Workflow.Steps = append(tmpl.Spec.Workflow.Steps, workflowStep("migrate", "migrate-component"))
		app = &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "shop"}, Spec: v1beta1.ApplicationSpec{
			Components: []common.ApplicationComponent{{Name: "files", Type: "old-files", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}},
			Policies: []v1beta1.AppPolicy{{Name: "keep", Type: "garbage-collect", Properties: &runtime.RawExtension{Raw: []byte(
				`{"rules":[{"selector":{"resourceNames":["old-files-kept","new-files-kept"]},"strategy":"never"}]}`)}}},
		}}
		for _, obj := range []client.Object{files("old-files"), files("new-files"), tmpl, app} {
			Expect(k8sClient.Create(ctx, obj)).Should(Succeed())
		}
		DeferCleanup(func() {
			Expect(k8sClient.Delete(ctx, tmpl)).Should(Succeed())
			Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
			for i := 0; i < 5; i++ {
				_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(app)})
				Expect(err).Should(Succeed())
			}
		})
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		change("new-files", "2")
		settle()
	})

	// stands is that the component's status has its migration in state, or no migration.
	stands := func(state common.ComponentMigrationState) {
		GinkgoHelper()
		if state == "" {
			Expect(app.Status.Services[0].Migration).Should(BeNil())
			return
		}
		Expect(app.Status.Services[0].Migration).Should(Equal(&common.ComponentMigrationStatus{State: state, Operation: operations()[0].Name, From: "old-files", To: "new-files"}))
	}

	// asItWas is that nothing of the new type is applied and nothing of the old one collected.
	asItWas := func() {
		Expect(read("files").Data).Should(HaveKeyWithValue("of", "old-files"))
		Expect(read("old-files-own")).ShouldNot(BeNil())
		Expect(read("new-files-own")).Should(BeNil())
	}

	It("waits for the Operation, and then has the new type", func() {
		Expect(operations()).Should(HaveLen(1))
		Expect(operations()[0].Spec.Migration).Should(Equal(&v2alpha1.OperationMove{From: "old-files", To: "new-files", Revision: "shop-v1"}))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunningWorkflow))
		Expect(app.Status.Services[0].Healthy).Should(BeFalse())
		Expect(app.Status.Services[0].Message).Should(ContainSubstring("waits for Operation"))
		stands(common.ComponentMigrating)
		asItWas()

		By("an edit meanwhile goes on with the same one")
		change("new-files", "3")
		settle()
		Expect(operations()).Should(HaveLen(1))
		asItWas()

		ends(v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(app.Status.Services[0].Healthy).Should(BeTrue())
		stands("")
		Expect(read("files").Data).Should(Equal(map[string]string{"of": "new-files", "size": "3"}))
		Expect(read("new-files-own")).ShouldNot(BeNil())
		Expect(read("old-files-own")).Should(BeNil())

		By("a later edit migrates nothing")
		change("new-files", "4")
		settle()
		Expect(read("files").Data).Should(HaveKeyWithValue("size", "4"))
		Expect(operations()).Should(HaveLen(1))
	})

	It("is applied when the step says, and again only when it is asked to", func() {
		waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(read("files").Data).Should(Equal(map[string]string{"of": "new-files", "size": "2"}))
		Expect(read("new-files-own")).ShouldNot(BeNil())
		Expect(read("old-files-own")).ShouldNot(BeNil(), "what only the old type had is there until the whole Operation has succeeded")
		Expect(operations()[0].Status.Migration).Should(Equal(&v2alpha1.OperationMigrationStatus{StepSession: "one", Healthy: true}))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunningWorkflow))
		Expect(app.Status.Services[0].Healthy).Should(BeFalse())
		Expect(app.Status.Services[0].Message).Should(ContainSubstring("is applied as new-files, and waits for Operation"))
		stands(common.ComponentMigrating)

		By("an edit after the step is not applied under the steps that follow it")
		waits("one", workflowv1alpha1.WorkflowStepPhaseSucceeded)
		change("new-files", "3")
		settle()
		Expect(read("files").Data).Should(HaveKeyWithValue("size", "2"))

		By("a restart of the step applies it")
		waits("two", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(read("files").Data).Should(HaveKeyWithValue("size", "3"))
		Expect(operations()[0].Status.Migration.StepSession).Should(Equal("two"))

		ends(v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(read("old-files-own")).Should(BeNil())
	})

	It("tells the step why it is not healthy", func() {
		change("new-files", "sick")
		waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(operations()[0].Status.Migration).Should(Equal(&v2alpha1.OperationMigrationStatus{StepSession: "one", Message: "feels sick"}))
		stands(common.ComponentMigrating)

		change("new-files", "5")
		settle()
		Expect(operations()[0].Status.Migration).Should(Equal(&v2alpha1.OperationMigrationStatus{StepSession: "one", Healthy: true}))
	})

	It("tells the step why it cannot be applied", func() {
		change("new-files", "broken")
		waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(operations()[0].Status.Migration.Healthy).Should(BeFalse())
		Expect(operations()[0].Status.Migration.Message).Should(ContainSubstring("conflicting values"))
	})

	Context("by a template that keeps what is left over", func() {
		BeforeEach(func() {
			// The outer BeforeEach made the template with Delete.
			tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "old-to-new"}}
			Expect(get(tmpl)).Should(Succeed())
			op := operations()[0]
			op.Status.Template = &v2alpha1.OperationTemplateSnapshot{Name: tmpl.Name, Namespace: tmpl.Namespace, Spec: *tmpl.Spec.DeepCopy()}
			op.Status.Template.Spec.Attach.Migration().Leftovers = v2alpha1.OperationLeftoversKeep
			op.Status.Phase = v2alpha1.OperationPhaseSucceeded
			Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
			settle()
			Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		})

		It("lets go of the old type's, and goes on collecting the new type's", func() {
			left := read("old-files-own")
			Expect(left).ShouldNot(BeNil())
			Expect(left.Labels).ShouldNot(HaveKey("app.oam.dev/name"))
			Expect(read("files").Labels).Should(HaveKey("app.oam.dev/name"))

			change("new-files", "less")
			settle()
			Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
			Expect(read("new-files-own")).Should(BeNil())
			Expect(read("old-files-own")).ShouldNot(BeNil())
		})
	})

	It("is left as a failed one left it, until it is put back", func() {
		ends(v2alpha1.OperationPhaseFailed)
		settle()
		Expect(app.Status.Services[0].Message).Should(ContainSubstring("is Failed"))
		stands(common.ComponentMigrationFailed)
		asItWas()

		change("old-files", "5")
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(read("files").Data).Should(Equal(map[string]string{"of": "old-files", "size": "5"}))
		Expect(operations()).Should(HaveLen(1))
		stands("")
	})

	It("goes on without a failed one that somebody skips", func() {
		ends(v2alpha1.OperationPhaseFailed)
		settle()
		asItWas()
		op := operations()[0]
		op.Status.Skipped = &v2alpha1.OperationSkipped{By: "ann", Time: metav1.Now()}
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		stands("")
		Expect(read("files").Data).Should(Equal(map[string]string{"of": "new-files", "size": "2"}))
		Expect(operations()).Should(HaveLen(1))
	})

	It("is put back after a failure that came once the new type was applied", func() {
		waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(read("new-files-own")).ShouldNot(BeNil())
		waits("one", workflowv1alpha1.WorkflowStepPhaseSucceeded)
		ends(v2alpha1.OperationPhaseFailed)
		settle()
		stands(common.ComponentMigrationFailed)
		Expect(read("files").Data).Should(HaveKeyWithValue("of", "new-files"))
		Expect(read("old-files-own")).ShouldNot(BeNil())

		change("old-files", "5")
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		stands("")
		Expect(read("files").Data).Should(Equal(map[string]string{"of": "old-files", "size": "5"}))
		Expect(read("old-files-own")).ShouldNot(BeNil())
		Expect(read("new-files-own")).Should(BeNil(), "what only the new type had is collected")
		Expect(operations()).Should(HaveLen(1), "going back is not a migration")
	})

	It("ends an Operation it no longer wants before it puts anything back", func() {
		change("old-files", "5")
		settle()
		Expect(operations()[0].Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(read("files").Data).Should(HaveKeyWithValue("size", "1"))
		ends(v2alpha1.OperationPhaseCancelled)
		settle()
		Expect(read("files").Data).Should(HaveKeyWithValue("size", "5"))
	})

	It("is not kept from drifting while the Operation has hold of it", func() {
		app.Status.Workflow.Suspend = true
		Expect(k8sClient.Status().Update(ctx, app)).Should(Succeed())
		Expect(k8sClient.Delete(ctx, read("old-files-kept"))).Should(Succeed())
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationWorkflowSuspending))
		Expect(read("old-files-kept")).Should(BeNil())

		By("one that no Operation has hold of is")
		Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.Operation{}, client.InNamespace(ns))).Should(Succeed())
		settle()
		Expect(read("old-files-kept")).ShouldNot(BeNil())
	})

	It("is not collected under an Operation the workflow no longer waits for", func() {
		app.Spec.Components = append(app.Spec.Components, common.ApplicationComponent{Name: "other", Type: "old-files", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}})
		step := workflowStep("other", "builtin-apply-component")
		step.Properties = &runtime.RawExtension{Raw: []byte(`{"component":"other"}`)}
		app.Spec.Workflow = &v1beta1.Workflow{Steps: []oamv1alpha1.WorkflowStep{step}}
		app.Spec.Policies = nil
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		settle()
		Expect(operations()[0].Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunningWorkflow))
		Expect(read("files")).ShouldNot(BeNil())

		ends(v2alpha1.OperationPhaseCancelled)
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(read("files")).Should(BeNil())
	})
})

func workflowStep(name, typ string) oamv1alpha1.WorkflowStep {
	return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: typ}}
}

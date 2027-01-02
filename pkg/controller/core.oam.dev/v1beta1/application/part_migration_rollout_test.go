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
	"fmt"
	"strings"
	"testing"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

var _ = Describe("An Application whose composition has a part that migrates", func() {
	ctx := context.Background()
	var (
		app   *v1beta1.Application
		ns    string
		specs int
	)

	// bucket makes a ConfigMap both types have and one of its own.
	bucket := func(name string) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
			Spec: v1beta1.ComponentDefinitionSpec{Workload: common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}},
				Schematic: &common.Schematic{CUE: &common.CUE{Template: fmt.Sprintf(`
output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name, data: {of: %[1]q, size: parameter.size}}
outputs: own: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "\(context.name)-%[1]s", data: of: %[1]q}
parameter: size: *"1" | string
`, name)}},
				Status: &common.Status{HealthPolicy: `isHealth: context.output.data.size != "sick"`, CustomStatus: `message: "feels \(context.output.data.size)"`}}}
	}
	// shop has a part of type typ, and another that reads which that is.
	shop := func(typ string) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "bucket-shop"},
			Spec: v1beta1.ComponentDefinitionSpec{Type: v1beta1.ComponentTypeComposition, Workload: common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"},
				Schematic: &common.Schematic{CUE: &common.CUE{Template: fmt.Sprintf(`
import "vela/composition"

parameter: size: *"1" | string
#apply: {
	store: composition.#Component & {$params: {name: "store", type: %q, properties: size: parameter.size,
		outputs: [{name: "of", valueFrom: "output.data.of"}]}}
	api: {if store.$returns.settled {composition.#Component & {$params: {name: "api", type: "old-bucket", properties: size: store.outputs.of}}}}
	outputs: {}
	errs: []
}
`, typ)}}}}
	}
	read := func(name string) *corev1.ConfigMap {
		GinkgoHelper()
		cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(cm), cm)
		Expect(client.IgnoreNotFound(err)).Should(Succeed())
		if err != nil {
			return nil
		}
		return cm
	}
	settle := func() {
		GinkgoHelper()
		for i := 0; i < 5; i++ {
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(app)})
			Expect(err).Should(Succeed())
		}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
	}
	// change publishes shop with its part as typ, and edits the Application for it to be rolled out.
	change := func(typ, size string) {
		GinkgoHelper()
		def := shop(typ)
		have := &v1beta1.ComponentDefinition{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(def), have)).Should(Succeed())
		have.Spec = def.Spec
		Expect(k8sClient.Update(ctx, have)).Should(Succeed())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
		app.Spec.Components[0].Properties = &runtime.RawExtension{Raw: []byte(fmt.Sprintf(`{"size":%q}`, size))}
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
	}
	operations := func() []v2alpha1.Operation {
		GinkgoHelper()
		list := &v2alpha1.OperationList{}
		Expect(k8sClient.List(ctx, list, client.InNamespace(ns))).Should(Succeed())
		return list.Items
	}
	ends := func(phase v2alpha1.OperationPhase) {
		GinkgoHelper()
		op := operations()[0]
		op.Status.Phase = phase
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
	}
	waits := func(session string, phase workflowv1alpha1.WorkflowStepPhase) {
		GinkgoHelper()
		op := operations()[0]
		op.Status.Phase = v2alpha1.OperationPhaseRunning
		op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{
			WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{
				ID: session, Name: "migrate", Type: "migrate-component", Phase: phase}}}}}}
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
	}
	// template is the template as an Operation keeps it once it has started.
	template := func() *v2alpha1.OperationTemplateSnapshot {
		GinkgoHelper()
		tmpl := &v2alpha1.OperationTemplate{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "old-to-new-bucket"}, tmpl)).Should(Succeed())
		return &v2alpha1.OperationTemplateSnapshot{Name: tmpl.Name, Namespace: tmpl.Namespace, Spec: *tmpl.Spec.DeepCopy()}
	}
	part := func() *common.ApplicationComponentStatus {
		GinkgoHelper()
		for i := range app.Status.Services {
			if app.Status.Services[i].Name == "web/store" {
				return &app.Status.Services[i]
			}
		}
		Fail("no status of web/store")
		return nil
	}
	asItWas := func() {
		GinkgoHelper()
		Expect(read("web-store").Data).Should(Equal(map[string]string{"of": "old-bucket", "size": "1"}))
		Expect(read("web-store-old-bucket")).ShouldNot(BeNil())
		Expect(read("web-store-new-bucket")).Should(BeNil())
		Expect(read("web-api").Data).Should(HaveKeyWithValue("size", "old-bucket"))
	}

	BeforeEach(func() {
		featuregatetesting.SetFeatureGateDuringTest(GinkgoTB(), utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
		featuregatetesting.SetFeatureGateDuringTest(GinkgoTB(), utilfeature.DefaultMutableFeatureGate, features.EnableCompositions, true)
		specs++
		ns = fmt.Sprintf("part-migration-%d", specs)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).Should(Succeed())
		Expect(client.IgnoreAlreadyExists(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}}))).Should(Succeed())
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "old-to-new-bucket"}}
		tmpl.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "old-bucket", To: "new-bucket", Leftovers: v2alpha1.OperationLeftoversDelete}}
		tmpl.Spec.Workflow.Steps = append(tmpl.Spec.Workflow.Steps, workflowStep("migrate", "migrate-component"))
		app = &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "shop", Annotations: map[string]string{oam.AnnotationComponentChangedBy: `{"web":"ann"}`}},
			Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "web", Type: "bucket-shop", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}}}}
		for _, obj := range []client.Object{bucket("old-bucket"), bucket("new-bucket"), shop("old-bucket"), tmpl, app} {
			Expect(k8sClient.Create(ctx, obj)).Should(Succeed())
		}
		DeferCleanup(func() {
			Expect(k8sClient.Delete(ctx, tmpl)).Should(Succeed())
			// Nothing but the Operation controller, which is not here, ends one.
			for _, op := range operations() {
				op.Status.Phase = v2alpha1.OperationPhaseCancelled
				Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
			}
			Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
			defer func() { Expect(k8sClient.Delete(ctx, shop("old-bucket"))).Should(Succeed()) }()
			for i := 0; i < 5; i++ {
				_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(app)})
				Expect(err).Should(Succeed())
			}
			for _, name := range []string{"web-store", "web-store-old-bucket", "web-store-new-bucket", "web-api"} {
				Expect(read(name)).Should(BeNil(), "nothing of either type is left behind")
			}
		})
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning), "%+v", app.Status.Services)
		change("new-bucket", "2")
		settle()
	})

	It("waits for the Operation, which applies it, and then has the new type", func() {
		Expect(operations()).Should(HaveLen(1))
		op := operations()[0]
		Expect(op.Spec.Migration).Should(Equal(&v2alpha1.OperationMove{Part: "web/store", From: "old-bucket", To: "new-bucket", Revision: "shop-v1", ChangedBy: "ann"}))
		Expect(op.Spec.Target).Should(Equal(&v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "web"}))
		Expect(op.Spec.Clusters).Should(Equal([]string{"local"}))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunningWorkflow))
		Expect(app.Status.Services[0].Healthy).Should(BeFalse())
		Expect(part().Message).Should(Equal("waits for Operation " + op.Name + " to migrate it from old-bucket to new-bucket"))
		Expect(part().Migration).Should(Equal(&common.ComponentMigrationStatus{State: common.ComponentMigrating, Operation: op.Name, From: "old-bucket", To: "new-bucket"}))
		asItWas()

		By("its step has it applied beside what it was")
		waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(read("web-store").Data).Should(Equal(map[string]string{"of": "new-bucket", "size": "2"}))
		Expect(read("web-store-new-bucket")).ShouldNot(BeNil())
		Expect(read("web-store-old-bucket")).ShouldNot(BeNil())
		Expect(read("web-api").Data).Should(HaveKeyWithValue("size", "old-bucket"))
		Expect(operations()[0].Status.Migration).Should(Equal(&v2alpha1.OperationMigrationStatus{StepSession: "one", Healthy: true}))
		Expect(part().Message).Should(Equal("is applied as new-bucket, and waits for Operation " + op.Name + " to finish"))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunningWorkflow))

		By("the rollout goes on once the Operation is over")
		waits("one", workflowv1alpha1.WorkflowStepPhaseSucceeded)
		ends(v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(part().Healthy).Should(BeTrue())
		Expect(part().Migration).Should(BeNil())
		Expect(read("web-api").Data).Should(HaveKeyWithValue("size", "new-bucket"))
		Expect(read("web-store-old-bucket")).Should(BeNil())

		By("a later edit migrates nothing")
		change("new-bucket", "3")
		settle()
		Expect(read("web-store").Data).Should(HaveKeyWithValue("size", "3"))
		Expect(operations()).Should(HaveLen(1))
	})

	It("is previewed as it is once it has been migrated", func() {
		preview := func() string {
			GinkgoHelper()
			plans, err := PlanApplication(ctx, k8sClient, app, nil)
			Expect(err).Should(Succeed())
			var text strings.Builder
			WriteCompositionPlans(&text, "shop", []string{"web"}, plans)
			return text.String()
		}
		for range 2 {
			Expect(preview()).Should(And(
				ContainSubstring("#   > shop.web.store is migrated from old-bucket to new-bucket first, by an Operation of old-to-new-bucket\n"),
				ContainSubstring("#   + shop.web.store (new-bucket)\n"),
				ContainSubstring("#   - shop.web.store (old-bucket)\n"),
				Not(ContainSubstring("can't change"))))
			waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
			settle()
			if read("web-store-new-bucket") != nil {
				break
			}
		}
		asked := len(operations())
		preview()
		Expect(operations()).Should(HaveLen(asked))
	})

	It("keeps what the old type made where the template says so", func() {
		op := operations()[0]
		op.Status.Template = template()
		op.Status.Template.Spec.Attach.Migration().Leftovers = v2alpha1.OperationLeftoversKeep
		op.Status.Phase = v2alpha1.OperationPhaseSucceeded
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		left := read("web-store-old-bucket")
		Expect(left).ShouldNot(BeNil())
		Expect(left.Labels).ShouldNot(HaveKey(oam.LabelAppName))
		Expect(k8sClient.Delete(ctx, left)).Should(Succeed())
	})

	It("tells the step why it is not healthy", func() {
		change("new-bucket", "sick")
		waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(operations()[0].Status.Migration).Should(Equal(&v2alpha1.OperationMigrationStatus{StepSession: "one", Message: "feels sick"}))
		Expect(part().Message).Should(ContainSubstring("feels sick"))
	})

	It("is left as a failed one left it, and goes on once that is skipped", func() {
		ends(v2alpha1.OperationPhaseFailed)
		settle()
		Expect(part().Message).Should(ContainSubstring("is Failed. Restart it, skip it, or go back to old-bucket"))
		Expect(part().Migration.State).Should(Equal(common.ComponentMigrationFailed))
		asItWas()

		op := operations()[0]
		op.Status.Template = template()
		op.Status.Skipped = &v2alpha1.OperationSkipped{By: "ann", Time: metav1.Now()}
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(read("web-store").Data).Should(HaveKeyWithValue("of", "new-bucket"))
		Expect(read("web-store-old-bucket")).Should(BeNil())
	})

	It("is applied again by the step of a restarted Operation", func() {
		waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		ends(v2alpha1.OperationPhaseFailed)
		settle()
		Expect(part().Message).Should(ContainSubstring("is Failed. Restart it, skip it, or go back to old-bucket"))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunningWorkflow))
		Expect(read("web-store-old-bucket")).ShouldNot(BeNil())

		waits("two", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(operations()[0].Status.Migration).Should(Equal(&v2alpha1.OperationMigrationStatus{StepSession: "two", Healthy: true}))
		ends(v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(operations()).Should(HaveLen(1))
	})

	It("is put back before it is applied, once the Operation has ended", func() {
		change("old-bucket", "5")
		settle()
		Expect(operations()[0].Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(read("web-store").Data).Should(HaveKeyWithValue("size", "1"))
		ends(v2alpha1.OperationPhaseCancelled)
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(read("web-store").Data).Should(HaveKeyWithValue("size", "5"))
		Expect(operations()).Should(HaveLen(1))
	})

	It("is put back after it is applied, and takes up what it was", func() {
		waits("one", workflowv1alpha1.WorkflowStepPhaseRunning)
		settle()
		Expect(read("web-store-new-bucket")).ShouldNot(BeNil())
		ends(v2alpha1.OperationPhaseFailed)
		change("old-bucket", "5")
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning))
		Expect(read("web-store").Data).Should(Equal(map[string]string{"of": "old-bucket", "size": "5"}))
		Expect(read("web-store-old-bucket")).ShouldNot(BeNil())
		Expect(read("web-store-new-bucket")).Should(BeNil())
		Expect(operations()).Should(HaveLen(1))
	})

	It("is not kept from drifting while the Operation has hold of it", func() {
		app.Status.Workflow.Suspend = true
		Expect(k8sClient.Status().Update(ctx, app)).Should(Succeed())
		Expect(k8sClient.Delete(ctx, read("web-store-old-bucket"))).Should(Succeed())
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationWorkflowSuspending))
		Expect(read("web-store-old-bucket")).Should(BeNil())
	})

	It("gives way to the migration of its whole component", func() {
		whole := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "shop-to-bucket"}}
		whole.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "bucket-shop", To: "old-bucket", Leftovers: v2alpha1.OperationLeftoversDelete}}
		whole.Spec.Workflow.Steps = append(whole.Spec.Workflow.Steps, workflowStep("migrate", "migrate-component"))
		Expect(k8sClient.Create(ctx, whole)).Should(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, whole)).Should(Succeed()) })
		ofPart := operations()[0]
		end := func(part bool, phase v2alpha1.OperationPhase) {
			GinkgoHelper()
			for _, op := range operations() {
				if (op.Spec.Migration.Part != "") == part {
					op.Status.Phase = phase
					Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
				}
			}
		}
		app.Spec.Components[0].Type = "old-bucket"
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		settle()
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&ofPart), &ofPart)).Should(Succeed())
		Expect(ofPart.Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(read("web-store")).ShouldNot(BeNil())
		end(true, v2alpha1.OperationPhaseCancelled)
		settle()
		Expect(operations()).Should(HaveLen(2))
		Expect(read("web-store")).ShouldNot(BeNil())
		end(false, v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning), "%+v", app.Status.Services)
		Expect(read("web").Data).Should(HaveKeyWithValue("of", "old-bucket"))
		Expect(read("web-store")).Should(BeNil())
		Expect(read("web-store-old-bucket")).Should(BeNil())
	})

	It("goes with its component once the Operation has ended", func() {
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
		app.Spec.Components = []common.ApplicationComponent{{Name: "other", Type: "old-bucket", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}}
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		settle()
		Expect(operations()[0].Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(read("web-store")).ShouldNot(BeNil())
		ends(v2alpha1.OperationPhaseCancelled)
		settle()
		Expect(read("web-store")).Should(BeNil())
	})
})

func TestWhoLedToAPartsMigration(t *testing.T) {
	comp := func(size string) []common.ApplicationComponent {
		return []common.ApplicationComponent{{Name: "web", Type: "bucket-shop", Properties: &runtime.RawExtension{Raw: []byte(fmt.Sprintf(`{"size":%q}`, size))}}}
	}
	rev := func(size string) *v1beta1.ApplicationRevision {
		out := &v1beta1.ApplicationRevision{}
		out.Spec.Application.Spec.Components = comp(size)
		return out
	}
	for name, tc := range map[string]struct {
		auto      string
		last, now *v1beta1.ApplicationRevision
		who       string
	}{
		"whoever changed the component":                        {"", rev("1"), rev("2"), "ann"},
		"whoever last did, where it is rolled out again":       {"", rev("1"), rev("1"), "ann"},
		"nobody, where the new definition was taken by itself": {"true", rev("1"), rev("1"), ""},
		"whoever changed it along with that":                   {"true", rev("1"), rev("2"), "ann"},
		"whoever made it":                                      {"true", nil, rev("1"), "ann"},
	} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{oam.AnnotationComponentChangedBy: `{"web":"ann"}`, oam.AnnotationAutoUpdate: tc.auto}}}
			p := &partMigrations{h: &AppHandler{app: app}, on: &migrations{now: tc.now}, last: tc.last}
			require.Equal(t, tc.who, p.changedBy("web"))
		})
	}
}

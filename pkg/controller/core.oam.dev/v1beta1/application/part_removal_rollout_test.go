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
	"encoding/json"
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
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
	"github.com/oam-dev/kubevela/pkg/oam/deletedby"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var _ = Describe("An Application whose composition drops a part that an Operation runs for", func() {
	ctx := context.Background()
	var (
		app   *v1beta1.Application
		tmpl  *v2alpha1.OperationTemplate
		ns    string
		specs int
	)

	// shop has each of parts.
	shop := func(parts ...string) *v1beta1.ComponentDefinition {
		made := ""
		for _, p := range parts {
			made += fmt.Sprintf("\t%[1]s: composition.#Component & {$params: {name: %[1]q, type: \"kept-bucket\", properties: size: parameter.size}}\n", p)
		}
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "bucket-shelf"},
			Spec: v1beta1.ComponentDefinitionSpec{Type: v1beta1.ComponentTypeComposition, Workload: common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"},
				Schematic: &common.Schematic{CUE: &common.CUE{Template: `
import "vela/composition"

parameter: size: *"1" | string
#apply: {
` + made + `	outputs: {}
	errs: []
}
`}}}}
	}
	has := func(name string) bool {
		GinkgoHelper()
		err := k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, &corev1.ConfigMap{})
		Expect(client.IgnoreNotFound(err)).Should(Succeed())
		return err == nil
	}
	reconciled := func(times int) {
		GinkgoHelper()
		for i := 0; i < times; i++ {
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(app)})
			Expect(err).Should(Succeed())
		}
	}
	settle := func() {
		GinkgoHelper()
		reconciled(5)
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
	}
	// change publishes the composition with parts, and edits the Application for it to be rolled out.
	change := func(size string, parts ...string) {
		GinkgoHelper()
		def := shop(parts...)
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
	// ends has the Operation for the removal of part be over.
	ends := func(part string, phase v2alpha1.OperationPhase) {
		GinkgoHelper()
		for _, op := range operations() {
			if op.Spec.Removal.Component.Part == part && !op.IsTerminal() {
				op.Status.Phase = phase
				Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
				return
			}
		}
		Fail("no Operation for " + part)
	}
	leaving := func() []string {
		var out []string
		for _, l := range app.Status.Leaving {
			out = append(out, l.Part+" "+string(l.State))
		}
		return out
	}

	BeforeEach(func() {
		featuregatetesting.SetFeatureGateDuringTest(GinkgoTB(), utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
		featuregatetesting.SetFeatureGateDuringTest(GinkgoTB(), utilfeature.DefaultMutableFeatureGate, features.EnableCompositions, true)
		specs++
		ns = fmt.Sprintf("part-removal-%d", specs)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).Should(Succeed())
		Expect(client.IgnoreAlreadyExists(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}}))).Should(Succeed())
		tmpl = &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "bucket-last-backup"}}
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, AllowedComponentTypes: []string{"kept-bucket"}, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
		tmpl.Spec.Workflow.Steps = append(tmpl.Spec.Workflow.Steps, workflowStep("back-up", "suspend"))
		bucket := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "kept-bucket"},
			Spec: v1beta1.ComponentDefinitionSpec{Workload: common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}},
				Schematic: &common.Schematic{CUE: &common.CUE{Template: `
output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name, data: size: parameter.size}
parameter: size: *"1" | string
`}}}}
		app = &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "shop", Annotations: map[string]string{oam.AnnotationComponentChangedBy: `{"web":"ann"}`}},
			Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "web", Type: "bucket-shelf", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}}}}
		for _, obj := range []client.Object{bucket, shop("store", "logs"), tmpl, app} {
			Expect(k8sClient.Create(ctx, obj)).Should(Succeed())
		}
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, tmpl))).Should(Succeed())
			for _, op := range operations() {
				if !op.IsTerminal() {
					op.Status.Phase = v2alpha1.OperationPhaseSucceeded
					Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
				}
			}
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, app))).Should(Succeed())
			reconciled(5)
			Expect(k8sClient.Delete(ctx, shop())).Should(Succeed())
			Expect(has("web-store") || has("web-logs")).Should(BeFalse(), "nothing is left behind")
		})
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning), "%+v", app.Status.Services)
		Expect(operations()).Should(BeEmpty())
	})

	It("carries on without the part, which stays until the Operation has run", func() {
		change("2", "logs")
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning), "%+v", app.Status.Services)
		Expect(operations()).Should(HaveLen(1))
		op := operations()[0]
		Expect(op.Spec.Template).Should(Equal("bucket-last-backup"))
		Expect(op.Spec.Target).Should(Equal(&v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "web"}))
		Expect(op.Spec.Clusters).Should(Equal([]string{"local"}))
		Expect(op.Spec.Removal.Component).Should(Equal(&v2alpha1.OperationLeavingComponent{Part: "web/store", Type: "kept-bucket", Revision: "shop-v1", Namespace: ns}))
		Expect(op.Spec.Removal.RemovedBy).Should(Equal(&v2alpha1.OperationRemovedBy{User: "ann"}))
		Expect(has("web-store")).Should(BeTrue())
		Expect(app.Status.Leaving).Should(HaveLen(1))
		Expect(app.Status.Leaving[0]).Should(And(HaveField("Component", "web"), HaveField("Part", "web/store"), HaveField("Type", "kept-bucket"), HaveField("Cluster", "local"),
			HaveField("Revision", "shop-v1"), HaveField("Operation", op.Name), HaveField("State", common.LeavingWaiting)))
		held := app.Status.GetCondition(tenancy.ConditionComponentRemovalHeld)
		Expect(held.Status).Should(Equal(corev1.ConditionTrue))
		Expect(held.Message).Should(HavePrefix("web/store is still in cluster local: "))

		By("another rollout meanwhile starts no other")
		change("3", "logs")
		settle()
		Expect(operations()).Should(HaveLen(1))
		Expect(leaving()).Should(Equal([]string{"web/store Waiting"}))

		ends("web/store", v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(has("web-store")).Should(BeFalse())
		Expect(has("web-logs")).Should(BeTrue())
		Expect(app.Status.Leaving).Should(BeEmpty())
		Expect(app.Status.GetCondition(tenancy.ConditionComponentRemovalHeld).Status).Should(Equal(corev1.ConditionFalse))
	})

	It("is not kept from drifting while it waits", func() {
		change("2", "logs")
		settle()
		Expect(k8sClient.Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "web-store"}})).Should(Succeed())
		settle()
		Expect(has("web-store")).Should(BeFalse())
	})

	It("keeps the part where the Operation failed, until that is skipped", func() {
		change("2", "logs")
		settle()
		ends("web/store", v2alpha1.OperationPhaseFailed)
		settle()
		Expect(leaving()).Should(Equal([]string{"web/store Failed"}))
		Expect(has("web-store")).Should(BeTrue())
		op := operations()[0]
		op.Status.Skipped = &v2alpha1.OperationSkipped{By: "ann", Time: metav1.Now()}
		Expect(k8sClient.Status().Update(ctx, &op)).Should(Succeed())
		settle()
		Expect(has("web-store")).Should(BeFalse())
		Expect(app.Status.Leaving).Should(BeEmpty())
	})

	It("keeps a part that is put back, once the Operation has ended", func() {
		change("2", "logs")
		settle()
		change("3", "store", "logs")
		settle()
		Expect(operations()[0].Status.Request.Action).Should(Equal(v2alpha1.OperationActionTerminate))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunningWorkflow), "%+v", app.Status.Workflow)
		Expect(app.Status.Services).Should(ContainElement(And(HaveField("Name", "web/store"), HaveField("Healthy", false),
			HaveField("Message", "waits for Operation "+operations()[0].Name+", which was removing it, to end"))))
		ends("web/store", v2alpha1.OperationPhaseCancelled)
		settle()
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning), "%+v", app.Status.Services)
		Expect(has("web-store")).Should(BeTrue())
		Expect(app.Status.Leaving).Should(BeEmpty())
	})

	It("runs them one after another when the component goes", func() {
		app.Spec.Components = []common.ApplicationComponent{{Name: "other", Type: "kept-bucket", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}}
		metav1.SetMetaDataAnnotation(&app.ObjectMeta, oam.AnnotationComponentRemovedBy, `{"web":{"user":"bob"}}`)
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		settle()
		Expect(operations()[0].Spec.Removal.RemovedBy).Should(Equal(&v2alpha1.OperationRemovedBy{User: "bob"}))
		Expect(leaving()).Should(Equal([]string{"web/logs Waiting"}))
		Expect(app.Status.Phase).Should(Equal(common.ApplicationRunning), "%+v", app.Status.Services)
		ends("web/logs", v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(has("web-logs")).Should(BeFalse())
		Expect(leaving()).Should(Equal([]string{"web/store Waiting"}))
		Expect(operations()).Should(HaveLen(2))
		ends("web/store", v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(has("web-store")).Should(BeFalse())
		Expect(app.Status.Leaving).Should(BeEmpty())
	})

	It("runs them when the Application is deleted", func() {
		change("2", "logs")
		settle()
		value, err := json.Marshal(deletedby.Record{User: "cat", UID: app.UID, At: metav1.Now()})
		Expect(err).Should(Succeed())
		metav1.SetMetaDataAnnotation(&app.ObjectMeta, oam.AnnotationDeletedBy, string(value))
		Expect(k8sClient.Update(ctx, app)).Should(Succeed())
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		settle()
		Expect(has("web-store") && has("web-logs")).Should(BeTrue())
		Expect(leaving()).Should(ConsistOf("web/store Waiting"))
		ends("web/store", v2alpha1.OperationPhaseSucceeded)
		settle()
		Expect(has("web-store")).Should(BeFalse())
		Expect(leaving()).Should(Equal([]string{"web/logs Waiting"}))
		Expect(operations()).Should(HaveLen(2))
		for _, op := range operations() {
			by := map[string]string{"web/store": "ann", "web/logs": "cat"}[op.Spec.Removal.Component.Part]
			Expect(op.Spec.Removal.RemovedBy.User).Should(Equal(by), op.Spec.Removal.Component.Part)
		}
		ends("web/logs", v2alpha1.OperationPhaseSucceeded)
		reconciled(5)
		Expect(has("web-logs")).Should(BeFalse())
		Expect(client.IgnoreNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app))).Should(Succeed())
	})

	It("drops it at once where there is no template for it", func() {
		Expect(k8sClient.Delete(ctx, tmpl)).Should(Succeed())
		change("2", "logs")
		settle()
		Expect(operations()).Should(BeEmpty())
		Expect(has("web-store")).Should(BeFalse())
		Expect(app.Status.Leaving).Should(BeEmpty())
	})

	It("says so beforehand, and starts nothing", func() {
		preview := func() string {
			GinkgoHelper()
			plans, err := PlanApplication(ctx, k8sClient, app, nil)
			Expect(err).Should(Succeed())
			var text strings.Builder
			WriteCompositionPlans(&text, "shop", []string{"web"}, plans)
			return text.String()
		}
		says := And(ContainSubstring("#   > shop.web.store (kept-bucket) goes once an Operation of bucket-last-backup has run\n"),
			ContainSubstring("#   - shop.web.store (kept-bucket)\n"), Not(ContainSubstring("web.logs (kept-bucket) goes")))
		change("2", "logs")
		Expect(preview()).Should(says)
		Expect(operations()).Should(BeEmpty())
		settle()
		Expect(preview()).Should(says)
		Expect(operations()).Should(HaveLen(1))
	})
})

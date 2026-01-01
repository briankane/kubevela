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
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/testutil"
	"github.com/oam-dev/kubevela/pkg/oam/util"
)

// thingAPI is an API of named things on the test's host: PUT makes one, GET
// reads it, DELETE removes it, failing while failDelete is set.
type thingAPI struct {
	mu         sync.Mutex
	items      map[string]bool
	calls      []string
	failDelete bool
}

func (a *thingAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	name := strings.TrimPrefix(r.URL.Path, "/things/")
	a.calls = append(a.calls, r.Method+" "+name)
	switch r.Method {
	case http.MethodPut:
		_, _ = io.ReadAll(r.Body)
		a.items[name] = true
	case http.MethodGet:
		if !a.items[name] {
			w.WriteHeader(http.StatusNotFound)
		}
	case http.MethodDelete:
		if a.failDelete {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		delete(a.items, name)
	}
}

func (a *thingAPI) take() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.calls
	a.calls = nil
	return c
}

const compThingTemplate = `import (
	"vela/composition"
	"vela/http"
)

parameter: {base: string}
#apply: {
	put: http.#Put & {$params: {url: "\(parameter.base)/things/\(context.name)", request: body: "x"}}
	rec: {if put.$returns.statusCode < 300 {composition.#Record & {$params: {kind: "thing", id: {name: context.name}, fields: {}}}}}
	outputs: {name: context.name}
	errs: [if put.$returns.statusCode >= 300 {"PUT returned \(put.$returns.statusCode)"}]
}
#read: {
	get: http.#Get & {$params: url: "\(parameter.base)/things/\(context.name)"}
	exists: get.$returns.statusCode == 200
	drift: []
	keep: {}
	outputs: {}
}
#delete: {
	_recorded: len([for r in context.records if r.kind == "thing" {r}]) > 0
	del: {if _recorded {http.#Delete & {$params: url: "\(parameter.base)/things/\(context.name)"}}}
	errs: [if _recorded if del.$returns.statusCode >= 300 {"DELETE returned \(del.$returns.statusCode)"}]
}
`

// compResTemplate keeps a thing through #Resource, so placements that
// record it with different sizes conflict.
const compResTemplate = `import (
	"encoding/json"
	"vela/composition"
	"vela/http"
)

parameter: {base: string, size: string}
_url: "\(parameter.base)/things/\(context.name)"
#apply: composition.#Resource & {
	kind:  "thing"
	known: true
	desired: {size: parameter.size}
	#get: {
		_r: http.#Get & {$params: url: _url}
		$params: {method: "GET", url: _url}
		status: _r.$returns.statusCode
		response: {}
	}
	#create: {
		_r: http.#Put & {$params: {url: _url, request: body: json.Marshal(desired)}}
		$params: {method: "PUT", url: _url}
		status: _r.$returns.statusCode
		response: desired
	}
	#update: #create
	state: _
	id: {name: context.name}
	outputs: {}
}
`

// compPairTemplate makes a thing and a plain ConfigMap that carries the
// thing's output.
const compPairTemplate = `import "vela/composition"

parameter: {base: string}
#apply: {
	a: composition.#Component & {$params: {name: "a", type: "comp-thing", properties: {base: parameter.base}}}
	cm: composition.#Component & {$params: {name: "cm", type: "comp-cm", properties: {v: a.outputs.name}}}
	outputs: {thing: a.outputs.name}
	errs: []
}
`

const compCMTemplate = `output: {
	apiVersion: "v1"
	kind:       "ConfigMap"
	metadata: name: context.name
	data: v: parameter.v
}
parameter: {v: string}
`

// compExposeTemplate passes on a plain part's live data through the part's
// outputs, as an Application component would.
const compExposeTemplate = `import "vela/composition"

parameter: {v: string}
#apply: {
	cm: composition.#Component & {$params: {name: "cm", type: "comp-cm", properties: {v: parameter.v},
		outputs: [{name: "v", valueFrom: "output.data.v"}]}}
	outputs: {if cm.$returns.settled {v: cm.outputs.v}}
	errs: []
}
`

// compNoteTrait only adds an object: a ConfigMap naming the composition's
// output.
const compNoteTrait = `outputs: note: {
	apiVersion: "v1"
	kind:       "ConfigMap"
	metadata: name: "\(context.name)-note"
	data: thing: context.output.name
}
parameter: {}
`

// compLabelTrait patches the workload, which a composition does not have.
const compLabelTrait = `patch: metadata: labels: team: parameter.team
parameter: {team: string}
`

func traitDef(name, tmpl string) *v1beta1.TraitDefinition {
	return &v1beta1.TraitDefinition{
		TypeMeta:   metav1.TypeMeta{Kind: "TraitDefinition", APIVersion: "core.oam.dev/v1beta1"},
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system"},
		Spec:       v1beta1.TraitDefinitionSpec{Schematic: &common.Schematic{CUE: &common.CUE{Template: tmpl}}},
	}
}

func compositionDef(name, tmpl string, composite bool) *v1beta1.ComponentDefinition {
	cd := &v1beta1.ComponentDefinition{
		TypeMeta:   metav1.TypeMeta{Kind: "ComponentDefinition", APIVersion: "core.oam.dev/v1beta1"},
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system"},
		Spec: v1beta1.ComponentDefinitionSpec{
			Workload:  common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"},
			Schematic: &common.Schematic{CUE: &common.CUE{Template: tmpl}},
		},
	}
	if composite {
		cd.Spec.Type = v1beta1.ComponentTypeComposition
		cd.Spec.Status = &common.Status{HealthPolicy: "isHealth: context.observed.exists"}
	}
	return cd
}

func compositionApp(name, namespace string, comps ...common.ApplicationComponent) *v1beta1.Application {
	return &v1beta1.Application{
		TypeMeta:   metav1.TypeMeta{Kind: "Application", APIVersion: "core.oam.dev/v1beta1"},
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec:       v1beta1.ApplicationSpec{Components: comps},
	}
}

func compositionComponent(name, typ, base string) common.ApplicationComponent {
	return common.ApplicationComponent{Name: name, Type: typ,
		Properties: &runtime.RawExtension{Raw: []byte(fmt.Sprintf(`{"base":%q}`, base))}}
}

var _ = Describe("Compositions", Ordered, func() {
	ctx := context.Background()
	namespace := "compositions"
	var api *thingAPI
	var srv *httptest.Server

	BeforeAll(func() {
		Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableCompositions=true")).To(Succeed())
		Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}})).
			Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		for _, cd := range []*v1beta1.ComponentDefinition{
			compositionDef("comp-thing", compThingTemplate, true),
			compositionDef("comp-pair", compPairTemplate, true),
			compositionDef("comp-cm", compCMTemplate, false),
			compositionDef("comp-expose", compExposeTemplate, true),
			compositionDef("comp-res", compResTemplate, true),
		} {
			Expect(k8sClient.Create(ctx, cd)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		}
		deploy, err := os.ReadFile("../../../../../charts/vela-core/definitions/deploy.yaml")
		Expect(err).NotTo(HaveOccurred())
		step := &v1beta1.WorkflowStepDefinition{}
		Expect(yaml.Unmarshal([]byte(strings.ReplaceAll(string(deploy), `{{ include "systemDefinitionNamespace" . }}`, "vela-system")), step)).To(Succeed())
		Expect(k8sClient.Create(ctx, step)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		for _, td := range []*v1beta1.TraitDefinition{traitDef("comp-note", compNoteTrait), traitDef("comp-label", compLabelTrait)} {
			Expect(k8sClient.Create(ctx, td)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		}
		api = &thingAPI{items: map[string]bool{}}
		srv = httptest.NewServer(api)
	})

	AfterAll(func() {
		srv.Close()
		Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableCompositions=false")).To(Succeed())
	})

	reconcileUntil := func(key types.NamespacedName, done func(*v1beta1.Application) bool) *v1beta1.Application {
		app := &v1beta1.Application{}
		for i := 0; i < 8; i++ {
			testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
			if err := k8sClient.Get(ctx, key, app); err != nil {
				return nil
			}
			if done(app) {
				return app
			}
		}
		return app
	}
	service := func(app *v1beta1.Application, name string) *common.ApplicationComponentStatus {
		for i := range app.Status.Services {
			if app.Status.Services[i].Name == name {
				return &app.Status.Services[i]
			}
		}
		return nil
	}
	rootCompositions := func(app *v1beta1.Application) []string {
		rt := &v1beta1.ResourceTracker{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: fmt.Sprintf("%s-%s", app.Name, app.Namespace)}, rt)).To(Succeed())
		var paths []string
		for _, e := range rt.Spec.Compositions {
			paths = append(paths, e.Path)
		}
		return paths
	}

	It("converges, keeps its state on the root tracker, and reports its parts", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "pair"}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace,
			compositionComponent("p", "comp-pair", srv.URL),
			common.ApplicationComponent{Name: "keep", Type: "comp-cm", Properties: &runtime.RawExtension{Raw: []byte(`{"v":"k"}`)}},
		))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		Expect(api.take()).To(Equal([]string{"PUT a", "GET a"}))

		p := service(app, "p")
		Expect(p).NotTo(BeNil(), "%+v", app.Status.Services)
		Expect(p.Healthy).To(BeTrue())
		Expect(p.Details).To(HaveKeyWithValue("thing", "a"))
		Expect(service(app, "p/a")).NotTo(BeNil(), "%+v", app.Status.Services)
		Expect(service(app, "p/a").Details).To(HaveKeyWithValue("name", "a"))
		Expect(service(app, "p/cm")).NotTo(BeNil())
		Expect(service(app, "p/cm").Healthy).To(BeTrue())
		cm := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: "p-cm"}, cm)).To(Succeed())
		Expect(cm.Data).To(HaveKeyWithValue("v", "a"))
		Expect(rootCompositions(app)).To(ConsistOf("p", "p/a", "p/cm"))

		By("a later reconcile, with only the tracker to go on, calls nothing")
		testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
		Expect(api.take()).To(BeEmpty())

		By("removing the component runs its #delete and deletes its plain part")
		Expect(k8sClient.Get(ctx, key, app)).To(Succeed())
		app.Spec.Components = app.Spec.Components[1:]
		Expect(k8sClient.Update(ctx, app)).To(Succeed())
		app = reconcileUntil(key, func(a *v1beta1.Application) bool {
			return a.Status.Phase == common.ApplicationRunning && service(a, "p") == nil
		})
		Expect(api.take()).To(Equal([]string{"DELETE a"}))
		Expect(service(app, "p/a")).To(BeNil())
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: "p-cm"}, cm)).To(Satisfy(func(err error) bool {
			return err != nil || !cm.DeletionTimestamp.IsZero()
		}))
		Expect(rootCompositions(app)).To(BeEmpty())
	})

	Context("with a hook that runs before one leaves", func() {
		operations := func(app string) []v2alpha1.Operation {
			list := &v2alpha1.OperationList{}
			Expect(k8sClient.List(ctx, list, client.InNamespace(namespace))).To(Succeed())
			return slices.DeleteFunc(list.Items, func(op v2alpha1.Operation) bool { return op.Spec.Target.ApplicationName() != app })
		}
		succeeds := func(op *v2alpha1.Operation) {
			op.Status.Phase, op.Status.CompletionTime = v2alpha1.OperationPhaseSucceeded, ptr.To(metav1.Now())
			Expect(k8sClient.Status().Update(ctx, op)).To(Succeed())
		}
		running := func(name string, comps ...common.ApplicationComponent) *v1beta1.Application {
			key := types.NamespacedName{Namespace: namespace, Name: name}
			Expect(k8sClient.Create(ctx, compositionApp(name, namespace, comps...))).To(Succeed())
			app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
			Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
			api.take()
			return app
		}

		BeforeEach(func() {
			Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableOperations=true")).To(Succeed())
			tmpl := hookFor("last-backup", "comp-pair", "comp-thing")
			tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: operation.RemoveStepType}}}
			Expect(k8sClient.Create(ctx, tmpl)).To(Succeed())
			DeferCleanup(func() {
				Expect(k8sClient.Delete(ctx, tmpl)).To(Succeed())
				Expect(k8sClient.DeleteAllOf(ctx, &v2alpha1.Operation{}, client.InNamespace(namespace))).To(Succeed())
				Expect(utilfeature.DefaultMutableFeatureGate.Set("EnableOperations=false")).To(Succeed())
			})
		})

		It("keeps one that is removed as it is until its Operation lets it go", func() {
			app := running("hooked", compositionComponent("hp", "comp-pair", srv.URL),
				common.ApplicationComponent{Name: "hooked-keep", Type: "comp-cm", Properties: &runtime.RawExtension{Raw: []byte(`{"v":"k"}`)}})
			key := client.ObjectKeyFromObject(app)
			app.Spec.Components = app.Spec.Components[1:]
			Expect(k8sClient.Update(ctx, app)).To(Succeed())
			app = reconcileUntil(key, func(a *v1beta1.Application) bool { return len(a.Status.Leaving) > 0 })
			for range 2 {
				testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
			}
			Expect(api.take()).NotTo(ContainElement(HavePrefix("DELETE")))
			Expect(app.Status.Leaving).To(HaveLen(1))
			Expect(app.Status.Leaving[0].Component).To(Equal("hp"))
			Expect(app.Status.Leaving[0].Type).To(Equal("comp-pair"))
			Expect(app.Status.Leaving[0].Namespace).To(Equal(namespace))
			Expect(rootCompositions(app)).To(ConsistOf("hp", "hp/a", "hp/cm"))
			Expect(operations(app.Name)).To(HaveLen(1))

			succeeds(&operations(app.Name)[0])
			app = reconcileUntil(key, func(a *v1beta1.Application) bool { return len(a.Status.Leaving) == 0 })
			Expect(api.take()).To(Equal([]string{"DELETE a"}))
			Expect(app.Status.Leaving).To(BeEmpty())
			Expect(rootCompositions(app)).To(BeEmpty())
			Expect(operations(app.Name)).To(HaveLen(1))
		})

		for _, leftovers := range []v2alpha1.OperationLeftovers{v2alpha1.OperationLeftoversDelete, v2alpha1.OperationLeftoversKeep} {
			It("migrates one to another composition, leftovers "+string(leftovers), func() {
				move := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: "move-on"}}
				move.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, Hook: &v2alpha1.OperationHook{
					Migrate: &v2alpha1.OperationMigration{From: "comp-pair", To: "comp-thing", Leftovers: leftovers}}}
				move.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "migrate", Type: operation.MigrateStepType}}}
				Expect(k8sClient.Create(ctx, move)).To(Succeed())
				DeferCleanup(func() { Expect(k8sClient.Delete(ctx, move)).To(Succeed()) })
				name := "on-" + strings.ToLower(string(leftovers))
				app := running(name, compositionComponent(name, "comp-pair", srv.URL))
				key := client.ObjectKeyFromObject(app)
				app.Spec.Components[0] = compositionComponent(name, "comp-thing", srv.URL)
				plans, err := PlanApplication(ctx, k8sClient, app, nil)
				Expect(err).NotTo(HaveOccurred())
				Expect(plans).To(HaveLen(2), "what it is, and what it was")
				var text strings.Builder
				WriteCompositionPlans(&text, name, []string{name}, plans)
				Expect(text.String()).To(ContainSubstring("+ " + name + "." + name + " (comp-thing)"))
				if leftovers == v2alpha1.OperationLeftoversDelete {
					Expect(text.String()).To(ContainSubstring("- " + name + "." + name + ".a (comp-thing)"))
					Expect(text.String()).To(ContainSubstring("DELETE " + srv.URL + "/things/a"))
				} else {
					Expect(text.String()).To(ContainSubstring("! " + name + "." + name + ".a (comp-thing): its migration keeps it, only its record goes"))
				}
				api.take()
				Expect(k8sClient.Update(ctx, app)).To(Succeed())
				reconcileUntil(key, func(*v1beta1.Application) bool { return len(operations(name)) > 0 })
				testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
				Expect(api.take()).NotTo(ContainElement(HavePrefix("PUT")))

				ops := operations(name)
				Expect(ops).To(HaveLen(1))
				ops[0].Status.Template = &v2alpha1.OperationTemplateSnapshot{Spec: move.Spec}
				succeeds(&ops[0])
				var calls []string
				Eventually(func() []string {
					testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
					calls = append(calls, api.take()...)
					return rootCompositions(app)
				}, 20*time.Second, 300*time.Millisecond).Should(Equal([]string{name}))
				Expect(calls).To(ContainElement("PUT " + name))
				Expect(operations(name)).To(HaveLen(1), "its migration stands for its removal")
				cm := &corev1.ConfigMap{}
				err = k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name + "-cm"}, cm)
				if leftovers == v2alpha1.OperationLeftoversDelete {
					Expect(calls[len(calls)-1]).To(Equal("DELETE a"), "what it was goes once what it is is up")
					Expect(err).To(Satisfy(apierrors.IsNotFound))
					return
				}
				Expect(calls).NotTo(ContainElement(HavePrefix("DELETE")))
				Expect(err).NotTo(HaveOccurred())
				Expect(cm.Labels).NotTo(HaveKey(oam.LabelAppName), "it is let go of")
			})
		}

		It("applies nothing of another type that no migration covers", func() {
			app := running("uncovered", compositionComponent("uncovered", "comp-pair", srv.URL))
			key := client.ObjectKeyFromObject(app)
			app.Spec.Components[0] = compositionComponent("uncovered", "comp-thing", srv.URL)
			plans, err := PlanApplication(ctx, k8sClient, app, nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(WriteCompositionChanges(io.Discard, app.Name, plans)).To(MatchError(ContainSubstring("can't change from comp-pair to comp-thing")))
			api.take()
			Expect(k8sClient.Update(ctx, app)).To(Succeed())
			for range 4 {
				testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
			}
			Expect(k8sClient.Get(ctx, key, app)).To(Succeed())
			Expect(service(app, "uncovered")).NotTo(BeNil(), "%+v", app.Status)
			Expect(service(app, "uncovered").Message).To(ContainSubstring("can't change from comp-pair to comp-thing, as no migration covers it"))
			Expect(api.take()).NotTo(ContainElement(Or(HavePrefix("PUT"), HavePrefix("DELETE"))))
			Expect(rootCompositions(app)).To(ConsistOf("uncovered", "uncovered/a", "uncovered/cm"))

			app.Spec.Components[0] = compositionComponent("uncovered", "comp-pair", srv.URL)
			Expect(k8sClient.Update(ctx, app)).To(Succeed())
			app = reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
			Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
			Expect(api.take()).NotTo(ContainElement(HavePrefix("DELETE")))
		})

		for _, leftovers := range []v2alpha1.OperationLeftovers{v2alpha1.OperationLeftoversDelete, v2alpha1.OperationLeftoversKeep} {
			It("migrates one to another type before it goes, leftovers "+string(leftovers), func() {
				move := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: "move-pair"}}
				move.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, Hook: &v2alpha1.OperationHook{
					Migrate: &v2alpha1.OperationMigration{From: "comp-pair", To: "comp-cm", Leftovers: leftovers}}}
				move.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "migrate", Type: operation.MigrateStepType}}}
				Expect(k8sClient.Create(ctx, move)).To(Succeed())
				DeferCleanup(func() { Expect(k8sClient.Delete(ctx, move)).To(Succeed()) })
				name := "moved-" + strings.ToLower(string(leftovers))
				app := running(name, compositionComponent(name, "comp-pair", srv.URL))
				key := client.ObjectKeyFromObject(app)
				app.Spec.Components[0] = common.ApplicationComponent{Name: name, Type: "comp-cm", Properties: &runtime.RawExtension{Raw: []byte(`{"v":"k"}`)}}
				plans, err := PlanApplication(ctx, k8sClient, app, nil)
				Expect(err).NotTo(HaveOccurred())
				var text strings.Builder
				WriteCompositionPlans(&text, name, nil, plans)
				if leftovers == v2alpha1.OperationLeftoversDelete {
					Expect(text.String()).To(ContainSubstring("- " + name + "." + name + ".a (comp-thing)"))
					Expect(text.String()).To(ContainSubstring("DELETE " + srv.URL + "/things/a"))
				} else {
					Expect(text.String()).To(ContainSubstring("! " + name + "." + name + ".a (comp-thing): its migration keeps it, only its record goes"))
					Expect(text.String()).NotTo(ContainSubstring("DELETE"))
				}
				api.take()
				Expect(k8sClient.Update(ctx, app)).To(Succeed())
				reconcileUntil(key, func(*v1beta1.Application) bool { return len(operations(name)) > 0 })
				for range 3 {
					testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
				}
				ops := operations(name)
				Expect(ops).To(HaveLen(1))
				Expect(ops[0].Spec.Migration.From).To(Equal("comp-pair"))
				Expect(api.take()).NotTo(ContainElement(HavePrefix("DELETE")))
				cm, part := &corev1.ConfigMap{}, client.ObjectKey{Namespace: namespace, Name: name + "-cm"}
				Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, cm)).To(Satisfy(apierrors.IsNotFound))

				ops[0].Status.Template = &v2alpha1.OperationTemplateSnapshot{Spec: move.Spec}
				succeeds(&ops[0])
				Eventually(func() []string {
					testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
					return rootCompositions(app)
				}, 20*time.Second, 300*time.Millisecond).Should(BeEmpty())
				Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, cm)).To(Succeed())
				Expect(operations(name)).To(HaveLen(1), "its migration stands for its removal")
				err = k8sClient.Get(ctx, part, cm)
				if leftovers == v2alpha1.OperationLeftoversDelete {
					Expect(api.take()).To(Equal([]string{"DELETE a"}))
					Expect(err).To(Satisfy(apierrors.IsNotFound))
					return
				}
				Expect(api.take()).To(BeEmpty())
				Expect(err).NotTo(HaveOccurred())
				Expect(cm.Labels).NotTo(HaveKey(oam.LabelAppName), "it is let go of")
			})
		}

		It("keeps those of an Application that is deleted, and what they made in the cluster", func() {
			app := running("hooked-app", compositionComponent("hq", "comp-pair", srv.URL),
				common.ApplicationComponent{Name: "hooked-goes", Type: "comp-cm", Properties: &runtime.RawExtension{Raw: []byte(`{"v":"k"}`)}})
			key := client.ObjectKeyFromObject(app)
			Expect(k8sClient.Delete(ctx, app)).To(Succeed())
			for range 4 {
				testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
			}
			Expect(k8sClient.Get(ctx, key, app)).To(Succeed())
			Expect(api.take()).To(BeEmpty())
			Expect(rootCompositions(app)).To(ConsistOf("hq", "hq/a", "hq/cm"))
			for _, c := range app.Status.Conditions {
				Expect(c.Message).NotTo(ContainSubstring("Waiting for"), "only its Operation is waited for")
			}
			cm := &corev1.ConfigMap{}
			Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: "hq-cm"}, cm)).To(Succeed())
			Expect(cm.DeletionTimestamp).To(BeNil())
			Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: "hooked-goes"}, cm)).To(Satisfy(func(err error) bool {
				return err != nil || !cm.DeletionTimestamp.IsZero()
			}), "nothing holds the rest of it")

			succeeds(&operations(app.Name)[0])
			Eventually(func() bool {
				testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
				return k8sClient.Get(ctx, key, &v1beta1.Application{}) != nil
			}, 20*time.Second, 300*time.Millisecond).Should(BeTrue())
			Expect(api.take()).To(Equal([]string{"DELETE a"}))
		})
	})

	It("holds the Application's deletion while #delete fails, then lets it go", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "held"}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, compositionComponent("x", "comp-thing", srv.URL)))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		api.take()

		api.failDelete = true
		Expect(k8sClient.Delete(ctx, app)).To(Succeed())
		for i := 0; i < 3; i++ {
			testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
		}
		Expect(k8sClient.Get(ctx, key, app)).To(Succeed(), "held by its finalizer")
		Expect(api.take()).To(ContainElement("DELETE x"))
		Expect(service(app, "x")).NotTo(BeNil())
		Expect(service(app, "x").Message).To(Equal("deleting x: DELETE returned 500"))

		api.failDelete = false
		Eventually(func() bool {
			testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
			return k8sClient.Get(ctx, key, &v1beta1.Application{}) != nil
		}, 10, 0.2).Should(BeTrue())
		api.mu.Lock()
		defer api.mu.Unlock()
		Expect(api.items).NotTo(HaveKey("x"))
	})
	It("passes on a plain part's live values through its outputs", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "expose"}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, common.ApplicationComponent{Name: "e", Type: "comp-expose",
			Properties: &runtime.RawExtension{Raw: []byte(`{"v":"hello"}`)}}))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool {
			s := service(a, "e")
			return s != nil && s.Details["v"] == "hello"
		})
		Expect(service(app, "e")).NotTo(BeNil(), "%+v", app.Status)
		Expect(service(app, "e").Details).To(HaveKeyWithValue("v", "hello"))
		Expect(service(app, "e/cm").Details).To(HaveKeyWithValue("v", "hello"))
	})

	It("renders a trait that only adds objects, and refuses one that patches", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "traits"}
		comp := compositionComponent("t", "comp-thing", srv.URL)
		comp.Traits = []common.ApplicationTrait{{Type: "comp-note"}}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, comp))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		cm := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: "t-note"}, cm)).To(Succeed())
		Expect(cm.Data).To(HaveKeyWithValue("thing", "t"))

		key = types.NamespacedName{Namespace: namespace, Name: "patched"}
		comp = compositionComponent("q", "comp-thing", srv.URL)
		comp.Traits = []common.ApplicationTrait{{Type: "comp-label", Properties: &runtime.RawExtension{Raw: []byte(`{"team":"a"}`)}}}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, comp))).To(Succeed())
		var msg string
		reconcileUntil(key, func(a *v1beta1.Application) bool {
			if a.Status.Workflow != nil {
				msg = fmt.Sprintf("%+v", a.Status.Workflow.Steps)
			}
			return strings.Contains(msg, `trait comp-label patches`)
		})
		Expect(msg).To(ContainSubstring("trait comp-label patches"))
		Expect(api.take()).NotTo(ContainElement("PUT q"), "a refused trait stops the composition before it calls out")
	})

	It("deletes a placement the topology no longer names", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "moved"}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, compositionComponent("m", "comp-thing", srv.URL)))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		api.take()

		By("a placement the last deploy did not run, as a removed cluster leaves")
		rt := &v1beta1.ResourceTracker{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: fmt.Sprintf("%s-%s", key.Name, namespace)}, rt)).To(Succeed())
		var entry v1beta1.CompositionEntry
		for _, e := range rt.Spec.Compositions {
			if e.Path == "m" {
				entry = e
			}
		}
		Expect(entry.AppRevision).NotTo(BeEmpty(), "the deploy stamps its revision")
		gone := *entry.DeepCopy()
		gone.Cluster, gone.AppRevision = "gone", "moved-v0"
		Expect(gone.Records).NotTo(BeEmpty())
		for i := range gone.Records {
			gone.Records[i].ID = &runtime.RawExtension{Raw: []byte(`{"name":"m-gone"}`)}
		}
		rt.Spec.Compositions = append(rt.Spec.Compositions, gone)
		Expect(k8sClient.Update(ctx, rt)).To(Succeed())

		testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
		Expect(api.take()).To(Equal([]string{"DELETE m"}))
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: rt.Name}, rt)).To(Succeed())
		var clusters []string
		for _, e := range rt.Spec.Compositions {
			clusters = append(clusters, e.Cluster)
		}
		Expect(clusters).To(ConsistOf(entry.Cluster))

	})

	It("drops a placement whose object another placement still records, without deleting it", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "shared"}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, compositionComponent("s", "comp-thing", srv.URL)))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		api.take()

		rt := &v1beta1.ResourceTracker{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: fmt.Sprintf("%s-%s", key.Name, namespace)}, rt)).To(Succeed())
		var entry v1beta1.CompositionEntry
		for _, e := range rt.Spec.Compositions {
			if e.Path == "s" {
				entry = e
			}
		}
		gone := *entry.DeepCopy()
		gone.Cluster, gone.AppRevision = "gone", "shared-v0"
		rt.Spec.Compositions = append(rt.Spec.Compositions, gone)
		Expect(k8sClient.Update(ctx, rt)).To(Succeed())

		testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
		Expect(api.take()).NotTo(ContainElement("DELETE s"))
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: rt.Name}, rt)).To(Succeed())
		var clusters []string
		for _, e := range rt.Spec.Compositions {
			clusters = append(clusters, e.Cluster)
		}
		Expect(clusters).To(ConsistOf(entry.Cluster))
	})

	It("holds a placement that wants an object another recorded first changed differently, and says so", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "rival"}
		props := func(size string) *runtime.RawExtension {
			return &runtime.RawExtension{Raw: []byte(fmt.Sprintf(`{"base":%q,"size":%q}`, srv.URL, size))}
		}
		comp := common.ApplicationComponent{Name: "r", Type: "comp-res", Properties: props("s")}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, comp))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)

		By("another placement that recorded the thing first, wanting another size")
		rt := &v1beta1.ResourceTracker{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: fmt.Sprintf("%s-%s", key.Name, namespace)}, rt)).To(Succeed())
		var entry v1beta1.CompositionEntry
		for _, e := range rt.Spec.Compositions {
			if e.Path == "r" {
				entry = e
			}
		}
		Expect(entry.Records).To(HaveLen(1))
		Expect(entry.Records[0].At).NotTo(BeEmpty())
		other := *entry.DeepCopy()
		other.Cluster = "west"
		other.Records[0].Desired = "another"
		other.Records[0].RecordedAt = &metav1.Time{Time: entry.Records[0].RecordedAt.Add(-time.Hour)}
		rt.Spec.Compositions = append(rt.Spec.Compositions, other)
		Expect(k8sClient.Update(ctx, rt)).To(Succeed())

		Expect(k8sClient.Get(ctx, key, app)).To(Succeed())
		app.Spec.Components[0].Properties = props("m")
		Expect(k8sClient.Update(ctx, app)).To(Succeed())
		api.take()
		app = reconcileUntil(key, func(a *v1beta1.Application) bool {
			return a.Status.GetCondition(ConditionCompositionConflict).Status == corev1.ConditionTrue
		})
		cond := app.Status.GetCondition(ConditionCompositionConflict)
		Expect(cond.Status).To(Equal(corev1.ConditionTrue), "%+v", app.Status)
		Expect(cond.Message).To(ContainSubstring("west, which recorded it first"))
		Expect(app.Status.Phase).NotTo(Equal(common.ApplicationRunning))
		Expect(api.take()).NotTo(ContainElement("PUT r"))

		By("held, it waits out its back-off rather than looking on every reconcile")
		for i := 0; i < 3; i++ {
			res, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
			Expect(res.RequeueAfter).To(BeNumerically(">", 0))
			Expect(res.RequeueAfter).To(BeNumerically("<=", composition.DefaultRecheck))
		}
		Expect(api.take()).To(BeEmpty())
		Expect(k8sClient.Get(ctx, key, app)).To(Succeed())
		Expect(app.Status.GetCondition(ConditionCompositionConflict).Status).To(Equal(corev1.ConditionTrue))
	})

	It("says so on a running Application when a part's drift correction is held", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "fought"}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, compositionComponent("f", "comp-thing", srv.URL)))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)

		By("a part held after another writer kept undoing its corrections")
		rt := &v1beta1.ResourceTracker{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: fmt.Sprintf("%s-%s", key.Name, namespace)}, rt)).To(Succeed())
		for i := range rt.Spec.Compositions {
			if e := &rt.Spec.Compositions[i]; e.Path == "f" {
				e.DriftHold = &v1beta1.CompositionDriftHold{InputHash: e.InputHash, Fields: []string{"description"}, Since: metav1.Now()}
			}
		}
		Expect(k8sClient.Update(ctx, rt)).To(Succeed())
		app = reconcileUntil(key, func(a *v1beta1.Application) bool {
			return a.Status.GetCondition(ConditionCompositionDrift).Status == corev1.ConditionTrue
		})
		cond := app.Status.GetCondition(ConditionCompositionDrift)
		Expect(cond.Status).To(Equal(corev1.ConditionTrue), "%+v", app.Status)
		Expect(cond.Message).To(ContainSubstring("f at local keeps drifting (description)"))
	})

	It("refuses to plan a composition from a namespace it is not honoured in", func() {
		cd := compositionDef("comp-local", compThingTemplate, true)
		cd.Namespace = namespace
		Expect(k8sClient.Create(ctx, cd)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		app := compositionApp("planned-local", namespace, compositionComponent("r", "comp-local", srv.URL))
		_, err := PlanApplication(ctx, k8sClient, app, nil)
		Expect(err).To(MatchError(ContainSubstring("composition definitions are honoured only from vela-system")))
	})

	It("plans an Application against what its tracker recorded, sending nothing", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "planned"}
		app := compositionApp(key.Name, namespace, compositionComponent("r", "comp-thing", srv.URL))
		api.take()
		plans, err := PlanApplication(ctx, k8sClient, app, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(plans).To(HaveLen(1))
		Expect(plans[0].Plan.Changes).To(HaveLen(1))
		Expect(plans[0].Plan.Changes[0].Action).To(Equal(composition.ActionCreate))
		Expect(plans[0].Plan.Changes[0].Calls[0].Method).To(Equal("PUT"))
		Expect(api.take()).NotTo(ContainElement(Not(HavePrefix("GET "))), "reads only")

		By("once applied, nothing to plan")
		Expect(k8sClient.Create(ctx, app.DeepCopy())).To(Succeed())
		reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		api.take()
		plans, err = PlanApplication(ctx, k8sClient, app, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(plans).To(HaveLen(1))
		Expect(plans[0].Plan.Changes).To(BeEmpty())

		By("acting as someone who may not read trackers, the trackers read with the reader given")
		_, err = PlanApplication(ctx, noTrackers{k8sClient}, app, nil)
		Expect(err).To(MatchError(ContainSubstring("is forbidden: not granted")))
		plans, err = PlanApplication(ctx, noTrackers{k8sClient}, app, nil, PlanOptions{Trackers: k8sClient})
		Expect(err).NotTo(HaveOccurred())
		Expect(plans).To(HaveLen(1))
		Expect(plans[0].Plan.Changes).To(BeEmpty())

		By("without the component, its delete")
		app.Spec.Components = nil
		plans, err = PlanApplication(ctx, k8sClient, app, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(plans).To(HaveLen(1))
		Expect(plans[0].Plan.Changes[0].Action).To(Equal(composition.ActionDelete))
		Expect(plans[0].Plan.Changes[0].Calls).To(ConsistOf(HaveField("Method", "DELETE")))
		Expect(api.take()).NotTo(ContainElement(HavePrefix("DELETE")))
		Expect(rootCompositions(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: namespace}})).To(ConsistOf("r"))
	})

	It("clears the conflict when a new revision agrees with the placement that recorded first", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "rival-agrees"}
		props := func(size string) *runtime.RawExtension {
			return &runtime.RawExtension{Raw: []byte(fmt.Sprintf(`{"base":%q,"size":%q}`, srv.URL, size))}
		}
		comp := common.ApplicationComponent{Name: "ra", Type: "comp-res", Properties: props("s")}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, comp))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)

		By("another placement that recorded it first, wanting the size it has now")
		rt := &v1beta1.ResourceTracker{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: fmt.Sprintf("%s-%s", key.Name, namespace)}, rt)).To(Succeed())
		var entry v1beta1.CompositionEntry
		for _, e := range rt.Spec.Compositions {
			if e.Path == "ra" {
				entry = e
			}
		}
		other := *entry.DeepCopy()
		other.Cluster = "west"
		other.Records[0].RecordedAt = &metav1.Time{Time: entry.Records[0].RecordedAt.Add(-time.Hour)}
		rt.Spec.Compositions = append(rt.Spec.Compositions, other)
		Expect(k8sClient.Update(ctx, rt)).To(Succeed())

		By("a revision that wants another size conflicts")
		Expect(k8sClient.Get(ctx, key, app)).To(Succeed())
		app.Spec.Components[0].Properties = props("m")
		Expect(k8sClient.Update(ctx, app)).To(Succeed())
		app = reconcileUntil(key, func(a *v1beta1.Application) bool {
			return a.Status.GetCondition(ConditionCompositionConflict).Status == corev1.ConditionTrue
		})
		Expect(app.Status.GetCondition(ConditionCompositionConflict).Status).To(Equal(corev1.ConditionTrue), "%+v", app.Status)

		By("a revision that agrees again clears it")
		app.Spec.Components[0].Properties = props("s")
		Expect(k8sClient.Update(ctx, app)).To(Succeed())
		app = reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		cond := app.Status.GetCondition(ConditionCompositionConflict)
		Expect(cond.Status).To(Equal(corev1.ConditionFalse), "%+v", app.Status.Conditions)
		Expect(string(cond.Reason)).To(Equal("PlacementsAgree"))
	})

	// liveDefs makes a pair and the thing it names, under names of their own,
	// so a spec can change them without touching another spec's.
	liveDefs := func(prefix string) {
		Expect(k8sClient.Create(ctx, compositionDef(prefix+"-thing", compThingTemplate, true))).To(Succeed())
		Expect(k8sClient.Create(ctx, compositionDef(prefix, strings.ReplaceAll(compPairTemplate, `"comp-thing"`, `"`+prefix+`-thing"`), true))).To(Succeed())
	}
	changeDef := func(name string, change func(string) string) {
		cd := &v1beta1.ComponentDefinition{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: name}, cd)).To(Succeed())
		cd.Spec.Schematic.CUE.Template = change(cd.Spec.Schematic.CUE.Template)
		Expect(k8sClient.Update(ctx, cd)).To(Succeed())
	}
	renamePart := func(t string) string { return strings.ReplaceAll(t, `name: "a"`, `name: "b"`) }
	touch := func(t string) string { return t + "\n// republished\n" }
	reconcileTimes := func(key types.NamespacedName, n int) {
		for i := 0; i < n; i++ {
			testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
		}
	}

	It("keeps a running Application on the definitions its revision took, until its spec changes", func() {
		liveDefs("comp-live")
		key := types.NamespacedName{Namespace: namespace, Name: "live"}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, compositionComponent("l", "comp-live", srv.URL)))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		api.take()

		By("republishing the composition and its inner part's definition")
		changeDef("comp-live", renamePart)
		changeDef("comp-live-thing", touch)
		reconcileTimes(key, 4)
		Expect(k8sClient.Get(ctx, key, app)).To(Succeed())
		Expect(app.Status.LatestRevision.Name).To(Equal("live-v1"))
		Expect(rootCompositions(app)).To(ConsistOf("l", "l/a", "l/cm"))
		Expect(api.take()).NotTo(ContainElement(HavePrefix("PUT")), "nothing runs #apply again")

		By("a change to the spec, whose new revision takes them")
		Expect(k8sClient.Get(ctx, key, app)).To(Succeed())
		app.Spec.Components = append(app.Spec.Components, common.ApplicationComponent{Name: "extra", Type: "comp-cm",
			Properties: &runtime.RawExtension{Raw: []byte(`{"v":"x"}`)}})
		Expect(k8sClient.Update(ctx, app)).To(Succeed())
		app = reconcileUntil(key, func(a *v1beta1.Application) bool {
			return a.Status.Phase == common.ApplicationRunning && a.Status.LatestRevision.Name == "live-v2"
		})
		Expect(app.Status.LatestRevision.Name).To(Equal("live-v2"), "%+v", app.Status)
		Expect(api.take()).To(ContainElements("PUT b", "DELETE a"))
		Expect(rootCompositions(app)).To(ConsistOf("l", "l/b", "l/cm"))
	})

	It("follows a republished definition at once when the Application auto-updates", func() {
		liveDefs("comp-auto")
		key := types.NamespacedName{Namespace: namespace, Name: "auto"}
		app := compositionApp(key.Name, namespace, compositionComponent("u", "comp-auto", srv.URL))
		app.Annotations = map[string]string{oam.AnnotationAutoUpdate: "true"}
		Expect(k8sClient.Create(ctx, app)).To(Succeed())
		app = reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		api.take()

		By("an inner part's definition")
		changeDef("comp-auto-thing", touch)
		reconcileTimes(key, 3)
		Expect(api.take()).To(ContainElement("PUT a"))

		By("the composition's own")
		changeDef("comp-auto", renamePart)
		reconcileTimes(key, 4)
		Expect(api.take()).To(ContainElements("PUT b", "DELETE a"))
	})

	It("deletes a part with the definition that made it", func() {
		liveDefs("comp-kept")
		key := types.NamespacedName{Namespace: namespace, Name: "kept"}
		Expect(k8sClient.Create(ctx, compositionApp(key.Name, namespace, compositionComponent("k", "comp-kept", srv.URL)))).To(Succeed())
		app := reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		api.take()

		changeDef("comp-kept-thing", func(t string) string {
			i := strings.Index(t, "#delete")
			return t[:i] + strings.ReplaceAll(t[i:], "/things/", "/elsewhere/")
		})
		Expect(k8sClient.Delete(ctx, app)).To(Succeed())
		reconcileTimes(key, 4)
		calls := api.take()
		Expect(calls).To(ContainElement("DELETE a"))
		Expect(calls).NotTo(ContainElement(ContainSubstring("elsewhere")))
	})

	It("keeps the placement and trait objects a new revision's deploy finds healthy", func() {
		key := types.NamespacedName{Namespace: namespace, Name: "redeployed"}
		comp := compositionComponent("r", "comp-thing", srv.URL)
		comp.Traits = []common.ApplicationTrait{{Type: "comp-note"}}
		app := compositionApp(key.Name, namespace, comp)
		app.Spec.Policies = []v1beta1.AppPolicy{{Name: "here", Type: "topology",
			Properties: &runtime.RawExtension{Raw: []byte(`{"clusters":["local"]}`)}}}
		Expect(k8sClient.Create(ctx, app)).To(Succeed())
		app = reconcileUntil(key, func(a *v1beta1.Application) bool { return a.Status.Phase == common.ApplicationRunning })
		Expect(app.Status.Phase).To(Equal(common.ApplicationRunning), "%+v", app.Status)
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: "r-note"}, &corev1.ConfigMap{})).To(Succeed())
		api.take()

		By("a second revision, whose deploy finds r healthy and so does not apply it")
		app.Spec.Components = append(app.Spec.Components, compositionComponent("r2", "comp-thing", srv.URL))
		Expect(k8sClient.Update(ctx, app)).To(Succeed())
		app = reconcileUntil(key, func(a *v1beta1.Application) bool {
			return a.Status.Phase == common.ApplicationRunning && a.Status.LatestRevision != nil && a.Status.LatestRevision.Name == key.Name+"-v2"
		})
		Expect(app.Status.LatestRevision.Name).To(Equal(key.Name+"-v2"), "%+v", app.Status)
		for i := 0; i < 3; i++ {
			testutil.ReconcileOnce(reconciler, ctrl.Request{NamespacedName: key})
		}
		Expect(api.take()).NotTo(ContainElement("DELETE r"))
		rt := &v1beta1.ResourceTracker{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: fmt.Sprintf("%s-%s", key.Name, namespace)}, rt)).To(Succeed())
		for _, e := range rt.Spec.Compositions {
			if e.Path == "r" {
				Expect(e.AppRevision).To(Equal(key.Name + "-v2"))
			}
		}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: "r-note"}, &corev1.ConfigMap{})).To(Succeed(),
			"the trait's object is in the new revision's tracker, so its GC keeps it")
	})
})

// noTrackers refuses every read of a ResourceTracker, as a project member's
// client does.
type noTrackers struct{ client.Client }

func (n noTrackers) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	if _, ok := obj.(*v1beta1.ResourceTracker); ok {
		return apierrors.NewForbidden(v1beta1.SchemeGroupVersion.WithResource("resourcetrackers").GroupResource(), key.Name, errors.New("not granted"))
	}
	return n.Client.Get(ctx, key, obj, opts...)
}

func (n noTrackers) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if _, ok := list.(*v1beta1.ResourceTrackerList); ok {
		return apierrors.NewForbidden(v1beta1.SchemeGroupVersion.WithResource("resourcetrackers").GroupResource(), "", errors.New("not granted"))
	}
	return n.Client.List(ctx, list, opts...)
}

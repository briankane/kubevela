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

package e2e_tenancy_test

import (
	"encoding/json"
	"fmt"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"os"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/references/cli"
)

const (
	defs     = "core.oam.dev"
	clusters = "cluster.core.oam.dev"
	accessG  = "access.oam.dev"
)

var web = access.ProjectSubject("e2e-web", []string{"e2e-pay", "e2e-acme"})

func app(namespace, name, compType string, policies ...v1beta1.AppPolicy) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name},
		Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: name, Type: compType}}, Policies: policies}}
}

func topology(cluster, namespace string) v1beta1.AppPolicy {
	b, _ := json.Marshal(map[string]interface{}{"clusters": []string{cluster}, "namespace": namespace})
	return v1beta1.AppPolicy{Name: "where", Type: "topology", Properties: &runtime.RawExtension{Raw: b}}
}

func condition(obj client.Object, conds func() []metav1.Condition, t string) func(Gomega) metav1.ConditionStatus {
	return func(g Gomega) metav1.ConditionStatus {
		g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(obj), obj)).Should(Succeed())
		c := meta.FindStatusCondition(conds(), t)
		g.Expect(c).ShouldNot(BeNil(), t)
		return c.Status
	}
}

// removeFixtures deletes what a run leaves, the stamps and namespaces with it, so every run starts from nothing.
func removeFixtures() {
	for _, f := range []string{"testdata/base.yaml", "testdata/operations.yaml"} {
		for _, obj := range readFile(f) {
			_ = hub.Delete(ctx, obj)
		}
	}
	// An env namespace outlives its project, on the hub as on a spoke.
	_ = hub.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-web-dev"}})
	Eventually(func(g Gomega) {
		var apps v1beta1.ApplicationList
		g.Expect(hub.List(ctx, &apps, client.InNamespace("vela-system"), client.HasLabels{"tenant.oam.dev/blueprint"})).Should(Succeed())
		g.Expect(apps.Items).Should(BeEmpty(), "blueprint stamps")
		for _, ns := range []string{"e2e-web", "e2e-batch", "e2e-web-dev"} {
			g.Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{}))).Should(BeTrue(), ns)
		}
	}, 3*time.Minute).Should(Succeed())
	clearSpoke()
}

// clearSpoke removes the projects' namespaces from the spoke, which deleting them on the hub does not.
func clearSpoke() {
	for _, ns := range []string{"e2e-web", "e2e-batch"} {
		_ = spoke.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})
	}
	Eventually(func(g Gomega) {
		for _, ns := range []string{"e2e-web", "e2e-batch"} {
			g.Expect(apierrors.IsNotFound(spoke.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{}))).Should(BeTrue(), ns)
		}
	}, 3*time.Minute).Should(Succeed())
}

var _ = Describe("Tenants, projects and the access model", Ordered, func() {
	BeforeAll(func() {
		removeFixtures()
		applyFile("testdata/base.yaml")
		for _, p := range []string{"e2e-web", "e2e-batch"} {
			pr := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: p}}
			Eventually(condition(pr, func() []metav1.Condition { return pr.Status.Conditions }, "Ready"), time.Minute).Should(Equal(metav1.ConditionTrue))
		}
	})

	AfterAll(func() {
		var apps v1beta1.ApplicationList
		for _, ns := range []string{"e2e-web", "e2e-batch"} {
			Expect(hub.List(ctx, &apps, client.InNamespace(ns))).Should(Succeed())
			for i := range apps.Items {
				_ = hub.Delete(ctx, &apps.Items[i])
			}
		}
		Eventually(func(g Gomega) {
			for _, ns := range []string{"e2e-web", "e2e-batch"} {
				g.Expect(hub.List(ctx, &apps, client.InNamespace(ns))).Should(Succeed())
				g.Expect(apps.Items).Should(BeEmpty())
			}
		}, 2*time.Minute).Should(Succeed())
		removeFixtures()
	})

	It("generates roles and their levels", func() {
		Eventually(func(g Gomega) {
			for _, n := range []string{"vela:definitions:standard", "vela:definitions:category:database",
				"vela:definitions:components:vela-system.e2e-db", "vela:tenant:e2e-pay:clusters:set:e2e-eu"} {
				g.Expect(hub.Get(ctx, client.ObjectKey{Name: n}, &rbacv1.ClusterRole{})).Should(Succeed(), n)
			}
		}, time.Minute).Should(Succeed())
	})

	It("answers for the project, as the project's own identity", func() {
		Eventually(func(g Gomega) {
			for _, c := range []struct {
				verb, group, resource, name string
				want                        bool
			}{
				{access.VerbUse, defs, "componentdefinitions", "vela-system.webservice", true},   // tenant grant
				{access.VerbUse, defs, "componentdefinitions", "vela-system.e2e-db", true},       // project grant
				{access.VerbUse, defs, "componentdefinitions", "vela-system.k8s-objects", false}, // privileged
				{access.VerbUse, clusters, "virtualclusters", spokeName, true},                   // set
				{access.VerbUse, clusters, "virtualclusters", "local", false},                    // only through its pin
				{access.VerbUse, accessG, "envs", "e2e-web", true},
				{access.VerbUse, accessG, "envs", "e2e-batch", false},
				{access.VerbUse, accessG, "destinations", "local.e2e-web-dev", true}, // pin
			} {
				g.Expect(allowed(web, "e2e-web", c.verb, c.group, c.resource, c.name)).Should(Equal(c.want), fmt.Sprintf("%s %s/%s", c.verb, c.resource, c.name))
			}
		}, time.Minute).Should(Succeed())
	})

	It("withholds a grant outside the tenant's ceiling, and says why", func() {
		p := &v1alpha1.Project{}
		edit(p, "e2e-web", func() { p.Spec.Grants = append(p.Spec.Grants, "vela:definitions:components:vela-system.k8s-objects") })
		Eventually(condition(p, func() []metav1.Condition { return p.Status.Conditions }, "OutsideCeiling"), time.Minute).Should(Equal(metav1.ConditionTrue))
		Expect(allowed(web, "e2e-web", access.VerbUse, defs, "componentdefinitions", "vela-system.k8s-objects")).Should(BeFalse())
		edit(p, "e2e-web", func() { p.Spec.Grants = p.Spec.Grants[:len(p.Spec.Grants)-1] })
		Eventually(condition(p, func() []metav1.Condition { return p.Status.Conditions }, "OutsideCeiling"), time.Minute).Should(Equal(metav1.ConditionFalse))
	})

	It("renders with the tenant's and the project's context", func() {
		Expect(hub.Create(ctx, app("e2e-web", "ctx", "e2e-context"))).Should(Succeed())
		Eventually(func(g Gomega) map[string]string {
			cm := &corev1.ConfigMap{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: "e2e-web", Name: "ctx"}, cm)).Should(Succeed())
			return cm.Data
		}, 2*time.Minute).Should(Equal(map[string]string{"tenant": "e2e-pay", "path": "e2e-acme/e2e-pay", "costCentre": "4410", "project": "e2e-web", "logIndex": "e2e-web"}))
	})

	It("refuses a definition the project may not use", func() {
		err := hub.Create(ctx, app("e2e-web", "privileged", "k8s-objects"))
		Expect(err).Should(HaveOccurred())
		Expect(err.Error()).Should(ContainSubstring("k8s-objects"))
	})

	It("refuses a destination outside the project", func() {
		err := hub.Create(ctx, app("e2e-web", "elsewhere", "e2e-db", topology(spokeName, "e2e-batch")))
		Expect(err).Should(HaveOccurred())
		Expect(err.Error()).Should(ContainSubstring("e2e-batch"))
	})

	It("dispatches to the spoke as the project", func() {
		Expect(hub.Create(ctx, app("e2e-web", "remote", "e2e-db", topology(spokeName, "e2e-web")))).Should(Succeed())
		Eventually(func() error {
			return spoke.Get(ctx, client.ObjectKey{Namespace: "e2e-web", Name: "remote"}, &corev1.ConfigMap{})
		}, 2*time.Minute).Should(Succeed())
		rbs := &rbacv1.RoleBindingList{}
		Expect(spoke.List(ctx, rbs, client.InNamespace("e2e-web"))).Should(Succeed())
		var toProject bool
		for _, b := range rbs.Items {
			for _, s := range b.Subjects {
				toProject = toProject || (s.Kind == rbacv1.ServiceAccountKind && s.Namespace == "e2e-web" && s.Name == access.ProjectServiceAccount)
			}
		}
		Expect(toProject).Should(BeTrue(), "the spoke binds the hub's project ServiceAccount")
	})

	It("lets members read and debug their destinations as themselves, and nowhere else", func() {
		onSpoke := multicluster.ContextWithClusterName(ctx, spokeName)
		may := func(c client.Client, namespace, verb, resource, sub string) bool {
			r := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
				Namespace: namespace, Verb: verb, Resource: resource, Subresource: sub}}}
			Expect(c.Create(onSpoke, r)).Should(Succeed())
			return r.Status.Allowed
		}
		dev := asThroughGateway("e2e-dev", "e2e-devs", "system:authenticated")
		viewer := asThroughGateway("e2e-viewer", "e2e-watch", "system:authenticated")
		Eventually(func(g Gomega) {
			g.Expect(may(dev, "e2e-web", "create", "pods", "exec")).Should(BeTrue(), "developer exec")
			g.Expect(may(viewer, "e2e-web", "get", "pods", "log")).Should(BeTrue(), "viewer logs")
		}, time.Minute).Should(Succeed())
		Expect(may(viewer, "e2e-web", "create", "pods", "exec")).Should(BeFalse(), "viewer exec")
		Expect(may(dev, "e2e-web", "get", "secrets", "")).Should(BeFalse(), "secrets")
		Expect(may(dev, "e2e-web", "update", "configmaps", "")).Should(BeFalse(), "writes")
		Expect(may(dev, "kube-system", "get", "pods", "log")).Should(BeFalse(), "another namespace")
		Expect(may(viewer, "e2e-batch", "get", "pods", "log")).Should(BeFalse(), "another project's env")
		stranger := asThroughGateway("e2e-stranger", "system:authenticated")
		err := stranger.Create(onSpoke, &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{
			ResourceAttributes: &authzv1.ResourceAttributes{Namespace: "e2e-web", Verb: "get", Resource: "pods"}}})
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "the hub refuses the proxy to a stranger: %v", err)
	})

	It("deploys to its pinned env on the hub", func() {
		Expect(hub.Create(ctx, app("e2e-web", "pinned", "e2e-db", topology("local", "e2e-web-dev")))).Should(Succeed())
		Eventually(func() error {
			return hub.Get(ctx, client.ObjectKey{Namespace: "e2e-web-dev", Name: "pinned"}, &corev1.ConfigMap{})
		}, 2*time.Minute).Should(Succeed())
	})

	It("checks a project's own step's calls as the project, and gives it the tenant and project", func() {
		applyFile("testdata/touch.yaml")
		touch := func(name string) *v1beta1.Application {
			a := app("e2e-web", name, "e2e-db")
			props, _ := json.Marshal(map[string]string{"name": name + "-out"})
			a.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{{WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{
				Name: "touch", Type: "e2e-touch", Properties: &runtime.RawExtension{Raw: props}}}}}
			return a
		}
		refused := touch("touch-refused")
		Expect(hub.Create(ctx, refused)).Should(Succeed())
		Eventually(func(g Gomega) string {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(refused), refused)).Should(Succeed())
			b, _ := json.Marshal(refused.Status.Workflow)
			return string(b)
		}, 2*time.Minute).Should(ContainSubstring("may not call vela/kube.#Apply"))
		Expect(hub.Get(ctx, client.ObjectKey{Namespace: "e2e-web", Name: "touch-refused-out"}, &corev1.ConfigMap{})).ShouldNot(Succeed())

		write := "vela:packages:" + roles.PackageRoleSegment("vela/kube") + ":write"
		p := &v1alpha1.Project{}
		edit(p, "e2e-web", func() { p.Spec.Grants = append(p.Spec.Grants, write) })
		Eventually(func() bool {
			return allowed(web, "e2e-web", access.VerbUse, "cue.oam.dev", "packages/functions", "vela/kube.#Apply")
		}, time.Minute).Should(BeTrue())
		Expect(hub.Create(ctx, touch("touch"))).Should(Succeed())
		Eventually(func(g Gomega) map[string]string {
			cm := &corev1.ConfigMap{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: "e2e-web", Name: "touch-out"}, cm)).Should(Succeed())
			return cm.Data
		}, 2*time.Minute).Should(Equal(map[string]string{"by": "e2e-touch", "tenant": "e2e-pay", "project": "e2e-web"}), "a step renders with the tenant and the project too")

		edit(p, "e2e-web", func() { p.Spec.Grants = p.Spec.Grants[:len(p.Spec.Grants)-1] })
	})

	It("serves what the project may use, and renders as the project (KEP-2.38)", func() {
		views := func(user string, groups ...string) dynamic.Interface {
			cfg := rest.CopyConfig(hubConfig)
			cfg.Impersonate = rest.ImpersonationConfig{UserName: user, Groups: groups}
			d, err := dynamic.NewForConfig(cfg)
			Expect(err).Should(Succeed())
			return d
		}
		gv := schema.GroupVersion{Group: "vela.oam.dev", Version: "v1alpha1"}
		dev := views("e2e-dev", "e2e-devs", "system:authenticated")
		viewer := views("e2e-viewer", "e2e-watch", "system:authenticated")
		names := func(d dynamic.Interface, resource string) []string {
			list, err := d.Resource(gv.WithResource(resource)).Namespace("e2e-web").List(ctx, metav1.ListOptions{})
			Expect(err).Should(Succeed())
			var out []string
			for _, u := range list.Items {
				out = append(out, u.GetName())
			}
			return out
		}
		Eventually(func() error {
			_, err := viewer.Resource(gv.WithResource("definitions")).Namespace("e2e-web").List(ctx, metav1.ListOptions{})
			return err
		}, 2*time.Minute).Should(Succeed(), "vela-core-apiserver answers through the hub")

		defs := names(viewer, "definitions")
		Expect(defs).Should(ContainElements("vela-system.webservice", "vela-system.e2e-db"), "the tenant's grant and the project's")
		Expect(defs).ShouldNot(ContainElement("vela-system.k8s-objects"), "privileged, granted to neither")
		Expect(names(viewer, "destinations")).Should(ContainElements("local.e2e-web", "local.e2e-web-dev"))

		got, err := viewer.Resource(gv.WithResource("definitions")).Namespace("e2e-web").Get(ctx, "vela-system.webservice", metav1.GetOptions{})
		Expect(err).Should(Succeed())
		_, hasSchema, _ := unstructured.NestedMap(got.Object, "spec", "schema")
		Expect(hasSchema).Should(BeTrue(), "a get carries the parameter schema")

		render := func(d dynamic.Interface, typ string) (*unstructured.Unstructured, error) {
			return d.Resource(gv.WithResource("renders")).Namespace("e2e-web").Create(ctx, &unstructured.Unstructured{Object: map[string]interface{}{
				"apiVersion": gv.String(), "kind": "Render", "metadata": map[string]interface{}{"name": "look"},
				"spec": map[string]interface{}{"components": []interface{}{map[string]interface{}{"name": "db", "type": typ}}},
			}}, metav1.CreateOptions{})
		}
		out, err := render(dev, "e2e-db")
		Expect(err).Should(Succeed())
		objects, _, _ := unstructured.NestedSlice(out.Object, "status", "objects")
		Expect(objects).Should(HaveLen(1))
		Expect(objects[0]).Should(HaveKeyWithValue("component", "db"))
		var cms corev1.ConfigMapList
		Expect(hub.List(ctx, &cms, client.InNamespace("e2e-web"))).Should(Succeed())
		for _, cm := range cms.Items {
			Expect(cm.Name).ShouldNot(Equal("db"), "a render writes nothing")
		}

		_, err = render(dev, "k8s-objects")
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "%v", err)
		Expect(err.Error()).Should(ContainSubstring("k8s-objects"))

		_, err = render(viewer, "e2e-db")
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "RBAC: a viewer reads, a developer renders: %v", err)

		By("vela dry-run renders through the hub, vela project shows the views")
		Expect(os.WriteFile("/tmp/e2e-render-app.yaml", []byte("apiVersion: core.oam.dev/v1beta1\nkind: Application\nmetadata: {name: look, namespace: e2e-web}\nspec:\n  components: [{name: db, type: e2e-db}]\n"), 0o600)).Should(Succeed())
		text, err := vela("dry-run", "-f", "/tmp/e2e-render-app.yaml", "-n", "e2e-web")
		Expect(err).Should(Succeed(), text)
		Expect(text).Should(ContainSubstring("# Application(look) -- Component(db)"))
		Expect(text).ShouldNot(ContainSubstring("rendering here"))
		text, err = vela("project", "destinations", "-n", "e2e-web")
		Expect(err).Should(Succeed(), text)
		Expect(text).Should(ContainSubstring("local.e2e-web-dev"))
	})

	It("migrates VelaUX's datastore, selector restrictions and spoke privileges (KEP-2.37, Migration)", func() {
		applyFile("testdata/migrate.yaml")
		reader := &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "kubevela:reader:binding"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "kubevela:reader"},
			Subjects: []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "e2e-carol"}}}
		Expect(client.IgnoreAlreadyExists(spoke.Create(ctx, reader))).Should(Succeed())
		var merged []string
		DeferCleanup(func() {
			_ = spoke.Delete(ctx, reader)
			for _, t := range merged {
				_ = hub.Patch(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: t}}, client.RawPatch(types.MergePatchType, []byte(`{"spec":{"selectorGrants":null}}`)))
			}
			for _, n := range []string{"e2e-ux", "e2e-ux-dev"} {
				_ = hub.Delete(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: n}})
			}
			_ = hub.Delete(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "e2e-ux"}})
			for _, obj := range readFile("testdata/migrate.yaml") {
				_ = hub.Delete(ctx, obj)
			}
			_ = hub.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-ux"}})
		})
		gold := "vela:definitions:components:vela-system.e2e-gold"
		Eventually(func() error { return hub.Get(ctx, client.ObjectKey{Name: gold}, &rbacv1.ClusterRole{}) }, time.Minute).Should(Succeed())

		text, err := vela("access", "migrate", "--dry-run", "--json")
		Expect(err).Should(Succeed(), text)
		var res struct {
			Manifests []struct {
				Comment string                 `json:"comment"`
				Object  map[string]interface{} `json:"object"`
			} `json:"manifests"`
			Report []string `json:"report"`
		}
		Expect(json.Unmarshal([]byte(text), &res)).Should(Succeed(), text)
		report := strings.Join(res.Report, "\n")
		Expect(report).Should(ContainSubstring("cluster " + spokeName + ": User e2e-carol hold kubevela:reader cluster-wide"))

		By("applying what it prints: new objects created, the rest merged")
		for _, m := range res.Manifests {
			u := &unstructured.Unstructured{Object: m.Object}
			switch {
			case strings.HasPrefix(m.Comment, "parity"):
				continue // the suite's own access-roles Config stands
			case strings.HasPrefix(m.Comment, "merge into"):
				b, err := json.Marshal(m.Object)
				Expect(err).Should(Succeed())
				Expect(hub.Patch(ctx, u, client.RawPatch(types.MergePatchType, b))).Should(Succeed(), m.Comment)
				if u.GetKind() == "Tenant" {
					merged = append(merged, u.GetName())
				}
			default:
				Expect(hub.Create(ctx, u)).Should(Succeed(), m.Comment)
			}
		}
		Expect(merged).ShouldNot(BeEmpty(), "the selector restriction lands on the root tenants")

		ann := access.Subject{User: "e2e-ann", Groups: []string{"system:authenticated"}}
		bound := func(ns, name string) bool {
			return hub.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, &rbacv1.RoleBinding{}) == nil
		}
		Eventually(func(g Gomega) {
			var p v1alpha1.Project
			g.Expect(hub.Get(ctx, client.ObjectKey{Name: "e2e-ux-dev"}, &p)).Should(Succeed())
			g.Expect(p.Status.Namespace).Should(Equal(v1alpha1.NamespaceReady), "the env's namespace is adopted where it is")
			g.Expect(allowed(ann, "e2e-ux-dev", "create", "core.oam.dev", "applications", "")).Should(BeTrue(), "VelaUX's project admin is the Tenant's admin member")
			g.Expect(bound("e2e-ux-dev", gold)).Should(BeTrue(), "the label restriction is a selector grant")
		}, 2*time.Minute).Should(Succeed())

		By("the selector grant follows the namespace's labels")
		Expect(hub.Patch(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-ux-dev"}},
			client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"labels":{"tier":"silver"}}}`)))).Should(Succeed())
		Eventually(func() bool { return bound("e2e-ux-dev", gold) }, time.Minute).Should(BeFalse())

		By("vela access grant --spoke-rbac is grant-privileges, and says what it is")
		_, err = vela("access", "grant", "--user", "e2e-carol", "--for-cluster", spokeName)
		Expect(err).Should(MatchError(ContainSubstring("pass --spoke-rbac to say so")))
	})

	It("checks an Operation as its invoker: the template, the Application, the clusters", func() {
		applyFile("testdata/operations.yaml")
		operation := func(name, template string, clusters ...string) *unstructured.Unstructured {
			u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "Operation",
				"metadata": map[string]interface{}{"namespace": "e2e-web", "name": name},
				"spec":     map[string]interface{}{"template": template, "source": map[string]interface{}{"app": "ctx"}}}}
			if len(clusters) > 0 {
				_ = unstructured.SetNestedStringSlice(u.Object, clusters, "spec", "clusters")
			}
			return u
		}
		dev := as("e2e-dev", "e2e-devs", "system:authenticated")
		viewer := as("e2e-viewer", "e2e-watch", "system:authenticated")
		devs := access.Subject{User: "e2e-dev", Groups: []string{"e2e-devs", "system:authenticated"}}
		Eventually(func() bool {
			return allowed(devs, "e2e-web", access.VerbInvoke, "core.oam.dev", "operationtemplates", "vela-system.e2e-restart")
		}, time.Minute).Should(BeTrue(), "the roles for the new template are written and bound")
		Expect(dev.Create(ctx, operation("restart", "e2e-restart", spokeName))).Should(Succeed())

		err := dev.Create(ctx, operation("wipe", "e2e-wipe"))
		Expect(err).Should(HaveOccurred())
		Expect(err.Error()).Should(ContainSubstring("may not invoke OperationTemplate vela-system/e2e-wipe"))
		Expect(err.Error()).Should(ContainSubstring("may not operate-irreversible on Application ctx"))

		err = dev.Create(ctx, operation("elsewhere", "e2e-restart", "e2e-nowhere"))
		Expect(err).Should(HaveOccurred())
		Expect(err.Error()).Should(ContainSubstring("may not operate on cluster e2e-nowhere"))

		err = viewer.Create(ctx, operation("look", "e2e-restart"))
		Expect(err).Should(HaveOccurred())
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "RBAC refuses a viewer before admission: %v", err)

		By("a hand-written AccessRole gets its role's operations")
		Expect(hub.Create(ctx, &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "e2e-web", Name: "careful"},
			Spec: accessv1alpha1.AccessRoleSpec{Role: "developer", AssumableBy: []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "e2e-devs"}}}})).Should(Succeed())
		careful := access.Subject{User: access.ServiceAccountUser("e2e-web", "vela-role-careful"),
			Groups: []string{"system:serviceaccounts", "system:serviceaccounts:e2e-web", "system:authenticated"}}
		Eventually(func() bool {
			return allowed(careful, "e2e-web", access.VerbInvoke, "core.oam.dev", "operationtemplates", "vela-system.e2e-restart")
		}, time.Minute).Should(BeTrue())
		Expect(allowed(careful, "e2e-web-dev", "create", "", "pods/exec", "")).Should(BeTrue(), "and its destination access")
	})

	It("stamps the tenant's blueprint, and guards what it made", func() {
		Eventually(func() error {
			return hub.Get(ctx, client.ObjectKey{Namespace: "e2e-web", Name: "limits"}, &corev1.LimitRange{})
		}, 3*time.Minute).Should(Succeed())
		Eventually(func(g Gomega) string {
			q := &corev1.ResourceQuota{}
			g.Expect(spoke.Get(ctx, client.ObjectKey{Namespace: "e2e-web", Name: "quota"}, q)).Should(Succeed())
			v := q.Spec.Hard[corev1.ResourceLimitsCPU]
			return v.String()
		}, 3*time.Minute).Should(Equal("2"))
		lead := as("e2e-lee", "e2e-leads", "system:authenticated")
		err := lead.Delete(ctx, &corev1.LimitRange{ObjectMeta: metav1.ObjectMeta{Namespace: "e2e-web", Name: "limits"}})
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "%v", err)
	})

	It("answers can-i and why from the CLI", func() {
		out, err := vela("access", "can-i", "use", "componentdefinitions/vela-system.webservice", "--project", "e2e-web")
		Expect(err).Should(Succeed())
		Expect(out).Should(ContainSubstring("yes"))
		out, err = vela("access", "can-i", "use", "componentdefinitions/vela-system.k8s-objects", "--project", "e2e-web")
		Expect(err).Should(MatchError(cli.ErrAccessRefused))
		Expect(out).Should(ContainSubstring("no: not in vela:definitions:standard (privileged)"))
		out, err = vela("access", "why", "use", "componentdefinitions/vela-system.e2e-db", "--project", "e2e-web")
		Expect(err).Should(Succeed())
		Expect(out).Should(ContainSubstring("yes: ClusterRoleBinding vela:tenant:e2e-pay:grant:vela:definitions:standard binds vela:definitions:standard"))
	})

	It("previews a move with the controller's own planner", func() {
		out, err := vela("project", "move", "e2e-web", "--to", "e2e-risk", "--dry-run")
		Expect(err).Should(Succeed())
		Expect(out).Should(ContainSubstring("Does not fit:"))
		Expect(out).Should(ContainSubstring("Cluster set:e2e-eu: no set e2e-eu in the tenant or the hub"))
		Expect(out).Should(ContainSubstring("Destinations it would lose: local/e2e-web-dev, spoke/e2e-web"))
		p := &v1alpha1.Project{}
		Expect(hub.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-e2e-pay", Name: "web"}, p)).Should(Succeed(), "the project is still in its Tenant")
	})

	It("holds members to sessions under standingGrants false, in their project only", func() {
		t := &v1alpha1.Tenant{}
		off := false
		edit(t, "e2e-pay", func() { t.Spec.StandingGrants = &off })
		ann := as("e2e-ann", "e2e-devs", "system:authenticated")
		Eventually(func() error {
			return ann.Create(ctx, app("e2e-web", "standing", "e2e-db"), client.DryRunAll)
		}, time.Minute).Should(Satisfy(apierrors.IsForbidden), "no standing role")

		who := &authnv1.SelfSubjectReview{}
		Expect(ann.Create(ctx, who)).Should(Succeed())
		public, private, err := sessions.NewKey()
		Expect(err).Should(Succeed())
		s := &accessv1alpha1.AccessSession{
			ObjectMeta: metav1.ObjectMeta{Namespace: "e2e-web", GenerateName: "developer-", Annotations: map[string]string{
				sessions.AnnotationUser: who.Status.UserInfo.Username, sessions.AnnotationGroups: sessions.JoinGroups(who.Status.UserInfo.Groups)}},
			Spec: accessv1alpha1.AccessSessionSpec{Role: "developer", Duration: metav1.Duration{Duration: 15 * time.Minute}, PublicKey: public}}
		Eventually(func() error { return ann.Create(ctx, s) }, time.Minute).Should(Succeed())
		Eventually(func(g Gomega) accessv1alpha1.SessionPhase {
			g.Expect(ann.Get(ctx, client.ObjectKeyFromObject(s), s)).Should(Succeed())
			return s.Status.Phase
		}, time.Minute).Should(Equal(accessv1alpha1.SessionOpen), "%s", s.Status.Message)
		token, err := sessions.Open(public, private, s.Status.SealedToken)
		Expect(err).Should(Succeed())

		role := withToken(token)
		Expect(role.Create(ctx, app("e2e-web", "assumed", "e2e-db"), client.DryRunAll)).Should(Succeed())
		Expect(apierrors.IsForbidden(role.Create(ctx, app("e2e-batch", "assumed", "e2e-db"), client.DryRunAll))).Should(BeTrue())

		Expect(ann.Delete(ctx, s)).Should(Succeed())
		Eventually(func() bool {
			return apierrors.IsUnauthorized(role.Create(ctx, &authnv1.SelfSubjectReview{}))
		}, 30*time.Second, time.Second).Should(BeTrue(), "the token stops working once the session ends")
	})
})

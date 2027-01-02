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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	storagev1 "k8s.io/api/storage/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	tenancyctrl "github.com/oam-dev/kubevela/pkg/controller/tenancy"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	veloperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
	"github.com/oam-dev/kubevela/references/cli"
)

const (
	defs    = "core.oam.dev"
	accessG = "access.oam.dev"
)

// The namespaces the Tenant controller gives the projects web and batch of e2e-pay, and web's dev environment.
const (
	webNS   = "e2e-pay-web"
	batchNS = "e2e-pay-batch"
	devNS   = "e2e-pay-web-dev"
)

var (
	// e2e-pay writes a ceiling, so its projects hold no Tenant group.
	web    = access.ProjectSubject(webNS, nil)
	webKey = client.ObjectKey{Namespace: access.TenantNamespace("e2e-pay"), Name: "web"}
)

func app(namespace, name, compType string, policies ...v1beta1.AppPolicy) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name},
		Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: name, Type: compType}}, Policies: policies}}
}

func topology(cluster, namespace string) v1beta1.AppPolicy {
	b, _ := json.Marshal(map[string]interface{}{"clusters": []string{cluster}, "namespace": namespace})
	return v1beta1.AppPolicy{Name: "where", Type: "topology", Properties: &runtime.RawExtension{Raw: b}}
}

// named is a topology naming one of the project's environments or targets.
func named(key string, value interface{}) v1beta1.AppPolicy {
	b, _ := json.Marshal(map[string]interface{}{key: value})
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

// removeHooks lets go of whatever waits to be removed: the template goes, and so do the Operations it had already started.
func removeHooks() {
	for _, obj := range readFile("testdata/operation-removal.yaml") {
		Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
	}
	ran := &v2alpha1.OperationList{}
	Expect(hub.List(ctx, ran, client.InNamespace("vela-system"))).Should(Succeed())
	for i := range ran.Items {
		if ran.Items[i].Spec.Removal != nil {
			Expect(client.IgnoreNotFound(hub.Delete(ctx, &ran.Items[i]))).Should(Succeed())
		}
	}
}

// removeFixtures deletes what a run leaves, what its planes made and namespaces with it, so every run starts from nothing.
func removeFixtures() {
	removeHooks()
	for _, f := range []string{"testdata/projects.yaml", "testdata/operation-tenant-upgrade.yaml", "testdata/operations.yaml", "testdata/base.yaml"} {
		for _, obj := range readFile(f) {
			_ = hub.Delete(ctx, obj)
		}
	}
	// An environment's namespace outlives its project, on the hub as on a spoke.
	_ = hub.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: devNS}})
	Eventually(func(g Gomega) {
		var tenants v1alpha1.TenantList
		g.Expect(hub.List(ctx, &tenants)).Should(Succeed())
		for _, t := range tenants.Items {
			g.Expect(t.Name).ShouldNot(HavePrefix("e2e-"))
		}
		// Another run may publish something else under the same version.
		for _, rev := range []client.Object{&v1alpha1.TenantBlueprintRevision{}, &v1alpha1.TenantPlaneRevision{}} {
			for _, name := range []string{"e2e-team-v1.0.0", "e2e-limits-v1.0.0", "e2e-quotas-v1.0.0"} {
				rev.SetNamespace("vela-system")
				rev.SetName(name)
				g.Expect(client.IgnoreNotFound(hub.Delete(ctx, rev))).Should(Succeed())
			}
		}
		// What a source read is kept past the project it was read for, and a project of the same name is served it.
		for _, ns := range []string{webNS, batchNS, devNS} {
			g.Expect(hub.DeleteAllOf(ctx, &corev1.Secret{}, client.InNamespace("vela-system"),
				client.MatchingLabels{"sourcecache.oam.dev/consumer-namespace": ns})).Should(Succeed())
			g.Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{}))).Should(BeTrue(), ns)
		}
	}, 3*time.Minute).Should(Succeed())
	freeNames("e2e-")
	clearSpoke()
}

// freeNames deletes the namespaces of removed Tenants whose names start so, as the names are refused while they are there.
func freeNames(prefix string) {
	Eventually(func(g Gomega) {
		var all corev1.NamespaceList
		g.Expect(hub.List(ctx, &all, client.HasLabels{tenancy.LabelTenantNamespace})).Should(Succeed())
		left := 0
		for i := range all.Items {
			if strings.HasPrefix(all.Items[i].Name, access.TenantNamespace(prefix)) {
				_ = hub.Delete(ctx, &all.Items[i])
				left++
			}
		}
		g.Expect(left).Should(BeZero())
	}, 3*time.Minute).Should(Succeed())
}

// clearSpoke removes the projects' namespaces from the spoke, which deleting them on the hub does not.
func clearSpoke() {
	for _, ns := range []string{webNS, batchNS} {
		_ = spoke.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})
	}
	Eventually(func(g Gomega) {
		for _, ns := range []string{webNS, batchNS} {
			g.Expect(apierrors.IsNotFound(spoke.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{}))).Should(BeTrue(), ns)
		}
	}, 3*time.Minute).Should(Succeed())
}

// sessionsOnly has e2e-pay's members hold their roles in sessions alone, which is when there are roles to assume.
func sessionsOnly() {
	GinkgoHelper()
	t, off := &v1alpha1.Tenant{}, false
	edit(t, client.ObjectKey{Name: "e2e-pay"}, func() { t.Spec.StandingGrants = &off })
	Eventually(func() error {
		return hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "developer"}, &accessv1alpha1.AccessRole{})
	}, time.Minute).Should(Succeed())
}

// assume has who open a session of role in webNS, and gives it and a client in the role.
func assume(who client.Client, role string) (*accessv1alpha1.AccessSession, client.Client) {
	GinkgoHelper()
	me := &authnv1.SelfSubjectReview{}
	Expect(who.Create(ctx, me)).Should(Succeed())
	public, private, err := sessions.NewKey()
	Expect(err).Should(Succeed())
	s := &accessv1alpha1.AccessSession{
		ObjectMeta: metav1.ObjectMeta{Namespace: webNS, GenerateName: role + "-", Annotations: map[string]string{
			sessions.AnnotationUser: me.Status.UserInfo.Username, sessions.AnnotationGroups: sessions.JoinGroups(me.Status.UserInfo.Groups)}},
		Spec: accessv1alpha1.AccessSessionSpec{Role: role, Duration: metav1.Duration{Duration: 15 * time.Minute}, PublicKey: public}}
	Eventually(func() error { return who.Create(ctx, s) }, time.Minute).Should(Succeed())
	Eventually(func(g Gomega) accessv1alpha1.SessionPhase {
		g.Expect(who.Get(ctx, client.ObjectKeyFromObject(s), s)).Should(Succeed())
		return s.Status.Phase
	}, time.Minute).Should(Equal(accessv1alpha1.SessionOpen), func() string { return s.Status.Message })
	token, err := sessions.Open(public, private, s.Status.SealedToken)
	Expect(err).Should(Succeed())
	return s, withToken(token)
}

// end has who end their session s, and waits for role, its client, to stop working.
func end(who client.Client, s *accessv1alpha1.AccessSession, role client.Client) {
	GinkgoHelper()
	Expect(who.Patch(ctx, s, client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"annotations":{"`+accessv1alpha1.AnnotationEnd+`":"`+s.Annotations[sessions.AnnotationUser]+`"}}}`)))).Should(Succeed())
	Eventually(func() bool {
		return apierrors.IsUnauthorized(role.Create(ctx, &authnv1.SelfSubjectReview{}))
	}, 30*time.Second, time.Second).Should(BeTrue(), "the token stops working once the session ends")
}

var _ = Describe("Tenants, projects and the access model", Ordered, func() {
	BeforeAll(func() {
		removeFixtures()
		applyFile("testdata/base.yaml")
		applyFile("testdata/projects.yaml")
		for _, p := range []string{"web", "batch"} {
			pr := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: webKey.Namespace, Name: p}}
			Eventually(condition(pr, func() []metav1.Condition { return pr.Status.Conditions }, "Ready"), time.Minute).Should(Equal(metav1.ConditionTrue))
		}
	})

	AfterAll(func() {
		var apps v1beta1.ApplicationList
		for _, ns := range []string{webNS, batchNS} {
			Expect(hub.List(ctx, &apps, client.InNamespace(ns))).Should(Succeed())
			for i := range apps.Items {
				_ = hub.Delete(ctx, &apps.Items[i])
			}
		}
		Eventually(func(g Gomega) {
			for _, ns := range []string{webNS, batchNS} {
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
				{access.VerbUse, accessG, "destinations", spokeName + "." + webNS, true},         // its default environment
				{access.VerbUse, accessG, "destinations", "local." + devNS, true},                // and dev
				{access.VerbUse, accessG, "destinations", spokeName + "." + batchNS, false},      // another project's
			} {
				g.Expect(allowed(web, webNS, c.verb, c.group, c.resource, c.name)).Should(Equal(c.want), fmt.Sprintf("%s %s/%s", c.verb, c.resource, c.name))
			}
		}, time.Minute).Should(Succeed())
	})

	It("withholds a grant outside the tenant's ceiling, and says why", func() {
		p := &v1alpha1.Project{}
		edit(p, webKey, func() { p.Spec.Grants = append(p.Spec.Grants, "vela:definitions:components:vela-system.k8s-objects") })
		Eventually(condition(p, func() []metav1.Condition { return p.Status.Conditions }, "OutsideCeiling"), time.Minute).Should(Equal(metav1.ConditionTrue))
		Expect(allowed(web, webNS, access.VerbUse, defs, "componentdefinitions", "vela-system.k8s-objects")).Should(BeFalse())
		edit(p, webKey, func() { p.Spec.Grants = p.Spec.Grants[:len(p.Spec.Grants)-1] })
		Eventually(condition(p, func() []metav1.Condition { return p.Status.Conditions }, "OutsideCeiling"), time.Minute).Should(Equal(metav1.ConditionFalse))
	})

	It("renders with the tenant's and the project's context", func() {
		whose := app(webNS, "ctx", "e2e-context")
		whose.Spec.Policies = []v1beta1.AppPolicy{{Name: "ctx-whose", Type: "e2e-whose", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}}
		Expect(hub.Create(ctx, whose)).Should(Succeed())
		Eventually(func(g Gomega) map[string]string {
			cm := &corev1.ConfigMap{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "ctx"}, cm)).Should(Succeed())
			return cm.Data
		}, 2*time.Minute).Should(Equal(map[string]string{"tenant": "e2e-pay", "path": "e2e-acme/e2e-pay", "costCentre": "4410", "project": "web", "logIndex": "e2e-web"}))
		Eventually(func(g Gomega) map[string]string {
			cm := &corev1.ConfigMap{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "ctx-whose"}, cm)).Should(Succeed())
			return cm.Data
		}, time.Minute).Should(Equal(map[string]string{"tenant": "e2e-pay", "project": "web"}), "a policy's render too")
	})

	It("refuses a definition the project may not use", func() {
		err := hub.Create(ctx, app(webNS, "privileged", "k8s-objects"))
		Expect(err).Should(HaveOccurred())
		missing := hub.Create(ctx, app(webNS, "privileged", "no-objects"))
		Expect(missing).Should(HaveOccurred())
		said := func(err error, typ string) string {
			return regexp.MustCompile(`\(requestUID=[^)]*\)`).ReplaceAllString(strings.ReplaceAll(err.Error(), typ, "TYPE"), "")
		}
		Expect(said(err, "k8s-objects")).Should(Equal(said(missing, "no-objects")), "under a ceiling, one it may not use is one that does not exist")
	})

	It("holds a project to its Tenant's ceiling, whatever a Tenant above gives", func() {
		acme := &v1alpha1.Tenant{}
		key := client.ObjectKey{Name: "e2e-acme"}
		edit(acme, key, func() {
			acme.Spec.Grants = []string{"vela:definitions:components:vela-system.k8s-objects", "vela:definitions:components:vela-system.e2e-limits"}
		})
		DeferCleanup(func() { edit(acme, key, func() { acme.Spec.Grants = nil }) })
		Eventually(func() error {
			return hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "vela:definitions:components:vela-system.e2e-limits"}, &rbacv1.RoleBinding{})
		}, time.Minute).Should(Succeed(), "what e2e-acme gives and e2e-pay allows is bound to the project")
		err := hub.Create(ctx, app(webNS, "from-above", "k8s-objects"), client.DryRunAll)
		Expect(err).Should(HaveOccurred())
		Expect(err.Error()).Should(ContainSubstring("has no component type of this name that it may use"))
	})

	It("lets a Tenant's admins grant what KubeVela makes, and no role of the cluster's", func() {
		lead := as("lead", "e2e-leads", "system:authenticated")
		grant := func(role string) error {
			t := &v1alpha1.Tenant{}
			Expect(lead.Get(ctx, client.ObjectKey{Name: "e2e-pay"}, t)).Should(Succeed())
			t.Spec.Grants = append(t.Spec.Grants, role)
			return lead.Update(ctx, t, client.DryRunAll)
		}
		for _, role := range []string{"cluster-admin", "vela:system", "vela:tenant:e2e-risk:admin"} {
			err := grant(role)
			Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "%s: %v", role, err)
			Expect(err.Error()).Should(ContainSubstring("only somebody who may bind any ClusterRole grants " + role))
		}
		Expect(grant("vela:definitions:category:database")).Should(Succeed())
	})

	It("refuses a destination outside the project", func() {
		err := hub.Create(ctx, app(webNS, "elsewhere", "e2e-db", topology(spokeName, batchNS)))
		Expect(err).Should(HaveOccurred())
		Expect(err.Error()).Should(ContainSubstring(batchNS))
	})

	It("dispatches to the spoke as the project", func() {
		Expect(hub.Create(ctx, app(webNS, "remote", "e2e-db", topology(spokeName, webNS)))).Should(Succeed())
		Eventually(func() error {
			return spoke.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "remote"}, &corev1.ConfigMap{})
		}, 2*time.Minute).Should(Succeed())
		rbs := &rbacv1.RoleBindingList{}
		Expect(spoke.List(ctx, rbs, client.InNamespace(webNS))).Should(Succeed())
		var toProject bool
		for _, b := range rbs.Items {
			for _, s := range b.Subjects {
				toProject = toProject || (s.Kind == rbacv1.ServiceAccountKind && s.Namespace == webNS && s.Name == access.ProjectServiceAccount)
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
			g.Expect(may(dev, webNS, "create", "pods", "exec")).Should(BeTrue(), "developer exec")
			g.Expect(may(viewer, webNS, "get", "pods", "log")).Should(BeTrue(), "viewer logs")
		}, time.Minute).Should(Succeed())
		Expect(may(viewer, webNS, "create", "pods", "exec")).Should(BeFalse(), "viewer exec")
		Expect(may(dev, webNS, "get", "secrets", "")).Should(BeFalse(), "secrets")
		Expect(may(dev, webNS, "update", "configmaps", "")).Should(BeFalse(), "writes")
		Expect(may(dev, "kube-system", "get", "pods", "log")).Should(BeFalse(), "another namespace")
		Expect(may(viewer, batchNS, "get", "pods", "log")).Should(BeFalse(), "another project's env")
		stranger := asThroughGateway("e2e-stranger", "system:authenticated")
		err := stranger.Create(onSpoke, &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{
			ResourceAttributes: &authzv1.ResourceAttributes{Namespace: webNS, Verb: "get", Resource: "pods"}}})
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "the hub refuses the proxy to a stranger: %v", err)
	})

	It("deploys to an environment by its name, whose namespace the first deploy makes", func() {
		Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Name: devNS}, &corev1.Namespace{}))).Should(BeFalse(), "a blueprint has it made beforehand")
		Expect(hub.Create(ctx, app(webNS, "pinned", "e2e-db", named("environment", "dev")))).Should(Succeed())
		Eventually(func() error {
			return hub.Get(ctx, client.ObjectKey{Namespace: devNS, Name: "pinned"}, &corev1.ConfigMap{})
		}, 2*time.Minute).Should(Succeed())
		ns := &corev1.Namespace{}
		Expect(hub.Get(ctx, client.ObjectKey{Name: devNS}, ns)).Should(Succeed())
		Expect(ns.Labels).Should(And(HaveKeyWithValue("tenant.oam.dev/name", "e2e-pay"), HaveKeyWithValue("tenant.oam.dev/project", "web"),
			HaveKeyWithValue("tenant.oam.dev/environment", "dev")))
	})

	It("deploys to a target, an environment and some of its clusters", func() {
		Expect(hub.Create(ctx, app(webNS, "aimed", "e2e-db", named("targets", []string{"eu"})))).Should(Succeed())
		Eventually(func() error {
			return spoke.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "aimed"}, &corev1.ConfigMap{})
		}, 2*time.Minute).Should(Succeed())
		Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "aimed"}, &corev1.ConfigMap{}))).Should(BeTrue(), "the target is the spoke alone")
	})

	It("reads the Platform's source as the Platform, though the project may call nothing it calls", func() {
		Expect(allowed(web, webNS, access.VerbUse, "cue.oam.dev", "packages/functions", "vela/kube.#Get")).Should(BeFalse())
		region := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "e2e-region"}, Data: map[string]string{"region": "eu"}}
		Expect(client.IgnoreAlreadyExists(hub.Create(ctx, region))).Should(Succeed())
		a := app(webNS, "e2e-sourced", "e2e-echo")
		a.Annotations = map[string]string{"app.oam.dev/cel-expressions": "true"}
		a.Spec.Sources = []v1beta1.ApplicationSource{{Name: "where", Type: "e2e-shared-region"}}
		a.Spec.Components[0].Properties = &runtime.RawExtension{Raw: []byte(`{"value":"$(source.where.region)"}`)}
		Expect(hub.Create(ctx, a)).Should(Succeed())
		Eventually(func(g Gomega) string {
			cm := &corev1.ConfigMap{}
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(a), a)).Should(Succeed())
			b, _ := json.Marshal(a.Status)
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "e2e-sourced"}, cm)).Should(Succeed(), string(b))
			return cm.Data["value"]
		}, time.Minute).Should(Equal("eu"))
	})

	It("reads another project's objects once its reads names it", func() {
		batchNS := "e2e-pay-batch"
		rates := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: batchNS, Name: "e2e-rates"}, Data: map[string]string{"value": "four"}}
		Expect(client.IgnoreAlreadyExists(hub.Create(ctx, rates))).Should(Succeed())
		reading := func(name string) *v1beta1.Application {
			a := app(webNS, name, "e2e-echo")
			a.Annotations = map[string]string{"app.oam.dev/cel-expressions": "true"}
			a.Spec.Sources = []v1beta1.ApplicationSource{{Name: "rates", Type: "e2e-neighbour",
				Properties: &runtime.RawExtension{Raw: []byte(`{"namespace":"` + batchNS + `"}`)}}}
			a.Spec.Components[0].Properties = &runtime.RawExtension{Raw: []byte(`{"value":"$(source.rates.value)"}`)}
			return a
		}
		before := reading("reads-before")
		Expect(hub.Create(ctx, before)).Should(Succeed())
		Eventually(func(g Gomega) string {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(before), before)).Should(Succeed())
			b, _ := json.Marshal(before.Status)
			return string(b)
		}, time.Minute).Should(ContainSubstring("may not read ConfigMap " + batchNS + "/e2e-rates"))
		Expect(hub.Delete(ctx, before)).Should(Succeed())

		p := &v1alpha1.Project{}
		edit(p, webKey, func() { p.Spec.Reads = []string{"batch"} })
		Eventually(func() error {
			return hub.Get(ctx, client.ObjectKey{Namespace: batchNS, Name: tenancy.ReachBinding(webNS, access.VerbRead)}, &rbacv1.RoleBinding{})
		}, time.Minute).Should(Succeed())
		after := reading("reads-after")
		Expect(hub.Create(ctx, after)).Should(Succeed())
		Eventually(func(g Gomega) string {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(after), after)).Should(Succeed())
			b, _ := json.Marshal(after.Status)
			cm := &corev1.ConfigMap{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "reads-after"}, cm)).Should(Succeed(), string(b))
			return cm.Data["value"]
		}, 2*time.Minute).Should(Equal("four"))
		edit(p, webKey, func() { p.Spec.Reads = nil })
	})

	It("checks a project's own step's calls as the project, saved and run, and gives it the tenant and project", func() {
		touch := func(name string) *v1beta1.Application {
			a := app(webNS, name, "e2e-db")
			props, _ := json.Marshal(map[string]string{"name": name + "-out"})
			a.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{{WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{
				Name: "touch", Type: "e2e-touch", Properties: &runtime.RawExtension{Raw: props}}}}}
			return a
		}
		mayApply := func() bool {
			return allowed(web, webNS, access.VerbUse, "cue.oam.dev", "packages/functions", "vela/kube.#Apply")
		}

		By("the definition is refused when saved, while the project may not make its calls")
		Expect(mayApply()).Should(BeFalse())
		for _, def := range readFile("testdata/touch.yaml") {
			Expect(hub.Create(ctx, def)).Should(MatchError(ContainSubstring("project e2e-pay/web may not use vela/kube.#Apply")))
		}

		By("granted the calls, it is saved and runs")
		write := "vela:packages:" + roles.PackageRoleSegment("vela/kube") + ":write"
		p := &v1alpha1.Project{}
		edit(p, webKey, func() { p.Spec.Grants = append(p.Spec.Grants, write) })
		Eventually(mayApply, time.Minute).Should(BeTrue())
		applyFile("testdata/touch.yaml")
		Expect(hub.Create(ctx, touch("touch"))).Should(Succeed())
		Eventually(func(g Gomega) map[string]string {
			cm := &corev1.ConfigMap{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "touch-out"}, cm)).Should(Succeed())
			return cm.Data
		}, 2*time.Minute).Should(Equal(map[string]string{"by": "e2e-touch", "tenant": "e2e-pay", "project": "web"}), "a step renders with the tenant and the project too")

		By("the grant withdrawn, the saved definition is refused when it runs")
		edit(p, webKey, func() { p.Spec.Grants = slices.DeleteFunc(p.Spec.Grants, func(g string) bool { return g == write }) })
		Eventually(mayApply, time.Minute).Should(BeFalse())
		refused := touch("touch-refused")
		Expect(hub.Create(ctx, refused)).Should(Succeed())
		Eventually(func(g Gomega) string {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(refused), refused)).Should(Succeed())
			b, _ := json.Marshal(refused.Status.Workflow)
			return string(b)
		}, 2*time.Minute).Should(ContainSubstring("may not call vela/kube.#Apply"))
		Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "touch-refused-out"}, &corev1.ConfigMap{}))).Should(BeTrue())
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
			list, err := d.Resource(gv.WithResource(resource)).Namespace(webNS).List(ctx, metav1.ListOptions{})
			Expect(err).Should(Succeed())
			var out []string
			for _, u := range list.Items {
				out = append(out, u.GetName())
			}
			return out
		}
		Eventually(func() error {
			_, err := viewer.Resource(gv.WithResource("definitions")).Namespace(webNS).List(ctx, metav1.ListOptions{})
			return err
		}, 2*time.Minute).Should(Succeed(), "vela-core-apiserver answers through the hub")

		defs := names(viewer, "definitions")
		Expect(defs).Should(ContainElements("vela-system.webservice", "vela-system.e2e-db"), "the tenant's grant and the project's")
		Expect(defs).ShouldNot(ContainElement("vela-system.k8s-objects"), "privileged, granted to neither")
		Expect(names(viewer, "destinations")).Should(ContainElements("local."+webNS, "local."+devNS))

		to, err := viewer.Resource(gv.WithResource("destinations")).Namespace(webNS).Get(ctx, spokeName+"."+webNS, metav1.GetOptions{})
		Expect(err).Should(Succeed())
		labels, _, _ := unstructured.NestedStringMap(to.Object, "spec", "labels")
		Expect(labels).Should(Equal(map[string]string{"region": "eu"}), "the platform shows its region, and not its team")

		got, err := viewer.Resource(gv.WithResource("definitions")).Namespace(webNS).Get(ctx, "vela-system.webservice", metav1.GetOptions{})
		Expect(err).Should(Succeed())
		_, hasSchema, _ := unstructured.NestedMap(got.Object, "spec", "schema")
		Expect(hasSchema).Should(BeTrue(), "a get carries the parameter schema")

		By("a bare name still means the stored object")
		groups, err := discovery.NewDiscoveryClientForConfigOrDie(hubConfig).ServerGroups()
		Expect(err).Should(Succeed())
		at := func(name string) int {
			return slices.IndexFunc(groups.Groups, func(g metav1.APIGroup) bool { return g.Name == name })
		}
		Expect(at("vela.oam.dev")).Should(BeNumerically(">", at("config.oam.dev")))
		Expect(at("vela.oam.dev")).Should(BeNumerically(">", at("core.oam.dev")))

		By("Config templates without their CUE, and trackers without the objects applied")
		Expect(names(viewer, "configtemplates")).Should(ContainElement("vela-system.e2e-conn"))
		Expect(names(viewer, "configtemplates")).ShouldNot(ContainElement("vela-system.e2e-kept"), "private to the Platform")
		tmpl, err := viewer.Resource(gv.WithResource("configtemplates")).Namespace(webNS).Get(ctx, "vela-system.e2e-conn", metav1.GetOptions{})
		Expect(err).Should(Succeed())
		_, hasSchema, _ = unstructured.NestedMap(tmpl.Object, "spec", "schema", "properties", "host")
		Expect(hasSchema).Should(BeTrue(), "what to fill in")
		whole, err := tmpl.MarshalJSON()
		Expect(err).Should(Succeed())
		Expect(string(whole)).ShouldNot(ContainSubstring("parameter:"), "never the CUE")
		_, err = viewer.Resource(gv.WithResource("configtemplates")).Namespace(webNS).Get(ctx, "vela-system.e2e-kept", metav1.GetOptions{})
		Expect(apierrors.IsNotFound(err)).Should(BeTrue(), "%v", err)

		By("a Config from a sensitive template: the hub writes the Secret a developer may not")
		give := func(d dynamic.Interface, spec map[string]interface{}) (*unstructured.Unstructured, error) {
			return d.Resource(gv.WithResource("configs")).Namespace(webNS).Create(ctx, &unstructured.Unstructured{Object: map[string]interface{}{
				"apiVersion": gv.String(), "kind": "Config", "metadata": map[string]interface{}{"name": "hush"}, "spec": spec}}, metav1.CreateOptions{})
		}
		hush := map[string]interface{}{"template": "vela-system.e2e-hush", "properties": map[string]interface{}{"password": "HUNTER2"}}
		_, err = give(viewer, hush)
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "%v", err)
		wrote, err := give(dev, hush)
		Expect(err).Should(Succeed())
		Expect(fmt.Sprint(wrote.Object)).ShouldNot(ContainSubstring("HUNTER2"))
		Eventually(func(g Gomega) string {
			s := &corev1.Secret{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "hush"}, s)).Should(Succeed())
			return string(s.Data["password"])
		}, time.Minute).Should(Equal("HUNTER2"), "the Config controller rendered it")
		secrets := dev.Resource(schema.GroupVersionResource{Version: "v1", Resource: "secrets"}).Namespace(webNS)
		for _, name := range []string{"hush", "hush-properties"} {
			_, err = secrets.Get(ctx, name, metav1.GetOptions{})
			Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "%s: %v", name, err)
		}
		stored := dev.Resource(schema.GroupVersionResource{Group: "config.oam.dev", Version: "v1alpha1", Resource: "configs"}).Namespace(webNS)
		cfg, err := stored.Get(ctx, "hush", metav1.GetOptions{})
		Expect(err).Should(Succeed())
		Expect(fmt.Sprint(cfg.Object)).ShouldNot(ContainSubstring("HUNTER2"))
		Expect(stored.Delete(ctx, "hush", metav1.DeleteOptions{})).Should(Succeed())
		Eventually(func() bool {
			return apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "hush-properties"}, &corev1.Secret{}))
		}, time.Minute).Should(BeTrue(), "its Secret goes with it")

		trackers, err := viewer.Resource(gv.WithResource("applicationresourcetrackers")).Namespace(webNS).List(ctx, metav1.ListOptions{})
		Expect(err).Should(Succeed())
		Expect(trackers.Items).ShouldNot(BeEmpty())
		applied := 0
		for _, tr := range trackers.Items {
			objects, _, _ := unstructured.NestedSlice(tr.Object, "spec", "managedResources")
			for _, o := range objects {
				applied++
				Expect(o).ShouldNot(HaveKey("raw"))
				Expect(o).Should(HaveKey("kind"))
			}
		}
		Expect(applied).ShouldNot(BeZero())
		_, err = viewer.Resource(schema.GroupVersionResource{Group: "core.oam.dev", Version: "v1beta1", Resource: "resourcetrackers"}).List(ctx, metav1.ListOptions{})
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "%v", err)

		render := func(d dynamic.Interface, typ string) (*unstructured.Unstructured, error) {
			return d.Resource(gv.WithResource("renders")).Namespace(webNS).Create(ctx, &unstructured.Unstructured{Object: map[string]interface{}{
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
		Expect(hub.List(ctx, &cms, client.InNamespace(webNS))).Should(Succeed())
		for _, cm := range cms.Items {
			Expect(cm.Name).ShouldNot(Equal("db"), "a render writes nothing")
		}

		_, ungranted := render(dev, "k8s-objects")
		Expect(apierrors.IsForbidden(ungranted)).Should(BeTrue(), "%v", ungranted)
		Expect(ungranted.Error()).Should(ContainSubstring("has no component type of this name that it may use"))
		_, unknown := render(dev, "e2e-no-such-type")
		Expect(unknown).Should(HaveOccurred())
		Expect(strings.ReplaceAll(unknown.Error(), "e2e-no-such-type", "k8s-objects")).Should(Equal(ungranted.Error()), "nobody learns what the hub holds")

		_, err = render(viewer, "e2e-db")
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "RBAC: a viewer reads, a developer renders: %v", err)

		By("vela dry-run renders through the hub, vela project shows the views")
		Expect(os.WriteFile("/tmp/e2e-render-app.yaml", []byte("apiVersion: core.oam.dev/v1beta1\nkind: Application\nmetadata: {name: look, namespace: e2e-pay-web}\nspec:\n  components: [{name: db, type: e2e-db}]\n"), 0o600)).Should(Succeed())
		text, err := vela("dry-run", "-f", "/tmp/e2e-render-app.yaml", "-n", webNS)
		Expect(err).Should(Succeed(), text)
		Expect(text).Should(ContainSubstring("# Application(look) -- Component(db)"))
		Expect(text).ShouldNot(ContainSubstring("rendering here"))
		text, err = vela("project", "destinations", "-n", webNS)
		Expect(err).Should(Succeed(), text)
		Expect(text).Should(ContainSubstring("local." + devNS))
	})

	It("explains its kinds to kubectl", func() {
		for _, kind := range []string{"renders", "destinations", "definitions.vela.oam.dev", "roleoptions"} {
			text, err := kubectlAsDev("", "explain", kind)
			Expect(err).Should(Succeed(), "%s: %s", kind, text)
			Expect(text).Should(ContainSubstring("GROUP:      vela.oam.dev"), kind)
		}
		text, err := kubectlAsDev("", "explain", "renders.status.objects")
		Expect(err).Should(Succeed(), text)
		Expect(text).Should(And(ContainSubstring("destinations"), ContainSubstring("topology")))
	})

	It("renders what a developer creates with kubectl, with the controller's settings, for each place it goes", func() {
		region := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "e2e-region"}, Data: map[string]string{"region": "eu"}}
		Expect(client.IgnoreAlreadyExists(hub.Create(ctx, region))).Should(Succeed())
		spec := `
  sources: [{name: where, type: e2e-shared-region}]
  components: [{name: echo, type: e2e-echo, properties: {value: "$(source.where.region)"}}]
  policies:
    - {name: test, type: topology, properties: {environment: dev}}
    - {name: live, type: topology, properties: {targets: [eu]}}
    - {name: loud, type: override, properties: {components: [{name: echo, properties: {value: LOUD}}]}}
  workflow:
    steps:
      - {name: test, type: deploy, properties: {policies: [test]}}
      - {name: live, type: deploy, properties: {policies: [live, loud]}}
`
		doc := "metadata: {name: placed, namespace: " + webNS + ", annotations: {app.oam.dev/cel-expressions: \"true\"}}\nspec:" + spec
		render := "apiVersion: vela.oam.dev/v1alpha1\nkind: Render\n" + doc
		_, err := kubectl(render, "create", "-o", "yaml", "-f", "-")
		Expect(err).Should(Succeed(), "kubectl checks it by the hub's schema")
		_, err = kubectl(strings.Replace(render, "\nspec:", "\nspecs:", 1), "create", "-f", "-")
		Expect(err).Should(MatchError(ContainSubstring("unknown field \"specs\"")))
		// kubectl lists CRDs before it checks a kind that is only created, which a developer may not: Kubernetes' own
		// SelfSubjectAccessReview needs the same of them.
		text, err := kubectlAsDev(render, "create", "--validate=false", "-o", "yaml", "-f", "-")
		Expect(err).Should(Succeed())
		Expect(text).Should(ContainSubstring("value: eu"), "expressions are on for the controller, so they are here")
		Expect(text).Should(And(ContainSubstring("value: LOUD"), ContainSubstring("topology: live"), ContainSubstring("/"+webNS)))

		file := GinkgoT().TempDir() + "/app.yaml"
		Expect(os.WriteFile(file, []byte("apiVersion: core.oam.dev/v1beta1\nkind: Application\n"+doc), 0o600)).Should(Succeed())
		text, err = vela("dry-run", "-f", file, "-n", webNS)
		Expect(err).Should(Succeed(), text)
		Expect(text).Should(And(
			ContainSubstring("# Application(placed with topology test) -- Component(echo)\n# Deploys to local/e2e-pay-web-dev\n"),
			ContainSubstring("# Application(placed with topology live) -- Component(echo)\n# Deploys to "),
			ContainSubstring("value: eu"), ContainSubstring("value: LOUD")))
	})

	It("migrates VelaUX's datastore, selector restrictions and spoke privileges (KEP-2.37, Migration)", func() {
		applyFile("testdata/migrate.yaml")
		reader := &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "kubevela:reader:binding"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "kubevela:reader"},
			Subjects: []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "e2e-carol"}}}
		Expect(client.IgnoreAlreadyExists(spoke.Create(ctx, reader))).Should(Succeed())
		var merged []string
		var created []client.Object
		DeferCleanup(func() {
			_ = spoke.Delete(ctx, reader)
			for _, t := range merged {
				_ = hub.Patch(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: t}}, client.RawPatch(types.MergePatchType, []byte(`{"spec":{"selectorGrants":null}}`)))
			}
			for _, o := range created {
				_ = hub.Delete(ctx, o)
			}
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
		Expect(report).Should(ContainSubstring("definitions restricted to namespace e2e-ux-dev are granted to the whole of project migrated/e2e-ux"))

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
				Eventually(func() error { return client.IgnoreAlreadyExists(hub.Create(ctx, u.DeepCopy())) }, time.Minute).Should(Succeed(), m.Comment)
				created = append([]client.Object{u}, created...)
			}
		}
		Expect(merged).ShouldNot(BeEmpty(), "the selector restriction lands on the root tenants")

		ann := access.Subject{User: "e2e-ann", Groups: []string{"system:authenticated"}}
		bound := func(ns, name string) bool {
			return hub.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, &rbacv1.RoleBinding{}) == nil
		}
		Eventually(func(g Gomega) {
			var p v1alpha1.Project
			g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-migrated", Name: "e2e-ux"}, &p)).Should(Succeed())
			g.Expect(access.HubNamespaces(&p)).Should(ConsistOf("e2e-ux", "e2e-ux-dev"), "the project's namespace and its env's are adopted where they are")
			g.Expect(allowed(ann, "e2e-ux-dev", "create", "core.oam.dev", "applications", "")).Should(BeTrue(), "VelaUX's project admin is the project's")
			g.Expect(bound("e2e-ux", gold)).Should(BeTrue(), "the label on an environment's namespace is a selector grant to its project")
		}, 2*time.Minute).Should(Succeed())

		By("the selector grant follows the namespace's labels")
		Expect(hub.Patch(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-ux-dev"}},
			client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"labels":{"tier":"silver"}}}`)))).Should(Succeed())
		Eventually(func() bool { return bound("e2e-ux", gold) }, time.Minute).Should(BeFalse())

		By("vela access grant-privileges writes a person's RBAC into a cluster, outside any project")
		out, err := vela("access", "grant-privileges", "--user", "e2e-carol", "--for-cluster", spokeName, "--for-namespace", "default", "--readonly")
		Expect(err).ShouldNot(HaveOccurred(), out)
		var written rbacv1.RoleBindingList
		Expect(spoke.List(ctx, &written, client.InNamespace("default"))).Should(Succeed())
		var carols []string
		for i := range written.Items {
			for _, who := range written.Items[i].Subjects {
				if who.Name == "e2e-carol" {
					carols = append(carols, written.Items[i].Name)
					Expect(spoke.Delete(ctx, &written.Items[i])).Should(Succeed())
				}
			}
		}
		Expect(carols).Should(HaveLen(1), out)
	})

	It("checks an Operation as its invoker: the template, the Application, the clusters", func() {
		applyFile("testdata/operations.yaml")
		operation := func(name, template string, clusters ...string) *unstructured.Unstructured {
			u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "Operation",
				"metadata": map[string]interface{}{"namespace": webNS, "name": name},
				"spec":     map[string]interface{}{"template": template, "target": map[string]interface{}{"kind": "Application", "name": "ctx"}}}}
			if len(clusters) > 0 {
				_ = unstructured.SetNestedStringSlice(u.Object, clusters, "spec", "clusters")
			}
			return u
		}
		dev := as("e2e-dev", "e2e-devs", "system:authenticated")
		viewer := as("e2e-viewer", "e2e-watch", "system:authenticated")
		devs := access.Subject{User: "e2e-dev", Groups: []string{"e2e-devs", "system:authenticated"}}
		Eventually(func() bool {
			return allowed(devs, webNS, access.VerbInvoke, "core.oam.dev", "operationtemplates", "vela-system.e2e-restart")
		}, time.Minute).Should(BeTrue(), "the roles for the new template are written and bound")
		Expect(dev.Create(ctx, operation("restart", "e2e-restart"))).Should(Succeed())
		Expect(dev.Create(ctx, operation("away", "e2e-restart", spokeName))).Should(MatchError(ContainSubstring("Application ctx is not in cluster " + spokeName + ", only in local")))

		err := dev.Create(ctx, operation("wipe", "e2e-wipe"))
		Expect(err).Should(HaveOccurred())
		missing := dev.Create(ctx, operation("wipe", "e2e-nothing"))
		Expect(missing).Should(HaveOccurred())
		Expect(err.Error()).Should(Equal(strings.ReplaceAll(missing.Error(), "e2e-nothing", "e2e-wipe")), "under a ceiling, one they may not invoke is one that does not exist")
		Expect(allowed(devs, webNS, access.VerbOperateIrreversible, "core.oam.dev", "applications", "ctx")).Should(BeFalse())

		err = dev.Create(ctx, operation("elsewhere", "e2e-restart", "e2e-nowhere"))
		Expect(err).Should(HaveOccurred())
		Expect(err.Error()).Should(ContainSubstring("may not operate on cluster e2e-nowhere"))

		err = viewer.Create(ctx, operation("look", "e2e-restart"))
		Expect(err).Should(HaveOccurred())
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "RBAC refuses a viewer before admission: %v", err)

		By("the workflow controls' account writes an Application's status in a project that may use them, and nothing else")
		controls := access.Subject{User: access.ServiceAccountUser("vela-system", "vela-workflow-controls"),
			Groups: []string{"system:serviceaccounts", "system:serviceaccounts:vela-system", "system:authenticated"}}
		Expect(hub.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "vela-workflow-controls"}, &corev1.ServiceAccount{})).Should(Succeed())
		Eventually(func() bool { return allowed(controls, webNS, "patch", "core.oam.dev", "applications/status", "ctx") }, time.Minute).Should(BeTrue())
		Expect(allowed(controls, webNS, "patch", "core.oam.dev", "applications", "ctx")).Should(BeFalse())
		Expect(allowed(controls, webNS, "get", "", "configmaps", "")).Should(BeFalse())
		Expect(allowed(controls, webNS, "get", "", "secrets", "")).Should(BeFalse())
		Expect(allowed(controls, "default", "patch", "core.oam.dev", "applications/status", "ctx")).Should(BeFalse(), "no project's namespace")

		By("a hand-written AccessRole gets its role's operations")
		Expect(hub.Create(ctx, &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "careful"},
			Spec: accessv1alpha1.AccessRoleSpec{Role: "developer", AssumableBy: []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "e2e-devs"}}}})).Should(Succeed())
		careful := access.Subject{User: access.ServiceAccountUser(webNS, "vela-role-careful"),
			Groups: []string{"system:serviceaccounts", "system:serviceaccounts:e2e-web", "system:authenticated"}}
		Eventually(func() bool {
			return allowed(careful, webNS, access.VerbInvoke, "core.oam.dev", "operationtemplates", "vela-system.e2e-restart")
		}, time.Minute).Should(BeTrue())
		Eventually(func() bool { return allowed(careful, devNS, "create", "", "pods/exec", "") }, time.Minute).Should(BeTrue(), "and its destination access")
	})

	It("runs its own templates and the hub's as the project, and one naming an account as that, once the project grants it what it requires", func() {
		applyFile("testdata/operation-run.yaml")
		// Left behind, the next suite's would be an update, and its Operation might start from the revision before it.
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(hub.Delete(ctx, &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "e2e-note"}}))).Should(Succeed())
		})
		run := func(name, template string) *unstructured.Unstructured {
			u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "Operation",
				"metadata": map[string]interface{}{"namespace": webNS, "name": name}, "spec": map[string]interface{}{"template": template}}}
			Eventually(func() error { return hub.Create(ctx, u.DeepCopy()) }, time.Minute).Should(Succeed())
			return u
		}
		said := func(u *unstructured.Unstructured) func() string {
			return func() string {
				if err := hub.Get(ctx, client.ObjectKeyFromObject(u), u); err != nil {
					return err.Error()
				}
				status, _, _ := unstructured.NestedMap(u.Object, "status")
				delete(status, "template")
				raw, _ := json.Marshal(status)
				return string(raw)
			}
		}
		Eventually(said(run("own", "e2e-note")), time.Minute).Should(ContainSubstring(`"phase":"Succeeded"`))
		Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "noted-own"}, &corev1.ConfigMap{})).Should(Succeed())

		hubs := run("hubs", "e2e-hub-note")
		Eventually(said(hubs), time.Minute).Should(ContainSubstring(`"phase":"Succeeded"`), "with nothing granted for it in the project")
		as, _, _ := unstructured.NestedString(hubs.Object, "status", "resolved", "runAs")
		Expect(as).Should(Equal("system:serviceaccount:" + webNS + ":vela-project"))

		By("the project's own step held to the functions the project may call, where the hub's step made the same call")
		applyFile("testdata/touch.yaml")
		own := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "OperationTemplate",
			"metadata": map[string]interface{}{"namespace": webNS, "name": "e2e-touch"},
			"spec": map[string]interface{}{"attach": map[string]interface{}{"scope": "None"},
				"workflow": map[string]interface{}{"steps": []interface{}{map[string]interface{}{"name": "touch", "type": "e2e-touch",
					"properties": map[string]interface{}{"name": "operation-touched"}}}}}}}
		Eventually(func() error { return client.IgnoreAlreadyExists(hub.Create(ctx, own.DeepCopy())) }, time.Minute).Should(Succeed())
		Eventually(said(run("touch", "e2e-touch")), 2*time.Minute).Should(And(ContainSubstring("may not call vela/kube.#Apply"), ContainSubstring(`"phase":"Failed"`)))
		Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "operation-touched"}, &corev1.ConfigMap{}))).Should(BeTrue())

		admin := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "Operation",
			"metadata": map[string]interface{}{"namespace": webNS, "name": "admins"}, "spec": map[string]interface{}{"template": "e2e-hub-admin-note"}}}
		Eventually(func() error { return hub.Create(ctx, admin.DeepCopy()) }, time.Minute).
			Should(MatchError(ContainSubstring("runs as system:serviceaccount:vela-system:note-admin, which may not in " + webNS + ": get configmaps, create configmaps, patch configmaps")))
		Expect(hub.Create(ctx, &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "note-admin"},
			Rules: []rbacv1.PolicyRule{{APIGroups: []string{""}, Resources: []string{"configmaps"}, Verbs: []string{"get", "create", "patch"}}}})).Should(Succeed())
		Expect(hub.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "note-admin"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "note-admin"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "vela-system", Name: "note-admin"}}})).Should(Succeed())
		admins := run("admins", "e2e-hub-admin-note")
		Eventually(said(admins), time.Minute).Should(ContainSubstring(`"phase":"Succeeded"`))
		as, _, _ = unstructured.NestedString(admins.Object, "status", "resolved", "runAs")
		Expect(as).Should(Equal("system:serviceaccount:vela-system:note-admin"))
	})

	It("neither writes nor runs a project's own templates once its Tenant takes them away, and still runs the hub's", func() {
		applyFile("testdata/operation-run.yaml")
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(hub.Delete(ctx, &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "e2e-note"}}))).Should(Succeed())
		})
		template := func(name, condition string) *unstructured.Unstructured {
			step := map[string]interface{}{"name": "note", "type": "e2e-note"}
			if condition != "" {
				step["if"] = condition
			}
			return &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "OperationTemplate",
				"metadata": map[string]interface{}{"namespace": webNS, "name": name},
				"spec": map[string]interface{}{"attach": map[string]interface{}{"scope": "None"},
					"workflow": map[string]interface{}{"steps": []interface{}{step}}}}}
		}
		operation := func(name, template string) *unstructured.Unstructured {
			return &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "Operation",
				"metadata": map[string]interface{}{"namespace": webNS, "name": name}, "spec": map[string]interface{}{"template": template}}}
		}
		phase := func(name string) func() string {
			return func() string {
				op := &v2alpha1.Operation{}
				if err := hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, op); err != nil {
					return err.Error()
				}
				return string(op.Status.Phase)
			}
		}
		allow := func(kinds ...v1alpha1.LocalDefinitionKind) {
			Eventually(func() error {
				t := &v1alpha1.Tenant{}
				if err := hub.Get(ctx, client.ObjectKey{Name: "e2e-pay"}, t); err != nil {
					return err
				}
				t.Spec.LocalDefinitions = kinds
				return hub.Update(ctx, t)
			}, time.Minute).Should(Succeed())
		}
		// refused creates until the change to the Tenant is seen, and removes what was let in before it.
		refused := func(obj *unstructured.Unstructured) func() error {
			return func() error {
				err := hub.Create(ctx, obj.DeepCopy())
				if err == nil {
					_ = hub.Delete(ctx, obj.DeepCopy())
				}
				return err
			}
		}

		By("a condition naming no step is refused when the template is written")
		Expect(hub.Create(ctx, template("e2e-typo", "status.nosuch.failed"))).Should(MatchError(ContainSubstring("nosuch")))
		Expect(hub.Create(ctx, template("e2e-late", ""))).Should(Succeed())
		Expect(hub.Delete(ctx, template("e2e-late", ""))).Should(Succeed())

		allow("workflowstep")
		DeferCleanup(func() { allow("workflowstep", oamoperation.DefinitionKind) })
		Eventually(refused(template("e2e-late", "")), time.Minute).Should(MatchError(ContainSubstring("may not author operation definitions")), "whoever writes it")
		Eventually(refused(operation("taken", "e2e-note")), time.Minute).Should(MatchError(ContainSubstring("so its own e2e-note is not used")))
		Expect(hub.Create(ctx, operation("hubs-still", "e2e-hub-note"))).Should(Succeed())
		Eventually(phase("hubs-still"), time.Minute).Should(Equal("Succeeded"))

		allow("workflowstep", oamoperation.DefinitionKind)
		Eventually(func() error { return hub.Create(ctx, operation("given-back", "e2e-note")) }, time.Minute).Should(Succeed())
		Eventually(phase("given-back"), time.Minute).Should(Equal("Succeeded"))
	})

	It("runs an Operation in each cluster its target is in, and again in the one where it failed", func() {
		applyFile("testdata/operation-clusters.yaml")
		DeferCleanup(func() {
			for _, obj := range readFile("testdata/operation-clusters.yaml") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
			}
		})
		Expect(hub.Create(ctx, app(webNS, "ledger", "e2e-db", named("environment", "default")))).Should(Succeed())
		clusters := map[string]client.Client{"local": hub, spokeName: spoke}
		uid := map[string]string{}
		for name, c := range clusters {
			cm := &corev1.ConfigMap{}
			Eventually(func() error { return c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "ledger"}, cm) }, 2*time.Minute).Should(Succeed(), name)
			uid[name] = string(cm.UID)
		}
		Expect(uid["local"]).ShouldNot(Equal(uid[spokeName]))

		dev := as("e2e-dev", "e2e-devs", "system:authenticated")
		run := func(name, template string) *v2alpha1.Operation {
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Spec: v2alpha1.OperationSpec{Template: template,
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "ledger", Name: "ledger"}}}
			Eventually(func() error { return dev.Create(ctx, op) }, time.Minute).Should(Succeed())
			return op
		}
		over := func(op *v2alpha1.Operation, phase v2alpha1.OperationPhase) {
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
				raw, _ := json.Marshal(op.Status.Workflows)
				g.Expect(op.Status.Phase).Should(Equal(phase), "%s %s", op.Status.Message, raw)
			}, 2*time.Minute).Should(Succeed())
		}
		backedUp := func(name string) map[string]string {
			cm := &corev1.ConfigMap{}
			if err := clusters[name].Get(ctx, client.ObjectKey{Namespace: webNS, Name: "backup-ledger"}, cm); err != nil {
				return map[string]string{"error": string(apierrors.ReasonForError(err))}
			}
			return cm.Data
		}
		// recorded is what the Application says of its backups, which the project's own account may not write.
		recorded := func() map[string]string {
			a, out := &v1beta1.Application{}, map[string]string{}
			Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "ledger"}, a)).Should(Succeed())
			for _, e := range a.Status.OperationStatus {
				out[e.Component+" in "+e.Cluster] = e.Operation + " " + string(e.Values.Raw)
			}
			return out
		}
		backupOf := func(name string) string { return `backup {"lastBackup":{"by":"backup","of":"` + uid[name] + `"}}` }

		hold := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "hold-backup"}}
		Expect(spoke.Create(ctx, hold)).Should(Succeed())
		op := run("backup", "e2e-backup")
		Expect(op.Spec.Clusters).Should(Equal([]string{"local", spokeName}), "KubeVela says where it runs")
		over(op, v2alpha1.OperationPhaseFailed)
		Expect(op.Status.Message).Should(Equal("failed in "+spokeName+"; succeeded in local"), func() string { raw, _ := json.Marshal(op.Status.Workflows); return string(raw) })
		Expect(op.Status.Resolved.RunAs).Should(Equal("system:serviceaccount:" + webNS + ":vela-project"))
		Expect(backedUp("local")).Should(Equal(map[string]string{"of": uid["local"], "cluster": "local"}))
		Expect(backedUp(spokeName)).Should(HaveKeyWithValue("error", "NotFound"))
		Expect(recorded()).Should(Equal(map[string]string{"ledger in local": backupOf("local")}))

		By("a restart of the one that failed")
		Expect(spoke.Delete(ctx, hold)).Should(Succeed())
		ranLocal := op.Status.Workflows[0].DeepCopy()
		Expect(veloperation.Ask(ctx, dev, op.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart})).
			Should(MatchError(ContainSubstring("it has Succeeded in local")))
		Expect(veloperation.Ask(ctx, dev, op.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: spokeName})).Should(Succeed())
		over(op, v2alpha1.OperationPhaseSucceeded)
		Expect(backedUp(spokeName)).Should(Equal(map[string]string{"of": uid[spokeName], "cluster": spokeName}), "of the component in that cluster")
		Expect(op.Status.Workflows[0]).Should(Equal(*ranLocal))
		Expect(recorded()).Should(Equal(map[string]string{"ledger in local": backupOf("local"), "ledger in " + spokeName: backupOf(spokeName)}))

		By("a template that runs in some clusters only")
		eu := run("backup-eu", "e2e-backup-eu")
		Expect(eu.Spec.Clusters).Should(Equal([]string{spokeName}))
		over(eu, v2alpha1.OperationPhaseSucceeded)
		eu = &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "backup-hub"}, Spec: *eu.Spec.DeepCopy()}
		eu.Spec.Invoker, eu.Spec.Clusters = nil, []string{"local"}
		Expect(dev.Create(ctx, eu)).Should(MatchError(ContainSubstring("does not run in cluster local: its clusterSelector is region=eu")))

		By("one that starts others, which its invoker need not be granted")
		applyFile("testdata/operation-dispatch.yaml")
		DeferCleanup(func() {
			for _, obj := range readFile("testdata/operation-dispatch.yaml") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
			}
		})
		devs := access.Subject{User: "e2e-dev", Groups: []string{"e2e-devs", "system:authenticated"}}
		for _, name := range []string{"e2e-backup-all", "e2e-backup-careful", "e2e-backup-spoke", "e2e-backup-nowhere"} {
			Eventually(func() bool {
				return allowed(devs, webNS, access.VerbInvoke, "core.oam.dev", "operationtemplates", "vela-system."+name)
			}, time.Minute).Should(BeTrue(), name)
		}
		for _, name := range []string{"e2e-backup-part", "e2e-backup-guarded"} {
			Expect(allowed(devs, webNS, access.VerbInvoke, "core.oam.dev", "operationtemplates", "vela-system."+name)).Should(BeFalse(), name)
		}
		whole := func(name, template string, clusters ...string) *v2alpha1.Operation {
			return &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Spec: v2alpha1.OperationSpec{Template: template, Clusters: clusters,
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "ledger"}}}
		}
		forget := func() {
			for name, c := range clusters {
				Expect(client.IgnoreNotFound(c.Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "backup-ledger"}}))).Should(Succeed(), name)
			}
		}
		forget()
		all := whole("all", "e2e-backup-all")
		Expect(dev.Create(ctx, all)).Should(Succeed())
		over(all, v2alpha1.OperationPhaseSucceeded)
		for name := range clusters {
			Expect(backedUp(name)).Should(Equal(map[string]string{"of": uid[name], "cluster": name}))
			child := &v2alpha1.Operation{}
			Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "all-each-ledger-" + name}, child)).Should(Succeed())
			Expect(child.Spec.Clusters).Should(Equal([]string{name}))
			Expect(child.Spec.Invoker.User).Should(Equal("e2e-dev"))
			Expect(child.Status.Resolved.RunAs).Should(Equal(all.Status.Resolved.RunAs))
		}

		By("in a cluster its step names, if the invoker may operate on it")
		forget()
		away := whole("away-from-here", "e2e-backup-spoke", "local")
		Expect(dev.Create(ctx, away)).Should(Succeed())
		over(away, v2alpha1.OperationPhaseSucceeded)
		Expect(backedUp(spokeName)).Should(Equal(map[string]string{"of": uid[spokeName], "cluster": spokeName}))
		Expect(backedUp("local")).Should(HaveKeyWithValue("error", "NotFound"))
		Expect(away.Status.Workflows[0].Children[0].Name).Should(Equal("away-from-here-each-ledger-" + spokeName + "-from-local"))
		Expect(dev.Create(ctx, whole("nowhere", "e2e-backup-nowhere", "local"))).
			Should(MatchError(ContainSubstring("its step each runs in cluster e2e-nowhere, and e2e-dev may not operate on it for " + webNS)))

		By("but for one that takes a grant of its own, which is asked before anything starts")
		Expect(dev.Create(ctx, whole("careful", "e2e-backup-careful"))).
			Should(MatchError(ContainSubstring("it dispatches OperationTemplate vela-system/e2e-backup-guarded, which takes a grant of its own")))
	})

	It("has an Application leave all of its components alone in each cluster while an Operation on it goes on", func() {
		applyFile("testdata/operation-pause.yaml")
		DeferCleanup(func() {
			for _, obj := range readFile("testdata/operation-pause.yaml") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
			}
		})
		clusters := map[string]client.Client{"local": hub, spokeName: spoke}
		ledger := app(webNS, "ledger-paused", "e2e-mode", named("environment", "default"))
		ledger.Spec.Components = []common.ApplicationComponent{{Name: "ledger-web", Type: "e2e-mode"}, {Name: "ledger-worker", Type: "e2e-mode"}}
		Eventually(func() error { return hub.Create(ctx, ledger) }, time.Minute, time.Second).Should(Succeed(), "once the project may use the new type")
		DeferCleanup(func() { Expect(client.IgnoreNotFound(hub.Delete(ctx, ledger))).Should(Succeed()) })
		modes := func() map[string]string {
			out := map[string]string{}
			for name, c := range clusters {
				for _, comp := range ledger.Spec.Components {
					cm := &corev1.ConfigMap{}
					if err := c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: comp.Name}, cm); err != nil {
						out[comp.Name+" in "+name] = err.Error()
						continue
					}
					out[comp.Name+" in "+name] = cm.Data["mode"]
				}
			}
			return out
		}
		everywhere := func(mode string) map[string]string {
			out := map[string]string{}
			for name := range clusters {
				out["ledger-web in "+name], out["ledger-worker in "+name] = mode, mode
			}
			return out
		}
		look := func() {
			at := []byte(`{"metadata":{"annotations":{"e2e.oam.dev/look":"` + strconv.FormatInt(time.Now().UnixNano(), 10) + `"}}}`)
			Expect(hub.Patch(ctx, ledger.DeepCopy(), client.RawPatch(types.MergePatchType, at))).Should(Succeed())
		}
		paused := func(g Gomega) string {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(ledger), ledger)).Should(Succeed())
			return ledger.Status.GetCondition(oamoperation.ConditionTargetPaused).Message
		}
		Eventually(modes, 2*time.Minute, time.Second).Should(Equal(everywhere("normal")))

		By("a change by hand being put back in both, with nothing running")
		for _, c := range clusters {
			cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "ledger-web"}}
			Expect(c.Patch(ctx, cm, client.RawPatch(types.MergePatchType, []byte(`{"data":{"mode":"by hand"}}`)))).Should(Succeed())
		}
		look()
		Eventually(modes, time.Minute, time.Second).Should(Equal(everywhere("normal")))
		// A correction already on its way may still land on an Operation's first step.
		Consistently(modes, 5*time.Second, time.Second).Should(Equal(everywhere("normal")))

		By("an Operation on the Application that changes both components")
		dev := as("e2e-dev", "e2e-devs", "system:authenticated")
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "restore"}, Spec: v2alpha1.OperationSpec{Template: "e2e-restore",
			Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "ledger-paused"}}}
		Eventually(func() error { return dev.Create(ctx, op) }, time.Minute).Should(Succeed())
		phase := func(want v2alpha1.OperationPhase) {
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
				raw, _ := json.Marshal(op.Status.Workflows)
				g.Expect(op.Status.Phase).Should(Equal(want), "%s %s", op.Status.Message, raw)
			}, 2*time.Minute).Should(Succeed())
		}
		Eventually(modes, time.Minute, time.Second).Should(Equal(everywhere("stopped")))
		phase(v2alpha1.OperationPhaseSuspended)
		for range 3 {
			look()
			Consistently(modes, 3*time.Second, 500*time.Millisecond).Should(Equal(everywhere("stopped")))
		}
		Eventually(paused, time.Minute, time.Second).Should(And(ContainSubstring("the Application"), ContainSubstring("Operation restore")))

		By("both put back once it is over")
		Expect(veloperation.Ask(ctx, dev, op.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionResume})).Should(Succeed())
		phase(v2alpha1.OperationPhaseSucceeded)
		Eventually(modes, time.Minute, time.Second).Should(Equal(everywhere("normal")))
		Eventually(paused, time.Minute, time.Second).Should(BeEmpty())
	})

	It("runs an Operation on a component as an override policy has it in each cluster", func() {
		applyFile("testdata/operation-overrides.yaml")
		DeferCleanup(func() {
			for _, obj := range readFile("testdata/operation-overrides.yaml") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
			}
		})
		raw := func(v interface{}) *runtime.RawExtension {
			b, err := json.Marshal(v)
			Expect(err).Should(Succeed())
			return &runtime.RawExtension{Raw: b}
		}
		in := func(cluster string) v1beta1.AppPolicy {
			return v1beta1.AppPolicy{Name: "in-" + cluster, Type: "topology", Properties: raw(map[string]interface{}{"environment": "default", "clusters": []string{cluster}})}
		}
		deploy := func(name string, policies ...string) workflowv1alpha1.WorkflowStep {
			return workflowv1alpha1.WorkflowStep{WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{Name: name, Type: "deploy", Properties: raw(map[string]interface{}{"policies": policies})}}
		}
		till := app(webNS, "till", "e2e-echo", in("local"), in(spokeName), v1beta1.AppPolicy{Name: "larger", Type: "override",
			Properties: raw(map[string]interface{}{"components": []map[string]interface{}{{"name": "till", "properties": map[string]string{"value": "large"}}}})})
		till.Spec.Components[0].Properties = raw(map[string]string{"value": "small"})
		till.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{deploy("hub", "in-local"), deploy("spoke", "in-"+spokeName, "larger")}}
		Expect(hub.Create(ctx, till)).Should(Succeed())
		DeferCleanup(func() { Expect(client.IgnoreNotFound(hub.Delete(ctx, till))).Should(Succeed()) })
		clusters := map[string]client.Client{"local": hub, spokeName: spoke}
		for name, c := range clusters {
			Eventually(func() error { return c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "till"}, &corev1.ConfigMap{}) }, 2*time.Minute).Should(Succeed(), name)
		}

		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "look"}, Spec: v2alpha1.OperationSpec{Template: "e2e-look",
			Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "till", Name: "till"}}}
		Eventually(func() error { return as("e2e-dev", "e2e-devs", "system:authenticated").Create(ctx, op) }, time.Minute).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
			ws, _ := json.Marshal(op.Status.Workflows)
			g.Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded), "%s %s", op.Status.Message, ws)
		}, 2*time.Minute).Should(Succeed())
		for name, size := range map[string]string{"local": "small", spokeName: "large"} {
			cm := &corev1.ConfigMap{}
			Expect(clusters[name].Get(ctx, client.ObjectKey{Namespace: webNS, Name: "look-till"}, cm)).Should(Succeed())
			Expect(cm.Data).Should(Equal(map[string]string{"params": size, "live": size}), name)
		}
	})

	It("lets in who a component names, to run a loop, look into its passes and restart one", func() {
		for _, f := range []string{"testdata/operation-clusters.yaml", "testdata/operation-dispatch.yaml", "testdata/operation-loop.yaml"} {
			DeferCleanup(func() {
				for _, obj := range readFile(f) {
					Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
				}
			})
			applyFile(f)
		}
		clusters := map[string]client.Client{"local": hub, spokeName: spoke}
		Expect(hub.Create(ctx, app(webNS, "stock", "e2e-db", named("environment", "default")))).Should(Succeed())
		for name, c := range clusters {
			Eventually(func() error {
				return c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "stock"}, &corev1.ConfigMap{})
			}, 2*time.Minute).Should(Succeed(), name)
		}
		pager := as("e2e-pat", "e2e-pagers", "system:authenticated")
		pagers := access.Subject{User: "e2e-pat", Groups: []string{"e2e-pagers", "system:authenticated"}}
		Eventually(func() bool {
			return allowed(pagers, webNS, access.VerbInvoke, "core.oam.dev", "operationtemplates", "vela-system.e2e-copy-each")
		}, time.Minute).Should(BeTrue(), "the component's Role is there")
		authors := access.Subject{User: "e2e-ann", Groups: []string{"e2e-authors", "system:authenticated"}}
		Expect(allowed(authors, "vela-system", "use", "", "serviceaccounts", "e2e-copier")).Should(BeTrue())
		Expect(allowed(authors, "vela-system", "get", "", "serviceaccounts", "e2e-copier")).Should(BeFalse())

		over := func(op *v2alpha1.Operation, phase v2alpha1.OperationPhase) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
				raw, _ := json.Marshal(op.Status.Workflows)
				g.Expect(op.Status.Phase).Should(Equal(phase), "%s %s", op.Status.Message, raw)
			}, 3*time.Minute).Should(Succeed())
		}
		on := func(name, template, target string) *v2alpha1.Operation {
			return &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Spec: v2alpha1.OperationSpec{Template: template,
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: target}}}
		}
		run := func(name, template string) *v2alpha1.Operation {
			GinkgoHelper()
			op := on(name, template, "stock")
			Eventually(func() error { return pager.Create(ctx, op) }, time.Minute).Should(Succeed())
			return op
		}
		// phases are those of the steps in cluster, and of the passes of its loops.
		phases := func(op *v2alpha1.Operation, cluster string) map[string]string {
			out := map[string]string{}
			for _, ws := range op.Status.Workflows {
				if ws.Cluster != cluster {
					continue
				}
				for _, s := range ws.Steps {
					out[s.Name] = string(s.Phase)
					for _, sub := range s.SubStepsStatus {
						out[sub.Name] = string(sub.Phase)
					}
				}
			}
			return out
		}
		names := []string{"a", "b", "c", "last"}
		copies := func(c client.Client) (out []string) {
			for _, n := range names {
				if c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "copy-" + n}, &corev1.ConfigMap{}) == nil {
					out = append(out, n)
				}
			}
			return out
		}
		forget := func(c client.Client) {
			for _, n := range names {
				Expect(client.IgnoreNotFound(c.Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "copy-" + n}}))).Should(Succeed())
			}
		}

		By("what the Run form reads of a template, for those who may run it")
		cfg := rest.CopyConfig(hubConfig)
		cfg.Impersonate = rest.ImpersonationConfig{UserName: pagers.User, Groups: pagers.Groups}
		d, err := dynamic.NewForConfig(cfg)
		Expect(err).Should(Succeed())
		templates := d.Resource(schema.GroupVersionResource{Group: "vela.oam.dev", Version: "v1alpha1", Resource: "operationtemplates"}).Namespace(webNS)
		got, err := templates.Get(ctx, "vela-system.e2e-copy-each", metav1.GetOptions{})
		Expect(err).Should(Succeed())
		raw, _ := json.Marshal(got.Object["spec"])
		Expect(string(raw)).Should(And(ContainSubstring(`"startDelay":"1s"`), ContainSubstring(`"loop":true`), ContainSubstring(`"default":["a","b","c"]`), ContainSubstring("The items to copy")))
		_, err = templates.Get(ctx, "vela-system.e2e-backup-part", metav1.GetOptions{})
		Expect(apierrors.IsNotFound(err)).Should(BeTrue(), "%v", err)

		By("and nothing else")
		Expect(pager.Create(ctx, on("part", "e2e-backup-part", "stock"))).ShouldNot(Succeed())
		Expect(pager.Create(ctx, on("another", "e2e-copy-each", "ctx"))).Should(MatchError(ContainSubstring("may not operate on Application ctx")))

		By("a loop whose second pass fails on the hub")
		hold := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "hold-copy-b"}}
		Expect(hub.Create(ctx, hold)).Should(Succeed())
		op := run("copying", "e2e-copy-each")
		over(op, v2alpha1.OperationPhaseFailed)
		Expect(op.Status.Resolved.RunAs).Should(Equal("system:serviceaccount:vela-system:e2e-copier"))
		Expect(phases(op, "local")).Should(And(HaveKeyWithValue("copy-0", "succeeded"), HaveKeyWithValue("copy-1", "failed"), HaveKeyWithValue("last", "skipped")))
		Expect(copies(hub)).Should(Equal([]string{"a"}))
		Expect(copies(spoke)).Should(Equal(names), func() string { raw, _ := json.Marshal(op.Status.Workflows); return string(raw) })
		out, err := vela("op", "status", "copying", "-n", webNS, "--tree")
		Expect(err).Should(Succeed())
		Expect(out).Should(And(ContainSubstring("copy-1"), ContainSubstring("no room for b"), Not(ContainSubstring("copy-0"))))
		out, err = vela("op", "status", "copying", "-n", webNS, "--step", "copy", "--cluster", "local")
		Expect(err).Should(Succeed())
		Expect(out).Should(And(ContainSubstring("copy-0"), ContainSubstring("copy-1")))

		By("the logs of a pass, in the cluster it ran in")
		Eventually(func(g Gomega) {
			for name, says := range map[string]string{"local": "copied a in local", spokeName: "copied a in " + spokeName} {
				short, cancel := context.WithTimeout(ctx, 30*time.Second)
				out, err := velaFor(short, "op", "logs", "copying", "-n", webNS, "--cluster", name, "--step", "copy-0", "-o", "raw")
				ended := short.Err() == nil
				cancel()
				g.Expect(err).Should(Succeed())
				g.Expect(ended).Should(BeTrue(), "it ends once it has shown the logs of a step that is over")
				g.Expect(out).Should(ContainSubstring(says))
			}
		}, 2*time.Minute).Should(Succeed())

		By("the failed pass again and what comes after it, and then one that succeeded alone")
		Expect(hub.Delete(ctx, hold)).Should(Succeed())
		forget(hub)
		restart := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: "local", Step: "copy-1"}
		Expect(veloperation.Ask(ctx, pager, op.DeepCopy(), restart)).Should(Succeed())
		over(op, v2alpha1.OperationPhaseSucceeded)
		Expect(copies(hub)).Should(Equal([]string{"b", "c", "last"}))
		forget(hub)
		forget(spoke)
		restart.Step, restart.Only = "copy-0", true
		err = veloperation.Ask(ctx, pager, op.DeepCopy(), restart)
		Expect(err).Should(MatchError(ContainSubstring("needs force")))
		var refused *apierrors.StatusError
		Expect(errors.As(err, &refused)).Should(BeTrue())
		Expect(refused.ErrStatus.Details.Causes).Should(ContainElement(metav1.StatusCause{Type: oamoperation.CauseSucceeded, Field: "status.workflows[local]", Message: "it has Succeeded"}))
		restart.Force = true
		Expect(veloperation.Ask(ctx, pager, op.DeepCopy(), restart)).Should(Succeed())
		Eventually(func() []string { return copies(hub) }, time.Minute).Should(Equal([]string{"a"}))
		over(op, v2alpha1.OperationPhaseSucceeded)
		Consistently(func() []string { return copies(hub) }, 5*time.Second).Should(Equal([]string{"a"}))
		Expect(copies(spoke)).Should(BeEmpty())

		By("a loop that starts an Operation in each pass")
		rounds := run("rounds", "e2e-backup-rounds")
		over(rounds, v2alpha1.OperationPhaseSucceeded)
		for _, ws := range rounds.Status.Workflows {
			var steps []string
			for _, c := range ws.Children {
				steps = append(steps, c.Step)
			}
			Expect(steps).Should(ConsistOf("round-0", "round-1"), "a child is told by its pass")
		}
		out, err = vela("op", "status", "rounds", "-n", webNS, "--step", "round-1", "--cluster", spokeName)
		Expect(err).Should(Succeed())
		Expect(out).Should(And(ContainSubstring("rounds-round-1-stock-"+spokeName), Not(ContainSubstring("rounds-round-0"))))
	})

	It("lets a step reach another cluster if whoever runs the Operation may operate there", func() {
		DeferCleanup(func() {
			for _, obj := range readFile("testdata/operation-reach.yaml") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
			}
		})
		applyFile("testdata/operation-reach.yaml")
		Expect(hub.Create(ctx, app(webNS, "till", "e2e-db", topology("local", webNS)))).Should(Succeed())
		Eventually(func() error {
			return hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "till"}, &corev1.ConfigMap{})
		}, 2*time.Minute).Should(Succeed())

		mayOperateOn := func(clusters ...string) []rbacv1.PolicyRule {
			return []rbacv1.PolicyRule{
				{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operations"}, Verbs: []string{"create", "get"}},
				{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operationtemplates"}, ResourceNames: []string{"vela-system.e2e-reach", "vela-system.e2e-ask", "vela-system.e2e-mark", "vela-system.e2e-look", "vela-system.e2e-look-later"}, Verbs: []string{access.VerbInvoke}},
				{APIGroups: []string{"core.oam.dev"}, Resources: []string{"applications"}, ResourceNames: []string{"till"}, Verbs: []string{access.VerbOperate}},
				{APIGroups: []string{"cluster.core.oam.dev"}, Resources: []string{"virtualclusters"}, ResourceNames: clusters, Verbs: []string{access.VerbOperate}},
			}
		}
		role := &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "e2e-oncall"}, Rules: mayOperateOn("local")}
		Expect(hub.Create(ctx, role)).Should(Succeed())
		Expect(hub.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "e2e-oncall"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "e2e-oncall"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: "e2e-ann"}}})).Should(Succeed())
		ann := as("e2e-ann", "system:authenticated")
		run := func(name string, spec v2alpha1.OperationSpec) *v2alpha1.Operation {
			GinkgoHelper()
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Spec: spec}
			Eventually(func() error { return ann.Create(ctx, op) }, time.Minute).Should(Succeed())
			return op
		}
		over := func(op *v2alpha1.Operation, phase v2alpha1.OperationPhase) string {
			GinkgoHelper()
			var raw []byte
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
				raw, _ = json.Marshal(op.Status.Workflows)
				g.Expect(op.Status.Phase).Should(Equal(phase), "%s %s", op.Status.Message, raw)
			}, 4*time.Minute).Should(Succeed())
			return string(raw)
		}
		onSpoke := func(name string) map[string]string {
			cm := &corev1.ConfigMap{}
			if err := spoke.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, cm); err != nil {
				return map[string]string{"error": string(apierrors.ReasonForError(err))}
			}
			return cm.Data
		}
		reach := v2alpha1.OperationSpec{Template: "e2e-reach", Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "till", Name: "till"}}

		op := run("reach-refused", *reach.DeepCopy())
		Expect(op.Spec.Clusters).Should(Equal([]string{"local"}))
		Expect(over(op, v2alpha1.OperationPhaseFailed)).Should(ContainSubstring("e2e-ann may not operate on cluster " + spokeName + " for " + webNS))
		Expect(onSpoke("reach-refused")).Should(Equal(map[string]string{"error": "NotFound"}))

		By("before it starts, where a step of KubeVela's own names the cluster")
		mark := *reach.DeepCopy()
		mark.Template = "e2e-mark"
		Expect(ann.Create(ctx, &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "mark-refused"}, Spec: mark})).Should(
			MatchError(ContainSubstring("its step mark goes to cluster " + spokeName + ", and e2e-ann may not operate on it for " + webNS)))

		By("or at the step that asks, before it does anything")
		answer := func(name string) map[string]string {
			cm := &corev1.ConfigMap{}
			if err := hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, cm); err != nil {
				return map[string]string{"error": string(apierrors.ReasonForError(err))}
			}
			return cm.Data
		}
		no := "e2e-ann may not operate on cluster " + spokeName + " for " + webNS
		ask, asOption := *reach.DeepCopy(), *reach.DeepCopy()
		ask.Template, asOption.Template = "e2e-ask", "e2e-ask"
		asOption.Parameters = &runtime.RawExtension{Raw: []byte(`{"optional":true}`)}
		op = run("ask-refused", *ask.DeepCopy())
		Expect(over(op, v2alpha1.OperationPhaseFailed)).Should(ContainSubstring(`"message":"` + no + `","reason":"Action"`))
		Expect(answer("ask-refused")).Should(Equal(map[string]string{"error": "NotFound"}))
		over(run("ask-optional", asOption), v2alpha1.OperationPhaseSucceeded)
		Expect(answer("ask-optional")).Should(Equal(map[string]string{"allowed": "false", "reason": no}))

		By("once they are given it")
		edit(role, client.ObjectKeyFromObject(role), func() { role.Rules = mayOperateOn("local", spokeName) })
		Eventually(func() bool {
			return allowed(access.Subject{User: "e2e-ann", Groups: []string{"system:authenticated"}}, webNS, access.VerbOperate, "cluster.core.oam.dev", "virtualclusters", spokeName)
		}, time.Minute).Should(BeTrue())
		over(run("reach-allowed", *reach.DeepCopy()), v2alpha1.OperationPhaseSucceeded)
		Expect(onSpoke("reach-allowed")).Should(Equal(map[string]string{"from": "local"}))
		over(run("ask-allowed", ask), v2alpha1.OperationPhaseSucceeded)
		Expect(answer("ask-allowed")).Should(Equal(map[string]string{"allowed": "true", "reason": ""}))

		By("an Operation of no target reads in the cluster it runs in")
		Expect(spoke.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "seen"}, Data: map[string]string{"says": "hello"}})).Should(Succeed())
		over(run("look-on-spoke", v2alpha1.OperationSpec{Template: "e2e-look", Clusters: []string{spokeName}}), v2alpha1.OperationPhaseSucceeded)
		Expect(onSpoke("look-on-spoke")).Should(Equal(map[string]string{"said": "hello"}))

		By("and stops there once the role is taken away")
		op = run("look-too-late", v2alpha1.OperationSpec{Template: "e2e-look-later", Clusters: []string{spokeName}})
		edit(role, client.ObjectKeyFromObject(role), func() { role.Rules = mayOperateOn("local") })
		over(op, v2alpha1.OperationPhaseFailed)
		Expect(onSpoke("look-too-late")).Should(Equal(map[string]string{"error": "NotFound"}))
	})

	It("fails over from one cluster to another once two people approve, and back once somebody says so", func() {
		DeferCleanup(func() {
			for _, obj := range readFile("testdata/operation-failover.yaml") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
			}
		})
		applyFile("testdata/operation-failover.yaml")
		configMap := func(name string, data map[string]string) *corev1.ConfigMap {
			return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Data: data}
		}
		written := func(c client.Client, name string) map[string]string {
			cm := &corev1.ConfigMap{}
			if err := c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, cm); err != nil {
				return map[string]string{"error": string(apierrors.ReasonForError(err))}
			}
			return cm.Data
		}
		payments := app(webNS, "payments", "e2e-db", named("environment", "default"))
		payments.Labels = map[string]string{"dr.oam.dev/enabled": "true"}
		Expect(hub.Create(ctx, payments)).Should(Succeed())
		uid := map[string]string{}
		for name, c := range map[string]client.Client{"local": hub, spokeName: spoke} {
			cm := &corev1.ConfigMap{}
			Eventually(func() error { return c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "payments"}, cm) }, 2*time.Minute).Should(Succeed(), name)
			uid[name] = string(cm.UID)
		}
		routing, down := configMap("routing-payments", map[string]string{"host": "first"}), configMap("region-down", nil)
		Expect(hub.Create(ctx, routing)).Should(Succeed())
		Expect(hub.Create(ctx, down)).Should(Succeed())

		person := func(name string) client.Client { return as(name, "e2e-leads", "system:authenticated") }
		lee, ivy, jo, dev := person("e2e-lee"), person("e2e-ivy"), person("e2e-jo"), as("e2e-dev", "e2e-devs", "system:authenticated")
		leads := access.Subject{User: "e2e-ivy", Groups: []string{"e2e-leads", "system:authenticated"}}
		Eventually(func() bool {
			return allowed(leads, webNS, access.VerbInvoke, "core.oam.dev", "operationtemplates", "vela-system.e2e-failover")
		}, time.Minute).Should(BeTrue())
		Expect(hub.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "approve-failover"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "vela:operations:approve:vela-system.e2e-failover"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "e2e-leads"}}})).Should(Succeed())
		Eventually(func() bool {
			return allowed(leads, webNS, access.VerbApprove, "core.oam.dev", "operationtemplates", "vela-system.e2e-failover")
		}, time.Minute).Should(BeTrue())

		failover := func(name, from, to string) *v2alpha1.Operation {
			return &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Spec: v2alpha1.OperationSpec{
				Template: "e2e-failover", Clusters: []string{to}, Parameters: &runtime.RawExtension{Raw: []byte(`{"from":"` + from + `","to":"` + to + `"}`)},
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "payments"}}}
		}
		becomes := func(op *v2alpha1.Operation, what string, is func() bool) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
				raw, _ := json.Marshal(map[string]interface{}{"workflows": op.Status.Workflows, "approval": op.Status.Approval, "resolved": op.Status.Resolved})
				g.Expect(is()).Should(BeTrue(), "%s: %s %s %s", what, op.Status.Phase, op.Status.Message, raw)
			}, 2*time.Minute).Should(Succeed())
		}
		ask := func(who client.Client, op *v2alpha1.Operation, action v2alpha1.OperationAction) error {
			return veloperation.Ask(ctx, who, op.DeepCopy(), v2alpha1.OperationRequest{Action: action})
		}

		Expect(dev.Create(ctx, failover("not-theirs", "local", spokeName))).ShouldNot(Succeed(), "a developer runs nothing irreversible")
		Expect(lee.Create(ctx, failover("nowhere", "local", "e2e-nowhere"))).ShouldNot(Succeed())
		op := failover("failover", "local", spokeName)
		Expect(lee.Create(ctx, op)).Should(Succeed())
		held := func() bool { return op.AwaitsApproval() && op.Status.Phase == v2alpha1.OperationPhaseSuspended }
		becomes(op, "held before the promotion", held)
		Expect(op.Status.Approval.WaitingFor).Should(HaveLen(1))
		Expect(op.Status.Approval.WaitingFor[0].Step).Should(Equal("promote"), "the primary being down stops nothing")
		Expect(op.Status.Approval.Needed).Should(Equal(int32(2)))
		Expect(op.Status.Resolved.Approval.Rules).Should(Equal([]v2alpha1.OperationMatchedRule{{Rule: 0, Cluster: spokeName}}))
		Expect(written(hub, "role-payments")).Should(HaveKeyWithValue("error", "NotFound"))

		Expect(ask(lee, op, v2alpha1.OperationActionApprove)).Should(MatchError(ContainSubstring("somebody else must approve it")))
		Expect(ask(ivy, op, v2alpha1.OperationActionApprove)).Should(Succeed())
		becomes(op, "approved by one", func() bool { return held() && len(op.Status.Approval.Approvals) == 1 })
		Expect(written(spoke, "role-payments")).Should(HaveKeyWithValue("error", "NotFound"), "one is not enough")
		Expect(ask(jo, op, v2alpha1.OperationActionApprove)).Should(Succeed())

		atGate := func() bool {
			return op.Status.Phase == v2alpha1.OperationPhaseSuspended && !op.AwaitsApproval() && len(op.Status.Workflows[0].Steps) == 4
		}
		becomes(op, "waiting for the primary to recover", atGate)
		Expect(written(spoke, "role-payments")).Should(Equal(map[string]string{"role": "primary", "of": uid[spokeName]}))
		Expect(written(spoke, "route")).Should(Equal(map[string]string{"to": spokeName, "host": "first"}))

		By("the way back")
		edit(routing, client.ObjectKeyFromObject(routing), func() { routing.Data["host"] = "second" })
		Expect(hub.Delete(ctx, down)).Should(Succeed())
		Expect(ask(ivy, op, v2alpha1.OperationActionResume)).Should(Succeed())
		becomes(op, "over", op.IsTerminal)
		Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded), op.Status.Message)
		Expect(written(hub, "role-payments")).Should(Equal(map[string]string{"role": "standby", "of": uid["local"]}))
		Expect(written(spoke, "route-back")).Should(Equal(map[string]string{"to": "local", "host": "first"}), "what the run read first")
		Expect(op.Status.Workflows).Should(HaveLen(1))
		Expect(op.Status.Workflows[0].Sources).Should(HaveLen(1))
		Expect(op.Status.Workflows[0].Sources[0].ReadBySteps).Should(Equal([]string{"route", "route-back"}))

		By("the other way, where the same template asks for one")
		other := failover("other-way", spokeName, "local")
		Expect(lee.Create(ctx, other)).Should(Succeed())
		becomes(other, "held before the promotion", func() bool { return other.AwaitsApproval() })
		Expect(other.Status.Approval.Needed).Should(Equal(int32(1)))
		Expect(other.Status.Resolved.Approval.Rules).Should(BeEmpty())
		Expect(ask(lee, other, v2alpha1.OperationActionTerminate)).Should(Succeed())
		becomes(other, "over", other.IsTerminal)

		By("templates whose runs do not start at once")
		start := func(name, template string) *v2alpha1.Operation {
			GinkgoHelper()
			run := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Spec: v2alpha1.OperationSpec{Template: template,
				Clusters: []string{"local"}, Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "payments"}}}
			Eventually(func() error { return lee.Create(ctx, run) }, time.Minute).Should(Succeed())
			return run
		}
		for name, c := range map[string]struct {
			template, says string
			action         v2alpha1.OperationAction
			came           v2alpha1.OperationPhase
		}{
			"regretted":  {"e2e-delayed", "terminate it to cancel", v2alpha1.OperationActionTerminate, v2alpha1.OperationPhaseCancelled},
			"hurried":    {"e2e-delayed", "resume it to start now", v2alpha1.OperationActionResume, v2alpha1.OperationPhaseSucceeded},
			"waited-out": {"e2e-delayed-briefly", "starts at", "", v2alpha1.OperationPhaseSucceeded},
			"held-back":  {"e2e-start-suspended", "waiting to be resumed", v2alpha1.OperationActionResume, v2alpha1.OperationPhaseSucceeded},
		} {
			run := start(name, c.template)
			becomes(run, name+" waits", func() bool {
				return run.Status.Phase == v2alpha1.OperationPhaseSuspended && strings.Contains(run.Status.Message, c.says)
			})
			Expect(written(hub, name)).Should(HaveKeyWithValue("error", "NotFound"))
			if c.action != "" {
				Expect(ask(lee, run, c.action)).Should(Succeed())
			}
			becomes(run, name+" is over", run.IsTerminal)
			Expect(run.Status.Phase).Should(Equal(c.came), run.Status.Message)
			Expect(written(hub, name)["error"] == "").Should(Equal(c.came == v2alpha1.OperationPhaseSucceeded), name)
		}
	})

	It("migrates a component to another crate, a cluster at a time, with its data", func() {
		const from, to = "e2e-aws/v1/bucket", "e2e-gcp/v1/bucket"
		files := app(webNS, "files", from)
		files.Spec.Policies = []v1beta1.AppPolicy{topology("local", webNS), topology(spokeName, webNS)}
		files.Spec.Policies[0].Name, files.Spec.Policies[1].Name = "first", "then"
		deploy := func(where string) workflowv1alpha1.WorkflowStep {
			return workflowv1alpha1.WorkflowStep{WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{Name: where, Type: "deploy",
				Properties: &runtime.RawExtension{Raw: []byte(`{"policies":["` + where + `"]}`)}}}
		}
		gate := workflowv1alpha1.WorkflowStep{WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{Name: "gate", Type: "suspend"}}
		files.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{deploy("first"), gate, deploy("then")}}
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(hub.Delete(ctx, files))).Should(Succeed())
			Eventually(func() bool { return apierrors.IsNotFound(hub.Get(ctx, client.ObjectKeyFromObject(files), files)) }, 2*time.Minute).Should(BeTrue())
			for _, obj := range readFile("testdata/operation-migration.yaml") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
			}
		})
		applyFile("testdata/operation-migration.yaml")

		dev := as("e2e-dev", "e2e-devs", "system:authenticated")
		jo := as("e2e-jo", "e2e-leads", "system:authenticated")
		approvers := []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "e2e-leads"}, {Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "e2e-devs"}}
		Expect(hub.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "approve-migration"}, Subjects: approvers,
			RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "vela:operations:approve:vela-system.e2e-aws-to-gcp"}})).Should(Succeed())
		Eventually(func() bool {
			return allowed(access.Subject{User: "e2e-jo", Groups: []string{"e2e-leads", "system:authenticated"}}, webNS, access.VerbApprove, "core.oam.dev", "operationtemplates", "vela-system.e2e-aws-to-gcp")
		}, time.Minute).Should(BeTrue())

		read := func(c client.Client, name string) *corev1.ConfigMap {
			cm := &corev1.ConfigMap{}
			if err := c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, cm); err != nil {
				Expect(apierrors.IsNotFound(err)).Should(BeTrue(), "%s: %v", name, err)
				return nil
			}
			return cm
		}
		// migrations are the latest one in each cluster.
		migrations := func() map[string]*v2alpha1.Operation {
			list := &v2alpha1.OperationList{}
			Expect(hub.List(ctx, list, client.InNamespace(webNS))).Should(Succeed())
			out := map[string]*v2alpha1.Operation{}
			for i := range list.Items {
				if op := &list.Items[i]; op.Spec.Migration != nil {
					Expect(op.Spec.Clusters).Should(HaveLen(1))
					if last := out[op.Spec.Clusters[0]]; last == nil || last.CreationTimestamp.Before(&op.CreationTimestamp) {
						out[op.Spec.Clusters[0]] = op
					}
				}
			}
			return out
		}
		becomes := func(what string, is func(g Gomega)) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(files), files)).Should(Succeed())
				raw, _ := json.Marshal(files.Status.Services)
				ops := ""
				for c, op := range migrations() {
					steps, _ := json.Marshal(op.Status.Workflows)
					ops += fmt.Sprintf("\n%s: %s %s %s", c, op.Status.Phase, op.Status.Message, steps)
				}
				_, _ = fmt.Fprintf(GinkgoWriter, "%s: %s %s%s\n", what, files.Status.Phase, raw, ops)
				is(g)
			}, 2*time.Minute, time.Second).Should(Succeed(), what)
		}
		phase := func(want common.ApplicationPhase) func(Gomega) {
			return func(g Gomega) { g.Expect(files.Status.Phase).Should(Equal(want)) }
		}
		pass := func() {
			GinkgoHelper()
			Eventually(func() error {
				if err := hub.Get(ctx, client.ObjectKeyFromObject(files), files); err != nil {
					return err
				}
				return veloperation.ResumeWorkflow(ctx, hub, files, "")
			}, time.Minute).Should(Succeed())
		}
		orders := func(c client.Client, n string) {
			GinkgoHelper()
			cm := read(c, "files-aws")
			Expect(cm).ShouldNot(BeNil())
			cm.Data["orders"] = n
			Expect(c.Update(ctx, cm)).Should(Succeed())
		}
		ask := func(who client.Client, op *v2alpha1.Operation, request v2alpha1.OperationRequest) error {
			return veloperation.Ask(ctx, who, op.DeepCopy(), request)
		}
		approve, restart := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionApprove}, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart}
		state := func(cluster string) (common.ComponentMigrationState, string) {
			for _, svc := range files.Status.Services {
				if svc.Migration != nil && (svc.Cluster == cluster || svc.Cluster == "" && cluster == "local") {
					return svc.Migration.State, svc.Migration.Operation
				}
			}
			return "", ""
		}
		// changes is dev giving the component typ.
		changes := func(typ string) {
			GinkgoHelper()
			Eventually(func() error {
				if err := dev.Get(ctx, client.ObjectKeyFromObject(files), files); err != nil {
					return err
				}
				files.Spec.Components[0].Type = typ
				return dev.Update(ctx, files)
			}, time.Minute).Should(Succeed())
		}

		Eventually(func() error { return dev.Create(ctx, files) }, time.Minute).Should(Succeed(), "once the webhook knows the crates")
		becomes("waiting at the gate", phase(common.ApplicationWorkflowSuspending))
		pass()
		becomes("in both clusters", phase(common.ApplicationRunning))
		orders(hub, "41")
		orders(spoke, "7")
		index := map[string]types.UID{"local": read(hub, "files-index").UID, spokeName: read(spoke, "files-index").UID}

		By("a failure before the new type is applied")
		Expect(hub.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "export-down"}})).Should(Succeed())
		changes(to)
		becomes("failed at the export", func(g Gomega) {
			now, name := state("local")
			g.Expect(now).Should(Equal(common.ComponentMigrationFailed))
			g.Expect(name).Should(Equal(migrations()["local"].Name))
		})
		Expect(migrations()).Should(HaveLen(1), "the spoke's turn has not come")
		op := migrations()["local"]
		Expect(op.Spec.Migration.From).Should(Equal(from))
		Expect(op.Spec.Migration.ChangedBy).Should(Equal("e2e-dev"))
		Expect(read(hub, "files-aws").Data).Should(HaveKeyWithValue("orders", "41"))
		Expect(read(hub, "files-gcp")).Should(BeNil())

		By("going back, and changing it again")
		changes(from)
		becomes("back in the hub", phase(common.ApplicationWorkflowSuspending))
		pass()
		becomes("back in both", phase(common.ApplicationRunning))
		Expect(read(hub, "files-aws").Data).Should(HaveKeyWithValue("orders", "41"))
		Expect(hub.Delete(ctx, read(hub, "export-down"))).Should(Succeed())
		Expect(hub.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "import-down"}})).Should(Succeed())
		changes(to)
		becomes("held before the import", func(g Gomega) {
			g.Expect(migrations()).Should(HaveKey("local"))
			op = migrations()["local"]
			g.Expect(op.AwaitsApproval()).Should(BeTrue())
			now, _ := state("local")
			g.Expect(now).Should(Equal(common.ComponentMigrating))
		})
		Expect(read(hub, "files-gcp")).ShouldNot(BeNil())
		Expect(read(hub, "files-aws")).ShouldNot(BeNil(), "the old type's is there until it is all done")
		Expect(read(hub, "files-endpoint").Data).Should(HaveKeyWithValue("host", "gcp"))
		Expect(read(hub, "files-index").Data).Should(HaveKeyWithValue("of", "gcp"))
		Expect(read(hub, "files-index").UID).Should(Equal(index["local"]), "updated in place")

		By("whoever changed the type does not approve it")
		Expect(ask(dev, op, approve)).Should(MatchError(ContainSubstring("migrates the component whose type was changed by e2e-dev, so somebody else must approve it")))
		Expect(ask(jo, op, approve)).Should(Succeed())
		becomes("failed at the import", func(g Gomega) {
			now, _ := state("local")
			g.Expect(now).Should(Equal(common.ComponentMigrationFailed))
		})
		Expect(read(hub, "files-aws").Data).Should(HaveKeyWithValue("orders", "41"), "there is still something to import")

		By("a restart from the step that failed, by whoever may operate the Application")
		Expect(hub.Delete(ctx, read(hub, "import-down"))).Should(Succeed())
		again := restart
		again.Step = "import"
		Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
		Expect(ask(dev, op, again)).Should(Succeed())
		becomes("held again", func(g Gomega) {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
			g.Expect(op.AwaitsApproval()).Should(BeTrue())
		})
		Expect(ask(jo, op, approve)).Should(Succeed())
		becomes("done in the hub, and at the gate", phase(common.ApplicationWorkflowSuspending))
		Expect(read(hub, "files-gcp").Data).Should(Equal(map[string]string{"location": "europe-west1", "orders": "41", "from": from}))
		Expect(read(spoke, "files-gcp")).Should(BeNil())
		Expect(read(spoke, "files-aws").Data).Should(HaveKeyWithValue("orders", "7"))
		Expect(migrations()).ShouldNot(HaveKey(spokeName))

		By("the spoke, once the rollout gets there, where nobody is asked")
		pass()
		becomes("done", phase(common.ApplicationRunning))
		Expect(migrations()).Should(HaveKey(spokeName))
		Expect(migrations()[spokeName].Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded))
		Expect(migrations()[spokeName].Status.Approval).Should(BeNil())
		for name, c := range map[string]client.Client{"41": hub, "7": spoke} {
			Eventually(func() *corev1.ConfigMap { return read(c, "files-aws") }, time.Minute).Should(BeNil(), "the old type's is collected")
			Expect(read(c, "files-gcp").Data).Should(HaveKeyWithValue("orders", name))
			Expect(read(c, "files-endpoint").Data).Should(HaveKeyWithValue("host", "gcp"))
		}
		Expect(read(spoke, "files-index").UID).Should(Equal(index[spokeName]))
		for _, svc := range files.Status.Services {
			Expect(svc.Healthy).Should(BeTrue())
			Expect(svc.Migration).Should(BeNil())
		}

		By("one that fails, which only somebody given skip goes on without")
		loose := app(webNS, "loose", from)
		loose.Spec.Policies = []v1beta1.AppPolicy{topology("local", webNS)}
		DeferCleanup(func() { Expect(client.IgnoreNotFound(hub.Delete(ctx, loose))).Should(Succeed()) })
		Eventually(func() error { return dev.Create(ctx, loose) }, time.Minute).Should(Succeed())
		runs := func(want common.ApplicationPhase) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(loose), loose)).Should(Succeed())
				g.Expect(loose.Status.Phase).Should(Equal(want))
			}, 2*time.Minute, time.Second).Should(Succeed())
		}
		runs(common.ApplicationRunning)
		Expect(hub.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "export-down"}})).Should(Succeed())
		Eventually(func() error {
			if err := dev.Get(ctx, client.ObjectKeyFromObject(loose), loose); err != nil {
				return err
			}
			loose.Spec.Components[0].Type = to
			return dev.Update(ctx, loose)
		}, time.Minute).Should(Succeed())
		op = nil
		Eventually(func(g Gomega) {
			list := &v2alpha1.OperationList{}
			g.Expect(hub.List(ctx, list, client.InNamespace(webNS))).Should(Succeed())
			for i := range list.Items {
				if list.Items[i].Spec.Target != nil && list.Items[i].Spec.Target.Application == "loose" {
					op = &list.Items[i]
				}
			}
			g.Expect(op).ShouldNot(BeNil())
			g.Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseFailed))
		}, 2*time.Minute, time.Second).Should(Succeed())
		skip := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionSkip}
		for _, who := range []client.Client{dev, jo} {
			Expect(ask(who, op, skip)).Should(MatchError(ContainSubstring("may not skip")))
		}
		Expect(read(hub, "loose-gcp")).Should(BeNil())
		// The new type cannot be applied over it. The export removes it, so whoever goes on without the export does.
		Expect(hub.Delete(ctx, read(hub, "loose-endpoint"))).Should(Succeed())
		Expect(ask(hub, op, skip)).Should(Succeed())
		runs(common.ApplicationRunning)
		Expect(read(hub, "loose-gcp")).ShouldNot(BeNil())
		Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
		Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseFailed))
		Expect(op.Status.Skipped.By).ShouldNot(BeEmpty())
	})

	It("has a Tenant that is removed wait for its Operation, which keeps its data", func() {
		const ns = "e2e-leaving-api"
		leaving := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "e2e-leaving"}, Spec: v1alpha1.TenantSpec{DeletionPolicy: v1alpha1.DeletionPolicyDelete}}
		leaving.Spec.Attributes = map[string]string{"tier": "gold"}
		api := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: access.TenantNamespace("e2e-leaving"), Name: "api"},
			Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: rbacv1.Subject{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "e2e-devs"}, Role: v1alpha1.ProjectRoleDeveloper}}}}
		down := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "archive-down"}}
		written := func(name string) map[string]string {
			cm := &corev1.ConfigMap{}
			Expect(client.IgnoreNotFound(hub.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: name}, cm))).Should(Succeed())
			return cm.Data
		}
		DeferCleanup(func() {
			removeHooks()
			Expect(client.IgnoreNotFound(hub.Delete(ctx, leaving))).Should(Succeed())
			Expect(client.IgnoreNotFound(hub.Delete(ctx, down))).Should(Succeed())
			for _, name := range []string{"e2e-archive-api", "e2e-archive-told"} {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}))).Should(Succeed())
			}
		})
		applyFile("testdata/operation-removal.yaml")
		Expect(hub.Create(ctx, leaving)).Should(Succeed())
		Eventually(func() error { return client.IgnoreAlreadyExists(hub.Create(ctx, api)) }, time.Minute).Should(Succeed())
		orders := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "orders"}, Data: map[string]string{"count": "42"}}
		Eventually(func() error { return client.IgnoreAlreadyExists(hub.Create(ctx, orders)) }, time.Minute).Should(Succeed())
		dev := access.Subject{User: "e2e-dev", Groups: []string{"e2e-devs", "system:authenticated"}}
		Eventually(func() bool { return allowed(dev, ns, "create", "core.oam.dev", "applications", "") }, time.Minute).Should(BeTrue())

		By("holding it when the Operation fails")
		Expect(hub.Create(ctx, down)).Should(Succeed())
		closer, bystander := as("e2e-closer", "system:authenticated"), as("e2e-bystander", "system:authenticated")
		Eventually(func() error { return closer.Delete(ctx, leaving.DeepCopy()) }, time.Minute).Should(Succeed())
		held := func(reason string) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(leaving), leaving)).Should(Succeed())
				c := meta.FindStatusCondition(leaving.Status.Conditions, tenancy.ConditionRemovalHeld)
				g.Expect(c).ShouldNot(BeNil())
				g.Expect(c.Status).Should(Equal(metav1.ConditionTrue), c.Message)
				g.Expect(c.Reason).Should(Equal(reason), c.Message)
			}, 2*time.Minute, time.Second).Should(Succeed())
		}
		held(tenancy.RemovalOperationFailed)
		Expect(hub.Get(ctx, client.ObjectKeyFromObject(api), api)).Should(Succeed())
		Expect(api.DeletionTimestamp).Should(BeNil())
		Expect(allowed(dev, ns, "create", "core.oam.dev", "applications", "")).Should(BeTrue(), "people keep their access while it waits")
		Expect(hub.Get(ctx, client.ObjectKeyFromObject(orders), orders)).Should(Succeed())
		Expect(written("e2e-archive-api")).Should(BeNil())

		By("running it again for whoever may delete the Tenant, and nobody else")
		op := &v2alpha1.Operation{}
		list := &v2alpha1.OperationList{}
		Expect(hub.List(ctx, list, client.InNamespace("vela-system"))).Should(Succeed())
		for i := range list.Items {
			if r := list.Items[i].Spec.Removal; r != nil && r.UID == leaving.UID {
				op = &list.Items[i]
			}
		}
		Expect(op.Name).Should(HavePrefix("remove-e2e-leaving-"))
		Expect(op.Spec.Template).Should(Equal("e2e-offboard"))
		Expect(hub.Delete(ctx, down)).Should(Succeed())
		restart := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart}
		Expect(veloperation.Ask(ctx, bystander, op.DeepCopy(), restart)).Should(MatchError(ContainSubstring("may not delete Tenant e2e-leaving")))
		Expect(apierrors.IsForbidden(veloperation.Ask(ctx, closer, op.DeepCopy(), restart))).Should(BeTrue(), "the Operation is not theirs to write to")
		Expect(apierrors.IsForbidden(closer.Get(ctx, client.ObjectKeyFromObject(op), &v2alpha1.Operation{}))).Should(BeTrue())
		Expect(tenancy.RestartRemoval(ctx, bystander, leaving.DeepCopy())).Should(MatchError(ContainSubstring("may delete it")))
		Expect(tenancy.RestartRemoval(ctx, closer, leaving.DeepCopy())).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
			steps, _ := json.Marshal(op.Status.Workflows)
			g.Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded), "%s %s", op.Status.Message, steps)
			g.Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKeyFromObject(leaving), leaving))).Should(BeTrue())
			g.Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{}))).Should(BeTrue())
		}, 3*time.Minute, time.Second).Should(Succeed())
		Expect(written("e2e-archive-api")).Should(Equal(map[string]string{"orders": "42", "tenant": "e2e-leaving", "tier": "gold"}))
		Expect(written("e2e-archive-told")).Should(Equal(map[string]string{"of": "e2e-leaving"}))
		Expect(op.Status.Attempts).Should(HaveLen(1))
		Expect(op.Status.Attempts[0].By).Should(Equal("e2e-closer"))
		Expect(op.Status.Attempts[0].Step).Should(Equal("archive"))
	})

	It("has a new version of a blueprint wait in each Tenant for its Operation, after the Tenant above it", func() {
		const file = "testdata/operation-tenant-upgrade.yaml"
		names := []string{"e2e-top", "e2e-below"}
		down := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "snapshot-down"}}
		snapshot := func(tenant string) *corev1.ConfigMap {
			return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "e2e-snapshot-" + tenant}}
		}
		// upgrades are the Operations of the upgrades of tenant.
		upgrades := func(tenant string) []v2alpha1.Operation {
			GinkgoHelper()
			list := &v2alpha1.OperationList{}
			Expect(hub.List(ctx, list, client.InNamespace("vela-system"))).Should(Succeed())
			return slices.DeleteFunc(list.Items, func(op v2alpha1.Operation) bool {
				return op.Spec.Upgrade == nil || op.Spec.Target == nil || op.Spec.Target.Name != tenant
			})
		}
		on := func(revision string) {
			GinkgoHelper()
			for _, name := range names {
				Eventually(func(g Gomega) {
					t := &v1alpha1.Tenant{}
					g.Expect(hub.Get(ctx, client.ObjectKey{Name: name}, t)).Should(Succeed())
					g.Expect(t.Status.Blueprint).ShouldNot(BeNil())
					g.Expect(t.Status.Blueprint.Revision).Should(Equal(revision), "%s: %v", name, t.Status.Conditions)
				}, 2*time.Minute, time.Second).Should(Succeed())
			}
		}
		DeferCleanup(func() {
			for _, name := range names {
				for _, op := range upgrades(name) {
					Expect(client.IgnoreNotFound(hub.Delete(ctx, &op))).Should(Succeed())
				}
				Expect(client.IgnoreNotFound(hub.Delete(ctx, snapshot(name)))).Should(Succeed())
			}
			Expect(client.IgnoreNotFound(hub.Delete(ctx, down))).Should(Succeed())
			objs := readFile(file)
			slices.Reverse(objs)
			for _, obj := range objs {
				Eventually(func() error { return client.IgnoreNotFound(hub.Delete(ctx, obj)) }, time.Minute, time.Second).Should(Succeed())
			}
			for _, version := range []string{"1.0.0", "2.0.0"} {
				rev := &v1alpha1.TenantBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "e2e-edition-v" + version}}
				Eventually(func() error { return client.IgnoreNotFound(hub.Delete(ctx, rev)) }, time.Minute, time.Second).Should(Succeed())
			}
		})
		Expect(hub.Create(ctx, down)).Should(Succeed())
		applyFile(file)
		on("e2e-edition-v1.0.0")
		Expect(upgrades("e2e-top")).Should(BeEmpty(), "a first version waits for nothing")

		By("holding both when the Operation of the one above fails")
		bp := &v1alpha1.TenantBlueprint{}
		edit(bp, client.ObjectKey{Namespace: "vela-system", Name: "e2e-edition"}, func() {
			bp.Annotations["blueprint.oam.dev/publishVersion"] = "2.0.0"
			bp.Spec.Description = "2.0.0"
		})
		for i, reason := range []string{tenancy.RemovalOperationFailed, tenancy.RemovalWaitingForOthers} {
			Eventually(func(g Gomega) {
				t := &v1alpha1.Tenant{}
				g.Expect(hub.Get(ctx, client.ObjectKey{Name: names[i]}, t)).Should(Succeed())
				c := meta.FindStatusCondition(t.Status.Conditions, tenancy.ConditionUpgradeHeld)
				g.Expect(c).ShouldNot(BeNil())
				g.Expect(c.Status).Should(Equal(metav1.ConditionTrue), c.Message)
				g.Expect(c.Reason).Should(Equal(reason), c.Message)
			}, 2*time.Minute, time.Second).Should(Succeed())
		}
		on("e2e-edition-v1.0.0")
		Expect(upgrades("e2e-below")).Should(BeEmpty(), "it has none until the one above has moved")

		By("running it again for whoever may change the Tenant, and nobody else")
		top := &v1alpha1.Tenant{}
		Expect(hub.Get(ctx, client.ObjectKey{Name: "e2e-top"}, top)).Should(Succeed())
		Expect(hub.Delete(ctx, down)).Should(Succeed())
		Expect(tenancy.RestartUpgrade(ctx, as("e2e-stranger", "system:authenticated"), top.DeepCopy())).ShouldNot(Succeed())
		Expect(tenancy.RestartUpgrade(ctx, as("e2e-lead", "system:authenticated"), top.DeepCopy())).Should(Succeed())
		on("e2e-edition-v2.0.0")
		for _, name := range names {
			ran := upgrades(name)
			Expect(ran).Should(HaveLen(1), name)
			Expect(ran[0].Spec.Template).Should(Equal("e2e-snapshot-tenant"))
			Expect(ran[0].Spec.Upgrade.From).Should(Equal("1.0.0"))
			taken := snapshot(name)
			Expect(hub.Get(ctx, client.ObjectKeyFromObject(taken), taken)).Should(Succeed())
			Expect(taken.Data).Should(Equal(map[string]string{"from": "1.0.0", "to": "2.0.0"}))
		}
		Expect(upgrades("e2e-top")[0].Status.Attempts[0].By).Should(Equal("e2e-lead"))
	})

	It("has an Application that is deleted wait for its Operation, which backs it up in each cluster", func() {
		applyFile("testdata/operation-clusters.yaml")
		applyFile("testdata/operation-app-removal.yaml")
		clusters := map[string]client.Client{"local": hub, spokeName: spoke}
		left := func(name string) *corev1.ConfigMap {
			return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}}
		}
		DeferCleanup(func() {
			for _, f := range []string{"testdata/operation-app-removal.yaml", "testdata/operation-clusters.yaml"} {
				for _, obj := range readFile(f) {
					Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
				}
			}
			for _, c := range clusters {
				for _, name := range []string{"hold-backup", "backup-bookings", "backup-kiosk", "farewell-bookings", "farewell-kiosk"} {
					Expect(client.IgnoreNotFound(c.Delete(ctx, left(name)))).Should(Succeed())
				}
			}
			Expect(hub.DeleteAllOf(ctx, &v2alpha1.Operation{}, client.InNamespace(webNS))).Should(Succeed())
		})
		// deployed has an Application of one database in both clusters, whose orders are kept if keep is.
		deployed := func(name string, keep bool) (*v1beta1.Application, map[string]string) {
			GinkgoHelper()
			a, uid := app(webNS, name, "e2e-db", named("environment", "default")), map[string]string{}
			if keep {
				a.Labels = map[string]string{"e2e.oam.dev/keep": "orders"}
			}
			Eventually(func() error { return hub.Create(ctx, a) }, time.Minute).Should(Succeed())
			for in, c := range clusters {
				cm := left(name)
				Eventually(func() error { return c.Get(ctx, client.ObjectKeyFromObject(cm), cm) }, 2*time.Minute).Should(Succeed(), in)
				uid[in] = string(cm.UID)
			}
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(a), a)).Should(Succeed())
				g.Expect(a.Status.Phase).Should(Equal(common.ApplicationRunning))
			}, 2*time.Minute).Should(Succeed())
			return a, uid
		}
		gone := func(a *v1beta1.Application) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				err := hub.Get(ctx, client.ObjectKeyFromObject(a), a)
				g.Expect(apierrors.IsNotFound(err)).Should(BeTrue(), "%s %v", a.Status.Phase, a.Status.Conditions)
				for in, c := range clusters {
					g.Expect(apierrors.IsNotFound(c.Get(ctx, client.ObjectKey{Namespace: webNS, Name: a.Name}, &corev1.ConfigMap{}))).Should(BeTrue(), in)
				}
			}, 2*time.Minute).Should(Succeed())
		}
		removalOf := func(uid types.UID) *v2alpha1.Operation {
			list := &v2alpha1.OperationList{}
			Expect(hub.List(ctx, list, client.InNamespace(webNS))).Should(Succeed())
			for i := range list.Items {
				if r := list.Items[i].Spec.Removal; r != nil && r.UID == uid {
					return &list.Items[i]
				}
			}
			return nil
		}
		heldFor := func(a *v1beta1.Application, reason string) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(a), a)).Should(Succeed())
				c := a.Status.GetCondition(tenancy.ConditionRemovalHeld)
				g.Expect(c.Status).Should(Equal(corev1.ConditionTrue), c.Message)
				g.Expect(string(c.Reason)).Should(Equal(reason), c.Message)
			}, 2*time.Minute, time.Second).Should(Succeed())
		}

		By("holding all of it where the backup fails in one cluster")
		dev := as("e2e-dev", "e2e-devs", "system:authenticated")
		orders, uid := deployed("bookings", true)
		id := orders.UID
		Expect(spoke.Create(ctx, left("hold-backup"))).Should(Succeed())
		Expect(dev.Delete(ctx, orders.DeepCopy())).Should(Succeed())
		heldFor(orders, tenancy.RemovalOperationFailed)
		for in, c := range clusters {
			cm := left("bookings")
			Expect(c.Get(ctx, client.ObjectKeyFromObject(cm), cm)).Should(Succeed(), in)
			Expect(string(cm.UID)).Should(Equal(uid[in]), in)
		}
		op := removalOf(id)
		Expect(op).ShouldNot(BeNil())
		Expect(op.Spec.Template).Should(Equal("e2e-last-backup"))
		Expect(op.OwnerReferences).Should(BeEmpty(), "it outlives the Application")
		Expect(op.Status.Resolved.RunAs).Should(Equal("system:serviceaccount:" + webNS + ":vela-project"))
		Expect(op.Spec.Removal.Application.Clusters).Should(Equal([]string{"local", spokeName}))

		By("keeping its finalizer, whoever would take it off")
		stripped := orders.DeepCopy()
		stripped.Finalizers = nil
		Expect(dev.Patch(ctx, stripped, client.MergeFrom(orders))).Should(MatchError(ContainSubstring("e2e-last-backup")))

		By("finishing once it is restarted")
		Expect(spoke.Delete(ctx, left("hold-backup"))).Should(Succeed())
		Expect(veloperation.Ask(ctx, dev, op.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart})).Should(Succeed())
		gone(orders)
		Eventually(func(g Gomega) {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
			steps, _ := json.Marshal(op.Status.Workflows)
			g.Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded), "%s %s", op.Status.Message, steps)
		}, 2*time.Minute).Should(Succeed())
		for in, c := range clusters {
			cm := left("backup-bookings")
			Expect(c.Get(ctx, client.ObjectKeyFromObject(cm), cm)).Should(Succeed(), in)
			Expect(cm.Data).Should(Equal(map[string]string{"of": uid[in], "cluster": in}))
		}
		told := left("farewell-bookings")
		Expect(hub.Get(ctx, client.ObjectKeyFromObject(told), told)).Should(Succeed())
		Expect(told.Data).Should(Equal(map[string]string{"component": "bookings e2e-db", "clusters": "local " + spokeName}))

		By("letting it go for whoever may skip the template")
		kiosk, _ := deployed("kiosk", true)
		id = kiosk.UID
		Expect(spoke.Create(ctx, left("hold-backup"))).Should(Succeed())
		Expect(dev.Delete(ctx, kiosk.DeepCopy())).Should(Succeed())
		heldFor(kiosk, tenancy.RemovalOperationFailed)
		op = removalOf(id)
		skip := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionSkip}
		Expect(veloperation.Ask(ctx, dev, op.DeepCopy(), skip)).Should(MatchError(ContainSubstring("skip")))
		Expect(hub.Get(ctx, client.ObjectKeyFromObject(kiosk), kiosk)).Should(Succeed())
		Expect(veloperation.Ask(ctx, hub, op.DeepCopy(), skip)).Should(Succeed())
		gone(kiosk)

		By("deleting one it is not for as ever")
		plain, _ := deployed("leaflet", false)
		id = plain.UID
		Expect(dev.Delete(ctx, plain.DeepCopy())).Should(Succeed())
		gone(plain)
		Expect(removalOf(id)).Should(BeNil())
	})

	It("has a component wait for its Operation in each cluster it leaves, and nothing else", func() {
		applyFile("testdata/operation-clusters.yaml")
		applyFile("testdata/operation-component-removal.yaml")
		clusters := map[string]client.Client{"local": hub, spokeName: spoke}
		thing := func(name string) *corev1.ConfigMap {
			return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}}
		}
		DeferCleanup(func() {
			for _, f := range []string{"testdata/operation-component-removal.yaml", "testdata/operation-clusters.yaml"} {
				for _, obj := range readFile(f) {
					Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
				}
			}
			for _, c := range clusters {
				for _, name := range []string{"hold-backup", "backup-tables", "backup-seats", "farewell-tables-local", "farewell-tables-" + spokeName, "farewell-seats-local", "farewell-seats-" + spokeName} {
					Expect(client.IgnoreNotFound(c.Delete(ctx, thing(name)))).Should(Succeed())
				}
			}
			Expect(hub.DeleteAllOf(ctx, &v2alpha1.Operation{}, client.InNamespace(webNS))).Should(Succeed())
		})
		dev := as("e2e-dev", "e2e-devs", "system:authenticated")
		uidOf := func(g Gomega, in, name string) string {
			cm := thing(name)
			g.Expect(clusters[in].Get(ctx, client.ObjectKeyFromObject(cm), cm)).Should(Succeed(), in+" "+name)
			return string(cm.UID)
		}
		gone := func(g Gomega, in, name string) {
			err := clusters[in].Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, &corev1.ConfigMap{})
			g.Expect(apierrors.IsNotFound(err)).Should(BeTrue(), "%s %s %v", in, name, err)
		}
		a := app(webNS, "seating", "e2e-db", named("environment", "default"))
		a.Spec.Components = []common.ApplicationComponent{{Name: "tables", Type: "e2e-db"}, {Name: "seats", Type: "e2e-db"}}
		running := func(g Gomega) {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(a), a)).Should(Succeed())
			g.Expect(a.Status.Phase).Should(Equal(common.ApplicationRunning), "%v", a.Status.Conditions)
			g.Expect(a.Status.ObservedGeneration).Should(Equal(a.Generation))
		}
		change := func(to func(*v1beta1.Application)) {
			GinkgoHelper()
			Eventually(func() error {
				if err := dev.Get(ctx, client.ObjectKeyFromObject(a), a); err != nil {
					return err
				}
				to(a)
				return dev.Update(ctx, a)
			}, time.Minute, time.Second).Should(Succeed())
		}
		in := func(where v1beta1.AppPolicy) func(*v1beta1.Application) {
			return func(a *v1beta1.Application) { a.Spec.Policies = []v1beta1.AppPolicy{where} }
		}
		// leaves waits until just those of want are leaving, each as "component cluster state".
		leaves := func(want ...string) map[string]string {
			GinkgoHelper()
			ops := map[string]string{}
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(a), a)).Should(Succeed())
				said := []string{}
				for _, l := range a.Status.Leaving {
					said = append(said, fmt.Sprintf("%s %s %s", l.Component, l.Cluster, l.State))
					ops[l.Component+" "+l.Cluster] = l.Operation
				}
				g.Expect(said).Should(ConsistOf(want), "%v", a.Status.Leaving)
			}, 2*time.Minute, time.Second).Should(Succeed())
			return ops
		}
		operation := func(name string) *v2alpha1.Operation {
			GinkgoHelper()
			op := &v2alpha1.Operation{}
			Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, op)).Should(Succeed())
			return op
		}
		restart := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart}
		backedUp := func(in, name, uid string) {
			GinkgoHelper()
			cm := thing("backup-" + name)
			Expect(clusters[in].Get(ctx, client.ObjectKeyFromObject(cm), cm)).Should(Succeed(), in)
			Expect(cm.Data).Should(Equal(map[string]string{"of": uid, "cluster": in}))
		}

		By("deploying two databases to both clusters")
		Eventually(func() error { return dev.Create(ctx, a) }, time.Minute).Should(Succeed())
		Eventually(running, 2*time.Minute, time.Second).Should(Succeed())
		was := map[string]string{}
		for c := range clusters {
			for _, name := range []string{"tables", "seats"} {
				was[name+" "+c] = uidOf(Default, c, name)
			}
		}

		By("keeping both in the hub, which they are taken out of, while their backups fail there")
		Expect(hub.Create(ctx, thing("hold-backup"))).Should(Succeed())
		change(in(named("targets", []string{"eu"})))
		ops := leaves("tables local Failed", "seats local Failed")
		Expect(a.Status.GetCondition(tenancy.ConditionComponentRemovalHeld).Status).Should(Equal(corev1.ConditionTrue))
		Expect(a.Status.Phase).Should(Equal(common.ApplicationRunning), "the change is out where it applies")
		for at, uid := range was {
			name, c, _ := strings.Cut(at, " ")
			Expect(uidOf(Default, c, name)).Should(Equal(uid), at)
		}
		op := operation(ops["tables local"])
		Expect(op.Spec.Template).Should(Equal("e2e-db-goodbye"))
		Expect(op.Spec.Clusters).Should(Equal([]string{"local"}))
		Expect(op.OwnerReferences).Should(BeEmpty(), "it outlives the Application")
		Expect(op.Status.Resolved.RunAs).Should(Equal("system:serviceaccount:" + webNS + ":vela-project"))

		By("letting one go once its Operation is restarted, and not the other")
		Expect(hub.Delete(ctx, thing("hold-backup"))).Should(Succeed())
		Expect(veloperation.Ask(ctx, dev, op, restart)).Should(Succeed())
		leaves("seats local Failed")
		gone(Default, "local", "tables")
		backedUp("local", "tables", was["tables local"])
		Expect(uidOf(Default, spokeName, "tables")).Should(Equal(was["tables "+spokeName]), "where it stays")
		Eventually(func(g Gomega) {
			g.Expect(operation(op.Name).Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded))
			told := thing("farewell-tables-local")
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(told), told)).Should(Succeed())
			g.Expect(told.Data).Should(Equal(map[string]string{"type": "e2e-db", "app": "seating"}))
		}, time.Minute, time.Second).Should(Succeed())

		By("keeping the other where the change is taken back")
		change(in(named("environment", "default")))
		leaves()
		Eventually(running, 2*time.Minute, time.Second).Should(Succeed())
		Expect(uidOf(Default, "local", "seats")).Should(Equal(was["seats local"]), "it never left")
		Expect(operation(ops["seats local"]).IsTerminal()).Should(BeTrue())
		was["tables local"] = uidOf(Default, "local", "tables")

		By("backing up a component that is taken out of the Application, in each cluster")
		change(func(a *v1beta1.Application) { a.Spec.Components = a.Spec.Components[:1] })
		Eventually(func(g Gomega) {
			for c := range clusters {
				gone(g, c, "seats")
			}
		}, 2*time.Minute, time.Second).Should(Succeed())
		leaves()
		for c := range clusters {
			backedUp(c, "seats", was["seats "+c])
			Expect(uidOf(Default, c, "tables")).Should(Equal(was["tables "+c]))
		}

		By("holding a deleted Application only for what is not backed up")
		Expect(client.IgnoreNotFound(hub.Delete(ctx, thing("backup-tables")))).Should(Succeed())
		Expect(spoke.Create(ctx, thing("hold-backup"))).Should(Succeed())
		Expect(dev.Delete(ctx, a.DeepCopy())).Should(Succeed())
		ops = leaves("tables " + spokeName + " Failed")
		gone(Default, "local", "tables")
		backedUp("local", "tables", was["tables local"])
		Expect(uidOf(Default, spokeName, "tables")).Should(Equal(was["tables "+spokeName]))
		stripped := a.DeepCopy()
		stripped.Finalizers = nil
		Expect(dev.Patch(ctx, stripped, client.MergeFrom(a))).Should(MatchError(ContainSubstring("e2e-db-goodbye")))
		op = operation(ops["tables "+spokeName])
		Expect(spoke.Delete(ctx, thing("hold-backup"))).Should(Succeed())
		Expect(veloperation.Ask(ctx, dev, op, restart)).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKeyFromObject(a), a))).Should(BeTrue(), "%v", a.Status.Leaving)
			gone(g, spokeName, "tables")
			g.Expect(operation(op.Name).Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded), "it finishes without the Application")
		}, 2*time.Minute, time.Second).Should(Succeed())
		backedUp(spokeName, "tables", was["tables "+spokeName])
	})

	It("deletes an Application with its namespace, whatever its removal would run", func() {
		applyFile("testdata/operation-clusters.yaml")
		applyFile("testdata/operation-app-removal.yaml")
		going := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-going"}}
		DeferCleanup(func() {
			for _, f := range []string{"testdata/operation-app-removal.yaml", "testdata/operation-clusters.yaml"} {
				for _, obj := range readFile(f) {
					Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
				}
			}
			Expect(client.IgnoreNotFound(hub.Delete(ctx, going))).Should(Succeed())
		})
		Expect(hub.Create(ctx, going)).Should(Succeed())
		a := app(going.Name, "ledger", "e2e-db")
		a.Labels = map[string]string{"e2e.oam.dev/keep": "orders"}
		Eventually(func() error { return hub.Create(ctx, a) }, time.Minute).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(a), a)).Should(Succeed())
			g.Expect(a.Status.Phase).Should(Equal(common.ApplicationRunning))
		}, 2*time.Minute).Should(Succeed())
		Expect(hub.Delete(ctx, going.DeepCopy())).Should(Succeed())
		Eventually(func(g Gomega) {
			err := hub.Get(ctx, client.ObjectKeyFromObject(going), &corev1.Namespace{})
			g.Expect(apierrors.IsNotFound(err)).Should(BeTrue(), "%v", err)
		}, 2*time.Minute).Should(Succeed())
	})

	It("controls an Application's workflow once, whichever clusters it is in", func() {
		step := func(name, typ, properties string) workflowv1alpha1.WorkflowStep {
			return workflowv1alpha1.WorkflowStep{WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{Name: name, Type: typ, Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
		}
		payroll, key := app(webNS, "payroll", "e2e-db", named("environment", "default")), client.ObjectKey{Namespace: webNS, Name: "payroll"}
		payroll.Annotations = map[string]string{oam.AnnotationPublishVersion: "v1"}
		payroll.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{step("deploy", "deploy", `{"policies":["where"]}`),
			step("gate", "suspend", `{}`), step("hold", "depends-on-app", `{"name":"later","namespace":"`+webNS+`"}`)}}
		// payroll holds until later runs, which waits to be resumed.
		later := app(webNS, "later", "e2e-db", topology("local", webNS))
		later.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{step("gate", "suspend", `{}`), step("deploy", "deploy", `{"policies":["where"]}`)}}
		Expect(hub.Create(ctx, later)).Should(Succeed())
		Expect(hub.Create(ctx, payroll)).Should(Succeed())
		phases := func(st *common.WorkflowStatus) map[string]string {
			out := map[string]string{}
			for _, s := range st.Steps {
				out[s.Name] = string(s.Phase)
			}
			return out
		}
		// becomes waits for payroll's workflow to be as is wants it.
		becomes := func(what string, is func(*common.WorkflowStatus) bool) *v1beta1.Application {
			a := &v1beta1.Application{}
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, key, a)).Should(Succeed())
				raw, _ := json.Marshal(a.Status)
				g.Expect(a.Status.Workflow != nil && is(a.Status.Workflow)).Should(BeTrue(), "%s: %s", what, raw)
			}, 2*time.Minute).Should(Succeed())
			return a
		}
		atGate := func(st *common.WorkflowStatus) bool { return st.Suspend && phases(st)["gate"] == "suspending" }
		holding := func(st *common.WorkflowStatus) bool { return !st.Suspend && phases(st)["hold"] == "running" }
		dev, n := as("e2e-dev", "e2e-devs", "system:authenticated"), 0
		controlOf := func(name, template, parameters string) {
			n++
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: fmt.Sprintf("control-%d", n)}, Spec: v2alpha1.OperationSpec{Template: template,
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: name}}}
			if parameters != "" {
				op.Spec.Parameters = &runtime.RawExtension{Raw: []byte(parameters)}
			}
			Eventually(func() error { return dev.Create(ctx, op) }, time.Minute).Should(Succeed(), template)
			Expect(op.Spec.Clusters).Should(Equal([]string{"local"}))
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
				raw, _ := json.Marshal(op.Status.Workflows)
				g.Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded), "%s: %s %s", template, op.Status.Message, raw)
			}, time.Minute).Should(Succeed())
			Expect(op.Status.Workflows).Should(HaveLen(1))
			Expect(op.Status.Resolved.RunAs).Should(Equal("system:serviceaccount:vela-system:vela-workflow-controls"))
		}
		control := func(template, parameters string) { controlOf("payroll", template, parameters) }

		becomes("at the gate", atGate)
		for name, c := range map[string]client.Client{"local": hub, spokeName: spoke} {
			Expect(c.Get(ctx, key, &corev1.ConfigMap{})).Should(Succeed(), name)
		}
		control("workflow-resume", "")
		becomes("resumed", holding)
		control("workflow-suspend", "")
		becomes("suspended", func(st *common.WorkflowStatus) bool { return st.Suspend && phases(st)["hold"] == "suspending" })
		control("workflow-resume", "")
		becomes("resumed again", holding)
		control("workflow-suspend", `{"step":"hold"}`)
		becomes("suspended at one step", func(st *common.WorkflowStatus) bool { return st.Suspend && phases(st)["hold"] == "suspending" })
		control("workflow-resume", `{"step":"hold"}`)
		becomes("resumed at one step", holding)
		controlOf("later", "workflow-resume", "")
		becomes("finished", func(st *common.WorkflowStatus) bool { return st.Finished && !st.Terminated })

		By("a version that is stopped and rolled back")
		edit(payroll, key, func() { payroll.Annotations[oam.AnnotationPublishVersion] = "v2" })
		becomes("v2 at the gate", func(st *common.WorkflowStatus) bool { return atGate(st) && st.AppRevision == "v2" })
		control("workflow-terminate", "")
		becomes("terminated", func(st *common.WorkflowStatus) bool { return st.Terminated })
		control("workflow-rollback", "")
		back := becomes("rolled back", func(st *common.WorkflowStatus) bool { return st.Finished && st.AppRevision == "v1" })
		Expect(oam.GetPublishVersion(back)).Should(Equal("v1"))

		By("a restart, and one from the step where it was stopped")
		control("workflow-restart", "")
		again := becomes("restarted", atGate)
		Expect(again.Status.Workflow.StartTime.After(back.Status.Workflow.StartTime.Time)).Should(BeTrue())
		control("workflow-terminate", "")
		stopped := becomes("terminated again", func(st *common.WorkflowStatus) bool { return st.Terminated })
		control("workflow-restart", `{"step":"gate"}`)
		from := becomes("restarted from the gate", atGate)
		Expect(from.Status.Workflow.Steps[0]).Should(Equal(stopped.Status.Workflow.Steps[0]), "the deploy is not run again")
	})

	It("sets up the Tenant's blueprint with no Application, and guards what it made", func() {
		Eventually(func() error {
			return hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "limits"}, &corev1.LimitRange{})
		}, 3*time.Minute).Should(Succeed())
		quota := func(g Gomega) string {
			q := &corev1.ResourceQuota{}
			g.Expect(spoke.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "quota"}, q)).Should(Succeed())
			g.Expect(q.Labels).Should(HaveKeyWithValue("tenant.oam.dev/plane", "vela-system.e2e-quotas"))
			v := q.Spec.Hard[corev1.ResourceLimitsCPU]
			return v.String()
		}
		Eventually(quota, 3*time.Minute).Should(Equal("2"))
		pay := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "e2e-pay"}}
		Eventually(condition(pay, func() []metav1.Condition { return pay.Status.Conditions }, "BlueprintReady"), 3*time.Minute).Should(Equal(metav1.ConditionTrue))
		Expect(pay.Status.Blueprint.Revision).Should(Equal("e2e-team-v1.0.0"))
		var apps v1beta1.ApplicationList
		Expect(hub.List(ctx, &apps, client.InNamespace("vela-system"), client.HasLabels{"tenant.oam.dev/managed"})).Should(Succeed())
		Expect(apps.Items).Should(BeEmpty())
		var trackers v1beta1.ResourceTrackerList
		Expect(hub.List(ctx, &trackers, client.MatchingLabels{"owner.oam.dev/kind": "Tenant", "owner.oam.dev/name": "e2e-pay"})).Should(Succeed())
		Expect(trackers.Items).Should(HaveLen(1))

		lead := as("e2e-lee", "e2e-leads", "system:authenticated")
		err := lead.Delete(ctx, &corev1.LimitRange{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "limits"}})
		Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "%v", err)
		err = spoke.Delete(ctx, &corev1.ResourceQuota{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "quota"}})
		Expect(err).Should(MatchError(ContainSubstring("the Platform set this object up")), "nor by the spoke's own admin")

		By("following a changed value")
		Eventually(func() error {
			if err := hub.Get(ctx, client.ObjectKeyFromObject(pay), pay); err != nil {
				return err
			}
			pay.Spec.Values = &runtime.RawExtension{Raw: []byte(`{"quotas":{"cpu":"3"}}`)}
			return hub.Update(ctx, pay)
		}, time.Minute).Should(Succeed())
		Eventually(quota, 2*time.Minute).Should(Equal("3"))
	})

	It("keeps a published plane's definitions at their version, and warns of one with none", func() {
		types := func(name string) string {
			rev := &v1alpha1.TenantPlaneRevision{}
			Expect(hub.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: name}, rev)).Should(Succeed())
			if s := rev.Spec.Plane.Scopes.Project; s != nil {
				return s.Components[0].Type
			}
			return rev.Spec.Plane.Scopes.Destination.Components[0].Type
		}
		Expect(types("e2e-quotas-v1.0.0")).Should(Equal("e2e-quota@v1.2.0"))
		Expect(types("e2e-limits-v1.0.0")).Should(Equal("e2e-limits"))
		r, err := tenancyctrl.CheckBlueprint(ctx, hub, tenancyctrl.CheckOptions{Ref: v1alpha1.BlueprintRef{Name: "e2e-team"}})
		Expect(err).ShouldNot(HaveOccurred())
		Expect(r.Problems()).Should(BeZero(), "%v", r.Findings)
		var keeps []string
		for _, f := range r.Findings {
			if strings.Contains(f.Message, "keeps no version") {
				keeps = append(keeps, f.Message)
			}
		}
		Expect(keeps).Should(ConsistOf(ContainSubstring("plane limits keeps no version of component definition e2e-limits,")))
	})

	It("gives projects the Platform's rules their Tenant takes for all", func() {
		rules := func(name, template, raw string) *configv1alpha1.Config {
			return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: configv1alpha1.ConfigSpec{
				TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: template}, Properties: &runtime.RawExtension{Raw: []byte(raw)}}}
		}
		clusterScoped := rules("e2e-cluster-rules", "cluster-scoped-access",
			`{"rules":[{"name":"e2e-storage","title":"Storage classes","tenants":["e2e-pay"],"enforceTenantPrefix":true,"write":[{"kind":"StorageClass.v1.storage.k8s.io","names":["*"]}]},
			{"name":"e2e-any-name","tenants":["e2e-pay"],"write":[{"kind":"StorageClass.v1.storage.k8s.io","names":["other-*"]}]}]}`)
		platform := rules("e2e-platform-rules", "platform-namespace-access",
			`{"rules":[{"name":"e2e-shared","title":"Shared","tenants":["e2e-pay"],"namespaces":["e2e-shared"],"configMaps":true}]}`)
		Expect(client.IgnoreAlreadyExists(hub.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-shared"}}))).Should(Succeed())
		Expect(client.IgnoreAlreadyExists(spoke.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-shared"}}))).Should(Succeed())
		for _, left := range []*configv1alpha1.Config{clusterScoped, platform} { // by a run that stopped short
			Expect(client.IgnoreNotFound(hub.Delete(ctx, left.DeepCopy()))).Should(Succeed())
		}
		Expect(hub.Create(ctx, clusterScoped)).Should(Succeed(), "the chart's template takes a rule for a Tenant")
		Expect(hub.Create(ctx, platform)).Should(Succeed())
		tenant, key := &v1alpha1.Tenant{}, client.ObjectKey{Name: "e2e-pay"}
		DeferCleanup(func() {
			// The Configs first: the Tenant may be gone already where the run failed.
			_ = hub.Delete(ctx, clusterScoped)
			_ = hub.Delete(ctx, platform)
			if hub.Get(ctx, key, tenant) == nil {
				edit(tenant, key, func() { tenant.Spec.ClusterScopedRules, tenant.Spec.PlatformNamespaceRules = nil, nil })
			}
			_ = hub.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-shared"}})
			_ = spoke.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "e2e-shared"}})
		})
		web := access.Subject{User: access.ServiceAccountUser(webNS, access.ProjectServiceAccount)}
		Expect(allowed(web, "e2e-shared", "get", "", "configmaps", "x")).Should(BeFalse(), "a rule nobody took gives nothing")
		storageClass := func(name string) error { return hub.Get(ctx, client.ObjectKey{Name: name}, &storagev1.StorageClass{}) }
		// refused deploys an Application writing the StorageClass of its name, and returns why it was not written.
		refused := func(name string) string {
			why := ""
			if err := hub.Create(ctx, app(webNS, name, "e2e-storage")); err != nil {
				why = err.Error()
			} else {
				Eventually(func(g Gomega) string {
					a := &v1beta1.Application{}
					g.Expect(hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, a)).Should(Succeed())
					b, _ := json.Marshal(a.Status)
					why = string(b)
					return why
				}, time.Minute).Should(ContainSubstring("StorageClass"))
				Expect(hub.Delete(ctx, app(webNS, name, "e2e-storage"))).Should(Succeed())
			}
			Expect(apierrors.IsNotFound(storageClass(name))).Should(BeTrue(), "%s was written", name)
			return why
		}
		Expect(refused("e2e-pay-early")).Should(ContainSubstring("StorageClass"))

		By("the Tenant's own admin takes both for every project")
		lead := as("e2e-lee", "e2e-leads", "system:authenticated")
		Expect(lead.Patch(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "e2e-pay"}}, client.RawPatch(types.MergePatchType,
			[]byte(`{"spec":{"clusterScopedRules":["e2e-storage"],"platformNamespaceRules":["e2e-shared"]}}`)))).Should(Succeed())
		Eventually(func() bool { return allowed(web, "e2e-shared", "get", "", "configmaps", "x") }, time.Minute).Should(BeTrue())
		Eventually(func(g Gomega) string {
			ns := &corev1.Namespace{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Name: webNS}, ns)).Should(Succeed())
			return ns.Annotations["tenant.oam.dev/cluster-scoped-rules"]
		}, time.Minute).Should(Equal("e2e-storage"))

		Eventually(func(g Gomega) bool {
			r := &authzv1.SubjectAccessReview{Spec: authzv1.SubjectAccessReviewSpec{User: web.User, ResourceAttributes: &authzv1.ResourceAttributes{
				Verb: "get", Resource: "configmaps", Namespace: "e2e-shared"}}}
			g.Expect(spoke.Create(ctx, r)).Should(Succeed())
			return r.Status.Allowed
		}, time.Minute).Should(BeTrue(), "the Platform's namespace on the spoke too")

		By("a rule taken still refuses a cluster-scoped name that is not the Tenant's own")
		Expect(refused("fast")).Should(ContainSubstring("StorageClass"))

		By("a rule taken lets an Application write its own, on the hub and on a spoke, and never the project itself")
		written := func(c client.Client, name string) func() error {
			return func() error { return c.Get(ctx, client.ObjectKey{Name: name}, &storagev1.StorageClass{}) }
		}
		gone := func(c client.Client, name string) func() bool {
			return func() bool { return apierrors.IsNotFound(written(c, name)()) }
		}
		status := func(name string) func() string {
			return func() string {
				a := &v1beta1.Application{}
				_ = hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, a)
				b, _ := json.Marshal(a.Status)
				return string(b)
			}
		}
		// vela-core reads the rules again every 10 seconds at most.
		Eventually(func() error { return hub.Create(ctx, app(webNS, "e2e-pay-fast", "e2e-storage")) }, 30*time.Second, time.Second).Should(Succeed())
		Eventually(written(hub, "e2e-pay-fast"), 2*time.Minute).Should(Succeed(), status("e2e-pay-fast"))
		Expect(hub.Create(ctx, app(webNS, "e2e-pay-far", "e2e-storage", topology("spoke", webNS)))).Should(Succeed())
		Eventually(written(spoke, "e2e-pay-far"), 2*time.Minute).Should(Succeed(), status("e2e-pay-far"))
		Expect(gone(hub, "e2e-pay-far")()).Should(BeTrue())
		for cluster, cfg := range map[string]*rest.Config{"hub": hubConfig, "spoke": spokeConfig} {
			// What a workload running as the project's ServiceAccount is to the API server.
			asWorkload := rest.CopyConfig(cfg)
			asWorkload.Impersonate = rest.ImpersonationConfig{UserName: web.User, Groups: []string{"system:serviceaccounts", "system:serviceaccounts:" + webNS, "system:authenticated"}}
			c, err := client.New(asWorkload, client.Options{Scheme: hub.Scheme()})
			Expect(err).Should(Succeed())
			err = c.Create(ctx, &storagev1.StorageClass{ObjectMeta: metav1.ObjectMeta{Name: "e2e-pay-own"}, Provisioner: "e2e.oam.dev/none"})
			Expect(apierrors.IsForbidden(err)).Should(BeTrue(), "%s: %v", cluster, err)
		}

		By("a rule for a name opens no object another made: the Platform's, or another Tenant's")
		edit(tenant, key, func() { tenant.Spec.ClusterScopedRules = []string{"e2e-storage", "e2e-any-name"} })
		for name, labels := range map[string]map[string]string{"other-platform": nil, "other-tenant": {"tenant.oam.dev/name": "e2e-risk"}} {
			held := &storagev1.StorageClass{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: labels}, Provisioner: "e2e.oam.dev/none"}
			Expect(client.IgnoreAlreadyExists(hub.Create(ctx, held))).Should(Succeed())
			DeferCleanup(func() { _ = hub.Delete(ctx, held) })
			Eventually(func(g Gomega) string {
				ns := &corev1.Namespace{}
				g.Expect(hub.Get(ctx, client.ObjectKey{Name: webNS}, ns)).Should(Succeed())
				return ns.Annotations["tenant.oam.dev/cluster-scoped-rules"]
			}, time.Minute).Should(ContainSubstring("e2e-any-name"))
			taking := app(webNS, name, "e2e-storage", v1beta1.AppPolicy{Name: "take", Type: "take-over",
				Properties: &runtime.RawExtension{Raw: []byte(`{"rules":[{"selector":{"resourceTypes":["StorageClass"]}}]}`)}})
			Expect(hub.Create(ctx, taking)).Should(Succeed())
			Eventually(status(name), time.Minute).Should(ContainSubstring("not made by this project's Tenant"), name)
			step := app(webNS, name+"-step", "e2e-db")
			step.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{{WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{
				Name: "relabel", Type: "e2e-relabel", Properties: &runtime.RawExtension{Raw: []byte(`{"name":"` + name + `"}`)}}}}}
			Expect(hub.Create(ctx, step)).Should(Succeed())
			Eventually(status(name+"-step"), time.Minute).Should(ContainSubstring("not made by this project's Tenant"), name)
			now := &storagev1.StorageClass{}
			Expect(hub.Get(ctx, client.ObjectKey{Name: name}, now)).Should(Succeed())
			Expect(now.Annotations).ShouldNot(HaveKey("e2e.oam.dev/taken"))
			Expect(now.Labels).Should(BeEquivalentTo(labels), "neither taken over nor marked")
			Expect(hub.Delete(ctx, taking)).Should(Succeed())
			Expect(hub.Delete(ctx, step)).Should(Succeed())
			Eventually(func() bool {
				return apierrors.IsNotFound(hub.Get(ctx, client.ObjectKeyFromObject(taking), &v1beta1.Application{}))
			}, time.Minute).Should(BeTrue())
			Expect(written(hub, name)()).Should(Succeed(), "and it stays when the Application goes")
		}

		By("what an Application made goes with it, the rule withdrawn or not")
		Expect(hub.Delete(ctx, app(webNS, "e2e-pay-far", "e2e-storage"))).Should(Succeed())
		Eventually(gone(spoke, "e2e-pay-far"), 2*time.Minute).Should(BeTrue())
		edit(tenant, key, func() { tenant.Spec.ClusterScopedRules = nil })
		Eventually(func() bool {
			return apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Name: "vela-cluster-scoped:" + webNS}, &rbacv1.ClusterRole{}))
		}, time.Minute).Should(BeTrue())

		By("an Application still using a rule withdrawn says so, until it is given back")
		withdrawn := func() string {
			a := &v1beta1.Application{}
			if hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: "e2e-pay-fast"}, a) != nil {
				return ""
			}
			c := a.Status.GetCondition("AccessWithdrawn")
			return string(c.Status) + " " + c.Message
		}
		// touch has the Application reconciled now rather than at its resync.
		touch := func(why string) {
			Expect(hub.Patch(ctx, app(webNS, "e2e-pay-fast", "e2e-storage"), client.RawPatch(types.MergePatchType,
				[]byte(`{"metadata":{"annotations":{"e2e.oam.dev/touch":"`+why+`"}}}`)))).Should(Succeed())
		}
		touch("withdrawn")
		Eventually(withdrawn, time.Minute).Should(Equal("True Its project may no longer use: StorageClass e2e-pay-fast on cluster local"), status("e2e-pay-fast"))
		Expect(written(hub, "e2e-pay-fast")()).Should(Succeed(), "reported, not removed")
		edit(tenant, key, func() { tenant.Spec.ClusterScopedRules = []string{"e2e-storage"} })
		Eventually(func(g Gomega) string {
			ns := &corev1.Namespace{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Name: webNS}, ns)).Should(Succeed())
			return ns.Annotations["tenant.oam.dev/cluster-scoped-rules"]
		}, time.Minute).Should(Equal("e2e-storage"))
		touch("given-back")
		Eventually(withdrawn, time.Minute).Should(HavePrefix("False"))
		edit(tenant, key, func() { tenant.Spec.ClusterScopedRules = nil })

		Expect(hub.Delete(ctx, app(webNS, "e2e-pay-fast", "e2e-storage"))).Should(Succeed())
		Eventually(gone(hub, "e2e-pay-fast"), 2*time.Minute).Should(BeTrue(), status("e2e-pay-fast"))
		Expect(apierrors.IsForbidden(lead.Create(ctx, rules("mine", "cluster-scoped-access", `{"rules":[]}`)))).Should(BeTrue(), "the rules are the Platform's to write")
	})

	It("answers can-i and why from the CLI", func() {
		out, err := vela("access", "can-i", "use", "componentdefinitions/vela-system.webservice", "--project", "e2e-pay/web")
		Expect(err).Should(Succeed())
		Expect(out).Should(ContainSubstring("yes"))
		out, err = vela("access", "can-i", "use", "componentdefinitions/vela-system.k8s-objects", "--project", "e2e-pay/web")
		Expect(err).Should(MatchError(cli.ErrAccessRefused))
		Expect(out).Should(ContainSubstring("no: not in vela:definitions:standard (privileged)"))
		out, err = vela("access", "why", "use", "componentdefinitions/vela-system.e2e-db", "--project", "e2e-pay/web")
		Expect(err).Should(Succeed())
		Expect(out).Should(ContainSubstring("yes: RoleBinding e2e-pay-web/vela:definitions:category:database binds vela:definitions:category:database"))
	})

	It("previews a move with the controller's own planner", func() {
		out, err := vela("project", "move", "e2e-pay/web", "--to", "e2e-risk", "--dry-run")
		Expect(err).Should(Succeed())
		Expect(out).Should(ContainSubstring("Does not fit:"))
		Expect(out).Should(ContainSubstring("environment default: no set e2e-eu in the tenant or the hub"))
		Expect(out).Should(ContainSubstring("Destinations it would lose: spoke/e2e-pay-web\n"))
		p := &v1alpha1.Project{}
		Expect(hub.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-e2e-pay", Name: "web"}, p)).Should(Succeed(), "the project is still in its Tenant")
	})

	It("holds members to sessions under standingGrants false, in their project only", func() {
		sessionsOnly()
		ann := as("e2e-ann", "e2e-devs", "system:authenticated")
		Eventually(func() error {
			return ann.Create(ctx, app(webNS, "standing", "e2e-db"), client.DryRunAll)
		}, time.Minute).Should(Satisfy(apierrors.IsForbidden), "no standing role")

		s, role := assume(ann, "developer")
		Expect(role.Create(ctx, app(webNS, "assumed", "e2e-db"), client.DryRunAll)).Should(Succeed())
		Expect(apierrors.IsForbidden(role.Create(ctx, app(batchNS, "assumed", "e2e-db"), client.DryRunAll))).Should(BeTrue())

		// A comma in a group's name does not make it two groups.
		eve := as("e2e-eve", "visitors,e2e-devs", "system:authenticated")
		theirs := s.DeepCopy()
		theirs.ObjectMeta = metav1.ObjectMeta{Namespace: webNS, GenerateName: "developer-", Annotations: map[string]string{
			sessions.AnnotationUser: "e2e-eve", sessions.AnnotationGroups: sessions.JoinGroups([]string{"visitors,e2e-devs", "system:authenticated"})}}
		Expect(eve.Create(ctx, theirs)).Should(Succeed())
		Eventually(func(g Gomega) accessv1alpha1.SessionPhase {
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(theirs), theirs)).Should(Succeed())
			return theirs.Status.Phase
		}, 2*time.Minute).Should(Equal(accessv1alpha1.SessionDenied))

		Expect(ann.Delete(ctx, s)).Should(MatchError(ContainSubstring("a session is ended, not deleted")))
		end(ann, s, role)

		By("whoever let somebody in sees them out, with no Tenant admin")
		pam := as("e2e-pam", "system:authenticated")
		Expect(hub.Create(ctx, &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "support"}, Spec: accessv1alpha1.AccessRoleSpec{
			Role: "operator", AssumableBy: []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "e2e-devs"}},
			RequireApproval: &accessv1alpha1.Approval{Count: 1, Approvers: []rbacv1.Subject{{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: "e2e-pam"}}}}})).Should(Succeed())
		who := &authnv1.SelfSubjectReview{}
		Expect(ann.Create(ctx, who)).Should(Succeed())
		let := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "support-1", Annotations: map[string]string{
			sessions.AnnotationUser: who.Status.UserInfo.Username, sessions.AnnotationGroups: sessions.JoinGroups(who.Status.UserInfo.Groups)}},
			Spec: accessv1alpha1.AccessSessionSpec{Role: "support", Duration: metav1.Duration{Duration: 15 * time.Minute}, PublicKey: s.Spec.PublicKey}}
		Expect(ann.Create(ctx, let)).Should(Succeed())
		phase := func(c client.Client) func(g Gomega) accessv1alpha1.SessionPhase {
			return func(g Gomega) accessv1alpha1.SessionPhase {
				g.Expect(c.Get(ctx, client.ObjectKeyFromObject(let), let)).Should(Succeed())
				return let.Status.Phase
			}
		}
		Eventually(phase(ann), time.Minute).Should(Equal(accessv1alpha1.SessionPending), func() string { return let.Status.Message })
		pamIs := &authnv1.SelfSubjectReview{}
		Expect(pam.Create(ctx, pamIs)).Should(Succeed())
		Expect(pam.Create(ctx, &accessv1alpha1.AccessApproval{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: "support-1", Annotations: sessions.Requester(pamIs.Status.UserInfo)},
			Spec: accessv1alpha1.AccessApprovalSpec{Session: let.Name, Decision: accessv1alpha1.DecisionApprove}})).Should(Succeed())
		Eventually(phase(pam), time.Minute).Should(Equal(accessv1alpha1.SessionOpen), func() string { return let.Status.Message })
		seeOut := client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"annotations":{"`+accessv1alpha1.AnnotationEnd+`":"e2e-pam"}}}`))
		Expect(pam.Patch(ctx, s, seeOut)).Should(MatchError(ContainSubstring("whoever may approve its role")), "a role that asks nobody")
		Expect(pam.Patch(ctx, let, seeOut)).Should(Succeed())
		Eventually(phase(pam), time.Minute).Should(Equal(accessv1alpha1.SessionEnded))
	})

	It("runs an Operation for whoever is in the role, and a restart for whoever makes it", func() {
		DeferCleanup(func() {
			for _, obj := range readFile("testdata/operation-sessions.yaml") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed())
			}
		})
		applyFile("testdata/operation-sessions.yaml")
		sessionsOnly()
		ann := as("e2e-ann", "e2e-devs", "system:authenticated")
		s, role := assume(ann, "developer")
		account := &authnv1.SelfSubjectReview{}
		Expect(role.Create(ctx, account)).Should(Succeed())
		roleNS, roleName, err := serviceaccount.SplitUsername(account.Status.UserInfo.Username)
		Expect(err).Should(Succeed())

		// The two may do the same, save that only the role may operate on the spoke.
		may := func(name string, who rbacv1.Subject, clusters ...string) {
			GinkgoHelper()
			r := &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Rules: []rbacv1.PolicyRule{
				{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operations"}, Verbs: []string{"create", "get"}},
				{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operations/status"}, Verbs: []string{"patch"}},
				{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operationtemplates"}, ResourceNames: []string{"vela-system.e2e-enter", "vela-system.e2e-enter-held"}, Verbs: []string{access.VerbInvoke}},
				{APIGroups: []string{"cluster.core.oam.dev"}, Resources: []string{"virtualclusters"}, ResourceNames: clusters, Verbs: []string{access.VerbOperate}},
			}}
			b := &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Subjects: []rbacv1.Subject{who},
				RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: name}}
			for _, obj := range []client.Object{r, b} {
				Expect(hub.Create(ctx, obj)).Should(Succeed())
				DeferCleanup(func() { Expect(client.IgnoreNotFound(hub.Delete(ctx, obj))).Should(Succeed()) })
			}
		}
		may("e2e-enter-role", rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: roleNS, Name: roleName}, "local", spokeName)
		may("e2e-enter-kit", rbacv1.Subject{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: "e2e-kit"}, "local")
		kit := as("e2e-kit", "system:authenticated")

		run := func(name, template string) *v2alpha1.Operation {
			GinkgoHelper()
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}, Spec: v2alpha1.OperationSpec{Template: template}}
			Eventually(func() error { return role.Create(ctx, op) }, time.Minute).Should(Succeed())
			DeferCleanup(func() { Expect(client.IgnoreNotFound(hub.Delete(ctx, op))).Should(Succeed()) })
			return op
		}
		// becomes waits for op to be in phase, since it was last restarted by restarter where one is named.
		becomes := func(op *v2alpha1.Operation, phase v2alpha1.OperationPhase, restarter string) string {
			GinkgoHelper()
			var raw []byte
			Eventually(func(g Gomega) {
				g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
				raw, _ = json.Marshal(op.Status.Workflows)
				if restarter != "" {
					g.Expect(op.Status.Restarted).ShouldNot(BeNil())
					g.Expect([]string{op.Status.Restarted.User, op.Status.Restarted.Person}).Should(ContainElement(restarter))
				}
				g.Expect(op.Status.Phase).Should(Equal(phase), "%s %s", op.Status.Message, raw)
			}, 2*time.Minute).Should(Succeed())
			return string(raw)
		}
		entered := func(name string) bool {
			GinkgoHelper()
			err := hub.Get(ctx, client.ObjectKey{Namespace: webNS, Name: name}, &corev1.ConfigMap{})
			Expect(client.IgnoreNotFound(err)).Should(Succeed())
			return err == nil
		}
		forget := func(name string) {
			GinkgoHelper()
			Expect(hub.Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: webNS, Name: name}})).Should(Succeed())
		}
		restart := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Force: true}

		op := run("enter", "e2e-enter")
		becomes(op, v2alpha1.OperationPhaseSucceeded, "")
		Expect(entered("enter")).Should(BeTrue())
		Expect(op.Spec.Invoker.User).Should(Equal(account.Status.UserInfo.Username))
		Expect(op.Spec.Invoker.Person).Should(Equal("e2e-ann"))

		By("somebody else's restart, which has only what they have")
		forget("enter")
		Expect(veloperation.Ask(ctx, kit, op.DeepCopy(), restart)).Should(Succeed())
		Expect(becomes(op, v2alpha1.OperationPhaseFailed, "e2e-kit")).Should(ContainSubstring("e2e-kit may not operate on cluster " + spokeName + " for " + webNS))
		Expect(entered("enter")).Should(BeFalse())
		Expect(op.Spec.Invoker.Person).Should(Equal("e2e-ann"), "who first started it is kept")

		By("a restart from the role")
		Expect(veloperation.Ask(ctx, role, op.DeepCopy(), restart)).Should(Succeed())
		becomes(op, v2alpha1.OperationPhaseSucceeded, "e2e-ann")
		Expect(entered("enter")).Should(BeTrue())

		By("the session ending before the first step")
		held := run("enter-late", "e2e-enter-held")
		becomes(held, v2alpha1.OperationPhaseSuspended, "")
		end(ann, s, role)
		if err := veloperation.Ask(ctx, kit, held.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionResume}); err != nil {
			Expect(err).Should(MatchError(ContainSubstring("Cancelled")), "it is over already")
		}
		becomes(held, v2alpha1.OperationPhaseCancelled, "")
		Expect(held.Status.Message).Should(And(ContainSubstring("e2e-ann"), ContainSubstring("has ended, so it was not run")))
		Expect(entered("enter-late")).Should(BeFalse())
	})
})

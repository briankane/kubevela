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

package tenancy

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/oam-dev/kubevela/pkg/access/roles"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	crdv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

type env struct {
	t      *testing.T
	cfg    *rest.Config
	scheme *runtime.Scheme
	admin  client.Client
	r      *Reconciler
}

func start(t *testing.T) *env {
	t.Helper()
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS not set")
	}
	crds := filepath.Join("..", "..", "..", "charts", "vela-core", "crds")
	te := &envtest.Environment{CRDInstallOptions: envtest.CRDInstallOptions{Paths: []string{
		filepath.Join(crds, "core.oam.dev_tenants.yaml"), filepath.Join(crds, "core.oam.dev_projects.yaml"),
		filepath.Join(crds, "core.oam.dev_tenantblueprints.yaml"), filepath.Join(crds, "core.oam.dev_applications.yaml"),
		filepath.Join(crds, "core.oam.dev_tenantblueprintrevisions.yaml"), filepath.Join(crds, "core.oam.dev_tenantplanes.yaml"), filepath.Join(crds, "core.oam.dev_tenantplanerevisions.yaml"),
		filepath.Join(crds, "core.oam.dev_componentdefinitions.yaml"), filepath.Join(crds, "core.oam.dev_definitionrevisions.yaml"), filepath.Join(crds, "core.oam.dev_resourcetrackers.yaml"),
		filepath.Join(crds, "access.oam.dev_accessroles.yaml"), filepath.Join(crds, "access.oam.dev_accesssessions.yaml"), filepath.Join(crds, "access.oam.dev_accessapprovals.yaml"),
		filepath.Join(crds, "config.oam.dev_configs.yaml"),
		filepath.Join(crds, "core.oam.dev_operations.yaml"), filepath.Join(crds, "core.oam.dev_operationtemplates.yaml"),
	}, ErrorIfPathMissing: true}}
	cfg, err := te.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = te.Stop() })
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = crdv1.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	_ = v1beta1.AddToScheme(s)
	_ = v2alpha1.AddToScheme(s)
	_ = accessv1alpha1.AddToScheme(s)
	_ = configv1alpha1.AddToScheme(s)
	c, err := client.New(cfg, client.Options{Scheme: s})
	if err != nil {
		t.Fatal(err)
	}
	me, err := Whoami(context.Background(), kubernetes.NewForConfigOrDie(cfg))
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, cfg: cfg, scheme: s, admin: c, r: &Reconciler{Client: c, Exempt: append([]string{me}, tenancy.SystemControllers...)}}
}

// as is a client acting as a user in groups.
func (e *env) as(user string, groups ...string) client.Client {
	cfg := rest.CopyConfig(e.cfg)
	cfg.Impersonate = rest.ImpersonationConfig{UserName: user, Groups: append(groups, "system:authenticated")}
	c, err := client.New(cfg, client.Options{Scheme: e.scheme})
	if err != nil {
		e.t.Fatal(err)
	}
	return c
}

func (e *env) reconcile() {
	e.t.Helper()
	for i := 0; i < 3; i++ {
		if _, err := e.r.Reconcile(context.Background(), everything); err != nil {
			e.t.Fatalf("reconcile: %v", err)
		}
	}
}

func (e *env) create(objs ...client.Object) {
	e.t.Helper()
	for _, o := range objs {
		err := e.admin.Create(context.Background(), o)
		if _, isProject := o.(*v1alpha1.Project); isProject && apierrors.IsNotFound(err) {
			// A Tenant's namespace is the controller's to make, a reconcile after the Tenant is written.
			e.reconcile()
			err = e.admin.Create(context.Background(), o)
		}
		if err != nil {
			e.t.Fatalf("create %s: %v", o.GetName(), err)
		}
	}
}

// eventually retries f for a few seconds: RBAC and admission policies take effect a moment after they are written.
func eventually(t *testing.T, what string, f func() error) {
	t.Helper()
	var err error
	for i := 0; i < 50; i++ {
		if err = f(); err == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("%s: %v", what, err)
}

func refused(t *testing.T, what, want string, f func() error) {
	t.Helper()
	eventually(t, what, func() error {
		err := f()
		if err == nil {
			return errString("was allowed")
		}
		if !strings.Contains(err.Error(), want) {
			return errString("refused for another reason: " + err.Error())
		}
		return nil
	})
}

type errString string

func (e errString) Error() string { return string(e) }

func group(n string) rbacv1.Subject {
	return rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.GroupKind, Name: n}
}

func role(name string) *rbacv1.ClusterRole {
	return &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"},
		APIGroups: []string{"core.oam.dev"}, Resources: []string{"componentdefinitions"}, ResourceNames: []string{"vela-system." + name}}}}
}

func (e *env) bindings(ns string) map[string]string {
	var l rbacv1.RoleBindingList
	if err := e.admin.List(context.Background(), &l, client.InNamespace(ns), client.MatchingLabels{tenancy.LabelManaged: "true"}); err != nil {
		e.t.Fatal(err)
	}
	out := map[string]string{}
	for _, b := range l.Items {
		var who []string
		for _, s := range b.Subjects {
			who = append(who, s.Name)
		}
		sort.Strings(who)
		out[b.Name] = strings.Join(who, ",")
	}
	return out
}

// project gets a Project by <tenant>/<project>.
func (e *env) project(ref string) *v1alpha1.Project {
	var p v1alpha1.Project
	t, name, _ := strings.Cut(ref, "/")
	if err := e.admin.Get(context.Background(), client.ObjectKey{Namespace: tenancy.TenantNamespace(t), Name: name}, &p); err != nil {
		e.t.Fatal(err)
	}
	return &p
}

// deploy makes a project's destination as an Application's first dispatch there does, and reconciles.
func (e *env) deploy(ref, cluster, ns string) {
	e.t.Helper()
	if err := tenancy.MakeDestination(context.Background(), e.admin, tenancy.Membership{Project: e.project(ref)}, cluster, ns); err != nil {
		e.t.Fatalf("deploying %s to %s/%s: %v", ref, cluster, ns, err)
	}
	e.reconcile()
}

func (e *env) namespace(name string) *corev1.Namespace {
	var ns corev1.Namespace
	if err := e.admin.Get(context.Background(), client.ObjectKey{Name: name}, &ns); err != nil {
		e.t.Fatal(err)
	}
	return &ns
}

func TestTenantController(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.create(role("vela:definitions:standard"), role("vela:definitions:category:database"), role("vela:definitions:privileged"))
	e.create(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: group("acme-platform")}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme",
			Admins:  []v1alpha1.TenantAdmin{{Subject: group("payments-leads")}},
			Ceiling: []string{"vela:definitions:standard", "vela:definitions:category:database"}, Grants: []string{"vela:definitions:standard"},
			Members: []v1alpha1.Member{{Subject: group("payments-oncall"), Role: v1alpha1.ProjectRoleViewer}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}, Spec: v1alpha1.TenantSpec{Parent: "acme",
			Admins: []v1alpha1.TenantAdmin{{Subject: group("risk-leads")}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			Members: []v1alpha1.Member{{Subject: group("api-admins"), Role: v1alpha1.ProjectRoleAdmin}, {Subject: group("api-devs"), Role: v1alpha1.ProjectRoleDeveloper}},
			Grants:  []string{"vela:definitions:category:database", "vela:definitions:privileged"}, Envs: []string{"payments-api"}}},
	)
	e.reconcile()

	t.Run("namespace, identity and bindings", func(t *testing.T) {
		ns := e.namespace("payments-api")
		if ns.Labels[tenancy.LabelTenant] != "payments" {
			t.Errorf("namespace label %v", ns.Labels)
		}
		var sa corev1.ServiceAccount
		if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: "vela-project"}, &sa); err != nil {
			t.Errorf("vela-project ServiceAccount: %v", err)
		}
		got := e.bindings("payments-api")
		for name, who := range map[string]string{
			"vela-project-admin": "acme-platform,api-admins,payments-leads", "vela-project-developer": "api-devs",
			"vela-project-viewer": "payments-oncall", "vela:definitions:category:database": "vela-project", "vela:envs:payments-api": "vela-project",
		} {
			if got[name] != who {
				t.Errorf("binding %s: got %q, want %q", name, got[name], who)
			}
		}
		if _, ok := got["vela:definitions:privileged"]; ok {
			t.Error("a grant outside the ceiling is withheld")
		}
		p := e.project("payments/api")
		if p.Status.Phase != v1alpha1.NamespaceReady || p.Status.Namespace != "payments-api" {
			t.Errorf("status %+v", p.Status)
		}
		if c := findCondition(p.Status.Conditions, "OutsideCeiling"); c == nil || c.Status != metav1.ConditionTrue || !strings.Contains(c.Message, "vela:definitions:privileged") {
			t.Errorf("OutsideCeiling condition %+v", c)
		}
	})

	t.Run("a local env gets its namespace and the project's binding", func(t *testing.T) {
		tn := &v1alpha1.Tenant{}
		if err := e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, tn); err != nil {
			t.Fatal(err)
		}
		tn.Spec.AllowedDestinations = []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-*"}}}
		if err := e.admin.Update(ctx, tn); err != nil {
			t.Fatal(err)
		}
		p := e.project("payments/api")
		p.Spec.AllowedDestinations = []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-api-dev"}}}
		if err := e.admin.Update(ctx, p); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
		e.deploy("payments/api", "local", "payments-api-dev")
		e.namespace("payments-api-dev")
		if got := e.bindings("payments-api-dev")[tenancy.DestinationBinding("payments-api")]; got != "vela-project" {
			t.Errorf("deployer binding in payments-api-dev: %q", got)
		}
	})

	t.Run("definitions of a kind taken away are listed on the project and its Tenant", func(t *testing.T) {
		tenant := func() *v1alpha1.Tenant {
			tn := &v1alpha1.Tenant{}
			if err := e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, tn); err != nil {
				t.Fatal(err)
			}
			return tn
		}
		listed := func() bool {
			e.reconcile()
			c := findCondition(e.project("payments/api").Status.Conditions, "OutsideCeiling")
			onProject := c != nil && strings.Contains(c.Message, "its own checkout is not used")
			onTenant := slices.ContainsFunc(tenant().Status.OutsideCeiling, func(o v1alpha1.ObjectProblem) bool {
				return o.Name == "api" && strings.Contains(o.Reason, "its own checkout is not used")
			})
			if onProject != onTenant {
				t.Errorf("project says %v, Tenant says %v", onProject, onTenant)
			}
			return onTenant
		}
		e.create(&v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "checkout"}})
		if listed() {
			t.Error("every kind is allowed")
		}
		narrow := func(kinds ...v1alpha1.LocalDefinitionKind) {
			tn := tenant()
			tn.Spec.LocalDefinitions = kinds
			if err := e.admin.Update(ctx, tn); err != nil {
				t.Fatal(err)
			}
		}
		narrow("trait")
		if !listed() {
			t.Error("components were taken away")
		}
		narrow()
		if listed() {
			t.Error("and given back")
		}
	})

	t.Run("project admins edit description and members only", func(t *testing.T) {
		projectAdmin := e.as("pat", "api-admins")
		eventually(t, "project admin edits the description", func() error {
			p := e.project("payments/api")
			p.Spec.Description = "Payments public API"
			return projectAdmin.Update(ctx, p)
		})
		refused(t, "project admin widens the grants", "only Tenant payments's admins", func() error {
			p := e.project("payments/api")
			p.Spec.Grants = append(p.Spec.Grants, "vela:definitions:standard")
			return projectAdmin.Update(ctx, p)
		})
		eventually(t, "tenant admin changes the grants", func() error {
			p := e.project("payments/api")
			p.Spec.Grants = []string{"vela:definitions:category:database"}
			return e.as("lee", "payments-leads").Update(ctx, p)
		})
	})

	t.Run("a tenant's admins run its people; what it may reach is the level above's", func(t *testing.T) {
		tenant := func(name string) *v1alpha1.Tenant {
			var tn v1alpha1.Tenant
			if err := e.admin.Get(ctx, client.ObjectKey{Name: name}, &tn); err != nil {
				t.Fatal(err)
			}
			return &tn
		}
		lee := e.as("lee", "payments-leads")
		eventually(t, "payments' admin adds a member", func() error {
			tn := tenant("payments")
			tn.Spec.Members = append(tn.Spec.Members, v1alpha1.Member{Subject: group("payments-new"), Role: v1alpha1.ProjectRoleDeveloper})
			return lee.Update(ctx, tn)
		})
		eventually(t, "payments' admin adds an admin", func() error {
			tn := tenant("payments")
			tn.Spec.Admins = append(tn.Spec.Admins, v1alpha1.TenantAdmin{Subject: group("payments-deputies")})
			return lee.Update(ctx, tn)
		})
		eventually(t, "payments' admin chooses what its projects get", func() error {
			tn := tenant("payments")
			tn.Spec.Grants = []string{"vela:definitions:standard", "vela:definitions:category:database", "vela:definitions:privileged"}
			return lee.Update(ctx, tn)
		})
		e.reconcile()
		for role, want := range map[string]bool{"vela:definitions:category:database": true, "vela:definitions:privileged": false} {
			err := e.admin.Get(ctx, client.ObjectKey{Name: tenancy.TenantGrantBinding("payments", role)}, &rbacv1.ClusterRoleBinding{})
			if (err == nil) != want {
				t.Errorf("%s bound: %v, want %v, as payments' ceiling holds it", role, err == nil, want)
			}
		}
		refused(t, "payments' admin raises its own ceiling", "acme's admins", func() error {
			tn := tenant("payments")
			tn.Spec.Ceiling = append(tn.Spec.Ceiling, "vela:definitions:privileged")
			return lee.Update(ctx, tn)
		})
		refused(t, "payments' admin loosens its own session rules", "acme's admins", func() error {
			tn := tenant("payments")
			tn.Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{v1alpha1.ProjectRoleAdmin: {}}
			return lee.Update(ctx, tn)
		})
		eventually(t, "acme's admin changes payments' grants", func() error {
			tn := tenant("payments")
			tn.Spec.Grants = []string{"vela:definitions:standard", "vela:definitions:category:database"}
			return e.as("ada", "acme-platform").Update(ctx, tn)
		})
		refused(t, "acme's admin changes acme's own ceiling", "only a hub admin", func() error {
			tn := tenant("acme")
			tn.Spec.Ceiling = []string{"vela:definitions:privileged"}
			return e.as("ada", "acme-platform").Update(ctx, tn)
		})
	})

	t.Run("the Platform Tenant holds the system namespace, and only hub admins choose its people", func(t *testing.T) {
		platform := tenancy.PlatformTenant()
		hub := e.as("hub", "system:masters")
		get := func() *v1alpha1.Tenant {
			var tn v1alpha1.Tenant
			if err := e.admin.Get(ctx, client.ObjectKey{Name: platform}, &tn); err != nil {
				t.Fatal(err)
			}
			return &tn
		}
		e.reconcile()
		eventually(t, "KubeVela writes the Platform Tenant and binds the system namespace to it", func() error {
			var tn v1alpha1.Tenant
			if err := e.admin.Get(ctx, client.ObjectKey{Name: platform}, &tn); err != nil {
				return err
			}
			if tn.Annotations[tenancy.AnnotationAlias] != "Platform" || tn.Spec.Parent != "" {
				return fmt.Errorf("platform tenant is %+v", tn.ObjectMeta)
			}
			if label := e.namespace(platform).Labels[tenancy.LabelTenant]; label != platform {
				return fmt.Errorf("namespace %s is labelled for %q", platform, label)
			}
			return nil
		})
		eventually(t, "a hub admin names the Platform's admins", func() error {
			tn := get()
			tn.Spec.Admins = []v1alpha1.TenantAdmin{{Subject: group("acme-platform")}}
			return hub.Update(ctx, tn)
		})
		ada := e.as("ada", "acme-platform")
		e.reconcile()
		eventually(t, "the Platform's admin may update it", func() error { return ada.Update(ctx, get()) })
		refused(t, "the Platform's own admin adds a member", "only a hub admin", func() error {
			tn := get()
			tn.Spec.Members = append(tn.Spec.Members, v1alpha1.Member{Subject: group("friends"), Role: v1alpha1.ProjectRoleAdmin})
			return ada.Update(ctx, tn)
		})
		refused(t, "anyone deletes the Platform Tenant", "stay while KubeVela runs", func() error {
			return hub.Delete(ctx, get())
		})
		refused(t, "anyone deletes the system namespace's Project", "stay while KubeVela runs", func() error {
			return hub.Delete(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: platform, Name: platform}})
		})
		refused(t, "a Tenant takes a reserved name", "are reserved", func() error {
			return hub.Create(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "vela-tools"}})
		})
		refused(t, "a Tenant goes under the Platform", "nothing goes under the Platform", func() error {
			return hub.Create(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "sneaky"}, Spec: v1alpha1.TenantSpec{Parent: platform}})
		})
		refused(t, "another Project joins the Platform", "holds only the "+platform+" Project", func() error {
			return hub.Create(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: platform, Name: "sneaky"}, Spec: v1alpha1.ProjectSpec{Namespace: "sneaky"}})
		})
		refused(t, "a hub admin takes the Platform's grant away", "stays in the Platform Tenant's grants", func() error {
			tn := get()
			tn.Spec.Grants = nil
			return hub.Update(ctx, tn)
		})
		refused(t, "a hub admin narrows the Platform's role", "written by KubeVela", func() error {
			role := rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: roles.RoleSystem, Labels: map[string]string{"access.oam.dev/managed": "true"}},
				Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"*"}}}}
			if err := e.admin.Create(ctx, &role); err != nil && !apierrors.IsAlreadyExists(err) {
				return err
			}
			role.Rules = nil
			return hub.Update(ctx, &role)
		})
		eventually(t, "a hub admin restores what it was", func() error {
			tn := get()
			tn.Spec.Admins = nil
			return hub.Update(ctx, tn)
		})
	})

	t.Run("the guards", func(t *testing.T) {
		hub := e.as("hub", "system:masters")
		refused(t, "hand edit of the namespace label", "labels are the Tenant controller's", func() error {
			ns := e.namespace("payments-api")
			ns.Labels[tenancy.LabelTenant] = "risk"
			return hub.Update(ctx, ns)
		})
		refused(t, "hand edit of a managed binding", "written by KubeVela", func() error {
			var b rbacv1.RoleBinding
			if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: "vela-project-viewer"}, &b); err != nil {
				return err
			}
			b.Subjects = append(b.Subjects, group("everyone"))
			return hub.Update(ctx, &b)
		})
		refused(t, "binding the project's identity by hand", "come from its Tenant", func() error {
			return hub.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "sneaky"},
				RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "vela:definitions:privileged"},
				Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "payments-api", Name: "vela-project"}}})
		})
		refused(t, "a tenant admin creating a top-level tenant", "hub admin", func() error {
			return e.as("lee", "payments-leads").Create(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "rogue"}})
		})
	})

	t.Run("each Tenant has its own Projects and namespace", func(t *testing.T) {
		e.reconcile()
		if l := e.namespace("vela-tenant-risk").Labels[tenancy.LabelTenantNamespace]; l != "risk" {
			t.Errorf("risk's own namespace is labelled %q", l)
		}
		eventually(t, "risk's admin creates its own api project", func() error {
			return e.as("rae", "risk-leads").Create(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "api"}})
		})
		refused(t, "risk's admin creates a project in payments", "cannot create resource", func() error {
			return e.as("rae", "risk-leads").Create(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "x"}})
		})
		refused(t, "a Project outside a Tenant namespace", "lives in its Tenant's namespace", func() error {
			return e.as("hub", "system:masters").Create(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "x"}})
		})
		e.reconcile()
		if p := e.project("risk/api"); p.Status.Namespace != "risk-api" || e.namespace("risk-api").Labels[tenancy.LabelTenant] != "risk" {
			t.Errorf("risk/api's namespace %+v", p.Status)
		}
		if e.project("payments/api").Status.Namespace != "payments-api" {
			t.Error("payments/api keeps its own")
		}
		if err := e.admin.Delete(ctx, e.project("risk/api")); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
	})

	t.Run("two projects whose names derive one namespace", func(t *testing.T) {
		e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api-v2"}})
		e.reconcile()
		e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments-api"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}})
		e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments-api", Name: "v2"}})
		e.reconcile()
		p := e.project("payments-api/v2")
		if c := findCondition(p.Status.Conditions, "Ready"); p.Status.Phase != v1alpha1.NamespaceConflict || c == nil || !strings.Contains(c.Message, "payments/api-v2") {
			t.Errorf("the later one waits, naming the holder: %+v", p.Status)
		}
		if l := e.namespace("payments-api-v2").Labels[tenancy.LabelTenant]; l != "payments" {
			t.Errorf("the holder keeps it: %q", l)
		}
		for _, ref := range []string{"payments-api/v2", "payments/api-v2"} {
			if err := e.admin.Delete(ctx, e.project(ref)); err != nil {
				t.Fatal(err)
			}
		}
		e.reconcile()
	})

	t.Run("moving a project", func(t *testing.T) {
		moved := func() *v1alpha1.Project {
			p := e.project("payments/api")
			spec := *p.Spec.DeepCopy()
			spec.Namespace = "payments-api"
			return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "api",
				Annotations: map[string]string{tenancy.AnnotationMovedFrom: "payments"}}, Spec: spec}
		}
		refused(t, "risk's admin takes the project", "admin of both Tenants", func() error {
			return e.as("rae", "risk-leads").Create(ctx, moved())
		})
		// The project deploys to payments-api-dev, so risk has to allow it.
		risk := &v1alpha1.Tenant{}
		if err := e.admin.Get(ctx, client.ObjectKey{Name: "risk"}, risk); err != nil {
			t.Fatal(err)
		}
		risk.Spec.AllowedDestinations = []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-*"}}}
		if err := e.admin.Update(ctx, risk); err != nil {
			t.Fatal(err)
		}
		eventually(t, "acme's admin moves it", func() error {
			return e.as("ada", "acme-platform").Create(ctx, moved())
		})
		e.reconcile()
		if l := e.namespace("payments-api").Labels[tenancy.LabelTenant]; l != "risk" {
			t.Errorf("label after the move %q", l)
		}
		got := e.bindings("payments-api")
		if got["vela-project-admin"] != "acme-platform,api-admins,risk-leads" {
			t.Errorf("admins after the move %q", got["vela-project-admin"])
		}
		if _, ok := got["vela-project-viewer"]; ok {
			t.Error("payments' viewers no longer reach it")
		}
		if got["vela:definitions:category:database"] != "vela-project" {
			t.Errorf("the project's own grant stays: %q", got["vela:definitions:category:database"])
		}
		if p := e.project("risk/api"); p.Status.Namespace != "payments-api" || p.Status.Phase != v1alpha1.NamespaceReady {
			t.Errorf("the new Project holds the namespace: %+v", p.Status)
		}
		var old v1alpha1.Project
		if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, &old); err == nil {
			t.Error("the old Project is gone")
		}
		if e.namespace("payments-api").Labels[tenancy.LabelRetired] == "true" {
			t.Error("a move is not a removal: the namespace is not retired")
		}
	})

	t.Run("an existing namespace needs a hub admin", func(t *testing.T) {
		e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "legacy"}})
		legacy := func() *v1alpha1.Project {
			return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "legacy"}, Spec: v1alpha1.ProjectSpec{Namespace: "legacy"}}
		}
		refused(t, "a Tenant admin adopts", "a hub admin sets it", func() error {
			return e.as("lee", "payments-leads").Create(ctx, legacy())
		})
		refused(t, "a hub admin adopts a reserved name", "reserved", func() error {
			p := legacy()
			p.Spec.Namespace = "vela-thing"
			return e.as("hub", "system:masters").Create(ctx, p)
		})
		eventually(t, "a hub admin adopts", func() error {
			return e.as("hub", "system:masters").Create(ctx, legacy())
		})
		e.reconcile()
		if p := e.project("payments/legacy"); p.Status.Phase != v1alpha1.NamespaceReady || p.Status.Namespace != "legacy" {
			t.Errorf("adopted %+v", p.Status)
		}
	})

	t.Run("removing a project retires its namespace", func(t *testing.T) {
		if err := e.admin.Delete(ctx, e.project("payments/legacy")); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
		var tn v1alpha1.Tenant
		_ = e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, &tn)
		if !slices.Contains(tn.Status.Retired, "legacy") {
			t.Errorf("an adopted namespace is held on its Tenant: %v", tn.Status.Retired)
		}
		if ns := e.namespace("legacy"); ns.Labels[tenancy.LabelRetired] != "" {
			t.Errorf("and not labelled: %v", ns.Labels)
		}
		if got := e.bindings("legacy"); len(got) != 0 {
			t.Errorf("bindings left in a retired namespace: %v", got)
		}
		var p v1alpha1.Project
		if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: "legacy"}, &p); err == nil {
			t.Error("the Project is gone once its namespace is retired")
		}
	})
}

func findCondition(cs []metav1.Condition, t string) *metav1.Condition {
	for i := range cs {
		if cs[i].Type == t {
			return &cs[i]
		}
	}
	return nil
}

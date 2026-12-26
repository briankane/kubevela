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
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestProjectEnvironments(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	inShop := func(name string, spec v1alpha1.ProjectSpec) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: name}, Spec: spec}
	}
	e.reconcile()
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "shop"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: group("shop-leads")}}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "dev"}},
		inShop("web", v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: group("web-leads"), Role: v1alpha1.ProjectRoleAdmin}}}))
	e.reconcile()
	hub, lead, pat := e.as("hub", "system:masters"), e.as("lee", "shop-leads"), e.as("pat", "web-leads")
	change := func(c client.Client, f func(*v1alpha1.ProjectSpec)) func() error {
		return func() error {
			p := e.project("shop/web")
			f(&p.Spec)
			return c.Update(ctx, p)
		}
	}
	envs := func(list ...v1alpha1.ProjectEnvironment) func(*v1alpha1.ProjectSpec) {
		return func(s *v1alpha1.ProjectSpec) { s.Environments = list }
	}
	prod := v1alpha1.ProjectEnvironment{Name: "prod"}
	adopted := v1alpha1.ProjectEnvironment{Name: "dev", Namespace: "dev"}
	elsewhere := v1alpha1.ProjectEnvironment{Name: "qa", AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"other"}}}}

	eventually(t, "a project admin adds an environment under the project's name", change(pat, envs(prod)))
	refused(t, "a project admin still may not grant", "only Tenant shop's admins", change(pat, func(s *v1alpha1.ProjectSpec) { s.Clusters = []string{"prod-eu"} }))
	for who, c := range map[string]client.Client{"project admin": pat, "Tenant admin": lead} {
		refused(t, "a "+who+" adopts a namespace", "a hub admin sets", change(c, envs(prod, adopted)))
		refused(t, "a "+who+" points one outside the name", "a hub admin sets", change(c, envs(prod, elsewhere)))
	}
	refused(t, "a hub admin adopts a reserved namespace", "reserved", change(hub, envs(prod, v1alpha1.ProjectEnvironment{Name: "sys", Namespace: "kube-system"})))
	refused(t, "a name too long for a namespace", "63 characters", change(pat, envs(prod, v1alpha1.ProjectEnvironment{Name: "a123456789012345678901234567890123456789012345678901234567"})))
	eventually(t, "a hub admin adopts one", change(hub, envs(prod, adopted)))
	eventually(t, "a project admin edits beside the adopted one", change(pat, envs(prod, adopted, v1alpha1.ProjectEnvironment{Name: "admin"})))
	refused(t, "a project admin repoints the adopted one", "a hub admin sets", change(pat, envs(prod, v1alpha1.ProjectEnvironment{Name: "dev", Namespace: "default"})))

	is := func(ref, env, ns string, phase v1alpha1.NamespacePhase) {
		t.Helper()
		for _, s := range e.project(ref).Status.Environments {
			if s.Name == env {
				if s.Namespace != ns || s.Phase != phase {
					t.Errorf("%s %s: got %s %s, want %s %s", ref, env, s.Namespace, s.Phase, ns, phase)
				}
				return
			}
		}
		t.Errorf("%s reports no environment %s: %+v", ref, env, e.project(ref).Status.Environments)
	}
	e.reconcile()
	is("shop/web", "default", "shop-web", v1alpha1.NamespaceReady)
	is("shop/web", "prod", "shop-web-prod", v1alpha1.NamespaceReady)
	is("shop/web", "dev", "dev", v1alpha1.NamespaceReady)
	is("shop/web", "admin", "shop-web-admin", v1alpha1.NamespaceReady)

	e.deploy("shop/web", "local", "shop-web-admin")

	// shop/web's environment admin and the project shop/web-admin would share a namespace: the first keeps it.
	e.create(inShop("web-admin", v1alpha1.ProjectSpec{}))
	e.reconcile()
	if p := e.project("shop/web-admin"); p.Status.Phase != v1alpha1.NamespaceConflict {
		t.Errorf("web-admin is %s, want Conflict", p.Status.Phase)
	}
	if l := e.namespace("shop-web-admin").Labels; l[tenancy.LabelProject] != "web" {
		t.Errorf("the namespace is still the environment's: %v", l)
	}

	// The other way about: an older Project does not take a newer one's namespace by adding an environment.
	e.create(inShop("web-qa", v1alpha1.ProjectSpec{}))
	e.reconcile()
	eventually(t, "web adds qa", change(pat, envs(prod, adopted, v1alpha1.ProjectEnvironment{Name: "qa"})))
	e.reconcile()
	is("shop/web", "qa", "shop-web-qa", v1alpha1.NamespaceConflict)
	if p := e.project("shop/web-qa"); p.Status.Phase != v1alpha1.NamespaceReady {
		t.Errorf("web-qa is %s, want Ready", p.Status.Phase)
	}
	// Taking admin out of web leaves its namespace, and what runs there, for a hub admin to hand on.
	if p := e.project("shop/web-admin"); p.Status.Phase != v1alpha1.NamespacePending || len(e.bindings("shop-web-admin")) != 0 {
		t.Errorf("web-admin is %s with %v after the environment went, want Pending and nothing bound", p.Status.Phase, e.bindings("shop-web-admin"))
	}

}

// mergingClient reads as the multicluster client does from another cluster: into the object as it stands, so labels
// already on it stay beside those read.
type mergingClient struct{ client.Client }

func (c mergingClient) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	before := obj.GetLabels()
	if err := c.Client.Get(ctx, key, obj, opts...); err != nil {
		return err
	}
	read := obj.GetLabels()
	for k, v := range read {
		if before != nil {
			before[k] = v
		}
	}
	if before != nil {
		obj.SetLabels(before)
	}
	return nil
}

func TestEnvironmentNamespaces(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.reconcile()
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "shop"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "shop-web-old"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "elsewhere"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "web"}, Spec: v1alpha1.ProjectSpec{
			Members: []v1alpha1.Member{{Subject: group("web-devs"), Role: v1alpha1.ProjectRoleDeveloper}},
			Environments: []v1alpha1.ProjectEnvironment{
				{Name: "prod"}, {Name: "old"}, {Name: "moved-in", Namespace: "elsewhere"}},
			Targets: []v1alpha1.Target{{Name: "live", Environment: "prod"}}}})
	e.reconcile()

	hub := e.as("hub", "system:masters")
	for kind, ns := range map[string]string{"Tenant": "", "Project": "vela-tenant-shop"} {
		bare := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v1alpha1", "kind": kind, "metadata": map[string]interface{}{"name": "bare", "namespace": ns}}}
		if ns == "" {
			bare.SetNamespace("")
		}
		if err := hub.Create(ctx, bare); err != nil {
			t.Errorf("a %s with no spec: %v", kind, err)
		}
	}
	if err := e.admin.Get(ctx, client.ObjectKey{Name: "shop-web-prod"}, &corev1.Namespace{}); err == nil {
		t.Error("nothing is deployed to prod yet, so it has no namespace")
	}
	deploy := func(cluster, ns string) error {
		return tenancy.MakeDestination(ctx, e.admin, tenancy.Membership{Project: e.project("shop/web")}, cluster, ns)
	}
	for i := 0; i < 2; i++ {
		if err := deploy("local", "shop-web-prod"); err != nil {
			t.Fatalf("deploy %d: %v", i, err)
		}
	}
	if err := deploy("local", "never-granted"); err != nil || e.admin.Get(ctx, client.ObjectKey{Name: "never-granted"}, &corev1.Namespace{}) == nil {
		t.Errorf("a namespace that is no destination was made: %v", err)
	}
	if _, ok := e.bindings("shop-web-prod")[tenancy.DestinationBinding("shop-web")]; !ok {
		t.Error("the project is let in with the namespace")
	}
	e.reconcile()
	is := func(ns string, want map[string]string) {
		t.Helper()
		got := e.namespace(ns).Labels
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s label %s: got %q, want %q in %v", ns, k, got[k], v, got)
			}
		}
	}
	is("shop-web-prod", map[string]string{tenancy.LabelTenant: "shop", tenancy.LabelProject: "web", tenancy.LabelEnvironment: "prod", tenancy.LabelProjectPrefix + "shop-web": "shop"})
	is("shop-web", map[string]string{tenancy.LabelTenant: "shop", tenancy.LabelProject: "web", tenancy.LabelEnvironment: "default", tenancy.LabelProjectPrefix + "shop-web": "shop"})

	// Shared with a project of another Tenant: its label comes with the grant and goes with it.
	shared := []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"shop-web-prod"}}}
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: shared}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "scan"}, Spec: v1alpha1.ProjectSpec{AllowedDestinations: shared}})
	e.reconcile()
	is("shop-web-prod", map[string]string{tenancy.LabelTenant: "shop", tenancy.LabelProject: "web", tenancy.LabelProjectPrefix + "shop-web": "shop", tenancy.LabelProjectPrefix + "risk-scan": "risk"})
	scan := e.project("risk/scan")
	scan.Spec.AllowedDestinations = nil
	if err := e.admin.Update(ctx, scan); err != nil {
		t.Fatal(err)
	}
	e.reconcile()
	is("shop-web-prod", map[string]string{tenancy.LabelProject: "web", tenancy.LabelProjectPrefix + "risk-scan": ""})

	for ns, bound := range map[string]bool{"shop-web-prod": true, "elsewhere": true, "shop-web-old": false} {
		if _, ok := e.bindings(ns)[tenancy.DestinationBinding("shop-web")]; ok != bound {
			t.Errorf("deploy binding in %s: got %v, want %v", ns, ok, bound)
		}
	}
	if len(e.namespace("shop-web-old").Labels) > 1 {
		t.Errorf("a namespace that was there is left alone: %v", e.namespace("shop-web-old").Labels)
	}
	if len(e.namespace("elsewhere").Labels) > 1 {
		t.Errorf("an adopted one is left alone: %v", e.namespace("elsewhere").Labels)
	}
	p := e.project("shop/web")
	if got := strings.Join(p.Status.Destinations, ","); got != "local/elsewhere,local/shop-web-prod" {
		t.Errorf("destinations %s", got)
	}
	if info := (tenancy.Membership{Project: p, Chain: []*v1alpha1.Tenant{{ObjectMeta: metav1.ObjectMeta{Name: "shop"}}}}).Info().Project.Environments; info["prod"].Namespace != "shop-web-prod" ||
		strings.Join(info["prod"].Clusters, ",") != "local" || info["old"].Namespace != "" {
		t.Errorf("what a render is told of its environments: %+v", info)
	}
	if len(p.Status.Targets) != 1 || strings.Join(p.Status.Targets[0].Destinations, ",") != "local/shop-web-prod" {
		t.Errorf("targets %+v", p.Status.Targets)
	}
	for _, s := range p.Status.Environments {
		if s.Name == "old" && (s.Phase != v1alpha1.NamespaceConflict || !strings.Contains(s.Message, "a hub admin adopts it")) {
			t.Errorf("the refusal says what to do: %+v", s)
		}
	}
	if len(e.namespace("elsewhere").Labels) > 1 {
		t.Errorf("an adopted namespace is written only when asked: %v", e.namespace("elsewhere").Labels)
	}
	p = e.project("shop/web")
	for i := range p.Spec.Environments {
		if p.Spec.Environments[i].Name == "moved-in" {
			p.Spec.Environments[i].Adoption = &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{"tenant.oam.dev/*"}}}
		}
	}
	if err := e.admin.Update(ctx, p); err != nil {
		t.Fatal(err)
	}
	e.reconcile()
	is("elsewhere", map[string]string{tenancy.LabelTenant: "shop", tenancy.LabelProject: "web", tenancy.LabelEnvironment: "moved-in", tenancy.LabelProjectPrefix + "shop-web": "", tenancy.LabelManaged: ""})
	p = e.project("shop/web")
	if got := e.bindings("elsewhere"); got[tenancy.ProjectRoleName(v1alpha1.ProjectRoleDeveloper)] != "web-devs" || got[tenancy.RoleDeployer] != "vela-project" {
		t.Errorf("the project's people and identity work in a hub namespace its environment adopted: %v", got)
	}
	if m, err := tenancy.Lookup(ctx, e.admin, "elsewhere"); err != nil || !m.IsProject() || m.Project.Name != "web" || m.Subject().User != "system:serviceaccount:shop-web:vela-project" {
		t.Errorf("elsewhere is %+v, %v", m.Project, err)
	}
	refused(t, "someone labels a namespace into an environment", "labels are the Tenant controller's", func() error {
		ns := e.namespace("shop-web-old")
		ns.Labels = map[string]string{tenancy.LabelEnvironment: "old"}
		return e.as("hub", "system:masters").Update(ctx, ns)
	})

	// The same on any cluster, read as the multicluster client reads another: what is there is refused, what is not is
	// left for the first deploy, and one made since the last look is refused then.
	plan := tenancy.Plan{Projects: map[string]*tenancy.ProjectResult{"shop-web": {Destinations: []string{"spoke/shop-web-qa", "spoke/shop-web-old", "other/shop-web-x"},
		EnvironmentDestinations: map[string][]string{"qa": {"spoke/shop-web-qa"}, "old": {"spoke/shop-web-old"}, "x": {"other/shop-web-x"}}}}}
	no, absent, err := (&Reconciler{Client: mergingClient{e.admin}}).ownOn(ctx, "spoke", &loaded{projects: map[string]*v1alpha1.Project{"shop-web": p}}, plan)
	if err != nil || len(no) != 1 || no[0].namespace != "shop-web-old" || !strings.Contains(no[0].why, "cluster spoke") {
		t.Errorf("refused %+v, %v", no, err)
	}
	if len(absent) != 1 || !absent["shop-web-qa"] {
		t.Errorf("absent %v", absent)
	}
	p = e.project("shop/web")
	p.Status.Destinations = append(p.Status.Destinations, "local/shop-web-old")
	p.Status.Environments = append(p.Status.Environments, v1alpha1.EnvironmentStatus{Name: "late", Namespace: "shop-web-old", Phase: v1alpha1.NamespaceReady, Destinations: []string{"local/shop-web-old"}})
	if err := e.admin.Status().Update(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := deploy("local", "shop-web-old"); err == nil || !strings.Contains(err.Error(), "a hub admin adopts it") {
		t.Errorf("deploying into someone else's namespace: %v", err)
	}
}

// A move hands over what the old Project held, and nothing else.
func TestMoveTakesOnlyWhatWasHeld(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	tenant := func(name string) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: group("both")}}}}
	}
	in := func(tenant, name, from string, spec v1alpha1.ProjectSpec) *v1alpha1.Project {
		p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + tenant, Name: name}, Spec: spec}
		if from != "" {
			p.Annotations = map[string]string{tenancy.AnnotationMovedFrom: from}
		}
		return p
	}
	dev := v1alpha1.ProjectEnvironment{Name: "dev", Namespace: "dev"}
	e.reconcile()
	e.create(tenant("shop"), tenant("risk"))
	for _, ns := range []string{"dev", "victim", "victim-env"} {
		e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})
	}
	e.create(in("shop", "web", "", v1alpha1.ProjectSpec{Environments: []v1alpha1.ProjectEnvironment{dev, {Name: "prod"}}}))
	e.reconcile()
	both := e.as("bo", "both")

	eventually(t, "an admin of both writes moves of nothing", func() error {
		return both.Create(ctx, in("risk", "grab", "shop", v1alpha1.ProjectSpec{Namespace: "victim"}))
	})
	if err := both.Create(ctx, in("risk", "grabenv", "shop", v1alpha1.ProjectSpec{Environments: []v1alpha1.ProjectEnvironment{{Name: "x", Namespace: "victim-env"}}})); err != nil {
		t.Fatal(err)
	}
	e.reconcile()
	if p := e.project("risk/grab"); p.Status.Phase == v1alpha1.NamespaceReady || len(e.bindings("victim")) != 0 {
		t.Errorf("a move took a namespace no project held: %+v, %v", p.Status, e.bindings("victim"))
	}
	for _, s := range e.project("risk/grabenv").Status.Environments {
		if s.Name == "x" && s.Phase == v1alpha1.NamespaceReady {
			t.Errorf("a move took an environment no project held: %+v", s)
		}
	}
	refused(t, "it then drops the annotation", "a hub admin", func() error {
		p := e.project("risk/grab")
		p.Annotations = nil
		return both.Update(ctx, p)
	})
	refused(t, "a later edit claims to be a move", "a hub admin sets", func() error {
		p := e.project("shop/web")
		p.Annotations = map[string]string{tenancy.AnnotationMovedFrom: "risk"}
		p.Spec.Environments = append(p.Spec.Environments, v1alpha1.ProjectEnvironment{Name: "x", Namespace: "victim-env"})
		return both.Update(ctx, p)
	})

	if err := both.Create(ctx, in("risk", "web", "shop", v1alpha1.ProjectSpec{Namespace: "shop-web",
		Environments: []v1alpha1.ProjectEnvironment{dev, {Name: "prod", Namespace: "shop-web-prod"}}})); err != nil {
		t.Fatal(err)
	}
	e.reconcile()
	p := e.project("risk/web")
	if p.Status.Namespace != "shop-web" || p.Annotations[tenancy.AnnotationMovedFrom] != "" {
		t.Errorf("the move finished and its mark went: %+v %v", p.Status, p.Annotations)
	}
	got := map[string]string{}
	for _, s := range p.Status.Environments {
		got[s.Name] = s.Namespace + " " + string(s.Phase)
	}
	for name, want := range map[string]string{"default": "shop-web Ready", "dev": "dev Ready", "prod": "shop-web-prod Ready"} {
		if got[name] != want {
			t.Errorf("%s after the move: got %q, want %q", name, got[name], want)
		}
	}
	if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-shop", Name: "web"}, &v1alpha1.Project{}); err == nil {
		t.Error("the old Project is gone")
	}
}

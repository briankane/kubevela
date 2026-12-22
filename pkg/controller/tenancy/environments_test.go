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
	"errors"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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
	elsewhere := v1alpha1.ProjectEnvironment{Name: "qa", AllowedPlacements: []v1alpha1.PlacementSelector{{Cluster: "local", Envs: []string{"other"}}}}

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

	// shop/web's environment admin and the project shop/web-admin would share a namespace: the first keeps it.
	e.create(inShop("web-admin", v1alpha1.ProjectSpec{}))
	e.reconcile()
	if p := e.project("shop/web-admin"); p.Status.Phase != v1alpha1.NamespaceConflict {
		t.Errorf("web-admin is %s, want Conflict", p.Status.Phase)
	}
	if err := e.admin.Get(ctx, client.ObjectKey{Name: "shop-web-admin"}, &corev1.Namespace{}); client.IgnoreNotFound(err) != nil || err == nil {
		t.Errorf("the refused project's namespace was made: %v", errors.Join(err))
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
	// Taking admin out of web let the waiting project have the name.
	if p := e.project("shop/web-admin"); p.Status.Phase != v1alpha1.NamespaceReady {
		t.Errorf("web-admin is %s after the name was freed, want Ready", p.Status.Phase)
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

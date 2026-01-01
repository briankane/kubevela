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
	"os"
	"path/filepath"
	"testing"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// startAPIServer runs an envtest API server with the tenancy CRDs, or skips without envtest assets.
func startAPIServer(t *testing.T) client.Client {
	t.Helper()
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS not set")
	}
	crds := filepath.Join("..", "..", "charts", "vela-core", "crds")
	env := &envtest.Environment{CRDInstallOptions: envtest.CRDInstallOptions{Paths: []string{
		filepath.Join(crds, "core.oam.dev_tenants.yaml"),
		filepath.Join(crds, "core.oam.dev_projects.yaml"),
		filepath.Join(crds, "core.oam.dev_tenantblueprints.yaml"),
		filepath.Join(crds, "access.oam.dev_accessroles.yaml"),
		filepath.Join(crds, "access.oam.dev_accesssessions.yaml"),
	}, ErrorIfPathMissing: true}}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = env.Stop() })
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	_ = accessv1alpha1.AddToScheme(s)
	c, err := client.New(cfg, client.Options{Scheme: s})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCRDValidation(t *testing.T) {
	c := startAPIServer(t)
	ctx := context.Background()
	group := rbacv1.Subject{Kind: rbacv1.GroupKind, Name: "devs"}
	cases := []struct {
		name string
		obj  client.Object
		ok   bool
	}{
		{"tenant", &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme",
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"dev"}, Envs: []string{"payments-*"}}}}}, true},
		{"tenant is its own parent", &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "loop"}, Spec: v1alpha1.TenantSpec{Parent: "loop"}}, false},
		{"destination by name and by label", &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "both"}, Spec: v1alpha1.TenantSpec{
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"dev"}, ClusterSelector: &metav1.LabelSelector{}, Envs: []string{"x"}}}}}, true},
		{"destination naming no cluster", &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "none"}, Spec: v1alpha1.TenantSpec{
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{}, Envs: []string{"x"}}}}}, false},
		{"unknown role", &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "role"}, Spec: v1alpha1.TenantSpec{
			Members: []v1alpha1.Member{{Subject: group, Role: "owner"}}}}, false},
		{"project", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			Clusters: []string{"dev", "set:payments-eu"}, Envs: []string{"payments-api"}}}, true},
		{"environments", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "envs"}, Spec: v1alpha1.ProjectSpec{
			Environments: []v1alpha1.ProjectEnvironment{{Clusters: []string{"dev"}}, {Name: "prod"}}}}, true},
		{"two unnamed environments", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "twice"}, Spec: v1alpha1.ProjectSpec{
			Environments: []v1alpha1.ProjectEnvironment{{}, {Clusters: []string{"dev"}}}}}, false},
		{"unnamed and default", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "same"}, Spec: v1alpha1.ProjectSpec{
			Environments: []v1alpha1.ProjectEnvironment{{}, {Name: "default"}}}}, false},
		{"default with a namespace", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "defns"}, Spec: v1alpha1.ProjectSpec{
			Environments: []v1alpha1.ProjectEnvironment{{Namespace: "web"}}}}, false},
		{"environment not a DNS label", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "label"}, Spec: v1alpha1.ProjectSpec{
			Environments: []v1alpha1.ProjectEnvironment{{Name: "a.b"}}}}, false},
		{"adoption by wildcard", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "wild"}, Spec: v1alpha1.ProjectSpec{
			Adoption: &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{"tenant.oam.dev/*", "project.tenant.oam.dev/*"}}}}}, true},
		{"adoption by one key", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "onekey"}, Spec: v1alpha1.ProjectSpec{
			Adoption: &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{"project.tenant.oam.dev/shop-web"}}}}}, true},
		{"adoption of everything", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "every"}, Spec: v1alpha1.ProjectSpec{
			Adoption: &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{"*"}}}}}, false},
		{"adoption of someone else's keys", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "theirs"}, Spec: v1alpha1.ProjectSpec{
			Adoption: &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{"app.kubernetes.io/*"}}}}}, false},
		{"a wildcard in the middle", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "middle"}, Spec: v1alpha1.ProjectSpec{
			Adoption: &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{"tenant.oam.dev/*/x"}}}}}, false},
		{"project without tenant", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: "orphan"}}, false},
		{"project not a DNS label", &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-t", Name: "a.b"}, Spec: v1alpha1.ProjectSpec{Namespace: "a.b"}}, false},
		{"blueprint naming no plane revision", &v1alpha1.TenantBlueprint{ObjectMeta: metav1.ObjectMeta{Name: "bp", Namespace: "default"},
			Spec: v1alpha1.TenantBlueprintSpec{Planes: []v1alpha1.BlueprintPlane{{Name: "quotas", Ref: v1alpha1.PlaneRef{Name: "quotas"}}}}}, false},
		{"blueprint of no planes", &v1alpha1.TenantBlueprint{ObjectMeta: metav1.ObjectMeta{Name: "none", Namespace: "default"}}, true},
		{"access role", &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Name: "dev", Namespace: "default"},
			Spec: accessv1alpha1.AccessRoleSpec{Role: "developer", AssumableBy: []rbacv1.Subject{group}}}, true},
		{"access role with role and grants", &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Name: "both", Namespace: "default"},
			Spec: accessv1alpha1.AccessRoleSpec{Role: "developer", Grants: []string{"vela:all"}, AssumableBy: []rbacv1.Subject{group}}}, false},
	}
	bare := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/v1alpha1", "kind": "Tenant", "metadata": map[string]interface{}{"name": "bare"}}}
	if err := c.Create(ctx, bare); err != nil {
		t.Errorf("a Tenant with no spec: %v", err)
	}
	for _, ns := range []string{"vela-tenant-payments", "vela-tenant-t"} {
		if err := c.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range cases {
		err := c.Create(ctx, tc.obj)
		if (err == nil) != tc.ok {
			t.Errorf("%s: want ok=%v, got %v", tc.name, tc.ok, err)
		}
	}
	var tenant v1alpha1.Tenant
	if err := c.Get(ctx, client.ObjectKey{Name: "payments"}, &tenant); err != nil {
		t.Fatal(err)
	}
	if !tenant.StandingGrantsEnabled() || tenant.DeletionPolicyOrDefault() != v1alpha1.DeletionPolicyRetain {
		t.Errorf("defaults: standingGrants %v, deletionPolicy %q", tenant.Spec.StandingGrants, tenant.Spec.DeletionPolicy)
	}
}

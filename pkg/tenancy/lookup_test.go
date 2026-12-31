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
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

func TestProjectIdentityReadsTheHub(t *testing.T) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	hub := fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "web"}, Spec: v1alpha1.ProjectSpec{},
			Status: v1alpha1.ProjectStatus{Namespace: "payments-web", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-web", Labels: map[string]string{LabelTenant: "payments"}}},
	).Build()
	// A read naming another cluster goes to that cluster, where the namespace carries no tenant.
	spoke := fake.NewClientBuilder().WithScheme(s).WithObjects(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-web"}}).Build()
	routed := interceptor.NewClient(hub, interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if cluster := multicluster.ClusterNameInContext(ctx); cluster != "" && cluster != multicluster.ClusterLocalName {
				return spoke.Get(ctx, key, obj, opts...)
			}
			return c.Get(ctx, key, obj, opts...)
		},
	})
	ctx := multicluster.ContextWithClusterName(context.Background(), "spoke")
	u, ok := ProjectIdentity(routed)(ctx, "payments-web")
	if !ok || u.GetName() != "system:serviceaccount:payments-web:vela-project" {
		t.Fatalf("a write to the spoke from a project namespace acts as the project, got %v %v", u, ok)
	}
}

func TestLookupReadsTheProjectThatHoldsTheNamespace(t *testing.T) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	held := func(tenant, name, ns string, phase v1alpha1.NamespacePhase) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(tenant), Name: name},
			Spec: v1alpha1.ProjectSpec{Namespace: ns}, Status: v1alpha1.ProjectStatus{Namespace: ns, Phase: phase}}
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "migrated"}, Status: v1alpha1.TenantStatus{Retired: []string{"gone-eu"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "shop-prod-eu"}},
		held("migrated", "orders", "shop-prod-eu", v1alpha1.NamespaceReady),
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "migrated-new"}},
		held("migrated", "new", "migrated-new", v1alpha1.NamespacePending),
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "migrated-made", Labels: map[string]string{LabelTenant: "migrated", LabelProject: "made"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "legacy"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace("migrated"), Name: "envs"}, Spec: v1alpha1.ProjectSpec{
			Environments: []v1alpha1.ProjectEnvironment{{Name: "live", Namespace: "legacy"}}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "migrated-plain"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace("migrated"), Name: "plain"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "gone-eu"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "old", Labels: map[string]string{LabelTenant: "migrated", LabelRetired: "true"}}},
	).Build()
	ctx := context.Background()

	m, err := Lookup(ctx, c, "shop-prod-eu")
	if err != nil || !m.IsProject() || m.Project.Name != "orders" || len(m.Chain) != 1 || m.Chain[0].Name != "migrated" {
		t.Errorf("an adopted namespace with no labels is its Project's: %+v, %v", m, err)
	}
	if m, _ := Lookup(ctx, c, "migrated-new"); m.IsProject() {
		t.Error("a Project the controller has not claimed the namespace for holds nothing")
	}
	for ns, want := range map[string]Membership{
		"shop-prod-eu":  {},
		"migrated-made": {Unheld: true},
		"migrated-new":  {Adopting: "migrated/new"},
		"legacy":        {Adopting: "migrated/envs"},
		// Named by nobody: a Tenant's admin may call a project anything, which must stop nothing in a namespace of that name.
		"migrated-plain": {},
	} {
		m, err := Lookup(ctx, c, ns)
		if err != nil || m.Unheld != want.Unheld || m.Adopting != want.Adopting {
			t.Errorf("%s: unheld %v, adopting %q, want %v, %q (%v)", ns, m.Unheld, m.Adopting, want.Unheld, want.Adopting, err)
		}
	}
	if m, _ := Lookup(ctx, c, "gone-eu"); !m.Retired {
		t.Error("an adopted namespace retired on its Tenant's status")
	}
	if m, _ := Lookup(ctx, c, "old"); !m.Retired {
		t.Error("a namespace the controller made, retired by its label")
	}
}

func TestLookupOnAHubWithoutTenancy(t *testing.T) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "team-a"}}).Build()
	m, err := Lookup(context.Background(), c, "team-a")
	if err != nil || m.IsProject() || m.Retired {
		t.Errorf("a hub with no Tenant or Project kinds has plain namespaces: %+v, %v", m, err)
	}
}

func TestThePlatformActsAsKubeVela(t *testing.T) {
	platform, own := PlatformObjects()
	own.Status = v1alpha1.ProjectStatus{Namespace: PlatformTenant(), Phase: v1alpha1.NamespaceReady}
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(platform, own, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: PlatformTenant()}}).Build()
	if u, ok := ProjectIdentity(c)(context.Background(), PlatformTenant()); ok {
		t.Errorf("an addon is held to a project's identity, %s, which reaches no other cluster and nothing cluster-scoped", u.GetName())
	}
}

func TestAnUnreadableProjectActsAsNobody(t *testing.T) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	broken := interceptor.NewClient(fake.NewClientBuilder().WithScheme(s).Build(), interceptor.Funcs{
		Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return errors.New("the API server is away")
		},
	})
	u, ok := ProjectIdentity(broken)(context.Background(), "payments-web")
	if !ok || u.GetName() != UnreadProject || len(u.GetGroups()) != 0 {
		t.Fatalf("without its project, an Application acted as %v %v: false is KubeVela's own rights", u, ok)
	}
}

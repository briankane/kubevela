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

package access

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func TestTenantNamespacesAbove(t *testing.T) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	ns := func(name string, labels map[string]string) *corev1.Namespace {
		return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: labels}}
	}
	held := func(tenant, name, ns string, phase v1alpha1.NamespacePhase, age int) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(tenant), Name: name,
			CreationTimestamp: metav1.NewTime(time.Date(2026, 1, age, 0, 0, 0, 0, time.UTC))},
			Spec: v1alpha1.ProjectSpec{Namespace: ns}, Status: v1alpha1.ProjectStatus{Namespace: ns, Phase: phase}}
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}},
		ns("payments-api", map[string]string{LabelTenant: "payments"}),
		held("payments", "api", "payments-api", v1alpha1.NamespaceReady, 1),
		ns("shop-prod-eu", nil),
		held("payments", "orders", "shop-prod-eu", v1alpha1.NamespaceReady, 2),
		held("risk", "orders", "shop-prod-eu", v1alpha1.NamespaceReady, 3),
		ns("risk-x", nil),
		held("risk", "x", "risk-x", v1alpha1.NamespacePending, 1),
		ns("stale", map[string]string{LabelTenant: "payments"}),
		ns("old", map[string]string{LabelTenant: "payments", LabelRetired: "true"}),
		ns("plain", nil),
	).Build()
	ctx := context.Background()
	for _, tc := range []struct {
		ns   string
		want []string
	}{
		{"payments-api", []string{"vela-tenant-payments", "vela-tenant-acme"}},
		{"shop-prod-eu", []string{"vela-tenant-payments", "vela-tenant-acme"}}, // adopted, unlabelled; the older Project holds it
		{"risk-x", nil}, // a Project the controller has not claimed the namespace for
		{"stale", nil},  // a label with no Project holding it
		{"vela-tenant-payments", []string{"vela-tenant-acme"}},
		{"vela-tenant-acme", nil},
		{"old", nil},
		{"plain", nil},
		{"vela-system", nil},
	} {
		got, err := TenantNamespacesAbove(ctx, c, tc.ns)
		require.NoError(t, err, tc.ns)
		require.Equal(t, tc.want, got, tc.ns)
	}
}

func TestAHubWithoutProjectsHasNoHolders(t *testing.T) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "team-a"}}).Build()
	p, err := HolderOf(context.Background(), c, "team-a")
	require.NoError(t, err, "Projects not registered")
	require.Nil(t, p)
	above, err := TenantNamespacesAbove(context.Background(), c, "team-a")
	require.NoError(t, err)
	require.Empty(t, above)
}

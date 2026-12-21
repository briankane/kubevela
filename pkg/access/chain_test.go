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
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		ns("payments-api", map[string]string{LabelTenant: "payments"}),
		ns("old", map[string]string{LabelTenant: "payments", LabelRetired: "true"}),
		ns("plain", nil),
	).Build()
	ctx := context.Background()
	for _, tc := range []struct {
		ns   string
		want []string
	}{
		{"payments-api", []string{"vela-tenant-payments", "vela-tenant-acme"}},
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

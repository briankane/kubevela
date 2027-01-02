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

package util_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/oam/util"
)

func TestDefinitionsResolveUpTheTenantChain(t *testing.T) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	_ = v1beta1.AddToScheme(s)
	def := func(ns, name, desc string) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Annotations: map[string]string{"d": desc}}}
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{access.LabelTenant: "payments"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "plain"}},
		def("vela-tenant-acme", "queue", "acme's"), def("vela-system", "queue", "the hub's"),
		def("vela-tenant-payments", "ledger", "payments'"), def("vela-tenant-acme", "ledger", "acme's"),
		def("vela-tenant-risk", "scoring", "risk's"),
	).Build()
	get := func(ns, name string) (string, error) {
		var d v1beta1.ComponentDefinition
		err := util.GetDefinition(util.SetNamespaceInCtx(context.Background(), ns), c, &d, name)
		return d.Annotations["d"], err
	}
	for _, tc := range []struct{ ns, name, want string }{
		{"payments-api", "queue", "acme's"},
		{"payments-api", "ledger", "payments'"},
		{"plain", "queue", "the hub's"},
	} {
		got, err := get(tc.ns, tc.name)
		require.NoError(t, err, tc)
		require.Equal(t, tc.want, got, tc)
	}
	_, err := get("payments-api", "scoring")
	require.True(t, apierrors.IsNotFound(err), "another Tenant's definition is not found: %v", err)
}

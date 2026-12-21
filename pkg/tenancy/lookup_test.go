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
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "web"}, Spec: v1alpha1.ProjectSpec{}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-web", Labels: map[string]string{LabelTenant: "payments"}}},
	).Build()
	// A read naming another cluster goes to that cluster, where the namespace carries no tenant.
	spoke := fake.NewClientBuilder().WithScheme(s).WithObjects(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-web"}}).Build()
	routed := interceptor.NewClient(hub.(client.WithWatch), interceptor.Funcs{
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

/*
Copyright 2021 The KubeVela Authors.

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

package multicluster

import (
	"context"
	"testing"
	"time"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
)

func TestDetachTakesKubeVelasAccessOffTheCluster(t *testing.T) {
	ctx := context.Background()
	old, settles := ClusterGatewaySecretNamespace, accessSettles
	ClusterGatewaySecretNamespace, accessSettles = "vela-system", time.Millisecond
	defer func() { ClusterGatewaySecretNamespace, accessSettles = old, settles }()
	scheme := newTestScheme()
	require.NoError(t, rbacv1.AddToScheme(scheme))
	ours := map[string]string{LabelClusterAccess: "true"}
	grants := func() []client.Object {
		return []client.Object{
			&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "ours", Labels: ours}},
			&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "ours", Labels: ours}},
			&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "theirs"}},
			&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "theirs"}},
		}
	}
	names := func(c client.Client) (out []string) {
		bindings, roles := &rbacv1.ClusterRoleBindingList{}, &rbacv1.ClusterRoleList{}
		require.NoError(t, c.List(ctx, bindings))
		require.NoError(t, c.List(ctx, roles))
		for _, b := range bindings.Items {
			out = append(out, "binding "+b.Name)
		}
		for _, r := range roles.Items {
			out = append(out, "role "+r.Name)
		}
		return out
	}
	all := []string{"binding ours", "binding theirs", "role ours", "role theirs"}
	secret := func() *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "eu", Labels: map[string]string{
			clustercommon.LabelKeyClusterCredentialType: "ServiceAccountToken", clustercommon.LabelKeyClusterEndpointType: "Const"}}}
	}
	hubWith := func(funcs interceptor.Funcs) client.Client {
		return fake.NewClientBuilder().WithScheme(scheme).WithObjects(append(grants(), secret())...).WithInterceptorFuncs(funcs).Build()
	}
	registered := func(hub client.Client) (*corev1.Secret, bool) {
		s := &corev1.Secret{}
		err := hub.Get(ctx, client.ObjectKeyFromObject(secret()), s)
		require.NoError(t, client.IgnoreNotFound(err))
		return s, err == nil
	}

	t.Run("and only that, while the registration says it is going", func(t *testing.T) {
		hub := hubWith(interceptor.Funcs{})
		var order []string
		on := fake.NewClientBuilder().WithScheme(scheme).WithObjects(grants()...).WithInterceptorFuncs(interceptor.Funcs{
			DeleteAllOf: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteAllOfOption) error {
				name, _ := pkgmulticluster.ClusterFrom(ctx)
				require.Equal(t, "eu", name)
				s, there := registered(hub)
				require.True(t, there)
				require.Equal(t, "true", s.Annotations[AnnotationDetaching])
				_, bounded := ctx.Deadline()
				require.True(t, bounded)
				switch o.(type) {
				case *rbacv1.ClusterRoleBinding:
					order = append(order, "bindings")
				case *rbacv1.ClusterRole:
					order = append(order, "roles")
				}
				err := c.DeleteAllOf(ctx, o, opts...)
				if len(order) == 2 {
					// A write that was under way lands.
					require.NoError(t, c.Create(ctx, &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "late", Labels: ours}}))
				}
				return err
			}}).Build()
		require.NoError(t, DetachCluster(ctx, hub, "eu", DetachClusterAccessOption{Client: on, Left: func(err error) { t.Fatal(err) }}))
		require.Equal(t, []string{"binding theirs", "role theirs"}, names(on))
		require.Equal(t, []string{"bindings", "roles", "bindings", "roles"}, order)
		require.Equal(t, all, names(hub), "the hub's own stay")
		_, there := registered(hub)
		require.False(t, there)
	})

	t.Run("and goes on where it can not", func(t *testing.T) {
		on := interceptor.NewClient(fake.NewClientBuilder().WithScheme(scheme).Build(), interceptor.Funcs{
			DeleteAllOf: func(context.Context, client.WithWatch, client.Object, ...client.DeleteAllOfOption) error {
				return apierrors.NewForbidden(schema.GroupResource{Resource: "clusterrolebindings"}, "", nil)
			}})
		var left error
		hub := hubWith(interceptor.Funcs{})
		require.NoError(t, DetachCluster(ctx, hub, "eu", DetachClusterAccessOption{Client: on, Left: func(err error) { left = err }}))
		require.True(t, apierrors.IsForbidden(left), "%v", left)
		_, there := registered(hub)
		require.False(t, there)
	})

	t.Run("and not where nothing says how to reach the cluster", func(t *testing.T) {
		hub := hubWith(interceptor.Funcs{})
		require.NoError(t, DetachCluster(ctx, hub, "eu"))
		require.Equal(t, all, names(hub))
	})

	t.Run("and one that stays registered is no longer going", func(t *testing.T) {
		hub := hubWith(interceptor.Funcs{Delete: func(context.Context, client.WithWatch, client.Object, ...client.DeleteOption) error {
			return apierrors.NewForbidden(schema.GroupResource{Resource: "secrets"}, "eu", nil)
		}})
		on := fake.NewClientBuilder().WithScheme(scheme).WithObjects(grants()...).Build()
		require.Error(t, DetachCluster(ctx, hub, "eu", DetachClusterAccessOption{Client: on}))
		s, there := registered(hub)
		require.True(t, there)
		require.NotContains(t, s.Annotations, AnnotationDetaching)
	})
}

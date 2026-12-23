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
	"testing"

	"github.com/stretchr/testify/require"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// A cluster in step costs a few calls a pass however many projects deploy to it.
func TestAClusterInStepIsReadInAFewCalls(t *testing.T) {
	calls := func(n int) (first, again int) {
		count := 0
		c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "monitoring"}}).WithInterceptorFuncs(interceptor.Funcs{
			Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
				count++
				return c.Get(ctx, key, o, opts...)
			},
			List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
				count++
				return c.List(ctx, l, opts...)
			},
			Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
				count++
				switch r := o.(type) {
				case *authorizationv1.SelfSubjectAccessReview:
					r.Status.Allowed = true
					return nil
				case *authenticationv1.SelfSubjectReview:
					return nil
				}
				return c.Create(ctx, o, opts...)
			},
			Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
				count++
				return c.Update(ctx, o, opts...)
			},
			Delete: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
				count++
				return c.Delete(ctx, o, opts...)
			},
		}).Build()
		r := &Reconciler{Client: c}
		envs, g := map[string][]string{}, tenancy.ClusterGrants{}
		var members []rbacv1.RoleBinding
		for i := 0; i < n; i++ {
			project := fmt.Sprintf("t-p%d", i)
			envs[project] = []string{project}
			members = append(members, rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: project, Name: "logs", Labels: map[string]string{tenancy.LabelEnvBinding: "true"}},
				RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "x"}})
			meta := metav1.ObjectMeta{Namespace: "monitoring", Name: tenancy.PlatformRole(project), Labels: map[string]string{tenancy.LabelPlatformRule: "true"}}
			g.Roles = append(g.Roles, rbacv1.Role{ObjectMeta: meta})
			g.RoleBindings = append(g.RoleBindings, rbacv1.RoleBinding{ObjectMeta: meta})
		}
		pass := func() int {
			count = 0
			require.NoError(t, r.syncSpoke(context.Background(), "dev", envs, nil, members))
			require.NoError(t, r.syncGrants(context.Background(), g))
			return count
		}
		return pass(), pass()
	}
	_, few := calls(2)
	first, many := calls(200)
	require.Greater(t, first, 800, "the first pass writes them")
	require.Equal(t, few, many, "a pass with nothing to change")
	require.Less(t, many, 40)
}

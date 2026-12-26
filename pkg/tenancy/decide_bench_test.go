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

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access"
)

// cached answers reads of a plan's bindings as the manager's cache does: by namespace, each object copied unless the
// caller says it will not change it.
type cached struct {
	crbs  []rbacv1.ClusterRoleBinding
	rbs   map[string][]rbacv1.RoleBinding
	roles RoleLookup
}

func (c cached) Get(_ context.Context, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
	if r, ok := o.(*rbacv1.ClusterRole); ok {
		if found, ok := c.roles(key.Name); ok {
			g := (&client.GetOptions{}).ApplyOptions(opts)
			if g.UnsafeDisableDeepCopy != nil && *g.UnsafeDisableDeepCopy {
				*r = found
			} else {
				found.DeepCopyInto(r)
			}
			return nil
		}
	}
	return apierrors.NewNotFound(rbacv1.Resource("clusterroles"), key.Name)
}

func (c cached) List(_ context.Context, l client.ObjectList, opts ...client.ListOption) error {
	o := (&client.ListOptions{}).ApplyOptions(opts)
	share := o.UnsafeDisableDeepCopy != nil && *o.UnsafeDisableDeepCopy
	switch l := l.(type) {
	case *rbacv1.ClusterRoleBindingList:
		l.Items = make([]rbacv1.ClusterRoleBinding, len(c.crbs))
		for i := range c.crbs {
			if share {
				l.Items[i] = c.crbs[i]
			} else {
				c.crbs[i].DeepCopyInto(&l.Items[i])
			}
		}
	case *rbacv1.RoleBindingList:
		l.Items = make([]rbacv1.RoleBinding, len(c.rbs[o.Namespace]))
		for i := range l.Items {
			if share {
				l.Items[i] = c.rbs[o.Namespace][i]
			} else {
				c.rbs[o.Namespace][i].DeepCopyInto(&l.Items[i])
			}
		}
	}
	return nil
}

// BenchmarkDecide is one question of what a project may use, on a hub of 2,000 projects, and one that reads every
// binding there is to answer: nothing here fills in the aggregated roles.
func BenchmarkDecide(b *testing.B) {
	st := scaled(200, 2000, 50, 1000)
	p := Compute(st)
	c := cached{crbs: p.ClusterRoleBindings, rbs: map[string][]rbacv1.RoleBinding{}, roles: st.Roles}
	for _, x := range p.RoleBindings {
		c.rbs[x.Namespace] = append(c.rbs[x.Namespace], x)
	}
	l := access.Local{Reader: c}
	req := access.Request{Subject: access.ProjectSubject("t0-p0", []string{"t0"}), Verb: access.VerbUse, Group: "core.oam.dev", Resource: "componentdefinitions", Name: "vela-system.d0", Namespace: "t0-p0"}
	_, err := l.Decide(context.Background(), req)
	require.NoError(b, err)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = l.Decide(context.Background(), req)
	}
}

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
package views

import (
	"context"
	"fmt"
	"slices"
	"sort"

	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// maxNeeds bounds the reviews one request asks for: each is asked of every role the caller may assume.
const maxNeeds = 20

// RoleFinder finds the roles somebody may assume to do what they may not do as themselves (KEP-2.37, The CLI).
type RoleFinder struct{ Client client.Client }

// Find answers o for user, asking the API server of each role whether its ServiceAccount may do all of it in ns.
func (f *RoleFinder) Find(ctx context.Context, ns string, o *views.RoleOptions, user authenticationv1.UserInfo) (*views.RoleOptions, error) {
	ctx = hub(ctx)
	if n := len(o.Spec.Needs); n == 0 || n > maxNeeds {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("spec.needs is what you need to do, at most %d things", maxNeeds))
	}
	for i, n := range o.Spec.Needs {
		if n.Verb == "" || n.Resource == "" {
			return nil, apierrors.NewBadRequest(fmt.Sprintf("spec.needs[%d] names a verb and a resource", i))
		}
	}
	homes, err := f.homes(ctx, ns)
	if err != nil {
		return nil, err
	}
	// A project's own roles reach its Project, which is in the Tenant's namespace.
	if tenant, ok := tenancy.TenantOfNamespace(ns); ok {
		for _, n := range o.Spec.Needs {
			if n.Group != v1alpha1.Group || n.Resource != "projects" || n.Name == "" {
				continue
			}
			p := &v1alpha1.Project{}
			err := f.Client.Get(ctx, client.ObjectKey{Namespace: tenancy.TenantNamespace(tenant), Name: n.Name}, p)
			if client.IgnoreNotFound(err) != nil {
				return nil, err
			}
			if own := tenancy.ProjectNamespace(p); err == nil && !slices.Contains(homes, own) {
				homes = append([]string{own}, homes...)
			}
			break
		}
	}
	out := deepCopied(o)
	out.Namespace, out.Status = ns, views.RoleOptionsStatus{}
	out.APIVersion, out.Kind = views.SchemeGroupVersion.String(), "RoleOptions"
	for _, home := range homes {
		var list accessv1alpha1.AccessRoleList
		if err := f.Client.List(ctx, &list, client.InNamespace(home)); err != nil {
			return nil, err
		}
		sort.Slice(list.Items, func(i, j int) bool { return list.Items[i].Name < list.Items[j].Name })
		for i := range list.Items {
			role := &list.Items[i]
			ok, err := f.allows(ctx, ns, role, o.Spec.Needs, user)
			if err != nil {
				return nil, err
			}
			if ok {
				out.Status.Roles = append(out.Status.Roles, views.RoleOption{Namespace: role.Namespace, Name: role.Name, MaxDuration: role.Spec.MaxDuration,
					RequireReason: role.Spec.RequireReason, RequireApproval: role.Spec.RequireApproval != nil})
			}
		}
	}
	return out, nil
}

// homes are the namespaces whose roles may reach ns: its own, those of the Tenants above it, and the hub's.
func (f *RoleFinder) homes(ctx context.Context, ns string) ([]string, error) {
	out := []string{ns}
	add := func(home string) {
		for _, h := range out {
			if h == home {
				return
			}
		}
		out = append(out, home)
	}
	m, err := tenancy.Lookup(ctx, f.Client, ns)
	if err != nil {
		return nil, err
	}
	chain := m.Chain
	if tenant, ok := tenancy.TenantOfNamespace(ns); ok && !m.IsProject() {
		var list v1alpha1.TenantList
		if err := f.Client.List(ctx, &list); err != nil {
			return nil, err
		}
		by := map[string]*v1alpha1.Tenant{}
		for i := range list.Items {
			by[list.Items[i].Name] = &list.Items[i]
		}
		chain = roles.Chain(tenant, by)
	}
	// Nearest first, whichever way round the chain is.
	if n := len(chain); n > 1 && chain[0].Spec.Parent == "" {
		for i := n - 1; i >= 0; i-- {
			add(tenancy.TenantNamespace(chain[i].Name))
		}
	} else {
		for _, t := range chain {
			add(tenancy.TenantNamespace(t.Name))
		}
	}
	add(oam.SystemDefinitionNamespace)
	return out, nil
}

func (f *RoleFinder) allows(ctx context.Context, ns string, role *accessv1alpha1.AccessRole, needs []views.RoleNeed, user authenticationv1.UserInfo) (bool, error) {
	ok, err := auth.UserCan(ctx, f.Client, user, authorizationv1.ResourceAttributes{Namespace: role.Namespace, Verb: access.VerbAssume, Group: accessv1alpha1.Group, Resource: "roles", Name: role.Name})
	if err != nil || !ok {
		return false, err
	}
	account := authenticationv1.UserInfo{Username: access.ServiceAccountUser(role.Namespace, sessions.RoleAccount(role.Name)),
		Groups: []string{"system:serviceaccounts", "system:serviceaccounts:" + role.Namespace, "system:authenticated"}}
	for _, n := range needs {
		attrs := authorizationv1.ResourceAttributes{Namespace: ns, Verb: n.Verb, Group: n.Group, Resource: n.Resource, Subresource: n.Subresource, Name: n.Name}
		if n.ClusterScoped {
			attrs.Namespace = ""
		}
		if ok, err := auth.UserCan(ctx, f.Client, account, attrs); err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

func deepCopied(o *views.RoleOptions) *views.RoleOptions {
	return o.DeepCopyObject().(*views.RoleOptions)
}

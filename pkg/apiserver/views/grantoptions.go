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
	"errors"
	"fmt"
	"slices"
	"strings"

	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/grants"
)

// maxGrants bounds the changes one request asks for.
const maxGrants = 200

// GrantFinder finds what may be granted to a Tenant's projects, or to one (KEP-2.38, What may be granted).
type GrantFinder struct{ Client client.Client }

// Find answers o for user.
func (f *GrantFinder) Find(ctx context.Context, ns string, o *views.GrantOptions, user authenticationv1.UserInfo) (*views.GrantOptions, error) {
	ctx = hub(ctx)
	if len(o.Spec.Add)+len(o.Spec.Remove) > maxGrants {
		return nil, apierrors.NewBadRequest("too many changes at once")
	}
	level, p, err := f.at(ctx, ns, o.Spec.Limit, user)
	if err != nil {
		return nil, err
	}
	c, err := grants.Load(ctx, f.Client)
	if err != nil {
		return nil, err
	}
	out := o.DeepCopyObject().(*views.GrantOptions)
	out.APIVersion, out.Kind = views.SchemeGroupVersion.String(), "GrantOptions"
	out.Namespace, out.Status = ns, views.GrantOptionsStatus{}
	st := &out.Status

	t, limits, now := level[0], grants.Limits(level), []string(nil)
	switch {
	case o.Spec.Limit:
		limits = grants.Limits(level[1:])
		st.Limited = len(t.Spec.Ceiling) > 0
		now, st.Now.Ceiling = t.Spec.Ceiling, t.Spec.Ceiling
	case p != nil:
		now = slices.Concat(p.Spec.Grants, p.Spec.Operations)
		st.Now = views.GrantLists{Grants: p.Spec.Grants, Operations: p.Spec.Operations, ClusterScopedRules: p.Spec.ClusterScopedRules, PlatformNamespaceRules: p.Spec.PlatformNamespaceRules}
	default:
		now = slices.Concat(t.Spec.Grants, t.Spec.Operations)
		st.Now = views.GrantLists{Grants: t.Spec.Grants, Operations: t.Spec.Operations, ClusterScopedRules: t.Spec.ClusterScopedRules, PlatformNamespaceRules: t.Spec.PlatformNamespaceRules}
	}
	nodes := c.Visible(limits)
	names, granted := grants.Names(nodes), grants.Granted(nodes, now)
	var above []grants.Source
	if !o.Spec.Limit {
		above = c.Above(nodes, level, p != nil)
	}
	for _, n := range nodes {
		opt := views.GrantOption{Name: names[n.Role], Role: n.Role, Granted: slices.Contains(granted, n.Role), Deprecated: n.Deprecated}
		for _, s := range above {
			if s.Gives(n) && !slices.Contains(opt.From, s.From) {
				opt.From = append(opt.From, s.From)
			}
		}
		st.Options = append(st.Options, opt)
	}
	var rules []grants.Rule
	if !o.Spec.Limit {
		if rules, err = grants.Rules(ctx, f.Client, level, p); err != nil {
			return nil, err
		}
	}
	for _, r := range rules {
		st.Options = append(st.Options, views.GrantOption{Name: r.Name, Title: r.Title, Granted: r.Taken, From: r.From})
	}
	slices.SortFunc(st.Options, func(a, b views.GrantOption) int { return strings.Compare(a.Name, b.Name) })

	st.Next = st.Now
	if len(o.Spec.Add)+len(o.Spec.Remove) == 0 {
		return out, nil
	}
	if o.Spec.Limit && !st.Limited && len(o.Spec.Remove) > 0 {
		return nil, apierrors.NewBadRequest("Tenant " + t.Name + " has no limit to take anything from: add what it may be given")
	}
	for _, name := range o.Spec.Remove {
		i := slices.IndexFunc(st.Options, func(x views.GrantOption) bool { return x.Name == name || x.Role != "" && x.Role == name })
		if i >= 0 && !st.Options[i].Granted && len(st.Options[i].From) > 0 {
			return nil, apierrors.NewBadRequest(fmt.Sprintf("%s is not granted here: it comes from %s", name, strings.Join(st.Options[i].From, ", ")))
		}
	}
	add, addRules := apart(o.Spec.Add)
	remove, removeRules := apart(o.Spec.Remove)
	if o.Spec.Limit && len(addRules)+len(removeRules) > 0 {
		return nil, apierrors.NewBadRequest("a limit holds none of the Platform's rules: whom one is offered to is the Platform's to say")
	}
	want, err := grants.Change(nodes, granted, add, remove)
	if err != nil {
		return nil, apierrors.NewBadRequest(err.Error())
	}
	next := grants.Settle(nodes, now, want)
	if !o.Spec.Limit {
		st.Next = views.GrantLists{Grants: grants.Split(next, false), Operations: grants.Split(next, true)}
		if st.Next.ClusterScopedRules, st.Next.PlatformNamespaceRules, err = grants.ChangeRules(rules, st.Now.ClusterScopedRules, st.Now.PlatformNamespaceRules, addRules, removeRules); err != nil {
			return nil, apierrors.NewBadRequest(err.Error())
		}
		return out, nil
	}
	if !st.Limited {
		shown := map[string]grants.Node{}
		for _, n := range nodes {
			shown[n.Role] = n
		}
		next = append(c.Untouched(shown), next...)
	}
	if len(want) == 0 {
		return nil, apierrors.NewBadRequest("that would leave nothing in the limit, and a limit with nothing in it is no limit: clear it, or add something first")
	}
	st.Next.Ceiling = next
	return out, nil
}

// apart is what is asked for, and the Platform's rules among it.
func apart(asked []string) (others, rules []string) {
	for _, name := range asked {
		if grants.IsRule(name) {
			rules = append(rules, name)
		} else {
			others = append(others, name)
		}
	}
	return others, rules
}

// at is the Tenant ns is of, with those above it, and its project where it is a project's. It is an error for somebody who
// neither belongs there nor may change it, whatever ns is.
func (f *GrantFinder) at(ctx context.Context, ns string, limit bool, user authenticationv1.UserInfo) ([]*v1alpha1.Tenant, *v1alpha1.Project, error) {
	refused := apierrors.NewForbidden(schema.GroupResource{Group: views.GroupName, Resource: "grantoptions"}, "", errors.New("you belong to no Tenant or project in namespace "+ns))
	tenants, projects, err := (&Members{Client: f.Client}).load(ctx)
	if err != nil {
		return nil, nil, err
	}
	var p *v1alpha1.Project
	for _, x := range projects {
		if tenancy.ProjectNamespace(x) == ns && x.Status.Phase != v1alpha1.NamespaceConflict {
			p = x
		}
	}
	name, ok := tenancy.TenantOfNamespace(ns)
	if p != nil {
		name, ok = tenancy.ProjectTenant(p), true
	}
	t := tenants[name]
	if !ok || t == nil || tenancy.ChainProblem(name, tenants) != "" {
		return nil, nil, refused
	}
	level := roles.Chain(name, tenants)
	slices.Reverse(level)
	may := func(tenant string) (bool, error) {
		return auth.UserCan(ctx, f.Client, user, authorizationv1.ResourceAttributes{Verb: "update", Group: v1alpha1.Group, Resource: "tenants", Name: tenant})
	}
	switch {
	case limit && p != nil:
		return nil, nil, apierrors.NewBadRequest("a limit is a Tenant's: ask in the namespace of one")
	case limit:
		// Whether a Tenant is limited is told only to whoever limits it.
		if ok, err := may(t.Spec.Parent); err != nil {
			return nil, nil, err
		} else if !ok {
			return nil, nil, refused
		}
	default:
		in, of := tenancy.Belongs(user.Username, user.Groups, tenants, projects)
		belongs := slices.ContainsFunc(in, func(b tenancy.Belonging) bool { return p == nil && b.In() && b.Tenant.Name == name }) ||
			slices.ContainsFunc(of, func(b tenancy.Belonging) bool { return p != nil && b.Project == p })
		if !belongs {
			if ok, err := may(name); err != nil {
				return nil, nil, err
			} else if !ok {
				return nil, nil, refused
			}
		}
	}
	if name == tenancy.PlatformTenant() {
		return nil, nil, apierrors.NewBadRequest("the Platform's grants are KubeVela's own to keep")
	}
	return level, p, nil
}

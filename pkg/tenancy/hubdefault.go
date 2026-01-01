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
	"slices"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

// DefaultWithinBinding binds, in the namespace of a project whose Tenants write a ceiling, what the hub's default grant
// and every ceiling above it share.
const DefaultWithinBinding = "vela:default-grant"

// Limited reports whether a Tenant of chain writes a ceiling, which takes those below it out of the hub's default.
func Limited(chain []*v1alpha1.Tenant) bool {
	return slices.ContainsFunc(chain, func(t *v1alpha1.Tenant) bool { return len(t.Spec.Ceiling) > 0 })
}

// TenantLimited is Limited for Tenants by name.
func TenantLimited(ctx context.Context, r client.Reader, names []string) (bool, error) {
	for _, n := range names {
		t := &v1alpha1.Tenant{}
		if err := r.Get(ctx, client.ObjectKey{Name: n}, t); client.IgnoreNotFound(err) != nil {
			return false, err
		}
		if len(t.Spec.Ceiling) > 0 {
			return true, nil
		}
	}
	return false, nil
}

// WithHubDefault is s asking in namespace ns with the hub's default grant, unless ns is a project's whose Tenants
// limit it.
func WithHubDefault(ctx context.Context, r client.Reader, ns string, s access.Subject) (access.Subject, error) {
	m, err := Lookup(ctx, r, ns)
	if err != nil || m.IsProject() && Limited(m.Chain) {
		return s, err
	}
	return s.WithDefault(), nil
}

// whatIsLeft names the role holding what of role every ceiling of chain allows: role itself where that is all of it, or
// one holding the part, or it says why there is nothing. Only what is used in rendering is given in part.
func (pl *planner) whatIsLeft(role string, chain []*v1alpha1.Tenant) (string, string) {
	last := lastLimit(chain)
	if last == nil {
		return role, WithinCeiling(role, chain, pl.s.Roles)
	}
	key := TenantPartRole(last.Name, role)
	msg, known := pl.within[key]
	if !known {
		msg = WithinCeiling(role, chain, pl.s.Roles)
		pl.within[key] = msg
	}
	if msg == "" {
		return role, ""
	}
	if part := pl.part(role, chain); part != "" {
		return part, ""
	}
	return "", msg
}

// lastLimit is the lowest Tenant of chain writing a ceiling: what is allowed under the chain is the same for all below it.
func lastLimit(chain []*v1alpha1.Tenant) *v1alpha1.Tenant {
	for i := len(chain) - 1; i >= 0; i-- {
		if len(chain[i].Spec.Ceiling) > 0 {
			return chain[i]
		}
	}
	return nil
}

// part names the ClusterRole holding what of role is used in rendering and every ceiling of chain allows, or "" for
// nothing. It is one role for every project the same ceilings are over: it names each definition, and there may be
// thousands of both.
func (pl *planner) part(role string, chain []*v1alpha1.Tenant) string {
	last := lastLimit(chain)
	r, ok := pl.s.Roles(role)
	if !ok || last == nil {
		return ""
	}
	name := TenantPartRole(last.Name, role)
	if has, done := pl.parts[name]; done {
		if !has {
			return ""
		}
		return name
	}
	left := pl.underCeilings(intersect(r.Rules, rendering), chain)
	pl.parts[name] = len(left) > 0
	if len(left) == 0 {
		return ""
	}
	pl.p.ClusterRoles = append(pl.p.ClusterRoles, rbacv1.ClusterRole{
		ObjectMeta: metav1.ObjectMeta{Name: name, Labels: managed(map[string]string{LabelTenant: last.Name})}, Rules: left})
	return name
}

// rendering is what definitions and packages are used by.
var rendering = []rbacv1.PolicyRule{{Verbs: []string{access.VerbUse}, APIGroups: []string{roles.GroupCore, roles.GroupCue}, Resources: []string{rbacv1.ResourceAll}}}

// underCeilings is what of rules every ceiling of chain allows.
func (pl *planner) underCeilings(rules []rbacv1.PolicyRule, chain []*v1alpha1.Tenant) []rbacv1.PolicyRule {
	for _, t := range chain {
		if len(t.Spec.Ceiling) == 0 {
			continue
		}
		var most []rbacv1.PolicyRule
		for _, c := range t.Spec.Ceiling {
			if r, ok := pl.s.Roles(c); ok {
				most = append(most, r.Rules...)
			}
		}
		rules = intersect(rules, most)
	}
	return rules
}

// grantWithin binds account in ns to role, or where the ceilings allow only part of it, to the role holding that part.
// It says why where nothing is left.
func (pl *planner) grantWithin(ns, role string, chain []*v1alpha1.Tenant, lbls map[string]string, account rbacv1.Subject) string {
	left, msg := pl.whatIsLeft(role, chain)
	if msg == "" {
		pl.bind(ns, role, left, lbls, account)
	}
	return msg
}

// inherited binds account to what the Tenants of chain give all their projects. A project no Tenant limits has it by
// their groups; one under a limit is given what is left of each grant instead, and is not told what is not.
func (pl *planner) inherited(ns string, chain []*v1alpha1.Tenant, lbls map[string]string, account rbacv1.Subject) {
	if !Limited(chain) {
		return
	}
	for _, t := range chain {
		for _, g := range t.Spec.Grants {
			_ = pl.grantWithin(ns, g, chain, lbls, account)
		}
	}
}

// defaultWithin writes what is left of the hub's default under chain's ceilings, for account in ns.
func (pl *planner) defaultWithin(ns string, chain []*v1alpha1.Tenant, lbls map[string]string, account rbacv1.Subject) {
	g := pl.s.Config.DefaultGrant
	if g == "" || g == "none" || !Limited(chain) {
		return
	}
	d, ok := pl.s.Roles(g)
	if !ok {
		return
	}
	role := g
	// A default never reaches a cluster, an environment or a project, so one that is more than rendering is given in
	// part. So is one the ceilings do not name: that they cover all of it now says nothing of what joins it next.
	if !onlyRendering(d.Rules) || !ceilingsName(g, chain) {
		role = pl.part(g, chain)
	}
	if role != "" {
		pl.bind(ns, DefaultWithinBinding, role, lbls, account)
	}
}

func onlyRendering(rules []rbacv1.PolicyRule) bool {
	return !slices.ContainsFunc(rules, func(r rbacv1.PolicyRule) bool { return !Covers(rendering, r) })
}

// ceilingsName reports whether every ceiling of chain has role itself in it.
func ceilingsName(role string, chain []*v1alpha1.Tenant) bool {
	return !slices.ContainsFunc(chain, func(t *v1alpha1.Tenant) bool {
		return len(t.Spec.Ceiling) > 0 && !slices.Contains(t.Spec.Ceiling, role)
	})
}

// intersect is what both a and b allow.
func intersect(a, b []rbacv1.PolicyRule) []rbacv1.PolicyRule {
	var out []rbacv1.PolicyRule
	seen := map[string]bool{}
	for _, x := range a {
		for _, y := range b {
			r := rbacv1.PolicyRule{Verbs: sharedEntries(x.Verbs, y.Verbs), APIGroups: sharedEntries(x.APIGroups, y.APIGroups), Resources: sharedEntries(x.Resources, y.Resources)}
			switch {
			case len(x.ResourceNames) == 0:
				r.ResourceNames = y.ResourceNames
			case len(y.ResourceNames) == 0:
				r.ResourceNames = x.ResourceNames
			default:
				// An empty list would mean every name.
				if r.ResourceNames = sharedEntries(x.ResourceNames, y.ResourceNames); len(r.ResourceNames) == 0 {
					continue
				}
			}
			if len(r.Verbs) == 0 || len(r.APIGroups) == 0 || len(r.Resources) == 0 {
				continue
			}
			if k := r.String(); !seen[k] {
				seen[k] = true
				out = append(out, r)
			}
		}
	}
	return out
}

// sharedEntries are the entries of both lists, "*" standing for every one, and "*/sub" for a subresource of any.
func sharedEntries(a, b []string) []string {
	covers := func(list []string, v string) bool {
		return slices.ContainsFunc(list, func(x string) bool {
			_, sub, isSub := strings.Cut(v, "/")
			return x == "*" || x == v || isSub && x == "*/"+sub
		})
	}
	var out []string
	for _, v := range a {
		if covers(b, v) && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	for _, v := range b {
		if covers(a, v) && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

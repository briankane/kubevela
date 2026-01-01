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
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/accessrules"
)

// ShareRole names the Role, in the owner's namespace, holding what its sharing rules give the project whose hub
// namespace is receiver.
func ShareRole(receiver string) string { return "vela-share:" + receiver }

// sharer is a namespace whose sharing rules are planned: a project's, or a Tenant's own.
type sharer struct {
	tenant, namespace string
	rules             []v1alpha1.SharingRule
	problem           func(string)
}

// sharing writes, for each sharing rule inside a connection, a Role in the owner's namespace naming what is shared
// with each receiving project, bound to that project's identity.
func (pl *planner) sharing() {
	var owners []sharer
	for _, name := range sortedKeys(pl.s.Tenants) {
		t := pl.s.Tenants[name]
		if len(t.Spec.SharingRules) == 0 {
			continue
		}
		res := pl.p.Tenants[name]
		owners = append(owners, sharer{tenant: name, namespace: pl.shared(name), rules: t.Spec.SharingRules,
			problem: func(msg string) { res.Problems = append(res.Problems, msg) }})
	}
	for _, ns := range sortedKeys(pl.s.Projects) {
		p := pl.s.Projects[ns]
		res, ok := pl.p.Projects[ns]
		if len(p.Spec.SharingRules) == 0 || !ok {
			continue
		}
		owners = append(owners, sharer{tenant: ProjectTenant(p), namespace: ns, rules: p.Spec.SharingRules,
			problem: func(msg string) {
				res.Problems = append(res.Problems, v1alpha1.ObjectProblem{Kind: "SharingRule", Name: ns, Reason: msg})
			}})
	}
	for _, o := range owners {
		pl.share(o)
	}
}

func (pl *planner) share(o sharer) {
	granted := map[string][]rbacv1.PolicyRule{}
	reported := map[string]bool{}
	report := func(msg string) {
		if !reported[msg] {
			reported[msg] = true
			o.problem(msg)
		}
	}
	for _, rule := range o.rules {
		for _, recv := range pl.receivers(rule.With) {
			rt := ProjectTenant(recv)
			if rt == o.tenant {
				report(fmt.Sprintf("%s is in Tenant %s too: reach it with reads or uses", ProjectRef(recv), rt))
				continue
			}
			c := pl.connection(o.tenant, rt)
			if c == nil {
				report(fmt.Sprintf("no connection from %s to %s covers sharing with %s", o.tenant, rt, ProjectRef(recv)))
				continue
			}
			rns := ProjectNamespace(recv)
			granted[rns] = append(granted[rns], pl.opened(o, rule, c, report)...)
		}
	}
	for _, rns := range sortedKeys(granted) {
		rules := granted[rns]
		if len(rules) == 0 {
			continue
		}
		name := ShareRole(rns)
		lbl := map[string]string{LabelProject: rns}
		// A Tenant and its Project sharing one namespace share through one Role.
		if i := slices.IndexFunc(pl.p.Roles, func(r rbacv1.Role) bool { return r.Namespace == o.namespace && r.Name == name }); i >= 0 {
			pl.p.Roles[i].Rules = append(pl.p.Roles[i].Rules, rules...)
			continue
		}
		pl.p.Roles = append(pl.p.Roles, rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: o.namespace, Name: name, Labels: managed(lbl)}, Rules: rules})
		pl.bindRole(o.namespace, name, name, lbl, saSubject(rns))
	}
}

// receivers are the projects a sharing rule's with names, in hub namespace order.
func (pl *planner) receivers(with v1alpha1.SharingTargets) []*v1alpha1.Project {
	var out []*v1alpha1.Project
	for _, ns := range sortedKeys(pl.s.Projects) {
		p := pl.s.Projects[ns]
		chain := pl.chain(ProjectTenant(p))
		if slices.Contains(with.Projects, ProjectRef(p)) || slices.ContainsFunc(with.Tenants, func(t string) bool { return inChain(chain, t) }) {
			out = append(out, p)
		}
	}
	return out
}

// connection is the first connection from a Tenant at or above from to one at or above to.
func (pl *planner) connection(from, to string) *accessrules.Connection {
	fc, tc := pl.chain(from), pl.chain(to)
	for i := range pl.s.Connections {
		c := &pl.s.Connections[i]
		if inChain(fc, c.From) && inChain(tc, c.To) {
			return c
		}
	}
	return nil
}

// opened is what of rule the connection lets through, as RBAC rules on the owner's namespace.
func (pl *planner) opened(o sharer, rule v1alpha1.SharingRule, c *accessrules.Connection, report func(string)) []rbacv1.PolicyRule {
	var out []rbacv1.PolicyRule
	add := func(open bool, what, group, resource string, names, verbs []string) {
		if len(names) == 0 {
			return
		}
		if !open {
			report(fmt.Sprintf("connection %s does not open %s", c.Name, what))
			return
		}
		resolved, ok := pl.resolve(o.namespace, group, resource, names)
		if !ok {
			return
		}
		out = append(out, rbacv1.PolicyRule{Verbs: verbs, APIGroups: []string{group}, Resources: []string{resource}, ResourceNames: resolved})
	}
	add(c.Configs, "configs", "config.oam.dev", "configs", rule.Configs, []string{"get"})
	add(c.ConfigMaps, "configMaps", "", "configmaps", rule.ConfigMaps, []string{"get"})
	add(c.Secrets, "secrets", "", "secrets", rule.Secrets, []string{"get"})
	for _, obj := range rule.Objects {
		group, resource := kindResource(obj.Kind)
		open := slices.ContainsFunc(c.Rules, func(r accessrules.ConnectionRule) bool {
			return slices.Contains(r.Kinds, obj.Kind) && !slices.ContainsFunc(obj.Verbs, func(v string) bool { return !slices.Contains(r.Verbs, v) })
		})
		add(open, obj.Kind+" "+strings.Join(obj.Verbs, ","), group, resource, obj.Names, obj.Verbs)
	}
	return out
}

// resolve turns a rule's names into RBAC's: a bare * is the whole kind (no names), a glob the objects that match it
// now. ok is false when nothing matches, since an empty resourceNames would grant every object.
func (pl *planner) resolve(namespace, group, resource string, names []string) ([]string, bool) {
	if slices.Contains(names, "*") {
		return nil, true
	}
	var existing []string
	if pl.s.Names != nil {
		existing = pl.s.Names(namespace, group, resource)
	}
	set := map[string]bool{}
	for _, n := range names {
		if !strings.ContainsAny(n, "*?[") {
			set[n] = true
			continue
		}
		for _, e := range existing {
			if ok, _ := path.Match(n, e); ok {
				set[e] = true
			}
		}
	}
	if len(set) == 0 {
		return nil, false
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out, true
}

// kindResource reads Kind.version[.group] as RBAC's group and resource: the kind in lower case, made plural.
func kindResource(kind string) (group, resource string) {
	parts := strings.SplitN(kind, ".", 3)
	if len(parts) == 3 {
		group = parts[2]
	}
	resource = strings.ToLower(parts[0])
	switch {
	case strings.HasSuffix(resource, "y"):
		resource = strings.TrimSuffix(resource, "y") + "ies"
	case strings.HasSuffix(resource, "s"):
		resource += "es"
	default:
		resource += "s"
	}
	return group, resource
}

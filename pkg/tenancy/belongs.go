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
	"slices"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

// Belonging is a Tenant or a project somebody is in, or a Tenant above one.
type Belonging struct {
	Tenant  *v1alpha1.Tenant
	Project *v1alpha1.Project
	// Holds are the roles they have all the time, and Assumes those they may assume for a session. A Tenant above one they
	// are in, and that they are not in themselves, has neither.
	Holds, Assumes []string
}

// In reports whether they are in it, rather than below it.
func (b Belonging) In() bool { return len(b.Holds)+len(b.Assumes) > 0 }

// Belongs is what user, with groups, belongs to: the Tenants, each before those below it, and then the projects. A Tenant's
// people belong to all below it. A Tenant whose chain is broken gives nobody anything.
func Belongs(user string, groups []string, tenants map[string]*v1alpha1.Tenant, projects []*v1alpha1.Project) (in, of []Belonging) {
	is := func(s rbacv1.Subject) bool {
		switch s.Kind {
		case rbacv1.UserKind:
			return s.Name == user
		case rbacv1.GroupKind:
			return slices.Contains(groups, s.Name)
		case rbacv1.ServiceAccountKind:
			return user == "system:serviceaccount:"+s.Namespace+":"+s.Name
		}
		return false
	}
	roleOf := func(p *v1alpha1.Project, chain []*v1alpha1.Tenant) Belonging {
		b := Belonging{Project: p}
		for _, x := range People(p, chain) {
			if !is(x.Subject) {
				continue
			}
			if x.Holds != "" {
				b.Holds = append(b.Holds, string(x.Holds))
			}
			for _, a := range x.Assumes {
				b.Assumes = append(b.Assumes, string(a))
			}
		}
		b.Holds, b.Assumes = ordered(b.Holds), ordered(b.Assumes)
		return b
	}
	reached := map[string]*Belonging{}
	reach := func(chain []*v1alpha1.Tenant) {
		for _, t := range chain {
			if reached[t.Name] == nil {
				reached[t.Name] = &Belonging{Tenant: t}
			}
		}
	}
	for _, name := range sortedKeys(tenants) {
		if ChainProblem(name, tenants) != "" {
			continue
		}
		chain := roles.Chain(name, tenants)
		// Their role in every project here, and admin of the Tenant itself, which a project's admin is not.
		var members []*v1alpha1.Tenant
		b := Belonging{}
		for _, t := range chain {
			for _, a := range t.Spec.Admins {
				switch {
				case !is(a.Subject):
				case a.Assume:
					b.Assumes = append(b.Assumes, RoleTenantAdminName)
				default:
					b.Holds = append(b.Holds, RoleTenantAdminName)
				}
			}
			members = append(members, &v1alpha1.Tenant{Spec: v1alpha1.TenantSpec{Members: t.Spec.Members, StandingGrants: t.Spec.StandingGrants}})
		}
		every := roleOf(&v1alpha1.Project{}, members)
		b.Holds, b.Assumes = ordered(append(b.Holds, every.Holds...)), ordered(append(b.Assumes, every.Assumes...))
		if !b.In() {
			continue
		}
		reach(chain)
		reached[name].Holds, reached[name].Assumes = b.Holds, b.Assumes
	}
	projects = slices.Clone(projects)
	slices.SortFunc(projects, func(a, b *v1alpha1.Project) int { return strings.Compare(ProjectRef(a), ProjectRef(b)) })
	for _, p := range projects {
		if ChainProblem(ProjectTenant(p), tenants) != "" {
			continue
		}
		chain := roles.Chain(ProjectTenant(p), tenants)
		if b := roleOf(p, chain); b.In() {
			of = append(of, b)
			reach(chain)
		}
	}
	paths := map[string]string{}
	for name := range reached {
		for _, t := range roles.Chain(name, tenants) {
			paths[name] += t.Name + "/"
		}
	}
	names := sortedKeys(reached)
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(paths[a], paths[b]) })
	for _, name := range names {
		in = append(in, *reached[name])
	}
	return in, of
}

// ordered is list in order with nothing twice.
func ordered(list []string) []string {
	slices.Sort(list)
	return slices.Compact(list)
}

// Readiness is how a Tenant or a project is doing in a word, and what is wrong with it where something is.
func Readiness(o metav1.Object, conditions []metav1.Condition) (state, message string) {
	switch c := meta.FindStatusCondition(conditions, "Ready"); {
	case o.GetDeletionTimestamp() != nil:
		return "Deleting", ""
	case c == nil:
		return "Pending", ""
	case c.Status != metav1.ConditionTrue:
		return c.Reason, c.Message
	}
	return "Ready", ""
}

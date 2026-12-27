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
	"reflect"
	"slices"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// ParseSubject reads somebody as people write them: a username, user:<name>, group:<name>, or
// serviceaccount:<namespace>/<name>. A username may hold a colon of its own, as oidc:ann does.
func ParseSubject(v string) (rbacv1.Subject, error) {
	kind, name, prefixed := strings.Cut(v, ":")
	if !prefixed || !slices.Contains([]string{"user", "group", "serviceaccount"}, kind) {
		kind, name = "user", v
	}
	if name == "" {
		return rbacv1.Subject{}, fmt.Errorf("%q names nobody: write a username, group:<name> or serviceaccount:<namespace>/<name>", v)
	}
	switch kind {
	case "group":
		return rbacv1.Subject{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: name}, nil
	case "serviceaccount":
		ns, account, ok := strings.Cut(name, "/")
		if !ok || ns == "" || account == "" {
			return rbacv1.Subject{}, fmt.Errorf("a ServiceAccount is serviceaccount:<namespace>/<name>, not %q", v)
		}
		return rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: ns, Name: account}, nil
	}
	return rbacv1.Subject{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: name}, nil
}

// SubjectRef is s as ParseSubject reads it.
func SubjectRef(s rbacv1.Subject) string {
	switch s.Kind {
	case rbacv1.GroupKind:
		return "group:" + s.Name
	case rbacv1.ServiceAccountKind:
		return "serviceaccount:" + s.Namespace + "/" + s.Name
	}
	return "user:" + s.Name
}

func sameSubject(a, b rbacv1.Subject) bool {
	return a.Kind == b.Kind && a.Name == b.Name && a.Namespace == b.Namespace
}

// AddMember is members with who holding hold, if any, and able to assume each of assume, beside what they have already.
func AddMember(members []v1alpha1.Member, who rbacv1.Subject, hold v1alpha1.ProjectRole, assume ...v1alpha1.ProjectRole) []v1alpha1.Member {
	out := slices.Clone(members)
	at := slices.IndexFunc(out, func(m v1alpha1.Member) bool { return sameSubject(m.Subject, who) && (hold == "" || m.Role == hold) })
	if at < 0 {
		if hold == "" && len(assume) == 0 {
			return out
		}
		return append(out, v1alpha1.Member{Subject: who, Role: hold, Assume: slices.Clone(assume)})
	}
	m := *out[at].DeepCopy()
	for _, r := range assume {
		if !slices.Contains(m.Assume, r) {
			m.Assume = append(m.Assume, r)
		}
	}
	out[at] = m
	return out
}

// RemoveMember is members without who, or with roles given, without those of theirs, held or assumed. It reports whether
// they had any.
func RemoveMember(members []v1alpha1.Member, who rbacv1.Subject, roles ...v1alpha1.ProjectRole) ([]v1alpha1.Member, bool) {
	var out []v1alpha1.Member
	had := false
	for _, m := range members {
		if !sameSubject(m.Subject, who) {
			out = append(out, m)
			continue
		}
		if len(roles) == 0 {
			had = true
			continue
		}
		left := *m.DeepCopy()
		if slices.Contains(roles, left.Role) {
			left.Role = ""
		}
		left.Assume = slices.DeleteFunc(left.Assume, func(r v1alpha1.ProjectRole) bool { return slices.Contains(roles, r) })
		if len(left.Assume) == 0 {
			left.Assume = nil
		}
		had = had || !reflect.DeepEqual(left, m)
		if left.Role != "" || len(left.Assume) > 0 {
			out = append(out, left)
		}
	}
	return out, had
}

// SetHeld is members with who holding exactly hold of the roles among, and keeping any other and all they may assume.
func SetHeld(members []v1alpha1.Member, who rbacv1.Subject, among, hold []v1alpha1.ProjectRole) []v1alpha1.Member {
	var out []v1alpha1.Member
	for _, m := range members {
		if sameSubject(m.Subject, who) && slices.Contains(among, m.Role) {
			if len(m.Assume) > 0 {
				out = append(out, v1alpha1.Member{Subject: m.Subject, Assume: m.Assume})
			}
			continue
		}
		out = append(out, m)
	}
	for _, r := range hold {
		out = append(out, v1alpha1.Member{Subject: who, Role: r})
	}
	return out
}

// Person is somebody with a role in a project, from one place: the project itself, or a Tenant above it.
type Person struct {
	Subject rbacv1.Subject
	// Holds is what they hold all the time, and Assumes what they may assume for a session.
	Holds   v1alpha1.ProjectRole
	Assumes []v1alpha1.ProjectRole
	// Tenant is where it comes from; empty for the project's own.
	Tenant string
}

// People are everybody with a role in p, whose Tenants are chain. Where one of them has no standing roles, people and
// groups assume what they would have held.
func People(p *v1alpha1.Project, chain []*v1alpha1.Tenant) []Person {
	standing := !slices.ContainsFunc(chain, func(t *v1alpha1.Tenant) bool { return !t.StandingGrantsEnabled() })
	var out []Person
	add := func(members []v1alpha1.Member, tenant string) {
		for _, m := range members {
			x := Person{Subject: m.Subject, Holds: m.Role, Assumes: slices.Clone(m.Assume), Tenant: tenant}
			if x.Holds != "" && !standing && m.Subject.Kind != rbacv1.ServiceAccountKind {
				if !slices.Contains(x.Assumes, x.Holds) {
					x.Assumes = append(x.Assumes, x.Holds)
				}
				x.Holds = ""
			}
			out = append(out, x)
		}
	}
	add(p.Spec.Members, "")
	for _, t := range chain {
		for _, a := range t.Spec.Admins {
			x := Person{Subject: a.Subject, Holds: v1alpha1.ProjectRoleAdmin, Tenant: t.Name}
			if a.Assume {
				x.Holds, x.Assumes = "", []v1alpha1.ProjectRole{v1alpha1.ProjectRoleAdmin}
			}
			out = append(out, x)
		}
		add(t.Spec.Members, t.Name)
	}
	return out
}

// AddAdmin is admins with who among them, standing or, with assume, only for a session. One who is there already is left
// as they are.
func AddAdmin(admins []v1alpha1.TenantAdmin, who rbacv1.Subject, assume bool) []v1alpha1.TenantAdmin {
	if slices.ContainsFunc(admins, func(a v1alpha1.TenantAdmin) bool { return sameSubject(a.Subject, who) }) {
		return admins
	}
	return append(slices.Clone(admins), v1alpha1.TenantAdmin{Subject: who, Assume: assume})
}

// RemoveAdmin is admins without who, and whether they were among them.
func RemoveAdmin(admins []v1alpha1.TenantAdmin, who rbacv1.Subject) ([]v1alpha1.TenantAdmin, bool) {
	out := slices.DeleteFunc(slices.Clone(admins), func(a v1alpha1.TenantAdmin) bool { return sameSubject(a.Subject, who) })
	return out, len(out) < len(admins)
}

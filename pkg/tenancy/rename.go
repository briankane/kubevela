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
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	rbacv1 "k8s.io/api/rbac/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// velauxRolesByUser are the annotations a Project keeps VelaUX's own roles in, by username.
var velauxRolesByUser = []string{AnnotationVelaUXMemberRoles, "velaux.oam.dev/group-roles"}

// Rename puts each username's new one beside it wherever o, a Tenant, a Project or an AccessRole, names the old: the
// person holds the same under both, so nobody is locked out while they move. With finish it takes the old away where the
// new is there, and leaves one whose new name is not. It reports whether o changed.
func Rename(o client.Object, names map[string]string, finish bool) (bool, error) {
	was := o.DeepCopyObject()
	switch x := o.(type) {
	case *v1alpha1.Tenant:
		x.Spec.Admins = renamed(x.Spec.Admins, func(a *v1alpha1.TenantAdmin) *rbacv1.Subject { return &a.Subject }, names, finish)
		x.Spec.Members = renamed(x.Spec.Members, func(m *v1alpha1.Member) *rbacv1.Subject { return &m.Subject }, names, finish)
		for role, s := range x.Spec.ProjectRoles {
			if s.Sessions != nil && s.Sessions.Approval != nil {
				s.Sessions.Approval.Approvers.Subjects = subjects(s.Sessions.Approval.Approvers.Subjects, names, finish)
				x.Spec.ProjectRoles[role] = s
			}
		}
		if s := x.Spec.AdminSessions; s != nil && s.Approval != nil {
			s.Approval.Approvers.Subjects = subjects(s.Approval.Approvers.Subjects, names, finish)
		}
	case *v1alpha1.Project:
		x.Spec.Members = renamed(x.Spec.Members, func(m *v1alpha1.Member) *rbacv1.Subject { return &m.Subject }, names, finish)
		for _, key := range velauxRolesByUser {
			if err := renameKeys(x, key, names, finish); err != nil {
				return false, err
			}
		}
	case *accessv1alpha1.AccessRole:
		if x.Labels[LabelManaged] == "true" {
			return false, nil
		}
		x.Spec.AssumableBy = subjects(x.Spec.AssumableBy, names, finish)
		x.Spec.ExemptionApprovers = subjects(x.Spec.ExemptionApprovers, names, finish)
		if x.Spec.RequireApproval != nil {
			x.Spec.RequireApproval.Approvers = subjects(x.Spec.RequireApproval.Approvers, names, finish)
		}
	}
	return !reflect.DeepEqual(was, o), nil
}

func subjects(in []rbacv1.Subject, names map[string]string, finish bool) []rbacv1.Subject {
	return renamed(in, func(s *rbacv1.Subject) *rbacv1.Subject { return s }, names, finish)
}

func renamed[T any](in []T, subject func(*T) *rbacv1.Subject, names map[string]string, finish bool) []T {
	has := func(want T) bool {
		return slices.ContainsFunc(in, func(x T) bool { return reflect.DeepEqual(x, want) })
	}
	var out []T
	for _, x := range in {
		to, twin := "", x
		if s := subject(&x); s.Kind == rbacv1.UserKind {
			to = names[s.Name]
		}
		if to != "" {
			subject(&twin).Name = to
		}
		switch {
		case to == "":
			out = append(out, x)
		case finish && has(twin):
		case finish || has(twin):
			out = append(out, x)
		default:
			out = append(out, x, twin)
		}
	}
	return out
}

func renameKeys(o client.Object, key string, names map[string]string, finish bool) error {
	a := o.GetAnnotations()
	if a[key] == "" {
		return nil
	}
	all := map[string][]string{}
	if err := json.Unmarshal([]byte(a[key]), &all); err != nil {
		return fmt.Errorf("the %s annotation: %w", key, err)
	}
	for old, to := range names {
		held, ok := all[old]
		if !ok {
			continue
		}
		if finish {
			if _, there := all[to]; there {
				delete(all, old)
			}
			continue
		}
		for _, r := range held {
			if !slices.Contains(all[to], r) {
				all[to] = append(all[to], r)
			}
		}
	}
	b, err := json.Marshal(all)
	if err != nil {
		return err
	}
	a[key] = string(b)
	return nil
}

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
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// SessionRoles are the roles whose sessions a Tenant sets rules for: those of its projects, and its own admins'.
var SessionRoles = []v1alpha1.ProjectRole{v1alpha1.ProjectRoleAdmin, v1alpha1.ProjectRoleDeveloper, v1alpha1.ProjectRoleOperator,
	v1alpha1.ProjectRoleAuthor, v1alpha1.ProjectRoleViewer, RoleTenantAdminName}

// MinSession is the shortest session a role may be held to, the least the API server mints a token for.
const MinSession = 10 * time.Minute

// The most an attribute may hold.
const (
	maxAttributeKey   = 63
	maxAttributeValue = 256
)

// SessionRules are what a session in role is held to under the last Tenant of chain, root first: every Tenant's rules
// together for a project role, and the last one's own for its admins.
func SessionRules(chain []*v1alpha1.Tenant, role v1alpha1.ProjectRole) v1alpha1.SessionLimits {
	each := make([]*v1alpha1.SessionLimits, 0, len(chain))
	for i, t := range chain {
		switch {
		case role != RoleTenantAdminName:
			each = append(each, t.Spec.ProjectRoles[role].Sessions)
		case i == len(chain)-1:
			each = append(each, t.Spec.AdminSessions)
		}
	}
	spec := strictest(each...)
	out := v1alpha1.SessionLimits{MaxDuration: spec.MaxDuration, RequireReason: spec.RequireReason}
	for _, l := range spec.Limits {
		out.Limits = append(out.Limits, v1alpha1.SessionLimit{Count: l.Count, Per: l.Per, Scope: string(l.Scope)})
	}
	if spec.RequireApproval == nil {
		return out
	}
	out.Approval = &v1alpha1.SessionApproval{Count: spec.RequireApproval.Count, ExpiresAfter: spec.RequireApproval.ExpiresAfter}
	by := &out.Approval.Approvers
	for _, l := range each {
		if l != nil && l.Approval != nil {
			a := l.Approval.Approvers
			by.ProjectAdmins, by.RoleHolders = by.ProjectAdmins || a.ProjectAdmins, by.RoleHolders || a.RoleHolders
			by.Subjects = mergeSubjects(by.Subjects, a.Subjects)
		}
	}
	return out
}

// SetSessions writes on t what it holds role's sessions to, nil for no rules of its own.
func SetSessions(t *v1alpha1.Tenant, role v1alpha1.ProjectRole, rules *v1alpha1.SessionLimits) error {
	if !slices.Contains(SessionRoles, role) {
		return fmt.Errorf("%s is not a role people assume in a Tenant", role)
	}
	if rules != nil {
		if d := rules.MaxDuration.Duration; d != 0 && d < MinSession {
			return errors.New("a session lasts at least 10m")
		}
		for _, l := range rules.Limits {
			if l.Count < 1 || l.Per.Duration <= 0 {
				return errors.New("a limit is a number of sessions, 1 or more, within a time")
			}
		}
		if equality.Semantic.DeepEqual(*rules, v1alpha1.SessionLimits{}) {
			rules = nil
		}
	}
	if role == RoleTenantAdminName {
		t.Spec.AdminSessions = rules
		return nil
	}
	own := t.Spec.ProjectRoles[role]
	own.Sessions = rules
	setRole(t, role, own)
	return nil
}

// setRole writes role's settings on t, one with none left out.
func setRole(t *v1alpha1.Tenant, role v1alpha1.ProjectRole, own v1alpha1.ProjectRoleSettings) {
	if own.Sessions == nil && own.OperationImpact == nil && own.ApproveImpact == nil && own.DestinationAccess == nil {
		if delete(t.Spec.ProjectRoles, role); len(t.Spec.ProjectRoles) == 0 {
			t.Spec.ProjectRoles = nil
		}
		return
	}
	if t.Spec.ProjectRoles == nil {
		t.Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{}
	}
	t.Spec.ProjectRoles[role] = own
}

// ChangeAttributes sets and removes t's attributes. One that a Tenant of above has is that Tenant's, for all below it.
func ChangeAttributes(t *v1alpha1.Tenant, above []*v1alpha1.Tenant, set map[string]string, remove []string) error {
	next := maps.Clone(t.Spec.Attributes)
	for _, k := range remove {
		if _, ok := next[k]; !ok {
			return fmt.Errorf("Tenant %s has no attribute %s", t.Name, k) //nolint:staticcheck // Tenant is a proper noun
		}
		delete(next, k)
	}
	for k, v := range set {
		if k == "" || len(k) > maxAttributeKey {
			return fmt.Errorf("an attribute's key is 1 to %d characters: %q", maxAttributeKey, k)
		}
		if len(v) > maxAttributeValue {
			return fmt.Errorf("attribute %s is longer than %d characters", k, maxAttributeValue)
		}
		for _, a := range above {
			if _, ok := a.Spec.Attributes[k]; ok {
				return fmt.Errorf("attribute %s is set by Tenant %s, for every Tenant below it", k, a.Name)
			}
		}
		if next == nil {
			next = map[string]string{}
		}
		next[k] = v
	}
	if len(next) == 0 {
		next = nil
	}
	t.Spec.Attributes = next
	return nil
}

// AllowDestination adds d to where t's projects may deploy.
func AllowDestination(t *v1alpha1.Tenant, d v1alpha1.DestinationSelector) error {
	if len(d.Clusters) == 0 && d.ClusterSelector == nil {
		return errors.New("name the clusters, or the labels they have")
	}
	if len(d.Envs) == 0 {
		return errors.New("name the namespaces there")
	}
	for _, e := range d.Envs {
		if _, err := path.Match(e, ""); err != nil {
			return fmt.Errorf("%s is not a namespace, or a pattern of them such as payments-*", e)
		}
	}
	if !slices.ContainsFunc(t.Spec.AllowedDestinations, func(x v1alpha1.DestinationSelector) bool { return sameDestination(x, d) }) {
		t.Spec.AllowedDestinations = append(t.Spec.AllowedDestinations, d)
	}
	return nil
}

// DisallowDestination takes d, as it was added, from where t's projects may deploy.
func DisallowDestination(t *v1alpha1.Tenant, d v1alpha1.DestinationSelector) error {
	left := slices.DeleteFunc(slices.Clone(t.Spec.AllowedDestinations), func(x v1alpha1.DestinationSelector) bool { return sameDestination(x, d) })
	if len(left) == len(t.Spec.AllowedDestinations) {
		return fmt.Errorf("Tenant %s has no destination of exactly those clusters and namespaces", t.Name) //nolint:staticcheck // Tenant is a proper noun
	}
	if len(left) == 0 {
		left = nil
	}
	t.Spec.AllowedDestinations = left
	return nil
}

func sameDestination(a, b v1alpha1.DestinationSelector) bool {
	names := func(l []string) []string { return slices.Compact(slices.Sorted(slices.Values(l))) }
	return slices.Equal(names(a.Clusters), names(b.Clusters)) && slices.Equal(names(a.Envs), names(b.Envs)) &&
		(a.ClusterSelector == nil) == (b.ClusterSelector == nil) &&
		metav1.FormatLabelSelector(a.ClusterSelector) == metav1.FormatLabelSelector(b.ClusterSelector)
}

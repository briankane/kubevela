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

package roles

import (
	"context"
	"fmt"
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access"
)

// Wildcard is a role whose wildcard holds use on everything and may assume any role, whatever the Tenants say
// (KEP-2.37, Wildcards already hold use), with who is bound to it.
type Wildcard struct {
	Role    string   `json:"role"`
	Holders []string `json:"holders"`
}

// WildcardHolders are the ClusterRoles with a wildcard verb, or use, on KubeVela's groups, and every binding to one, as
// "<kind> <name> (cluster-wide|in <namespace>)". Kubernetes' own system: roles and a role bound to nobody are left out.
func WildcardHolders(ctx context.Context, c client.Client) ([]Wildcard, error) {
	var crs rbacv1.ClusterRoleList
	if err := c.List(ctx, &crs); err != nil {
		return nil, err
	}
	wild := map[string]bool{}
	for _, cr := range crs.Items {
		if strings.HasPrefix(cr.Name, "system:") {
			continue
		}
		for _, r := range cr.Rules {
			if len(r.ResourceNames) > 0 || !kubevelaGroup(r.APIGroups) {
				continue
			}
			if has(r.Verbs, "*") || has(r.Verbs, access.VerbUse) {
				wild[cr.Name] = true
			}
		}
	}
	holders := map[string][]string{}
	var crbs rbacv1.ClusterRoleBindingList
	if err := c.List(ctx, &crbs); err != nil {
		return nil, err
	}
	for _, b := range crbs.Items {
		if wild[b.RoleRef.Name] {
			for _, s := range b.Subjects {
				holders[b.RoleRef.Name] = append(holders[b.RoleRef.Name], fmt.Sprintf("%s %s (cluster-wide)", strings.ToLower(s.Kind), subjectName(s)))
			}
		}
	}
	var rbs rbacv1.RoleBindingList
	if err := c.List(ctx, &rbs); err != nil {
		return nil, err
	}
	for _, b := range rbs.Items {
		if b.RoleRef.Kind == "ClusterRole" && wild[b.RoleRef.Name] {
			for _, s := range b.Subjects {
				holders[b.RoleRef.Name] = append(holders[b.RoleRef.Name], fmt.Sprintf("%s %s (in %s)", strings.ToLower(s.Kind), subjectName(s), b.Namespace))
			}
		}
	}
	out := make([]Wildcard, 0, len(holders))
	for role, hs := range holders {
		sort.Strings(hs)
		out = append(out, Wildcard{Role: role, Holders: hs})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Role < out[j].Role })
	return out, nil
}

func kubevelaGroup(groups []string) bool {
	for _, g := range []string{"*", GroupCore, GroupCluster, GroupCue, GroupAccess} {
		if has(groups, g) {
			return true
		}
	}
	return false
}

func has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func subjectName(s rbacv1.Subject) string {
	if s.Kind == rbacv1.ServiceAccountKind {
		return s.Namespace + "/" + s.Name
	}
	return s.Name
}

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
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/oam-dev/kubevela/pkg/access"
)

// The roles for work on the Platform hold what the work takes, and nothing that would let one be used to reach another.
func TestThePlatformsRoles(t *testing.T) {
	roles := map[string]rbacv1.ClusterRole{}
	for _, r := range ShippedRoles() {
		roles[r.Name] = r
	}
	may := func(role, verb, group, resource string) bool {
		for _, r := range roles[role].Rules {
			if access.RuleAllows(r, access.Request{Verb: verb, Group: group, Resource: resource}) {
				return true
			}
		}
		return false
	}
	const viewer, operator, admin, publisher, addons = RoleClustersViewer, RoleClustersOperator, RoleClustersAdmin, RoleTemplatesPublisher, RoleAddonsAdmin
	for _, c := range []struct {
		verb, group, resource string
		by                    []string
	}{
		{"list", "core.oam.dev", "spokeclusters", []string{viewer, operator, admin}},
		{"get", "core.oam.dev", "clusterplanerevisions", []string{viewer, operator, admin}},
		{"create", "core.oam.dev", "clusterrollouts", []string{operator, admin}},
		{"patch", "core.oam.dev", "clusterrollouts/status", []string{operator, admin}},
		{"delete", "core.oam.dev", "clusterrollouts", []string{admin}},
		{"create", "core.oam.dev", "operations", []string{operator, admin}},
		{"operate", "cluster.core.oam.dev", "virtualclusters", []string{operator, admin}},
		{"update", "core.oam.dev", "clusterplanes", []string{admin}},
		{"update", "core.oam.dev", "clusterblueprints", []string{admin}},
		{"create", "core.oam.dev", "sharedinfrastructures", []string{admin}},
		{"patch", "core.oam.dev", "spokeclusters", []string{admin}},
		{"patch", "core.oam.dev", "spokeclusters/status", []string{admin}},
		{"create", "core.oam.dev", "clusterplanerevisions", nil},
		{"update", "core.oam.dev", "clusterblueprintrevisions", nil},
		{"delete", "core.oam.dev", "clusterplanerevisions", []string{admin}},
		{"delete", "core.oam.dev", "clusterblueprintrevisions", []string{admin}},
		{"create", "core.oam.dev", "applicationtemplates", []string{publisher}},
		{"create", "core.oam.dev", "applications", []string{addons}},
		{"update", "core.oam.dev", "applications/status", []string{addons}},
		{"create", "core.oam.dev", "componentdefinitions", []string{addons}},
		{"create", "", "secrets", []string{addons}},
		{"create", "", "configmaps", []string{addons}},
		{"get", "", "secrets", []string{addons}},
		{"create", "rbac.authorization.k8s.io", "rolebindings", nil},
		{"create", "access.oam.dev", "accessroles", nil},
		{"create", "core.oam.dev", "tenants", nil},
	} {
		var by []string
		for _, r := range []string{viewer, operator, admin, publisher, addons} {
			if may(r, c.verb, c.group, c.resource) {
				by = append(by, r)
			}
		}
		require.Equal(t, c.by, by, "%s %s.%s", c.verb, c.resource, c.group)
	}
}

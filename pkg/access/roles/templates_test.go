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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTemplates(t *testing.T) {
	in := Inputs{SystemNamespace: "vela-system", Config: FreshInstall(), ApplicationTemplates: []ApplicationTemplate{
		{Namespace: "vela-system", Name: "redis", Category: "Data Base"},
		{Namespace: "vela-system", Name: "plain"},
		{Namespace: "vela-tenant-payments", Name: "redis", Category: "database"},
	}}
	roles := index(Desired(in))
	for role, name := range map[string]string{"vela:templates:vela-system.redis": "vela-system.redis", "vela:templates:vela-tenant-payments.redis": "vela-tenant-payments.redis"} {
		r, ok := roles[role]
		require.True(t, ok, role)
		require.Len(t, r.Rules, 1)
		require.Equal(t, []string{"use"}, r.Rules[0].Verbs)
		require.Equal(t, []string{"core.oam.dev"}, r.Rules[0].APIGroups)
		require.Equal(t, []string{"applicationtemplates"}, r.Rules[0].Resources)
		require.Equal(t, []string{name}, r.Rules[0].ResourceNames)
	}
	level := roles["vela:templates:category:data-base"]
	require.Equal(t, map[string]string{LabelTemplateCategory: "data-base"}, level.AggregationRule.ClusterRoleSelectors[0].MatchLabels)
	require.Equal(t, "data-base", roles["vela:templates:vela-system.redis"].Labels[LabelTemplateCategory])
	require.NotContains(t, roles, "vela:templates:category:database", "a Tenant's own template joins no category somebody else holds")
	require.Empty(t, roles["vela:templates:vela-system.redis"].Labels[LabelCategory], "nor a category of definitions")
	require.Empty(t, roles[RoleTemplatesAll].Rules[0].ResourceNames)
}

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

package onclusters

import (
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestParse(t *testing.T) {
	cfg, err := Parse([]byte(`{"rules":[{"name":"read","subjects":[{"kind":"Group","name":"platform"}],"role":"view"},
		{"name":"full","accessRoles":["clusters-full"],"role":"cluster-admin","clusters":["prod-eu"]}]}`))
	require.NoError(t, err)
	require.Len(t, cfg.Rules, 2)
	cfg, err = Parse(nil)
	require.NoError(t, err)
	require.Empty(t, cfg.Rules)

	for why, raw := range map[string]string{
		"unknown field":             `{"rules":[{"name":"a","subjects":[{"kind":"User","name":"x"}],"role":"view","cluster":["dev"]}]}`,
		"needs a name":              `{"rules":[{"subjects":[{"kind":"User","name":"x"}],"role":"view"}]}`,
		"needs a role":              `{"rules":[{"name":"a","subjects":[{"kind":"User","name":"x"}]}]}`,
		"names nobody":              `{"rules":[{"name":"a","role":"view"}]}`,
		"User or Group":             `{"rules":[{"name":"a","subjects":[{"kind":"ServiceAccount","name":"x"}],"role":"view"}]}`,
		"two rules":                 `{"rules":[{"name":"a","subjects":[{"kind":"User","name":"x"}],"role":"view"},{"name":"a","subjects":[{"kind":"User","name":"y"}],"role":"view"}]}`,
		"clusters or clusterLabels": `{"rules":[{"name":"a","subjects":[{"kind":"User","name":"x"}],"role":"view","clusters":["dev"],"clusterLabels":{"a":"b"}}]}`,
	} {
		_, err := Parse([]byte(raw))
		require.ErrorContains(t, err, why)
	}
}

func TestWhatARuleGives(t *testing.T) {
	hub := Hub{
		Clusters: []Cluster{{Name: "dev"}, {Name: "prod-eu", Labels: map[string]string{"tier": "prod"}}},
		Roles: map[string]rbacv1.ClusterRole{
			"view":   {ObjectMeta: metav1.ObjectMeta{Name: "view"}},
			"reader": {ObjectMeta: metav1.ObjectMeta{Name: "reader"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"get"}, APIGroups: []string{""}, Resources: []string{"pods"}}}},
		},
		AccessRoles: map[string]bool{"clusters-full": true},
	}
	cfg := Config{Rules: []Rule{
		{Name: "read", Subjects: []Subject{{Kind: "Group", Name: "platform"}, {Kind: "User", Name: "sam"}}, Role: "view"},
		{Name: "pods", AccessRoles: []string{"clusters-full"}, Role: "reader", ClusterLabels: map[string]string{"tier": "prod"}},
	}}
	plan := cfg.Plan(hub)
	require.Empty(t, plan.Problems)

	dev := plan.Clusters["dev"]
	require.Empty(t, dev.Roles, "Kubernetes' own roles are there already")
	require.Len(t, dev.Bindings, 1)
	require.Equal(t, "view", dev.Bindings[0].RoleRef.Name)
	require.Equal(t, []rbacv1.Subject{{Kind: "Group", APIGroup: rbacv1.GroupName, Name: "platform"}, {Kind: "User", APIGroup: rbacv1.GroupName, Name: "sam"}}, dev.Bindings[0].Subjects)

	prod := plan.Clusters["prod-eu"]
	require.Len(t, prod.Bindings, 2)
	require.Len(t, prod.Roles, 1)
	require.Equal(t, "vela-cluster-access:reader", prod.Roles[0].Name)
	require.Equal(t, hub.Roles["reader"].Rules, prod.Roles[0].Rules)
	require.Equal(t, prod.Roles[0].Name, prod.Bindings[1].RoleRef.Name)
	require.Equal(t, []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "vela-system", Name: "vela-role-clusters-full"}}, prod.Bindings[1].Subjects)

	// The other half: the way through the hub, to the clusters each rule covers and no other.
	require.Len(t, plan.Hub.Roles, 2)
	require.Equal(t, []string{"dev", "prod-eu"}, plan.Hub.Roles[0].Rules[0].ResourceNames)
	require.Equal(t, []string{"prod-eu"}, plan.Hub.Roles[1].Rules[0].ResourceNames)
	require.Equal(t, []string{"clustergateways/proxy"}, plan.Hub.Roles[1].Rules[0].Resources)
	require.Equal(t, prod.Bindings[1].Subjects, plan.Hub.Bindings[1].Subjects)
}

func TestARuleWithNothingToGive(t *testing.T) {
	hub := Hub{Clusters: []Cluster{{Name: "dev"}}, Roles: map[string]rbacv1.ClusterRole{"view": {}}}
	who := []Subject{{Kind: "User", Name: "sam"}}
	plan := Config{Rules: []Rule{
		{Name: "gone", Subjects: who, Role: "nothing"},
		{Name: "unmade", AccessRoles: []string{"later"}, Role: "view"},
		{Name: "elsewhere", Subjects: who, Role: "view", Clusters: []string{"prod-eu", "local"}},
	}}.Plan(hub)
	require.Empty(t, plan.Clusters["dev"].Bindings)
	require.Empty(t, plan.Hub.Roles, "a proxy rule naming no cluster would be one for every cluster")
	require.Contains(t, plan.Problems["gone"], "no ClusterRole nothing on the hub")
	require.Contains(t, plan.Problems["unmade"], "no AccessRole later")
	require.Contains(t, plan.Problems["elsewhere"], "not joined: prod-eu")
	require.Contains(t, plan.Problems["elsewhere"], "local is the hub")
}

// Taking the last name out must not widen a rule to every cluster.
func TestAnEmptyListIsNoCluster(t *testing.T) {
	hub := Hub{Clusters: []Cluster{{Name: "dev"}}, Roles: map[string]rbacv1.ClusterRole{"view": {}}}
	for _, narrowed := range []string{`"clusters":[]`, `"clusterLabels":{}`} {
		cfg, err := Parse([]byte(`{"rules":[{"name":"a","subjects":[{"kind":"User","name":"sam"}],"role":"view",` + narrowed + `}]}`))
		require.NoError(t, err)
		plan := cfg.Plan(hub)
		require.Empty(t, plan.Clusters, narrowed)
		require.Empty(t, plan.Hub.Roles, narrowed)
		require.Contains(t, plan.Problems["a"], "names no clusters")
	}
}

func TestABindingIsNamedByItsRole(t *testing.T) {
	hub := Hub{Clusters: []Cluster{{Name: "dev"}}, Roles: map[string]rbacv1.ClusterRole{"view": {}, "edit": {}}}
	name := func(role string) string {
		return Config{Rules: []Rule{{Name: "a", Subjects: []Subject{{Kind: "User", Name: "sam"}}, Role: role}}}.Plan(hub).Clusters["dev"].Bindings[0].Name
	}
	require.NotEqual(t, name("view"), name("edit"), "a binding's role cannot be changed, so another role is another binding")
}

func TestDefaults(t *testing.T) {
	role, cfg := Defaults(nil)
	require.Nil(t, role)
	require.Nil(t, cfg)

	who := []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "platform-team"}}
	role, cfg = Defaults(who)
	require.Equal(t, who, role.Spec.AssumableBy)
	require.True(t, role.Spec.RequireReason)
	require.Equal(t, who, role.Spec.RequireApproval.Approvers)
	require.Equal(t, "1h0m0s", role.Spec.MaxDuration.Duration.String())
	got, err := Parse(cfg.Spec.Properties.Raw)
	require.NoError(t, err)
	require.Equal(t, []Rule{
		{Name: "platform-read", Subjects: []Subject{{Kind: "Group", Name: "platform-team"}}, Role: "view"},
		{Name: "platform-full", AccessRoles: []string{role.Name}, Role: "cluster-admin"},
	}, got.Rules)
}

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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

func TestTargetsPointAtTheProjectsEnvironments(t *testing.T) {
	label := func(k, v string) *metav1.LabelSelector {
		return &metav1.LabelSelector{MatchLabels: map[string]string{k: v}}
	}
	tenant := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "shop"}, Spec: v1alpha1.TenantSpec{
		AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local", "eu", "eu-2", "us"}, Envs: []string{"*"}}},
		Targets:             []v1alpha1.Target{{Name: "prod-eu", Environment: "prod", ClusterSelector: label("region", "eu")}}}}
	project := func(name string, spec v1alpha1.ProjectSpec) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: name}, Spec: spec}
	}
	web := project("web", v1alpha1.ProjectSpec{
		Environments:        []v1alpha1.ProjectEnvironment{{Name: "prod", Clusters: []string{"eu", "eu-2", "us"}}, {Name: "dev", Clusters: []string{"local"}}},
		AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"us"}, Envs: []string{"shop-api-prod"}}},
		Targets: []v1alpha1.Target{{Name: "everywhere", Environment: "prod"}, {Name: "home"}, {Name: "us", Environment: "prod", Clusters: []string{"us"}},
			{Name: "either", Environment: "prod", Clusters: []string{"us"}, ClusterSelector: label("tier", "gold")},
			{Name: "too-far", Environment: "dev", Clusters: []string{"us"}}, {Name: "lost", Environment: "qa"},
			{Name: "theirs", Environment: "shop/api/prod"}, {Name: "ungranted", Environment: "shop/api/dev"}, {Name: "prod-eu", Environment: "dev"}}})
	api := project("api", v1alpha1.ProjectSpec{Environments: []v1alpha1.ProjectEnvironment{{Name: "prod"}, {Name: "dev"}}})
	envs := map[string][]v1alpha1.EnvironmentStatus{}
	projects := map[string]*v1alpha1.Project{"shop-web": web, "shop-api": api}
	for ns, p := range projects {
		for _, e := range access.ProjectEnvironments(p) {
			envs[ns] = append(envs[ns], v1alpha1.EnvironmentStatus{Name: e.Name, Namespace: access.EnvironmentNamespace(p, e), Phase: v1alpha1.NamespaceReady})
		}
	}
	plan := Compute(State{Tenants: map[string]*v1alpha1.Tenant{"shop": tenant}, Projects: projects, Environments: envs,
		Clusters: []roles.Cluster{{Name: "local"}, {Name: "eu", Labels: map[string]string{"region": "eu"}},
			{Name: "eu-2", Labels: map[string]string{"region": "eu", "tier": "gold"}}, {Name: "us"}},
		Bound: map[string][]string{"shop-web": {"shop"}, "shop-api": {"shop"}},
		Roles: func(string) (rbacv1.ClusterRole, bool) { return rbacv1.ClusterRole{}, false }})

	res := plan.Projects["shop-web"]
	require.Equal(t, []string{"eu/shop-web-prod", "eu-2/shop-web-prod", "us/shop-web-prod"}, res.EnvironmentDestinations["prod"])
	require.Equal(t, []string{"local/shop-web", "eu/shop-web", "eu-2/shop-web", "us/shop-web"}, res.EnvironmentDestinations["default"], "the hub is among them, first")
	got := map[string]v1alpha1.TargetStatus{}
	for _, s := range res.Targets {
		got[s.Name] = s
	}
	for name, want := range map[string][]string{
		"prod-eu":    {"eu/shop-web-prod", "eu-2/shop-web-prod"},
		"everywhere": {"eu/shop-web-prod", "eu-2/shop-web-prod", "us/shop-web-prod"},
		"home":       {"local/shop-web", "eu/shop-web", "eu-2/shop-web", "us/shop-web"},
		"us":         {"us/shop-web-prod"},
		"either":     {"eu-2/shop-web-prod", "us/shop-web-prod"},
		"theirs":     {"us/shop-api-prod"},
	} {
		require.Equal(t, want, got[name].Destinations, name)
		require.Empty(t, got[name].Message, name)
	}
	for name, want := range map[string]string{
		"too-far": "environment dev does not allow cluster us", "lost": "no environment qa", "ungranted": "is not granted environment shop/api/dev",
	} {
		require.Empty(t, got[name].Destinations, name)
		require.Contains(t, got[name].Message, want, name)
	}
	require.Equal(t, "shop", got["prod-eu"].Tenant, "the Tenant's stands")
	require.Len(t, res.Problems, 1)
	require.Contains(t, res.Problems[0].Reason, "target prod-eu is Tenant shop's")
	require.Equal(t, []v1alpha1.TargetStatus{{Name: "prod-eu", Tenant: "shop", Environment: "prod", Destinations: []string{"eu/shop-api-prod", "eu-2/shop-api-prod"}}},
		plan.Projects["shop-api"].Targets, "a Tenant's target is each project's own environment")
}

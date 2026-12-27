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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

func TestEnvironmentsAreDeployableWithoutAGrant(t *testing.T) {
	eu, us := roles.Cluster{Name: "prod-eu", Labels: map[string]string{"tier": "prod"}}, roles.Cluster{Name: "prod-us", Labels: map[string]string{"tier": "prod"}}
	other := roles.Cluster{Name: "other"}
	env := func(name string, clusters ...string) v1alpha1.ProjectEnvironment {
		return v1alpha1.ProjectEnvironment{Name: name, Clusters: clusters}
	}
	prodOnly := []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"x"}}, {ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "prod"}}, Envs: []string{"x"}}}
	for _, tc := range []struct {
		name     string
		ceiling  []v1alpha1.DestinationSelector
		spec     v1alpha1.ProjectSpec
		conflict string
		want     []string
		problem  string
	}{
		{name: "no limit on the Tenant is the hub alone", spec: v1alpha1.ProjectSpec{Environments: []v1alpha1.ProjectEnvironment{env("prod")}},
			want: []string{"local/shop-web-prod"}},
		{name: "default reaches the Tenant's clusters unlisted", ceiling: prodOnly, want: []string{"prod-eu/shop-web", "prod-us/shop-web"}},
		{name: "an unnamed entry narrows default", ceiling: prodOnly, spec: v1alpha1.ProjectSpec{Environments: []v1alpha1.ProjectEnvironment{env("", "prod-eu")}},
			want: []string{"prod-eu/shop-web"}},
		{name: "the project's clusters narrow every environment", ceiling: prodOnly,
			spec: v1alpha1.ProjectSpec{Clusters: []string{"prod-us"}, Environments: []v1alpha1.ProjectEnvironment{env("prod")}},
			want: []string{"prod-us/shop-web", "prod-us/shop-web-prod"}},
		{name: "an environment never reaches past the Tenant", ceiling: prodOnly,
			spec:    v1alpha1.ProjectSpec{Environments: []v1alpha1.ProjectEnvironment{env("prod", "prod-eu", "other")}},
			want:    []string{"prod-eu/shop-web", "prod-eu/shop-web-prod", "prod-us/shop-web"},
			problem: "environment prod may not use cluster other"},
		{name: "nor past the project", ceiling: prodOnly,
			spec:    v1alpha1.ProjectSpec{Clusters: []string{"prod-eu"}, Environments: []v1alpha1.ProjectEnvironment{env("prod", "prod-us")}},
			want:    []string{"prod-eu/shop-web"},
			problem: "environment prod may not use cluster prod-us"},
		{name: "one whose namespace another holds reaches nothing", spec: v1alpha1.ProjectSpec{Environments: []v1alpha1.ProjectEnvironment{env("prod")}},
			conflict: "prod"},
		{name: "an adopted one runs where a hub admin says", ceiling: []v1alpha1.DestinationSelector{{Clusters: []string{"prod-eu"}, Envs: []string{"checkout-*"}}},
			spec: v1alpha1.ProjectSpec{Clusters: []string{"prod-eu"}, Environments: []v1alpha1.ProjectEnvironment{{Name: "dev", Namespace: "dev",
				AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"prod-eu"}, Envs: []string{"checkout-dev"}}}}}},
			want: []string{"prod-eu/checkout-dev", "prod-eu/shop-web"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "web"}, Spec: tc.spec}
			var held []v1alpha1.EnvironmentStatus
			for _, e := range access.ProjectEnvironments(p) {
				s := v1alpha1.EnvironmentStatus{Name: e.Name, Namespace: access.EnvironmentNamespace(p, e), Phase: v1alpha1.NamespaceReady}
				if e.Name == tc.conflict {
					s.Phase = v1alpha1.NamespaceConflict
				}
				held = append(held, s)
			}
			plan := Compute(State{Tenants: map[string]*v1alpha1.Tenant{"shop": {ObjectMeta: metav1.ObjectMeta{Name: "shop"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: tc.ceiling}}},
				Projects: map[string]*v1alpha1.Project{"shop-web": p}, Clusters: []roles.Cluster{{Name: "local"}, eu, us, other},
				Bound: map[string][]string{"shop-web": {"shop"}}, Environments: map[string][]v1alpha1.EnvironmentStatus{"shop-web": held},
				Roles: func(string) (rbacv1.ClusterRole, bool) { return rbacv1.ClusterRole{}, false }})
			res := plan.Projects["shop-web"]
			require.ElementsMatch(t, tc.want, res.Destinations)
			var problems []string
			for _, x := range res.Problems {
				problems = append(problems, x.Reason)
			}
			if tc.problem == "" {
				require.Empty(t, problems)
			} else {
				require.Contains(t, strings.Join(problems, "; "), tc.problem)
			}
			for _, pair := range tc.want {
				require.Contains(t, bindingsIn(plan, "shop-web"), "vela:destinations:"+strings.Replace(pair, "/", ".", 1))
			}
		})
	}
}

func TestNothingAllowedIsTheHubAlone(t *testing.T) {
	clusters := []roles.Cluster{{Name: "local"}, {Name: "eu"}}
	compute := func(tenant, ns string, tn v1alpha1.TenantSpec, spec v1alpha1.ProjectSpec) *ProjectResult {
		return Compute(State{Tenants: map[string]*v1alpha1.Tenant{tenant: {ObjectMeta: metav1.ObjectMeta{Name: tenant}, Spec: tn}},
			Projects: map[string]*v1alpha1.Project{ns: {ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(tenant), Name: "web"}, Spec: spec}},
			Clusters: clusters, Bound: map[string][]string{ns: {tenant}},
			Roles: func(string) (rbacv1.ClusterRole, bool) { return rbacv1.ClusterRole{}, false }}).Projects[ns]
	}
	for name, spec := range map[string]v1alpha1.ProjectSpec{
		"a remote cluster":             {AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"eu"}, Envs: []string{"tools"}}}},
		"a remote cluster by label":    {AllowedDestinations: []v1alpha1.DestinationSelector{{ClusterSelector: &metav1.LabelSelector{}, Envs: []string{"tools"}}}},
		"a cluster and an env":         {Clusters: []string{"eu"}, Envs: []string{"tools"}},
		"someone's namespace, the hub": {AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"kube-system"}}}},
	} {
		res := compute("shop", "shop-web", v1alpha1.TenantSpec{}, spec)
		require.Empty(t, res.Destinations, name)
		require.NotEmpty(t, res.Problems, name)
		require.Contains(t, res.Problems[0].Reason, "allows Tenant shop no", name)
	}
	allowed := v1alpha1.TenantSpec{AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"eu"}, Envs: []string{"tools"}}}}
	require.Equal(t, []string{"eu/tools"}, compute("shop", "shop-web", allowed,
		v1alpha1.ProjectSpec{AllowedDestinations: allowed.AllowedDestinations}).Destinations)

	require.True(t, roles.WithinDestinationCeiling(nil, clusters[1]), "no Tenant above is the Platform's own choice")
	require.True(t, roles.WithinDestinationCeiling([]*v1alpha1.Tenant{{ObjectMeta: metav1.ObjectMeta{Name: PlatformTenant()}}}, clusters[1]))
}

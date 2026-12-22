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
	authorizationv1 "k8s.io/api/authorization/v1"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func TestFromVelaUX(t *testing.T) {
	m := FromVelaUX(VelaUXData{
		Projects: []VelaUXProject{{Name: "shop", Alias: "Shop", Owner: "ann", Namespace: "shop"}, {Name: "ops"}},
		Envs: []VelaUXEnv{
			{Name: "dev", Project: "shop", Namespace: "shop-dev", Targets: []string{"hub-dev", "eu-dev"}},
			{Name: "prod", Alias: "Production", Project: "shop", Namespace: "shop-prod", Targets: []string{"eu-prod", "gone"}},
			{Name: "stolen", Project: "ops", Namespace: "shop-prod"},
		},
		Targets: []VelaUXTarget{
			{Name: "hub-dev", Project: "shop", Cluster: "local", Namespace: "shop-dev"},
			{Name: "eu-dev", Project: "shop", Cluster: "eu", Namespace: "shop"},
			{Name: "eu-prod", Project: "shop", Cluster: "eu"},
		},
		Members: []VelaUXMember{
			{Username: "ann", Project: "shop", Roles: []string{"project-admin"}},
			{Username: "bob", Project: "shop", Roles: []string{"app-developer", "deployer"}},
		},
		Roles:         map[string]map[string][]string{"shop": {"deployer": {"app-management"}}},
		PlatformRoles: map[string][]string{"root": {"admin"}},
	})

	require.Len(t, m.Tenants, 2)
	shop := m.Tenants[0]
	require.Equal(t, "shop", shop.Name)
	require.Equal(t, []v1alpha1.Member{
		{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "ann"}, Role: v1alpha1.ProjectRoleAdmin},
		{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "bob"}, Role: v1alpha1.ProjectRoleDeveloper},
	}, shop.Spec.Members)

	byName := map[string]v1alpha1.Project{}
	for _, p := range m.Projects {
		byName[ProjectNamespace(&p)] = p
		require.Equal(t, ProjectNamespace(&p), p.Spec.Namespace, "every namespace is adopted where it is: nothing moves")
		require.Equal(t, TenantNamespace(ProjectTenant(&p)), p.Namespace)
	}
	require.ElementsMatch(t, []string{"shop", "shop-dev", "shop-prod", "ops"}, keysOf(byName))
	require.Equal(t, []v1alpha1.DestinationSelector{{Clusters: []string{"eu"}, Envs: []string{"shop"}}}, byName["shop-dev"].Spec.AllowedDestinations,
		"the hub's own namespace is implicit; other targets are pins")
	require.Equal(t, []v1alpha1.DestinationSelector{{Clusters: []string{"eu"}, Envs: []string{"shop-prod"}}}, byName["shop-prod"].Spec.AllowedDestinations)
	require.Equal(t, "shop", ProjectTenant(&[]v1alpha1.Project{byName["shop-prod"]}[0]), "a namespace two projects claim stays with the first")
	require.Equal(t, "prod", byName["shop-prod"].Name, "named in its Tenant without the Tenant's prefix")
	require.Equal(t, "Production", byName["shop-prod"].Annotations[AnnotationAlias])
	require.Equal(t, "prod", byName["shop-prod"].Annotations[AnnotationVelaUXEnv])
	require.JSONEq(t, `["eu-prod","gone"]`, byName["shop-prod"].Annotations[AnnotationVelaUXEnvTargets])
	require.Equal(t, "ann", shop.Annotations[AnnotationVelaUXOwner])
	require.Equal(t, "shop", shop.Spec.Namespace, "the VelaUX project's namespace is the Tenant's, and its home Project's")
	require.JSONEq(t, `{"bob":["deployer"]}`, shop.Annotations[AnnotationVelaUXMemberRoles], "VelaUX keeps checking custom roles")
	require.JSONEq(t, `{"hub-dev":{"cluster":"local","namespace":"shop-dev"},"eu-dev":{"cluster":"eu","namespace":"shop"},"eu-prod":{"cluster":"eu"}}`,
		shop.Annotations[AnnotationVelaUXTargets], "named targets stay readable from the Tenant")
	_, hasHome := byName["shop"].Annotations[AnnotationVelaUXEnv]
	require.False(t, hasHome, "the Config namespace is no env")

	all := strings.Join(m.Report, "\n")
	for _, want := range []string{
		"user bob holds custom role deployer in VelaUX project shop (permissions app-management): VelaUX keeps it, tenancy does not",
		"env prod names target gone",
		"target eu-prod names no namespace: pinned as eu/shop-prod",
		"namespace shop-prod is used by VelaUX projects shop and ops",
		"user root holds VelaUX platform roles admin",
	} {
		require.Contains(t, all, want)
	}
}

func keysOf[V any](m map[string]V) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestVelaUXRoleOfTheShippedRoles(t *testing.T) {
	rulesOf := func(role v1alpha1.ProjectRole) []authorizationv1.ResourceRule {
		for _, cr := range ShippedRoles() {
			if cr.Name == ProjectRoleName(role) {
				var out []authorizationv1.ResourceRule
				for _, r := range cr.Rules {
					out = append(out, authorizationv1.ResourceRule{Verbs: r.Verbs, APIGroups: r.APIGroups, Resources: r.Resources, ResourceNames: r.ResourceNames})
				}
				return out
			}
		}
		t.Fatalf("no shipped role %s", role)
		return nil
	}
	for role, want := range map[v1alpha1.ProjectRole]string{
		v1alpha1.ProjectRoleAdmin:     "project-admin",
		v1alpha1.ProjectRoleDeveloper: "app-developer",
		v1alpha1.ProjectRoleAuthor:    "app-developer",
		v1alpha1.ProjectRoleOperator:  "project-viewer",
		v1alpha1.ProjectRoleViewer:    "project-viewer",
	} {
		require.Equal(t, want, VelaUXRoleOf(rulesOf(role)), role)
	}
	require.Equal(t, "project-admin", VelaUXRoleOf([]authorizationv1.ResourceRule{{Verbs: []string{"*"}, APIGroups: []string{"*"}, Resources: []string{"*"}}}), "cluster-admin")
	require.Equal(t, "", VelaUXRoleOf([]authorizationv1.ResourceRule{{Verbs: []string{"create"}, APIGroups: []string{"authorization.k8s.io"}, Resources: []string{"selfsubjectaccessreviews"}}}))
	require.Equal(t, "", VelaUXRoleOf([]authorizationv1.ResourceRule{{Verbs: []string{"list"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"applications"}, ResourceNames: []string{"one"}}}),
		"a named object is not the project")
}

func TestFromVelaUXLeavesKubeVelasNamespacesToThePlatform(t *testing.T) {
	m := FromVelaUX(VelaUXData{
		Projects: []VelaUXProject{{Name: "system", Alias: "System", Namespace: "vela-system"}},
		Envs:     []VelaUXEnv{{Name: "system", Project: "system", Namespace: "vela-system"}, {Name: "tools", Project: "system", Namespace: "tools"}},
	})
	require.Len(t, m.Tenants, 1)
	require.Empty(t, m.Tenants[0].Spec.Namespace)
	require.Len(t, m.Projects, 1)
	require.Equal(t, "tools", m.Projects[0].Spec.Namespace)
	require.Contains(t, m.Report, "namespace vela-system, of VelaUX project system, is KubeVela's own: the Platform Tenant holds it, so add its people there")
}

func TestFromVelaUXLeavesOutWhatVelaUXSynced(t *testing.T) {
	m := FromVelaUX(VelaUXData{
		Projects: []VelaUXProject{{Name: "default", Namespace: "default"}},
		Envs: []VelaUXEnv{
			{Name: "syc-orders", Project: "default", Namespace: "orders", Description: VelaUXSyncedDescription, Targets: []string{"syc-eu-orders"}},
			{Name: "mine", Project: "default", Namespace: "mine", Targets: []string{"syc-eu-used"}},
		},
		Targets: []VelaUXTarget{
			{Name: "syc-eu-orders", Project: "default", Cluster: "eu", Namespace: "orders"},
			{Name: "syc-eu-used", Project: "default", Cluster: "eu", Namespace: "used"},
		},
	})
	var held []string
	for _, p := range m.Projects {
		held = append(held, p.Spec.Namespace)
		if p.Spec.Namespace == "mine" {
			require.Equal(t, []v1alpha1.DestinationSelector{{Clusters: []string{"eu"}, Envs: []string{"used"}}}, p.Spec.AllowedDestinations, "a synced target an env of VelaUX's uses stays")
		}
	}
	require.ElementsMatch(t, []string{"default", "mine"}, held)
	require.Len(t, m.Synced, 2)
	require.Empty(t, m.Report)
}

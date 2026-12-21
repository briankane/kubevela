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
	require.Equal(t, "shop", shop.Spec.Home, "the project's Config namespace is the Tenant's home")
	require.Equal(t, []v1alpha1.Member{
		{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "ann"}, Role: v1alpha1.ProjectRoleAdmin},
		{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "bob"}, Role: v1alpha1.ProjectRoleDeveloper},
	}, shop.Spec.Members)

	byName := map[string]v1alpha1.Project{}
	for _, p := range m.Projects {
		byName[p.Name] = p
		require.Equal(t, "true", p.Annotations[AnnotationAdopt], "every namespace is adopted where it is: nothing moves")
	}
	require.ElementsMatch(t, []string{"shop", "shop-dev", "shop-prod", "ops"}, keysOf(byName))
	require.Equal(t, []v1alpha1.TargetSelector{{Cluster: "eu", Envs: []string{"shop"}}}, byName["shop-dev"].Spec.Targets,
		"the hub's own namespace is implicit; other targets are pins")
	require.Equal(t, []v1alpha1.TargetSelector{{Cluster: "eu", Envs: []string{"shop-prod"}}}, byName["shop-prod"].Spec.Targets)
	require.Equal(t, "shop", byName["shop-prod"].Spec.Tenant, "a namespace two projects claim stays with the first")
	require.Equal(t, "Production", byName["shop-prod"].Annotations[AnnotationAlias])
	require.Equal(t, "prod", byName["shop-prod"].Annotations[AnnotationVelaUXEnv])
	require.JSONEq(t, `["eu-prod","gone"]`, byName["shop-prod"].Annotations[AnnotationVelaUXEnvTargets])
	require.Equal(t, "ann", shop.Annotations[AnnotationVelaUXOwner])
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

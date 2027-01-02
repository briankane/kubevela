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
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
)

func TestFromVelaUX(t *testing.T) {
	m := FromVelaUX(VelaUXData{
		Projects: []VelaUXProject{{Name: "shop", Alias: "Shop", Owner: "ann", Namespace: "shop"}, {Name: "ops"}, {Name: "solo", Namespace: "solo"}},
		Envs: []VelaUXEnv{
			{Name: "dev", Project: "shop", Namespace: "shop-dev", Targets: []string{"hub-dev", "eu-dev", "eu-qa"}},
			{Name: "prod", Alias: "Production", Project: "shop", Namespace: "shop-prod", Targets: []string{"eu-prod", "gone"}},
			{Name: "idle", Project: "shop", Namespace: "shop-idle"},
			{Name: "stolen", Project: "ops", Namespace: "shop-prod"},
			{Name: "main", Alias: "Main", Project: "solo", Namespace: "solo", Targets: []string{"us"}},
		},
		Targets: []VelaUXTarget{
			{Name: "hub-dev", Project: "shop", Cluster: "local", Namespace: "shop-dev"},
			{Name: "eu-dev", Alias: "Europe, dev", Project: "shop", Cluster: "eu", Namespace: "checkout-dev"},
			{Name: "eu-qa", Project: "shop", Cluster: "eu", Namespace: "checkout-qa"},
			{Name: "eu-prod", Project: "shop", Cluster: "eu"},
			{Name: "unused", Project: "shop", Cluster: "eu", Namespace: "x"},
			{Name: "us", Project: "solo", Cluster: "us", Namespace: "solo"},
		},
		Members: []VelaUXMember{
			{Username: "ann", Project: "shop", Roles: []string{"project-admin"}},
			{Username: "bob", Project: "shop", Roles: []string{"app-developer", "deployer"}},
		},
		Roles:         map[string]map[string][]string{"shop": {"deployer": {"app-management"}}},
		PlatformRoles: map[string][]string{"root": {"admin"}},
		Labels:        map[string]map[string]string{"solo": {LabelMigrateTenant: "Media"}},
	})

	byName := map[string]v1alpha1.Project{}
	for _, p := range m.Projects {
		byName[ProjectRef(&p)] = p
	}
	require.ElementsMatch(t, []string{"migrated/shop", "migrated/ops", "media/solo"}, keysOf(byName), "a project stays a project; its namespace's label picks the Tenant")
	shop := byName["migrated/shop"]
	require.Equal(t, "shop", shop.Spec.Namespace, "its namespace, with its Configs, stays where it is")
	at := func(clusters, env string) v1alpha1.DestinationSelector {
		return v1alpha1.DestinationSelector{Clusters: []string{clusters}, Envs: []string{env}}
	}
	require.Equal(t, []v1alpha1.ProjectEnvironment{
		{Name: "default", Clusters: []string{"local"}},
		{Name: "dev", Namespace: "shop-dev", AllowedDestinations: []v1alpha1.DestinationSelector{at("local", "shop-dev"), at("eu", "checkout-dev"), at("eu", "checkout-qa")}},
		{Name: "dev-eu-qa", AllowedDestinations: []v1alpha1.DestinationSelector{at("eu", "checkout-qa")}},
		{Name: "idle", Namespace: "shop-idle", Clusters: []string{"local"}},
		{Name: "prod", Namespace: "shop-prod", AllowedDestinations: []v1alpha1.DestinationSelector{at("eu", "shop-prod")}},
	}, shop.Spec.Environments, "an env stays an environment, reaching what its targets did and no more")
	require.Equal(t, []v1alpha1.Target{
		{Name: "eu-dev", Environment: "dev", Clusters: []string{"eu"}}, {Name: "eu-prod", Environment: "prod", Clusters: []string{"eu"}},
		{Name: "eu-qa", Environment: "dev-eu-qa", Clusters: []string{"eu"}}, {Name: "hub-dev", Environment: "dev", Clusters: []string{"local"}},
	}, shop.Spec.Targets, "a target stays a target, with its name")
	require.Equal(t, []v1alpha1.Member{
		{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "ann"}, Role: v1alpha1.ProjectRoleAdmin},
		{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "bob"}, Role: v1alpha1.ProjectRoleDeveloper},
	}, shop.Spec.Members)
	require.Equal(t, "ann", shop.Annotations[AnnotationVelaUXOwner])
	require.Equal(t, "Shop", shop.Annotations[AnnotationAlias])
	require.JSONEq(t, `{"bob":["deployer"]}`, shop.Annotations[AnnotationVelaUXMemberRoles], "VelaUX keeps checking custom roles")
	require.JSONEq(t, `{"prod":{"alias":"Production"}}`, shop.Annotations[AnnotationVelaUXEnvironments])
	require.JSONEq(t, `{"eu-dev":{"name":"eu-dev","alias":"Europe, dev"},"eu-prod":{"name":"eu-prod"},"eu-qa":{"name":"eu-qa"},"hub-dev":{"name":"hub-dev"}}`,
		shop.Annotations[AnnotationVelaUXTargets], "and VelaUX's name for it")

	solo := byName["media/solo"]
	require.Equal(t, "solo", solo.Spec.Namespace)
	require.Equal(t, []v1alpha1.ProjectEnvironment{{Name: "default", AllowedDestinations: []v1alpha1.DestinationSelector{at("us", "solo")}}}, solo.Spec.Environments,
		"an env in the project's own namespace is its default one")
	require.Equal(t, "main", solo.Annotations[AnnotationVelaUXEnv], "VelaUX still knows it by its name")
	require.JSONEq(t, `{"default":{"alias":"Main"}}`, solo.Annotations[AnnotationVelaUXEnvironments])
	require.Equal(t, "default", solo.Spec.Targets[0].Environment)

	require.Len(t, m.Tenants, 2)
	require.Equal(t, "media", m.Tenants[0].Name)
	require.Equal(t, []v1alpha1.DestinationSelector{at("us", "solo")}, m.Tenants[0].Spec.AllowedDestinations)
	require.Equal(t, MigratedTenant, m.Tenants[1].Name)
	require.Equal(t, []v1alpha1.DestinationSelector{{Clusters: []string{"eu"}, Envs: []string{"checkout-dev", "checkout-qa", "shop-prod"}},
		{Clusters: []string{"local"}, Envs: []string{"ops", "shop", "shop-dev", "shop-idle"}}}, m.Tenants[1].Spec.AllowedDestinations)
	require.Empty(t, m.Tenants[1].Spec.Members, "people belong to their project, not to everyone's Tenant")

	all := strings.Join(m.Report, "\n")
	for _, want := range []string{
		"user bob holds custom role deployer in VelaUX project shop (permissions app-management): VelaUX keeps it, tenancy does not",
		"env prod names target gone",
		"target eu-prod names no namespace: it is eu/shop-prod",
		"env stolen of VelaUX project ops uses namespace shop-prod, which project shop holds",
		"target eu-qa is in another namespace of cluster eu than the rest of env dev: it becomes environment dev-eu-qa",
		"target unused is in no env",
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
	require.Len(t, m.Projects, 1)
	require.Empty(t, m.Projects[0].Spec.Namespace, "it gets one of its own")
	require.Len(t, m.Projects[0].Spec.Environments, 2)
	require.Equal(t, "tools", m.Projects[0].Spec.Environments[1].Namespace)
	require.Contains(t, m.Report, "namespace vela-system, of VelaUX project system, is KubeVela's own: the Platform holds it, so add its people there")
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
	require.Len(t, m.Projects, 1)
	require.Equal(t, []v1alpha1.ProjectEnvironment{{Name: "default", Clusters: []string{"local"}},
		{Name: "mine", Namespace: "mine", AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"eu"}, Envs: []string{"used"}}}}}, m.Projects[0].Spec.Environments,
		"a synced target an env of VelaUX's uses stays")
	require.Len(t, m.Synced, 2)
	require.Empty(t, m.Report)
}

func TestEveryMemberReadsTheProjectsConfigTemplates(t *testing.T) {
	roles := map[string]rbacv1.ClusterRole{}
	for _, cr := range ShippedRoles() {
		roles[cr.Name] = cr
	}
	allows := func(role v1alpha1.ProjectRole, verb string) bool {
		req := access.Request{Verb: verb, Group: "config.oam.dev", Resource: "configtemplates"}
		return slices.ContainsFunc(roles[ProjectRoleName(role)].Rules, func(r rbacv1.PolicyRule) bool { return access.RuleAllows(r, req) })
	}
	for _, role := range []v1alpha1.ProjectRole{v1alpha1.ProjectRoleViewer, v1alpha1.ProjectRoleDeveloper, v1alpha1.ProjectRoleOperator, v1alpha1.ProjectRoleAdmin, v1alpha1.ProjectRoleAuthor} {
		require.True(t, allows(role, "list"), role)
		require.False(t, allows(role, "create"), role)
	}
}

// An ApplicationRevision holds the code of every definition its Application used.
func TestNoProjectRoleReadsAnApplicationRevisionItself(t *testing.T) {
	for _, cr := range ShippedRoles() {
		// Placing resources in a project is any resource, by nature of the grant.
		if cr.Name == RoleDeployer || cr.Name == RoleProjectUser {
			continue
		}
		for _, verb := range []string{"get", "list", "watch"} {
			for _, resource := range []string{"applicationrevisions", "definitionrevisions"} {
				req := access.Request{Verb: verb, Group: "core.oam.dev", Resource: resource}
				require.False(t, slices.ContainsFunc(cr.Rules, func(r rbacv1.PolicyRule) bool { return access.RuleAllows(r, req) }), "%s may %s %s", cr.Name, verb, resource)
			}
		}
	}
	viewer := access.Request{Verb: "list", Group: "vela.oam.dev", Resource: "revisions"}
	for _, cr := range ShippedRoles() {
		if cr.Name == ProjectRoleName(v1alpha1.ProjectRoleViewer) {
			require.True(t, slices.ContainsFunc(cr.Rules, func(r rbacv1.PolicyRule) bool { return access.RuleAllows(r, viewer) }))
		}
	}
}

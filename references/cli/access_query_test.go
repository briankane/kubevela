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

package cli

import (
	"context"
	"encoding/json"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"sigs.k8s.io/yaml"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	common2 "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func TestParseThing(t *testing.T) {
	g, r, n, err := parseThing("componentdefinitions/vela-system.aws-rds")
	require.NoError(t, err)
	require.Equal(t, []string{"core.oam.dev", "componentdefinitions", "vela-system.aws-rds"}, []string{g, r, n})
	g, r, _, err = parseThing("widgets.example.com/a")
	require.NoError(t, err)
	require.Equal(t, []string{"example.com", "widgets"}, []string{g, r})
	_, _, _, err = parseThing("widgets/a")
	require.ErrorContains(t, err, "<resource>.<group>")
}

func TestFoldImpacts(t *testing.T) {
	require.Equal(t, []string{"developer", "invoke module:pg (safe, disruptive)", "operate local"},
		foldImpacts([]string{"invoke module:pg:impact:disruptive", "developer", "invoke module:pg:impact:safe", "operate local"}))
}

func TestMigrate(t *testing.T) {
	restricted := func(name string, r *common2.DefinitionRestrictions) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system"},
			Spec: v1beta1.ComponentDefinitionSpec{Restrictions: r}}
	}
	record := func(table, name string, data string) *corev1.ConfigMap {
		return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "kubevela", Name: name, Labels: map[string]string{"table": table}},
			BinaryData: map[string][]byte{"data": []byte(data)}}
	}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		restricted("aws-rds", &common2.DefinitionRestrictions{Namespaces: []string{"data-platform", "legacy", "shop-dev"}}),
		restricted("by-label", &common2.DefinitionRestrictions{NamespaceSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"team": "x"}}}),
		restricted("by-glob", &common2.DefinitionRestrictions{Namespaces: []string{"tenant-*"}}),
		restricted("open", nil),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "data"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-data", Name: "platform"}, Spec: v1alpha1.ProjectSpec{Grants: []string{"vela:crates:x"}}},
		record("vela_project", "project-shop", `{"name":"shop","owner":"ann","namespace":"shop"}`),
		record("vela_env", "env-dev", `{"name":"dev","project":"shop","namespace":"shop-dev","targets":["eu-dev"]}`),
		record("vela_target", "tg-eu-dev", `{"name":"eu-dev","project":"shop","cluster":{"clusterName":"eu","namespace":"shop-dev"}}`),
		record("vela_project_user", "pusr-ann-shop", `{"username":"ann","projectName":"shop","userRoles":["project-admin"]}`),
		record("vela_user", "user-root", `{"name":"root","userRoles":["admin"]}`),
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "kubevela:writer:binding"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "kubevela:writer"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, Name: "alice"}}},
	).Build()
	in, err := loadMigration(context.Background(), c, "kubevela")
	require.NoError(t, err)
	res := planMigration(in)
	var docs []string
	for _, m := range res.Manifests {
		b, err := yaml.Marshal(m.Object)
		require.NoError(t, err)
		docs = append(docs, "# "+m.Comment+"\n"+string(b))
	}
	out := strings.Join(docs, "---\n")
	require.Contains(t, out, "name: platform\n  namespace: vela-tenant-data")
	require.Contains(t, out, "- vela:crates:x\n  - vela:definitions:components:vela-system.aws-rds")
	require.NotContains(t, out, "vela-system.open")
	for _, m := range res.Manifests {
		if m.Object["kind"] == "Config" {
			raw, err := json.Marshal(m.Object["spec"].(map[string]interface{})["properties"])
			require.NoError(t, err)
			cfg, err := roles.ParseConfig(raw)
			require.NoError(t, err, "the hub acts on it")
			require.Equal(t, roles.Parity(), cfg)
		}
	}
	require.Contains(t, out, "defaultGrant: vela:all")
	require.Contains(t, out, "# merge into Tenant data: the selector grants")
	require.Contains(t, out, "namespaces:\n    - tenant-*")
	require.Contains(t, out, "# new Tenant from VelaUX's projects")
	require.Contains(t, out, "# new Project from velaux project shop, adopting its namespaces")
	require.Contains(t, out, "name: shop\n  namespace: vela-tenant-migrated")
	require.Contains(t, out, "- allowedDestinations:\n    - clusters:\n      - eu\n      envs:\n      - shop-dev\n    name: dev\n    namespace: shop-dev")
	require.Contains(t, out, "targets:\n  - clusters:\n    - eu\n    environment: dev\n    name: eu-dev")
	joined := strings.Join(res.Report, "\n")
	require.Contains(t, joined, "namespace legacy, which is not a project")
	require.NotContains(t, joined, "namespace shop-dev, which is not a project", "a namespace VelaUX's migration makes a project gets its grant")
	require.Contains(t, joined, "cluster local: User alice hold kubevela:writer cluster-wide")
	require.Contains(t, joined, "user root holds VelaUX platform roles admin")

	require.Contains(t, joined, "definitions restricted to namespace shop-dev are granted to the whole of project migrated/shop")

	var shopDev map[string]interface{}
	for _, m := range res.Manifests {
		if spec, _ := m.Object["spec"].(map[string]interface{}); m.Object["kind"] == "Project" && spec["namespace"] == "shop" {
			shopDev = m.Object
		}
	}
	require.Equal(t, []interface{}{"vela:definitions:components:vela-system.aws-rds"}, shopDev["spec"].(map[string]interface{})["grants"])
}

func TestMigratingAgainKeepsWhatTheHubGrantsEveryProject(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: roles.ConfigName}}).Build()
	in, err := loadMigration(context.Background(), c, "kubevela")
	require.NoError(t, err)
	res := planMigration(in)
	for _, m := range res.Manifests {
		require.NotEqual(t, "Config", m.Object["kind"], "applying it would undo what the hub's admins set")
	}
	require.Contains(t, strings.Join(res.Report, "\n"), "Config vela-system/access-roles is there already, and is left as it is")
}

func TestOnlyAnotherPersonAnswersAWaitingSession(t *testing.T) {
	s := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "developer-x",
		Annotations: map[string]string{sessions.AnnotationUser: "cat"}},
		Status: accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionPending}}
	require.ErrorContains(t, answerable("cat", s), "your own")
	require.NoError(t, answerable("ann", s))
	s.Status.Phase = accessv1alpha1.SessionOpen
	require.ErrorContains(t, answerable("ann", s), "is Open, not waiting for approval")
}

type fixedClient struct{ c client.Client }

func (f fixedClient) Client() client.Client { return f.c }

func TestRolesOfAPackageNameItsFunctions(t *testing.T) {
	var objs []client.Object
	for _, r := range roles.Desired(roles.Inputs{Config: roles.Parity(), Packages: []roles.Package{
		{Path: "vela/kube", Functions: []roles.Function{{Name: "#Apply", Effect: "write"}, {Name: "#Get", Effect: "read"}}},
		{Path: "vela/kubernetes", Functions: []roles.Function{{Name: "#Other", Effect: "read"}}}}}).Roles {
		objs = append(objs, r.DeepCopy())
	}
	streams, out := util.NewTestIOStreams()
	cmd := newAccessRolesCommand(fixedClient{fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build()}, streams)
	cmd.SetArgs([]string{"--package", "vela/kube"})
	require.NoError(t, cmd.Execute())
	for _, want := range []string{"kube-5a8b8be1:all", "kube-5a8b8be1:write", "kube-5a8b8be1:functions:Apply", "use vela/kube.#Apply"} {
		require.Contains(t, out.String(), want)
	}
	require.NotContains(t, out.String(), "#Other")
}

func TestEveryCommandCanBeReached(t *testing.T) {
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		seen := map[string]bool{}
		for _, sub := range c.Commands() {
			require.False(t, seen[sub.Name()], "%s has two commands called %s, and only the first is ever run", c.CommandPath(), sub.Name())
			seen[sub.Name()] = true
			walk(sub)
		}
	}
	walk(NewCommand())
}

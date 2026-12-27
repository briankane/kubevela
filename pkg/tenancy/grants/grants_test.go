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
package grants

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// hub is one with the roles KubeVela writes for a few of everything.
func hub(t *testing.T) *Catalogue { return hubWith(t, roles.FreshInstall()) }

func hubWith(t *testing.T, config roles.Config) *Catalogue {
	comp, trait := roles.DefinitionKinds[0], roles.DefinitionKinds[1]
	def := func(k roles.DefinitionKind, name, module, category, as string) roles.Definition {
		return roles.Definition{Kind: k, Namespace: "vela-system", Name: name, Module: module, Category: category, Type: as}
	}
	fn := func(name, effect string, groups ...string) roles.Function {
		return roles.Function{Name: name, Effect: effect, Groups: groups}
	}
	out := roles.Desired(roles.Inputs{SystemNamespace: "vela-system", Config: config,
		Definitions:          []roles.Definition{def(comp, "webservice", "", "", ""), def(comp, "aws-v1-rds", "aws", "Database", "aws/v1/rds"), def(trait, "scaler", "", "", "")},
		Packages:             []roles.Package{{Path: "vela/kube", Catalog: true, Functions: []roles.Function{fn("#Get", "read", "objects"), fn("#Delete", "write", "objects")}}},
		ApplicationTemplates: []roles.ApplicationTemplate{{Namespace: "vela-system", Name: "redis", Category: "Database"}},
		OperationTemplates:   []roles.OperationTemplate{{Namespace: "vela-system", Name: "pg-backup", Module: "postgres", Impact: "safe"}}})
	b := fake.NewClientBuilder().WithScheme(common.Scheme)
	for i := range out.Roles {
		r := out.Roles[i].DeepCopy()
		if r.AggregationRule != nil {
			for _, sel := range r.AggregationRule.ClusterRoleSelectors {
				m, err := metav1.LabelSelectorAsSelector(&sel)
				require.NoError(t, err)
				for _, o := range out.Roles {
					if m.Matches(labels.Set(o.Labels)) {
						r.Rules = append(r.Rules, o.Rules...)
					}
				}
			}
		}
		b.WithObjects(r)
	}
	for i := range out.Bindings {
		b.WithObjects(out.Bindings[i].DeepCopy())
	}
	c, err := Load(context.Background(), b.Build())
	require.NoError(t, err)
	return c
}

func TestEverythingThatCanBeGrantedHasANameOfItsOwn(t *testing.T) {
	c := hub(t)
	nodes := c.Visible(nil)
	names, seen := Names(nodes), map[string]bool{}
	for _, n := range nodes {
		name := names[n.Role]
		require.NotEqual(t, n.Role, name)
		require.False(t, seen[name], name)
		seen[name] = true
	}
	for _, want := range []string{"component/webservice", "component/aws/v1/rds", "trait/scaler", "definitions", "definitions:standard", "definitions:component", "module/aws", "module/aws/v1", "module/aws:component",
		"category/database", "function/vela/kube.Get", "package/vela/kube", "package/vela/kube:read", "packages:read", "template/redis", "templates", "templates:category/database",
		"operation/pg-backup", "operations", "operations:module/postgres"} {
		require.True(t, seen[want], "%s, of %v", want, seen)
	}
}

func TestGrantingAndRevokingByName(t *testing.T) {
	c := hub(t)
	nodes := c.Visible(nil)
	const rds, aws, scaler = "vela:definitions:components:vela-system.aws-v1-rds", "vela:definitions:module:aws", "vela:definitions:traits:vela-system.scaler"
	change := func(now []string, add, remove []string) []string {
		t.Helper()
		want, err := Change(nodes, Granted(nodes, now), add, remove)
		require.NoError(t, err)
		return Settle(nodes, now, want)
	}
	now := change([]string{"vela:clusters:all"}, []string{"component/aws/v1/rds", scaler}, nil)
	require.Equal(t, []string{"vela:clusters:all", rds, scaler}, now, "a role will do for a name, and what this does not know of stays")
	now = change(now, []string{"module/aws"}, []string{"trait/scaler"})
	require.Equal(t, []string{"vela:clusters:all", aws}, now, "the module holds the component")
	require.Equal(t, now, change(now, []string{"component/aws/v1/rds"}, nil), "it is granted already")

	mixed := []string{scaler, "vela:clusters:all", rds}
	require.Equal(t, mixed, change(mixed, []string{"trait/scaler"}, nil), "nothing changed is nothing moved")

	for want, remove := range map[string]string{"component/aws/v1/rds is granted here as part of module/aws": "component/aws/v1/rds", "trait/scaler is not granted here": "trait/scaler", "nope is not granted here": "nope"} {
		_, err := Change(nodes, Granted(nodes, now), nil, []string{remove})
		require.EqualError(t, err, want)
	}
	limited := c.Visible([][]string{{aws}})
	_, notAllowed := Change(limited, nil, []string{"trait/scaler"}, nil)
	_, notThere := Change(limited, nil, []string{"trait/scalar"}, nil)
	require.EqualError(t, notAllowed, "there is no trait/scaler to grant here")
	require.EqualError(t, notThere, "there is no trait/scalar to grant here", "neither says whether it exists")
}

func TestWhatIsGivenAbove(t *testing.T) {
	c := hub(t)
	tenant := func(name string, grants ...string) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{Grants: grants}}
	}
	level := []*v1alpha1.Tenant{tenant("cards", "vela:packages:read"), tenant("payments", "vela:definitions:module:aws")}
	nodes := c.Visible(nil)
	from := func(name string, project bool) []string {
		var out []string
		for _, n := range nodes {
			if n.String() == name {
				for _, s := range c.Above(nodes, level, project) {
					if s.Gives(n) {
						out = append(out, s.From)
					}
				}
			}
		}
		return out
	}
	require.Equal(t, []string{Hub, "payments"}, from("component/aws/v1/rds", false))
	require.Equal(t, []string{"payments"}, from("module/aws", false))
	require.Empty(t, from("packages:read", false), "its own is not above it")
	require.Equal(t, []string{"cards"}, from("packages:read", true), "but is above its projects")
}

func TestAHubThatGivesEverythingSaysSo(t *testing.T) {
	c := hubWith(t, roles.Parity())
	nodes := c.Visible(nil)
	above := c.Above(nodes, []*v1alpha1.Tenant{{ObjectMeta: metav1.ObjectMeta{Name: "cards"}}}, false)
	for _, n := range nodes {
		if !slices.ContainsFunc(above, func(s Source) bool { return s.From == Hub && s.Gives(n) }) {
			t.Errorf("%s is not said to come from the hub", n)
		}
	}
}

func TestAModuleIsTickedByVersionAndApartFromItsPrereleases(t *testing.T) {
	v1 := Level{Tree: TreeDefinitions, Module: "aws", Type: "components", Version: "v1", Name: "aws/v1/s3"}
	alpha := Level{Tree: TreeDefinitions, Module: "aws", Type: "components", Version: "v2alpha1", Prerelease: true, Name: "aws/v2alpha1/s3"}
	for name, want := range map[string]struct{ v1, alpha bool }{
		"module:aws": {true, false}, "components:module:aws": {true, false}, "module:aws:v1": {true, false},
		"module:aws:v2alpha1": {false, true}, "module:aws:prerelease": {false, true}, "traits:module:aws:prerelease": {false, false},
		"all": {true, true}, "components:standard": {false, false},
	} {
		l, ok := definitionLevel(strings.Split(name, ":"))
		require.True(t, ok, name)
		require.Equal(t, want.v1, l.Covers(v1), name)
		require.Equal(t, want.alpha, l.Covers(alpha), name)
	}
	level := func(name string) Level { l, _ := definitionLevel(strings.Split(name, ":")); return l }
	require.True(t, level("module:aws").Covers(level("module:aws:v1")))
	require.False(t, level("module:aws").Covers(level("module:aws:v2alpha1")))
	require.False(t, level("module:aws").Covers(level("module:aws:prerelease")))
	require.True(t, level("module:aws:prerelease").Covers(level("module:aws:v2alpha1")))
	require.True(t, level("all").Covers(level("module:aws:prerelease")))
	require.False(t, level("module:aws:v1").Covers(level("module:aws")))
	require.False(t, level("module:aws").Covers(level("module:aws")))
	_, ok := definitionLevel([]string{"module", "aws", "s3"})
	require.False(t, ok)
}

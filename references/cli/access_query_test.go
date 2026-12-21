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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	common2 "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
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
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		restricted("aws-rds", &common2.DefinitionRestrictions{Namespaces: []string{"data-platform", "legacy"}}),
		restricted("by-label", &common2.DefinitionRestrictions{NamespaceSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"team": "x"}}}),
		restricted("open", nil),
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: "data-platform"}, Spec: v1alpha1.ProjectSpec{Tenant: "data", Grants: []string{"vela:crates:x"}}},
	).Build()
	out, report, err := migrate(context.Background(), c)
	require.NoError(t, err)
	require.Contains(t, out, "name: data-platform")
	require.Contains(t, out, "- vela:crates:x\n  - vela:definitions:components:vela-system.aws-rds")
	require.NotContains(t, out, "open")
	require.Contains(t, out, `"defaultGrant":"vela:all"`)
	joined := strings.Join(report, "\n")
	require.Contains(t, joined, "namespace legacy, which is not a project")
	require.Contains(t, joined, "by-label restricts by namespaceSelector team=x")
}

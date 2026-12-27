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
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/cue/script"
)

// The Config webhook checks the tenancy Config against the chart's template, so it has to take what KubeVela reads, and
// refuse what KubeVela would pass over in silence.
func TestTheChartsTemplateTakesTheTenancyConfig(t *testing.T) {
	b, err := os.ReadFile("../../charts/vela-core/config-templates/tenancy.cue")
	require.NoError(t, err)
	check := func(raw string) error {
		props := map[string]any{}
		require.NoError(t, json.Unmarshal([]byte(raw), &props))
		return script.CUE(b).ValidatePropertiesWithCueX(context.Background(), props)
	}
	for _, raw := range []string{`{}`, `{"defaultBlueprint":{"name":"standard-team"}}`,
		`{"defaultBlueprint":{"name":"standard-team","namespace":"platform","revision":"standard-team-v1.2.0"}}`} {
		require.NoError(t, check(raw), raw)
	}
	for _, raw := range []string{`{"defaultBluprint":{"name":"standard-team"}}`, `{"defaultBlueprint":{"name":""}}`, `{"defaultBlueprint":{}}`,
		`{"defaultBlueprint":"standard-team"}`, `{"defaultBlueprint":{"name":"standard-team","version":"1.2.0"}}`} {
		require.Error(t, check(raw), raw)
	}
	form, err := script.CUE(b).ParsePropertiesToSchemaWithCueX(context.Background(), "template")
	require.NoError(t, err)
	require.Contains(t, form.Properties, "defaultBlueprint", "the form has it")
}

func TestTheChartsTemplateTakesIdentityLinks(t *testing.T) {
	b, err := os.ReadFile("../../charts/vela-core/config-templates/identity-links.cue")
	require.NoError(t, err)
	check := func(raw string) error {
		props := map[string]any{}
		require.NoError(t, json.Unmarshal([]byte(raw), &props))
		return script.CUE(b).ValidatePropertiesWithCueX(context.Background(), props)
	}
	for _, raw := range []string{`{}`, `{"people":[]}`, `{"people":[{"names":["oidc:ann@acme.com","arn:aws:iam::123456789012:user/ann","ann"]}]}`} {
		require.NoError(t, check(raw), raw)
	}
	for _, raw := range []string{`{"persons":[]}`, `{"people":[{"names":["ann",""]}]}`, `{"people":[{"names":["ann"," bob"]}]}`,
		`{"people":[{"name":"ann"}]}`, `{"people":["ann"]}`} {
		require.Error(t, check(raw), raw)
	}
	form, err := script.CUE(b).ParsePropertiesToSchemaWithCueX(context.Background(), "template")
	require.NoError(t, err)
	require.Contains(t, form.Properties, "people", "the form has it")
}

func TestEverySettingKubeVelaReadsIsKnownAsOne(t *testing.T) {
	for _, name := range []string{roles.ConfigName, ConfigName, people.LinksConfig} {
		require.True(t, access.IsSettings(PlatformTenant(), name, nil), name)
	}
	for _, template := range []string{accessrules.TemplateNamespaceAccess, accessrules.TemplateNamespaceSharing, accessrules.TemplateClusterScopedAccess, accessrules.TemplatePlatformNamespaceAccess} {
		require.True(t, access.IsSettings(PlatformTenant(), "any", &configv1alpha1.ConfigTemplateReference{Name: template}), template)
	}
}

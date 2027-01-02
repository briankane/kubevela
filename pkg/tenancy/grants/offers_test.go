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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func ruleConfig(name, template, properties string) *configv1alpha1.Config {
	return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: configv1alpha1.ConfigSpec{
		TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: template}, Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
}

func TestWhoTheRulesAreOfferedTo(t *testing.T) {
	spaces := ruleConfig("spaces", "platform-namespace-access", `{"rules":[{"name":"read","title":"Read the shared settings","tenants":["payments"],"namespaces":["shared"],"configMaps":true},{"name":"nobody","tenants":[],"namespaces":["shared"],"secrets":true}]}`)
	crds := ruleConfig("crds", "cluster-scoped-access", `{"rules":[{"name":"nodes","projects":["payments/api"],"read":["Node.v1"]},{"name":"old","namespaces":{"names":["infra"]},"read":["Node.v1"]}]}`)
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(spaces, crds, ruleConfig("other", "registry", `{"rules":[]}`), ruleConfig("broken", "platform-namespace-access", `{"rules":"x"}`)).Build()
	got, err := Offers(t.Context(), c)
	require.NoError(t, err)
	require.Equal(t, []Offer{
		{Name: "cluster-rule/nodes", Config: "crds", Projects: []string{"payments/api"}},
		{Name: "namespace-rule/nobody", Config: "spaces"},
		{Name: "namespace-rule/read", Title: "Read the shared settings", Config: "spaces", Tenants: []string{"payments"}},
	}, got, "a rule for namespaces by their labels is not one that is offered")

	require.NoError(t, ChangeOffer(spaces, "namespace-rule/read", OfferChange{AddTenants: []string{"retail", "payments"}, AddProjects: []string{"search/web"}}))
	rule := func(i int) map[string]any {
		var p struct{ Rules []map[string]any }
		require.NoError(t, json.Unmarshal(spaces.Spec.Properties.Raw, &p))
		return p.Rules[i]
	}
	require.Equal(t, []any{"payments", "retail"}, rule(0)["tenants"])
	require.Equal(t, []any{"search/web"}, rule(0)["projects"])
	require.Equal(t, true, rule(0)["configMaps"], "the rest of it stays")
	require.NoError(t, ChangeOffer(spaces, "namespace-rule/read", OfferChange{RemoveTenants: []string{"retail", "payments"}, RemoveProjects: []string{"search/web"}}))
	require.Equal(t, []any{}, rule(0)["tenants"], "for nobody, which is not the same as left out")
	require.NotContains(t, rule(0), "projects")
	require.ErrorContains(t, ChangeOffer(spaces, "namespace-rule/read", OfferChange{RemoveTenants: []string{"payments"}}), "not offered to payments")
	require.ErrorContains(t, ChangeOffer(spaces, "namespace-rule/none", OfferChange{}), "no namespace-rule/none")
	require.ErrorContains(t, ChangeOffer(spaces, "cluster-rule/read", OfferChange{}), "no cluster-rule/read")
	require.ErrorContains(t, ChangeOffer(crds, "cluster-rule/old", OfferChange{AddTenants: []string{"payments"}}), "no cluster-rule/old")
}

func TestBrokenAccessSettingsAreNotReadAsNone(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(ruleConfig(roles.ConfigName, "", `{"defaultGrant":"vela:all","wildcards":{"all":false}}`)).Build()
	_, err := Config(t.Context(), c)
	require.ErrorContains(t, err, "access-roles")
	_, err = Load(t.Context(), c)
	require.ErrorContains(t, err, "access-roles")
}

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
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestSettingTheRulesOfARolesSessions(t *testing.T) {
	c, vela := tenantHub(t)
	acme := tenant(t, c, "acme")
	acme.Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{"developer": {Sessions: &v1alpha1.SessionLimits{RequireReason: true}}}
	require.NoError(t, c.Update(t.Context(), acme))
	set := func(args ...string) error {
		_, _, err := vela(append([]string{"sessions", "set", "payments"}, args...)...)
		return err
	}
	require.NoError(t, set("developer", "--longest", "2h", "--at-most", "3/24h", "--at-most", "10/24h/role", "--approvers", "project-admins,group:leads", "--approvals", "2"))
	got := tenant(t, c, "payments").Spec.ProjectRoles["developer"].Sessions
	require.Equal(t, 2*time.Hour, got.MaxDuration.Duration)
	require.Equal(t, []v1alpha1.SessionLimit{{Count: 3, Per: metav1.Duration{Duration: 24 * time.Hour}, Scope: "PersonAndRole"}, {Count: 10, Per: metav1.Duration{Duration: 24 * time.Hour}, Scope: "Role"}}, got.Limits)
	require.True(t, got.Approval.Approvers.ProjectAdmins)
	require.Equal(t, "leads", got.Approval.Approvers.Subjects[0].Name)
	require.Equal(t, 2, got.Approval.Count)

	out, _, err := vela("sessions", "show", "payments")
	require.NoError(t, err)
	require.Regexp(t, `developer +2h +required +3 in 24h each, 10 in 24h for everyone +2 of project-admins, group:leads`, out, "with what the Tenant above asks")
	require.Regexp(t, `viewer +1h +- +- +-`, out)

	require.NoError(t, set("developer", "--longest", "4h"))
	got = tenant(t, c, "payments").Spec.ProjectRoles["developer"].Sessions
	require.Len(t, got.Limits, 2, "one not given stays")
	require.NoError(t, set("developer", "--at-most", "none", "--approvers", "none"))
	got = tenant(t, c, "payments").Spec.ProjectRoles["developer"].Sessions
	require.Empty(t, got.Limits)
	require.Nil(t, got.Approval)
	require.NoError(t, set("developer", "--clear"))
	require.Empty(t, tenant(t, c, "payments").Spec.ProjectRoles)

	require.NoError(t, set("tenant-admin", "--require-reason", "--approvers", "admins-above"))
	admins := tenant(t, c, "payments").Spec.AdminSessions
	require.True(t, admins.RequireReason && admins.Approval.Approvers.ProjectAdmins)

	for _, bad := range [][]string{{"developer"}, {"owner", "--longest", "1h"}, {"developer", "--longest", "5m"}, {"developer", "--at-most", "3"}, {"developer", "--at-most", "3/24h/team"},
		{"developer", "--at-most", "0/24h"}, {"developer", "--approvals", "2"}, {"developer", "--clear", "--longest", "1h"}, {"developer", "--approvers", "admins-above"}, {"tenant-admin", "--approvers", "project-admins"}} {
		require.Equal(t, ui.CodeUsage, ui.ExitCode(set(bad...)), "%v", bad)
	}
}

func TestATenantsAttributesAndLocalDefinitions(t *testing.T) {
	c, vela := tenantHub(t)
	acme := tenant(t, c, "acme")
	acme.Spec.Attributes = map[string]string{"tier": "gold"}
	require.NoError(t, c.Update(t.Context(), acme))
	_, _, err := vela("edit", "payments", "--attribute", "costCentre=4410", "--attribute", "note=a=b, c", "--local-definitions", "trait,policy")
	require.NoError(t, err)
	got := tenant(t, c, "payments").Spec
	require.Equal(t, map[string]string{"costCentre": "4410", "note": "a=b, c"}, got.Attributes)
	require.Equal(t, []v1alpha1.LocalDefinitionKind{"trait", "policy"}, got.LocalDefinitions)
	out, _, err := vela("show", "payments")
	require.NoError(t, err)
	require.Regexp(t, `(?s)Attributes +costCentre=4410, note=a=b, c\n.*Its own definitions +trait, policy`, out)
	_, _, err = vela("edit", "payments", "--attribute", "tier=iron")
	require.ErrorContains(t, err, "set by Tenant acme")
	_, _, err = vela("edit", "payments", "--remove-attribute", "costCentre", "--remove-attribute", "note", "--local-definitions", "all")
	require.NoError(t, err)
	got = tenant(t, c, "payments").Spec
	require.Empty(t, got.Attributes)
	require.Empty(t, got.LocalDefinitions)
	for _, bad := range [][]string{{"--attribute", "x"}, {"--local-definitions", "widget"}} {
		_, _, err = vela(append([]string{"edit", "payments"}, bad...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
}

func TestWhereATenantsProjectsMayDeploy(t *testing.T) {
	c, vela := tenantHub(t)
	show := func() string {
		out, said, err := vela("destinations", "show", "payments")
		require.NoError(t, err)
		return out + said
	}
	require.Contains(t, show(), "the hub alone")
	acme := tenant(t, c, "acme")
	acme.Spec.AllowedDestinations = []v1alpha1.DestinationSelector{{Clusters: []string{"prod"}, Envs: []string{"*"}}}
	require.NoError(t, c.Update(t.Context(), acme))
	require.Contains(t, show(), "what Tenant acme has")
	_, _, err := vela("destinations", "add", "payments", "--clusters", "prod,eu", "--namespaces", "payments-*")
	require.NoError(t, err)
	_, _, err = vela("destinations", "add", "payments", "--cluster-labels", "region=eu", "--namespaces", "a,b")
	require.NoError(t, err)
	_, _, err = vela("destinations", "add", "payments", "--all-clusters", "--namespaces", "shared")
	require.NoError(t, err)
	require.Regexp(t, `(?s)prod, eu +payments-\*\n.*region=eu +a, b\n.*every cluster +shared`, show())
	_, _, err = vela("destinations", "remove", "payments", "--cluster-labels", "region=eu", "--namespaces", "b,a")
	require.NoError(t, err)
	require.Len(t, tenant(t, c, "payments").Spec.AllowedDestinations, 2)
	_, said, err := vela("destinations", "clear", "payments")
	require.NoError(t, err)
	require.Empty(t, tenant(t, c, "payments").Spec.AllowedDestinations)
	require.Contains(t, said, "what Tenant acme has")
	for _, bad := range [][]string{{"add", "payments"}, {"add", "payments", "--clusters", "prod"}, {"add", "payments", "--namespaces", "a"}, {"add", "payments", "--cluster-labels", "x", "--namespaces", "a"},
		{"add", "payments", "--all-clusters", "--clusters", "prod", "--namespaces", "a"}} {
		_, _, err = vela(append([]string{"destinations"}, bad...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
}

func TestWhatThePlatformMadeForATenant(t *testing.T) {
	quota, _ := json.Marshal(map[string]any{"apiVersion": "v1", "kind": "ResourceQuota", "metadata": map[string]any{"name": "quota", "namespace": "payments-api",
		"labels": map[string]string{"tenant.oam.dev/plane": "vela-system.limits", "tenant.oam.dev/project": "payments-api"}}})
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "rt", Labels: map[string]string{oam.LabelOwnerKind: "Tenant", oam.LabelOwnerName: "payments"}}}
	add := func(kind, name string, raw []byte, deleted bool) {
		mr := v1beta1.ManagedResource{Deleted: deleted}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name = "v1", kind, "payments-api", name
		if raw != nil {
			mr.Data = &runtime.RawExtension{Raw: raw}
		}
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	add("ResourceQuota", "quota", quota, false)
	add("ConfigMap", "gone", nil, true)
	_, vela := tenantHub(t, rt)
	out, _, err := vela("resources", "payments")
	require.NoError(t, err)
	require.Regexp(t, `limits +ResourceQuota +quota +local/payments-api`, out)
	require.Contains(t, out, "missing", "it is recorded and not there")
	require.NotContains(t, out, "gone")
	out, said, err := vela("resources", "acme")
	require.NoError(t, err)
	require.Contains(t, out+said, "has made nothing for Tenant acme")
}

func TestOfferingThePlatformsRules(t *testing.T) {
	c, vela := operatorsHub(t)
	cfg := func(name string) *configv1alpha1.Config {
		return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "platform-namespace-access"},
			Properties: &runtime.RawExtension{Raw: []byte(`{"rules":[{"name":"read","title":"Read the shared settings","tenants":[],"namespaces":["shared"],"configMaps":true}]}`)}}}
	}
	require.NoError(t, c.Create(t.Context(), cfg("spaces")))
	out, _, err := vela("access", "offers")
	require.NoError(t, err)
	require.Regexp(t, `namespace-rule/read +Read the shared settings +nobody +spaces`, out)
	_, _, err = vela("access", "offer", "namespace-rule/read", "--tenant", "payments", "--project", "payments/api")
	require.NoError(t, err)
	out, _, err = vela("access", "offers")
	require.NoError(t, err)
	require.Regexp(t, `namespace-rule/read .* payments, payments/api `, out)
	_, _, err = vela("access", "withdraw", "namespace-rule/read", "--tenant", "payments", "--project", "payments/api")
	require.NoError(t, err)
	_, _, err = vela("access", "withdraw", "namespace-rule/read", "--tenant", "payments")
	require.ErrorContains(t, err, "not offered to payments")
	_, _, err = vela("access", "offer", "namespace-rule/read", "--tenant", "none")
	require.ErrorContains(t, err, "there is no Tenant none")
	_, _, err = vela("access", "offer", "namespace-rule/read", "--project", "payments/none")
	require.ErrorContains(t, err, "there is no project payments/none")
	_, _, err = vela("access", "offer", "namespace-rule/none", "--tenant", "payments")
	require.ErrorContains(t, err, "there is no namespace-rule/none")

	require.NoError(t, c.Create(t.Context(), cfg("more")))
	_, _, err = vela("access", "offer", "namespace-rule/read", "--tenant", "payments")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v", err)
	require.ErrorContains(t, err, "--config")
	_, _, err = vela("access", "offer", "namespace-rule/read", "--tenant", "payments", "--config", "more")
	require.NoError(t, err)
	got := &configv1alpha1.Config{}
	require.NoError(t, c.Get(t.Context(), client.ObjectKey{Namespace: "vela-system", Name: "spaces"}, got))
	require.Contains(t, string(got.Spec.Properties.Raw), `"tenants":[]`)
	for _, bad := range [][]string{{"offer", "namespace-rule/read"}, {"offer", "read", "--tenant", "payments"}} {
		_, _, err = vela(append([]string{"access"}, bad...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
}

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
	"time"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func hours(n int) metav1.Duration { return metav1.Duration{Duration: time.Duration(n) * time.Hour} }

func TestSessionRulesAddUpDownTheChain(t *testing.T) {
	above, own := &v1alpha1.Tenant{}, &v1alpha1.Tenant{}
	ann, err := ParseSubject("ann")
	require.NoError(t, err)
	require.NoError(t, SetSessions(above, "developer", &v1alpha1.SessionLimits{MaxDuration: hours(2), Limits: []v1alpha1.SessionLimit{{Count: 3, Per: hours(24)}},
		Approval: &v1alpha1.SessionApproval{Count: 2, Approvers: v1alpha1.SessionApprovers{ProjectAdmins: true}}}))
	require.NoError(t, SetSessions(own, "developer", &v1alpha1.SessionLimits{MaxDuration: hours(4), RequireReason: true,
		Approval: &v1alpha1.SessionApproval{Approvers: v1alpha1.SessionApprovers{RoleHolders: true, Subjects: []rbacv1.Subject{ann}}}}))
	got := SessionRules([]*v1alpha1.Tenant{above, own}, "developer")
	require.Equal(t, hours(2), got.MaxDuration, "the shortest")
	require.True(t, got.RequireReason)
	require.Len(t, got.Limits, 1)
	require.Equal(t, 2, got.Approval.Count, "the most approvals any asks for")
	require.True(t, got.Approval.Approvers.ProjectAdmins && got.Approval.Approvers.RoleHolders)
	require.Len(t, got.Approval.Approvers.Subjects, 1)
	require.Equal(t, hours(1), SessionRules(nil, "viewer").MaxDuration, "an hour when nobody says")
	require.Nil(t, SessionRules(nil, "viewer").Approval)

	require.NoError(t, SetSessions(own, RoleTenantAdminName, &v1alpha1.SessionLimits{RequireReason: true}))
	require.True(t, own.Spec.AdminSessions.RequireReason)
	require.True(t, SessionRules([]*v1alpha1.Tenant{above, own}, RoleTenantAdminName).RequireReason)
	require.False(t, SessionRules([]*v1alpha1.Tenant{own, above}, RoleTenantAdminName).RequireReason, "a Tenant's admins go by their own Tenant's")
}

func TestSessionRulesLeaveARolesOtherSettings(t *testing.T) {
	own := &v1alpha1.Tenant{}
	require.NoError(t, SetOperator(own, "developer", []v1alpha1.OperationImpact{"safe"}, nil))
	require.NoError(t, SetSessions(own, "developer", &v1alpha1.SessionLimits{RequireReason: true}))
	require.NoError(t, SetSessions(own, "developer", nil))
	require.Equal(t, []v1alpha1.OperationImpact{"safe"}, own.Spec.ProjectRoles["developer"].OperationImpact)
	require.NoError(t, SetSessions(own, "viewer", &v1alpha1.SessionLimits{}))
	require.NotContains(t, own.Spec.ProjectRoles, v1alpha1.ProjectRole("viewer"), "rules that ask for nothing are none")
	require.NoError(t, SetOperator(own, "developer", nil, nil))
	require.Nil(t, own.Spec.ProjectRoles)
	require.ErrorContains(t, SetSessions(own, "owner", nil), "owner")
	require.ErrorContains(t, SetSessions(own, "developer", &v1alpha1.SessionLimits{MaxDuration: metav1.Duration{Duration: 5 * time.Minute}}), "at least 10m")
	require.ErrorContains(t, SetSessions(own, "developer", &v1alpha1.SessionLimits{Limits: []v1alpha1.SessionLimit{{Count: 1}}}), "within a time")
}

func TestATenantsAttributes(t *testing.T) {
	above := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{Attributes: map[string]string{"tier": "gold"}}}
	own := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}}
	require.NoError(t, ChangeAttributes(own, []*v1alpha1.Tenant{above}, map[string]string{"costCentre": "4410", "empty": ""}, nil))
	require.Equal(t, map[string]string{"costCentre": "4410", "empty": ""}, own.Spec.Attributes)
	require.ErrorContains(t, ChangeAttributes(own, []*v1alpha1.Tenant{above}, map[string]string{"tier": "iron"}, nil), "Tenant acme")
	require.ErrorContains(t, ChangeAttributes(own, nil, nil, []string{"none"}), "none")
	require.ErrorContains(t, ChangeAttributes(own, nil, map[string]string{"": "x"}, nil), "key")
	require.ErrorContains(t, ChangeAttributes(own, nil, map[string]string{strings.Repeat("k", 64): "x"}, nil), "63")
	require.ErrorContains(t, ChangeAttributes(own, nil, map[string]string{"k": strings.Repeat("v", 257)}, nil), "256")
	require.Len(t, own.Spec.Attributes, 2, "a refusal changes nothing")
	require.NoError(t, ChangeAttributes(own, nil, nil, []string{"costCentre", "empty"}))
	require.Nil(t, own.Spec.Attributes)
}

func TestWhereATenantMayDeploy(t *testing.T) {
	own := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}}
	prod := v1alpha1.DestinationSelector{Clusters: []string{"prod", "eu"}, Envs: []string{"payments-*"}}
	every := v1alpha1.DestinationSelector{ClusterSelector: &metav1.LabelSelector{}, Envs: []string{"*"}}
	require.NoError(t, AllowDestination(own, prod))
	require.NoError(t, AllowDestination(own, every))
	require.NoError(t, AllowDestination(own, v1alpha1.DestinationSelector{Clusters: []string{"eu", "prod"}, Envs: []string{"payments-*"}}), "one it has already")
	require.Len(t, own.Spec.AllowedDestinations, 2)
	require.ErrorContains(t, AllowDestination(own, v1alpha1.DestinationSelector{Envs: []string{"a"}}), "clusters")
	require.ErrorContains(t, AllowDestination(own, v1alpha1.DestinationSelector{Clusters: []string{"a"}}), "namespaces")
	require.ErrorContains(t, AllowDestination(own, v1alpha1.DestinationSelector{Clusters: []string{"a"}, Envs: []string{"[a"}}), "[a")
	require.ErrorContains(t, DisallowDestination(own, v1alpha1.DestinationSelector{Clusters: []string{"prod"}, Envs: []string{"payments-*"}}), "payments")
	require.NoError(t, DisallowDestination(own, prod))
	require.NoError(t, DisallowDestination(own, every))
	require.Nil(t, own.Spec.AllowedDestinations)
}

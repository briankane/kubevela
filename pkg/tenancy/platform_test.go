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
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

func TestTheInstallNamesThePlatformsPeople(t *testing.T) {
	var m PlatformAdminMembers
	require.NoError(t, m.Set("group:platform-team"))
	require.NoError(t, m.Set("user:ann"))
	require.ErrorContains(t, m.Set("platform-team"), "group:<name> or user:<name>")
	require.ErrorContains(t, m.Set("group:"), "group:<name> or user:<name>")

	defer func(old PlatformAdminMembers) { PlatformAdmins = old }(PlatformAdmins)
	PlatformAdmins = m
	tenant, _ := PlatformObjects()
	write := []v1alpha1.ProjectRole{v1alpha1.ProjectRoleOperator, v1alpha1.ProjectRoleDeveloper, v1alpha1.ProjectRoleAdmin}
	require.Equal(t, []v1alpha1.Member{
		{Subject: rbacv1.Subject{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "platform-team"}, Role: v1alpha1.ProjectRoleViewer, Assume: write},
		{Subject: rbacv1.Subject{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: "ann"}, Role: v1alpha1.ProjectRoleViewer, Assume: write},
	}, tenant.Spec.Members, "viewer always; writing only through a session")
	require.Equal(t, []string{roles.RoleSystem}, tenant.Spec.Grants, "the Platform reaches through vela:system, which no Config turns off")
	require.Equal(t, "group:platform-team,user:ann", m.String())
}

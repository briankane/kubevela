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
	"fmt"
	"strings"
	"time"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// PlatformTenant is the reserved Tenant holding the system namespace's Project (vela-system unless configured): who
// holds roles where addons, definitions and global policies live. Its power is that namespace's own; the Tenant
// decides only who holds roles there.
func PlatformTenant() string { return oam.SystemDefinitionNamespace }

// PlatformAdminMembers are --platform-admin-member: who the install names into the Platform, as group:<name> or user:<name>.
type PlatformAdminMembers []rbacv1.Subject

// PlatformAdmins is the hub's --platform-admin-member list, read only when KubeVela first writes the Platform.
var PlatformAdmins PlatformAdminMembers

// String implements pflag.Value.
func (m *PlatformAdminMembers) String() string {
	out := make([]string, len(*m))
	for i, s := range *m {
		out[i] = strings.ToLower(s.Kind) + ":" + s.Name
	}
	return strings.Join(out, ",")
}

// Set implements pflag.Value; each use adds one.
func (m *PlatformAdminMembers) Set(v string) error {
	kind, name, _ := strings.Cut(v, ":")
	if name == "" || (kind != "group" && kind != "user") {
		return fmt.Errorf("--platform-admin-member is group:<name> or user:<name>, not %q", v)
	}
	k := rbacv1.UserKind
	if kind == "group" {
		k = rbacv1.GroupKind
	}
	*m = append(*m, rbacv1.Subject{Kind: k, APIGroup: rbacv1.GroupName, Name: name})
	return nil
}

// Type implements pflag.Value.
func (m *PlatformAdminMembers) Type() string { return "subject" }

// PlatformObjects are the Platform Tenant and its one Project as KubeVela first writes them. A session in a role
// that changes anything is short, says why, and waits for another of the Platform's admins. The install's
// --platform-admin-member subjects read it always and write through a session.
func PlatformObjects() (*v1alpha1.Tenant, *v1alpha1.Project) {
	guarded := &v1alpha1.SessionLimits{MaxDuration: metav1.Duration{Duration: time.Hour}, RequireReason: true,
		Approval: &v1alpha1.SessionApproval{Approvers: v1alpha1.SessionApprovers{ProjectAdmins: true}}}
	guardedRoles := map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{}
	for _, role := range []v1alpha1.ProjectRole{v1alpha1.ProjectRoleAdmin, v1alpha1.ProjectRoleDeveloper,
		v1alpha1.ProjectRoleOperator, v1alpha1.ProjectRoleAuthor} {
		guardedRoles[role] = v1alpha1.ProjectRoleSettings{Sessions: guarded.DeepCopy()}
	}
	var members []v1alpha1.Member
	for _, s := range PlatformAdmins {
		members = append(members, v1alpha1.Member{Subject: s, Role: v1alpha1.ProjectRoleViewer,
			Assume: []v1alpha1.ProjectRole{v1alpha1.ProjectRoleOperator, v1alpha1.ProjectRoleDeveloper, v1alpha1.ProjectRoleAdmin}})
	}
	t := &v1alpha1.Tenant{
		ObjectMeta: metav1.ObjectMeta{Name: PlatformTenant(), Annotations: map[string]string{AnnotationAlias: "Platform"}},
		Spec: v1alpha1.TenantSpec{Grants: []string{roles.RoleSystem}, ProjectRoles: guardedRoles,
			Members: members},
	}
	p := &v1alpha1.Project{
		ObjectMeta: metav1.ObjectMeta{Namespace: PlatformTenant(), Name: PlatformTenant()},
		// The system namespace is KubeVela's own, so it carries the Tenant label.
		Spec: v1alpha1.ProjectSpec{Namespace: PlatformTenant(), Adoption: &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{LabelTenant}}}},
	}
	return t, p
}

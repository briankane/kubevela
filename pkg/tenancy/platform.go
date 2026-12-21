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
	"time"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// PlatformTenant is the reserved Tenant holding the system namespace's Project (vela-system unless configured): who
// holds roles where addons, definitions and global policies live. Its power is that namespace's own; the Tenant
// decides only who holds roles there.
func PlatformTenant() string { return oam.SystemDefinitionNamespace }

// RolePlatformReach lets the Platform project use every definition and deploy to every target, as addons do.
const RolePlatformReach = "vela-platform-reach"

// PlatformReachRole is what the Platform Tenant grants its project. It is ordinary data on the Tenant, so a hub
// admin can narrow it.
func PlatformReachRole() rbacv1.ClusterRole {
	use := []string{"use"}
	var defs []string
	for _, k := range AllLocalDefinitionKinds {
		defs = append(defs, definitionResources[k])
	}
	return shipped(RolePlatformReach,
		r(use, []string{"core.oam.dev"}, defs...),
		r(use, []string{"access.oam.dev"}, "targets", "envs"),
		r(use, []string{"cluster.core.oam.dev"}, "virtualclusters"))
}

// PlatformObjects are the Platform Tenant and its one Project as KubeVela first writes them. A session in a role
// that changes anything is short, says why, and waits for another of the Platform's admins.
func PlatformObjects() (*v1alpha1.Tenant, *v1alpha1.Project) {
	guarded := &v1alpha1.SessionLimits{MaxDuration: metav1.Duration{Duration: time.Hour}, RequireReason: true,
		Approval: &v1alpha1.SessionApproval{Approvers: v1alpha1.SessionApprovers{ProjectAdmins: true}}}
	roles := map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{}
	for _, role := range []v1alpha1.ProjectRole{v1alpha1.ProjectRoleAdmin, v1alpha1.ProjectRoleDeveloper,
		v1alpha1.ProjectRoleOperator, v1alpha1.ProjectRoleAuthor} {
		roles[role] = v1alpha1.ProjectRoleSettings{Sessions: guarded.DeepCopy()}
	}
	t := &v1alpha1.Tenant{
		ObjectMeta: metav1.ObjectMeta{Name: PlatformTenant(), Annotations: map[string]string{AnnotationAlias: "Platform"}},
		Spec:       v1alpha1.TenantSpec{Home: PlatformTenant(), Grants: []string{RolePlatformReach}, ProjectRoles: roles},
	}
	p := &v1alpha1.Project{
		ObjectMeta: metav1.ObjectMeta{Name: PlatformTenant(), Annotations: map[string]string{AnnotationAdopt: "true"}},
		Spec:       v1alpha1.ProjectSpec{Tenant: PlatformTenant()},
	}
	return t, p
}

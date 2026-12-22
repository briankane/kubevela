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

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// The building blocks of members' direct access to their destinations (KEP-2.37, The CLI): reads and debugging, never
// writes, since a person changes what runs only by writing the Application.
const (
	RoleDestinationLogs        = "vela-destination-logs"
	RoleDestinationPortForward = "vela-destination-port-forward"
	RoleDestinationExec        = "vela-destination-exec"
)

var destinationAccessRole = map[v1alpha1.DestinationAccess]string{
	"logs": RoleDestinationLogs, "port-forward": RoleDestinationPortForward, "exec": RoleDestinationExec,
}

// DefaultDestinationAccess is what each project role reaches on its destinations unless a Tenant or the Config says otherwise.
var DefaultDestinationAccess = map[v1alpha1.ProjectRole][]v1alpha1.DestinationAccess{
	v1alpha1.ProjectRoleViewer:    {"logs"},
	v1alpha1.ProjectRoleOperator:  {"logs"},
	v1alpha1.ProjectRoleDeveloper: {"logs", "port-forward", "exec"},
	v1alpha1.ProjectRoleAdmin:     {"logs", "port-forward", "exec"},
}

// DestinationAccessRoles are the building blocks, written on the hub and on every spoke a project deploys to.
func DestinationAccessRoles() []rbacv1.ClusterRole {
	pods := r([]string{"get"}, []string{""}, "pods")
	return []rbacv1.ClusterRole{
		shipped(RoleDestinationLogs,
			r(read, []string{""}, "pods", "pods/log", "services", "endpoints", "events", "configmaps", "persistentvolumeclaims"),
			r(read, []string{"apps"}, "deployments", "replicasets", "statefulsets", "daemonsets"),
			r(read, []string{"batch"}, "jobs", "cronjobs"),
			r(read, []string{"events.k8s.io"}, "events")),
		shipped(RoleDestinationPortForward, pods, r([]string{"create", "get"}, []string{""}, "pods/portforward")),
		shipped(RoleDestinationExec, pods, r([]string{"create", "get"}, []string{""}, "pods/exec", "pods/attach")),
	}
}

// RoleDestinationAccess is what a project role reaches on its destinations under chain: the nearest Tenant that sets it,
// else the hub's Config, else the default.
func RoleDestinationAccess(role v1alpha1.ProjectRole, chain []*v1alpha1.Tenant, cfg roles.Config) []v1alpha1.DestinationAccess {
	for i := len(chain) - 1; i >= 0; i-- {
		if s, ok := chain[i].Spec.ProjectRoles[role]; ok && s.DestinationAccess != nil {
			return s.DestinationAccess
		}
	}
	if s, ok := cfg.ProjectRoles[role]; ok && s.DestinationAccess != nil {
		return s.DestinationAccess
	}
	return DefaultDestinationAccess[role]
}

// DestinationAccessBinding names the binding of one project role to one building block in an env.
func DestinationAccessBinding(project string, role v1alpha1.ProjectRole, access v1alpha1.DestinationAccess) string {
	return "vela-destination:" + project + ":" + string(role) + ":" + string(access)
}

// destinationAccess binds each role's people to the building blocks it carries, in every env the project deploys to
// other than its own namespace, and lets them through the gateway to the clusters those envs are on.
func (pl *planner) destinationAccess(p *v1alpha1.Project, chain []*v1alpha1.Tenant, subjects map[v1alpha1.ProjectRole][]rbacv1.Subject, destinations []string) {
	lbl := map[string]string{LabelProject: ProjectNamespace(p), LabelEnvBinding: "true"}
	for _, t := range destinations {
		cluster, env, _ := strings.Cut(t, "/")
		if cluster == multicluster.ClusterLocalName && env == ProjectNamespace(p) {
			continue
		}
		for _, role := range []v1alpha1.ProjectRole{v1alpha1.ProjectRoleViewer, v1alpha1.ProjectRoleOperator, v1alpha1.ProjectRoleDeveloper, v1alpha1.ProjectRoleAdmin} {
			who := subjects[role]
			if len(who) == 0 {
				continue
			}
			for _, a := range RoleDestinationAccess(role, chain, pl.s.Config) {
				name := DestinationAccessBinding(ProjectNamespace(p), role, a)
				if cluster == multicluster.ClusterLocalName {
					pl.bind(env, name, destinationAccessRole[a], lbl, who...)
					continue
				}
				pl.bindEnv(cluster, env, name, destinationAccessRole[a], lbl, who...)
				pl.bindCluster(ProxyRole(cluster), ProxyRole(cluster), nil, who...)
			}
		}
	}
}

func (pl *planner) bindEnv(cluster, namespace, name, role string, lbls map[string]string, subjects ...rbacv1.Subject) {
	if pl.env[cluster] == nil {
		pl.env[cluster] = map[string]*rbacv1.RoleBinding{}
	}
	key := namespace + "/" + name
	b, ok := pl.env[cluster][key]
	if !ok {
		b = &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name, Labels: managed(lbls)}, RoleRef: clusterRef(role)}
		pl.env[cluster][key] = b
	}
	b.Subjects = mergeSubjects(b.Subjects, subjects)
}

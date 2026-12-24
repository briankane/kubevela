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
	"fmt"
	"slices"
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// accessPart is what of a unit is dispatched to let people read it, apart from its components, whose names are DNS labels.
const accessPart = "access/"

// accessPrefix starts the name of every role and binding that lets people read what a plane shows.
const accessPrefix = "vela:plane:"

func isAccess(o *unstructured.Unstructured) bool {
	return o.GroupVersionKind().Group == rbacv1.GroupName && strings.HasPrefix(o.GetName(), accessPrefix)
}

// isPeople is a binding of a project role to people, in the project's own namespace.
func isPeople(o client.Object) bool {
	return o.GetLabels()[tenancy.LabelManaged] == "true" && strings.HasPrefix(o.GetName(), tenancy.RoleProjectPrefix)
}

// people are who is in each of the Tenant's projects, by its namespace, as the Tenant controller bound them; under "" are all
// of them, whom what is set up once for the Tenant is shown to.
func (r *Setup) people(ctx context.Context, st *hubState, tenant string) (map[string][]rbacv1.Subject, error) {
	out := map[string][]rbacv1.Subject{}
	add := func(at string, subjects []rbacv1.Subject) {
		for _, s := range subjects {
			if !slices.Contains(out[at], s) {
				out[at] = append(out[at], s)
			}
		}
	}
	read := func(namespace string, keep func(client.Object) bool, into ...string) error {
		var list rbacv1.RoleBindingList
		if err := r.Client.List(ctx, &list, client.InNamespace(namespace), client.MatchingLabels{tenancy.LabelManaged: "true"}); err != nil {
			return err
		}
		for i := range list.Items {
			if keep(&list.Items[i]) {
				for _, at := range into {
					add(at, list.Items[i].Subjects)
				}
			}
		}
		return nil
	}
	for _, p := range st.projects {
		if tenancy.ProjectTenant(p) != tenant || p.DeletionTimestamp != nil || p.Status.Phase != v1alpha1.NamespaceReady {
			continue
		}
		ns := tenancy.ProjectNamespace(p)
		if err := read(ns, isPeople, ns, ""); err != nil {
			return nil, err
		}
	}
	// A Tenant with no project yet has its admins all the same.
	if err := read(tenancy.TenantNamespace(tenant), func(o client.Object) bool { return o.GetName() == tenancy.TenantAdminRole(tenant) }, ""); err != nil {
		return nil, err
	}
	for at := range out {
		sort.Slice(out[at], func(i, j int) bool { return fmt.Sprint(out[at][i]) < fmt.Sprint(out[at][j]) })
	}
	return out, nil
}

// detail is what lets people read the objects the plane shows in detail, each by its name and nothing else, and what it asked
// for that is not given.
func (r *Setup) detail(u *unit, people []rbacv1.Subject) ([]*unstructured.Unstructured, string) {
	rules, warnings := map[string][]rbacv1.PolicyRule{}, []string{}
	for _, c := range u.components {
		if u.plane.Revision.Spec.Plane.Exposure(c.Name) != v1alpha1.PlaneDetail {
			continue
		}
		for _, o := range c.Objects {
			gvk := o.GroupVersionKind()
			if gvk.Group == "" && gvk.Kind == "Secret" {
				warnings = append(warnings, fmt.Sprintf("Secret %s is shown by name only: a Secret is never read", o.GetName()))
				continue
			}
			mapping, err := r.Client.RESTMapper().RESTMapping(gvk.GroupKind(), gvk.Version)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s %s is shown by name only: the hub does not know its kind", gvk.Kind, o.GetName()))
				continue
			}
			at := o.GetNamespace()
			if mapping.Scope.Name() == meta.RESTScopeNameRoot {
				at = ""
			}
			rules[at] = append(rules[at], rbacv1.PolicyRule{Verbs: []string{"get"}, APIGroups: []string{gvk.Group}, Resources: []string{mapping.Resource.Resource}, ResourceNames: []string{o.GetName()}})
		}
	}
	warning := strings.Join(warnings, "; ")
	if len(people) == 0 {
		return nil, warning
	}
	whose := u.place.Info.Tenant.Name
	if u.place.Project != "" {
		whose = u.place.Project
	}
	name := accessPrefix + u.plane.ID + ":" + string(u.place.Scope) + ":" + whose
	if u.place.Scope == v1alpha1.PlaneScopeDestination {
		// A cluster-scoped object is given by a ClusterRole, which another env on the cluster has one of too.
		name += ":" + u.place.Namespace
	}
	var out []*unstructured.Unstructured
	add := func(o client.Object, kind string) {
		raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(o)
		if err != nil {
			return
		}
		x := &unstructured.Unstructured{Object: raw}
		x.SetAPIVersion(rbacv1.SchemeGroupVersion.String())
		x.SetKind(kind)
		oam.SetCluster(x, u.place.Cluster)
		out = append(out, x)
	}
	for at, r := range rules {
		m := metav1.ObjectMeta{Namespace: at, Name: name, Annotations: map[string]string{tenancy.AnnotationExpose: string(v1alpha1.PlaneHidden)},
			Labels: map[string]string{tenancy.LabelPlane: u.plane.ID, tenancy.LabelScope: string(u.place.Scope), tenancy.LabelTenant: u.place.Info.Tenant.Name}}
		if u.place.Project != "" {
			m.Labels[tenancy.LabelProject] = u.place.Project
		}
		ref := rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: name}
		if at == "" {
			ref.Kind = "ClusterRole"
			add(&rbacv1.ClusterRole{ObjectMeta: m, Rules: r}, "ClusterRole")
			add(&rbacv1.ClusterRoleBinding{ObjectMeta: m, RoleRef: ref, Subjects: people}, "ClusterRoleBinding")
			continue
		}
		add(&rbacv1.Role{ObjectMeta: m, Rules: r}, "Role")
		add(&rbacv1.RoleBinding{ObjectMeta: m, RoleRef: ref, Subjects: people}, "RoleBinding")
	}
	sort.Slice(out, func(i, j int) bool { return objectKey(out[i]) < objectKey(out[j]) })
	return out, warning
}

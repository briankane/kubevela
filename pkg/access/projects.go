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

package access

import (
	"strings"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// TenantNamespacePrefix starts every Tenant's namespace but the Platform's, which is the system namespace itself.
const TenantNamespacePrefix = "vela-tenant-"

// TenantNamespace is the hub namespace a Tenant's Projects and roles live in.
func TenantNamespace(tenant string) string {
	if tenant == oam.SystemDefinitionNamespace {
		return tenant
	}
	return TenantNamespacePrefix + tenant
}

// TenantOfNamespace is the Tenant whose namespace ns is, if it is one.
func TenantOfNamespace(ns string) (string, bool) {
	if ns == oam.SystemDefinitionNamespace {
		return ns, true
	}
	if t := strings.TrimPrefix(ns, TenantNamespacePrefix); t != ns && t != "" {
		return t, true
	}
	return "", false
}

// ProjectTenant is the Tenant a Project belongs to: the one whose namespace holds it.
func ProjectTenant(p *v1alpha1.Project) string {
	t, _ := TenantOfNamespace(p.Namespace)
	return t
}

// ProjectNamespace is a Project's hub namespace: the adopted one, else the one fixed at creation, else
// <tenant>-<project>.
func ProjectNamespace(p *v1alpha1.Project) string {
	switch {
	case p.Spec.Namespace != "":
		return p.Spec.Namespace
	case p.Status.Namespace != "":
		return p.Status.Namespace
	}
	return ProjectTenant(p) + "-" + p.Name
}

// ProjectEnvironments are a Project's environments, the default one first whether or not it is listed.
func ProjectEnvironments(p *v1alpha1.Project) []v1alpha1.ProjectEnvironment {
	out := []v1alpha1.ProjectEnvironment{{Name: v1alpha1.DefaultEnvironment}}
	for _, e := range p.Spec.Environments {
		if e.Name == "" || e.Name == v1alpha1.DefaultEnvironment {
			e.Name = v1alpha1.DefaultEnvironment
			out[0] = e
			continue
		}
		out = append(out, e)
	}
	return out
}

// EnvironmentNamespace is the namespace of one of p's environments: the project's own for the default one, else the
// adopted one, else the one recorded when it was first held, else <tenant>-<project>-<name>.
func EnvironmentNamespace(p *v1alpha1.Project, e v1alpha1.ProjectEnvironment) string {
	if e.Name == "" || e.Name == v1alpha1.DefaultEnvironment {
		return ProjectNamespace(p)
	}
	if e.Namespace != "" {
		return e.Namespace
	}
	for _, s := range p.Status.Environments {
		if s.Name == e.Name && s.Phase != v1alpha1.NamespaceConflict {
			return s.Namespace
		}
	}
	return ProjectTenant(p) + "-" + p.Name + "-" + e.Name
}

// ProjectRef names a Project outside its Tenant: <tenant>/<project>.
func ProjectRef(p *v1alpha1.Project) string { return ProjectTenant(p) + "/" + p.Name }

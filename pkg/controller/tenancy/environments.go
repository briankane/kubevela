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
	"sort"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// envHolder is the project whose environment holds a namespace.
type envHolder struct{ project, environment string }

// String names the holder as a status message does.
func (h envHolder) String() string {
	return fmt.Sprintf("environment %s of project %s", h.environment, h.project)
}

// recordedEnvironments are the namespaces projects' environments already hold: recorded Ready on a status, by an
// entry still in the spec.
func recordedEnvironments(projects []v1alpha1.Project) map[string]envHolder {
	out := map[string]envHolder{}
	for i := range projects {
		p := &projects[i]
		if p.DeletionTimestamp != nil && p.Annotations[tenancy.AnnotationMovedTo] == "" {
			continue
		}
		for _, e := range access.ProjectEnvironments(p) {
			if e.Name == v1alpha1.DefaultEnvironment {
				continue
			}
			ns := access.EnvironmentNamespace(p, e)
			for _, s := range p.Status.Environments {
				if _, held := out[ns]; !held && s.Name == e.Name && s.Namespace == ns && s.Phase == v1alpha1.NamespaceReady {
					out[ns] = envHolder{tenancy.ProjectRef(p), e.Name}
				}
			}
		}
	}
	return out
}

// handOver gives a moved Project the environment namespaces the old one held.
func (l *loaded) handOver(old, in *v1alpha1.Project) {
	for _, e := range access.ProjectEnvironments(in) {
		ns := access.EnvironmentNamespace(in, e)
		if held, ok := l.envs[ns]; ok && held.project == tenancy.ProjectRef(old) {
			l.envs[ns] = envHolder{tenancy.ProjectRef(in), e.Name}
		}
	}
}

// notMoved says why a Project written as a move does not get a namespace.
func notMoved(p *v1alpha1.Project, ns string) string {
	return fmt.Sprintf("no project moving from Tenant %s holds namespace %s: a hub admin adopts it", p.Annotations[tenancy.AnnotationMovedFrom], ns)
}

// claimEnvironments gives each project's environments their namespaces and returns their statuses by project. What a
// status already records stands; a new environment takes only a namespace no project, environment or other Tenant
// holds, the older Project first. shared are the namespaces of the Tenants' shared objects.
func (l *loaded) claimEnvironments(shared map[string]string) map[string][]v1alpha1.EnvironmentStatus {
	owner := map[string]string{}
	for tenant, ns := range shared {
		owner[ns] = tenant
	}
	var projects []*v1alpha1.Project
	for _, ns := range keys(l.projects) {
		if p := l.projects[ns]; p.DeletionTimestamp == nil {
			projects = append(projects, p)
		}
	}
	sort.SliceStable(projects, func(i, j int) bool {
		return projects[i].CreationTimestamp.Before(&projects[j].CreationTimestamp)
	})
	out := map[string][]v1alpha1.EnvironmentStatus{}
	for _, p := range projects {
		ref := tenancy.ProjectRef(p)
		for _, e := range access.ProjectEnvironments(p) {
			ns := access.EnvironmentNamespace(p, e)
			st := v1alpha1.EnvironmentStatus{Name: e.Name, Namespace: ns, Phase: v1alpha1.NamespaceReady}
			if e.Name != v1alpha1.DefaultEnvironment {
				_, held := l.envs[ns]
				if why := l.environmentTaken(ns, ref, e.Name, tenancy.ProjectTenant(p), owner); why == "" && !held && e.Namespace != "" && p.Annotations[tenancy.AnnotationMovedFrom] != "" {
					st.Phase, st.Message = v1alpha1.NamespaceConflict, notMoved(p, ns)
				} else if why != "" {
					st.Phase, st.Message = v1alpha1.NamespaceConflict, fmt.Sprintf("namespace %s is %s's", ns, why)
				} else {
					l.envs[ns] = envHolder{ref, e.Name}
				}
			}
			out[ref] = append(out[ref], st)
		}
	}
	return out
}

// environmentTaken names who else holds ns, or is "" when the environment may.
func (l *loaded) environmentTaken(ns, project, environment, tenant string, owner map[string]string) string {
	if held, ok := l.envs[ns]; ok {
		if held == (envHolder{project, environment}) {
			return ""
		}
		return held.String()
	}
	if p, ok := l.projects[ns]; ok {
		return "project " + tenancy.ProjectRef(p)
	}
	if t, ok := owner[ns]; ok && t != tenant {
		return "Tenant " + t
	}
	return ""
}

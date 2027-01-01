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

	corev1 "k8s.io/api/core/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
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
		if p := l.projects[ns]; p.DeletionTimestamp == nil || l.ending[ns] {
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

// movingEnvironments are every project's environments mid-move, by project namespace: what each held already, so a
// move keeps what the old Project reached.
func (l *loaded) movingEnvironments() map[string][]v1alpha1.EnvironmentStatus {
	out := map[string][]v1alpha1.EnvironmentStatus{}
	for ns, p := range l.projects {
		held, reads := tenancy.ProjectRef(p), p
		if in, ok := l.moves[ns]; ok {
			reads = in
		}
		for _, e := range access.ProjectEnvironments(reads) {
			st := v1alpha1.EnvironmentStatus{Name: e.Name, Namespace: access.EnvironmentNamespace(reads, e), Phase: v1alpha1.NamespaceConflict}
			if e.Name == v1alpha1.DefaultEnvironment || l.envs[st.Namespace].project == held {
				st.Phase = v1alpha1.NamespaceReady
			}
			out[ns] = append(out[ns], st)
		}
	}
	return out
}

// byNamespace keys statuses, held by <tenant>/<project>, by project namespace. The lists are shared.
func byNamespace(projects map[string]*v1alpha1.Project, statuses map[string][]v1alpha1.EnvironmentStatus) map[string][]v1alpha1.EnvironmentStatus {
	out := map[string][]v1alpha1.EnvironmentStatus{}
	for ns, p := range projects {
		out[ns] = statuses[tenancy.ProjectRef(p)]
	}
	return out
}

// refusedEnvironment is an environment whose namespace exists on a cluster and is not the project's.
type refusedEnvironment struct {
	project, environment, namespace, why string
	// elsewhere is set where the cluster is refused and not the namespace, and unasked where only the cluster being the
	// project's own has the environment there.
	elsewhere, unasked bool
}

// ownTenants refuses every environment on a cluster that runs its own Tenants. envs are the projects deploying to each
// namespace there.
func ownTenants(st *loaded, plan tenancy.Plan, c roles.Cluster, envs map[string][]string) []refusedEnvironment {
	why := fmt.Sprintf("cluster %s runs its own Tenants, so projects are deployed to it from there and not from this hub", c.Name)
	var out []refusedEnvironment
	for _, ns := range keys(envs) {
		for _, project := range envs[ns] {
			f := refusedEnvironment{project: project, namespace: ns, why: why, elsewhere: true}
			at := plan.Projects[project].EnvironmentDestinations
			for _, name := range keys(at) {
				if slices.Contains(at[name], c.Name+"/"+ns) {
					f.environment = name
				}
			}
			if p := st.projects[project]; p != nil && c.Project == project && f.environment != "" {
				f.unasked = !slices.ContainsFunc(access.ProjectEnvironments(p), func(e v1alpha1.ProjectEnvironment) bool {
					return e.Name == f.environment && (len(e.Clusters) > 0 || len(e.AllowedDestinations) > 0)
				})
			}
			out = append(out, f)
		}
	}
	return out
}

func joinReasons(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}

func markRefused(statuses map[string][]v1alpha1.EnvironmentStatus, refused []refusedEnvironment) {
	for _, f := range refused {
		for i := range statuses[f.project] {
			if s := &statuses[f.project][i]; s.Name == f.environment {
				s.Phase, s.Message = v1alpha1.NamespaceConflict, f.why
			}
		}
	}
}

// places are where the plan's projects deploy on a cluster.
func places(st *loaded, plan tenancy.Plan, cluster string) map[string]*tenancy.Place {
	var projects []*v1alpha1.Project
	for _, ns := range keys(plan.Projects) {
		p, res := st.projects[ns], plan.Projects[ns]
		if p == nil {
			continue
		}
		p = p.DeepCopy()
		p.Status.Destinations = res.Destinations
		p.Status.Environments = nil
		for _, name := range keys(res.EnvironmentDestinations) {
			p.Status.Environments = append(p.Status.Environments, v1alpha1.EnvironmentStatus{Name: name, Destinations: res.EnvironmentDestinations[name]})
		}
		projects = append(projects, p)
	}
	return tenancy.Places(projects, cluster)
}

// ownOn looks at the namespaces projects deploy to on the cluster ctx names. It keeps the labels of those KubeVela
// made in step, and returns the environments it refuses, since a namespace already there is never taken over, and
// the namespaces that do not exist yet: a project's first deploy makes them, or setting up its blueprint there.
func (r *Reconciler) ownOn(ctx context.Context, cluster string, st *loaded, plan tenancy.Plan) ([]refusedEnvironment, map[string]bool, error) {
	var refused []refusedEnvironment
	absent := map[string]bool{}
	all := places(st, plan, cluster)
	if len(all) == 0 {
		return nil, absent, nil
	}
	// One list, not a read of each: thousands of projects may deploy to one cluster.
	var have corev1.NamespaceList
	if err := r.Client.List(ctx, &have); err != nil {
		return nil, nil, fmt.Errorf("listing namespaces: %w", err)
	}
	there := make(map[string]*corev1.Namespace, len(have.Items))
	for i := range have.Items {
		there[have.Items[i].Name] = &have.Items[i]
	}
	for _, name := range keys(all) {
		place := all[name]
		if p := st.projects[name]; cluster == multicluster.ClusterLocalName && p != nil {
			// A project's own hub namespace is made and labelled with it.
			continue
		}
		ns := there[name]
		if ns == nil {
			absent[name] = true
			continue
		}
		if why := place.Refuse(ns, cluster); why != "" {
			refused = append(refused, refusedEnvironment{project: tenancy.ProjectNamespace(place.Owner), environment: place.Environment, namespace: name, why: why})
			continue
		}
		if place.Relabel(ns) {
			if err := r.Client.Update(ctx, ns); err != nil {
				return nil, nil, fmt.Errorf("namespace %s: %w", name, err)
			}
		}
	}
	return refused, absent, nil
}

// withhold takes a refused destination out of the environments and targets that point there. A target loses every
// destination, since using part of what it names would be a surprise.
func withhold(res *tenancy.ProjectResult, destination, why string) {
	is := func(d string) bool { return d == destination }
	for name, at := range res.EnvironmentDestinations {
		res.EnvironmentDestinations[name] = slices.DeleteFunc(slices.Clone(at), is)
	}
	for i := range res.Targets {
		if slices.ContainsFunc(res.Targets[i].Destinations, is) {
			res.Targets[i].Destinations, res.Targets[i].Message = nil, why
		}
	}
}

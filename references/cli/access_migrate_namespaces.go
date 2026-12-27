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
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// appNamespace is a hub namespace with the Applications in it.
type appNamespace struct {
	ns   corev1.Namespace
	apps []v1beta1.Application
}

// loadAppNamespaces reads every namespace holding an Application, and every namespace.
func loadAppNamespaces(ctx context.Context, c client.Client) ([]appNamespace, []corev1.Namespace, error) {
	var nl corev1.NamespaceList
	if err := c.List(ctx, &nl); err != nil {
		return nil, nil, err
	}
	var al v1beta1.ApplicationList
	if err := c.List(ctx, &al); err != nil {
		return nil, nil, err
	}
	apps := map[string][]v1beta1.Application{}
	for _, a := range al.Items {
		apps[a.Namespace] = append(apps[a.Namespace], a)
	}
	var out []appNamespace
	for _, ns := range nl.Items {
		if len(apps[ns.Name]) > 0 {
			out = append(out, appNamespace{ns: ns, apps: apps[ns.Name]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ns.Name < out[j].ns.Name })
	return out, nl.Items, nil
}

// eligible reports whether n should become a Project: it is no system or Tenant namespace, and holds an
// Application that is not an addon's.
func (n appNamespace) eligible() bool {
	name := n.ns.Name
	if name == oam.SystemDefinitionNamespace || strings.HasPrefix(name, "kube-") || strings.HasPrefix(name, tenancy.TenantNamespacePrefix) {
		return false
	}
	for _, a := range n.apps {
		if a.Labels[oam.LabelAddonName] == "" {
			return true
		}
	}
	return false
}

// place is where n migrates to. The Tenant is sharedBy, the one keeping its shared objects there, if any; else the one
// its labels name; else the shared one. The Project is the one its labels name, or VelaUX's, in which it is an
// environment, unless VelaUX only synced it; else one of its own.
type place struct {
	tenant, project, environment, why string
	// grouped is set where the project was named, so that other namespaces may name it too.
	grouped bool
}

func (n appNamespace) place(sharedBy string, synced bool) place {
	l := n.ns.Labels
	at := place{tenant: tenancy.MigratedTenant, why: "namespaces with Applications no Tenant claims"}
	switch {
	case sharedBy != "":
		at.tenant, at.why = sharedBy, ""
	case l[tenancy.LabelMigrateTenant] != "":
		at.tenant, at.why = tenancy.DNSLabel(l[tenancy.LabelMigrateTenant]), "label "+tenancy.LabelMigrateTenant+" on namespace "+n.ns.Name
	}
	velaux := l[oam.LabelProject] != "" && l[oam.LabelNamespaceOfEnvName] != "" && !synced
	switch {
	case l[tenancy.LabelMigrateProject] != "":
		at.project, at.grouped = l[tenancy.LabelMigrateProject], true
	case velaux:
		at.project, at.grouped = l[oam.LabelProject], true
	default:
		at.project = strings.TrimPrefix(n.ns.Name, at.tenant+"-")
	}
	switch {
	case l[tenancy.LabelMigrateEnvironment] != "":
		at.environment = l[tenancy.LabelMigrateEnvironment]
	case velaux:
		at.environment = l[oam.LabelNamespaceOfEnvName]
	default:
		at.environment = strings.TrimPrefix(strings.TrimPrefix(n.ns.Name, at.tenant+"-"), at.project+"-")
	}
	at.project, at.environment = orProject(tenancy.DNSLabel(at.project)), orProject(tenancy.DNSLabel(at.environment))
	return at
}

func orProject(s string) string {
	if s == "" {
		return "project"
	}
	return s
}

// environment is n as an environment of its project: where its Applications have applied to, and no more.
func (n appNamespace) environment(name string) v1alpha1.ProjectEnvironment {
	envs := map[string]map[string]bool{}
	remote := false
	for _, a := range n.apps {
		for _, r := range a.Status.AppliedResources {
			cluster := r.Cluster
			if cluster == "" {
				cluster = multicluster.ClusterLocalName
			}
			if r.Namespace == "" {
				continue
			}
			if envs[cluster] == nil {
				envs[cluster] = map[string]bool{}
			}
			envs[cluster][r.Namespace] = true
			remote = remote || cluster != multicluster.ClusterLocalName || r.Namespace != n.ns.Name
		}
	}
	env := v1alpha1.ProjectEnvironment{Name: name}
	if !remote {
		env.Clusters = []string{multicluster.ClusterLocalName}
		return env
	}
	for _, c := range sortedSetKeys(envs) {
		at := sortedSet(envs[c])
		// The namespace of the same name comes first: it is what the environment means on that cluster.
		if i := slices.Index(at, n.ns.Name); i > 0 {
			at = append([]string{n.ns.Name}, slices.Delete(at, i, i+1)...)
		}
		env.AllowedDestinations = append(env.AllowedDestinations, v1alpha1.DestinationSelector{Clusters: []string{c}, Envs: at})
	}
	return env
}

// migratedProjects are the Projects a migration writes, and which of them holds each hub namespace.
type migratedProjects struct {
	list  []*v1alpha1.Project
	holds map[string]*v1alpha1.Project
}

func (m *migratedProjects) add(p *v1alpha1.Project) {
	m.list = append(m.list, p)
	for _, e := range access.ProjectEnvironments(p) {
		if e.Name == v1alpha1.DefaultEnvironment || e.Namespace != "" {
			m.holds[access.EnvironmentNamespace(p, e)] = p
		}
	}
}

func (m *migratedProjects) named(ref string) *v1alpha1.Project {
	for _, p := range m.list {
		if tenancy.ProjectRef(p) == ref {
			return p
		}
	}
	return nil
}

// planNamespaces puts every eligible namespace no Project holds in one, adopted where it is, and writes the Tenants
// they name that do not exist. A namespace alone in its Project is the project's own; several are its environments.
//
//nolint:gocyclo // one flat pass over the namespaces
func planNamespaces(in migrationInput, newTenants map[string]*v1alpha1.Tenant, projects *migratedProjects, report func(string, ...interface{})) {
	existing := map[string]v1alpha1.Project{}
	for _, p := range in.projects {
		existing[tenancy.ProjectRef(&p)] = p
	}
	// A namespace already holding a Tenant's shared objects is that Tenant's, whatever its labels say.
	sharedBy := map[string]string{}
	for name, t := range in.tenants {
		sharedBy[tenancy.SharedNamespace(&t)] = name
	}
	synced := map[string]bool{}
	if in.velaux != nil {
		for _, e := range in.velaux.Envs {
			synced[e.Namespace] = synced[e.Namespace] || e.Description == tenancy.VelaUXSyncedDescription
		}
	}
	groups := map[string][]appNamespace{}
	var order []string
	at := map[string]place{}
	// Those a team labelled choose their names before those that only happen to be called something.
	steered := func(n appNamespace) bool { return n.place(sharedBy[n.ns.Name], synced[n.ns.Name]).grouped }
	candidates := slices.Clone(in.namespaces)
	sort.SliceStable(candidates, func(i, j int) bool { return steered(candidates[i]) && !steered(candidates[j]) })
	for _, n := range candidates {
		if _, held := in.projects[n.ns.Name]; held || projects.holds[n.ns.Name] != nil || !n.eligible() {
			continue
		}
		w := n.place(sharedBy[n.ns.Name], synced[n.ns.Name])
		ref := w.tenant + "/" + w.project
		_, there := existing[ref]
		if taken := there || projects.named(ref) != nil || len(groups[ref]) > 0; taken && !(w.grouped && (len(groups[ref]) == 0 || at[groups[ref][0].ns.Name].grouped)) {
			sum := sha256.Sum256([]byte(n.ns.Name))
			was := w.project
			w.project = strings.TrimRight(was[:min(len(was), 57)], "-") + "-" + hex.EncodeToString(sum[:])[:5]
			ref = w.tenant + "/" + w.project
			report("namespace %s: Project name %s is taken in Tenant %s, so it is %s; rename it before applying if that reads badly", n.ns.Name, was, w.tenant, w.project)
		}
		if _, ok := in.tenants[w.tenant]; !ok && newTenants[w.tenant] == nil {
			newTenants[w.tenant] = tenancy.MigrationTenant(w.tenant, w.why)
			if w.tenant != tenancy.MigratedTenant {
				report("Tenant %s, from %s, does not exist: it is written top-level, with no members; set its admins", w.tenant, w.why)
			}
		}
		if len(groups[ref]) == 0 {
			order = append(order, ref)
		}
		at[n.ns.Name] = w
		groups[ref] = append(groups[ref], n)
		if by, how := ownedBy(n.ns); by != "" && in.writeLabels {
			report("namespace %s looks to be %s's, and KubeVela will label it: %s", n.ns.Name, by, how)
		}
	}
	for _, ref := range order {
		group := groups[ref]
		first := at[group[0].ns.Name]
		p := projects.named(ref)
		old, merging := existing[ref]
		if p == nil {
			p = &v1alpha1.Project{TypeMeta: metav1.TypeMeta{APIVersion: v1alpha1.SchemeGroupVersion.String(), Kind: "Project"},
				ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace(first.tenant), Name: first.project, Annotations: map[string]string{}}}
			switch {
			case merging:
				p.Annotations[annotationMerge] = "true"
			case len(group) == 1:
				p.Annotations[tenancy.AnnotationMigratedFrom] = "namespace " + group[0].ns.Name
			default:
				var names []string
				for _, n := range group {
					names = append(names, n.ns.Name)
				}
				p.Annotations[tenancy.AnnotationMigratedFrom] = "namespaces " + strings.Join(names, ", ")
				p.Spec.Environments = []v1alpha1.ProjectEnvironment{{Name: v1alpha1.DefaultEnvironment, Clusters: []string{multicluster.ClusterLocalName}}}
			}
			if !merging && len(group) == 1 {
				p.Spec.Namespace = group[0].ns.Name
				p.Spec.Environments = []v1alpha1.ProjectEnvironment{group[0].environment(v1alpha1.DefaultEnvironment)}
				p.Spec.Adoption = in.adoption()
				projects.add(p)
				if t, ok := in.tenants[first.tenant]; ok {
					reportDisallowed(t, p, report)
				}
				continue
			}
		}
		taken := map[string]bool{}
		for _, e := range append(append([]v1alpha1.ProjectEnvironment{}, p.Spec.Environments...), old.Spec.Environments...) {
			taken[e.Name] = true
		}
		for _, n := range group {
			name := at[n.ns.Name].environment
			for i := 2; taken[name] || name == v1alpha1.DefaultEnvironment; i++ {
				name = fmt.Sprintf("%s-%d", at[n.ns.Name].environment, i)
			}
			if name != at[n.ns.Name].environment {
				report("namespace %s: environment %s is taken in project %s, so it is %s", n.ns.Name, at[n.ns.Name].environment, ref, name)
			}
			taken[name] = true
			env := n.environment(name)
			env.Namespace, env.Adoption = n.ns.Name, in.adoption()
			p.Spec.Environments = append(p.Spec.Environments, env)
		}
		if projects.named(ref) == nil {
			projects.add(p)
		}
		for _, n := range group {
			projects.holds[n.ns.Name] = p
		}
		if t, ok := in.tenants[first.tenant]; ok {
			reportDisallowed(t, p, report)
		}
	}
	list := make([]v1alpha1.Project, len(projects.list))
	for i, p := range projects.list {
		list[i] = *p
	}
	for _, t := range newTenants {
		tenancy.AllowWhatProjectsReach(t, list)
	}
}

// annotationMerge marks a Project the plan only adds environments to, never written to the hub.
const annotationMerge = "migrate.oam.dev/merge"

// adoption is what the migration lets KubeVela write on each namespace it adopts: nothing unless asked.
func (in migrationInput) adoption() *v1alpha1.Adoption {
	if !in.writeLabels {
		return nil
	}
	return &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{"tenant.oam.dev/*", tenancy.LabelProjectPrefix + "*"}}}
}

// ownedBy is the tool a namespace looks to be kept by, and what to set there before KubeVela labels it.
func ownedBy(ns corev1.Namespace) (tool, how string) {
	has := func(prefix string) bool {
		for _, m := range []map[string]string{ns.Labels, ns.Annotations} {
			for k := range m {
				if strings.HasPrefix(k, prefix) {
					return true
				}
			}
		}
		return false
	}
	switch by := strings.ToLower(ns.Labels["app.kubernetes.io/managed-by"]); {
	case by == "terraform" || has("terraform.io/"):
		return "Terraform", `on its kubernetes provider, first set ignore_labels = ["^tenant\\.oam\\.dev/.*", "^project\\.tenant\\.oam\\.dev/.*"]`
	case has("argocd.argoproj.io/"):
		return "Argo CD", "leave both label prefixes out of Git, and out of managedNamespaceMetadata, which removes labels it does not list"
	case has("kustomize.toolkit.fluxcd.io/") || has("helm.toolkit.fluxcd.io/"):
		return "Flux", "leave both label prefixes out of Git"
	}
	return "", ""
}

// reportDisallowed names what p's environments reach that Tenant t, which exists already, does not name among its
// allowed destinations: the migration never widens a Tenant.
func reportDisallowed(t v1alpha1.Tenant, p *v1alpha1.Project, report func(string, ...interface{})) {
	for _, e := range p.Spec.Environments {
		for _, d := range e.AllowedDestinations {
			for _, env := range d.Envs {
				if d.Clusters[0] == multicluster.ClusterLocalName && (env == p.Spec.Namespace || env == e.Namespace) {
					continue
				}
				if !slices.ContainsFunc(t.Spec.AllowedDestinations, func(a v1alpha1.DestinationSelector) bool {
					return roles.SelectsCluster(a, roles.Cluster{Name: d.Clusters[0]}) && slices.ContainsFunc(a.Envs, func(pattern string) bool {
						ok, _ := path.Match(pattern, env)
						return ok
					})
				}) {
					report("project %s deploys to %s/%s, which Tenant %s's allowedDestinations do not name: a hub admin allows it there first, or its Applications are refused",
						tenancy.ProjectRef(p), d.Clusters[0], env, t.Name)
				}
			}
		}
	}
}

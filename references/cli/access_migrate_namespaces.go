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
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// MigratedTenant holds the namespaces no label assigns to a Tenant, until each Project is moved to its team's.
const MigratedTenant = "migrated"

// appNamespace is a hub namespace with the Applications in it.
type appNamespace struct {
	ns   corev1.Namespace
	apps []v1beta1.Application
}

// loadAppNamespaces reads every namespace holding an Application.
func loadAppNamespaces(ctx context.Context, c client.Client) ([]appNamespace, error) {
	var nl corev1.NamespaceList
	if err := c.List(ctx, &nl); err != nil {
		return nil, err
	}
	var al v1beta1.ApplicationList
	if err := c.List(ctx, &al); err != nil {
		return nil, err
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
	return out, nil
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

// tenantAndName is the Tenant and Project name n migrates to: sharedBy, the Tenant keeping its shared objects
// there, if any; its migrate.oam.dev labels, then VelaUX's project
// and env labels, then the shared Tenant under the namespace's own name.
func (n appNamespace) tenantAndName(sharedBy string) (tenant, name, why string) {
	l := n.ns.Labels
	switch {
	case sharedBy != "":
		tenant = sharedBy
	case l[tenancy.LabelMigrateTenant] != "":
		tenant, why = l[tenancy.LabelMigrateTenant], "label "+tenancy.LabelMigrateTenant+" on namespace "+n.ns.Name
	case l[oam.LabelProject] != "":
		tenant, why = l[oam.LabelProject], "VelaUX project "+l[oam.LabelProject]
	default:
		tenant, why = MigratedTenant, "namespaces with Applications no Tenant claims"
	}
	tenant = dnsLabel(tenant)
	switch {
	case l[tenancy.LabelMigrateProject] != "":
		name = l[tenancy.LabelMigrateProject]
	case l[oam.LabelProject] != "" && l[oam.LabelNamespaceOfEnvName] != "":
		name = l[oam.LabelNamespaceOfEnvName]
	default:
		name = strings.TrimPrefix(n.ns.Name, tenant+"-")
	}
	return tenant, dnsLabel(name), why
}

// reach is the clusters and namespaces n's Applications have applied to, beyond its own namespace on the hub.
func (n appNamespace) reach() []v1alpha1.DestinationSelector {
	envs := map[string]map[string]bool{}
	for _, a := range n.apps {
		for _, r := range a.Status.AppliedResources {
			cluster := r.Cluster
			if cluster == "" {
				cluster = multicluster.ClusterLocalName
			}
			if r.Namespace == "" || (cluster == multicluster.ClusterLocalName && r.Namespace == n.ns.Name) {
				continue
			}
			if envs[cluster] == nil {
				envs[cluster] = map[string]bool{}
			}
			envs[cluster][r.Namespace] = true
		}
	}
	var out []v1alpha1.DestinationSelector
	for _, c := range sortedSetKeys(envs) {
		out = append(out, v1alpha1.DestinationSelector{Clusters: []string{c}, Envs: sortedSet(envs[c])})
	}
	return out
}

var notDNS = regexp.MustCompile(`[^a-z0-9-]+`)

// dnsLabel is s as a DNS label: lower case, other characters as hyphens, at most 63 long.
func dnsLabel(s string) string {
	s = strings.Trim(notDNS.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 63 {
		s = strings.TrimRight(s[:63], "-")
	}
	if s == "" {
		return "project"
	}
	return s
}

// planNamespaces turns every eligible namespace no Project holds into an adopted Project, pinned to what its
// Applications reach, and writes the Tenants they name that do not exist.
func planNamespaces(in migrationInput, newTenants map[string]*v1alpha1.Tenant, newProjects map[string]*v1alpha1.Project,
	report func(string, ...interface{})) {
	taken := map[string]bool{}
	for _, p := range in.projects {
		taken[tenancy.ProjectTenant(&p)+"/"+p.Name] = true
	}
	for _, p := range newProjects {
		taken[tenancy.ProjectTenant(p)+"/"+p.Name] = true
	}
	// A namespace already holding a Tenant's shared objects is that Tenant's, whatever its labels say.
	sharedBy := map[string]string{}
	for name, t := range in.tenants {
		sharedBy[tenancy.SharedNamespace(&t)] = name
	}
	for _, n := range in.namespaces {
		if _, held := in.projects[n.ns.Name]; held || newProjects[n.ns.Name] != nil || !n.eligible() {
			continue
		}
		tenant, name, why := n.tenantAndName(sharedBy[n.ns.Name])
		if _, ok := in.tenants[tenant]; !ok && newTenants[tenant] == nil {
			t := &v1alpha1.Tenant{TypeMeta: metav1.TypeMeta{APIVersion: v1alpha1.SchemeGroupVersion.String(), Kind: "Tenant"},
				ObjectMeta: metav1.ObjectMeta{Name: tenant, Annotations: map[string]string{tenancy.AnnotationMigratedFrom: why}}}
			if tenant == MigratedTenant {
				t.Annotations[tenancy.AnnotationAlias] = "Migrated"
			} else {
				report("Tenant %s, from %s, does not exist: it is written top-level, with no members; set its admins", tenant, why)
			}
			newTenants[tenant] = t
		}
		if taken[tenant+"/"+name] {
			sum := sha256.Sum256([]byte(n.ns.Name))
			was := name
			name = strings.TrimRight(dnsLabel(name)[:min(len(name), 57)], "-") + "-" + hex.EncodeToString(sum[:])[:5]
			report("namespace %s: Project name %s is taken in Tenant %s, so it is %s; rename it before applying if that reads badly", n.ns.Name, was, tenant, name)
		}
		taken[tenant+"/"+name] = true
		p := tenancy.AdoptingProject(n.ns.Name, tenant)
		p.Name = name
		p.Annotations[tenancy.AnnotationMigratedFrom] = "namespace " + n.ns.Name
		p.Spec.AllowedDestinations = n.reach()
		if in.writeLabels {
			p.Spec.Adoption = &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{"tenant.oam.dev/*", tenancy.LabelProjectPrefix + "*"}}}
		}
		if t, ok := in.tenants[tenant]; ok && len(p.Spec.AllowedDestinations) > 0 {
			reportDisallowed(t, p, report)
		}
		newProjects[n.ns.Name] = p
	}
	for _, t := range newTenants {
		tenancy.AllowWhatProjectsReach(t, newProjects)
	}
}

// reportDisallowed names what p reaches now that Tenant t, which exists already, does not name among its allowed
// destinations: the migration never widens a Tenant.
func reportDisallowed(t v1alpha1.Tenant, p *v1alpha1.Project, report func(string, ...interface{})) {
	for _, d := range p.Spec.AllowedDestinations {
		for _, env := range d.Envs {
			named := slices.ContainsFunc(t.Spec.AllowedDestinations, func(a v1alpha1.DestinationSelector) bool {
				return roles.SelectsCluster(a, roles.Cluster{Name: d.Clusters[0]}) && slices.ContainsFunc(a.Envs, func(pattern string) bool {
					ok, _ := path.Match(pattern, env)
					return ok
				})
			})
			if !named {
				report("namespace %s deploys to %s/%s, which Tenant %s's allowedDestinations do not name: a hub admin allows it there first, or its Applications are refused",
					p.Spec.Namespace, d.Clusters[0], env, t.Name)
			}
		}
	}
}

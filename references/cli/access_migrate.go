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
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/definition/nsrestrict"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func newAccessMigrateCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var dryRun, asJSON, writeLabels bool
	var uxNamespace string
	cmd := &cobra.Command{
		Use:   "migrate --dry-run",
		Short: "Write today's access as Tenants, Projects and grants, as manifests, with a report of what cannot be mapped.",
		Long: "Reads definition restrictions, VelaUX's datastore (its kubeapi driver), every namespace holding an " +
			"Application and the RBAC vela auth grant-privileges wrote into clusters, and prints the Tenants, Projects and " +
			"grants they become, with a report. Each namespace is adopted as it is, under its own name: label it " +
			tenancy.LabelMigrateTenant + " and " + tenancy.LabelMigrateProject + " first to choose where it goes, or it joins " +
			"the shared Tenant " + tenancy.MigratedTenant + ". Namespaces a Project already holds are skipped, so it can run again. " +
			"Apply the manifests, run --access-mode=audit, and move to enforce once audit is quiet.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !dryRun {
				return fmt.Errorf("migrate only writes manifests in this version: pass --dry-run and apply what it prints")
			}
			in, err := loadMigration(cmd.Context(), f.Client(), uxNamespace)
			if err != nil {
				return err
			}
			in.writeLabels = writeLabels
			out := planMigration(in)
			if asJSON {
				b, err := json.MarshalIndent(out, "", "  ")
				if err != nil {
					return err
				}
				streams.Info(string(b))
				return nil
			}
			for _, d := range out.Manifests {
				b, err := yaml.Marshal(d.Object)
				if err != nil {
					return err
				}
				streams.Infof("# %s\n%s---\n", d.Comment, b)
			}
			streams.Info("# Report")
			for _, r := range out.Report {
				streams.Infof("# - %s\n", r)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print the manifests and the report; change nothing.")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print {manifests, report} as JSON.")
	cmd.Flags().BoolVar(&writeLabels, "write-labels", false, "Let KubeVela label each adopted namespace with its Tenant and projects (tenant.oam.dev/*, "+tenancy.LabelProjectPrefix+"*); without it the namespaces are never written.")
	cmd.Flags().StringVar(&uxNamespace, "velaux-namespace", "kubevela", "The namespace VelaUX's kubeapi datastore keeps its records in (its --datastore-database).")
	return cmd
}

// restricted is a definition's restrictions, as nsrestrict reads them from its spec or annotation.
type restricted struct {
	kind     roles.DefinitionKind
	ns, name string
	r        *common.DefinitionRestrictions
}

// spokeBinding is a binding vela auth grant-privileges wrote into a cluster.
type spokeBinding struct {
	Cluster, Namespace, Name, Role string
	Subjects                       []rbacv1.Subject
}

type migrationInput struct {
	definitions []restricted
	tenants     map[string]v1alpha1.Tenant
	projects    map[string]v1alpha1.Project
	velaux      *tenancy.VelaUXData
	spoke       []spokeBinding
	namespaces  []appNamespace
	// allNamespaces are every hub namespace, whose labels steer VelaUX's projects.
	allNamespaces []corev1.Namespace
	// writeLabels lets the controller label each adopted namespace with its Tenant.
	writeLabels bool
	// accessRoles is set where the hub has an access-roles Config.
	accessRoles bool
	notes       []string
}

type migrationManifest struct {
	Comment string                 `json:"comment"`
	Object  map[string]interface{} `json:"object"`
}

type migrationResult struct {
	Manifests []migrationManifest `json:"manifests"`
	Report    []string            `json:"report"`
}

func loadMigration(ctx context.Context, c client.Client, uxNamespace string) (migrationInput, error) {
	in := migrationInput{tenants: map[string]v1alpha1.Tenant{}, projects: map[string]v1alpha1.Project{}}
	for i, list := range []client.ObjectList{&v1beta1.ComponentDefinitionList{}, &v1beta1.TraitDefinitionList{}, &v1beta1.PolicyDefinitionList{},
		&v1beta1.WorkflowStepDefinitionList{}, &v1beta1.SourceDefinitionList{}} {
		if err := c.List(ctx, list); err != nil {
			return in, err
		}
		items, err := migrationItems(list)
		if err != nil {
			return in, err
		}
		for _, o := range items {
			if r := nsrestrict.Of(o); r != nil && (len(r.Namespaces) > 0 || r.NamespaceSelector != nil) {
				in.definitions = append(in.definitions, restricted{roles.DefinitionKinds[i], o.GetNamespace(), o.GetName(), r})
			}
		}
	}
	var tl v1alpha1.TenantList
	if err := c.List(ctx, &tl); err != nil {
		return in, err
	}
	for _, t := range tl.Items {
		in.tenants[t.Name] = t
	}
	var pl v1alpha1.ProjectList
	if err := c.List(ctx, &pl); err != nil {
		return in, err
	}
	for _, p := range pl.Items {
		in.projects[tenancy.ProjectNamespace(&p)] = p
		for _, ns := range access.HubNamespaces(&p) {
			in.projects[ns] = p
		}
	}
	switch err := c.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: roles.ConfigName}, &configv1alpha1.Config{}); {
	case err == nil:
		in.accessRoles = true
	case !apierrors.IsNotFound(err):
		return in, err
	}
	ux, note, err := loadVelaUX(ctx, c, uxNamespace)
	if err != nil {
		return in, err
	}
	in.velaux = ux
	if note != "" {
		in.notes = append(in.notes, note)
	}
	if in.namespaces, in.allNamespaces, err = loadAppNamespaces(ctx, c); err != nil {
		return in, err
	}
	spoke, notes := loadSpokePrivileges(ctx, c)
	in.spoke, in.notes = spoke, append(in.notes, notes...)
	return in, nil
}

func migrationItems(list client.ObjectList) ([]client.Object, error) {
	var out []client.Object
	switch l := list.(type) {
	case *v1beta1.ComponentDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *v1beta1.TraitDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *v1beta1.PolicyDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *v1beta1.WorkflowStepDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *v1beta1.SourceDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	default:
		return nil, fmt.Errorf("unexpected list %T", list)
	}
	return out, nil
}

// loadVelaUX reads VelaUX's kubeapi datastore: one ConfigMap per record, labelled with its table, the record's JSON
// in binaryData.data. Other drivers are VelaUX's own to migrate.
func loadVelaUX(ctx context.Context, c client.Client, ns string) (*tenancy.VelaUXData, string, error) {
	var cms corev1.ConfigMapList
	if err := c.List(ctx, &cms, client.InNamespace(ns), client.HasLabels{"table"}); err != nil {
		if apierrors.IsNotFound(err) || apierrors.IsForbidden(err) {
			return nil, fmt.Sprintf("VelaUX's datastore was not read (namespace %s: %v)", ns, err), nil
		}
		return nil, "", err
	}
	if len(cms.Items) == 0 {
		return nil, fmt.Sprintf("no VelaUX kubeapi datastore in namespace %s; VelaUX on MongoDB, MySQL or Postgres migrates its own records", ns), nil
	}
	d := &tenancy.VelaUXData{PlatformRoles: map[string][]string{}, Roles: map[string]map[string][]string{}}
	for _, cm := range cms.Items {
		data := cm.BinaryData["data"]
		var err error
		switch cm.Labels["table"] {
		case "vela_project":
			var r struct{ Name, Alias, Description, Owner, Namespace string }
			if err = json.Unmarshal(data, &r); err == nil { //nolint:musttag // VelaUX's records, whose keys json matches whatever their case
				d.Projects = append(d.Projects, tenancy.VelaUXProject{Name: r.Name, Alias: r.Alias, Description: r.Description, Owner: r.Owner, Namespace: r.Namespace})
			}
		case "vela_env":
			var r struct {
				Name, Alias, Description, Project, Namespace string
				Targets                                      []string
			}
			if err = json.Unmarshal(data, &r); err == nil { //nolint:musttag // VelaUX's records, whose keys json matches whatever their case
				d.Envs = append(d.Envs, tenancy.VelaUXEnv{Name: r.Name, Alias: r.Alias, Description: r.Description, Project: r.Project, Namespace: r.Namespace, Targets: r.Targets})
			}
		case "vela_target":
			var r struct {
				Name, Alias, Description, Project string
				Cluster                           *struct{ ClusterName, Namespace string }
				Variable                          map[string]interface{}
			}
			if err = json.Unmarshal(data, &r); err == nil && r.Cluster != nil { //nolint:musttag // VelaUX's records, whose keys json matches whatever their case
				d.Targets = append(d.Targets, tenancy.VelaUXTarget{Name: r.Name, Alias: r.Alias, Description: r.Description, Project: r.Project,
					Cluster: r.Cluster.ClusterName, Namespace: r.Cluster.Namespace, Variable: r.Variable})
			}
		case "vela_project_user":
			var r struct {
				Username, ProjectName string
				UserRoles             []string
			}
			if err = json.Unmarshal(data, &r); err == nil { //nolint:musttag // VelaUX's records, whose keys json matches whatever their case
				d.Members = append(d.Members, tenancy.VelaUXMember{Username: r.Username, Project: r.ProjectName, Roles: r.UserRoles})
			}
		case "vela_user":
			var r struct {
				Name      string
				UserRoles []string
			}
			if err = json.Unmarshal(data, &r); err == nil && len(r.UserRoles) > 0 { //nolint:musttag // VelaUX's records, whose keys json matches whatever their case
				d.PlatformRoles[r.Name] = r.UserRoles
			}
		case "vela_role":
			var r struct {
				Name, Project string
				Permissions   []string
			}
			if err = json.Unmarshal(data, &r); err == nil && r.Project != "" { //nolint:musttag // VelaUX's records, whose keys json matches whatever their case
				if d.Roles[r.Project] == nil {
					d.Roles[r.Project] = map[string][]string{}
				}
				d.Roles[r.Project][r.Name] = r.Permissions
			}
		}
		if err != nil {
			return nil, "", fmt.Errorf("reading VelaUX record %s/%s: %w", ns, cm.Name, err)
		}
	}
	return d, "", nil
}

// grantPrivilegeRoles are the ClusterRoles vela auth grant-privileges binds, before its prefix.
var grantPrivilegeRoles = []string{auth.KubeVelaReaderRoleName, auth.KubeVelaWriterRoleName, auth.KubeVelaReaderAppRoleName, auth.KubeVelaWriterAppRoleName}

func grantPrivilegeRole(roleRef, binding string) (string, bool) {
	if binding != roleRef+":binding" {
		return "", false
	}
	for _, r := range grantPrivilegeRoles {
		if strings.HasSuffix(roleRef, r) {
			return r, true
		}
	}
	return "", false
}

// loadSpokePrivileges reads back, from the hub and each joined cluster, the bindings grant-privileges wrote.
func loadSpokePrivileges(ctx context.Context, c client.Client) ([]spokeBinding, []string) {
	clusters := []string{multicluster.ClusterLocalName}
	var notes []string
	secrets, err := multicluster.ListExistingClusterSecrets(ctx, c)
	if err != nil {
		notes = append(notes, "the joined clusters were not listed: "+err.Error())
	}
	for _, s := range secrets {
		clusters = append(clusters, s.Name)
	}
	var out []spokeBinding
	for _, cluster := range clusters {
		cctx := multicluster.ContextWithClusterName(ctx, cluster)
		var crbs rbacv1.ClusterRoleBindingList
		var rbs rbacv1.RoleBindingList
		if err := c.List(cctx, &crbs); err != nil {
			notes = append(notes, fmt.Sprintf("cluster %s was not read for grant-privileges bindings: %v", cluster, err))
			continue
		}
		if err := c.List(cctx, &rbs); err != nil {
			notes = append(notes, fmt.Sprintf("cluster %s was not read for grant-privileges bindings: %v", cluster, err))
			continue
		}
		for _, b := range crbs.Items {
			if r, ok := grantPrivilegeRole(b.RoleRef.Name, b.Name); ok {
				out = append(out, spokeBinding{Cluster: cluster, Name: b.Name, Role: r, Subjects: b.Subjects})
			}
		}
		for _, b := range rbs.Items {
			if r, ok := grantPrivilegeRole(b.RoleRef.Name, b.Name); ok {
				out = append(out, spokeBinding{Cluster: cluster, Namespace: b.Namespace, Name: b.Name, Role: r, Subjects: b.Subjects})
			}
		}
	}
	return out, notes
}

func isGlob(s string) bool { return strings.ContainsAny(s, "*?[") }

// planMigration maps what in holds onto Tenants, Projects and grants (KEP-2.37, Migration).
//
//nolint:gocyclo // one flat pass over what there is to migrate
func planMigration(in migrationInput) migrationResult {
	var out migrationResult
	report := func(format string, args ...interface{}) {
		out.Report = append(out.Report, fmt.Sprintf(format, args...))
	}

	// VelaUX's projects become Projects, its envs their environments, beside any already on the hub.
	newTenants := map[string]*v1alpha1.Tenant{}
	projects := &migratedProjects{holds: map[string]*v1alpha1.Project{}}
	refs := map[string]bool{}
	for _, p := range in.projects {
		refs[tenancy.ProjectRef(&p)] = true
	}
	if in.velaux != nil {
		in.velaux.Labels = map[string]map[string]string{}
		for _, n := range in.allNamespaces {
			in.velaux.Labels[n.Name] = n.Labels
		}
		m := tenancy.FromVelaUX(*in.velaux)
		for i := range m.Tenants {
			if t := &m.Tenants[i]; in.tenants[t.Name].Name == "" {
				newTenants[t.Name] = t
			}
		}
		for i := range m.Projects {
			p := &m.Projects[i]
			if refs[tenancy.ProjectRef(p)] {
				report("Project %s already exists: left as it is", tenancy.ProjectRef(p))
				continue
			}
			for j := range p.Spec.Environments {
				if e := &p.Spec.Environments[j]; e.Namespace != "" {
					e.Adoption = in.adoption()
				}
			}
			if p.Spec.Namespace != "" {
				p.Spec.Adoption = in.adoption()
			}
			projects.add(p)
			if t, ok := in.tenants[tenancy.ProjectTenant(p)]; ok {
				reportDisallowed(t, p, report)
			}
		}
		out.Report = append(out.Report, m.Report...)
	}
	// Then every other namespace with Applications, so the restrictions below see them as projects.
	planNamespaces(in, newTenants, projects, report)
	isProject := func(ns string) bool { _, a := in.projects[ns]; return a || projects.holds[ns] != nil }

	// Restrictions: a project named outright gets a grant; globs and selectors become selector grants on every root
	// tenant, matched as the restriction was.
	projectGrants := map[string]map[string]bool{}
	var selectorGrants []v1alpha1.SelectorGrant
	for _, d := range in.definitions {
		role := roles.DefinitionRole(d.kind, d.ns, d.name)
		var globs []string
		for _, ns := range d.r.Namespaces {
			switch {
			case isGlob(ns):
				globs = append(globs, ns)
			case isProject(ns):
				if projectGrants[ns] == nil {
					projectGrants[ns] = map[string]bool{}
				}
				projectGrants[ns][role] = true
			case ns == oam.SystemDefinitionNamespace:
			default:
				report("%s/%s is restricted to namespace %s, which is not a project: adopt it (vela tenant adopt) and migrate again", d.ns, d.name, ns)
			}
		}
		if len(globs) > 0 || d.r.NamespaceSelector != nil {
			selectorGrants = append(selectorGrants, v1alpha1.SelectorGrant{Namespaces: globs, NamespaceSelector: d.r.NamespaceSelector, Grants: []string{role}})
		}
	}
	var roots []string
	for n, t := range in.tenants {
		if t.Spec.Parent == "" {
			roots = append(roots, n)
		}
	}
	for n := range newTenants {
		roots = append(roots, n)
	}
	sort.Strings(roots)
	if len(selectorGrants) > 0 && len(roots) == 0 {
		report("%d restrictions by glob or selector have no root tenant to hold their selector grants: write a Tenant and migrate again", len(selectorGrants))
	}

	for _, n := range sortedKeysOf(newTenants) {
		t := newTenants[n]
		t.Spec.SelectorGrants = append(t.Spec.SelectorGrants, selectorGrants...)
		out.add("new Tenant from "+t.Annotations[tenancy.AnnotationMigratedFrom], t)
	}
	for _, n := range roots {
		t, ok := in.tenants[n]
		if !ok || len(selectorGrants) == 0 {
			continue
		}
		merged := append(append([]v1alpha1.SelectorGrant{}, t.Spec.SelectorGrants...), selectorGrants...)
		out.add("merge into Tenant "+n+": the selector grants its definitions' restrictions named",
			map[string]interface{}{"apiVersion": v1alpha1.SchemeGroupVersion.String(), "kind": "Tenant", "metadata": map[string]interface{}{"name": n},
				"spec": map[string]interface{}{"selectorGrants": merged}})
	}
	made := map[string]bool{}
	sort.SliceStable(projects.list, func(i, j int) bool {
		return tenancy.ProjectRef(projects.list[i]) < tenancy.ProjectRef(projects.list[j])
	})
	for _, p := range projects.list {
		if t := tenancy.ProjectTenant(p); !made[t] {
			made[t] = true
			out.add("where Tenant "+t+"'s Projects live, which its controller keeps", tenancy.TenantNamespaceObject(t))
		}
		if p.Annotations[annotationMerge] != "" {
			out.add("merge into Project "+tenancy.ProjectRef(p)+": the namespaces its label brings in, as environments (kubectl apply --server-side)",
				map[string]interface{}{"apiVersion": v1alpha1.SchemeGroupVersion.String(), "kind": "Project", "metadata": map[string]interface{}{"name": p.Name, "namespace": p.Namespace},
					"spec": map[string]interface{}{"environments": p.Spec.Environments}})
			continue
		}
		grants := map[string]bool{}
		if len(access.ProjectEnvironments(p)) > 1 {
			widened := map[string]bool{}
			for ns := range projectGrants {
				widened[ns] = projects.holds[ns] == p
			}
			bySelector := []*v1alpha1.Tenant{{Spec: v1alpha1.TenantSpec{SelectorGrants: selectorGrants}}}
			for i := range in.allNamespaces {
				n := &in.allNamespaces[i]
				if projects.holds[n.Name] == p && len(tenancy.SelectorGrants(bySelector, n.Name, n.Labels)) > 0 {
					widened[n.Name] = true
				}
			}
			for _, ns := range sortedSet(widened) {
				if widened[ns] {
					report("definitions restricted to namespace %s are granted to the whole of project %s, which holds other namespaces too", ns, tenancy.ProjectRef(p))
				}
			}
		}
		for _, ns := range sortedSetKeys(projectGrants) {
			if projects.holds[ns] != p {
				continue
			}
			for g := range projectGrants[ns] {
				grants[g] = true
			}
			delete(projectGrants, ns)
		}
		p.Spec.Grants = append(p.Spec.Grants, sortedSet(grants)...)
		out.add("new Project from "+p.Annotations[tenancy.AnnotationMigratedFrom]+", adopting its namespaces", p)
	}
	for _, ns := range sortedSetKeys(projectGrants) {
		p, ok := in.projects[ns]
		if !ok {
			continue
		}
		next := append([]string{}, p.Spec.Grants...)
		for _, g := range sortedSet(projectGrants[ns]) {
			if !containsStr(next, g) {
				next = append(next, g)
			}
		}
		if len(next) == len(p.Spec.Grants) {
			continue
		}
		out.add("merge into Project "+ns+": the grants its definitions' restrictions named",
			map[string]interface{}{"apiVersion": v1alpha1.SchemeGroupVersion.String(), "kind": "Project", "metadata": map[string]interface{}{"name": p.Name, "namespace": p.Namespace},
				"spec": map[string]interface{}{"grants": next}})
	}
	if in.accessRoles {
		report("Config %s/%s is there already, and is left as it is: it says what every project may use", oam.SystemDefinitionNamespace, roles.ConfigName)
	} else {
		out.add("parity: the ValidateDefinitionPermissions gate is off by default, so every project keeps using everything",
			map[string]interface{}{"apiVersion": "config.oam.dev/v1alpha1", "kind": "Config",
				"metadata": map[string]interface{}{"name": roles.ConfigName, "namespace": oam.SystemDefinitionNamespace},
				"spec":     map[string]interface{}{"properties": parityProperties()}})
	}

	for _, b := range in.spoke {
		where := "cluster-wide"
		if b.Namespace != "" {
			where = "in namespace " + b.Namespace
		}
		var who []string
		for _, s := range b.Subjects {
			who = append(who, s.Kind+" "+s.Name)
		}
		report("cluster %s: %s hold %s %s (binding %s, from vela auth grant-privileges): it belongs to no project, so it stays; project membership replaces it over time",
			b.Cluster, strings.Join(who, ", "), b.Role, where, b.Name)
	}
	out.Report = append(out.Report, in.notes...)
	return out
}

func (r *migrationResult) add(comment string, obj interface{}) {
	m, ok := obj.(map[string]interface{})
	if !ok {
		b, _ := json.Marshal(obj)
		_ = json.Unmarshal(b, &m)
		delete(m, "status")
		if md, ok := m["metadata"].(map[string]interface{}); ok {
			delete(md, "creationTimestamp")
		}
	}
	r.Manifests = append(r.Manifests, migrationManifest{Comment: comment, Object: m})
}

// parityProperties is the access-roles Config a hub without one behaves as, written in full: what a Config leaves out
// takes the stricter defaults of a new install.
func parityProperties() map[string]interface{} {
	out := map[string]interface{}{}
	if raw, err := json.Marshal(roles.Parity()); err == nil {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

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
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"sort"
	"strings"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	"github.com/spf13/cobra"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/env"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// TenantCommandGroup is vela tenant (KEP-2.36).
func TenantCommandGroup(f clientFactory, order string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "tenant", Short: "Show tenants, and bring existing namespaces into them.",
		Annotations: map[string]string{types.TagCommandType: types.TypePlatform, types.TagCommandOrder: order}}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "Show the tenant tree with each tenant's projects.",
		RunE: func(cmd *cobra.Command, args []string) error {
			var tl v1alpha1.TenantList
			if err := f.Client().List(cmd.Context(), &tl); err != nil {
				return err
			}
			children := map[string][]v1alpha1.Tenant{}
			for _, t := range tl.Items {
				children[t.Spec.Parent] = append(children[t.Spec.Parent], t)
			}
			var walk func(parent, indent string)
			walk = func(parent, indent string) {
				kids := children[parent]
				sort.Slice(kids, func(i, j int) bool { return kids[i].Name < kids[j].Name })
				for _, t := range kids {
					ready := "Ready"
					if c := meta.FindStatusCondition(t.Status.Conditions, "Ready"); c != nil && c.Status != metav1.ConditionTrue {
						ready = c.Reason
					}
					streams.Infof("%s%-*s %-16s projects: %s\n", indent, 24-len(indent), t.Name, ready, strings.Join(t.Status.Projects, ", "))
					walk(t.Name, indent+"  ")
				}
			}
			walk("", "")
			return nil
		},
	})
	var tenant string
	adopt := &cobra.Command{
		Use:   "adopt <namespace> --tenant <tenant>",
		Short: "Bring an existing namespace into a tenant as a project. A hub admin's: it hands the tenant whatever runs there.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: args[0], Annotations: map[string]string{tenancy.AnnotationAdopt: "true"}},
				Spec: v1alpha1.ProjectSpec{Tenant: tenant}}
			if err := f.Client().Create(cmd.Context(), p); err != nil {
				return err
			}
			streams.Infof("Project %s created in tenant %s, adopting the namespace.\n", args[0], tenant)
			return nil
		},
	}
	adopt.Flags().StringVar(&tenant, "tenant", "", "The tenant to adopt it into.")
	_ = adopt.MarkFlagRequired("tenant")
	cmd.AddCommand(adopt)
	return cmd
}

// ProjectCommandGroup is vela project (KEP-2.36).
func ProjectCommandGroup(f clientFactory, c common.Args, order string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "project", Short: "Show projects, choose the current one, and move one between tenants.",
		Annotations: map[string]string{types.TagCommandType: types.TypePlatform, types.TagCommandOrder: order}}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "Show projects with their tenant and targets.",
		RunE: func(cmd *cobra.Command, args []string) error {
			var pl v1alpha1.ProjectList
			if err := f.Client().List(cmd.Context(), &pl); err != nil {
				return err
			}
			cur, _ := env.GetCurrentEnv()
			streams.Infof("  %-18s %-12s %-10s %s\n", "PROJECT", "TENANT", "STATUS", "TARGETS")
			for _, p := range pl.Items {
				mark, ready := " ", "Ready"
				if cur != nil && cur.Namespace == p.Name {
					mark = "*"
				}
				if c := meta.FindStatusCondition(p.Status.Conditions, "Ready"); c != nil && c.Status != metav1.ConditionTrue {
					ready = c.Reason
				}
				streams.Infof("%s %-18s %-12s %-10s %s\n", mark, p.Name, p.Spec.Tenant, ready, strings.Join(p.Status.Targets, ", "))
			}
			return nil
		},
	}, &cobra.Command{
		Use:   "use <project>",
		Short: "Make a project current: vela commands that follow the current env follow it.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var p v1alpha1.Project
			if err := f.Client().Get(cmd.Context(), client.ObjectKey{Name: args[0]}, &p); err != nil {
				return err
			}
			if err := env.SetCurrentEnv(&types.EnvMeta{Name: p.Name, Namespace: p.Name}); err != nil {
				return err
			}
			streams.Infof("Now using project %s (tenant %s).\n", p.Name, p.Spec.Tenant)
			return nil
		},
	}, newProjectMoveCommand(f, streams))
	cmd.AddCommand(newProjectViewCommands(c, streams)...)
	return cmd
}

func newProjectMoveCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var to string
	var dryRun bool
	cmd := &cobra.Command{
		Use:     "move <project> --to <tenant>",
		Short:   "Move a project to another tenant; --dry-run lists what does not fit and which Applications would re-render.",
		Example: "  vela project move payments-api --to risk --dry-run",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			c := f.Client()
			st, err := loadTenancyState(ctx, c)
			if err != nil {
				return err
			}
			p, ok := st.Projects[args[0]]
			if !ok {
				return fmt.Errorf("no Project %s", args[0])
			}
			if _, ok := st.Tenants[to]; !ok {
				return fmt.Errorf("no Tenant %s", to)
			}
			from := p.Spec.Tenant
			before := tenancy.Compute(st)
			moved := p.DeepCopy()
			moved.Spec.Tenant = to
			st.Projects[p.Name] = moved
			st.Bound[p.Name] = []string{to}
			after := tenancy.Compute(st)

			var problems []string
			for _, pr := range after.Projects[p.Name].Problems {
				problems = append(problems, fmt.Sprintf("%s %s: %s", pr.Kind, pr.Name, pr.Reason))
			}
			for _, t := range []string{from, to} {
				if !mayUpdateTenant(ctx, c, t) {
					problems = append(problems, "you may not update tenant "+t+": a move is decided by an admin of both, or a hub admin")
				}
			}
			lost := minus(before.Projects[p.Name].Targets, after.Projects[p.Name].Targets)
			var apps v1beta1.ApplicationList
			if err := c.List(ctx, &apps, client.InNamespace(p.Name)); err != nil {
				return err
			}
			streams.Infof("Moving %s from %s to %s.\n", p.Name, from, to)
			if len(problems) == 0 {
				streams.Info("Fits the new tenant.")
			} else {
				streams.Info("Does not fit:")
				for _, x := range problems {
					streams.Infof("  %s\n", x)
				}
			}
			if len(lost) > 0 {
				streams.Infof("Targets it would lose: %s\n", strings.Join(lost, ", "))
			}
			streams.Infof("Applications that would re-render (context.tenant changes): %d\n", len(apps.Items))
			for _, a := range apps.Items {
				streams.Infof("  %s\n", a.Name)
			}
			if dryRun {
				return nil
			}
			if len(problems) > 0 {
				return fmt.Errorf("not moved: %d problems", len(problems))
			}
			patch := client.MergeFrom(p.DeepCopy())
			live := p.DeepCopy()
			live.Spec.Tenant = to
			if err := c.Patch(ctx, live, patch); err != nil {
				return err
			}
			streams.Info("Moved.")
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "The tenant to move it to.")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Only report.")
	_ = cmd.MarkFlagRequired("to")
	return cmd
}

func mayUpdateTenant(ctx context.Context, c client.Client, tenant string) bool {
	ssar := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
		Verb: "update", Group: roles.GroupCore, Resource: "tenants", Name: tenant}}}
	return c.Create(ctx, ssar) == nil && ssar.Status.Allowed
}

func minus(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !containsStr(b, x) {
			out = append(out, x)
		}
	}
	return out
}

// loadTenancyState reads what the Tenant controller plans from, as the caller sees it.
func loadTenancyState(ctx context.Context, c client.Client) (tenancy.State, error) {
	st := tenancy.State{Tenants: map[string]*v1alpha1.Tenant{}, Projects: map[string]*v1alpha1.Project{}, Bound: map[string][]string{}}
	var tl v1alpha1.TenantList
	if err := c.List(ctx, &tl); err != nil {
		return st, err
	}
	for i := range tl.Items {
		st.Tenants[tl.Items[i].Name] = &tl.Items[i]
	}
	var pl v1alpha1.ProjectList
	if err := c.List(ctx, &pl); err != nil {
		return st, err
	}
	for i := range pl.Items {
		st.Projects[pl.Items[i].Name] = &pl.Items[i]
		st.Bound[pl.Items[i].Name] = []string{pl.Items[i].Spec.Tenant}
	}
	st.Clusters = []roles.Cluster{{Name: multicluster.ClusterLocalName}}
	var secrets corev1.SecretList
	if err := c.List(ctx, &secrets, client.InNamespace(multicluster.ClusterGatewaySecretNamespace), client.HasLabels{clustercommon.LabelKeyClusterCredentialType}); err != nil {
		return st, err
	}
	for _, s := range secrets.Items {
		st.Clusters = append(st.Clusters, roles.Cluster{Name: s.Name, Labels: s.Labels})
	}
	var crs rbacv1.ClusterRoleList
	if err := c.List(ctx, &crs); err != nil {
		return st, err
	}
	byName := map[string]rbacv1.ClusterRole{}
	for _, r := range crs.Items {
		byName[r.Name] = r
	}
	st.Roles = func(n string) (rbacv1.ClusterRole, bool) { r, ok := byName[n]; return r, ok }
	st.Config = (&velaaccess.ConfigSource{Client: c, SystemNamespace: oam.SystemDefinitionNamespace}).Get(ctx)
	return st, nil
}

func newAccessMigrateCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "migrate --dry-run",
		Short: "Write today's definition restrictions as project grants, as manifests, with a report of what cannot be mapped.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !dryRun {
				return fmt.Errorf("migrate only writes manifests in this version: pass --dry-run and apply what it prints")
			}
			manifests, report, err := migrate(cmd.Context(), f.Client())
			if err != nil {
				return err
			}
			streams.Info(manifests)
			streams.Info("# Report")
			for _, r := range report {
				streams.Infof("# - %s\n", r)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print the manifests and the report; change nothing.")
	return cmd
}

// migrate maps definition restrictions to per-thing grants on the Projects they name.
func migrate(ctx context.Context, c client.Client) (string, []string, error) {
	var report []string
	grants := map[string]map[string]bool{}
	type restricted struct {
		kind       roles.DefinitionKind
		ns, name   string
		namespaces []string
		selector   *metav1.LabelSelector
	}
	var all []restricted
	var comps v1beta1.ComponentDefinitionList
	if err := c.List(ctx, &comps); err != nil {
		return "", nil, err
	}
	for _, d := range comps.Items {
		if r := d.Spec.Restrictions; r != nil {
			all = append(all, restricted{roles.DefinitionKinds[0], d.Namespace, d.Name, r.Namespaces, r.NamespaceSelector})
		}
	}
	var traits v1beta1.TraitDefinitionList
	if err := c.List(ctx, &traits); err != nil {
		return "", nil, err
	}
	for _, d := range traits.Items {
		if r := d.Spec.Restrictions; r != nil {
			all = append(all, restricted{roles.DefinitionKinds[1], d.Namespace, d.Name, r.Namespaces, r.NamespaceSelector})
		}
	}
	var pols v1beta1.PolicyDefinitionList
	if err := c.List(ctx, &pols); err != nil {
		return "", nil, err
	}
	for _, d := range pols.Items {
		if r := d.Spec.Restrictions; r != nil {
			all = append(all, restricted{roles.DefinitionKinds[2], d.Namespace, d.Name, r.Namespaces, r.NamespaceSelector})
		}
	}
	var projects v1alpha1.ProjectList
	if err := c.List(ctx, &projects); err != nil {
		return "", nil, err
	}
	byName := map[string]v1alpha1.Project{}
	for _, p := range projects.Items {
		byName[p.Name] = p
	}
	for _, r := range all {
		role := roles.DefinitionRole(r.kind, r.ns, r.name)
		if r.selector != nil {
			report = append(report, fmt.Sprintf("%s/%s restricts by namespaceSelector %s: a selector grant, not mapped by this version", r.ns, r.name, metav1.FormatLabelSelector(r.selector)))
		}
		for _, ns := range r.namespaces {
			if _, ok := byName[ns]; !ok {
				report = append(report, fmt.Sprintf("%s/%s is restricted to namespace %s, which is not a project: adopt it (vela tenant adopt) and migrate again", r.ns, r.name, ns))
				continue
			}
			if grants[ns] == nil {
				grants[ns] = map[string]bool{}
			}
			grants[ns][role] = true
		}
	}
	var docs []string
	for _, ns := range sortedSetKeys(grants) {
		p := byName[ns]
		next := append([]string{}, p.Spec.Grants...)
		for _, g := range sortedSet(grants[ns]) {
			if !containsStr(next, g) {
				next = append(next, g)
			}
		}
		doc := map[string]interface{}{"apiVersion": "core.oam.dev/v1alpha1", "kind": "Project", "metadata": map[string]interface{}{"name": ns},
			"spec": map[string]interface{}{"tenant": p.Spec.Tenant, "grants": next}}
		b, _ := yaml.Marshal(doc)
		docs = append(docs, "# merge into Project "+ns+": the grants its definitions' restrictions named\n"+string(b))
	}
	cfg, _ := json.Marshal(map[string]interface{}{"defaultGrant": roles.RoleAll})
	docs = append(docs, "# parity: the ValidateDefinitionPermissions gate is off by default, so every project keeps using everything\n"+
		"apiVersion: config.oam.dev/v1alpha1\nkind: Config\nmetadata: {name: "+roles.ConfigName+", namespace: "+oam.SystemDefinitionNamespace+"}\nspec:\n  properties: "+string(cfg)+"\n")
	report = append(report, "spoke privileges from vela auth grant-privileges are not read by this version; they stay where they are",
		"the VelaUX datastore is not read by this version")
	return strings.Join(docs, "---\n"), report, nil
}

func sortedSetKeys(m map[string]map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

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
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/grants"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func newTenantOperatorsCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "operators", Short: "Show and set which project roles run and approve operations in a Tenant."}
	cmd.AddCommand(newTenantOperatorsShowCommand(f, streams), newTenantOperatorsSetCommand(f, streams))
	return cmd
}

// operatorsOf asks the hub, as one of the Tenant's people, and otherwise works it out from what a hub admin may read.
func operatorsOf(ctx context.Context, c client.Client, tenant string) ([]tenancy.Operator, error) {
	if m, err := belongTo(ctx, c, "Tenants", ""); err == nil {
		for _, t := range m.Tenants {
			if t.Name != tenant || len(t.Operators) == 0 {
				continue
			}
			var out []tenancy.Operator
			for _, o := range t.Operators {
				out = append(out, tenancy.Operator{Role: o.Role, Run: o.Runs, Approve: o.Approves})
			}
			return out, nil
		}
	}
	refused := ui.Exit(ui.CodeNotPermitted, "you do not belong to Tenant %s, or it is not there", tenant)
	var list v1alpha1.TenantList
	if err := c.List(ctx, &list); err != nil {
		return nil, refused
	}
	by := map[string]*v1alpha1.Tenant{}
	for i := range list.Items {
		by[list.Items[i].Name] = &list.Items[i]
	}
	if by[tenant] == nil {
		return nil, fmt.Errorf("there is no Tenant %s", tenant)
	}
	config, err := grants.Config(ctx, c)
	if err != nil {
		return nil, err
	}
	return tenancy.Operators(roles.Chain(tenant, by), config), nil
}

type operatorView struct {
	Role     string   `json:"role"`
	Runs     []string `json:"runs"`
	Approves []string `json:"approves"`
}

func newTenantOperatorsShowCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use: "show <tenant>", Args: cobra.ExactArgs(1),
		Short: "Show what each project role runs and approves in a Tenant's projects, by an operation's impact.",
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := operatorsOf(cmd.Context(), f.Client(), args[0])
			if err != nil {
				return err
			}
			all, table := []operatorView{}, ui.Table{Columns: []string{"ROLE", "RUNS", "APPROVES"}}
			for _, o := range list {
				all = append(all, operatorView{Role: o.Role, Runs: append([]string{}, o.Run...), Approves: append([]string{}, o.Approve...)})
				table.Rows = append(table.Rows, []string{o.Role, strings.Join(o.Run, ", "), strings.Join(o.Approve, ", ")})
			}
			return NewUI(streams).Print(format, all, table)
		},
	}
	addOutputFlag(cmd, &format)
	return cmd
}

// parseImpacts reads impacts as people give them; none is an empty list, and nothing given is nil.
func parseImpacts(flag string, given []string) ([]v1alpha1.OperationImpact, error) {
	if len(given) == 0 {
		return nil, nil
	}
	out := []v1alpha1.OperationImpact{}
	if len(given) == 1 && given[0] == "none" {
		return out, nil
	}
	for _, i := range given {
		if !slices.Contains(roles.Impacts, v1alpha1.OperationImpact(i)) {
			return nil, ui.Usagef("--%s %s is not one of safe, disruptive, irreversible, or none", flag, i)
		}
		out = append(out, v1alpha1.OperationImpact(i))
	}
	return out, nil
}

func newTenantOperatorsSetCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var runs, approves []string
	var inherit bool
	who := &acting{}
	cmd := &cobra.Command{
		Use: "set <tenant> <role>", Args: cobra.ExactArgs(2),
		Short: "Set what a project role runs and approves in a Tenant's projects. The admins of the Tenant above set it, or a hub admin.",
		Example: "  vela tenant operators set payments developer --runs safe,disruptive --approves safe\n" +
			"  vela tenant operators set payments operator --approves none\n" +
			"  vela tenant operators set payments developer --inherit    # what the level above has",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u, role := cmd.Context(), NewUI(streams), v1alpha1.ProjectRole(args[1])
			if !slices.Contains(tenancy.OperatorRoles, role) {
				return ui.Usagef("%s is not a role that runs operations: %s", role, joinRoles(tenancy.OperatorRoles))
			}
			run, err := parseImpacts("runs", runs)
			if err != nil {
				return err
			}
			approve, err := parseImpacts("approves", approves)
			if err != nil {
				return err
			}
			if inherit == (run != nil || approve != nil) {
				return ui.Usagef("give --runs, --approves or both, or --inherit")
			}
			parent, err := parentOf(ctx, f.Client(), args[0])
			if err != nil {
				return err
			}
			g := &grantee{tenant: args[0]}
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, g.needs(true, parent)...)
			if err != nil {
				return err
			}
			t, err := readTenant(ctx, f.Client(), args[0])
			if err != nil {
				return err
			}
			if err := changeTenant(ctx, f.Client(), t, func(t *v1alpha1.Tenant) error {
				r, a := run, approve
				if own := t.Spec.ProjectRoles[role]; !inherit {
					// One not given stays as it is.
					if r == nil {
						r = own.OperationImpact
					}
					if a == nil {
						a = own.ApproveImpact
					}
				}
				return tenancy.SetOperator(t, role, r, a)
			}); err != nil {
				return err
			}
			u.Notef("Tenant %s is changed. vela tenant operators show %s says what each role has now.", t.Name, t.Name)
			return nil
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringSliceVar(&runs, "runs", nil, "The impacts of the operations it runs: safe, disruptive, irreversible; or none.")
	cmd.Flags().StringSliceVar(&approves, "approves", nil, "The impacts of those it approves, never one the same person started; or none.")
	cmd.Flags().BoolVar(&inherit, "inherit", false, "Go by the Tenant above, or the hub's setting.")
	return cmd
}

func newProjectOperatorsCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "operators", Short: "Show and set which roles run operations on each of a project's clusters."}
	cmd.AddCommand(newProjectOperatorsShowCommand(f, streams), newProjectOperatorsSetCommand(f, streams))
	return cmd
}

type operatedView struct {
	Cluster string   `json:"cluster"`
	Roles   []string `json:"roles"`
}

func newProjectOperatorsShowCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "show <tenant>/<project>", Args: cobra.ExactArgs(1),
		Short: "Show which roles run operations on each cluster a project deploys to; vela tenant operators show says which operations.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u, g := cmd.Context(), NewUI(streams), &grantee{project: args[0]}
			if err := g.resolve(ctx, f.Client()); err != nil {
				return err
			}
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, on("get", projects, tenancy.TenantNamespace(g.tenant), g.name))
			if err != nil {
				return err
			}
			p := &v1alpha1.Project{}
			if err := f.Client().Get(ctx, client.ObjectKey{Namespace: tenancy.TenantNamespace(g.tenant), Name: g.name}, p); err != nil {
				return err
			}
			all, table := []operatedView{}, ui.Table{Columns: []string{"CLUSTER", "ROLES"}}
			for _, c := range tenancy.OperatedClusters(p) {
				all = append(all, operatedView{Cluster: c.Name, Roles: c.Roles})
				table.Rows = append(table.Rows, []string{c.Name, strings.Join(c.Roles, ", ")})
			}
			return u.Print(format, all, table)
		},
	}
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	return cmd
}

func newProjectOperatorsSetCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var only []string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "set <tenant>/<project> <cluster>", Args: cobra.ExactArgs(2),
		Short: "Let only some roles run operations on one of a project's clusters. Its Tenant's admins set it.",
		Example: "  vela project operators set payments/api prod --roles operator,admin\n" +
			"  vela project operators set payments/api prod --roles all",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u, g := cmd.Context(), NewUI(streams), &grantee{project: args[0]}
			if len(only) == 0 {
				return ui.Usagef("give --roles: some of %s, or all", joinRoles(tenancy.OperatorRoles))
			}
			set := tenancy.OperatorRoles
			if len(only) != 1 || only[0] != "all" {
				set = nil
				for _, r := range only {
					if !slices.Contains(tenancy.OperatorRoles, v1alpha1.ProjectRole(r)) {
						return ui.Usagef("--roles %s is not one of %s, or all", r, joinRoles(tenancy.OperatorRoles))
					}
					set = append(set, v1alpha1.ProjectRole(r))
				}
			}
			if err := g.resolve(ctx, f.Client()); err != nil {
				return err
			}
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, g.needs(false, "")...)
			if err != nil {
				return err
			}
			if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
				p := &v1alpha1.Project{}
				if err := f.Client().Get(ctx, client.ObjectKey{Namespace: tenancy.TenantNamespace(g.tenant), Name: g.name}, p); err != nil {
					return err
				}
				if err := tenancy.SetOperatedCluster(p, args[1], set); err != nil {
					return err
				}
				return f.Client().Update(ctx, p)
			}); err != nil {
				return err
			}
			u.Notef("On %s, operations of project %s/%s are run by: %s.", args[1], g.tenant, g.name, joinRoles(set))
			return nil
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringSliceVar(&only, "roles", nil, "The roles, or all.")
	return cmd
}

// heldView is a Config or a template a Tenant holds for its projects.
type heldView struct {
	Name    string `json:"name"`
	Private bool   `json:"private"`
}

const (
	heldConfig   = "config/"
	heldTemplate = "config-template/"
)

func newAccessPrivateCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var tenant, format string
	var off bool
	who := &acting{}
	cmd := &cobra.Command{
		Use: "private [<kind>/<name>...]", Args: cobra.ArbitraryArgs,
		Short: "Keep a Tenant's own Configs from its projects, or show which are.",
		Long:  "Keep a Tenant's own Configs from its projects, or show which are. The templates behind them are the Platform's: a hub admin names one as config-template/<name>.",
		Example: "  vela access private --tenant payments                        # which are\n" +
			"  vela access private config/registry --tenant payments\n" +
			"  vela access private config/registry --tenant payments --off  # its projects may read it again",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			if tenant == "" {
				return ui.Usagef("give --tenant <tenant>")
			}
			if off && len(args) == 0 {
				return ui.Usagef("name what its projects may read again, such as config/registry")
			}
			for _, a := range args {
				if _, name := heldThing(a); name == "" {
					return ui.Usagef("%q is not config/<name>", a)
				}
			}
			verb := "update"
			if len(args) == 0 {
				verb = "get"
			}
			needs := []assume.Need{onTenant("get", tenant), onTenant(verb, tenant)}
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, needs...)
			if err != nil {
				return err
			}
			c := f.Client()
			t, err := readTenant(ctx, c, tenant)
			if err != nil {
				return err
			}
			home := tenancy.SharedNamespace(t)
			if len(args) == 0 {
				return listHeld(ctx, u, c, home, format, tenant)
			}
			for _, a := range args {
				obj, name := heldThing(a)
				if err := c.Get(ctx, client.ObjectKey{Namespace: home, Name: name}, obj); err != nil {
					if apierrors.IsForbidden(err) && strings.HasPrefix(a, heldTemplate) {
						return ui.Exit(ui.CodeNotPermitted, "config templates are the Platform's: a hub admin says who reads them")
					}
					if client.IgnoreNotFound(err) == nil {
						return fmt.Errorf("there is no %s in Tenant %s", a, tenant)
					}
					return err
				}
				was := obj.DeepCopyObject().(client.Object) //nolint:forcetypeassert // a copy of one
				labels := map[string]string{}
				for k, v := range obj.GetLabels() {
					labels[k] = v
				}
				if off {
					delete(labels, access.LabelPrivate)
				} else {
					labels[access.LabelPrivate] = "true"
				}
				obj.SetLabels(labels)
				if err := c.Patch(ctx, obj, client.MergeFrom(was)); err != nil {
					return err
				}
				if off {
					u.Notef("Tenant %s's projects may read %s.", tenant, a)
				} else {
					u.Notef("%s is Tenant %s's own: its projects may not read it.", a, tenant)
				}
			}
			return nil
		},
	}
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	cmd.Flags().StringVar(&tenant, "tenant", "", "The Tenant holding them.")
	cmd.Flags().BoolVar(&off, "off", false, "Let its projects read them again.")
	return cmd
}

func heldThing(v string) (client.Object, string) {
	if n, ok := strings.CutPrefix(v, heldConfig); ok {
		return &configv1alpha1.Config{}, n
	}
	if n, ok := strings.CutPrefix(v, heldTemplate); ok {
		return &configv1alpha1.ConfigTemplate{}, n
	}
	return nil, ""
}

func listHeld(ctx context.Context, u *ui.UI, c client.Client, home, format, tenant string) error {
	var configs configv1alpha1.ConfigList
	if err := c.List(ctx, &configs, client.InNamespace(home)); err != nil {
		return err
	}
	var templates configv1alpha1.ConfigTemplateList
	// The templates are for a hub admin to see.
	if err := c.List(ctx, &templates, client.InNamespace(home)); err != nil && !apierrors.IsForbidden(err) {
		return err
	}
	all, table := []heldView{}, ui.Table{Columns: []string{"NAME", "ITS PROJECTS MAY READ IT"}, Empty: "Tenant " + tenant + " holds no Configs."}
	add := func(name string, labels map[string]string) {
		v := heldView{Name: name, Private: labels[access.LabelPrivate] == "true"}
		all = append(all, v)
		table.Rows = append(table.Rows, []string{name, map[bool]string{true: "no", false: "yes"}[v.Private]})
	}
	for i := range configs.Items {
		add(heldConfig+configs.Items[i].Name, configs.Items[i].Labels)
	}
	for i := range templates.Items {
		add(heldTemplate+templates.Items[i].Name, templates.Items[i].Labels)
	}
	return u.Print(format, all, table)
}

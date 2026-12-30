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
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/env"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

var (
	projects = v1alpha1.SchemeGroupVersion.WithResource("projects")
	tenants  = v1alpha1.SchemeGroupVersion.WithResource("tenants")
)

// projectRoles are the roles a member may have, the widest last.
var projectRoles = []v1alpha1.ProjectRole{v1alpha1.ProjectRoleViewer, v1alpha1.ProjectRoleOperator, v1alpha1.ProjectRoleDeveloper, v1alpha1.ProjectRoleAuthor, v1alpha1.ProjectRoleAdmin}

func addOutputFlag(cmd *cobra.Command, format *string) {
	cmd.Flags().StringVarP(format, "output", "o", ui.FormatTable, "One of table, json, yaml.")
}

// projectView is a project as the CLI prints it.
type projectView struct {
	Name         string            `json:"name"`
	Alias        string            `json:"alias,omitempty"`
	Description  string            `json:"description,omitempty"`
	Namespace    string            `json:"namespace"`
	Status       string            `json:"status"`
	Message      string            `json:"message,omitempty"`
	Current      bool              `json:"current,omitempty"`
	Environments map[string]string `json:"environments,omitempty"`
	Destinations []string          `json:"destinations,omitempty"`
	// Roles and Assumes are the caller's own, where the hub answers with what they belong to.
	Roles   []string `json:"roles,omitempty"`
	Assumes []string `json:"assumes,omitempty"`
}

func isCurrent(namespace string) bool {
	cur, _ := env.GetCurrentEnv()
	return cur != nil && cur.Namespace == namespace
}

// projectViews are the hub's projects, or for somebody who may not list them, those they belong to.
func projectViews(ctx context.Context, c client.Client) (out []projectView, mine bool, err error) {
	out = []projectView{} // an empty list is [], not null
	var list v1alpha1.ProjectList
	switch err := c.List(ctx, &list); {
	case apierrors.IsForbidden(err):
		m, err := belongTo(ctx, c, "projects", "vela project show <tenant>/<project>")
		if err != nil {
			return nil, false, err
		}
		for _, p := range m.Projects {
			out = append(out, projectView{Name: p.Tenant + "/" + p.Name, Alias: p.Alias, Description: p.Description, Namespace: p.Namespace, Status: p.Status, Message: p.Message,
				Current: isCurrent(p.Namespace), Environments: p.Environments, Destinations: p.Destinations, Roles: p.Roles, Assumes: p.Assumes})
		}
		return out, true, nil
	case err != nil:
		return nil, false, err
	}
	for i := range list.Items {
		out = append(out, viewProject(&list.Items[i]))
	}
	return out, false, nil
}

// projectSeen is one project by <tenant>/<project> or its namespace, for whoever may read it or belongs to it.
func projectSeen(ctx context.Context, c client.Client, ref string) (projectView, error) {
	p, err := findProject(ctx, c, ref)
	if err == nil {
		return viewProject(p), nil
	}
	if apierrors.IsForbidden(err) {
		if all, _, e := projectViews(ctx, c); e == nil {
			for _, v := range all {
				if v.Name == ref || v.Namespace == ref {
					return v, nil
				}
			}
		}
	}
	return projectView{}, err
}

func viewProject(p *v1alpha1.Project) projectView {
	v := projectView{Name: tenancy.ProjectRef(p), Alias: p.Annotations[tenancy.AnnotationAlias], Description: p.Spec.Description,
		Namespace: tenancy.ProjectNamespace(p), Destinations: p.Status.Destinations}
	if v.Description == "" {
		v.Description = p.Annotations[tenancy.AnnotationDescription]
	}
	v.Current = isCurrent(v.Namespace)
	v.Status, v.Message = tenancy.Readiness(p, p.Status.Conditions)
	for _, e := range p.Status.Environments {
		if v.Environments == nil {
			v.Environments = map[string]string{}
		}
		v.Environments[e.Name] = e.Namespace
	}
	return v
}

func newProjectListCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Args: cobra.NoArgs,
		Short: "Show projects with their tenant and destinations.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			all, mine, err := projectViews(cmd.Context(), f.Client())
			if err != nil {
				return err
			}
			table := ui.Table{Columns: []string{"PROJECT", "NAMESPACE", "STATUS", "DESTINATIONS"}, Empty: "There are no projects."}
			if mine {
				table.Columns, table.Empty = append(table.Columns, "YOUR ROLES"), "You belong to no project."
			}
			for _, v := range all {
				name := v.Name
				if v.Current {
					name += " (current)"
				}
				row := []string{name, v.Namespace, v.Status, strings.Join(v.Destinations, ", ")}
				if mine {
					row = append(row, rolesOf(v.Roles, v.Assumes))
				}
				table.Rows = append(table.Rows, row)
			}
			return NewUI(streams).Print(format, all, table)
		},
	}
	addOutputFlag(cmd, &format)
	return cmd
}

func newProjectShowCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use: "show [<tenant>/<project>]", Args: cobra.MaximumNArgs(1),
		Short: "Show a project: where it is, its environments and where it may deploy.",
		RunE: func(cmd *cobra.Command, args []string) error {
			u := NewUI(streams)
			ref, err := projectNamed(cmd.Context(), u, f.Client(), "vela project show <tenant>/<project>", args)
			if err != nil {
				return err
			}
			v, err := projectSeen(cmd.Context(), f.Client(), ref)
			if err != nil {
				return err
			}
			rows := [][]string{{"Project", v.Name}}
			for _, r := range [][]string{{"Alias", v.Alias}, {"Description", v.Description}, {"Namespace", v.Namespace}, {"Status", strings.TrimSuffix(v.Status+": "+v.Message, ": ")}} {
				if r[1] != "" {
					rows = append(rows, r)
				}
			}
			for _, n := range sortedKeysOf(v.Environments) {
				rows = append(rows, []string{"Environment " + n, v.Environments[n]})
			}
			for _, d := range v.Destinations {
				rows = append(rows, []string{"May deploy to", d})
			}
			if r := rolesOf(v.Roles, v.Assumes); r != "" {
				rows = append(rows, []string{"Your roles", r})
			}
			return u.Print(format, v, ui.Table{Rows: rows})
		},
	}
	addOutputFlag(cmd, &format)
	return cmd
}

// projectNamed is the project args name, or one picked in a terminal.
func projectNamed(ctx context.Context, u *ui.UI, c client.Client, usage string, args []string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	var of []ui.Option
	if u.Interactive() {
		var list v1alpha1.ProjectList
		if err := c.List(ctx, &list); err != nil {
			return "", err
		}
		for i := range list.Items {
			of = append(of, ui.Option{Value: tenancy.ProjectRef(&list.Items[i]), Note: list.Items[i].Annotations[tenancy.AnnotationAlias]})
		}
	}
	return u.Pick(ctx, "project", usage, of)
}

// splitProject is the Tenant and name of <tenant>/<project>; for a project named by its namespace it is looked up.
func splitProject(ctx context.Context, c client.Client, ref string) (tenant, name string, err error) {
	if t, n, ok := strings.Cut(ref, "/"); ok {
		if t == "" || n == "" || strings.Contains(n, "/") {
			return "", "", ui.Usagef("a project is <tenant>/<project>, not %q", ref)
		}
		return t, n, nil
	}
	p, err := findProject(ctx, c, ref)
	if err != nil {
		return "", "", err
	}
	return tenancy.ProjectTenant(p), p.Name, nil
}

func newProjectCreateCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var alias, description string
	var admins []string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "create [<tenant>/<project>]", Args: cobra.MaximumNArgs(1),
		Short:   "Make a project in a Tenant, with a namespace of its own on the hub.",
		Example: "  vela project create payments/web --alias \"Web Shop\" --admin ann --admin group:web-leads",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			ref, err := newProjectRef(ctx, u, f.Client(), args)
			if err != nil {
				return err
			}
			tenant, name, err := splitProject(ctx, f.Client(), ref)
			if err != nil {
				return err
			}
			if bad := validation.IsDNS1123Label(name); len(bad) > 0 {
				return ui.Usagef("a project cannot be called %q: %s", name, bad[0])
			}
			p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace(tenant), Name: name}, Spec: v1alpha1.ProjectSpec{Description: description}}
			if alias != "" {
				metav1.SetMetaDataAnnotation(&p.ObjectMeta, tenancy.AnnotationAlias, alias)
			}
			for _, a := range admins {
				s, err := tenancy.ParseSubject(a)
				if err != nil {
					return ui.Usagef("--admin: %w", err)
				}
				p.Spec.Members = tenancy.AddMember(p.Spec.Members, s, v1alpha1.ProjectRoleAdmin)
			}
			// Only whoever may change a Tenant makes projects in it.
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, assume.Need{Verb: "update", Group: tenants.Group, Resource: tenants.Resource, Name: tenant}, on("create", projects, p.Namespace, ""))
			if err != nil {
				return err
			}
			if err := f.Client().Create(ctx, p); err != nil {
				if apierrors.IsAlreadyExists(err) {
					return fmt.Errorf("there is a project %s already", ref)
				}
				return err
			}
			return projectMade(ctx, u, f.Client(), p)
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringVar(&alias, "alias", "", "What people call it, shown beside its name.")
	cmd.Flags().StringVar(&description, "description", "", "What it is for.")
	cmd.Flags().StringArrayVar(&admins, "admin", nil, "Somebody to be its admin: a username, group:<name> or serviceaccount:<namespace>/<name>; repeat for more.")
	return cmd
}

func newProjectRef(ctx context.Context, u *ui.UI, c client.Client, args []string) (string, error) {
	if len(args) > 0 || !u.Interactive() {
		if len(args) == 0 {
			return "", ui.Usagef("a project is required: vela project create <tenant>/<project>")
		}
		return args[0], nil
	}
	var list v1alpha1.TenantList
	if err := c.List(ctx, &list); err != nil {
		return "", err
	}
	var of []ui.Option
	for _, t := range list.Items {
		if t.Name != tenancy.PlatformTenant() {
			of = append(of, ui.Option{Value: t.Name, Note: t.Annotations[tenancy.AnnotationAlias]})
		}
	}
	tenant, err := u.Pick(ctx, "Tenant", "vela project create <tenant>/<project>", of)
	if err != nil {
		return "", err
	}
	got, err := u.Fill(ctx, []ui.Field{{Name: "name", Title: "Name", Kind: ui.KindString, Required: true, Check: func(v any) error {
		if bad := validation.IsDNS1123Label(fmt.Sprint(v)); len(bad) > 0 {
			return errors.New(bad[0])
		}
		return nil
	}}}, map[string]any{})
	if err != nil {
		return "", err
	}
	return tenant + "/" + fmt.Sprint(got["name"]), nil
}

// madeWait is how long a new Tenant or project is waited for; the controller goes on with one that takes longer.
var madeWait = 30 * time.Second

// projectMade says how a new project came out, once the controller has given it its namespace.
func projectMade(ctx context.Context, u *ui.UI, c client.Client, p *v1alpha1.Project) error {
	ref := tenancy.ProjectRef(p)
	for until := time.Now().Add(madeWait); time.Now().Before(until); {
		if err := c.Get(ctx, client.ObjectKeyFromObject(p), p); err != nil {
			u.Notef("Project %s is made.", ref)
			return nil //nolint:nilerr // whoever may make one need not be able to read it back
		}
		switch p.Status.Phase {
		case v1alpha1.NamespaceReady:
			u.Notef("Project %s is ready, in namespace %s. vela project use %s makes it current.", ref, p.Status.Namespace, ref)
			return nil
		case v1alpha1.NamespaceConflict:
			return fmt.Errorf("project %s is made, and has no namespace: %s", ref, viewProject(p).Message)
		case v1alpha1.NamespacePending:
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	u.Notef("Project %s is made. It is not ready yet: vela project show %s says how it stands.", ref, ref)
	return nil
}

// editing is a project somebody may change, with f as them.
func editing(cmd *cobra.Command, args []string, u *ui.UI, who *acting, f velacmd.Factory, usage, verb string) (*v1alpha1.Project, velacmd.Factory, error) {
	ctx := cmd.Context()
	ref, err := projectNamed(ctx, u, f.Client(), usage, args)
	if err != nil {
		return nil, nil, err
	}
	tenant, name, err := splitProject(ctx, f.Client(), ref)
	if err != nil {
		return nil, nil, err
	}
	ns := tenancy.TenantNamespace(tenant)
	f, _, err = who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, on("get", projects, ns, name), on(verb, projects, ns, name))
	if err != nil {
		return nil, nil, err
	}
	p := &v1alpha1.Project{}
	if err := f.Client().Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, p); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil, fmt.Errorf("there is no project %s/%s", tenant, name)
		}
		return nil, nil, err
	}
	return p, f, nil
}

// changeProject writes change to p as it is now.
func changeProject(ctx context.Context, c client.Client, p *v1alpha1.Project, change func(*v1alpha1.Project) error) error {
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		if err := c.Get(ctx, client.ObjectKeyFromObject(p), p); err != nil {
			return err
		}
		if err := change(p); err != nil {
			return err
		}
		return c.Update(ctx, p)
	})
}

func newProjectEditCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var alias, description string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "edit [<tenant>/<project>]", Args: cobra.MaximumNArgs(1),
		Short:   "Change what a project is called and described as; vela project members changes its people.",
		Example: "  vela project edit payments/web --alias \"Web Shop\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			u := NewUI(streams)
			given := map[string]any{}
			for n, v := range map[string]string{"alias": alias, "description": description} {
				if cmd.Flags().Changed(n) {
					given[n] = v
				}
			}
			if len(given) == 0 && !u.Interactive() {
				return ui.Usagef("give --alias or --description")
			}
			p, f, err := editing(cmd, args, u, who, f, "vela project edit <tenant>/<project>", "update")
			if err != nil {
				return err
			}
			if len(given) == 0 {
				v := viewProject(p)
				if given, err = u.Fill(cmd.Context(), []ui.Field{{Name: "alias", Title: "Alias", Kind: ui.KindString, Current: v.Alias}, {Name: "description", Title: "Description", Kind: ui.KindString, Current: v.Description}}, given); err != nil {
					return err
				}
			}
			text := func(n string) (string, bool) {
				v, ok := given[n]
				s, _ := v.(string)
				return s, ok
			}
			if err := changeProject(cmd.Context(), f.Client(), p, func(p *v1alpha1.Project) error {
				if s, ok := text("alias"); ok {
					delete(p.Annotations, tenancy.AnnotationAlias)
					if s != "" {
						metav1.SetMetaDataAnnotation(&p.ObjectMeta, tenancy.AnnotationAlias, s)
					}
				}
				if s, ok := text("description"); ok {
					// VelaUX keeps its own as an annotation, which the spec's comes before.
					delete(p.Annotations, tenancy.AnnotationDescription)
					p.Spec.Description = s
				}
				return nil
			}); err != nil {
				return err
			}
			u.Notef("Project %s is changed.", tenancy.ProjectRef(p))
			return nil
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringVar(&alias, "alias", "", "What people call it; empty takes it away.")
	cmd.Flags().StringVar(&description, "description", "", "What it is for; empty takes it away.")
	return cmd
}

func newProjectDeleteCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	who := &acting{}
	cmd := &cobra.Command{
		Use: "delete [<tenant>/<project>]", Args: cobra.MaximumNArgs(1),
		Short: "Delete a project. Its Tenant's deletionPolicy says whether its namespace, and what runs there, goes too.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			p, f, err := editing(cmd, args, u, who, f, "vela project delete <tenant>/<project>", "delete")
			if err != nil {
				return err
			}
			ref := tenancy.ProjectRef(p)
			if err := u.Confirm(ctx, "Delete project "+ref+"?", whatGoes(ctx, f.Client(), p)); err != nil {
				return err
			}
			// The one that was asked about, and not another made since under its name.
			if err := f.Client().Delete(ctx, p, client.Preconditions{UID: &p.UID}); client.IgnoreNotFound(err) != nil {
				return err
			}
			u.Notef("Project %s is being deleted.", ref)
			return nil
		},
	}
	who.addFlags(cmd)
	return cmd
}

// whatGoes says what deleting p does to its namespace and Applications, as far as the caller may read it.
func whatGoes(ctx context.Context, c client.Client, p *v1alpha1.Project) string {
	ns, apps := tenancy.ProjectNamespace(p), "its Applications"
	var list v1beta1.ApplicationList
	if err := c.List(ctx, &list, client.InNamespace(ns)); err == nil {
		apps = fmt.Sprintf("its %d Applications", len(list.Items))
		if len(list.Items) == 1 {
			apps = "its 1 Application"
		}
	}
	t := &v1alpha1.Tenant{}
	switch err := c.Get(ctx, client.ObjectKey{Name: tenancy.ProjectTenant(p)}, t); {
	case err != nil:
		return fmt.Sprintf("Its Tenant's deletionPolicy, which you may not read, says whether namespace %s and %s go with it.", ns, apps)
	case t.DeletionPolicyOrDefault() == v1alpha1.DeletionPolicyDelete:
		return fmt.Sprintf("Namespace %s and %s are deleted with it.", ns, apps)
	}
	return fmt.Sprintf("Namespace %s and %s stay, in no project, until a hub admin adopts or releases the namespace.", ns, apps)
}

func newProjectMembersCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "members", Aliases: []string{"member"}, Short: "Show, add and remove a project's people."}
	cmd.AddCommand(newProjectMembersListCommand(f, streams), newProjectMembersAddCommand(f, streams), newProjectMembersRemoveCommand(f, streams))
	return cmd
}

type memberView struct {
	Subject string                 `json:"subject"`
	Role    v1alpha1.ProjectRole   `json:"role,omitempty"`
	Assume  []v1alpha1.ProjectRole `json:"assume,omitempty"`
	// Tenant is where they have it from, when not the project itself.
	Tenant string `json:"tenant,omitempty"`
}

func newProjectMembersListCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "list [<tenant>/<project>]", Aliases: []string{"ls"}, Args: cobra.MaximumNArgs(1),
		Short: "Show everybody with a role in a project, its own and those its Tenants give it.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			p, f, err := editing(cmd, args, u, who, f, "vela project members list <tenant>/<project>", "get")
			if err != nil {
				return err
			}
			chain, unread := tenantsAbove(ctx, f.Client(), p)
			table := ui.Table{Columns: []string{"WHO", "ROLE", "MAY ASSUME", "FROM"}, Empty: "Project " + tenancy.ProjectRef(p) + " has no members."}
			all := []memberView{}
			for _, x := range tenancy.People(p, chain) {
				v := memberView{Subject: tenancy.SubjectRef(x.Subject), Role: x.Holds, Assume: x.Assumes, Tenant: x.Tenant}
				all = append(all, v)
				from := "project"
				if v.Tenant != "" {
					from = "Tenant " + v.Tenant
				}
				table.Rows = append(table.Rows, []string{v.Subject, string(v.Role), joinRoles(v.Assume), from})
			}
			if unread != "" {
				u.Notef("You may not read Tenant %s: whoever it gives a role here is not listed.", unread)
			}
			return u.Print(format, all, table)
		},
	}
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	return cmd
}

// tenantsAbove are p's Tenant and those above it, as far as the caller may read, and the first they may not.
func tenantsAbove(ctx context.Context, c client.Client, p *v1alpha1.Project) (chain []*v1alpha1.Tenant, unread string) {
	for name := tenancy.ProjectTenant(p); name != "" && len(chain) < 32; {
		t := &v1alpha1.Tenant{}
		if err := c.Get(ctx, client.ObjectKey{Name: name}, t); err != nil {
			return chain, name
		}
		chain = append(chain, t)
		name = t.Spec.Parent
	}
	return chain, ""
}

func joinRoles(rs []v1alpha1.ProjectRole) string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = string(r)
	}
	return strings.Join(out, ", ")
}

func parseRoles(flag string, in []string) ([]v1alpha1.ProjectRole, error) {
	var out []v1alpha1.ProjectRole
	for _, r := range in {
		if !slices.Contains(projectRoles, v1alpha1.ProjectRole(r)) {
			return nil, ui.Usagef("--%s %s is not one of %s", flag, r, joinRoles(projectRoles))
		}
		out = append(out, v1alpha1.ProjectRole(r))
	}
	return out, nil
}

func newProjectMembersAddCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var role string
	var assumes []string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "add <tenant>/<project> <who>...", Args: cobra.MinimumNArgs(2),
		Short: "Give people a role in a project, to hold all the time or to assume when they need it.",
		Example: "  vela project members add payments/web ann --role developer\n" +
			"  vela project members add payments/web group:web-oncall --role viewer --may-assume operator",
		RunE: func(cmd *cobra.Command, args []string) error {
			hold, err := parseRoles("role", strings.Fields(role))
			if err != nil {
				return err
			}
			may, err := parseRoles("may-assume", assumes)
			if err != nil {
				return err
			}
			u := NewUI(streams)
			if len(hold)+len(may) == 0 {
				of := make([]ui.Option, len(projectRoles))
				for i, r := range projectRoles {
					of[i] = ui.Option{Value: string(r)}
				}
				picked, err := u.Pick(cmd.Context(), "role", "--role <role>, or --may-assume <role>", of)
				if err != nil {
					return err
				}
				hold = []v1alpha1.ProjectRole{v1alpha1.ProjectRole(picked)}
			}
			if len(hold) == 0 {
				hold = []v1alpha1.ProjectRole{""}
			}
			return changeMembers(cmd, args, u, who, f, func(p *v1alpha1.Project, names []string) (string, error) {
				for _, n := range names {
					s, err := tenancy.ParseSubject(n)
					if err != nil {
						return "", ui.Usagef("%w", err)
					}
					p.Spec.Members = tenancy.AddMember(p.Spec.Members, s, hold[0], may...)
				}
				return "added to", nil
			})
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringVar(&role, "role", "", "The role they hold: "+joinRoles(projectRoles)+". Where the Tenant has no standing roles they assume it instead.")
	cmd.Flags().StringSliceVar(&assumes, "may-assume", nil, "Roles they may assume for a session.")
	return cmd
}

func newProjectMembersRemoveCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var only []string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "remove <tenant>/<project> <who>...", Aliases: []string{"rm"}, Args: cobra.MinimumNArgs(2),
		Short: "Take people out of a project, or take some of their roles.",
		RunE: func(cmd *cobra.Command, args []string) error {
			roles, err := parseRoles("role", only)
			if err != nil {
				return err
			}
			return changeMembers(cmd, args, NewUI(streams), who, f, func(p *v1alpha1.Project, names []string) (string, error) {
				for _, n := range names {
					s, err := tenancy.ParseSubject(n)
					if err != nil {
						return "", ui.Usagef("%w", err)
					}
					left, had := tenancy.RemoveMember(p.Spec.Members, s, roles...)
					if !had {
						return "", fmt.Errorf("%s has no such role of project %s's own: one from its Tenant is changed there, and vela project members list says which", tenancy.SubjectRef(s), tenancy.ProjectRef(p))
					}
					p.Spec.Members = left
				}
				return "removed from", nil
			})
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringSliceVar(&only, "role", nil, "Only these roles, held or assumed; all of them when left out.")
	return cmd
}

// changeMembers writes change for the people args name after the project.
func changeMembers(cmd *cobra.Command, args []string, u *ui.UI, who *acting, f velacmd.Factory, change func(*v1alpha1.Project, []string) (string, error)) error {
	names := args[1:]
	for _, n := range names {
		if _, err := tenancy.ParseSubject(n); err != nil {
			return ui.Usagef("%w", err)
		}
	}
	p, f, err := editing(cmd, args, u, who, f, "", "update")
	if err != nil {
		return err
	}
	var did string
	if err := changeProject(cmd.Context(), f.Client(), p, func(p *v1alpha1.Project) (err error) {
		did, err = change(p, names)
		return err
	}); err != nil {
		return err
	}
	u.Notef("%s %s project %s.", strings.Join(names, ", "), did, tenancy.ProjectRef(p))
	return nil
}

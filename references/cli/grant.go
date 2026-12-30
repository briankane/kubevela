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
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// grantee is who something is granted to: a Tenant, for all its projects, or one project.
type grantee struct {
	tenant, project string // as --tenant and --project give them
	// namespace is where what may be granted is asked about.
	namespace string
	// name is the project's own, in tenant.
	name string
}

func (g *grantee) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&g.tenant, "tenant", "", "The Tenant, for every project in it and below.")
	cmd.Flags().StringVar(&g.project, "project", "", "One project, as <tenant>/<project>, for what it gets on top.")
}

func (g *grantee) String() string {
	if g.name != "" {
		return "project " + g.tenant + "/" + g.name
	}
	return "Tenant " + g.tenant
}

func (g *grantee) resolve(ctx context.Context, c client.Client) error {
	if (g.tenant == "") == (g.project == "") {
		return ui.Usagef("give --tenant <tenant> or --project <tenant>/<project>")
	}
	if g.project == "" {
		g.namespace = tenancy.TenantNamespace(g.tenant)
		return nil
	}
	p, err := findProject(ctx, c, g.project)
	if err == nil {
		g.tenant, g.name, g.namespace = tenancy.ProjectTenant(p), p.Name, tenancy.ProjectNamespace(p)
		return nil
	}
	// Somebody who may not read it there still knows it, where it is theirs.
	if m, e := belongTo(ctx, c, "projects", ""); e == nil {
		for _, x := range m.Projects {
			if x.Tenant+"/"+x.Name == g.project || x.Namespace == g.project {
				g.tenant, g.name, g.namespace = x.Tenant, x.Name, x.Namespace
				return nil
			}
		}
	}
	return err
}

// needs are what changing it takes. What a project is granted is its Tenant's admins' to say.
func (g *grantee) needs(limit bool, parent string) []assume.Need {
	switch {
	case limit:
		return []assume.Need{onTenant("get", g.tenant), onTenant("update", parent), onTenant("update", g.tenant)}
	case g.name != "":
		return []assume.Need{onTenant("update", g.tenant), on("update", projects, tenancy.TenantNamespace(g.tenant), g.name)}
	}
	return []assume.Need{onTenant("get", g.tenant), onTenant("update", g.tenant)}
}

// grantOptions asks the hub what may be granted in ns, and what to write for spec.
func grantOptions(ctx context.Context, c client.Client, ns string, spec views.GrantOptionsSpec) (*views.GrantOptionsStatus, error) {
	s, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&spec)
	if err != nil {
		return nil, err
	}
	u := &unstructured.Unstructured{Object: map[string]interface{}{"spec": s}}
	u.SetGroupVersionKind(views.SchemeGroupVersion.WithKind("GrantOptions"))
	u.SetNamespace(ns)
	switch err := c.Create(ctx, u); {
	case meta.IsNoMatchError(err), apierrors.IsNotFound(err), apierrors.IsServiceUnavailable(err):
		return nil, errors.New("this hub does not say what may be granted: it needs KubeVela's core API server, of this version or later")
	case err != nil:
		return nil, err
	}
	got := &views.GrantOptions{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, got); err != nil {
		return nil, err
	}
	return &got.Status, nil
}

var errMoved = errors.New("somebody else is changing this too: try again")

// write asks what spec makes of what is granted and writes it, as c, starting again where somebody else got there first. It
// reports whether there was anything to change.
func (g *grantee) write(ctx context.Context, c client.Client, spec views.GrantOptionsSpec) (bool, error) {
	for range 10 {
		st, err := grantOptions(ctx, c, g.namespace, spec)
		if err != nil {
			return false, err
		}
		if sameLists(st.Now, st.Next) {
			return false, nil
		}
		var obj client.Object
		var now views.GrantLists
		if g.name != "" {
			p := &v1alpha1.Project{}
			if err := c.Get(ctx, client.ObjectKey{Namespace: tenancy.TenantNamespace(g.tenant), Name: g.name}, p); err != nil {
				return false, err
			}
			now = views.GrantLists{Grants: p.Spec.Grants, Operations: p.Spec.Operations, ClusterScopedRules: p.Spec.ClusterScopedRules, PlatformNamespaceRules: p.Spec.PlatformNamespaceRules}
			p.Spec.Grants, p.Spec.Operations = st.Next.Grants, st.Next.Operations
			p.Spec.ClusterScopedRules, p.Spec.PlatformNamespaceRules = st.Next.ClusterScopedRules, st.Next.PlatformNamespaceRules
			obj = p
		} else {
			t, err := readTenant(ctx, c, g.tenant)
			if err != nil {
				return false, err
			}
			if spec.Limit {
				now, t.Spec.Ceiling = views.GrantLists{Ceiling: t.Spec.Ceiling}, st.Next.Ceiling
			} else {
				now = views.GrantLists{Grants: t.Spec.Grants, Operations: t.Spec.Operations, ClusterScopedRules: t.Spec.ClusterScopedRules, PlatformNamespaceRules: t.Spec.PlatformNamespaceRules}
				t.Spec.Grants, t.Spec.Operations = st.Next.Grants, st.Next.Operations
				t.Spec.ClusterScopedRules, t.Spec.PlatformNamespaceRules = st.Next.ClusterScopedRules, st.Next.PlatformNamespaceRules
			}
			obj = t
		}
		// The hub answered from what it had read, which may be a moment behind what is there.
		if sameLists(now, st.Now) {
			err := c.Update(ctx, obj)
			if err == nil {
				return true, nil
			}
			if !apierrors.IsConflict(err) {
				return false, err
			}
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
	return false, errMoved
}

func sameLists(a, b views.GrantLists) bool {
	return slices.Equal(a.Grants, b.Grants) && slices.Equal(a.Operations, b.Operations) && slices.Equal(a.Ceiling, b.Ceiling) &&
		slices.Equal(a.ClusterScopedRules, b.ClusterScopedRules) && slices.Equal(a.PlatformNamespaceRules, b.PlatformNamespaceRules)
}

func newAccessGrantCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	return grantCommand(f, streams, "grant", "Let every project in a Tenant, or one project, use something.",
		"  vela access grant component/aws-rds --project payments/api\n"+
			"  vela access grant module/aws trait/scaler --tenant payments\n"+
			"  vela access grant package/vela/http:read operation/restart --tenant payments\n"+
			"  vela access grant cluster-rule/team-crds --tenant payments    # a rule the Platform offers it",
		func(things []string) views.GrantOptionsSpec { return views.GrantOptionsSpec{Add: things} }, "granted to", "is granted already")
}

func newAccessRevokeCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	return grantCommand(f, streams, "revoke", "Take back what was granted to a Tenant or a project.",
		"  vela access revoke trait/scaler --tenant payments",
		func(things []string) views.GrantOptionsSpec { return views.GrantOptionsSpec{Remove: things} }, "revoked from", "is not granted")
}

func grantCommand(f velacmd.Factory, streams util.IOStreams, verb, short, example string, spec func([]string) views.GrantOptionsSpec, did, nothing string) *cobra.Command {
	g, who := &grantee{}, &acting{}
	cmd := &cobra.Command{
		Use: verb + " <thing>...", Args: cobra.MinimumNArgs(1), Short: short, Example: example,
		Long: short + " vela access grantable shows what there is, and what each is called.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			if err := g.resolve(ctx, f.Client()); err != nil {
				return err
			}
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, g.needs(false, "")...)
			if err != nil {
				return err
			}
			changed, err := g.write(ctx, f.Client(), spec(args))
			if err != nil {
				return err
			}
			if !changed {
				u.Notef("There is nothing to change: %s %s.", strings.Join(args, ", "), nothing)
				return nil
			}
			u.Notef("%s %s %s.", strings.Join(args, ", "), did, g)
			if verb == "revoke" {
				stillFrom(ctx, u, f.Client(), g, args)
			}
			return nil
		},
	}
	g.addFlags(cmd)
	who.addFlags(cmd)
	return cmd
}

// stillFrom says which of things g still has from above. Not knowing is no failure of what was asked.
func stillFrom(ctx context.Context, u *ui.UI, c client.Client, g *grantee, things []string) {
	st, err := grantOptions(ctx, c, g.namespace, views.GrantOptionsSpec{})
	if err != nil {
		return
	}
	for _, o := range st.Options {
		if len(o.From) > 0 && (slices.Contains(things, o.Name) || slices.Contains(things, o.Role)) {
			u.Notef("It still has %s, from %s.", o.Name, strings.Join(o.From, ", "))
		}
	}
}

func newAccessGrantableCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	var granted, limit bool
	g, who := &grantee{}, &acting{}
	cmd := &cobra.Command{
		Use: "grantable [<text>]", Args: cobra.MaximumNArgs(1),
		Short: "Show what may be granted to a Tenant or a project, what is, and what comes from above.",
		Example: "  vela access grantable --tenant payments\n" +
			"  vela access grantable aws --project payments/api    # only what has aws in its name\n" +
			"  vela access grantable --tenant payments --granted",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u, c := cmd.Context(), NewUI(streams), f.Client()
			if err := g.resolve(ctx, c); err != nil {
				return err
			}
			if limit && g.name != "" {
				return ui.Usagef("a limit is a Tenant's: give --tenant")
			}
			spec := views.GrantOptionsSpec{Limit: limit}
			st, err := grantOptions(ctx, c, g.namespace, spec)
			if apierrors.IsForbidden(err) {
				// Whoever belongs there is told; anybody else takes a role that may change it.
				parent := ""
				if limit {
					if parent, err = parentOf(ctx, c, g.tenant); err != nil {
						return err
					}
				}
				var as velacmd.Factory
				if as, _, err = who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, g.needs(limit, parent)...); err != nil {
					return err
				}
				st, err = grantOptions(ctx, as.Client(), g.namespace, spec)
			}
			if err != nil {
				return err
			}
			if limit && !st.Limited {
				u.Notef("Tenant %s has no limit: it may be given all of these.", g.tenant)
			}
			shown := []views.GrantOption{}
			table := ui.Table{Columns: []string{"NAME", "GRANTED", "NOTE"}, Empty: "There is nothing to show."}
			for _, o := range st.Options {
				if len(args) > 0 && !strings.Contains(o.Name, args[0]) || granted && !o.Granted && len(o.From) == 0 {
					continue
				}
				shown = append(shown, o)
				var from []string
				if o.Granted {
					from = append(from, "here")
				}
				for _, x := range o.From {
					from = append(from, "from "+x)
				}
				note := cmp.Or(o.Deprecated, o.Title)
				if note == "true" {
					note = "deprecated"
				} else if o.Deprecated != "" {
					note = "deprecated: " + note
				}
				table.Rows = append(table.Rows, []string{o.Name, strings.Join(from, ", "), note})
			}
			return u.Print(format, shown, table)
		},
	}
	g.addFlags(cmd)
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	cmd.Flags().BoolVar(&granted, "granted", false, "Only what it has now.")
	cmd.Flags().BoolVar(&limit, "limit", false, "The Tenant's limit instead: the most it may be given.")
	return cmd
}

// parentOf is the Tenant above one, for whoever may know it.
func parentOf(ctx context.Context, c client.Client, tenant string) (string, error) {
	t := &v1alpha1.Tenant{}
	err := c.Get(ctx, client.ObjectKey{Name: tenant}, t)
	switch {
	case err == nil:
		return t.Spec.Parent, nil
	case !apierrors.IsForbidden(err):
		return "", fmt.Errorf("there is no Tenant %s", tenant)
	}
	if m, err := belongTo(ctx, c, "Tenants", ""); err == nil {
		for _, x := range m.Tenants {
			if x.Name == tenant {
				return x.Parent, nil
			}
		}
	}
	return "", nil
}

func newTenantLimitCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "limit", Short: "Set the most a Tenant, and those below it, may be given. The admins of the Tenant above set it, or a hub admin."}
	change := func(verb, short string, args cobra.PositionalArgs) *cobra.Command {
		who := &acting{}
		c := &cobra.Command{Use: verb + " <tenant> <thing>...", Short: short, Args: args,
			RunE: func(cmd *cobra.Command, args []string) error {
				ctx, u, g := cmd.Context(), NewUI(streams), &grantee{tenant: args[0]}
				if err := g.resolve(ctx, f.Client()); err != nil {
					return err
				}
				parent, err := parentOf(ctx, f.Client(), g.tenant)
				if err != nil {
					return err
				}
				f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, g.needs(true, parent)...)
				if err != nil {
					return err
				}
				t, err := readTenant(ctx, f.Client(), g.tenant)
				if err != nil {
					return err
				}
				if verb == "clear" {
					if len(t.Spec.Ceiling) == 0 {
						u.Notef("There is nothing to change: Tenant %s has no limit.", t.Name)
						return nil
					}
					if err := u.Confirm(ctx, "Take away Tenant "+t.Name+"'s limit?", "It may then be given anything the Tenants above it may."); err != nil {
						return err
					}
					if err := changeTenant(ctx, f.Client(), t, func(t *v1alpha1.Tenant) error { t.Spec.Ceiling = nil; return nil }); err != nil {
						return err
					}
					u.Notef("Tenant %s has no limit of its own.", t.Name)
					return nil
				}
				spec := views.GrantOptionsSpec{Limit: true, Add: args[1:]}
				if verb == "remove" {
					spec.Add, spec.Remove = nil, args[1:]
				} else if len(t.Spec.Ceiling) == 0 {
					if err := u.Confirm(ctx, "Limit Tenant "+t.Name+" to "+strings.Join(args[1:], ", ")+"?", "It has no limit now. Its projects, and those of the Tenants below it, lose anything else they use."); err != nil {
						return err
					}
				}
				changed, err := g.write(ctx, f.Client(), spec)
				if err != nil {
					return err
				}
				if !changed {
					u.Notef("There is nothing to change: that is in Tenant %s's limit already.", t.Name)
					return nil
				}
				u.Notef("Tenant %s's limit is changed. vela access grantable --tenant %s --limit --granted shows it.", t.Name, t.Name)
				return nil
			}}
		who.addFlags(c)
		return c
	}
	clearing := change("clear", "Take a Tenant's limit away.", cobra.ExactArgs(1))
	clearing.Use = "clear <tenant>"
	cmd.AddCommand(change("add", "Let a Tenant be given something more. The first makes the limit.", cobra.MinimumNArgs(2)),
		change("remove", "Take something out of a Tenant's limit.", cobra.MinimumNArgs(2)), clearing)
	return cmd
}

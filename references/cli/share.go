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
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// connected is whom a Tenant may share with.
type connected struct {
	tenant string
	to     []tenancy.Reach
	// known is false where neither the hub nor what the caller may read says.
	known bool
}

// connectionsOf asks the hub, as one of the Tenant's people, and otherwise reads them as a hub admin may.
func connectionsOf(ctx context.Context, c client.Client, tenant string) connected {
	out := connected{tenant: tenant}
	if m, err := belongTo(ctx, c, "Tenants", ""); err == nil {
		for _, t := range m.Tenants {
			if t.Name != tenant || len(t.Roles)+len(t.Assumes) == 0 {
				continue
			}
			out.known = true
			for _, x := range t.Connections {
				if x.To == "" {
					continue
				}
				r := tenancy.Reach{Tenant: x.To, Connection: accessrules.Connection{Configs: x.Configs, ConfigMaps: x.ConfigMaps, Secrets: x.Secrets}}
				for _, rule := range x.Rules {
					r.Connection.Rules = append(r.Connection.Rules, accessrules.ConnectionRule{Kinds: rule.Kinds, Verbs: rule.Verbs})
				}
				out.to = append(out.to, r)
			}
			return out
		}
	}
	var list v1alpha1.TenantList
	if err := c.List(ctx, &list); err != nil {
		return out
	}
	conns, _, err := tenancy.PlatformConfigs(ctx, c)
	if err != nil {
		return out
	}
	by := map[string]*v1alpha1.Tenant{}
	for i := range list.Items {
		by[list.Items[i].Name] = &list.Items[i]
	}
	out.to, out.known = tenancy.SharesWith(by, conns, tenant), true
	return out
}

// problem is why thing would not reach who, or empty.
func (c connected) problem(who string, thing tenancy.Thing, verbs []string) string {
	to, _, _ := strings.Cut(who, "/")
	if !c.known {
		return ""
	}
	if to == c.tenant {
		return "it is in the same Tenant, whose projects reach each other by spec.reads and spec.uses"
	}
	i := slices.IndexFunc(c.to, func(r tenancy.Reach) bool { return r.Tenant == to })
	switch {
	case i < 0:
		return fmt.Sprintf("Tenant %s has no connection to %s: a hub admin makes one", c.tenant, to)
	case !tenancy.Opens(c.to[i].Connection, thing.Kind, verbs):
		return fmt.Sprintf("its connection to %s opens %s only", to, opened(c.to[i].Connection))
	}
	return ""
}

// opened is what a connection opens, in words.
func opened(c accessrules.Connection) string {
	var out []string
	for _, k := range []struct {
		open bool
		what string
	}{{c.Configs, "Configs"}, {c.ConfigMaps, "ConfigMaps"}, {c.Secrets, "Secrets"}} {
		if k.open {
			out = append(out, k.what)
		}
	}
	for _, r := range c.Rules {
		out = append(out, strings.Join(r.Kinds, ", ")+" ("+strings.Join(r.Verbs, ", ")+")")
	}
	if len(out) == 0 {
		return "nothing"
	}
	return strings.Join(out, ", ")
}

func newAccessShareCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var verbs []string
	cmd := shareCommand(f, streams, "share", "Let projects of another Tenant read a Config, a ConfigMap or a Secret.",
		"  vela access share config/registry secret/api-key --project payments/api --with retail/shop\n"+
			"  vela access share 'configmap/rates-*' --tenant payments --with retail    # every project in retail and below\n"+
			"  vela access share Deployment.v1.apps/web --verb get,patch --project payments/api --with retail/shop",
		func(ctx context.Context, c client.Client, g *grantee, with []string, things []tenancy.Thing) error {
			conns := connectionsOf(ctx, c, g.tenant)
			for _, w := range with {
				for _, t := range things {
					if why := conns.problem(w, t, verbs); why != "" {
						return fmt.Errorf("%s would not reach %s: %s", t, w, why)
					}
				}
			}
			return nil
		},
		func(rules []v1alpha1.SharingRule, with []string, things []tenancy.Thing) ([]v1alpha1.SharingRule, error) {
			return tenancy.Share(rules, with, things, verbs), nil
		}, "shared with")
	cmd.Flags().StringSliceVar(&verbs, "verb", []string{"get"}, "What they may do with an object of another kind, given as Kind.version.group/name. Configs, ConfigMaps and Secrets are only ever read.")
	return cmd
}

func newAccessUnshareCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	return shareCommand(f, streams, "unshare", "Stop sharing something with a project or a Tenant. Others it is shared with keep it.",
		"  vela access unshare secret/api-key --project payments/api --with retail/shop",
		func(context.Context, client.Client, *grantee, []string, []tenancy.Thing) error { return nil }, tenancy.Unshare, "no longer shared with")
}

func shareCommand(f velacmd.Factory, streams util.IOStreams, verb, short, example string, check func(context.Context, client.Client, *grantee, []string, []tenancy.Thing) error,
	change func([]v1alpha1.SharingRule, []string, []tenancy.Thing) ([]v1alpha1.SharingRule, error), did string) *cobra.Command {
	var with []string
	g, who := &grantee{}, &acting{}
	cmd := &cobra.Command{
		Use: verb + " <kind>/<name>...", Args: cobra.MinimumNArgs(1), Short: short, Example: example,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			var things []tenancy.Thing
			for _, a := range args {
				t, err := tenancy.ParseThing(a)
				if err != nil {
					return ui.Usagef("%w", err)
				}
				things = append(things, t)
			}
			if len(with) == 0 {
				return ui.Usagef("say who with: --with <tenant>, or --with <tenant>/<project>")
			}
			for _, w := range with {
				if t, p, ok := strings.Cut(w, "/"); t == "" || ok && (p == "" || strings.Contains(p, "/")) {
					return ui.Usagef("--with is <tenant> or <tenant>/<project>, not %q", w)
				}
			}
			if err := g.resolve(ctx, f.Client()); err != nil {
				return err
			}
			if err := check(ctx, f.Client(), g, with, things); err != nil {
				return err
			}
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, g.needs(false, "")...)
			if err != nil {
				return err
			}
			if err := g.reshare(ctx, f.Client(), func(rules []v1alpha1.SharingRule) ([]v1alpha1.SharingRule, error) { return change(rules, with, things) }); err != nil {
				return err
			}
			names := make([]string, 0, len(things))
			for _, t := range things {
				names = append(names, t.String())
			}
			u.Notef("%s of %s: %s %s.", strings.Join(names, ", "), g, did, strings.Join(with, ", "))
			return nil
		},
	}
	g.addFlags(cmd)
	who.addFlags(cmd)
	cmd.Flags().StringSliceVar(&with, "with", nil, "Whom: a Tenant, for every project in it and below, or one project as <tenant>/<project>; repeat for more.")
	return cmd
}

// reshare writes change to what g shares, as it is now.
func (g *grantee) reshare(ctx context.Context, c client.Client, change func([]v1alpha1.SharingRule) ([]v1alpha1.SharingRule, error)) error {
	if g.name == "" {
		t, err := readTenant(ctx, c, g.tenant)
		if err != nil {
			return err
		}
		return changeTenant(ctx, c, t, func(t *v1alpha1.Tenant) (err error) {
			t.Spec.SharingRules, err = change(t.Spec.SharingRules)
			return err
		})
	}
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		p := &v1alpha1.Project{}
		if err := c.Get(ctx, client.ObjectKey{Namespace: tenancy.TenantNamespace(g.tenant), Name: g.name}, p); err != nil {
			return err
		}
		var err error
		if p.Spec.SharingRules, err = change(p.Spec.SharingRules); err != nil {
			return err
		}
		return c.Update(ctx, p)
	})
}

// shareView is one thing shared with one Tenant or project.
type shareView struct {
	// Project shares it, or with none, the Tenant itself.
	Project string   `json:"project,omitempty"`
	Thing   string   `json:"thing"`
	Verbs   []string `json:"verbs,omitempty"`
	With    string   `json:"with"`
	// Problem is why it reaches nobody.
	Problem string `json:"problem,omitempty"`
}

type sharedView struct {
	Tenant string      `json:"tenant"`
	Shared []shareView `json:"shared"`
	// MayShareWith are the Tenants a connection lets it share with, and what each opens.
	MayShareWith map[string]string `json:"mayShareWith,omitempty"`
}

func newAccessSharedCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	g, who := &grantee{}, &acting{}
	cmd := &cobra.Command{
		Use: "shared", Args: cobra.NoArgs,
		Short:   "Show what a Tenant and its projects, or one project, share with other Tenants, and whom they may share with.",
		Example: "  vela access shared --tenant payments",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u, person := cmd.Context(), NewUI(streams), f.Client()
			if err := g.resolve(ctx, person); err != nil {
				return err
			}
			home := tenancy.TenantNamespace(g.tenant)
			needs := []assume.Need{onTenant("get", g.tenant), on("list", projects, home, "")}
			if g.name != "" {
				needs = []assume.Need{on("get", projects, home, g.name)}
			}
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, needs...)
			if err != nil {
				return err
			}
			conns := connectionsOf(ctx, person, g.tenant)
			out, table := sharedView{Tenant: g.tenant, Shared: []shareView{}}, ui.Table{Columns: []string{"SHARED BY", "THING", "WITH", "NOTE"}, Empty: "Nothing is shared by " + g.String() + "."}
			add := func(project string, rules []v1alpha1.SharingRule) {
				by := "Tenant " + g.tenant
				if project != "" {
					by = g.tenant + "/" + project
				}
				for _, r := range rules {
					for _, w := range tenancy.Targets(r.With) {
						for _, t := range tenancy.Things(r) {
							v := shareView{Project: project, Thing: t.String(), With: w}
							for _, o := range r.Objects {
								if o.Kind == t.Kind && slices.Contains(o.Names, t.Name) {
									v.Verbs = o.Verbs
								}
							}
							note := strings.Join(v.Verbs, ", ")
							if v.Problem = conns.problem(w, t, v.Verbs); v.Problem != "" {
								note = "does not reach them: " + v.Problem
							}
							out.Shared = append(out.Shared, v)
							table.Rows = append(table.Rows, []string{by, v.Thing, w, note})
						}
					}
				}
			}
			if g.name != "" {
				p := &v1alpha1.Project{}
				if err := f.Client().Get(ctx, client.ObjectKey{Namespace: home, Name: g.name}, p); err != nil {
					return err
				}
				add(p.Name, p.Spec.SharingRules)
			} else {
				t, err := readTenant(ctx, f.Client(), g.tenant)
				if err != nil {
					return err
				}
				add("", t.Spec.SharingRules)
				var list v1alpha1.ProjectList
				if err := f.Client().List(ctx, &list, client.InNamespace(home)); err != nil {
					return err
				}
				for i := range list.Items {
					add(list.Items[i].Name, list.Items[i].Spec.SharingRules)
				}
			}
			for _, r := range conns.to {
				if out.MayShareWith == nil {
					out.MayShareWith = map[string]string{}
				}
				out.MayShareWith[r.Tenant] = opened(r.Connection)
			}
			if err := u.Print(format, out, table); err != nil {
				return err
			}
			switch {
			case !conns.known:
				u.Notef("You may not see whom Tenant %s is connected to.", g.tenant)
			case len(conns.to) == 0:
				u.Notef("Tenant %s has no connection to share through: a hub admin makes one.", g.tenant)
			}
			for _, r := range conns.to {
				u.Notef("It may share with %s: %s.", r.Tenant, opened(r.Connection))
			}
			return nil
		},
	}
	g.addFlags(cmd)
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	return cmd
}

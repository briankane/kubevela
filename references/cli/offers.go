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

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/grants"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

var ruleConfigs = configv1alpha1.SchemeGroupVersion.WithResource("configs")

// offerView is one of the Platform's rules, and who it is offered to.
type offerView struct {
	Name     string   `json:"name"`
	Title    string   `json:"title,omitempty"`
	Tenants  []string `json:"tenants"`
	Projects []string `json:"projects"`
	Config   string   `json:"config"`
}

func newAccessOffersCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "offers", Args: cobra.NoArgs,
		Short: "Show the Platform's rules, and the Tenants and projects each is offered to. A hub admin's.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, on("list", ruleConfigs, tenancy.PlatformTenant(), ""))
			if err != nil {
				return err
			}
			list, err := grants.Offers(ctx, f.Client())
			if err != nil {
				return err
			}
			all, table := []offerView{}, ui.Table{Columns: []string{"RULE", "TITLE", "OFFERED TO", "CONFIG"}, Empty: "The Platform has no rules for Tenants."}
			for _, o := range list {
				all = append(all, offerView{Name: o.Name, Title: o.Title, Tenants: append([]string{}, o.Tenants...), Projects: append([]string{}, o.Projects...), Config: o.Config})
				to := strings.Join(slices.Concat(o.Tenants, o.Projects), ", ")
				if to == "" {
					to = "nobody"
				}
				table.Rows = append(table.Rows, []string{o.Name, o.Title, to, o.Config})
			}
			return u.Print(format, all, table)
		},
	}
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	return cmd
}

func newAccessOfferCommand(f velacmd.Factory, streams util.IOStreams, verb string) *cobra.Command {
	var tenantNames, projectNames []string
	var config string
	who := &acting{}
	offering := verb == "offer"
	short := "Offer one of the Platform's rules to a Tenant, whose admins may then take it up, or give it to one project. A hub admin's."
	if !offering {
		short = "Stop offering one of the Platform's rules to a Tenant or a project, which lose what it opened. A hub admin's."
	}
	cmd := &cobra.Command{
		Use: verb + " <rule>", Args: cobra.ExactArgs(1), Short: short,
		Example: "  vela access " + verb + " namespace-rule/shared-settings --tenant payments\n" +
			"  vela access " + verb + " cluster-rule/nodes --project payments/api",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			if !grants.IsRule(args[0]) {
				return ui.Usagef("%q is not %s<name> or %s<name>: vela access offers lists them", args[0], grants.RuleCluster, grants.RuleNamespace)
			}
			if len(tenantNames)+len(projectNames) == 0 {
				return ui.Usagef("give --tenant <tenant> or --project <tenant>/<project>")
			}
			ns := tenancy.PlatformTenant()
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, on("list", ruleConfigs, ns, ""), on("update", ruleConfigs, ns, config))
			if err != nil {
				return err
			}
			c := f.Client()
			if offering {
				if err := areThere(ctx, c, tenantNames, projectNames); err != nil {
					return err
				}
			}
			at, err := offerIn(ctx, c, args[0], config)
			if err != nil {
				return err
			}
			change := grants.OfferChange{AddTenants: tenantNames, AddProjects: projectNames}
			if !offering {
				change = grants.OfferChange{RemoveTenants: tenantNames, RemoveProjects: projectNames}
			}
			if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
				cfg := &configv1alpha1.Config{}
				if err := c.Get(ctx, client.ObjectKey{Namespace: ns, Name: at}, cfg); err != nil {
					return err
				}
				if err := grants.ChangeOffer(cfg, args[0], change); err != nil {
					return err
				}
				return c.Update(ctx, cfg)
			}); err != nil {
				return err
			}
			if !offering {
				u.Notef("%s is no longer offered to %s.", args[0], strings.Join(slices.Concat(tenantNames, projectNames), ", "))
				return nil
			}
			for _, t := range tenantNames {
				u.Notef("%s is offered to Tenant %s. Its admins take it up with vela access grant %s --tenant %s.", args[0], t, args[0], t)
			}
			for _, p := range projectNames {
				u.Notef("Project %s has %s.", p, args[0])
			}
			return nil
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringSliceVar(&tenantNames, "tenant", nil, "The Tenant, and those below it; repeat for more.")
	cmd.Flags().StringSliceVar(&projectNames, "project", nil, "One project, <tenant>/<project>; repeat for more.")
	cmd.Flags().StringVar(&config, "config", "", "The Config holding the rule, where two have one of its name.")
	return cmd
}

// areThere says which of the Tenants and projects named is not there.
func areThere(ctx context.Context, c client.Client, tenantNames, projectNames []string) error {
	for _, t := range tenantNames {
		if _, err := readTenant(ctx, c, t); err != nil {
			return err
		}
	}
	for _, p := range projectNames {
		tenant, name, ok := strings.Cut(p, "/")
		if !ok || tenant == "" || name == "" {
			return ui.Usagef("--project %s is not <tenant>/<project>", p)
		}
		if err := c.Get(ctx, client.ObjectKey{Namespace: tenancy.TenantNamespace(tenant), Name: name}, &v1alpha1.Project{}); err != nil {
			if client.IgnoreNotFound(err) == nil {
				return fmt.Errorf("there is no project %s", p)
			}
			return err
		}
	}
	return nil
}

// offerIn is the Config holding rule.
func offerIn(ctx context.Context, c client.Client, rule, config string) (string, error) {
	list, err := grants.Offers(ctx, c)
	if err != nil {
		return "", err
	}
	var in []string
	for _, o := range list {
		if o.Name == rule && (config == "" || o.Config == config) {
			in = append(in, o.Config)
		}
	}
	switch len(in) {
	case 0:
		return "", fmt.Errorf("there is no %s: vela access offers lists the Platform's rules", rule)
	case 1:
		return in[0], nil
	}
	return "", ui.Usagef("more than one Config has %s: give --config, one of %s", rule, strings.Join(in, ", "))
}

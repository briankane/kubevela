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
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// Who may approve a session, besides the people named.
const (
	approveProjectAdmins = "project-admins"
	approveRoleHolders   = "role-holders"
	approveAdminsAbove   = "admins-above"
)

// readingTenant is a Tenant somebody may see, with those above it that they may see too, the top one first. unread is the
// first above that they may not.
func readingTenant(cmd *cobra.Command, args []string, u *ui.UI, who *acting, f velacmd.Factory, usage string) (chain []*v1alpha1.Tenant, unread string, err error) {
	t, f, err := editingTenant(cmd, args, u, who, f, usage, "get", false)
	if err != nil {
		return nil, "", err
	}
	return seenChain(cmd.Context(), f.Client(), t)
}

func seenChain(ctx context.Context, c client.Client, t *v1alpha1.Tenant) (chain []*v1alpha1.Tenant, unread string, err error) {
	chain = []*v1alpha1.Tenant{t}
	for name := t.Spec.Parent; name != "" && len(chain) < 32; {
		above := &v1alpha1.Tenant{}
		switch err := c.Get(ctx, client.ObjectKey{Name: name}, above); {
		case apierrors.IsForbidden(err):
			slices.Reverse(chain)
			return chain, name, nil
		case err != nil:
			return nil, "", fmt.Errorf("reading Tenant %s, above %s: %w", name, t.Name, err)
		}
		chain, name = append(chain, above), above.Spec.Parent
	}
	slices.Reverse(chain)
	return chain, "", nil
}

func newTenantSessionsCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "sessions", Short: "Show and set what a session in a role is held to in a Tenant's projects."}
	cmd.AddCommand(newTenantSessionsShowCommand(f, streams), newTenantSessionsSetCommand(f, streams))
	return cmd
}

type sessionRulesView struct {
	Role          string             `json:"role"`
	Longest       string             `json:"longest"`
	RequireReason bool               `json:"requireReason"`
	Limits        []sessionLimitView `json:"limits,omitempty"`
	Approvals     int                `json:"approvals,omitempty"`
	Approvers     []string           `json:"approvers,omitempty"`
	ApprovalLapse string             `json:"approvalLapses,omitempty"`
}

type sessionLimitView struct {
	Count int    `json:"count"`
	Per   string `json:"per"`
	Scope string `json:"scope"`
}

// limitScopes are the ways a limit counts, as they are given after the time.
var limitScopes = map[string]accessv1alpha1.LimitScope{"": accessv1alpha1.LimitPersonAndRole, "person": accessv1alpha1.LimitPerson, "role": accessv1alpha1.LimitRole}

func viewSessionRules(role v1alpha1.ProjectRole, r v1alpha1.SessionLimits) sessionRulesView {
	v := sessionRulesView{Role: string(role), Longest: short(r.MaxDuration.Duration), RequireReason: r.RequireReason}
	for _, l := range r.Limits {
		v.Limits = append(v.Limits, sessionLimitView{Count: l.Count, Per: short(l.Per.Duration), Scope: l.Scope})
	}
	if a := r.Approval; a != nil {
		v.Approvals, v.ApprovalLapse = max(a.Count, 1), short(a.ExpiresAfter.Duration)
		if a.Approvers.ProjectAdmins {
			v.Approvers = append(v.Approvers, map[bool]string{true: approveAdminsAbove, false: approveProjectAdmins}[role == tenancy.RoleTenantAdminName])
		}
		if a.Approvers.RoleHolders {
			v.Approvers = append(v.Approvers, approveRoleHolders)
		}
		for _, s := range a.Approvers.Subjects {
			v.Approvers = append(v.Approvers, tenancy.SubjectRef(s))
		}
	}
	return v
}

func (v sessionRulesView) row() []string {
	limits := make([]string, 0, len(v.Limits))
	for _, l := range v.Limits {
		limits = append(limits, fmt.Sprintf("%d in %s %s", l.Count, l.Per, map[string]string{string(accessv1alpha1.LimitPerson): "each, across roles",
			string(accessv1alpha1.LimitRole): "for everyone", string(accessv1alpha1.LimitPersonAndRole): "each"}[l.Scope]))
	}
	reason, approval := "", ""
	if v.RequireReason {
		reason = "required"
	}
	if v.Approvals > 0 {
		approval = fmt.Sprintf("%d of %s", v.Approvals, strings.Join(v.Approvers, ", "))
	}
	return []string{v.Role, v.Longest, reason, strings.Join(limits, ", "), approval}
}

func newTenantSessionsShowCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "show [<tenant>]", Args: cobra.MaximumNArgs(1),
		Short: "Show what a session in each role is held to, by the Tenant and those above it together.",
		RunE: func(cmd *cobra.Command, args []string) error {
			u := NewUI(streams)
			chain, unread, err := readingTenant(cmd, args, u, who, f, "vela tenant sessions show <tenant>")
			if err != nil {
				return err
			}
			all, table := []sessionRulesView{}, ui.Table{Columns: []string{"ROLE", "LONGEST", "REASON", "AT MOST", "APPROVAL"}}
			for _, role := range tenancy.SessionRoles {
				v := viewSessionRules(role, tenancy.SessionRules(chain, role))
				all, table.Rows = append(all, v), append(table.Rows, v.row())
			}
			if unread != "" {
				u.Notef("Tenant %s, above it, may ask for more: you may not see its rules.", unread)
			}
			return u.Print(format, all, table)
		},
	}
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	return cmd
}

// sessionRuleFlags are the rules as given; one not given stays as it is.
type sessionRuleFlags struct {
	longest, lapses   time.Duration
	reason, clear     bool
	atMost, approvers []string
	approvals         int
}

func parseSessionLimit(v string) (v1alpha1.SessionLimit, error) {
	bad := ui.Usagef("--at-most %s is not a number of sessions in a time, such as 3/24h, 3/24h/person or 3/24h/role", v)
	parts := strings.SplitN(v, "/", 3)
	if len(parts) < 2 {
		return v1alpha1.SessionLimit{}, bad
	}
	count, err := strconv.Atoi(parts[0])
	if err != nil || count < 1 {
		return v1alpha1.SessionLimit{}, bad
	}
	per, err := time.ParseDuration(parts[1])
	if err != nil || per <= 0 {
		return v1alpha1.SessionLimit{}, bad
	}
	scope := ""
	if len(parts) == 3 {
		if scope = parts[2]; scope == "" {
			return v1alpha1.SessionLimit{}, bad
		}
	}
	s, ok := limitScopes[scope]
	if !ok {
		return v1alpha1.SessionLimit{}, bad
	}
	return v1alpha1.SessionLimit{Count: count, Per: metav1.Duration{Duration: per}, Scope: string(s)}, nil
}

func parseApprovers(role v1alpha1.ProjectRole, given []string) (v1alpha1.SessionApprovers, error) {
	var out v1alpha1.SessionApprovers
	above, wrong := approveProjectAdmins, approveAdminsAbove
	if role == tenancy.RoleTenantAdminName {
		above, wrong = wrong, above
	}
	for _, a := range given {
		switch a {
		case above:
			out.ProjectAdmins = true
		case approveRoleHolders:
			out.RoleHolders = true
		case wrong:
			return out, ui.Usagef("%s do not approve sessions of %s; %s may", wrong, role, above)
		default:
			s, err := tenancy.ParseSubject(a)
			if err != nil {
				return out, ui.Usagef("%w", err)
			}
			out.Subjects = append(out.Subjects, s)
		}
	}
	return out, nil
}

// change is what sets the flags given on a role's rules, checked before anything is asked of the hub.
func (s *sessionRuleFlags) change(role v1alpha1.ProjectRole, set func(string) bool) (func(*v1alpha1.SessionLimits) error, error) {
	if set("longest") && s.longest != 0 && s.longest < tenancy.MinSession {
		return nil, ui.Usagef("--longest is at least 10m, or 0 to not say")
	}
	var limits []v1alpha1.SessionLimit
	if len(s.atMost) != 1 || s.atMost[0] != "none" {
		for _, v := range s.atMost {
			l, err := parseSessionLimit(v)
			if err != nil {
				return nil, err
			}
			limits = append(limits, l)
		}
	}
	noApproval := len(s.approvers) == 1 && s.approvers[0] == "none"
	var by v1alpha1.SessionApprovers
	if !noApproval {
		var err error
		if by, err = parseApprovers(role, s.approvers); err != nil {
			return nil, err
		}
	}
	if set("approvals") && s.approvals < 1 {
		return nil, ui.Usagef("--approvals is 1 or more; --approvers none asks for none")
	}
	if set("approval-lapses") && s.lapses <= 0 {
		return nil, ui.Usagef("--approval-lapses is a time, such as 1h")
	}
	if noApproval && (set("approvals") || set("approval-lapses")) {
		return nil, ui.Usagef("--approvers none asks for no approval, so leave out --approvals and --approval-lapses")
	}
	return func(r *v1alpha1.SessionLimits) error {
		if set("longest") {
			r.MaxDuration.Duration = s.longest
		}
		if set("require-reason") {
			r.RequireReason = s.reason
		}
		if set("at-most") {
			r.Limits = limits
		}
		switch {
		case noApproval:
			r.Approval = nil
			return nil
		case set("approvers"):
			if r.Approval == nil {
				r.Approval = &v1alpha1.SessionApproval{Count: 1, ExpiresAfter: metav1.Duration{Duration: time.Hour}}
			}
			r.Approval.Approvers = by
		}
		if set("approvals") || set("approval-lapses") {
			if r.Approval == nil {
				return ui.Usagef("say who approves too, with --approvers")
			}
			if set("approvals") {
				r.Approval.Count = s.approvals
			}
			if set("approval-lapses") {
				r.Approval.ExpiresAfter.Duration = s.lapses
			}
		}
		return nil
	}, nil
}

func newTenantSessionsSetCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var rules sessionRuleFlags
	who := &acting{}
	cmd := &cobra.Command{
		Use: "set <tenant> <role>", Args: cobra.ExactArgs(2),
		Short: "Set what a session in a role is held to. The admins of the Tenant above set it, or a hub admin.",
		Long: "Set what a session in a role is held to, in a Tenant's projects, or for " + tenancy.RoleTenantAdminName + ", the Tenant's own admins. What is not given stays as it is.\n" +
			"The rules of every Tenant above hold as well, so a Tenant only ever asks for more.",
		Example: "  vela tenant sessions set payments developer --longest 1h --require-reason --at-most 3/24h\n" +
			"  vela tenant sessions set payments admin --approvers project-admins,group:on-call --approvals 2\n" +
			"  vela tenant sessions set payments tenant-admin --approvers admins-above\n" +
			"  vela tenant sessions set payments developer --clear    # leave only what the Tenants above ask",
		RunE: func(cmd *cobra.Command, args []string) error {
			u, role, set := NewUI(streams), v1alpha1.ProjectRole(args[1]), cmd.Flags().Changed
			if !slices.Contains(tenancy.SessionRoles, role) {
				return ui.Usagef("%s is not a role people assume: %s", role, joinRoles(tenancy.SessionRoles))
			}
			given := slices.ContainsFunc([]string{"longest", "require-reason", "at-most", "approvers", "approvals", "approval-lapses"}, set)
			if rules.clear == given {
				return ui.Usagef("give some of --longest, --require-reason, --at-most and --approvers, or --clear")
			}
			change, err := rules.change(role, set)
			if err != nil {
				return err
			}
			t, f, err := editingTenant(cmd, args[:1], u, who, f, "vela tenant sessions set <tenant> <role>", "update", true)
			if err != nil {
				return err
			}
			if err := changeTenant(cmd.Context(), f.Client(), t, func(t *v1alpha1.Tenant) error {
				if rules.clear {
					return tenancy.SetSessions(t, role, nil)
				}
				own := t.Spec.ProjectRoles[role].Sessions
				if role == tenancy.RoleTenantAdminName {
					own = t.Spec.AdminSessions
				}
				if own = own.DeepCopy(); own == nil {
					own = &v1alpha1.SessionLimits{}
				}
				if err := change(own); err != nil {
					return err
				}
				return tenancy.SetSessions(t, role, own)
			}); err != nil {
				return err
			}
			u.Notef("Tenant %s is changed. vela tenant sessions show %s says what each role is held to now.", t.Name, t.Name)
			return nil
		},
	}
	who.addFlags(cmd)
	cmd.Flags().DurationVar(&rules.longest, "longest", 0, "The longest a session lasts, at least 10m; 0 to not say.")
	cmd.Flags().BoolVar(&rules.reason, "require-reason", false, "Whether a session must give a reason.")
	cmd.Flags().StringSliceVar(&rules.atMost, "at-most", nil, "The most sessions in a time, for each person: 3/24h; 3/24h/person counts all their roles, 3/24h/role everyone in this one. Repeat for more, or none.")
	cmd.Flags().StringSliceVar(&rules.approvers, "approvers", nil, "Who approves a session, never their own: project-admins, role-holders, a username or group:<name>; admins-above for tenant-admin; or none.")
	cmd.Flags().IntVar(&rules.approvals, "approvals", 0, "How many different people must approve; 1 when unset.")
	cmd.Flags().DurationVar(&rules.lapses, "approval-lapses", 0, "How long a session waits for approval; 1h when unset.")
	cmd.Flags().BoolVar(&rules.clear, "clear", false, "Take away this Tenant's own rules for the role.")
	return cmd
}

func newTenantDestinationsCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "destinations", Short: "Show and set where a Tenant's projects may be allowed to deploy. The admins of the Tenant above set it, or a hub admin."}
	cmd.AddCommand(newTenantDestinationsShowCommand(f, streams), newTenantDestinationsChangeCommand(f, streams, "add"),
		newTenantDestinationsChangeCommand(f, streams, "remove"), newTenantDestinationsClearCommand(f, streams))
	return cmd
}

type destinationView struct {
	Clusters      []string `json:"clusters,omitempty"`
	ClusterLabels string   `json:"clusterLabels,omitempty"`
	AllClusters   bool     `json:"allClusters,omitempty"`
	Namespaces    []string `json:"namespaces"`
}

func viewDestination(d v1alpha1.DestinationSelector) destinationView {
	v := destinationView{Clusters: d.Clusters, Namespaces: d.Envs}
	if s := d.ClusterSelector; s != nil {
		if v.AllClusters = len(s.MatchLabels) == 0 && len(s.MatchExpressions) == 0; !v.AllClusters {
			v.ClusterLabels = metav1.FormatLabelSelector(s)
		}
	}
	return v
}

func (v destinationView) clusters() string {
	if v.AllClusters {
		return "every cluster"
	}
	out := slices.Clone(v.Clusters)
	if v.ClusterLabels != "" {
		out = append(out, "those with "+v.ClusterLabels)
	}
	return strings.Join(out, ", ")
}

// noneOfItsOwn says where the last Tenant of chain may deploy when it has no destinations itself.
func noneOfItsOwn(chain []*v1alpha1.Tenant, unread string) string {
	t := chain[len(chain)-1]
	if unread == "" && roles.NothingAllowed(chain) {
		return "Tenant " + t.Name + " has no destinations, so its projects have the hub alone."
	}
	above := t.Spec.Parent
	if above == "" {
		return "Tenant " + t.Name + " has every cluster."
	}
	return "Tenant " + t.Name + " has no destinations of its own, so it has what Tenant " + above + " has."
}

func newTenantDestinationsShowCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "show [<tenant>]", Args: cobra.MaximumNArgs(1),
		Short: "Show where a Tenant's projects may be allowed to deploy. The Tenants above it narrow that.",
		RunE: func(cmd *cobra.Command, args []string) error {
			u := NewUI(streams)
			chain, unread, err := readingTenant(cmd, args, u, who, f, "vela tenant destinations show <tenant>")
			if err != nil {
				return err
			}
			all, table := []destinationView{}, ui.Table{Columns: []string{"CLUSTERS", "NAMESPACES"}, Empty: noneOfItsOwn(chain, unread)}
			for _, d := range chain[len(chain)-1].Spec.AllowedDestinations {
				v := viewDestination(d)
				all, table.Rows = append(all, v), append(table.Rows, []string{v.clusters(), strings.Join(v.Namespaces, ", ")})
			}
			return u.Print(format, all, table)
		},
	}
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	return cmd
}

func newTenantDestinationsChangeCommand(f velacmd.Factory, streams util.IOStreams, verb string) *cobra.Command {
	var clusters, namespaces []string
	var labels string
	var every bool
	who := &acting{}
	short, change := "Let a Tenant's projects deploy to more clusters and namespaces, within what the Tenants above may.", tenancy.AllowDestination
	if verb == "remove" {
		short, change = "Take away one of a Tenant's destinations, given as it was added.", tenancy.DisallowDestination
	}
	cmd := &cobra.Command{
		Use: verb + " <tenant>", Args: cobra.ExactArgs(1), Short: short,
		Example: "  vela tenant destinations " + verb + " payments --clusters prod,staging --namespaces 'payments-*'\n" +
			"  vela tenant destinations " + verb + " payments --cluster-labels region=eu --namespaces 'payments-*'",
		RunE: func(cmd *cobra.Command, args []string) error {
			d := v1alpha1.DestinationSelector{Clusters: clusters, Envs: namespaces}
			if every && (len(clusters) > 0 || labels != "") {
				return ui.Usagef("--all-clusters leaves nothing for --clusters or --cluster-labels to add")
			}
			if !every && len(clusters) == 0 && labels == "" {
				return ui.Usagef("give --clusters, --cluster-labels or --all-clusters")
			}
			if len(namespaces) == 0 {
				return ui.Usagef("give --namespaces, such as '%s-*'", args[0])
			}
			if every {
				d.ClusterSelector = &metav1.LabelSelector{}
			}
			if labels != "" {
				s, err := metav1.ParseToLabelSelector(labels)
				if err != nil {
					return ui.Usagef("--cluster-labels: %w", err)
				}
				if !strings.Contains(labels, "=") && !strings.Contains(labels, " ") {
					return ui.Usagef("--cluster-labels %s is not <label>=<value>", labels)
				}
				d.ClusterSelector = s
			}
			return changeDestinations(cmd, args, NewUI(streams), who, f, func(t *v1alpha1.Tenant) error { return change(t, d) })
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringSliceVar(&clusters, "clusters", nil, "The clusters, by name; local is the hub.")
	cmd.Flags().StringVar(&labels, "cluster-labels", "", "The clusters with these labels, now or when they join: region=eu,tier=prod.")
	cmd.Flags().BoolVar(&every, "all-clusters", false, "Every cluster.")
	cmd.Flags().StringSliceVar(&namespaces, "namespaces", nil, "The namespaces there; * stands for the rest of a name.")
	return cmd
}

func newTenantDestinationsClearCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	who := &acting{}
	cmd := &cobra.Command{
		Use: "clear <tenant>", Args: cobra.ExactArgs(1),
		Short: "Take away every destination of a Tenant's own, leaving it what the Tenant above has, or the hub alone.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return changeDestinations(cmd, args, NewUI(streams), who, f, func(t *v1alpha1.Tenant) error { t.Spec.AllowedDestinations = nil; return nil })
		},
	}
	who.addFlags(cmd)
	return cmd
}

func changeDestinations(cmd *cobra.Command, args []string, u *ui.UI, who *acting, f velacmd.Factory, change func(*v1alpha1.Tenant) error) error {
	t, f, err := editingTenant(cmd, args, u, who, f, "", "update", true)
	if err != nil {
		return err
	}
	if err := changeTenant(cmd.Context(), f.Client(), t, change); err != nil {
		return err
	}
	if len(t.Spec.AllowedDestinations) > 0 {
		u.Notef("Tenant %s is changed. vela tenant destinations show %s says where its projects may deploy.", t.Name, t.Name)
		return nil
	}
	// It is changed already, so not knowing what it has now is no failure.
	if chain, unread, err := seenChain(cmd.Context(), f.Client(), t); err == nil {
		u.Notef("%s", noneOfItsOwn(chain, unread))
	}
	return nil
}

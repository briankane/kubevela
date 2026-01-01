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
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/util/retry"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// tenantView is a Tenant as the CLI prints it.
type tenantView struct {
	Name    string `json:"name"`
	Alias   string `json:"alias,omitempty"`
	Parent  string `json:"parent,omitempty"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	// Upgrade is what a new version of its blueprint waits for.
	Upgrade        string   `json:"upgrade,omitempty"`
	Projects       []string `json:"projects,omitempty"`
	Tenants        []string `json:"tenants,omitempty"`
	StandingRoles  *bool    `json:"standingRoles,omitempty"`
	DeletionPolicy string   `json:"deletionPolicy,omitempty"`
	Blueprint      string   `json:"blueprint,omitempty"`
	BlueprintFrom  string   `json:"blueprintFrom,omitempty"`
	// Attributes, LocalDefinitions and Destinations are the Tenant's own. Those above it have theirs.
	Attributes       map[string]string `json:"attributes,omitempty"`
	LocalDefinitions []string          `json:"localDefinitions,omitempty"`
	Destinations     []destinationView `json:"destinations,omitempty"`
	// Roles and Assumes are the caller's own, where the hub answers with what they belong to.
	Roles   []string `json:"roles,omitempty"`
	Assumes []string `json:"assumes,omitempty"`
}

func viewTenant(t *v1alpha1.Tenant) tenantView {
	v := tenantView{Name: t.Name, Alias: t.Annotations[tenancy.AnnotationAlias], Parent: t.Spec.Parent, Projects: t.Status.Projects,
		Tenants: t.Status.Tenants, StandingRoles: ptr.To(t.StandingGrantsEnabled()), DeletionPolicy: string(t.DeletionPolicyOrDefault())}
	v.Status, v.Message = tenancy.Readiness(t, t.Status.Conditions)
	// Ready is of the Tenant's people and access. What the Platform sets up for it is told apart.
	if c := meta.FindStatusCondition(t.Status.Conditions, "BlueprintReady"); v.Status == "Ready" && c != nil && c.Status != metav1.ConditionTrue {
		v.Status, v.Message = c.Reason, c.Message
	}
	if c := meta.FindStatusCondition(t.Status.Conditions, tenancy.ConditionRemovalHeld); v.Status == "Deleting" && c != nil && c.Status == metav1.ConditionTrue {
		v.Message = c.Message
	}
	if c := meta.FindStatusCondition(t.Status.Conditions, tenancy.ConditionUpgradeHeld); v.Status != "Deleting" && c != nil && c.Status == metav1.ConditionTrue {
		v.Upgrade = c.Message
	}
	v.Attributes = t.Spec.Attributes
	for _, k := range t.Spec.LocalDefinitions {
		v.LocalDefinitions = append(v.LocalDefinitions, string(k))
	}
	for _, d := range t.Spec.AllowedDestinations {
		v.Destinations = append(v.Destinations, viewDestination(d))
	}
	if b := t.Status.Blueprint; b != nil {
		if v.Blueprint, v.BlueprintFrom = b.Revision, b.From; v.Blueprint == "" {
			v.Blueprint = b.Name
		}
	}
	return v
}

func newTenantListCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Args: cobra.NoArgs,
		Short: "Show the Tenants, each below the one above it, with their projects.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			views, mine, err := tenantViews(cmd.Context(), f.Client())
			if err != nil {
				return err
			}
			known, below := map[string]bool{}, map[string][]tenantView{}
			for _, v := range views {
				known[v.Name] = true
			}
			for _, v := range views {
				above := v.Parent
				if !known[above] {
					above = "" // one whose Tenant above is gone is still shown
				}
				below[above] = append(below[above], v)
			}
			all, table := []tenantView{}, ui.Table{Columns: []string{"TENANT", "ALIAS", "STATUS", "PROJECTS"}, Empty: "There are no Tenants."}
			if mine {
				table.Columns, table.Empty = append(table.Columns, "YOUR ROLES"), "You belong to no Tenant."
			}
			var walk func(above string, depth int)
			walk = func(above string, depth int) {
				slices.SortFunc(below[above], func(a, b tenantView) int { return strings.Compare(a.Name, b.Name) })
				for _, v := range below[above] {
					all = append(all, v)
					name := v.Name
					if depth > 0 {
						name = strings.Repeat("  ", depth-1) + "└ " + name
					}
					row := []string{name, v.Alias, v.Status, strings.Join(v.Projects, ", ")}
					if mine {
						row = append(row, rolesOf(v.Roles, v.Assumes))
					}
					table.Rows = append(table.Rows, row)
					walk(v.Name, depth+1)
				}
			}
			walk("", 0)
			return NewUI(streams).Print(format, all, table)
		},
	}
	addOutputFlag(cmd, &format)
	return cmd
}

func newTenantShowCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use: "show [<tenant>]", Args: cobra.MaximumNArgs(1),
		Short: "Show a Tenant: what is in it, and what the Platform sets up for it.",
		RunE: func(cmd *cobra.Command, args []string) error {
			u := NewUI(streams)
			name, err := tenantNamed(cmd.Context(), u, f.Client(), "vela tenant show <tenant>", args)
			if err != nil {
				return err
			}
			t, err := readTenant(cmd.Context(), f.Client(), name)
			if err != nil {
				return err
			}
			v := viewTenant(t)
			standing := "held all the time"
			if !*v.StandingRoles {
				standing = "assumed for a session"
			}
			from := v.BlueprintFrom
			if from == tenancy.FromDefault {
				from = "the hub's default"
			} else if from != "" {
				from = "Tenant " + from
			}
			var attributes, destinations []string
			for _, k := range slices.Sorted(maps.Keys(v.Attributes)) {
				attributes = append(attributes, k+"="+v.Attributes[k])
			}
			for _, d := range v.Destinations {
				destinations = append(destinations, strings.Join(d.Namespaces, ", ")+" on "+d.clusters())
			}
			var rows [][]string
			for _, r := range [][]string{{"Tenant", v.Name}, {"Alias", v.Alias}, {"Below", v.Parent}, {"Status", strings.TrimSuffix(v.Status+": "+v.Message, ": ")}, {"Projects", strings.Join(v.Projects, ", ")}, {"Tenants below", strings.Join(v.Tenants, ", ")},
				{"Members' roles", standing}, {"When deleted", "namespaces are " + map[string]string{"Delete": "deleted", "Retain": "kept"}[v.DeletionPolicy]}, {"Attributes", strings.Join(attributes, ", ")},
				{"Its own definitions", strings.Join(v.LocalDefinitions, ", ")}, {"Destinations", strings.Join(destinations, "; ")}, {"Blueprint", v.Blueprint}, {"Blueprint from", from}, {"Upgrade", v.Upgrade}} {
				if r[1] != "" {
					rows = append(rows, r)
				}
			}
			return u.Print(format, v, ui.Table{Rows: rows})
		},
	}
	addOutputFlag(cmd, &format)
	return cmd
}

// tenantViews are the hub's Tenants, or for somebody who may not list them, those they belong to.
func tenantViews(ctx context.Context, c client.Client) (out []tenantView, mine bool, err error) {
	var list v1alpha1.TenantList
	switch err := c.List(ctx, &list); {
	case apierrors.IsForbidden(err):
		m, err := belongTo(ctx, c, "Tenants", "vela tenant show <tenant>")
		if err != nil {
			return nil, false, err
		}
		for _, t := range m.Tenants {
			v := tenantView{Name: t.Name, Alias: t.Alias, Parent: t.Parent, Status: t.Status, Message: t.Message, Projects: t.Projects, Roles: t.Roles, Assumes: t.Assumes}
			for _, x := range m.Tenants {
				if x.Parent == t.Name {
					v.Tenants = append(v.Tenants, x.Name)
				}
			}
			out = append(out, v)
		}
		return out, true, nil
	case err != nil:
		return nil, false, err
	}
	for i := range list.Items {
		out = append(out, viewTenant(&list.Items[i]))
	}
	return out, false, nil
}

// belongTo is what the hub says the caller belongs to. Where it does not answer that, it says what shows one of kind.
func belongTo(ctx context.Context, c client.Client, kind, instead string) (*views.MembershipStatus, error) {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(views.SchemeGroupVersion.WithKind("Membership"))
	switch err := c.Create(ctx, u); {
	case meta.IsNoMatchError(err), apierrors.IsNotFound(err), apierrors.IsServiceUnavailable(err), apierrors.IsForbidden(err):
		return nil, ui.Exit(ui.CodeNotPermitted, "you may not list every one of the hub's %s. %s shows one you belong to", kind, instead)
	case err != nil:
		return nil, fmt.Errorf("asking the hub what you belong to: %w", err)
	}
	got := &views.Membership{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, got); err != nil {
		return nil, err
	}
	return &got.Status, nil
}

// rolesOf are the roles held, and those only assumed.
func rolesOf(holds, assumes []string) string {
	out := strings.Join(holds, ", ")
	if len(assumes) == 0 {
		return out
	}
	if out != "" {
		out += "; "
	}
	return out + "may assume " + strings.Join(assumes, ", ")
}

func readTenant(ctx context.Context, c client.Client, name string) (*v1alpha1.Tenant, error) {
	t := &v1alpha1.Tenant{}
	err := c.Get(ctx, client.ObjectKey{Name: name}, t)
	if apierrors.IsNotFound(err) {
		return nil, fmt.Errorf("there is no Tenant %s", name)
	}
	return t, err
}

// tenantNamed is the Tenant args name, or one picked in a terminal.
func tenantNamed(ctx context.Context, u *ui.UI, c client.Client, usage string, args []string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	var of []ui.Option
	if u.Interactive() {
		var list v1alpha1.TenantList
		if err := c.List(ctx, &list); err != nil {
			return "", err
		}
		for _, t := range list.Items {
			of = append(of, ui.Option{Value: t.Name, Note: t.Annotations[tenancy.AnnotationAlias]})
		}
	}
	return u.Pick(ctx, "Tenant", usage, of)
}

func onTenant(verb, name string) assume.Need {
	return assume.Need{Verb: verb, Group: tenants.Group, Resource: tenants.Resource, Name: name}
}

func newTenantCreateCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var parent, alias string
	var admins, assumers []string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "create <tenant>", Args: cobra.ExactArgs(1),
		Short: "Make a Tenant, below another or at the top. One at the top is a hub admin's to make.",
		Example: "  vela tenant create payments --admin group:payments-leads\n" +
			"  vela tenant create cards --parent payments --alias Cards --admin-by-session ann",
		RunE: func(cmd *cobra.Command, args []string) error {
			t := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: args[0]}, Spec: v1alpha1.TenantSpec{Parent: parent}}
			if bad := validation.IsDNS1123Label(t.Name); len(bad) > 0 {
				return ui.Usagef("a Tenant cannot be called %q: %s", t.Name, bad[0])
			}
			if alias != "" {
				metav1.SetMetaDataAnnotation(&t.ObjectMeta, tenancy.AnnotationAlias, alias)
			}
			if err := addAdmins(t, admins, assumers); err != nil {
				return err
			}
			// Whoever may change the Tenant above makes one below it; with none above, that is every Tenant.
			f, _, err := who.as(cmd, args, NewUI(streams), f, common.Args{Schema: common.Scheme}, onTenant("update", parent), onTenant("create", ""))
			if err != nil {
				return err
			}
			if err := f.Client().Create(cmd.Context(), t); err != nil {
				if apierrors.IsAlreadyExists(err) {
					return fmt.Errorf("there is a Tenant %s already", t.Name)
				}
				return err
			}
			return tenantMade(cmd.Context(), NewUI(streams), f.Client(), t)
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringVar(&parent, "parent", "", "The Tenant above it.")
	cmd.Flags().StringVar(&alias, "alias", "", "What people call it, shown beside its name.")
	addAdminFlags(cmd, &admins, &assumers)
	return cmd
}

// tenantMade says how a new Tenant came out, once the controller has bound its admins: until then they may do nothing in it.
func tenantMade(ctx context.Context, u *ui.UI, c client.Client, t *v1alpha1.Tenant) error {
	for until := time.Now().Add(madeWait); time.Now().Before(until); {
		if err := c.Get(ctx, client.ObjectKeyFromObject(t), t); err != nil {
			u.Notef("Tenant %s is made.", t.Name)
			return nil //nolint:nilerr // whoever may make one need not be able to read it back
		}
		switch state, message := tenancy.Readiness(t, t.Status.Conditions); state {
		case "Ready":
			u.Notef("Tenant %s is ready. vela project create %s/<project> adds a project.", t.Name, t.Name)
			return nil
		case "Pending":
		default:
			return fmt.Errorf("made Tenant %s, which is not ready: %s", t.Name, cmp.Or(message, state))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	u.Notef("Tenant %s is made. It is not ready yet: vela tenant show %s says how it stands.", t.Name, t.Name)
	return nil
}

func addAdminFlags(cmd *cobra.Command, admins, assumers *[]string) {
	cmd.Flags().StringArrayVar(admins, "admin", nil, "Somebody to be its admin all the time: a username, group:<name> or serviceaccount:<namespace>/<name>; repeat for more.")
	cmd.Flags().StringArrayVar(assumers, "admin-by-session", nil, "Somebody who may assume its admin role, "+tenancy.RoleTenantAdminName+", for a session; repeat for more.")
}

func addAdmins(t *v1alpha1.Tenant, admins, assumers []string) error {
	for i, list := range [][]string{admins, assumers} {
		for _, a := range list {
			s, err := tenancy.ParseSubject(a)
			if err != nil {
				return ui.Usagef("%w", err)
			}
			t.Spec.Admins = tenancy.AddAdmin(t.Spec.Admins, s, i == 1)
		}
	}
	return nil
}

// editingTenant is a Tenant somebody may change, with f as them. Where above, the change is one that only the level above
// it makes.
func editingTenant(cmd *cobra.Command, args []string, u *ui.UI, who *acting, f velacmd.Factory, usage, verb string, above bool) (*v1alpha1.Tenant, velacmd.Factory, error) {
	ctx := cmd.Context()
	name, err := tenantNamed(ctx, u, f.Client(), usage, args)
	if err != nil {
		return nil, nil, err
	}
	needs := []assume.Need{onTenant("get", name), onTenant(verb, name)}
	if above {
		// Read as the person where they may: a Tenant's own admins see who is above it.
		t := &v1alpha1.Tenant{}
		if err := f.Client().Get(ctx, client.ObjectKey{Name: name}, t); err == nil {
			needs = []assume.Need{onTenant("get", name), onTenant("update", t.Spec.Parent), onTenant(verb, name)}
		}
	}
	f, _, err = who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, needs...)
	if err != nil {
		return nil, nil, err
	}
	t, err := readTenant(ctx, f.Client(), name)
	return t, f, err
}

// changeTenant writes change to t as it is now.
func changeTenant(ctx context.Context, c client.Client, t *v1alpha1.Tenant, change func(*v1alpha1.Tenant) error) error {
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		if err := c.Get(ctx, client.ObjectKeyFromObject(t), t); err != nil {
			return err
		}
		if err := change(t); err != nil {
			return err
		}
		return c.Update(ctx, t)
	})
}

func newTenantEditCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var alias, whenDeleted string
	var standing bool
	var attributes, dropped, kinds []string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "edit [<tenant>]", Args: cobra.MaximumNArgs(1),
		Short: "Change a Tenant. Its admins change its alias; what it hands down is changed by the admins of the Tenant above, or a hub admin.",
		Example: "  vela tenant edit payments --alias Payments\n" +
			"  vela tenant edit payments --standing-roles=false    # members assume their roles for a session\n" +
			"  vela tenant edit payments --when-deleted Delete\n" +
			"  vela tenant edit payments --attribute costCentre=4410 --remove-attribute tier\n" +
			"  vela tenant edit payments --local-definitions trait,policy",
		RunE: func(cmd *cobra.Command, args []string) error {
			set := cmd.Flags().Changed
			fromAbove := slices.ContainsFunc([]string{"standing-roles", "when-deleted", "attribute", "remove-attribute", "local-definitions"}, set)
			if !fromAbove && !set("alias") {
				return ui.Usagef("give --alias, --standing-roles, --when-deleted, --attribute, --remove-attribute or --local-definitions")
			}
			values, err := parseAttributes(attributes)
			if err != nil {
				return err
			}
			if set("local-definitions") && len(kinds) == 0 {
				return ui.Usagef("--local-definitions names some kinds, or all")
			}
			own, err := parseDefinitionKinds(kinds)
			if err != nil {
				return err
			}
			policy := v1alpha1.DeletionPolicy(whenDeleted)
			if set("when-deleted") && policy != v1alpha1.DeletionPolicyDelete && policy != v1alpha1.DeletionPolicyRetain {
				return ui.Usagef("--when-deleted %s is not one of Delete, Retain", whenDeleted)
			}
			u := NewUI(streams)
			t, f, err := editingTenant(cmd, args, u, who, f, "vela tenant edit <tenant>", "update", fromAbove)
			if err != nil {
				return err
			}
			var above []*v1alpha1.Tenant
			if len(values) > 0 {
				chain, _, err := seenChain(cmd.Context(), f.Client(), t)
				if err != nil {
					return err
				}
				above = chain[:len(chain)-1]
			}
			if err := changeTenant(cmd.Context(), f.Client(), t, func(t *v1alpha1.Tenant) error {
				if set("alias") {
					delete(t.Annotations, tenancy.AnnotationAlias)
					if alias != "" {
						metav1.SetMetaDataAnnotation(&t.ObjectMeta, tenancy.AnnotationAlias, alias)
					}
				}
				if set("standing-roles") {
					t.Spec.StandingGrants = ptr.To(standing)
				}
				if set("when-deleted") {
					t.Spec.DeletionPolicy = policy
				}
				if set("local-definitions") {
					t.Spec.LocalDefinitions = own
				}
				if len(values)+len(dropped) > 0 {
					return tenancy.ChangeAttributes(t, above, values, dropped)
				}
				return nil
			}); err != nil {
				return err
			}
			u.Notef("Tenant %s is changed.", t.Name)
			return nil
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringVar(&alias, "alias", "", "What people call it; empty takes it away.")
	cmd.Flags().BoolVar(&standing, "standing-roles", true, "Whether members hold their roles all the time; false has them assume a role for a session.")
	cmd.Flags().StringVar(&whenDeleted, "when-deleted", "", "What happens to its namespaces, and its projects', when they are deleted: Delete or Retain.")
	cmd.Flags().StringArrayVar(&attributes, "attribute", nil, "An attribute that definitions may read, <key>=<value>; repeat for more.")
	cmd.Flags().StringArrayVar(&dropped, "remove-attribute", nil, "The key of an attribute to take away; repeat for more.")
	cmd.Flags().StringSliceVar(&kinds, "local-definitions", nil, "The kinds of definition its projects may write themselves: component, trait, policy, workflowstep, source, operation; or all that the Tenants above allow.")
	return cmd
}

func parseAttributes(given []string) (map[string]string, error) {
	out := map[string]string{}
	for _, a := range given {
		k, v, ok := strings.Cut(a, "=")
		if !ok || k == "" {
			return nil, ui.Usagef("--attribute %s is not <key>=<value>", a)
		}
		out[k] = v
	}
	return out, nil
}

// parseDefinitionKinds reads kinds as people give them; all is no list, which narrows nothing.
func parseDefinitionKinds(given []string) ([]v1alpha1.LocalDefinitionKind, error) {
	if len(given) == 1 && given[0] == "all" {
		return nil, nil
	}
	var out []v1alpha1.LocalDefinitionKind
	for _, g := range given {
		k := v1alpha1.LocalDefinitionKind(g)
		if !slices.Contains(tenancy.AllLocalDefinitionKinds, k) {
			return nil, ui.Usagef("--local-definitions %s is not one of component, trait, policy, workflowstep, source, operation, or all", g)
		}
		out = append(out, k)
	}
	return out, nil
}

func newTenantDeleteCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	who := &acting{}
	cmd := &cobra.Command{
		Use: "delete [<tenant>]", Args: cobra.MaximumNArgs(1),
		Short: "Delete a Tenant and its projects. Its deletionPolicy says whether their namespaces, and what runs there, go too.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			t, f, err := editingTenant(cmd, args, u, who, f, "vela tenant delete <tenant>", "delete", false)
			if err != nil {
				return err
			}
			// The status is a moment behind, so one it names may be gone.
			below := slices.DeleteFunc(slices.Clone(t.Status.Tenants), func(name string) bool {
				return apierrors.IsNotFound(f.Client().Get(ctx, client.ObjectKey{Name: name}, &v1alpha1.Tenant{}))
			})
			if len(below) > 0 {
				return fmt.Errorf("delete %s first: a Tenant stays until those below it are gone", strings.Join(below, ", "))
			}
			if err := u.Confirm(ctx, "Delete Tenant "+t.Name+"?", whatGoesWith(t)); err != nil {
				return err
			}
			if err := f.Client().Delete(ctx, t, client.Preconditions{UID: &t.UID}); client.IgnoreNotFound(err) != nil {
				return err
			}
			u.Notef("Tenant %s is being deleted.", t.Name)
			return nil
		},
	}
	who.addFlags(cmd)
	return cmd
}

func whatGoesWith(t *v1alpha1.Tenant) string {
	projects := "It has no projects."
	if n := len(t.Status.Projects); n > 0 {
		projects = fmt.Sprintf("Its projects go too: %s.", strings.Join(t.Status.Projects, ", "))
	}
	if t.DeletionPolicyOrDefault() == v1alpha1.DeletionPolicyDelete {
		return projects + " Their namespaces, and everything in them, are deleted."
	}
	return projects + " Their namespaces, and what runs in them, stay in no project until a hub admin adopts or releases them."
}

func newTenantMembersCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "members", Aliases: []string{"member"}, Short: "Show, add and remove a Tenant's people, who have their role in every project below it."}
	cmd.AddCommand(newTenantMembersListCommand(f, streams), newTenantMembersAddCommand(f, streams), newTenantMembersRemoveCommand(f, streams))
	return cmd
}

func newTenantMembersListCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "list [<tenant>]", Aliases: []string{"ls"}, Args: cobra.MaximumNArgs(1),
		Short: "Show a Tenant's admins, and those with a role in all its projects.",
		RunE: func(cmd *cobra.Command, args []string) error {
			u := NewUI(streams)
			t, _, err := editingTenant(cmd, args, u, who, f, "vela tenant members list <tenant>", "get", false)
			if err != nil {
				return err
			}
			all, table := []memberView{}, ui.Table{Columns: []string{"WHO", "ROLE", "MAY ASSUME"}, Empty: "Tenant " + t.Name + " has no people of its own."}
			add := func(v memberView) {
				all = append(all, v)
				table.Rows = append(table.Rows, []string{v.Subject, string(v.Role), joinRoles(v.Assume)})
			}
			for _, a := range t.Spec.Admins {
				v := memberView{Subject: tenancy.SubjectRef(a.Subject), Role: tenancy.RoleTenantAdminName}
				if a.Assume {
					v.Role, v.Assume = "", []v1alpha1.ProjectRole{tenancy.RoleTenantAdminName}
				}
				add(v)
			}
			// A project with no people of its own has just the Tenant's.
			for _, x := range tenancy.People(&v1alpha1.Project{}, []*v1alpha1.Tenant{{Spec: v1alpha1.TenantSpec{Members: t.Spec.Members, StandingGrants: t.Spec.StandingGrants}}}) {
				add(memberView{Subject: tenancy.SubjectRef(x.Subject), Role: x.Holds, Assume: x.Assumes})
			}
			return u.Print(format, all, table)
		},
	}
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	return cmd
}

func newTenantMembersAddCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var role string
	var assumes, admins, assumers []string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "add <tenant> [<who>...]", Args: cobra.MinimumNArgs(1),
		Short: "Make people admins of a Tenant, or give them a role in every project below it.",
		Example: "  vela tenant members add payments --admin ann\n" +
			"  vela tenant members add payments group:oncall --role viewer --may-assume operator",
		RunE: func(cmd *cobra.Command, args []string) error {
			names := args[1:]
			hold, err := parseRoles("role", strings.Fields(role))
			if err != nil {
				return err
			}
			may, err := parseRoles("may-assume", assumes)
			if err != nil {
				return err
			}
			if len(names) > 0 && len(hold)+len(may) == 0 {
				return ui.Usagef("give --role or --may-assume for %s, or --admin <who> for an admin", strings.Join(names, ", "))
			}
			if len(names) == 0 && (len(hold)+len(may) > 0 || len(admins)+len(assumers) == 0) {
				return ui.Usagef("name who to add: vela tenant members add <tenant> <who> --role <role>, or --admin <who>")
			}
			if err := addAdmins(&v1alpha1.Tenant{}, admins, assumers); err != nil {
				return err
			}
			if len(hold) == 0 {
				hold = []v1alpha1.ProjectRole{""}
			}
			return changeTenantPeople(cmd, args, NewUI(streams), who, f, "added to", append(append(slices.Clone(names), admins...), assumers...), func(t *v1alpha1.Tenant) error {
				for _, n := range names {
					s, err := tenancy.ParseSubject(n)
					if err != nil {
						return err
					}
					t.Spec.Members = tenancy.AddMember(t.Spec.Members, s, hold[0], may...)
				}
				return addAdmins(t, admins, assumers)
			})
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringVar(&role, "role", "", "The role they hold in every project below: "+joinRoles(projectRoles)+".")
	cmd.Flags().StringSliceVar(&assumes, "may-assume", nil, "Roles they may assume there for a session.")
	addAdminFlags(cmd, &admins, &assumers)
	return cmd
}

func newTenantMembersRemoveCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var only []string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "remove <tenant> <who>...", Aliases: []string{"rm"}, Args: cobra.MinimumNArgs(2),
		Short: "Take people out of a Tenant, or take some of their roles. --role " + tenancy.RoleTenantAdminName + " is being its admin.",
		RunE: func(cmd *cobra.Command, args []string) error {
			admin := len(only) == 0 || slices.Contains(only, tenancy.RoleTenantAdminName)
			roles, err := parseRoles("role", slices.DeleteFunc(slices.Clone(only), func(r string) bool { return r == tenancy.RoleTenantAdminName }))
			if err != nil {
				return err
			}
			return changeTenantPeople(cmd, args, NewUI(streams), who, f, "removed from", args[1:], func(t *v1alpha1.Tenant) error {
				for _, n := range args[1:] {
					s, err := tenancy.ParseSubject(n)
					if err != nil {
						return err
					}
					had := false
					if admin {
						t.Spec.Admins, had = tenancy.RemoveAdmin(t.Spec.Admins, s)
					}
					if len(only) == 0 || len(roles) > 0 {
						left, was := tenancy.RemoveMember(t.Spec.Members, s, roles...)
						t.Spec.Members, had = left, had || was
					}
					if !had {
						return fmt.Errorf("%s has no such role of Tenant %s's own: one from a Tenant above is changed there", tenancy.SubjectRef(s), t.Name)
					}
				}
				return nil
			})
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringSliceVar(&only, "role", nil, "Only these roles, held or assumed; all of them when left out.")
	return cmd
}

func changeTenantPeople(cmd *cobra.Command, args []string, u *ui.UI, who *acting, f velacmd.Factory, did string, names []string, change func(*v1alpha1.Tenant) error) error {
	for _, n := range names {
		if _, err := tenancy.ParseSubject(n); err != nil {
			return ui.Usagef("%w", err)
		}
	}
	t, f, err := editingTenant(cmd, args[:1], u, who, f, "", "update", false)
	if err != nil {
		return err
	}
	if err := changeTenant(cmd.Context(), f.Client(), t, change); err != nil {
		return err
	}
	u.Notef("%s %s Tenant %s.", strings.Join(names, ", "), did, t.Name)
	return nil
}

func newBlueprintUseCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var version, file string
	var set []string
	var inherit, reset bool
	who := &acting{}
	cmd := &cobra.Command{
		Use: "use <tenant> [<blueprint>]", Args: cobra.RangeArgs(1, 2),
		Short: "Have a Tenant, and those below it, follow a blueprint, or change its values for the one it follows. A hub admin's to do.",
		Example: "  vela tenant blueprint use payments standard-team\n" +
			"  vela tenant blueprint use payments pci/strict --version 1.2.0 --set 'quotas.cpu=\"50\"'\n" +
			"  vela tenant blueprint use payments --set quotas.pods=20    # the same blueprint, another value\n" +
			"  vela tenant blueprint use payments --inherit               # whatever the Tenant above follows",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			if inherit && (len(args) == 2 || version != "") {
				return ui.Usagef("--inherit is for following no blueprint of its own")
			}
			if version != "" && len(args) < 2 {
				return ui.Usagef("--version is of a blueprint: name it too")
			}
			if len(args) < 2 && !inherit && !reset && file == "" && len(set) == 0 {
				return ui.Usagef("name a blueprint, or give --set, -f, --reset-values or --inherit")
			}
			given, err := planeValues(file, set)
			if err != nil {
				return err
			}
			// A hub admin is whoever may change every Tenant.
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, onTenant("get", args[0]), onTenant("update", ""))
			if err != nil {
				return err
			}
			c := f.Client()
			published, err := tenancy.LoadPublished(ctx, c)
			if err != nil {
				return err
			}
			def, err := tenancy.DefaultBlueprint(ctx, c)
			if err != nil {
				return err
			}
			t, err := readTenant(ctx, c, args[0])
			if err != nil {
				return err
			}
			if err := changeTenant(ctx, c, t, func(t *v1alpha1.Tenant) error {
				ref := t.Spec.BlueprintRef
				switch {
				case inherit:
					ref = nil
				case len(args) == 2:
					ref = &v1alpha1.BlueprintRef{Name: args[1]}
					if ns, name, ok := strings.Cut(args[1], "/"); ok {
						ref.Namespace, ref.Name = ns, name
					}
					if version != "" {
						ref.Revision = tenancy.RevisionName(ref.Name, version)
					}
				}
				values := map[string]map[string]any{}
				if t.Spec.Values != nil && !reset {
					if err := json.Unmarshal(t.Spec.Values.Raw, &values); err != nil {
						return fmt.Errorf("the values Tenant %s has: %w", t.Name, err)
					}
				}
				for plane, v := range given {
					if values[plane] == nil {
						values[plane] = map[string]any{}
					}
					overlay(values[plane], v)
				}
				chain, err := chainOf(ctx, c, t)
				if err != nil {
					return err
				}
				next, err := published.Choose(chain, def, ref, values)
				if err != nil {
					if t.Spec.Values != nil && !reset {
						err = fmt.Errorf("%w (--reset-values drops the values it has now)", err)
					}
					return err
				}
				t.Spec.BlueprintRef, t.Spec.Values = next.Spec.BlueprintRef, next.Spec.Values
				return nil
			}); err != nil {
				return err
			}
			u.Notef("Tenant %s is changed. vela tenant show %s says what it follows, once it is set up.", t.Name, t.Name)
			return nil
		},
	}
	who.addFlags(cmd)
	cmd.Flags().StringVar(&version, "version", "", "Stay at this published version; left out, the Tenant takes each new one.")
	cmd.Flags().StringArrayVar(&set, "set", nil, "A value for one of its planes, <plane>.<parameter>=<value>; the value is YAML, so quote a string that looks like a number.")
	cmd.Flags().StringVarP(&file, "file", "f", "", "A YAML file of values, by plane.")
	cmd.Flags().BoolVar(&reset, "reset-values", false, "Drop the values it has now, before any given here.")
	cmd.Flags().BoolVar(&inherit, "inherit", false, "Follow what the Tenant above does, or the hub's default.")
	return cmd
}

// chainOf is t with the Tenants above it, the top one first.
func chainOf(ctx context.Context, c client.Client, t *v1alpha1.Tenant) ([]*v1alpha1.Tenant, error) {
	out := []*v1alpha1.Tenant{t}
	for name := t.Spec.Parent; name != "" && len(out) < 32; {
		above, err := readTenant(ctx, c, name)
		if err != nil {
			return nil, err
		}
		out = append(out, above)
		name = above.Spec.Parent
	}
	slices.Reverse(out)
	return out, nil
}

// planeValues are the values in file with those of set over them, by plane.
func planeValues(file string, set []string) (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	if file != "" {
		b, err := os.ReadFile(file) //nolint:gosec // the file the caller names
		if err != nil {
			return nil, err
		}
		if err := yaml.Unmarshal(b, &out); err != nil {
			return nil, ui.Usagef("%s: %w", file, err)
		}
	}
	for _, s := range set {
		path, raw, ok := strings.Cut(s, "=")
		parts := strings.Split(path, ".")
		if !ok || len(parts) < 2 || slices.Contains(parts, "") {
			return nil, ui.Usagef("--set is <plane>.<parameter>=<value>, not %q", path)
		}
		var v any
		if err := yaml.Unmarshal([]byte(raw), &v); err != nil {
			return nil, ui.Usagef("--set %s: the value is not YAML", path)
		}
		for i := len(parts) - 1; i > 0; i-- {
			v = map[string]any{parts[i]: v}
		}
		if out[parts[0]] == nil {
			out[parts[0]] = map[string]any{}
		}
		overlay(out[parts[0]], v.(map[string]any)) //nolint:forcetypeassert // the loop made one
	}
	return out, nil
}

// overlay lays over on base: objects merge, and anything else is replaced.
func overlay(base, over map[string]any) {
	for k, v := range over {
		o, both := v.(map[string]any)
		if b, ok := base[k].(map[string]any); ok && both {
			overlay(b, o)
			continue
		}
		base[k] = v
	}
}

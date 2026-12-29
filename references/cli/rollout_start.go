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
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
)

const blueprintArgs = "A blueprint is named with its version, as in gpu@1.4.0, or with --to where there is one. Without a version it is the newest."

const severalNeedOne = "a rollout of several blueprints goes by one, name it with --strategy"

// checkTargets are the checks of what a preview or a start is asked for.
func (c fleetCommands) checkTargets(cmd *cobra.Command, verb string) []func([]string) error {
	return []func([]string) error{notEmpty(cmd, "to"), c.needs("blueprint", "vela rollout "+verb+" <blueprint>"), func(args []string) error {
		_, err := targetsOf(cmd, args)
		return err
	}}
}

func addToFlag(cmd *cobra.Command) {
	cmd.Flags().String("to", "", "the version to roll out, where one blueprint is named; the newest if left out")
}

// targetsOf are the blueprints that args and --to name, each with the version asked for as its revision.
func targetsOf(cmd *cobra.Command, args []string) ([]v1beta1.ClusterRolloutTarget, error) {
	to, err := cmd.Flags().GetString("to")
	if err != nil {
		return nil, err
	}
	out := make([]v1beta1.ClusterRolloutTarget, 0, len(args))
	for _, arg := range args {
		name, version, versioned := strings.Cut(arg, "@")
		if name == "" || versioned && version == "" {
			return nil, ui.Usagef("%q is not a blueprint, or one with its version as in gpu@1.4.0", arg)
		}
		if slices.ContainsFunc(out, func(t v1beta1.ClusterRolloutTarget) bool { return t.Name == name }) {
			return nil, ui.Usagef("blueprint %s is named twice", name)
		}
		if to != "" && (versioned || len(args) > 1) {
			return nil, ui.Usagef("--to is for one blueprint that is named without a version: write each as in gpu@1.4.0")
		}
		out = append(out, v1beta1.ClusterRolloutTarget{Name: name, Revision: version + to})
	}
	return out, nil
}

// settle has each target name the revision that is its version, or the newest of its blueprint.
func (r *fleetRun) settle(f *fleet.Fleet, targets []v1beta1.ClusterRolloutTarget) error {
	for i, t := range targets {
		if t.Revision == "" {
			continue
		}
		all := f.VersionsOf(r.ns, t.Name)
		at := slices.IndexFunc(all, func(v *v1beta1.ClusterBlueprintRevision) bool {
			return v.Name == t.Revision || v.Spec.Version == strings.TrimPrefix(t.Revision, "v")
		})
		if at < 0 && len(all) > 0 {
			return fmt.Errorf("blueprint %s has no version %s: it has %s", t.Name, t.Revision, strings.Join(versionsIn(all), ", "))
		}
		if at >= 0 {
			targets[i].Revision = all[at].Name
		}
	}
	return nil
}

func versionsIn(all []*v1beta1.ClusterBlueprintRevision) []string {
	out := make([]string, len(all))
	for i, v := range all {
		out[i] = v.Spec.Version
	}
	return out
}

// pickBlueprint asks for a blueprint that has a version to roll out.
func (r *fleetRun) pickBlueprint(ctx context.Context, f *fleet.Fleet, verb string) (string, error) {
	var of []ui.Option
	for _, b := range f.Blueprints {
		if b.Namespace != r.ns {
			continue
		}
		if all := f.VersionsOf(r.ns, b.Name); len(all) > 0 {
			of = append(of, ui.Option{Value: b.Name, Note: "newest " + all[0].Spec.Version})
		}
	}
	slices.SortFunc(of, func(a, b ui.Option) int { return strings.Compare(a.Value, b.Value) })
	return r.Pick(ctx, "blueprint", "vela rollout "+verb+" <blueprint>", of)
}

func (c fleetCommands) preview() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "preview [blueprint[@version]]...",
		Short:   "Show what a rollout would do to each cluster.",
		Long:    "Show what a rollout started now would do to each cluster, and what it would break. Nothing is changed. " + blueprintArgs,
		Example: "vela rollout preview gpu --to 1.4.0\nvela rollout preview gpu@1.4.0 network -o json",
	}
	addToFlag(cmd)
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		_, does, err := r.previewOf(ctx, cmd, args, "preview", nil)
		if err != nil {
			return err
		}
		if r.output != ui.FormatTable {
			return r.Print(r.output, does, ui.Table{})
		}
		return r.showPreview(r.Out, does)
	}, c.checkTargets(cmd, "preview")...)
}

// previewOf is what a rollout to what args name would do. ask is run, with the fleet, for a blueprint that was picked.
func (r *fleetRun) previewOf(ctx context.Context, cmd *cobra.Command, args []string, verb string, ask func(*fleet.Fleet, *v1beta1.ClusterRolloutTarget) error) ([]v1beta1.ClusterRolloutTarget, *fleet.Preview, error) {
	targets, err := targetsOf(cmd, args)
	if err != nil {
		return nil, nil, err
	}
	f, err := fleet.Load(ctx, r.hub, r.ns)
	if err != nil {
		return nil, nil, err
	}
	if len(targets) == 0 {
		name, err := r.pickBlueprint(ctx, f, verb)
		if err != nil {
			return nil, nil, err
		}
		if targets, err = targetsOf(cmd, []string{name}); err != nil {
			return nil, nil, err
		}
		if ask != nil {
			if err := ask(f, &targets[0]); err != nil {
				return nil, nil, err
			}
		}
	}
	if err := r.settle(f, targets); err != nil {
		return nil, nil, err
	}
	does, err := f.Preview(ctx, r.hub, r.ns, targets)
	if err != nil {
		return nil, nil, err
	}
	return does.Targets, does, nil
}

// showPreview writes what a rollout would do to out.
func (r *fleetRun) showPreview(out io.Writer, does *fleet.Preview) error {
	to := r.writingTo(out)
	at := map[string]string{}
	for _, t := range does.Targets {
		at[t.Name] = versionOf(t.Name, t.Revision)
	}
	_, _ = fmt.Fprintf(out, "Rollout of %s in %s\n", targetNames(does.Targets), r.ns)
	table := ui.Table{Columns: []string{"NAME", "CLUSTERS", "FROM", "TO", "WHAT", "WHY"}}
	for _, c := range does.Changes {
		name := c.Name
		if c.Kind == fleet.PoolKind {
			name = "pool " + name
		}
		row := []string{name, fmt.Sprint(c.Clusters), c.From, at[c.Blueprint], string(c.What), c.Why}
		if len(does.Targets) > 1 {
			row = append([]string{c.Blueprint}, row...)
		}
		table.Rows = append(table.Rows, row)
	}
	if len(does.Targets) > 1 {
		table.Columns = append([]string{"BLUEPRINT"}, table.Columns...)
	}
	if len(table.Rows) == 0 {
		_, _ = fmt.Fprintln(out, "No cluster follows it.")
	}
	if err := to.section("Clusters", table); err != nil {
		return err
	}
	breaks := ui.Table{Columns: []string{"NAME", "BLUEPRINT", "REQUIRES"}}
	for _, b := range does.Breaks {
		name := b.Cluster
		if b.Kind == fleet.PoolKind {
			name = "pool " + name
		}
		breaks.Rows = append(breaks.Rows, []string{name, b.Blueprint, b.Requires + " " + b.Version})
	}
	if err := to.section("Would lose the version they require", breaks); err != nil {
		return err
	}
	kept := ui.Table{Columns: []string{"CLUSTER", "DATA"}}
	for _, d := range does.Data {
		what := strings.Join(d.Claims, ", ")
		if d.Unknown != "" {
			what = "can't tell: " + d.Unknown
		}
		kept.Rows = append(kept.Rows, []string{d.Cluster, what})
	}
	if err := to.section("Stay until their data is moved or deleted", kept); err != nil {
		return err
	}
	losses := ui.Table{Columns: []string{"APPLICATION", "NAMESPACE", "PLANES", "CLUSTERS"}}
	for _, l := range does.Losses {
		losses.Rows = append(losses.Rows, []string{l.Name, l.Namespace, strings.Join(l.Planes, ", "), strings.Join(l.Clusters, ", ")})
	}
	if err := to.section("Applications that would lose a plane they need", losses); err != nil {
		return err
	}
	ahead := ui.Table{Columns: []string{"ROLLOUT", "STATUS", "HAS CLUSTERS"}}
	for _, a := range does.WaitsFor {
		ahead.Rows = append(ahead.Rows, []string{a.Name, string(a.Phase), strings.Join(a.Clusters, ", ")})
	}
	if err := to.section("Would wait for these rollouts to finish", ahead); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "\n%s\n", changes(does))
	if n := len(does.WaitsFor); n > 0 {
		which, it := "that rollout finishes", "To end it"
		if n > 1 {
			which, it = "those rollouts finish", "To end one"
		}
		r.Notef("Nothing changes until %s. %s: vela rollout terminate %s%s", which, it, does.WaitsFor[0].Name, r.inNamespace())
	}
	if does.LossesUnknown {
		r.Notef("You may not read what Applications have on these clusters, so any that would lose a plane they need are not shown. KubeVela checks as the rollout starts.")
	}
	return nil
}

// ofData is what becomes of the data on the clusters that does replaces.
func ofData(does *fleet.Preview) string {
	var lost, kept bool
	for _, c := range does.Changes {
		if c.What == fleet.Replaces {
			lost, kept = lost || c.DeletesData, kept || !c.DeletesData
		}
	}
	switch {
	case lost && kept:
		return " Data on those whose pool deletes it will be lost."
	case lost:
		return " Data on them will be lost."
	case len(does.Data) > 0:
		return " Those with data on them stay until it is moved or deleted."
	default:
		return ""
	}
}

// begun says how a rollout that was previewed as does stands once it is created.
func begun(does *fleet.Preview) string {
	if len(does.WaitsFor) == 0 {
		return "started"
	}
	names := make([]string, len(does.WaitsFor))
	for i, a := range does.WaitsFor {
		names[i] = a.Name
	}
	return "created. It waits for " + strings.Join(names, ", ") + " to finish"
}

// changes says how much a rollout would do.
func changes(does *fleet.Preview) string {
	count := func(n int, one, many string) string {
		if n == 1 {
			return "1 cluster would be " + one + "."
		}
		return fmt.Sprintf("%d clusters would be %s.", n, many)
	}
	var out []string
	if n := does.Moves(fleet.Updates); n > 0 {
		out = append(out, count(n, "updated", "updated"))
	}
	if n := does.Moves(fleet.Replaces); n > 0 {
		out = append(out, count(n, "replaced by a new one", "replaced by new ones")+ofData(does))
	}
	if n := does.Moves(fleet.Waits); n > 0 {
		out = append(out, count(n, "held until what it needs is there", "held until what they need is there"))
	}
	if n := does.Moves(fleet.Fails); n > 0 {
		out = append(out, count(n, "counted as failed", "counted as failed"))
	}
	if len(out) == 0 {
		return "No cluster would change."
	}
	return strings.Join(out, " ")
}

func (c fleetCommands) start() *cobra.Command {
	c.writing("create", "clusterrollouts")
	cmd := &cobra.Command{
		Use:   "start [blueprint[@version]]...",
		Short: "Roll out a version of a blueprint to the clusters that follow it.",
		Long: "Roll out a version of a blueprint to the clusters that follow it. What it would do is shown first, and asked about unless " +
			"--yes. " + blueprintArgs + "\n\nWithout --strategy, every cluster is updated at once. Several blueprints take a strategy, whose " +
			"steps start a rollout of each. --yes does not agree to breaking what other clusters and Applications require: that takes --break-requirements.",
		Example: "vela rollout start gpu\nvela rollout start gpu --to 1.4.0 --strategy canary --wait --timeout 1h\nvela rollout start network@2.0.0 gpu@1.4.0 --strategy network-first --yes",
	}
	addToFlag(cmd)
	strategy := cmd.Flags().String("strategy", "", "the rollout strategy to go by")
	breaks := cmd.Flags().Bool("break-requirements", false, "go ahead though other clusters or Applications lose what they require")
	addFleetOutputFlag(cmd)
	wait := addWaitFlags(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		if len(args) > 1 && *strategy == "" {
			of, err := r.strategies(ctx)
			if err != nil {
				return err
			}
			if *strategy, err = r.Pick(ctx, "strategy", severalNeedOne, of); err != nil {
				return err
			}
		}
		targets, does, err := r.previewOf(ctx, cmd, args, "start", func(f *fleet.Fleet, t *v1beta1.ClusterRolloutTarget) error {
			return r.askHow(ctx, f, t, strategy)
		})
		if err != nil {
			return err
		}
		request := fleet.StartRequest{Namespace: r.ns, Strategy: *strategy, BreakRequirements: *breaks}
		if len(targets) == 1 {
			request.TargetBlueprint = &targets[0]
		} else {
			request.TargetBlueprints = targets
		}
		if err := r.showPreview(r.ErrOut, does); err != nil {
			return err
		}
		if err := r.may(fleetNeed("create", "clusterrollouts", r.ns, "")); err != nil {
			return err
		}
		// Nobody is asked to agree to what KubeVela would refuse.
		if _, err := fleet.StartRollout(ctx, r.hub, request, client.DryRunAll); err != nil {
			return err
		}
		if err := r.Confirm(ctx, fmt.Sprintf("Start the rollout of %s?", targetNames(targets)), ""); err != nil {
			return err
		}
		made, err := fleet.StartRollout(ctx, r.hub, request)
		if err != nil {
			return err
		}
		if r.output == ui.FormatTable {
			_, _ = fmt.Fprintf(r.Out, "Rollout %s %s.\n", made.Name, begun(does))
		} else {
			ro, err := fleet.GetRollout(ctx, r.hub, r.ns, made.Name, false)
			if err != nil {
				return err
			}
			if err := r.Print(r.output, ro, ui.Table{}); err != nil {
				return err
			}
		}
		r.Repeat("vela rollout start", r.repeats(request, targets, wait)...)
		if !wait.on {
			r.Notef("To follow it: vela rollout watch %s%s", made.Name, r.inNamespace())
		}
		return r.waitFor(ctx, wait, made.Name, false)
	}, append(c.checkTargets(cmd, "start"), wait.check, notEmpty(cmd, "strategy"), func(args []string) error {
		if len(args) > 1 && *strategy == "" {
			return c.needs("strategy", severalNeedOne)(nil)
		}
		return nil
	})...)
}

// askHow asks for the version and the strategy that were not given.
func (r *fleetRun) askHow(ctx context.Context, f *fleet.Fleet, t *v1beta1.ClusterRolloutTarget, strategy *string) error {
	var fields []ui.Field
	if t.Revision == "" {
		all := versionsIn(f.VersionsOf(r.ns, t.Name))
		field := ui.Field{Name: "version", Title: "Version", Kind: ui.KindString, Default: all[0]}
		for _, v := range all {
			field.Options = append(field.Options, ui.Option{Value: v})
		}
		fields = append(fields, field)
	}
	if *strategy == "" {
		of, err := r.strategies(ctx)
		if err != nil {
			return err
		}
		if len(of) > 0 {
			fields = append(fields, ui.Field{Name: "strategy", Title: "Strategy", Description: "Not set updates every cluster at once.", Kind: ui.KindString, Options: of})
		}
	}
	said, err := r.Fill(ctx, fields, nil)
	if err != nil {
		return err
	}
	if v, ok := said["version"].(string); ok {
		t.Revision = v
	}
	if s, ok := said["strategy"].(string); ok {
		*strategy = s
	}
	return nil
}

// repeats are the arguments that start the same rollout again.
func (r *fleetRun) repeats(request fleet.StartRequest, targets []v1beta1.ClusterRolloutTarget, wait *waitFlags) []ui.Arg {
	var out []ui.Arg
	if len(targets) == 1 {
		out = append(out, ui.Arg{Value: targets[0].Name}, ui.Arg{Flag: "--to", Value: versionOf(targets[0].Name, targets[0].Revision)})
	} else {
		for _, t := range targets {
			out = append(out, ui.Arg{Value: t.Name + "@" + versionOf(t.Name, t.Revision)})
		}
	}
	if request.Strategy != "" {
		out = append(out, ui.Arg{Flag: "--strategy", Value: request.Strategy})
	}
	if request.BreakRequirements {
		out = append(out, ui.Arg{Flag: "--break-requirements"})
	}
	if ns := r.inNamespace(); ns != "" {
		out = append(out, ui.Arg{Flag: "-n", Value: r.ns})
	}
	if wait.on {
		out = append(out, ui.Arg{Flag: "--wait"})
	}
	if wait.timeout > 0 {
		out = append(out, ui.Arg{Flag: "--timeout", Value: wait.timeout.String()})
	}
	return append(out, ui.Arg{Flag: "--yes"})
}

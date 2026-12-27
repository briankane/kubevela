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
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// rollouts is what each `vela rollout` command works with once it runs.
type rollouts struct {
	*ui.UI

	hub client.Client
	// ns is where it looks, "" for every namespace.
	ns     string
	output string
}

// rolloutCommands builds the commands, which share how they reach the hub and how they fail.
type rolloutCommands struct {
	args    common.Args
	streams util.IOStreams
}

// NewRolloutCommand groups the commands for rolling a new version of a cluster blueprint out to its clusters.
func NewRolloutCommand(c common.Args, order string, ioStreams util.IOStreams) *cobra.Command {
	r := rolloutCommands{args: c, streams: ioStreams}
	cmd := &cobra.Command{
		Use:   "rollout",
		Short: "Roll out new versions of cluster blueprints to their clusters.",
		Long: "Roll out new versions of cluster blueprints to the clusters that follow them, and follow, approve, pause or end " +
			"what is under way. A ClusterRollout is one rollout; a ClusterRolloutStrategy is steps that rollouts can go by.",
		Example: "vela rollout preview gpu --to 1.4.0\nvela rollout start gpu --to 1.4.0 --strategy canary\nvela rollout watch gpu-v1-4-0-x7k2p",
		Annotations: map[string]string{
			types.TagCommandType:  types.TypePlatform,
			types.TagCommandOrder: order,
		},
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.SetOut(ioStreams.Out)
	cmd.SetErr(ioStreams.ErrOut)
	cmd.AddCommand(r.list(), r.show(), r.preview(), r.start(), r.watch(), r.approve(), r.pause(), r.resume(), r.terminate(), r.strategy())
	return cmd
}

// usageArgs has a wrong number of arguments exit as wrong usage.
func usageArgs(check cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := check(cmd, args); err != nil {
			return ui.Usagef("%w", err)
		}
		return nil
	}
}

// needs is an error where args name nothing, and there is nobody to ask for it.
func (c rolloutCommands) needs(what, usage string) func([]string) error {
	return func(args []string) error {
		if r := NewUI(c.streams); len(args) == 0 && !r.Interactive() {
			_, err := r.Pick(context.Background(), what, usage, nil)
			return err
		}
		return nil
	}
}

func (c rolloutCommands) needsRollout(verb string) func([]string) error {
	return c.needs("rollout", "vela rollout "+verb+" <name>")
}

// ready gives cmd its --namespace, and has it do run on the hub once checks find that it was asked for correctly.
func (c rolloutCommands) ready(cmd *cobra.Command, run func(ctx context.Context, r *rollouts, args []string) error, checks ...func(args []string) error) *cobra.Command {
	cmd.Flags().StringP(FlagNamespace, "n", types.DefaultKubeVelaNS, "the namespace of the clusters and their blueprints")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r := &rollouts{UI: NewUI(c.streams)}
		var err error
		if r.ns, err = cmd.Flags().GetString(FlagNamespace); err != nil {
			return err
		}
		if r.ns == "" {
			return ui.Usagef("--namespace must not be empty")
		}
		if all := cmd.Flags().Lookup("all-namespaces"); all != nil && all.Changed && all.Value.String() == "true" {
			if cmd.Flags().Changed(FlagNamespace) {
				return ui.Usagef("--namespace and --all-namespaces can't be used together")
			}
			r.ns = ""
		}
		if o := cmd.Flags().Lookup("output"); o != nil {
			if r.output = o.Value.String(); !slices.Contains([]string{ui.FormatTable, ui.FormatJSON, ui.FormatYAML}, r.output) {
				return ui.Usagef("-o %s is not one of table, json, yaml", r.output)
			}
		}
		for _, check := range checks {
			if err := check(args); err != nil {
				return err
			}
		}
		if r.hub, err = c.args.GetClient(); err != nil {
			return errors.Wrap(err, "failed to get k8s client")
		}
		return rolloutError(run(cmd.Context(), r, args))
	}
	return cmd
}

// notEmpty is an error where a flag is given empty, as from a variable that is not set.
func notEmpty(cmd *cobra.Command, flag string) func([]string) error {
	return func([]string) error {
		if f := cmd.Flags().Lookup(flag); f.Changed && f.Value.String() == "" {
			return ui.Usagef("--%s must not be empty", flag)
		}
		return nil
	}
}

func addOutputFlag(cmd *cobra.Command) {
	cmd.Flags().StringP("output", "o", ui.FormatTable, "how to answer: table, json or yaml")
}

func addAllNamespacesFlag(cmd *cobra.Command) {
	cmd.Flags().BoolP("all-namespaces", "A", false, "look in every namespace")
}

// refusal is what comes before the words of one of KubeVela's webhooks.
var refusal = regexp.MustCompile(`(?s)^admission webhook ".*?" denied the request: (?:[\w.\[\]]+: Forbidden: )?`)

// rolloutError is err in words for whoever ran the command, with the code to exit with.
func rolloutError(err error) error {
	var coded *ui.ExitError
	var gone *fleet.NotFoundError
	switch {
	case err == nil, errors.As(err, &coded), errors.As(err, &gone):
		return err
	case meta.IsNoMatchError(err):
		return errors.New("cluster rollouts are not installed on this hub: install or upgrade the vela-core chart, with the CRDs under its crds/")
	case refusal.MatchString(err.Error()):
		says := refusal.ReplaceAllString(err.Error(), "")
		if to, ok := strings.CutSuffix(says, "Set spec.breakRequirements to override"); ok {
			says = to + "To go ahead all the same, add --break-requirements"
		}
		return errors.New(says)
	case apierrors.IsForbidden(err), apierrors.IsUnauthorized(err):
		return ui.Exit(ui.CodeNotPermitted, "%w", err)
	}
	return err
}

// versionOf is the version that revision is of blueprint, or revision itself where its name does not say.
func versionOf(blueprint, revision string) string {
	return cmp.Or(clusterrequires.VersionOf(blueprint, revision), revision)
}

func targetNames(targets []v1beta1.ClusterRolloutTarget) string {
	out := make([]string, len(targets))
	for i, t := range targets {
		out[i] = strings.TrimSpace(t.Name + " " + versionOf(t.Name, t.Revision))
	}
	return strings.Join(out, ", ")
}

// targetOf is what a rollout moves clusters to, as it was settled once it has started.
func targetOf(ro *fleet.Rollout) string {
	if t := ro.Spec.TargetBlueprint; t != nil {
		return targetNames([]v1beta1.ClusterRolloutTarget{{Name: t.Name, Revision: cmp.Or(ro.Status.TargetRevision, t.Revision)}})
	}
	if len(ro.Status.TargetBlueprints) > 0 {
		return targetNames(ro.Status.TargetBlueprints)
	}
	return targetNames(ro.Spec.TargetBlueprints)
}

func phaseOf(ro *fleet.Rollout) string {
	return string(cmp.Or(ro.Status.Phase, v1beta1.RolloutPending))
}

func strategyOf(ro *fleet.Rollout) string {
	if ro.Spec.StrategyRef == nil {
		return ""
	}
	return ro.Spec.StrategyRef.Name
}

func ago(t *metav1.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return duration.HumanDuration(time.Since(t.Time))
}

// pick asks for the rollout that args leaves out, of those that fit.
func (r *rollouts) pick(ctx context.Context, args []string, verb string, fits func(*fleet.Rollout) bool) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	all, err := fleet.ListRollouts(ctx, r.hub, r.ns)
	if err != nil {
		return "", err
	}
	var of []ui.Option
	for _, ro := range all {
		if fits(ro) {
			of = append(of, ui.Option{Value: ro.Metadata.Name, Note: phaseOf(ro) + "  " + targetOf(ro)})
		}
	}
	if len(of) == 0 {
		return "", fmt.Errorf("there is no rollout to %s in %s", verb, r.ns)
	}
	return r.Pick(ctx, "rollout", "vela rollout "+verb+" <name>", of)
}

func anyRollout(*fleet.Rollout) bool { return true }

func underWay(ro *fleet.Rollout) bool { return !ro.Over() }

func (c rolloutCommands) list() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List rollouts, the newest first.",
		Example: "vela rollout list\nvela rollout list -A -o json",
		Args:    usageArgs(cobra.NoArgs),
	}
	addOutputFlag(cmd)
	addAllNamespacesFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *rollouts, _ []string) error {
		all, err := fleet.ListRollouts(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		table := ui.Table{Columns: []string{"NAME", "TARGET", "STATUS", "UPDATED", "STRATEGY", "AGE", "MESSAGE"}, Empty: r.none("rollouts")}
		for _, ro := range all {
			updated := ""
			if n := ro.Status.Counts; n != nil {
				updated = fmt.Sprintf("%d/%d", n.Updated, n.Total)
			}
			table.Rows = append(table.Rows, []string{ro.Metadata.Name, targetOf(ro), phaseOf(ro), updated, strategyOf(ro), ago(ro.Metadata.CreationTimestamp), ro.Status.Message})
		}
		return r.Print(r.output, all, r.withNamespaces(table, func(i int) string { return all[i].Metadata.Namespace }))
	})
}

func (r *rollouts) none(what string) string {
	if r.ns == "" {
		return "There are no " + what + "."
	}
	return fmt.Sprintf("There are no %s in %s.", what, r.ns)
}

// withNamespaces has each row say its namespace, where they are of every one.
func (r *rollouts) withNamespaces(table ui.Table, of func(row int) string) ui.Table {
	if r.ns != "" {
		return table
	}
	table.Columns = append([]string{"NAMESPACE"}, table.Columns...)
	for i := range table.Rows {
		table.Rows[i] = append([]string{of(i)}, table.Rows[i]...)
	}
	return table
}

func (c rolloutCommands) show() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "show [name]",
		Short:   "Show how a rollout stands, with its steps and clusters.",
		Example: "vela rollout show gpu-v1-4-0-x7k2p",
		Args:    usageArgs(cobra.MaximumNArgs(1)),
	}
	addOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *rollouts, args []string) error {
		name, err := r.pick(ctx, args, "show", anyRollout)
		if err != nil {
			return err
		}
		return r.showRollout(ctx, name)
	}, c.needsRollout("show"))
}

// verbs are what the commands call what may be done to a rollout.
var verbs = map[fleet.Act]string{fleet.ActPause: "pause", fleet.ActUnpause: "resume", fleet.ActResume: "approve", fleet.ActTerminate: "terminate"}

func (r *rollouts) showRollout(ctx context.Context, name string) error {
	ro, err := fleet.GetRollout(ctx, r.hub, r.ns, name, true)
	if err != nil {
		return err
	}
	for i, act := range ro.May {
		ro.May[i] = fleet.Act(verbs[act])
	}
	if r.output != ui.FormatTable {
		return r.Print(r.output, ro, ui.Table{})
	}
	started := ago(cmp.Or(ro.Status.StartTime, ro.Metadata.CreationTimestamp)) + " ago"
	if ro.Spec.Invoker != nil {
		started += " by " + ro.Spec.Invoker.User
	}
	paused := ""
	if ro.Spec.Paused {
		paused = "yes"
	}
	parent := ""
	if ro.Status.Parent != nil {
		parent = "rollout " + ro.Status.Parent.Name
	}
	facts := [][2]string{{"Name", ro.Metadata.Name}, {"Target", targetOf(ro)}, {"Status", phaseOf(ro)}, {"Message", ro.Status.Message}, {"Paused", paused},
		{"Clusters", countsOf(ro.Status.Counts)}, {"Strategy", strategyOf(ro)}, {"Started", started}, {"Started from", parent}, {"Waits for approval", strings.Join(ro.Waiting(), ", ")}}
	for _, act := range ro.May {
		facts = append(facts, [2]string{"To " + string(act), "vela rollout " + string(act) + " " + ro.Metadata.Name + r.inNamespace()})
	}
	r.facts(facts)
	if err := r.section("Steps", stepTable(ro)); err != nil {
		return err
	}
	if err := r.section("Clusters", clusterTable(ro)); err != nil {
		return err
	}
	children := ui.Table{Columns: []string{"ROLLOUT", "STEP", "TARGET", "STATUS", "CLUSTERS", "MESSAGE"}}
	for _, k := range ro.Status.Children {
		children.Rows = append(children.Rows, []string{k.Name, k.Step, targetNames([]v1beta1.ClusterRolloutTarget{{Name: k.Blueprint, Revision: k.Revision}}),
			string(k.Phase), countsOf(k.Counts), k.Message})
	}
	return r.section("Rollouts it started", children)
}

// facts says each that is known on a line of its own.
func (r *rollouts) facts(of [][2]string) {
	width := 0
	for _, f := range of {
		if f[1] != "" {
			width = max(width, len(f[0]))
		}
	}
	for _, f := range of {
		if f[1] != "" {
			_, _ = fmt.Fprintf(r.Out, "%-*s  %s\n", width+1, f[0]+":", util.SanitizeTerminalLine(f[1]))
		}
	}
}

func (r *rollouts) section(title string, table ui.Table) error {
	if len(table.Rows) == 0 {
		return nil
	}
	_, _ = fmt.Fprintf(r.Out, "\n%s\n", title)
	return r.Print(ui.FormatTable, nil, table)
}

// inNamespace is the flag that a command to run next needs.
func (r *rollouts) inNamespace() string {
	if r.ns == types.DefaultKubeVelaNS {
		return ""
	}
	return " -n " + r.ns
}

func countsOf(n *v1beta1.ClusterRolloutCounts) string {
	if n == nil {
		return ""
	}
	out := fmt.Sprintf("%d of %d updated", n.Updated, n.Total)
	if n.Failed > 0 {
		out += fmt.Sprintf(", %d failed", n.Failed)
	}
	if n.PutBack > 0 {
		out += fmt.Sprintf(", %d put back", n.PutBack)
	}
	return out
}

func stepTable(ro *fleet.Rollout) ui.Table {
	table := ui.Table{Columns: []string{"STEP", "TYPE", "STATUS", "MESSAGE"}}
	steps := ro.Status.Steps
	if len(steps) == 0 && ro.Spec.Workflow != nil {
		steps = ro.Spec.Workflow.Steps
	}
	type stands struct{ phase, message string }
	of := map[string]stands{}
	if ro.Status.Workflow != nil {
		for _, s := range ro.Status.Workflow.Steps {
			of[s.Name] = stands{string(s.Phase), s.Message}
			for _, sub := range s.SubStepsStatus {
				of[s.Name+"/"+sub.Name] = stands{string(sub.Phase), sub.Message}
			}
		}
	}
	add := func(shown, key string, step fleet.StepBase) {
		at := of[key]
		table.Rows = append(table.Rows, []string{shown, step.Type, at.phase, at.message})
	}
	for _, s := range steps {
		add(s.Name, s.Name, s.StepBase)
		for _, sub := range s.SubSteps {
			add("  "+sub.Name, s.Name+"/"+sub.Name, sub)
		}
	}
	return table
}

func clusterTable(ro *fleet.Rollout) ui.Table {
	table := ui.Table{Columns: []string{"CLUSTER", "STEP", "FROM", "TO", "STATUS", "MESSAGE"}}
	blueprint := ""
	if t := ro.Spec.TargetBlueprint; t != nil {
		blueprint = t.Name
	}
	for _, c := range ro.Status.Clusters {
		table.Rows = append(table.Rows, []string{c.Name, c.Step, versionOf(blueprint, c.From), versionOf(blueprint, c.To), clusterStands(c), c.Message})
	}
	return table
}

func clusterStands(c v1beta1.ClusterRolloutCluster) string {
	out := string(c.Status)
	switch {
	case c.PutBack:
		out += ", put back"
	case c.Replacement != "":
		out += ", replaced by " + c.Replacement
	}
	return out
}

func (c rolloutCommands) approve() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "approve [name]",
		Short: "Approve a step that waits for it.",
		Long: "Let a rollout go on past a step that waits for approval. Where several wait, --step says which. " +
			"To let a rollout go on that was paused, use `vela rollout resume`.",
		Example: "vela rollout approve gpu-v1-4-0-x7k2p\nvela rollout approve gpu-v1-4-0-x7k2p --step check-eu --wait",
		Args:    usageArgs(cobra.MaximumNArgs(1)),
	}
	step := cmd.Flags().String(FlagStep, "", "the step to approve")
	wait := addWaitFlags(cmd)
	return c.ready(cmd, func(ctx context.Context, r *rollouts, args []string) error {
		// A list leaves out the steps, and one that waits for approval is Paused.
		name, err := r.pick(ctx, args, "approve", func(ro *fleet.Rollout) bool { return ro.Status.Phase == v1beta1.RolloutPaused })
		if err != nil {
			return err
		}
		ro, err := fleet.GetRollout(ctx, r.hub, r.ns, name, false)
		if err != nil {
			return err
		}
		chosen, err := r.stepToApprove(ctx, ro, *step)
		if err != nil {
			return err
		}
		if err := fleet.ActOnRollout(ctx, r.hub, r.ns, name, fleet.ActResume, chosen); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(r.Out, "Step %s of rollout %s approved.\n", chosen, name)
		return r.waitFor(ctx, wait, name, false)
	}, wait.check, notEmpty(cmd, FlagStep), c.needsRollout("approve"))
}

func (r *rollouts) stepToApprove(ctx context.Context, ro *fleet.Rollout, step string) (string, error) {
	name, waiting := ro.Metadata.Name, ro.Waiting()
	switch {
	case ro.Over():
		return "", overError(ro)
	case len(waiting) == 0:
		why := fmt.Sprintf("no step of rollout %s waits for approval", name)
		for _, k := range ro.Children {
			if len(k.Waiting()) > 0 {
				return "", fmt.Errorf("%s, but one it started does: `vela rollout approve %s%s`", why, k.Metadata.Name, r.inNamespace())
			}
		}
		if ro.Spec.Paused {
			why += fmt.Sprintf(": it is paused, see `vela rollout resume %s%s`", name, r.inNamespace())
		}
		return "", errors.New(why)
	case step != "" && !slices.Contains(waiting, step):
		return "", fmt.Errorf("step %s of rollout %s does not wait for approval: %s", step, name, theyWait(waiting))
	case step != "":
		return step, nil
	case len(waiting) == 1:
		return waiting[0], nil
	}
	of := make([]ui.Option, len(waiting))
	for i, w := range waiting {
		of[i].Value = w
	}
	return r.Pick(ctx, "step", "several wait for approval, name one with --step: "+strings.Join(waiting, ", "), of)
}

func theyWait(steps []string) string {
	if len(steps) == 1 {
		return steps[0] + " does"
	}
	return strings.Join(steps, ", ") + " do"
}

func overError(ro *fleet.Rollout) error {
	return fmt.Errorf("rollout %s is over: %s", ro.Metadata.Name, ro.Status.Phase)
}

func (c rolloutCommands) pause() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "pause [name]",
		Short:   "Keep a rollout from doing more.",
		Long:    "Keep a rollout from updating more clusters until `vela rollout resume`. Those it is updating already go on.",
		Example: "vela rollout pause gpu-v1-4-0-x7k2p",
		Args:    usageArgs(cobra.MaximumNArgs(1)),
	}
	return c.ready(cmd, func(ctx context.Context, r *rollouts, args []string) error {
		ro, err := r.chosen(ctx, args, "pause", func(ro *fleet.Rollout) bool {
			return underWay(ro) && !ro.Spec.Paused && ro.Status.Phase != v1beta1.RolloutRollingBack
		})
		switch {
		case err != nil:
			return err
		case ro.Status.Phase == v1beta1.RolloutRollingBack:
			return fmt.Errorf("rollout %s is being undone, which can't be paused", ro.Metadata.Name)
		}
		if err := fleet.ActOnRollout(ctx, r.hub, r.ns, ro.Metadata.Name, fleet.ActPause, ""); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(r.Out, "Rollout %s paused.\n", ro.Metadata.Name)
		return nil
	}, c.needsRollout("pause"))
}

// chosen is the rollout that args names, or that is picked, where it is not over.
func (r *rollouts) chosen(ctx context.Context, args []string, verb string, fits func(*fleet.Rollout) bool) (*fleet.Rollout, error) {
	name, err := r.pick(ctx, args, verb, fits)
	if err != nil {
		return nil, err
	}
	ro, err := fleet.GetRollout(ctx, r.hub, r.ns, name, false)
	if err != nil {
		return nil, err
	}
	if ro.Over() {
		return nil, overError(ro)
	}
	return ro, nil
}

func (c rolloutCommands) resume() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "resume [name]",
		Short:   "Let a paused rollout go on.",
		Long:    "Let a rollout go on that `vela rollout pause` paused. It approves nothing: a step that waits for approval takes `vela rollout approve`.",
		Example: "vela rollout resume gpu-v1-4-0-x7k2p --wait",
		Args:    usageArgs(cobra.MaximumNArgs(1)),
	}
	wait := addWaitFlags(cmd)
	return c.ready(cmd, func(ctx context.Context, r *rollouts, args []string) error {
		ro, err := r.chosen(ctx, args, "resume", func(ro *fleet.Rollout) bool { return underWay(ro) && ro.Spec.Paused })
		if err != nil {
			return err
		}
		name := ro.Metadata.Name
		if !ro.Spec.Paused {
			switch waiting := ro.Waiting(); len(waiting) {
			case 0:
				return fmt.Errorf("rollout %s is not paused", name)
			case 1:
				return fmt.Errorf("rollout %s is not paused: step %s waits for approval, see `vela rollout approve %s%s`", name, waiting[0], name, r.inNamespace())
			default:
				return fmt.Errorf("rollout %s is not paused: steps %s wait for approval, see `vela rollout approve %s%s`", name, strings.Join(waiting, ", "), name, r.inNamespace())
			}
		}
		if err := fleet.ActOnRollout(ctx, r.hub, r.ns, name, fleet.ActUnpause, ""); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(r.Out, "Rollout %s resumed.\n", name)
		return r.waitFor(ctx, wait, name, false)
	}, wait.check, c.needsRollout("resume"))
}

func (c rolloutCommands) terminate() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "terminate [name]",
		Short:   "End a rollout, and leave each cluster on the version it is on.",
		Long:    "End a rollout where it stands. Clusters it has updated stay on the new version, and the rest on the version they are on.",
		Example: "vela rollout terminate gpu-v1-4-0-x7k2p --yes",
		Args:    usageArgs(cobra.MaximumNArgs(1)),
	}
	wait := addWaitFlags(cmd)
	return c.ready(cmd, func(ctx context.Context, r *rollouts, args []string) error {
		ro, err := r.chosen(ctx, args, "terminate", underWay)
		if err != nil {
			return err
		}
		name := ro.Metadata.Name
		if err := r.Confirm(ctx, fmt.Sprintf("Terminate rollout %s? Clusters stay on the version they are on.", name), ""); err != nil {
			return err
		}
		if err := fleet.ActOnRollout(ctx, r.hub, r.ns, name, fleet.ActTerminate, ""); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(r.Out, "Rollout %s is to end.\n", name)
		return r.waitFor(ctx, wait, name, true)
	}, wait.check, c.needsRollout("terminate"))
}

func (c rolloutCommands) strategy() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "strategy",
		Short: "See the strategies that rollouts can go by.",
		Args:  usageArgs(cobra.NoArgs),
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	list := &cobra.Command{Use: "list", Aliases: []string{"ls"}, Short: "List rollout strategies.", Example: "vela rollout strategy list", Args: usageArgs(cobra.NoArgs)}
	addOutputFlag(list)
	addAllNamespacesFlag(list)
	show := &cobra.Command{Use: "show [name]", Short: "Show a rollout strategy, with its steps and the rollouts that go by it.",
		Example: "vela rollout strategy show canary", Args: usageArgs(cobra.MaximumNArgs(1))}
	addOutputFlag(show)
	cmd.AddCommand(c.ready(list, func(ctx context.Context, r *rollouts, _ []string) error {
		all, err := fleet.ListStrategies(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		table := ui.Table{Columns: []string{"NAME", "DESCRIPTION", "STEPS", "ROLLOUTS", "LAST USED"}, Empty: r.none("rollout strategies")}
		for _, s := range all {
			table.Rows = append(table.Rows, []string{s.Metadata.Name, s.Description, fmt.Sprint(len(s.Steps)), fmt.Sprint(s.Rollouts), ago(s.LastUsed)})
		}
		return r.Print(r.output, all, r.withNamespaces(table, func(i int) string { return all[i].Metadata.Namespace }))
	}), c.ready(show, func(ctx context.Context, r *rollouts, args []string) error {
		name := ""
		if len(args) > 0 {
			name = args[0]
		} else {
			of, err := r.strategies(ctx)
			if err != nil {
				return err
			}
			if name, err = r.Pick(ctx, "rollout strategy", "vela rollout strategy show <name>", of); err != nil {
				return err
			}
		}
		s, err := fleet.GetStrategy(ctx, r.hub, r.ns, name)
		if err != nil {
			return err
		}
		if r.output != ui.FormatTable {
			return r.Print(r.output, s, ui.Table{})
		}
		r.facts([][2]string{{"Name", s.Metadata.Name}, {"Description", s.Description}, {"Rollouts", fmt.Sprint(s.Rollouts)}, {"Last used", ago(s.LastUsed)},
			{"Running", strings.Join(s.Running, ", ")}, {"Yet to start", strings.Join(s.Waiting, ", ")}})
		steps := ui.Table{Columns: []string{"STEP", "TYPE", "AFTER"}}
		for _, st := range s.Steps {
			steps.Rows = append(steps.Rows, []string{st.Name, st.Type, strings.Join(st.DependsOn, ", ")})
			for _, sub := range st.SubSteps {
				steps.Rows = append(steps.Rows, []string{"  " + sub.Name, sub.Type, strings.Join(sub.DependsOn, ", ")})
			}
		}
		return r.section("Steps", steps)
	}, c.needs("rollout strategy", "vela rollout strategy show <name>")))
	return cmd
}

// strategies are those to pick from.
func (r *rollouts) strategies(ctx context.Context) ([]ui.Option, error) {
	all, err := fleet.ListStrategies(ctx, r.hub, r.ns)
	if err != nil {
		return nil, err
	}
	out := make([]ui.Option, len(all))
	for i, s := range all {
		out[i] = ui.Option{Value: s.Metadata.Name, Note: s.Description}
	}
	return out, nil
}

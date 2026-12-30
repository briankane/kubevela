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
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
)

const flagFile = "file"

// specCommands builds the commands of what is written as a whole: planes and blueprints, which are then published a version at a
// time, and pools and shared infrastructure, which are set up as they are written.
type specCommands struct {
	fleetCommands
	kind fleet.Kind
}

func (c specCommands) group(order, short, long, example string, of ...*cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use: string(c.kind), Short: short, Long: long, Example: example,
		Annotations: map[string]string{types.TagCommandType: types.TypePlatform, types.TagCommandOrder: order},
		Args:        usageArgs(cobra.NoArgs),
		RunE:        func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.SetOut(c.streams.Out)
	cmd.SetErr(c.streams.ErrOut)
	cmd.AddCommand(of...)
	return cmd
}

// ready is that of fleetCommands. What is part of `vela cluster` does without the cluster gateway that it looks for.
func (c specCommands) ready(cmd *cobra.Command, run func(context.Context, *fleetRun, []string) error, checks ...func([]string) error) *cobra.Command {
	if fleet.Versioned(c.kind) {
		return c.fleetCommands.ready(cmd, run, checks...)
	}
	return managedClusterCommands{c.fleetCommands}.managing(cmd, run, checks...)
}

// verb is a command of one of a kind.
func (c specCommands) verb(use, short, long, example string) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Long: long, Example: example, Args: usageArgs(cobra.MaximumNArgs(1))}
}

func specResource(of fleet.Kind) string {
	if of == fleet.KindShared {
		return "sharedinfrastructures"
	}
	return "cluster" + string(of) + "s"
}

// commandOf is what the commands of a kind come after `vela`.
func commandOf(of fleet.Kind) string {
	if of == fleet.KindPool {
		return "cluster pool"
	}
	if of == fleet.KindShared {
		return "cluster shared"
	}
	return string(of)
}

// notPublished is what to add to a question or an answer about what waits to be published.
func notPublished(of fleet.Kind, says string) string {
	if fleet.Versioned(of) {
		return says
	}
	return ""
}

func (c specCommands) resource() string { return specResource(c.kind) }

// toChange is something of a kind with every value, which only whoever may change it is given. The rest of the command acts
// as them.
func (r *fleetRun) toChange(ctx context.Context, of fleet.Kind, name string) (*fleet.Spec, error) {
	is := &metav1.PartialObjectMetadata{TypeMeta: metav1.TypeMeta{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: resourceOf[of]}}
	if err := r.hub.Get(ctx, client.ObjectKey{Namespace: r.ns, Name: name}, is); !apierrors.IsNotFound(err) {
		if err := r.may(fleetNeed("patch", specResource(of), r.ns, name), fleetNeed("update", specResource(of), r.ns, name)); err != nil {
			return nil, err
		}
	}
	return fleet.GetSpec(ctx, r.hub, of, r.ns, name)
}

func (c specCommands) needsName(verb string) func([]string) error {
	return c.needs(string(c.kind), usageOf(c.kind, verb))
}

func usageOf(of fleet.Kind, verb string) string {
	return fmt.Sprintf("vela %s %s <name>", commandOf(of), verb)
}

// title is of and name to begin a sentence with.
func title(of fleet.Kind, name string) string {
	return strings.ToUpper(string(of[:1])) + string(of[1:]) + " " + name
}

// standing says how what is written differs from the newest version.
func standing(p fleet.Publication, version string) string {
	switch {
	case p.Problem != "":
		return p.Publishing + " not published"
	case p.Publishing != "":
		return "publishing " + p.Publishing
	case version == "":
		return "never published"
	case len(p.Changes) == 1:
		return "1 change"
	case len(p.Changes) > 1:
		return fmt.Sprintf("%d changes", len(p.Changes))
	}
	return ""
}

// pickSpec asks for the plane or the blueprint that args leaves out.
func (r *fleetRun) pickSpec(ctx context.Context, of fleet.Kind, args []string, verb string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	var options []ui.Option
	add := func(name, version string, p fleet.Publication) {
		options = append(options, ui.Option{Value: name, Note: strings.TrimSpace(version + "  " + standing(p, version))})
	}
	switch of {
	case fleet.KindPool, fleet.KindShared:
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if err != nil {
			return "", err
		}
		if of == fleet.KindPool {
			for _, p := range f.ShowPools() {
				options = append(options, ui.Option{Value: p.Metadata.Name, Note: poolSizeOf(p.Spec.Replicas, p.Spec.Autoscaling) + "  " + followed(p.Spec.Template.Spec.BlueprintRef)})
			}
			break
		}
		for _, s := range f.ShowAllShared() {
			options = append(options, ui.Option{Value: s.Metadata.Name, Note: sharedHealth(s)})
		}
	case fleet.KindPlane:
		all, err := fleet.ListPlanes(ctx, r.hub, r.ns)
		if err != nil {
			return "", err
		}
		for _, p := range all {
			add(p.Metadata.Name, p.Version, p.Unpublished)
		}
	default:
		all, err := fleet.ListBlueprints(ctx, r.hub, r.ns)
		if err != nil {
			return "", err
		}
		for _, b := range all {
			add(b.Metadata.Name, b.Version, b.Unpublished)
		}
	}
	return r.Pick(ctx, string(of), usageOf(of, verb), options)
}

// atVersion is the name and the version of name@version.
func atVersion(of fleet.Kind, arg string) (name, version string, err error) {
	name, version, versioned := strings.Cut(arg, "@")
	if name == "" || versioned && version == "" {
		return "", "", ui.Usagef("%q is not a %s, or one with its version as in %s@1.1.0", arg, of, "net")
	}
	return name, version, nil
}

// writingTo is r with its answers written to out.
func (r *fleetRun) writingTo(out io.Writer) *fleetRun {
	to := *r
	to.UI = &ui.UI{}
	*to.UI = *r.UI
	to.Out = out
	return &to
}

// changeTable is a row for each field that differs. values adds what each was and is.
func changeTable(all []fleet.SpecChange, values bool) ui.Table {
	out := ui.Table{Columns: []string{"PART", "NAME", "CHANGE", "FIELD"}}
	if values {
		out.Columns = append(out.Columns, "FROM", "TO")
	}
	add := func(from, to string, row ...string) {
		if values {
			row = append(row, from, to)
		}
		out.Rows = append(out.Rows, row)
	}
	// say is a value of a field, which none is where the kind of change is that there was none before, or is none now.
	say := func(v any, kind, none string) string {
		switch {
		case v != nil:
			return fmt.Sprint(v)
		case kind == none:
			return ""
		}
		return "(long)"
	}
	for _, c := range all {
		if len(c.Fields) == 0 {
			add("", "", c.Section, c.Name, c.Kind, "")
		}
		for _, f := range c.Fields {
			add(say(f.From, f.Kind, "added"), say(f.To, f.Kind, "removed"), c.Section, c.Name, f.Kind, f.Path)
		}
	}
	return out
}

// showChanges writes changes beside the answer, without what is set.
func (r *fleetRun) showChanges(heading string, all []fleet.SpecChange) error {
	return r.writingTo(r.ErrOut).section(heading, changeTable(all, false))
}

func (c specCommands) versions(rows func(ctx context.Context, r *fleetRun, name string) (any, ui.Table, error)) *cobra.Command {
	cmd := c.verb("versions [name]", fmt.Sprintf("List the published versions of a %s, the newest first.", c.kind), "", fmt.Sprintf("vela %s versions net", c.kind))
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "versions")
		if err != nil {
			return err
		}
		all, table, err := rows(ctx, r, name)
		if err != nil {
			return err
		}
		table.Empty = title(c.kind, name) + " has no published version."
		return r.Print(r.output, all, table)
	}, c.needsName("versions"))
}

func (c specCommands) diff() *cobra.Command {
	cmd := c.verb("diff [name]", fmt.Sprintf("Show what publishing a %s would change.", c.kind),
		"Show what has changed since the newest version, or between two versions. What a value was and is now is left out, since it can "+
			"be a password: --values shows them, to whoever may change the "+string(c.kind)+", with (long) for one that does not fit a line.",
		fmt.Sprintf("vela %[1]s diff net\nvela %[1]s diff net --from 1.0.0 --to 1.1.0 --values", c.kind))
	from := cmd.Flags().String("from", "", "the version to compare; the newest if left out")
	to := cmd.Flags().String("to", "", "the version to compare it with; what is written now if left out")
	values := cmd.Flags().Bool("values", false, "show what each value was and is")
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "diff")
		if err != nil {
			return err
		}
		d, err := fleet.DiffSpec(ctx, r.hub, c.kind, r.ns, name, *from, *to, *values)
		if err != nil {
			return err
		}
		table := changeTable(d.Changes, *values)
		if table.Empty = "Nothing has changed since version " + d.From + "."; d.To != "" {
			table.Empty = fmt.Sprintf("Nothing differs between versions %s and %s.", d.From, d.To)
		}
		return r.Print(r.output, d.Changes, table)
	}, notEmpty(cmd, "from"), notEmpty(cmd, "to"), c.needsName("diff"))
}

func addFileFlag(cmd *cobra.Command, what string) *string {
	return cmd.Flags().StringP(flagFile, "f", "", "a YAML file of "+what+", or - for stdin")
}

// needsFile is an error where there is neither a file nor somebody to write one.
func (c specCommands) needsFile(verb string, file *string) func([]string) error {
	return func([]string) error {
		if *file == "" && !NewUI(c.streams).Interactive() {
			return ui.Usagef("a file is required: vela %s %s -f <file>", commandOf(c.kind), verb)
		}
		return nil
	}
}

func (c specCommands) edit() *cobra.Command {
	c.writing("update", c.resource())
	cmd := c.verb("edit [name]", fmt.Sprintf("Change what the next version of a %s is to be.", c.kind),
		"Change what the next version is to be, in $EDITOR or from a file. What is saved is not published, and no cluster changes.",
		fmt.Sprintf("vela %[1]s edit net\nvela %[1]s edit -f net.yaml --yes", c.kind))
	file := addFileFlag(cmd, "the whole "+string(c.kind))
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		if *file != "" {
			return r.editFrom(ctx, c.kind, args, *file)
		}
		name, err := r.pickSpec(ctx, c.kind, args, "edit")
		if err != nil {
			return err
		}
		was, err := r.toChange(ctx, c.kind, name)
		if err != nil {
			return err
		}
		start, err := r.asFile(c.kind, name, was.Spec)
		if err != nil {
			return err
		}
		saved, err := r.inEditor(ctx, name, start, func(raw []byte) error {
			to, err := r.readSpec(c.kind, name, raw)
			if err != nil {
				return err
			}
			r.onlySpec(to)
			return r.saveSpec(ctx, c.kind, name, was, to.is, title(c.kind, name)+" saved, and not published.")
		})
		if err == nil && !saved {
			r.Notef("Nothing to change.")
		}
		return err
	}, notEmpty(cmd, flagFile), c.needsFile("edit", file))
}

// onlySpec says what of a file is left out of an edit.
func (r *fleetRun) onlySpec(f *specFile) {
	if len(f.Metadata.Labels)+len(f.Metadata.Annotations) > 0 {
		r.Notef("The file's labels and annotations are left out: an edit is of the spec.")
	}
}

func (r *fleetRun) editFrom(ctx context.Context, of fleet.Kind, args []string, file string) error {
	raw, err := r.readFile(file)
	if err != nil {
		return err
	}
	to, err := r.readSpec(of, strings.Join(args, ""), raw)
	if err != nil {
		return err
	}
	name := to.Metadata.Name
	was, err := r.toChange(ctx, of, name)
	if err != nil {
		return err
	}
	r.onlySpec(to)
	return r.askToSave(ctx, of, name, was, to.is, fmt.Sprintf("Save this as %s %s? It is not published.", of, name), title(of, name)+" saved, and not published.")
}

// askToSave shows what to changes, once KubeVela would take it, and saves it if that is agreed to.
func (r *fleetRun) askToSave(ctx context.Context, of fleet.Kind, name string, was *fleet.Spec, to any, question, says string) error {
	kept, err := fleet.SetSpec(ctx, r.hub, of, r.ns, name, was.State, to, client.DryRunAll)
	if err != nil {
		return err
	}
	if (&fleet.Spec{Spec: kept, Published: was.Spec}).AsPublished() {
		r.Notef("Nothing to change.")
		return nil
	}
	if err := r.showChanges("It changes", fleet.SpecChanges(was.Spec, kept, false)); err != nil {
		return err
	}
	if err := r.Confirm(ctx, question, ""); err != nil {
		return err
	}
	return r.saveSpec(ctx, of, name, was, to, says)
}

func (r *fleetRun) saveSpec(ctx context.Context, of fleet.Kind, name string, was *fleet.Spec, to any, says string) error {
	kept, err := fleet.SetSpec(ctx, r.hub, of, r.ns, name, was.State, to)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(r.Out, says)
	if !fleet.Versioned(of) {
		return nil
	}
	now := fleet.Spec{Spec: kept, Published: was.Published}
	if now.AsPublished() {
		r.Notef("It is as version %s again.", was.Newest)
		return nil
	}
	if was.Published != nil {
		if err := r.showChanges("Publishing it would change, since "+was.Newest, fleet.SpecChanges(was.Published, kept, false)); err != nil {
			return err
		}
	}
	r.toPublish(of, name, was.Newest)
	return nil
}

func (r *fleetRun) toPublish(of fleet.Kind, name, newest string) {
	r.Notef("To publish it: vela %s publish %s --version %s%s", of, name, fleet.NextVersion(newest), r.inNamespace())
}

// createSpec makes a plane or a blueprint, once that is agreed to.
func (r *fleetRun) createSpec(ctx context.Context, of fleet.Kind, at metav1.ObjectMeta, spec any) error {
	if err := r.may(fleetNeed("create", specResource(of), r.ns, "")); err != nil {
		return err
	}
	if err := r.newSpec(ctx, of, at, spec, client.DryRunAll); err != nil {
		return err
	}
	if err := r.Confirm(ctx, fmt.Sprintf("Create %s %s?", of, at.Name)+notPublished(of, " It is not published."), ""); err != nil {
		return err
	}
	return r.newSpec(ctx, of, at, spec)
}

// newSpec makes a plane or a blueprint and, unless it is only tried, says so.
func (r *fleetRun) newSpec(ctx context.Context, of fleet.Kind, at metav1.ObjectMeta, spec any, opts ...client.CreateOption) error {
	at = metav1.ObjectMeta{Namespace: r.ns, Name: at.Name, Labels: at.Labels, Annotations: at.Annotations}
	err := fleet.CreateSpec(ctx, r.hub, of, at, spec, opts...)
	if apierrors.IsAlreadyExists(err) {
		return errors.Errorf("there is a %s %s in %s already: vela %s edit %s%s", of, at.Name, r.ns, commandOf(of), at.Name, r.inNamespace())
	}
	if err != nil || len(opts) > 0 {
		return err
	}
	if !fleet.Versioned(of) {
		_, _ = fmt.Fprintf(r.Out, "%s created.\n", title(of, at.Name))
		r.Notef("To see how it stands: vela %s show %s%s", commandOf(of), at.Name, r.inNamespace())
		return nil
	}
	_, _ = fmt.Fprintf(r.Out, "%s created, and not published.\n", title(of, at.Name))
	r.toPublish(of, at.Name, "")
	return nil
}

func (r *fleetRun) createFrom(ctx context.Context, of fleet.Kind, args []string, file string) error {
	raw, err := r.readFile(file)
	if err != nil {
		return err
	}
	made, err := r.readSpec(of, strings.Join(args, ""), raw)
	if err != nil {
		return err
	}
	return r.createSpec(ctx, of, made.Metadata, made.is)
}

func (c specCommands) publish() *cobra.Command {
	c.writing("update", c.resource())
	cmd := c.verb("publish [name]", fmt.Sprintf("Publish what is written as a version of a %s.", c.kind),
		"Publish what is written as a version, which can't be changed afterwards. What changes is shown first, and asked about unless --yes. "+
			"No cluster moves to it until a rollout does that.",
		fmt.Sprintf("vela %[1]s publish net\nvela %[1]s publish net --version 1.2.0 --wait --yes", c.kind))
	version := cmd.Flags().String("version", "", "the version to publish, such as 1.2.0")
	wait := &waitFlags{}
	cmd.Flags().BoolVar(&wait.on, "wait", false, "wait until it is published, or KubeVela says why it can't be")
	cmd.Flags().DurationVar(&wait.timeout, "timeout", 0, "how long to --wait, such as 1m; no limit if left out")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "publish")
		if err != nil {
			return err
		}
		is, err := r.toChange(ctx, c.kind, name)
		if err != nil {
			return err
		}
		if *version == "" {
			next := fleet.NextVersion(is.Newest)
			said, err := r.Fill(ctx, []ui.Field{{Name: "version", Title: "Version", Kind: ui.KindString, Default: next, Check: func(v any) error {
				_, err := fleet.PublishVersion(fmt.Sprint(v))
				return err
			}}}, nil)
			if err != nil {
				return err
			}
			if *version = next; said["version"] != nil {
				*version = fmt.Sprint(said["version"])
			}
		}
		if *version, err = fleet.PublishVersion(*version); err != nil {
			return err
		}
		return r.publishSpec(ctx, c.kind, name, *version, is, wait)
	}, notEmpty(cmd, "version"), wait.check, c.needsName("publish"), func([]string) error {
		if *version != "" {
			_, err := fleet.PublishVersion(*version)
			return fleetError(err)
		}
		if !NewUI(c.streams).Interactive() {
			return ui.Usagef("a version is required: vela %s publish <name> --version <version>", c.kind)
		}
		return nil
	})
}

func (r *fleetRun) publishSpec(ctx context.Context, of fleet.Kind, name, version string, is *fleet.Spec, wait *waitFlags) error {
	if _, err := fleet.PublishSpec(ctx, r.hub, of, r.ns, name, version, is.State, client.DryRunAll); err != nil {
		return err
	}
	switch {
	case is.Published == nil:
	case is.AsPublished():
		r.Notef("Nothing has changed since version %s.", is.Newest)
	default:
		if err := r.showChanges("Changes since "+is.Newest, fleet.SpecChanges(is.Published, is.Spec, false)); err != nil {
			return err
		}
	}
	loose := ui.Table{Columns: []string{"DEFINITION", "KIND", "USED BY"}}
	for _, d := range is.Definitions {
		if d.Latest {
			loose.Rows = append(loose.Rows, []string{d.Name, d.Kind, strings.Join(d.UsedBy, ", ")})
		}
	}
	if err := r.writingTo(r.ErrOut).section("Not kept at a version, so a later one can change what this sets up", loose); err != nil {
		return err
	}
	r.Notef("A published version can't be changed.")
	if err := r.Confirm(ctx, fmt.Sprintf("Publish %s %s as %s?", of, name, version), ""); err != nil {
		return err
	}
	if _, err := fleet.PublishSpec(ctx, r.hub, of, r.ns, name, version, is.State); err != nil {
		return err
	}
	again := []ui.Arg{{Value: name}, {Flag: "--version", Value: version}}
	if wait.on {
		again = append(again, ui.Arg{Flag: "--wait"})
	}
	if wait.timeout > 0 {
		again = append(again, ui.Arg{Flag: "--timeout", Value: wait.timeout.String()})
	}
	r.repeat(of, "publish", again...)
	if wait.on {
		if err := r.published(ctx, of, name, version, wait.timeout); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(r.Out, "%s %s published.\n", title(of, name), version)
	} else {
		_, _ = fmt.Fprintf(r.Out, "KubeVela is to publish %s %s %s.\n", of, name, version)
		r.Notef("To see how it stands: vela %s show %s%s", of, name, r.inNamespace())
	}
	if of == fleet.KindBlueprint {
		r.Notef("To roll it out: vela rollout start %s --to %s%s", name, version, r.inNamespace())
	}
	return nil
}

// repeat says how to do the same again in a script.
func (r *fleetRun) repeat(of fleet.Kind, verb string, args ...ui.Arg) {
	if r.inNamespace() != "" {
		args = append(args, ui.Arg{Flag: "-n", Value: r.ns})
	}
	r.Repeat(fmt.Sprintf("vela %s %s", commandOf(of), verb), append(args, ui.Arg{Flag: "--yes"})...)
}

// published waits until a version is there, or KubeVela says why it can't be.
func (r *fleetRun) published(ctx context.Context, of fleet.Kind, name, version string, timeout time.Duration) error {
	ctx, leave := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer leave()
	within := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		within, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	problem, lost := "", 0
	line := ui.Line{Name: string(of) + " " + name + " " + version, Mark: ui.MarkRunning, State: "publishing"}
	err := r.Watch(within, rolloutPollInterval, func(ctx context.Context) ([]ui.Line, bool, error) {
		there, why, err := fleet.Publishing(ctx, r.hub, of, r.ns, name, version)
		var gone *fleet.NotFoundError
		switch {
		case err != nil:
			if lost++; lost >= lostReads || ctx.Err() != nil || errors.As(err, &gone) || apierrors.IsForbidden(err) || apierrors.IsUnauthorized(err) {
				return nil, false, err
			}
		case there:
			lost, line.Mark, line.State = 0, ui.MarkDone, "published"
		case why != "":
			problem, line.Mark, line.State, line.Note = why, ui.MarkFailed, "not published", why
		default:
			lost = 0
		}
		return []ui.Line{line}, there || problem != "", nil
	})
	still := fmt.Sprintf("KubeVela goes on: `vela %s show %s%s`", of, name, r.inNamespace())
	switch {
	case ctx.Err() != nil:
		return errors.Errorf("stopped waiting for %s %s %s: %s", of, name, version, still)
	case within.Err() != nil:
		return errors.Errorf("%s %s %s is not published after %s: %s", of, name, version, timeout, still)
	case err != nil:
		return err
	case problem != "":
		return errors.Errorf("%s %s %s is not published: %s", of, name, version, problem)
	}
	return nil
}

func (c specCommands) discard() *cobra.Command {
	c.writing("update", c.resource())
	cmd := c.verb("discard [name]", "Go back to the newest version.",
		"Drop what has changed since the newest version. The versions stay as they are.", fmt.Sprintf("vela %s discard net --yes", c.kind))
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "discard")
		if err != nil {
			return err
		}
		is, err := r.toChange(ctx, c.kind, name)
		if err != nil {
			return err
		}
		switch {
		case is.Published == nil:
			return errors.Errorf("%s %s has no published version to go back to", c.kind, name)
		case is.AsPublished():
			r.Notef("Nothing has changed since version %s.", is.Newest)
			return nil
		}
		if _, err := fleet.DiscardSpec(ctx, r.hub, c.kind, r.ns, name, is.State, client.DryRunAll); err != nil {
			return err
		}
		if err := r.showChanges("Changes since "+is.Newest+", which will be lost", fleet.SpecChanges(is.Published, is.Spec, false)); err != nil {
			return err
		}
		if err := r.Confirm(ctx, fmt.Sprintf("Put %s %s back to version %s?", c.kind, name, is.Newest), ""); err != nil {
			return err
		}
		if _, err := fleet.DiscardSpec(ctx, r.hub, c.kind, r.ns, name, is.State); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(r.Out, "%s is as version %s again.\n", title(c.kind, name), is.Newest)
		r.repeat(c.kind, "discard", ui.Arg{Value: name})
		return nil
	}, c.needsName("discard"))
}

func (c specCommands) remove() *cobra.Command {
	c.writing("delete", c.resource())
	cmd := c.verb("delete [name]", fmt.Sprintf("Delete a %s and its versions.", c.kind),
		fmt.Sprintf("Delete a %s and every version of it. It is refused where a cluster, a pool, a rollout under way or a blueprint uses it. ", c.kind)+
			"Older versions of blueprints that need it can't be given to a cluster afterwards, and --yes does not agree to that: it takes --break-versions.",
		fmt.Sprintf("vela %s delete net --yes", c.kind))
	breaks := cmd.Flags().Bool("break-versions", false, "go ahead though older versions of blueprints need it")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "delete")
		if err != nil {
			return err
		}
		gone, err := fleet.Removing(ctx, r.hub, c.kind, r.ns, name)
		if err != nil {
			return err
		}
		if len(gone.Breaks) > 0 {
			r.Notef("These versions of blueprints need it, and can't be given to a cluster without it: %s", strings.Join(gone.Breaks, ", "))
			if !*breaks {
				return ui.Usagef("to delete it all the same, add --break-versions")
			}
		}
		var needs []assume.Need
		for _, rev := range gone.Revisions() {
			needs = append(needs, fleetNeed("delete", "cluster"+string(c.kind)+"revisions", r.ns, rev))
		}
		if err := r.may(append(needs, fleetNeed("delete", c.resource(), r.ns, name))...); err != nil {
			return err
		}
		with := ""
		if len(gone.Versions) > 0 {
			with = "version"
			if len(gone.Versions) > 1 {
				with += "s"
			}
			with += " " + strings.Join(gone.Versions, ", ")
		}
		question := fmt.Sprintf("Delete %s %s?", c.kind, name)
		says := title(c.kind, name) + " deleted."
		if with != "" {
			question = fmt.Sprintf("Delete %s %s, with its %s?", c.kind, name, with)
			says = fmt.Sprintf("%s deleted, with its %s.", title(c.kind, name), with)
		}
		if err := r.Confirm(ctx, question, ""); err != nil {
			return err
		}
		if err := gone.Remove(ctx, r.hub); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(r.Out, says)
		again := []ui.Arg{{Value: name}}
		if *breaks {
			again = append(again, ui.Arg{Flag: "--break-versions"})
		}
		r.repeat(c.kind, "delete", again...)
		return nil
	}, c.needsName("delete"))
}

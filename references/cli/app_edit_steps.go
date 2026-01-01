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
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	wftypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/appedit"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// stepFlags are what the commands that add or edit a step of an Application's workflow take.
type stepFlags struct {
	partFlags
	condition, timeout, group string
	at                        appedit.Place
}

func (f *stepFlags) addTo(flags *pflag.FlagSet) {
	flags.StringVar(&f.condition, "if", "", `run the step only where this holds, such as 'status.deploy.failed'; '' for always`)
	flags.StringVar(&f.timeout, "timeout", "", "how long the step may take, such as 10m; '' for as long as it needs")
	f.values.AddTo(flags)
}

func (f *stepFlags) addPlaceTo(flags *pflag.FlagSet) {
	flags.BoolVar(&f.at.First, "first", false, "put the step ahead of the others")
	flags.StringVar(&f.at.Before, "before", "", "the step to put it ahead of")
	flags.StringVar(&f.at.After, "after", "", "the step to put it after")
}

var placeFlags = []string{"first", "before", "after"}

func (f *stepFlags) checkTimeout(bool) error {
	if f.timeout == "" {
		return nil
	}
	if d, err := time.ParseDuration(f.timeout); err != nil || d <= 0 {
		return ui.Usagef("--timeout %s is not a time such as 30s, 10m or 1h", f.timeout)
	}
	return nil
}

// checkPlace refuses more than one place, or an empty one.
func checkPlace(cmd *cobra.Command) func(bool) error {
	return func(bool) error {
		given := slices.DeleteFunc(slices.Clone(placeFlags), func(f string) bool { return !cmd.Flags().Changed(f) })
		if len(given) > 1 {
			return ui.Usagef("--%s and --%s can't go together", given[0], given[1])
		}
		if err := notEmpty(cmd, "before")(nil); err != nil {
			return err
		}
		return notEmpty(cmd, "after")(nil)
	}
}

// newWorkflowStepCommand has the commands that change the steps of an Application's workflow.
func newWorkflowStepCommand(c common.Args, streams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "step", Short: "Change the steps of an application's workflow.",
		Long: "Add, change, move and delete the steps of an application's workflow. An application without one is deployed by KubeVela itself: " +
			"its first step is added after a step that does the same."}
	const shows = "What changes is shown first, and applies at once, unless the application deploys only when it is published."

	add := &cobra.Command{Use: "add", Short: "Add a step to an application's workflow.",
		Long: "Add a step to an application's workflow, after those there are unless you say where. In a terminal it asks for what is left out, " +
			"with the form of the type. " + shows,
		Example: "vela workflow step add shop\nvela workflow step add shop approve --type suspend --before deploy-prod --yes\n" +
			"vela workflow step add shop tell --type notification --values slack.yaml --if status.deploy.failed --yes"}
	of := &stepFlags{}
	add.Flags().StringVar(&of.typ, "type", "", "the type of step, such as deploy")
	add.Flags().StringSliceVar(&of.dependsOn, "depends-on", nil, "the steps that it waits for")
	add.Flags().StringVar(&of.group, "group", "", "the group of steps to put it in, which is made if there is none")
	of.addTo(add.Flags())
	of.addPlaceTo(add.Flags())
	editsApp(add, c, streams, []string{"step"}, func(ctx context.Context, r *appEditor) error { return r.addStep(ctx, of) },
		of.needsType(add), func(bool) error { return notEmpty(add, "group")(nil) }, of.checkTimeout, checkPlace(add))

	edit := &cobra.Command{Use: "edit", Short: "Change a step of an application's workflow.",
		Long: "Change the parameters of a step, when it runs, or what it waits for. In a terminal, with nothing given, you pick what to change in the " +
			"form of its type. " + shows,
		Example: "vela workflow step edit shop tell\nvela workflow step edit shop deploy-prod --set parallelism=2 --yes\n" +
			"vela workflow step edit shop deploy-prod --timeout 15m --yes"}
	to := &stepFlags{}
	edit.Flags().StringSliceVar(&to.dependsOn, "depends-on", nil, "the steps that it waits for, in place of those it does now; '' for none")
	to.addTo(edit.Flags())
	editsApp(edit, c, streams, []string{"step"}, func(ctx context.Context, r *appEditor) error { return r.editStep(ctx, to) },
		func(interactive bool) error {
			if edit.Flags().Changed("if") || edit.Flags().Changed("timeout") {
				return nil
			}
			return to.needsChange(edit)(interactive)
		}, to.checkTimeout)

	moveTo := &cobra.Command{Use: "move", Short: "Change where a step comes in an application's workflow.",
		Long:    "Put a step at another place among the steps beside it. A step stays in its group. " + shows,
		Example: "vela workflow step move shop approve\nvela workflow step move shop approve --before deploy-prod --yes"}
	where := &stepFlags{}
	where.addPlaceTo(moveTo.Flags())
	editsApp(moveTo, c, streams, []string{"step"}, func(ctx context.Context, r *appEditor) error { return r.moveStep(ctx, where) },
		checkPlace(moveTo), func(interactive bool) error {
			if interactive || slices.ContainsFunc(placeFlags, moveTo.Flags().Changed) {
				return nil
			}
			return ui.Usagef("say where it goes: --first, --before <step> or --after <step>")
		})

	remove := &cobra.Command{Use: "delete", Short: "Delete a step of an application's workflow.",
		Long:    "Delete a step of an application's workflow, with those in it if it is a group. One that another step waits for or reads is not deleted.",
		Example: "vela workflow step delete shop approve\nvela workflow step delete shop approve --yes"}
	editsApp(remove, c, streams, []string{"step"}, func(ctx context.Context, r *appEditor) error { return r.deleteStep(ctx) })

	cmd.AddCommand(add, edit, moveTo, remove)
	return cmd
}

// newWorkflowEditCommand asks what to do to the steps, and goes on as the command of steps that does it.
func newWorkflowEditCommand(streams cmdutil.IOStreams, steps *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{Use: "edit [app]", Short: "Change the steps of an application's workflow, in a terminal.",
		Long:    "Pick what to do to the steps of an application's workflow, and which. A script says so with vela workflow step.",
		Example: "vela workflow edit shop",
		Args:    usageArgs(cobra.MaximumNArgs(1))}
	who := &acting{}
	who.addFlags(cmd)
	addNamespaceAndEnvArg(cmd)
	cmd.Flags().String("publish-version", "", "deploy the change as this version, for an application that deploys only when it is published")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		u := NewUI(streams)
		if !u.Interactive() {
			return ui.Usagef("this asks what to change, in a terminal. A script says so: %s add, edit, move or delete", steps.CommandPath())
		}
		verb, err := u.Menu(contextOf(cmd), "What to do", []ui.Option{
			{Value: "add", Label: "Add a Step"}, {Value: "edit", Label: "Change a Step"}, {Value: "move", Label: "Move a Step"}, {Value: "delete", Label: "Delete a Step"}})
		if err != nil {
			return err
		}
		does, _, err := steps.Find([]string{verb})
		if err != nil {
			return err
		}
		does.SetContext(contextOf(cmd))
		cmd.Flags().Visit(func(f *pflag.Flag) {
			if to := does.Flags().Lookup(f.Name); to != nil && err == nil && !to.Changed {
				err = does.Flags().Set(f.Name, f.Value.String())
			}
		})
		if err != nil {
			return err
		}
		return does.RunE(does, args)
	}
	return cmd
}

// openSteps refuses an Application whose steps can't be changed.
func (r *appEditor) openSteps() error {
	if err := appedit.CheckSteps(&r.app.Spec); err != nil {
		return fmt.Errorf("application %s can't be changed so: %w", r.app.Name, err)
	}
	return nil
}

func (r *appEditor) stepOptions() []ui.Option {
	var out []ui.Option
	if r.app.Spec.Workflow == nil {
		return nil
	}
	for _, s := range r.app.Spec.Workflow.Steps {
		out = append(out, ui.Option{Value: s.Name, Note: s.Type})
		for _, sub := range s.SubSteps {
			out = append(out, ui.Option{Value: sub.Name, Label: "  " + sub.Name, Note: sub.Type})
		}
	}
	return out
}

// step is the step that the command names, or that is picked.
func (r *appEditor) step(ctx context.Context) (*oamv1alpha1.WorkflowStepBase, error) {
	if err := r.openSteps(); err != nil {
		return nil, err
	}
	if appedit.Automatic(&r.app.Spec) {
		return nil, fmt.Errorf("application %s has no steps of its own: KubeVela deploys it by itself. To add one: vela workflow step add %s", r.app.Name, r.app.Name)
	}
	name, err := r.part(ctx, 1, "step", r.stepOptions())
	if err != nil {
		return nil, err
	}
	is, _, err := appedit.Step(&r.app.Spec, name)
	return is, err
}

func (r *appEditor) addStep(ctx context.Context, f *stepFlags) error {
	r.values = &f.values
	if err := r.openSteps(); err != nil {
		return err
	}
	add := func(spec *v1beta1.ApplicationSpec, s oamv1alpha1.WorkflowStepBase) error {
		if err := appedit.WriteSteps(r.app, spec); err != nil {
			return err
		}
		return appedit.AddStep(spec, f.group, s, f.at)
	}
	name, err := r.newName(ctx, 1, func(name string) error {
		return add(r.app.Spec.DeepCopy(), oamv1alpha1.WorkflowStepBase{Name: name, DependsOn: f.dependsOn})
	})
	if err != nil {
		return err
	}
	typ, err := r.pickType(ctx, partStep, f.typ)
	if err != nil {
		return err
	}
	if appedit.SameType(typ, wftypes.WorkflowStepTypeStepGroup) {
		return ui.Usagef("a group of steps is made with its first step: add that with --group %s", name)
	}
	if err := r.checkUsable(ctx, partStep, typ); err != nil {
		return err
	}
	properties, err := r.fill(ctx, partStep, typ, form.ModeNew, nil)
	if err != nil {
		return err
	}
	s := oamv1alpha1.WorkflowStepBase{Name: name, Type: typ, Properties: properties, DependsOn: f.dependsOn, If: f.condition, Timeout: f.timeout}
	after := r.app.Spec.DeepCopy()
	if err := add(after, s); err != nil {
		return err
	}
	if appedit.Automatic(&r.app.Spec) {
		r.Notef("KubeVela deploys %s by itself until its workflow has a step, so what it does now is written as a step first.", r.app.Name)
	}
	if len(f.dependsOn) == 0 && !appedit.InOrder(after, f.group) && len(appedit.Beside(after, name)) > 1 {
		r.Notef("The steps beside %s run at the same time: give --depends-on <step> for it to wait.", name)
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error { return add(spec, s) },
		fmt.Sprintf("Add step %s to %s?", name, r.app.Name), fmt.Sprintf("Step %s is added to %s.", name, r.app.Name))
}

func (r *appEditor) editStep(ctx context.Context, f *stepFlags) error {
	r.values = &f.values
	is, err := r.step(ctx)
	if err != nil {
		return err
	}
	name, changed := is.Name, r.cmd.Flags().Changed
	if changed("depends-on") {
		if err := appedit.StepDependsOn(r.app.Spec.DeepCopy(), name, f.dependsOn); err != nil {
			return ui.Exit(ui.CodeUsage, "%w", err)
		}
	}
	properties := is.Properties
	asksAll := !changed("depends-on") && !changed("if") && !changed("timeout")
	if asksAll && appedit.SameType(is.Type, wftypes.WorkflowStepTypeStepGroup) {
		return ui.Usagef("%s is a group of steps, which has no parameters: name one of its steps, or give --if, --timeout or --depends-on", name)
	}
	if asksAll || len(f.values.Sets)+len(f.values.Files) > 0 {
		if properties, err = r.fill(ctx, partStep, is.Type, form.ModeEdit, is.Properties); err != nil {
			return err
		}
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error {
		if changed("depends-on") {
			if err := appedit.StepDependsOn(spec, name, f.dependsOn); err != nil {
				return err
			}
		}
		to, _, err := appedit.Step(spec, name)
		if err != nil {
			return err
		}
		to.Properties = properties
		if changed("if") {
			to.If = f.condition
		}
		if changed("timeout") {
			to.Timeout = f.timeout
		}
		return nil
	}, fmt.Sprintf("Change step %s of %s?", name, r.app.Name), fmt.Sprintf("Step %s of %s is changed.", name, r.app.Name))
}

func (r *appEditor) moveStep(ctx context.Context, f *stepFlags) error {
	is, err := r.step(ctx)
	if err != nil {
		return err
	}
	name := is.Name
	if f.at == (appedit.Place{}) {
		if err := r.pickPlace(ctx, name); err != nil {
			return err
		}
	}
	_, group, err := appedit.Step(&r.app.Spec, name)
	if err != nil {
		return err
	}
	if !appedit.InOrder(&r.app.Spec, group) {
		r.Notef("The steps beside %s run at the same time, whatever their order: vela workflow step edit has --depends-on for it to wait.", name)
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error { return appedit.MoveStep(spec, name, f.at) },
		fmt.Sprintf("Move step %s of %s?", name, r.app.Name), fmt.Sprintf("Step %s of %s is moved.", name, r.app.Name))
}

// pickPlace asks where the step called name goes, which is then given as a flag.
func (r *appEditor) pickPlace(ctx context.Context, name string) error {
	beside := appedit.Beside(&r.app.Spec, name)
	if len(beside) < 2 {
		return fmt.Errorf("%s has no step beside it to move past", name)
	}
	at := slices.Index(beside, name)
	var options []ui.Option
	if at > 0 {
		options = append(options, ui.Option{Value: "first", Label: "First"})
	}
	for i, other := range beside {
		if i != at && i != at-1 {
			options = append(options, ui.Option{Value: "after " + other, Label: "After " + other})
		}
	}
	picked, err := r.Pick(ctx, "place", "", options)
	if err != nil {
		return err
	}
	r.picked = true
	flag, value, _ := strings.Cut(picked, " ")
	if value == "" {
		value = "true"
	}
	return r.cmd.Flags().Set(flag, value)
}

func (r *appEditor) deleteStep(ctx context.Context) error {
	is, err := r.step(ctx)
	if err != nil {
		return err
	}
	name := is.Name
	after := r.app.Spec.DeepCopy()
	if err := appedit.RemoveStep(after, name); err != nil {
		return err
	}
	switch {
	case appedit.Automatic(after):
		r.Notef("That is its last step: KubeVela deploys %s by itself then.", r.app.Name)
	case appedit.Deploys(&r.app.Spec) && !appedit.Deploys(after):
		r.Notef("No deploy step is left: changes to its components are not deployed unless another step does it.")
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error { return appedit.RemoveStep(spec, name) },
		fmt.Sprintf("Delete step %s of %s?", name, r.app.Name), fmt.Sprintf("Step %s is deleted from %s.", name, r.app.Name))
}

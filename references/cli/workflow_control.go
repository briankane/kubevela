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
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	authorizationv1 "k8s.io/api/authorization/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
	"github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// workflowControl changes a workflow as the person, by an Operation where they may not, or in a role they assume.
type workflowControl struct {
	*operationRunner
	*WorkflowArgs

	namespace string
	// picked is set where the name was asked for.
	picked bool
	// revision is the one to roll back to, where one is chosen.
	revision string
}

// controlling builds a command that changes a workflow, and has it do run once the workflow is read.
func controlling(cmd *cobra.Command, streams cmdutil.IOStreams, wargs *WorkflowArgs, action operation.WorkflowAction, run func(context.Context, *workflowControl) error) *cobra.Command {
	who := &acting{ends: true}
	who.addFlags(cmd)
	addNamespaceAndEnvArg(cmd)
	addWorkflowTypeFlag(cmd, wargs)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		ctx := contextOf(cmd)
		r := &workflowControl{WorkflowArgs: wargs, operationRunner: &operationRunner{UI: NewUI(streams), cmd: cmd, args: args, from: wargs.Args, who: who}}
		who.repeat = func() []ui.Arg { return given(cmd, r.args) }
		if err := r.open(ctx, action); err != nil {
			return err
		}
		if err := run(ctx, r); err != nil {
			return err
		}
		r.sayAgain()
		return nil
	}
	return cmd
}

func addWorkflowTypeFlag(cmd *cobra.Command, wargs *WorkflowArgs) {
	cmd.Flags().StringVarP(&wargs.Type, "type", "t", "", "the type of the resource, support: [app, workflow]")
}

func addWorkflowStepFlag(cmd *cobra.Command, wargs *WorkflowArgs) {
	cmd.Flags().StringVarP(&wargs.StepName, "step", "s", "", "specify the step name in the workflow")
}

func (r *workflowControl) sayAgain() {
	if !r.picked && r.who.in == "" {
		return
	}
	args := given(r.cmd, r.args)
	if r.who.in != "" {
		args = append(args, r.who.roleFlags(r.who.in)...)
	}
	r.Repeat(r.cmd.CommandPath(), args...)
}

// open reads the workflow that the command names, or that is picked, in a role where the person may not read it.
func (r *workflowControl) open(ctx context.Context, action operation.WorkflowAction) (err error) {
	if r.hub, err = r.from.GetClient(); err != nil {
		return errors.Wrap(err, "failed to get k8s client")
	}
	if r.namespace, err = operationNamespace(r.cmd, r.from); err != nil {
		return err
	}
	if len(r.args) == 0 {
		name, err := pickWorkflow(ctx, r.UI, r.hub, r.namespace, r.Type, action == operation.WorkflowRollback)
		if err != nil {
			return err
		}
		r.args, r.picked = []string{name}, true
	}
	name := r.args[0]
	read := workflowNeed("get", r.Type, "", r.namespace, name)
	if r.who.role != "" {
		if err := r.act(ctx, read); err != nil {
			return err
		}
	}
	err = r.load(ctx, r.hub, r.namespace, name)
	if !kerrors.IsForbidden(err) {
		return err
	}
	if r.who.in == "" {
		needs := append(operationNeeds(r.operation(name, action, ""), types.DefaultKubeVelaNS, ""), read)
		if as := r.act(ctx, needs...); as != nil {
			return as
		}
		if r.who.in != "" {
			err = r.load(ctx, r.hub, r.namespace, name)
		}
	}
	if kerrors.IsForbidden(err) {
		return ui.Exit(ui.CodeNotPermitted, "%w", err)
	}
	return err
}

// act goes on as whoever may do needs.
func (r *workflowControl) act(ctx context.Context, needs ...assume.Need) error {
	err := r.may(ctx, needs...)
	r.WorkflowArgs.Args = r.from
	return err
}

func workflowNeed(verb, kind, subresource, ns, name string) assume.Need {
	n := fleetNeed(verb, "applications", ns, name)
	if kind == instanceTypeWorkflowRun {
		n.Resource = "workflowruns"
	}
	n.Subresource = subresource
	return n
}

// refused are those of needs that an access review says no to. Where nobody can be asked, there are none.
func (r *workflowControl) refused(ctx context.Context, needs []assume.Need) []assume.Need {
	var out []assume.Need
	for _, n := range needs {
		review := &authorizationv1.SelfSubjectAccessReview{Spec: authorizationv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authorizationv1.ResourceAttributes{
			Verb: n.Verb, Group: n.Group, Resource: n.Resource, Subresource: n.Subresource, Name: n.Name, Namespace: n.Namespace}}}
		if err := r.hub.Create(ctx, review); err == nil && !review.Status.Allowed {
			out = append(out, n)
		}
	}
	return out
}

// direct has the person do themselves what takes needs, or in a role that may.
func (r *workflowControl) direct(ctx context.Context, needs []assume.Need, do func() error) error {
	if refused := r.refused(ctx, needs); len(refused) > 0 {
		if r.who.in != "" {
			return ui.Exit(ui.CodeNotPermitted, "%w", &assume.RoleNotEnough{Role: r.who.in, Needs: refused})
		}
		if err := r.act(ctx, needs...); err != nil {
			return err
		}
		// What is read and written from here on is the role's.
		if err := r.load(ctx, r.hub, r.namespace, r.args[0]); err != nil {
			return err
		}
	}
	return notPermitted(do())
}

func notPermitted(err error) error {
	if kerrors.IsForbidden(err) {
		return ui.Exit(ui.CodeNotPermitted, "%w", err)
	}
	return err
}

// do has the person do themselves what takes needs, or for an Application, by the built-in Operation where they may not.
func (r *workflowControl) do(ctx context.Context, action operation.WorkflowAction, needs []assume.Need, do func() error) error {
	if r.Type != instanceTypeApplication {
		return r.direct(ctx, needs, do)
	}
	refused := r.refused(ctx, needs)
	if len(refused) == 0 {
		return notPermitted(do())
	}
	return r.byOperation(ctx, action, refused)
}

func (r *workflowControl) operation(app string, action operation.WorkflowAction, step string) *v2alpha1.Operation {
	template := "workflow-" + string(action)
	target := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app}
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: r.namespace, Name: opoperation.RunName(template, target, time.Now(), fmt.Sprintf("%04x", rand.Intn(1<<16)))},
		Spec: v2alpha1.OperationSpec{Template: template, Target: target}}
	if step != "" {
		_ = putProps(&op.Spec.Parameters, map[string]any{"step": step})
	}
	if r.revision != "" {
		_ = putProps(&op.Spec.Parameters, map[string]any{"revision": r.revision})
	}
	return op
}

// byOperation runs the Operation that KubeVela ships to do action, since the person may not do refused.
func (r *workflowControl) byOperation(ctx context.Context, action operation.WorkflowAction, refused []assume.Need) error {
	step := r.StepName
	if step != "" && action != operation.WorkflowRestart {
		return ui.Exit(ui.CodeNotPermitted, "you may not %s, and the Operation you could run instead has no --step: it does the whole workflow", assume.What(refused))
	}
	op := r.operation(r.App.Name, action, step)
	needs := operationNeeds(op, types.DefaultKubeVelaNS, "")
	shipped, err := r.shipped(ctx, op)
	if err != nil && !kerrors.IsForbidden(err) {
		return err
	}
	if !shipped {
		_, missing := opoperation.FindTemplate(ctx, r.hub, r.namespace, op.Spec.Template)
		if !isMissing(missing) && r.who.in == "" {
			if err := r.act(ctx, needs...); err != nil {
				return err
			}
			if shipped, err = r.shipped(ctx, op); err != nil {
				return notPermitted(err)
			}
		}
	}
	if !shipped {
		return ui.Exit(ui.CodeNotPermitted, "you may not %s, and there is no %s Operation here that you may run instead", assume.What(refused), op.Spec.Template)
	}
	r.Notef("You may not %s, so the Operation %s does it.", assume.What(refused), op.Spec.Template)
	if err := r.create(ctx, op, needs); err != nil {
		return operationRefused(err, "create operation")
	}
	printOperationCreated(r.cmd, op, nil)
	return followOperation(ctx, r.cmd, r.hub, op)
}

func isMissing(err error) bool { return kerrors.IsNotFound(err) || meta.IsNoMatchError(err) }

// shipped is whether the template op names is KubeVela's own, and may be run here.
func (r *workflowControl) shipped(ctx context.Context, op *v2alpha1.Operation) (bool, error) {
	offered, err := offeredOperations(ctx, r.from, r.hub, op.Namespace)
	if err != nil {
		if meta.IsNoMatchError(errors.Cause(err)) {
			return false, nil
		}
		return false, err
	}
	for _, t := range offered {
		if t.Spec.Name == op.Spec.Template && t.Spec.Home == types.DefaultKubeVelaNS {
			return true, nil
		}
	}
	return false, nil
}

// notOver is an error where the workflow has succeeded, so there is nothing to do action to.
func (r *workflowControl) notOver(action operation.WorkflowAction) error {
	if r.WorkflowInstance.Status.Phase == workflowv1alpha1.WorkflowStateSucceeded {
		return fmt.Errorf("the workflow of %s has succeeded already: there is nothing to %s", r.args[0], action)
	}
	return nil
}

func (r *workflowControl) status(verb string) []assume.Need {
	return []assume.Need{workflowNeed(verb, r.Type, "status", r.namespace, r.args[0])}
}

// NewWorkflowSuspendCommand create workflow suspend command
func NewWorkflowSuspendCommand(_ common.Args, streams cmdutil.IOStreams, wargs *WorkflowArgs) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "suspend [name]",
		Short:   "Suspend a workflow.",
		Long:    "Suspend a workflow in cluster.",
		Example: "vela workflow suspend <workflow-name>",
	}
	addWorkflowStepFlag(cmd, wargs)
	return controlling(cmd, streams, wargs, operation.WorkflowSuspend, func(ctx context.Context, r *workflowControl) error {
		if err := r.notOver(operation.WorkflowSuspend); err != nil {
			return err
		}
		return r.do(ctx, operation.WorkflowSuspend, r.status("patch"), func() error {
			if r.StepName != "" {
				return r.StepOperator.Suspend(ctx, r.StepName)
			}
			return r.Operator.Suspend(ctx)
		})
	})
}

// NewWorkflowResumeCommand create workflow resume command
func NewWorkflowResumeCommand(_ common.Args, streams cmdutil.IOStreams, wargs *WorkflowArgs) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "resume [name]",
		Short:   "Resume a suspend workflow.",
		Long:    "Resume a suspend workflow in cluster.",
		Example: "vela workflow resume <workflow-name>",
	}
	addWorkflowStepFlag(cmd, wargs)
	return controlling(cmd, streams, wargs, operation.WorkflowResume, func(ctx context.Context, r *workflowControl) error {
		if err := r.notOver(operation.WorkflowResume); err != nil {
			return err
		}
		return r.do(ctx, operation.WorkflowResume, r.status("patch"), func() error {
			if r.StepName != "" {
				return r.StepOperator.Resume(ctx, r.StepName)
			}
			return r.Operator.Resume(ctx)
		})
	})
}

// NewWorkflowTerminateCommand create workflow terminate command
func NewWorkflowTerminateCommand(_ common.Args, streams cmdutil.IOStreams, wargs *WorkflowArgs) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "terminate [name]",
		Short:   "Terminate a workflow.",
		Long:    "Terminate a workflow in cluster.",
		Example: "vela workflow terminate <workflow-name>",
	}
	return controlling(cmd, streams, wargs, operation.WorkflowTerminate, func(ctx context.Context, r *workflowControl) error {
		if err := r.notOver(operation.WorkflowTerminate); err != nil {
			return err
		}
		return r.do(ctx, operation.WorkflowTerminate, r.status("patch"), func() error { return r.Operator.Terminate(ctx) })
	})
}

// NewWorkflowRestartCommand create workflow restart command
func NewWorkflowRestartCommand(_ common.Args, streams cmdutil.IOStreams, wargs *WorkflowArgs) *cobra.Command {
	var at string
	var every time.Duration
	var cancel bool
	cmd := &cobra.Command{
		Use:   "restart [name]",
		Short: "Restart a workflow.",
		Long: "Restart a workflow, now, or for an Application, at a time (--at) or some time after every run (--every). A run under " +
			"way finishes before a scheduled restart. --cancel drops the restarts scheduled.",
		Example: "vela workflow restart <workflow-name>\nvela workflow restart <workflow-name> --step deploy\n" +
			"vela workflow restart shop --at '2026-06-01 22:00'\nvela workflow restart shop --every 24h\nvela workflow restart shop --cancel",
	}
	addWorkflowStepFlag(cmd, wargs)
	cmd.Flags().StringVar(&at, "at", "", "restart once, at this time: '2026-06-01 22:00' where you are, or 2026-06-01T22:00:00Z")
	cmd.Flags().DurationVar(&every, "every", 0, "restart again this long after each run ends, such as 24h")
	cmd.Flags().BoolVar(&cancel, "cancel", false, "drop the restarts scheduled")
	controlling(cmd, streams, wargs, operation.WorkflowRestart, func(ctx context.Context, r *workflowControl) error {
		restart, err := restartAsked(cmd, at, every, time.Now())
		if err != nil {
			return err
		}
		if restart == nil && !cancel {
			return r.do(ctx, operation.WorkflowRestart, r.status("update"), func() error {
				if r.StepName != "" {
					return r.StepOperator.Restart(ctx, r.StepName)
				}
				return r.Operator.Restart(ctx)
			})
		}
		if r.Type != instanceTypeApplication {
			return ui.Usagef("%s is a WorkflowRun: only an Application's workflow can be restarted on a schedule", r.args[0])
		}
		needs := []assume.Need{workflowNeed("patch", r.Type, "", r.namespace, r.args[0])}
		if cancel {
			return r.direct(ctx, append(r.status("patch"), needs...), func() error {
				had, err := operation.CancelRestart(ctx, r.hub, r.App)
				if err != nil {
					return err
				}
				if !had {
					r.cmd.Printf("No restart of %s is scheduled.\n", r.App.Name)
					return nil
				}
				r.cmd.Printf("Cancelled the scheduled restart of %s.\n", r.App.Name)
				return nil
			})
		}
		return r.direct(ctx, needs, func() error {
			if err := operation.ScheduleRestart(ctx, r.hub, r.App, *restart); err != nil {
				return err
			}
			if restart.Recurring {
				r.cmd.Printf("The workflow of %s restarts %s after each run ends.\n", r.App.Name, short(restart.Every))
			} else {
				r.cmd.Printf("The workflow of %s restarts at %s.\n", r.App.Name, localTime(restart.At))
			}
			return nil
		})
	})
	run := cmd.RunE
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		// Said before anything is read or a role is taken.
		if _, err := restartAsked(cmd, at, every, time.Now()); err != nil {
			return err
		}
		return run(cmd, args)
	}
	return cmd
}

func localTime(t time.Time) string {
	return t.Local().Format("2006-01-02 15:04 MST") //nolint:gosmopolitan // the clock of whoever reads it
}

// restartAsked is the schedule --at or --every ask for, or nil for neither.
func restartAsked(cmd *cobra.Command, at string, every time.Duration, now time.Time) (*oam.WorkflowRestart, error) {
	var set []string
	for _, f := range []string{"at", "every", "cancel", "step"} {
		if cmd.Flags().Changed(f) {
			set = append(set, "--"+f)
		}
	}
	if len(set) > 1 {
		return nil, ui.Usagef("%s can't be used together", strings.Join(set, " and "))
	}
	switch {
	case cmd.Flags().Changed("every"):
		restart := &oam.WorkflowRestart{Recurring: true, Every: every}
		if err := restart.CheckMinimum(); err != nil {
			return nil, ui.Usagef("--every: %w", err)
		}
		return restart, nil
	case cmd.Flags().Changed("at"):
		when, err := time.Parse(time.RFC3339, at)
		if err != nil {
			when, err = time.ParseInLocation("2006-01-02 15:04", at, time.Local) //nolint:gosmopolitan // the clock of whoever writes it
		}
		if err != nil {
			return nil, ui.Usagef("--at %q is not a time such as '2026-06-01 22:00' or 2026-06-01T22:00:00Z", at)
		}
		if !when.After(now) {
			return nil, ui.Usagef("--at %s is in the past; leave --at out to restart now", localTime(when))
		}
		return &oam.WorkflowRestart{At: when}, nil
	}
	return nil, nil
}

// NewWorkflowRollbackCommand create workflow rollback command
func NewWorkflowRollbackCommand(_ common.Args, streams cmdutil.IOStreams, wargs *WorkflowArgs) *cobra.Command {
	var revision string
	cmd := &cobra.Command{
		Use:   "rollback [application]",
		Short: "Roll an Application back to an earlier revision.",
		Long: "Roll an Application back to its latest revision, or, where it has a publish version, to the last one that succeeded: the " +
			"newer ones that did not succeed or were not published are then deleted. --revision rolls back to one you choose, and " +
			"deletes none. List them with `vela revision list`.",
		Example: "vela workflow rollback <application-name>\nvela workflow rollback shop --revision v3",
	}
	cmd.Flags().StringVar(&revision, "revision", "", "the revision to roll back to, by its name or number, such as v3")
	return controlling(cmd, streams, wargs, operation.WorkflowRollback, func(ctx context.Context, r *workflowControl) error {
		if r.Type != instanceTypeApplication {
			return ui.Usagef("%s is a WorkflowRun: only an Application can be rolled back", r.args[0])
		}
		if cmd.Flags().Changed("revision") {
			return r.rollbackTo(ctx, revision)
		}
		plan, err := operation.PlanRollback(ctx, newRevisionReader(r.from, r.hub), r.App)
		if err != nil {
			return notPermitted(err)
		}
		edit := fleetNeed("update", "applications", r.namespace, r.App.Name)
		needs := []assume.Need{edit}
		if oam.GetPublishVersion(r.App) != "" {
			needs = append(r.status("update"), assume.Need{Verb: "update", Group: v1beta1.Group, Resource: "resourcetrackers"}, edit)
		}
		if len(plan.Deletes) > 0 {
			needs = append([]assume.Need{fleetNeed("delete", "applicationrevisions", r.namespace, "")}, needs...)
			detail := "This deletes " + strings.Join(plan.DeletedNames(), ", ") + ", which did not succeed or were not published."
			if !r.Interactive() {
				r.Notef("Rolling %s back to %s. %s", r.App.Name, plan.To.Name, detail)
			} else if err := r.Confirm(ctx, fmt.Sprintf("Roll %s back to %s?", r.App.Name, plan.To.Name), detail); err != nil {
				return err
			}
		}
		return r.do(ctx, operation.WorkflowRollback, needs, func() error { return r.Operator.Rollback(ctx) })
	})
}

// rollbackTo puts the Application back to a revision by its name.
func (r *workflowControl) rollbackTo(ctx context.Context, revision string) error {
	if revision == "" {
		return ui.Usagef("--revision must not be empty")
	}
	if err := operation.CheckRollbackTo(r.App); err != nil {
		return err
	}
	r.revision = operation.RevisionName(r.App, revision)
	needs := []assume.Need{fleetNeed("update", "applications", r.namespace, r.App.Name)}
	if oam.GetPublishVersion(r.App) != "" {
		needs = append([]assume.Need{fleetNeed("create", "applicationrevisions", r.namespace, "")}, append(r.status("update"), needs...)...)
	}
	return r.do(ctx, operation.WorkflowRollback, needs, func() error {
		name, err := operation.RollbackTo(ctx, newRevisionReader(r.from, r.hub), r.App, r.revision, "rollback-"+time.Now().UTC().Format("20060102150405"))
		if err != nil {
			return err
		}
		r.cmd.Printf("Rolled %s back to %s. Follow it with: vela workflow show %s --watch -n %s\n", r.App.Name, name, r.App.Name, r.namespace)
		return nil
	})
}

// pickWorkflow asks for one of the workflows in ns, of kind where it is set.
func pickWorkflow(ctx context.Context, u *ui.UI, hub client.Reader, ns, kind string, appsOnly bool) (string, error) {
	if !u.Interactive() {
		return "", ui.Usagef("please specify the name of application/workflow")
	}
	found, _, err := workflowsIn(ctx, hub, ns)
	if err != nil {
		return "", notPermitted(err)
	}
	var options []ui.Option
	for _, w := range found {
		if w.Type == workflowOfRun && (appsOnly || kind == instanceTypeApplication) || w.Type == workflowOfApp && kind == instanceTypeWorkflowRun {
			continue
		}
		options = append(options, ui.Option{Value: w.Name, Note: w.Type + ", " + w.Phase})
	}
	return u.Pick(ctx, "workflow", "", options)
}

// openPicked is getWorkflowInstance, asking for the name where none is given.
func (w *WorkflowArgs) openPicked(ctx context.Context, cmd *cobra.Command, args []string, streams cmdutil.IOStreams) error {
	if len(args) == 0 {
		hub, err := w.Args.GetClient()
		if err != nil {
			return err
		}
		ns, err := operationNamespace(cmd, w.Args)
		if err != nil {
			return err
		}
		name, err := pickWorkflow(ctx, NewUI(streams), hub, ns, w.Type, false)
		if err != nil {
			return err
		}
		args = []string{name}
	}
	return notPermitted(w.getWorkflowInstance(ctx, cmd, args))
}

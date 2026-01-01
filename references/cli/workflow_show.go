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
	"slices"
	"strings"
	"time"

	"cuelang.org/go/cue"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

const (
	workflowOfApp = "Application"
	workflowOfRun = "WorkflowRun"
)

// workflowPollInterval is how often a workflow that is watched is read.
var workflowPollInterval = 2 * time.Second

// workflowRow is a workflow in a list.
type workflowRow struct {
	Name      string      `json:"name"`
	Namespace string      `json:"namespace"`
	Type      string      `json:"type"`
	Phase     string      `json:"phase"`
	StartTime metav1.Time `json:"startTime"`
	EndTime   metav1.Time `json:"endTime"`
}

// workflowsIn are the workflows in ns, or in every namespace for "". note says where it could not look for WorkflowRuns.
func workflowsIn(ctx context.Context, c client.Reader, ns string) (out []workflowRow, note string, err error) {
	out = []workflowRow{}
	apps := v1beta1.ApplicationList{}
	if err := c.List(ctx, &apps, client.InNamespace(ns)); err != nil {
		return nil, "", errors.WithMessage(err, "unable to list application workflows")
	}
	for _, a := range apps.Items {
		if w := a.Status.Workflow; w != nil {
			out = append(out, workflowRow{a.Name, a.Namespace, workflowOfApp, string(w.Phase), w.StartTime, w.EndTime})
		}
	}
	runs := workflowv1alpha1.WorkflowRunList{}
	switch err := c.List(ctx, &runs, client.InNamespace(ns)); {
	case kerrors.IsForbidden(err):
		return out, "You may not list WorkflowRuns here, so they are left out.", nil
	case meta.IsNoMatchError(err):
		return out, "", nil
	case err != nil:
		return nil, "", errors.WithMessage(err, "unable to list workflowruns")
	}
	for _, w := range runs.Items {
		if w.Status.Phase != "" {
			out = append(out, workflowRow{w.Name, w.Namespace, workflowOfRun, string(w.Status.Phase), w.Status.StartTime, w.Status.EndTime})
		}
	}
	return out, "", nil
}

// NewWorkflowListCommand create workflow list command
func NewWorkflowListCommand(c common.Args, streams cmdutil.IOStreams, _ *WorkflowArgs) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List workflows",
		Long:    "List the workflow of each Application, and the WorkflowRuns, running or over.",
		Example: "vela workflow list\nvela workflow list -A -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			output, err := cmd.Flags().GetString("output")
			if err != nil {
				return err
			}
			if err := knownFormat(output); err != nil {
				return err
			}
			cli, err := c.GetClient()
			if err != nil {
				return err
			}
			namespace, err := operationNamespace(cmd, c)
			if err != nil {
				return err
			}
			if AllNamespace {
				namespace = ""
			}
			found, note, err := workflowsIn(contextOf(cmd), cli, namespace)
			if err != nil {
				return notPermitted(err)
			}
			u := NewUI(streams)
			if note != "" {
				u.Notef("%s", note)
			}
			if output != ui.FormatTable {
				return u.Print(output, found, ui.Table{})
			}
			table := newUITable()
			header := []interface{}{"NAME", "TYPE", "PHASE", "START-TIME", "END-TIME"}
			if AllNamespace {
				header = append([]interface{}{"NAMESPACE"}, header...)
			}
			table.AddRow(header...)
			for _, w := range found {
				row := []interface{}{w.Name, w.Type, w.Phase, w.StartTime, w.EndTime}
				if AllNamespace {
					row = append([]interface{}{w.Namespace}, row...)
				}
				table.AddRow(row...)
			}
			streams.Info(table.String())
			return nil
		},
	}
	cmd.Flags().BoolVarP(&AllNamespace, "all-namespaces", "A", false, "If true, check the specified action in all namespaces.")
	addFleetOutputFlag(cmd)
	addNamespaceAndEnvArg(cmd)
	return cmd
}

func knownFormat(output string) error {
	if !slices.Contains([]string{ui.FormatTable, ui.FormatJSON, ui.FormatYAML}, output) {
		return ui.Usagef("-o %s is not one of table, json, yaml", output)
	}
	return nil
}

// workflowView is one run of a workflow.
type workflowView struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Type      string `json:"type"`
	Phase     string `json:"phase"`
	Message   string `json:"message,omitempty"`
	Mode      string `json:"mode,omitempty"`
	// Revision is the Application's revision that the run is of, or its publish version.
	Revision  string           `json:"revision,omitempty"`
	StartTime *metav1.Time     `json:"startTime,omitempty"`
	EndTime   *metav1.Time     `json:"endTime,omitempty"`
	Restart   *workflowRestart `json:"scheduledRestart,omitempty"`
	Steps     []workflowStep   `json:"steps"`

	suspended, over, moves bool
}

type workflowRestart struct {
	Every string       `json:"every,omitempty"`
	At    *metav1.Time `json:"at,omitempty"`
}

type workflowStep struct {
	Name      string         `json:"name"`
	Type      string         `json:"type,omitempty"`
	Phase     string         `json:"phase"`
	Message   string         `json:"message,omitempty"`
	Reason    string         `json:"reason,omitempty"`
	StartTime *metav1.Time   `json:"startTime,omitempty"`
	EndTime   *metav1.Time   `json:"endTime,omitempty"`
	Inputs    []workflowData `json:"inputs,omitempty"`
	Outputs   []workflowData `json:"outputs,omitempty"`
	Steps     []workflowStep `json:"steps,omitempty"`
}

// workflowData is what a step reads or gives to others.
type workflowData struct {
	Name string `json:"name"`
	// From is the step or component that gives an input, or the field an output is read from.
	From string `json:"from,omitempty"`
	// To is the parameter an input fills.
	To    string          `json:"to,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
}

// stepData is what a workflow's steps declare to read and give, by the step's name.
type stepData struct {
	in     map[string]oamv1alpha1.StepInputs
	out    map[string]oamv1alpha1.StepOutputs
	giver  map[string]string
	values *cue.Value
}

func (d *stepData) note(name string, in oamv1alpha1.StepInputs, out oamv1alpha1.StepOutputs) {
	d.in[name], d.out[name] = in, out
	for _, o := range out {
		d.giver[o.Name] = name
	}
}

// value is what the run holds under name, where values were asked for. One whose name says that it is secret is hidden.
func (d *stepData) value(name string, called ...string) json.RawMessage {
	if d.values == nil {
		return nil
	}
	if slices.ContainsFunc(append(called, name), secretFlag.MatchString) {
		return json.RawMessage(`"(hidden)"`)
	}
	raw, err := d.values.LookupPath(cue.ParsePath(name)).MarshalJSON()
	if err != nil {
		return nil
	}
	return raw
}

func (d *stepData) step(s workflowv1alpha1.StepStatus) workflowStep {
	out := workflowStep{Name: cmp.Or(s.Name, s.ID), Type: s.Type, Phase: string(s.Phase), Message: s.Message, Reason: s.Reason, StartTime: at(s.FirstExecuteTime)}
	if phaseOver(s.Phase) {
		out.EndTime = at(s.LastExecuteTime)
	}
	for _, in := range d.in[s.Name] {
		out.Inputs = append(out.Inputs, workflowData{Name: in.From, From: d.giver[in.From], To: in.ParameterKey, Value: d.value(in.From, in.ParameterKey)})
	}
	for _, o := range d.out[s.Name] {
		out.Outputs = append(out.Outputs, workflowData{Name: o.Name, From: o.ValueFrom, Value: d.value(o.Name, o.ValueFrom)})
	}
	return out
}

func at(t metav1.Time) *metav1.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func phaseOver(p workflowv1alpha1.WorkflowStepPhase) bool {
	return slices.Contains([]workflowv1alpha1.WorkflowStepPhase{workflowv1alpha1.WorkflowStepPhaseSucceeded, workflowv1alpha1.WorkflowStepPhaseFailed, workflowv1alpha1.WorkflowStepPhaseSkipped}, p)
}

// workflowViewer reads one workflow, again and again where it is watched.
type workflowViewer struct {
	hub             client.Client
	kind, ns, name  string
	step            string
	values          bool
	cannotSeeValues error
}

// read is the workflow as it is now.
func (v *workflowViewer) read(ctx context.Context) (*workflowView, error) {
	w := &WorkflowArgs{Type: v.kind}
	if err := w.find(ctx, v.hub, v.ns, v.name); err != nil {
		return nil, err
	}
	v.kind = w.Type
	d := &stepData{in: map[string]oamv1alpha1.StepInputs{}, out: map[string]oamv1alpha1.StepOutputs{}, giver: map[string]string{}}
	view := &workflowView{Name: v.name, Namespace: v.ns, Type: workflowOfRun}
	var status workflowv1alpha1.WorkflowRunStatus
	var steps []oamv1alpha1.WorkflowStep
	var ref string
	if app := w.App; app != nil {
		view.Type, view.Restart = workflowOfApp, restartOf(app)
		for _, c := range app.Spec.Components {
			d.note(c.Name, c.Inputs, c.Outputs)
		}
		if app.Spec.Workflow != nil {
			steps, ref = app.Spec.Workflow.Steps, app.Spec.Workflow.Ref
		}
		s := app.Status.Workflow
		if s == nil {
			view.Phase, view.Steps = "not started", []workflowStep{}
			return view, nil
		}
		view.Revision = s.AppRevision
		view.Mode = s.Mode
		status = workflowv1alpha1.WorkflowRunStatus{Phase: s.Phase, Message: s.Message, Suspend: s.Suspend, Terminated: s.Terminated, Finished: s.Finished,
			ContextBackend: s.ContextBackend, Steps: s.Steps, StartTime: s.StartTime, EndTime: s.EndTime}
		// Until KubeVela has seen a change, the run is that of what was there before it.
		status.Finished = status.Finished && app.Status.ObservedGeneration >= app.Generation
		status.Terminated = status.Terminated && app.Status.ObservedGeneration >= app.Generation
	} else {
		run := w.WorkflowRun
		status, ref = run.Status, run.Spec.WorkflowRef
		if run.Spec.WorkflowSpec != nil {
			steps = run.Spec.WorkflowSpec.Steps
		}
		view.Mode = string(status.Mode.Steps)
		if status.Mode.SubSteps != "" {
			view.Mode += "-" + string(status.Mode.SubSteps)
		}
	}
	if ref != "" {
		of := &oamv1alpha1.Workflow{}
		// Without it the run still shows, but for what its steps read and give.
		if err := v.hub.Get(ctx, client.ObjectKey{Namespace: v.ns, Name: ref}, of); err == nil {
			steps = of.Steps
		}
	}
	for _, s := range steps {
		d.note(s.Name, s.Inputs, s.Outputs)
		for _, sub := range s.SubSteps {
			d.note(sub.Name, sub.Inputs, sub.Outputs)
		}
	}
	if v.values && status.ContextBackend != nil {
		d.values, v.cannotSeeValues = v.data(ctx, status.ContextBackend.Name)
	}
	view.Phase, view.Message = cmp.Or(string(status.Phase), "not started"), status.Message
	view.StartTime, view.EndTime = at(status.StartTime), at(status.EndTime)
	view.over, view.suspended = status.Finished || status.Terminated, status.Suspend
	view.Steps = []workflowStep{}
	timed := timedSuspends(steps)
	for _, s := range status.Steps {
		view.moves = view.moves || waitsOutATime(timed, s.StepStatus, s.SubStepsStatus)
		step := d.step(s.StepStatus)
		for _, sub := range s.SubStepsStatus {
			step.Steps = append(step.Steps, d.step(sub))
		}
		view.Steps = append(view.Steps, step)
	}
	return view, v.only(view)
}

// only leaves view the step asked for.
func (v *workflowViewer) only(view *workflowView) error {
	if v.step == "" {
		return nil
	}
	for _, s := range view.Steps {
		for _, one := range append([]workflowStep{s}, s.Steps...) {
			if one.Name == v.step {
				view.Steps = []workflowStep{one}
				return nil
			}
		}
	}
	return fmt.Errorf("the workflow of %s has no step %s so far", v.name, v.step)
}

// data is what the run's steps have given so far.
func (v *workflowViewer) data(ctx context.Context, name string) (*cue.Value, error) {
	cm := &corev1.ConfigMap{}
	if err := v.hub.Get(ctx, client.ObjectKey{Namespace: v.ns, Name: name}, cm); err != nil {
		return nil, err
	}
	held := &wfContext.WorkflowContext{}
	if err := held.LoadFromConfigMap(ctx, *cm); err != nil {
		return nil, err
	}
	vars, err := held.GetVar()
	if err != nil {
		return nil, err
	}
	return &vars, vars.Err()
}

func restartOf(app *v1beta1.Application) *workflowRestart {
	r := &workflowRestart{At: app.Status.WorkflowRestartScheduledAt}
	if given, err := oam.ParseWorkflowRestart(app.Annotations[oam.AnnotationWorkflowRestart]); err == nil {
		switch {
		case given.Recurring:
			r.Every = short(given.Interval())
		case !given.Now && r.At == nil:
			r.At = &metav1.Time{Time: given.At}
		}
	}
	if r.Every == "" && r.At == nil {
		return nil
	}
	return r
}

func (r *workflowRestart) String() string {
	switch {
	case r.At == nil:
		return "Every " + r.Every
	case r.Every == "":
		return localTime(r.At.Time)
	}
	return fmt.Sprintf("Every %s, next at %s", r.Every, localTime(r.At.Time))
}

func tookBetween(from, to *metav1.Time) string {
	switch {
	case from == nil:
		return ""
	case to == nil:
		return duration.HumanDuration(time.Since(from.Time))
	}
	return duration.HumanDuration(to.Sub(from.Time))
}

func (s *workflowStep) said() string {
	if s.Reason != "" && s.Message != "" {
		return s.Reason + ": " + s.Message
	}
	return s.Reason + s.Message
}

// each has do done with every step, and how deep it is in.
func (w *workflowView) each(do func(s *workflowStep, indent string)) {
	for i := range w.Steps {
		do(&w.Steps[i], "")
		for j := range w.Steps[i].Steps {
			do(&w.Steps[i].Steps[j], "  ")
		}
	}
}

// print shows w: what it is, then its steps, then what they read and give.
func (w *workflowView) print(u *ui.UI, values bool) error {
	about := ui.Table{Columns: []string{w.Type, w.Name}, Rows: [][]string{{"Status", w.Phase}}}
	more := func(what, value string) {
		if value != "" {
			about.Rows = append(about.Rows, []string{what, value})
		}
	}
	more("Message", w.Message)
	more("Revision", w.Revision)
	more("Mode", w.Mode)
	if w.StartTime != nil {
		more("Started", localTime(w.StartTime.Time))
		more("Duration", tookBetween(w.StartTime, w.EndTime))
	}
	if w.Restart != nil {
		more("Restarts", w.Restart.String())
	}
	if err := u.Print(ui.FormatTable, nil, about); err != nil {
		return err
	}
	steps := ui.Table{Columns: []string{"STEP", "TYPE", "STATUS", "TOOK", "MESSAGE"}}
	data := ui.Table{Columns: []string{"STEP", "DATA", "NAME", "FROM", "TO"}}
	if values {
		data.Columns = append(data.Columns, "VALUE")
	}
	w.each(func(s *workflowStep, indent string) {
		steps.Rows = append(steps.Rows, []string{indent + s.Name, s.Type, s.Phase, tookBetween(s.StartTime, s.EndTime), shortened(s.said())})
		for kind, of := range [][]workflowData{s.Inputs, s.Outputs} {
			for _, d := range of {
				row := []string{s.Name, []string{"Input", "Output"}[kind], d.Name, d.From, d.To}
				if values {
					row = append(row, string(d.Value))
				}
				data.Rows = append(data.Rows, row)
			}
		}
	})
	for _, t := range []ui.Table{steps, data} {
		if len(t.Rows) == 0 {
			continue
		}
		_, _ = fmt.Fprintln(u.Out)
		if err := u.Print(ui.FormatTable, nil, t); err != nil {
			return err
		}
	}
	return nil
}

// lines are the steps as a watch shows them.
func (w *workflowView) lines() []ui.Line {
	if len(w.Steps) == 0 {
		return []ui.Line{{Name: w.Name, Mark: ui.MarkWaiting, State: w.Phase, Note: w.Message}}
	}
	var out []ui.Line
	w.each(func(s *workflowStep, indent string) {
		mark := ui.MarkWaiting
		switch workflowv1alpha1.WorkflowStepPhase(s.Phase) {
		case workflowv1alpha1.WorkflowStepPhaseSucceeded, workflowv1alpha1.WorkflowStepPhaseSkipped:
			mark = ui.MarkDone
		case workflowv1alpha1.WorkflowStepPhaseFailed:
			mark = ui.MarkFailed
		case workflowv1alpha1.WorkflowStepPhaseRunning:
			mark = ui.MarkRunning
		case workflowv1alpha1.WorkflowStepPhasePending, workflowv1alpha1.WorkflowStepPhaseSuspending:
		}
		out = append(out, ui.Line{Name: indent + s.Name, Mark: mark, State: s.Phase, Note: s.said()})
	})
	return out
}

// NewWorkflowShowCommand creates the `vela workflow show` command.
func NewWorkflowShowCommand(c common.Args, streams cmdutil.IOStreams, _ *WorkflowArgs) *cobra.Command {
	v := &workflowViewer{}
	watch := false
	cmd := &cobra.Command{
		Use:   "show [name]",
		Short: "Show how a workflow is going, step by step.",
		Long: "Show the current run of an Application's workflow, or a WorkflowRun: its steps, how long they took, and what they read " +
			"from and give to each other. --watch follows it until it is over or waits for somebody, and then exits 0 only where it " +
			"succeeded: 1 where it did not, 5 where it is suspended.",
		Example: "vela workflow show shop\nvela workflow show shop --watch\nvela workflow show shop --step deploy --values -o json",
		Args:    usageArgs(cobra.MaximumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := contextOf(cmd), NewUI(streams)
			output, err := cmd.Flags().GetString("output")
			if err != nil {
				return err
			}
			if err := knownFormat(output); err != nil {
				return err
			}
			if v.hub, err = c.GetClient(); err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			if v.ns, err = operationNamespace(cmd, c); err != nil {
				return err
			}
			if len(args) == 0 {
				name, err := pickWorkflow(ctx, u, v.hub, v.ns, v.kind, false)
				if err != nil {
					return err
				}
				args = []string{name}
			}
			v.name = args[0]
			view, err := v.show(ctx, u, watch)
			if err != nil {
				return notPermitted(err)
			}
			if v.cannotSeeValues != nil {
				u.Notef("The values can't be read: %s", v.cannotSeeValues)
			}
			if output != ui.FormatTable {
				err = u.Print(output, view, ui.Table{})
			} else {
				err = view.print(u, v.values)
			}
			if err != nil || !watch {
				return err
			}
			return view.ended()
		},
	}
	cmd.Flags().BoolVarP(&watch, "watch", "w", false, "follow it until it is over, or waits for somebody")
	cmd.Flags().StringVarP(&v.step, "step", "s", "", "only this step")
	cmd.Flags().BoolVar(&v.values, "values", false, "show the values that steps read and give, but for those named as secrets")
	cmd.Flags().StringVarP(&v.kind, "type", "t", "", "the type of the resource, support: [app, workflow]")
	addFleetOutputFlag(cmd)
	addNamespaceAndEnvArg(cmd)
	return cmd
}

func (v *workflowViewer) show(ctx context.Context, u *ui.UI, watch bool) (*workflowView, error) {
	if !watch {
		return v.read(ctx)
	}
	step, name := v.step, v.name
	var view *workflowView
	err := u.Watch(ctx, workflowPollInterval, func(ctx context.Context) ([]ui.Line, bool, error) {
		// A step may be yet to start.
		v.step = ""
		var err error
		if view, err = v.read(ctx); err != nil {
			return nil, false, err
		}
		return view.lines(), view.over || view.suspended && !view.moves, nil
	})
	if v.step = step; err == nil {
		err = v.only(view)
	}
	return view, errors.Wrapf(err, "watch %s", name)
}

// ended is an error where the run did not succeed, with the code that says how.
func (w *workflowView) ended() error {
	switch {
	case !w.over:
		return ui.Exit(ui.CodeSuspended, "the workflow of %s is suspended: vela workflow resume %s -n %s goes on with it", w.Name, w.Name, w.Namespace)
	case w.Phase != string(workflowv1alpha1.WorkflowStateSucceeded):
		return fmt.Errorf("the workflow of %s did not succeed: %s", w.Name, strings.TrimSpace(w.Phase+" "+w.Message))
	}
	return nil
}

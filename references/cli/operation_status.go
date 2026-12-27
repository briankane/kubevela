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
	"unicode/utf8"

	"github.com/spf13/cobra"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// isOperationLoop reports whether the step of op called name runs once for each item of a list.
func isOperationLoop(op *v2alpha1.Operation, name string) bool {
	if op.Status.Template == nil {
		return false
	}
	for _, s := range op.Status.Template.Spec.Workflow.Steps {
		if s.Name == name {
			return s.ForEach != nil
		}
	}
	return false
}

// operationWorkflows are the workflows of op, or only the one in cluster if it is given.
func operationWorkflows(op *v2alpha1.Operation, cluster string) ([]v2alpha1.OperationWorkflowStatus, error) {
	if cluster == "" {
		return op.Status.Workflows, nil
	}
	i := slices.IndexFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool { return ws.Cluster == cluster })
	if i < 0 {
		return nil, fmt.Errorf("operation %q does not run in cluster %s, only in %s", op.Name, cluster, strings.Join(op.Spec.Clusters, ", "))
	}
	return op.Status.Workflows[i : i+1], nil
}

// dispatchedBy are the children of ws that any of steps started.
func dispatchedBy(ws *v2alpha1.OperationWorkflowStatus, steps ...string) []v2alpha1.OperationChild {
	var out []v2alpha1.OperationChild
	for _, c := range ws.Children {
		if slices.Contains(steps, c.Step) {
			out = append(out, c)
		}
	}
	return out
}

func succeededOf(children []v2alpha1.OperationChild) string {
	n := 0
	for i := range children {
		if children[i].Phase == v2alpha1.OperationPhaseSucceeded {
			n++
		}
	}
	return fmt.Sprintf("%d/%d", n, len(children))
}

// operationStepCount is how far s has got through what it repeats or started: the passes of a loop, or its children. A
// loop still going has just the first number, since its status doesn't list the passes yet to come.
func operationStepCount(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, s *v2alpha1.OperationWorkflowStepStatus) string {
	if isOperationLoop(op, s.Name) {
		done := 0
		for _, pass := range s.SubStepsStatus {
			if pass.Phase == workflowv1alpha1.WorkflowStepPhaseSucceeded {
				done++
			}
		}
		if wfTypes.IsStepFinish(s.Phase, s.Reason) {
			return fmt.Sprintf("%d/%d", done, len(s.SubStepsStatus))
		}
		return strconv.Itoa(done)
	}
	if children := dispatchedBy(ws, s.Name); len(children) > 0 {
		return succeededOf(children)
	}
	return ""
}

// operationSubSteps are the sub-steps of s to show beside the other steps. Of a loop, which may have any number of passes,
// those are the ones still going or gone wrong.
func operationSubSteps(op *v2alpha1.Operation, s *v2alpha1.OperationWorkflowStepStatus) []workflowv1alpha1.StepStatus {
	if !isOperationLoop(op, s.Name) {
		return s.SubStepsStatus
	}
	var out []workflowv1alpha1.StepStatus
	for _, pass := range s.SubStepsStatus {
		if pass.Phase != workflowv1alpha1.WorkflowStepPhaseSucceeded && pass.Phase != workflowv1alpha1.WorkflowStepPhaseSkipped {
			out = append(out, pass)
		}
	}
	return out
}

// printOperationStep shows everything there is to know of one step of op, in each of workflows.
func printOperationStep(cmd *cobra.Command, op *v2alpha1.Operation, workflows []v2alpha1.OperationWorkflowStatus, step string) error {
	found := false
	var steps []string
	if op.Status.Template != nil {
		for _, s := range op.Status.Template.Spec.Workflow.Steps {
			steps = append(steps, s.Name)
			for _, sub := range s.SubSteps {
				steps = append(steps, sub.Name)
			}
		}
	}
	out := &strings.Builder{}
	for i := range workflows {
		ws := &workflows[i]
		if out.Len() > 0 {
			out.WriteString("\n")
		}
		fmt.Fprintf(out, "Cluster: %s\nStep: %s\n", ws.Cluster, step)
		if !describeOperationStep(out, ws, step) {
			out.WriteString("Phase: not started\n")
			continue
		}
		found = true
	}
	if !found && !slices.Contains(steps, step) {
		return fmt.Errorf("operation %q has no step %s, only %s", op.Name, step, strings.Join(steps, ", "))
	}
	cmd.Print(out.String())
	return nil
}

// describeOperationStep writes how step of ws went, and reports whether it has started.
func describeOperationStep(out *strings.Builder, ws *v2alpha1.OperationWorkflowStatus, step string) bool {
	var is *workflowv1alpha1.StepStatus
	var subs []workflowv1alpha1.StepStatus
	var attempts []v2alpha1.OperationStepAttempt
	for i := range ws.Steps {
		if s := &ws.Steps[i]; s.Name == step {
			is, subs, attempts = &s.StepStatus, s.SubStepsStatus, s.Attempts
			break
		} else if j := slices.IndexFunc(s.SubStepsStatus, func(sub workflowv1alpha1.StepStatus) bool { return sub.Name == step }); j >= 0 {
			is = &s.SubStepsStatus[j]
			break
		}
	}
	if is == nil {
		return false
	}
	if is.Type != "" {
		fmt.Fprintf(out, "Type: %s\n", is.Type)
	}
	fmt.Fprintf(out, "Phase: %s\n", is.Phase)
	if is.Message != "" {
		fmt.Fprintf(out, "Message: %s\n", is.Message)
	}
	if !is.FirstExecuteTime.IsZero() {
		fmt.Fprintf(out, "Started: %s\n", is.FirstExecuteTime.Format(time.RFC3339))
	}
	names := []string{step}
	if len(subs) > 0 {
		table := newUITable()
		table.AddRow("STEP", "PHASE", "MESSAGE")
		for _, sub := range subs {
			names = append(names, sub.Name)
			table.AddRow(sub.Name, sub.Phase, sub.Message)
		}
		fmt.Fprintln(out, table)
	}
	if children := dispatchedBy(ws, names...); len(children) > 0 {
		table := newUITable()
		table.MaxColWidth = 253
		table.AddRow("OPERATION", "TEMPLATE", "COMPONENT", "CLUSTER", "PHASE", "MESSAGE")
		for _, c := range children {
			table.AddRow(c.Name, c.Template, c.Component, c.Cluster, c.Phase, c.Message)
		}
		fmt.Fprintln(out, table)
	}
	if len(attempts) > 0 {
		table := newUITable()
		table.AddRow("ATTEMPT", "PHASE", "STARTED", "MESSAGE")
		for _, a := range attempts {
			started := ""
			if !a.StartTime.IsZero() {
				started = a.StartTime.Format(time.RFC3339)
			}
			table.AddRow(a.AttemptNumber, a.Phase, started, a.Message)
		}
		fmt.Fprintf(out, "Attempt history:\n%s\n", table)
	}
	return true
}

// operationLine is one line of an Operation's tree, with what is drawn under it.
type operationLine struct {
	name, what, count, phase string
	message                  string
	under                    []operationLine
}

// operationTree is op as a tree: its workflows, their steps, and the Operations those started. A child is as its parent
// recorded it. One that started others itself is read for them, and is a leaf once it has been collected.
func operationTree(ctx context.Context, k8sClient client.Client, op *v2alpha1.Operation, workflows []v2alpha1.OperationWorkflowStatus) (operationLine, error) {
	root := operationLine{name: op.Name, phase: string(op.Status.Phase), message: op.Status.Message}
	if t := op.Spec.Target; t != nil {
		root.what = string(t.Kind) + "/" + t.Name
	}
	for i := range workflows {
		ws := &workflows[i]
		at := operationLine{name: ws.Cluster, phase: operationWorkflowPhase(ws), message: ws.Message}
		steps, err := operationStepLines(ctx, k8sClient, op, ws)
		if err != nil {
			return operationLine{}, err
		}
		at.under = steps
		root.under = append(root.under, at)
	}
	return root, nil
}

// untold is message, a step's own, unless its children say it all: they are over, and each that went wrong says why.
func untold(message string, children []v2alpha1.OperationChild) string {
	if len(children) == 0 || slices.ContainsFunc(children, func(c v2alpha1.OperationChild) bool {
		return !c.Over() || c.Phase != v2alpha1.OperationPhaseSucceeded && c.Message == ""
	}) {
		return message
	}
	return ""
}

func operationStepLines(ctx context.Context, k8sClient client.Client, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus) ([]operationLine, error) {
	var out []operationLine
	for i := range ws.Steps {
		s := &ws.Steps[i]
		line := operationLine{name: s.Name, what: s.Type, count: operationStepCount(op, ws, s), phase: string(s.Phase), message: untold(s.Message, dispatchedBy(ws, s.Name))}
		children, err := operationChildLines(ctx, k8sClient, op, ws, s.Name)
		if err != nil {
			return nil, err
		}
		line.under = children
		for _, sub := range operationSubSteps(op, s) {
			children, err := operationChildLines(ctx, k8sClient, op, ws, sub.Name)
			if err != nil {
				return nil, err
			}
			under := operationLine{name: sub.Name, what: sub.Type, phase: string(sub.Phase), message: untold(sub.Message, dispatchedBy(ws, sub.Name)), under: children}
			if started := dispatchedBy(ws, sub.Name); len(started) > 0 {
				under.count = succeededOf(started)
			}
			line.under = append(line.under, under)
		}
		out = append(out, line)
	}
	return out, nil
}

func operationChildLines(ctx context.Context, k8sClient client.Client, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, step string) ([]operationLine, error) {
	var out []operationLine
	for _, c := range dispatchedBy(ws, step) {
		line := operationLine{name: c.Name, what: string(v2alpha1.OperationTargetComponent) + "/" + c.Component, phase: string(c.Phase), message: c.Message}
		if rest, ok := strings.CutPrefix(c.Name, op.Name+"-"+step+"-"); ok {
			line.name = "…-" + rest
		}
		if line.phase == "" {
			line.phase = string(v2alpha1.OperationPhasePending)
		}
		child := &v2alpha1.Operation{}
		if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: c.Name}, child); err != nil && !kerrors.IsNotFound(err) {
			return nil, err
		}
		for i := range child.Status.Workflows {
			its := &child.Status.Workflows[i]
			if len(its.Children) == 0 {
				continue
			}
			steps, err := operationStepLines(ctx, k8sClient, child, its)
			if err != nil {
				return nil, err
			}
			line.under = append(line.under, steps...)
		}
		out = append(out, line)
	}
	return out, nil
}

// String draws l and all under it, in columns.
func (l operationLine) String() string {
	type row struct {
		cells   [4]string
		message string // which has the line to itself, after the branches in cells[0]
	}
	var rows []row
	var widths [4]int
	var draw func(l operationLine, first, rest string)
	draw = func(l operationLine, first, rest string) {
		r := row{cells: [4]string{first + l.name, l.what, l.count, l.phase}}
		for i, c := range r.cells {
			widths[i] = max(widths[i], utf8.RuneCountInString(c))
		}
		rows = append(rows, r)
		if l.message != "" {
			branch := rest
			if len(l.under) > 0 {
				branch = rest + "│  "
			}
			for _, m := range strings.Split(strings.TrimSpace(l.message), "\n") {
				rows = append(rows, row{cells: [4]string{branch}, message: m})
			}
		}
		for i, u := range l.under {
			if i == len(l.under)-1 {
				draw(u, rest+"└─ ", rest+"   ")
			} else {
				draw(u, rest+"├─ ", rest+"│  ")
			}
		}
	}
	draw(l, "", "")
	out := &strings.Builder{}
	for _, r := range rows {
		line := r.cells[0] + r.message
		if r.message == "" {
			line = ""
			for i, c := range r.cells {
				if widths[i] > 0 {
					line += c + strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c)+2)
				}
			}
		}
		out.WriteString(strings.TrimRight(line, " ") + "\n")
	}
	return out.String()
}

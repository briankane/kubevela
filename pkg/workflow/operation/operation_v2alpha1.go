/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/format"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"
	"github.com/kubevela/workflow/pkg/cue/model/sets"
	wfTypes "github.com/kubevela/workflow/pkg/types"
	wfUtils "github.com/kubevela/workflow/pkg/utils"

	v2alpha1 "github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/sources"
)

// Ask requests asked of op, for KubeVela to do once its webhook has checked that whoever cli acts as may.
func Ask(ctx context.Context, cli client.Client, op *v2alpha1.Operation, asked v2alpha1.OperationRequest, opts ...client.SubResourcePatchOption) error {
	// A merge patch keeps what it does not name, so what the request leaves out is cleared by name.
	request := map[string]interface{}{"action": asked.Action, "cluster": nil, "step": nil, "force": nil, "failedOnly": nil, "by": nil, "time": nil}
	if asked.Cluster != "" {
		request["cluster"] = asked.Cluster
	}
	if asked.Step != "" {
		request["step"] = asked.Step
	}
	if asked.Force {
		request["force"] = true
	}
	if asked.FailedOnly {
		request["failedOnly"] = true
	}
	raw, err := json.Marshal(map[string]interface{}{"status": map[string]interface{}{"request": request}})
	if err != nil {
		return err
	}
	return cli.Status().Patch(ctx, op, client.RawPatch(types.MergePatchType, raw), opts...)
}

// checkQualifiers is why the force, failedOnly or cluster of request does not go with its action, or nil.
func checkQualifiers(op *v2alpha1.Operation, request *v2alpha1.OperationRequest, phase v2alpha1.OperationPhase) error {
	if request.Force && request.Action != v2alpha1.OperationActionRestart {
		return fmt.Errorf("force applies to a restart only")
	}
	if request.FailedOnly && request.Action != v2alpha1.OperationActionRestart {
		return fmt.Errorf("failedOnly applies to a restart only")
	}
	if request.RefreshInputs && request.Action != v2alpha1.OperationActionRestart {
		return fmt.Errorf("refreshInputs applies to a restart only")
	}
	if request.Only {
		switch {
		case request.Action != v2alpha1.OperationActionRestart:
			return fmt.Errorf("only applies to a restart only")
		case request.Step == "":
			return fmt.Errorf("only runs one step again, so it takes a step")
		case request.FailedOnly:
			return fmt.Errorf("only and failedOnly do not go together")
		}
	}
	if request.Cluster != "" {
		if request.Action != v2alpha1.OperationActionRestart {
			return fmt.Errorf("only a restart may name a cluster: a %s is for the whole run", request.Action)
		}
		if len(op.Status.Workflows) > 0 && len(selected(op, request.Cluster)) == 0 {
			return fmt.Errorf("operation %s does not run in cluster %s", op.Name, request.Cluster)
		}
		// While others go on, a restart would ask again for an approval they are already past.
		if len(op.Spec.Clusters) > 1 && !op.IsTerminal() {
			return fmt.Errorf("operation %s is %s: one cluster is restarted once the run is over", op.Name, phase)
		}
	}
	return nil
}

// Check is why request cannot be done to op as it stands, or nil. steps is what is known of op's (operation.Assess).
func Check(op *v2alpha1.Operation, request *v2alpha1.OperationRequest, steps *oamoperation.Assessment) error {
	phase := op.Status.Phase
	if phase == "" {
		phase = v2alpha1.OperationPhasePending
	}
	if err := checkQualifiers(op, request, phase); err != nil {
		return err
	}
	switch request.Action {
	case v2alpha1.OperationActionTerminate:
		if op.IsTerminal() {
			return fmt.Errorf("operation %s is already %s", op.Name, phase)
		}
		if request.Step != "" {
			return fmt.Errorf("a terminate ends the whole run, so it names no step")
		}
		return nil
	case v2alpha1.OperationActionSuspend:
		if phase != v2alpha1.OperationPhaseRunning {
			return fmt.Errorf("operation %s is %s, and only a Running one can be suspended", op.Name, phase)
		}
	case v2alpha1.OperationActionResume:
		// One cluster may be Suspended while another goes on.
		if phase != v2alpha1.OperationPhaseSuspended && (phase != v2alpha1.OperationPhaseRunning || !anySuspended(op)) {
			return fmt.Errorf("operation %s is %s, and only a Suspended one can be resumed", op.Name, phase)
		}
		if len(op.Status.Starting) > 0 {
			if request.Step != "" {
				return fmt.Errorf("operation %s goes on as a whole after KubeVela stopped during a step, so a resume names no step", op.Name)
			}
			return nil
		}
		if op.AwaitsApproval() && !anySuspended(op) {
			return fmt.Errorf("operation %s waits for approval, not to be resumed", op.Name)
		}
	case v2alpha1.OperationActionApprove:
		return checkApproval(op, request)
	case v2alpha1.OperationActionRestart:
		if op.Spec.Migration != nil && phase == v2alpha1.OperationPhaseSucceeded {
			return fmt.Errorf("operation %s has migrated the component to %s, and the type it had is gone", op.Name, op.Spec.Migration.To)
		}
		switch phase {
		case v2alpha1.OperationPhaseSucceeded, v2alpha1.OperationPhaseFailed, v2alpha1.OperationPhaseCancelled, v2alpha1.OperationPhaseSuspended:
		default:
			return fmt.Errorf("operation %s is %s: terminate or suspend it before restarting it", op.Name, phase)
		}
	default:
		return fmt.Errorf("unknown action %q", request.Action)
	}
	return checkSteps(op, request, steps)
}

// checkSteps is why request cannot act on op's steps as they stand, or nil.
func checkSteps(op *v2alpha1.Operation, request *v2alpha1.OperationRequest, steps *oamoperation.Assessment) error {
	acts := acting(op, request)
	if request.Step != "" && len(acts) == 0 {
		return fmt.Errorf("operation %s has run no step %s%s", op.Name, request.Step, inCluster(request.Cluster))
	}
	if request.Action != v2alpha1.OperationActionRestart {
		return nil
	}
	if request.Only {
		for _, ws := range acts {
			if why := notAlone(op, ws, request.Step); len(why) > 0 {
				return fmt.Errorf("operation %s cannot run step %s alone%s: %s. Restart from it instead", op.Name, request.Step, inCluster(ws.Cluster), strings.Join(why, ", "))
			}
		}
	}
	from := startingPoints(acts, request)
	if request.FailedOnly && len(from) == 0 {
		return fmt.Errorf("operation %s started no other Operation%s that did not succeed", op.Name, inCluster(request.Cluster))
	}
	if busy := stillRunning(from); len(busy) > 0 {
		return fmt.Errorf("operation %s started %s, not over yet: terminate it, or wait, before restarting it", op.Name, strings.Join(busy, ", "))
	}
	if request.Force {
		return nil
	}
	var why []string
	if done := succeeded(acts); request.FailedOnly {
		// What succeeded is left as it is.
	} else if len(op.Status.Workflows) > 1 && len(done) > 0 {
		why = append(why, "it has Succeeded in "+strings.Join(done, ", "))
	} else if op.Status.Phase == v2alpha1.OperationPhaseSucceeded {
		why = append(why, "it has Succeeded")
	}
	if again := runAgain(op, from, request, steps); len(again) > 0 {
		why = append(why, fmt.Sprintf("this runs %s again, and no definition says that is safe (idempotent: true)", oamoperation.StepNames(op, again)))
	}
	if len(why) > 0 {
		return fmt.Errorf("restarting operation %s needs force: %s", op.Name, strings.Join(why, "; "))
	}
	return nil
}

// notAlone is what keeps step of ws from running with every other step left as it is: one that is not over, which would run
// too, and one after it that failed, or was skipped because it did, which would stay so.
func notAlone(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, step string) []string {
	written := op.Status.Template.Spec.Workflow.Steps
	ran, group, order := map[string]workflowv1alpha1.StepStatus{}, "", []string(nil)
	for _, s := range ws.Steps {
		ran[s.Name] = s.StepStatus
		for _, sub := range s.SubStepsStatus {
			ran[sub.Name] = sub
		}
	}
	for _, s := range written {
		order = append(order, s.Name)
		for _, sub := range s.SubSteps {
			if sub.Name == step {
				group = s.Name
			}
		}
	}
	after := operationStepDependency(written, step, ws.Mode.Steps == workflowv1alpha1.WorkflowModeDAG)
	if group != "" {
		after = operationStepDependency(written, step, ws.Mode.SubSteps == workflowv1alpha1.WorkflowModeDAG)
		after = append(after, operationStepDependency(written, group, ws.Mode.Steps == workflowv1alpha1.WorkflowModeDAG)...)
		order = nil
		for _, s := range written {
			if s.Name != group {
				order = append(order, s.Name)
				continue
			}
			for _, sub := range s.SubSteps {
				order = append(order, sub.Name)
			}
		}
	}
	var why []string
	for _, name := range order {
		s, follows := ran[name], slices.Contains(after, name)
		switch {
		case name == step:
		case !wfTypes.IsStepFinish(s.Phase, s.Reason):
			why = append(why, name+" has not finished")
		case follows && s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed:
			why = append(why, name+" failed")
		case follows && s.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped && ran[step].Phase == workflowv1alpha1.WorkflowStepPhaseFailed:
			why = append(why, name+" was skipped when it failed")
		}
	}
	return why
}

// selected are the workflows of op in cluster, or all of them when it is "".
func selected(op *v2alpha1.Operation, cluster string) []*v2alpha1.OperationWorkflowStatus {
	var out []*v2alpha1.OperationWorkflowStatus
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; cluster == "" || ws.Cluster == cluster {
			out = append(out, ws)
		}
	}
	return out
}

// acting are the workflows of op that request acts on: where it names a step, those that have run it.
func acting(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) []*v2alpha1.OperationWorkflowStatus {
	return slices.DeleteFunc(selected(op, request.Cluster), func(ws *v2alpha1.OperationWorkflowStatus) bool {
		return request.Step != "" && !hasStep(ws, request.Step)
	})
}

func succeeded(workflows []*v2alpha1.OperationWorkflowStatus) []string {
	var out []string
	for _, ws := range workflows {
		if ws.Phase == workflowv1alpha1.WorkflowStateSucceeded {
			out = append(out, ws.Cluster)
		}
	}
	return out
}

func inCluster(cluster string) string {
	if cluster == "" {
		return ""
	}
	return " in cluster " + cluster
}

// anySuspended reports whether a suspend step, or somebody, holds a workflow of op.
func anySuspended(op *v2alpha1.Operation) bool {
	return slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool {
		return !oamoperation.WorkflowOver(&ws) && ws.Suspend
	})
}

// startingPoint is where a restart takes up a workflow: from step, or from its beginning when that is "".
type startingPoint struct {
	*v2alpha1.OperationWorkflowStatus
	step string
}

// startingPoints are where request restarts workflows. With failedOnly those whose children all succeeded are left alone.
func startingPoints(workflows []*v2alpha1.OperationWorkflowStatus, request *v2alpha1.OperationRequest) []startingPoint {
	var out []startingPoint
	for _, ws := range workflows {
		if !request.FailedOnly {
			out = append(out, startingPoint{ws, request.Step})
			continue
		}
		i := slices.IndexFunc(ws.Children, func(c v2alpha1.OperationChild) bool {
			return c.Phase != v2alpha1.OperationPhaseSucceeded && (request.Step == "" || c.Step == request.Step) && hasStep(ws, c.Step)
		})
		if i >= 0 {
			out = append(out, startingPoint{ws, ws.Children[i].Step})
		}
	}
	return out
}

// stillRunning are the children that workflows started and that are not over.
func stillRunning(workflows []startingPoint) []string {
	var out []string
	for _, ws := range workflows {
		for _, c := range ws.Children {
			if c.Phase != "" && !c.Over() {
				out = append(out, c.Name)
			}
		}
	}
	return out
}

// runAgain are the steps op has run that restarting workflows would run a second time, less those steps says are safe.
func runAgain(op *v2alpha1.Operation, workflows []startingPoint, request *v2alpha1.OperationRequest, steps *oamoperation.Assessment) []v2alpha1.OperationStepRef {
	var again []v2alpha1.OperationStepRef
	for _, ref := range op.Status.Starting {
		// Whatever a restart from a step leaves alone, these run.
		if request.Cluster == "" || ref.Cluster == request.Cluster {
			again = append(again, ref)
		}
	}
	if op.Status.Template == nil {
		return again
	}
	written := op.Status.Template.Spec.Workflow.Steps
	typeOf := map[string]string{}
	for _, s := range written {
		typeOf[s.Name] = s.Type
		for _, sub := range s.SubSteps {
			typeOf[sub.Name] = sub.Type
		}
	}
	for _, w := range workflows {
		ws := w.DeepCopy()
		reset := ws.Steps
		if w.step != "" {
			var err error
			if _, reset, _, err = cleanOperationStatusFromStep(written, ws.Steps, ws.Mode, w.step, request.Only); err != nil {
				continue
			}
		}
		held := unstarted(op, ws.Cluster)
		add := func(s workflowv1alpha1.StepStatus) {
			if s.Phase == "" || s.Phase == workflowv1alpha1.WorkflowStepPhasePending || s.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped {
				return
			}
			if ref := (v2alpha1.OperationStepRef{Cluster: ws.Cluster, Step: s.Name}); !steps.SafeAgain(s.Name, typeOf[s.Name]) && !slices.Contains(again, ref) {
				again = append(again, ref)
			}
		}
		for _, s := range reset {
			if held[s.Name] {
				continue
			}
			add(s.StepStatus)
			for _, sub := range s.SubStepsStatus {
				add(sub)
			}
		}
	}
	return again
}

// hasStep reports whether step, or a sub-step of that name, has a status in ws.
func hasStep(ws *v2alpha1.OperationWorkflowStatus, step string) bool {
	return slices.ContainsFunc(ws.Steps, func(s v2alpha1.OperationWorkflowStepStatus) bool {
		return s.Name == step || slices.ContainsFunc(s.SubStepsStatus, func(sub workflowv1alpha1.StepStatus) bool { return sub.Name == step })
	})
}

// Apply does request to op's status, for the caller to write. A restart also clears, through cli, what the steps to run
// again recorded; live reads that record past any cache. Doing it twice is the same as doing it once.
func Apply(ctx context.Context, live client.Reader, cli client.Client, op *v2alpha1.Operation, request *v2alpha1.OperationRequest) error {
	steps, err := oamoperation.Assess(ctx, live, op.Status.Template, op.Status.ChildTemplates)
	if err != nil {
		return err
	}
	if err := Check(op, request, steps); err != nil {
		return err
	}
	o := operator{live: live, cli: cli, operation: op}
	switch request.Action {
	case v2alpha1.OperationActionSuspend:
		return o.suspend(request.Step)
	case v2alpha1.OperationActionResume:
		return o.resume(request.Step)
	case v2alpha1.OperationActionTerminate:
		o.terminate()
		return nil
	case v2alpha1.OperationActionApprove:
		approve(op, request)
		return nil
	default:
		if err := o.restart(ctx, request); err != nil {
			return err
		}
		op.Status.Approval = nil
		if op.Status.Resolved != nil {
			op.Status.Resolved.Approval = nil
		}
		if request.StepSession == "" || op.Status.Template != nil && oamoperation.NeedsDirectGrant(&op.Status.Template.Spec) {
			op.Status.Approval = &v2alpha1.OperationApprovalStatus{RestartedBy: request.By}
		}
		return nil
	}
}

type operator struct {
	live      client.Reader
	cli       client.Client
	operation *v2alpha1.Operation
}

// unwrapSteps copies out the plain engine-shaped status wfUtils.OperateSteps
// (the one vendored helper this file calls directly) expects -- it takes
// []workflowv1alpha1.WorkflowStepStatus, not our own
// []v2alpha1.OperationWorkflowStepStatus. Pair with rewrapSteps to write the
// mutations back.
func unwrapSteps(steps []v2alpha1.OperationWorkflowStepStatus) []workflowv1alpha1.WorkflowStepStatus {
	if len(steps) == 0 {
		return nil
	}
	out := make([]workflowv1alpha1.WorkflowStepStatus, len(steps))
	for i, s := range steps {
		out[i] = s.WorkflowStepStatus
	}
	return out
}

// rewrapSteps writes engineSteps (as mutated in place by wfUtils.OperateSteps)
// back into ws, preserving each entry's own Attempts.
func rewrapSteps(ws []v2alpha1.OperationWorkflowStepStatus, engineSteps []workflowv1alpha1.WorkflowStepStatus) {
	for i := range ws {
		ws[i].WorkflowStepStatus = engineSteps[i]
	}
}

// running are the workflows of the run that have not ended.
func (wo operator) running() ([]*v2alpha1.OperationWorkflowStatus, error) {
	all := selected(wo.operation, "")
	if len(all) == 0 {
		return nil, fmt.Errorf("operation %q has not started a workflow yet", wo.operation.Name)
	}
	return slices.DeleteFunc(all, oamoperation.WorkflowOver), nil
}

func (wo operator) suspend(step string) error {
	workflows, err := wo.running()
	if err != nil {
		return err
	}
	found := step == ""
	for _, ws := range workflows {
		found = suspendIn(ws, step) || found
	}
	if !found {
		return fmt.Errorf("step %s is not running", step)
	}
	wo.operation.Status.Phase = v2alpha1.OperationPhaseSuspended
	return nil
}

// suspendIn holds ws at what it is running, or at step when that is given, and reports whether it was running step.
func suspendIn(ws *v2alpha1.OperationWorkflowStatus, step string) bool {
	steps := unwrapSteps(ws.Steps)
	found := step == ""

	for i, s := range steps {
		for j, sub := range s.SubStepsStatus {
			if sub.Phase != workflowv1alpha1.WorkflowStepPhaseRunning {
				continue
			}
			if step == "" {
				wfUtils.OperateSteps(steps, i, j, workflowv1alpha1.WorkflowStepPhaseSuspending)
			} else if step == sub.Name {
				wfUtils.OperateSteps(steps, i, j, workflowv1alpha1.WorkflowStepPhaseSuspending)
				found = true
				break
			}
		}
		if s.Phase != workflowv1alpha1.WorkflowStepPhaseRunning {
			continue
		}
		if step == "" {
			wfUtils.OperateSteps(steps, i, -1, workflowv1alpha1.WorkflowStepPhaseSuspending)
		} else if step == s.Name {
			wfUtils.OperateSteps(steps, i, -1, workflowv1alpha1.WorkflowStepPhaseSuspending)
			found = true
			break
		}
	}
	if found {
		ws.Suspend = true
		rewrapSteps(ws.Steps, steps)
	}
	return found
}

func (wo operator) resume(step string) error {
	if op := wo.operation; len(op.Status.Starting) > 0 {
		op.Status.Starting = nil
		if !anySuspended(op) {
			op.Status.Phase, op.Status.Message = v2alpha1.OperationPhaseRunning, ""
			return nil
		}
	}
	workflows, err := wo.running()
	if err != nil {
		return err
	}
	found := step == ""
	for _, ws := range workflows {
		found = resumeIn(ws, step) || found
	}
	if !found {
		return fmt.Errorf("step %s is not suspended", step)
	}
	wo.operation.Status.Phase = v2alpha1.OperationPhaseRunning
	wo.operation.Status.Message = ""
	wo.operation.Status.StartsAt = nil
	return nil
}

// resumeIn lets ws go on from what it is suspended at, or from step when that is given, and reports whether it was
// suspended at step.
func resumeIn(ws *v2alpha1.OperationWorkflowStatus, step string) bool {
	steps := unwrapSteps(ws.Steps)
	found := step == ""

	for i, s := range steps {
		for j, sub := range s.SubStepsStatus {
			if sub.Phase != workflowv1alpha1.WorkflowStepPhaseSuspending {
				continue
			}
			if step == "" {
				wfUtils.OperateSteps(steps, i, j, workflowv1alpha1.WorkflowStepPhaseRunning)
			} else if step == sub.Name {
				wfUtils.OperateSteps(steps, i, j, workflowv1alpha1.WorkflowStepPhaseRunning)
				found = true
				break
			}
		}
		if s.Phase != workflowv1alpha1.WorkflowStepPhaseSuspending {
			continue
		}
		if step == "" {
			wfUtils.OperateSteps(steps, i, -1, workflowv1alpha1.WorkflowStepPhaseRunning)
		} else if step == s.Name {
			wfUtils.OperateSteps(steps, i, -1, workflowv1alpha1.WorkflowStepPhaseRunning)
			found = true
			break
		}
	}
	if found {
		ws.Suspend = false
		rewrapSteps(ws.Steps, steps)
	}
	return found
}

// restart does request: the workflows it acts on start over, or go on from its step.
func (wo operator) restart(ctx context.Context, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	acts := acting(op, request)
	op.Status.CompletionTime = nil
	op.Status.Message = ""
	op.Status.StartsAt = nil
	op.Status.Starting = slices.DeleteFunc(op.Status.Starting, func(ref v2alpha1.OperationStepRef) bool {
		return request.Cluster == "" || ref.Cluster == request.Cluster
	})
	if len(op.Status.Starting) == 0 {
		op.Status.Starting = nil
	}
	if len(op.Status.Workflows) == 0 {
		// It failed before its first step, so it starts over.
		op.Status.Phase = v2alpha1.OperationPhasePending
		return nil
	}
	for _, ws := range startingPoints(acts, request) {
		if request.RefreshInputs {
			at := metav1.Now()
			if request.Time != nil {
				at = *request.Time
			}
			ws.Sources, ws.SourcesRefreshedAt = nil, &at
		} else if ws.step == "" {
			ws.SourcesRefreshedAt = nil
		}
		if err := wo.restartFrom(ctx, ws.OperationWorkflowStatus, ws.step, request); err != nil {
			return err
		}
	}
	op.Status.Phase = v2alpha1.OperationPhaseRunning
	return nil
}

// restartFrom resets step of ws and what follows it, or the whole workflow when step is empty: only step itself
// when request says so, and with its failedOnly less the children step started that succeeded.
func (wo operator) restartFrom(ctx context.Context, ws *v2alpha1.OperationWorkflowStatus, step string, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	if step != "" {
		if err := wo.restartFromStep(ctx, ws, step, request); err != nil {
			return err
		}
	} else {
		// Whole-workflow restart: every recorded step is being re-attempted,
		// so snapshot everything before the wipe. Mirrors RestartWorkflow's
		// whole-workflow path exactly, including deleting the old
		// context-backend ConfigMap -- the wipe below drops the reference to
		// it, so leaving the object behind would just leak it.
		if ws.ContextBackend != nil {
			cm := &corev1.ConfigMap{}
			err := wo.live.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: ws.ContextBackend.Name}, cm)
			switch {
			case err == nil:
				if err := client.IgnoreNotFound(wo.cli.Delete(ctx, cm)); err != nil {
					return err
				}
			case !kerrors.IsNotFound(err):
				return err
			}
		}
		snapshotAttempts(ws, ws.Steps)
		ws.Mode = oamv1alpha1.WorkflowExecuteMode{}
		ws.Phase = ""
		ws.Message = ""
		ws.Suspend = false
		ws.SuspendState = ""
		ws.Terminated = false
		ws.Finished = false
		ws.ContextBackend = nil
		ws.Steps = nil
		ws.Children = nil
		ws.Sources = nil
		ws.StartTime = metav1.Time{}
		ws.EndTime = metav1.Time{}
	}
	return nil
}

// restartFromStep is the --step counterpart to the whole-workflow wipe in
// restartFrom: it resets only the target step and its dependency set (in
// Operations' default sequential mode, that's every step positioned after
// it), and strips the same step+dependency set's recorded outputs from the
// context-backend ConfigMap so a step before the restart point still hands
// its already-recorded output to a restarted step reading it via
// `inputs: [{from: ...}]`.
func (wo operator) restartFromStep(ctx context.Context, ws *v2alpha1.OperationWorkflowStatus, stepName string, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	if op.Status.Template == nil {
		return fmt.Errorf("operation %q has not resolved a template yet", op.Name)
	}

	// Mirrors RestartFromStep exactly: a step-scoped restart still has to
	// clear the whole-run flags a prior terminal run left behind, not just
	// the target step's own status. Missing this left Terminated (or
	// Suspend/Finished) stuck at true from the original run, so the engine
	// reported the workflow terminated/failed again on the very next
	// reconcile regardless of how the restarted step itself turned out.
	//
	// Phase/Message/SuspendState are also cleared here, purely so a status
	// read in the brief window before the next reconcile overwrites them
	// doesn't show a stale terminal phase/message from the run being
	// restarted -- the embedded engine itself never reads these back as
	// input (only Terminated gates re-execution, per
	// checkWorkflowTerminated), so this is cosmetic, not a correctness fix.
	// Mode is deliberately left alone: it's the workflow's configured
	// DAG/sequential execution mode, not run state, and zeroing it would
	// silently revert a DAG-mode template back to sequential.
	ws.Terminated = false
	ws.Suspend = false
	ws.Finished = false
	ws.Phase = ""
	ws.Message = ""
	ws.SuspendState = ""
	if !ws.EndTime.IsZero() {
		ws.EndTime = metav1.Time{}
	}

	steps := op.Status.Template.Spec.Workflow.Steps

	stepStatus, affected, dependency, err := cleanOperationStatusFromStep(steps, ws.Steps, ws.Mode, stepName, request.Only)
	if err != nil {
		return err
	}

	var cm *corev1.ConfigMap
	if ws.ContextBackend != nil {
		cm = &corev1.ConfigMap{}
		err := wo.live.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: ws.ContextBackend.Name}, cm)
		switch {
		case err == nil:
		case kerrors.IsNotFound(err):
			// Mirrors the whole-workflow path: a ConfigMap that's already
			// gone just means there's no recorded context to clean up, not
			// a reason to abort the restart.
			cm = nil
		default:
			return err
		}
	}

	snapshotAttempts(ws, affected)
	ws.Steps = stepStatus
	keep := ""
	if request.FailedOnly {
		keep = stepName
	}
	forgetChildren(ws, affected, keep)

	if cm != nil && cm.Data != nil {
		s, err := clearOperationContextVars(steps, cm.Data[wfContext.ConfigMapKeyVars], stepName, dependency)
		if err != nil {
			return err
		}
		cm.Data[wfContext.ConfigMapKeyVars] = s
		if request.RefreshInputs {
			delete(cm.Data, sources.PinnedSourcesKey)
		}
		if err := wo.cli.Update(ctx, cm); err != nil {
			return err
		}
	}
	return nil
}

// forgetChildren has the steps in affected choose and start their children afresh. The one called keep starts again only
// those of its children that did not succeed.
func forgetChildren(ws *v2alpha1.OperationWorkflowStatus, affected []v2alpha1.OperationWorkflowStepStatus, keep string) {
	reset := map[string]bool{}
	for _, s := range affected {
		reset[s.Name] = true
		for _, sub := range s.SubStepsStatus {
			reset[sub.Name] = true
		}
	}
	ws.Children = slices.DeleteFunc(ws.Children, func(c v2alpha1.OperationChild) bool { return reset[c.Step] && c.Step != keep })
	for i := range ws.Children {
		if c := &ws.Children[i]; c.Step == keep && c.Phase != v2alpha1.OperationPhaseSucceeded {
			c.Phase, c.Message = "", ""
		}
	}
}

// terminate ends the run where it stands.
func (wo operator) terminate() {
	op := wo.operation
	op.Status.Phase = v2alpha1.OperationPhaseCancelled
	op.Status.Message = ""
	now := metav1.Now()
	op.Status.CompletionTime = &now
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; !oamoperation.WorkflowOver(ws) {
			End(op, ws, workflowv1alpha1.WorkflowStateTerminated, wfTypes.StatusReasonTerminate, "")
		}
	}
}

// End ends ws, one of op's workflows, in phase and says why. What it was running has failed, for reason.
func End(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, phase workflowv1alpha1.WorkflowRunPhase, reason, why string) {
	ws.Phase, ws.Message = phase, why
	ws.Terminated, ws.Suspend = true, false
	endActiveSteps(ws, unstarted(op, ws.Cluster), reason)
}

// endActiveSteps flips any step or sub-step still Running/Suspending
// to Failed, mirroring the embedded engine's own TerminateWorkflow -- without
// this, a terminated Operation could keep steps reading as still in
// progress even though the whole run is now terminal. One of held never
// started, so it has no attempt to record.
func endActiveSteps(ws *v2alpha1.OperationWorkflowStatus, held map[string]bool, reason string) {
	for i := range ws.Steps {
		step := &ws.Steps[i]
		if step.Phase == workflowv1alpha1.WorkflowStepPhaseRunning || step.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
			step.Phase = workflowv1alpha1.WorkflowStepPhaseFailed
			step.Reason = reason
			if !held[step.Name] {
				step.Attempts = append(step.Attempts, v2alpha1.OperationStepAttempt{AttemptNumber: int64(len(step.Attempts) + 1),
					ID: step.ID, Phase: step.Phase, Message: step.Message, Reason: step.Reason, StartTime: step.FirstExecuteTime})
			}
		}
		for j := range step.SubStepsStatus {
			sub := &step.SubStepsStatus[j]
			if sub.Phase == workflowv1alpha1.WorkflowStepPhaseRunning || sub.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
				sub.Phase = workflowv1alpha1.WorkflowStepPhaseFailed
				sub.Reason = reason
			}
		}
	}
}

// snapshotAttempts preserves affected steps' Attempts -- already recorded
// by the controller the moment each one completed (see recordStepCompletion
// in pkg/controller/.../operation/generator.go, called every reconcile, not
// just at restart) -- into ws.StepAttempts (pending re-attachment once the
// step's entry reappears -- see that field's doc), before
// restartFrom/restartFromStep removes the live entry. affected lists the
// step (and sub-step) status entries being reset -- for a whole-workflow
// restart that's every entry in ws.Steps; for a --step restart it's only
// the target step and its dependency set.
//
// Sub-steps aren't wrapped (no nested Attempts field of their own -- see
// OperationWorkflowStepStatus's doc), so recordStepCompletion never runs
// for them; their attempt history is still computed here, from their
// current status directly, the way top-level steps' used to be before the
// controller took over logging those.
func snapshotAttempts(ws *v2alpha1.OperationWorkflowStatus, affected []v2alpha1.OperationWorkflowStepStatus) {
	if ws.StepAttempts == nil {
		ws.StepAttempts = map[string][]v2alpha1.OperationStepAttempt{}
	}
	for _, s := range affected {
		if len(s.Attempts) > 0 {
			ws.StepAttempts[s.Name] = s.Attempts
		}
		for _, sub := range s.SubStepsStatus {
			// A sub-step still Running/Suspending when a restart snapshots
			// it hasn't actually completed -- recording it here would log a
			// non-terminal snapshot as though it were a finished attempt.
			if !wfTypes.IsStepFinish(sub.Phase, sub.Reason) {
				continue
			}
			recordAttempt(ws, sub.Name, sub)
		}
	}
}

func recordAttempt(ws *v2alpha1.OperationWorkflowStatus, name string, s workflowv1alpha1.StepStatus) {
	ws.StepAttempts[name] = append(ws.StepAttempts[name], v2alpha1.OperationStepAttempt{
		AttemptNumber: int64(len(ws.StepAttempts[name]) + 1),
		Phase:         s.Phase,
		Message:       s.Message,
		Reason:        s.Reason,
		StartTime:     s.FirstExecuteTime,
	})
}

// cleanOperationStatusFromStep resets stepName (and, in Operations' default
// sequential mode, every step positioned after it) so it re-executes.
// Mirrors github.com/kubevela/workflow/pkg/utils.CleanStatusFromStep, minus
// the "can not restart from a non-failed step" precondition. Returns the
// reset step status, the affected status entries (so the caller can
// snapshot them before they're gone), and the dependency set by name (so
// the caller can clear the same steps' recorded outputs from the
// context-backend ConfigMap).
func cleanOperationStatusFromStep(steps []oamv1alpha1.WorkflowStep, stepStatus []v2alpha1.OperationWorkflowStepStatus, mode oamv1alpha1.WorkflowExecuteMode, stepName string, only bool) ([]v2alpha1.OperationWorkflowStepStatus, []v2alpha1.OperationWorkflowStepStatus, []string, error) {
	dependents := func(name string, dag bool) []string {
		if only {
			return nil
		}
		return operationStepDependency(steps, name, dag)
	}
	found := false
	var affected []v2alpha1.OperationWorkflowStepStatus
	dependency := make([]string, 0)

	for i, step := range stepStatus {
		if step.Name == stepName {
			dependency = dependents(stepName, mode.Steps == workflowv1alpha1.WorkflowModeDAG)
			affected = selectStepStatus(dependency, stepStatus, stepName, false)
			stepStatus = deleteOperationStepStatus(dependency, stepStatus, stepName, false)
			found = true
			break
		}
		for _, sub := range step.SubStepsStatus {
			if sub.Name == stepName {
				subDependency := dependents(stepName, mode.SubSteps == workflowv1alpha1.WorkflowModeDAG)
				affected = []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: sub}}}
				for _, s := range step.SubStepsStatus {
					if slices.Contains(subDependency, s.Name) {
						affected = append(affected, v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: s}})
					}
				}
				stepStatus[i].SubStepsStatus = deleteOperationSubStepStatus(subDependency, step.SubStepsStatus, stepName)
				stepStatus[i].Phase = workflowv1alpha1.WorkflowStepPhaseRunning
				stepStatus[i].Reason = ""
				stepDependency := dependents(step.Name, mode.Steps == workflowv1alpha1.WorkflowModeDAG)
				affected = append(affected, selectStepStatus(stepDependency, stepStatus, stepName, true)...)
				stepStatus = deleteOperationStepStatus(stepDependency, stepStatus, stepName, true)
				dependency = mergeUniqueStrings(subDependency, stepDependency)
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		return nil, nil, nil, fmt.Errorf("step %s not found", stepName)
	}
	return stepStatus, affected, dependency, nil
}

// selectStepStatus returns the status entries that deleteOperationStepStatus
// would remove -- i.e. the ones being reset -- so the caller can snapshot
// them first.
func selectStepStatus(dependency []string, steps []v2alpha1.OperationWorkflowStepStatus, stepName string, group bool) []v2alpha1.OperationWorkflowStepStatus {
	var selected []v2alpha1.OperationWorkflowStepStatus
	for _, step := range steps {
		if group && slices.Contains(dependency, step.Name) {
			selected = append(selected, step)
			continue
		}
		if !group && (slices.Contains(dependency, step.Name) || step.Name == stepName) {
			selected = append(selected, step)
		}
	}
	return selected
}

func deleteOperationStepStatus(dependency []string, steps []v2alpha1.OperationWorkflowStepStatus, stepName string, group bool) []v2alpha1.OperationWorkflowStepStatus {
	status := make([]v2alpha1.OperationWorkflowStepStatus, 0, len(steps))
	for _, step := range steps {
		if group && !slices.Contains(dependency, step.Name) {
			status = append(status, step)
			continue
		}
		if !group && !slices.Contains(dependency, step.Name) && step.Name != stepName {
			status = append(status, step)
		}
	}
	return status
}

func deleteOperationSubStepStatus(dependency []string, subSteps []workflowv1alpha1.StepStatus, stepName string) []workflowv1alpha1.StepStatus {
	status := make([]workflowv1alpha1.StepStatus, 0, len(subSteps))
	for _, step := range subSteps {
		if !slices.Contains(dependency, step.Name) && step.Name != stepName {
			status = append(status, step)
		}
	}
	return status
}

// operationStepDependency mirrors the unexported getStepDependency helper in
// github.com/kubevela/workflow/pkg/utils -- reimplemented here because that
// helper isn't exported and the exported free functions around it (
// RestartWorkflow, RestartFromStep) operate on a *WorkflowRun, not an
// Operation.
func operationStepDependency(steps []oamv1alpha1.WorkflowStep, stepName string, dag bool) []string {
	if !dag {
		dependency := make([]string, 0)
		for i, step := range steps {
			if step.Name == stepName {
				for index := i + 1; index < len(steps); index++ {
					dependency = append(dependency, steps[index].Name)
				}
				return dependency
			}
			for j, sub := range step.SubSteps {
				if sub.Name == stepName {
					for index := j + 1; index < len(step.SubSteps); index++ {
						dependency = append(dependency, step.SubSteps[index].Name)
					}
					return dependency
				}
			}
		}
		return dependency
	}

	dependsOn := make(map[string][]string)
	stepOutputs := make(map[string]string)
	for _, step := range steps {
		for _, output := range step.Outputs {
			stepOutputs[output.Name] = step.Name
		}
		dependsOn[step.Name] = step.DependsOn
		for _, sub := range step.SubSteps {
			for _, output := range sub.Outputs {
				stepOutputs[output.Name] = sub.Name
			}
			dependsOn[sub.Name] = sub.DependsOn
		}
	}
	for _, step := range steps {
		for _, input := range step.Inputs {
			if name, ok := stepOutputs[input.From]; ok && !slices.Contains(dependsOn[step.Name], name) {
				dependsOn[step.Name] = append(dependsOn[step.Name], name)
			}
		}
		for _, sub := range step.SubSteps {
			for _, input := range sub.Inputs {
				if name, ok := stepOutputs[input.From]; ok && !slices.Contains(dependsOn[sub.Name], name) {
					dependsOn[sub.Name] = append(dependsOn[sub.Name], name)
				}
			}
		}
	}
	return findStepDependents(stepName, dependsOn)
}

func findStepDependents(stepName string, dependsOn map[string][]string) []string {
	dependency := make([]string, 0)
	for step, deps := range dependsOn {
		for _, dep := range deps {
			if dep == stepName {
				dependency = append(dependency, step)
				dependency = append(dependency, findStepDependents(step, dependsOn)...)
			}
		}
	}
	return dependency
}

func mergeUniqueStrings(a, b []string) []string {
	for _, item := range b {
		if !slices.Contains(a, item) {
			a = append(a, item)
		}
	}
	return a
}

// clearOperationContextVars strips the recorded outputs of stepName and its
// dependency set from the context-backend ConfigMap's CUE vars document.
// Mirrors the unexported clearContextVars helper in
// github.com/kubevela/workflow/pkg/utils, for the same reason
// operationStepDependency does.
// nolint:staticcheck
func clearOperationContextVars(steps []oamv1alpha1.WorkflowStep, varsCUE string, stepName string, dependency []string) (string, error) {
	outputs := make([]string, 0)
	for _, step := range steps {
		if step.Name == stepName || slices.Contains(dependency, step.Name) {
			for _, output := range step.Outputs {
				outputs = append(outputs, output.Name)
			}
		}
		for _, sub := range step.SubSteps {
			if sub.Name == stepName || slices.Contains(dependency, sub.Name) {
				for _, output := range sub.Outputs {
					outputs = append(outputs, output.Name)
				}
			}
		}
	}

	v := cuecontext.New().CompileString(varsCUE)
	node := v.Syntax(cue.ResolveReferences(true))
	x, ok := node.(*ast.StructLit)
	if !ok {
		return "", fmt.Errorf("value is not a struct lit")
	}
	element := make([]ast.Decl, 0)
	for i := range x.Elts {
		if field, ok := x.Elts[i].(*ast.Field); ok {
			label := strings.Trim(sets.LabelStr(field.Label), `"`)
			if !slices.Contains(outputs, label) {
				element = append(element, field)
			}
		}
	}
	x.Elts = element
	b, err := format.Node(x)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

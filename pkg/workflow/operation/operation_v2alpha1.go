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
	"reflect"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"
	wfexpressions "github.com/kubevela/workflow/pkg/expressions"
	wfBuiltin "github.com/kubevela/workflow/pkg/tasks/builtin"
	wfTypes "github.com/kubevela/workflow/pkg/types"
	wfUtils "github.com/kubevela/workflow/pkg/utils"

	v2alpha1 "github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/sources"
)

// Ask requests asked of op, for KubeVela to do once its webhook has checked that whoever cli acts as may.
func Ask(ctx context.Context, cli client.Client, op *v2alpha1.Operation, asked v2alpha1.OperationRequest, opts ...client.SubResourcePatchOption) error {
	// KubeVela writes these.
	asked.StepSession, asked.By, asked.Person, asked.Invoker, asked.Time = "", "", "", nil, nil
	given, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&asked)
	if err != nil {
		return err
	}
	// A merge patch keeps what it does not name, so what the request leaves out is cleared by name.
	request := map[string]interface{}{}
	for t, i := reflect.TypeOf(asked), 0; i < t.NumField(); i++ {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		request[name] = given[name]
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
	case v2alpha1.OperationActionSkip:
		return checkSkip(op, request)
	case v2alpha1.OperationActionRestart:
		if op.Status.Skipped != nil {
			return fmt.Errorf("operation %s was skipped, and what waited for it has gone on", op.Name)
		}
		if op.Spec.Migration != nil && phase == v2alpha1.OperationPhaseSucceeded {
			return fmt.Errorf("operation %s has migrated the component to %s, and the type it had is gone", op.Name, op.Spec.Migration.To)
		}
		if op.Spec.Removal != nil && phase == v2alpha1.OperationPhaseSucceeded {
			return fmt.Errorf("operation %s has removed %s %s", op.Name, op.Spec.Target.Kind, op.Spec.Target.Name)
		}
		if up := op.Spec.Upgrade; up != nil && phase == v2alpha1.OperationPhaseSucceeded {
			return fmt.Errorf("operation %s has upgraded %s %s to %s", op.Name, strings.ToLower(string(op.Spec.Target.Kind[:1]))+string(op.Spec.Target.Kind[1:]), op.Spec.Target.Name, up.To)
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

// checkSkip is why request cannot have the change that waits for op go on without it, or nil.
func checkSkip(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) error {
	switch {
	case !op.Hooked():
		return fmt.Errorf("nothing waits for operation %s", op.Name)
	case request.Step != "":
		return fmt.Errorf("a skip is of the whole run, so it names no step")
	case op.Status.Phase == v2alpha1.OperationPhaseSucceeded:
		return fmt.Errorf("operation %s has Succeeded, and what waited for it has gone on", op.Name)
	case op.Status.Skipped != nil:
		return fmt.Errorf("operation %s was skipped already", op.Name)
	}
	return nil
}

// skip ends op, if it is not over, and lets the change that waits for it go on.
func skip(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) {
	if !op.IsTerminal() {
		Cancel(op, "skipped by "+whoAsked(request))
	}
	op.Status.Skipped = &v2alpha1.OperationSkipped{By: whoAsked(request), Time: metav1.Now()}
	if request.Time != nil {
		op.Status.Skipped.Time = *request.Time
	}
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
				said := make([]string, len(why))
				for i := range why {
					said[i] = why[i].Message
				}
				return &oamoperation.Refusal{Causes: why, Message: fmt.Sprintf("operation %s cannot run step %s alone%s: %s. Restart from it instead",
					op.Name, request.Step, inCluster(ws.Cluster), strings.Join(said, ", "))}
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
	var causes []metav1.StatusCause
	done := succeeded(acts)
	switch {
	case request.FailedOnly:
		// What succeeded is left as it is.
	case len(op.Status.Workflows) > 1 && len(done) > 0:
		why = append(why, "it has Succeeded in "+strings.Join(done, ", "))
	case op.Status.Phase == v2alpha1.OperationPhaseSucceeded:
		why = append(why, "it has Succeeded")
	}
	if len(why) > 0 {
		for _, c := range done {
			causes = append(causes, oamoperation.ClusterCause(oamoperation.CauseSucceeded, c, "it has Succeeded"))
		}
	}
	if again := runAgain(op, from, request, steps); len(again) > 0 {
		why = append(why, fmt.Sprintf("this runs %s again, and no definition says that is safe (idempotent: true)", oamoperation.StepNames(op, again)))
		for _, ref := range again {
			causes = append(causes, oamoperation.StepCause(oamoperation.CauseNotRepeatable, ref, "no definition says step "+ref.Step+" is safe to run again"))
		}
	}
	if len(why) > 0 {
		return &oamoperation.Refusal{Causes: causes, Message: fmt.Sprintf("restarting operation %s needs force: %s", op.Name, strings.Join(why, "; "))}
	}
	return nil
}

// notAlone is what keeps step of ws from running with every other step left as it is: one that is not over, which would run
// too, and one after it that failed, or was skipped because it did, which would stay so.
func notAlone(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, step string) []metav1.StatusCause {
	because := func(name, is string) metav1.StatusCause {
		return oamoperation.StepCause(oamoperation.CauseNotAlone, v2alpha1.OperationStepRef{Cluster: ws.Cluster, Step: name}, name+is)
	}
	written := op.Status.Template.Spec.Workflow.Steps
	_, follow, _, err := resetSteps(written, ws, loopKeys(written, ws), step, false)
	if err != nil {
		return []metav1.StatusCause{oamoperation.ClusterCause(oamoperation.CauseNotAlone, ws.Cluster, err.Error())}
	}
	after, ran, holder := map[string]bool{}, map[string]workflowv1alpha1.StepStatus{}, workflowv1alpha1.WorkflowStepStatus{}
	for _, s := range follow {
		after[s.Name] = true
		for _, sub := range s.SubStepsStatus {
			after[sub.Name] = true
		}
	}
	for _, s := range ws.Steps {
		ran[s.Name] = s.StepStatus
		for _, sub := range s.SubStepsStatus {
			ran[sub.Name] = sub
			if sub.Name == step {
				holder = s.WorkflowStepStatus
			}
		}
	}
	var why []metav1.StatusCause
	var others []string
	for _, s := range written {
		switch {
		case s.Name != holder.Name:
			others = append(others, s.Name)
		case s.ForEach == nil:
			for _, sub := range s.SubSteps {
				others = append(others, sub.Name)
			}
		default:
			if holder.Reason == wfTypes.StatusReasonTerminate {
				why = append(why, because(s.Name, " has not finished"))
			}
			for _, pass := range holder.SubStepsStatus {
				others = append(others, pass.Name)
			}
		}
	}
	for _, name := range others {
		s := ran[name]
		switch {
		case name == step:
		case !wfTypes.IsStepFinish(s.Phase, s.Reason):
			why = append(why, because(name, " has not finished"))
		case after[name] && s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed:
			why = append(why, because(name, " failed"))
		case after[name] && s.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped && ran[step].Phase == workflowv1alpha1.WorkflowStepPhaseFailed:
			why = append(why, because(name, " was skipped when it failed"))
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
	for _, w := range workflows {
		ws := w.OperationWorkflowStatus
		keys := loopKeys(written, ws)
		reset := ws.Steps
		if w.step != "" {
			var err error
			if _, reset, _, err = resetSteps(written, ws, keys, w.step, request.Only); err != nil {
				continue
			}
		}
		held := unstarted(op, ws.Cluster)
		add := func(name string, phase workflowv1alpha1.WorkflowStepPhase, is oamv1alpha1.WorkflowStepBase) {
			if phase == "" || phase == workflowv1alpha1.WorkflowStepPhasePending || phase == workflowv1alpha1.WorkflowStepPhaseSkipped {
				return
			}
			if ref := (v2alpha1.OperationStepRef{Cluster: ws.Cluster, Step: name}); !steps.SafeAgain(is.Name, is.Type) && !slices.Contains(again, ref) {
				again = append(again, ref)
			}
		}
		for _, s := range reset {
			if held[s.Name] {
				continue
			}
			is, _ := writtenAs(written, ws, keys, s.Name)
			add(s.Name, s.Phase, is)
			for _, sub := range s.SubStepsStatus {
				is, pass := writtenAs(written, ws, keys, sub.Name)
				name := sub.Name
				if pass {
					// The loop runs again as a whole.
					name = is.Name
				}
				add(name, sub.Phase, is)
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
	steps, err := oamoperation.Assess(op.Status.Template, op.Status.ChildTemplates)
	if err != nil {
		return err
	}
	if err := Check(op, request, steps); err != nil {
		return err
	}
	if request.Action == v2alpha1.OperationActionApprove {
		links, err := people.LoadLinks(ctx, live)
		if err != nil {
			return err
		}
		if err := CheckApprover(op, request, links); err != nil {
			return err
		}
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
	case v2alpha1.OperationActionSkip:
		skip(op, request)
		return nil
	default:
		if err := o.restart(ctx, request); err != nil {
			return err
		}
		op.Status.Approval = nil
		if op.Status.Resolved != nil {
			op.Status.Resolved.Approval = nil
		}
		goOnFor(op, request)
		if request.StepSession == "" || op.Status.Template != nil && oamoperation.NeedsDirectGrant(&op.Status.Template.Spec) {
			op.Status.Approval = &v2alpha1.OperationApprovalStatus{RestartedBy: whoAsked(request)}
		}
		return nil
	}
}

// goOnFor has op, restarted by request, go on for whoever asked. What KubeVela started for a change stays its own.
func goOnFor(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) {
	if request.Invoker == nil || oamoperation.OfAChange(op) {
		return
	}
	op.Status.Restarted = &v2alpha1.OperationRestarted{OperationInvoker: *request.Invoker.DeepCopy(), Time: metav1.Now().Rfc3339Copy(), StepSession: request.StepSession}
	op.Status.FirstStepTime = nil
	if tmpl := op.Status.Template; tmpl != nil && op.Status.Resolved != nil && oamoperation.AsInvoker(tmpl.Spec.RunAs) {
		op.Status.Resolved.RunAs = request.Invoker.User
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

// restartFromStep resets step of ws and, unless request is for it only, what follows it. What earlier steps wrote to the
// workflow's context stays, for the steps that read it.
func (wo operator) restartFromStep(ctx context.Context, ws *v2alpha1.OperationWorkflowStatus, stepName string, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	if op.Status.Template == nil {
		return fmt.Errorf("operation %q has not resolved a template yet", op.Name)
	}

	// The engine does nothing in a workflow still marked as over. Its mode is how it is configured, and stays.
	ws.Terminated = false
	ws.Suspend = false
	ws.Finished = false
	ws.Phase = ""
	ws.Message = ""
	ws.SuspendState = ""
	if !ws.EndTime.IsZero() {
		ws.EndTime = metav1.Time{}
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

	stepStatus, affected, cm, err := resetSteps(op.Status.Template.Spec.Workflow.Steps, ws, cm, stepName, request.Only)
	if err != nil {
		return err
	}
	snapshotAttempts(ws, affected)
	ws.Steps = stepStatus
	keep := ""
	if request.FailedOnly {
		keep = stepName
	}
	forgetChildren(ws, affected, keep)

	if cm == nil {
		return nil
	}
	if request.RefreshInputs {
		delete(cm.Data, sources.PinnedSourcesKey)
	}
	return wo.cli.Update(ctx, cm)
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
	ws.Terminated, ws.Finished, ws.Suspend = true, true, false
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

// resetSteps takes step out of the status of ws, to run again, with every step that follows it unless only is given. It
// returns the status left, what was taken out, and kept, the workflow's context, without what those steps wrote to it. ws is
// not changed. step may be a sub-step, or a pass of a loop.
func resetSteps(steps []oamv1alpha1.WorkflowStep, ws *v2alpha1.OperationWorkflowStatus, kept *corev1.ConfigMap, step string, only bool) (left, taken []v2alpha1.OperationWorkflowStepStatus, _ *corev1.ConfigMap, err error) {
	mode := ws.Mode
	if only {
		steps, mode = independent(steps)
	} else {
		steps = wfexpressions.StepsWithReadDependencies(steps, &mode, celexpr.Roots...)
	}
	was, found := make([]workflowv1alpha1.WorkflowStepStatus, len(ws.Steps)), false
	restart := func(s *workflowv1alpha1.StepStatus) {
		if s.Name == step {
			// The engine restarts a workflow from a failed step only. An Operation may from any.
			s.Phase, found = workflowv1alpha1.WorkflowStepPhaseFailed, true
		}
	}
	for i := range ws.Steps {
		was[i] = *ws.Steps[i].WorkflowStepStatus.DeepCopy()
		restart(&was[i].StepStatus)
		for j := range was[i].SubStepsStatus {
			restart(&was[i].SubStepsStatus[j])
		}
	}
	if !found {
		return nil, nil, nil, fmt.Errorf("step %s not found", step)
	}
	is, kept, err := wfUtils.CleanStatusFromStep(steps, was, mode, kept, step)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, s := range ws.Steps {
		i := slices.IndexFunc(is, func(l workflowv1alpha1.WorkflowStepStatus) bool { return l.Name == s.Name })
		if i < 0 {
			taken = append(taken, s)
			continue
		}
		left = append(left, v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: is[i], Attempts: s.Attempts})
		for _, sub := range s.SubStepsStatus {
			if !slices.ContainsFunc(is[i].SubStepsStatus, func(l workflowv1alpha1.StepStatus) bool { return l.Name == sub.Name }) {
				taken = append(taken, v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: sub}})
			}
		}
	}
	return left, taken, kept, nil
}

// independent is steps with nothing waiting on anything, so that resetting one resets no other.
func independent(steps []oamv1alpha1.WorkflowStep) ([]oamv1alpha1.WorkflowStep, oamv1alpha1.WorkflowExecuteMode) {
	out := make([]oamv1alpha1.WorkflowStep, len(steps))
	for i := range steps {
		s := steps[i].DeepCopy()
		s.Mode, s.DependsOn, s.Inputs = workflowv1alpha1.WorkflowModeDAG, nil, nil
		if s.ForEach != nil {
			s.ForEach.Mode = workflowv1alpha1.WorkflowModeDAG
		}
		for j := range s.SubSteps {
			s.SubSteps[j].DependsOn, s.SubSteps[j].Inputs = nil, nil
		}
		out[i] = *s
	}
	return out, oamv1alpha1.WorkflowExecuteMode{Steps: workflowv1alpha1.WorkflowModeDAG, SubSteps: workflowv1alpha1.WorkflowModeDAG}
}

// loopKeys is a workflow context holding only the keys that the loops of ws name their items by, read from their passes'
// names: enough to tell which pass is which without the workflow's own.
func loopKeys(steps []oamv1alpha1.WorkflowStep, ws *v2alpha1.OperationWorkflowStatus) *corev1.ConfigMap {
	cm := &corev1.ConfigMap{Data: map[string]string{wfContext.ConfigMapKeyVars: "{}"}}
	for _, s := range steps {
		if s.ForEach == nil || len(s.ForEach.Key) == 0 {
			continue
		}
		i := slices.IndexFunc(ws.Steps, func(st v2alpha1.OperationWorkflowStepStatus) bool { return st.Name == s.Name })
		if i < 0 {
			continue
		}
		var keys []string
		for _, pass := range ws.Steps[i].SubStepsStatus {
			key, sub := strings.TrimPrefix(pass.Name, s.Name+"-"), ""
			for _, b := range s.SubSteps {
				// The longest, since one sub-step's name may end in another's.
				if strings.HasSuffix(key, "-"+b.Name) && len(b.Name) > len(sub) {
					sub = b.Name
				}
			}
			if sub != "" {
				key = strings.TrimSuffix(key, "-"+sub)
			}
			if !slices.Contains(keys, key) {
				keys = append(keys, key)
			}
		}
		if raw, err := json.Marshal(keys); err == nil {
			cm.Data[wfBuiltin.ItemLabelsKey(ws.Steps[i].ID)] = string(raw)
		}
	}
	return cm
}

// writtenAs is the step that the one called name in ws runs, and whether that is as a pass of a loop.
func writtenAs(steps []oamv1alpha1.WorkflowStep, ws *v2alpha1.OperationWorkflowStatus, keys *corev1.ConfigMap, name string) (is oamv1alpha1.WorkflowStepBase, pass bool) {
	for _, s := range steps {
		if s.Name == name {
			return s.WorkflowStepBase, false
		}
		for _, sub := range s.SubSteps {
			if sub.Name == name {
				return sub, false
			}
		}
		if s.ForEach == nil {
			continue
		}
		for _, st := range ws.Steps {
			if st.Name != s.Name {
				continue
			}
			labels := wfBuiltin.ItemLabels(func(paths ...string) string { return keys.Data[strings.Join(paths, ".")] }, st.ID)
			if is, ok := wfBuiltin.IterationTemplate(s, labels, name); ok {
				return is, true
			}
		}
	}
	return oamv1alpha1.WorkflowStepBase{}, false
}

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
package operation

import (
	"context"
	"fmt"
	"slices"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	monitorContext "github.com/kubevela/pkg/monitor/context"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"
	"github.com/kubevela/workflow/pkg/expressions"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// approvalGate holds the steps of one reconcile that nobody has approved yet.
type approvalGate struct {
	shut []string
	// unsafe are the top-level steps not to be run twice, true for those that only hold such steps. safeInside are the
	// sub-steps that may be.
	unsafe     map[string]bool
	safeInside map[string]bool
	// cluster is the one whose steps the gate now guards, and starting is told of an unsafe step there before it runs.
	cluster  string
	starting func(step string) error
	needed   int32
	given    int
	// reached are the steps that came to the gate.
	reached []v2alpha1.OperationStepRef
}

// enter has g guard the steps of cluster from here on.
func (g *approvalGate) enter(cluster string, starting func(step string) error) {
	g.cluster, g.starting = cluster, starting
}

// approvalGate is the gate op's steps meet: open to all of them once enough people have approved.
func (r *Reconciler) approvalGate(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget) (*approvalGate, error) {
	spec := &op.Status.Template.Spec
	a, err := opoperation.Assess(ctx, r.Client, op.Status.Template, op.Status.ChildTemplates)
	if err != nil {
		return nil, err
	}
	g := &approvalGate{}
	if !covered(op) {
		matched, err := matchRules(ctx, op, target)
		if err != nil {
			return nil, err
		}
		g.shut, g.needed = a.Held(spec, matched)
	}
	if a := op.Status.Approval; a != nil {
		g.given = len(a.Approvals)
	}
	g.unsafe, g.safeInside = map[string]bool{}, map[string]bool{}
	for _, s := range opoperation.Unrepeatable(spec, a.Repeatable) {
		g.unsafe[s.Name] = len(s.SubSteps) > 0 || s.ForEach != nil
		for _, sub := range s.SubSteps {
			g.safeInside[sub.Name] = s.ForEach == nil && a.Repeatable[sub.Type]
		}
	}
	if g.given >= int(g.needed) {
		g.shut = nil
	}
	return g, nil
}

// matchRules works out, once for a run, which approval rules of op's template apply to it. One that matches in any
// cluster does, and so does one that cannot be worked out: a cluster out of reach is no way past an approval.
func matchRules(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget) (*v2alpha1.OperationResolvedApproval, error) {
	approval := op.Status.Template.Spec.Approval
	if approval == nil || len(approval.Rules) == 0 {
		return nil, nil
	}
	if op.Status.Resolved == nil {
		op.Status.Resolved = &v2alpha1.OperationResolved{}
	}
	if op.Status.Resolved.Approval != nil {
		return op.Status.Resolved.Approval, nil
	}
	evaluator, err := expressions.NewEvaluator(wfTypes.ExpressionOptions{}, nil, "")
	if err != nil {
		return nil, err
	}
	found := &v2alpha1.OperationResolvedApproval{}
	matched := make([]bool, len(approval.Rules))
	for i := range op.Status.Workflows {
		ws := &op.Status.Workflows[i]
		pCtx, unread := buildProcessContext(ctx, op, ws, target)
		for n, rule := range approval.Rules {
			if matched[n] {
				continue
			}
			holds, err := false, unread
			if err == nil {
				holds, err = evaluator.Condition(ctx, wfTypes.ExpressionStep{Name: "approval"}, rule.When, nil, pCtx, nil)
			}
			if matched[n] = holds || err != nil; !matched[n] {
				continue
			}
			match := v2alpha1.OperationMatchedRule{Rule: int32(n), Cluster: ws.Cluster} //nolint:gosec // there are 16 at most
			if err != nil {
				match.Message = err.Error()
			}
			found.Rules = append(found.Rules, match)
		}
	}
	op.Status.Resolved.Approval = found
	return found, nil
}

// covered reports whether whoever approved the Operation that dispatched op approved op with it: not where its template
// takes a grant of its own, nor once a person restarts it by itself.
func covered(op *v2alpha1.Operation) bool {
	return opoperation.IsChild(op) && !opoperation.NeedsDirectGrant(&op.Status.Template.Spec) &&
		(op.Status.Approval == nil || op.Status.Approval.RestartedBy == "")
}

func (g *approvalGate) message() string {
	missing := int(g.needed) - g.given
	noun := "approval"
	if missing > 1 {
		noun = "approvals"
	}
	return fmt.Sprintf("waiting for %d %s", missing, noun)
}

func (g *approvalGate) guard(runners []wfTypes.TaskRunner) []wfTypes.TaskRunner {
	out := slices.Clone(runners)
	for i, r := range runners {
		outer, unsafe := g.unsafe[r.Name()]
		switch {
		case slices.Contains(g.shut, r.Name()):
			out[i] = heldRunner{TaskRunner: r, gate: g}
		case unsafe:
			out[i] = unsafeRunner{TaskRunner: r, gate: g, outer: outer}
		}
	}
	return out
}

// heldRunner stops its step at the gate, once the step's if has let it that far.
type heldRunner struct {
	wfTypes.TaskRunner
	gate *approvalGate
}

// Run implements wfTypes.TaskRunner.
func (h heldRunner) Run(ctx wfContext.Context, options *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	held, checks := *options, options.PreCheckHooks
	held.PreCheckHooks = []wfTypes.TaskPreCheckHook{func(step oamv1alpha1.WorkflowStep, o *wfTypes.PreCheckOptions) (*wfTypes.PreCheckResult, error) {
		for _, check := range checks {
			result, err := check(step, o)
			// Its timeout has not begun: the step has not.
			if err != nil || result.Skip || result.Fail || result.Wait {
				return result, err
			}
		}
		h.gate.reached = append(h.gate.reached, v2alpha1.OperationStepRef{Cluster: h.gate.cluster, Step: h.Name()})
		return &wfTypes.PreCheckResult{Wait: true, Message: h.gate.message()}, nil
	}}
	return h.TaskRunner.Run(ctx, &held)
}

// unsafeRunner runs a step that is not to be run twice, or one with such steps inside it, whose own runners it wraps. The
// step is put on record before it runs, once its checks have let it that far, and its first failure is its last: the
// engine would try it again, up to wfTypes.MaxWorkflowStepErrorRetryTimes times.
type unsafeRunner struct {
	wfTypes.TaskRunner
	gate *approvalGate
	// outer is a group or loop, which does nothing itself.
	outer bool
}

// Run implements wfTypes.TaskRunner.
func (u unsafeRunner) Run(ctx wfContext.Context, options *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	own := *options
	own.Engine = unsafeEngine{Engine: options.Engine, gate: u.gate}
	if u.outer {
		return u.TaskRunner.Run(ctx, &own)
	}
	own.PreCheckHooks = append(slices.Clone(options.PreCheckHooks), func(oamv1alpha1.WorkflowStep, *wfTypes.PreCheckOptions) (*wfTypes.PreCheckResult, error) {
		if err := u.gate.starting(u.Name()); err != nil {
			return &wfTypes.PreCheckResult{Wait: true, Message: fmt.Sprintf("not run yet, as its start could not be recorded: %s", err)}, nil
		}
		return &wfTypes.PreCheckResult{}, nil
	})
	return u.TaskRunner.Run(onceContext{ctx}, &own)
}

// unsafeEngine runs what is inside a group or loop, each as an unsafe step but for those known to be safe.
type unsafeEngine struct {
	wfTypes.Engine
	gate *approvalGate
}

// Run implements wfTypes.Engine.
func (e unsafeEngine) Run(ctx monitorContext.Context, runners []wfTypes.TaskRunner, dag bool) error {
	out := slices.Clone(runners)
	for i, r := range runners {
		if !e.gate.safeInside[r.Name()] {
			out[i] = unsafeRunner{TaskRunner: r, gate: e.gate}
		}
	}
	return e.Engine.Run(ctx, out, dag)
}

// onceContext has the engine take a step's first failure for its last.
type onceContext struct{ wfContext.Context }

// IncreaseCountValueInMemory implements wfContext.Context.
func (c onceContext) IncreaseCountValueInMemory(paths ...string) int {
	n := c.Context.IncreaseCountValueInMemory(paths...)
	if len(paths) > 0 && paths[0] == wfTypes.ContextPrefixFailedTimes {
		return max(n, wfTypes.MaxWorkflowStepErrorRetryTimes)
	}
	return n
}

// record writes into op what waits at the gate, and Suspends op when nothing else in it is running.
func (g *approvalGate) record(op *v2alpha1.Operation) {
	if op.IsTerminal() {
		return
	}
	a := op.Status.Approval
	var waiting []v2alpha1.OperationStepRef
	busy := false
	for i := range op.Status.Workflows {
		ws := &op.Status.Workflows[i]
		if opoperation.WorkflowOver(ws) || queued(op, i) {
			continue
		}
		held := g.waitingIn(ws, a)
		waiting = append(waiting, held...)
		busy = busy || (ws.Phase != workflowv1alpha1.WorkflowStateSuspending && (len(held) == 0 || len(held) < runningSteps(ws)))
	}
	if len(waiting) == 0 {
		if a != nil && len(a.WaitingFor) > 0 {
			a.WaitingFor, a.ExpiresAt, op.Status.Message = nil, nil, ""
		}
		return
	}
	if a == nil {
		a = &v2alpha1.OperationApprovalStatus{}
		op.Status.Approval = a
	}
	if len(a.WaitingFor) == 0 {
		now := metav1.Now()
		a.Since, a.ExpiresAt = &now, nil
		if after := op.Status.Template.Spec.Approval; after != nil && after.ExpiresAfter != nil {
			a.ExpiresAt = &metav1.Time{Time: now.Add(after.ExpiresAfter.Duration)}
		}
	}
	a.WaitingFor, a.Needed = waiting, g.needed
	op.Status.Message = fmt.Sprintf("%s before %s", g.message(), opoperation.StepNames(op, waiting))
	if !busy {
		op.Status.Phase = v2alpha1.OperationPhaseSuspended
	}
}

// waitingIn are the steps of ws held at g. One still waits when the engine passed it over this time.
func (g *approvalGate) waitingIn(ws *v2alpha1.OperationWorkflowStatus, a *v2alpha1.OperationApprovalStatus) []v2alpha1.OperationStepRef {
	var out []v2alpha1.OperationStepRef
	for _, s := range ws.Steps {
		ref := v2alpha1.OperationStepRef{Cluster: ws.Cluster, Step: s.Name}
		if (s.Phase == workflowv1alpha1.WorkflowStepPhaseRunning || s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending) &&
			(slices.Contains(g.reached, ref) || (a != nil && slices.Contains(g.shut, s.Name) && slices.Contains(a.WaitingFor, ref))) {
			out = append(out, ref)
		}
	}
	return out
}

func runningSteps(ws *v2alpha1.OperationWorkflowStatus) int {
	n := 0
	for _, s := range ws.Steps {
		if s.Phase == workflowv1alpha1.WorkflowStepPhaseRunning {
			n++
		}
	}
	return n
}

// lapsed reports whether op waited for approval longer than its template allows.
func lapsed(op *v2alpha1.Operation) bool {
	return op.AwaitsApproval() && op.Status.Approval.ExpiresAt != nil && !time.Now().Before(op.Status.Approval.ExpiresAt.Time)
}

// untilLapse is how long to leave a waiting op: at most atMost, and not past its lapse.
func untilLapse(op *v2alpha1.Operation, atMost time.Duration) time.Duration {
	if op.AwaitsApproval() && op.Status.Approval.ExpiresAt != nil {
		return min(atMost, max(time.Until(op.Status.Approval.ExpiresAt.Time), time.Second))
	}
	return atMost
}

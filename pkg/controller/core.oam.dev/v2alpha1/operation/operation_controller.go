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

// Package operation runs Operations (KEP-2.15). Who may run one, against what and with which parameters is settled at
// admission, in pkg/webhook/core.oam.dev/v2alpha1/operation.
package operation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	xpevent "github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	monitorContext "github.com/kubevela/pkg/monitor/context"
	"github.com/kubevela/pkg/multicluster"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/kubevela/workflow/pkg/executor"
	wfgenerator "github.com/kubevela/workflow/pkg/generator"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	velacache "github.com/oam-dev/kubevela/pkg/cache"
	core "github.com/oam-dev/kubevela/pkg/controller/core.oam.dev"
	"github.com/oam-dev/kubevela/pkg/features"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	workflowoperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
	"github.com/oam-dev/kubevela/pkg/workflow/template"
)

// Reconciler reconciles an Operation object.
type Reconciler struct {
	client.Client
	// APIReader bypasses the manager's cache, so Reconcile's initial Get
	// can't read a stale op.Status right after its own status write.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	Recorder  xpevent.Recorder
	// StepClient and StepConfig are what steps reach clusters with. The client reads past the cache, so that every
	// request is made, and authorized, as the identity the steps run as.
	StepClient client.Client
	StepConfig *rest.Config
	// Decider says what the steps may do for whoever invoked an Operation (asking).
	Decider access.Decider
	// DefaultOperationTTL is how long a terminal Operation is kept before
	// being deleted, when the Operation itself sets no
	// spec.ttlSecondsAfterFinished. Zero disables the default (no automatic
	// deletion), threaded from core.Args.DefaultOperationTTLSeconds.
	DefaultOperationTTL time.Duration
	// TearDownOnly leaves every Operation alone but one that is being deleted, which would otherwise wait for good for
	// its finalizer.
	TearDownOnly bool
}

// +kubebuilder:rbac:groups=core.oam.dev,resources=operations,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.oam.dev,resources=operations/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.oam.dev,resources=operationtemplates,verbs=get;list;watch

// Reconcile runs an Operation's workflow to completion, doing first what status.request asks. A terminal Operation
// nobody asked anything of is only looked at to enforce its TTL.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logCtx := monitorContext.NewTraceContext(ctx, "").AddTag("operation", req.String(), "controller", "operation")
	logCtx.Info("start reconcile operation")
	defer logCtx.Commit("end reconcile operation")

	op := new(v2alpha1.Operation)
	if err := r.APIReader.Get(logCtx, req.NamespacedName, op); err != nil {
		if !kerrors.IsNotFound(err) {
			logCtx.Error(err, "get operation")
		}
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if op.DeletionTimestamp != nil {
		return r.tearDown(logCtx, op)
	}
	if r.TearDownOnly {
		return ctrl.Result{}, nil
	}
	if op.Status.Request != nil {
		if err := r.answer(logCtx, op); err != nil {
			return ctrl.Result{}, err
		}
	}
	hook, err := r.hookOf(logCtx, op)
	if err != nil {
		return ctrl.Result{}, err
	}
	at := deadline(op, hook)
	res, err := r.advance(logCtx, op, hook, at)
	if err == nil && at != nil && due(op, hook) {
		res = sooner(res, *at)
	}
	return res, err
}

// advance takes op, which hook has a change wait for until at, as far as it goes for now.
func (r *Reconciler) advance(logCtx monitorContext.Context, op *v2alpha1.Operation, hook *v2alpha1.OperationHook, at *time.Time) (ctrl.Result, error) {
	read := op.DeepCopy()
	if at != nil && due(op, hook) && !time.Now().Before(*at) {
		expire(op, hook)
	}
	if op.IsTerminal() {
		return r.finish(logCtx, read, op)
	}
	if controllerutil.AddFinalizer(op, v2alpha1.OperationFinalizer) {
		if err := r.Patch(logCtx, op, client.MergeFromWithOptions(read, client.MergeFromWithOptimisticLock{})); err != nil {
			return ctrl.Result{}, err
		}
		read = op.DeepCopy()
	}
	if len(op.Status.Starting) > 0 {
		return r.cutShort(logCtx, read, op)
	}
	if lapsed(op) {
		workflowoperation.Lapse(op)
		return r.finish(logCtx, read, op)
	}
	if why, err := r.sessionOver(logCtx, op); err != nil {
		return ctrl.Result{}, err
	} else if why != "" {
		workflowoperation.Cancel(op, why)
		return r.finish(logCtx, read, op)
	}

	// The template comes first: its scope decides whether a target is required at all.
	if op.Status.Template == nil {
		if op.Spec.Invoker == nil {
			return r.fail(logCtx, read, op, errors.New("the Operation names no invoker, so it was created while KubeVela's webhook was not asked, and nobody checked it"))
		}
		if len(op.Spec.Clusters) == 0 {
			return r.fail(logCtx, read, op, errors.New("the Operation names no clusters, so it was created while KubeVela's webhook was not asked, and nobody checked where it may run"))
		}
		if err := r.settle(logCtx, op); err != nil {
			if errors.Is(err, oamutil.ErrDefinitionNotRecorded) {
				return r.wait(logCtx, read, op, err)
			}
			return r.failOrRetry(logCtx, read, op, err)
		}
	}
	return r.run(logCtx, read, op)
}

// run takes op's target and does what it can of op's steps, which are settled.
func (r *Reconciler) run(logCtx monitorContext.Context, read, op *v2alpha1.Operation) (ctrl.Result, error) {
	kept, err := opoperation.ReadDefinitions(op.Status.Definitions)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}
	defs, err := stepDefinitions(op, kept)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}

	target, err := r.resolveTarget(logCtx, op, &op.Status.Template.Spec)
	if err != nil {
		if errors.Is(err, opoperation.ErrNoTarget) {
			workflowoperation.LoseTarget(op, err.Error())
		}
		return r.failOrRetry(logCtx, read, op, err)
	}

	heldBy, where, err := r.acquire(logCtx, op)
	if err != nil {
		return ctrl.Result{}, err
	}
	if heldBy != "" {
		// Those taken before it are given up when op ends, whether or not it ever starts.
		setCondition(op, v2alpha1.OperationConditionLeaseHeld, false, "Waiting", "")
		op.Status.WaitsFor = &v2alpha1.OperationWaitsFor{Operation: heldBy, Cluster: where}
		why := fmt.Errorf("waiting for operation %s, which has the same target", heldBy)
		if len(op.Spec.Clusters) > 1 {
			why = fmt.Errorf("%w in cluster %s", why, where)
		}
		return r.wait(logCtx, read, op, why)
	}
	started, err := begin(op, target)
	if err != nil {
		return r.fail(logCtx, read, op, err)
	}
	if started {
		if err := r.record(logCtx, read, op); err != nil {
			return ctrl.Result{}, err
		}
		read = op.DeepCopy()
	}

	stepCtx, err := r.stepContext(logCtx.GetContext(), op, target, defs)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}
	logCtx.SetContext(stepCtx)
	gate, err := r.approvalGate(logCtx.GetContext(), op, target)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}

	if left := untilStart(op, gate); left > 0 {
		op.Status.Phase = v2alpha1.OperationPhaseSuspended
		op.Status.Message = fmt.Sprintf("starts at %s: terminate it to cancel, or resume it to start now", op.Status.StartsAt.UTC().Format(time.RFC3339))
		if !equality.Semantic.DeepEqual(read.Status, op.Status) {
			if err := r.record(logCtx, read, op); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{RequeueAfter: min(left, suspendedRequeueInterval)}, nil
	}

	failFast := op.Status.Template.Spec.OnClusterFailure == v2alpha1.OperationClusterFailureFailFast
	down := r.disconnected(logCtx, op)
	for i := range op.Status.Workflows {
		if opoperation.WorkflowOver(&op.Status.Workflows[i]) {
			continue
		}
		// What one cluster did is on record before the next begins, so a stop leaves only one in doubt.
		if !equality.Semantic.DeepEqual(read.Status, op.Status) {
			conclude(op, gate)
			if err := r.record(logCtx, read, op); err != nil {
				return ctrl.Result{}, err
			}
			read = op.DeepCopy()
			if op.Status.Request != nil {
				// Somebody asked for something meanwhile, which comes first.
				return ctrl.Result{RequeueAfter: time.Second}, nil
			}
		}
		ws := &op.Status.Workflows[i]
		gate.enter(ws.Cluster, func(step string) error { return r.starting(logCtx, read, ws.Cluster, step) })
		if ws.StartTime.IsZero() && down[ws.Cluster] {
			workflowoperation.End(op, ws, workflowv1alpha1.WorkflowStateFailed, workflowoperation.StatusReasonDisconnected, "not run, since the cluster is disconnected")
		} else if err := r.runIn(logCtx, op, ws, target, defs, gate); err != nil {
			logCtx.Error(err, "run operation", "cluster", ws.Cluster)
			if ws.Message = err.Error(); ws.Phase == "" {
				ws.Phase = workflowv1alpha1.WorkflowStateInitializing
			}
			if !opoperation.Passing(err) {
				workflowoperation.End(op, ws, workflowv1alpha1.WorkflowStateFailed, wfTypes.StatusReasonTerminate, err.Error())
			}
		}
		noteFirstStep(op, ws, gate)
		if failFast && ws.Phase != workflowv1alpha1.WorkflowStateSucceeded {
			if opoperation.WorkflowOver(ws) {
				stopRest(op, ws.Cluster)
			}
			break
		}
	}

	conclude(op, gate)
	if op.IsTerminal() {
		return r.finish(logCtx, read, op)
	}
	if _, err := r.endChildren(logCtx, op); err != nil {
		// The next look finds them as they are.
		logCtx.Error(err, "end the Operations of steps that are over")
	}
	if err := r.record(logCtx, read, op); err != nil {
		return ctrl.Result{}, err
	}
	if op.Status.Phase == v2alpha1.OperationPhaseSuspended {
		return ctrl.Result{RequeueAfter: untilLapse(op, suspendedRequeueInterval)}, nil
	}
	return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
}

// disconnected are the clusters of op known to be down, each of which would hold up the others for as long as a request to
// it takes to time out. An Operation on one cluster alone holds nothing up, and may be what repairs it, so it has none.
func (r *Reconciler) disconnected(logCtx monitorContext.Context, op *v2alpha1.Operation) map[string]bool {
	if len(op.Spec.Clusters) < 2 || !utilfeature.DefaultFeatureGate.Enabled(features.EnableClusterInfrastructure) {
		return nil
	}
	clusters, err := planeneeds.Load(logCtx.GetContext(), r.Client)
	if err != nil {
		logCtx.Error(err, "look for disconnected clusters")
		return nil
	}
	down := map[string]bool{}
	for name, sc := range clusters {
		down[name] = sc.Status.Connection == v1beta1.ConnectionStateDisconnected
	}
	return down
}

// runIn does what it can of op's steps in ws's cluster. An error is about the cluster or what is in it, and leaves the
// other clusters be.
func (r *Reconciler) runIn(logCtx monitorContext.Context, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus,
	target *resolvedTarget, defs map[string]*v1beta1.WorkflowStepDefinition, gate *approvalGate) error {
	dispatcher := &dispatcher{Reconciler: r, ctx: logCtx.GetContext(), op: op, ws: ws, target: target, late: map[string]bool{}}
	stepCtx := oamprovidertypes.WithDispatchOperations(logCtx.GetContext(), dispatcher.dispatch)
	stepCtx = oamprovidertypes.WithControlWorkflow(stepCtx, r.workflowControl(logCtx.GetContext(), op))
	stepCtx = oamprovidertypes.WithWriteStatus(stepCtx, r.statusWriter(logCtx.GetContext(), op, ws.Cluster))
	migrated := false
	stepCtx = oamprovidertypes.WithMigrateComponent(stepCtx, migration(op, func() { migrated = true }))
	stepCtx = oamprovidertypes.WithRemoveTarget(stepCtx, r.removal(logCtx.GetContext(), op))
	stepCtx = oamprovidertypes.WithUpgradeTarget(stepCtx, r.upgrade(logCtx.GetContext(), op))
	logCtx.SetContext(stepCtx)
	if gone, err := r.goneFrom(stepCtx, op, target, ws.Cluster); err != nil {
		return err
	} else if gone != "" {
		workflowoperation.End(op, ws, workflowv1alpha1.WorkflowStateFailed, workflowoperation.StatusReasonTargetDeleted, gone)
		return nil
	}
	if ws.Suspend && ws.StartTime.IsZero() {
		// The engine takes a workflow that has not started for one nobody suspended.
		ws.Phase = workflowv1alpha1.WorkflowStateSuspending
		return nil
	}

	pCtx, err := buildProcessContext(stepCtx, op, ws, target)
	if err != nil {
		return err
	}
	expressions, err := r.expressions(stepCtx, op, ws, pCtx)
	if err != nil {
		return err
	}
	instance := buildWorkflowInstance(op, ws)
	executor.InitializeWorkflowInstance(instance)

	runners, err := wfgenerator.GenerateRunners(logCtx, instance, wfTypes.StepGeneratorOptions{
		Compiler:       providers.DefaultCompiler.Get(),
		ProcessCtx:     pCtx,
		TemplateLoader: template.NewWorkflowStepTemplateRevisionLoader(opoperation.HoldStepDefinitions(op, defs), r.Client.RESTMapper()),
		Expressions:    expressions,
	})
	if err != nil {
		return err
	}
	runners = dispatcher.untilTimeout(gate.guard(withFreshTarget(runners, func() error {
		if migrated {
			if err := r.moved(stepCtx, op, ws, target, pCtx); err != nil {
				return err
			}
			migrated = false
		}
		return target.fill(stepCtx, pCtx, ws)
	})))

	phase, execErr := executor.New(instance).ExecuteRunners(logCtx, runners)
	*ws = operationWorkflowStatusFromEngine(instance.Status, *ws)
	// The engine leaves both to whoever runs it.
	ws.Phase = phase
	ws.Finished = opoperation.WorkflowOver(ws)
	if execErr != nil {
		logCtx.Error(execErr, "execute operation workflow", "cluster", ws.Cluster)
		ws.Message = execErr.Error()
	}
	return nil
}

// goneFrom says why op's target is no longer in cluster, or "".
func (r *Reconciler) goneFrom(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget, cluster string) (string, error) {
	if !target.inApplication() || target.in(cluster) != nil || op.Status.Template.Spec.Attach.Once() {
		return "", nil
	}
	// The cache may not have caught up with what the webhook saw.
	live, err := opoperation.PlacementsOf(ctx, velacache.PastCache(r.Client, r.APIReader), target.app, op)
	if err != nil {
		return "", err
	}
	target.placements = live
	if target.in(cluster) != nil {
		return "", nil
	}
	return fmt.Sprintf("%s %s is not in cluster %s any more", strings.ToLower(string(op.Spec.Target.Kind)), op.Spec.Target.Name, cluster), nil
}

// stopRest ends the clusters op has not run in, since it failed in cluster.
func stopRest(op *v2alpha1.Operation, cluster string) {
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; !opoperation.WorkflowOver(ws) {
			workflowoperation.End(op, ws, workflowv1alpha1.WorkflowStateTerminated, wfTypes.StatusReasonTerminate, "not run, since it failed in "+cluster)
		}
	}
}

// queued reports whether the i-th workflow of op has not started because one before it is not over.
func queued(op *v2alpha1.Operation, i int) bool {
	return op.Status.Workflows[i].Phase == "" && op.Status.Template.Spec.OnClusterFailure == v2alpha1.OperationClusterFailureFailFast &&
		slices.ContainsFunc(op.Status.Workflows[:i], func(ws v2alpha1.OperationWorkflowStatus) bool { return !opoperation.WorkflowOver(&ws) })
}

// whyFailed is what the workflow ws says of its failure, or else its first step that failed.
func whyFailed(ws *v2alpha1.OperationWorkflowStatus) string {
	if ws.Message != "" {
		return ws.Message
	}
	for i := range ws.Steps {
		if ws.Steps[i].Phase != workflowv1alpha1.WorkflowStepPhaseFailed {
			continue
		}
		at := ws.Steps[i].StepStatus
		for _, sub := range ws.Steps[i].SubStepsStatus {
			if sub.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
				at = sub
				break
			}
		}
		if at.Message == "" {
			return fmt.Sprintf("step %s failed", at.Name)
		}
		return fmt.Sprintf("step %s failed: %s", at.Name, at.Message)
	}
	return ""
}

// conclude gives op the phase its workflows come to, and says who must approve what waits at gate.
func conclude(op *v2alpha1.Operation, gate *approvalGate) {
	var succeeded, failed, stopped []string
	var why string
	running := false
	for i := range op.Status.Workflows {
		switch ws := &op.Status.Workflows[i]; ws.Phase { //nolint:exhaustive // the rest are ways of running
		case workflowv1alpha1.WorkflowStateSucceeded:
			succeeded = append(succeeded, ws.Cluster)
		case workflowv1alpha1.WorkflowStateFailed:
			failed, why = append(failed, ws.Cluster), whyFailed(ws)
		case workflowv1alpha1.WorkflowStateTerminated:
			stopped, why = append(stopped, ws.Cluster), ws.Message
		case workflowv1alpha1.WorkflowStateSuspending:
		default:
			running = running || !queued(op, i)
		}
	}
	all, now := len(op.Status.Workflows), metav1.Now()
	switch {
	case len(succeeded) == all:
		op.Status.Phase, op.Status.CompletionTime = v2alpha1.OperationPhaseSucceeded, &now
	case len(succeeded)+len(failed)+len(stopped) == all:
		op.Status.Phase, op.Status.CompletionTime = v2alpha1.OperationPhaseFailed, &now
		if all == 1 {
			op.Status.Message = why
			return
		}
		var parts []string
		for _, p := range []struct {
			what string
			in   []string
		}{{"failed in ", failed}, {"stopped in ", stopped}, {"succeeded in ", succeeded}} {
			if len(p.in) > 0 {
				parts = append(parts, p.what+strings.Join(p.in, ", "))
			}
		}
		op.Status.Message = strings.Join(parts, "; ")
	case running:
		op.Status.Phase = v2alpha1.OperationPhaseRunning
	default:
		op.Status.Phase = v2alpha1.OperationPhaseSuspended
	}
	gate.record(op)
}

// begin marks op Running on its target, and reports whether it was not before.
func begin(op *v2alpha1.Operation, target *resolvedTarget) (bool, error) {
	was := op.DeepCopy()
	if len(op.Status.Workflows) == 0 {
		for _, cluster := range op.Spec.Clusters {
			ws := v2alpha1.OperationWorkflowStatus{Cluster: cluster}
			if p := target.in(cluster); p != nil {
				var err error
				if ws.Namespace, err = p.Namespace(); err != nil {
					return false, fmt.Errorf("component %s: %w", op.Spec.Target.Name, err)
				}
			}
			op.Status.Workflows = append(op.Status.Workflows, ws)
		}
		if !opoperation.IsChild(op) {
			holdStart(op)
		}
	}
	if opoperation.Exclusive(op, &op.Status.Template.Spec) {
		setCondition(op, v2alpha1.OperationConditionLeaseHeld, true, "Acquired", "")
	}
	if op.Status.Phase == "" || op.Status.Phase == v2alpha1.OperationPhasePending {
		op.Status.Phase, op.Status.Message = v2alpha1.OperationPhaseRunning, ""
		if len(was.Status.Workflows) == 0 && slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool { return ws.Suspend }) {
			op.Status.Message = "waiting to be resumed before its first step"
		}
	}
	if op.Status.StartTime.IsZero() {
		op.Status.StartTime = metav1.Now()
	}
	return !equality.Semantic.DeepEqual(was, op), nil
}

// holdStart has op, which is about to start for the first time, wait before its first step as its template asks.
func holdStart(op *v2alpha1.Operation) {
	spec := &op.Status.Template.Spec
	for i := range op.Status.Workflows {
		op.Status.Workflows[i].Suspend = spec.StartSuspended
	}
	if spec.StartDelay != nil {
		// The API server keeps whole seconds, so the next one.
		op.Status.StartsAt = &metav1.Time{Time: time.Now().Add(spec.StartDelay.Duration).Truncate(time.Second).Add(time.Second)}
	}
}

// untilStart is how long op still waits before its first step. A run whose every step waits for approval at gate asks for
// it while the delay runs out.
func untilStart(op *v2alpha1.Operation, gate *approvalGate) time.Duration {
	if op.Status.StartsAt == nil {
		return 0
	}
	left := time.Until(op.Status.StartsAt.Time)
	if left <= 0 {
		op.Status.StartsAt, op.Status.Phase, op.Status.Message = nil, v2alpha1.OperationPhaseRunning, ""
		return 0
	}
	if len(gate.shut) == len(op.Status.Template.Spec.Workflow.Steps) {
		return 0
	}
	return left
}

// tearDown ends the run of op, which is being deleted, and its children, and releases its target before op goes.
func (r *Reconciler) tearDown(ctx context.Context, op *v2alpha1.Operation) (ctrl.Result, error) {
	if !controllerutil.ContainsFinalizer(op, v2alpha1.OperationFinalizer) {
		return ctrl.Result{}, nil
	}
	read := op.DeepCopy()
	if !op.IsTerminal() {
		workflowoperation.Cancel(op, "deleted before it was over")
		endAttempts(op)
		if err := r.record(ctx, read, op); err != nil {
			return ctrl.Result{}, client.IgnoreNotFound(err)
		}
	}
	if left, err := r.dropChildren(ctx, op); err != nil {
		return ctrl.Result{}, err
	} else if left {
		return ctrl.Result{RequeueAfter: childRequeue}, nil
	}
	if err := r.release(ctx, op); err != nil {
		return ctrl.Result{}, err
	}
	read = op.DeepCopy()
	controllerutil.RemoveFinalizer(op, v2alpha1.OperationFinalizer)
	return ctrl.Result{}, client.IgnoreNotFound(r.Patch(ctx, op, client.MergeFromWithOptions(read, client.MergeFromWithOptimisticLock{})))
}

// suspendedRequeueInterval is how often a Suspended Operation is looked at, in case its target has gone.
const suspendedRequeueInterval = 30 * time.Second

// finish writes op's already-set terminal status, sees its children end, and only then releases its target. The result is
// sweepTTL's, so op is looked at again when its TTL is up.
func (r *Reconciler) finish(ctx context.Context, read, op *v2alpha1.Operation) (ctrl.Result, error) {
	endAttempts(op)
	op.Status.StartsAt = nil
	busy, childErr := r.endChildren(ctx, op)
	if !equality.Semantic.DeepEqual(read.Status, op.Status) {
		if err := r.record(ctx, read, op); err != nil {
			return ctrl.Result{}, err
		}
	}
	if childErr != nil || busy {
		return ctrl.Result{RequeueAfter: childRequeue}, childErr
	}
	if err := r.letGo(ctx, op); err != nil {
		return ctrl.Result{}, err
	}
	return r.sweepTTL(ctx, op)
}

// fail marks the Operation Failed before any workflow step ran (template or
// target resolution failure) and persists the status.
func (r *Reconciler) fail(ctx context.Context, read, op *v2alpha1.Operation, cause error) (ctrl.Result, error) {
	if lg, ok := ctx.(monitorContext.Context); ok {
		lg.Error(cause, "operation failed before workflow execution")
	}
	op.Status.Phase = v2alpha1.OperationPhaseFailed
	op.Status.Message = cause.Error()
	if op.Status.StartTime.IsZero() {
		op.Status.StartTime = metav1.Now()
	}
	now := metav1.Now()
	op.Status.CompletionTime = &now
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; !opoperation.WorkflowOver(ws) {
			ws.Phase, ws.Message = workflowv1alpha1.WorkflowStateFailed, cause.Error()
		}
	}
	return r.finish(ctx, read, op)
}

// failOrRetry fails op for a cause that trying again will not mend, and hands the rest back to be retried.
func (r *Reconciler) failOrRetry(ctx context.Context, read, op *v2alpha1.Operation, cause error) (ctrl.Result, error) {
	if opoperation.Passing(cause) {
		return ctrl.Result{}, cause
	}
	return r.fail(ctx, read, op, cause)
}

// wait leaves op Pending on why, to be looked at again shortly.
func (r *Reconciler) wait(ctx context.Context, read, op *v2alpha1.Operation, why error) (ctrl.Result, error) {
	if op.Status.Phase != v2alpha1.OperationPhasePending || op.Status.Message != why.Error() {
		op.Status.Phase, op.Status.Message = v2alpha1.OperationPhasePending, why.Error()
		if err := r.record(ctx, read, op); err != nil {
			return ctrl.Result{}, err
		}
	}
	return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
}

// asksSomething passes over the writes of the Reconciler itself, which comes back in its own time. A rollout that has applied
// what a migration waits for asks for a look at it.
func asksSomething(e event.UpdateEvent) bool {
	was, ok := e.ObjectOld.(*v2alpha1.Operation)
	is, ok2 := e.ObjectNew.(*v2alpha1.Operation)
	return !ok || !ok2 || was.Generation != is.Generation || was.DeletionTimestamp.IsZero() != is.DeletionTimestamp.IsZero() ||
		is.Status.Request != nil && !equality.Semantic.DeepEqual(was.Status.Request, is.Status.Request) ||
		!equality.Semantic.DeepEqual(was.Status.Migration, is.Status.Migration)
}

// childMoved passes over the changes to a child that its parent has no use for.
func childMoved(e event.UpdateEvent) bool {
	was, ok := e.ObjectOld.(*v2alpha1.Operation)
	is, ok2 := e.ObjectNew.(*v2alpha1.Operation)
	return !ok || !ok2 || was.Status.Phase != is.Status.Phase || was.Status.Message != is.Status.Message
}

// SetupWithManager sets up the controller with the Manager.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v2alpha1.Operation{}, builder.WithPredicates(predicate.Funcs{UpdateFunc: asksSomething})).
		Owns(&v2alpha1.Operation{}, builder.WithPredicates(predicate.Funcs{UpdateFunc: childMoved, CreateFunc: func(event.CreateEvent) bool { return false }})).
		Complete(r)
}

// Setup adds the Operation Reconciler to Manager.
func Setup(mgr ctrl.Manager, args core.Args) error {
	if args.DefaultOperationTTLSeconds < 0 {
		return fmt.Errorf("--default-operation-ttl-seconds must be >= 0, got %d", args.DefaultOperationTTLSeconds)
	}
	stepClient, err := multicluster.NewDefaultClient(mgr.GetConfig(), client.Options{Scheme: mgr.GetScheme(), Mapper: mgr.GetRESTMapper()})
	if err != nil {
		return fmt.Errorf("make the client that Operations' steps act through: %w", err)
	}
	r := Reconciler{
		StepClient:          velacache.WithoutIndexes(stepClient),
		StepConfig:          mgr.GetConfig(),
		Decider:             access.Logged(access.Review{Client: mgr.GetClient()}),
		Client:              mgr.GetClient(),
		APIReader:           mgr.GetAPIReader(),
		Scheme:              mgr.GetScheme(),
		Recorder:            xpevent.NewAPIRecorder(mgr.GetEventRecorderFor("Operation")),
		DefaultOperationTTL: time.Duration(args.DefaultOperationTTLSeconds) * time.Second,
	}
	return r.SetupWithManager(mgr)
}

// SetupTearDown adds to Manager, in place of Setup while Operations are off, what lets those there were be deleted, and so
// the namespaces they are in.
func SetupTearDown(mgr ctrl.Manager) error {
	r := Reconciler{Client: mgr.GetClient(), APIReader: mgr.GetAPIReader(), Scheme: mgr.GetScheme(), TearDownOnly: true}
	return r.SetupWithManager(mgr)
}

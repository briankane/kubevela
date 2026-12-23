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
	"net"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	monitorContext "github.com/kubevela/pkg/monitor/context"
	"github.com/kubevela/pkg/multicluster"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/kubevela/workflow/pkg/executor"
	wfgenerator "github.com/kubevela/workflow/pkg/generator"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	core "github.com/oam-dev/kubevela/pkg/controller/core.oam.dev"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	workflowoperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
	"github.com/oam-dev/kubevela/pkg/workflow/template"
)

// Reconciler reconciles an Operation object.
type Reconciler struct {
	client.Client
	// APIReader bypasses the manager's cache, so Reconcile's initial Get
	// can't read a stale op.Status right after its own status write.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	Recorder  event.Recorder
	// StepClient and StepConfig are what steps reach clusters with. The client reads past the cache, so that every
	// request is made, and authorized, as the identity the steps run as.
	StepClient client.Client
	StepConfig *rest.Config
	// DefaultOperationTTL is how long a terminal Operation is kept before
	// being deleted, when the Operation itself sets no
	// spec.ttlSecondsAfterFinished. Zero disables the default (no automatic
	// deletion), threaded from core.Args.DefaultOperationTTLSeconds.
	DefaultOperationTTL time.Duration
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

	if op.Status.Request != nil {
		if err := r.answer(logCtx, op); err != nil {
			return ctrl.Result{}, err
		}
	}
	read := op.DeepCopy()

	if op.IsTerminal() {
		return r.sweepTTL(logCtx, op)
	}
	if lapsed(op) {
		workflowoperation.Lapse(op)
		return r.finish(logCtx, read, op)
	}

	if len(op.Spec.Clusters) > 1 || (len(op.Spec.Clusters) == 1 && op.Spec.Clusters[0] != localCluster) {
		return r.fail(logCtx, read, op, fmt.Errorf("spec.clusters only supports %q so far, got %v", localCluster, op.Spec.Clusters))
	}

	// The template comes first: its scope decides whether a target is required at all.
	if op.Status.Template == nil {
		if op.Spec.Invoker == nil {
			return r.fail(logCtx, read, op, errors.New("the Operation names no invoker, so it was created while KubeVela's webhook was not asked, and nobody checked it"))
		}
		if err := r.settle(logCtx, op); err != nil {
			if errors.Is(err, oamutil.ErrDefinitionNotRecorded) {
				return r.wait(logCtx, read, op, err)
			}
			return r.failOrRetry(logCtx, read, op, err)
		}
		// Persisted below, with Workflows/Phase, in a single write.
		op.Status.Phase = v2alpha1.OperationPhaseRunning
		op.Status.Message = ""
		op.Status.StartTime = metav1.Now()
	}

	defs, err := r.stepDefinitions(logCtx, op.Status.Template.StepDefinitions)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}

	target, err := r.resolveTarget(logCtx, op, &op.Status.Template.Spec)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}

	stepCtx, err := r.stepContext(logCtx.GetContext(), op, target, defs)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}
	logCtx.SetContext(stepCtx)

	pCtx, err := buildProcessContext(stepCtx, op, target)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}

	instance := buildWorkflowInstance(op)
	executor.InitializeWorkflowInstance(instance)

	runners, err := wfgenerator.GenerateRunners(logCtx, instance, wfTypes.StepGeneratorOptions{
		Compiler:       providers.DefaultCompiler.Get(),
		ProcessCtx:     pCtx,
		TemplateLoader: template.NewWorkflowStepTemplateRevisionLoader(pinnedDefinitions(op, defs), r.Client.RESTMapper()),
	})
	if err != nil {
		return r.fail(logCtx, read, op, err)
	}

	gate, err := r.approvalGate(logCtx, op)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}
	runners = gate.guard(withFreshTarget(runners, func() error { return target.fill(stepCtx, pCtx) }))

	phase, execErr := executor.New(instance).ExecuteRunners(logCtx, runners)
	if execErr != nil {
		logCtx.Error(execErr, "execute operation workflow")
	}

	var previousWorkflow v2alpha1.OperationWorkflowStatus
	if len(op.Status.Workflows) > 0 {
		previousWorkflow = op.Status.Workflows[0]
	}
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{
		operationWorkflowStatusFromEngine(localCluster, instance.Status, previousWorkflow),
	}

	switch phase {
	case workflowv1alpha1.WorkflowStateSucceeded:
		op.Status.Phase = v2alpha1.OperationPhaseSucceeded
		now := metav1.Now()
		op.Status.CompletionTime = &now
	case workflowv1alpha1.WorkflowStateFailed, workflowv1alpha1.WorkflowStateTerminated:
		op.Status.Phase = v2alpha1.OperationPhaseFailed
		now := metav1.Now()
		op.Status.CompletionTime = &now
		if execErr != nil {
			op.Status.Message = execErr.Error()
		}
	case workflowv1alpha1.WorkflowStateSuspending:
		op.Status.Phase = v2alpha1.OperationPhaseSuspended
	default:
		op.Status.Phase = v2alpha1.OperationPhaseRunning
	}
	if phase != workflowv1alpha1.WorkflowStateSuspending {
		gate.record(op)
	}

	if op.IsTerminal() {
		return r.finish(logCtx, read, op)
	}
	if err := r.record(logCtx, read, op); err != nil {
		return ctrl.Result{}, err
	}
	if op.Status.Phase == v2alpha1.OperationPhaseSuspended {
		// Non-terminal: the concurrency lease keeps renewing, but there's no
		// point re-running ExecuteRunners every 5s while nothing can
		// progress -- a `vela operation resume` is what moves this forward.
		return ctrl.Result{RequeueAfter: untilLapse(op, suspendedRequeueInterval)}, nil
	}
	return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
}

// suspendedRequeueInterval is how often a Suspended Operation is
// reconciled purely to renew its target lock. Backoff strategy (fixed vs.
// exponential) is an open question.
const suspendedRequeueInterval = 30 * time.Second

// finish persists op's already-set terminal status, then releases its
// target lock -- only once the write succeeds, so a failed write can't
// drop the lock before the terminal state is durable. The returned
// ctrl.Result comes from sweepTTL, so a terminal Operation still gets
// requeued to enforce its TTL rather than going fully idle.
func (r *Reconciler) finish(ctx context.Context, read, op *v2alpha1.Operation) (ctrl.Result, error) {
	endAttempts(op)
	if err := r.record(ctx, read, op); err != nil {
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
	return r.finish(ctx, read, op)
}

// failOrRetry fails op for a cause that trying again will not mend, and hands the rest back to be retried.
func (r *Reconciler) failOrRetry(ctx context.Context, read, op *v2alpha1.Operation, cause error) (ctrl.Result, error) {
	if passing(cause) {
		return ctrl.Result{}, cause
	}
	return r.fail(ctx, read, op, cause)
}

// passing reports whether err is about reaching what KubeVela reads rather than about what was asked of it.
func passing(err error) bool {
	var network net.Error
	return errors.As(err, &network) || errors.Is(err, opoperation.ErrProjectNotRead) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		kerrors.IsServerTimeout(err) || kerrors.IsTimeout(err) || kerrors.IsTooManyRequests(err) ||
		kerrors.IsServiceUnavailable(err) || kerrors.IsInternalError(err)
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

// SetupWithManager sets up the controller with the Manager.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v2alpha1.Operation{}).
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
		StepClient:          stepClient,
		StepConfig:          mgr.GetConfig(),
		Client:              mgr.GetClient(),
		APIReader:           mgr.GetAPIReader(),
		Scheme:              mgr.GetScheme(),
		Recorder:            event.NewAPIRecorder(mgr.GetEventRecorderFor("Operation")),
		DefaultOperationTTL: time.Duration(args.DefaultOperationTTLSeconds) * time.Second,
	}
	return r.SetupWithManager(mgr)
}

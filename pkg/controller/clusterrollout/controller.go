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

// Package clusterrollout runs ClusterRollouts: each moves the clusters that follow a ClusterBlueprint to one of its revisions,
// as the steps of its strategy say.
package clusterrollout

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/apiserver/pkg/authentication/user"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/util/retry"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	monitorContext "github.com/kubevela/pkg/monitor/context"
	"github.com/kubevela/pkg/multicluster"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"
	"github.com/kubevela/workflow/pkg/executor"
	wfgenerator "github.com/kubevela/workflow/pkg/generator"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	velacache "github.com/oam-dev/kubevela/pkg/cache"
	"github.com/oam-dev/kubevela/pkg/config"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	wfsteps "github.com/oam-dev/kubevela/pkg/workflow/operation/steps"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
	"github.com/oam-dev/kubevela/pkg/workflow/template"
)

const (
	// again is how soon a rollout with clusters on their way is looked at.
	again = 5 * time.Second
	// later is how soon one that waits for somebody, or for another rollout, is.
	later = 15 * time.Second
	// recordTimeout is how long writing a status may take, once what it records is done.
	recordTimeout = 20 * time.Second
)

var recordBackoff = wait.Backoff{Duration: 200 * time.Millisecond, Factor: 2, Steps: 6}

// Reconciler runs ClusterRollouts.
type Reconciler struct {
	client.Client
	// APIReader reads past the cache.
	APIReader client.Reader
	// StepClient and StepConfig are what steps reach clusters with, as the identity they run as.
	StepClient client.Client
	StepConfig *rest.Config
	// InProject says whether a namespace is a project's. Clusters are moved as KubeVela, which a project is not.
	InProject func(ctx context.Context, namespace string) bool
	// Admission says that KubeVela's webhooks are served. Without them nobody vouches for spec.invoker.
	Admission bool
	// Operations is whether the upgrade of a cluster may wait for an Operation.
	Operations bool
}

// Reconcile implements reconcile.Reconciler.
func (r *Reconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	logCtx := monitorContext.NewTraceContext(ctx, "").AddTag("clusterrollout", req.String(), "controller", "clusterrollout")
	defer logCtx.Commit("reconciled clusterrollout")
	ro := &v1beta1.ClusterRollout{}
	if err := r.APIReader.Get(ctx, req.NamespacedName, ro); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	if ro.DeletionTimestamp != nil {
		forget(ro)
		return reconcile.Result{}, nil
	}
	if ro.Status.Request != nil {
		read := ro.DeepCopy()
		answer(ro)
		// Refused where somebody has asked for something else meanwhile.
		if err := r.Status().Patch(ctx, ro, client.MergeFromWithOptions(read, client.MergeFromWithOptimisticLock{})); err != nil {
			if kerrors.IsConflict(err) {
				return reconcile.Result{RequeueAfter: time.Second}, nil
			}
			return reconcile.Result{}, client.IgnoreNotFound(err)
		}
	}
	read := ro.DeepCopy()
	if ro.Over() {
		return r.settle(ctx, read, ro)
	}
	res, err := r.advance(logCtx, read, ro)
	if err != nil && !opoperation.Passing(err) {
		finish(ro, v1beta1.RolloutFailed, err.Error())
		res, err = reconcile.Result{}, nil
		if len(ro.Status.Children) > 0 {
			res.RequeueAfter = again
		}
	}
	if werr := r.record(ctx, read, ro); err == nil {
		err = werr
	}
	return res, err
}

// settle has a parent that is over go on recording its children until they are over too.
func (r *Reconciler) settle(ctx context.Context, read, ro *v1beta1.ClusterRollout) (reconcile.Result, error) {
	if !slices.ContainsFunc(ro.Status.Children, func(c v1beta1.ClusterRolloutChild) bool { return c.CompletionTime == nil }) {
		return reconcile.Result{}, nil
	}
	all, err := r.children(ctx, ro)
	if err != nil {
		return reconcile.Result{}, err
	}
	ro.Status.Counts = count(ro)
	if err := r.record(ctx, read, ro); err != nil || !all.going {
		return reconcile.Result{}, err
	}
	return reconcile.Result{RequeueAfter: again}, nil
}

// heeds has ro do as the rollout that started it. done is whether that is all there is to do for now.
func (r *Reconciler) heeds(ctx context.Context, ro *v1beta1.ClusterRollout) (done bool, res reconcile.Result, err error) {
	if ro.Status.Parent == nil {
		return false, reconcile.Result{}, nil
	}
	parent, err := parentOf(ctx, r.APIReader, ro)
	switch {
	case err != nil:
		return true, reconcile.Result{}, err
	case parent == nil:
		finish(ro, v1beta1.RolloutFailed, ro.Status.Parent.Name+" has finished. Clusters keep their current version")
		return true, reconcile.Result{}, nil
	case ro.Status.Phase == v1beta1.RolloutRollingBack:
		return true, reconcile.Result{RequeueAfter: again}, nil
	case parent.Spec.Paused:
		say(ro, v1beta1.RolloutPaused, parent.Name+" is paused")
		return true, reconcile.Result{RequeueAfter: again}, nil
	}
	return false, reconcile.Result{}, nil
}

// advance takes ro as far as it goes for now, leaving its status to be recorded.
func (r *Reconciler) advance(logCtx monitorContext.Context, read, ro *v1beta1.ClusterRollout) (reconcile.Result, error) {
	if ro.Status.Parent == nil && ro.Status.StartTime == nil {
		if refused, err := r.adopted(logCtx, ro); err != nil {
			return reconcile.Result{}, err
		} else if refused != "" {
			finish(ro, v1beta1.RolloutFailed, refused)
			return reconcile.Result{}, nil
		}
	}
	if done, res, err := r.heeds(logCtx, ro); done || err != nil {
		return res, err
	}
	if ro.Spec.Paused {
		all, err := r.children(logCtx, ro)
		if err != nil {
			return reconcile.Result{}, err
		}
		say(ro, v1beta1.RolloutPaused, "spec.paused is set")
		if all.going || ro.Status.Parent != nil {
			return reconcile.Result{RequeueAfter: again}, nil
		}
		return reconcile.Result{}, nil
	}
	if ro.Status.StartTime == nil {
		waits, refused, err := r.start(logCtx, ro)
		switch {
		case err != nil:
			return reconcile.Result{}, err
		case refused != "":
			finish(ro, v1beta1.RolloutFailed, refused)
			return reconcile.Result{}, nil
		case waits != "":
			say(ro, v1beta1.RolloutPending, waits)
			return reconcile.Result{RequeueAfter: later}, nil
		case len(ro.Status.Clusters) == 0 && !isParent(ro):
			finish(ro, v1beta1.RolloutSucceeded, ro.Status.Message)
			return reconcile.Result{}, nil
		}
		// What it runs is on record before it runs.
		if err := r.record(logCtx, read, ro); err != nil {
			return reconcile.Result{}, err
		}
		ro.DeepCopyInto(read)
	}
	if ro.Status.Workflow == nil || !ended(ro.Status.Workflow.Phase) {
		if err := r.run(logCtx, ro); err != nil {
			return reconcile.Result{}, err
		}
	}
	all, err := r.children(logCtx, ro)
	if err != nil {
		return reconcile.Result{}, err
	}
	if after := conclude(ro, all); after > 0 || !all.going {
		return reconcile.Result{RequeueAfter: after}, nil
	}
	return reconcile.Result{RequeueAfter: again}, nil
}

// start settles what ro runs, and has it take its clusters. It says what ro waits for first, or why it cannot start at all.
func (r *Reconciler) start(ctx context.Context, ro *v1beta1.ClusterRollout) (waits, refused string, err error) {
	switch {
	case !r.Admission:
		return "", "ClusterRollouts need KubeVela's admission webhooks, which are disabled", nil
	case ro.Spec.Invoker == nil || ro.Spec.Invoker.User == "":
		return "", "spec.invoker is empty: the rollout was created without KubeVela's admission webhook", nil
	case r.InProject != nil && r.InProject(ctx, ro.Namespace):
		return "", "namespace " + ro.Namespace + " belongs to a project: rollouts can only be created in a platform namespace", nil
	}
	// It keeps its place in the queue unless what is missing now is something else.
	place := ro.Status.WaitsFor
	ro.Status.WaitsFor = nil
	revision := ""
	if !isParent(ro) {
		if revision, waits, err = r.revision(ctx, ro.Namespace, ro.Spec.TargetBlueprint); err != nil || waits != "" {
			return waits, "", err
		}
	}
	steps, waits, err := r.steps(ctx, ro)
	if err != nil || waits != "" {
		return waits, "", err
	}
	if refused := nameSteps(steps); refused != "" {
		return "", refused, nil
	}
	pins, err := opoperation.PinSteps(ctx, r.Client, ro.Namespace, ro.Annotations, steps)
	if kerrors.IsNotFound(err) || errors.Is(err, oamutil.ErrDefinitionNotRecorded) {
		return "waiting for " + err.Error(), "", nil
	}
	if err != nil {
		return "", "", err
	}
	ro.Status.WaitsFor = place
	if isParent(ro) {
		if ro.Status.TargetBlueprints, waits, err = r.settled(ctx, ro); err != nil || waits != "" {
			return waits, "", err
		}
		ro.Status.Message = ""
	} else if waits, refused, err := (&fleet{Reconciler: r, ctx: ctx, ro: ro}).claim(revision); err != nil || waits != "" || refused != "" {
		return waits, refused, err
	}
	ro.Status.TargetRevision, ro.Status.Steps, ro.Status.StepDefinitions = revision, steps, nil
	for _, p := range pins {
		ro.Status.StepDefinitions = append(ro.Status.StepDefinitions, v1beta1.ClusterRolloutStepDefinition{Type: p.Type, Namespace: p.Namespace, Revision: p.Revision})
	}
	ro.Status.StartTime = ptr.To(metav1.Now())
	say(ro, v1beta1.RolloutProgressing, ro.Status.Message)
	return "", "", nil
}

// revision is the published revision of target to roll out, or what there is to wait for.
func (r *Reconciler) revision(ctx context.Context, namespace string, target *v1beta1.ClusterRolloutTarget) (revision, waits string, err error) {
	if target.Revision == "" {
		bp := &v1beta1.ClusterBlueprint{}
		if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: target.Name}, bp); client.IgnoreNotFound(err) != nil {
			return "", "", err
		}
		if bp.Status.LatestRevision == "" {
			return "", fmt.Sprintf("waiting for a published revision of ClusterBlueprint %s in %s", target.Name, namespace), nil
		}
		return bp.Status.LatestRevision, "", nil
	}
	rev := &v1beta1.ClusterBlueprintRevision{}
	if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: target.Revision}, rev); client.IgnoreNotFound(err) != nil {
		return "", "", err
	}
	// Version is empty where there is no such revision.
	if target.Revision != target.Name+"-v"+rev.Spec.Version {
		return "", fmt.Sprintf("waiting for revision %s of ClusterBlueprint %s in %s", target.Revision, target.Name, namespace), nil
	}
	return target.Revision, "", nil
}

// steps are those ro is to run, or what it waits for.
func (r *Reconciler) steps(ctx context.Context, ro *v1beta1.ClusterRollout) (steps []wfv1alpha1.WorkflowStep, waits string, err error) {
	switch {
	case ro.Spec.Workflow != nil:
		return ro.Spec.Workflow.DeepCopy().Steps, "", nil
	case ro.Spec.StrategyRef != nil:
		return r.strategy(ctx, ro.Namespace, ro.Spec.StrategyRef.Name)
	}
	return []wfv1alpha1.WorkflowStep{
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "roll", Type: v1beta1.RollClustersStepType}},
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "undo", Type: v1beta1.UndoRolloutStepType, If: "status.roll.failed"}},
	}, "", nil
}

// strategy is the steps of a ClusterRolloutStrategy, or what there is to wait for.
func (r *Reconciler) strategy(ctx context.Context, namespace, name string) (steps []wfv1alpha1.WorkflowStep, waits string, err error) {
	strategy := &v1beta1.ClusterRolloutStrategy{}
	err = r.APIReader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, strategy)
	if kerrors.IsNotFound(err) {
		return nil, fmt.Sprintf("waiting for ClusterRolloutStrategy %s in %s", name, namespace), nil
	}
	return strategy.Spec.Workflow.Steps, "", err
}

// nameSteps checks that each step has a name of its own, since what a step picked is found by it.
func nameSteps(steps []wfv1alpha1.WorkflowStep) string {
	seen := map[string]bool{}
	check := func(s wfv1alpha1.WorkflowStepBase) string {
		if s.Name == "" {
			return "a " + s.Type + " step has no name"
		}
		if seen[s.Name] {
			return "two steps are called " + s.Name
		}
		seen[s.Name] = true
		return ""
	}
	for _, s := range steps {
		if why := check(s.WorkflowStepBase); why != "" {
			return why
		}
		for _, sub := range s.SubSteps {
			if why := check(sub); why != "" {
				return why
			}
		}
	}
	return ""
}

// runsAs is who the steps of ro act as, but for moving clusters: a ServiceAccount of its namespace, the one Operations run as
// by default or else the namespace's own default one. Whoever writes a strategy would otherwise act as KubeVela, or as
// whoever they get to roll it out.
func runsAs(ctx context.Context, ro *v1beta1.ClusterRollout) (user.Info, error) {
	var as *v2alpha1.OperationRunAs
	ofProject := opoperation.ProjectsRunSteps() && ro.Namespace == oam.SystemDefinitionNamespace
	if opoperation.DefaultServiceAccount == "" && !ofProject && !utilfeature.DefaultMutableFeatureGate.Enabled(features.OperationsRunAsInvoker) {
		as = &v2alpha1.OperationRunAs{ServiceAccountName: "default"}
	}
	return opoperation.RunsAs(ctx, ro.Namespace, ro.Namespace, as, &v2alpha1.OperationInvoker{User: ro.Spec.Invoker.User, Groups: ro.Spec.Invoker.Groups})
}

// stepContext is ctx as ro's steps run with it.
func (r *Reconciler) stepContext(ctx context.Context, ro *v1beta1.ClusterRollout, defs map[string]*v1beta1.WorkflowStepDefinition) (context.Context, error) {
	who, err := runsAs(ctx, ro)
	if err != nil {
		return nil, fmt.Errorf("find who the steps run as: %w", err)
	}
	moves := lasting{&fleet{Reconciler: r, ctx: ctx, ro: ro}}
	ctx = renderscope.WithAppNamespace(ctx, ro.Namespace)
	ctx = auth.WithHubStepUser(ctx, who, who)
	ctx = oamprovidertypes.WithRuntimeParams(ctx, oamprovidertypes.RuntimeParams{
		KubeClient:    r.StepClient,
		KubeConfig:    r.StepConfig,
		ConfigFactory: config.NewConfigFactory(r.StepClient),
	})
	ctx = oamprovidertypes.WithClusterRollout(ctx, moves)
	return providers.WithStepDefinitions(ctx, providers.NewStepDefinitions(ro.Status.Steps, defs)), nil
}

// run does what it can of ro's steps.
func (r *Reconciler) run(logCtx monitorContext.Context, ro *v1beta1.ClusterRollout) error {
	pins := make([]v2alpha1.OperationStepDefinition, len(ro.Status.StepDefinitions))
	for i, p := range ro.Status.StepDefinitions {
		pins[i] = v2alpha1.OperationStepDefinition{Type: p.Type, Namespace: p.Namespace, Revision: p.Revision}
	}
	defs, err := opoperation.StepDefinitions(logCtx, r.Client, pins, nil)
	if err != nil {
		return err
	}
	ctx, err := r.stepContext(logCtx.GetContext(), ro, defs)
	if err != nil {
		return err
	}
	logCtx.SetContext(ctx)
	instance := &wfTypes.WorkflowInstance{
		WorkflowMeta: wfTypes.WorkflowMeta{
			Name: instanceName(ro), Namespace: ro.Namespace, Annotations: ro.Annotations, Labels: ro.Labels, UID: ro.UID,
			ChildOwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(ro, v1beta1.SchemeGroupVersion.WithKind("ClusterRollout"))},
		},
		Steps: ro.Status.Steps,
	}
	if ro.Status.Workflow != nil {
		ro.Status.Workflow.DeepCopyInto(&instance.Status)
	}
	executor.InitializeWorkflowInstance(instance)
	runners, err := wfgenerator.GenerateRunners(logCtx, instance, wfTypes.StepGeneratorOptions{
		Compiler: providers.DefaultCompiler.Get(),
		ProcessCtx: velaprocess.NewContext(velaprocess.ContextData{Ctx: ctx, Namespace: ro.Namespace, CompName: ro.Name,
			StartTime: ro.Status.StartTime.Format(time.RFC3339)}),
		TemplateLoader: template.NewWorkflowStepTemplateRevisionLoader(opoperation.HoldStepDefinitions(ro, defs), r.Client.RESTMapper()),
		Expressions:    &wfTypes.ExpressionOptions{},
	})
	if err != nil {
		return err
	}
	// The engine keeps the count of steps for those whose status comes from a cache. ro's does not.
	executor.StepStatusCache.Delete(executor.StepStatusCacheKey(instance.Name, instance.Namespace))
	phase, err := executor.New(instance).ExecuteRunners(logCtx, runners)
	ro.Status.Workflow = &instance.Status
	// The engine leaves these to whoever runs it.
	ro.Status.Workflow.Phase, ro.Status.Workflow.Finished = phase, ended(phase)
	if err != nil {
		logCtx.Error(err, "run the steps")
		ro.Status.Workflow.Message = err.Error()
	}
	return nil
}

// instanceName is what the engine keeps the state of ro's steps under: in its caches, and in the name of a ConfigMap.
func instanceName(ro *v1beta1.ClusterRollout) string {
	sum := sha256.Sum256([]byte(ro.UID))
	return ro.Name[:min(len(ro.Name), 200)] + "-" + hex.EncodeToString(sum[:])[:10]
}

func ended(phase workflowv1alpha1.WorkflowRunPhase) bool {
	return phase == workflowv1alpha1.WorkflowStateSucceeded || phase == workflowv1alpha1.WorkflowStateFailed || phase == workflowv1alpha1.WorkflowStateTerminated
}

// conclude gives ro the phase its steps come to, and says how soon to look again. all is how its children stand.
func conclude(ro *v1beta1.ClusterRollout, all family) time.Duration {
	ws := ro.Status.Workflow
	switch {
	case ws.Phase == workflowv1alpha1.WorkflowStateSuspending:
		say(ro, v1beta1.RolloutPaused, "waiting for approval: "+strings.Join(suspended(ws), ", "))
		return later
	case !ended(ws.Phase):
		say(ro, v1beta1.RolloutProgressing, atWork(ws))
		return again
	case isParent(ro) && all.going && ws.Phase == workflowv1alpha1.WorkflowStateSucceeded:
		say(ro, v1beta1.RolloutProgressing, "waiting for rollouts to finish: "+going(ro))
		return again
	case isParent(ro):
		concludeFamily(ro, all)
		return 0
	}
	var back, forward int
	var left, passed, returned []string
	for _, c := range ro.Status.Clusters {
		switch {
		case c.Status == v1beta1.RolloutClusterPassedOver:
			passed = append(passed, c.Name)
		case c.MovedAt == nil:
			left = append(left, c.Name)
		case c.PutBack && c.Status != v1beta1.RolloutClusterFailed:
			back++
			returned = append(returned, c.Name)
		default:
			forward++
		}
	}
	message := fmt.Sprintf("%s updated to %s", clusters(forward), ro.Status.TargetRevision)
	if len(left) > 0 {
		message += "; not updated: " + strings.Join(left, ", ")
	}
	if len(passed) > 0 {
		message += "; skipped: " + strings.Join(passed, ", ")
	}
	if len(returned) > 0 {
		message += "; rolled back: " + strings.Join(returned, ", ")
	}
	why := failure(ws)
	switch {
	case back > 0 && forward == 0:
		message = clusters(back) + " rolled back"
		if why != "" {
			message = why + "; " + message
		}
		finish(ro, v1beta1.RolloutRolledBack, message)
	case ws.Phase == workflowv1alpha1.WorkflowStateSucceeded && back == 0:
		finish(ro, v1beta1.RolloutSucceeded, message)
	case why != "":
		finish(ro, v1beta1.RolloutFailed, why)
	default:
		finish(ro, v1beta1.RolloutFailed, message)
	}
	return 0
}

// eachStep calls do with every step and sub-step of ws.
func eachStep(ws *workflowv1alpha1.WorkflowRunStatus, do func(*workflowv1alpha1.StepStatus)) {
	for i := range ws.Steps {
		for j := range ws.Steps[i].SubStepsStatus {
			do(&ws.Steps[i].SubStepsStatus[j])
		}
		do(&ws.Steps[i].StepStatus)
	}
}

func suspended(ws *workflowv1alpha1.WorkflowRunStatus) []string {
	var out []string
	eachStep(ws, func(s *workflowv1alpha1.StepStatus) {
		if s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
			out = append(out, s.Name)
		}
	})
	return out
}

// atWork is what the steps that run say.
func atWork(ws *workflowv1alpha1.WorkflowRunStatus) string {
	if ws.Message != "" {
		return ws.Message
	}
	var out []string
	eachStep(ws, func(s *workflowv1alpha1.StepStatus) {
		if s.Phase == workflowv1alpha1.WorkflowStepPhaseRunning && s.Message != "" {
			out = append(out, "step "+s.Name+": "+s.Message)
		}
	})
	return strings.Join(out, "; ")
}

// failure is what ws says of why it failed, or else its first step that did.
func failure(ws *workflowv1alpha1.WorkflowRunStatus) string {
	why := ws.Message
	eachStep(ws, func(s *workflowv1alpha1.StepStatus) {
		if why == "" && s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
			if why = "step " + s.Name + " failed"; s.Message != "" {
				why += ": " + s.Message
			}
		}
	})
	return why
}

// answer does what somebody asked of ro.
func answer(ro *v1beta1.ClusterRollout) {
	asked := ro.Status.Request
	ro.Status.Request = nil
	if ro.Over() {
		return
	}
	ro.Status.Requests = append(ro.Status.Requests, *asked)
	ws := ro.Status.Workflow
	switch asked.Action {
	case v1beta1.RolloutResume:
		if ws != nil && wfsteps.Resume(ws.Steps, asked.Step) {
			ws.Suspend = false
		}
	case v1beta1.RolloutTerminate:
		if ws != nil {
			ws.Phase, ws.Terminated, ws.Finished, ws.Suspend = workflowv1alpha1.WorkflowStateTerminated, true, true, false
			eachStep(ws, func(s *workflowv1alpha1.StepStatus) {
				if s.Phase == workflowv1alpha1.WorkflowStepPhaseRunning || s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
					s.Phase, s.Reason = workflowv1alpha1.WorkflowStepPhaseFailed, wfTypes.StatusReasonTerminate
				}
			})
		}
		finish(ro, v1beta1.RolloutFailed, cmp.Or(asked.Person, asked.By)+" terminated the rollout. Clusters keep their current version")
	}
}

// say puts ro in phase, and says why.
func say(ro *v1beta1.ClusterRollout, phase v1beta1.ClusterRolloutPhase, message string) {
	ro.Status.Phase, ro.Status.Message = phase, message
	if phase != v1beta1.RolloutPending {
		ro.Status.WaitsFor = nil
	}
	ro.Status.Counts = count(ro)
	is := metav1.ConditionUnknown
	if ro.Over() {
		is = metav1.ConditionFalse
		if phase == v1beta1.RolloutSucceeded {
			is = metav1.ConditionTrue
		}
	}
	meta.SetStatusCondition(&ro.Status.Conditions, metav1.Condition{Type: v1beta1.ConditionRolloutSucceeded, Status: is, Reason: string(phase), Message: message, ObservedGeneration: ro.Generation})
}

// count counts the clusters of ro, or those of its children.
func count(ro *v1beta1.ClusterRollout) *v1beta1.ClusterRolloutCounts {
	n := v1beta1.ClusterRolloutCounts{Total: int32(len(ro.Status.Clusters))} //nolint:gosec // a fleet is smaller
	for _, c := range ro.Status.Clusters {
		switch {
		case c.Status == v1beta1.RolloutClusterFailed:
			n.Failed++
		case c.PutBack:
			n.PutBack++
		case c.Status == v1beta1.RolloutClusterMoved:
			n.Updated++
		}
	}
	for _, c := range ro.Status.Children {
		if of := c.Counts; of != nil {
			n.Total, n.Updated, n.PutBack, n.Failed = n.Total+of.Total, n.Updated+of.Updated, n.PutBack+of.PutBack, n.Failed+of.Failed
		}
	}
	return &n
}

// finish ends ro in phase.
func finish(ro *v1beta1.ClusterRollout, phase v1beta1.ClusterRolloutPhase, message string) {
	say(ro, phase, message)
	ro.Status.CompletionTime = ptr.To(metav1.Now())
	forget(ro)
}

// forget drops what the engine keeps of ro in memory.
func forget(ro *v1beta1.ClusterRollout) {
	executor.InitStepStatusCache(context.Background())
	executor.StepStatusCache.Delete(executor.StepStatusCacheKey(instanceName(ro), ro.Namespace))
	wfContext.CleanupMemoryStore(instanceName(ro), ro.Namespace)
}

// record writes ro's status, even as KubeVela stops, since what the steps did is done. It leaves alone what read has no
// change to, such as a request made meanwhile.
func (r *Reconciler) record(ctx context.Context, read, ro *v1beta1.ClusterRollout) error {
	if equality.Semantic.DeepEqual(read.Status, ro.Status) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	want := ro.DeepCopy()
	return client.IgnoreNotFound(retry.OnError(recordBackoff, opoperation.Passing, func() error {
		want.DeepCopyInto(ro)
		return r.Status().Patch(ctx, ro, client.MergeFrom(read))
	}))
}

// asksSomething passes over the writes of the Reconciler itself, which comes back in its own time.
func asksSomething(e event.UpdateEvent) bool {
	was, ok := e.ObjectOld.(*v1beta1.ClusterRollout)
	is, ok2 := e.ObjectNew.(*v1beta1.ClusterRollout)
	return !ok || !ok2 || was.Generation != is.Generation || was.DeletionTimestamp.IsZero() != is.DeletionTimestamp.IsZero() ||
		is.Status.Request != nil && !equality.Semantic.DeepEqual(was.Status.Request, is.Status.Request)
}

// Setup adds the controller to the manager. admission says that KubeVela's webhooks are served.
func Setup(mgr ctrl.Manager, inProject func(ctx context.Context, namespace string) bool, admission, operations bool) error {
	stepClient, err := multicluster.NewDefaultClient(mgr.GetConfig(), client.Options{Scheme: mgr.GetScheme(), Mapper: mgr.GetRESTMapper()})
	if err != nil {
		return fmt.Errorf("make the client that ClusterRollouts' steps act through: %w", err)
	}
	r := &Reconciler{Client: mgr.GetClient(), APIReader: mgr.GetAPIReader(), StepClient: velacache.WithoutIndexes(stepClient), StepConfig: mgr.GetConfig(),
		InProject: inProject, Admission: admission, Operations: operations}
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1beta1.ClusterRollout{}, builder.WithPredicates(predicate.Funcs{UpdateFunc: asksSomething})).
		// One at a time: a rollout writes the status of those it undoes, and rollouts take clusters from one another.
		WithOptions(controller.Options{MaxConcurrentReconciles: 1}).
		Complete(r)
}

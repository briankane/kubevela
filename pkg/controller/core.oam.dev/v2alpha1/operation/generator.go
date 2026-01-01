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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"
	process "github.com/kubevela/workflow/pkg/cue/process"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/appfile"
	velacache "github.com/oam-dev/kubevela/pkg/cache"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/workflow/providers/multicluster"
)

// resolvedTarget is what the process context and the target's health are built from, read once per reconcile so
// every step in it sees the same thing. component is nil under Application scope.
type resolvedTarget struct {
	app       *v1beta1.Application
	appParser *appfile.Parser
	appFile   *appfile.Appfile
	handler   *application.AppHandler
	component *common.ApplicationComponent
	client    client.Client
	// placements are the clusters the target is dispatched to.
	placements []opoperation.Placement
	// cluster is the target where that is one, and the rest is then empty.
	cluster *v1beta1.SpokeCluster
	// op is set where the target is a part of component that it migrates, and migrated once the part is of its new type.
	op       *v2alpha1.Operation
	migrated bool
}

// inApplication reports whether the target is an Application, or in one.
func (t *resolvedTarget) inApplication() bool { return t != nil && t.app != nil }

// in is where the target is in cluster, or nil.
func (t *resolvedTarget) in(cluster string) *opoperation.Placement {
	if t == nil {
		return nil
	}
	for i := range t.placements {
		if t.placements[i].Cluster == cluster {
			return &t.placements[i]
		}
	}
	return nil
}

// resolveTarget finds what op runs against and checks that the template attaches to it. It is nil for one whose
// target is neither a cluster nor in an Application, or has been let go.
func (r *Reconciler) resolveTarget(ctx context.Context, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplateSpec) (*resolvedTarget, error) {
	target, err := r.targetAt(ctx, op, tmpl, before(op))
	if target != nil {
		target.migrated = opoperation.Migrated(op)
	}
	return target, err
}

// targetAt is resolveTarget, with the Application as revision has it if one is given.
func (r *Reconciler) targetAt(ctx context.Context, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplateSpec, revision string) (*resolvedTarget, error) {
	scope, target := opoperation.Scope(&tmpl.Attach), op.Spec.Target
	if err := opoperation.CheckTargetKind(scope, target); err != nil {
		return nil, err
	}
	if target != nil && target.Kind == v2alpha1.OperationTargetCluster && op.Spec.Removal == nil {
		sc, err := opoperation.TargetCluster(ctx, r.Client, op.Namespace, target.Name)
		if err != nil {
			return nil, err
		}
		return &resolvedTarget{cluster: sc, client: r.Client}, nil
	}
	if !target.OfApplication() || opoperation.Outlives(op) {
		return nil, nil
	}

	app, appParser, af, err := r.getAndParseApplication(ctx, op.Namespace, target.ApplicationName(), revision)
	if err != nil {
		return nil, err
	}
	if why, err := opoperation.Abandoned(ctx, velacache.PastCache(r.Client, r.APIReader), op, app); err != nil {
		return nil, err
	} else if why != "" {
		return nil, errors.New(why)
	}
	if op.Spec.Removal != nil && app.UID != op.Spec.Removal.UID {
		return nil, fmt.Errorf("application %q is another than the one that was deleted%w", app.Name, opoperation.ErrNoTarget)
	}
	if op.Spec.Removal != nil && op.Spec.Removal.Application != nil && app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionFalse {
		// KubeVela is collecting it, and what it was read from may be gone.
		return nil, nil
	}
	resolved := &resolvedTarget{app: app, appParser: appParser, appFile: af, client: r.Client}

	if scope == v2alpha1.OperationAttachScopeApplication {
		if err := opoperation.MatchesApplication(app, &tmpl.Attach); err != nil {
			return nil, err
		}
	} else if resolved.component, err = opoperation.MatchComponent(app.Name, af.Components, target.Name, attachedTo(op, &tmpl.Attach)); err != nil {
		return nil, err
	}

	if m := op.Spec.Migration; m != nil && m.Part != "" || opoperation.PartLeaving(op) != "" {
		resolved.op = op
	}
	if resolved.placements, err = opoperation.PlacementsOf(ctx, r.Client, app, op); err != nil {
		return nil, err
	}
	if resolved.handler, err = r.newAppHandler(ctx, app, af); err != nil {
		return nil, err
	}
	if opoperation.IsLeaving(op) {
		resolved.handler.ReadLeaving()
	}
	return resolved, nil
}

// attachedTo is attach for the component that op names as its target. Where op removes a part of that, the types attach lists are
// for the part's, which admission has looked at.
func attachedTo(op *v2alpha1.Operation, attach *v2alpha1.OperationAttach) *v2alpha1.OperationAttach {
	if opoperation.PartLeaving(op) == "" {
		return attach
	}
	any := *attach
	any.AllowedComponentTypes = nil
	return &any
}

// getAndParseApplication fetches the named Application and parses it into
// an Appfile, for resolveTarget: as it is, or as it was in revision if one is given.
func (r *Reconciler) getAndParseApplication(ctx context.Context, namespace, name, revision string) (*v1beta1.Application, *appfile.Parser, *appfile.Appfile, error) {
	app := &v1beta1.Application{}
	if err := r.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, app); err != nil {
		if kerrors.IsNotFound(err) {
			return nil, nil, nil, fmt.Errorf("target application %q is not there%w", name, opoperation.ErrNoTarget)
		}
		return nil, nil, nil, errors.Wrapf(err, "get target application %q", name)
	}

	appParser := appfile.NewApplicationParser(r.Client)
	if revision != "" {
		rev := &v1beta1.ApplicationRevision{}
		if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: revision}, rev); err != nil {
			return nil, nil, nil, errors.Wrapf(err, "get ApplicationRevision %q, which has the component as it was", revision)
		}
		af, err := appParser.GenerateAppFileFromRevisionAs(ctx, rev, app)
		return app, appParser, af, errors.Wrapf(err, "parse ApplicationRevision %q", revision)
	}
	af, err := appParser.GenerateAppFileAsDeployed(ctx, app)
	if err != nil {
		return nil, nil, nil, errors.Wrapf(err, "parse application %q", name)
	}
	return app, appParser, af, nil
}

// newAppHandler creates an AppHandler for app/af and prepares its current
// revision -- needed even under Application scope, since buildProcessContext
// populates context.components from af.Components.
func (r *Reconciler) newAppHandler(ctx context.Context, app *v1beta1.Application, af *appfile.Appfile) (*application.AppHandler, error) {
	// Only r.Client is read by NewAppHandler/checkComponentHealth --
	// Scheme/Recorder are irrelevant here.
	handler, err := application.NewAppHandler(ctx, &application.Reconciler{Client: r.Client}, app)
	if err != nil {
		return nil, errors.Wrap(err, "create app handler for target application")
	}
	if err := handler.PrepareCurrentAppRevision(ctx, af); err != nil {
		return nil, errors.Wrap(err, "prepare current app revision for target application")
	}
	return handler, nil
}

// takeTemplates reads the template op invokes, those it may dispatch and the definitions they all name, as op's status
// keeps them. A child's are the ones its parent took.
func (r *Reconciler) takeTemplates(ctx context.Context, op *v2alpha1.Operation) (*v2alpha1.OperationTemplateSnapshot, []v2alpha1.OperationTemplateSnapshot, *v2alpha1.OperationDefinitions, error) {
	if !opoperation.IsChild(op) {
		tmpl, err := opoperation.TemplateOf(ctx, r.Client, op.Namespace, op)
		if err != nil {
			return nil, nil, nil, errors.Wrapf(err, "resolve operation template %q", op.Spec.Template)
		}
		if access.AccessMode == access.ModeEnforce {
			if why, err := opoperation.TakenAway(ctx, r.Client, tmpl); err != nil {
				return nil, nil, nil, err
			} else if why != "" {
				return nil, nil, nil, errors.New(why)
			}
		}
		taken, below, err := opoperation.Take(ctx, r.Client, tmpl)
		if err != nil {
			return nil, nil, nil, err
		}
		defs, err := opoperation.KeepDefinitions(ctx, r.Client, append([]v2alpha1.OperationTemplateSnapshot{*taken}, below...)...)
		return taken, below, defs, err
	}
	parent, err := r.parentOf(ctx, op)
	if err != nil {
		return nil, nil, nil, errors.Wrap(err, "read the Operation that dispatched it")
	}
	if parent == nil {
		return nil, nil, nil, errors.New("the Operation that dispatched it is gone")
	}
	taken := opoperation.TakenChild(parent.Status.Template, parent.Status.ChildTemplates, op.Spec.Template)
	if taken == nil {
		return nil, nil, nil, errors.Errorf("Operation %s did not take OperationTemplate %s when it started", parent.Name, op.Spec.Template)
	}
	below, err := opoperation.TakenBy(taken, parent.Status.ChildTemplates)
	if err != nil {
		return nil, nil, nil, err
	}
	defs, err := opoperation.PassDefinitions(parent.Status.Definitions, append([]v2alpha1.OperationTemplateSnapshot{*taken}, below...)...)
	return taken.DeepCopy(), below, defs, err
}

// buildProcessContext is the context the steps of op read in ws's cluster: about the Operation itself, and about target when there is
// one. Under scope Application there is no one component to read output, outputs, status and the component's own fields
// from, so they are absent.
func buildProcessContext(ctx context.Context, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, target *resolvedTarget) (process.Context, error) {
	params := map[string]interface{}{}
	if r := op.Status.Resolved; r != nil && r.Parameters != nil {
		if err := json.Unmarshal(r.Parameters.Raw, &params); err != nil {
			return nil, errors.Wrap(err, "read status.resolved.parameters")
		}
	}
	// A placement can put the target in a namespace other than its Application's.
	namespace := ws.Namespace
	if namespace == "" {
		namespace = op.Namespace
	}
	data := velaprocess.ContextData{
		Ctx:             ctx,
		Namespace:       namespace,
		AppNamespace:    op.Namespace,
		Cluster:         ws.Cluster,
		CompName:        op.Name,
		OperationName:   op.Name,
		OperationScope:  string(opoperation.Scope(&op.Status.Template.Spec.Attach)),
		OperationParams: params,
		StartTime:       op.Status.StartTime.Format(time.RFC3339),
	}
	if op.Spec.Removal != nil && op.Spec.Removal.Application != nil {
		// Its steps read the same before the Application goes as after.
		data.AppName = op.Spec.Target.Name
	} else if target.inApplication() {
		target.describe(&data)
	}
	left := opoperation.IsLeaving(op)
	if left {
		data.AppName, data.AppRevisionName = op.Spec.Target.ApplicationName(), op.Spec.Removal.Component.Revision
	}
	pCtx := velaprocess.NewContext(data)
	if left {
		pCtx.PushData(velaprocess.ContextComponentName, opoperation.ComponentName(opoperation.LeftOf(op).Name()))
		pCtx.PushData(velaprocess.ContextComponentType, op.Spec.Removal.Component.Type)
	}
	if m := op.Spec.Migration; m != nil {
		pCtx.PushData(velaprocess.ContextMigration, map[string]interface{}{"from": m.From, "to": m.To, "part": m.Part})
	}
	if removed := op.Spec.Removal; removed != nil {
		pCtx.PushData(velaprocess.ContextRemoval, opoperation.RemovalContext(op.Spec.Target, removed))
		if removed.Cluster != nil {
			// Its steps read the same before the cluster goes as after.
			pCtx.PushData(velaprocess.ContextSpokeCluster, opoperation.SpokeClusterContext(op.Spec.Target.Name, removed.Namespace, &removed.Cluster.OperationCluster))
		}
	}
	if up := op.Spec.Upgrade; up != nil {
		pCtx.PushData(velaprocess.ContextUpgrade, opoperation.UpgradeContext(op.Spec.Target, up))
	}
	return pCtx, target.fill(ctx, pCtx, ws)
}

// fillCluster writes the target cluster, as it is now, into pCtx.
func (t *resolvedTarget) fillCluster(ctx context.Context, pCtx process.Context) error {
	sc, err := opoperation.TargetCluster(ctx, t.client, t.cluster.Namespace, t.cluster.Name)
	if err != nil {
		return err
	}
	of, err := fleet.Describe(ctx, t.client, sc)
	if err != nil {
		return err
	}
	pCtx.PushData(velaprocess.ContextSpokeCluster, opoperation.SpokeClusterContext(sc.Name, sc.Namespace, of))
	return nil
}

// describe writes what the Application says of the target into data.
func (t *resolvedTarget) describe(data *velaprocess.ContextData) {
	data.AppName = t.app.Name
	data.AppLabels = t.app.Labels
	data.AppAnnotations = t.app.Annotations
	data.AppRevisionName = t.handler.CurrentAppRevision().Name
	data.Components = t.appFile.Components
	if t.component != nil {
		data.ReplicaKey = t.component.ReplicaKey
	}
}

// fill writes what is read of the target cluster, or of the target component's live objects in ws's cluster, into pCtx, replacing what an earlier
// fill wrote.
func (t *resolvedTarget) fill(ctx context.Context, pCtx process.Context, ws *v2alpha1.OperationWorkflowStatus) error {
	if t != nil && t.cluster != nil {
		return t.fillCluster(ctx, pCtx)
	}
	if t == nil || t.component == nil {
		return nil
	}
	// Spelt as they were at dispatch, since that is how the objects are found again.
	cluster, namespace := ws.Cluster, ws.Namespace
	if p := t.in(ws.Cluster); p != nil {
		cluster = p.Recorded
	}
	ran := t.app.Status.Workflow
	if ran != nil && ran.AppRevision != t.handler.CurrentAppRevision().Name {
		// It is of a revision other than the one the target is read as.
		ran = nil
	}
	if namespace == t.app.Namespace {
		namespace = ""
	}
	var (
		comp    common.ApplicationComponent
		err     error
		healthy bool
		status  *common.ApplicationComponentStatus
		output  *unstructured.Unstructured
		outputs []*unstructured.Unstructured
	)
	if t.op != nil {
		part, err := opoperation.PartOf(ctx, t.client, t.app, t.op, !t.migrated)
		if err != nil {
			return err
		}
		if part == nil {
			if m := t.op.Spec.Migration; m != nil {
				return fmt.Errorf("%s is no longer to be migrated to %s", m.Part, m.To)
			}
			return fmt.Errorf("%s is no longer to be removed", opoperation.PartLeaving(t.op))
		}
		if comp, status, output, outputs, err = t.handler.ReadPart(ctx, t.appParser, t.appFile, part); err != nil {
			return errors.Wrapf(err, "read %s", part.Path)
		}
	} else if comp, err = multicluster.DeployedComponent(ctx, t.client, t.appFile, ran, *t.component, ws.Cluster, ws.Namespace); err != nil {
		return errors.Wrapf(err, "find what component %s is in cluster %s", t.component.Name, ws.Cluster)
	} else if healthy, status, output, outputs, err = t.handler.CheckComponentHealth(t.appParser, t.appFile)(ctx, comp, nil, cluster, namespace); err != nil {
		return errors.Wrapf(err, "read component %s", comp.Name)
	}
	if status == nil {
		status = &common.ApplicationComponentStatus{Healthy: healthy}
	}
	details := t.handler.StatusDetails(comp.Name)
	if details == nil {
		details = map[string]interface{}{}
	}
	params, err := util.RawExtension2Map(comp.Properties)
	if err != nil {
		return errors.Wrapf(err, "read the properties of component %s", comp.Name)
	}
	if params == nil {
		params = map[string]interface{}{}
	}
	fields := map[string]interface{}{
		velaprocess.ContextComponentName:   comp.Name,
		velaprocess.ContextComponentType:   comp.Type,
		velaprocess.ContextComponentParams: params,
		velaprocess.ContextStatus: map[string]interface{}{
			"healthy": status.Healthy, "message": status.Message, "details": details,
		},
	}
	if output != nil && output.Object != nil {
		fields[velaprocess.OutputFieldName] = output.Object
		fields[velaprocess.ContextCompRevisionName] = output.GetLabels()[oam.LabelAppComponentRevision]
	}
	// Each output keeps the name its template or trait gave it.
	named := make(map[string]interface{}, len(outputs))
	for _, o := range outputs {
		if o == nil {
			continue
		}
		key := o.GetLabels()[oam.TraitResource]
		if key == "" {
			key = o.GetName()
		}
		named[key] = o.Object
	}
	fields[velaprocess.OutputsFieldName] = named
	if _, ok := fields[velaprocess.OutputFieldName]; !ok {
		pCtx.RemoveData(velaprocess.OutputFieldName)
	}
	for key, value := range fields {
		pCtx.PushData(key, value)
	}
	return nil
}

// freshRunner reads the target again before its step runs, when another step ran since it was last read: a step that
// follows a promotion sees the promoted component.
type freshRunner struct {
	wfTypes.TaskRunner
	ran     *bool
	refresh func() error
}

// Run implements wfTypes.TaskRunner.
func (r freshRunner) Run(ctx wfContext.Context, options *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	if *r.ran {
		if err := r.refresh(); err != nil {
			return workflowv1alpha1.StepStatus{}, nil, err
		}
	}
	*r.ran = true
	return r.TaskRunner.Run(ctx, options)
}

func withFreshTarget(runners []wfTypes.TaskRunner, refresh func() error) []wfTypes.TaskRunner {
	ran, out := false, make([]wfTypes.TaskRunner, len(runners))
	for i, r := range runners {
		out[i] = freshRunner{TaskRunner: r, ran: &ran, refresh: refresh}
	}
	return out
}

// instanceName is what the engine keeps the state of op's workflow in cluster under: in its caches, and in the name of a
// ConfigMap. The hash keeps apart Operation a in cluster b and Operation a-b.
func instanceName(op *v2alpha1.Operation, cluster string) string {
	sum := sha256.Sum256([]byte(string(op.UID) + "/" + op.Name + "/" + cluster))
	return op.Name[:min(len(op.Name), 200)] + "-" + hex.EncodeToString(sum[:])[:10]
}

// buildWorkflowInstance builds the WorkflowInstance to run in ws's cluster from the
// Operation's resolved (snapshotted) template, carrying forward any
// in-progress WorkflowRunStatus from a previous reconcile of the same
// Operation so the embedded engine can resume mid-workflow rather than
// restart every reconcile.
func buildWorkflowInstance(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus) *wfTypes.WorkflowInstance {
	return &wfTypes.WorkflowInstance{
		WorkflowMeta: wfTypes.WorkflowMeta{
			Name:        instanceName(op, ws.Cluster),
			Namespace:   op.Namespace,
			Annotations: op.Annotations,
			Labels:      op.Labels,
			UID:         op.UID,
			ChildOwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: v2alpha1.SchemeGroupVersion.String(),
					Kind:       v2alpha1.OperationKind,
					Name:       op.Name,
					UID:        op.UID,
					Controller: ptr.To(true),
				},
			},
		},
		Mode:   op.Status.Template.Spec.Workflow.Mode,
		Steps:  op.Status.Template.Spec.Workflow.Steps,
		Status: toEngineStatus(*ws),
	}
}

// toEngineStatus converts ws to the shape the embedded engine understands,
// unwrapping each step back to its plain WorkflowStepStatus -- the engine
// has no notion of our own per-step Attempts history.
func toEngineStatus(ws v2alpha1.OperationWorkflowStatus) workflowv1alpha1.WorkflowRunStatus {
	var steps []workflowv1alpha1.WorkflowStepStatus
	if len(ws.Steps) > 0 {
		steps = make([]workflowv1alpha1.WorkflowStepStatus, len(ws.Steps))
		for i, s := range ws.Steps {
			steps[i] = s.WorkflowStepStatus
		}
	}
	return workflowv1alpha1.WorkflowRunStatus{
		Mode:           ws.Mode,
		Phase:          ws.Phase,
		Message:        ws.Message,
		Suspend:        ws.Suspend,
		SuspendState:   ws.SuspendState,
		Terminated:     ws.Terminated,
		Finished:       ws.Finished,
		ContextBackend: ws.ContextBackend,
		Steps:          steps,
		StartTime:      ws.StartTime,
		EndTime:        ws.EndTime,
	}
}

// operationWorkflowStatusFromEngine converts the embedded engine's own
// status (just returned by ExecuteRunners) back into our shape, wrapping
// each step, reattaching its Attempts history from previous -- either
// carried forward from that same step's own live entry (a step that
// stayed live across this reconcile) or, for a step a restart just
// removed and the engine is only now recreating, from previous's pending
// StepAttempts (see that field's doc on OperationWorkflowStatus) -- and
// recording this step's own completion into Attempts if it just reached a
// terminal phase (see recordStepCompletion).
func operationWorkflowStatusFromEngine(engineStatus workflowv1alpha1.WorkflowRunStatus, previous v2alpha1.OperationWorkflowStatus) v2alpha1.OperationWorkflowStatus {
	attemptsByName := make(map[string][]v2alpha1.OperationStepAttempt, len(previous.Steps)+len(previous.StepAttempts))
	for _, s := range previous.Steps {
		if len(s.Attempts) > 0 {
			attemptsByName[s.Name] = s.Attempts
		}
	}
	for name, attempts := range previous.StepAttempts {
		attemptsByName[name] = attempts
	}

	consumed := make(map[string]bool, len(engineStatus.Steps))
	var steps []v2alpha1.OperationWorkflowStepStatus
	if len(engineStatus.Steps) > 0 {
		steps = make([]v2alpha1.OperationWorkflowStepStatus, len(engineStatus.Steps))
		for i, s := range engineStatus.Steps {
			consumed[s.Name] = true
			steps[i] = v2alpha1.OperationWorkflowStepStatus{
				WorkflowStepStatus: s,
				Attempts:           recordStepCompletion(attemptsByName[s.Name], s),
			}
		}
	}

	// op.Status.Template is a one-time snapshot (never
	// re-resolved after the first reconcile -- see resolveTemplate), so a
	// step name that ever had a pending attempt is guaranteed to reappear
	// in engineStatus.Steps eventually -- but "eventually" isn't "this
	// reconcile": if the workflow suspends, fails, or is otherwise not
	// progressed before that happens, whatever in attemptsByName wasn't
	// just reattached above has to be carried forward here, or it's lost
	// for good the moment this return value replaces op.Status.Workflows.
	var pending map[string][]v2alpha1.OperationStepAttempt
	for name, attempts := range attemptsByName {
		if consumed[name] {
			continue
		}
		if pending == nil {
			pending = make(map[string][]v2alpha1.OperationStepAttempt, len(attemptsByName))
		}
		pending[name] = attempts
	}

	return v2alpha1.OperationWorkflowStatus{
		Cluster:            previous.Cluster,
		Namespace:          previous.Namespace,
		Mode:               engineStatus.Mode,
		Phase:              engineStatus.Phase,
		Message:            engineStatus.Message,
		Suspend:            engineStatus.Suspend,
		SuspendState:       engineStatus.SuspendState,
		Terminated:         engineStatus.Terminated,
		Finished:           engineStatus.Finished,
		ContextBackend:     engineStatus.ContextBackend,
		Steps:              steps,
		StartTime:          engineStatus.StartTime,
		EndTime:            engineStatus.EndTime,
		StepAttempts:       pending,
		Children:           previous.Children,
		Sources:            previous.Sources,
		SourcesRefreshedAt: previous.SourcesRefreshedAt,
	}
}

// recordStepCompletion appends a new attempt to attempts the moment s
// reaches a terminal phase (succeeded, failed, or skipped -- the same
// check the embedded engine itself uses, wfTypes.IsStepFinish, to decide a
// step is done), so every completed execution gets logged exactly once --
// the original run included, not only ones later superseded by a restart.
// s.ID (stable for one execution, see OperationWorkflowStepStatus's doc) is
// what makes "exactly once" possible: a step sitting in the same terminal
// phase across many reconciles has the same ID each time, so comparing
// against the last recorded attempt's ID is enough to avoid duplicates
// without any other bookkeeping.
func recordStepCompletion(attempts []v2alpha1.OperationStepAttempt, s workflowv1alpha1.WorkflowStepStatus) []v2alpha1.OperationStepAttempt {
	if !wfTypes.IsStepFinish(s.Phase, s.Reason) {
		return attempts
	}
	if last := len(attempts) - 1; last >= 0 && attempts[last].ID == s.ID {
		return attempts
	}
	return append(attempts, v2alpha1.OperationStepAttempt{
		AttemptNumber: int64(len(attempts) + 1),
		ID:            s.ID,
		Phase:         s.Phase,
		Message:       s.Message,
		Reason:        s.Reason,
		StartTime:     s.FirstExecuteTime,
	})
}

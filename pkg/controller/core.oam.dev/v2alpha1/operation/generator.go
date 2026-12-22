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
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/pkg/errors"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	process "github.com/kubevela/workflow/pkg/cue/process"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// systemDefinitionNamespace mirrors the "vela-system" fallback namespace
// used for ComponentDefinition/TraitDefinition/WorkflowStepDefinition
// resolution (two-tier: own namespace, then vela-system).
const systemDefinitionNamespace = "vela-system"

// localCluster is the only cluster resolved so far (multi-cluster dispatch
// is KEP 2.15, not yet implemented). It's always populated in status/context
// so a later multi-cluster Operation doesn't need a shape migration.
const localCluster = "local"

// resolvedTarget is what the process context and the target's health are built from, read once per reconcile so
// every step in it sees the same thing. component is nil under Application scope.
type resolvedTarget struct {
	app       *v1beta1.Application
	appParser *appfile.Parser
	appFile   *appfile.Appfile
	handler   *application.AppHandler
	component *common.ApplicationComponent
}

// effectiveScope normalizes an OperationTemplate's attach.scope, defaulting
// the zero value to Component the same way the CRD's own
// +kubebuilder:default does at admission time -- needed because unit tests
// and any other caller that builds an OperationTemplateSpec by hand won't
// go through API server defaulting.
func effectiveScope(scope v2alpha1.OperationAttachScope) v2alpha1.OperationAttachScope {
	if scope == "" {
		return v2alpha1.OperationAttachScopeComponent
	}
	return scope
}

// resolveTarget finds what op runs against and checks that the template attaches to it. It is nil under scope None.
func (r *Reconciler) resolveTarget(ctx context.Context, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplateSpec) (*resolvedTarget, error) {
	scope := effectiveScope(tmpl.Attach.Scope)
	target := op.Spec.Target

	if scope == v2alpha1.OperationAttachScopeNone {
		if target != nil {
			return nil, fmt.Errorf("spec.target must be omitted for attach.scope %q", scope)
		}
		return nil, nil
	}
	if target == nil {
		return nil, fmt.Errorf("spec.target is required for attach.scope %q", scope)
	}
	if string(target.Kind) != string(scope) {
		return nil, fmt.Errorf("operation template is %q-scoped, cannot be invoked against a target of kind %q", scope, target.Kind)
	}

	app, appParser, af, err := r.getAndParseApplication(ctx, op.Namespace, target.ApplicationName())
	if err != nil {
		return nil, err
	}
	resolved := &resolvedTarget{app: app, appParser: appParser, appFile: af}

	if scope == v2alpha1.OperationAttachScopeApplication {
		if err := opoperation.MatchesApplication(app, &tmpl.Attach); err != nil {
			return nil, err
		}
	} else {
		i := slices.IndexFunc(af.Components, func(c common.ApplicationComponent) bool { return c.Name == target.Name })
		if i < 0 {
			return nil, fmt.Errorf("component %q not found in application %q", target.Name, app.Name)
		}
		resolved.component = &af.Components[i]
		if allowed := tmpl.Attach.AllowedComponentTypes; len(allowed) > 0 && !slices.Contains(allowed, resolved.component.Type) {
			return nil, fmt.Errorf("operation template does not allow component type %q (allowed: %v)", resolved.component.Type, allowed)
		}
	}

	if resolved.handler, err = r.newAppHandler(ctx, app, af); err != nil {
		return nil, err
	}
	return resolved, nil
}

// getAndParseApplication fetches the named Application and parses it into
// an Appfile, for resolveTarget.
func (r *Reconciler) getAndParseApplication(ctx context.Context, namespace, name string) (*v1beta1.Application, *appfile.Parser, *appfile.Appfile, error) {
	app := &v1beta1.Application{}
	if err := r.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, app); err != nil {
		return nil, nil, nil, errors.Wrapf(err, "get target application %q", name)
	}

	appParser := appfile.NewApplicationParser(r.Client)
	af, err := appParser.GenerateAppFile(ctx, app)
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

// resolveTemplate finds spec.template in the Operation's own namespace, then vela-system. The CRD's validation keeps
// fields that do not fit attach.scope out of a stored template.
func (r *Reconciler) resolveTemplate(ctx context.Context, op *v2alpha1.Operation) (*v2alpha1.OperationTemplate, error) {
	tmpl := &v2alpha1.OperationTemplate{}
	err := r.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: op.Spec.Template}, tmpl)
	if kerrors.IsNotFound(err) {
		err = r.Get(ctx, client.ObjectKey{Namespace: systemDefinitionNamespace, Name: op.Spec.Template}, tmpl)
	}
	if err != nil {
		return nil, errors.Wrapf(err, "resolve operation template %q", op.Spec.Template)
	}
	return tmpl, nil
}

// snapshotTemplate is what status.template records of tmpl.
func snapshotTemplate(tmpl *v2alpha1.OperationTemplate) *v2alpha1.OperationTemplateSnapshot {
	return &v2alpha1.OperationTemplateSnapshot{
		Name: tmpl.Name, Namespace: tmpl.Namespace, Generation: tmpl.Generation, Spec: *tmpl.Spec.DeepCopy(),
	}
}

// buildProcessContext populates a process.Context for op's resolved target
// -- Option 1 from the KEP: a static workflow whose steps read `context`
// themselves, no `$()` expressions or deferred provider calls. target is
// nil under None scope: no OAM target, so only the target-independent
// fields (operationName, operationParams, ...) are populated. Under
// Application scope, target.component is nil: there is no
// single component to evaluate health for, so output/outputs/status stay
// unset -- a step referencing context.output under Application scope fails
// CUE evaluation with "field not found", which is how that absence is
// enforced (no admission-time rejection).
func buildProcessContext(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget) (process.Context, error) {
	var (
		outputObj                 interface{}
		outputsMap                map[string]interface{}
		status                    *common.ApplicationComponentStatus
		appName, compName         string
		appLabels, appAnnotations map[string]string
		components                []common.ApplicationComponent
	)

	if target != nil {
		appName = target.app.Name
		appLabels = target.app.Labels
		appAnnotations = target.app.Annotations
		components = target.appFile.Components

		if target.component == nil {
			// context.name is "the thing this workflow is about" --
			// established behavior: the Application controller's own
			// workflow sets it identically (generateContextDataFromApp).
			compName = target.app.Name
			// Deliberately NOT set: Output, Outputs, Status.
		} else {
			compName = target.component.Name
			healthCheck := target.handler.CheckComponentHealth(target.appParser, target.appFile)
			isHealthy, s, output, outputs, err := healthCheck(ctx, *target.component, nil, "", "")
			if err != nil {
				return nil, errors.Wrap(err, "check target component health")
			}
			if s == nil {
				s = &common.ApplicationComponentStatus{Name: target.component.Name, Healthy: isHealthy}
			}
			status = s
			if output != nil {
				outputObj = output.Object
			}
			// oam.TraitResource carries each output's original name
			// regardless of whether it came from the component's own
			// template or a trait (see getResourceFromObj in
			// pkg/cue/definition/template.go).
			outputsMap = make(map[string]interface{}, len(outputs))
			for _, o := range outputs {
				if o == nil {
					continue
				}
				key := o.GetLabels()[oam.TraitResource]
				if key == "" {
					key = o.GetName()
				}
				outputsMap[key] = o.Object
			}
		}
	}

	params, err := resolveOperationParams(op.Status.Template.Spec.Parameters, op.Spec.Parameters)
	if err != nil {
		return nil, err
	}

	data := velaprocess.ContextData{
		Namespace:       op.Namespace,
		Cluster:         localCluster,
		AppName:         appName,
		CompName:        compName,
		AppLabels:       appLabels,
		AppAnnotations:  appAnnotations,
		Ctx:             ctx,
		Output:          outputObj,
		Outputs:         outputsMap,
		Status:          status,
		OperationName:   op.Name,
		OperationScope:  string(effectiveScope(op.Status.Template.Spec.Attach.Scope)),
		OperationParams: params,
		StartTime:       op.Status.StartTime.Format(time.RFC3339),
		Components:      components,
	}
	return velaprocess.NewContext(data), nil
}

// resolveOperationParams unifies the caller-supplied Operation.spec.parameters
// against tmplParams's declared `parameter: {...}` CUE schema, so declared
// defaults actually apply instead of leaving the field missing from
// context.operationParams. Uses a bare cuecontext.New(), not
// velacuex.WorkloadCompiler, to avoid that compiler's live-cluster package
// lookups (the template schema is self-contained, no imports).
// tmplParams == nil keeps the old behavior: raw values pass through
// unvalidated.
func resolveOperationParams(tmplParams *v2alpha1.OperationTemplateParameters, raw *runtime.RawExtension) (map[string]interface{}, error) {
	var userParams interface{}
	if raw != nil && len(raw.Raw) > 0 {
		if err := json.Unmarshal(raw.Raw, &userParams); err != nil {
			return nil, errors.Wrap(err, "unmarshal spec.parameters")
		}
	}

	if tmplParams == nil || tmplParams.CUE == "" {
		params, _ := userParams.(map[string]interface{})
		return params, nil
	}

	paramFile := velaprocess.ParameterFieldName + ": {}"
	if userParams != nil {
		bt, err := json.Marshal(userParams)
		if err != nil {
			return nil, errors.Wrap(err, "marshal spec.parameters")
		}
		paramFile = fmt.Sprintf("%s: %s", velaprocess.ParameterFieldName, string(bt))
	}

	val := cuecontext.New().CompileString(strings.Join([]string{tmplParams.CUE, paramFile}, "\n"))
	if val.Err() != nil {
		return nil, errors.Wrap(val.Err(), "compile operation template parameters")
	}

	paramVal := val.LookupPath(cue.ParsePath(velaprocess.ParameterFieldName))
	// Decode alone won't catch a required (no-default) parameter left unset.
	if err := paramVal.Validate(cue.Concrete(true)); err != nil {
		return nil, errors.Wrap(err, "invalid operation parameters")
	}

	var params map[string]interface{}
	if err := paramVal.Decode(&params); err != nil {
		return nil, errors.Wrap(err, "decode operation parameters")
	}
	return params, nil
}

// buildWorkflowInstance builds the WorkflowInstance to run from the
// Operation's resolved (snapshotted) template, carrying forward any
// in-progress WorkflowRunStatus from a previous reconcile of the same
// Operation so the embedded engine can resume mid-workflow rather than
// restart every reconcile.
func buildWorkflowInstance(op *v2alpha1.Operation) *wfTypes.WorkflowInstance {
	instance := &wfTypes.WorkflowInstance{
		WorkflowMeta: wfTypes.WorkflowMeta{
			Name:        op.Name,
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
		Mode:  op.Status.Template.Spec.Workflow.Mode,
		Steps: op.Status.Template.Spec.Workflow.Steps,
	}
	if len(op.Status.Workflows) > 0 {
		instance.Status = toEngineStatus(op.Status.Workflows[0])
	}
	return instance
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
func operationWorkflowStatusFromEngine(cluster string, engineStatus workflowv1alpha1.WorkflowRunStatus, previous v2alpha1.OperationWorkflowStatus) v2alpha1.OperationWorkflowStatus {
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
		Cluster:        cluster,
		Mode:           engineStatus.Mode,
		Phase:          engineStatus.Phase,
		Message:        engineStatus.Message,
		Suspend:        engineStatus.Suspend,
		SuspendState:   engineStatus.SuspendState,
		Terminated:     engineStatus.Terminated,
		Finished:       engineStatus.Finished,
		ContextBackend: engineStatus.ContextBackend,
		Steps:          steps,
		StartTime:      engineStatus.StartTime,
		EndTime:        engineStatus.EndTime,
		StepAttempts:   pending,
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

/*Copyright 2021 The KubeVela Authors.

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

package application

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"cuelang.org/go/cue"

	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	monitorContext "github.com/kubevela/pkg/monitor/context"
	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	"github.com/kubevela/pkg/util/slices"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/kubevela/workflow/pkg/cue/process"
	"github.com/kubevela/workflow/pkg/executor"
	"github.com/kubevela/workflow/pkg/generator"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/config"
	common2 "github.com/oam-dev/kubevela/pkg/controller/common"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application/assemble"
	ctrlutil "github.com/oam-dev/kubevela/pkg/controller/utils"
	"github.com/oam-dev/kubevela/pkg/cue/definition"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/monitor/metrics"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	"github.com/oam-dev/kubevela/pkg/scopeconfine"
	"github.com/oam-dev/kubevela/pkg/sources"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	"github.com/oam-dev/kubevela/pkg/utils/apply"
	"github.com/oam-dev/kubevela/pkg/workflow"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
	wfstep "github.com/oam-dev/kubevela/pkg/workflow/step"
	"github.com/oam-dev/kubevela/pkg/workflow/template"
)

var (
	// DisableResourceApplyDoubleCheck optimize applyComponentFunc by disable post resource existing check after dispatch
	DisableResourceApplyDoubleCheck = false
)

// GenerateApplicationSteps generate application steps.
// nolint:gocyclo
func (h *AppHandler) GenerateApplicationSteps(ctx monitorContext.Context,
	app *v1beta1.Application,
	appParser *appfile.Parser,
	af *appfile.Appfile) (*wfTypes.WorkflowInstance, []wfTypes.TaskRunner, error) {

	appRev := h.currentAppRev
	t := time.Now()
	defer func() {
		metrics.AppReconcileStageDurationHistogram.WithLabelValues("generate-app-steps").Observe(time.Since(t).Seconds())
	}()

	appLabels := map[string]string{
		oam.LabelAppName:      app.Name,
		oam.LabelAppNamespace: app.Namespace,
	}
	// Each step's kube calls are confined by the tier of the definition the
	// step comes from (pkg/workflow/providers/stepscope.go): reads to the
	// Application's namespace plus read grants; a tenant-tier step's writes
	// to the Application's namespace plus write grants. The steps' context
	// carries the same scope, its tenant and project included.
	scoped := h.withRenderScope(ctx.GetContext(), af)
	pCtx := velaprocess.NewContext(appfile.WorkflowContextData(scoped, app, appRev.Name))
	ctxWithRuntimeParams := oamprovidertypes.WithRuntimeParams(scoped, oamprovidertypes.RuntimeParams{
		ComponentApply:       h.applyComponentFunc(appParser, af),
		ComponentRender:      h.renderComponentFunc(appParser, af),
		ComponentHealthCheck: h.deployHealthCheck(appParser, af),
		WorkloadRender: func(ctx context.Context, comp common.ApplicationComponent) (*appfile.Component, error) {
			return appParser.ParseComponentFromRevisionAndClient(ctx, comp, appRev)
		},
		Placements: applicationPlacements{h},

		App:       app,
		AppLabels: appLabels,
		Appfile:   af,
		KubeHandlers: &providertypes.KubeHandlers{
			Apply:  h.Dispatch,
			Delete: h.Delete,
		},
		ConfigFactory: config.NewConfigFactoryWithDispatcher(h.Client, func(ctx context.Context, resources []*unstructured.Unstructured, applyOptions []apply.ApplyOption) error {
			for _, res := range resources {
				res.SetLabels(util.MergeMapOverrideWithDst(res.GetLabels(), appLabels))
			}
			return h.keepRecordRefusal(h.resourceKeeper.Dispatch(ctx, resources, applyOptions))
		}),
		KubeClient: h.Client,
	})
	ctxWithRuntimeParams = providers.WithStepDefinitions(ctxWithRuntimeParams,
		providers.NewStepDefinitions(af.WorkflowSteps, appRev.Spec.WorkflowStepDefinitions))
	ctx.SetContext(ctxWithRuntimeParams)
	steps := af.StepsWithReadDependencies(af.WorkflowSteps)
	instance := generateWorkflowInstance(af, app, steps)
	for i, own := range instance.ChildOwnerReferences {
		instance.ChildOwnerReferences[i] = oam.RecordOwner(ctx, own)
	}
	h.stepReads = af.StepReadDependencies(af.WorkflowSteps)
	executor.InitializeWorkflowInstance(instance)
	runners, err := generator.GenerateRunners(ctx, instance, wfTypes.StepGeneratorOptions{
		Expressions: workflowStepExpressions(af, func(name, stepType string, resolved map[string]sources.SourceResolutionStatus) {
			// Cluster and namespace are empty: a workflow step is not placed the way
			// a component is, so its reads are not per-placement.
			h.recordSourceResolution(sourceKindWorkflowStep, name, stepType, "", "", resolved)
		}, applicationPins(h.Client, h.apiReader, app)),
		Compiler:       providers.DefaultCompiler.Get(),
		ProcessCtx:     pCtx,
		TemplateLoader: template.NewWorkflowStepTemplateRevisionLoader(appRev, h.Client.RESTMapper()),
		StepConvertor:  workflowStepConvertors(app, steps, tenancyctx.From(scoped).Project),
	})
	if err != nil {
		return nil, nil, err
	}
	return instance, runners, nil
}

// copyWorkflowStatusToInstance copies Application workflow status to WorkflowInstance status.
// Returns a WorkflowRunStatus with Mode set and other fields copied from app.Status.Workflow if it exists.
func copyWorkflowStatusToInstance(app *v1beta1.Application, mode *wfTypesv1alpha1.WorkflowExecuteMode) workflowv1alpha1.WorkflowRunStatus {
	status := workflowv1alpha1.WorkflowRunStatus{
		Mode: *mode,
	}

	// Copy status fields if workflow status exists (may be nil on first run)
	if wfStatus := app.Status.Workflow; wfStatus != nil {
		status.Phase = wfStatus.Phase
		status.Message = wfStatus.Message
		status.Suspend = wfStatus.Suspend
		status.SuspendState = wfStatus.SuspendState
		status.Terminated = wfStatus.Terminated
		status.Finished = wfStatus.Finished
		status.ContextBackend = wfStatus.ContextBackend
		status.Steps = wfStatus.Steps
		status.Dependencies = workflow.StepDependencies(wfStatus.Dependencies)
		status.StartTime = wfStatus.StartTime
		status.EndTime = wfStatus.EndTime
	}

	return status
}

// workflowStepExpressions turns on $( ) expressions in the workflow's steps for an
// Application that opts in. The workflow resolves them when each step runs, and
// KubeVela answers context and source as that step's render would.
func workflowStepExpressions(af *appfile.Appfile,
	record func(step, stepType string, resolved map[string]sources.SourceResolutionStatus), vault sources.SensitivePins) *wfTypes.ExpressionOptions {
	if !sources.ExpressionsEnabledFor(af.AppAnnotations) {
		return nil
	}
	opts := sources.StepExpressions(sources.SurfaceWorkflowStep, func(step, _ string) process.Context {
		return velaprocess.NewContext(appfile.GenerateContextDataFromAppFile(af, step))
	}, record, vault)
	return &opts
}

func generateWorkflowInstance(af *appfile.Appfile, app *v1beta1.Application, steps []wfTypesv1alpha1.WorkflowStep) *wfTypes.WorkflowInstance {
	instance := &wfTypes.WorkflowInstance{
		WorkflowMeta: wfTypes.WorkflowMeta{
			Name:        af.Name,
			Namespace:   af.Namespace,
			Annotations: app.Annotations,
			Labels:      app.Labels,
			UID:         app.UID,
			ChildOwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: v1beta1.SchemeGroupVersion.String(),
					Kind:       v1beta1.ApplicationKind,
					Name:       app.Name,
					UID:        app.GetUID(),
					Controller: ptr.To(true),
				},
			},
		},
		Debug: af.Debug,
		Steps: steps,
		Mode:  af.WorkflowMode,
	}
	instance.Status = copyWorkflowStatusToInstance(app, af.WorkflowMode)
	switch app.Status.Phase {
	case common.ApplicationRunning:
		instance.Status.Phase = workflowv1alpha1.WorkflowStateSucceeded
	case common.ApplicationWorkflowSuspending:
		instance.Status.Phase = workflowv1alpha1.WorkflowStateSuspending
	case common.ApplicationWorkflowTerminated:
		instance.Status.Phase = workflowv1alpha1.WorkflowStateTerminated
	default:
		instance.Status.Phase = workflowv1alpha1.WorkflowStateExecuting
	}
	return instance
}

// workflowStepConvertors builds an apply-component step's value from the Application's component
// it names. A step written as builtin-apply-component, the type apply-component becomes once
// converted, is built the same way, so the component a step applies is always one the
// Application declares, never one written into the step. steps are all of the workflow's.
func workflowStepConvertors(app *v1beta1.Application, steps []wfTypesv1alpha1.WorkflowStep, environments tenancyctx.Project) map[string]func(step wfTypesv1alpha1.WorkflowStep) (wfTypesv1alpha1.WorkflowStep, error) {
	convert := func(lstep wfTypesv1alpha1.WorkflowStep) (wfTypesv1alpha1.WorkflowStep, error) {
		copierStep := lstep.DeepCopy()
		if err := convertStepProperties(copierStep, app, environments); err != nil {
			return lstep, errors.WithMessagef(err, "convert [%s]", lstep.Type)
		}
		written := len(lstep.DependsOn)
		inherited := copierStep.DependsOn[written:]
		copierStep.DependsOn = lstep.DeepCopy().DependsOn
		for _, component := range inherited {
			copierStep.DependsOn = append(copierStep.DependsOn, stepsApplying(component, steps, lstep.Name)...)
		}
		copierStep.Type = wfTypes.WorkflowStepTypeBuiltinApplyComponent
		return *copierStep, nil
	}
	return map[string]func(step wfTypesv1alpha1.WorkflowStep) (wfTypesv1alpha1.WorkflowStep, error){
		wfTypes.WorkflowStepTypeApplyComponent:        convert,
		wfTypes.WorkflowStepTypeBuiltinApplyComponent: convert,
	}
}

// stepsApplying names the steps that the step called by waits for when its component depends on component: the one of the
// component's name, or else those that apply it, or else the deploy steps before it. Where there is none it is component
// itself, which the workflow then says it waits for.
func stepsApplying(component string, steps []wfTypesv1alpha1.WorkflowStep, by string) []string {
	var applying, deploying []string
	named, before := false, true
	visit := func(s wfTypesv1alpha1.WorkflowStepBase) {
		if s.Name == by {
			before = false
			return
		}
		named = named || s.Name == component
		switch s.Type {
		case wfTypes.WorkflowStepTypeApplyComponent, wfTypes.WorkflowStepTypeBuiltinApplyComponent:
			var o struct {
				Component string `json:"component"`
			}
			if s.Properties != nil && json.Unmarshal(s.Properties.Raw, &o) == nil && o.Component == component {
				applying = append(applying, s.Name)
			}
		case wfstep.DeployWorkflowStep:
			if before {
				deploying = append(deploying, s.Name)
			}
		}
	}
	for _, s := range steps {
		visit(s.WorkflowStepBase)
		for _, sub := range s.SubSteps {
			visit(sub)
		}
	}
	switch {
	case named:
		return []string{component}
	case len(applying) > 0:
		return applying
	case len(deploying) > 0:
		return deploying
	}
	return []string{component}
}

func convertStepProperties(step *wfTypesv1alpha1.WorkflowStep, app *v1beta1.Application, environments tenancyctx.Project) error {
	o := struct {
		Component string `json:"component"`
		Cluster   string `json:"cluster"`
		Namespace string `json:"namespace"`
		// Environment stands for a namespace and its cluster.
		Environment string `json:"environment"`
	}{}
	js, err := common.RawExtensionPointer{RawExtension: step.Properties}.MarshalJSON()
	if err != nil {
		return err
	}
	// A step with no properties names no component.
	if len(js) > 0 {
		if err := json.Unmarshal(js, &o); err != nil {
			return err
		}
	}

	if o.Environment != "" {
		if o.Namespace != "" {
			return errors.Errorf("name an environment or a namespace, not both")
		}
		if o.Cluster, o.Namespace, err = environments.Place(o.Environment, o.Cluster); err != nil {
			return err
		}
	}

	var componentNames []string
	for _, c := range app.Spec.Components {
		componentNames = append(componentNames, c.Name)
	}

	for _, c := range app.Spec.Components {
		if c.Name == o.Component {
			if dcName, ok := checkDependsOnValidComponent(c.DependsOn, componentNames); !ok {
				return errors.Errorf("component %s not found, which is depended by %s", dcName, c.Name)
			}
			step.Inputs = append(step.Inputs, c.Inputs...)
			for index := range step.Inputs {
				parameterKey := strings.TrimSpace(step.Inputs[index].ParameterKey)
				if parameterKey != "" && !strings.HasPrefix(parameterKey, "properties") && !strings.HasPrefix(parameterKey, "traits[") {
					parameterKey = "properties." + parameterKey
				}
				if parameterKey != "" {
					parameterKey = "value." + parameterKey
				}
				step.Inputs[index].ParameterKey = parameterKey
			}
			step.Outputs = append(step.Outputs, c.Outputs...)
			step.DependsOn = append(step.DependsOn, c.DependsOn...)
			c.Inputs = nil
			c.Outputs = nil
			c.DependsOn = nil
			stepProperties := map[string]interface{}{
				"value":   c,
				"cluster": o.Cluster,
			}
			if o.Namespace != "" {
				stepProperties["namespace"] = o.Namespace
			}
			step.Properties = util.Object2RawExtension(stepProperties)
			return nil
		}
	}
	return errors.Errorf("component %s not found", o.Component)
}

func checkDependsOnValidComponent(dependsOnComponentNames, allComponentNames []string) (string, bool) {
	// does not depend on other components
	if dependsOnComponentNames == nil {
		return "", true
	}
	for _, dc := range dependsOnComponentNames {
		if !slices.Contains(allComponentNames, dc) {
			return dc, false
		}
	}
	return "", true
}

func (h *AppHandler) renderComponentFunc(appParser *appfile.Parser, af *appfile.Appfile) oamprovidertypes.ComponentRender {
	return func(baseCtx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName string, overrideNamespace string) (*unstructured.Unstructured, []*unstructured.Unstructured, error) {
		ctx := multicluster.ContextWithClusterName(baseCtx, clusterName)
		ctx = contextWithReadPlacement(ctx, overrideNamespace, comp.ReplicaKey)

		wl, manifest, err := h.prepareWorkloadAndManifests(ctx, appParser, comp, patcher, af)
		if sources.IsComponentReadNotReady(err) {
			// A render has no way to report "not yet", unlike an apply.
			return nil, nil, errors.WithMessagef(err, "component %q cannot be rendered until what it reads is ready", comp.Name)
		}
		if err != nil {
			h.recordRenderFailureSourceReads(wl, clusterName, overrideNamespace)
			return nil, nil, err
		}
		return renderComponentsAndTraits(manifest, h.currentAppRev, clusterName, h.forcedNamespace(overrideNamespace))
	}
}

func (h *AppHandler) checkComponentHealth(appParser *appfile.Parser, af *appfile.Appfile) oamprovidertypes.ComponentHealthCheck {
	return h.checkHealthOf(appParser, af, resourcekeeper.ResourceKeeper.ContainsResources, false, nil)
}

// deployHealthCheck is the check a deploy step runs before it applies: a component it finds healthy is not applied. One that the
// dispatcher applies on every run (redispatchOnRun) is so applied by the check itself, which leaves an unchanged render as it
// is, and those that depend on it go on. For a composition the check does what its apply would: it stamps the placement with
// the current revision and dispatches its traits' objects into that revision's tracker. A component that reads a trigger is
// always applied, so it renders what was read.
func (h *AppHandler) deployHealthCheck(appParser *appfile.Parser, af *appfile.Appfile) oamprovidertypes.ComponentHealthCheck {
	apply := h.applyComponentFunc(appParser, af)
	return func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName string, overrideNamespace string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
		again := false
		check := h.checkHealthOf(appParser, af, resourcekeeper.ResourceKeeper.ContainsResources, true, func(wl *appfile.Component) {
			again = redispatchOnRun(wl, util.IsAutoUpdate(af.AppAnnotations))
		})
		healthy, status, output, outputs, err := check(ctx, comp, patcher, clusterName, overrideNamespace)
		if err != nil || !healthy || !again {
			return healthy, status, output, outputs, err
		}
		if _, _, applied, _, err := apply(ctx, comp, patcher, clusterName, overrideNamespace); err != nil || !applied {
			return false, nil, nil, nil, err
		}
		return check(ctx, comp, patcher, clusterName, overrideNamespace)
	}
}

// checkHealthOf checks the health of a component whose resources dispatched accepts; any other has none yet. rendered, if
// any, is given the component as it rendered.
func (h *AppHandler) checkHealthOf(appParser *appfile.Parser, af *appfile.Appfile, dispatched func(resourcekeeper.ResourceKeeper, []*unstructured.Unstructured) bool, deploying bool, rendered func(*appfile.Component)) oamprovidertypes.ComponentHealthCheck {
	return func(baseCtx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName string, overrideNamespace string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
		ctx := multicluster.ContextWithClusterName(h.withRenderScope(baseCtx, af), clusterName)
		ctx = contextWithComponentNamespace(ctx, overrideNamespace)
		ctx = contextWithReplicaKey(ctx, comp.ReplicaKey)

		if why := h.migrations.hold(comp, clusterName); why != "" {
			return false, &common.ApplicationComponentStatus{Name: comp.Name, Healthy: false, Message: why}, nil, nil, nil
		}
		if isComp, err := h.isComposition(ctx, comp); err != nil {
			return false, nil, nil, nil, err
		} else if isComp {
			r, err := h.reconcileComposition(ctx, appParser, af, comp, clusterName, overrideNamespace)
			if err != nil {
				return false, nil, nil, nil, err
			}
			if deploying {
				if err := h.stampCompositionRevision(ctx, comp.Name, clusterName); err != nil {
					return false, nil, nil, nil, err
				}
				if err := h.applyCompositionTraits(ctx, appParser, af, comp, clusterName, overrideNamespace, r); err != nil {
					return false, nil, nil, nil, err
				}
			}
			healthy, status, output := compositionHealth(comp, clusterName, overrideNamespace, r)
			return healthy, status, output, nil, nil
		}

		wl, manifest, err := h.prepareWorkloadAndManifests(ctx, appParser, comp, patcher, af)
		if sources.IsComponentReadNotReady(err) {
			return false, &common.ApplicationComponentStatus{Name: comp.Name, Healthy: false, Message: err.Error()}, nil, nil, nil
		}
		if err != nil {
			h.recordRenderFailureSourceReads(wl, clusterName, overrideNamespace)
			return false, nil, nil, nil, err
		}
		h.renderAsRequester(ctx, wl)
		if deploying && sources.ReadsTriggers(wl.Ctx.GetCtx()) {
			return false, nil, nil, nil, nil
		}

		readyWorkload, readyTraits, err := renderComponentsAndTraits(manifest, h.currentAppRev, clusterName, h.forcedNamespace(overrideNamespace))
		if err != nil {
			return false, nil, nil, nil, err
		}
		checkSkipApplyWorkload(wl)
		if rendered != nil {
			rendered(wl)
		}
		return h.delivery().health(ctx, renderedPlacement{af: af, wl: wl, manifest: manifest, workload: readyWorkload, traits: readyTraits,
			cluster: clusterName, namespace: overrideNamespace, replicaKey: comp.ReplicaKey, dispatched: dispatched})
	}
}

// CheckComponentHealth is the health check for an Operation, which reads a component as it is in the cluster: one an earlier
// revision applied is read too, since the current revision may not have come to it yet. A component with an object gone is
// not healthy, and the rest of it is read, since a step may have taken that object away.
func (h *AppHandler) CheckComponentHealth(appParser *appfile.Parser, af *appfile.Appfile) oamprovidertypes.ComponentHealthCheck {
	check := h.checkHealthOf(appParser, af, resourcekeeper.ResourceKeeper.RecordsResources, false, nil)
	return func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName, overrideNamespace string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
		if isComp, err := h.isComposition(ctx, comp); err != nil {
			return false, nil, nil, nil, err
		} else if isComp {
			return h.recordedComposition(comp, clusterName, overrideNamespace)
		}
		var gone definition.Gone
		healthy, status, output, outputs, err := check(definition.ContextWithGone(ctx, &gone), comp, patcher, clusterName, overrideNamespace)
		if err == nil && status != nil && len(gone) > 0 {
			healthy, status.Healthy, status.Message = false, false, gone.String()
		}
		return healthy, status, output, outputs, err
	}
}

// ContextWithRenderScope is ctx confined as the Application's own renders are: to its namespace, tenant, project and
// placements.
func (h *AppHandler) ContextWithRenderScope(ctx context.Context, af *appfile.Appfile) context.Context {
	return h.withRenderScope(ctx, af)
}

// CurrentAppRevision is the revision the handler renders from.
func (h *AppHandler) CurrentAppRevision() *v1beta1.ApplicationRevision { return h.currentAppRev }

// ReadLeaving has h read what is being garbage collected, for as long as it is there.
func (h *AppHandler) ReadLeaving() { h.resourceKeeper.ReadCollected() }

// StatusDetails are the details the named component's status was last evaluated to, as the types CUE gave them.
func (h *AppHandler) StatusDetails(component string) map[string]interface{} {
	v, _ := h.statusDetails.Load(component)
	details, _ := v.(map[string]interface{})
	return details
}

func (d inProcessDelivery) health(ctx context.Context, p renderedPlacement) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
	h := d.h
	dispatchResources := p.traits
	if !p.wl.SkipApplyWorkload {
		dispatchResources = append([]*unstructured.Unstructured{p.workload}, p.traits...)
	}
	if !p.dispatched(h.resourceKeeper, dispatchResources) {
		return false, nil, nil, nil, nil
	}
	status, output, outputs, isHealth, err := h.collectHealthStatus(auth.ContextWithUserInfo(ctx, h.app), p.wl, p.namespace, false)
	if err != nil {
		return false, nil, nil, nil, err
	}
	return isHealth, status, output, outputs, nil
}

func (d dispatchedDelivery) health(ctx context.Context, p renderedPlacement) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
	h := d.h
	dispatched, err := h.componentDispatched(ctx, p.af, p.wl, p.workload, p.traits, p.af.Components, p.cluster, p.namespace, p.replicaKey)
	if err != nil || !dispatched {
		return false, nil, nil, nil, err
	}
	isHealth, status, err := h.componentHealthCheck(ctx, p.wl, p.cluster, p.namespace, p.replicaKey)
	return isHealth, status, nil, nil, err
}

func (h *AppHandler) applyComponentFunc(appParser *appfile.Parser, af *appfile.Appfile) oamprovidertypes.ComponentApply {
	return h.migrations.applying(h, h.applyRendered(appParser, af))
}

// applyRendered applies a component as it renders.
func (h *AppHandler) applyRendered(appParser *appfile.Parser, af *appfile.Appfile) oamprovidertypes.ComponentApply {
	return func(baseCtx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName string, overrideNamespace string) (*unstructured.Unstructured, []*unstructured.Unstructured, bool, string, error) {
		t := time.Now()
		appRev := h.currentAppRev
		defer func() { metrics.ApplyComponentTimeHistogram.WithLabelValues("-").Observe(time.Since(t).Seconds()) }()

		ctx := multicluster.ContextWithClusterName(h.withRenderScope(baseCtx, af), clusterName)
		ctx = contextWithComponentNamespace(ctx, overrideNamespace)
		ctx = contextWithReplicaKey(ctx, comp.ReplicaKey)

		// A composition runs through the composition engine, not the render.
		if isComp, err := h.isComposition(ctx, comp); err != nil {
			return nil, nil, false, "", err
		} else if isComp {
			// Its parts are dispatched past the check below, which also makes the namespace a project first deploys to.
			if waiting := h.blueprintWaiting(baseCtx, clusterName, overrideNamespace); waiting != "" {
				return nil, nil, false, waiting, nil
			}
			r, err := h.reconcileComposition(ctx, appParser, af, comp, clusterName, overrideNamespace)
			if err != nil {
				return nil, nil, false, "", err
			}
			if err := h.stampCompositionRevision(ctx, comp.Name, clusterName); err != nil {
				return nil, nil, false, "", err
			}
			if err := h.applyCompositionTraits(ctx, appParser, af, comp, clusterName, overrideNamespace, r); err != nil {
				return nil, nil, false, "", err
			}
			healthy, waiting, err := compositionApplyResult(r)
			return nil, nil, healthy, waiting, err
		}

		wl, manifest, err := h.prepareWorkloadAndManifests(ctx, appParser, comp, patcher, af)
		if sources.IsComponentReadNotReady(err) {
			// Not applied until what it reads is there.
			klog.V(common2.LogDebug).InfoS("component waits on a read", "app", klog.KObj(h.app), "component", comp.Name,
				"cluster", clusterName, "reason", err.Error())
			h.recordWaiting(comp, clusterName, overrideNamespace, err)
			return nil, nil, false, err.Error(), nil
		}
		if err != nil {
			h.recordRenderFailureSourceReads(wl, clusterName, overrideNamespace)
			return nil, nil, false, "", err
		}
		h.renderAsRequester(ctx, wl)
		unmarkForTenantStep(baseCtx, af, comp, patcher, manifest)

		readyWorkload, readyTraits, err := renderComponentsAndTraits(manifest, appRev, clusterName, h.forcedNamespace(overrideNamespace))
		if err != nil {
			return nil, nil, false, "", err
		}
		if waiting := h.blueprintWaiting(baseCtx, clusterName, overrideNamespace); waiting != "" {
			return nil, nil, false, waiting, nil
		}
		if waiting, err := h.planesWaiting(baseCtx, wl, clusterName); err != nil || waiting != "" {
			return nil, nil, false, waiting, err
		}
		checkSkipApplyWorkload(wl)
		workload, traits, isHealth, waiting, err := h.delivery().apply(ctx, renderedPlacement{af: af, wl: wl, manifest: manifest, workload: readyWorkload, traits: readyTraits,
			cluster: clusterName, namespace: overrideNamespace, replicaKey: comp.ReplicaKey})
		if err != nil || !isHealth || h.outsideWorkflow {
			return workload, traits, isHealth, waiting, err
		}
		readNamespace, _ := readPlacementFrom(ctx)
		if short := h.componentReads().shortOf(comp, clusterName, readNamespace); short != "" {
			return nil, nil, false, short, nil
		}
		return workload, traits, true, waiting, nil
	}
}

func (d inProcessDelivery) apply(ctx context.Context, p renderedPlacement) (*unstructured.Unstructured, []*unstructured.Unstructured, bool, string, error) {
	h := d.h
	appRev := h.currentAppRev
	af, wl, readyWorkload, readyTraits, clusterName, overrideNamespace := p.af, p.wl, p.workload, p.traits, p.cluster, p.namespace
	// Resources a Component of this component still controls are adopted, not refused.
	ctx = contextWithAdoptFrom(ctx, h.dispatchedFrom(wl.Name))

	isHealth := true
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.MultiStageComponentApply) {
		manifestDispatchers, err := h.generateDispatcher(appRev, h.latestAppRev, readyWorkload, readyTraits, overrideNamespace, af.AppAnnotations,
			h.followedSources(af.Sources))
		if err != nil {
			return nil, nil, false, "", errors.WithMessage(err, "generateDispatcher")
		}

		for _, dispatcher := range manifestDispatchers {
			if isHealth, err := dispatcher.run(ctx, wl, appRev, clusterName); !isHealth || err != nil {
				return nil, nil, false, "", err
			}
		}
	} else {
		dispatchResources := readyTraits
		if !wl.SkipApplyWorkload {
			dispatchResources = append([]*unstructured.Unstructured{readyWorkload}, readyTraits...)
		}

		if err := h.Dispatch(ctx, h.Client, clusterName, common.WorkflowResourceCreator, dispatchResources...); err != nil {
			return nil, nil, false, "", errors.WithMessage(err, "Dispatch")
		}
		var err error
		_, _, _, isHealth, err = h.collectHealthStatus(ctx, wl, overrideNamespace, false)
		if err != nil {
			return nil, nil, false, "", errors.WithMessage(err, "CollectHealthStatus")
		}
	}

	if DisableResourceApplyDoubleCheck {
		return readyWorkload, readyTraits, isHealth, "", nil
	}
	workload, traits, err := getComponentResources(auth.ContextWithUserInfo(ctx, h.app), p.manifest, wl.SkipApplyWorkload, h.Client)
	return workload, traits, isHealth, "", err
}

func (d dispatchedDelivery) apply(ctx context.Context, p renderedPlacement) (*unstructured.Unstructured, []*unstructured.Unstructured, bool, string, error) {
	isHealth, late, err := d.h.dispatchComponent(ctx, p.af, p.wl, p.workload, p.traits, p.af.Components, p.cluster, p.namespace, p.replicaKey)
	if err != nil {
		return nil, nil, false, "", errors.WithMessage(err, "DispatchComponent")
	}
	return p.workload, p.traits, isHealth, late, nil
}

// unmarkForTenantStep removes the dispatch marks a system definition's grant
// put on manifest when a tenant-tier workflow step applies comp patched, or
// applies a component that is not one of the Application's as written: the
// Application's own components are the ones admission checked. Dispatch then
// decides those objects by the usual rules.
func unmarkForTenantStep(ctx context.Context, af *appfile.Appfile, comp common.ApplicationComponent, patcher *cue.Value, manifest *types.ComponentManifest) {
	if manifest == nil || !providers.TenantStep(ctx) {
		return
	}
	if patcher == nil {
		for _, c := range af.Components {
			if sameComponent(c, comp) {
				return
			}
		}
	}
	for _, obj := range append([]*unstructured.Unstructured{manifest.ComponentOutput}, manifest.ComponentOutputsAndTraits...) {
		if obj != nil {
			scopeconfine.Unmark(obj)
		}
	}
}

// sameComponent is whether a and b are the same component as JSON values,
// whatever their key order and with each number as written, with empty
// properties the same as none.
func sameComponent(a, b common.ApplicationComponent) bool {
	norm := func(c common.ApplicationComponent) (interface{}, bool) {
		raw, err := json.Marshal(c)
		if err != nil {
			return nil, false
		}
		var v map[string]interface{}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber() // a number keeps its digits as written
		if err := dec.Decode(&v); err != nil {
			return nil, false
		}
		dropEmptyProperties(v)
		if traits, ok := v["traits"].([]interface{}); ok {
			for _, t := range traits {
				if m, ok := t.(map[string]interface{}); ok {
					dropEmptyProperties(m)
				}
			}
		}
		return v, true
	}
	na, okA := norm(a)
	nb, okB := norm(b)
	return okA && okB && reflect.DeepEqual(na, nb)
}

func dropEmptyProperties(m map[string]interface{}) {
	if p, ok := m["properties"].(map[string]interface{}); ok && len(p) == 0 {
		delete(m, "properties")
	}
	if m["properties"] == nil {
		delete(m, "properties")
	}
}

// redirectTraitToLocalIfNeed will override cluster field to be local for traits which are control plane only
func redirectTraitToLocalIfNeed(appRev *v1beta1.ApplicationRevision, readyTraits []*unstructured.Unstructured) []*unstructured.Unstructured {
	traits := readyTraits
	controlPlaneOnly := controlPlaneOnlyTraits(appRev)
	for index, readyTrait := range readyTraits {
		if controlPlaneOnly[readyTrait.GetLabels()[oam.TraitTypeLabel]] {
			oam.SetCluster(traits[index], multicluster.ClusterLocalName)
			traits[index].SetNamespace(appRev.GetNamespace())
		}
	}
	return traits
}

func (h *AppHandler) prepareWorkloadAndManifests(ctx context.Context,
	appParser *appfile.Parser,
	comp common.ApplicationComponent,
	patcher *cue.Value,
	af *appfile.Appfile) (*appfile.Component, *types.ComponentManifest, error) {
	wl, err := appParser.ParseComponentFromRevisionAndClient(ctx, comp, h.currentAppRev)
	if err != nil {
		return nil, nil, errors.WithMessage(err, "ParseWorkload")
	}
	wl.Patch = patcher
	allTraits := wl.Traits
	rendered, err := h.delivery().selectTraits(ctx, comp, wl, af)
	if err != nil {
		return nil, nil, err
	}

	readNamespace, _ := readPlacementFrom(ctx)
	scope, err := h.componentReads().deliver(ctx, withRenderedTraits(comp, allTraits, rendered), af.Components,
		multicluster.ClusterNameInContext(ctx), readNamespace)
	if sources.IsComponentReadNotReady(err) {
		// Unwrapped: its reason is what the component's status shows.
		return nil, nil, err
	}
	if err != nil {
		return nil, nil, errors.WithMessage(err, "deliver component reads")
	}

	manifest, err := af.GenerateComponentManifest(wl, func(ctxData *velaprocess.ContextData) {
		// The render's confined reads need the Application's namespace in its scope. An
		// appfile built from a pinned revision, as the source refresh renders, may carry
		// neither a context nor the namespace, so both come from the Application here.
		if ctxData.AppNamespace == "" {
			ctxData.AppNamespace = h.app.Namespace
		}
		base := ctxData.Ctx
		if base == nil {
			base = ctx
		}
		ctxData.Ctx = h.withRenderScope(base, af)
		withComponentScope(ctxData, scope)
		h.withTriggerScope(ctxData, comp)
		if ns := componentNamespaceFromContext(ctx); ns != "" {
			ctxData.Namespace = ns
		}
		if rk := replicaKeyFromContext(ctx); rk != "" {
			ctxData.ReplicaKey = rk
		}
		ctxData.Cluster = pkgmulticluster.Local
		if cluster, ok := pkgmulticluster.ClusterFrom(ctx); ok && cluster != "" {
			ctxData.Cluster = cluster
		}
		// cluster info are secrets stored in the control plane cluster
		ctxData.ClusterVersion = multicluster.GetVersionInfoFromObject(pkgmulticluster.WithCluster(ctx, types.ClusterLocalName), h.Client, ctxData.Cluster)
		ctxData.CompRevision, _ = ctrlutil.ComputeSpecHash(comp)

		if utilfeature.DefaultMutableFeatureGate.Enabled(features.MultiStageComponentApply) {
			// inject the main workload output as "output" in the context
			// A refusal is logged where it is made.
			object, _, err := h.liveWorkloadOutput(ctx, wl, ctxData)
			if err != nil {
				// The traits render without context.output. Say why, so a requester
				// who may not read the workload is not left with a silent gap.
				klog.V(common2.LogDebug).InfoS("failed to fetch workload output resource", "app", klog.KObj(h.app),
					"component", comp.Name, "err", err.Error())
			} else if object != nil {
				ctxData.Output = object
			}
		}
	})
	if err != nil {
		// wl, not nil, here and below: it holds the source statuses the render
		// collected before giving up, and its callers report them.
		return wl, nil, errors.WithMessage(err, "GenerateComponentManifest")
	}
	if ns, _ := readPlacementFrom(ctx); ns != "" && h.forcedNamespace(ns) == "" {
		af.DefaultNamespace(manifest, ns)
	}
	if err := af.SetOAMContract(manifest); err != nil {
		return wl, nil, errors.WithMessage(err, "SetOAMContract")
	}
	return wl, manifest, nil
}

// forcedNamespace is where everything placed in namespace goes, or empty where that is only for what names none.
func (h *AppHandler) forcedNamespace(namespace string) string {
	if h.app.GetAnnotations()[oam.AnnotationPlacementNamespaceDefault] == "true" {
		return ""
	}
	return namespace
}

// resourceNamespaces says where what is placed in namespace is.
func (h *AppHandler) resourceNamespaces(namespace string) util.NamespaceAccessor {
	forced := h.forcedNamespace(namespace)
	if forced == "" && namespace != "" {
		return util.NewApplicationResourceNamespaceAccessor(namespace, "")
	}
	return util.NewApplicationResourceNamespaceAccessor(h.app.Namespace, forced)
}

func renderComponentsAndTraits(manifest *types.ComponentManifest, appRev *v1beta1.ApplicationRevision, clusterName string, overrideNamespace string) (*unstructured.Unstructured, []*unstructured.Unstructured, error) {
	readyWorkload, readyTraits, err := assemble.PrepareBeforeApply(manifest, appRev, DisableAllComponentRevision)
	if err != nil {
		return nil, nil, errors.WithMessage(err, "assemble resources before apply fail")
	}
	if clusterName != "" {
		oam.SetClusterIfEmpty(readyWorkload, clusterName)
		for _, readyTrait := range readyTraits {
			oam.SetClusterIfEmpty(readyTrait, clusterName)
		}
	}
	if overrideNamespace != "" {
		readyWorkload.SetNamespace(overrideNamespace)
		for _, readyTrait := range readyTraits {
			readyTrait.SetNamespace(overrideNamespace)
		}
	}
	readyTraits = redirectTraitToLocalIfNeed(appRev, readyTraits)
	return readyWorkload, readyTraits, nil
}

// selectTraits holds the PostDispatch traits back until the workload is healthy, unless
// another component reads their outputs.
func (d inProcessDelivery) selectTraits(_ context.Context, comp common.ApplicationComponent, wl *appfile.Component, af *appfile.Appfile) ([]*appfile.Trait, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.MultiStageComponentApply) {
		return wl.Traits, nil
	}
	needPostDispatchOutputs := componentOutputsConsumed(comp, af.Components)
	serviceHealthy := d.h.postDispatchReady(wl)
	// not including PostDispatch type traits in the workload if the component service is not healthy
	// because PostDispatch type traits might have references to fields that are only populated when the service is healthy
	if !serviceHealthy && !needPostDispatchOutputs {
		nonPostDispatchTraits := []*appfile.Trait{}
		for _, trait := range wl.Traits {
			if trait.FullTemplate.TraitDefinition.Spec.Stage != v1beta1.PostDispatch {
				nonPostDispatchTraits = append(nonPostDispatchTraits, trait)
			}
		}
		wl.Traits = nonPostDispatchTraits
	}
	return wl.Traits, nil
}

// selectTraits leaves the PostDispatch traits to vela-agent, which renders them against the
// live workload from what the Component ships in spec.postRender. Their reads are delivered
// now, since the parameters it ships are resolved.
func (d dispatchedDelivery) selectTraits(_ context.Context, comp common.ApplicationComponent, wl *appfile.Component, af *appfile.Appfile) ([]*appfile.Trait, error) {
	all := wl.Traits
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.MultiStageComponentApply) {
		return all, nil
	}
	if componentOutputsConsumed(comp, af.Components) {
		return nil, fmt.Errorf("component %s: another component reads an output of its PostDispatch traits, which a dispatched component cannot offer yet", comp.Name)
	}
	wl.Traits, wl.PostDispatchTraits = splitPostDispatch(wl.Traits)
	return all, nil
}

func (inProcessDelivery) readsLiveWorkload() bool { return true }

// readsLiveWorkload is false: the hub never reads a dispatched workload; vela-agent renders
// what needs it.
func (dispatchedDelivery) readsLiveWorkload() bool { return false }

// postDispatchReady reports whether a component's workload is healthy enough for its
// PostDispatch traits to render.
func (h *AppHandler) postDispatchReady(wl *appfile.Component) bool {
	for _, svc := range h.services {
		if svc.Name == wl.Name {
			return svc.WorkloadHealthy || svc.Healthy
		}
	}
	return false
}

// splitPostDispatch separates the PostDispatch traits from the rest.
func splitPostDispatch(traits []*appfile.Trait) (rest, post []*appfile.Trait) {
	for _, t := range traits {
		if def := t.FullTemplate.TraitDefinition; def != nil && def.Spec.Stage == v1beta1.PostDispatch {
			post = append(post, t)
			continue
		}
		rest = append(rest, t)
	}
	return rest, post
}

// componentOutputsConsumed returns true if any other component depends on outputs produced
// from PostDispatch traits (valueFrom starting with "outputs.").
func componentOutputsConsumed(comp common.ApplicationComponent, components []common.ApplicationComponent) bool {
	outputNames := map[string]struct{}{}
	for _, o := range comp.Outputs {
		if strings.HasPrefix(o.ValueFrom, "outputs.") {
			outputNames[o.Name] = struct{}{}
		}
	}
	if len(outputNames) == 0 {
		return false
	}
	for _, c := range components {
		if c.Name == comp.Name {
			continue
		}
		for _, in := range c.Inputs {
			if _, ok := outputNames[in.From]; ok {
				return true
			}
		}
	}
	return false
}

func checkSkipApplyWorkload(comp *appfile.Component) {
	for _, trait := range comp.Traits {
		if trait.FullTemplate.TraitDefinition.Spec.ManageWorkload {
			comp.SkipApplyWorkload = true
			break
		}
	}
}

func getComponentResources(ctx context.Context, manifest *types.ComponentManifest, skipStandardWorkload bool, cli client.Client) (*unstructured.Unstructured, []*unstructured.Unstructured, error) {
	var (
		workload *unstructured.Unstructured
		traits   []*unstructured.Unstructured
	)
	if !skipStandardWorkload {
		v := manifest.ComponentOutput.DeepCopy()
		if err := cli.Get(ctx, client.ObjectKeyFromObject(manifest.ComponentOutput), v); err != nil {
			return nil, nil, err
		}
		workload = v
	}

	for _, trait := range manifest.ComponentOutputsAndTraits {
		v := trait.DeepCopy()
		remoteCtx := multicluster.ContextWithClusterName(ctx, oam.GetCluster(v))
		if err := cli.Get(remoteCtx, client.ObjectKeyFromObject(trait), v); err != nil {
			return workload, nil, err
		}
		traits = append(traits, v)
	}
	return workload, traits, nil
}

// withRenderScope records on ctx, unless it already holds one, the render scope of h's
// Application (pkg/oam/renderscope): its namespace, and on each managed cluster the namespaces
// its topology places it into. The workflow seeds it for its steps, and a deploy step records
// its own exact placements; a component rendered outside the workflow (the source refresh, the
// health check) is given the same, or every confined read in it is refused for recording no
// Application namespace.
func (h *AppHandler) withRenderScope(ctx context.Context, af *appfile.Appfile) context.Context {
	if s, ok := renderscope.From(ctx); ok && s.AppNamespace != "" {
		return ctx
	}
	ctx = renderscope.WithAppNamespace(ctx, h.app.Namespace)
	ctx = withTenancy(ctx, h.Client, h.app)
	var policies []v1beta1.AppPolicy
	if af != nil {
		policies = af.Policies
	}
	placements, err := pkgpolicy.GetPlacementsFromTopologyPolicies(ctx, h.Client, h.app.Namespace, policies, resourcekeeper.AllowCrossNamespaceResource)
	if err != nil {
		klog.V(4).InfoS("no topology placements recorded for the render scope", "app", klog.KObj(h.app), "err", err)
		return ctx
	}
	return withStepEnvironments(renderscope.WithPlacements(ctx, pkgpolicy.PlacementNamespaces(placements, h.app.Namespace)), af)
}

// withTenancy records on ctx, unless it already is, whose app's renders are. A reconcile records it before the
// Application is parsed, so everything rendered in it reads the same context.tenant and context.project: components,
// policies and the expressions in their properties and the workflow's.
func withTenancy(ctx context.Context, c client.Client, app *v1beta1.Application) context.Context {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || tenancyctx.Recorded(ctx) {
		return ctx
	}
	m, err := tenancy.Lookup(ctx, c, app.Namespace)
	if err != nil {
		klog.ErrorS(err, "reading the Application's tenant for context.tenant", "app", klog.KObj(app))
		return ctx
	}
	return tenancyctx.With(ctx, m.Info())
}

// withStepEnvironments adds the project's environments its steps name, which are the Application's own as the ones its
// topology names are.
func withStepEnvironments(ctx context.Context, af *appfile.Appfile) context.Context {
	project := tenancyctx.From(ctx).Project
	if af == nil || len(project.Environments) == 0 {
		return ctx
	}
	at := map[string][]string{}
	add := func(properties *runtime.RawExtension) {
		var o struct {
			Environment string `json:"environment"`
		}
		if properties == nil || json.Unmarshal(properties.Raw, &o) != nil {
			return
		}
		env, ok := project.Environments[o.Environment]
		if !ok {
			return
		}
		for _, c := range env.Clusters {
			at[c] = append(at[c], env.Namespace)
		}
	}
	for _, s := range af.WorkflowSteps {
		add(s.Properties)
		for _, sub := range s.SubSteps {
			add(sub.Properties)
		}
	}
	return renderscope.WithEnvironments(ctx, at)
}

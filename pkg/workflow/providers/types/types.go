/*
Copyright 2022 The KubeVela Authors.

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

package types

import (
	"context"
	"encoding/json"
	"time"

	"cuelang.org/go/cue"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/pkg/util/singleton"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"
	"github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/config"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// ComponentApply apply oam component. A non-empty waiting is why the component
// was not applied yet: it has not failed, and is to be retried as a component
// that is not yet healthy, with waiting as the reason.
type ComponentApply func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName string, overrideNamespace string) (workload *unstructured.Unstructured, traits []*unstructured.Unstructured, healthy bool, waiting string, err error)

// ComponentRender render oam component.
type ComponentRender func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName string, overrideNamespace string) (*unstructured.Unstructured, []*unstructured.Unstructured, error)

// ComponentHealthCheck health check oam component.
type ComponentHealthCheck func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, clusterName string, overrideNamespace string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error)

// DispatchOperations starts the Operations that a step of an Operation dispatches, or looks at those it started.
type DispatchOperations func(step string, what oamoperation.DispatchProperties) Dispatched

// Dispatched is how the children of a step stand, and what that makes of the step: failed, waiting, or done.
type Dispatched struct {
	Failed, Waiting bool
	Message         string
	Children        []v2alpha1.OperationChild
}

// ControlWorkflow does action to the workflow of the Application that an Operation runs against, from step if one is given.
// ctx is the call's, so made as whoever the Operation's steps act as. An error may pass; Outcome says what will not.
type ControlWorkflow func(ctx context.Context, action, step string) (Outcome, error)

// WriteStatus merges patch, a JSON merge patch, into what Operations have recorded about the target of the running one, in
// the cluster it runs in. An error may pass; Outcome says what will not.
type WriteStatus func(patch []byte) (Outcome, error)

// MigrateComponent says how the component stands that the running Operation migrates, for the run of the step with ID
// session.
type MigrateComponent func(session string) Outcome

// RemoveTarget says how the Tenant or Project stands that the running Operation removes.
type RemoveTarget func() (Outcome, error)

// BlueprintRollout moves the SpokeClusters in the running Operation's namespace to another revision of the blueprint they
// follow. An error may pass; Outcome says what will not.
type BlueprintRollout interface {
	// Plan puts clusters in waves, and keeps other rollouts off them until the Operation is over.
	Plan(what RolloutPlan) (RolloutPlanned, Outcome, error)
	// Roll moves those named, which Plan returned, and waits until each is healthy.
	Roll(clusters []string, timeout time.Duration) (Outcome, error)
	// Undo puts back every cluster the Operation moved.
	Undo(timeout time.Duration) (Outcome, error)
}

// RolloutPlan is a rollout as a step asks for it.
type RolloutPlan struct {
	Blueprint string `json:"blueprint"`
	// Revision is a ClusterBlueprintRevision, or the newest published.
	Revision string        `json:"revision,omitempty"`
	Waves    []RolloutWave `json:"waves"`
}

// RolloutWave picks the clusters of a wave from those no wave before it has.
type RolloutWave struct {
	Name string `json:"name"`
	// MatchLabels picks every cluster where it is empty.
	MatchLabels map[string]string `json:"matchLabels,omitempty"`
	// MaxClusters leaves the rest to the waves after it. Zero is no limit.
	MaxClusters int `json:"maxClusters,omitempty"`
}

// RolloutPlanned is what became of a RolloutPlan.
type RolloutPlanned struct {
	Revision string `json:"revision"`
	// Waves are those with any cluster in them.
	Waves []RolloutPlannedWave `json:"waves"`
}

// RolloutPlannedWave is a wave with its clusters.
type RolloutPlannedWave struct {
	Name     string   `json:"name"`
	Clusters []string `json:"clusters"`
}

// Outcome is what KubeVela did for a step, or why it could not, or what the step waits for.
type Outcome struct {
	Failed  bool
	Waiting bool
	Message string
}

// WorkloadRender render application component into workload
type WorkloadRender func(ctx context.Context, comp common.ApplicationComponent) (*appfile.Component, error)

const (
	componentApplyKey       providertypes.ContextKey = "componentApply"
	componentRenderKey      providertypes.ContextKey = "componentRender"
	componentHealthCheckKey providertypes.ContextKey = "componentHealthCheck"
	workloadRenderKey       providertypes.ContextKey = "workloadRender"
	appKey                  providertypes.ContextKey = "app"
	appfileKey              providertypes.ContextKey = "appfile"
	configFactoryKey        providertypes.ContextKey = "configFactory"
	kubeconfigKey           providertypes.ContextKey = "kubeconfig"
	dispatchOperationsKey   providertypes.ContextKey = "dispatchOperations"
	controlWorkflowKey      providertypes.ContextKey = "controlWorkflow"
	writeStatusKey          providertypes.ContextKey = "writeStatus"
	migrateComponentKey     providertypes.ContextKey = "migrateComponent"
	removeTargetKey         providertypes.ContextKey = "removeTarget"
	blueprintRolloutKey     providertypes.ContextKey = "blueprintRollout"
)

// RuntimeParams is the params for runtime
type RuntimeParams struct {
	ComponentApply       ComponentApply
	ComponentRender      ComponentRender
	ComponentHealthCheck ComponentHealthCheck
	WorkloadRender       WorkloadRender
	App                  *v1beta1.Application
	AppLabels            map[string]string
	Appfile              *appfile.Appfile
	Action               types.Action
	ConfigFactory        config.Factory
	KubeHandlers         *providertypes.KubeHandlers
	KubeClient           client.Client
	KubeConfig           *rest.Config
	FieldLabel           string
	// DispatchOperations, ControlWorkflow, WriteStatus, MigrateComponent, RemoveTarget and BlueprintRollout are there in a step of an
	// Operation only.
	DispatchOperations DispatchOperations
	ControlWorkflow    ControlWorkflow
	WriteStatus        WriteStatus
	MigrateComponent   MigrateComponent
	RemoveTarget       RemoveTarget
	BlueprintRollout   BlueprintRollout
}

// OAMParams is the legacy oam input parameters of a provider.
type OAMParams[T any] struct {
	Params T
	RuntimeParams
}

// Params is the input parameters of a provider.
type Params[T any] struct {
	Params T `json:"$params"`
	RuntimeParams
}

// Returns is the returns of a provider.
type Returns[T any] struct {
	Returns T `json:"$returns"`
}

// GenericProviderFn is the provider function
type GenericProviderFn[T any, U any] func(context.Context, *Params[T]) (*U, error)

// Call marshal value into json and decode into underlying function input
// parameters, then fill back the returned output value
func (fn GenericProviderFn[T, U]) Call(ctx context.Context, value cue.Value) (cue.Value, error) {
	type p struct {
		Params T `json:"$params"`
	}
	params := new(p)
	bs, err := value.MarshalJSON()
	if err != nil {
		return value, err
	}
	if err = json.Unmarshal(bs, params); err != nil {
		return value, err
	}
	runtimeParams := RuntimeParamsFrom(ctx)
	label, _ := value.Label()
	runtimeParams.FieldLabel = label
	ret, err := fn(ctx, &Params[T]{Params: params.Params, RuntimeParams: runtimeParams})
	if err != nil {
		return value, err
	}
	return value.FillPath(cue.ParsePath(""), ret), nil
}

// OAMGenericProviderFn is the legacy oam provider function
type OAMGenericProviderFn[T any, U any] func(context.Context, *OAMParams[T]) (*U, error)

// Call marshal value into json and decode into underlying function input
// parameters, then fill back the returned output value
func (fn OAMGenericProviderFn[T, U]) Call(ctx context.Context, value cue.Value) (cue.Value, error) {
	params := new(T)
	bs, err := value.MarshalJSON()
	if err != nil {
		return value, err
	}
	if err = json.Unmarshal(bs, params); err != nil {
		return value, err
	}
	runtimeParams := RuntimeParamsFrom(ctx)
	label, _ := value.Label()
	runtimeParams.FieldLabel = label
	ret, err := fn(ctx, &OAMParams[T]{Params: *params, RuntimeParams: runtimeParams})
	if err != nil {
		return value, err
	}
	return value.FillPath(cue.ParsePath(""), ret), nil
}

// NativeProviderFn is the legacy native provider function
type NativeProviderFn func(context.Context, *Params[cue.Value]) (cue.Value, error)

// Call marshal value into json and decode into underlying function input
// parameters, then fill back the returned output value
func (fn NativeProviderFn) Call(ctx context.Context, value cue.Value) (cue.Value, error) {
	runtimeParams := RuntimeParamsFrom(ctx)
	return fn(ctx, &Params[cue.Value]{Params: value, RuntimeParams: runtimeParams})
}

// OAMNativeProviderFn is the legacy oam native provider function
type OAMNativeProviderFn func(context.Context, *OAMParams[cue.Value]) (cue.Value, error)

// Call marshal value into json and decode into underlying function input
// parameters, then fill back the returned output value
func (fn OAMNativeProviderFn) Call(ctx context.Context, value cue.Value) (cue.Value, error) {
	runtimeParams := RuntimeParamsFrom(ctx)
	return fn(ctx, &OAMParams[cue.Value]{Params: value, RuntimeParams: runtimeParams})
}

// WithRuntimeParams returns a copy of parent in which the runtime params value is set
func WithRuntimeParams(parent context.Context, params RuntimeParams) context.Context {
	ctx := context.WithValue(parent, componentApplyKey, params.ComponentApply)
	ctx = context.WithValue(ctx, componentRenderKey, params.ComponentRender)
	ctx = context.WithValue(ctx, componentHealthCheckKey, params.ComponentHealthCheck)
	ctx = context.WithValue(ctx, workloadRenderKey, params.WorkloadRender)

	ctx = context.WithValue(ctx, appKey, params.App)
	ctx = context.WithValue(ctx, providertypes.LabelsKey, params.AppLabels)
	ctx = context.WithValue(ctx, appfileKey, params.Appfile)

	ctx = context.WithValue(ctx, providertypes.KubeHandlersKey, params.KubeHandlers)
	ctx = context.WithValue(ctx, providertypes.ActionKey, params.Action)
	ctx = context.WithValue(ctx, configFactoryKey, params.ConfigFactory)

	ctx = context.WithValue(ctx, providertypes.KubeClientKey, params.KubeClient)
	ctx = context.WithValue(ctx, kubeconfigKey, params.KubeConfig)

	ctx = WithControlWorkflow(WithDispatchOperations(ctx, params.DispatchOperations), params.ControlWorkflow)
	ctx = WithMigrateComponent(WithWriteStatus(ctx, params.WriteStatus), params.MigrateComponent)
	return WithBlueprintRollout(WithRemoveTarget(ctx, params.RemoveTarget), params.BlueprintRollout)
}

// WithMigrateComponent returns a copy of parent whose steps migrate the Operation's component with migrate.
func WithMigrateComponent(parent context.Context, migrate MigrateComponent) context.Context {
	return context.WithValue(parent, migrateComponentKey, migrate)
}

// WithRemoveTarget returns a copy of parent whose steps have the Operation's target go with remove.
func WithRemoveTarget(parent context.Context, remove RemoveTarget) context.Context {
	return context.WithValue(parent, removeTargetKey, remove)
}

// WithBlueprintRollout returns a copy of parent whose steps roll a blueprint out with rollout.
func WithBlueprintRollout(parent context.Context, rollout BlueprintRollout) context.Context {
	return context.WithValue(parent, blueprintRolloutKey, rollout)
}

// WithWriteStatus returns a copy of parent whose steps record on the Operation's target with write.
func WithWriteStatus(parent context.Context, write WriteStatus) context.Context {
	return context.WithValue(parent, writeStatusKey, write)
}

// WithControlWorkflow returns a copy of parent whose steps control the Application's workflow with control.
func WithControlWorkflow(parent context.Context, control ControlWorkflow) context.Context {
	return context.WithValue(parent, controlWorkflowKey, control)
}

// WithDispatchOperations returns a copy of parent whose steps dispatch Operations with dispatch.
func WithDispatchOperations(parent context.Context, dispatch DispatchOperations) context.Context {
	return context.WithValue(parent, dispatchOperationsKey, dispatch)
}

// RuntimeParamsFrom returns the runtime params value stored in ctx, if any.
func RuntimeParamsFrom(ctx context.Context) RuntimeParams {
	params := RuntimeParams{}
	if apply, ok := ctx.Value(componentApplyKey).(ComponentApply); ok {
		params.ComponentApply = apply
	}
	if render, ok := ctx.Value(componentRenderKey).(ComponentRender); ok {
		params.ComponentRender = render
	}
	if healthCheck, ok := ctx.Value(componentHealthCheckKey).(ComponentHealthCheck); ok {
		params.ComponentHealthCheck = healthCheck
	}
	if workloadRender, ok := ctx.Value(workloadRenderKey).(WorkloadRender); ok {
		params.WorkloadRender = workloadRender
	}
	if app, ok := ctx.Value(appKey).(*v1beta1.Application); ok {
		params.App = app
	}
	if appLabels, ok := ctx.Value(providertypes.LabelsKey).(map[string]string); ok {
		params.AppLabels = appLabels
	}
	if appfile, ok := ctx.Value(appfileKey).(*appfile.Appfile); ok {
		params.Appfile = appfile
	}
	if kubeHanlders, ok := ctx.Value(providertypes.KubeHandlersKey).(*providertypes.KubeHandlers); ok {
		params.KubeHandlers = kubeHanlders
	}
	if action, ok := ctx.Value(providertypes.ActionKey).(types.Action); ok {
		params.Action = action
	}
	if configFactory, ok := ctx.Value(configFactoryKey).(config.Factory); ok {
		params.ConfigFactory = configFactory
	}
	if kubeClient, ok := ctx.Value(providertypes.KubeClientKey).(client.Client); ok {
		params.KubeClient = kubeClient
	} else {
		params.KubeClient = singleton.KubeClient.Get()
	}
	if dispatch, ok := ctx.Value(dispatchOperationsKey).(DispatchOperations); ok {
		params.DispatchOperations = dispatch
	}
	if control, ok := ctx.Value(controlWorkflowKey).(ControlWorkflow); ok {
		params.ControlWorkflow = control
	}
	if write, ok := ctx.Value(writeStatusKey).(WriteStatus); ok {
		params.WriteStatus = write
	}
	if migrate, ok := ctx.Value(migrateComponentKey).(MigrateComponent); ok {
		params.MigrateComponent = migrate
	}
	if remove, ok := ctx.Value(removeTargetKey).(RemoveTarget); ok {
		params.RemoveTarget = remove
	}
	if rollout, ok := ctx.Value(blueprintRolloutKey).(BlueprintRollout); ok {
		params.BlueprintRollout = rollout
	}
	if kubeConfig, ok := ctx.Value(kubeconfigKey).(*rest.Config); ok {
		params.KubeConfig = kubeConfig
	} else {
		params.KubeConfig = singleton.KubeConfig.Get()
	}
	return params
}

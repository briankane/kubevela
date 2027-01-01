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
	"fmt"
	"time"

	"cuelang.org/go/cue"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/pkg/util/singleton"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"
	"github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/config"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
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

// ControlWorkflow does action to the workflow of the Application that an Operation runs against: a restart from step, or a
// rollback to revision, if one is given.
// ctx is the call's, so made as whoever the Operation's steps act as. An error may pass; Outcome says what will not.
type ControlWorkflow func(ctx context.Context, action, step, revision string) (Outcome, error)

// WriteStatus merges patch, a JSON merge patch, into what Operations have recorded about the target of the running one, in
// the cluster it runs in. An error may pass; Outcome says what will not.
type WriteStatus func(patch []byte) (Outcome, error)

// MigrateComponent says how the component stands that the running Operation migrates, for the run of the step with ID
// session.
type MigrateComponent func(session string) Outcome

// RemoveTarget says how the Tenant, Project, addon or Application stands that the running Operation removes.
type RemoveTarget func() (Outcome, error)

// UpgradeTarget says how the rollout stands of the new version of what the running Operation upgrades: an addon, or the
// blueprint of a Tenant or a cluster.
type UpgradeTarget func() (Outcome, error)

// The kinds of thing that Access is asked about.
const (
	AccessToCluster           = "Cluster"
	AccessToApplication       = "Application"
	AccessToOperationTemplate = "OperationTemplate"
)

// AccessTo is something that a step means to use: a cluster, an Application in the Operation's namespace, or a template.
type AccessTo struct{ Kind, Namespace, Name string }

// Access says why whoever runs the Operation may not have a step use something, or "". An error is about the asking.
type Access func(what AccessTo) (refusal string, err error)

// ClusterRollout is the running ClusterRollout, for one of its steps to move clusters with. An error may pass; Outcome says what
// will not. A nil names is every cluster it moved.
type ClusterRollout interface {
	// Current is the rollout as it stands.
	Current() *v1beta1.ClusterRollout
	// Select has step take clusters that no step before it has. Asked again, it is those step has already.
	Select(step string, pick RolloutPick) (RolloutClusters, error)
	// Move assigns the rollout's revision to the clusters named, and does not wait for them to be healthy. One that requires
	// what is not there yet has timeout to be moved.
	Move(step string, names []string, timeout time.Duration) (RolloutClusters, error)
	// Wait waits until each cluster named is healthy on the revision.
	Wait(names []string, good RolloutGood) (RolloutClusters, error)
	// Roll is Select, Move and Wait, batchSize clusters at a time, where 0 is all of them.
	Roll(step string, pick RolloutPick, batchSize int, good RolloutGood) (RolloutClusters, error)
	// Undo puts back the clusters named that were moved, giving each timeout to be healthy again. In a rollout of others it
	// undoes those, the last started first.
	Undo(step string, names []string, timeout time.Duration) (RolloutClusters, error)
	// Start starts a rollout for step, or finds the one that step started for the same before. It is nil where there is none,
	// which is no failure where the rollout is not for that blueprint.
	Start(step string, what RolloutStart) (*v1beta1.ClusterRollout, Outcome, error)
	// Started is the rollout called name that a step started, or nil where none did.
	Started(name string) (*v1beta1.ClusterRollout, error)
}

// RolloutStart is what a step says of the rollout to start.
type RolloutStart struct {
	// Name is of the rollout. Left empty, it is made of the step's and of the rest.
	Name                          string
	Blueprint, Revision, Strategy string
	MatchLabels                   map[string]string
	BreakRequirements             bool
}

// RolloutPick is which clusters of a rollout a step takes, from those no step before it has.
type RolloutPick struct {
	// MatchLabels picks every cluster where it is empty.
	MatchLabels map[string]string
	// MaxClusters is how many at most. Zero is no limit.
	MaxClusters int
}

// RolloutGood is when a moved cluster is good.
type RolloutGood struct {
	// Timeout is how long each has to be healthy.
	Timeout time.Duration
	// HealthyFor is how long each has to stay so.
	HealthyFor time.Duration
}

// RolloutClusters is how the clusters stand that a step asked about, and what that makes of the step.
type RolloutClusters struct {
	Outcome
	Clusters []v1beta1.ClusterRolloutCluster
}

// Outcome is what KubeVela did for a step, or why it could not, or what the step waits for.
type Outcome struct {
	Failed  bool
	Waiting bool
	Message string
}

// Conclude ends the step of params as got says, or has it wait. An error has the step run again.
func Conclude[T any](params *Params[T], got Outcome, err error) (*struct{}, error) {
	switch {
	case err != nil:
		return nil, err
	case got.Failed:
		params.Action.Fail(got.Message)
	case got.Waiting:
		params.Action.Wait(got.Message)
	default:
		params.Action.Message(got.Message)
	}
	return &struct{}{}, nil
}

// Placements are where an Application's topologies have its components go.
type Placements interface {
	pkgpolicy.Before
	// Record records where a deploy step has the components go that its topologies say something about. For the topologies
	// and components it is about, it takes the place of what was recorded.
	Record(topologies, components []string, at []common.ComponentPlacement)
	// Came is told where the topologies of a deploy step come to that find clusters by themselves.
	Came(at []common.TopologyPlaces)
	// Going is told every place that a deploy step has its components go, before it applies them.
	Going(at map[string][]v1alpha1.PlacementDecision)
}

// WorkloadRender render application component into workload
type WorkloadRender func(ctx context.Context, comp common.ApplicationComponent) (*appfile.Component, error)

// PlaneNeeds are the planes a cluster has to have for each of components.
func (render WorkloadRender) PlaneNeeds(ctx context.Context, components []common.ApplicationComponent) (map[string][]planeneeds.Need, error) {
	needs := map[string][]planeneeds.Need{}
	for _, c := range components {
		wl, err := render(ctx, c)
		if err != nil {
			return nil, fmt.Errorf("failed to read which planes component %s needs: %w", c.Name, err)
		}
		needs[c.Name] = wl.PlaneNeeds()
	}
	return needs, nil
}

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
	upgradeTargetKey        providertypes.ContextKey = "upgradeTarget"
	accessKey               providertypes.ContextKey = "access"
	clusterRolloutKey       providertypes.ContextKey = "clusterRollout"
	placementsKey           providertypes.ContextKey = "placements"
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
	// Placements is there in a step of an Application only.
	Placements Placements
	// DispatchOperations, ControlWorkflow, WriteStatus, MigrateComponent, RemoveTarget, UpgradeTarget and Access are there in
	// a step of an Operation only.
	DispatchOperations DispatchOperations
	ControlWorkflow    ControlWorkflow
	WriteStatus        WriteStatus
	MigrateComponent   MigrateComponent
	RemoveTarget       RemoveTarget
	UpgradeTarget      UpgradeTarget
	Access             Access
	// ClusterRollout is there in a step of a ClusterRollout only.
	ClusterRollout ClusterRollout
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
	ctx = context.WithValue(ctx, placementsKey, params.Placements)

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
	ctx = context.WithValue(ctx, accessKey, params.Access)
	ctx = WithUpgradeTarget(WithRemoveTarget(ctx, params.RemoveTarget), params.UpgradeTarget)
	return WithClusterRollout(ctx, params.ClusterRollout)
}

// WithMigrateComponent returns a copy of parent whose steps migrate the Operation's component with migrate.
func WithMigrateComponent(parent context.Context, migrate MigrateComponent) context.Context {
	return context.WithValue(parent, migrateComponentKey, migrate)
}

// WithRemoveTarget returns a copy of parent whose steps have the Operation's target go with remove.
func WithRemoveTarget(parent context.Context, remove RemoveTarget) context.Context {
	return context.WithValue(parent, removeTargetKey, remove)
}

// WithUpgradeTarget returns a copy of parent whose steps have the Operation's target upgraded with upgrade.
func WithUpgradeTarget(parent context.Context, upgrade UpgradeTarget) context.Context {
	return context.WithValue(parent, upgradeTargetKey, upgrade)
}

// WithClusterRollout returns a copy of parent whose steps move clusters with rollout.
func WithClusterRollout(parent context.Context, rollout ClusterRollout) context.Context {
	return context.WithValue(parent, clusterRolloutKey, rollout)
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
	if placements, ok := ctx.Value(placementsKey).(Placements); ok {
		params.Placements = placements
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
	if upgrade, ok := ctx.Value(upgradeTargetKey).(UpgradeTarget); ok {
		params.UpgradeTarget = upgrade
	}
	if access, ok := ctx.Value(accessKey).(Access); ok {
		params.Access = access
	}
	if rollout, ok := ctx.Value(clusterRolloutKey).(ClusterRollout); ok {
		params.ClusterRollout = rollout
	}
	if kubeConfig, ok := ctx.Value(kubeconfigKey).(*rest.Config); ok {
		params.KubeConfig = kubeConfig
	} else {
		params.KubeConfig = singleton.KubeConfig.Get()
	}
	return params
}

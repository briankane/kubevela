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
// Package operation has what a step of an Operation asks of KubeVela itself.
package operation

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/workflow/pkg/cue/model"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// ProviderName is the name the package is imported by, after "vela/".
const ProviderName = "operation"

// DispatchParams are the parameters of #Dispatch.
type DispatchParams = oamprovidertypes.Params[oamoperation.DispatchProperties]

// DispatchVars is what #Dispatch returns.
type DispatchVars struct {
	Succeeded int                       `json:"succeeded"`
	Failed    int                       `json:"failed"`
	Children  []v2alpha1.OperationChild `json:"children"`
}

// DispatchReturns are the returns of #Dispatch.
type DispatchReturns = oamprovidertypes.Returns[DispatchVars]

// Dispatch starts the children of the running step, or looks at those it started, and has the step wait, end or fail.
func Dispatch(ctx context.Context, params *DispatchParams) (*DispatchReturns, error) {
	// Which step it is comes from the engine, not from what the step says.
	process := providertypes.RuntimeParamsFrom(ctx).ProcessContext
	if params.DispatchOperations == nil || process == nil {
		return nil, fmt.Errorf("vela/operation.#Dispatch works in a step of an Operation only")
	}
	step, _ := process.GetData(model.ContextStepName).(string)
	if step == "" {
		return nil, fmt.Errorf("vela/operation.#Dispatch: the step has no name")
	}
	got := params.DispatchOperations(step, params.Params)
	switch {
	case got.Failed:
		params.Action.Fail(got.Message)
	case got.Waiting:
		params.Action.Wait(got.Message)
	default:
		params.Action.Message(got.Message)
	}
	out := DispatchVars{Children: append([]v2alpha1.OperationChild{}, got.Children...)}
	for _, c := range got.Children {
		if c.Phase == v2alpha1.OperationPhaseSucceeded {
			out.Succeeded++
		} else if c.Over() {
			out.Failed++
		}
	}
	return &DispatchReturns{Returns: out}, nil
}

// ControlVars are the parameters of #ControlWorkflow.
type ControlVars struct {
	Action string `json:"action"`
	Step   string `json:"step,omitempty"`
}

// ControlParams are the parameters of #ControlWorkflow, as a provider takes them.
type ControlParams = oamprovidertypes.Params[ControlVars]

// Control does something to the workflow of the Application that the running Operation is on, or fails the step.
func Control(ctx context.Context, params *ControlParams) (*struct{}, error) {
	if params.ControlWorkflow == nil {
		return nil, fmt.Errorf("vela/operation.#ControlWorkflow works in a step of an Operation only")
	}
	got, err := params.ControlWorkflow(ctx, params.Params.Action, params.Params.Step)
	return conclude(params, got, err)
}

// StatusVars are the parameters of #WriteStatus.
type StatusVars struct {
	Patch json.RawMessage `json:"patch"`
}

// StatusParams are the parameters of #WriteStatus, as a provider takes them.
type StatusParams = oamprovidertypes.Params[StatusVars]

// WriteStatus records something on the target of the running Operation, or fails the step.
func WriteStatus(_ context.Context, params *StatusParams) (*struct{}, error) {
	if params.WriteStatus == nil {
		return nil, fmt.Errorf("vela/operation.#WriteStatus works in a step of an Operation only")
	}
	got, err := params.WriteStatus(params.Params.Patch)
	return conclude(params, got, err)
}

// Migrate has the component that the running Operation migrates applied as its new type, and the step wait until it is healthy.
func Migrate(ctx context.Context, params *oamprovidertypes.Params[struct{}]) (*struct{}, error) {
	process := providertypes.RuntimeParamsFrom(ctx).ProcessContext
	if params.MigrateComponent == nil || process == nil {
		return nil, fmt.Errorf("vela/operation.#MigrateComponent works in a step of an Operation only")
	}
	session, _ := process.GetData(model.ContextStepSessionID).(string)
	return conclude(params, params.MigrateComponent(session), nil)
}

// Remove has the target of the running Operation go, and the step wait until it is gone.
func Remove(_ context.Context, params *oamprovidertypes.Params[struct{}]) (*struct{}, error) {
	if params.RemoveTarget == nil {
		return nil, fmt.Errorf("vela/operation.#RemoveTarget works in a step of an Operation only")
	}
	got, err := params.RemoveTarget()
	return conclude(params, got, err)
}

// PlanReturns are the returns of #PlanRollout.
type PlanReturns = oamprovidertypes.Returns[oamprovidertypes.RolloutPlanned]

// PlanRollout puts the clusters following a blueprint in waves, or fails the step.
func PlanRollout(_ context.Context, params *oamprovidertypes.Params[oamprovidertypes.RolloutPlan]) (*PlanReturns, error) {
	if params.BlueprintRollout == nil {
		return nil, fmt.Errorf("vela/operation.#PlanRollout works in a step of an Operation only")
	}
	planned, got, err := params.BlueprintRollout.Plan(params.Params)
	if _, err := conclude(params, got, err); err != nil {
		return nil, err
	}
	planned.Waves = append([]oamprovidertypes.RolloutPlannedWave{}, planned.Waves...)
	return &PlanReturns{Returns: planned}, nil
}

// WaveVars are the parameters of #RollWave and #UndoRollout.
type WaveVars struct {
	Clusters []string `json:"clusters,omitempty"`
	Timeout  string   `json:"timeout"`
}

// RollWave moves clusters that the running Operation planned, and has the step wait until they are healthy.
func RollWave(_ context.Context, params *oamprovidertypes.Params[WaveVars]) (*struct{}, error) {
	return withTimeout(params, "#RollWave", func(timeout time.Duration) (oamprovidertypes.Outcome, error) {
		return params.BlueprintRollout.Roll(params.Params.Clusters, timeout)
	})
}

// UndoRollout puts back the clusters that the running Operation moved, and has the step wait until they are healthy.
func UndoRollout(_ context.Context, params *oamprovidertypes.Params[WaveVars]) (*struct{}, error) {
	return withTimeout(params, "#UndoRollout", func(timeout time.Duration) (oamprovidertypes.Outcome, error) {
		return params.BlueprintRollout.Undo(timeout)
	})
}

func withTimeout(params *oamprovidertypes.Params[WaveVars], name string, do func(time.Duration) (oamprovidertypes.Outcome, error)) (*struct{}, error) {
	if params.BlueprintRollout == nil {
		return nil, fmt.Errorf("vela/operation.%s works in a step of an Operation only", name)
	}
	timeout, err := time.ParseDuration(params.Params.Timeout)
	if err != nil || timeout <= 0 {
		return conclude(params, oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf("timeout %q is not a duration such as 10m", params.Params.Timeout)}, nil)
	}
	got, err := do(timeout)
	return conclude(params, got, err)
}

// conclude ends a step as got says, or has it wait. An error has the step run again.
func conclude[T any](params *oamprovidertypes.Params[T], got oamprovidertypes.Outcome, err error) (*struct{}, error) {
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

//go:embed operation.cue
var template string

// GetTemplate returns the CUE of the package.
func GetTemplate() string { return template }

// GetProviders returns its functions.
func GetProviders() map[string]cuexruntime.ProviderFn {
	return map[string]cuexruntime.ProviderFn{
		"dispatch":     oamprovidertypes.GenericProviderFn[oamoperation.DispatchProperties, DispatchReturns](Dispatch),
		"control":      oamprovidertypes.GenericProviderFn[ControlVars, struct{}](Control),
		"migrate":      oamprovidertypes.GenericProviderFn[struct{}, struct{}](Migrate),
		"remove":       oamprovidertypes.GenericProviderFn[struct{}, struct{}](Remove),
		"plan-rollout": oamprovidertypes.GenericProviderFn[oamprovidertypes.RolloutPlan, PlanReturns](PlanRollout),
		"roll-wave":    oamprovidertypes.GenericProviderFn[WaveVars, struct{}](RollWave),
		"undo-rollout": oamprovidertypes.GenericProviderFn[WaveVars, struct{}](UndoRollout),
		"write-status": oamprovidertypes.GenericProviderFn[StatusVars, struct{}](WriteStatus),
	}
}

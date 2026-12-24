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

// Package clusterrollout has what a step of a ClusterRollout asks of KubeVela itself.
package clusterrollout

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/workflow/pkg/cue/model"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"

	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// ProviderName is the name the package is imported by, after "vela/".
const ProviderName = "clusterrollout"

// RollVars are the parameters of #RollClusters.
type RollVars struct {
	MatchLabels map[string]string `json:"matchLabels,omitempty"`
	MaxClusters int               `json:"maxClusters,omitempty"`
	BatchSize   int               `json:"batchSize,omitempty"`
	Timeout     string            `json:"timeout"`
}

// UndoVars are the parameters of #UndoRollout.
type UndoVars struct {
	Timeout string `json:"timeout"`
}

// Roll moves clusters, and has the step wait until they are healthy.
func Roll(ctx context.Context, params *oamprovidertypes.Params[RollVars]) (*struct{}, error) {
	vars := params.Params
	return within(params, "#RollClusters", vars.Timeout, func(timeout time.Duration) (oamprovidertypes.Outcome, error) {
		if vars.MaxClusters < 0 || vars.BatchSize < 0 {
			return oamprovidertypes.Outcome{Failed: true, Message: "maxClusters and batchSize are more than 0"}, nil
		}
		// Which step it is comes from the engine, not from what the step says.
		step := ""
		if process := providertypes.RuntimeParamsFrom(ctx).ProcessContext; process != nil {
			step, _ = process.GetData(model.ContextStepName).(string)
		}
		if step == "" {
			return oamprovidertypes.Outcome{}, fmt.Errorf("vela/clusterrollout.#RollClusters: the step has no name")
		}
		return params.ClusterRollout.Roll(step, oamprovidertypes.RolloutPick{MatchLabels: vars.MatchLabels, MaxClusters: vars.MaxClusters, BatchSize: vars.BatchSize, Timeout: timeout})
	})
}

// Undo puts back the clusters that were moved, and has the step wait until they are healthy.
func Undo(_ context.Context, params *oamprovidertypes.Params[UndoVars]) (*struct{}, error) {
	return within(params, "#UndoRollout", params.Params.Timeout, func(timeout time.Duration) (oamprovidertypes.Outcome, error) {
		return params.ClusterRollout.Undo(timeout)
	})
}

func within[T any](params *oamprovidertypes.Params[T], name, given string, do func(time.Duration) (oamprovidertypes.Outcome, error)) (*struct{}, error) {
	if params.ClusterRollout == nil {
		return nil, fmt.Errorf("vela/clusterrollout.%s works in a step of a ClusterRollout only", name)
	}
	timeout, err := time.ParseDuration(given)
	if err != nil || timeout <= 0 {
		return oamprovidertypes.Conclude(params, oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf("timeout %q is not a duration such as 10m", given)}, nil)
	}
	got, err := do(timeout)
	return oamprovidertypes.Conclude(params, got, err)
}

//go:embed clusterrollout.cue
var template string

// GetTemplate returns the CUE of the package.
func GetTemplate() string { return template }

// GetProviders returns its functions.
func GetProviders() map[string]cuexruntime.ProviderFn {
	return map[string]cuexruntime.ProviderFn{
		"roll-clusters": oamprovidertypes.GenericProviderFn[RollVars, struct{}](Roll),
		"undo-rollout":  oamprovidertypes.GenericProviderFn[UndoVars, struct{}](Undo),
	}
}

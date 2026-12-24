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

package clusterrollout

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kubevela/workflow/pkg/cue/model"
	"github.com/kubevela/workflow/pkg/cue/process"
	"github.com/kubevela/workflow/pkg/mock"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"

	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

type asked struct {
	step    string
	pick    oamprovidertypes.RolloutPick
	timeout time.Duration
	got     oamprovidertypes.Outcome
}

func (a *asked) Roll(step string, pick oamprovidertypes.RolloutPick) (oamprovidertypes.Outcome, error) {
	a.step, a.pick = step, pick
	return a.got, nil
}

func (a *asked) Undo(timeout time.Duration) (oamprovidertypes.Outcome, error) {
	a.timeout = timeout
	return a.got, nil
}

func params[T any](vars T, ro oamprovidertypes.ClusterRollout) (*oamprovidertypes.Params[T], *mock.Action) {
	act := &mock.Action{}
	p := &oamprovidertypes.Params[T]{Params: vars}
	p.ClusterRollout, p.Action = ro, act
	return p, act
}

func inStep(name string) context.Context {
	p := process.NewContext(process.ContextData{})
	if name != "" {
		p.PushData(model.ContextStepName, name)
	}
	return providertypes.WithRuntimeParams(context.Background(), providertypes.RuntimeParams{ProcessContext: p})
}

func TestItIsForAClusterRollout(t *testing.T) {
	roll, _ := params(RollVars{Timeout: "10m"}, nil)
	_, err := Roll(inStep("canary"), roll)
	require.EqualError(t, err, "vela/clusterrollout.#RollClusters works in a step of a ClusterRollout only")
	undo, _ := params(UndoVars{Timeout: "10m"}, nil)
	_, err = Undo(context.Background(), undo)
	require.EqualError(t, err, "vela/clusterrollout.#UndoRollout works in a step of a ClusterRollout only")
}

func TestWhatAStepAsksFor(t *testing.T) {
	a := &asked{}
	roll, _ := params(RollVars{MatchLabels: map[string]string{"tier": "canary"}, MaxClusters: 3, BatchSize: 2, Timeout: "5m"}, a)
	_, err := Roll(inStep("canary"), roll)
	require.NoError(t, err)
	require.Equal(t, asked{step: "canary", pick: oamprovidertypes.RolloutPick{MatchLabels: map[string]string{"tier": "canary"}, MaxClusters: 3, BatchSize: 2, Timeout: 5 * time.Minute}}, *a)
	_, err = Roll(inStep(""), roll)
	require.ErrorContains(t, err, "the step has no name")
	undo, _ := params(UndoVars{Timeout: "7m"}, a)
	_, err = Undo(context.Background(), undo)
	require.NoError(t, err)
	require.Equal(t, 7*time.Minute, a.timeout)
}

func TestWhatAStepMayNotAskFor(t *testing.T) {
	for want, vars := range map[string]RollVars{
		`timeout "soon" is not a duration`: {Timeout: "soon"},
		`timeout "0s" is not a duration`:   {Timeout: "0s"},
		"maxClusters and batchSize":        {Timeout: "1m", MaxClusters: -1},
		"batchSize are more than 0":        {Timeout: "1m", BatchSize: -1},
	} {
		a := &asked{}
		roll, act := params(vars, a)
		_, _ = Roll(inStep("canary"), roll)
		require.Empty(t, a.step)
		require.Equal(t, "Fail", act.Phase)
		require.Contains(t, act.Msg, want)
	}
}

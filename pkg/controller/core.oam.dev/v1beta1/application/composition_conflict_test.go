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

package application

import (
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
)

func TestCompositionConflictCondition(t *testing.T) {
	app := &v1beta1.Application{}
	c := composition.Conflict{Path: "repo", Cluster: "east", Holder: "local", Kind: "github-repository", At: "https://api/repos/acme/shop"}

	// Nothing ran: no condition.
	recordConflicts(app, nil)
	require.Empty(t, app.Status.Conditions)

	runs := &compositionRuns{results: map[string]*composition.Result{
		"repo\x00east":  {Conflicts: []composition.Conflict{c}},
		"repo\x00local": {Settled: true},
	}}
	recordConflicts(app, runs)
	cond := app.Status.GetCondition(ConditionCompositionConflict)
	require.Equal(t, corev1.ConditionTrue, cond.Status)
	require.Equal(t, "PlacementsDisagree", string(cond.Reason))
	require.Contains(t, cond.Message, "repo at east")
	require.Contains(t, cond.Message, "local, which recorded it first")
	require.Contains(t, cond.Message, "https://api/repos/acme/shop")

	// They agree again: the condition goes False.
	runs.results["repo\x00east"] = &composition.Result{Settled: true}
	recordConflicts(app, runs)
	require.Equal(t, corev1.ConditionFalse, app.Status.GetCondition(ConditionCompositionConflict).Status)
}

// A conflict is about objects outside the revision, so a new revision's
// workflow keeps the condition, and agreement then shows as False.
func TestCompositionConflictIsKeptOnRestart(t *testing.T) {
	require.True(t, keptOnRestart(condition.Condition{Type: ConditionCompositionConflict, Status: corev1.ConditionTrue}))
}

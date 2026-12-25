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

package clusterplane

import (
	"testing"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func raw(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

func step(name, kind, props string) wfTypesv1alpha1.WorkflowStep {
	return wfTypesv1alpha1.WorkflowStep{WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: name, Type: kind, Properties: raw(props)}}
}

func policy(name, kind, props string) v1beta1.AppPolicy {
	return v1beta1.AppPolicy{Name: name, Type: kind, Properties: raw(props)}
}

// What of a plane would have it go elsewhere is refused before it is published.
func TestPlacementRefused(t *testing.T) {
	flow := func(steps ...wfTypesv1alpha1.WorkflowStep) *v1beta1.Workflow { return &v1beta1.Workflow{Steps: steps} }
	grouped := step("all", "step-group", `{}`)
	grouped.SubSteps = []wfTypesv1alpha1.WorkflowStepBase{step("in", "apply-component", `{"component":"a","cluster":"b"}`).WorkflowStepBase}
	for want, spec := range map[string]v1beta1.ClusterPlaneSpec{
		"can't have a topology policy":    {Policies: []v1beta1.AppPolicy{policy("t", "topology", `{}`)}},
		"can't have a replication policy": {Policies: []v1beta1.AppPolicy{policy("r", "replication", `{}`)}},
		"has a name KubeVela uses":        {Policies: []v1beta1.AppPolicy{policy("cluster", "override", `{}`)}},
		"policy a is declared twice":      {Policies: []v1beta1.AppPolicy{policy("a", "override", `{}`), policy("a", "override", `{}`)}},
		"write the steps in the plane":    {Workflow: &v1beta1.Workflow{Ref: "x"}},
		"it has no steps":                 {Workflow: flow()},
		"step s: it can't name a cluster": {Workflow: flow(step("s", "apply-component", `{"component":"a","cluster":"b"}`))},
		"step in: it can't name a":        {Workflow: flow(grouped)},
	} {
		require.ErrorContains(t, PlacementProblem(spec), want)
	}
	require.NoError(t, PlacementProblem(v1beta1.ClusterPlaneSpec{Workflow: flow(step("d", "deploy", `{"policies":["a"]}`)), Policies: []v1beta1.AppPolicy{policy("a", "override", `{}`)}}))
}

// A plane with no workflow has a step for each component, and with an override one that heeds it.
func TestPlace(t *testing.T) {
	plane := v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "a"}, {Name: "b"}}}
	got, err := Place(plane, "infra", "eu-1")
	require.NoError(t, err)
	require.Len(t, got.Workflow.Steps, 2)
	require.JSONEq(t, `{"component":"b","cluster":"eu-1","namespace":"infra"}`, string(got.Workflow.Steps[1].Properties.Raw))
	require.EqualValues(t, "DAG", got.Workflow.Mode.Steps)
	require.Equal(t, []string{"removal-order", "cluster"}, []string{got.Policies[0].Name, got.Policies[1].Name})
	require.JSONEq(t, `{"clusters":["eu-1"],"namespace":"infra"}`, string(got.Policies[1].Properties.Raw))
	require.Nil(t, plane.Workflow, "what it is given stays as it was")

	plane.Policies = []v1beta1.AppPolicy{policy("big", "override", `{}`), policy("gc", "garbage-collect", `{}`)}
	got, err = Place(plane, "infra", "eu-1")
	require.NoError(t, err)
	require.Len(t, got.Policies, 3)
	require.Len(t, got.Workflow.Steps, 1)
	require.JSONEq(t, `{"policies":["big","cluster"]}`, string(got.Workflow.Steps[0].Properties.Raw))
}

// A form writes a step's defaults, so an empty cluster or namespace is the same as none.
func TestPlaceTakesEmptyAsUnset(t *testing.T) {
	plane := v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "a"}},
		Workflow: &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{step("s", "apply-component", `{"component":"a","cluster":"","namespace":""}`)}}}
	got, err := Place(plane, "infra", "eu-1")
	require.NoError(t, err)
	require.JSONEq(t, `{"component":"a","cluster":"eu-1","namespace":"infra"}`, string(got.Workflow.Steps[0].Properties.Raw))
}

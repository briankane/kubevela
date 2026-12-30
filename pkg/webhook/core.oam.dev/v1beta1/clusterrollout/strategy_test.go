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
// Package poolops runs the Operations that a ClusterPool has at a point in the life of a member, and says when that may
package clusterrollout

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// undoIf is a rollout's steps, whose undo has this if.
func undoIf(cond string) v1beta1.ClusterRolloutWorkflow {
	return v1beta1.ClusterRolloutWorkflow{Steps: []wfv1alpha1.WorkflowStep{
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "all", Type: v1beta1.RollClustersStepType}},
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "undo", Type: v1beta1.UndoRolloutStepType, If: cond}},
	}}
}

func strategy(cond string) *v1beta1.ClusterRolloutStrategy {
	return &v1beta1.ClusterRolloutStrategy{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "careful"}, Spec: v1beta1.ClusterRolloutStrategySpec{Workflow: undoIf(cond)}}
}

func TestARolloutWhoseUndoWouldBeSkippedIsRefused(t *testing.T) {
	create := func(change func(ro *v1beta1.ClusterRollout), stored ...string) admission.Response {
		c := hub(t)
		for _, cond := range stored {
			require.NoError(t, c.Create(context.Background(), strategy(cond)))
		}
		return Validator{Self: self(), Reader: c}.Handle(context.Background(), request(t, "ann", admissionv1.Create, "", nil, rollout(by("ann", "platform"), change)))
	}
	own := func(cond string) func(ro *v1beta1.ClusterRollout) {
		return func(ro *v1beta1.ClusterRollout) { w := undoIf(cond); ro.Spec.Workflow = &w }
	}
	named := func(ro *v1beta1.ClusterRollout) {
		ro.Spec.StrategyRef = &v1beta1.ClusterRolloutStrategyReference{Name: "careful"}
	}
	require.True(t, create(own("status.all.failed")).Allowed)
	resp := create(own("failure()"))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "spec.workflow.steps[1].if: Invalid value")
	require.Contains(t, resp.Result.Message, "write status.all.failed")

	require.True(t, create(named).Allowed, "the rollout waits for its strategy")
	require.True(t, create(named, "status.all.failed").Allowed)
	resp = create(named, "failure()")
	require.False(t, resp.Allowed, "a strategy stored before its ifs were checked")
	require.Contains(t, resp.Result.Message, "spec.strategyRef: Forbidden: ClusterRolloutStrategy careful: spec.workflow.steps[1].if: Invalid value")
}

func TestAStrategyWhoseUndoWouldBeSkippedIsRefused(t *testing.T) {
	send := func(op admissionv1.Operation, was, is *v1beta1.ClusterRolloutStrategy) admission.Response {
		raw := func(s *v1beta1.ClusterRolloutStrategy) runtime.RawExtension {
			out, err := json.Marshal(s)
			require.NoError(t, err)
			return runtime.RawExtension{Raw: out}
		}
		req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: op, Object: raw(is)}}
		if was != nil {
			req.OldObject = raw(was)
		}
		return StrategyValidator{}.Handle(context.Background(), req)
	}
	require.True(t, send(admissionv1.Create, nil, strategy("status.all.failed")).Allowed)
	resp := send(admissionv1.Create, nil, strategy("failure()"))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "spec.workflow.steps[1].if: Invalid value")
	require.False(t, send(admissionv1.Update, strategy("always"), strategy("failure()")).Allowed)
	require.True(t, send(admissionv1.Update, strategy("failure()"), strategy("always")).Allowed)

	labelled := strategy("failure()")
	labelled.Labels = map[string]string{"team": "platform"}
	require.True(t, send(admissionv1.Update, strategy("failure()"), labelled).Allowed, "one stored before the check can still be labelled or deleted")
}

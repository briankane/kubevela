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
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

func waiting() *v1beta1.SpokeClusterPlaneRun {
	step := func(name string) workflowv1alpha1.WorkflowStepStatus {
		return workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: name, Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}}
	}
	r := &v1beta1.SpokeClusterPlaneRun{Name: "eu-net", Version: "p1"}
	r.Status.Workflow = &common.WorkflowStatus{AppRevision: "p1", Suspend: true, Steps: []workflowv1alpha1.WorkflowStepStatus{step("approve"), step("again")}}
	return r
}

func TestAnswer(t *testing.T) {
	ctx := context.Background()
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	at := metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "u1"}
	for name, tc := range map[string]struct {
		asked v1beta1.ClusterPlaneRequest
		done  bool
		check func(t *testing.T, ws *common.WorkflowStatus)
	}{
		"resume one step": {v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneResume, Plane: "net", Step: "approve", By: "ann"}, true, func(t *testing.T, ws *common.WorkflowStatus) {
			require.False(t, ws.Suspend)
			require.Equal(t, workflowv1alpha1.WorkflowStepPhaseRunning, ws.Steps[0].Phase)
			require.Equal(t, workflowv1alpha1.WorkflowStepPhaseSuspending, ws.Steps[1].Phase)
		}},
		"resume all": {v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneResume, Plane: "net", By: "ann"}, true, func(t *testing.T, ws *common.WorkflowStatus) {
			require.Equal(t, workflowv1alpha1.WorkflowStepPhaseRunning, ws.Steps[1].Phase)
		}},
		"restart": {v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneRestart, Plane: "net", By: "ann"}, true, func(t *testing.T, ws *common.WorkflowStatus) {
			require.Nil(t, ws)
		}},
		"terminate": {v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneTerminate, Plane: "net", By: "ann"}, true, func(t *testing.T, ws *common.WorkflowStatus) {
			require.True(t, ws.Terminated)
			require.False(t, ws.Suspend)
			require.Equal(t, workflowv1alpha1.WorkflowStepPhaseFailed, ws.Steps[0].Phase)
		}},
		"what can't be done is only cleared": {v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneResume, Plane: "gone", By: "ann"}, false, func(t *testing.T, ws *common.WorkflowStatus) {
			require.True(t, ws.Suspend)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			old := make([]v1beta1.ClusterPlaneRequest, keptRequests)
			sc := &v1beta1.SpokeCluster{ObjectMeta: at, Status: v1beta1.SpokeClusterStatus{PlaneRequest: &tc.asked, PlaneRequests: old,
				Planes: []v1beta1.SpokeClusterPlane{{Name: "net", Run: waiting()}}}}
			conflicts := 0
			cli := fake.NewClientBuilder().WithScheme(s).WithObjects(sc).WithStatusSubresource(sc).WithInterceptorFuncs(interceptor.Funcs{
				SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
					if conflicts == 0 {
						// Somebody writes the cluster between Answer's read and its write.
						conflicts++
						other := &v1beta1.SpokeCluster{}
						require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(o), other))
						other.Status.DispatchedRevision = "std-v1"
						require.NoError(t, c.Status().Update(ctx, other))
					}
					return c.SubResource(sub).Patch(ctx, o, p, opts...)
				}}).Build()
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(sc), sc))
			require.NoError(t, Answer(ctx, cli, nil, sc))
			live := &v1beta1.SpokeCluster{}
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(sc), live))
			require.Equal(t, live.ResourceVersion, sc.ResourceVersion)
			require.Equal(t, "std-v1", live.Status.DispatchedRevision)
			require.Nil(t, live.Status.PlaneRequest)
			require.Nil(t, sc.Status.PlaneRequest)
			require.Len(t, live.Status.PlaneRequests, keptRequests)
			require.Equal(t, tc.done, live.Status.PlaneRequests[keptRequests-1].By == "ann")
			tc.check(t, live.Status.Planes[0].Run.Status.Workflow)
		})
	}
}

func TestAnswerSharedInfrastructure(t *testing.T) {
	ctx := context.Background()
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "vpc", UID: "u2"},
		Status: v1beta1.SharedInfrastructureStatus{Run: waiting(), PlaneRequest: &v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneResume, By: "ann"}}}
	cli := fake.NewClientBuilder().WithScheme(s).WithObjects(si).WithStatusSubresource(si).Build()
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(si), si))
	require.NoError(t, Answer(ctx, cli, nil, clusterrequires.Shared(si)))
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(si), si))
	require.Nil(t, si.Status.PlaneRequest)
	require.Len(t, si.Status.PlaneRequests, 1)
	require.False(t, si.Status.Run.Status.Workflow.Suspend)
}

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

package fleet

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

func TestActOnPlane(t *testing.T) {
	ctx := context.Background()
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	run := &v1beta1.SpokeClusterPlaneRun{Name: "r", Version: "p1"}
	run.Status.Workflow = &common.WorkflowStatus{AppRevision: "p1"}
	pending := &v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneResume, Step: "s", By: "ann", Time: &metav1.Time{Time: time.Unix(1, 0)}}
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu"}, Status: v1beta1.SpokeClusterStatus{
		PlaneRequest: pending, Planes: []v1beta1.SpokeClusterPlane{{Name: "net", Run: run}}}}
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "vpc"}, Status: v1beta1.SharedInfrastructureStatus{Run: run}}
	cli := fake.NewClientBuilder().WithScheme(s).WithObjects(sc, si).WithStatusSubresource(sc, si).Build()

	require.NoError(t, ActOnPlane(ctx, cli, sc, v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneTerminate, Plane: "net"}))
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(sc), sc))
	require.Equal(t, &v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneTerminate, Plane: "net"}, sc.Status.PlaneRequest, "nothing is left of what was asked before")

	require.NoError(t, ActOnPlane(ctx, cli, clusterrequires.Shared(si), v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneRestart, Plane: v1beta1.SharedInfrastructurePlane}))
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(si), si))
	require.Equal(t, &v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneRestart}, si.Status.PlaneRequest)

	require.ErrorIs(t, ActOnPlane(ctx, cli, sc, v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneResume, Plane: "net"}), clusterplane.ErrPlaneNotWaiting)
	require.ErrorIs(t, ActOnPlane(ctx, cli, sc, v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneRestart, Plane: "x"}), clusterplane.ErrNoSuchPlane)
}

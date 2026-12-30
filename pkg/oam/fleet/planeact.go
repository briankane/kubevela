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
	"encoding/json"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// CheckPlane is a clusterplane.RequestError where asked can't be done to a plane of sc as it was read.
func CheckPlane(sc *v1beta1.SpokeCluster, asked v1beta1.ClusterPlaneRequest) error {
	_, err := checkPlane(sc, asked)
	return err
}

func checkPlane(sc *v1beta1.SpokeCluster, asked v1beta1.ClusterPlaneRequest) (v1beta1.ClusterPlaneRequest, error) {
	if clusterrequires.IsShared(sc) && asked.Plane == v1beta1.SharedInfrastructurePlane {
		asked.Plane = ""
	}
	return asked, clusterplane.CheckRequest(sc, &asked)
}

// ActOnPlane asks for asked of a plane of sc, a cluster or shared infrastructure. What can't be done to sc as it was read is a
// clusterplane.RequestError. KubeVela writes who asked and when, and may not have done it yet.
func ActOnPlane(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, asked v1beta1.ClusterPlaneRequest) error {
	asked, err := checkPlane(sc, asked)
	if err != nil {
		return err
	}
	// Null takes out what is left of a request that KubeVela has not done yet.
	or := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	raw, err := json.Marshal(map[string]any{"status": map[string]any{"planeRequest": map[string]any{
		"action": asked.Action, "plane": or(asked.Plane), "step": or(asked.Step), "by": nil, "time": nil}}})
	if err != nil {
		return err
	}
	at := metav1.ObjectMeta{Namespace: sc.Namespace, Name: sc.Name}
	var to client.Object = &v1beta1.SpokeCluster{ObjectMeta: at}
	if clusterrequires.IsShared(sc) {
		to = &v1beta1.SharedInfrastructure{ObjectMeta: at}
	}
	return cli.Status().Patch(ctx, to, client.RawPatch(types.MergePatchType, raw))
}

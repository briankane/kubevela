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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
)

func TestPlacementsAreReported(t *testing.T) {
	af := &appfile.Appfile{
		Components: []common.ApplicationComponent{{Name: "website"}, {Name: "worker"}},
		Policies:   []v1beta1.AppPolicy{{Name: "prod"}, {Name: "dev"}},
	}
	on := func(component, topology string, least int, clusters ...string) common.ComponentPlacement {
		return common.ComponentPlacement{Component: component, Topology: topology, MinClusters: least, Clusters: clusters}
	}
	status := &common.AppStatus{}
	report := func(run ...recordedPlacement) corev1.ConditionStatus {
		h := &AppHandler{}
		for _, r := range run {
			h.placements.record(r.topologies, r.components, r.at)
		}
		h.reportPlacements(af, status)
		return status.GetCondition(enoughClustersCondition).Status
	}
	both := []string{"website", "worker"}

	require.Equal(t, corev1.ConditionUnknown, report(), "nothing is counted")
	require.Nil(t, status.Placements)

	require.Equal(t, corev1.ConditionFalse, report(
		recordedPlacement{[]string{"prod"}, both, []common.ComponentPlacement{on("website", "prod", 2, "a"), on("worker", "prod", 1, "a")}},
		recordedPlacement{[]string{"dev"}, both, []common.ComponentPlacement{on("website", "dev", 1, "d")}}))
	require.Equal(t, "website: 1 of 2 clusters", status.GetCondition(enoughClustersCondition).Message)
	require.Equal(t, []common.ComponentPlacement{on("website", "dev", 1, "d"), on("website", "prod", 2, "a"), on("worker", "prod", 1, "a")}, status.Placements)

	require.Equal(t, corev1.ConditionFalse, report(), "a reconcile with no deploy step keeps what is there")
	require.Len(t, status.Placements, 3)

	require.Equal(t, corev1.ConditionTrue, report(recordedPlacement{[]string{"prod"}, []string{"website"}, []common.ComponentPlacement{on("website", "prod", 2, "a", "b")}}))
	require.Len(t, status.Placements, 3, "worker was not in that step")

	report(recordedPlacement{[]string{"dev"}, both, nil})
	require.Len(t, status.Placements, 2, "dev counts nothing any more")

	af.Components = af.Components[:1]
	report()
	require.Equal(t, []common.ComponentPlacement{on("website", "prod", 2, "a", "b")}, status.Placements)
	af.Policies = nil
	report()
	require.Nil(t, status.Placements)
}

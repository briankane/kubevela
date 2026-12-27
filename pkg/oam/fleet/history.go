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
	"cmp"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// HistoryEntry is what one rollout did to a cluster.
type HistoryEntry struct {
	v1beta1.ClusterRolloutCluster `json:",inline"`
	Rollout                       HistoryRollout `json:"rollout"`
}

// HistoryRollout is a rollout in the history of a cluster.
type HistoryRollout struct {
	Name      string                      `json:"name"`
	Phase     v1beta1.ClusterRolloutPhase `json:"phase,omitempty"`
	StartTime *metav1.Time                `json:"startTime,omitempty"`
	// By is who started it.
	By string `json:"by,omitempty"`
}

// History is what the rollouts that are kept did to sc, the newest first. It is found in each by its UID, which no other of its
// name has.
func (f *Fleet) History(sc *v1beta1.SpokeCluster) []HistoryEntry {
	out := []HistoryEntry{}
	for _, ro := range f.Rollouts {
		if ro.Namespace != sc.Namespace {
			continue
		}
		i := slices.IndexFunc(ro.Status.Clusters, func(c v1beta1.ClusterRolloutCluster) bool { return c.UID == sc.UID })
		if i < 0 {
			continue
		}
		e := HistoryEntry{ClusterRolloutCluster: ro.Status.Clusters[i],
			Rollout: HistoryRollout{Name: ro.Name, Phase: ro.Status.Phase, StartTime: ro.Status.StartTime}}
		if e.Rollout.StartTime == nil {
			e.Rollout.StartTime = &ro.CreationTimestamp
		}
		if ro.Spec.Invoker != nil {
			e.Rollout.By = cmp.Or(ro.Spec.Invoker.Person, ro.Spec.Invoker.User)
		}
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b HistoryEntry) int {
		return cmp.Or(cmp.Or(b.MovedAt, b.Rollout.StartTime).Compare(cmp.Or(a.MovedAt, a.Rollout.StartTime).Time), strings.Compare(a.Rollout.Name, b.Rollout.Name))
	})
	return out
}

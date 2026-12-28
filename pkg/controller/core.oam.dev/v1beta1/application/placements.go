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
	"cmp"
	"slices"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
)

// enoughClustersCondition is False while a component goes to fewer clusters than its topology's minClusters. It holds nothing
// up, and the Application's health doesn't count it.
const enoughClustersCondition = "EnoughClusters"

// recordedPlacements are what the deploy steps of a reconcile recorded. Steps run in parallel.
type recordedPlacements struct {
	mu   sync.Mutex
	runs []recordedPlacement
}

type recordedPlacement struct {
	topologies, components []string
	at                     []common.ComponentPlacement
}

func (r *recordedPlacements) record(topologies, components []string, at []common.ComponentPlacement) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.runs = append(r.runs, recordedPlacement{topologies, components, at})
}

// reportPlacements brings status.placements up to what the deploy steps recorded, drops those of components and topologies
// that af no longer has, and sets enoughClustersCondition by them.
func (h *AppHandler) reportPlacements(af *appfile.Appfile, status *common.AppStatus) {
	h.placements.mu.Lock()
	defer h.placements.mu.Unlock()
	all := status.Placements
	for _, r := range h.placements.runs {
		all = slices.DeleteFunc(all, func(p common.ComponentPlacement) bool {
			return slices.Contains(r.topologies, p.Topology) && slices.Contains(r.components, p.Component)
		})
		all = append(all, r.at...)
	}
	all = slices.DeleteFunc(all, func(p common.ComponentPlacement) bool {
		return !slices.ContainsFunc(af.Components, func(c common.ApplicationComponent) bool { return c.Name == p.Component }) ||
			!slices.ContainsFunc(af.Policies, func(a v1beta1.AppPolicy) bool { return a.Name == p.Topology })
	})
	slices.SortFunc(all, func(a, b common.ComponentPlacement) int {
		return cmp.Or(cmp.Compare(a.Topology, b.Topology), cmp.Compare(a.Component, b.Component))
	})
	if len(all) == 0 {
		all = nil
	}
	status.Placements = all

	was := status.GetCondition(enoughClustersCondition)
	now := condition.Condition{Type: enoughClustersCondition, Status: corev1.ConditionTrue, Reason: "Enough", LastTransitionTime: metav1.NewTime(time.Now())}
	if few := pkgpolicy.BelowMinimum(all); few != "" {
		now.Status, now.Reason, now.Message = corev1.ConditionFalse, "BelowMinimum", few
	} else if was.Status != corev1.ConditionFalse {
		return
	}
	status.SetConditions(now)
}

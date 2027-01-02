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
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// enoughClustersCondition is False while a component goes to fewer clusters than its topology's minClusters. It holds nothing
// up, and the Application's health doesn't count it.
const enoughClustersCondition = "EnoughClusters"

// clustersSuitCondition is False while a component stays on a cluster that lost a label it asks for.
const clustersSuitCondition = "ClustersSuit"

// leavingRequeue is how soon a component's leaving a cluster is looked at again.
const leavingRequeue = 15 * time.Second

// recordedPlacements are what the deploy steps of a reconcile recorded. Steps run in parallel.
type recordedPlacements struct {
	mu   sync.Mutex
	runs []recordedPlacement
	came []common.TopologyPlaces
	// going is every place that they have each component go.
	going map[string][]common.ComponentPlace
}

type recordedPlacement struct {
	topologies, components []string
	at                     []common.ComponentPlacement
}

// applicationPlacements are where the topologies of h's Application have its components go.
type applicationPlacements struct{ h *AppHandler }

// PlacementsOf are where the hub has the components of app now, for finding out where app, as given, would have them go. What is
// recorded in them stays with the caller.
func PlacementsOf(ctx context.Context, cli client.Client, app *v1beta1.Application) (oamprovidertypes.Placements, error) {
	h := &AppHandler{Client: cli, app: &v1beta1.Application{}}
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(app), h.app); {
	case err == nil:
		if h.resourceKeeper, err = appkeeper.New(ctx, cli, h.app); err != nil {
			return nil, err
		}
	case client.IgnoreNotFound(err) != nil:
		return nil, err
	}
	h.app.SetAnnotations(app.GetAnnotations())
	return applicationPlacements{h}, nil
}

// Was implements policy.Before, with what this reconcile has recorded so far.
func (a applicationPlacements) Was() []common.ComponentPlacement {
	a.h.placements.mu.Lock()
	defer a.h.placements.mu.Unlock()
	return a.h.placements.over(a.h.app.Status.Placements)
}

// Runs implements policy.Before.
func (a applicationPlacements) Runs(component string) []string {
	if a.h.resourceKeeper == nil {
		return nil
	}
	var out []string
	for _, mr := range a.h.resourceKeeper.RecordedComponentResources(component) {
		if c := cmp.Or(mr.Cluster, multicluster.ClusterLocalName); !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	for _, e := range a.h.resourceKeeper.Compositions().List() {
		if c := normaliseCluster(e.Cluster); e.Path == component && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// MayLeave implements policy.Before.
func (a applicationPlacements) MayLeave(component, cluster string) bool {
	for _, m := range strings.Split(a.h.app.GetAnnotations()[oam.AnnotationMoveOff], ",") {
		if strings.TrimSpace(m) == component+"/"+cluster {
			return true
		}
	}
	return false
}

// Record implements types.Placements.
func (a applicationPlacements) Record(topologies, components []string, at []common.ComponentPlacement) {
	a.h.placements.record(topologies, components, at)
}

// Came implements types.Placements.
func (a applicationPlacements) Came(at []common.TopologyPlaces) {
	r := &a.h.placements
	r.mu.Lock()
	defer r.mu.Unlock()
	r.came = append(r.came, at...)
}

// Going implements types.Placements.
func (a applicationPlacements) Going(at map[string][]v1alpha1.PlacementDecision) {
	r := &a.h.placements
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.going == nil {
		r.going = map[string][]common.ComponentPlace{}
	}
	for name, places := range at {
		for _, p := range places {
			r.going[name] = append(r.going[name], common.ComponentPlace{Cluster: normaliseCluster(p.Cluster), Namespace: p.Namespace})
		}
	}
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
	all := h.placements.over(status.Placements)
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
	status.Topologies = h.placements.topologies(status.Topologies, af.Policies)

	setUnless(status, enoughClustersCondition, "Enough", "BelowMinimum", pkgpolicy.BelowMinimum(all))
	setUnless(status, clustersSuitCondition, "Suit", "LabelsGone", pkgpolicy.Staying(all))
}

// topologies are was with where those came to that this reconcile deployed by, for as long as they are among policies. The
// caller holds the lock.
func (r *recordedPlacements) topologies(was []common.TopologyPlaces, policies []v1beta1.AppPolicy) []common.TopologyPlaces {
	by := map[string]common.TopologyPlaces{}
	for _, t := range slices.Concat(was, r.came) {
		by[t.Name] = t
	}
	var out []common.TopologyPlaces
	for _, name := range slices.Sorted(maps.Keys(by)) {
		if slices.ContainsFunc(policies, func(p v1beta1.AppPolicy) bool { return p.Name == name && p.Type == v1alpha1.TopologyPolicyType }) {
			out = append(out, by[name])
		}
	}
	return out
}

// setUnless has the condition typ False while wrong says something. Until it first does, there is no such condition.
func setUnless(status *common.AppStatus, typ condition.ConditionType, right, reason, wrong string) {
	now := condition.Condition{Type: typ, Status: corev1.ConditionTrue, Reason: condition.ConditionReason(right), LastTransitionTime: metav1.NewTime(time.Now())}
	if wrong != "" {
		now.Status, now.Reason, now.Message = corev1.ConditionFalse, condition.ConditionReason(reason), wrong
	} else if status.GetCondition(typ).Status != corev1.ConditionFalse {
		return
	}
	status.SetConditions(now)
}

// over is was with the runs of this reconcile in place of what they are about. What a component left is kept as Leaving. The
// caller holds the lock.
func (r *recordedPlacements) over(was []common.ComponentPlacement) []common.ComponentPlacement {
	all := slices.Clone(was)
	for _, run := range r.runs {
		var before []common.ComponentPlacement
		all = slices.DeleteFunc(all, func(p common.ComponentPlacement) bool {
			about := slices.Contains(run.topologies, p.Topology) && slices.Contains(run.components, p.Component)
			if about {
				before = append(before, p)
			}
			return about
		})
		for _, p := range run.at {
			for _, b := range before {
				if b.Topology == p.Topology && b.Component == p.Component {
					p.Leaving = left(slices.Concat(b.Clusters, b.Leaving, p.Leaving), p.Clusters)
					p.LeavingSince = sinceOf(b.LeavingSince, p.Leaving)
					p.WithoutData = both(b.WithoutData, p.Clusters)
				}
			}
			all = append(all, p)
		}
	}
	return all
}

// left are those of was that are not among now, each once, or nil.
func left(was, now []string) []string {
	var out []string
	for _, c := range was {
		if !slices.Contains(now, c) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return out
}

// sinceOf are those of since that are about leaving, or nil.
func sinceOf(since map[string]metav1.Time, leaving []string) map[string]metav1.Time {
	var out map[string]metav1.Time
	for _, c := range leaving {
		if at, ok := since[c]; ok {
			if out == nil {
				out = map[string]metav1.Time{}
			}
			out[c] = at
		}
	}
	return out
}

// settled is how long after the workflow a component's volume claims are taken to be there.
const settled = time.Minute

// lookForData brings up to date on which clusters a component that may start elsewhere has no data beside it. One that can't be
// asked is left as it was. again is when to look, if it is too soon now.
func (h *AppHandler) lookForData(ctx context.Context, af *appfile.Appfile, status *common.AppStatus) (again time.Duration) {
	if status.Workflow == nil || !status.Workflow.Finished {
		return 0
	}
	tooSoon := settled - time.Since(status.Workflow.EndTime.Time)
	ctx = request.WithUser(ctx, nil)
	var members planeneeds.Clusters
	for i := range status.Placements {
		p := &status.Placements[i]
		at := slices.IndexFunc(af.Policies, func(t v1beta1.AppPolicy) bool { return t.Name == p.Topology })
		if at < 0 || !pkgpolicy.MayStartElsewhere(af.Policies[at], p.Component) {
			p.WithoutData = nil
			continue
		}
		if tooSoon > 0 {
			again = tooSoon
			continue
		}
		if members == nil {
			var err error
			if members, err = planeneeds.Load(ctx, h.Client); err != nil {
				return 0
			}
		}
		var without []string
		for _, c := range p.Clusters {
			if members[c] == nil {
				continue
			}
			namespaces := []string{h.app.Namespace}
			for _, s := range status.Services {
				if s.Name == p.Component && normaliseCluster(s.Cluster) == c && s.Namespace != "" {
					namespaces = append(namespaces, s.Namespace)
				}
			}
			none := slices.Contains(p.WithoutData, c)
			if members[c].Status.UnansweredSince == nil {
				if data := clusterdata.On(ctx, h.Client, c, namespaces...); data == nil || data.Err == nil {
					none = data == nil
				}
			}
			if none {
				without = append(without, c)
			}
		}
		p.WithoutData = without
	}
	return again
}

// both are those of a that b has too.
func both(a, b []string) []string {
	var out []string
	for _, c := range a {
		if slices.Contains(b, c) {
			out = append(out, c)
		}
	}
	return out
}

// leaveClusters removes what components still have on clusters they left, now that they are up where they went, but for what is
// to wait (frees), and says whether any of it is still there. It is for after the garbage collection, which says what waits.
func (h *AppHandler) leaveClusters(ctx context.Context, af *appfile.Appfile, status *common.AppStatus) (still bool, err error) {
	if !slices.ContainsFunc(status.Placements, func(p common.ComponentPlacement) bool { return len(p.Leaving) > 0 }) {
		return false, nil
	}
	members, err := planeneeds.Load(ctx, h.Client)
	if err != nil && !meta.IsNoMatchError(err) {
		return true, err
	}
	for i := range status.Placements {
		p := &status.Placements[i]
		if len(p.Leaving) == 0 {
			continue
		}
		stays, err := h.placedOtherwise(ctx, af, status, p)
		if err != nil {
			return true, err
		}
		var leaving []string
		for _, c := range p.Leaving {
			if stays[c] {
				continue
			}
			// What is on a cluster that doesn't answer goes once it does.
			if sc := members[c]; sc != nil && sc.Status.UnansweredSince != nil {
				leaving = append(leaving, c)
				continue
			}
			// A step that names clusters itself may have put it there in this run.
			if slices.ContainsFunc(h.services, func(s common.ApplicationComponentStatus) bool {
				return s.Name == p.Component && cmp.Or(s.Cluster, multicluster.ClusterLocalName) == c
			}) {
				leaving = append(leaving, c)
				continue
			}
			if _, ok := p.LeavingSince[c]; !ok {
				if p.LeavingSince == nil {
					p.LeavingSince = map[string]metav1.Time{}
				}
				p.LeavingSince[c] = metav1.Now().Rfc3339Copy()
			}
			gone, err := h.leave(ctx, p.Component, c)
			if err != nil {
				return true, fmt.Errorf("removing component %s from cluster %s: %w", p.Component, c, err)
			}
			if !gone {
				leaving, still = append(leaving, c), true
			}
		}
		p.Leaving, p.LeavingSince = leaving, sinceOf(p.LeavingSince, leaving)
	}
	return still, nil
}

// placedOtherwise are the clusters that a topology other than p's has p's component go to. One that recorded nothing of it has
// it go wherever it comes to.
func (h *AppHandler) placedOtherwise(ctx context.Context, af *appfile.Appfile, status *common.AppStatus, p *common.ComponentPlacement) (map[string]bool, error) {
	on := map[string]bool{}
	for _, t := range af.Policies {
		if t.Type != v1alpha1.TopologyPolicyType || t.Name == p.Topology {
			continue
		}
		i := slices.IndexFunc(status.Placements, func(o common.ComponentPlacement) bool { return o.Component == p.Component && o.Topology == t.Name })
		if i >= 0 {
			for _, c := range status.Placements[i].Clusters {
				on[c] = true
			}
			continue
		}
		at, err := pkgpolicy.GetPlacementsFromTopologyPolicies(ctx, h.Client, h.app.Namespace, []v1beta1.AppPolicy{t}, true)
		if err != nil {
			return nil, err
		}
		for _, d := range at {
			on[d.Cluster] = true
		}
	}
	return on, nil
}

// leave removes what component has on cluster, and says when that is gone, or can't be reached any more as the cluster is.
func (h *AppHandler) leave(ctx context.Context, component, cluster string) (bool, error) {
	if _, err := multicluster.GetVirtualCluster(ctx, h.Client, cluster); err != nil {
		if multicluster.IsClusterNotExists(err) {
			return h.abandonComposition(ctx, component, cluster)
		}
		return false, err
	}
	gone, err := h.leaveComposition(ctx, component, cluster)
	if err != nil {
		return false, err
	}
	var remove []*unstructured.Unstructured
	for _, mr := range h.resourceKeeper.RecordedComponentResources(component) {
		if cmp.Or(mr.Cluster, multicluster.ClusterLocalName) != cluster || mr.SkipGC {
			continue
		}
		live := mr.ToUnstructured()
		err := h.Client.Get(pkgmulticluster.WithCluster(ctx, mr.Cluster), client.ObjectKeyFromObject(live), live)
		if kerrors.IsNotFound(err) {
			continue
		}
		if err != nil {
			return false, err
		}
		gone = false
		if live.GetDeletionTimestamp() == nil && h.frees != nil && h.frees(mr) {
			remove = append(remove, mr.ToUnstructured())
		}
	}
	if len(remove) == 0 {
		return gone, nil
	}
	return false, h.resourceKeeper.Delete(ctx, remove)
}

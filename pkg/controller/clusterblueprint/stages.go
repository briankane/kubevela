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

package clusterblueprint

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const (
	unreached = "waiting for the cluster to be connected"
	// lostAfter is how long a cluster that is being taken down has been out of reach before nothing more is asked of it.
	lostAfter = 5 * time.Minute
)

func connected(sc *v1beta1.SpokeCluster) bool {
	return sc.Status.Connection == v1beta1.ConnectionStateConnected
}

// reached is whether anything can be done about the planes of a stage: those on the hub can always be seen to.
func reached(sc *v1beta1.SpokeCluster, stage v1beta1.ClusterPlaneStage) bool {
	return connected(sc) || stage == v1beta1.ClusterPlaneProvision || clusterrequires.IsShared(sc)
}

// lost is whether sc has been out of reach for so long that it is not worth waiting for.
func lost(sc *v1beta1.SpokeCluster) bool {
	c := meta.FindStatusCondition(sc.Status.Conditions, v1beta1.SpokeClusterConditionConnected)
	return !connected(sc) && (c == nil || (c.Status != metav1.ConditionTrue && time.Since(c.LastTransitionTime.Time) > lostAfter))
}

func stageOf(sc *v1beta1.SpokeCluster, plane string) v1beta1.ClusterPlaneStage {
	return planeStatus(sc.Status.Planes, plane).Stage
}

// rank puts the planes on a cluster before those that make it.
func rank(stage v1beta1.ClusterPlaneStage) int {
	if stage == v1beta1.ClusterPlaneProvision {
		return 1
	}
	return 0
}

// everSent is whether anything was ever sent to the cluster itself.
func everSent(sc *v1beta1.SpokeCluster) bool {
	return slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool {
		return p.Stage != v1beta1.ClusterPlaneProvision && p.Run != nil
	})
}

// unmade is the first of the planes that make the cluster that is not healthy, or "".
func unmade(all []v1beta1.SpokeClusterPlane) string {
	for _, p := range all {
		if p.Stage == v1beta1.ClusterPlaneProvision && p.Phase != v1beta1.SpokePlaneHealthy {
			return p.Name
		}
	}
	return ""
}

type finder func(p v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error)

// provisions is whether p makes the cluster. One that is not published is taken not to: it fails by itself.
func (f finder) provisions(p v1beta1.ClusterBlueprintPlane) bool {
	rev, err := f(p)
	return err == nil && rev.Spec.Plane.StageOf() == v1beta1.ClusterPlaneProvision
}

// inStages puts the planes that make a cluster before those that go on it. None of the first depends on any of the second.
func inStages(planes []v1beta1.ClusterBlueprintPlane, find finder) []v1beta1.ClusterBlueprintPlane {
	var first, then []v1beta1.ClusterBlueprintPlane
	for _, p := range planes {
		if find.provisions(p) {
			first = append(first, p)
		} else {
			then = append(then, p)
		}
	}
	return append(first, then...)
}

// misfit says why planes, those of revision, are not for a cluster such as sc.
func misfit(sc *v1beta1.SpokeCluster, revision string, planes []v1beta1.ClusterBlueprintPlane, find finder) string {
	for _, p := range planes {
		if _, err := find(p); err != nil {
			return ""
		}
	}
	return clusterplane.Misfit(sc.Spec.Mode, revision, slices.ContainsFunc(planes, find.provisions))
}

// stageProblem says so where p was published for another stage before.
func (p published) stageProblem(plane *v1beta1.ClusterPlane) error {
	for version := range p.planeVersions(plane.Namespace, plane.Name) {
		rev, err := p.plane(plane.Namespace, v1beta1.BlueprintReference{Name: plane.Name, Revision: tenancy.RevisionName(plane.Name, version)})
		if err == nil && rev.Spec.Plane.StageOf() != plane.Spec.StageOf() {
			return fmt.Errorf("stage is %s, and version %s was published with %s: make another ClusterPlane for the other stage", plane.Spec.StageOf(), version, rev.Spec.Plane.StageOf())
		}
	}
	return nil
}

// stagesProblem says which plane that makes the cluster would wait for one that needs it.
func (p published) stagesProblem(namespace string, spec v1beta1.ClusterBlueprintSpec) error {
	find := finder(func(at v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error) {
		return p.plane(namespace, at.Ref)
	})
	for _, plane := range spec.Planes {
		if !find.provisions(plane) {
			continue
		}
		for _, d := range plane.DependsOn {
			i := slices.IndexFunc(spec.Planes, func(o v1beta1.ClusterBlueprintPlane) bool { return o.Name == d })
			if i >= 0 && !find.provisions(spec.Planes[i]) {
				return fmt.Errorf("plane %s makes the cluster, so it can't depend on %s, which goes on it", plane.Name, d)
			}
		}
	}
	return nil
}

// occupied says which Applications are still on sc, or "".
func (r *Reconciler) occupied(ctx context.Context, sc *v1beta1.SpokeCluster) (string, error) {
	if clusterrequires.MayBreak(sc) {
		return "", nil
	}
	apps, err := planeneeds.On(ctx, r.uncached(), sc)
	if err != nil || len(apps) == 0 {
		return "", err
	}
	names := make([]string, len(apps))
	for i, a := range apps {
		names[i] = a.String()
	}
	return fmt.Sprintf("Applications are still on it: %s: the annotation %s: \"true\" overrides this",
		strings.Join(names, ", "), v1beta1.AnnotationBreakRequirements), nil
}

// holdsData says what would be lost with the cluster of sc, or "". Once that is on its way there is no going back.
func (r *Reconciler) holdsData(ctx context.Context, sc *v1beta1.SpokeCluster) string {
	if clusterdata.NeverReached(sc) || slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool {
		return p.Stage == v1beta1.ClusterPlaneProvision && p.Phase == v1beta1.SpokePlaneRemoving
	}) {
		return ""
	}
	data := clusterdata.Kept(ctx, r.Client, []*v1beta1.SpokeCluster{sc})
	if len(data) == 0 {
		return ""
	}
	return fmt.Sprintf("data would be lost: %s: the annotation %s: \"true\" overrides this", data[0].What(), v1beta1.AnnotationDeleteData)
}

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

package clusterrollout

import (
	"fmt"
	"slices"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/controller/clusterblueprint"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
)

// unmet says what sc requires of others, or shares, to be sent revision, and does not have yet. Where it has all of it, values
// are what it reads of those it requires.
func (f *fleet) unmet(sc *v1beta1.SpokeCluster, revision string) (why string, values map[string]any, err error) {
	rev, ok := f.revisions[revision]
	if !ok {
		rev = &v1beta1.ClusterBlueprintRevision{}
		if err := f.APIReader.Get(f.ctx, client.ObjectKey{Namespace: f.ro.Namespace, Name: revision}, rev); client.IgnoreNotFound(err) != nil {
			return "", nil, err
		}
		if f.revisions == nil {
			f.revisions = map[string]*v1beta1.ClusterBlueprintRevision{}
		}
		f.revisions[revision] = rev
	}
	if why, err := clusterblueprint.MissingShared(sc.Spec, rev); err != nil || why != "" {
		return why, nil, err
	}
	if why := clusterrequires.Unready(f.all.Uses(sc.Spec.Shared, sc.Status.Shared), false); why != "" {
		return why, nil, nil
	}
	entries, err := f.all.Resolve(sc, revision, rev.Spec.Blueprint.Requires, nil)
	return clusterrequires.Unmet(entries), clusterrequires.Values(entries), err
}

// breaks says who requires sc to stay where it is rather than go to revision. Where ro is to break that, it is put on record
// instead.
func (f *fleet) breaks(sc *v1beta1.SpokeCluster, revision string) (string, error) {
	broken := f.all.Broken(sc, f.ro.Spec.TargetBlueprint.Name, revision)
	apps, err := planeneeds.TakenAway(f.ctx, f.APIReader, sc, revision)
	if err != nil {
		return "", err
	}
	if !f.ro.Spec.BreakRequirements {
		if who := clusterrequires.Says(broken); who != "" {
			apps = append([]string{who}, apps...)
		}
		return strings.Join(apps, ", "), nil
	}
	note := func(was v1beta1.ClusterRolloutBrokenRequirement) {
		was.Cluster, was.Revision = sc.Name, revision
		if !slices.Contains(f.ro.Status.BrokenRequirements, was) {
			f.ro.Status.BrokenRequirements = append(f.ro.Status.BrokenRequirements, was)
		}
	}
	for _, b := range broken {
		note(v1beta1.ClusterRolloutBrokenRequirement{RequiredBy: b.By, Name: b.Name, Version: b.Version})
	}
	for _, a := range apps {
		note(v1beta1.ClusterRolloutBrokenRequirement{RequiredBy: a})
	}
	return "", nil
}

// hold has c wait where it is, for as long as it could take to get healthy.
func (w *wave) hold(c *v1beta1.ClusterRolloutCluster, why string) {
	if c.HeldSince == nil {
		c.HeldSince = ptr.To(metav1.Now())
	}
	if time.Since(c.HeldSince.Time) > w.Timeout {
		w.bad(c, fmt.Sprintf("timed out after %s: %s", w.Timeout, why))
		return
	}
	c.Status, c.Message = v1beta1.RolloutClusterWaiting, why
	w.waiting = append(w.waiting, c.Name+": "+why)
}

// holdsBack is what keeps a cluster that was moved to revision from being sent it, or "".
func holdsBack(sc *v1beta1.SpokeCluster, revision string) string {
	if why := clusterrequires.Unready(sc.Status.Shared, sc.Status.DispatchedRevision == revision); why != "" {
		return why
	}
	return clusterrequires.Unmet(slices.DeleteFunc(slices.Clone(sc.Status.Requirements), func(e v1beta1.SpokeClusterRequirement) bool { return e.Revision != revision }))
}

// refusal is what claim says where the clusters in broken cannot go, each with who needs it where it is.
func refusal(broken []string, revision string) string {
	return fmt.Sprintf("updating to %s breaks what requires the current version: %s. Set spec.breakRequirements to override", revision, strings.Join(broken, "; "))
}

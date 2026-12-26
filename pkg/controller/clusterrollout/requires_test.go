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
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// need has a revision of standard require a cluster on data ^1.0.
func (w *world) need(revision string) {
	w.Helper()
	rev := &v1beta1.ClusterBlueprintRevision{}
	require.NoError(w, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: revision}, rev))
	rev.Spec.Blueprint.Requires = []v1beta1.ClusterBlueprintRequirement{{Name: "db", Blueprint: "data", Version: "^1.0"}}
	require.NoError(w, w.Update(context.Background(), rev))
}

// relies has the cluster other rely on provider being on standard at a version in what.
func (w *world) relies(provider, what string) {
	w.Helper()
	w.change("other", func(sc *v1beta1.SpokeCluster) {
		sc.Status.Requirements = []v1beta1.SpokeClusterRequirement{{Name: "base", Revision: sc.Status.DispatchedRevision, Blueprint: "standard", Version: what, Use: v1beta1.RequireOne, Met: true,
			Clusters: []v1beta1.SpokeRequiredCluster{{Name: provider}}}}
	})
}

func (w *world) heldFor(ro *v1beta1.ClusterRollout, ago time.Duration) {
	w.Helper()
	for i := range ro.Status.Clusters {
		if at := ro.Status.Clusters[i].HeldSince; at != nil {
			ro.Status.Clusters[i].HeldSince = &metav1.Time{Time: at.Add(-ago)}
		}
	}
	require.NoError(w, w.Status().Update(context.Background(), ro))
}

func TestAClusterWaitsForWhatItRequires(t *testing.T) {
	w := newWorld(t)
	w.need("standard-v2.0.0")
	ro := w.begin("r", twoWaves)
	w.pass(ro, 3)
	require.Equal(t, "1 1 1", w.on())
	require.Equal(t, v1beta1.RolloutProgressing, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "c1: it requires db: nothing follows data")
	require.Equal(t, "c1=Waiting p1=Waiting p2=Waiting", stand(ro))
	require.NotNil(t, ro.Status.Clusters[0].HeldSince)
	require.Nil(t, ro.Status.Clusters[0].MovedAt)
	w.heldFor(ro, 9*time.Minute)
	w.join("db", "", "data", "data-v1.4.0")
	w.pass(ro, 1)
	require.Equal(t, "1 1 1", w.on(), "not healthy yet")
	w.pass(ro, 1)
	require.Equal(t, "2 1 1", w.on())
	require.Nil(t, ro.Status.Clusters[0].HeldSince)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)

	w = newWorld(t)
	w.need("standard-v2.0.0")
	ro = w.begin("r", twoWaves)
	w.pass(ro, 2)
	w.heldFor(ro, time.Hour)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "c1: timed out after 10m0s: it requires db: nothing follows data")
	require.Equal(t, "1 1 1", w.on())
}

func TestAClusterWaitsForWhatItShares(t *testing.T) {
	w := newWorld(t)
	rev := &v1beta1.ClusterBlueprintRevision{}
	require.NoError(t, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "standard-v2.0.0"}, rev))
	rev.Spec.Blueprint.Planes = []v1beta1.ClusterBlueprintPlane{{Name: "app", Properties: &runtime.RawExtension{Raw: []byte(`{"vpc":"$(context.shared.network.id)"}`)}}}
	require.NoError(t, w.Update(context.Background(), rev))
	ro := w.begin("r", twoWaves)
	w.pass(ro, 2)
	require.Equal(t, "1 1 1", w.on())
	require.Contains(t, ro.Status.Message, "c1: standard-v2.0.0: $(context.shared.network) is read, and spec.shared does not have network")
	for _, name := range []string{"c1", "p1", "p2"} {
		sc := w.get(name)
		sc.Spec.Shared = map[string]v1beta1.SharedInfrastructureReference{"network": {Name: "vpc"}}
		require.NoError(t, w.Update(context.Background(), sc))
	}
	w.pass(ro, 2)
	require.Contains(t, ro.Status.Message, "c1: shared.network: there is no SharedInfrastructure vpc")
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "vpc"}}
	require.NoError(t, w.Create(context.Background(), si))
	si.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
	require.NoError(t, w.Status().Update(context.Background(), si))
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())
}

func TestAHeldClusterTakesAPlaceInItsBatch(t *testing.T) {
	w := newWorld(t)
	w.need("standard-v2.0.0")
	ro := w.begin("r", `- {name: all, type: roll-clusters, properties: {batchSize: 2}}`)
	w.look(ro, 1)
	require.Contains(t, ro.Status.Message, "1 not updated yet; c1: it requires db")
	require.NotContains(t, ro.Status.Message, "p2:")
}

// What a moved cluster says of what holds it back is what the rollout says.
func TestWhatHoldsAMovedClusterBack(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", "")
	w.look(ro, 1)
	w.change("c1", func(sc *v1beta1.SpokeCluster) {
		sc.Status.Requirements = []v1beta1.SpokeClusterRequirement{{Name: "db", Revision: "standard-v2.0.0", Message: "db1 is not connected"}}
	})
	w.look(ro, 1)
	require.Contains(t, ro.Status.Message, "c1: waiting to receive standard-v2.0.0: it requires db: db1 is not connected")
}

func TestARolloutThatBreaksWhatOthersRequire(t *testing.T) {
	w := newWorld(t)
	w.relies("p1", "^1.0")
	ro := w.begin("r", twoWaves)
	w.look(ro, 1)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Equal(t, "updating to standard-v2.0.0 breaks clusters that require the current version: p1, as other requires standard ^1.0. Set spec.breakRequirements to override", ro.Status.Message)
	require.Equal(t, "1 1 1", w.on())
	require.Nil(t, w.get("c1").Status.Rollout)

	ro = w.begin("all-the-same", twoWaves, func(ro *v1beta1.ClusterRollout) { ro.Spec.BreakRequirements = true })
	w.look(ro, 1)
	require.True(t, w.get("p1").Status.Rollout.BreakRequirements)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())
	require.Equal(t, []v1beta1.ClusterRolloutBrokenRequirement{{Cluster: "p1", Revision: "standard-v2.0.0", RequiredBy: "other", Name: "base", Version: "^1.0"}}, ro.Status.BrokenRequirements)

	w = newWorld(t)
	w.relies("p1", "*")
	ro = w.begin("in-range", twoWaves)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
}

// Somebody may come to rely on a cluster once the rollout has it.
func TestAClusterThatIsRequiredMeanwhileIsNotMoved(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 1)
	w.relies("p1", "^1.0")
	w.obey()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Contains(t, ro.Status.Message, "p1: other clusters require its current version: other requires standard ^1.0")
	require.Equal(t, "1 1 1", w.on())
}

func TestAnUndoThatBreaksWhatOthersRequire(t *testing.T) {
	for name, tc := range map[string]struct {
		breaks bool
		on     string
		phase  v1beta1.ClusterRolloutPhase
	}{"left": {on: "2 1 1", phase: v1beta1.RolloutFailed}, "broken": {breaks: true, on: "1 1 1", phase: v1beta1.RolloutRolledBack}} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.broken["p1"] = true
			ro := w.begin("r", twoWaves, func(ro *v1beta1.ClusterRollout) { ro.Spec.BreakRequirements = tc.breaks })
			w.pass(ro, 3)
			require.Equal(t, "2 2 2", w.on())
			w.relies("c1", "^2.0")
			w.late()
			w.until(ro)
			require.Equal(t, tc.on, w.on())
			require.Equal(t, tc.phase, ro.Status.Phase, ro.Status.Message)
			if !tc.breaks {
				require.Contains(t, says(ro, "undo"), "c1: not rolled back: other requires standard ^2.0")
				return
			}
			require.Equal(t, "standard-v1.0.0", ro.Status.BrokenRequirements[0].Revision)
		})
	}
}

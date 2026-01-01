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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// handmade is a step of the smaller functions, which writes down what they returned once it is done.
const handmade = `
import (
	"strings"
	"vela/fleet"
	"vela/kube"
)

template: {}
now: fleet.#CurrentRollout & {$params: {}}
pick: fleet.#SelectClusters & {$params: maxClusters: 2}
move: fleet.#MoveClusters & {$params: clusters: pick.$returns.names}
wait: fleet.#WaitClusters & {$params: {clusters: move.$returns.names, timeout: "10m"}}
note: kube.#Apply & {$params: value: {
	apiVersion: "v1", kind: "ConfigMap", metadata: {name: context.stepName, namespace: context.namespace}
	data: {to: now.$returns.revision, of: "\(len(now.$returns.clusters))", moved: strings.Join(wait.$returns.names, " "), first: wait.$returns.clusters[0].status}
}}
parameter: {}
`

func TestAStepOfTheSmallerFunctions(t *testing.T) {
	w := newWorld(t)
	for _, o := range installed("vela-system", "handmade", handmade) {
		require.NoError(t, w.Create(context.Background(), o))
	}
	ro := w.begin("r", `
- {name: some, type: handmade}
- {name: rest, type: roll-clusters}`)
	noted := func() (*corev1.ConfigMap, error) {
		cm := &corev1.ConfigMap{}
		return cm, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "some"}, cm)
	}
	w.look(ro, 2)
	require.Equal(t, "2 2 1", w.on())
	require.Contains(t, says(ro, "some"), "0 on standard-v2.0.0; c1: waiting to receive standard-v2.0.0")
	_, err := noted()
	require.Error(t, err, "what comes after a wait does not run before it is over")
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())
	cm, err := noted()
	require.NoError(t, err)
	require.Equal(t, map[string]string{"to": "standard-v2.0.0", "of": "3", "moved": "c1 p1", "first": "Moved"}, cm.Data)
	require.Equal(t, "some", ro.Status.Clusters[1].Step)
}

func TestOnlyThePlatformsStepsMoveClusters(t *testing.T) {
	w := newWorld(t)
	for _, o := range installed("infra", "handmade", handmade) {
		require.NoError(t, w.Create(context.Background(), o))
	}
	ro := w.begin("r", "- {name: some, type: handmade}")
	w.look(ro, 2)
	require.Equal(t, "1 1 1", w.on())
	require.Contains(t, says(ro, "some"), "only definitions installed in vela-system may")
}

// started is a rollout that has its clusters, and moved none.
func started(w *world) (*fleet, *v1beta1.ClusterRollout) {
	w.Helper()
	ro := w.begin("r", "")
	w.r.Client, w.r.APIReader, w.r.StepClient = w.Client, w.Client, w.Client
	ro.Status.TargetRevision = "standard-v2.0.0"
	f := &fleet{Reconciler: w.r, ctx: context.Background(), ro: ro}
	waits, refused, err := f.claim("standard-v2.0.0")
	require.NoError(w, err)
	require.Empty(w, waits+refused)
	return f, ro
}

func names(got answered) []string {
	var out []string
	for _, c := range got.Clusters {
		out = append(out, c.Name)
	}
	return out
}

func TestSelecting(t *testing.T) {
	w := newWorld(t)
	f, ro := started(w)
	two := oamprovidertypes.RolloutPick{MaxClusters: 2}
	for range 2 {
		got, err := f.Select("a", two)
		require.NoError(t, err)
		require.Equal(t, outcome{Message: "2 clusters selected"}, got.Outcome)
		require.Equal(t, []string{"c1", "p1"}, names(got), "a step keeps what it took")
	}
	got, err := f.Select("b", two)
	require.NoError(t, err)
	require.Equal(t, []string{"p2"}, names(got))
	require.Equal(t, "1 1 1", w.on(), "none is moved")
	require.Equal(t, "b", ro.Status.Clusters[2].Step)
	got.Clusters[0].Step, f.Current().Status.Clusters[2].Step = "x", "x"
	require.Equal(t, "b", ro.Status.Clusters[2].Step, "what a step has is a copy")
}

func TestMoving(t *testing.T) {
	w := newWorld(t)
	f, ro := started(w)
	got, err := f.Move("a", []string{"p1", "other"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, failed("not in this rollout: other"), got.Outcome)
	require.Equal(t, "1 1 1", w.on())
	got, err = f.Move("a", nil, time.Minute)
	require.NoError(t, err)
	require.Empty(t, got.Clusters, "no names is no cluster")
	got, err = f.Move("a", []string{"p1"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, outcome{Message: "1 updated to standard-v2.0.0"}, got.Outcome, "it does not wait")
	require.Equal(t, []string{"a", "Moving"}, []string{ro.Status.Clusters[1].Step, string(got.Clusters[0].Status)})
	require.Equal(t, "1 2 1", w.on())
	got, err = f.Move("a", nil, time.Minute)
	require.NoError(t, err)
	require.Empty(t, got.Clusters, "nor is it those that were moved")
	at := w.get("p1").Status.Rollout.MovedAt
	got, err = f.Move("a", []string{"p1"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, "1 updated to standard-v2.0.0", got.Message)
	require.Equal(t, at, w.get("p1").Status.Rollout.MovedAt, "it is moved once")

	w.denied["p2"] = true
	got, err = f.Move("a", []string{"c1", "p2"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, failed("p2: ann may neither update nor operate this cluster; 1 updated to standard-v2.0.0"), got.Outcome)
	require.Equal(t, "2 2 1", w.on())
}

func TestAMoveStopsAtTheFirstThatCannot(t *testing.T) {
	w := newWorld(t)
	f, _ := started(w)
	w.denied["c1"] = true
	got, err := f.Move("a", []string{"p1", "c1"}, time.Minute)
	require.NoError(t, err)
	require.True(t, got.Failed)
	require.Equal(t, "1 1 1", w.on())
}

func TestAMoveOfAClusterWrittenMeanwhile(t *testing.T) {
	w := newWorld(t)
	f, _ := started(w)
	w.between(&v1beta1.SpokeClusterList{}, func(c client.Client) {
		sc := &v1beta1.SpokeCluster{}
		require.NoError(t, c.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "c1"}, sc))
		sc.Status.Connection = v1beta1.ConnectionStateDisconnected
		require.NoError(t, c.Status().Update(context.Background(), sc))
	})
	w.r.Client, w.r.APIReader = w.Client, w.Client
	got, err := f.Move("a", []string{"c1"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, outcome{Waiting: true, Message: "a cluster changed, retrying"}, got.Outcome)
	require.Equal(t, "1 1 1", w.on())
}

func TestWaiting(t *testing.T) {
	w := newWorld(t)
	f, _ := started(w)
	good := oamprovidertypes.RolloutGood{Timeout: time.Minute}
	got, err := f.Wait([]string{"p1"}, good)
	require.NoError(t, err)
	require.Equal(t, failed("p1: not updated; 0 on standard-v2.0.0"), got.Outcome)
	got, err = f.Wait(nil, good)
	require.NoError(t, err)
	require.Equal(t, outcome{Message: "0 on standard-v2.0.0"}, got.Outcome, "it waits for what was moved")
	got, err = f.Wait([]string{"p9"}, good)
	require.NoError(t, err)
	require.Equal(t, failed("not in this rollout: p9"), got.Outcome)

	_, err = f.Move("a", []string{"c1", "p1"}, time.Minute)
	require.NoError(t, err)
	got, err = f.Wait([]string{"c1"}, good)
	require.NoError(t, err)
	require.True(t, got.Waiting)
	require.Equal(t, []string{"c1"}, names(got))
	w.broken["p1"] = true
	w.obey()
	got, err = f.Wait([]string{"c1"}, good)
	require.NoError(t, err)
	require.Equal(t, outcome{Message: "1 on standard-v2.0.0"}, got.Outcome)
	w.late()
	got, err = f.Wait(nil, good)
	require.NoError(t, err)
	require.Equal(t, failed("p1: timed out after 1m0s: not healthy: plane network: component edge; 1 on standard-v2.0.0"), got.Outcome)
	require.Equal(t, []string{"c1", "p1"}, names(got))
}

func TestHealthyForAWhile(t *testing.T) {
	w := newWorld(t)
	f, ro := started(w)
	good := oamprovidertypes.RolloutGood{Timeout: time.Minute, HealthyFor: 10 * time.Minute}
	roll := func() answered {
		t.Helper()
		got, err := f.Roll("a", oamprovidertypes.RolloutPick{MaxClusters: 1}, 0, good)
		require.NoError(t, err)
		return got
	}
	since := func(ago time.Duration) { ro.Status.Clusters[0].HealthySince = &metav1.Time{Time: time.Now().Add(-ago)} }
	require.True(t, roll().Waiting)
	require.Nil(t, ro.Status.Clusters[0].HealthySince)
	w.obey()
	got := roll()
	require.Equal(t, outcome{Waiting: true, Message: "0 on standard-v2.0.0; c1: healthy for 0s of 10m0s"}, got.Outcome)
	require.NotNil(t, ro.Status.Clusters[0].HealthySince)
	since(9 * time.Minute)
	w.late()
	require.True(t, roll().Waiting, "it was in time, and stays healthy after that")

	w.change("c1", func(sc *v1beta1.SpokeCluster) {
		sc.Status.Rollout.MovedAt = &metav1.Time{Time: time.Now()}
		sc.Status.Health.Status = v1beta1.SpokeProgressing
	})
	require.True(t, roll().Waiting)
	require.Nil(t, ro.Status.Clusters[0].HealthySince, "it starts again")
	w.obey()
	require.Contains(t, roll().Message, "healthy for 0s")
	since(11 * time.Minute)
	require.Equal(t, outcome{Message: "1 on standard-v2.0.0"}, roll().Outcome)
	require.Equal(t, v1beta1.RolloutClusterMoved, ro.Status.Clusters[0].Status)

	_, err := f.Undo("undo", nil, time.Minute)
	require.NoError(t, err)
	require.Nil(t, ro.Status.Clusters[0].HealthySince, "how long it was healthy on the other revision says nothing")
}

func TestPuttingSomeBack(t *testing.T) {
	w := newWorld(t)
	f, ro := started(w)
	_, err := f.Move("a", []string{"c1", "p1"}, time.Minute)
	require.NoError(t, err)
	got, err := f.Undo("undo", []string{"p9"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, failed("not in this rollout: p9"), got.Outcome)
	got, err = f.Undo("undo", []string{"c1", "p2"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, []string{"c1"}, names(got), "one that was not moved has nowhere to go back to")
	require.Equal(t, "1 2 1", w.on())

	good := oamprovidertypes.RolloutGood{Timeout: time.Minute}
	w.obey()
	got, err = f.Move("a", []string{"c1", "p1"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, outcome{Message: "1 updated to standard-v2.0.0; skipped: c1"}, got.Outcome)
	got, err = f.Wait(nil, good)
	require.NoError(t, err)
	require.Equal(t, outcome{Message: "1 on standard-v2.0.0; skipped: c1"}, got.Outcome)
	require.Equal(t, "1 2 1", w.on(), "what was rolled back stays back")
	require.True(t, ro.Status.Clusters[0].PutBack)
}

func TestAClusterThatIsBeingDetached(t *testing.T) {
	w := newWorld(t)
	f, ro := started(w)
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Finalizers = []string{"test/held"} })
	require.NoError(t, w.Delete(context.Background(), w.get("c1")))
	got, err := f.Move("a", []string{"c1"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, outcome{Message: "0 updated to standard-v2.0.0; skipped: c1"}, got.Outcome)
	require.Equal(t, "1 1 1", w.on())
	require.Equal(t, v1beta1.RolloutClusterPassedOver, ro.Status.Clusters[0].Status)
}

func TestWhatAnotherRolloutMovedIsNotPutBack(t *testing.T) {
	w := newWorld(t)
	f, _ := started(w)
	w.change("p1", func(sc *v1beta1.SpokeCluster) {
		sc.Status.Rollout.UID, sc.Status.Rollout.MovedAt = "another", &metav1.Time{Time: time.Now()}
	})
	got, err := f.Undo("undo", nil, time.Minute)
	require.NoError(t, err)
	require.Empty(t, got.Clusters)
}

func TestHowLongItWasHealthyIsOfTheRevisionItIsOn(t *testing.T) {
	w := newWorld(t)
	f, ro := started(w)
	healthy := func() {
		t.Helper()
		w.obey()
		_, err := f.Wait([]string{"c1"}, oamprovidertypes.RolloutGood{Timeout: time.Minute})
		require.NoError(t, err)
		require.NotNil(t, ro.Status.Clusters[0].HealthySince)
	}
	_, err := f.Move("a", []string{"c1"}, time.Minute)
	require.NoError(t, err)
	healthy()
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.AssignedBlueprint.Revision = "standard-v1.0.0" })
	_, err = f.Move("a", []string{"c1"}, time.Minute)
	require.NoError(t, err)
	require.Equal(t, "2 1 1", w.on())
	require.Nil(t, ro.Status.Clusters[0].HealthySince, "moved again")
	healthy()
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.Connection = v1beta1.ConnectionStateDisconnected })
	_, err = f.Undo("undo", nil, time.Minute)
	require.NoError(t, err)
	require.Equal(t, "1 1 1", w.on())
	require.Nil(t, ro.Status.Clusters[0].HealthySince, "put back, and not connected")
}

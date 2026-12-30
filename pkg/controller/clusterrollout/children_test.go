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
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutchild"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

const (
	// chain rolls out the canary, then the others, and undoes both where either fails.
	chain = `
- {name: canary, type: start-cluster-rollout, properties: {blueprint: standard, matchLabels: {tier: canary}}}
- {name: prod, type: start-cluster-rollout, properties: {blueprint: standard, strategy: careful, matchLabels: {tier: prod}}}
- {name: undo, type: undo-rollout, if: status.canary.failed || status.prod.failed}`
	// twice is a chain whose second rollout is for the clusters of the first as well.
	twice = `
- {name: first, type: start-cluster-rollout, properties: {blueprint: standard, revision: standard-v2.0.0}}
- {name: second, type: start-cluster-rollout, properties: {blueprint: standard, revision: standard-v3.0.0}}
- {name: undo, type: undo-rollout, if: status.first.failed || status.second.failed}`
)

// parent begins a rollout with no target. The strategy careful is there for its steps, and leaves what it moved as it is
// where that fails.
func (w *world) parent(name, steps string, change ...func(ro *v1beta1.ClusterRollout)) *v1beta1.ClusterRollout {
	w.Helper()
	careful := &v1beta1.ClusterRolloutStrategy{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "careful"}}
	require.NoError(w, yaml.UnmarshalStrict([]byte("[{name: all, type: roll-clusters, properties: {batchSize: 1}}]"), &careful.Spec.Workflow.Steps))
	require.NoError(w, client.IgnoreAlreadyExists(w.Create(context.Background(), careful)))
	return w.begin(name, steps, append([]func(ro *v1beta1.ClusterRollout){func(ro *v1beta1.ClusterRollout) { ro.Spec.TargetBlueprint = nil }}, change...)...)
}

// lists has a rollout be for blueprints, each at its newest revision.
func lists(blueprints ...string) func(ro *v1beta1.ClusterRollout) {
	return func(ro *v1beta1.ClusterRollout) {
		for _, name := range blueprints {
			ro.Spec.TargetBlueprints = append(ro.Spec.TargetBlueprints, v1beta1.ClusterRolloutTarget{Name: name})
		}
	}
}

func (w *world) child(ro *v1beta1.ClusterRollout, step string) *v1beta1.ClusterRollout {
	w.Helper()
	child := &v1beta1.ClusterRollout{}
	for _, c := range ro.Status.Children {
		if c.Step == step {
			require.NoError(w, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: c.Name}, child))
			return child
		}
	}
	require.Fail(w, "no child for "+step)
	return nil
}

// everyone has every rollout looked at, and the clusters obey, times over. It keeps to what each cluster is told being one
// move at a time.
func (w *world) everyone(ro *v1beta1.ClusterRollout, times int) {
	w.Helper()
	for range times {
		var all v1beta1.ClusterRolloutList
		require.NoError(w, w.List(context.Background(), &all))
		for i := range all.Items {
			w.look(&all.Items[i], 1)
		}
		w.obey()
	}
	w.reread(ro)
}

func (w *world) untilOver(ro *v1beta1.ClusterRollout) {
	w.Helper()
	for i := 0; i < 40 && !ro.Over(); i++ {
		w.everyone(ro, 1)
	}
	require.True(w, ro.Over(), "%s: %s", ro.Status.Phase, ro.Status.Message)
	w.everyone(ro, 2)
}

// children is how ro's record has its children.
func children(ro *v1beta1.ClusterRollout) string {
	var out []string
	for _, c := range ro.Status.Children {
		s := c.Step + "=" + string(c.Phase)
		out = append(out, strings.TrimSuffix(s, "="))
	}
	return strings.Join(out, " ")
}

func (w *world) publish(version string) {
	w.Helper()
	ctx := context.Background()
	bp := &v1beta1.ClusterBlueprint{}
	require.NoError(w, w.Get(ctx, client.ObjectKey{Namespace: "infra", Name: "standard"}, bp))
	bp.Status = v1alpha1.PublishedStatus{LatestRevision: "standard-v" + version}
	if err := w.Status().Update(ctx, bp); err != nil {
		// The fake client has no status apart for it.
		require.NoError(w, w.Update(ctx, bp))
	}
	require.NoError(w, w.Create(ctx, &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "standard-v" + version}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: version, Hash: "x"}}))
}

func TestARolloutOfRolloutsGoesInOrder(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", chain, lists("standard"))
	w.look(ro, 1)
	first := ro.Status.Children[0]
	require.Equal(t, "canary=Pending", children(ro))
	require.Equal(t, "standard", first.Blueprint)
	require.Equal(t, "standard-v2.0.0", first.Revision)
	require.Equal(t, []v1beta1.ClusterRolloutTarget{{Name: "standard", Revision: "standard-v2.0.0"}}, ro.Status.TargetBlueprints)
	require.Empty(t, ro.Status.Clusters)
	require.Empty(t, ro.Status.TargetRevision)
	w.publish("3.0.0")

	child := w.child(ro, "canary")
	require.True(t, metav1.IsControlledBy(child, ro))
	require.Equal(t, ro.Spec.Invoker, child.Spec.Invoker)
	require.Equal(t, "KubeVela", w.wrote[child.Name])
	require.Equal(t, child.UID, first.UID)
	w.everyone(ro, 2)
	require.Equal(t, "2 1 1", w.on(), "the second waits for the first")
	child = w.child(ro, "canary")
	require.Equal(t, &v1beta1.ClusterRolloutParent{Name: "all", UID: "all", Step: "canary"}, child.Status.Parent)

	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "rolled out: canary, prod", ro.Status.Message)
	require.Equal(t, "2 2 2", w.on(), "what was published meanwhile is not picked up")
	require.Equal(t, "canary=Succeeded prod=Succeeded", children(ro))
	require.Equal(t, "careful", ro.Status.Children[1].Strategy)
	require.Equal(t, &v1beta1.ClusterRolloutCounts{Total: 3, Updated: 3}, ro.Status.Counts)
	require.Equal(t, &v1beta1.ClusterRolloutCounts{Total: 2, Updated: 2}, ro.Status.Children[1].Counts)
	require.NotNil(t, ro.Status.Children[1].StartTime)
	require.NotNil(t, ro.Status.Children[1].CompletionTime)
}

func TestAFailedRolloutEndsTheChain(t *testing.T) {
	w := newWorld(t)
	w.broken["c1"] = true
	ro := w.parent("all", `
- {name: prod, type: start-cluster-rollout, properties: {blueprint: standard, matchLabels: {tier: prod}}}
- {name: canary, type: start-cluster-rollout, properties: {blueprint: standard, matchLabels: {tier: canary}}}
- {name: rest, type: start-cluster-rollout, properties: {blueprint: edge, revision: edge-v1.0.0}}`)
	for i := 0; i < 20 && w.on() != "2 2 2"; i++ {
		w.everyone(ro, 1)
	}
	w.late()
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Equal(t, "1 2 2", w.on(), "the one that failed put its own back, and what went before stays")
	require.Equal(t, "prod=Succeeded canary=RolledBack", children(ro))
	require.Contains(t, ro.Status.Message, "step canary failed")
	require.Contains(t, ro.Status.Message, "rolled out: prod; not finished: canary (RolledBack)")
	require.Equal(t, &v1beta1.ClusterRolloutCounts{Total: 3, Updated: 2, PutBack: 1}, ro.Status.Counts)
}

func TestAChainIsUndoneFromItsEnd(t *testing.T) {
	w := newWorld(t)
	w.broken["p2"] = true
	ro := w.parent("all", chain)
	for i := 0; i < 20 && w.on() != "2 2 2"; i++ {
		w.everyone(ro, 1)
	}
	require.Equal(t, "2 2 2", w.on())
	w.late()
	var seen []string
	for i := 0; i < 40 && !ro.Over(); i++ {
		w.everyone(ro, 1)
		if at := w.on(); len(seen) == 0 || seen[len(seen)-1] != at {
			seen = append(seen, at)
		}
		if w.on() != "1 1 1" && w.child(ro, "canary").Status.Undo != nil {
			require.Equal(t, v1beta1.RolloutRolledBack, w.child(ro, "prod").Status.Phase, "the first is undone only once the last is")
		}
	}
	w.everyone(ro, 1)
	require.Equal(t, []string{"2 2 2", "2 1 1", "1 1 1"}, seen)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "canary=RolledBack prod=RolledBack", children(ro))
	require.Contains(t, ro.Status.Message, "3 clusters rolled back")
	require.Equal(t, "2 undone", says(ro, "undo"))
	child := w.child(ro, "canary")
	require.Equal(t, "undo", child.Status.Undo.Step)
	require.NotNil(t, child.Status.Undo.CompletionTime)
	require.NotNil(t, child.Status.CompletionTime)
	require.Equal(t, "c1=Moved/back", stand(child))
}

func TestTwoRolloutsOfAChainShareClusters(t *testing.T) {
	w := newWorld(t)
	w.publish("3.0.0")
	ro := w.parent("all", twice)
	for i := 0; i < 20 && w.on() != "3 3 3"; i++ {
		w.everyone(ro, 1)
	}
	require.Equal(t, "3 3 3", w.on(), "the second takes what the first is done with")
	w.change("p1", func(sc *v1beta1.SpokeCluster) { sc.Status.Connection = "Disconnected" })
	w.everyone(ro, 1)
	w.late()
	w.everyone(ro, 1)
	w.change("p1", func(sc *v1beta1.SpokeCluster) { sc.Status.Connection = v1beta1.ConnectionStateConnected })
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "1 1 1", w.on())
	require.Equal(t, "first=RolledBack second=RolledBack", children(ro))
}

func TestClustersStayWithARolloutUntilTheChainIsOver(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", strings.Replace(chain, "- {name: prod,", "- {name: approve, type: suspend}\n- {name: prod,", 1), lists("standard"))
	for i := 0; i < 20 && ro.Status.Phase != v1beta1.RolloutPaused; i++ {
		w.everyone(ro, 1)
	}
	require.Equal(t, "canary=Succeeded", children(ro))
	in, err := InRollout(context.Background(), w.Client, w.get("c1"))
	require.NoError(t, err)
	require.True(t, in)

	other := w.begin("other", "", func(ro *v1beta1.ClusterRollout) {
		ro.Spec.TargetBlueprint.Revision = "standard-v1.0.0"
		ro.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "canary"}}
	})
	chained := w.parent("chained", chain, lists("standard"))
	w.everyone(ro, 2)
	w.reread(other)
	w.reread(chained)
	require.Equal(t, v1beta1.RolloutPending, other.Status.Phase)
	require.Contains(t, other.Status.Message, "waiting for other rollouts to finish: c1 is in all-canary-")
	require.Equal(t, v1beta1.RolloutPending, chained.Status.Phase, "it lists a blueprint that the other does too")
	require.Contains(t, chained.Status.Message, "waiting for other rollouts to finish: all rolls out standard")
	require.Empty(t, chained.Status.Children)

	w.ask(ro, v1beta1.RolloutResume, "approve")
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	in, err = InRollout(context.Background(), w.Client, w.get("p1"))
	require.NoError(t, err)
	require.False(t, in && w.get("p1").Status.Rollout.Name == ro.Status.Children[1].Name)
	w.untilOver(other)
	require.Equal(t, v1beta1.RolloutSucceeded, other.Status.Phase, other.Status.Message)
	w.untilOver(chained)
	require.Equal(t, v1beta1.RolloutSucceeded, chained.Status.Phase, chained.Status.Message)
}

// What a rollout that runs starts does not queue behind one from outside, which may be waiting for it.
func TestAChainThatRunsDoesNotQueue(t *testing.T) {
	w := newWorld(t)
	outside := w.begin("a-first", allAtOnce, made(0), func(ro *v1beta1.ClusterRollout) { ro.Spec.Paused = true })
	ro := w.parent("all", chain, made(1))
	w.look(ro, 1)
	w.look(w.child(ro, "canary"), 1)
	outside.Spec.Paused = false
	require.NoError(t, w.Update(context.Background(), outside))
	w.look(outside, 1)
	require.Len(t, outside.Status.WaitsFor, 1)
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	w.untilOver(outside)
	require.Equal(t, v1beta1.RolloutSucceeded, outside.Status.Phase, outside.Status.Message)
}

func TestTheOldestChainThatWaitsGoesFirst(t *testing.T) {
	w := newWorld(t)
	running := w.parent("running", chain, made(0), lists("standard"))
	w.look(running, 1)
	older := w.parent("z-older", chain, made(1), lists("standard"))
	w.look(older, 1)
	newer := w.parent("newer", chain, made(2), lists("standard"))
	w.look(newer, 1)
	require.Equal(t, []string{"running", "z-older"}, newer.Status.WaitsFor)
	older.Spec.TargetBlueprints[0].Revision = "standard-v9.0.0"
	require.NoError(t, w.Update(context.Background(), older))
	w.look(older, 1)
	w.look(newer, 1)
	require.Equal(t, []string{"running"}, newer.Status.WaitsFor, "without its version it has no place")
	older.Spec.TargetBlueprints[0].Revision = ""
	require.NoError(t, w.Update(context.Background(), older))
	w.look(older, 1)
	w.look(newer, 1)
	require.Equal(t, []string{"running", "z-older"}, newer.Status.WaitsFor)
	single := w.begin("single", allAtOnce, made(3))
	w.look(single, 1)
	require.Contains(t, single.Status.WaitsFor, "z-older", "it lists the blueprint that the other is of")
	for i := 0; i < 40 && !running.Over(); i++ {
		w.everyone(running, 1)
	}
	w.reread(newer)
	for i := 0; i < 40 && newer.Status.StartTime == nil; i++ {
		w.everyone(newer, 1)
	}
	w.reread(older)
	require.True(t, older.Over(), "the newer one starts only once the older one is done")
	w.untilOver(newer)
	w.untilOver(single)
	require.Equal(t, v1beta1.RolloutSucceeded, single.Status.Phase, single.Status.Message)
}

func TestPausingAChainPausesWhatItRuns(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", chain)
	w.look(ro, 1)
	pause := func(on bool) {
		ro.Spec.Paused = on
		require.NoError(t, w.Update(context.Background(), ro))
	}
	pause(true)
	w.everyone(ro, 4)
	require.Equal(t, "1 1 1", w.on())
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase)
	require.Equal(t, "canary=Paused", children(ro))
	require.Contains(t, ro.Status.Children[0].Message, "all is paused")
	pause(false)
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
}

func TestEndingAChainEndsWhatItRuns(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", `
- {name: every, type: start-cluster-rollout, properties: {blueprint: standard, strategy: careful}}
- {name: next, type: start-cluster-rollout, properties: {blueprint: edge, revision: edge-v1.0.0}}`)
	for i := 0; i < 20 && w.on() == "1 1 1"; i++ {
		w.everyone(ro, 1)
	}
	at := w.on()
	require.Equal(t, "2 1 1", at)
	w.ask(ro, v1beta1.RolloutTerminate, "")
	w.everyone(ro, 4)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "bob terminated the rollout")
	require.Equal(t, "every=Failed", children(ro), "the record goes on until what it started is over")
	require.Contains(t, ro.Status.Children[0].Message, "all has finished")
	require.Equal(t, at, w.on())
}

func TestEndingAChainAsItIsUndone(t *testing.T) {
	w := newWorld(t)
	w.broken["p2"] = true
	ro := w.parent("all", chain)
	for i := 0; i < 20 && w.on() != "2 2 2"; i++ {
		w.everyone(ro, 1)
	}
	w.late()
	for i := 0; i < 20 && w.on() == "2 2 2"; i++ {
		w.everyone(ro, 1)
	}
	require.Equal(t, "canary=Succeeded prod=RollingBack", children(ro))
	w.ask(ro, v1beta1.RolloutTerminate, "")
	w.everyone(ro, 3)
	require.Equal(t, "canary=Succeeded prod=Failed", children(ro))
	require.Equal(t, "2 1 1", w.on())
}

func TestAStartedRolloutThatIsDeleted(t *testing.T) {
	w := newWorld(t)
	w.broken["p2"] = true
	ro := w.parent("all", chain)
	for i := 0; i < 20 && w.on() != "2 2 2"; i++ {
		w.everyone(ro, 1)
	}
	require.NoError(t, w.Delete(context.Background(), w.child(ro, "prod")))
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "canary=RolledBack prod=Failed", children(ro), "what can be rolled back is")
	require.Contains(t, ro.Status.Children[1].Message, "deleted.")
	require.Equal(t, "1 2 2", w.on())
	require.Contains(t, says(ro, "undo"), "prod: deleted.")
}

func TestAChainIsInTheNameOfWhoCreatedIt(t *testing.T) {
	w := newWorld(t)
	w.denied["p1"] = true
	ro := w.parent("all", chain)
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "canary=RolledBack prod=Failed", children(ro))
	require.Contains(t, ro.Status.Children[1].Message, "ann may neither update nor operate p1")
	require.Equal(t, "1 1 1", w.on())
}

func TestWhatAStepOfARolloutCannotDo(t *testing.T) {
	for name, tc := range map[string]struct {
		steps  string
		change func(ro *v1beta1.ClusterRollout)
		phase  v1beta1.ClusterRolloutPhase
		why    string
	}{
		"move clusters": {"[{name: a, type: roll-clusters}]", nil, v1beta1.RolloutFailed, "step a failed: this rollout has no targetBlueprint, so it can't update clusters itself"},
		"start others with its own": {"[{name: a, type: start-cluster-rollout, properties: {blueprint: standard}}]", func(ro *v1beta1.ClusterRollout) {
			ro.Spec.TargetBlueprint = &v1beta1.ClusterRolloutTarget{Name: "standard"}
		}, v1beta1.RolloutFailed, "step a failed: a rollout with a targetBlueprint can't start other rollouts"},
		"start one not published":    {"[{name: a, type: start-cluster-rollout, properties: {blueprint: later}}]", nil, v1beta1.RolloutProgressing, "step a: waiting for a published revision of ClusterBlueprint later"},
		"ask for another revision":   {"[{name: a, type: start-cluster-rollout, properties: {blueprint: standard, revision: standard-v1.0.0}}]", lists("standard"), v1beta1.RolloutFailed, "step a failed: the step asks for standard-v1.0.0, and ClusterRollout all rolls out standard-v2.0.0"},
		"list one not published":     {"[{name: a, type: suspend}]", lists("standard", "later"), v1beta1.RolloutPending, "waiting for a published revision of ClusterBlueprint later"},
		"start none of those listed": {"[{name: a, type: start-cluster-rollout, properties: {blueprint: edge, revision: edge-v1.0.0}}]", lists("standard"), v1beta1.RolloutFailed, "nothing rolled out; not started: standard"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			ro := w.parent("all", tc.steps, func(ro *v1beta1.ClusterRollout) {
				if tc.change != nil {
					tc.change(ro)
				}
			})
			w.look(ro, 3)
			require.Equal(t, tc.phase, ro.Status.Phase, ro.Status.Message)
			require.Contains(t, ro.Status.Message, tc.why)
			require.Empty(t, ro.Status.Children)
			require.Equal(t, "1 1 1", w.on())
		})
	}
}

func TestARolloutNeedNotStartAny(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", "[{name: smoke, type: smoke-test}]")
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "nothing rolled out", ro.Status.Message)
}

// A blueprint that is not listed is passed over by whatever step would roll it out, so one strategy serves several lists.
func TestOnlyWhatIsListedIsStarted(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", `
- {name: edge, type: start-cluster-rollout, properties: {blueprint: edge}}
- {name: base, type: start-cluster-rollout, properties: {blueprint: standard}}`, lists("standard"))
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "base=Succeeded", children(ro))
	require.Equal(t, "nothing started: edge is not one of the targetBlueprints of ClusterRollout all", says(ro, "edge"))
	require.Equal(t, "succeeded", string(ro.Status.Workflow.Steps[0].Phase))

	w = newWorld(t)
	ro = w.parent("all", chain, func(ro *v1beta1.ClusterRollout) {
		ro.Spec.TargetBlueprints = []v1beta1.ClusterRolloutTarget{{Name: "standard"}, {Name: "edge", Revision: "edge-v1.0.0"}}
	})
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Equal(t, "rolled out: canary, prod; not started: edge", ro.Status.Message)
	require.Equal(t, "2 2 2", w.on(), "what was moved stays")
}

func TestWithoutAListTheNewestIsTakenAsEachStarts(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", chain)
	w.everyone(ro, 1)
	w.publish("3.0.0")
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 3 3", w.on())
	require.Equal(t, "standard-v2.0.0", ro.Status.Children[0].Revision)
	require.Equal(t, "standard-v3.0.0", ro.Status.Children[1].Revision)
}

// Nothing goes by the type of a step: one of somebody's own starts several, and so does each pass of a loop.
func TestAnyStepStartsRollouts(t *testing.T) {
	for name, tc := range map[string]struct {
		steps string
		by    []string
		names []string
	}{
		"several at once": {"[{name: tiers, type: each-tier, properties: {tiers: [canary, prod]}}]", []string{"tiers", "tiers"}, []string{"^all-tiers-[0-9a-f]{10}$", "^all-tiers-[0-9a-f]{10}$"}},
		"a loop": {`[{name: tier, type: start-cluster-rollout, forEach: {items: [{tier: canary}, {tier: prod}], key: [tier]}, properties: {blueprint: standard, matchLabels: {tier: $(each.item.tier)}}}]`,
			[]string{"tier-canary", "tier-prod"}, []string{"^all-tier-canary-", "^all-tier-prod-"}},
		"an expression and a condition": {`
- {name: never, type: start-cluster-rollout, if: "false", properties: {blueprint: standard}}
- {name: always, type: start-cluster-rollout, if: status.never.skipped, properties: {blueprint: "$('stand' + 'ard')", revision: "$('standard-v' + '2.0.0')"}}`, []string{"always"}, []string{"^all-always-"}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			ro := w.parent("all", tc.steps)
			w.untilOver(ro)
			require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
			require.Equal(t, "2 2 2", w.on())
			require.Len(t, ro.Status.Children, len(tc.by))
			seen := map[string]bool{}
			for i, c := range ro.Status.Children {
				require.Equal(t, tc.by[i], c.Step)
				require.Regexp(t, tc.names[i], c.Name)
				require.False(t, seen[c.Name])
				seen[c.Name] = true
			}
			var all v1beta1.ClusterRolloutList
			require.NoError(t, w.List(context.Background(), &all))
			require.Len(t, all.Items, 1+len(tc.by), "each is started once")
		})
	}
}

func TestAnInputSaysWhatToRollOut(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", `
- {name: which, type: smoke-test, outputs: [{name: which, valueFrom: '"standard"'}]}
- {name: roll, type: start-cluster-rollout, inputs: [{from: which, parameterKey: blueprint}]}`)
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())
}

// A step that goes on without waiting leaves that to the rollout.
func TestWhatNoStepWaitsFor(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", "[{name: each, type: each-blueprint}]", lists("standard"))
	w.look(ro, 2)
	require.Equal(t, "succeeded", string(ro.Status.Workflow.Steps[0].Phase))
	require.Equal(t, v1beta1.RolloutProgressing, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "waiting for rollouts to finish: all-each-")
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())

	w = newWorld(t)
	w.denied["p1"] = true
	ro = w.parent("all", "[{name: each, type: each-blueprint}]", lists("standard"))
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, "the step succeeded, and what it started did not")
	require.Contains(t, ro.Status.Message, "not finished: each (Failed)")
}

func TestOneLevelOnly(t *testing.T) {
	w := newWorld(t)
	deeper := &v1beta1.ClusterRolloutStrategy{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "deeper"}}
	require.NoError(t, yaml.UnmarshalStrict([]byte("[{name: more, type: start-cluster-rollout, properties: {blueprint: standard}}]"), &deeper.Spec.Workflow.Steps))
	require.NoError(t, w.Create(context.Background(), deeper))
	ro := w.parent("all", "[{name: a, type: start-cluster-rollout, properties: {blueprint: standard, strategy: deeper}}]")
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "step more failed: a rollout started by another (all) can't start more rollouts")
	require.Equal(t, "1 1 1", w.on())
}

func (w *world) start(ro *v1beta1.ClusterRollout, step string, what oamprovidertypes.RolloutStart) (*v1beta1.ClusterRollout, outcome) {
	w.Helper()
	w.r.Client, w.r.APIReader, w.r.StepClient = w.Client, w.Client, w.Client
	child, got, err := lasting{&fleet{Reconciler: w.r, ctx: context.Background(), ro: ro}}.Start(step, what)
	require.NoError(w, err)
	return child, got
}

func TestAStepThatStartsAgain(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", chain)
	w.look(ro, 1)
	canary := oamprovidertypes.RolloutStart{Blueprint: "standard", MatchLabels: map[string]string{"tier": "canary"}}
	is := w.child(ro, "canary")
	w.publish("3.0.0")
	again, got := w.start(ro, "canary", canary)
	require.False(t, got.Failed || got.Waiting, got.Message)
	require.Equal(t, is.UID, again.UID, "it goes on with what it started, whatever was published since")

	mine := canary
	mine.Name = "mine"
	first, got := w.start(ro, "own", mine)
	require.False(t, got.Failed, got.Message)
	require.Equal(t, "mine", first.Name)
	_, got = w.start(ro, "other", mine)
	require.Contains(t, got.Message, "step own started ClusterRollout mine: use another name")
	mine.Strategy = "careful"
	_, got = w.start(ro, "own", mine)
	require.Contains(t, got.Message, "no longer matches ClusterRollout mine")

	w.begin("theirs", "")
	mine.Name = "theirs"
	_, got = w.start(ro, "own", mine)
	require.Contains(t, got.Message, "ClusterRollout theirs already exists and was not started by this rollout")
	require.Len(t, ro.Status.Children, 2, "it is not on record as started")

	// Written down, and then somebody else created one by its name first.
	mine.Name = "taken"
	ro.Status.Children = append(ro.Status.Children, v1beta1.ClusterRolloutChild{Name: "taken", Step: "own", Blueprint: "standard", Strategy: "careful", Revision: "standard-v3.0.0"})
	w.begin("taken", "", func(ro *v1beta1.ClusterRollout) {
		ro.Spec.TargetBlueprint.Revision, ro.Spec.StrategyRef = "standard-v3.0.0", &v1beta1.ClusterRolloutStrategyReference{Name: "careful"}
		ro.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "canary"}}
	})
	_, got = w.start(ro, "own", mine)
	require.Contains(t, got.Message, "ClusterRollout taken already exists and was not started by this rollout")
	require.Empty(t, ro.Status.Children[2].UID)
	ro.Status.Children = ro.Status.Children[:2]

	moves := lasting{&fleet{Reconciler: w.r, ctx: context.Background(), ro: ro}}
	undone, err := moves.Undo("undo", []string{"c1"}, time.Minute)
	require.NoError(t, err)
	require.True(t, undone.Failed)

	require.NoError(t, w.Delete(context.Background(), is))
	_, got = w.start(ro, "canary", canary)
	require.True(t, got.Failed)
	require.Contains(t, got.Message, "was deleted")
}

// KubeVela may stop at any point between writing down what it is about to start and writing down that it did.
func TestStoppedAsOneIsStarted(t *testing.T) {
	stopped := kerrors.NewInternalError(errors.New("stopped"))
	for name, created := range map[string]bool{"before it is created": false, "after it is created": true} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			ro := w.parent("all", chain)
			on, once := w.Client, false
			w.Client = interceptor.NewClient(on.(client.WithWatch), interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
				if _, ok := o.(*v1beta1.ClusterRollout); !ok || once {
					return c.Create(ctx, o, opts...)
				}
				once = true
				saved := &v1beta1.ClusterRollout{}
				require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(ro), saved))
				require.Len(t, saved.Status.Children, 1, "it is on record before it is there")
				require.Equal(t, o.GetName(), saved.Status.Children[0].Name)
				require.Empty(t, saved.Status.Children[0].UID)
				if created {
					require.NoError(t, c.Create(ctx, o, opts...))
				}
				return stopped
			}})
			w.look(ro, 1)
			require.True(t, once)
			w.untilOver(ro)
			require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
			require.Len(t, ro.Status.Children, 2)
			require.Equal(t, "2 2 2", w.on())
			var all v1beta1.ClusterRolloutList
			require.NoError(t, w.List(context.Background(), &all))
			require.Len(t, all.Items, 3)
		})
	}
}

func TestOneThatIsRefused(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", chain)
	w.Client = interceptor.NewClient(w.Client.(client.WithWatch), interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
		if _, ok := o.(*v1beta1.ClusterRollout); ok {
			return kerrors.NewForbidden(schema.GroupResource{Resource: "clusterrollouts"}, o.GetName(), errors.New("quota"))
		}
		return c.Create(ctx, o, opts...)
	}})
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Equal(t, "canary=Failed", children(ro))
	require.Contains(t, ro.Status.Children[0].Message, "quota")
}

// Two rollouts that list nothing may each keep what the other goes on to.
func TestTwoThatWaitForEachOther(t *testing.T) {
	order := func(first, second string) string {
		return "[{name: a, type: start-cluster-rollout, properties: {blueprint: standard, matchLabels: {tier: " + first + "}}}, {name: b, type: start-cluster-rollout, properties: {blueprint: standard, matchLabels: {tier: " + second + "}}}]"
	}
	w := newWorld(t)
	one, two := w.parent("one", order("canary", "prod")), w.parent("two", order("prod", "canary"))
	for i := 0; i < 40 && (!one.Over() || !two.Over()); i++ {
		w.everyone(one, 1)
		w.reread(two)
	}
	if one.Status.Phase == v1beta1.RolloutSucceeded {
		one, two = two, one
	}
	require.Equal(t, v1beta1.RolloutFailed, one.Status.Phase, one.Status.Message)
	require.Contains(t, one.Status.Message, "ClusterRollouts "+one.Name+" and "+two.Name+" are waiting for each other's clusters")
	require.Equal(t, v1beta1.RolloutSucceeded, two.Status.Phase, "one of them goes on: "+two.Status.Message)
	require.Equal(t, "2 2 2", w.on())

	w = newWorld(t)
	one = w.parent("one", order("canary", "prod"))
	w.everyone(one, 1)
	two = w.parent("two", order("canary", "prod"))
	for i := 0; i < 40 && (!one.Over() || !two.Over()); i++ {
		w.everyone(one, 1)
		w.reread(two)
	}
	require.Equal(t, v1beta1.RolloutSucceeded, one.Status.Phase, one.Status.Message)
	require.Equal(t, v1beta1.RolloutSucceeded, two.Status.Phase, "waiting one way is no reason to fail: "+two.Status.Message)
}

// Each waits for the next, and the last for the first.
func TestThreeThatWaitInARing(t *testing.T) {
	w := newWorld(t)
	w.change("p2", func(sc *v1beta1.SpokeCluster) { sc.Labels["tier"] = "edge" })
	var all []*v1beta1.ClusterRollout
	tiers := []string{"canary", "prod", "edge"}
	for i, name := range []string{"one", "three", "two"} {
		all = append(all, w.parent(name, "[{name: a, type: start-cluster-rollout, properties: {blueprint: standard, matchLabels: {tier: "+tiers[i]+"}}}, {name: b, type: start-cluster-rollout, properties: {blueprint: standard, matchLabels: {tier: "+tiers[(i+1)%3]+"}}}]"))
	}
	for i := 0; i < 60; i++ {
		w.everyone(all[0], 1)
	}
	failed := 0
	for _, ro := range all {
		w.reread(ro)
		require.True(t, ro.Over(), ro.Status.Message)
		if ro.Status.Phase == v1beta1.RolloutFailed {
			failed++
		}
	}
	require.Equal(t, 1, failed)
}

func TestOneThatClaimsToBeStarted(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", chain)
	w.look(ro, 1)
	own := func(uid types.UID) func(ro *v1beta1.ClusterRollout) {
		return func(ro *v1beta1.ClusterRollout) {
			ro.OwnerReferences = []metav1.OwnerReference{{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: "ClusterRollout", Name: "all", UID: uid}}
		}
	}
	fake := w.begin("fake", "", own(ro.UID))
	w.look(fake, 1)
	require.Equal(t, v1beta1.RolloutFailed, fake.Status.Phase)
	require.Contains(t, fake.Status.Message, "did not start it")
	is, err := rolloutchild.Name(ro, "prod", oamprovidertypes.RolloutStart{Blueprint: "standard", Strategy: "careful", MatchLabels: map[string]string{"tier": "prod"}})
	require.NoError(t, err)
	bob := w.begin(is, "", own(ro.UID), func(ro *v1beta1.ClusterRollout) {
		ro.Spec.TargetBlueprint.Revision, ro.Spec.Invoker.User = "standard-v2.0.0", "bob"
	})
	w.look(bob, 1)
	require.Contains(t, bob.Status.Message, "did not start it", "a name made up beforehand does not help")
	w.untilOver(ro)
	require.Contains(t, says(ro, "prod"), "ClusterRollout "+is+" already exists and was not started by this rollout")
}

// A provider and those that require it are upgraded by one chain: a provider that is done counts, though the chain is not.
func TestAChainMeetsWhatItsClustersRequire(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.Create(context.Background(), &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "edge-v2.0.0"}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "2.0.0", Hash: "x",
		Blueprint: v1beta1.ClusterBlueprintSpec{Requires: []v1beta1.ClusterBlueprintRequirement{{Name: "base", Blueprint: "standard", Version: "^2.0", SameLabels: []string{"tier"}}}}}}))
	ro := w.parent("all", `
- {name: base, type: start-cluster-rollout, properties: {blueprint: standard, matchLabels: {tier: canary}}}
- {name: edge, type: start-cluster-rollout, properties: {blueprint: edge, revision: edge-v2.0.0}}`)
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 1 1", w.on())
	require.Equal(t, "edge-v2.0.0", w.get("other").Assigned())
}

func TestAChainMayBreakRequirements(t *testing.T) {
	w := newWorld(t)
	w.relies("c1", "^1.0")
	ro := w.parent("all", chain)
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Contains(t, ro.Status.Children[0].Message, "c1, as other requires standard ^1.0")
	on := w.parent("purpose", chain, func(ro *v1beta1.ClusterRollout) { ro.Spec.BreakRequirements = true })
	w.untilOver(on)
	require.Equal(t, v1beta1.RolloutSucceeded, on.Status.Phase, on.Status.Message)
	require.True(t, w.child(on, "canary").Spec.BreakRequirements)
	require.Len(t, w.child(on, "canary").Status.BrokenRequirements, 1)
}

func TestAClaimThatFailsGivesClustersBack(t *testing.T) {
	w := newWorld(t)
	w.publish("3.0.0")
	ro := w.parent("all", twice)
	for i := 0; i < 20 && children(ro) != "first=Succeeded second=Pending"; i++ {
		w.everyone(ro, 1)
	}
	first, second := w.child(ro, "first"), w.child(ro, "second")
	require.Nil(t, second.Status.StartTime)
	w.between(&v1beta1.SpokeClusterList{}, func(c client.Client) {
		sc := w.get("p1")
		sc.Labels["changed"] = "true"
		require.NoError(t, c.Update(context.Background(), sc))
	})
	w.look(second, 1)
	require.Equal(t, v1beta1.RolloutPending, second.Status.Phase)
	require.Contains(t, second.Status.Message, "p1 changed while the rollout was starting")
	require.Equal(t, first.UID, w.get("c1").Status.Rollout.UID, "the first may have to put it back yet")
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "3 3 3", w.on())
}

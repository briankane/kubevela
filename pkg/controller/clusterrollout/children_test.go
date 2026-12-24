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
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutsteps"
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
	return w.begin(name, steps, append(change, func(ro *v1beta1.ClusterRollout) { ro.Spec.TargetBlueprint = nil })...)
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
	ro := w.parent("all", chain)
	w.look(ro, 1)
	require.Len(t, ro.Status.Children, 2, "both are on record from the start")
	first, second := ro.Status.Children[0], ro.Status.Children[1]
	require.Equal(t, "canary=Pending prod", children(ro))
	require.Equal(t, "standard", first.Blueprint)
	require.Equal(t, "standard-v2.0.0", first.Revision)
	require.Equal(t, "standard-v2.0.0", second.Revision)
	require.Equal(t, "careful", second.Strategy)
	require.NotEmpty(t, second.Name)
	require.Empty(t, second.UID)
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
	require.Equal(t, "prod=Succeeded canary=RolledBack rest", children(ro))
	require.Contains(t, ro.Status.Message, "step canary failed")
	require.Contains(t, ro.Status.Message, "rolled out: prod; not: canary (RolledBack), rest (not started)")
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
	require.Contains(t, ro.Status.Message, "3 clusters put back")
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
	ro := w.parent("all", strings.Replace(chain, "- {name: prod,", "- {name: approve, type: suspend}\n- {name: prod,", 1))
	for i := 0; i < 20 && ro.Status.Phase != v1beta1.RolloutPaused; i++ {
		w.everyone(ro, 1)
	}
	require.Equal(t, "canary=Succeeded prod", children(ro))
	in, err := InRollout(context.Background(), w.Client, w.get("c1"))
	require.NoError(t, err)
	require.True(t, in)

	other := w.begin("other", "", func(ro *v1beta1.ClusterRollout) {
		ro.Spec.TargetBlueprint.Revision = "standard-v1.0.0"
		ro.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "canary"}}
	})
	chained := w.parent("chained", chain)
	w.everyone(ro, 2)
	w.reread(other)
	w.reread(chained)
	require.Equal(t, v1beta1.RolloutPending, other.Status.Phase)
	require.Contains(t, other.Status.Message, "waiting for other rollouts to be over: c1 is in all-canary-")
	require.Equal(t, v1beta1.RolloutPending, chained.Status.Phase, "two chains at once could each wait for the other's clusters")
	require.Contains(t, chained.Status.Message, "waiting for other rollouts to be over: all rolls out standard")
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
	require.Equal(t, "canary=Paused prod", children(ro))
	require.Contains(t, ro.Status.Children[0].Message, "all, which started it, is paused")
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
	require.Contains(t, ro.Status.Message, "bob ended it")
	require.Equal(t, "every=Failed next", children(ro), "the record goes on until what it started is over")
	require.Contains(t, ro.Status.Children[0].Message, "all, which started it, is over")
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
	require.Equal(t, "canary=RolledBack prod=Failed", children(ro), "what can be put back is")
	require.Contains(t, ro.Status.Children[1].Message, "it was deleted")
	require.Equal(t, "1 2 2", w.on())
	require.Contains(t, says(ro, "undo"), "prod: it was deleted")
}

func TestAChainIsInTheNameOfWhoCreatedIt(t *testing.T) {
	w := newWorld(t)
	w.denied["p1"] = true
	ro := w.parent("all", chain)
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "canary=RolledBack prod=Failed", children(ro))
	require.Contains(t, ro.Status.Children[1].Message, "ann may not update p1")
	require.Equal(t, "1 1 1", w.on())
}

func TestWhatAChainCannotDo(t *testing.T) {
	for name, tc := range map[string]struct {
		steps  string
		target bool
		phase  v1beta1.ClusterRolloutPhase
		why    string
	}{
		"move clusters":         {"[{name: a, type: roll-clusters}]", false, v1beta1.RolloutFailed, "step a moves clusters"},
		"start nothing":         {"[{name: a, type: suspend}]", false, v1beta1.RolloutFailed, "none of its steps starts another rollout"},
		"be one level down":     {"[{name: a, type: start-cluster-rollout, properties: {blueprint: standard}}]", true, v1beta1.RolloutFailed, "only a rollout with no targetBlueprint may"},
		"start one not there":   {"[{name: a, type: start-cluster-rollout, properties: {blueprint: standard}}, {name: b, type: start-cluster-rollout, properties: {blueprint: later}}]", false, v1beta1.RolloutPending, "ClusterBlueprint later"},
		"go by a strategy lost": {"[{name: a, type: start-cluster-rollout, properties: {blueprint: standard, strategy: lost}}]", false, v1beta1.RolloutPending, "ClusterRolloutStrategy lost"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			var ro *v1beta1.ClusterRollout
			if tc.target {
				ro = w.begin("all", tc.steps)
			} else {
				ro = w.parent("all", tc.steps)
			}
			w.look(ro, 1)
			require.Equal(t, tc.phase, ro.Status.Phase, ro.Status.Message)
			require.Contains(t, ro.Status.Message, tc.why)
			require.Equal(t, "1 1 1", w.on())
		})
	}
}

func TestOnlyWhatWasForeseenIsStarted(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", chain)
	w.look(ro, 1)
	target := &v1beta1.ClusterRolloutTarget{Name: "standard"}
	start := func(target *v1beta1.ClusterRolloutTarget, step string, what oamprovidertypes.RolloutStart) outcome {
		of := ro.DeepCopy()
		of.Spec.TargetBlueprint = target
		_, got, err := lasting{&fleet{Reconciler: w.r, ctx: context.Background(), ro: of}}.Start(step, what)
		require.NoError(t, err)
		return got
	}
	canary := oamprovidertypes.RolloutStart{Blueprint: "standard", MatchLabels: map[string]string{"tier": "canary"}}
	require.False(t, start(nil, "canary", canary).Failed)
	require.Contains(t, start(target, "canary", canary).Message, "only a rollout with no targetBlueprint starts others")
	require.Contains(t, start(nil, "other", canary).Message, "was not foreseen")
	require.Contains(t, start(nil, "canary", oamprovidertypes.RolloutStart{Blueprint: "edge"}).Message, "something else")
	require.Contains(t, start(nil, "canary", oamprovidertypes.RolloutStart{Blueprint: "standard"}).Message, "did not start")
	moves := lasting{&fleet{Reconciler: w.r, ctx: context.Background(), ro: ro}}
	got, err := moves.Roll("canary", oamprovidertypes.RolloutPick{}, 0, oamprovidertypes.RolloutGood{})
	require.NoError(t, err)
	require.Contains(t, got.Message, "moves no cluster itself")
	got, err = moves.Undo("undo", []string{"c1"}, time.Minute)
	require.NoError(t, err)
	require.True(t, got.Failed)

	require.NoError(t, w.Delete(context.Background(), w.child(ro, "canary")))
	require.Contains(t, start(nil, "canary", canary).Message, "was deleted")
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
	is := ro.Status.Children[1]
	bob := w.begin(is.Name, "", own(ro.UID), func(ro *v1beta1.ClusterRollout) {
		ro.Spec.TargetBlueprint.Revision, ro.Spec.Invoker.User = is.Revision, "bob"
	})
	w.look(bob, 1)
	require.Contains(t, bob.Status.Message, "did not start it")
	w.untilOver(ro)
	require.Contains(t, says(ro, "prod"), "there is a ClusterRollout "+is.Name+" that this one did not start")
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

func TestNamesOfStartedRollouts(t *testing.T) {
	w := newWorld(t)
	ro := w.parent("all", chain)
	w.look(ro, 1)
	require.Equal(t, rolloutsteps.ChildName("all", ro.UID, "canary"), ro.Status.Children[0].Name)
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
	require.Contains(t, second.Status.Message, "p1 changed as the rollout was about to start")
	require.Equal(t, first.UID, w.get("c1").Status.Rollout.UID, "the first may have to put it back yet")
	w.untilOver(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "3 3 3", w.on())
}

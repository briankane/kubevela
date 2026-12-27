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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// An API server refuses, and drops, what the shipped CRDs do not have.
func TestAgainstAnAPIServer(t *testing.T) {
	var paths []string
	for _, n := range []string{"spokeclusters", "sharedinfrastructures", "clusterpools", "clusterblueprints", "clusterblueprintrevisions", "clusterrollouts", "clusterrolloutstrategies", "workflowstepdefinitions", "definitionrevisions"} {
		paths = append(paths, filepath.Join("..", "..", "..", "charts", "vela-core", "crds", "core.oam.dev_"+n+".yaml"))
	}
	te := &envtest.Environment{CRDInstallOptions: envtest.CRDInstallOptions{Paths: paths, ErrorIfPathMissing: true}}
	cfg, err := te.Start()
	require.NoError(t, err)
	t.Cleanup(func() { _ = te.Stop() })
	hub, err := client.NewWithWatch(cfg, client.Options{Scheme: newScheme(t)})
	require.NoError(t, err)
	ctx := context.Background()
	w := &world{T: t, Client: hub, broken: map[string]bool{}, denied: map[string]bool{}}
	for _, ns := range []string{"vela-system", "infra"} {
		require.NoError(t, client.IgnoreAlreadyExists(hub.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})))
	}
	for _, o := range published(t) {
		status := o.DeepCopyObject().(client.Object)
		require.NoError(t, hub.Create(ctx, o))
		status.SetResourceVersion(o.GetResourceVersion())
		if _, ok := o.(*v1beta1.ClusterBlueprint); ok {
			require.NoError(t, hub.Status().Update(ctx, status))
		}
		if _, ok := o.(*v1beta1.WorkflowStepDefinition); ok {
			require.NoError(t, hub.Status().Update(ctx, status))
		}
	}
	w.populate()

	both := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "both"}, Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "standard"},
		StrategyRef: &v1beta1.ClusterRolloutStrategyReference{Name: "x"}, Workflow: &v1beta1.ClusterRolloutWorkflow{}}}
	require.Error(t, hub.Create(ctx, both), "a strategy or a workflow, not both")

	for why, targets := range map[string][]v1beta1.ClusterRolloutTarget{"one blueprint or a list, not both": {{Name: "edge"}}, "each once": {{Name: "edge"}, {Name: "edge", Revision: "edge-v1.0.0"}}} {
		listed := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "listed"}, Spec: v1beta1.ClusterRolloutSpec{TargetBlueprints: targets, StrategyRef: &v1beta1.ClusterRolloutStrategyReference{Name: "x"}}}
		if len(targets) == 1 {
			listed.Spec.TargetBlueprint = &v1beta1.ClusterRolloutTarget{Name: "standard"}
		}
		require.Error(t, hub.Create(ctx, listed), why)
	}

	mayAll := func(ro *v1beta1.ClusterRollout) { ro.Spec.Invoker.Groups = []string{"system:masters"} }
	refused := w.begin("refused", "")
	w.until(refused)
	require.Equal(t, v1beta1.RolloutFailed, refused.Status.Phase)
	require.Contains(t, refused.Status.Message, "ann may neither update nor operate c1, p1, p2")

	w.broken["p2"] = true
	bad := w.begin("bad", twoWaves, mayAll)
	w.pass(bad, 5)
	require.Equal(t, "2 2 2", w.on(), bad.Status.Message)
	w.late()
	w.until(bad)
	require.Equal(t, v1beta1.RolloutRolledBack, bad.Status.Phase, bad.Status.Message)
	require.Equal(t, "1 1 1", w.on())

	w.broken["p2"] = false
	ro := w.begin("good", `
- {name: canary, type: roll-clusters, properties: {matchLabels: {tier: canary}}}
- {name: approve, type: suspend}
- {name: rest, type: roll-clusters, properties: {batchSize: 1}}`, mayAll)
	w.pass(ro, 4)
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase, ro.Status.Message)
	w.ask(ro, v1beta1.RolloutResume, "approve")
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())
	require.Equal(t, "c1=Moved p1=Moved p2=Moved", stand(ro))
	require.Equal(t, "bob", ro.Status.Requests[0].By)
	for _, c := range ro.Status.Clusters {
		require.Equal(t, w.get(c.Name).UID, c.UID)
		require.NotNil(t, c.MovedAt)
	}
	require.Equal(t, []string{"succeeded", "succeeded", "succeeded"}, []string{string(ro.Status.Workflow.Steps[0].Phase), string(ro.Status.Workflow.Steps[1].Phase), string(ro.Status.Workflow.Steps[2].Phase)})

	neither := w.begin("neither", "", mayAll)
	w.until(neither)
	neither.ResourceVersion, neither.UID, neither.Name = "", "", "nothing"
	neither.Spec.TargetBlueprint = nil
	require.Error(t, hub.Create(ctx, neither), "a rollout with no target has steps that start others")

	w.publish("3.0.0")
	w.broken["p2"] = false
	all := w.parent("all", chain, mayAll)
	w.look(all, 1)
	require.Equal(t, "canary=Pending", children(all))
	require.Equal(t, "standard-v3.0.0", all.Status.Children[0].Revision)
	require.True(t, metav1.IsControlledBy(w.child(all, "canary"), all))
	for i := 0; i < 20 && w.on() != "3 3 3"; i++ {
		w.everyone(all, 1)
	}
	w.change("p2", func(sc *v1beta1.SpokeCluster) { sc.Status.Health.Status = v1beta1.SpokeProgressing })
	w.reread(all)
	w.late()
	for i := 0; i < 5; i++ {
		w.look(w.child(all, "prod"), 1)
	}
	w.untilOver(all)
	require.Equal(t, v1beta1.RolloutRolledBack, all.Status.Phase, all.Status.Message)
	require.Equal(t, "2 2 2", w.on())
	require.Equal(t, "canary=RolledBack prod=RolledBack", children(all))
	require.Equal(t, &v1beta1.ClusterRolloutCounts{Total: 3, PutBack: 3}, all.Status.Counts)
	require.Equal(t, all.UID, w.child(all, "prod").Status.Parent.UID)
	require.NotNil(t, w.child(all, "canary").Status.Undo.CompletionTime)

	w.change("p2", func(sc *v1beta1.SpokeCluster) { sc.Status.Health.Status = v1beta1.SpokeHealthy })
	tiers := w.parent("tiers", "[{name: tiers, type: each-tier, properties: {tiers: [canary, prod]}}]", mayAll, lists("standard"))
	w.untilOver(tiers)
	require.Equal(t, v1beta1.RolloutSucceeded, tiers.Status.Phase, tiers.Status.Message)
	require.Equal(t, "3 3 3", w.on())
	require.Equal(t, "tiers=Succeeded tiers=Succeeded", children(tiers), "both are kept, though one step started them")
	require.Equal(t, []v1beta1.ClusterRolloutTarget{{Name: "standard", Revision: "standard-v3.0.0"}}, tiers.Status.TargetBlueprints)
}

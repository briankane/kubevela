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

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// share sets shared infrastructure up on a revision of standard, and returns what reads it, and what has it do as it is told.
func (w *world) share(name, revision string) (get func() *v1beta1.SharedInfrastructure, obey func()) {
	w.Helper()
	ctx := context.Background()
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name, UID: "shared"},
		Spec: v1beta1.SharedInfrastructureSpec{BlueprintRef: v1beta1.BlueprintReference{Name: "standard"}}}
	require.NoError(w, w.Create(ctx, si))
	si.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: "standard", Revision: revision}
	require.NoError(w, w.Status().Update(ctx, si))
	get = func() *v1beta1.SharedInfrastructure {
		out := &v1beta1.SharedInfrastructure{}
		require.NoError(w, w.Get(ctx, client.ObjectKeyFromObject(si), out))
		return out
	}
	obey = func() {
		live := get()
		live.Status.DispatchedRevision, live.Status.Health = live.Status.AssignedBlueprint.Revision, &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
		require.NoError(w, w.Status().Update(ctx, live))
	}
	obey()
	return get, obey
}

func TestSharedInfrastructureIsRolledOut(t *testing.T) {
	w := newWorld(t)
	vpc, obey := w.share("vpc", "standard-v1.0.0")
	ro := w.begin("r", twoWaves)
	for i := 0; i < 20 && !ro.Over(); i++ {
		w.pass(ro, 1)
		obey()
	}
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "c1=Moved p1=Moved p2=Moved vpc=Moved", stand(ro))
	require.Equal(t, []string{"", v1beta1.SharedInfrastructureKind}, []string{ro.Status.Clusters[0].Kind, ro.Status.Clusters[3].Kind})
	require.Equal(t, "standard-v2.0.0", vpc().Status.AssignedBlueprint.Revision)
	require.Equal(t, "rest", vpc().Status.Rollout.Step)
	require.Equal(t, v1beta1.BlueprintReference{Name: "standard"}, vpc().Spec.BlueprintRef, "what it is written to follow is nobody's to change")
}

func TestSharedInfrastructureNeedsItsOwnPermission(t *testing.T) {
	w := newWorld(t)
	vpc, _ := w.share("vpc", "standard-v1.0.0")
	w.denied["vpc"] = true
	ro := w.begin("r", twoWaves)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "ann may not update vpc")
	require.Equal(t, "1 1 1", w.on())
	require.Nil(t, vpc().Status.Rollout)
}

func TestSharedInfrastructureStaysInRange(t *testing.T) {
	w := newWorld(t)
	vpc, _ := w.share("vpc", "standard-v1.0.0")
	w.relies("vpc", "^1.0")
	ro := w.begin("r", twoWaves)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "vpc")
	require.Contains(t, ro.Status.Message, "other")
	require.Equal(t, "standard-v1.0.0", vpc().Status.AssignedBlueprint.Revision)
	require.Equal(t, "1 1 1", w.on())
}

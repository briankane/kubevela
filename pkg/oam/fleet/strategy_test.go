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

package fleet

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestStrategiesSayWhichRolloutsGoByThem(t *testing.T) {
	by := func(strategy string, at int64, change func(*v1beta1.ClusterRollout)) func(*v1beta1.ClusterRollout) {
		return func(r *v1beta1.ClusterRollout) {
			r.CreationTimestamp = metav1.NewTime(time.Unix(at, 0))
			r.Spec.StrategyRef = &v1beta1.ClusterRolloutStrategyReference{Name: strategy}
			if change != nil {
				change(r)
			}
		}
	}
	notStarted := func(r *v1beta1.ClusterRollout) { r.Status.StartTime, r.Status.Phase = nil, "" }
	elsewhere := rollout("elsewhere", by("slow", 900, notStarted))
	elsewhere.Namespace = "other"
	cli := hub(nil, strategy("slow"), strategy("fast"), strategy("unused"),
		rollout("done", by("slow", 100, func(r *v1beta1.ClusterRollout) { r.Status.Phase = v1beta1.RolloutSucceeded })),
		rollout("refused", by("slow", 150, func(r *v1beta1.ClusterRollout) { r.Status.StartTime, r.Status.Phase = nil, v1beta1.RolloutFailed })),
		rollout("going", by("slow", 300, nil)),
		rollout("later-b", by("fast", 200, notStarted)), rollout("later-a", by("fast", 200, notStarted)), elsewhere)
	got, err := ListStrategies(ctx, cli, "")
	require.NoError(t, err)
	require.Len(t, got, 3)
	fast, slow, unused := got[0], got[1], got[2]
	require.Equal(t, 3, slow.Rollouts)
	require.Equal(t, []string{"going"}, slow.Running)
	require.Empty(t, slow.Waiting)
	require.Equal(t, int64(300), slow.LastUsed.Unix())
	require.Equal(t, []string{"later-a", "later-b"}, fast.Waiting)
	require.Zero(t, unused.Rollouts)
	require.Nil(t, unused.LastUsed)
	require.Equal(t, "Step roll", slow.Steps[0].SubSteps[0].Alias)
	require.NotContains(t, shown(t, got), neverShown)

	one, err := GetStrategy(ctx, cli, ns, "slow")
	require.NoError(t, err)
	require.Equal(t, slow, one)
	_, err = GetStrategy(ctx, cli, ns, "none")
	require.True(t, missing(err, KindStrategy))
}

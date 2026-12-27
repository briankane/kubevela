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

package multicluster

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHealthRecordsWhenEachClusterLastChanged(t *testing.T) {
	h := &healthRecord{}
	t0 := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	_, probing := h.snapshot()
	require.False(t, probing, "nothing has probed yet")

	h.observe([]VirtualCluster{{Name: "east", Labels: map[string]string{"region": "eu"}}, {Name: "west"}},
		map[string]bool{"east": true, "west": true}, t0)
	h.observe([]VirtualCluster{{Name: "east", Labels: map[string]string{"region": "eu"}}, {Name: "west"}},
		map[string]bool{"east": false, "west": true}, t0.Add(time.Minute))
	h.observe([]VirtualCluster{{Name: "east", Labels: map[string]string{"region": "eu"}}, {Name: "west"}},
		map[string]bool{"east": false, "west": true}, t0.Add(2*time.Minute))

	got, probing := h.snapshot()
	require.True(t, probing)
	require.Equal(t, ClusterHealth{Name: "east", Healthy: false, Since: t0.Add(time.Minute), Labels: map[string]string{"region": "eu"}}, got["east"],
		"since is the change, not the latest probe")
	require.Equal(t, t0, got["west"].Since)

	h.observe([]VirtualCluster{{Name: "west"}}, map[string]bool{"west": true}, t0.Add(3*time.Minute))
	got, _ = h.snapshot()
	require.NotContains(t, got, "east", "a cluster that left is forgotten")
}

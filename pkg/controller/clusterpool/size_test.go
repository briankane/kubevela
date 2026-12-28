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

package clusterpool

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestSize(t *testing.T) {
	now := time.Now()
	ago := func(d time.Duration) *metav1.Time { return &metav1.Time{Time: now.Add(-d)} }
	even := func(members int32, each float64) load { return load{used: float64(members) * each, measured: members} }
	for name, tc := range map[string]struct {
		at    int32
		loads []load
		more  *metav1.Time
		fewer *metav1.Time
		want  int32
		// waits is whether it waits for fewer, and grows whether it waits for more.
		waits, grows bool
	}{
		"a new pool has the fewest":              {at: 0, loads: []load{{}}, want: 2},
		"on target":                              {at: 3, loads: []load{even(3, 70)}, want: 3},
		"a little over is left":                  {at: 3, loads: []load{even(3, 76)}, want: 3},
		"over begins to wait":                    {at: 3, loads: []load{even(3, 90)}, want: 3, grows: true},
		"over for a while, none is added":        {at: 3, loads: []load{even(3, 90)}, more: ago(29 * time.Second), want: 3, grows: true},
		"over for long enough":                   {at: 3, loads: []load{even(3, 90)}, more: ago(30 * time.Second), want: 4, grows: true},
		"no longer over forgets the wait":        {at: 3, loads: []load{even(3, 70)}, more: ago(29 * time.Second), want: 3},
		"over forgets the wait for fewer":        {at: 3, loads: []load{even(3, 90)}, fewer: ago(time.Hour), want: 3, grows: true},
		"under forgets the wait for more":        {at: 5, loads: []load{even(5, 20)}, more: ago(time.Hour), want: 5, waits: true},
		"not measured forgets the wait for more": {at: 5, loads: []load{{unknown: 5}}, more: ago(time.Hour), want: 5},
		"far over at most doubles":               {at: 2, loads: []load{even(2, 400)}, more: ago(time.Minute), want: 4, grows: true},
		"never above the most":                   {at: 6, loads: []load{even(6, 300)}, more: ago(time.Minute), want: 8, grows: true},
		"one on its way counts":                  {at: 4, loads: []load{even(3, 90)}, want: 4},
		"under begins to wait":                   {at: 5, loads: []load{even(5, 20)}, want: 5, waits: true},
		"under for long enough, one goes":        {at: 5, loads: []load{even(5, 20)}, fewer: ago(11 * time.Minute), want: 4, waits: true},
		"under for a while, none goes":           {at: 5, loads: []load{even(5, 20)}, fewer: ago(9 * time.Minute), want: 5, waits: true},
		"back on target forgets the wait":        {at: 5, loads: []load{even(5, 70)}, fewer: ago(9 * time.Minute), want: 5},
		"fewer would be over again":              {at: 2, loads: []load{even(2, 36)}, fewer: ago(time.Hour), want: 2},
		"never below the fewest":                 {at: 2, loads: []load{even(2, 0)}, fewer: ago(time.Hour), want: 2},
		"nothing measured":                       {at: 5, loads: []load{{unknown: 5}}, fewer: ago(time.Hour), want: 5},
		"one unknown, so none goes":              {at: 5, loads: []load{{used: 40, measured: 4, unknown: 1}}, fewer: ago(time.Hour), want: 5},
		"one unknown, and the rest are over":     {at: 3, loads: []load{{used: 300, measured: 2, unknown: 1}}, more: ago(time.Minute), want: 5, grows: true},
		"the metric that asks for most counts":   {at: 3, loads: []load{even(3, 10), even(3, 140)}, more: ago(time.Minute), want: 6, grows: true},
		"one metric unmeasured keeps the others": {at: 3, loads: []load{even(3, 10), {unknown: 3}}, fewer: ago(time.Hour), want: 3},
	} {
		t.Run(name, func(t *testing.T) {
			a := &v1beta1.ClusterPoolAutoscaling{MinReplicas: 2, MaxReplicas: 8}
			for range tc.loads {
				a.Metrics = append(a.Metrics, v1beta1.ClusterPoolMetric{Type: "Utilization", Resource: "cpu", Target: 70})
			}
			status := &v1beta1.ClusterPoolStatus{DesiredReplicas: tc.at, MoreSince: tc.more, FewerSince: tc.fewer}
			require.Equal(t, tc.want, size(a, status, tc.loads, now))
			require.Equal(t, tc.waits, status.FewerSince != nil)
			require.Equal(t, tc.grows, status.MoreSince != nil)
			require.Equal(t, tc.want != tc.at, status.LastScaleTime != nil)
		})
	}
}

// Each member that goes has the wait start again.
func TestSizeDownOneAtATime(t *testing.T) {
	a := &v1beta1.ClusterPoolAutoscaling{MinReplicas: 1, MaxReplicas: 8, ScaleDownAfter: &metav1.Duration{Duration: time.Minute},
		Metrics: []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 70}}}
	status, now := &v1beta1.ClusterPoolStatus{DesiredReplicas: 4}, time.Now()
	var got []int32
	for i := range 9 {
		status.DesiredReplicas = size(a, status, []load{{used: 10, measured: status.DesiredReplicas}}, now.Add(time.Duration(i)*30*time.Second))
		got = append(got, status.DesiredReplicas)
	}
	require.Equal(t, []int32{4, 4, 3, 3, 2, 2, 1, 1, 1}, got)
}

// A reading that does not last makes no cluster, and how long it has to last is the pool's to say.
func TestSizeUpAfter(t *testing.T) {
	sizes := func(after *metav1.Duration, each ...float64) []int32 {
		a := &v1beta1.ClusterPoolAutoscaling{MinReplicas: 2, MaxReplicas: 8, ScaleUpAfter: after,
			Metrics: []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 50}}}
		status, now := &v1beta1.ClusterPoolStatus{DesiredReplicas: 2}, time.Now()
		var got []int32
		for i, is := range each {
			status.DesiredReplicas = size(a, status, []load{{used: 2 * is, measured: 2}}, now.Add(time.Duration(i)*10*time.Second))
			got = append(got, status.DesiredReplicas)
		}
		return got
	}
	require.Equal(t, []int32{2, 2, 2, 2, 2}, sizes(nil, 13, 100, 13, 100, 13))
	require.Equal(t, []int32{2, 2, 2, 4, 4}, sizes(nil, 100, 100, 100, 100, 100))
	require.Equal(t, []int32{2, 4}, sizes(&metav1.Duration{Duration: 10 * time.Second}, 100, 100))
	require.Equal(t, []int32{4}, sizes(&metav1.Duration{}, 100), "at once")
}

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
	"math"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

const (
	// tolerance is how far off its target, as a part of it, an average is left alone.
	tolerance = 0.1
	// scaleUpAfter is how long more members have to be needed, unless the pool says.
	scaleUpAfter = 30 * time.Second
	// scaleDownAfter is how long fewer members have to be enough, unless the pool says.
	scaleDownAfter = 10 * time.Minute
)

// load is one metric over the members.
type load struct {
	// used is the sum of the percentages the measured members use.
	used float64
	// measured counts them.
	measured int32
	// unknown counts the members that carry load but could not be measured.
	unknown int32
}

func bound(n int32, a *v1beta1.ClusterPoolAutoscaling) int32 {
	return min(max(n, a.MinReplicas), a.MaxReplicas)
}

// size is how many members the pool should have, and notes in status what it went by. More are added once they were
// needed all the while, though no more than there are already. Fewer go one at a time, each once fewer were enough all the while.
func size(a *v1beta1.ClusterPoolAutoscaling, status *v1beta1.ClusterPoolStatus, loads []load, now time.Time) int32 {
	was := status.DesiredReplicas
	at := bound(was, a)
	want := a.MinReplicas
	status.Metrics = nil
	seen := false
	for i, m := range a.Metrics {
		l := loads[i]
		if l.measured == 0 {
			want = max(want, at)
			continue
		}
		seen = true
		average := l.used / float64(l.measured)
		status.Metrics = append(status.Metrics, v1beta1.ClusterPoolMetricStatus{Resource: m.Resource, Average: int32(math.Round(average)), Target: m.Target})
		// What is used is shared out again over the members, so one that is on its way already counts.
		n := int32(math.Min(math.Ceil(l.used/float64(m.Target)), float64(a.MaxReplicas)))
		if l.measured == at && math.Abs(average/float64(m.Target)-1) <= tolerance {
			n = at
		}
		if l.unknown > 0 {
			// One that cannot be measured may be as busy as the rest.
			n = max(n, at)
		}
		want = max(want, n)
	}
	want = bound(want, a)
	switch {
	case !seen, want == at:
		status.MoreSince, status.FewerSince = nil, nil
	case want > at:
		status.FewerSince = nil
		if lasted(&status.MoreSince, a.ScaleUpAfter, scaleUpAfter, now) {
			at = min(want, max(2*at, 1))
		}
	default:
		status.MoreSince = nil
		if lasted(&status.FewerSince, a.ScaleDownAfter, scaleDownAfter, now) {
			at--
		}
	}
	if at != was {
		status.LastScaleTime = &metav1.Time{Time: now}
	}
	return at
}

// lasted says whether what began at since, or begins now, has gone on for after, or for otherwise where that is not set. The
// wait then starts again.
func lasted(since **metav1.Time, after *metav1.Duration, otherwise time.Duration, now time.Time) bool {
	if *since == nil {
		*since = &metav1.Time{Time: now}
	}
	if now.Sub((*since).Time) < ptr.Deref(after, metav1.Duration{Duration: otherwise}).Duration {
		return false
	}
	*since = &metav1.Time{Time: now}
	return true
}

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

package operation

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestWhatKeepsAClusterForAComponentThatLeaves(t *testing.T) {
	ago := func(d time.Duration) metav1.Time { return metav1.NewTime(time.Now().Add(-d)).Rfc3339Copy() }
	const waits = "waits for Operation team/"
	for name, tc := range map[string]struct {
		op func(op *v2alpha1.Operation)
		// since is how long ago placement took db off eu, and 0 that it did not.
		since   time.Duration
		listed  bool
		refused bool
		want    string
	}{
		"nothing leaves":           {},
		"one that runs":            {op: func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseRunning }, since: time.Hour, want: waits},
		"one that has yet to run":  {op: func(*v2alpha1.Operation) {}, since: time.Hour, want: waits},
		"one for an edited app":    {op: func(*v2alpha1.Operation) {}, want: waits},
		"one that succeeded":       {op: func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseSucceeded }, since: time.Hour},
		"one that failed":          {op: func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseFailed }, since: time.Hour, want: "did not succeed"},
		"one that failed, as said": {op: func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseFailed }, listed: true, want: "did not succeed"},
		"one that was skipped": {op: func(op *v2alpha1.Operation) {
			op.Status.Phase, op.Status.Skipped = v2alpha1.OperationPhaseFailed, &v2alpha1.OperationSkipped{}
		}, since: time.Hour},
		"one that failed the time before": {op: func(op *v2alpha1.Operation) {
			op.Status.Phase, op.CreationTimestamp = v2alpha1.OperationPhaseFailed, ago(2*time.Hour)
		}, since: time.Hour},
		"one that failed, and it is back": {op: func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseFailed }},
		"one that ended as it was back": {op: func(op *v2alpha1.Operation) {
			op.Status.Phase = v2alpha1.OperationPhaseCancelled
			op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: "Application shop"}
		}, since: time.Hour},
		"one for another cluster":       {op: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"us"} }, since: time.Hour},
		"one of an earlier Application": {op: func(op *v2alpha1.Operation) { op.Spec.Removal.UID = "old" }, since: time.Hour},
		"one that can't be created":     {refused: true, want: "two templates"},
		"none yet":                      {since: 10 * time.Second, want: "component db is about to leave"},
		"none after a while":            {since: 2 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop", UID: "shop"}}
			if tc.since > 0 {
				app.Status.Placements = []common.ComponentPlacement{{Component: "db", Clusters: []string{"us"}, Leaving: []string{"eu"}, LeavingSince: map[string]metav1.Time{"eu": ago(tc.since)}}}
			}
			b := fake.NewClientBuilder().WithScheme(velacommon.Scheme)
			if tc.op != nil {
				op := NewLeaving("backup", app, Left{Component: "db", Cluster: "eu", Is: v2alpha1.OperationLeavingComponent{Type: "webservice", Revision: "shop-v1"}}, 0)
				op.CreationTimestamp = ago(30 * time.Minute)
				tc.op(op)
				b = b.WithObjects(op)
				if tc.listed {
					app.Status.Leaving = []common.LeavingComponent{{Component: "db", Cluster: "eu", Operation: op.Name, State: common.LeavingFailed}}
				}
			}
			if tc.refused {
				app.Status.Leaving = []common.LeavingComponent{{Component: "db", Cluster: "us", State: common.LeavingRefused, Message: "elsewhere"},
					{Component: "db", Cluster: "eu", State: common.LeavingRefused, Message: "two templates"}}
			}
			got, err := LeavingWaits(context.Background(), b.Build(), app, "eu")
			require.NoError(t, err)
			if tc.want == "" {
				require.Empty(t, got)
				return
			}
			require.Contains(t, got, tc.want)
		})
	}
}

func TestOneThatWaitsIsFoundAmongThoseThatDoNot(t *testing.T) {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop", UID: "shop"}}
	since := metav1.NewTime(time.Now().Add(-time.Hour)).Rfc3339Copy()
	for _, c := range []string{"db", "web"} {
		app.Status.Placements = append(app.Status.Placements, common.ComponentPlacement{Component: c, Leaving: []string{"eu"}, LeavingSince: map[string]metav1.Time{"eu": since}})
	}
	for _, waits := range []string{"db", "web"} {
		b := fake.NewClientBuilder().WithScheme(velacommon.Scheme)
		for _, c := range []string{"db", "web"} {
			op := NewLeaving("backup", app, Left{Component: c, Cluster: "eu"}, 0)
			op.CreationTimestamp = metav1.Now()
			if c != waits {
				op.Status.Phase = v2alpha1.OperationPhaseSucceeded
			}
			b = b.WithObjects(op)
		}
		got, err := LeavingWaits(context.Background(), b.Build(), app, "eu")
		require.NoError(t, err)
		require.Contains(t, got, "remove-shop-"+waits)
	}
}

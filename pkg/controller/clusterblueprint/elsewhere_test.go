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

package clusterblueprint

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestApplicationsArePlacedAgainOnceTheirClusterIsGivenUp(t *testing.T) {
	ctx := context.Background()
	ago := func(d time.Duration) metav1.Time { return metav1.NewTime(time.Now().Add(-d).Truncate(time.Second)) }
	for name, tc := range map[string]struct {
		quiet, ran time.Duration
		again      bool
		within     time.Duration
	}{
		"given up":                {quiet: 6 * time.Minute, ran: time.Hour, again: true, within: lookAgain},
		"about to be":             {quiet: 5*time.Minute - 20*time.Second, ran: time.Hour, within: 21 * time.Second},
		"not for a while":         {quiet: time.Minute, ran: time.Hour, within: lookAgain},
		"placed again already":    {quiet: 10 * time.Minute, ran: time.Minute, within: lookAgain},
		"the cluster answers now": {ran: time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			a := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "a"}}
			if tc.quiet > 0 {
				since := ago(tc.quiet)
				a.Status.UnansweredSince = &since
			}
			b := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "b"}, Status: v1beta1.SpokeClusterStatus{
				Connection: v1beta1.ConnectionStateConnected, Health: &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}}}
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "website"},
				Spec: v1beta1.ApplicationSpec{Policies: []v1beta1.AppPolicy{{Name: "prod", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(`{"clusterLabelSelector":{"env":"prod"},"maxClusters":1}`)}}}},
				Status: common.AppStatus{Workflow: &common.WorkflowStatus{Finished: true, StartTime: ago(tc.ran)},
					Placements: []common.ComponentPlacement{{Component: "web", Topology: "prod", Clusters: []string{"a"}, Suitable: []string{"a", "b"}, WithoutData: []string{"a"}}}}}
			cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithStatusSubresource(app).WithObjects(a, b, app).Build()

			got, err := (&Elsewhere{Client: cli}).Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(a)})
			require.NoError(t, err)
			require.LessOrEqual(t, got.RequeueAfter, tc.within)
			require.Equal(t, tc.within > 0, got.RequeueAfter > 0)
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), app))
			require.Equal(t, tc.again, app.Status.Workflow == nil)
		})
	}
}

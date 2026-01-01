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

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestApplicationsFollowTheirClusters(t *testing.T) {
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	ctx := context.Background()
	cluster := func(name, env string) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: types.DefaultKubeVelaNS,
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "env": env}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}}
	}
	spoke := func(name string, connection v1beta1.ConnectionState, annotations ...string) *v1beta1.SpokeCluster {
		sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}, Status: v1beta1.SpokeClusterStatus{Connection: connection}}
		if annotations != nil {
			sc.Labels, sc.Annotations = map[string]string{v1beta1.LabelClusterPool: "web"}, map[string]string{}
			for _, a := range annotations {
				sc.Annotations[a] = "2026-12-29T00:00:00Z"
			}
		}
		return sc
	}
	const up = v1beta1.ConnectionStateConnected
	project := func(prod ...string) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "shop"}, Status: v1alpha1.ProjectStatus{
			Phase: v1alpha1.NamespaceReady, Namespace: "shop",
			Environments: []v1alpha1.EnvironmentStatus{{Name: "prod", Phase: v1alpha1.NamespaceReady, Destinations: prod}},
			Targets:      []v1alpha1.TargetStatus{{Name: "eu", Destinations: prod}}}}
	}
	const byLabel, byEnvironment, byTarget = `{"clusterLabelSelector":{"env":"prod"}}`, `{"environment":"prod"}`, `{"targets":["eu"]}`
	a, b := cluster("a", "prod"), cluster("b", "prod")

	for name, tc := range map[string]struct {
		topology string
		came     []string
		none     bool // nothing recorded
		running  bool
		objects  []client.Object
		again    bool
	}{
		"nothing changed":                       {topology: byLabel, came: []string{"a", "b"}, objects: []client.Object{a, b}},
		"a cluster joined":                      {topology: byLabel, came: []string{"a"}, objects: []client.Object{a, b, spoke("b", up)}, again: true},
		"one joined without a SpokeCluster":     {topology: byLabel, came: []string{"a"}, objects: []client.Object{a, b}, again: true},
		"one joined that isn't ready":           {topology: byLabel, came: []string{"a"}, objects: []client.Object{a, b, spoke("b", v1beta1.ConnectionStateDisconnected)}},
		"one is gone":                           {topology: byLabel, came: []string{"a", "b"}, objects: []client.Object{a}, again: true},
		"one lost its label":                    {topology: byLabel, came: []string{"a", "b"}, objects: []client.Object{a, cluster("b", "dev"), spoke("b", up)}, again: true},
		"all did":                               {topology: byLabel, came: []string{"a"}, objects: []client.Object{cluster("a", "dev")}},
		"deployed before this was recorded":     {topology: byLabel, none: true, objects: []client.Object{a, b}},
		"its workflow runs":                     {topology: byLabel, came: []string{"a"}, running: true, objects: []client.Object{a, b}},
		"its pool is about to open it":          {topology: byLabel, came: []string{"a"}, objects: []client.Object{a, b, spoke("b", up, "other")}},
		"its pool opened it":                    {topology: byLabel, came: []string{"a"}, objects: []client.Object{a, b, spoke("b", up, v1beta1.AnnotationPoolMemberPlaced)}, again: true},
		"its pool takes it out":                 {topology: byLabel, came: []string{"a", "b"}, objects: []client.Object{a, cluster("b", "dev"), spoke("b", up, v1beta1.AnnotationPoolMemberPlaced, v1beta1.AnnotationPoolMemberLeaving)}},
		"an environment came to another":        {topology: byEnvironment, came: []string{"a/shop-prod"}, objects: []client.Object{a, b, project("a/shop-prod", "b/shop-prod")}, again: true},
		"an environment stays as it is":         {topology: byEnvironment, came: []string{"a/shop-prod"}, objects: []client.Object{a, b, project("a/shop-prod")}},
		"a target left one":                     {topology: byTarget, came: []string{"a/shop", "b/shop"}, objects: []client.Object{a, b, project("a/shop")}, again: true},
		"a target of a pool's cluster to leave": {topology: byTarget, came: []string{"a/shop", "b/shop"}, objects: []client.Object{a, b, project("a/shop"), spoke("b", up, v1beta1.AnnotationPoolMemberLeaving)}, again: true},
	} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "website"},
				Spec:   v1beta1.ApplicationSpec{Policies: []v1beta1.AppPolicy{{Name: "where", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(tc.topology)}}}},
				Status: common.AppStatus{Workflow: &common.WorkflowStatus{Finished: !tc.running, StartTime: metav1.NewTime(time.Now().Add(-time.Hour))}}}
			if !tc.none {
				app.Status.Topologies = []common.TopologyPlaces{{Name: "where", Places: tc.came}}
			}
			var objects []client.Object
			for _, o := range tc.objects {
				objects = append(objects, o.DeepCopyObject().(client.Object))
			}
			cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithStatusSubresource(app).WithObjects(app).WithObjects(objects...).Build()

			got, err := (&Follower{Client: cli}).Reconcile(ctx, reconcile.Request{})
			require.NoError(t, err)
			require.Equal(t, tc.running, got.RequeueAfter > 0, "it is looked at again once its workflow may be over")
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), app))
			require.Equal(t, tc.again, app.Status.Workflow == nil)
			require.Nil(t, app.Status.WorkflowRestartScheduledAt)
		})
	}

	t.Run("what it looks at", func(t *testing.T) {
		require.True(t, clusterChanges.Create(event.CreateEvent{Object: a}))
		require.False(t, clusterChanges.Create(event.CreateEvent{Object: &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: types.DefaultKubeVelaNS, Name: "password"}}}))
		require.True(t, clusterChanges.Update(event.UpdateEvent{ObjectOld: a, ObjectNew: cluster("a", "dev")}))
		rotated := cluster("a", "prod")
		rotated.Data["token"] = []byte("new")
		require.False(t, clusterChanges.Update(event.UpdateEvent{ObjectOld: a, ObjectNew: rotated}), "a credential is no reason")
		require.True(t, getsReady.Update(event.UpdateEvent{ObjectOld: spoke("b", v1beta1.ConnectionStateDisconnected), ObjectNew: spoke("b", up)}))
		require.False(t, getsReady.Update(event.UpdateEvent{ObjectOld: spoke("b", up), ObjectNew: spoke("b", v1beta1.ConnectionStateDisconnected)}))
		require.True(t, projectChanges.Update(event.UpdateEvent{ObjectOld: project("a/x"), ObjectNew: project("a/x", "b/x")}))
		require.False(t, projectChanges.Update(event.UpdateEvent{ObjectOld: project("a/x"), ObjectNew: project("a/x")}))
	})
}

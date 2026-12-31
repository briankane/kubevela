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

package minclusters

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestKeep(t *testing.T) {
	spoke := func(name string, health string, annotations map[string]string) *v1beta1.SpokeCluster {
		return &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name, Annotations: annotations},
			Status: v1beta1.SpokeClusterStatus{Connection: v1beta1.ConnectionStateConnected, Health: &v1beta1.SpokeClusterHealth{Status: health}}}
	}
	app := func(name string, least int, clusters ...string) *v1beta1.Application {
		a := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: name}}
		a.Status.Placements = []apicommon.ComponentPlacement{{Component: "website", Topology: "prod", MinClusters: least, Clusters: clusters}}
		return a
	}
	mayMove := app("a", 1, "x")
	mayMove.Status.Placements[0].Suitable = []string{"x", "y"}
	stuck := app("a", 1, "x")
	stuck.Status.Placements[0].Suitable = []string{"x", "sick"}
	plain := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "plain", Namespace: types.DefaultKubeVelaNS,
		Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}},
		Data: map[string][]byte{"endpoint": []byte("https://plain")}}
	leaving := map[string]string{v1beta1.AnnotationPoolMemberLeaving: "2026-12-28T00:00:00Z"}
	breaks := map[string]string{v1beta1.AnnotationBreakRequirements: "true"}
	for name, c := range map[string]struct {
		app     *v1beta1.Application
		cluster string
		gone    string
		want    string
	}{
		"enough without it":                    {app: app("a", 1, "x", "y"), cluster: "x"},
		"not enough":                           {app: app("a", 2, "x", "y"), cluster: "x", want: "component website of shop/a needs 2 clusters"},
		"one":                                  {app: app("a", 1, "x"), cluster: "x", want: "component website of shop/a needs 1 cluster"},
		"it is not on it":                      {app: app("a", 2, "x", "y"), cluster: "plain"},
		"another that is sick doesn't count":   {app: app("a", 1, "x", "sick"), cluster: "x", want: "component website of shop/a needs 1 cluster"},
		"another on its way out doesn't count": {app: app("a", 1, "x", "leaving"), cluster: "x", want: "component website of shop/a needs 1 cluster"},
		"one with no SpokeCluster counts":      {app: app("a", 1, "x", "plain"), cluster: "x"},
		"one that is gone doesn't count":       {app: app("a", 1, "x", "gone"), cluster: "x", want: "component website of shop/a needs 1 cluster"},
		"the hub counts":                       {app: app("a", 1, "x", "local"), cluster: "x"},
		"one that is sick may go":              {app: app("a", 2, "x", "sick"), cluster: "sick"},
		"it can go to another":                 {app: mayMove, cluster: "x"},
		"it can't, as that one is sick":        {app: stuck, cluster: "x", want: "component website of shop/a needs 1 cluster"},
		"one picked before it doesn't count":   {app: app("a", 1, "x", "y"), cluster: "x", gone: "y", want: "component website of shop/a needs 1 cluster"},
	} {
		t.Run(name, func(t *testing.T) {
			cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(c.app, spoke("x", v1beta1.SpokeHealthy, nil),
				spoke("y", v1beta1.SpokeHealthy, nil), spoke("sick", v1beta1.SpokeDegraded, nil), spoke("leaving", v1beta1.SpokeHealthy, leaving), plain).Build()
			f, err := Load(context.Background(), cli, cli)
			require.NoError(t, err)
			if c.gone != "" {
				f.Gone(c.gone)
			}
			require.Equal(t, c.want, Says(f.Keep(c.cluster)))
		})
	}

	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(app("a", 1, "x"), spoke("x", v1beta1.SpokeHealthy, nil)).Build()
	warns, err := AdmitDelete(context.Background(), cli, spoke("x", v1beta1.SpokeHealthy, nil))
	require.ErrorContains(t, err, "deleting SpokeCluster x leaves too few clusters: component website of shop/a needs 1 cluster. Annotate it with")
	require.Empty(t, warns)
	warns, err = AdmitDelete(context.Background(), cli, spoke("x", v1beta1.SpokeHealthy, breaks))
	require.NoError(t, err)
	require.Len(t, warns, 1)
}

func TestReady(t *testing.T) {
	sc := func(change func(*v1beta1.SpokeCluster)) *v1beta1.SpokeCluster {
		out := &v1beta1.SpokeCluster{Status: v1beta1.SpokeClusterStatus{Connection: v1beta1.ConnectionStateConnected}}
		change(out)
		return out
	}
	ref := &v1beta1.BlueprintReference{Name: "web"}
	require.True(t, Ready(sc(func(*v1beta1.SpokeCluster) {})), "without a blueprint, there is only the connection to go by")
	require.False(t, Ready(sc(func(c *v1beta1.SpokeCluster) { c.Status.Connection = v1beta1.ConnectionStateDisconnected })))
	require.False(t, Ready(sc(func(c *v1beta1.SpokeCluster) { c.Spec.BlueprintRef = ref })), "its blueprint isn't on it yet")
	require.False(t, Ready(sc(func(c *v1beta1.SpokeCluster) { c.Status.AssignedBlueprint = ref })))
	require.True(t, Ready(sc(func(c *v1beta1.SpokeCluster) {
		c.Spec.BlueprintRef, c.Status.Health = ref, &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
	})))
}

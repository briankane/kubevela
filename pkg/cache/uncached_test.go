/*
Copyright 2023 The KubeVela Authors.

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

package cache

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestAClientWithNoCacheListsByLabelWhatTheCacheListsByIndex(t *testing.T) {
	ctx := context.Background()
	of := func(ns, app, name string) metav1.ObjectMeta {
		return metav1.ObjectMeta{Name: name, Labels: map[string]string{oam.LabelAppName: app, oam.LabelAppNamespace: ns, "colour": name}}
	}
	revision := func(ns, app, name string) *v1beta1.ApplicationRevision {
		rev := &v1beta1.ApplicationRevision{ObjectMeta: of(ns, app, name)}
		rev.Namespace = ns
		return rev
	}
	asked := client.ListOptions{}
	cli := WithoutIndexes(interceptor.NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1beta1.ResourceTracker{ObjectMeta: of("team", "shop", "mine")}, &v1beta1.ResourceTracker{ObjectMeta: of("other", "shop", "theirs")},
		&v1beta1.ResourceTracker{ObjectMeta: of("team", "bank", "bank")}, revision("team", "shop", "shop-v1"), revision("other", "shop", "shop-v2")).Build(),
		interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			asked = client.ListOptions{}
			asked.ApplyOptions(opts)
			return c.List(ctx, list, opts...)
		}}))
	index := client.MatchingFields{AppIndex: "team/shop"}

	rts := &v1beta1.ResourceTrackerList{}
	require.NoError(t, cli.List(ctx, rts, index))
	require.Len(t, rts.Items, 1)
	require.Equal(t, "mine", rts.Items[0].Name)

	revs := &v1beta1.ApplicationRevisionList{}
	require.NoError(t, cli.List(ctx, revs, index))
	require.Len(t, revs.Items, 1)
	require.Equal(t, "shop-v1", revs.Items[0].Name)

	require.NoError(t, cli.List(ctx, rts, index, client.MatchingLabels{"colour": "another"}, client.Limit(5)))
	require.Empty(t, rts.Items, "the labels asked for still count")
	require.Equal(t, int64(5), asked.Limit)

	require.NoError(t, cli.List(ctx, &v1beta1.ApplicationList{}, client.InNamespace("team")))
	require.Equal(t, client.ListOptions{Namespace: "team"}, asked, "any other list is asked for as it was")
	require.Error(t, cli.List(ctx, &v1beta1.ApplicationList{}, index), "Applications have no such index")
}

func TestPastTheCacheIsStillTheClusterAskedFor(t *testing.T) {
	named := func(name string) client.Client {
		return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "db", Labels: map[string]string{"in": name}}}).Build()
	}
	// A client reads another cluster past its cache itself. The API reader has only the hub.
	cli := PastCache(named("client"), named("live"))
	for cluster, want := range map[string]string{"": "live", multicluster.ClusterLocalName: "live", "eu": "client"} {
		ctx := context.Background()
		if cluster != "" {
			ctx = multicluster.ContextWithClusterName(ctx, cluster)
		}
		cm, all := &corev1.ConfigMap{}, &corev1.ConfigMapList{}
		require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "team", Name: "db"}, cm))
		require.Equal(t, want, cm.Labels["in"], cluster)
		require.NoError(t, cli.List(ctx, all))
		require.Equal(t, want, all.Items[0].Labels["in"], cluster)
	}
}

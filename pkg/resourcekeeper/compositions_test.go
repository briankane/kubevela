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

package resourcekeeper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestCompositionsLiveOnTheRootTracker(t *testing.T) {
	ctx := context.Background()
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "default", Generation: 1}}
	rk, err := newAppKeeper(ctx, cli, app, Policies{})
	require.NoError(t, err)
	store := rk.Compositions()
	require.Empty(t, store.List())
	require.Nil(t, store.Get("db", "local"))

	// The first save makes the root tracker.
	require.NoError(t, store.Save(ctx, &v1beta1.CompositionEntry{Path: "db", Cluster: "local", Type: "dbaas-database", Settled: true}))
	require.NoError(t, store.Save(ctx, &v1beta1.CompositionEntry{Path: "db", Cluster: "east", Type: "dbaas-database"}))
	require.NoError(t, store.Save(ctx, &v1beta1.CompositionEntry{Path: "db", Cluster: "local", Type: "dbaas-database", InputHash: "h2"}))

	// Another keeper, as the next reconcile makes, reads them back from the
	// tracker itself.
	rk2, err := newAppKeeper(ctx, cli, app, Policies{})
	require.NoError(t, err)
	got := rk2.Compositions().Get("db", "local")
	require.NotNil(t, got)
	require.Equal(t, "h2", got.InputHash)
	require.Len(t, rk2.Compositions().List(), 2)

	// A copy: changing it changes nothing kept.
	got.InputHash = "changed"
	require.Equal(t, "h2", rk2.Compositions().Get("db", "local").InputHash)

	require.NoError(t, rk2.Compositions().Remove(ctx, "db", "east"))
	rts := &v1beta1.ResourceTrackerList{}
	require.NoError(t, cli.List(ctx, rts, client.MatchingLabels{"app.oam.dev/name": "app"}))
	var root *v1beta1.ResourceTracker
	for i := range rts.Items {
		if rts.Items[i].Spec.Type == v1beta1.ResourceTrackerTypeRoot {
			root = &rts.Items[i]
		}
	}
	require.NotNil(t, root)
	require.Len(t, root.Spec.Compositions, 1)
	require.Equal(t, "local", root.Spec.Compositions[0].Cluster)
}

// The hub is one place whether an entry names it or not: an entry recorded
// with no cluster is found as local and replaced, never kept beside it.
func TestTheHubIsOnePlaceOnTheTracker(t *testing.T) {
	ctx := context.Background()
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "default", Generation: 1}}
	rk, err := newAppKeeper(ctx, cli, app, Policies{})
	require.NoError(t, err)
	store := rk.Compositions()
	require.NoError(t, store.Save(ctx, &v1beta1.CompositionEntry{Path: "db", Type: "dbaas-database", InputHash: "h1"}))

	got := store.Get("db", "local")
	require.NotNil(t, got)
	require.Equal(t, "local", got.Cluster)
	require.Equal(t, "local", store.List()[0].Cluster)

	require.NoError(t, store.Save(ctx, &v1beta1.CompositionEntry{Path: "db", Cluster: "local", Type: "dbaas-database", InputHash: "h2"}))
	require.Len(t, store.List(), 1)
	require.Equal(t, "h2", store.Get("db", "").InputHash)

	require.NoError(t, store.Remove(ctx, "db", ""))
	require.Empty(t, store.List())
}

// The Application's requester may not write trackers, so what a composition records is written as the keeper.
func TestACompositionIsRecordedAsTheKeeper(t *testing.T) {
	ctx := request.WithUser(context.Background(), &user.DefaultInfo{Name: "system:serviceaccount:payments-api:vela-project"})
	var as []string
	note := func(ctx context.Context) {
		if u, ok := request.UserFrom(ctx); ok && u != nil {
			as = append(as, u.GetName())
		}
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			note(ctx)
			return c.Create(ctx, o, opts...)
		},
		Patch: func(ctx context.Context, c client.WithWatch, o client.Object, p client.Patch, opts ...client.PatchOption) error {
			note(ctx)
			return c.Patch(ctx, o, p, opts...)
		},
	}).Build()
	rk, err := newAppKeeper(ctx, cli, &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "payments-api", Generation: 1}}, Policies{})
	require.NoError(t, err)
	require.NoError(t, rk.Compositions().Save(ctx, &v1beta1.CompositionEntry{Path: "db", Cluster: "local", Type: "db"}))
	require.NoError(t, rk.Compositions().Remove(ctx, "db", "local"))
	definitions := rk.Compositions().(CompositionDefinitionStore)
	require.NoError(t, definitions.SaveDefinition(ctx, &v1beta1.CompositionDefinition{Definition: "vela-system/db", Revision: "1", Template: "parameter: {}"}))
	require.NoError(t, definitions.PruneDefinitions(ctx, func(v1beta1.CompositionDefinition) bool { return false }))
	require.Empty(t, as)
}

func TestWhatACompositionWasIsKeptBesideWhatItIs(t *testing.T) {
	ctx := context.Background()
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "default", Generation: 1}}
	keeper := func() CompositionStore {
		rk, err := newAppKeeper(ctx, cli, app, Policies{})
		require.NoError(t, err)
		return rk.Compositions()
	}
	store := keeper()
	failing := metav1.Now()
	for _, e := range []v1beta1.CompositionEntry{{Path: "db", Type: "old", Settled: true, DeleteFailingSince: &failing}, {Path: "db/part", Cluster: "local", Type: "p"},
		{Path: "db", Cluster: "east", Type: "old"}, {Path: "db-2", Cluster: "local", Type: "old"}} {
		require.NoError(t, store.Save(ctx, &e))
	}
	require.NoError(t, store.Retire(ctx, "db", "local", "", "old"))
	require.NoError(t, store.Save(ctx, &v1beta1.CompositionEntry{Path: "db", Cluster: "local", Type: "new"}))

	store = keeper()
	require.Equal(t, "new", store.Get("db", "").Type)
	require.Nil(t, store.Get("db/part", "local"))
	require.Len(t, store.List(), 3)
	retired := store.Retired()
	require.Len(t, retired, 2)
	require.Equal(t, "old", retired[1].Retired)

	require.NoError(t, store.Drop(ctx, &retired[1]))
	require.NoError(t, store.Remove(ctx, "db", "local"))
	require.NoError(t, store.Retire(ctx, "db", "local", "old", ""))
	store = keeper()
	require.Empty(t, store.Retired())
	back := store.Get("db", "local")
	require.Equal(t, "old", back.Type)
	require.False(t, back.Settled, "it is run again")
	require.Nil(t, back.DeleteFailingSince)
}

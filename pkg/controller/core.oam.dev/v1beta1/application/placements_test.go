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

package application

import (
	"context"
	"testing"
	"time"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/minclusters"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestPlacementsAreReported(t *testing.T) {
	af := &appfile.Appfile{
		Components: []common.ApplicationComponent{{Name: "website"}, {Name: "worker"}},
		Policies:   []v1beta1.AppPolicy{{Name: "prod"}, {Name: "dev"}},
	}
	on := func(component, topology string, least int, clusters ...string) common.ComponentPlacement {
		return common.ComponentPlacement{Component: component, Topology: topology, MinClusters: least, Clusters: clusters}
	}
	status := &common.AppStatus{}
	report := func(run ...recordedPlacement) corev1.ConditionStatus {
		h := &AppHandler{}
		for _, r := range run {
			h.placements.record(r.topologies, r.components, r.at)
		}
		h.reportPlacements(af, status)
		return status.GetCondition(enoughClustersCondition).Status
	}
	both := []string{"website", "worker"}

	require.Equal(t, corev1.ConditionUnknown, report(), "nothing is counted")
	require.Nil(t, status.Placements)

	require.Equal(t, corev1.ConditionFalse, report(
		recordedPlacement{[]string{"prod"}, both, []common.ComponentPlacement{on("website", "prod", 2, "a"), on("worker", "prod", 1, "a")}},
		recordedPlacement{[]string{"dev"}, both, []common.ComponentPlacement{on("website", "dev", 1, "d")}}))
	require.Equal(t, "website: 1 of 2 clusters", status.GetCondition(enoughClustersCondition).Message)
	require.Equal(t, []common.ComponentPlacement{on("website", "dev", 1, "d"), on("website", "prod", 2, "a"), on("worker", "prod", 1, "a")}, status.Placements)

	require.Equal(t, corev1.ConditionFalse, report(), "a reconcile with no deploy step keeps what is there")
	require.Len(t, status.Placements, 3)

	require.Equal(t, corev1.ConditionTrue, report(recordedPlacement{[]string{"prod"}, []string{"website"}, []common.ComponentPlacement{on("website", "prod", 2, "a", "b")}}))
	require.Len(t, status.Placements, 3, "worker was not in that step")

	report(recordedPlacement{[]string{"dev"}, both, nil})
	require.Len(t, status.Placements, 2, "dev counts nothing any more")

	af.Components = af.Components[:1]
	report()
	require.Equal(t, []common.ComponentPlacement{on("website", "prod", 2, "a", "b")}, status.Placements)
	af.Policies = nil
	report()
	require.Nil(t, status.Placements)
}

func TestWhereTopologiesCameToIsReported(t *testing.T) {
	topology := func(name string) v1beta1.AppPolicy { return v1beta1.AppPolicy{Name: name, Type: "topology"} }
	af := &appfile.Appfile{Policies: []v1beta1.AppPolicy{topology("prod"), topology("dev")}}
	status := &common.AppStatus{}
	report := func(came ...common.TopologyPlaces) []common.TopologyPlaces {
		h := &AppHandler{}
		applicationPlacements{h}.Came(came)
		h.reportPlacements(af, status)
		return status.Topologies
	}
	prod, dev := common.TopologyPlaces{Name: "prod", Places: []string{"a", "b"}}, common.TopologyPlaces{Name: "dev", Places: []string{"d"}}
	require.Empty(t, report())
	require.Equal(t, []common.TopologyPlaces{dev, prod}, report(prod, dev))
	require.Equal(t, []common.TopologyPlaces{dev, prod}, report(), "a reconcile with no deploy step keeps what is there")
	prod.Places = []string{"a"}
	require.Equal(t, []common.TopologyPlaces{dev, prod}, report(prod))
	af.Policies = af.Policies[:1]
	require.Equal(t, []common.TopologyPlaces{prod}, report())
}

// A cluster that a component was counted on can be deleted once its topology names another.
func TestPlacementsThatEndAreNotKeptInTheStoredStatus(t *testing.T) {
	ctx := context.Background()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "default"}}
	app.Status.Placements = []common.ComponentPlacement{{Component: "db", Topology: "prod", Clusters: []string{"a"}, MinClusters: 1}}
	app.Status.Topologies = []common.TopologyPlaces{{Name: "prod", Places: []string{"a"}}}
	app.Status.ReadPlaces = []common.ComponentPlaces{{Component: "db", Places: []common.ComponentPlace{{Cluster: "a", Namespace: "default"}}}}
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "vela-system"}}
	sc.Status.Connection = v1beta1.ConnectionStateConnected
	cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(app, sc).WithStatusSubresource(app, sc).Build()
	_, err := minclusters.AdmitDelete(ctx, cli, sc)
	require.ErrorContains(t, err, "too few clusters")

	read := func() *v1beta1.Application {
		got := &v1beta1.Application{}
		require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), got))
		return got
	}
	now := read()
	af := &appfile.Appfile{Components: []common.ApplicationComponent{{Name: "db"}}, Policies: []v1beta1.AppPolicy{{Name: "prod", Type: "topology"}}}
	h := &AppHandler{app: now}
	h.placements.record([]string{"prod"}, []string{"db"}, nil)
	h.reportPlacements(af, &now.Status)
	require.Empty(t, now.Status.Placements)
	r := &Reconciler{Client: cli, APIReader: cli}
	require.NoError(t, r.patchStatus(withOriginalApp(ctx, read()), now, common.ApplicationRunning))
	require.Empty(t, read().Status.Placements)
	_, err = minclusters.AdmitDelete(ctx, cli, sc)
	require.NoError(t, err)

	now = read()
	require.NotEmpty(t, now.Status.Topologies)
	now.Status.Topologies = nil
	require.NoError(t, r.patchStatus(withOriginalApp(ctx, read()), now, common.ApplicationRunning))
	require.Empty(t, read().Status.Topologies)
	now = read()
	require.NotEmpty(t, now.Status.ReadPlaces)
	now.Status.ReadPlaces = nil
	require.NoError(t, r.patchStatus(withOriginalApp(ctx, read()), now, common.ApplicationRunning))
	require.Empty(t, read().Status.ReadPlaces)

	// One that came and went within a reconcile.
	now = read()
	inOne := withOriginalApp(ctx, now)
	now.Status.Placements = app.Status.Placements
	require.NoError(t, r.patchStatus(inOne, now, common.ApplicationRunning))
	require.Len(t, read().Status.Placements, 1)
	now.Status.Placements = nil
	require.NoError(t, r.patchStatus(inOne, now, common.ApplicationRunning))
	require.Empty(t, read().Status.Placements)
}

// leavingKeeper has what it is given, and deletes it from cli.
type leavingKeeper struct {
	resourcekeeper.ResourceKeeper
	cli     client.Client
	managed map[string][]v1beta1.ManagedResource
	deleted []string
	// composed are the compositions it has.
	composed *composition.MemoryStore
}

func (k *leavingKeeper) Compositions() resourcekeeper.CompositionStore {
	if k.composed == nil {
		k.composed = composition.NewMemoryStore()
	}
	return k.composed
}

func (k *leavingKeeper) RecordedComponentResources(component string) []v1beta1.ManagedResource {
	return k.managed[component]
}

func (k *leavingKeeper) Delete(ctx context.Context, all []*unstructured.Unstructured, _ ...resourcekeeper.DeleteOption) error {
	for _, o := range all {
		k.deleted = append(k.deleted, oam.GetCluster(o)+"/"+o.GetName())
		if err := k.cli.Delete(ctx, o); err != nil {
			return err
		}
	}
	return nil
}

func TestAComponentLeavesItsClusters(t *testing.T) {
	multicluster.ClusterGatewaySecretNamespace = "vela-system"
	ctx := context.Background()
	objects := []client.Object{}
	for _, name := range []string{"a", "b"} {
		objects = append(objects, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system",
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}}, Data: map[string][]byte{"endpoint": []byte("https://" + name)}})
	}
	on := func(name, cluster string, skip bool) v1beta1.ManagedResource {
		objects = append(objects, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: name}})
		return v1beta1.ManagedResource{SkipGC: skip, ClusterObjectReference: common.ClusterObjectReference{Cluster: cluster,
			ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: "ConfigMap", Namespace: "shop", Name: name}}}
	}
	keeper := &leavingKeeper{managed: map[string][]v1beta1.ManagedResource{
		"db":  {on("db-a", "a", false), on("db-a-kept", "a", true), on("db-b", "b", false)},
		"web": {on("web-a", "a", false)},
	}}
	keeper.cli = fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(objects...).Build()
	h := &AppHandler{Client: keeper.cli, resourceKeeper: keeper, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop"}}}
	h.app.Status.Placements = []common.ComponentPlacement{{Component: "db", Topology: "prod", Clusters: []string{"a"}, Leaving: []string{"gone"}}}
	af := &appfile.Appfile{Components: []common.ApplicationComponent{{Name: "db"}}, Policies: []v1beta1.AppPolicy{{Name: "prod", Type: "topology"}}}

	applicationPlacements{h}.Record([]string{"prod"}, []string{"db"}, []common.ComponentPlacement{{Component: "db", Topology: "prod", Clusters: []string{"b"}}})
	require.Equal(t, []string{"a", "gone"}, applicationPlacements{h}.Was()[0].Leaving)
	h.reportPlacements(af, &h.app.Status)
	require.Equal(t, []string{"a", "gone"}, h.app.Status.Placements[0].Leaving)

	h.services = []common.ApplicationComponentStatus{{Name: "db", Cluster: "a"}}
	h.frees = func(v1beta1.ManagedResource) bool { return true }
	still, err := h.leaveClusters(ctx, af, &h.app.Status)
	require.NoError(t, err)
	require.False(t, still)
	require.Empty(t, keeper.deleted, "this run had something else put it there")
	require.Equal(t, []string{"a"}, h.app.Status.Placements[0].Leaving, "there is nothing to wait for of a cluster that is gone")

	h.services = nil
	still, err = h.leaveClusters(ctx, af, &h.app.Status)
	require.NoError(t, err)
	require.True(t, still)
	require.Equal(t, []string{"a/db-a"}, keeper.deleted, "web, what is never removed, and what is on b stay")

	still, err = h.leaveClusters(ctx, af, &h.app.Status)
	require.NoError(t, err)
	require.False(t, still)
	require.Empty(t, h.app.Status.Placements[0].Leaving)

	// Another topology has it on a all the same.
	h.app.Status.Placements[0].Leaving = []string{"a"}
	af.Policies = append(af.Policies, v1beta1.AppPolicy{Name: "more", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(`{"clusters":["a"]}`)}})
	keeper.managed["db"] = keeper.managed["web"]
	still, err = h.leaveClusters(ctx, af, &h.app.Status)
	require.NoError(t, err)
	require.False(t, still)
	require.Equal(t, []string{"a/db-a"}, keeper.deleted)
}

func TestMayLeave(t *testing.T) {
	a := applicationPlacements{&AppHandler{app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{oam.AnnotationMoveOff: "db/a, web/b"}}}}}
	require.True(t, a.MayLeave("db", "a"))
	require.True(t, a.MayLeave("web", "b"))
	require.False(t, a.MayLeave("db", "b"))
	a.h.app.Annotations = nil
	require.False(t, a.MayLeave("db", "a"))
}

func TestWhereAComponentHasNoData(t *testing.T) {
	ctx := context.Background()
	quiet := metav1.Now()
	claim := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}
	for name, tc := range map[string]struct {
		topology    string
		ended       time.Duration
		was, want   []string
		quiet, data bool
		again       time.Duration
	}{
		"none is there":                 {ended: time.Hour, want: []string{"a"}},
		"some is":                       {ended: time.Hour, was: []string{"a"}, data: true},
		"it is too soon to tell":        {ended: time.Second, again: settled - time.Second},
		"too soon, and it stays anyway": {ended: time.Second, topology: `{"clusterLabelSelector":{"env":"prod"},"maxClusters":1,"startElsewhereAfter":"never"}`},
		"a cluster that doesn't answer": {ended: time.Hour, quiet: true},
		"the same, seen to have none":   {ended: time.Hour, quiet: true, was: []string{"a"}, want: []string{"a"}},
		"one that stays anyway":         {ended: time.Hour, was: []string{"a"}, topology: `{"clusterLabelSelector":{"env":"prod"},"maxClusters":1,"startElsewhereAfter":"never"}`},
	} {
		t.Run(name, func(t *testing.T) {
			sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "a"}}
			if tc.quiet {
				sc.Status.UnansweredSince = &quiet
			}
			objects := []client.Object{sc}
			if tc.data {
				objects = append(objects, claim.DeepCopy())
			}
			if tc.topology == "" {
				tc.topology = `{"clusterLabelSelector":{"env":"prod"},"maxClusters":1}`
			}
			h := &AppHandler{Client: fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(objects...).Build(), app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop"}}}
			af := &appfile.Appfile{Policies: []v1beta1.AppPolicy{{Name: "prod", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(tc.topology)}}}}
			// b has no SpokeCluster, so nobody would know if it stopped answering.
			status := &common.AppStatus{Workflow: &common.WorkflowStatus{Finished: true, EndTime: metav1.NewTime(time.Now().Add(-tc.ended))},
				Placements: []common.ComponentPlacement{{Component: "db", Topology: "prod", Clusters: []string{"a", "b"}, WithoutData: tc.was}}}
			require.InDelta(t, tc.again, h.lookForData(ctx, af, status), float64(2*time.Second))
			require.Equal(t, tc.want, status.Placements[0].WithoutData)
		})
	}
}

func TestLeavingAClusterThatDoesntAnswerWaits(t *testing.T) {
	quiet := metav1.Now()
	h := &AppHandler{Client: fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(
		&v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "a"}, Status: v1beta1.SpokeClusterStatus{UnansweredSince: &quiet}}).Build(),
		app: &v1beta1.Application{}}
	status := &common.AppStatus{Placements: []common.ComponentPlacement{{Component: "db", Topology: "prod", Clusters: []string{"b"}, Leaving: []string{"a"}}}}
	still, err := h.leaveClusters(context.Background(), &appfile.Appfile{}, status)
	require.NoError(t, err)
	require.False(t, still, "nothing to look at again soon for")
	require.Equal(t, []string{"a"}, status.Placements[0].Leaving)
}

// leftOnA is an Application whose db is on b, and has something left on a, which is recorded there.
func leftOnA(t *testing.T, objects ...client.Object) (*AppHandler, *leavingKeeper, *appfile.Appfile) {
	t.Helper()
	multicluster.ClusterGatewaySecretNamespace = "vela-system"
	keeper := &leavingKeeper{managed: map[string][]v1beta1.ManagedResource{}}
	for _, name := range []string{"one", "two"} {
		objects = append(objects, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: name}})
		keeper.managed["db"] = append(keeper.managed["db"], v1beta1.ManagedResource{ClusterObjectReference: common.ClusterObjectReference{Cluster: "a",
			ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: "ConfigMap", Namespace: "shop", Name: name}}})
	}
	objects = append(objects, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "vela-system",
		Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}}, Data: map[string][]byte{"endpoint": []byte("https://a")}})
	keeper.cli = fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(objects...).Build()
	h := &AppHandler{Client: keeper.cli, resourceKeeper: keeper, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop"}}}
	h.app.Status.Placements = []common.ComponentPlacement{{Component: "db", Topology: "prod", Clusters: []string{"b"}, Leaving: []string{"a"}}}
	return h, keeper, &appfile.Appfile{Components: []common.ApplicationComponent{{Name: "db"}}, Policies: []v1beta1.AppPolicy{{Name: "prod", Type: "topology"}}}
}

func TestWhatWaitsIsNotTakenOffACluster(t *testing.T) {
	h, keeper, af := leftOnA(t)
	waits := map[string]bool{"one": true, "two": true}
	h.frees = func(mr v1beta1.ManagedResource) bool { return !waits[mr.Name] }
	leave := func() bool {
		still, err := h.leaveClusters(context.Background(), af, &h.app.Status)
		require.NoError(t, err)
		return still
	}
	require.True(t, leave())
	require.Empty(t, keeper.deleted)
	require.Equal(t, []string{"a"}, h.app.Status.Placements[0].Leaving)

	delete(waits, "two")
	require.True(t, leave())
	require.Equal(t, []string{"a/two"}, keeper.deleted)

	delete(waits, "one")
	require.True(t, leave())
	require.Equal(t, []string{"a/two", "a/one"}, keeper.deleted)
	require.False(t, leave())
	require.Empty(t, h.app.Status.Placements[0].Leaving)
	require.Empty(t, h.app.Status.Placements[0].LeavingSince)
}

func TestACompositionLeavesItsClusters(t *testing.T) {
	ctx := context.Background()
	h, keeper, af := leftOnA(t)
	keeper.managed = nil
	keeper.Compositions()
	// One its policy keeps is dropped without a definition to run.
	for _, cluster := range []string{"a", "b"} {
		require.NoError(t, keeper.composed.Save(ctx, &v1beta1.CompositionEntry{Path: "db", Cluster: cluster, Namespace: "shop", Orphan: true,
			Records: []v1beta1.CompositionRecord{{Kind: "db-in-" + cluster}}}))
	}
	require.ElementsMatch(t, []string{"a", "b"}, applicationPlacements{h}.Runs("db"))

	still, err := h.leaveClusters(ctx, af, &h.app.Status)
	require.NoError(t, err)
	require.True(t, still)
	require.NotNil(t, keeper.composed.Get("db", "a"), "nobody has said yet what waits")

	waits := true
	h.frees = func(mr v1beta1.ManagedResource) bool {
		return !waits && mr.Kind == "Composition" && mr.Name == "db" && mr.Cluster == "a"
	}
	still, err = h.leaveClusters(ctx, af, &h.app.Status)
	require.NoError(t, err)
	require.True(t, still)
	require.NotNil(t, keeper.composed.Get("db", "a"), "it waits for its Operation")

	waits = false
	for range 2 {
		still, err = h.leaveClusters(ctx, af, &h.app.Status)
		require.NoError(t, err)
	}
	require.False(t, still)
	require.Nil(t, keeper.composed.Get("db", "a"))
	require.NotNil(t, keeper.composed.Get("db", "b"))
	require.Empty(t, h.app.Status.Placements[0].Leaving)
}

func TestDriftIsNotCorrectedInThePartsOfACompositionThatGoes(t *testing.T) {
	ctx := context.Background()
	h, keeper, _ := leftOnA(t)
	h.app.Spec.Components = []common.ApplicationComponent{{Name: "db"}, {Name: "web"}}
	h.currentAppRev = &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "shop-v2"}}
	part := func(path, cluster string) common.ClusterObjectReference {
		return common.ClusterObjectReference{Cluster: cluster, ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: "ConfigMap", Namespace: "shop", Name: path}}
	}
	keeper.Compositions()
	for _, e := range []v1beta1.CompositionEntry{{Path: "db", Cluster: "a", AppRevision: "shop-v2"}, {Path: "db", Cluster: "b", AppRevision: "shop-v2"}, {Path: "web", Cluster: "b", AppRevision: "shop-v1"}} {
		cm := v1beta1.CompositionEntry{Path: e.Path + "/cm", Cluster: e.Cluster, Objects: []common.ClusterObjectReference{part(e.Path, e.Cluster)}}
		require.NoError(t, keeper.composed.Save(ctx, &e))
		require.NoError(t, keeper.composed.Save(ctx, &cm))
	}
	held := func() []string {
		var out []string
		is := h.partHeld()
		for _, at := range [][2]string{{"db", "a"}, {"db", "b"}, {"web", "b"}} {
			if is(v1beta1.ManagedResource{ClusterObjectReference: part(at[0], at[1])}) {
				out = append(out, at[0]+"@"+at[1])
			}
		}
		return out
	}
	require.Empty(t, held(), "web has yet to be rolled out")
	h.app.Status.Placements[0].LeavingSince = map[string]metav1.Time{"a": metav1.Now()}
	require.Equal(t, []string{"db@a"}, held())
	h.app.Status.Workflow = &common.WorkflowStatus{Finished: true}
	require.Equal(t, []string{"db@a", "web@b"}, held())

	// What a component was is held as long as it is there, but for what it still has as what it is.
	h.app.Status.Placements = nil
	for _, e := range []v1beta1.CompositionEntry{{Path: "db", Cluster: "b", AppRevision: "shop-v2", Retired: "old"},
		{Path: "db/cm", Cluster: "b", Retired: "old", Objects: []common.ClusterObjectReference{part("db", "b"), part("db-old", "b")}}} {
		require.NoError(t, keeper.composed.Save(ctx, &e))
	}
	require.True(t, h.partHeld()(v1beta1.ManagedResource{ClusterObjectReference: part("db-old", "b")}))
	require.False(t, h.partHeld()(v1beta1.ManagedResource{ClusterObjectReference: part("db", "b")}))
}

func TestACompositionThatLeavesAClusterThatIsGoneIsReported(t *testing.T) {
	ctx := context.Background()
	h, keeper, _ := leftOnA(t)
	keeper.managed = nil
	keeper.Compositions()
	require.NoError(t, keeper.composed.Save(ctx, &v1beta1.CompositionEntry{Path: "db", Cluster: "gone", Namespace: "shop",
		Records: []v1beta1.CompositionRecord{{Kind: "bucket", ID: &runtime.RawExtension{Raw: []byte(`{"name":"shop-files"}`)}}}}))
	left, err := h.leave(ctx, "db", "gone")
	require.NoError(t, err)
	require.True(t, left)
	require.Nil(t, keeper.composed.Get("db", "gone"))
	cond := h.app.Status.GetCondition(ConditionCompositionOrphaned)
	require.Equal(t, "ClusterGone", string(cond.Reason))
	require.Contains(t, cond.Message, "bucket")
}

func TestWhatRunsAtTheHubForAClusterThatIsGoneIsDeletedFirst(t *testing.T) {
	ctx := context.Background()
	h, keeper, _ := leftOnA(t)
	keeper.managed = nil
	keeper.Compositions()
	for _, e := range []v1beta1.CompositionEntry{
		{Path: "db", Cluster: "gone", Namespace: "shop", Children: []v1beta1.CompositionChild{{Name: "cat", Type: "bucket", HubOnly: true}}},
		{Path: "db/cat", Cluster: "local", Namespace: "shop", Type: "bucket", Asks: []v1beta1.CompositionAsk{{Cluster: "gone"}},
			Records: []v1beta1.CompositionRecord{{Kind: "bucket"}}},
	} {
		require.NoError(t, keeper.composed.Save(ctx, &e))
	}
	left, err := h.leave(ctx, "db", "gone")
	require.ErrorContains(t, err, "deleting db/cat", "its definition is not there to delete it with")
	require.False(t, left)
	require.NotNil(t, keeper.composed.Get("db", "gone"), "it is tried again")

	cat := keeper.composed.Get("db/cat", "local")
	cat.Orphan = true
	require.NoError(t, keeper.composed.Save(ctx, cat))
	left, err = h.leave(ctx, "db", "gone")
	require.NoError(t, err)
	require.True(t, left)
	require.Empty(t, keeper.composed.List())
}

func TestDriftIsNotCorrectedInAHubOnlyPartOnceAllThatAskForItGo(t *testing.T) {
	ctx := context.Background()
	h, keeper, _ := leftOnA(t)
	h.app.Spec.Components = []common.ApplicationComponent{{Name: "db"}}
	h.currentAppRev = &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "shop-v2"}}
	cm := common.ClusterObjectReference{Cluster: "local", ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: "ConfigMap", Namespace: "shop", Name: "db-cat-cm"}}
	keeper.Compositions()
	for _, e := range []v1beta1.CompositionEntry{
		{Path: "db", Cluster: "a", AppRevision: "shop-v2"},
		{Path: "db", Cluster: "b", AppRevision: "shop-v2"},
		{Path: "db/cat", Cluster: "local", Asks: []v1beta1.CompositionAsk{{Cluster: "a"}, {Cluster: "b"}}},
		{Path: "db/cat/cm", Cluster: "local", Objects: []common.ClusterObjectReference{cm}},
	} {
		require.NoError(t, keeper.composed.Save(ctx, &e))
	}
	held := func() bool { return h.partHeld()(v1beta1.ManagedResource{ClusterObjectReference: cm}) }
	require.False(t, held())
	h.app.Status.Placements[0].LeavingSince = map[string]metav1.Time{"a": metav1.Now()}
	require.False(t, held(), "b still asks for it")
	b := common.ComponentPlacement{Component: "db", Clusters: []string{"c"}, Leaving: []string{"a", "b"}, LeavingSince: map[string]metav1.Time{"a": metav1.Now(), "b": metav1.Now()}}
	was := h.app.Status.Placements
	h.app.Status.Placements = []common.ComponentPlacement{b}
	require.True(t, held())
	h.app.Status.Placements = was
	require.False(t, held())
	require.NoError(t, keeper.composed.Remove(ctx, "db", "b"))
	require.True(t, held(), "only what is retired asks from b")
}

func TestSinceWhenAComponentLeavesACluster(t *testing.T) {
	h, _, af := leftOnA(t)
	h.frees = func(v1beta1.ManagedResource) bool { return false }
	status := &h.app.Status
	pass := func(clusters ...string) *common.ComponentPlacement {
		if clusters != nil {
			h.placements = recordedPlacements{}
			applicationPlacements{h}.Record([]string{"prod"}, []string{"db"}, []common.ComponentPlacement{{Component: "db", Topology: "prod", Clusters: clusters}})
		}
		h.reportPlacements(af, status)
		_, err := h.leaveClusters(context.Background(), af, status)
		require.NoError(t, err)
		return &status.Placements[0]
	}
	since := func(p *common.ComponentPlacement) metav1.Time {
		require.Len(t, p.LeavingSince, 1)
		at := p.LeavingSince["a"]
		require.WithinDuration(t, time.Now(), at.Time, time.Hour)
		require.Zero(t, at.Nanosecond(), "it is stored to the second")
		return at
	}
	since(pass())
	early := metav1.NewTime(time.Now().Add(-time.Minute)).Rfc3339Copy()
	status.Placements[0].LeavingSince["a"] = early
	require.Equal(t, early, since(pass()), "it stays for as long as it leaves")
	require.Equal(t, early, since(pass("b")), "and when the workflow runs again")

	p := pass("a", "b")
	require.Empty(t, p.Leaving)
	require.Empty(t, p.LeavingSince, "it is back")
	require.NotEqual(t, early, since(pass("b")), "it leaves again")
}

func TestAClusterIsNotLeftWhereItIsNotSettled(t *testing.T) {
	for name, tc := range map[string]struct {
		objects []client.Object
		change  func(h *AppHandler, af *appfile.Appfile)
		leaving []string
	}{
		"it doesn't answer": {leaving: []string{"a"}, objects: []client.Object{
			&v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "a"}, Status: v1beta1.SpokeClusterStatus{UnansweredSince: ptr.To(metav1.Now())}}}},
		"this run had something else put it there": {leaving: []string{"a"}, change: func(h *AppHandler, _ *appfile.Appfile) {
			h.services = []common.ApplicationComponentStatus{{Name: "db", Cluster: "a"}}
		}},
		"another topology that recorded nothing has it there": {change: func(_ *AppHandler, af *appfile.Appfile) {
			af.Policies = append(af.Policies, v1beta1.AppPolicy{Name: "more", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(`{"clusters":["a"]}`)}})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			h, keeper, af := leftOnA(t, tc.objects...)
			if tc.change != nil {
				tc.change(h, af)
			}
			_, err := h.leaveClusters(context.Background(), af, &h.app.Status)
			require.NoError(t, err)
			require.Empty(t, keeper.deleted)
			require.Equal(t, tc.leaving, h.app.Status.Placements[0].Leaving)
			require.Empty(t, h.app.Status.Placements[0].LeavingSince)
		})
	}
}

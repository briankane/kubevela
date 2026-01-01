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

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/features"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// newPartMove is newMove for the part store of media, which is a composition in every revision. The part runs in cluster, and
// what it was and is, is what the entries say.
func newPartMove(t *testing.T, cluster string, entries ...v1beta1.CompositionEntry) *move {
	t.Helper()
	ctx := context.Background()
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableCompositions, true)
	m := newMove(t)
	shop := &v1beta1.ComponentDefinition{TypeMeta: metav1.TypeMeta{APIVersion: "core.oam.dev/v1beta1", Kind: "ComponentDefinition"}, ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "shop"}}
	shop.Spec.Type = v1beta1.ComponentTypeComposition
	shop.Spec.Workload = common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"}
	shop.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `
parameter: {}
#apply: {outputs: {}, errs: []}`}}
	require.NoError(t, m.Client.Create(ctx, shop))
	for _, name := range []string{"store-v1", "store-v2"} {
		rev := &v1beta1.ApplicationRevision{}
		require.NoError(t, m.Client.Get(ctx, client.ObjectKey{Namespace: "team", Name: name}, rev))
		rev.Spec.Application.Spec.Components[0].Type = "shop"
		rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"shop": shop.DeepCopy()}
		require.NoError(t, m.Client.Update(ctx, rev))
	}
	app := &v1beta1.Application{}
	require.NoError(t, m.Client.Get(ctx, client.ObjectKey{Namespace: "team", Name: "store"}, app))
	app.Spec.Components[0].Type = "shop"
	require.NoError(t, m.Client.Update(ctx, app))
	m.composed(t, entries...)
	require.NoError(t, m.Client.Get(ctx, client.ObjectKeyFromObject(m.op), m.op))
	m.op.Spec.Migration.Part, m.op.Spec.Clusters = "media/store", []string{cluster}
	require.NoError(t, m.Client.Update(ctx, m.op))
	return m
}

// composed has store's root tracker record entries, and nothing else of its compositions.
func (m *move) composed(t *testing.T, entries ...v1beta1.CompositionEntry) {
	t.Helper()
	ctx := context.Background()
	tracked := appkeeper.NewAppResourceTracker(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store"}})
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
	require.NoError(t, err)
	rt.SetLabels(tracked.TrackerLabels())
	require.NoError(t, client.IgnoreNotFound(m.Client.Delete(ctx, rt.DeepCopy())))
	rt.Spec.Compositions = entries
	require.NoError(t, m.Client.Create(ctx, rt))
}

// storeAs is the entry of media/store as typ, which the Operation called op migrates to gcs unless that is "".
func storeAs(typ, op string) v1beta1.CompositionEntry {
	e := v1beta1.CompositionEntry{Path: "media/store", Cluster: localCluster, Namespace: "team", Type: typ, Settled: true, Healthy: true}
	for _, name := range []string{"on-" + typ, "on-" + typ + "-extra"} {
		ref := common.ClusterObjectReference{Cluster: localCluster}
		ref.APIVersion, ref.Kind, ref.Namespace, ref.Name = "v1", "ConfigMap", "team", name
		e.Objects = append(e.Objects, ref)
	}
	if op != "" {
		e.Migrating = &v1beta1.CompositionMigration{From: "s3", To: "gcs", Operation: op, Revision: "store-v1"}
	}
	return e
}

func mediaOfShop() v1beta1.CompositionEntry {
	return v1beta1.CompositionEntry{Path: "media", Cluster: localCluster, Namespace: "team", Type: "shop", Children: []v1beta1.CompositionChild{{Name: "store"}}}
}

func TestAPartsMigrationReadsThePart(t *testing.T) {
	m := newPartMove(t, localCluster, mediaOfShop(), storeAs("s3", "store-media"))
	m.look(t, m.op, 3)
	require.Equal(t, v2alpha1.OperationPhaseRunning, m.op.Status.Phase, m.op.Status.Message)
	said := m.said(t, "before")
	require.Equal(t, map[string]string{"live": "on-s3", "type": "s3", "of": "shop", "revision": "store-v2", "move": "s3 to gcs", "read": "on-s3 gcs"}, said)
	require.Contains(t, m.step("migrate"), "waits for media/store to be applied as gcs")

	for _, name := range []string{"on-gcs", "on-gcs-extra"} {
		require.NoError(t, m.Client.Create(context.Background(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name}}))
	}
	was := storeAs("s3", "store-media")
	was.Retired, was.Replaced = "s3", true
	m.composed(t, mediaOfShop(), storeAs("gcs", "store-media"), was)
	r := &Reconciler{Client: m.Client, APIReader: m.Client}
	reads := func() (string, string) {
		t.Helper()
		target, err := r.resolveTarget(context.Background(), m.op, &m.op.Status.Template.Spec)
		require.NoError(t, err)
		pCtx, err := buildProcessContext(context.Background(), m.op, &m.op.Status.Workflows[0], target)
		require.NoError(t, err)
		require.Equal(t, map[string]interface{}{"from": "s3", "to": "gcs", "part": "media/store"}, pCtx.GetData("migration"))
		return pCtx.GetData("componentName").(string), pCtx.GetData("componentType").(string)
	}
	name, typ := reads()
	require.Equal(t, "media-store", name)
	require.Equal(t, "s3", typ, "the steps before it is applied read what it was, which is there beside it")

	m.tells(t, true, "")
	m.look(t, m.op, 1)
	require.Equal(t, "on-gcs", m.said(t, "after")["live"], "in the same reconcile as the step before it")
	require.Equal(t, "gcs", m.said(t, "after")["type"])
	_, typ = reads()
	require.Equal(t, "gcs", typ, "in a reconcile of its own")
	m.look(t, m.op, 1)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, m.op.Status.Phase, m.op.Status.Message)
}

func TestAPartsMigrationNobodyWantsAnyMoreRunsNoStep(t *testing.T) {
	for name, store := range map[string][]v1beta1.CompositionEntry{
		"put back": {storeAs("s3", "")}, "in another migration": {storeAs("s3", "another")}, "taken out": nil,
	} {
		t.Run(name, func(t *testing.T) {
			m := newPartMove(t, localCluster, append(store, mediaOfShop())...)
			m.look(t, m.op, 3)
			require.Equal(t, v2alpha1.OperationPhaseFailed, m.op.Status.Phase)
			require.Contains(t, m.op.Status.Message, "media/store is no longer to be migrated to gcs")
			require.Nil(t, m.said(t, "before"))
		})
	}
}

// The placements that ask for a part at the hub are elsewhere.
func TestAHubPartsMigrationRunsAtTheHub(t *testing.T) {
	media := mediaOfShop()
	media.Cluster = "east"
	media.Children[0].HubOnly = true
	store := storeAs("s3", "store-media")
	store.Asks = []v1beta1.CompositionAsk{{Cluster: "east"}}
	m := newPartMove(t, localCluster, media, store)
	app := &v1beta1.Application{}
	require.NoError(t, m.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "store"}, app))
	at, err := opoperation.PlacementsOf(context.Background(), m.Client, app, m.op)
	require.NoError(t, err)
	require.Equal(t, []string{localCluster}, opoperation.ClusterNames(at))
	m.look(t, m.op, 3)
	require.Equal(t, v2alpha1.OperationPhaseRunning, m.op.Status.Phase, m.op.Status.Message)
	require.Equal(t, "on-s3", m.said(t, "before")["live"])
}

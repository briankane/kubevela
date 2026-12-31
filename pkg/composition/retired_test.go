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

package composition

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// changed is x, made as a pair of things and then as one of its own.
func changed(t *testing.T) *fixture {
	f := newFixture(t, "", "")
	f.e.Retires = func(context.Context, string, string) (bool, error) { return true, nil }
	f.defs["thing@v1"] = f.defs["thing"]
	f.reconcile(t, "x", "pair", map[string]any{"base": f.base}, local)
	require.Equal(t, []string{"PUT a", "GET a", "PUT b", "GET b"}, f.api.take())
	f.reconcile(t, "x", "thing@v1", map[string]any{"base": f.base}, local)
	require.Equal(t, []string{"PUT x", "GET x"}, f.api.take(), "what it was stays as the new type is made")
	return f
}

func none(v1beta1.CompositionEntry) bool { return false }

func TestWhatACompositionWasIsKeptUntilItIsPruned(t *testing.T) {
	ctx := context.Background()
	f := changed(t)
	require.Len(t, f.store.List(), 1)
	require.Equal(t, "thing@v1", f.store.Get("x", "local").Type)
	require.Len(t, f.store.Retired(), 3)

	// Nothing else of the engine runs or deletes it.
	f.reconcile(t, "x", "thing@v1", map[string]any{"base": f.base}, local)
	_, err := f.e.Prune(ctx, func(v1beta1.CompositionEntry) bool { return true })
	require.NoError(t, err)
	require.Empty(t, f.api.take())

	_, err = f.e.PruneRetired(ctx, func(e v1beta1.CompositionEntry) bool { return e.Path == "x" && e.Retired == "pair" })
	require.NoError(t, err)
	require.Empty(t, f.api.take(), "it waits")

	res, err := f.e.PruneRetired(ctx, none)
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE b", "DELETE a"}, f.api.take(), "in the reverse of the order they were made")
	require.Empty(t, f.store.Retired())
	require.NotNil(t, f.store.Get("x", "local"))
}

func TestACompositionThatGoesBackIsWhatItWas(t *testing.T) {
	f := changed(t)
	f.reconcile(t, "x", "pair", map[string]any{"base": f.base}, local)
	require.Equal(t, []string{"PUT a", "PUT b"}, f.api.take(), "it is applied again, over what is there")
	require.Equal(t, "pair", f.store.Get("x", "local").Type)
	_, err := f.e.PruneRetired(context.Background(), none)
	require.NoError(t, err)
	require.Equal(t, []string{"DELETE x"}, f.api.take())
	require.Len(t, f.store.List(), 3)
}

func TestAnEntryIsTakenOverWhereNothingRetires(t *testing.T) {
	f := newFixture(t, "", "")
	f.reconcile(t, "x", "pair", map[string]any{"base": f.base}, local)
	f.reconcile(t, "x", "thing", map[string]any{"base": f.base}, local)
	require.Empty(t, f.store.Retired())
}

func TestADeleteOfWhatACompositionWasThatFailsSaysSo(t *testing.T) {
	f := changed(t)
	f.api.failDelete = true
	res, err := f.e.PruneRetired(context.Background(), none)
	require.NoError(t, err)
	require.Len(t, res.Held, 1)
	require.Equal(t, "deleting x/b, as it was as pair: DELETE returned 500", res.Held[0].Message())
	require.Len(t, f.store.Retired(), 3)
}

// What the new type has as well is its own now.
func TestWhatTheNewTypeTookOverIsNotDeleted(t *testing.T) {
	ctx := context.Background()
	object := func(name string) common.ClusterObjectReference {
		o := common.ClusterObjectReference{Cluster: "local"}
		o.Kind, o.Name = "ConfigMap", name
		return o
	}
	record := func(name string) v1beta1.CompositionRecord {
		return v1beta1.CompositionRecord{Kind: "thing", ID: rawOf(map[string]any{"name": name})}
	}
	fill := func(f *fixture) {
		f.api.items = map[string]string{"both": "s", "x": "s"}
		for _, e := range []v1beta1.CompositionEntry{
			{Path: "x", Cluster: "local", Type: "pair", Retired: "pair", Children: []v1beta1.CompositionChild{{Name: "t"}, {Name: "w"}}, Secrets: []string{"mine", "both"}},
			{Path: "x/t", Cluster: "local", Type: "thing", Retired: "pair", Records: []v1beta1.CompositionRecord{record("both")}, Properties: rawOf(map[string]any{"base": f.base})},
			{Path: "x/w", Cluster: "local", Type: "worker", Retired: "pair", Objects: []common.ClusterObjectReference{object("mine"), object("both")}},
			{Path: "x", Cluster: "local", Type: "workers", Secrets: []string{"both"}},
			{Path: "x/other", Cluster: "local", Type: "thing", Records: []v1beta1.CompositionRecord{record("both")}},
			{Path: "x/v", Cluster: "local", Type: "worker", Objects: []common.ClusterObjectReference{object("both")}},
		} {
			require.NoError(t, f.store.Save(ctx, &e))
		}
	}

	f := newFixture(t, "", "")
	secrets := &droppedSecrets{}
	f.e.Secrets = secrets
	fill(f)
	_, err := f.e.PruneRetired(ctx, none)
	require.NoError(t, err)
	require.Empty(t, f.api.take())
	require.Equal(t, []common.ClusterObjectReference{object("mine")}, f.plain.deleted)
	require.Equal(t, []string{"mine"}, secrets.dropped)
	require.Empty(t, f.store.Retired())
	require.Len(t, f.store.List(), 3)

	fill(f)
	var letGo []common.ClusterObjectReference
	require.NoError(t, f.e.OfRetired("pair").LetGo(ctx, "x", "local", func(_ context.Context, objects []common.ClusterObjectReference) error {
		letGo = append(letGo, objects...)
		return nil
	}))
	require.Equal(t, []common.ClusterObjectReference{object("mine")}, letGo, "drift in what the new type has goes on being corrected")
	require.Empty(t, f.store.Retired())
}

type droppedSecrets struct {
	Secrets
	dropped []string
}

func (s *droppedSecrets) Delete(_ context.Context, _ Placement, _ SecretOwner, name string) error {
	s.dropped = append(s.dropped, name)
	return nil
}

func TestWhatIsLeftByAClusterThatIsGoneIsSaid(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, "", "")
	east := Placement{Cluster: "east", Namespace: "team-a"}
	f.reconcile(t, "x", "pair", map[string]any{"base": f.base}, east)
	f.reconcile(t, "y", "thing", map[string]any{"base": f.base}, east)
	f.reconcile(t, "y", "thing", map[string]any{"base": f.base}, local)
	f.api.take()

	res, err := f.e.Abandon(ctx, "x", "east")
	require.NoError(t, err)
	require.Len(t, res.Orphaned, 2)
	require.Equal(t, `x/a left thing {"name":"a"}: its cluster east is no longer there`, res.Orphaned[0].Message())

	res, err = f.e.Abandon(ctx, "y", "east")
	require.NoError(t, err)
	require.Empty(t, res.Orphaned, "the hub still has it")
	require.Empty(t, f.api.take())
	require.Len(t, f.store.List(), 1)
}

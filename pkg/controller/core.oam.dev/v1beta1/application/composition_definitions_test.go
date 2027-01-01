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

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// keptStore is a composition store that keeps definitions, as the root
// tracker's does.
type keptStore struct {
	*composition.MemoryStore
	defs []v1beta1.CompositionDefinition
}

func (s *keptStore) Definitions() []v1beta1.CompositionDefinition {
	out := make([]v1beta1.CompositionDefinition, 0, len(s.defs))
	for _, d := range s.defs {
		out = append(out, *d.DeepCopy())
	}
	return out
}

func (s *keptStore) SaveDefinition(_ context.Context, d *v1beta1.CompositionDefinition) error {
	for i := range s.defs {
		if s.defs[i].Definition == d.Definition && s.defs[i].Revision == d.Revision {
			s.defs[i] = *d.DeepCopy()
			return nil
		}
	}
	s.defs = append(s.defs, *d.DeepCopy())
	return nil
}

func (s *keptStore) PruneDefinitions(_ context.Context, keep func(v1beta1.CompositionDefinition) bool) error {
	var kept []v1beta1.CompositionDefinition
	for _, d := range s.defs {
		if keep(d) {
			kept = append(kept, d)
		}
	}
	s.defs = kept
	return nil
}

type keptKeeper struct {
	resourcekeeper.ResourceKeeper
	store *keptStore
}

func (k keptKeeper) Compositions() resourcekeeper.CompositionStore { return k.store }

// definitionsTest is one reconcile's lookup at revision rev, over cli and a
// store the reconciles share.
type definitionsTest struct {
	cli   client.Client
	store *keptStore
	app   *v1beta1.Application
}

func (d definitionsTest) lookup(t *testing.T, rev, typ string) *composition.Definition {
	t.Helper()
	h := &AppHandler{Client: d.cli, app: d.app, resourceKeeper: keptKeeper{store: d.store},
		currentAppRev: &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: rev, Namespace: d.app.Namespace}}}
	def, err := (&compositionDefinitions{h: h, cache: map[string]*composition.Definition{}}).Get(context.Background(), typ)
	require.NoError(t, err)
	return def
}

func (d definitionsTest) republish(t *testing.T, name, tmpl string) {
	t.Helper()
	cd := &v1beta1.ComponentDefinition{}
	require.NoError(t, d.cli.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, cd))
	cd.Spec.Schematic.CUE.Template = tmpl
	require.NoError(t, d.cli.Update(context.Background(), cd))
}

func newDefinitionsTest(annotations map[string]string) definitionsTest {
	cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).
		WithObjects(compositionDef("inner", "parameter: {}\n// v1\n", true)).Build()
	return definitionsTest{cli: cli, store: &keptStore{MemoryStore: composition.NewMemoryStore()},
		app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "team", Annotations: annotations}}}
}

func TestAnInnerPartKeepsTheDefinitionItsRevisionTook(t *testing.T) {
	d := newDefinitionsTest(nil)
	first := d.lookup(t, "a-v1", "inner")
	require.Contains(t, first.Template, "// v1")

	d.republish(t, "inner", "parameter: {}\n// v2\n")
	again := d.lookup(t, "a-v1", "inner")
	require.Equal(t, first.Revision, again.Revision, "a later placement of the same revision, or a later pass of its deploy")
	require.Contains(t, again.Template, "// v1")

	next := d.lookup(t, "a-v2", "inner")
	require.Contains(t, next.Template, "// v2", "a new revision takes the definition as it is now")
	require.Len(t, d.store.defs, 2, "one copy of each")
}

func TestAnAutoUpdatingApplicationFollowsTheDefinition(t *testing.T) {
	d := newDefinitionsTest(map[string]string{oam.AnnotationAutoUpdate: "true"})
	require.Contains(t, d.lookup(t, "a-v1", "inner").Template, "// v1")
	d.republish(t, "inner", "parameter: {}\n// v2\n")
	next := d.lookup(t, "a-v1", "inner")
	require.Contains(t, next.Template, "// v2")
	require.NotNil(t, (&compositionDefinitions{h: &AppHandler{resourceKeeper: keptKeeper{store: d.store}}}).Kept("vela-system/inner", next.Revision),
		"kept for the part's #delete")
}

func TestOnlyCopiesInUseAreKept(t *testing.T) {
	d := newDefinitionsTest(nil)
	old := d.lookup(t, "a-v1", "inner")
	require.NoError(t, d.store.Save(context.Background(), &v1beta1.CompositionEntry{Path: "c/p", Cluster: "local", Type: "inner",
		Definition: "vela-system/inner", DefinitionRevision: old.Revision}))
	d.republish(t, "inner", "parameter: {}\n// v2\n")
	d.lookup(t, "a-v2", "inner")
	d.republish(t, "inner", "parameter: {}\n// v3\n")
	d.lookup(t, "a-v3", "inner")

	h := &AppHandler{resourceKeeper: keptKeeper{store: d.store},
		currentAppRev: &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "a-v3"}}}
	require.NoError(t, h.pruneCompositionDefinitions(context.Background()))
	var left []string
	for _, c := range d.store.defs {
		left = append(left, c.AppRevision)
	}
	require.ElementsMatch(t, []string{"a-v1", "a-v3"}, left, "the copy a part was made by, and the current revision's")
}

func TestTheCopyOfARetiredTypeIsKept(t *testing.T) {
	d := newDefinitionsTest(nil)
	old := d.lookup(t, "a-v1", "inner")
	require.NoError(t, d.store.Save(context.Background(), &v1beta1.CompositionEntry{Path: "c", Cluster: "local", Type: "inner",
		Retired: "inner", Definition: "vela-system/inner", DefinitionRevision: old.Revision}))
	h := &AppHandler{resourceKeeper: keptKeeper{store: d.store},
		currentAppRev: &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "a-v2"}}}
	require.NoError(t, h.pruneCompositionDefinitions(context.Background()))
	require.Len(t, d.store.defs, 1, "its #delete has yet to run")
}

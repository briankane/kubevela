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
	"slices"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// compositionStore keeps the composition engine's entries in the root
// tracker's spec.compositions. The root tracker lives as long as the
// Application, so no revision's garbage collection drops an entry whose
// #delete has not run.
type compositionStore struct{ h *resourceKeeper }

// Compositions returns the store of the Application's composition entries.
func (h *resourceKeeper) Compositions() CompositionStore { return compositionStore{h} }

func (s compositionStore) Get(path, cluster string) *v1beta1.CompositionEntry {
	s.h.mu.Lock()
	defer s.h.mu.Unlock()
	if s.h._rootRT == nil {
		return nil
	}
	for i := range s.h._rootRT.Spec.Compositions {
		if e := &s.h._rootRT.Spec.Compositions[i]; e.Retired == "" && e.Path == path && entryCluster(e.Cluster) == entryCluster(cluster) {
			out := e.DeepCopy()
			out.Cluster = entryCluster(out.Cluster)
			return out
		}
	}
	return nil
}

func (s compositionStore) List() []v1beta1.CompositionEntry { return s.list(false) }

func (s compositionStore) Retired() []v1beta1.CompositionEntry { return s.list(true) }

func (s compositionStore) list(retired bool) []v1beta1.CompositionEntry {
	s.h.mu.Lock()
	defer s.h.mu.Unlock()
	if s.h._rootRT == nil {
		return nil
	}
	out := make([]v1beta1.CompositionEntry, 0, len(s.h._rootRT.Spec.Compositions))
	for _, e := range s.h._rootRT.Spec.Compositions {
		if (e.Retired != "") != retired {
			continue
		}
		c := *e.DeepCopy()
		c.Cluster = entryCluster(c.Cluster)
		out = append(out, c)
	}
	return out
}

func (s compositionStore) Save(ctx context.Context, entry *v1beta1.CompositionEntry) error {
	return s.write(ctx, putEntry(entry), true)
}

func (s compositionStore) Remove(ctx context.Context, path, cluster string) error {
	return s.Drop(ctx, &v1beta1.CompositionEntry{Path: path, Cluster: cluster})
}

func (s compositionStore) Drop(ctx context.Context, entry *v1beta1.CompositionEntry) error {
	return s.write(ctx, func(entries []v1beta1.CompositionEntry) []v1beta1.CompositionEntry {
		return slices.DeleteFunc(entries, func(e v1beta1.CompositionEntry) bool { return resourcetracker.SameEntry(&e, entry) })
	}, false)
}

func (s compositionStore) Retire(ctx context.Context, component, cluster, from, to string) error {
	return s.write(ctx, func(entries []v1beta1.CompositionEntry) []v1beta1.CompositionEntry {
		return resourcetracker.RetireCompositions(entries, component, cluster, from, to)
	}, false)
}

// putEntry puts entry in the place of the one it is, or after the others.
func putEntry(entry *v1beta1.CompositionEntry) func([]v1beta1.CompositionEntry) []v1beta1.CompositionEntry {
	return func(entries []v1beta1.CompositionEntry) []v1beta1.CompositionEntry {
		w := *entry.DeepCopy()
		w.Cluster = entryCluster(w.Cluster)
		if i := slices.IndexFunc(entries, func(e v1beta1.CompositionEntry) bool { return resourcetracker.SameEntry(&e, entry) }); i >= 0 {
			entries[i] = w
			return entries
		}
		return append(entries, w)
	}
}

// write changes the entries with a merge patch of the root tracker,
// under the keeper's lock, so parallel components' writes do not race the
// keeper's own, and as the keeper: whoever the Application acts for may not write trackers.
func (s compositionStore) write(ctx context.Context, change func([]v1beta1.CompositionEntry) []v1beta1.CompositionEntry, create bool) error {
	h := s.h
	ctx = asSelf(ctx)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h._rootRT == nil {
		if !create {
			return nil
		}
		if _, err := h.getRootRT(ctx); err != nil {
			return err
		}
	}
	rt := h._rootRT.DeepCopy()
	rt.Spec.Compositions = change(rt.Spec.Compositions)
	if apiequality.Semantic.DeepEqual(rt.Spec.Compositions, h._rootRT.Spec.Compositions) {
		return nil
	}
	if err := resourcetracker.Patch(localCluster(ctx), h.Client, rt, client.MergeFrom(h._rootRT)); err != nil {
		return err
	}
	h._rootRT = rt
	return nil
}

var _ CompositionDefinitionStore = compositionStore{}

func (s compositionStore) Definitions() []v1beta1.CompositionDefinition {
	s.h.mu.Lock()
	defer s.h.mu.Unlock()
	if s.h._rootRT == nil {
		return nil
	}
	out := make([]v1beta1.CompositionDefinition, 0, len(s.h._rootRT.Spec.CompositionDefinitions))
	for _, d := range s.h._rootRT.Spec.CompositionDefinitions {
		out = append(out, *d.DeepCopy())
	}
	return out
}

func (s compositionStore) SaveDefinition(ctx context.Context, d *v1beta1.CompositionDefinition) error {
	return s.writeDefinitions(ctx, true, func(have []v1beta1.CompositionDefinition) []v1beta1.CompositionDefinition {
		for i := range have {
			if have[i].Definition == d.Definition && have[i].Revision == d.Revision {
				have[i] = *d.DeepCopy()
				return have
			}
		}
		return append(have, *d.DeepCopy())
	})
}

func (s compositionStore) PruneDefinitions(ctx context.Context, keep func(v1beta1.CompositionDefinition) bool) error {
	return s.writeDefinitions(ctx, false, func(have []v1beta1.CompositionDefinition) []v1beta1.CompositionDefinition {
		var kept []v1beta1.CompositionDefinition
		for _, d := range have {
			if keep(d) {
				kept = append(kept, d)
			}
		}
		return kept
	})
}

// writeDefinitions changes spec.compositionDefinitions with a merge patch of
// the root tracker, under the keeper's lock, as write does for entries.
func (s compositionStore) writeDefinitions(ctx context.Context, create bool, change func([]v1beta1.CompositionDefinition) []v1beta1.CompositionDefinition) error {
	h := s.h
	ctx = asSelf(ctx)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h._rootRT == nil {
		if !create {
			return nil
		}
		if _, err := h.getRootRT(ctx); err != nil {
			return err
		}
	}
	rt := h._rootRT.DeepCopy()
	rt.Spec.CompositionDefinitions = change(rt.Spec.CompositionDefinitions)
	if apiequality.Semantic.DeepEqual(rt.Spec.CompositionDefinitions, h._rootRT.Spec.CompositionDefinitions) {
		return nil
	}
	if err := resourcetracker.Patch(localCluster(ctx), h.Client, rt, client.MergeFrom(h._rootRT)); err != nil {
		return err
	}
	h._rootRT = rt
	return nil
}

// entryCluster is the cluster an entry is kept under: the hub is "local"
// whether it was named or left empty, as the composition engine keys it.
func entryCluster(c string) string {
	if c == "" {
		return pkgmulticluster.Local
	}
	return c
}

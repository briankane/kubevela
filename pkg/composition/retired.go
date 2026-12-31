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
	"fmt"
	"slices"
	"strings"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// retiredStore is a Store of what is retired as one type, for the engine to
// delete as it does anything else.
type retiredStore struct {
	Store
	as string
}

func (s retiredStore) Get(path, cluster string) *v1beta1.CompositionEntry {
	key := &v1beta1.CompositionEntry{Path: path, Cluster: cluster, Retired: s.as}
	for _, e := range s.Retired() {
		if resourcetracker.SameEntry(&e, key) {
			return &e
		}
	}
	return nil
}

func (s retiredStore) Remove(ctx context.Context, path, cluster string) error {
	return s.Drop(ctx, &v1beta1.CompositionEntry{Path: path, Cluster: cluster, Retired: s.as})
}

func withoutVersion(typ string) string {
	name, _, _ := strings.Cut(typ, "@")
	return name
}

// componentOf is the component that the run at path is, or is a part of.
func componentOf(path string) string {
	name, _, _ := strings.Cut(path, "/")
	return name
}

// retire sets what component was in cluster aside where it is of another
// type now, and brings back what it was of typ.
func (e *Engine) retire(ctx context.Context, component, typ, cluster string) error {
	if e.Retires == nil {
		return nil
	}
	typ = withoutVersion(typ)
	if is := e.Store.Get(component, cluster); is != nil {
		was := withoutVersion(is.Type)
		if was == typ {
			return nil
		}
		if retires, err := e.Retires(ctx, was, typ); err != nil || !retires {
			return err
		}
		for _, entry := range e.Store.List() {
			if componentOf(entry.Path) != component || Cluster(entry.Cluster) != Cluster(cluster) {
				continue
			}
			// A record that was lost is of the old type's.
			if err := e.restoreUnsaved(ctx, &entry); err != nil {
				return err
			}
		}
		if err := e.Store.Retire(ctx, component, cluster, "", was); err != nil {
			return err
		}
	}
	back := &v1beta1.CompositionEntry{Path: component, Cluster: cluster, Retired: typ}
	if slices.ContainsFunc(e.Store.Retired(), func(r v1beta1.CompositionEntry) bool { return resourcetracker.SameEntry(&r, back) }) {
		return e.Store.Retire(ctx, component, cluster, typ, "")
	}
	return nil
}

// OfRetired is e for what is retired as typ, to delete it or let go of it.
func (e *Engine) OfRetired(typ string) *Engine {
	of := *e
	of.Store = retiredStore{Store: e.Store, as: typ}
	return &of
}

// PruneRetired deletes the components' old types, but for those that keep
// holds for.
func (e *Engine) PruneRetired(ctx context.Context, keep func(entry v1beta1.CompositionEntry) bool) (*DeleteResult, error) {
	res := &DeleteResult{}
	entries := e.Store.Retired()
	slices.SortFunc(entries, func(a, b v1beta1.CompositionEntry) int {
		return slices.Compare([]string{a.Path, a.Cluster, a.Retired}, []string{b.Path, b.Cluster, b.Retired})
	})
	for _, entry := range entries {
		if resourcetracker.IsPart(entry) || keep(entry) {
			continue
		}
		held := len(res.Held)
		if err := e.OfRetired(entry.Retired).delete(ctx, entry.Path, entry.Cluster, res); err != nil {
			return res, err
		}
		for i := held; i < len(res.Held); i++ {
			res.Held[i].As = entry.Retired
		}
	}
	return res, nil
}

// takenOver are the other types' runs of entry's component in its cluster.
// What they have is not entry's to delete.
func (e *Engine) takenOver(entry *v1beta1.CompositionEntry) []v1beta1.CompositionEntry {
	var out []v1beta1.CompositionEntry
	for _, o := range append(e.Store.List(), e.Store.Retired()...) {
		if o.Retired != entry.Retired && componentOf(o.Path) == componentOf(entry.Path) && Cluster(o.Cluster) == Cluster(entry.Cluster) {
			out = append(out, o)
		}
	}
	return out
}

// objectsOf are the objects of entry that no other type of its component has.
func (e *Engine) objectsOf(entry *v1beta1.CompositionEntry) []common.ClusterObjectReference {
	if len(entry.Objects) == 0 {
		return nil
	}
	taken := map[string]bool{}
	for _, o := range e.takenOver(entry) {
		for _, ref := range o.Objects {
			taken[objectKey(ref)] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(entry.Objects), func(ref common.ClusterObjectReference) bool { return taken[objectKey(ref)] })
}

// secretsOf are the Secrets of entry that no other type of its component has.
func (e *Engine) secretsOf(entry *v1beta1.CompositionEntry) []string {
	if len(entry.Secrets) == 0 {
		return nil
	}
	taken := map[string]bool{}
	for _, o := range e.takenOver(entry) {
		if o.Namespace == entry.Namespace {
			for _, name := range o.Secrets {
				taken[name] = true
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(entry.Secrets), func(name string) bool { return taken[name] })
}

// Abandon drops the entries of component in a cluster that is no longer
// there, and its parts', and says what they made elsewhere. No #delete runs.
func (e *Engine) Abandon(ctx context.Context, path, cluster string) (*DeleteResult, error) {
	res := &DeleteResult{}
	return res, e.abandon(ctx, path, cluster, res)
}

func (e *Engine) abandon(ctx context.Context, path, cluster string, res *DeleteResult) error {
	entry := e.Store.Get(path, cluster)
	if entry == nil {
		return nil
	}
	for _, c := range entry.Children {
		if err := e.abandon(ctx, path+"/"+c.Name, cluster, res); err != nil {
			return err
		}
	}
	if own := e.unshared(entry); len(own.Records) > 0 {
		res.Orphaned = append(res.Orphaned, Orphaned{Path: path, Cluster: cluster, Records: own.Records, ClusterGone: true})
	}
	return e.Store.Remove(ctx, path, cluster)
}

// lead is how a message about a part starts, naming the type it was where
// that is not the one it is.
func lead(path, as string) string {
	if as == "" {
		return path
	}
	return fmt.Sprintf("%s, as it was as %s", path, as)
}

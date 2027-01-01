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

// current is e for what is not retired, and the type that e is for, "" where
// that is what the components are.
func (e *Engine) current() (*Engine, string) {
	s, retired := e.Store.(retiredStore)
	if !retired {
		return e, ""
	}
	of := *e
	of.Store = s.Store
	return &of, s.as
}

// placements are the entries of the type that e is for.
func (e *Engine) placements() []v1beta1.CompositionEntry {
	s, retired := e.Store.(retiredStore)
	if !retired {
		return e.Store.List()
	}
	return slices.DeleteFunc(s.Retired(), func(entry v1beta1.CompositionEntry) bool { return entry.Retired != s.as })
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
// type now, and brings back what it was of typ. It says what has to end
// first, or "".
func (e *Engine) retire(ctx context.Context, component, typ, cluster string) (string, error) {
	if e.Retires == nil {
		return "", nil
	}
	typ = withoutVersion(typ)
	if is := e.Store.Get(component, cluster); is != nil {
		was := withoutVersion(is.Type)
		if was == typ {
			return "", nil
		}
		if retires, err := e.Retires(ctx, was, typ); err != nil || !retires {
			return "", err
		}
		if waits, err := e.endMoves(ctx, component, cluster); err != nil || waits != "" {
			return waits, err
		}
		for _, entry := range e.Store.List() {
			if componentOf(entry.Path) != component || Cluster(entry.Cluster) != Cluster(cluster) {
				continue
			}
			// A record that was lost is of the old type's.
			if err := e.restoreUnsaved(ctx, &entry); err != nil {
				return "", err
			}
		}
		if err := e.Store.Retire(ctx, component, cluster, "", was); err != nil {
			return "", err
		}
	}
	back := &v1beta1.CompositionEntry{Path: component, Cluster: cluster, Retired: typ}
	if slices.ContainsFunc(e.Store.Retired(), func(r v1beta1.CompositionEntry) bool { return resourcetracker.SameEntry(&r, back) }) {
		return "", e.Store.Retire(ctx, component, cluster, typ, "")
	}
	return "", nil
}

// OfRetired is e for what is retired as typ, to delete it or let go of it.
func (e *Engine) OfRetired(typ string) *Engine {
	of := *e
	of.Store = retiredStore{Store: e.Store, as: typ}
	return &of
}

// PruneRetired deletes the components' old types, and those of parts that were
// migrated, but for those that keep holds for and of parts that still are.
func (e *Engine) PruneRetired(ctx context.Context, keep func(entry v1beta1.CompositionEntry) bool) (*DeleteResult, error) {
	res := &DeleteResult{}
	entries := e.Store.Retired()
	slices.SortFunc(entries, func(a, b v1beta1.CompositionEntry) int {
		return slices.Compare([]string{a.Path, a.Cluster, a.Retired}, []string{b.Path, b.Cluster, b.Retired})
	})
	for _, entry := range entries {
		if resourcetracker.IsPart(entry) && !e.isReplaced(&entry) || keep(entry) {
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

// isReplaced reports whether entry is what a part was before it was migrated,
// which is over.
func (e *Engine) isReplaced(entry *v1beta1.CompositionEntry) bool {
	if entry.Retired == "" || !entry.Replaced {
		return false
	}
	is := e.Store.Get(entry.Path, entry.Cluster)
	return is == nil || is.Migrating == nil
}

// anotherRun reports whether a and b are of one component but not of one run
// of it: it has them as different types, or one is in a hub-only part, which
// outlives the placements asking for it, that the other is not in.
func anotherRun(entries []v1beta1.CompositionEntry, a, b *v1beta1.CompositionEntry) bool {
	return componentOf(a.Path) == componentOf(b.Path) &&
		(a.Retired != b.Retired || resourcetracker.HubPart(entries, a) != resourcetracker.HubPart(entries, b))
}

// takenOver are the other runs of entry's component in its cluster. What they
// have is not entry's to delete.
func (e *Engine) takenOver(entry *v1beta1.CompositionEntry) []v1beta1.CompositionEntry {
	var out []v1beta1.CompositionEntry
	entries := append(e.Store.List(), e.Store.Retired()...)
	for _, o := range entries {
		if anotherRun(entries, &o, entry) && Cluster(o.Cluster) == Cluster(entry.Cluster) {
			out = append(out, o)
		}
	}
	return out
}

// objectsOf are the objects of entry that no other run of its component has.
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

// secretsOf are the Secrets of entry that no other run of its component has.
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
// there, and its parts', and says what they made elsewhere. No #delete runs but
// that of a hub-only part nothing else asks for: the hub is still there. While
// that is held, so is the component's entry, to be abandoned again.
func (e *Engine) Abandon(ctx context.Context, path, cluster string) (*DeleteResult, error) {
	res := &DeleteResult{}
	return res, e.abandon(ctx, path, cluster, res)
}

func (e *Engine) abandon(ctx context.Context, path, cluster string, res *DeleteResult) error {
	entry := e.Store.Get(path, cluster)
	if entry == nil {
		return nil
	}
	held := len(res.Held)
	for _, c := range entry.Children {
		var err error
		if c.HubOnly {
			err = e.deleteChild(ctx, entry, c, res)
		} else {
			err = e.abandon(ctx, path+"/"+c.Name, cluster, res)
		}
		if err != nil {
			return err
		}
	}
	if len(res.Held) > held {
		return nil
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

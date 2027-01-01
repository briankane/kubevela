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
	"cmp"
	"context"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// Leave is a part that is to be deleted, at one placement.
type Leave struct {
	// Type is the part's, without a version.
	Path, Cluster, Namespace, Type string
	v1beta1.CompositionLeaving
}

// Removals hold parts that are to be deleted until what runs first has.
type Removals interface {
	// Plan completes l, or reports that nothing runs before it.
	Plan(ctx context.Context, l *Leave) (bool, error)
	// Stand starts what runs before l where it has yet to be, and says what l
	// waits for, or "" once it may go.
	Stand(ctx context.Context, l Leave) (string, error)
	// End has what runs before l, which is wanted again, end. It says what is
	// still to end, or "" once it is over.
	End(ctx context.Context, l Leave) (string, error)
}

func leaveOf(entry *v1beta1.CompositionEntry) Leave {
	l := Leave{Path: entry.Path, Cluster: Cluster(entry.Cluster), Namespace: entry.Namespace, Type: withoutVersion(entry.Type)}
	if entry.Leaving != nil {
		l.CompositionLeaving = *entry.Leaving
	}
	return l
}

// planned completes what is to run before entry, a part, is deleted, or reports
// that nothing is: its composition is what the hook of a component is for, a
// migration looks after what a part was, and nothing is lost of what stays.
func (e *Engine) planned(ctx context.Context, entry *v1beta1.CompositionEntry) (*Leave, bool, error) {
	if e.Removals == nil || !resourcetracker.IsPart(*entry) || entry.Retired != "" {
		return nil, false, nil
	}
	own := e.unshared(entry)
	if len(entry.Records) > 0 && (entry.Orphan || len(own.Records) == 0) {
		return nil, false, nil
	}
	l := leaveOf(entry)
	if l.Since.IsZero() {
		l.Since = metav1.NewTime(e.now())
	}
	ok, err := e.Removals.Plan(ctx, &l)
	return &l, ok, err
}

// awaitRemoval is what entry, which is to be deleted, waits for, or "". Once
// that lets go of it, nothing holds it again.
func (e *Engine) awaitRemoval(ctx context.Context, entry *v1beta1.CompositionEntry) (string, error) {
	if e.Removals == nil || entry.Leaving != nil && entry.Leaving.LetGo {
		return "", nil
	}
	if entry.Leaving == nil || entry.Leaving.Operation == "" {
		l, ok, err := e.planned(ctx, entry)
		if err != nil || !ok {
			return "", err
		}
		entry.Leaving = &l.CompositionLeaving
		if err := e.Store.Save(ctx, entry); err != nil {
			return "", err
		}
	}
	waits, err := e.Removals.Stand(ctx, leaveOf(entry))
	if err != nil || waits != "" {
		return waits, err
	}
	entry.Leaving.LetGo = true
	return "", e.Store.Save(ctx, entry)
}

// takeBack ends what runs before entry is deleted, now that it is wanted again.
// It says what is still to end, or "".
func (e *Engine) takeBack(ctx context.Context, entry *v1beta1.CompositionEntry) (string, error) {
	if entry == nil || entry.Leaving == nil {
		return "", nil
	}
	if e.Removals != nil && entry.Leaving.Operation != "" {
		if waits, err := e.Removals.End(ctx, leaveOf(entry)); err != nil || waits != "" {
			return waits, err
		}
	}
	entry.Leaving = nil
	return "", e.Store.Save(ctx, entry)
}

// holdsIn reports whether something runs before the part at path in cluster, or
// one in it, is deleted.
func (e *Engine) holdsIn(ctx context.Context, path, cluster string) (bool, error) {
	entry := e.Store.Get(path, cluster)
	if e.Removals == nil || entry == nil {
		return false, nil
	}
	if _, ok, err := e.planned(ctx, entry); err != nil || ok {
		return ok, err
	}
	for _, c := range entry.Children {
		if ok, err := e.holdsIn(ctx, path+"/"+c.Name, clusterOf(entry, c)); err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// drop has entry's child c, which was its part number order, be deleted by
// PruneDropped. A hub-only part is, once the last placement asking for it
// drops it.
func (e *Engine) drop(ctx context.Context, entry *v1beta1.CompositionEntry, c v1beta1.CompositionChild, order int) error {
	path := entry.Path + "/" + c.Name
	mark := func(of *Engine, cluster string) error {
		part := of.Store.Get(path, cluster)
		if part == nil || part.Leaving != nil {
			return nil
		}
		part.Leaving = &v1beta1.CompositionLeaving{Since: metav1.NewTime(e.now()), Dropped: true, Order: order}
		// What it was is known now, and may not be once the rollout is over.
		l, ok, err := of.planned(ctx, part)
		if err != nil {
			return err
		}
		if l != nil {
			part.Leaving.Revision = l.Revision
		}
		if ok {
			part.Leaving.Operation = l.Operation
		}
		return of.Store.Save(ctx, part)
	}
	if c.HubOnly {
		return e.leaveHub(ctx, path, entry.Cluster, func(hub *Engine) error { return mark(hub, hubCluster) })
	}
	return mark(e, entry.Cluster)
}

func isDropped(entry v1beta1.CompositionEntry) bool {
	return entry.Leaving != nil && entry.Leaving.Dropped
}

// parentOf is the path of the composition that the part at path is in.
func parentOf(path string) string { return path[:strings.LastIndex(path, "/")] }

// byDrop sorts dropped parts of one composition in the order they were made,
// those dropped first after the others.
func byDrop(a, b v1beta1.CompositionEntry) int {
	return cmp.Or(b.Leaving.Since.Compare(a.Leaving.Since.Time), cmp.Compare(a.Leaving.Order, b.Leaving.Order))
}

// childrenOf are entry's children in the order they were made, and after them
// those of its cluster that it dropped and that are still there.
func (e *Engine) childrenOf(entry *v1beta1.CompositionEntry) []v1beta1.CompositionChild {
	var dropped []v1beta1.CompositionEntry
	for _, part := range e.placements() {
		if isDropped(part) && len(part.Asks) == 0 && parentOf(part.Path) == entry.Path && Cluster(part.Cluster) == Cluster(entry.Cluster) {
			dropped = append(dropped, part)
		}
	}
	slices.SortFunc(dropped, byDrop)
	out := slices.Clone(entry.Children)
	for _, part := range dropped {
		out = append(out, v1beta1.CompositionChild{Name: lastSegment(part.Path), Type: part.Type})
	}
	return out
}

// PruneDropped deletes the parts that their compositions no longer have, once
// what runs first has, and those made before them after that.
func (e *Engine) PruneDropped(ctx context.Context) (*DeleteResult, error) {
	return e.pruneDroppedOf(ctx, func(v1beta1.CompositionEntry) bool { return true })
}

func (e *Engine) pruneDroppedOf(ctx context.Context, those func(v1beta1.CompositionEntry) bool) (*DeleteResult, error) {
	res := &DeleteResult{}
	of := map[[2]string][]v1beta1.CompositionEntry{}
	var in [][2]string
	for _, part := range e.Store.List() {
		if !isDropped(part) || !those(part) {
			continue
		}
		at := [2]string{parentOf(part.Path), Cluster(part.Cluster)}
		if of[at] == nil {
			in = append(in, at)
		}
		of[at] = append(of[at], part)
	}
	slices.SortFunc(in, func(a, b [2]string) int { return slices.Compare(a[:], b[:]) })
	for _, at := range in {
		parts := of[at]
		slices.SortFunc(parts, byDrop)
		for i := len(parts) - 1; i >= 0; i-- {
			held := len(res.Held)
			if err := e.pruneDropped(ctx, parts[i], res); err != nil {
				return res, err
			}
			if len(res.Held) > held {
				break
			}
		}
	}
	return res, nil
}

func (e *Engine) pruneDropped(ctx context.Context, part v1beta1.CompositionEntry, res *DeleteResult) error {
	if len(part.Asks) > 0 {
		defer e.lockHub(part.Path)()
		if is := e.Store.Get(part.Path, part.Cluster); is == nil || !isDropped(*is) {
			return nil
		}
	}
	return e.delete(ctx, part.Path, part.Cluster, res)
}

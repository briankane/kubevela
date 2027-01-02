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

	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// Move is a part that changes type, at one placement.
type Move struct {
	Path, Cluster string
	v1beta1.CompositionMigration
}

// Stand is how far a Move has got.
type Stand struct {
	// Done is whether the part may be the new type from here on.
	Done bool
	// Apply is whether the part is to be applied as the new type now, for the
	// migration to go on with.
	Apply bool
	// Message is what a part that is not Done waits for.
	Message string
}

// Migrations take parts from one type to another.
type Migrations interface {
	// Plan completes m, which gives the part, its types and when the change
	// was seen, or reports that nothing migrates it.
	Plan(ctx context.Context, m *Move) (bool, error)
	// Stand starts m where it has yet to be, and says how far it is.
	Stand(ctx context.Context, m Move) (*Stand, error)
	// Tell says how the part is as the new type, or why it can't be applied.
	Tell(ctx context.Context, m Move, healthy bool, message string) error
	// End has m, which is no longer wanted, end. It says what is still to
	// end, or "" once it is over.
	End(ctx context.Context, m Move) (string, error)
}

func moveOf(entry *v1beta1.CompositionEntry) Move {
	return Move{Path: entry.Path, Cluster: Cluster(entry.Cluster), CompositionMigration: *entry.Migrating}
}

// switched reports whether entry, which is migrating, is of the new type.
func switched(entry *v1beta1.CompositionEntry) bool {
	return withoutVersion(entry.Type) != entry.Migrating.From
}

// planMove is how entry gets to typ, or nil where nothing migrates it there.
func (e *Engine) planMove(ctx context.Context, entry *v1beta1.CompositionEntry, typ string) (*v1beta1.CompositionMigration, error) {
	if e.Migrations == nil {
		return nil, nil
	}
	m := Move{Path: entry.Path, Cluster: Cluster(entry.Cluster)}
	m.From, m.To = withoutVersion(entry.Type), withoutVersion(typ)
	m.Since.Time = e.now()
	if ok, err := e.Migrations.Plan(ctx, &m); err != nil || !ok {
		return nil, err
	}
	return &m.CompositionMigration, nil
}

// moves reports whether entry, which its composition has as typ, is
// migrating, or is to be.
func (e *Engine) moves(ctx context.Context, entry *v1beta1.CompositionEntry, typ string) (bool, error) {
	if e.Migrations == nil || entry == nil {
		return false, nil
	}
	if entry.Migrating != nil {
		return true, nil
	}
	if other, err := e.retypes(ctx, entry, typ); err != nil || !other {
		return false, err
	}
	if back, err := e.replacedAs(ctx, entry.Path, entry.Cluster, typ); err != nil || back != nil {
		return back != nil, err
	}
	m, err := e.planMove(ctx, entry, typ)
	return m != nil, err
}

// migrate carries on the part at path's change to typ, if it is in one. It
// returns what the part is as while that holds it, or else nil and its entry,
// for it to be reconciled as typ.
func (e *Engine) migrate(ctx context.Context, entry *v1beta1.CompositionEntry, path, typ string, properties map[string]any, outputs workflowv1alpha1.StepOutputs, p Placement) (*nodeResult, *v1beta1.CompositionEntry, error) {
	if e.Migrations == nil || !strings.Contains(path, "/") {
		return nil, entry, nil
	}
	if entry == nil {
		var err error
		if entry, err = e.resume(ctx, path, typ, p); err != nil || entry == nil {
			return nil, nil, err
		}
	}
	if entry.Migrating != nil {
		out, now, err := e.abandonMove(ctx, entry, typ)
		if out != nil || now == nil || err != nil {
			return out, now, err
		}
		entry = now
	}
	if entry.Migrating == nil {
		if other, err := e.retypes(ctx, entry, typ); err != nil || !other {
			return nil, entry, err
		}
		if was, err := e.replacedAs(ctx, path, p.Cluster, typ); err != nil {
			return nil, nil, err
		} else if was != nil {
			entry, err = e.goBack(ctx, entry, was)
			return nil, entry, err
		}
		m, err := e.planMove(ctx, entry, typ)
		if err != nil {
			out, err := e.stay(ctx, entry, fmt.Sprintf("can't change from %s to %s: %s", withoutVersion(entry.Type), withoutVersion(typ), err))
			return out, nil, err
		}
		if m == nil {
			out, err := e.holdType(ctx, entry, typ, outputs, p)
			return out, nil, err
		}
		entry.Migrating = m
		if err := e.Store.Save(ctx, entry); err != nil {
			return nil, nil, err
		}
	}
	move := moveOf(entry)
	stand, err := e.Migrations.Stand(ctx, move)
	if err != nil {
		return nil, nil, err
	}
	if !stand.Done && !stand.Apply {
		out, err := e.stay(ctx, entry, stand.Message)
		return out, nil, err
	}
	if !switched(entry) {
		if entry, err = e.replace(ctx, entry, p); err != nil {
			return nil, nil, err
		}
	}
	if stand.Done {
		entry.Migrating = nil
		return nil, entry, e.Store.Save(ctx, entry)
	}
	out, err := e.reconcileAs(ctx, entry, path, typ, properties, outputs, p)
	if err != nil {
		return nil, nil, err
	}
	healthy, message := out.Settled && out.Healthy, out.Message
	switch {
	case len(out.Errs) > 0:
		healthy, message = false, strings.Join(out.Errs, "; ")
	case healthy:
		message = ""
	}
	if err := e.Migrations.Tell(ctx, move, healthy, message); err != nil {
		return nil, nil, err
	}
	switch {
	case healthy:
		message = stand.Message
	case message == "":
		message = fmt.Sprintf("is applied as %s, which is not healthy yet", move.To)
	default:
		message = fmt.Sprintf("is applied as %s, which is not healthy yet: %s", move.To, message)
	}
	next := out.Next
	if out, err = e.stay(ctx, e.Store.Get(path, p.Cluster), message); err != nil {
		return nil, nil, err
	}
	out.Next = soonest(next, out.Next)
	return out, nil, nil
}

// abandonMove ends the migration of entry where its composition no longer wants
// it to get to typ. It returns what the part is as while that holds it, or else
// its entry: migrating still where that is wanted, and not where it isn't.
func (e *Engine) abandonMove(ctx context.Context, entry *v1beta1.CompositionEntry, typ string) (*nodeResult, *v1beta1.CompositionEntry, error) {
	if wanted, err := e.sameType(ctx, entry.Migrating.To, typ); err != nil || wanted {
		return nil, entry, err
	}
	if waits, err := e.Migrations.End(ctx, moveOf(entry)); err != nil {
		return nil, nil, err
	} else if waits != "" {
		out, err := e.stay(ctx, entry, waits)
		return out, nil, err
	}
	if switched(entry) {
		if back, err := e.sameType(ctx, entry.Migrating.From, typ); err != nil {
			return nil, nil, err
		} else if !back {
			out, err := e.stay(ctx, entry, fmt.Sprintf("was half way from %s to %s when it was changed to %s. Go back to either and let that finish first",
				entry.Migrating.From, entry.Migrating.To, withoutVersion(typ)))
			return out, nil, err
		}
	}
	entry.Migrating = nil
	return nil, entry, e.Store.Save(ctx, entry)
}

// stay leaves entry as it is, for the reason given. It is not settled, so what
// reads it stays as it is too.
func (e *Engine) stay(ctx context.Context, entry *v1beta1.CompositionEntry, reason string) (*nodeResult, error) {
	if e.unanswered != nil {
		e.unanswered(entry.Path, entry.Cluster, reason)
	}
	entry.Healthy, entry.Message = false, reason
	return &nodeResult{Migrating: true, Message: reason, Next: e.recheck()}, e.Store.Save(ctx, entry)
}

// replace sets what entry, which is migrating, is aside, and returns the entry
// of the new type in its place.
func (e *Engine) replace(ctx context.Context, entry *v1beta1.CompositionEntry, p Placement) (*v1beta1.CompositionEntry, error) {
	if err := e.setPartAside(ctx, entry); err != nil {
		return nil, err
	}
	now := &v1beta1.CompositionEntry{Path: entry.Path, Cluster: entry.Cluster, Namespace: p.Namespace, Type: entry.Migrating.To,
		Migrating: entry.Migrating.DeepCopy(), Asks: slices.Clone(entry.Asks)}
	return now, e.Store.Save(ctx, now)
}

// setPartAside retires entry and its parts as the type it is.
func (e *Engine) setPartAside(ctx context.Context, entry *v1beta1.CompositionEntry) error {
	for _, in := range e.Store.List() {
		if (in.Path == entry.Path || strings.HasPrefix(in.Path, entry.Path+"/")) && Cluster(in.Cluster) == Cluster(entry.Cluster) {
			// A record that was lost is of this type's.
			if err := e.restoreUnsaved(ctx, &in); err != nil {
				return err
			}
			if in.Path == entry.Path {
				entry = &in
			}
		}
	}
	entry.Replaced = true
	if err := e.Store.Save(ctx, entry); err != nil {
		return err
	}
	return e.Store.Retire(ctx, entry.Path, entry.Cluster, "", withoutVersion(entry.Type))
}

// replacedAs is what the part at path was as typ, which is there still, or nil.
func (e *Engine) replacedAs(ctx context.Context, path, cluster, typ string) (*v1beta1.CompositionEntry, error) {
	for _, entry := range e.Store.Retired() {
		if !entry.Replaced || entry.Path != path || Cluster(entry.Cluster) != Cluster(cluster) {
			continue
		}
		if same, err := e.sameType(ctx, entry.Retired, typ); err != nil || same {
			return &entry, err
		}
	}
	return nil, nil
}

// goBack has the part that is entry be what it was before, and sets what it is
// aside. entry is nil where that is done already.
func (e *Engine) goBack(ctx context.Context, entry, was *v1beta1.CompositionEntry) (*v1beta1.CompositionEntry, error) {
	asks := was.Asks
	if entry != nil {
		asks = entry.Asks
		if err := e.setPartAside(ctx, entry); err != nil {
			return nil, err
		}
	}
	if err := e.Store.Retire(ctx, was.Path, was.Cluster, was.Retired, ""); err != nil {
		return nil, err
	}
	back := e.Store.Get(was.Path, was.Cluster)
	back.Replaced, back.Migrating, back.Asks = false, nil, slices.Clone(asks)
	return back, e.Store.Save(ctx, back)
}

// resume is the entry of the part at path, which has none, where a migration
// was cut short between setting one type aside and making the other, or nil.
func (e *Engine) resume(ctx context.Context, path, typ string, p Placement) (*v1beta1.CompositionEntry, error) {
	if was, err := e.replacedAs(ctx, path, p.Cluster, typ); err != nil {
		return nil, err
	} else if was != nil {
		return e.goBack(ctx, nil, was)
	}
	for _, was := range e.Store.Retired() {
		if !was.Replaced || was.Migrating == nil || was.Path != path || Cluster(was.Cluster) != Cluster(p.Cluster) {
			continue
		}
		if same, err := e.sameType(ctx, was.Migrating.To, typ); err != nil {
			return nil, err
		} else if same {
			now := &v1beta1.CompositionEntry{Path: path, Cluster: p.Cluster, Namespace: p.Namespace, Type: was.Migrating.To,
				Migrating: was.Migrating.DeepCopy(), Asks: slices.Clone(was.Asks)}
			return now, e.Store.Save(ctx, now)
		}
	}
	return nil, nil
}

// standing is entry as what reads it sees it: what it was before, while it is
// migrating.
func (e *Engine) standing(entry *v1beta1.CompositionEntry) *v1beta1.CompositionEntry {
	if entry == nil || entry.Migrating == nil || !switched(entry) {
		return entry
	}
	was := &v1beta1.CompositionEntry{Path: entry.Path, Cluster: entry.Cluster, Retired: entry.Migrating.From}
	for _, r := range e.Store.Retired() {
		if resourcetracker.SameEntry(&r, was) {
			return &r
		}
	}
	return entry
}

// endMove has the migration of entry, which is to go, end. It says what is
// still to, or "".
func (e *Engine) endMove(ctx context.Context, entry *v1beta1.CompositionEntry) (string, error) {
	if e.Migrations == nil || entry.Migrating == nil || entry.Retired != "" {
		return "", nil
	}
	return e.Migrations.End(ctx, moveOf(entry))
}

// endMoves has every migration in the component at path in cluster end.
func (e *Engine) endMoves(ctx context.Context, path, cluster string) (string, error) {
	first := ""
	for _, entry := range e.Store.List() {
		if !strings.HasPrefix(entry.Path, path+"/") || Cluster(entry.Cluster) != Cluster(cluster) {
			continue
		}
		waits, err := e.endMove(ctx, &entry)
		if err != nil {
			return "", err
		}
		if first == "" && waits != "" {
			first = entry.Path + " " + waits
		}
	}
	return first, nil
}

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
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// OnTimeoutOrphan gives up on a failing #delete once its timeout has passed:
// the record is dropped and the object left where it is.
const OnTimeoutOrphan = "orphan"

// DeleteResult is what deleting found: the deletes still failing, which hold
// the Application, and the parts given up on.
type DeleteResult struct {
	Held     []Held
	Orphaned []Orphaned
}

// Held is a delete that keeps failing, or that waits for what runs first; it is
// run again next reconcile.
type Held struct {
	Path, Cluster string
	// As is the type it was, for one that is retired.
	As    string
	Errs  []string
	Since time.Time
	// Waits is whether nothing failed: Removals hold it.
	Waits bool
}

// Message names the part and the failing call.
func (h Held) Message() string {
	if h.Waits {
		return fmt.Sprintf("%s is still there: %s", h.Path, strings.Join(h.Errs, "; "))
	}
	return fmt.Sprintf("deleting %s: %s", lead(h.Path, h.As), strings.Join(h.Errs, "; "))
}

// Orphaned is a part whose records were dropped and what they named left
// behind: its delete timed out with onTimeout: orphan, or ByPolicy, the
// drift policy it last ran under keeps what it made, or ClusterGone, the
// cluster it was for is no longer there.
type Orphaned struct {
	Path, Cluster string
	Records       []v1beta1.CompositionRecord
	Errs          []string
	ByPolicy      bool
	ClusterGone   bool
}

// Message names what was left behind.
func (o Orphaned) Message() string {
	var kinds []string
	for _, r := range o.Records {
		id, _ := json.Marshal(mapOf(r.ID))
		kinds = append(kinds, fmt.Sprintf("%s %s", r.Kind, id))
	}
	if o.ClusterGone {
		return fmt.Sprintf("%s left %s: its cluster %s is no longer there", o.Path, strings.Join(kinds, ", "), o.Cluster)
	}
	if o.ByPolicy {
		return fmt.Sprintf("%s left %s: the drift policy keeps what it made", o.Path, strings.Join(kinds, ", "))
	}
	return fmt.Sprintf("%s left %s after its delete kept failing: %s", o.Path, strings.Join(kinds, ", "), strings.Join(o.Errs, "; "))
}

// Delete runs a component's delete at one placement: its parts first, in
// the reverse of the order they were made, then its own #delete.
func (e *Engine) Delete(ctx context.Context, name, cluster string) (*DeleteResult, error) {
	res := &DeleteResult{}
	return res, e.delete(ctx, name, cluster, res)
}

// Prune deletes the components no longer wanted at a placement: each root
// entry wanted does not hold for. A nil wanted deletes them all.
func (e *Engine) Prune(ctx context.Context, wanted func(entry v1beta1.CompositionEntry) bool) (*DeleteResult, error) {
	res := &DeleteResult{}
	entries := e.Store.List()
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Path != entries[j].Path {
			return entries[i].Path < entries[j].Path
		}
		return entries[i].Cluster < entries[j].Cluster
	})
	for _, entry := range entries {
		if strings.Contains(entry.Path, "/") || (wanted != nil && wanted(entry)) {
			continue
		}
		if err := e.delete(ctx, entry.Path, entry.Cluster, res); err != nil {
			return res, err
		}
	}
	return res, nil
}

func (e *Engine) delete(ctx context.Context, path, cluster string, res *DeleteResult) error {
	entry := e.Store.Get(path, cluster)
	if entry == nil {
		return nil
	}
	if waits, err := e.endMove(ctx, entry); err != nil {
		return err
	} else if waits != "" {
		res.Held = append(res.Held, Held{Path: path, Cluster: cluster, Errs: []string{waits}, Since: e.now()})
		return nil
	}
	if waits, err := e.awaitRemoval(ctx, entry); err != nil {
		return err
	} else if waits != "" {
		res.Held = append(res.Held, Held{Path: path, Cluster: cluster, Errs: []string{waits}, Since: entry.Leaving.Since.Time, Waits: true})
		return nil
	}
	children := e.childrenOf(entry)
	for i := len(children) - 1; i >= 0; i-- {
		held := len(res.Held)
		if err := e.deleteChild(ctx, entry, children[i], res); err != nil {
			return err
		}
		if len(res.Held) > held {
			// What this part was made before waits behind it. Parts are gone
			// that #apply makes again if the component is put back.
			entry.Settled = false
			return e.Store.Save(ctx, entry)
		}
	}
	// What another placement still records is held back from #delete: the
	// last placement to go deletes it.
	own := e.unshared(entry)
	if len(entry.Records) > 0 && len(own.Records) == 0 {
		return e.remove(ctx, entry)
	}
	if entry.Orphan && len(own.Records) > 0 {
		// Its Secrets stay too: what they hold is how to reach what is kept.
		res.Orphaned = append(res.Orphaned, Orphaned{Path: path, Cluster: cluster, Records: own.Records, ByPolicy: true})
		return e.Store.Remove(ctx, path, cluster)
	}
	errs, policy, err := e.runDelete(ctx, own)
	if err != nil {
		return err
	}
	if len(errs) == 0 {
		return e.remove(ctx, entry)
	}
	now := e.now()
	if entry.DeleteFailingSince == nil {
		entry.DeleteFailingSince = &metav1.Time{Time: now}
	}
	if policy.onTimeout == OnTimeoutOrphan && now.Sub(entry.DeleteFailingSince.Time) >= policy.timeout {
		res.Orphaned = append(res.Orphaned, Orphaned{Path: path, Cluster: cluster, Records: own.Records, Errs: errs})
		return e.remove(ctx, entry)
	}
	entry.Settled, entry.Message = false, Held{Path: path, Errs: errs}.Message()
	res.Held = append(res.Held, Held{Path: path, Cluster: cluster, Errs: errs, Since: entry.DeleteFailingSince.Time})
	return e.Store.Save(ctx, entry)
}

// LetGo drops a component's entry at one placement, and its parts', and leaves
// all they made where it is. No #delete runs. The Secrets their runs wrote stay
// as well, and from then on are nobody's, as the rest is. A hub-only part goes
// with the last placement asking for it. release is given what plain parts
// dispatched.
func (e *Engine) LetGo(ctx context.Context, path, cluster string, release func(context.Context, []common.ClusterObjectReference) error) error {
	entry := e.Store.Get(path, cluster)
	if entry == nil {
		return nil
	}
	children := e.childrenOf(entry)
	for i := len(children) - 1; i >= 0; i-- {
		c := children[i]
		at := path + "/" + c.Name
		var err error
		if c.HubOnly {
			err = e.leaveHub(ctx, at, cluster, func(hub *Engine) error { return hub.LetGo(ctx, at, hubCluster, release) })
		} else {
			err = e.LetGo(ctx, at, cluster, release)
		}
		if err != nil {
			return err
		}
	}
	if objects := e.objectsOf(entry); len(objects) > 0 {
		if err := release(ctx, objects); err != nil {
			return err
		}
	}
	return e.Store.Remove(ctx, path, cluster)
}

// deleteChild deletes entry's child c, or, for a hub-only part, stops
// entry's placement asking for it.
func (e *Engine) deleteChild(ctx context.Context, entry *v1beta1.CompositionEntry, c v1beta1.CompositionChild, res *DeleteResult) error {
	if c.HubOnly {
		path := entry.Path + "/" + c.Name
		return e.leaveHub(ctx, path, entry.Cluster, func(hub *Engine) error { return hub.delete(ctx, path, hubCluster, res) })
	}
	return e.delete(ctx, entry.Path+"/"+c.Name, entry.Cluster, res)
}

// remove drops a deleted part's entry, and the Secrets its runs wrote.
func (e *Engine) remove(ctx context.Context, entry *v1beta1.CompositionEntry) error {
	if err := e.deleteSecrets(ctx, entry); err != nil {
		return err
	}
	return e.Store.Remove(ctx, entry.Path, entry.Cluster)
}

// definitionOf is the definition that made entry: the copy kept of it, or
// when none is kept, what its type names now.
func (e *Engine) definitionOf(ctx context.Context, entry *v1beta1.CompositionEntry) (*Definition, error) {
	if kept, ok := e.Definitions.(KeptDefinitions); ok && entry.DefinitionRevision != "" {
		if def := kept.Kept(entry.Definition, entry.DefinitionRevision); def != nil {
			return def, nil
		}
	}
	return e.Definitions.Get(ctx, entry.Type)
}

type deletePolicy struct {
	timeout   time.Duration
	onTimeout string
}

// runDelete runs the part's #delete, or deletes what a plain part
// dispatched, returning what failed.
func (e *Engine) runDelete(ctx context.Context, entry *v1beta1.CompositionEntry) ([]string, deletePolicy, error) {
	def, err := e.definitionOf(ctx, entry)
	if apierrors.IsNotFound(err) {
		return []string{fmt.Sprintf("ComponentDefinition %s is gone, so what it made can't be deleted: put it back", entry.Type)}, deletePolicy{}, nil
	}
	if err != nil {
		return []string{err.Error()}, deletePolicy{}, nil //nolint:nilerr // reported in the result: only a Store failure fails the reconcile
	}
	if !def.Composition {
		objects := e.objectsOf(entry)
		if len(objects) == 0 {
			return nil, deletePolicy{}, nil
		}
		if e.Plain == nil {
			return []string{"plain components cannot be deleted here"}, deletePolicy{}, nil
		}
		if err := e.Plain.Delete(ctx, objects); err != nil {
			return []string{err.Error()}, deletePolicy{}, nil //nolint:nilerr // reported in the result: only a Store failure fails the reconcile
		}
		return nil, deletePolicy{}, nil
	}
	if !TemplateFields(def.Template)["#delete"] {
		return nil, deletePolicy{}, nil
	}
	r := newRun(e, entry, Placement{Cluster: entry.Cluster, Namespace: entry.Namespace})
	r.placements = e.placementsFor(def, entry.Path)
	v, runErr := e.run(ctx, r, def, "#delete", mapOf(entry.Properties), entry)
	if r.err != nil {
		return nil, deletePolicy{}, r.err
	}
	if runErr != nil {
		return []string{runErr.Error()}, deletePolicy{}, nil //nolint:nilerr // reported in the result: only a Store failure fails the reconcile
	}
	var policy deletePolicy
	if t := v.LookupPath(pathOf("timeout")); t.Exists() {
		s, _ := t.String()
		if d, perr := time.ParseDuration(s); perr == nil {
			policy.timeout = d
		}
	}
	if o := v.LookupPath(pathOf("onTimeout")); o.Exists() {
		policy.onTimeout, _ = o.String()
	}
	return decodeErrs(v), policy, nil
}

// unshared is entry with only the records that no other placement of the same
// part holds, nor any part of another run of the component: the objects that are
// this placement's alone.
func (e *Engine) unshared(entry *v1beta1.CompositionEntry) *v1beta1.CompositionEntry {
	if len(entry.Records) == 0 {
		return entry
	}
	others := append(e.Store.List(), e.Store.Retired()...)
	own := *entry
	own.Records = nil
	for _, mine := range entry.Records {
		if !heldElsewhere(others, entry, mine) {
			own.Records = append(own.Records, mine)
		}
	}
	return &own
}

// heldElsewhere reports whether another placement of entry's part, or any part
// of another run of its component, records the same object as rec.
func heldElsewhere(others []v1beta1.CompositionEntry, entry *v1beta1.CompositionEntry, rec v1beta1.CompositionRecord) bool {
	for i := range others {
		other := &others[i]
		if !anotherRun(others, other, entry) && (other.Path != entry.Path || resourcetracker.SameEntry(other, entry)) {
			continue
		}
		for _, theirs := range other.Records {
			if rec.Kind == theirs.Kind && sameJSON(rec.ID, theirs.ID) {
				return true
			}
		}
	}
	return false
}

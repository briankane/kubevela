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

// heldStore is a Store that keeps the entry at path and cluster unhealthy, for
// the reason given.
type heldStore struct {
	Store
	path, cluster, reason string
}

func (s heldStore) Save(ctx context.Context, entry *v1beta1.CompositionEntry) error {
	if entry.Path == s.path && Cluster(entry.Cluster) == Cluster(s.cluster) {
		held := *entry
		held.Healthy, held.Message = false, s.reason
		entry = &held
	}
	return s.Store.Save(ctx, entry)
}

// heldDefinitions are Definitions that answer with what the part at path, and
// its parts, were made with.
type heldDefinitions struct {
	Definitions
	of      *Engine
	path    string
	cluster string
}

func (d heldDefinitions) Get(ctx context.Context, typ string) (*Definition, error) {
	for _, entry := range d.of.Store.List() {
		if entry.Type == typ && Cluster(entry.Cluster) == Cluster(d.cluster) && (entry.Path == d.path || strings.HasPrefix(entry.Path, d.path+"/")) {
			return d.of.definitionOf(ctx, &entry)
		}
	}
	return d.Definitions.Get(ctx, typ)
}

func (d heldDefinitions) Kept(definition, revision string) *Definition {
	if kept, ok := d.Definitions.(KeptDefinitions); ok {
		return kept.Kept(definition, revision)
	}
	return nil
}

func (e *Engine) sameType(ctx context.Context, a, b string) (bool, error) {
	if withoutVersion(a) == withoutVersion(b) {
		return true, nil
	}
	if e.SameType == nil {
		return false, nil
	}
	return e.SameType(ctx, a, b)
}

// retypes reports whether typ is another type than the part entry is of, which
// has made something already. A component's own type is retire's concern.
func (e *Engine) retypes(ctx context.Context, entry *v1beta1.CompositionEntry, typ string) (bool, error) {
	if entry.Type == "" || !resourcetracker.IsPart(*entry) || madeNothing(entry) {
		return false, nil
	}
	same, err := e.sameType(ctx, entry.Type, typ)
	return !same, err
}

func madeNothing(entry *v1beta1.CompositionEntry) bool {
	return !entry.Settled && entry.Outputs == nil &&
		len(entry.Records) == 0 && len(entry.Objects) == 0 && len(entry.Children) == 0 && len(entry.Secrets) == 0
}

// holdType goes on reconciling a part as the type it is, with what it last ran
// with, where its composition now has it as typ: the part is not healthy until
// its author puts that back or gives the new part another name.
func (e *Engine) holdType(ctx context.Context, entry *v1beta1.CompositionEntry, typ string, outputs workflowv1alpha1.StepOutputs, p Placement) (*nodeResult, error) {
	ways := "put the type back in the composition, or give the new part another name"
	if e.Migrations != nil {
		ways = "put the type back in the composition, give the new part another name, or have an OperationTemplate that migrates the one to the other"
	}
	reason := fmt.Sprintf("can't change from %s to %s, as what it made would be left behind: %s", entry.Type, typ, ways)
	as := *e
	as.Store = heldStore{Store: e.Store, path: entry.Path, cluster: p.Cluster, reason: reason}
	as.Definitions = heldDefinitions{Definitions: e.Definitions, of: e, path: entry.Path, cluster: p.Cluster}
	out, err := as.reconcile(ctx, entry.Path, entry.Type, mapOf(entry.Properties), outputs, p)
	if err != nil {
		return nil, err
	}
	out.Healthy, out.Message, out.Next = false, reason, soonest(out.Next, e.recheck())
	if len(out.Errs) > 0 {
		// What reads the part goes on with what it last gave.
		out.Message += " (" + strings.Join(out.Errs, "; ") + ")"
		out.Errs, out.Settled, out.Outputs = nil, entry.Settled, mapOf(entry.Outputs)
	}
	if e.unanswered != nil {
		e.unanswered(entry.Path, entry.Cluster, reason)
	}
	kept := e.Store.Get(entry.Path, p.Cluster)
	if kept == nil || (!kept.Healthy && kept.Message == out.Message) {
		return out, nil
	}
	kept.Healthy, kept.Message = false, out.Message
	return out, e.Store.Save(ctx, kept)
}

// hubParents are the clusters of entries that have the part at path hub-only,
// as a type that is the same as typ.
func (e *Engine) hubParents(ctx context.Context, entries []v1beta1.CompositionEntry, path, typ string) ([]v1beta1.CompositionEntry, error) {
	i := strings.LastIndex(path, "/")
	var out []v1beta1.CompositionEntry
	for _, parent := range entries {
		if parent.Path != path[:i] {
			continue
		}
		for _, c := range parent.Children {
			if c.Name != path[i+1:] || !c.HubOnly {
				continue
			}
			same, err := e.sameType(ctx, c.Type, typ)
			if err != nil {
				return nil, err
			}
			if same {
				out = append(out, parent)
			}
		}
	}
	slices.SortFunc(out, func(a, b v1beta1.CompositionEntry) int {
		return slices.Compare([]string{a.Retired, a.Cluster}, []string{b.Retired, b.Cluster})
	})
	return out, nil
}

// replaces finds whether hub, which asker asks for as another type, is of a
// type that the component had: was is that type, and waits are the other
// placements that have it still. It is "" where the part's composition changed
// instead.
func (e *Engine) replaces(ctx context.Context, hub *v1beta1.CompositionEntry, asker string) (was string, waits []string, err error) {
	retired, err := e.hubParents(ctx, e.Store.Retired(), hub.Path, hub.Type)
	if err != nil || len(retired) == 0 {
		return "", nil, err
	}
	current, err := e.hubParents(ctx, e.Store.List(), hub.Path, hub.Type)
	if err != nil {
		return "", nil, err
	}
	for _, parent := range current {
		if Cluster(parent.Cluster) != Cluster(asker) {
			waits = append(waits, Cluster(parent.Cluster))
		}
	}
	return retired[0].Retired, waits, nil
}

// lastOfType reports whether the component in cluster, of the type it was where
// that is given, is the last to have hub as the type it is, while the others
// that ask for hub are of another type of component, and have it as another.
func (e *Engine) lastOfType(ctx context.Context, hub *v1beta1.CompositionEntry, cluster, as string) (bool, error) {
	all := append(e.Store.List(), e.Store.Retired()...)
	have, err := e.hubParents(ctx, all, hub.Path, hub.Type)
	if err != nil || len(have) != 1 || have[0].Retired != as || Cluster(have[0].Cluster) != Cluster(cluster) {
		return false, err
	}
	typeOf := func(parent v1beta1.CompositionEntry) string {
		root := &v1beta1.CompositionEntry{Path: componentOf(parent.Path), Cluster: parent.Cluster, Retired: parent.Retired}
		for i := range all {
			if resourcetracker.SameEntry(&all[i], root) {
				return all[i].Type
			}
		}
		return ""
	}
	others := false
	for _, parent := range all {
		i := strings.LastIndex(hub.Path, "/")
		if parent.Path != hub.Path[:i] || resourcetracker.SameEntry(&parent, &have[0]) ||
			!slices.ContainsFunc(parent.Children, func(c v1beta1.CompositionChild) bool { return c.Name == hub.Path[i+1:] && c.HubOnly }) {
			continue
		}
		same, err := e.sameType(ctx, typeOf(parent), typeOf(have[0]))
		if err != nil || same {
			return false, err
		}
		others = true
	}
	return others, nil
}

// setAside retires hub and its parts as was, for the placements that are
// retired as that to go on asking for.
func (e *Engine) setAside(ctx context.Context, hub *v1beta1.CompositionEntry, was string) error {
	retired, err := e.hubParents(ctx, e.Store.Retired(), hub.Path, hub.Type)
	if err != nil {
		return err
	}
	asks := hub.Asks
	hub.Asks = nil
	for _, parent := range retired {
		if parent.Retired == was {
			hub.Asks = setAsk(hub.Asks, Cluster(parent.Cluster), askOf(asks, parent.Cluster))
		}
	}
	if err := e.Store.Save(ctx, hub); err != nil {
		return err
	}
	return e.Store.Retire(ctx, hub.Path, hubCluster, "", was)
}

// bringBack is the hub-only part at path that was set aside, current again
// where it is of type typ, or nil.
func (e *Engine) bringBack(ctx context.Context, path, typ string) (*v1beta1.CompositionEntry, error) {
	for _, entry := range e.Store.Retired() {
		if entry.Path != path || len(entry.Asks) == 0 || entry.Replaced {
			continue
		}
		same, err := e.sameType(ctx, entry.Type, typ)
		if err != nil {
			return nil, err
		}
		if same {
			if err := e.Store.Retire(ctx, path, hubCluster, entry.Retired, ""); err != nil {
				return nil, err
			}
			return e.Store.Get(path, hubCluster), nil
		}
	}
	return nil, nil
}

// replaceHub makes way at the hub for asker's part of type typ, where hub is
// what the component's old type had there. It returns what typ has there
// already, or nil, and the asks of the placements that want that.
func (e *Engine) replaceHub(ctx context.Context, hub *v1beta1.CompositionEntry, was, typ string) (*v1beta1.CompositionEntry, []v1beta1.CompositionAsk, error) {
	asking, err := e.hubParents(ctx, e.Store.List(), hub.Path, typ)
	if err != nil {
		return nil, nil, err
	}
	var asks []v1beta1.CompositionAsk
	for _, parent := range asking {
		if hash := askOf(hub.Asks, parent.Cluster); hash != "" {
			asks = setAsk(asks, Cluster(parent.Cluster), hash)
		}
	}
	if err := e.setAside(ctx, hub, was); err != nil {
		return nil, nil, err
	}
	back, err := e.bringBack(ctx, hub.Path, typ)
	return back, asks, err
}

func askOf(asks []v1beta1.CompositionAsk, cluster string) string {
	for _, a := range asks {
		if a.Cluster == Cluster(cluster) {
			return a.InputHash
		}
	}
	return ""
}

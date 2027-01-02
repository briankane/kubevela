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
	"sync"

	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// hubCluster is where hub-only parts run.
const hubCluster = "local"

// hubLocks serialise the work on each hub-only part: a deploy runs its
// placements at once, and each reads, changes and saves the part's whole entry.
var hubLocks sync.Map

// lockHub holds the hub-only part at path of e's Application until the
// returned func is called.
func (e *Engine) lockHub(path string) func() {
	l, _ := hubLocks.LoadOrStore(e.App.Namespace+"/"+e.App.Name+"/"+path, &sync.Mutex{})
	mu := l.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// clusterOf is where entry's child c runs: the hub for a hub-only part, else
// entry's own cluster.
func clusterOf(entry *v1beta1.CompositionEntry, c v1beta1.CompositionChild) string {
	if c.HubOnly {
		return hubCluster
	}
	return entry.Cluster
}

// hubPlacement is where a hub-only part runs, in the Application's namespace.
func (e *Engine) hubPlacement() Placement {
	return Placement{Cluster: hubCluster, Namespace: e.App.Namespace}
}

// askHub reconciles the hub-only part at path for the placement asking, once
// every placement asking for it asks with the same inputs.
func (e *Engine) askHub(ctx context.Context, path, typ string, properties map[string]any, outputs workflowv1alpha1.StepOutputs, asker string) (*nodeResult, error) {
	def, err := e.Definitions.Get(ctx, typ)
	if err != nil {
		return &nodeResult{Errs: []string{err.Error()}, Message: err.Error(), Next: e.recheck()}, nil //nolint:nilerr // reported in the result, as reconcile does
	}
	p := e.hubPlacement()
	hash, err := inputHash(def.Revision, properties, p)
	if err != nil {
		return nil, err
	}
	defer e.lockHub(path)()
	hub := e.Store.Get(path, hubCluster)
	if hub != nil && hub.Leaving != nil {
		// Nothing asked for it any more.
		hub.Asks = nil
	}
	retyped := false
	var asks []v1beta1.CompositionAsk
	if hub != nil {
		if retyped, err = e.retypes(ctx, hub, typ); err != nil {
			return nil, err
		}
	}
	if retyped {
		was, waits, err := e.replaces(ctx, hub, asker)
		if err != nil {
			return nil, err
		}
		if len(waits) > 0 {
			hub.Asks = setAsk(hub.Asks, asker, hash)
			return e.awaitAgreement(ctx, hub, append(waits, asker))
		}
		if was != "" {
			if hub, asks, err = e.replaceHub(ctx, hub, was, typ); err != nil {
				return nil, err
			}
			retyped = false
		}
	}
	moves, err := e.moves(ctx, hub, typ)
	if err != nil {
		return nil, err
	}
	if moves && retyped {
		// It is migrated once for all of them.
		have, err := e.hubParents(ctx, e.Store.List(), hub.Path, hub.Type)
		if err != nil {
			return nil, err
		}
		have = slices.DeleteFunc(have, func(parent v1beta1.CompositionEntry) bool { return Cluster(parent.Cluster) == Cluster(asker) })
		if len(have) > 0 {
			waits := []string{asker}
			for _, parent := range have {
				waits = append(waits, Cluster(parent.Cluster))
			}
			slices.Sort(waits)
			hub.Asks = setAsk(hub.Asks, asker, hash)
			return e.awaitAgreement(ctx, hub, waits)
		}
	}
	if hub == nil {
		hub = &v1beta1.CompositionEntry{Path: path, Cluster: hubCluster, Namespace: p.Namespace, Type: typ}
	}
	for _, a := range append(asks, v1beta1.CompositionAsk{Cluster: asker, InputHash: hash}) {
		hub.Asks = setAsk(hub.Asks, a.Cluster, a.InputHash)
	}
	if err := e.Store.Save(ctx, hub); err != nil {
		return nil, err
	}
	if differ := disagreeing(hub.Asks); differ != nil && (!retyped || moves) {
		return e.awaitAgreement(ctx, hub, differ)
	}
	return e.reconcile(ctx, path, typ, properties, outputs, p)
}

// rereadHub reconciles a hub-only part with what it last applied, as a
// placement whose own inputs are unchanged does with its other parts. It is nil
// where the part is there to be made, or replaced, by asking for it again.
func (e *Engine) rereadHub(ctx context.Context, path string, c v1beta1.CompositionChild) (*nodeResult, error) {
	defer e.lockHub(path)()
	hub := e.Store.Get(path, hubCluster)
	if hub == nil {
		return nil, nil
	}
	retyped, err := e.retypes(ctx, hub, c.Type)
	if err != nil {
		return nil, err
	}
	differ := disagreeing(hub.Asks)
	if retyped {
		was, waits, err := e.replaces(ctx, hub, "")
		switch {
		case err != nil:
			return nil, err
		case len(waits) > 0:
			return e.awaitAgreement(ctx, hub, waits)
		case was != "":
			return nil, nil
		}
		differ = nil
	}
	if differ != nil {
		return e.awaitAgreement(ctx, hub, differ)
	}
	return e.reconcile(ctx, hub.Path, c.Type, mapOf(hub.Properties), c.Outputs, e.hubPlacement())
}

// awaitAgreement keeps a hub-only part as it is while its placements ask for
// it differently, and says which.
func (e *Engine) awaitAgreement(ctx context.Context, hub *v1beta1.CompositionEntry, differ []string) (*nodeResult, error) {
	hub.Message = fmt.Sprintf("%s waits for its placements to agree: %s ask for it differently", hub.Path, strings.Join(differ, ", "))
	if err := e.Store.Save(ctx, hub); err != nil {
		return nil, err
	}
	is := e.standing(hub)
	out := &nodeResult{Settled: is.Settled, Healthy: hub.Healthy, Failed: hub.Failed, Message: hub.Message, Next: e.recheck()}
	if is.Settled {
		out.Outputs = mapOf(is.Outputs)
	}
	return out, nil
}

// leaveHub stops cluster's placement asking for the hub-only part at path,
// unless it asks as another type of the component as well. Once nothing asks
// for the part as the type it is, last is given the engine it runs with, to delete it or let go
// of it; it keeps its last ask until it is gone.
func (e *Engine) leaveHub(ctx context.Context, path, cluster string, last func(*Engine) error) error {
	defer e.lockHub(path)()
	if _, was := e.Store.(retiredStore); was {
		// The part was replaced with the component's type.
		if hub := e.Store.Get(path, hubCluster); hub != nil {
			hub.Asks = slices.DeleteFunc(hub.Asks, func(a v1beta1.CompositionAsk) bool { return a.Cluster == cluster })
			if len(hub.Asks) == 0 {
				return last(e)
			}
			return e.Store.Save(ctx, hub)
		}
	}
	current, as := e.current()
	hub := current.Store.Get(path, hubCluster)
	if hub == nil {
		return nil
	}
	if gone, err := current.lastOfType(ctx, hub, cluster, as); err != nil {
		return err
	} else if gone {
		return last(current)
	}
	if current.hasChild(path, cluster, true, func(parent v1beta1.CompositionEntry) bool { return parent.Retired != as }) {
		return nil
	}
	asks := slices.DeleteFunc(slices.Clone(hub.Asks), func(a v1beta1.CompositionAsk) bool { return a.Cluster == cluster })
	// The hub's placement may have a part of its own there now.
	own := current.hasChild(path, hubCluster, false, func(parent v1beta1.CompositionEntry) bool { return parent.Retired == "" })
	if len(asks) == 0 && !own {
		return last(current)
	}
	hub.Asks = asks
	return current.Store.Save(ctx, hub)
}

// hasChild reports whether an entry in cluster that of holds for has the part
// at path as its child, hub-only or not.
func (e *Engine) hasChild(path, cluster string, hubOnly bool, of func(v1beta1.CompositionEntry) bool) bool {
	i := strings.LastIndex(path, "/")
	return slices.ContainsFunc(append(e.Store.List(), e.Store.Retired()...), func(parent v1beta1.CompositionEntry) bool {
		return parent.Path == path[:i] && Cluster(parent.Cluster) == Cluster(cluster) && of(parent) &&
			slices.ContainsFunc(parent.Children, func(c v1beta1.CompositionChild) bool { return c.Name == path[i+1:] && c.HubOnly == hubOnly })
	})
}

func setAsk(asks []v1beta1.CompositionAsk, cluster, hash string) []v1beta1.CompositionAsk {
	for i := range asks {
		if asks[i].Cluster == cluster {
			asks[i].InputHash = hash
			return asks
		}
	}
	asks = append(asks, v1beta1.CompositionAsk{Cluster: cluster, InputHash: hash})
	slices.SortFunc(asks, func(a, b v1beta1.CompositionAsk) int { return strings.Compare(a.Cluster, b.Cluster) })
	return asks
}

// disagreeing names every placement asking when they don't all ask with
// the same inputs, and is nil when they do.
func disagreeing(asks []v1beta1.CompositionAsk) []string {
	for _, a := range asks {
		if a.InputHash != asks[0].InputHash {
			names := make([]string, 0, len(asks))
			for _, a := range asks {
				names = append(names, a.Cluster)
			}
			return names
		}
	}
	return nil
}

// placementsKey is how a template reads every placement's parts.
const placementsKey = "context.placements"

// placementsView is context.placements for the composition at path: by
// cluster it is in as the type that e is for, the outputs of each part settled there, hub-only parts aside.
func (e *Engine) placementsView(path string) map[string]any {
	view := map[string]any{}
	for _, other := range e.placements() {
		if other.Path != path {
			continue
		}
		parts := map[string]any{}
		for _, c := range other.Children {
			if c.HubOnly {
				continue
			}
			child := e.standing(e.Store.Get(path+"/"+c.Name, other.Cluster))
			if child == nil || !child.Settled {
				continue
			}
			outputs := mapOf(child.Outputs)
			if outputs == nil {
				outputs = map[string]any{}
			}
			parts[c.Name] = map[string]any{"outputs": outputs}
		}
		view[other.Cluster] = parts
	}
	return view
}

// placementsFor is context.placements for def's runs at path, nil when def
// doesn't read it.
func (e *Engine) placementsFor(def *Definition, path string) map[string]any {
	if !strings.Contains(def.Template, placementsKey) {
		return nil
	}
	return e.placementsView(path)
}

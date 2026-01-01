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
	"encoding/json"
	"fmt"
	"slices"
	"sort"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/pkg/errors"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/composition"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// PlanOptions are PlanApplication's options.
type PlanOptions struct {
	// Trackers reads the Application's ResourceTrackers, for a cli acting as
	// someone who may not read them; cli when nil. It is used for that
	// Application's own trackers only.
	Trackers client.Client
}

// ComponentPlan is what applying app would do to one composition component
// at one cluster.
type ComponentPlan struct {
	Component string
	Cluster   string
	Plan      *composition.PlanResult
}

// PlanApplication reports what applying app, as given, would change through
// its composition components, against what the cluster's copy of app has
// recorded: each component at each cluster its entries name (the hub for one
// not yet run), then what removing the components app no longer has would
// do. It changes nothing. compiler, nil for the controller's, must hold the
// guarded vela/http.
func PlanApplication(ctx context.Context, cli client.Client, app *v1beta1.Application, compiler *cuex.Compiler, opts ...PlanOptions) ([]ComponentPlan, error) {
	var o PlanOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	trackers := o.Trackers
	if trackers == nil {
		trackers = cli
	}
	if compiler == nil {
		compiler = velacuex.CompositionCompiler.Get()
	}
	store := composition.NewMemoryStore()
	live := &v1beta1.Application{}
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(app), live); {
	case err == nil:
		root, _, _, _, err := appkeeper.ListApplicationResourceTrackers(ctx, trackers, live)
		if err != nil {
			return nil, err
		}
		if root != nil {
			for i := range root.Spec.Compositions {
				if err := store.Save(ctx, &root.Spec.Compositions[i]); err != nil {
					return nil, err
				}
			}
		}
	case client.IgnoreNotFound(err) != nil:
		return nil, err
	}
	h := &AppHandler{Client: cli, app: app}
	defs := &compositionDefinitions{h: h, cache: map[string]*composition.Definition{}}
	settings, err := compositionDriftSettings(ctx, cli)
	if err != nil {
		return nil, err
	}
	// A preview's reads count against the same APIs, so its process holds
	// to the same limits.
	if err := limitCompositionHosts(ctx, cli); err != nil {
		return nil, err
	}
	ctx = velaconfig.WithConsumerNamespace(ctx, app.Namespace)
	var out []ComponentPlan
	kept := map[string]bool{}
	templates := &plannedTemplates{cli: cli}
	removals := &plannedRemovalTemplates{cli: cli}
	migrates := utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) && !DisableAllApplicationRevision
	for _, comp := range app.Spec.Components {
		def, err := defs.Get(ctx, comp.Type)
		if errors.Is(err, errNotHonoured) {
			return nil, err
		}
		if err != nil || !def.Composition {
			continue
		}
		props := map[string]any{}
		if comp.Properties != nil && len(comp.Properties.Raw) > 0 {
			if err := json.Unmarshal(comp.Properties.Raw, &props); err != nil {
				return nil, errors.Wrapf(err, "component %s properties", comp.Name)
			}
		}
		drift, err := composition.PolicyFor(app, comp.Name, settings)
		if err != nil {
			return nil, err
		}
		engine := &composition.Engine{Compiler: compiler, Definitions: defs, Store: store,
			App: composition.App{Name: app.Name, Namespace: app.Namespace}, Drift: drift,
			ReadInterval: composition.DefaultReadInterval, RunScope: h.compositionScope, SameType: h.sameType}
		if migrates {
			engine.Retires = h.retires
		}
		left := &plannedLeftovers{plannedTemplates: templates, h: h, known: map[string]bool{}}
		var plans []*composition.PlanResult
		for _, cluster := range rootClustersOf(store, comp.Name) {
			kept[comp.Name+"@"+cluster] = true
			moves := &plannedMoves{plannedTemplates: templates}
			goes := removals.start(engine)
			if migrates {
				engine.Migrations = moves
			}
			plan, err := engine.Plan(ctx, comp.Name, comp.Type, props,
				composition.Placement{Cluster: cluster, Namespace: app.Namespace})
			if err != nil {
				return nil, fmt.Errorf("planning %s at %s: %w", comp.Name, cluster, err)
			}
			plan.Migrations, plan.Removals = moves.of, goes.of
			out = append(out, ComponentPlan{Component: comp.Name, Cluster: cluster, Plan: plan})
			plans = append(plans, plan)
		}
		was, err := engine.PlanRetired(ctx, comp.Name, plans, func(e v1beta1.CompositionEntry) bool {
			if resourcetracker.IsPart(e) {
				return templates.keep(ctx, e)
			}
			return left.kept(ctx, comp, e.Retired)
		})
		if err != nil {
			return nil, fmt.Errorf("planning what %s was: %w", comp.Name, err)
		}
		left.report(was)
		if len(was.Changes) > 0 {
			out = append(out, ComponentPlan{Component: comp.Name, Plan: was})
		}
	}
	engine := &composition.Engine{Compiler: compiler, Definitions: defs, Store: store,
		App: composition.App{Name: app.Name, Namespace: app.Namespace}, RunScope: h.compositionScope, SameType: h.sameType}
	left := &plannedLeftovers{plannedTemplates: templates, h: h, known: map[string]bool{}}
	goes := removals.start(engine)
	removed, err := engine.PlanPrune(ctx, func(e v1beta1.CompositionEntry) bool {
		return kept[rootOf(e.Path)+"@"+e.Cluster]
	}, func(e v1beta1.CompositionEntry) bool {
		if !migrates {
			return false
		}
		i := slices.IndexFunc(app.Spec.Components, func(c common.ApplicationComponent) bool { return c.Name == e.Path })
		return i >= 0 && left.kept(ctx, app.Spec.Components[i], e.Type)
	})
	if err != nil {
		return nil, err
	}
	left.report(removed)
	removed.Removals = goes.of
	if len(removed.Changes)+len(removed.Removals) > 0 {
		out = append(out, ComponentPlan{Plan: removed})
	}
	return out, nil
}

// plannedLeftovers is what migrations do with what components were. What
// decides that is said to be unknown where whoever asks may not read it.
type plannedLeftovers struct {
	*plannedTemplates
	h        *AppHandler
	known    map[string]bool
	problems []string
}

// plannedTemplates are the OperationTemplates that migrate, read once they are asked for.
type plannedTemplates struct {
	cli    client.Client
	read   bool
	unread error
	all    []*v2alpha1.OperationTemplate
}

// pick is the one that migrates from one type to another, or nil. l.unread is set where they could not be read.
func (l *plannedTemplates) pick(ctx context.Context, from, to string) (*v2alpha1.OperationTemplate, error) {
	if !l.read {
		l.all, l.unread = operation.Migrations(ctx, l.cli)
		l.read = true
	}
	return operation.PickMigration(l.all, from, to)
}

// keep reports whether what a part made as e stays once it has been migrated.
func (l *plannedTemplates) keep(ctx context.Context, e v1beta1.CompositionEntry) bool {
	if e.Migrating == nil {
		return false
	}
	tmpl, err := l.pick(ctx, e.Migrating.From, e.Migrating.To)
	return err == nil && tmpl != nil && tmpl.Spec.Attach.Migration().Leftovers == v2alpha1.OperationLeftoversKeep
}

// plannedMoves has a preview show each part that is migrated as it is once that is over, and says which those are.
type plannedMoves struct {
	*plannedTemplates
	of []composition.PlannedMigration
}

var _ composition.Migrations = (*plannedMoves)(nil)

// Plan implements composition.Migrations.
func (p *plannedMoves) Plan(ctx context.Context, m *composition.Move) (bool, error) {
	tmpl, err := p.pick(ctx, m.From, m.To)
	if p.unread != nil {
		return false, fmt.Errorf("whether a migration covers it is not known: %w", p.unread)
	}
	return tmpl != nil, err
}

// Stand implements composition.Migrations.
func (p *plannedMoves) Stand(ctx context.Context, m composition.Move) (*composition.Stand, error) {
	move := composition.PlannedMigration{Path: m.Path, Cluster: m.Cluster, From: m.From, To: m.To}
	if tmpl, err := p.pick(ctx, m.From, m.To); err == nil && tmpl != nil {
		move.Template = tmpl.Name
	}
	if !slices.Contains(p.of, move) {
		p.of = append(p.of, move)
	}
	return &composition.Stand{Done: true}, nil
}

// Tell implements composition.Migrations.
func (p *plannedMoves) Tell(context.Context, composition.Move, bool, string) error { return nil }

// End implements composition.Migrations.
func (p *plannedMoves) End(context.Context, composition.Move) (string, error) { return "", nil }

// plannedRemovalTemplates are the OperationTemplates that run before a component is removed, read once they are asked for.
type plannedRemovalTemplates struct {
	cli  client.Client
	read bool
	all  []*v2alpha1.OperationTemplate
	err  error
}

// start has engine hold no part, and say which an Operation runs for.
func (t *plannedRemovalTemplates) start(engine *composition.Engine) *plannedRemovals {
	p := &plannedRemovals{plannedRemovalTemplates: t}
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) && !DisableAllApplicationRevision && engine.App.Namespace != oam.SystemDefinitionNamespace {
		engine.Removals = p
	}
	return p
}

// pick is the one for a part of type typ, or nil.
func (t *plannedRemovalTemplates) pick(ctx context.Context, typ string) (*v2alpha1.OperationTemplate, error) {
	if !t.read {
		t.all, t.err = operation.ComponentRemovals(ctx, t.cli)
		t.read = true
	}
	if t.err != nil {
		return nil, fmt.Errorf("whether an Operation runs before it goes is not known: %w", t.err)
	}
	return operation.PickComponentRemoval(t.all, typ)
}

// plannedRemovals has a preview show each part that an Operation runs for as gone, and says which those are.
type plannedRemovals struct {
	*plannedRemovalTemplates
	of []composition.PlannedRemoval
}

var _ composition.Removals = (*plannedRemovals)(nil)

// Plan implements composition.Removals.
func (p *plannedRemovals) Plan(ctx context.Context, l *composition.Leave) (bool, error) {
	tmpl, err := p.pick(ctx, l.Type)
	if l.Operation == "" {
		l.Operation = "planned"
	}
	return tmpl != nil || err != nil, nil
}

// Stand implements composition.Removals.
func (p *plannedRemovals) Stand(ctx context.Context, l composition.Leave) (string, error) {
	goes := composition.PlannedRemoval{Path: l.Path, Cluster: l.Cluster, Type: l.Type}
	tmpl, err := p.pick(ctx, l.Type)
	switch {
	case err != nil:
		goes.Refused = err.Error()
	case tmpl == nil:
		return "", nil
	default:
		goes.Template = tmpl.Name
	}
	if !slices.Contains(p.of, goes) {
		p.of = append(p.of, goes)
	}
	return goes.Refused, nil
}

// End implements composition.Removals.
func (p *plannedRemovals) End(context.Context, composition.Leave) (string, error) { return "", nil }

// kept reports whether what comp made as was stays once it is of its type.
func (l *plannedLeftovers) kept(ctx context.Context, comp common.ApplicationComponent, was string) bool {
	was = operation.WithoutVersion(was)
	key := comp.Name + "@" + was
	if keeps, asked := l.known[key]; asked {
		return keeps
	}
	l.known[key] = false
	if changes, err := l.h.retires(ctx, was, comp.Type); err != nil || !changes {
		if err != nil {
			l.problems = append(l.problems, comp.Name+": "+err.Error())
		}
		return false
	}
	tmpl, err := l.pick(ctx, was, bare(comp.Type))
	switch {
	case l.unread != nil:
		l.problems = append(l.problems, fmt.Sprintf("%s: whether what it made as %s is deleted or kept is not known: %s", comp.Name, was, l.unread))
	case err != nil:
		l.problems = append(l.problems, comp.Name+": "+err.Error())
	case tmpl == nil && !operation.ChangesTypeFreely(l.h.app):
		l.problems = append(l.problems, comp.Name+": "+operation.NoMigration(was, bare(comp.Type)))
	}
	l.known[key] = tmpl != nil && tmpl.Spec.Attach.Migration().Leftovers == v2alpha1.OperationLeftoversKeep
	return l.known[key]
}

// report has res say what could not be told.
func (l *plannedLeftovers) report(res *composition.PlanResult) {
	res.Errors = append(l.problems, res.Errors...)
	res.Waiting = append(res.Waiting, res.Errors...)
}

// rootClustersOf are the clusters store has comp's root entry at, or the hub.
func rootClustersOf(store composition.Store, comp string) []string {
	var clusters []string
	for _, e := range store.List() {
		if e.Path == comp {
			clusters = append(clusters, e.Cluster)
		}
	}
	if len(clusters) == 0 {
		return []string{multicluster.ClusterLocalName}
	}
	sort.Strings(clusters)
	return clusters
}

func rootOf(path string) string {
	for i := range path {
		if path[i] == '/' {
			return path[:i]
		}
	}
	return path
}

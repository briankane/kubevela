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
	"strings"
	"sync"

	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/cache"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

// partMigrations are the Operations that migrate parts of the Application's compositions, each named by the entry of the
// part it is for. One is started in a rollout only, and goes on whatever becomes of that.
type partMigrations struct {
	h *AppHandler
	// on does what is the same for a component.
	on *migrations

	mu sync.Mutex
	// read is whether on has what it starts with.
	read bool
	last *v1beta1.ApplicationRevision
}

var _ composition.Migrations = (*partMigrations)(nil)

// findPartMigrations is nil where nothing migrates: Operations are off, or the Application keeps no revisions. ctx is the
// reconcile's, in which KubeVela acts as itself.
func (h *AppHandler) findPartMigrations(ctx context.Context) (*partMigrations, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableCompositions) ||
		DisableAllApplicationRevision || h.currentAppRev == nil || oam.HasRecordOwner(ctx) {
		return nil, nil
	}
	p := &partMigrations{h: h, on: &migrations{ctx: ctx, cli: h.Client, app: h.app, now: h.currentAppRev}}
	if h.apiReader != nil {
		p.on.cli = cache.PastCache(h.Client, h.apiReader)
	}
	return p, p.endStale()
}

// endStale has the migrations of parts end whose component is gone or is of another type now: what that is migrated by, if
// anything, waits for the same component.
func (p *partMigrations) endStale() error {
	migrating := slices.ContainsFunc(p.h.resourceKeeper.Compositions().List(), func(e v1beta1.CompositionEntry) bool { return e.Migrating != nil })
	if !migrating {
		return nil
	}
	if err := p.load(); err != nil {
		return err
	}
	roots := p.h.resourceKeeper.Compositions().List()
	for _, op := range p.on.open() {
		typ, there := typeIn(p.on.now, op.Spec.Target.Name)
		if there && !slices.ContainsFunc(roots, func(e v1beta1.CompositionEntry) bool { return e.Path == op.Spec.Target.Name && !sameType(e.Type, typ) }) {
			continue
		}
		if err := p.on.terminate(op); err != nil {
			return err
		}
	}
	return nil
}

// load reads what on starts with, once.
func (p *partMigrations) load() error {
	if p.read {
		return nil
	}
	var err error
	if p.on.ops, err = partMigrationsOf(p.on.ctx, p.on.cli, p.h.app); err != nil {
		return err
	}
	if p.on.templates, err = operation.Migrations(p.on.ctx, p.h.Client); err != nil {
		return err
	}
	revisions, err := appkeeper.ListApplicationRevisions(p.on.ctx, p.h.Client, p.h.app.Name, p.h.app.Namespace)
	if err != nil {
		return fmt.Errorf("list the Application's revisions: %w", err)
	}
	p.last, p.read = operation.LastFinished(revisions), true
	return nil
}

// inRollout reports whether the Application is being rolled out.
func (p *partMigrations) inRollout() bool {
	wf := p.h.app.Status.Workflow
	return wf == nil || !wf.Finished
}

// Plan implements composition.Migrations.
func (p *partMigrations) Plan(_ context.Context, m *composition.Move) (bool, error) {
	if !p.inRollout() {
		return false, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return false, err
	}
	tmpl, err := operation.PickMigration(p.on.templates, m.From, m.To)
	if err != nil || tmpl == nil {
		return false, err
	}
	m.Revision = p.on.now.Name
	if p.last != nil {
		m.Revision = p.last.Name
	}
	m.Operation = operation.MigrationName(p.h.app, m.Path, normaliseCluster(m.Cluster), moveOfPart(*m), m.Since)
	return true, nil
}

func moveOfPart(m composition.Move) *v2alpha1.OperationMove {
	return &v2alpha1.OperationMove{Part: m.Path, From: m.From, To: m.To, Revision: m.Revision}
}

// Stand implements composition.Migrations.
func (p *partMigrations) Stand(_ context.Context, m composition.Move) (*composition.Stand, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return nil, err
	}
	move := moveOfPart(m)
	op := p.on.ops[m.Operation]
	if op == nil {
		what := fmt.Sprintf("from %s to %s", m.From, m.To)
		if !p.inRollout() {
			return &composition.Stand{Message: "is to be migrated " + what + " by the next rollout"}, nil
		}
		tmpl, err := operation.PickMigration(p.on.templates, m.From, m.To)
		if err == nil && tmpl == nil {
			err = errors.New(operation.NoMigration(m.From, m.To))
		}
		if err == nil {
			move.ChangedBy = p.changedBy(rootOf(m.Path))
			op, err = p.on.start(&migrationPlan{name: m.Operation, move: *move, tmpl: tmpl}, rootOf(m.Path), normaliseCluster(m.Cluster))
		}
		if err != nil {
			return &composition.Stand{Message: fmt.Sprintf("cannot be migrated %s: %s", what, err)}, nil //nolint:nilerr // it is why the part waits
		}
	}
	if op.LetsGo() {
		return &composition.Stand{Done: true}, nil
	}
	if operation.Migrating(op) != "" {
		return &composition.Stand{Apply: true, Message: appliedAs(m.To, op)}, nil
	}
	return &composition.Stand{Message: waitsFor(op, move)}, nil
}

// changedBy is who led to a migration in component: whoever last changed that, unless it is as it was last rolled out and the
// Application takes new definitions by itself.
func (p *partMigrations) changedBy(component string) string {
	return lastChangedBy(p.h.app, p.last, p.on.now.Spec.Application.Spec.Components, component)
}

// lastChangedBy is who led to what came of component, one of now, since last was rolled out: see partMigrations.changedBy.
func lastChangedBy(app *v1beta1.Application, last *v1beta1.ApplicationRevision, now []common.ApplicationComponent, component string) string {
	if app.Annotations[oam.AnnotationAutoUpdate] == "true" && last != nil && last.Spec.DecodeError() == nil {
		in := func(components []common.ApplicationComponent) *common.ApplicationComponent {
			if i := slices.IndexFunc(components, func(c common.ApplicationComponent) bool { return c.Name == component }); i >= 0 {
				return &components[i]
			}
			return nil
		}
		was, is := in(last.Spec.Application.Spec.Components), in(now)
		if was != nil && is != nil && operation.SameComponent(*was, *is) {
			return ""
		}
	}
	return operation.ChangedBy(app, component)
}

// Tell implements composition.Migrations.
func (p *partMigrations) Tell(_ context.Context, m composition.Move, healthy bool, message string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if op := p.on.ops[m.Operation]; op != nil && operation.Migrating(op) != "" {
		return p.on.tell(op, healthy, message)
	}
	return nil
}

// End implements composition.Migrations.
func (p *partMigrations) End(_ context.Context, m composition.Move) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.load(); err != nil {
		return "", err
	}
	op := p.on.ops[m.Operation]
	if op == nil || op.IsTerminal() {
		return "", nil
	}
	if err := p.on.terminate(op); err != nil {
		return "", err
	}
	return waitsToEnd(op), nil
}

// status is what the status of a part that m holds says of it, or nil where no Operation is there for it yet.
func (p *partMigrations) status(m *v1beta1.CompositionMigration) *common.ComponentMigrationStatus {
	if p == nil || m == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if op := p.on.ops[m.Operation]; op != nil {
		return migrationStatus(op, m.From, m.To)
	}
	return nil
}

// partLeftOver reports whether e, which a part was before it was migrated, is let go of rather than deleted: it was migrated by
// a template that keeps what is left over.
func partLeftOver(ops map[string]*v2alpha1.Operation, e v1beta1.CompositionEntry) bool {
	if !e.Replaced || e.Retired == "" {
		return false
	}
	for _, op := range ops {
		if m := op.Spec.Migration; op.LetsGo() && keepsLeftovers(op) && m.Part == e.Path && sameType(m.From, e.Type) &&
			slices.Contains(op.Spec.Clusters, normaliseCluster(e.Cluster)) {
			return true
		}
	}
	return false
}

// inMove reports whether e is, or is in, a part that is migrating, among entries.
func inMove(entries []v1beta1.CompositionEntry, e v1beta1.CompositionEntry) bool {
	return slices.ContainsFunc(entries, func(of v1beta1.CompositionEntry) bool {
		return of.Migrating != nil && of.Retired == "" && normaliseCluster(of.Cluster) == normaliseCluster(e.Cluster) &&
			(e.Path == of.Path || strings.HasPrefix(e.Path, of.Path+"/"))
	})
}

// ReadPart is the part of a composition that entry is, as a component of the name its objects have: what it is, how it is and
// what it has. It is read, and nothing of it is applied.
func (h *AppHandler) ReadPart(ctx context.Context, appParser *appfile.Parser, af *appfile.Appfile, entry *v1beta1.CompositionEntry) (common.ApplicationComponent, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
	c := composition.PlainComponent{Path: entry.Path, Type: entry.Type, Properties: map[string]any{},
		Placement: composition.Placement{Cluster: composition.Cluster(entry.Cluster), Namespace: entry.Namespace}}
	r := &composition.Result{Settled: entry.Settled, Healthy: entry.Healthy, Failed: entry.Failed, Message: entry.Message}
	for _, in := range []struct {
		from *runtime.RawExtension
		to   *map[string]any
	}{{entry.Properties, &c.Properties}, {entry.Outputs, &r.Outputs}} {
		if in.from == nil || len(in.from.Raw) == 0 {
			continue
		}
		if err := json.Unmarshal(in.from.Raw, in.to); err != nil {
			return common.ApplicationComponent{}, nil, nil, nil, err
		}
	}
	comp, err := partComponent(c)
	if err != nil {
		return comp, nil, nil, nil, err
	}
	if len(entry.Objects) == 0 {
		if entry.Migrating != nil {
			// It was healthy when its migration began, which is what its entry says since.
			r.Healthy, r.Message = r.Settled, ""
		}
		h.statusDetails.Store(comp.Name, r.Outputs)
		_, status, output := compositionHealth(comp, entry.Cluster, entry.Namespace, r)
		return comp, status, output, nil, nil
	}
	plain := &plainParts{h: h, appParser: appParser, af: af}
	wl, _, rctx, err := plain.render(ctx, c)
	if err != nil {
		return comp, nil, nil, nil, err
	}
	status, output, outputs, _, err := h.collectHealthStatus(rctx, wl, c.Placement.Namespace, false)
	return comp, status, output, outputs, err
}

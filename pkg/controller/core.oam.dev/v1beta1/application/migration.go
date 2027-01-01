/*
Copyright 2023 The KubeVela Authors.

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
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"cuelang.org/go/cue"
	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlEvent "sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/cache"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// migrationRequeue is how soon a rollout that is done but for a migration looks at it again.
const migrationRequeue = 5 * time.Second

// migrations are the components of an Application whose type changes in this rollout and the Operations that migrate them,
// one for each cluster, started when the rollout gets to the component there. Until it has Succeeded, the component is
// neither applied nor kept from drifting in that cluster. A nil one holds nothing.
type migrations struct {
	// ctx is the reconcile's, in which KubeVela acts as itself.
	ctx context.Context //nolint:containedctx // steps call with one that acts as the Application's requester
	cli client.Client
	app *v1beta1.Application
	now *v1beta1.ApplicationRevision

	templates []*v2alpha1.OperationTemplate
	revisions []v1beta1.ApplicationRevision
	trackers  resourcetracker.Trackers

	mu sync.Mutex
	// ops are those the Application's rollouts started, by name.
	ops map[string]*v2alpha1.Operation
}

// hadType is a type a component had in a cluster before this rollout.
type hadType struct {
	typ      string
	revision string
	finished metav1.Time
}

// migrationPlan is how a component gets from the type it had to the one it has now.
type migrationPlan struct {
	name string
	move v2alpha1.OperationMove
	tmpl *v2alpha1.OperationTemplate
}

// findMigrations reads what tells which components change type. It is nil where the gate is off, no rollout is under way,
// or none of them has ever been of another.
func (h *AppHandler) findMigrations(ctx context.Context) (*migrations, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || h.currentAppRev == nil {
		return nil, nil
	}
	if oam.HasRecordOwner(ctx) {
		// An Operation finds what it migrates by its stored Application.
		return nil, nil
	}
	m := &migrations{ctx: ctx, cli: h.Client, app: h.app, now: h.currentAppRev}
	if h.apiReader != nil {
		// A type taken for the one before last would be migrated from in place of the last.
		m.cli = cache.PastCache(h.Client, h.apiReader)
	}
	var err error
	if m.ops, err = migrationsOf(ctx, h.Client, h.app); err != nil {
		return nil, err
	}
	if wf := h.app.Status.Workflow; wf != nil && wf.Finished && len(m.open()) == 0 {
		return nil, nil
	}
	if m.templates, err = operation.Migrations(ctx, h.Client); err != nil {
		return nil, err
	}
	if len(m.ops) == 0 && !slices.ContainsFunc(m.now.Spec.Application.Spec.Components, func(c common.ApplicationComponent) bool { return m.reachable(c.Type) }) {
		if m.revisions, err = appkeeper.ListApplicationRevisions(ctx, h.Client, h.app.Name, h.app.Namespace); err != nil {
			return nil, fmt.Errorf("list the Application's revisions: %w", err)
		}
		if !m.changed() {
			return nil, nil
		}
	}
	if m.ops, err = migrationsOf(ctx, m.cli, h.app); err != nil {
		return nil, err
	}
	if m.revisions, err = appkeeper.ListApplicationRevisions(ctx, m.cli, h.app.Name, h.app.Namespace); err != nil {
		return nil, fmt.Errorf("list the Application's revisions: %w", err)
	}
	if m.trackers, err = appkeeper.NewAppResourceTracker(h.app).LoadTrackers(ctx, m.cli); err != nil {
		return nil, fmt.Errorf("find what the Application has dispatched: %w", err)
	}
	for _, op := range m.open() {
		if typ, there := typeIn(m.now, op.Spec.Target.Name); !there || !sameType(typ, op.Spec.Migration.To) {
			if err := m.terminate(op); err != nil {
				return nil, err
			}
		}
	}
	return m, nil
}

// migrationsOf are the migrations of components that app's rollouts started, by name.
func migrationsOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) (map[string]*v2alpha1.Operation, error) {
	return migrationsWhere(ctx, cli, app, func(m *v2alpha1.OperationMove) bool { return m.Part == "" })
}

// partMigrationsOf are those of parts of its compositions.
func partMigrationsOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) (map[string]*v2alpha1.Operation, error) {
	return migrationsWhere(ctx, cli, app, func(m *v2alpha1.OperationMove) bool { return m.Part != "" })
}

func migrationsWhere(ctx context.Context, cli client.Reader, app *v1beta1.Application, is func(*v2alpha1.OperationMove) bool) (map[string]*v2alpha1.Operation, error) {
	list := &v2alpha1.OperationList{}
	if err := cli.List(ctx, list, client.InNamespace(app.Namespace)); err != nil {
		return nil, fmt.Errorf("list the Application's migrations: %w", err)
	}
	out := map[string]*v2alpha1.Operation{}
	for i := range list.Items {
		if op := &list.Items[i]; operation.MigrationOf(op, app) && is(op.Spec.Migration) {
			out[op.Name] = op
		}
	}
	return out, nil
}

// open are the migrations that are not over.
func (m *migrations) open() []*v2alpha1.Operation {
	var out []*v2alpha1.Operation
	for _, op := range m.ops {
		if !op.IsTerminal() {
			out = append(out, op)
		}
	}
	slices.SortFunc(out, func(a, b *v2alpha1.Operation) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// reachable reports whether a template migrates anything to typ.
func (m *migrations) reachable(typ string) bool {
	return slices.ContainsFunc(m.templates, func(t *v2alpha1.OperationTemplate) bool { return operation.SameType(t.Spec.Attach.Migration().To, typ) })
}

// changed reports whether a component is of another type in an earlier revision.
func (m *migrations) changed() bool {
	return slices.ContainsFunc(m.now.Spec.Application.Spec.Components, func(c common.ApplicationComponent) bool {
		return slices.ContainsFunc(m.revisions, func(rev v1beta1.ApplicationRevision) bool {
			was, there := typeIn(&rev, c.Name)
			return there && !sameType(was, c.Type)
		})
	})
}

// unbackedError is that a component changed type with nothing to migrate it.
type unbackedError struct{ from, to string }

func (e unbackedError) Error() string { return "not applied: " + operation.NoMigration(e.from, e.to) }

// run is why comp may not be applied in cluster yet, or "". It starts comp's migration there if there is one to start.
func (m *migrations) run(comp common.ApplicationComponent, cluster string) string {
	return m.see(comp, cluster, true)
}

// hold is run, but starts nothing.
func (m *migrations) hold(comp common.ApplicationComponent, cluster string) string {
	return m.see(comp, cluster, false)
}

func (m *migrations) see(comp common.ApplicationComponent, cluster string, start bool) string {
	if m == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cluster = normaliseCluster(cluster)
	plan, err := m.plan(comp, cluster)
	unbacked := unbackedError{}
	if err != nil && !errors.As(err, &unbacked) {
		return fmt.Sprintf("not applied, since what it had before may need migrating: %s", err)
	}
	for _, op := range m.open() {
		if op.Spec.Target.Name != comp.Name || !slices.Contains(op.Spec.Clusters, cluster) || plan != nil && op.Name == plan.name {
			continue
		}
		if err := m.terminate(op); err != nil {
			return err.Error()
		}
		return waitsToEnd(op)
	}
	if err != nil {
		return unbacked.Error()
	}
	if plan == nil {
		return ""
	}
	what := fmt.Sprintf("from %s to %s", plan.move.From, plan.move.To)
	op := m.ops[plan.name]
	if op == nil && !start {
		return "is to be migrated " + what
	}
	if op == nil {
		plan.move.ChangedBy = operation.TypeChangedBy(m.app, comp.Name)
		if op, err = m.start(plan, comp.Name, cluster); err != nil {
			return fmt.Sprintf("cannot be migrated %s: %s", what, err)
		}
	}
	if op.LetsGo() {
		return ""
	}
	return waitsFor(op, &plan.move)
}

func waitsToEnd(op *v2alpha1.Operation) string {
	return fmt.Sprintf("waits for Operation %s, which was migrating it to %s, to end", op.Name, op.Spec.Migration.To)
}

func appliedAs(typ string, op *v2alpha1.Operation) string {
	return fmt.Sprintf("is applied as %s, and waits for Operation %s to finish", typ, op.Name)
}

// waitsFor is why what op, which does not let go of it, takes through move is not applied.
func waitsFor(op *v2alpha1.Operation, move *v2alpha1.OperationMove) string {
	what := fmt.Sprintf("from %s to %s", move.From, move.To)
	switch op.Status.Phase { //nolint:exhaustive // a Succeeded one lets go
	case v2alpha1.OperationPhaseFailed, v2alpha1.OperationPhaseCancelled:
		why := ""
		if op.Status.Message != "" {
			why = ": " + op.Status.Message
		}
		return fmt.Sprintf("was not migrated %s: Operation %s is %s%s. Restart it, skip it, or go back to %s", what, op.Name, op.Status.Phase, why, move.From)
	default:
		if op.AwaitsApproval() {
			return fmt.Sprintf("waits for Operation %s, which waits for approval, to migrate it %s", op.Name, what)
		}
		if op.Status.Phase == v2alpha1.OperationPhaseSuspended && op.Status.Message != "" {
			return fmt.Sprintf("waits for Operation %s, which is Suspended (%s), to migrate it %s", op.Name, op.Status.Message, what)
		}
		return fmt.Sprintf("waits for Operation %s to migrate it %s", op.Name, what)
	}
}

// mayChange reports whether a component may go from one type to another that no template migrates it to. Without
// ApplicationRevisions there are no migrations, and so no such rule.
func (m *migrations) mayChange(from, to string) (bool, error) {
	if DisableAllApplicationRevision || operation.ChangesTypeFreely(m.app) {
		return true, nil
	}
	return operation.SameComponentType(m.here(), m.cli, m.app.Namespace, from, to)
}

// plan is how comp is to be migrated in cluster, or nil if it is not. It is an error if comp may not be what it is now.
func (m *migrations) plan(comp common.ApplicationComponent, cluster string) (*migrationPlan, error) {
	// A type an override policy gives a placement is not the component's.
	if typ, there := typeIn(m.now, comp.Name); !there || typ != comp.Type {
		return nil, nil
	}
	had, err := m.had(comp.Name, comp.Type, cluster)
	if err != nil {
		if !m.reachable(comp.Type) {
			return nil, nil
		}
		return nil, err
	}
	var plans []*migrationPlan
	for _, h := range had {
		p := &migrationPlan{move: v2alpha1.OperationMove{From: bare(h.typ), To: bare(comp.Type), Revision: h.revision}}
		p.name = operation.MigrationName(m.app, comp.Name, cluster, &p.move, h.finished)
		// One that was started goes on, whatever became of its template since.
		if m.ops[p.name] == nil {
			if p.tmpl, err = operation.PickMigration(m.templates, p.move.From, p.move.To); err != nil {
				return nil, err
			}
			if p.tmpl == nil {
				may, err := m.mayChange(p.move.From, p.move.To)
				if err != nil {
					return nil, err
				}
				if !may {
					return nil, unbackedError{from: p.move.From, to: p.move.To}
				}
				continue
			}
		}
		plans = append(plans, p)
	}
	switch len(plans) {
	case 0:
		return nil, nil
	case 1:
		return plans[0], nil
	}
	return nil, fmt.Errorf("it was half way from %s to %s when it was changed to %s. Go back to either and let that finish first",
		plans[0].move.From, plans[1].move.From, bare(comp.Type))
}

// had are the types component, now typ, had in cluster: in the last rollout that finished, and then in those after it that
// got as far as applying it. There are none if it has been typ all along, or is again what it was in the last rollout that
// finished.
func (m *migrations) had(component, typ, cluster string) ([]hadType, error) {
	applied := m.applied(component, cluster)
	last, after := operation.LastFinished(m.revisions), int64(-1)
	var out []hadType
	lastNum := -1
	if last != nil {
		lastNum, _ = oamutil.ExtractRevisionNum(last.Name, "-")
		for _, rt := range m.trackers.History {
			if rt.Labels[oam.LabelAppRevision] == last.Name {
				after = max(after, rt.Spec.ApplicationGeneration)
			}
		}
		was, there, err := typeOf(last, component)
		if err != nil {
			return nil, err
		}
		if there && sameType(was, typ) {
			return nil, nil
		}
		if there && (slices.ContainsFunc(applied, func(a appliedBy) bool { return m.by(a, component, was) }) || m.migrates(component, typ, cluster, last)) {
			out = append(out, hadType{typ: was, revision: last.Name, finished: last.Status.Workflow.EndTime})
		}
	}
	for _, a := range applied {
		if a.composed != "" {
			rev := latestAs(m.revisions, component, a.composed)
			if rev == nil || sameType(a.composed, typ) {
				continue
			}
			if n, _ := oamutil.ExtractRevisionNum(rev.Name, "-"); n > lastNum {
				out = slices.DeleteFunc(out, func(h hadType) bool { return sameType(h.typ, a.composed) })
				out = append(out, hadType{typ: a.composed, revision: rev.Name})
			}
			continue
		}
		if last != nil && (a.kept || a.generation <= after) {
			continue
		}
		rev := m.revision(a.revision)
		if rev == nil {
			if last != nil || a.kept {
				// Older than the last to finish, or it would not have been trimmed; or nothing says whose it is.
				continue
			}
			return nil, fmt.Errorf("ApplicationRevision %q, which it was applied for, is not there to say which type it was", a.revision)
		}
		was, there, err := typeOf(rev, component)
		if err != nil {
			return nil, err
		}
		if !there || sameType(was, typ) {
			continue
		}
		// The latest of a type stands for it.
		out = slices.DeleteFunc(out, func(h hadType) bool { return sameType(h.typ, was) })
		out = append(out, hadType{typ: was, revision: rev.Name})
	}
	return out, nil
}

// appliedBy is a revision that a tracker has as having applied something of a component.
type appliedBy struct {
	revision   string
	generation int64
	// kept is whether it is in the root tracker, which outlives revisions.
	kept bool
	// composed is the type component is there as a composition, whose entry has that itself, or "".
	composed string
}

// applied are what the trackers have of component in cluster, the oldest first.
func (m *migrations) applied(component, cluster string) []appliedBy {
	var out []appliedBy
	for _, rt := range append([]*v1beta1.ResourceTracker{m.trackers.Root}, append(slices.Clone(m.trackers.History), m.trackers.Current)...) {
		if rt == nil {
			continue
		}
		for i := range rt.Spec.ManagedResources {
			mr := &rt.Spec.ManagedResources[i]
			if mr.Deleted || mr.Component != component || normaliseCluster(mr.Cluster) != cluster {
				continue
			}
			a := appliedBy{revision: operation.RecordedFor(rt, mr), generation: rt.Spec.ApplicationGeneration, kept: rt == m.trackers.Root}
			if !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	if m.trackers.Root != nil {
		for _, e := range m.trackers.Root.Spec.Compositions {
			if e.Path == component && normaliseCluster(e.Cluster) == cluster {
				out = append(out, appliedBy{revision: e.AppRevision, kept: true, composed: e.Type})
			}
		}
	}
	return out
}

// by reports whether a applied component as was. It is taken to have if its revision is gone, since that is older than the
// last to finish.
func (m *migrations) by(a appliedBy, component, was string) bool {
	if a.composed != "" {
		return sameType(a.composed, was)
	}
	rev := m.revision(a.revision)
	if rev == nil {
		return true
	}
	typ, there, err := typeOf(rev, component)
	return err == nil && there && sameType(typ, was)
}

// migrates reports whether an Operation was started to migrate component to typ in cluster from what it was in last.
func (m *migrations) migrates(component, typ, cluster string, last *v1beta1.ApplicationRevision) bool {
	move := &v2alpha1.OperationMove{To: bare(typ), Revision: last.Name}
	return m.ops[operation.MigrationName(m.app, component, cluster, move, last.Status.Workflow.EndTime)] != nil
}

func (m *migrations) revision(name string) *v1beta1.ApplicationRevision {
	return revisionIn(m.revisions, name)
}

// latestAs is the newest of revisions that has component as typ, or nil.
func latestAs(revisions []v1beta1.ApplicationRevision, component, typ string) *v1beta1.ApplicationRevision {
	var last *v1beta1.ApplicationRevision
	newest := -1
	for i := range revisions {
		if is, there := typeIn(&revisions[i], component); !there || !sameType(is, typ) {
			continue
		}
		if n, _ := oamutil.ExtractRevisionNum(revisions[i].Name, "-"); n > newest {
			last, newest = &revisions[i], n
		}
	}
	return last
}

func revisionIn(revisions []v1beta1.ApplicationRevision, name string) *v1beta1.ApplicationRevision {
	for i := range revisions {
		if revisions[i].Name == name {
			return &revisions[i]
		}
	}
	return nil
}

// typeOf is component's type in rev, read from the API server.
func typeOf(rev *v1beta1.ApplicationRevision, component string) (string, bool, error) {
	if err := rev.Spec.DecodeError(); err != nil {
		return "", false, fmt.Errorf("read ApplicationRevision %s: %w", rev.Name, err)
	}
	typ, there := typeIn(rev, component)
	return typ, there, nil
}

func typeIn(rev *v1beta1.ApplicationRevision, component string) (string, bool) {
	for _, c := range rev.Spec.Application.Spec.Components {
		if c.Name == component {
			return c.Type, true
		}
	}
	return "", false
}

// bare is typ without the version it may be pinned to.
func bare(typ string) string {
	name, _, _ := strings.Cut(typ, "@")
	return name
}

func sameType(a, b string) bool { return bare(a) == bare(b) }

// start creates the Operation of plan, for component in cluster.
func (m *migrations) start(plan *migrationPlan, component, cluster string) (*v2alpha1.Operation, error) {
	op := operation.NewMigration(m.app, plan.name, component, cluster, plan.move, plan.tmpl)
	err := m.cli.Create(m.here(), op)
	if kerrors.IsAlreadyExists(err) {
		if err = m.cli.Get(m.here(), client.ObjectKeyFromObject(op), op); err == nil && !operation.MigrationOf(op, m.app) {
			err = fmt.Errorf("there is an Operation %s already, which is not the migration", op.Name)
		}
	}
	if err != nil {
		return nil, err
	}
	m.ops[op.Name] = op
	return op, nil
}

// terminate asks for op, which the Application no longer wants, to end.
func (m *migrations) terminate(op *v2alpha1.Operation) error {
	return operation.EndOperation(m.here(), m.cli, m.app, op)
}

func (m *migrations) here() context.Context {
	return multicluster.ContextWithClusterName(m.ctx, multicluster.ClusterLocalName)
}

// has reports whether an Operation has hold of the component mr is part of, in mr's cluster.
func (m *migrations) has(mr v1beta1.ManagedResource) bool {
	if m == nil || mr.Component == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	typ, there := typeIn(m.now, mr.Component)
	if !there {
		return false
	}
	plan, err := m.plan(common.ApplicationComponent{Name: mr.Component, Type: typ}, normaliseCluster(mr.Cluster))
	if err != nil || plan == nil {
		return err != nil
	}
	op := m.ops[plan.name]
	return op != nil && !op.LetsGo()
}

// end has the migrations no step of the workflow, which is done, waited for end, and says which are yet to, or "".
func (m *migrations) end() string {
	if m == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var names []string
	for _, op := range m.open() {
		if err := m.terminate(op); err != nil {
			return err.Error()
		}
		names = append(names, op.Name)
	}
	if len(names) == 0 {
		return ""
	}
	return fmt.Sprintf("the workflow is done and no longer applies what %s migrates, which has yet to end", strings.Join(names, ", "))
}

// running is the Operation whose migrate-component step waits for comp to be applied in cluster, or nil.
func (m *migrations) running(comp common.ApplicationComponent, cluster string) *v2alpha1.Operation {
	m.mu.Lock()
	defer m.mu.Unlock()
	plan, err := m.plan(comp, normaliseCluster(cluster))
	if err != nil || plan == nil {
		return nil
	}
	if op := m.ops[plan.name]; op != nil && operation.Migrating(op) != "" {
		return op
	}
	return nil
}

// status is what the status of comp, which is held back in cluster, says of its migration, or nil if that is not why.
func (m *migrations) status(comp common.ApplicationComponent, cluster string) *common.ComponentMigrationStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	plan, err := m.plan(comp, normaliseCluster(cluster))
	if err != nil || plan == nil {
		return nil
	}
	op := m.ops[plan.name]
	if op == nil {
		return nil
	}
	return migrationStatus(op, plan.move.From, plan.move.To)
}

func migrationStatus(op *v2alpha1.Operation, from, to string) *common.ComponentMigrationStatus {
	state := common.ComponentMigrating
	if op.IsTerminal() {
		state = common.ComponentMigrationFailed
	}
	return &common.ComponentMigrationStatus{State: state, Operation: op.Name, From: from, To: to}
}

// applying is apply, but for a component that is to be migrated: that is applied only while its Operation has a
// migrate-component step waiting for it, which is told how it went. It is not healthy to the rollout until the Operation has
// Succeeded.
func (m *migrations) applying(h *AppHandler, apply oamprovidertypes.ComponentApply) oamprovidertypes.ComponentApply {
	return func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, cluster, namespace string) (*unstructured.Unstructured, []*unstructured.Unstructured, bool, string, error) {
		why := m.run(comp, cluster)
		if why == "" {
			return apply(ctx, comp, patcher, cluster, namespace)
		}
		defer func() { h.recordMigration(comp.Name, cluster, namespace, m.status(comp, cluster)) }()
		if op := m.running(comp, cluster); op != nil {
			_, _, healthy, message, err := apply(ctx, comp, patcher, cluster, namespace)
			if err != nil {
				message = err.Error()
			} else if !healthy && message == "" {
				message = h.messageOf(comp.Name, cluster, namespace)
			}
			if tellErr := m.tell(op, healthy, message); err == nil {
				err = tellErr
			}
			if err != nil || !healthy {
				return nil, nil, false, message, err
			}
			why = appliedAs(bare(comp.Type), op)
		}
		h.recordWaiting(comp, cluster, namespace, errors.New(why))
		return nil, nil, false, why, nil
	}
}

// messageOf is what the status of component says, as it was last evaluated in cluster and namespace.
func (h *AppHandler) messageOf(component, cluster, namespace string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if svc := h.serviceOf(component, cluster, namespace); svc != nil {
		return svc.Message
	}
	return ""
}

// recordMigration has the status of component in cluster and namespace say how its migration stands.
func (h *AppHandler) recordMigration(component, cluster, namespace string, is *common.ComponentMigrationStatus) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if svc := h.serviceOf(component, cluster, namespace); svc != nil {
		svc.Migration = is
	}
}

// serviceOf is the status of component in cluster and namespace, or nil. The caller holds h.mu.
func (h *AppHandler) serviceOf(component, cluster, namespace string) *common.ApplicationComponentStatus {
	if namespace == "" {
		namespace = h.app.Namespace
	}
	for i := range h.services {
		if svc := &h.services[i]; svc.Name == component && normaliseCluster(svc.Cluster) == normaliseCluster(cluster) && (svc.Namespace == "" || svc.Namespace == namespace) {
			return svc
		}
	}
	return nil
}

// tell writes how the component stands for the step of op that waits for it.
func (m *migrations) tell(op *v2alpha1.Operation, healthy bool, message string) error {
	now := &v2alpha1.OperationMigrationStatus{StepSession: operation.Migrating(op), Healthy: healthy, Message: message}
	if equality.Semantic.DeepEqual(op.Status.Migration, now) {
		return nil
	}
	is := op.DeepCopy()
	is.Status.Migration = now
	if err := m.cli.Status().Patch(m.here(), is, client.MergeFrom(op)); client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("tell Operation %s how %s stands: %w", op.Name, operation.Migrant(op), err)
	}
	return nil
}

// leftovers says which resources that nothing of the Application renders any more are let go of rather than deleted: those
// of a type a component was migrated from by a template that keeps them. It is nil where Operations are off.
func (h *AppHandler) leftovers(ctx context.Context) resourcekeeper.KeepGCOption {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return nil
	}
	cli := h.Client
	if h.apiReader != nil {
		cli = cache.PastCache(h.Client, h.apiReader)
	}
	read := sync.OnceValues(func() (*migrations, error) {
		m := &migrations{app: h.app}
		var err error
		if m.ops, err = migrationsOf(ctx, cli, h.app); err != nil {
			return nil, err
		}
		for name, op := range m.ops {
			if !op.LetsGo() || !keepsLeftovers(op) {
				delete(m.ops, name)
			}
		}
		if len(m.ops) == 0 {
			return m, nil
		}
		if m.revisions, err = appkeeper.ListApplicationRevisions(ctx, cli, h.app.Name, h.app.Namespace); err != nil {
			return nil, fmt.Errorf("list the Application's revisions: %w", err)
		}
		return m, nil
	})
	return func(rt *v1beta1.ResourceTracker, mr v1beta1.ManagedResource, obj client.Object) (bool, error) {
		if mr.Component == "" {
			return false, nil
		}
		m, err := read()
		if err != nil {
			return false, err
		}
		for _, op := range m.ops {
			if keep, err := m.leaves(op, rt, &mr, obj); keep || err != nil {
				return keep, err
			}
		}
		return false, nil
	}
}

// keepsComposed says which compositions that the Application no longer asks for are let go of, with all they made, rather than
// deleted: those that a component was migrated from by a template that keeps what is left over.
func (h *AppHandler) keepsComposed(ctx context.Context) (func(v1beta1.CompositionEntry) bool, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return func(v1beta1.CompositionEntry) bool { return false }, nil
	}
	cli := h.Client
	if h.apiReader != nil {
		cli = cache.PastCache(h.Client, h.apiReader)
	}
	ops, err := migrationsOf(ctx, cli, h.app)
	if err != nil {
		return nil, err
	}
	parts, err := partMigrationsOf(ctx, cli, h.app)
	if err != nil {
		return nil, err
	}
	return func(e v1beta1.CompositionEntry) bool {
		if resourcetracker.IsPart(e) {
			return partLeftOver(parts, e)
		}
		// One that went back to that type is as any component again.
		if slices.ContainsFunc(h.app.Spec.Components, func(c common.ApplicationComponent) bool { return c.Name == e.Path && sameType(c.Type, e.Type) }) {
			return false
		}
		for _, op := range ops {
			if op.LetsGo() && keepsLeftovers(op) && op.Spec.Target.Name == e.Path && sameType(op.Spec.Migration.From, e.Type) &&
				slices.Contains(op.Spec.Clusters, normaliseCluster(e.Cluster)) {
				return true
			}
		}
		return false
	}, nil
}

// keepsLeftovers reports whether op's template keeps what the old type leaves over. One skipped before it had read its
// template might have, so it is taken to.
func keepsLeftovers(op *v2alpha1.Operation) bool {
	if op.Status.Template == nil {
		return op.Status.Skipped != nil
	}
	m := op.Status.Template.Spec.Attach.Migration()
	return m != nil && m.Leftovers == v2alpha1.OperationLeftoversKeep
}

// leaves reports whether obj, which rt records as mr, is of the type that op migrated its component from.
func (m *migrations) leaves(op *v2alpha1.Operation, rt *v1beta1.ResourceTracker, mr *v1beta1.ManagedResource, obj client.Object) (bool, error) {
	from := op.Spec.Migration.From
	if op.Spec.Target.Name != mr.Component || !slices.Contains(op.Spec.Clusters, normaliseCluster(mr.Cluster)) {
		return false, nil
	}
	if slices.ContainsFunc(m.app.Spec.Components, func(c common.ApplicationComponent) bool { return c.Name == mr.Component && sameType(c.Type, from) }) {
		// It has gone back to that type, whose resources come and go as any component's.
		return false, nil
	}
	if rt.Spec.Type != v1beta1.ResourceTrackerTypeRoot && op.CreationTimestamp.Before(&rt.CreationTimestamp) {
		return false, nil
	}
	name := obj.GetLabels()[oam.LabelAppRevision]
	if name == "" {
		return false, nil
	}
	rev := m.revision(name)
	if rev == nil {
		// Revisions are trimmed oldest first, so it is from before what the component is now.
		return true, nil
	}
	typ, there, err := typeOf(rev, mr.Component)
	return there && sameType(typ, from), err
}

// migratedApplication is the Application whose component o, an Operation, migrates, that which leaves its target to o, that
// which o removes, or that of the addon it is for.
func migratedApplication(_ context.Context, o client.Object) []reconcile.Request {
	op, ok := o.(*v2alpha1.Operation)
	if !ok || op.Spec.Target == nil {
		return nil
	}
	if op.Spec.Upgrade != nil || op.Spec.Removal != nil && (op.Spec.Removal.Addon != nil || op.Spec.Removal.Application != nil) {
		return []reconcile.Request{{NamespacedName: operation.TargetKey(op.Namespace, op.Spec.Target)}}
	}
	if op.Spec.Migration == nil && !operation.IsLeaving(op) && (op.Status.Template == nil || !op.Status.Template.Spec.SuspendTargetReconciliation) {
		return nil
	}
	return []reconcile.Request{{NamespacedName: types.NamespacedName{Namespace: op.Namespace, Name: op.Spec.Target.ApplicationName()}}}
}

// migrationMoved reports whether an update of an Operation is news to the rollout that waits for it, or to the Application
// that leaves its target to it.
func migrationMoved(e ctrlEvent.UpdateEvent) bool {
	was, ok := e.ObjectOld.(*v2alpha1.Operation)
	is, ok2 := e.ObjectNew.(*v2alpha1.Operation)
	if ok && ok2 && !slices.Equal(operation.PausedIn(was), operation.PausedIn(is)) {
		return true
	}
	return ok && ok2 && is.Hooked() &&
		(was.Status.Phase != is.Status.Phase || was.Status.Message != is.Status.Message || was.AwaitsApproval() != is.AwaitsApproval() || was.LetsGo() != is.LetsGo() ||
			operation.Migrating(was) != operation.Migrating(is) || operation.Removing(was) != operation.Removing(is) || operation.UpgradeLetGo(was) != operation.UpgradeLetGo(is))
}

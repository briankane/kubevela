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
	"fmt"
	"slices"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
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
	"github.com/oam-dev/kubevela/pkg/sources"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// leavings are the components of an Application that a pass of the garbage collection is about to take out of a cluster, and
// the Operations they wait for, one for each. A nil one holds nothing.
type leavings struct {
	// ctx is the reconcile's, in which KubeVela acts as itself.
	ctx context.Context //nolint:containedctx // the pass that asks acts as the Application's requester
	cli client.Client
	app *v1beta1.Application
	// stored is app as the reconcile read it, and services are what is placed in it.
	stored   *v1beta1.Application
	services []common.ApplicationComponentStatus

	trackers   resourcetracker.Trackers
	revisions  []v1beta1.ApplicationRevision
	templates  []*v2alpha1.OperationTemplate
	migrations []*v2alpha1.OperationTemplate
	ops        map[string]*v2alpha1.Operation
	moves      map[string]*v2alpha1.Operation

	// now is the revision that is rolled out.
	now string
	// composed are the compositions that are to go. Their #delete is run by KubeVela itself, ahead of the garbage collection.
	composed []v1beta1.CompositionEntry

	// waits are the resources that stay as they are, by key.
	waits map[string]bool
	// asked is whether waits is known.
	asked bool
}

// leavingsOf is nil where nothing of h's Application waits for an Operation: Operations are off, it is the platform's own, or
// the hub keeps no ApplicationRevisions, which say what a component was.
func (h *AppHandler) leavingsOf(ctx context.Context) *leavings {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || DisableAllApplicationRevision || h.app.Namespace == oam.SystemDefinitionNamespace {
		return nil
	}
	l := &leavings{ctx: multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName), cli: h.Client, app: h.app, services: h.services, waits: map[string]bool{}}
	l.stored, _ = originalAppFrom(ctx)
	if h.currentAppRev != nil {
		l.now = h.currentAppRev.Name
	} else if latest := h.app.Status.LatestRevision; latest != nil {
		l.now = latest.Name
	}
	if h.apiReader != nil {
		l.cli = cache.PastCache(h.Client, h.apiReader)
	}
	return l
}

// ask is a resourcekeeper.WaitGCOption. It says in the Application's status what waits.
func (l *leavings) ask(trackers resourcetracker.Trackers, doomed []resourcekeeper.Doomed) (func(v1beta1.ManagedResource) bool, error) {
	l.trackers = trackers
	var err error
	if l.ops, err = operation.LeavingOf(l.ctx, l.cli, l.app); err != nil {
		return nil, err
	}
	if err := l.takeBack(); err != nil {
		return nil, err
	}
	l.composed = l.composedGoing()
	held, err := l.held(slices.DeleteFunc(doomed, func(d resourcekeeper.Doomed) bool { return d.Tracker.DeletionTimestamp == nil && !l.due(d.Resource) }))
	if err != nil {
		return nil, err
	}
	l.asked = true
	l.app.Status.Leaving = held
	l.sayHeld(held)
	return l.has, nil
}

// has reports whether mr waits.
func (l *leavings) has(mr v1beta1.ManagedResource) bool { return l != nil && l.waits[mr.ResourceKey()] }

// hasComposition reports whether e, a component that is a composition, waits.
func (l *leavings) hasComposition(e v1beta1.CompositionEntry) bool {
	return l.has(resourcetracker.CompositionResource(e))
}

// composedGoing are the components that are compositions, and that the Application no longer asks for. As with any other, they
// go once the new revision is rolled out, and those that waited already still do while a later one is.
func (l *leavings) composedGoing() []v1beta1.CompositionEntry {
	if l.trackers.Root == nil {
		return nil
	}
	var out []v1beta1.CompositionEntry
	for _, e := range l.trackers.Root.Spec.Compositions {
		if resourcetracker.IsPart(e) || e.Orphan || operation.KeepsComposition(l.app, e, l.now) {
			continue
		}
		waited := slices.ContainsFunc(l.app.Status.Leaving, func(c common.LeavingComponent) bool {
			return c.Component == e.Path && c.Cluster == normaliseCluster(e.Cluster)
		})
		if l.app.DeletionTimestamp != nil || waited || l.due(resourcetracker.CompositionResource(e)) {
			out = append(out, e)
		}
	}
	return out
}

// asDoomed is e as the garbage collection has a resource that it is about to delete, in the tracker of the revision that last
// ran it.
func (l *leavings) asDoomed(e v1beta1.CompositionEntry) resourcekeeper.Doomed {
	rev := revisionIn(l.revisions, e.AppRevision)
	if e.AppRevision == "" {
		rev = l.lastWith(e)
	}
	of := &v1beta1.ResourceTracker{Spec: v1beta1.ResourceTrackerSpec{Type: v1beta1.ResourceTrackerTypeVersioned}}
	if rev != nil {
		of.CreationTimestamp, of.Labels = rev.CreationTimestamp, map[string]string{oam.LabelAppRevision: rev.Name}
		for _, rt := range append(slices.Clone(l.trackers.History), l.trackers.Current) {
			if rt != nil && rt.Labels[oam.LabelAppRevision] == rev.Name {
				of.Spec.ApplicationGeneration = max(of.Spec.ApplicationGeneration, rt.Spec.ApplicationGeneration)
			}
		}
	}
	made := metav1.Time{}
	for _, r := range e.Records {
		if r.RecordedAt != nil && made.Before(r.RecordedAt) {
			made = *r.RecordedAt
		}
	}
	obj := &unstructured.Unstructured{}
	obj.SetCreationTimestamp(made)
	return resourcekeeper.Doomed{Tracker: of, Resource: resourcetracker.CompositionResource(e), Object: obj}
}

// lastWith is the newest revision that has e's component as what e is: no revision is on an entry whose first deploy failed.
func (l *leavings) lastWith(e v1beta1.CompositionEntry) *v1beta1.ApplicationRevision {
	var last *v1beta1.ApplicationRevision
	newest := -1
	for i := range l.revisions {
		rev := &l.revisions[i]
		if typ, there := typeIn(rev, e.Path); !there || !sameType(typ, e.Type) {
			continue
		}
		if n, _ := oamutil.ExtractRevisionNum(rev.Name, "-"); n > newest {
			last, newest = rev, n
		}
	}
	return last
}

// holdParts has the parts of compositions that wait do so too, with the resources they have.
func (l *leavings) holdParts() {
	for _, of := range l.composed {
		if !l.hasComposition(of) {
			continue
		}
		for _, e := range l.trackers.Root.Spec.Compositions {
			if normaliseCluster(e.Cluster) != normaliseCluster(of.Cluster) || e.Path != of.Path && !strings.HasPrefix(e.Path, of.Path+"/") {
				continue
			}
			part := resourcetracker.CompositionResource(e)
			l.waits[part.ResourceKey()] = true
			for _, o := range e.Objects {
				l.waits[(&v1beta1.ManagedResource{ClusterObjectReference: o}).ResourceKey()] = true
			}
		}
	}
}

// movedOff reports whether mr, which a tracker that stays has, is of a component that placement took off mr's cluster. The hub
// has to have that stored: an Operation reads there whether its component is back.
func (l *leavings) movedOff(mr v1beta1.ManagedResource) bool {
	if l.app.DeletionTimestamp != nil || l.stored == nil || mr.Component == "" {
		return false
	}
	since, moved := operation.Moved(l.app, mr.Component, mr.Cluster)
	was, stored := operation.Moved(l.stored, mr.Component, mr.Cluster)
	// A step that names clusters itself may have put it there in this run.
	return moved && stored && since.Equal(&was) && !slices.ContainsFunc(l.services, func(s common.ApplicationComponentStatus) bool {
		return s.Name == mr.Component && normaliseCluster(s.Cluster) == normaliseCluster(mr.Cluster)
	})
}

// due reports whether mr, which moves, is to go now, or has an Operation already. It goes once the component is up where it went,
// which it is when the workflow has succeeded.
func (l *leavings) due(mr v1beta1.ManagedResource) bool {
	if wf := l.app.Status.Workflow; wf != nil && wf.Finished && wf.Phase == workflowv1alpha1.WorkflowStateSucceeded {
		return true
	}
	for _, op := range l.ops {
		if left := operation.LeftOf(op); !op.IsTerminal() && left.Component == mr.Component && left.Cluster == normaliseCluster(mr.Cluster) {
			return true
		}
	}
	return false
}

// frees reports whether mr, of a component that placement took off mr's cluster, may be deleted.
func (l *leavings) frees(mr v1beta1.ManagedResource) bool {
	return l == nil || l.asked && l.movedOff(mr) && l.due(mr) && !l.has(mr)
}

// movedAway reports whether mr is of a component that placement took off mr's cluster, where it is only until it is removed.
func (h *AppHandler) movedAway(mr v1beta1.ManagedResource) bool {
	_, moved := operation.Moved(h.app, mr.Component, mr.Cluster)
	return moved
}

// others are those of resources that wait for no Operation.
func (l *leavings) others(resources []v1beta1.ManagedResource) []v1beta1.ManagedResource {
	return slices.DeleteFunc(resources, l.has)
}

// takeBack ends the Operations of components that are placed where they were after all.
func (l *leavings) takeBack() error {
	if l.app.DeletionTimestamp != nil {
		return nil
	}
	for _, op := range l.ops {
		if op.IsTerminal() || operation.RemovalLetGo(op) {
			continue
		}
		why, err := operation.Abandoned(l.ctx, l.cli, op, l.app)
		if err != nil {
			return err
		}
		if why != "" {
			if err := operation.EndOperation(l.ctx, l.cli, l.app, op); err != nil {
				return err
			}
		}
	}
	return nil
}

// leaver is a component that leaves, and what of it is about to be deleted.
type leaver struct {
	operation.Left
	// made is when the newest of it was created.
	made metav1.Time
	// placed is when the newest tracker that has it there was created, as the Application was rolled out, or when placement took
	// it off the cluster.
	placed metav1.Time
	// generation is of the Application, when it was last dispatched there.
	generation int64
	keys       []string
}

// held are the components that wait. It has what each has there wait too, and what those depend on.
func (l *leavings) held(doomed []resourcekeeper.Doomed) ([]common.LeavingComponent, error) {
	if len(doomed) == 0 && len(l.composed) == 0 {
		return nil, nil
	}
	free, err := l.free()
	if err != nil || free {
		return nil, err
	}
	if l.templates, err = operation.ComponentRemovals(l.ctx, l.cli); err != nil {
		return nil, err
	}
	if len(l.templates) == 0 && len(l.ops) == 0 {
		return nil, nil
	}
	if l.revisions, err = appkeeper.ListApplicationRevisions(l.ctx, l.cli, l.app.Name, l.app.Namespace); err != nil {
		return nil, fmt.Errorf("list the Application's revisions: %w", err)
	}
	for _, e := range l.composed {
		doomed = append(doomed, l.asDoomed(e))
	}
	if l.migrations, err = operation.Migrations(l.ctx, l.cli); err != nil {
		return nil, err
	}
	if l.moves, err = migrationsOf(l.ctx, l.cli, l.app); err != nil {
		return nil, err
	}
	leavers, err := l.leavers(doomed)
	if err != nil {
		return nil, err
	}
	var out []common.LeavingComponent
	for _, of := range leavers {
		hold, name, err := operation.HoldLeaving(l.ctx, l.cli, l.app, of.Left, of.made, of.placed, l.ops, l.templates)
		if err != nil {
			return nil, fmt.Errorf("find what the removal of %s from cluster %s waits for: %w", of.Component, of.Cluster, err)
		}
		if !hold.Held {
			continue
		}
		for _, k := range of.keys {
			l.waits[k] = true
		}
		l.holdNeeded(of.Left, doomed)
		out = append(out, common.LeavingComponent{Component: of.Component, Type: of.Is.Type, Cluster: of.Cluster, Namespace: of.Is.Namespace, Revision: of.Is.Revision,
			Operation: name, State: leavingState(hold.Reason), Message: hold.Message})
	}
	l.holdParts()
	return out, nil
}

// free reports whether nothing waits, since Kubernetes lets no Operation be created in a namespace that is going.
func (l *leavings) free() (bool, error) {
	if meta.FinalizerExists(l.app, oam.FinalizerOrphanResource) {
		return true, nil
	}
	ns := &corev1.Namespace{}
	if err := l.cli.Get(l.ctx, client.ObjectKey{Name: l.app.Namespace}, ns); err != nil {
		if apierrors.IsNotFound(err) {
			return true, nil
		}
		return false, fmt.Errorf("read namespace %s: %w", l.app.Namespace, err)
	}
	return ns.DeletionTimestamp != nil, nil
}

// leavers are the components that doomed has all of what they are somewhere of, in order.
func (l *leavings) leavers(doomed []resourcekeeper.Doomed) ([]*leaver, error) {
	var out []*leaver
	for i := range doomed {
		d := &doomed[i]
		left, err := l.left(d)
		if err != nil {
			return nil, err
		}
		if left == nil {
			continue
		}
		at := slices.IndexFunc(out, func(of *leaver) bool { return samePlace(of.Left, *left) })
		if at < 0 {
			at, out = len(out), append(out, &leaver{Left: *left})
		}
		of := out[at]
		of.keys = append(of.keys, d.Resource.ResourceKey())
		if g := d.Tracker.Spec.ApplicationGeneration; g > of.generation {
			of.generation, of.Is.Revision = g, left.Is.Revision
		}
		if made := d.Object.GetCreationTimestamp(); of.made.Before(&made) {
			of.made = made
		}
		if placed := d.Tracker.CreationTimestamp; of.placed.Before(&placed) {
			of.placed = placed
		}
		if l.movedOff(d.Resource) {
			if since, _ := operation.Moved(l.app, d.Resource.Component, d.Resource.Cluster); of.placed.Before(&since) {
				of.placed = since
			}
		}
	}
	for _, of := range out {
		of.Is.Revision = l.askedFor(of.Left)
	}
	return out, nil
}

// samePlace reports whether a and b are the same component in the same place, whichever revision put it there.
func samePlace(a, b operation.Left) bool {
	b.Is.Revision = a.Is.Revision
	return a == b
}

// askedFor is the revision that left's Operation is for. That is a later one than left has once what that one had is gone, and
// the rest has yet to go.
func (l *leavings) askedFor(left operation.Left) string {
	rev := left.Is.Revision
	n, _ := oamutil.ExtractRevisionNum(rev, "-")
	for _, op := range l.ops {
		of := operation.LeftOf(op)
		if m, err := oamutil.ExtractRevisionNum(of.Is.Revision, "-"); err == nil && m > n && samePlace(of, left) {
			rev, n = of.Is.Revision, m
		}
	}
	return rev
}

// left is what leaves with d, or nil where that is only something its component no longer has.
func (l *leavings) left(d *resourcekeeper.Doomed) (*operation.Left, error) {
	mr := &d.Resource
	if mr.Component == "" {
		return nil, nil
	}
	left := &operation.Left{Component: mr.Component, Cluster: normaliseCluster(mr.Cluster)}
	was := l.going(left.Component, left.Cluster)
	if len(was) == 0 {
		// A trait's, kept in another cluster than the component.
		home := l.home(left.Component)
		if home == "" {
			return nil, nil
		}
		left.Cluster, was = home, l.going(left.Component, home)
	}
	rev := operation.RecordedFor(d.Tracker, mr)
	if rev == "" {
		rev = d.Object.GetLabels()[oam.LabelAppRevision]
	}
	of := revisionIn(l.revisions, rev)
	if of == nil {
		klog.InfoS("deleting what an Application's component had without looking for an Operation: its ApplicationRevision is gone",
			"application", klog.KObj(l.app), "component", mr.Component, "cluster", left.Cluster, "revision", rev)
		return nil, nil
	}
	typ, there, err := typeOf(of, mr.Component)
	if err != nil || !there {
		return nil, err
	}
	left.Is = v2alpha1.OperationLeavingComponent{Type: bare(typ), Revision: rev}

	var stays []v1beta1.ManagedResource
	if l.app.DeletionTimestamp == nil {
		stays = operation.Placed(l.app, l.trackers, left.Component, left.Cluster)
	}
	if len(stays) == 0 {
		left.Is.Namespace = l.namespaceOf(was, mr)
		return left, nil
	}
	now, _ := typeIn(l.nowRevision(), mr.Component)
	if sameType(now, typ) {
		// It has left only if the same is in another namespace.
		if mr.Namespace == "" || !slices.ContainsFunc(stays, func(o v1beta1.ManagedResource) bool { return operation.Twins(&o, mr) }) {
			return nil, nil
		}
		left.Is.Namespace = mr.Namespace
		return left, nil
	}
	if covered, err := l.migrated(left, now); covered || err != nil {
		return nil, err
	}
	left.Is.Namespace = l.namespaceOf(was, mr)
	return left, nil
}

// going is what is to go of component itself in cluster: what the trackers that go have, what is left where it was moved from,
// and the composition it is.
func (l *leavings) going(component, cluster string) []v1beta1.ManagedResource {
	var out []v1beta1.ManagedResource
	for _, rt := range append(slices.Clone(l.trackers.History), l.trackers.Current, l.trackers.Root) {
		if rt == nil {
			continue
		}
		for i := range rt.Spec.ManagedResources {
			mr := &rt.Spec.ManagedResources[i]
			if rt.DeletionTimestamp == nil && !l.movedOff(*mr) {
				continue
			}
			if operation.IsPrimary(mr) && mr.Component == component && (cluster == "" || normaliseCluster(mr.Cluster) == cluster) {
				out = append(out, *mr)
			}
		}
	}
	for _, e := range l.composed {
		if e.Path == component && (cluster == "" || normaliseCluster(e.Cluster) == cluster) {
			out = append(out, resourcetracker.CompositionResource(e))
		}
	}
	return out
}

// home is the one cluster that component goes from, or "" where that is none or several.
func (l *leavings) home(component string) string {
	home := ""
	for _, mr := range l.going(component, "") {
		if in := normaliseCluster(mr.Cluster); home != "" && home != in {
			return ""
		} else {
			home = in
		}
	}
	return home
}

// namespaceOf is where the component that mr is of was placed, was being what it had in the cluster.
func (l *leavings) namespaceOf(was []v1beta1.ManagedResource, mr *v1beta1.ManagedResource) string {
	var twice, all []string
	for i := range was {
		if was[i].Namespace == "" {
			continue
		}
		all = append(all, was[i].Namespace)
		if slices.ContainsFunc(was, func(o v1beta1.ManagedResource) bool { return operation.Twins(&o, &was[i]) }) {
			twice = append(twice, was[i].Namespace)
		}
	}
	from := all
	if len(twice) > 0 {
		if slices.Contains(twice, mr.Namespace) {
			return mr.Namespace
		}
		from = twice
	}
	switch {
	case len(from) == 0:
		return ""
	case slices.Contains(from, l.app.Namespace):
		return l.app.Namespace
	}
	return from[0]
}

// nowRevision is the revision that is rolled out.
func (l *leavings) nowRevision() *v1beta1.ApplicationRevision {
	if rt := l.trackers.Current; rt != nil {
		if rev := revisionIn(l.revisions, rt.Labels[oam.LabelAppRevision]); rev != nil && rev.Spec.DecodeError() == nil {
			return rev
		}
	}
	return &v1beta1.ApplicationRevision{Spec: v1beta1.ApplicationRevisionSpec{ApplicationRevisionCompressibleFields: v1beta1.ApplicationRevisionCompressibleFields{Application: *l.app}}}
}

// migrated reports whether an Operation took left's component to the type now, or a template would have.
func (l *leavings) migrated(left *operation.Left, now string) (bool, error) {
	for _, op := range l.moves {
		if op.Spec.Target.Name == left.Component && slices.Contains(op.Spec.Clusters, left.Cluster) && sameType(op.Spec.Migration.From, left.Is.Type) {
			return true, nil
		}
	}
	tmpl, err := operation.PickMigration(l.migrations, left.Is.Type, now)
	return tmpl != nil, err
}

// holdNeeded has what left depends on, directly or not, wait with it: what of that is about to go from the same cluster, or from
// others if the component is not in that one.
func (l *leavings) holdNeeded(left operation.Left, doomed []resourcekeeper.Doomed) {
	rev := revisionIn(l.revisions, left.Is.Revision)
	if rev == nil {
		return
	}
	app := &rev.Spec.Application
	needs := []string{left.Component}
	all := sources.Dependencies(app.Spec.Components, app.Annotations)
	for i := 0; i < len(needs); i++ {
		for _, d := range all {
			if d.Component == needs[i] && !slices.Contains(needs, d.DependsOn) {
				needs = append(needs, d.DependsOn)
			}
		}
	}
	for _, need := range needs[1:] {
		here := func(d resourcekeeper.Doomed) bool {
			return d.Resource.Component == need && normaliseCluster(d.Resource.Cluster) == left.Cluster
		}
		anywhere := !slices.ContainsFunc(doomed, here)
		for _, d := range doomed {
			if here(d) || anywhere && d.Resource.Component == need {
				l.waits[d.Resource.ResourceKey()] = true
			}
		}
	}
}

func leavingState(reason string) common.LeavingState {
	switch reason {
	case tenancy.RemovalOperationFailed, tenancy.RemovalRestartRefused:
		return common.LeavingFailed
	case tenancy.RemovalOperationRefused:
		return common.LeavingRefused
	}
	return common.LeavingWaiting
}

// sayHeld says in a condition what of held needs somebody first, or else what the first waits for.
func (l *leavings) sayHeld(held []common.LeavingComponent) {
	status := &l.app.Status
	if len(held) == 0 {
		if status.GetCondition(tenancy.ConditionComponentRemovalHeld).Status == corev1.ConditionTrue {
			status.SetConditions(condition.Condition{Type: tenancy.ConditionComponentRemovalHeld, Status: corev1.ConditionFalse, LastTransitionTime: metav1.Now(), Reason: tenancy.RemovalReleased})
		}
		return
	}
	at := max(0, slices.IndexFunc(held, func(c common.LeavingComponent) bool { return c.State != common.LeavingWaiting }))
	reason := map[common.LeavingState]condition.ConditionReason{common.LeavingWaiting: tenancy.RemovalWaitingForOperation,
		common.LeavingFailed: tenancy.RemovalOperationFailed, common.LeavingRefused: tenancy.RemovalOperationRefused}[held[at].State]
	message := fmt.Sprintf("%s is still in cluster %s: %s", held[at].Component, held[at].Cluster, held[at].Message)
	if more := len(held) - 1; more > 0 {
		message += fmt.Sprintf(" (and %d more in status.leaving)", more)
	}
	status.SetConditions(condition.Condition{Type: tenancy.ConditionComponentRemovalHeld, Status: corev1.ConditionTrue, LastTransitionTime: metav1.Now(), Reason: reason, Message: message})
}

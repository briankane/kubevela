/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/cue/definition"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	addonutil "github.com/oam-dev/kubevela/pkg/utils/addon"
	"github.com/oam-dev/kubevela/pkg/utils/apply"
)

// Left is a component, or a part of one, that leaves a cluster.
type Left struct {
	Component, Cluster string
	// Is what it last was there.
	Is v2alpha1.OperationLeavingComponent
}

// componentOf is what the removal of a component of types is called.
func componentOf(types ...string) string {
	return "a component of type " + strings.Join(types, " or ")
}

// shipped reports whether a crate or an addon installed tmpl, which KubeVela marks as it installs it. Only whoever may write
// templates in vela-system could mark one of their own, and it then goes after the platform's rather than before.
func shipped(tmpl *v2alpha1.OperationTemplate) bool {
	l := tmpl.Labels
	return l[types.LabelDefinitionCrate] != "" || l[oam.LabelAddonName] != "" || strings.HasPrefix(l[oam.LabelAppName], addonutil.AddonAppPrefix)
}

// ComponentRemovals are the templates that run when a component leaves a cluster.
func ComponentRemovals(ctx context.Context, cli client.Reader) ([]*v2alpha1.OperationTemplate, error) {
	return removals(ctx, cli, v2alpha1.OperationAttachScopeComponent, "")
}

// PickComponentRemoval is the one of all, which are for the removal of components, for one of type typ, or nil. The platform's
// own goes before one that a crate or an addon installed.
func PickComponentRemoval(all []*v2alpha1.OperationTemplate, typ string) (*v2alpha1.OperationTemplate, error) {
	found := componentRemovalsFor(all, typ)
	if len(found) > 1 {
		return nil, severalFor(found, componentOf(typ))
	}
	if len(found) == 0 {
		return nil, nil
	}
	return found[0], nil
}

func componentRemovalsFor(all []*v2alpha1.OperationTemplate, typ string) []*v2alpha1.OperationTemplate {
	var own, theirs []*v2alpha1.OperationTemplate
	for _, t := range all {
		switch {
		case !isFor(t, typ):
		case shipped(t):
			theirs = append(theirs, t)
		default:
			own = append(own, t)
		}
	}
	if len(own) == 0 {
		return theirs
	}
	return own
}

// LeavingHoldersOf are the templates that hold what app's status says is leaving: those of the Operations, or those for its type
// where there is no Operation yet.
func LeavingHoldersOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) ([]*v2alpha1.OperationTemplate, error) {
	var all, out []*v2alpha1.OperationTemplate
	add := func(of ...*v2alpha1.OperationTemplate) {
		for _, t := range of {
			if !slices.ContainsFunc(out, func(o *v2alpha1.OperationTemplate) bool { return o.Name == t.Name }) {
				out = append(out, t)
			}
		}
	}
	for _, l := range app.Status.Leaving {
		op := &v2alpha1.Operation{}
		if l.Operation != "" {
			err := cli.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: l.Operation}, op)
			if err != nil && !apierrors.IsNotFound(err) {
				return nil, err
			}
			if err == nil {
				if RemovalLetGo(op) {
					continue
				}
				tmpl, err := holderOf(ctx, cli, op)
				if err != nil {
					return nil, err
				}
				if tmpl != nil {
					add(tmpl)
				}
				continue
			}
		}
		if all == nil {
			var err error
			if all, err = ComponentRemovals(ctx, cli); err != nil {
				return nil, err
			}
		}
		add(componentRemovalsFor(all, l.Type)...)
	}
	return out, nil
}

// RemovesType reports whether a template with attach is for the removal of a component of type typ.
func RemovesType(attach *v2alpha1.OperationAttach, typ string) bool {
	return attach.Removal() && Scope(attach) == v2alpha1.OperationAttachScopeComponent && slices.ContainsFunc(attach.AllowedComponentTypes, func(t string) bool { return SameType(t, typ) })
}

func isFor(tmpl *v2alpha1.OperationTemplate, typ string) bool {
	return RemovesType(&tmpl.Spec.Attach, typ)
}

// leavesAlso is the name of another template that tmpl, which is for the removal of components, could not be told from for one
// of its types, or "".
func leavesAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	all, err := ComponentRemovals(ctx, cli)
	if err != nil {
		return "", err
	}
	for _, t := range all {
		if t.Name != tmpl.Name && shipped(t) == shipped(tmpl) && slices.ContainsFunc(tmpl.Spec.Attach.AllowedComponentTypes, func(typ string) bool { return isFor(t, typ) }) {
			return t.Name, nil
		}
	}
	return "", nil
}

// Name is what left is called: the component, or the path of the part.
func (left Left) Name() string {
	if left.Is.Part != "" {
		return left.Is.Part
	}
	return left.Component
}

// IsLeaving reports whether op is for a component, or a part of one, that leaves a cluster.
func IsLeaving(op *v2alpha1.Operation) bool {
	return op.Spec.Removal != nil && op.Spec.Removal.Component != nil
}

// PartLeaving is the path of the part whose removal op is for, or "".
func PartLeaving(op *v2alpha1.Operation) string {
	if !IsLeaving(op) {
		return ""
	}
	return op.Spec.Removal.Component.Part
}

// LeftOf is the component that op, which IsLeaving, is for.
func LeftOf(op *v2alpha1.Operation) Left {
	return Left{Component: op.Spec.Target.Name, Cluster: op.Spec.Clusters[0], Is: *op.Spec.Removal.Component}
}

// NewLeaving is the Operation that runs, with the OperationTemplate called template, before what left has is deleted. It is in
// app's namespace and outlives app. again tells apart those for a component that one revision dispatched and that left more
// than once.
func NewLeaving(template string, app *v1beta1.Application, left Left, again int) *v2alpha1.Operation {
	return newLeaving(template, leavingName(app, left.Component, left.Cluster, left.Is.Namespace, left.Is.Revision, strconv.Itoa(again)), app, left)
}

// PartLeavingName is the name of the Operation that runs before the part of app at path is deleted from cluster, which was
// first to go at since.
func PartLeavingName(app *v1beta1.Application, path, cluster string, since metav1.Time) string {
	return leavingName(app, path, cluster, since.UTC().Format(time.RFC3339))
}

func leavingName(app *v1beta1.Application, what string, of ...string) string {
	on := notInAName.ReplaceAllString(strings.ToLower("remove-"+app.Name+"-"+what), "-")
	return shorten(on, strings.Join(append([]string{string(app.UID), what}, of...), "/"))
}

func newLeaving(template, name string, app *v1beta1.Application, left Left) *v2alpha1.Operation {
	is := left.Is
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: app.Namespace, Name: name},
		Spec: v2alpha1.OperationSpec{
			Template: template,
			Target:   &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: app.Name, Name: left.Component},
			Clusters: []string{left.Cluster},
			Removal:  &v2alpha1.OperationRemoved{UID: app.UID, Namespace: app.Namespace, Component: &is},
			// That it Succeeded is why the component may go, so it is not collected before KubeVela has seen it.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// LeavingOf are the Operations for components of app that leave a cluster, by name.
func LeavingOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) (map[string]*v2alpha1.Operation, error) {
	return leavingWhere(ctx, cli, app, func(op *v2alpha1.Operation) bool { return PartLeaving(op) == "" })
}

// PartsLeavingOf are those for parts of its compositions.
func PartsLeavingOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) (map[string]*v2alpha1.Operation, error) {
	return leavingWhere(ctx, cli, app, func(op *v2alpha1.Operation) bool { return PartLeaving(op) != "" })
}

func leavingWhere(ctx context.Context, cli client.Reader, app *v1beta1.Application, is func(*v2alpha1.Operation) bool) (map[string]*v2alpha1.Operation, error) {
	list := &v2alpha1.OperationList{}
	if err := cli.List(ctx, list, client.InNamespace(app.Namespace)); err != nil {
		return nil, fmt.Errorf("list the Operations in %s: %w", app.Namespace, err)
	}
	out := map[string]*v2alpha1.Operation{}
	for i := range list.Items {
		if op := &list.Items[i]; IsLeaving(op) && is(op) && op.Spec.Removal.UID == app.UID && op.Spec.Target.OfApplication() && op.Spec.Target.ApplicationName() == app.Name {
			out[op.Name] = op
		}
	}
	return out, nil
}

// aboutToAsk is how long after placement took a component off a cluster its Operation is there, if there is one for it.
const aboutToAsk = time.Minute

// LeavingWaits is what keeps cluster as it is while components of app leave it, or "": their Operations that have yet to let them
// go, or that could not be created.
func LeavingWaits(ctx context.Context, cli client.Reader, app *v1beta1.Application, cluster string) (string, error) {
	ops, err := leavingWhere(ctx, cli, app, func(*v2alpha1.Operation) bool { return true })
	if err != nil {
		return "", err
	}
	listed := map[string]bool{}
	for _, l := range app.Status.Leaving {
		if clusterName(l.Cluster) != clusterName(cluster) {
			continue
		}
		if l.State == common.LeavingRefused {
			return l.Message, nil
		}
		listed[l.Operation] = true
	}
	for _, name := range slices.Sorted(maps.Keys(ops)) {
		op := ops[name]
		left := LeftOf(op)
		if clusterName(left.Cluster) != clusterName(cluster) || RemovalLetGo(op) || endedBy(op, app) {
			continue
		}
		since, moved := Moved(app, left.Component, cluster)
		// One that is over may have been for an earlier time.
		if !op.IsTerminal() || listed[name] || moved && !op.CreationTimestamp.Before(&since) {
			return standing(op).Message, nil
		}
	}
	for _, p := range app.Status.Placements {
		if since, moved := Moved(app, p.Component, cluster); moved && time.Since(since.Time) < aboutToAsk {
			return "component " + p.Component + " is about to leave", nil
		}
	}
	return "", nil
}

// HoldLeaving is how the removal of left stands with its Operation, which it starts if one of templates is for it. ops are what
// LeavingOf gives, to which it adds that. made is when the newest of what left has was created: what an Operation let go before
// then was there before. placed is when app was last rolled out with it there, or when placement took it off: an Operation from
// before then was for an earlier change, that was taken back.
func HoldLeaving(ctx context.Context, cli client.Client, app *v1beta1.Application, left Left, made, placed metav1.Time, ops map[string]*v2alpha1.Operation, templates []*v2alpha1.OperationTemplate) (Hold, string, error) {
	op := NewLeaving("", app, left, 0)
	for again := 1; ops[op.Name] != nil && overBefore(ops[op.Name], app, made, placed); again++ {
		op = NewLeaving("", app, left, again)
	}
	if is := ops[op.Name]; is != nil {
		return standing(is), is.Name, noteRemoverOf(ctx, cli, app, is)
	}
	op.Spec.Removal.RemovedBy = TakenOutBy(app, left)
	return startLeaving(ctx, cli, app, op, ops, templates)
}

// HoldPart is HoldLeaving for a part of a composition, which by took out, and whose Operation is called name.
func HoldPart(ctx context.Context, cli client.Client, app *v1beta1.Application, left Left, by *v2alpha1.OperationRemovedBy, name string, ops map[string]*v2alpha1.Operation, templates []*v2alpha1.OperationTemplate) (Hold, error) {
	if is := ops[name]; is != nil {
		return standing(is), noteRemoverOf(ctx, cli, app, is)
	}
	op := newLeaving("", name, app, left)
	op.Spec.Removal.RemovedBy = by
	hold, _, err := startLeaving(ctx, cli, app, op, ops, templates)
	return hold, err
}

// Standing is what op, a removal, has what it is for wait for.
func Standing(op *v2alpha1.Operation) Hold { return standing(op) }

// startLeaving starts op, whose template is the one of templates that is for it, if there is one.
func startLeaving(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation, ops map[string]*v2alpha1.Operation, templates []*v2alpha1.OperationTemplate) (Hold, string, error) {
	refused := func(err error) (Hold, string, error) {
		return Hold{Held: true, Reason: tenancy.RemovalOperationRefused, Message: err.Error()}, "", nil
	}
	tmpl, err := PickComponentRemoval(templates, op.Spec.Removal.Component.Type)
	if err != nil {
		return refused(err)
	}
	if tmpl == nil {
		return Hold{Reason: tenancy.RemovalReleased}, "", nil
	}
	op.Spec.Template = TemplateReference(tmpl)
	switch err := cli.Create(ctx, op); {
	case apierrors.IsAlreadyExists(err):
		if err := cli.Get(ctx, client.ObjectKeyFromObject(op), op); err != nil {
			return Hold{}, "", err
		}
		if !IsLeaving(op) || op.Spec.Removal.UID != app.UID {
			return refused(fmt.Errorf("the Operation %s/%s has the name of the one that removes it, and is another: delete it", op.Namespace, op.Name))
		}
	case err != nil:
		return refused(fmt.Errorf("OperationTemplate %s holds the removal, and its Operation cannot be created: %w", tmpl.Name, err))
	}
	ops[op.Name] = op
	return standing(op), op.Name, nil
}

// overBefore reports whether op was for an earlier time its component left: app took that back, or op let go of it before what is
// there now was made.
func overBefore(op *v2alpha1.Operation, app *v1beta1.Application, made, placed metav1.Time) bool {
	if op.IsTerminal() && (endedBy(op, app) || op.CreationTimestamp.Before(&placed)) {
		return true
	}
	switch {
	case op.Status.Skipped != nil:
		return op.Status.Skipped.Time.Before(&made) || op.Status.Skipped.Time.Before(&placed)
	case op.Status.Phase == v2alpha1.OperationPhaseSucceeded && op.Status.CompletionTime != nil:
		return op.Status.CompletionTime.Before(&made)
	}
	return false
}

// PlacementsOf are the clusters that op's target is in. For a component that leaves one, that is where it leaves.
func PlacementsOf(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation) ([]Placement, error) {
	if op.Spec.Migration != nil && op.Spec.Migration.Part != "" || PartLeaving(op) != "" {
		// A part that runs once at the hub is there whether or not its component is.
		e, err := PartOf(ctx, cli, app, op, false)
		if err != nil || e == nil {
			return nil, err
		}
		return []Placement{{Cluster: clusterName(e.Cluster), Recorded: e.Cluster, Namespaces: []string{e.Namespace}}}, nil
	}
	placements, err := Placements(ctx, cli, app, op.Spec.Target)
	if err != nil || !IsLeaving(op) {
		return placements, err
	}
	left := LeftOf(op)
	for _, p := range placements {
		if p.Cluster != left.Cluster {
			continue
		}
		if p.Namespaces = nil; left.Is.Namespace != "" {
			p.Namespaces = []string{left.Is.Namespace}
		}
		return []Placement{p}, nil
	}
	return nil, nil
}

// Moved reports whether app's placement took component off cluster, where it is until it is removed, and since when. One with no
// time may be on the cluster for another reason still, and has not moved.
func Moved(app *v1beta1.Application, component, cluster string) (metav1.Time, bool) {
	var since metav1.Time
	moved := false
	for _, p := range app.Status.Placements {
		if component == "" || p.Component != component {
			continue
		}
		if slices.Contains(p.Clusters, clusterName(cluster)) {
			return metav1.Time{}, false
		}
		if at, settled := p.LeavingSince[clusterName(cluster)]; settled && slices.Contains(p.Leaving, clusterName(cluster)) {
			moved = true
			if since.Before(&at) {
				since = at
			}
		}
	}
	return since, moved
}

// StillThere is what a cluster still has of what op removes, a component of app or a part of one, that was let go, such as "ConfigMap db", or "".
func StillThere(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation) (string, error) {
	left := LeftOf(op)
	if left.Is.Part != "" {
		if e, err := PartOf(ctx, cli, app, op, false); err != nil || e == nil {
			return "", err
		}
		return "what " + left.Is.Part + " made", nil
	}
	if _, moved := Moved(app, left.Component, left.Cluster); moved && app.DeletionTimestamp == nil {
		// KubeVela says so for as long as anything of it is there. Its tracker no longer says whose a resource is once that is deleted.
		return "what " + left.Component + " has", nil
	}
	tracked := appkeeper.NewAppResourceTracker(app)
	trackers, err := tracked.LoadTrackers(ctx, cli)
	if err != nil {
		return "", fmt.Errorf("find where Application %s is dispatched: %w", app.Name, err)
	}
	if trackers.Root != nil {
		now := rolledOut(app, trackers)
		for _, e := range trackers.Root.Spec.Compositions {
			if e.Path == left.Component && clusterName(e.Cluster) == left.Cluster && !e.Orphan && !KeepsComposition(app, e, now) {
				return "what " + left.Component + " made", nil
			}
		}
	}
	stays := map[string]bool{}
	var going []v1beta1.ManagedResource
	for _, rt := range append(slices.Clone(trackers.History), trackers.Root, trackers.Current) {
		if rt == nil {
			continue
		}
		for _, mr := range rt.Spec.ManagedResources {
			switch {
			case mr.Deleted || mr.Component != left.Component || clusterName(mr.Cluster) != left.Cluster:
			case rt.DeletionTimestamp == nil:
				stays[mr.ResourceKey()] = true
			case !mr.SkipGC:
				going = append(going, mr)
			}
		}
	}
	for i := range going {
		mr := &going[i]
		elsewhere := mr.Namespace != left.Is.Namespace && slices.ContainsFunc(going, func(o v1beta1.ManagedResource) bool { return o.Namespace == left.Is.Namespace && Twins(&o, mr) })
		if stays[mr.ResourceKey()] || elsewhere {
			continue
		}
		live := mr.ToUnstructured()
		if err := cli.Get(multicluster.ContextWithClusterName(ctx, left.Cluster), mr.NamespacedName(), live); err != nil {
			if multicluster.IsNotFoundOrClusterNotExists(err) || meta.IsNoMatchError(err) {
				continue
			}
			return "", fmt.Errorf("look for %s in cluster %s: %w", mr.DisplayName(), left.Cluster, err)
		}
		if tracked.ControlledBy(live) == tracked.Key() || apply.ContainsSharer(live.GetAnnotations()[oam.AnnotationAppSharedBy], tracked.Key()) {
			return mr.Kind + " " + mr.Name, nil
		}
	}
	return "", nil
}

// Twins reports whether a and b are the same but for their namespaces, as what a component has is where it is placed twice.
func Twins(a, b *v1beta1.ManagedResource) bool {
	return a.Namespace != "" && b.Namespace != "" && a.Namespace != b.Namespace && a.Name == b.Name && a.GroupVersionKind().GroupKind() == b.GroupVersionKind().GroupKind()
}

// IsPrimary reports whether mr is of a component itself, rather than of a trait of it, which may be kept in another cluster.
func IsPrimary(mr *v1beta1.ManagedResource) bool {
	return !mr.Deleted && mr.Component != "" && (mr.Trait == "" || mr.Trait == definition.AuxiliaryWorkload)
}

// Placed is what app's trackers have component as, in cluster, for the revision that is rolled out. That is nothing where app's
// placement took it off the cluster.
func Placed(app *v1beta1.Application, trackers resourcetracker.Trackers, component, cluster string) []v1beta1.ManagedResource {
	var out []v1beta1.ManagedResource
	if _, moved := Moved(app, component, cluster); moved {
		return nil
	}
	add := func(rt *v1beta1.ResourceTracker, is func(*v1beta1.ManagedResource) bool) {
		if rt == nil || rt.DeletionTimestamp != nil {
			return
		}
		for i := range rt.Spec.ManagedResources {
			if mr := &rt.Spec.ManagedResources[i]; IsPrimary(mr) && mr.Component == component && clusterName(mr.Cluster) == clusterName(cluster) && is(mr) {
				out = append(out, *mr)
			}
		}
	}
	add(trackers.Current, func(*v1beta1.ManagedResource) bool { return true })
	now := rolledOut(app, trackers)
	if trackers.Current != nil {
		add(trackers.Root, func(mr *v1beta1.ManagedResource) bool { return RecordedFor(trackers.Root, mr) == now })
	}
	if trackers.Root != nil && trackers.Root.DeletionTimestamp == nil && now != "" {
		for _, e := range trackers.Root.Spec.Compositions {
			if e.Path == component && clusterName(e.Cluster) == clusterName(cluster) && e.AppRevision == now && e.Retired == "" {
				out = append(out, resourcetracker.CompositionResource(e))
			}
		}
	}
	return out
}

// rolledOut is the revision of app that is rolled out, or "". One of compositions alone has no current tracker.
func rolledOut(app *v1beta1.Application, trackers resourcetracker.Trackers) string {
	if trackers.Current != nil {
		return trackers.Current.Labels[oam.LabelAppRevision]
	}
	if app.Status.LatestRevision != nil {
		return app.Status.LatestRevision.Name
	}
	return ""
}

// KeepsComposition reports whether app still asks for e, a component that is a composition. now is the revision that is rolled
// out: once it is, an entry of an earlier one is for a cluster that the component is no longer placed in. What a component was
// before it was migrated is never asked for.
func KeepsComposition(app *v1beta1.Application, e v1beta1.CompositionEntry, now string) bool {
	return app.DeletionTimestamp == nil && e.Retired == "" && (e.AppRevision == "" || now == "" || e.AppRevision == now) &&
		slices.ContainsFunc(app.Spec.Components, func(c common.ApplicationComponent) bool { return c.Name == e.Path })
}

// stays is why op no longer removes its component: app, which rolls out rev, has it where it was. It is "" while that is not so.
func stays(ctx context.Context, cli client.Client, op *v2alpha1.Operation, app *v1beta1.Application, rev *v1beta1.ApplicationRevision) (string, error) {
	trackers, err := appkeeper.NewAppResourceTracker(app).LoadTrackers(ctx, cli)
	if err != nil {
		return "", fmt.Errorf("find where Application %s is dispatched: %w", app.Name, err)
	}
	left := LeftOf(op)
	for _, c := range rev.Spec.Application.Spec.Components {
		if c.Name == left.Component && Back(app, trackers, left, c.Type) {
			return fmt.Sprintf("%s is no longer to be removed from cluster %s: Application %s has it there again", left.Component, left.Cluster, app.Name), nil
		}
	}
	return "", nil
}

// Back reports whether left, which is of app, that is not being deleted, is placed where it was after all, as trackers have it.
// now is the type the component is of.
func Back(app *v1beta1.Application, trackers resourcetracker.Trackers, left Left, now string) bool {
	return SameType(left.Is.Type, now) && slices.ContainsFunc(Placed(app, trackers, left.Component, left.Cluster), func(mr v1beta1.ManagedResource) bool {
		return mr.Namespace == left.Is.Namespace || left.Is.Namespace == ""
	})
}

// RecordedFor is the revision that mr was applied for, as rt has it, or "". The root tracker outlives revisions, so there it
// is what the resource itself says.
func RecordedFor(rt *v1beta1.ResourceTracker, mr *v1beta1.ManagedResource) string {
	if rt.Spec.Type != v1beta1.ResourceTrackerTypeRoot {
		return rt.Labels[oam.LabelAppRevision]
	}
	obj, err := mr.ToUnstructuredWithData()
	if err != nil {
		return ""
	}
	return obj.GetLabels()[oam.LabelAppRevision]
}

// ComponentName is the name that the objects of what is at path have: the component's, or for a part its path as one name.
func ComponentName(path string) string { return strings.ReplaceAll(path, "/", "-") }

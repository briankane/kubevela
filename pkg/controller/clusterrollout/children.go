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

package clusterrollout

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutchild"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// isParent reports whether ro moves no cluster itself, so that its steps may start other rollouts, its children.
func isParent(ro *v1beta1.ClusterRollout) bool { return ro.Spec.TargetBlueprint == nil }

// settled are the targetBlueprints of ro, each with its revision, or what there is to wait for.
func (r *Reconciler) settled(ctx context.Context, ro *v1beta1.ClusterRollout) (targets []v1beta1.ClusterRolloutTarget, waits string, err error) {
	if len(ro.Spec.TargetBlueprints) == 0 {
		return nil, "", nil
	}
	for _, t := range ro.Spec.TargetBlueprints {
		revision, waits, err := r.revision(ctx, ro.Namespace, &t)
		if err != nil || waits != "" {
			return nil, waits, err
		}
		targets = append(targets, v1beta1.ClusterRolloutTarget{Name: t.Name, Revision: revision})
	}
	// A rollout keeps the clusters of its children until it is over. Were two at work on one blueprint, each could have what
	// the other waits for.
	var all v1beta1.ClusterRolloutList
	if err := r.APIReader.List(ctx, &all, client.InNamespace(ro.Namespace)); err != nil {
		return nil, "", err
	}
	var others []string
	for i := range all.Items {
		o := &all.Items[i]
		if o.UID == ro.UID || o.Status.StartTime == nil || o.Over() || o.DeletionTimestamp != nil {
			continue
		}
		for _, t := range targets {
			if target(o, t.Name) != nil {
				others = append(others, o.Name+" rolls out "+t.Name)
				break
			}
		}
	}
	if len(others) > 0 {
		return nil, "waiting for other rollouts to be over: " + strings.Join(others, "; "), nil
	}
	return targets, "", nil
}

// target is what ro settled for blueprint, or nil where it does not list that.
func target(ro *v1beta1.ClusterRollout, blueprint string) *v1beta1.ClusterRolloutTarget {
	for i := range ro.Status.TargetBlueprints {
		if t := &ro.Status.TargetBlueprints[i]; t.Name == blueprint {
			return t
		}
	}
	return nil
}

// childOf reads the rollout that c stands for, or nil where it is not there, or is not ro's.
func (r *Reconciler) childOf(ctx context.Context, ro *v1beta1.ClusterRollout, c *v1beta1.ClusterRolloutChild) (*v1beta1.ClusterRollout, error) {
	child := &v1beta1.ClusterRollout{}
	if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: ro.Namespace, Name: c.Name}, child); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if child.DeletionTimestamp != nil || !metav1.IsControlledBy(child, ro) || (c.UID != "" && c.UID != child.UID) {
		return nil, nil
	}
	return child, nil
}

// noted has c say how child stands.
func noted(c *v1beta1.ClusterRolloutChild, child *v1beta1.ClusterRollout) {
	c.UID, c.Phase, c.Message, c.Counts = child.UID, child.Status.Phase, child.Status.Message, child.Status.Counts.DeepCopy()
	if c.Phase == "" {
		c.Phase = v1beta1.RolloutPending
	}
	c.StartTime, c.CompletionTime = child.Status.StartTime.DeepCopy(), child.Status.CompletionTime.DeepCopy()
}

const wasDeleted = "it was deleted: what it moved stays where it is"

// family is how the clusters of a parent's children stand.
type family struct {
	// forward are those on the revision they were moved to, and back those that were put back.
	forward, back int
	// going is whether a child is not over.
	going bool
}

// children brings ro's record of its children up to date.
func (r *Reconciler) children(ctx context.Context, ro *v1beta1.ClusterRollout) (family, error) {
	var out family
	for i := range ro.Status.Children {
		c := &ro.Status.Children[i]
		child, err := r.childOf(ctx, ro, c)
		if err != nil {
			return out, err
		}
		if child == nil {
			if c.UID != "" && c.CompletionTime == nil {
				c.Phase, c.Message, c.CompletionTime = v1beta1.RolloutFailed, wasDeleted, ptr.To(metav1.Now())
			}
			if c.Counts != nil && c.StartTime != nil && c.Phase != v1beta1.RolloutRolledBack {
				out.forward += int(c.Counts.Total - c.Counts.PutBack)
			}
			continue
		}
		noted(c, child)
		out.going = out.going || !child.Over()
		for _, sc := range child.Status.Clusters {
			switch {
			case sc.MovedAt == nil || sc.Status == v1beta1.RolloutClusterPassedOver:
			case sc.PutBack && sc.Status != v1beta1.RolloutClusterFailed:
				out.back++
			default:
				out.forward++
			}
		}
	}
	return out, nil
}

// stepOf is what c is called to whoever wrote the steps of ro: its step, unless that started others too.
func stepOf(ro *v1beta1.ClusterRollout, c *v1beta1.ClusterRolloutChild) string {
	for _, o := range ro.Status.Children {
		if o.Step == c.Step && o.Name != c.Name {
			return c.Name
		}
	}
	return c.Step
}

// going are the children of ro that are not over.
func going(ro *v1beta1.ClusterRollout) string {
	var out []string
	for i := range ro.Status.Children {
		if c := &ro.Status.Children[i]; c.CompletionTime == nil {
			out = append(out, c.Name)
		}
	}
	return strings.Join(out, ", ")
}

// concludeFamily gives a parent the phase that its steps, once done, and its children come to.
func concludeFamily(ro *v1beta1.ClusterRollout, all family) {
	why := failure(ro.Status.Workflow)
	var done, not, never []string
	for i := range ro.Status.Children {
		c := &ro.Status.Children[i]
		if c.Phase == v1beta1.RolloutSucceeded {
			done = append(done, stepOf(ro, c))
			continue
		}
		is := string(c.Phase)
		if is == "" {
			is = "not started"
		}
		not = append(not, stepOf(ro, c)+" ("+is+")")
	}
	for _, t := range ro.Status.TargetBlueprints {
		if !slices.ContainsFunc(ro.Status.Children, func(c v1beta1.ClusterRolloutChild) bool { return c.Blueprint == t.Name }) {
			never = append(never, t.Name)
		}
	}
	message := "rolled out: " + strings.Join(done, ", ")
	if len(done) == 0 {
		message = "nothing rolled out"
	}
	if len(not) > 0 {
		message += "; not: " + strings.Join(not, ", ")
	}
	if len(never) > 0 {
		message += "; no step started a rollout of " + strings.Join(never, ", ")
	}
	if why != "" {
		message = why + "; " + message
	}
	switch {
	case all.back > 0 && all.forward == 0:
		finish(ro, v1beta1.RolloutRolledBack, message+"; "+clusters(all.back)+" put back")
	case ro.Status.Workflow.Phase == workflowv1alpha1.WorkflowStateSucceeded && len(not) == 0 && len(never) == 0:
		finish(ro, v1beta1.RolloutSucceeded, message)
	default:
		finish(ro, v1beta1.RolloutFailed, message)
	}
}

// adopted says that ro was started by another, once that is so. It is refused where the one it names knows nothing of it.
func (r *Reconciler) adopted(ctx context.Context, ro *v1beta1.ClusterRollout) (refused string, err error) {
	by := rolloutchild.ParentOf(ro)
	if by == nil {
		return "", nil
	}
	parent := &v1beta1.ClusterRollout{}
	if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: ro.Namespace, Name: by.Name}, parent); client.IgnoreNotFound(err) != nil {
		return "", err
	}
	i := slices.IndexFunc(parent.Status.Children, func(c v1beta1.ClusterRolloutChild) bool {
		return c.Name == ro.Name && ro.Spec.TargetBlueprint != nil && c.Blueprint == ro.Spec.TargetBlueprint.Name && c.Revision == ro.Spec.TargetBlueprint.Revision
	})
	if parent.UID != by.UID || i < 0 || !equality.Semantic.DeepEqual(parent.Spec.Invoker, ro.Spec.Invoker) {
		return "ClusterRollout " + by.Name + ", which owns it, did not start it", nil
	}
	ro.Status.Parent = &v1beta1.ClusterRolloutParent{Name: parent.Name, UID: parent.UID, Step: parent.Status.Children[i].Step}
	return "", nil
}

// parentOf reads the rollout that started ro, or nil where that is gone or over.
func parentOf(ctx context.Context, cli client.Reader, ro *v1beta1.ClusterRollout) (*v1beta1.ClusterRollout, error) {
	is, parent := ro.Status.Parent, &v1beta1.ClusterRollout{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: ro.Namespace, Name: is.Name}, parent); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if parent.UID != is.UID || parent.DeletionTimestamp != nil || parent.Over() {
		return nil, nil
	}
	return parent, nil
}

// Start implements oamprovidertypes.ClusterRollout.
func (f *fleet) Start(step string, what oamprovidertypes.RolloutStart) (*v1beta1.ClusterRollout, outcome, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch by := f.ro.Status.Parent; {
	case by != nil:
		return nil, failed("ClusterRollout %s started this one, and one that was started cannot start others", by.Name), nil
	case !isParent(f.ro):
		return nil, failed("this rollout has a targetBlueprint, so it moves clusters itself and cannot start others"), nil
	case what.Blueprint == "":
		return nil, failed("blueprint is required"), nil
	}
	if len(f.ro.Status.TargetBlueprints) > 0 {
		listed := target(f.ro, what.Blueprint)
		if listed == nil {
			return nil, outcome{Message: "nothing started: " + what.Blueprint + " is not one of the targetBlueprints of ClusterRollout " + f.ro.Name}, nil
		}
		if what.Revision != "" && what.Revision != listed.Revision {
			return nil, failed("the step asks for %s, and ClusterRollout %s rolls out %s", what.Revision, f.ro.Name, listed.Revision), nil
		}
	}
	name, err := rolloutchild.Name(f.ro, step, what)
	if err != nil {
		return nil, outcome{}, err
	}
	there := &v1beta1.ClusterRollout{}
	switch err := f.APIReader.Get(f.ctx, client.ObjectKey{Namespace: f.ro.Namespace, Name: name}, there); {
	case kerrors.IsNotFound(err):
		there = nil
	case err != nil:
		return nil, outcome{}, err
	}
	i := slices.IndexFunc(f.ro.Status.Children, func(c v1beta1.ClusterRolloutChild) bool { return c.Name == name })
	if i < 0 {
		if there != nil {
			return nil, notOurs(name), nil
		}
		waits, err := f.expect(step, name, what)
		if err != nil || waits != "" {
			return nil, outcome{Waiting: waits != "", Message: waits}, err
		}
		i = len(f.ro.Status.Children) - 1
	}
	c := &f.ro.Status.Children[i]
	switch {
	case c.Step != step:
		return nil, failed("step %s started ClusterRollout %s: give this one another name", c.Step, name), nil
	case there == nil && c.UID != "":
		return nil, failed("ClusterRollout %s was deleted", name), nil
	case there == nil && c.CompletionTime != nil:
		return nil, failed("%s", c.Message), nil
	}
	want := f.childFor(c, what)
	if there == nil {
		there = want.DeepCopy()
		if err := f.Create(f.ctx, there); kerrors.IsAlreadyExists(err) {
			return nil, outcome{Waiting: true, Message: "ClusterRollout " + name + " was just created"}, nil
		} else if err != nil {
			if !opoperation.Passing(err) {
				c.Phase, c.Message, c.CompletionTime = v1beta1.RolloutFailed, "it could not be created: "+err.Error(), ptr.To(metav1.Now())
			}
			return nil, outcome{}, err
		}
	}
	if !metav1.IsControlledBy(there, f.ro) || (c.UID != "" && c.UID != there.UID) {
		return nil, notOurs(name), nil
	}
	is := there.Spec.DeepCopy()
	is.Paused = false
	if !equality.Semantic.DeepEqual(is, &want.Spec) {
		return nil, failed("the step asks for something else than ClusterRollout %s, which it started: give this one another name", name), nil
	}
	noted(c, there)
	return there.DeepCopy(), outcome{Message: "ClusterRollout " + name + " started"}, nil
}

func notOurs(name string) outcome {
	return failed("there is a ClusterRollout %s that this one did not start", name)
}

// expect writes into the status of f's rollout that step is about to start one called name, before that is created: whatever
// names f's as its parent and is not written there is refused. It says what there is to wait for first.
func (f *fleet) expect(step, name string, what oamprovidertypes.RolloutStart) (waits string, err error) {
	c := v1beta1.ClusterRolloutChild{Name: name, Step: step, Blueprint: what.Blueprint, Strategy: what.Strategy}
	if listed := target(f.ro, what.Blueprint); listed != nil {
		c.Revision = listed.Revision
	} else if c.Revision, waits, err = f.revision(f.ctx, f.ro.Namespace, &v1beta1.ClusterRolloutTarget{Name: what.Blueprint, Revision: what.Revision}); err != nil || waits != "" {
		return waits, err
	}
	was, is := f.ro.DeepCopy(), f.ro.DeepCopy()
	is.Status.Children = append(is.Status.Children, c)
	if err := f.record(f.ctx, was, is); err != nil {
		return "", err
	}
	f.ro.Status.Children = append(f.ro.Status.Children, c)
	return "", nil
}

// childFor is the rollout that c stands for, as KubeVela creates it.
func (f *fleet) childFor(c *v1beta1.ClusterRolloutChild, what oamprovidertypes.RolloutStart) *v1beta1.ClusterRollout {
	out := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: f.ro.Namespace, Name: c.Name,
		OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(f.ro, v1beta1.SchemeGroupVersion.WithKind("ClusterRollout"))}},
		Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: what.Blueprint, Revision: cmp.Or(what.Revision, c.Revision)}, Invoker: f.ro.Spec.Invoker.DeepCopy(),
			BreakRequirements: f.ro.Spec.BreakRequirements || what.BreakRequirements}}
	if what.Strategy != "" {
		out.Spec.StrategyRef = &v1beta1.ClusterRolloutStrategyReference{Name: what.Strategy}
	}
	if len(what.MatchLabels) > 0 {
		out.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: what.MatchLabels}
	}
	return out
}

// Started implements oamprovidertypes.ClusterRollout.
func (f *fleet) Started(name string) (*v1beta1.ClusterRollout, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.ro.Status.Children {
		if c := &f.ro.Status.Children[i]; c.Name == name {
			return f.childOf(f.ctx, f.ro, c)
		}
	}
	return nil, nil
}

// stuck says that f's rollout waits for ever: for a cluster that another rollout keeps until it is over, while that one, or
// one that it waits for in turn, waits for a cluster that the rollout which started f's keeps.
func (f *fleet) stuck(list []v1beta1.SpokeCluster) (string, error) {
	if f.ro.Status.Parent == nil {
		return "", nil
	}
	mine := f.ro.Status.Parent.UID
	// keepers are the other parents whose children have clusters that child, one of the parent with this uid, is for.
	keepers := func(child *v1beta1.ClusterRollout, uid types.UID) ([]*v1beta1.ClusterRollout, error) {
		of, _, err := wanted(child, list)
		if err != nil {
			return nil, err
		}
		var out []*v1beta1.ClusterRollout
		for _, sc := range of {
			has, err := holder(f.ctx, f.APIReader, sc)
			if err != nil {
				return nil, err
			}
			if has == nil || has.Status.Parent == nil || has.Status.Parent.UID == uid || slices.ContainsFunc(out, func(p *v1beta1.ClusterRollout) bool { return p.UID == has.Status.Parent.UID }) {
				continue
			}
			parent, err := parentOf(f.ctx, f.APIReader, has)
			if err != nil {
				return nil, err
			}
			if parent != nil {
				out = append(out, parent)
			}
		}
		return out, nil
	}
	seen := map[types.UID]bool{}
	var waits func(parent *v1beta1.ClusterRollout) (bool, error)
	waits = func(parent *v1beta1.ClusterRollout) (bool, error) {
		if parent.UID == mine {
			return true, nil
		}
		if seen[parent.UID] {
			return false, nil
		}
		seen[parent.UID] = true
		for i := range parent.Status.Children {
			child, err := f.childOf(f.ctx, parent, &parent.Status.Children[i])
			if err != nil {
				return false, err
			}
			if child == nil || isParent(child) || child.Over() || child.Status.StartTime != nil {
				continue
			}
			next, err := keepers(child, parent.UID)
			if err != nil {
				return false, err
			}
			for _, p := range next {
				if back, err := waits(p); back || err != nil {
					return back, err
				}
			}
		}
		return false, nil
	}
	first, err := keepers(f.ro, mine)
	if err != nil {
		return "", err
	}
	for _, p := range first {
		if back, err := waits(p); err != nil {
			return "", err
		} else if back {
			return fmt.Sprintf("ClusterRollouts %s and %s each keep clusters that the other waits for, so neither would ever be over: list what each rolls out in targetBlueprints, and one waits for the other before it starts",
				f.ro.Status.Parent.Name, p.Name), nil
		}
	}
	return "", nil
}

// undoChildren undoes what the steps of a parent started, the last first, and each once those after it are done.
func (f *fleet) undoChildren(step string, timeout time.Duration) (outcome, error) {
	var unsuccessful []string
	undone := 0
	for i := range slices.Backward(f.ro.Status.Children) {
		c := &f.ro.Status.Children[i]
		child, err := f.childOf(f.ctx, f.ro, c)
		if err != nil {
			return outcome{}, err
		}
		if child == nil && c.UID == "" {
			continue
		}
		if child == nil && c.Phase == v1beta1.RolloutRolledBack {
			continue
		}
		if child == nil {
			unsuccessful = append(unsuccessful, stepOf(f.ro, c)+": "+wasDeleted)
			continue
		}
		read := child.DeepCopy()
		got, err := f.undoChild(step, child, timeout)
		if werr := f.record(f.ctx, read, child); err == nil {
			err = werr
		}
		noted(c, child)
		switch {
		case err != nil:
			return outcome{}, err
		case got.Waiting:
			return outcome{Waiting: true, Message: stepOf(f.ro, c) + ": " + got.Message}, nil
		case got.Failed:
			unsuccessful = append(unsuccessful, stepOf(f.ro, c)+": "+got.Message)
		case child.Status.Undo != nil:
			undone++
		}
	}
	message := fmt.Sprintf("%d undone", undone)
	if len(unsuccessful) > 0 {
		return failed("%s; %s", strings.Join(unsuccessful, "; "), message), nil
	}
	return outcome{Message: message}, nil
}

// undoChild puts back what child moved, whether child is over or not.
func (f *fleet) undoChild(step string, child *v1beta1.ClusterRollout, timeout time.Duration) (outcome, error) {
	s := &child.Status
	end := func(phase v1beta1.ClusterRolloutPhase, got outcome) outcome {
		if s.Undo != nil {
			s.Undo.CompletionTime = ptr.To(metav1.Now())
		}
		if s.Phase == v1beta1.RolloutRollingBack || !child.Over() {
			finish(child, phase, got.Message)
		}
		return got
	}
	on := &fleet{Reconciler: f.Reconciler, ctx: f.ctx, ro: child}
	live, err := on.live()
	if err != nil {
		return outcome{}, err
	}
	switch {
	case s.Undo == nil:
		moved := slices.ContainsFunc(s.Clusters, func(c v1beta1.ClusterRolloutCluster) bool { return on.moved(&c, live[c.Name]) && !c.PutBack })
		if !moved {
			if child.Over() {
				return outcome{}, nil
			}
			return end(v1beta1.RolloutFailed, outcome{Message: "it had moved nothing when " + f.ro.Name + " was undone"}), nil
		}
		// On record before anything moves, so that child's own look keeps out of it.
		read := child.DeepCopy()
		s.Undo, s.CompletionTime = &v1beta1.ClusterRolloutUndo{Step: step, StartTime: metav1.Now()}, nil
		say(child, v1beta1.RolloutRollingBack, "step "+step+" of "+f.ro.Name+" undoes it")
		if err := f.Status().Patch(f.ctx, child, client.MergeFrom(read)); err != nil {
			return outcome{}, err
		}
	case s.Undo.CompletionTime != nil:
		return outcome{Failed: s.Phase != v1beta1.RolloutRolledBack, Message: s.Message}, nil
	case child.Over():
		// Somebody ended it as it was being undone.
		return end(s.Phase, outcome{Failed: true, Message: s.Message}), nil
	}
	if err := on.reclaim(f.ro, live); err != nil {
		return retried(err)
	}
	names := []string{}
	for i := range s.Clusters {
		c := &s.Clusters[i]
		sc := live[c.Name]
		// One that child put back itself may be a later child's since.
		if on.moved(c, sc) && (!c.PutBack || left(c, sc) || on.mine(sc)) {
			names = append(names, c.Name)
		}
	}
	got, err := on.Undo(step, names, timeout)
	switch {
	case err != nil:
		return outcome{}, err
	case got.Waiting:
		say(child, v1beta1.RolloutRollingBack, got.Message)
	case got.Failed:
		return end(v1beta1.RolloutFailed, got.Outcome), nil
	default:
		return end(v1beta1.RolloutRolledBack, got.Outcome), nil
	}
	return got.Outcome, nil
}

// reclaim takes back the clusters that a later child of parent took from f's rollout, and has left as they were then.
func (f *fleet) reclaim(parent *v1beta1.ClusterRollout, live map[string]*v1beta1.SpokeCluster) error {
	for i := range f.ro.Status.Clusters {
		c := &f.ro.Status.Clusters[i]
		sc := live[c.Name]
		if c.MovedAt == nil || c.PutBack || left(c, sc) || f.mine(sc) || sc.Status.Rollout == nil || sc.Assigned() != c.To ||
			!slices.ContainsFunc(parent.Status.Children, func(o v1beta1.ClusterRolloutChild) bool { return o.UID == sc.Status.Rollout.UID }) {
			continue
		}
		if err := f.mark(sc, &v1beta1.SpokeClusterRollout{Name: f.ro.Name, UID: f.ro.UID, Step: c.Step, From: c.From, To: c.To, MovedAt: c.MovedAt.DeepCopy(),
			BreakRequirements: f.ro.Spec.BreakRequirements}); err != nil {
			return err
		}
	}
	return nil
}

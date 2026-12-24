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
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutsteps"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// A rollout with no targetBlueprint is a parent: each of its start-cluster-rollout steps starts another, its child.
func isParent(ro *v1beta1.ClusterRollout) bool { return ro.Spec.TargetBlueprint == nil }

// plan settles what the steps of ro start, or says what ro waits for.
func (r *Reconciler) plan(ctx context.Context, ro *v1beta1.ClusterRollout, steps []wfv1alpha1.WorkflowStep) (children []v1beta1.ClusterRolloutChild, waits string, err error) {
	starts, _ := rolloutsteps.Starts(steps)
	for _, s := range starts {
		revision, waits, err := r.revision(ctx, ro.Namespace, &v1beta1.ClusterRolloutTarget{Name: s.Blueprint, Revision: s.Revision})
		if err != nil || waits != "" {
			return nil, waits, err
		}
		if s.Strategy != "" {
			if _, waits, err := r.strategy(ctx, ro.Namespace, s.Strategy); err != nil || waits != "" {
				return nil, waits, err
			}
		}
		children = append(children, v1beta1.ClusterRolloutChild{Step: s.Step, Name: rolloutsteps.ChildName(ro.Name, ro.UID, s.Step), Blueprint: s.Blueprint, Revision: revision, Strategy: s.Strategy})
	}
	// A parent keeps the clusters of its children until it is over. Were two at work on the same blueprints, each could have
	// what the other waits for.
	var all v1beta1.ClusterRolloutList
	if err := r.APIReader.List(ctx, &all, client.InNamespace(ro.Namespace)); err != nil {
		return nil, "", err
	}
	var others []string
	for i := range all.Items {
		o := &all.Items[i]
		if o.UID == ro.UID || !isParent(o) || o.Status.StartTime == nil || o.Over() || o.DeletionTimestamp != nil {
			continue
		}
		theirs, _ := rolloutsteps.Starts(o.Status.Steps)
		for _, s := range starts {
			if slices.ContainsFunc(theirs, func(t rolloutsteps.Start) bool { return rolloutsteps.Overlap(s, t) }) {
				others = append(others, o.Name+" rolls out "+s.Blueprint)
				break
			}
		}
	}
	if len(others) > 0 {
		return nil, "waiting for other rollouts to be over: " + strings.Join(others, "; "), nil
	}
	return children, "", nil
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

// concludeFamily gives a parent the phase that its steps, once done, and its children come to.
func concludeFamily(ro *v1beta1.ClusterRollout, all family) {
	why := failure(ro.Status.Workflow)
	var done, not []string
	for _, c := range ro.Status.Children {
		if c.Phase == v1beta1.RolloutSucceeded {
			done = append(done, c.Step)
			continue
		}
		is := string(c.Phase)
		if is == "" {
			is = "not started"
		}
		not = append(not, c.Step+" ("+is+")")
	}
	message := "rolled out: " + strings.Join(done, ", ")
	if len(done) == 0 {
		message = "nothing rolled out"
	}
	if len(not) > 0 {
		message += "; not: " + strings.Join(not, ", ")
	}
	if why != "" {
		message = why + "; " + message
	}
	switch {
	case all.back > 0 && all.forward == 0:
		finish(ro, v1beta1.RolloutRolledBack, message+"; "+clusters(all.back)+" put back")
	case ended(ro.Status.Workflow.Phase) && why == "" && all.back == 0:
		finish(ro, v1beta1.RolloutSucceeded, message)
	default:
		finish(ro, v1beta1.RolloutFailed, message)
	}
}

// adopted says that ro was started by another, once that is so. It is refused where the one it names knows nothing of it.
func (r *Reconciler) adopted(ctx context.Context, ro *v1beta1.ClusterRollout) (refused string, err error) {
	by := rolloutsteps.ParentOf(ro)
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
	if !isParent(f.ro) {
		return nil, failed("only a rollout with no targetBlueprint starts others, and this one moves clusters itself"), nil
	}
	i := slices.IndexFunc(f.ro.Status.Children, func(c v1beta1.ClusterRolloutChild) bool { return c.Step == step })
	if i < 0 {
		return nil, failed("only a %s step starts a rollout here: this one was not foreseen when ClusterRollout %s started", v1beta1.StartClusterRolloutStepType, f.ro.Name), nil
	}
	c := &f.ro.Status.Children[i]
	if what.Blueprint != c.Blueprint || (what.Revision != "" && what.Revision != c.Revision) || what.Strategy != c.Strategy {
		return nil, failed("the step asks for something else than what was settled when ClusterRollout %s started: %s", f.ro.Name, c.Revision), nil
	}
	want := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: f.ro.Namespace, Name: c.Name,
		OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(f.ro, v1beta1.SchemeGroupVersion.WithKind("ClusterRollout"))}},
		Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: c.Blueprint, Revision: c.Revision}, Invoker: f.ro.Spec.Invoker.DeepCopy(),
			BreakRequirements: f.ro.Spec.BreakRequirements || what.BreakRequirements}}
	if c.Strategy != "" {
		want.Spec.StrategyRef = &v1beta1.ClusterRolloutStrategyReference{Name: c.Strategy}
	}
	if len(what.MatchLabels) > 0 {
		want.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: what.MatchLabels}
	}
	child := &v1beta1.ClusterRollout{}
	switch err := f.APIReader.Get(f.ctx, client.ObjectKeyFromObject(want), child); {
	case kerrors.IsNotFound(err) && c.UID != "":
		return nil, failed("ClusterRollout %s was deleted", c.Name), nil
	case kerrors.IsNotFound(err):
		child = want.DeepCopy()
		if err := f.Create(f.ctx, child); err != nil {
			return nil, outcome{}, err
		}
	case err != nil:
		return nil, outcome{}, err
	}
	is := child.Spec.DeepCopy()
	is.Paused = false
	if !metav1.IsControlledBy(child, f.ro) || (c.UID != "" && c.UID != child.UID) || !equality.Semantic.DeepEqual(is, &want.Spec) {
		return nil, failed("there is a ClusterRollout %s that this one did not start", c.Name), nil
	}
	noted(c, child)
	return child.DeepCopy(), outcome{Message: "ClusterRollout " + c.Name + " started"}, nil
}

// undoChildren undoes what the steps of a parent started, the last first, and each once those after it are done.
func (f *fleet) undoChildren(step string, timeout time.Duration) (outcome, error) {
	var unsuccessful []string
	undone := 0
	for i := range slices.Backward(f.ro.Status.Children) {
		c := &f.ro.Status.Children[i]
		if c.UID == "" {
			continue
		}
		child, err := f.childOf(f.ctx, f.ro, c)
		if err != nil {
			return outcome{}, err
		}
		if child == nil && c.Phase == v1beta1.RolloutRolledBack {
			continue
		}
		if child == nil {
			unsuccessful = append(unsuccessful, c.Step+": "+wasDeleted)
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
			return outcome{Waiting: true, Message: c.Step + ": " + got.Message}, nil
		case got.Failed:
			unsuccessful = append(unsuccessful, c.Step+": "+got.Message)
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

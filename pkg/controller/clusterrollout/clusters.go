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
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutqueue"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// fleet is what ro's steps move clusters with. KubeVela moves them itself, since no Role can allow one field of the clusters
// a selector picks: it moves only those ro has, and those ro's invoker may update or operate.
type fleet struct {
	*Reconciler
	// ctx is KubeVela's own.
	ctx context.Context
	ro  *v1beta1.ClusterRollout
	// mu keeps two steps of a group from picking the same cluster.
	mu sync.Mutex
	// all are the clusters of the namespace as last read.
	all clusterrequires.Fleet
	// revisions are the blueprint revisions read so far.
	revisions map[string]*v1beta1.ClusterBlueprintRevision
	// awaits are the clusters, by name, that their pool has still to make a new one for.
	awaits map[string]bool
}

var _ oamprovidertypes.ClusterRollout = &fleet{}

type (
	outcome  = oamprovidertypes.Outcome
	answered = oamprovidertypes.RolloutClusters
)

func failed(format string, args ...any) outcome {
	return outcome{Failed: true, Message: fmt.Sprintf(format, args...)}
}

// claim has ro take every cluster it is for, to go to revision, or none of them. It says why it has to wait, or why it never
// can.
func (f *fleet) claim(revision string) (waits, refused string, err error) {
	if f.all, err = clusterrequires.Load(f.ctx, f.APIReader, f.ro.Namespace); err != nil {
		return "", "", err
	}
	list := f.all.Clusters
	slices.SortFunc(list, func(x, y v1beta1.SpokeCluster) int { return strings.Compare(x.Name, y.Name) })
	of, pinned, err := rolloutqueue.Wanted(f.ro, list)
	if err != nil {
		return "", err.Error(), nil //nolint:nilerr // it is the rollout's to fix
	}
	var to []*v1beta1.SpokeCluster
	var busy, holders, not, broken []string
	there := 0
	for _, sc := range of {
		// One that is there already counts too: the rollout it is in may yet put it back.
		other, err := f.busy(sc)
		if err != nil {
			return "", "", err
		}
		if other != "" {
			busy = append(busy, sc.Name+" is in "+other)
			if !slices.Contains(holders, other) {
				holders = append(holders, other)
			}
			continue
		}
		if sc.Assigned() == revision {
			there++
			continue
		}
		may, err := f.may(sc)
		if err != nil {
			return "", "", err
		}
		if !may {
			not = append(not, sc.Name)
		}
		who, err := f.breaks(sc, revision)
		if err != nil {
			return "", "", err
		}
		if who != "" {
			broken = append(broken, sc.Name+", as "+who)
		}
		to = append(to, sc)
	}
	var others v1beta1.ClusterRolloutList
	if err := f.APIReader.List(f.ctx, &others, client.InNamespace(f.ro.Namespace)); err != nil {
		return "", "", err
	}
	ahead := rolloutqueue.Ahead(f.ro, others.Items, list)
	switch {
	case len(not) > 0:
		return "", fmt.Sprintf("%s may neither update nor operate %s", f.ro.Spec.Invoker.User, strings.Join(not, ", ")), nil
	case len(broken) > 0:
		return "", clusterrequires.RolloutBreaks(revision, broken), nil
	case len(busy) > 0 || len(ahead) > 0:
		if refused, err := f.stuck(list); err != nil || refused != "" {
			return "", refused, err
		}
		return waitsFor(f.ro, holders, busy, ahead), "", nil
	}
	f.ro.Status.Clusters = nil
	had := make([]*v1beta1.SpokeClusterRollout, len(to))
	for i, sc := range to {
		had[i] = sc.Status.Rollout
		next := &v1beta1.SpokeClusterRollout{Name: f.ro.Name, UID: f.ro.UID, To: revision, From: sc.Assigned(), BreakRequirements: f.ro.Spec.BreakRequirements}
		if next.From == "" {
			next.From = sc.Status.DispatchedRevision
		}
		err := f.mark(sc, next)
		if err == nil {
			f.ro.Status.Clusters = append(f.ro.Status.Clusters, v1beta1.ClusterRolloutCluster{Name: sc.Name, UID: sc.UID, From: next.From, To: next.To, Status: v1beta1.RolloutClusterWaiting})
			continue
		}
		for j, taken := range to[:i] {
			// It may be one that another child of the same rollout moved, and has to be able to put back.
			if err := client.IgnoreNotFound(f.mark(taken, had[j])); err != nil {
				return "", "", err
			}
		}
		f.ro.Status.Clusters = nil
		if kerrors.IsConflict(err) || kerrors.IsNotFound(err) {
			return sc.Name + " changed while the rollout was starting", "", nil
		}
		return "", "", err
	}
	f.ro.Status.Message = fmt.Sprintf("%s to update to %s", clusters(len(to)), revision)
	if there > 0 {
		f.ro.Status.Message += fmt.Sprintf("; %d already up to date", there)
	}
	if pinned > 0 {
		f.ro.Status.Message += fmt.Sprintf("; %d skipped (pinned to a version)", pinned)
	}
	return "", "", nil
}

// waitsFor records that ro waits for running, each of which says why, and then for those ahead of it.
func waitsFor(ro *v1beta1.ClusterRollout, running, why []string, ahead []*v1beta1.ClusterRollout) string {
	ro.Status.WaitsFor = running
	for _, o := range ahead {
		if !slices.Contains(ro.Status.WaitsFor, o.Name) {
			ro.Status.WaitsFor = append(ro.Status.WaitsFor, o.Name)
			why = append(why, o.Name+" is ahead in the queue")
		}
	}
	return "waiting for other rollouts to finish: " + strings.Join(why, "; ")
}

func clusters(n int) string {
	if n == 1 {
		return "1 cluster"
	}
	return fmt.Sprintf("%d clusters", n)
}

func (f *fleet) mine(sc *v1beta1.SpokeCluster) bool {
	return sc.Status.Rollout != nil && sc.Status.Rollout.UID == f.ro.UID
}

// may reports whether ro's invoker may update sc, or operate the cluster.
func (f *fleet) may(sc *v1beta1.SpokeCluster) (bool, error) {
	who := authenticationv1.UserInfo{Username: f.ro.Spec.Invoker.User, Groups: f.ro.Spec.Invoker.Groups}
	for _, attrs := range []authorizationv1.ResourceAttributes{
		{Verb: "update", Group: v1beta1.Group, Version: v1beta1.Version, Resource: v1beta1.SpokeClusterGVR.Resource, Namespace: sc.Namespace, Name: sc.Name},
		{Verb: access.VerbOperate, Group: roles.GroupCluster, Resource: "virtualclusters", Namespace: sc.Namespace, Name: sc.Name},
	} {
		if may, err := auth.UserCan(f.ctx, f.Client, who, attrs); err != nil || may {
			return may, err
		}
	}
	return false, nil
}

// busy is the other rollout sc is in, or "". One that is over leaves it to those that the same rollout started after it.
func (f *fleet) busy(sc *v1beta1.SpokeCluster) (string, error) {
	if f.mine(sc) {
		return "", nil
	}
	in, err := holder(f.ctx, f.APIReader, sc)
	if err != nil || in == nil {
		return "", err
	}
	if a, b := in.Status.Parent, f.ro.Status.Parent; in.Over() && a != nil && b != nil && a.UID == b.UID {
		return "", nil
	}
	return in.Name, nil
}

// InRollout reports whether a rollout has sc, and does not have its pool replace it. One that is over, or gone, no longer does, unless the one that started it goes on
// and may yet undo it.
func InRollout(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) (bool, error) {
	ro, err := holder(ctx, cli, sc)
	return ro != nil, err
}

// holder is the rollout that has sc, or nil.
func holder(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) (*v1beta1.ClusterRollout, error) {
	if sc == nil {
		return nil, nil
	}
	return rolloutqueue.Holder(sc, reads(ctx, cli, sc.Namespace))
}

// reads finds the rollouts of namespace.
func reads(ctx context.Context, cli client.Reader, namespace string) rolloutqueue.Find {
	return func(name string) (*v1beta1.ClusterRollout, error) {
		ro := &v1beta1.ClusterRollout{}
		if err := cli.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, ro); err != nil {
			return nil, client.IgnoreNotFound(err)
		}
		return ro, nil
	}
}

// mark writes sc's place in a rollout, and nothing else of its status. It is refused where sc has changed since it was read,
// so two rollouts cannot both have it.
func (f *fleet) mark(sc *v1beta1.SpokeCluster, rollout *v1beta1.SpokeClusterRollout) error {
	was := sc.DeepCopy()
	sc.Status.Rollout = rollout
	return clusterrequires.PatchStatus(f.ctx, f.Client, sc, was, true)
}

// move assigns revision to sc for step, and says when.
func (f *fleet) move(sc *v1beta1.SpokeCluster, step, revision string, back bool) error {
	was, now := sc.DeepCopy(), metav1.Now()
	sc.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: sc.Spec.BlueprintRef.Name, Revision: revision}
	sc.Status.Rollout.Step, sc.Status.Rollout.MovedAt, sc.Status.Rollout.PutBack = step, &now, back
	return clusterrequires.PatchStatus(f.ctx, f.Client, sc, was, true)
}

// live reads the clusters of the namespace, by name. By the name of one of ro that was replaced is the one that stands for it.
func (f *fleet) live() (map[string]*v1beta1.SpokeCluster, error) {
	all, err := clusterrequires.Load(f.ctx, f.APIReader, f.ro.Namespace)
	if err != nil {
		return nil, err
	}
	f.all = all
	out := make(map[string]*v1beta1.SpokeCluster, len(all.Clusters))
	for i := range all.Clusters {
		out[all.Clusters[i].Name] = &all.Clusters[i]
	}
	return out, f.standIns(out)
}

// picked are the clusters step has: those it picked first, or else those pick finds that no other step has. One that step
// moved before KubeVela stopped, and could not record, comes first.
func (f *fleet) picked(step string, pick oamprovidertypes.RolloutPick, live map[string]*v1beta1.SpokeCluster) []*v1beta1.ClusterRolloutCluster {
	var has, moved, free []*v1beta1.ClusterRolloutCluster
	for i := range f.ro.Status.Clusters {
		c := &f.ro.Status.Clusters[i]
		sc := live[c.Name]
		switch {
		case c.Step == step:
			has = append(has, c)
		case c.Step != "" || sc == nil || sc.UID != uidOf(c):
		case f.mine(sc) && sc.Status.Rollout.Step == step:
			moved = append(moved, c)
		case f.mine(sc) && sc.Status.Rollout.Step != "":
		case labels.SelectorFromSet(pick.MatchLabels).Matches(labels.Set(sc.Labels)):
			free = append(free, c)
		}
	}
	if len(has) > 0 {
		return has
	}
	if pick.MaxClusters > 0 {
		free = free[:min(len(free), max(pick.MaxClusters-len(moved), 0))]
	}
	has = slices.Concat(moved, free)
	for _, c := range has {
		c.Step = step
	}
	return has
}

// Current implements oamprovidertypes.ClusterRollout.
func (f *fleet) Current() *v1beta1.ClusterRollout {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ro.DeepCopy()
}

// result is got, with how the clusters in of stand.
func result(got outcome, of []*v1beta1.ClusterRolloutCluster) answered {
	out := answered{Outcome: got}
	for _, c := range of {
		out.Clusters = append(out.Clusters, *c.DeepCopy())
	}
	return out
}

// named are the clusters of ro by these names, or every one it moved where names is nil.
func (f *fleet) named(names []string, live map[string]*v1beta1.SpokeCluster) ([]*v1beta1.ClusterRolloutCluster, error) {
	var out []*v1beta1.ClusterRolloutCluster
	unknown := slices.Clone(names)
	for i := range f.ro.Status.Clusters {
		c := &f.ro.Status.Clusters[i]
		if names == nil && !f.moved(c, live[c.Name]) || names != nil && !slices.Contains(names, c.Name) {
			continue
		}
		out = append(out, c)
		unknown = slices.DeleteFunc(unknown, func(name string) bool { return name == c.Name })
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("not in this rollout: %s", strings.Join(unknown, ", "))
	}
	return out, nil
}

// moved reports whether ro moved c, going by the cluster too, since KubeVela may have stopped before it recorded the move.
func (f *fleet) moved(c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) bool {
	return c.MovedAt != nil || !left(c, sc) && f.mine(sc) && sc.Status.Rollout.MovedAt != nil
}

// left reports whether c is no longer there. One that joined again is another cluster.
func left(c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) bool {
	return sc == nil || sc.UID != uidOf(c) || sc.DeletionTimestamp != nil
}

type stands int

const (
	// isOut is a cluster that is not to be moved, for a reason w has.
	isOut stands = iota
	toMove
	isMoved
	// isAwaited is a cluster that a new one is still to be made for.
	isAwaited
)

// stand is whether c is still to be moved.
func (f *fleet) stand(w *wave, c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) stands {
	if f.awaits[c.Name] {
		return isAwaited
	}
	if left(c, sc) {
		w.pass(c, "detached meanwhile")
		return isOut
	}
	in, ref := sc.Status.Rollout, sc.Spec.BlueprintRef
	follows := ref != nil && ref.Name == f.ro.Spec.TargetBlueprint.Name && ref.Revision == ""
	switch {
	case in == nil:
		w.bad(c, "status.rollout was removed")
	case !f.mine(sc):
		w.bad(c, "another rollout took it")
	case in.PutBack:
		w.left = append(w.left, c.Name)
	case in.MovedAt == nil && !follows:
		w.pass(c, "no longer follows "+f.ro.Spec.TargetBlueprint.Name+", or is now pinned")
	case !follows || !slices.Contains([]string{in.From, in.To, ""}, sc.Assigned()):
		w.bad(c, "its blueprint was changed during the rollout")
	case in.MovedAt == nil || sc.Assigned() != in.To:
		return toMove
	default:
		return isMoved
	}
	return isOut
}

// send moves c for step, if ro's invoker may, nobody requires it where it is, and what it requires itself is there.
func (f *fleet) send(w *wave, c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster, step string) (bool, error) {
	may, err := f.may(sc)
	if err != nil {
		return false, err
	}
	if !may {
		w.bad(c, f.ro.Spec.Invoker.User+" may neither update nor operate this cluster")
		return false, nil
	}
	who, err := f.breaks(sc, c.To)
	if err != nil {
		return false, err
	}
	if who != "" {
		w.bad(c, "its current version is still required: "+who)
		return false, nil
	}
	misfit, err := clusterplane.MisfitAt(f.ctx, f.APIReader, sc, c.To)
	if err != nil {
		return false, err
	}
	if misfit != "" {
		w.pass(c, misfit)
		return false, nil
	}
	old, err := clusterplane.TooOldFor(f.ctx, f.APIReader, sc, c.To)
	if err != nil {
		return false, err
	}
	if old != "" {
		w.bad(c, old)
		return false, nil
	}
	why, values, err := f.unmet(sc, c.To)
	if err != nil {
		return false, err
	}
	if why != "" {
		w.hold(c, why)
		return false, nil
	}
	needs, pool, err := f.needsNew(sc, c.To, values)
	if err != nil {
		return false, err
	}
	if needs != "" {
		if pool == "" {
			w.pass(c, needs)
			return false, nil
		}
		if err := f.replace(c, sc, step, false); err != nil {
			return false, err
		}
		c.Step, c.HealthySince, c.HeldSince = step, nil, nil
		return true, nil
	}
	if ok, err := f.beforeUpdate(w, c, sc); err != nil || !ok {
		return false, err
	}
	if ok, err := f.mayUpgrade(w, c, sc); err != nil || !ok {
		return false, err
	}
	if err := f.updating(sc); err != nil {
		return false, err
	}
	if err := f.move(sc, step, c.To, false); err != nil {
		return false, err
	}
	if err := f.updated(sc); err != nil {
		return false, err
	}
	c.Step, c.HealthySince, c.HeldSince = step, nil, nil
	w.note(c, sc, v1beta1.RolloutClusterMoving, "")
	return true, nil
}

// Select implements oamprovidertypes.ClusterRollout.
func (f *fleet) Select(step string, pick oamprovidertypes.RolloutPick) (answered, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	live, err := f.live()
	if err != nil {
		return answered{}, err
	}
	has := f.picked(step, pick, live)
	return result(outcome{Message: clusters(len(has)) + " selected"}, has), nil
}

// Move implements oamprovidertypes.ClusterRollout.
func (f *fleet) Move(step string, names []string, timeout time.Duration) (answered, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	live, err := f.live()
	if err != nil {
		return answered{}, err
	}
	of, err := f.named(append([]string{}, names...), live)
	if err != nil {
		return answered{Outcome: failed("%s", err)}, nil
	}
	w := &wave{RolloutGood: oamprovidertypes.RolloutGood{Timeout: timeout}}
	for _, c := range of {
		sc := live[c.Name]
		switch f.stand(w, c, sc) {
		case isOut:
		case isMoved, isAwaited:
			w.done = append(w.done, c.Name)
		case toMove:
			sent, err := f.send(w, c, sc, step)
			if err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
			if sent {
				w.done = append(w.done, c.Name)
			}
		}
		if len(w.unsuccessful) > 0 {
			break
		}
	}
	return result(w.outcome("updated to "+f.ro.Status.TargetRevision), of), nil
}

// Wait implements oamprovidertypes.ClusterRollout.
func (f *fleet) Wait(names []string, good oamprovidertypes.RolloutGood) (answered, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	live, err := f.live()
	if err != nil {
		return answered{}, err
	}
	of, err := f.named(names, live)
	if err != nil {
		return answered{Outcome: failed("%s", err)}, nil
	}
	w := &wave{RolloutGood: good}
	for _, c := range of {
		switch f.stand(w, c, live[c.Name]) {
		case isOut:
		case isMoved:
			if err := f.look(w, c, live[c.Name]); err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
		case isAwaited:
			w.await(c)
		case toMove:
			w.unsuccessful = append(w.unsuccessful, c.Name+": not updated")
		}
	}
	return result(w.outcome("on "+f.ro.Status.TargetRevision), of), nil
}

// Roll implements oamprovidertypes.ClusterRollout.
func (f *fleet) Roll(step string, pick oamprovidertypes.RolloutPick, batchSize int, good oamprovidertypes.RolloutGood) (answered, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	live, err := f.live()
	if err != nil {
		return answered{}, err
	}
	w := &wave{RolloutGood: good}
	of := f.picked(step, pick, live)
	var next []*v1beta1.ClusterRolloutCluster
	for _, c := range of {
		switch f.stand(w, c, live[c.Name]) {
		case isOut:
		case isMoved:
			if err := f.look(w, c, live[c.Name]); err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
		case isAwaited:
			w.await(c)
		case toMove:
			next = append(next, c)
		}
	}
	for i, c := range next {
		if len(w.unsuccessful) > 0 || (batchSize > 0 && len(w.waiting) >= batchSize) {
			w.queued = len(next) - i
			break
		}
		sent, err := f.send(w, c, live[c.Name], step)
		if err != nil {
			got, err := retried(err)
			return result(got, of), err
		}
		switch {
		case sent && f.awaits[c.Name]:
			w.await(c)
		case sent:
			if err := f.look(w, c, live[c.Name]); err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
		}
	}
	return result(w.outcome("on "+f.ro.Status.TargetRevision), of), nil
}

// Undo implements oamprovidertypes.ClusterRollout.
func (f *fleet) Undo(step string, names []string, timeout time.Duration) (answered, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if isParent(f.ro) {
		if names != nil {
			return answered{Outcome: failed("this rollout only starts other rollouts, so it can only undo whole rollouts")}, nil
		}
		got, err := f.undoChildren(step, timeout)
		return answered{Outcome: got}, err
	}
	live, err := f.live()
	if err != nil {
		return answered{}, err
	}
	of, err := f.named(names, live)
	if err != nil {
		return answered{Outcome: failed("%s", err)}, nil
	}
	of = slices.DeleteFunc(of, func(c *v1beta1.ClusterRolloutCluster) bool { return !f.moved(c, live[c.Name]) })
	w := &wave{RolloutGood: oamprovidertypes.RolloutGood{Timeout: timeout}, undo: true}
	for _, c := range of {
		sc := live[c.Name]
		if c.Replace && !c.PutBack {
			was, err := f.restore(c, sc)
			if err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
			if was != nil {
				sc = was
			}
		}
		if f.awaits[c.Name] {
			w.await(c)
			continue
		}
		if left(c, sc) {
			w.pass(c, "detached meanwhile")
			continue
		}
		if !f.mine(sc) {
			w.bad(c, "status.rollout was removed, so it was not rolled back")
			continue
		}
		in, ref := sc.Status.Rollout, sc.Spec.BlueprintRef
		if !in.PutBack {
			if in.From == "" {
				w.bad(c, "it had no earlier version to roll back to")
				continue
			}
			if ref == nil || ref.Name != f.ro.Spec.TargetBlueprint.Name || ref.Revision != "" || !slices.Contains([]string{in.From, in.To}, sc.Assigned()) {
				w.bad(c, "its blueprint was changed during the rollout, so it was not rolled back")
				continue
			}
			who, err := f.breaks(sc, in.From)
			if err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
			if who != "" {
				w.bad(c, "not rolled back: "+who)
				continue
			}
			needs, pool, err := f.needsNew(sc, in.From, clusterrequires.Values(sc.Status.Requirements))
			if err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
			if needs != "" {
				if pool == "" {
					w.bad(c, "not rolled back: "+needs)
					continue
				}
				if err := f.replace(c, sc, in.Step, true); err != nil {
					got, err := retried(err)
					return result(got, of), err
				}
				c.HealthySince = nil
				w.await(c)
				continue
			}
			if err := f.runner().Forget(f.ctx, sc); err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
			if err := f.move(sc, in.Step, in.From, true); err != nil {
				got, err := retried(err)
				return result(got, of), err
			}
			c.HealthySince = nil
		}
		if sc.Status.Connection != v1beta1.ConnectionStateConnected {
			w.note(c, sc, v1beta1.RolloutClusterMoving, "not connected, will update when it reconnects")
			w.left = append(w.left, c.Name)
			continue
		}
		w.look(c, sc, in.From)
	}
	return result(w.outcome("rolled back"), of), nil
}

// retried has a step look again where something else wrote the cluster meanwhile.
func retried(err error) (outcome, error) {
	if kerrors.IsConflict(err) || kerrors.IsNotFound(err) {
		return outcome{Waiting: true, Message: "a cluster changed, retrying"}, nil
	}
	return outcome{}, err
}

// unseen is how long past its timeout a cluster that KubeVela has not looked at is waited for.
const unseen = 5 * time.Minute

// wave is how the clusters of one step stand.
type wave struct {
	oamprovidertypes.RolloutGood
	undo                  bool
	done, left            []string
	waiting, unsuccessful []string
	// queued is how many are to be moved once there is room.
	queued int
}

// note writes how c stands into its record, with what sc says of its move.
func (w *wave) note(c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster, status v1beta1.ClusterRolloutClusterStatus, message string) {
	if in := sc.Status.Rollout; in != nil {
		c.From, c.MovedAt, c.PutBack = in.From, in.MovedAt, in.PutBack
	}
	c.Status, c.Message = status, message
}

func (w *wave) bad(c *v1beta1.ClusterRolloutCluster, why string) {
	c.Status, c.Message = v1beta1.RolloutClusterFailed, why
	w.unsuccessful = append(w.unsuccessful, c.Name+": "+why)
}

func (w *wave) pass(c *v1beta1.ClusterRolloutCluster, why string) {
	c.Status, c.Message = v1beta1.RolloutClusterPassedOver, why
	w.left = append(w.left, c.Name)
}

// look sees whether sc is healthy at revision, and whether it is out of time.
func (w *wave) look(c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster, revision string) {
	h, why := sc.Status.Health, ""
	switch {
	case sc.Spec.Mode == v1beta1.SpokeClusterModeProvision && !clusterplane.Made(sc):
		why = "being created"
		if h != nil && h.Message != "" {
			why += ": " + h.Message
		}
	case sc.Status.Connection != v1beta1.ConnectionStateConnected:
		why = "not connected"
	case sc.Status.DispatchedRevision != revision:
		why = "waiting to receive " + revision
		switch holds := holdsBack(sc, revision); {
		case holds != "":
			why += ": " + holds
		case h != nil && h.Status == v1beta1.SpokeDegraded && h.Message != "":
			why += ": " + h.Message
		}
	case h == nil || h.Status != v1beta1.SpokeHealthy:
		why = "not healthy"
		if h != nil && h.Message != "" {
			why += ": " + h.Message
		}
	default:
		if c.HealthySince == nil {
			c.HealthySince = ptr.To(metav1.Now())
		}
		if stays := time.Since(c.HealthySince.Time); stays < w.HealthyFor {
			why = fmt.Sprintf("healthy for %s of %s", stays.Round(time.Second), w.HealthyFor)
			w.note(c, sc, v1beta1.RolloutClusterMoving, why)
			w.waiting = append(w.waiting, sc.Name+": "+why)
			return
		}
		w.note(c, sc, v1beta1.RolloutClusterMoved, "")
		w.done = append(w.done, sc.Name)
		return
	}
	c.HealthySince = nil
	if at := sc.Status.Rollout.MovedAt; at != nil && time.Since(at.Time) > w.Timeout {
		if sc.Status.Connection == v1beta1.ConnectionStateConnected && h != nil && h.LastPulledAt != nil && !h.LastPulledAt.After(at.Add(w.Timeout)) && time.Since(at.Time) < w.Timeout+unseen {
			// KubeVela was away, so how the cluster is now is not known yet.
			why = "not checked since the timeout"
		} else {
			w.note(c, sc, v1beta1.RolloutClusterFailed, "")
			w.bad(c, fmt.Sprintf("timed out after %s: %s", w.Timeout, why))
			return
		}
	}
	w.note(c, sc, v1beta1.RolloutClusterMoving, why)
	w.waiting = append(w.waiting, sc.Name+": "+why)
}

func (w *wave) outcome(how string) outcome {
	message := fmt.Sprintf("%d %s", len(w.done), how)
	if len(w.left) > 0 {
		reason := "skipped"
		if w.undo {
			reason = "not connected, or detached"
		}
		message += fmt.Sprintf("; %s: %s", reason, strings.Join(w.left, ", "))
	}
	if w.queued > 0 {
		message += fmt.Sprintf("; %d not updated yet", w.queued)
	}
	// Undo goes on with the others before it says what it could not put back.
	if len(w.unsuccessful) > 0 && (!w.undo || len(w.waiting) == 0) {
		return failed("%s; %s", strings.Join(w.unsuccessful, "; "), message)
	}
	if len(w.waiting) > 0 {
		return outcome{Waiting: true, Message: message + "; " + strings.Join(w.waiting, "; ")}
	}
	return outcome{Message: message}
}

// lasting keeps an error that will not pass from being tried for ever.
type lasting struct{ *fleet }

func settle(got answered, err error) (answered, error) {
	if err == nil || opoperation.Passing(err) || errors.Is(err, context.Canceled) {
		return got, err
	}
	return answered{Outcome: failed("%s", err)}, nil
}

// moves has do move clusters, which a parent leaves to those it starts.
func (l lasting) moves(do func() (answered, error)) (answered, error) {
	if isParent(l.ro) {
		return answered{Outcome: failed("this rollout has no targetBlueprint, so it can't update clusters itself")}, nil
	}
	return settle(do())
}

// Select implements oamprovidertypes.ClusterRollout.
func (l lasting) Select(step string, pick oamprovidertypes.RolloutPick) (answered, error) {
	return l.moves(func() (answered, error) { return l.fleet.Select(step, pick) })
}

// Move implements oamprovidertypes.ClusterRollout.
func (l lasting) Move(step string, names []string, timeout time.Duration) (answered, error) {
	return l.moves(func() (answered, error) { return l.fleet.Move(step, names, timeout) })
}

// Wait implements oamprovidertypes.ClusterRollout.
func (l lasting) Wait(names []string, good oamprovidertypes.RolloutGood) (answered, error) {
	return l.moves(func() (answered, error) { return l.fleet.Wait(names, good) })
}

// Roll implements oamprovidertypes.ClusterRollout.
func (l lasting) Roll(step string, pick oamprovidertypes.RolloutPick, batchSize int, good oamprovidertypes.RolloutGood) (answered, error) {
	return l.moves(func() (answered, error) { return l.fleet.Roll(step, pick, batchSize, good) })
}

// Undo implements oamprovidertypes.ClusterRollout.
func (l lasting) Undo(step string, names []string, timeout time.Duration) (answered, error) {
	return settle(l.fleet.Undo(step, names, timeout))
}

// Start implements oamprovidertypes.ClusterRollout.
func (l lasting) Start(step string, what oamprovidertypes.RolloutStart) (*v1beta1.ClusterRollout, outcome, error) {
	ro, got, err := l.fleet.Start(step, what)
	settled, err := settle(answered{Outcome: got}, err)
	return ro, settled.Outcome, err
}

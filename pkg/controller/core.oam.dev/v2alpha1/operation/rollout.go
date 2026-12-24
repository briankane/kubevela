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

package operation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// blueprintRollout is what op's steps roll a blueprint out with. KubeVela moves the clusters itself, since no Role can allow
// one field of the clusters a selector picks: it moves only those op planned, and plans only what op's invoker may update.
type blueprintRollout struct {
	*Reconciler
	// ctx is KubeVela's own.
	ctx context.Context
	op  *v2alpha1.Operation
}

var _ oamprovidertypes.BlueprintRollout = &blueprintRollout{}

type outcome = oamprovidertypes.Outcome

func failed(format string, args ...any) outcome {
	return outcome{Failed: true, Message: fmt.Sprintf(format, args...)}
}

// refused is why op cannot roll anything out, or "".
func (b *blueprintRollout) refused() string {
	switch {
	case !utilfeature.DefaultFeatureGate.Enabled(features.EnableClusterInfrastructure):
		return "the feature gate " + string(features.EnableClusterInfrastructure) + " is off"
	case b.op.Status.Template.Namespace != oam.SystemDefinitionNamespace:
		// Anyone's template would otherwise move clusters with the access of whoever is talked into running it.
		return "only a template in " + oam.SystemDefinitionNamespace + " rolls out a blueprint"
	case b.op.Spec.Invoker == nil || b.op.Spec.Invoker.User == "":
		return "nobody is on record as having started the Operation, so there is nobody whose access to the clusters to go by"
	}
	return ""
}

// Plan implements oamprovidertypes.BlueprintRollout.
func (b *blueprintRollout) Plan(what oamprovidertypes.RolloutPlan) (oamprovidertypes.RolloutPlanned, outcome, error) {
	none := oamprovidertypes.RolloutPlanned{}
	if why := b.refused(); why != "" {
		return none, failed("%s", why), nil
	}
	revision, why, err := b.revision(what.Blueprint, what.Revision)
	if err != nil || why != "" {
		return none, failed("%s", why), err
	}
	var list v1beta1.SpokeClusterList
	if err := b.APIReader.List(b.ctx, &list, client.InNamespace(b.op.Namespace)); err != nil {
		return none, outcome{}, err
	}
	slices.SortFunc(list.Items, func(x, y v1beta1.SpokeCluster) int { return strings.Compare(x.Name, y.Name) })
	planned := oamprovidertypes.RolloutPlanned{Revision: revision}
	type place struct {
		cluster *v1beta1.SpokeCluster
		wave    string
	}
	var places []place
	// Nothing is taken unless every cluster picked may be.
	var not []string
	taken, there, pinned := map[string]bool{}, 0, 0
	for _, wave := range what.Waves {
		in := oamprovidertypes.RolloutPlannedWave{Name: wave.Name}
		for i := range list.Items {
			sc := &list.Items[i]
			ref := sc.Spec.BlueprintRef
			if taken[sc.Name] || sc.DeletionTimestamp != nil || ref == nil || ref.Name != what.Blueprint || !labels.SelectorFromSet(wave.MatchLabels).Matches(labels.Set(sc.Labels)) {
				continue
			}
			if ref.Revision != "" {
				taken[sc.Name] = true
				pinned++
				continue
			}
			if sc.Assigned() == revision && !b.mine(sc) {
				taken[sc.Name] = true
				// Another rollout may yet put it back.
				why, err := b.busy(sc)
				if err != nil {
					return none, outcome{}, err
				}
				if why != "" {
					not = append(not, sc.Name+": "+why)
				}
				there++
				continue
			}
			if wave.MaxClusters > 0 && len(in.Clusters) == wave.MaxClusters {
				break
			}
			taken[sc.Name] = true
			in.Clusters = append(in.Clusters, sc.Name)
			places = append(places, place{sc, wave.Name})
		}
		if len(in.Clusters) > 0 {
			planned.Waves = append(planned.Waves, in)
		}
	}
	for _, p := range places {
		why, err := b.unavailable(p.cluster)
		if err != nil {
			return none, outcome{}, err
		}
		if why != "" {
			not = append(not, p.cluster.Name+": "+why)
		}
	}
	if len(not) > 0 {
		return none, failed("%s", strings.Join(not, "; ")), nil
	}
	for i, p := range places {
		why, err := b.take(p.cluster, p.wave, revision)
		if err == nil && why == "" {
			continue
		}
		for _, q := range places[:i] {
			if err := b.release(q.cluster); err != nil {
				return none, outcome{}, err
			}
		}
		return none, failed("%s: %s", p.cluster.Name, why), err
	}
	message := fmt.Sprintf("%d clusters to move to %s, in %d waves", len(places), revision, len(planned.Waves))
	if there > 0 {
		message += fmt.Sprintf("; %d are on it", there)
	}
	if pinned > 0 {
		message += fmt.Sprintf("; %d passed over, since their blueprintRef names a revision", pinned)
	}
	return planned, outcome{Message: message}, nil
}

// revision is the published revision to roll out, or why there is none.
func (b *blueprintRollout) revision(blueprint, revision string) (string, string, error) {
	if revision == "" {
		bp := &v1beta1.ClusterBlueprint{}
		switch err := b.APIReader.Get(b.ctx, client.ObjectKey{Namespace: b.op.Namespace, Name: blueprint}, bp); {
		case kerrors.IsNotFound(err):
			return "", "there is no ClusterBlueprint " + blueprint + " in " + b.op.Namespace, nil
		case err != nil:
			return "", "", err
		case bp.Status.LatestRevision == "":
			return "", "ClusterBlueprint " + blueprint + " has no published revision", nil
		}
		return bp.Status.LatestRevision, "", nil
	}
	rev := &v1beta1.ClusterBlueprintRevision{}
	err := b.APIReader.Get(b.ctx, client.ObjectKey{Namespace: b.op.Namespace, Name: revision}, rev)
	gone := kerrors.IsNotFound(err)
	if err != nil && !gone {
		return "", "", err
	}
	if gone || revision != blueprint+"-v"+rev.Spec.Version {
		return "", "ClusterBlueprint " + blueprint + " has no revision " + revision, nil
	}
	return revision, "", nil
}

func (b *blueprintRollout) mine(sc *v1beta1.SpokeCluster) bool {
	return sc.Status.Rollout != nil && sc.Status.Rollout.OperationUID == b.op.UID
}

// unavailable is why op may not move sc, or "".
func (b *blueprintRollout) unavailable(sc *v1beta1.SpokeCluster) (string, error) {
	who := authenticationv1.UserInfo{Username: b.op.Spec.Invoker.User, Groups: b.op.Spec.Invoker.Groups}
	may, err := auth.UserCan(b.ctx, b.Client, who, authorizationv1.ResourceAttributes{
		Verb: "update", Group: v1beta1.Group, Version: v1beta1.Version, Resource: "spokeclusters", Namespace: sc.Namespace, Name: sc.Name})
	if err != nil {
		return "", err
	}
	if !may {
		return who.Username + " may not update it", nil
	}
	return b.busy(sc)
}

// busy is which other rollout sc is in, or "". One whose Operation is over, or gone, no longer counts.
func (b *blueprintRollout) busy(sc *v1beta1.SpokeCluster) (string, error) {
	in := sc.Status.Rollout
	if in == nil || b.mine(sc) {
		return "", nil
	}
	other := &v2alpha1.Operation{}
	err := b.APIReader.Get(b.ctx, client.ObjectKey{Namespace: sc.Namespace, Name: in.Operation}, other)
	gone := kerrors.IsNotFound(err)
	if err != nil && !gone {
		return "", err
	}
	if gone || other.UID != in.OperationUID || (other.IsTerminal() && other.Status.Request == nil) {
		return "", nil
	}
	return "it is in the rollout " + in.Operation, nil
}

// take marks sc as op's, to go from the revision it is on to another in wave. The write is refused where sc has changed
// since it was read, so two rollouts cannot both have it.
func (b *blueprintRollout) take(sc *v1beta1.SpokeCluster, wave, to string) (string, error) {
	next := &v1beta1.SpokeClusterRollout{Operation: b.op.Name, OperationUID: b.op.UID, Wave: wave, To: to, From: sc.Assigned()}
	switch was := sc.Status.Rollout; {
	case b.mine(sc) && !was.PutBack && was.To == to:
		// Planned again, after a restart: it may have been moved already.
		next.From, next.MovedAt = was.From, was.MovedAt
	case next.From == "":
		next.From = sc.Status.DispatchedRevision
	}
	err := b.mark(sc, next)
	if kerrors.IsConflict(err) || kerrors.IsNotFound(err) {
		return "it changed while the rollout was planned: start it again", nil
	}
	return "", err
}

func (b *blueprintRollout) release(sc *v1beta1.SpokeCluster) error {
	return client.IgnoreNotFound(b.mark(sc, nil))
}

// mark writes sc's place in a rollout, and nothing else of its status.
func (b *blueprintRollout) mark(sc *v1beta1.SpokeCluster, rollout *v1beta1.SpokeClusterRollout) error {
	was := sc.DeepCopy()
	sc.Status.Rollout = rollout
	return b.Client.Status().Patch(b.ctx, sc, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{}))
}

// move assigns revision to sc, and says when.
func (b *blueprintRollout) move(sc *v1beta1.SpokeCluster, revision string, back bool) error {
	was, now := sc.DeepCopy(), metav1.Now()
	sc.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: sc.Spec.BlueprintRef.Name, Revision: revision}
	sc.Status.Rollout.MovedAt, sc.Status.Rollout.PutBack = &now, back
	return b.Client.Status().Patch(b.ctx, sc, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{}))
}

// Roll implements oamprovidertypes.BlueprintRollout.
func (b *blueprintRollout) Roll(clusters []string, timeout time.Duration) (outcome, error) {
	if why := b.refused(); why != "" {
		return failed("%s", why), nil
	}
	w := &wave{timeout: timeout}
	for _, name := range clusters {
		sc := &v1beta1.SpokeCluster{}
		err := b.APIReader.Get(b.ctx, client.ObjectKey{Namespace: b.op.Namespace, Name: name}, sc)
		if client.IgnoreNotFound(err) != nil {
			return outcome{}, err
		}
		in, ref := sc.Status.Rollout, sc.Spec.BlueprintRef
		switch {
		case err != nil || sc.DeletionTimestamp != nil || (in == nil && sc.CreationTimestamp.After(b.op.CreationTimestamp.Time)):
			// Detached, or detached and joined again.
			w.left = append(w.left, name)
			continue
		case in == nil:
			w.bad(name, "its status.rollout was removed, so what it was on before is not known")
			continue
		case !b.mine(sc):
			w.bad(name, "it is not in this rollout")
			continue
		case ref == nil || ref.Revision != "" || !slices.Contains([]string{in.From, in.To, ""}, sc.Assigned()):
			w.bad(name, "somebody changed its blueprint meanwhile")
			continue
		}
		if sc.Assigned() != in.To || in.MovedAt == nil {
			why, err := b.unavailable(sc)
			if err != nil {
				return outcome{}, err
			}
			if why != "" {
				w.bad(name, why)
				continue
			}
			if err := b.move(sc, in.To, false); err != nil {
				return retried(err)
			}
		}
		w.look(sc, in.To)
	}
	return w.outcome("on the new revision"), nil
}

// Undo implements oamprovidertypes.BlueprintRollout.
func (b *blueprintRollout) Undo(timeout time.Duration) (outcome, error) {
	if why := b.refused(); why != "" {
		return failed("%s", why), nil
	}
	var list v1beta1.SpokeClusterList
	if err := b.APIReader.List(b.ctx, &list, client.InNamespace(b.op.Namespace)); err != nil {
		return outcome{}, err
	}
	w := &wave{timeout: timeout, undo: true}
	for i := range list.Items {
		sc := &list.Items[i]
		if !b.mine(sc) || sc.DeletionTimestamp != nil || sc.Status.Rollout.MovedAt == nil {
			continue
		}
		in, ref := sc.Status.Rollout, sc.Spec.BlueprintRef
		if !in.PutBack {
			if in.From == "" {
				w.bad(sc.Name, "it had been set up at no revision before, so it is left as it is")
				continue
			}
			if ref == nil || ref.Revision != "" || !slices.Contains([]string{in.From, in.To}, sc.Assigned()) {
				w.bad(sc.Name, "somebody changed its blueprint meanwhile, so it is left as it is")
				continue
			}
			if err := b.move(sc, in.From, true); err != nil {
				return retried(err)
			}
		}
		if sc.Status.Connection != v1beta1.ConnectionStateConnected {
			w.left = append(w.left, sc.Name)
			continue
		}
		w.look(sc, in.From)
	}
	return w.outcome("back on the revision they were on"), nil
}

// retried has a step look again where something else wrote the cluster meanwhile.
func retried(err error) (outcome, error) {
	if kerrors.IsConflict(err) || kerrors.IsNotFound(err) {
		return outcome{Waiting: true, Message: "a cluster changed meanwhile"}, nil
	}
	return outcome{}, err
}

// unseen is how long past its timeout a cluster that KubeVela has not looked at is waited for.
const unseen = 5 * time.Minute

// wave is how the clusters of one stand.
type wave struct {
	timeout               time.Duration
	undo                  bool
	done, left            []string
	waiting, unsuccessful []string
}

func (w *wave) bad(name, why string) { w.unsuccessful = append(w.unsuccessful, name+": "+why) }

// look sees whether sc is healthy at revision, and whether it is out of time.
func (w *wave) look(sc *v1beta1.SpokeCluster, revision string) {
	h, why := sc.Status.Health, ""
	switch {
	case sc.Status.Connection != v1beta1.ConnectionStateConnected:
		why = "it is not connected"
	case sc.Status.DispatchedRevision != revision:
		why = "it has not been sent " + revision + " yet"
		if h != nil && h.Status == v1beta1.SpokeDegraded && h.Message != "" {
			why += ": " + h.Message
		}
	case h == nil || h.Status != v1beta1.SpokeHealthy:
		why = "it is not healthy"
		if h != nil && h.Message != "" {
			why += ": " + h.Message
		}
	default:
		w.done = append(w.done, sc.Name)
		return
	}
	if at := sc.Status.Rollout.MovedAt; at != nil && time.Since(at.Time) > w.timeout {
		if sc.Status.Connection == v1beta1.ConnectionStateConnected && h != nil && h.LastPulledAt != nil && !h.LastPulledAt.After(at.Add(w.timeout)) && time.Since(at.Time) < w.timeout+unseen {
			// KubeVela was away, so how the cluster is now is not known yet.
			w.waiting = append(w.waiting, sc.Name+": it has not been looked at since its time ran out")
			return
		}
		w.bad(sc.Name, fmt.Sprintf("after %s %s", w.timeout, why))
		return
	}
	w.waiting = append(w.waiting, sc.Name+": "+why)
}

func (w *wave) outcome(how string) outcome {
	message := fmt.Sprintf("%d %s", len(w.done), how)
	if len(w.left) > 0 {
		reason := "detached meanwhile"
		if w.undo {
			reason = "not connected, and will catch up"
		}
		message += fmt.Sprintf("; %s: %s", reason, strings.Join(w.left, ", "))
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

// passingRollout keeps an error that will not pass from being tried for ever.
type passingRollout struct{ *blueprintRollout }

func settle(got outcome, err error) (outcome, error) {
	if err == nil || passing(err) || errors.Is(err, context.Canceled) {
		return got, err
	}
	return failed("%s", err), nil
}

// Plan implements oamprovidertypes.BlueprintRollout.
func (p passingRollout) Plan(what oamprovidertypes.RolloutPlan) (oamprovidertypes.RolloutPlanned, outcome, error) {
	planned, got, err := p.blueprintRollout.Plan(what)
	got, err = settle(got, err)
	return planned, got, err
}

// Roll implements oamprovidertypes.BlueprintRollout.
func (p passingRollout) Roll(clusters []string, timeout time.Duration) (outcome, error) {
	return settle(p.blueprintRollout.Roll(clusters, timeout))
}

// Undo implements oamprovidertypes.BlueprintRollout.
func (p passingRollout) Undo(timeout time.Duration) (outcome, error) {
	return settle(p.blueprintRollout.Undo(timeout))
}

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

package clusterblueprint

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const (
	// calm is how long a change that only bears on how a requirement is reported waits, for others to come with it.
	calm = 30 * time.Second
	// reasonBroken is the reason of the event that says whose requirements were broken on purpose.
	reasonBroken = "RequirementsBroken"
)

// requiresProblem says what is wrong with what a blueprint requires, whatever other blueprints there are.
func requiresProblem(name string, all []v1beta1.ClusterBlueprintRequirement) error {
	seen := map[string]bool{}
	for _, r := range all {
		switch {
		case seen[r.Name]:
			return fmt.Errorf("requirement %s is declared twice", r.Name)
		case r.Blueprint == name:
			return fmt.Errorf("requirement %s refers to its own blueprint", r.Name)
		}
		seen[r.Name] = true
		if _, err := semver.NewConstraint(r.Version); err != nil || strings.TrimSpace(r.Version) == "" {
			return fmt.Errorf("requirement %s: %q is not a range of semantic versions, such as ^1.2 or >=1.2.0 <2.0.0", r.Name, r.Version)
		}
	}
	return nil
}

// cycleProblem says through which blueprints the one called name would require itself. The others count as last published.
func (p published) cycleProblem(namespace, name string, requires []v1beta1.ClusterBlueprintRequirement) error {
	done := map[string]bool{}
	var visit func(requires []v1beta1.ClusterBlueprintRequirement, path []string) error
	visit = func(requires []v1beta1.ClusterBlueprintRequirement, path []string) error {
		for _, r := range requires {
			through := append(slices.Clone(path), r.Blueprint)
			if r.Blueprint == name {
				return fmt.Errorf("the blueprint requires itself: %s", strings.Join(through, " > "))
			}
			if done[r.Blueprint] {
				continue
			}
			done[r.Blueprint] = true
			// One that is not there yet requires nothing.
			if rev, err := p.blueprint(namespace, v1beta1.BlueprintReference{Name: r.Blueprint}); err == nil {
				if err := visit(rev.Spec.Blueprint.Requires, through); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return visit(requires, []string{name})
}

// reads are the planes of its requirements that the planes of a blueprint in namespace read.
func (p published) reads(namespace string, spec v1beta1.ClusterBlueprintSpec) (clusterrequires.Reads, error) {
	out := clusterrequires.Reads{}
	for _, plane := range spec.Planes {
		rev, err := p.plane(namespace, plane.Ref)
		if err != nil {
			return nil, err
		}
		_, forCluster, err := carried(rev.Spec.Plane.Components)
		if err != nil {
			return nil, err
		}
		paths, err := tenancy.Expressions([]any{forCluster, rev.Spec.Plane.Sources, triggerValues(rev.Spec.Plane)})
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			if !clusterrequires.Path(path) {
				continue
			}
			if err := out.Add(path, spec.Requires); err != nil {
				return nil, fmt.Errorf("plane %s reads $(%s): %w", plane.Name, path, err)
			}
		}
	}
	return out, nil
}

// Required are the requirements of a blueprint, as they stand for a cluster.
type Required struct {
	// Found says that the blueprint has such a revision.
	Found bool
	All   []v1beta1.SpokeClusterRequirement
	// Problem is what somebody has to put right first.
	Problem string
}

// RequiredBy works out what the revision that ref names, or the newest, requires for sc, which is not on it. paths are
// what is read of them.
func RequiredBy(ctx context.Context, cli client.Reader, fleet clusterrequires.Fleet, sc *v1beta1.SpokeCluster, ref v1beta1.BlueprintReference, paths []string) (Required, error) {
	pub, err := loadPublished(ctx, cli, client.InNamespace(sc.Namespace))
	if err != nil {
		return Required{}, err
	}
	rev, err := pub.blueprint(sc.Namespace, ref)
	if err != nil {
		return Required{Problem: err.Error()}, nil //nolint:nilerr // it is not there yet
	}
	reads := clusterrequires.Reads{}
	for _, path := range paths {
		if err := reads.Add(path, rev.Spec.Blueprint.Requires); err != nil {
			return Required{Found: true, Problem: fmt.Sprintf("$(%s): %s", path, err)}, nil
		}
	}
	if why, err := MissingShared(sc.Spec, rev); err != nil || why != "" {
		return Required{Found: true, Problem: why}, err
	}
	all, err := fleet.Resolve(sc, rev.Name, rev.Spec.Blueprint.Requires, reads)
	return Required{Found: true, All: all}, err
}

// uncached reads the hub past the cache.
func (r *Reconciler) uncached() client.Reader {
	if r.Reader != nil {
		return r.Reader
	}
	return r.Client
}

// requirements works out what sc requires on rev, and, until it runs on that, on the revision that it does run on. held says
// why it cannot be sent rev yet. What is met is written before sc is sent anything: from then on nobody takes it away, and
// whoever was about to is seen by looking once more.
func (r *Reconciler) requirements(ctx context.Context, sc *v1beta1.SpokeCluster, pub published, fleet clusterrequires.Fleet, rev *v1beta1.ClusterBlueprintRevision) (all []v1beta1.SpokeClusterRequirement, held string, err error) {
	at := sc.Status.DispatchedRevision
	if rev.Name != at {
		// A revision that is no longer published leaves what is recorded of it.
		all = slices.DeleteFunc(slices.Clone(sc.Status.Requirements), func(e v1beta1.SpokeClusterRequirement) bool { return e.Revision != at })
		if on := pub.blueprints[sc.Namespace+"/"+at]; on != nil {
			if all, err = r.resolve(sc, pub, fleet, on); err != nil {
				return nil, "", err
			}
		}
	}
	entries, err := r.resolve(sc, pub, fleet, rev)
	if err != nil {
		return nil, "", err
	}
	if rev.Name == at {
		return entries, "", nil
	}
	if held = clusterrequires.Unmet(entries); held != "" || len(entries) == 0 {
		return slices.Concat(all, entries), held, nil
	}
	was := sc.DeepCopy()
	sc.Status.Requirements = slices.Concat(all, entries)
	if err := clusterrequires.PatchStatus(ctx, r.Client, sc, was, true); err != nil {
		return nil, "", err
	}
	if fleet, err = clusterrequires.Load(ctx, r.uncached(), sc.Namespace); err != nil {
		return nil, "", err
	}
	if entries, err = r.resolve(sc, pub, fleet, rev); err != nil {
		return nil, "", err
	}
	return slices.Concat(all, entries), clusterrequires.Unmet(entries), nil
}

func (r *Reconciler) resolve(sc *v1beta1.SpokeCluster, pub published, fleet clusterrequires.Fleet, rev *v1beta1.ClusterBlueprintRevision) ([]v1beta1.SpokeClusterRequirement, error) {
	if len(rev.Spec.Blueprint.Requires) == 0 {
		return nil, nil
	}
	reads, err := pub.reads(sc.Namespace, rev.Spec.Blueprint)
	if err != nil {
		return nil, err
	}
	return fleet.Resolve(sc, rev.Name, rev.Spec.Blueprint.Requires, reads)
}

// inUse says why sc must not leave the revision that it is on for revision of blueprint, or be detached where blueprint is
// "": others require it. One who says so breaks what they require, which is told by an event.
func (r *Reconciler) inUse(sc *v1beta1.SpokeCluster, fleet clusterrequires.Fleet, blueprint, revision string) string {
	broken := fleet.Broken(sc, blueprint, revision)
	if len(broken) == 0 {
		return ""
	}
	who := clusterrequires.Says(broken)
	if in := sc.Status.Rollout; clusterrequires.MayBreak(sc) || (blueprint != "" && in != nil && in.BreakRequirements && in.To == revision) {
		if r.Recorder != nil {
			r.Recorder.Eventf(self(sc), corev1.EventTypeWarning, reasonBroken, "%s, which this cluster no longer meets", who)
		}
		return ""
	}
	return fmt.Sprintf("%s: the annotation %s: \"true\" on this SpokeCluster overrides this", who, v1beta1.AnnotationBreakRequirements)
}

// takesAway says which Applications on sc need a plane that it won't have on revision, or once it is detached where that is
// "". One who says so takes it away all the same, which is told by an event.
func (r *Reconciler) takesAway(ctx context.Context, sc *v1beta1.SpokeCluster, revision string) (string, error) {
	apps, err := planeneeds.TakenAway(ctx, r.uncached(), sc, revision)
	if err != nil || len(apps) == 0 {
		return "", err
	}
	who := strings.Join(apps, ", ")
	if in := sc.Status.Rollout; clusterrequires.MayBreak(sc) || (revision != "" && in != nil && in.BreakRequirements && in.To == revision) {
		if r.Recorder != nil {
			r.Recorder.Eventf(self(sc), corev1.EventTypeWarning, reasonBroken, "this cluster no longer has planes that are needed: %s", who)
		}
		return "", nil
	}
	return fmt.Sprintf("%s: the annotation %s: \"true\" on this SpokeCluster overrides this", who, v1beta1.AnnotationBreakRequirements), nil
}

// stays has next say why sc stays as it is.
func stays(sc *v1beta1.SpokeCluster, next *v1beta1.SpokeClusterStatus, status, why string) {
	now := metav1.Now()
	next.Health = &v1beta1.SpokeClusterHealth{Status: status, Message: why, LastPulledAt: &now}
	if h := sc.Status.Health; h != nil {
		next.Health.PlanesHealthy, next.Health.PlanesTotal = h.PlanesHealthy, h.PlanesTotal
	}
}

// consumers enqueues the clusters that require one that changed. Those that wait for it, or that read what changed, are
// looked at now. The rest only report how it is, which can wait for the next change.
func (r *Reconciler) consumers() handler.EventHandler {
	type queue = workqueue.TypedRateLimitingInterface[reconcile.Request]
	enqueue := func(ctx context.Context, q queue, now bool, all ...*v1beta1.SpokeCluster) {
		blueprints := map[string]bool{}
		for _, sc := range all {
			if ref := sc.Spec.BlueprintRef; ref != nil {
				blueprints[ref.Name] = true
			}
		}
		shared := clusterrequires.IsShared(all[0])
		if len(blueprints) == 0 && !shared {
			return
		}
		own, err := r.mine(ctx, all[0].Namespace)
		if err != nil {
			return
		}
		for i := range own {
			sc := &own[i]
			if shared {
				for _, ref := range sc.Spec.Shared {
					if ref.Name == all[0].Name && !(r.Shared && sc.Name == all[0].Name) {
						q.Add(reconcile.Request{NamespacedName: client.ObjectKeyFromObject(sc)})
						break
					}
				}
				continue
			}
			about, waits := false, false
			for _, e := range sc.Status.Requirements {
				if blueprints[e.Blueprint] {
					about, waits = true, waits || (!e.Met && e.Revision != sc.Status.DispatchedRevision)
				}
			}
			switch req := (reconcile.Request{NamespacedName: client.ObjectKeyFromObject(sc)}); {
			case !about || sc.Name == all[0].Name:
			case now || waits:
				q.Add(req)
			default:
				q.AddAfter(req, calm)
			}
		}
	}
	return handler.Funcs{
		CreateFunc: func(ctx context.Context, e event.CreateEvent, q queue) {
			if sc, ok := clusterrequires.As(e.Object); ok {
				enqueue(ctx, q, false, sc)
			}
		},
		DeleteFunc: func(ctx context.Context, e event.DeleteEvent, q queue) {
			if sc, ok := clusterrequires.As(e.Object); ok {
				enqueue(ctx, q, true, sc)
			}
		},
		UpdateFunc: func(ctx context.Context, e event.UpdateEvent, q queue) {
			a, ok := clusterrequires.As(e.ObjectOld)
			b, ok2 := clusterrequires.As(e.ObjectNew)
			if !ok || !ok2 {
				return
			}
			switch now, any := bears(a, b); {
			case now:
				enqueue(ctx, q, true, b, a)
			case any:
				enqueue(ctx, q, false, b, a)
			}
		},
	}
}

// bears reports whether a change to a cluster bears on what others get from it, and whether it bears on them at all.
func bears(a, b *v1beta1.SpokeCluster) (now, any bool) {
	ref := func(sc *v1beta1.SpokeCluster) string {
		if sc.Spec.BlueprintRef == nil {
			return ""
		}
		return sc.Spec.BlueprintRef.Name
	}
	given := func(x, y v1beta1.SpokeClusterPlane) bool { return x.Name == y.Name && maps.Equal(x.Outputs, y.Outputs) }
	healthy := func(sc *v1beta1.SpokeCluster) bool {
		return sc.Status.Health != nil && sc.Status.Health.Status == v1beta1.SpokeHealthy
	}
	now = ref(a) != ref(b) || !maps.Equal(a.Labels, b.Labels) || a.Status.DispatchedRevision != b.Status.DispatchedRevision ||
		a.Annotations[v1beta1.AnnotationPoolMemberLeaving] != b.Annotations[v1beta1.AnnotationPoolMemberLeaving] ||
		(a.DeletionTimestamp == nil) != (b.DeletionTimestamp == nil) || !slices.EqualFunc(a.Status.Planes, b.Status.Planes, given)
	return now, now || healthy(a) != healthy(b) || a.Status.Connection != b.Status.Connection || (a.Status.Rollout == nil) != (b.Status.Rollout == nil)
}

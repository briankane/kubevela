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
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const (
	// calm is how long a change that only bears on how a requirement is reported waits, for others to come with it.
	calm = 30 * time.Second
	// requiresPath is what the paths of all requirements start with.
	requiresPath = "context.requires"
	// reasonBroken is the reason of the event that says whose requirements were broken on purpose.
	reasonBroken = "RequirementsBroken"
)

// requiresProblem says what is wrong with what a blueprint requires, whatever other blueprints there are.
func requiresProblem(name string, all []v1beta1.ClusterBlueprintRequirement) error {
	seen := map[string]bool{}
	for _, r := range all {
		switch {
		case seen[r.Name]:
			return fmt.Errorf("requirement %s is there twice", r.Name)
		case r.Blueprint == name:
			return fmt.Errorf("requirement %s is of the blueprint itself", r.Name)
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
		paths, err := tenancy.Expressions(forCluster)
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			if path != requiresPath && !strings.HasPrefix(path, requiresPath+".") {
				continue
			}
			requirement, what, err := readOf(path, spec.Requires)
			if err != nil {
				return nil, fmt.Errorf("plane %s reads $(%s): %w", plane.Name, path, err)
			}
			if out[requirement] == nil {
				out[requirement] = map[string]bool{}
			}
			out[requirement][what] = true
		}
	}
	return out, nil
}

// readOf is the requirement that path reads, and which of its planes: "" for all of them, "." for none.
func readOf(path string, all []v1beta1.ClusterBlueprintRequirement) (string, string, error) {
	parts := strings.Split(path, ".")[2:]
	if len(parts) == 0 {
		return "", "", fmt.Errorf("it has to say which requirement")
	}
	i := slices.IndexFunc(all, func(r v1beta1.ClusterBlueprintRequirement) bool { return r.Name == parts[0] })
	switch {
	case i < 0:
		return "", "", fmt.Errorf("the blueprint has no requirement %s", parts[0])
	case len(parts) == 1:
		return parts[0], "", nil
	case all[i].Use == v1beta1.RequireAll:
		return "", "", fmt.Errorf("%s is a list, one entry for each cluster, and is read whole", parts[0])
	case parts[1] == "cluster" && len(parts) == 2:
		return parts[0], ".", nil
	case parts[1] == "planes" && len(parts) == 2:
		return parts[0], "", nil
	case parts[1] == "planes" && len(parts) <= 4:
		return parts[0], parts[2], nil
	}
	return "", "", fmt.Errorf("a requirement has cluster, and planes.<plane>.<output>")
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
	if err := r.Client.Status().Patch(ctx, sc, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{})); err != nil {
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
			r.Recorder.Eventf(sc, corev1.EventTypeWarning, reasonBroken, "%s, and this cluster no longer meets it", who)
		}
		return ""
	}
	return fmt.Sprintf("%s: the annotation %s: \"true\" on this SpokeCluster does it all the same", who, v1beta1.AnnotationBreakRequirements)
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
		var list v1beta1.SpokeClusterList
		blueprints := map[string]bool{}
		for _, sc := range all {
			if ref := sc.Spec.BlueprintRef; ref != nil {
				blueprints[ref.Name] = true
			}
		}
		if len(blueprints) == 0 || r.Client.List(ctx, &list, client.InNamespace(all[0].Namespace)) != nil {
			return
		}
		for i := range list.Items {
			sc := &list.Items[i]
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
			if sc, ok := e.Object.(*v1beta1.SpokeCluster); ok {
				enqueue(ctx, q, false, sc)
			}
		},
		DeleteFunc: func(ctx context.Context, e event.DeleteEvent, q queue) {
			if sc, ok := e.Object.(*v1beta1.SpokeCluster); ok {
				enqueue(ctx, q, true, sc)
			}
		},
		UpdateFunc: func(ctx context.Context, e event.UpdateEvent, q queue) {
			a, ok := e.ObjectOld.(*v1beta1.SpokeCluster)
			b, ok2 := e.ObjectNew.(*v1beta1.SpokeCluster)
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

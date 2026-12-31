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

// Package clusterpool keeps the members of ClusterPools: clusters made from one template, joined, sized and replaced.
package clusterpool

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/apimachinery/pkg/util/validation"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/controller/clusterrollout"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clustercredential"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	poolmember "github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/minclusters"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/placeagain"
	"github.com/oam-dev/kubevela/pkg/oam/poolops"
)

const (
	// again is how soon a pool with members on their way, or that is sized by load, is looked at.
	again = 15 * time.Second
	// drainTimeout is how long Applications have to leave a member, unless the pool says.
	drainTimeout = 5 * time.Minute
	// annotationOpened and annotationClosed say from when a topology finds a member, and no longer does.
	annotationOpened = "clusterpool.core.oam.dev/opened-at"
	annotationClosed = "clusterpool.core.oam.dev/closed-at"
	// annotationPlacement names the placement labels a member was given.
	annotationPlacement = "clusterpool.core.oam.dev/placement-labels"
	// annotationAvailable says from when the Applications that select a member were healthy on it.
	annotationAvailable = "clusterpool.core.oam.dev/available-at"
)

// Reconciler keeps the members of ClusterPools.
type Reconciler struct {
	client.Client
	// APIReader reads past the cache, so that a member just made is not made again.
	APIReader client.Reader
	// InProject says whether a namespace is a project's. Members are made as KubeVela, which a project is not.
	InProject func(ctx context.Context, namespace string) bool

	// now is time.Now, unless a test sets it.
	now func() time.Time
}

func (r *Reconciler) clock() time.Time {
	if r.now != nil {
		return r.now()
	}
	return time.Now()
}

// member is a cluster of the pool.
type member struct {
	name string
	// index is nil when it has none.
	index *int32
	spoke *v1beta1.SpokeCluster
	phase v1beta1.ClusterPoolMemberPhase
	// message says what it waits for.
	message string
	// outdated says that it was made from another template than the pool has now.
	outdated bool
	// inPlace is what brings it to the template as it is now, or nil where that takes a new cluster.
	inPlace *change
	// asked says that it was picked to go in this look.
	asked bool
}

// goes says whether m is to be replaced.
func (m *member) goes() bool { return m.outdated && m.inPlace == nil }

// Reconcile implements reconcile.Reconciler.
func (r *Reconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	pool := &v1beta1.ClusterPool{}
	if err := r.APIReader.Get(ctx, req.NamespacedName, pool); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	was := pool.DeepCopy()
	pool.Status.Message = ""
	res, err := r.keep(ctx, pool)
	if err != nil {
		pool.Status.Message = err.Error()
	}
	pool.Status.ObservedGeneration = pool.Generation
	if !equality.Semantic.DeepEqual(was.Status, pool.Status) {
		if werr := r.Status().Patch(ctx, pool, client.MergeFrom(was)); client.IgnoreNotFound(werr) != nil && err == nil {
			err = werr
		}
	}
	if apierrors.IsConflict(err) {
		return reconcile.Result{RequeueAfter: time.Second}, nil
	}
	return res, err
}

func (r *Reconciler) keep(ctx context.Context, pool *v1beta1.ClusterPool) (reconcile.Result, error) {
	going := pool.DeletionTimestamp != nil
	if !going && r.InProject != nil && r.InProject(ctx, pool.Namespace) {
		pool.Status.Message = "namespace " + pool.Namespace + " belongs to a project: pools can only be created in a platform namespace"
		return reconcile.Result{}, nil
	}
	if !going && !controllerutil.ContainsFinalizer(pool, v1beta1.ClusterPoolFinalizer) {
		if err := r.finalizer(ctx, pool, controllerutil.AddFinalizer); err != nil {
			return reconcile.Result{}, err
		}
	}
	members, err := r.members(ctx, pool)
	if err != nil {
		return reconcile.Result{}, err
	}
	// A pool that goes needs what its members were made with until they are gone.
	var has given
	if !going {
		if has, err = r.given(ctx, pool); err != nil {
			return reconcile.Result{}, err
		}
	}
	var errs []string
	next := again
	// failed says what went wrong. Somebody else having written an object first is not that: it is looked at again.
	failed := func(what string, err error) bool {
		if apierrors.IsConflict(err) {
			next = time.Second
			return false
		}
		errs = append(errs, what+err.Error())
		return true
	}
	template, err := templateOf(pool)
	if err != nil {
		return reconcile.Result{}, err
	}
	replacements(pool, members)
	for _, m := range members {
		if m.spoke.Annotations[v1beta1.AnnotationPoolMemberTemplate] == "" {
			if err := r.annotate(ctx, m.spoke, v1beta1.AnnotationPoolMemberTemplate, template); err != nil {
				return reconcile.Result{}, err
			}
		}
		m.outdated = m.spoke.Annotations[v1beta1.AnnotationPoolMemberTemplate] != template ||
			has.held == "" && !going && m.spoke.Annotations[v1beta1.AnnotationPoolMemberValues] != has.mark
		if !going && has.held == "" && !m.leaving() {
			if err := r.asItIs(ctx, pool, has, template, m); err != nil {
				return reconcile.Result{}, err
			}
		}
		if replaced(m.spoke) {
			m.outdated, m.inPlace = true, nil
		}
		if err := r.advance(ctx, pool, has, m); err != nil {
			if failed(m.name+": ", err) {
				m.message = err.Error()
			}
		}
	}
	staying := stay(members)
	says, err := r.bring(ctx, pool, staying)
	if err != nil {
		failed("", err)
	}
	errs = append(errs, says...)

	desired := int32(0)
	switch {
	case going:
	case pool.Spec.Autoscaling != nil:
		from := pool.Status.DesiredReplicas
		desired = size(pool.Spec.Autoscaling, &pool.Status, r.loads(ctx, pool.Spec.Autoscaling.Metrics, staying), time.Now())
		if desired != from {
			klog.InfoS("Autoscaling changed the size of a pool", "pool", klog.KObj(pool), "from", from, "to", desired, "members", len(staying), "metrics", pool.Status.Metrics)
		}
	default:
		desired = ptr.Deref(pool.Spec.Replicas, 0)
		pool.Status.Metrics, pool.Status.MoreSince, pool.Status.FewerSince, pool.Status.LastScaleTime = nil, nil, nil, nil
	}
	pool.Status.DesiredReplicas = desired
	n := int(desired) - len(staying)
	if has.held != "" {
		// Fewer are always possible. A member that goes for another, or for good, can't be made again.
		if n > 0 || slices.ContainsFunc(members, func(m *member) bool { return m.outdated }) {
			errs = append(errs, "waiting to create clusters: "+has.held)
		}
		n = min(n, 0)
	} else if !going && slices.ContainsFunc(members, (*member).goes) {
		u, err := r.replace(ctx, pool, members, int(desired))
		if err != nil {
			failed("", err)
		}
		errs, staying, n = append(errs, u.says...), stay(members), u.add
	}
	// short says that more are to go than may.
	short := false
	switch {
	case n > 0:
		for range n {
			m, err := r.create(ctx, pool, has, members)
			if err != nil {
				failed("creating a cluster: ", err)
				break
			}
			members, staying = append(members, m), append(staying, m)
		}
	case n < 0:
		picked, held, err := r.pick(ctx, pool, staying, len(staying), -n, going)
		if err != nil {
			failed("", err)
		}
		errs = append(errs, held...)
		short = len(held) > 0
		for _, m := range picked {
			if left, err := r.leave(ctx, pool, m); err != nil {
				failed(m.name+": ", err)
				continue
			} else if !left {
				continue
			}
			staying = slices.DeleteFunc(staying, func(o *member) bool { return o == m })
		}
	}
	for _, m := range staying {
		if !m.asked && !m.goes() && !short {
			if err := r.stays(ctx, m); err != nil {
				failed(m.name+": ", err)
			}
		}
	}
	if len(staying) >= int(desired) {
		// Nobody is to be made for those that are gone.
		pool.Status.Replacing = slices.DeleteFunc(pool.Status.Replacing, func(p v1beta1.ClusterPoolReplacement) bool {
			return !slices.ContainsFunc(members, func(m *member) bool { return m.name == p.Name })
		})
	}
	r.report(pool, members, staying)
	pool.Status.Message = strings.Join(errs, "; ")
	if going && len(members) == 0 {
		return reconcile.Result{}, client.IgnoreNotFound(r.finalizer(ctx, pool, controllerutil.RemoveFinalizer))
	}
	return reconcile.Result{RequeueAfter: next}, nil
}

// finalizer changes pool's finalizers and nothing else of it, and keeps the status worked out so far.
func (r *Reconciler) finalizer(ctx context.Context, pool *v1beta1.ClusterPool, change func(o client.Object, finalizer string) bool) error {
	was, status := pool.DeepCopy(), pool.Status.DeepCopy()
	change(pool, v1beta1.ClusterPoolFinalizer)
	err := r.Patch(ctx, pool, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{}))
	pool.Status = *status
	return err
}

func (r *Reconciler) report(pool *v1beta1.ClusterPool, members, staying []*member) {
	s := &pool.Status
	s.Replicas, s.ReadyReplicas, s.OutdatedReplicas, s.Members = int32(len(staying)), 0, 0, nil
	s.Selector = v1beta1.LabelClusterPool + "=" + pool.Name
	slices.SortFunc(members, func(a, b *member) int { return cmp.Compare(a.name, b.name) })
	for _, m := range members {
		if m.phase == v1beta1.PoolMemberReady {
			s.ReadyReplicas++
		}
		if m.outdated && m.phase != v1beta1.PoolMemberLeaving {
			s.OutdatedReplicas++
		}
		s.Members = append(s.Members, v1beta1.ClusterPoolMember{Name: m.name, Index: m.index, Phase: m.phase, Outdated: m.outdated, Message: m.message})
	}
}

// members are the pool's.
func (r *Reconciler) members(ctx context.Context, pool *v1beta1.ClusterPool) ([]*member, error) {
	opts := []client.ListOption{client.InNamespace(pool.Namespace), client.MatchingLabels{v1beta1.LabelClusterPool: pool.Name}}
	var spokes v1beta1.SpokeClusterList
	if err := r.APIReader.List(ctx, &spokes, opts...); err != nil {
		return nil, err
	}
	var out []*member
	for i := range spokes.Items {
		// The label alone could be put on anything.
		if sc := &spokes.Items[i]; metav1.IsControlledBy(sc, pool) {
			out = append(out, &member{name: sc.Name, index: poolmember.Index(sc), spoke: sc})
		}
	}
	slices.SortFunc(out, func(a, b *member) int { return cmp.Compare(a.name, b.name) })
	return out, nil
}

// free is the lowest index none of the members has.
func free(members []*member) int32 {
	for i := int32(0); ; i++ {
		if !slices.ContainsFunc(members, func(m *member) bool { return m.index != nil && *m.index == i }) {
			return i
		}
	}
}

// leaving says whether m is on its way out.
func (m *member) leaving() bool { return poolmember.Leaving(m.spoke) }

func ready(sc *v1beta1.SpokeCluster) (bool, string) {
	switch {
	case sc.Status.Connection != v1beta1.ConnectionStateConnected:
		if c := meta.FindStatusCondition(sc.Status.Conditions, v1beta1.SpokeClusterConditionConnected); c != nil && c.Message != "" {
			return false, "not connected: " + c.Message
		}
		return false, "not connected"
	case sc.Status.Health == nil || sc.Status.Health.Status != v1beta1.SpokeHealthy:
		if h := sc.Status.Health; h != nil && h.Message != "" {
			return false, h.Message
		}
		return false, "blueprint not installed yet"
	}
	return true, ""
}

// credentialGrace is how long a cluster that joins may have no credential before what is wrong with it is said: what makes the
// cluster writes it only once the cluster is up.
const credentialGrace = 2 * time.Minute

// joining is why sc, which was never open to Applications, is not ready.
func joining(sc *v1beta1.SpokeCluster, why string, now time.Time) string {
	c := meta.FindStatusCondition(sc.Status.Conditions, v1beta1.SpokeClusterConditionCredentialValid)
	if sc.Status.Connection != v1beta1.ConnectionStateConnected && c != nil && c.Status == metav1.ConditionFalse && now.Sub(c.LastTransitionTime.Time) <= credentialGrace {
		return "waiting for its credential"
	}
	return why
}

// advance takes m a step further.
func (r *Reconciler) advance(ctx context.Context, pool *v1beta1.ClusterPool, has given, m *member) error {
	if m.leaving() {
		m.phase = v1beta1.PoolMemberLeaving
		return r.remove(ctx, pool, m)
	}
	opened := m.spoke.Annotations[v1beta1.AnnotationPoolMemberPlaced] != ""
	if u := pool.Spec.UpdateStrategy; m.goes() && !opened && has.held == "" && (u == nil || u.Type != v1beta1.PoolOnDelete) {
		in, err := clusterrollout.InRollout(ctx, r.APIReader, m.spoke)
		if err != nil {
			return err
		}
		if !in {
			// Nothing is on it, and the template it was made from may be why it is not ready.
			_, err := r.leave(ctx, pool, m)
			return err
		}
	}
	ok, why := ready(m.spoke)
	if !opened {
		m.phase, m.message = v1beta1.PoolMemberJoining, joining(m.spoke, why, r.clock())
		if unmade := clustercredential.Unmade(m.spoke); unmade != "" {
			m.phase, m.message = v1beta1.PoolMemberCreating, unmade
			if h := m.spoke.Status.Health; h != nil && h.Status == v1beta1.SpokeDegraded && h.Message != "" {
				m.message = h.Message
			}
		}
		if !ok {
			return nil
		}
		is, err := r.operations().Over(ctx, pool, m.spoke, v1beta1.PoolJoin, string(v1beta1.PoolJoin))
		if err != nil || !is.Over {
			m.message = is.Says
			return err
		}
		placed, err := r.place(ctx, pool, m)
		if err != nil || !placed {
			m.message = "ready, enabling Application scheduling"
			return err
		}
	}
	m.phase, m.message = v1beta1.PoolMemberReady, ""
	if !ok {
		m.phase, m.message = v1beta1.PoolMemberNotReady, why
	}
	return nil
}

// place opens m to Applications: it puts the placement labels on, and once cluster-gateway's record of the cluster has
// them, has those that select it place again.
func (r *Reconciler) place(ctx context.Context, pool *v1beta1.ClusterPool, m *member) (bool, error) {
	was := m.spoke.DeepCopy()
	for k, v := range pool.Spec.Template.PlacementLabels {
		metav1.SetMetaDataLabel(&m.spoke.ObjectMeta, k, v)
	}
	if !equality.Semantic.DeepEqual(was.Labels, m.spoke.Labels) {
		metav1.SetMetaDataAnnotation(&m.spoke.ObjectMeta, annotationPlacement, strings.Join(slices.Sorted(maps.Keys(pool.Spec.Template.PlacementLabels)), ","))
		return false, r.Patch(ctx, m.spoke, client.MergeFrom(was))
	}
	record, err := placeagain.Record(ctx, r.Client, m.name)
	if err != nil || record == nil {
		return false, err
	}
	for k, v := range pool.Spec.Template.PlacementLabels {
		if record.Labels[k] != v {
			return false, nil
		}
	}
	opened, err := r.stamp(ctx, m, annotationOpened)
	if err != nil {
		return false, err
	}
	if err := placeagain.Run(ctx, r.Client, opened, func(app *v1beta1.Application) bool { return placeagain.Selects(ctx, r.Client, app, record) }); err != nil {
		return false, err
	}
	return true, r.annotate(ctx, m.spoke, v1beta1.AnnotationPoolMemberPlaced, metav1.Now().UTC().Format(time.RFC3339))
}

// on is what Applications have on sc's cluster, but for what is never removed. Their trackers say so: an Application's own
// status starts empty with every run. The cluster's own planes have trackers too, with sc's UID, and go with it.
func (r *Reconciler) on(ctx context.Context, sc *v1beta1.SpokeCluster) (map[client.ObjectKey][]v1beta1.ManagedResource, error) {
	var trackers v1beta1.ResourceTrackerList
	if err := r.List(ctx, &trackers, client.HasLabels{oam.LabelAppName}); err != nil {
		return nil, err
	}
	apps := map[client.ObjectKey][]v1beta1.ManagedResource{}
	for i := range trackers.Items {
		rt := &trackers.Items[i]
		if rt.Labels[oam.LabelAppUID] == string(sc.UID) {
			continue
		}
		app := client.ObjectKey{Namespace: rt.Labels[oam.LabelAppNamespace], Name: rt.Labels[oam.LabelAppName]}
		for _, mr := range rt.Spec.ManagedResources {
			if mr.Cluster == sc.Name && !mr.SkipGC {
				apps[app] = append(apps[app], mr)
			}
		}
	}
	return apps, nil
}

// movesOff is whether app's own controller is to take mr off its cluster, as it does what placement moves. It may have it wait.
func movesOff(app *v1beta1.Application, mr v1beta1.ManagedResource) bool {
	return slices.ContainsFunc(app.Status.Placements, func(p common.ComponentPlacement) bool {
		return mr.Component != "" && p.Component == mr.Component && slices.Contains(p.Leaving, mr.Cluster)
	})
}

// takeOff removes what the Application at key has on a cluster it is no longer placed on, once it has run since at, and
// says when that is gone. A run removes nothing itself: that takes a new generation or publishVersion.
func (r *Reconciler) takeOff(ctx context.Context, key client.ObjectKey, has []v1beta1.ManagedResource, at time.Time) (bool, error) {
	app := &v1beta1.Application{}
	if err := r.Get(ctx, key, app); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	run := app.Status.Workflow
	if app.DeletionTimestamp != nil || run == nil || !run.Finished || !placeagain.StartedSince(run, at) {
		return false, nil
	}
	gone, left := true, []*unstructured.Unstructured{}
	for _, mr := range has {
		if movesOff(app, mr) {
			gone = false
			continue
		}
		live := mr.ToUnstructured()
		err := r.Get(pkgmulticluster.WithCluster(ctx, mr.Cluster), client.ObjectKeyFromObject(live), live)
		if apierrors.IsNotFound(err) {
			continue
		}
		if err != nil {
			return false, err
		}
		gone = false
		if live.GetDeletionTimestamp() == nil {
			left = append(left, mr.ToUnstructured())
		}
	}
	if len(left) == 0 {
		return gone, nil
	}
	keeper, err := appkeeper.New(ctx, r.Client, app)
	if err != nil {
		return false, err
	}
	return false, keeper.Delete(ctx, left)
}

// stamp is when m came to what key marks, which is now if it has just done so.
func (r *Reconciler) stamp(ctx context.Context, m *member, key string) (time.Time, error) {
	if at, err := time.Parse(time.RFC3339, m.spoke.Annotations[key]); err == nil {
		return at, nil
	}
	now := r.clock().UTC().Truncate(time.Second)
	return now, r.annotate(ctx, m.spoke, key, now.Format(time.RFC3339))
}

// kept is what is on those of members that may not go with their data.
func (r *Reconciler) kept(ctx context.Context, pool *v1beta1.ClusterPool, members ...*v1beta1.SpokeCluster) []*clusterdata.Data {
	if pool.Spec.DeleteData {
		return nil
	}
	return clusterdata.Kept(ctx, r.Client, clusterdata.AtStake(members))
}

// remove takes m out a step at a time: closed to Applications, left by them, and deleted. It takes its own cluster down. While
// there is data on m it goes no further.
func (r *Reconciler) remove(ctx context.Context, pool *v1beta1.ClusterPool, m *member) error {
	sc := m.spoke
	if data := r.kept(ctx, pool, sc); len(data) > 0 {
		m.message = "waiting, data would be lost: " + data[0].What()
		return nil
	}
	if sc.Annotations[v1beta1.AnnotationPoolMemberDrained] == "" {
		drained, err := r.drain(ctx, pool, m)
		if err != nil || !drained {
			return err
		}
	}
	if sc.DeletionTimestamp == nil && !clusterrequires.MayBreak(sc) {
		fleet, err := clusterrequires.Load(ctx, r.APIReader, pool.Namespace)
		if err != nil {
			return err
		}
		if broken := fleet.Broken(sc, "", ""); len(broken) > 0 {
			m.message = "waiting, still required by other clusters: " + clusterrequires.Says(broken)
			return nil
		}
	}
	m.message = "deleting the cluster"
	if _, err := r.stamp(ctx, m, v1beta1.AnnotationPoolMemberDrained); err != nil {
		return client.IgnoreNotFound(err)
	}
	if sc.DeletionTimestamp == nil {
		return client.IgnoreNotFound(r.Delete(ctx, sc))
	}
	if h := sc.Status.Health; h != nil && (strings.HasPrefix(h.Message, "deleting") || strings.HasPrefix(h.Message, "deletion blocked")) {
		m.message = h.Message
	}
	return nil
}

// drain has Applications leave m, and says when they have, or have had their time.
func (r *Reconciler) drain(ctx context.Context, pool *v1beta1.ClusterPool, m *member) (bool, error) {
	sc := m.spoke
	if sc.Annotations[v1beta1.AnnotationPoolMemberPlaced] == "" {
		return true, nil
	}
	since, err := time.Parse(time.RFC3339, sc.Annotations[v1beta1.AnnotationPoolMemberLeaving])
	was := sc.DeepCopy()
	if err != nil {
		// It was deleted or marked by hand.
		since = time.Now()
		metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationPoolMemberLeaving, since.UTC().Format(time.RFC3339))
	}
	placement := placementOf(pool, sc)
	for _, k := range placement {
		delete(sc.Labels, k)
	}
	if !equality.Semantic.DeepEqual(was.ObjectMeta, sc.ObjectMeta) {
		m.message = "disabling Application scheduling"
		return false, r.Patch(ctx, sc, client.MergeFrom(was))
	}
	timeout := drainTimeout
	if t := pool.Spec.DrainTimeout; t != nil {
		timeout = t.Duration
	}
	there, err := r.on(ctx, sc)
	if err != nil {
		return false, err
	}
	waits, err := r.waits(ctx, there, m.name)
	if err != nil {
		return false, err
	}
	if time.Since(since) > timeout && len(waits) == 0 {
		return true, nil
	}
	record, err := placeagain.Record(ctx, r.Client, m.name)
	if err != nil {
		return false, err
	}
	if record != nil {
		for _, k := range placement {
			if _, still := record.Labels[k]; still {
				m.message = "disabling Application scheduling"
				return false, nil
			}
		}
	}
	closed, err := r.stamp(ctx, m, annotationClosed)
	if err != nil {
		return false, err
	}
	if err := placeagain.Run(ctx, r.Client, closed, func(app *v1beta1.Application) bool { return there[client.ObjectKeyFromObject(app)] != nil }); err != nil {
		return false, err
	}
	var still []string
	for app, has := range there {
		gone, err := r.takeOff(ctx, app, has, closed)
		switch {
		case err != nil:
			still = append(still, app.String()+" ("+err.Error()+")")
		case waits[app] != "":
			still = append(still, app.String()+" ("+waits[app]+")")
		case !gone:
			still = append(still, app.String())
		}
	}
	slices.Sort(still)
	m.message = "moving Applications off: " + strings.Join(still, ", ")
	return len(still) == 0, nil
}

// waits is what the Operations of the Applications there say has to be over before the cluster named name may go, by Application.
// It is read past the cache, since there is no going back once a cluster is deleted.
func (r *Reconciler) waits(ctx context.Context, there map[client.ObjectKey][]v1beta1.ManagedResource, name string) (map[client.ObjectKey]string, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return nil, nil
	}
	out := map[client.ObjectKey]string{}
	for key := range there {
		app := &v1beta1.Application{}
		if err := r.APIReader.Get(ctx, key, app); err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			return nil, err
		}
		why, err := operation.LeavingWaits(ctx, r.APIReader, app, name)
		if err != nil {
			return nil, err
		}
		if why != "" {
			out[key] = why
		}
	}
	return out, nil
}

func (r *Reconciler) annotate(ctx context.Context, o client.Object, key, value string) error {
	return poolmember.Annotate(ctx, r.Client, o, key, value)
}

func (r *Reconciler) operations() poolops.Runner {
	return poolops.Runner{Client: r.Client, Live: r.APIReader}
}

// leave marks m to go, once what the pool runs before that is over where m was in use, and says whether it did.
func (r *Reconciler) leave(ctx context.Context, pool *v1beta1.ClusterPool, m *member) (bool, error) {
	m.asked = true
	if m.spoke.Annotations[v1beta1.AnnotationPoolMemberPlaced] != "" && poolops.Has(pool, v1beta1.PoolBeforeRemove) {
		since := m.spoke.Annotations[v1beta1.AnnotationPoolMemberGoing]
		if since == "" {
			since = r.clock().UTC().Format(time.RFC3339Nano)
			if err := r.annotate(ctx, m.spoke, v1beta1.AnnotationPoolMemberGoing, since); err != nil {
				return false, err
			}
		}
		is, err := r.operations().Over(ctx, pool, m.spoke, v1beta1.PoolBeforeRemove, since)
		if err != nil {
			return false, err
		}
		if !is.Over {
			m.message = "to be removed, but " + is.Says
			return false, nil
		}
	}
	m.phase, m.message = v1beta1.PoolMemberLeaving, ""
	if replaced(m.spoke) {
		// Its rollout may be about to have it stay after all.
		was := m.spoke.DeepCopy()
		metav1.SetMetaDataAnnotation(&m.spoke.ObjectMeta, v1beta1.AnnotationPoolMemberLeaving, metav1.Now().UTC().Format(time.RFC3339))
		return true, r.Patch(ctx, m.spoke, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{}))
	}
	return true, poolmember.Leave(ctx, r.Client, m.spoke)
}

// stays forgets that m was to go. What ran on it for that is run again if it is picked another time.
func (r *Reconciler) stays(ctx context.Context, m *member) error {
	if m.spoke.Annotations[v1beta1.AnnotationPoolMemberGoing] == "" {
		return nil
	}
	was := m.spoke.DeepCopy()
	delete(m.spoke.Annotations, v1beta1.AnnotationPoolMemberGoing)
	return client.IgnoreNotFound(r.Patch(ctx, m.spoke, client.MergeFrom(was)))
}

// pick is which n of the members in from go: those picked before first, then those not ready, then the newest. One in a rollout stays until that is
// over, one that another cluster relies on for as long as it does, one that a component needs up to maxHeldReplicas, and
// one with data on it, unless the whole pool goes. there is how many members the pool has now. Where too few may go, it says why.
func (r *Reconciler) pick(ctx context.Context, pool *v1beta1.ClusterPool, from []*member, there, n int, all bool) ([]*member, []string, error) {
	rank := map[v1beta1.ClusterPoolMemberPhase]int{v1beta1.PoolMemberCreating: 0, v1beta1.PoolMemberJoining: 1, v1beta1.PoolMemberNotReady: 2, v1beta1.PoolMemberReady: 3}
	picked := func(m *member) int {
		if m.spoke.Annotations[v1beta1.AnnotationPoolMemberGoing] != "" {
			return 0
		}
		return 1
	}
	from = slices.Clone(from)
	slices.SortStableFunc(from, func(a, b *member) int {
		return cmp.Or(cmp.Compare(picked(a), picked(b)), cmp.Compare(rank[a.phase], rank[b.phase]), b.spoke.CreationTimestamp.Compare(a.spoke.CreationTimestamp.Time))
	})
	fleet, counts := clusterrequires.Fleet{}, &minclusters.Fleet{}
	if !all {
		var err error
		if counts, err = minclusters.Load(ctx, r.Client, r.APIReader); err != nil {
			return nil, nil, err
		}
		if fleet, err = clusterrequires.Load(ctx, r.APIReader, pool.Namespace); err != nil {
			return nil, nil, err
		}
	}
	var out []*member
	var busy, needed, few, stay []string
	var full []*clusterdata.Data
	for _, m := range from {
		if len(out) == n {
			return out, nil, nil
		}
		if !all {
			in, err := clusterrollout.InRollout(ctx, r.APIReader, m.spoke)
			if err != nil {
				return out, nil, err
			}
			if in {
				busy = append(busy, m.name)
				continue
			}
			if !clusterrequires.MayBreak(m.spoke) {
				if by := fleet.Needed(m.spoke); len(by) > 0 {
					needed = append(needed, m.name+", as "+clusterrequires.Says(by))
					continue
				}
				most := pool.Spec.MaxHeldReplicas
				if by := counts.Keep(m.name); len(by) > 0 && (most == nil || there-len(out) <= int(*most)) {
					few = append(few, m.name+": "+minclusters.Says(by))
					continue
				}
			}
			if data := r.kept(ctx, pool, m.spoke); len(data) > 0 {
				full = append(full, data...)
				continue
			}
			counts.Gone(m.name)
		}
		out = append(out, m)
	}
	if len(out) == n {
		return out, nil, nil
	}
	if len(busy) > 0 {
		stay = append(stay, "waiting for rollouts to finish before removing a cluster: "+strings.Join(busy, ", "))
	}
	if len(needed) > 0 {
		stay = append(stay, "can't remove clusters that others require: "+strings.Join(needed, "; "))
	}
	if len(few) > 0 {
		stay = append(stay, "can't remove "+strings.Join(few, "; "))
	}
	if len(full) > 0 {
		stay = append(stay, "can't remove clusters with data on them: "+clusterdata.Says(full)+": spec.deleteData overrides this")
	}
	return out, stay, nil
}

// prefixLength is how long the part of a member's name before the random characters may be: the name goes into others,
// such as a namespace's.
const prefixLength = 40

// memberName is a name for a new member with this index. No name is used again.
func memberName(pool *v1beta1.ClusterPool, index int32) (string, error) {
	prefix := pool.Name
	if from := pool.Spec.Template.NamePrefix; from != "" {
		if err := poolops.Evaluate(from, reads(pool, given{}, "", &index), &prefix); err != nil {
			return "", fmt.Errorf("the template: namePrefix: %w", err)
		}
	}
	if problems := validation.IsDNS1123Label(prefix); len(problems) > 0 || len(prefix) > prefixLength {
		return "", fmt.Errorf("the template: namePrefix comes to %q: it has to be at most %d small letters, digits and dashes, and start and end with a letter or digit", prefix, prefixLength)
	}
	name := prefix + "-" + utilrand.String(5)
	if strings.HasPrefix(name, "cluster-credential-provider-") {
		return "", fmt.Errorf("the template: namePrefix comes to %q, which is reserved", prefix)
	}
	return name, nil
}

// reads is what the template may read as context. A member with no name yet cannot read it.
func reads(pool *v1beta1.ClusterPool, has given, name string, index *int32) map[string]any {
	labels := map[string]any{}
	for k, v := range pool.Spec.Template.Labels {
		labels[k] = v
	}
	cluster := map[string]any{"labels": labels}
	if name != "" {
		cluster["name"] = name
	}
	if index != nil {
		cluster["index"] = int64(*index)
	}
	out := map[string]any{"cluster": cluster, "pool": map[string]any{"name": pool.Name}}
	maps.Copy(out, has.values)
	return out
}

// resolved is the template's spec with its expressions worked out for a member, but for those that the member works out.
func resolved(pool *v1beta1.ClusterPool, has given, name string, index *int32) (is v1beta1.SpokeClusterSpec, err error) {
	over, from := reads(pool, has, name, index), pool.Spec.Template.Spec
	from.Properties, from.Credential = nil, v1beta1.CredentialSpec{}
	if err := poolops.Evaluate(from, over, &is); err != nil {
		return is, fmt.Errorf("the template: %w", err)
	}
	if from := pool.Spec.Template.Spec.Properties; from != nil {
		if err := evaluateButOwn(from, over, &is.Properties); err != nil {
			return is, fmt.Errorf("the template: properties: %w", err)
		}
	}
	if err := evaluateButOwn(pool.Spec.Template.Spec.Credential, over, &is.Credential); err != nil {
		return is, fmt.Errorf("the template: credential: %w", err)
	}
	if is.Provision == nil {
		is.Provision = &v1beta1.SpokeClusterProvision{DeletionPolicy: v1beta1.ProvisionDeletionPolicyDelete}
	}
	return is, nil
}

// labelsOf are what a member is known by.
func labelsOf(pool *v1beta1.ClusterPool, index *int32) map[string]string {
	out := map[string]string{v1beta1.LabelClusterPool: pool.Name}
	if index != nil {
		out[v1beta1.LabelClusterPoolIndex] = strconv.Itoa(int(*index))
	}
	return out
}

// create makes one more member than there are.
func (r *Reconciler) create(ctx context.Context, pool *v1beta1.ClusterPool, has given, members []*member) (*member, error) {
	index := free(members)
	name, err := memberName(pool, index)
	if err != nil {
		return nil, err
	}
	is, err := resolved(pool, has, name, &index)
	if err != nil {
		return nil, err
	}
	template, err := templateOf(pool)
	if err != nil {
		return nil, err
	}
	rest, err := restOf(pool, is)
	if err != nil {
		return nil, err
	}
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: pool.Namespace, Name: name, Labels: map[string]string{},
		Annotations: map[string]string{v1beta1.AnnotationPoolMemberTemplate: template, v1beta1.AnnotationPoolMemberRest: rest}}, Spec: is}
	maps.Copy(sc.Labels, pool.Spec.Template.Labels)
	maps.Copy(sc.Labels, labelsOf(pool, &index))
	if has.mark != "" {
		sc.Annotations[v1beta1.AnnotationPoolMemberValues] = has.mark
	}
	if len(pool.Status.Replacing) > 0 {
		next := pool.Status.Replacing[0]
		sc.Annotations[v1beta1.AnnotationPoolMemberReplaces], sc.Annotations[v1beta1.AnnotationPoolMemberStartsOn] = next.Name, next.Revision
	}
	if err := controllerutil.SetControllerReference(pool, sc, r.Scheme()); err != nil {
		return nil, err
	}
	if err := r.Create(ctx, sc); err != nil {
		return nil, err
	}
	pool.Status.Replacing = pool.Status.Replacing[min(len(pool.Status.Replacing), 1):]
	return &member{name: name, index: &index, spoke: sc, phase: v1beta1.PoolMemberCreating}, nil
}

// loads are what the members use, for each metric.
func (r *Reconciler) loads(ctx context.Context, metrics []v1beta1.ClusterPoolMetric, members []*member) []load {
	out := make([]load, len(metrics))
	for _, m := range members {
		if m.phase == v1beta1.PoolMemberNotReady {
			for i := range out {
				out[i].unknown++
			}
		}
		if m.phase != v1beta1.PoolMemberReady {
			continue
		}
		var used corev1.ResourceList
		var err error
		asked := false
		for i, metric := range metrics {
			if metric.MemberCapacity == "" {
				if p, ok := nodePercent(m.spoke, metric.Resource); ok {
					out[i].used, out[i].measured = out[i].used+p, out[i].measured+1
				} else {
					out[i].unknown++
				}
				continue
			}
			if !asked {
				used, err = r.podUsage(ctx, m.name)
				asked = true
			}
			capacity, bad := resource.ParseQuantity(metric.MemberCapacity)
			if err != nil || bad != nil || capacity.IsZero() {
				out[i].unknown++
				m.message = fmt.Sprintf("its %s use could not be measured: %v", metric.Resource, cmp.Or(err, bad))
				continue
			}
			q := used[corev1.ResourceName(metric.Resource)]
			out[i].used, out[i].measured = out[i].used+100*q.AsApproximateFloat64()/capacity.AsApproximateFloat64(), out[i].measured+1
		}
	}
	return out
}

func nodePercent(sc *v1beta1.SpokeCluster, name string) (float64, bool) {
	info := sc.Status.ClusterInfo
	if info == nil {
		return 0, false
	}
	of := info.CPU
	if name == string(corev1.ResourceMemory) {
		of = info.Memory
	}
	if of == nil || of.UsagePercent == nil {
		return 0, false
	}
	return float64(*of.UsagePercent), true
}

var podMetrics = schema.GroupVersionKind{Group: "metrics.k8s.io", Version: "v1beta1", Kind: "PodMetricsList"}

// podUsage is what the Pods of a cluster use together.
func (r *Reconciler) podUsage(ctx context.Context, cluster string) (corev1.ResourceList, error) {
	ctx, cancel := context.WithTimeout(pkgmulticluster.WithCluster(ctx, cluster), again)
	defer cancel()
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(podMetrics)
	if err := r.List(ctx, list); err != nil {
		return nil, err
	}
	out := corev1.ResourceList{}
	for _, pod := range list.Items {
		containers, _, _ := unstructured.NestedSlice(pod.Object, "containers")
		for _, c := range containers {
			usage, _, _ := unstructured.NestedStringMap(c.(map[string]any), "usage")
			for name, v := range usage {
				q, err := resource.ParseQuantity(v)
				if err != nil {
					return nil, err
				}
				sum := out[corev1.ResourceName(name)]
				sum.Add(q)
				out[corev1.ResourceName(name)] = sum
			}
		}
	}
	return out, nil
}

// SetupWithManager watches pools and their members.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).Named("clusterpool").
		// A pool's own status is no reason to look at it again: what it says of a refused member differs at every try.
		For(&v1beta1.ClusterPool{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Owns(&v1beta1.SpokeCluster{}).
		Complete(r)
}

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
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	celengine "github.com/kubevela/pkg/cel"
	pkgmulticluster "github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/controller/clusterrollout"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	poolmember "github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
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

// member is a cluster of the pool: the Application that makes it, and the SpokeCluster that joins it.
type member struct {
	name string
	// index is nil when neither part has one.
	index *int32
	app   *v1beta1.Application
	spoke *v1beta1.SpokeCluster
	phase v1beta1.ClusterPoolMemberPhase
	// message says what it waits for.
	message string
	// outdated says that it was made from another template than the pool has now.
	outdated bool
	// shared names the shared infrastructure it was made with.
	shared []string
}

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
	template, err := templateOf(pool)
	if err != nil {
		return reconcile.Result{}, err
	}
	left := members[:0:0]
	for _, m := range members {
		if m.app != nil {
			if m.app.Annotations[v1beta1.AnnotationPoolMemberTemplate] == "" {
				if err := r.annotate(ctx, m.app, v1beta1.AnnotationPoolMemberTemplate, template); err != nil {
					return reconcile.Result{}, err
				}
			}
			m.outdated = m.app.Annotations[v1beta1.AnnotationPoolMemberTemplate] != template ||
				has.held == "" && !going && m.app.Annotations[v1beta1.AnnotationPoolMemberValues] != has.mark
			if with := m.app.Annotations[v1beta1.AnnotationPoolMemberShared]; with != "" {
				m.shared = strings.Split(with, ",")
			}
		}
		gone, err := r.advance(ctx, pool, has, m)
		if err != nil {
			m.message = err.Error()
			errs = append(errs, m.name+": "+err.Error())
		}
		if !gone {
			left = append(left, m)
		}
	}
	members = left
	staying := stay(members)

	desired := int32(0)
	switch {
	case going:
	case pool.Spec.Autoscaling != nil:
		desired = size(pool.Spec.Autoscaling, &pool.Status, r.loads(ctx, pool.Spec.Autoscaling.Metrics, staying), time.Now())
	default:
		desired = ptr.Deref(pool.Spec.Replicas, 0)
		pool.Status.Metrics, pool.Status.FewerSince, pool.Status.LastScaleTime = nil, nil, nil
	}
	pool.Status.DesiredReplicas = desired
	n := int(desired) - len(staying)
	if has.held != "" {
		// Fewer are always possible. A member that goes for another, or for good, can't be made again.
		if n > 0 || slices.ContainsFunc(members, func(m *member) bool { return m.outdated }) {
			errs = append(errs, "waiting to create clusters: "+has.held)
		}
		n = min(n, 0)
	} else if !going && slices.ContainsFunc(members, func(m *member) bool { return m.outdated }) {
		u, err := r.replace(ctx, pool, members, int(desired))
		if err != nil {
			errs = append(errs, err.Error())
		}
		errs, staying, n = append(errs, u.says...), stay(members), u.add
	}
	switch {
	case n > 0:
		for range n {
			m, err := r.create(ctx, pool, has, members)
			if err != nil {
				errs = append(errs, "creating a cluster: "+err.Error())
				break
			}
			members, staying = append(members, m), append(staying, m)
		}
	case n < 0:
		picked, held, err := r.pick(ctx, pool, staying, -n, going)
		if err != nil {
			errs = append(errs, err.Error())
		}
		errs = append(errs, held...)
		for _, m := range picked {
			if err := r.leave(ctx, m); err != nil {
				errs = append(errs, m.name+": "+err.Error())
				continue
			}
			staying = slices.DeleteFunc(staying, func(o *member) bool { return o == m })
		}
	}
	r.report(pool, members, staying)
	pool.Status.Message = strings.Join(errs, "; ")
	if going && len(members) == 0 {
		return reconcile.Result{}, client.IgnoreNotFound(r.finalizer(ctx, pool, controllerutil.RemoveFinalizer))
	}
	return reconcile.Result{RequeueAfter: again}, nil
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
		s.Members = append(s.Members, v1beta1.ClusterPoolMember{Name: m.name, Index: m.index, Phase: m.phase, Outdated: m.outdated, Shared: m.shared, Message: m.message})
	}
}

// members are the pool's, by what is there of each.
func (r *Reconciler) members(ctx context.Context, pool *v1beta1.ClusterPool) ([]*member, error) {
	opts := []client.ListOption{client.InNamespace(pool.Namespace), client.MatchingLabels{v1beta1.LabelClusterPool: pool.Name}}
	var apps v1beta1.ApplicationList
	var spokes v1beta1.SpokeClusterList
	if err := r.APIReader.List(ctx, &apps, opts...); err != nil {
		return nil, err
	}
	if err := r.APIReader.List(ctx, &spokes, opts...); err != nil {
		return nil, err
	}
	byName := map[string]*member{}
	of := func(name string) *member {
		if byName[name] == nil {
			byName[name] = &member{name: name}
		}
		return byName[name]
	}
	// The label alone could be put on anything.
	for i := range apps.Items {
		if metav1.IsControlledBy(&apps.Items[i], pool) {
			of(apps.Items[i].Name).app = &apps.Items[i]
		}
	}
	for i := range spokes.Items {
		if metav1.IsControlledBy(&spokes.Items[i], pool) {
			of(spokes.Items[i].Name).spoke = &spokes.Items[i]
		}
	}
	out := make([]*member, 0, len(byName))
	for _, m := range byName {
		if m.app != nil {
			m.index = poolmember.Index(m.app)
		}
		if m.index == nil && m.spoke != nil {
			m.index = poolmember.Index(m.spoke)
		}
		out = append(out, m)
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

// leaving says whether m is on its way out: it was picked, or a part of it went already.
func (m *member) leaving() bool { return poolmember.Leaving(m.app, m.spoke) }

func ready(sc *v1beta1.SpokeCluster) (bool, string) {
	switch {
	case sc.Status.Connection != v1beta1.ConnectionStateConnected:
		return false, "not connected"
	case sc.Spec.BlueprintRef == nil:
		return true, ""
	case sc.Status.Health == nil || sc.Status.Health.Status != v1beta1.SpokeHealthy:
		if h := sc.Status.Health; h != nil && h.Message != "" {
			return false, h.Message
		}
		return false, "blueprint not installed yet"
	}
	return true, ""
}

// advance takes m a step further, and says when nothing is left of it.
func (r *Reconciler) advance(ctx context.Context, pool *v1beta1.ClusterPool, has given, m *member) (bool, error) {
	if m.leaving() {
		m.phase = v1beta1.PoolMemberLeaving
		return r.remove(ctx, pool, m)
	}
	if m.spoke == nil {
		m.phase = v1beta1.PoolMemberCreating
		if m.outdated {
			// It would join as the template says now, and not as it was made.
			return false, r.leave(ctx, m)
		}
		if m.app.Status.Phase != common.ApplicationRunning {
			m.message = "Application " + m.name + " is " + string(cmp.Or(m.app.Status.Phase, common.ApplicationStarting))
			return false, nil
		}
		spoke, values, err := r.spokeOf(ctx, pool, has, m)
		if err != nil && has.held != "" {
			m.message = "waiting to join: " + has.held
			return false, nil
		}
		var wait waits
		if errors.As(err, &wait) {
			m.message = "waiting to join: " + wait.Error()
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if err := controllerutil.SetControllerReference(pool, spoke, r.Scheme()); err != nil {
			return false, err
		}
		if err := r.Create(ctx, spoke); err != nil {
			return false, without(values, err)
		}
		m.spoke = spoke
	}
	if m.app.Annotations[poolmember.AnnotationJoined] == "" {
		if err := r.annotate(ctx, m.app, poolmember.AnnotationJoined, "true"); err != nil {
			return false, err
		}
	}
	keeps := r.refresh(ctx, pool, has, m)
	ok, why := ready(m.spoke)
	if !ok && keeps != "" {
		why += "; " + keeps
	}
	if m.spoke.Annotations[v1beta1.AnnotationPoolMemberPlaced] == "" {
		m.phase, m.message = v1beta1.PoolMemberJoining, why
		if !ok {
			return false, nil
		}
		placed, err := r.place(ctx, pool, m)
		if err != nil || !placed {
			m.message = "ready, enabling Application scheduling"
			return false, err
		}
	}
	m.phase, m.message = v1beta1.PoolMemberReady, keeps
	if !ok {
		m.phase, m.message = v1beta1.PoolMemberNotReady, why
	}
	return false, nil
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
	record, err := r.record(ctx, m.name)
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
	if err := r.placeAgain(ctx, opened, func(app *v1beta1.Application) bool { return selects(app, record.Labels) }); err != nil {
		return false, err
	}
	return true, r.annotate(ctx, m.spoke, v1beta1.AnnotationPoolMemberPlaced, metav1.Now().UTC().Format(time.RFC3339))
}

// record is what cluster-gateway knows m by, read as topologies read it to select clusters.
func (r *Reconciler) record(ctx context.Context, name string) (*corev1.Secret, error) {
	s := &corev1.Secret{}
	err := r.Get(ctx, client.ObjectKey{Namespace: multicluster.ClusterGatewaySecretNamespace, Name: name}, s)
	if apierrors.IsNotFound(err) {
		return nil, nil
	}
	return s, err
}

// selects says whether a topology of app picks a cluster with these labels.
func selects(app *v1beta1.Application, of map[string]string) bool {
	for _, p := range app.Spec.Policies {
		if p.Type != v1alpha1.TopologyPolicyType || p.Properties == nil {
			continue
		}
		var place v1alpha1.Placement
		if json.Unmarshal(p.Properties.Raw, &place) == nil && place.ClusterLabelSelector != nil && labels.SelectorFromSet(place.ClusterLabelSelector).Matches(labels.Set(of)) {
			return true
		}
	}
	return false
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

// takeOff removes what the Application at key has on a cluster it is no longer placed on, once it has run since at, and
// says when that is gone. A run removes nothing itself: that takes a new generation or publishVersion.
func (r *Reconciler) takeOff(ctx context.Context, key client.ObjectKey, has []v1beta1.ManagedResource, at time.Time) (bool, error) {
	app := &v1beta1.Application{}
	if err := r.Get(ctx, key, app); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	run := app.Status.Workflow
	if app.DeletionTimestamp != nil || run == nil || !run.Finished || !startedSince(run, at) {
		return false, nil
	}
	gone, left := true, []*unstructured.Unstructured{}
	for _, mr := range has {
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

func startedSince(run *common.WorkflowStatus, at time.Time) bool { return run.StartTime.After(at) }

// placeAgain has the Applications which picks run their workflow, unless they have since at.
func (r *Reconciler) placeAgain(ctx context.Context, at time.Time, which func(*v1beta1.Application) bool) error {
	var apps v1beta1.ApplicationList
	if err := r.List(ctx, &apps); err != nil {
		return err
	}
	for i := range apps.Items {
		app := &apps.Items[i]
		if app.DeletionTimestamp != nil || !which(app) {
			continue
		}
		was := app.DeepCopy()
		if !runAgain(app, at) {
			continue
		}
		if err := r.Status().Patch(ctx, app, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{})); client.IgnoreNotFound(err) != nil {
			return fmt.Errorf("having Application %s/%s place again: %w", app.Namespace, app.Name, err)
		}
	}
	return nil
}

// runAgain has app's workflow run again, unless it has started since at, and says whether that changed app. A run that
// is not over is followed by another. This is all in its status, since a publishVersion would pin it.
func runAgain(app *v1beta1.Application, at time.Time) bool {
	run := app.Status.Workflow
	switch {
	case run == nil || startedSince(run, at):
		return false
	case run.Finished:
		app.Status.Workflow = nil
		return true
	case app.Status.WorkflowRestartScheduledAt == nil:
		app.Status.WorkflowRestartScheduledAt = ptr.To(metav1.Now())
		return true
	}
	return false
}

// stamp is when m came to what key marks, which is now if it has just done so.
func (r *Reconciler) stamp(ctx context.Context, m *member, key string) (time.Time, error) {
	if at, err := time.Parse(time.RFC3339, m.spoke.Annotations[key]); err == nil {
		return at, nil
	}
	now := r.clock().UTC().Truncate(time.Second)
	return now, r.annotate(ctx, m.spoke, key, now.Format(time.RFC3339))
}

// remove takes m out a step at a time: closed to Applications, left by them, detached, and its cluster deleted.
func (r *Reconciler) remove(ctx context.Context, pool *v1beta1.ClusterPool, m *member) (bool, error) {
	if sc := m.spoke; sc != nil {
		if sc.DeletionTimestamp != nil {
			m.message = "detaching the blueprint"
			return false, nil
		}
		drained, err := r.drain(ctx, pool, m)
		if err != nil || !drained {
			return false, err
		}
		if !clusterrequires.MayBreak(sc) {
			fleet, err := clusterrequires.Load(ctx, r.APIReader, pool.Namespace)
			if err != nil {
				return false, err
			}
			if broken := fleet.Broken(sc, "", ""); len(broken) > 0 {
				m.message = "waiting, still required by other clusters: " + clusterrequires.Says(broken)
				return false, nil
			}
		}
		m.message = "detaching the blueprint"
		return false, client.IgnoreNotFound(r.Delete(ctx, sc))
	}
	if m.app == nil {
		return true, nil
	}
	m.message = "deleting the cluster"
	if m.app.DeletionTimestamp == nil {
		return false, client.IgnoreNotFound(r.Delete(ctx, m.app))
	}
	return false, nil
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
		// Its Application went first, or it was marked by hand.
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
	if time.Since(since) > timeout {
		return true, nil
	}
	record, err := r.record(ctx, m.name)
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
	there, err := r.on(ctx, sc)
	if err != nil {
		return false, err
	}
	if err := r.placeAgain(ctx, closed, func(app *v1beta1.Application) bool { return there[client.ObjectKeyFromObject(app)] != nil }); err != nil {
		return false, err
	}
	var still []string
	for app, has := range there {
		gone, err := r.takeOff(ctx, app, has, closed)
		switch {
		case err != nil:
			still = append(still, app.String()+" ("+err.Error()+")")
		case !gone:
			still = append(still, app.String())
		}
	}
	slices.Sort(still)
	m.message = "moving Applications off: " + strings.Join(still, ", ")
	return len(still) == 0, nil
}

func (r *Reconciler) annotate(ctx context.Context, o client.Object, key, value string) error {
	return poolmember.Annotate(ctx, r.Client, o, key, value)
}

// leave marks m to go.
func (r *Reconciler) leave(ctx context.Context, m *member) error {
	m.phase, m.message = v1beta1.PoolMemberLeaving, ""
	return poolmember.Leave(ctx, r.Client, m.app, m.spoke)
}

// pick is which n of the members go: those not ready first, then the newest. One in a rollout stays until that is over, and
// one that another cluster relies on for as long as it does, unless the whole pool goes. Where too few may go, it says why.
func (r *Reconciler) pick(ctx context.Context, pool *v1beta1.ClusterPool, from []*member, n int, all bool) ([]*member, []string, error) {
	rank := map[v1beta1.ClusterPoolMemberPhase]int{v1beta1.PoolMemberCreating: 0, v1beta1.PoolMemberJoining: 1, v1beta1.PoolMemberNotReady: 2, v1beta1.PoolMemberReady: 3}
	from = slices.Clone(from)
	slices.SortStableFunc(from, func(a, b *member) int {
		return cmp.Or(cmp.Compare(rank[a.phase], rank[b.phase]), b.app.CreationTimestamp.Compare(a.app.CreationTimestamp.Time))
	})
	fleet := clusterrequires.Fleet{}
	if !all {
		var err error
		if fleet, err = clusterrequires.Load(ctx, r.APIReader, pool.Namespace); err != nil {
			return nil, nil, err
		}
	}
	var out []*member
	var busy, needed, stay []string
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
			if m.spoke != nil && !clusterrequires.MayBreak(m.spoke) {
				if by := fleet.Needed(m.spoke); len(by) > 0 {
					needed = append(needed, m.name+", as "+clusterrequires.Says(by))
					continue
				}
			}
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
	return out, stay, nil
}

// prefixLength is how long the part of a member's name before the random characters may be: the name goes into others,
// such as a namespace's.
const prefixLength = 40

// memberName is a name for a new member with this index. No name is used again.
func memberName(pool *v1beta1.ClusterPool, index int32) (string, error) {
	prefix := pool.Name
	if from := pool.Spec.Template.NamePrefix; from != "" {
		if err := evaluate(from, reads(pool, given{}, "", &index), &prefix); err != nil {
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

// evaluate works out the expressions in what is given, over context, into out.
func evaluate(given any, over map[string]any, out any) error {
	return evaluateWith(context.Background(), given, map[string]celengine.Resolver{propexpr.ContextIdent: celengine.Static(over)}, celengine.TreeOptions{}, out)
}

// evaluateWith works out the expressions in what is given, which may read what resolvers has, into out.
func evaluateWith(ctx context.Context, given any, resolvers map[string]celengine.Resolver, opts celengine.TreeOptions, out any) error {
	raw, err := json.Marshal(given)
	if err != nil {
		return err
	}
	plan, err := celexpr.Vela.PlanJSON(raw)
	if err != nil {
		return err
	}
	for _, root := range celexpr.Roots {
		if resolvers[root.Name] != nil || len(plan.Reads(root.Name)) == 0 {
			continue
		}
		if root.Name == propexpr.ComponentIdent {
			return errors.New("only spec.credential can read component")
		}
		return fmt.Errorf("an expression reads %s, and only context is there to be read", root.Name)
	}
	is, err := plan.Eval(ctx, resolvers, opts)
	if err != nil {
		return err
	}
	if raw, err = json.Marshal(is); err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

// parts are what of the template a member is made of.
type parts struct {
	Components []common.ApplicationComponent `json:"components"`
	Spec       v1beta1.SpokeClusterSpec      `json:"spec"`
}

// resolved is the template with its expressions worked out for a member, but for a credential that reads its components:
// that is left empty, and own says so.
func resolved(pool *v1beta1.ClusterPool, has given, name string, index *int32) (is parts, own bool, err error) {
	all, err := credentialReads(pool)
	if err != nil {
		return is, false, fmt.Errorf("the template: %w", err)
	}
	over, from := reads(pool, has, name, index), parts{pool.Spec.Template.Components, pool.Spec.Template.Spec}
	if len(all) > 0 {
		if err := credentialProblem(pool, over); err != nil {
			return is, true, fmt.Errorf("the template: %w", err)
		}
		from.Spec.Credential = v1beta1.CredentialSpec{}
	}
	from.Spec.Properties = nil
	if err := evaluate(from, over, &is); err != nil {
		return is, len(all) > 0, fmt.Errorf("the template: %w", err)
	}
	if is.Spec.Properties, err = propertiesOf(pool.Spec.Template.Spec.Properties, over); err != nil {
		return is, len(all) > 0, fmt.Errorf("the template: properties: %w", err)
	}
	return is, len(all) > 0, nil
}

// labelsOf are what both parts of a member are known by.
func labelsOf(pool *v1beta1.ClusterPool, index *int32) map[string]string {
	out := map[string]string{v1beta1.LabelClusterPool: pool.Name}
	if index != nil {
		out[v1beta1.LabelClusterPoolIndex] = strconv.Itoa(int(*index))
	}
	return out
}

// spokeOf is the SpokeCluster that has m join, with what its credential read of its components.
func (r *Reconciler) spokeOf(ctx context.Context, pool *v1beta1.ClusterPool, has given, m *member) (*v1beta1.SpokeCluster, []string, error) {
	is, own, err := resolved(pool, has, m.name, m.index)
	if err != nil {
		return nil, nil, err
	}
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: pool.Namespace, Name: m.name, Labels: map[string]string{}}, Spec: is.Spec}
	var values []string
	if own {
		var credential *v1beta1.CredentialSpec
		if credential, values, err = r.credentialOf(ctx, pool, has, m); err != nil {
			return nil, nil, err
		}
		mark, err := markOf(credential)
		if err != nil {
			return nil, nil, err
		}
		sc.Spec.Credential, sc.Annotations = *credential, map[string]string{annotationCredential: mark}
	}
	maps.Copy(sc.Labels, pool.Spec.Template.Labels)
	maps.Copy(sc.Labels, labelsOf(pool, m.index))
	return sc, values, nil
}

// create makes one more member than there are.
func (r *Reconciler) create(ctx context.Context, pool *v1beta1.ClusterPool, has given, members []*member) (*member, error) {
	index := free(members)
	name, err := memberName(pool, index)
	if err != nil {
		return nil, err
	}
	is, _, err := resolved(pool, has, name, &index)
	if err != nil {
		return nil, err
	}
	template, err := templateOf(pool)
	if err != nil {
		return nil, err
	}
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: pool.Namespace, Name: name, Labels: labelsOf(pool, &index),
		Annotations: map[string]string{v1beta1.AnnotationPoolMemberTemplate: template}},
		Spec: v1beta1.ApplicationSpec{Components: is.Components}}
	if has.mark != "" {
		app.Annotations[v1beta1.AnnotationPoolMemberValues] = has.mark
	}
	if len(has.shared) > 0 {
		app.Annotations[v1beta1.AnnotationPoolMemberShared] = strings.Join(has.shared, ",")
	}
	if err := controllerutil.SetControllerReference(pool, app, r.Scheme()); err != nil {
		return nil, err
	}
	return &member{name: name, index: &index, app: app, phase: v1beta1.PoolMemberCreating, shared: has.shared}, r.Create(ctx, app)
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

// SetupWithManager watches pools and the objects of their members.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).Named("clusterpool").
		// A pool's own status is no reason to look at it again: what it says of a refused member differs at every try.
		For(&v1beta1.ClusterPool{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Owns(&v1beta1.SpokeCluster{}).
		Owns(&v1beta1.Application{}).
		Complete(r)
}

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

package tenancy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apiserver/pkg/endpoints/request"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/util/workqueue"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/controller/priorityqueue"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/planes"
	"github.com/oam-dev/kubevela/pkg/utils/apply"
)

const (
	// setupResync is how often what drifted is put back, with nothing having changed on the hub.
	setupResync = 5 * time.Minute
	// setupRetry is how soon a plane that is not healthy yet is looked at again.
	setupRetry = 10 * time.Second
	// setupRetryMost is what that grows to while it stays as it is, so Tenants that are stuck leave room for the others.
	setupRetryMost = time.Minute
	// tenantsAtOnce bounds the Tenants worked on together.
	tenantsAtOnce = 4
	// unhealthyShown bounds the places a plane's status names.
	unhealthyShown = 10
)

// The reasons of a Tenant's BlueprintReady condition.
const (
	reasonRevisionMissing = "RevisionMissing"
	reasonValuesInvalid   = "ValuesInvalid"
	reasonPlaneConflict   = "PlaneConflict"
	reasonWaiting         = "Waiting"
	reasonPlaneUnhealthy  = "PlaneUnhealthy"
	reasonUnreachable     = "ClusterUnreachable"
)

// Setup sets up, for one Tenant at a time, what its blueprint's planes make for it and its own projects, and records it in
// a ResourceTracker of the Tenant's (KEP-2.36, Blueprints).
type Setup struct {
	Client client.Client
	// Clusters tells whether a cluster answers, sharing what the Tenant controller found.
	Clusters *Reconciler

	mu sync.Mutex
	// done is what was last applied for each Tenant, so an unchanged plane is not rendered or applied again.
	done map[string]*applied
}

// applied is what one Tenant had applied, by plane and place.
type applied struct {
	units map[string]*unit
	kept  time.Time
	// retry is how soon the Tenant was to be looked at again, for what was wrong with it then.
	retry time.Duration
	wrong string
}

// again is how soon to look again at a Tenant with something wrong: longer each time while nothing about it changes.
func (a *applied) again(was *applied, units []*unit) time.Duration {
	for _, u := range units {
		if !u.healthy {
			a.wrong += u.key() + " " + u.reason + " " + u.message + "\n"
		}
	}
	a.retry = setupRetry
	if was.retry > 0 && was.wrong == a.wrong {
		a.retry = min(2*was.retry, setupRetryMost)
	}
	return a.retry
}

// unit is a plane in one place.
type unit struct {
	plane tenancy.Plane
	place tenancy.PlanePlace
	// input tells whether anything it was rendered from has changed.
	input      string
	components []planes.Component
	// access lets the Tenant's own people read what the plane shows them in detail.
	access     []*unstructured.Unstructured
	warning    string
	dispatched map[string]bool

	reason, message string
	healthy         bool
}

func (u *unit) key() string {
	return u.plane.ID + "|" + string(u.place.Scope) + "|" + u.place.Project + "|" + u.place.String()
}

// objects are everything the unit makes, what lets it be read included.
func (u *unit) objects() []*unstructured.Unstructured {
	out := slices.Clone(u.access)
	for _, c := range u.components {
		out = append(out, c.Objects...)
	}
	return out
}

func (u *unit) fail(reason, message string) { u.reason, u.message = reason, message }

// tenantOwner is a Tenant as the owner of what its planes make.
type tenantOwner struct {
	*resourcetracker.Base
	trackers resourcetracker.Trackers
	// home is the plane's being applied: admission judges what it may make as that namespace's.
	home string
	// orphan leaves what is let go in place, and moving leaves it marked for the project's new Tenant to take.
	orphan, moving bool
}

// Namespace implements resourcetracker.Tracked.
func (o *tenantOwner) Namespace() string { return o.home }

// Orphaning implements resourcetracker.Tracked.
func (o *tenantOwner) Orphaning() bool { return o.orphan || o.moving }

// LoadTrackers implements resourcetracker.Tracked: every keeper shares the tracker read once.
func (o *tenantOwner) LoadTrackers(context.Context, client.Client) (resourcetracker.Trackers, error) {
	return o.trackers, nil
}

// Release implements resourcetracker.Tracked.
func (o *tenantOwner) Release(obj *unstructured.Unstructured) {
	o.Base.Release(obj)
	if o.moving {
		return
	}
	labels := obj.GetLabels()
	for _, l := range planeLabels {
		delete(labels, l)
	}
	obj.SetLabels(labels)
	leftBy(obj, o.Name())
}

// leftBy marks an object as what a Tenant's planes made and left, for them to take up again if they come to make it.
func leftBy(o client.Object, tenant string) {
	// An apply is skipped where this has not changed, and taking it up again has to write who owns it.
	labels := o.GetLabels()
	delete(labels, apply.LabelRenderHash)
	o.SetLabels(labels)
	notes := o.GetAnnotations()
	if notes == nil {
		notes = map[string]string{}
	}
	notes[tenancy.AnnotationLeftBy] = tenant
	o.SetAnnotations(notes)
}

var planeLabels = []string{tenancy.LabelPlane, tenancy.LabelScope, tenancy.LabelTenant, tenancy.LabelProject}

func setupOwner(t *v1alpha1.Tenant) *tenantOwner {
	// One tracker for as long as the Tenant follows a blueprint, so it has one generation: what is no longer wanted is
	// taken off it by name.
	return &tenantOwner{home: oam.SystemDefinitionNamespace, Base: resourcetracker.NewBase(resourcetracker.Owner{Kind: "Tenant",
		Namespace: tenancy.TenantNamespace(t.Name), Name: t.Name, UID: t.UID, Generation: 1})}
}

// asHome is ctx acting as whoever a plane's home acts as, or as the controller for the system namespace.
func asHome(ctx context.Context, home string) context.Context {
	if auth.ProjectIdentity != nil {
		if u, ok := auth.ProjectIdentity(ctx, home); ok {
			return request.WithUser(ctx, u)
		}
	}
	return ctx
}

// keep is a keeper that writes as whoever ctx carries, or as the controller.
func (r *Setup) keep(ctx context.Context, o *tenantOwner) (resourcekeeper.ResourceKeeper, error) {
	return resourcekeeper.New(ctx, r.Client, o, resourcekeeper.Policies{}, resourcekeeper.Options{Requester: func(ctx context.Context) context.Context { return ctx }})
}

// hubState is what every Tenant's setup is worked out from.
type hubState struct {
	tenants  map[string]*v1alpha1.Tenant
	projects []*v1alpha1.Project
	// hold is how the upgrade of the Tenant that is worked on stands.
	hold operation.Hold
}

func (r *Setup) load(ctx context.Context) (*hubState, error) {
	st := &hubState{tenants: map[string]*v1alpha1.Tenant{}}
	var tl v1alpha1.TenantList
	if err := r.Client.List(ctx, &tl); err != nil {
		return nil, err
	}
	for i := range tl.Items {
		st.tenants[tl.Items[i].Name] = &tl.Items[i]
	}
	if _, err := withoutRetired(ctx, r.Client, st.tenants); err != nil {
		return nil, err
	}
	var pl v1alpha1.ProjectList
	if err := r.Client.List(ctx, &pl); err != nil {
		return nil, err
	}
	for i := range pl.Items {
		st.projects = append(st.projects, &pl.Items[i])
	}
	slices.SortFunc(st.projects, func(a, b *v1alpha1.Project) int {
		return strings.Compare(tenancy.ProjectRef(a), tenancy.ProjectRef(b))
	})
	return st, nil
}

// movedTo reports whether the project in namespace left tenant for another, and the Project it is there once it holds
// the namespace.
func (st *hubState) movedTo(namespace, tenant string) (bool, *v1alpha1.Project) {
	left := false
	for _, p := range st.projects {
		if tenancy.ProjectNamespace(p) != namespace {
			continue
		}
		if tenancy.ProjectTenant(p) != tenant && p.DeletionTimestamp == nil && p.Status.Phase == v1alpha1.NamespaceReady {
			return true, p
		}
		left = left || tenancy.ProjectTenant(p) == tenant && p.Annotations[tenancy.AnnotationMovedTo] != ""
	}
	return left, nil
}

// Reconcile brings what the Tenant's planes make in step.
func (r *Setup) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	res, err := r.reconcile(ctx, req)
	if apierrors.IsConflict(err) {
		// The Tenant controller wrote the same Tenant or Project meanwhile.
		return reconcile.Result{RequeueAfter: time.Second}, nil
	}
	return res, err
}

func (r *Setup) reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	st, err := r.load(ctx)
	if err != nil {
		return reconcile.Result{}, err
	}
	t := st.tenants[req.Name]
	if t == nil {
		r.mu.Lock()
		delete(r.done, req.Name)
		r.mu.Unlock()
		return reconcile.Result{}, nil
	}
	def, err := tenancy.DefaultBlueprint(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	owner := setupOwner(t)
	if owner.trackers, err = owner.Base.LoadTrackers(ctx, r.Client); err != nil {
		return reconcile.Result{}, err
	}
	chain := roles.Chain(t.Name, st.tenants)
	f := tenancy.Follow(chain, def)
	if tenancy.Going(t) {
		f = nil
	}
	if f == nil && owner.trackers.Current == nil {
		return reconcile.Result{}, r.finish(ctx, st, t, nil, nil)
	}
	if t.DeletionTimestamp == nil && controllerutil.AddFinalizer(t, tenancy.SetupFinalizer) {
		if err := r.Client.Update(ctx, t); err != nil {
			return reconcile.Result{}, err
		}
	}
	if owner.trackers.Current == nil {
		if owner.trackers.Current, err = resourcetracker.CreateTracker(ctx, r.Client, owner, v1beta1.ResourceTrackerTypeVersioned); err != nil {
			return reconcile.Result{}, err
		}
	}

	was := r.last(t.Name)
	now := &applied{units: map[string]*unit{}, kept: was.kept}
	var units []*unit
	var status *v1alpha1.BlueprintStatus
	silent := &silence{r: r.Clusters, err: map[string]error{}}
	if f != nil {
		status = &v1alpha1.BlueprintStatus{Name: f.Ref.Name, Namespace: f.Ref.Namespace, From: f.From}
		pub, err := tenancy.LoadPublished(ctx, r.Client)
		if err != nil {
			return reconcile.Result{}, err
		}
		rev, err := pub.Blueprint(f.Ref)
		if err == nil {
			var on string
			if on, st.hold, err = r.follows(ctx, st, t, f, def, &pub, rev); err != nil {
				return reconcile.Result{}, err
			}
			ref := f.Ref
			ref.Revision = on
			rev, err = pub.Blueprint(ref)
		}
		if err != nil {
			if ofBlueprint(t, f.Ref) {
				status.Revision, status.Since = t.Status.Blueprint.Revision, t.Status.Blueprint.Since
			}
			// What it set up stays as it is.
			if err := r.stateKeep(ctx, owner, silent, now); err != nil {
				return reconcile.Result{}, err
			}
			r.remember(t.Name, &applied{units: was.units, kept: now.kept})
			return reconcile.Result{RequeueAfter: setupResync}, r.finish(ctx, st, t, status, &metav1.Condition{Reason: reasonRevisionMissing, Message: err.Error()})
		}
		status.Revision = rev.Name
		status.Since = sinceWhen(t, status)
		shared := t.Status.Namespace
		if shared == "" {
			shared = tenancy.TenantNamespace(t.Name)
		}
		all := pub.For(rev, f)
		places := tenancy.PlanePlaces(chain, f, st.projects, shared)
		people, err := r.people(ctx, st, t.Name)
		if err != nil {
			return reconcile.Result{}, err
		}
		units = r.render(ctx, all, places, was, people)
		conflicts(units)
		above := map[string]v1alpha1.PlaneStatus{}
		if top := st.tenants[f.Top]; f.Top != t.Name && top != nil && top.Status.Blueprint != nil && top.Status.Blueprint.Revision == rev.Name {
			for _, p := range top.Status.Blueprint.Planes {
				if p.Scope == v1alpha1.PlaneScopeTenant {
					above[p.Name] = p
				}
			}
		}
		if err := r.apply(ctx, owner, st, all, units, silent, f.Top != t.Name, above); err != nil {
			return reconcile.Result{}, err
		}
		for _, u := range units {
			now.units[u.key()] = u
		}
	}
	left, err := r.removeUnwanted(ctx, owner, st, t, units, silent)
	if err != nil {
		return reconcile.Result{}, err
	}
	if time.Since(was.kept) >= setupResync-time.Minute {
		if err := r.stateKeep(ctx, owner, silent, now); err != nil {
			return reconcile.Result{}, err
		}
	}
	r.remember(t.Name, now)
	if f == nil {
		if left {
			return reconcile.Result{RequeueAfter: setupRetry}, nil
		}
		if err := r.dropTracker(ctx, owner.trackers.Current); err != nil {
			return reconcile.Result{}, err
		}
		return reconcile.Result{}, r.finish(ctx, st, t, nil, nil)
	}
	status.Planes = planeStatuses(units)
	if err := r.projects(ctx, st, t, units, silent); err != nil {
		return reconcile.Result{}, err
	}
	problem := worst(units)
	if err := r.finish(ctx, st, t, status, problem); err != nil {
		return reconcile.Result{}, err
	}
	if problem != nil || left {
		return reconcile.Result{RequeueAfter: now.again(was, units)}, nil
	}
	if st.hold.Reason == tenancy.RemovalOperationRefused {
		// Nothing tells of what would let its Operation be started.
		return reconcile.Result{RequeueAfter: setupRetryMost}, nil
	}
	return reconcile.Result{RequeueAfter: setupResync}, nil
}

func (r *Setup) last(tenant string) *applied {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a := r.done[tenant]; a != nil {
		return a
	}
	return &applied{units: map[string]*unit{}}
}

func (r *Setup) remember(tenant string, a *applied) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.done == nil {
		r.done = map[string]*applied{}
	}
	r.done[tenant] = a
}

// silence remembers, for one pass, which clusters do not answer.
type silence struct {
	r   *Reconciler
	err map[string]error
	own map[string]bool
}

// ownTenants reports whether a cluster runs its own Tenants, asking it once a pass.
func (s *silence) ownTenants(ctx context.Context, cluster string) (bool, error) {
	if cluster == "" || cluster == multicluster.ClusterLocalName || s.r == nil {
		return false, nil
	}
	own, asked := s.own[cluster]
	if !asked {
		var err error
		if own, err = tenancy.RunsItsOwnTenants(multicluster.ContextWithClusterName(ctx, cluster), s.r.Client); err != nil {
			return false, fmt.Errorf("finding whether cluster %s runs its own Tenants: %w", cluster, err)
		}
		if s.own == nil {
			s.own = map[string]bool{}
		}
		s.own[cluster] = own
	}
	return own, nil
}

// withOwnTenants is a cluster u puts something on that runs its own Tenants, or "".
func (s *silence) withOwnTenants(ctx context.Context, u *unit) (string, error) {
	for _, o := range u.objects() {
		cluster := oam.GetCluster(o)
		if own, err := s.ownTenants(ctx, cluster); err != nil || own {
			return cluster, err
		}
	}
	return "", nil
}

func (s *silence) on(ctx context.Context, cluster string) error {
	if cluster == "" || cluster == multicluster.ClusterLocalName || s.r == nil {
		return nil
	}
	err, asked := s.err[cluster]
	if !asked {
		err = s.r.answers(multicluster.ContextWithClusterName(ctx, cluster), cluster)
		s.err[cluster] = err
	}
	return err
}

// render works out every plane in every place it covers, in the blueprint's order. What has not changed since it was
// rendered is taken as it was.
func (r *Setup) render(ctx context.Context, all []tenancy.Plane, places []tenancy.PlanePlace, was *applied, people map[string][]rbacv1.Subject) []*unit {
	var out []*unit
	for _, p := range all {
		for _, at := range places {
			u := &unit{plane: p, place: at, dispatched: map[string]bool{}}
			if p.Err != nil {
				if p.Revision != nil && p.Revision.Spec.Plane.Scopes.Get(at.Scope) == nil {
					continue
				}
				reason := reasonValuesInvalid
				if p.Revision == nil {
					reason = reasonRevisionMissing
				}
				u.fail(reason, p.Err.Error())
				out = append(out, u)
				continue
			}
			components, err := p.Components(at)
			if err == nil && len(components) == 0 {
				continue
			}
			out = append(out, u)
			if err != nil {
				u.fail(reasonValuesInvalid, err.Error())
				continue
			}
			input := []any{p.Revision.Name, p.Revision.UID, components, at}
			if slices.Contains(slices.Collect(maps.Values(p.Revision.Spec.Plane.Expose)), v1alpha1.PlaneDetail) {
				input = append(input, people[at.Project])
			}
			u.input = tenancy.SpecHash(input)
			if old := was.units[u.key()]; old != nil && old.input == u.input && old.components != nil {
				u.components, u.access, u.warning, u.dispatched = old.components, old.access, old.warning, maps.Clone(old.dispatched)
				continue
			}
			u.components, err = planes.Render(asHome(ctx, p.Home), r.Client, p.Home, p.Name, planes.Place{Cluster: at.Cluster, Namespace: at.Namespace, Elsewhere: at.Scope == v1alpha1.PlaneScopeTenant,
				SpokeClusters: at.Scope == v1alpha1.PlaneScopeProject && p.Home == oam.SystemDefinitionNamespace, Info: at.Info}, components)
			if err != nil {
				u.fail(reasonPlaneUnhealthy, err.Error())
				continue
			}
			for _, c := range u.components {
				for _, o := range c.Objects {
					labels := o.GetLabels()
					if labels == nil {
						labels = map[string]string{}
					}
					labels[tenancy.LabelPlane], labels[tenancy.LabelScope], labels[tenancy.LabelTenant] = p.ID, string(at.Scope), at.Info.Tenant.Name
					if at.Project != "" {
						labels[tenancy.LabelProject] = at.Project
					}
					o.SetLabels(labels)
					notes := o.GetAnnotations()
					if notes == nil {
						notes = map[string]string{}
					}
					notes[tenancy.AnnotationExpose] = string(p.Revision.Spec.Plane.Exposure(c.Name))
					o.SetAnnotations(notes)
				}
			}
			u.access, u.warning = r.detail(u, people[at.Project])
		}
	}
	return out
}

func objectKey(o *unstructured.Unstructured) string {
	gvk := o.GroupVersionKind()
	return strings.Join([]string{gvk.Group, gvk.Kind, oam.GetCluster(o), o.GetNamespace(), o.GetName()}, "/")
}

// conflicts gives an object two planes make to the one listed first, and says so of the other.
func conflicts(units []*unit) {
	by := map[string]*unit{}
	for _, u := range units {
		for _, c := range u.components {
			for _, o := range c.Objects {
				if first := by[objectKey(o)]; first != nil && first != u {
					u.fail(reasonPlaneConflict, fmt.Sprintf("plane %s makes the %s %s too", first.plane.Name, o.GetKind(), o.GetName()))
				}
			}
		}
		if u.reason != "" {
			continue
		}
		for _, c := range u.components {
			for _, o := range c.Objects {
				by[objectKey(o)] = u
			}
		}
	}
}

// apply sets each plane up in the places whose planes before it are healthy. A place that fails is left for the next pass
// and holds up no other.
func (r *Setup) apply(ctx context.Context, owner *tenantOwner, st *hubState, all []tenancy.Plane, units []*unit, silent *silence, hasTop bool, above map[string]v1alpha1.PlaneStatus) error {
	keeper, err := r.keep(ctx, owner)
	if err != nil {
		return err
	}
	byPlane := map[string][]*unit{}
	for _, u := range units {
		byPlane[u.plane.Name] = append(byPlane[u.plane.Name], u)
	}
	for _, p := range inOrder(all) {
		for _, u := range byPlane[p.Name] {
			if u.reason != "" {
				continue
			}
			if on := waitsFor(u, all, byPlane, hasTop, above); on != "" {
				u.fail(reasonWaiting, "waiting for plane "+on)
				continue
			}
			if err := silent.on(ctx, u.place.Cluster); err != nil {
				u.fail(reasonUnreachable, fmt.Sprintf("cluster %s %s", u.place.Cluster, err.Error()))
				continue
			}
			if cluster, err := silent.withOwnTenants(ctx, u); err != nil || cluster != "" {
				why := fmt.Sprintf("cluster %s runs its own Tenants, so nothing is set up on it from this hub", cluster)
				if err != nil {
					why = err.Error()
				}
				u.fail(reasonPlaneUnhealthy, why)
				continue
			}
			if err := r.applyUnit(ctx, keeper, owner, st, u); err != nil {
				var refused *resourcetracker.RecordRefusedError
				if errors.As(err, &refused) {
					return err
				}
				u.fail(reasonPlaneUnhealthy, err.Error())
			}
		}
	}
	return nil
}

// inOrder are the planes with each after those it depends on. The blueprint was checked to have no cycle.
func inOrder(all []tenancy.Plane) []tenancy.Plane {
	out, done := make([]tenancy.Plane, 0, len(all)), map[string]bool{}
	var visit func(p tenancy.Plane)
	visit = func(p tenancy.Plane) {
		if done[p.Name] {
			return
		}
		done[p.Name] = true
		for _, d := range p.DependsOn {
			if i := slices.IndexFunc(all, func(o tenancy.Plane) bool { return o.Name == d }); i >= 0 {
				visit(all[i])
			}
		}
		out = append(out, p)
	}
	for _, p := range all {
		visit(p)
	}
	return out
}

// waitsFor is the plane u waits for: one it depends on that is not healthy for its Tenant, its project, or at its place.
func waitsFor(u *unit, all []tenancy.Plane, byPlane map[string][]*unit, hasTop bool, above map[string]v1alpha1.PlaneStatus) string {
	for _, d := range u.plane.DependsOn {
		for _, o := range byPlane[d] {
			same := o.place.Scope == v1alpha1.PlaneScopeTenant ||
				o.place.Project == u.place.Project && (o.place.Scope == v1alpha1.PlaneScopeProject && u.place.Scope != v1alpha1.PlaneScopeTenant ||
					o.place.Scope == v1alpha1.PlaneScopeDestination && u.place.Scope == v1alpha1.PlaneScopeDestination && o.place.String() == u.place.String())
			if same && !o.healthy {
				return d
			}
		}
		// What is set up once for the Tenant above is that Tenant's to say.
		i := slices.IndexFunc(all, func(p tenancy.Plane) bool { return p.Name == d })
		if hasTop && i >= 0 && all[i].Revision != nil && all[i].Revision.Spec.Plane.Scopes.Tenant != nil {
			if s, ok := above[d]; !ok || s.Healthy < s.Places {
				return d
			}
		}
	}
	return ""
}

// applyUnit applies the unit's components in dependsOn order and judges their health.
func (r *Setup) applyUnit(ctx context.Context, keeper resourcekeeper.ResourceKeeper, owner *tenantOwner, st *hubState, u *unit) error {
	if u.place.Scope == v1alpha1.PlaneScopeDestination {
		m := tenancy.Membership{}
		for _, p := range st.projects {
			if tenancy.ProjectNamespace(p) == u.place.Project && tenancy.ProjectTenant(p) == u.place.Info.Tenant.Name {
				m.Project = p
			}
		}
		if m.Project == nil {
			return nil
		}
		if err := tenancy.MakeDestination(ctx, r.Client, m, u.place.Cluster, u.place.Namespace); err != nil {
			return err
		}
	}
	owner.home = u.plane.Home
	defer func() { owner.home = oam.SystemDefinitionNamespace }()
	healthy, message := map[string]bool{}, ""
	for progress := true; progress; {
		progress = false
		for _, c := range u.components {
			if _, seen := healthy[c.Name]; seen || slices.ContainsFunc(c.DependsOn, func(d string) bool { return !healthy[d] }) {
				continue
			}
			progress = true
			if !u.dispatched[c.Name] {
				objects := make([]*unstructured.Unstructured, len(c.Objects))
				for i, o := range c.Objects {
					objects[i] = o.DeepCopy()
				}
				if err := keeper.Dispatch(asHome(ctx, u.plane.Home), objects, []apply.ApplyOption{apply.TakeOverIf(leftBehind(u))}); err != nil {
					return fmt.Errorf("component %s: %w", c.Name, err)
				}
				u.dispatched[c.Name] = true
			}
			ok, msg, err := c.Health(ctx, r.Client)
			if err != nil {
				ok, msg = false, err.Error()
				// Something gone is applied again on the next pass.
				u.dispatched[c.Name] = false
			}
			healthy[c.Name] = ok
			if !ok && message == "" {
				message = "component " + c.Name
				if msg != "" {
					message += ": " + msg
				}
			}
		}
	}
	// Whoever may read them is let in by KubeVela, whatever the plane's home may do.
	owner.home = oam.SystemDefinitionNamespace
	if len(u.access) > 0 && !u.dispatched[accessPart] {
		objects := make([]*unstructured.Unstructured, len(u.access))
		for i, o := range u.access {
			objects[i] = o.DeepCopy()
		}
		if err := keeper.Dispatch(ctx, objects, []apply.ApplyOption{apply.TakeOverIf(leftBehind(u))}); err != nil {
			return fmt.Errorf("letting people read what it shows: %w", err)
		}
		u.dispatched[accessPart] = true
	}
	for _, c := range u.components {
		if !healthy[c.Name] {
			if message == "" {
				message = "component " + c.Name + " waits for " + strings.Join(c.DependsOn, ", ")
			}
			u.fail(reasonPlaneUnhealthy, message)
			return nil
		}
	}
	u.healthy = true
	return nil
}

// leftBehind accepts an object nobody owns that a plane made for the same project, which only the Tenant it moved from
// leaves so.
func leftBehind(u *unit) func(client.Object) bool {
	return func(o client.Object) bool {
		l := o.GetLabels()
		if resourcetracker.HasAnyOwnerLabel(l) {
			return false
		}
		return o.GetAnnotations()[tenancy.AnnotationLeftBy] == u.place.Info.Tenant.Name ||
			u.place.Project != "" && l[tenancy.LabelPlane] != "" && l[tenancy.LabelProject] == u.place.Project
	}
}

// madeFor identifies what a plane made an object for. Only at a destination does where it is say so.
func madeFor(plane, scope, project, cluster, namespace string) string {
	if scope != string(v1alpha1.PlaneScopeDestination) {
		cluster, namespace = "", ""
	}
	return strings.Join([]string{plane, scope, project, cluster, namespace}, "|")
}

// forgotten reports a cluster the hub no longer has. The cluster's own error does not always say so.
func (r *Setup) forgotten(ctx context.Context, cluster string) bool {
	_, err := multicluster.GetVirtualCluster(ctx, r.Client, cluster)
	return err != nil && multicluster.IsClusterNotExists(err)
}

// removeUnwanted takes off the tracker what no plane makes any more, deleting it or letting it go. What a plane that could
// not be worked out made stays, and so does what is on a cluster that does not answer. It reports whether any is left to do.
func (r *Setup) removeUnwanted(ctx context.Context, owner *tenantOwner, st *hubState, t *v1alpha1.Tenant, units []*unit, silent *silence) (bool, error) {
	wanted, unsure := map[string]bool{}, map[string]bool{}
	for _, u := range units {
		if u.components == nil || u.reason == reasonPlaneConflict {
			at := u.place
			unsure[madeFor(u.plane.ID, string(at.Scope), at.Project, at.Cluster, at.Namespace)] = true
			// A cluster-scoped object does not say which env it was made for.
			unsure[madeFor(u.plane.ID, string(at.Scope), at.Project, at.Cluster, "")] = true
			continue
		}
		for _, o := range u.objects() {
			wanted[objectKey(o)] = true
		}
	}
	held, err := r.heldForApplications(ctx, st, t)
	if err != nil {
		return true, err
	}
	rt, left := owner.trackers.Current, false
	// What is dealt with comes off the tracker, in one write: a record left there marked deleted would have what was let go
	// deleted. One that is not written off is found let go, or gone, on the next pass.
	var dealtWith []*unstructured.Unstructured
	err = func() error {
		released := map[string][]v1alpha1.ObjectRef{}
		// going are the projects a cluster of which is still being removed. What else was made for one waits for that.
		going := map[string]bool{}
		for _, mr := range clustersFirst(rt.Spec.ManagedResources) {
			rec, err := mr.ToUnstructuredWithData()
			if err != nil {
				rec = mr.ToUnstructured()
			}
			oam.SetCluster(rec, mr.Cluster)
			labels := rec.GetLabels()
			if wanted[objectKey(rec)] || unsure[madeFor(labels[tenancy.LabelPlane], labels[tenancy.LabelScope], labels[tenancy.LabelProject], mr.Cluster, mr.Namespace)] {
				continue
			}
			if held[labels[tenancy.LabelProject]] || going[labels[tenancy.LabelProject]] && !isAccess(rec) {
				left = true
				continue
			}
			if err := silent.on(ctx, mr.Cluster); err != nil && r.forgotten(ctx, mr.Cluster) {
				// Nothing there can be reached again, as an Application's collection has it too.
				dealtWith = append(dealtWith, rec)
				continue
			} else if err != nil {
				left = true
				continue
			}
			if own, err := silent.ownTenants(ctx, mr.Cluster); err != nil {
				return err
			} else if own {
				dealtWith = append(dealtWith, rec)
				continue
			}
			owner.orphan, owner.moving = t.DeletionPolicyOrDefault() != v1alpha1.DeletionPolicyDelete, false
			if project := labels[tenancy.LabelProject]; project != "" {
				moved, to := st.movedTo(project, t.Name)
				if moved && to == nil {
					left = true
					continue
				}
				owner.moving = moved
			}
			if isAccess(rec) {
				// Leaving what a plane made behind does not leave the right to read it.
				owner.orphan, owner.moving = false, false
			}
			cctx := multicluster.ContextWithClusterName(ctx, mr.Cluster)
			live := &unstructured.Unstructured{}
			live.SetGroupVersionKind(rec.GroupVersionKind())
			err = r.Client.Get(cctx, client.ObjectKey{Namespace: mr.Namespace, Name: mr.Name}, live)
			if client.IgnoreNotFound(err) != nil && !meta.IsNoMatchError(err) {
				return err
			}
			if err == nil && resourcekeeper.IsResourceManaged(live, owner) {
				if isSpokeCluster(mr) && !owner.Orphaning() {
					left, going[labels[tenancy.LabelProject]] = true, true
					if live.GetDeletionTimestamp() == nil {
						if err := resourcekeeper.DeleteManagedResource(ctx, r.Client, mr, live, owner, nil); err != nil {
							return err
						}
					}
					// It stays on the tracker until it is gone.
					continue
				}
				if owner.moving {
					project := labels[tenancy.LabelProject]
					released[project] = append(released[project], v1alpha1.ObjectRef{Cluster: mr.Cluster, APIVersion: mr.APIVersion, Kind: mr.Kind, Namespace: mr.Namespace, Name: mr.Name})
					if err := r.noteReleased(ctx, st, project, t.Name, released[project]); err != nil {
						return err
					}
				}
				if err := resourcekeeper.DeleteManagedResource(ctx, r.Client, mr, live, owner, nil); err != nil {
					return err
				}
			}
			dealtWith = append(dealtWith, rec)
		}
		return nil
	}()
	if err := errors.Join(err, resourcetracker.Forget(ctx, r.Client, rt, dealtWith)); err != nil {
		return true, err
	}
	return left, nil
}

// noteReleased writes on the project, where it is now, what its old Tenant's planes made for it.
func (r *Setup) noteReleased(ctx context.Context, st *hubState, namespace, from string, refs []v1alpha1.ObjectRef) error {
	_, p := st.movedTo(namespace, from)
	if p == nil {
		return nil
	}
	have := releasedOn(p)
	for _, ref := range refs {
		if !slices.Contains(have, ref) {
			have = append(have, ref)
		}
	}
	return r.writeReleased(ctx, p, have)
}

func releasedOn(p *v1alpha1.Project) []v1alpha1.ObjectRef {
	var out []v1alpha1.ObjectRef
	_ = json.Unmarshal([]byte(p.Annotations[tenancy.AnnotationReleased]), &out)
	return out
}

func (r *Setup) writeReleased(ctx context.Context, p *v1alpha1.Project, refs []v1alpha1.ObjectRef) error {
	want := ""
	if len(refs) > 0 {
		raw, err := json.Marshal(refs)
		if err != nil {
			return err
		}
		want = string(raw)
	}
	if p.Annotations[tenancy.AnnotationReleased] == want {
		return nil
	}
	patch := client.MergeFrom(p.DeepCopy())
	if want == "" {
		delete(p.Annotations, tenancy.AnnotationReleased)
	} else {
		metav1.SetMetaDataAnnotation(&p.ObjectMeta, tenancy.AnnotationReleased, want)
	}
	return client.IgnoreNotFound(r.Client.Patch(ctx, p, patch))
}

// stateKeep puts back what drifted from the tracker, on the clusters that answer. What it re-applies is what the plane's
// home was let apply.
func (r *Setup) stateKeep(ctx context.Context, owner *tenantOwner, silent *silence, now *applied) error {
	view := *owner
	view.trackers.Current = owner.trackers.Current.DeepCopy()
	view.trackers.Current.Spec.ManagedResources = slices.DeleteFunc(view.trackers.Current.Spec.ManagedResources, func(mr v1beta1.ManagedResource) bool {
		return silent.on(ctx, mr.Cluster) != nil
	})
	keeper, err := r.keep(ctx, &view)
	if err != nil {
		return err
	}
	kctx, cancel := context.WithTimeout(ctx, clusterSync)
	defer cancel()
	// What cannot be put back shows as the plane's health.
	_ = keeper.StateKeep(kctx)
	now.kept = time.Now()
	return nil
}

func (r *Setup) dropTracker(ctx context.Context, rt *v1beta1.ResourceTracker) error {
	if rt == nil {
		return nil
	}
	if controllerutil.RemoveFinalizer(rt, resourcetracker.Finalizer) {
		if err := r.Client.Update(ctx, rt); err != nil {
			return client.IgnoreNotFound(err)
		}
	}
	return client.IgnoreNotFound(r.Client.Delete(ctx, rt))
}

func planeStatuses(units []*unit) []v1alpha1.PlaneStatus {
	var out []v1alpha1.PlaneStatus
	at := map[string]int{}
	for _, u := range units {
		k := u.plane.Name + "|" + string(u.place.Scope)
		i, ok := at[k]
		if !ok {
			i = len(out)
			at[k] = i
			s := v1alpha1.PlaneStatus{Name: u.plane.Name, Scope: u.place.Scope}
			if u.plane.Revision != nil {
				s.Revision = u.plane.Revision.Name
				s.Hidden = !u.plane.Revision.Spec.Plane.Shows(u.place.Scope)
			}
			out = append(out, s)
		}
		if out[i].Warning == "" {
			out[i].Warning = u.warning
		}
		out[i].Places++
		switch {
		case u.healthy:
			out[i].Healthy++
		case len(out[i].Unhealthy) < unhealthyShown:
			out[i].Unhealthy = append(out[i].Unhealthy, v1alpha1.UnhealthyPlace{Place: u.place.String(), Message: u.message})
		}
	}
	return out
}

// worst is what the condition says: the first plane with a problem of its own, before those that only wait for it.
func worst(units []*unit) *metav1.Condition {
	var out *metav1.Condition
	for _, u := range units {
		if u.reason == "" || out != nil && (out.Reason != reasonWaiting || u.reason == reasonWaiting) {
			continue
		}
		out = &metav1.Condition{Reason: u.reason, Message: fmt.Sprintf("plane %s at %s: %s", u.plane.Name, u.place, u.message)}
	}
	return out
}

// projects says on each of the Tenant's projects which places are set up, and what a move left behind once the new planes
// are in place.
func (r *Setup) projects(ctx context.Context, st *hubState, t *v1alpha1.Tenant, units []*unit, silent *silence) error {
	for _, p := range st.projects {
		if tenancy.ProjectTenant(p) != t.Name || tenancy.Going(p) || p.Status.Phase != v1alpha1.NamespaceReady {
			continue
		}
		ns := tenancy.ProjectNamespace(p)
		own := multicluster.ClusterLocalName + "/" + ns
		places := append([]string{own}, p.Status.Destinations...)
		pending, settled, wanted := map[string]bool{}, true, map[string]bool{}
		for _, u := range units {
			if u.place.Project != ns {
				continue
			}
			if !u.healthy {
				pending[u.place.String()], settled = true, false
			}
			for _, o := range u.objects() {
				wanted[objectKey(o)] = true
			}
		}
		next := p.Status.DeepCopy()
		next.SetUp = nil
		for _, at := range places {
			if (!pending[at] || slices.Contains(p.Status.SetUp, at)) && !slices.Contains(next.SetUp, at) {
				next.SetUp = append(next.SetUp, at)
			}
		}
		slices.Sort(next.SetUp)
		if released := releasedOn(p); settled && len(released) > 0 {
			left, waiting := []v1alpha1.ObjectRef{}, false
			for _, ref := range released {
				o := &unstructured.Unstructured{}
				o.SetAPIVersion(ref.APIVersion)
				o.SetKind(ref.Kind)
				o.SetNamespace(ref.Namespace)
				o.SetName(ref.Name)
				oam.SetCluster(o, ref.Cluster)
				if wanted[objectKey(o)] {
					continue
				}
				if silent.on(ctx, ref.Cluster) != nil {
					waiting = true
					continue
				}
				if err := r.unmark(ctx, o, ref.Cluster, t.Name); err != nil {
					return err
				}
				left = append(left, ref)
			}
			if !waiting {
				next.LeftByMove = left
				if err := r.writeReleased(ctx, p, nil); err != nil {
					return err
				}
			}
		}
		if equality.Semantic.DeepEqual(&p.Status, next) {
			continue
		}
		// A patch of what is only written here, since the Tenant controller writes the rest.
		patch := client.MergeFrom(p.DeepCopy())
		p.Status = *next
		if err := r.Client.Status().Patch(ctx, p, patch); client.IgnoreNotFound(err) != nil {
			return err
		}
	}
	return nil
}

// unmark takes the plane's labels off an object a move left behind, so a Tenant admin may keep or remove it.
func (r *Setup) unmark(ctx context.Context, o *unstructured.Unstructured, cluster, tenant string) error {
	cctx := multicluster.ContextWithClusterName(ctx, cluster)
	live := &unstructured.Unstructured{}
	live.SetGroupVersionKind(o.GroupVersionKind())
	if err := r.Client.Get(cctx, client.ObjectKeyFromObject(o), live); err != nil {
		return client.IgnoreNotFound(err)
	}
	labels := live.GetLabels()
	if labels[tenancy.LabelPlane] == "" || resourcetracker.HasAnyOwnerLabel(labels) {
		return nil
	}
	patch := client.MergeFrom(live.DeepCopy())
	for _, l := range planeLabels {
		delete(labels, l)
	}
	live.SetLabels(labels)
	leftBy(live, tenant)
	return client.IgnoreNotFound(r.Client.Patch(cctx, live, patch))
}

// finish writes the Tenant's status, and lets the Tenant go once nothing of its planes is left.
func (r *Setup) finish(ctx context.Context, st *hubState, t *v1alpha1.Tenant, status *v1alpha1.BlueprintStatus, problem *metav1.Condition) error {
	if status == nil {
		if controllerutil.RemoveFinalizer(t, tenancy.SetupFinalizer) {
			if err := r.Client.Update(ctx, t); err != nil {
				return client.IgnoreNotFound(err)
			}
		}
		if tenancy.Going(t) {
			return nil
		}
		for _, p := range st.projects {
			if tenancy.ProjectTenant(p) != t.Name || p.Status.SetUp == nil || tenancy.Going(p) {
				continue
			}
			patch := client.MergeFrom(p.DeepCopy())
			p.Status.SetUp = nil
			if err := r.Client.Status().Patch(ctx, p, patch); client.IgnoreNotFound(err) != nil {
				return err
			}
		}
	}
	next := t.Status.DeepCopy()
	next.Blueprint = status
	if status == nil {
		meta.RemoveStatusCondition(&next.Conditions, "BlueprintReady")
	} else {
		cond := metav1.Condition{Type: "BlueprintReady", Status: metav1.ConditionTrue, Reason: "Healthy", ObservedGeneration: t.Generation}
		if problem != nil {
			cond.Status, cond.Reason, cond.Message = metav1.ConditionFalse, problem.Reason, problem.Message
		}
		meta.SetStatusCondition(&next.Conditions, cond)
	}
	if st.hold.Held {
		meta.SetStatusCondition(&next.Conditions, metav1.Condition{Type: operation.ConditionUpgradeHeld, Status: metav1.ConditionTrue, Reason: st.hold.Reason, Message: st.hold.Message, ObservedGeneration: t.Generation})
	} else {
		meta.RemoveStatusCondition(&next.Conditions, operation.ConditionUpgradeHeld)
	}
	if equality.Semantic.DeepEqual(&t.Status, next) {
		return nil
	}
	t.Status = *next
	return client.IgnoreNotFound(r.Client.Status().Update(ctx, t))
}

// whenSpecChanges passes what someone wrote, and not a status.
var whenSpecChanges = builder.WithPredicates(predicate.Or(predicate.GenerationChangedPredicate{}, predicate.AnnotationChangedPredicate{}))

var theTenancyConfig = builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool {
	return o.GetName() == tenancy.ConfigName && o.GetNamespace() == oam.SystemDefinitionNamespace
}))

// setsUp reports a Project update that changes what is set up for it.
func setsUp(e event.UpdateEvent) bool {
	a, ok := e.ObjectOld.(*v1alpha1.Project)
	b, both := e.ObjectNew.(*v1alpha1.Project)
	return !ok || !both || a.Generation != b.Generation || a.Status.Phase != b.Status.Phase || !maps.Equal(a.Annotations, b.Annotations) ||
		(a.DeletionTimestamp == nil) != (b.DeletionTimestamp == nil) || tenancy.Going(a) != tenancy.Going(b) ||
		!slices.Equal(a.Status.Destinations, b.Status.Destinations) || !equality.Semantic.DeepEqual(a.Status.Environments, b.Status.Environments)
}

// behind enqueues a change that is every Tenant's after what is there for one of them, so a new Tenant or project does not
// wait for a blueprint to have gone out to the rest.
func behind(all func(context.Context) []reconcile.Request) handler.EventHandler {
	add := func(ctx context.Context, q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
		requests := all(ctx)
		if pq, ok := q.(priorityqueue.PriorityQueue[reconcile.Request]); ok {
			pq.AddWithOpts(priorityqueue.AddOpts{Priority: ptr.To(handler.LowPriority)}, requests...)
			return
		}
		for _, r := range requests {
			q.Add(r)
		}
	}
	type queue = workqueue.TypedRateLimitingInterface[reconcile.Request]
	return handler.Funcs{
		CreateFunc:  func(ctx context.Context, _ event.CreateEvent, q queue) { add(ctx, q) },
		UpdateFunc:  func(ctx context.Context, _ event.UpdateEvent, q queue) { add(ctx, q) },
		DeleteFunc:  func(ctx context.Context, _ event.DeleteEvent, q queue) { add(ctx, q) },
		GenericFunc: func(ctx context.Context, _ event.GenericEvent, q queue) { add(ctx, q) },
	}
}

// SetupWithManager watches what each Tenant's setup is worked out from.
func (r *Setup) SetupWithManager(mgr ctrl.Manager) error {
	below := func(ctx context.Context, name string) []reconcile.Request {
		var list v1alpha1.TenantList
		if err := r.Client.List(ctx, &list); err != nil {
			return []reconcile.Request{{NamespacedName: client.ObjectKey{Name: name}}}
		}
		tenants := map[string]*v1alpha1.Tenant{}
		for i := range list.Items {
			tenants[list.Items[i].Name] = &list.Items[i]
		}
		out := []reconcile.Request{{NamespacedName: client.ObjectKey{Name: name}}}
		for n := range tenants {
			if n != name && slices.ContainsFunc(roles.Chain(n, tenants), func(t *v1alpha1.Tenant) bool { return name == "" || t.Name == name }) {
				out = append(out, reconcile.Request{NamespacedName: client.ObjectKey{Name: n}})
			}
		}
		if name == "" {
			out = out[1:]
		}
		return out
	}
	everyone := behind(func(ctx context.Context) []reconcile.Request { return below(ctx, "") })
	tenantChanged := predicate.Funcs{UpdateFunc: func(e event.UpdateEvent) bool {
		a, b := e.ObjectOld.(*v1alpha1.Tenant), e.ObjectNew.(*v1alpha1.Tenant)
		return a.Generation != b.Generation || a.Status.Namespace != b.Status.Namespace || tenancy.Going(a) != tenancy.Going(b) ||
			a.Annotations[tenancy.AnnotationRestartUpgrade] != b.Annotations[tenancy.AnnotationRestartUpgrade] || !equality.Semantic.DeepEqual(a.Status.Blueprint, b.Status.Blueprint)
	}}
	b := ctrl.NewControllerManagedBy(mgr).Named("tenancy-setup")
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		b = b.Watches(&v2alpha1.Operation{}, handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request { return below(ctx, upgradesTenant(o)) }),
			builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool { return upgradesTenant(o) != "" })))
	}
	return b.
		WithOptions(controller.Options{MaxConcurrentReconciles: tenantsAtOnce, RateLimiter: workqueue.NewTypedItemExponentialFailureRateLimiter[reconcile.Request](time.Second, setupResync)}).
		Watches(&v1alpha1.Tenant{}, handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request { return below(ctx, o.GetName()) }), builder.WithPredicates(tenantChanged)).
		Watches(&v1alpha1.Project{}, handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
			p, ok := o.(*v1alpha1.Project)
			if !ok {
				return nil
			}
			out := []reconcile.Request{{NamespacedName: client.ObjectKey{Name: tenancy.ProjectTenant(p)}}}
			if from := p.Annotations[tenancy.AnnotationMovedFrom]; from != "" {
				out = append(out, reconcile.Request{NamespacedName: client.ObjectKey{Name: from}})
			}
			return out
		}), builder.WithPredicates(predicate.Funcs{UpdateFunc: setsUp})).
		// What planes made for a project being removed waits for its Applications.
		Watches(&v1beta1.Application{}, handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
			p, err := goneFrom(ctx, r.Client, o)
			if err != nil || p == nil {
				return nil
			}
			return []reconcile.Request{{NamespacedName: client.ObjectKey{Name: tenancy.ProjectTenant(p)}}}
		}), builder.WithPredicates(goes)).
		// Who is in a project, which the Tenant controller writes as its bindings, is who is shown what a plane made for it.
		Watches(&rbacv1.RoleBinding{}, handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
			var p v1alpha1.ProjectList
			if err := r.Client.List(ctx, &p); err != nil {
				return nil
			}
			for i := range p.Items {
				if tenancy.ProjectNamespace(&p.Items[i]) == o.GetNamespace() {
					return []reconcile.Request{{NamespacedName: client.ObjectKey{Name: tenancy.ProjectTenant(&p.Items[i])}}}
				}
			}
			return nil
		}), builder.WithPredicates(predicate.NewPredicateFuncs(isPeople))).
		Watches(&v1alpha1.TenantPlaneRevision{}, everyone, whenSpecChanges).
		Watches(&v1alpha1.TenantBlueprintRevision{}, everyone, whenSpecChanges).
		Watches(&configv1alpha1.Config{}, everyone, theTenancyConfig).
		Complete(r)
}

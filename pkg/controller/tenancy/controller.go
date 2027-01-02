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

// Package tenancy holds the Tenant controller (KEP-2.36, KEP-2.37): project namespaces and identities, people's
// and projects' bindings, ceilings, moves and retirement.
package tenancy

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	authnv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/onclusters"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var everything = reconcile.Request{NamespacedName: types.NamespacedName{Name: "tenancy"}}

// Reconciler is the Tenant controller.
type Reconciler struct {
	Client client.Client
	// Exempt are the usernames the admission policies let past: the controller's own and Kubernetes' controllers.
	// Empty writes no policies.
	Exempt []string
	// Spokes writes env bindings on joined clusters through the gateway.
	Spokes bool
	// Operations watches KEP-2.15 OperationTemplates; off where their CRD is absent.
	Operations bool
	// Config is the access-roles Config, shared with vela-access; parity when nil.
	Config *velaaccess.ConfigSource

	silent silentClusters
}

// Reconcile implements reconcile.Reconciler.
func (r *Reconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	if err := r.ensureShipped(ctx); err != nil {
		return reconcile.Result{}, err
	}
	if err := r.ensurePlatform(ctx); err != nil {
		return reconcile.Result{}, err
	}
	if len(r.Exempt) > 0 {
		if err := r.ensurePolicies(ctx); err != nil {
			return reconcile.Result{}, err
		}
	}
	st, err := r.load(ctx)
	if err != nil {
		return reconcile.Result{}, err
	}
	if err := r.decideRemovals(ctx, st); err != nil {
		return reconcile.Result{}, err
	}
	if err := r.finalize(ctx, st); err != nil {
		return reconcile.Result{}, err
	}
	if err := r.holdNames(ctx, st); err != nil {
		return reconcile.Result{}, err
	}
	if err := r.tenantNamespaces(ctx, st); err != nil {
		return reconcile.Result{}, err
	}
	shared, unclaimed, err := r.claimShared(ctx, st)
	if err != nil {
		return reconcile.Result{}, err
	}
	// Namespaces first: a project is bound only once its namespace is the controller's.
	phase := map[string]v1alpha1.NamespacePhase{}
	why := map[string]string{}
	bound := map[string][]string{}
	final := map[string][]string{}
	nsLabels := map[string]map[string]string{}
	var moving []string
	for _, name := range keys(st.projects) {
		p := st.projects[name]
		if tenancy.Going(p) && !st.ending[name] {
			continue
		}
		ph, msg, lbls, err := r.namespaceOf(ctx, p, st)
		if err != nil {
			return reconcile.Result{}, err
		}
		nsLabels[name] = lbls
		for _, e := range p.Spec.Environments {
			if e.Namespace == "" {
				continue
			}
			ns := &corev1.Namespace{}
			if err := r.Client.Get(ctx, client.ObjectKey{Name: e.Namespace}, ns); client.IgnoreNotFound(err) != nil {
				return reconcile.Result{}, err
			}
			nsLabels[e.Namespace] = ns.Labels
		}
		phase[name], why[name] = ph, msg
		if ph != v1alpha1.NamespaceReady {
			continue
		}
		final[name] = []string{tenancy.ProjectTenant(p)}
		bound[name] = final[name]
		if in, ok := st.moves[name]; ok {
			bound[name] = []string{tenancy.ProjectTenant(p), tenancy.ProjectTenant(in)}
			final[name] = []string{tenancy.ProjectTenant(in)}
			moving = append(moving, name)
		}
	}
	cfg := roles.Parity()
	if r.Config != nil {
		if cfg, err = r.Config.Get(ctx); err != nil {
			return reconcile.Result{}, err
		}
	}
	planned := map[string]*v1alpha1.Project{}
	for k, p := range st.projects {
		planned[k] = p
	}
	for k, in := range st.moves {
		planned[k] = in
	}
	connections, platformRules, err := tenancy.PlatformConfigs(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	clusterScoped, err := tenancy.ClusterScopedRules(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	kinds, unread := r.kinds(ctx, st.clusters, clusterScoped)
	if err := unread[multicluster.ClusterLocalName]; err != nil {
		return reconcile.Result{}, err
	}
	definitions, err := tenancy.LocalDefinitions(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	state := tenancy.State{LocalDefinitions: definitions, Tenants: st.tenants, Projects: planned, Clusters: st.clusters, Roles: st.lookup, Bound: bound, SharedNamespaces: shared, Config: cfg,
		AccessRoles: st.accessRoles, NamespaceLabels: nsLabels, Connections: connections, PlatformRules: platformRules, ClusterScopedRules: clusterScoped, Kinds: kinds, Names: r.names(ctx)}
	if len(moving) > 0 {
		moving = st.fitting(state, moving, final)
	}
	if len(moving) > 0 {
		// Make before break: both Tenants' people are bound, then the label moves, then the old Project goes.
		state.Environments = st.movingEnvironments()
		if err := r.apply(ctx, tenancy.Compute(state)); err != nil {
			return reconcile.Result{}, err
		}
		for _, name := range moving {
			in := st.moves[name]
			if err := r.labelNamespace(ctx, name, in); err != nil {
				return reconcile.Result{}, err
			}
			if err := r.retire(ctx, st.projects[name], tenancy.ProjectRef(in)); err != nil {
				return reconcile.Result{}, err
			}
			st.handOver(st.projects[name], in)
			st.projects[name] = in
			phase[name] = v1alpha1.NamespaceReady
			delete(st.moves, name)
		}
		state.Bound = final
	}
	environments := st.claimEnvironments(shared)
	state.Environments = byNamespace(st.projects, environments)
	plan := tenancy.Compute(state)
	refused, _, err := r.ownOn(ctx, multicluster.ClusterLocalName, st, plan)
	if err != nil {
		return reconcile.Result{}, err
	}
	if len(refused) > 0 {
		markRefused(state.Environments, refused)
		plan = tenancy.Compute(state)
	}
	if err := r.apply(ctx, plan); err != nil {
		return reconcile.Result{}, err
	}
	if err := r.syncGrants(ctx, plan.Granted[multicluster.ClusterLocalName]); err != nil {
		return reconcile.Result{}, err
	}
	spokes, withheld := map[string]string{}, false
	if r.Spokes {
		spokes, withheld = r.syncSpokes(ctx, st, plan, unread)
	}
	if err := r.status(ctx, st, plan, phase, why, spokes, shared, unclaimed, environments); err != nil {
		return reconcile.Result{}, err
	}
	if st.waiting {
		return reconcile.Result{RequeueAfter: setupRetry}, nil
	}
	if len(spokes) > 0 || withheld || st.retry {
		return reconcile.Result{RequeueAfter: spokeRetry}, nil
	}
	if len(platformRules)+len(clusterScoped) > 0 {
		// A rule may expire, and a cluster gain a CRD or a namespace it names, with nothing here told of it.
		return reconcile.Result{RequeueAfter: grantResync}, nil
	}
	return reconcile.Result{}, nil
}

type loaded struct {
	tenants  map[string]*v1alpha1.Tenant
	projects map[string]*v1alpha1.Project
	// held are the Tenants named after a removed one whose name nobody has cleared. They count as absent.
	held     map[string]*v1alpha1.Tenant
	clusters []roles.Cluster
	roles    map[string]rbacv1.ClusterRole
	// accounts are the ServiceAccounts there already, of those Tenants and projects act as, by namespace and name.
	accounts map[client.ObjectKey]bool
	// accessRoles are every AccessRole, by namespace.
	accessRoles map[string][]accessv1alpha1.AccessRole
	// projects are keyed by hub namespace. A second Project claiming one is a move into it (moves), or a clash
	// (clashes, the holder's <tenant>/<project> by the newcomer's).
	moves   map[string]*v1alpha1.Project
	clashes map[*v1alpha1.Project]string
	// envs are the namespaces projects' environments hold, the default ones aside.
	envs map[string]envHolder
	// arrived are the Projects a move has given their namespace; leaving are those they replaced, still finalizing.
	arrived map[*v1alpha1.Project]bool
	// staying are the Projects of moves that do not fit their new Tenant, and why.
	staying map[*v1alpha1.Project]string
	leaving []*v1alpha1.Project
	// retry is that something was refused that nothing here is told of once it no longer would be.
	retry bool
	// waiting is set while a project being removed waits for its Applications or its cluster, and ending are the namespaces
	// of those: each is bound as it was until then.
	waiting bool
	ending  map[string]bool
}

func (l *loaded) lookup(name string) (rbacv1.ClusterRole, bool) {
	r, ok := l.roles[name]
	return r, ok
}

func (r *Reconciler) load(ctx context.Context) (*loaded, error) {
	st := &loaded{ending: map[string]bool{}, tenants: map[string]*v1alpha1.Tenant{}, projects: map[string]*v1alpha1.Project{}, roles: map[string]rbacv1.ClusterRole{},
		accessRoles: map[string][]accessv1alpha1.AccessRole{}, moves: map[string]*v1alpha1.Project{}, clashes: map[*v1alpha1.Project]string{}, arrived: map[*v1alpha1.Project]bool{}, staying: map[*v1alpha1.Project]string{}}
	st.accounts = map[client.ObjectKey]bool{}
	var accounts corev1.ServiceAccountList
	if err := r.Client.List(ctx, &accounts, client.MatchingLabels{tenancy.LabelManaged: "true"}); err != nil {
		return nil, err
	}
	for i := range accounts.Items {
		st.accounts[client.ObjectKeyFromObject(&accounts.Items[i])] = true
	}
	var arl accessv1alpha1.AccessRoleList
	if err := r.Client.List(ctx, &arl); err != nil {
		return nil, err
	}
	for _, ar := range arl.Items {
		st.accessRoles[ar.Namespace] = append(st.accessRoles[ar.Namespace], ar)
	}
	var tl v1alpha1.TenantList
	if err := r.Client.List(ctx, &tl); err != nil {
		return nil, err
	}
	for i := range tl.Items {
		st.tenants[tl.Items[i].Name] = &tl.Items[i]
	}
	var err error
	if st.held, err = withoutRetired(ctx, r.Client, st.tenants); err != nil {
		return nil, err
	}
	var pl v1alpha1.ProjectList
	if err := r.Client.List(ctx, &pl); err != nil {
		return nil, err
	}
	// The older Project holds a namespace both claim. Times are to the second, so of two as old the one that has it does.
	has := func(p *v1alpha1.Project) bool { return p.Status.Namespace == tenancy.ProjectNamespace(p) }
	sort.SliceStable(pl.Items, func(i, j int) bool {
		a, b := &pl.Items[i], &pl.Items[j]
		if !a.CreationTimestamp.Equal(&b.CreationTimestamp) {
			return a.CreationTimestamp.Before(&b.CreationTimestamp)
		}
		return has(a) && !has(b)
	})
	st.envs = recordedEnvironments(pl.Items)
	for i := range pl.Items {
		p := &pl.Items[i]
		key := tenancy.ProjectNamespace(p)
		if by, ok := st.envs[key]; ok && by.project != tenancy.ProjectRef(p) && p.Status.Namespace != key {
			st.clashes[p] = by.String()
			continue
		}
		held, taken := st.projects[key]
		switch {
		case !taken:
			st.projects[key] = p
		case p.DeletionTimestamp == nil && p.Spec.Namespace == key && p.Annotations[tenancy.AnnotationMovedFrom] == tenancy.ProjectTenant(held):
			st.moves[key] = p
		default:
			st.clashes[p] = "project " + tenancy.ProjectRef(held)
		}
	}
	for key, in := range st.moves {
		if held := st.projects[key]; held.DeletionTimestamp != nil && held.Annotations[tenancy.AnnotationMovedTo] != "" {
			st.leaving = append(st.leaving, held)
			st.arrived[in] = true
			st.handOver(held, in)
			st.projects[key] = in
			delete(st.moves, key)
		}
	}
	if st.clusters, err = tenancy.JoinedClusters(ctx, r.Client); err != nil {
		return nil, err
	}
	var crs rbacv1.ClusterRoleList
	if err := r.Client.List(ctx, &crs); err != nil {
		return nil, err
	}
	for _, c := range crs.Items {
		st.roles[c.Name] = c
	}
	return st, nil
}

// finalize adds finalizers and ends what is being deleted: a Tenant ends its Projects, a Project its namespace.
func (r *Reconciler) finalize(ctx context.Context, st *loaded) error {
	for _, name := range keys(st.tenants) {
		t := st.tenants[name]
		if t.DeletionTimestamp == nil {
			if controllerutil.AddFinalizer(t, tenancy.Finalizer) {
				if err := r.Client.Update(ctx, t); err != nil {
					return err
				}
			}
			continue
		}
		if !tenancy.Going(t) {
			continue
		}
		// What its planes made goes first, while its namespaces and bindings are there to work in.
		waiting := controllerutil.ContainsFinalizer(t, tenancy.SetupFinalizer)
		for _, other := range st.tenants {
			if other.Spec.Parent == t.Name {
				waiting = true
			}
		}
		for _, p := range st.projects {
			if tenancy.ProjectTenant(p) != t.Name {
				continue
			}
			waiting = true
			if p.DeletionTimestamp != nil {
				continue
			}
			if p.Annotations == nil {
				p.Annotations = map[string]string{}
			}
			p.Annotations[tenancy.AnnotationEndWith] = string(t.DeletionPolicyOrDefault())
			if err := r.Client.Update(ctx, p); err != nil {
				return err
			}
			if err := r.Client.Delete(ctx, p); client.IgnoreNotFound(err) != nil {
				return err
			}
		}
		if !waiting && t.Name != tenancy.PlatformTenant() {
			// Marked even when it is to be deleted, which takes as long as what is in it.
			if err := r.retireTenantNamespace(ctx, t.Name); err != nil {
				return err
			}
			if t.DeletionPolicyOrDefault() == v1alpha1.DeletionPolicyDelete {
				ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: tenancy.TenantNamespace(t.Name)}}
				if err := r.Client.Delete(ctx, ns); client.IgnoreNotFound(err) != nil {
					return err
				}
			}
		}
		if !waiting && controllerutil.RemoveFinalizer(t, tenancy.Finalizer) {
			if err := r.Client.Update(ctx, t); err != nil {
				return err
			}
			delete(st.tenants, name)
		}
	}
	ending := make([]*v1alpha1.Project, 0, len(st.projects)+len(st.leaving))
	for _, name := range keys(st.projects) {
		ending = append(ending, st.projects[name])
	}
	for _, p := range append(ending, st.leaving...) {
		if p.DeletionTimestamp == nil {
			if controllerutil.AddFinalizer(p, tenancy.Finalizer) {
				if err := r.Client.Update(ctx, p); err != nil {
					return err
				}
			}
			continue
		}
		if !tenancy.Going(p) {
			continue
		}
		if p.Annotations[tenancy.AnnotationMovedTo] == "" {
			t := st.tenants[tenancy.ProjectTenant(p)]
			waits, err := r.waitsForApplications(ctx, p, t)
			if err == nil && !waits {
				waits, err = r.waitsForCluster(ctx, p, t)
			}
			if err != nil {
				return err
			}
			if waits {
				st.waiting = true
				st.ending[tenancy.ProjectNamespace(p)] = true
				continue
			}
			if err := r.end(ctx, st, p, endPolicy(p, t)); err != nil {
				return err
			}
		}
		if p.Annotations[tenancy.AnnotationMovedTo] != "" {
			settled, err := r.settle(ctx, st.projects[tenancy.ProjectNamespace(p)])
			if err != nil {
				return err
			}
			if !settled {
				continue
			}
		}
		if controllerutil.RemoveFinalizer(p, tenancy.Finalizer) {
			if err := r.Client.Update(ctx, p); client.IgnoreNotFound(err) != nil {
				return err
			}
		}
	}
	return nil
}

// withoutRetired takes out of tenants, and returns, those whose namespace is still a removed Tenant's of the same name.
// One with status.namespace, which only KubeVela writes, had the namespace before it was retired.
func withoutRetired(ctx context.Context, c client.Reader, tenants map[string]*v1alpha1.Tenant) (map[string]*v1alpha1.Tenant, error) {
	var retired corev1.NamespaceList
	if err := c.List(ctx, &retired, client.MatchingLabels(tenancy.RetiredNamespaces().MatchLabels)); err != nil {
		return nil, err
	}
	held := map[string]*v1alpha1.Tenant{}
	for i := range retired.Items {
		name, _ := tenancy.TenantOfNamespace(retired.Items[i].Name)
		if t := tenants[name]; t != nil && name != tenancy.PlatformTenant() && t.Status.Namespace == "" {
			held[name] = t
			delete(tenants, name)
		}
	}
	return held, nil
}

// holdNames says on each held Tenant why it has nothing, lets one being deleted go without touching the namespace, and
// retires the namespace of any Tenant that went without the controller ending it.
func (r *Reconciler) holdNames(ctx context.Context, st *loaded) error {
	for _, name := range keys(st.held) {
		t := st.held[name]
		if t.DeletionTimestamp != nil {
			ended := controllerutil.RemoveFinalizer(t, tenancy.Finalizer)
			if controllerutil.RemoveFinalizer(t, tenancy.SetupFinalizer) || ended {
				if err := r.Client.Update(ctx, t); client.IgnoreNotFound(err) != nil {
					return err
				}
			}
			continue
		}
		next := t.Status.DeepCopy()
		next.ObservedGeneration = t.Generation
		meta.SetStatusCondition(&next.Conditions, metav1.Condition{Type: "Ready", Status: metav1.ConditionFalse, Reason: "NamespaceRetired",
			Message: tenancy.NameHeld(name), ObservedGeneration: t.Generation})
		if !equality.Semantic.DeepEqual(&t.Status, next) {
			t.Status = *next
			if err := r.Client.Status().Update(ctx, t); client.IgnoreNotFound(err) != nil {
				return err
			}
		}
	}
	for sa := range st.accounts {
		// The account is there only once a Tenant had the namespace, not when one was made ahead of its Tenant.
		if sa.Name != access.TenantDefinitionAccount || !strings.HasPrefix(sa.Namespace, tenancy.TenantNamespacePrefix) {
			continue
		}
		name, _ := tenancy.TenantOfNamespace(sa.Namespace)
		if st.tenants[name] == nil && st.held[name] == nil {
			if err := r.retireTenantNamespace(ctx, name); err != nil {
				return err
			}
		}
	}
	return nil
}

// retireTenantNamespace marks a removed Tenant's namespace, unless a hub admin has cleared its name since.
func (r *Reconciler) retireTenantNamespace(ctx context.Context, tenant string) error {
	var ns corev1.Namespace
	if err := r.Client.Get(ctx, client.ObjectKey{Name: tenancy.TenantNamespace(tenant)}, &ns); err != nil {
		return client.IgnoreNotFound(err)
	}
	if ns.Labels[tenancy.LabelRetired] != "" {
		return nil
	}
	if ns.Labels == nil {
		ns.Labels = map[string]string{}
	}
	ns.Labels[tenancy.LabelTenantNamespace], ns.Labels[tenancy.LabelRetired] = tenant, "true"
	return client.IgnoreNotFound(r.Client.Update(ctx, &ns))
}

// tenantNamespaces makes each Tenant's own namespace, where its Projects, Tenant roles and definitions live, with
// the vela-tenant ServiceAccount its definitions act as.
func (r *Reconciler) tenantNamespaces(ctx context.Context, st *loaded) error {
	for _, name := range keys(st.tenants) {
		if tenancy.Going(st.tenants[name]) || name == tenancy.PlatformTenant() {
			continue
		}
		ns, cur := tenancy.TenantNamespaceObject(name), &corev1.Namespace{}
		switch err := r.Client.Get(ctx, client.ObjectKeyFromObject(ns), cur); {
		case apierrors.IsNotFound(err):
			if err := r.Client.Create(ctx, ns); err != nil && !apierrors.IsAlreadyExists(err) {
				return err
			}
		case err != nil:
			return err
		case cur.Labels[tenancy.LabelRetired] != "":
			delete(cur.Labels, tenancy.LabelRetired)
			if err := r.Client.Update(ctx, cur); err != nil {
				return err
			}
		}
		sa := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: ns.Name, Name: access.TenantDefinitionAccount,
			Labels: map[string]string{tenancy.LabelManaged: "true", tenancy.LabelTenant: name}}}
		if err := r.account(ctx, st, sa); err != nil {
			return err
		}
	}
	return nil
}

// claimShared settles which namespace holds each Tenant's shared objects: spec.namespace, where it exists and no
// other Tenant or other Tenant's Project holds it, else the Tenant's own, with why. A claim recorded in status
// stands; between new ones the older object wins, and a Project that loses is a clash.
func (r *Reconciler) claimShared(ctx context.Context, st *loaded) (map[string]string, map[string]string, error) {
	claims, why, by := map[string]string{}, map[string]string{}, map[string]string{}
	order := keys(st.tenants)
	claimed := func(t *v1alpha1.Tenant) bool { return t.Spec.Namespace != "" && t.Status.Namespace == t.Spec.Namespace }
	sort.SliceStable(order, func(i, j int) bool {
		a, b := st.tenants[order[i]], st.tenants[order[j]]
		if claimed(a) != claimed(b) {
			return claimed(a)
		}
		return a.CreationTimestamp.Before(&b.CreationTimestamp)
	})
	for _, name := range order {
		t := st.tenants[name]
		claims[name] = tenancy.TenantNamespace(name)
		want := t.Spec.Namespace
		if tenancy.Going(t) || want == "" || want == claims[name] {
			continue
		}
		if other, ok := by[want]; ok {
			why[name] = fmt.Sprintf("namespace %s is Tenant %s's", want, other)
			continue
		}
		if err := r.Client.Get(ctx, client.ObjectKey{Name: want}, &corev1.Namespace{}); apierrors.IsNotFound(err) {
			why[name] = fmt.Sprintf("namespace %s does not exist", want)
			continue
		} else if err != nil {
			return nil, nil, err
		}
		if p := st.projects[want]; p != nil && tenancy.ProjectTenant(p) != name {
			settled := p.Status.Namespace == want && p.Status.Phase == v1alpha1.NamespaceReady
			if settled || (!claimed(t) && p.CreationTimestamp.Before(&t.CreationTimestamp)) {
				why[name] = fmt.Sprintf("namespace %s is project %s's", want, tenancy.ProjectRef(p))
				continue
			}
			delete(st.projects, want)
			st.clashes[p] = "Tenant " + name
		}
		claims[name], by[want] = want, name
	}
	return claims, why, nil
}

// sharedConditions say what holds t's shared objects: whether spec.namespace could not be claimed, and which of its
// Projects it is shared with, since that project's roles can then write the Tenant's definitions and Configs.
func sharedConditions(t *v1alpha1.Tenant, conds *[]metav1.Condition, shared, why string, holder *v1alpha1.Project) {
	if why == "" {
		meta.RemoveStatusCondition(conds, "NamespaceConflict")
	} else {
		meta.SetStatusCondition(conds, metav1.Condition{Type: "NamespaceConflict", Status: metav1.ConditionTrue, Reason: "NamespaceTaken",
			Message: why + ": the Tenant's shared objects stay in " + shared, ObservedGeneration: t.Generation})
	}
	if holder == nil || tenancy.Going(holder) || t.Name == tenancy.PlatformTenant() {
		meta.RemoveStatusCondition(conds, "SharedWithProject")
		return
	}
	meta.SetStatusCondition(conds, metav1.Condition{Type: "SharedWithProject", Status: metav1.ConditionTrue, Reason: "OneNamespace",
		Message: fmt.Sprintf("%s is project %s's too: its project roles can write the Configs every project of the Tenant reads, and definitions that act as the Tenant",
			shared, tenancy.ProjectRef(holder)), ObservedGeneration: t.Generation})
}

// fitting are those of moving whose project loses nothing in its new Tenant. The rest stay where they are, in state and
// final too: a move is refused rather than cut to what the new Tenant allows.
func (l *loaded) fitting(state tenancy.State, moving []string, final map[string][]string) []string {
	before, after := state, state
	before.Projects, before.Environments = l.projects, l.movingEnvironments()
	before.Bound = map[string][]string{}
	for name, p := range l.projects {
		before.Bound[name] = []string{tenancy.ProjectTenant(p)}
	}
	after.Bound, after.Environments = final, before.Environments
	then, now := tenancy.Compute(before), tenancy.Compute(after)
	var fit []string
	for _, name := range moving {
		held, in := l.projects[name], l.moves[name]
		why := tenancy.MoveProblems(state, then, now, name, tenancy.ProjectTenant(held))
		if len(why) == 0 {
			fit = append(fit, name)
			continue
		}
		l.staying[in] = problems(why)
		delete(l.moves, name)
		state.Projects[name] = held
		final[name] = []string{tenancy.ProjectTenant(held)}
		state.Bound[name] = final[name]
	}
	return fit
}

// settle takes the move's mark off the Project a move wrote, once its status records the namespace. The old Project
// stays until then, as the proof of what was held.
func (r *Reconciler) settle(ctx context.Context, in *v1alpha1.Project) (bool, error) {
	if in == nil || in.DeletionTimestamp != nil {
		return true, nil
	}
	if in.Status.Phase != v1alpha1.NamespaceReady || in.Status.Namespace != tenancy.ProjectNamespace(in) {
		return false, nil
	}
	if _, marked := in.Annotations[tenancy.AnnotationMovedFrom]; !marked {
		return true, nil
	}
	delete(in.Annotations, tenancy.AnnotationMovedFrom)
	return true, r.Client.Update(ctx, in)
}

// retire deletes the Project a move replaced, marked so that ending it leaves the namespace alone.
func (r *Reconciler) retire(ctx context.Context, p *v1alpha1.Project, to string) error {
	if p.Annotations == nil {
		p.Annotations = map[string]string{}
	}
	p.Annotations[tenancy.AnnotationMovedTo] = to
	if err := r.Client.Update(ctx, p); err != nil {
		return client.IgnoreNotFound(err)
	}
	return client.IgnoreNotFound(r.Client.Delete(ctx, p))
}

// end retires or deletes a removed project's namespace. Its bindings go when the plan no longer holds them.
func (r *Reconciler) end(ctx context.Context, st *loaded, p *v1alpha1.Project, policy v1alpha1.DeletionPolicy) error {
	var ns corev1.Namespace
	if err := r.Client.Get(ctx, client.ObjectKey{Name: tenancy.ProjectNamespace(p)}, &ns); err != nil {
		return client.IgnoreNotFound(err)
	}
	if p.Status.Namespace != ns.Name || ns.Labels[tenancy.LabelRetired] == "true" {
		return nil
	}
	// The Tenant's shared objects outlive the Project it shares the namespace with.
	if t := st.tenants[tenancy.ProjectTenant(p)]; t != nil && !tenancy.Going(t) && t.Status.Namespace == ns.Name {
		return r.holdOnTenant(ctx, st, t.Name, ns.Name)
	}
	if policy == v1alpha1.DeletionPolicyDelete {
		return client.IgnoreNotFound(r.Client.Delete(ctx, &ns))
	}
	if mayLabel(&ns, p, tenancy.LabelRetired) {
		return r.label(ctx, &ns, p, true)
	}
	return r.holdOnTenant(ctx, st, tenancy.ProjectTenant(p), ns.Name)
}

// holdOnTenant records an adopted namespace, retired without a label, on its Tenant's status, or the Platform's
// when the Tenant is going too.
func (r *Reconciler) holdOnTenant(ctx context.Context, st *loaded, tenant, namespace string) error {
	t := st.tenants[tenant]
	if t == nil || tenancy.Going(t) {
		t = st.tenants[tenancy.PlatformTenant()]
	}
	if t == nil || slices.Contains(t.Status.Retired, namespace) {
		return nil
	}
	t.Status.Retired = append(t.Status.Retired, namespace)
	sort.Strings(t.Status.Retired)
	return r.Client.Status().Update(ctx, t)
}

// mayLabel reports whether the controller may write key on ns for p: every key on a namespace it made, only
// those adoption.write lists on one it adopted.
func mayLabel(ns *corev1.Namespace, p *v1alpha1.Project, key string) bool {
	if ns.Labels[tenancy.LabelManaged] == "true" {
		return true
	}
	return p.Spec.Adoption != nil && tenancy.Listed(p.Spec.Adoption.Write.Labels, key)
}

func mayAnnotate(ns *corev1.Namespace, p *v1alpha1.Project, key string) bool {
	if ns.Labels[tenancy.LabelManaged] == "true" {
		return true
	}
	return p.Spec.Adoption != nil && tenancy.Listed(p.Spec.Adoption.Write.Annotations, key)
}

// label keeps the Tenant and retired labels on ns in step with p, writing only the keys it may.
func (r *Reconciler) label(ctx context.Context, ns *corev1.Namespace, p *v1alpha1.Project, retired bool) error {
	if ns.Labels == nil {
		ns.Labels = map[string]string{}
	}
	before := fmt.Sprint(ns.Labels)
	for k, v := range map[string]string{tenancy.LabelTenant: tenancy.ProjectTenant(p), tenancy.LabelProject: p.Name, tenancy.LabelEnvironment: v1alpha1.DefaultEnvironment,
		tenancy.LabelProjectPrefix + ns.Name: tenancy.ProjectTenant(p)} {
		if mayLabel(ns, p, k) {
			ns.Labels[k] = v
		}
	}
	if mayLabel(ns, p, tenancy.LabelRetired) {
		if retired {
			ns.Labels[tenancy.LabelRetired] = "true"
		} else {
			delete(ns.Labels, tenancy.LabelRetired)
		}
	}
	if fmt.Sprint(ns.Labels) == before {
		return nil
	}
	return r.Client.Update(ctx, ns)
}

// labelNamespace is label on the namespace named.
func (r *Reconciler) labelNamespace(ctx context.Context, name string, p *v1alpha1.Project) error {
	var ns corev1.Namespace
	if err := r.Client.Get(ctx, client.ObjectKey{Name: name}, &ns); err != nil {
		return err
	}
	return r.label(ctx, &ns, p, false)
}

// namespaceOf is namespace, or for a project that is being removed, its namespace as it is.
func (r *Reconciler) namespaceOf(ctx context.Context, p *v1alpha1.Project, st *loaded) (v1alpha1.NamespacePhase, string, map[string]string, error) {
	if !tenancy.Going(p) {
		return r.namespace(ctx, p, st)
	}
	// One that is going is neither made again nor labelled.
	var ns corev1.Namespace
	err := r.Client.Get(ctx, client.ObjectKey{Name: tenancy.ProjectNamespace(p)}, &ns)
	return p.Status.Phase, "", ns.Labels, client.IgnoreNotFound(err)
}

// namespace makes a project's namespace the controller's: created when absent, taken when it is already its
// Tenant's, held for a move from the Tenant that has it, and otherwise only when a hub admin adopted it
// (spec.namespace). It returns the namespace's labels for selector grants.
func (r *Reconciler) namespace(ctx context.Context, p *v1alpha1.Project, st *loaded) (v1alpha1.NamespacePhase, string, map[string]string, error) {
	ph, msg, err := r.ensureNamespace(ctx, p, st)
	var ns corev1.Namespace
	if err == nil && ph == v1alpha1.NamespaceReady {
		if err := r.Client.Get(ctx, client.ObjectKey{Name: tenancy.ProjectNamespace(p)}, &ns); err != nil {
			return "", "", nil, err
		}
		// Mid-move the namespace still carries the old Tenant's labels, until both Tenants' people are bound.
		if l := ns.Labels[tenancy.LabelTenant]; l == "" || l == tenancy.ProjectTenant(p) {
			if err := r.label(ctx, &ns, p, ns.Labels[tenancy.LabelRetired] == "true"); err != nil {
				return "", "", nil, err
			}
		}
		if err := r.annotate(ctx, &ns, p, tenancy.NamespaceAnnotations(p, st.tenants)); err != nil {
			return "", "", nil, err
		}
	}
	return ph, msg, ns.Labels, err
}

func (r *Reconciler) ensureNamespace(ctx context.Context, p *v1alpha1.Project, st *loaded) (v1alpha1.NamespacePhase, string, error) {
	tenant, name := tenancy.ProjectTenant(p), tenancy.ProjectNamespace(p)
	if tenant == "" {
		return v1alpha1.NamespacePending, fmt.Sprintf("a Project lives in its Tenant's namespace, %s<tenant>", tenancy.TenantNamespacePrefix), nil
	}
	if _, ok := st.held[tenant]; ok {
		return v1alpha1.NamespacePending, fmt.Sprintf("Tenant %s waits for a hub admin to clear its name", tenant), nil
	}
	if _, ok := st.tenants[tenant]; !ok {
		return v1alpha1.NamespacePending, fmt.Sprintf("Tenant %s does not exist", tenant), nil
	}
	var ns corev1.Namespace
	err := r.Client.Get(ctx, client.ObjectKey{Name: name}, &ns)
	switch {
	case apierrors.IsNotFound(err):
		ns = corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{tenancy.LabelTenant: tenant, tenancy.LabelManaged: "true",
			tenancy.LabelProject: p.Name, tenancy.LabelEnvironment: v1alpha1.DefaultEnvironment, tenancy.LabelProjectPrefix + name: tenant}}}
		if err := r.Client.Create(ctx, &ns); err != nil {
			return "", "", err
		}
	case err != nil:
		return "", "", err
	case ns.DeletionTimestamp != nil:
		return v1alpha1.NamespacePending, "namespace is being deleted", nil
	default:
		made, owner, retired := ns.Labels[tenancy.LabelManaged] == "true", ns.Labels[tenancy.LabelTenant], ns.Labels[tenancy.LabelRetired] == "true"
		switch {
		case p.Status.Namespace == name && !retired:
			// Claimed already: the Project holds it.
		case made && !retired && owner == tenant:
		case made && !retired && owner != "" && owner == p.Annotations[tenancy.AnnotationMovedFrom]:
			// Mid-move: the label moves once both Tenants' people are bound.
		case p.Annotations[tenancy.AnnotationMovedFrom] != "" && !st.arrived[p]:
			return v1alpha1.NamespacePending, notMoved(p, name), nil
		case p.Spec.Namespace == name:
			if err := r.label(ctx, &ns, p, false); err != nil {
				return "", "", err
			}
		default:
			return v1alpha1.NamespacePending, fmt.Sprintf("namespace %s already exists: a hub admin adopts it (vela tenant adopt)", name), nil
		}
	}
	sa := corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: name, Name: access.ProjectServiceAccount,
		Labels: map[string]string{tenancy.LabelManaged: "true", tenancy.LabelProject: name}}}
	if err := r.account(ctx, st, &sa); err != nil {
		return "", "", err
	}
	return v1alpha1.NamespaceReady, "", nil
}

// account makes sa where it is not there yet.
func (r *Reconciler) account(ctx context.Context, st *loaded, sa *corev1.ServiceAccount) error {
	if st.accounts[client.ObjectKeyFromObject(sa)] {
		return nil
	}
	if err := r.Client.Create(ctx, sa); err != nil && !apierrors.IsAlreadyExists(err) {
		return err
	}
	return nil
}

func (r *Reconciler) ensureShipped(ctx context.Context) error {
	for _, want := range tenancy.ShippedRoles() {
		want := want
		var cur rbacv1.ClusterRole
		err := r.Client.Get(ctx, client.ObjectKey{Name: want.Name}, &cur)
		if apierrors.IsNotFound(err) {
			if err := r.Client.Create(ctx, &want); err != nil && !apierrors.IsAlreadyExists(err) {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(cur.Rules, want.Rules) || !reflect.DeepEqual(cur.Labels, want.Labels) {
			cur.Rules, cur.Labels = want.Rules, want.Labels
			if err := r.Client.Update(ctx, &cur); err != nil {
				return err
			}
		}
	}
	return nil
}

// ensurePlatform writes the Platform Tenant and its Project when they are missing, and never overwrites them: its
// people are hub admins' to change. What the install's admins hold on joined clusters is written with it, once.
func (r *Reconciler) ensurePlatform(ctx context.Context) error {
	t, p := tenancy.PlatformObjects()
	objs := []client.Object{&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: tenancy.PlatformTenant()}}}
	switch err := r.Client.Get(ctx, client.ObjectKeyFromObject(t), &v1alpha1.Tenant{}); {
	case apierrors.IsNotFound(err):
		// Before the Tenant, whose being there says this was done.
		if role, cfg := onclusters.Defaults(tenancy.PlatformAdmins); role != nil {
			objs = append(objs, role, cfg)
		}
	case err != nil:
		return err
	}
	for _, obj := range append(objs, t, p) {
		if err := r.Client.Create(ctx, obj); err != nil && !apierrors.IsAlreadyExists(err) {
			return fmt.Errorf("writing the Platform's %s: %w", obj.GetName(), err)
		}
	}
	return nil
}

// ownPolicies are the names of the policies a hub with Tenants has.
var ownPolicies = func() map[string]bool {
	out := map[string]bool{}
	pols, _ := tenancy.Policies(nil)
	for _, p := range pols {
		out[p.Name] = true
	}
	return out
}()

func (r *Reconciler) ensurePolicies(ctx context.Context) error {
	pols, binds := tenancy.Policies(r.Exempt)
	return r.writePolicies(ctx, pols, binds)
}

// writePolicies creates or brings in step each policy and its binding, on the cluster ctx names.
func (r *Reconciler) writePolicies(ctx context.Context, pols []admissionv1.ValidatingAdmissionPolicy, binds []admissionv1.ValidatingAdmissionPolicyBinding) error {
	for i := range pols {
		want := asStored(pols[i])
		var cur admissionv1.ValidatingAdmissionPolicy
		err := r.Client.Get(ctx, client.ObjectKey{Name: want.Name}, &cur)
		switch {
		case apierrors.IsNotFound(err):
			if err := r.Client.Create(ctx, &want); err != nil && !apierrors.IsAlreadyExists(err) {
				return err
			}
		case err != nil:
			return err
		case !equality.Semantic.DeepEqual(cur.Spec, want.Spec):
			cur.Spec = want.Spec
			if err := r.Client.Update(ctx, &cur); err != nil {
				return err
			}
		}
		b := binds[i]
		var bound admissionv1.ValidatingAdmissionPolicyBinding
		err = r.Client.Get(ctx, client.ObjectKey{Name: b.Name}, &bound)
		switch {
		case apierrors.IsNotFound(err):
			if err := r.Client.Create(ctx, &b); err != nil && !apierrors.IsAlreadyExists(err) {
				return err
			}
		case err != nil:
			return err
		case !equality.Semantic.DeepEqual(bound.Spec, b.Spec):
			bound.Spec = b.Spec
			if err := r.Client.Update(ctx, &bound); err != nil {
				return err
			}
		}
	}
	return nil
}

// asStored is a policy with the defaults the API server gives one, so it compares with what is read back.
func asStored(p admissionv1.ValidatingAdmissionPolicy) admissionv1.ValidatingAdmissionPolicy {
	out := *p.DeepCopy()
	m := out.Spec.MatchConstraints
	if m.MatchPolicy == nil {
		equivalent := admissionv1.Equivalent
		m.MatchPolicy = &equivalent
	}
	if m.NamespaceSelector == nil {
		m.NamespaceSelector = &metav1.LabelSelector{}
	}
	if m.ObjectSelector == nil {
		m.ObjectSelector = &metav1.LabelSelector{}
	}
	for i := range m.ResourceRules {
		if m.ResourceRules[i].Scope == nil {
			all := admissionv1.AllScopes
			m.ResourceRules[i].Scope = &all
		}
	}
	return out
}

func (r *Reconciler) apply(ctx context.Context, plan tenancy.Plan) error {
	shipped := map[string]bool{}
	for _, s := range tenancy.ShippedRoles() {
		shipped[s.Name] = true
	}
	// What the Platform's rules give is syncGrants' to keep.
	mine, err := labels.Parse(tenancy.LabelManaged + "=true,!" + tenancy.LabelPlatformRule)
	if err != nil {
		return err
	}
	sel := client.MatchingLabelsSelector{Selector: mine}

	wantCR := map[string]rbacv1.ClusterRole{}
	for _, c := range plan.ClusterRoles {
		wantCR[c.Name] = c
	}
	var haveCR rbacv1.ClusterRoleList
	if err := r.Client.List(ctx, &haveCR, sel); err != nil {
		return err
	}
	for i := range haveCR.Items {
		cur := &haveCR.Items[i]
		if shipped[cur.Name] {
			continue
		}
		w, ok := wantCR[cur.Name]
		delete(wantCR, cur.Name)
		if !ok {
			if err := r.Client.Delete(ctx, cur); client.IgnoreNotFound(err) != nil {
				return err
			}
			continue
		}
		if !reflect.DeepEqual(cur.Rules, w.Rules) || !reflect.DeepEqual(cur.Labels, w.Labels) {
			cur.Rules, cur.Labels = w.Rules, w.Labels
			if err := r.Client.Update(ctx, cur); err != nil {
				return err
			}
		}
	}
	for _, name := range keys(wantCR) {
		w := wantCR[name]
		if err := r.Client.Create(ctx, &w); err != nil && !apierrors.IsAlreadyExists(err) {
			return err
		}
	}

	if err := r.applyRoles(ctx, plan.Roles, sel); err != nil {
		return err
	}

	wantCRB := map[string]rbacv1.ClusterRoleBinding{}
	for _, b := range plan.ClusterRoleBindings {
		wantCRB[b.Name] = b
	}
	var haveCRB rbacv1.ClusterRoleBindingList
	if err := r.Client.List(ctx, &haveCRB, sel); err != nil {
		return err
	}
	for i := range haveCRB.Items {
		cur := &haveCRB.Items[i]
		w, ok := wantCRB[cur.Name]
		delete(wantCRB, cur.Name)
		if ok && cur.RoleRef == w.RoleRef {
			if !reflect.DeepEqual(cur.Subjects, w.Subjects) || !reflect.DeepEqual(cur.Labels, w.Labels) {
				cur.Subjects, cur.Labels = w.Subjects, w.Labels
				if err := r.Client.Update(ctx, cur); err != nil {
					return err
				}
			}
			continue
		}
		if err := r.Client.Delete(ctx, cur); client.IgnoreNotFound(err) != nil {
			return err
		}
		if ok {
			wantCRB[w.Name] = w
		}
	}
	if err := each(ctx, keys(wantCRB), func(ctx context.Context, name string) error {
		w := wantCRB[name]
		if err := r.Client.Create(ctx, &w); err != nil && !apierrors.IsAlreadyExists(err) {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	// Make before break: a member moving to sessions has their AccessRole before their standing role goes.
	if err := r.applyAccessRoles(ctx, plan.AccessRoles, sel, false); err != nil {
		return err
	}
	wantRB := map[string]rbacv1.RoleBinding{}
	for _, b := range plan.RoleBindings {
		wantRB[b.Namespace+"/"+b.Name] = b
	}
	var haveRB rbacv1.RoleBindingList
	if err := r.Client.List(ctx, &haveRB, sel); err != nil {
		return err
	}
	for i := range haveRB.Items {
		cur := &haveRB.Items[i]
		key := cur.Namespace + "/" + cur.Name
		w, ok := wantRB[key]
		delete(wantRB, key)
		if ok && cur.RoleRef == w.RoleRef {
			if !reflect.DeepEqual(cur.Subjects, w.Subjects) || !reflect.DeepEqual(cur.Labels, w.Labels) {
				cur.Subjects, cur.Labels = w.Subjects, w.Labels
				if err := r.Client.Update(ctx, cur); err != nil {
					return err
				}
			}
			continue
		}
		if err := r.Client.Delete(ctx, cur); client.IgnoreNotFound(err) != nil {
			return err
		}
		if ok {
			wantRB[key] = w
		}
	}
	if err := each(ctx, keys(wantRB), func(ctx context.Context, key string) error {
		w := wantRB[key]
		if err := r.Client.Create(ctx, &w); err != nil && !apierrors.IsAlreadyExists(err) && !apierrors.IsNotFound(err) {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return r.applyAccessRoles(ctx, plan.AccessRoles, sel, true)
}

// applyRoles brings the namespaced Roles the plan holds in step.
func (r *Reconciler) applyRoles(ctx context.Context, want []rbacv1.Role, sel client.ListOption) error {
	byKey := map[string]rbacv1.Role{}
	for _, w := range want {
		byKey[w.Namespace+"/"+w.Name] = w
	}
	var have rbacv1.RoleList
	if err := r.Client.List(ctx, &have, sel); err != nil {
		return err
	}
	for i := range have.Items {
		cur := &have.Items[i]
		key := cur.Namespace + "/" + cur.Name
		w, ok := byKey[key]
		delete(byKey, key)
		if !ok {
			if err := r.Client.Delete(ctx, cur); client.IgnoreNotFound(err) != nil {
				return err
			}
			continue
		}
		if !reflect.DeepEqual(cur.Rules, w.Rules) || !reflect.DeepEqual(cur.Labels, w.Labels) {
			cur.Rules, cur.Labels = w.Rules, w.Labels
			if err := r.Client.Update(ctx, cur); err != nil {
				return err
			}
		}
	}
	return each(ctx, keys(byKey), func(ctx context.Context, key string) error {
		w := byKey[key]
		if err := r.Client.Create(ctx, &w); err != nil && !apierrors.IsAlreadyExists(err) && !apierrors.IsNotFound(err) {
			return err
		}
		return nil
	})
}

// applyAccessRoles writes the roles members assume under standingGrants: false, and with prune removes the ones
// the plan no longer has; vela-access does the rest.
func (r *Reconciler) applyAccessRoles(ctx context.Context, want []accessv1alpha1.AccessRole, sel client.ListOption, prune bool) error {
	byKey := map[string]accessv1alpha1.AccessRole{}
	for _, w := range want {
		byKey[w.Namespace+"/"+w.Name] = w
	}
	var have accessv1alpha1.AccessRoleList
	if err := r.Client.List(ctx, &have, sel); err != nil {
		return err
	}
	for i := range have.Items {
		cur := &have.Items[i]
		key := cur.Namespace + "/" + cur.Name
		w, ok := byKey[key]
		delete(byKey, key)
		if !ok {
			if !prune {
				continue
			}
			if err := r.Client.Delete(ctx, cur); client.IgnoreNotFound(err) != nil {
				return err
			}
			continue
		}
		if !reflect.DeepEqual(cur.Spec, w.Spec) || !reflect.DeepEqual(cur.Labels, w.Labels) {
			cur.Spec, cur.Labels = w.Spec, w.Labels
			if err := r.Client.Update(ctx, cur); err != nil {
				return err
			}
		}
	}
	for _, key := range keys(byKey) {
		w := byKey[key]
		if err := r.Client.Create(ctx, &w); err != nil && !apierrors.IsAlreadyExists(err) && !apierrors.IsNotFound(err) {
			return err
		}
	}
	return nil
}

func (r *Reconciler) status(ctx context.Context, st *loaded, plan tenancy.Plan, phase map[string]v1alpha1.NamespacePhase, why map[string]string, spokes map[string]string, shared, unclaimed map[string]string, environments map[string][]v1alpha1.EnvironmentStatus) error {
	var changed []*v1alpha1.Project
	for _, name := range keys(st.projects) {
		p := st.projects[name]
		if tenancy.Going(p) {
			continue
		}
		next := p.Status.DeepCopy()
		next.ObservedGeneration = p.Generation
		next.Phase = phase[name]
		if phase[name] == v1alpha1.NamespaceReady {
			next.Namespace = name
		}
		next.Environments = environments[tenancy.ProjectRef(p)]
		next.Targets = nil
		res := plan.Projects[name]
		cond := metav1.Condition{Type: "Ready", Status: metav1.ConditionTrue, Reason: "Bound", ObservedGeneration: p.Generation}
		outside := metav1.Condition{Type: "OutsideCeiling", Status: metav1.ConditionFalse, Reason: "WithinCeiling", ObservedGeneration: p.Generation}
		switch {
		case phase[name] != v1alpha1.NamespaceReady:
			cond.Status, cond.Reason, cond.Message = metav1.ConditionFalse, "NamespacePending", why[name]
			next.Destinations = nil
		case res != nil:
			next.Destinations = res.Destinations
			next.Targets = res.Targets
			for i := range next.Environments {
				e := &next.Environments[i]
				e.Destinations = res.EnvironmentDestinations[e.Name]
				if e.Message == "" {
					e.Message = res.EnvironmentMessages[e.Name]
				}
			}
			if len(res.Problems) > 0 {
				outside.Status, outside.Reason, outside.Message = metav1.ConditionTrue, "Withheld", problems(res.Problems)
			}
		}
		meta.SetStatusCondition(&next.Conditions, cond)
		meta.SetStatusCondition(&next.Conditions, outside)
		if res != nil && phase[name] == v1alpha1.NamespaceReady {
			meta.SetStatusCondition(&next.Conditions, destinationsCondition(res.Destinations, spokes, p.Generation))
		}
		if !equality.Semantic.DeepEqual(&p.Status, next) {
			p.Status = *next
			changed = append(changed, p)
		}
	}
	if err := each(ctx, changed, func(ctx context.Context, p *v1alpha1.Project) error {
		return client.IgnoreNotFound(r.Client.Status().Update(ctx, p))
	}); err != nil {
		return err
	}
	without := map[*v1alpha1.Project]metav1.Condition{}
	for p, holder := range st.clashes {
		without[p] = metav1.Condition{Reason: "NamespaceTaken", Message: fmt.Sprintf("namespace %s is %s's", tenancy.ProjectNamespace(p), holder)}
	}
	for p, why := range st.staying {
		without[p] = metav1.Condition{Reason: tenancy.ReasonMoveRefused, Message: "it does not fit Tenant " + tenancy.ProjectTenant(p) + ", so it has not moved: " + why}
	}
	for p, cond := range without {
		if p.DeletionTimestamp != nil {
			continue
		}
		next := p.Status.DeepCopy()
		next.ObservedGeneration, next.Phase, next.Destinations, next.Namespace = p.Generation, v1alpha1.NamespaceConflict, nil, ""
		cond.Type, cond.Status, cond.ObservedGeneration = "Ready", metav1.ConditionFalse, p.Generation
		meta.SetStatusCondition(&next.Conditions, cond)
		if !equality.Semantic.DeepEqual(&p.Status, next) {
			p.Status = *next
			if err := r.Client.Status().Update(ctx, p); client.IgnoreNotFound(err) != nil {
				return err
			}
		}
	}
	for _, name := range keys(st.tenants) {
		t := st.tenants[name]
		res := plan.Tenants[name]
		if res == nil {
			continue
		}
		next := t.Status.DeepCopy()
		next.ObservedGeneration = t.Generation
		next.Projects, next.Tenants = res.Projects, res.Tenants
		next.Namespace = shared[name]
		sharedConditions(t, &next.Conditions, shared[name], unclaimed[name], st.projects[shared[name]])
		next.Retired = slices.DeleteFunc(slices.Clone(next.Retired), func(ns string) bool {
			p, held := st.projects[ns]
			return held && !tenancy.Going(p)
		})
		if len(next.Retired) == 0 {
			next.Retired = nil
		}
		next.OutsideCeiling = res.OutsideCeiling
		cond := metav1.Condition{Type: "Ready", Status: metav1.ConditionTrue, Reason: "Bound", ObservedGeneration: t.Generation}
		if len(res.Problems) > 0 {
			cond.Status, cond.Reason = metav1.ConditionFalse, "CeilingViolated"
			sort.Strings(res.Problems)
			cond.Message = fmt.Sprint(res.Problems)
		}
		meta.SetStatusCondition(&next.Conditions, cond)
		if !equality.Semantic.DeepEqual(&t.Status, next) {
			t.Status = *next
			if err := r.Client.Status().Update(ctx, t); client.IgnoreNotFound(err) != nil {
				return err
			}
		}
	}
	return nil
}

// destinationsCondition says whether every cluster the project has a destination on holds its env bindings.
func destinationsCondition(destinations []string, spokes map[string]string, gen int64) metav1.Condition {
	c := metav1.Condition{Type: "DestinationsBound", Status: metav1.ConditionTrue, Reason: "Bound", ObservedGeneration: gen}
	seen := map[string]bool{}
	var msgs []string
	for _, t := range destinations {
		cluster, _, _ := strings.Cut(t, "/")
		if msg, ok := spokes[cluster]; ok && !seen[cluster] {
			seen[cluster] = true
			msgs = append(msgs, msg)
		}
	}
	if len(msgs) > 0 {
		c.Status, c.Reason, c.Message = metav1.ConditionFalse, "DestinationNotBound", strings.Join(msgs, "; ")
	}
	return c
}

func problems(ps []v1alpha1.ObjectProblem) string {
	out := ""
	for i, p := range ps {
		if i > 0 {
			out += "; "
		}
		out += p.Reason
	}
	return out
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Whoami returns the username a rest config authenticates as.
func Whoami(ctx context.Context, cs kubernetes.Interface) (string, error) {
	res, err := cs.AuthenticationV1().SelfSubjectReviews().Create(ctx, &authnv1.SelfSubjectReview{}, metav1.CreateOptions{})
	if err != nil {
		return "", err
	}
	return res.Status.UserInfo.Username, nil
}

// SetupWithManager watches everything the plan is computed from and what it writes.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), &v1alpha1.Project{}, access.ProjectNamespaceIndex, access.ProjectNamespaceIndexValue); err != nil {
		return err
	}
	if len(r.Exempt) == 0 {
		cs, err := kubernetes.NewForConfig(mgr.GetConfig())
		if err != nil {
			return err
		}
		me, err := Whoami(context.Background(), cs)
		if err != nil {
			return fmt.Errorf("tenant controller: finding its own username for the admission policies: %w", err)
		}
		klog.InfoS("Tenant controller", "username", me)
		r.Exempt = append([]string{me}, tenancy.SystemControllers...)
	}
	all := velaaccess.OnePass(everything)
	ours := builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool {
		return o.GetLabels()[tenancy.LabelManaged] == "true"
	}))
	b := ctrl.NewControllerManagedBy(mgr).Named("tenancy")
	b, err := velaaccess.WatchSpokeClusters(mgr, b, all)
	if err != nil {
		return err
	}
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		b = b.Watches(&v2alpha1.Operation{}, all, builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool { return removes(o) || upgradesTenant(o) != "" })))
	}
	// A definition is listed by its name alone, so only its coming and going matter.
	comesAndGoes := builder.WithPredicates(predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool { return e.Object.GetNamespace() != oam.SystemDefinitionNamespace },
		DeleteFunc: func(e event.DeleteEvent) bool { return e.Object.GetNamespace() != oam.SystemDefinitionNamespace },
		UpdateFunc: func(event.UpdateEvent) bool { return false },
	})
	for _, o := range []client.Object{&v1beta1.ComponentDefinition{}, &v1beta1.TraitDefinition{}, &v1beta1.PolicyDefinition{},
		&v1beta1.WorkflowStepDefinition{}, &v1beta1.SourceDefinition{}} {
		b = b.Watches(o, all, comesAndGoes)
	}
	if r.Operations {
		tmpl := &unstructured.Unstructured{}
		tmpl.SetGroupVersionKind(velaaccess.OperationTemplateGVK)
		b = b.Watches(tmpl, all, comesAndGoes)
	}
	return b.
		Watches(&v1alpha1.Tenant{}, all, notJustSetUp).
		Watches(&v1alpha1.Project{}, all, notJustSetUp).
		Watches(&v1beta1.Application{}, all, builder.WithPredicates(goes, predicate.NewPredicateFuncs(func(o client.Object) bool {
			p, err := goneFrom(context.Background(), mgr.GetClient(), o)
			return p != nil || err != nil
		}))).
		Watches(&corev1.Namespace{}, all, builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool {
			if o.GetLabels()[tenancy.LabelTenant] != "" || o.GetLabels()[tenancy.LabelTenantNamespace] != "" {
				return true
			}
			// One adopted without its labels written is a project's all the same, and selector grants follow its labels.
			p, err := access.HolderOf(context.Background(), mgr.GetClient(), o.GetName())
			return p != nil || err != nil
		}))).
		Watches(&rbacv1.RoleBinding{}, all, ours).
		Watches(&rbacv1.ClusterRoleBinding{}, all, ours).
		Watches(&rbacv1.ClusterRole{}, all).
		// Every AccessRole: a hand-written one gets its project role's operations and destination access.
		Watches(&accessv1alpha1.AccessRole{}, all).
		Watches(&configv1alpha1.Config{}, all, builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool {
			cfg, ok := o.(*configv1alpha1.Config)
			return o.GetName() == roles.ConfigName || (ok && isNamespaceAccess(cfg))
		}))).
		Watches(&admissionv1.ValidatingAdmissionPolicy{}, all, builder.WithPredicates(predicate.And(predicate.GenerationChangedPredicate{},
			predicate.NewPredicateFuncs(func(o client.Object) bool { return ownPolicies[o.GetName()] })))).
		Watches(&corev1.Secret{}, all, builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool {
			_, ok := o.GetLabels()[clustercommon.LabelKeyClusterCredentialType]
			return ok && o.GetNamespace() == multicluster.ClusterGatewaySecretNamespace
		}))).
		Complete(reconcile.Func(func(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
			return r.Reconcile(ctx, everything)
		}))
}

// notJustSetUp leaves out an update of nothing but what the setup controller records of a Tenant's planes, which no part of
// the plan is computed from. It writes that several times for each Tenant, and a pass here is over every Tenant.
var notJustSetUp = builder.WithPredicates(predicate.Funcs{UpdateFunc: func(e event.UpdateEvent) bool {
	return !equalButSetUp(e.ObjectOld, e.ObjectNew)
}})

func equalButSetUp(a, b client.Object) bool {
	return equality.Semantic.DeepEqual(withoutSetUp(a), withoutSetUp(b))
}

func withoutSetUp(o client.Object) client.Object {
	o = o.DeepCopyObject().(client.Object)
	o.SetResourceVersion("")
	o.SetManagedFields(nil)
	switch x := o.(type) {
	case *v1alpha1.Tenant:
		x.Status.Blueprint = nil
		meta.RemoveStatusCondition(&x.Status.Conditions, "BlueprintReady")
		meta.RemoveStatusCondition(&x.Status.Conditions, operation.ConditionUpgradeHeld)
		if len(x.Status.Conditions) == 0 {
			x.Status.Conditions = nil
		}
	case *v1alpha1.Project:
		x.Status.SetUp, x.Status.LeftByMove = nil, nil
	}
	return o
}

func isNamespaceAccess(cfg *configv1alpha1.Config) bool { return tenancy.PlatformTemplate(cfg) != "" }

// annotate sets want on ns for the keys it may write for p, removing the empty ones, and writes it only when
// that changes something.
func (r *Reconciler) annotate(ctx context.Context, ns *corev1.Namespace, p *v1alpha1.Project, want map[string]string) error {
	if ns.Annotations == nil {
		ns.Annotations = map[string]string{}
	}
	before := fmt.Sprint(ns.Annotations)
	for k, v := range want {
		if !mayAnnotate(ns, p, k) {
			continue
		}
		if v == "" {
			delete(ns.Annotations, k)
		} else {
			ns.Annotations[k] = v
		}
	}
	if fmt.Sprint(ns.Annotations) == before {
		return nil
	}
	return r.Client.Update(ctx, ns)
}

// names lists the objects a sharing rule's globs match, by namespace, group and resource.
func (r *Reconciler) names(ctx context.Context) func(namespace, group, resource string) []string {
	return func(namespace, group, resource string) []string {
		gvk, err := r.Client.RESTMapper().KindFor(schema.GroupVersionResource{Group: group, Resource: resource})
		if err != nil {
			return nil
		}
		list := &metav1.PartialObjectMetadataList{}
		list.SetGroupVersionKind(gvk.GroupVersion().WithKind(gvk.Kind + "List"))
		if err := r.Client.List(ctx, list, client.InNamespace(namespace)); err != nil {
			return nil
		}
		out := make([]string, 0, len(list.Items))
		for _, o := range list.Items {
			out = append(out, o.Name)
		}
		return out
	}
}

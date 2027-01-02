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
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/onclusters"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// ClusterAccess keeps what the Platform's people hold on joined clusters in step with the cluster-access Config.
type ClusterAccess struct {
	Client client.Client
	// Clusters knows which joined clusters are not answering.
	Clusters *Reconciler
	// SpokeClusters is whether the hub has the SpokeCluster kind.
	SpokeClusters bool
}

// registered is a joined cluster and the SpokeCluster that registered it, if one did.
type registered struct {
	onclusters.Cluster
	spoke *unstructured.Unstructured
}

// Reconcile brings the hub and every joined cluster in step. A cluster that cannot be is tried again.
func (a *ClusterAccess) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var cfg configv1alpha1.Config
	err := a.Client.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: onclusters.ConfigName}, &cfg)
	if client.IgnoreNotFound(err) != nil {
		return reconcile.Result{}, err
	}
	clusters, going, err := a.registered(ctx)
	if err != nil {
		return reconcile.Result{}, err
	}
	var raw []byte
	if cfg.Spec.Properties != nil {
		raw = cfg.Spec.Properties.Raw
	}
	rules, err := onclusters.Parse(raw)
	if err != nil {
		klog.ErrorS(err, "Cluster access: the Config is invalid, so what people hold on joined clusters stays as it is", "config", klog.KObj(&cfg))
		if going {
			return reconcile.Result{RequeueAfter: spokeGoingRetry}, nil
		}
		return reconcile.Result{}, nil
	}
	hub, err := a.hub(ctx, clusters)
	if err != nil {
		return reconcile.Result{}, err
	}
	plan := rules.Plan(hub)
	for rule, why := range plan.Problems {
		klog.InfoS("Cluster access: a rule does not give all it names", "rule", rule, "reason", why)
	}
	hubErr := a.sync(ctx, onclusters.OnHub, plan.Hub)
	failed := a.syncClusters(ctx, clusters, plan)
	switch {
	case hubErr != nil:
		return reconcile.Result{}, hubErr
	case going:
		return reconcile.Result{RequeueAfter: spokeGoingRetry}, nil
	case failed:
		return reconcile.Result{RequeueAfter: spokeRetry}, nil
	case len(rules.Rules) > 0:
		// Nothing here is told of a change made on a cluster.
		return reconcile.Result{RequeueAfter: grantResync}, nil
	}
	return reconcile.Result{}, nil
}

// registered are the joined clusters, but those being detached, whose access is taken off here. going reports whether one of
// those has to be tried again.
func (a *ClusterAccess) registered(ctx context.Context) (clusters []registered, going bool, err error) {
	var secrets corev1.SecretList
	if err := a.Client.List(ctx, &secrets, client.InNamespace(multicluster.ClusterGatewaySecretNamespace), client.HasLabels{clustercommon.LabelKeyClusterCredentialType}); err != nil {
		return nil, false, err
	}
	spokes, err := a.spokeClusters(ctx)
	if err != nil {
		return nil, false, err
	}
	slices.SortFunc(secrets.Items, func(x, y corev1.Secret) int { return strings.Compare(x.Name, y.Name) })
	var errs []error
	for _, s := range secrets.Items {
		sc := spokes[s.Annotations[annotationSpokeOwner]]
		if s.DeletionTimestamp != nil {
			continue
		}
		if s.Annotations[onclusters.AnnotationDetaching] == "true" {
			// With no SpokeCluster, whoever detaches it takes the access off.
			if sc != nil {
				again, err := a.letGo(ctx, s.Name, sc)
				going, errs = going || again, append(errs, err)
			}
			continue
		}
		clusters = append(clusters, registered{Cluster: onclusters.Cluster{Name: s.Name, Labels: s.Labels}, spoke: sc})
	}
	return clusters, going, errors.Join(errs...)
}

func (a *ClusterAccess) hub(ctx context.Context, clusters []registered) (onclusters.Hub, error) {
	hub := onclusters.Hub{Roles: map[string]rbacv1.ClusterRole{}, AccessRoles: map[string]bool{}}
	for _, c := range clusters {
		hub.Clusters = append(hub.Clusters, c.Cluster)
	}
	var crs rbacv1.ClusterRoleList
	if err := a.Client.List(ctx, &crs); err != nil {
		return hub, err
	}
	for _, r := range crs.Items {
		hub.Roles[r.Name] = r
	}
	var roles accessv1alpha1.AccessRoleList
	if err := a.Client.List(ctx, &roles, client.InNamespace(oam.SystemDefinitionNamespace)); err != nil {
		return hub, err
	}
	for _, r := range roles.Items {
		hub.AccessRoles[r.Name] = r.DeletionTimestamp == nil
	}
	return hub, nil
}

// syncClusters works on the clusters side by side, so none waits on one that does not answer, and reports whether any
// could not be brought in step.
func (a *ClusterAccess) syncClusters(ctx context.Context, clusters []registered, plan onclusters.Plan) bool {
	errs := make([]error, len(clusters))
	working := make(chan struct{}, clustersAtOnce)
	var wg sync.WaitGroup
	for i, c := range clusters {
		wg.Go(func() {
			want := plan.Clusters[c.Name]
			errs[i] = a.syncCluster(ctx, c, want, working)
			if c.spoke != nil {
				errs[i] = errors.Join(errs[i], a.say(ctx, c.spoke, len(want.Bindings) > 0, errs[i]))
			}
		})
	}
	wg.Wait()
	failed := false
	for i, err := range errs {
		if err != nil {
			failed = true
			klog.ErrorS(err, "Cluster access: bringing a cluster in step", "cluster", clusters[i].Name)
		}
	}
	return failed
}

// syncCluster brings one cluster in step, holding the SpokeCluster that registered it for as long as there is access on it.
func (a *ClusterAccess) syncCluster(ctx context.Context, c registered, want onclusters.Objects, working chan struct{}) error {
	cctx := multicluster.ContextWithClusterName(ctx, c.Name)
	if err := a.Clusters.answers(cctx, c.Name); err != nil {
		return err
	}
	working <- struct{}{}
	defer func() { <-working }()
	sctx, cancel := context.WithTimeout(cctx, clusterSync)
	defer cancel()
	given := len(want.Bindings) > 0
	if c.spoke != nil && given {
		if err := a.hold(ctx, c.spoke, true); err != nil {
			return err
		}
	}
	if err := a.sync(sctx, onclusters.OnCluster, want); err != nil || given || c.spoke == nil {
		return err
	}
	return a.hold(ctx, c.spoke, false)
}

// sync brings what the cluster of ctx has of one half in step with want, and leaves alone what KubeVela did not write.
func (a *ClusterAccess) sync(ctx context.Context, half string, want onclusters.Objects) error {
	ours := client.MatchingLabels{onclusters.Label: half}
	var bindings rbacv1.ClusterRoleBindingList
	if err := a.Client.List(ctx, &bindings, ours); err != nil {
		return err
	}
	var roles rbacv1.ClusterRoleList
	if err := a.Client.List(ctx, &roles, ours); err != nil {
		return err
	}
	// What is taken away goes first, whatever then fails to be written: a binding before the role it is to.
	var errs []error
	remove := func(o client.Object) {
		if err := a.Client.Delete(ctx, o); client.IgnoreNotFound(err) != nil {
			errs = append(errs, fmt.Errorf("removing %s: %w", o.GetName(), err))
		}
	}
	haveBindings, haveRoles := map[string]*rbacv1.ClusterRoleBinding{}, map[string]*rbacv1.ClusterRole{}
	for i := range bindings.Items {
		b := &bindings.Items[i]
		w := slices.IndexFunc(want.Bindings, func(w rbacv1.ClusterRoleBinding) bool { return w.Name == b.Name })
		if w < 0 || want.Bindings[w].RoleRef != b.RoleRef {
			remove(b)
			continue
		}
		haveBindings[b.Name] = b
	}
	for i := range roles.Items {
		r := &roles.Items[i]
		if !slices.ContainsFunc(want.Roles, func(w rbacv1.ClusterRole) bool { return w.Name == r.Name }) {
			remove(r)
			continue
		}
		haveRoles[r.Name] = r
	}
	create := func(o client.Object) {
		err := a.Client.Create(ctx, o)
		if apierrors.IsAlreadyExists(err) {
			err = errors.New("there is one already that KubeVela did not write")
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("writing %s: %w", o.GetName(), err))
		}
	}
	update := func(o client.Object) {
		if err := a.Client.Update(ctx, o); err != nil {
			errs = append(errs, fmt.Errorf("writing %s: %w", o.GetName(), err))
		}
	}
	for i := range want.Roles {
		w := want.Roles[i].DeepCopy()
		if cur := haveRoles[w.Name]; cur == nil {
			create(w)
		} else if !reflect.DeepEqual(cur.Rules, w.Rules) {
			cur.Rules = w.Rules
			update(cur)
		}
	}
	for i := range want.Bindings {
		w := want.Bindings[i].DeepCopy()
		if cur := haveBindings[w.Name]; cur == nil {
			create(w)
		} else if !reflect.DeepEqual(cur.Subjects, w.Subjects) {
			cur.Subjects = w.Subjects
			update(cur)
		}
	}
	return errors.Join(errs...)
}

// SetupWithManager watches the Config, the joined clusters, and the roles the rules name.
func (a *ClusterAccess) SetupWithManager(mgr ctrl.Manager) error {
	all := velaaccess.OnePass(everything)
	only := func(f func(o client.Object) bool) builder.WatchesOption {
		return builder.WithPredicates(predicate.NewPredicateFuncs(f))
	}
	b := ctrl.NewControllerManagedBy(mgr).Named("cluster-access")
	if _, err := mgr.GetRESTMapper().RESTMapping(spokeClusterGVK.GroupKind(), spokeClusterGVK.Version); err == nil {
		a.SpokeClusters = true
		b = b.Watches(newSpokeCluster(), all, builder.WithPredicates(predicate.GenerationChangedPredicate{}))
	} else if !meta.IsNoMatchError(err) {
		return err
	}
	return b.
		Watches(&configv1alpha1.Config{}, all, only(func(o client.Object) bool {
			return o.GetNamespace() == oam.SystemDefinitionNamespace && o.GetName() == onclusters.ConfigName
		})).
		Watches(&corev1.Secret{}, all, only(func(o client.Object) bool {
			_, ok := o.GetLabels()[clustercommon.LabelKeyClusterCredentialType]
			return ok && o.GetNamespace() == multicluster.ClusterGatewaySecretNamespace
		})).
		Watches(&accessv1alpha1.AccessRole{}, all, only(func(o client.Object) bool { return o.GetNamespace() == oam.SystemDefinitionNamespace })).
		Watches(&rbacv1.ClusterRole{}, all).
		Watches(&rbacv1.ClusterRoleBinding{}, all, only(func(o client.Object) bool { return o.GetLabels()[onclusters.Label] != "" })).
		Complete(a)
}

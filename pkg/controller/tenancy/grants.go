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
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	crdv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// grantResync is how often what the Platform's rules give is worked out again with nothing having changed on the hub.
const grantResync = 5 * time.Minute

// kinds lists the clusters' cluster-scoped CRD kinds, only where a rule names a group a CRD may define, and gives why for
// each cluster it could not read: with its kinds unknown, what the rules give there is too.
func (r *Reconciler) kinds(ctx context.Context, clusters []roles.Cluster, rules []accessrules.ClusterScopedRule) (func(cluster string) []tenancy.ClusterKind, map[string]error) {
	defined := func(kind string) bool { return strings.Count(kind, ".") > 2 || strings.HasPrefix(kind, "*.") }
	wanted := func(cluster string) bool {
		return slices.ContainsFunc(rules, func(x accessrules.ClusterScopedRule) bool {
			return (len(x.Clusters) == 0 || slices.Contains(x.Clusters, cluster)) &&
				(slices.ContainsFunc(x.Write, func(w accessrules.KindNames) bool { return defined(w.Kind) }) || slices.ContainsFunc(x.Read, defined))
		})
	}
	var mu sync.Mutex
	found, unread := map[string][]tenancy.ClusterKind{}, map[string]error{}
	working := make(chan struct{}, clustersAtOnce)
	var wg sync.WaitGroup
	for _, c := range clusters {
		if !wanted(c.Name) {
			continue
		}
		wg.Go(func() {
			cctx := multicluster.ContextWithClusterName(ctx, c.Name)
			err := r.answers(cctx, c.Name)
			var out []tenancy.ClusterKind
			if err == nil {
				working <- struct{}{}
				defer func() { <-working }()
				if out, err = r.clusterKinds(cctx); err != nil {
					err = fmt.Errorf("reading its CRDs: %w", err)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				unread[c.Name] = err
				return
			}
			found[c.Name] = out
		})
	}
	wg.Wait()
	return func(cluster string) []tenancy.ClusterKind { return found[cluster] }, unread
}

func (r *Reconciler) clusterKinds(ctx context.Context) ([]tenancy.ClusterKind, error) {
	ctx, cancel := context.WithTimeout(ctx, clusterSync)
	defer cancel()
	var list crdv1.CustomResourceDefinitionList
	if err := r.Client.List(ctx, &list); err != nil {
		return nil, err
	}
	var out []tenancy.ClusterKind
	for _, c := range list.Items {
		if c.Spec.Scope == crdv1.ClusterScoped {
			out = append(out, tenancy.ClusterKind{Group: c.Spec.Group, Kind: c.Spec.Names.Kind, Resource: c.Spec.Names.Plural})
		}
	}
	return out, nil
}

// syncGrants brings what the Platform's rules give projects on the cluster of ctx in step with want. A platform
// namespace missing there is left out until it exists.
func (r *Reconciler) syncGrants(ctx context.Context, want tenancy.ClusterGrants) error {
	var objs []client.Object
	exists := map[string]bool{}
	for i := range want.ClusterRoles {
		objs = append(objs, &want.ClusterRoles[i])
	}
	for i := range want.ClusterRoleBindings {
		objs = append(objs, &want.ClusterRoleBindings[i])
	}
	for i := range want.Roles {
		ns := want.Roles[i].Namespace
		if _, ok := exists[ns]; !ok {
			err := r.Client.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{})
			if client.IgnoreNotFound(err) != nil {
				return err
			}
			exists[ns] = err == nil
		}
		if exists[ns] {
			objs = append(objs, &want.Roles[i])
		}
	}
	for i := range want.RoleBindings {
		if exists[want.RoleBindings[i].Namespace] {
			objs = append(objs, &want.RoleBindings[i])
		}
	}
	// One list of each kind, not a read of each object.
	there := map[string]client.Object{}
	var have []client.Object
	// Bindings come first, so when they go nothing is left bound to a role that is gone.
	for _, list := range []client.ObjectList{&rbacv1.ClusterRoleBindingList{}, &rbacv1.RoleBindingList{}, &rbacv1.ClusterRoleList{}, &rbacv1.RoleList{}} {
		if err := r.Client.List(ctx, list, client.MatchingLabels{tenancy.LabelPlatformRule: "true"}); err != nil {
			return err
		}
		have = append(have, grantsIn(list)...)
	}
	for _, o := range have {
		there[grantKey(o)] = o
	}
	keep := map[string]bool{}
	for _, o := range objs {
		keep[grantKey(o)] = true
		if cur := there[grantKey(o)]; cur != nil && sameGrant(cur, o) {
			continue
		}
		if err := r.ensureGrant(ctx, o.DeepCopyObject().(client.Object)); err != nil {
			return fmt.Errorf("%s: %w", grantKey(o), err)
		}
	}
	for _, o := range have {
		if !keep[grantKey(o)] {
			if err := r.Client.Delete(ctx, o); client.IgnoreNotFound(err) != nil {
				return fmt.Errorf("removing %s: %w", grantKey(o), err)
			}
		}
	}
	return nil
}

func grantKey(o client.Object) string {
	return strings.TrimPrefix(fmt.Sprintf("%T", o), "*v1.") + " " + o.GetNamespace() + "/" + o.GetName()
}

func grantsIn(list client.ObjectList) []client.Object {
	var out []client.Object
	switch l := list.(type) {
	case *rbacv1.ClusterRoleBindingList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *rbacv1.RoleBindingList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *rbacv1.ClusterRoleList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *rbacv1.RoleList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	}
	return out
}

func (r *Reconciler) ensureGrant(ctx context.Context, want client.Object) error {
	cur := reflect.New(reflect.TypeOf(want).Elem()).Interface().(client.Object)
	err := r.Client.Get(ctx, client.ObjectKeyFromObject(want), cur)
	if apierrors.IsNotFound(err) {
		return r.Client.Create(ctx, want)
	}
	if err != nil {
		return err
	}
	if sameGrant(cur, want) {
		return nil
	}
	want.SetResourceVersion(cur.GetResourceVersion())
	return r.Client.Update(ctx, want)
}

func sameGrant(cur, want client.Object) bool {
	if cur.GetLabels()[tenancy.LabelPlatformRule] != "true" {
		return false
	}
	switch c := cur.(type) {
	case *rbacv1.ClusterRole:
		return reflect.DeepEqual(c.Rules, want.(*rbacv1.ClusterRole).Rules)
	case *rbacv1.Role:
		return reflect.DeepEqual(c.Rules, want.(*rbacv1.Role).Rules)
	case *rbacv1.ClusterRoleBinding:
		return reflect.DeepEqual(c.Subjects, want.(*rbacv1.ClusterRoleBinding).Subjects)
	case *rbacv1.RoleBinding:
		return reflect.DeepEqual(c.Subjects, want.(*rbacv1.RoleBinding).Subjects)
	}
	return false
}

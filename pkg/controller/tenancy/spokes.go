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
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// spokeRetry is how soon a cluster that could not be brought in step is tried again.
const spokeRetry = 30 * time.Second

// syncSpokes writes, on every joined cluster, the env binding of each destination the plan allows there that exists,
// and removes the env bindings it no longer wants. It returns a problem per cluster it could not bring in step, and
// whether it withheld an environment whose namespace there is not the project's, taking it off the plan's destinations.
func (r *Reconciler) syncSpokes(ctx context.Context, st *loaded, plan tenancy.Plan) (map[string]string, bool) {
	problems := map[string]string{}
	want, withheld := plan.RemoteDestinations(), false
	for _, c := range st.clusters {
		if c.Name == multicluster.ClusterLocalName {
			continue
		}
		cctx := multicluster.ContextWithClusterName(ctx, c.Name)
		refused, absent, err := r.ownOn(cctx, c.Name, st, plan)
		if err != nil {
			problems[c.Name] = fmt.Sprintf("cluster %s: %v", c.Name, err)
			klog.ErrorS(err, "Tenant controller: making environments' namespaces", "cluster", c.Name)
			continue
		}
		for _, f := range refused {
			withheld = true
			res := plan.Projects[f.project]
			res.Destinations = slices.DeleteFunc(res.Destinations, func(p string) bool { return p == c.Name+"/"+f.namespace })
			withhold(res, c.Name+"/"+f.namespace, f.why)
			res.Problems = append(res.Problems, v1alpha1.ObjectProblem{Kind: "Environment", Name: f.environment, Reason: f.why})
			want[c.Name][f.namespace] = slices.DeleteFunc(want[c.Name][f.namespace], func(p string) bool { return p == f.project })
			if len(want[c.Name][f.namespace]) == 0 {
				delete(want[c.Name], f.namespace)
			}
		}
		if err := r.syncSpoke(cctx, c.Name, want[c.Name], absent, plan.EnvBindings[c.Name]); err != nil {
			problems[c.Name] = err.Error()
			klog.ErrorS(err, "Tenant controller: bringing a spoke's env bindings in step", "cluster", c.Name)
		}
		if err := r.syncGrants(cctx, plan.Granted[c.Name]); err != nil {
			problems[c.Name] = fmt.Sprintf("cluster %s: %v", c.Name, err)
			klog.ErrorS(err, "Tenant controller: bringing what the Platform's rules give in step", "cluster", c.Name)
		}
	}
	return problems, withheld
}

func (r *Reconciler) syncSpoke(ctx context.Context, cluster string, envs map[string][]string, absent map[string]bool, members []rbacv1.RoleBinding) error {
	if len(envs) > 0 {
		if tenancy.SpokeEnforcement == tenancy.SpokeEnforce {
			ok, err := r.canImpersonate(ctx)
			if err != nil {
				return fmt.Errorf("cluster %s: checking its credential: %w", cluster, err)
			}
			if !ok {
				return fmt.Errorf("cluster %s: the hub's credential cannot impersonate there, so the cluster cannot hold a project to its destinations (--spoke-enforcement=enforce)", cluster)
			}
		}
		for _, role := range append([]rbacv1.ClusterRole{tenancy.DeployerRole()}, tenancy.DestinationAccessRoles()...) {
			if err := r.ensureRole(ctx, role); err != nil {
				return fmt.Errorf("cluster %s: %w", cluster, err)
			}
		}
		// What a blueprint stamps on the spoke is guarded there, past the hub's own admission.
		review := &authnv1.SelfSubjectReview{}
		if err := r.Client.Create(ctx, review); err != nil {
			return fmt.Errorf("cluster %s: finding the hub's identity there: %w", cluster, err)
		}
		pols, binds := tenancy.SpokePolicies(append([]string{review.Status.UserInfo.Username}, tenancy.SystemControllers...))
		if err := r.writePolicies(ctx, pols, binds); err != nil {
			return fmt.Errorf("cluster %s: blueprint guard: %w", cluster, err)
		}
	}
	// One list, not a read of each: a cluster may hold thousands, and they seldom change.
	var have rbacv1.RoleBindingList
	if err := r.Client.List(ctx, &have, client.MatchingLabels{tenancy.LabelEnvBinding: "true"}); err != nil {
		return fmt.Errorf("cluster %s: listing env bindings: %w", cluster, err)
	}
	there := make(map[string]*rbacv1.RoleBinding, len(have.Items))
	for i := range have.Items {
		there[have.Items[i].Namespace+"/"+have.Items[i].Name] = &have.Items[i]
	}
	var missing []*rbacv1.RoleBinding
	ensure := func(want *rbacv1.RoleBinding) {
		if cur := there[want.Namespace+"/"+want.Name]; cur == nil || !sameBinding(cur, want) {
			missing = append(missing, want)
		}
	}
	keep := map[string]bool{}
	for _, env := range keys(envs) {
		if absent[env] {
			continue
		}
		for _, project := range envs[env] {
			want := tenancy.DeployerBinding(env, project)
			keep[env+"/"+want.Name] = true
			ensure(want)
		}
	}
	// Members reach their envs as themselves through the gateway, to read and debug what runs there.
	for i := range members {
		b := members[i].DeepCopy()
		if _, ok := envs[b.Namespace]; !ok || absent[b.Namespace] {
			continue
		}
		keep[b.Namespace+"/"+b.Name] = true
		ensure(b)
	}
	if err := each(ctx, missing, func(ctx context.Context, want *rbacv1.RoleBinding) error {
		if err := r.ensureBinding(ctx, want); err != nil {
			return fmt.Errorf("cluster %s: %s/%s: %w", cluster, want.Namespace, want.Name, err)
		}
		return nil
	}); err != nil {
		return err
	}
	for i := range have.Items {
		b := &have.Items[i]
		if !keep[b.Namespace+"/"+b.Name] {
			if err := r.Client.Delete(ctx, b); client.IgnoreNotFound(err) != nil {
				return fmt.Errorf("cluster %s: removing %s/%s: %w", cluster, b.Namespace, b.Name, err)
			}
		}
	}
	return nil
}

func sameBinding(a, b *rbacv1.RoleBinding) bool {
	return reflect.DeepEqual(a.Subjects, b.Subjects) && a.RoleRef == b.RoleRef
}

// ensureBinding creates want, or replaces a binding of that name whose role or subjects differ (a roleRef cannot
// be updated).
func (r *Reconciler) ensureBinding(ctx context.Context, want *rbacv1.RoleBinding) error {
	var cur rbacv1.RoleBinding
	err := r.Client.Get(ctx, client.ObjectKeyFromObject(want), &cur)
	switch {
	case apierrors.IsNotFound(err):
		return r.Client.Create(ctx, want)
	case err != nil:
		return err
	case sameBinding(&cur, want):
		return nil
	}
	if err := r.Client.Delete(ctx, &cur); client.IgnoreNotFound(err) != nil {
		return err
	}
	return r.Client.Create(ctx, want)
}

// canImpersonate asks the cluster whether the hub's credential there may impersonate a ServiceAccount.
func (r *Reconciler) canImpersonate(ctx context.Context) (bool, error) {
	review := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{
		ResourceAttributes: &authzv1.ResourceAttributes{Verb: "impersonate", Resource: "serviceaccounts"}}}
	if err := r.Client.Create(ctx, review); err != nil {
		return false, err
	}
	return review.Status.Allowed, nil
}

func (r *Reconciler) ensureRole(ctx context.Context, want rbacv1.ClusterRole) error {
	var cur rbacv1.ClusterRole
	err := r.Client.Get(ctx, client.ObjectKey{Name: want.Name}, &cur)
	switch {
	case apierrors.IsNotFound(err):
		return r.Client.Create(ctx, &want)
	case err != nil:
		return err
	case !reflect.DeepEqual(cur.Rules, want.Rules):
		cur.Rules = want.Rules
		return r.Client.Update(ctx, &cur)
	}
	return nil
}

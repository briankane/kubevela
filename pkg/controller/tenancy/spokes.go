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
	"sync"
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// spokeRetry is how soon a cluster that could not be brought in step is tried again.
const spokeRetry = 30 * time.Second

// clusterSync bounds bringing one cluster in step. What a pass wrote stands, so the next goes on from there.
const clusterSync = 2 * time.Minute

// clustersAtOnce bounds the clusters read and written together, since each one's bindings are held in memory.
const clustersAtOnce = 8

// clusterAnswer is how long a joined cluster has to answer before a pass leaves it for the next.
var clusterAnswer = 10 * time.Second

var errNoAnswer = errors.New("did not answer")

func noAnswer() error { return fmt.Errorf("%w within %s", errNoAnswer, clusterAnswer) }

// asked runs one read of a cluster, waiting clusterAnswer for it at most: a client's first call to a cluster discovers its
// API, which its context does not bound.
func asked(ctx context.Context, read func(context.Context) error) error {
	actx, cancel := context.WithTimeout(ctx, clusterAnswer)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- read(actx) }()
	var err error
	select {
	case err = <-done:
	case <-actx.Done():
		err = actx.Err()
	}
	if err != nil && ctx.Err() == nil && actx.Err() != nil {
		return noAnswer()
	}
	return err
}

// silentClusters are the clusters that last did not answer, true while one is being asked again.
type silentClusters struct {
	mu     sync.Mutex
	asking map[string]bool
}

// answers reports why the cluster ctx names cannot be worked on, if it cannot. Only the pass that finds a cluster silent
// waits for it: later ones go on without it, and it is asked again behind them until it answers.
func (r *Reconciler) answers(ctx context.Context, cluster string) error {
	ask := func(ctx context.Context) error {
		err := asked(ctx, func(ctx context.Context) error {
			return client.IgnoreNotFound(r.Client.Get(ctx, client.ObjectKey{Name: metav1.NamespaceSystem}, &corev1.Namespace{}))
		})
		r.silent.mu.Lock()
		defer r.silent.mu.Unlock()
		if errors.Is(err, errNoAnswer) {
			if r.silent.asking == nil {
				r.silent.asking = map[string]bool{}
			}
			r.silent.asking[cluster] = false
		} else {
			delete(r.silent.asking, cluster)
		}
		return err
	}
	r.silent.mu.Lock()
	asking, silent := r.silent.asking[cluster]
	if silent {
		r.silent.asking[cluster] = true
	}
	r.silent.mu.Unlock()
	if !silent {
		return ask(ctx)
	}
	if !asking {
		go func() { _ = ask(context.WithoutCancel(ctx)) }()
	}
	return noAnswer()
}

// syncSpokes writes, on every joined cluster, the env binding of each destination the plan allows there that exists,
// and removes the env bindings it no longer wants. Clusters are worked on side by side, so none waits on one that does
// not answer, and those in unread are left as they are. It returns a problem per cluster it could not bring in step, and
// whether it withheld an environment whose namespace there is not the project's, taking it off the plan's destinations.
func (r *Reconciler) syncSpokes(ctx context.Context, st *loaded, plan tenancy.Plan, unread map[string]error) (map[string]string, bool) {
	want := plan.RemoteDestinations()
	type outcome struct {
		refused []refusedEnvironment
		err     error
	}
	out := make([]outcome, len(st.clusters))
	working := make(chan struct{}, clustersAtOnce)
	var wg sync.WaitGroup
	for i, c := range st.clusters {
		if c.Name == multicluster.ClusterLocalName {
			continue
		}
		if err := unread[c.Name]; err != nil {
			out[i].err = err
			continue
		}
		wg.Go(func() {
			cctx := multicluster.ContextWithClusterName(ctx, c.Name)
			if out[i].err = r.answers(cctx, c.Name); out[i].err != nil {
				return
			}
			working <- struct{}{}
			defer func() { <-working }()
			sctx, cancel := context.WithTimeout(cctx, clusterSync)
			defer cancel()
			own, err := tenancy.RunsItsOwnTenants(sctx, r.Client)
			switch {
			case err != nil:
				out[i].err = fmt.Errorf("finding whether it runs its own Tenants: %w", err)
				return
			case own:
				// Its bindings and policies are its own controller's, and look the same as those written from here.
				out[i].refused = ownTenants(st, plan, c, want[c.Name])
				return
			}
			out[i].refused, out[i].err = r.bringInStep(sctx, c.Name, st, plan, want[c.Name])
			if out[i].err != nil && ctx.Err() == nil && sctx.Err() != nil {
				out[i].err = fmt.Errorf("not finished within %s: %w", clusterSync, out[i].err)
			}
		})
	}
	wg.Wait()
	// The plan is only read while clusters are worked on, and changed here.
	problems, withheld := map[string]string{}, false
	for i, c := range st.clusters {
		if err := out[i].err; err != nil {
			problems[c.Name] = fmt.Sprintf("cluster %s: %v", c.Name, err)
			klog.ErrorS(err, "Tenant controller: bringing a cluster in step", "cluster", c.Name)
		}
		for _, f := range out[i].refused {
			withheld = true
			res := plan.Projects[f.project]
			if f.environment != "" && f.elsewhere {
				if res.EnvironmentMessages == nil {
					res.EnvironmentMessages = map[string]string{}
				}
				res.EnvironmentMessages[f.environment] = joinReasons(res.EnvironmentMessages[f.environment], f.why)
			}
			res.Destinations = slices.DeleteFunc(slices.Clone(res.Destinations), func(p string) bool { return p == c.Name+"/"+f.namespace })
			withhold(res, c.Name+"/"+f.namespace, f.why)
			if f.unasked {
				continue
			}
			res.Problems = append(res.Problems, v1alpha1.ObjectProblem{Kind: "Environment", Name: f.environment, Reason: f.why})
		}
	}
	return problems, withheld
}

// bringInStep does all of one cluster's work, and returns the environments refused there. envs, the projects deploying
// to each of its namespaces, is the cluster's own to change; the plan is shared, and only read.
func (r *Reconciler) bringInStep(ctx context.Context, cluster string, st *loaded, plan tenancy.Plan, envs map[string][]string) ([]refusedEnvironment, error) {
	refused, absent, err := r.ownOn(ctx, cluster, st, plan)
	if err != nil {
		return nil, err
	}
	for _, f := range refused {
		envs[f.namespace] = slices.DeleteFunc(envs[f.namespace], func(p string) bool { return p == f.project })
		if len(envs[f.namespace]) == 0 {
			delete(envs, f.namespace)
		}
	}
	return refused, errors.Join(r.syncSpoke(ctx, envs, absent, plan.EnvBindings[cluster]), r.syncGrants(ctx, plan.Granted[cluster]))
}

func (r *Reconciler) syncSpoke(ctx context.Context, envs map[string][]string, absent map[string]bool, members []rbacv1.RoleBinding) error {
	if len(envs) > 0 {
		if tenancy.SpokeEnforcement == tenancy.SpokeEnforce {
			ok, err := r.canImpersonate(ctx)
			if err != nil {
				return fmt.Errorf("checking its credential: %w", err)
			}
			if !ok {
				return errors.New("the hub's credential cannot impersonate there, so the cluster cannot hold a project to its destinations (--spoke-enforcement=enforce)")
			}
		}
		for _, role := range append([]rbacv1.ClusterRole{tenancy.DeployerRole()}, tenancy.DestinationAccessRoles()...) {
			if err := r.ensureRole(ctx, role); err != nil {
				return err
			}
		}
		// What a plane makes on the spoke is guarded there, past the hub's own admission.
		review := &authnv1.SelfSubjectReview{}
		if err := r.Client.Create(ctx, review); err != nil {
			return fmt.Errorf("finding the hub's identity there: %w", err)
		}
		pols, binds := tenancy.SpokePolicies(append([]string{review.Status.UserInfo.Username}, tenancy.SystemControllers...))
		if err := r.writePolicies(ctx, pols, binds); err != nil {
			return fmt.Errorf("blueprint guard: %w", err)
		}
	}
	// One list, not a read of each: a cluster may hold thousands, and they seldom change.
	var have rbacv1.RoleBindingList
	if err := r.Client.List(ctx, &have, client.MatchingLabels{tenancy.LabelEnvBinding: "true"}); err != nil {
		return fmt.Errorf("listing env bindings: %w", err)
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
			return fmt.Errorf("%s/%s: %w", want.Namespace, want.Name, err)
		}
		return nil
	}); err != nil {
		return err
	}
	for i := range have.Items {
		b := &have.Items[i]
		if !keep[b.Namespace+"/"+b.Name] {
			if err := r.Client.Delete(ctx, b); client.IgnoreNotFound(err) != nil {
				return fmt.Errorf("removing %s/%s: %w", b.Namespace, b.Name, err)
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

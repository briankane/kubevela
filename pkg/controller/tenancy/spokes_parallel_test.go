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
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	crdv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// fleet is a client over a store per cluster. A cluster named dead* does not answer, until back:
// a call ends with its context.
type fleet struct {
	client.Client
	mu     sync.Mutex
	stores map[string]client.Client
	hung   atomic.Int32
	back   atomic.Bool
}

func newFleet(objs map[string][]client.Object) *fleet {
	f := &fleet{stores: map[string]client.Client{}}
	at := func(ctx context.Context) (client.Client, error) {
		name := multicluster.ClusterNameInContext(ctx)
		if strings.HasPrefix(name, "dead") && !f.back.Load() {
			f.hung.Add(1)
			<-ctx.Done()
			return nil, ctx.Err()
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.stores[name] == nil {
			f.stores[name] = fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs[name]...).WithStatusSubresource(newSpokeCluster()).Build()
		}
		return f.stores[name], nil
	}
	f.Client = fake.NewClientBuilder().WithScheme(common.Scheme).WithInterceptorFuncs(interceptor.Funcs{
		Get: func(ctx context.Context, _ client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			c, err := at(ctx)
			if err != nil {
				return err
			}
			return c.Get(ctx, key, o, opts...)
		},
		List: func(ctx context.Context, _ client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			c, err := at(ctx)
			if err != nil {
				return err
			}
			return c.List(ctx, l, opts...)
		},
		Create: func(ctx context.Context, _ client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			c, err := at(ctx)
			if err != nil {
				return err
			}
			switch r := o.(type) {
			case *authorizationv1.SelfSubjectAccessReview:
				r.Status.Allowed = true
				return nil
			case *authenticationv1.SelfSubjectReview:
				return nil
			}
			return c.Create(ctx, o, opts...)
		},
		Update: func(ctx context.Context, _ client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			c, err := at(ctx)
			if err != nil {
				return err
			}
			return c.Update(ctx, o, opts...)
		},
		Delete: func(ctx context.Context, _ client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
			c, err := at(ctx)
			if err != nil {
				return err
			}
			return c.Delete(ctx, o, opts...)
		},
		SubResourceUpdate: func(ctx context.Context, _ client.Client, sub string, o client.Object, opts ...client.SubResourceUpdateOption) error {
			c, err := at(ctx)
			if err != nil {
				return err
			}
			return c.SubResource(sub).Update(ctx, o, opts...)
		},
	}).Build()
	return f
}

func answerWithin(t *testing.T, d time.Duration) {
	was := clusterAnswer
	clusterAnswer = d
	t.Cleanup(func() { clusterAnswer = was })
}

func fleetOf(names ...string) []roles.Cluster {
	out := []roles.Cluster{{Name: multicluster.ClusterLocalName}}
	for _, n := range names {
		out = append(out, roles.Cluster{Name: n})
	}
	return out
}

// deploysTo is a project t-web deploying to its own namespace on each cluster.
func deploysTo(clusters []roles.Cluster) (*loaded, tenancy.Plan) {
	var at []string
	for _, c := range clusters {
		if c.Name != multicluster.ClusterLocalName {
			at = append(at, c.Name+"/t-web")
		}
	}
	st := &loaded{clusters: clusters, tenants: map[string]*v1alpha1.Tenant{"t": {ObjectMeta: metav1.ObjectMeta{Name: "t"}}},
		projects: map[string]*v1alpha1.Project{"t-web": {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-t", Name: "web"}, Status: v1alpha1.ProjectStatus{Namespace: "t-web"}}}}
	return st, tenancy.Plan{Projects: map[string]*tenancy.ProjectResult{"t-web": {Destinations: at,
		EnvironmentDestinations: map[string][]string{v1alpha1.DefaultEnvironment: at}}}}
}

// itsNamespace is the project's namespace as KubeVela made it on a cluster.
func itsNamespace(st *loaded, plan tenancy.Plan, cluster string) *corev1.Namespace {
	return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "t-web", Labels: places(st, plan, cluster)["t-web"].Labels()}}
}

func TestUnreachableClustersHoldUpNoOther(t *testing.T) {
	answerWithin(t, 2*time.Second)
	var names []string
	for i := 0; i < 3*clustersAtOnce; i++ {
		names = append(names, fmt.Sprintf("dead%d", i))
	}
	clusters := fleetOf(append(names, "dev")...)
	st, plan := deploysTo(clusters)
	f := newFleet(map[string][]client.Object{"dev": {itsNamespace(st, plan, "dev")}})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	start, dev := time.Now(), make(chan time.Duration, 1)
	go func() {
		defer close(dev)
		for ctx.Err() == nil {
			var b rbacv1.RoleBinding
			want := tenancy.DeployerBinding("t-web", "t-web")
			if f.Get(multicluster.ContextWithClusterName(ctx, "dev"), client.ObjectKeyFromObject(want), &b) == nil {
				dev <- time.Since(start)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	problems, _ := (&Reconciler{Client: f}).syncSpokes(ctx, st, plan, nil)
	took := time.Since(start)
	require.Less(t, took, 5*time.Second, "however many do not answer, a pass waits for them once")
	wrote, ok := <-dev
	require.True(t, ok, "the cluster that answers has its binding")
	require.Less(t, wrote, clusterAnswer, "one that answers is not kept waiting")
	require.Len(t, problems, len(names))
	require.Equal(t, "cluster dead0: did not answer within 2s", problems["dead0"])
	require.Equal(t, int32(len(names)), f.hung.Load(), "each is asked once")
}

// What each cluster refuses reaches the plan, whatever order they answer in.
func TestEveryClustersRefusalsReachThePlan(t *testing.T) {
	var names []string
	for i := 0; i < 20; i++ {
		names = append(names, fmt.Sprintf("c%02d", i))
	}
	st, plan := deploysTo(fleetOf(names...))
	objs := map[string][]client.Object{}
	for i, n := range names {
		ns := itsNamespace(st, plan, n)
		if i%2 == 0 {
			ns.Labels = nil
		}
		objs[n] = []client.Object{ns}
	}
	problems, withheld := (&Reconciler{Client: newFleet(objs)}).syncSpokes(context.Background(), st, plan, nil)
	require.Empty(t, problems)
	require.True(t, withheld)
	res := plan.Projects["t-web"]
	require.Len(t, res.Destinations, 10)
	require.Len(t, res.EnvironmentDestinations[v1alpha1.DefaultEnvironment], 10)
	require.Len(t, res.Problems, 10)
	for i, p := range res.Problems {
		require.Contains(t, p.Reason, names[2*i], "in the clusters' order")
	}
}

// A cluster whose CRDs could not be read keeps what the Platform's rules gave there.
func TestAClusterWhoseKindsAreUnknownKeepsItsGrants(t *testing.T) {
	answerWithin(t, 200*time.Millisecond)
	rules := []accessrules.ClusterScopedRule{{Write: []accessrules.KindNames{{Kind: "*.example.com"}}}}
	crd := &crdv1.CustomResourceDefinition{ObjectMeta: metav1.ObjectMeta{Name: "widgets.a.example.com"}, Spec: crdv1.CustomResourceDefinitionSpec{
		Group: "a.example.com", Scope: crdv1.ClusterScoped, Names: crdv1.CustomResourceDefinitionNames{Kind: "Widget", Plural: "widgets"}}}
	given := &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "given", Labels: map[string]string{tenancy.LabelPlatformRule: "true"}}}
	f := newFleet(map[string][]client.Object{"dev": {crd}, "blip": {given}})
	r := &Reconciler{Client: f}
	clusters := fleetOf("dev", "dead0", "blip")

	kinds, unread := r.kinds(context.Background(), clusters, rules)
	require.Len(t, kinds("dev"), 1)
	require.Empty(t, kinds("dead0"))
	require.Equal(t, map[string]error{"dead0": noAnswer()}, unread)

	st, plan := deploysTo(clusters)
	plan.Projects = map[string]*tenancy.ProjectResult{}
	problems, _ := r.syncSpokes(context.Background(), st, plan, map[string]error{"dead0": noAnswer(), "blip": errors.New("reading its CRDs: reset")})
	require.Equal(t, "cluster blip: reading its CRDs: reset", problems["blip"])
	require.NoError(t, f.Get(multicluster.ContextWithClusterName(context.Background(), "blip"), client.ObjectKeyFromObject(given), &rbacv1.ClusterRole{}))
}

func TestAReadThatIgnoresItsContextIsLeft(t *testing.T) {
	answerWithin(t, 50*time.Millisecond)
	release := make(chan struct{})
	defer close(release)
	start := time.Now()
	err := asked(context.Background(), func(context.Context) error { <-release; return nil })
	require.Equal(t, noAnswer(), err)
	require.Less(t, time.Since(start), 5*time.Second)
	refused := errors.New("refused")
	require.Equal(t, refused, asked(context.Background(), func(context.Context) error { return refused }), "its own error is kept")
}

// Only the pass that finds a cluster silent waits for it.
func TestASilentClusterIsWaitedForOnce(t *testing.T) {
	answerWithin(t, time.Second)
	st, plan := deploysTo(fleetOf("dead0"))
	f := newFleet(map[string][]client.Object{"dead0": {itsNamespace(st, plan, "dead0")}})
	r := &Reconciler{Client: f}
	pass := func() (string, time.Duration) {
		start := time.Now()
		problems, _ := r.syncSpokes(context.Background(), st, plan, nil)
		return problems["dead0"], time.Since(start)
	}
	why, _ := pass()
	require.Equal(t, "cluster dead0: did not answer within 1s", why)
	for i := 0; i < 5; i++ {
		why, took := pass()
		require.Equal(t, "cluster dead0: did not answer within 1s", why)
		require.Less(t, took, 500*time.Millisecond)
	}
	require.LessOrEqual(t, f.hung.Load(), int32(2), "and one question at a time is out to it")

	f.back.Store(true)
	require.Eventually(t, func() bool { why, _ := pass(); return why == "" }, 20*time.Second, 50*time.Millisecond, "once it answers it is brought in step")
	want := tenancy.DeployerBinding("t-web", "t-web")
	require.NoError(t, f.Get(multicluster.ContextWithClusterName(context.Background(), "dead0"), client.ObjectKeyFromObject(want), &rbacv1.RoleBinding{}))
}

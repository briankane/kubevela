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

package clusterpool

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apiserver/pkg/endpoints/request"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"k8s.io/utils/ptr"
	clusterv1 "open-cluster-management.io/api/cluster/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/yaml"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	poolmember "github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

const poolYAML = `
metadata: {name: web, namespace: infra, uid: pool}
spec:
  replicas: 2
  template:
    labels: {region: eu}
    placementLabels: {pool: web}
    spec:
      mode: provision
      credential: {type: credentialProvider, credentialProvider: {name: vcluster, config: {name: $(context.cluster.name), namespace: "$(context.planes.cluster.namespace)", pool: "$(context.pool.name)"}}}
      properties: {cluster: {release: "$(context.cluster.name)", namespace: "vcluster-$(context.cluster.name)"}}
      blueprintRef: {name: standard, revision: standard-v1.0.0}
`

// takesDown keeps a member until what makes its cluster is gone.
const takesDown = "cluster.oam.dev/blueprint"

// world is a hub where the clusters asked for come up, connect, and go.
type world struct {
	*testing.T
	client.Client
	r *Reconciler
	// events are what happened to the members, in order.
	events []string
	// Clusters are not made while it is stuck, and an Application that is to stay does not leave one.
	stuck, stay bool
	// runs counts the runs of Applications.
	runs map[string]int
	// time is a second on after every look.
	time time.Time
	// next is how soon the pool asked to be looked at again.
	next time.Duration
	// sick are the clusters no Application is healthy on, and down those that are not healthy themselves.
	sick, down func(sc *v1beta1.SpokeCluster) bool
	// prompt is how many runs start in the second they were asked for, and bare has the shop report nothing of its clusters.
	prompt int
	bare   bool
	// lag has cluster-gateway's records of the clusters stay as they are.
	lag bool
	// millicores are what the Pods of every member use, and unmeasured has no metrics for them.
	millicores int
	unmeasured bool
	// refuse is an error for a write of an Application's status, or nil.
	refuse func() error
	// given has the blueprint of a member that is looked at brought to what the member asks for, or say why not.
	given func(sc *v1beta1.SpokeCluster)
	// component is what the shop has on a member, or "" where its tracker doesn't say.
	component string
	// data are the members with a bound volume claim, and away those that do not answer.
	data, away map[string]bool
}

func newWorld(t *testing.T, change func(p *v1beta1.ClusterPool)) *world {
	t.Helper()
	s := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(s))
	require.NoError(t, clusterv1.Install(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	pool := &v1beta1.ClusterPool{}
	require.NoError(t, yaml.UnmarshalStrict([]byte(poolYAML), pool))
	if change != nil {
		change(pool)
	}
	w := &world{T: t, runs: map[string]int{}, time: time.Now()}
	w.Client = fake.NewClientBuilder().WithScheme(s).WithObjects(pool,
		// Anybody's label makes nothing the pool's.
		&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "theirs", Labels: map[string]string{v1beta1.LabelClusterPool: "web"}}},
		shop("shop", `{"clusterLabelSelector":{"pool":"web"}}`), shop("other", `{"clusterLabelSelector":{"pool":"batch"}}`), shop("named", `{"clusters":["local"]}`),
	).WithStatusSubresource(&v1beta1.ClusterPool{}, &v1beta1.SpokeCluster{}, &v1beta1.Application{}, &v1beta1.SharedInfrastructure{}, &v2alpha1.Operation{}).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			w.note("make", o)
			o.SetUID(types.UID(o.GetName()))
			if op, ok := o.(*v2alpha1.Operation); ok {
				if who, ok := request.UserFrom(ctx); ok {
					op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who.GetName()}
				}
			}
			if sc, ok := o.(*v1beta1.SpokeCluster); ok && sc.Labels[v1beta1.LabelClusterPool] != "" {
				sc.Finalizers = []string{takesDown}
			}
			o.SetCreationTimestamp(metav1.Now())
			return c.Create(ctx, o, opts...)
		},
		SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
			if _, ok := o.(*v1beta1.Application); ok && w.refuse != nil {
				if err := w.refuse(); err != nil {
					return err
				}
			}
			return c.SubResource(sub).Patch(ctx, o, p, opts...)
		},
		Delete: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
			w.note("delete", o)
			return c.Delete(ctx, o, opts...)
		},
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if claims, ok := l.(*corev1.PersistentVolumeClaimList); ok {
				cluster, _ := pkgmulticluster.ClusterFrom(ctx)
				if w.away[cluster] {
					return errors.New("no answer")
				}
				if w.data[cluster] {
					claims.Items = []corev1.PersistentVolumeClaim{{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}}
				}
				return nil
			}
			u, ok := l.(*unstructured.UnstructuredList)
			if !ok {
				return c.List(ctx, l, opts...)
			}
			cluster, _ := pkgmulticluster.ClusterFrom(ctx)
			require.True(t, strings.HasPrefix(cluster, "web-"), "metrics are read in the member, not in %q", cluster)
			if w.unmeasured {
				return errors.New("no metrics")
			}
			u.Items = []unstructured.Unstructured{{Object: map[string]any{"containers": []any{
				map[string]any{"usage": map[string]any{"cpu": fmt.Sprintf("%dm", w.millicores-1), "memory": "1Mi"}}, map[string]any{"usage": map[string]any{"cpu": "1000000n"}}}}}}
			return nil
		},
	}).Build()
	w.r = &Reconciler{Client: w.Client, APIReader: w.Client, now: func() time.Time { return w.time }}
	return w
}

func shop(name, placement string) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, Annotations: map[string]string{oam.AnnotationApplicationUsername: "ann"}},
		Spec: v1beta1.ApplicationSpec{Policies: []v1beta1.AppPolicy{{Name: "place", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(placement)}}}}}
}

func (w *world) note(what string, o client.Object) {
	if o.GetNamespace() == "infra" && strings.HasPrefix(o.GetName(), "web-") {
		w.events = append(w.events, what+" "+strings.TrimPrefix(fmt.Sprintf("%T", o), "*v1beta1."))
	}
}

func (w *world) pool() *v1beta1.ClusterPool {
	w.Helper()
	p := &v1beta1.ClusterPool{}
	require.NoError(w, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "web"}, p))
	return p
}

func (w *world) edit(how func(p *v1beta1.ClusterPool)) {
	w.Helper()
	p := w.pool()
	how(p)
	status := p.Status.DeepCopy()
	require.NoError(w, w.Update(context.Background(), p))
	p.Status = *status
	require.NoError(w, w.Status().Update(context.Background(), p))
}

func (w *world) app(ns, name string) *v1beta1.Application {
	w.Helper()
	a := &v1beta1.Application{}
	require.NoError(w, w.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: name}, a))
	return a
}

func (w *world) spoke(name string) *v1beta1.SpokeCluster {
	w.Helper()
	sc := &v1beta1.SpokeCluster{}
	require.NoError(w, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: name}, sc))
	return sc
}

func (w *world) spokes() []v1beta1.SpokeCluster {
	w.Helper()
	var l v1beta1.SpokeClusterList
	require.NoError(w, w.Client.List(context.Background(), &l))
	return l.Items
}

// turn has the pool looked at n times, and everything else do its part after each.
func (w *world) turn(n int) {
	w.Helper()
	ctx := context.Background()
	for range n {
		res, err := w.r.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Namespace: "infra", Name: "web"}})
		require.NoError(w, err)
		w.next = res.RequeueAfter
		w.time = w.time.Add(time.Second)
		var secrets corev1.SecretList
		require.NoError(w, w.Client.List(ctx, &secrets))
		live := map[string]bool{}
		for _, sc := range w.spokes() {
			live[sc.Name] = true
			if sc.DeletionTimestamp != nil && len(sc.Finalizers) > 0 {
				if slices.Contains(sc.Finalizers, v1beta1.SpokeClusterRemovalFinalizer) {
					sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeDegraded, Message: "deletion blocked: waits for Operation infra/export"}
					require.NoError(w, w.Status().Update(ctx, &sc))
					// It stays connected, so its record follows it.
					require.NoError(w, w.Update(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: sc.Name, Labels: sc.Labels}}))
					continue
				}
				// It is seen going once before it is gone.
				if sc.Status.Health != nil && sc.Status.Health.Message == "deleting: plane cluster" {
					sc.Finalizers = nil
					require.NoError(w, w.Update(ctx, &sc))
					continue
				}
				sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing, Message: "deleting: plane cluster"}
				require.NoError(w, w.Status().Update(ctx, &sc))
				continue
			}
			if sc.Spec.Mode == v1beta1.SpokeClusterModeProvision && sc.Status.DispatchedRevision == "" {
				sc.Status.DispatchedRevision = "standard-v1.0.0"
				sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "cluster", Stage: v1beta1.ClusterPlaneProvision, Phase: v1beta1.SpokePlaneProgressing}}
			}
			if w.stuck && sc.Status.Connection == "" {
				require.NoError(w, w.Status().Update(ctx, &sc))
				continue
			}
			for i := range sc.Status.Planes {
				sc.Status.Planes[i].Phase = v1beta1.SpokePlaneHealthy
			}
			// What a plane has on a member is recorded as an Application's is, with the SpokeCluster's UID.
			plane := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: sc.Name + "-base", Labels: map[string]string{
				oam.LabelAppName: sc.Name + "-base", oam.LabelAppNamespace: sc.Namespace, oam.LabelAppUID: string(sc.UID)}}}
			plane.Spec.ManagedResources = []v1beta1.ManagedResource{{ClusterObjectReference: common.ClusterObjectReference{Cluster: sc.Name}}}
			require.NoError(w, client.IgnoreAlreadyExists(w.Client.Create(ctx, plane)))
			if sc.Status.Connection == "" {
				sc.Status.Connection, sc.Status.Health = v1beta1.ConnectionStateConnected, &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing}
			} else if sc.Status.Connection == v1beta1.ConnectionStateConnected {
				sc.Status.Health.Status = v1beta1.SpokeHealthy
				if w.down != nil && w.down(&sc) {
					sc.Status.Health.Status = v1beta1.SpokeDegraded
				}
			}
			if w.given != nil {
				w.given(&sc)
			}
			require.NoError(w, w.Status().Update(ctx, &sc))
			if w.lag {
				continue
			}
			record := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: sc.Name, Labels: sc.Labels}}
			if err := w.Create(ctx, record.DeepCopy()); err != nil {
				require.NoError(w, w.Update(ctx, record))
			}
		}
		for i := range secrets.Items {
			if !live[secrets.Items[i].Name] {
				require.NoError(w, w.Delete(ctx, &secrets.Items[i]))
			}
		}
		var apps v1beta1.ApplicationList
		require.NoError(w, w.Client.List(ctx, &apps))
		for i := range apps.Items {
			a := &apps.Items[i]
			if a.Status.Workflow == nil && !w.stay {
				// It runs on every member that is open when it is had to place again.
				w.runs[a.Name]++
				a.Status.Workflow = &common.WorkflowStatus{Finished: true, StartTime: metav1.NewTime(w.time)}
				if w.prompt > 0 {
					w.prompt--
					a.Status.Workflow.StartTime = metav1.NewTime(w.time.Add(-time.Second).Truncate(time.Second))
				}
				if a.Name == "shop" {
					w.track(a)
				}
			}
			if a.Name == "shop" && !w.bare {
				a.Status.Services = nil
				for _, sc := range w.spokes() {
					a.Status.Services = append(a.Status.Services, common.ApplicationComponentStatus{Name: "shop", Cluster: sc.Name, Healthy: w.sick == nil || !w.sick(&sc)})
				}
			}
			require.NoError(w, w.Status().Update(ctx, a))
		}
	}
}

func (w *world) counts() string {
	s := w.pool().Status
	return fmt.Sprintf("%d wanted, %d there, %d ready", s.DesiredReplicas, s.Replicas, s.ReadyReplicas)
}

// track applies what a has to every member that is open, as the same generation of it: nothing is taken off the others.
func (w *world) track(a *v1beta1.Application) {
	w.Helper()
	keeper, err := appkeeper.New(context.Background(), w.Client, a)
	require.NoError(w, err)
	for _, sc := range w.spokes() {
		if sc.Labels["pool"] != "web" {
			continue
		}
		o := &unstructured.Unstructured{Object: map[string]any{"apiVersion": "v1", "kind": "ConfigMap", "metadata": map[string]any{"namespace": a.Namespace, "name": sc.Name}}}
		if w.component != "" {
			o.SetLabels(map[string]string{oam.LabelAppComponent: w.component})
		}
		oam.SetCluster(o, sc.Name)
		require.NoError(w, keeper.Dispatch(context.Background(), []*unstructured.Unstructured{o}, nil))
	}
}

// where is how many members the shop is on.
func (w *world) where() int {
	w.Helper()
	var l corev1.ConfigMapList
	require.NoError(w, w.Client.List(context.Background(), &l, client.InNamespace("team")))
	return len(l.Items)
}

func TestMembersAreMadeAndOpened(t *testing.T) {
	w := newWorld(t, nil)
	w.stuck = true
	w.turn(3)
	require.Equal(t, "2 wanted, 2 there, 0 ready", w.counts())
	require.Len(t, w.spokes(), 2)
	m := w.pool().Status.Members[0]
	require.Equal(t, "Creating: plane cluster is not healthy", string(m.Phase)+": "+m.Message)
	w.stuck = false
	w.turn(1)
	sc := w.spokes()[0]
	require.Equal(t, map[string]string{"region": "eu", v1beta1.LabelClusterPool: "web", v1beta1.LabelClusterPoolIndex: sc.Labels[v1beta1.LabelClusterPoolIndex]}, sc.Labels, "not open before its blueprint is healthy")
	require.JSONEq(t, `{"name":"`+sc.Name+`","namespace":"$(context.planes.cluster.namespace)","pool":"web"}`, string(sc.Spec.Credential.CredentialProvider.Config.Raw), "it works the rest out itself")
	require.JSONEq(t, `{"cluster":{"release":"`+sc.Name+`","namespace":"vcluster-`+sc.Name+`"}}`, string(sc.Spec.Properties.Raw))
	require.Equal(t, v1beta1.ProvisionDeletionPolicyDelete, sc.Spec.Provision.DeletionPolicy)
	require.Equal(t, 1, w.runs["shop"])
	w.turn(1)
	w.lag = true
	w.turn(4)
	require.Equal(t, "web", w.spokes()[0].Labels["pool"])
	require.Equal(t, 1, w.runs["shop"], "a topology would not find it yet")
	w.lag = false
	w.turn(5)
	require.Equal(t, "2 wanted, 2 there, 2 ready", w.counts())
	require.Equal(t, "web", w.spokes()[0].Labels["pool"])
	require.Equal(t, 2, w.where())
	require.Equal(t, "ann", w.app("team", "shop").Annotations[oam.AnnotationApplicationUsername])
	require.Equal(t, map[string]int{"shop": 2, "other": 1, "named": 1, "theirs": 1}, w.runs, "once is enough for both members")
	w.turn(3)
	require.Equal(t, 2, w.runs["shop"])
	require.NotContains(t, w.app("team", "shop").Annotations, oam.AnnotationPublishVersion, "pinned, what it is changed to would not run")
	require.Equal(t, []string{"make SpokeCluster", "make SpokeCluster"}, w.events)
}

func TestScale(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	first := w.spokes()
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(3)) })
	w.turn(8)
	require.Equal(t, "3 wanted, 3 there, 3 ready", w.counts())
	require.Equal(t, 3, w.where())
	for i, sc := range first {
		require.NoError(t, w.Get(context.Background(), client.ObjectKeyFromObject(&sc), &sc))
		sc.CreationTimestamp = metav1.NewTime(time.Now().Add(-time.Duration(i+1) * time.Hour))
		require.NoError(t, w.Update(context.Background(), &sc))
	}

	w.events, w.stay = nil, true
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(5)
	require.Equal(t, "1 wanted, 1 there, 1 ready", w.counts())
	require.Empty(t, w.events, "nothing is taken from under an Application")
	require.Contains(t, fmt.Sprint(w.pool().Status.Members), "moving Applications off: team/shop")
	w.stay = false
	w.turn(6)
	require.Len(t, w.spokes(), 1)
	require.Len(t, w.pool().Status.Members, 1)
	require.Equal(t, 1, w.where())
	require.Equal(t, first[1].Name, w.spokes()[0].Name, "the oldest stays")
	require.Equal(t, []string{"delete SpokeCluster", "delete SpokeCluster"}, w.events)
}

// What an Application has on a member is in its trackers: its status forgets that when its workflow starts again.
func TestAMemberIsEmptyOnceNothingIsTrackedOnIt(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	w.stay = true
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(6)
	require.Nil(t, w.app("team", "shop").Status.Workflow, "it was had to run")
	require.Len(t, w.spokes(), 2)
	require.Equal(t, 2, w.where(), "it is not placed anywhere else before it has run")
	w.stay = false
	w.turn(6)
	require.Len(t, w.spokes(), 1)
	require.Equal(t, 1, w.where())
}

// One whose run waits, for an approval say, keeps what it has there until that is over.
func TestAMemberWaitsForARunThatWaits(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	shop := w.app("team", "shop")
	shop.Status.Workflow.Finished = false
	require.NoError(t, w.Status().Update(context.Background(), shop))
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(8)
	require.Len(t, w.spokes(), 2)
	require.Equal(t, 2, w.where())
}

// What an Application has there that is on its way out, a load balancer say, is waited for.
func TestAMemberWaitsForWhatIsBeingRemoved(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	var l corev1.ConfigMapList
	require.NoError(t, w.Client.List(context.Background(), &l, client.InNamespace("team")))
	hold := func(on bool) {
		for _, cm := range l.Items {
			require.NoError(t, client.IgnoreNotFound(w.Get(context.Background(), client.ObjectKeyFromObject(&cm), &cm)))
			cm.Finalizers = nil
			if on {
				cm.Finalizers = []string{"example.com/lb"}
			}
			require.NoError(t, client.IgnoreNotFound(w.Update(context.Background(), &cm)))
		}
	}
	hold(true)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(8)
	require.Len(t, w.spokes(), 2)
	require.Contains(t, fmt.Sprint(w.pool().Status.Members), "moving Applications off: team/shop")
	hold(false)
	w.turn(6)
	require.Len(t, w.spokes(), 1)
	require.Equal(t, 1, w.where())
}

// What placement moves is taken off by the Application's own controller, which may have it wait.
func TestAMemberWaitsForWhatIsMovedOff(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) { p.Spec.DrainTimeout = &metav1.Duration{Duration: time.Hour} })
	w.component = "db"
	w.turn(8)
	all := []string{w.spokes()[0].Name, w.spokes()[1].Name}
	leaving := func(names ...string) {
		shop := w.app("team", "shop")
		shop.Status.Placements = []common.ComponentPlacement{{Component: "db", Topology: "place", Leaving: names}, {Component: "web", Topology: "place", Leaving: all}}
		require.NoError(t, w.Status().Update(context.Background(), shop))
	}
	leaving(all...)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(8)
	require.Len(t, w.spokes(), 2)
	require.Equal(t, 2, w.where())
	require.Contains(t, fmt.Sprint(w.pool().Status.Members), "moving Applications off: team/shop")
	leaving()
	w.turn(6)
	require.Len(t, w.spokes(), 1)
	require.Equal(t, 1, w.where())
}

func TestDrainTimeout(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) { p.Spec.DrainTimeout = &metav1.Duration{Duration: time.Minute} })
	w.turn(8)
	w.stay = true
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(4)
	require.Len(t, w.spokes(), 2)
	for _, sc := range w.spokes() {
		if sc.Annotations[v1beta1.AnnotationPoolMemberLeaving] != "" {
			sc.Annotations[v1beta1.AnnotationPoolMemberLeaving] = time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339)
			require.NoError(t, w.Update(context.Background(), &sc))
		}
	}
	w.turn(3)
	require.Len(t, w.spokes(), 1)
}

// A backup, say, that has yet to be made of what an Application has on a member.
func TestDrainTimeoutWaitsForAnOperation(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	w := newWorld(t, func(p *v1beta1.ClusterPool) { p.Spec.DrainTimeout = &metav1.Duration{Duration: time.Minute} })
	w.component = "db"
	w.turn(8)
	w.stay = true
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(4)
	var ops []*v2alpha1.Operation
	for _, sc := range w.spokes() {
		if sc.Annotations[v1beta1.AnnotationPoolMemberLeaving] == "" {
			continue
		}
		op := operation.NewLeaving("backup", w.app("team", "shop"), operation.Left{Component: "db", Cluster: sc.Name, Is: v2alpha1.OperationLeavingComponent{Type: "worker", Revision: "shop-v1"}}, 0)
		require.NoError(t, w.Create(context.Background(), op))
		ops = append(ops, op)
		sc.Annotations[v1beta1.AnnotationPoolMemberLeaving] = time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339)
		require.NoError(t, w.Update(context.Background(), &sc))
	}
	require.Len(t, ops, 1)
	w.turn(4)
	require.Len(t, w.spokes(), 2)
	require.Contains(t, fmt.Sprint(w.pool().Status.Members), "moving Applications off: team/shop (waits for Operation team/"+ops[0].Name+")")

	ops[0].Status.Skipped = &v2alpha1.OperationSkipped{}
	require.NoError(t, w.Status().Update(context.Background(), ops[0]))
	w.turn(4)
	require.Len(t, w.spokes(), 1)
}

func TestAMemberThatGoesIsReplaced(t *testing.T) {
	for name, lose := range map[string]func(w *world, sc *v1beta1.SpokeCluster) error{
		"deleted": func(w *world, sc *v1beta1.SpokeCluster) error { return w.Client.Delete(context.Background(), sc) },
		"marked by hand": func(w *world, sc *v1beta1.SpokeCluster) error {
			sc.Annotations[v1beta1.AnnotationPoolMemberLeaving] = "please"
			return w.Update(context.Background(), sc)
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, nil)
			w.turn(8)
			gone := w.spokes()[0]
			require.NoError(t, lose(w, gone.DeepCopy()))
			w.turn(12)
			require.Equal(t, "2 wanted, 2 there, 2 ready", w.counts())
			require.Len(t, w.pool().Status.Members, 2)
			for _, sc := range w.spokes() {
				require.NotEqual(t, gone.Name, sc.Name)
			}
		})
	}
}

// One that is only cut off keeps what it has: it is not deleted for it.
func TestACutOffMemberStays(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	w.events = nil
	sc := w.spokes()[0]
	sc.Status.Connection = v1beta1.ConnectionStateDisconnected
	require.NoError(t, w.Status().Update(context.Background(), &sc))
	require.NoError(t, w.Get(context.Background(), client.ObjectKeyFromObject(&sc), &sc))
	sc.CreationTimestamp = metav1.NewTime(time.Now().Add(-time.Hour))
	require.NoError(t, w.Update(context.Background(), &sc))
	w.turn(4)
	require.Equal(t, "2 wanted, 2 there, 1 ready", w.counts())
	require.Empty(t, w.events)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(6)
	require.NotEqual(t, sc.Name, w.spokes()[0].Name, "it is the first to go when fewer are wanted")
}

func TestAMemberInARolloutStays(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	ro := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "roll", UID: "roll"}}
	require.NoError(t, w.Client.Create(context.Background(), ro))
	ro.UID = "roll"
	require.NoError(t, w.Update(context.Background(), ro))
	for _, sc := range w.spokes() {
		sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "roll", UID: "roll"}
		require.NoError(t, w.Status().Update(context.Background(), &sc))
	}
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(5)
	require.Len(t, w.spokes(), 2)
	require.Contains(t, w.pool().Status.Message, "waiting for rollouts to finish")
	require.NoError(t, w.Client.Delete(context.Background(), ro))
	w.turn(8)
	require.Len(t, w.spokes(), 1)
	require.Empty(t, w.pool().Status.Message)
}

// A member that another cluster relies on is passed over, and one that is had to go waits until nothing does.
func TestAMemberThatOthersRequireStays(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	a := w.spokes()[0].Name
	uses := func(use v1beta1.ClusterRequirementUse, names ...string) {
		t.Helper()
		sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "app"}}
		require.NoError(t, client.IgnoreNotFound(w.Get(context.Background(), client.ObjectKeyFromObject(sc), sc)))
		if sc.UID == "" {
			require.NoError(t, w.Create(context.Background(), sc))
		}
		sc.Status.Connection, sc.Status.Health = v1beta1.ConnectionStateConnected, &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
		sc.Status.Requirements = []v1beta1.SpokeClusterRequirement{{Name: "db", Blueprint: "standard", Version: "^1.0", Use: use, Met: true}}
		for _, name := range names {
			sc.Status.Requirements[0].Clusters = append(sc.Status.Requirements[0].Clusters, v1beta1.SpokeRequiredCluster{Name: name})
		}
		require.NoError(t, w.Status().Update(context.Background(), sc))
	}
	there := func() []string {
		var out []string
		for _, sc := range w.spokes() {
			if sc.Name != "app" {
				out = append(out, sc.Name)
			}
		}
		return out
	}
	uses(v1beta1.RequireOne, a)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(12)
	require.Equal(t, []string{a}, there())
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(0)) })
	w.turn(6)
	require.Equal(t, []string{a}, there())
	require.Equal(t, "can't remove clusters that others require: "+a+", as app requires standard ^1.0", w.pool().Status.Message)

	sc := w.spokes()
	for i := range sc {
		if sc[i].Name == a {
			require.NoError(t, poolmember.Leave(context.Background(), w.Client, &sc[i]))
		}
	}
	w.turn(8)
	require.Equal(t, []string{a}, there())
	require.Equal(t, "waiting, still required by other clusters: app requires standard ^1.0", w.pool().Status.Members[0].Message)
	uses(v1beta1.RequireOne)
	w.turn(6)
	require.Empty(t, there())
}

func TestAMemberThatAComponentNeedsStays(t *testing.T) {
	w := newWorld(t, nil)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(4)) })
	w.turn(8)
	needs := func(n int) {
		t.Helper()
		a := w.app("team", "shop")
		a.Status.Placements = []common.ComponentPlacement{{Component: "website", Topology: "prod", MinClusters: n}}
		for _, sc := range w.spokes() {
			a.Status.Placements[0].Clusters = append(a.Status.Placements[0].Clusters, sc.Name)
		}
		require.NoError(t, w.Status().Update(context.Background(), a))
	}
	size := func(replicas int32, held *int32) {
		w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas, p.Spec.MaxHeldReplicas = &replicas, held })
		w.turn(10)
	}
	needs(3)
	size(1, nil)
	require.Equal(t, "1 wanted, 3 there, 3 ready", w.counts())
	require.Regexp(t, `^can't remove web-\S+: component website of team/shop needs 3 clusters; web-`, w.pool().Status.Message)
	size(1, ptr.To(int32(2)))
	require.Equal(t, "1 wanted, 2 there, 2 ready", w.counts(), "held no higher than the owner lets it")
	require.NotEmpty(t, w.pool().Status.Message)
	size(1, ptr.To(int32(0)))
	require.Equal(t, "1 wanted, 1 there, 1 ready", w.counts())
	require.Empty(t, w.pool().Status.Message)
}

func TestAComponentsMinimumWhileMembersAreReplaced(t *testing.T) {
	for name, tc := range map[string]struct {
		surge, unavailable string
		held               bool
	}{
		"the new one comes first": {surge: "1", unavailable: "0"},
		"the old one goes first":  {surge: "0", unavailable: "1", held: true},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, func(p *v1beta1.ClusterPool) {
				version("1")(p)
				strategy(tc.surge, tc.unavailable)(p)
			})
			w.turn(8)
			was := names(w.spokes())
			deploy := func() {
				a := w.app("team", "shop")
				a.Status.Placements = []common.ComponentPlacement{{Component: "website", Topology: "prod", MinClusters: len(was), Clusters: names(w.spokes())}}
				require.NoError(t, w.Status().Update(context.Background(), a))
			}
			deploy()
			w.edit(version("2"))
			for range 60 {
				w.turn(1)
				deploy()
			}
			if tc.held {
				require.ElementsMatch(t, was, names(w.spokes()))
				require.Contains(t, w.pool().Status.Message, "updating to the new template: can't remove "+was[0])
				return
			}
			require.Len(t, w.spokes(), len(was))
			for _, n := range names(w.spokes()) {
				require.NotContains(t, was, n)
			}
		})
	}
}

// Where a cluster uses all there are, one of them may go.
func TestOneOfAllThatAreRequiredMayGo(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	app := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "app"}}
	members := w.spokes()
	require.NoError(t, w.Create(context.Background(), app))
	app.Status.Requirements = []v1beta1.SpokeClusterRequirement{{Name: "db", Blueprint: "standard", Version: "^1.0", Use: v1beta1.RequireAll, Met: true,
		Clusters: []v1beta1.SpokeRequiredCluster{{Name: members[0].Name}, {Name: members[1].Name}}}}
	require.NoError(t, w.Status().Update(context.Background(), app))
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(3)
	require.Empty(t, w.pool().Status.Message)
	n := 0
	for _, sc := range w.spokes() {
		if sc.Annotations[v1beta1.AnnotationPoolMemberLeaving] != "" {
			n++
		}
	}
	require.Equal(t, 1, n)
}

func TestDeletingAPool(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	require.NoError(t, w.Client.Delete(context.Background(), w.pool()))
	w.turn(8)
	require.Empty(t, w.spokes())
	require.Error(t, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "web"}, &v1beta1.ClusterPool{}))
	require.NotNil(t, w.app("infra", "theirs"))
}

func TestAutoscaling(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Replicas = nil
		p.Spec.Autoscaling = &v1beta1.ClusterPoolAutoscaling{MinReplicas: 1, MaxReplicas: 3,
			Metrics: []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 50, MemberCapacity: "1"}}}
	})
	w.millicores = 500
	w.turn(8)
	require.Equal(t, "1 wanted, 1 there, 1 ready", w.counts())
	require.Equal(t, []v1beta1.ClusterPoolMetricStatus{{Resource: "cpu", Average: 50, Target: 50}}, w.pool().Status.Metrics)
	w.millicores = 900
	w.turn(3)
	require.Equal(t, "1 wanted, 1 there, 1 ready", w.counts(), "it may not last")
	require.NotNil(t, w.pool().Status.MoreSince)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Autoscaling.ScaleUpAfter = &metav1.Duration{} })
	w.turn(12)
	require.Equal(t, "3 wanted, 3 there, 3 ready", w.counts())
	require.Equal(t, 3, w.where())

	w.millicores = 100
	w.turn(3)
	require.NotNil(t, w.pool().Status.FewerSince)
	late := func() {
		w.edit(func(p *v1beta1.ClusterPool) { p.Status.FewerSince = &metav1.Time{Time: time.Now().Add(-time.Hour)} })
	}
	w.unmeasured = true
	late()
	w.turn(3)
	require.Equal(t, "3 wanted, 3 there, 3 ready", w.counts(), "not on no word at all")
	require.Contains(t, w.pool().Status.Members[0].Message, "could not be measured: no metrics")
	w.unmeasured = false
	w.turn(1)
	cut := w.spokes()[0]
	connection := func(to v1beta1.ConnectionState) {
		require.NoError(t, w.Get(context.Background(), client.ObjectKeyFromObject(&cut), &cut))
		cut.Status.Connection = to
		require.NoError(t, w.Status().Update(context.Background(), &cut))
	}
	connection(v1beta1.ConnectionStateDisconnected)
	late()
	w.turn(3)
	require.Equal(t, "3 wanted, 3 there, 2 ready", w.counts(), "one that is cut off may be busy")
	connection(v1beta1.ConnectionStateConnected)
	w.turn(1)
	late()
	w.turn(6)
	require.Equal(t, "2 wanted, 2 there, 2 ready", w.counts())
	require.Len(t, w.spokes(), 2)
}

func TestAProjectHasNoPool(t *testing.T) {
	w := newWorld(t, nil)
	w.r.InProject = func(context.Context, string) bool { return true }
	w.turn(2)
	require.Empty(t, w.events)
	require.Contains(t, w.pool().Status.Message, "belongs to a project")
}

func TestABadTemplate(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"cluster":{"a":"$(context.cluster.nme)"}}`)}
	})
	w.turn(2)
	require.Empty(t, w.events)
	require.Contains(t, w.pool().Status.Message, "creating a cluster: the template: ")
	require.Equal(t, 1, strings.Count(w.pool().Status.Message, "the template"))
}

func TestMemberNames(t *testing.T) {
	for name, tc := range map[string]struct{ prefix, name, refused string }{
		"the pool's name, unless it says":  {name: `^web-[a-z0-9]{5}$`},
		"as it is written":                 {prefix: "edge", name: `^edge-[a-z0-9]{5}$`},
		"worked out":                       {prefix: `$(context.cluster.labels.region)-$(context.pool.name)`, name: `^eu-web-[a-z0-9]{5}$`},
		"with its number":                  {prefix: "$(context.pool.name)-$(context.cluster.index)", name: `^web-2-[a-z0-9]{5}$`},
		"another root":                     {prefix: "$(source.x.y)", refused: "only context"},
		"an expression over a label":       {prefix: `$(context.cluster.labels["region"] == "eu" ? "dublin" : "ohio")`, name: `^dublin-[a-z0-9]{5}$`},
		"the name is not there to be read": {prefix: "$(context.cluster.name)", refused: "namePrefix"},
		"a label that is not there":        {prefix: "$(context.cluster.labels.zone)", refused: "namePrefix"},
		"not a name":                       {prefix: "EU_West", refused: `namePrefix comes to "EU_West"`},
		"too long":                         {prefix: strings.Repeat("a", 41), refused: "namePrefix"},
		"reserved":                         {prefix: "cluster-credential-provider", refused: "reserved"},
	} {
		t.Run(name, func(t *testing.T) {
			pool := &v1beta1.ClusterPool{ObjectMeta: metav1.ObjectMeta{Name: "web"}}
			pool.Spec.Template.Labels, pool.Spec.Template.NamePrefix = map[string]string{"region": "eu"}, tc.prefix
			got, err := memberName(pool, 2)
			if tc.refused != "" {
				require.ErrorContains(t, err, tc.refused)
				return
			}
			require.NoError(t, err)
			require.Regexp(t, tc.name, got)
			again, err := memberName(pool, 2)
			require.NoError(t, err)
			require.NotEqual(t, got, again)
		})
	}
}

func TestAChangedPrefixIsForNewMembers(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	was := w.spokes()
	require.NotEmpty(t, was)
	w.edit(func(p *v1beta1.ClusterPool) {
		p.Spec.Template.NamePrefix = "web-new"
		p.Spec.Replicas = ptr.To(int32(len(was) + 1))
	})
	w.turn(8)
	now := w.spokes()
	require.Len(t, now, len(was)+1)
	fresh := 0
	for _, sc := range now {
		if strings.HasPrefix(sc.Name, "web-new-") {
			fresh++
		}
	}
	require.Equal(t, 1, fresh)
}

func TestIndexes(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Replicas = ptr.To(int32(3))
		p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"cidr":"10.$(context.cluster.index).0.0/16","shell":"$$(date +%s)","zone":"$([\"a\",\"b\"][context.cluster.index % 2])"}`)}
	})
	indexes := func() map[string]string {
		out := map[string]string{}
		for _, sc := range w.spokes() {
			i := sc.Labels[v1beta1.LabelClusterPoolIndex]
			require.NotContains(t, out, i, "no two have the same")
			out[i] = sc.Name
		}
		return out
	}
	w.turn(8)
	was := indexes()
	require.Len(t, was, 3)
	for _, i := range []string{"0", "1", "2"} {
		require.Contains(t, was, i)
	}
	require.JSONEq(t, `{"cidr":"10.1.0.0/16","shell":"$(date +%s)","zone":"b"}`, string(w.spoke(was["1"]).Spec.Properties.Raw))
	for _, m := range w.pool().Status.Members {
		require.NotNil(t, m.Index)
		require.Equal(t, was[strconv.Itoa(int(*m.Index))], m.Name)
	}

	// Its number is not given while anything is left of it, and is given again after.
	going := &v1beta1.SpokeCluster{}
	require.NoError(t, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: was["1"]}, going))
	metav1.SetMetaDataAnnotation(&going.ObjectMeta, v1beta1.AnnotationPoolMemberLeaving, w.time.UTC().Format(time.RFC3339))
	require.NoError(t, w.Update(context.Background(), going))
	w.turn(1)
	require.Contains(t, indexes(), "3", "its replacement is made beside it")
	w.turn(20)
	require.NotContains(t, indexes(), "1")
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(4)) })
	w.turn(8)
	require.Contains(t, indexes(), "1")
	require.NotEqual(t, was["1"], indexes()["1"])
}

// A member deleted by somebody is left by Applications all the same, before its cluster goes.
func TestAMemberThatIsDeletedIsDrained(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	w.stay = true
	gone := w.spokes()[0].Name
	require.NoError(t, w.Client.Delete(context.Background(), w.spoke(gone)))
	w.turn(1)
	require.Empty(t, w.spoke(gone).Annotations[v1beta1.AnnotationPoolMemberDrained])
	w.stay = false
	for range 10 {
		if !w.joined(gone) {
			return
		}
		if sc := w.spoke(gone); sc.Annotations[v1beta1.AnnotationPoolMemberDrained] != "" {
			require.Empty(t, sc.Labels["pool"])
			require.Equal(t, 1, w.where())
			return
		}
		w.turn(1)
	}
	require.Fail(t, "it is never drained")
}

// A member whose deletion an Operation holds is gone to the pool, which says what it waits for.
func TestAMemberWhoseDeletionIsHeldIsReplaced(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	gone, had := w.spokes()[0].Name, len(w.spokes())
	sc := w.spoke(gone)
	sc.Finalizers = append(sc.Finalizers, v1beta1.SpokeClusterRemovalFinalizer)
	require.NoError(t, w.Client.Update(context.Background(), sc))
	require.NoError(t, w.Client.Delete(context.Background(), sc))
	w.turn(12)
	require.Len(t, w.spokes(), had+1, "another took its place")
	is := w.pool().Status
	require.EqualValues(t, had, is.ReadyReplicas)
	i := slices.IndexFunc(is.Members, func(m v1beta1.ClusterPoolMember) bool { return m.Name == gone })
	require.Equal(t, v1beta1.PoolMemberLeaving, is.Members[i].Phase)
	require.Equal(t, "deletion blocked: waits for Operation infra/export", is.Members[i].Message)
}

// Somebody else wrote it first, which the next look settles.
func TestAConflictIsNotSaid(t *testing.T) {
	for name, c := range map[string]struct {
		err  error
		said string
	}{
		"a conflict":    {err: apierrors.NewConflict(schema.GroupResource{Resource: "applications"}, "shop", errors.New("it has been modified"))},
		"anything else": {err: errors.New("no room"), said: "having Application team/shop place again: no room"},
	} {
		t.Run(name, func(t *testing.T) {
			w, refused, said := newWorld(t, nil), 0, []string{}
			w.refuse = func() error {
				if refused++; refused > 1 {
					return nil
				}
				return c.err
			}
			soon := false
			for range 12 {
				w.turn(1)
				soon = soon || w.next == time.Second
				said = append(said, w.pool().Status.Message)
			}
			require.Greater(t, refused, 1, "it is tried again")
			require.Equal(t, int32(2), w.pool().Status.ReadyReplicas)
			require.Equal(t, c.said == "", soon)
			if c.said == "" {
				require.Empty(t, strings.Join(said, ""))
			} else {
				require.Contains(t, strings.Join(said, "\n"), c.said)
			}
		})
	}
}

func TestACredentialThatIsNotThereYetIsWaitedFor(t *testing.T) {
	now := time.Now()
	raw := `spoke "web-1" was not probed: secrets "vc-web-1" not found`
	spoke := func(valid metav1.ConditionStatus, since time.Duration) *v1beta1.SpokeCluster {
		return &v1beta1.SpokeCluster{Status: v1beta1.SpokeClusterStatus{Connection: v1beta1.ConnectionStateDisconnected, Conditions: []metav1.Condition{
			{Type: v1beta1.SpokeClusterConditionConnected, Status: metav1.ConditionFalse, Message: raw},
			{Type: v1beta1.SpokeClusterConditionCredentialValid, Status: valid, LastTransitionTime: metav1.NewTime(now.Add(-since))},
		}}}
	}
	require.Equal(t, "waiting for its credential", joining(spoke(metav1.ConditionFalse, time.Minute), raw, now))
	require.Equal(t, raw, joining(spoke(metav1.ConditionFalse, credentialGrace+time.Second), raw, now), "it may be a mistake")
	require.Equal(t, raw, joining(spoke(metav1.ConditionTrue, time.Second), raw, now), "that is not why")
}

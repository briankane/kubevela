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
package poolops

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// hub is a cluster of a pool, and what was started on it.
type hub struct {
	Runner
	pool    *v1beta1.ClusterPool
	sc      *v1beta1.SpokeCluster
	started []*v2alpha1.Operation
	// refuses is why nothing can be created.
	refuses error
}

func newHub(t *testing.T, ops ...v1beta1.ClusterPoolOperation) *hub {
	t.Helper()
	at := func(name string) metav1.ObjectMeta {
		return metav1.ObjectMeta{Namespace: "infra", Name: name, UID: "u"}
	}
	h := &hub{pool: &v1beta1.ClusterPool{ObjectMeta: at("web")}, sc: &v1beta1.SpokeCluster{ObjectMeta: at("web-0")}}
	h.pool.Spec.Operations = ops
	h.sc.Labels = map[string]string{v1beta1.LabelClusterPoolIndex: "0", "region": "eu"}
	cli := interceptor.NewClient(fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithStatusSubresource(&v1beta1.SpokeCluster{}, &v2alpha1.Operation{}).
		WithObjects(h.pool, h.sc, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "infra"}}).Build(), interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			if h.refuses != nil {
				return h.refuses
			}
			op, is := o.(*v2alpha1.Operation)
			if !is {
				return c.Create(ctx, o, opts...)
			}
			who, _ := request.UserFrom(ctx)
			require.NotNil(t, who, "it is created as its ServiceAccount")
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who.GetName()}
			h.started = append(h.started, op.DeepCopy())
			return c.Create(ctx, op, opts...)
		}})
	h.Runner = Runner{Client: cli, Live: cli}
	h.reread(t)
	return h
}

// reread is what the next pass starts from.
func (h *hub) reread(t *testing.T) {
	t.Helper()
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKeyFromObject(h.sc), h.sc))
}

func (h *hub) look(t *testing.T, when v1beta1.ClusterPoolOperationWhen, change string) (bool, string) {
	t.Helper()
	h.reread(t)
	is, err := h.Over(context.Background(), h.pool, h.sc, when, change)
	require.NoError(t, err)
	return is.Over, is.Says
}

// ends has the last one started end in phase.
func (h *hub) ends(t *testing.T, phase v2alpha1.OperationPhase, change ...func(*v2alpha1.Operation)) {
	t.Helper()
	op := &v2alpha1.Operation{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKeyFromObject(h.started[len(h.started)-1]), op))
	op.Status.Phase = phase
	for _, c := range change {
		c(op)
	}
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
}

func entry(when v1beta1.ClusterPoolOperationWhen, template string) v1beta1.ClusterPoolOperation {
	return v1beta1.ClusterPoolOperation{When: when, Template: template, ServiceAccountName: "ops"}
}

func TestNothingIsWaitedForWhereThePoolHasNothing(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolJoin, "smoke"))
	over, _ := h.look(t, v1beta1.PoolBeforeRemove, "a")
	require.True(t, over)
	require.Empty(t, h.started)
}

func TestAnOperationIsStartedOnceAndWaitedFor(t *testing.T) {
	o := entry(v1beta1.PoolBeforeRemove, "export")
	o.Timeout = &metav1.Duration{Duration: time.Hour}
	o.Parameters = &runtime.RawExtension{Raw: []byte(`{"to":"logs/$(context.cluster.name)","pool":"$(context.pool.name)","region":"$(context.cluster.labels.region)"}`)}
	h := newHub(t, o)
	for range 3 {
		over, says := h.look(t, o.When, "a")
		require.False(t, over)
		require.Equal(t, "waiting for Operation "+h.started[0].Name, says)
	}
	require.Len(t, h.started, 1)
	op := h.started[0]
	require.Equal(t, "system:serviceaccount:infra:ops", op.Spec.Invoker.User)
	require.Equal(t, []string{"web-0"}, op.Spec.Clusters)
	require.Nil(t, op.Spec.Target)
	require.Equal(t, &v2alpha1.OperationPool{Name: "web", Cluster: "web-0", When: "beforeRemove", Timeout: o.Timeout}, op.Spec.Pool)
	require.JSONEq(t, `{"to":"logs/web-0","pool":"web","region":"eu"}`, string(op.Spec.Parameters.Raw))

	h.ends(t, v2alpha1.OperationPhaseSucceeded)
	over, _ := h.look(t, o.When, "a")
	require.True(t, over)
	// It is deleted once its time is up.
	require.NoError(t, h.Client.Delete(context.Background(), op))
	over, _ = h.look(t, o.When, "a")
	require.True(t, over)
	require.Len(t, h.started, 1)
}

func TestOneThatFailedHoldsUntilItIsRestartedOrSkipped(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolJoin, "smoke"))
	h.look(t, v1beta1.PoolJoin, "a")
	h.ends(t, v2alpha1.OperationPhaseFailed, func(op *v2alpha1.Operation) { op.Status.Message = "no route" })
	over, says := h.look(t, v1beta1.PoolJoin, "a")
	require.False(t, over)
	require.Equal(t, "Operation "+h.started[0].Name+" failed: no route", says)
	require.Equal(t, v1beta1.PoolOperationFailed, h.sc.Status.PoolOperations[0].Result)

	h.ends(t, v2alpha1.OperationPhaseRunning)
	over, says = h.look(t, v1beta1.PoolJoin, "a")
	require.False(t, over)
	require.NotContains(t, says, "failed")

	h.ends(t, v2alpha1.OperationPhaseCancelled, func(op *v2alpha1.Operation) {
		op.Status.Skipped = &v2alpha1.OperationSkipped{By: "ann", Time: metav1.Now()}
	})
	over, _ = h.look(t, v1beta1.PoolJoin, "a")
	require.True(t, over)
	require.Equal(t, v1beta1.PoolOperationSkipped, h.sc.Status.PoolOperations[0].Result)
	require.Len(t, h.started, 1)
}

func TestOneOnALostClusterSaysSo(t *testing.T) {
	r := require.New(t)
	h := newHub(t, entry(v1beta1.PoolBeforeRemove, "export"))
	h.look(t, v1beta1.PoolBeforeRemove, "1")
	h.sc.Status.Connection = v1beta1.ConnectionStateDisconnected
	r.NoError(h.Client.Status().Update(context.Background(), h.sc))
	over, says := h.look(t, v1beta1.PoolBeforeRemove, "1")
	r.False(over)
	r.Contains(says, "waiting for Operation "+h.sc.Status.PoolOperations[0].Operation+": the cluster is not connected")
	h.reread(t)
	h.sc.Status.Connection = v1beta1.ConnectionStateConnected
	r.NoError(h.Client.Status().Update(context.Background(), h.sc))
	_, says = h.look(t, v1beta1.PoolBeforeRemove, "1")
	r.NotContains(says, "not connected")
}

func TestThoseOfOnePointRunOneAfterAnother(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolJoin, "one"), entry(v1beta1.PoolBeforeRemove, "other"), entry(v1beta1.PoolJoin, "two"))
	h.look(t, v1beta1.PoolJoin, "a")
	require.Len(t, h.started, 1)
	h.ends(t, v2alpha1.OperationPhaseSucceeded)
	over, _ := h.look(t, v1beta1.PoolJoin, "a")
	require.False(t, over)
	require.Len(t, h.started, 2)
	require.Equal(t, "two", h.started[1].Spec.Template)
	h.ends(t, v2alpha1.OperationPhaseSucceeded)
	over, _ = h.look(t, v1beta1.PoolJoin, "a")
	require.True(t, over)
}

func TestEachChangeHasItsOwnOnceTheLastIsOver(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolBeforeUpdate, "check"))
	h.look(t, v1beta1.PoolBeforeUpdate, "v1")
	over, says := h.look(t, v1beta1.PoolBeforeUpdate, "v2")
	require.False(t, over)
	require.Equal(t, "waiting for Operation "+h.started[0].Name+", of an earlier change", says)
	require.Len(t, h.started, 1)

	h.ends(t, v2alpha1.OperationPhaseFailed)
	h.look(t, v1beta1.PoolBeforeUpdate, "v2")
	require.Len(t, h.started, 2, "nobody waits for the one that failed any more")
	require.Len(t, h.sc.Status.PoolOperations, 1)
	require.Equal(t, "v2", h.sc.Status.PoolOperations[0].For)
}

func TestOneThatIsCorrectedRunsAsItIsNow(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolJoin, "smoke"))
	h.look(t, v1beta1.PoolJoin, "a")
	h.ends(t, v2alpha1.OperationPhaseFailed)
	h.pool.Spec.Operations[0].Parameters = &runtime.RawExtension{Raw: []byte(`{"url":"b"}`)}
	h.look(t, v1beta1.PoolJoin, "a")
	require.Len(t, h.started, 2)
}

func TestOneThatCannotBeCreatedIsTriedAgain(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolBeforeRemove, "export"))
	h.refuses = errors.New("ops may not invoke it")
	over, says := h.look(t, v1beta1.PoolBeforeRemove, "a")
	require.False(t, over)
	require.Equal(t, "the Operation of template export can't be created: ops may not invoke it", says)
	require.Equal(t, v1beta1.PoolOperationRefused, h.sc.Status.PoolOperations[0].Result)
	h.refuses = nil
	h.look(t, v1beta1.PoolBeforeRemove, "a")
	require.Len(t, h.started, 1)
}

func TestAParameterThatCannotBeWorkedOutIsSaid(t *testing.T) {
	o := entry(v1beta1.PoolJoin, "smoke")
	o.Parameters = &runtime.RawExtension{Raw: []byte(`{"a":"$(source.secret.password)"}`)}
	h := newHub(t, o)
	over, says := h.look(t, v1beta1.PoolJoin, "a")
	require.False(t, over)
	require.Contains(t, says, "reads source, and only context is there to be read")
	require.Empty(t, h.started)
}

func TestADeletedNamespaceIsNotWaitedIn(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolBeforeRemove, "export"))
	h.refuses = apierrors.NewForbidden(v2alpha1.Resource("operations"), "x", errors.New("the namespace is being terminated"))
	ns := &corev1.Namespace{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Name: "infra"}, ns))
	ns.Finalizers = []string{"a/b"}
	require.NoError(t, h.Client.Update(context.Background(), ns))
	over, _ := h.look(t, v1beta1.PoolBeforeRemove, "a")
	require.False(t, over)
	require.NoError(t, h.Client.Delete(context.Background(), ns))
	over, _ = h.look(t, v1beta1.PoolBeforeRemove, "a")
	require.True(t, over)
}

func TestOneOfThatNameThatSomebodyElseMadeDoesNotCount(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolBeforeRemove, "export"))
	name, err := nameOf(h.sc, h.pool.Spec.Operations[0], "a")
	require.NoError(t, err)
	mine := v2alpha1.OperationSpec{Template: "export", Clusters: []string{"web-0"}, Invoker: &v2alpha1.OperationInvoker{User: "system:serviceaccount:infra:ops"},
		Pool: &v2alpha1.OperationPool{Name: "web", Cluster: "web-0", When: "beforeRemove"}}
	for what, change := range map[string]func(*v2alpha1.OperationSpec){
		"who made it": func(s *v2alpha1.OperationSpec) { s.Invoker = &v2alpha1.OperationInvoker{User: "bob"} },
		"template":    func(s *v2alpha1.OperationSpec) { s.Template = "noop" },
		"cluster":     func(s *v2alpha1.OperationSpec) { s.Clusters = []string{"web-1"} },
		"pool":        func(s *v2alpha1.OperationSpec) { s.Pool = nil },
		"nothing":     func(*v2alpha1.OperationSpec) {},
	} {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}, Spec: *mine.DeepCopy()}
		change(&op.Spec)
		op.Status.Phase = v2alpha1.OperationPhaseSucceeded
		cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithStatusSubresource(&v1beta1.SpokeCluster{}).WithObjects(h.sc.DeepCopy(), op).Build()
		sc := &v1beta1.SpokeCluster{}
		require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(h.sc), sc))
		is, err := (Runner{Client: cli, Live: cli}).Over(context.Background(), h.pool, sc, v1beta1.PoolBeforeRemove, "a")
		require.NoError(t, err)
		require.Equal(t, what == "nothing", is.Over, what)
		if !is.Over {
			require.Contains(t, is.Says, "another Operation has its name", what)
		}
	}
}

func TestOneThatIsAgainstAClusterHasTheMember(t *testing.T) {
	h := newHub(t, entry(v1beta1.PoolJoin, "smoke"))
	require.NoError(t, h.Client.Create(context.Background(), &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "smoke"},
		Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster}}}))
	over, _ := h.look(t, v1beta1.PoolJoin, "a")
	require.False(t, over)
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "web-0"}, h.started[0].Spec.Target)
	require.Equal(t, []string{"web-0"}, h.started[0].Spec.Clusters)
}

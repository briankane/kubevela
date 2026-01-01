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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/priorityqueue"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestAStuckTenantIsLookedAtLessOften(t *testing.T) {
	stuck := func(message string) []*unit {
		return []*unit{{reason: reasonPlaneUnhealthy, message: message}, {healthy: true}}
	}
	was, got := &applied{}, []time.Duration{}
	for _, message := range []string{"a", "a", "a", "a", "a", "b", "b"} {
		now := &applied{}
		got = append(got, now.again(was, stuck(message)))
		was = now
	}
	s := time.Second
	require.Equal(t, []time.Duration{10 * s, 20 * s, 40 * s, 60 * s, 60 * s, 10 * s, 20 * s}, got)
	require.Equal(t, 10*s, (&applied{}).again(&applied{}, stuck("b")), "from the start once it has been healthy")
}

func TestWhatTheSetupRecordsIsNoneOfTheTenantControllersBusiness(t *testing.T) {
	same := func(a, b client.Object) bool { return equalButSetUp(a, b) }
	tenant := func(f func(*v1alpha1.Tenant)) *v1alpha1.Tenant {
		x := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "a", ResourceVersion: "1"}}
		f(x)
		return x
	}
	none := func(*v1alpha1.Tenant) {}
	require.True(t, same(tenant(none), tenant(func(x *v1alpha1.Tenant) {
		x.ResourceVersion = "2"
		x.Status.Blueprint = &v1alpha1.BlueprintStatus{Name: "b"}
		x.Status.Conditions = []metav1.Condition{{Type: "BlueprintReady", Status: metav1.ConditionTrue}}
	})))
	require.False(t, same(tenant(func(x *v1alpha1.Tenant) { x.Finalizers = []string{tenancy.SetupFinalizer} }), tenant(none)), "a Tenant may go once this one has")
	require.False(t, same(tenant(none), tenant(func(x *v1alpha1.Tenant) { x.Status.Conditions = []metav1.Condition{{Type: "Ready"}} })))
	project := func(f func(*v1alpha1.Project)) *v1alpha1.Project {
		x := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: "p"}}
		f(x)
		return x
	}
	require.True(t, same(project(func(*v1alpha1.Project) {}), project(func(x *v1alpha1.Project) { x.Status.SetUp = []string{"local/a"} })))
	require.False(t, same(project(func(*v1alpha1.Project) {}), project(func(x *v1alpha1.Project) { x.Spec.Description = "new" })))
}

func TestOneTenantsChangeGoesAheadOfEverybodys(t *testing.T) {
	q := priorityqueue.New[reconcile.Request]("t")
	defer q.ShutDown()
	named := func(n string) reconcile.Request { return reconcile.Request{NamespacedName: client.ObjectKey{Name: n}} }
	behind(func(context.Context) []reconcile.Request { return []reconcile.Request{named("a"), named("b")} }).
		Create(context.Background(), event.CreateEvent{}, q)
	q.Add(named("new"))
	q.Add(named("b"))
	require.Eventually(t, func() bool { return q.Len() == 3 }, 5*time.Second, 10*time.Millisecond)
	var got []string
	for range 3 {
		r, _ := q.Get()
		got = append(got, r.Name)
		q.Done(r)
	}
	require.Equal(t, "a", got[2], "%v", got)
}

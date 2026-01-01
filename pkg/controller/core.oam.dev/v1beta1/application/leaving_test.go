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

package application

import (
	"context"
	"slices"
	"testing"
	"time"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// estate is an Application and what its trackers have, a tracker for each revision.
type estate struct {
	t        *testing.T
	app      *v1beta1.Application
	ns       *corev1.Namespace
	objs     []client.Object
	trackers resourcetracker.Trackers
	since    time.Time
	cli      client.Client
	// stored is the Application as the pass read it, or nil where that is as it is.
	stored   *v1beta1.Application
	services []common.ApplicationComponentStatus
	last     *leavings
}

// frees reports whether mr, of a component that was moved, may go as of the last pass.
func (e *estate) frees(mr v1beta1.ManagedResource) bool { return e.last.frees(mr) }

// trackersInHub has the hub have the trackers, and the Application roll out the revision called rev.
func (e *estate) trackersInHub(rev string) {
	e.app.Status.LatestRevision, e.app.Generation = &common.Revision{Name: rev}, e.trackers.Current.Spec.ApplicationGeneration
	for _, rt := range append(slices.Clone(e.trackers.History), e.trackers.Current) {
		tracked := rt.DeepCopy()
		tracked.ResourceVersion, tracked.DeletionTimestamp = "", nil
		tracked.Labels[oam.LabelAppName], tracked.Labels[oam.LabelAppNamespace], tracked.Labels[oam.LabelAppUID] = "shop", "prod", "shop"
		_ = e.cli.Delete(context.Background(), tracked.DeepCopy())
		require.NoError(e.t, e.cli.Create(context.Background(), tracked))
	}
}

// at is the resource of component that is called as it is, in where: a cluster, and a namespace unless that is prod.
func at(component, cluster string, namespace ...string) v1beta1.ManagedResource {
	mr := inTracker(component, cluster)
	if len(namespace) > 0 {
		mr.Namespace = namespace[0]
	}
	return mr
}

func traitAt(component, cluster string) v1beta1.ManagedResource {
	mr := at(component, cluster)
	mr.Trait, mr.Name = "expose", component+"-svc"
	return mr
}

func newEstate(t *testing.T) *estate {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop", UID: "shop"}}
	return &estate{t: t, app: app, ns: &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "prod"}}, since: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

// rev is a revision that rolled out has. The one before it is to go.
func (e *estate) rev(name string, components []common.ApplicationComponent, has ...v1beta1.ManagedResource) *estate {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: name, Labels: map[string]string{oam.LabelAppName: "shop"}}}
	rev.Spec.Application.Spec.Components = components
	e.objs = append(e.objs, rev)
	if was := e.trackers.Current; was != nil {
		was.DeletionTimestamp = &metav1.Time{Time: e.since}
		e.trackers.History = append(e.trackers.History, was)
	}
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{oam.LabelAppRevision: name}}}
	rt.Spec.Type, rt.Spec.ApplicationGeneration, rt.Spec.ManagedResources = v1beta1.ResourceTrackerTypeVersioned, int64(len(e.objs)), has
	e.trackers.Current = rt
	e.app.Spec.Components = components
	return e
}

func (e *estate) deleted() *estate {
	e.app.DeletionTimestamp, e.app.Finalizers = &metav1.Time{Time: e.since}, []string{oam.FinalizerResourceTracker}
	e.trackers.Current.DeletionTimestamp = e.app.DeletionTimestamp
	return e
}

func (e *estate) with(objs ...client.Object) *estate {
	e.objs = append(e.objs, objs...)
	return e
}

func (e *estate) hub() client.Client {
	if e.cli == nil {
		e.cli = fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(append(e.objs, e.ns)...).WithStatusSubresource(&v2alpha1.Operation{}).Build()
	}
	return e.cli
}

// pass is the garbage collection asking. It has the keys of what waits.
func (e *estate) pass() []string {
	e.t.Helper()
	cli := e.hub()
	stored := e.stored
	if stored == nil {
		stored = e.app.DeepCopy()
	}
	l := (&AppHandler{Client: cli, apiReader: cli, app: e.app, services: e.services}).leavingsOf(context.WithValue(context.Background(), OriginalAppKey, stored))
	require.NotNil(e.t, l)
	e.last = l
	var doomed []resourcekeeper.Doomed
	seen := map[string]bool{}
	for _, rt := range slices.Backward(append(slices.Clone(e.trackers.History), e.trackers.Current)) {
		for _, mr := range rt.Spec.ManagedResources {
			if seen[mr.ResourceKey()] {
				continue
			}
			seen[mr.ResourceKey()] = true
			if rt.DeletionTimestamp == nil && !l.movedOff(mr) {
				continue
			}
			obj := &unstructured.Unstructured{}
			obj.SetCreationTimestamp(metav1.Time{Time: e.since})
			doomed = append(doomed, resourcekeeper.Doomed{Tracker: rt, Resource: mr, Object: obj})
		}
	}
	waits, err := l.ask(e.trackers, doomed)
	require.NoError(e.t, err)
	var out []string
	for _, d := range doomed {
		if waits(d.Resource) {
			in := d.Resource.Name + "@" + normaliseCluster(d.Resource.Cluster)
			if d.Resource.Namespace != "prod" {
				in += "/" + d.Resource.Namespace
			}
			out = append(out, in)
		}
	}
	return out
}

func (e *estate) leaving() []string {
	var out []string
	for _, l := range e.app.Status.Leaving {
		out = append(out, l.Component+" "+l.Type+" "+l.Cluster+"/"+l.Namespace+" "+l.Revision+" "+string(l.State))
	}
	return out
}

// goes has the only Operation there is let its component go, or not, at a minute.
func (e *estate) goes(phase v2alpha1.OperationPhase, minute int) *v2alpha1.Operation {
	ops := operationsIn(e.t, e.cli)
	op := &ops[len(ops)-1]
	op.Status.Phase, op.Status.CompletionTime = phase, &metav1.Time{Time: e.since.Add(time.Duration(minute) * time.Minute)}
	require.NoError(e.t, e.cli.Status().Update(context.Background(), op))
	return op
}

func hookFor(name string, of ...string) *v2alpha1.OperationTemplate {
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: name}}
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, AllowedComponentTypes: of, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	return tmpl
}

func of(name, typ string, needs ...string) common.ApplicationComponent {
	return common.ApplicationComponent{Name: name, Type: typ, DependsOn: needs}
}

func TestWhichComponentWaitsBeforeItLeaves(t *testing.T) {
	db, api := of("db", "postgres"), of("api", "webservice", "db")
	both := []common.ApplicationComponent{db, api}
	backup := hookFor("backup", "postgres")
	move := func() *v2alpha1.OperationTemplate {
		tmpl := hookFor("move", "")
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, Hook: &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "postgres", To: "aurora", Leftovers: v2alpha1.OperationLeftoversDelete}}}
		return tmpl
	}
	for name, tc := range map[string]struct {
		estate         func(*estate) *estate
		waits, leaving []string
	}{
		"out of one cluster of two": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both, at("db", "eu"), at("db", "us"), at("api", "eu"), at("api", "us")).
					rev("shop-v2", both, at("db", "eu"), at("api", "eu")).with(backup)
			},
			waits: []string{"db@us"}, leaving: []string{"db postgres us/prod shop-v1 Waiting"},
		},
		"no longer in the Application": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both, at("db", ""), at("api", "")).rev("shop-v2", both[1:], at("api", "")).with(backup)
			},
			waits: []string{"db@local"}, leaving: []string{"db postgres local/prod shop-v1 Waiting"},
		},
		"with its traits, wherever they are kept": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both, at("db", "eu"), traitAt("db", "eu"), traitAt("db", "")).rev("shop-v2", both[1:], at("api", "eu")).with(backup)
			},
			waits: []string{"db@eu", "db-svc@eu", "db-svc@local"}, leaving: []string{"db postgres eu/prod shop-v1 Waiting"},
		},
		"out of one namespace of two": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both, at("db", "eu"), at("db", "eu", "dr")).rev("shop-v2", both, at("db", "eu")).with(backup)
			},
			waits: []string{"db@eu/dr"}, leaving: []string{"db postgres eu/dr shop-v1 Waiting"},
		},
		"only something of it goes": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both, at("db", "eu"), traitAt("db", "eu")).rev("shop-v2", both, at("db", "eu")).with(backup)
			},
		},
		"no hook for its type": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both, at("db", ""), at("api", "")).rev("shop-v2", both[:1], at("db", "")).with(backup)
			},
		},
		"of another type now": {
			estate: func(e *estate) *estate {
				aurora := inTracker("aurora", "")
				aurora.Component = "db"
				return e.rev("shop-v1", both, at("db", "")).rev("shop-v2", []common.ApplicationComponent{of("db", "aurora")}, aurora).with(backup)
			},
			waits: []string{"db@local"}, leaving: []string{"db postgres local/prod shop-v1 Waiting"},
		},
		"of another type now, by a migration": {
			estate: func(e *estate) *estate {
				aurora := inTracker("aurora", "")
				aurora.Component = "db"
				return e.rev("shop-v1", both, at("db", "")).rev("shop-v2", []common.ApplicationComponent{of("db", "aurora")}, aurora).with(backup, move())
			},
		},
		"two hooks for its type": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both, at("db", "")).rev("shop-v2", both[1:], at("api", "")).with(backup, hookFor("other", "postgres"))
			},
			waits: []string{"db@local"}, leaving: []string{"db postgres local/prod shop-v1 Refused"},
		},
		"with the Application, and nothing it does not need": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", []common.ApplicationComponent{of("net", "vpc"), of("vols", "volume", "net"), of("db", "postgres", "vols"), api, of("cdn", "cache")},
					at("db", "eu"), at("vols", "eu"), at("net", ""), at("api", "eu"), at("cdn", "eu")).with(backup).deleted()
			},
			waits: []string{"db@eu", "vols@eu", "net@local"}, leaving: []string{"db postgres eu/prod shop-v1 Waiting"},
		},
		"what it needs in another cluster goes, if it is in this one too": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", []common.ApplicationComponent{of("vols", "volume"), of("db", "postgres", "vols")}, at("db", "eu"), at("vols", "eu"), at("vols", "us")).with(backup).deleted()
			},
			waits: []string{"db@eu", "vols@eu"}, leaving: []string{"db postgres eu/prod shop-v1 Waiting"},
		},
		"its revision is gone": {
			estate: func(e *estate) *estate {
				e.rev("shop-v1", both, at("db", "")).rev("shop-v2", both[1:], at("api", "")).with(backup)
				e.objs = e.objs[1:]
				return e
			},
		},
		"its namespace is going": {
			estate: func(e *estate) *estate {
				e.ns.DeletionTimestamp, e.ns.Finalizers = &metav1.Time{Time: e.since}, []string{"kubernetes"}
				return e.rev("shop-v1", both, at("db", "")).with(backup).deleted()
			},
		},
		"it is to be left behind": {
			estate: func(e *estate) *estate {
				e.rev("shop-v1", both, at("db", "")).with(backup).deleted()
				e.app.Finalizers = append(e.app.Finalizers, oam.FinalizerOrphanResource)
				return e
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := tc.estate(newEstate(t))
			require.ElementsMatch(t, tc.waits, e.pass())
			require.Equal(t, tc.leaving, e.leaving())
			require.Equal(t, len(tc.leaving) > 0, e.app.Status.GetCondition(tenancy.ConditionComponentRemovalHeld).Status == corev1.ConditionTrue)

			before := len(operationsIn(t, e.cli))
			require.ElementsMatch(t, tc.waits, e.pass(), "it is the same when asked again")
			require.Len(t, operationsIn(t, e.cli), before)
		})
	}
}

func TestAComponentLeavesOnceItsOperationLetsItGo(t *testing.T) {
	db := []common.ApplicationComponent{of("db", "postgres")}
	e := newEstate(t).rev("shop-v1", db, at("db", "eu"), at("db", "us")).rev("shop-v2", db, at("db", "eu")).with(hookFor("backup", "postgres"))
	require.Equal(t, []string{"db@us"}, e.pass())

	op := e.goes(v2alpha1.OperationPhaseFailed, 1)
	require.Equal(t, []string{"db@us"}, e.pass())
	require.Equal(t, common.LeavingFailed, e.app.Status.Leaving[0].State)
	require.Equal(t, op.Name, e.app.Status.Leaving[0].Operation)
	require.Contains(t, e.app.Status.GetCondition(tenancy.ConditionComponentRemovalHeld).Message, "db is still in cluster us: ")

	e.goes(v2alpha1.OperationPhaseSucceeded, 1)
	require.Empty(t, e.pass())
	require.Empty(t, e.leaving())
	require.Equal(t, corev1.ConditionFalse, e.app.Status.GetCondition(tenancy.ConditionComponentRemovalHeld).Status)
}

func TestTheRestOfAComponentGoesWithoutAnotherOperation(t *testing.T) {
	db := []common.ApplicationComponent{of("db", "postgres")}
	old := at("db", "us")
	old.Name = "db-old"
	e := newEstate(t).rev("shop-v1", db, old, at("db", "us")).rev("shop-v2", db, at("db", "us")).rev("shop-v3", nil).with(hookFor("backup", "postgres"))
	require.ElementsMatch(t, []string{"db-old@us", "db@us"}, e.pass())
	require.Equal(t, []string{"db postgres us/prod shop-v2 Waiting"}, e.leaving(), "as it was last")
	e.goes(v2alpha1.OperationPhaseSucceeded, 1)

	e.trackers.History = e.trackers.History[:1]
	e.trackers.History[0].Spec.ManagedResources = []v1beta1.ManagedResource{old}
	require.Empty(t, e.pass())
	require.Len(t, operationsIn(t, e.cli), 1)
}

func TestAComponentThatIsBackStays(t *testing.T) {
	db := []common.ApplicationComponent{of("db", "postgres")}
	e := newEstate(t).rev("shop-v1", db, at("db", "eu"), at("db", "us")).rev("shop-v2", db, at("db", "eu")).rev("shop-v3", db, at("db", "eu"), at("db", "us")).with(hookFor("backup", "postgres"))
	e.trackers.History, e.trackers.Current = e.trackers.History[:1], e.trackers.History[1]
	e.trackers.Current.DeletionTimestamp = nil
	require.Equal(t, []string{"db@us"}, e.pass())
	e.trackersInHub("shop-v2")
	require.Equal(t, []string{"db@us"}, e.pass())
	require.Nil(t, operationsIn(t, e.cli)[0].Status.Request, "it is wanted for as long as the component is not back")

	v3 := e.trackers.Current.DeepCopy()
	v3.Name, v3.Labels, v3.Spec.ManagedResources = "shop-v3", map[string]string{oam.LabelAppRevision: "shop-v3"}, []v1beta1.ManagedResource{at("db", "eu"), at("db", "us")}
	v3.Spec.ApplicationGeneration = 3
	e.trackers.Current, e.trackers.History = v3, nil
	e.trackersInHub("shop-v3")
	require.Empty(t, e.pass())
	ops := operationsIn(t, e.cli)
	require.Equal(t, v2alpha1.OperationActionTerminate, ops[0].Status.Request.Action)
	require.Equal(t, operation.EndedFor(e.app), ops[0].Status.Request.By)
	require.Empty(t, e.leaving())
}

func TestAComponentThatLeavesAgainHasAnotherOperation(t *testing.T) {
	db := []common.ApplicationComponent{of("db", "postgres")}
	e := newEstate(t).rev("shop-v1", db, at("db", "eu"), at("db", "us")).rev("shop-v2", db, at("db", "eu")).with(hookFor("backup", "postgres"))
	e.pass()
	op := e.goes(v2alpha1.OperationPhaseFailed, 1)
	op.CreationTimestamp = metav1.Time{Time: e.since}
	require.NoError(t, e.cli.Update(context.Background(), op))
	require.Equal(t, []string{"db postgres us/prod shop-v1 Failed"}, func() []string { e.pass(); return e.leaving() }())
	require.Len(t, operationsIn(t, e.cli), 1, "for as long as it is what was there")

	// The same revision again: the change was taken back once its Operation had failed, and is now made again.
	e.trackers.History[0].CreationTimestamp = metav1.Time{Time: e.since.Add(5 * time.Minute)}
	e.pass()
	require.Equal(t, []string{"db postgres us/prod shop-v1 Waiting"}, e.leaving())
	require.Len(t, operationsIn(t, e.cli), 2)
}

func TestNothingWaitsWhereOperationsAreOff(t *testing.T) {
	e := newEstate(t).rev("shop-v1", nil)
	h := &AppHandler{Client: e.hub(), app: e.app}
	e.app.Namespace = oam.SystemDefinitionNamespace
	require.Nil(t, h.leavingsOf(context.Background()))
	e.app.Namespace = "prod"
	require.NoError(t, utilfeature.DefaultMutableFeatureGate.Set("EnableOperations=false"))
	require.Nil(t, h.leavingsOf(context.Background()))
	var none *leavings
	require.Len(t, none.others([]v1beta1.ManagedResource{at("db", "")}), 1)
}

// composed has the root tracker keep compositions, each of the revision and in the cluster that follow its name.
func (e *estate) composed(of ...[3]string) *estate {
	root := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "shop-prod"}, Spec: v1beta1.ResourceTrackerSpec{Type: v1beta1.ResourceTrackerTypeRoot}}
	for _, c := range of {
		root.Spec.Compositions = append(root.Spec.Compositions, v1beta1.CompositionEntry{Path: c[0], AppRevision: c[1], Cluster: c[2], Namespace: "prod", Type: "postgres"})
	}
	e.trackers.Root = root
	e.app.Status.LatestRevision = &common.Revision{Name: e.trackers.Current.Name}
	e.app.Status.Workflow = &common.WorkflowStatus{Finished: true, Phase: workflowv1alpha1.WorkflowStateSucceeded}
	return e
}

func TestWhichCompositionWaitsBeforeItLeaves(t *testing.T) {
	db, api := of("db", "postgres"), of("api", "webservice", "db")
	both := []common.ApplicationComponent{db, api}
	backup := hookFor("backup", "postgres")
	for name, tc := range map[string]struct {
		estate                func(*estate) *estate
		waits, plain, leaving []string
	}{
		"out of one cluster of two": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both).rev("shop-v2", both).with(backup).composed([3]string{"db", "shop-v2", "eu"}, [3]string{"db", "shop-v1", "us"})
			},
			waits: []string{"db@us"}, leaving: []string{"db postgres us/prod shop-v1 Waiting"},
		},
		"no longer in the Application": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both).rev("shop-v2", both[1:]).with(backup).composed([3]string{"db", "shop-v1", "local"})
			},
			waits: []string{"db@local"}, leaving: []string{"db postgres local/prod shop-v1 Waiting"},
		},
		"with the Application": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both).deleted().with(backup).composed([3]string{"db", "shop-v1", "local"})
			},
			waits: []string{"db@local"}, leaving: []string{"db postgres local/prod shop-v1 Waiting"},
		},
		"of another type now": {
			estate: func(e *estate) *estate {
				aurora := inTracker("aurora", "")
				aurora.Component = "db"
				return e.rev("shop-v1", both).rev("shop-v2", []common.ApplicationComponent{of("db", "aurora")}, aurora).with(backup).composed([3]string{"db", "shop-v1", "local"})
			},
			waits: []string{"db@local"}, leaving: []string{"db postgres local/prod shop-v1 Waiting"},
		},
		"whose first deploy failed": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both).rev("shop-v2", both[1:]).with(backup).composed([3]string{"db", "", "local"})
			},
			waits: []string{"db@local"}, leaving: []string{"db postgres local/prod shop-v1 Waiting"},
		},
		"while a later revision is rolled out, having waited": {
			estate: func(e *estate) *estate {
				e.rev("shop-v1", both).rev("shop-v2", both[1:]).with(backup).composed([3]string{"db", "shop-v1", "local"})
				e.pass()
				e.goes(v2alpha1.OperationPhaseFailed, 1)
				e.app.Status.Workflow = &common.WorkflowStatus{Phase: workflowv1alpha1.WorkflowStateExecuting}
				return e
			},
			waits: []string{"db@local"}, leaving: []string{"db postgres local/prod shop-v1 Failed"},
		},
		"with no hook for its type": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both).rev("shop-v2", both[1:]).with(hookFor("backup", "mysql")).composed([3]string{"db", "shop-v1", "local"})
			},
		},
		"while the new revision is rolled out": {
			estate: func(e *estate) *estate {
				e.rev("shop-v1", both).rev("shop-v2", both).with(backup).composed([3]string{"db", "shop-v1", "local"})
				e.app.Status.Workflow = &common.WorkflowStatus{Phase: workflowv1alpha1.WorkflowStateExecuting}
				return e
			},
		},
		"what a component that waits depends on": {
			estate: func(e *estate) *estate {
				return e.rev("shop-v1", both, at("api", "local")).rev("shop-v2", nil).with(hookFor("drain", "webservice")).composed([3]string{"db", "shop-v1", "local"})
			},
			waits: []string{"db@local"}, plain: []string{"api@local"}, leaving: []string{"api webservice local/prod shop-v1 Waiting"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := tc.estate(newEstate(t))
			for range 2 {
				require.ElementsMatch(t, tc.plain, e.pass())
				var waits []string
				for _, c := range e.trackers.Root.Spec.Compositions {
					if e.last.hasComposition(c) {
						waits = append(waits, c.Path+"@"+c.Cluster)
					}
				}
				require.Equal(t, tc.waits, waits)
				require.Equal(t, tc.leaving, e.leaving())
				require.Len(t, operationsIn(t, e.cli), len(tc.leaving))
			}
		})
	}
}

func TestACompositionThatIsBackStays(t *testing.T) {
	db := []common.ApplicationComponent{of("db", "postgres")}
	e := newEstate(t).rev("shop-v1", db).rev("shop-v2", nil).with(hookFor("backup", "postgres")).composed([3]string{"db", "shop-v1", "local"})
	e.pass()
	require.Equal(t, []string{"db postgres local/prod shop-v1 Waiting"}, e.leaving())

	e.rev("shop-v3", db).composed([3]string{"db", "shop-v3", "local"})
	require.NoError(t, e.cli.Create(context.Background(), e.objs[len(e.objs)-1]))
	root := e.trackers.Root.DeepCopy()
	root.Labels = map[string]string{oam.LabelAppName: "shop", oam.LabelAppNamespace: "prod", oam.LabelAppUID: "shop"}
	require.NoError(t, e.cli.Create(context.Background(), root))
	e.trackersInHub("shop-v3")
	e.pass()
	require.Empty(t, e.leaving())
	require.Equal(t, v2alpha1.OperationActionTerminate, operationsIn(t, e.cli)[0].Status.Request.Action)
}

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
	"testing"
	"time"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// moves has placement take component off from, to to, at a minute, once the Application's workflow has succeeded. What it was
// recorded as before is what the hub has stored.
func (e *estate) moves(component, from, to string, minute int) {
	e.placed(common.ComponentPlacement{Component: component, Topology: "where", Clusters: []string{to}, Leaving: []string{from},
		LeavingSince: map[string]metav1.Time{from: {Time: e.since.Add(time.Duration(minute) * time.Minute)}}})
}

func (e *estate) placed(as ...common.ComponentPlacement) {
	e.app.Status.Placements = as
	e.app.Status.Workflow = &common.WorkflowStatus{Finished: true, Phase: workflowv1alpha1.WorkflowStateSucceeded}
	e.stored = e.app.DeepCopy()
}

func movedEstate(t *testing.T) *estate {
	db := []common.ApplicationComponent{of("db", "postgres"), of("api", "webservice", "db")}
	e := newEstate(t).rev("shop-v1", db, at("db", "us"), at("db", "eu"), at("api", "us")).with(hookFor("backup", "postgres"))
	e.trackers.Current.CreationTimestamp = metav1.Time{Time: e.since}
	return e
}

// created has the newest Operation be from a minute, since the fake hub has no clock of ours.
func (e *estate) created(minute int) {
	ops := operationsIn(e.t, e.cli)
	op := &ops[len(ops)-1]
	op.CreationTimestamp = metav1.Time{Time: e.since.Add(time.Duration(minute) * time.Minute)}
	require.NoError(e.t, e.cli.Update(context.Background(), op))
}

func TestAComponentThatIsMovedWaitsForItsOperation(t *testing.T) {
	e := movedEstate(t)
	require.Empty(t, e.pass(), "nothing moves")

	e.moves("db", "us", "eu", 1)
	require.Equal(t, []string{"db@us"}, e.pass())
	require.Equal(t, []string{"db postgres us/prod shop-v1 Waiting"}, e.leaving())
	require.Equal(t, []string{"db@us"}, e.pass())
	ops := operationsIn(t, e.cli)
	require.Len(t, ops, 1)
	require.Equal(t, []string{"us"}, ops[0].Spec.Clusters)
	require.Nil(t, ops[0].Status.Request, "its live tracker having it does not say it is back")
	require.False(t, e.frees(at("db", "us")))

	e.created(2)
	e.goes(v2alpha1.OperationPhaseSucceeded, 3)
	require.Empty(t, e.pass())
	require.Empty(t, e.leaving())
	require.True(t, e.frees(at("db", "us")))
}

func TestACompositionThatIsMovedWaitsForItsOperation(t *testing.T) {
	db := []common.ApplicationComponent{of("db", "postgres")}
	e := newEstate(t).rev("shop-v1", db).with(hookFor("backup", "postgres")).composed([3]string{"db", "shop-v1", "us"}, [3]string{"db", "shop-v1", "eu"})
	us := e.trackers.Root.Spec.Compositions[0]
	e.pass()
	require.Empty(t, e.leaving(), "nothing moves")

	e.moves("db", "us", "eu", 1)
	for range 2 {
		e.pass()
		require.Equal(t, []string{"db postgres us/prod shop-v1 Waiting"}, e.leaving())
		require.Len(t, operationsIn(t, e.cli), 1)
		require.False(t, e.frees(resourcetracker.CompositionResource(us)))
	}

	e.created(2)
	e.goes(v2alpha1.OperationPhaseSucceeded, 3)
	e.pass()
	require.Empty(t, e.leaving())
	require.True(t, e.frees(resourcetracker.CompositionResource(us)))
}

func TestAMoveIsAskedAboutOnceItIsStored(t *testing.T) {
	e := movedEstate(t)
	was := e.app.DeepCopy()
	e.moves("db", "us", "eu", 1)
	e.stored = was
	require.Empty(t, e.pass())
	require.False(t, e.frees(at("db", "us")), "nor does it go before anybody was asked")
	require.Empty(t, operationsIn(t, e.cli))
}

func TestAMoveIsNotAskedAboutWhileAnEarlierOneIsStored(t *testing.T) {
	e := movedEstate(t)
	e.moves("db", "us", "eu", 1)
	was := e.app.DeepCopy()
	e.moves("db", "us", "eu", 5)
	e.stored = was
	require.Empty(t, e.pass())
	require.False(t, e.frees(at("db", "us")))
	require.Empty(t, operationsIn(t, e.cli))
}

func TestAMoveWaitsUntilTheComponentIsUpWhereItWent(t *testing.T) {
	e := movedEstate(t)
	e.moves("db", "us", "eu", 1)
	e.app.Status.Workflow = &common.WorkflowStatus{Phase: workflowv1alpha1.WorkflowStateExecuting}
	require.Empty(t, e.pass())
	require.False(t, e.frees(at("db", "us")))
	require.Empty(t, operationsIn(t, e.cli))

	e.app.Status.Workflow = e.stored.Status.Workflow
	e.pass()
	e.app.Status.Workflow = &common.WorkflowStatus{Phase: workflowv1alpha1.WorkflowStateExecuting}
	require.Equal(t, []string{"db@us"}, e.pass(), "an Operation that has started is still told of while the workflow runs again")
	require.NotEmpty(t, e.leaving())
}

func TestAMoveIsNotAskedAboutUntilItIsSettled(t *testing.T) {
	e := movedEstate(t)
	e.placed(common.ComponentPlacement{Component: "db", Topology: "where", Clusters: []string{"eu"}, Leaving: []string{"us"}})
	require.Empty(t, e.pass(), "it may be there for another topology still")
	require.False(t, e.frees(at("db", "us")))
	require.Empty(t, operationsIn(t, e.cli))
}

func TestWhatAStepPutBackDoesNotMove(t *testing.T) {
	e := movedEstate(t)
	e.moves("db", "us", "eu", 1)
	e.services = []common.ApplicationComponentStatus{{Name: "db", Cluster: "us"}}
	require.Empty(t, e.pass())
	require.False(t, e.frees(at("db", "us")))
}

func TestAMoveThatIsTakenBackEndsItsOperation(t *testing.T) {
	e := movedEstate(t)
	e.moves("db", "us", "eu", 1)
	e.pass()
	e.trackersInHub("shop-v1")
	e.placed(common.ComponentPlacement{Component: "db", Topology: "where", Clusters: []string{"us"}})
	require.Empty(t, e.pass())
	ops := operationsIn(t, e.cli)
	require.Equal(t, v2alpha1.OperationActionTerminate, ops[0].Status.Request.Action)
	require.Equal(t, operation.EndedFor(e.app), ops[0].Status.Request.By)
}

func TestAComponentStaysWhereAnotherTopologyHasIt(t *testing.T) {
	e := movedEstate(t)
	e.moves("db", "us", "eu", 1)
	e.placed(append(e.app.Status.Placements, common.ComponentPlacement{Component: "db", Topology: "also", Clusters: []string{"us"}})...)
	require.Empty(t, e.pass())
	require.Empty(t, operationsIn(t, e.cli))
}

func TestAComponentThatIsMovedAgainHasAnotherOperation(t *testing.T) {
	for name, over := range map[string]func(*estate){
		"failed":    func(e *estate) { e.goes(v2alpha1.OperationPhaseFailed, 3) },
		"succeeded": func(e *estate) { e.goes(v2alpha1.OperationPhaseSucceeded, 3) },
		"skipped": func(e *estate) {
			op := e.goes(v2alpha1.OperationPhaseSuspended, 3)
			op.Status.Skipped = &v2alpha1.OperationSkipped{Time: metav1.Time{Time: e.since.Add(4 * time.Minute)}}
			require.NoError(e.t, e.cli.Status().Update(context.Background(), op))
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := movedEstate(t)
			e.moves("db", "us", "eu", 1)
			e.pass()
			e.created(2)
			over(e)
			e.pass()
			require.Len(t, operationsIn(t, e.cli), 1, "for as long as it is the same move")

			// The copy was never removed: it was wanted there again, and is not now.
			e.placed(common.ComponentPlacement{Component: "db", Topology: "where", Clusters: []string{"us"}})
			require.Empty(t, e.pass())
			e.moves("db", "us", "eu", 9)
			require.Equal(t, []string{"db@us"}, e.pass())
			require.Equal(t, []string{"db postgres us/prod shop-v1 Waiting"}, e.leaving())
			require.Len(t, operationsIn(t, e.cli), 2)
		})
	}
}

func TestWhatAMovedComponentNeedsMovesAfterIt(t *testing.T) {
	apps := []common.ApplicationComponent{of("vols", "volume"), of("db", "postgres", "vols"), of("cdn", "cache")}
	e := newEstate(t).rev("shop-v1", apps, at("db", "us"), at("vols", "us"), at("cdn", "us")).with(hookFor("backup", "postgres"))
	since := map[string]metav1.Time{"us": {Time: e.since}}
	var all []common.ComponentPlacement
	for _, c := range []string{"db", "vols", "cdn"} {
		all = append(all, common.ComponentPlacement{Component: c, Topology: "where", Clusters: []string{"eu"}, Leaving: []string{"us"}, LeavingSince: since})
	}
	e.placed(all...)
	require.ElementsMatch(t, []string{"db@us", "vols@us"}, e.pass())
	require.True(t, e.frees(at("cdn", "us")))
}

func TestAnApplicationThatChangesDuringAMoveKeepsTheOperation(t *testing.T) {
	for name, change := range map[string]func(*estate){
		"updated": func(e *estate) { e.rev("shop-v2", e.app.Spec.Components, at("db", "eu"), at("api", "us")) },
		"deleted": func(e *estate) { e.deleted() },
	} {
		t.Run(name, func(t *testing.T) {
			e := movedEstate(t)
			e.moves("db", "us", "eu", 1)
			e.pass()
			change(e)
			require.Contains(t, e.pass(), "db@us")
			for _, op := range operationsIn(t, e.cli) {
				if op.Spec.Clusters[0] == "us" {
					require.Nil(t, op.Status.Request)
					continue
				}
				require.Equal(t, "deleted", name, "only what leaves has one")
			}
			require.LessOrEqual(t, len(operationsIn(t, e.cli)), map[string]int{"updated": 1, "deleted": 2}[name])
		})
	}
}

func TestDriftIsNotCorrectedInWhatIsMoved(t *testing.T) {
	e := movedEstate(t)
	h := &AppHandler{app: e.app}
	require.False(t, h.movedAway(at("db", "us")))
	e.moves("db", "us", "eu", 1)
	require.True(t, h.movedAway(at("db", "us")))
	require.False(t, h.movedAway(at("db", "eu")))
	require.False(t, h.movedAway(at("api", "us")))
	require.False(t, h.movedAway(v1beta1.ManagedResource{}))
}

func TestWhatIsMovedIsThereUntilItIsGone(t *testing.T) {
	e := movedEstate(t)
	e.moves("db", "us", "eu", 1)
	e.pass()
	ops := operationsIn(t, e.cli)
	left := operation.LeftOf(&ops[0])
	there, err := operation.StillThere(context.Background(), e.cli, e.app, left)
	require.NoError(t, err)
	require.NotEmpty(t, there)

	e.placed(common.ComponentPlacement{Component: "db", Topology: "where", Clusters: []string{"eu"}})
	there, err = operation.StillThere(context.Background(), e.cli, e.app, left)
	require.NoError(t, err)
	require.Empty(t, there)
}

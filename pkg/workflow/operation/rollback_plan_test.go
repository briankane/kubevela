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

package operation

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func appRunning(image, publishVersion string) *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "prod", UID: "u1", Generation: 1},
		Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: image, Type: "webservice"}}}}
	app.Status.Workflow = &common.WorkflowStatus{Finished: true}
	app.Status.LatestRevision = &common.Revision{Name: "shop-v3", Revision: 3}
	if publishVersion != "" {
		oam.SetPublishVersion(app, publishVersion)
	}
	return app
}

func revisionOf(name, image, publishVersion string, succeeded bool) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "prod", Labels: map[string]string{oam.LabelAppName: "shop"}}}
	rev.Spec.Application = *appRunning(image, publishVersion)
	rev.Status.Succeeded = succeeded
	if publishVersion != "" {
		oam.SetPublishVersion(rev, publishVersion)
	}
	return rev
}

func hubWith(objs ...client.Object) client.Client {
	return fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithStatusSubresource(&v1beta1.Application{}).WithObjects(objs...).Build()
}

func TestPlanRollbackNamesWhatItDeletes(t *testing.T) {
	ctx := context.Background()
	app := appRunning("three", "three")
	cli := hubWith(app, revisionOf("shop-v1", "one", "one", true), revisionOf("shop-v2", "two", "", true), revisionOf("shop-v3", "three", "three", false))
	plan, err := PlanRollback(ctx, cli, app)
	require.NoError(t, err)
	require.Equal(t, "shop-v1", plan.To.Name)
	require.Equal(t, []string{"shop-v3", "shop-v2"}, plan.DeletedNames())

	app = appRunning("three", "")
	plan, err = PlanRollback(ctx, hubWith(app, revisionOf("shop-v3", "three", "", true)), app)
	require.NoError(t, err)
	require.Equal(t, "shop-v3", plan.To.Name)
	require.Empty(t, plan.Deletes)
}

func TestRollbackNamesTheRevision(t *testing.T) {
	app := appRunning("three", "three")
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "shop-v1-prod", Labels: map[string]string{
		oam.LabelAppRevision: "shop-v1", oam.LabelAppName: "shop", oam.LabelAppNamespace: "prod", oam.LabelAppUID: "u1"}},
		Spec: v1beta1.ResourceTrackerSpec{Type: v1beta1.ResourceTrackerTypeVersioned, ApplicationGeneration: 1}}
	cli := hubWith(app, rt, revisionOf("shop-v1", "one", "one", true), revisionOf("shop-v3", "three", "three", false))
	out := &bytes.Buffer{}
	require.NoError(t, NewApplicationWorkflowOperator(cli, out, app).Rollback(context.Background()))
	require.Contains(t, out.String(), "Find succeeded application revision shop-v1 (PublishVersion: one) to rollback.\n")
}

func TestRollbackToARevision(t *testing.T) {
	ctx := context.Background()
	one := revisionOf("shop-v1", "one", "", true)
	app := appRunning("three", "")
	cli := hubWith(app, one)
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), app))
	name, err := RollbackTo(ctx, cli, app, "v1", "rollback-1")
	require.NoError(t, err)
	require.Equal(t, "shop-v1", name)
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), app))
	require.Equal(t, "one", app.Spec.Components[0].Name)
	require.Empty(t, oam.GetPublishVersion(app), "an Application without a publish version keeps having none")
	_, err = RollbackTo(ctx, cli, app, "shop-v1", "rollback-1")
	require.ErrorContains(t, err, "Application shop is what revision shop-v1 has already")
	_, err = RollbackTo(ctx, cli, app, "9", "rollback-1")
	require.ErrorContains(t, err, "Application shop has no revision shop-v9")

	app = appRunning("three", "three")
	cli = hubWith(app, revisionOf("shop-v1", "one", "one", true), revisionOf("shop-v3", "three", "three", false))
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), app))
	_, err = RollbackTo(ctx, cli, app, "1", "rollback-1")
	require.NoError(t, err)
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), app))
	require.Equal(t, "one", app.Spec.Components[0].Name)
	require.Equal(t, "rollback-1", oam.GetPublishVersion(app), "a new one, for it to be deployed")
	require.Equal(t, "shop-v4", app.Status.LatestRevision.Name)
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "prod", Name: "shop-v3"}, &v1beta1.ApplicationRevision{}), "no revision is deleted")

	app = appRunning("three", "")
	app.Status.Workflow.Finished = false
	_, err = RollbackTo(ctx, hubWith(app, one.DeepCopy()), app, "v1", "rollback-1")
	require.ErrorContains(t, err, "can not rollback a running workflow")
}

func TestScheduleAndCancelARestart(t *testing.T) {
	ctx := context.Background()
	app := appRunning("three", "")
	cli := hubWith(app)
	value := func() string {
		require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), app))
		return app.Annotations[oam.AnnotationWorkflowRestart]
	}
	require.NoError(t, ScheduleRestart(ctx, cli, app, oam.WorkflowRestart{Recurring: true, Every: 24 * time.Hour}))
	require.Equal(t, "24h0m0s", value())
	at := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	require.NoError(t, ScheduleRestart(ctx, cli, app, oam.WorkflowRestart{At: at}))
	require.Equal(t, "2030-01-02T03:04:05Z", value())
	require.ErrorContains(t, ScheduleRestart(ctx, cli, app, oam.WorkflowRestart{Recurring: true, Every: time.Second}), "at least")

	app.Status.WorkflowRestartScheduledAt = &metav1.Time{Time: at}
	require.NoError(t, cli.Status().Update(ctx, app))
	was, err := CancelRestart(ctx, cli, app)
	require.NoError(t, err)
	require.True(t, was)
	require.Empty(t, value())
	require.Nil(t, app.Status.WorkflowRestartScheduledAt)
	require.NotNil(t, app.Status.Workflow, "only the schedule goes")
	was, err = CancelRestart(ctx, cli, app)
	require.NoError(t, err)
	require.False(t, was)
}

func TestARollbackToARevisionIsDoneOnceForARun(t *testing.T) {
	ctx := context.Background()
	key := client.ObjectKey{Namespace: "prod", Name: "shop"}
	for name, version := range map[string]string{"with a publish version": "three", "without one": ""} {
		t.Run(name, func(t *testing.T) {
			app := appRunning("three", version)
			cli := hubWith(app, revisionOf("shop-v1", "one", version, true), revisionOf("shop-v3", "three", version, true))
			again := func(run string) (string, error) {
				return ControlWorkflow(ctx, ctx, cli, key, WorkflowControl{Action: WorkflowRollback, Revision: "v1", Run: run})
			}
			message, err := again("a")
			require.NoError(t, err)
			require.Equal(t, "rolled Application shop back to shop-v1", message)
			now := &v1beta1.Application{}
			require.NoError(t, cli.Get(ctx, key, now))
			require.Equal(t, "one", now.Spec.Components[0].Name)
			if version != "" {
				require.Equal(t, "rollback-v1-a", oam.GetPublishVersion(now))
			}
			// Its workflow runs by then.
			now.Status.Workflow = &common.WorkflowStatus{}
			require.NoError(t, cli.Status().Update(ctx, now))
			message, err = again("a")
			require.NoError(t, err)
			require.Contains(t, message, "already")
			revs := &v1beta1.ApplicationRevisionList{}
			require.NoError(t, cli.List(ctx, revs))
			require.Len(t, revs.Items, map[bool]int{true: 3, false: 2}[version != ""])
			if version != "" {
				_, err = again("b")
				require.ErrorContains(t, err, "can not rollback a running workflow", "another run is not that one")
			}
		})
	}
}

func TestARollbackToARevisionIsRefused(t *testing.T) {
	ctx := context.Background()
	key := client.ObjectKey{Namespace: "prod", Name: "shop"}
	other := revisionOf("shop-v2", "two", "", true)
	other.Labels[oam.LabelAppName] = "shop-v2"
	app := appRunning("three", "")
	cli := hubWith(app, other, revisionOf("shop-v1", "one", "", true))
	_, err := ControlWorkflow(ctx, ctx, cli, key, WorkflowControl{Action: WorkflowRestart, Revision: "v1"})
	require.ErrorContains(t, err, "only rollback takes a revision")
	_, err = ControlWorkflow(ctx, ctx, cli, key, WorkflowControl{Action: WorkflowRollback, Revision: "v2"})
	require.ErrorContains(t, err, "Application shop has no revision shop-v2", "it is another Application's")
	app = appRunning("three", "")
	app.Labels = map[string]string{velatypes.LabelSourceOfTruth: velatypes.FromUX}
	_, err = ControlWorkflow(ctx, ctx, hubWith(app, revisionOf("shop-v1", "one", "", true)), key, WorkflowControl{Action: WorkflowRollback, Revision: "v1"})
	require.ErrorContains(t, err, "/applications/shop/revisions")
}

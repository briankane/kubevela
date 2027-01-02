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
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func trigger(name string) v1beta1.ApplicationTrigger {
	return v1beta1.ApplicationTrigger{Name: name, Source: v1beta1.ApplicationTriggerSource{Type: "cronjob"},
		Action: v1beta1.ApplicationTriggerAction{Type: "restart-workflow"}}
}

// A rollback returns the deployed spec to an earlier revision's and keeps the Application's triggers as they are now,
// since triggers are not part of a revision.
func TestARollbackKeepsTheCurrentTriggers(t *testing.T) {
	oldSpec := v1beta1.ApplicationSpec{Components: []apicommon.ApplicationComponent{{Name: "web", Type: "webservice"}},
		Triggers: []v1beta1.ApplicationTrigger{trigger("old")}}
	now := []v1beta1.ApplicationTrigger{trigger("undo"), trigger("nightly")}

	t.Run("to the latest revision", func(t *testing.T) {
		app := &v1beta1.Application{
			ObjectMeta: metav1.ObjectMeta{Name: "myapp", Namespace: "default"},
			Spec: v1beta1.ApplicationSpec{Components: []apicommon.ApplicationComponent{{Name: "web", Type: "worker"}},
				Triggers: now},
		}
		app.Status.Workflow = &apicommon.WorkflowStatus{Finished: true}
		app.Status.LatestRevision = &apicommon.Revision{Name: "myapp-v1"}
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "myapp-v1", Namespace: "default"}}
		rev.Spec.Application.Spec = oldSpec
		cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(app, rev).WithStatusSubresource(&v1beta1.Application{}).Build()

		require.NoError(t, NewApplicationWorkflowOperator(cli, nil, app.DeepCopy()).Rollback(context.Background()))
		got := &v1beta1.Application{}
		require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(app), got))
		require.Equal(t, "webservice", got.Spec.Components[0].Type, "the spec rolls back")
		require.Equal(t, now, got.Spec.Triggers, "the triggers stay as they are")
	})

	t.Run("to a published version", func(t *testing.T) {
		app := &v1beta1.Application{
			ObjectMeta: metav1.ObjectMeta{Name: "myapp", Namespace: "default", Annotations: map[string]string{oam.AnnotationPublishVersion: "v2"}},
			Spec: v1beta1.ApplicationSpec{Components: []apicommon.ApplicationComponent{{Name: "web", Type: "worker"}},
				Triggers: now},
		}
		app.Status.Workflow = &apicommon.WorkflowStatus{Finished: true}
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "myapp-v1", Namespace: "default",
			Labels:      map[string]string{oam.LabelAppName: "myapp"},
			Annotations: map[string]string{oam.AnnotationPublishVersion: "v1"}}}
		rev.Spec.Application.Spec = oldSpec
		rev.Status.Succeeded = true
		rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "myapp-v1-default", Labels: map[string]string{
			oam.LabelAppName: "myapp", oam.LabelAppNamespace: "default", oam.LabelAppRevision: "myapp-v1"}},
			Spec: v1beta1.ResourceTrackerSpec{Type: v1beta1.ResourceTrackerTypeVersioned, ApplicationGeneration: 1}}
		cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(app, rev, rt).WithStatusSubresource(&v1beta1.Application{}).Build()

		_ = NewApplicationWorkflowOperator(cli, nil, app.DeepCopy()).Rollback(context.Background())
		got := &v1beta1.Application{}
		require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(app), got))
		require.Equal(t, "webservice", got.Spec.Components[0].Type, "the spec rolls back")
		require.Equal(t, now, got.Spec.Triggers, "the triggers stay as they are")
	})
}

// A rollback to a revision somebody names keeps them too, whether or not the Application is published.
func TestARollbackToARevisionKeepsTheCurrentTriggers(t *testing.T) {
	now := []v1beta1.ApplicationTrigger{trigger("undo"), trigger("nightly")}
	for name, published := range map[string]string{"unpublished": "", "published": "v2"} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "myapp", Namespace: "default", UID: "1"},
				Spec: v1beta1.ApplicationSpec{Components: []apicommon.ApplicationComponent{{Name: "web", Type: "worker"}}, Triggers: now}}
			rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "myapp-v1", Namespace: "default", Labels: map[string]string{oam.LabelAppName: "myapp"}}}
			if published != "" {
				oam.SetPublishVersion(app, published)
				oam.SetPublishVersion(rev, "v1")
			}
			app.Status.Workflow = &apicommon.WorkflowStatus{Finished: true}
			rev.Spec.Application.Spec = v1beta1.ApplicationSpec{Components: []apicommon.ApplicationComponent{{Name: "web", Type: "webservice"}},
				Triggers: []v1beta1.ApplicationTrigger{trigger("old")}}
			rev.Status.Succeeded = true
			cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(app, rev).WithStatusSubresource(&v1beta1.Application{}).Build()

			_, err := RollbackTo(context.Background(), cli, app.DeepCopy(), "v1", "rollback-1")
			require.NoError(t, err)
			got := &v1beta1.Application{}
			require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(app), got))
			require.Equal(t, "webservice", got.Spec.Components[0].Type, "the spec rolls back")
			require.Equal(t, now, got.Spec.Triggers, "the triggers stay as they are")

			if published == "" {
				_, err = RollbackTo(context.Background(), cli, got, "v1", "rollback-2")
				require.ErrorContains(t, err, "already", "other triggers are no difference to a revision")
			}
		})
	}
}

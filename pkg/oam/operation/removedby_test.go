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
// Package deletedby keeps who deleted something on it, since Kubernetes does not: whoever it is may not approve the Operation
package operation

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/deletedby"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func appWith(components ...string) *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop", UID: "u"}}
	for _, name := range components {
		app.Spec.Components = append(app.Spec.Components, common.ApplicationComponent{Name: name, Type: "webservice"})
	}
	return app
}

// deletedAt has app be deleted by who, or by nobody on record where that is "".
func deletedAt(t *testing.T, app *v1beta1.Application, who string) *v1beta1.Application {
	now := metav1.Now()
	app.DeletionTimestamp, app.Finalizers = &now, []string{"hold"}
	if who != "" {
		raw, err := json.Marshal(deletedby.Record{User: who, UID: app.UID, At: now})
		require.NoError(t, err)
		metav1.SetMetaDataAnnotation(&app.ObjectMeta, oam.AnnotationDeletedBy, string(raw))
	}
	return app
}

func TestWhoTookAComponentOut(t *testing.T) {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	out := func(app *v1beta1.Application, component string) string {
		return TakenOutBy(app, Left{Component: component, Is: v2alpha1.OperationLeavingComponent{Type: "webservice"}}).User
	}
	first := appWith("web")
	require.True(t, RecordTakenOut(appWith("web", "db"), first, "ann", at))
	require.Equal(t, "ann", out(first, "db"))
	require.Equal(t, at, TakenOutBy(first, Left{Component: "db"}).Time.UTC())

	second := appWith()
	second.Annotations = map[string]string{oam.AnnotationComponentRemovedBy: `{"db":{"user":"cat"}}`}
	require.True(t, RecordTakenOut(first, second, "bob", at.Add(time.Hour)))
	require.Equal(t, "ann", out(second, "db"), "it stays who did, whatever the Application says")
	require.Equal(t, "bob", out(second, "web"))

	back := appWith("db")
	require.True(t, RecordTakenOut(second, back, "cat", at))
	require.Equal(t, `{"web":{"user":"bob","time":"2026-01-01T01:00:00Z"}}`, back.Annotations[oam.AnnotationComponentRemovedBy])
	require.Empty(t, *TakenOutBy(appWith("web"), Left{Component: "db"}), "nobody is on record")

	app := appWith()
	for i := range maxTakenOut + 5 {
		next := appWith()
		name := fmt.Sprintf("c%d", i)
		app.Spec.Components = appWith(name).Spec.Components
		RecordTakenOut(app, next, "ann", at.Add(time.Duration(i)*time.Minute))
		app = next
	}
	require.Len(t, takenOut(app), maxTakenOut)
	require.Empty(t, out(app, "c4"))
	require.Equal(t, "ann", out(app, "c5"))
}

func TestWhoHadAComponentLeaveACluster(t *testing.T) {
	policy := func(name string) v1beta1.AppPolicy { return v1beta1.AppPolicy{Name: name, Type: "topology"} }
	was := appWith("web")
	was.Spec.Policies = []v1beta1.AppPolicy{policy("west")}
	was.Spec.Workflow = &v1beta1.Workflow{Steps: []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "step-0", Type: "deploy"}}}}
	same := was.DeepCopy()
	same.Spec.Workflow.Steps[0].Name = ""
	require.False(t, RecordPlacement(was, same, "ann"), "a step that is named for it is the same")
	require.Empty(t, same.Spec.Workflow.Steps[0].Name)

	moved := was.DeepCopy()
	moved.Spec.Policies[0] = policy("east")
	require.True(t, RecordPlacement(was, moved, "ann"))
	require.Equal(t, "ann", TakenOutBy(moved, Left{Component: "web", Is: v2alpha1.OperationLeavingComponent{Type: "webservice"}}).User)

	edited := moved.DeepCopy()
	edited.Spec.Components[0].Type = "worker"
	edited.Annotations = nil
	RecordPlacement(moved, edited, "bob")
	RecordTypeChanges(moved, edited, "bob")
	require.Equal(t, "ann", edited.Annotations[oam.AnnotationPlacementChangedBy])
	require.Equal(t, "bob", TakenOutBy(edited, Left{Component: "web", Is: v2alpha1.OperationLeavingComponent{Type: "webservice"}}).User)

	require.Equal(t, "cat", TakenOutBy(deletedAt(t, moved, "cat"), Left{Component: "web"}).User)
	require.Nil(t, TakenOutBy(deletedAt(t, appWith("web"), ""), Left{Component: "web"}))
}

func TestARemovalSaysWhoDeletedWhatItIsFor(t *testing.T) {
	const role = "system:serviceaccount:access:vela-role-admin"
	ctx := context.Background()
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: "bye"}}
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	for name, tc := range map[string]struct{ first, again, spec, by string }{
		"whoever deleted it": {first: "ann", again: "bob", spec: "ann", by: "ann"},
		"whoever deletes it again, where nobody is on record": {again: "bob", by: "bob"},
		"or where nobody can be named":                        {first: role, again: "bob", spec: role, by: "bob"},
		"nobody until then":                                   {},
	} {
		t.Run(name, func(t *testing.T) {
			cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(tmpl.DeepCopy()).WithStatusSubresource(&v2alpha1.Operation{}).Build()
			hold := func(app *v1beta1.Application) {
				h, err := HoldRemoval(ctx, cli, Removal{Target: v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app.Name}, UID: types.UID("u"),
					By: DeletedBy(app), Application: app, Describe: func() (*v2alpha1.OperationRemoved, string) {
						return &v2alpha1.OperationRemoved{UID: "u", Namespace: "prod", Application: &v2alpha1.OperationRemovedApplication{}}, ""
					}})
				require.NoError(t, err)
				require.True(t, h.Held, h.Message)
			}
			hold(deletedAt(t, appWith("web"), tc.first))
			hold(deletedAt(t, appWith("web"), tc.again))
			hold(deletedAt(t, appWith("web"), ""))
			ops := &v2alpha1.OperationList{}
			require.NoError(t, cli.List(ctx, ops, client.InNamespace("prod")))
			require.Len(t, ops.Items, 1)
			op := &ops.Items[0]
			if tc.spec == "" {
				require.Nil(t, op.Spec.Removal.RemovedBy)
			} else {
				require.Equal(t, tc.spec, op.Spec.Removal.RemovedBy.User)
			}
			if tc.by == "" {
				require.Nil(t, RemovedBy(op))
			} else {
				require.Equal(t, tc.by, RemovedBy(op).User)
			}
		})
	}
}

/*
Copyright 2023 The KubeVela Authors.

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
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// recording has shop in the clusters east and west, and a template "run" that writes patch to its status. refused is as
// statusOf has it.
func recording(t *testing.T, patch string, change func(*v2alpha1.OperationTemplate)) (h *hub, refused *error) {
	t.Helper()
	h = shopHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{
			Name: "record", Type: "write-status", Properties: &runtime.RawExtension{Raw: []byte(`{"patch":` + patch + `}`)}}}}
		if change != nil {
			change(tmpl)
		}
	})
	for _, o := range shippedStep(t, "write-status") {
		require.NoError(t, h.Client.Create(context.Background(), o))
	}
	h.dispatch(t, "east", "west")
	return h, h.statusOf(t)
}

// recorded is what shop's status has, by component and cluster.
func (h *hub) recorded(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, e := range h.shop(t).Status.OperationStatus {
		out[e.Component+"/"+e.Cluster] = e.Operation + " " + string(e.Values.Raw)
	}
	return out
}

const lastBackup = `{"lastBackup":{"operation":"$(context.operationName)","cluster":"$(context.cluster)","size":3}}`

func TestAStepRecordsOnTheOperationsTargetInEachCluster(t *testing.T) {
	h, refused := recording(t, lastBackup, nil)
	*refused = denied
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, map[string]string{
		"/east": `first {"lastBackup":{"cluster":"east","operation":"first","size":3}}`,
		"/west": `first {"lastBackup":{"cluster":"west","operation":"first","size":3}}`,
	}, h.recorded(t))
	require.Equal(t, []string{"KubeVela", "KubeVela"}, h.toShop(), "the account its steps run as may not write an Application's status")
}

func TestAComponentsRecordNamesIt(t *testing.T) {
	h, _ := recording(t, `{}`, nil)
	op := &v2alpha1.Operation{Spec: v2alpha1.OperationSpec{
		Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "web"}}}
	op.Namespace, op.Name = "team", "first"
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{}
	r := &Reconciler{Client: h.Client, APIReader: h.Client}
	got, err := r.statusWriter(context.Background(), op, "east")([]byte(`{"done":true}`))
	require.NoError(t, err)
	require.False(t, got.Failed, got.Message)
	require.Equal(t, map[string]string{"web/east": `first {"done":true}`}, h.recorded(t))
}

func TestARunOnceRecordIsOfNoCluster(t *testing.T) {
	h, _ := recording(t, `{"done":true}`, func(tmpl *v2alpha1.OperationTemplate) { tmpl.Spec.Attach.RunOnce = true })
	op := h.start(t, "first")
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, map[string]string{"/": `first {"done":true}`}, h.recorded(t))
}

func TestWhatCannotBeRecordedFailsTheStep(t *testing.T) {
	t.Run("an Operation with no target", func(t *testing.T) {
		h, _ := recording(t, `{"done":true}`, func(tmpl *v2alpha1.OperationTemplate) { tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeNone })
		op := &v2alpha1.Operation{Spec: v2alpha1.OperationSpec{Template: "run", Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Clusters: []string{localCluster}}}
		op.Namespace, op.Name, op.UID = "team", "first", "uid-first"
		require.NoError(t, h.Client.Create(context.Background(), op))
		h.look(t, op, 4)
		require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
		require.Contains(t, op.Status.Message, "the Operation runs against no Application to write status on")
	})

	for name, c := range map[string]struct {
		err   error
		fails bool
	}{
		"a write refused":          {denied, true},
		"a write that may succeed": {kerrors.NewInternalError(context.DeadlineExceeded), false},
		"a write that conflicts":   {kerrors.NewConflict(v2alpha1.SchemeGroupVersion.WithResource("x").GroupResource(), "shop", nil), false},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := recording(t, `{"done":true}`, nil)
			h.refuseStatus(t, c.err)
			op := h.start(t, "first", "east")
			h.look(t, op, 3)
			require.Equal(t, c.fails, op.IsTerminal(), op.Status.Message)
			if c.fails {
				require.Contains(t, op.Status.Message, c.err.Error())
			}
		})
	}
}

// refuseStatus has every write to shop's status come to err.
func (h *hub) refuseStatus(t *testing.T, err error) {
	t.Helper()
	h.Client = refusing(h.Client.(client.WithWatch), err)
}

func refusing(cli client.WithWatch, err error) client.WithWatch {
	return interceptor.NewClient(cli, interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
		if obj.GetName() == "shop" {
			return err
		}
		return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
	}})
}

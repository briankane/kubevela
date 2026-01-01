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
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/yaml"

	"github.com/kubevela/pkg/util/singleton"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
)

// control is the workflow control called name, as the chart installs it.
func control(t *testing.T, name string) *v2alpha1.OperationTemplate {
	t.Helper()
	raw, err := os.ReadFile("../../../../../charts/vela-core/operation-templates/" + name + ".yaml")
	require.NoError(t, err)
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, yaml.UnmarshalStrict([]byte(strings.Replace(string(raw), `{{ include "systemDefinitionNamespace" . }}`, "vela-system", 1)), tmpl))
	return tmpl
}

// controlling has shop, whose workflow runs, in the clusters east and west, and the control called name as the template
// "run". refused is as statusOf has it.
func controlling(t *testing.T, name string, change func(*v2alpha1.OperationTemplate)) (h *hub, refused *error) {
	t.Helper()
	h = shopHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec = control(t, name).Spec
		if change != nil {
			change(tmpl)
		}
	})
	for _, o := range shippedStep(t, "application-workflow") {
		require.NoError(t, h.Client.Create(context.Background(), o))
	}
	h.dispatch(t, "east", "west")
	app := h.shop(t)
	app.Status.Workflow = &common.WorkflowStatus{}
	require.NoError(t, h.Client.Update(context.Background(), app))
	return h, h.statusOf(t)
}

// statusOf has h take writes to shop's status, noting who makes each. refused is what comes of one as somebody other than
// KubeVela.
func (h *hub) statusOf(t *testing.T) (refused *error) {
	t.Helper()
	h.writes, refused = nil, new(error)
	writes := func(ctx context.Context, obj client.Object) error {
		if obj.GetName() != "shop" {
			return nil
		}
		who := "KubeVela"
		if u, ok := auth.NamedUserFrom(ctx); ok {
			who = u.GetName()
			if *refused != nil {
				return *refused
			}
		}
		h.writes = append(h.writes, request{who, "shop"})
		return nil
	}
	// shop's status is no subresource of this hub's.
	h.Client = interceptor.NewClient(h.Client.(client.WithWatch), interceptor.Funcs{
		SubResourceUpdate: func(ctx context.Context, c client.Client, sub string, obj client.Object, opts ...client.SubResourceUpdateOption) error {
			if err := writes(ctx, obj); err != nil {
				return err
			}
			if obj.GetName() == "shop" {
				return h.save(obj)
			}
			return c.SubResource(sub).Update(ctx, obj, opts...)
		},
		SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
			if err := writes(ctx, obj); err != nil {
				return err
			}
			if obj.GetName() == "shop" {
				return h.save(obj)
			}
			return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
		},
	})
	singleton.KubeClient.Set(h.Client)
	return refused
}

// save writes obj without noting it.
func (h *hub) save(obj client.Object) error {
	h.Lock()
	n := len(h.writes)
	h.Unlock()
	err := h.Client.Update(context.Background(), obj)
	h.Lock()
	h.writes = h.writes[:n]
	h.Unlock()
	return err
}

func (h *hub) shop(t *testing.T) *v1beta1.Application {
	t.Helper()
	app := &v1beta1.Application{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "shop"}, app))
	return app
}

const controlsAccount = "system:serviceaccount:vela-system:vela-workflow-controls"

func (h *hub) toShop() (who []string) {
	for _, w := range h.writes {
		if strings.HasSuffix(w.what, "shop") {
			who = append(who, w.who)
		}
	}
	return who
}

func TestARunOnceTemplateRunsOnceInTheHub(t *testing.T) {
	h, _ := regions(t, func(tmpl *v2alpha1.OperationTemplate) { tmpl.Spec.Attach.RunOnce = true }, "where")
	op := h.start(t, "first")
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, map[string]string{localCluster: "succeeded"}, phases(op))
	require.Equal(t, []string{"stepa-local"}, h.ordered("stepa-local", "stepa-east", "stepa-west"))

	h.dispatch(t)
	early := h.start(t, "early")
	h.look(t, early, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, early.Status.Phase, "its Application is in no cluster yet: %s", early.Status.Message)
}

func TestAControlIsDoneOnceForAnApplicationInTwoClusters(t *testing.T) {
	for name, does := range map[string]func(*common.WorkflowStatus) bool{
		"workflow-suspend":   func(st *common.WorkflowStatus) bool { return st.Suspend },
		"workflow-terminate": func(st *common.WorkflowStatus) bool { return st.Terminated },
		"workflow-restart":   func(st *common.WorkflowStatus) bool { return st == nil },
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := controlling(t, name, nil)
			op := h.start(t, "first")
			h.look(t, op, 4)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
			require.True(t, does(h.shop(t).Status.Workflow))
			require.Equal(t, []string{controlsAccount}, h.toShop())
		})
	}
}

func TestAControlDoesNotWaitForAnother(t *testing.T) {
	h, _ := controlling(t, "workflow-suspend", nil)
	op := h.start(t, "first")
	h.look(t, op, 4)
	require.Empty(t, h.leases(t))
}

func TestAControlThatCannotBeDoneFailsAndSaysWhy(t *testing.T) {
	h, refused := controlling(t, "workflow-suspend", nil)
	*refused = denied
	op := h.start(t, "first")
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
	require.Contains(t, op.Status.Message, "suspend: ")
	require.Contains(t, op.Status.Message, "forbidden")

	t.Run("but not for what may pass", func(t *testing.T) {
		h, refused := controlling(t, "workflow-suspend", nil)
		*refused = kerrors.NewInternalError(context.DeadlineExceeded)
		op := h.start(t, "first")
		h.look(t, op, 3)
		require.False(t, op.IsTerminal(), op.Status.Message)
	})
}

// A rollback and a restart from one step take more than the account has. KubeVela lends its own access to the hub's
// templates only.
func TestKubeVelaLendsItsAccessToTheHubsTemplatesOnly(t *testing.T) {
	good := v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{}}
	rev := &v1beta1.ApplicationRevision{}
	rev.Namespace, rev.Name, rev.Spec.Application.Spec = "team", "shop-v1", good
	for ns, who := range map[string]string{"vela-system": "KubeVela", "team": "system:serviceaccount:team:mine"} {
		t.Run(ns, func(t *testing.T) {
			h, _ := controlling(t, "workflow-rollback", nil)
			require.NoError(t, h.Client.Create(context.Background(), rev.DeepCopy()))
			if ns == "team" {
				own := control(t, "workflow-rollback")
				own.Namespace, own.Name, own.Spec.RunAs.ServiceAccountName = "team", "run", "mine"
				require.NoError(t, h.Client.Create(context.Background(), own))
			}
			app := h.shop(t)
			app.Status.Workflow = &common.WorkflowStatus{Finished: true}
			app.Status.LatestRevision = &common.Revision{Name: "shop-v1", Revision: 1}
			require.NoError(t, h.Client.Update(context.Background(), app))
			h.writes = nil
			op := h.start(t, "first")
			h.look(t, op, 4)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
			require.Equal(t, []string{who}, slices.Compact(h.toShop()))
		})
	}
}

func TestResumeOrSuspendOneStep(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to workflowv1alpha1.WorkflowStepPhase
	}{
		"workflow-resume":  {workflowv1alpha1.WorkflowStepPhaseSuspending, workflowv1alpha1.WorkflowStepPhaseRunning},
		"workflow-suspend": {workflowv1alpha1.WorkflowStepPhaseRunning, workflowv1alpha1.WorkflowStepPhaseSuspending},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := controlling(t, name, nil)
			app := h.shop(t)
			for _, s := range []string{"east", "west"} {
				app.Status.Workflow.Steps = append(app.Status.Workflow.Steps, workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: s, Phase: tc.from}})
			}
			require.NoError(t, h.Client.Update(context.Background(), app))
			h.writes = nil
			op := h.start(t, "first")
			op.Spec.Parameters = &runtime.RawExtension{Raw: []byte(`{"step":"west"}`)}
			require.NoError(t, h.Client.Update(context.Background(), op))
			h.look(t, op, 4)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
			steps := h.shop(t).Status.Workflow.Steps
			require.Equal(t, tc.from, steps[0].Phase)
			require.Equal(t, tc.to, steps[1].Phase)
			require.Equal(t, []string{controlsAccount}, h.toShop())
		})
	}
}

func TestRollbackToOneRevision(t *testing.T) {
	h, _ := controlling(t, "workflow-rollback", nil)
	op := h.start(t, "first")
	op.Spec.Parameters = &runtime.RawExtension{Raw: []byte(`{"revision":"v9"}`)}
	require.NoError(t, h.Client.Update(context.Background(), op))
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, "the revision reaches the control, which finds none of that name")
	require.Contains(t, op.Status.Message, "Application shop has no revision shop-v9")
}

func TestRestartFromOneStep(t *testing.T) {
	h, _ := controlling(t, "workflow-restart", nil)
	op := h.start(t, "first")
	op.Spec.Parameters = &runtime.RawExtension{Raw: []byte(`{"step":"nope"}`)}
	require.NoError(t, h.Client.Update(context.Background(), op))
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, "the step reaches the control, which finds none of that name")
	require.Contains(t, op.Status.Message, "nope")
}

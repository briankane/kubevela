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

package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func newWorkflowCommand(c velaargs.Args, order string, streams util.IOStreams) *cobra.Command {
	return NewWorkflowCommand(c, order, streams)
}

func aStep(name, kind string, phase workflowv1alpha1.WorkflowStepPhase) workflowv1alpha1.WorkflowStepStatus {
	return workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "id-" + name, Name: name, Type: kind, Phase: phase}}
}

// shop is an Application whose workflow deploys, then waits for somebody.
func shop(change func(*v1beta1.Application)) *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "prod", UID: "shop", Annotations: map[string]string{}, Labels: map[string]string{}}}
	step := func(name, kind string) oamv1alpha1.WorkflowStep {
		return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: kind}}
	}
	first, wait := step("deploy", "deploy"), step("wait", "suspend")
	first.Outputs = oamv1alpha1.StepOutputs{{Name: "url", ValueFrom: "output.url"}, {Name: "dbPassword", ValueFrom: "output.password"}}
	wait.Inputs = oamv1alpha1.StepInputs{{From: "url", ParameterKey: "message"}}
	app.Spec.Workflow = &v1beta1.Workflow{Steps: []oamv1alpha1.WorkflowStep{first, wait}}
	start := metav1.NewTime(time.Now().Add(-10 * time.Minute))
	app.Status.LatestRevision = &common.Revision{Name: "shop-v3", Revision: 3}
	app.Status.Workflow = &common.WorkflowStatus{AppRevision: "shop-v3", Mode: "StepByStep-DAG", Phase: workflowv1alpha1.WorkflowStateSuspending, Suspend: true, StartTime: start,
		ContextBackend: &corev1.ObjectReference{Name: "workflow-shop-context"},
		Steps:          []workflowv1alpha1.WorkflowStepStatus{aStep("deploy", "deploy", workflowv1alpha1.WorkflowStepPhaseSucceeded), aStep("wait", "suspend", workflowv1alpha1.WorkflowStepPhaseSuspending)}}
	if change != nil {
		change(app)
	}
	return app
}

func shopRevision(name, publishVersion string, succeeded bool) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "prod", Labels: map[string]string{oam.LabelAppName: "shop"}}}
	rev.Spec.Application = *shop(func(a *v1beta1.Application) {
		a.Spec.Components = []common.ApplicationComponent{{Name: name, Type: "webservice"}}
	})
	rev.Status.Succeeded = succeeded
	if publishVersion != "" {
		oam.SetPublishVersion(rev, publishVersion)
	}
	return rev
}

// workflowHub has objs, and the Operations that KubeVela ships to change a workflow.
func workflowHub(t *testing.T, objs ...client.Object) *placesHub {
	t.Helper()
	h := newPlacesHub(t)
	for _, action := range []string{"suspend", "resume", "restart", "terminate", "rollback"} {
		objs = append(objs, &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "workflow-" + action},
			Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication, RunOnce: true}}})
	}
	for _, o := range objs {
		want := o.DeepCopyObject().(client.Object)
		require.NoError(t, h.Client.Create(context.Background(), o))
		if app, ok := want.(*v1beta1.Application); ok {
			app.ResourceVersion = o.GetResourceVersion()
			require.NoError(t, h.Client.Status().Update(context.Background(), app))
		}
	}
	return h
}

func (h *placesHub) workflow(t *testing.T, args ...string) (out, errOut string, err error) {
	t.Helper()
	return asScript(t, h.rolloutHub, newWorkflowCommand, "", append(args, "-n", "prod")...)
}

func (h *placesHub) shop(t *testing.T) *v1beta1.Application {
	t.Helper()
	app := &v1beta1.Application{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "prod", Name: "shop"}, app))
	return app
}

func mayNotWriteStatus(a *authorizationv1.ResourceAttributes) bool { return a.Subresource == "status" }

func TestAWorkflowIsChangedByTheOperationWhereThePersonMayNot(t *testing.T) {
	for args, want := range map[string]struct{ template, params string }{
		"suspend shop":               {"workflow-suspend", ""},
		"resume shop":                {"workflow-resume", ""},
		"terminate shop":             {"workflow-terminate", ""},
		"restart shop":               {"workflow-restart", ""},
		"restart shop --step deploy": {"workflow-restart", `{"step":"deploy"}`},
	} {
		t.Run(args, func(t *testing.T) {
			h := workflowHub(t, shop(nil))
			h.mayNot = mayNotWriteStatus
			out, errOut, err := h.workflow(t, strings.Fields(args)...)
			require.NoError(t, err, errOut)
			require.Len(t, h.made, 1)
			op := h.made[0]
			require.Equal(t, want.template, op.Spec.Template)
			require.Equal(t, "prod", op.Namespace)
			require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}, op.Spec.Target)
			require.Empty(t, op.Spec.Clusters)
			if want.params == "" {
				require.Nil(t, op.Spec.Parameters)
			} else {
				require.JSONEq(t, want.params, string(op.Spec.Parameters.Raw))
			}
			require.Contains(t, errOut, "You may not change applications/status shop in prod, so the Operation "+want.template+" does it.")
			_ = out
			require.True(t, h.shop(t).Status.Workflow.Suspend, "the person writes nothing themselves")
		})
	}
}

func TestAWorkflowIsChangedByThePersonWhereTheyMay(t *testing.T) {
	h := workflowHub(t, shop(nil))
	_, _, err := h.workflow(t, "resume", "shop")
	require.NoError(t, err)
	require.False(t, h.shop(t).Status.Workflow.Suspend)
	_, _, err = h.workflow(t, "suspend", "shop", "--step", "wait")
	require.NoError(t, err)
	_, _, err = h.workflow(t, "terminate", "shop")
	require.NoError(t, err)
	require.True(t, h.shop(t).Status.Workflow.Terminated)
	_, _, err = h.workflow(t, "restart", "shop")
	require.NoError(t, err)
	require.Nil(t, h.shop(t).Status.Workflow)
	require.Empty(t, h.made)
}

func TestAWorkflowThatMayNotBeChangedSaysWhy(t *testing.T) {
	h := workflowHub(t, shop(nil))
	h.mayNot = mayNotWriteStatus
	_, _, err := h.workflow(t, "suspend", "shop", "--step", "deploy")
	exits(t, ui.CodeNotPermitted, err, "the Operation you could run instead has no --step")

	for _, name := range []string{"workflow-suspend", "workflow-restart"} {
		require.NoError(t, h.Client.Delete(context.Background(), &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}))
	}
	_, _, err = h.workflow(t, "suspend", "shop")
	exits(t, ui.CodeNotPermitted, err, "you may not change applications/status shop in prod, and there is no workflow-suspend Operation here that you may run instead")

	// A project's own template of that name is not KubeVela's.
	require.NoError(t, h.Client.Create(context.Background(), &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "workflow-restart"},
		Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication}}}))
	_, _, err = h.workflow(t, "restart", "shop")
	exits(t, ui.CodeNotPermitted, err, "there is no workflow-restart Operation here")
	require.Empty(t, h.made)
}

func TestAWorkflowIsChangedInARole(t *testing.T) {
	h := workflowHub(t, shop(nil))
	lends(t, h.rolloutHub, "", clusterAdmin)
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool {
		return a.Subresource == "status" || !h.role && a.Verb == "invoke"
	}
	_, _, err := h.workflow(t, "restart", "shop")
	exits(t, ui.CodeNotPermitted, err, "This would work:\n")
	require.Contains(t, err.Error(), "workflow restart shop --namespace prod --as-role vela-system/cluster-admin --reason ...")
	require.Empty(t, h.made)

	_, errOut, err := h.workflow(t, "restart", "shop", "--as-role", "vela-system/cluster-admin", "--reason", "INC-1")
	require.NoError(t, err, errOut)
	require.Len(t, h.made, 1)
	require.Equal(t, 1, strings.Count(errOut, "Using "), errOut)
}

func TestAnApplicationThatMayNotBeReadIsNotSaidToBeMissing(t *testing.T) {
	h := workflowHub(t, shop(nil))
	_, _, err := h.workflow(t, "suspend", "nowhere")
	exits(t, ui.CodeFailed, err, "can't find application or workflowrun nowhere")
	h.fail = func(verb string, o any) error {
		if _, ok := o.(*v1beta1.Application); ok && verb == "get" {
			return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "applications"}, "shop", nil)
		}
		return nil
	}
	for _, args := range []string{"suspend shop", "show shop", "logs shop", "restart shop --type app"} {
		_, _, err = h.workflow(t, strings.Fields(args)...)
		exits(t, ui.CodeNotPermitted, err, "forbidden")
	}
}

func publishedShop() []client.Object {
	return []client.Object{shop(func(a *v1beta1.Application) { oam.SetPublishVersion(a, "three") }),
		shopRevision("shop-v1", "one", true), shopRevision("shop-v2", "", true), shopRevision("shop-v3", "three", false)}
}

func TestARollbackSaysWhatItDeletes(t *testing.T) {
	const says = "This deletes shop-v3, shop-v2, which did not succeed or were not published."
	h := workflowHub(t, publishedShop()...)
	h.mayNot = mayNotWriteStatus
	_, errOut, err := h.workflow(t, "rollback", "shop")
	require.NoError(t, err, errOut)
	require.Contains(t, errOut, "Rolling shop back to shop-v1. "+says)
	require.Equal(t, "workflow-rollback", h.made[0].Spec.Template)

	h = workflowHub(t, publishedShop()...)
	_, screen, err := asPerson(t, h.rolloutHub, newWorkflowCommand, []string{"n"}, "rollback", "shop", "-n", "prod")
	require.ErrorIs(t, err, ui.ErrCancelled)
	require.Contains(t, screen, "Roll shop back to shop-v1?")
	require.Contains(t, screen, says)
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "prod", Name: "shop-v3"}, &v1beta1.ApplicationRevision{}))
}

func TestARollbackToAChosenRevision(t *testing.T) {
	h := workflowHub(t, shop(nil), shopRevision("shop-v1", "", true))
	h.mayNot = mayNotWriteStatus
	out, _, err := h.workflow(t, "rollback", "shop", "--revision", "v1")
	require.NoError(t, err, "an Application without a publish version only has its spec changed")
	require.Contains(t, out, "Rolled shop back to shop-v1.")
	require.Equal(t, "shop-v1", h.shop(t).Spec.Components[0].Name)

	h = workflowHub(t, publishedShop()...)
	h.mayNot = mayNotWriteStatus
	_, errOut, err := h.workflow(t, "rollback", "shop", "--revision", "v1")
	require.NoError(t, err, errOut)
	require.Len(t, h.made, 1)
	require.Equal(t, "workflow-rollback", h.made[0].Spec.Template)
	require.JSONEq(t, `{"revision":"shop-v1"}`, string(h.made[0].Spec.Parameters.Raw))
	require.NotContains(t, errOut, "This deletes")
	require.Empty(t, h.shop(t).Spec.Components, "the person writes nothing themselves")

	h = workflowHub(t, shop(func(a *v1beta1.Application) {
		a.Labels[types.LabelSourceOfTruth], a.Annotations[oam.AnnotationAppName] = types.FromUX, "the-shop"
	}), shopRevision("shop-v1", "", true))
	_, _, err = h.workflow(t, "rollback", "shop", "--revision", "v1")
	exits(t, ui.CodeFailed, err, "/applications/the-shop/revisions")
}

func TestARestartIsScheduled(t *testing.T) {
	h := workflowHub(t, shop(nil))
	h.mayNot = mayNotWriteStatus
	scheduled := func() string { return h.shop(t).Annotations[oam.AnnotationWorkflowRestart] }
	out, _, err := h.workflow(t, "restart", "shop", "--every", "24h")
	require.NoError(t, err)
	require.Equal(t, "The workflow of shop restarts 24h after each run ends.\n", out)
	require.Equal(t, "24h0m0s", scheduled())
	_, _, err = h.workflow(t, "restart", "shop", "--at", "2099-01-02T03:04:05Z")
	require.NoError(t, err)
	require.Equal(t, "2099-01-02T03:04:05Z", scheduled())
	require.Empty(t, h.made)

	lends(t, h.rolloutHub, "")
	_, _, err = h.workflow(t, "restart", "shop", "--cancel")
	exits(t, ui.CodeNotPermitted, err, "you may not change applications/status shop in prod")
	require.NotEmpty(t, scheduled(), "it is not half cancelled")
	h.mayNot = nil
	out, _, err = h.workflow(t, "restart", "shop", "--cancel")
	require.NoError(t, err)
	require.Contains(t, out, "Cancelled")
	require.Empty(t, scheduled())

	for args, says := range map[string]string{
		"--every 1s":                "at least 10s",
		"--at 2001-01-02T03:04:05Z": "is in the past",
		"--at tomorrow":             "is not a time",
		"--every 1h --cancel":       "--every and --cancel can't be used together",
		"--every 1h --step deploy":  "--every and --step can't be used together",
	} {
		_, _, err = h.workflow(t, append([]string{"restart", "shop"}, strings.Fields(args)...)...)
		exits(t, ui.CodeUsage, err, says)
	}
}

func shopData() *corev1.ConfigMap {
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "workflow-shop-context"}, Data: map[string]string{"vars": `url: "https://shop"` + "\n" + `dbPassword: "hunter2"`}}
}

func TestAWorkflowIsShown(t *testing.T) {
	h := workflowHub(t, shop(func(a *v1beta1.Application) { a.Annotations[oam.AnnotationWorkflowRestart] = "24h" }), shopData())
	out, _, err := h.workflow(t, "show", "shop")
	require.NoError(t, err)
	flat := strings.Join(strings.Fields(out), " ")
	for _, says := range []string{"Status suspending", "Revision shop-v3", "Duration 10m", "Restarts Every 24h", "deploy deploy succeeded", "wait suspend suspending",
		"deploy Output url output.url", "wait Input url deploy message"} {
		require.Contains(t, flat, says)
	}
	require.NotContains(t, out, "https://shop")

	out, _, err = h.workflow(t, "show", "shop", "--values", "-o", "json")
	require.NoError(t, err)
	require.NotContains(t, out, "hunter2")
	view := workflowView{}
	require.NoError(t, json.Unmarshal([]byte(out), &view))
	require.JSONEq(t, `"https://shop"`, string(view.Steps[0].Outputs[0].Value))
	require.JSONEq(t, `"(hidden)"`, string(view.Steps[0].Outputs[1].Value))
	require.JSONEq(t, `"https://shop"`, string(view.Steps[1].Inputs[0].Value))

	out, _, err = h.workflow(t, "show", "shop", "--step", "wait", "-o", "json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal([]byte(out), &view))
	require.Len(t, view.Steps, 1)
	_, _, err = h.workflow(t, "show", "shop", "--step", "nothing")
	require.ErrorContains(t, err, "has no step nothing so far")
}

func TestAWorkflowIsWatchedToItsEnd(t *testing.T) {
	was := workflowPollInterval
	workflowPollInterval = 5 * time.Millisecond
	t.Cleanup(func() { workflowPollInterval = was })
	ends := func(phase workflowv1alpha1.WorkflowRunPhase) func(*v1beta1.Application) {
		return func(a *v1beta1.Application) {
			a.Status.Workflow.Phase, a.Status.Workflow.Suspend, a.Status.Workflow.Finished = phase, false, true
		}
	}
	h := workflowHub(t, shop(nil))
	_, _, err := h.workflow(t, "show", "shop", "--watch")
	exits(t, ui.CodeSuspended, err, "vela workflow resume shop -n prod")

	h = workflowHub(t, shop(ends(workflowv1alpha1.WorkflowStateFailed)))
	_, _, err = h.workflow(t, "show", "shop", "--watch")
	exits(t, ui.CodeFailed, err, "did not succeed: failed")

	h = workflowHub(t, shop(func(a *v1beta1.Application) { a.Status.Workflow = nil }))
	go func() {
		time.Sleep(50 * time.Millisecond)
		app := shop(ends(workflowv1alpha1.WorkflowStateSucceeded))
		now := &v1beta1.Application{}
		if h.Client.Get(context.Background(), client.ObjectKeyFromObject(app), now) == nil {
			app.ResourceVersion = now.ResourceVersion
			_ = h.Client.Status().Update(context.Background(), app)
		}
	}()
	out, errOut, err := h.workflow(t, "show", "shop", "--watch", "-o", "json")
	require.NoError(t, err, errOut)
	require.Contains(t, errOut, "shop not started")
	require.Contains(t, out, `"phase": "succeeded"`)
}

func TestAWorkflowRunIsShownAndListed(t *testing.T) {
	run := &workflowv1alpha1.WorkflowRun{ObjectMeta: metav1.ObjectMeta{Name: "nightly", Namespace: "prod"}, Status: workflowv1alpha1.WorkflowRunStatus{
		Phase: workflowv1alpha1.WorkflowStateExecuting, Steps: []workflowv1alpha1.WorkflowStepStatus{aStep("clean", "request", workflowv1alpha1.WorkflowStepPhaseRunning)}}}
	h := workflowHub(t, shop(nil), run)
	out, _, err := h.workflow(t, "show", "nightly")
	require.NoError(t, err)
	require.Contains(t, out, "WorkflowRun")
	require.Contains(t, out, "clean")

	out, _, err = h.workflow(t, "ls", "-o", "json")
	require.NoError(t, err)
	var rows []workflowRow
	require.NoError(t, json.Unmarshal([]byte(out), &rows))
	require.Len(t, rows, 2)
	require.Equal(t, []string{"shop", "Application", "suspending"}, []string{rows[0].Name, rows[0].Type, rows[0].Phase})

	_, _, err = h.workflow(t, "restart", "nightly", "--every", "1h")
	exits(t, ui.CodeUsage, err, "only an Application's workflow")
	_, _, err = h.workflow(t, "rollback", "nightly")
	exits(t, ui.CodeUsage, err, "only an Application can be rolled back")

	h.fail = func(verb string, o any) error {
		if _, ok := o.(*workflowv1alpha1.WorkflowRunList); ok {
			return apierrors.NewForbidden(schema.GroupResource{}, "", nil)
		}
		return nil
	}
	out, errOut, err := h.workflow(t, "list")
	require.NoError(t, err)
	require.Contains(t, out, "shop")
	require.Contains(t, errOut, "You may not list WorkflowRuns here")
}

func TestAPersonPicksAWorkflow(t *testing.T) {
	h := workflowHub(t, shop(nil), &workflowv1alpha1.WorkflowRun{ObjectMeta: metav1.ObjectMeta{Name: "nightly", Namespace: "prod"}, Status: workflowv1alpha1.WorkflowRunStatus{Phase: workflowv1alpha1.WorkflowStateExecuting}})
	_, screen, err := asPerson(t, h.rolloutHub, newWorkflowCommand, []string{"1"}, "resume", "-n", "prod")
	require.NoError(t, err, screen)
	require.False(t, h.shop(t).Status.Workflow.Suspend)
	require.Contains(t, strings.Join(strings.Fields(screen), " "), "workflow resume shop --namespace prod")

	_, _, err = h.workflow(t, "resume")
	exits(t, ui.CodeUsage, err, "please specify the name of application/workflow")
}

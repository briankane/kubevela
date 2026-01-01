/*
 Copyright 2026. The KubeVela Authors.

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
	"bufio"
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// TestOperationCommandsRegisterEnvFlag guards against GetNamespaceFromEnv
// panicking on a nil "env" flag when --namespace is omitted.
func TestOperationCommandsRegisterEnvFlag(t *testing.T) {
	args := velaargs.Args{}
	io := util.IOStreams{}
	for _, cmd := range []*cobra.Command{
		NewOperationListCommand(args, io),
		NewOperationRunCommand(args, io),
		NewOperationStatusCommand(args, io),
		NewOperationRestartCommand(args, io),
		NewOperationResumeCommand(args, io),
		NewOperationSuspendCommand(args, io),
		NewOperationTerminateCommand(args, io),
	} {
		flag := cmd.Flag("env")
		require.NotNil(t, flag, "%s must register --env (via addNamespaceAndEnvArg)", cmd.Name())
		assert.NotPanics(t, func() {
			_ = flag.Value.String()
		})
	}
}

func TestAnOperationsStatusIsToldByCluster(t *testing.T) {
	step := func(name string, phase workflowv1alpha1.WorkflowStepPhase, message string) v2alpha1.OperationWorkflowStepStatus {
		return v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: name, Phase: phase, Message: message}}}
	}
	op := &v2alpha1.Operation{Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning, Workflows: []v2alpha1.OperationWorkflowStatus{
		{Cluster: "eu-west", Phase: "succeeded", Steps: []v2alpha1.OperationWorkflowStepStatus{step("snapshot", "succeeded", "")}},
		{Cluster: "eu-north", Phase: "failed", Steps: []v2alpha1.OperationWorkflowStepStatus{step("snapshot", "succeeded", ""), step("upload", "failed", "AccessDenied"), step("tidy", "running", "")}},
		{Cluster: "us-east"},
	}}}
	shown := func() []string {
		out, cmd := &bytes.Buffer{}, &cobra.Command{}
		cmd.SetOut(out)
		printOperationStatus(cmd, op)
		var lines []string
		for _, l := range strings.Split(out.String(), "\n") {
			lines = append(lines, strings.Join(strings.Fields(l), " "))
		}
		return lines
	}
	require.Subset(t, shown(), []string{"CLUSTER PHASE STEP MESSAGE", "eu-west Succeeded", "eu-north Failed upload AccessDenied", "us-east Pending"})
	op.Status.Workflows = op.Status.Workflows[1:2]
	require.Subset(t, shown(), []string{"STEP PHASE MESSAGE", "snapshot succeeded", "upload failed AccessDenied"})
}

func TestGetOperationByName(t *testing.T) {
	scheme := newOperationTestScheme(t)
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "exists", Namespace: "default"}}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(op).Build()

	got, err := getOperationByName(context.Background(), cli, "default", "exists")
	require.NoError(t, err)
	assert.Equal(t, "exists", got.Name)

	_, err = getOperationByName(context.Background(), cli, "default", "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `operation "missing" not found in namespace "default"`)
}

// TestPollOperationUntilTerminalAlreadyDone guards the bounded, no-hang
// happy path: when the Operation is already terminal on the first Get,
// pollOperationUntilTerminal must return immediately rather than sleeping.
// TestPollOperationUntilSuspendedAlreadyDone mirrors the above for suspend:
// bounded happy paths only -- exercising the "does it actually wait for
// Suspended rather than any change" property needs a controller actually
// driving state over time, which belongs in the e2e suite, not a
// fake-client unit test that would otherwise hang forever waiting for
// a transition nothing will ever make.
func TestPollOperationUntilSuspendedAlreadyDone(t *testing.T) {
	scheme := newOperationTestScheme(t)
	cmd := &cobra.Command{}
	initCommand(cmd)

	t.Run("already suspended", func(t *testing.T) {
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{Name: "already-suspended", Namespace: "default"},
			Status:     v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended},
		}
		cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(op).Build()
		require.NoError(t, pollOperationUntilSuspended(context.Background(), cmd, cli, op))
	})

	t.Run("finished before ever suspending", func(t *testing.T) {
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{Name: "raced-to-terminal", Namespace: "default"},
			Status:     v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded},
		}
		cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(op).Build()
		require.NoError(t, pollOperationUntilSuspended(context.Background(), cmd, cli, op))
	})
}

func TestRestartingOnlyTakesAStep(t *testing.T) {
	cmd := NewOperationRestartCommand(velaargs.Args{}, util.IOStreams{})
	cmd.SetArgs([]string{"run", "--only", "-n", "team"})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	require.EqualError(t, cmd.Execute(), "--only needs --step, the one step to run again")
}

func newOperationTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.SchemeBuilder.AddToScheme(scheme))
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	return scheme
}

func TestAskOperationReportsARefusal(t *testing.T) {
	ctx, at := context.Background(), metav1.Now().Rfc3339Copy()
	asked := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, By: "ann", Time: &at}
	ask := func(answer v2alpha1.OperationAttempt) error {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "run", Namespace: "default"}}
		cli := fake.NewClientBuilder().WithScheme(newOperationTestScheme(t)).WithObjects(op).WithStatusSubresource(op).
			WithInterceptorFuncs(interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, _ string, obj client.Object, _ client.Patch, _ ...client.SubResourcePatchOption) error {
				// KubeVela has answered by the time the reply arrives.
				answered := obj.DeepCopyObject().(*v2alpha1.Operation)
				answered.Status.Attempts = []v2alpha1.OperationAttempt{answer}
				if err := c.Status().Update(ctx, answered); err != nil {
					return err
				}
				obj.(*v2alpha1.Operation).Status.Request = asked
				return nil
			}}).Build()
		require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(op), op))
		return askOperation(ctx, cli, op, *asked)
	}
	require.NoError(t, ask(v2alpha1.OperationAttempt{Action: asked.Action, By: "ann", StartTime: &at}))
	require.ErrorContains(t, ask(v2alpha1.OperationAttempt{Action: asked.Action, By: "ann", StartTime: &at, Refused: "it is Running"}), "it is Running")
	require.ErrorContains(t, ask(v2alpha1.OperationAttempt{Action: v2alpha1.OperationActionTerminate, By: "bob", StartTime: &at}), "another request took its place")
}

func TestAForcedRestartIsConfirmedWithKubeVelasReason(t *testing.T) {
	ctx := context.Background()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "run", Namespace: "default"}}
	for name, tc := range map[string]struct {
		unforced, forced error
		answer           string
		yes, sure, asked bool
	}{
		"a no stops it":           {unforced: errors.New("this runs promote again"), answer: "n\n", asked: true},
		"a yes goes on":           {unforced: errors.New("this runs promote again"), answer: "y\n", asked: true, sure: true},
		"--yes answers":           {unforced: errors.New("this runs promote again"), yes: true, asked: true, sure: true},
		"nothing to confirm":      {sure: true},
		"force would not help it": {forced: errors.New("it is Running")},
	} {
		t.Run(name, func(t *testing.T) {
			cli := fake.NewClientBuilder().WithScheme(newOperationTestScheme(t)).WithObjects(op.DeepCopy()).WithStatusSubresource(op).
				WithInterceptorFuncs(interceptor.Funcs{SubResourcePatch: func(_ context.Context, _ client.Client, _ string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
					o := &client.SubResourcePatchOptions{}
					o.ApplyOptions(opts)
					require.Equal(t, []string{metav1.DryRunAll}, o.DryRun, "confirming asks for nothing")
					raw, err := patch.Data(obj)
					require.NoError(t, err)
					require.Contains(t, string(raw), `"cluster":"eu-west"`)
					if strings.Contains(string(raw), `"force":true`) {
						return tc.forced
					}
					return tc.unforced
				}}).Build()
			out := &bytes.Buffer{}
			sure, err := confirmForcedRestart(ctx, cli, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: "eu-west"}, &UserInput{Writer: out, Reader: bufio.NewReader(strings.NewReader(tc.answer))}, tc.yes)
			require.Equal(t, tc.forced, err)
			require.Equal(t, tc.sure, sure)
			require.Equal(t, tc.asked, strings.Contains(out.String(), "promote"))
		})
	}
}

func TestAForcedRestartIsConfirmedWithoutATrialRunWhereTheHubSays(t *testing.T) {
	ctx := context.Background()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "run", Namespace: "default"}}
	for name, tc := range map[string]struct {
		said        map[string]interface{}
		answer      string
		sure, asked bool
		refused     string
	}{
		"a no stops it":           {said: map[string]interface{}{"allowed": true, "needsForce": true, "reason": "this runs promote again"}, answer: "n\n", asked: true},
		"a yes goes on":           {said: map[string]interface{}{"allowed": true, "needsForce": true, "reason": "this runs promote again"}, answer: "y\n", asked: true, sure: true},
		"nothing to confirm":      {said: map[string]interface{}{"allowed": true}, sure: true},
		"force would not help it": {said: map[string]interface{}{"allowed": false, "reason": "it is Running"}, refused: "it is Running"},
	} {
		t.Run(name, func(t *testing.T) {
			cli := fake.NewClientBuilder().WithScheme(newOperationTestScheme(t)).WithObjects(op.DeepCopy()).WithInterceptorFuncs(interceptor.Funcs{
				Create: func(_ context.Context, _ client.WithWatch, obj client.Object, _ ...client.CreateOption) error {
					tc.said["action"] = "restart"
					obj.(*unstructured.Unstructured).Object["status"] = map[string]interface{}{"actions": []interface{}{tc.said}}
					return nil
				},
				SubResourcePatch: func(context.Context, client.Client, string, client.Object, client.Patch, ...client.SubResourcePatchOption) error {
					t.Fatal("the hub has said, so there is nothing to try")
					return nil
				}}).Build()
			out := &bytes.Buffer{}
			sure, err := confirmForcedRestart(ctx, cli, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart}, &UserInput{Writer: out, Reader: bufio.NewReader(strings.NewReader(tc.answer))}, false)
			if tc.refused != "" {
				require.EqualError(t, err, tc.refused)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.sure, sure)
			require.Equal(t, tc.asked, strings.Contains(out.String(), "promote"))
		})
	}
}

func TestAnOperationsStatusNamesWhoWasInARole(t *testing.T) {
	const role = "system:serviceaccount:vela-system:vela-role-clusters-full"
	op := &v2alpha1.Operation{Spec: v2alpha1.OperationSpec{Invoker: &v2alpha1.OperationInvoker{User: role, Person: "sam"}}}
	op.Status.Attempts = []v2alpha1.OperationAttempt{{Action: v2alpha1.OperationActionRestart, By: role, Person: "kit"}, {Action: v2alpha1.OperationActionSuspend, By: role}, {Action: v2alpha1.OperationActionResume, By: "ann"}}
	out, cmd := &bytes.Buffer{}, &cobra.Command{}
	cmd.SetOut(out)
	printOperationStatus(cmd, op)
	require.Contains(t, out.String(), "Started by: sam in role clusters-full\n")
	require.Regexp(t, `restart\s+kit in role clusters-full\s`, out.String())
	require.Regexp(t, `suspend\s+role clusters-full\s`, out.String())
	require.Regexp(t, `resume\s+ann\s`, out.String())
}

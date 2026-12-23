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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clusterv1 "open-cluster-management.io/api/cluster/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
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

func TestWhichClustersToRunIn(t *testing.T) {
	ctx, scheme := context.Background(), newOperationTestScheme(t)
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, clusterv1.Install(scheme))
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "myapp"}}
	tracked := appkeeper.NewAppResourceTracker(app)
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
	require.NoError(t, err)
	rt.SetLabels(tracked.TrackerLabels())
	for _, c := range []string{"eu-west", "us-east"} {
		mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: "db"}}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", "default", "db", c
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	objs := []client.Object{app, rt}
	for name, region := range map[string]string{"eu-west": "eu", "eu-north": "eu", "us-east": "us", "ap-south": "ap"} {
		objs = append(objs, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Labels: map[string]string{
			clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "region": region}}})
	}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()
	db := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "myapp", Name: "db"}
	for _, tc := range []struct {
		given             string
		target            *v2alpha1.OperationTarget
		clusters, skipped []string
		err               string
	}{
		{given: "", target: db},
		{given: "us-east, nowhere,us-east", target: db, clusters: []string{"us-east", "nowhere"}},
		{given: "region=eu", target: db, clusters: []string{"eu-west"}, skipped: []string{"eu-north"}},
		{given: "region!=eu", target: db, clusters: []string{"us-east"}, skipped: []string{"ap-south", "local"}},
		{given: "region=eu", clusters: []string{"eu-north", "eu-west"}},
		{given: "region=ap", target: db, err: "Component db is in none of the clusters --clusters region=ap matches (ap-south)"},
		{given: "region=sa", target: db, err: "no cluster matches --clusters region=sa"},
		{given: "a,,b", err: "names split by commas"},
		{given: "=", err: "--clusters"},
	} {
		clusters, skipped, err := resolveOperationClusters(ctx, cli, "default", tc.given, tc.target)
		if tc.err != "" {
			require.ErrorContains(t, err, tc.err)
			continue
		}
		require.NoError(t, err, tc.given)
		require.Equal(t, tc.clusters, clusters, tc.given)
		require.Equal(t, tc.skipped, skipped, tc.given)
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
func TestPollOperationUntilTerminalAlreadyDone(t *testing.T) {
	scheme := newOperationTestScheme(t)
	cmd := &cobra.Command{}
	initCommand(cmd)

	t.Run("succeeded", func(t *testing.T) {
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{Name: "done-ok", Namespace: "default"},
			Status:     v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded},
		}
		cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(op).Build()
		err := pollOperationUntilTerminal(context.Background(), cmd, cli, op)
		require.NoError(t, err)
	})

	t.Run("failed", func(t *testing.T) {
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{Name: "done-failed", Namespace: "default"},
			Status:     v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Message: "boom"},
		}
		cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(op).Build()
		err := pollOperationUntilTerminal(context.Background(), cmd, cli, op)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "boom")
	})
}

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

func TestValidateOperationRestartOnlyFlag(t *testing.T) {
	assert.NoError(t, validateOperationRestartOnlyFlag("", false), "no flags at all: fine")
	assert.NoError(t, validateOperationRestartOnlyFlag("step1", false), "--step without --only: fine")

	err := validateOperationRestartOnlyFlag("", true)
	assert.ErrorContains(t, err, "--only requires --step")

	// --only is rejected outright, not silently downgraded to a full
	// cascading restart -- see validateOperationRestartOnlyFlag's own doc.
	err = validateOperationRestartOnlyFlag("step1", true)
	assert.ErrorContains(t, err, "not implemented")
	assert.ErrorContains(t, err, "step1")
}

func TestValidateOperationTargetFlags(t *testing.T) {
	newCmd := func() *cobra.Command {
		cmd := &cobra.Command{Use: "run"}
		cmd.Flags().StringP(FlagComponent, "c", "", "")
		cmd.Flags().String(FlagApplication, "", "")
		return cmd
	}

	cmd := newCmd()
	assert.NoError(t, validateOperationTargetFlags(cmd, "", ""), "neither flag given: fine, None scope")

	cmd = newCmd()
	require.NoError(t, cmd.Flags().Set(FlagComponent, "myapp/mycomp"))
	assert.NoError(t, validateOperationTargetFlags(cmd, "myapp/mycomp", ""))

	cmd = newCmd()
	require.NoError(t, cmd.Flags().Set(FlagComponent, ""))
	assert.ErrorContains(t, validateOperationTargetFlags(cmd, "", ""), "--component must not be empty")

	cmd = newCmd()
	require.NoError(t, cmd.Flags().Set(FlagApplication, ""))
	assert.ErrorContains(t, validateOperationTargetFlags(cmd, "", ""), "--application must not be empty")
}

func TestSplitComponentRef(t *testing.T) {
	app, name, err := splitComponentRef("myapp/mycomp")
	require.NoError(t, err)
	assert.Equal(t, "myapp", app)
	assert.Equal(t, "mycomp", name)

	for _, bad := range []string{"", "myapp", "/mycomp", "myapp/"} {
		_, _, err := splitComponentRef(bad)
		assert.Error(t, err, "expected error for %q", bad)
	}
}

func TestParseOperationParams(t *testing.T) {
	params, err := parseOperationParams(nil)
	require.NoError(t, err)
	assert.Nil(t, params)

	params, err = parseOperationParams([]string{"force=true", "replicas=3"})
	require.NoError(t, err)
	assert.Equal(t, "true", params["force"])
	assert.Equal(t, "3", params["replicas"])

	_, err = parseOperationParams([]string{"noequalsign"})
	assert.Error(t, err)
}

func newOperationTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.SchemeBuilder.AddToScheme(scheme))
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	return scheme
}

func TestResolveComponentType(t *testing.T) {
	scheme := newOperationTestScheme(t)
	app := &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: "myapp", Namespace: "default"},
		Spec: v1beta1.ApplicationSpec{
			Components: []common.ApplicationComponent{
				{Name: "mycomp", Type: "webservice"},
			},
		},
	}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(app).Build()

	typ, err := resolveComponentType(context.Background(), cli, "default", "myapp", "mycomp")
	require.NoError(t, err)
	assert.Equal(t, "webservice", typ)

	_, err = resolveComponentType(context.Background(), cli, "default", "myapp", "missing")
	assert.Error(t, err)
}

func TestListAllowedOperationTemplates(t *testing.T) {
	scheme := newOperationTestScheme(t)
	restart := &v2alpha1.OperationTemplate{
		ObjectMeta: metav1.ObjectMeta{Name: "restart", Namespace: "default"},
		Spec: v2alpha1.OperationTemplateSpec{
			Description: "restart the component",
			Attach:      v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent},
		},
	}
	scaleWebOnly := &v2alpha1.OperationTemplate{
		ObjectMeta: metav1.ObjectMeta{Name: "scale", Namespace: systemDefinitionNamespace},
		Spec: v2alpha1.OperationTemplateSpec{
			Attach: v2alpha1.OperationAttach{
				Scope:                 v2alpha1.OperationAttachScopeComponent,
				AllowedComponentTypes: []string{"webservice"},
			},
		},
	}
	dup := &v2alpha1.OperationTemplate{
		// Same name as "restart", in vela-system: own-namespace copy wins.
		ObjectMeta: metav1.ObjectMeta{Name: "restart", Namespace: systemDefinitionNamespace},
		Spec: v2alpha1.OperationTemplateSpec{
			Description: "should be shadowed",
			Attach:      v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent},
		},
	}
	migration := &v2alpha1.OperationTemplate{
		ObjectMeta: metav1.ObjectMeta{Name: "store-v1-to-v2", Namespace: systemDefinitionNamespace},
		Spec:       v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, Migration: &v2alpha1.OperationMigration{}}},
	}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(restart, scaleWebOnly, dup, migration).Build()

	templates, err := listAllowedOperationTemplates(context.Background(), cli, "default", operationListModeComponent, "webservice", nil)
	require.NoError(t, err)
	byName := map[string]v2alpha1.OperationTemplate{}
	for _, tmpl := range templates {
		byName[tmpl.Name] = tmpl
	}
	require.Contains(t, byName, "restart")
	require.Contains(t, byName, "scale")
	assert.Equal(t, "restart the component", byName["restart"].Spec.Description)
	assert.NotContains(t, byName, "store-v1-to-v2", "only KubeVela runs a migration")

	templates, err = listAllowedOperationTemplates(context.Background(), cli, "default", operationListModeComponent, "worker", nil)
	require.NoError(t, err)
	byName = map[string]v2alpha1.OperationTemplate{}
	for _, tmpl := range templates {
		byName[tmpl.Name] = tmpl
	}
	assert.Contains(t, byName, "restart")
	assert.NotContains(t, byName, "scale", "scale is restricted to webservice")
}

func TestListAllowedOperationTemplatesApplicationAndNoneScope(t *testing.T) {
	scheme := newOperationTestScheme(t)
	appTmpl := &v2alpha1.OperationTemplate{
		ObjectMeta: metav1.ObjectMeta{Name: "patch-app", Namespace: "default"},
		Spec:       v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication}},
	}
	noneTmpl := &v2alpha1.OperationTemplate{
		ObjectMeta: metav1.ObjectMeta{Name: "notify", Namespace: "default"},
		Spec:       v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone}},
	}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(appTmpl, noneTmpl).Build()

	templates, err := listAllowedOperationTemplates(context.Background(), cli, "default", operationListModeApplication, "", &v1beta1.Application{})
	require.NoError(t, err)
	require.Len(t, templates, 1)
	assert.Equal(t, "patch-app", templates[0].Name)

	templates, err = listAllowedOperationTemplates(context.Background(), cli, "default", operationListModeNone, "", nil)
	require.NoError(t, err)
	require.Len(t, templates, 1)
	assert.Equal(t, "notify", templates[0].Name)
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

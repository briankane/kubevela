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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func ranStep(name, typ, phase, message string, subs ...workflowv1alpha1.StepStatus) v2alpha1.OperationWorkflowStepStatus {
	return v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: ranSub(name, typ, phase, message), SubStepsStatus: subs}}
}

func ranSub(name, typ, phase, message string) workflowv1alpha1.StepStatus {
	s := workflowv1alpha1.StepStatus{ID: "id-" + name, Name: name, Type: typ, Phase: workflowv1alpha1.WorkflowStepPhase(phase), Message: message}
	if phase == "failed" {
		s.Reason = "FailedAfterRetries"
	}
	return s
}

func wrote(steps ...oamv1alpha1.WorkflowStep) *v2alpha1.OperationTemplateSnapshot {
	t := &v2alpha1.OperationTemplateSnapshot{}
	t.Spec.Workflow.Steps = steps
	return t
}

func writtenStep(name string, loops bool, subs ...string) oamv1alpha1.WorkflowStep {
	s := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name}}
	if loops {
		s.ForEach = &oamv1alpha1.ForEach{}
	}
	for _, sub := range subs {
		s.SubSteps = append(s.SubSteps, oamv1alpha1.WorkflowStepBase{Name: sub})
	}
	return s
}

// opOver runs `vela op` with args over objs, all in payments.
func opOver(t *testing.T, objs []client.Object, args ...string) (string, error) {
	t.Helper()
	for _, o := range objs {
		o.SetNamespace("payments")
	}
	return opWith(fake.NewClientBuilder().WithScheme(velaargs.Scheme).WithObjects(objs...).Build(), args...)
}

func opWith(cli client.Client, args ...string) (string, error) {
	c, out := velaargs.Args{}, &bytes.Buffer{}
	c.SetClient(cli)
	cmd := NewOperationCommand(c, "", util.IOStreams{Out: out, ErrOut: out})
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetOut(out)
	cmd.SetErr(out)
	cmd.SetArgs(append(args, "-n", "payments"))
	err := cmd.Execute()
	return out.String(), err
}

func composed() *v2alpha1.Operation {
	at := func(cluster, phase, buckets, assets string) v2alpha1.OperationWorkflowStatus {
		ws := v2alpha1.OperationWorkflowStatus{Cluster: cluster, Phase: workflowv1alpha1.WorkflowRunPhase(phase), Steps: []v2alpha1.OperationWorkflowStepStatus{
			ranStep("notify-start", "notification", "succeeded", ""),
			ranStep("back-up-databases", "dispatch-operations", "succeeded", "1 of 1 Operations succeeded"),
			ranStep("back-up-buckets", "dispatch-operations", buckets, "what became of it"),
		}, Children: []v2alpha1.OperationChild{
			{Name: "nightly-back-up-databases-db-" + cluster, Step: "back-up-databases", Template: "pg-backup", Component: "db", Cluster: cluster, Phase: "Succeeded"},
			{Name: "nightly-back-up-buckets-assets-" + cluster, Step: "back-up-buckets", Template: "s3-backup", Component: "assets", Cluster: cluster, Phase: v2alpha1.OperationPhase(assets)},
		}}
		if assets == "Failed" {
			ws.Children[1].Message = "AccessDenied: archive bucket policy"
		}
		return ws
	}
	return &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "nightly"},
		Spec: v2alpha1.OperationSpec{Clusters: []string{"eu-west-1", "eu-central-1"}, Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "payments"}},
		Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: wrote(writtenStep("notify-start", false), writtenStep("back-up-databases", false), writtenStep("back-up-buckets", false), writtenStep("tell", false)),
			Workflows: []v2alpha1.OperationWorkflowStatus{at("eu-west-1", "succeeded", "succeeded", "Succeeded"), at("eu-central-1", "failed", "failed", "Failed")}}}
}

func TestATreeIsTheClustersTheirStepsAndWhatThoseStarted(t *testing.T) {
	out, err := opOver(t, []client.Object{composed()}, "status", "nightly", "--tree")
	require.NoError(t, err)
	require.Equal(t, `nightly                         Application/payments       Failed
├─ eu-west-1                                               Succeeded
│  ├─ notify-start              notification               succeeded
│  ├─ back-up-databases         dispatch-operations   1/1  succeeded
│  │  └─ …-db-eu-west-1         Component/db               Succeeded
│  └─ back-up-buckets           dispatch-operations   1/1  succeeded
│     └─ …-assets-eu-west-1     Component/assets           Succeeded
└─ eu-central-1                                            Failed
   ├─ notify-start              notification               succeeded
   ├─ back-up-databases         dispatch-operations   1/1  succeeded
   │  └─ …-db-eu-central-1      Component/db               Succeeded
   └─ back-up-buckets           dispatch-operations   0/1  failed
      └─ …-assets-eu-central-1  Component/assets           Failed
         AccessDenied: archive bucket policy
`, out)

	out, err = opOver(t, []client.Object{composed()}, "status", "nightly", "-t", "--cluster", "eu-central-1")
	require.NoError(t, err)
	require.NotContains(t, out, "eu-west-1")
	require.Contains(t, out, "└─ eu-central-1")
}

func TestATreeGoesOnIntoAChildThatStartedOthers(t *testing.T) {
	parent := composed()
	child := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "nightly-back-up-databases-db-eu-west-1"}, Status: v2alpha1.OperationStatus{Workflows: []v2alpha1.OperationWorkflowStatus{{
		Cluster: "eu-west-1", Steps: []v2alpha1.OperationWorkflowStepStatus{ranStep("copy", "dispatch-operations", "succeeded", "")},
		Children: []v2alpha1.OperationChild{{Name: "cut-3f2a", Step: "copy", Component: "archive", Cluster: "eu-west-1"}}}}}}
	leaf := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "nightly-back-up-buckets-assets-eu-west-1"}, Status: v2alpha1.OperationStatus{Workflows: []v2alpha1.OperationWorkflowStatus{{
		Cluster: "eu-west-1", Steps: []v2alpha1.OperationWorkflowStepStatus{ranStep("upload", "job", "succeeded", "")}}}}}
	out, err := opOver(t, []client.Object{parent, child, leaf}, "status", "nightly", "--tree", "--cluster", "eu-west-1")
	require.NoError(t, err)
	require.Regexp(t, `(?m)^   │  └─ …-db-eu-west-1 +Component/db +Succeeded
   │     └─ copy +dispatch-operations +0/1 +succeeded
   │        └─ cut-3f2a +Component/archive +Pending$`, out)
	require.NotContains(t, out, "upload", "a child that started nothing is a leaf")

	refused := interceptor.NewClient(fake.NewClientBuilder().WithScheme(velaargs.Scheme).WithObjects(parent).Build(), interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if key.Name != "nightly" {
				return fmt.Errorf("the hub is away")
			}
			return c.Get(ctx, key, obj, opts...)
		}})
	_, err = opWith(refused, "status", "nightly", "--tree")
	require.ErrorContains(t, err, "the hub is away")
}

func TestAStepSaysWhatItsChildrenDoNot(t *testing.T) {
	const why = "what became of it"
	for name, tc := range map[string]struct {
		child v2alpha1.OperationChild
		says  bool
	}{
		"it succeeded":              {child: v2alpha1.OperationChild{Phase: "Succeeded"}},
		"it failed, and says why":   {child: v2alpha1.OperationChild{Phase: "Failed", Message: "no space"}},
		"it failed, and does not":   {child: v2alpha1.OperationChild{Phase: "Failed"}, says: true},
		"it is still being started": {child: v2alpha1.OperationChild{Phase: "Pending", Message: "held"}, says: true},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.says, untold(why, []v2alpha1.OperationChild{tc.child}) == why)
		})
	}
	require.Equal(t, why, untold(why, nil))
}

func looping(phase string) *v2alpha1.Operation {
	return &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "nightly"}, Spec: v2alpha1.OperationSpec{Clusters: []string{"local"}},
		Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: wrote(writtenStep("save", true), writtenStep("both", false, "one", "two"), writtenStep("tell", false)),
			Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Phase: "failed", ContextBackend: &corev1.ObjectReference{Name: "kept"},
				Steps: []v2alpha1.OperationWorkflowStepStatus{
					ranStep("save", "dispatch-operations", phase, "", ranSub("save-0", "", "succeeded", ""), ranSub("save-1", "", "failed", "no space"), ranSub("save-2", "", "skipped", "")),
					ranStep("both", "step-group", "succeeded", "", ranSub("one", "job", "succeeded", ""), ranSub("two", "job", "succeeded", "")),
				},
				Children: []v2alpha1.OperationChild{{Name: "saves-db", Step: "save-1", Component: "db", Cluster: "local", Phase: "Failed"}},
			}}}}
}

func TestALoopShowsThePassesToLookAt(t *testing.T) {
	out, err := opOver(t, []client.Object{looping("failed")}, "status", "nightly")
	require.NoError(t, err)
	require.Contains(t, rows(out), "save|failed|1/3 succeeded")
	require.Contains(t, rows(out), "save-1|failed|no space")
	require.Contains(t, rows(out), "two|succeeded", "a group shows all it holds")
	require.NotContains(t, out, "save-0")
	require.NotContains(t, out, "save-2")

	out, err = opOver(t, []client.Object{looping("running")}, "status", "nightly")
	require.NoError(t, err)
	require.Contains(t, rows(out), "save|running|1 succeeded", "how many there will be is not known yet")

	out, err = opOver(t, []client.Object{looping("failed")}, "status", "nightly", "--tree")
	require.NoError(t, err)
	require.Regexp(t, `(?m)├─ save +dispatch-operations +1/3 +failed
   │  └─ save-1 +0/1 +failed
   │     │  no space
   │     └─ saves-db +Component/db +Failed
   └─ both`, out)
	require.NotContains(t, out, "save-0")
}

func TestOneStepIsToldInFull(t *testing.T) {
	op := looping("failed")
	op.Status.Workflows[0].Steps[0].Attempts = []v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: "failed", Message: "it timed out"}}
	for name, tc := range map[string]struct {
		step      string
		says, not []string
		err       string
	}{
		"a loop":          {step: "save", says: []string{"Cluster: local", "Type: dispatch-operations", "Phase: failed", "save-0|succeeded", "save-2|skipped", "saves-db|db|local|Failed", "1|failed|it timed out"}, not: []string{"both"}},
		"one pass of it":  {step: "save-1", says: []string{"Phase: failed", "Message: no space", "saves-db|db|local|Failed"}, not: []string{"save-0", "timed out"}},
		"one in a group":  {step: "two", says: []string{"Type: job", "Phase: succeeded"}, not: []string{"saves-db"}},
		"one not reached": {step: "tell", says: []string{"Step: tell", "Phase: not started"}},
		"one not there":   {step: "tel", err: `operation "nightly" has no step tel, only save, both, one, two, tell`},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := opOver(t, []client.Object{op.DeepCopy()}, "status", "nightly", "--step", tc.step)
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.Subset(t, rows(out), tc.says)
			for _, not := range tc.not {
				require.NotContains(t, out, not)
			}
		})
	}

	out, err := opOver(t, []client.Object{composed()}, "status", "nightly", "--step", "back-up-buckets")
	require.NoError(t, err)
	require.Subset(t, rows(out), []string{"Cluster: eu-west-1", "Cluster: eu-central-1"})
	out, err = opOver(t, []client.Object{composed()}, "status", "nightly", "--step", "back-up-buckets", "--cluster", "eu-west-1")
	require.NoError(t, err)
	require.NotContains(t, out, "eu-central-1")
	_, err = opOver(t, []client.Object{composed()}, "status", "nightly", "--step", "tell", "--tree")
	require.ErrorContains(t, err, "[step tree] were all set")
	_, err = opOver(t, []client.Object{composed()}, "status", "nightly", "--step", "tell", "--cluster", "mars")
	require.EqualError(t, err, `operation "nightly" does not run in cluster mars, only in eu-west-1, eu-central-1`)
}

func TestClustersCountTheirChildren(t *testing.T) {
	op := composed()
	op.Status.Workflows = append(op.Status.Workflows, v2alpha1.OperationWorkflowStatus{Cluster: "us-east-1", Message: "queued"})
	out, err := opOver(t, []client.Object{op}, "status", "nightly")
	require.NoError(t, err)
	require.Subset(t, rows(out), []string{"CLUSTER|PHASE|STEP|CHILDREN|MESSAGE", "eu-west-1|Succeeded|2/2 succeeded", "eu-central-1|Failed|back-up-buckets|1/2 succeeded|what became of it", "us-east-1|Pending|queued"})
}

func TestLogsAreOfTheStepAskedFor(t *testing.T) {
	served := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "logs at "+r.URL.Path) }))
	t.Cleanup(served.Close)
	kept := func(steps ...string) *corev1.ConfigMap {
		logs := map[string]wfTypes.LogConfig{}
		for _, s := range steps {
			logs[s] = wfTypes.LogConfig{Source: &wfTypes.LogSource{URL: served.URL + "/" + s}}
		}
		raw, err := json.Marshal(logs)
		require.NoError(t, err)
		return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "kept"}, Data: map[string]string{wfTypes.ContextKeyLogConfig: string(raw)}}
	}
	for name, tc := range map[string]struct {
		logs      []string
		args      []string
		says, err string
	}{
		"the only one with any":             {logs: []string{"both"}, says: "logs at /both"},
		"several":                           {logs: []string{"save-0", "two"}, err: "several steps have logs, save-0, two: say which with --step"},
		"one of them":                       {logs: []string{"save-0", "two"}, args: []string{"-s", "two"}, says: "logs at /two"},
		"a group's only one":                {logs: []string{"save-0", "two"}, args: []string{"-s", "both"}, says: "logs at /two"},
		"a group's several":                 {logs: []string{"one", "two", "save-0"}, args: []string{"-s", "both"}, err: "several steps have logs, one, two: say which with --step"},
		"a group's own, over what it holds": {logs: []string{"both", "two"}, args: []string{"-s", "both"}, says: "logs at /both"},
		"none":                              {err: `no step of operation "nightly" has logs`},
		"one without":                       {logs: []string{"two"}, args: []string{"-s", "one"}, err: "step one has no logs: its definition does not say where they are"},
		"one that started an Operation":     {logs: []string{"two"}, args: []string{"-s", "save-1"}, err: "step save-1 has no logs of its own, but the Operations it started may: saves-db"},
		"or whose passes did":               {logs: []string{"two"}, args: []string{"-s", "save"}, err: "step save has no logs of its own, but the Operations it started may: saves-db"},
		"one not reached":                   {logs: []string{"two"}, args: []string{"-s", "tell"}, err: `step tell of operation "nightly" has not started, or there is none`},
		"a cluster it does not run in":      {logs: []string{"two"}, args: []string{"--cluster", "mars"}, err: `operation "nightly" does not run in cluster mars, only in local`},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := opOver(t, []client.Object{looping("failed"), kept(tc.logs...)}, append([]string{"logs", "nightly"}, tc.args...)...)
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.says, out)
		})
	}

	_, err := opOver(t, []client.Object{composed()}, "logs", "nightly")
	require.EqualError(t, err, `operation "nightly" runs in eu-west-1, eu-central-1: say which with --cluster`)
	_, err = opOver(t, []client.Object{composed()}, "logs", "nightly", "--cluster", "eu-west-1")
	require.EqualError(t, err, `operation "nightly" has not started`)
	id, _, err := operationStepLogs(context.Background(), fake.NewClientBuilder().WithScheme(velaargs.Scheme).WithObjects(func() client.Object { k := kept("two"); k.Namespace = "payments"; return k }()).Build(),
		func() *v2alpha1.Operation { op := looping("failed"); op.Namespace = "payments"; return op }(), "", "")
	require.NoError(t, err)
	require.Equal(t, "id-two", id)
}

func TestLogsAreFollowedUntilTheirStepIsOver(t *testing.T) {
	running := func(change func(*v2alpha1.Operation)) *v2alpha1.Operation {
		op := looping("running")
		op.Namespace, op.Status.Phase = "payments", v2alpha1.OperationPhaseRunning
		op.Status.Workflows[0].Steps[1].SubStepsStatus[1].Phase = workflowv1alpha1.WorkflowStepPhaseRunning
		change(op)
		return op
	}
	two := func(op *v2alpha1.Operation) *workflowv1alpha1.StepStatus {
		return &op.Status.Workflows[0].Steps[1].SubStepsStatus[1]
	}
	for name, tc := range map[string]struct {
		op   *v2alpha1.Operation
		over bool
	}{
		"it runs":                         {op: running(func(*v2alpha1.Operation) {})},
		"it is to be tried again":         {op: running(func(op *v2alpha1.Operation) { two(op).Phase, two(op).Reason = "failed", wfTypes.StatusReasonExecute })},
		"it succeeded, and others run on": {op: running(func(op *v2alpha1.Operation) { two(op).Phase = "succeeded" }), over: true},
		"it ran again since":              {op: running(func(op *v2alpha1.Operation) { two(op).ID = "another" }), over: true},
		"the Operation was cancelled":     {op: running(func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseCancelled }), over: true},
		"the Operation was deleted":       {over: true},
	} {
		t.Run(name, func(t *testing.T) {
			b := fake.NewClientBuilder().WithScheme(velaargs.Scheme)
			if tc.op != nil {
				b = b.WithObjects(tc.op)
			}
			got := stepOver(context.Background(), b.Build(), client.ObjectKey{Namespace: "payments", Name: "nightly"}, "id-two")
			require.Equal(t, tc.over, got)
		})
	}
	away := interceptor.NewClient(fake.NewClientBuilder().WithScheme(velaargs.Scheme).Build(), interceptor.Funcs{
		Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return fmt.Errorf("try again")
		}})
	require.False(t, stepOver(context.Background(), away, client.ObjectKey{Namespace: "payments", Name: "nightly"}, "id-two"), "an error says nothing of the step")
}

func TestLogsAreReadInTheClusterTheirPodIsIn(t *testing.T) {
	in := map[string][]string{"": {"hub-pod"}, "eu": {"eu-pod"}, "us": nil}
	c := interceptor.NewClient(fake.NewClientBuilder().WithScheme(velaargs.Scheme).Build(), interceptor.Funcs{
		List: func(ctx context.Context, _ client.WithWatch, list client.ObjectList, _ ...client.ListOption) error {
			cluster, _ := pkgmulticluster.ClusterFrom(ctx)
			if cluster == "away" {
				return fmt.Errorf("it is away")
			}
			for _, name := range in[cluster] {
				pods := list.(*corev1.PodList)
				pods.Items = append(pods.Items, corev1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: "payments", Name: name}})
			}
			return nil
		}})
	from := func(clusters ...string) (out []wfTypes.Resource) {
		for _, cluster := range clusters {
			out = append(out, wfTypes.Resource{Cluster: cluster, LabelSelector: map[string]string{"job": "copy"}})
		}
		return out
	}
	for name, tc := range map[string]struct {
		clusters  []string
		want, err string
	}{
		"the hub":                 {clusters: []string{""}, want: "hub-pod in "},
		"a joined one":            {clusters: []string{"eu"}, want: "eu-pod in eu"},
		"both, and one with none": {clusters: []string{"", "us", "eu"}, want: "hub-pod in , eu-pod in eu"},
		"none anywhere":           {clusters: []string{"us"}, err: "no pod found"},
		"one that is away":        {clusters: []string{"", "away"}, err: "it is away"},
	} {
		t.Run(name, func(t *testing.T) {
			pods, err := podsOf(context.Background(), c, from(tc.clusters...))
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			var got []string
			for _, p := range pods {
				require.Equal(t, "payments", p.Metadata.Namespace)
				got = append(got, p.Metadata.Name+" in "+p.Cluster)
			}
			require.Equal(t, tc.want, strings.Join(got, ", "))
		})
	}
}

func TestLogsAreLookedForWhereTheStepSays(t *testing.T) {
	pod := func(namespace, name string) client.Object {
		return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name, Labels: map[string]string{"job": "copy"}}}
	}
	// Somebody with a role in payments, who may not read pods elsewhere.
	c := interceptor.NewClient(fake.NewClientBuilder().WithScheme(velaargs.Scheme).WithObjects(pod("payments", "theirs"), pod("bank", "others")).Build(), interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			if in := (&client.ListOptions{}).ApplyOptions(opts).Namespace; in != "payments" {
				return apierrors.NewForbidden(schema.GroupResource{Resource: "pods"}, "", fmt.Errorf("not in %q", in))
			}
			return c.List(ctx, list, opts...)
		}})
	labels := map[string]string{"job": "copy"}
	pods, err := podsOf(context.Background(), c, []wfTypes.Resource{{Namespace: "payments", LabelSelector: labels}})
	require.NoError(t, err)
	require.Len(t, pods, 1)
	require.Equal(t, "theirs", pods[0].Metadata.Name)
	for _, elsewhere := range []string{"bank", ""} {
		_, err = podsOf(context.Background(), c, []wfTypes.Resource{{Namespace: elsewhere, LabelSelector: labels}})
		require.True(t, apierrors.IsForbidden(err), "%q: %v", elsewhere, err)
	}
}

func TestASkippedOperationSaysWhoWentOnWithoutIt(t *testing.T) {
	for want, s := range map[string]*v2alpha1.OperationSkipped{
		"Skipped by: ann\n": {By: "ann"},
		"Skipped: it did not succeed within its template's timeout\n": {},
	} {
		out := &strings.Builder{}
		cmd := &cobra.Command{}
		cmd.SetOut(out)
		op := &v2alpha1.Operation{Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Skipped: s}}
		printOperationStatus(cmd, op)
		require.Contains(t, out.String(), want)
		op.Status.Skipped = nil
		out.Reset()
		printOperationStatus(cmd, op)
		require.NotContains(t, out.String(), "Skipped")
	}
}

func TestAnOperationSaysWhoDidWhatItIsFor(t *testing.T) {
	const role = "system:serviceaccount:access:vela-role-breakglass"
	removed := func(by *v2alpha1.OperationActor) v2alpha1.OperationSpec {
		return v2alpha1.OperationSpec{Removal: &v2alpha1.OperationRemoved{RemovedBy: by}}
	}
	for name, tc := range map[string]struct {
		spec v2alpha1.OperationSpec
		want string
	}{
		"somebody removed it":      {removed(&v2alpha1.OperationActor{User: "ann"}), "Removed by: ann\n"},
		"somebody did in a role":   {removed(&v2alpha1.OperationActor{User: role, Person: "ann"}), "Removed by: ann in role breakglass\n"},
		"nobody is on record":      {removed(nil), "Removed by: nobody is on record\n"},
		"no one person removed it": {removed(&v2alpha1.OperationActor{}), ""},
		"somebody moved it":        {v2alpha1.OperationSpec{Upgrade: &v2alpha1.OperationUpgraded{ChangedBy: &v2alpha1.OperationActor{User: "bob"}}}, "Version changed by: bob\n"},
		"nobody moved it":          {v2alpha1.OperationSpec{Upgrade: &v2alpha1.OperationUpgraded{}}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			out, cmd := &strings.Builder{}, &cobra.Command{}
			cmd.SetOut(out)
			printOperationStatus(cmd, &v2alpha1.Operation{Spec: tc.spec})
			if tc.want == "" {
				require.NotContains(t, out.String(), " by:")
				return
			}
			require.Contains(t, out.String(), tc.want)
		})
	}
}

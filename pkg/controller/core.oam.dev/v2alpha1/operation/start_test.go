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

package operation

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/stretchr/testify/require"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/authentication/user"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
)

const localCluster = multicluster.ClusterLocalName

// installed is an idempotent WorkflowStepDefinition as its controller leaves it: with a revision holding its template.
func installed(ns, name, cue string) []client.Object {
	def := v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
	def.Spec.Idempotent = ptr.To(true)
	def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: cue}}
	rev := &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name + "-v1"}}
	rev.Spec.DefinitionType = common.WorkflowStepType
	rev.Spec.WorkflowStepDefinition = def
	live := def.DeepCopy()
	live.Status.LatestRevision = &common.Revision{Name: rev.Name, Revision: 1}
	return []client.Object{live, rev}
}

func hubTemplate(types ...string) *v2alpha1.OperationTemplate {
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: "run"}}
	tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeNone
	for i, typ := range types {
		tmpl.Spec.Workflow.Steps = append(tmpl.Spec.Workflow.Steps, wfv1alpha1.WorkflowStep{
			WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "step" + string(rune('a'+i)), Type: typ}})
	}
	return tmpl
}

type request struct{ who, what string }

var nopRecorder = event.NewNopRecorder()

// hub is a cluster that notes who each write was made as.
type hub struct {
	client.Client
	sync.Mutex
	writes []request
}

func newHub(t *testing.T, objs ...client.Object) *hub {
	t.Helper()
	s := newTestScheme(t)
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, coordinationv1.AddToScheme(s))
	require.NoError(t, configv1alpha1.AddToScheme(s))
	require.NoError(t, v1alpha1.AddToScheme(s))
	h := &hub{}
	note := func(ctx context.Context, obj client.Object) {
		who := "KubeVela"
		if u, ok := auth.NamedUserFrom(ctx); ok {
			who = u.GetName()
		}
		h.Lock()
		defer h.Unlock()
		h.writes = append(h.writes, request{who, obj.GetNamespace() + "/" + obj.GetName()})
	}
	h.Client = fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).WithStatusSubresource(&v2alpha1.Operation{}, &v1beta1.SpokeCluster{}).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			note(ctx, obj)
			return c.Create(ctx, obj, opts...)
		},
		Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
			note(ctx, obj)
			return c.Update(ctx, obj, opts...)
		},
	}).Build()
	return h
}

// prepare has definitions and steps' defaults come from h until the test is over.
func (h *hub) prepare(t *testing.T) {
	t.Helper()
	external, watched, was := cuex.EnableExternalPackageForDefaultCompiler, cuex.EnableExternalPackageWatchForDefaultCompiler, opoperation.DefaultServiceAccount
	cuex.EnableExternalPackageForDefaultCompiler, cuex.EnableExternalPackageWatchForDefaultCompiler = false, false
	opoperation.DefaultServiceAccount = "vela-operations"
	singleton.KubeClient.Set(h.Client)
	t.Cleanup(func() {
		cuex.EnableExternalPackageForDefaultCompiler, cuex.EnableExternalPackageWatchForDefaultCompiler, opoperation.DefaultServiceAccount = external, watched, was
	})
}

// run reconciles an Operation of the hub's template "run" in namespace team until it is over.
func (h *hub) run(t *testing.T, params string) *v2alpha1.Operation {
	t.Helper()
	h.prepare(t)
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "run-1", UID: "u"},
		Spec: v2alpha1.OperationSpec{Template: "run", Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Clusters: []string{localCluster}}}
	if params != "" {
		op.Spec.Parameters = &runtime.RawExtension{Raw: []byte(params)}
	}
	require.NoError(t, h.Client.Create(context.Background(), op))
	h.settle(t, op)
	return op
}

// settle reconciles op until it is over, starting with what its status asks.
func (h *hub) settle(t *testing.T, op *v2alpha1.Operation) {
	t.Helper()
	r := &Reconciler{Client: h.Client, APIReader: h.Client, StepClient: h.Client, Recorder: nopRecorder}
	key := client.ObjectKeyFromObject(op)
	for i := 0; i < 10 && (op.Status.Request != nil || !op.IsTerminal()); i++ {
		_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
		require.NoError(t, err)
		*op = v2alpha1.Operation{}
		require.NoError(t, h.Client.Get(context.Background(), key, op))
	}
}

const recordStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "record-\(context.stepName)", namespace: context.namespace}
	data: {
		name: context.name
		operationScope: context.operationScope
		size: "\(context.operationParams.size)"
	}
}}
parameter: {}
`

func TestStepsActAsTheTemplatesIdentity(t *testing.T) {
	tmpl := hubTemplate("record")
	tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: {size: *3 | int}"}
	h := newHub(t, append(installed(oam.SystemDefinitionNamespace, "record", recordStep), tmpl)...)
	op := h.run(t, "")
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %+v", op.Status.Message, op.Status.Workflows)
	require.JSONEq(t, `{"size":3}`, string(op.Status.Resolved.Parameters.Raw))

	cm := &corev1.ConfigMap{}
	require.NoError(t, h.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "record-stepa"}, cm))
	require.Equal(t, map[string]string{"name": "run-1", "operationScope": "None", "size": "3"}, cm.Data)
	var kept bool
	for _, w := range h.writes {
		if w.what == "team/record-stepa" {
			require.Equal(t, "system:serviceaccount:vela-system:vela-operations", w.who)
			continue
		}
		require.Equal(t, "KubeVela", w.who, "the workflow's own record of %s", w.what)
		kept = kept || w.what == "team/workflow-"+instanceName(op, localCluster)+"-context"
	}
	require.True(t, kept, "%v", h.writes)
}

func TestStepsActAsTheAccountTheTemplateNames(t *testing.T) {
	tmpl := hubTemplate("record")
	tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "db-admin"}
	tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: {size: *3 | int}"}
	h := newHub(t, append(installed(oam.SystemDefinitionNamespace, "record", recordStep), tmpl)...)
	op := h.run(t, "")
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %+v", op.Status.Message, op.Status.Workflows)
	require.Equal(t, "system:serviceaccount:vela-system:db-admin", op.Status.Resolved.RunAs)
	require.Contains(t, h.writes, request{"system:serviceaccount:vela-system:db-admin", "team/record-stepa"})
}

func TestAnOperationKeepsTheAccountItStartedAs(t *testing.T) {
	account := opoperation.DefaultServiceAccount
	t.Cleanup(func() { opoperation.DefaultServiceAccount = account })
	opoperation.DefaultServiceAccount = "another"
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "run-1"}}
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{Name: "run", Namespace: "vela-system"}
	op.Status.Resolved = &v2alpha1.OperationResolved{RunAs: "system:serviceaccount:vela-system:vela-operations"}
	_, err := (&Reconciler{Client: newHub(t)}).stepContext(context.Background(), op, nil, nil)
	require.ErrorContains(t, err, "would go on as system:serviceaccount:vela-system:another")
}

func TestStepsReachOtherClustersAsComponentsDo(t *testing.T) {
	away := "/apis/cluster.core.oam.dev/v1alpha1/clustergateways/east/proxy/api/v1/namespaces/team/configmaps"
	for name, c := range map[string]struct {
		authenticate, project bool
		want                  string
	}{
		"with KubeVela's own access":      {want: ""},
		"as their account, authenticated": {authenticate: true, want: "system:serviceaccount:vela-system:vela-operations"},
		"as the project, in one":          {project: true, want: "system:serviceaccount:team:vela-project"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHub(t)
			h.prepare(t)
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateOperation, c.authenticate)
			was := auth.ProjectIdentity
			t.Cleanup(func() { auth.ProjectIdentity = was })
			auth.ProjectIdentity = func(_ context.Context, ns string) (user.Info, bool) {
				return &user.DefaultInfo{Name: "system:serviceaccount:" + ns + ":vela-project"}, c.project
			}
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "run-1"}}
			op.Status.Template = &v2alpha1.OperationTemplateSnapshot{Namespace: oam.SystemDefinitionNamespace}
			ctx, err := (&Reconciler{Client: h}).stepContext(context.Background(), op, nil, nil)
			require.NoError(t, err)
			for path, want := range map[string]string{away: c.want, "/api/v1/namespaces/team/configmaps": "system:serviceaccount:vela-system:vela-operations"} {
				req, err := http.NewRequestWithContext(auth.ContextAsStepUser(ctx), http.MethodGet, "https://hub"+path, nil)
				require.NoError(t, err)
				var as string
				_, err = auth.NewImpersonatingRoundTripper(sent(func(r *http.Request) { as = r.Header.Get("Impersonate-User") })).RoundTrip(req)
				require.NoError(t, err)
				require.Equal(t, want, as, path)
			}
		})
	}
}

// sent is a round tripper that only looks at requests.
type sent func(*http.Request)

func (f sent) RoundTrip(r *http.Request) (*http.Response, error) {
	f(r)
	return nil, nil
}

func TestAStepIsTheTemplatesNotTheOperationsNamespaces(t *testing.T) {
	fails := `
import "vela/builtin"
fail: builtin.#Fail & {$params: message: "the project's own step ran as the hub"}
`
	objs := append(installed(oam.SystemDefinitionNamespace, "record", "parameter: {}"), installed("team", "record", fails)...)
	op := newHub(t, append(objs, hubTemplate("record"))...).run(t, "")
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%+v", op.Status.Workflows)
	require.Equal(t, []v2alpha1.OperationStepDefinition{{Type: "record", Namespace: oam.SystemDefinitionNamespace, Revision: "record-v1"}}, op.Status.Template.StepDefinitions)
}

func TestAStepMayNotActAsKubeVela(t *testing.T) {
	for name, tc := range map[string]struct{ cue, says string }{
		"by delivering a component": {`
import "vela/oam"
load: oam.#LoadComponets & {}
`, "runs in an Application's workflow only"},
		"by rendering a chart, whose credentials KubeVela reads": {`
import "vela/helm"
render: helm.#Render & {$params: {chart: {source: "https://example.com/a.tgz"}, release: {name: "a"}}}
`, "does not run in an Operation"},
	} {
		t.Run(name, func(t *testing.T) {
			op := newHub(t, append(installed(oam.SystemDefinitionNamespace, "bad", tc.cue), hubTemplate("bad"))...).run(t, "")
			raw, err := json.Marshal(op.Status)
			require.NoError(t, err)
			require.NotEqual(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, string(raw))
			require.Contains(t, string(raw), tc.says)
		})
	}
}

func TestPinStepDefinitions(t *testing.T) {
	tmpl := hubTemplate("suspend", "known", "known")
	tmpl.Spec.Workflow.Steps[0].SubSteps = []wfv1alpha1.WorkflowStepBase{{Name: "sub", Type: "sub"}}
	objs := append(installed(oam.SystemDefinitionNamespace, "known", ""), installed(oam.SystemDefinitionNamespace, "sub", "")...)
	pins, err := opoperation.PinStepDefinitions(context.Background(), newHub(t, objs...), tmpl)
	require.NoError(t, err)
	require.Len(t, pins, 2, "one for each distinct type, and none for a built-in")

	_, err = opoperation.PinStepDefinitions(context.Background(), newHub(t), hubTemplate("gone"))
	require.ErrorContains(t, err, "step type gone")

	fresh := installed(oam.SystemDefinitionNamespace, "fresh", "")[0].(*v1beta1.WorkflowStepDefinition)
	fresh.Status.LatestRevision = nil
	_, err = opoperation.PinStepDefinitions(context.Background(), newHub(t, fresh), hubTemplate("fresh"))
	require.ErrorIs(t, err, oamutil.ErrDefinitionNotRecorded, "a definition its controller has not reached is waited for")

	_, err = opoperation.StepDefinitions(context.Background(), newHub(t), []v2alpha1.OperationStepDefinition{{Type: "a", Namespace: "vela-system", Revision: "a-v1"}}, nil)
	require.ErrorContains(t, err, "DefinitionRevision vela-system/a-v1, which it started with, is gone")
}

func TestADefinitionThatIsGone(t *testing.T) {
	step := func(name string, phase workflowv1alpha1.WorkflowStepPhase) v2alpha1.OperationWorkflowStepStatus {
		return v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: name, Phase: phase}}}
	}
	const done, skipped, running, failed = workflowv1alpha1.WorkflowStepPhaseSucceeded, workflowv1alpha1.WorkflowStepPhaseSkipped, workflowv1alpha1.WorkflowStepPhaseRunning, workflowv1alpha1.WorkflowStepPhaseFailed
	in := func(steps ...v2alpha1.OperationWorkflowStepStatus) v2alpha1.OperationWorkflowStatus {
		return v2alpha1.OperationWorkflowStatus{Steps: steps}
	}
	for name, tc := range map[string]struct {
		workflows []v2alpha1.OperationWorkflowStatus
		missed    bool
	}{
		"nothing has run":              {nil, true},
		"one of two is over":           {[]v2alpha1.OperationWorkflowStatus{in(step("stepa", done))}, true},
		"one of two runs":              {[]v2alpha1.OperationWorkflowStatus{in(step("stepa", done), step("group", running))}, true},
		"one of two failed":            {[]v2alpha1.OperationWorkflowStatus{in(step("stepa", done), step("group", failed))}, true},
		"both are over":                {[]v2alpha1.OperationWorkflowStatus{in(step("stepa", done), step("group", skipped))}, false},
		"but not in the other cluster": {[]v2alpha1.OperationWorkflowStatus{in(step("stepa", done), step("group", done)), in(step("stepa", done))}, true},
	} {
		t.Run(name, func(t *testing.T) {
			tmpl := hubTemplate("a", "b")
			tmpl.Spec.Workflow.Steps[1] = wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "group", Type: "step-group"}, SubSteps: []wfv1alpha1.WorkflowStepBase{{Name: "sub", Type: "a"}}}
			op := &v2alpha1.Operation{Spec: v2alpha1.OperationSpec{Clusters: []string{"local"}}, Status: v2alpha1.OperationStatus{Workflows: tc.workflows,
				Template: &v2alpha1.OperationTemplateSnapshot{Spec: tmpl.Spec, StepDefinitions: []v2alpha1.OperationStepDefinition{{Type: "a", Namespace: "vela-system", Revision: "a-v1"}}}}}
			defs, err := opoperation.StepDefinitions(context.Background(), newHub(t), op.Status.Template.StepDefinitions, func(typ string) bool { return overWith(op, typ) })
			if tc.missed {
				require.ErrorContains(t, err, "DefinitionRevision vela-system/a-v1, which it started with, is gone")
				return
			}
			require.NoError(t, err)
			require.Contains(t, defs, "a")
		})
	}
}

type countingRunner struct{ wfTypes.TaskRunner }

func (countingRunner) Run(wfContext.Context, *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	return workflowv1alpha1.StepStatus{}, nil, nil
}

func TestTheTargetIsReadAgainAfterAStep(t *testing.T) {
	reads := 0
	runners := withFreshTarget([]wfTypes.TaskRunner{countingRunner{}, countingRunner{}, countingRunner{}}, func() error { reads++; return nil })
	for i, want := range []int{0, 1, 2} {
		_, _, err := runners[i].Run(nil, nil)
		require.NoError(t, err)
		require.Equal(t, want, reads, "after step %d", i+1)
	}
}

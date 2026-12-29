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
	"cmp"
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/yaml"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

const saveStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "saved-\(context.componentName)", namespace: context.namespace}
	data: days: "\(context.operationParams.days)"
}}
parameter: {}
`

// store has the Application store, of databases orders and users and a bucket media, in the hub, and two templates: save,
// which writes saved-<component>, and run, with a step for each of steps. broken are the objects that cannot be created.
type store struct {
	*hub
	broken map[string]error
}

// shipped is the dispatch-operations step as the chart installs it.
func shipped(t *testing.T) []client.Object {
	return shippedStep(t, opoperation.DispatchStepType)
}

// shippedStep is the step called name as the chart installs it.
func shippedStep(t *testing.T, name string) []client.Object {
	raw, err := os.ReadFile("../../../../../charts/vela-core/definitions/" + name + ".yaml")
	require.NoError(t, err)
	def := struct {
		Spec v1beta1.WorkflowStepDefinitionSpec `json:"spec"`
	}{}
	// The chart templates the namespace.
	raw = regexp.MustCompile(`(?m)^.*\{\{.*\}\}.*\n`).ReplaceAll(raw, nil)
	require.NoError(t, yaml.Unmarshal(raw, &def))
	require.True(t, *def.Spec.Idempotent)
	return installed(oam.SystemDefinitionNamespace, name, def.Spec.Schematic.CUE.Template)
}

func dispatchStep(name, properties string) wfv1alpha1.WorkflowStep {
	return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: opoperation.DispatchStepType, Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
}

const saveDatabases = `{"selector":{"componentType":"db"},"template":"save"}`

func storeApp() *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store"}}
	for _, c := range [][2]string{{"orders", "db"}, {"users", "db"}, {"media", "bucket"}} {
		app.Spec.Components = append(app.Spec.Components, common.ApplicationComponent{Name: c[0], Type: c[1]})
	}
	return app
}

func newStore(t *testing.T, change func(run, save *v2alpha1.OperationTemplate), steps ...wfv1alpha1.WorkflowStep) *store {
	run, save := hubTemplate(), hubTemplate("save")
	run.Spec.Attach.Scope, save.Spec.Attach.Scope, save.Name = v2alpha1.OperationAttachScopeApplication, v2alpha1.OperationAttachScopeComponent, "save"
	save.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: {days: *1 | int}"}
	run.Spec.Workflow.Steps = steps
	if change != nil {
		change(run, save)
	}
	objs := append([]client.Object{run, save, storeApp()}, shipped(t)...)
	objs = append(append(objs, installed("vela-system", "save", saveStep)...), installed("vela-system", "note", noteStep)...)
	for _, typ := range []string{"db", "bucket"} {
		def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: typ}}
		def.Spec.Workload = common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}}
		def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name}
parameter: {}`}}
		objs = append(objs, def)
	}
	for _, c := range storeApp().Spec.Components {
		live := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: c.Name}}
		if c.Name == "users" {
			live.Labels = map[string]string{"role": "replica"}
		}
		objs = append(objs, live)
	}
	tracked := appkeeper.NewAppResourceTracker(storeApp())
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
	require.NoError(t, err)
	rt.SetLabels(tracked.TrackerLabels())
	for _, c := range storeApp().Spec.Components {
		mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: c.Name}}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", "team", c.Name, localCluster
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	s := &store{hub: newHub(t, append(objs, rt)...), broken: map[string]error{}}
	uid := 0
	s.Client = interceptor.NewClient(s.Client.(client.WithWatch), interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
		if err := s.broken[obj.GetName()]; err != nil {
			return err
		}
		if obj.GetUID() == "" {
			uid++
			obj.SetUID(types.UID(fmt.Sprintf("made-%d", uid)))
		}
		return c.Create(ctx, obj, opts...)
	}})
	s.prepare(t)
	return s
}

// begin creates the Operation nightly of the template run, and looks at it once.
func (s *store) begin(t *testing.T) *v2alpha1.Operation {
	t.Helper()
	op := s.start(t, "nightly")
	op.Spec.Target.Name = "store"
	require.NoError(t, s.Client.Update(context.Background(), op))
	s.look(t, op, 1)
	return op
}

func (s *store) child(t *testing.T, name string) *v2alpha1.Operation {
	t.Helper()
	op := &v2alpha1.Operation{}
	if err := s.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: name}, op); err != nil {
		require.True(t, kerrors.IsNotFound(err), err)
		return nil
	}
	return op
}

// children are the Operations that are there, but for nightly.
func (s *store) children(t *testing.T) []string {
	t.Helper()
	list := &v2alpha1.OperationList{}
	require.NoError(t, s.Client.List(context.Background(), list))
	var out []string
	for _, op := range list.Items {
		if op.Name != "nightly" {
			out = append(out, op.Name)
		}
	}
	return out
}

// ends has the child called name be over, as it would come to be by itself.
func (s *store) ends(t *testing.T, name string, phase v2alpha1.OperationPhase, message string) {
	t.Helper()
	op, now := s.child(t, name), metav1.Now()
	op.Status.Phase, op.Status.Message, op.Status.CompletionTime = phase, message, &now
	require.NoError(t, s.Client.Status().Update(context.Background(), op))
}

// round looks at every Operation there is, times over, and reads op again.
func (s *store) round(t *testing.T, op *v2alpha1.Operation, times int) {
	t.Helper()
	for range times {
		for _, name := range append(s.children(t), "nightly") {
			s.look(t, &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name}}, 1)
		}
	}
	s.look(t, op, 0)
}

// stand is how op's children are on record, by component.
func stand(op *v2alpha1.Operation) map[string]string {
	out := map[string]string{}
	for _, ws := range op.Status.Workflows {
		for _, c := range ws.Children {
			out[c.Component] = string(c.Phase)
		}
	}
	return out
}

func stepOn(op *v2alpha1.Operation, name string) string {
	for _, s := range op.Status.Workflows[0].Steps {
		if s.Name == name {
			return string(s.Phase) + ": " + s.Message
		}
	}
	return ""
}

const orders, users = "nightly-save-orders-local", "nightly-save-users-local"

func TestAStepStartsAnOperationForEachComponent(t *testing.T) {
	s := newStore(t, func(run, _ *v2alpha1.OperationTemplate) {
		run.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: {days: *30 | int}"}
	}, dispatchStep("save", `{"selector":{"componentType":"db"},"template":"save","inheritParameters":["days"],"retention":{"ttlSecondsAfterFinished":60}}`))
	op := s.begin(t)
	require.Equal(t, []string{orders, users}, s.children(t), op.Status.Message)
	require.Equal(t, map[string]string{"orders": "Pending", "users": "Pending"}, stand(op))
	require.Equal(t, "running: waiting for 2 of 2 Operations: "+orders+" (Pending), "+users+" (Pending)", stepOn(op, "save"))
	require.Len(t, op.Status.ChildTemplates, 1)

	child := s.child(t, orders)
	require.Equal(t, op.UID, child.OwnerReferences[0].UID)
	require.True(t, *child.OwnerReferences[0].Controller)
	require.Equal(t, "nightly", child.Labels[v2alpha1.LabelOperationParent])
	require.Equal(t, op.Spec.Invoker, child.Spec.Invoker)
	require.Equal(t, []string{localCluster}, child.Spec.Clusters)
	require.JSONEq(t, `{"days":30}`, string(child.Spec.Parameters.Raw))
	require.Equal(t, ptr.To(int32(60)), child.Spec.Retention.TTLSecondsAfterFinished)
	require.Contains(t, s.writes, request{"KubeVela", "team/" + orders}, "the account the steps run as needs no say in Operations")

	s.round(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %+v", op.Status.Message, op.Status.Workflows)
	require.Equal(t, map[string]string{"orders": "Succeeded", "users": "Succeeded"}, stand(op))
	require.Equal(t, 1, s.wrote("saved-orders"))
	require.Zero(t, s.wrote("saved-media"))
	require.Equal(t, "succeeded: 2 of 2 Operations succeeded", stepOn(op, "save"))
}

// deletes has somebody delete the Application store, which stays for as long as a finalizer keeps it.
func (s *store) deletes(t *testing.T) *v1beta1.Application {
	t.Helper()
	ctx, app := context.Background(), &v1beta1.Application{}
	require.NoError(t, s.Client.Get(ctx, client.ObjectKey{Namespace: "team", Name: "store"}, app))
	app.Finalizers = []string{oam.FinalizerResourceTracker}
	require.NoError(t, s.Client.Update(ctx, app))
	require.NoError(t, s.Client.Delete(ctx, app))
	require.NoError(t, s.Client.Get(ctx, client.ObjectKeyFromObject(app), app))
	require.NotNil(t, app.DeletionTimestamp)
	return app
}

func TestChildrenRunOnAnApplicationThatIsBeingDeleted(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", saveDatabases))
	s.deletes(t)
	op := s.begin(t)
	s.round(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %+v", op.Status.Message, op.Status.Workflows)
	require.Equal(t, 1, s.wrote("saved-orders"))
	require.Equal(t, 1, s.wrote("saved-users"))
}

func TestAChildRunsTheTemplateItsParentTook(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", saveDatabases))
	op := s.begin(t)
	now := &v2alpha1.OperationTemplate{}
	require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "save"}, now))
	now.Spec.Workflow.Steps[0].Type = "note"
	require.NoError(t, s.Client.Update(context.Background(), now))
	own := now.DeepCopy()
	own.Namespace, own.ResourceVersion = "team", ""
	require.NoError(t, s.Client.Create(context.Background(), own))
	s.round(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, 1, s.wrote("saved-orders"))

	orphan := s.child(t, orders).DeepCopy()
	orphan.Name, orphan.ResourceVersion, orphan.Status, orphan.OwnerReferences[0].UID = "orphan", "", v2alpha1.OperationStatus{}, "gone"
	require.NoError(t, s.Client.Create(context.Background(), orphan))
	s.look(t, orphan, 1)
	require.Equal(t, v2alpha1.OperationPhaseFailed, orphan.Status.Phase)
	require.Contains(t, orphan.Status.Message, "the Operation that dispatched it is gone")
}

func TestWhichComponentsAStepSelects(t *testing.T) {
	for name, tc := range map[string]struct {
		properties string
		children   []string
		step       string
	}{
		"by label":                   {properties: `{"selector":{"componentType":"db","matchLabels":{"role":"replica"}},"template":"save"}`, children: []string{users}, step: "running: waiting for 1 of 1"},
		"by label alone":             {properties: `{"selector":{"matchLabels":{"role":"replica"}},"template":"save"}`, children: []string{users}, step: "running: "},
		"none, which is as well":     {properties: `{"selector":{"componentType":"cache"},"template":"save"}`, step: "succeeded: no component of Application store in cluster local is of type cache: nothing to do"},
		"none, which will not do":    {properties: `{"selector":{"componentType":"cache"},"template":"save","onMissing":"Fail"}`, step: "failed: no component of Application store in cluster local is of type cache"},
		"fewer than must succeed":    {properties: `{"selector":{"componentType":"db"},"template":"save","onChildFailure":{"threshold":3}}`, step: "failed: 3 must succeed, and there are only 2 to start"},
		"in a cluster nobody joined": {properties: `{"selector":{"componentType":"db"},"template":"save","cluster":"moon"}`, step: "failed: cluster moon: "},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t, nil, dispatchStep("save", tc.properties))
			op := s.begin(t)
			require.Equal(t, tc.children, s.children(t))
			require.Contains(t, stepOn(op, "save"), tc.step)
		})
	}
}

func TestWhatFailedChildrenDoToTheStep(t *testing.T) {
	policy := func(p string) string {
		return `{"selector":{"componentType":"db"},"template":"save","onChildFailure":` + p + `}`
	}
	for name, tc := range map[string]struct {
		properties string
		orders     v2alpha1.OperationPhase
		phase      v2alpha1.OperationPhase
		step       string
	}{
		"one of two is enough":   {properties: saveDatabases, phase: v2alpha1.OperationPhaseSucceeded, step: "succeeded: 1 of 2 Operations succeeded; Operation " + users + " failed: disk full"},
		"both must":              {properties: policy(`{"threshold":2}`), phase: v2alpha1.OperationPhaseFailed, step: "failed: 1 of 2 Operations succeeded; Operation " + users + " failed: disk full, and 2 must"},
		"none need":              {properties: policy(`{"threshold":0}`), orders: v2alpha1.OperationPhaseCancelled, phase: v2alpha1.OperationPhaseSucceeded, step: "succeeded: 0 of 2 Operations succeeded; Operation " + orders + " was cancelled; Operation " + users + " failed: disk full"},
		"none did, and one must": {properties: saveDatabases, orders: v2alpha1.OperationPhaseCancelled, phase: v2alpha1.OperationPhaseFailed, step: "failed: 0 of 2 Operations succeeded; Operation " + orders + " was cancelled; Operation " + users + " failed: disk full, and 1 must"},
		"the first one ends it":  {properties: policy(`"failFast"`), phase: v2alpha1.OperationPhaseFailed, step: "failed: Operation " + users + " failed: disk full"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t, nil, dispatchStep("save", tc.properties))
			op := s.begin(t)
			s.ends(t, orders, cmp.Or(tc.orders, v2alpha1.OperationPhaseSucceeded), "")
			s.ends(t, users, v2alpha1.OperationPhaseFailed, "disk full")
			s.look(t, op, 3)
			require.Equal(t, tc.phase, op.Status.Phase, op.Status.Message)
			require.Equal(t, tc.step, stepOn(op, "save"))
		})
	}
}

func TestWhyAChildFailedReachesItsParent(t *testing.T) {
	s := newStore(t, func(_, save *v2alpha1.OperationTemplate) { save.Spec.Workflow.Steps[0].Type = "full" },
		dispatchStep("save", `{"selector":{"componentType":"db"},"template":"save","onChildFailure":{"threshold":2}}`))
	for _, obj := range installed("vela-system", "full", `import "vela/builtin"
fail: builtin.#Fail & {$params: message: "no room for \(context.componentName)"}
parameter: {}`) {
		require.NoError(t, s.Client.Create(context.Background(), obj))
	}
	op := s.begin(t)
	s.round(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
	require.Equal(t, "step stepa failed: no room for users", s.child(t, users).Status.Message)
	require.Contains(t, stepOn(op, "save"), "Operation "+users+" failed: step stepa failed: no room for users")
}

func TestChildrenDoNotOutliveTheirStep(t *testing.T) {
	asked := func(t *testing.T, s *store, name string) {
		t.Helper()
		r := s.child(t, name).Status.Request
		require.NotNil(t, r)
		require.Equal(t, v2alpha1.OperationActionTerminate, r.Action)
		require.Equal(t, "Operation nightly", r.By)
	}
	t.Run("the first failure ends the rest, and the target is held until they are", func(t *testing.T) {
		s := newStore(t, nil, dispatchStep("save", `{"selector":{"componentType":"db"},"template":"save","onChildFailure":"failFast"}`))
		op := s.begin(t)
		s.ends(t, orders, v2alpha1.OperationPhaseFailed, "disk full")
		res := s.look(t, op, 1)
		require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
		asked(t, s, users)
		require.Equal(t, childRequeue, res.RequeueAfter)
		require.Contains(t, s.leases(t), localCluster)
		s.round(t, op, 2)
		require.Equal(t, map[string]string{"orders": "Failed", "users": "Cancelled"}, stand(op))
		require.Empty(t, s.leases(t))
	})
	t.Run("while the workflow goes on", func(t *testing.T) {
		after := stepOf("stepb", "suspend")
		after.If = "always"
		s := newStore(t, nil, dispatchStep("save", `{"selector":{"componentType":"db"},"template":"save","onChildFailure":"failFast"}`), after)
		op := s.begin(t)
		s.ends(t, orders, v2alpha1.OperationPhaseFailed, "disk full")
		s.look(t, op, 2)
		require.False(t, op.IsTerminal(), op.Status.Message)
		asked(t, s, users)
	})
	t.Run("a terminate", func(t *testing.T) {
		s := newStore(t, nil, dispatchStep("save", saveDatabases))
		op := s.begin(t)
		s.request(t, op, "bob", v2alpha1.OperationActionTerminate, false)
		s.look(t, op, 1)
		require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
		asked(t, s, orders)
		asked(t, s, users)
		s.round(t, op, 2)
		require.Equal(t, map[string]string{"orders": "Cancelled", "users": "Cancelled"}, stand(op))
	})
	t.Run("the step's timeout", func(t *testing.T) {
		step := dispatchStep("save", saveDatabases)
		step.Timeout = "10m"
		s := newStore(t, nil, step)
		op := s.begin(t)
		s.look(t, op, 1)
		require.Nil(t, s.child(t, orders).Status.Request, "it has not run for ten minutes")
		op.Status.Workflows[0].Steps[0].FirstExecuteTime = metav1.NewTime(time.Now().Add(-time.Hour))
		require.NoError(t, s.Client.Status().Update(context.Background(), op))
		s.look(t, op, 1)
		require.False(t, op.IsTerminal(), "the step is over once they are")
		asked(t, s, orders)
		asked(t, s, users)
		s.round(t, op, 3)
		require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, op.Status.Message)
		require.Equal(t, map[string]string{"orders": "Cancelled", "users": "Cancelled"}, stand(op))
	})
	t.Run("one that is not on record", func(t *testing.T) {
		s := newStore(t, nil, dispatchStep("save", saveDatabases))
		op := s.begin(t)
		op.Status.Workflows[0].Children = nil
		s.request(t, op, "bob", v2alpha1.OperationActionTerminate, false)
		s.look(t, op, 1)
		asked(t, s, orders)
	})
	t.Run("a suspend leaves them", func(t *testing.T) {
		s := newStore(t, nil, dispatchStep("save", saveDatabases))
		op := s.begin(t)
		s.request(t, op, "bob", v2alpha1.OperationActionSuspend, false)
		s.look(t, op, 3)
		require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
		require.Nil(t, s.child(t, orders).Status.Request)
	})
}

func TestWhatATimeoutLeavesDecidesTheStep(t *testing.T) {
	policy := func(p string) string {
		return `{"selector":{"componentType":"db"},"template":"save","onChildFailure":` + p + `}`
	}
	grouped := func(step wfv1alpha1.WorkflowStep) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "all", Type: "step-group"}, SubSteps: []wfv1alpha1.WorkflowStepBase{step.WorkflowStepBase}}
	}
	for name, tc := range map[string]struct {
		policy  string
		absent  bool
		grouped bool
		orders  v2alpha1.OperationPhase
		phase   v2alpha1.OperationPhase
		stand   map[string]string
	}{
		"enough are over already":    {policy: `"continue"`, orders: v2alpha1.OperationPhaseSucceeded, phase: v2alpha1.OperationPhaseSucceeded, stand: map[string]string{"orders": "Succeeded", "users": "Cancelled"}},
		"none, where none need":      {policy: `{"threshold":0}`, phase: v2alpha1.OperationPhaseSucceeded, stand: map[string]string{"orders": "Cancelled", "users": "Cancelled"}},
		"none, in a group":           {policy: `{"threshold":0}`, grouped: true, phase: v2alpha1.OperationPhaseSucceeded, stand: map[string]string{"orders": "Cancelled", "users": "Cancelled"}},
		"one, where the first fails": {policy: `"failFast"`, orders: v2alpha1.OperationPhaseSucceeded, phase: v2alpha1.OperationPhaseFailed, stand: map[string]string{"orders": "Succeeded", "users": "Cancelled"}},
		"one never started":          {policy: `"continue"`, absent: true, orders: v2alpha1.OperationPhaseSucceeded, phase: v2alpha1.OperationPhaseSucceeded, stand: map[string]string{"orders": "Succeeded", "users": "Cancelled"}},
	} {
		t.Run(name, func(t *testing.T) {
			step := dispatchStep("save", policy(tc.policy))
			step.Timeout = "10m"
			if tc.grouped {
				step = grouped(step)
			}
			s := newStore(t, nil, step)
			if tc.absent {
				s.broken[users] = kerrors.NewInternalError(fmt.Errorf("failed calling webhook"))
			}
			op := s.begin(t)
			if tc.orders != "" {
				s.ends(t, orders, tc.orders, "")
			}
			s.look(t, op, 1)
			first := &op.Status.Workflows[0].Steps[0]
			long := metav1.NewTime(time.Now().Add(-time.Hour))
			first.FirstExecuteTime = long
			for i := range first.SubStepsStatus {
				first.SubStepsStatus[i].FirstExecuteTime = long
			}
			require.NoError(t, s.Client.Status().Update(context.Background(), op))
			s.look(t, op, 1)
			s.round(t, op, 4)
			require.Equal(t, tc.phase, op.Status.Phase, op.Status.Message)
			require.Equal(t, tc.stand, stand(op))
			if tc.absent {
				require.Contains(t, stepOn(op, "save"), "was cancelled: not started before the step's timeout")
			}
		})
	}
}

func TestTimeoutsThatAreNotADispatchStepsOwn(t *testing.T) {
	hold := stepOf("stepa", "suspend")
	hold.Timeout = "10m"
	group := wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "all", Type: "step-group", Timeout: "10m"},
		SubSteps: []wfv1alpha1.WorkflowStepBase{dispatchStep("save", `{"selector":{"componentType":"db"},"template":"save","onChildFailure":{"threshold":0}}`).WorkflowStepBase}}
	for name, step := range map[string]wfv1alpha1.WorkflowStep{"another step's": hold, "its group's": group} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t, nil, step)
			op := s.begin(t)
			op.Status.Workflows[0].Steps[0].FirstExecuteTime = metav1.NewTime(time.Now().Add(-time.Hour))
			require.NoError(t, s.Client.Status().Update(context.Background(), op))
			s.look(t, op, 3)
			require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, op.Status.Message)
			over := op.Status.Workflows[0].Steps[0]
			require.Equal(t, wfTypes.StatusReasonTimeout, over.Reason)
			for _, sub := range over.SubStepsStatus {
				require.Equal(t, wfTypes.StatusReasonTimeout, sub.Reason, sub.Phase)
			}
		})
	}
}

func TestAChildThatWasOverKeepsHowItEndedPastTheTimeout(t *testing.T) {
	step := dispatchStep("save", saveDatabases)
	step.Timeout = "10m"
	s := newStore(t, nil, step)
	op := s.begin(t)
	s.ends(t, orders, v2alpha1.OperationPhaseSucceeded, "")
	s.look(t, op, 1)
	collected := s.child(t, orders)
	collected.Finalizers = nil
	require.NoError(t, s.Client.Update(context.Background(), collected))
	require.NoError(t, client.IgnoreNotFound(s.Client.Delete(context.Background(), collected)))
	op.Status.Workflows[0].Steps[0].FirstExecuteTime = metav1.NewTime(time.Now().Add(-time.Hour))
	require.NoError(t, s.Client.Status().Update(context.Background(), op))
	s.look(t, op, 1)
	s.round(t, op, 3)
	require.Equal(t, map[string]string{"orders": "Succeeded", "users": "Cancelled"}, stand(op))
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase)
}

func TestADeletedOperationTakesItsChildrenWithIt(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", saveDatabases))
	op := s.begin(t)
	s.look(t, s.child(t, orders), 1)
	require.NoError(t, s.Client.Delete(context.Background(), op))
	res := s.look(t, op, 1)
	require.Equal(t, childRequeue, res.RequeueAfter)
	require.NotNil(t, s.child(t, "nightly"), "it waits for the one with a finalizer")
	require.Contains(t, s.leases(t), localCluster)
	s.round(t, op, 2)
	require.Empty(t, s.children(t))
	require.Nil(t, s.child(t, "nightly"))
	require.Empty(t, s.leases(t))
}

func TestARefusedChildFailsAloneAndAnAbsentWebhookNone(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", saveDatabases))
	s.broken[orders] = kerrors.NewForbidden(v2alpha1.Resource("operations"), orders, fmt.Errorf("db may not"))
	s.broken[users] = kerrors.NewInternalError(fmt.Errorf("failed calling webhook"))
	op := s.begin(t)
	require.Equal(t, map[string]string{"orders": "Failed", "users": ""}, stand(op))
	require.Contains(t, stepOn(op, "save"), "running: waiting for 1 of 2 Operations: "+users+" (not started); start Operation "+users)
	delete(s.broken, orders)
	delete(s.broken, users)
	s.round(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase)
	require.Equal(t, map[string]string{"orders": "Failed", "users": "Succeeded"}, stand(op))
	require.Contains(t, stepOn(op, "save"), "not started: ")
}

func TestARestartRunsTheChildrenAgain(t *testing.T) {
	for name, tc := range map[string]struct {
		failedOnly bool
		runs       int // of the one that succeeded
	}{
		"all of them":                {runs: 2},
		"those that did not succeed": {failedOnly: true, runs: 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t, nil, dispatchStep("save", `{"selector":{"componentType":"db"},"template":"save","onChildFailure":{"threshold":2}}`))
			op := s.begin(t)
			s.look(t, s.child(t, orders), 3)
			s.ends(t, users, v2alpha1.OperationPhaseFailed, "disk full")
			s.look(t, op, 2)
			require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
			was := s.child(t, users).UID

			now := metav1.Now().Rfc3339Copy()
			op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, By: "bob", Time: &now, FailedOnly: tc.failedOnly,
				Invoker: &v2alpha1.OperationInvoker{User: "bob", Groups: []string{"crew"}}}
			require.NoError(t, s.Client.Status().Update(context.Background(), op))
			s.look(t, op, 2)
			require.True(t, op.Status.Attempts[0].FailedOnly == tc.failedOnly)
			request := s.child(t, users).Status.Request
			require.Equal(t, "bob", request.By)
			require.Equal(t, "1", request.StepSession)
			require.Equal(t, tc.failedOnly, s.child(t, orders).Status.Request == nil)
			s.look(t, op, 2)
			require.Equal(t, "Pending", stand(op)["users"], "how it ended before is not how it ends now")

			s.round(t, op, 6)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %+v", op.Status.Message, op.Status.Workflows)
			require.Equal(t, was, s.child(t, users).UID, "in place")
			require.Equal(t, "bob", s.child(t, users).Status.Attempts[0].By)
			require.Equal(t, "ann", s.child(t, users).Spec.Invoker.User)
			require.Equal(t, &v2alpha1.OperationInvoker{User: "bob", Groups: []string{"crew"}}, s.child(t, users).CurrentInvoker(), "it acts as its parent does")
			require.Len(t, s.child(t, orders).Status.Workflows[0].Steps[0].Attempts, tc.runs)
		})
	}
}

func TestAStopBeforeChildrenAreOnRecordRunsNoneTwice(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", saveDatabases))
	op := s.begin(t)
	s.look(t, s.child(t, orders), 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, s.child(t, orders).Status.Phase)
	// What KubeVela knew before that look.
	op.Status.Workflows[0] = v2alpha1.OperationWorkflowStatus{Cluster: localCluster}
	require.NoError(t, s.Client.Status().Update(context.Background(), op))
	s.round(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, 1, s.wrote("saved-orders"))
	require.Empty(t, s.child(t, orders).Status.Attempts)
}

func TestAChildDeletedEarlyCountsAsCancelled(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", saveDatabases))
	op := s.begin(t)
	require.NoError(t, s.Client.Delete(context.Background(), s.child(t, users)))
	s.look(t, op, 1)
	require.Equal(t, "Cancelled", stand(op)["users"])
	require.Nil(t, s.child(t, users), "nobody starts it again")
}

func TestANameThatIsTakenGetsAnother(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", saveDatabases))
	require.NoError(t, s.Client.Create(context.Background(), &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: orders}}))
	op := s.begin(t)
	require.Len(t, s.children(t), 3)
	for _, c := range op.Status.Workflows[0].Children {
		if c.Component == "orders" {
			require.NotEqual(t, orders, c.Name)
			require.NotNil(t, s.child(t, c.Name))
		}
	}
	require.Empty(t, s.child(t, orders).OwnerReferences)
}

func TestAChildIsKeptUntilItsParentHasItOnRecord(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", `{"selector":{"componentType":"db"},"template":"save","retention":{"ttlSecondsAfterFinished":1}}`))
	op := s.begin(t)
	s.ends(t, orders, v2alpha1.OperationPhaseSucceeded, "")
	child := s.child(t, orders)
	child.Status.CompletionTime = &metav1.Time{Time: time.Now().Add(-time.Minute)}
	require.NoError(t, s.Client.Status().Update(context.Background(), child))
	res := s.look(t, child, 1)
	require.Equal(t, childRequeue, res.RequeueAfter)
	require.NotNil(t, s.child(t, orders))
	s.look(t, op, 1)
	s.look(t, child, 2)
	require.Nil(t, s.child(t, orders))
	s.look(t, op, 1)
	require.Equal(t, "Succeeded", stand(op)["orders"], "what it came to outlives it")
}

func TestTheParentsApprovalIsForItsChildren(t *testing.T) {
	risky := func(direct bool) *store {
		return newStore(t, func(_, save *v2alpha1.OperationTemplate) {
			save.Spec.RequireDirectGrant = direct
			approvedBefore("")(save)
		}, dispatchStep("save", saveDatabases))
	}
	s := risky(false)
	op := s.begin(t)
	s.look(t, op, 1)
	require.True(t, op.AwaitsApproval(), "what a child would ask for, its parent asks for")
	require.Empty(t, s.children(t))
	s.request(t, op, "bob", v2alpha1.OperationActionApprove, false)
	s.round(t, op, 6)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)

	s = risky(true)
	op = s.begin(t)
	s.round(t, op, 3)
	require.True(t, s.child(t, orders).AwaitsApproval(), "one that takes a grant of its own is approved on its own")
	require.False(t, op.AwaitsApproval())
}

func TestWhatOfAChildWakesItsParent(t *testing.T) {
	was := &v2alpha1.Operation{Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning}}
	is := was.DeepCopy()
	is.Status.Conditions = []metav1.Condition{{Type: "Ready"}}
	require.False(t, childMoved(event.UpdateEvent{ObjectOld: was, ObjectNew: is}))
	is.Status.Phase = v2alpha1.OperationPhaseFailed
	require.True(t, childMoved(event.UpdateEvent{ObjectOld: was, ObjectNew: is}))
}

func TestRunsAreToldApartByTheirRestarts(t *testing.T) {
	op := &v2alpha1.Operation{}
	require.Equal(t, "0", runOf(op, "a"))
	restart := v2alpha1.OperationAttempt{Action: v2alpha1.OperationActionRestart}
	inB, refused := restart, restart
	inB.Cluster, refused.Refused = "b", "no"
	op.Status.Attempts = []v2alpha1.OperationAttempt{{Action: v2alpha1.OperationActionSuspend}, restart, inB, refused}
	require.Equal(t, "2", runOf(op, "a"))
	require.Equal(t, "3", runOf(op, "b"))
	// The same restart, once older attempts are dropped.
	op.Status.Attempts, op.Status.DroppedAttempts = op.Status.Attempts[1:], 1
	require.Equal(t, "2", runOf(op, "a"))
	op.Status.Attempts, op.Status.DroppedAttempts = nil, 4
	require.True(t, ranFor(&v2alpha1.Operation{}, runOf(op, "a")), "nothing runs twice for want of a record")
}

func TestWhatAnEarlierRunLeft(t *testing.T) {
	what := &opoperation.DispatchProperties{Template: "save"}
	for name, tc := range map[string]struct {
		change func(child *v2alpha1.Operation)
		check  func(s *store, c *v2alpha1.OperationChild)
	}{
		"one still going is waited for": {
			change: func(*v2alpha1.Operation) {},
			check: func(s *store, c *v2alpha1.OperationChild) {
				require.Equal(t, v2alpha1.OperationChild{Name: orders, Step: "save", Template: "save", Component: "orders", Cluster: localCluster}, *c)
				require.Nil(t, s.child(t, orders).Status.Request)
			},
		},
		"one that is to be otherwise goes": {
			change: func(child *v2alpha1.Operation) {
				child.Status.Phase, child.Spec.Parameters = v2alpha1.OperationPhaseFailed, &runtime.RawExtension{Raw: []byte(`{"days":9}`)}
			},
			check: func(s *store, _ *v2alpha1.OperationChild) { require.Nil(t, s.child(t, orders)) },
		},
		"another step's of the same name stays": {
			change: func(child *v2alpha1.Operation) { child.Annotations[v2alpha1.AnnotationOperationStep] = "other" },
			check: func(s *store, c *v2alpha1.OperationChild) {
				require.NotEqual(t, orders, c.Name)
				require.NotNil(t, s.child(t, c.Name))
				require.NotNil(t, s.child(t, orders))
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t, nil, dispatchStep("save", saveDatabases))
			op, ctx := s.begin(t), context.Background()
			child := s.child(t, orders)
			tc.change(child)
			require.NoError(t, s.Client.Update(ctx, child.DeepCopy()))
			r := &Reconciler{Client: s.Client, APIReader: s.Client}
			d := &dispatcher{Reconciler: r, ctx: ctx, op: op, ws: &op.Status.Workflows[0]}
			c := v2alpha1.OperationChild{Name: orders, Step: "save", Template: "save", Component: "orders", Cluster: localCluster}
			live, err := r.children(ctx, op)
			require.NoError(t, err)
			live[orders].Status.Phase = child.Status.Phase
			require.NoError(t, d.bringOn(&c, what, live, "1"))
			tc.check(s, &c)
		})
	}
	require.True(t, ranFor(&v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{v2alpha1.AnnotationOperationStepSession: "0"}}}, ""), "with no record of which run this is, nothing runs twice")
}

func TestAnOlderOperationsChildrenAreNotOnes(t *testing.T) {
	s := newStore(t, nil, dispatchStep("save", saveDatabases))
	op := s.begin(t)
	older := s.child(t, orders).DeepCopy()
	older.Name, older.UID, older.ResourceVersion, older.OwnerReferences[0].UID = "older", "older", "", "nightly-before"
	require.NoError(t, s.Client.Create(context.Background(), older))
	s.ends(t, orders, v2alpha1.OperationPhaseSucceeded, "")
	s.ends(t, users, v2alpha1.OperationPhaseSucceeded, "")
	s.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase)
	require.Nil(t, s.child(t, "older").Status.Request)
}

func TestTwoWorkflowsActingOnOneClusterNameTheirChildrenApart(t *testing.T) {
	d := &dispatcher{op: &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "nightly"}}, ws: &v2alpha1.OperationWorkflowStatus{Cluster: "a"}}
	name, _ := d.names("save", "db", "a")
	require.Equal(t, "nightly-save-db-a", name)
	name, _ = d.names("save", "db", "b")
	require.Equal(t, "nightly-save-db-b-from-a", name)
}

func TestWhyAWorkflowFailed(t *testing.T) {
	failed := func(name, message string) workflowv1alpha1.StepStatus {
		return workflowv1alpha1.StepStatus{Name: name, Phase: workflowv1alpha1.WorkflowStepPhaseFailed, Message: message}
	}
	group := v2alpha1.OperationWorkflowStepStatus{StepStatus: failed("group", "")}
	group.SubStepsStatus = append(group.SubStepsStatus, workflowv1alpha1.StepStatus{Name: "first", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded}, failed("second", "boom"))
	passed := v2alpha1.OperationWorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "passed", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded, Message: "fine"}}
	for want, ws := range map[string]*v2alpha1.OperationWorkflowStatus{
		"gone":                     {Message: "gone", Steps: []v2alpha1.OperationWorkflowStepStatus{group}},
		"step second failed: boom": {Steps: []v2alpha1.OperationWorkflowStepStatus{passed, group}},
		"step save failed":         {Steps: []v2alpha1.OperationWorkflowStepStatus{{StepStatus: failed("save", "")}, group}},
		"":                         {Steps: []v2alpha1.OperationWorkflowStepStatus{passed}},
	} {
		require.Equal(t, want, whyFailed(ws))
	}
}

func TestAChildStartedByARestartIsForWhoeverMadeIt(t *testing.T) {
	parent := runBy("ann", localCluster)
	parent.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "store"}
	parent.Status.Restarted = &v2alpha1.OperationRestarted{OperationInvoker: v2alpha1.OperationInvoker{User: "bob"}}
	child, err := opoperation.NewChild(parent, &opoperation.DispatchProperties{Template: "save"}, v2alpha1.OperationChild{Name: "c", Component: "users", Cluster: localCluster}, "1")
	require.NoError(t, err)
	require.Equal(t, "bob", child.Spec.Invoker.User)
}

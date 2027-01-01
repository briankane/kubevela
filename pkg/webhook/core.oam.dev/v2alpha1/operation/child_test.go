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
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// dispatches is a step that dispatches template to payments' databases, in cluster unless it is "".
func dispatches(template, cluster string) oamv1alpha1.WorkflowStep {
	raw, _ := json.Marshal(map[string]interface{}{"selector": map[string]interface{}{"componentType": "postgres"}, "template": template, "cluster": cluster})
	return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "to-" + template, Type: oamoperation.DispatchStepType, Properties: &runtime.RawExtension{Raw: raw}}}
}

func scoped(name string, scope v2alpha1.OperationAttachScope, steps ...oamv1alpha1.WorkflowStep) *v2alpha1.OperationTemplate {
	t := newTemplate("vela-system", steps...)
	t.Name, t.Spec.Attach.Scope = name, scope
	return t
}

func taken(t *v2alpha1.OperationTemplate) *v2alpha1.OperationTemplateSnapshot {
	return &v2alpha1.OperationTemplateSnapshot{Namespace: t.Namespace, Name: t.Name, Spec: t.Spec}
}

// above is an Operation alice started against payments, running in the hub, which may dispatch backup.
func above(name string) *v2alpha1.Operation {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: name, UID: "above"}}
	op.Spec = v2alpha1.OperationSpec{Template: "failover", Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "payments"},
		Invoker: &v2alpha1.OperationInvoker{User: "alice", Groups: []string{"payments-oncall"}}, Clusters: []string{"local"}}
	op.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning,
		Template:       taken(scoped("failover", v2alpha1.OperationAttachScopeApplication, dispatches("backup", ""))),
		ChildTemplates: []v2alpha1.OperationTemplateSnapshot{*taken(scoped("backup", v2alpha1.OperationAttachScopeComponent))}}
	return op
}

// below is the child parent's step starts for payments' component in cluster, as the mutating webhook leaves it.
func below(t *testing.T, parent *v2alpha1.Operation, component, cluster string) *v2alpha1.Operation {
	op, err := oamoperation.NewChild(parent, &oamoperation.DispatchProperties{Template: "backup"},
		v2alpha1.OperationChild{Name: parent.Name + "-" + component, Step: "to-backup", Component: component, Cluster: cluster}, "session")
	require.NoError(t, err)
	op.Labels[v2alpha1.LabelOperationDepth] = "1"
	return op
}

func created(who string, op *v2alpha1.Operation) admission.Request {
	raw, _ := json.Marshal(op)
	return admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Create, Namespace: op.Namespace, Name: op.Name,
		UserInfo: authnv1.UserInfo{Username: who, Groups: []string{"payments-oncall"}}, Object: runtime.RawExtension{Raw: raw}}}
}

func childHub(t *testing.T, objs ...client.Object) client.Client {
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1alpha1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	require.NoError(t, accessv1alpha1.AddToScheme(s))
	require.NoError(t, configv1alpha1.AddToScheme(s))
	return fake.NewClientBuilder().WithScheme(s).WithObjects(append(objs, payments(), dispatched("local", "prod-eu"))...).Build()
}

func enforced(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
}

func TestAChildIsHeldToWhatItsParentTook(t *testing.T) {
	enforced(t)
	onEU := map[string]bool{"operate virtualclusters/prod-eu in payments-prod": true}
	for name, tc := range map[string]struct {
		who string
		// change is made to the parent and the child, which is of db in cluster.
		cluster string
		change  func(parent, child *v2alpha1.Operation)
		may     map[string]bool
		refused string
	}{
		"as its parent has it":   {},
		"by anyone but KubeVela": {who: "alice", refused: "only KubeVela writes what says that another Operation dispatched this one"},
		"by anyone else, with the labels alone": {who: "alice", change: func(_, c *v2alpha1.Operation) { c.OwnerReferences = nil },
			refused: "only KubeVela writes what says that another Operation dispatched this one"},
		"by anyone else, with the owner alone": {who: "alice", change: func(_, c *v2alpha1.Operation) { c.Labels, c.Annotations = nil, nil },
			refused: "only KubeVela writes what says that another Operation dispatched this one"},
		"with no parent":              {change: func(_, c *v2alpha1.Operation) { c.OwnerReferences = nil }, refused: "the Operation that dispatched it is not there"},
		"of another of the same name": {change: func(_, c *v2alpha1.Operation) { c.OwnerReferences[0].UID = "older" }, refused: "the Operation that dispatched it is not there"},
		"of one that is over":         {change: func(p, _ *v2alpha1.Operation) { p.Status.Phase = v2alpha1.OperationPhaseFailed }, refused: "Operation run is over"},
		"labelled as another's":       {change: func(_, c *v2alpha1.Operation) { c.Labels[v2alpha1.LabelOperationParent] = "other" }, refused: "it is not Operation run's"},
		"that says it is less deep":   {change: func(p, _ *v2alpha1.Operation) { p.Labels = map[string]string{v2alpha1.LabelOperationDepth: "1"} }, refused: "mutating webhook did not record it"},
		"too deep": {change: func(p, c *v2alpha1.Operation) {
			p.Labels, c.Labels[v2alpha1.LabelOperationDepth] = map[string]string{v2alpha1.LabelOperationDepth: "3"}, "4"
		}, refused: "it would have 4 Operations above it, and this hub allows 3"},
		"for whoever restarted its parent": {change: func(p, c *v2alpha1.Operation) {
			c.Spec.Invoker = &v2alpha1.OperationInvoker{User: "bob"}
			p.Status.Restarted = &v2alpha1.OperationRestarted{OperationInvoker: *c.Spec.Invoker}
		}},
		"for whoever its parent was for before that": {change: func(p, _ *v2alpha1.Operation) {
			p.Status.Restarted = &v2alpha1.OperationRestarted{OperationInvoker: v2alpha1.OperationInvoker{User: "bob"}}
		}, refused: "spec.invoker: Forbidden"},
		"for someone else":       {change: func(_, c *v2alpha1.Operation) { c.Spec.Invoker.User = "bob" }, refused: "spec.invoker: Forbidden"},
		"with more groups":       {change: func(_, c *v2alpha1.Operation) { c.Spec.Invoker.Groups = append(c.Spec.Invoker.Groups, "admins") }, refused: "spec.invoker: Forbidden"},
		"in another Application": {change: func(_, c *v2alpha1.Operation) { c.Spec.Target.Application = "billing" }, refused: "it is not in the Application Operation run runs against"},
		"of a template it did not take": {change: func(p, _ *v2alpha1.Operation) { p.Status.ChildTemplates = nil },
			refused: "Operation run did not take OperationTemplate backup when it started"},
		"in a cluster its parent does not run in": {cluster: "prod-eu", may: onEU},
		"in one its invoker may not operate on":   {cluster: "prod-eu", refused: "alice may not operate on cluster prod-eu for payments-prod"},
		"where its component is not":              {cluster: "prod-us", may: map[string]bool{"operate virtualclusters/prod-us in payments-prod": true}, refused: "is not in cluster prod-us"},
		"of a type the template does not take": {change: func(p, _ *v2alpha1.Operation) {
			p.Status.ChildTemplates[0].Spec.Attach.AllowedComponentTypes = []string{"webservice"}
		}, refused: `does not allow component type "postgres"`},
		"on the component its parent has": {change: func(p, _ *v2alpha1.Operation) {
			p.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}
		}, refused: "Operation run, which this one is part of, holds it until it is over"},
		"on the component its parent runs against without holding it": {change: func(p, _ *v2alpha1.Operation) {
			p.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}
			p.Status.Template.Spec.Concurrency = v2alpha1.OperationConcurrencyAllow
		}},
	} {
		t.Run(name, func(t *testing.T) {
			parent, cluster, who := above("run"), "local", vela
			if tc.cluster != "" {
				cluster = tc.cluster
			}
			if tc.who != "" {
				who = tc.who
			}
			child := below(t, parent, "db", cluster)
			if tc.change != nil {
				tc.change(parent, child)
			}
			hub := childHub(t, parent)
			g := &grants{allow: tc.may}
			resp := (&Validator{Client: hub, Live: hub, Decider: g, Self: &Self{name: vela}}).Handle(context.Background(), created(who, child))
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
			} else {
				require.False(t, resp.Allowed)
				require.Contains(t, resp.Result.Message, tc.refused)
			}
			for _, asked := range g.asked {
				require.Contains(t, asked, "alice: operate virtualclusters/", "the rest was asked when the parent was created")
			}
		})
	}
}

func TestAChildMayRunOnAnApplicationThatIsBeingDeleted(t *testing.T) {
	enforced(t)
	ctx, parent := context.Background(), above("run")
	hub := childHub(t, parent)
	app := payments()
	require.NoError(t, hub.Get(ctx, client.ObjectKeyFromObject(app), app))
	app.SetFinalizers([]string{oam.FinalizerResourceTracker})
	require.NoError(t, hub.Update(ctx, app))
	require.NoError(t, hub.Delete(ctx, app))
	resp := (&Validator{Client: hub, Live: hub, Decider: &grants{}, Self: &Self{name: vela}}).Handle(ctx, created(vela, below(t, parent, "db", "local")))
	require.True(t, resp.Allowed, resp.Result)
}

func TestAChildMayNotWaitForItsGrandparent(t *testing.T) {
	enforced(t)
	top := above("top")
	top.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}
	middle := above("middle")
	middle.UID = "middle"
	middle.OwnerReferences = below(t, top, "web", "local").OwnerReferences
	middle.Labels = map[string]string{v2alpha1.LabelOperationDepth: "1"}
	middle.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "web"}
	child := below(t, middle, "db", "local")
	child.Labels[v2alpha1.LabelOperationDepth] = "2"
	hub := childHub(t, top, middle)
	resp := (&Validator{Client: hub, Live: hub, Decider: &grants{}, Self: &Self{name: vela}}).Handle(context.Background(), created(vela, child))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "Operation top, which this one is part of, holds it")
}

func TestTheWebhookSaysHowDeepAChildIs(t *testing.T) {
	parent := above("run")
	parent.Labels = map[string]string{v2alpha1.LabelOperationDepth: "1"}
	child := below(t, parent, "db", "local")
	// Whatever it says, its parent is what counts.
	child.Labels[v2alpha1.LabelOperationDepth] = "0"
	hub := childHub(t, parent)
	resp := Stamper{Client: hub, Live: hub, Self: &Self{name: vela}}.Handle(context.Background(), created(vela, child))
	require.True(t, resp.Allowed, resp.Result)
	require.Len(t, resp.Patches, 1)
	require.Equal(t, "2", resp.Patches[0].Value)
	require.Equal(t, "/metadata/labels/operation.oam.dev~1depth", resp.Patches[0].Path)
	resp = Stamper{Client: hub, Live: hub, Self: &Self{name: vela}}.Handle(context.Background(), created("alice", child))
	require.Empty(t, resp.Patches, "the validating webhook refuses it")
}

func TestNobodyElseChangesWhoseChildAnOperationIs(t *testing.T) {
	was := below(t, above("run"), "db", "local")
	update := func(who string, change func(*v2alpha1.Operation)) admission.Response {
		is := was.DeepCopy()
		change(is)
		req := created(who, is)
		req.Operation, req.OldObject = admissionv1.Update, created(who, was).Object
		return (&Validator{Self: &Self{name: vela}}).Handle(context.Background(), req)
	}
	for name, change := range map[string]func(*v2alpha1.Operation){
		"parent":  func(o *v2alpha1.Operation) { o.Labels[v2alpha1.LabelOperationParent] = "other" },
		"depth":   func(o *v2alpha1.Operation) { delete(o.Labels, v2alpha1.LabelOperationDepth) },
		"session": func(o *v2alpha1.Operation) { o.Annotations[v2alpha1.AnnotationOperationStepSession] = "x" },
		"owner":   func(o *v2alpha1.Operation) { o.OwnerReferences = nil },
	} {
		require.False(t, update("alice", change).Allowed, name)
		require.True(t, update(vela, change).Allowed, name)
	}
	require.True(t, update("alice", func(o *v2alpha1.Operation) { o.Labels["team"] = "a" }).Allowed)
}

func TestAnInvokerIsAskedAboutAllAnOperationMayDispatch(t *testing.T) {
	enforced(t)
	direct := scoped("direct", v2alpha1.OperationAttachScopeComponent)
	direct.Spec.RequireDirectGrant = true
	wipe := step("wipe", "noop")
	wipe.Meta = &oamv1alpha1.WorkflowStepMeta{Impact: oamv1alpha1.StepImpactIrreversible}
	app := v2alpha1.OperationAttachScopeApplication
	hub := childHub(t, direct, scoped("backup", v2alpha1.OperationAttachScopeComponent), scoped("wipe", v2alpha1.OperationAttachScopeComponent, wipe),
		scoped("nested", v2alpha1.OperationAttachScopeComponent, dispatches("direct", "prod-eu")),
		scoped("to-backup", app, dispatches("backup", "")), scoped("to-wipe", app, dispatches("wipe", "")), scoped("to-nested", app, dispatches("nested", "")),
		scoped("to-nothing", app, dispatches("nothing", "")))
	base := map[string]bool{"operate applications/payments in payments-prod": true, "operate virtualclusters/local in payments-prod": true}
	run := func(tmpl string, more ...string) admission.Response {
		may := maps.Clone(base)
		may["invoke operationtemplates/vela-system."+tmpl+" in payments-prod"] = true
		for _, m := range more {
			may[m+" in payments-prod"] = true
		}
		return (&Validator{Client: hub, Live: hub, Decider: &grants{allow: may}}).Handle(context.Background(), request(map[string]interface{}{
			"template": tmpl, "target": map[string]interface{}{"kind": "Application", "name": "payments"}}))
	}
	require.True(t, run("to-backup").Allowed, "a grant on the template covers what it dispatches")

	resp := run("to-wipe")
	require.False(t, resp.Allowed, "one wrapping an irreversible template is irreversible")
	require.True(t, run("to-wipe", "operate-irreversible applications/payments").Allowed)

	resp = run("to-nested")
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "it dispatches OperationTemplate vela-system/direct, which takes a grant of its own")
	require.Contains(t, resp.Result.Message, "its step to-direct runs in cluster prod-eu, and alice may not operate on it for payments-prod")
	require.True(t, run("to-nested", "invoke operationtemplates/vela-system.direct", "operate virtualclusters/prod-eu").Allowed)

	resp = run("to-nothing")
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "OperationTemplate vela-system/to-nothing cannot run: step to-nothing dispatches OperationTemplate nothing")

	t.Run("each on its own, where the hub says so", func(t *testing.T) {
		oamoperation.RequireDirectGrant = true
		t.Cleanup(func() { oamoperation.RequireDirectGrant = false })
		require.False(t, run("to-backup").Allowed)
		require.True(t, run("to-backup", "invoke operationtemplates/vela-system.backup").Allowed)
	})
}

func TestAnInvokerIsAskedAboutTheClusterTheirParametersName(t *testing.T) {
	enforced(t)
	tmpl := scoped("failover", v2alpha1.OperationAttachScopeApplication, dispatches("backup", "$(context.operationParams.to)"))
	tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: `parameter: {to: *"prod-us" | string}`}
	hub := childHub(t, tmpl, scoped("backup", v2alpha1.OperationAttachScopeComponent))
	run := func(params map[string]interface{}, clusters ...string) admission.Response {
		may := map[string]bool{"operate applications/payments in payments-prod": true, "invoke operationtemplates/vela-system.failover in payments-prod": true}
		for _, c := range append(clusters, "local") {
			may["operate virtualclusters/"+c+" in payments-prod"] = true
		}
		return (&Validator{Client: hub, Live: hub, Decider: &grants{allow: may}}).Handle(context.Background(), request(map[string]interface{}{
			"template": "failover", "parameters": params, "target": map[string]interface{}{"kind": "Application", "name": "payments"}}))
	}
	resp := run(map[string]interface{}{"to": "prod-eu"}, "prod-us")
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "its step to-backup runs in cluster prod-eu, and alice may not operate on it for payments-prod")
	require.True(t, run(map[string]interface{}{"to": "prod-eu"}, "prod-eu").Allowed)

	resp = run(nil, "prod-eu")
	require.False(t, resp.Allowed, "the default is a cluster too")
	require.Contains(t, resp.Result.Message, "runs in cluster prod-us")
	require.True(t, run(nil, "prod-us").Allowed)
}

func TestOnlyKubeVelaRestartsAChildForItsParent(t *testing.T) {
	enforced(t)
	now := metav1.Now().Rfc3339Copy()
	st := v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed}
	is := st
	is.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, By: "ann", Time: &now, StepSession: "s", Invoker: &v2alpha1.OperationInvoker{User: "ann"}}
	resp := (&Validator{Decider: everything{}, Self: &Self{name: vela}}).Handle(context.Background(), statusWrite("ann", st, is))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "status.request.stepSession: Forbidden")
}

func TestAskingOfAChildThatHasNotStarted(t *testing.T) {
	enforced(t)
	parent := above("run")
	child := below(t, parent, "db", "local")
	// The template there now is not the one it will run.
	hub := childHub(t, parent, scoped("backup", v2alpha1.OperationAttachScopeComponent, dispatches("nothing", "")))
	now := metav1.Now().Rfc3339Copy()
	asks := child.DeepCopy()
	asks.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: "ann", Time: &now}
	req := created("ann", asks)
	req.Operation, req.SubResource, req.OldObject = admissionv1.Update, "status", created("ann", child).Object
	ask := func(hub client.Client) admission.Response {
		return (&Validator{Client: hub, Live: hub, Decider: everything{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
	}
	resp := ask(hub)
	require.True(t, resp.Allowed, resp.Result)
	parent.Status.ChildTemplates = nil
	require.NoError(t, hub.Update(context.Background(), parent))
	require.False(t, ask(hub).Allowed)
}

func TestAnAuthorAnswersForWhatTheirTemplateDispatches(t *testing.T) {
	enforced(t)
	wipe := step("wipe", "noop")
	wipe.Meta = &oamv1alpha1.WorkflowStepMeta{Impact: oamv1alpha1.StepImpactIrreversible}
	component := v2alpha1.OperationAttachScopeComponent
	objs := []client.Object{scoped("backup", component), scoped("wipe", component, wipe), scoped("whole", v2alpha1.OperationAttachScopeApplication),
		scoped("broken", component, dispatches("nothing", "")),
		stepDefinition("vela-system", oamoperation.DispatchStepType, map[string]string{"scope.oam.dev/operation": "true"})}
	back := newTemplate("team", dispatches("back", ""))
	back.Name, back.Spec.Attach.Scope = "forth", component
	objs = append(objs, back)
	told := dispatches("wipe", "")
	told.Meta = &oamv1alpha1.WorkflowStepMeta{Impact: oamv1alpha1.StepImpactIrreversible}
	bad := dispatches("backup", "")
	bad.Properties = &runtime.RawExtension{Raw: []byte(`{"template":"backup"}`)}
	group := step("all", "step-group")
	group.SubSteps = []oamv1alpha1.WorkflowStepBase{dispatches("wipe", "").WorkflowStepBase}
	all := []string{"backup", "wipe", "broken", "whole"}
	for name, tc := range map[string]struct {
		step    oamv1alpha1.WorkflowStep
		called  string
		may     []string
		refused string
		warned  string
	}{
		"one they may invoke":             {step: dispatches("backup", ""), may: all},
		"one they may not":                {step: dispatches("backup", ""), refused: "spec.workflow.steps[0].properties: Forbidden: step to-backup dispatches OperationTemplate vela-system/backup, and ann may not invoke it"},
		"nor in a group":                  {step: group, refused: "spec.workflow.steps[0].subSteps[0].properties: Forbidden"},
		"one that is not there":           {step: dispatches("nothing", ""), may: all, refused: "there is none in team or vela-system"},
		"one that cannot run":             {step: dispatches("broken", ""), may: all, refused: "step to-nothing dispatches OperationTemplate nothing"},
		"one for whole Applications":      {step: dispatches("whole", ""), may: all, refused: "whose scope is Application"},
		"itself":                          {step: dispatches("self", ""), called: "self", may: all, refused: "dispatches this same template, which would never end"},
		"itself, as its crate has it":     {step: dispatches("kit/v1/self", ""), called: "kit-v1-self", may: all, refused: "dispatches this same template, which would never end"},
		"itself, through another":         {step: dispatches("forth", ""), called: "back", may: all, refused: "dispatches"},
		"a step that is not right":        {step: bad, may: all, refused: "selector needs a componentType or matchLabels"},
		"an irreversible one, unsaid":     {step: dispatches("wipe", ""), may: all, warned: "step to-wipe dispatches OperationTemplate wipe, which has an Irreversible step"},
		"an irreversible one, as it says": {step: told, may: all},
	} {
		t.Run(name, func(t *testing.T) {
			tmpl := newTemplate("team", tc.step)
			tmpl.Name = "mine"
			if tc.called != "" {
				tmpl.Name = tc.called
			}
			may := map[string]bool{}
			for _, m := range tc.may {
				may["invoke operationtemplates/vela-system."+m+" in team"] = true
			}
			hub := authorClient(t, map[string]bool{"get workflowstepdefinitions/dispatch-operations in vela-system": true}, objs...)
			resp := (&TemplateValidator{Client: hub, Decider: &grants{allow: may}}).Handle(context.Background(), templateRequest(t, tmpl, nil))
			if tc.refused != "" {
				require.False(t, resp.Allowed)
				require.Contains(t, resp.Result.Message, tc.refused)
				return
			}
			require.True(t, resp.Allowed, resp.Result)
			if tc.warned == "" {
				require.Empty(t, resp.Warnings)
			} else {
				require.Len(t, resp.Warnings, 1)
				require.Contains(t, resp.Warnings[0], tc.warned)
			}
		})
	}
}

func TestWhoeverChangedTheTypeApprovesNothingTheMigrationDispatches(t *testing.T) {
	enforced(t)
	migration := above("run")
	migration.Spec.Invoker.User = vela
	migration.Spec.Migration = &v2alpha1.OperationMove{From: "mysql", To: "postgres", Revision: "payments-v1", ChangedBy: "ann"}
	child := below(t, migration, "db", "local")
	child.UID = "child"
	grandchild := child.DeepCopy()
	grandchild.Name, grandchild.UID = "run-db-db", "grandchild"
	grandchild.OwnerReferences[0].Name, grandchild.OwnerReferences[0].UID = child.Name, child.UID
	asks := func(action v2alpha1.OperationAction, op *v2alpha1.Operation, who string, objs ...client.Object) string {
		was, now := op.DeepCopy(), metav1.Now().Rfc3339Copy()
		was.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended, Template: taken(scoped("backup", v2alpha1.OperationAttachScopeComponent)),
			Approval: &v2alpha1.OperationApprovalStatus{Needed: 1, WaitingFor: []v2alpha1.OperationStepRef{{Cluster: "local", Step: "wipe"}}}}
		is := was.DeepCopy()
		is.Status.Request = &v2alpha1.OperationRequest{Action: action, By: who, Time: &now}
		req := created(who, is)
		req.Operation, req.SubResource, req.OldObject = admissionv1.Update, "status", created(who, was).Object
		hub := childHub(t, objs...)
		resp := (&Validator{Client: hub, Live: hub, Decider: everything{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
		if resp.Allowed {
			return ""
		}
		return resp.Result.Message
	}
	for _, op := range []*v2alpha1.Operation{child, grandchild} {
		require.Contains(t, asks(v2alpha1.OperationActionApprove, op, "ann", migration, child), "is part of run, which migrates the component because ann changed its type")
		require.Empty(t, asks(v2alpha1.OperationActionApprove, op, "bob", migration, child))
	}
	require.Contains(t, asks(v2alpha1.OperationActionApprove, child, "bob"), "the Operation that dispatched run-db is gone")
	require.Empty(t, asks(v2alpha1.OperationActionTerminate, child, "ann", migration))
	migration.Spec.Migration = nil
	require.Empty(t, asks(v2alpha1.OperationActionApprove, child, "ann", migration))

	removal := migration.DeepCopy()
	removal.Spec.Migration, removal.Spec.Removal = nil, &v2alpha1.OperationRemoved{UID: "u", Namespace: "payments-prod", RemovedBy: &v2alpha1.OperationRemovedBy{User: "ann"}}
	for _, op := range []*v2alpha1.Operation{child, grandchild} {
		require.Contains(t, asks(v2alpha1.OperationActionApprove, op, "ann", removal, child), "is part of run, which removes what was removed by ann, so somebody else must approve it")
		require.Empty(t, asks(v2alpha1.OperationActionApprove, op, "bob", removal, child))
	}
}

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
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func dispatching(name, properties string) oamv1alpha1.WorkflowStep {
	return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: DispatchStepType, Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
}

func to(template string) oamv1alpha1.WorkflowStep {
	return dispatching("to-"+template, `{"selector":{"componentType":"db"},"template":"`+template+`"}`)
}

func plain(typ string) oamv1alpha1.WorkflowStep {
	return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: typ, Type: typ}}
}

func templateIn(ns, name string, steps ...oamv1alpha1.WorkflowStep) *v2alpha1.OperationTemplate {
	t := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
	t.Spec.Attach.Scope = v2alpha1.OperationAttachScopeComponent
	t.Spec.Workflow.Steps = steps
	return t
}

func TestWhatADispatchStepMaySay(t *testing.T) {
	declared := &v2alpha1.OperationTemplateParameters{CUE: "parameter: {region: string, note?: string}"}
	for name, tc := range map[string]struct {
		properties string
		scope      v2alpha1.OperationAttachScope
		err        string
	}{
		"a type":                            {properties: `{"selector":{"componentType":"db"},"template":"backup"}`},
		"labels":                            {properties: `{"selector":{"matchLabels":{"role":"replica"}},"template":"backup"}`},
		"a threshold":                       {properties: `{"selector":{"componentType":"db"},"template":"backup","onChildFailure":{"threshold":2}}`},
		"parameters given and inherited":    {properties: `{"selector":{"componentType":"db"},"template":"backup","parameters":{"days":3},"inheritParameters":["region","note"]}`},
		"from a component":                  {properties: `{"selector":{"componentType":"db"},"template":"backup"}`, scope: v2alpha1.OperationAttachScopeComponent},
		"no template":                       {properties: `{"selector":{"componentType":"db"}}`, err: "template must be written in the step"},
		"nothing selected by":               {properties: `{"selector":{},"template":"backup"}`, err: "selector needs a componentType or matchLabels"},
		"an unknown policy":                 {properties: `{"selector":{"componentType":"db"},"template":"backup","onChildFailure":"ignore"}`, err: `onChildFailure is continue, failFast or {threshold: <n>}, not "ignore"`},
		"a threshold of none":               {properties: `{"selector":{"componentType":"db"},"template":"backup","onChildFailure":{"threshold":0}}`},
		"a threshold below none":            {properties: `{"selector":{"componentType":"db"},"template":"backup","onChildFailure":{"threshold":-1}}`, err: "threshold must be 0 or more, not -1"},
		"an unknown onMissing":              {properties: `{"selector":{"componentType":"db"},"template":"backup","onMissing":"Ignore"}`, err: `onMissing is Fail or Skip, not "Ignore"`},
		"a parameter the parent has not":    {properties: `{"selector":{"componentType":"db"},"template":"backup","inheritParameters":["regoin"]}`, err: "inheritParameters: this template declares no parameter regoin"},
		"one given as well as inherited":    {properties: `{"selector":{"componentType":"db"},"template":"backup","parameters":{"region":"a"},"inheritParameters":["region"]}`, err: "region is both in parameters and in inheritParameters"},
		"a template that targets nothing":   {properties: `{"selector":{"componentType":"db"},"template":"backup"}`, scope: v2alpha1.OperationAttachScopeNone, err: "a template of scope None has no components to dispatch to"},
		"a template that targets a cluster": {properties: `{"selector":{"componentType":"db"},"template":"backup"}`, scope: v2alpha1.OperationAttachScopeCluster, err: "a cluster has no components of its own to dispatch to"},
	} {
		t.Run(name, func(t *testing.T) {
			spec := &v2alpha1.OperationTemplateSpec{Parameters: declared}
			spec.Attach.Scope = tc.scope
			if tc.scope == "" {
				spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication
			}
			// The second is inside a group, which is no way around it.
			group := plain("step-group")
			group.SubSteps = []oamv1alpha1.WorkflowStepBase{dispatching("inner", tc.properties).WorkflowStepBase}
			for _, step := range []oamv1alpha1.WorkflowStep{dispatching("outer", tc.properties), group} {
				spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{plain("note"), step}
				err := CheckDispatches(spec)
				if tc.err == "" {
					require.NoError(t, err)
					continue
				}
				require.ErrorContains(t, err, tc.err)
				require.ErrorAs(t, err, new(*DispatchError))
			}
		})
	}
}

func hubOf(t *testing.T, objs ...client.Object) client.Client {
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	return fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).Build()
}

func namesOf(templates []*v2alpha1.OperationTemplate) []string {
	var out []string
	for _, t := range templates {
		out = append(out, t.Namespace+"/"+t.Name)
	}
	return out
}

func TestATemplateReachesThoseBesideItBeforeThePlatforms(t *testing.T) {
	hub := hubOf(t,
		templateIn("vela-system", "pause", to("note")), templateIn("vela-system", "note"),
		templateIn("shop", "pause"), templateIn("shop", "own", to("note")))
	got, err := Reach(context.Background(), hub, templateIn("vela-system", "failover", to("pause")))
	require.NoError(t, err)
	require.Equal(t, []string{"vela-system/pause", "vela-system/note"}, namesOf(got), "a project's own pause is not the platform's")

	got, err = Reach(context.Background(), hub, templateIn("shop", "failover", to("pause"), to("own")))
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"shop/pause", "shop/own", "vela-system/note"}, namesOf(got))

	_, err = Reach(context.Background(), hub, templateIn("shop", "failover", to("nothing")))
	require.EqualError(t, err, "step to-nothing dispatches OperationTemplate nothing, and there is none in shop or vela-system")
	require.ErrorAs(t, err, new(*DispatchError))
}

func TestOnlyATemplateForComponentsIsDispatched(t *testing.T) {
	whole := templateIn("vela-system", "whole")
	whole.Spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication
	_, err := Reach(context.Background(), hubOf(t, whole), templateIn("vela-system", "failover", to("whole")))
	require.EqualError(t, err, "step to-whole dispatches OperationTemplate whole, whose scope is Application: only one of scope Component can be dispatched")
}

func TestATemplateReachesOnlySoMany(t *testing.T) {
	var objs []client.Object
	var steps []oamv1alpha1.WorkflowStep
	for i := range MaxReached + 1 {
		name := fmt.Sprintf("t%d", i)
		objs, steps = append(objs, templateIn("vela-system", name)), append(steps, to(name))
	}
	hub := hubOf(t, objs...)
	got, err := Reach(context.Background(), hub, templateIn("vela-system", "all", steps[:MaxReached]...))
	require.NoError(t, err)
	require.Len(t, got, MaxReached)
	_, err = Reach(context.Background(), hub, templateIn("vela-system", "all", steps...))
	require.EqualError(t, err, "step to-t16 dispatches one template too many: at most 16 can be reached from one")
}

func TestReachingAroundACircleEnds(t *testing.T) {
	a, b := templateIn("vela-system", "a", to("b")), templateIn("vela-system", "b", to("a"))
	got, err := Reach(context.Background(), hubOf(t, a, b), a)
	require.NoError(t, err)
	require.Equal(t, []string{"vela-system/b", "vela-system/a"}, namesOf(got), "a is there, since it reaches itself")
}

func TestChildNames(t *testing.T) {
	name, other := ChildNames("nightly", "back-up", "orders", "local")
	require.Equal(t, "nightly-back-up-orders-local", name)
	require.NotEqual(t, name, other)
	long := strings.Repeat("a", 40)
	for _, parts := range [][4]string{{"nightly", "Back_Up", "orders", "local"}, {long, long, long, "local"}, {strings.Repeat("a", 51) + ".b", "back-up", "c", "local"}} {
		name, other = ChildNames(parts[0], parts[1], parts[2], parts[3])
		require.LessOrEqual(t, len(name), 63)
		require.Empty(t, validation.IsDNS1123Subdomain(name))
		require.Equal(t, name, other)
	}
	_, one := ChildNames("p", "b", "c-d", "local")
	_, two := ChildNames("p", "b-c", "d", "local")
	require.NotEqual(t, one, two)
	require.Equal(t, "nightly", ParentLabel("nightly"))
	require.Empty(t, validation.IsValidLabelValue(ParentLabel(strings.Repeat("a", 200))))
	require.NotEqual(t, ParentLabel(strings.Repeat("a", 200)), ParentLabel(strings.Repeat("a", 201)))
}

func TestAChildIsMadeOfItsParentAndItsStep(t *testing.T) {
	parent := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "nightly", UID: "u1"}}
	parent.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "web"}
	parent.Spec.Invoker = &v2alpha1.OperationInvoker{User: "ann", Groups: []string{"devs"}}
	parent.Spec.Retention = &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To(int32(60))}
	parent.Status.Resolved = &v2alpha1.OperationResolved{Parameters: &runtime.RawExtension{Raw: []byte(`{"region":"eu","other":1}`)}}
	d := &DispatchProperties{Template: "backup", Parameters: map[string]interface{}{"days": 3}, InheritParameters: []string{"region", "note"}}
	child, err := NewChild(parent, d, v2alpha1.OperationChild{Name: "n", Step: "back-up", Component: "orders", Cluster: "eu-1"}, "s1")
	require.NoError(t, err)
	require.Equal(t, "shop", child.Namespace)
	require.True(t, metav1.IsControlledBy(child, parent))
	require.True(t, IsChild(child))
	require.False(t, IsChild(parent))
	require.Equal(t, "nightly", child.Labels[v2alpha1.LabelOperationParent])
	require.Equal(t, map[string]string{v2alpha1.AnnotationOperationStep: "back-up", v2alpha1.AnnotationOperationStepSession: "s1"}, child.Annotations)
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "web", Name: "orders"}, child.Spec.Target)
	require.Equal(t, parent.Spec.Invoker, child.Spec.Invoker)
	require.Equal(t, []string{"eu-1"}, child.Spec.Clusters)
	require.JSONEq(t, `{"days":3,"region":"eu"}`, string(child.Spec.Parameters.Raw), "one the parent was not given is left to the child's template")
	require.Equal(t, parent.Spec.Retention, child.Spec.Retention)

	d.Retention = &v2alpha1.OperationRetention{OnFailure: v2alpha1.OperationFailureDelete}
	child, err = NewChild(parent, d, v2alpha1.OperationChild{Name: "n"}, "s1")
	require.NoError(t, err)
	require.Equal(t, d.Retention, child.Spec.Retention)
}

// taken is what an Operation of tmpl records of it and of those it can dispatch.
func taken(t *testing.T, templates ...*v2alpha1.OperationTemplate) (*v2alpha1.OperationTemplateSnapshot, []v2alpha1.OperationTemplateSnapshot, client.Client) {
	var objs []client.Object
	for typ, safe := range map[string]*bool{"safe": ptr.To(true), "promote": nil, DispatchStepType: ptr.To(true)} {
		def := v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: typ}}
		def.Spec.Idempotent = safe
		rev := &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: typ + "-v1"}}
		rev.Spec.DefinitionType, rev.Spec.WorkflowStepDefinition = common.WorkflowStepType, def
		objs = append(objs, rev)
	}
	hub := hubOf(t, objs...)
	var snaps []v2alpha1.OperationTemplateSnapshot
	for _, tmpl := range templates {
		s := v2alpha1.OperationTemplateSnapshot{Name: tmpl.Name, Namespace: tmpl.Namespace, Spec: tmpl.Spec}
		for _, typ := range stepTypes(tmpl.Spec.Workflow.Steps) {
			s.StepDefinitions = append(s.StepDefinitions, v2alpha1.OperationStepDefinition{Type: typ, Namespace: "vela-system", Revision: typ + "-v1", Idempotent: typ != "promote"})
		}
		snaps = append(snaps, s)
	}
	return &snaps[0], snaps[1:], hub
}

func TestAParentAnswersForWhatItsChildrenDo(t *testing.T) {
	irreversible := plain("safe")
	irreversible.Meta = &oamv1alpha1.WorkflowStepMeta{Impact: oamv1alpha1.StepImpactIrreversible}
	asks := templateIn("vela-system", "asks", plain("safe"))
	asks.Spec.Approval = &v2alpha1.OperationApproval{Count: ptr.To(int32(2))}
	ruled := templateIn("vela-system", "ruled", plain("safe"))
	ruled.Spec.Approval = &v2alpha1.OperationApproval{Rules: []v2alpha1.OperationApprovalRule{{When: "$(context.cluster == 'west')", Count: ptr.To(int32(3))}}}
	later := templateIn("vela-system", "later", plain("safe"), plain("promote"))
	later.Spec.Approval = &v2alpha1.OperationApproval{Before: "promote"}
	direct := templateIn("vela-system", "direct", plain("promote"))
	direct.Spec.RequireDirectGrant, direct.Spec.Approval = true, &v2alpha1.OperationApproval{}
	all := []*v2alpha1.OperationTemplate{
		templateIn("vela-system", "calm", plain("safe")), templateIn("vela-system", "wipe", irreversible),
		templateIn("vela-system", "promotes", plain("promote")), templateIn("vela-system", "deep", to("asks")), later,
		templateIn("vela-system", "round", to("round2")), templateIn("vela-system", "round2", to("round")), asks, ruled, direct,
	}
	for name, tc := range map[string]struct {
		steps  []oamv1alpha1.WorkflowStep
		held   []string
		needed int32
		unsafe []string
	}{
		"children that ask for nobody":                 {steps: []oamv1alpha1.WorkflowStep{to("calm")}},
		"nor does one that is irreversible":            {steps: []oamv1alpha1.WorkflowStep{to("calm"), to("wipe")}},
		"nor one with a step nobody says is safe":      {steps: []oamv1alpha1.WorkflowStep{to("promotes")}, unsafe: []string{"to-promotes"}},
		"a child of a child":                           {steps: []oamv1alpha1.WorkflowStep{to("deep")}, held: []string{"to-deep"}, needed: 2},
		"as many people as the child asks for":         {steps: []oamv1alpha1.WorkflowStep{plain("promote"), to("asks")}, held: []string{"to-asks"}, needed: 2, unsafe: []string{"promote"}},
		"one that asks part of the way through":        {steps: []oamv1alpha1.WorkflowStep{to("later")}, held: []string{"to-later"}, needed: 1, unsafe: []string{"to-later"}},
		"every rule of a child, whatever it says":      {steps: []oamv1alpha1.WorkflowStep{to("ruled")}, held: []string{"to-ruled"}, needed: 3},
		"one that needs a direct grant is its own say": {steps: []oamv1alpha1.WorkflowStep{to("direct")}, unsafe: []string{"to-direct"}},
		"a circle": {steps: []oamv1alpha1.WorkflowStep{to("round")}},
	} {
		t.Run(name, func(t *testing.T) {
			parent, children, _ := taken(t, append([]*v2alpha1.OperationTemplate{templateIn("vela-system", "parent", tc.steps...)}, all...)...)
			a, err := Assess(parent, children)
			require.NoError(t, err)
			held, needed := a.Held(&parent.Spec, nil)
			require.Equal(t, tc.held, held)
			require.Equal(t, tc.needed, needed)
			var unsafe []string
			for _, s := range tc.steps {
				if !a.SafeAgain(s.Name, s.Type) {
					unsafe = append(unsafe, s.Name)
				}
			}
			require.Equal(t, tc.unsafe, unsafe)
		})
	}
	t.Run("where every grant is direct", func(t *testing.T) {
		RequireDirectGrant = true
		defer func() { RequireDirectGrant = false }()
		parent, children, _ := taken(t, append([]*v2alpha1.OperationTemplate{templateIn("vela-system", "parent", to("asks"))}, all...)...)
		a, err := Assess(parent, children)
		require.NoError(t, err)
		held, _ := a.Held(&parent.Spec, nil)
		require.Empty(t, held)
	})
}

func TestAComponentTypeIsMatchedWhateverItsVersion(t *testing.T) {
	require.True(t, SameType("db", "db"))
	require.True(t, SameType("db", "db@v1"))
	require.True(t, SameType("db@v1", "db@v1"))
	require.False(t, SameType("db@v1", "db@v2"))
	require.False(t, SameType("db@v1", "db"))
	require.False(t, SameType("db", "dbx"))
}

func TestHowManyChildrenMustSucceed(t *testing.T) {
	require.Equal(t, 1, ChildFailure{}.Needs(3))
	require.Equal(t, 2, ChildFailure{Threshold: ptr.To(2)}.Needs(3))
	require.Equal(t, 0, ChildFailure{Threshold: ptr.To(0)}.Needs(3))
	require.Equal(t, 3, ChildFailure{FailFast: true}.Needs(3))
}

func TestWhatATemplateMayWaitForCountsEveryRule(t *testing.T) {
	ruled := templateIn("vela-system", "ruled", plain("safe"))
	ruled.Spec.Approval = &v2alpha1.OperationApproval{Rules: []v2alpha1.OperationApprovalRule{{When: "$(context.cluster == 'west')", Count: ptr.To(int32(2))}}}
	_, _, hub := taken(t, ruled)
	def := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "safe"}}
	def.Status.LatestRevision = &common.Revision{Name: "safe-v1", Revision: 1}
	require.NoError(t, hub.Create(context.Background(), def))
	held, needed, err := WouldHold(context.Background(), hub, ruled)
	require.NoError(t, err)
	require.Equal(t, []string{"safe"}, held)
	require.Equal(t, int32(2), needed)
}

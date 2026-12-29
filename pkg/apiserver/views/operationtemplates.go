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
package views

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"cuelang.org/go/cue/cuecontext"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	genericrequest "k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfexpressions "github.com/kubevela/workflow/pkg/expressions"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// OperationTemplates are the templates whoever makes the request may invoke in ns. Unlike the other views it answers for
// the person rather than the project, and under every --access-mode, as an Operation's admission does.
func (v *Views) OperationTemplates(ctx context.Context, ns string) ([]views.OperationTemplate, error) {
	user, ok := genericrequest.UserFrom(ctx)
	if !ok {
		return nil, errors.New("the request says nothing of who makes it")
	}
	s, err := v.scope(ctx, ns)
	if err != nil || s.nothing {
		return nil, err
	}
	who, err := tenancy.WithHubDefault(hub(ctx), v.Client, ns, access.Subject{User: user.GetName(), Groups: user.GetGroups()})
	if err != nil {
		return nil, err
	}
	decider := v.Decider
	if l, ok := v.Decider.(access.Local); ok {
		if decider, err = l.Holding(hub(ctx), who, ns); err != nil {
			return nil, err
		}
	}
	found, err := oamoperation.Offered(hub(ctx), v.Client, ns, func(t *v2alpha1.OperationTemplate) (bool, error) {
		d, err := decider.Decide(hub(ctx), access.Request{Subject: who, Verb: access.VerbInvoke, Group: v2alpha1.Group, Resource: "operationtemplates",
			Name: access.QualifiedName(t.Namespace, t.Name), Namespace: ns})
		return d.Allowed, err
	})
	if err != nil {
		return nil, err
	}
	out := make([]views.OperationTemplate, 0, len(found))
	for i := range found {
		t, err := OperationTemplate(&found[i], ns)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, nil
}

// OperationTemplate is what someone in ns is told of t.
func OperationTemplate(t *v2alpha1.OperationTemplate, ns string) (*views.OperationTemplate, error) {
	attach, err := json.Marshal(t.Spec.Attach)
	if err != nil {
		return nil, err
	}
	raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(t)
	if err != nil {
		return nil, err
	}
	out := &views.OperationTemplate{
		TypeMeta:   metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "OperationTemplate"},
		ObjectMeta: metav1.ObjectMeta{Name: access.QualifiedName(t.Namespace, t.Name), Namespace: ns, CreationTimestamp: t.CreationTimestamp},
		Spec: views.OperationTemplateSpec{Home: t.Namespace, Name: oamoperation.TemplateReference(t), Description: t.Spec.Description,
			Attach: &runtime.RawExtension{Raw: attach}, Impact: string(velaaccess.TemplateImpact(raw))},
	}
	if t.Spec.Approval != nil {
		approval, err := json.Marshal(t.Spec.Approval)
		if err != nil {
			return nil, err
		}
		out.Spec.Approval = &runtime.RawExtension{Raw: approval}
	}
	out.Spec.StartSuspended, out.Spec.SuspendTargetReconciliation = t.Spec.StartSuspended, t.Spec.SuspendTargetReconciliation
	if t.Spec.StartDelay != nil {
		out.Spec.StartDelay = t.Spec.StartDelay.Duration.String()
	}
	// Admission refuses a schema that can't be read, so one that is there anyway is told of without its parameters.
	params, _ := oamoperation.DescribeParameters(t.Spec.Parameters)
	for _, p := range params {
		out.Spec.Parameters = append(out.Spec.Parameters, views.OperationParameter(p))
	}
	return out, nil
}

// OperationTemplateNamed is the one of OperationTemplates called name, with its parameters' schema and its steps.
func (v *Views) OperationTemplateNamed(ctx context.Context, ns, name string) (*views.OperationTemplate, error) {
	ts, err := v.OperationTemplates(ctx, ns)
	if err != nil {
		return nil, err
	}
	for i := range ts {
		if ts[i].Name == name {
			return v.described(ctx, &ts[i])
		}
	}
	return nil, apierrors.NewNotFound(views.SchemeGroupVersion.WithResource("operationtemplates").GroupResource(), name)
}

func (v *Views) described(ctx context.Context, t *views.OperationTemplate) (*views.OperationTemplate, error) {
	is := &v2alpha1.OperationTemplate{}
	if err := v.Client.Get(hub(ctx), client.ObjectKey{Namespace: t.Spec.Home, Name: naming.DefinitionNameOf(t.Spec.Name)}, is); err != nil {
		return nil, err
	}
	if is.Spec.RunAs != nil {
		raw, err := json.Marshal(is.Spec.RunAs)
		if err != nil {
			return nil, err
		}
		t.Spec.RunAs = &runtime.RawExtension{Raw: raw}
	}
	if p := is.Spec.Parameters; p != nil {
		if s, err := schema.ParseValueToSchema(cuecontext.New().CompileString(p.CUE)); err == nil {
			raw, err := s.MarshalJSON()
			if err != nil {
				return nil, err
			}
			t.Spec.Schema = &runtime.RawExtension{Raw: raw}
		}
	}
	describeSteps(&t.Spec, is.Spec.Workflow.Mode, is.Spec.Workflow.Steps)
	return t, nil
}

// describeSteps tells t of steps, which run as mode says. The workflow engine runs steps and the passes of a loop in order
// unless told not to, and those of a group at the same time.
func describeSteps(t *views.OperationTemplateSpec, mode *oamv1alpha1.WorkflowExecuteMode, steps []oamv1alpha1.WorkflowStep) {
	groups := workflowv1alpha1.WorkflowModeDAG
	if mode != nil {
		t.Parallel = mode.Steps == workflowv1alpha1.WorkflowModeDAG
		groups = cmp.Or(mode.SubSteps, groups)
	}
	for _, s := range withWaits(steps, mode, t.Parallel, groups) {
		step := templateStep(s.WorkflowStepBase)
		if s.ForEach != nil {
			step.Loop, step.ParallelPasses = true, s.ForEach.Mode == workflowv1alpha1.WorkflowModeDAG
		}
		step.Parallel = len(s.SubSteps) > 0 && cmp.Or(s.Mode, groups) == workflowv1alpha1.WorkflowModeDAG
		for _, sub := range s.SubSteps {
			step.Steps = append(step.Steps, templateStep(sub))
		}
		t.Steps = append(t.Steps, step)
	}
}

// withWaits is steps with every step each waits for in its dependsOn: where they run at the same time, that is also those
// whose outputs it reads, by an expression or as an input.
func withWaits(steps []oamv1alpha1.WorkflowStep, mode *oamv1alpha1.WorkflowExecuteMode, parallel bool, groups oamv1alpha1.WorkflowMode) []oamv1alpha1.WorkflowStep {
	steps = wfexpressions.StepsWithReadDependencies(steps, mode, celexpr.Roots...)
	type place struct {
		top int
		sub string
	}
	made := map[string]place{}
	for i := range steps {
		for _, o := range steps[i].Outputs {
			made[o.Name] = place{top: i}
		}
		for _, sub := range steps[i].SubSteps {
			for _, o := range sub.Outputs {
				made[o.Name] = place{top: i, sub: sub.Name}
			}
		}
	}
	wait := func(s *oamv1alpha1.WorkflowStepBase, name string) {
		if name != "" && name != s.Name && !slices.Contains(s.DependsOn, name) {
			s.DependsOn = append(s.DependsOn, name)
		}
	}
	reads := func(top int, s *oamv1alpha1.WorkflowStepBase, together bool) {
		for _, in := range s.Inputs {
			name, _, _ := strings.Cut(in.From, ".")
			switch from, ok := made[name]; {
			case !ok:
			case from.top != top && parallel:
				wait(&steps[top].WorkflowStepBase, steps[from.top].Name)
			case from.top == top && together:
				wait(s, from.sub)
			}
		}
	}
	for i := range steps {
		reads(i, &steps[i].WorkflowStepBase, false)
		for j := range steps[i].SubSteps {
			reads(i, &steps[i].SubSteps[j], cmp.Or(steps[i].Mode, groups) == workflowv1alpha1.WorkflowModeDAG)
		}
	}
	return steps
}

func templateStep(s oamv1alpha1.WorkflowStepBase) views.OperationTemplateStep {
	out := views.OperationTemplateStep{Name: s.Name, Type: s.Type, If: s.If, DependsOn: s.DependsOn}
	if s.Meta != nil {
		out.Alias, out.Description, out.Impact = s.Meta.Alias, s.Meta.Description, strings.ToLower(string(s.Meta.Impact))
	}
	return out
}

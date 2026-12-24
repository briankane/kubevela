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

package access

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestATemplateThatCanWaitForApprovalIsHeld(t *testing.T) {
	s := runtime.NewScheme()
	_ = v1beta1.AddToScheme(s)
	_ = v2alpha1.AddToScheme(s)
	b := fake.NewClientBuilder().WithScheme(s)
	for name, says := range map[string]*bool{"safe": ptr.To(true), "silent": nil} {
		def := v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
		def.Spec.Idempotent = says
		rev := &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name + "-v1"}}
		rev.Spec.DefinitionType, rev.Spec.WorkflowStepDefinition = common.WorkflowStepType, def
		live := def.DeepCopy()
		live.Status.LatestRevision = &common.Revision{Name: rev.Name, Revision: 1}
		b = b.WithObjects(live, rev)
	}
	want := map[string]bool{"safe": false, "silent": false, "missing": true, "suspend": false, "asks": true}
	for typ := range want {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: typ}}
		tmpl.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "a", Type: typ}}}
		if typ == "asks" {
			tmpl.Spec.Workflow.Steps[0].Type, tmpl.Spec.Approval = "safe", &v2alpha1.OperationApproval{}
		}
		if typ == "suspend" {
			tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeAddon
		}
		b = b.WithObjects(tmpl)
	}
	got, err := operationTemplates(context.Background(), b.Build())
	if err != nil || len(got) != len(want) {
		t.Fatal(got, err)
	}
	for _, o := range got {
		if o.Held != want[o.Name] {
			t.Errorf("%s: held %v", o.Name, o.Held)
		}
		if scope := map[bool]string{true: "Addon", false: "Component"}[o.Name == "suspend"]; o.Scope != scope {
			t.Errorf("%s: scope %q, not %s", o.Name, o.Scope, scope)
		}
	}
}

func TestTemplateImpact(t *testing.T) {
	step := func(impact string, sub ...interface{}) map[string]interface{} {
		m := map[string]interface{}{"name": "s"}
		if impact != "" {
			m["meta"] = map[string]interface{}{"impact": impact}
		}
		if len(sub) > 0 {
			m["subSteps"] = sub
		}
		return m
	}
	tmpl := func(steps ...interface{}) map[string]interface{} {
		return map[string]interface{}{"spec": map[string]interface{}{"workflow": map[string]interface{}{"steps": steps}}}
	}
	for want, obj := range map[string]map[string]interface{}{
		"safe":         tmpl(step(""), step("Safe")),
		"disruptive":   tmpl(step("Safe"), step("Disruptive")),
		"irreversible": tmpl(step("Safe", step("Irreversible"))),
	} {
		if got := TemplateImpact(obj); string(got) != want {
			t.Errorf("TemplateImpact = %s, want %s", got, want)
		}
	}
	if got := TemplateImpact(tmpl(step("Catastrophic"))); got != "irreversible" {
		t.Errorf("an unknown impact reads as the worst, got %s", got)
	}
}

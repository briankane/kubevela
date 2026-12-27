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
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestOnlyWhatSaysItIsIdempotentIsRepeatable(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	taken, objs := &v2alpha1.OperationTemplateSnapshot{}, []client.Object{}
	for typ, says := range map[string]*bool{"yes": ptr.To(true), "no": ptr.To(false), "silent": nil, "gone": ptr.To(true)} {
		rev := &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: typ + "-v1"}}
		rev.Spec.WorkflowStepDefinition.Spec.Idempotent = says
		if typ != "gone" {
			objs = append(objs, rev)
		}
		taken.StepDefinitions = append(taken.StepDefinitions, v2alpha1.OperationStepDefinition{Type: typ, Namespace: rev.Namespace, Revision: rev.Name})
	}
	taken.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Type: "step-group"},
		SubSteps: []oamv1alpha1.WorkflowStepBase{{Type: "suspend"}, {Type: "yes"}}}}
	hub := fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).Build()
	got, err := Repeatable(context.Background(), hub, taken)
	require.NoError(t, err)
	var safe []string
	for typ, ok := range got {
		if ok {
			safe = append(safe, typ)
		}
	}
	require.ElementsMatch(t, []string{"step-group", "suspend", "yes"}, safe)

	unreachable := errors.New("unreachable")
	_, err = Repeatable(context.Background(), interceptor.NewClient(hub, interceptor.Funcs{Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
		return unreachable
	}}), taken)
	require.ErrorIs(t, err, unreachable, "not knowing is not the same as unsafe")
}

func TestAGroupIsAsRepeatableAsWhatItHolds(t *testing.T) {
	step := func(name, typ string, subs ...string) oamv1alpha1.WorkflowStep {
		s := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: typ}}
		for _, sub := range subs {
			s.SubSteps = append(s.SubSteps, oamv1alpha1.WorkflowStepBase{Name: name + "-" + sub, Type: sub})
		}
		return s
	}
	spec := &v2alpha1.OperationTemplateSpec{}
	spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{step("a", "note"), step("b", "risky"), step("c", "step-group", "note", "note"), step("d", "step-group", "note", "risky")}
	var names []string
	for _, s := range Unrepeatable(spec, map[string]bool{"note": true, "step-group": true}) {
		names = append(names, s.Name)
	}
	require.Equal(t, []string{"b", "d"}, names)
}

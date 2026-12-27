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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// A Definitions 2.0 step is pinned to its DefinitionRevision as a legacy step
// is, and runs as the WorkflowStepDefinition it synthesizes.
func TestAV2StepIsPinnedAndRuns(t *testing.T) {
	hub := v2StepHub(t)
	ctx := context.Background()
	pins, err := PinSteps(ctx, hub, "default", nil, []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "r", Type: "restart"}}})
	require.NoError(t, err)
	require.Equal(t, []v2alpha1.OperationStepDefinition{{Type: "restart", Namespace: "vela-system", Revision: "restart-v1"}}, pins)
	testAV2StepRuns(t, hub, pins)
}

// v2StepHub holds a v2 step restart, idempotent, in vela-system, with its
// DefinitionRevision.
func v2StepHub(t *testing.T) client.Client {
	t.Helper()
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, defv2alpha1.AddToScheme(s))
	d := &defv2alpha1.Definition{
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "restart"},
		Spec: defv2alpha1.DefinitionSpec{Role: "#WorkflowStep", Name: "restart", Body: "{}", Params: []defv2alpha1.DefinitionParam{},
			Header: &runtime.RawExtension{Raw: []byte(`{"type":"workflow-step","description":"Restarts.","attributes":{"idempotent":true}}`)}},
		Status: defv2alpha1.DefinitionStatus{LatestRevision: &common.Revision{Name: "restart-v1", Revision: 1}},
	}
	rev := &v1beta1.DefinitionRevision{
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "restart-v1", Labels: map[string]string{oam.LabelV2DefinitionName: "restart"}},
		Spec:       v1beta1.DefinitionRevisionSpec{Revision: 1, DefinitionType: common.DefinitionV2Type, Definition: d.DeepCopy()},
	}
	return fake.NewClientBuilder().WithScheme(s).WithObjects(d, rev).Build()
}

func testAV2StepRuns(t *testing.T, hub client.Client, pins []v2alpha1.OperationStepDefinition) {
	ctx := context.Background()
	defs, err := StepDefinitions(ctx, hub, pins, nil)
	require.NoError(t, err)
	def := defs["restart"]
	require.NotNil(t, def)
	require.Equal(t, "vela-system", def.Namespace)
	require.NotEmpty(t, def.Spec.Schematic.CUE.Template)
	require.NotNil(t, def.Spec.Idempotent)
	require.True(t, *def.Spec.Idempotent)

	taken := &v2alpha1.OperationTemplateSnapshot{StepDefinitions: pins}
	taken.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "r", Type: "restart"}}}
	repeatable, err := Repeatable(ctx, hub, taken)
	require.NoError(t, err)
	require.True(t, repeatable["restart"], "it says it is idempotent")
}

// A v2 Definition of another role is not a step.
func TestAV2ComponentIsNotAStep(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, defv2alpha1.AddToScheme(s))
	d := &defv2alpha1.Definition{
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "web"},
		Spec:       defv2alpha1.DefinitionSpec{Role: "#Component", Name: "web"},
		Status:     defv2alpha1.DefinitionStatus{LatestRevision: &common.Revision{Name: "web-v1", Revision: 1}},
	}
	rev := &v1beta1.DefinitionRevision{
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "web-v1"},
		Spec:       v1beta1.DefinitionRevisionSpec{Revision: 1, DefinitionType: common.DefinitionV2Type, Definition: d.DeepCopy()},
	}
	hub := fake.NewClientBuilder().WithScheme(s).WithObjects(d, rev).Build()
	_, err := PinSteps(context.Background(), hub, "default", nil, []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "w", Type: "web"}}})
	require.Error(t, err)
}

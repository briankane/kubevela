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

package application

import (
	"context"
	"testing"

	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// A definition is checked however an Application reaches it, not only where it names it.
func TestADefinitionReachedIndirectlyIsChecked(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeOff)
	ctx := context.Background()
	raw := func(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }
	const swap = `{"components":[{"name":"webservice","type":"k8s-objects"}]}`
	step := func(typ, props string) workflowv1alpha1.WorkflowStep {
		return workflowv1alpha1.WorkflowStep{WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{Name: "s", Type: typ, Properties: raw(props)}}
	}
	hub := accessHub(t)
	require.NoError(t, hub.Create(ctx, &v1alpha1.Policy{ObjectMeta: metav1.ObjectMeta{Name: "swap", Namespace: "payments-api"}, Type: v1alpha1.OverridePolicyType, Properties: raw(swap)}))
	require.NoError(t, hub.Create(ctx, &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Name: "secret-step", Namespace: "vela-system"}}))
	require.NoError(t, workflowv1alpha1.AddToScheme(hub.Scheme()))
	require.NoError(t, hub.Create(ctx, &workflowv1alpha1.Workflow{ObjectMeta: metav1.ObjectMeta{Name: "shared", Namespace: "payments-api"},
		WorkflowSpec: workflowv1alpha1.WorkflowSpec{Steps: []workflowv1alpha1.WorkflowStep{step("secret-step", `{}`)}}}))
	h := &ValidatingHandler{Client: hub}

	for name, tc := range map[string]struct {
		change  func(*v1beta1.Application)
		refused string
	}{
		"nothing indirect": {func(*v1beta1.Application) {}, ""},
		"an override": {func(a *v1beta1.Application) {
			a.Spec.Policies = []v1beta1.AppPolicy{{Name: "o", Type: v1alpha1.OverridePolicyType, Properties: raw(swap)}}
		}, "may not use ComponentDefinition vela-system/k8s-objects"},
		"a Policy a deploy step loads": {func(a *v1beta1.Application) {
			a.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{step("deploy", `{"policies":["swap"]}`)}}
		}, "may not use ComponentDefinition vela-system/k8s-objects"},
		"a referenced Workflow": {func(a *v1beta1.Application) {
			a.Spec.Workflow = &v1beta1.Workflow{Ref: "shared"}
		}, "may not use WorkflowStepDefinition vela-system/secret-step"},
	} {
		t.Run(name, func(t *testing.T) {
			app := accessApp("payments-api", []string{"webservice"}, nil)
			tc.change(app)
			errs := h.ValidateAccess(ctx, app).Errs
			if tc.refused == "" {
				require.Empty(t, errs)
				return
			}
			require.NotEmpty(t, errs)
			require.Contains(t, errs.ToAggregate().Error(), tc.refused)
		})
	}
}

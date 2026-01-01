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
	"os"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"

	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
)

func triggerReadingApp(chart string, srcs ...v1beta1.ApplicationSource) *v1beta1.Application {
	return &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "default"},
		Spec: v1beta1.ApplicationSpec{
			Sources: srcs,
			Triggers: []v1beta1.ApplicationTrigger{{
				Name: "new-chart",
				Source: v1beta1.ApplicationTriggerSource{Type: "helm-repository",
					Properties: &runtime.RawExtension{Raw: []byte(`{"registry":"charts","chart":"` + chart + `"}`)}},
				Action: v1beta1.ApplicationTriggerAction{Type: "restart-workflow"},
			}},
		},
	}
}

func triggerErrors(errs field.ErrorList) []string {
	var out []string
	for _, e := range errs {
		if strings.HasPrefix(e.Field, "spec.triggers") {
			out = append(out, e.Error())
		}
	}
	return out
}

// A trigger's source properties are checked like every other surface's: a
// source must be declared, triggers are not readable, and a source that waits
// on the trigger reading it is refused.
func TestTriggerPropertiesReadSources(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTriggers, true)
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, triggerv1alpha1.AddToScheme(scheme))
	restart := &triggerv1alpha1.ActionDefinition{
		ObjectMeta: metav1.ObjectMeta{Name: "restart-workflow", Namespace: "vela-system"},
		Spec: triggerv1alpha1.ActionDefinitionSpec{
			Templates: map[string]string{"main.cue": "parameter: close({})"}},
	}
	def := &v1beta1.SourceDefinition{
		ObjectMeta: metav1.ObjectMeta{Name: "configmap-local", Namespace: "vela-system"},
		Spec: v1beta1.SourceDefinitionSpec{Schematic: &common.Schematic{CUE: &common.CUE{Template: `
schema: {data: [string]: string}
parameter: {name: string}
`}}},
	}
	h := &ValidatingHandler{Client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(def, restart).Build()}
	ctx := context.Background()
	cfg := func(props string) v1beta1.ApplicationSource {
		return v1beta1.ApplicationSource{Name: "cfg", Type: "configmap-local", Properties: &runtime.RawExtension{Raw: []byte(props)}}
	}

	require.Empty(t, triggerErrors(h.validateSources(ctx, triggerReadingApp("$(source.cfg.data.chart)", cfg(`{"name":"x"}`)), nil)))

	errs := triggerErrors(h.validateSources(ctx, triggerReadingApp("$(source.missing.data.chart)"), nil))
	require.Len(t, errs, 1)
	require.Contains(t, errs[0], "source is not declared")

	errs = triggerErrors(h.validateSources(ctx, triggerReadingApp(`$(triggers[\"new-chart\"].chart)`), nil))
	require.NotEmpty(t, errs)
	require.Contains(t, strings.Join(errs, "\n"), "triggers")

	errs = triggerErrors(h.validateSources(ctx, triggerReadingApp("$(source.cfg.data.chart)",
		cfg(`{"name":"$(triggers[\"new-chart\"].version)"}`)), nil))
	require.Len(t, errs, 1)
	require.Contains(t, errs[0], "neither would ever resolve")

	// Their source is checked once resolved, at reconcile.
	vErrs, _ := h.ValidateTriggers(ctx, triggerReadingApp("$(source.cfg.data.chart)", cfg(`{"name":"x"}`)))
	require.Empty(t, vErrs)
	vErrs, _ = h.ValidateTriggers(ctx, triggerReadingApp(""))
	require.NotEmpty(t, vErrs, "a trigger with no expression is checked as before")
}

func TestTriggerPropertiesNeedExpressions(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTriggers, true)
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableCelExpressions, false)
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, triggerv1alpha1.AddToScheme(scheme))
	b, err := os.ReadFile("../../../../../vela-templates/definitions/triggers/helm-repository.yaml")
	require.NoError(t, err)
	chart := &triggerv1alpha1.TriggerDefinition{}
	require.NoError(t, yaml.Unmarshal(b, chart))
	restart := &triggerv1alpha1.ActionDefinition{
		ObjectMeta: metav1.ObjectMeta{Name: "restart-workflow", Namespace: "vela-system"},
		Spec:       triggerv1alpha1.ActionDefinitionSpec{Templates: map[string]string{"main.cue": "parameter: close({})"}},
	}
	h := &ValidatingHandler{Client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(chart, restart).Build()}
	vErrs, _ := h.ValidateTriggers(context.Background(), triggerReadingApp("$(source.cfg.data.chart)"))
	require.Empty(t, vErrs, "without expressions the chart is the text as written")
}

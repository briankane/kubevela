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

	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
)

func appActingWith(action v1beta1.ApplicationTriggerAction) *v1beta1.Application {
	return &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Namespace: "team-a", Name: "shop"},
		Spec: v1beta1.ApplicationSpec{Triggers: []v1beta1.ApplicationTrigger{{
			Name:   "on-release",
			Source: v1beta1.ApplicationTriggerSource{Type: "cronjob", Properties: &runtime.RawExtension{Raw: []byte(`{"schedule":"0 2 * * *"}`)}},
			Action: action,
		}}},
	}
}

func TestATriggerDefinitionIsCheckedWhenTheApplicationIsWritten(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTriggers, true)
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, triggerv1alpha1.AddToScheme(scheme))
	h := &ValidatingHandler{Client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(&triggerv1alpha1.TriggerDefinition{
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "notify"},
		Spec: triggerv1alpha1.TriggerDefinitionSpec{Type: triggerv1alpha1.TypeAction,
			Templates: map[string]string{"main.cue": "parameter: channel: string\n"}},
	}).Build()}

	for name, c := range map[string]struct{ typ, props, field, want string }{
		"installed":            {typ: "notify", props: `{"channel":"ops"}`},
		"not installed":        {typ: "page", field: "spec.triggers[0].action.type", want: "no TriggerDefinition page"},
		"a parameter left out": {typ: "notify", field: "spec.triggers[0].action.properties", want: "channel"},
	} {
		t.Run(name, func(t *testing.T) {
			a := v1beta1.ApplicationTriggerAction{Type: c.typ}
			if c.props != "" {
				a.Properties = &runtime.RawExtension{Raw: []byte(c.props)}
			}
			errs, _ := h.ValidateTriggers(context.Background(), appActingWith(a))
			if c.want == "" {
				require.Empty(t, errs)
				return
			}
			require.Len(t, errs, 1)
			require.Equal(t, c.field, errs[0].Field)
			require.Contains(t, errs[0].Error(), c.want)
		})
	}
}

func TestATriggerDefinitionNeedsPermission(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.ValidateDefinitionPermissions, true)
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	h := &ValidatingHandler{Client: &mockSARClient{
		Client:             fake.NewClientBuilder().WithScheme(scheme).Build(),
		allowedDefinitions: map[string]bool{"triggerdefinitions/vela-system/notify": true},
	}}
	check := func(typ string) []string {
		var out []string
		for _, e := range h.ValidateDefinitionPermissions(context.Background(), appActingWith(v1beta1.ApplicationTriggerAction{Type: typ}), requestBy("bob")) {
			out = append(out, e.Error())
		}
		return out
	}
	require.Empty(t, check("notify"))
	refused := check("page")
	require.Len(t, refused, 1)
	require.Contains(t, refused[0], `user "bob" cannot get TriggerDefinition "page"`)
	refused = check("restart-workflow")
	require.Len(t, refused, 1, "one KubeVela installs is a definition like any other")
	require.Contains(t, refused[0], `user "bob" cannot get TriggerDefinition "restart-workflow"`)
}

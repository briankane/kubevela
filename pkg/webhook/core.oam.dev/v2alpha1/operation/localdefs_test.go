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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
)

// limited are project payments/prod in payments-prod, and its Tenant, which lets projects author only kinds; any where
// there are none.
func limited(kinds ...v1alpha1.LocalDefinitionKind) []client.Object {
	return []client.Object{
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{LocalDefinitions: kinds}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-prod"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "prod"},
			Status: v1alpha1.ProjectStatus{Namespace: "payments-prod", Phase: v1alpha1.NamespaceReady}},
	}
}

func setMode(t *testing.T, mode access.Mode) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = mode
}

func TestAProjectWritesTemplatesOnlyWhereItsTenantLetsIt(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	const says = "project payments/prod may not author operation definitions"
	for name, c := range map[string]struct {
		ns      string
		kinds   []v1alpha1.LocalDefinitionKind
		mode    access.Mode
		update  bool
		refused bool
	}{
		"of a kind it may not":              {ns: "payments-prod", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeEnforce, refused: true},
		"under audit too":                   {ns: "payments-prod", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeAudit, refused: true},
		"with the access model off too":     {ns: "payments-prod", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeOff, refused: true},
		"an update that leaves it the same": {ns: "payments-prod", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeEnforce, update: true, refused: true},
		"of a kind it may":                  {ns: "payments-prod", kinds: []v1alpha1.LocalDefinitionKind{"operation"}, mode: access.ModeOff},
		"with no limit":                     {ns: "payments-prod", mode: access.ModeOff},
		"in vela-system":                    {ns: "vela-system", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeOff},
	} {
		t.Run(name, func(t *testing.T) {
			setMode(t, c.mode)
			tmpl := newTemplate(c.ns, step("wait", "suspend"))
			var old *v2alpha1.OperationTemplate
			if c.update {
				old = tmpl.DeepCopy()
				tmpl.Labels = map[string]string{"by": "gitops"}
			}
			v := &TemplateValidator{Client: authorClient(t, nil, limited(c.kinds...)...)}
			resp := v.Handle(context.Background(), templateRequest(t, tmpl, old))
			require.Equal(t, !c.refused, resp.Allowed, "%v", resp.Result)
			if c.refused {
				require.Contains(t, resp.Result.Message, says)
			}
		})
	}
}

func TestATemplateOfAKindTakenAwayDoesNotRun(t *testing.T) {
	const says = "project payments/prod may not author operation definitions, so its own "
	ofTenants := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "shared"}, Status: v1alpha1.TenantStatus{Namespace: "payments-prod"}}
	for name, c := range map[string]struct {
		template string
		kinds    []v1alpha1.LocalDefinitionKind
		mode     access.Mode
		noGate   bool
		also     client.Object
		refused  string
		warned   bool
	}{
		"its own":                                {template: "own", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeEnforce, refused: says + "own"},
		"under audit":                            {template: "own", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeAudit, warned: true},
		"with the access model off":              {template: "own", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeOff},
		"with no Tenants":                        {template: "own", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeEnforce, noGate: true},
		"where it may":                           {template: "own", kinds: []v1alpha1.LocalDefinitionKind{"operation"}, mode: access.ModeEnforce},
		"the hub's":                              {template: "hubs", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeEnforce},
		"in a namespace it shares with a Tenant": {template: "own", kinds: []v1alpha1.LocalDefinitionKind{"trait"}, mode: access.ModeEnforce, also: ofTenants},
	} {
		t.Run(name, func(t *testing.T) {
			setMode(t, c.mode)
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, !c.noGate)
			s := runtime.NewScheme()
			for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, v1alpha1.AddToScheme, v2alpha1.AddToScheme} {
				require.NoError(t, add(s))
			}
			objs := append(limited(c.kinds...), template("payments-prod", "own", "Safe"), template("vela-system", "hubs", "Safe"))
			if c.also != nil {
				objs = append(objs, c.also.DeepCopyObject().(client.Object))
			}
			g := &grants{allow: map[string]bool{"operate virtualclusters/local in payments-prod": true}}
			for _, q := range []string{"payments-prod.own", "vela-system.hubs"} {
				g.allow["invoke operationtemplates/"+q+" in payments-prod"] = true
			}
			v := &Validator{Client: fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).Build(), Decider: g}
			resp := v.Handle(context.Background(), request(map[string]interface{}{"template": c.template}))
			said := said(resp)
			if c.refused != "" {
				require.False(t, resp.Allowed)
				require.Contains(t, said, c.refused)
				return
			}
			require.NotContains(t, said, says)
			if c.warned {
				require.Contains(t, resp.Warnings, "--access-mode=enforce would refuse spec.template: Forbidden: "+says+"own is not used")
			} else {
				require.Empty(t, resp.Warnings)
			}
		})
	}

	t.Run("somebody who may not run it is told only that", func(t *testing.T) {
		setMode(t, access.ModeEnforce)
		featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
		s := runtime.NewScheme()
		for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, v1alpha1.AddToScheme, v2alpha1.AddToScheme} {
			require.NoError(t, add(s))
		}
		v := &Validator{Client: fake.NewClientBuilder().WithScheme(s).WithObjects(append(limited("trait"), template("payments-prod", "own", "Safe"))...).Build(), Decider: &grants{}}
		resp := v.Handle(context.Background(), request(map[string]interface{}{"template": "own"}))
		require.False(t, resp.Allowed)
		require.NotContains(t, resp.Result.Message, says)
	})
}

func said(resp admission.Response) string {
	if resp.Result == nil {
		return ""
	}
	return resp.Result.Message
}

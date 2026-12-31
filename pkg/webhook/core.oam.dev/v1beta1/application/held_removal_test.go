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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	velacommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// skips lets the one user skip the one template.
type skips struct{ user, template string }

func (s skips) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	return access.Decision{Allowed: r.Subject.User == s.user && r.Verb == access.VerbSkip && r.Resource == "operationtemplates" && r.Name == access.QualifiedName("vela-system", s.template)}, nil
}

func TestAHeldApplicationKeepsItsFinalizer(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	mode := access.AccessMode
	defer func() { access.AccessMode = mode }()
	template := func(name string, scope v2alpha1.OperationAttachScope, addon string) *v2alpha1.OperationTemplate {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: scope, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{Addon: addon}}}
		return tmpl
	}
	backup, drain := template("backup", v2alpha1.OperationAttachScopeApplication, ""), template("drain", v2alpha1.OperationAttachScopeAddon, "kafka")
	dump := template("dump", v2alpha1.OperationAttachScopeComponent, "")
	dump.Spec.Attach.AllowedComponentTypes = []string{"postgres"}
	skipped := func(o *v2alpha1.Operation) {
		o.Status.Phase, o.Status.Skipped = v2alpha1.OperationPhaseCancelled, &v2alpha1.OperationSkipped{}
	}
	started := func(o *v2alpha1.Operation) {
		o.Status.Phase = v2alpha1.OperationPhaseFailed
		o.Status.Template = &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system", Name: o.Spec.Template}
	}
	for name, tc := range map[string]struct {
		addon     bool
		held      corev1.ConditionStatus
		there     []client.Object
		op        func(*v2alpha1.Operation)
		mode      access.Mode
		as        string
		template  string
		refused   bool
		warned    bool
		keepsOurs bool
		leaves    bool
		gone      bool
	}{
		"by somebody":                                            {there: []client.Object{backup}, op: func(*v2alpha1.Operation) {}, refused: true},
		"by who may skip the template":                           {there: []client.Object{backup}, op: func(*v2alpha1.Operation) {}, as: "ivy", template: "backup"},
		"by who may skip another":                                {there: []client.Object{backup}, op: func(*v2alpha1.Operation) {}, as: "ivy", template: "drain", refused: true},
		"with no Operation yet":                                  {there: []client.Object{backup}, refused: true},
		"with two templates, one of theirs":                      {there: []client.Object{backup, template("other", v2alpha1.OperationAttachScopeApplication, "")}, as: "ivy", template: "backup", refused: true},
		"once the template is gone":                              {},
		"once a started one's template is gone, by somebody":     {gone: true, there: []client.Object{backup}, op: started, refused: true},
		"once a started one's template is gone, by who may skip": {gone: true, there: []client.Object{backup}, op: started, as: "ivy", template: "backup"},
		"once the template of one yet to start is gone":          {gone: true, there: []client.Object{backup}, op: func(*v2alpha1.Operation) {}},
		"of an addon whose template is gone, by somebody":        {gone: true, addon: true, there: []client.Object{drain}, op: started, refused: true},
		"once the Operation is skipped":                          {there: []client.Object{backup}, op: skipped},
		"let go":                                                 {there: []client.Object{backup}, held: corev1.ConditionFalse},
		"never held":                                             {there: []client.Object{backup}, held: corev1.ConditionUnknown},
		"of another finalizer":                                   {there: []client.Object{backup}, keepsOurs: true},
		"on a hub that only audits":                              {there: []client.Object{backup}, mode: access.ModeAudit, warned: true},
		"of an addon by somebody":                                {addon: true, there: []client.Object{drain}, op: func(*v2alpha1.Operation) {}, refused: true},
		"of an addon by who may skip it":                         {addon: true, there: []client.Object{drain}, op: func(*v2alpha1.Operation) {}, as: "ivy", template: "drain"},
		"of an addon with no Operation yet":                      {addon: true, there: []client.Object{drain}, refused: true},
		"of an addon that no template is for":                    {addon: true, there: []client.Object{backup}},
		"with a component held, by somebody":                     {leaves: true, there: []client.Object{dump}, op: func(*v2alpha1.Operation) {}, refused: true},
		"with one held, by who may skip it":                      {leaves: true, there: []client.Object{dump}, op: func(*v2alpha1.Operation) {}, as: "ivy", template: "dump"},
		"with one held by no Operation yet":                      {leaves: true, there: []client.Object{dump}, as: "ivy", template: "backup", refused: true},
		"with one held whose template is gone":                   {gone: true, leaves: true, there: []client.Object{dump}, op: started, refused: true},
		"with one of those, by who may skip it":                  {gone: true, leaves: true, there: []client.Object{dump}, op: started, as: "ivy", template: "dump"},
		"with one held that is skipped":                          {leaves: true, there: []client.Object{dump}, op: skipped},
	} {
		t.Run(name, func(t *testing.T) {
			access.AccessMode = access.ModeEnforce
			if tc.mode != "" {
				access.AccessMode = tc.mode
			}
			now := metav1.Now()
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop", UID: "1", DeletionTimestamp: &now, Finalizers: []string{"example.com/hold", oam.FinalizerResourceTracker}}}
			target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}
			if tc.addon {
				app.Namespace, app.Name, target = "vela-system", "addon-kafka", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"}
			}
			if tc.held == "" {
				tc.held = corev1.ConditionTrue
			}
			if tc.held != corev1.ConditionUnknown {
				by := tenancy.ConditionRemovalHeld
				if tc.leaves {
					by = tenancy.ConditionComponentRemovalHeld
					app.Status.Leaving = []velacommon.LeavingComponent{{Component: "db", Type: "postgres", Cluster: "local", Revision: "shop-v1"}}
				}
				app.Status.SetConditions(condition.Condition{Type: condition.ConditionType(by), Status: tc.held, Message: "waits for Operation team/remove-shop"})
			}
			if tc.op != nil {
				op := operation.NewRemoval(tc.there[0].GetName(), target, v2alpha1.OperationRemoved{UID: "1", Namespace: app.Namespace})
				if tc.leaves {
					op = operation.NewLeaving(tc.there[0].GetName(), app, operation.Left{Component: "db", Cluster: "local", Is: v2alpha1.OperationLeavingComponent{Type: "postgres", Revision: "shop-v1"}}, 0)
					app.Status.Leaving[0].Operation = op.Name
				}
				tc.op(op)
				if tc.gone {
					tc.there = nil
				}
				tc.there = append(tc.there, op)
			}
			is := app.DeepCopy()
			is.Finalizers = is.Finalizers[:1]
			if tc.keepsOurs {
				is.Finalizers = app.Finalizers[1:]
			}
			if tc.as == "" {
				tc.as = "alice"
			}
			was, err := json.Marshal(app)
			require.NoError(t, err)
			raw, err := json.Marshal(is)
			require.NoError(t, err)
			h := &ValidatingHandler{Client: fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(tc.there...).Build(), Decoder: admission.NewDecoder(common.Scheme), Decider: skips{user: "ivy", template: tc.template}}
			resp := h.Handle(context.Background(), admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Update, Namespace: app.Namespace, Name: app.Name,
				Object: runtime.RawExtension{Raw: raw}, OldObject: runtime.RawExtension{Raw: was}, UserInfo: authenticationv1.UserInfo{Username: tc.as}}})
			require.Equal(t, !tc.refused, resp.Allowed, "%v", resp.Result)
			require.Equal(t, tc.warned, len(resp.Warnings) > 0, resp.Warnings)
			if tc.refused {
				require.Contains(t, resp.Result.Message, "waits for Operation team/remove-shop")
				require.Contains(t, resp.Result.Message, "no role "+tc.as+" holds grants skip")
			}
		})
	}
}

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

package clusterremoval

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authenticationv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// skips lets ivy skip the one template.
type skips string

func (s skips) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	return access.Decision{Allowed: r.Subject.User == "ivy" && r.Verb == access.VerbSkip && r.Resource == "operationtemplates" && r.Namespace == "infra" && r.Name == access.QualifiedName("vela-system", string(s))}, nil
}

func TestAHeldClusterKeepsItsFinalizer(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	mode := access.AccessMode
	defer func() { access.AccessMode = mode }()
	template := func(name, region string) *v2alpha1.OperationTemplate {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
		if region != "" {
			tmpl.Spec.Attach.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"region": region}}
		}
		return tmpl
	}
	export := template("export", "eu")
	failed := func(o *v2alpha1.Operation) { o.Status.Phase = v2alpha1.OperationPhaseFailed }
	started := func(o *v2alpha1.Operation) {
		failed(o)
		o.Status.Template = &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system", Name: "export"}
	}
	for name, tc := range map[string]struct {
		there  []client.Object
		op     func(*v2alpha1.Operation)
		held   metav1.ConditionStatus
		skips  string
		keeps  bool
		off    bool
		mode   access.Mode
		denied bool
		warned bool
	}{
		"by somebody":                       {there: []client.Object{export}, op: failed, denied: true},
		"by who may skip the template":      {there: []client.Object{export}, op: failed, skips: "export"},
		"by who may skip another":           {there: []client.Object{export}, op: failed, skips: "drain", denied: true},
		"with no Operation yet":             {there: []client.Object{export}, denied: true},
		"with two templates, one of theirs": {there: []client.Object{export, template("all", "")}, skips: "export", denied: true},
		"once the template is gone":         {op: started, denied: true},
		"by who may skip one that is gone":  {op: started, skips: "export"},
		"of one gone before it started":     {op: failed},
		"once no template is for it":        {there: []client.Object{template("us", "us")}},
		"once the Operation is skipped": {there: []client.Object{export}, op: func(o *v2alpha1.Operation) {
			o.Status.Phase, o.Status.Skipped = v2alpha1.OperationPhaseCancelled, &v2alpha1.OperationSkipped{}
		}},
		"let go":                    {there: []client.Object{export}, held: metav1.ConditionFalse},
		"never held":                {there: []client.Object{export}, held: metav1.ConditionUnknown},
		"of another finalizer":      {there: []client.Object{export}, keeps: true},
		"with Operations off":       {there: []client.Object{export}, off: true},
		"on a hub that only audits": {there: []client.Object{export}, mode: access.ModeAudit, warned: true},
	} {
		t.Run(name, func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, !tc.off)
			access.AccessMode = tc.mode
			now := metav1.Now()
			sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "1", DeletionTimestamp: &now, Labels: map[string]string{"region": "eu"},
				Finalizers: []string{"example.com/hold", v1beta1.SpokeClusterRemovalFinalizer}}}
			if tc.held == "" {
				tc.held = metav1.ConditionTrue
			}
			if tc.held != metav1.ConditionUnknown {
				sc.Status.Conditions = []metav1.Condition{{Type: tenancy.ConditionRemovalHeld, Status: tc.held, Message: "waits for Operation infra/remove-eu"}}
			}
			if tc.op != nil {
				op := operation.NewRemoval("export", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"}, v2alpha1.OperationRemoved{UID: "1", Namespace: "infra"})
				tc.op(op)
				tc.there = append(tc.there, op)
			}
			is := sc.DeepCopy()
			is.Finalizers = is.Finalizers[:1]
			if tc.keeps {
				is.Finalizers = sc.Finalizers[1:]
			}
			was, err := json.Marshal(sc)
			require.NoError(t, err)
			raw, err := json.Marshal(is)
			require.NoError(t, err)
			cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(tc.there...).Build()
			resp := Validator{Client: cli, Reader: cli, Decider: skips(tc.skips)}.Handle(context.Background(), admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Update,
				Object: runtime.RawExtension{Raw: raw}, OldObject: runtime.RawExtension{Raw: was}, UserInfo: authenticationv1.UserInfo{Username: "ivy"}}})
			require.Equal(t, !tc.denied, resp.Allowed, "%v", resp.Result)
			require.Equal(t, tc.warned, len(resp.Warnings) > 0, resp.Warnings)
			if tc.denied {
				require.Contains(t, resp.Result.Message, "waits for Operation infra/remove-eu")
				require.Contains(t, resp.Result.Message, "no role ivy holds grants skip on OperationTemplate vela-system/")
			}
		})
	}
}

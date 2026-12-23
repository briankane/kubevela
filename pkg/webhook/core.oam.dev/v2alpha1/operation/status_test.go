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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
)

const vela = "system:serviceaccount:vela-system:kubevela-vela-core"

// statusWrite is who changing the status of an Operation from was to is.
func statusWrite(who string, was, is v2alpha1.OperationStatus) admission.Request {
	raw := func(st v2alpha1.OperationStatus) runtime.RawExtension {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: "run"}, Status: st,
			Spec: v2alpha1.OperationSpec{Template: "s3-backup", Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}}}
		b, _ := json.Marshal(op)
		return runtime.RawExtension{Raw: b}
	}
	return admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Update, SubResource: "status",
		Namespace: "payments-prod", Name: "run", UserInfo: authnv1.UserInfo{Username: who}, Object: raw(is), OldObject: raw(was)}}
}

func TestOnlyKubeVelaWritesTheStatusBeyondARequest(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	// The template asks more now than when the Operation started, which is what counts.
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(template("vela-system", "s3-backup", "Irreversible")).Build()
	may := map[string]bool{"invoke operationtemplates/vela-system.s3-backup in payments-prod": true, "operate applications/payments in payments-prod": true}
	now := metav1.Now().Rfc3339Copy()
	ran := v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Attempts: []v2alpha1.OperationAttempt{{Action: "resume", By: "bob"}},
		Template: &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system", Name: "s3-backup"}}
	with := func(st v2alpha1.OperationStatus, change func(*v2alpha1.OperationStatus)) v2alpha1.OperationStatus {
		out := *st.DeepCopy()
		change(&out)
		return out
	}
	asks := func(st v2alpha1.OperationStatus, action v2alpha1.OperationAction, by string) v2alpha1.OperationStatus {
		return with(st, func(st *v2alpha1.OperationStatus) {
			st.Request = &v2alpha1.OperationRequest{Action: action, By: by, Time: &now}
		})
	}
	suspended := with(ran, func(st *v2alpha1.OperationStatus) { st.Phase = v2alpha1.OperationPhaseSuspended })
	forged := with(ran, func(st *v2alpha1.OperationStatus) { st.Phase = v2alpha1.OperationPhaseSucceeded })
	for name, tc := range map[string]struct {
		who     string
		was, is v2alpha1.OperationStatus
		may     map[string]bool
		refused string
	}{
		"KubeVela writes what it likes":            {who: vela, was: ran, is: forged},
		"KubeVela clears a request":                {who: vela, was: asks(ran, "restart", "ann"), is: ran},
		"nobody else sets the phase":               {who: "ann", was: ran, is: forged, may: may, refused: "status: Forbidden: KubeVela writes it"},
		"nor beside a request":                     {who: "ann", was: ran, is: asks(forged, "restart", "ann"), may: may, refused: "status: Forbidden: KubeVela writes it"},
		"nor rewrites who did what":                {who: "ann", was: ran, is: with(ran, func(st *v2alpha1.OperationStatus) { st.Attempts[0].By = "eve" }), may: may, refused: "status: Forbidden"},
		"writing nothing new":                      {who: "ann", was: ran, is: ran},
		"a restart by one who may run it":          {who: "ann", was: ran, is: asks(ran, "restart", "ann"), may: may},
		"a restart by one who may not":             {who: "ann", was: ran, is: asks(ran, "restart", "ann"), refused: "ann may not invoke OperationTemplate vela-system/s3-backup"},
		"a request the mutating webhook never saw": {who: "ann", was: ran, is: asks(ran, "restart", ""), may: may, refused: "did not record who asked"},
		"a request in another's name":              {who: "ann", was: ran, is: asks(ran, "restart", "bob"), may: may, refused: "did not record who asked"},
		"what the phase does not allow":            {who: "ann", was: ran, is: asks(ran, "resume", "ann"), may: may, refused: "only a Suspended one can be resumed"},
		"and one who may not run it is not told":   {who: "ann", was: ran, is: asks(ran, "resume", "ann"), refused: "may not invoke"},
		"a second request waits":                   {who: "ann", was: asks(suspended, "restart", "bob"), is: asks(suspended, "resume", "ann"), may: may, refused: "bob asked to restart and KubeVela has not done it yet"},
		"but a terminate goes ahead of it":         {who: "ann", was: asks(suspended, "resume", "bob"), is: asks(suspended, "terminate", "ann"), may: may},
		"a terminate is not taken back":            {who: "ann", was: asks(suspended, "terminate", "bob"), is: asks(suspended, "resume", "ann"), may: may, refused: "bob asked to terminate"},
		"nor cleared":                              {who: "bob", was: asks(suspended, "terminate", "bob"), is: suspended, may: may, refused: "KubeVela clears it"},
	} {
		t.Run(name, func(t *testing.T) {
			resp := (&Validator{Client: c, Decider: &grants{allow: tc.may}, Self: &Self{name: vela}}).Handle(context.Background(), statusWrite(tc.who, tc.was, tc.is))
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
			if tc.may == nil {
				require.NotContains(t, resp.Result.Message, "Failed")
			}
		})
	}
}

func TestARequestIsStampedWithWhoeverMadeIt(t *testing.T) {
	was := v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed}
	stamp := func(who string, asked v2alpha1.OperationRequest) admission.Response {
		is := *was.DeepCopy()
		is.Request = &asked
		return InvokerStamper{Self: &Self{name: vela}}.Handle(context.Background(), statusWrite(who, was, is))
	}
	old := metav1.Unix(0, 0)
	resp := stamp("ann", v2alpha1.OperationRequest{Action: "restart", Step: "a", Force: true, Time: &old})
	require.True(t, resp.Allowed)
	got := map[string]interface{}{}
	for _, p := range resp.Patches {
		got[p.Path] = p.Value
	}
	require.Equal(t, "ann", got["/status/request/by"])
	require.NotEmpty(t, got["/status/request/time"], "the time given is not believed")
	require.Len(t, got, 2)

	resp = stamp("ann", v2alpha1.OperationRequest{Action: "restart", By: "bob"})
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "status.request.by")

	require.Empty(t, stamp(vela, v2alpha1.OperationRequest{Action: "restart"}).Patches)
}

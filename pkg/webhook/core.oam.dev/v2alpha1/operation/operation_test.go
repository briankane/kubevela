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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
)

// grants allows the requests it lists, as "<verb> <resource>/<name> in <namespace>", and records every one asked.
type grants struct {
	allow map[string]bool
	asked []string
	// subject is the last to ask.
	subject access.Subject
}

func (g *grants) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	k := r.Verb + " " + r.Resource + "/" + r.Name + " in " + r.Namespace
	g.asked, g.subject = append(g.asked, r.Subject.User+": "+k), r.Subject
	return access.Decision{Allowed: g.allow[k]}, nil
}

func template(ns, name, impact string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "core.oam.dev/v2alpha1", "kind": "OperationTemplate",
		"metadata": map[string]interface{}{"namespace": ns, "name": name},
		"spec": map[string]interface{}{"workflow": map[string]interface{}{"steps": []interface{}{
			map[string]interface{}{"name": "a", "type": "noop", "meta": map[string]interface{}{"impact": "Safe"}},
			map[string]interface{}{"name": "b", "type": "noop", "subSteps": []interface{}{
				map[string]interface{}{"name": "c", "type": "noop", "meta": map[string]interface{}{"impact": impact}}}},
		}}},
	}}
	return u
}

func request(op map[string]interface{}) admission.Request {
	raw, _ := json.Marshal(map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "Operation",
		"metadata": map[string]interface{}{"namespace": "payments-prod", "name": "run"}, "spec": op})
	return admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
		Operation: admissionv1.Create, Namespace: "payments-prod", Name: "run",
		UserInfo: authnv1.UserInfo{Username: "alice", Groups: []string{"payments-oncall"}},
		Object:   runtime.RawExtension{Raw: raw}}}
}

func TestOperationIsCheckedAsItsInvoker(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1alpha1.AddToScheme(s))
	for _, k := range []string{"OperationTemplate", "OperationTemplateList"} {
		s.AddKnownTypeWithName(schema.GroupVersionKind{Group: "core.oam.dev", Version: "v2alpha1", Kind: k}, &unstructured.Unstructured{})
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		template("vela-system", "s3-backup", "Safe"),
		template("vela-system", "restore", "Irreversible"),
		template("vela-system", "wipe", "Irreversible"),
		template("payments-prod", "restore", "Disruptive"),
	).Build()
	backup := map[string]interface{}{"template": "s3-backup", "source": map[string]interface{}{"app": "payments"}, "clusters": []interface{}{"prod-eu"}}
	all := map[string]bool{
		"invoke operationtemplates/vela-system.s3-backup in payments-prod": true,
		"operate applications/payments in payments-prod":                   true,
		"operate virtualclusters/prod-eu in payments-prod":                 true,
	}
	for _, tc := range []struct {
		name    string
		spec    map[string]interface{}
		allow   map[string]bool
		mode    access.Mode
		refused []string
		asked   []string
	}{
		{name: "the three checks, as the person, in the Operation's namespace", spec: backup, allow: all, mode: access.ModeEnforce,
			asked: []string{"alice: invoke operationtemplates/vela-system.s3-backup in payments-prod",
				"alice: operate applications/payments in payments-prod", "alice: operate virtualclusters/prod-eu in payments-prod"}},
		{name: "each check refuses on its own", spec: backup, allow: map[string]bool{}, mode: access.ModeEnforce,
			refused: []string{"may not invoke OperationTemplate vela-system/s3-backup", "may not operate on Application payments",
				"may not operate on cluster prod-eu"}},
		{name: "a template in the Operation's namespace comes first", spec: map[string]interface{}{"template": "restore", "source": map[string]interface{}{"app": "payments"}},
			mode: access.ModeEnforce, asked: []string{"alice: invoke operationtemplates/payments-prod.restore in payments-prod",
				"alice: operate applications/payments in payments-prod"}, refused: []string{"payments-prod/restore"}},
		{name: "an irreversible step asks operate-irreversible, sub-steps included", spec: map[string]interface{}{"template": "wipe", "source": map[string]interface{}{"app": "payments"}},
			mode: access.ModeEnforce, allow: map[string]bool{"invoke operationtemplates/vela-system.wipe in payments-prod": true, "operate-irreversible applications/payments in payments-prod": true},
			asked: []string{"alice: invoke operationtemplates/vela-system.wipe in payments-prod", "alice: operate-irreversible applications/payments in payments-prod"}},
		{name: "a missing template is refused", spec: map[string]interface{}{"template": "nope"}, mode: access.ModeEnforce, refused: []string{"no OperationTemplate nope in payments-prod or vela-system"}},
		{name: "audit warns and admits", spec: backup, allow: map[string]bool{}, mode: access.ModeAudit},
		{name: "off asks nothing", spec: backup, mode: access.ModeOff, asked: []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access.AccessMode = tc.mode
			g := &grants{allow: tc.allow}
			resp := (&Validator{Client: c, Decider: g}).Handle(context.Background(), request(tc.spec))
			if len(tc.refused) > 0 {
				require.False(t, resp.Allowed)
				for _, r := range tc.refused {
					require.Contains(t, resp.Result.Message, r)
				}
			} else {
				require.True(t, resp.Allowed, resp.Result)
			}
			if tc.mode == access.ModeAudit {
				require.NotEmpty(t, resp.Warnings)
				require.True(t, strings.HasPrefix(resp.Warnings[0], "--access-mode=enforce would refuse"))
			}
			if tc.asked != nil {
				require.Equal(t, tc.asked, append([]string{}, g.asked...))
			}
		})
	}
}

func TestAnInvokerHasTheHubsDefaultUnlessATenantLimitsIt(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1alpha1.AddToScheme(s))
	s.AddKnownTypeWithName(schema.GroupVersionKind{Group: "core.oam.dev", Version: "v2alpha1", Kind: "OperationTemplate"}, &unstructured.Unstructured{})
	pay := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(template("vela-system", "s3-backup", "Safe"), pay,
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-prod"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "prod"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-prod", Phase: v1alpha1.NamespaceReady}}).Build()
	groups := func() []string {
		g := &grants{}
		(&Validator{Client: c, Decider: g}).Handle(context.Background(), request(map[string]interface{}{"template": "s3-backup"}))
		return g.subject.Groups
	}
	require.Equal(t, []string{"payments-oncall", access.DefaultGroup}, groups())
	pay.Spec.Ceiling = []string{"vela:definitions:standard"}
	require.NoError(t, c.Update(context.Background(), pay))
	require.Equal(t, []string{"payments-oncall"}, groups())
}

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
package utils

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

type answers struct{ resp admission.Response }

func (a answers) Handle(context.Context, admission.Request) admission.Response { return a.resp }

type grants struct {
	names map[string]bool
	err   error
}

func (g grants) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	return access.Decision{Allowed: g.names[r.Name]}, g.err
}

func TestFunctionAccess(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	c := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
	).Build()
	raw := func(template string, labels map[string]string) runtime.RawExtension {
		d := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "s", Labels: labels},
			Spec: v1beta1.WorkflowStepDefinitionSpec{Schematic: &common.Schematic{CUE: &common.CUE{Template: template}}}}
		b, err := json.Marshal(d)
		require.NoError(t, err)
		return runtime.RawExtension{Raw: b}
	}
	const apply, both = "import \"vela/kube\"\nx: kube.#Apply & {}", "import (\n\"vela/kube\"\n\"vela/http\"\n)\nx: kube.#Apply & {}\ny: http.#HTTPGet & {}"
	ok := admission.Allowed("").WithWarnings("one of its own")
	for name, tc := range map[string]struct {
		mode    access.Mode
		inner   admission.Response
		op      admissionv1.Operation
		old     string
		now     string
		labels  map[string]string
		grants  grants
		refused string
		warned  string
	}{
		"refused, with all it lacks": {mode: access.ModeEnforce, inner: ok, op: admissionv1.Create, now: both,
			refused: "project payments/api may not use vela/kube.#Apply, vela/http.#HTTPDo (through vela/http.#HTTPGet): ask an admin of its Tenant for access"},
		"only what it lacks":          {mode: access.ModeEnforce, inner: ok, op: admissionv1.Create, now: both, grants: grants{names: map[string]bool{"vela/kube.#Apply": true}}, refused: "may not use vela/http.#HTTPDo"},
		"holds them":                  {mode: access.ModeEnforce, inner: ok, op: admissionv1.Create, now: apply, grants: grants{names: map[string]bool{"vela/kube.#Apply": true}}},
		"audit warns":                 {mode: access.ModeAudit, inner: ok, op: admissionv1.Create, now: apply, warned: "--access-mode=enforce would refuse this: project payments/api may not use vela/kube.#Apply: ask an admin of its Tenant for access"},
		"off":                         {mode: access.ModeOff, inner: ok, op: admissionv1.Create, now: apply},
		"changed":                     {mode: access.ModeEnforce, inner: ok, op: admissionv1.Update, old: "x: 1", now: apply, refused: "may not use vela/kube.#Apply"},
		"relabelled only":             {mode: access.ModeEnforce, inner: ok, op: admissionv1.Update, old: apply, now: apply, labels: map[string]string{"a": "b"}},
		"deleted":                     {mode: access.ModeEnforce, inner: ok, op: admissionv1.Delete, now: apply},
		"refused already":             {mode: access.ModeEnforce, inner: admission.Denied("bad CUE"), op: admissionv1.Create, now: apply, refused: "bad CUE"},
		"an answer that can't be had": {mode: access.ModeEnforce, inner: ok, op: admissionv1.Create, now: apply, grants: grants{err: errors.New("no cache")}, refused: "no cache"},
	} {
		t.Run(name, func(t *testing.T) {
			access.AccessMode = tc.mode
			req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: tc.op, Namespace: "payments-api", Object: raw(tc.now, tc.labels)}}
			if tc.old != "" {
				req.OldObject = raw(tc.old, nil)
			}
			h := &FunctionAccess{Handler: answers{tc.inner}, Kind: "workflowstep", Client: c, Decider: tc.grants}
			resp := h.Handle(context.Background(), req)
			if tc.refused != "" {
				require.False(t, resp.Allowed)
				require.Contains(t, resp.Result.Message, tc.refused)
				return
			}
			require.True(t, resp.Allowed, "%v", resp.Result)
			require.Contains(t, resp.Warnings, "one of its own")
			if tc.warned != "" {
				require.Contains(t, resp.Warnings, tc.warned)
			} else {
				require.Len(t, resp.Warnings, 1)
			}
		})
	}
}

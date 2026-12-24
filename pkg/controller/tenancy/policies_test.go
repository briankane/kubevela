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

package tenancy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// The API server fills in fields of a policy, so this needs a real one: a fake client keeps what was written.
func TestPoliciesInStepAreNotWritten(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	var writes []string
	base, err := client.NewWithWatch(e.cfg, client.Options{Scheme: e.scheme})
	require.NoError(t, err)
	r := &Reconciler{Exempt: e.r.Exempt, Client: interceptor.NewClient(base, interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			writes = append(writes, "create "+o.GetName())
			return c.Create(ctx, o, opts...)
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			writes = append(writes, "update "+o.GetName())
			return c.Update(ctx, o, opts...)
		},
	})}
	pass := func() []string {
		writes = nil
		require.NoError(t, r.ensurePolicies(ctx))
		return writes
	}
	pols, _ := tenancy.Policies(r.Exempt)
	require.Len(t, pass(), 2*len(pols), "the first pass writes each policy and its binding")
	require.Empty(t, pass(), "a pass with nothing to change")

	name := pols[0].Name
	policy := func() *admissionv1.ValidatingAdmissionPolicy {
		var p admissionv1.ValidatingAdmissionPolicy
		require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Name: name}, &p))
		return &p
	}
	binding := func() *admissionv1.ValidatingAdmissionPolicyBinding {
		var b admissionv1.ValidatingAdmissionPolicyBinding
		require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Name: name}, &b))
		return &b
	}
	for what, change := range map[string]func(p *admissionv1.ValidatingAdmissionPolicy){
		"rules": func(p *admissionv1.ValidatingAdmissionPolicy) {
			p.Spec.MatchConstraints.ResourceRules[0].Resources = []string{"nothing"}
		},
		"failure policy": func(p *admissionv1.ValidatingAdmissionPolicy) {
			ignore := admissionv1.Ignore
			p.Spec.FailurePolicy = &ignore
		},
		"namespace selector": func(p *admissionv1.ValidatingAdmissionPolicy) {
			p.Spec.MatchConstraints.NamespaceSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"a": "b"}}
		},
		"validations": func(p *admissionv1.ValidatingAdmissionPolicy) { p.Spec.Validations[0].Expression = "true" },
	} {
		was := policy()
		p := was.DeepCopy()
		change(p)
		require.NoError(t, e.admin.Update(ctx, p), what)
		require.Equal(t, []string{"update " + name}, pass(), what)
		require.Equal(t, was.Spec, policy().Spec, what)
	}

	was := binding()
	b := was.DeepCopy()
	b.Spec.ValidationActions = []admissionv1.ValidationAction{admissionv1.Audit}
	require.NoError(t, e.admin.Update(ctx, b))
	require.Equal(t, []string{"update " + name}, pass(), "a binding that no longer denies")
	require.Equal(t, was.Spec, binding().Spec)
	require.Empty(t, pass())
}

// A Secret can hold a token for a ServiceAccount that never expires, so nobody makes one for an account KubeVela acts as.
func TestNoStandingTokens(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}})
	e.reconcile()
	token := func(name, account string) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: name,
			Annotations: map[string]string{corev1.ServiceAccountNameKey: account}}, Type: corev1.SecretTypeServiceAccountToken}
	}
	for _, account := range []string{"vela-role-breakglass", "vela-project", "vela-tenant"} {
		refused(t, account, "a token that never expires", func() error { return e.admin.Create(ctx, token("t", account)) })
	}
	mine := token("mine", "ci")
	require.NoError(t, e.admin.Create(ctx, mine), "an account of the project's own")
	mine.Annotations[corev1.ServiceAccountNameKey] = "vela-role-breakglass"
	require.Error(t, e.admin.Update(ctx, mine), "nor by turning one into it")
	require.NoError(t, e.admin.Create(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "plain",
		Annotations: map[string]string{corev1.ServiceAccountNameKey: "vela-project"}}}), "a Secret of another type holds no token")
}

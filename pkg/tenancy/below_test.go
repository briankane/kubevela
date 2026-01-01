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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func TestATenantKnowsThoseDirectlyBelowIt(t *testing.T) {
	under := func(name, parent string) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{Parent: parent}}
	}
	plan := Compute(State{Tenants: map[string]*v1alpha1.Tenant{"acme": under("acme", ""), "payments": under("payments", "acme"), "lost": under("lost", "gone"),
		"billing": under("billing", "acme"), "cards": under("cards", "payments")}})
	require.Equal(t, []string{"billing", "payments"}, plan.Tenants["acme"].Tenants)
	require.Equal(t, []string{"cards"}, plan.Tenants["payments"].Tenants)
	require.Empty(t, plan.Tenants["cards"].Tenants)
}

func TestARefusalOverWhoSomebodyIsIsForbidden(t *testing.T) {
	n := 0
	pols, _ := Policies(nil)
	for _, p := range pols {
		for _, v := range p.Spec.Validations {
			if strings.Contains(v.Expression, "authorizer.") {
				n++
				require.Equal(t, metav1.StatusReasonForbidden, *v.Reason, "%s: %s", p.Name, v.Message)
			}
		}
	}
	require.NotZero(t, n)
}

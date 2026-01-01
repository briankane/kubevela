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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func project(ns, name string) *v1alpha1.Project {
	return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
}

func TestAProjectsTenantIsTheNamespaceItLivesIn(t *testing.T) {
	require.Equal(t, "vela-tenant-payments", TenantNamespace("payments"))
	require.Equal(t, PlatformTenant(), TenantNamespace(PlatformTenant()))
	require.Equal(t, "payments", ProjectTenant(project("vela-tenant-payments", "api")))
	require.Equal(t, PlatformTenant(), ProjectTenant(project(PlatformTenant(), PlatformTenant())))
	require.Equal(t, "", ProjectTenant(project("default", "api")), "a Project outside a Tenant namespace has no Tenant")
}

func TestAProjectsHubNamespaceIsTenantDashProjectUnlessAdopted(t *testing.T) {
	p := project("vela-tenant-payments", "api")
	require.Equal(t, "payments-api", ProjectNamespace(p))
	require.Equal(t, "payments/api", ProjectRef(p))

	p.Status.Namespace = "payments-api-old"
	require.Equal(t, "payments-api-old", ProjectNamespace(p), "fixed at creation, whatever the name derives to now")

	p.Spec.Namespace = "legacy"
	require.Equal(t, "legacy", ProjectNamespace(p), "an adopted namespace")
}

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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestOnlyAProjectsOwnApplicationsGoWithIt(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, v1alpha1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	in := func(tenant, name, uid, ns string, phase v1alpha1.NamespacePhase) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: tenant, Name: name, UID: types.UID(uid)}, Status: v1alpha1.ProjectStatus{Namespace: ns, Phase: phase}}
	}
	app := func(ns string) *v1beta1.Application {
		return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "web"}}
	}
	ends := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acorn"}, Spec: v1alpha1.TenantSpec{DeletionPolicy: v1alpha1.DeletionPolicyDelete}}
	keeps := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acorn"}}
	for name, tc := range map[string]struct {
		p      *v1alpha1.Project
		t      *v1alpha1.Tenant
		others []*v1alpha1.Project
		notes  map[string]string
		env    string
		want   int
	}{
		"its own":                      {p: in("vela-tenant-acorn", "app", "1", "acorn-app", v1alpha1.NamespaceReady), t: ends, want: 1},
		"kept":                         {p: in("vela-tenant-acorn", "app", "1", "acorn-app", v1alpha1.NamespaceReady), t: keeps},
		"kept, with no Tenant to ask":  {p: in("vela-tenant-acorn", "app", "1", "acorn-app", v1alpha1.NamespaceReady)},
		"ended by its Tenant":          {p: in("vela-tenant-acorn", "app", "1", "acorn-app", v1alpha1.NamespaceReady), notes: map[string]string{tenancy.AnnotationEndWith: "Delete"}, want: 1},
		"kept by its Tenant's removal": {p: in("vela-tenant-acorn", "app", "1", "acorn-app", v1alpha1.NamespaceReady), t: ends, notes: map[string]string{tenancy.AnnotationEndWith: "Retain"}},
		"moved elsewhere":              {p: in("vela-tenant-acorn", "app", "1", "acorn-app", v1alpha1.NamespaceReady), t: ends, notes: map[string]string{tenancy.AnnotationMovedTo: "birch/app"}},
		"never given its namespace":    {p: in("vela-tenant-acorn", "app", "1", "", v1alpha1.NamespaceConflict), t: ends},
		"in conflict over it":          {p: in("vela-tenant-acorn", "app", "1", "acorn-app", v1alpha1.NamespaceConflict), t: ends},
		"another project's": {p: in("vela-tenant-acorn", "app", "1", "acorn-app", v1alpha1.NamespaceReady), t: ends,
			others: []*v1alpha1.Project{in("vela-tenant-acorn", "aaa", "2", "acorn-app", v1alpha1.NamespaceReady)}},
		"the Platform's":                         {p: in("vela-system", "vela-system", "1", "vela-system", v1alpha1.NamespaceReady), t: ends},
		"in a namespace its environment adopted": {p: in("vela-tenant-acorn", "app", "1", "", v1alpha1.NamespaceReady), t: ends, env: "legacy", want: 1},
	} {
		t.Run(name, func(t *testing.T) {
			tc.p.Annotations = tc.notes
			if tc.env != "" {
				tc.p.Spec.Environments = []v1alpha1.ProjectEnvironment{{Name: "old", Namespace: tc.env}}
				tc.p.Status.Environments = []v1alpha1.EnvironmentStatus{{Name: "old", Namespace: tc.env, Phase: v1alpha1.NamespaceReady}}
			}
			b := fake.NewClientBuilder().WithScheme(s).WithObjects(tc.p, app("acorn-app"), app("vela-system"), app("legacy"), app("somebody-else"))
			for _, o := range tc.others {
				b = b.WithObjects(o)
			}
			got, err := remainingApplications(context.Background(), b.Build(), tc.p, tc.t)
			require.NoError(t, err)
			require.Len(t, got, tc.want)
		})
	}
}

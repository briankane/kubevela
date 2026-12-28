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

package cli

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authzv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// moveHub is a hub to somebody who may list no Tenants and is an admin of those in admin, and whose controller answers a
// move with status.
func moveHub(t *testing.T, status v1alpha1.ProjectStatus, admin ...string) (client.Client, func(...string) (string, string, error)) {
	was := madeWait
	madeWait = 10 * time.Second
	t.Cleanup(func() { madeWait, assumeYes = was, false })
	c := interceptor.NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}}).Build(), interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return apierrors.NewForbidden(schema.GroupResource{Resource: "objects"}, "", nil)
		},
		Create: func(ctx context.Context, w client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			switch o := o.(type) {
			case *authzv1.SelfSubjectAccessReview:
				o.Status.Allowed = containsStr(admin, o.Spec.ResourceAttributes.Name)
				return nil
			case *v1alpha1.Project:
				o.Status = status
			}
			return w.Create(ctx, o, opts...)
		},
	})
	vela := velaOn(t, c)
	return c, func(args ...string) (string, string, error) {
		return vela("project", append([]string{"move"}, args...)...)
	}
}

func TestAnAdminOfBothTenantsMovesAProject(t *testing.T) {
	moved := client.ObjectKey{Namespace: "vela-tenant-risk", Name: "api"}
	ready := v1alpha1.ProjectStatus{Phase: v1alpha1.NamespaceReady, Namespace: "payments-api"}

	c, move := moveHub(t, ready, "payments", "risk")
	_, _, err := move("payments/api", "--to", "risk")
	require.ErrorContains(t, err, "--yes")
	_, _, err = move("payments/api", "--to", "risk", "--dry-run")
	require.ErrorContains(t, err, "only a hub admin can check a move first")
	require.True(t, apierrors.IsNotFound(c.Get(t.Context(), moved, &v1alpha1.Project{})))
	assumeYes = true
	_, said, err := move("payments/api", "--to", "risk")
	require.NoError(t, err)
	require.Contains(t, said, "Project risk/api has moved. It is still in namespace payments-api.")
	p := &v1alpha1.Project{}
	require.NoError(t, c.Get(t.Context(), moved, p))
	require.Equal(t, "payments", p.Annotations[tenancy.AnnotationMovedFrom])

	c, move = moveHub(t, ready, "payments")
	assumeYes = true
	_, _, err = move("payments/api", "--to", "risk")
	require.ErrorContains(t, err, "you are not an admin of risk")
	require.True(t, apierrors.IsNotFound(c.Get(t.Context(), moved, &v1alpha1.Project{})))
}

// A move the hub refuses leaves nothing in the new Tenant.
func TestAMoveTheHubRefusesIsTakenBack(t *testing.T) {
	c, move := moveHub(t, v1alpha1.ProjectStatus{Phase: v1alpha1.NamespaceConflict, Conditions: []metav1.Condition{{Type: "Ready", Status: metav1.ConditionFalse,
		Reason: tenancy.ReasonMoveRefused, Message: "it does not fit Tenant risk, so it has not moved: grant x is outside the limit"}}}, "payments", "risk")
	assumeYes = true
	_, _, err := move("payments/api", "--to", "risk")
	require.EqualError(t, err, "it does not fit Tenant risk, so it has not moved: grant x is outside the limit")
	require.True(t, apierrors.IsNotFound(c.Get(t.Context(), client.ObjectKey{Namespace: "vela-tenant-risk", Name: "api"}, &v1alpha1.Project{})))
	require.NoError(t, c.Get(t.Context(), client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, &v1alpha1.Project{}))
}

func TestMovedProjectKeepsItsEnvironments(t *testing.T) {
	p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "web"}, Spec: v1alpha1.ProjectSpec{
		Environments: []v1alpha1.ProjectEnvironment{{Name: "default", Clusters: []string{"dev"}}, {Name: "prod"}, {Name: "dev", Namespace: "dev"}}}}
	got := movedProject(p, "risk", "site")
	require.Equal(t, "shop-web", got.Spec.Namespace)
	require.Equal(t, []v1alpha1.ProjectEnvironment{{Name: "default", Clusters: []string{"dev"}}, {Name: "prod", Namespace: "shop-web-prod"}, {Name: "dev", Namespace: "dev"}}, got.Spec.Environments)
	require.Empty(t, p.Spec.Environments[1].Namespace)
}

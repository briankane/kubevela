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

package access

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// Someone asking just as their Tenant turns to sessions may be ahead of the role and its ServiceAccount.
func TestASessionWaitsForItsRoleToBeWritten(t *testing.T) {
	ctx := context.Background()
	public, _, err := sessions.NewKey()
	require.NoError(t, err)
	asked := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	key := client.ObjectKey{Namespace: "pay-web", Name: "developer-1"}
	sess := &accessv1alpha1.AccessSession{
		ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, Name: key.Name, UID: "1", CreationTimestamp: metav1.NewTime(asked), Annotations: map[string]string{sessions.AnnotationUser: "ann"}},
		Spec:       accessv1alpha1.AccessSessionSpec{Role: "developer", Duration: metav1.Duration{Duration: 15 * time.Minute}, PublicKey: public}}
	mayAssume, hasAccount := false, false
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(sess).WithStatusSubresource(sess).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, w client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			if r, ok := obj.(*authzv1.SubjectAccessReview); ok {
				r.Status.Allowed = mayAssume
				return nil
			}
			return w.Create(ctx, obj, opts...)
		},
		SubResourceCreate: func(_ context.Context, _ client.Client, _ string, _, sub client.Object, _ ...client.SubResourceCreateOption) error {
			if !hasAccount {
				return apierrors.NewNotFound(corev1.Resource("serviceaccounts"), "vela-role-developer")
			}
			sub.(*authnv1.TokenRequest).Status = authnv1.TokenRequestStatus{Token: "t", ExpirationTimestamp: metav1.NewTime(asked.Add(15 * time.Minute))}
			return nil
		},
	}).Build()
	now := asked.Add(2 * time.Second)
	s := &Sessions{Reader: c, Writer: c, Now: func() time.Time { return now }}
	phase := func() accessv1alpha1.SessionPhase {
		res, err := s.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		require.NoError(t, err)
		got := &accessv1alpha1.AccessSession{}
		require.NoError(t, c.Get(ctx, key, got))
		if got.Status.Phase == "" {
			require.NotZero(t, res.RequeueAfter, "it is looked at again")
		}
		return got.Status.Phase
	}
	require.Empty(t, phase(), "no role yet")
	require.NoError(t, c.Create(ctx, &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "pay-web", Name: "developer"}, Spec: accessv1alpha1.AccessRoleSpec{Role: "developer"}}))
	require.Empty(t, phase(), "nor the binding to assume it")
	mayAssume = true
	require.Empty(t, phase(), "nor its account")
	hasAccount = true
	require.Equal(t, accessv1alpha1.SessionOpen, phase())

	late := sess.DeepCopy()
	late.ResourceVersion, late.Name, late.Spec.Role = "", "gone-1", "gone"
	require.NoError(t, c.Create(ctx, late))
	key.Name = "gone-1"
	require.Empty(t, phase())
	now = asked.Add(time.Minute)
	require.Equal(t, accessv1alpha1.SessionDenied, phase(), "a role that never comes is refused")

	mayAssume = false
	stranger := sess.DeepCopy()
	stranger.ResourceVersion, stranger.Name = "", "developer-2"
	require.NoError(t, c.Create(ctx, stranger))
	key.Name = "developer-2"
	require.Equal(t, accessv1alpha1.SessionDenied, phase(), "and so is someone who may not assume it")
}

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
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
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

// approvals is a hub where everyone may assume and approve, with one role held for count approvals.
func approvals(t *testing.T, count int, limits []accessv1alpha1.SessionLimit, objs ...client.Object) (client.Client, *Sessions) {
	role := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "pay-web", Name: "admin"},
		Spec: accessv1alpha1.AccessRoleSpec{Role: "admin", Limits: limits}}
	if count > 0 {
		role.Spec.RequireApproval = &accessv1alpha1.Approval{Count: count}
	}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(append(objs, role)...).WithStatusSubresource(&accessv1alpha1.AccessSession{}).
		WithInterceptorFuncs(interceptor.Funcs{
			Create: func(ctx context.Context, w client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if r, ok := obj.(*authzv1.SubjectAccessReview); ok {
					r.Status.Allowed = true
					return nil
				}
				return w.Create(ctx, obj, opts...)
			},
			SubResourceCreate: func(_ context.Context, _ client.Client, _ string, _, sub client.Object, _ ...client.SubResourceCreateOption) error {
				sub.(*authnv1.TokenRequest).Status = authnv1.TokenRequestStatus{Token: "t", ExpirationTimestamp: metav1.NewTime(time.Now().Add(15 * time.Minute))}
				return nil
			},
		}).Build()
	return c, &Sessions{Reader: c, Writer: c}
}

type who struct{ user, credential string }

func (w who) annotations() map[string]string {
	a := map[string]string{sessions.AnnotationUser: w.user}
	if w.credential != "" {
		a[sessions.AnnotationCredential] = w.credential
	}
	return a
}

func sessionOf(t *testing.T, name string, by who, credential string) *accessv1alpha1.AccessSession {
	public, _, err := sessions.NewKey()
	require.NoError(t, err)
	s := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "pay-web", Name: name, UID: "1", CreationTimestamp: metav1.Now(), Annotations: by.annotations()},
		Spec: accessv1alpha1.AccessSessionSpec{Role: "admin", Duration: metav1.Duration{Duration: 15 * time.Minute}, PublicKey: public}}
	if credential != "" {
		s.Status = accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionOpen, CredentialID: credential}
	}
	return s
}

func linked(properties string) *configv1alpha1.Config {
	return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "identity-links"},
		Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
}

func TestNobodyApprovesTheirOwnSession(t *testing.T) {
	const roleAdmin = "system:serviceaccount:pay-web:vela-role-admin"
	ann := who{user: "oidc:ann"}
	links := linked(`{"people":[{"names":["oidc:ann","ann"]},{"names":["oidc:bob","bob"]}]}`)
	for name, c := range map[string]struct {
		count   int
		by      []who
		opens   bool
		message string
	}{
		"somebody else":                        {1, []who{{user: "cal"}}, true, ""},
		"their own username":                   {1, []who{ann}, false, "their own"},
		"another name of theirs":               {1, []who{{user: "ann"}}, false, "their own"},
		"a role they assumed":                  {1, []who{{roleAdmin, "JTI=anns"}}, false, "their own"},
		"a role somebody else assumed":         {1, []who{{roleAdmin, "JTI=bobs"}}, true, "approved by oidc:bob as vela-role-admin"},
		"a role with no session to match":      {1, []who{{roleAdmin, "JTI=gone"}}, false, "nobody can be named"},
		"a role with no credential":            {1, []who{{user: roleAdmin}}, false, "nobody can be named"},
		"one person twice, by two names":       {2, []who{{user: "bob"}, {user: "oidc:bob"}}, false, "1 of 2"},
		"one person twice, in and out of role": {2, []who{{user: "bob"}, {roleAdmin, "JTI=bobs"}}, false, "1 of 2"},
		"two people in one role":               {2, []who{{roleAdmin, "JTI=cals"}, {roleAdmin, "JTI=bobs"}}, true, "approved by cal as vela-role-admin, oidc:bob as vela-role-admin"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			objs := []client.Object{links, sessionOf(t, "asked", ann, ""), sessionOf(t, "anns", ann, "JTI=anns"),
				sessionOf(t, "bobs", who{user: "oidc:bob"}, "JTI=bobs"), sessionOf(t, "cals", who{user: "cal"}, "JTI=cals")}
			for i, by := range c.by {
				objs = append(objs, &accessv1alpha1.AccessApproval{ObjectMeta: metav1.ObjectMeta{Namespace: "pay-web", Name: fmt.Sprintf("a%d", i), Annotations: by.annotations()},
					Spec: accessv1alpha1.AccessApprovalSpec{Session: "asked", Decision: accessv1alpha1.DecisionApprove}})
			}
			cl, s := approvals(t, c.count, nil, objs...)
			key := client.ObjectKey{Namespace: "pay-web", Name: "asked"}
			_, err := s.Reconcile(ctx, reconcile.Request{NamespacedName: key})
			require.NoError(t, err)
			got := &accessv1alpha1.AccessSession{}
			require.NoError(t, cl.Get(ctx, key, got))
			if c.opens {
				require.Equal(t, accessv1alpha1.SessionOpen, got.Status.Phase, got.Status.Message)
				require.Contains(t, got.Status.Message, c.message)
				return
			}
			require.Equal(t, accessv1alpha1.SessionPending, got.Status.Phase, got.Status.Message)
			require.Contains(t, got.Status.Message, c.message)
		})
	}
}

func TestADenialCountsWithNobodyToName(t *testing.T) {
	cl, s := approvals(t, 1, nil, sessionOf(t, "asked", who{user: "ann"}, ""),
		&accessv1alpha1.AccessApproval{ObjectMeta: metav1.ObjectMeta{Namespace: "pay-web", Name: "a", Annotations: who{user: "system:serviceaccount:pay-web:vela-role-admin"}.annotations()},
			Spec: accessv1alpha1.AccessApprovalSpec{Session: "asked", Decision: accessv1alpha1.DecisionDeny}})
	key := client.ObjectKey{Namespace: "pay-web", Name: "asked"}
	_, err := s.Reconcile(context.Background(), reconcile.Request{NamespacedName: key})
	require.NoError(t, err)
	got := &accessv1alpha1.AccessSession{}
	require.NoError(t, cl.Get(context.Background(), key, got))
	require.Equal(t, accessv1alpha1.SessionDenied, got.Status.Phase, got.Status.Message)
}

func TestAnApprovalWaitsWhileTheLinksCannotBeRead(t *testing.T) {
	cl, s := approvals(t, 1, nil, linked(`{"people":"ann"}`), sessionOf(t, "asked", who{user: "ann"}, ""),
		&accessv1alpha1.AccessApproval{ObjectMeta: metav1.ObjectMeta{Namespace: "pay-web", Name: "a", Annotations: who{user: "bob"}.annotations()},
			Spec: accessv1alpha1.AccessApprovalSpec{Session: "asked", Decision: accessv1alpha1.DecisionApprove}})
	key := client.ObjectKey{Namespace: "pay-web", Name: "asked"}
	_, err := s.Reconcile(context.Background(), reconcile.Request{NamespacedName: key})
	require.ErrorContains(t, err, "identity-links")
	got := &accessv1alpha1.AccessSession{}
	require.NoError(t, cl.Get(context.Background(), key, got))
	require.NotEqual(t, accessv1alpha1.SessionOpen, got.Status.Phase)
}

func TestALimitCountsAPersonByAllTheirNames(t *testing.T) {
	links := linked(`{"people":[{"names":["oidc:ann","ann"]}]}`)
	earlier := sessionOf(t, "earlier", who{user: "oidc:ann"}, "JTI=anns")
	for user, phase := range map[string]accessv1alpha1.SessionPhase{"ann": accessv1alpha1.SessionDenied, "bob": accessv1alpha1.SessionOpen} {
		cl, s := approvals(t, 0, []accessv1alpha1.SessionLimit{{Count: 1, Per: metav1.Duration{Duration: time.Hour}}}, links, earlier.DeepCopy(), sessionOf(t, "asked", who{user: user}, ""))
		key := client.ObjectKey{Namespace: "pay-web", Name: "asked"}
		_, err := s.Reconcile(context.Background(), reconcile.Request{NamespacedName: key})
		require.NoError(t, err)
		got := &accessv1alpha1.AccessSession{}
		require.NoError(t, cl.Get(context.Background(), key, got))
		require.Equal(t, phase, got.Status.Phase, user+": "+got.Status.Message)
	}
}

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
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
)

// minTokenSeconds is the TokenRequest API's shortest token.
const minTokenSeconds = 600

// Sessions is vela-access-sessions: it opens an AccessSession by checking assume and the role's conditions, then
// mints a token for the role's ServiceAccount, bound to a Secret of the session's, and seals it to the requester.
// Reader is the manager's cache; Writer acts as the minter, which admission lets mint only role tokens.
type Sessions struct {
	Reader client.Reader
	Writer client.Client
	Now    func() time.Time
}

// Reconcile implements reconcile.Reconciler.
func (s *Sessions) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	var sess accessv1alpha1.AccessSession
	if err := s.Reader.Get(ctx, req.NamespacedName, &sess); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	if sess.DeletionTimestamp != nil {
		return reconcile.Result{}, nil
	}
	now := s.now()
	switch sess.Status.Phase {
	case accessv1alpha1.SessionExpired, accessv1alpha1.SessionEnded, accessv1alpha1.SessionDenied:
		return reconcile.Result{}, nil
	case accessv1alpha1.SessionOpen:
		if sess.Status.ExpiresAt != nil && now.Before(sess.Status.ExpiresAt.Time) {
			return reconcile.Result{RequeueAfter: sess.Status.ExpiresAt.Sub(now)}, nil
		}
		// The API server has already stopped accepting the token; the Secret goes with it.
		secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: sess.Namespace, Name: sessions.SecretName(sess.Name)}}
		if err := s.Writer.Delete(ctx, secret); client.IgnoreNotFound(err) != nil {
			return reconcile.Result{}, err
		}
		return reconcile.Result{}, s.setStatus(ctx, &sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionExpired,
			Message: "the session reached its end", ExpiresAt: sess.Status.ExpiresAt, CredentialID: sess.Status.CredentialID})
	}

	role, msg, err := s.check(ctx, &sess)
	if err != nil {
		return reconcile.Result{}, err
	}
	if msg != "" {
		phase := accessv1alpha1.SessionDenied
		if role != nil && role.Spec.RequireApproval != nil {
			phase = accessv1alpha1.SessionPending
		}
		return reconcile.Result{}, s.setStatus(ctx, &sess, accessv1alpha1.AccessSessionStatus{Phase: phase, Message: msg})
	}
	return s.open(ctx, &sess, role, now)
}

// check returns why a session cannot open, or "" when it can.
func (s *Sessions) check(ctx context.Context, sess *accessv1alpha1.AccessSession) (*accessv1alpha1.AccessRole, string, error) {
	user := sess.Annotations[sessions.AnnotationUser]
	if user == "" {
		return nil, "no requester is recorded on the session", nil
	}
	var role accessv1alpha1.AccessRole
	if err := s.Reader.Get(ctx, client.ObjectKey{Namespace: sess.Namespace, Name: sess.Spec.Role}, &role); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, fmt.Sprintf("there is no AccessRole %s in %s", sess.Spec.Role, sess.Namespace), nil
		}
		return nil, "", err
	}
	sar := &authzv1.SubjectAccessReview{Spec: authzv1.SubjectAccessReviewSpec{
		User: user, Groups: sessions.SplitGroups(sess.Annotations[sessions.AnnotationGroups]),
		ResourceAttributes: &authzv1.ResourceAttributes{Namespace: sess.Namespace, Verb: access.VerbAssume,
			Group: "access.oam.dev", Resource: "roles", Name: role.Name}}}
	if err := s.Writer.Create(ctx, sar); err != nil {
		return nil, "", err
	}
	limit := role.Spec.MaxDuration.Duration
	if limit == 0 || limit > sessions.MaxDuration {
		limit = sessions.MaxDuration
	}
	switch {
	case !sar.Status.Allowed:
		return &role, fmt.Sprintf("%s may not assume %s: it needs assume on roles.access.oam.dev/%s", user, role.Name, role.Name), nil
	case sess.Spec.Duration.Duration > limit:
		return &role, fmt.Sprintf("%s is longer than %s allows (%s)", sess.Spec.Duration.Duration, role.Name, limit), nil
	case sess.Spec.Duration.Duration < minTokenSeconds*time.Second:
		return &role, fmt.Sprintf("a session lasts at least %s, the shortest token Kubernetes mints", minTokenSeconds*time.Second), nil
	case role.Spec.RequireReason && sess.Spec.Reason == "":
		return &role, role.Name + " needs a reason", nil
	case role.Spec.RequireApproval != nil:
		return &role, "waiting for approval: approvals are not built yet", nil
	}
	return &role, "", nil
}

func (s *Sessions) open(ctx context.Context, sess *accessv1alpha1.AccessSession, role *accessv1alpha1.AccessRole, now time.Time) (reconcile.Result, error) {
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: sess.Namespace, Name: sessions.SecretName(sess.Name),
		Labels: map[string]string{sessions.LabelSession: sess.Name}}}
	if err := controllerutil.SetOwnerReference(sess, secret, s.Writer.Scheme()); err != nil {
		return reconcile.Result{}, err
	}
	if err := s.Writer.Create(ctx, secret); err != nil {
		if !apierrors.IsAlreadyExists(err) {
			return reconcile.Result{}, err
		}
		// A Secret of a session that never opened: start again with a fresh one, so the token binds to its UID.
		if err := s.Writer.Delete(ctx, secret); client.IgnoreNotFound(err) != nil {
			return reconcile.Result{}, err
		}
		return reconcile.Result{Requeue: true}, nil
	}
	sa := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: sess.Namespace, Name: sessions.RoleAccount(role.Name)}}
	tr := &authnv1.TokenRequest{Spec: authnv1.TokenRequestSpec{
		ExpirationSeconds: ptr.To(int64(sess.Spec.Duration.Seconds())),
		BoundObjectRef:    &authnv1.BoundObjectReference{APIVersion: "v1", Kind: "Secret", Name: secret.Name, UID: secret.UID}}}
	if err := s.Writer.SubResource("token").Create(ctx, sa, tr); err != nil {
		_ = s.Writer.Delete(ctx, secret)
		return reconcile.Result{}, s.setStatus(ctx, sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionDenied,
			Message: "minting the token failed: " + err.Error()})
	}
	sealed, err := sessions.Seal(sess.Spec.PublicKey, tr.Status.Token)
	if err != nil {
		_ = s.Writer.Delete(ctx, secret)
		return reconcile.Result{}, s.setStatus(ctx, sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionDenied, Message: err.Error()})
	}
	expires := tr.Status.ExpirationTimestamp
	err = s.setStatus(ctx, sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionOpen,
		Message: "acting as " + sa.Name, ExpiresAt: &expires, TokenSecret: secret.Name, SealedToken: sealed,
		CredentialID: sessions.CredentialID(tr.Status.Token)})
	return reconcile.Result{RequeueAfter: expires.Sub(now)}, err
}

func (s *Sessions) setStatus(ctx context.Context, sess *accessv1alpha1.AccessSession, st accessv1alpha1.AccessSessionStatus) error {
	sess.Status = st
	return s.Writer.Status().Update(ctx, sess)
}

func (s *Sessions) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// SetupWithManager watches sessions.
func (s *Sessions) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).Named("vela-access-sessions").
		For(&accessv1alpha1.AccessSession{}).
		Complete(s)
}

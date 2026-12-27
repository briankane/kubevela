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
	"errors"
	"fmt"
	"sort"
	"strings"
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
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
)

// minTokenSeconds is the TokenRequest API's shortest token.
const minTokenSeconds = 600

// minKeep is the least time a finished session is kept, as the record of who held what.
const minKeep = 24 * time.Hour

// settling is how long a new session waits for its role, the requester's binding to assume it and its ServiceAccount,
// which the Tenant controller may still be writing, before it is denied for want of them.
const settling, settlingRetry = 10 * time.Second, 2 * time.Second

func isSettling(sess *accessv1alpha1.AccessSession, now time.Time) bool {
	return now.Sub(sess.CreationTimestamp.Time) < settling
}

// Sessions is vela-access-sessions: it opens an AccessSession by checking assume and the role's conditions (reason,
// limits, approval), then mints a token for the role's ServiceAccount, bound to a Secret of the session's, and seals
// it to the requester. A finished session is kept until no limit's window reaches it, then removed.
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
	endedBy := sess.Annotations[accessv1alpha1.AnnotationEnd]
	ending := endedBy != ""
	switch sess.Status.Phase {
	case accessv1alpha1.SessionExpired, accessv1alpha1.SessionEnded, accessv1alpha1.SessionDenied:
		return s.forget(ctx, &sess, now)
	case accessv1alpha1.SessionOpen:
		if ending {
			return reconcile.Result{Requeue: true}, s.close(ctx, &sess, accessv1alpha1.SessionEnded, "ended by "+endedBy)
		}
		if sess.Status.ExpiresAt != nil && now.Before(sess.Status.ExpiresAt.Time) {
			return reconcile.Result{RequeueAfter: sess.Status.ExpiresAt.Sub(now)}, nil
		}
		// The API server has already stopped accepting the token; the Secret goes with it.
		return reconcile.Result{Requeue: true}, s.close(ctx, &sess, accessv1alpha1.SessionExpired, "the session reached its end")
	}
	if ending {
		return reconcile.Result{Requeue: true}, s.setStatus(ctx, &sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionEnded,
			Message: "withdrawn by " + endedBy})
	}

	role, msg, err := s.check(ctx, &sess, now)
	if err != nil {
		return reconcile.Result{}, err
	}
	if msg != "" {
		if role == nil && sess.Annotations[sessions.AnnotationUser] != "" && isSettling(&sess, now) {
			return reconcile.Result{RequeueAfter: settlingRetry}, nil
		}
		return reconcile.Result{Requeue: true}, s.setStatus(ctx, &sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionDenied, Message: msg})
	}
	if a := approvalFor(&sess, role); a != nil {
		wait, msg, by, err := s.approval(ctx, &sess, a, now)
		if err != nil || wait > 0 {
			if err == nil && (sess.Status.Phase != accessv1alpha1.SessionPending || sess.Status.Message != msg) {
				err = s.setStatus(ctx, &sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionPending, Message: msg})
			}
			return reconcile.Result{RequeueAfter: wait}, err
		}
		if msg != "" {
			phase := accessv1alpha1.SessionDenied
			if strings.HasPrefix(msg, "not approved") {
				phase = accessv1alpha1.SessionExpired
			}
			return reconcile.Result{Requeue: true}, s.setStatus(ctx, &sess, accessv1alpha1.AccessSessionStatus{Phase: phase, Message: msg})
		}
		return s.open(ctx, &sess, role, now, strings.Join(by, ", "))
	}
	return s.open(ctx, &sess, role, now, "")
}

// close revokes an open session's token by deleting its Secret, and records how it ended.
func (s *Sessions) close(ctx context.Context, sess *accessv1alpha1.AccessSession, phase accessv1alpha1.SessionPhase, msg string) error {
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: sess.Namespace, Name: sessions.SecretName(sess.Name)}}
	if err := s.Writer.Delete(ctx, secret); client.IgnoreNotFound(err) != nil {
		return err
	}
	return s.setStatus(ctx, sess, accessv1alpha1.AccessSessionStatus{Phase: phase, Message: msg,
		ExpiresAt: sess.Status.ExpiresAt, CredentialID: sess.Status.CredentialID})
}

// forget removes a finished session, and its approvals, once no limit's window reaches back to it.
func (s *Sessions) forget(ctx context.Context, sess *accessv1alpha1.AccessSession, now time.Time) (reconcile.Result, error) {
	keep := minKeep
	var role accessv1alpha1.AccessRole
	if err := s.Reader.Get(ctx, client.ObjectKey{Namespace: sess.Namespace, Name: sess.Spec.Role}, &role); err == nil {
		for _, l := range role.Spec.Limits {
			if l.Per.Duration > keep {
				keep = l.Per.Duration
			}
		}
	}
	if until := sess.CreationTimestamp.Add(keep); now.Before(until) {
		return reconcile.Result{RequeueAfter: until.Sub(now)}, nil
	}
	approvals, err := s.approvals(ctx, sess)
	if err != nil {
		return reconcile.Result{}, err
	}
	for i := range approvals {
		if err := s.Writer.Delete(ctx, &approvals[i]); client.IgnoreNotFound(err) != nil {
			return reconcile.Result{}, err
		}
	}
	return reconcile.Result{}, client.IgnoreNotFound(s.Writer.Delete(ctx, sess))
}

func (s *Sessions) approvals(ctx context.Context, sess *accessv1alpha1.AccessSession) ([]accessv1alpha1.AccessApproval, error) {
	var list accessv1alpha1.AccessApprovalList
	if err := s.Reader.List(ctx, &list, client.InNamespace(sess.Namespace)); err != nil {
		return nil, err
	}
	var out []accessv1alpha1.AccessApproval
	for _, a := range list.Items {
		if a.Spec.Session == sess.Name {
			out = append(out, a)
		}
	}
	return out, nil
}

// approvalFor is what a session waits for: an exemption from someone above the role when it asks to pass the limits
// (the role's usual approvers do not count then), else the role's own approval, if any.
func approvalFor(sess *accessv1alpha1.AccessSession, role *accessv1alpha1.AccessRole) *accessv1alpha1.Approval {
	a := role.Spec.RequireApproval
	if !sess.Spec.Exemption {
		return a
	}
	ex := &accessv1alpha1.Approval{Count: 1, Approvers: role.Spec.ExemptionApprovers}
	if a != nil {
		ex.Count, ex.ExpiresAfter = a.Count, a.ExpiresAfter
	}
	return ex
}

func verbFor(sess *accessv1alpha1.AccessSession) string {
	if sess.Spec.Exemption {
		return access.VerbExempt
	}
	return access.VerbApprove
}

// approval counts the answers of approvers who may approve the role, never the requester's own. It returns how long
// to wait for more, or why the session cannot open ("" with no wait when it is approved).
func (s *Sessions) approval(ctx context.Context, sess *accessv1alpha1.AccessSession, a *accessv1alpha1.Approval, now time.Time) (wait time.Duration, msg string, by []string, err error) {
	answers, err := s.approvals(ctx, sess)
	if err != nil {
		return 0, "", nil, err
	}
	need := a.Count
	if need < 1 {
		need = 1
	}
	links, err := people.LoadLinks(ctx, s.Reader)
	if err != nil {
		return 0, "", nil, err
	}
	asked, _, err := s.person(ctx, links, sess)
	if err != nil {
		return 0, "", nil, err
	}
	approvers := map[string]bool{}
	var passed []string
	for i := range answers {
		ans := &answers[i]
		who := ans.Annotations[sessions.AnnotationUser]
		if who == "" {
			continue
		}
		person, name, err := s.person(ctx, links, ans)
		if err != nil {
			return 0, "", nil, err
		}
		switch named := person != "" && asked != ""; {
		case named && person == asked:
			passed = append(passed, "the answer from "+name+" is their own, so it does not count")
			continue
		case !named && ans.Spec.Decision != accessv1alpha1.DecisionDeny:
			passed = append(passed, "nobody can be named for "+unnamed(asked, sess, ans)+", so it does not count")
			continue
		}
		if approvers[person] {
			continue
		}
		ok, err := s.may(ctx, who, ans.Annotations[sessions.AnnotationGroups], verbFor(sess), sess)
		if err != nil {
			return 0, "", nil, err
		}
		if !ok {
			continue
		}
		if ans.Spec.Decision == accessv1alpha1.DecisionDeny {
			return 0, "denied by " + name, nil, nil
		}
		approvers[person] = true
		by = append(by, name)
	}
	if len(approvers) >= need {
		sort.Strings(by)
		return 0, "", by, nil
	}
	lapse := a.ExpiresAfter.Duration
	if lapse == 0 {
		lapse = time.Hour
	}
	until := sess.CreationTimestamp.Add(lapse)
	if !now.Before(until) {
		return 0, fmt.Sprintf("not approved within %s", short(lapse)), nil, nil
	}
	what := "approval"
	if sess.Spec.Exemption {
		what = "an exemption from the limits"
	}
	msg = fmt.Sprintf("waiting for %s (%d of %d)", what, len(approvers), need)
	if len(passed) > 0 {
		msg += ": " + strings.Join(passed, "; ")
	}
	return until.Sub(now), msg, nil, nil
}

// person is who made obj, a session or an answer to one, the same for all of their usernames, and what to call them:
// their username, and the role they were in. With nobody to name, person is "".
func (s *Sessions) person(ctx context.Context, links people.Links, obj client.Object) (person, name string, err error) {
	a := obj.GetAnnotations()
	who := a[sessions.AnnotationUser]
	user, err := people.Username(ctx, s.Reader, who, a[sessions.AnnotationCredential])
	if errors.Is(err, people.ErrUnnamed) {
		return "", who, nil
	}
	if _, role, ok := sessions.RoleOf(who); ok {
		return links.Person(user), user + " as " + sessions.RoleAccount(role), err
	}
	return links.Person(user), user, err
}

// unnamed is the username with nobody behind it: the requester's, or else the answer's.
func unnamed(asked string, sess, answer client.Object) string {
	if asked == "" {
		return sess.GetAnnotations()[sessions.AnnotationUser]
	}
	return answer.GetAnnotations()[sessions.AnnotationUser]
}

// may asks the API server whether user may verb the session's role.
func (s *Sessions) may(ctx context.Context, user, groups, verb string, sess *accessv1alpha1.AccessSession) (bool, error) {
	sar := &authzv1.SubjectAccessReview{Spec: authzv1.SubjectAccessReviewSpec{
		User: user, Groups: sessions.SplitGroups(groups),
		ResourceAttributes: &authzv1.ResourceAttributes{Namespace: sess.Namespace, Verb: verb,
			Group: "access.oam.dev", Resource: "roles", Name: sess.Spec.Role}}}
	if err := s.Writer.Create(ctx, sar); err != nil {
		return false, err
	}
	return sar.Status.Allowed, nil
}

// overLimit says which of the role's limits the session would pass, counting the namespace's sessions created in
// each window, other than denied ones.
func (s *Sessions) overLimit(ctx context.Context, sess *accessv1alpha1.AccessSession, role *accessv1alpha1.AccessRole, now time.Time) (string, error) {
	if len(role.Spec.Limits) == 0 {
		return "", nil
	}
	var list accessv1alpha1.AccessSessionList
	if err := s.Reader.List(ctx, &list, client.InNamespace(sess.Namespace)); err != nil {
		return "", err
	}
	links, err := people.LoadLinks(ctx, s.Reader)
	if err != nil {
		return "", err
	}
	user := sess.Annotations[sessions.AnnotationUser]
	asked, _, err := s.person(ctx, links, sess)
	if err != nil {
		return "", err
	}
	mine := make([]bool, len(list.Items))
	for i := range list.Items {
		person, _, err := s.person(ctx, links, &list.Items[i])
		if err != nil {
			return "", err
		}
		mine[i] = person == asked
	}
	for _, l := range role.Spec.Limits {
		n := 0
		for i, o := range list.Items {
			if o.Name == sess.Name || o.Status.Phase == accessv1alpha1.SessionDenied || o.Status.Phase == "" ||
				o.CreationTimestamp.Time.Before(now.Add(-l.Per.Duration)) {
				continue
			}
			same := o.Spec.Role == sess.Spec.Role
			switch l.Scope {
			case accessv1alpha1.LimitPerson:
				if !mine[i] {
					continue
				}
			case accessv1alpha1.LimitRole:
				if !same {
					continue
				}
			default:
				if !mine[i] || !same {
					continue
				}
			}
			n++
		}
		if n >= l.Count {
			who := user + " has had"
			if l.Scope == accessv1alpha1.LimitRole {
				who = "there have been"
			}
			what := plural(n, "session") + " of " + role.Name
			if l.Scope == accessv1alpha1.LimitPerson {
				what = plural(n, "session")
			}
			return fmt.Sprintf("%s %d %s in %s, the limit", who, n, what, short(l.Per.Duration)), nil
		}
	}
	return "", nil
}

// check returns why a session cannot open, or "" when it can. The role is nil where it, or the right to assume it, is
// missing.
func (s *Sessions) check(ctx context.Context, sess *accessv1alpha1.AccessSession, now time.Time) (*accessv1alpha1.AccessRole, string, error) {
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
	allowed, err := s.may(ctx, user, sess.Annotations[sessions.AnnotationGroups], access.VerbAssume, sess)
	if err != nil {
		return nil, "", err
	}
	limit := role.Spec.MaxDuration.Duration
	if limit == 0 || limit > sessions.MaxDuration {
		limit = sessions.MaxDuration
	}
	switch {
	case !allowed:
		return nil, fmt.Sprintf("%s may not assume %s: it needs assume on roles.access.oam.dev/%s", user, role.Name, role.Name), nil
	case sess.Spec.Duration.Duration > limit:
		return &role, fmt.Sprintf("%s is longer than %s allows (%s)", sess.Spec.Duration.Duration, role.Name, limit), nil
	case sess.Spec.Duration.Duration < minTokenSeconds*time.Second:
		return &role, fmt.Sprintf("a session lasts at least %s, the shortest token Kubernetes mints", minTokenSeconds*time.Second), nil
	case role.Spec.RequireReason && sess.Spec.Reason == "":
		return &role, role.Name + " needs a reason", nil
	case sess.Spec.Exemption && sess.Spec.Reason == "":
		return &role, "an exemption from the limits needs a reason", nil
	case sess.Spec.Exemption && len(role.Spec.ExemptionApprovers) == 0:
		return &role, role.Name + " has nobody who may grant an exemption from its limits", nil
	}
	// A session is counted against the limits when asked for, not again while it waits; one asking for an exemption
	// waits for it instead.
	if sess.Status.Phase == "" && !sess.Spec.Exemption {
		msg, err := s.overLimit(ctx, sess, &role, now)
		return &role, msg, err
	}
	return &role, "", nil
}

func (s *Sessions) open(ctx context.Context, sess *accessv1alpha1.AccessSession, role *accessv1alpha1.AccessRole, now time.Time, approvers string) (reconcile.Result, error) {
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
		if isSettling(sess, now) {
			return reconcile.Result{RequeueAfter: settlingRetry}, nil
		}
		return reconcile.Result{}, s.setStatus(ctx, sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionDenied,
			Message: "minting the token failed: " + err.Error()})
	}
	sealed, err := sessions.Seal(sess.Spec.PublicKey, tr.Status.Token)
	if err != nil {
		_ = s.Writer.Delete(ctx, secret)
		return reconcile.Result{}, s.setStatus(ctx, sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionDenied, Message: err.Error()})
	}
	expires := tr.Status.ExpirationTimestamp
	msg := "acting as " + sa.Name
	if approvers != "" {
		msg += ", approved by " + approvers
	}
	err = s.setStatus(ctx, sess, accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionOpen,
		Message: msg, ExpiresAt: &expires, TokenSecret: secret.Name, SealedToken: sealed,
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
		Watches(&accessv1alpha1.AccessApproval{}, handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
			a, ok := o.(*accessv1alpha1.AccessApproval)
			if !ok {
				return nil
			}
			return []reconcile.Request{{NamespacedName: client.ObjectKey{Namespace: a.Namespace, Name: a.Spec.Session}}}
		})).
		Complete(s)
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// short writes a duration as people do: 24h, 1h30m, 15m.
func short(d time.Duration) string {
	out := d.String()
	if strings.HasSuffix(out, "m0s") {
		out = strings.TrimSuffix(out, "0s")
	}
	if strings.HasSuffix(out, "h0m") {
		out = strings.TrimSuffix(out, "0m")
	}
	return out
}

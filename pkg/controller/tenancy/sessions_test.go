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
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestAssumedRoles(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	no := false
	e.create(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: group("acme-platform")}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme", StandingGrants: &no,
			Admins:  []v1alpha1.TenantAdmin{{Subject: group("payments-leads")}},
			Members: []v1alpha1.Member{{Subject: group("payments-oncall"), Role: v1alpha1.ProjectRoleOperator}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			Members: []v1alpha1.Member{{Subject: group("api-devs"), Role: v1alpha1.ProjectRoleDeveloper},
				{Subject: rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: "ci", Name: "deployer"}, Role: v1alpha1.ProjectRoleDeveloper}}}},
	)
	e.reconcile()

	now := time.Now()
	roles, minter, sess := e.sessionKit(&now)

	t.Run("members assume instead of holding", func(t *testing.T) {
		got := e.bindings("payments-api")
		if got["vela-project-developer"] != "deployer" || got["vela-project-operator"] != "" {
			t.Errorf("standing bindings %v: only the ServiceAccount member keeps its role", got)
		}
		if !strings.Contains(got["vela-project-admin"], "payments-leads") {
			t.Errorf("tenant admins keep theirs: %v", got)
		}
		var list accessv1alpha1.AccessRoleList
		_ = e.admin.List(ctx, &list, client.InNamespace("payments-api"))
		var names []string
		for _, r := range list.Items {
			names = append(names, r.Name+"="+r.Spec.AssumableBy[0].Name)
		}
		if strings.Join(names, ",") != "developer=api-devs,operator=payments-oncall" {
			t.Errorf("AccessRoles %v", names)
		}
	})

	for _, n := range []string{"developer", "operator"} {
		if _, err := roles.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Namespace: "payments-api", Name: n}}); err != nil {
			t.Fatal(err)
		}
	}
	extra := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "careful"},
		Spec: accessv1alpha1.AccessRoleSpec{Role: "developer", MaxDuration: metav1.Duration{Duration: 20 * time.Minute}, RequireReason: true,
			AssumableBy: []rbacv1.Subject{group("api-devs")}}}

	// pat writes everything in the project, as a project reached with use does through vela-project-user.
	e.create(&rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "pat-writes"},
		RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: tenancy.RoleProjectUser},
		Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: "pat"}}})
	t.Run("a project's roles are its tenant admins'", func(t *testing.T) {
		try := 0
		refused(t, "a project writer", "only Tenant payments's admins", func() error {
			// A fresh name each time: the guard loads a moment after it is written.
			try++
			r := extra.DeepCopy()
			r.Name = fmt.Sprintf("by-pat-%d", try)
			return e.as("pat", "api-admins").Create(ctx, r)
		})
		eventually(t, "a tenant admin", func() error { return e.as("lee", "payments-leads").Create(ctx, extra.DeepCopy()) })
		refused(t, "editing the controller's", "the Tenant controller's", func() error {
			var r accessv1alpha1.AccessRole
			_ = e.admin.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: "developer"}, &r)
			r.Spec.AssumableBy = append(r.Spec.AssumableBy, group("everyone"))
			return e.as("lee", "payments-leads").Update(ctx, &r)
		})
	})
	if _, err := roles.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Namespace: "payments-api", Name: "careful"}}); err != nil {
		t.Fatal(err)
	}

	open := func(t *testing.T, name, role, user string, groups []string, d time.Duration, reason string) (*accessv1alpha1.AccessSession, string) {
		t.Helper()
		pub, priv, _ := sessions.NewKey()
		s := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: name,
			Annotations: map[string]string{sessions.AnnotationUser: user, sessions.AnnotationGroups: sessions.JoinGroups(append(groups, "system:authenticated"))}},
			Spec: accessv1alpha1.AccessSessionSpec{Role: role, Duration: metav1.Duration{Duration: d}, Reason: reason, PublicKey: pub}}
		eventually(t, "creating "+name, func() error { return e.as(user, groups...).Create(ctx, s) })
		key := client.ObjectKeyFromObject(s)
		// Until it settles: once open, the test's clock may already be past its end.
		clock := now
		for i := 0; i < 60 && (i == 0 || s.Status.Phase == ""); i++ {
			res, err := sess.Reconcile(ctx, reconcile.Request{NamespacedName: key})
			if err != nil {
				t.Fatalf("reconcile %s: %v", name, err)
			}
			_ = e.admin.Get(ctx, key, s)
			now = now.Add(res.RequeueAfter)
		}
		now = clock
		if s.Status.Phase != accessv1alpha1.SessionOpen {
			return s, ""
		}
		tok, err := sessions.Open(pub, priv, s.Status.SealedToken)
		if err != nil {
			t.Fatal(err)
		}
		return s, tok
	}
	whoami := func(token string) (string, error) {
		cfg := rest.AnonymousClientConfig(e.cfg)
		cfg.BearerToken = token
		r, err := kubernetes.NewForConfigOrDie(cfg).AuthenticationV1().SelfSubjectReviews().Create(ctx, &authnv1.SelfSubjectReview{}, metav1.CreateOptions{})
		if err != nil {
			return "", err
		}
		return r.Status.UserInfo.Username, nil
	}
	canI := func(token, ns string) bool {
		cfg := rest.AnonymousClientConfig(e.cfg)
		cfg.BearerToken = token
		r, err := kubernetes.NewForConfigOrDie(cfg).AuthorizationV1().SelfSubjectAccessReviews().Create(ctx, &authzv1.SelfSubjectAccessReview{
			Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{Namespace: ns, Verb: "create", Group: "core.oam.dev", Resource: "applications"}}}, metav1.CreateOptions{})
		return err == nil && r.Status.Allowed
	}

	t.Run("a session acts as the role, only in its project", func(t *testing.T) {
		s, tok := open(t, "ann-dev", "developer", "ann", []string{"api-devs"}, 30*time.Minute, "")
		if tok == "" {
			t.Fatalf("not open: %s %s", s.Status.Phase, s.Status.Message)
		}
		if who, err := whoami(tok); err != nil || who != "system:serviceaccount:payments-api:vela-role-developer" {
			t.Errorf("token is %q, %v", who, err)
		}
		if !canI(tok, "payments-api") || canI(tok, "default") {
			t.Error("a developer session deploys in its project and nowhere else")
		}
		if !strings.HasPrefix(s.Status.CredentialID, "JTI=") || s.Status.ExpiresAt == nil {
			t.Errorf("status %+v", s.Status)
		}
		// Deleting the bound Secret (as the session's deletion does) stops the token at once.
		_ = e.admin.Delete(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: s.Status.TokenSecret}})
		// The API server caches a good token for ten seconds, so revocation lands within that.
		deadline := time.Now().Add(15 * time.Second)
		for {
			if _, err := whoami(tok); err != nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the token still works after its Secret went")
			}
			time.Sleep(500 * time.Millisecond)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		for _, c := range []struct {
			name, role, user string
			groups           []string
			d                time.Duration
			reason, want     string
		}{
			{"bob-dev", "developer", "bob", []string{"strangers"}, 30 * time.Minute, "", "may not assume developer"},
			{"ann-op", "operator", "ann", []string{"api-devs"}, 30 * time.Minute, "", "may not assume operator"},
			{"ann-long", "developer", "ann", []string{"api-devs"}, 2 * time.Hour, "", "longer than developer allows"},
			{"ann-careful", "careful", "ann", []string{"api-devs"}, 15 * time.Minute, "", "careful needs a reason"},
			{"ann-short", "developer", "ann", []string{"api-devs"}, time.Minute, "", "at least 10m0s"},
		} {
			s, tok := open(t, c.name, c.role, c.user, c.groups, c.d, c.reason)
			if tok != "" || s.Status.Phase != accessv1alpha1.SessionDenied || !strings.Contains(s.Status.Message, c.want) {
				t.Errorf("%s: %s %q, want Denied %q", c.name, s.Status.Phase, s.Status.Message, c.want)
			}
		}
		if s, tok := open(t, "ann-careful-2", "careful", "ann", []string{"api-devs"}, 15*time.Minute, "INC-42"); tok == "" {
			t.Errorf("with a reason: %s %s", s.Status.Phase, s.Status.Message)
		}
	})

	t.Run("expiry", func(t *testing.T) {
		s, tok := open(t, "ann-expires", "developer", "ann", []string{"api-devs"}, 10*time.Minute, "")
		if tok == "" {
			t.Fatal("not open")
		}
		now = now.Add(11 * time.Minute)
		if _, err := sess.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(s)}); err != nil {
			t.Fatal(err)
		}
		_ = e.admin.Get(ctx, client.ObjectKeyFromObject(s), s)
		var sec corev1.Secret
		if s.Status.Phase != accessv1alpha1.SessionExpired || e.admin.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: s.Status.TokenSecret}, &sec) == nil {
			t.Errorf("after its end: %s, Secret kept", s.Status.Phase)
		}
	})

	gated := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "gated"},
		Spec: accessv1alpha1.AccessRoleSpec{Role: "developer", MaxDuration: metav1.Duration{Duration: time.Hour},
			AssumableBy: []rbacv1.Subject{group("api-devs")},
			RequireApproval: &accessv1alpha1.Approval{Approvers: []rbacv1.Subject{group("payments-leads"), group("api-devs")}, Count: 1,
				ExpiresAfter: metav1.Duration{Duration: time.Hour}}}}
	limited := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "limited"},
		Spec: accessv1alpha1.AccessRoleSpec{Role: "developer", MaxDuration: metav1.Duration{Duration: time.Hour},
			AssumableBy:        []rbacv1.Subject{group("api-devs")},
			Limits:             []accessv1alpha1.SessionLimit{{Count: 2, Per: metav1.Duration{Duration: 24 * time.Hour}, Scope: accessv1alpha1.LimitPersonAndRole}},
			ExemptionApprovers: []rbacv1.Subject{group("payments-leads"), group("duty-managers")}}}
	for _, r := range []*accessv1alpha1.AccessRole{gated, limited} {
		eventually(t, "a tenant admin writing "+r.Name, func() error { return e.as("lee", "payments-leads").Create(ctx, r.DeepCopy()) })
		if _, err := roles.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(r)}); err != nil {
			t.Fatal(err)
		}
	}
	reconcileSession := func(t *testing.T, name string) *accessv1alpha1.AccessSession {
		t.Helper()
		key := client.ObjectKey{Namespace: "payments-api", Name: name}
		var s accessv1alpha1.AccessSession
		_ = e.admin.Get(ctx, key, &s)
		before := s.Status.Phase
		for i := 0; i < 3 && s.Status.Phase == before; i++ {
			if _, err := sess.Reconcile(ctx, reconcile.Request{NamespacedName: key}); err != nil {
				t.Fatalf("reconcile %s: %v", name, err)
			}
			_ = e.admin.Get(ctx, key, &s)
		}
		return &s
	}
	decide := func(t *testing.T, name, session string, d accessv1alpha1.Decision, user string, groups ...string) {
		t.Helper()
		a := &accessv1alpha1.AccessApproval{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: name,
			Annotations: map[string]string{sessions.AnnotationUser: user, sessions.AnnotationGroups: sessions.JoinGroups(append(groups, "system:authenticated"))}},
			Spec: accessv1alpha1.AccessApprovalSpec{Session: session, Decision: d}}
		eventually(t, user+" answering "+session, func() error { return e.as(user, groups...).Create(ctx, a) })
	}

	t.Run("limits count sessions in the window, ended ones too", func(t *testing.T) {
		first, tok := open(t, "ann-lim-1", "limited", "ann", []string{"api-devs"}, 15*time.Minute, "")
		if tok == "" {
			t.Fatalf("first: %s %s", first.Status.Phase, first.Status.Message)
		}
		// Ending keeps the session, so it still counts.
		forged := first.DeepCopy()
		forged.Annotations[accessv1alpha1.AnnotationEnd] = "bob"
		refused(t, "someone else ending it", "ended by its requester", func() error { return e.as("bob", "strangers").Update(ctx, forged) })
		first.Annotations[accessv1alpha1.AnnotationEnd] = "ann"
		eventually(t, "ann ending her session", func() error { return e.as("ann", "api-devs").Update(ctx, first) })
		if got := reconcileSession(t, "ann-lim-1"); got.Status.Phase != accessv1alpha1.SessionEnded {
			t.Errorf("after end: %s %s", got.Status.Phase, got.Status.Message)
		}
		if s, tok := open(t, "ann-lim-2", "limited", "ann", []string{"api-devs"}, 15*time.Minute, ""); tok == "" {
			t.Fatalf("second: %s %s", s.Status.Phase, s.Status.Message)
		}
		s, _ := open(t, "ann-lim-3", "limited", "ann", []string{"api-devs"}, 15*time.Minute, "")
		if s.Status.Phase != accessv1alpha1.SessionDenied || !strings.Contains(s.Status.Message, "2 sessions of limited in 24h, the limit") {
			t.Errorf("third: %s %q", s.Status.Phase, s.Status.Message)
		}
		if s, tok := open(t, "cal-lim-1", "limited", "cal", []string{"api-devs"}, 15*time.Minute, ""); tok == "" {
			t.Errorf("someone else's count is their own: %s %s", s.Status.Phase, s.Status.Message)
		}
		now = now.Add(25 * time.Hour)
		if s, tok := open(t, "ann-lim-4", "limited", "ann", []string{"api-devs"}, 15*time.Minute, ""); tok == "" {
			t.Errorf("after the window: %s %s", s.Status.Phase, s.Status.Message)
		} // Back to the API server's clock, which stamps the sessions' creation.
		now = time.Now()
	})

	t.Run("past the limit, an exemption comes from above the role, not a peer", func(t *testing.T) {
		if s, _ := open(t, "ann-lim-6", "limited", "ann", []string{"api-devs"}, 15*time.Minute, ""); s.Status.Phase != accessv1alpha1.SessionDenied {
			t.Fatalf("over the limit: %s %s", s.Status.Phase, s.Status.Message)
		}
		openExempt := func(name, reason string) *accessv1alpha1.AccessSession {
			pub, _, _ := sessions.NewKey()
			x := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: name,
				Annotations: map[string]string{sessions.AnnotationUser: "ann", sessions.AnnotationGroups: "api-devs,system:authenticated"}},
				Spec: accessv1alpha1.AccessSessionSpec{Role: "limited", Duration: metav1.Duration{Duration: 15 * time.Minute}, Reason: reason, Exemption: true, PublicKey: pub}}
			eventually(t, "asking for "+name, func() error { return e.as("ann", "api-devs").Create(ctx, x) })
			return reconcileSession(t, name)
		}
		if got := openExempt("ann-ex-noreason", ""); got.Status.Phase != accessv1alpha1.SessionDenied || !strings.Contains(got.Status.Message, "needs a reason") {
			t.Errorf("no reason: %s %q", got.Status.Phase, got.Status.Message)
		}
		got := openExempt("ann-ex", "INC-77 second rollback")
		if got.Status.Phase != accessv1alpha1.SessionPending || !strings.Contains(got.Status.Message, "exemption") {
			t.Fatalf("asking: %s %q", got.Status.Phase, got.Status.Message)
		}
		decide(t, "cal-peer", "ann-ex", accessv1alpha1.DecisionApprove, "cal", "api-devs")
		if got := reconcileSession(t, "ann-ex"); got.Status.Phase != accessv1alpha1.SessionPending {
			t.Fatalf("a peer approving: %s %s", got.Status.Phase, got.Status.Message)
		}
		decide(t, "lee-exempts", "ann-ex", accessv1alpha1.DecisionApprove, "lee", "payments-leads")
		if got := reconcileSession(t, "ann-ex"); got.Status.Phase != accessv1alpha1.SessionOpen || !strings.Contains(got.Status.Message, "approved by lee") {
			t.Errorf("exempted: %s %q", got.Status.Phase, got.Status.Message)
		}
	})

	t.Run("approval opens a session, from approvers other than the requester", func(t *testing.T) {
		s, tok := open(t, "ann-gated", "gated", "ann", []string{"api-devs"}, 15*time.Minute, "")
		if tok != "" || s.Status.Phase != accessv1alpha1.SessionPending || !strings.Contains(s.Status.Message, "waiting for approval") {
			t.Fatalf("before approval: %s %q", s.Status.Phase, s.Status.Message)
		}
		decide(t, "ann-own", "ann-gated", accessv1alpha1.DecisionApprove, "ann", "api-devs")
		decide(t, "bob-says", "ann-gated", accessv1alpha1.DecisionApprove, "bob", "strangers")
		if got := reconcileSession(t, "ann-gated"); got.Status.Phase != accessv1alpha1.SessionPending {
			t.Fatalf("the requester and a stranger approving: %s %s", got.Status.Phase, got.Status.Message)
		}
		decide(t, "lee-yes", "ann-gated", accessv1alpha1.DecisionApprove, "lee", "payments-leads")
		got := reconcileSession(t, "ann-gated")
		if got.Status.Phase != accessv1alpha1.SessionOpen || got.Status.ExpiresAt == nil {
			t.Fatalf("approved: %s %s", got.Status.Phase, got.Status.Message)
		}
		if !strings.Contains(got.Status.Message, "approved by lee") {
			t.Errorf("message %q names the approver", got.Status.Message)
		}

		open(t, "ann-gated-2", "gated", "ann", []string{"api-devs"}, 15*time.Minute, "")
		decide(t, "lee-no", "ann-gated-2", accessv1alpha1.DecisionDeny, "lee", "payments-leads")
		if got := reconcileSession(t, "ann-gated-2"); got.Status.Phase != accessv1alpha1.SessionDenied || !strings.Contains(got.Status.Message, "denied by lee") {
			t.Errorf("denied: %s %q", got.Status.Phase, got.Status.Message)
		}

		open(t, "ann-gated-3", "gated", "ann", []string{"api-devs"}, 15*time.Minute, "")
		now = now.Add(2 * time.Hour)
		if got := reconcileSession(t, "ann-gated-3"); got.Status.Phase != accessv1alpha1.SessionExpired || !strings.Contains(got.Status.Message, "not approved within 1h") {
			t.Errorf("unanswered: %s %q", got.Status.Phase, got.Status.Message)
		}
	})

	t.Run("whoever may approve a role ends its sessions", func(t *testing.T) {
		now = time.Now()
		end := func(session, as, user string, groups ...string) error {
			var x accessv1alpha1.AccessSession
			if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: session}, &x); err != nil {
				return err
			}
			x.Annotations[accessv1alpha1.AnnotationEnd] = as
			return e.as(user, groups...).Update(ctx, &x)
		}
		open(t, "ann-gated-4", "gated", "ann", []string{"api-devs"}, 15*time.Minute, "")
		decide(t, "lee-yes-4", "ann-gated-4", accessv1alpha1.DecisionApprove, "lee", "payments-leads")
		if got := reconcileSession(t, "ann-gated-4"); got.Status.Phase != accessv1alpha1.SessionOpen {
			t.Fatalf("approved: %s %s", got.Status.Phase, got.Status.Message)
		}
		refused(t, "a stranger ending it", "ended by its requester", func() error { return end("ann-gated-4", "bob", "bob", "strangers") })
		if err := end("ann-gated-4", "bob", "bob", "strangers"); !apierrors.IsForbidden(err) {
			t.Errorf("the refusal is %v, want Forbidden", err)
		}
		refused(t, "an approver of another role ending it", "ended by its requester", func() error { return end("ann-gated-4", "dee", "dee", "duty-managers") })
		refused(t, "an approver ending it in another's name", "ended by its requester", func() error { return end("ann-gated-4", "lee", "cal", "api-devs") })
		refused(t, "an approver deleting it", "ended, not deleted", func() error {
			return e.as("cal", "api-devs").Delete(ctx, &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "ann-gated-4"}})
		})
		if err := end("ann-gated-4", "cal", "cal", "api-devs"); err != nil {
			t.Fatalf("an approver who is no Tenant admin: %v", err)
		}
		if got := reconcileSession(t, "ann-gated-4"); got.Status.Phase != accessv1alpha1.SessionEnded || got.Status.Message != "ended by cal" {
			t.Errorf("ended: %s %q", got.Status.Phase, got.Status.Message)
		}

		refused(t, "an exemption approver ending a session within the limits", "ended by its requester", func() error { return end("ann-lim-4", "dee", "dee", "duty-managers") })
		if err := end("ann-ex", "dee", "dee", "duty-managers"); err != nil {
			t.Errorf("an exemption approver ending an exempted one: %v", err)
		}
	})

	t.Run("admission holds approvers and keeps the record", func(t *testing.T) {
		forged := &accessv1alpha1.AccessApproval{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "forged-approval",
			Annotations: map[string]string{sessions.AnnotationUser: "lee", sessions.AnnotationGroups: "payments-leads,system:authenticated"}},
			Spec: accessv1alpha1.AccessApprovalSpec{Session: "ann-gated-3", Decision: accessv1alpha1.DecisionApprove}}
		refused(t, "approving as someone else", "records its approver", func() error {
			return e.as("ann", "api-devs").Create(ctx, forged.DeepCopy())
		})
		refused(t, "the requester deleting their session", "ended, not deleted", func() error {
			return e.as("ann", "api-devs").Delete(ctx, &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "ann-lim-2"}})
		})
	})

	t.Run("a role is whoever opened the session, by its credential", func(t *testing.T) {
		now = time.Now()
		peer := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "peer"},
			Spec: accessv1alpha1.AccessRoleSpec{Role: "developer", MaxDuration: metav1.Duration{Duration: time.Hour}, AssumableBy: []rbacv1.Subject{group("api-devs")},
				RequireApproval: &accessv1alpha1.Approval{Count: 1, Approvers: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "payments-api", Name: "vela-role-developer"}}}}}
		eventually(t, "a tenant admin writing peer", func() error { return e.as("lee", "payments-leads").Create(ctx, peer.DeepCopy()) })
		if _, err := roles.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(peer)}); err != nil {
			t.Fatal(err)
		}
		// in is a client in the session with token, and what the API server says of it.
		in := func(token string) (client.Client, authnv1.UserInfo) {
			cfg := rest.AnonymousClientConfig(e.cfg)
			cfg.BearerToken = token
			c, err := client.New(cfg, client.Options{Scheme: e.scheme})
			if err != nil {
				t.Fatal(err)
			}
			me := &authnv1.SelfSubjectReview{}
			if err := c.Create(ctx, me); err != nil {
				t.Fatal(err)
			}
			return c, me.Status.UserInfo
		}
		_, anns := open(t, "ann-role", "developer", "ann", []string{"api-devs"}, 30*time.Minute, "")
		_, cals := open(t, "cal-role", "developer", "cal", []string{"api-devs"}, 30*time.Minute, "")
		ann, annIs := in(anns)
		cal, calIs := in(cals)
		answer := func(name string, by map[string]string) *accessv1alpha1.AccessApproval {
			return &accessv1alpha1.AccessApproval{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: name, Annotations: by},
				Spec: accessv1alpha1.AccessApprovalSpec{Session: "ann-peer", Decision: accessv1alpha1.DecisionApprove}}
		}
		refused(t, "a role giving no credential", "vela access", func() error {
			by := sessions.Requester(annIs)
			delete(by, sessions.AnnotationCredential)
			return ann.Create(ctx, answer("bare", by), client.DryRunAll)
		})
		refused(t, "a role giving somebody else's credential", "vela access", func() error {
			return ann.Create(ctx, answer("borrowed", sessions.Requester(calIs)), client.DryRunAll)
		})
		refused(t, "a person giving a credential", "vela access", func() error {
			by := sessions.Requester(authnv1.UserInfo{Username: "bob", Groups: []string{"strangers", "system:authenticated"}})
			by[sessions.AnnotationCredential] = "JTI=x"
			return e.as("bob", "strangers").Create(ctx, answer("made-up", by), client.DryRunAll)
		})

		open(t, "ann-peer", "peer", "ann", []string{"api-devs"}, 15*time.Minute, "")
		eventually(t, "ann answering as the role", func() error { return ann.Create(ctx, answer("anns-own", sessions.Requester(annIs))) })
		if got := reconcileSession(t, "ann-peer"); got.Status.Phase != accessv1alpha1.SessionPending || !strings.Contains(got.Status.Message, "their own") {
			t.Errorf("ann approving herself in a role: %s %q", got.Status.Phase, got.Status.Message)
		}
		eventually(t, "cal answering as the same role", func() error { return cal.Create(ctx, answer("cals", sessions.Requester(calIs))) })
		if got := reconcileSession(t, "ann-peer"); got.Status.Phase != accessv1alpha1.SessionOpen || !strings.Contains(got.Status.Message, "approved by cal as vela-role-developer") {
			t.Errorf("cal approving in the same role: %s %q", got.Status.Phase, got.Status.Message)
		}

		refused(t, "a project writer saying whose credential it is", "written by KubeVela", func() error {
			var s accessv1alpha1.AccessSession
			_ = e.admin.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: "cal-role"}, &s)
			s.Status.CredentialID = "JTI=mine"
			return e.as("pat").Status().Update(ctx, &s, client.DryRunAll)
		})
	})

	t.Run("only a hub admin says which names are one person", func(t *testing.T) {
		links := func(name string) *configv1alpha1.Config {
			return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name},
				Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(`{"people":[{"names":["ann","oidc:ann"]}]}`)}}}
		}
		e.create(&rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "pat-writes"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: tenancy.RoleProjectUser},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: "pat"}}})
		refused(t, "somebody who writes in vela-system", "only a hub admin", func() error {
			return e.as("pat").Create(ctx, links("identity-links"), client.DryRunAll)
		})
		eventually(t, "their other Configs", func() error { return e.as("pat").Create(ctx, links("other"), client.DryRunAll) })
		eventually(t, "a hub admin", func() error { return e.admin.Create(ctx, links("identity-links")) })
		refused(t, "removing them", "only a hub admin", func() error {
			return e.as("pat").Delete(ctx, links("identity-links"), client.DryRunAll)
		})
		if err := e.admin.Delete(ctx, links("identity-links")); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("only a hub admin says who holds what on joined clusters", func(t *testing.T) {
		refused(t, "somebody who writes in vela-system", "only a hub admin", func() error {
			return e.as("pat").Create(ctx, clusterAccess(samReads), client.DryRunAll)
		})
		eventually(t, "a hub admin", func() error { return e.admin.Create(ctx, clusterAccess(samReads)) })
		refused(t, "removing it", "only a hub admin", func() error {
			return e.as("pat").Delete(ctx, clusterAccess(samReads), client.DryRunAll)
		})
		if err := e.admin.Delete(ctx, clusterAccess(samReads)); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("admission holds the requester and the minter", func(t *testing.T) {
		pub, _, _ := sessions.NewKey()
		forged := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "forged",
			Annotations: map[string]string{sessions.AnnotationUser: "ann", sessions.AnnotationGroups: "api-devs,system:authenticated"}},
			Spec: accessv1alpha1.AccessSessionSpec{Role: "developer", Duration: metav1.Duration{Duration: 30 * time.Minute}, PublicKey: pub}}
		refused(t, "claiming to be someone else", "records its requester", func() error {
			return e.as("bob", "strangers").Create(ctx, forged.DeepCopy())
		})
		tr := &authnv1.TokenRequest{Spec: authnv1.TokenRequestSpec{ExpirationSeconds: ptr.To(int64(3600))}}
		e.create(&corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "someone"}})
		refused(t, "the minter minting for anything else", "only", func() error {
			sa := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "someone"}}
			return minter.SubResource("token").Create(ctx, sa, tr.DeepCopy())
		})
		refused(t, "the minter past the hub limit", "session limit", func() error {
			sa := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "vela-role-developer"}}
			return minter.SubResource("token").Create(ctx, sa, &authnv1.TokenRequest{Spec: authnv1.TokenRequestSpec{ExpirationSeconds: ptr.To(int64(13 * 3600))}})
		})
		refused(t, "a project writer writing a role account", "vela-access's", func() error {
			return e.as("pat").Create(ctx, &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "vela-role-admin"}})
		})
		refused(t, "a project writer minting a role token", "come from an AccessSession", func() error {
			sa := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "vela-role-developer"}}
			return e.as("pat").SubResource("token").Create(ctx, sa, tr.DeepCopy())
		})
		refused(t, "ending someone else's session", "removed by the project's tenant admins", func() error {
			return e.as("bob", "strangers").Delete(ctx, &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "ann-careful-2"}})
		})
		eventually(t, "a tenant admin removing a session", func() error {
			return e.as("lee", "payments-leads").Delete(ctx, &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "ann-careful-2"}})
		})
	})

	t.Run("a deleted project's accounts go with it", func(t *testing.T) {
		ns := e.as("system:serviceaccount:kube-system:namespace-controller", "system:serviceaccounts", "system:serviceaccounts:kube-system")
		for _, obj := range []client.Object{&accessv1alpha1.AccessApproval{}, &accessv1alpha1.AccessSession{}, &accessv1alpha1.AccessRole{}, &corev1.ServiceAccount{}} {
			eventually(t, fmt.Sprintf("the namespace controller emptying the namespace of %T", obj), func() error {
				return ns.DeleteAllOf(ctx, obj, client.InNamespace("payments-api"))
			})
		}
	})
}

// sessionKit stands up the minter as the chart grants it, with the role writer and a session reconciler on the clock now.
func (e *env) sessionKit(now *time.Time) (*velaaccess.Roles, client.Client, *velaaccess.Sessions) {
	e.create(&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "vela-access-sessions"}, Rules: sessions.MinterRules},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "vela-access-sessions"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "vela-access-sessions"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: sessions.Minter}}})
	minterCfg := rest.CopyConfig(e.cfg)
	minterCfg.Impersonate = rest.ImpersonationConfig{UserName: sessions.Minter}
	minter, err := client.New(minterCfg, client.Options{Scheme: e.scheme})
	if err != nil {
		e.t.Fatal(err)
	}
	return &velaaccess.Roles{Client: e.admin, SystemNamespace: "vela-system"}, minter,
		&velaaccess.Sessions{Reader: e.admin, Writer: minter, Now: func() time.Time { return *now }}
}

// assume opens a session on role in ns for user and returns its token, or "" with the session's message.
func (e *env) assume(sess *velaaccess.Sessions, ns, name, role, user string, groups []string, reason string) (string, string) {
	e.t.Helper()
	ctx := context.Background()
	pub, priv, _ := sessions.NewKey()
	s := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name,
		Annotations: map[string]string{sessions.AnnotationUser: user, sessions.AnnotationGroups: sessions.JoinGroups(append(groups, "system:authenticated"))}},
		Spec: accessv1alpha1.AccessSessionSpec{Role: role, Duration: metav1.Duration{Duration: 15 * time.Minute}, Reason: reason, PublicKey: pub}}
	eventually(e.t, "creating "+name, func() error { return e.as(user, groups...).Create(ctx, s) })
	key := client.ObjectKeyFromObject(s)
	for i := 0; i < 3 && (i == 0 || s.Status.Phase == ""); i++ {
		if _, err := sess.Reconcile(ctx, reconcile.Request{NamespacedName: key}); err != nil {
			e.t.Fatalf("reconcile %s: %v", name, err)
		}
		_ = e.admin.Get(ctx, key, s)
	}
	if s.Status.Phase != accessv1alpha1.SessionOpen {
		return "", string(s.Status.Phase) + ": " + s.Status.Message
	}
	tok, err := sessions.Open(pub, priv, s.Status.SealedToken)
	if err != nil {
		e.t.Fatal(err)
	}
	return tok, ""
}

// tokenCan asks the API server whether token may do verb on group/resource in ns.
func (e *env) tokenCan(token, ns, verb, group, resource string) bool {
	cfg := rest.AnonymousClientConfig(e.cfg)
	cfg.BearerToken = token
	r, err := kubernetes.NewForConfigOrDie(cfg).AuthorizationV1().SelfSubjectAccessReviews().Create(context.Background(), &authzv1.SelfSubjectAccessReview{
		Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{Namespace: ns, Verb: verb, Group: group, Resource: resource}}}, metav1.CreateOptions{})
	return err == nil && r.Status.Allowed
}

func TestTenantRoles(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.create(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: group("acme-platform")}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme",
			Admins:        []v1alpha1.TenantAdmin{{Subject: group("payments-leads"), Assume: true}},
			AdminSessions: &v1alpha1.SessionLimits{MaxDuration: metav1.Duration{Duration: 30 * time.Minute}, RequireReason: true}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}},
	)
	e.reconcile()
	now := time.Now()
	roles, _, sess := e.sessionKit(&now)
	write := func(ns, name string) {
		t.Helper()
		if _, err := roles.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Namespace: ns, Name: name}}); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("assume-only admins take tenant-admin for a session", func(t *testing.T) {
		var ar accessv1alpha1.AccessRole
		if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: tenancy.RoleTenantAdminName}, &ar); err != nil {
			t.Fatalf("the Tenant controller writes tenant-admin: %v", err)
		}
		write("vela-tenant-payments", tenancy.RoleTenantAdminName)
		if e.as("lee", "payments-leads").Create(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "standing"}}) == nil {
			t.Error("an assume-only admin creates Projects without a session")
		}
		if tok, msg := e.assume(sess, "vela-tenant-payments", "lee-no-reason", tenancy.RoleTenantAdminName, "lee", []string{"payments-leads"}, ""); tok != "" || !strings.Contains(msg, "needs a reason") {
			t.Errorf("acme's rule wants a reason: %q", msg)
		}
		tok, msg := e.assume(sess, "vela-tenant-payments", "lee-admin", tenancy.RoleTenantAdminName, "lee", []string{"payments-leads"}, "INC-7")
		if tok == "" {
			t.Fatalf("not open: %s", msg)
		}
		if !e.tokenCan(tok, "vela-tenant-payments", "create", "core.oam.dev", "projects") || !e.tokenCan(tok, "payments-api", "create", "core.oam.dev", "applications") {
			t.Error("the session runs the Tenant: its Projects and their namespaces")
		}
		if e.tokenCan(tok, "vela-tenant-acme", "create", "core.oam.dev", "projects") {
			t.Error("and nothing above it")
		}
	})

	t.Run("a Tenant's definitions act as its vela-tenant account", func(t *testing.T) {
		var sa corev1.ServiceAccount
		if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: "vela-tenant"}, &sa); err != nil {
			t.Error(err)
		}
	})

	t.Run("a Tenant's admins may not write their own tenant-admin", func(t *testing.T) {
		refused(t, "a hand-written tenant-admin", "tenant-admin", func() error {
			return e.as("ada", "acme-platform").Create(ctx, &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "mine"},
				Spec: accessv1alpha1.AccessRoleSpec{Role: tenancy.RoleTenantAdminName, AssumableBy: []rbacv1.Subject{group("acme-platform")}}})
		})
		refused(t, "loosening one's own session rules", "may reach", func() error {
			var tn v1alpha1.Tenant
			_ = e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, &tn)
			tn.Spec.AdminSessions = nil
			// As the tenant-admin session acts.
			return e.as("system:serviceaccount:vela-tenant-payments:vela-role-tenant-admin", "system:serviceaccounts", "system:serviceaccounts:vela-tenant-payments").Update(ctx, &tn)
		})
	})

	t.Run("an assume-only admin stays one", func(t *testing.T) {
		refused(t, "dropping assume", "a standing one", func() error {
			var tn v1alpha1.Tenant
			_ = e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, &tn)
			tn.Spec.Admins[0].Assume = false
			return e.as("system:serviceaccount:vela-tenant-payments:vela-role-tenant-admin", "system:serviceaccounts", "system:serviceaccounts:vela-tenant-payments").Update(ctx, &tn)
		})
		eventually(t, "acme's admins may", func() error {
			var tn v1alpha1.Tenant
			_ = e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, &tn)
			tn.Spec.Admins = append(tn.Spec.Admins, v1alpha1.TenantAdmin{Subject: group("payments-deputies")})
			return e.as("ada", "acme-platform").Update(ctx, &tn)
		})
	})

	t.Run("a Tenant role gives its role in every project below", func(t *testing.T) {
		oncall := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "oncall"},
			Spec: accessv1alpha1.AccessRoleSpec{Role: string(v1alpha1.ProjectRoleOperator), AssumableBy: []rbacv1.Subject{group("sre")}}}
		eventually(t, "acme's admin writes a Tenant role", func() error { return e.as("ada", "acme-platform").Create(ctx, oncall.DeepCopy()) })
		write("vela-tenant-acme", "oncall")
		e.reconcile()
		if got := e.bindings("payments-api")[tenancy.ProjectRoleName(v1alpha1.ProjectRoleOperator)]; !strings.Contains(got, "vela-role-oncall") {
			t.Errorf("payments-api's operator binding: %q", got)
		}
		tok, msg := e.assume(sess, "vela-tenant-acme", "sam-oncall", "oncall", "sam", []string{"sre"}, "")
		if tok == "" {
			t.Fatalf("not open: %s", msg)
		}
		if !e.tokenCan(tok, "payments-api", "operate", "core.oam.dev", "applications") || e.tokenCan(tok, "vela-tenant-acme", "get", "", "configmaps") {
			t.Error("operator in the projects below, nothing in the Tenant namespace itself")
		}
	})
}

// A directory's group names, such as LDAP DNs, hold commas. Each is one group, never the groups its parts name.
func TestAGroupNameWithCommasIsOneGroup(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	no := false
	dn := "cn=devs,ou=payments,dc=acme"
	e.create(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{StandingGrants: &no}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			Members: []v1alpha1.Member{{Subject: group("api-devs"), Role: v1alpha1.ProjectRoleDeveloper}, {Subject: group(dn), Role: v1alpha1.ProjectRoleOperator}}}},
	)
	e.reconcile()
	now := time.Now()
	roles, _, sess := e.sessionKit(&now)
	for _, n := range []string{"developer", "operator"} {
		if _, err := roles.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Namespace: "payments-api", Name: n}}); err != nil {
			t.Fatal(err)
		}
	}
	if tok, _ := e.assume(sess, "payments-api", "eve-developer", "developer", "eve", []string{"visitors,api-devs"}, ""); tok != "" {
		t.Error("a group named visitors,api-devs is not api-devs, whose role it opened")
	}
	clock, asked := now, &accessv1alpha1.AccessSession{}
	key := client.ObjectKey{Namespace: "payments-api", Name: "eve-developer"}
	for i := 0; i < 60 && asked.Status.Phase == ""; i++ {
		res, err := sess.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		if err != nil {
			t.Fatal(err)
		}
		now = now.Add(res.RequeueAfter)
		_ = e.admin.Get(ctx, key, asked)
	}
	now = clock
	if asked.Status.Phase != accessv1alpha1.SessionDenied || !strings.Contains(asked.Status.Message, "may not assume developer") {
		t.Errorf("eve's session is %q: %s", asked.Status.Phase, asked.Status.Message)
	}
	many := []string{dn}
	for i := range 300 {
		many = append(many, fmt.Sprintf("cn=team-%d,ou=groups,dc=corp,dc=example,dc=com", i))
	}
	if tok, msg := e.assume(sess, "payments-api", "sam-operator", "operator", "sam", many, ""); tok == "" {
		t.Errorf("somebody in 300 groups is one the policy can still read: %s", msg)
	}
	if tok, msg := e.assume(sess, "payments-api", "ann-operator", "operator", "ann", []string{dn, "100%,really"}, ""); tok == "" {
		t.Errorf("the group %s may assume operator: %s", dn, msg)
	}
	if tok, msg := e.assume(sess, "payments-api", "bob-developer", "developer", "bob", []string{"api-devs"}, ""); tok == "" {
		t.Errorf("and a plain name works as before: %s", msg)
	}
	pub, _, _ := sessions.NewKey()
	refused(t, "groups joined with bare commas", "as the API server sees them", func() error {
		return e.as("eve", "visitors,api-devs").Create(ctx, &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", GenerateName: "bare-",
			Annotations: map[string]string{sessions.AnnotationUser: "eve", sessions.AnnotationGroups: "visitors,api-devs,system:authenticated"}},
			Spec: accessv1alpha1.AccessSessionSpec{Role: "developer", Duration: metav1.Duration{Duration: time.Minute}, PublicKey: pub}})
	})
}

func TestBrokenAccessSettingsLeaveTheProjectsAlone(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.reconcile()
	e.create(role("vela:definitions:standard"),
		&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "access-roles"},
			Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(`{"defaultGrant":"vela:definitions:standard"}`)}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Ceiling: []string{"vela:definitions:standard"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}})
	e.r.Config = &velaaccess.ConfigSource{Client: e.admin}
	e.reconcile()
	before := e.bindings("payments-api")

	var cfg configv1alpha1.Config
	if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "access-roles"}, &cfg); err != nil {
		t.Fatal(err)
	}
	cfg.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"defaultGrant":7}`)}
	if err := e.admin.Update(ctx, &cfg); err != nil {
		t.Fatal(err)
	}
	e.reconcile()
	e.r.Config = &velaaccess.ConfigSource{Client: e.admin}
	if _, err := e.r.Reconcile(ctx, everything); err == nil || !strings.Contains(err.Error(), "access-roles") {
		t.Errorf("after a restart the controller says the settings are broken: %v", err)
	}
	if got := e.bindings("payments-api"); !maps.Equal(got, before) {
		t.Errorf("bindings went from %v to %v", before, got)
	}
}

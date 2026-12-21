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
	"strings"
	"testing"
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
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
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{Admins: []rbacv1.Subject{group("acme-platform")}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme", StandingGrants: &no,
			Admins:  []rbacv1.Subject{group("payments-leads")},
			Members: []v1alpha1.Member{{Subject: group("payments-oncall"), Role: v1alpha1.ProjectRoleOperator}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: "payments-api"}, Spec: v1alpha1.ProjectSpec{Tenant: "payments",
			Members: []v1alpha1.Member{{Subject: group("api-devs"), Role: v1alpha1.ProjectRoleDeveloper},
				{Subject: rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: "ci", Name: "deployer"}, Role: v1alpha1.ProjectRoleDeveloper}}}},
	)
	e.reconcile()

	// The minter's own RBAC, as the chart grants it.
	e.create(&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "vela-access-sessions"}, Rules: sessions.MinterRules},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "vela-access-sessions"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "vela-access-sessions"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: sessions.Minter}}})
	roles := &velaaccess.Roles{Client: e.admin, SystemNamespace: "vela-system"}
	minterCfg := rest.CopyConfig(e.cfg)
	minterCfg.Impersonate = rest.ImpersonationConfig{UserName: sessions.Minter}
	minter, err := client.New(minterCfg, client.Options{Scheme: e.scheme})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	sess := &velaaccess.Sessions{Reader: e.admin, Writer: minter, Now: func() time.Time { return now }}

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

	// pat writes everything in the project, as a crossing's vela-project-user does.
	e.create(&rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "pat-writes"},
		RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: tenancy.RoleProjectUser},
		Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: "pat"}}})
	t.Run("a project's roles are its tenant admins'", func(t *testing.T) {
		try := 0
		refused(t, "a project writer", "only tenant payments's admins", func() error {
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
		for i := 0; i < 3; i++ {
			if _, err := sess.Reconcile(ctx, reconcile.Request{NamespacedName: key}); err != nil {
				t.Fatalf("reconcile %s: %v", name, err)
			}
		}
		_ = e.admin.Get(ctx, key, s)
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
		refused(t, "ending someone else's session", "ended by its requester", func() error {
			return e.as("bob", "strangers").Delete(ctx, &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "ann-careful-2"}})
		})
		eventually(t, "ending your own", func() error {
			return e.as("ann", "api-devs").Delete(ctx, &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "ann-careful-2"}})
		})
	})

	t.Run("a deleted project's accounts go with it", func(t *testing.T) {
		ns := e.as("system:serviceaccount:kube-system:namespace-controller", "system:serviceaccounts", "system:serviceaccounts:kube-system")
		for _, obj := range []client.Object{&accessv1alpha1.AccessSession{}, &accessv1alpha1.AccessRole{}, &corev1.ServiceAccount{}} {
			eventually(t, fmt.Sprintf("the namespace controller emptying the namespace of %T", obj), func() error {
				return ns.DeleteAllOf(ctx, obj, client.InNamespace("payments-api"))
			})
		}
	})
}

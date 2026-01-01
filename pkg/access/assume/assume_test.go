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
package assume

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
)

// fakeHub answers access reviews by the token a client brings, "" being ann herself, and opens sessions in the roles it has.
type fakeHub struct {
	t       *testing.T
	store   client.WithWatch
	may     map[string]string // token -> the verbs it may use on applications, comma separated
	options []string          // the roles RoleOptions answers with; nil where the hub does not serve it
	pending bool
	opened  int
	ended   map[string]bool
}

func newFakeHub(t *testing.T) *fakeHub {
	s := runtime.NewScheme()
	require.NoError(t, accessv1alpha1.AddToScheme(s))
	h := &fakeHub{t: t, may: map[string]string{}, ended: map[string]bool{}}
	h.store = fake.NewClientBuilder().WithScheme(s).WithStatusSubresource(&accessv1alpha1.AccessSession{}).Build()
	return h
}

func (h *fakeHub) role(ns, name string, spec accessv1alpha1.AccessRoleSpec) {
	require.NoError(h.t, h.store.Create(context.Background(), &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: spec}))
}

func (h *fakeHub) connect(cfg *rest.Config) (client.Client, error) {
	return interceptor.NewClient(h.store, interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
		if h.ended[cfg.BearerToken] {
			return apierrors.NewUnauthorized("the token has ended")
		}
		switch x := o.(type) {
		case *authnv1.SelfSubjectReview:
			x.Status.UserInfo.Username = "ann"
		case *authzv1.SelfSubjectAccessReview:
			a := x.Spec.ResourceAttributes
			if a.Verb == "assume" {
				x.Status.Allowed = a.Name != "not-hers"
				return nil
			}
			for _, v := range strings.Split(h.may[cfg.BearerToken], ",") {
				x.Status.Allowed = x.Status.Allowed || v == a.Verb
			}
		case *accessv1alpha1.AccessSession:
			require.Empty(h.t, cfg.BearerToken, "a session is asked for as herself")
			h.opened++
			x.Name = x.Spec.Role + "-1"
			x.Status.Phase = accessv1alpha1.SessionPending
			if !h.pending {
				require.NoError(h.t, open(x))
			}
			st := x.Status
			if err := c.Create(ctx, x, opts...); err != nil {
				return err
			}
			x.Status = st
			return c.Status().Update(ctx, x)
		case *unstructured.Unstructured:
			if h.options == nil {
				return &meta.NoKindMatchError{}
			}
			var roles []interface{}
			for _, r := range h.options {
				ns, name, _ := strings.Cut(r, "/")
				roles = append(roles, map[string]interface{}{"namespace": ns, "name": name, "maxDuration": "1h0m0s", "requireReason": true})
			}
			x.Object["status"] = map[string]interface{}{"roles": roles}
		default:
			h.t.Fatalf("wrote a %T", o)
		}
		return nil
	}}), nil
}

func open(s *accessv1alpha1.AccessSession) error {
	sealed, err := sessions.Seal(s.Spec.PublicKey, "in-"+s.Spec.Role)
	s.Status = accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionOpen, SealedToken: sealed, ExpiresAt: &metav1.Time{Time: time.Now().Add(30 * time.Minute).Truncate(time.Second)}}
	return err
}

func (h *fakeHub) layer(root string, choose Chooser) *Layer {
	l := New(&rest.Config{Host: "https://hub", TLSClientConfig: rest.TLSClientConfig{CertData: []byte("hers"), KeyData: []byte("hers")}}, root)
	l.connect, l.Chooser = h.connect, choose
	return l
}

func on(verb string) Need {
	return Need{Verb: verb, Group: "core.oam.dev", Resource: "applications", Name: "web", Namespace: "payments-api"}
}

func TestWhoACommandActsAs(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	h := newFakeHub(t)
	h.role("payments-api", "developer", accessv1alpha1.AccessRoleSpec{Role: "developer"})
	h.may[""], h.may["in-developer"] = "get", "get,update"
	h.options = []string{"payments-api/developer", "vela-system/break-glass"}
	asked := 0
	choose := func(_ context.Context, needs []Need, from []Candidate) (Candidate, Ask, error) {
		asked++
		require.Equal(t, []Need{on("update")}, needs, "only what she may not do")
		require.Len(t, from, 2)
		require.True(t, from[0].RequireReason)
		require.Equal(t, time.Hour, from[0].MaxDuration)
		return from[0], Ask{Reason: "INC-1"}, nil
	}

	id, err := h.layer(root, choose).Ensure(ctx, on("get"))
	require.NoError(t, err)
	require.Nil(t, id.Role, "she may as herself")
	require.Zero(t, asked+h.opened)

	_, err = h.layer(root, nil).Ensure(ctx, on("get"), on("update"))
	var refused *NotPermitted
	require.ErrorAs(t, err, &refused)
	require.Equal(t, []Role{{"payments-api", "developer"}, {"vela-system", "break-glass"}}, []Role{refused.Candidates[0].Role, refused.Candidates[1].Role})
	require.EqualError(t, err, "you may not change applications web in payments-api")
	require.Zero(t, h.opened, "a script opens nothing")

	id, err = h.layer(root, choose).Ensure(ctx, on("get"), on("update"))
	require.NoError(t, err)
	require.Equal(t, &Role{"payments-api", "developer"}, id.Role)
	require.Equal(t, "in-developer", id.Config.BearerToken)
	require.Empty(t, id.Config.CertData, "a certificate would be taken before the token")
	require.Equal(t, 1, asked)

	id, err = h.layer(root, nil).Ensure(ctx, on("update"))
	require.NoError(t, err)
	require.Equal(t, &Role{"payments-api", "developer"}, id.Role, "the open session is used, in a script too")
	id, err = h.layer(root, nil).Ensure(ctx, on("get"))
	require.NoError(t, err)
	require.Nil(t, id.Role, "and only where she may not as herself")
	require.Equal(t, 1, h.opened)

	h.ended["in-developer"] = true
	_, err = h.layer(root, nil).Ensure(ctx, on("update"))
	require.ErrorAs(t, err, &refused, "one ended elsewhere is not used")
}

func TestARoleThatDoesNotReachIsNotUsed(t *testing.T) {
	h := newFakeHub(t)
	h.role("payments-api", "viewer", accessv1alpha1.AccessRoleSpec{Role: "viewer"})
	h.may["in-viewer"] = "get"
	_, err := h.layer(t.TempDir(), nil).As(context.Background(), Role{"payments-api", "viewer"}, Ask{}, on("update"))
	require.EqualError(t, err, "payments-api/viewer does not let you change applications web in payments-api")
	h.options = []string{}
	_, err = h.layer(t.TempDir(), func(context.Context, []Need, []Candidate) (Candidate, Ask, error) {
		t.Fatal("asked with nothing to offer")
		return Candidate{}, Ask{}, nil
	}).Ensure(context.Background(), on("update"))
	require.EqualError(t, err, "you may not change applications web in payments-api, and there is no role you may assume that would let you")
}

func TestARoleThatNeedsApprovalIsPickedUpOnceItHasIt(t *testing.T) {
	ctx, root := context.Background(), t.TempDir()
	h := newFakeHub(t)
	h.role("payments-api", "developer", accessv1alpha1.AccessRoleSpec{Role: "developer"})
	h.may["in-developer"], h.pending = "update", true
	dev, ask := Role{"payments-api", "developer"}, Ask{Wait: time.Millisecond}
	_, err := h.layer(root, nil).As(ctx, dev, ask, on("update"))
	var pending *Pending
	require.ErrorAs(t, err, &pending)
	require.Equal(t, dev, pending.Role)

	s := &accessv1alpha1.AccessSession{}
	require.NoError(t, h.store.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: pending.Session}, s))
	require.NoError(t, open(s))
	require.NoError(t, h.store.Status().Update(ctx, s))
	id, err := h.layer(root, nil).As(ctx, dev, ask, on("update"))
	require.NoError(t, err)
	require.Equal(t, "in-developer", id.Config.BearerToken)
	require.Equal(t, 1, h.opened, "it is not asked for twice")
}

func TestAHubThatDoesNotSayGoesByTheShippedRoles(t *testing.T) {
	h := newFakeHub(t)
	h.role("payments-api", "developer", accessv1alpha1.AccessRoleSpec{Role: "developer"})
	h.role("payments-api", "viewer", accessv1alpha1.AccessRoleSpec{Role: "viewer"})
	h.role("payments-api", "not-hers", accessv1alpha1.AccessRoleSpec{Role: "admin"})
	h.role("vela-system", "addons", accessv1alpha1.AccessRoleSpec{Grants: []string{"vela-addons-admin"}, GrantScope: accessv1alpha1.GrantScopeNamespace})
	h.role("vela-system", "everywhere", accessv1alpha1.AccessRoleSpec{Grants: []string{"vela-addons-admin"}})
	h.role("other", "admin", accessv1alpha1.AccessRoleSpec{Role: "admin"})
	_, err := h.layer(t.TempDir(), nil).Ensure(context.Background(), on("update"))
	var refused *NotPermitted
	require.ErrorAs(t, err, &refused)
	var got []string
	for _, c := range refused.Candidates {
		require.True(t, c.Likely)
		got = append(got, c.String())
	}
	require.Equal(t, []string{"payments-api/developer", "vela-system/everywhere"}, got)
}

func TestARoleIsNamedByItsProjectOrItsTenant(t *testing.T) {
	h := newFakeHub(t)
	h.role("payments-api", "developer", accessv1alpha1.AccessRoleSpec{Role: "developer"})
	h.role("vela-tenant-payments", "tenant-admin", accessv1alpha1.AccessRoleSpec{Role: "tenant-admin"})
	hub, err := h.layer(t.TempDir(), nil).Hub(context.Background())
	require.NoError(t, err)
	for ref, want := range map[string]Role{"payments-api/developer": {"payments-api", "developer"}, "payments/tenant-admin": {"vela-tenant-payments", "tenant-admin"}} {
		got, err := hub.Resolve(context.Background(), ref)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	for _, ref := range []string{"payments-api", "payments-api/", "a/b/c", "payments-api/none"} {
		_, err := hub.Resolve(context.Background(), ref)
		require.Error(t, err, ref)
	}
}

func TestATokenKeepsTheRouteAndNothingOfThePerson(t *testing.T) {
	routed := false
	base := &rest.Config{Host: "https://hub", Username: "ann", Password: "x", BearerToken: "hers", Impersonate: rest.ImpersonationConfig{UserName: "ann"},
		TLSClientConfig: rest.TLSClientConfig{CAData: []byte("ca"), CertData: []byte("c"), KeyData: []byte("k")}, ExecProvider: nil}
	base.Wrap(func(rt http.RoundTripper) http.RoundTripper { routed = true; return rt })
	got := AsToken(base, "in-developer")
	require.Equal(t, "in-developer", got.BearerToken)
	require.Equal(t, []byte("ca"), got.CAData)
	require.Empty(t, got.Username+got.Password+got.Impersonate.UserName+string(got.CertData)+string(got.KeyData))
	require.NotNil(t, got.WrapTransport)
	got.WrapTransport(nil)
	require.True(t, routed)
}

func TestTheRolesSomebodyMayAssume(t *testing.T) {
	ctx, root := context.Background(), t.TempDir()
	h := newFakeHub(t)
	ann, bob := rbacv1.Subject{Kind: "User", Name: "ann"}, rbacv1.Subject{Kind: "User", Name: "bob"}
	h.role("payments-api", "developer", accessv1alpha1.AccessRoleSpec{Role: "developer", RequireReason: true, MaxDuration: metav1.Duration{Duration: time.Hour}, AssumableBy: []rbacv1.Subject{bob, ann}})
	h.role("payments-api", "admin", accessv1alpha1.AccessRoleSpec{Role: "admin", AssumableBy: []rbacv1.Subject{bob}})
	h.role("payments-api", "not-hers", accessv1alpha1.AccessRoleSpec{AssumableBy: []rbacv1.Subject{ann}})
	h.role("vela-tenant-payments", "tenant-admin", accessv1alpha1.AccessRoleSpec{Role: "tenant-admin", RequireApproval: &accessv1alpha1.Approval{Count: 1}, AssumableBy: []rbacv1.Subject{ann}})
	hub, err := h.layer(root, nil).Hub(ctx)
	require.NoError(t, err)
	got, err := hub.Assumable(ctx, "")
	require.NoError(t, err)
	require.Equal(t, []Candidate{{Role: Role{"payments-api", "developer"}, MaxDuration: time.Hour, RequireReason: true}, {Role: Role{"vela-tenant-payments", "tenant-admin"}, RequireApproval: true}}, got)
	got, err = hub.Assumable(ctx, "payments-api")
	require.NoError(t, err)
	require.Len(t, got, 1)
}

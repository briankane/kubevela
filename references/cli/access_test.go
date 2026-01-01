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
	"bytes"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// sessionHub is a hub that answers what vela access asks of one: who the caller is, and their sessions.
type sessionHub struct {
	*httptest.Server
	mu       sync.Mutex
	name     string
	phase    accessv1alpha1.SessionPhase
	broken   bool
	sessions map[string]*accessv1alpha1.AccessSession
	// roles are what RoleOptions answers with. Applications are written by whoever has a role's token, and deployed is by
	// which token each was.
	roles    []map[string]interface{}
	deployed map[string]string
	// assumable are the AccessRoles there are.
	assumable []accessv1alpha1.AccessRole
}

func newSessionHub(t *testing.T, name string, phase accessv1alpha1.SessionPhase) *sessionHub {
	h := &sessionHub{name: name, phase: phase, sessions: map[string]*accessv1alpha1.AccessSession{}, deployed: map[string]string{}}
	h.Server = httptest.NewTLSServer(h) // clientcmd sends no token without TLS
	t.Cleanup(h.Close)
	return h
}

func (h *sessionHub) set(change func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	change()
}

func (h *sessionHub) approve(t *testing.T) {
	h.set(func() {
		for _, s := range h.sessions {
			require.NoError(t, h.open(s))
		}
	})
}

func (h *sessionHub) open(s *accessv1alpha1.AccessSession) error {
	sealed, err := sessions.Seal(s.Spec.PublicKey, "token-of-"+s.Name)
	s.Status = accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionOpen, SealedToken: sealed,
		ExpiresAt: &metav1.Time{Time: time.Now().Add(30 * time.Minute)}}
	return err
}

// ended are the sessions somebody ended.
func (h *sessionHub) ended() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for n, s := range h.sessions {
		if s.Annotations[accessv1alpha1.AnnotationEnd] != "" {
			out = append(out, n)
		}
	}
	return out
}

func (h *sessionHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	reply := func(code int, v interface{}) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	fail := func(code int, reason metav1.StatusReason) {
		reply(code, metav1.Status{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Status"}, Status: metav1.StatusFailure, Code: int32(code), Reason: reason, Message: string(reason)}) //nolint:gosec // an HTTP status
	}
	resources := func(gv string, rs ...metav1.APIResource) {
		reply(http.StatusOK, metav1.APIResourceList{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "APIResourceList"}, GroupVersion: gv, APIResources: rs})
	}
	group := func(name, version string) metav1.APIGroup {
		v := metav1.GroupVersionForDiscovery{GroupVersion: name + "/" + version, Version: version}
		return metav1.APIGroup{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "APIGroup"}, Name: name, Versions: []metav1.GroupVersionForDiscovery{v}, PreferredVersion: v}
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	inRole := strings.HasPrefix(token, "token-of-")
	_, item, sessions := strings.Cut(r.URL.Path, "/accesssessions")
	item = strings.TrimPrefix(item, "/")
	_, role, asksRole := strings.Cut(r.URL.Path, "/accessroles/")
	switch {
	case r.URL.Path == "/api":
		reply(http.StatusOK, metav1.APIVersions{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "APIVersions"}})
	case r.URL.Path == "/apis":
		reply(http.StatusOK, metav1.APIGroupList{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "APIGroupList"},
			Groups: []metav1.APIGroup{group("access.oam.dev", "v1alpha1"), group("authentication.k8s.io", "v1"), group("authorization.k8s.io", "v1"), group("vela.oam.dev", "v1alpha1"), group("core.oam.dev", "v1beta1")}})
	case r.URL.Path == "/apis/access.oam.dev/v1alpha1":
		resources("access.oam.dev/v1alpha1", metav1.APIResource{Name: "accesssessions", Kind: "AccessSession", Namespaced: true},
			metav1.APIResource{Name: "accessroles", Kind: "AccessRole", Namespaced: true})
	case r.URL.Path == "/apis/authentication.k8s.io/v1":
		resources("authentication.k8s.io/v1", metav1.APIResource{Name: "selfsubjectreviews", Kind: "SelfSubjectReview"})
	case r.URL.Path == "/apis/authorization.k8s.io/v1":
		resources("authorization.k8s.io/v1", metav1.APIResource{Name: "selfsubjectaccessreviews", Kind: "SelfSubjectAccessReview"})
	case r.URL.Path == "/apis/vela.oam.dev/v1alpha1":
		resources("vela.oam.dev/v1alpha1", metav1.APIResource{Name: "roleoptions", Kind: "RoleOptions", Namespaced: true})
	case r.URL.Path == "/apis/core.oam.dev/v1beta1":
		resources("core.oam.dev/v1beta1", metav1.APIResource{Name: "applications", Kind: "Application", Namespaced: true})
	case r.Method == http.MethodGet && asksRole && slices.ContainsFunc(append(h.roles, developer), func(o map[string]interface{}) bool { return o["name"] == role }):
		reply(http.StatusOK, accessv1alpha1.AccessRole{TypeMeta: metav1.TypeMeta{APIVersion: "access.oam.dev/v1alpha1", Kind: "AccessRole"}, ObjectMeta: metav1.ObjectMeta{Name: role, Namespace: "payments-api"}})
	case r.Method == http.MethodGet && r.URL.Path == "/apis/access.oam.dev/v1alpha1/accessroles":
		reply(http.StatusOK, accessv1alpha1.AccessRoleList{TypeMeta: metav1.TypeMeta{APIVersion: "access.oam.dev/v1alpha1", Kind: "AccessRoleList"}, Items: h.assumable})
	case strings.HasSuffix(r.URL.Path, "/selfsubjectaccessreviews"):
		b, _ := io.ReadAll(r.Body)
		inRole = inRole || strings.Contains(string(b), "assume")
		reply(http.StatusCreated, map[string]interface{}{"apiVersion": "authorization.k8s.io/v1", "kind": "SelfSubjectAccessReview", "status": map[string]interface{}{"allowed": inRole}})
	case strings.HasSuffix(r.URL.Path, "/roleoptions"):
		reply(http.StatusCreated, map[string]interface{}{"apiVersion": "vela.oam.dev/v1alpha1", "kind": "RoleOptions", "status": map[string]interface{}{"roles": h.roles}})
	case strings.Contains(r.URL.Path, "/applications"):
		switch {
		case !inRole:
			fail(http.StatusForbidden, metav1.StatusReasonForbidden)
		case r.Method == http.MethodPost:
			app := map[string]interface{}{}
			_ = json.NewDecoder(r.Body).Decode(&app)
			h.deployed[app["metadata"].(map[string]interface{})["name"].(string)] = token
			reply(http.StatusCreated, app)
		default:
			fail(http.StatusNotFound, metav1.StatusReasonNotFound)
		}
	case strings.HasSuffix(r.URL.Path, "/selfsubjectreviews"):
		reply(http.StatusCreated, map[string]interface{}{"apiVersion": "authentication.k8s.io/v1", "kind": "SelfSubjectReview",
			"status": map[string]interface{}{"userInfo": map[string]interface{}{"username": token}}})
	case h.broken:
		fail(http.StatusInternalServerError, metav1.StatusReasonInternalError)
	case sessions && item == "" && r.Method == http.MethodPost:
		s := &accessv1alpha1.AccessSession{}
		_ = json.NewDecoder(r.Body).Decode(s)
		s.Name = fmt.Sprintf("%s-%s-%d", s.Spec.Role, h.name, len(h.sessions)+1)
		s.Status.Phase = h.phase
		if h.phase == accessv1alpha1.SessionOpen {
			_ = h.open(s)
		}
		h.sessions[s.Name] = s
		reply(http.StatusCreated, s)
	case sessions && item != "":
		s := h.sessions[item]
		if s == nil {
			fail(http.StatusNotFound, metav1.StatusReasonNotFound)
			return
		}
		if r.Method == http.MethodPatch {
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, s)
		}
		reply(http.StatusOK, s)
	default:
		fail(http.StatusNotFound, metav1.StatusReasonNotFound)
	}
}

// withHubs points the CLI at a home of its own, and a kubeconfig with a context <hub>-<person> for each.
func withHubs(t *testing.T, people []string, hubs ...*sessionHub) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := clientcmdapi.NewConfig()
	for _, h := range hubs {
		cfg.Clusters[h.name] = &clientcmdapi.Cluster{Server: h.URL,
			CertificateAuthorityData: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: h.Certificate().Raw})}
		for _, p := range people {
			cfg.AuthInfos[p] = &clientcmdapi.AuthInfo{Token: p}
			cfg.Contexts[h.name+"-"+p] = &clientcmdapi.Context{Cluster: h.name, AuthInfo: p}
		}
	}
	path := filepath.Join(home, "kubeconfig")
	require.NoError(t, clientcmd.WriteToFile(*cfg, path))
	t.Setenv("KUBECONFIG", path)
}

// velaAccess runs vela access with args and returns what it printed.
func velaAccess(t *testing.T, args ...string) (string, error) {
	out := &bytes.Buffer{}
	cmd := AccessCommandGroup(nil, "", util.IOStreams{In: &bytes.Buffer{}, Out: out, ErrOut: out})
	cmd.SetArgs(args)
	cmd.SetOut(out)
	cmd.SetErr(out)
	err := cmd.ExecuteContext(t.Context())
	return out.String(), err
}

const payments = "payments-api/developer"

func TestSessionsOfTwoHubsAreKeptApart(t *testing.T) {
	a, b := newSessionHub(t, "a", accessv1alpha1.SessionOpen), newSessionHub(t, "b", accessv1alpha1.SessionOpen)
	withHubs(t, []string{"alice"}, a, b)
	for _, h := range []string{"a", "b"} {
		_, err := velaAccess(t, "assume", payments, "--base-context", h+"-alice")
		require.NoError(t, err)
	}
	for _, h := range []string{"a", "b"} {
		out, err := velaAccess(t, "token", "--role", payments, "--base-context", h+"-alice")
		require.NoError(t, err)
		require.Contains(t, out, "token-of-developer-"+h+"-1")
	}
	require.Len(t, a.sessions, 1)
	require.Len(t, b.sessions, 1)
}

func TestSessionsOfTwoPeopleAreKeptApart(t *testing.T) {
	h := newSessionHub(t, "a", accessv1alpha1.SessionOpen)
	withHubs(t, []string{"alice", "bob"}, h)
	_, err := velaAccess(t, "assume", payments, "--base-context", "a-alice")
	require.NoError(t, err)
	out, err := velaAccess(t, "token", "--role", payments, "--base-context", "a-bob")
	require.NoError(t, err)
	require.Contains(t, out, "token-of-developer-a-2")
}

func TestEndOnAnotherHubEndsNothing(t *testing.T) {
	a, b := newSessionHub(t, "a", accessv1alpha1.SessionOpen), newSessionHub(t, "b", accessv1alpha1.SessionOpen)
	withHubs(t, []string{"alice"}, a, b)
	_, err := velaAccess(t, "assume", payments, "--base-context", "a-alice")
	require.NoError(t, err)

	out, err := velaAccess(t, "end", payments, "--base-context", "b-alice")
	require.ErrorContains(t, err, "no session")
	require.NotContains(t, out, "ended")
	require.Empty(t, a.ended())

	_, err = velaAccess(t, "end", payments, "--base-context", "a-alice")
	require.NoError(t, err)
	require.Equal(t, []string{"developer-a-1"}, a.ended())
}

func TestEndSaysWhenTheHubHasNoSuchSession(t *testing.T) {
	h := newSessionHub(t, "a", accessv1alpha1.SessionOpen)
	withHubs(t, []string{"alice"}, h)
	_, err := velaAccess(t, "assume", payments, "--base-context", "a-alice")
	require.NoError(t, err)
	h.set(func() { h.sessions = map[string]*accessv1alpha1.AccessSession{} })

	out, err := velaAccess(t, "end", payments, "--base-context", "a-alice")
	require.NoError(t, err)
	require.Contains(t, out, "no longer on the hub")
	_, err = velaAccess(t, "end", payments, "--base-context", "a-alice")
	require.ErrorContains(t, err, "no session")
}

func TestASessionWaitingForApprovalKeepsItsKey(t *testing.T) {
	a, b := newSessionHub(t, "a", accessv1alpha1.SessionPending), newSessionHub(t, "b", accessv1alpha1.SessionOpen)
	withHubs(t, []string{"alice"}, a, b)
	ask := func(hub string) (string, error) {
		return velaAccess(t, "assume", payments, "--base-context", hub+"-alice", "--wait", "1ms", "--print-token")
	}
	out, err := ask("a")
	require.NoError(t, err)
	require.Contains(t, out, "waiting")

	_, err = ask("b")
	require.NoError(t, err)
	a.set(func() { a.broken = true })
	_, err = ask("a")
	require.Error(t, err)
	a.set(func() { a.broken = false })

	a.approve(t)
	out, err = ask("a")
	require.NoError(t, err)
	require.Contains(t, out, "token-of-developer-a-1")
	require.Len(t, a.sessions, 1)
}

func TestAHubThatDoesNotAnswerIsNotAskedForAnotherSession(t *testing.T) {
	h := newSessionHub(t, "a", accessv1alpha1.SessionOpen)
	withHubs(t, []string{"alice"}, h)
	_, err := velaAccess(t, "assume", payments, "--base-context", "a-alice")
	require.NoError(t, err)
	h.set(func() { h.broken = true })
	_, err = velaAccess(t, "token", "--role", payments, "--base-context", "a-alice")
	require.ErrorContains(t, err, "developer-a-1")
	h.set(func() { h.broken = false })
	out, err := velaAccess(t, "token", "--role", payments, "--base-context", "a-alice")
	require.NoError(t, err)
	require.Contains(t, out, "token-of-developer-a-1")
}

func TestTheRolesYouMayAssumeAreListed(t *testing.T) {
	hub := newSessionHub(t, "one", accessv1alpha1.SessionOpen)
	withHubs(t, []string{"ann"}, hub)
	_, err := velaAccess(t, "assume", payments, "--base-context", "one-ann")
	require.NoError(t, err)
	role := func(ns, name, who string, spec accessv1alpha1.AccessRoleSpec) accessv1alpha1.AccessRole {
		spec.AssumableBy = []rbacv1.Subject{{Kind: rbacv1.UserKind, Name: who}}
		return accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: spec}
	}
	hour := metav1.Duration{Duration: time.Hour}
	hub.set(func() {
		hub.assumable = []accessv1alpha1.AccessRole{role("payments-api", "developer", "ann", accessv1alpha1.AccessRoleSpec{MaxDuration: hour}), role("payments-api", "admin", "bob", accessv1alpha1.AccessRoleSpec{MaxDuration: hour}),
			role("vela-tenant-payments", "tenant-admin", "ann", accessv1alpha1.AccessRoleSpec{MaxDuration: hour, RequireReason: true, RequireApproval: &accessv1alpha1.Approval{Count: 1}})}
	})
	out, err := velaAccess(t, "assumable", "--base-context", "one-ann")
	require.NoError(t, err)
	require.Regexp(t, `(?s)payments-api/developer +1h +- +\d+:\d\d[AP]M\n.*payments/tenant-admin +1h +a reason, an approval +-`, out, "with the session open here")
	require.NotContains(t, out, "payments-api/admin", "it is somebody else's")
	out, err = velaAccess(t, "assumable", "payments", "--base-context", "one-ann")
	require.NoError(t, err)
	require.NotContains(t, out, "developer")
	_, err = velaAccess(t, "assume", "--base-context", "one-ann")
	require.ErrorContains(t, err, "a role is required")
}

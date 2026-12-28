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
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/kubevela/pkg/multicluster"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type answering func(*http.Request) (*http.Response, error)

func (f answering) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

const gateways = "/apis/cluster.core.oam.dev/v1alpha1/clustergateways/"

func TestAStepsRequestToAJoinedClusterIsAskedAbout(t *testing.T) {
	who := &user.DefaultInfo{Name: "runner"}
	for name, c := range map[string]struct {
		method, path string
		// asks is the cluster asked about, if any.
		asks string
		own  bool
	}{
		"a read":                        {method: http.MethodGet, path: gateways + "east/proxy/api/v1/namespaces/a/secrets/b", asks: "east"},
		"a write":                       {method: http.MethodPatch, path: gateways + "east/proxy/api/v1/namespaces/a/configmaps/b", asks: "east"},
		"a delete":                      {method: http.MethodDelete, path: gateways + "east/proxy/api/v1/namespaces/a/configmaps/b", asks: "east"},
		"the root of the cluster":       {method: http.MethodGet, path: gateways + "east/proxy", asks: "east"},
		"a path that is not clean":      {method: http.MethodGet, path: gateways + "west/../east/proxy/api/v1/secrets", asks: "east"},
		"a path with an empty part":     {method: http.MethodGet, path: gateways + "/east/proxy/api/v1/secrets", asks: "east"},
		"the hub":                       {method: http.MethodGet, path: "/api/v1/namespaces/a/secrets/b"},
		"the hub, through its gateway":  {method: http.MethodGet, path: gateways + "local/proxy/api/v1/secrets"},
		"the gateway object itself":     {method: http.MethodGet, path: gateways + "east"},
		"an object of the hub's, proxy": {method: http.MethodGet, path: "/api/v1/namespaces/east/secrets/proxy"},
		"KubeVela's own":                {method: http.MethodGet, path: gateways + "east/proxy/api/v1/secrets", own: true},
	} {
		for _, refused := range []bool{false, true} {
			t.Run(name+map[bool]string{false: ", allowed", true: ", refused"}[refused], func(t *testing.T) {
				var asked []string
				ctx := WithClusterCheck(WithHubStepUser(context.Background(), who, nil), func(_ context.Context, cluster string) (string, error) {
					if asked = append(asked, cluster); refused {
						return "ann may not operate on it", nil
					}
					return "", nil
				})
				if !c.own {
					ctx = ContextAsStepUser(ctx)
				}
				req, err := http.NewRequestWithContext(ctx, c.method, "https://hub/", nil)
				require.NoError(t, err)
				req.URL.Path = c.path
				rt := &testRoundTripper{Response: &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}}
				resp, err := NewImpersonatingRoundTripper(rt).RoundTrip(req)
				require.NoError(t, err)
				defer resp.Body.Close()
				if c.asks == "" {
					require.Empty(t, asked)
				} else {
					require.Equal(t, []string{c.asks}, asked)
				}
				if refused && c.asks != "" {
					require.Nil(t, rt.Request, "nothing is sent")
					require.Equal(t, http.StatusForbidden, resp.StatusCode)
					return
				}
				require.NotNil(t, rt.Request)
				require.Equal(t, http.StatusOK, resp.StatusCode)
			})
		}
	}
}

func TestTheClusterAskedAboutIsNotTheContexts(t *testing.T) {
	ctx := multicluster.WithCluster(WithStepUser(context.Background(), &user.DefaultInfo{Name: "runner"}), "west")
	ctx = ContextAsStepUser(WithClusterCheck(ctx, func(ctx context.Context, cluster string) (string, error) {
		_, named := NamedUserFrom(ctx)
		require.False(t, named, "KubeVela asks, not the step")
		on, _ := multicluster.ClusterFrom(ctx)
		require.True(t, multicluster.IsLocal(on), "of the hub")
		return cluster, nil
	}))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://hub"+gateways+"east/proxy/api/v1/secrets", nil)
	require.NoError(t, err)
	resp, err := NewImpersonatingRoundTripper(&testRoundTripper{}).RoundTrip(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Contains(t, string(raw), "is forbidden: east")
}

type closing struct {
	io.Reader
	closed bool
}

func (c *closing) Close() error { c.closed = true; return nil }

// TestARefusalReadsAsTheAPIServers goes through client-go: a refusal is an answer, and not being able to ask is not one.
func TestARefusalReadsAsTheAPIServers(t *testing.T) {
	as := func(check ClusterCheck) context.Context {
		return ContextAsStepUser(WithClusterCheck(WithHubStepUser(context.Background(), &user.DefaultInfo{Name: "runner"}, nil), check))
	}
	sent := &testRoundTripper{Err: errors.New("it was sent")}
	config := &rest.Config{Host: "https://hub" + gateways + "east/proxy", WrapTransport: func(http.RoundTripper) http.RoundTripper { return NewImpersonatingRoundTripper(sent) }}
	cli, err := kubernetes.NewForConfig(config)
	require.NoError(t, err)

	refuse := as(func(context.Context, string) (string, error) {
		return "ann may not operate on cluster east for team", nil
	})
	_, err = cli.CoreV1().ConfigMaps("team").Create(refuse, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "a"}}, metav1.CreateOptions{})
	require.True(t, kerrors.IsForbidden(err), "%v", err)
	require.EqualError(t, err, `virtualclusters.cluster.core.oam.dev "east" is forbidden: ann may not operate on cluster east for team`)
	require.Nil(t, sent.Request)

	down := errors.New("the API server is away")
	_, err = cli.CoreV1().ConfigMaps("team").Get(as(func(context.Context, string) (string, error) { return "", down }), "a", metav1.GetOptions{})
	require.ErrorIs(t, err, down)
	require.False(t, kerrors.IsForbidden(err))
	require.Nil(t, sent.Request)

	for name, check := range map[string]ClusterCheck{
		"refused":   func(context.Context, string) (string, error) { return "no", nil },
		"not asked": func(context.Context, string) (string, error) { return "", down },
	} {
		body := &closing{Reader: strings.NewReader("{}")}
		req, err := http.NewRequestWithContext(as(check), http.MethodPost, "https://hub"+gateways+"east/proxy/api/v1/secrets", body)
		require.NoError(t, err)
		if resp, err := NewImpersonatingRoundTripper(sent).RoundTrip(req); err == nil {
			_ = resp.Body.Close()
		}
		require.True(t, body.closed, "%s: a round tripper closes the body it was given", name)
	}
}

// A cluster's refusal says who the Operation acts as there and what to do, and is still the API server's refusal.
func TestARefusalSaysWhoTheStepActsAs(t *testing.T) {
	project := &user.DefaultInfo{Name: "system:serviceaccount:vela-system:vela-project"}
	role := &user.DefaultInfo{Name: "system:serviceaccount:vela-system:vela-role-clusters-view"}
	ann := &user.DefaultInfo{Name: "ann"}
	const (
		joined = "/apis/cluster.core.oam.dev/v1alpha1/clustergateways/edge/proxy/apis/apps/v1/namespaces/kube-system/deployments/coredns"
		hub    = "/apis/apps/v1/namespaces/kube-system/deployments/coredns"
		theirs = `deployments.apps "coredns" is forbidden: no RBAC rule allows it`
	)
	said, err := json.Marshal(metav1.Status{TypeMeta: metav1.TypeMeta{Kind: "Status", APIVersion: "v1"}, Status: metav1.StatusFailure, Message: theirs,
		Reason: metav1.StatusReasonForbidden, Code: http.StatusForbidden, Details: &metav1.StatusDetails{Group: "apps", Kind: "deployments", Name: "coredns"}})
	require.NoError(t, err)
	for name, c := range map[string]struct {
		path  string
		who   user.Info
		away  user.Info
		code  int
		body  string
		wants string
	}{
		"a project's account": {joined, ann, project, 403, string(said), `the Operation acts as system:serviceaccount:vela-system:vela-project in cluster edge, without the access this step needs there: ` +
			`give that account the access, or have the template run as its invoker (runAs.mode Invoker), who may assume a role that has it (` + theirs + `)`},
		"a role": {joined, role, role, 403, string(said), `the Operation acts as system:serviceaccount:vela-system:vela-role-clusters-view in cluster edge, without the access this step needs there: ` +
			`start it again from a role that has it (` + theirs + `)`},
		"a person":                     {joined, ann, ann, 403, string(said), `the Operation acts as ann in cluster edge, without the access this step needs there: start it again from a role that has it (` + theirs + `)`},
		"KubeVela":                     {joined, ann, nil, 403, string(said), theirs},
		"the hub":                      {hub, ann, project, 403, string(said), `the Operation acts as ann on the hub, without the access this step needs there: start it again from a role that has it (` + theirs + `)`},
		"another error, not a refusal": {joined, ann, project, 404, strings.ReplaceAll(strings.ReplaceAll(string(said), "403", "404"), "Forbidden", "NotFound"), theirs},
	} {
		t.Run(name, func(t *testing.T) {
			rt := NewImpersonatingRoundTripper(answering(func(req *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: c.code, Header: http.Header{"Content-Type": []string{"application/json"}, "Content-Length": []string{strconv.Itoa(len(c.body))}},
					Body: io.NopCloser(strings.NewReader(c.body)), ContentLength: int64(len(c.body)), Request: req}, nil
			}))
			ctx := ContextAsStepUser(WithHubStepUser(context.Background(), c.who, c.away))
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://hub"+c.path, nil)
			require.NoError(t, err)
			resp, err := rt.RoundTrip(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, c.code, resp.StatusCode)
			got := metav1.Status{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
			require.Equal(t, c.wants, got.Message)
			require.Equal(t, "coredns", got.Details.Name)
			if c.wants != theirs {
				require.Equal(t, strconv.FormatInt(resp.ContentLength, 10), resp.Header.Get("Content-Length"))
			}
		})
	}
	t.Run("a body that is no Status is left as it is", func(t *testing.T) {
		rt := NewImpersonatingRoundTripper(answering(func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 403, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("no")), ContentLength: 2, Request: req}, nil
		}))
		req, err := http.NewRequestWithContext(ContextAsStepUser(WithHubStepUser(context.Background(), ann, project)), http.MethodGet, "https://hub"+joined, nil)
		require.NoError(t, err)
		resp, err := rt.RoundTrip(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, "no", string(body))
	})
}

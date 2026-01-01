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

package guardedhttp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	kvhttp "github.com/kubevela/pkg/cue/cuex/providers/http"
	"github.com/kubevela/pkg/util/httpauth"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
	di "github.com/oam-dev/kubevela/pkg/registry"
)

type fakeResolver map[string]httpauth.Credentials

func (f fakeResolver) Resolve(_ context.Context, name string) (httpauth.Credentials, error) {
	c, ok := f[name]
	if !ok {
		return httpauth.Credentials{}, errors.New("not found")
	}
	return c, nil
}

func withResolver(t *testing.T, r CredentialResolver) {
	t.Helper()
	snapshot := di.Snapshot()
	t.Cleanup(func() { di.Restore(snapshot) })
	if r != nil {
		di.RegisterAs[CredentialResolver](r)
	}
}

func authed(url, config string) *kvhttp.DoParams {
	p := &kvhttp.DoParams{Params: kvhttp.RequestVars{Method: http.MethodGet, URL: url}}
	p.Params.Request.Auth = &kvhttp.AuthRef{Config: config}
	return p
}

func TestDoAppliesTheCredentialsAConfigHolds(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, r.Header.Get("Authorization"))
	}))
	defer server.Close()
	withResolver(t, fakeResolver{"github": {Scheme: httpauth.Bearer, Identity: "1", Values: map[string]any{"token": "t0k"}}})

	src := fmt.Sprintf(`
import "vela/http"

r: http.#Get & {$params: {url: %q, request: auth: config: "github"}}
`, server.URL)
	v, err := cuex.NewCompilerWithInternalPackages(Package).CompileString(context.Background(), src)
	require.NoError(t, err)
	body, err := v.LookupPath(cue.ParsePath("r.$returns.body")).String()
	require.NoError(t, err)
	require.Equal(t, "Bearer t0k", body)
}

func TestDoSendsNothingWhenTheCredentialsCannotBeResolved(t *testing.T) {
	sent := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { sent++ }))
	defer server.Close()

	withResolver(t, nil)
	_, err := Do(context.Background(), authed(server.URL, "github"))
	require.ErrorContains(t, err, `credentials from config "github" cannot be resolved here`)

	withResolver(t, fakeResolver{})
	_, err = Do(context.Background(), authed(server.URL, "github"))
	require.ErrorContains(t, err, `credentials from config "github": not found`)

	withResolver(t, fakeResolver{"github": {Scheme: httpauth.Bearer, Identity: "1", Values: map[string]any{}}})
	_, err = Do(context.Background(), authed(server.URL, "github"))
	require.ErrorContains(t, err, `credentials from config "github": token is required`)
	require.Zero(t, sent)
}

func TestDoDropsTheTokenOnARedirectToAnotherHost(t *testing.T) {
	got := make(chan string, 1)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get("Authorization")
	}))
	defer other.Close()
	// localhost and 127.0.0.1 are one machine and two hosts.
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, otherURL, http.StatusFound)
	}))
	defer first.Close()
	withResolver(t, fakeResolver{"github": {Scheme: httpauth.Bearer, Identity: "1", Values: map[string]any{"token": "t0k"}}})

	_, err := Do(context.Background(), authed(first.URL, "github"))
	require.NoError(t, err)
	require.Empty(t, <-got)
}

func TestDoSendsAKeyedHeaderToItsOwnHostOnly(t *testing.T) {
	got := make(chan string, 2)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get("X-API-Key")
	}))
	defer other.Close()
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get("X-API-Key")
		http.Redirect(w, r, otherURL, http.StatusFound)
	}))
	defer first.Close()
	withResolver(t, fakeResolver{"api": {Scheme: httpauth.Header, Identity: "1",
		Values: map[string]any{"header": "X-API-Key", "value": "k3y"}}})

	_, err := Do(context.Background(), authed(first.URL, "api"))
	require.NoError(t, err)
	require.Equal(t, "k3y", <-got)
	require.Empty(t, <-got, "dropped on the redirect to another host")
}

func TestSourcesUseCredentialsToo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, r.Header.Get("Authorization"))
	}))
	defer server.Close()
	withResolver(t, fakeResolver{"svc": {Scheme: httpauth.Basic, Identity: "1", Values: map[string]any{"username": "u", "password": "p"}}})
	ret, err := SourceDo(context.Background(), authed(server.URL, "svc"))
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(ret.Returns.Body, "Basic "))
}

func TestCallModeHoldsBackChangingCalls(t *testing.T) {
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
	}))
	defer srv.Close()
	do := func(ctx context.Context, method string) (*kvhttp.DoReturns, error) {
		p := &kvhttp.DoParams{}
		p.Params.Method, p.Params.URL = method, srv.URL+"/x"
		p.Params.Request.Body = `{"a":1}`
		return Do(ctx, p)
	}

	ro := callmode.With(context.Background(), callmode.Mode{ReadOnly: "the drift policy only observes"})
	_, err := do(ro, "PATCH")
	require.EqualError(t, err, "PATCH "+srv.URL+"/x was not sent: the drift policy only observes")
	_, err = do(ro, "GET")
	require.NoError(t, err, "reads go")

	plan := &callmode.Plan{}
	pc := callmode.With(context.Background(), callmode.Mode{Plan: plan})
	r, err := do(pc, "POST")
	require.NoError(t, err)
	require.Equal(t, 201, r.Returns.StatusCode)
	require.Equal(t, `{"a":1}`, r.Returns.Body, "the body echoed")
	require.Equal(t, []callmode.Call{{Method: "POST", URL: srv.URL + "/x"}}, plan.Calls())
	require.Equal(t, []string{"GET"}, methods, "only the read reached the server")
}

func TestDoPrefersTheResolverTheContextCarries(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, r.Header.Get("Authorization"))
	}))
	defer server.Close()
	withResolver(t, fakeResolver{"github": {Scheme: httpauth.Bearer, Identity: "hub", Values: map[string]any{"token": "hub"}}})
	ctx := WithCredentialResolver(context.Background(),
		fakeResolver{"github": {Scheme: httpauth.Bearer, Identity: "project", Values: map[string]any{"token": "project"}}})

	out, err := Do(ctx, authed(server.URL, "github"))
	require.NoError(t, err)
	require.Equal(t, "Bearer project", out.Returns.Body)

	out, err = Do(context.Background(), authed(server.URL, "github"))
	require.NoError(t, err)
	require.Equal(t, "Bearer hub", out.Returns.Body)

	_, err = Do(WithCredentialResolver(context.Background(), fakeResolver{}), authed(server.URL, "github"))
	require.ErrorContains(t, err, `credentials from config "github": not found`)
}

func TestAReadUnchangedSinceTheLastIsAnsweredFromIt(t *testing.T) {
	var conditional []string
	body, tag := `{"size":"s"}`, `"v1"`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conditional = append(conditional, r.Header.Get("If-None-Match"))
		if r.Header.Get("If-None-Match") == tag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", tag)
		_, _ = fmt.Fprint(w, body)
	}))
	defer server.Close()
	withResolver(t, fakeResolver{
		"a": {Scheme: httpauth.Bearer, Identity: "a/1", Values: map[string]any{"token": "a"}},
		"b": {Scheme: httpauth.Bearer, Identity: "b/1", Values: map[string]any{"token": "b"}}})
	ctx := callmode.WithBackoff(context.Background(), &callmode.Backoff{})
	read := func(ctx context.Context, config string) *kvhttp.DoReturns {
		out, err := Do(ctx, authed(server.URL+"/x", config))
		require.NoError(t, err)
		return out
	}

	require.Equal(t, body, read(ctx, "a").Returns.Body)
	again := read(ctx, "a")
	require.Equal(t, http.StatusOK, again.Returns.StatusCode)
	require.Equal(t, body, again.Returns.Body, "the 304 answered with what was kept")
	require.Equal(t, `"v1"`, conditional[1])

	read(ctx, "b")
	require.Empty(t, conditional[2], "another Config's read is its own")

	body, tag = `{"size":"m"}`, `"v2"`
	require.Equal(t, body, read(ctx, "a").Returns.Body, "changed: the new body")

	read(context.Background(), "a")
	require.Empty(t, conditional[len(conditional)-1], "only a composition's reads are conditional")
}

func TestATokenEndpointAskingToWaitIsWaitedFor(t *testing.T) {
	sent := 0
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "40")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer tokens.Close()
	api := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { sent++ }))
	defer api.Close()
	withResolver(t, fakeResolver{"db": {Scheme: httpauth.OAuth2ClientCredentials, Identity: "db/wait",
		Values: map[string]any{"tokenURL": tokens.URL, "clientID": "vela", "clientSecret": "s"}}})

	b := &callmode.Backoff{}
	_, err := Do(callmode.WithBackoff(context.Background(), b), authed(api.URL+"/x", "db"))
	require.ErrorContains(t, err, "status 429")
	_, wait, ok := b.Asked()
	require.True(t, ok, "the grant's wait is the part's")
	require.Equal(t, 40*time.Second, wait)
	require.Zero(t, sent)
}

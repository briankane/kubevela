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

// Package guardedhttp is the vela/http CueX package with the outbound HTTP
// guard applied. It keeps the template, types and request building of
// github.com/kubevela/pkg/cue/cuex/providers/http and only replaces the client,
// so component, trait, policy and source templates that import vela/http get
// the same SSRF checks as workflow HTTP steps.
package guardedhttp

import (
	"context"
	"fmt"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"
	"time"

	kvhttp "github.com/kubevela/pkg/cue/cuex/providers/http"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/util/httpauth"
	"github.com/kubevela/pkg/util/runtime"
	workflowfeatures "github.com/kubevela/workflow/pkg/features"
	"github.com/kubevela/workflow/pkg/utils/httpguard"
	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/readbudget"
	di "github.com/oam-dev/kubevela/pkg/registry"
)

// CredentialResolver resolves the Config a request names into the credentials
// it holds. It is declared here and implemented beside the Config reader,
// which pkg/cue/cuex cannot import; cmd/core/app/bootstrap.go registers it,
// and WithCredentialResolver sets one for a single request.
type CredentialResolver interface {
	Resolve(ctx context.Context, config string) (httpauth.Credentials, error)
}

type resolverKey struct{}

// WithCredentialResolver makes r resolve the Configs requests made with ctx
// name, in place of the registered resolver: a server answering several
// callers resolves each one's Configs with that caller's access.
func WithCredentialResolver(ctx context.Context, r CredentialResolver) context.Context {
	return context.WithValue(ctx, resolverKey{}, r)
}

func resolverFor(ctx context.Context) (CredentialResolver, bool) {
	if r, ok := ctx.Value(resolverKey{}).(CredentialResolver); ok {
		return r, true
	}
	return di.Get[CredentialResolver]()
}

// authenticator caches the tokens and assumed-role keys minted for requests,
// per controller replica.
var authenticator = httpauth.New()

// maxRedirects matches the redirect limit of net/http.
const maxRedirects = 10

func requestPolicy() httpguard.Policy {
	policy := httpguard.Current()
	if utilfeature.DefaultMutableFeatureGate.Enabled(workflowfeatures.BlockPrivateHTTPAddresses) {
		policy.BlockPrivate = true
	}
	return policy
}

// Do runs a vela/http request through the outbound HTTP guard: the deny policy
// on the URL host, the dial-time check on the resolved address, and the same
// checks on every redirect hop. A request naming credentials gets them from
// its Config once the URL has passed, and any token grant it needs goes
// through the same guard.
func Do(ctx context.Context, doParams *kvhttp.DoParams) (*kvhttp.DoReturns, error) {
	params := doParams.Params
	if callmode.Changes(params.Method) {
		mode := callmode.From(ctx)
		if mode.ReadOnly != "" {
			return nil, fmt.Errorf("%s %s was not sent: %s", strings.ToUpper(params.Method), params.URL, mode.ReadOnly)
		}
		if mode.Plan != nil {
			return planned(mode.Plan, callmode.PartFrom(ctx), params), nil
		}
	}
	policy := requestPolicy()
	if parsed, err := neturl.Parse(params.URL); err == nil {
		if err := policy.BlockedHost(parsed.Host); err != nil {
			return nil, err
		}
	}
	req, err := kvhttp.NewRequest(ctx, params)
	if err != nil {
		return nil, err
	}

	transport := httpguard.SecureTransport(nil, policy)
	// The transport is built for this request, so release its idle
	// connections when the request ends.
	defer transport.CloseIdleConnections()
	var creds *httpauth.Credentials
	client := &http.Client{
		// A token grant is sent from inside Authorize, so the host check runs
		// on every request this client sends, not only on the one checked above.
		Transport: hostChecked{next: transport, policy: policy},
		// vela/http has no timeout parameter, so a request may take the longest a workflow HTTP
		// request may set.
		Timeout: httpguard.MaxRequestTimeout,
		// A custom CheckRedirect replaces the net/http default, so the
		// redirect limit is enforced here too.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			if creds != nil {
				httpauth.StripOnRedirect(req, via, *creds)
			}
			return policy.BlockedHost(req.URL.Host)
		},
	}
	ref := params.Request.Auth
	if ref != nil {
		if creds, err = resolve(ctx, ref.Config); err != nil {
			return nil, err
		}
	}
	// A composition's read asks only whether what it last read changed, set
	// before the credentials apply so a signature covers it.
	backoff := callmode.BackoffFrom(ctx)
	var kept *keptRead
	var keptKey string
	if backoff != nil && req.Method == http.MethodGet {
		identity := ""
		if creds != nil {
			identity = creds.Identity
		}
		keptKey = readKey(req, identity)
		if kept = lastRead(keptKey); kept != nil {
			req.Header.Set("If-None-Match", kept.tag)
		}
	}
	if creds != nil {
		if err := authenticator.Authorize(ctx, client, req, *creds); err != nil {
			return nil, fmt.Errorf("credentials from config %q: %w", ref.Config, err)
		}
	}
	if backoff != nil {
		if err := waitForHost(ctx, backoff, req.URL.Hostname()); err != nil {
			return nil, err
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if backoff != nil && askedToWait(resp) {
		// An answer asking to wait says nothing about the object, so it fails
		// the call rather than reaching a template that might read it as gone.
		return nil, fmt.Errorf("rate limited by %s: %s", req.URL.Hostname(), resp.Status)
	}
	b, err := httpguard.ReadResponseBody(resp.Body)
	if err != nil {
		return nil, err
	}
	status, header := resp.StatusCode, resp.Header
	switch {
	case keptKey == "":
	case status == http.StatusNotModified && kept != nil:
		status, header, b = http.StatusOK, kept.header.Clone(), kept.body
	case status == http.StatusOK:
		keepRead(keptKey, resp, b)
	}
	// Charged before CUE is handed the response: parsing it costs many times its size, and a
	// caller that bounds that cost (a source resolution) refuses it here instead. The headers
	// and trailers are returned to CUE with the body, so they are charged with it.
	if err := readbudget.Reserve(ctx, int64(len(b))+headerBytes(header)+headerBytes(resp.Trailer)); err != nil {
		return nil, err
	}
	return &kvhttp.DoReturns{
		Returns: kvhttp.ResponseVars{
			Body:       string(b),
			Header:     header,
			Trailer:    resp.Trailer,
			StatusCode: status,
		},
	}, nil
}

// planned records a changing call a plan would send and answers it as the
// API would on success, echoing the body, so what depends on the answer runs
// on with what is known before the change.
func planned(plan *callmode.Plan, part string, params kvhttp.RequestVars) *kvhttp.DoReturns {
	method := strings.ToUpper(params.Method)
	plan.Add(callmode.Call{Part: part, Method: method, URL: params.URL})
	status := http.StatusOK
	switch method {
	case http.MethodPost:
		status = http.StatusCreated
	case http.MethodDelete:
		status = http.StatusNoContent
	}
	body := params.Request.Body
	if status == http.StatusNoContent {
		body = ""
	}
	return &kvhttp.DoReturns{Returns: kvhttp.ResponseVars{
		Body:       body,
		Header:     http.Header{PlannedHeader: []string{"true"}},
		StatusCode: status,
	}}
}

// PlannedHeader marks an answer a plan made up rather than received.
const PlannedHeader = "X-Vela-Planned"

// resolve reads the credentials the named Config holds. Nothing it read is
// returned to CUE.
func resolve(ctx context.Context, config string) (*httpauth.Credentials, error) {
	resolver, ok := resolverFor(ctx)
	if !ok {
		return nil, fmt.Errorf("credentials from config %q cannot be resolved here: no Config resolver is registered", config)
	}
	creds, err := resolver.Resolve(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("credentials from config %q: %w", config, err)
	}
	return &creds, nil
}

// retryAfter is the wait a Retry-After header asks for, in seconds or as a
// date, zero when it names none.
func retryAfter(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		return max(time.Duration(secs)*time.Second, 0)
	}
	if at, err := http.ParseTime(v); err == nil {
		return max(at.Sub(now), 0)
	}
	return 0
}

// hostChecked refuses a request to a host the deny policy names before
// passing it on, and notes the wait a composition run's request is asked for,
// a token grant's as well as the call's.
type hostChecked struct {
	next   http.RoundTripper
	policy httpguard.Policy
}

func (h hostChecked) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := h.policy.BlockedHost(req.URL.Host); err != nil {
		return nil, err
	}
	resp, err := h.next.RoundTrip(req)
	if b := callmode.BackoffFrom(req.Context()); b != nil && err == nil && askedToWait(resp) {
		b.Note(req.URL.Hostname(), retryAfter(resp.Header.Get("Retry-After"), time.Now()))
	}
	return resp, err
}

// askedToWait is an answer asking the caller to come back later.
func askedToWait(resp *http.Response) bool {
	return resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable
}

// headerBytes is the size of the names and values of h.
func headerBytes(h http.Header) int64 {
	var n int64
	for k, vs := range h {
		for _, v := range vs {
			n += int64(len(k) + len(v))
		}
	}
	return n
}

// Package is vela/http with the upstream template and a guarded "do".
var Package = runtime.Must(cuexruntime.NewInternalPackage(kvhttp.ProviderName,
	strings.Join(kvhttp.Package.GetTemplates(), "\n"),
	map[string]cuexruntime.ProviderFn{
		// A request holds nothing shared with the others and spends its time
		// waiting on the network, so a template asking for @concurrency gets it.
		"do": cuexruntime.Concurrent(cuexruntime.GenericProviderFn[kvhttp.DoParams, kvhttp.DoReturns](Do)),
	}))

// sourceMethods are the methods a SourceDefinition may send. A source is a
// read: GET and HEAD, and POST, which some endpoints need to return data.
var sourceMethods = map[string]bool{http.MethodGet: true, http.MethodHead: true, http.MethodPost: true}

// SourceDo is Do for SourceDefinitions: it refuses any method other than
// GET, HEAD and POST before anything is sent.
func SourceDo(ctx context.Context, doParams *kvhttp.DoParams) (*kvhttp.DoReturns, error) {
	method := strings.ToUpper(strings.TrimSpace(doParams.Params.Method))
	if method == "" {
		method = http.MethodGet
	}
	if !sourceMethods[method] {
		return nil, fmt.Errorf("a source may not send %s requests: sources read, so only GET, HEAD and POST are allowed", method)
	}
	// Send the method that was checked, not the caller's spelling of it, so a
	// "get" goes out as GET. The copy leaves the caller's params untouched.
	normalised := *doParams
	normalised.Params.Method = method
	return Do(ctx, &normalised)
}

// SourcePackage is Package for SourceDefinitions, refusing methods that
// change what they call (SourceDo).
var SourcePackage = runtime.Must(cuexruntime.NewInternalPackage(kvhttp.ProviderName,
	strings.Join(kvhttp.Package.GetTemplates(), "\n"),
	map[string]cuexruntime.ProviderFn{
		"do": cuexruntime.Concurrent(cuexruntime.GenericProviderFn[kvhttp.DoParams, kvhttp.DoReturns](SourceDo)),
	}))

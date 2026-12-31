# How the Gateway and the SDK Work

**Parent:** [KEP-2.5: Cluster Credentials & Signed Dispatch](../README.md). What they agree on is [The Contract in Full](04-contract-reference.md). This page is the algorithms, and the rules that are easy to get wrong.

Code is quoted from cluster-gateway at `5a42d21`: [#224](https://github.com/oam-dev/cluster-gateway/pull/224) at `913322f` with the follow-on for refused credentials.

## Rules that are easy to get wrong

Each is a fault that was made, found in review, or found on a real cluster.

| Rule | The obvious way, and what it does |
| --- | --- |
| **Resolve after the caller is authorised** | Resolving while the object is fetched makes a credential for a caller who is then refused |
| **`get` and `list` never call a provider** | A page listing clusters would mint one credential for each |
| **Check the gate, the registration and the config on every request, held credential or not** | Serving from memory first keeps a cluster open after its provider was removed or its config changed |
| **"Cannot list registrations" is not "no registration"** | Treating them alike drops every credential each time the API server blinks |
| **One entry per cluster, whatever the config** | Keyed by config alone, each edit of a Secret leaves a live credential behind in memory |
| **A shared call must not end when one caller gives up** | The first caller's cancelled context fails everyone who was waiting |
| **Back off after a failure, and look at the backoff inside the shared call** | Otherwise each waiting request calls a provider that is down, one after the other |
| **Never hold a lock during a call. Apply the answer only if the entry is still the one asked about** | A slow answer overwrites a newer config's credential |
| **A new endpoint and its credential go in together** | In between, the old cluster's token goes to the new address |
| **Clone what is handed out** | Callers share the cached slices |
| **Never take a CA away the moment the cloud stops returning it** | During a rotation some API servers still show the old one |
| **A `401` through `/proxy/` of a pod, service or node may be the workload's own** | Any workload could make the gateway throw credentials away |
| **Do not replay a request after replacing its credential** | The body has been read, and an upgrade has no second go. Kubernetes clients retry a `503` with `Retry-After` themselves |
| **A provider cluster ignores `HTTPS_PROXY`** | The proxy would resolve the name, and the dial guard would check the proxy's address |
| **client-go does not cache transports with a custom dialer** | Each request opens its own connection. The gateway keeps one pool per cluster |
| **Upgrades report a dial error as text** | `errors.As` finds nothing, and a wrong CA comes back as a bare 500. The TLS check has to record the error itself |
| **Text a provider or a cloud chose is never logged unmarked, nor passed on whole** | It can hold a token, or be endless |

## In the gateway

### Resolving a request

```mermaid
flowchart TD
    R["Request, caller authorised"] --> G{"Gate on?"}
    G -->|no| FD["Release all of the provider's<br/>FeatureDisabled"]
    G -->|yes| L{"Registration?"}
    L -->|"none, two, or bad"| NR["Release all of the provider's<br/>ProviderNotRegistered or<br/>ProviderIncompatible"]
    L -->|"cannot list"| SV{"Held, and not within<br/>30s of its end?"}
    SV -->|yes| USE["Use it"]
    SV -->|no| PU["ProviderUnavailable"]
    L -->|one| C{"Config canonical<br/>and matches the schema?"}
    C -->|no| CI["ConfigInvalid"]
    C -->|yes| H{"Entry held for<br/>this config?"}
    H -->|"yes, not due"| USE
    H -->|"yes, due"| RF["GetCredential<br/>for the endpoint held"]
    H -->|no| D["DescribeCluster,<br/>then GetCredential"]
    RF --> USE
    D --> USE
```

`pkg/credentialprovider/resolver.go`

```go
// Resolve checks the gate, the registration and the config on every call, then serves the cache or calls
// the provider. The error is always *Error. With the gate off or no usable registration, everything held for
// the provider is released; while the registrations cannot be listed, a cached entry is served as long as a
// stale one would be.
func (r *Resolver) Resolve(ctx context.Context, req Request) (*Access, error) {
	reg, config, err := r.admit(ctx, req)
	if e := (*Error)(nil); errors.As(err, &e) && e.Reason == ReasonProviderUnavailable {
		return r.servable(req, err)
	}
	if err != nil {
		return nil, err
	}

	s, key, set := slot{req.Provider, req.Cluster}, cacheKey(req.Provider, req.Cluster, config), r.settings(req)
	now := r.now()
	if e, ok := r.cache.get(s, key, now); ok {
		if !now.Before(e.desc.dueAt(set.describe)) {
			r.describeLater(ctx, reg, req, config, s, key, set)
		}
		if now.Before(r.refreshAt(e, req, set)) {
			return e.access.clone(), nil
		}
	}
	v, err := shared(ctx, &r.cache.group, key, func(ctx context.Context) (any, error) {
		a, e := r.load(ctx, reg, req, config, s, key, set)
		if e != nil {
			return nil, e
		}
		return a, nil
	})
	var e *Error
	switch {
	case errors.As(err, &e):
		return nil, e
	case err != nil:
		return nil, &Error{Reason: ReasonProviderUnavailable, Provider: req.Provider, Message: "the request ended before the provider answered: " + err.Error()}
	}
	return v.(Access).clone(), nil
}

// admit checks the gate, the registration and the config, and returns the registration and the canonical config.
// With the gate off or no usable registration, everything held for the provider is released.
func (r *Resolver) admit(ctx context.Context, req Request) (*registration, []byte, error) {
	if !r.enabled() {
		r.release(req.Provider)
		return nil, nil, &Error{Reason: ReasonFeatureDisabled, Provider: req.Provider, Message: "the feature gate ClusterCredentialProviders is off"}
	}
	reg, err := r.registry.lookup(ctx, req.Provider)
	if err != nil {
		if e := (*Error)(nil); !errors.As(err, &e) || e.Reason != ReasonProviderUnavailable {
			r.release(req.Provider)
		}
		return nil, nil, err
	}
	config, err := schema.Canonicalize(req.Config)
	if err != nil {
		return nil, nil, &Error{Reason: ReasonConfigInvalid, Provider: req.Provider, Message: "provider-config of cluster " + req.Cluster + " is not JSON"}
	}
	if err := reg.validator.Validate(config); err != nil {
		return nil, nil, &Error{Reason: ReasonConfigInvalid, Provider: req.Provider,
			Message: "provider-config of cluster " + req.Cluster + " " + fieldErrors(err)}
	}
	return reg, config, nil
}

// load runs once per key at a time. A new entry starts from the cluster's description; a refresh asks for the
// credential only, for the endpoint held.
func (r *Resolver) load(ctx context.Context, reg *registration, req Request, config []byte, s slot, key string, set settings) (Access, *Error) {
	now := r.now()
	old, ok := r.cache.peek(s, key)
	switch {
	case ok && now.Before(r.refreshAt(old, req, set)):
		return old.access, nil // refreshed by the round that ended just before this one
	case ok && now.Before(old.retryAt):
		return serveStale(old, now)
	}

	en, e := old, (*Error)(nil)
	if !ok {
		en = entry{key: key, lastUsed: now}
		var a answer
		if a, e = r.describe(ctx, reg, req, config, set.describe/2); e == nil {
			en.described(a, now, set.retention)
		}
	}
	var c credential
	if e == nil {
		c, e = r.credential(ctx, reg, req, config, en.access.Endpoint, nil)
	}
	if e != nil {
		// The message is left out: it carries text the provider chose.
		klog.ErrorS(nil, "Provider credential load failed", "provider", req.Provider, "cluster", req.Cluster, "refresh", ok,
			"reason", e.Reason, "code", e.code, "requestID", e.requestID)
		if !ok {
			return Access{}, e
		}
		if e.Reason != ReasonProviderUnavailable {
			r.cache.drop(s, key)
			return Access{}, e
		}
		cur, held := r.cache.update(s, key, func(cur *entry) {
			cur.backoff = min(max(2*cur.backoff, firstBackoff), maxBackoff)
			cur.retryAt, cur.lastError = now.Add(cur.backoff), e
		})
		if !held {
			return Access{}, e
		}
		return serveStale(cur, now)
	}
	if !ok {
		en.setCredential(c, now)
		r.cache.put(s, en)
		return en.access, nil
	}
	cur, held := r.cache.update(s, key, func(cur *entry) {
		// A describe that moved the cluster meanwhile fetched the credential for the new endpoint itself.
		if cur.access.Endpoint == old.access.Endpoint {
			cur.setCredential(c, now)
		}
	})
	if !held {
		en.setCredential(c, now)
		return en.access, nil
	}
	return cur.access, nil
}
```

When registrations cannot be listed, `servable` still makes the canonical config and looks up *that*. A credential made for an older config is never served. What it cannot check then is the schema, which is in the registration.

<details>
<summary>Serving without a registration, letting go, and describing (pkg/credentialprovider/resolver.go)</summary>

```go
// servable returns the cached access for req while it may be served stale, and err otherwise.
func (r *Resolver) servable(req Request, err error) (*Access, error) {
	config, cerr := schema.Canonicalize(req.Config)
	if cerr != nil {
		return nil, err
	}
	now := r.now()
	if e, ok := r.cache.get(slot{req.Provider, req.Cluster}, cacheKey(req.Provider, req.Cluster, config), now); ok && e.servable(now) {
		return e.access.clone(), nil
	}
	return nil, err
}

// release drops the provider's cached entries, connection, parsed registration and gateway token.
func (r *Resolver) release(provider string) {
	r.cache.dropProvider(provider)
	r.clients.drop(provider)
	r.registry.forget(provider)
	r.tokens.forget(provider)
}

// describe returns the cluster's checked description from DescribeCluster, or from the config keys endpoint and
// caData when the provider does not describe clusters.
func (r *Resolver) describe(ctx context.Context, reg *registration, req Request, config []byte, maxAge time.Duration) (answer, *Error) {
	a, ca, e := r.ask(ctx, reg, req, config, maxAge)
	if e != nil {
		return answer{}, e
	}
	if err := CheckEndpoint(a.endpoint, ca); err != nil {
		return answer{}, &Error{Reason: ReasonConfigInvalid, Provider: req.Provider, Message: "cluster " + req.Cluster + ": " + err.Error()}
	}
	if a.cas = splitPEM(ca); len(a.cas) > maxCAs {
		klog.ErrorS(nil, "Provider CA bundle refused", "provider", req.Provider, "cluster", req.Cluster,
			"certificates", len(a.cas), "limit", maxCAs)
		return answer{}, &Error{Reason: ReasonConfigInvalid, Provider: req.Provider,
			Message: fmt.Sprintf("cluster %s: the CA bundle holds %d certificates, more than %d", req.Cluster, len(a.cas), maxCAs)}
	}
	return a, nil
}

func (r *Resolver) ask(ctx context.Context, reg *registration, req Request, config []byte, maxAge time.Duration) (answer, []byte, *Error) {
	if reg.describe {
		cc, cctx, cancel, e := r.connect(ctx, reg, req.Provider)
		if e != nil {
			return answer{}, nil, e
		}
		defer cancel()
		id := newRequestID()
		d, err := v1alpha1.NewCredentialProviderClient(cc).DescribeCluster(cctx, &v1alpha1.DescribeClusterRequest{
			Cluster: req.Cluster, ConfigJson: config, RequestId: id, MaxAge: durationpb.New(maxAge),
		})
		if err == nil {
			return answer{endpoint: d.GetEndpoint(), cloud: cloudStatus(d)}, d.GetCaPem(), nil
		}
		if status.Code(err) != codes.Unimplemented {
			return answer{}, nil, r.callError(req.Provider, "DescribeCluster", id, cc, err)
		}
	}
	var c struct {
		Endpoint string `json:"endpoint"`
		CAData   string `json:"caData"` // base64, as in a kubeconfig
	}
	if json.Unmarshal(config, &c) != nil || c.Endpoint == "" || c.CAData == "" {
		return answer{}, nil, &Error{Reason: ReasonConfigInvalid, Provider: req.Provider,
			Message: "the provider does not describe clusters and provider-config of cluster " + req.Cluster + " has no valid endpoint and caData"}
	}
	ca, err := base64.StdEncoding.DecodeString(c.CAData)
	if err != nil {
		return answer{}, nil, &Error{Reason: ReasonConfigInvalid, Provider: req.Provider, Message: "provider-config of cluster " + req.Cluster + ": caData is not base64"}
	}
	return answer{endpoint: c.Endpoint}, ca, nil
}
```

</details>

<details>
<summary>Checking the credential, and when to renew it (pkg/credentialprovider/resolver.go)</summary>

```go
// credential gets a credential for endpoint, and not the one refused is the hash of, if any. A credential that is
// already expired is ProviderUnavailable.
func (r *Resolver) credential(ctx context.Context, reg *registration, req Request, config []byte, endpoint string, refused []byte) (credential, *Error) {
	id := newRequestID()
	cred, e := r.getCredential(ctx, reg, req, config, endpoint, id, refused)
	if e != nil {
		return credential{}, e
	}
	c := credential{
		token: cred.GetToken(), cert: cred.GetClientCertificate().GetCertPem(), key: cred.GetClientCertificate().GetKeyPem(),
	}
	if cred.GetExpiration() != nil {
		if c.expiry = cred.GetExpiration().AsTime(); !c.expiry.After(r.now()) {
			return credential{}, &Error{Reason: ReasonProviderUnavailable, Provider: req.Provider, requestID: id,
				Message: "GetCredential: the credential for cluster " + req.Cluster + " expired at " + c.expiry.UTC().Format(time.RFC3339)}
		}
	}
	isToken := c.token != "" && len(c.cert) == 0 && len(c.key) == 0
	isPair := c.token == "" && len(c.cert) > 0 && len(c.key) > 0
	if !isToken && !isPair {
		return credential{}, &Error{Reason: ReasonProviderIncompatible, Provider: req.Provider, requestID: id,
			Message: "GetCredential: the credential for cluster " + req.Cluster + " is neither a token nor a complete certificate and key"}
	}
	return c, nil
}

// refreshAt is when the credential is refreshed: at the token refresh interval in effect or at 80% of its life,
// whichever is sooner, and not sooner than minRefresh after its fetch unless the credential expires first.
func (r *Resolver) refreshAt(e entry, req Request, s settings) time.Time {
	refresh := e.life * 8 / 10
	if s.refresh > refresh {
		r.logOnce(req.Cluster, "token refresh interval", s.refresh, "Using 80% of the credential's life instead of a longer token refresh interval")
	} else if s.refresh > 0 {
		refresh = s.refresh
	}
	return e.fetchedAt.Add(min(max(refresh, minRefresh), e.life))
}

// callError maps a gRPC error to the reason the design's error table names. A provider that refused the
// gateway's token gets a new one on the next call; after UNAVAILABLE on a Ready connection the next call may dial again.
func (r *Resolver) callError(provider, method, requestID string, cc *grpc.ClientConn, err error) *Error {
	st := status.Convert(err)
	switch st.Code() {
	case codes.Unauthenticated:
		r.tokens.forget(provider)
	case codes.Unavailable:
		r.clients.reset(provider, cc)
	}
	reason := ReasonProviderUnavailable
	switch st.Code() {
	case codes.PermissionDenied:
		reason = ReasonAccessDenied
	case codes.InvalidArgument:
		reason = ReasonConfigInvalid
	case codes.Unimplemented:
		reason = ReasonProviderIncompatible
	}
	return &Error{Reason: reason, Provider: provider, Message: fmt.Sprintf("%s: %s: %s", method, st.Code(), truncate(st.Message())),
		code: st.Code().String(), requestID: requestID}
}
```

</details>

### What is held

`pkg/credentialprovider/cache.go`

```go
const (
	defaultCredentialLife = 10 * time.Minute
	noExpiryStaleFor      = time.Hour      // a credential without an expiry is served at most this long after its fetch
	maxCredentialLife     = 24 * time.Hour // bounds the life used for the refresh point, so a far expiry cannot overflow
	minRefresh            = 5 * time.Second
	staleMargin           = 30 * time.Second
	firstBackoff          = 5 * time.Second
	maxBackoff            = time.Minute
	idleAfter             = 30 * time.Minute
	sweepEvery            = time.Minute
)

// slot is where a cluster's one entry lives: the entry for a new config of the cluster replaces the old one.
type slot struct{ provider, cluster string }

type entry struct {
	key        string // the cacheKey of the config the access was resolved for
	access     Access
	staleUntil time.Time // a stale entry is served until then
	fetchedAt  time.Time
	life       time.Duration // the credential's life at fetchedAt, at most maxCredentialLife
	lastUsed   time.Time
	retryAt    time.Time     // after a failed refresh, no provider call before this
	backoff    time.Duration // the last wait; zero after a success
	lastError  *Error        // the last failed refresh
	desc       description
	forcedAt   time.Time // the last describe after a rejected certificate
	forcedErr  *Error    // the error of that describe, answered until the next one
	refusedAt  time.Time // the last fetch after a refused credential
}

// setCredential holds a credential fetched now and ends the refresh backoff.
func (e *entry) setCredential(c credential, now time.Time) {
	e.life, e.staleUntil = defaultCredentialLife, now.Add(noExpiryStaleFor)
	if !c.expiry.IsZero() {
		e.life, e.staleUntil = min(c.expiry.Sub(now), maxCredentialLife), c.expiry.Add(-staleMargin)
	}
	e.access.Token, e.access.ClientCertificate, e.access.ClientKey = c.token, c.cert, c.key
	e.fetchedAt, e.retryAt, e.backoff, e.lastError = now, time.Time{}, 0, nil
}

// cacheKey hashes the provider name, the cluster name and the canonical config, each with its length in front.
func cacheKey(provider, cluster string, config []byte) string {
	h := sha256.New()
	for _, part := range [][]byte{[]byte(provider), []byte(cluster), config} {
		h.Write(binary.BigEndian.AppendUint64(nil, uint64(len(part))))
		h.Write(part)
	}
	return hex.EncodeToString(h.Sum(nil))
}
```

| Constant | Value | Used for |
| --- | --- | --- |
| `defaultCredentialLife` | 10 minutes | The renewal point of a credential with no expiry |
| `noExpiryStaleFor` | 1 hour | How long such a credential may be served if it cannot be renewed |
| `maxCredentialLife` | 24 hours | Bounds the life used to find the renewal point |
| `minRefresh` | 5 seconds | A credential with a tiny life is not renewed on every request |
| `staleMargin` | 30 seconds | A credential is not sent out this close to its end |
| `firstBackoff`, `maxBackoff` | 5 seconds, 1 minute | After a failed renewal, doubling |
| `idleAfter`, `sweepEvery` | 30 minutes, 1 minute | A cluster nobody asks for is forgotten. The sweep runs on a request, not on a timer |

`cacheKey` puts each part's length in front of it. Without that, a provider `ab` with a cluster `c` has the key of `a` with `bc`.

### Sharing calls

`pkg/credentialprovider/client.go`

```go
// shared runs fn once for the concurrent callers of key, on a context detached from the caller with its
// own callTimeout, so one caller giving up does not fail the others. Each caller returns when its own ctx ends.
func shared(ctx context.Context, g *singleflight.Group, key string, fn func(context.Context) (any, error)) (any, error) {
	ch := g.DoChan(key, func() (any, error) {
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), callTimeout)
		defer cancel()
		return fn(fctx)
	})
	select {
	case r := <-ch:
		return r.Val, r.Err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
```

It is keyed by the cache key, with a suffix per kind of work: none for a renewal, `/describe`, `/forced`, `/refused`. A scheduled describe so never holds up a renewal.

### Describing a cluster

`dueAt` puts it every `describe-interval`. The request that finds it due starts it and does not wait. It asks with `max_age` of half the interval, so that a second gateway replica gets the first one's answer.

<details>
<summary>Scheduled describe (pkg/credentialprovider/describe.go)</summary>

```go
// describeLater starts the scheduled describe, shared with the callers that find it due as well, and does not
// wait for it.
func (r *Resolver) describeLater(ctx context.Context, reg *registration, req Request, config []byte, s slot, key string, set settings) {
	r.cache.group.DoChan(key+"/describe", func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), callTimeout)
		defer cancel()
		// A round that ended just before this one may have described the cluster already.
		if e, ok := r.cache.peek(s, key); ok && !r.now().Before(e.desc.dueAt(set.describe)) {
			_, _ = r.redescribe(ctx, reg, req, config, s, key, set, set.describe/2)
		}
		return nil, nil
	})
}

// redescribe asks DescribeCluster again and applies the answer, fetching the credential again when the endpoint
// changed. A failed call or a refused answer changes nothing but the describe backoff. It reports whether the
// endpoint or the CA bundle changed.
func (r *Resolver) redescribe(ctx context.Context, reg *registration, req Request, config []byte, s slot, key string, set settings, maxAge time.Duration) (bool, *Error) {
	old, ok := r.cache.peek(s, key)
	if !ok {
		return false, nil
	}
	a, e := r.describe(ctx, reg, req, config, maxAge)
	moved := e == nil && a.endpoint != old.access.Endpoint
	var c credential
	if moved {
		c, e = r.credential(ctx, reg, req, config, a.endpoint, nil)
	}
	now := r.now()
	if e != nil {
		klog.ErrorS(nil, "Provider describe failed", "provider", req.Provider, "cluster", req.Cluster,
			"reason", e.Reason, "code", e.code, "requestID", e.requestID)
		r.cache.update(s, key, func(cur *entry) {
			cur.desc.backoff = min(max(2*cur.desc.backoff, firstBackoff), maxBackoff)
			cur.desc.retryAt = now.Add(cur.desc.backoff)
		})
		return false, e
	}
	changed := false
	r.cache.update(s, key, func(cur *entry) {
		if cur.access.Endpoint != old.access.Endpoint {
			// Another describe moved the cluster meanwhile; this answer is older than the one applied. The
			// endpoint did change since the caller's request, so the caller retries rather than reporting CAMismatch.
			changed = true
			return
		}
		endpoint, ca := cur.access.Endpoint, cur.access.CA
		cur.described(a, now, set.retention)
		if moved {
			cur.setCredential(c, now)
		}
		changed = endpoint != cur.access.Endpoint || !bytes.Equal(ca, cur.access.CA)
	})
	return changed, nil
}
```

</details>

**An answer the gateway cannot use is not kept, phase and all.** On the first request it is that request's error. On a schedule it is logged, and what was held stays. So a cluster still being made, which has no endpoint, is `ConfigInvalid` and not `status.cloud.phase: Unavailable`.

**Keeping an old CA.** The bundle is what the provider returned, followed by CAs it used to return, newest first, 16 in all. An old CA goes `ca-retention` after the *newest* CA was first seen. Counted from its own first sight, a CA older than a week would go the moment its successor appeared, which is when it is needed.

`pkg/credentialprovider/describe.go`

```go
// described applies an answer of at most maxCAs CAs. A CA the answer did not return stays for retention after the
// newest CA held or returned was first seen, newest first, while fewer than maxCAs are held.
func (e *entry) described(a answer, now time.Time, retention time.Duration) {
	bundle := make([]heldCA, 0, len(a.cas)+len(e.desc.bundle))
	var newest time.Time
	for _, h := range e.desc.bundle {
		if h.firstSeen.After(newest) {
			newest = h.firstSeen
		}
	}
	for _, p := range a.cas {
		if slices.ContainsFunc(bundle, func(c heldCA) bool { return bytes.Equal(c.pem, p) }) {
			continue
		}
		c := heldCA{pem: p, firstSeen: now}
		if i := slices.IndexFunc(e.desc.bundle, func(h heldCA) bool { return bytes.Equal(h.pem, p) }); i >= 0 {
			c.firstSeen = e.desc.bundle[i].firstSeen
		}
		if c.firstSeen.After(newest) {
			newest = c.firstSeen
		}
		bundle = append(bundle, c)
	}
	var retained []heldCA
	for _, h := range e.desc.bundle {
		if now.Before(newest.Add(retention)) && !slices.ContainsFunc(bundle, func(c heldCA) bool { return bytes.Equal(c.pem, h.pem) }) {
			retained = append(retained, h)
		}
	}
	slices.SortStableFunc(retained, func(x, y heldCA) int { return y.firstSeen.Compare(x.firstSeen) })
	bundle = append(bundle, retained[:max(0, min(len(retained), maxCAs-len(bundle)))]...)
	bundle = bundle[:min(len(bundle), maxCAs)]
	var ca []byte
	for _, c := range bundle {
		ca = append(ca, c.pem...)
	}
	e.desc = description{bundle: bundle, cloud: a.cloud, describedAt: now}
	e.access.Endpoint, e.access.CA = a.endpoint, ca
}
```

**After a rejected certificate** a describe is forced, once a minute per cluster, and its error is remembered for that minute, so that everyone gets the same answer:

<details>
<summary>CertificateRejected (pkg/credentialprovider/describe.go)</summary>

```go
// CertificateRejected is called after the cluster's certificate failed verification against usedCA, the bundle
// Resolve returned for the failed request. When the bundle held now differs, the error is ProviderUnavailable with
// a retry hint of one second and no provider is called. Otherwise it describes the cluster again, asking the cloud,
// at most once a minute per cluster. The error is ProviderUnavailable with a retry hint of one second when the
// endpoint or the bundle changed, ProviderUnavailable when nothing is held or the last describe failed, CAMismatch
// otherwise, or the error Resolve would return now.
func (r *Resolver) CertificateRejected(ctx context.Context, req Request, usedCA []byte) error {
	reg, config, err := r.admit(ctx, req)
	if err != nil {
		return err
	}
	s, key, set := slot{req.Provider, req.Cluster}, cacheKey(req.Provider, req.Cluster, config), r.settings(req)
	held, ok := r.cache.peek(s, key)
	if !ok {
		return &Error{Reason: ReasonProviderUnavailable, Provider: req.Provider, Message: "nothing is held for cluster " + req.Cluster}
	}
	if !bytes.Equal(held.access.CA, usedCA) {
		return bundleChanged(req)
	}
	v, err := shared(ctx, &r.cache.group, key+"/forced", func(ctx context.Context) (any, error) {
		now, claimed, failed := r.now(), false, (*Error)(nil)
		r.cache.update(s, key, func(cur *entry) {
			if claimed = now.Sub(cur.forcedAt) >= forcedEvery; claimed {
				cur.forcedAt = now
			}
			failed = cur.forcedErr
		})
		switch {
		case !claimed && failed != nil:
			return nil, failed
		case !claimed:
			return false, nil
		}
		changed, e := r.redescribe(ctx, reg, req, config, s, key, set, 0)
		r.cache.update(s, key, func(cur *entry) { cur.forcedErr = e })
		if e != nil {
			return nil, e
		}
		return changed, nil
	})
	var e *Error
	switch {
	case errors.As(err, &e):
		return &Error{Reason: ReasonProviderUnavailable, Provider: req.Provider,
			Message: "describe cluster " + req.Cluster + " after its certificate was rejected: " + e.Message}
	case err != nil:
		return &Error{Reason: ReasonProviderUnavailable, Provider: req.Provider, Message: "the request ended before the provider answered: " + err.Error()}
	case v.(bool):
		return bundleChanged(req)
	}
	d, _ := r.Describe(req)
	return &Error{Reason: ReasonCAMismatch, Provider: req.Provider,
		Message: "the certificate of cluster " + req.Cluster + " at " + d.Endpoint + " does not verify against the CA bundle the provider returns"}
}
```

</details>

Any failure to verify counts: another CA, an expired certificate, or another host's name. The message for all of them says the certificate does not verify against the CA bundle, which for the last two is only half of it. The gateway's log has the error of the TLS library.

### After a 401 (follow-on)

`pkg/credentialprovider/refused.go`

```go
// CredentialRefused is called after the cluster answered 401 to the token, or the certificate, that Resolve
// returned for the request. The error is ProviderUnavailable with a retry hint of one second when another
// credential is held by now, or when the provider gives another one, which it is asked for at most once a minute
// per cluster. A provider that denies access, or finds the config invalid, ends the entry as it does on a refresh,
// and its error is returned. Otherwise the result is nil: nothing better is to be had, and the 401 stands.
func (r *Resolver) CredentialRefused(ctx context.Context, req Request, token string, cert []byte) error {
	reg, config, err := r.admit(ctx, req)
	if err != nil {
		return nil
	}
	s, key := slot{req.Provider, req.Cluster}, cacheKey(req.Provider, req.Cluster, config)
	refused := v1alpha1.CredentialSHA256(token, cert)
	_, err = shared(ctx, &r.cache.group, key+"/refused", func(ctx context.Context) (any, error) {
		now, claimed, endpoint := r.now(), false, ""
		r.cache.update(s, key, func(cur *entry) {
			// Another credential may be held by now.
			if claimed = now.Sub(cur.refusedAt) >= refusedEvery && bytes.Equal(cur.access.sha256(), refused); claimed {
				cur.refusedAt, endpoint = now, cur.access.Endpoint
			}
		})
		if !claimed {
			return nil, nil
		}
		c, e := r.credential(ctx, reg, req, config, endpoint, refused)
		if e != nil {
			klog.ErrorS(nil, "Provider credential load after a refused credential failed", "provider", req.Provider, "cluster", req.Cluster,
				"reason", e.Reason, "code", e.code, "requestID", e.requestID)
			if e.Reason == ReasonProviderUnavailable {
				return nil, nil
			}
			r.cache.drop(s, key)
			return nil, e
		}
		r.cache.update(s, key, func(cur *entry) {
			// Another credential was fetched meanwhile, for this endpoint or a new one.
			if bytes.Equal(cur.access.sha256(), refused) {
				cur.setCredential(c, now)
			}
		})
		return nil, nil
	})
	if e := (*Error)(nil); errors.As(err, &e) {
		return e
	}
	if held, ok := r.cache.peek(s, key); ok && bytes.Equal(held.access.sha256(), refused) {
		return nil
	}
	return &Error{Reason: ReasonProviderUnavailable, Provider: req.Provider, RetryAfterSeconds: 1,
		Message: "cluster " + req.Cluster + " refused its credential, which was replaced; retry the request"}
}
```

It returns nil when nothing better is to be had, and the cluster's `401` goes back as it came. It sits around the transport, where the API server's `401` is still a response:

`pkg/apis/cluster/v1alpha1/clustergateway_provider.go`

```go
// replacingRefused returns rt with a 401 of the cluster turned into the status the resolver gives for the refused
// credential, if it gives one. The cluster authenticates before it acts, so the request can be sent again.
func replacingRefused(rt http.RoundTripper, cluster *ClusterGateway) http.RoundTripper {
	return RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
		resp, err := rt.RoundTrip(r)
		if err != nil || resp.StatusCode != http.StatusUnauthorized {
			return resp, err
		}
		resolver, req, ok := resolverFor(r.Context(), cluster)
		if !ok {
			return resp, nil
		}
		if u, ok := request.UserFrom(r.Context()); ok {
			req.TriggeredBy = u.GetName()
		}
		cred := cluster.Spec.Access.Credential
		var cert []byte
		if cred.X509 != nil {
			cert = cred.X509.Certificate
		}
		if err := resolver.CredentialRefused(r.Context(), req, cred.ServiceAccountToken, cert); err != nil {
			_ = resp.Body.Close()
			return nil, err
		}
		return resp, nil
	})
}
```

`toWorkload`, in the proxy handler, is set when the path is a `proxy` subresource. The wrapper is then left out.

### Reaching the cluster

1. `CheckEndpoint` when a description comes in: `https`, no user info, a host that is not `localhost` or a number in disguise (`2130706433`, `0x7f.1`), an address the policy allows, a CA that parses.
2. `DialContext` on each connection: resolves once, refuses if **any** address is denied, and dials the addresses it checked. The name is never looked up a second time. An IPv4 address written as IPv6 (`::ffff:169.254.169.254`) is turned back first. NAT64 and 6to4 forms are not, so a hub with a NAT64 gateway needs a network policy as well.
3. TLS against the CA held. `Insecure` is set to false whatever else is configured.

<details>
<summary>The endpoint check and the dialer (pkg/credentialprovider/endpoint.go)</summary>

```go
// CheckEndpoint validates an endpoint URL and a CA returned by a provider.
func CheckEndpoint(endpoint string, caPEM []byte) error {
	u, err := url.Parse(endpoint)
	if err != nil {
		// The parse error quotes the raw URL, which may carry a password.
		return errors.New("endpoint is not a valid URL")
	}
	shown := truncate(u.Redacted())
	if u.Scheme != "https" {
		return fmt.Errorf("endpoint %s: scheme must be https", shown)
	}
	if u.User != nil {
		return fmt.Errorf("endpoint %s: user info is not allowed", shown)
	}
	host := strings.ToLower(strings.TrimRight(u.Hostname(), "."))
	if host == "" {
		return fmt.Errorf("endpoint %s: no host", shown)
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return fmt.Errorf("endpoint %s: host localhost is denied", shown)
	}
	a, err := netip.ParseAddr(host)
	switch {
	case err == nil && dialpolicy.Refuses(dialPolicy, a) != "":
		// The configured policy, as at dial time, so a literal address the dial would refuse fails here already.
		return fmt.Errorf("endpoint %s: address %s is denied (%s, --spoke-dial-policy=%s)", shown, a, dialpolicy.Refuses(dialPolicy, a), dialPolicy)
	case err != nil && numericLabel.MatchString(host[strings.LastIndex(host, ".")+1:]):
		return fmt.Errorf("endpoint %s: numeric host is not a valid IP address", shown)
	}
	if !x509.NewCertPool().AppendCertsFromPEM(caPEM) {
		return fmt.Errorf("endpoint %s: CA holds no PEM certificate", shown)
	}
	return nil
}

// DialContext is a net dialer that resolves the host, refuses when any resolved
// address is denied, and connects to a checked address. A name that passed
// CheckEndpoint cannot later point the connection at a denied address.
func DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	addrs, err := lookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("host %s resolves to no address", host)
	}
	for _, ia := range addrs {
		a, ok := netip.AddrFromSlice(ia.IP)
		if !ok {
			return nil, fmt.Errorf("host %s resolves to an invalid address %s", host, ia.String())
		}
		if r := dialDenied(a); r != "" {
			return nil, &dialpolicy.DeniedError{Host: host, Address: ia.String(), Policy: dialPolicy, Range: r}
		}
	}
	for i, ia := range addrs {
		var conn net.Conn
		if conn, err = dialAttempt(ctx, network, net.JoinHostPort(ia.String(), port), len(addrs)-i); err == nil {
			return conn, nil
		}
	}
	return nil, err
}

// dialAttempt connects to one address with an equal share of the time left among the addresses not yet tried.
func dialAttempt(ctx context.Context, network, address string, left int) (net.Conn, error) {
	timeout := dialAttemptTimeout
	if deadline, ok := ctx.Deadline(); ok {
		timeout = min(timeout, time.Until(deadline)/time.Duration(left))
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return dialAddr(ctx, network, address)
}
```

</details>

The policy here is the flag's, raised to `metadata` when that is `none`, and the raised name is the one in messages. Each address gets an equal share of the time left, 10 seconds at most, so one dead address of three does not use up the deadline.

<details>
<summary>Which addresses are refused (pkg/util/dialpolicy/dialpolicy.go)</summary>

```go
// MetadataRange names the Metadata range an address is in, including the IPv4-mapped and zoned forms,
// or returns "" when it is in none.
func MetadataRange(a netip.Addr) string {
	a = a.Unmap().WithZone("")
	switch {
	case a.IsLoopback():
		return "loopback"
	case a.IsLinkLocalUnicast():
		return "link-local"
	case a.IsUnspecified():
		return "unspecified"
	case a.IsMulticast():
		return "multicast"
	}
	for _, p := range metadataPrefixes {
		if p.Contains(a) {
			return "cloud metadata or this network " + p.String()
		}
	}
	return ""
}

// Refuses names the range of p that holds the address, or returns "" when p allows it.
func Refuses(p Policy, a netip.Addr) string {
	if p == None || p == "" {
		return ""
	}
	if r := MetadataRange(a); r != "" {
		return r
	}
	if p == Private {
		u := a.Unmap().WithZone("")
		if i := slices.IndexFunc(privatePrefixes, func(pr netip.Prefix) bool { return pr.Contains(u) }); i >= 0 {
			return "private " + privatePrefixes[i].String()
		}
	}
	return ""
}
```

</details>

<details>
<summary>One connection pool per cluster (pkg/apis/cluster/v1alpha1/clustergateway_provider.go)</summary>

```go
func providerTransport(now time.Time, cluster string, tc *transport.Config, tlsConfig *tls.Config) *http.Transport {
	var b []byte
	for _, part := range [][]byte{tc.TLS.CAData, tc.TLS.CertData, tc.TLS.KeyData, []byte(tc.TLS.ServerName)} {
		b = append(binary.BigEndian.AppendUint64(b, uint64(len(part))), part...)
	}
	key := sha256.Sum256(b)

	providerTransports.Lock()
	defer providerTransports.Unlock()
	if now.Sub(providerTransports.lastSweep) >= transportSweepEvery {
		providerTransports.lastSweep = now
		for name, c := range providerTransports.m {
			if now.Sub(c.lastUsed) >= transportIdleAfter {
				c.rt.CloseIdleConnections()
				delete(providerTransports.m, name)
			}
		}
	}
	cached, ok := providerTransports.m[cluster]
	if ok && cached.key == key {
		cached.lastUsed = now
		providerTransports.m[cluster] = cached
		return cached.rt
	}
	if ok {
		cached.rt.CloseIdleConnections()
	}
	// the settings client-go's own transport cache uses
	rt := utilnet.SetTransportDefaults(&http.Transport{
		Proxy:               tc.Proxy,
		TLSHandshakeTimeout: 10 * time.Second,
		TLSClientConfig:     tlsConfig,
		MaxIdleConnsPerHost: 25,
		DialContext:         tc.DialHolder.Dial,
	})
	providerTransports.m[cluster] = cachedTransport{key: key, rt: rt, lastUsed: now}
	return rt
}
```

</details>

A pool unused for 30 minutes is closed. As with credentials, the sweep is made on a request, once a minute at most.

<details>
<summary>Telling a rejected certificate on an upgrade (pkg/apis/cluster/v1alpha1/clustergateway_provider.go)</summary>

```go
// recordingTLS returns tlsConfig with the spoke's certificate verified by VerifyConnection, as crypto/tls verifies
// it, so that a failure is also stored in failed: the upgrade path wraps its dial error as text, which loses the type.
// A config without a name to check, or one that does not verify, is returned unchanged to crypto/tls.
func recordingTLS(tlsConfig *tls.Config, host string, failed *error) *tls.Config {
	if tlsConfig == nil || tlsConfig.InsecureSkipVerify || (tlsConfig.ServerName == "" && host == "") {
		return tlsConfig
	}
	c := tlsConfig.Clone()
	if c.ServerName == "" {
		c.ServerName = host
	}
	roots, name := c.RootCAs, c.ServerName
	// The built-in verification is replaced, not dropped: VerifyConnection below runs the same checks.
	c.InsecureSkipVerify = true
	c.VerifyConnection = func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return errors.New("tls: the spoke sent no certificate")
		}
		opts := x509.VerifyOptions{Roots: roots, DNSName: name, Intermediates: x509.NewCertPool()}
		for _, ic := range cs.PeerCertificates[1:] {
			opts.Intermediates.AddCert(ic)
		}
		if _, err := cs.PeerCertificates[0].Verify(opts); err != nil {
			*failed = &tls.CertificateVerificationError{UnverifiedCertificates: cs.PeerCertificates, Err: err}
			return *failed
		}
		return nil
	}
	return c
}
```

</details>

### Talking to a provider

One gRPC connection per provider, TLS 1.2 or later, verified against the registration's CA, never through a proxy.

| Event | Then |
| --- | --- |
| New endpoint or CA in the registration | A new connection. The old one is closed 10 seconds later, for the calls still on it |
| Two callers hold different versions of the registration | The later lookup wins (`seq`), or they would close each other's connection in turn |
| `Unavailable` on a connection that is up | Dial again through the Service, once in 5 seconds: another pod may do better |
| `Unauthenticated` | Forget the gateway's token, and ask for another next time |
| Provider down | gRPC reconnects with a backoff capped at 5 seconds, in place of its usual 2 minutes |

<details>
<summary>The gateway's own token (pkg/credentialprovider/token.go)</summary>

```go
func (t *tokenSource) token(ctx context.Context, provider string) (string, error) {
	if tok, ok := t.cached(provider); ok {
		return tok, nil
	}
	v, err := shared(ctx, &t.group, provider, func(ctx context.Context) (any, error) {
		// A round that ended between the check above and this one may have stored a token.
		if tok, ok := t.cached(provider); ok {
			return tok, nil
		}
		return t.request(ctx, provider)
	})
	if err != nil {
		return "", err
	}
	return v.(string), nil
}

func (t *tokenSource) request(ctx context.Context, provider string) (string, error) {
	namespace, name, err := t.identity()
	if err != nil {
		return "", err
	}
	issued := t.now()
	tr, err := t.client.CoreV1().ServiceAccounts(namespace).CreateToken(ctx, name, &authnv1.TokenRequest{
		Spec: authnv1.TokenRequestSpec{
			Audiences:         []string{auth.Audience(provider)},
			ExpirationSeconds: ptr.To[int64](tokenLifeSeconds),
		},
	}, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("token request for ServiceAccount %s/%s: %w", namespace, name, err)
	}
	if tr.Status.Token == "" {
		return "", fmt.Errorf("token request for ServiceAccount %s/%s: the API server returned no token", namespace, name)
	}
	// The API server may grant more than asked for; the provider may still hold the gateway to the request.
	life := min(tr.Status.ExpirationTimestamp.Sub(issued), tokenLifeSeconds*time.Second)
	if life <= 0 {
		return "", fmt.Errorf("token request for ServiceAccount %s/%s: the token expires at %s, not after it was issued",
			namespace, name, tr.Status.ExpirationTimestamp.UTC().Format(time.RFC3339))
	}
	t.mu.Lock()
	t.tokens[provider] = issuedToken{value: tr.Status.Token, refreshAt: issued.Add(life * 8 / 10)}
	t.mu.Unlock()
	return tr.Status.Token, nil
}
```

</details>

## In the SDK

### A call

```mermaid
flowchart LR
    A["Caller:<br/>TokenReview"] --> B["Config:<br/>schema"] --> C["Authorize:<br/>the allowlist"] --> D{"In the cache,<br/>over half its life left,<br/>not the refused one?"}
    D -->|yes| E["Return it"]
    D -->|no| F["Provider's<br/>GetCredential"]
    F -->|ok| E
    F -->|unavailable| G{"30s or<br/>more left?"}
    G -->|yes| E
    G -->|no| H["Unavailable"]
    F -->|denied| I["Forget it.<br/>PermissionDenied"]
```

`credential-providers/sdk/service.go`

```go
func (s *service) GetCredential(ctx context.Context, r *v1alpha1.CredentialRequest) (_ *v1alpha1.Credential, err error) {
	req := credentialRequestFromProto(r)
	c := &call{method: MethodGetCredential}
	defer func() { s.logCall(c, err) }()

	ctx, err = s.check(ctx, c, req.ConfigJSON,
		"request_id", truncate(req.RequestID), "cluster", truncate(req.Cluster), "triggered_by", truncate(req.TriggeredBy))
	if err != nil {
		return nil, err
	}
	key := cache.NewKey(req.Cluster, req.ConfigJSON)
	if err := s.authorize(ctx, AuthorizeRequest{
		Method: MethodGetCredential, Cluster: req.Cluster, ConfigJSON: req.ConfigJSON,
		Endpoint: req.Endpoint, RequestID: req.RequestID, TriggeredBy: req.TriggeredBy,
	}, c); err != nil {
		if status.Code(err) == codes.PermissionDenied {
			s.creds.Drop(key) // only a refusal drops; stale-serve needs the entry through an outage
		}
		return nil, err
	}
	refused := func(c Credential) bool {
		return len(r.GetRefusedSha256()) > 0 && bytes.Equal(r.GetRefusedSha256(), v1alpha1.CredentialSHA256(c.Token, c.ClientCertPEM))
	}
	cred, fromCache, err := s.creds.GetUnless(ctx, key, refused, func(mctx context.Context) (cred Credential, _ time.Time, err error) {
		defer s.recoverPanic(c, &err)
		cred, err = s.provider.GetCredential(mctx, req)
		if err == nil {
			err = Unavailable(validateCredential(cred, s.clock.Now()))
		}
		if err != nil {
			return Credential{}, time.Time{}, err
		}
		return cred, cred.Expiration, nil
	})
	c.fromCache = fromCache
	if err != nil {
		return nil, toStatus(err)
	}
	return credentialToProto(cred), nil
}

// check runs the caller and config checks. It returns the context to pass on, with the
// caller's metadata (and so its bearer token) removed, or a gRPC status error.
func (s *service) check(ctx context.Context, c *call, configJSON []byte, fields ...any) (context.Context, error) {
	if err := s.authn.Authenticate(ctx); err != nil {
		return nil, err
	}
	c.fields = fields
	if err := s.validator.Validate(configJSON); err != nil {
		c.hideError = true
		return nil, status.Error(codes.InvalidArgument, "invalid provider config: "+err.Error())
	}
	return metadata.NewIncomingContext(ctx, metadata.MD{}), nil
}
```

- **`Authorize` runs before the cache.** An allowlist that got shorter holds from the next call.
- **Only a denial drops the entry.** An error in `Authorize` that is marked `Unavailable` leaves it.
- **An invalid config from the provider's own code does not drop it either**, though the gateway drops its own. The gateway then asks again and may be given what the SDK still holds, for as long as that is fresh. **A gap in the follow-on:** if this answer came after a `401`, the next request asks without the hash, and gets the refused credential back once more. Dropping on `InvalidConfig` too would close it.
- **The caller's metadata is taken off the context** before the provider's code gets it, and with it the gateway's token.
- **A panic becomes `Unavailable`.** Shared calls run in a goroutine of their own, where a panic would end the process. Its value is not logged, since it may hold a credential.
- **One log line per call**, with fields cut to 256 characters. A caller who is not authenticated gets none of theirs logged, and a schema failure is logged without its text.

`credential-providers/sdk/cache/credcache.go`

```go
// GetUnless is Get, except that it also mints when refused reports the cached value as refused by the cluster.
// That value stays cached until a mint replaces it, and is still served while the cloud is unavailable.
func (c *Credentials[V]) GetUnless(ctx context.Context, key Key, refused func(V) bool,
	mint func(context.Context) (V, time.Time, error)) (v V, fromCache bool, err error) {
	if e, ok := c.lookup(key); ok && c.fresh(e) && !refused(e.v) {
		return e.v, true, nil
	}
	r, err := shared(ctx, &c.group, key, func(mctx context.Context) (minted[V], error) {
		// A flight that finished just before this one started may have stored a fresh entry.
		if e, ok := c.lookup(key); ok && c.fresh(e) && !refused(e.v) {
			return minted[V]{v: e.v, fromCache: true}, nil
		}
		gen := c.generation()
		mintedAt := c.clk.Now()
		v, expiry, err := mint(mctx)
		if err != nil {
			return c.failed(key, err)
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.gen != gen {
			return minted[V]{v: v}, nil
		}
		c.evictExpired()
		if expiry.IsZero() {
			delete(c.entries, key)
		} else {
			c.entries[key] = credential[V]{v: v, mintedAt: mintedAt, expiry: expiry}
		}
		return minted[V]{v: v}, nil
	})
	return r.v, r.fromCache, err
}

// failed serves the cached value while StaleGrace of its life is left if the cloud is
// unavailable, and forgets the entry if the cloud refused.
func (c *Credentials[V]) failed(key Key, err error) (minted[V], error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.classes.IsDenied(err) {
		delete(c.entries, key)
		return minted[V]{}, err
	}
	e, ok := c.entries[key]
	if ok && c.classes.IsUnavailable(err) && e.expiry.Sub(c.clk.Now()) >= StaleGrace {
		return minted[V]{v: e.v, fromCache: true}, nil
	}
	return minted[V]{}, err
}
```

Fresh is **half** the life here and 80% in the gateway. When the gateway comes back at 80%, the SDK must have a newer one to give and not the same. A `token-refresh-interval` shorter than half the life so changes nothing at the cloud: the gateway asks more often and is given the same one.

`gen` counts drops. A credential which was being made when its entry was dropped is given to those waiting and not stored.

### Descriptions

`DescribeCluster` goes through the same three checks, and then:

`credential-providers/sdk/cache/descriptions.go`

```go
// Get returns the stored answer if it is younger than maxAge, otherwise calls describe once
// per key for all concurrent callers. A failed describe keeps the previous answer stored.
func (d *Descriptions[V]) Get(ctx context.Context, key Key, maxAge time.Duration,
	describe func(context.Context) (V, error)) (v V, observedAt time.Time, fromCache bool, err error) {
	if e, ok := d.cached(key, maxAge); ok {
		return e.v, e.observedAt, true, nil
	}
	r, err := shared(ctx, &d.group, key, func(dctx context.Context) (description[V], error) {
		// A flight that finished just before this one started may have stored a fresh answer.
		if e, ok := d.cached(key, maxAge); ok {
			return e, nil
		}
		d.mu.Lock()
		gen := d.gen
		d.mu.Unlock()
		observedAt := d.clk.Now()
		v, err := describe(dctx)
		if err != nil {
			return description[V]{}, err
		}
		e := description[V]{v: v, observedAt: observedAt}
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.gen == gen {
			d.entries[key] = e
		}
		return e, nil
	})
	return r.v, r.observedAt, r.fromCache, err
}
```

An answer younger than the request's `max_age` is given again. `max_age` 0 always asks. Callers at the same moment share one call. When the call fails the error is returned, and the old answer is **not** used in its place, since the gateway has its own. A provider that is no `Describer` answers `Unimplemented`. A denial here, by `Authorize` or by the cloud, drops nothing that is held: the next call for a credential finds it out.

### Running

`sdk.Run` starts, and ends together:

| Part | On | Does |
| --- | --- | --- |
| gRPC server | every pod | Serves |
| Health server | every pod | `SERVING` while the gRPC server accepts, a certificate is loaded and the last check passed |
| Certificate watch | every pod | Loads the certificate from the Secret and reloads it, no restart |
| Certificate bootstrap | every pod | Fills an empty Secret once, so the first pod need not wait to lead |
| Health check | every pod | `Check`, at once and then on the interval |
| Certificate upkeep | leader | Renews |
| Registration | leader | Writes it, and again when the CA changes |

On `SIGTERM`: report `NOT_SERVING`, go on serving for 5 seconds, tell clients to go elsewhere, stop. The leader gives its Lease up, so the next one has it in about 2 seconds and not 15.

**Every pod serves.** The first design let only the leader serve, which made each change of leader an outage.

<details>
<summary>Health checks (credential-providers/sdk/run.go)</summary>

```go
// runHealthChecks runs the provider's health check at once and then every HealthCheckInterval,
// on every pod, until ctx ends. A check gets at most one interval; one that takes longer counts
// as failed, and its late result is dropped.
func runHealthChecks(ctx context.Context, p Provider, o Options, st *servingState) {
	hc, isChecker := p.(HealthChecker)
	check := func() bool {
		if !isChecker {
			return true
		}
		cctx, cancel := context.WithTimeout(ctx, o.HealthCheckInterval)
		defer cancel()
		result := make(chan error, 1)
		go func() {
			// A panicking Check counts as a failed check instead of crashing the process.
			// The panic value is not logged: it may hold a credential.
			defer func() {
				if r := recover(); r != nil {
					result <- errors.New("provider health check panicked")
				}
			}()
			result <- hc.Check(cctx)
		}()
		select {
		case err := <-result:
			if err != nil {
				o.Logger.Warn("provider health check failed", "error", err)
			}
			return err == nil
		case <-cctx.Done():
			if ctx.Err() == nil {
				o.Logger.Warn("health check timed out", "timeout", o.HealthCheckInterval)
			}
			return false
		}
	}
	t := o.Clock.NewTicker(o.HealthCheckInterval)
	defer t.Stop()
	for {
		passed := check()
		if ctx.Err() != nil {
			return
		}
		st.update(func() { st.checked = passed })
		select {
		case <-ctx.Done():
			return
		case <-t.C():
		}
	}
}

func (s *servingState) update(f func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f()
	serving := s.listening && s.checked && s.certs.Ready()
	if s.reported && serving == s.serving {
		return
	}
	s.reported, s.serving = true, serving
	st := healthpb.HealthCheckResponse_NOT_SERVING
	if serving {
		st = healthpb.HealthCheckResponse_SERVING
	}
	s.health.SetServingStatus("", st)
	s.health.SetServingStatus(v1alpha1.CredentialProvider_ServiceDesc.ServiceName, st)
	s.logger.Info("serving status changed", "serving", serving, "listening", s.listening, "health_check_passed", s.checked, "certificate_loaded", s.certs.Ready())
}
```

</details>

### A provider's serving certificate

One Secret, `credential-provider-<name>-serving-cert`:

| Key | Holds |
| --- | --- |
| `tls.crt`, `tls.key` | The serving certificate, 1 year |
| `ca.crt` | Every CA a client should trust now. This is what the registration publishes |
| `ca-signing.crt`, `ca-signing.key` | The CA that signs, 10 years |
| `ca-next.crt`, `ca-next.key` | Its successor: trusted, not signing yet |
| `ca-previous.crt` | The one before, trusted a little longer |
| Annotations `credential-provider.oam.dev/ca-next-since`, `/ca-previous-until` | Where a change of CA has got to |

```mermaid
stateDiagram-v2
    direction LR
    One: One CA, signing
    Two: New CA trusted,<br/>old one signs
    Three: New CA signs,<br/>old one trusted
    [*] --> One
    One --> Two: two thirds of its life gone
    Two --> Three: 10 minutes
    Three --> One: 10 minutes
```

A client that has the bundle so trusts anything a pod may still be serving. The state is all in the Secret, so a new leader carries on where the last one was.

<details>
<summary>Plan: what the Secret should hold now (credential-providers/sdk/servingcert/managed.go)</summary>

```go
// Plan returns the Secret contents that keep a valid serving certificate for hosts, and the
// time of the next step. changed is false when data and annotations already are the plan.
//
// The steps of a CA change, each a stage (Lifetimes.Stage) apart:
//  1. the CA is due: a new CA goes to KeyNextCert and into the bundle, and nothing else changes;
//  2. the new CA signs a new serving certificate, and the old CA moves to KeyPreviousCert;
//  3. the old CA leaves the bundle.
//
// So a client that trusts the bundle trusts every certificate a pod may still serve. A serving
// certificate renewal alone keeps its CA and changes no trust.
func Plan(data map[string][]byte, annotations map[string]string, hosts []string, lt Lifetimes, now time.Time) (
	newData map[string][]byte, newAnnotations map[string]string, changed bool, next time.Time, err error) {
	lt = lt.withDefaults()
	stage := lt.Stage()
	d, a := maps.Clone(data), maps.Clone(annotations)
	if d == nil {
		d = map[string][]byte{}
	}
	if a == nil {
		a = map[string]string{}
	}
	var deadlines []time.Time

	signing, signingKey, err := parseCA(d[KeySigningCert], d[KeySigningKey])
	if err != nil || !now.Before(signing.NotAfter) {
		// No usable signing CA: start over. CAs of the old bundle that are still valid stay
		// trusted for a stage, because a pod may still serve a certificate from one of them.
		old := validCerts(d[KeyCA], now)
		ca, err := newCA(lt.CA, now)
		if err != nil {
			return nil, nil, false, time.Time{}, err
		}
		for _, k := range []string{KeyNextCert, KeyNextKey, KeyPreviousCert} {
			delete(d, k)
		}
		delete(a, AnnotationNext)
		delete(a, AnnotationPrevious)
		d[KeySigningCert], d[KeySigningKey] = ca.certPEM, ca.keyPEM
		delete(d, KeyCert) // a certificate from the old CA cannot stay
		if len(old) > 0 {
			d[KeyPreviousCert] = old
			a[AnnotationPrevious] = now.Add(stage).Format(time.RFC3339Nano)
		}
		signing, signingKey = ca.cert, ca.key
	}

	// Step 2: promote the next CA once it has been trusted for a stage.
	if _, _, err := parseCA(d[KeyNextCert], d[KeyNextKey]); err == nil {
		since, perr := time.Parse(time.RFC3339, a[AnnotationNext])
		if perr != nil || !now.Before(since.Add(stage)) {
			d[KeyPreviousCert] = d[KeySigningCert]
			a[AnnotationPrevious] = now.Add(stage).Format(time.RFC3339Nano)
			d[KeySigningCert], d[KeySigningKey] = d[KeyNextCert], d[KeyNextKey]
			delete(d, KeyNextCert)
			delete(d, KeyNextKey)
			delete(a, AnnotationNext)
			delete(d, KeyCert)
			signing, signingKey, _ = parseCA(d[KeySigningCert], d[KeySigningKey])
		} else {
			deadlines = append(deadlines, since.Add(stage))
		}
	} else {
		delete(d, KeyNextCert)
		delete(d, KeyNextKey)
		delete(a, AnnotationNext)
		// Step 1: a CA past two thirds of its life gets a successor.
		if due := renewAt(signing); !now.Before(due) {
			ca, err := newCA(lt.CA, now)
			if err != nil {
				return nil, nil, false, time.Time{}, err
			}
			d[KeyNextCert], d[KeyNextKey] = ca.certPEM, ca.keyPEM
			a[AnnotationNext] = now.Format(time.RFC3339Nano)
			deadlines = append(deadlines, now.Add(stage))
		} else {
			deadlines = append(deadlines, due)
		}
	}

	// Step 3: drop the previous CA after its stage.
	if until, perr := time.Parse(time.RFC3339, a[AnnotationPrevious]); perr == nil && now.Before(until) && len(validCerts(d[KeyPreviousCert], now)) > 0 {
		deadlines = append(deadlines, until)
	} else {
		delete(d, KeyPreviousCert)
		delete(a, AnnotationPrevious)
	}

	// The serving certificate: renewed by the signing CA once two thirds of its life passed,
	// or when it is missing, broken, from another CA or without a host.
	leaf, lerr := parseLeaf(d[KeyCert], d[KeyKey], signing, hosts, now)
	if lerr != nil || !now.Before(renewAt(leaf)) {
		certPEM, keyPEM, err := issue(signing, signingKey, hosts, min(lt.Cert, signing.NotAfter.Sub(now)), now)
		if err != nil {
			return nil, nil, false, time.Time{}, err
		}
		d[KeyCert], d[KeyKey] = certPEM, keyPEM
		if leaf, lerr = parseLeaf(certPEM, keyPEM, signing, hosts, now); lerr != nil {
			return nil, nil, false, time.Time{}, fmt.Errorf("the serving certificate just issued does not verify: %w", lerr)
		}
	}
	deadlines = append(deadlines, renewAt(leaf))

	d[KeyCA] = bundle(d[KeySigningCert], d[KeyNextCert], d[KeyPreviousCert])
	if len(a) == 0 && annotations == nil {
		a = nil
	}
	changed = !maps.EqualFunc(d, data, bytes.Equal) || !maps.Equal(a, annotations)
	return d, a, changed, slices.MinFunc(deadlines, func(x, y time.Time) int { return x.Compare(y) }), nil
}
```

</details>

## The gateway's own serving certificate

Providers trust the gateway through the API server, so that hop has to be verified too. In cluster-gateway's own chart, before #224, the `APIService` had `insecureSkipTLSVerify: true`, and the gateway a new self-signed certificate at each start. (KubeVela's chart has had vela-core or cert-manager do this, and [goes on doing so](04-contract-reference.md#in-a-kubevela-install).)

With `--cluster-gateway-tls-secret` the gateway keeps its own. The Secret has `ca`, `ca.key`, `tls.crt`, `tls.key` and, for 24 hours after a change of CA, `ca.previous` with the annotation `servingcert.oam.dev/previous-ca-until`. The CA lasts 10 years, the certificate 1, and it is renewed 30 days before its end. The CA is replaced when a renewal finds it with less than 30 days left, damaged, or without its key. Until the `APIService` trusts the new CA, a pod goes on serving the certificate it has, if that is still good.

```mermaid
sequenceDiagram
    autonumber
    participant G as Gateway pod
    participant S as Secret
    participant A as APIService
    G->>S: Certificate good for 30 more days?
    alt No
        G->>S: Issue one, update.<br/>On a conflict, read the winner's
    end
    G->>A: Points at my Service, and<br/>not cert-manager's to manage?
    alt Still insecureSkipTLSVerify
        G->>G: Has my own Deployment<br/>finished rolling out?
        Note over G,A: If not, wait: old pods still<br/>serve what this CA did not sign
        G->>A: caBundle and verification,<br/>in one update
    else Verified already
        G->>A: Repair caBundle if it differs
    end
    G->>G: Serve a certificate of a new CA<br/>only once caBundle has that CA
    Note over G: The same again every minute
```

| At start | Then |
| --- | --- |
| No certificate to be had | 5 tries over about 30 seconds, then exit. It cannot serve |
| `caBundle` cannot be written | Log it and serve. The loop repairs it |

**The switch waits for the rollout** (`--cluster-gateway-deployment`). Helm changes the `APIService` before the new pods are up. If verification were on from then, every request that reached an old pod would fail, and the whole of `cluster.core.oam.dev` with it. A Deployment counts as rolled out when its generation has been seen and `updated`, `replicas` and `available` all equal what is wanted.

<details>
<summary>Renewing (pkg/util/servingcert/servingcert.go)</summary>

```go
// ensureSecret is EnsureSecret. When it replaces a CA, it keeps trusting the valid CAs in
// trusted (what clients trust now) as well as the Secret's old CA.
func ensureSecret(ctx context.Context, c client.Client, namespace, name string, svc Service, trusted []byte) (*Result, error) {
	var result *Result
	isRace := func(err error) bool { return apierrors.IsConflict(err) || apierrors.IsAlreadyExists(err) }
	err := retry.OnError(retry.DefaultRetry, isRace, func() error {
		now := time.Now()
		secret := &corev1.Secret{}
		err := c.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, secret)
		if err != nil && !apierrors.IsNotFound(err) {
			return errors.Wrapf(err, "failed to get secret %s/%s", namespace, name)
		}
		found := err == nil
		if found {
			// Cert must be valid now and still valid at renewal deadline.
			reason := Check(secret.Data, svc.RequiredHosts(), now)
			if reason == nil {
				reason = Check(secret.Data, svc.RequiredHosts(), now.Add(RenewBefore))
			}
			if reason == nil {
				result = resultFor(secret, now)
				return nil
			}
			klog.InfoS("Renewing serving cert", "secret", klog.KObj(secret), "reason", reason.Error())
		} else {
			secret = &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
		}

		if err = renew(secret, svc.Hosts(), trusted, now); err != nil {
			return err
		}
		if found {
			err = c.Update(ctx, secret)
		} else {
			err = c.Create(ctx, secret)
			if apierrors.IsForbidden(err) {
				return errors.Wrapf(err, "secret %s/%s does not exist and cluster-gateway may not create it: "+
					"create it empty (the cluster-gateway chart does when tls.autoGenerateCert is true), "+
					"or turn this mode off by leaving --cluster-gateway-tls-secret unset", namespace, name)
			}
		}
		if err != nil {
			return err
		}
		klog.InfoS("Wrote serving cert secret", "secret", klog.KObj(secret), "created", !found)
		result = resultFor(secret, now)
		return nil
	})
	if err != nil {
		return nil, errors.Wrapf(err, "failed to ensure serving cert secret %s/%s", namespace, name)
	}
	return result, nil
}

// renew puts a new serving cert into the Secret. If the CA in the Secret is
// usable, that CA signs the cert. If not, a new CA replaces it and signs the cert,
// and the still valid CAs of the old CA and of trusted stay trusted for CAOverlap.
func renew(secret *corev1.Secret, hosts []string, trusted []byte, now time.Time) error {
	if secret.Data == nil {
		secret.Data = map[string][]byte{}
	}
	oldCA := validUnion(now, secret.Data[CAKey], trusted)
	data := secret.Data
	if caUsable(data, now) != nil {
		ca, err := generateCA(hosts[0], now.Add(-time.Hour), now.Add(Validity))
		if err != nil {
			return err
		}
		data = ca
		if len(oldCA) > 0 {
			// Keep trusting the old CA while servers switch to the new cert.
			secret.Data[PreviousCAKey] = oldCA
			setAnnotation(secret, PreviousCAUntilAnnotation, now.Add(CAOverlap).Format(time.RFC3339))
		} else {
			delete(secret.Data, PreviousCAKey)
			delete(secret.Annotations, PreviousCAUntilAnnotation)
		}
	}
	issued, err := issue(data, hosts, now.Add(-time.Hour), now.Add(ServingValidity))
	if err != nil {
		return err
	}
	for k, v := range issued {
		secret.Data[k] = v
	}
	return nil
}

// caUsable returns nil if data holds a CA cert and its matching key, and the
// CA is valid from now until RenewBefore after now.
func caUsable(data map[string][]byte, now time.Time) error {
	caCert, _, err := parseCA(data)
	if err != nil {
		return err
	}
	if now.Before(caCert.NotBefore) {
		return fmt.Errorf("CA is not valid before %s", caCert.NotBefore.Format(time.RFC3339))
	}
	if now.Add(RenewBefore).After(caCert.NotAfter) {
		return fmt.Errorf("CA expires at %s", caCert.NotAfter.Format(time.RFC3339))
	}
	return nil
}
```

</details>

<details>
<summary>The rollout gate (pkg/util/servingcert/rollout.go)</summary>

```go
// rolloutComplete reports whether the Deployment has finished its rollout: the controller observed the current
// generation, and every replica it wants is updated and available, with no pod of an older ReplicaSet left.
// A Deployment scaled to zero is complete: no pod serves anything. A read error is not complete.
// misconfigured is set when the read fails in a way that does not fix itself: the Deployment does not exist
// (a wrong --cluster-gateway-deployment) or the gateway may not get it (missing RBAC). Other read errors,
// such as a timeout, are treated like a rollout in progress.
func rolloutComplete(ctx context.Context, c client.Client, nn types.NamespacedName) (done bool, reason string, misconfigured error) {
	d := &appsv1.Deployment{}
	if err := c.Get(ctx, nn, d); err != nil {
		switch {
		case apierrors.IsNotFound(err):
			return false, fmt.Sprintf("Deployment %s does not exist: check --cluster-gateway-deployment", nn), err
		case apierrors.IsForbidden(err):
			return false, fmt.Sprintf("the gateway may not get Deployment %s: grant get on it to the gateway ServiceAccount", nn), err
		}
		return false, fmt.Sprintf("cannot read Deployment %s: %v", nn, err), nil
	}
	want := int32(1)
	if d.Spec.Replicas != nil {
		want = *d.Spec.Replicas
	}
	s := d.Status
	switch {
	case s.ObservedGeneration < d.Generation:
		return false, fmt.Sprintf("Deployment %s: generation %d not observed yet (observed %d)", nn, d.Generation, s.ObservedGeneration), nil
	case s.UpdatedReplicas != want:
		return false, fmt.Sprintf("Deployment %s: %d of %d replicas updated", nn, s.UpdatedReplicas, want), nil
	case s.Replicas != want:
		return false, fmt.Sprintf("Deployment %s: %d replicas, %d wanted (pods of the previous release remain)", nn, s.Replicas, want), nil
	case s.AvailableReplicas != want:
		return false, fmt.Sprintf("Deployment %s: %d of %d replicas available", nn, s.AvailableReplicas, want), nil
	}
	return true, "", nil
}
```

</details>

<details>
<summary>Setting the caBundle (pkg/util/servingcert/gateway_tls.go)</summary>

```go
// ensureAPIServiceCABundle sets the caBundle of the target APIService. Each attempt
// re-reads the APIService to ensure it still points to svc and is not externally managed.
func ensureAPIServiceCABundle(ctx context.Context, c client.Client, apiServiceName string, ca []byte, svc Service) error {
	err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		apiService := &apiregistrationv1.APIService{}
		if err := c.Get(ctx, types.NamespacedName{Name: apiServiceName}, apiService); err != nil {
			return err
		}
		if !pointsAt(apiService, svc) {
			return nil
		}
		if hasCertManagerAnnotation(apiService) {
			return nil
		}
		if bytes.Equal(apiService.Spec.CABundle, ca) && !apiService.Spec.InsecureSkipTLSVerify {
			return nil
		}
		// Still in insecure TLS mode, so an upgrade from a release that served a throwaway self-signed
		// certificate: switch only when no such pod is left behind the Service. The caBundle and the switch
		// go in one update, so the API server never verifies without the CA the new pods chain to.
		if apiService.Spec.InsecureSkipTLSVerify && !readyToVerify(ctx, c, apiServiceName) {
			return nil
		}
		apiService.Spec.CABundle = ca
		apiService.Spec.InsecureSkipTLSVerify = false
		if err := c.Update(ctx, apiService); err != nil {
			return err
		}
		klog.InfoS("Set the caBundle of the APIService", "apiService", apiServiceName)
		return nil
	})
	return errors2.Wrapf(err, "failed to set caBundle of APIService %s", apiServiceName)
}

// trustedByAPIService reports whether a cert signed by ca can be served: the APIService
// is missing, insecure, not the gateway's to manage (another Service or cert-manager), or
// its caBundle holds ca. A read error, also Forbidden, means no.
func trustedByAPIService(ctx context.Context, c client.Client, apiServiceName string, ca []byte, svc Service) bool {
	apiService := &apiregistrationv1.APIService{}
	if err := c.Get(ctx, types.NamespacedName{Name: apiServiceName}, apiService); err != nil {
		return apierrors.IsNotFound(err)
	}
	return apiService.Spec.InsecureSkipTLSVerify || !pointsAt(apiService, svc) || hasCertManagerAnnotation(apiService) ||
		Covers(apiService.Spec.CABundle, ca)
}
```

</details>

> **Open on #224.** `helm rollback` to a release without this breaks the API: the old chart does not mention `caBundle`, the API server keeps it, and refuses `insecureSkipTLSVerify` beside it. Whoever rolls back has to clear `caBundle` by hand. A render without `lookup`, such as Argo CD's, cannot see the live object and turns verification on at once.

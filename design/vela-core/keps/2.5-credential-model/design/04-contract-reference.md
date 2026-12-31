# The Contract in Full

**Parent:** [KEP-2.5: Cluster Credentials & Signed Dispatch](../README.md). [Credential Providers](01-credential-providers.md) says what this is and why; this page is every name, field, default and message.

Code on this page is quoted from cluster-gateway at `913322f`, the head of [#224](https://github.com/oam-dev/cluster-gateway/pull/224), with the follow-on that replaces a refused credential on top of it (`4f44c60`). What belongs to the follow-on is marked.

| Section | For |
| --- | --- |
| [The wire](#the-wire) | gRPC messages between gateway and provider |
| [A cluster's Secret](#a-clusters-secret) | What is written when a cluster is joined |
| [A provider's registration](#a-providers-registration) | How the gateway finds a provider |
| [The ClusterGateway API](#the-clustergateway-api) | What a client of the hub sees |
| [Settings of the gateway](#settings-of-the-gateway) | Feature gate, flags, chart values, RBAC |
| [Settings of a provider](#settings-of-a-provider) | SDK options and flags, RBAC |
| [Errors and messages](#errors-and-messages) | Exact text |

## The wire

One gRPC service, `credentialprovider.cluster.core.oam.dev.v1alpha1.CredentialProvider`, over TLS.

`credential-providers/proto/credentialprovider/v1alpha1/credentialprovider.proto`

```protobuf
syntax = "proto3";
package credentialprovider.cluster.core.oam.dev.v1alpha1;
option go_package = "github.com/oam-dev/cluster-gateway/credential-providers/api/v1alpha1;v1alpha1";

import "google/protobuf/duration.proto";
import "google/protobuf/timestamp.proto";

service CredentialProvider {
  // Required.
  rpc GetCredential(CredentialRequest) returns (Credential);
  // Optional (capability describe). UNIMPLEMENTED when absent.
  // One call gives what the proxy needs and the cloud's view of the cluster.
  rpc DescribeCluster(DescribeClusterRequest) returns (ClusterDescription);
}

message CredentialRequest {
  string cluster      = 1;  // SpokeCluster name
  bytes  config_json  = 2;  // provider-config, canonical JSON
  string endpoint     = 3;  // the endpoint cluster-gateway will use
  string request_id   = 4;  // logged by both sides
  string triggered_by = 5;  // audit only, never used to authorize
  // Set after the cluster answered 401: the SHA-256 of the token, or of cert_pem, it refused.
  // The provider does not answer from a cache with that credential.
  bytes  refused_sha256 = 6;
}

message Credential {
  oneof value {
    string            token              = 1;
    ClientCertificate client_certificate = 2;
  }
  google.protobuf.Timestamp expiration = 3;
}

message ClientCertificate {
  bytes cert_pem = 1;
  bytes key_pem  = 2;
}

message DescribeClusterRequest {
  string cluster     = 1;
  bytes  config_json = 2;
  string request_id  = 3;
  google.protobuf.Duration max_age = 4;  // a cached answer younger than this is fine. 0 = ask the cloud
}

message ClusterDescription {
  // What the proxy needs.
  string endpoint = 1;
  bytes  ca_pem   = 2;
  // The cloud's view of the control plane.
  Phase  phase              = 3;
  string version            = 4;  // control plane version from the cloud API
  repeated Issue issues     = 5;
  bytes  details_json       = 6;  // provider-specific, follows the provider's schema
  google.protobuf.Timestamp observed_at = 7;
}

enum Phase {
  PHASE_UNKNOWN     = 0;
  PHASE_READY       = 1;
  PHASE_UPDATING    = 2;
  PHASE_DEGRADED    = 3;
  PHASE_UNAVAILABLE = 4;
}

message Issue {
  string code     = 1;
  string message  = 2;
  string severity = 3;  // Error or Warning
}
```

| Rule | Why |
| --- | --- |
| The bearer token goes in the metadata key `authorization`, as `Bearer <token>`, once | More than one is refused: `expected exactly one authorization header` |
| `config_json` is canonical JSON: keys sorted, no white space, numbers as written | It is hashed into both sides' cache keys, so two spellings of one config must not be two clusters |
| `max_age` 0 means ask the cloud now | The gateway sends 0 only after a certificate was rejected |
| `triggered_by` is for the audit log | The user who made the request which needed the credential. Others then use the same one, so nothing may be decided by it |
| `refused_sha256` (follow-on) is the SHA-256 of the token, or of the certificate's PEM when there is no token | The provider compares, and nothing secret is sent back |

`credential-providers/api/v1alpha1/sha256.go`

```go
// CredentialSHA256 is what CredentialRequest.refused_sha256 holds for a credential: the hash of its token, or of
// its certificate when it has no token.
func CredentialSHA256(token string, certPEM []byte) []byte {
	b := certPEM
	if token != "" {
		b = []byte(token)
	}
	h := sha256.Sum256(b)
	return h[:]
}
```

## A cluster's Secret

In the gateway's secret namespace (`--secret-namespace`, `vela-system` in KubeVela). Its name is the cluster's name.

| Where | Key | Value |
| --- | --- | --- |
| Label | `cluster.core.oam.dev/cluster-credential-type` | `Provider`. Required |
| Label | `cluster.core.oam.dev/cluster-endpoint-type` | `Const`. `ClusterProxy` is refused |
| Data | `provider` | The provider's name, a DNS-1123 label. One trailing newline is dropped |
| Data | `provider-config` | JSON, checked against the provider's schema. One trailing newline is dropped |
| Annotation | `cluster.core.oam.dev/token-refresh-interval` | Go duration. Overrides the hub's `--token-refresh-interval` |
| Annotation | `cluster.core.oam.dev/describe-interval` | Go duration. Overrides `--describe-interval` |
| Annotation | `cluster.core.oam.dev/ca-retention` | Go duration. Overrides `--ca-retention`. `0` is a value of its own: drop at once |

`endpoint`, `ca.crt`, `ca`, `token`, `tls.crt` and `tls.key`, which stored credentials use, are not read on such a Secret. A stored credential with no CA means TLS is not verified. With a provider, no CA is an error.

An annotation that is not a duration is ignored and logged once per cluster and value. For the two intervals `0` means the hub's default, as if it were not there, and anything between that and a minute counts as a minute, also logged once. One that is negative is ignored. A bad annotation never makes a cluster unreachable.

`pkg/apis/cluster/v1alpha1/clustergateway_types_secret.go`

```go
// convertProvider builds a ClusterGateway for a Provider cluster. The endpoint, CA and credential come from the
// credential provider, never from the Secret or a ManagedCluster, and the endpoint is never insecure. With
// withCredential false no provider is called: the endpoint, the CA bundle and the cloud status are shown only
// when the resolver already holds them.
func convertProvider(ctx context.Context, secret *v1.Secret, withCredential bool) (*ClusterGateway, error) {
	req := providerRequest(secret)
	// The name becomes part of a label selector and of the registration Secret's name.
	validName := len(validation.IsDNS1123Label(req.Provider)) == 0
	resolver := getProviderResolver()
	endpoint := &ClusterEndpointConst{}
	credential := &ClusterAccessCredential{Type: CredentialTypeProvider}
	var cloud *ClusterGatewayCloudStatus
	switch {
	case !withCredential:
		if resolver != nil && validName {
			d := resolver.Describe(req)
			endpoint.Address, endpoint.CABundle, cloud = d.Endpoint, d.CA, d.Cloud
		}
	case req.Provider == "":
		return nil, providerStatus("ConfigInvalid", "", "cluster "+secret.Name+": missing secret data key: provider", 0)
	case !validName:
		return nil, providerStatus("ConfigInvalid", "", fmt.Sprintf("cluster %s: the provider name %q is not a DNS-1123 label", secret.Name, truncateName(req.Provider)), 0)
	case ClusterEndpointType(secret.Labels[common.LabelKeyClusterEndpointType]) == ClusterEndpointTypeClusterProxy:
		return nil, providerStatus("ConfigInvalid", req.Provider, "cluster "+secret.Name+": the endpoint type ClusterProxy is not supported with the credential type Provider", 0)
	case resolver == nil:
		return nil, providerStatus("ProviderUnavailable", req.Provider, "the credential resolver is not initialized", 5)
	default:
		if u, ok := request.UserFrom(ctx); ok {
			req.TriggeredBy = u.GetName()
		}
		access, err := resolver.Resolve(ctx, req)
		if err != nil {
			return nil, providerError{err}
		}
		endpoint.Address, endpoint.CABundle = access.Endpoint, access.CA
		credential.ServiceAccountToken = access.Token
		if len(access.ClientCertificate) > 0 {
			credential.X509 = &X509{Certificate: access.ClientCertificate, PrivateKey: access.ClientKey}
		}
	}
	c := &ClusterGateway{
		ObjectMeta: metav1.ObjectMeta{Name: secret.Name, CreationTimestamp: secret.CreationTimestamp},
		Spec: ClusterGatewaySpec{Access: ClusterAccess{
			Endpoint:   &ClusterEndpoint{Type: ClusterEndpointTypeConst, Const: endpoint},
			Credential: credential,
		}},
		Status: ClusterGatewayStatus{Cloud: cloud},
	}
	if validName {
		c.Spec.Provider = req.Provider
	}
	return withStatus(c, secret)
}

// providerRequest names a Provider cluster to the resolver, with the settings its Secret's annotations hold.
func providerRequest(secret *v1.Secret) ProviderRequest {
	req := ProviderRequest{
		Cluster:  secret.Name,
		Provider: strings.TrimSuffix(string(secret.Data["provider"]), "\n"),
		Config:   bytes.TrimSuffix(secret.Data["provider-config"], []byte("\n")),
	}
	req.Settings.TokenRefreshInterval, _ = annotationDuration(secret, AnnotationTokenRefreshInterval)
	req.Settings.DescribeInterval, _ = annotationDuration(secret, AnnotationDescribeInterval)
	if d, ok := annotationDuration(secret, AnnotationCARetention); ok {
		req.Settings.CARetention = &d
	}
	return req
}
```

The order matters: with `withCredential` false, which is every `get` and `list`, **no provider is called**. Listing a hundred clusters must not make a hundred credentials.

## A provider's registration

A Secret in the gateway's secret namespace, written by the provider's leader.

| Field | Value |
| --- | --- |
| Name | `cluster-credential-provider-<name>` |
| Label | `cluster.core.oam.dev/cluster-credential-provider: <name>`. The gateway looks it up by this and not by its name |
| Type | `Opaque` |
| Owner | The provider's `Deployment`, so uninstalling the provider removes it |
| `endpoint` | `host:port`, by default `credential-provider-<name>.<namespace>.svc:8443`. The host is also the TLS server name |
| `ca.crt` | PEM bundle to trust for it |
| `protocolVersions` | Comma-separated. Must hold `v1alpha1` |
| `capabilities` | Comma-separated: `credential`, and `describe` if the provider describes clusters |
| `schema.json` | OpenAPI v3 schema of `provider-config` |
| Others | A provider may add keys (`aws` adds `identities`), but not replace these five |

- **Exactly one per name.** None is `ProviderNotRegistered`. Two are as well, `conflicting registration Secrets: a, b`, since picking one would let a second registration take a cluster over.
- **The leader removes the label `cluster-credential-type`** from the registration if someone added it, so a registration is never listed as a cluster.
- **Parsed once per name, UID and resourceVersion**, and a bad one is remembered too, so a malformed Secret is not compiled again on every request.
- **`kubeconfig` is reserved** and cannot be a provider's name.

### The schema

`schema.json` is a structural schema, with the rules of a CRD's: types, `pattern`, `enum`, `required`, and CEL in `x-kubernetes-validations`. `additionalProperties: false` is what refuses a field nobody reads. The SDK refuses a schema with a keyword it does not know, and a CEL rule with `oldSelf`, since both would look enforced and not be.

A provider that does not describe clusters takes `endpoint` (https URL) and `caData` (base64 PEM) as fields of its config, under those names: the gateway reads them itself.

Duplicate keys are refused before anything else. JSON parsers disagree about which of two wins, and an allowlist that checks one while the cloud call uses the other is no allowlist.

<details>
<summary>Canonical JSON (credential-providers/sdk/schema/canonical.go)</summary>

```go
// Canonicalize re-encodes JSON with sorted object keys and no insignificant
// whitespace. Numbers keep their original text. A duplicate object key is an error, so a
// repeated field cannot silently override an earlier one.
func Canonicalize(jsonBytes []byte) ([]byte, error) {
	// Decode strictly first: the walk below runs only on valid JSON.
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.UseNumber()
	var v interface{}
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after JSON value")
	}
	if err := rejectDuplicateKeys(json.NewDecoder(bytes.NewReader(jsonBytes))); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

// rejectDuplicateKeys walks the first JSON value in dec and fails on a key repeated within one
// object. Canonicalize calls it only on JSON that already decoded; a token error is still
// returned, because the decoder does not consume input on it and More would keep the walk going.
func rejectDuplicateKeys(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return err
			}
			key, _ := keyTok.(string)
			if seen[key] {
				return fmt.Errorf("duplicate key %q", key)
			}
			seen[key] = true
			if err := rejectDuplicateKeys(dec); err != nil {
				return err
			}
		}
		_, _ = dec.Token()
	case json.Delim('['):
		for dec.More() {
			if err := rejectDuplicateKeys(dec); err != nil {
				return err
			}
		}
		_, _ = dec.Token()
	}
	return nil
}
```

</details>

## The ClusterGateway API

No new kind. `ClusterGateway` (`cluster.core.oam.dev/v1alpha1`) gets one credential type and one status field:

`pkg/apis/cluster/v1alpha1/clustergateway_types.go`

```go
// ClusterGatewayCloudStatus is the cloud's view of a cluster's control plane.
type ClusterGatewayCloudStatus struct {
	// Phase is one of Ready, Updating, Degraded, Unavailable or Unknown.
	Phase string `json:"phase"`
	// Version is the control plane's version as the cloud reports it.
	// +optional
	Version string `json:"version,omitempty"`
	// Issues the cloud reports for the control plane, at most 20.
	// +optional
	Issues []ClusterGatewayCloudIssue `json:"issues,omitempty"`
	// ObservedAt is when the cloud observed this status.
	// +optional
	ObservedAt *metav1.Time `json:"observedAt,omitempty"`
}

// ClusterGatewayCloudIssue is one issue the cloud reports for a cluster's control plane.
type ClusterGatewayCloudIssue struct {
	Code string `json:"code"`
	// Message is cut to 256 characters.
	Message string `json:"message"`
	// Severity is Error or Warning.
	Severity string `json:"severity"`
}
```

| Field | On a `Provider` cluster |
| --- | --- |
| `spec.provider` | The provider's name |
| `spec.access.credential.type` | `Provider`. No credential is ever filled in here |
| `spec.access.endpoint.type` | `Const` |
| `spec.access.endpoint.const.address`, `.caBundle` | Shown only once the gateway has asked the provider, and empty before |
| `status.cloud` | The last description. Absent until there is one, and always for `spire` |

`phase` is one of `Ready`, `Updating`, `Degraded`, `Unavailable`, `Unknown`. At most 20 issues are kept, with messages cut to 256 characters, and codes, severities and versions to 64. `details_json` is dropped: it is on the wire for clients that come later. A severity other than `Error` or `Warning` is passed on as it is.

The proxy subresource (`clustergateways/NAME/proxy/...`) works as for any cluster. Impersonation, `ClusterGatewayProxyConfiguration` and authorisation are the same code.

### In the proxy

The order is: authorise the path if `--authorize-proxy-subpath` is set, resolve, proxy. A caller who is refused gets the message that was there before, `proxying by user <name> is forbidden authorization failed`. An error of a provider goes back as it is, where any other becomes `no such cluster <name>`:

<details>
<summary>Connect (pkg/apis/cluster/v1alpha1/clustergateway_proxy.go)</summary>

```go
func (c *ClusterGatewayProxy) Connect(ctx context.Context, id string, options runtime.Object, r registryrest.Responder) (http.Handler, error) {
	ts := time.Now()

	proxyOpts, ok := options.(*ClusterGatewayProxyOptions)
	if !ok {
		return nil, fmt.Errorf("invalid options object: %#v", options)
	}

	if c.Parent == nil {
		return nil, fmt.Errorf("no parent storage found")
	}

	reqInfo, _ := request.RequestInfoFrom(ctx)
	factory := request.RequestInfoFactory{
		APIPrefixes:          sets.NewString("api", "apis"),
		GrouplessAPIPrefixes: sets.NewString("api"),
	}
	proxyReqInfo, _ := factory.NewRequestInfo(&http.Request{
		URL: &url.URL{
			Path: proxyOpts.Path,
		},
		Method: strings.ToUpper(reqInfo.Verb),
	})
	proxyReqInfo.Verb = reqInfo.Verb

	if config.AuthorizateProxySubpath {
		user, _ := request.UserFrom(ctx)
		var attr authorizer.Attributes
		if proxyReqInfo.IsResourceRequest {
			attr = authorizer.AttributesRecord{
				User:        user,
				APIGroup:    proxyReqInfo.APIGroup,
				APIVersion:  proxyReqInfo.APIVersion,
				Resource:    proxyReqInfo.Resource,
				Subresource: proxyReqInfo.Subresource,
				Namespace:   proxyReqInfo.Namespace,
				Name:        proxyReqInfo.Name,
				Verb:        proxyReqInfo.Verb,
			}
		} else {
			path, _ := url.ParseRequestURI(proxyReqInfo.Path)
			attr = authorizer.AttributesRecord{
				User: user,
				Path: path.Path,
				Verb: proxyReqInfo.Verb,
			}
		}

		decision, reason, err := loopback.GetAuthorizer().Authorize(ctx, attr)
		if err != nil {
			return nil, errors.Wrapf(err, "authorization failed due to %s", reason)
		}
		if decision != authorizer.DecisionAllow {
			return nil, fmt.Errorf("proxying by user %v is forbidden authorization failed", user.GetName())
		}
	}

	// Resolved after the authorization check, so a refused caller never makes a provider issue a credential.
	clusterGateway, err := c.Parent.getWithCredential(ctx, id)
	if err != nil {
		var providerErr providerError
		if errors.As(err, &providerErr) {
			return nil, providerErr.err
		}
		return nil, fmt.Errorf("no such cluster %v", id)
	}

	return &proxyHandler{
		parentName:     id,
		path:           proxyOpts.Path,
		impersonate:    proxyOpts.Impersonate,
		toWorkload:     proxyReqInfo.Subresource == "proxy",
		clusterGateway: clusterGateway,
		responder:      r,
		finishFunc: func(code int) {
			metrics.RecordProxiedRequestsByResource(proxyReqInfo.Resource, proxyReqInfo.Verb, code)
			metrics.RecordProxiedRequestsByCluster(id, code)
			metrics.RecordProxiedRequestsDuration(proxyReqInfo.Resource, proxyReqInfo.Verb, id, code, time.Since(ts))
		},
	}, nil
}
```

</details>

`providerStatus`, which makes the errors the gateway gives before it asks a provider, wraps them in `providerError`, so they too go back as they are. A resolver's errors are wrapped the same way.

<details>
<summary>Choosing the transport, and answering errors (pkg/apis/cluster/v1alpha1/clustergateway_proxy.go)</summary>

```go
func (p *proxyHandler) ServeHTTP(_writer http.ResponseWriter, request *http.Request) {
	writer := newProxyResponseWriter(_writer)
	defer func() {
		p.finishFunc(writer.statusCode)
	}()
	cluster := p.clusterGateway
	if cluster.Spec.Access.Credential == nil {
		responsewriters.InternalError(writer, request, fmt.Errorf("proxying cluster %s not support due to lacking credentials", cluster.Name))
		return
	}

	// Go 1.19 removes the URL clone in WithContext method and therefore change
	// to deep copy here
	newReq := request.Clone(request.Context())
	newReq.Header = utilnet.CloneHeader(request.Header)
	// The selected ClusterGateway credential must be the only authentication
	// material forwarded to the managed cluster. Leaving the caller's header in
	// place prevents the client-go bearer-token wrapper from applying the
	// configured credential.
	newReq.Header.Del("Authorization")
	newReq.URL.Path = p.path

	urlAddr, err := GetEndpointURL(cluster)
	if err != nil {
		responsewriters.InternalError(writer, request, errors.Wrapf(err, "failed parsing endpoint for cluster %s", cluster.Name))
		return
	}
	host, _, _ := net.SplitHostPort(urlAddr.Host)
	path := strings.TrimPrefix(request.URL.Path, apiPrefix+p.parentName+apiSuffix)
	newReq.Host = host
	newReq.URL.Path = gopath.Join(urlAddr.Path, path)
	newReq.URL.RawQuery = unescapeQueryValues(request.URL.Query()).Encode()
	newReq.RequestURI = newReq.URL.RequestURI()

	cfg, err := NewConfigFromCluster(request.Context(), cluster)
	if err != nil {
		responsewriters.InternalError(writer, request, errors.Wrapf(err, "failed creating cluster proxy client config %s", cluster.Name))
		return
	}
	if p.impersonate || utilfeature.DefaultFeatureGate.Enabled(featuregates.ClientIdentityPenetration) {
		cfg.Impersonate = p.getImpersonationConfig(request)
	}
	transportCfg, err := cfg.TransportConfig()
	if err != nil {
		responsewriters.InternalError(writer, request, errors.Wrapf(err, "failed creating transport config %s", cluster.Name))
		return
	}
	tlsConfig, err := transport.TLSConfigFor(transportCfg)
	if err != nil {
		responsewriters.InternalError(writer, request, errors.Wrapf(err, "failed creating tls config %s", cluster.Name))
		return
	}
	provider := cluster.Spec.Access.Credential.Type == CredentialTypeProvider
	var rt http.RoundTripper
	if provider {
		rt, err = transport.HTTPWrappersForConfig(transportCfg, providerTransport(time.Now(), cluster.Name, transportCfg, tlsConfig))
	} else {
		if SpokeDialHolder != nil && cluster.Spec.Access.Endpoint.Type == ClusterEndpointTypeConst {
			// TransportConfig makes a new holder each call, which would defeat the transport cache.
			transportCfg.DialHolder = SpokeDialHolder
		}
		rt, err = transport.New(transportCfg)
	}
	if err != nil {
		responsewriters.InternalError(writer, request, errors.Wrapf(err, "failed creating cluster proxy client %s", cluster.Name))
		return
	}
	proxy := apiproxy.NewUpgradeAwareHandler(
		&url.URL{
			Scheme:   urlAddr.Scheme,
			Path:     newReq.URL.Path,
			Host:     urlAddr.Host,
			RawQuery: request.URL.RawQuery,
		},
		rt,
		false,
		false,
		nil)

	const defaultFlushInterval = 200 * time.Millisecond
	upgrader, err := transport.HTTPWrappersForConfig(transportCfg, apiproxy.MirrorRequest)
	if err != nil {
		responsewriters.InternalError(writer, request, errors.Wrapf(err, "failed creating upgrader client %s", cluster.Name))
		return
	}
	// A certificate the upgrade path refused; its dial error reaches the responder as text only.
	var upgradeRejected error
	upgradeTLS := tlsConfig
	if provider {
		upgradeTLS = recordingTLS(tlsConfig, urlAddr.Hostname(), &upgradeRejected)
	}
	// The upgrade path reports a dial error to the responder as text only: keep a refusal of the dial policy.
	var upgradeDenied atomic.Pointer[dialpolicy.DeniedError]
	upgradeDial := cfg.Dial
	if upgradeDial != nil {
		upgradeDial = func(ctx context.Context, network, address string) (net.Conn, error) {
			conn, err := cfg.Dial(ctx, network, address)
			if denied := dialpolicy.AsDenied(err); denied != nil {
				upgradeDenied.Store(denied)
			}
			return conn, err
		}
	}
	upgrading := utilnet.SetOldTransportDefaults(&http.Transport{
		TLSClientConfig: upgradeTLS,
		DialContext:     upgradeDial,
		Proxy:           cfg.Proxy,
	})
	proxy.UpgradeTransport = apiproxy.NewUpgradeRequestRoundTripper(
		upgrading,
		RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			newReq := utilnet.CloneRequest(req)
			return upgrader.RoundTrip(newReq)
		}))
	if provider && !p.toWorkload {
		// Upgrade requests do not pass here.
		rt = replacingRefused(rt, cluster)
	}
	proxy.Transport = rt
	proxy.FlushInterval = defaultFlushInterval
	proxy.Responder = ErrorResponderFunc(func(w http.ResponseWriter, req *http.Request, err error) {
		denied := dialpolicy.AsDenied(err)
		if denied == nil {
			denied = upgradeDenied.Load()
		}
		if denied != nil {
			klog.InfoS("Refused a spoke dial", "cluster", cluster.Name, "host", denied.Host, "address", denied.Address,
				"policy", denied.Policy, "range", denied.Range)
			p.responder.Error(denied.Status(cluster.Name))
			return
		}
		if provider && (upgradeRejected != nil || certificateFailure(err)) {
			err = certificateRejected(req.Context(), cluster, err)
		}
		p.responder.Error(err)
	})
	proxy.ServeHTTP(writer, newReq)
}
```

</details>

<details>
<summary>The connection of a Provider cluster (pkg/apis/cluster/v1alpha1/transport.go)</summary>

```go
	case CredentialTypeProvider:
		if len(cfg.CAData) == 0 {
			return nil, errors.Errorf("cluster %s: the credential type Provider requires a CA", c.Name)
		}
		cfg.Insecure = false
		cfg.BearerToken = c.Spec.Access.Credential.ServiceAccountToken
		if x := c.Spec.Access.Credential.X509; x != nil {
			cfg.CertData, cfg.KeyData = x.Certificate, x.PrivateKey
		}
		cfg.Dial = dialProvider
		// never through a proxy from the environment: the proxy would resolve the spoke's name, past dialProvider
		cfg.Proxy = func(*http.Request) (*url.URL, error) { return nil, nil }
	}
```

</details>

### Inside the gateway

The API package must not import the resolver, because KubeVela imports the API package as a library and would pull in gRPC. So it declares an interface, and only the server binary fills it in:

`pkg/apis/cluster/v1alpha1/clustergateway_provider.go`

```go
// ProviderRequest asks the credential provider of a Provider cluster for access to it.
type ProviderRequest struct {
	Cluster     string // cluster name
	Provider    string // Secret key "provider"
	Config      []byte // Secret key "provider-config"
	TriggeredBy string // user of the proxied request, audit only
	Settings    ProviderSettings
}

// ProviderSettings are the cluster's own settings, from the annotations of its Secret. A zero value means the
// hub default.
type ProviderSettings struct {
	TokenRefreshInterval time.Duration
	DescribeInterval     time.Duration
	CARetention          *time.Duration
}

// ProviderDescription is what the resolver holds for a Provider cluster from its provider's last description.
type ProviderDescription struct {
	Endpoint string
	CA       []byte                     // the CA bundle, PEM
	Cloud    *ClusterGatewayCloudStatus // nil when the provider gave none
}

// ProviderAccess is what the credential provider returned for a Provider cluster.
type ProviderAccess struct {
	Endpoint          string // https URL
	CA                []byte // PEM, never empty
	Token             string // set for a bearer token
	ClientCertificate []byte // set with ClientKey for a certificate pair
	ClientKey         []byte
}

// ProviderResolver resolves Provider clusters. The server binary installs one with SetProviderResolver; this
// package only declares what it needs, so that importing the API types does not pull in the provider SDK.
type ProviderResolver interface {
	// Resolve returns the access to a cluster. Every error it returns is an *apierrors.StatusError, which the
	// proxy subresource hands to the caller as it is.
	Resolve(ctx context.Context, req ProviderRequest) (*ProviderAccess, error)
	// Describe returns what is already held for a cluster without calling a provider, zero if nothing.
	Describe(req ProviderRequest) ProviderDescription
	// CertificateRejected is called after the cluster's certificate failed verification against usedCA, the CA
	// bundle of the failed request. It returns the *apierrors.StatusError to answer the request with.
	CertificateRejected(ctx context.Context, req ProviderRequest, usedCA []byte) error
	// CredentialRefused is called after the cluster answered 401 to the token, or the certificate, of the request.
	// It returns the *apierrors.StatusError to answer the request with, or nil to answer with the cluster's 401.
	CredentialRefused(ctx context.Context, req ProviderRequest, token string, cert []byte) error
}

// SetProviderResolver installs the resolver for Provider clusters; nil removes it.
func SetProviderResolver(r ProviderResolver) {
	if r == nil {
		providerResolver.Store(nil)
		return
	}
	providerResolver.Store(&r)
}
```

`pkg/providerwiring` adapts one to the other. It is installed in a post-start hook, after `singleton.InitLoopbackClient`, because it needs that client. A request that arrives before gets `ProviderUnavailable: the credential resolver is not initialized`, with a `Retry-After` of 5.

`pkg/providerwiring/providerwiring.go`

```go
func install(ctx context.Context, identity credentialprovider.Identity) v1alpha1.ProviderResolver {
	r := credentialprovider.New(credentialprovider.Options{
		Enabled: func() bool {
			return utilfeature.DefaultMutableFeatureGate.Enabled(featuregates.ClusterCredentialProviders)
		},
		Secrets:  listRegistrations,
		Client:   singleton.GetKubeClient(),
		Identity: identity,
		Defaults: defaults(),
	})
	v1alpha1.SetProviderResolver(resolver{r})
	go func() {
		<-ctx.Done()
		if err := r.Close(); err != nil {
			klog.ErrorS(err, "Closing the credential resolver")
		}
	}()
	return resolver{r}
}

// listRegistrations lists the provider's registration Secrets in the secret namespace, through the Secret
// informer when the SecretCache gate is on and the API otherwise.
func listRegistrations(ctx context.Context, provider string) ([]*corev1.Secret, error) {
	selector := labels.SelectorFromSet(labels.Set{registration.LabelProvider: provider})
	if l := singleton.GetSecretLister(); l != nil {
		return l.Secrets(config.SecretNamespace).List(selector)
	}
	l, err := singleton.GetKubeClient().CoreV1().Secrets(config.SecretNamespace).List(ctx, metav1.ListOptions{LabelSelector: selector.String()})
	if err != nil {
		return nil, err
	}
	out := make([]*corev1.Secret, 0, len(l.Items))
	for i := range l.Items {
		out = append(out, &l.Items[i])
	}
	return out, nil
}
```

## Settings of the gateway

### Feature gates

| Gate | Default | Stage | Does |
| --- | --- | --- | --- |
| `ClusterCredentialProviders` | off | alpha | The credential type `Provider`. Off, such a cluster is still listed and a request to it is `FeatureDisabled` |
| `ExecCredentials` ([#242](https://github.com/oam-dev/cluster-gateway/pull/242)) | off | alpha | The credential type `Dynamic`, which runs a command. See [Protecting the Gateway](03-protecting-the-gateway.md#commands-in-cluster-secrets) |

### Flags

| Flag | Default | Accepts |
| --- | --- | --- |
| `--token-refresh-interval` | `0`: 80% of the credential's life | `0` or at least `1m`. Longer than 80% of the life is capped there |
| `--describe-interval` | `5m` | `0` (the default) or at least `1m` |
| `--ca-retention` | `168h` | `0` or more. `0` drops an old CA at once |
| `--spoke-dial-policy` | `none` | `none`, `metadata`, `private` |
| `--cluster-gateway-tls-secret` | unset: off | `[namespace/]name`. Set, the gateway makes and renews its own serving certificate |
| `--cluster-gateway-service` | from the APIService | `[namespace/]name` |
| `--cluster-gateway-apiservice` | `v1alpha1.cluster.core.oam.dev` | A name |
| `--cluster-gateway-cert-dir` | a temporary directory | A directory |
| `--cluster-gateway-tls-resync-period` | `1m` | More than 0 |
| `--cluster-gateway-deployment` | unset: switch at once | `[namespace/]name` of the gateway's own Deployment |

The five after `--cluster-gateway-tls-secret` are refused unless it is set: `--cluster-gateway-service can only be set when --cluster-gateway-tls-secret is configured`. It cannot be combined with `--tls-cert-file`.

**`--spoke-dial-policy`** is checked on the address the socket is about to connect to, not only on the name:

| Policy | Refuses |
| --- | --- |
| `none` | Nothing, for clusters with a stored credential. A `Provider` cluster is always held to `metadata` at least |
| `metadata` | Loopback, link-local (with `169.254.169.254`), unspecified, multicast, `0.0.0.0/8`, `fd00:ec2::/32`, `100.100.100.200/32` |
| `private` | Those, and `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `100.64.0.0/10`, `fc00::/7` |

A refusal is `403` with the cause `DialDenied`. It names the cluster and the policy; the address and host go to the gateway's log only, so a caller learns nothing of the hub's network.

### Chart values

`charts/cluster-gateway`, as #224 has them:

| Value | Default | Does |
| --- | --- | --- |
| `featureGate.clusterCredentialProviders` | `false` | The gate, and the Role that lets the gateway ask for its own tokens |
| `clusterCredentialProviders.tokenRefreshInterval` | unset | `--token-refresh-interval`. A value of `0` is passed on, not taken for unset |
| `clusterCredentialProviders.describeInterval` | unset | `--describe-interval` |
| `clusterCredentialProviders.caRetention` | unset | `--ca-retention` |
| `spokeDialPolicy` | `""` | `--spoke-dial-policy` |
| `tls.autoGenerateCert` | `true` | The gateway's own serving certificate |
| `tls.secretName` | `cluster-gateway-tls` | The Secret it is kept in |
| `createSecretNamespace` | `true` | Whether the chart makes `secretNamespace`. `false` for `vela-system` |
| `commonLabels` | `{}` | On every object and on pods, never on a selector |

> **Difference to fix.** The chart's comment on `describeInterval` says at least 30s; the code's minimum is `1m`. The code is right.

### In a KubeVela install

KubeVela installs cluster-gateway from its own chart, `charts/vela-core`, which differs:

| | cluster-gateway's chart | KubeVela's chart |
| --- | --- | --- |
| Serving certificate and `caBundle` | The gateway, with `--cluster-gateway-tls-secret` | **vela-core**, which has a flag of the same name, or cert-manager. The gateway is given files with `--tls-cert-file`, so its own flag stays unset: the two together are refused |
| ServiceAccount | `cluster-gateway` | `<release>-cluster-gateway`, so `kubevela-cluster-gateway`, with #7918. Until then vela-core's |
| Secret namespace | `open-cluster-management-credentials` | `vela-system` |
| Values for the gate, intervals, retention and dial policy | Above | **To add.** None is there yet |

Proposed, under `multicluster.clusterGateway`: `featureGates.clusterCredentialProviders` and `featureGates.execCredentials` (both `false`), `clusterCredentialProviders.{tokenRefreshInterval,describeInterval,caRetention}` and `spokeDialPolicy` (all unset). Each flag and gate is rendered only when it is set or true, because a gateway that does not know one does not start.

An `--allowed-caller` with the wrong one of the two names refuses every call.

### RBAC

| Role | Where | Rule | Rendered when |
| --- | --- | --- | --- |
| `cluster-gateway-secret-reader` | Secret namespace | `secrets`: get, list, watch, update. The update is for the `health` subresource, which keeps its result on the cluster's Secret | always |
| RoleBinding to `extension-apiserver-authentication-reader` | `kube-system` | How the hub's API server says who a caller is. Every aggregated API server needs it | always |
| `cluster-gateway-token-requester` | Release namespace | `serviceaccounts/token`: create, on `cluster-gateway` only | `featureGate.clusterCredentialProviders` |
| `cluster-gateway-serving-cert` | Secret namespace | `secrets`: get, update, on the certificate's Secret only | `tls.autoGenerateCert` |
| `cluster-gateway-deployment-reader` | Release namespace | `deployments`: get, on `gateway-deployment` only | `tls.autoGenerateCert` |
| ClusterRole `open-cluster-management:cluster-gateway:managedcluster-reader` | Cluster | Reads `managedclusters`, `namespaces`, admission and flow control configuration; `subjectaccessreviews`: all | always |
| the same | Cluster | `apiservices`: get, update, on `v1alpha1.cluster.core.oam.dev` only | `tls.autoGenerateCert` |

Nothing gives it `create` on Secrets. The chart makes the certificate's Secret empty, and the gateway fills it.

## Settings of a provider

### Options

`credential-providers/sdk/options.go`

```go
// Options configures Run. Zero values take the defaults noted on each field.
type Options struct {
	Name                      string
	Namespace                 string // default: the pod's service account namespace
	AllowedCaller             string
	ListenAddress             string        // default ":8443"
	HealthListenAddress       string        // default ":8081"
	AdvertiseAddress          string        // default "credential-provider-<Name>.<Namespace>.svc:8443"
	DeploymentName            string        // default from env DEPLOYMENT_NAME
	Identity                  string        // default from env POD_NAME, then os.Hostname()
	CertFile, KeyFile, CAFile string        // serve this certificate; else the Secret CertSecretName
	CertSecretName            string        // default "credential-provider-<Name>-serving-cert"
	CertLifetime              time.Duration // of a certificate in CertSecretName; default 1 year
	CALifetime                time.Duration // of a CA in CertSecretName; default 10 years
	ShutdownDelay             time.Duration // default 5s; how long a stopping pod still serves before GOAWAY
	// MaxConnectionAge is how long a client connection may live before the server sends GOAWAY
	// (gRPC adds up to 10% jitter). The client then connects again through the Service, so the
	// connections spread across the pods and leave a pod that is not ready. Default 5m.
	MaxConnectionAge time.Duration
	// MaxConnectionAgeGrace is how long calls still running on such a connection may take before
	// the server closes it. Default 15s, above cluster-gateway's 10s call timeout.
	MaxConnectionAgeGrace time.Duration
	LeaseDuration         time.Duration // default 15s
	RenewDeadline         time.Duration // default 10s
	RetryPeriod           time.Duration // default 2s
	HealthCheckInterval   time.Duration // default 30s
	ExtraRegistrationData map[string]string

	// Seams for tests and the conformance suite. Leave nil in production.
	KubeClient     kubernetes.Interface // default: in-cluster client
	Clock          clock.WithTicker     // default: clock.RealClock{}
	Logger         *slog.Logger         // default: slog.Default(), the sink the toolkit packages log to
	Listener       net.Listener         // overrides ListenAddress
	HealthListener net.Listener         // overrides HealthListenAddress
}
```

<details>
<summary>Defaults and checks (credential-providers/sdk/options.go)</summary>

```go
func (o *Options) setDefaults() {
	if o.Namespace == "" {
		if b, err := os.ReadFile(serviceAccountNamespaceFile); err == nil {
			o.Namespace = strings.TrimSpace(string(b))
		}
	}
	if o.ListenAddress == "" {
		o.ListenAddress = ":8443"
	}
	if o.HealthListenAddress == "" {
		o.HealthListenAddress = ":8081"
	}
	if o.AdvertiseAddress == "" {
		o.AdvertiseAddress = fmt.Sprintf("credential-provider-%s.%s.svc:8443", o.Name, o.Namespace)
	}
	if o.CertSecretName == "" {
		o.CertSecretName = fmt.Sprintf("credential-provider-%s-serving-cert", o.Name)
	}
	if o.MaxConnectionAge == 0 {
		o.MaxConnectionAge = 5 * time.Minute
	}
	if o.MaxConnectionAgeGrace == 0 {
		o.MaxConnectionAgeGrace = 15 * time.Second
	}
	if o.ShutdownDelay == 0 {
		o.ShutdownDelay = 5 * time.Second
	}
	if o.DeploymentName == "" {
		o.DeploymentName = os.Getenv("DEPLOYMENT_NAME")
	}
	if o.Identity == "" {
		o.Identity = os.Getenv("POD_NAME")
	}
	if o.Identity == "" {
		o.Identity, _ = os.Hostname() // an empty identity is rejected by validate
	}
	if o.LeaseDuration == 0 {
		o.LeaseDuration = 15 * time.Second
	}
	if o.RenewDeadline == 0 {
		o.RenewDeadline = 10 * time.Second
	}
	if o.RetryPeriod == 0 {
		o.RetryPeriod = 2 * time.Second
	}
	if o.HealthCheckInterval == 0 {
		o.HealthCheckInterval = 30 * time.Second
	}
	if o.Clock == nil {
		o.Clock = clock.RealClock{}
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
}

// certHosts are the names a certificate in CertSecretName is issued for: the host of
// AdvertiseAddress and the names of the Service credential-provider-<Name>.
func (o *Options) certHosts() []string {
	svc := "credential-provider-" + o.Name
	hosts := []string{svc + "." + o.Namespace + ".svc", svc, svc + "." + o.Namespace, svc + "." + o.Namespace + ".svc.cluster.local"}
	if host, _, err := net.SplitHostPort(o.AdvertiseAddress); err == nil && host != "" && !slices.Contains(hosts, host) {
		hosts = append([]string{host}, hosts...)
	}
	return hosts
}

func (o *Options) validate() error {
	var errs []error
	switch {
	case o.Name == "":
		errs = append(errs, errors.New("Name is required"))
	case o.Name == "kubeconfig":
		errs = append(errs, errors.New("Name \"kubeconfig\" is reserved"))
	default:
		for _, msg := range validation.IsDNS1123Label(o.Name) {
			errs = append(errs, fmt.Errorf("Name %q: %s", o.Name, msg))
		}
	}
	for _, f := range [][2]string{
		{"Namespace", o.Namespace}, {"AllowedCaller", o.AllowedCaller}, {"DeploymentName", o.DeploymentName}, {"Identity", o.Identity},
	} {
		if f[1] == "" {
			errs = append(errs, fmt.Errorf("%s is required", f[0]))
		}
	}
	if host, port, err := net.SplitHostPort(o.AdvertiseAddress); err != nil || host == "" || !validPort(port) {
		errs = append(errs, fmt.Errorf("AdvertiseAddress %q must be host:port with a port from 1 to 65535", o.AdvertiseAddress))
	} else if label := longLabel(host); label != "" {
		// The default host is credential-provider-<Name>.<Namespace>.svc, so a long Name lands here.
		errs = append(errs, fmt.Errorf("AdvertiseAddress host %q has a label longer than 63 characters (%q): shorten Name or set AdvertiseAddress", host, label))
	}
	anyTLS := o.CertFile != "" || o.KeyFile != "" || o.CAFile != ""
	allTLS := o.CertFile != "" && o.KeyFile != "" && o.CAFile != ""
	if anyTLS && !allTLS {
		errs = append(errs, errors.New("CertFile, KeyFile and CAFile must be set together"))
	}
	if !anyTLS {
		for _, msg := range validation.IsDNS1123Subdomain(o.CertSecretName) {
			errs = append(errs, fmt.Errorf("CertSecretName %q: %s", o.CertSecretName, msg))
		}
		if err := (servingcert.Lifetimes{Cert: o.CertLifetime, CA: o.CALifetime}).Validate(); err != nil {
			errs = append(errs, err)
		}
	}
	// A grace under the caller's call timeout cuts calls still running; a very short age makes every call reconnect.
	if o.MaxConnectionAge < minMaxConnectionAge {
		errs = append(errs, fmt.Errorf("MaxConnectionAge %s must be at least %s", o.MaxConnectionAge, minMaxConnectionAge))
	}
	if o.MaxConnectionAgeGrace < minMaxConnectionAgeGrace {
		errs = append(errs, fmt.Errorf("MaxConnectionAgeGrace %s must be at least %s, the call timeout of cluster-gateway", o.MaxConnectionAgeGrace, minMaxConnectionAgeGrace))
	}
	if o.ShutdownDelay < 0 {
		errs = append(errs, fmt.Errorf("ShutdownDelay %s must not be negative", o.ShutdownDelay))
	}
	for _, k := range []string{
		registration.KeyEndpoint, registration.KeyCA, registration.KeyProtocolVersions, registration.KeyCapabilities, registration.KeySchema,
	} {
		if _, ok := o.ExtraRegistrationData[k]; ok {
			errs = append(errs, fmt.Errorf("ExtraRegistrationData key %q is reserved", k))
		}
	}
	for _, d := range []struct {
		field string
		value time.Duration
	}{
		{"HealthCheckInterval", o.HealthCheckInterval}, {"LeaseDuration", o.LeaseDuration},
		{"RenewDeadline", o.RenewDeadline}, {"RetryPeriod", o.RetryPeriod},
	} {
		if d.value <= 0 {
			errs = append(errs, fmt.Errorf("%s %s must be positive", d.field, d.value))
		}
	}
	if err := leader.ValidateLeaseDuration(o.LeaseDuration); err != nil {
		errs = append(errs, fmt.Errorf("LeaseDuration: %w", err))
	}
	if o.RenewDeadline >= o.LeaseDuration {
		errs = append(errs, fmt.Errorf("RenewDeadline %s must be shorter than LeaseDuration %s", o.RenewDeadline, o.LeaseDuration))
	}
	if o.RenewDeadline <= time.Duration(leaderelection.JitterFactor*float64(o.RetryPeriod)) {
		errs = append(errs, fmt.Errorf("RenewDeadline %s must be longer than %v times RetryPeriod %s",
			o.RenewDeadline, leaderelection.JitterFactor, o.RetryPeriod))
	}
	return errors.Join(errs...)
}
```

</details>

`ExtraRegistrationData` is how a provider adds keys to its registration. `aws` adds `identities`, the hub identities its pod has, comma-separated (`podIdentity,webIdentity,irsa`). The gateway does not read it: it is for whoever joins a cluster.

### The SDK's interfaces

`credential-providers/sdk/types.go`

```go
// Provider issues credentials for spoke clusters. Every provider implements it.
type Provider interface {
	// Schema returns the JSON Schema of the provider-config this provider accepts.
	Schema() []byte
	GetCredential(ctx context.Context, req CredentialRequest) (Credential, error)
}

// Describer is optionally implemented by a Provider that can describe a cluster.
type Describer interface {
	DescribeCluster(ctx context.Context, req DescribeRequest) (ClusterDescription, error)
}

// Authorizer is optionally implemented by a Provider to authorize each call.
type Authorizer interface {
	Authorize(ctx context.Context, req AuthorizeRequest) error
}

// HealthChecker is optionally implemented by a Provider to report readiness. The leader calls
// Check at the start of its term and then every Options.HealthCheckInterval. Check must return
// within that interval and honour ctx, whose deadline is the interval: a Check that has not
// returned by then counts as failed, and its late result is ignored.
type HealthChecker interface {
	Check(ctx context.Context) error
}

type CredentialRequest struct {
	Cluster     string
	ConfigJSON  []byte
	Endpoint    string
	RequestID   string
	TriggeredBy string
}

// Credential holds either Token or ClientCertPEM and ClientKeyPEM, never both.
type Credential struct {
	Token         string
	ClientCertPEM []byte
	ClientKeyPEM  []byte
	Expiration    time.Time // zero = no expiry
}

type DescribeRequest struct {
	Cluster    string
	ConfigJSON []byte
	RequestID  string
	MaxAge     time.Duration
}

type ClusterDescription struct {
	Endpoint    string
	CAPEM       []byte
	Phase       Phase
	Version     string
	Issues      []Issue
	DetailsJSON []byte
	ObservedAt  time.Time
}

type Issue struct{ Code, Message, Severity string }

const (
	PhaseUnknown     Phase = "Unknown"
	PhaseReady       Phase = "Ready"
	PhaseUpdating    Phase = "Updating"
	PhaseDegraded    Phase = "Degraded"
	PhaseUnavailable Phase = "Unavailable"
)

type AuthorizeRequest struct {
	Method      string // MethodGetCredential or MethodDescribeCluster
	Cluster     string
	ConfigJSON  []byte
	Endpoint    string
	RequestID   string
	TriggeredBy string
}
```

> **Difference to fix.** The comment on `HealthChecker` says the leader calls `Check`. Every pod does: a pod that is not the leader serves too.

A provider marks its errors. How they are marked decides whether a cluster stays reachable:

| Marked with | gRPC | The gateway then |
| --- | --- | --- |
| `sdk.InvalidConfig(err)` | `InvalidArgument` | Drops what it holds: `ConfigInvalid` |
| `sdk.PermissionDenied(err)` | `PermissionDenied` | Drops what it holds: `AccessDenied` |
| `sdk.Unavailable(err)`, or nothing | `Unavailable` | Serves what it holds, and tries again: `ProviderUnavailable` |
| Anything from `Authorize` that is not marked | `PermissionDenied` | As above |

**Mark trouble with the hub's own identity `Unavailable`, whatever the cloud called it.** It is the same for every cluster, so a "denied" there would drop the credentials of all of them at once. [`spire`](06-provider-reference.md#spire) is the exception, on purpose.

### Flags

Every provider built on the SDK has these, from `sdk.BindFlags`:

| Flag | Default | Notes |
| --- | --- | --- |
| `--name` | set by the provider | DNS label. `kubeconfig` is reserved |
| `--namespace` | the pod's | Where its Secrets and Lease are |
| `--allowed-caller` | none, required | `system:serviceaccount:<namespace>:<name>` of the gateway |
| `--listen-address` | `:8443` | gRPC, TLS 1.2 or later |
| `--health-listen-address` | `:8081` | gRPC health, plain text |
| `--advertise-address` | `credential-provider-<name>.<namespace>.svc:8443` | Written to the registration |
| `--deployment-name` | `$DEPLOYMENT_NAME`, required | Owner of the registration |
| `--serving-cert-secret` | `credential-provider-<name>-serving-cert` | Kept by the leader |
| `--serving-cert-validity`, `--ca-validity` | `8760h`, `87600h` | At least 3s each, and the CA's not the shorter |
| `--tls-cert-file`, `--tls-key-file`, `--tls-ca-file` | none | All three or none. Replace the Secret |
| `--max-connection-age` | `5m`, at least `30s` | A connection reaches one pod. Ageing it out spreads them |
| `--max-connection-age-grace` | `15s`, at least `10s` | The gateway's call timeout is 10s |
| `--shutdown-delay` | `5s` | Goes on serving while the Service drops the pod |
| `--leader-elect-lease-duration`, `-renew-deadline`, `-retry-period` | `15s`, `10s`, `2s` | |
| `--health-check-interval` | `30s` | Also the longest a check may take |

The pod's name comes from `$POD_NAME`. Leader election uses a Lease named `credential-provider-<name>`.

### RBAC a provider needs

| Where | Rule |
| --- | --- |
| Its namespace | `secrets`: create |
| Its namespace | `secrets`: get, update, on `cluster-credential-provider-<name>` |
| Its namespace | `secrets`: get, list, watch, update, on `credential-provider-<name>-serving-cert` |
| Its namespace | `deployments`: get, on its own |
| Its namespace | `leases`: create; get, update, on `credential-provider-<name>` |
| Cluster | `tokenreviews`: create |

`create` on Secrets cannot be limited to a name, so the registration needs it as it stands. It is create and not read: a provider cannot read another's Secret, or a cluster's.

### Who may call a provider

| | |
| --- | --- |
| Token | A `TokenRequest` of the gateway for its own ServiceAccount, 600 seconds, used until 80% of its life |
| Audience | `cluster-gateway.cluster.core.oam.dev/credential-provider/<name>` |
| Whose ServiceAccount | Read from the `sub` of the token mounted in the gateway's pod, so nobody has to configure it |
| Checked by | `TokenReview`, with that audience, on every call |

`status.audiences` of the review is checked as well as `status.authenticated`: an API server that knows nothing of audiences says yes and leaves the field empty.

`credential-providers/sdk/auth/auth.go`

```go
// Audience returns the token audience cluster-gateway uses for the named provider.
func Audience(providerName string) string {
	return "cluster-gateway.cluster.core.oam.dev/credential-provider/" + providerName
}

// Authenticate reads the gRPC metadata from ctx. It returns a gRPC status error.
// Error messages are fixed strings, plus the API reason when the TokenReview call fails, so the
// bearer token never leaks into them.
func (a *Authenticator) Authenticate(ctx context.Context) error {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if len(values) != 1 {
		return status.Error(codes.Unauthenticated, "expected exactly one authorization header")
	}
	scheme, token, _ := strings.Cut(values[0], " ")
	if !strings.EqualFold(scheme, "bearer") || token == "" {
		return status.Error(codes.Unauthenticated, "expected a bearer token")
	}

	review, err := a.client.AuthenticationV1().TokenReviews().Create(ctx, &authnv1.TokenReview{
		Spec: authnv1.TokenReviewSpec{Token: token, Audiences: []string{a.audience}},
	}, metav1.CreateOptions{})
	if err != nil {
		// Only the API reason (for example Forbidden): err.Error() may repeat the token.
		reason := string(apierrors.ReasonForError(err))
		if reason == "" {
			reason = "unknown"
		}
		return status.Error(codes.Unavailable, "token review failed: "+reason)
	}
	// The caller gets only the cause. The provider's log names the reviewed username and audiences, so a wrong
	// --allowed-caller or audience can be found there. status.Error is left out of both: it can repeat the token.
	s := review.Status
	switch {
	case !s.Authenticated:
		return a.refuse(CauseNotAuthenticated)
	case s.User.Username != a.allowedCaller:
		return a.refuse(CauseNotAllowedCaller, "username", s.User.Username, "allowed_caller", a.allowedCaller)
	case !slices.Contains(s.Audiences, a.audience):
		return a.refuse(CauseWrongAudience, "username", s.User.Username, "audiences", s.Audiences, "expected_audience", a.audience)
	}
	return nil
}
```

## Errors and messages

Every message a caller gets has the form `<Reason>: provider <name>: <message>`. The API status carries the reason again as the type of its one cause, for code to read.

`pkg/credentialprovider/errors.go`

```go
const (
	ReasonFeatureDisabled       Reason = "FeatureDisabled"
	ReasonProviderNotRegistered Reason = "ProviderNotRegistered"
	ReasonProviderIncompatible  Reason = "ProviderIncompatible"
	ReasonProviderUnavailable   Reason = "ProviderUnavailable"
	ReasonAccessDenied          Reason = "AccessDenied"
	ReasonConfigInvalid         Reason = "ConfigInvalid"
	// ReasonCAMismatch: the spoke's certificate does not verify against the CA bundle the provider returns.
	ReasonCAMismatch Reason = "CAMismatch"
)

func (e *Error) Error() string {
	return fmt.Sprintf("%s: provider %s: %s", e.Reason, e.Provider, e.Message)
}

// Status is the API status a proxied caller gets: 403 for AccessDenied, 503 otherwise.
func (e *Error) Status() *metav1.Status {
	s := &metav1.Status{
		Status:  metav1.StatusFailure,
		Code:    http.StatusServiceUnavailable,
		Reason:  metav1.StatusReasonServiceUnavailable,
		Message: e.Error(),
		Details: &metav1.StatusDetails{
			Causes: []metav1.StatusCause{{Type: metav1.CauseType(e.Reason), Message: e.Message}},
		},
	}
	switch e.Reason {
	case ReasonAccessDenied:
		s.Code = http.StatusForbidden
		s.Reason = metav1.StatusReasonForbidden
	case ReasonProviderUnavailable:
		s.Details.RetryAfterSeconds = cmp.Or(e.RetryAfterSeconds, 5)
	}
	return s
}
```

| Reason | Message |
| --- | --- |
| `FeatureDisabled` | `the feature gate ClusterCredentialProviders is off` |
| `ProviderNotRegistered` | `no registration Secret` |
| | `conflicting registration Secrets: <a>, <b>` |
| | `registration Secret <s>: key <k> is missing`, `endpoint "<e>" is not host:port`, `CA holds no PEM certificate`, `compile schema.json: <err>` |
| `ProviderIncompatible` | `registration Secret <s> offers protocol versions <v>, the gateway speaks v1alpha1` |
| | `GetCredential: the credential for cluster <c> is neither a token nor a complete certificate and key` |
| `ConfigInvalid` | `cluster <c>: missing secret data key: provider` |
| | `cluster <c>: the provider name "<p>" is not a DNS-1123 label` |
| | `cluster <c>: the endpoint type ClusterProxy is not supported with the credential type Provider` |
| | `provider-config of cluster <c> is not JSON` |
| | `provider-config of cluster <c> does not match the provider's schema: <path>: <kind>, ...` |
| | `the provider does not describe clusters and provider-config of cluster <c> has no valid endpoint and caData` |
| | `cluster <c>: endpoint <url>: <fault>`, the fault being `scheme must be https`, `user info is not allowed`, `no host`, `host localhost is denied`, `address <a> is denied (<range>, --spoke-dial-policy=<p>)`, `numeric host is not a valid IP address` or `CA holds no PEM certificate` |
| | `cluster <c>: endpoint is not a valid URL` |
| | `provider-config of cluster <c>: caData is not base64` |
| | `cluster <c>: the CA bundle holds <n> certificates, more than 16` |
| `ProviderUnavailable` | `list registrations: <err>`, `request a token: <err>` |
| | `GetCredential: <code>: <provider's message>`, and the same with `DescribeCluster` |
| | `nothing is held for cluster <c>`, `describe cluster <c> after its certificate was rejected: <message>` |
| | `GetCredential: the credential for cluster <c> expired at <time>` |
| | `the request ended before the provider answered: <err>` |
| | `the endpoint or the CA bundle of cluster <c> changed; retry the request` |
| | `cluster <c> refused its credential, which was replaced; retry the request` (follow-on) |
| `AccessDenied` | `GetCredential: PermissionDenied: <provider's message>`, and the same with `DescribeCluster` |
| `CAMismatch` | `the certificate of cluster <c> at <endpoint> does not verify against the CA bundle the provider returns` |

- **The first two of `ConfigInvalid` have no `provider <name>: `**, since there is no name to give: `ConfigInvalid: cluster <c>: missing secret data key: provider`.
- **`DialDenied` is not one of these.** It is `403`, with the cause type `DialDenied` and the message `DialDenied: cluster <c>: the gateway refuses the address of this cluster under --spoke-dial-policy=<p>; the gateway log names it`. It can come from any cluster and not only one with a provider.
- **A schema failure names the field and the kind of fault, never the value** (`config.caData: Required value`). Kubernetes' own message quotes the value, and a config can hold a role or an account ID.
- **`<method>: <code>: <message>`** is also the form of `ConfigInvalid` (`InvalidArgument`) and `ProviderIncompatible` (`Unimplemented`) when it was the provider that said so. The message is cut to 256 characters.
- **`Retry-After`** is 5 seconds for `ProviderUnavailable`, 1 for the two that say to retry, and absent for the rest, which no amount of retrying fixes.
- **A provider tells its caller only which check failed**: `caller not allowed:` with `token not authenticated`, `not the allowed caller` or `token audience not accepted`. The names are in the provider's log.
- **A refusal the gateway gets from a provider** is written to its log without the provider's text, with the request ID that finds it in the provider's own.

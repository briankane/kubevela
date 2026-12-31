# Building It, and Proving It

**Parent:** [KEP-2.5: Cluster Credentials & Signed Dispatch](../README.md). What to build is in [The Contract in Full](04-contract-reference.md), [How the Gateway and the SDK Work](05-how-it-works.md), [Each Provider in Full](06-provider-reference.md) and [Protecting the Gateway](03-protecting-the-gateway.md).

## Where each part is

| Part | Where | State |
| --- | --- | --- |
| Gateway, SDK, contract | [cluster-gateway #224](https://github.com/oam-dev/cluster-gateway/pull/224), `913322f` | Open. Changes asked for |
| Replacing a refused credential | `fix/refresh-refused-credentials` on a fork, `5a42d21` | Built on #224, to follow it |
| `ExecCredentials` off by default | [cluster-gateway #242](https://github.com/oam-dev/cluster-gateway/pull/242), `b5cde96` | Open |
| Signed image, no shell | [cluster-gateway #244](https://github.com/oam-dev/cluster-gateway/pull/244), `e8c2260` | Open |
| Non-root, read-only | [kubevela #8099](https://github.com/kubevela/kubevela/pull/8099), `d4b13ee` | Open |
| The gateway's own ServiceAccount, `SpokeCluster` | [kubevela #7918](https://github.com/kubevela/kubevela/pull/7918) | Open |
| Dedicated nodes | [kubevela.github.io #1596](https://github.com/kubevela/kubevela.github.io/pull/1596) | Open |
| `aws` | `aws-auth-provider` | Provider published, `webIdentity` built and not published |
| `spire`, `gcp`, `azure`, `alibaba`, `vcluster` | [Commits](06-provider-reference.md) | Built, not published |
| KubeVela's chart values for all of it | | Not built |
| Dispatch-only through a provider | | Proposed, not built |
| Rotating a stored credential | [KEP-2.45](../../2.45-stored-credential-rotation/README.md) | Not planned, not built |

"Built" is code and tests. No cloud provider here has run against its cloud with this work in it.

## Build order

```mermaid
flowchart TD
    A["1. Contract<br/>proto, generated Go, sha256.go"] --> B["2. SDK parts<br/>errors, schema, cache, auth,<br/>registration, servingcert, leader"]
    B --> C["3. sdk.Run<br/>options, service, run"]
    C --> D["4. Conformance suite<br/>and a fake provider"]
    B --> E["5. Resolver in the gateway<br/>pkg/credentialprovider"]
    E --> F["6. API types and proxy<br/>pkg/apis/cluster/v1alpha1"]
    F --> G["7. Wiring, flags, gate<br/>providerwiring, config, main"]
    G --> H["8. Own serving certificate<br/>pkg/util/servingcert"]
    H --> I["9. Chart"]
    D --> J["10. Providers"]
    I --> K["11. Live check"]
    J --> K
    G --> L["12. Refused credentials"]
```

The gateway uses three small parts of the SDK, `schema`, `auth.Audience` and the names in `registration`, so that both sides read them alike. After step 2 the two can be built side by side.

| Path in cluster-gateway | Holds |
| --- | --- |
| `credential-providers/` | The SDK. **A Go module of its own**, so that a provider does not pull the gateway in |
| `credential-providers/proto/`, `buf.gen.yaml`, `api/v1alpha1/` | The contract. The Go is generated: `make generate` there |
| `credential-providers/sdk/{errors,options,service,run,types,convert}.go` | What a provider's author sees, and the server |
| `credential-providers/sdk/{auth,cache,leader,registration,schema,servingcert}/` | One part each |
| `credential-providers/conformance/` | The suite each provider runs |
| `credential-providers/examples/fake/` | A provider with a fake cloud, for the suite and to copy |
| `pkg/credentialprovider/` | The resolver: `resolver`, `cache`, `describe`, `refused`, `registry`, `client`, `token`, `endpoint`, `settings`, `errors` |
| `pkg/providerwiring/` | Fits the resolver to the API package. Only `cmd/apiserver` imports it |
| `pkg/apis/cluster/v1alpha1/clustergateway_provider.go` | The interface, transports, certificate errors, the 401 |
| `pkg/apis/cluster/v1alpha1/{clustergateway_types,clustergateway_types_secret,clustergateway_proxy,transport}.go` | Changed for the new type |
| `pkg/util/dialpolicy/`, `pkg/util/servingcert/` | Which addresses may be dialled; the gateway's own certificate |
| `pkg/config/args_{provider,servingcert,dialpolicy}.go` | Flags |
| `pkg/featuregates/featue_gate.go` | The gate |
| `cmd/apiserver/main.go` | Order: check flags, serving certificate, dialers, then the resolver in a post-start hook |
| `charts/cluster-gateway/templates/{serving-cert,deployment-reader,token-request-rbac}.yaml` | New |

After a change to the types: `make generate generate-openapi`.

### The gateway's Deployment

<details>
<summary>The Deployment (charts/cluster-gateway/templates/cluster-gateway-apiserver.yaml)</summary>

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gateway-deployment
  namespace: {{ .Release.Namespace }}
  labels:
    app: gateway
    {{- with omit .Values.commonLabels "app" }}
    {{- toYaml . | nindent 4 }}
    {{- end }}
spec:
  replicas: {{ .Values.replicas }}
  selector:
    matchLabels:
      app: gateway
  template:
    metadata:
      labels:
        app: gateway
        {{- with omit .Values.commonLabels "app" }}
        {{- toYaml . | nindent 8 }}
        {{- end }}
    spec:
      serviceAccount: cluster-gateway
      volumes:
        - name: proxy-client
          secret:
            secretName: proxy-client
        - name: proxy-server-ca
          secret:
            secretName: proxy-server-ca
        {{- if and .Values.tls .Values.tls.autoGenerateCert }}
        - name: serving-cert
          emptyDir: {}
        {{- end }}
      containers:
        - name: gateway
          image: {{ .Values.image }}:{{ .Values.tag | default (print "v" .Chart.Version) }}
          imagePullPolicy: IfNotPresent
          args:
            - --secure-port=9443
            - --secret-namespace={{ .Values.secretNamespace }}
            {{- with .Values.spokeDialPolicy }}
            - --spoke-dial-policy={{ . }}
            {{- end }}
            {{ if .Values.ocmIntegration.enabled }}
            - --ocm-integration=true
            {{ if .Values.ocmIntegration.clusterProxy.enabled }}
            - --proxy-host={{ .Values.ocmIntegration.clusterProxy.endpoint.host }}
            - --proxy-port={{ .Values.ocmIntegration.clusterProxy.endpoint.port }}
            - --proxy-ca-cert=/etc/ca/ca.crt
            - --proxy-cert=/etc/tls/tls.crt
            - --proxy-key=/etc/tls/tls.key
            {{ end }}
            {{ end }}
            - --feature-gates={{ if .Values.featureGate.healthiness }}HealthinessCheck=true,{{ end }}{{ if .Values.featureGate.secretCache }}SecretCache=true,{{ end }}{{ if .Values.featureGate.clusterCredentialProviders }}ClusterCredentialProviders=true,{{ end }}
            {{- if and .Values.tls .Values.tls.autoGenerateCert }}
            - --cluster-gateway-tls-secret={{ .Values.secretNamespace }}/{{ .Values.tls.secretName | default "cluster-gateway-tls" }}
            - --cluster-gateway-service={{ .Release.Namespace }}/gateway-service
            - --cluster-gateway-deployment={{ .Release.Namespace }}/gateway-deployment
            - --cluster-gateway-cert-dir=/var/run/cluster-gateway/serving-cert
            {{- end }}
            {{- with .Values.clusterCredentialProviders }}
            {{- if or .tokenRefreshInterval (eq (toString .tokenRefreshInterval) "0") }}
            - --token-refresh-interval={{ .tokenRefreshInterval }}
            {{- end }}
            {{- if or .describeInterval (eq (toString .describeInterval) "0") }}
            - --describe-interval={{ .describeInterval }}
            {{- end }}
            {{- if or .caRetention (eq (toString .caRetention) "0") }}
            - --ca-retention={{ .caRetention }}
            {{- end }}
            {{- end }}
          {{- if or .Values.ocmIntegration.clusterProxy.enabled (and .Values.tls .Values.tls.autoGenerateCert) }}
          volumeMounts:
            {{- if .Values.ocmIntegration.clusterProxy.enabled }}
            - name: proxy-client
              mountPath: "/etc/tls/"
              readOnly: true
            - name: proxy-server-ca
              mountPath: "/etc/ca/"
              readOnly: true
            {{- end }}
            {{- if and .Values.tls .Values.tls.autoGenerateCert }}
            - name: serving-cert
              mountPath: /var/run/cluster-gateway/serving-cert
            {{- end }}
          {{- end }}
          ports:
            - containerPort: 9443
          readinessProbe:
            httpGet:
              path: /readyz
              port: 9443
              scheme: HTTPS
            periodSeconds: 2
```

</details>

<details>
<summary>The APIService (charts/cluster-gateway/templates/apiservice.yaml)</summary>

```yaml
apiVersion: apiregistration.k8s.io/v1
kind: APIService
metadata:
  name: v1alpha1.cluster.core.oam.dev
  labels:
    api: cluster-extension-apiserver
    apiserver: "true"
    {{- with .Values.commonLabels }}
    {{- toYaml . | nindent 4 }}
    {{- end }}
spec:
  version: v1alpha1
  group: cluster.core.oam.dev
  groupPriorityMinimum: 2000
  service:
    name: gateway-service
    namespace:  {{ .Release.Namespace }}
    port: 9443
  versionPriority: 10
  {{- if and .Values.tls .Values.tls.autoGenerateCert }}
  {{- $live := lookup "apiregistration.k8s.io/v1" "APIService" "" "v1alpha1.cluster.core.oam.dev" }}
  {{- if dig "spec" "insecureSkipTLSVerify" false $live }}
  # An upgrade from insecure TLS mode: pods of the previous release still serve a throwaway
  # self-signed certificate. Kept as it is; the gateway writes the caBundle and switches to
  # verified TLS once its own rollout is complete. A render without lookup (helm template,
  # Argo CD) cannot see this and renders false: see the README upgrade notes.
  insecureSkipTLSVerify: true
  {{- else }}
  # The gateway sets caBundle at startup and its background loop retries if that fails.
  # It is never rendered, so no Helm upgrade or GitOps sync touches it.
  insecureSkipTLSVerify: false
  {{- end }}
  {{- else }}
  # null removes a caBundle the gateway set while the mode was on; the API server
  # rejects insecureSkipTLSVerify together with a caBundle.
  insecureSkipTLSVerify: true
  caBundle: null
  {{- end }}
```

</details>

<details>
<summary>The certificate's Secret and Role (charts/cluster-gateway/templates/serving-cert.yaml)</summary>

```yaml
{{- if and .Values.tls .Values.tls.autoGenerateCert }}
{{- $secretName := .Values.tls.secretName | default "cluster-gateway-tls" }}
{{- if not (lookup "v1" "Secret" .Values.secretNamespace $secretName) }}
# Created empty so that the gateway needs no create permission on Secrets; the gateway fills it.
# Kept on upgrade: it holds the CA the APIService trusts. Uninstall deletes it only with the secretNamespace Namespace, which the chart creates when createSecretNamespace is true.
apiVersion: v1
kind: Secret
metadata:
  {{- with .Values.commonLabels }}
  labels:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  name: {{ $secretName }}
  namespace: {{ .Values.secretNamespace }}
  annotations:
    helm.sh/resource-policy: keep
type: Opaque
---
{{- end }}
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  {{- with .Values.commonLabels }}
  labels:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  name: cluster-gateway-serving-cert
  namespace: {{ .Values.secretNamespace }}
rules:
  - apiGroups:
      - ""
    resources:
      - secrets
    resourceNames:
      - {{ $secretName }}
    verbs:
      - get
      - update
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  {{- with .Values.commonLabels }}
  labels:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  name: cluster-gateway-serving-cert
  namespace: {{ .Values.secretNamespace }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: cluster-gateway-serving-cert
subjects:
  - kind: ServiceAccount
    name: cluster-gateway
    namespace: {{ .Release.Namespace }}
{{- end }}
```

</details>

### Versions

| | |
| --- | --- |
| Go | 1.27.1 |
| Kubernetes libraries | v0.37.1. Tests need envtest 1.37.0 (`KUBEBUILDER_ASSETS`) and Helm |
| gRPC, protobuf | v1.82.2, v1.36.12 |
| In cluster-gateway's `go.mod` | `replace github.com/oam-dev/cluster-gateway/credential-providers => ./credential-providers` |
| AWS SDK for Go v2 | v1.49.0, `sts` v1.54.0, `eks` v1.106.0 |
| SPIRE client | `github.com/spiffe/go-spiffe/v2` v2.11.0 |

`gcp`, `azure` and `alibaba` use no cloud SDK. They call two or three URLs each, and the stand-in for the cloud then tests the whole call.

Until the SDK has a release, each provider's own repository has this in its `go.mod`, to be taken out after:

```
replace github.com/oam-dev/cluster-gateway/credential-providers => github.com/guidewire-oss/cluster-gateway/credential-providers v0.0.0-20261210082148-b02614962941
```

That commit is an earlier one of #224 and has no `refused_sha256`. With the follow-on, the pin moves, and `MintsForARefusedCredential` starts to run.

**A `replace` counts only in the main module.** KubeVela imports cluster-gateway, so the SDK module needs a tag of its own (`credential-providers/vX.Y.Z`) before KubeVela can take the release.

## Tests

### Units

Each is where a rule in [How the Gateway and the SDK Work](05-how-it-works.md#rules-that-are-easy-to-get-wrong) is held.

| Suite | Specs | Holds |
| --- | --- | --- |
| `pkg/credentialprovider` `resolver_test.go` | 70 | Hits, renewal, backoff, sharing, stale use, release |
| `describe_test.go` | 33 | Schedule, CA retention, a cluster that moved, a rejected certificate |
| `endpoint_test.go` | 58 | Every way to spell a denied address, and DNS that changes its answer |
| `token`, `registry`, `settings`, `reject`, `errors`, `client` | 26, 19, 16, 10, 9, 4 | |
| `refused_test.go` | 9 | One fetch a minute, the hash, a race with a renewal |
| `pkg/apis/.../provider_proxy_test.go` | 32 | The proxy end to end, with a real TLS cluster |
| `provider_test.go`, `provider_tls_test.go`, `dial_policy_proxy_test.go` | 34, 19, 8 | Conversion, certificates on requests and upgrades, dialling |
| `test-chart` | | What the chart renders, against envtest |

The clock is passed in everywhere, so no test waits.

### Conformance

A provider calls `conformance.Describe` from a test of its own. It runs the provider with the real SDK, a fake API server and a clock the suite moves:

`credential-providers/conformance/harness.go`

```go
// FakeCloud is the provider's cloud, controlled by the specs. Refuse and MakeUnavailable may
// also make the provider's HealthChecker.Check fail; the suite does not rely on health while
// the cloud is down.
type FakeCloud interface {
	Refuse()          // cloud calls are refused until Reset
	MakeUnavailable() // cloud calls fail as unavailable until Reset
	Reset()           // ends Refuse and MakeUnavailable
	// Calls returns the number of credential mints the cloud was asked for so far, failed ones
	// included. The specs only compare it where every mint succeeds or none reaches the cloud.
	Calls() int
}

// Harness is one provider under test, with its fake cloud and sample configs.
// The provider's credentials must live longer than 60s, twice the SDK's 30s stale margin.
// The provider must log through slog.Default() (or the log package) so that
// KeepsCredentialOutOfLogs sees its output.
type Harness struct {
	Provider      sdk.Provider
	Cloud         FakeCloud
	ValidConfig   []byte // passes the provider's schema
	InvalidConfig []byte // fails it
	Cluster       string
	// Endpoint is the spoke cluster's API server URL. The suite sends it in every GetCredential
	// call, so a provider that checks the endpoint in Authorize can allow it.
	Endpoint string
}

// Factory builds a fresh provider. The provider must use clk for every expiry it computes.
type Factory func(clk clock.Clock) Harness
```

```go
var _ = conformance.Describe(func(clk clock.Clock) conformance.Harness {
	cloud := fake.NewCloud(clk)
	return conformance.Harness{
		Provider: fake.NewProvider(cloud), Cloud: cloud, Cluster: "spoke-a", Endpoint: "https://spoke-a.fake.invalid",
		ValidConfig: []byte(`{"clusterName":"spoke-a"}`), InvalidConfig: []byte(`{"clusterName":""}`),
	}
})
```

| Check | |
| --- | --- |
| `RejectsInvalidConfig` | Before the cloud is called |
| `ReturnsExpiringCredential` | With an expiry in the future |
| `ServesFromCacheWithinHalfLife`, `MintsAfterHalfLife` | |
| `MintsForARefusedCredential` (follow-on) | The hash of what is held gets a new one. Another hash gets what is held |
| `SharesConcurrentMints` | Ten callers, one call to the cloud |
| `DropsCacheOnRefusal`, `ServesStaleWhileUnavailable` | The two sorts of failure |
| `DescribeHonoursMaxAge` | |
| `KeepsCredentialOutOfLogs` | |
| `RegistersServiceWithSharedCA` | |
| `StandbyFillsAnEmptyCertificateSecret`, `StandbyCreatesAMissingCertificateSecret`, `StandbyServes` | A pod that does not lead |

### Providers

Besides that suite, each has unit specs, chart specs, and end-to-end specs on a cluster against a **stand-in for its cloud**, which checks signatures, audiences and trust as the cloud says it does. In each:

| Asserted | |
| --- | --- |
| Refused before any call to the cloud | Another cluster's identity, no cluster name, a value with a slash, `..`, `?` or `#` in it |
| Temporary, and says so without quoting | A token file that is missing, empty, not a JWT, or expired |
| Which errors of the cloud are refusals, bad configs, or temporary | A table, code by code |
| Never | Follows a redirect; quotes the hub's token, a kubeconfig, or an answer it cannot read |
| `make e2e` | Every pod answers, two replicas are ready, the Lease is held, and four wrong callers are refused |

The suites were tried against faults put in on purpose, one at a time: `spire` 10, `gcp` 21, `azure` 28, `vcluster` 17. All were caught.

## The live check

Real SPIRE, real API servers, the real gateway. It needs Docker, k3d, Helm, kubectl, jq, OpenSSL and Python 3, about 6 GB of memory, and touches only the clusters it makes.

```mermaid
flowchart LR
    subgraph NET["Docker network spiregw-net"]
        subgraph HUB["k3d spiregw-hub"]
            GW["cluster-gateway"] --> PR["spire provider"] --> AG["SPIRE agent"]
            OD["OIDC discovery<br/>node port 30443"]
        end
        S1["k3d spiregw-s1<br/>--authentication-config"]
        S2["k3d spiregw-s2<br/>--authentication-config"]
    end
    GW --> S1 & S2
    S1 & S2 -->|"public keys"| OD
```

| | Version |
| --- | --- |
| Kubernetes | `rancher/k3s:v1.36.7-k3s1` |
| SPIRE | 1.16.0, from charts `spire` 0.31.1 and `spire-crds` 0.6.1 of `https://spiffe.github.io/helm-charts-hardened` |

```shell
# from a checkout of cluster-gateway with the spire provider, with proof.sh and e2e.py in ./proof
export CG=$PWD OUT=$PWD/proof/run224 JWT_TTL=100s   # short tokens, so that renewal is seen
docker build -t spiregw/cluster-gateway:dev -f cmd/apiserver/Dockerfile .
docker build -t spiregw/provider:dev -f credential-providers/spire/Dockerfile credential-providers
./proof/proof.sh clusters && ./proof/proof.sh spire && ./proof/proof.sh gateway
JWT_TTL=100 python3 proof/e2e.py
JWT_TTL=100 python3 proof/e2e.py down   # with SPIRE stopped
./proof/proof.sh down
```

<details>
<summary>The clusters, SPIRE and the gateway (proof.sh)</summary>

```bash
#!/usr/bin/env bash
# k3d proof for a SPIRE credential plugin: spoke API servers accept JWT-SVIDs from the hub's SPIRE as bearer tokens.
#   proof.sh clusters   hub and spokes s1, s2, created in parallel; each spoke trusts the hub's SPIRE issuer
#   proof.sh spire      SPIRE on the hub, its OIDC provider on a node port with a certificate from a CA of our own
#   proof.sh gateway    cluster-gateway from its chart, the spire provider and both cluster Secrets from its examples
#   proof.sh workloads  the pods checks.py, failures.py and revocation.py mint from
#   proof.sh down       delete the spiregw-* clusters and their network
# Kubeconfigs and generated files in $OUT; the default kubeconfig is never touched.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
OUT=${OUT:-$here/run224}
K3S=${K3S:-rancher/k3s:v1.36.7-k3s1}
CHART=${CHART:-0.31.1}
NET=spiregw-net
HOST=k3d-spiregw-hub-server-0
ISSUER=https://$HOST:30443
TD=hub1.spiregw.test
CG=${CG:-$here/../provider}
EX=$CG/credential-providers/spire/examples
SUBJECT=spiffe://$TD/kubevela/cluster-gateway
mkdir -p "$OUT"

kc() { kubectl --kubeconfig "$OUT/$1.yaml" "${@:2}"; }

cluster() {
	local name=$1 port=$2
	shift 2
	k3d cluster create "spiregw-$name" --image "$K3S" --network "$NET" --api-port "127.0.0.1:$port" --no-lb \
		--k3s-arg "--disable=traefik,metrics-server@server:0" "$@" \
		--kubeconfig-update-default=false --kubeconfig-switch-context=false --wait >"$OUT/$name.log" 2>&1 ||
		{ cat "$OUT/$name.log" >&2; return 1; }
	k3d kubeconfig get "spiregw-$name" >"$OUT/$name.yaml"
}

# example <file> <cluster>: a file of the provider's examples, for this proof's hub and clusters
example() {
	sed -e "s#prod-eu#$2#g" -e "s#https://oidc.hub1.example.com#$ISSUER#" -e "s#spiffe://hub1.example.com/kubevela/cluster-gateway#$SUBJECT#" \
		-e "s#oamdev/cluster-gateway-spire-provider:latest#spiregw/provider:dev#" -e "s#jwtTtl: 15m#jwtTtl: ${JWT_TTL:-15m}#" "$EX/$1"
}

spoke() {
	local name=$1 port=$2
	mkdir -p "$OUT/$name"
	example spoke-authentication.yaml "$name" | awk -v f="$OUT/ca.crt" '{print} /^      url: /{print "      certificateAuthority: |"; while ((getline l < f) > 0) print "        " l}' >"$OUT/$name/auth.yaml"
	cluster "$name" "$port" --servers-memory 1100m --volume "$OUT/$name:/etc/spiregw@server:0" \
		--k3s-arg "--kube-apiserver-arg=authentication-config=/etc/spiregw/auth.yaml@server:0"
	example spoke-rbac.yaml "$name" | kc "$name" apply -f - >/dev/null
	kc "$name" create namespace vela-system >/dev/null
	kc "$name" apply -f - >/dev/null <<'EOT'
# What the hub may do as itself.
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata: {name: hub-view}
roleRef: {apiGroup: rbac.authorization.k8s.io, kind: ClusterRole, name: view}
subjects: [{apiGroup: rbac.authorization.k8s.io, kind: User, name: "kubevela:hub:hub1:bridge"}]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata: {name: team-a-view, namespace: default}
roleRef: {apiGroup: rbac.authorization.k8s.io, kind: ClusterRole, name: view}
subjects: [{apiGroup: rbac.authorization.k8s.io, kind: User, name: team-a}]
EOT
}

case "${1:-}" in
clusters)
	openssl req -x509 -newkey rsa:2048 -nodes -days 30 -subj "/CN=spiregw proof CA" -keyout "$OUT/ca.key" -out "$OUT/ca.crt" 2>/dev/null
	openssl req -newkey rsa:2048 -nodes -subj "/CN=$HOST" -keyout "$OUT/tls.key" -out "$OUT/tls.csr" 2>/dev/null
	openssl x509 -req -in "$OUT/tls.csr" -CA "$OUT/ca.crt" -CAkey "$OUT/ca.key" -CAcreateserial -days 30 \
		-extfile <(echo "subjectAltName=DNS:$HOST") -out "$OUT/tls.crt" 2>/dev/null
	docker network inspect "$NET" >/dev/null 2>&1 || docker network create "$NET" >/dev/null
	cluster hub 6571 --servers-memory "${HUB_MEMORY:-2000m}" & a=$!
	if [ -n "${HUB_ONLY:-}" ]; then wait $a; echo "hub up"; exit; fi
	spoke s1 6572 & b=$!
	spoke s2 6573 & c=$!
	wait $a; wait $b; wait $c
	echo "clusters up: hub s1 s2"
	;;
spire)
	kc hub create namespace spire-mgmt >/dev/null 2>&1 || true
	export KUBECONFIG="$OUT/hub.yaml"
	repo=https://spiffe.github.io/helm-charts-hardened
	helm upgrade --install spire-crds spire-crds -n spire-mgmt --repo $repo --version 0.6.1 >/dev/null
	cat >"$OUT/values.yaml" <<EOT
global:
  spire:
    trustDomain: $TD
    clusterName: hub1
    jwtIssuer: $ISSUER
    recommendations: {enabled: true}
    namespaces: {create: true}
    caSubject: {country: IE, organization: spiregw, commonName: $TD}
spire-server:
  controllerManager:
    identities:
      clusterSPIFFEIDs:
        default: {enabled: false}
        test-keys: {enabled: false}
spiffe-oidc-discovery-provider:
  config: {jwtDomain: $HOST, setKeyUse: ${KEY_USE:-false}}
  tls:
    spire: {enabled: false}
    externalSecret: {enabled: true, secretName: oidc-tls}
EOT
	# The chart makes the namespace the certificate goes in, so the Secret follows the release and the pod waits for it.
	helm upgrade --install spire spire -n spire-mgmt --repo $repo --version "$CHART" -f "$OUT/values.yaml" >/dev/null
	ns=$(kc hub get deploy -A -o json | jq -r '.items[]|select(.metadata.name|test("oidc-discovery-provider"))|.metadata.namespace')
	kc hub create secret tls oidc-tls -n "$ns" --cert "$OUT/tls.crt" --key "$OUT/tls.key" --dry-run=client -o yaml | kc hub apply -f - >/dev/null
	kc hub get svc -n "$ns" spire-spiffe-oidc-discovery-provider -o json | jq '{apiVersion,kind,metadata:{name:"oidc-nodeport",namespace:.metadata.namespace},
		spec:{type:"NodePort",selector:.spec.selector,ports:[.spec.ports[]|select(.port==443)|{port,targetPort,nodePort:30443}]}}' | kc hub apply -f - >/dev/null
	kc hub rollout status -n spire-server statefulset/spire-server --timeout 240s >/dev/null
	kc hub rollout status -n spire-system daemonset/spire-agent --timeout 180s >/dev/null &
	kc hub rollout status -n "$ns" deploy/spire-spiffe-oidc-discovery-provider --timeout 180s >/dev/null &
	wait
	kc hub get pods -A | grep -E 'spire|kubevela'
	;;
workloads)
	# The pods checks.py, failures.py and revocation.py mint from (needs the spiregw/agent-shell:dev image)
	kc hub apply -f "$here/workloads.yaml" >/dev/null
	kc hub wait -n kubevela pod --all --for=condition=Ready --timeout 180s >/dev/null
	;;
gateway)
	k3d image import -c spiregw-hub spiregw/cluster-gateway:dev spiregw/provider:dev >"$OUT/import.log" 2>&1
	kc hub create namespace vela-system >/dev/null 2>&1 || true
	helm --kubeconfig "$OUT/hub.yaml" upgrade --install cluster-gateway "$CG/charts/cluster-gateway" -n vela-system \
		--set image=spiregw/cluster-gateway --set tag=dev --set secretNamespace=vela-system --set createSecretNamespace=false \
		--set featureGate.clusterCredentialProviders=true >/dev/null
	example provider.yaml - | kc hub apply -f - >/dev/null
	for s in s1 s2; do
		ca=$(awk '/certificate-authority-data/{print $2}' "$OUT/$s.yaml")
		example cluster-secret.yaml $s | sed -e "s#https://$s.example.com:6443#https://k3d-spiregw-$s-server-0:6443#" \
			-e "s#\"caData\":\"[^\"]*\"#\"caData\":\"$ca\"#" | kc hub apply -f - >/dev/null
	done
	kc hub rollout status -n vela-system deploy/gateway-deployment --timeout 90s
	kc hub rollout status -n vela-system deploy/credential-provider-spire --timeout 90s
	kc hub wait --for=condition=Available apiservice/v1alpha1.cluster.core.oam.dev --timeout 60s
	;;
down)
	for c in hub s1 s2; do k3d cluster delete "spiregw-$c" >/dev/null 2>&1 & done
	wait
	docker network rm "$NET" >/dev/null 2>&1 || true
	echo "down"
	;;
*)
	sed -n 2,8p "$0"
	exit 2
	;;
esac
```

</details>

<details>
<summary>What is checked (e2e.py)</summary>

```python
#!/usr/bin/env python3
"""cluster-gateway with the spire provider, end to end: requests go through the ClusterGateway proxy.
Expects tokens that live JWT_TTL seconds (100). `e2e.py down` runs the SPIRE outage part."""
import base64, json, os, re, subprocess, sys, time, urllib.error, urllib.request
from concurrent.futures import ThreadPoolExecutor

OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "run224")
TTL = int(os.environ.get("JWT_TTL", "100"))
T0 = time.time()
BASE = "/apis/cluster.core.oam.dev/v1alpha1/clustergateways/{}/proxy"
bad = 0


def kc(cluster, *args, input=None):
    return subprocess.run(["kubectl", "--kubeconfig", f"{OUT}/{cluster}.yaml", *args], input=input, capture_output=True, text=True, timeout=60)


def get(gw, path="/api/v1/namespaces/default/pods"):
    r = kc("hub", "get", "--raw", BASE.format(gw) + path)
    return (True, "") if r.returncode == 0 else (False, r.stderr.strip()[-330:])


def whoami(gw):
    r = kc("hub", "create", "--raw", BASE.format(gw) + "/apis/authentication.k8s.io/v1/selfsubjectreviews", "-f", "-",
           input=json.dumps({"apiVersion": "authentication.k8s.io/v1", "kind": "SelfSubjectReview"}))
    return json.loads(r.stdout)["status"]["userInfo"]["username"] if r.returncode == 0 else r.stderr.strip()[-200:]


def config(name):
    return json.loads(base64.b64decode(json.loads(kc("hub", "get", "secret", "-n", "vela-system", name, "-o", "json").stdout)["data"]["provider-config"]))


def secret(name, cfg):
    s = {"apiVersion": "v1", "kind": "Secret", "metadata": {"name": name, "namespace": "vela-system", "labels": {
        "cluster.core.oam.dev/cluster-credential-type": "Provider", "cluster.core.oam.dev/cluster-endpoint-type": "Const"}},
        "stringData": {"provider": "spire", "provider-config": json.dumps(cfg)}}
    r = kc("hub", "apply", "-f", "-", input=json.dumps(s))
    assert r.returncode == 0, r.stderr


def check(name, ok, detail=""):
    global bad
    bad += not ok
    print("ok  " if ok else "FAIL", name, "->", detail, flush=True)


def stream(seconds):
    n, errs, end = 0, [], time.time() + seconds
    while time.time() < end:
        ok, err = get("s1")
        n += 1
        if not ok:
            errs.append((round(time.time() - T0), err))
        time.sleep(0.5)
    return n, errs


def main():
    s1, s2 = config("s1"), config("s2")
    secret("impostor", s2)
    secret("chooser", {**s1, "audience": "kubevela:hub1:s2"})
    secret("noca", {"endpoint": s1["endpoint"]})
    secret("wrongca", {**s1, "caData": s2["caData"]})
    time.sleep(1)
    with ThreadPoolExecutor(10) as ex:
        st = ex.submit(stream, TTL * 1.2)
        who = {g: ex.submit(whoami, g) for g in ("s1", "s2")}
        ref = {g: ex.submit(get, g) for g in ("impostor", "chooser", "noca", "wrongca")}
        sec = ex.submit(get, "s1", "/api/v1/namespaces/kube-system/secrets")
        for g, f in who.items():
            check(f"{g} through the gateway", f.result() == "kubevela:hub:hub1:bridge", f.result())
        for g, want, what in (("impostor", "nauthorized", "Secret 'impostor' pointing at s2"), ("chooser", "config: Invalid value", "Secret choosing its own audience"),
                              ("noca", "caData", "Secret without a CA"), ("wrongca", "certificate|CAMismatch", "Secret with the wrong CA")):
            ok, err = ref[g].result()
            check(what, not ok and bool(re.search(want, err)), err)
        check("hub reading kube-system Secrets on s1", "forbidden" in sec.result()[1], sec.result()[1])
        n, errs = st.result()
        check(f"requests past the token's lifetime ({TTL}s)", not errs, f"{n} requests in {TTL * 1.2:.0f}s, {len(errs)} failed {errs[:3]}")
    mounts = {d: [v.get("csi", {}).get("driver") for v in json.loads(kc("hub", "get", "deploy", "-n", "vela-system", d, "-o", "json").stdout)["spec"]["template"]["spec"].get("volumes", [])]
              for d in ("gateway-deployment", "credential-provider-spire")}
    check("Workload API mounted in the provider only", "csi.spiffe.io" not in mounts["gateway-deployment"] and "csi.spiffe.io" in mounts["credential-provider-spire"], mounts)
    api = kc("hub", "get", "clustergateway", "s1", "-o", "json").stdout + kc("hub", "get", "secret", "-n", "vela-system", "s1", "cluster-credential-provider-spire", "-o", "json").stdout
    logs = "".join(kc("hub", "logs", "-n", "vela-system", "-l", "app=" + a, "--tail=-1").stdout for a in ("gateway", "credential-provider-spire"))
    check("no token in the API, the Secrets or the logs", len(logs) > 0 and "clustergateway" in api.lower() and not re.search(r"eyJ[\w-]{20,}\.", api + logs), f"{len(logs)} bytes of logs")
    for n in ("impostor", "chooser", "noca", "wrongca"):
        kc("hub", "delete", "secret", "-n", "vela-system", n)


def down():
    """Asks through kubectl proxy: kubectl itself retries a 503 that carries Retry-After for a minute."""
    px = subprocess.Popen(["kubectl", "--kubeconfig", f"{OUT}/hub.yaml", "proxy", "--port=18099"], stdout=subprocess.DEVNULL)

    def ask():
        try:
            with urllib.request.urlopen("http://127.0.0.1:18099" + BASE.format("s1") + "/api/v1/namespaces/default/pods", timeout=20):
                return True, ""
        except urllib.error.HTTPError as e:
            return False, f"{e.code} {json.loads(e.read()).get('message')}"
        except OSError as e:
            return False, str(e)

    def until(want, limit):
        t = time.time()
        while ask()[0] != want and time.time() - t < limit:
            time.sleep(1)
        return time.time() - t

    try:
        time.sleep(1)
        until(True, 60)
        check("s1 before the outage", *ask())
        kc("hub", "scale", "-n", "spire-server", "statefulset/spire-server", "--replicas=0")
        held = until(False, TTL * 1.5)
        ok, err = ask()
        check("SPIRE down: refused once the held token is used up, naming SPIRE", not ok and "SVID" in err, f"answered for {held:.0f}s, then: {err}")
        kc("hub", "scale", "-n", "spire-server", "statefulset/spire-server", "--replicas=1")
        took = until(True, 120)
        check("s1 back once spire-server is", *ask()[:1], f"{took:.0f}s after scaling it up")
    finally:
        px.terminate()


down() if sys.argv[1:] == ["down"] else main()
print("all as expected" if not bad else f"{bad} FAILED")
sys.exit(bad)
```

</details>

What it prints:

`e2e.txt`

```text
ok   s1 through the gateway -> kubevela:hub:hub1:bridge
ok   s2 through the gateway -> kubevela:hub:hub1:bridge
ok   Secret 'impostor' pointing at s2 -> error: You must be logged in to the server (Unauthorized)
ok   Secret choosing its own audience -> Error from server (ServiceUnavailable): ConfigInvalid: provider spire: provider-config of cluster chooser does not match the provider's schema: config: Invalid value
ok   Secret without a CA -> Error from server (ServiceUnavailable): ConfigInvalid: provider spire: provider-config of cluster noca does not match the provider's schema: config.caData: Required value
ok   Secret with the wrong CA -> Error from server (ServiceUnavailable): CAMismatch: provider spire: the certificate of cluster wrongca at https://k3d-spiregw-s1-server-0:6443 does not verify against the CA bundle the provider returns
ok   hub reading kube-system Secrets on s1 -> Error from server (Forbidden): secrets is forbidden: User "kubevela:hub:hub1:bridge" cannot list resource "secrets" in API group "" in the namespace "kube-system"
ok   requests past the token's lifetime (100s) -> 159 requests in 120s, 0 failed []
ok   Workload API mounted in the provider only -> {'gateway-deployment': [None, None, None], 'credential-provider-spire': ['csi.spiffe.io']}
ok   no token in the API, the Secrets or the logs -> 6056 bytes of logs
all as expected
```

And with SPIRE stopped:

`down.txt`

```text
ok   s1 before the outage -> 
ok   SPIRE down: refused once the held token is used up, naming SPIRE -> answered for 45s, then: 503 ProviderUnavailable: provider spire: GetCredential: Unavailable: fetching a JWT-SVID: the SPIRE agent did not answer within 8s
ok   s1 back once spire-server is -> 22s after scaling it up
all as expected
```

The script's `workloads` command belongs to an earlier trial of SPIRE alone and is not needed. The flags and the third volume, `serving-cert`, are in [the gateway's chart](#the-gateways-deployment). The gateway's pod names two Secrets, `proxy-client` and `proxy-server-ca`, that nothing here makes. It starts all the same, since no container mounts them: the kubelet passes over a volume nobody mounts.

Three things it depends on, each of which cost time to find:

- **The certificate of the discovery endpoint** is from a CA made for the run, and given to each managed cluster in `certificateAuthority`. With the chart's own, clusters lose the issuer within a day.
- **The issuer's name has to resolve on both sides.** Here it is the hub's node on the shared Docker network.
- **kubectl retries a `503` with `Retry-After` by itself**, for a minute. A check for an outage has to ask through `kubectl proxy` with another client, or it sees nothing.

### A cluster made again (follow-on)

The same, with a vCluster (chart 0.38.1) that is uninstalled, its volume and Secrets deleted, and installed again:

| | Time until the hub is let in again |
| --- | --- |
| #224 as it is (the script gives up at 200 seconds, so raise its limit to see this) | 381 seconds |
| With the follow-on | 3 seconds |

It runs from `proof/`, with the follow-on's branch in `../refresh-on-401` and the provider in `../vcluster-auth-provider`, after `HUB_ONLY=1 OUT=runvc ./proof.sh clusters`. The images are `spiregw/cluster-gateway:dev`, from that branch, and `credential-provider-vcluster:e2e`, from the provider's `make e2e-image`.

<details>
<summary>The script (refused.sh)</summary>

```bash
#!/usr/bin/env bash
# A virtual cluster wiped and made again under a cluster-gateway that asks for a new credential after a 401.
# Needs `HUB_ONLY=1 OUT=runvc proof.sh clusters` and the images spiregw/cluster-gateway:dev and
# credential-provider-vcluster:e2e, both built from the branch under test.
set -euo pipefail
cd "$(dirname "$0")"; OUT=$PWD/runvc; export KUBECONFIG=$OUT/hub.yaml; X=../vcluster-auth-provider
P=/apis/cluster.core.oam.dev/v1alpha1/clustergateways/alpha/proxy
vc() { helm install alpha vcluster --repo https://charts.loft.sh --version 0.38.1 -n vcluster-alpha -f "$OUT/alpha.yaml" >/dev/null; kubectl rollout status -n vcluster-alpha statefulset/alpha --timeout 240s >/dev/null; }
k3d image import -c spiregw-hub credential-provider-vcluster:e2e spiregw/cluster-gateway:dev >"$OUT/import.log" 2>&1
kubectl create ns vela-system >/dev/null; kubectl create ns vcluster-alpha >/dev/null
sed "s/team-a/alpha/g" $X/examples/vcluster-values.yaml >"$OUT/alpha.yaml"
helm install cluster-gateway ../refresh-on-401/charts/cluster-gateway -n vela-system --set image=spiregw/cluster-gateway --set tag=dev \
	--set secretNamespace=vela-system --set createSecretNamespace=false --set featureGate.clusterCredentialProviders=true >/dev/null
SA=$(kubectl get deploy -n vela-system gateway-deployment -o jsonpath='{.spec.template.spec.serviceAccountName}')
helm install credential-provider-vcluster $X/charts/credential-provider-vcluster -n vela-system --set image.repository=credential-provider-vcluster --set image.tag=e2e --set gateway.serviceAccount="$SA" >/dev/null
sed "s/team-a/alpha/g" $X/examples/host-rbac.yaml | kubectl apply -f - >/dev/null; sed "s/team-a/alpha/g" $X/examples/cluster-secret.yaml | kubectl apply -f - >/dev/null
vc; for d in credential-provider-vcluster gateway-deployment; do kubectl rollout status -n vela-system deploy/$d --timeout 120s >/dev/null; done
kubectl wait --for=condition=Available apiservice/v1alpha1.cluster.core.oam.dev --timeout 60s >/dev/null
for _ in $(seq 20); do kubectl get --raw $P/api/v1/namespaces >/dev/null 2>&1 && break; sleep 1; done; echo "before: $(kubectl get --raw $P/api/v1/namespaces | cut -c1-40)"
helm uninstall alpha -n vcluster-alpha --wait >/dev/null; kubectl delete pvc -n vcluster-alpha --all --wait >/dev/null; kubectl delete secret -n vcluster-alpha --all >/dev/null
vc; t=$(date +%s); echo "wiped and made again"
# curl rather than kubectl, whose client retries a 503 with Retry-After by itself
kubectl proxy --port 18099 >/dev/null & pf=$!; trap 'kill $pf' EXIT; sleep 1
last=
while :; do
	r=$(curl -s -m 15 -w ' [%{http_code}]' "http://127.0.0.1:18099$P/api/v1/namespaces" | tr -d '\n '); m=$(sed -E 's/.*"message":"([^"]*)".*(\[[0-9]+\])$/\2 \1/' <<<"$r" | cut -c1-200)
	case $r in *'[200]') echo "+$(($(date +%s) - t))s 200"; break ;; esac
	[ "$m" = "$last" ] || echo "+$(($(date +%s) - t))s $m"; last=$m
	[ $(($(date +%s) - t)) -lt 200 ] || { echo "gave up"; exit 1; }
	sleep 0.5
done
kubectl create --raw $P/api/v1/namespaces/default/configmaps -f - <<<'{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"x"}}' | cut -c1-60; echo
kubectl logs -n vela-system deploy/credential-provider-vcluster --all-pods=true --tail=-1 | grep GetCredential | cut -c1-260 | cut -d' ' -f2-
echo "tokens in logs: $( (kubectl logs -n vela-system deploy/credential-provider-vcluster --all-pods=true --tail=-1; kubectl logs -n vela-system deploy/gateway-deployment --tail=-1) | grep -cE 'eyJ[A-Za-z0-9_-]{20,}\.' || true)"
```

</details>

### To do on a real cloud

| Cloud | What only it can answer |
| --- | --- |
| EKS | A hub token from Kubernetes, then from SPIRE, through STS into a cluster. IRSA on a hub that is on EKS. Access entries. Roles across accounts |
| GKE | That an API server takes a token with only `userinfo.email`, that RBAC sees the account's email, and that the grants are enough |
| AKS | That Entra ID takes SPIRE's token, that RBAC sees the object ID, and the codes of a federated credential that does not match |
| ACK | That RAM takes SPIRE's token by its CA's fingerprint, that a role trusts only its own account's identity provider, and that a token stays under 4096 bytes |

## Where it meets other work

| | How |
| --- | --- |
| [KEP-2.1](../../2.1-core-api/README.md) to [2.4](../../2.4-dispatchers/README.md), dispatch | vela-core's requests go through cluster-gateway and do not know which kind of credential a cluster has. Signing is separate, and is in [the README](../README.md#dispatch-integrity-hub-signing) |
| `--dispatch-only` | The narrow identity is a ServiceAccount's token today. It could be [a provider's](03-protecting-the-gateway.md#bringing-it-together-a-narrow-identity-from-a-provider) |
| `SpokeCluster`, [#7918](https://github.com/kubevela/kubevela/pull/7918) | A way to write the cluster's Secret: it names a provider and its config, and makes the Secret in this contract's form. Nothing here needs it |
| The gateway's Go API | KubeVela imports `pkg/apis/cluster/v1alpha1` and `pkg/config`. Neither may import the resolver |
| `vela cluster join` | Writes Secrets with a stored credential, as before. There is no `vela` command for a provider yet: apply the Secret, or a `SpokeCluster` |
| `vela cluster list` | Lists these clusters like any other, with `Provider` as their credential type and `Const` where the endpoint goes, since the Secret has none to show |
| VelaUX | The [prototype](01-credential-providers.md#errors) shows a cluster's provider, its settings and what is wrong with it, from `status.cloud` and the reasons. No release has it |

## Decisions

| Chosen | Not chosen, and why |
| --- | --- |
| A gRPC service per provider | A binary the gateway runs, as `kubectl` does: that is code from outside in the pod with every credential |
| Providers as separate pods | A sidecar of the gateway, over a Unix socket: then every provider's cloud identity is in the gateway's pod, and a new provider restarts it. Built first, and dropped |
| The gateway asks | Providers that write credentials into Secrets: they would be stored again |
| Every provider pod serves | Only the leader serves: an outage at each change of leader |
| JWT-SVIDs | X.509-SVIDs: the cluster would have to take SPIRE's CA as a client CA, and with it anyone that CA signs |
| The audience is made from the cluster's name | An audience in the config: whoever writes a Secret could have a token for another cluster |
| A config that is JSON with a published schema | A CRD for each provider: installed before the provider, and needed on every hub |
| Any token file as the hub's identity | SPIRE code in each provider. `spiffe-helper` does it, and Kubernetes' own tokens then work too |
| One identity for each cluster on GKE and AKS | One for the hub: a cluster could use the token it is sent on every other one |
| `vcluster` as a provider | A stored kubeconfig: it dies with the virtual cluster |
| Ask again after a `401`, and have the client retry | Replay in the gateway: the body is gone, and an upgrade cannot be replayed |
| Send the hash of what was refused | A "skip your cache" flag: ten callers would make ten credentials, and the second pod would throw away what the first just made |

## Open

- **`helm rollback` of the gateway** past the release that verifies its certificate breaks its API until `caBundle` is cleared by hand.
- **Importers of `pkg/config`** cannot build with the SDK module until it is tagged.
- **The SDK's tests are not in cluster-gateway's CI**, being another module. They have to be added to it.
- **`ClusterProxy` endpoints** do not work with a provider. A cluster with no way in needs one that does.
- **Two providers for one cluster**, for a move from one to the other with no gap. Now it is an edit of one Secret, and the next request uses the new one.
- **Metrics.** The gateway logs failures and counts nothing.
- **A page to try it on.** The life of a credential, with a clock to move and a provider to stop, would show stale use, backoff and refusal better than the state diagram does. Not made.

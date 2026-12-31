# Protecting the Gateway

**Parent:** [KEP-2.5: Cluster Credentials & Signed Dispatch](../README.md)

cluster-gateway is the one pod that can act on every managed cluster. This page is what keeps others out of it, and what limits the damage if they get in.

## Four rings

```mermaid
flowchart LR
    C["A caller"] --> R1["1. Who may call it"] --> R2["2. What it runs as"] --> R3["3. What it holds"] --> R4["4. What a managed cluster<br/>accepts from it"] --> M["Managed cluster"]
```

| Ring | Controls |
| --- | --- |
| 1. Who may call it | The hub API server's authentication, and RBAC on `clustergateways/proxy` |
| 2. What it runs as | Its own ServiceAccount, non-root, no shell, a signed image, no commands from Secrets, nodes of its own |
| 3. What it holds | Credential providers: minutes, in memory, nothing stored |
| 4. What a managed cluster accepts | `--dispatch-only`: signed Components and nothing else |

No ring does the work of another. Providers do nothing about a caller with too much RBAC, and a hardened image does nothing about a stolen kubeconfig.

## How it could be taken over, and what stops each way

```mermaid
flowchart LR
    A1["Break out of a container<br/>on the same node"] --> T["Read the gateway's or<br/>vela-core's token"]
    A2["Write a cluster Secret<br/>that names a command"] --> X["Code running<br/>in the gateway"]
    A3["Swap or tamper with<br/>the image"] --> X
    A4["A flaw in the gateway"] --> X
    A5["Read Secrets in<br/>vela-system"] --> C["Every stored credential"]
    T --> C
    X --> C
    X --> M["Act on managed clusters<br/>while inside"]
    C --> L["Act on managed clusters<br/>from anywhere, for as long<br/>as the credential lives"]

    B1{{"Nodes of its own"}} -. stops .-> A1
    B2{{"ExecCredentials off"}} -. stops .-> A2
    B3{{"Signed image,<br/>checked at admission"}} -. stops .-> A3
    B4{{"Non-root, read-only,<br/>no shell"}} -. slows .-> X
    B5{{"Own ServiceAccount"}} -. shrinks .-> T
    B6{{"Credential providers"}} -. empties .-> C
    B7{{"--dispatch-only"}} -. bounds .-> M

    classDef ctl fill:#e6f4ea,stroke:#137333,color:#0b3d1e
    classDef bad fill:#fce8e6,stroke:#c5221f,color:#5c1310
    class B1,B2,B3,B4,B5,B6,B7 ctl
    class C,L,M bad
```

| If this happens | Today, as installed | With everything here |
| --- | --- | --- |
| Someone reads the Secrets in `vela-system` | Every managed cluster, until each credential is changed by hand | Names, addresses and role ARNs |
| A node running team workloads is taken over | vela-core's or the gateway's token, if either runs there | Neither runs there |
| Someone can write a cluster Secret | A command of their choice, in the gateway | A cluster of their own making, and tokens for the name they wrote |
| Code runs in the gateway | Root in the container, vela-core's `cluster-admin` on the hub, every credential | The gateway's narrow rights on the hub, credentials for minutes, and signed Components only on dispatch-only clusters |
| Someone copies a credential out | Works from anywhere, often for years | 10 to 15 minutes for most providers, 60 to 90 on AKS |
| vela-core or the hub is taken over | Everything | Everything vela-core can sign or apply. **Not covered** |

## Who may call it

cluster-gateway is an aggregated API of the hub. Nothing talks to it as itself: the API server authenticates the caller and passes on who it is, and RBAC on `clustergateways/proxy` decides.

```mermaid
flowchart LR
    V["vela-core"] --> K
    U["VelaUX, vela CLI,<br/>kubectl"] --> K
    K["Hub API server<br/>authenticates"] --> Q{"RBAC: may this user use<br/>clustergateways/proxy?"}
    Q -->|no| N["403. No credential is made"]
    Q -->|yes| G["cluster-gateway"]
    G --> I{"Authentication on?"}
    I -->|yes| S1["Managed cluster sees<br/>the user, impersonated"]
    I -->|no| S2["Managed cluster sees<br/>the hub"]
```

**Can the gateway be made to forward for vela-core alone?** RBAC does that already where nobody else holds the verb. But it protects the gateway from callers, not a cluster from the gateway: whoever has the gateway's process makes that decision themselves.

**Could vela-core give it a key, so that only vela-core's requests work?** Not a key the gateway holds, since taking the gateway takes the key. The check has to be on the far side. vela-core signs, and the managed cluster verifies, with the gateway carrying what it cannot forge. That is dispatch signing, and [`--dispatch-only`](../README.md#a-compromised-cluster-gateway) is what makes it hold against the gateway too.

## A ServiceAccount of its own

cluster-gateway shares vela-core's ServiceAccount, which is bound to `cluster-admin` unless authentication is on. It needs very little of that:

| Needs | Scope |
| --- | --- |
| Read Secrets | Its own namespace |
| Read namespaces, admission configuration, OCM `ManagedClusters` | Cluster |
| Create a token of itself, to call providers | Its own name only |
| Update its serving certificate and its `APIService`'s CA, if it manages them | Those two objects, by name |

It is in [kubevela #7918](https://github.com/kubevela/kubevela/pull/7918). It stands on its own and is worth splitting out, so that it can be backported. Providers depend on it: each allows one caller, and a caller shared with vela-core is two.

## A container with nothing to use

| | Now | After |
| --- | --- | --- |
| User | root | 65532 |
| Root filesystem | Writable | Read-only |
| Capabilities, privilege escalation | Defaults | None |
| In the image | Alpine, with a shell and a package manager | The binary and a CA bundle |
| Signature | None | cosign, keyless, by digest |
| Provenance | None | SLSA, on release tags |

![The released image starts a shell as root with apk; the hardened one has no shell and runs as 65532](images/gateway-image.png)

*The released v1.10.0 image, and the one built from #244.*

The chart's half is [kubevela #8099](https://github.com/kubevela/kubevela/pull/8099) and the image's is [cluster-gateway #244](https://github.com/oam-dev/cluster-gateway/pull/244). Either works without the other.

**A signature is worth nothing until something checks it.** A swapped image tag is only refused by an admission controller on the hub:

```mermaid
flowchart LR
    B["Release workflow"] -->|"push, by digest"| R[("Registry")]
    B -->|"sign as this workflow"| R
    R --> P["Pod created on the hub"]
    P --> C{"Policy controller:<br/>signed by the release workflow<br/>of oam-dev/cluster-gateway?"}
    C -->|yes| OK["Runs, pinned to the digest"]
    C -->|no| NO["Refused"]
```

KubeVela installs no such policy. vela-core's images are signed the same way, so one policy covers both, and the documentation should carry it.

## Commands in cluster Secrets

A cluster Secret of type `Dynamic` names a command, which the gateway runs to get a credential. Whoever can write a Secret in its namespace so runs code as the gateway. [cluster-gateway #242](https://github.com/oam-dev/cluster-gateway/pull/242) puts that behind the feature gate `ExecCredentials`, off by default.

| | Off (default) | On |
| --- | --- | --- |
| Listing the cluster | As before | As before |
| A request to it | Refused, saying which gate to turn on. The command never runs | As before |

**It breaks anyone using `Dynamic` clusters**, and they should move to a provider. Clusters joined by `vela cluster join` are not affected. KubeVela's chart needs a value for the gate when it takes that gateway release. A command that is a shell script also stops working on the image above, which has no shell.

## Nodes of its own

Root on a node can read the token of every pod there. On the hub, the pods that matter are vela-core and cluster-gateway:

```mermaid
flowchart TB
    subgraph KN["KubeVela nodes: tainted NoExecute"]
        VC["vela-core"]
        GW["cluster-gateway"]
        PR["credential providers"]
    end
    subgraph TN["Team nodes"]
        T1["Team pod"]
        T2["Taken-over pod"]
    end
    T2 -->|"breaks out"| TN2["Finds team tokens only"]
    T1 -. "tolerates the taint,<br/>or names the node" .-> P{{"ValidatingAdmissionPolicy"}}
    P -->|refused| X["Never lands on a KubeVela node"]
    APP["Application in a team namespace<br/>placing a DaemonSet in kube-system"] -.-> P2{{"Second policy"}}
    P2 -->|refused| X
```

A taint alone does not do it, since anyone who can write a pod can tolerate it, and an Application can write one. [The operator page](https://github.com/kubevela/kubevela.github.io/pull/1596) has both policies, tested. Credential providers belong on these nodes as well: each holds the hub's identity.

## If the gateway is compromised anyway

It can ask a provider for a credential for any cluster, because it is the allowed caller. What it cannot do is leave with something that lasts. To get it out:

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Suspected
    Suspected --> Cut: delete the provider registrations,<br/>scale the gateway to zero
    Cut --> Expired: wait out the longest credential<br/>(15 min, 90 on AKS)
    Cut --> Rotated: change every stored credential,<br/>on the cluster and on the hub
    Expired --> Checked: look for RBAC, webhooks and<br/>workloads nobody recognises
    Rotated --> Checked
    Checked --> Restored: redeploy, by digest,<br/>and register again
    Restored --> [*]
```

With providers only, the middle step is a wait. With stored credentials it is work on every cluster, which is the case for finishing the move.

On a cluster joined `--dispatch-only` it is less still: the gateway could only ever deliver Components it cannot sign, and report a status that would not verify.

## Bringing it together: a narrow identity from a provider

> **Proposed. Not built.**

`--dispatch-only` gives the hub a long-lived ServiceAccount token, which [rotation does not cover](../README.md#a-compromised-cluster-gateway). A provider can give the same narrow rights without one:

```mermaid
flowchart LR
    P["Provider"] -->|"minutes-long credential"| G["cluster-gateway"]
    G -->|"user: the hub's dispatch identity"| S["Managed cluster"]
    subgraph S["Managed cluster"]
        RB["RBAC of vela-dispatch:<br/>Components, payload Secrets"]
        AP["Its admission policy"]
        AG["vela-agent verifies<br/>vela-core's signature"]
        RB --> AP --> AG
    end
```

The RBAC, the admission policy and vela-agent's list of producers name one ServiceAccount today. Each would take the user the provider signs in as (`kubevela:hub:hub1:bridge` with `spire`). The gateway then holds a credential that is short-lived **and** can do nothing but deliver what vela-core signed.

## The settings in full

What to build for each control, exactly.

### ServiceAccount

The Role and ClusterRole are [in the contract's reference](04-contract-reference.md#rbac). In KubeVela's chart the ServiceAccount is a new one, `<release>-cluster-gateway`, used by the gateway's Deployment in place of `kubevela.serviceAccountName`. That chart needs all of those rules added, the binding in `kube-system` among them: vela-core's `cluster-admin` has covered them so far. A provider's `--allowed-caller`, or its chart's `gateway.serviceAccount`, has to name it.

### Image

<details>
<summary>The image (cmd/apiserver/Dockerfile)</summary>

```dockerfile
# Build the manager binary
FROM golang:1.27.3-alpine@sha256:fa3d596898d9f126af7c01d14ee7597bab3f39cccf392ef36b69fe77cd681f18 AS builder
ARG OS
ARG ARCH

WORKDIR /workspace
# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum
# cache deps before building and copying source so that we don't need to re-download as much
# and so that source changes don't invalidate our downloaded layer
RUN go mod download

# Copy the go source
COPY cmd/ cmd/
COPY pkg/ pkg/
COPY hack/ hack/

ARG API_GROUP_NAME=cluster.core.oam.dev

# Build
RUN CGO_ENABLED=0 \
    GOOS=${OS} \
    GOARCH=${ARCH} \
    go build \
        -ldflags="-X 'github.com/oam-dev/cluster-gateway/pkg/config.MetaApiGroupName=${API_GROUP_NAME}'" \
        -o apiserver \
        cmd/apiserver/main.go

RUN CGO_ENABLED=0 \
    GOOS=${OS} \
    GOARCH=${ARCH} \
    go build \
        -o patch \
        hack/patch/main.go

# Only its CA bundle is used, and that is what the gateway trusts when it connects to managed
# clusters. Pinned by digest, so a rebuild mustn't pick up whatever alpine:3 is that day: 3.24.4,
# ca-certificates-bundle 20261020-r0 (the eMudhra CA fix).
FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf AS certs

# No shell or package manager. SSL_CERT_FILE in this base names the bundle copied below.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /workspace/apiserver /
COPY --from=builder /workspace/patch /

# Without --tls-cert-file the gateway writes a self-signed certificate under its working
# directory, so that must be one any user can write to: OpenShift picks its own.
WORKDIR /tmp
USER 65532:65532

ENTRYPOINT ["/apiserver"]
```

</details>

(The comment above the certificate stage predates this check and overstates it: see the note on the CA bundle below.)

| | |
| --- | --- |
| Signed by | cosign v2.5.0, keyless, in the job that pushed it, for `docker.io/oamdev/cluster-gateway` and `ghcr.io/oam-dev/cluster-gateway`, **by digest** |
| Needs | `id-token: write` on that job |
| Provenance | `slsa-framework/slsa-github-generator` `generator_container_slsa3.yml@v2.1.0`, on `v*` tags. Named by its tag, not a commit: it checks its own version |
| Certificate identity to check for | `https://github.com/oam-dev/cluster-gateway/.github/workflows/build-image.yml@refs/tags/<tag>`, issuer `https://token.actions.githubusercontent.com` |

- **`WORKDIR /tmp`.** Without a certificate given, the API server writes a self-signed one under its working directory, and OpenShift runs the container as a user of its own choosing.
- **The CA bundle is copied in by digest**, so that a rebuild does not change whom the gateway trusts. It is used where nothing else names a CA, such as an OIDC or webhook endpoint. A managed cluster's CA is always its own.
- **With #224**, whose module is replaced by a local path, it also needs `COPY credential-providers/go.mod credential-providers/go.sum credential-providers/` before `go mod download`, and `COPY credential-providers/ credential-providers/` before the build.

### Security context, in KubeVela's chart

```yaml
multicluster:
  clusterGateway:
    podSecurityContext:
      runAsNonRoot: true
      runAsUser: 65532
      runAsGroup: 65532
      seccompProfile:
        type: RuntimeDefault
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities:
        drop: ["ALL"]
```

In `charts/vela-core/templates/cluster-gateway/cluster-gateway.yaml` these are laid over the chart-wide ones, which fill in what they leave out:

```yaml
securityContext:
{{- toYaml (merge (dict) (.Values.multicluster.clusterGateway.podSecurityContext | default dict) (.Values.podSecurityContext | default dict)) | nindent 8 }}
```

- With `secureTLS.enabled` off, the gateway writes a certificate at start. It gets `--cert-dir=/var/run/cluster-gateway` and an `emptyDir` there, since the root filesystem is read-only.
- **`helm upgrade --reuse-values` keeps the old, empty context.** The new defaults come in with `--reset-then-reuse-values`.
- **OpenShift's `restricted` SCC refuses a fixed user.** Set `runAsUser` and `runAsGroup` to null there.

### `ExecCredentials`

```go
// errExecCredentialsDisabled refuses a Dynamic credential while the ExecCredentials feature gate is off.
var errExecCredentialsDisabled = errors.New("the credential type Dynamic runs a command in cluster-gateway and is disabled; " +
	"enable it with --feature-gates=ExecCredentials=true")
```

It is returned from `buildCredential`, only where a credential was asked for, so `get` and `list` go on working. `Connect` passes it on as it is, where any other error there becomes `no such cluster <name>`. It is a plain error, so the caller gets a `500` with that text. In `Connect` as #224 leaves it, the check goes beside the one for `providerError`:

```go
if errors.Is(err, errExecCredentialsDisabled) {
	return nil, err
}
```
 The gateway's chart has `featureGate.execCredentials` (default `false`).


KubeVela's chart needs `multicluster.clusterGateway.featureGates.execCredentials`, default `false`, in the change that takes the new gateway. **It passes the gate only when the value is true:** v1.10.0, which KubeVela pins now, does not know the gate and does not start with one it does not know.

### Nodes

Kubernetes 1.30 or later, for `ValidatingAdmissionPolicy`, with `legacy.crossNamespaceWrites` off in KubeVela 1.12, as it is by default.

```shell
kubectl label node <node> node-restriction.kubernetes.io/kubevela=true
kubectl taint node <node> platform.example.com/kubevela=true:NoExecute
```

```yaml
# values of vela-core's chart: for vela-core, cluster-gateway and the definitions' Job
nodeSelector:
  node-restriction.kubernetes.io/kubevela: "true"
tolerations:
  - key: platform.example.com/kubevela
    operator: Exists
    effect: NoExecute
```

- **The label's prefix.** A node may not put a label under `node-restriction.kubernetes.io/` on itself, so one that is taken over cannot attract KubeVela's pods.
- **`NoExecute`.** A pod with `spec.nodeName` never meets the scheduler, and so not `NoSchedule` either.

<details>
<summary>Policy 1: no pod outside vela-system and kube-system may tolerate the taint or name a node (docs/platform-engineers/system-operation/dedicated-nodes.md)</summary>

```yaml
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicy
metadata:
  name: kubevela-nodes
spec:
  failurePolicy: Fail
  matchConstraints:
    resourceRules:
      - apiGroups: [""]
        apiVersions: ["v1"]
        operations: ["CREATE", "UPDATE"]
        resources: ["pods"]
  variables:
    - name: tolerations
      expression: "object.spec.?tolerations.orValue([])"
    - name: tolerationsChanged
      expression: "request.operation == 'CREATE' || variables.tolerations != oldObject.spec.?tolerations.orValue([])"
  validations:
    - expression: >-
        !variables.tolerationsChanged || variables.tolerations.all(t,
        t.?key.orValue('') != '' && t.key != 'platform.example.com/kubevela')
      message: >-
        This pod tolerates the taint on the KubeVela nodes. Remove the platform.example.com/kubevela
        toleration, and give any toleration with no key the key it is meant for.
    - expression: "request.operation != 'CREATE' || object.spec.?nodeName.orValue('') == ''"
      message: "Pods in this namespace may not set spec.nodeName. Use nodeSelector or affinity."
---
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicyBinding
metadata:
  name: kubevela-nodes
spec:
  policyName: kubevela-nodes
  validationActions: [Deny]
  matchResources:
    namespaceSelector:
      matchExpressions:
        - key: kubernetes.io/metadata.name
          operator: NotIn
          values: [vela-system, kube-system]
```

</details>

<details>
<summary>Policy 2: only Applications in vela-system may write to kube-system (docs/platform-engineers/system-operation/dedicated-nodes.md)</summary>

```yaml
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicy
metadata:
  name: kubevela-node-agent-namespaces
spec:
  failurePolicy: Fail
  matchConstraints:
    resourceRules:
      - apiGroups: ["*"]
        apiVersions: ["*"]
        operations: ["CREATE", "UPDATE"]
        resources: ["*"]
        scope: Namespaced
  matchConditions:
    - name: from-vela-core
      expression: "request.userInfo.username == 'system:serviceaccount:vela-system:kubevela-vela-core'"
  variables:
    - name: owner
      expression: "object.metadata.?labels[?'app.oam.dev/namespace'].orValue('')"
    - name: released
      expression: >-
        request.operation == 'UPDATE' && variables.owner == '' &&
        oldObject.metadata.?labels[?'app.oam.dev/namespace'].orValue('') == 'vela-system'
  validations:
    - expression: "variables.owner == 'vela-system' || variables.released"
      message: "Only Applications in vela-system may write to this namespace."
---
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicyBinding
metadata:
  name: kubevela-node-agent-namespaces
spec:
  policyName: kubevela-node-agent-namespaces
  validationActions: [Deny]
  matchResources:
    namespaceSelector:
      matchExpressions:
        - key: kubernetes.io/metadata.name
          operator: In
          values: [kube-system]
```

</details>

## What none of this covers

- **vela-core.** It signs, and applies, whatever it is told to. Authentication, the Application's own permissions and admission on the managed cluster are what bound it.
- **The spoke's rights.** On an ordinary cluster the hub may do anything KubeVela may be asked to deploy. Narrowing that breaks what KubeVela is for, so it stays open unless a cluster is dispatch-only.
- **Denial.** A gateway can always drop or delay requests.
- **Reading.** What passes through it can be read by it, payload Secrets included, until payloads are encrypted to vela-agent.

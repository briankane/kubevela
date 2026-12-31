# Credential Providers

**Parent:** [KEP-2.5: Cluster Credentials & Signed Dispatch](../README.md)

A credential provider gives cluster-gateway a short-lived credential for a managed cluster at the moment one is needed. The hub then stores where a cluster is and which provider to ask, and never a kubeconfig or a token.

This page is the contract and how it behaves. [Which provider to use, and how each one works](02-providers.md) is the next page. Every field and message is in [The Contract in Full](04-contract-reference.md), and the code in [How the Gateway and the SDK Work](05-how-it-works.md).

> **Where this stands.** The provider interface is [cluster-gateway #224](https://github.com/oam-dev/cluster-gateway/pull/224), open and in review, behind the feature gate `ClusterCredentialProviders` (alpha, off by default). Replacing a credential after a `401` is a follow-on to it, marked **follow-on** below.

## The pieces

```mermaid
flowchart TB
    subgraph Hub["Hub cluster"]
        VC["vela-core, VelaUX, vela CLI"]
        API["Hub API server"]
        GW["cluster-gateway"]
        SEC[("Cluster Secret<br/>provider + provider-config<br/>no credential")]
        REG[("Registration Secret<br/>address, CA, schema")]
        subgraph Prov["Credential provider pods"]
            P["spire, aws, gcp, azure,<br/>alibaba, vcluster, your own"]
        end
    end
    ID["Identity system<br/>SPIRE, or a cloud's IAM"]
    S1["Managed cluster<br/>API server"]

    VC -->|"clustergateways/NAME/proxy"| API
    API -->|"aggregated API"| GW
    GW -.->|reads| SEC
    GW -.->|finds the provider| REG
    P -->|leader writes| REG
    GW <-->|"gRPC over TLS:<br/>GetCredential, DescribeCluster"| P
    P <-->|"swaps the hub's identity<br/>for a short-lived credential"| ID
    GW ==>|"request + short-lived credential"| S1
```

| Piece | What it holds | What it never holds |
| --- | --- | --- |
| Cluster Secret | Credential type `Provider`, the provider's name, its settings | A token, a key, a kubeconfig |
| cluster-gateway | Each cluster's current credential, in memory | Anything of the cloud's, or the hub's own identity |
| Provider | How to get a credential, and the hub's identity | Cluster traffic: requests never pass through it |

A provider runs in its own pod, with its own ServiceAccount. A cloud SDK, or the socket that gives out the hub's SPIFFE identity, is so never in the gateway's process.

## Joining a cluster

The cluster Secret names a provider in place of a credential:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: prod-eu
  namespace: vela-system
  labels:
    cluster.core.oam.dev/cluster-credential-type: Provider
    cluster.core.oam.dev/cluster-endpoint-type: Const
stringData:
  provider: aws
  provider-config: |
    {
      "clusterName": "prod-eu",
      "region": "eu-west-1",
      "roleArn": "arn:aws:iam::222222222222:role/vela-prod-eu",
      "externalId": "eu-west-1/111111111111/hub1/vela-system/credential-provider-aws"
    }
```

`provider-config` belongs to the provider. The provider publishes a JSON Schema for it, and the gateway checks the settings against that before it calls anything. Nobody writes this Secret by hand once `SpokeCluster` exists ([kubevela #7918](https://github.com/kubevela/kubevela/pull/7918), and the [Cluster Infrastructure KEP](../../../kep-cluster-infrastructure.md)): its `spec.credential` holds the same two things and its controller writes the Secret.

![VelaUX: the Connection of a pool of clusters names the aws provider, with settings read from the planes that made the cluster](images/velaux-connection.png)

*VelaUX prototype, sample data. The connection is a provider's name and its settings. `$(context.planes...)` reads them from the planes that made the cluster.*

## How a provider registers

```mermaid
sequenceDiagram
    autonumber
    participant P as Provider pods
    participant K as Hub API server
    participant G as cluster-gateway

    P->>K: Take the Lease (one leader)
    P->>K: Leader keeps a serving certificate in a Secret
    P->>K: Leader writes cluster-credential-provider-NAME<br/>(address, CA, JSON Schema, capabilities, protocol versions)
    Note over P: Every pod serves, not only the leader
    G->>K: Read the registration, by label
    G->>K: TokenRequest for its own ServiceAccount,<br/>audience = this provider, 10 minutes
    G->>P: gRPC call with that token, TLS checked against the CA
    P->>K: TokenReview
    P-->>G: Refused unless it is the one allowed caller
```

Each side proves itself to the other. The gateway's token is for one provider's audience, so a provider that is handed one cannot use it at another, nor at the Kubernetes API.

## A request, end to end

```mermaid
sequenceDiagram
    autonumber
    participant C as vela-core
    participant A as Hub API server
    participant G as cluster-gateway
    participant P as Provider
    participant S as Managed cluster

    C->>A: GET .../clustergateways/prod-eu/proxy/api/v1/pods
    A->>A: Authenticate the caller, check RBAC on clustergateways/proxy
    A->>G: Forward
    G->>G: Authorise again
    Note over G,P: A caller who is refused never causes a credential to be made
    alt Nothing held for this cluster
        G->>P: DescribeCluster
        P-->>G: Endpoint, CA, cloud status
        G->>P: GetCredential
        P-->>G: Token or client certificate, with its expiry
    else Credential held and not due
        G->>G: Use it
    end
    G->>S: The request, with the credential, TLS verified
    S-->>G: Response
    G-->>C: Response
```

Requests that arrive together for one cluster share one call to the provider. A provider that cannot describe clusters (`spire`) takes `endpoint` and `caData` in its settings instead.

## The life of a credential

The gateway keeps one credential per cluster, in memory. Nothing runs on a timer: a request that finds the credential due is what renews it.

```mermaid
stateDiagram-v2
    direction TB
    [*] --> Empty
    Empty --> Fetching: request
    Fetching --> Empty: failed
    Fetching --> Fresh: got one

    Fresh --> Renewing: 80% of life
    Renewing --> Fresh: got one
    Renewing --> Stale: unavailable
    Renewing --> Empty: denied

    Stale --> Renewing: retry
    Stale --> Unusable: 30s left
    Unusable --> Renewing: retry

    Fresh --> Replacing: 401
    Replacing --> Fresh
    Replacing --> Empty: denied
```

| State | A request gets |
| --- | --- |
| Fetching, Renewing | A wait, for one call to the provider shared by everyone waiting |
| Fresh | The credential held |
| Stale | The old credential, still good. Renewal is tried again after 5 seconds, doubling to 60 |
| Unusable | `503 ProviderUnavailable`, with the provider's own message |
| Replacing (follow-on) | A `503` asking it to retry, or the `401` if no other credential is to be had. Tried once a minute per cluster at most |
| Empty, after a refusal | The refusal. "Denied" here is also settings the provider refuses, or an answer it should not have given |

From any state the entry is dropped when the gate is turned off, the registration goes or cannot be used, or the cluster's settings change, and also after 30 minutes without a request. So removing a provider's registration cuts off every cluster it serves at once.

| Timer | Value |
| --- | --- |
| Renewal | 80% of the credential's life, or a shorter interval if one is set (1 minute at least) |
| Life assumed when the provider gives no expiry | 10 minutes, and served for an hour at most |
| Stale serving ends | 30 seconds before expiry |
| Wait after a failed renewal | 5 seconds, doubling to 60 |
| Call to a provider | 10 seconds |

As a timeline, for a 15 minute token whose provider goes away just after it was issued:

```mermaid
gantt
    dateFormat mm:ss
    axisFormat %M:%S
    section Token
    Fresh, served from memory          :done, 00:00, 12:00
    Stale, still served, renewal retried :active, 12:00, 14:30
    Requests fail with 503              :crit, 14:30, 17:00
```

The outage a cluster rides out is therefore whatever is left of its credential, which is why very short lives cost more than they save. SPIRE's agent and the SDK hold a token for part of its life too, so what the gateway gets can have about a quarter left: keep SPIRE's at 5 to 15 minutes.

### When the cluster refuses a credential (follow-on)

A cluster wiped and made again under its old name no longer knows the tokens it used to. Without this, the gateway goes on sending the one it holds until renewal is due.

```mermaid
sequenceDiagram
    autonumber
    participant C as Caller
    participant G as cluster-gateway
    participant P as Provider
    participant S as Managed cluster

    C->>G: Request
    G->>S: Request, held token
    S-->>G: 401
    G->>P: GetCredential, refused_sha256 = hash of that token
    Note over P: The SDK must not answer with that token from its own cache
    alt Another credential
        P-->>G: New token
        G-->>C: 503, Retry-After: 1
        C->>G: Request again
        G->>S: Request, new token
        S-->>C: 200
    else None to be had
        P-->>G: The same, or unavailable
        G-->>C: The 401, as it came
    end
```

| A virtual cluster wiped and remade, requests throughout | Without | With |
| --- | --- | --- |
| Until the hub could use it again | 381 seconds | 3 seconds |

- **The hash, not a "skip your cache" flag.** Two gateway replicas that both meet the `401` name the same token, so the second is given the one the first caused to be made.
- **The gateway does not replay the request itself.** It would have to keep every request body. The Kubernetes client already retries a `503` with `Retry-After`.
- **Not covered:** upgrade requests (`kubectl exec`), and a `401` through a pod, service or node proxy, which may be the workload's own. Both are passed on.

## The CA and endpoint have their own schedule

`DescribeCluster` runs every 5 minutes, beside requests and never in their way. A failed one changes nothing but its own next attempt.

```mermaid
flowchart TD
    A["Request to the cluster"] --> B{"Does its certificate verify<br/>against the CA held?"}
    B -->|yes| OK["Proceed"]
    B -->|no| C{"Has the CA changed since<br/>this request started?"}
    C -->|yes| R["503, Retry-After: 1"]
    C -->|no| D{"Described after a rejected<br/>certificate in the last minute?"}
    D -->|no| E["DescribeCluster, asking the cloud"]
    E --> F{"New CA or endpoint?"}
    F -->|yes| R
    F -->|no| X["503 CAMismatch"]
    F -->|call failed| U["503 ProviderUnavailable"]
    D -->|"yes, it succeeded"| X
    D -->|"yes, it failed"| U
```

- An old CA is kept for 7 days beside its replacement, so a cluster part way through changing its CA stays reachable.
- A new endpoint is used only once there is a credential for it.
- There is no way to skip verification for a provider cluster. A stored credential with no CA is used without checking the cluster's certificate; a provider cluster with no CA is refused.

## What a provider can and cannot do to the gateway

A provider is trusted with the credentials it makes, and the gateway still checks what it says:

| Check | Refuses |
| --- | --- |
| Endpoint is `https`, with a CA and no user info | Plain text, unverified TLS |
| Endpoint does not resolve to loopback, link-local or a cloud's metadata address, checked again at dial time | A provider, or a DNS name, that turns the gateway on the hub or its cloud account |
| Credential is one token, or one whole certificate and key, not expired | A half-formed answer |
| Error text cut to 256 characters | A provider flooding logs and status |

**Whoever can write Secrets in the gateway's namespace is trusted.** They can register a provider, or point a cluster's settings at a server of their own and catch a token for that cluster until it expires. What bounds this is the provider's allowlist: a cluster's Secret can only name that cluster's role, account or identity, so writing one cluster's Secret never yields another's credential.

## Errors

| Reason | HTTP | What it means | Who fixes it |
| --- | --- | --- | --- |
| `FeatureDisabled` | 503 | The gate is off | Platform |
| `ProviderNotRegistered` | 503 | No registration, or more than one | Platform |
| `ProviderIncompatible` | 503 | No shared protocol version, or a malformed credential | Provider's author |
| `ProviderUnavailable` | 503, `Retry-After` | Down, timed out, or its cloud is | Usually passes |
| `ConfigInvalid` | 503 | Settings fail the schema, or the provider's endpoint or CA cannot be used | Whoever joined the cluster |
| `CAMismatch` | 503 | The cluster's certificate is not signed by the CA the provider gives | Look into it: wrong endpoint, or something in the middle |
| `AccessDenied` | 403 | The provider or its cloud said no | Cloud permissions, or the allowlist |

`kubectl` retries a `503` with `Retry-After` for about a minute by itself, so an unavailable provider looks like a hang there. The message comes at the end.

What the VelaUX prototype shows when a cluster cannot be reached is which of these is at fault: the credential, or the network.

![VelaUX: a disconnected cluster, with checks showing the credential is valid and the API server is not answering](images/velaux-disconnected.png)

*VelaUX prototype, sample data, with the page's list of planes cut out. The credential is good and the API server does not answer, so this is the network's fault.*

## Writing a provider

The SDK (`credential-providers` in the cluster-gateway repository) does the serving certificate, caller check, schema validation, caching, leader election, registration and health. An author writes:

```go
type Provider interface {
	Schema() []byte // JSON Schema of provider-config
	GetCredential(ctx context.Context, req CredentialRequest) (Credential, error)
}
```

and, where they apply, `DescribeCluster`, `Authorize` (the allowlist) and `Check` (health). A conformance suite in the SDK tests what the gateway relies on: a credential expires, a refusal drops the cache, no secret reaches a log.

Rules every provider in [02](02-providers.md) follows:

1. **The hub's identity comes from a token file**, whoever wrote it. SPIRE is so an option for every cloud with no SPIRE code in any provider. (`spire` itself is the exception: it is the identity.)
2. **An allowlist ties a cluster's name to its identity.** It is the provider's own setting, out of reach of whoever writes cluster Secrets.
3. **A credential works on one cluster.** Where the cloud's tokens are not bound to a cluster, each cluster gets an identity of its own.
4. **A client key a cloud API returns on the way to a CA is never decoded.**

## Alternatives considered

| Alternative | Why not |
| --- | --- |
| **A command the gateway runs** (credential type `Dynamic`) | It runs in the gateway's process, with the gateway's rights, for anyone who can write a Secret. [Off by default from #242](03-protecting-the-gateway.md#commands-in-cluster-secrets) |
| **A sidecar plugin in the gateway's pod** (our first prototype) | A provider's crash, upgrade or cloud SDK is then the gateway's. A pod of its own has its own ServiceAccount and release |
| **Rotating a stored token** | Still a stored token, and the rotation needs the credential it replaces. See [Rotation Has a Circular Dependency](../../2.45-stored-credential-rotation/README.md#rotation-has-a-circular-dependency) |
| **The provider proxies requests itself** | Every provider would carry cluster traffic, impersonation and streaming |

## Not solved

- **`ClusterProxy` endpoints.** A provider cluster has to be reachable from the gateway. A cluster only reachable through OCM's cluster-proxy tunnel uses a stored credential.
- **Many replicas.** Each gateway replica holds its own credentials, so a provider sees one fetch per replica and cluster.
- **A compromised gateway.** It is the allowed caller, so it can ask for a credential for any cluster while it is compromised. Providers mean that there is nothing to take away. See [Protecting the Gateway](03-protecting-the-gateway.md).

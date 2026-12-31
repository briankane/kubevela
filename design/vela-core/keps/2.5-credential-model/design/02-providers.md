# Which Provider, and How Each Works

**Parent:** [KEP-2.5: Cluster Credentials & Signed Dispatch](../README.md). The contract they share is [Credential Providers](01-credential-providers.md). Their settings, code and cloud setup are in [Each Provider in Full](06-provider-reference.md).

## Choosing one

```mermaid
flowchart TD
    A{"What is the managed cluster?"}
    A -->|"EKS"| AWS["aws"]
    A -->|"GKE"| GCP["gcp"]
    A -->|"AKS"| AZ["azure"]
    A -->|"ACK"| ALI["alibaba"]
    A -->|"vCluster"| V{"Does it run on the hub?"}
    A -->|"k3s, kubeadm, bare metal,<br/>anything whose API server<br/>flags you set"| F{"Is SPIRE on the hub?"}
    V -->|"no"| F
    V -->|"yes"| VS{"Is SPIRE on the hub?"}
    VS -->|"yes"| SP["spire"]
    VS -->|"no"| VC["vcluster"]
    F -->|"yes"| SP
    F -->|"no"| ST["Stored ServiceAccount token<br/>until there is a provider"]
```

One hub can use all of them at once. The provider belongs to the cluster, not the hub, so where the hub runs does not limit what it can reach.

## Any identity in, any cloud out

A provider swaps an identity the hub already has for a credential of the managed cluster. The clouds all accept a signed token from an issuer they have been told to trust, so the two sides are independent:

```mermaid
flowchart LR
    subgraph H["The hub's identity (one is enough)"]
        KSA["Kubernetes<br/>ServiceAccount token<br/>EKS, GKE, AKS, ACK, any"]
        SVID["SPIRE JWT-SVID<br/>through a spiffe-helper sidecar"]
        PI["EKS Pod Identity<br/>hubs on EKS only"]
    end
    F[["Token file"]]
    KSA --> F
    SVID --> F
    F --> aws & gcp & azure & alibaba
    PI --> aws
    WA["SPIFFE Workload API"] --> spire
    SVID -.- WA
    aws --> EKS
    gcp --> GKE
    azure --> AKS
    alibaba --> ACK
    spire --> ANY["Clusters that trust<br/>the hub's SPIRE"]
    vcluster --> VCL["vClusters on the hub"]
```

So a hub on GKE reaches EKS with the `aws` provider and its own ServiceAccount token, and a hub on bare metal reaches all four with one SPIRE identity. What it costs is that the cloud must be able to read the issuer's public keys over the internet.

## At a glance

| Provider | Chain | What the cluster gets | Life | Good on another cluster? |
| --- | --- | --- | --- | --- |
| `spire` | JWT-SVID, straight to the cluster | The SVID, audience `kubevela:<hub>:<cluster>` | 5 to 15 min, set in SPIRE | No: audience |
| `aws` | Hub role, then the cluster's role | Presigned `GetCallerIdentity` naming the cluster | 14 min | No: cluster name is signed |
| `gcp` | Federated token, then the cluster's service account | Google access token, scope `userinfo.email` only | 15 min | **Yes**, wherever that account has access |
| `azure` | The cluster's managed identity or app registration | Entra ID token for AKS | 60 to 90 min, chosen by Entra ID | **Yes**, wherever that identity has access |
| `alibaba` | The cluster's RAM role | Signed `GetCallerIdentity` naming the cluster | 10 min | No: cluster ID is signed |
| `vcluster` | vCluster's own admin Secret, then a TokenRequest | Token of one ServiceAccount inside | 10 min | No: another issuer |

On GKE and AKS whoever runs a cluster's API server sees a token that names an identity and not a cluster. Give each cluster an identity of its own there, with access to nothing else. The allowlists enforce the pairing.

## `spire`

The managed cluster's API server trusts the hub's SPIRE as a token issuer. There is no cloud, no agent on the managed cluster and nothing stored.

```mermaid
sequenceDiagram
    autonumber
    participant G as cluster-gateway
    participant P as spire provider
    participant A as SPIRE agent
    participant S as Managed cluster API server
    participant O as SPIRE OIDC discovery

    G->>P: GetCredential(prod-eu)
    P->>A: JWT-SVID, audience kubevela:hub1:prod-eu
    A->>A: Attest: this namespace, ServiceAccount and container
    A-->>P: JWT-SVID, 15 minutes
    P-->>G: Token
    G->>S: Request, Bearer token
    S->>O: Fetch public keys (then cached)
    S->>S: Audience is mine? Subject is the hub's provider?<br/>Life at most 900 seconds?
    S->>S: User is kubevela:hub:hub1:bridge, then RBAC
```

The cluster's side is one file, for `--authentication-config` (Kubernetes 1.34, or 1.30 with `v1beta1`):

```yaml
apiVersion: apiserver.config.k8s.io/v1
kind: AuthenticationConfiguration
jwt:
  - issuer:
      url: https://oidc.hub1.example.com
      audiences: ["kubevela:hub1:prod-eu"] # this cluster alone
    claimValidationRules:
      - expression: "claims.sub == 'spiffe://hub1.example.com/kubevela/cluster-gateway'"
      - expression: "claims.exp - claims.iat <= 900"
    claimMappings:
      username: { expression: "'kubevela:hub:hub1:bridge'" } # a constant: no claim decides who the hub is
      groups: { expression: "[]" }
```

The hub's user starts with no rights. It is granted what the hub does as itself, and `impersonate` on the users it may act as, by name.

![The hub's Secret for a cluster holds an endpoint and a CA, and the cluster sees the hub as kubevela:hub:hub1:bridge](images/spire-whoami.png)

*k3d, a hub and two managed clusters. All that is stored is the provider's name and settings.*

![Checks run through cluster-gateway: other clusters' tokens, chosen audiences and wrong CAs are refused, and no request fails as tokens renew](images/spire-checks.png)

*The same clusters. `impostor` is a Secret of its own name that points at `s2`: it is given a token for `impostor`, which `s2` refuses.*

| What goes away | What happens |
| --- | --- |
| SPIRE server | Clusters stay reachable on the tokens held, for less than their life. Run more than one server if that is too short |
| OIDC discovery | API servers use the keys they have. One that restarts refuses the hub until discovery is back |

![With SPIRE stopped, the cluster is reachable for 45 seconds more on the token held, then refused with an error naming SPIRE, and is back 22 seconds after SPIRE is](images/spire-outage.png)

*SPIRE stopped, with tokens cut to 100 seconds to show it. At 15 minutes there is far more slack.*

- **Revoking a key in SPIRE does not reach a cluster by itself.** An API server keeps a key until it next fetches the set, which a token with an unknown key makes it do. To cut a hub off, take its entry out of the cluster's `AuthenticationConfiguration`, or its RBAC away.
- **Give the discovery endpoint a certificate from a stable CA.** The chart's default is signed by SPIRE's own CA, which rotates daily here, while a cluster pins the CA in a file.
- **Tokens, not X.509-SVIDs.** Client certificates would mean adding SPIRE's CA to the cluster's client CAs, where anything that CA signs is a user of the cluster.
- **Managed control planes.** EKS takes one outside OIDC issuer per cluster and may work directly: not tried. For EKS, GKE and AKS use SPIRE as the hub's identity with the cloud's own provider.

## `aws`

```mermaid
flowchart LR
    T["Token file or<br/>EKS Pod Identity"] -->|AssumeRoleWithWebIdentity| HR["Hub role"]
    HR -->|"AssumeRole<br/>+ external ID"| SR["The cluster's role"]
    SR -->|"presign GetCallerIdentity<br/>for this cluster"| K["k8s-aws-v1 token"]
    SR -->|eks:DescribeCluster| D["Endpoint, CA, status"]
    K --> E["EKS access entry, then RBAC"]
```

[`aws-auth-provider`](https://github.com/kubevela/aws-auth-provider) is the existing EKS provider. What this adds is `webIdentity`: a hub role from any token file. It was `irsa`, which is the same call and which AWS sets up only on EKS. A hub anywhere can now use it, SPIRE included.

## `gcp`

```mermaid
flowchart LR
    T["Token file"] -->|"STS exchange<br/>(workload identity pool)"| F["Federated token"]
    F -->|"generateAccessToken<br/>scope userinfo.email"| K["Token of the cluster's<br/>service account"]
    F -->|"generateAccessToken<br/>scope container.read-only"| D["Endpoint, CA, status<br/>(never leaves the provider)"]
    K --> E["GKE, then RBAC by email"]
```

The cluster is sent a token that says whose it is and opens no Google API. No hub service account sits in between, and no service account keys are used.

## `azure`

```mermaid
flowchart LR
    T["Token file"] -->|"client assertion<br/>(federated credential)"| K["Entra ID token<br/>for AKS"]
    T -->|"client assertion"| D["Token for Resource Manager<br/>(never leaves the provider)"]
    D --> DD["Endpoint, CA, status"]
    K --> E["AKS, then RBAC by object ID"]
```

One call, with nothing in between. Client IDs are GUIDs and cannot carry a cluster's name, so the allowlist names the clusters for each identity. SPIRE has to sign with RS256 and publish its key's use (`setKeyUse: true`).

## `alibaba`

```mermaid
flowchart LR
    T["Token file"] -->|AssumeRoleWithOIDC| R["The cluster's RAM role"]
    R -->|"sign GetCallerIdentity<br/>with the cluster's ID"| K["k8s-ack-v2 token"]
    R -->|ACK API| D["Endpoint, CA, status"]
    K --> E["ack-ram-authenticator<br/>on the cluster, then RBAC"]
```

It needs the `ack-ram-authenticator` add-on on the cluster. Each account that holds clusters trusts the hub's issuer once.

## `vcluster`

For virtual clusters on the hub itself, where there is no SPIRE.

```mermaid
flowchart LR
    G["cluster-gateway"] -->|GetCredential| P["vcluster provider"]
    P -->|"reads one Secret,<br/>by a Role given per namespace"| V[("vc-NAME<br/>CA + admin certificate")]
    P -->|"TokenRequest for<br/>kube-system/kubevela"| A["Virtual API server"]
    A -->|10 minute token| P
    G ==>|"requests, as that<br/>ServiceAccount"| A
```

The administrator's certificate stays where vCluster keeps it. The provider never reads the kubeconfig beside it, since a kubeconfig can name a program to run. Where SPIRE is on the hub, prefer `spire`: nothing then reads an administrator's certificate at all.

### A virtual cluster on another cluster

Getting into the cluster underneath is no help here: a virtual cluster's API server is a pod, and knows nothing of AWS IAM. SPIRE goes straight to it, whatever cloud is underneath:

```mermaid
flowchart LR
    subgraph HUB["Hub"]
        G["cluster-gateway"]
        SP["spire provider"]
    end
    subgraph EKS["EKS cluster (IAM guards this API only)"]
        LB["Internal load balancer<br/>or PrivateLink"]
        V["Virtual API server<br/>--authentication-config<br/>trusts the hub's SPIRE"]
    end
    SP -->|JWT-SVID| G
    G ==>|"token + request"| LB
    LB ==> V
```

- **Its API has to be reachable from the hub.** It is a `ClusterIP` Service unless exposed. Private paths come first: an internal load balancer in a joined network, or PrivateLink between accounts.
- **Its certificate has to name that address**: `controlPlane.proxy.extraSANs`.
- **With no way in at all, identity is not the problem.** Something on that side has to dial out, and a provider does not work through `ClusterProxy` yet.

## What has been proved

| Provider | Run against | Not yet |
| --- | --- | --- |
| `spire` | Real SPIRE and k3s clusters, and a real vCluster, through cluster-gateway | EKS, AKS and GKE control planes |
| `aws` | An AWS emulator that enforces IAM and verifies the hub's token, with k3s as the EKS cluster. Altered tokens, another cluster's token, a role not allowed and a wrong external ID were all refused | AWS itself, with `webIdentity` |
| `gcp` | A Google Cloud emulator that enforces IAM, with a shim of ours for the token review | Google Cloud |
| `azure` | An Azure emulator that takes a federated token without checking it | Azure, and so whether Entra ID takes the hub's token |
| `alibaba` | Our own stand-in for STS, with Alibaba's unmodified `ack-ram-authenticator` checking tokens | Alibaba Cloud |
| `vcluster` | Real vClusters on k3d, 760 requests across renewals with none failed | External etcd |

**None of this work has run against a real cloud.** That comes before any of it is released. The `aws` provider it adds to has: with EKS Pod Identity, on two EKS 1.36 clusters, on 7 December 2026. For AKS there is one finding already: a cluster without the managed Entra ID integration accepts no Entra ID token, so it has to be on.

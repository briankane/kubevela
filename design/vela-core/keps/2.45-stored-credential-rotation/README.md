> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.45: Rotating a Stored Cluster Credential

**Status:** Not planned. Design only: nothing here is built. Split from [KEP-2.5](../2.5-credential-model/README.md), which took another way
**Parent:** [vNext Roadmap](../README.md)

A protocol for a hub that keeps a credential for each managed cluster, to replace that credential regularly through cluster-gateway. The hub starts everything. The spoke answers by writing to its own API server.

## Why it is not planned

KEP-2.5 removes the stored credential instead of rotating it.

| | This protocol | A credential provider (KEP-2.5) |
|---|---|---|
| Kept on the hub | A token, and a symmetric key that does not expire | A provider's name and settings |
| Stolen from the hub's Secrets | The cluster. The shared key sits in the same Secret, so a thief can also forge a request and be sent the next token | Nothing to use |
| Renewal goes through | The managed cluster, with the credential being replaced | An identity system outside it |
| After a long outage | Join the cluster again by hand | It comes back by itself |
| Needed on the spoke | A controller that answers requests, and a key of its own | Trust in an issuer |

**What would bring it back:** clusters that can trust no issuer, have no provider, and may not keep a token that never changes. The first thing to try for those is [a provider that asks for short-lived ServiceAccount tokens](../2.5-credential-model/README.md#open-questions).

## The protocol at a glance

```mermaid
sequenceDiagram
    participant H as Hub
    participant G as cluster-gateway
    participant S as Spoke API server
    participant C as Spoke controller
    H->>H: make an RSA key pair for this cycle
    H->>G: request Secret, encrypted with the shared key
    G->>S: write it, using the current token
    C->>S: watch, read and decrypt the request
    C->>C: make a new token
    C->>S: write the token, encrypted with the RSA public key
    H->>G: read the response
    G->>S: using the current token
    H->>H: decrypt and store the new token
    H->>G: delete the request Secret
```

## Registration

When a spoke is registered from the hub (using a kubeconfig provided by the operator):

1. Hub generates an **ECDH keypair** (P-256) for the spoke relationship
2. Both sides perform a key agreement to derive a **shared AES-256-GCM symmetric key** (neither side transmits this secret; both independently compute the same value from the keypair material)
3. Hub stores the derived symmetric key and the spoke's public key in `vela-system/spoke-credential-<spoke-name>` on the hub
4. Hub writes its own public key to the spoke via the bootstrap kubeconfig as `vela-system/hub-credential`
5. Spoke derives the same shared symmetric key locally and stores it alongside the hub public key
6. The bootstrap kubeconfig is discarded after registration; all subsequent communication uses cluster-gateway with the registered credential

The shared AES-256-GCM symmetric key is the **long-lived bootstrap credential**. It persists across token rotation cycles and is only refreshed via an explicit re-registration flow (see [Refreshing the Shared Key](#refreshing-the-shared-key)).

## Token Rotation Protocol

The hub drives all token rotation. A request/response Secret on the spoke serves as the message bus: the hub writes a request, the spoke updates it with a response, the hub reads it back via cluster-gateway.

**Step 1: Hub initiates:**
1. Hub generates a fresh **RSA-OAEP keypair** (2048-bit) for this rotation cycle
2. Hub constructs: `{ newPublicKey: <RSA public key>, requestId: <uuid>, issuedAt: <timestamp> }`
3. Hub encrypts the payload with the **shared AES-256-GCM symmetric key**
4. Hub writes the encrypted payload to the spoke: `vela-system/token-rotation-<requestId>` labelled `oam.dev/hub-request: token-rotation`

**Step 2: Spoke processes:**
1. Spoke watches for Secrets labelled `oam.dev/hub-request: token-rotation` on its local API
2. Spoke decrypts the payload using its copy of the shared AES-256-GCM symmetric key
3. Spoke generates or rotates the cluster-gateway access token
4. Spoke encrypts the new token with the hub's **new RSA public key** from the payload, so the token is only readable by the holder of the matching private key
5. Spoke writes `{ encryptedToken: <RSA-encrypted token>, requestId: <uuid>, respondedAt: <timestamp> }` back to the same Secret

**Step 3: Hub collects:**
1. Hub watches the request Secret via cluster-gateway, detects response fields present
2. Hub decrypts the token with its **new RSA private key**
3. Hub stores the new token in `vela-system/spoke-credential-<spoke-name>`
4. Hub deletes the request Secret from the spoke
5. Hub logs the rotation event for audit

The fresh RSA keypair per rotation cycle provides **forward secrecy on token delivery**: compromise of one cycle's private key cannot expose tokens from any other cycle.

## Rotation Has a Circular Dependency

The rotation request travels to the spoke **through cluster-gateway**, which needs a currently valid credential to reach it. So the channel that repairs an expired credential is the same channel the expired credential gates.

A single failed rotation is harmless, since the old token is still valid and the next attempt succeeds. Sustained failure is not: once the credential expires, there is no in-band way to deliver a new one, and recovery means manual re-registration against every affected spoke. That turns a transient outage on the rotation path into an operational incident proportional to fleet size.

A [credential provider](../2.5-credential-model/design/01-credential-providers.md) has no such loop: it renews from an identity system that the managed cluster is no part of, so a cluster comes back by itself once that system does.

This needs designing for rather than discovering. Rotation must begin far enough before expiry that the retry budget exceeds any plausible outage, and the alert has to fire on *rotation failing*, not on the credential having expired. By then the channel is gone.

## Secret Lifecycle & Audit

Request Secrets are deleted from the spoke immediately after the hub reads and stores the response. The hub-side audit trail is maintained via structured controller logs:

```
INFO  token-rotation  spoke=prod-eu requestId=abc123 status=initiated
INFO  token-rotation  spoke=prod-eu requestId=abc123 status=response-received respondedAt=...
INFO  token-rotation  spoke=prod-eu requestId=abc123 status=complete secret-deleted=true
```

## Refreshing the Shared Key

If the long-lived shared symmetric key needs manual rotation the operator triggers a re-registration flow: providing a fresh kubeconfig, repeating the ECDH key agreement, and overwriting the symmetric key on both sides. Existing token rotation resumes using the new symmetric key on the next scheduled cycle.

## Cryptographic Primitives

| Purpose | Algorithm | Rationale |
|---|---|---|
| Bootstrap key agreement | ECDH (P-256) | Standard, no key transmission required |
| Request/response envelope | AES-256-GCM | Fast authenticated symmetric encryption |
| Token delivery | RSA-OAEP (2048-bit) | Token readable only by hub even if symmetric key is later compromised |
| Key material storage | Kubernetes Secret | Standard; can be KMS-backed |

## Not Designed Yet

Whoever takes this up has to settle:

1. **How the spoke makes its half of the key agreement.** Registration has the hub make a key pair, and says both sides derive the key. It does not say who makes the spoke's pair, or how its public half gets back to the hub.
2. **What the token is**: whose, with which rights, how long it lives, and when the old one stops working.
3. **When a rotation starts**, how often it is tried again, and the alert when it fails.
4. **What happens when the hub restarts** in the middle of a cycle, with the RSA private key held in memory.
5. **Which component answers on the spoke**, and its permissions.

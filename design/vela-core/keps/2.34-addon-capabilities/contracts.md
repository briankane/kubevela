# KEP-2.34: contracts

The schema of each capability, as it ships in the `capabilities` addon. **Proposed: none exists yet.** The design is in the
[README](README.md#capabilities), and how contracts are read and written is in [spec.md](spec.md).

## Rules

- A contract is a ConfigTemplate in `vela-system` named `capability-<capability>-<version>`, with `scope: system` and
  `sensitive: false`: it has nowhere to put a value.
- It holds **names and addresses, never a password, key or token**. A provider's Secret stays where the provider made it,
  and `credentials.secret` names it.
- A field is in a contract only if every provider can fill it, or it's optional and a consumer can work without it.
- Adding an optional field keeps the version. Anything else is a new version, a new ConfigTemplate beside the old one.
- `keys` maps a fixed name (what the consumer looks for) to the key in this provider's Secret. The fixed names are per
  contract, below, and an unknown one is refused.
- A contract is closed, and so is **each branch of `credentials`**. Left open, both branches fit any value, so CUE can't choose
  one: a correct Config is refused as incomplete.

## The envelope

Every contract that has an address starts with this. It's written out in each template, as a ConfigTemplate can't import.

```cue
// +usage=Where it is, as host:port, or a URL where the contract says so
endpoint: string
// +usage=Whether it can be reached only from its own cluster, or from others too
reach: *"cluster" | "network"
// +usage=The Secret holding the credentials, in this Config's namespace. Unset: none are needed
credentials?: close({
	secret: string
	// +usage=Which key of the Secret holds what
	keys: [string]: string
}) | close({
	// +usage=No Secret: the consumer's workload identity is what gets in
	identity: true
})
```

`credentials.secret` is in **the Config's namespace**, on the cluster in the Config's `capability.oam.dev/cluster`
annotation, or the hub without one. A consumer in another namespace needs it distributed there: config distribution copies
a Config's own Secret, so a provider shared from `vela-system` is distributed as today, and one that isn't leaves the
consumer waiting with the `+secretRef` message.

A CA certificate isn't secret, but it comes in one, so it's a key, `ca`, and not a field of its own.

## A template in full

```yaml
apiVersion: config.oam.dev/v1alpha1
kind: ConfigTemplate
metadata:
  name: capability-postgres-v1alpha1
  namespace: vela-system
  labels:
    capability.oam.dev/name: postgres
    capability.oam.dev/version: v1alpha1
spec:
  scope: system
  sensitive: false
  alias: Postgres
  description: A PostgreSQL database an addon or a component can use.
  template: |
    template: {
      parameter: close({
        // +usage=The address for writes, host:port
        endpoint: =~"^[^/:]+:[0-9]+$"
        // +usage=The address for reads, where there is one apart
        readEndpoint?: =~"^[^/:]+:[0-9]+$"
        reach: *"cluster" | "network"
        // +usage=The database to connect to
        database: string
        // +usage=The libpq sslmode a client should use
        sslMode: *"require" | "disable" | "verify-ca" | "verify-full"
        credentials: close({
          secret: string
          keys: close({
            username: string
            password: string
            uri?:     string
            ca?:      string
          })
        }) | close({identity: true})
      })
    }
```

## Each contract

`parameter` only. `reach` and `credentials` are the envelope's unless shown; the last column is what `keys` may hold, with
`?` for the optional ones.

| Capability, `v1alpha1` | Fields | `keys` |
| --- | --- | --- |
| `object-store` | `endpoint` (URL), `region: *"us-east-1" \| string`, `pathStyle: *true \| bool`, `insecureSkipVerify: *false \| bool`, `bucket?: string` (set when it's one bucket, not a store) | `accessKey`, `secretKey`, `ca?` |
| `postgres` | above | `username`, `password`, `uri?`, `ca?` |
| `mysql` | `endpoint`, `readEndpoint?`, `database: string`, `tls: *"preferred" \| "required" \| "disabled"` | `username`, `password`, `ca?` |
| `redis` | `endpoint`, `cluster: *false \| bool`, `tls: *false \| bool` | `username?`, `password`, `ca?` |
| `clickhouse` | `endpoint` (native, host:port), `httpEndpoint?` (URL), `database: *"default" \| string`, `tls: *false \| bool` | `username`, `password`, `ca?` |
| `mongodb` | `endpoint` (host:port, comma-separated for a replica set), `replicaSet?: string`, `database?: string`, `authSource: *"admin" \| string`, `tls: *false \| bool` | `username`, `password`, `uri?`, `ca?` |
| `telemetry` | `endpoint` (URL), `protocol: *"grpc" \| "http/protobuf"`, `signals: [...("traces" \| "metrics" \| "logs")]` | each key is a header's name, lower case |
| `metrics-backend` | `queryURL: string`, `writeURL?: string` (remote write), `tenantHeader?: string`, `tenant?: string`; no `endpoint` | `username?`, `password?`, `token?`, `ca?` |
| `logs-backend` | as `metrics-backend`, plus `api: "loki" \| "elasticsearch" \| "clickhouse"` | the same |
| `oidc` | `issuerURL: string`, `clientID: string`, `scopes: *["openid", "profile", "email"] \| [...string]`, `groupsClaim: *"groups" \| string`; no `endpoint` | `clientSecret` |
| `certificate-issuer` | `issuer: {name: string, kind: "Issuer" \| "ClusterIssuer", group: *"cert-manager.io" \| string}`, `public: *false \| bool`; no `endpoint`, `reach` or `credentials` | |
| `secret-store` | `store: {name: string, kind: "SecretStore" \| "ClusterSecretStore"}`; no `endpoint`, `reach` or `credentials` | |
| `block-storage` | `storageClass: string`, `accessModes: [...("ReadWriteOnce" \| "ReadWriteMany" \| "ReadOnlyMany" \| "ReadWriteOncePod")]`, `snapshotClass?: string`, `expandable: *false \| bool`; no `endpoint`, `reach` or `credentials` | |

`secret` has a type, for `+inject`, and no ConfigTemplate: an entry in the platform's map is what stands behind it.

## What providers in the catalog have to map

The `connection` sources in the catalog give most of this under other names, and none says which key holds the password.
That gap is why `keys` is required.

| Component | Address | Its Secret | Notes |
| --- | --- | --- | --- |
| cloudnative-pg `cluster` | `<name>-rw.<ns>.svc:5432`, reads at `<name>-ro` | `<name>-app` | the CA is in another Secret, `<name>-ca`, so `ca` waits until the operator's app Secret carries it, and `sslMode` stays `require` |
| mysql `cluster` | `<name>-haproxy.<ns>.svc:3306`, reads at 3307 with a standby | one per user, `passwordSecretRef` | the user is in the spec, not in the Secret: `username` needs a key, so the definition has to write it |
| valkey `cluster` | `<name>.<ns>.svc:6379` | `servicePassword.name`, else one **named after the component** | the reason a provider's Config isn't named after its component |
| rook-ceph `object-store` | `http://rook-ceph-rgw-<name>.rook-ceph.svc` | named in the CephObjectStoreUser's status | keys `AccessKey`, `SecretKey` |

A Secret in two parts (mysql's user, cloudnative-pg's CA) is the provider's to put together, in its definition. The
contract doesn't bend for one provider.

## `capability-offering`

A ConfigTemplate like the others, for phase 4, without the contract labels:

```cue
template: parameter: {
	// +usage=The capability it meets
	capability: string
	version:    *"v1alpha1" | string
	// +usage=The component type that makes one
	component: string
	// +usage=Parameters for the component, under what the request sets
	parameters?: {...}
	// +usage=Use it when an addon doesn't name one. One per capability
	default: *false | bool
	// +usage=Who may use it. Unset: any addon
	allow?: addons?: [...string]
}
```

A request wins over `parameters` where both set a field.

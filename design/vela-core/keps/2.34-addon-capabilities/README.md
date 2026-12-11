# KEP-2.34: Addon Capabilities

**Status:** Drafting
**Target:** KubeVela 1.13; phase 1 works on 1.12 with no change to KubeVela
**Parent:** [vNext Roadmap](../README.md)
**Builds on:** KEP-2.33 (addon `metadata.cue`, scenarios), [KEP-2.16](../README.md) (`SourceDefinition`), Config and
ConfigTemplate (`config.oam.dev/v1alpha1`)
**Repos:** kubevela/kubevela (`pkg/addon`, `vela addon`, the capability ConfigTemplates and their sources),
kubevela/velaux (enable form, the `configs:` options source), kubevela/catalog (provider and consumer addons,
`hack/addon-check`, `hack/addon-docs`), kubevela.github.io (addon authoring docs)

An addon can depend on another addon by name. It can't say what it needs in terms any one of several addons could
meet: "an object store", "a certificate issuer", "a secret store". So today each addon that needs a bucket asks for
an endpoint, a region, a bucket and a credentials Secret in its own way, and nothing in the catalog lets SeaweedFS,
MinIO or a team's existing S3 account answer all of them at once.

This KEP names those needs **capabilities**. A capability is a contract: a ConfigTemplate whose schema says what a
provider hands over. A **provider** registers by writing a Config of that template. A **consumer** names the Config
it wants, picked from a list of the ones that exist, and reads it through a source at render time. No new CRD: it
reuses Configs, sources and VelaUX's `configs:` picker, all of which ship in 1.12.

```yaml
# The seaweedfs addon writes this when enabled (provider)
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata:
  name: seaweedfs
  namespace: vela-system
  labels:
    capability.oam.dev/name: object-store
spec:
  templateRef: {name: object-store, namespace: vela-system}
  properties:
    endpoint: http://seaweedfs-s3.seaweedfs.svc:8333
    region: us-east-1
    pathStyle: true
    credentials: {secret: seaweedfs-s3-admin}
```

```shell
# loki, velero and harbor each take it by name (consumers)
vela addon enable loki objectStore=seaweedfs
vela addon enable velero objectStore=seaweedfs
```

## Problem

### Four addons, four shapes for the same thing

The addons revamped for 1.12 each ask for object storage. Every one of them needs the same four facts, and every one
spells them differently:

| Addon | Parameter | Endpoint | Credentials |
| --- | --- | --- | --- |
| loki 1.0.0 | `objectStorage: {endpoint?, bucket, region?, secretRef: {name, accessKeyIdKey, secretAccessKeyKey}}` | `endpoint` | `secretRef.name`, keys default `accessKey`/`secretKey` |
| velero 1.0.0 | `storage: {bucket, region?, endpoint?, credentials: {secret}}` | `endpoint` | `credentials.secret`, default `cloud-credentials`, an AWS credentials file inside |
| harbor 1.0.0 | `storage: s3: {bucket, region *"us-east-1", endpoint?, credentials: {secret, accessKeyKey, secretKeyKey}}` | `endpoint` | `credentials.secret` |
| cloudnative-pg 1.0.0 | the `barman-cloud/v1alpha1/object-store` component, per cluster | `endpointURL` | a Secret reference per key |

A platform team running SeaweedFS types its endpoint and Secret name four times, in four forms, and the forms can't
offer a choice, because nothing lists what object stores exist. Moving from SeaweedFS to S3 means finding every
place it was typed.

### The same gap elsewhere

| Need | Providers in the catalog or inventory | How consumers ask today |
| --- | --- | --- |
| Object store | seaweedfs, minio, rook-ceph, a cloud account | as above |
| Certificate issuer | cert-manager (its own issuers, Let's Encrypt, a CA), Vault PKI | an issuer name typed as free text (harbor, argo-rollouts' routes, envoy-gateway) |
| Secret store | external-secrets (any of its backends), openbao, vault | `secretSource: external-secrets` plus a store name (gitea, kargo, harbor, grafana) |
| Metrics backend | prometheus, datadog, a hosted Prometheus | the prometheus addon's `endpoint` source, named in full, so one provider only |
| Logs backend | loki, clickstack, vector's sinks | each agent configured by hand |
| DNS | external-dns over any provider | an annotation or the `hostname` trait |

### What exists, and why it's not enough

| Mechanism | What it gives | Why it doesn't answer this |
| --- | --- | --- |
| `dependencies` in `metadata.yaml`/`metadata.cue` | installs a named addon first | names one addon; no choice between providers, and no way to use one that isn't an addon (a cloud account) |
| A crate's source, e.g. `prometheus/v1alpha1/endpoint` | a value read at render | the consumer names the provider's crate, so it's tied to it |
| Labelled objects a tool watches (grafana's sidecar loading prometheus's dashboards) | discovery with no coupling | only works where the tool itself watches labels |
| Config and ConfigTemplate | typed, schema-checked settings, listed by template in VelaUX (`+ui:optionsFrom=configs:<template>`), read by a source (`velaconfig.#Read`), distributed to target clusters | no shared templates for these needs, and no addon-level way to say "I need one" or "I give one" |

The last row is most of the answer. What's missing is agreed templates, and an addon saying which it provides and
which it needs.

## Goals

1. A small set of **capability contracts**, each a ConfigTemplate with a versioned schema, owned by the KubeVela
   project rather than by any provider.
2. A provider addon **registers** by writing a Config of a contract, with credentials only by Secret reference.
3. A consumer addon or definition **takes a capability by Config name**, offered as a picker in VelaUX and checked at
   enable.
4. A capability can be met by something that isn't an addon: a Config written by hand for an existing S3 account
   works the same as one SeaweedFS writes.
5. `metadata.cue` says which capabilities an addon provides and needs, so `vela addon enable` can name the addons that
   would meet a missing one, and the catalog docs can list providers per capability.
6. Phase 1 works on KubeVela 1.12 with catalog changes alone.

## Non-Goals

- **Creating buckets, issuers or stores on demand.** A capability hands over a location and credentials. Claiming a
  new bucket per consumer is a later capability (`object-bucket`) or a provider's own definition.
- **Choosing a provider automatically.** The consumer names a Config. A default per capability is an open question,
  not a goal.
- **Abstract definitions with provider implementations** (an `object-bucket` component that SeaweedFS and MinIO each
  implement). Definition inheritance makes it possible; it's a follow-up once contracts have settled. See
  [Alternatives](#alternatives-considered).
- **Replacing addon dependencies.** A consumer that only works with one tool still depends on it by name.
- **Brokering credentials.** Secrets stay where the provider made them; config distribution copies them to target
  clusters as it does today.

## Design

### Contracts

A contract is a ConfigTemplate in `vela-system`, named for the capability, labelled
`capability.oam.dev/name: <capability>` and `capability.oam.dev/version: v1alpha1`. Its schema is the contract:

```cue
// object-store, v1alpha1
metadata: {
	name:        "object-store"
	alias:       "Object Store"
	description: "An S3-compatible object store: where it is, and the Secret holding its keys"
	scope:       "system"
}
template: parameter: {
	// +usage=The S3 endpoint, with scheme. Unset means AWS S3 in region
	endpoint?: =~"^https?://[^\\s/]+(:[0-9]+)?$"
	region:    *"us-east-1" | =~"^[a-z0-9-]+$"
	// +usage=Address buckets as endpoint/bucket rather than bucket.endpoint, as most self-hosted stores need
	pathStyle: *false | bool
	// +usage=Skip certificate checks: only for a self-signed endpoint inside the cluster
	insecure: *false | bool
	credentials: {
		// +usage=A Secret in vela-system holding the keys, copied to each consumer's namespace by config distribution
		secret:             =~"^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$"
		accessKeyIdKey:     *"accessKeyId" | string
		secretAccessKeyKey: *"secretAccessKey" | string
	} | {
		// +usage=No keys: the consumer's pods get access from their cloud identity (IRSA, workload identity)
		identity: true
	}
}
```

Rules for every contract:

| Rule | Why |
| --- | --- |
| No secret values, only references | A Config's properties are read into what consumers render; KubeVela records rendered objects in full in the ResourceTracker |
| Owned by the KubeVela project, shipped with KubeVela (phase 2) or a catalog `capabilities` addon (phase 1) | Two providers shipping the same template would fight over it |
| Versioned by label; a breaking change is a new template, `object-store-v2` | Consumers pin the shape they read, as crate lines do |
| Fields only every provider can fill | A provider-specific setting belongs in the provider's own definitions |

The first contracts, with what each carries:

| Capability | Properties |
| --- | --- |
| `object-store` | endpoint, region, pathStyle, insecure, credentials (Secret or identity) |
| `certificate-issuer` | issuer name, `Issuer` or `ClusterIssuer`, namespace when namespaced, whether it's publicly trusted |
| `secret-store` | provider kind (`external-secrets`), store name, `SecretStore` or `ClusterSecretStore` |
| `metrics-backend` | Prometheus-compatible query URL, remote-write URL, credentials |
| `logs-backend` | push URL (Loki or OTLP), query URL, tenant, credentials |

### Providers

A provider is anything that writes a Config of a contract. An addon declares it in `metadata.cue` and renders the
Config in its template, under the scenario that makes it true:

```cue
// seaweedfs metadata.cue
provides: [{capability: "object-store", version: "v1alpha1", scenario: "s3-gateway"}]
```

```cue
// seaweedfs template.cue (the S3 gateway is on)
if parameter.s3 {
	output: spec: components: [..., {
		name: "object-store-config"
		type: "k8s-objects"
		properties: objects: [{
			apiVersion: "config.oam.dev/v1alpha1"
			kind:       "Config"
			metadata: {
				name:      *parameter.capabilityName | "seaweedfs"
				namespace: "vela-system"
				labels: "capability.oam.dev/name": "object-store"
			}
			spec: {
				templateRef: {name: "object-store", namespace: "vela-system"}
				properties: {
					endpoint:  "http://seaweedfs-s3.\(parameter.namespace).svc:8333"
					pathStyle: true
					credentials: secret: "seaweedfs-s3-admin"
				}
			}
		}]
	}]
}
```

A provider owns its Config: disabling the addon deletes it, and enable refuses while a consumer still names it (see
[Disabling a provider](#disabling-a-provider)). One addon may write several Configs of one contract (a SeaweedFS
with two gateways), each with its own name.

A Config written by hand is a provider too. That's how a team points everything at an existing AWS account:

```shell
vela config create aws-backups --template object-store \
  region=eu-west-1 credentials.secret=aws-backup-keys
```

### Consumers

A consumer takes a capability by Config name. In an addon, that's a parameter with the picker hint, and a
requirement in `metadata.cue` under the scenario that uses it:

```cue
// loki parameter.cue
// +usage=Keep chunks in this object store, by the name of its Config. Unset keeps them on a volume
// +ui:label=Object Store
// +ui:optionsFrom=configs:object-store;scope=shared
objectStore?: string
// +usage=The bucket in it, made beforehand
// +ui:showWhen=objectStore != null
bucket?: string
```

```cue
// loki metadata.cue
scenarios: "object-storage": {label: "Chunks in an object store", when: parameter.objectStore != _|_}
requires: [{capability: "object-store", version: "v1alpha1", parameter: "objectStore", scenario: "object-storage"}]
```

The consumer reads the Config at render through one source per contract, shipped with the contract, so it never
learns which provider wrote it:

```yaml
spec:
  sources:
    - name: store
      type: capability/v1alpha1/object-store   # velaconfig.#Read under the hood: references, never contents
      properties: {config: seaweedfs}
  components:
    - name: loki
      type: helmchart
      properties:
        values:
          loki:
            storage:
              s3:
                endpoint: $(source.store.endpoint)
                region: $(source.store.region)
                s3ForcePathStyle: $(source.store.pathStyle)
```

Definitions consume the same way, through a parameter with the hint. CloudNativePG's `object-store` component
would take `store: seaweedfs` in place of five fields.

### Enable and upgrade

With `requires` in `metadata.cue`, `vela addon enable` and VelaUX check each required capability whose scenario holds:

| State | Result |
| --- | --- |
| The named Config exists, of the right contract and version | Enabled |
| The named Config doesn't exist | Refused: `objectStore "seaweedfs": no object-store Config by that name. Configs of it: aws-backups. Addons providing it: seaweedfs, minio` |
| No Config of the contract exists at all | Refused, listing the addons in the registries that provide it (from their `metadata.cue`), and `vela config create --template object-store` |
| The Config is of another version of the contract | Refused, naming the version the addon reads |

The provider list comes from the registries' addon metadata, the same way dependencies are resolved, so it includes
addons not yet enabled. The check is advisory in one direction only: it never enables a provider on its own, since
which one to run is the platform team's choice.

### Disabling a provider

Disabling an addon whose Config a consumer names is refused, naming the consumers:

```
addon seaweedfs provides the object-store Config "seaweedfs", which these still use:
  addon loki (objectStore), addon velero (objectStore), Application shop/orders-db (component db, store)
Point them at another object store, or disable them first.
```

KubeVela already refuses to disable an addon while Applications use its definitions; this extends the same check to
Configs, reading which Applications reference a Config from their sources.

### Discovery

| Where | What it shows |
| --- | --- |
| `vela addon list --capability object-store` | addons that provide it, from registry metadata |
| `vela config list --template object-store` | the providers registered on this hub (exists today) |
| VelaUX, a consumer's form | the Configs of the contract, as a picker (exists today, `configs:` source) |
| VelaUX, an addon page | "Provides: Object store" and "Needs: Object store", linking each to the other side |
| The catalog docs | a page per capability listing its providers and consumers, generated from `metadata.cue` |

### Multi-cluster

Configs live on the hub. A consumer on a spoke gets the Config's properties at render on the hub, and its Secret
copied by config distribution to the namespace it runs in, as image registry Configs work today. The provider's
endpoint has to be reachable from the spoke: a provider can say so with `reach: cluster | network` on its Config
(cluster-local service vs routable address), and enable warns when a consumer runs on clusters other than the one an
in-cluster endpoint lives on. Sources reading the hub is what makes this work here, since the Config is a hub object
(kubevela#7970 is about reads aimed at other clusters).

## Worked example: object storage

Today, with SeaweedFS, loki and velero:

```shell
vela addon enable seaweedfs s3=true
# copy the S3 admin Secret's name and the gateway's address out of the seaweedfs docs, then:
vela addon enable loki objectStorage.endpoint=http://seaweedfs-s3.seaweedfs.svc:8333 \
  objectStorage.bucket=loki objectStorage.secretRef.name=seaweedfs-s3-admin \
  objectStorage.secretRef.accessKeyIdKey=accessKey objectStorage.secretRef.secretAccessKeyKey=secretKey
vela addon enable velero storage.provider=aws storage.bucket=velero \
  storage.endpoint=http://seaweedfs-s3.seaweedfs.svc:8333 storage.credentials.secret=...
```

With capabilities:

```shell
vela addon enable seaweedfs s3=true          # writes the object-store Config "seaweedfs"
vela addon enable loki objectStore=seaweedfs bucket=loki
vela addon enable velero objectStore=seaweedfs bucket=velero
```

Moving to AWS later:

```shell
vela config create aws --template object-store region=eu-west-1 credentials.secret=aws-keys
vela addon upgrade loki objectStore=aws
vela addon upgrade velero objectStore=aws
```

Each consumer keeps its released parameters (the backward compatibility rule in the catalog), with the capability as
the new, simpler way in: `objectStore` wins when both are set, and the old fields still work alone.

## Phases

| Phase | Ships | Needs a KubeVela change |
| --- | --- | --- |
| 1 | A catalog `capabilities` addon with the five ConfigTemplates and their sources; seaweedfs writes an `object-store` Config; loki, velero, harbor and cloudnative-pg take `objectStore`; the picker hint on each | No: Configs, sources and the VelaUX picker are in 1.12. Consumers depend on the `capabilities` addon by name |
| 2 | `provides` and `requires` in `metadata.cue`; the enable and disable checks; `vela addon list --capability`; the contracts move into KubeVela's own chart and the `capabilities` addon becomes a no-op | Yes: `pkg/addon` and the CLI, VelaUX's addon page |
| 3 | Abstract definitions per contract (`object-bucket`), implemented by providers | Builds on definition inheritance; its own KEP |

Phase 1 is worth doing alone: it removes the four shapes, and every step of it can be undone by setting the old
parameters again.

## What older KubeVela does

| Version | Result |
| --- | --- |
| 1.12, phase 1 addons | Works: nothing new in KubeVela is read |
| 1.12, a phase 2 addon | `metadata.cue` with `provides`/`requires` is refused if 1.12 rejects unknown fields, or ignored if it doesn't (open question 4); `system.vela` set to the phase 2 release avoids the question |
| 1.11 and earlier | No `metadata.cue` and no SourceDefinitions; addons using capabilities set `system.vela >= 1.12.0` already |

## Security

- **A Config redirects data.** Whoever can write an `object-store` Config in `vela-system` can point backups at a
  bucket they read. Contracts are `scope: system`, so only those allowed to write Configs there (platform admins,
  addon installs) register providers; consumers in a project can pick them, not write them. Project-scoped contracts
  are an open question.
- **No secret values cross the contract.** The schema has nowhere to put one; `hack/addon-check` refuses a provider
  template that renders a key into `properties`.
- **Consumers read references through `velaconfig.#Read`**, which already returns references, never Secret contents,
  and enforces the cross-namespace config access rules from the 1.12 release testing.
- **Disabling a provider is refused while in use**, so a consumer can't silently lose its store and fall back to a
  default it never chose.

## Implementation

| Area | Change | Phase |
| --- | --- | --- |
| catalog `experimental/addons/capabilities` | five ConfigTemplates and their sources, docs per contract | 1 |
| catalog seaweedfs, minio | write `object-store` Configs | 1 |
| catalog loki, velero, harbor, cloudnative-pg | `objectStore` parameter, source, mapping over the old fields | 1 |
| catalog cert-manager, external-secrets | write `certificate-issuer` / `secret-store` Configs for their default issuer and store | 1 |
| `hack/addon-check` | refuse secret values in a capability Config; check `provides`/`requires` name a known contract | 1, 2 |
| `hack/addon-docs` | a page per capability, provider and consumer lists | 1 |
| `pkg/addon` | parse `provides`/`requires`; enable, upgrade and disable checks | 2 |
| `vela addon list --capability` | | 2 |
| VelaUX addon page | Provides / Needs sections, linked | 2 |
| vela-core chart | ship the contracts | 2 |

## Test Plan

- `vela def test` for each provider's Config render and each consumer's mapping, including old parameters alone,
  the capability alone, and both (capability wins).
- A k3d run: seaweedfs as provider; loki, velero and cloudnative-pg as consumers on one hub; a hand-written AWS-style
  Config as a second provider; switching a consumer between them; disabling the provider refused while used.
- Phase 2: `pkg/addon` unit tests for each enable and disable outcome in the tables above; a hub plus spoke run with
  distribution of the credentials Secret.

## Alternatives Considered

| Alternative | Why not |
| --- | --- |
| A new `Capability` CRD | Config already gives schema, listing, distribution and access rules; a second registry would split them |
| Providers ship the contract templates | Two providers of one capability would each own it; the contract would follow whichever enabled last |
| Labelled ConfigMaps or Secrets as the registry | No schema, no VelaUX picker, and credentials would sit in the object itself |
| A `dependencies` entry with a list of alternatives (`any of: seaweedfs, minio`) | Only covers addons, not a cloud account; and still leaves each consumer's parameters in its own shape |
| Abstract definitions first | Strongest model for apps (`type: object-bucket`), but needs every provider to implement a definition before anything works; contracts first give the shared shape that definitions would build on |
| Auto-selecting a provider when there's exactly one | Convenient, but a second provider enabled later would change what existing consumers read. Open question 2 |

## Decisions

| # | Decision |
| --- | --- |
| D1 | A capability is a ConfigTemplate, a provider is a Config of it, a consumer names a Config. No new CRD |
| D2 | Contracts are owned by the project: a catalog addon in phase 1, KubeVela's chart in phase 2 |
| D3 | Contracts carry references, never secret values |
| D4 | Consumers keep their released parameters; the capability parameter wins when both are set |
| D5 | Enable never installs a provider by itself; it names the ones that would do |

## Open Questions

1. **Per store or per bucket?** Recommend per store (endpoint and credentials), with the consumer naming its bucket.
   A bucket per Config would mean a Config per consumer, and most providers can't create buckets on demand yet.
2. **A default provider per capability?** Recommend no default in phase 1; revisit with a
   `capability.oam.dev/default: "true"` label once there are two real providers to choose between.
3. **Project-scoped contracts?** A team bringing its own bucket. Recommend system scope only until the access model
   (KEP-2.29) settles who may read whose Config.
4. **How does 1.12 treat unknown keys in `metadata.cue`?** To check before phase 2; if it refuses them, phase 2 addons
   set `system.vela` to the phase 2 release.
5. **Which contracts first?** Recommend `object-store` alone in phase 1, proven across four consumers, then
   `certificate-issuer` and `secret-store`, which have the most consumers after it.
6. **Where do the contracts' sources live?** Recommend a `capability` crate (`capability/v1alpha1/object-store`), so
   they version as crate lines do.

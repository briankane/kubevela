> ⚠️ **Early concept draft.** Its direction is unsettled, and nothing in it is built. It describes proposed work, not committed behaviour. Expect change.

# KEP-2.34: Addon and Definition Interfaces: References, Capabilities, Markers and Lifecycle

**Status:** Drafting; decisions D1 to D23 taken 2026-12-19, D24 to D28 (requirements and injection, reopening D14) on 2026-12-22, six open questions (see [Decisions](#decisions)), and 22 [proposed choices](spec.md#proposed-choices) not yet agreed
**Target:** KubeVela 1.14 (phases 1 to 3, markers and `inUse` first); `+require` and `+inject` for addons next (phase 4); ordinary Applications, `+perCluster` and abstract definitions later. Nothing in 1.13. Phase 0 is catalog only and works on 1.12
**Parent:** [vNext Roadmap](../README.md)
**In this folder:** this file is the design; [spec.md](spec.md) is how to build it (types, flows, settings, messages, files, tests); [contracts.md](contracts.md) holds the contract schemas. Where spec.md proposes something different from a decision here, this file says so beside it
**Absorbs:** KEP-2.42's addon dependency and dependent checks. This KEP was first drafted as "Addon Capabilities"; see [Changes from the first draft](#changes-from-the-first-draft)
**Builds on:** KEP-2.33 (addon `metadata.cue`, scenarios), KEP-2.30 (opt-in kstatus health), Config and ConfigTemplate
(`config.oam.dev/v1alpha1`), the `+immutable` parameter check (`pkg/webhook/core.oam.dev/v1beta1/application/immutable.go`)
**Related:** KEP-2.32 (one crate model), KEP-2.35 (schema-attached traits), KEP-2.37 (one access model), KEP-2.40
(compositions), KEP-2.41 (DefinitionSchema)
**Repos:** kubevela/kubevela (`pkg/addon`, `pkg/schema`, the Application webhook, `pkg/resourcekeeper`, `vela addon`,
`vela def test`), kubevela/velaux (forms, pickers, the addon page, the disable dialog), kubevela/catalog (every
addon that hand-rolls one of these today, `hack/addon-install`, `hack/addon-migrate`, `hack/addon-docs`),
kubevela.github.io (addon and definition authoring docs)

We built around 75 addons for the 1.12 catalog revamp, and the same handful of pieces got written by hand in nearly
every one of them. SPIRE points at a CloudNativePG database and a cert-manager issuer by typing their names into
strings. ClickStack and vector point at ClickHouse and MongoDB by an endpoint and a Secret name. Rook, KubeVirt,
Cluster API and SPIRE each carry a marker ConfigMap and a ValidatingAdmissionPolicy per kind so they can't be
disabled while in use. SPIRE refuses a changed trust domain with a CUE check over `context.addon.previousParameters`.
Rook's StorageClass can't be made outside `vela-system`. None of that is the addon's business: it's what an addon,
or a definition, says about the things it touches, and KubeVela could check it once for all of them.

This KEP gives addons and definitions **interfaces**: what they take, what they give, and what they need around
their lifecycle, declared as data that KubeVela enforces.

| Interface | Declared as | What KubeVela does with it |
| --- | --- | --- |
| **A typed reference** | `// +ref=<target>` on a parameter | lists real candidates in VelaUX, refuses a dangling or wrong-type name, waits until the target is healthy, passes the target's connection details in |
| **A capability** | `provides` and `dependencies` entries; a contract ConfigTemplate | lets any provider (an addon, a definition's component, a hand-written Config) meet a consumer that asks for the kind of thing |
| **A requirement** | `// +require` on a contract-typed field in an addon's template | finds or creates one (a bucket, a database) with whichever provider the platform has, and fills its details in |
| **An injection** | `// +inject=<scope>:<name>` on the same kind of field | looks up the one the platform mapped to that name and fills its details in; creates nothing |
| **A dependency** | `dependencies` in `metadata.cue`, by addon or by capability | resolves across registries by version range, per scenario, waits on health, refuses a disable or upgrade that breaks a dependent |
| **A compiler marker** | `+sensitive`, `+secretRef`, `+immutable`, `+confirm`, `+platformOnly`, `+perCluster` on fields; `clusterOutputs` on definitions | refused at admission or render, not just drawn differently in VelaUX |
| **A lifecycle declaration** | `lifecycle` in `metadata.cue`: `inUse`, `retention`, `existing` | refuses a disable while in use, says what's kept, adopts or refuses an existing install |

```cue
// spire parameter.cue, with this KEP
parameter: {
	// +usage=The trust domain every SPIFFE ID is issued under
	// +immutable
	trustDomain: string

	// +usage=Keep SPIRE's datastore in this Postgres, by the name of its provider
	// +ref=capability:postgres
	datastore?: {name: string, namespace?: string}

	// +usage=The cert-manager issuer that signs SPIRE's upstream CA
	// +ref=kind:cert-manager.io/v1/ClusterIssuer
	issuer?: {name: string}   // cluster-scoped: no namespace
}
```

```cue
// spire metadata.cue, with this KEP
dependencies: [
	{capability: "postgres", version: "v1alpha1", parameter: "datastore"},
	{name: "cert-manager", version: ">=3.0.0", scenario: "cert-manager-ca"},
]
lifecycle: inUse: [
	{kind: "spire.spiffe.io/v1alpha1/ClusterSPIFFEID", where: "!has(object.spec.className) || object.spec.className != 'spire'"},
	{kind: "spire.spiffe.io/v1alpha1/ClusterFederatedTrustDomain"},
]
```

Everything SPIRE's 1.0.0 does by hand for these (the guard Jobs, the marker ConfigMap and its policies, the trust
domain check, the free-text issuer) goes.

## Mental model

```
            ┌──────────── what it takes ────────────┐      ┌──────── what it gives ────────┐
 consumer   │ +ref=kind:...   +ref=config:...       │      │ provides: capability (Config)  │   provider
 (addon or  │ +ref=capability:...  +secretRef       │◄─────│ outputs meeting a contract     │   (addon,
 definition)│ dependencies: addon | capability      │      │ clusterOutputs (StorageClass)  │   component,
            └───────────────────────────────────────┘      └────────────────────────────────┘   or a Config)
            ┌──────────── what it guards ───────────┐
            │ +sensitive +immutable +confirm        │   checked at admission and render,
            │ +platformOnly +perCluster             │   drawn by VelaUX from the same marker
            └───────────────────────────────────────┘
            ┌──────────── how it lives ─────────────┐
            │ lifecycle: inUse, retention, existing │   checked on enable, upgrade, disable
            └───────────────────────────────────────┘
```

One rule shapes the syntax: **fields get markers, definitions and addons get data.** A marker is a comment on a
parameter field (the place `+usage` and `+ui:` already sit), because that's where an author describes a field. A
declaration about a whole definition (`clusterOutputs`, `provides`) is an `attributes` field, and one about a whole
addon is a `metadata.cue` block, so each is stored and validated as data rather than parsed out of comments.

## Motivation

### 1. References and dependencies across addons are strings

The biggest gap. An addon that needs another addon's thing takes its name, or its endpoint and a Secret name, as
free text. Nothing checks the name exists, nothing lists what does, nothing waits for it, and nothing knows that
two addons are now coupled.

| Addon (1.12 revamp) | What it points at | How, today | What goes wrong |
| --- | --- | --- | --- |
| spire 1.0.0 | a CloudNativePG database; a cert-manager `ClusterIssuer` | `datastore.postgres: {host, passwordSecret: {name, key}}`, `upstreamAuthority.certManager.issuer` as strings | a typo renders, the chart starts, the server crash-loops; VelaUX offers a text box |
| clickstack, vector | ClickHouse and MongoDB | endpoint URL plus Secret name, typed per sink | the same endpoint typed into each consumer; moving the database means finding each one |
| kubescape | its backend | a Config by name | the Config picker lists only shared Configs in `vela-system` |
| rook-ceph 1.0.0 | snapshot-controller | a scenario dependency (`snapshots`), `snapshotController: "existing"` escape | only works when the dependency comes from the same registry; a scenario-enabled dependency gets default parameters (tracker: "A dependency enabled by scenario gets default parameters") |
| kserve | knative | a docs note: "Knative mode needs the knative addon" | nothing refuses the mode without it |
| datadog-operator, gitea, kargo | a credentials Secret in the tool's namespace | a copy Job that may create any Secret there | a Job with broad Secret access per addon, for what is a reference |
| loki, velero, harbor, cloudnative-pg | an object store | four parameter shapes for the same four facts (the first draft's table) | a platform team types SeaweedFS's endpoint four times |
| every addon with a dependency | another addon | `dependencies: [{name, version}]` | before 1.12 the first registry with the name won whatever its version (official grafana 0.4.4 over a local 1.0.0); 1.12.0 picks registry and version together, the addon's own registry first (kubevela#7927); still, no registry can be named, and nothing waits for the dependency's health |

What's missing is a **typed reference**: "an object of kind X", "a Config of template Y", "something that provides
capability Z". With the type known, KubeVela can do four things it can't do with a string:

| | With a typed reference |
| --- | --- |
| **Dependency resolution** | a capability reference is satisfied by any provider; the addons that would provide it are listed, across registries, by version range, optional per scenario |
| **Ordering** | the consumer waits until the target exists and is healthy, rather than starting and crash-looping |
| **Discovery** | VelaUX's picker lists real candidates in scope; today `+ui:optionsFrom` reaches shared Configs in `vela-system` only |
| **Validation** | a dangling name, or a name of the wrong kind, waits, or is refused, with a message naming both ([States](#states)) |

Past references, **capabilities** (this KEP's first draft): an addon declares what it provides (rook-ceph an object store and
block storage, cloudnative-pg postgres, cert-manager a certificate issuer), consumers ask for the kind of thing,
and providers publish their connection details in one standard shape: an endpoint and a Secret name, never values.

### 2. Markers that only change drawing

The `+ui:` hints (kubevela#7830) change how VelaUX draws a field. Several things addons need are rules, not drawing,
and today each addon enforces them in CUE or a Job, or doesn't.

| Need | Addon evidence | Today |
| --- | --- | --- |
| A field holds a secret: only a reference, never a literal, nothing in the ResourceTracker or revision | spire refuses `dataStore.sql.password` in `values` by name; fluxcd's helm-repository template is `sensitive: false` though it holds a password, so VelaUX's API echoes it; `config.#ReadConfig` puts gitea's token into the step's evaluated value | per addon, by hand, or not at all |
| A field can't change on upgrade | spire's `trustDomain` (every ID is issued under it); Rook's StorageClass `parameters` | spire checks `context.addon.previousParameters` in CUE; `+immutable` exists for definition parameters in Applications but not addon parameters |
| A field names something of a kind | everything in gap 1 | free text |
| A destructive switch needs a deliberate yes | Rook's `cleanupPolicy.confirmation: yes-really-destroy-data`, Longhorn's `deletingConfirmationFlag` | rook-ceph leaves it out entirely; Longhorn maps it to `allowUninstall` and a guard |
| A field or definition only the platform may set | spire's `spiffe-id` (`admin`, `downstream`), `federation`; Cluster API's `cluster` component | the definition refuses outside `vela-system` in CUE, or relies on the namespace restriction |
| A definition renders cluster-scoped kinds for app namespaces | rook-ceph's `block-pool` and `filesystem` render a StorageClass | refused outside `vela-system` unless the Application's Namespace lists the kind, or the definition does and the platform has turned that on (1.12) |
| A value differs per target cluster | SPIRE's `clusterName` (the `k8s_psat` key) and trust domain per cluster (its Q3); Cluster API per workload cluster | one value for every placement cluster |

### 3. Lifecycle written as policy objects

| Need | Addon evidence | Today |
| --- | --- | --- |
| Refuse a disable while in use | rook-ceph (Ceph CRs, PVs of its drivers), kubevirt (VMs), cluster-api (Clusters), spire (hand-made ClusterSPIFFEIDs), kubescape (its APIService ordering, reusing rook's marker) | a marker ConfigMap (`rook-ceph-in-use`) plus one ValidatingAdmissionPolicy and binding per kind refusing its DELETE, around 60 lines of CUE per addon, ordered by the GC so the marker goes first |
| Say what's kept on disable | spire's `keepDataOnDisable` (the CA key and datastore go with the namespace), gitea's volume claim, Rook's disks and `/var/lib/rook` | a parameter per addon plus a `garbage-collect never` rule; objects a `never` rule keeps lose `app.oam.dev/name`, so the next enable refuses them without `take-over` (kubevela#8064) |
| Take over or refuse an existing install | the shared install's `owners` check and `handover` (`hack/addon-install/check.cue`); fluxcd 4.0.0 taking 3.x's CRDs; traefik's `mapAPIs` | the shared install's Jobs, per installer |

### 4. Health and status (referenced, not re-scoped)

Child-object status, `observedGeneration` and status after a failed workflow are real gaps too, but KEP-2.30
(opt-in kstatus health) and the deferred kstatus kind rules (per-kind readiness as Configs of a `kstatus-rules` template) cover them. This KEP only consumes health: "wait until healthy" means
whatever health those give the target. It adds no health rules of its own.

## What exists, and why it's not enough

| Mechanism | Where | What it gives | Why it doesn't answer this |
| --- | --- | --- | --- |
| `dependencies` in `metadata.yaml` / `metadata.cue` | `pkg/addon`, KEP-2.33 | installs a named addon first, per scenario | names one addon; no registry; no capability; no health wait. `vela addon disable` refuses while another enabled addon's recorded plan depends on it, but `kubectl delete` and an upgrade don't |
| `+ui:optionsFrom=configs:<template>` | VelaUX | a picker of Configs | shared Configs in `vela-system` only; nothing checks the value |
| `+ui:requiresAddon=<addon>` | kubevela#7830 | draws a field disabled until the addon is on | drawing only; names an addon, not the thing |
| `// +immutable` | `pkg/webhook/.../application/immutable.go` | refuses a changed definition parameter in an Application (bypass `app.oam.dev/force-param-mutations: "true"`, every field at once) | not addon parameters, not Config properties |
| `checkAddonHasBeenUsed` | `pkg/addon/utils.go` | refuses a disable while Applications use the addon's definitions | definitions only, not the objects the tool manages |
| ConfigTemplate `sensitive` | `config.oam.dev` | the whole Config in a Secret | all or nothing; VelaUX still echoes; a template left `sensitive: false` over a password is returned by `#ReadConfig` (a sensitive one is refused) |
| `definition.oam.dev/allowed-cluster-scoped-types` on a system definition | 1.12, `pkg/scopeconfine`, off unless `controllerArgs.enableDefinitionClusterScopedTypes` | the cluster-scoped kinds a definition may render for Applications anywhere | it does; see [`clusterOutputs`](#clusteroutputs) |
| `spec.restrictions.namespaces` on definitions | 1.12 | a definition usable only from named namespaces | whole definitions only |
| KEP-2.42's `#CheckDependencies` / `#CheckDependents` | drafted | a step and admission over the addon graph | proposed for promotion pipelines; not wired into enable, upgrade or disable |

## Goals

1. A parameter can say **what kind of thing it names**, and KubeVela lists, validates, orders on and passes in
   that thing.
2. A **capability** (a contract, as the first draft set out) can be met by an addon, by a component in an Application, or by a Config
   written by hand, and consumed by an addon or a definition without knowing which.
3. Addon **dependencies** resolve across registries by version range, by addon or by capability, per scenario,
   with a health wait and a dependents check.
4. **Markers that are rules**: each one is enforced at admission or render, and VelaUX draws from the same marker.
5. **Lifecycle as data**: in-use refusal, retention and existing-install handling declared in `metadata.cue`, so
   the per-addon guard Jobs, marker ConfigMaps and admission policies go.
6. **Nothing secret is rendered**: references only, checked, so no Secret value reaches the Application, its
   revisions or the ResourceTracker through an interface.
7. An addon can **ask for the kind of thing it needs** without knowing who supplies it or whether one exists: KubeVela
   uses the platform's choice, creates it as a visible component, and fills in its details.
8. Small pieces ship alone: `+sensitive`, `+secretRef`, `+immutable` and `inUse` are each useful in 1.14's first phase without
   the rest.

## Non-Goals

- **Health rules.** KEP-2.30 and the kstatus kind rules own them.
- **Creating anything from a reference.** `+ref` and `+inject` only connect to what exists. Creating is `+require`'s,
  and always shows as a component (D25).
- **Guessing between providers.** With several and no platform default, enabling stops and asks (D24).
- **Installing a provider unasked.** With none installed, enabling stops and lists the addons that could supply it.
- **Moving data.** Changing provider on a running addon is refused; copying a bucket or database is the operator's job.
- **Trait to component matching.** KEP-2.35 owns it; this KEP uses its matching rule for contracts.
- **The definition schema as an object.** KEP-2.41 owns it; the markers here join its closed vocabulary.
- **Lifecycle hooks on definitions.** KEP-2.40's `#apply` / `#delete` cover them.
- **Who may use a definition.** KEP-2.37 owns it; this KEP says which of its grants a reference needs.
- **Project-scoped contracts.** Contracts are platform-wide only: ConfigTemplates in `vela-system`, from the
  `capabilities` addon or the vela-core chart (D21). A contract a project defines for itself is future work, taken up
  if asked for. Projects still provide to themselves through component providers, which write Configs of a platform
  contract in their own namespace.

## Proposal

What each piece is and why. The exact grammar, types, order of work and messages are in [spec.md](spec.md).

### The vocabulary

| Name | On | Value | Enforced at | VelaUX |
| --- | --- | --- | --- | --- |
| `+ref=<target>` | a parameter | `{name, namespace?}` of the target | render (refuse wrong type, wait on missing), admission (warn) | picker of candidates in scope |
| `+require` | a contract-typed field in an addon's template | the contract, plus a `request` | enable (choice and plan), render (waits until healthy) | a choice of provider, and what will be created |
| `+inject=<scope>:<name>` | a contract-typed field in a template | the contract | render (mapped, allowed, healthy) | shown on the addon or definition page |
| `+secretRef[=<keys>]` | a parameter | `{name, key?}` or a name | admission (shape), render (exists, keys present) | Secret picker in the namespace it's read from |
| `+sensitive[=<ref field>]` | a parameter or ConfigTemplate property | refused as a literal | admission | masked; never echoed |
| `+immutable` | a parameter or ConfigTemplate property | refused when changed | admission, addon upgrade | locked on edit |
| `+confirm=<text>` | a parameter | change to a non-default needs the text | admission, addon enable and upgrade | typed confirmation |
| `+platformOnly` | a parameter | a non-default refused outside the platform | admission | hidden outside the platform |
| `+perCluster` | an addon parameter | overlaid per cluster through `clusters: [{name, parameters}]` | addon render | a per-cluster table |
| `attributes.clusterOutputs` | a definition | cluster-scoped kinds it may render | resource keeper admission | |
| `attributes.provides` | a definition | capabilities its outputs meet | definition admission, render | listed as a candidate |
| `provides` | `metadata.cue` | capabilities the addon provides | enable, lint, docs | "Provides" on the addon page |
| `dependencies[].capability`, `.registry` | `metadata.cue` | extends KEP-2.33's entries | enable, upgrade, disable | "Needs" on the addon page |
| `lifecycle.inUse`, `.retention`, `.existing` | `metadata.cue` | lifecycle rules | disable, enable | disable dialog |

The field markers are parsed where `+ui:` hints are today (`pkg/schema/hints.go`), but they are not `+ui:` hints:
a `+ui:` hint may be dropped without changing what's admitted, a marker here may not. With KEP-2.41 they join the
DefinitionSchema's closed marker vocabulary, so the SDK generators type them (a `+secretRef` field is a
`SecretKeyRef`, not a `string`) and a platform schema can require them.

### Typed references

#### Targets

| Target | Written | Satisfied by | Example |
| --- | --- | --- | --- |
| An object of a kind | `+ref=kind:<group>/<version>/<Kind>` (core: `kind:v1/ConfigMap`) | an object of that kind, cluster-scoped, or in the namespace the consumer runs in | spire's `issuer`, `kind:cert-manager.io/v1/ClusterIssuer`; kargo's `Project`; volcano's `Queue` |
| A Config of a template | `+ref=config:<template>` | a Config of that ConfigTemplate | kubescape's backend; datadog's `datadog-credentials` |
| A capability | `+ref=capability:<name>[@<version>]` | a provider of the contract: a Config of it, or a component in the same Application whose definition `provides` it | spire's `datastore`, `capability:postgres`; loki's `objectStore` |

#### The value: `{name, namespace}` from the start

Every reference is written `{name, namespace?}`, never a bare string, so a reference that later points at another
namespace changes a value, not a parameter's type:

| Target | Shape | `namespace` |
| --- | --- | --- |
| a cluster-scoped kind (`ClusterIssuer`, `StorageClass`) | `{name}` | refused: the target has none |
| a namespaced kind, a Config, a capability | `{name, namespace?}` | unset means the namespace the consumer runs in; `vela-system` reaches a shared provider |
| a sibling component | `{component}` | refused: siblings share the Application's namespace |

VelaUX always writes both fields for a namespaced target, so what a person picked is what's stored. The CLI takes
them as two parameters: `datastore.name=platform-db datastore.namespace=vela-system`. Any namespace other than the
consumer's own or `vela-system` needs KEP-2.37's `read` grant ([Security](#security)); until 2.37 lands, those two
are the only ones resolved, and another is refused at admission.

A sibling has a field of its own so that it can't be taken for a Config of the same name (proposed, P3; D14 had `{name}`
for both).

The marker checks the shape: lint refuses a `+ref` on a string field, and a `namespace` on a cluster-scoped
target. A `+ref` has no default: a consumer that wants a provider chosen for it uses [`+require`](#requirements-and-injection).

Options narrow a target, separated by `;`, with `where` always last:

```cue
// +ref=kind:cert-manager.io/v1/Issuer;scope=namespace
issuer?: {name: string, namespace?: string}
// +ref=config:object-store;scope=shared
store?: {name: string, namespace?: string}
// +ref=kind:v1/Secret;where=object.type == 'kubernetes.io/tls'
tlsSecret?: {name: string, namespace?: string}
```

| Option | Values | Default |
| --- | --- | --- |
| `scope` | `namespace` (the consumer's), `project` (its project's namespaces, KEP-2.36), `shared` (`vela-system`), comma-joined | the consumer's namespace and `vela-system`, plus its project's with KEP-2.36. It limits what's accepted and listed; an unset `namespace` is always the consumer's own |
| `where` | a CEL expression over `object` | none |
| `ready` | `healthy` (wait for it), `exists` (only check it's there) | `healthy` |

#### What a reference resolves to

The consumer's template reads what it referenced through `context.refs`, at the path of the parameter. For a kind
it's the object's identity; for a Config or capability it's the contract's properties, never a Secret value:

```cue
// in a consumer template, with parameter.datastore: {name: "orders-db-postgres", namespace: "payments"}
context: refs: datastore: {
	kind:      "Config"
	name:      "orders-db-postgres"
	namespace: "payments"
	value: {                                   // the postgres contract, v1alpha1
		endpoint: "orders-db-rw.payments.svc:5432"
		database: "app"
		sslMode:  "require"
		credentials: {secret: "orders-db-app", keys: {username: "username", password: "password"}}
	}
}
```

| Decision R1 | |
| --- | --- |
| **Decided (D2)** | References are resolved before render and handed in as `context.refs`: by the controller for a component, and by whoever enables it for an addon, whose template the controller never renders ([spec](spec.md#in-an-addons-template)) |
| Rejected: a source per contract (the first draft's `capability/v1alpha1/object-store` source) | every consumer writes the same source block; the source can't see a sibling component as a provider; kept as the way a hand-written Application reads a Config it doesn't take as a parameter |
| Rejected: `$(component.<name>)` expressions | untyped: the expression can't say it wants a postgres, and nothing lists candidates |

#### States

```mermaid
stateDiagram-v2
  [*] --> Unresolved: render starts
  Unresolved --> Missing: no target by that name in scope
  Unresolved --> WrongType: a Config or component by that name, not of the type
  Unresolved --> Refused: a namespace it may not read
  Unresolved --> Pending: found, not healthy yet
  Unresolved --> Bound: found and healthy (or ready: exists)
  Missing --> Unresolved: next reconcile
  Pending --> Unresolved: next reconcile
  WrongType --> [*]: component fails
  Refused --> [*]: component fails
  Bound --> [*]: render proceeds with context.refs
```

| State | Component | Message |
| --- | --- | --- |
| **Bound** | renders | |
| **Pending** | waits, not dispatched | `datastore: waiting for Config payments/orders-db-postgres to be healthy` |
| **Missing** | waits, with a condition; after `--reference-missing-timeout` (default 10m) the condition `ReferencesResolved` says `Missing`, and it keeps checking | `datastore: there is no postgres provider payments/orders-db-postgres. In payments: billing-db-postgres; in vela-system: platform-db-postgres. Addons that provide postgres: cloudnative-pg` |
| **WrongType** | fails | `datastore: payments/logs is a Config of capability-object-store-v1alpha1, not capability-postgres-v1alpha1` |
| **Refused** | fails | `datastore: an Application in payments can't refer to orders; use its own namespace or vela-system` |

Missing waits rather than fails because GitOps applies in any order, and the provider may be on its way (a
sibling component, or a Config in the same sync). Wrong type never clears without someone changing the
Application, so it fails at once. That's KEP-2.42's wait versus fail split, applied to references.

Admission checks what it can without waiting: a wrong type is refused, a missing target is a warning (the
Application is admitted, and the warning names it), since admission can't tell a typo from an order.

#### Ordering

A reference to a sibling component adds a `dependsOn` edge, so a component never renders before what it reads.
A reference to anything else is waited on as above. Writing both a reference and an explicit `dependsOn` is
allowed and means the same thing.

#### Discovery

VelaUX's picker for a `+ref` field lists candidates in scope, as the person filling the form, through their
impersonated client, so they see what they may read:

| Group in the picker | From |
| --- | --- |
| In this application | sibling components whose definition `provides` the capability |
| In this namespace | objects of the kind, or Configs of the template or contract, in the deploy namespace |
| In this project | the same, in the project's other namespaces the project may `read` |
| Shared | `vela-system` |
| None yet | the addons that would provide it, from the registries' `metadata.cue`, with Enable; for a Config, New, opening the template's form |

Each candidate shows its namespace, its health and, for a Config, the addon or component that wrote it; picking one writes `{name, namespace}`. `+ui:optionsFrom` keeps
working; `+ref=config:x` implies `optionsFrom=configs:x` with the scopes above, and `+ui:requiresAddon` is derived
from a capability dependency rather than written.

### Capabilities

The first draft's capabilities stand, with three changes: consumers take a capability through `+ref`, a component can
be a provider, and the contract's common envelope is fixed.

#### Contracts

A contract is a ConfigTemplate in `vela-system`, labelled `capability.oam.dev/name` and
`capability.oam.dev/version`, owned by the KubeVela project in a catalog `capabilities` addon. (They were to move to the
vela-core chart in phase 2. Proposed, P11: they stay, since Helm refuses to take over objects another owner made.) Contracts are cluster-wide and platform only (D21): a ConfigTemplate of a contract's labels
outside `vela-system` is not a contract, and lint and admission refuse one carrying the labels. The first draft's rules all stand: references never values, a breaking change is a new template,
fields only every provider can fill.

Every contract carries the same envelope, so tools, VelaUX and multi-cluster distribution treat them alike:

```cue
endpoint: string                      // where it is
reach:    *"cluster" | "network"      // reachable only inside its cluster, or from others
credentials?: close({secret: string, keys: [string]: string}) |   // which key of the Secret holds what
	close({identity: true})                                       // no keys: workload identity gets in
```

Each contract's full schema, what its `keys` may hold, and what the catalog's providers have to map are in
[contracts.md](contracts.md).

Each contract fixes the names allowed in `keys`. Without them a consumer can't use a provider it wasn't written for:
none of the six `connection` sources in the catalog today (cloudnative-pg, mysql, valkey, clickhouse, mongodb,
rabbitmq-operator) says which key of its Secret holds the password.

A contract names a protocol, not a product, so valkey provides `redis`. It has no broader form: a general `database` or
`queue` would have to drop the details an app connects with.

| Capability | Contract fields beyond the envelope | Providers in the catalog | Consumers |
| --- | --- | --- | --- |
| `object-store` | region, pathStyle, insecure, key names | seaweedfs, minio, rook-ceph `object-store`, a cloud account | loki, velero, harbor, cloudnative-pg, clickstack |
| `postgres` | database, sslMode, CA | cloudnative-pg `cluster` | spire, gitea, kargo, backstage |
| `mysql` | database, sslMode, CA | mysql, vitess | applications |
| `redis` | TLS, cluster mode | valkey | dragonfly, argocd |
| `telemetry` | OTLP protocol, header names | opentelemetry, alloy, clickstack | anything sending traces, metrics or logs |
| `oidc` | issuer URL, client ID | dex, a company's own sign-in | velaux, grafana, argocd, backstage |
| `certificate-issuer` | issuer name, `Issuer` / `ClusterIssuer`, publicly trusted | cert-manager, Vault PKI | spire, harbor, envoy-gateway, argo-rollouts |
| `secret-store` | store name, `SecretStore` / `ClusterSecretStore` | external-secrets, openbao | gitea, kargo, harbor, grafana |
| `clickhouse`, `mongodb` | database, protocol | clickhouse 2.0.0, mongodb | clickstack, vector |
| `metrics-backend`, `logs-backend` | query and write URLs, tenant | prometheus, thanos, loki, clickstack | grafana, vector, fluent-bit |
| `block-storage` | StorageClass name, access modes, snapshot class | rook-ceph `block-pool`, longhorn | databases, kubevirt |

#### Providers

Three kinds, all producing a Config of the contract:

| Provider | How | Who writes the Config |
| --- | --- | --- |
| An addon | `provides` in `metadata.cue`, the Config in its template under the scenario | the addon's Application, as in the first draft |
| A component | `attributes.provides` on its definition, and a `provides` block in its template mapping its `outputs` to the contract | **vela-core**, from the component's outputs, once it's healthy |
| A person | `vela config create <name> --template <contract>` | them |

A definition that provides:

```cue
"object-store": {
	type: "component"
	attributes: {
		workload: definition: {apiVersion: "ceph.rook.io/v1", kind: "CephObjectStore"}
		provides: [{capability: "object-store", version: "v1alpha1"}]
	}
}
template: {
	...
	// the contract's properties, from the component's outputs and parameters, once it's healthy
	provides: "object-store": {
		endpoint:  "http://rook-ceph-rgw-\(context.name).rook-ceph.svc"
		pathStyle: true
		credentials: {
			secret: context.outputs.user.status.info.secretName        // a name, never a value
			keys: {accessKey: "AccessKey", secretKey: "SecretKey"}
		}
	}
}
```

The mapping is in the template because `attributes` is read without it, and can't see `parameter` or `context` (proposed,
P1; this KEP first had it as `attributes.provides[].from`).

vela-core writes the Config `<component>-<capability>` in the Application's namespace (or `vela-system` for an Application
there), labelled with the Application and component, recorded in its ResourceTracker, and deleted with the component. It isn't
named after the component alone (proposed, P2): a Config writes a Secret of its own name, and a component's own Secret often
has that one, as the catalog's Valkey does. It checks the mapping against the contract with KEP-2.35's rule: unify at definition admission (fits, does not fit,
unknown), and at render against the value, where render is the authority.

| Decision C1 | |
| --- | --- |
| **Decided (D5)** | vela-core writes a provider component's Config from `attributes.provides`; the definition never renders it |
| Rejected: the definition renders the Config itself (rook-ceph 1.0.0's `capability: {name}`) | each provider repeats the labels and template ref, can render a value into it, and a namespace Application can't write to `vela-system` |
| Rejected: no Config, consumers read the component's outputs | a consumer in another Application, or an addon, couldn't find it; the picker would need a second source |

#### Consumers

A consumer is a parameter with `+ref=capability:<name>` and a dependency entry naming it:

```cue
// loki parameter.cue
// +usage=Keep chunks in this object store. Unset keeps them on a volume
// +ref=capability:object-store@v1alpha1
objectStore?: {name: string, namespace?: string}
// +usage=The bucket in it, made beforehand
// +ui:showWhen=objectStore != null
bucket?: string
```

```cue
// loki template.cue, reading context.refs
if parameter.objectStore != _|_ {
	let S = context.refs.objectStore.value
	_values: loki: storage: s3: {endpoint: S.endpoint, region: S.region, s3ForcePathStyle: S.pathStyle}
}
```

Each consumer keeps its released parameters, with the capability as the new way in, winning when both are set
(the first draft's D4).

### Requirements and injection

`+ref` covers a consumer whose user knows which provider to name. An addon that needs an object store often can't know
that: not what's installed, nor whether a store exists yet. It says what it needs, and KubeVela does both halves, the
creating and the connecting:

```cue
// thanos template.cue
// +require
store: intf.#ObjectStore & {request: {bucket: "thanos", secretNamespace: "thanos"}}

// +inject=platform:signing-key
signing: intf.#Secret
```

| Marker | Means | Creates |
| --- | --- | --- |
| `+ref=capability:` | the user names one | nothing |
| `+inject=<scope>:<name>` | the author names one, and the platform decides what the name means | nothing |
| `+require` | the author needs one, whoever supplies it | a component, unless the user points at an existing one |

`intf.#<Contract>` is the CUE type of a contract, from a `vela/intf` package registered with both compilers. The rest of
the template reads `store.endpoint`, `store.bucket` and `store.credentials`. As with `+ref` (D7), a `+require` needs its
entry in `dependencies`, `{capability: "object-store", version: "v1alpha1", require: "store"}`, and lint refuses either
alone.

#### Choosing the provider

KubeVela generates one parameter per `+require` field, named after it, so every addon asks the same way. It takes one
of two forms:

```yaml
store: {from: seaweedfs}              # create one with this offering
store: {use: "platform:shared-logs"}  # use this existing one, create nothing
```

The first of these that applies decides, on enable:

| Order | Source | |
| --- | --- | --- |
| 1 | what's recorded for this addon | a running addon never moves because another provider was installed or the default changed |
| 2 | the parameter | refused if it isn't an offering this addon may use; refused if it differs from what's recorded |
| 3 | the platform's default offering | |
| 4 | the only offering there is | |
| 5 | none of these | stop: with several, list the values `from` takes; with none, list the addons that could supply it, with VelaUX offering to enable one |

An **offering** is a named way to meet a requirement. An installed addon whose provider can create inside something that
already exists is an offering under the addon's name. The platform adds its own as Configs in `vela-system`, as
StorageClasses are to volumes:

```yaml
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: archive, namespace: vela-system}
spec:
  templateRef: {name: capability-offering}
  properties:
    capability: object-store
    component: seaweedfs/v1alpha1/bucket
    parameters: {storageClass: cold}
    default: false
    allow: {addons: [thanos, loki]}         # unset: any addon
```

**Installed is not the same as running**: a database addon may be only an operator, with no server behind it. So a
provider says which it does, and maps a request onto its own parameters:

```cue
attributes: provides: [{capability: "object-store", version: "v1alpha1", creates: "within"}]
	// "within" something that exists, or "whole": a new server or store
template: fulfil: "object-store": {
	name:            context.request.bucket
	secretNamespace: context.request.secretNamespace
}
```

`whole` is only offered through a platform offering, since size and storage class are the platform's to choose.

#### Where it's created

In **the addon's own Application**. The provider's addon isn't changed: it supplies the operator and the component type.

```yaml
kind: Application
metadata: {name: addon-thanos, namespace: vela-system}
spec:
  components:
    - name: store                       # added by KubeVela, from +require
      type: seaweedfs/v1alpha1/bucket
      properties: {name: thanos, secretNamespace: thanos}
    - name: thanos                      # the author's
      type: helmchart
      dependsOn: [store]                # added by KubeVela
      properties: {...}                 # store's details filled in once it's healthy
```

```mermaid
sequenceDiagram
  participant U as enable
  participant K as KubeVela
  participant P as provider's operator
  U->>K: thanos, store.from=seaweedfs
  K->>U: plan: creates bucket thanos with seaweedfs
  K->>K: write addon-thanos with component store
  K->>P: apply store
  P->>P: bucket, and its Secret in thanos's namespace
  P-->>K: healthy
  K->>K: write store's connection Config (D5), fill thanos's properties
  K->>K: apply thanos
```

- **The plan shows it first.** The enable form, the CLI and a dry run name what will be created, and with what.
- **It's an ordinary component**, with its own health, status and garbage collection. No claim CRD, no new controller.
- **The credentials Secret lands in the consumer's namespace**, `request.secretNamespace`, since a pod can't read one from
  another. A provider whose operator can't write there is refused as an offering, naming the namespace.
- **With `use`, no component is added.** Only the filling in happens.
- **Data is kept on disable by default**, as a generated `lifecycle.retention` entry; wiping needs `--acknowledge`. A
  provider's addon can't be disabled while a component it supplies exists.
- **Choosing reads the cluster**, so it runs after KEP-2.33's plan, as reference resolution does, and the plan stays
  free of discovery.

#### Values that arrive late

An addon's template is rendered on enable, before the store exists. So a field of a `+require` or `+inject` is a handle
there: it renders as a generated expression in the stored Application (`$(refs.store.endpoint)`), which the controller
resolves from `context.refs` when it renders the component. It can be passed on or put inside a longer string. It can't
be compared, measured, encoded or used in an `if`, and lint refuses that. The generated parameter is known on enable, so
a template may branch on `parameter.store.from` or `.use`.

#### Secrets

`intf.#Secret` is lookup only, and the credentials of every other contract have the same two forms:

| Form | Gives | Where it may go |
| --- | --- | --- |
| `secret.ref` | `{name, key}` of a Secret in the consumer's namespace | anywhere a chart or pod takes a reference |
| `secret.value` | a placeholder, swapped for the value as the object is applied | the data of a Secret; elsewhere it's refused, naming `ref` |

The value never enters CUE, the Application, its revisions or the ResourceTracker: the swap comes after
`resourceKeeper.Dispatch` has recorded the object, and `StateKeep`, which re-applies from the record, makes the same swap.
The last-applied annotation and the render hash are taken from the placeholder copy, the hash with the provider's version
of the secret added, so a rotation is applied.

Helm charts depend on the installer:

| Installer | `ref` | `value` |
| --- | --- | --- |
| Flux, vela | yes | yes, through a generated values Secret and `valuesFrom` |
| Argo CD | yes | refused on enable: its Application has no `valuesFrom`, so the value would be readable there |

On the vela installer `value` waits for a fix: a Secret the chart itself renders is recorded in the ResourceTracker in
full unless apply-once is on (from reading the source, not yet reproduced).

#### Names and scopes

Addons **register** by being enabled, through `provides`; the platform **maps** a name to something real; a template
**uses** the name. Registering alone hands nothing out.

| Scope | Whose map | Available |
| --- | --- | --- |
| `platform:` | the platform's, in `vela-system` | phase 4 |
| `tenant:`, `project:` | those of the Application using the definition, not of its author | with KEP-2.36 |

- **The scope is always written, and nothing falls back.** A missing `project:signing-key` fails rather than becoming the
  Tenant's or the platform's.
- **The environment stays in the map**, not in the name: each entry says what it means per environment.
- **A definition asks only at its own level or below.** One a project wrote can't ask for `platform:` or `tenant:`.
- **A platform or Tenant entry lists who may receive it** (`allow`). Unset means Applications in `vela-system` only,
  because whatever is injected can be read by anyone who can read Secrets in the namespace it lands in.

| Decision Q1 | |
| --- | --- |
| **Decided (D24 to D27)** | `+require` finds or creates, as a component in the consumer's Application; `+inject` and `+ref` only connect; the platform names offerings and a default |
| Rejected: no default provider (D14 as first taken) | every addon would have to name a product, or make its user know what's installed |
| Rejected: depending on a named addon (`seaweedfs`) | ties each consumer to one product, and an enabled operator doesn't mean a store exists |
| Rejected: a claim CRD and controller | the component already has ordering, health, status and garbage collection |
| Rejected: creating silently from `+inject` | hides a cost, and data that goes when the Application does |

#### Ordinary Applications

The same markers on a definition used in a developer's Application come after addons (D28). KubeVela writes an addon's
Application, so it can add the component to the spec; one kept in git would be reverted. There the component is added
at render only, recorded in the revision and shown in status.

### Dependencies

KEP-2.33's `dependencies` entries gain five fields. The entry stays one list, so there's no `requires` beside
`requirements` to confuse:

| Field | Meaning | New |
| --- | --- | --- |
| `name`, `version` | an addon by name and semver range | no |
| `scenario` | the scenarios it applies in | no (KEP-2.33) |
| `capability`, `version` | a contract and its version, in place of `name` | yes |
| `parameter` | the `+ref` parameter that names the provider; the entry applies when it's set | yes |
| `require` | the `+require` field the entry covers, in place of `parameter` | yes |
| `registry` | the registry to take the addon from; unset, as 1.12 resolves it (kubevela#7927): the addon's own registry if it has the dependency, else the others | yes |
| `optional` | listed and offered, never installed or refused on | yes |

```cue
// rook-ceph metadata.cue
dependencies: [
	{name: "snapshot-controller", version: ">=1.0.0", scenario: "snapshots-addon"},
]
provides: [
	{capability: "block-storage", version: "v1alpha1", via: "rook-ceph/v1alpha1/block-pool"},
	{capability: "object-store", version: "v1alpha1", via: "rook-ceph/v1alpha1/object-store"},
]

// kserve metadata.cue
dependencies: [
	{name: "knative", version: ">=1.0.0", scenario: "knative"},
	{name: "envoy-gateway", scenario: "llm-envoy-gateway"},
]

// clickstack metadata.cue
dependencies: [
	{capability: "clickhouse", version: "v1alpha1", parameter: "clickhouse"},
	{capability: "mongodb", version: "v1alpha1", parameter: "mongodb"},
]
```

`provides[].via` names the definition (a crate member, by KEP-2.32's `crate/line/name`) whose components provide
it, for an addon that provides through its definitions rather than its own install.

| Decision P1 | |
| --- | --- |
| **Decided (D7)** | Explicit both ways: a `+ref=capability:` parameter needs a dependency entry naming it, and the entry's `parameter` must be a `+ref` of that capability; lint refuses either alone |
| Rejected: derive the dependency from the marker | behaviour inferred from a comment; the scenario and version would have to be guessed |
| Rejected: the first draft's separate `requires` block | reads like `requirements`, and splits one question ("what does this addon need?") across two lists |

#### Resolution

| Entry | On enable | On upgrade | On disable of the target |
| --- | --- | --- | --- |
| addon, applies | installed first, from `registry` or as 1.12 resolves it; only `clusters` is passed to it, as today | installed if newly applying; left if no longer applying (KEP-2.33) | refused while this addon is enabled, naming it |
| addon, `optional` | listed | listed | not refused |
| capability, applies | the named provider must resolve (Bound or Pending); none: refused, listing the addons that provide it and `vela config create --template` | the same | the provider's disable is refused while this addon names it |
| capability with `require` | an offering must be [chosen](#choosing-the-provider); none: refused, listing the addons that could supply it | the recorded choice stands | refused while a component it supplies exists |

Enable never installs a provider's addon on its own (the first draft's D5): which store to run is the platform's
choice. What `+require` creates is a component of a provider already installed.

#### Health wait and the dependents check (from KEP-2.42)

An addon's Application gets a generated first step, `check-addon-dependencies`, that waits until each applying addon
dependency is enabled, in range and healthy, and each capability reference is Bound. It's KEP-2.42's
`#CheckDependencies`, over the same graph, so a dependency that is enabled but still starting no longer races the
dependent's chart.

`#CheckDependents` becomes the check on upgrade and disable. `vela addon disable` has the disable half already; this puts it
in admission and adds the upgrade: upgrading cert-manager to 4.0.0 is refused while spire
declares `cert-manager >=3.0.0, <4.0.0`, naming spire. It fails rather than waits, since it never clears on its own.
Both read the addon graph from what is enabled on the hub and from registry metadata, and run in the CLI, VelaUX
and the admission of addon Applications, so a GitOps write of an addon Application is checked too.

### Compiler markers

#### `+secretRef` and `+sensitive`

```cue
// +usage=The Secret holding the Postgres password
// +secretRef=password
passwordSecret: {name: string, key: *"password" | string}

// +usage=Deprecated: give passwordSecret
// +sensitive=passwordSecret
password?: string
```

| Marker | At admission | At render | VelaUX |
| --- | --- | --- | --- |
| `+secretRef[=<keys>]` | the shape is `{name, key?}` or a name | the Secret exists in the namespace the consumer runs in (or is distributed there) with the keys named; Missing waits as a reference does | a Secret picker in that namespace, offering Configs whose Secret fits, free text kept |
| `+sensitive[=<ref field>]` | a literal is refused, naming the reference field to use | | masked; never returned by VelaUX's API |
| `+sensitive` on a ConfigTemplate property | | comes through the Config's `propertiesFrom`; `config.#ReadConfig` never returns the value | masked, never echoed (fluxcd's helm-repository) |

What a `+secretRef` names is passed through to the tool as a name: the template never reads the value. KEP-2.40
carries the same rule into compositions: a value read from a sensitive key is marked, and may reach only a Secret
or `#WriteSecret`.

| Decision S1 | |
| --- | --- |
| **Decided (D8)** | Two markers: `+secretRef` is the reference, `+sensitive` guards a field that must never hold a literal, pointing at its reference |
| Rejected: one `+sensitive` that a mutating webhook lifts into a Secret, rewriting the field | GitOps sees the spec change on every sync, and the literal still sits in git |
| Rejected: `+sensitive` alone, values allowed but kept out of the ResourceTracker | the Application spec and its revisions are stored too; the value is already where it shouldn't be |

`+sensitive` on a released addon parameter warns for one minor release, then refuses, so a team on the literal has
a release to move.

#### `+immutable`

Already enforced for definition parameters in Applications. This KEP extends it to:

| Surface | Compared against | Bypass |
| --- | --- | --- |
| addon parameters, on enable with changed parameters and on upgrade | the parameters it's installed with, from its Secret (`addon-secret-<addon>`), wherever it's enabled from; admission can't see them | `vela addon upgrade --force-mutate <path>=<value>`, recorded in the annotation `addons.oam.dev/forced-parameters` |
| Config properties of a ConfigTemplate | the Config's stored properties | none: write a new Config |
| VelaUX forms | | locked on edit, with the reason from `+usage` |

SPIRE's `trust-domain-unchanged` check and its `context.addon.previousParameters` read go. Rook's StorageClass
parameters stay out of scope here: a StorageClass is immutable in Kubernetes itself, and the addon's rule (a new
line for a parameter change) is a crate-line decision.

#### `+confirm=<text>`

A change to a non-default value needs the text, as an acknowledgement, on the write that makes it:

```cue
// +usage=Wipe the OSD disks and dataDirHostPath when the cluster is deleted
// +confirm=yes-really-destroy-data
wipeOnDelete: *false | bool
```

| Where | How it's given |
| --- | --- |
| CLI | `vela addon enable rook-ceph wipeOnDelete=true --acknowledge wipeOnDelete=yes-really-destroy-data` |
| Application | an entry in the annotation `app.oam.dev/confirm`, added by the update that changes it ([form](spec.md#bypasses)) |
| VelaUX | a dialog asking for the text |

It reuses KEP-2.33's `--acknowledge`, which already takes a `breaking` boundary's name, so one flag covers both; `disable`
gains it. The check runs only on the transition, and an acknowledgement counts only on the write that adds it, so one left
in git doesn't cover the next change.

#### `+platformOnly`

A field whose non-default value only the platform may set:

```cue
// spire/v1alpha1/spiffe-id
// +usage=Give the pods SPIRE server admin rights
// +platformOnly
admin: *false | bool
```

Until KEP-2.37: "the platform" is an Application in `vela-system`. With KEP-2.37: holding the definition's
privileged grant. A whole definition that only the platform may use needs no marker: that's
`spec.restrictions.namespaces: [vela-system]` today, and KEP-2.37's privileged label after it.

#### `clusterOutputs`

> **Proposed: build nothing here (P4).** 1.12 has this already, as the annotation
> `definition.oam.dev/allowed-cluster-scoped-types` on a definition in `vela-system`, once the platform sets
> `controllerArgs.enableDefinitionClusterScopedTypes`. rook-ceph's definitions would take the annotation. What follows is D9
> as decided, kept until that's settled.

```cue
"block-pool": {
	type: "component"
	attributes: clusterOutputs: ["storage.k8s.io/StorageClass", "snapshot.storage.k8s.io/VolumeSnapshotClass"]
	...
}
```

The resource keeper's admission lets a component of this definition dispatch these cluster-scoped kinds from an
Application in any namespace the definition is usable from, and only these. It's honoured only on definitions in
`vela-system`, since it widens what a definition's users may write: an author bounds what their definitions do from
where they write them, KEP-2.37's rule. A StorageClass made this way is labelled with its Application, so two
Applications naming one class conflict at dispatch, as any two owners do.

| Decision O1 | |
| --- | --- |
| **Decided (D9)** | `attributes.clusterOutputs`, data on the definition, honoured on definitions in `vela-system` only |
| Rejected: a field marker `+outputs=<kinds>` (as first sketched) | it describes the definition, not a parameter; and `outputs` already names the CUE field the objects come from |
| Rejected: a global flag | that's `--legacy-cluster-scoped-writes`, all or nothing |

#### `+perCluster`

An addon parameter whose value may differ per placement cluster:

```cue
// +usage=The cluster key in k8s_psat selectors
// +perCluster
clusterName: *"local" | string
```

This is phase 5, and more than a new form: `getClusters` (`pkg/addon`) drops entries that aren't strings today, and the
`addon` component has `placement` rather than `clusters`, so both have to learn it first.

The addon's `clusters` takes entries of `{name, parameters?}`, where `parameters` overlays the addon's own
parameters for that cluster. The same shape is written everywhere (D16):

```yaml
# the addon component in an Application, or vela addon enable --file
clusters:
  - name: local
  - name: eu-1
    parameters: {clusterName: eu-1}
  - name: us-1
    parameters: {clusterName: us-1}
```

```shell
vela addon enable spire trustDomain=prod.example.com \
  --clusters local,eu-1,us-1 --cluster-parameter eu-1.clusterName=eu-1 --cluster-parameter us-1.clusterName=us-1
```

`--cluster-parameter <cluster>.<path>=<value>` writes into that cluster's `parameters`, so the CLI builds the
same list the YAML holds. VelaUX draws the placement clusters as rows, with a column per `+perCluster` parameter.
A bare name in `clusters` (today's form) is still read, as `{name}`.

| Rule | Why |
| --- | --- |
| Only `+perCluster` parameters may appear in a cluster's `parameters`; anything else is refused naming it | a cluster can't quietly change the install's shape (a different chart version, another installer) |
| The overlay is per cluster on top of the shared value, merged as values are (maps merge, lists replace) | one rule, the one Helm values follow |
| The addon renders once; each cluster's overlay goes into an override policy for that cluster | no change to how an addon renders or places |

### Lifecycle

```cue
// rook-ceph metadata.cue
lifecycle: {
	inUse: [
		{kind: "ceph.rook.io/v1/CephCluster"},
		{kind: "ceph.rook.io/v1/CephBlockPool"},
		{kind: "ceph.rook.io/v1/CephFilesystem"},
		{kind: "ceph.rook.io/v1/CephObjectStore"},
		{kind: "ceph.rook.io/v1/CephObjectStoreUser"},
		{kind: "v1/PersistentVolume", where: "has(object.spec.csi) && object.spec.csi.driver.endsWith('.csi.ceph.com')"},
	]
	retention: [{
		name:    "disks"
		what:    "Ceph's data on the OSD disks and in /var/lib/rook"
		default: "keep"
	}]
}
```

#### `inUse`

| Field | Meaning |
| --- | --- |
| `kind` | `<group>/<version>/<Kind>` |
| `namespaces` | where to look; unset, every namespace (or cluster-scoped) |
| `where` | CEL over `object`, to skip what the addon itself made (spire's own `className`) |
| `scenario` | KEP-2.33's, as every entry |

Disabling refuses while any match exists on any cluster the addon is placed on, naming the first few:

```
addon rook-ceph is in use:
  addons: loki, velero
  applications using its definitions: vela-system/platform-data
  on local: CephBlockPool rook-ceph/replicated, PersistentVolume pvc-3f1c, and more
Remove what uses it, or disable it with --force to leave all of that unmanaged.
```

One check covers every reason an addon is in use: Applications using its definitions (`checkAddonHasBeenUsed`),
consumers naming its capability Configs, dependents, and the objects in `inUse`.

##### Two guards: admission first, a finalizer behind it (D10)

The check runs in two places, so a disable is held whether or not admission saw the delete:

| Guard | Where | When it acts | What it does |
| --- | --- | --- | --- |
| **Admission** | vela-core's webhook, on DELETE of an addon's own Application. It's a new webhook: the Application one isn't called on DELETE today | every delete through the API server while the webhook is serving | refuses the delete, naming what's in use. Nothing starts |
| **Finalizer** `addons.oam.dev/in-use-guard` | the Application controller's deletion path, before any garbage collection | a delete that got past admission: the webhook not registered for DELETE, `failurePolicy: Ignore` while it was down, `--use-webhook=false`, or something created in the gap between the check and the delete | holds: deletes nothing, re-checks `inUse` on each reconcile with backoff, and releases once clear |

The controller adds the finalizer to every addon Application whose recorded plan has `inUse` entries,
and drops it from one whose upgrade no longer has any. An addon enabled before 1.14 gets it when it's upgraded to a version
that declares `inUse` (proposed, P10): D22 had the controller add it from the recorded plan, but no plan from before 1.14 can
hold those entries. Until then admission still covers its dependents and the definitions in use. vela-core's own Application finalizer, which does the
garbage collection, waits on it: the guard is checked first in the same deletion path, so no component is removed
while it holds.

```mermaid
sequenceDiagram
  participant P as vela addon disable / kubectl / GitOps
  participant A as admission (webhook)
  participant C as Application controller
  participant G as cluster gateway
  P->>A: DELETE addon-rook-ceph
  A->>G: list inUse kinds on every placed cluster, in parallel
  alt something in use, or a cluster unreachable
    A-->>P: refused, naming what and where
  else clear
    A-->>P: admitted
    P->>C: deletionTimestamp set
    C->>G: re-check inUse (the finalizer)
    alt clear
      C->>C: drop in-use-guard, garbage collect as today
    else in use now (made in the gap, or admission bypassed)
      C->>C: hold: InUse condition, one Event, nothing deleted
    end
  end
```

**Reporting once.** The two never report the same thing twice:

| Case | Who reports | How |
| --- | --- | --- |
| In use at the delete | admission | the refusal; the finalizer never runs, since deletion never started |
| Clear at the delete, still clear | nobody | the finalizer's re-check passes and releases at once |
| Admission bypassed, or something made in the gap | the finalizer | condition `InUse` on the Application (reason and the first few matches), and one Event each time that message changes, never one per reconcile |
| Held, then cleared | the finalizer | the condition goes, one Event, deletion proceeds |

`vela addon disable` and VelaUX read the `InUse` condition when a delete was admitted but the Application is still
there, and show it as the reason, so a person sees the same message whichever guard caught it.

**Many clusters.** Both guards list on every cluster the addon is placed on, in parallel, each with a timeout
(`--in-use-check-timeout`, 20s by default, inside a webhook timeout of 30s, the most Kubernetes allows). An unreachable cluster blocks the disable and is named
(`cannot check eu-2: timeout`), since "couldn't look" is not "nothing there". The finalizer keeps retrying an
unreachable cluster with backoff.

**`--force`.** `vela addon disable --force` writes `addons.oam.dev/force-disable: "true"` on the Application as an
update of its own (so the audit log names who), then deletes it. Both guards honour it: admission lets the delete
through, and the finalizer drops itself without checking. It skips unreachable clusters too, and leaves whatever
is in use unmanaged. On an addon already held by the finalizer, `--force` writes the annotation to the deleting
Application, which releases it. The webhook that refuses updates to a terminating Application (kubevela#7835) lets
that one change through, and only that: adding `addons.oam.dev/force-disable` on a terminating Application that
carries `addons.oam.dev/name` (D23). Any other update to a terminating Application, an addon's or not, is still
refused, and so is the same annotation on a terminating Application that isn't an addon's.

| Decided (D10) | |
| --- | --- |
| **Both** | Admission refuses the delete and names what's in use; the finalizer holds a delete admission never saw |
| Rejected: admission alone | a webhook down, unregistered or set to `Ignore` lets the delete through, and the tool's objects are orphaned |
| Rejected: a finalizer alone | deletion starts before the refusal shows; the Application sits Deleting, which reads as stuck |
| Rejected: the marker and policies, generated by `pkg/addon` | a policy per kind per addon on every cluster, and the ordering still depends on the GC deleting the marker first |

#### `retention`

| Field | Meaning |
| --- | --- |
| `name` | a short name, used by `--acknowledge` |
| `what` | what's kept or lost, as people read it |
| `default` | `keep` or `wipe` |
| `parameter` | the boolean parameter that switches it, if the addon offers one (spire's `keepDataOnDisable`): true keeps, false wipes |
| `objects` | the objects kept, for `keep`: `{kind, name, namespace}` |

VelaUX's disable dialog and `vela addon disable` list each entry before going. A `keep` entry with `objects`
generates the `garbage-collect never` rule the addon writes by hand today, and the objects keep
`addons.oam.dev/name`, so the next enable can adopt them by that label without `take-over`. Dispatch doesn't do that yet (kubevela#8064); it's part
of this phase. A `wipe`
needs `--acknowledge <name>`.

#### `existing`

What the addon does when its tool is already installed by someone else:

```cue
lifecycle: existing: {
	helmReleases: [{name: "rook-ceph", namespace: "rook-ceph"}]
	onExisting: "refuse"          // the default; or "adopt"
}
```

This declares what the shared install's `owners` check reads today (`hack/addon-install/check.cue`), so the
check, the docs and VelaUX's enable form all say the same thing. The mechanism stays in the shared install for
phase 3; moving the takeover into vela-core is a later KEP once installer-neutral CRD ownership (tracker: "KubeVela
records which addon release owns a CRD, whoever applied it") is settled.

## Worked example: a platform's storage and identity

Today (rook-ceph 1.0.0, spire 1.0.0, loki, cloudnative-pg):

```shell
vela addon enable snapshot-controller
vela addon enable rook-ceph
# write a storage Application in vela-system, since block-pool's StorageClass can't come from a namespace
vela addon enable cloudnative-pg
# make a Cluster, read its rw Service name and app Secret name out of the docs
vela addon enable spire trustDomain=prod.example.com \
  datastore.postgres.host=orders-db-rw.payments.svc datastore.postgres.passwordSecret.name=orders-db-app
vela addon enable loki objectStorage.endpoint=http://rook-ceph-rgw-shared.rook-ceph.svc \
  objectStorage.bucket=loki objectStorage.secretRef.name=rook-ceph-object-user-shared-loki
```

With this KEP:

```shell
vela addon enable rook-ceph            # snapshot-controller comes first, from whichever registry has >=1.0.0
vela addon enable cloudnative-pg
vela addon enable spire trustDomain=prod.example.com datastore.name=platform-db-postgres datastore.namespace=vela-system
vela addon enable loki objectStore.name=shared-object-store objectStore.namespace=vela-system bucket=loki
```

```yaml
# the platform's data Application: two providers, written once
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: platform-data, namespace: vela-system}
spec:
  components:
    - name: shared                       # provides object-store: vela-core writes Config "shared-object-store"
      type: rook-ceph/v1alpha1/object-store
      properties: {replicas: 3}
    - name: platform-db                  # provides postgres: vela-core writes Config "platform-db-postgres"
      type: cloudnative-pg/v1alpha1/cluster
      properties: {instances: 3, storageClass: ceph-block}
```

```mermaid
flowchart LR
  subgraph providers
    OS[component shared<br/>rook-ceph/v1alpha1/object-store]
    PG[component platform-db<br/>cloudnative-pg/v1alpha1/cluster]
    CM[addon cert-manager]
  end
  OS -- "provides object-store" --> C1[(Config shared-object-store)]
  PG -- "provides postgres" --> C2[(Config platform-db-postgres)]
  C1 -- "+ref=capability:object-store" --> LOKI[addon loki: objectStore]
  C1 --> VEL[addon velero: objectStore]
  C2 -- "+ref=capability:postgres" --> SP[addon spire: datastore]
  CM -- "+ref=kind:ClusterIssuer" --> SP
  SN[addon snapshot-controller] -. "dependency, scenario snapshots-addon" .-> RC[addon rook-ceph]
```

Disabling rook-ceph now says what's using it (the platform-data components, loki and velero through `shared-object-store`, the
PVs on its drivers) and stops. Moving loki to S3 later is `vela config create aws --template object-store ...` and
`vela addon upgrade loki objectStore.name=aws objectStore.namespace=vela-system`.

## Where each piece is enforced

| Piece | Render | Admission (webhook) | Controller | VelaUX | CLI | `vela def test` / lint |
| --- | --- | --- | --- | --- | --- | --- |
| `+ref` | resolve to `context.refs`; Missing waits, WrongType fails | WrongType refused, Missing warned | `dependsOn` edge for siblings; re-resolves each reconcile | picker by scope | `vela addon enable` checks it | a case sets `refs` as fixture input; lint refuses an unknown target |
| `+require` | waits for the component, then fills its details in | a changed choice refused | | the choice, and what will be created | `<field>.from=`, `<field>.use=`; the plan | lint: dependency entry present, handle never branched on |
| `+inject` | mapped, allowed and healthy, else waits or fails as `+ref` does | scope above the definition's own refused | swaps `value` as it applies | | | a case sets the handle as fixture input |
| `+secretRef` | Secret exists, keys present | shape | | Secret picker | | lint: never read as a value |
| `+sensitive` | | literal refused | | masked | refused | lint: a sensitive field reaching a non-Secret output fails |
| `+immutable` | | Application, Config | | locked | addon upgrade refuses | case for the refusal |
| `+confirm` | | needs the annotation | | dialog | `--acknowledge` | case for both |
| `+platformOnly` | | refused outside the platform | | hidden | | case for both |
| `+perCluster` | override per cluster | | | a row per cluster | `--cluster-parameter <cluster>.<path>=` | |
| `clusterOutputs` | | definition admission: only in `vela-system` | resource keeper admits the kinds | | | |
| `attributes.provides` | the mapping checked against the contract | unify at definition admission | writes and deletes the Config | candidate | | case asserts the Config |
| `provides`, `dependencies` | | addon Application admission: dependents check | `check-addon-dependencies` step | Provides / Needs | enable, upgrade, disable | lint both ways |
| `lifecycle.inUse` | | DELETE of the addon Application refused | finalizer holds a delete admission never saw | disable dialog, `InUse` condition | disable refused; `--force` | |
| `lifecycle.retention` | generates GC rules | | adopts by `addons.oam.dev/name` | disable dialog | listed; `--acknowledge` for wipe | |

## Security

- **References carry names, never values.** A contract has nowhere to put a value, `+secretRef` is a name, and
  `context.refs` holds the contract's properties with credentials by reference. Nothing new reaches the
  ResourceTracker or a revision.
- **An injected value exists in one place.** `secret.value` is swapped in as the object is applied, into Secrets only.
  vela-core holds it in memory while it does, and redacts API server errors that could quote the object. A placeholder a
  user types into a parameter is refused at admission.
- **Injecting shows a secret to a namespace.** Hence `allow` on platform and Tenant entries, closed by default.
- **A literal secret is refused at the door.** `+sensitive` refuses it in the Application, the addon's parameters
  and a Config's ordinary properties, which are the three places KubeVela stores what people type.
- **Who may reference what is KEP-2.37's.** A reference crossing a boundary needs the grant that crossing needs:

  | Reference | Needs |
  | --- | --- |
  | a target in the consumer's own namespace | nothing beyond the Application |
  | a shared provider in `vela-system` (a system-scope contract's Configs) | nothing: shared Configs are readable by every project, as today |
  | a target in another project's namespace | `read` on that project, for the consuming project |
  | a sibling component | nothing |
  | a target on another cluster | not supported; see [Multi-cluster](#multi-cluster) |

  Resolution reads as the Application's project identity once KEP-2.37 lands (vela-core's own until then, limited
  to the consumer's namespace and `vela-system`), so the API server enforces the same boundary.
- **A provider Config redirects data.** Whoever writes an `object-store` Config can point backups at a bucket they
  read. A component writes its Config in its own Application's namespace, never in `vela-system` unless the
  Application is there, so a project can provide to itself, not to the platform.
- **`clusterOutputs` and `+platformOnly` widen or narrow from the platform's side only.** Both are honoured on
  definitions in `vela-system`; a project can't grant itself a StorageClass by writing a definition.
- **`inUse` lists with vela-core's identity at delete time.** The list is by kind across every namespace, which is
  what the per-addon VAPs did, but in one place and only when a disable is asked for. Under
  `--legacy-cross-namespace-reads=off`, this read is vela-core's own and not a definition's, so the restriction
  doesn't apply to it.
- **Escape hatches are visible.** `--force-mutate`, `--acknowledge` and `vela addon disable --force` each leave an
  annotation on the Application (a wipe leaves none: the Application is gone), so the audit log names who skipped what.

## Multi-cluster

| Piece | Hub and spokes |
| --- | --- |
| References | resolved on the hub, where Configs and Applications live. A reference to an object of a kind reads the cluster the component is placed on when it's placed on one cluster; with several, the object must exist on each (each is a separate resolution, and the component waits per cluster) |
| Capability Configs | on the hub; their Secret distributed to the consumer's namespace on each spoke by config distribution, as today. A provider with `reach: cluster` warns when a consumer is placed on another cluster |
| Requirements | the created component follows the consumer's placement, so its provider must be installed on that cluster; several clusters are an open question |
| Dependencies | the addon graph is the hub's; an addon placed on spokes (`clusters`) checks dependency health per placed cluster, through the addon's own status (KEP-2.42's open question, answered by reading where it lands) |
| `inUse` | listed on every cluster the addon is placed on, in parallel through the cluster gateway, each with a timeout; an unreachable cluster blocks the disable unless `--force` |
| `+perCluster` | the reason it exists |

Sources and references read the hub; a reference into another cluster's objects outside the component's own
placement waits on kubevela#7970's cross-cluster reads, and is refused until then.

## Compatibility and migration

### KubeVela versions

| Version | Result |
| --- | --- |
| 1.12, an addon using phase 0 only (contracts addon, Configs, `+ui:optionsFrom`) | works: nothing new is read |
| 1.12 or 1.13, an addon with `provides`, `lifecycle` or a new `dependencies` field | refused: the `metadata.cue` reader refuses unknown blocks (`checkBlocks`) and unknown entry fields. Such addons set `system.vela: ">=1.14.0"` (this answers the first draft's open question 4) |
| 1.12 or 1.13, a definition with a new marker | not enforced: the field keeps its declared type. Safe to ship, though the marker's line shows in the field's description |
| 1.12 or 1.13, a definition with `attributes.provides` or `clusterOutputs` | `vela` refuses the unknown field; an API server given the YAML drops it. Ship it in a 1.14 line of the crate |

### Addons in the catalog

| What an addon has today | Replaced by | Addons |
| --- | --- | --- |
| marker ConfigMap + VAP per kind | `lifecycle.inUse` | rook-ceph, kubevirt, cluster-api, spire, kubescape |
| `context.addon.previousParameters` change check | `+immutable` | spire (`trustDomain`) |
| `values` refusing password paths by name | `+sensitive` on the parameters; the `values` check stays for chart paths | spire, gitea, datadog-operator |
| free-text issuer, store, database, backend | `+ref` | spire, harbor, envoy-gateway, kubescape, kargo, volcano |
| endpoint + Secret per sink | `+ref=capability:` | clickstack, vector, loki, velero, harbor, cloudnative-pg |
| a definition rendering a capability Config | `attributes.provides` | rook-ceph (`object-store`'s `capability`) |
| `keepDataOnDisable` + `never` rule | `lifecycle.retention` | spire, gitea, rook-ceph |
| `allowUninstall` guard | `+confirm` | longhorn (held) |
| a docs note for a mode's dependency | a scenario dependency | kserve (knative) |
| secret copy Job | `+secretRef` resolved where the tool runs, distributed | datadog-operator, gitea, kargo (needs config distribution to follow the Config, rather than a ref-objects copy) |

Each addon moves in a new minor, keeping its released parameters (the catalog's backward compatibility rule), and
raises `system.vela` only when it uses a phase 2 or later piece. A `+ref` parameter is `{name, namespace?}`, so a
released string parameter it replaces stays beside it, deprecated, and the reference wins when both are set (the
first draft's D4); values written before the move still work.

### Definitions

Shipped definitions take markers in place, since a marker is a comment: `+secretRef` on `webservice`'s
`imagePullSecrets` is a candidate, `+sensitive` on `k8s-objects` is not (it can carry anything). Each shipped
definition gaining a refusing marker is a golden-render change and a release note.

## Changes from the first draft

This KEP was first drafted as "Addon Capabilities" (contracts as ConfigTemplates, providers write Configs, consumers
take one by name). It is rewritten in place, under the same number, to cover every interface between addons and
definitions; capabilities are one of them.

| First draft | Now |
| --- | --- |
| **Kept:** a capability is a ConfigTemplate contract, a provider is a Config of it, a consumer names one (its D1); contracts owned by the project, a catalog `capabilities` addon first, then the vela-core chart (D2); references, never values (D3); consumers keep their released parameters, the capability wins (D4); enable never installs a provider (D5) | unchanged, in [Capabilities](#capabilities) |
| **Kept:** phase 1 in the catalog alone, on 1.12 | phase 0 |
| **Kept:** the enable and disable checks, `vela addon list --capability`, the Provides and Needs pages, `reach` | unchanged; the disable check is part of `inUse`'s one message |
| **Changed:** the consumer parameter was a string with `+ui:optionsFrom=configs:` | a `+ref=capability:` parameter of shape `{name, namespace?}` |
| **Changed:** the consumer read a Config through a source per contract | `context.refs`, resolved before render; the source stays for hand-written reads |
| **Changed:** providers were addons and hand-written Configs | components are providers too, through `attributes.provides`, with vela-core writing the Config |
| **Changed:** open question 4 (does 1.12 refuse unknown `metadata.cue` keys?) | answered: it does (`checkBlocks`), so addons using the new blocks set `system.vela: ">=1.14.0"` |
| **Dropped:** a separate `requires` block | capability entries in `dependencies` |
| **Dropped:** `hack/addon-check`'s secret-value scan as the only guard | `+sensitive` and the contract's shape; the scan stays as lint |
| **Added:** typed references to kinds and Configs, dependencies across registries, the field markers, `clusterOutputs`, `lifecycle` | the rest of this KEP |

## Changes on 2026-12-22

| Was | Now |
| --- | --- |
| No default provider per capability (D14), creating on demand a non-goal | `+require`, with platform offerings and a default (D24, D25) |
| Contracts gave a Secret's name | they also say which key holds what |
| "The first registry that has the name wins" | corrected: 1.12.0 resolves version and registry together (kubevela#7927) |

## Relationship to other KEPs

Two seams to keep in step:

- **KEP-2.15** (Operations) holds an addon's removal while a cleanup Operation runs. Both act on the addon's Application as it's
  deleted, and **in use comes first**: the guard here, then its hook. `--force` skips the guard and not the hook.
- **KEP-2.9** (Application Templates) and **KEP-2.40** (compositions) hand connection details on. They use a contract's
  properties when they do, and add none of their own.

| KEP | Absorbed | Kept there | Dropped |
| --- | --- | --- | --- |
| **2.33** conditional addons | Nothing taken out | `metadata.cue`, scenarios, entries naming scenarios, upgrade rules; this KEP adds `provides`, `lifecycle`, and five `dependencies` fields. Its `breaking` + `--acknowledge` is reused for `+confirm`. Its "no discovery" rule stands: planning never reads the cluster; reference resolution is a separate step after the plan | |
| **2.42** promotion primitives | The addon dependency check (wait) and dependent check (fail), the addon-graph provider, admission on addon Applications | The git write step, and the checks as steps for a promotion pipeline (the same functions) | |
| **2.35** schema-attached traits | Its matching rule (unify; fits, does not fit, unknown; render is the authority), used to check a provider's mapping against a contract | Trait to component attachment, `appliesToSchema` | |
| **2.40** compositions | | Compositions; their `outputs` are a provider's source, so a composition can `provides` a capability like any component; its sensitive-value boundary rule, which `+sensitive` names | |
| **2.41** DefinitionSchema | | The schema object; this KEP's markers are added to its closed vocabulary and typed in the SDKs | |
| **2.32** one crate model | | Crates; `provides[].via` names members by `crate/line/name`; a crate's `requires` uses the same entry shape as `dependencies` | |
| **2.37** one access model | | Grants; this KEP says which a reference needs (`read` across projects) and which `+platformOnly` maps to | |
| **2.30** kstatus health | | Health; "healthy" in a wait means its health | |
| Component interfaces (lifecycle hooks with `@implements`, explored in September) | | Superseded by 2.40's `#apply`/`#delete`; unrelated to the interfaces here despite the name | |

## Phases

Nothing ships in 1.13 (D17). The order inside 1.14 keeps the small, standalone pieces first.

| Phase | Release | Ships | KubeVela change |
| --- | --- | --- | --- |
| 0 | 1.12, catalog only | the first draft's phase 1: the `capabilities` addon with `object-store` (then `postgres`, `certificate-issuer`), seaweedfs and rook-ceph writing Configs, loki and velero consuming through `+ui:optionsFrom` | none |
| 1 | 1.14 | `+sensitive`, `+secretRef` (admission shape, render existence check), `+immutable` on addon parameters and Config properties; `lifecycle.inUse` with both guards; `dependencies[].registry` (range and registry are already resolved together since 1.12) | `pkg/schema` markers, the Application webhook and controller, `pkg/addon`, addon Application admission, VelaUX masks and locks |
| 2 | 1.14 | `+ref` with `{name, namespace}` and `context.refs`, its states and the picker; `provides` and capability `dependencies`; `+confirm`; field `+platformOnly` | the render path, VelaUX's picker, `pkg/addon` |
| 3 | 1.14 if it fits, else the release after | `attributes.provides` with vela-core writing the Config; `clusterOutputs`; `check-addon-dependencies` the dependents check on upgrade and for capabilities (phase 1 has the disable half); `lifecycle.retention` and `existing`; cross-project references through KEP-2.37 | the definition CRDs, the resource keeper, the addon graph |
| 4 | the release after phase 3 | [Requirements and injection](#requirements-and-injection) for addons: `+require` with offerings and the generated parameter, `+inject=platform:`, `secret.ref`; first contracts `object-store`, `postgres` and `secret` | `vela/intf` in both compilers, `pkg/addon`, the render path, VelaUX's enable form |
| 5 | later | `secret.value`; `+require` and `+inject` in ordinary Applications; `tenant:` and `project:` (KEP-2.36); `+perCluster` (`clusters: [{name, parameters}]`); abstract definitions per contract (the first draft's phase 3) | |

Phase 1 stands alone: it removes the VAPs from four addons and SPIRE's trust domain check, and stops a secret being
typed into an Application, with no reference machinery at all.

## Test plan

Test files, and a scenario with its manifests, are in [spec.md](spec.md#tests-and-the-live-scenario).

- Unit: the #7835 webhook admitting `force-disable` on a terminating addon Application, and refusing any other
  update to it, the same annotation on a terminating non-addon Application, and a terminating addon Application's
  spec change.
- Unit: each marker's parse, and its refusal and pass cases at admission; `context.refs` for each target and
  state; `inUse` matching with `where`; dependency resolution across two registries with overlapping versions.
- `vela def test`: `refs` as fixture input; a `+sensitive` literal refused; a provider's mapping against its
  contract; lint both ways for `+ref=capability:` and its dependency entry.
- E2E (simulated clusters): an Application whose component references a Config that arrives later (Missing then
  Bound); a wrong type failing; a sibling provider ordering.
- Unit: the order a provider is chosen in, each row; a recorded choice surviving a new default and a second provider;
  a changed `from` refused; `value` outside a Secret refused, and absent from the ResourceTracker and revisions.
- Acceptance (k3d): thanos with `+require` on seaweedfs, then the same addon on rook-ceph, unchanged; two providers and no
  default stopping with both named; none stopping with the addons that could; `use` creating nothing; disable keeping the
  bucket and the next enable adopting it.
- Acceptance (k3d): rook-ceph with `inUse` refusing a disable while a PVC exists, and passing once gone, through
  `vela addon disable` and `kubectl delete application addon-rook-ceph`; the same delete with the webhook scaled to
  zero, held by the finalizer with one `InUse` condition and one Event, then released by `--force`; a spoke stopped
  mid-check blocking the disable and named; spire refusing a trust domain change;
  loki consuming a component-provided object store; a hub and spoke with the capability's Secret distributed.

## Alternatives considered

| Alternative | Why not |
| --- | --- |
| Keep hand-rolling per addon, share snippets in the shared install | what we did for 1.12; it works, and it's around 60 lines and a policy per kind per addon, unreviewable in VelaUX, and invisible to everything but the addon |
| A `Capability` CRD and a `Binding` CRD (Crossplane claims, Service Binding spec) | Config already gives schema, listing, distribution and access rules (the first draft's argument); a binding object per reference doubles every consumer |
| References as a `+ui:` hint only | that's today's `optionsFrom`: drawing, no check, no wait |
| Kubernetes-native `ValidatingAdmissionPolicy` generated from `inUse` | still a policy per kind per addon per cluster; KubeVela's own admission sees the addon as one thing |
| Service Binding for Kubernetes (`servicebinding.io`) as the connection shape | projects values into pods as files; good for apps, wrong for an addon feeding a Helm chart's values, and it carries values |
| Inferring dependencies from `+ref` | against "explicit over inferred"; a scenario and version can't be guessed from a comment |

## Decisions

Taken 2026-12-19 (D21 to D23 the same day, from the last open questions), D24 to D28 on 2026-12-22. The rejected alternatives sit beside each in the text.

| # | Decision | Decided | Rejected |
| --- | --- | --- | --- |
| D1 | Where interfaces are declared | Split by owner: fields get markers; definitions get `attributes`; addons get `metadata.cue` blocks | all as markers; all as CRD fields |
| D2 | How a consumer reads what it references | `context.refs`, resolved before render | a source per contract; `$(component.x)` |
| D3 | Missing versus wrong type | Missing waits (with a timeout to failed, still checking); wrong type fails; admission warns on missing | refuse missing at admission; wait on both |
| D4 | Capability base | the first draft whole: contracts as ConfigTemplates, providers are Configs | a Capability CRD |
| D5 | Component providers | vela-core writes the Config from `attributes.provides` | the definition renders it; no Config |
| D6 | Dependency entries | extend `dependencies` with `capability`, `parameter`, `registry`, `optional` | a `requires` block |
| D7 | Marker and dependency | explicit both ways, lint refuses either alone | derived |
| D8 | Secrets | `+secretRef` and `+sensitive` | a lifting webhook; values allowed but untracked |
| D9 | Cluster-scoped outputs | `attributes.clusterOutputs`, honoured in `vela-system` only | a `+outputs` marker; a global flag |
| D10 | In-use refusal | both: admission refuses the DELETE naming what's in use, and the `in-use-guard` finalizer holds a delete admission never saw; one report per cause; `--force` releases both | admission alone; a finalizer alone; generated VAPs |
| D11 | `+confirm` | reuse 2.33's `--acknowledge`; an annotation per path for Applications | a new flag |
| D12 | Who may reference across boundaries | KEP-2.37's `read`; shared providers in `vela-system` readable by all | a per-Config allow-list |
| D13 | The first draft's place | rewritten in place as KEP-2.34, its history in [Changes from the first draft](#changes-from-the-first-draft) | a new KEP superseding it |
| D14 | `+ref` value | `{name, namespace?}` from the start; no default provider per capability (**the second half reopened by D24**; it still holds for `+ref`) | a string now, an object later |
| D15 | Contracts in phase 0 | a catalog `capabilities` addon owns them | each shipped by its first provider |
| D16 | `+perCluster` shape | `clusters: [{name, parameters}]`, parameters overlaid per cluster, the same shape in YAML, the CLI and VelaUX | `name@cluster=value`; a map keyed by cluster |
| D17 | Phasing | nothing in 1.13; phases 1 to 3 in 1.14 in that order, phase 3 spilling to the release after if it must | phase 1 in 1.13 |
| D18 | `+sensitive` rollout | warn for one minor on released parameters; refuse on new ones at once | refuse everywhere at once |
| D19 | `inUse` across many clusters | every placed cluster, in parallel, each with a timeout; an unreachable one blocks and is named, unless `--force` | a cap on clusters checked; skipping unreachable ones |
| D20 | Missing timeout | 10 minutes to report failed, still checking, tunable by flag | wait for ever |
| D21 | Contract scope | platform only: cluster-wide contracts from the `capabilities` addon or `vela-system`; project-scoped contracts are future work | `scope: project` contracts now |
| D22 | The finalizer on addons enabled before 1.14 | the controller adds `in-use-guard` on its first reconcile after the upgrade, to every addon Application with `inUse` entries | only on the next enable or upgrade |
| D23 | `--force` on a held delete | the #7835 webhook admits adding `addons.oam.dev/force-disable` to a terminating addon Application, and nothing else | a subresource for the release; no release of a held delete |
| D24 | Who picks the provider for a requirement | the recorded choice, then the generated parameter, the platform's default, the only one; otherwise stop and ask | no defaults (D14); guessing; installing a provider unasked |
| D25 | Creating against connecting | only `+require` creates, always as a visible component; `+ref` and `+inject` connect | creating silently from `+inject` |
| D26 | Where a required thing lives | a component in the consumer addon's own Application | the provider's Application; a claim CRD |
| D27 | Named injection | addons register, the platform maps names, scope always written (`platform:`, `tenant:`, `project:`), no fallback | unprefixed names; searching upwards |
| D28 | Order | addons first, ordinary Applications after | both at once |

Five of these would change if the [proposed choices](spec.md#proposed-choices) are agreed: D5 (where the mapping is written, and
the Config's name), D9 (`clusterOutputs`), D14 (how a sibling is named), D18 (who says a parameter only warns) and D22 (the
backfill).

## Open questions

| # | Question | Leaning |
| --- | --- | --- |
| 1 | May a platform name a provider addon to install when none is? | not at first; stopping with a list is enough |
| 2 | Is `allow` on an offering enough, or does choosing one need a KEP-2.37 grant? | `allow` until 2.37 lands |
| 3 | An addon placed on several clusters: one store per cluster, or one shared? | one per cluster, unless `use` names one with `reach: network` |
| 4 | Can abstract definitions and `extends` carry the provider mapping, rather than `request` on `provides`? | to be checked before phase 4 is built |
| 5 | What does a map entry (`platform:signing-key`) look like, and is it a Config like an offering? | a Config in `vela-system`: provider, path per environment, `allow` |
| 6 | Which release does phase 4 land in? D17 covers phases 1 to 3 only | after phase 3 |

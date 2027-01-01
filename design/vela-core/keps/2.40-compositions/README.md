> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.40: Compositions

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)
**Related:** KEP-2.15 (operations), KEP-2.16 (`SourceDefinition`), KEP-2.25 (CueX packages), KEP-2.27 (schema compatibility), KEP-2.34 (addon capabilities), KEP-2.35 (schema-attached traits), KEP-2.36 (projects and tenants), KEP-2.37 (one access model)

A ComponentDefinition renders objects and KubeVela dispatches them. That covers most of what people build, and
it stops at the cluster's edge: a component cannot create a GitHub repository, wait for a database to come up
before writing its connection details, or clean up a DNS record when it goes. People reach for Crossplane
Compositions, Terraform or KRO for that, and run a second control plane beside KubeVela to get it.

This KEP lets a ComponentDefinition take control of its own lifecycle. A **composition** is a ComponentDefinition
with a different schematic: instead of `output` and `outputs` it has `#apply`, and optionally `#read` and
`#delete`, written in CUE with calls into cuex packages. It renders other components, dispatches them, waits on
them, calls APIs, and records what it made outside the cluster. The controller runs it the way it runs a
workflow step. Because any API with create, read, update and delete can be wrapped this way, the KEP also
proposes generating from an OpenAPI document: a Package of typed functions, one per operation, and components over
it, so an API becomes component types without anyone writing a provider.

```mermaid
flowchart LR
  subgraph App["Application shop"]
    front["component front<br/>type: storefront (a composition)"]
    hello["component hello<br/>type: webservice"]
  end
  subgraph Engine["composition engine, in the deploy step"]
    apply["front: #apply"]
    db["part front/db<br/>dbaas-database"]
    web["part front/web<br/>webservice"]
  end
  subgraph Cluster["cluster"]
    objs["Deployment, Service<br/>front-web"]
    hobjs["Deployment<br/>hello"]
    rt[("root ResourceTracker<br/>spec.compositions")]
  end
  api["DBaaS API<br/>db-1"]
  front --> apply
  apply --> db
  apply --> web
  db -- "vela/http, Config credentials" --> api
  db -- "#Record" --> rt
  web -- "dispatch" --> objs
  web -- "tracked" --> rt
  hello -- "dispatch, as today" --> hobjs
```

The Application asks for `front` as it asks for any component. The engine runs `front`'s `#apply`, which makes two
parts: one behind an API, recorded in the root ResourceTracker, and one that renders Kubernetes objects, dispatched
and tracked as `hello`'s are.

## Background

### What already exists

Most of the machinery is there; this KEP mostly wires it together.

| Piece | Where | What it gives a composition |
|---|---|---|
| Schematics | `common.Schematic` holds `cue` and `terraform`; Terraform already hands a component's lifecycle to another engine | the precedent for a third schematic |
| Purpose-built compilers | `pkg/cue/cuex/compiler.go`: `WorkloadCompiler`, `ConfigCompiler`, `SourceCompiler`, each its own package set | the pattern for a `CompositionCompiler` |
| The deploy step | `pkg/workflow/providers/multicluster/deploy.go`, re-entered every reconcile until `applyComponents` reports healthy | waiting for free: not ready yet means call again later |
| Runtime parameters | every workflow provider receives `ComponentRender`, `ComponentApply`, `ComponentHealthCheck` and the Appfile (`pkg/workflow/providers/types/types.go`) | `#RenderComponent` and `#Dispatch` are thin wrappers |
| ResourceKeeper | `Dispatch`, `Delete`, `GarbageCollect`, `StateKeep` (`pkg/resourcekeeper`) | tracking, GC, state-keep and multicluster for dispatched objects |
| Conditional waits | `builtin.#ConditionalWait` in workflow steps | the shape of `#Wait`, a composition's own wait |
| Provider mocks | `vela def test` already mocks provider calls and asserts them (`mocks`, `calls`) | testing compositions without a live API |
| Outbound HTTP guard | `guardedhttp` | bounds on what a composition may call |

### Why `WorkloadCompiler` cannot do this

`WorkloadCompiler` deliberately leaves out `vela/http`, `vela/config` and every writing function: a component
template renders many times per reconcile, in admission, in dry-run and in `vela mcp`, so it may only compute.
Writes belong in workflow steps. A composition is exactly a template that writes, so it needs a compiler of its
own that only the deploy path uses, and admission and dry-run must compile it with calls disabled.

### What people do instead

| Want | Today |
|---|---|
| a database plus its credentials Secret plus a CMDB entry, as one component type | three components and a workflow step per Application, repeated everywhere |
| a GitHub repository, Datadog monitor or PagerDuty service per app | Terraform beside KubeVela, or a hand-written controller |
| cloud resources | Crossplane, ACK, ASO or KCC, composed by hand per Application |
| a platform API that hides all of that | Crossplane XRDs or KRO, which each add a CRD per type and a second control plane |

## Goals

- A ComponentDefinition that renders, dispatches, waits and calls APIs as one component type, used in an
  Application like any other.
- Objects it dispatches are tracked, garbage-collected and state-kept exactly as today.
- Objects it makes outside the cluster are recorded beside them, so `#delete` and drift detection find them.
- Any API with an OpenAPI document becomes a typed Package and component types by generation, without writing a
  provider.
- Compositions nest: a composition uses components and other compositions, and removes them in order.
- No CRD per type. Definitions stay data and the Application stays the API.

## Non-goals

- A Terraform provider bridge. Running Terraform providers through their plugin protocol was considered and is
  parked: it imports their hardest problems (long creates that lose IDs, plan-then-apply exactly) for coverage the
  clouds' own operators already give. See [Alternatives](#alternatives).
- A native API kind per composition. A virtual kind served by prism in front of a composition is possible later,
  on top of this.
- Running HCL modules. The existing Terraform schematic keeps doing that.

## Proposal

### A composition

```cue
"postgres": {
	type: "component"
	attributes: {
		type: "composition"
		workload: type: "autodetects.core.oam.dev"
	}
}
template: {
	parameter: {size: *"small" | "large", cmdb: string}

	#apply: {
		db:   composition.#RenderComponent & {$params: {type: "cnpg-cluster", properties: {instances: 3}}}
		out:  composition.#Dispatch & {$params: objects: db.$returns.objects}
		wait: composition.#Wait & {$params: continue: out.$returns.healthy}
		reg:  {if out.$returns.healthy {http.#Post & {$params: {url: "\(parameter.cmdb)/services", ...}}}}
		record: {if out.$returns.healthy {composition.#Record & {$params: {kind: "cmdb-entry", id: {...}, fields: {...}}}}}
		outputs: {endpoint: out.$returns.outputs.service.host}
	}

	// Only for what is not in the cluster: dispatched objects go by GC.
	#delete: {
		dereg: http.#Delete & {$params: url: "\(parameter.cmdb)/services/\(context.records[0].id.service)"}
	}
}
```

A composition is a CUE ComponentDefinition with `spec.type: composition` (`attributes: type` in CUE), whose
template holds `#apply` instead of `output`. The type is explicit, never inferred: it selects the schema the
admission webhook checks the template against. For `composition` that means `#apply` is required, `#read` and
`#delete` have their shapes, and `output`/`outputs` are refused. A ComponentDefinition with `#apply`, `#read` or
`#delete` and no composition type is refused, with a message naming `spec.type: composition` as the fix, so
nothing becomes a composition by accident. No new `Schematic` member is needed.

`spec.type` is a new CRD field. `helm upgrade` never updates a chart's `crds/`, so an upgrade applies them with
`kubectl apply --server-side -f charts/vela-core/crds/`; without it the API server prunes the field on write.

### Lifecycle functions

| Function | Required | Runs | May call |
|---|---|---|---|
| `#apply` | yes | on first deploy and on every generation change, re-entered until it settles | everything |
| `#read` | no | every reconcile while unhealthy, then once per read interval (see [Health](#health-outputs-and-observation)) | reads only |
| `#delete` | no | when the component leaves the Application, or the Application is deleted, before GC | everything |

There is no separate `create` and `update`. `#apply` converges to the declared state, and "create" is `#apply`
with no record yet. Terraform needs three verbs because it has no tracker; KubeVela has one, and separate create
and update functions drift apart. Without `#delete`, everything dispatched is collected by GC, which is what most
compositions want.

**The functions are definitions (`#apply`, not `apply`) on purpose.** cuex resolves every call it finds in a
template, hidden fields included, and skips only `#`-prefixed paths. A plain `delete:` field would fire its calls
on every apply. The engine selects one function per run and resolves only that.

### When `#apply` runs

- **On a change to its own inputs.** A settled composition is not re-run every reconcile; state-keep covers
  what it dispatched, and `#read` covers what it recorded. Its inputs are hashed per component and placement
  (definition revision, properties, cluster, namespace), so editing one component never re-runs another's side
  effects. A side effect therefore runs once per change to what it was given.
- **On a change to a part's outputs.** A part made again under a new id (an object deleted outside) has new
  outputs its siblings and the composition's own outputs read. The entry keeps, per part, a hash of the outputs
  `#apply` last passed on, and a part whose outputs differ runs `#apply` again before the parts after it run on
  the old values.
- **Re-entered until it settles.** A `#Wait` that is not yet true, or a call that has not answered,
  leaves the component not ready, and the deploy step calls `#apply` again next reconcile, as it already does for
  health.
- **Superseded by a newer generation.** An `#apply` still settling when the spec changes is abandoned and the new
  one starts.
- **A delete during `#apply`** abandons it and runs `#delete`. A `#delete` that keeps failing is retried with
  backoff and holds: the component's removal, or the Application's finalizer, waits, and `status.services` names
  the failing call and what its server said (`DELETE <url> returned 500: <body>`, the body cut to 300 characters;
  the Application's `Deleting` condition carries the same while its finalizer waits). A success whose body is not
  JSON, as a web page answers a `baseURL` that misses the API's path, fails the same way
  (`GET <url> returned 200, not JSON: <body>`): it is neither found nor made. Nothing is orphaned by default, since some objects are dangerous to leave behind. A resource
  opts in with `#delete: {timeout: "10m", onTimeout: "orphan"}` (the generator config can set it per resource);
  after its timeout the entry is dropped and the condition `CompositionOrphaned` names what was left.

Re-entry means a call before a wait runs again each time `#apply` is re-entered. Calls that change something
remote must be safe to repeat (look up before create, idempotency keys), or keep their results per generation;
see [Saved results](#saved-results).

The life of one entry (one composition or part, on one placement):

```mermaid
stateDiagram-v2
  [*] --> Applying: first deploy
  Applying --> Applying: waiting
  Applying --> Settled: resolved
  Applying --> Held: claimed elsewhere
  Held --> Applying: wait over
  Settled --> Applying: rerun
  Settled --> DriftHeld: too many corrections
  DriftHeld --> Applying: inputs changed
  Settled --> Deleting: removed
  Applying --> Deleting: removed
  Deleting --> Deleting: failing, backoff
  Deleting --> [*]: done, or orphaned on timeout
```

| Transition | When |
|---|---|
| waiting | a `#Wait` is false, or a call has not answered: the deploy step calls again next reconcile |
| resolved | `#apply` resolved with no `errs`, and every part settled |
| claimed elsewhere | `#Claim` finds another placement recorded the object first, wanting something else |
| wait over | the hold's backoff ended, or the inputs changed |
| rerun | the inputs changed; a part's outputs changed; `#read` found the object gone; `#read` found drift under `mode: correct` |
| too many corrections | `maxCorrections` within `window`: drift is reported, not corrected |
| removed | the part is no longer asked for, its component or placement left, or the Application is being deleted |
| failing, backoff | `#delete` failed: the removal or the finalizer waits, and status names the call |
| done, or orphaned on timeout | `#delete` finished (a 404 counts), or `onTimeout: orphan` passed its timeout (`CompositionOrphaned`) |

Settled says nothing about health. A settled entry is healthy, unhealthy or failed by its status rules over the last
observation, which `#read` refreshes at its interval:

```mermaid
stateDiagram-v2
  direction LR
  [*] --> Progressing: not settled
  Progressing --> Unhealthy: settled, rules not met
  Progressing --> Healthy: settled, isHealth
  Unhealthy --> Healthy: a read finds it ready
  Healthy --> Unhealthy: a read finds it not ready
  Unhealthy --> Failed: failed is true
  Healthy --> Drifted: a read finds drift
  Drifted --> Healthy: corrected
  Failed --> Progressing: inputs changed
```

These are the states `vela status` and VelaUX show for a part: `progressing`, `failed`, `drifted`, healthy or not
(see [Operating a composition](#operating-a-composition)).

### Parts made again

An object behind an API can go without KubeVela asking: deleted by hand, lost by the provider, reset with its
service. The engine makes it again and carries the new identity to everything that read the old one.

- **A read that finds it gone unsettles the part.** `#read`'s `exists: false` sends the next reconcile to `#apply`.
  Only a 404 says an object is gone: `#Observe` reports any other answer as a read that failed (`errs`), which
  leaves the part as its last read found it.
- **A create after a 404 replaces the kind's records.** `#Resource` creates with `replaces: {kind}` (no id), so
  the new object's record takes the place of every record of that kind the part held; a part keeps one object per
  kind. An accepted asynchronous create (`202`) does the same with its operation record, so the next run polls it
  rather than finding the old record and creating again.
- **The new outputs reach the siblings.** Each part in an entry's `children` keeps `outputsHash`, the hash of the
  outputs `#apply` last passed on from it. A settled composition still reconciles its parts every pass with the
  properties they last ran with; when a part settles with outputs whose hash differs, the composition runs `#apply`
  again at once, before the parts after it run on the old values. The hash is set only when the composition
  settles, so an application left stuck by an earlier build, or a controller that dies between the part's save and
  the composition's re-run, still finds the mismatch and heals.
- **A record the tracker refuses is not lost.** A record written as an object is made can fail to save (a conflict
  on the tracker, an API server restart). The engine keeps it in memory, one store per controller process, and
  puts it back before the part runs again, so the next run finds the object it made. A restart loses that store;
  the create key covers the restart where the API honours one.

```mermaid
sequenceDiagram
  participant E as engine
  participant DB as part front/db
  participant U as part front/user
  participant API as DBaaS API
  participant T as root tracker
  Note over API: db-1 deleted outside
  E->>DB: reconcile with stored properties
  DB->>API: GET /databases/db-1
  API-->>DB: 404
  DB->>T: unsettled, exists false
  E->>DB: #35;apply
  DB->>API: POST /databases
  API-->>DB: 201 db-2
  DB->>T: record db-2, replaces every dbaas-database record
  E->>E: outputs of db (id db-2) differ from outputsHash (db-1)
  E->>E: front unsettled, #35;apply runs again before user
  E->>U: properties database db-2
  U->>API: POST /databases/db-2/users
  E->>T: front settled, outputsHash for db and user saved
```

`outputsHash` is a field of the ResourceTracker CRD. `helm upgrade` never updates a chart's `crds/`, and without
the field the API server prunes it on every write, so the composition runs `#apply` every pass: apply the CRDs
server-side after an upgrade.

### `vela/composition`

| Function | Does | Built on |
|---|---|---|
| `#Component` | runs another component inside this one, whatever its kind; `hubOnly: true` runs it once at the hub for every placement (see [Hub-only parts](#hub-only-parts)); see [Layers](#layers) | the engine |
| `#Resource` | converges one object behind an API from four calls: find, create when missing, update what differs, record | `#Diff`, `#Record` |
| `#Observe` | `#Resource`'s counterpart for `#read`: exists, drift, and the few fields of live to `keep` | `#Diff` |
| `#Remove` | `#Resource`'s counterpart for `#delete`: removes only what was recorded | |
| `#Claim` | asked by `#Resource` before it changes an object already there: whether another placement recorded it first wanting something else; see [Placement and nesting](#placement-and-nesting) | the engine |
| `#Wait` | holds `#apply` unsettled until a condition holds, as the workflow's `#ConditionalWait` holds a step | the engine |
| `#RenderComponent` | renders another component (type, properties, traits) without dispatching it | `ComponentRender` |
| `#Dispatch` | applies objects and records them in the Application's ResourceTracker | `ComponentApply`, `ResourceKeeper.Dispatch` |
| `#Delete` | deletes recorded objects now and drops their records; can wait for them to go | `ResourceKeeper.Delete` |
| `#Orphan` | drops the record and leaves the object, stripping ownership labels | the GC orphan path |
| `#Keep` | dispatches, but GC never deletes it | `garbage-collect` strategy `never` |
| `#Adopt` | takes over an object that already exists | the `take-over` policy |
| `#Record` | records something outside the cluster, by kind and identity, with a few saved fields | new: an external entry in the ResourceTracker |
| `#Diff` | names the fields of desired that live does not hold, comparing only what desired sets | pure, no I/O |
| `#WriteSecret` | writes a Secret that is not recorded in full | new; the tracker otherwise stores dispatched objects whole |

Every verb acts only on this composition's own records. `#Adopt` needs the most care there, since it brings in
objects with no record yet.

`#Resource` is what most components are written over. One run of it:

```mermaid
flowchart TD
  start(["#Resource in #apply"]) --> known{"a record of this kind?"}
  known -- "yes" --> getat["#get at the record's place"]
  known -- "no" --> getname["#get by name (lookup), where the API allows"]
  getat -- "404" --> gone["gone: create replaces every record of the kind"]
  getat -- "200" --> claim
  getname -- "404" --> create
  getname -- "200" --> claim
  gone --> create["#create, with context.createKey"]
  create -- "201" --> rec["#Record now, not at the end"]
  create -- "202 + Location" --> op["record kind/operation, wait: being created"]
  op --> poll["#poll each recheck"]
  poll -- "pollDone" --> rec
  poll -- "pollFailed" --> forget["#Forget the operation, create again next run"]
  claim{"#Claim: another placement recorded it first wanting something else?"}
  claim -- "yes" --> hold["held, CompositionConflict"]
  claim -- "no" --> diff{"#Diff desired against live"}
  diff -- "differs" --> update["#update the fields that differ"]
  diff -- "same" --> rec
  update --> rec
  rec --> done(["settled, outputs from the object"])
```

Inside `#apply`, the verbs are for order, not cleanup: anything dispatched last generation and not this one is
collected by onAppUpdate GC already. `#Delete` in `#apply` is for "remove X before creating Y".

### Context

| Field | Holds |
|---|---|
| `context.records` | this component's records: `{kind, id, fields}`, external ones from `#Record` and dispatched ones; in `#delete` of a placement that leaves, only those no other placement still holds |
| `context.previous.outputs` | the outputs of the last settled `#apply` |
| `context.observed` | what `#read` last kept: `{observedAt, exists, drift, keep}`; status rules only |
| `context.path` | `<component>/<inner>`, the run's place in the composition |
| `context.placements` | by cluster, the outputs of each part settled at every placement of this composition, hub-only parts aside: `context.placements.east.db.outputs.host`; a template that reads it runs `#apply` again when it changes |
| `context.name`, `namespace`, `cluster`, `appName`, `appNamespace`, ... | as for any component |

`#delete` is written against `context.records` and `context.previous.outputs`, never the old parameters, so a
component removed from a live Application needs nothing from its previous ApplicationRevision.

### Health, outputs and observation

A Kubernetes object carries its own status, and a definition's status rules read it as `context.output`. Something
behind an API has none in the cluster, so `#read` observes it and the rules read the observation instead:

```cue
"dbaas-database": {
	attributes: status: {
		healthPolicy: #"""
			_health: *context.observed.keep.health | ""
			isHealth: context.observed.exists && len([for s in ["available"] if s == _health {s}]) > 0
			failed: len([for s in ["failed"] if s == _health {s}]) > 0
			"""#
		customStatus: #"""
			message: [if !context.observed.exists {"Not found"}, if context.observed.keep.health != _|_ {context.observed.keep.health}, "Ready"][0]
			"""#
	}
}
template: #read: composition.#Observe & {
	known: _known, desired: _desired
	#get:     v1.#GetDatabase & {client: _client, path: id: _id.id}
	interval: "10m"
	live:     _
	keep:     {if live.status != _|_ {health: live.status}}
	outputs:  {if live.host != _|_ {host: live.host}}
}
```

- **One read, two uses.** The same GET answers drift and health. A separate health function would double the calls
  against the APIs whose rate limits hurt first.
- **The rules call nothing.** They are plain CUE over `context.observed`, so admission, dry-run and VelaUX can
  evaluate them.
- **Only `keep` is stored**, beside the component's record in the ResourceTracker, never the response. A 50 KB
  body is not persisted, and nothing sensitive is kept by accident.
- **Cadence.** `#read` runs on every reconcile while the component is unhealthy, then once per `interval`:
  `#Observe`'s `interval` where the component sets one (the generator writes it from `readInterval`), otherwise the
  controller's `--composition-read-interval` (5m by default). Anything under one minute is raised to one minute. Between reads, health is judged from the stored observation, and
  `status` shows `observedAt`, so a stale reading is visible.
- **Settled is not healthy.** A database exists, with an id, long before it is available. `#apply` settles once
  it has created it; health comes from the observation.
- **Failed is not pending.** `failed` marks a state waiting will not fix, so the component is reported failed with
  its message and whatever waits on it stops, rather than hanging until a timeout. A definition says so in
  `healthPolicy`, beside `isHealth`: `failed: <bool>`. Leaving it out means never failed, so existing definitions
  are unchanged. The engine and VelaUX read it for every component, not only compositions.
- **Outputs follow the observation.** `#apply.outputs` feeds `$(component.<name>)` and `status.details` until
  `#read` has run; from then on `#read.outputs`, when set, replaces them. A host the server fills in once the
  database is available reaches its readers without another `#apply`.
- **A composition's health** is its own `#apply` settled with no `errs`, every inner component healthy, and its
  own rules if it has any. Any inner component failed fails it.

`#Component` returns `settled`, `healthy`, `failed` and `outputs`, so a composition can wait on readiness as well
as values:

```cue
#apply: {
	db:    composition.#Component & {$params: {name: "db", type: "dbaas-database", properties: {...}}}
	ready: composition.#Wait & {$params: {continue: db.healthy, message: "waiting for the database"}}
	user:  {if db.healthy {composition.#Component & {$params: {name: "user", type: "dbaas-user", properties: {id: db.outputs.id, ...}}}}}
	outputs: {if db.healthy {host: db.outputs.host}}
}
```

The first minutes of that composition, with the database read every 10 minutes and the user every 5:

| t | Reconcile | Calls | Result |
|---|---|---|---|
| 0:00 | first | `GET /databases?name=orders` 404, `POST /databases` | record `db-7` written as it is made; `db` settled, unhealthy (`creating`); `#Wait` false, so no user yet; the deploy step waits |
| 0:05 | recheck | `GET /databases/db-7` | still `creating` |
| 0:20 | recheck | `GET /databases/db-7` | `available`, the host from `#read.outputs`; the user's `#apply`: `POST /users`, recorded |
| 0:21 | next | `GET /users/u-3` | everything healthy; `status.services` carries the host as a detail; the step is done |
| 0:21 to 10:21 | resync | none | health from the stored observation |
| 10:21 | reads due | `GET /databases/db-7`, `GET /users/u-3` (also read at 5:21) | healthy |
| Application deleted | finalizer | `DELETE /users/u-3`, then `DELETE /databases/db-7` | entries gone, finalizer removed |

```mermaid
gantt
  title Calls over the first minutes
  dateFormat mm:ss
  axisFormat %M:%S
  section db
  create and wait for available :active, 00:00, 00:20
  healthy, no calls             :00:20, 10:00
  read                          :milestone, 10:21, 0s
  section user
  waits on db health            :done, 00:00, 00:20
  create                        :milestone, 00:20, 0s
  read                          :milestone, 05:21, 0s
  read                          :milestone, 10:21, 0s
```

### Cached reads

Expensive or rate-limited reads that are not one component's own observation (a team's ID by name, the latest
release, an organisation's settings) go through a SourceDefinition rather than a cache of their own. Sources
already have the store: a shared in-memory LRU over persisted entries, `storageTTL`, `onStaleFailure`, a refresh
backoff per key, sensitive-path redaction and a per-namespace quota. A composition binds a source as any other
surface does, which is one new surface, `composition`, in `cachekey/surfaces.go`, offering the same fields, with
`componentName` as the inner path.

**The key is what the template reads.** `cachekey.Infer` scans the template for `context.<field>` selectors, and
the hash covers exactly those, the template's fingerprint and the binding's properties. A source is compiled
against only the fields it reads, so it cannot depend on a value the key ignores. A value that should separate
entries without being used is read in a field that does nothing else:

```cue
// Entries are kept apart by every context field the template reads;
// these are read for that alone.
_cacheBy: {
	cluster:           context.cluster
	"appLabels[team]": *context.appLabels["team"] | ""
}
```

Consumers cannot widen or narrow the key; a consumer who needs its own scope passes a property.

### Where it runs

The deploy step's executor (`applyComponents`) is unchanged. The Application controller's component apply and
health check (`applyComponentFunc`, `checkComponentHealth`) hand a component whose definition is a composition to
the composition engine, once per placement, in place of rendering and applying it; the status check after the
workflow runs `#read` when it is due, and the finalizer runs `#delete` before the root ResourceTracker goes. A
`#Wait` that is false maps to "not healthy yet", which the executor already reports back to the workflow as a
wait, and `failed` to an error, which fails the step. No nested step group and no WorkflowRun per instance is
needed, so suspend, terminate and restart behave as they already do. The controller asks to be requeued when the
next read or hold is due.

```
AppHandler.applyComponentFunc / checkComponentHealth   (pkg/controller/.../application/generator.go)
   └─ a composition ──> the composition engine, once per placement   (pkg/composition)
applyComponents (pkg/workflow/providers/multicluster/deploy.go)      unchanged: sees healthy / waiting / error
evalStatus (application_controller.go)                               #read when due
handleFinalizers / gcResourceTrackers                                #delete before GC drops the tracker
```

One reconcile, from the deploy step's side:

```mermaid
sequenceDiagram
  participant D as deploy step
  participant H as AppHandler
  participant E as composition engine
  participant C as CompositionCompiler
  participant T as root ResourceTracker
  participant API as external API
  D->>H: apply component front, placement local
  H->>E: Reconcile(front, local)
  E->>T: load entry front@local
  alt inputs changed, or not settled
    E->>C: run #35;apply with context.records, previous.outputs, cluster
    C->>API: GET by name, POST create
    C->>E: #35;Record
    E->>T: patch the entry now
    C->>E: #35;Component db, run under front/db
    C->>E: #35;Wait continue false
    E->>T: settled false, message
  else settled
    E->>E: reconcile each part with its stored properties
    E->>E: a part's outputs moved: unsettle, run #35;apply now
  end
  alt unhealthy, or read due
    E->>C: run #35;read
    C->>API: GET
    E->>T: observed, outputs from #35;read
  end
  E->>E: status rules over context.observed
  E-->>H: healthy, waiting with a message, or failed
  H-->>D: healthy, wait, or error
```

The settled branch, which runs on every pass once a composition has settled:

```mermaid
flowchart TD
  s(["entry settled, inputs unchanged"]) --> each["for each part in creation order"]
  each --> rec["reconcile the part with the properties it last ran with"]
  rec --> moved{"part settled and its outputs' hash differs from outputsHash?"}
  moved -- "yes" --> unsettle["unsettle the entry, run #apply now, before the later parts"]
  moved -- "no" --> next{"more parts?"}
  next -- "yes" --> each
  next -- "no" --> read{"read due, or unhealthy?"}
  read -- "yes" --> observe["#read"]
  read -- "no" --> status["status rules over the stored observation"]
  observe -- "exists false, or drift to correct" --> unset["unsettled: #apply next reconcile"]
  observe -- "otherwise" --> status
```

### Layers

Three layers, each usable on its own:

| Layer | What it is | Written by | Crossplane's name for it |
|---|---|---|---|
| **Package** | typed functions over an API, one per operation (`github/repos`: `#ReposGet`, `#ReposCreateInOrg`, `#ReposAddTeam`, ...) | generated from OpenAPI, or by hand | none; providers are Go |
| **Component** | one thing managed through its lifecycle (`github-repository`), a few lines over `#Resource` | generated for chosen resources, or by hand | managed resource |
| **Composition** | several components, and any calls of its own, behind one type (`team-service`) | platform team | Composition / XR |

```mermaid
flowchart BT
  doc["OpenAPI document"] -- "vela def gen-openapi" --> pkg
  subgraph L1["Package: github/repos"]
    pkg["#ReposGet, #ReposCreateInOrg, #ReposUpdate, #ReposDelete, #ReposAddTeam, ..."]
  end
  subgraph L2["Components"]
    repo["github-repository<br/>over #Resource"]
    hook["github-repository-webhook"]
  end
  subgraph L3["Composition"]
    ts["team-service<br/>#Component repo, #Component hook"]
  end
  pkg --> repo
  pkg --> hook
  repo --> ts
  hook --> ts
  ts --> app["Application component<br/>type: team-service"]
  repo -. "used directly" .-> app
  pkg -. "an action, called directly from a step or source" .-> step["workflow step, source"]
```

An Application can use any component or composition directly; wrapping is for hiding detail, not a requirement.
Compositions, workflow steps and sources can all call a Package's functions directly for what is an action rather
than a thing to manage (add a team to a repository, open an issue, read the latest release). A mutating function
called directly is not recorded, so whoever calls it owns undoing it in `#delete`; anything that needs managing
goes through a component.

```cue
"team-service": {type: "component", ...}
template: {
	parameter: {org: string, name: string, hookURL?: string}

	#apply: {
		repo: composition.#Component & {$params: {
			name: "repo"
			type: "github-repository"
			properties: {credentials: "gh", org: parameter.org, "name": parameter.name}
		}}
		hook: {if parameter.hookURL != _|_ {composition.#Component & {$params: {
			name: "hook"
			type: "github-repository-webhook"
			properties: {credentials: "gh", owner: repo.outputs.owner, "repo": repo.outputs.name, config: url: parameter.hookURL}
		}}}}
		outputs: {repository: repo.outputs.url}
	}
	// No #delete: each part removes itself.
}
```

`#Component` does the right thing for the inner type:

- **A component that renders objects** is rendered and dispatched, as `#RenderComponent` plus `#Dispatch` would:
  the controller renders it as a component named `<component>-<inner>`, so what it renders has a valid name, and
  dispatches it into the root ResourceTracker, so no revision's garbage collection drops it while the composition
  stays settled. Its inputs are hashed as a composition's are; unchanged, it is health-checked, not dispatched
  again, and an object it stops rendering is deleted. It passes values on as an Application component does:
  `#Component`'s `outputs: [{name, valueFrom}]`, each `valueFrom` a path into its live objects (`output.status.x`,
  `outputs.<resource>.y`), looked up as the deploy step looks up a component's outputs. A part whose output is
  not there yet has not settled, so a reader waits as it would for a composition's outputs.
- **A composition** has its `#apply` run under this one, its records kept under `<component>/<inner>`; its
  `context.records` holds only its own.
- **Order comes from outputs.** `hook` reads `repo.outputs`, so it waits until `repo` has settled. Nothing else
  orders them.
- **No longer asked for** (the `if` above turning false): the inner component's `#delete` runs and its records go.
- **On delete,** inner components are removed in the reverse of the order they were made, then the composition's
  own `#delete` runs if it has one. Nobody writes cleanup for parts that know how to remove themselves.

What deleting one entry does, whether its part stopped being asked for, its component left the Application, its
placement left the topology, or the Application went:

```mermaid
flowchart TD
  d(["entry to delete"]) --> kids{"parts left?"}
  kids -- "yes" --> last["delete the last made part first (this same flow)"]
  last --> kids
  kids -- "no" --> orphan{"drift policy deletion: orphan, or observe?"}
  orphan -- "yes" --> drop["drop the records, CompositionOrphaned OrphanedByPolicy"]
  orphan -- "no" --> shared{"every record held by another placement too?"}
  shared -- "yes" --> dropq["drop the entry, no #delete"]
  shared -- "no" --> has{"a #delete?"}
  has -- "no" --> gc["entry dropped; dispatched objects go by GC"]
  has -- "yes" --> run["#delete against context.records (shared ones left out)"]
  run -- "done, or 404" --> gone(["entry and its Secrets removed"])
  run -- "fails" --> timeout{"onTimeout orphan, past its timeout?"}
  timeout -- "no" --> retry["held: removal or finalizer waits, status names the call, retried with backoff"]
  retry --> run
  timeout -- "yes" --> orph["entry dropped, CompositionOrphaned DeleteTimedOut"]
```

**A declarative form** covers the common case of components wired by outputs, with no calls of their own, which is
all KRO offers. The engine expands it into the `#apply` above:

```cue
template: {
	components: {
		repo: {type: "github-repository", properties: {...}}
		hook: {type: "github-repository-webhook", properties: {owner: components.repo.outputs.owner, ...}}
	}
}
```

It follows the explicit form once the engine is proven.

### Placement and nesting

- A composition runs once per placement its topology resolves to, each run with its own `context.cluster` and its
  own state, keyed by path and cluster. A composition that wants one external object whatever the placement names
  it by cluster or by something placement-free. `#Dispatch` may name another cluster.
- **The hub is `local`, named or not.** A step that applies to the hub without naming a cluster (`apply-component`)
  and a deploy step whose topology names `local` reach the same entry: the engine reads `""` and `local` as one and
  writes `local`, so a deploy added to a running Application keeps what an earlier step made rather than making it
  again. An entry written as `""` by an earlier build is read as `local`.
- **A plain part on another cluster is read there.** Its health and `valueFrom` outputs come from the cluster it
  was dispatched to, not the hub.
- An object outside the cluster is known by its record, `{kind, id}`. Placements whose runs record the same one
  share it: a placement that goes runs its `#delete` with the records another placement still holds left out of
  `context.records`, so it deletes what only it made and leaves the shared objects for the last placement holding
  them. Objects named by cluster have distinct records, so each placement deletes its own; a placement whose every
  record is shared is dropped without running `#delete`.
- Placements that record one object must agree on it. `#Resource` records where it read the object (`at`, the URL
  its `#get` reads) and a hash of `desired`, and before it changes an object that is already there it asks the engine
  (`#Claim`) whether another placement of the same part recorded the same kind at the same place wanting something
  else. If one did, the placement that recorded it first keeps it (by when each first recorded it, then by cluster
  name, so every reconcile agrees): the other neither changes nor records it, and is held unsettled with the
  Application's `CompositionConflict` condition naming both placements and the object, until their inputs agree.
  The comparison is `desired`, what the placement asks the object to be, not the component's input hash, which
  differs per cluster by design. Placements that want the same thing share the object as before.
- A held placement backs off before it looks again: neither `#apply` nor `#read` runs until its wait ends, while it
  keeps reporting the conflict, and the controller requeues it for when the wait ends. The first wait is the recheck
  (15s); each look that still conflicts doubles it, never past the part's read interval (its `#Observe` interval,
  else `--composition-read-interval`). New inputs end the hold at once, and a look that no longer conflicts clears
  it, so a later conflict starts from the recheck again.

```mermaid
sequenceDiagram
  participant L as repo on local
  participant E as repo on east
  participant API as GitHub
  L->>API: create acme/shop, description "Shop"
  Note over L: recorded first, at 20:26
  E->>API: GET acme/shop
  E->>E: #35;Claim: local holds it, wanting "Shop", east wants "Shop (east)"
  Note over E: held, no PATCH, CompositionConflict names both
  E->>API: look again at 15s, then 30s, 1m, 2m, 4m (never past the read interval)
  Note over L,E: a spec change makes them agree
  E->>API: GET, same desired: share the object
  Note over E: CompositionConflict False, PlacementsAgree
```
- `CompositionConflict` outlives a revision: the restart a new revision's workflow makes keeps it, as it keeps
  `Redirected`, since it is about objects outside the revision. When the new revision's placements agree it goes
  `False` (reason `PlacementsAgree`); while they still disagree it stays `True`.
- A `#read` that finds a recorded object gone (`exists: false`) leaves the run unsettled, so its next reconcile runs
  `#apply`, which makes the object again.
- Override policies do not reach a composition's inner components; the composition owns them.
- A composition takes only traits that add objects. A trait that patches (`patch`, `patchOutputs`) or manages the
  workload is refused, naming the trait: a composition renders no workload for it to patch. A trait that adds
  objects renders once the composition has settled, with the composition's outputs as `context.output`, and its
  objects are dispatched and collected as any component's trait objects are. Patch traits, and which of a
  composition's objects they would reach, are left to revisit.
- A placement the topology stops naming is deleted, as revision garbage collection deletes a removed cluster's
  objects: each run records the ApplicationRevision whose deploy last ran it, and once the current revision's
  workflow has succeeded, a run from an earlier one has its `#delete` run, with the same hold rules, and its state
  removed.
- Nesting has a depth limit (eight, the outermost counted) and a cycle check at admission. The slice enforces the
  depth at render; the admission check is not built.
- Inner components are named from keys, never list indexes, so reordering a list replaces nothing. Their names
  in the ResourceTracker, `status.services` and VelaUX's tree are `<component>/<inner>`. Each part has its own
  `status.services` entry, with its health, its status message and its outputs as `details`, beside the
  composition's own entry under the component's name; a part's entry goes with its component.


#### Hub-only parts

A part that should exist once, whatever the placements (a catalogue entry, a DNS record for the whole service, a
notification channel), is asked for with `hubOnly: true`. It runs once at the hub, in the Application's namespace,
and every placement's run shares it:

```cue
#apply: {
	db: composition.#Component & {$params: {name: "db", type: "cnpg-cluster", properties: {...}}}
	_hosts: list.SortStrings([for _, p in context.placements if p.db != _|_ {p.db.outputs.host}])
	catalogue: composition.#Component & {$params: {
		name: "catalogue", type: "backstage-entity", hubOnly: true,
		properties: {name: context.appName, endpoints: _hosts},
	}}
}
```

- **One entry.** The part's entry is kept at `local` under the composition's path (`shop/catalogue`), whether or not
  the topology names the hub. One `#apply`, one `#read` per read interval, one set of records, however many
  placements ask for it. A placement at the hub asking for it reaches the same entry.
- **It changes once its placements agree.** Each placement asking for it is kept on the entry (`asks`, with the
  input hash it asks with). The part runs `#apply` only while every ask is the same. Until then it keeps what it has,
  stays healthy if it was, and its message names the placements: `shop/catalogue waits for its placements to agree:
  east, west ask for it differently`. So a rollout that reaches clusters one at a time changes it once, when the
  last placement asks with the new inputs, and properties that depend on `context.cluster` hold it rather than
  change it in turns. The agreement is between asks; there is no first placement that wins.
- **What it reads.** Its properties come from the composition's parameters, other hub-only parts, and
  `context.placements`, which gives every placement's settled parts by cluster. A template that reads
  `context.placements` keeps a hash of what it read (`placementsHash`) and runs `#apply` again when that changes:
  when a placement comes, or one of its parts' outputs change. Its placements then ask alike again, so the part
  follows within a recheck or two. Every placement's run may read a hub-only part's outputs.
- **It goes with the last placement.** A placement that stops asking for it, or goes, drops its ask and leaves the
  part to the rest; the last runs its `#delete`, as any part's. An Application being deleted takes it with its last
  placement.
- **It can't change kind while it exists.** A part that turns hub-only, or stops being, is refused on `#apply`:
  `catalogue: hubOnly can't change on a part that exists; stop asking for it first`.
- **Status** shows it under each placement asking for it, with the hub as its cluster.

Limits: a placement removed while the others are settled leaves the part listing it until each remaining placement
next reconciles (its read interval at most), since nothing else runs their `#apply`. `context.placements` carries
outputs only, not health, so a health change doesn't run `#apply` everywhere.

### `CompositionCompiler`

A fourth compiler beside the three in `pkg/cue/cuex/compiler.go`, with `vela/composition`, `vela/http` (guarded),
`vela/config`'s `#ReadConfig` (over the Config reader, which refuses sensitive Configs and holds the read to the
Application's namespace), `vela/kube`'s reads and the pure packages, plus external Packages such as the generated
ones. `builtin` is not in it: `#Wait` is the composition's wait. Only the deploy path resolves calls with it.
Admission, dry-run, `vela def render` and `vela mcp` compile compositions with calls disabled.

Today a package must be registered with two compilers or it fails everywhere but the controller (`vela/helm`,
`vela/registry` and `vela/velaconfig` have all hit this). A third makes that worse. One registry every compiler and
every tool is built from is its own change; until it lands, `vela/composition` is registered with each compiler by
hand, and a test fails if any compiler is missing it.

### CUE's scoping, and what it means for authors

CUE resolves a reference to the nearest field of that name declared in the source text around it. Every one of
these bit the prototype at least once, so the authoring docs must teach them, and `vela def` should warn where it
can:

| Trap | Fails with | Write instead |
|---|---|---|
| a call declared inside an `if` (`if c {created: http.#Post & ...}`) and read outside it | `reference "created" not found` | a field that is always there, holding the call only when it should run: `created: {if c {http.#Post & ...}}` |
| a field set from a same-named field outside (`$params: {desired: desired}`) | nothing: it refers to itself and stays open, so the call sees an empty value | quote the label, which declares no name: `"desired": desired` |
| a function body reading a field of the definition it unifies with (`#ReposGet: #Call & {url: "\(client.base)/..."}`) | `reference "client" not found` | declare it in the literal too: `client: _` |
| reading the result of a helper from the caller's literal (`composition.#Resource & {id: {name: state.name}}`) | `reference "state" not found` | the same: `state: _, id: {name: state.name}` |
| an `if`/else picked from a list with a `{}` fallback | `undefined field` instead of incomplete | an open fallback, `{...}` |

The `[a, b][0]` idiom stands in for if/else, which CUE does not have. Generated code uses all of these, which is
also why it is verbose; hand-written compositions lean on `#Resource` and `#Component` instead.

## Resources outside the cluster

With `vela/http` in `#apply`, any API with create, read, update and delete becomes a component type. That is
the part neither Crossplane nor KRO offers without someone writing a provider, and it needs four things pure
dispatch does not.

### Records

The identity the API returns is the only handle on the object. `#Record` stores it in the root ResourceTracker,
in a `spec.compositions` list kept apart from the dispatched objects (which GC and state-keep would otherwise try to
apply). One entry per composition path and cluster holds its records, outputs, observation, input hash and inner
parts in creation order. The root tracker is released only when the Application is deleted, so an update's GC never
drops a record that still needs `#delete`. `#delete` and `#read` find the records through `context.records`. Rules:

- **Found through the record once it exists, by name only before.** A rename then updates in place instead of
  creating a second object under the new name.
- **Record as each object is made,** never in one batch at the end, so a failure part way leaves what was made
  findable.
- **Never record a sensitive value.** A value the API hands back once (a generated password, an API key) goes to a
  Secret through `#WriteSecret`, and never into a record, the outputs or a plain part's properties: see
  [Sensitive values](#sensitive-values).
- **Size.** A ResourceTracker is one etcd object (1.5 MiB). Large state spills to a Secret or a sharded tracker;
  that covers observations and outputs as well as records, since they sit in the same entry.
- **Gone is removed.** `#Remove` treats 404 as removed, so a `#delete` retried after the object went, or one that
  finds it deleted by hand, succeeds.
- **Credentials come from the Application's namespace.** `vela/http` resolves a call's credential Config in
  `context.appNamespace`, wherever a topology places the component, so a placement never reaches another
  namespace's Configs.

An entry, as the root tracker holds it:

```yaml
spec:
  compositions:
  - path: orders/db                # <component>/<inner>, keys never indexes
    cluster: east                  # with path, the key: one entry per placement ("" is the hub)
    namespace: team-a
    type: dbaas-database
    definition: vela-system/dbaas-database   # with definitionRevision, the kept copy #delete runs
    definitionRevision: 5d1e07ab93c2f014     # a hash of the template and status rules
    appRevision: shop-v3           # the revision whose deploy last ran a root entry; earlier ones are pruned
    inputHash: 9f2c41d0a1b2c3d4    # what #apply last settled on
    settled: true
    healthy: true
    failed: false
    message: available
    properties: {name: orders}     # the inputs #apply last ran with, for #delete
    outputs: {id: db-2, host: db-2.dbaas.local}
    records:
    - kind: dbaas-database
      id: {id: db-2}
      at: https://dbaas.example.com/v1/databases/db-2   # where #get reads it; with kind, the shared identity
      desired: 4be1c0ffee12ab34    # hash of what this placement asks the object to be
      sent: 9d41b7e02c6a5f13       # hash of the unread fields last sent (the update takes them, the read never returns them)
      recordedAt: "2026-12-19T20:26:08Z"                # first recorded wins a conflict
    observed: {observedAt: "2026-12-19T20:31:08Z", exists: true, drift: [], keep: {health: available}}
    children: [{name: user, type: dbaas-user, outputsHash: 3e5a90c4d1f2b7a8}]   # creation order, for reverse removal; outputsHash: what #apply last passed on from the part
    objects: []                    # what a plain inner part dispatched
    deleteFailingSince: null       # set while #delete keeps failing
    corrections: ["2026-12-19T20:31:08Z"]               # drift corrections within the window
    driftHold: null                # set while correction is stopped: {inputHash, fields, since}
    hold:                          # set while a conflict holds the run
      inputHash: 9f2c41d0a1b2c3d4
      backoff: 4m0s
      until: "2026-12-19T20:34:51Z"
      conflicts: [{path: repo, cluster: east, holder: local, kind: github-repository, at: https://api.github.com/repos/acme/shop}]
  compositionDefinitions:          # one copy of each definition a run used
  - definition: vela-system/dbaas-database
    revision: 5d1e07ab93c2f014
    composition: true
    template: "..."                # with healthPolicy and customStatus, what the engine runs
    appRevision: shop-v3           # the revision that took this copy for types
    types: [dbaas-database]
```

How the pieces of an entry relate:

```mermaid
classDiagram
  direction LR
  class ResourceTracker {
    type: root
    compositions[]
    compositionDefinitions[]
  }
  class CompositionEntry {
    path, cluster: the key
    type, definition, definitionRevision, appRevision
    inputHash, settled, healthy, failed, message
    properties, outputs
    deleteFailingSince, corrections, driftHold, hold
    asks[]: cluster, inputHash (hub-only parts)
    placementsHash
  }
  class CompositionRecord {
    kind, id
    at: where #get reads it
    desired: hash
    sent: hash of unread fields last sent
    recordedAt
  }
  class CompositionChild {
    name, type
    outputsHash
    hubOnly
  }
  class Observation {
    observedAt, exists
    drift[]
    keep
  }
  ResourceTracker "1" *-- "many" CompositionEntry
  CompositionEntry "1" *-- "many" CompositionRecord : records
  CompositionEntry "1" *-- "many" CompositionChild : children, creation order
  CompositionEntry "1" *-- "0..1" Observation : observed
  CompositionChild ..> CompositionEntry : names the entry at path/name
```

Three Application conditions come from compositions: `CompositionConflict` (`True` while a placement is held,
naming both placements and the object; `False`, reason `PlacementsAgree`, once they agree), `CompositionDrift`
(`True`, reason `CorrectionsExceeded`, while a fight with another writer stops correction) and
`CompositionOrphaned` (`True`, reason `DeleteTimedOut`, naming what a timed-out `#delete` left behind).

### Credentials and auth

A call names its credentials and `vela/http` applies them, so the secret never enters CUE:

```cue
#Client: {
	base:         *"https://api.github.com" | string
	credentials?: string                       // a Config's name; always in context.appNamespace
	header: {...}
}
#Call: {
	client: #Client
	$params: request: {
		header: client.header
		if client.credentials != _|_ {auth: config: client.credentials}
	}
}
```

The provider reads the Config from the Application's namespace (never another), takes the scheme from the Config's
template, adds what the scheme needs and sends. Nothing it read is returned, so the secret is never in the CUE value,
a record, the ResourceTracker or a log, and a generated composition reads no secret at all. A call whose
credentials cannot be resolved (no Config, another template, a missing value, a failed token grant) sends nothing
and fails naming the Config and the cause, never a value.

| Scheme (ConfigTemplate) | The Config holds | The provider |
|---|---|---|
| `http-bearer` | `token` | `Authorization: Bearer <token>` |
| `http-basic` | `username`, `password` | `Authorization: Basic ...` |
| `oauth2-client-credentials` | `tokenURL`, `clientID`, `clientSecret`, optional `scopes` | the client-credentials grant; the token cached until a minute before it expires |
| `aws-sigv4` | `region`, `service`, `accessKeyID`, `secretAccessKey`, optional `sessionToken`, `roleARN` and `externalID` | signs every request and its body (Signature V4), assuming `roleARN` first where set, the role's keys cached the same way |
| `gcp-service-account` | `key`, the service account's JSON key file; optional `scopes` (`cloud-platform` when unset) | a JWT signed with the key exchanged for an access token, cached the same way |
| `http-header` | `header`, the name the API reads its key from (`X-API-Key`), and `value` | `<header>: <value>`; a header that says how a request is carried (`Host`, `Content-Length`, `Transfer-Encoding`) is refused |

- **A ConfigTemplate per scheme**, shipped in the chart: sensitive, so the values are usable by `vela/http` and
  never readable back (`velaconfig.#Read`, `config.#ReadConfig`, VelaUX), and system-scoped, so every namespace
  makes its own Configs from them. Generated components take `credentials: string`, the Config's name.
- **Keys only.** A cloud Config must carry keys; none falls back to the controller's own cloud identity (IRSA,
  workload identity), since every such call would act as the controller.
- **The cache** is per controller replica, keyed by the Config's UID and resourceVersion and its properties
  Secret's, so a rotated secret never reuses what the old one minted. It holds at most 1,024 entries, and calls
  needing a token at once share one grant. Shards mint their own: sharing would put live tokens in Secrets.
- **After the guard.** The guarded client checks the URL first, and a token grant or an STS call goes through the
  same checks. A redirect to another host drops the token or keyed header; a signature is never carried to another
  request.
- **Sources too.** A SourceDefinition's calls resolve credentials the same way.
- **Two repos.** pkg's `vela/http` takes a typed `request.auth`, and its `util/httpauth` applies the schemes and
  caches; pkg's own provider resolves no Configs, so it refuses a call naming one. kubevela's guarded wrapper
  resolves the Config and calls `httpauth`. Workflow HTTP steps use workflow's own provider and adopt the same
  library later.
- **Another server** is the component's `baseURL` parameter, since a sensitive Config cannot be read for one.
- **A Config change alone runs nothing.** The next call that runs (a read at its interval, an apply for a
  parameter change) uses the new values.

```mermaid
sequenceDiagram
  participant T as template
  participant G as guarded vela/http
  participant R as Config resolver
  participant A as httpauth (pkg)
  participant S as token server
  participant API as API
  T->>G: #35;Do, request.auth config "db"
  G->>G: URL allowed?
  G->>R: Config db in context.appNamespace
  R-->>G: scheme oauth2-client-credentials, values
  G->>A: apply the scheme
  alt token cached for this Config and resourceVersion
    A-->>G: Authorization header
  else
    A->>S: client-credentials grant, through the same guard
    S-->>A: token, expires in
    A-->>G: Authorization header, token cached
  end
  G->>API: request
  API-->>G: response
  G-->>T: status, body (no header, no secret)
```

### Calling an API

A composition's calls go through the guarded `vela/http`, which keeps them inside what the API allows.

- **An API that asks to wait is waited for.** A 429 or 503 inside a composition run fails the call, so no
  template reads it as a missing object, and the part is held as long as `Retry-After` asks: 30s when it names
  none, an hour at most. A part held by a `#read` keeps what its last read found, healthy or not; nothing is
  sent until the hold ends, even when a parent runs again. A preview counts the part as not previewed. The
  same holds for a token endpoint or AWS STS asked for a credential on the way. The part's message gives the
  wait in whole seconds, rounded up: "rate limited by api.github.com, trying again in 50s".
- **Per-host limits.** `composition-settings`' `rateLimits` sets the requests a second compositions on a
  controller may send each host (`{host: api.github.com, perSecond: 5, burst: 10}`), so Applications sharing an
  API stay inside its limit. A call waits up to a second; a longer wait is the part's, as a 429's is, so no
  reconcile blocks on it. The limit is per process: each replica holds to it, and so does an API server or
  CLI previewing, whose reads count against the same API.
- **Reads ask whether anything changed.** A GET that carried an `ETag` is kept, per replica, under the
  credentials' identity, the URL and its `Accept` header, at most 1,024 of them and none over 1 MiB or marked
  `no-store`. The next read sends `If-None-Match`, and a 304 is answered with what was kept. On GitHub a 304 does
  not count against the rate limit.

### Drift

`#read` observes which parameters the live object no longer matches and reports them in `context.observed.drift`
and the component's status. `#Diff` compares only what the parameters set, recursing into objects, so fields the
server fills in (defaults, timestamps, URLs) never read as drift. Create-only fields are never compared, so never
corrected. It compares by meaning rather than by spelling, which is where Terraform providers grow their
`DiffSuppressFunc`s:

- **Numbers by value,** so `1` and `1.0` agree.
- **JSON in a string by what it encodes.** An IAM policy the server hands back re-indented and re-ordered is not
  drift; one with a changed statement is.
- **Sets in any order.** Lists compare in order, except those a definition names in `sets`; the generator names
  every list the document marks `uniqueItems`.

**Drift is corrected by default.** A read that finds drift marks the entry unsettled, as a read that finds the
object gone does, so `#apply` runs at the next reconcile and puts the parameters back through `#update`. A
component opts out with the `drift` policy:

```yaml
policies:
- name: hands-off
  type: drift
  properties:
    components: [repo]
    mode: report          # correct (the default), report or observe
    deletion: delete      # delete (the default) or orphan
    ignore: [labels]      # parameter paths never compared
    maxCorrections: 10    # overrides composition-settings for these components
    window: 1h
    adopt:                # objects already there for parts to take on
    - path: repo          # the part; the component when the policy names one
      kind: github-repository
      id: {owner: acme, name: shop}
```

| Field | What it does |
|---|---|
| `mode: report` | finds and reports drift, never corrects it |
| `mode: observe` | adopts what is there and changes nothing: creates, updates and deletes are all off. A missing object is reported ("the drift policy only observes: nothing is created"), not made. Observing implies `deletion: orphan` |
| `deletion: orphan` | deleting the component drops its records and never runs `#delete`; `CompositionOrphaned` (`True`, reason `OrphanedByPolicy`) names what was left. The entry keeps the choice the part last ran under, so removing the policy and the component in one change still orphans |
| `ignore` | paths under the parameters that `#Diff` never compares, for a field another system owns (labels a cost tool writes) |
| `adopt` | gives a part its first record of `kind` as `id`, for an object made outside KubeVela. The part runs read-only until it finds the object, then keeps the record; from then on the object is the part's under the policy's `mode`, corrected and deleted like anything it made unless the policy observes or orphans. An id naming nothing fails the part ("... is not there to adopt: nothing is created"). Once the part holds a record of the kind, `adopt` does nothing |

**Adopt is how a type found only by its record is taken on.** Observe finds an object by what the part's
parameters name, which works where the identity is the caller's (a user's name in its database). Where the server
assigns it (a database's id), only a record finds it, so observe has nothing to look up; `adopt` supplies the record,
as Terraform's `import` does. The read-only run is held at the transport like observe, so a template that ignores
`context.observeOnly` still cannot create in the object's place.

**Observe is held at the transport, not trusted to the template.** Generated components read
`context.observeOnly` and turn `#Resource`'s `changes` off, but a hand-written one may not. For the run, the engine
puts the guarded `vela/http` in a read-only call mode, which refuses every method but `GET`, `HEAD` and `OPTIONS`
before anything is sent: "PUT .../things/x was not sent: the drift policy only observes".

**A fight with another writer is held.** When something else keeps changing the object (a person in the API's own
UI, another tool), correcting at every read would flip it back and forth for ever. The engine counts each
placement's corrections; after `maxCorrections` within `window` it stops correcting, reports drift only, and sets
`CompositionDrift` (`True`, reason `CorrectionsExceeded`, naming the component, the cluster and the fields). A
change to the component's inputs clears the count and the hold. The defaults, 5 corrections within 1h, come from
`composition-settings` (`drift: {maxCorrections: 5, window: 1h}`) and the policy overrides them per component.
Drift is found at the read interval, so with the 5m default a fight is held within about half an hour.

```mermaid
flowchart TD
  read(["#read at its interval"]) --> found{"object there?"}
  found -- "no" --> mode0{"mode"}
  mode0 -- "observe" --> rep0["reported: the drift policy only observes, nothing is created"]
  mode0 -- "correct, report" --> recreate["unsettled: #apply makes it again"]
  found -- "yes" --> diff{"#Diff over what the parameters set, less ignore"}
  diff -- "none" --> ok["healthy by the rules, observation stored"]
  diff -- "fields" --> mode{"mode"}
  mode -- "report, observe" --> rep["drift in status, never corrected"]
  mode -- "correct" --> count{"corrections in window below maxCorrections?"}
  count -- "yes" --> fix["unsettled: #apply puts the parameters back, count + 1"]
  count -- "no" --> hold["CompositionDrift, CorrectionsExceeded: reported only"]
  hold -- "inputs change" --> clear["count and hold cleared"]
```

### Sensitive values

Some APIs return a secret exactly once: the password of a new database user, the key of a new API token. It has
to land somewhere the Application's workloads can read, and nowhere else.

```cue
#apply: composition.#Resource & {
	// ...
	secret: {name: parameter.secretName, data: {password: state.password}}
}
```

- **`#WriteSecret` writes straight to the placement's cluster**, in the component's namespace, labelled with the
  Application and the part's path. It never goes through the ResourceTracker, which records every dispatched
  object in full. It refuses to overwrite a Secret it did not write, and `#delete` removes the Secrets the part
  wrote.
- **Every value written is marked for the reconcile.** A record's id or fields, an output, or a plain part's
  properties holding one, whole or as a substring of six characters or more, is refused naming the field and the
  part: "outputs.dsn holds a value written to a Secret; sensitive values reach only the Secret". CUE carries no
  taint through expressions, so a check on the result is what stops a template building a DSN from a password.
- **`#Resource` and `#Observe` take `secret`**, written once the object is recorded, and again when `#read` finds
  it (a rotated key).
- **The generator finds sensitive fields itself** (`format: password`, plus any the config lists under
  `sensitive`) and refuses a config that names one as an id or an output. A generated component takes an optional
  `secretName`, defaulting to `<app>-<path>`, and outputs it, so a workload mounts the Secret by name.

### Creates that may repeat

A crash between the create call and `#Record` repeats the create. Three things stop that making a second object:

- **Look before creating.** A generated composition finds the object by name first, where the API allows it.
- **An idempotency key.** `context.createKey` is a random key the engine saves in the entry before `#apply` runs,
  kept until the run settles, so a create repeated after a crash carries the same key and the API answers with the
  object it already made. The engine makes one only for a template that mentions `context.createKey`. The
  generator sends it in the operation's `Idempotency-Key` (or `X-Idempotency-Key`) header, or the header the
  config names under `idempotencyKey`.
- **Flagged otherwise.** A type with neither gets the annotation `composition.oam.dev/create-may-repeat: "true"`, and
  `vela def gen-openapi` warns naming it.

**Long creates answer 202.** A create the API accepts with `202` and a `Location` is recorded as an operation
(`<kind>/operation`) straight away, so a restart polls it rather than creating again, and the part waits with
"`<kind>` is being created". `#Resource` reads the operation through `#poll` each recheck. The definition says what
done and failed look like (`pollDone`, `pollFailed`) and where the object is (`pollResult`), and on done the object
is recorded in place of the operation (`#Record` with `replaces`). A failed operation drops its record through
`#Forget`, and the next run creates again with a new key.

```mermaid
stateDiagram-v2
  direction LR
  [*] --> KeySaved: #apply will create, createKey saved in the entry
  KeySaved --> Created: POST answers 201, recorded
  KeySaved --> Operation: POST answers 202, operation recorded
  KeySaved --> KeySaved: crash before the record, POST repeated with the same key
  Operation --> Operation: polled each recheck, being created
  Operation --> Created: pollDone, object recorded, replaces the operation
  Operation --> [*]: pollFailed, operation forgotten, next run creates with a new key
  Created --> [*]: settled, key cleared
```

The generator writes this from config:


```yaml
dbaas-backup:
  create: POST /databases/{id}/backups     # answers 202, Location: /operations/{op}
  async:
    status: {field: status, healthy: [done], failed: [failed]}
    result: backup                         # the object, in the finished operation
```

### Saved results

A call before a wait runs again each time `#apply` is re-entered. For calls that change something remote, the
engine keeps each call's result per generation, keyed by its path, and answers a repeat from it. Until that
exists, such calls must be safe to repeat.

## Generating from OpenAPI

`vela def gen-openapi` turns an OpenAPI 3 document into the first two layers: a **Package** of typed functions, one
per operation, and **components** over it for the resources the config names. Azure Service Operator v2 (generated
from Azure's OpenAPI specifications), ACK (from AWS's SDK models with a `generator.yaml` per service) and
HashiCorp's `tfplugingen-openapi` show the shape works at scale. All of them learnt the same thing: a document does
not say which operations make up a resource, so a small config does.

```yaml
api: github
package:
  path: github/repos                 # the import path
  tags: [repos]                      # every operation tagged repos, beyond those the resources use
auth:
  scheme: http-bearer                # the credentials parameter names a Config of this template
headers:
  Accept: application/vnd.github+json
resources:
  github-repository:
    create: POST /orgs/{org}/repos
    read: GET /repos/{owner}/{repo}
    update: PATCH /repos/{owner}/{repo}
    delete: DELETE /repos/{owner}/{repo}
    lookup: {owner: org, repo: name}            # parameters that find it before it is recorded
    id: {owner: owner.login, repo: name}        # from the response; parameter.<name> where it has none
    outputs: {url: html_url, owner: owner.login, name: name}
    health: {field: status, healthy: [available], failed: [failed]}   # without it, healthy once it exists
    readInterval: 10m
sources:
  github-repository-info:
    read: GET /repos/{owner}/{repo}
    ttl: 5m
    output: {name: full_name, branch: default_branch}   # the whole response by default
    cacheBy: [cluster, "appLabels[team]"]               # appNamespace is always in, through the credentials
```

```
vela def gen-openapi --spec github.json --suggest --api github > github.yaml   # propose, then edit
vela def gen-openapi --spec github.json --config github.yaml -o definitions/
```

```mermaid
flowchart LR
  spec["OpenAPI 3 document"] --> suggest["--suggest"]
  suggest --> cfg["config: resources, sources, auth, package tags"]
  edit["the author edits it"] --> cfg
  spec --> gen["vela def gen-openapi --config"]
  cfg --> gen
  gen --> pkgo["Package object<br/>one function per operation, per tag"]
  gen --> comps["components over #Resource<br/>with status rules, #read, #delete"]
  gen --> srcs["SourceDefinitions<br/>one per GET named"]
  gen --> tests["a vela def test beside each component"]
  pkgo --> apply["vela def apply, kubectl apply"]
  comps --> apply
  srcs --> apply
  tests --> run["vela def test, passes as generated"]
```

The second writes the components as CUE and the Package as an object to apply. `--suggest` proposes resources from
RESTful paths (a POST on a collection, GET and DELETE on the collection plus one parameter) and leaves the rest,
such as GitHub's repositories, for the author to add.

### The Package

```cue
package repos

// #Client is where and as whom a function calls.
#Client: {
	base: *"https://api.github.com" | string
	header: {Accept: *"application/vnd.github+json" | string, [string]: string}
}

// #Call is what every function shares: the call to the http provider and its decoded answer.
#Call: {
	#do:       "do"
	#provider: "http"
	client:    #Client
	$params: {method: string, url: string, request: {header: client.header, body?: string}}
	status:   $returns.statusCode
	response: [if $returns.body != _|_ if json.Valid($returns.body) {json.Unmarshal($returns.body)}, null][0]
	// notJSON: a success whose body is not JSON, which #Resource counts as a failed call.
	notJSON: bool
	// reason: what the server said when it refused or answered with something other than JSON,
	// trimmed and cut to 300 characters; absent when it said nothing.
	reason?: string
	...
}

// #ReposCreateInOrg: Create an organization repository
// POST /orgs/{org}/repos
#ReposCreateInOrg: #Call & {
	client: _
	path: org: string
	body: {
		name:     string
		private?: bool
		visibility?: "public" | "private"
		// ... every property of the request body, typed
	}
	$params: {
		method: "POST"
		url:    "\(client.base)/orgs/\(net.PathEscape("\(path.org)"))/repos"
		request: body: _encoded
	}
	_encoded: [if body != _|_ {json.Marshal(body)}, ""][0]
}
```

A Package cannot import another package (each is built on its own, so `import "vela/http"` fails with
`builtin package "vela/http" undefined`), but a call is matched by its `#provider` name, so each function names
the http provider itself. Request bodies are checked against the document's schema when the CUE compiles, before
anything is sent. Credentials stay out: `#Client` carries a Config's name, and `vela/http` resolves it.

Split by tag. The whole of GitHub's description generates into one Package of 1,307 functions and 1.4 MB, close to
etcd's 1.5 MiB object limit, so a Package per tag is required, not a nicety.

### The components

```cue
_client: repos.#Client & {credentials: parameter.credentials}
_id: [for i in _recorded {i}, _lookup][0]          // the record once it exists, the name before

#apply: composition.#Resource & {
	kind:    "github-repository"
	known:   _known
	desired: _desired
	#get:    repos.#ReposGet & {client: _client, path: {owner: _id.owner, repo: _id.repo}}
	#create: repos.#ReposCreateInOrg & {client: _client, path: org: parameter.org, body: _createBody}
	#update: repos.#ReposUpdate & {client: _client, path: {owner: _id.owner, repo: _id.repo}, body: _desired}
	state: _
	id: {owner: state.owner.login, repo: state.name}
	outputs: {if state.html_url != _|_ {url: state.html_url}}
}
#read:   composition.#Observe & {known: _known, desired: _desired, #get: repos.#ReposGet & {...}}
#delete: composition.#Remove & {recorded: len(_recorded) > 0, #remove: repos.#ReposDelete & {...}}
```

The calls are definitions (`#get`, `#create`) so none runs until `#Resource` places it.

| Document | Generated |
|---|---|
| create path parameters, create body | component `parameter`; function `path` and `body` |
| query parameters | function `query`, escaped and joined |
| in the create body but not the update body | create-only: sent on create, never compared for drift |
| in the update body but not the create body | sent by an update straight after the create |
| in the update body but not the read response | unread: sent with every update and never compared for drift, since no read shows it; the record keeps a hash of what was last sent (`sent`), so a spec change to one still sends an update. A record from before `sent` existed sends them once |
| `readOnly` properties | left out |
| `enum`, `required`, `pattern`, `minimum`/`maximum`, `oneOf`/`anyOf`/`allOf`, integer path parameters | CUE constraints, the same in the function and the component |
| descriptions, defaults | `+usage`, so VelaUX's form and the definition reference carry them |
| the first server | `#Client.base`; the component's `baseURL` parameter replaces it whole, the API's path included (self-hosted installs, such as `https://git.example.com/api/v1`) |
| response properties | `outputs` and `id`, checked against the read response at generation |

Defaults are documented, not set. A parameter the user leaves out is not sent, so the server applies its own
default and the field is never compared for drift. Setting defaults in CUE would send and compare every one.

**Create-only is not immutable.** The first cut marked fields present only in the create body as replace on
change. GitHub's `auto_init`, `gitignore_template` and `license_template` are create-only, and replacing a
repository because someone edited `auto_init` would be absurd. Replace-on-change is opt-in per field in the config
(`replaceOn`), for fields the API documents as fixed (GitHub's `hash_algorithm` says so only in prose).

### The sources

Every GET can also become a SourceDefinition, so Applications, workflow steps and compositions read the API through
the source cache:

```cue
"dbaas-database-info": {type: "source", description: "A database's connection details."}
template: {
	schema: {
		host?:   null | string
		status?: "creating" | "available" | "failed"
	}
	storage: {storageTTL: "1m", onStaleFailure: "use-stale"}
	parameter: {credentials: string, id: string}
	_cacheBy: {cluster: context.cluster, "appLabels[team]": *context.appLabels["team"] | ""}
	_client: v1.#Client & {credentials: parameter.credentials}
	_get:  v1.#GetDatabase & {client: _client, path: id: parameter.id}
	errs: [if _get.status != 200 {"\(_get.$params.method) \(_get.$params.url) returned \(_get.status): \(_get.reason)"}, ...]
	output: {if _get.response.host != _|_ {host: _get.response.host}, ...}
}
```

- **Typed.** `schema` comes from the response, or from the projection's types, so `$(source.db.hots)` fails at
  admission.
- **No secret in the source.** `vela/http` resolves the Config the call names, as for components. A source that
  reads a Config itself uses `vela/velaconfig`'s `#Read`; the source compiler leaves `vela/config` out on purpose.
- **Keyed by who asked.** Credentials are read from `context.appNamespace`, so that is always in the key: two teams'
  `db` Configs never share an entry. `cacheBy` adds more, and the generator refuses a field the cache-key rules do
  not allow, with the error admission would give.
- **Stamped on apply.** The generator does not write `$internal`; applying it stamps the key like any source.
- **Projected.** Every source value is stored, so `output:` is worth writing: a GitHub repository is about 6 KB.
- **VelaUX.** A list endpoint as a source can feed a parameter's choices: "pick a team" becomes the real teams.

A generated component is three layers deep, and so is a source: the API document, the Package function, the
definition. Authors only write the config.

### Prototype

Four branches on the forks, no PRs: two in kubevela, one in pkg and one in velaux.

- `feat/openapi-compositions`, the generator: `pkg/definition/openapigen` (config, schema to CUE, the Package,
  components, sources, `--suggest`), `vela def gen-openapi`, and `pkg/cue/cuex/providers/composition`.
- `feat/compositions-engine`, stacked on it, the controller slice behind the `EnableCompositions` gate:
  `spec.type` and `spec.compositions`, admission by type, the `CompositionCompiler`, `pkg/composition` (the engine),
  the Application controller's wiring, `composition-settings`, `#Claim`, drift correction, and the credentials
  resolver and ConfigTemplates, the parts reader and the CLI. It pins kubevela/pkg to the fork's `feat/http-auth`
  with a `replace` of its own, swapped for an upstream version once that merges. The chart's
  `featureGates.enableCompositions` passes the gate only when it is on (an image older than the gate exits on an
  unknown one) and turns on the controller's watch of Packages.
- `feat/compositions` in velaux: the parts in the application and resource graphs, record nodes, failed parts, and
  compositions in dry-run, reading through the engine's `composition.ReadParts`.
- `feat/http-auth` in kubevela/pkg: `vela/http`'s typed `request.auth` and `util/httpauth`, the five schemes and their
  token cache.

The generator, through cuex with a test engine:

| Check | Result |
|---|---|
| a generated GitHub repository against a fake GitHub API, through cuex with the real `vela/http` and the generated Package | create, steady state (one GET), drift reported by `#read` and corrected by `#apply`, rename in place through the record, adopt by name, update-only fields following create, delete by record only, a failed create reported with no record |
| a hand-written `team-service` over the generated repository and repository webhook, run by a test engine | the webhook waits on the repository's outputs; records sit under `team/repo` and `team/hook`; dropping the webhook from the spec deletes it and keeps the repository; deleting the composition removes the webhook, then the repository |
| a DBaaS composition (a database that is "creating" for two reads, then "available" with a host; a user only on an available database) | the user waits on the database's health, not its outputs; the host the create did not return reaches the composition's outputs through the read; no calls between reads once healthy; each part reads on its own interval (5 and 10 minutes); a failed database fails the composition instead of waiting |
| a generated source, applied and resolved | stamped `keyInputs: ["cluster", "appLabels[team]", "appNamespace"]`; resolves to the projection, accepted by its schema; a `cacheBy` field outside the rules refused at generation |
| GitHub's full description (14 MB, 858 paths) | 32 resources suggested, each generating and compiling against its Package |
| Grafana's description | 11 resources suggested, all compile |
| all 1,307 GitHub operations as one Package | generates; 1.4 MB, hence split by tag |

Typing paid off at once: GitHub's `pull_number` is an integer path parameter, and the first cut typed the
component's parameter as a string; compiling the component against its Package refused it.

The controller slice, on two k3d clusters (a hub and a joined `east`) with the controller on the host, against fake
GitHub and DBaaS APIs, the definitions generated by `vela def gen-openapi`:

| Proven on k3d | Result |
|---|---|
| a DBaaS composition (database, user, a plain inner ConfigMap) and a generated GitHub repository on two placements | converged; one repository create shared by both placements, a database and user each; `status.services` shows `orders`, `orders/db`, `orders/user`, `orders/conn` per placement with outputs as details, each on its own entry from the first reconcile |
| controller restart | no creates; reads only when due |
| `#Observe` interval against `--composition-read-interval=30m` | `interval: "1m"` read every minute for 12 minutes; the component without one read not at all |
| plain inner outputs through `valueFrom`; object-adding and patch traits | the value read from the live ConfigMap; an object-adding trait made and collected its object; a patch trait failed the step naming the trait before anything was dispatched |
| a component removed; a placement dropped from the topology | user before database on each placement; only the dropped placement's own objects went, the shared repository stayed |
| a `#delete` failing with 500 | the Application's deletion held, naming the call, retried every 15s, and finished once the API answered; with `onTimeout: orphan`, `CompositionOrphaned` after the timeout, the database left on the API |
| placements wanting different repository descriptions | `CompositionConflict` naming both and the object; no PATCH in five minutes; the held placement read at 0:00, 0:15, 0:52, 2:43, 4:43, its hold then at 4m; agreeing through a spec change showed `False`, `PlacementsAgree` |
| drift on a generated GitHub repository, read every minute, `composition-settings` allowing 2 corrections an hour | a hand edit put back within 44s (the read, then one GET, PATCH and GET at the 15s recheck); a second the same; the third held, `CompositionDrift` (`CorrectionsExceeded`) naming `description`, no PATCH while held; a spec change ended the hold within 4s, count cleared; a component under the `drift` policy's `report` mode read and reported, never patched |
| credentials | GitHub through an `http-bearer` Config and DBaaS through `oauth2-client-credentials`, both made with `vela config create` in `team-a`, values in their properties Secrets: the Application converged with one grant serving a POST and two GETs; neither secret in the Application, revisions, events, ResourceTracker or controller log; a wrong client secret failed the next call with `token grant from <host>: invalid_client (status 401)`, the old token not reused, and putting it back recovered with a new grant and the pending PATCH; a wrong token read as `returned 401`, then recovered |
| `composition-settings` | a composition defined in `team-a` refused naming the Config; listed there, it ran with no restart |
| admission | an untyped `#apply` refused; the generated SourceDefinition admitted, and a nullable field it projects accepted in an expression |

Since then, built and tested in unit and envtest:

| Built | Result |
|---|---|
| creates that may repeat | one key per create kept across reconciles and sent as `Idempotency-Key`, the same after a restart mid-create, cleared once settled; a generated DBaaS backup answering 202 recorded as an operation, polled, then recorded as the backup; a failed operation forgotten and created again with a new key; a type with no lookup and no key annotated and warned about |
| `vela def test` | `#CompositionRun` creating, reading, planning drift, correcting it and deleting through the real engine with mocked `vela/http`; an observe case adopting with reads only and orphaning on delete; an unmocked call failing the step; tests generated for the DBaaS and GitHub fixtures passing as generated |
| change control | a preview reporting the create, the update with its fields, a drift correction, a removal as delete or forget, with GETs only sent and the engine's entries untouched; `vela dry-run` printing each composition's calls and `--changes-json` the `resource_changes` shape |
| the drift policy | `observe` adopting an existing object with its GETs only, drift reported, never corrected; a missing object reported, not created; a hand-written `PUT` refused at the transport; `deletion: orphan` leaving the object and its Secret with `OrphanedByPolicy`; `ignore` paths not compared; a re-serialised JSON policy and a reordered set not drift, a changed statement and a missing member drift |
| sensitive values | a generated DBaaS user's password, returned on create only, written to `<app>-<path>` and in no record, output or tracker field; a template putting it in an output, a record id or a plain part's properties (whole or inside a DSN) refused naming the field; a Secret the controller did not write never overwritten; the Secret gone with the part |

Then on k3d (one cluster, the controller on the host, a fake DBaaS behind OAuth2, the definitions and their tests
from `vela def gen-openapi`):

| Proven on k3d | Result |
|---|---|
| a composition of a database, its user and a backup | the user's password in Secret `shop-orders-user` and in no Application, revision, tracker, event, ConfigMap or controller log line; the backup's 202 recorded as an operation, polled, then recorded as `bk-2`; deleting the Application removed backup, user and database in that order, and the Secret |
| a controller restart while the backup's operation ran | one `POST` with one `Idempotency-Key`, the key kept in the entry across the restart, the same operation polled by the new process until done, the key cleared once settled |
| `vela dry-run` against the running Application | nothing changed: no changes; a new size: `~ shop.orders.db: size` with the `PATCH` it would send, no changing call sent, `--changes-json` naming the update; offline, the composition named and nothing sent; VelaUX's dry-run showing the same |
| a workflow `suspend` step before `deploy` | a new composition made nothing until `vela workflow resume`; a size change left the database as it was for a minute while suspended, and went out on resume |
| `mode: observe` | a user made directly on the API adopted with GETs only and recorded to orphan; a missing one reported, never created; deleting both Applications sent no `DELETE` and the adopted user stayed |
| `adopt` | a database made on the API adopted by its id with GETs only, then resized with one `PATCH` and deleted with the Application; an inner part (`orders/db`) adopted the same way, its user and backup made on it; an id naming nothing failed the part with no `POST` |
| generated tests | `vela def test` on the generated output: database and user pass, the async backup parked `@pending` |

It found one bug: previewing a create whose identity the server assigns failed on the record's CUE error. A preview
now names each part it stopped at as known after apply.

Then on the shared demo cluster, where every 1.13 feature runs together, and on k3d to prove each fix:

| Found | Fixed, and proven |
|---|---|
| a plain part on another cluster read its health from the hub | read on the part's own cluster (unit) |
| an `apply-component` step then a deploy step made the database twice: one entry keyed `""`, one `local` | the hub is `local` whether named or not; on k3d a deploy added to a running Application kept `db-1`, one entry `keep@local` |
| a database deleted outside was made again on every pass (`db-2`, `db-3`, ...) | a create after a 404 replaces the kind's records; on k3d `db-1` deleted outside was made again once in four minutes, the record naming `db-2` |
| a record the tracker refused to save was lost, so the next run created again | kept in memory and put back before the part runs again (unit) |
| after the database was made again, its user and the composition's outputs stayed on the old id | a part's changed outputs run `#apply` again; on the demo cluster a tracker reset to the stuck state healed to the new database within a minute and held, with no calls and no tracker writes over two quiet minutes |

Unit and envtest only: a trait on a composition that settles over several reconciles, and a
`composition-settings` Config outside `vela-system` granting nothing. Not proven anywhere yet: prune through nested
compositions, and a real API.

Not built in the slice: `#RenderComponent`, `#Dispatch`, `#Delete`, `#Orphan`, `#Keep`, `#Adopt`,
`context.previous.outputs`, record spill, marking a Config's sensitive keys read by a hand-written composition, saved results, the `drift` policy's
admission check (a bad one is refused at reconcile, naming it), plans across a topology's placements before they
first run (`vela dry-run` plans a new component at the hub), auth in
workflow HTTP steps, AWS SigV4 and GCP against the real services (unit-tested against fakes), the
declarative `components:` form, the `composition` source surface, `failed` for components that are not
compositions, health for a composition's traits, and moving `at` when an object is made again (see
[Open questions](#open-questions)).

### What the generator still needs

- **Status codes per API.** 404 on read means gone (recreate or report, per policy), 409 on create means it exists
  (adopt), 429 and 5xx retry with backoff. GitHub also answers 301/307 for renamed repositories.
- **Other asynchronous shapes.** 202 with `Location` is generated; Azure's `Azure-AsyncOperation` and
  `x-ms-long-running-operation`, and Google's operation resources (a 200 with an operation body), are not yet.
- **Sub-resources** (branch protection under a repository) as their own components taking the parent's identity.
- **Pagination** for lookups and bulk adopt.
- **Typed responses.** Functions decode the response but do not type it yet.
- **Other bodies.** Stripe takes `application/x-www-form-urlencoded`; Swagger 2.0 documents need converting first
  (kin-openapi has `openapi2conv`).
- **Clashing names in `--suggest`.** GitHub has hooks under organisations and under repositories; the first wins.
- **The scheme's ConfigTemplate** named in `auth.scheme` is checked against the schemes at generation, not
  against the cluster. `auth.value` builds a header from a readable Config, so a token there is readable too;
  `http-header` covers the same APIs from a sensitive one.
- **Regeneration.** A newer document emits a new Package version and new DefinitionRevisions; KEP-2.27's
  compatibility check flags breaking changes before they ship, and a crate (KEP-2.32) ships the Package and its
  components together.
- **Tests from `examples`.** Generated tests build their objects from the schemas; the document's own `examples`
  and the async lifecycle are next.
- **Conditional reads for sources.** A composition's reads are conditional (see [Calling an API](#calling-an-api));
  a source's are not yet, where a 304 would extend its TTL.
- **Sources in `--suggest`.** Every GET outside a resource is a candidate, around 600 on GitHub, so suggestions are
  for picking from.
- **Paged sources.** A list source follows `Link` headers to a configured cap, and refuses rather than truncating.
- **Seeding the first observation from `#apply`.** The engine reads straight after a create today, one GET that
  the create's own response could answer.

## Testing

A composition's behaviour is spread over reconciles: a create, a read ten minutes on, a correction, a delete. So
its `vela def test` case is a run of steps, as `terraform test` runs `run` blocks, against the real engine and no
cluster:

```cue
"creates, finds drift and deletes": test.#CompositionRun & {
	definition: "dbaas-database"
	packages: ["package-dbaas-v1.yaml"]
	parameter: {credentials: "api", name: "orders", size: "small"}
	mocks: "vela/config": "#ReadConfig": {$returns: config: token: "t"}
	steps: [{
		mocks: "vela/http": "#Do": [
			{$params: method: "POST", $returns: {statusCode: 201, body: #"{"id":"d1","size":"small"}"#}},
			{$params: method: "GET", $returns: {statusCode: 200, body: #"{"id":"d1","size":"small","status":"available"}"#}},
		]
		expect: {settled: true, healthy: true, records: [{kind: "dbaas-database", id: id: "d1"}]}
	}, {
		command: "plan"
		after:   "10m"
		mocks: "vela/http": "#Do": {$params: method: "GET", $returns: {statusCode: 200, body: #"{"id":"d1","size":"large"}"#}}
		expect: plan: changes: [{action: "update", fields: ["size"]}]
	}, {
		command: "delete"
		mocks: "vela/http": "#Do": {$params: method: "DELETE", $returns: {statusCode: 204, body: ""}}
		expect: deleted: true
	}]
}
```

- **A step** applies (the default), plans or deletes. It can change the parameters, move the clock on with `after`
  so a read or recheck falls due, and carry its own mocks before the case's. What it records and writes is what
  the next step starts from.
- **It is matched against** settled, healthy, failed, message, outputs, errors, records, drift, every part by path,
  the Secrets written so far, the plan, whether a delete finished (and what it held or orphaned), and the calls
  made.
- **Every call that reaches outside is mocked**: usually `vela/http` by method and URL, and `vela/config`. An
  unmocked call fails the step whatever the case expects, since an engine that carried on past it shows nothing
  about the definition.
- **Mocks answer in turn.** A mock may carry `times`, answering that many calls before the next mock does, so one
  list answers the look before a create with 404 and the read after it with 200.
- **Plans and observe stay honest.** In a plan step, or under an observe policy, a changing call goes to the
  guarded `vela/http`, which plans or refuses it, never to a mock.
- **Inner parts.** A case names the definitions its parts use (`definitions`); a plain part is not rendered, it
  reads as applied and healthy, with its properties in `parts`.

**`vela def gen-openapi` writes a test beside every component**: create (looking first where the type is found by
name), a clean plan, a field drifted where the update body has one to drift, and a delete, with objects built from
the document's schemas. Sample strings differ per field so none is part of a value its Secret holds, and a
sensitive field's value is expected in the Secret. They pass as generated, so a definition ships tested, and its
author extends the file. An asynchronous create is generated `@pending` for now.

## Change control

**A composition is operated as a component.** A user learns nothing new to change, gate or watch one: the
Application's spec is what it wants, and the controller reconciles it the way it reconciles any other component.

| Need | Same as any component |
|---|---|
| Preview | `vela dry-run -f app.yaml`: manifests for the other components, each composition's calls after them |
| Approval before a change goes out | a workflow `suspend` step before `deploy`, resumed with `vela workflow resume`, or `publishVersion` |
| A definition's new revision | `app.oam.dev/autoUpdate`, and version pins on the type |
| A change made outside KubeVela | the `drift` policy: corrected, or reported only |
| Policy over the change | `vela dry-run --changes-json` in `terraform show -json`'s `resource_changes` shape, so conftest, checkov and Infracost read it |

**A definition reaches a composition as it reaches a component**, inner parts included. A running Application keeps
the definitions its revision took: the component's own type from the ApplicationRevision's copy, and each inner
part's type from the copy that revision's first run read, so every placement of one revision runs the same
definition however long its rollout takes. Republishing a definition changes nothing until the Application's spec
next changes, or at once with `autoUpdate`. Each copy is kept once in the root tracker's
`spec.compositionDefinitions`, and an entry names the copy that made it, so `#delete` runs that definition after
the definition is republished or its type retired.

There is no plan pinning, held plan or approve command of its own: those would be a second approval mechanism
beside the workflow's, and an operator would need to know which applies to which component.

**One preview, not two.** A user previews an Application, not a kind of component, so `vela dry-run` shows both:
the manifests the other components render, then what each composition would do. A separate `vela plan` would show
the compositions and nothing else, while dry-run showed everything else. Under continuous reconciliation a preview
command is for the change a person makes; what the controller does on its own is governed as for any component:
`autoUpdate` for a definition upgrade, the `drift` policy for a correction.

**A preview is a reconcile that sends no changes.** Dry-run previews each composition component against what the
cluster's copy of the Application recorded in its root tracker, on a copy of those entries. Reads are sent. A
changing call goes to the guarded `vela/http` in preview mode, which records it against the part that made it and
answers as the API would on success, echoing the body with `X-Vela-Planned: true`, so the template carries on and
what follows it is previewed too. Secrets are not written and plain parts are not dispatched. A read that finds
drift is followed by a second pass, since the correction is the next reconcile's.

```mermaid
sequenceDiagram
  participant U as vela dry-run
  participant T as root tracker (copied)
  participant E as engine, preview mode
  participant G as guarded vela/http
  participant API as API
  U->>U: render the other components' manifests
  U->>T: copy the composition entries
  U->>E: run each composition against the copy
  E->>G: GET /databases/db-2
  G->>API: GET, sent
  API-->>G: 200
  E->>G: PATCH /databases/db-2
  G->>G: not sent, recorded against shop.db
  G-->>E: 200, the body echoed, X-Vela-Planned true
  E->>G: POST /databases/db-2/users
  G->>G: not sent, recorded against shop.db.user
  E-->>U: parts: update size, create user, with their calls
  U->>U: manifests, then the preview as YAML comments
```

Gating a change is the workflow's job, for a composition as for any component:

```mermaid
flowchart LR
  edit["spec edited: size large"] --> preview["vela dry-run: ~ shop.db size, PATCH"]
  preview --> apply["vela up"]
  apply --> wf{"workflow"}
  wf -- "suspend step before deploy" --> wait["nothing changes on the API"]
  wait -- "vela workflow resume" --> deploy["deploy: #apply sends the PATCH"]
  wf -- "no gate" --> deploy
  deploy --> read["#read finds it applied, healthy"]
```

The preview follows the manifests as YAML comments, so the output still applies with `kubectl apply -f -`:

```
$ vela dry-run -f shop.yaml
...
---
# Application(shop) -- Composition(db)
---

#   ~ shop.db (dbaas-database): size
#       PATCH https://dbaas.example.com/v1/databases/db-2
#   + shop.db.user (dbaas-user)
#       POST https://dbaas.example.com/v1/databases/db-2/users

---
# Application(shop) -- Compositions no longer asked for
---

#   ! shop.old (dbaas-database): the drift policy keeps it, only its record goes

# Compositions: 1 to create, 1 to update, 0 to delete, 1 to forget.
```

With `--offline` nothing can be read, so each composition is named and no calls are shown.

- **Per part:** `create`, `update` with the fields `#Diff` found, `delete`, or `forget` for a part a policy orphans;
  the calls under each. A component removed from the file is previewed as its removal would run.
- **A part that waits** on what only an apply makes (a database becoming available) is named, and what follows it
  is previewed once it is.
- **A part that could not be previewed** (a read that failed, an external provider's call, which a preview never
  sends) is named with why, even when its inputs are unchanged, and the preview never reads "No changes": it ends
  `# Incomplete: N parts could not be previewed, so more may change.` `--changes-json` carries Terraform's
  `complete: false`, so a policy check knows it has not seen everything, and exits 1 after writing what it knows,
  so a check that reads only the exit code does not pass. `complete` is false too while a part waits on what an
  apply returns, but that exits 0: a first deploy always waits.
- **Only the guarded `vela/http` honours a preview.** It is the one provider in `CompositionCompiler` that sends
  changes, which is why compositions may not import another.

## Operating a composition

A user should perceive no difference between a composition and a component: the commands, the pages and the words
are the same. A part is shown where a component would be, named by its path, with its type and its state. Only two
things differ, because a component has nothing like them: a part keeping something outside the cluster has its own
icon, and what it keeps is listed as "Outside the cluster".

### The CLI

No new noun: a composition is used through the component commands.

| Command | For a composition |
|---|---|
| `vela status` | each part as a service, `front/web`, with its type, its state (`progressing`, `failed`, `drifted`, healthy or not) and an "Outside the cluster" line naming its records |
| `vela status --tree` | the parts' own Kubernetes objects (they sit in the root tracker, which the tree never read before), then an "Outside the cluster" table |
| `vela logs`, `exec`, `port-forward`, `status --pod`, `--endpoint` | `-c front/web` names a part; it resolves to the dispatched component, `front-web` |
| `vela dry-run` | the manifests, then each composition's calls; see [Change control](#change-control) |
| `vela def gen-openapi`, `vela def test` | generate and test the definitions; see [Testing](#testing) |

```
$ vela status shop -n team-a
...
Services:

  - Name: front
    Cluster: local
    Type: storefront
    Health: ⏳progressing
  - Name: front/web
    Cluster: local
    Type: webservice
    Health: ✅
  - Name: front/db
    Cluster: local
    Type: dbaas-database
    Health: ⏳progressing
      Message: creating
    Outside the cluster: database db-1
  - Name: front/dns
    Cluster: local
    Type: dns-record
    Health: ❌failed
      Message: 403 from api.example.com

$ vela status shop -n team-a --tree
...
Outside the cluster:

CLUSTER  PART      OBJECT         STATE        READ
local    front/db  database db-1  progressing  just now

$ vela logs shop -n team-a -c front/web
```

The STATE column reads `failed`, `drifted: <fields>`, `progressing`, `healthy` or `unhealthy`, and READ how long
ago the object was last read (`not read yet` before the first read).

The parts are read from the root tracker through one reader (`composition.ReadParts`), which VelaUX's server uses
too, so the CLI and the UI never disagree on a part's state. `-o json` stays the raw Application.

### VelaUX

The application graph nests a composition's parts under it, by path, each with its type, its definition revision and
its health. A composition is drawn as several boxes (it is a component, but many); a part keeping an object outside
the cluster as a cloud; a part that renders objects as a box, as any component is:

![The application graph: front, a composition, with its parts front/db and front/web](images/app-graph-parts.png)

The resource graph shows the objects a part dispatched under the cluster they went to, named by the part's path,
and an object outside the cluster as a node of its own, beside them:

![The resource graph: front-web's Deployment and Service under front/web, and db-1 under front/db](images/resource-graph-parts.png)

An outside object's tooltip names its part, definition, when it was last read, what has drifted and where it lives:

![The tooltip of db-reports: part reports, definition dbaas-database, read just now, drifted size](images/record-tooltip.png)

A part whose status rules say `failed` is drawn failed, not waiting:

![A failed dbaas-database part](images/failed-part.png)

VelaUX's dry-run shows the same preview as the CLI's, after the manifests, through the same code
(`application.DryRunCompositions`).

## Security

Who may use which Package, component and composition, and as whom calls run, belongs to the tenant and permissions
work this release (KEP-2.36, KEP-2.37) and to KEP-2.25's restricted functions. Until they land, compositions run
their calls as the controller, so only composition definitions in `vela-system` are honoured by default. A
`composition-settings` ConfigTemplate, and its Config in `vela-system`, lists further namespaces that may hold them
(`allowedNamespaces`); a composition from anywhere else is refused at render, naming that Config. Only the Config in
`vela-system` is read, so a namespace can never allow itself; tenant-level settings wait for KEP-2.36's Tenants.
System settings are set this way, as data an admin can change and audit, not by controller flag. This KEP needs the following from
them rather than designing its own:

- **The gate at the call, not the import.** A call reaches a provider by its `#provider` name without importing
  its package; a generated Package relies on exactly that. KEP-2.25's gate slice already checks at dispatch, by
  the provider called, and knows which Package wrote a call, so "`vela/http` restricted, `github/repos` granted"
  is expressible. One gap: restrictions live on Package objects, and built-in packages such as `vela/http` have
  none until phase 1's built-in Packages.
- **The compilers a generated Package loads on.** Its functions call `vela/http`, and KEP-2.25 accepts that only
  where every compiler a Package lists in `spec.compilers` has `vela/http`, which `workload` does not. Once that
  field is in the Package CRD, `gen-openapi` writes `spec.compilers: [composition, source]`, where its components
  and SourceDefinitions run, and no others: a step that calls the API adds `workflow` by hand. A generated
  Package outside `vela-system` then imports as `local/` plus its path, which the generated definitions write.
- **A Package as the thing granted.** A function fixes the API and the path; raw `vela/http` reaches any URL.
  Projects get `use` on `github/repos`, not on HTTP.
- **Who it runs as.** A composition's calls run as the Application's operator identity (KEP-2.15).

And of its own:

- **Bounds.** Timeouts and size limits on every call (the guarded HTTP client), and a shared rate limiter per
  endpoint or Config.
- **Sensitive values.** Credentials never enter CUE: `vela/http` resolves them. A secret an API returns goes to
  `#WriteSecret`, and the engine refuses any other way out of the reconcile for it (see
  [Sensitive values](#sensitive-values)). A hand-written composition reading a Config's sensitive keys itself is
  the remaining hole: those values are not marked yet.
- **Credentials never rendered.** The ResourceTracker records every dispatched object in full.

## Against Crossplane and Terraform

| Crossplane / Terraform | Here |
|---|---|
| a CRD per XRD | definitions are data; the Application is the API |
| function pipelines over gRPC | one CUE document; KEP-2.25 external packages for code |
| composition revisions | DefinitionRevisions and version pins |
| `Usage` for deletion order | `#delete` with `#Delete` and `#Orphan` in dependency order |
| connection details (`writeConnectionSecretToRef`) | `#WriteSecret`, refused anywhere else in the reconcile; `outputs` for what is not secret; Configs through KEP-2.34 |
| declarative only | waits and calls beside the dispatch |
| one control plane, one cluster | `#Dispatch` to any joined cluster |
| `terraform plan` and applying a saved plan | `vela dry-run`, `--changes-json` in the same shape, and the workflow's `suspend` step |
| `lifecycle { ignore_changes, prevent_destroy }`, `DiffSuppressFunc` | the `drift` policy's `ignore`, `deletion: orphan` and `observe`; `#Diff` comparing JSON strings and sets by meaning |
| Terraform runs once per apply | continuous reconcile: drift found by `#read`, corrected by `#apply`, held when another writer fights it |
| provider credentials (`ProviderConfig`) | a Config per auth scheme, resolved by `vela/http`: bearer, basic, OAuth2, SigV4, GCP |
| providers written in Go | a Package and components generated from OpenAPI |

The gap is managed cloud resources: Crossplane's providers are its moat. Compositions compose the clouds' own
operators (ACK, ASO, KCC) and Crossplane managed resources rather than replacing them, and those operators keep
owning the long creates.

## Phases

The controller slice (see [Prototype](#prototype)) covers part of phases 1 to 3: the engine in the deploy path,
`#Record`, `#read`, `#delete`, `#Component` with nested records, health, `#Wait`, observation cadence, placements
and the generator. The rest of each phase is listed there as not built.

1. **Engine.** `#apply` evaluated in the deploy step, `#RenderComponent`, `#Dispatch`, outputs, GC by the
   tracker, the shared package registry, `vela def test` for compositions (prototyped).
2. **Outside the cluster.** `#Record` as an external tracker entry, `context.records`, `#read`, `#delete`, the
   verbs, `#WriteSecret`, saved results per generation, drift correction with its hold, credentials resolved
   by `vela/http` for every scheme.
3. **Layers and generation.** `#Component` with nested records and reverse-order removal, health and `#Wait`;
   observations with their cadence; the `composition` source surface; `vela def gen-openapi` from the prototype
   (Package per tag, components over `#Resource`, status rules, sources), async polling, conditional reads,
   ConfigTemplate generation, tests from examples. Then the declarative `components:` form.
4. **Change control.** Compositions in `vela dry-run`, gated by the workflow as any component is, the `drift` policy's observe and orphan modes (prototyped),
   plans across every placement, `moved` mappings for renamed inner components, bulk adopt.
5. **Operating.** The CLI and VelaUX showing parts as components (prototyped, see
   [Operating a composition](#operating-a-composition)); links out from a record to the API's own page.

## Open questions

- Saved results: keyed by call path per generation, or by an explicit `#id` on the call?
- Patch traits on a composition, and which of its objects they reach. One answer is `#Output`/`#Outputs`, naming
  the inner parts' objects that stand as the composition's `output` and `outputs`, so patch traits and object-based
  health work as they do for any component; KEP-2.35 attaches traits by schema, which may answer it too. That
  clashes with this KEP's `outputs`, the values a composition passes on (`#Component.outputs`, `#read.outputs`), so
  the names are settled first (for example, `exports` for the values).
- Patch traits are refused at render, not at admission: the Application webhook does not know which components are
  compositions. Should it?
- Health for a composition's traits is not computed. From the trait's own status rules, as for any component?
- A parent unsettled only because an inner part is held re-runs its own `#apply` at the recheck; only the part
  waits. Should the parent wait with it?
- A hold can end later than its wait, never sooner: the deploy step re-runs at the workflow's own step backoff.
  Should the controller's requeue for a hold reach the workflow, or is the later end acceptable?
- Which identity runs `#delete` once the Application is being deleted and its operator identity may be going too.
- A type whose API has no update (`hasUpdate: false`) cannot correct drift: each correction changes nothing, so it
  reaches `maxCorrections` and is held. Should such a definition default to the `report` mode instead?
- A keyless cloud Config is refused today. If one may later use the controller's own cloud identity (IRSA, EKS pod
  identity, GKE workload identity), who may, given every such call acts as the controller's role?
- A part declared behind `if x.healthy` with no `#Wait` holding its composition open is never declared: the
  composition settles once `x` is healthy and does not run again. Should the engine or the generated tests catch it?
- A record made again keeps the old record's `at` (the new database's record reads at `db-1`'s URL), because the
  create replaces records by kind and `at` comes from the read before it. Only `#Claim` reads `at`, so nothing
  misbehaves yet. Should a create after a 404 take `at` from the new object, given placements sharing an object
  found by name match on it?

## Alternatives

- **A CRD per composition** (Crossplane XRDs, KRO). Breaks "definitions are data, one Application CRD", brings
  the CRD-count problem Crossplane split its providers to escape, and needs a second control plane.
- **Lifecycle hooks on ordinary components** (`OnCreate`/`OnDelete` attached to a CUE definition). Subsumed:
  `#apply` and `#delete` are the hooks, with the component's whole lifecycle in one place.
- **A Terraform provider bridge.** Speak the provider plugin protocol from a runner, generate definitions from
  each provider's schema, and get every Terraform provider on day one. Parked: a long create holds one call for
  minutes and returns the identity only at the end, so a restart strands a cloud resource no one recorded;
  applying exactly an approved plan needs a saved plan; provider configuration from another resource's output
  needs a provider pool keyed by values that do not exist yet; HCL modules do not convert. The clouds' operators
  already own those problems.
- **Separate create, update and delete functions,** as Terraform providers have. Create is apply with no record;
  separate functions drift apart.

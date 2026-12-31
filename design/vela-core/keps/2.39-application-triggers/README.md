# KEP-2.39: Triggers in Applications

**Status:** Prototype built across four repos, on the forks, no PRs merged; direction agreed, details still open (see [Open questions](#open-questions))
**Parent:** [vNext Roadmap](../README.md)
**Related:** KEP-2.15 (operations), KEP-2.16 (`SourceDefinition`), KEP-2.29 and KEP-2.37 (access), KEP-2.7 (`WorkflowRun`)

kube-trigger watches for something, filters it with CUE and acts. It works, and as a product of its own it is a
hard sell: a separate controller, a separate CRD, its own definition kind, its own install, for a job most
people want next to the Application it concerns. This KEP puts triggers in the Application, as
`spec.triggers`, acting on the Application's own workflow, and later through an Operation (KEP-2.15). kube-trigger
goes the way workflow did: an engine KubeVela imports, with the standalone controller and binary on top for anyone
who wants triggers without KubeVela.

## Reading this KEP

This file is the proposal and the map. The detail needed to rebuild the prototype is in four companions:

| File | Covers |
|---|---|
| [engine.md](engine.md) | kube-trigger: the engine's Go API, shared watches and polls, matching, the trimmed cache, debounce, cooldown, concurrency, compiled filters, `TriggerService` on the engine, `ActionDefinition`/`TriggerDefinition` CRDs and the legacy copy, the `kubetrigger` binary, the benchmark, and the engine extras built locally |
| [kubevela.md](kubevela.md) | vela-core: `spec.triggers`/`status.triggers` types, the gate, the kinds ConfigTemplate, registry grants, Events and messages, the reconcile, property resolution and cycle refusal, an action's and a template's run, the status writer, `$(triggers...)` on every surface, admission in order, files and build order, the live scenario |
| [definitions.md](definitions.md) | the 19 installed sources and 13 installed actions, their CUE, the CueX packages they call (`vela/application`, `vela/notify`, `vela/registry` listings, `vela/semver`, `vela/prometheus`, `vela/cluster`, the two `vela/kube`s), `test.#Trigger` with a worked test, and the e2e over the installed definitions ([examples/definitions-e2e.sh](examples/definitions-e2e.sh)); every shipped definition verbatim in [examples/definitions/](examples/definitions/) |
| [clients.md](clients.md) | the vela CLI (`vela status --triggers`, `vela trigger ...`, `vela app pause|resume`, roles on every write) and VelaUX (Triggers tab, dialog, status page, overview card, graph), with screenshots in [images/](images/) and the live CLI check |

Each companion carries its own rules, settings, files, tests, decisions and open items, with snippets pinned to the
commit they were read from. Where this file summarises, the companion is the authority.

## Status

| Part | Repo and branch | Head | State |
|---|---|---|---|
| Engine, `TriggerService` on it, `kubetrigger --engine`, `ActionDefinition`, legacy copy | kube-trigger `feat/engine` | 77b8ac8 | built, on the fork, PR kubevela/kube-trigger#96 open |
| `TriggerDefinition`, `Shaper`, `context.old`, watch `changes`, compiled filters, refused watches as Waiting | kube-trigger `feat/trigger-definitions`, stacked on #96 | e1578c5 | built, on the fork, no PR |
| Engine extras: webhooks, `for`, trigger results, dry runs, cron catch-up, `http-request`, `kube-trigger test`, metrics | kube-trigger `feat/engine-extras`, on `feat/engine` 2a206f1 | a82c98c | built locally, unpushed, not agreed; needs a rebase onto #96 |
| `vela/semver` | kubevela/pkg `feat/semver` | 44e91e2 | built, on the fork, no PR |
| `spec.triggers`, controller, admission, kinds, registry grants, `$(triggers...)`, 19 sources, 13 actions, `test.#Trigger`, read CLI | kubevela `feat/application-triggers`, off master 65a913f2b | 9aeec8d37 | built, on the fork, no PR |
| CLI writes: `vela trigger create|edit|delete|show|history|types|actions`, roles on every write | kubevela `feat/trigger-cli` (with pkg `feat/trigger-cli-pkg` 58f327d) | 63c378bb9 | built locally, unpushed, so not in `feature/next` |
| VelaUX: Triggers tab, dialog, suspend, status page, overview, graph, Webhooks rename | velaux `feat/app-triggers`, off main | 588adb26 | built, on the fork, no PR; pins an older kubevela (4e8046881), so it needs the changes in [clients.md](clients.md#velaux-lags-the-api) |
| Actions as Operations | kubevela | | proposed, after #7610 (KEP-2.15) |
| Watches on spokes | kubevela | | proposed, deferred to 1.13 with agent dispatch |
| workflow's `EventListener` onto the engine | workflow | | proposed |

## Background

### kube-trigger today

| Part | What it is |
|---|---|
| `TriggerService` | a list of `{source, filter, action}`, plus worker settings |
| Sources | `resource-watcher` (`apiVersion`, `kind`, `namespace`, `events`, `matchingLabels`, `clusters`), `cronjob` (`schedule`, `timeZone`), `webhook-trigger` |
| Filter | a CUE expression over the event |
| Actions | CUE templates run through cuex, loaded as `trigger-action` definitions from a generic `Definition` CRD (`definitions.core.oam.dev`, typed in kubevela/pkg, used by kube-trigger alone): `bump-application-revision`, `patch-resource`, `record-event`, `create-event-listener`, `task` |
| Install | the `kube-trigger` addon |

What each `TriggerService` costs on upstream main (f449e60):

| Per `TriggerService` | Cost |
|---|---|
| a worker `Deployment` | one pod, 10m / 64Mi requested, 500m / 128Mi limit |
| a `ServiceAccount` | added to the one shared `kube-trigger` ClusterRoleBinding, so every worker has the same cluster-wide rights |
| a config `ConfigMap` | the spec as JSON, read once at start; any spec change restarts the pod |
| its informers | one per (apiVersion, kind, namespace, labels, clusters), full objects, in that pod only |
| each event past the filter | a GET of the action's `Definition` |

It is already half inside the ecosystem. `workflow` imports its `api/v1alpha1` and re-runs a `WorkflowRun`
when its `EventListener` changes (`EnableWatchEventListener`), and `bump-application-revision` exists only to
poke Applications.

### What people do instead

| Want | Today |
|---|---|
| redeploy when a Secret or ConfigMap the app reads changes | a separate `TriggerService` with `bump-application-revision`, or a reloader addon |
| follow a new chart or image release | Flux or Argo image automation writing to Git, or a person |
| a nightly job against a component | a hand-written CronJob, outside the Application |
| roll back when a release goes unhealthy | a person watching |

Each sits outside the Application it is about, so it is not in its spec, its status, its permissions or its
history.

## Goals

- Triggers declared in the Application, shown in its status, in the CLI and in VelaUX beside it.
- Acting on the Application's own workflow, the way `vela workflow` does, and later through an Operation, so
  permissions, identity, audit and records are KEP-2.15's.
- Watches and polls that scale to thousands of Applications on one hub.
- kube-trigger's engine shared by KubeVela, workflow and the standalone controller, so there is one
  implementation of sources and filters.

## Non-goals

- Generic actions built into an Application. `patch-resource` and friends stay in the standalone controller; a
  platform team writes an `ActionDefinition` for anything else.
- Webhook sources in core (see [Sources](#sources)).
- Event routing or a bus.

## Proposal

```mermaid
flowchart LR
  A[Application spec.triggers] -->|reconcile: Build and Sync| E[kube-trigger engine in vela-core]
  E -->|one informer per kind| K[(hub API server)]
  E -->|one poll per key| T[TriggerDefinition template]
  E -->|filter passed| X[ActionDefinition template]
  X -->|vela/application, vela/kube as the Application| A
  E -->|OnChange, at most once a second| S[status.triggers]
  S -->|scope on the reconcile| R["$(triggers.x.y) in components, sources, policies, steps"]
```

### In the Application

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata:
  name: shop
  namespace: payments-api
  annotations: {app.oam.dev/publishVersion: "1", app.oam.dev/cel-expressions: "true"}
spec:
  sources:
    - {name: release, type: configmap-local, properties: {name: shop-release}}
  components:
    - name: api
      type: webservice
      properties: {image: 'ghcr.io/acme/api:$(triggers["new-image"].tag)'}
  triggers:
    - name: restart-on-secret
      source: {type: secret, properties: {name: db-creds}}
      action: {type: restart-workflow}
    - name: new-image
      source:
        type: oci
        properties: {registry: images, repository: '$(source.release.data.repository)', version: "^1"}
      action: {type: restart-workflow}
    - name: undo-bad-release
      source: {type: app-event, properties: {events: [workflow-failed, unhealthy]}}
      action: {type: rollback}
```

| Field | Means |
|---|---|
| `name` | unique in the Application; what status, the CLI and `$(triggers.<name>)` call it |
| `source` | what to watch or poll: a type and its properties; the properties may read `$(source...)` and `$(context...)` |
| `filter` | optional, over the event (`context.event`, `context.data`, and for an update `context.changed` and `context.old`): CUE, or CEL written `$( )`; the trigger fires when it is true |
| `action` | what to do: an `ActionDefinition`'s name and its properties ([below](#actions)) |
| `debounce` | fire once for a burst of changes to one object; vela-core defaults it to 10s for a watched source (the engine itself has no default) |
| `concurrency` | `Forbid` drops an event while the last action runs, `Allow` runs them side by side; unset runs them one after another |
| `cooldown` | drop an event that comes less than this long after the trigger last fired |
| `suspend` | stop firing without removing the trigger |

The Go types, defaults and validation are in [kubevela.md](kubevela.md#api).

### Actions

Every `action.type` names an `ActionDefinition` in `vela-system`, and `action.properties` are its
parameters. KubeVela's chart installs thirteen:

| `action.type` | Does | Takes |
|---|---|---|
| `restart-workflow` | runs the workflow again on the current revision, by `status.workflowRestartScheduledAt`, so metadata and GitOps see no drift | |
| `update-revision` | sets `app.oam.dev/publishVersion`, making a new revision; nothing is written when it equals the current one | `version`, which may read the event (`$(context.data.data.release)`); unset, an integer goes up by one |
| `suspend`, `resume` | the running workflow, or one step | `step` |
| `terminate` | stops a running workflow until the next revision | |
| `restart-step` | runs one step again, and the steps after it | `step`, required |
| `rollback` | goes back to the last revision that succeeded | runs one at a time (`Forbid`) with a 10m cooldown by default |
| `pause-reconciliation`, `resume-reconciliation` | sets or clears the label `controller.core.oam.dev/pause`, as `vela app pause` and VelaUX's Pause do | |
| `restart-component` | rolls one component's Deployments, StatefulSets and DaemonSets in every cluster, by stamping `kubectl.kubernetes.io/restartedAt` | `component` |
| `notify-slack` | posts to the Slack incoming webhook a Config in the Application's namespace holds | `config`, `text`, `blocks` |
| `notify-webhook` | posts a body to the URL and headers a Config holds | `config`, `body` |
| `run-workflowrun` | applies a `WorkflowRun` of a named `Workflow` (needs the vela-workflow addon) | `workflow`, `context` |

`update-revision` and `rollback` need `app.oam.dev/publishVersion` set, and admission says so. A named `step` must
exist in the workflow and a named `component` in the Application. Each definition's `parameter` is closed, so a
property a type does not take is refused.

Ten of the thirteen are one call of the `vela/application` CueX package, which acts on the Application whose trigger
fired and takes no Application to act on. It acts as the controller, as `vela workflow` does, since a rollback writes
revisions and trackers the Application's identity may not reach; `restart-component` patches its workloads as the
Application. The other three call `vela/notify` and `vela/kube`. A platform team can change any of them, or write
its own, like any other action.

**An `ActionDefinition`'s CUE** runs as the Application's identity, not the controller's, and is held to the
Application's own namespace on the hub, whatever that identity could otherwise do, so it is bounded even with
authentication off. It gets its own `vela/kube` (`#Apply` is server-side apply), `vela/application`, `vela/notify`,
guarded `vela/http`, and the `Package`s in `vela-system`, loaded as the workflow compiler loads them. A `Package`'s
provider is called by vela-core, so the namespace bound holds for `vela/kube` only; which Packages exist is the
platform team's choice. The definition is read at each firing, so a changed template applies from the next event.

A paused Application's triggers keep firing, so a pair of schedules can freeze changes for a weekend and let them
through on Monday. The status writer does not check the pause label, so `status.triggers` keeps being written; a firing
also shows as a `TriggerFired` Event. An edit to `spec.triggers` waits for the resume, since a paused reconcile never
reaches the trigger sync (and see [open question 3](#open-questions)).

**Once actions are Operations** (after #7610, KEP-2.15), a trigger creates an `Operation` with `spec.trigger` naming
it, and everything below comes from KEP-2.15. The installed actions stay as shorthand for the matching templates.

| Concern | Comes from |
|---|---|
| what may run | the template, and its `impact` |
| the identity it runs as | the template's `runAs`; by default its home (KEP-2.15 Design 05, Change 4) |
| the record | the `Operation`: when, why (the event), what happened |
| concurrency with people | KEP-2.15's lease per component and cluster |

KEP-2.15 defers operations with no human invoker, because "the controller did it" is an escalation. Under KEP-2.37 the
invoker is the Application's project: the `Operation` is admitted as the project's `vela-project` ServiceAccount, so
the project must hold `invoke` on the template and `operate` on the target. Without KEP-2.37 the trigger is admitted as
the Application's writer, as recorded by the writer stamp, which is weaker and is documented as such.

**Admission checks a trigger when the Application is written,** not only when it fires: a kind it may not watch, an
event that does not exist, a step or component the Application lacks, properties its definition does not take, a poll
more often than once a minute, a read of `triggers` from trigger properties, a loop through sources. So a trigger does
not sit there waiting to fail at two in the morning. The checks in order, with each message, are in
[kubevela.md](kubevela.md#admission-in-order).

### Sources

`source.type` is one of two built into the engine, or the name of a `TriggerDefinition` in `vela-system`, whose
`parameter` the properties are. The built-in names win, so a `TriggerDefinition` named `cronjob` or `resource-watcher`
is never read.

| Source | Kind | Fires when |
|---|---|---|
| `cronjob` | built in | a cron schedule (`schedule`, `timeZone`) |
| `resource-watcher` | built in | an object of an allowed kind in the Application's namespace (`apiVersion`, `kind`, `name`, `matchingLabels`, `events`) |
| `helm-repository`, `oci`, `git`, `crate`, `addon` | poll | the highest version in a semver range changes in a registry KubeVela knows; `oci` may follow one tag's digest, `git` a branch or a path on it |
| `http` | poll | a URL's body, or one JSON field of it, changes (guarded `vela/http`) |
| `metric` | poll | a Prometheus instant query crosses a threshold (`state` moves between `ok`, `firing`, `none`) |
| `cluster-health` | poll | a cluster stays unhealthy for `for` (2m), or recovers |
| `config`, `secret`, `configmap` | watch | a Config's spec, or a Secret's or ConfigMap's data, changes; recorded as a digest, never a value |
| `app-event` | watch | an Application (this one, or another in the namespace) is `deployed`, `unhealthy`, `healthy`, `workflow-failed`, `workflow-suspended`, `workflow-terminated` or `deleted` |
| `component-event` | watch | a component's copy in a cluster turns `unhealthy` or `healthy` |
| `job`, `certificate`, `workflowrun-event`, `pod-restarts` | watch | a Job completes or fails; a cert-manager Certificate is reissued; a WorkflowRun reaches a phase; a container reaches a restart count |
| `cluster-event` | watch, vela-system | a cluster joins, leaves or is relabelled |
| `definition-update` | watch, vela-system | a named definition gets a new revision |
| `webhook` | | **not in core**: it needs an endpoint reachable from outside the cluster; it stays in the standalone controller (the extras' authenticated webhooks may change that, see [engine.md](engine.md#engine-extras-built-locally-not-agreed)) |

Every parameter, default and output field is in [definitions.md](definitions.md#the-installed-sources).

**A `TriggerDefinition` is a source's template.** Its CUE declares exactly one of three primitives the engine runs,
from the parameters alone, and an optional `schema`:

| Declares | The engine | The template, per event |
|---|---|---|
| `watch: {apiVersion, kind, namespace?, name?, matchingLabels?, events?, changes?}` | a resource watch, shared as a `resource-watcher`'s is, held to the same kinds allowlist; the Application's namespace, or `vela-system`, whose objects the filter and action never see (only the `output`) | runs with the event in `context`, an update's `old` object and `changed` patch included, and the Application's `appName` and `namespace`; `changes` lists the paths an update must change to be evaluated at all; `fire` (default true) decides whether it reaches the filter, and `output` is recorded either way |
| `poll: {interval?}` | calls the template every interval (default 5m, at least 1m) | its `output` is the result: a change fires, and the first records without firing |
| `schedule: {schedule, timeZone?}` | a cron entry | as for `watch`; the primitive is built, none is installed |

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: TriggerDefinition
metadata: {name: helm-repository, namespace: vela-system}
spec:
  templates:
    main.cue: |
      import ("vela/registry", "vela/semver")
      parameter: close({registry: string, chart: string, version?: string, interval?: string})
      poll: {if parameter.interval != _|_ {interval: parameter.interval}}
      schema: {registry: string, chart: string, version: string}
      _versions: registry.#ChartVersions & {$params: {registry: parameter.registry, chart: parameter.chart}}
      _pick: semver.#Highest & {$params: {versions: _versions.$returns.versions, if parameter.version != _|_ {range: parameter.version}}}
      output: {registry: parameter.registry, chart: parameter.chart, version: _pick.$returns.version}
```

The template is read at each run, so a changed one applies from the next poll or event. It runs as the controller,
held to the Application's namespace, with the packages a source needs and no more:

| Package | What a source gets |
|---|---|
| `vela/kube` | `#Get` and `#List` only, in the Application's namespace |
| `vela/registry` | `#ReadFile` and the listings `#ChartVersions`, `#Tags`, `#Digest`, `#Refs`, `#PathCommit`, `#CrateVersions`, `#AddonVersions`, over a registry the namespace is granted, with its stored credentials |
| `vela/semver` | `#Highest`, `#Satisfies` (kubevela/pkg); with no range, releases only |
| `vela/prometheus` | `#Query`, an instant query against a Prometheus whose URL is a Config in `vela-system`, so the platform team says which endpoints exist |
| `vela/cluster` | the cluster metrics manager's health record |
| `vela/velaconfig` | `#Read`, Configs the namespace may consume |
| `vela/http` | guarded (no loopback or cluster-internal addresses), `GET`, `HEAD` and `POST` only |
| `vela/base64`, `vela/cue`, `vela/util` | as everywhere |

At admission the template is compiled with no provider called: the declaration, the closed `parameter` and the
interval are checked, and nothing reaches a registry. The `Package`s in `vela-system` are loaded too, as for an action.

Under authentication a template reads Configs as the Application's user, so a Config outside its namespace (the
`metric` source's Prometheus) needs that user granted `get` on it. A shared poll is keyed by type, namespace,
properties (the registry among them) and that user, since what a template may read depends on all four.

A watch vela-core is refused, such as a kind allowed in the kinds ConfigTemplate that its RBAC does not cover, is
the trigger's `message`, and the trigger is Waiting, until a list or watch succeeds.

**Registry sources** name a registry KubeVela already knows, from the addon registry list (`vela addon registry add`)
or the crate registry list, and use its stored credentials. So that a private registry's token is not every team's,
**a registry is usable from an Application's namespace only if it grants it:** `vela addon registry add
--namespaces team-a,team-b` (`*` for all). Unset, only `vela-system`. A registry not granted is the trigger's error
from its first poll, and a grant removed bites at the next poll.

**A trigger's properties may read sources and context.** `chart: '$(source.release.data.chart)'` resolves on the hub
each reconcile, once the Application's sources are known, through the same resolver a component uses. The trigger
waits, and its status says why, until they resolve; a running trigger keeps its last properties while a source
fails, so it keeps what it found. When the value changes the trigger points at the new target and starts a new
baseline. A trigger's properties may not read `triggers`, and admission refuses a trigger whose source reads that
trigger back, directly, through a chained source or through another trigger, since neither would resolve.

### What a trigger found

A `TriggerDefinition`'s last `output` is recorded in `status.triggers[].observed`, as the template wrote it (strings,
numbers, lists, objects), and every expression surface may read it as `$(triggers.<name>.<field>)`: components and
traits, source properties, workflow steps, and every kind of policy. Its `schema` says which fields there are, as a
`SourceDefinition`'s does; it is optional, but without one admission can only check that the trigger exists. The
fields of every installed source are in [definitions.md](definitions.md#the-installed-sources); for example `oci`
gives `registry`, `repository`, `tag`, `digest` and, with a range, `version`.

So a new tag can re-render a component and restart its workflow without anyone writing the tag into the spec,
which is what keeps GitOps sane: the spec names the range, the trigger finds the version.

- Before the first poll a component reading it waits, as for a component read; a built-in policy reading it
  fails the parse until the poll lands.
- Every surface of one reconcile reads the same values; a workflow run that spans reconciles can see a newer
  value partway through.
- A component that reads a trigger, directly, through a source, or through a policy, is applied on every run,
  so the new value reaches the cluster even when nothing else about the component changed. An explicit `deploy`
  step health-checks first and would skip a healthy, unchanged component, so its health check sends readers to
  apply (the same gap exists on master for component reads: kubevela#8066).
- Admission refuses a read of a trigger the Application does not have, of a built-in source, which records nothing
  (`resource-watcher`, `cronjob`), and of a field outside its `TriggerDefinition`'s `schema`.

### Which kinds

A `resource-watcher`, and a `TriggerDefinition`'s `watch`, may watch the kinds Configs of the
`vela-core-trigger-kinds` ConfigTemplate allow. The chart installs the template, system-scoped.

| Config in | Means |
|---|---|
| `vela-system` | the union is the kinds for every namespace; with none, `Secret`, `ConfigMap`, `Config` and `Application` |
| an Application's namespace | narrows those for that namespace; it cannot widen them |

```bash
vela config create trigger-kinds --template vela-core-trigger-kinds --namespace vela-system \
  'kinds=[{apiVersion: v1, kind: Secret}, {apiVersion: v1, kind: ConfigMap}, {apiVersion: batch/v1, kind: Job}]'
```

A Config whose properties do not parse lists nothing, so it narrows. Admission and the controller read the same
Configs, and a refusal names the template. A changed Config applies at each Application's next reconcile. A kind
added here also needs vela-core given `list` and `watch` on it: the chart adds no RBAC for Jobs, Pods,
Certificates or WorkflowRuns, so the sources over them need that grant first.

### Watches that scale

kube-trigger started informers per `TriggerService`, and a worker Deployment for each. Per Application, that does
not survive a hub with thousands of them.

- **One informer per kind and cluster**, shared by every trigger on that kind, with subscriptions indexed by
  namespace and then matched on name, labels and event type. The cache drops `managedFields` and the last-applied
  annotation, and holds a Secret's values as hashes, which a filter can still compare.
- **One poll per key**, shared by every trigger in a namespace polling one `TriggerDefinition` with the same
  properties as the same user.
- **Debounce and cooldown** per trigger, so a rollout's burst of updates fires once.
- On a kind's first use the informer starts; on its last trigger going, it stops.
- **A CUE filter is compiled once** and each event filled into it, rebuilt every 1000 events since a CUE context
  keeps every field name it sees (kube-trigger); **a template is built once per trigger** and rebuilt when its
  definition changes (vela-core).
- **A watch names the changes it decides on** (`changes: ["status.status"]`), so an update touching none of them is
  dropped before the template runs. Every installed watch does.

Cost per event of the installed watch templates, on one core of an M-series Mac:

| Event | Cost |
|---|---|
| an Application status write `app-event` does not decide on | 0.04 ms |
| `app-event` deciding (fires or not) | about 0.4 ms |
| `secret` | about 0.2 ms |
| `component-event`, 50 components turned | about 4 ms, 3 MB allocated |

At 4 dispatch workers that is a few thousand evaluated events a second; the controller still has to be profiled under
load.

The prototype's benchmark on k3d: 50 `TriggerService`s watching Secrets went from 50 worker pods, 725 MiB and 55 Secret
watch streams (5 of them k3s's own) to no workers, 17 MiB and 6 streams. Manifests and method are in
[engine.md](engine.md#benchmark-a-worker-per-triggerservice-against-the-engine).

### Triggers and revisions

`spec.triggers` is part of the Application's spec, so it is part of its revision: adding, editing, removing or
suspending a trigger cuts a new ApplicationRevision. With `app.oam.dev/publishVersion` set that is all; without it,
the new revision restarts the workflow and reapplies every component, as any spec change does. A `rollback` sets the
spec from the earlier revision, so that revision's triggers come back with it. Both follow from the hash as built, not
from a decision, and are [open question 1](#open-questions). Details in
[kubevela.md](kubevela.md#triggers-and-revisions).

### Status

```yaml
status:
  triggers:
    - name: restart-on-secret
      lastFired: "2026-12-16T02:00:00Z"
      lastResult: Succeeded
      history:
        - {time: "2026-12-16T02:00:00Z", result: Succeeded}
    - name: new-image
      observed: {registry: images, repository: api, tag: 1.1.0, version: 1.1.0, digest: "sha256:..."}
    - name: undo-bad-release
      message: "rollback returns to an earlier publishVersion: set app.oam.dev/publishVersion first"
```

`message` carries a refusal, the last action's error, or what a trigger waits on; `nextFire` shows a schedule's
next run; `suspended` marks a suspended trigger; `history` keeps the last five firings. The engine's changes are
written by a status writer of their own, at most once a second per Application, so firing does not wait for a
reconcile; the controller's update predicate ignores those writes. History and cooldown survive a restart: the
engine starts each trigger from what status recorded, and a poll compares its first result with the recorded one,
so a version published while nothing ran fires. Every field is in [kubevela.md](kubevela.md#statustriggers).

### The CLI and VelaUX

| Command | Does | State |
|---|---|---|
| `vela status APP` | lists the triggers after the sources (when, does, state, last fired, next), and says when reconciliation is paused | on the fork |
| `vela status APP --triggers [-o json]` | each trigger with its last five firings and what its source last found | on the fork |
| `vela trigger ls [APP] [-A]` | every trigger across Applications | on the fork |
| `vela trigger suspend|resume APP TRIGGER` | sets `spec.triggers[].suspend` | on the fork |
| `vela app pause|resume APP` | sets or clears `controller.core.oam.dev/pause` | on the fork |
| `vela trigger create|edit|delete APP ...` | writes a trigger, with forms drawn from the definition's parameter schema, checked by a server-side dry run | local |
| `vela trigger show|history|types|actions` | one trigger, its firings (`--watch`), the installed sources and actions | local |

Every write takes `--as-role`, `--reason` and `--for`, asks for a role the person may assume when their own rights
say no, and in a script exits 3 with the command that would work; an admission refusal, which no role fixes, exits 1.
Every trigger write, suspend and resume included, refuses an Application VelaUX manages; `vela app pause|resume` do
not, since VelaUX keeps the pause label through a deploy. VelaUX shows the same fields on the Application page: a Triggers tab with an add and
edit dialog and suspend, the status page's history, an overview card and the graph. Screens, routes, permissions and
the exit codes are in [clients.md](clients.md).

![Triggers tab](images/01-triggers-list.png)

### Spokes

Triggers watch and poll the hub only for now, and admission refuses `clusters`. Watching a spoke is deferred to
1.13 with the agent-dispatch work, on these rules:

| Rule | |
|---|---|
| which clusters | only those the Application deploys to (its topology) |
| which namespace | the one it deploys to there |
| which kinds | the kinds Configs, per cluster |
| how | through cluster-gateway, as the project (KEP-2.37), so nothing runs on the spoke and an Application cannot watch what its project cannot read |

### Turning it on

The `EnableApplicationTriggers` feature gate, off by default, from the chart as
`featureGates.enableApplicationTriggers`. With it off, `spec.triggers` is admitted with a warning that nothing
runs it. Expressions in a trigger's source properties and `$(triggers...)` also need `EnableCelExpressions` and the
Application's `app.oam.dev/cel-expressions` annotation, as every expression vela-core resolves does. A CEL filter and
`$( )` in action properties are kube-trigger's own (`pkg/expression`, one root, `context`, read per event), and need
neither. `helm upgrade` adds no CRD, so an
upgrade applies `charts/vela-core/crds/` (the Application, ApplicationRevision, ActionDefinition and TriggerDefinition
CRDs change).

### Testing a trigger

`vela def test` runs a trigger over one event, offline, with `test.#Trigger`: the Application (its file or inline),
the trigger's name, and the event: a resource's create, update or delete, a poll's previous and current result, or
the schedule. The trigger is admitted as the webhook admits it, then run through the engine's own `Evaluate`, the
matching and filter context a real firing gets, so a test cannot pass where the controller would not fire.

```cue
"rotating the password restarts": test.#Trigger & {
	application: "shop.yaml"
	trigger:     "on-rotate"
	event: update: {old: _creds, new: _creds & {data: password: "bmV3"}}
	expect: {
		fires: true
		context: changed: data: password: =~"^sha256:"   // the filter sees a hash, never the value
		action: type: "restart-workflow"
	}
}
```

`expect` takes `fires`, `skipped` (why the event never reached the filter), `context`, `reads` (what
`triggers.<name>` gives after a poll), `action` (type, properties, and for `update-revision` the `publishVersion` it
would set), or `error` (admission's refusal). Nothing is written. Debounce, cooldown, concurrency, shared watches and
registry grants depend on time or the cluster, and are e2e's. For a `TriggerDefinition` source the test declares the
source from the event (a poll, a watch on the object's kind, or a schedule) but does not run the definition's own
`fire` and `output`: those are tested in Go for now, and a `test.#TriggerDefinition` case is proposed. A worked test
file is in [definitions.md](definitions.md#a-worked-test).

### Repositories

The shape workflow has: an engine imported by KubeVela, and standalone variants over it.

| | Before | After |
|---|---|---|
| `kubevela/kube-trigger` | a controller with its own CRDs, definitions and actions | **the engine** (`pkg/engine`: shared watches and polls, filters, debounce, cooldown, owner events, the work queue) as a library; the `TriggerService` manager on it, without a worker each unless `spec.worker` asks for one; the `kubetrigger` binary on it (`--engine=false` keeps the old loop for a release) |
| the generic `Definition` CRD | `definitions.core.oam.dev`, short name `def`, for actions and workers | `ActionDefinition` for actions, the worker built in, and `TriggerDefinition` for sources ([below](#definitions)) |
| `kubevela/pkg` | | `vela/semver` |
| `kubevela` | none | `spec.triggers`, the installed actions and sources, `triggers` reads, on the engine |
| `velaux` | webhooks in its own database, labelled Triggers | `spec.triggers` on the Application page; its webhooks relabelled Webhooks |
| `workflow` | imports `api/v1alpha1` for `EventListener` | imports the engine; a `WorkflowRun` trigger fires on the same sources (proposed) |

### Definitions

**The generic `Definition` splits in two, by what it is the template of.** Today it is a kind called `Definition`,
short name `def`, in `core.oam.dev`, beside `ComponentDefinition` and the rest, with a `type` of action, worker or
source. In a KubeVela hub that name says nothing and clashes with everything:

| Clash | With |
|---|---|
| `kubectl get definitions` | KEP-2.38's `definitions.vela.oam.dev`, the view of what a project may use; kubectl picks one by group order |
| `kubectl get def` | the short name every KubeVela user reads as "a definition", any kind |
| `vela def` | KubeVela's own definition commands, which never see it |
| the API itself | `core.oam.dev/v1alpha1 Definition` reads as the base of the X-Definitions, and is not |

| Kind | The template of | Named by |
|---|---|---|
| `ActionDefinition` | what a trigger does | `action.type` |
| `TriggerDefinition` | what fires a trigger, and what it found ([above](#sources)) | `source.type` |

Both are `spec.templates` and `spec.attributes`, with no `type`, since the kind says it, and drop the `trigger-action-`
prefix the loader looked for first. The worker template, the one `type: worker` held, is built into kube-trigger: it
was never a choice a user made. No short names are registered. Both stay in `core.oam.dev`, where `Definition` was.
Application triggers read both in vela-system only; the standalone controller reads `ActionDefinition` and runs only
the built-in sources for now. Core's chart installs both CRDs, copied from the kube-trigger module by `make sync-crds`.

**Migration.** kube-trigger reads `ActionDefinition` only. For one release the `Definition` CRD stays installed and
kube-trigger copies each `trigger-action` `Definition` in `vela-system` to its `ActionDefinition` (renamed without the
prefix, marked `trigger.oam.dev/migrated-from`): the manager watches them, `kubetrigger` copies at startup, and a copy
refused for want of rights is logged, not fatal. A `trigger-worker` `Definition` is skipped. A copy follows its
`Definition`; an `ActionDefinition` without the mark is never overwritten; the old objects stay for a downgrade. The
release after drops the copying and the CRD. The types and their loaders move from kubevela/pkg into kube-trigger
(`api/core/v1alpha1`, `pkg/definition`), since kube-trigger is their only user. catalog's `addons/kube-trigger` still
ships the old CRD and needs its own change.

## Interfaces

| With | Through | Rule at the seam |
|---|---|---|
| kube-trigger engine | `engine.New`, `Sync(owner, triggers)`, `Remove`, `Status`, `Check`, `Evaluate`, `Options.OnChange`, `Trigger.Recorded`, `Shaper` | the engine knows nothing of Applications; vela-core is the only writer of `status.triggers`, sets the 10s debounce, and compiles a `TriggerDefinition` into a `Source` and its template into the `Shaper` |
| KEP-2.16 sources | `ResolveSourceExpressions` on the `trigger` surface; the `triggers` root on source properties | trigger properties may read sources; sources may read triggers; no loop |
| KEP-2.15 operations | none yet | actions become Operations once #7610 merges; the installed actions stay as shorthand |
| KEP-2.29 and KEP-2.37 access | the Application's identity; `ValidateDefinitionPermissions` | an action runs as the Application in its namespace; the writer needs `get` on an ActionDefinition it names; `use` on the two kinds once definition access covers them |
| Permissions' role assumption (the CLI plan) | `references/cli/acting.go` | a CLI write asks for a role only after an access review says no; the hub decides |
| `vela workflow` | `operation.TriggerOperator` | a trigger's workflow actions are the operations a person runs |
| addon and crate registries | `component.Registry.Namespaces` | a registry is usable from a namespace only if granted |
| cluster metrics manager | `vela/cluster` | `cluster-health` reads its in-memory record, which restarts with vela-core |
| VelaUX | `spec.triggers` through its own database and deploy | VelaUX's writes reach the cluster at its next deploy (open question 7) |
| The Cluster KEP (`ClusterPlane` and `SharedInfrastructure` triggers) | a second `engine.New` in `pkg/controller/clusterblueprint/triggers.go`, `engine.ParseSource`, `engine.Check` | a plane's trigger starts an `Operation` from an `OperationTemplate`, as a named ServiceAccount, on each cluster sent the plane; an Application's trigger cannot start one until actions become Operations. That KEP owns plane triggers and `vela plane trigger` |
| KEP-2.9 Application Templates | `apptrigger.KindsIn`, `LoadAction`, `LoadTrigger`, `IsBuiltinSource` | a template's Applications are checked against the same kinds and definitions when it is published and installed |
| KEP-2.37 verbs | none | triggers have no verb of their own; writing `spec.triggers` is writing the Application |

## Building it

| Repo | Base | Branch and head | Pinned by |
|---|---|---|---|
| kube-trigger | upstream main f449e60 (Go 1.27.1, client-go 0.37.1, controller-runtime 0.25.2) | `feat/engine` 77b8ac8 (#96), then `feat/trigger-definitions` e1578c5 | |
| kubevela/pkg | upstream main | `feat/semver` 44e91e2 | |
| kubevela | upstream master 65a913f2b | `feat/application-triggers` 9aeec8d37 | the two `replace` lines below, in `Chore:` pin commits that are never merged |
| kubevela (CLI writes) | `feat/application-triggers` merged with the CLI kit, params and role assumption | `feat/trigger-cli` 0d071ff7a, local | a `go.work` over it and pkg `feat/trigger-cli-pkg` 58f327d, until those are pushed and pinned |
| velaux | upstream main | `feat/app-triggers` 588adb26 | `Chore:` commits pinning the kubevela and kube-trigger forks |

```
replace github.com/kubevela/kube-trigger => github.com/briankane/kube-trigger v0.0.0-20261224075101-e1578c551de7

replace github.com/kubevela/pkg => github.com/briankane/pkg v0.0.0-20261223213629-44e91e2f3301
```

Both swap for upstream versions once those merge. A workspace spanning kubevela and pkg needs
`replace github.com/docker/docker => github.com/docker/docker v28.3.3+incompatible` added to the `go.work`, since the
modules disagree on it.

Build order: the engine ([engine.md](engine.md#files)), then `vela/semver`, then vela-core in the eight steps of
[kubevela.md](kubevela.md#files), then the installed definitions ([definitions.md](definitions.md#files-and-build-order)),
then the CLI and VelaUX ([clients.md](clients.md#files)). Each step has its tests in its companion.

## Milestones

| # | Milestone | State |
|---|---|---|
| 0 | kube-trigger's engine: shared watches, debounce, owner events, cooldown, shared polls; `TriggerService` manager and `kubetrigger` binary onto it | built, #96 open |
| 1 | `spec.triggers` with `resource-watcher` (hub) and `cronjob`, the workflow actions, admission, status, the kinds ConfigTemplate, the chart gate | built, on the fork |
| 2 | registry sources with namespace grants; `$(triggers...)` on every surface; `$(source)` in trigger properties; `test.#Trigger` in `vela def test` | built, on the fork |
| 3 | actions as Operations | after #7610 |
| 4 | `resource-watcher` on spokes, on the [rules above](#spokes) | 1.13, with agent dispatch and KEP-2.37 |
| 5 | `Definition` split into `ActionDefinition` (copied over for a release) and `TriggerDefinition`; the installed sources as `TriggerDefinition`s; `vela/registry` listings, `vela/semver`, `schema` checks on reads | built, on the forks |
| 6 | workflow's `EventListener` onto the engine | proposed |
| 7 | VelaUX: triggers on the Application page, firing history | built, on the fork, behind the API |
| 8 | the CLI: every VelaUX trigger screen as a command, roles on every write | reads on the fork, writes local |

## Decisions

| Chosen | Rejected, and why |
|---|---|
| One engine embedded in vela-core, a Runnable on the leader | a worker per Application or a separate controller: 50 workers took 50 pods, 725 MiB and 55 watch streams |
| Full-object informers with a trimming transform, Secret values hashed | metadata-only informers: filters read `data` and `status`, and `changed` needs both copies; plain Secret values: 100 namespaces' Secrets in one process |
| `restart-workflow` through `status.workflowRestartScheduledAt` | the restart annotation: GitOps drift |
| Status written by its own once-a-second writer, ignored by the update predicate | a reconcile per firing |
| `$(triggers...)` as an expression root read from status | a `trigger` source type: a new cache-key field, so a new rules version and every shipped definition restamped |
| `triggers` on every surface, policies included | components only: Brian, "If people do stupid things with it, that's on them" |
| Actions as `ActionDefinition`s run as the Application, in its namespace, on the hub | built-in Go actions with an `OperationTemplate` for the rest: a team would write Go for what a template does |
| `vela/application` acts as the controller, `restart-component` as the Application | all as the Application: a rollback writes revisions and trackers it may not reach |
| Sources as `TriggerDefinition`s declaring watch, poll or schedule, with `fire`, `output` and `schema` | Go pollers per source |
| Kinds from a ConfigTemplate, vela-system sets, namespaces narrow | a controller flag: policy knobs are system settings, read by admission and the controller alike |
| Registry grants per namespace, default `vela-system` | any namespace: a private registry's token is not every team's |
| Readers applied on every run | skipping healthy, unchanged components: the render follows what the trigger found |
| `ActionDefinition` and `TriggerDefinition` in `core.oam.dev`, copied from `Definition` for one release | a clean break (built first, then reversed so an addon's old Definitions keep working); a dual read |
| The engine has no default debounce | the caller sets one |
| Direct workflow writes until Operations merge | waiting on #7610: Brian, "we will add operations in a follow up once that merges" |
| Spokes deferred to 1.13 on written rules | building them now without the agent-dispatch work |
| A CLI write checked by a server-side dry run | a client copy of admission's check: one source of truth, admission's words |
| An RBAC refusal exits 3, an admission refusal 1 | one code for both: a script can tell "ask for a role" from "fix the trigger" (fixed in 63c378bb9, which also routes suspend and pause through it) |

### Alternatives

| Option | Why not |
|---|---|
| Keep kube-trigger standalone, document it better | the problem is not documentation: a trigger about an Application belongs in it |
| Triggers as a trait or policy | a trait patches a component's output and a policy shapes a render; a trigger is neither, and it would hide in properties where admission cannot check it |
| A separate `Trigger` CRD beside the Application | it is `TriggerService` again; the point is that the trigger is part of what the Application declares |
| Writing a new version into the spec | breaks GitOps, which owns the spec; the spec names a range and the trigger finds the version |

## Open questions

1. **Should triggers leave the revision?** Today a trigger edit, even `vela trigger suspend`, makes a new revision, and
   on an Application without a publishVersion restarts its workflow; a rollback brings old triggers back. Recommended:
   leave `spec.triggers` out of the revision hash and the spec comparison, so a trigger change only re-syncs the engine,
   and keep the current triggers through a rollback. Not decided, not built.
2. **What happens while no engine runs.** A polled trigger compares its first poll with what status recorded, so
   a version published meanwhile fires. A watch has no such record: an object changed while vela-core restarts or
   hands over leadership (about 15s) never fires. Missed cron runs are the same question: fire once on recovery,
   each missed run, or none? The engine extras' `catchUp` is one answer for schedules.
3. **A paused Application after a restart.** A paused reconcile returns before the trigger sync, so after a vela-core
   restart or leader handover a paused Application's triggers never reach the new engine, and a
   `resume-reconciliation` schedule set before the restart does not fire until someone resumes it by hand. Read from
   the code, not yet reproduced.
4. **A changed kinds Config** applies at each Application's next reconcile. Should the namespace's Applications be
   requeued at once, so a narrowing stops a watch straight away?
5. **Triggers on a spoke when the hub is down.** Hub-side watching means no triggers while the hub is unreachable.
   The agent-dispatch design's spoke agent could run them; out of scope here.
6. **kube-trigger's `TriggerService` users.** Its triggers now take debounce, cooldown, concurrency and suspend, and
   its status keeps history across restarts, as an Application's do. Offer a converter to Applications with triggers?
7. **Should `spec.triggers` replace VelaUX's webhooks,** which live only in VelaUX's database? And should VelaUX's
   trigger writes apply to the deployed Application rather than wait for the next deploy? Both in
   [clients.md](clients.md#open).
8. **VelaUX-managed Applications.** Every CLI trigger write, suspend and resume included, refuses an Application
   VelaUX manages, since VelaUX's next deploy rewrites `spec.triggers` (63c378bb9); `vela app pause|resume` are
   allowed, since VelaUX keeps the pause label through a deploy. A link to the VelaUX page waits on `vela login`.
9. **A user's `TriggerDefinition` named after a built-in source** is silently never read, and no unique-name CEL rule
   is declared on `spec.triggers` (duplicates are refused by admission and reported per trigger).
10. **Registry grants for `git-file`.** The shipped `git-file` source reads a registry from any namespace today
   (kubevela#8065); applying the same grant there breaks Applications that read one now, so it is a 1.13 change.
11. **The engine extras** (webhooks, `for`, results, dry runs, catch-up, metrics) are built but not agreed; see
    [engine.md](engine.md#engine-extras-built-locally-not-agreed).

12. **Found in the code while writing this KEP**, to fix: the CLI's paused messages (`vela status`, `--triggers`,
    `vela app pause` and `vela trigger history` help) say status is not written while paused, which is wrong for
    `status.triggers`; a TriggerDefinition is not permission-checked when an
    Application names it (only an ActionDefinition's `get` is); the `http` source probably refuses `field` at admission;
    the `git` source's `commit` is the tag object, not the commit, for an annotated tag; the `oci` listing bypasses the
    registry rate-limit wrapper; the `cluster-health` usage says 1m where the interval is 5m. Each is in its companion's
    Open list.

An interactive demo would fit a review board for this KEP: step an event through match, debounce, filter, action and
status. Not built.

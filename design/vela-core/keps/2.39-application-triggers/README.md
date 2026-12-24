> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.39: Triggers in Applications

**Status:** Drafting, prototyped
**Parent:** [vNext Roadmap](../README.md)
**Related:** KEP-2.15 (operations), KEP-2.16 (`SourceDefinition`), KEP-2.37 (one access model), KEP-2.7 (`WorkflowRun`)

kube-trigger watches for something, filters it with CUE and acts. It works, and as a product of its own it is a
hard sell: a separate controller, a separate CRD, its own definition kind, its own install, for a job most
people want next to the Application it concerns. This KEP puts triggers in the Application, as
`spec.triggers`, acting on the Application's own workflow, and later through an Operation (KEP-2.15). kube-trigger
goes the way workflow did: an engine KubeVela imports, with the standalone controller and binary on top for anyone
who wants triggers without KubeVela.

**Changed since the first draft,** from building it (prototype: kubevela `feat/application-triggers`,
kube-trigger `feat/engine`, both on the fork):

| | First draft | Now |
|---|---|---|
| Action | an Operation only | an `ActionDefinition`, run as the Application's identity in its namespace; KubeVela installs nine that act on the Application through `vela/application`; `operation` added once the Operation API (#7610) merges |
| Sources | `cron`, `resource-watcher`, `application`, `source-changed` | `cronjob`, `resource-watcher`, plus any `TriggerDefinition`, a CUE template that declares a watch, poll or schedule and decides each event; KubeVela installs thirteen: registries, URLs, Configs, Secrets, Applications and their components, Jobs, Certificates and Prometheus queries |
| What a trigger found | not readable | a `TriggerDefinition`'s `output`, checked against its `schema`, read as `$(triggers.<name>.<field>)` on every surface |
| Trigger properties | literal | may read `$(source...)` and `$(context...)` |
| Allowlist | the controller's config, Secret, ConfigMap, Deployment, StatefulSet | the `vela-core-trigger-kinds` ConfigTemplate; Secret, ConfigMap, Config and Application by default; a namespace may narrow it |
| Spokes | milestone 3 | deferred to 1.13 with the agent-dispatch work; rules [below](#spokes) |
| Concurrency | `Allow`, `Forbid`, `Replace` | `Allow`, `Forbid`, and unset runs one after another; plus `cooldown` |
| Standalone | `TriggerService` on the engine | that, and the `kubetrigger` binary on the engine too |

## Background

### kube-trigger today

| Part | What it is |
|---|---|
| `TriggerService` | a list of `{source, filter, action}`, plus worker settings |
| Sources | `resource-watcher` (`apiVersion`, `kind`, `namespace`, `events`, `matchingLabels`, `clusters`), `cronjob` (`schedule`, `timeZone`), `webhook-trigger` |
| Filter | a CUE expression over the event |
| Actions | CUE templates run through cuex, loaded as `trigger-action` definitions from a generic `Definition` CRD (`definitions.core.oam.dev`, typed in kubevela/pkg, used by kube-trigger alone): `bump-application-revision`, `patch-resource`, `record-event`, `create-event-listener`, `task` |
| Install | the `kube-trigger` addon |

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

- Triggers declared in the Application, shown in its status and in VelaUX beside it.
- Acting on the Application's own workflow, the way `vela workflow` does, and later through an Operation, so
  permissions, identity, audit and records are KEP-2.15's.
- Watches and polls that scale to thousands of Applications on one hub.
- kube-trigger's engine shared by KubeVela, workflow and the standalone controller, so there is one
  implementation of sources and filters.

## Non-goals

- Generic actions in an Application. `patch-resource` and friends stay in the standalone controller.
- Webhook sources in core (see [Sources](#sources)).
- Event routing or a bus.

## Proposal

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
      source:
        type: resource-watcher
        properties: {apiVersion: v1, kind: Secret, name: db-creds, events: [update]}
      filter: context.changed.data != _|_          # only when the data itself changed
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
| `source` | what to watch or poll: a type and its properties; the properties may read `$(source...)` and `$(context...)` |
| `filter` | optional, over the event (`context.event`, `context.data`, and for an update `context.changed` and `context.old`): CUE, or CEL written `$( )`; the trigger fires when it is true |
| `action` | what to do to the Application's workflow ([below](#actions)) |
| `debounce` | fire once for a burst of changes to one object; 10s by default for a resource source |
| `concurrency` | `Forbid` drops an event while the last action runs, `Allow` runs them side by side; unset runs them one after another |
| `cooldown` | drop an event that comes less than this long after the trigger last fired |
| `suspend` | stop firing without removing the trigger |

### Actions

Every `action.type` names an `ActionDefinition` in `vela-system`, and `action.properties` are its
parameters. KubeVela's chart installs these nine, each one call of the `vela/application` CueX package:

| `action.type` | Does | Takes |
|---|---|---|
| `restart-workflow` | runs the workflow again on the current revision, by `status.workflowRestartScheduledAt`, so metadata and GitOps see no drift | |
| `update-revision` | sets `app.oam.dev/publishVersion`, making a new revision; nothing is written when it renders to the current one | `properties.version`, which may read the event: `$(context.data.data.release)`; unset, an integer goes up by one |
| `suspend`, `resume` | the running workflow, or one step | `properties.step` |
| `terminate` | stops a running workflow until the next revision | |
| `restart-step` | runs one step again, and the steps after it | `properties.step`, required |
| `rollback` | goes back to the last revision that succeeded | runs one at a time (`Forbid`) with a 10m cooldown by default |
| `pause-reconciliation`, `resume-reconciliation` | sets or clears `controller.core.oam.dev/pause`, the label `vela` and VelaUX's Pause use | |

`update-revision` and `rollback` need `app.oam.dev/publishVersion` set, and admission says so. A named `step`
must exist in the workflow. Each definition's `parameter` is closed, so a property a type does not take is refused.

`vela/application` acts on the Application whose trigger fired, and takes no Application to act on. It acts as the
controller, as `vela workflow` does, since a rollback writes revisions and trackers the Application's identity may not
reach. A platform team can change one of the nine, or write its own that calls them, like any other action.

A paused Application's triggers keep firing, so a pair of schedules can freeze changes for a weekend and let
them through on Monday. While it is paused the controller writes no status, so a firing shows as an Event
(`TriggerFired`) until it resumes; and an edit to `spec.triggers` waits for it too.

These act as `vela workflow` does, through the same operator, as the controller. **They become Operations once
the Operation API (#7610, KEP-2.15) merges,** in a follow-up: a trigger then creates an `Operation` with
`spec.trigger` naming it, and everything below comes from KEP-2.15. The nine stay as shorthand for the matching
built-in templates.

**An `ActionDefinition`** is the same kind of template the standalone controller runs. Its CUE runs as the
Application's identity, not the controller's, and is held to the Application's own namespace on the hub, whatever that identity could otherwise do, so it is bounded even
with authentication off. It gets its own `vela/kube` (`#Apply` is server-side apply), since core's default one is
read-only and uses the controller's client, plus `vela/application` and the `Package`s in `vela-system`, loaded as the
workflow compiler loads them. A `Package`'s provider is called by vela-core, so the namespace bound holds for `vela/kube`
only; which Packages exist is the platform team's choice. The definition is read at each firing, so a
changed template applies from the next event.

| Concern | Comes from |
|---|---|
| what may run | the template, and its `impact` |
| the identity it runs as | the template's `runAs`; by default its home (KEP-2.15 Design 05, Change 4) |
| the record | the `Operation`: when, why (the event), what happened |
| concurrency with people | KEP-2.15's lease per component and cluster |

**Who invokes, once actions are Operations.** KEP-2.15 defers operations with no human invoker, because "the
controller did it" is an escalation. Under KEP-2.37 the invoker is the Application's project: the `Operation`
is admitted as the project's `vela-project` ServiceAccount, so the project must hold `invoke` on the template
and `operate` on the target. Without KEP-2.37 the trigger is admitted as the Application's writer, as recorded
by the writer stamp, which is weaker and is documented as such.

**Admission checks a trigger when the Application is written,** not only when it fires: a kind it may not
watch, a phase that does not exist, a step the workflow lacks, properties its `TriggerDefinition` does not take,
a poll more often than once a minute, so a trigger does not sit there waiting to fail at two in the morning.

### Sources

`source.type` is one of two built into the engine, or the name of a `TriggerDefinition` in `vela-system`, whose
`parameter` the properties are. The built-in names win, so a `TriggerDefinition` named `cronjob` or `resource-watcher`
is never read.

| Source | Properties | Notes |
|---|---|---|
| `cronjob` | `schedule`, `timeZone` | built in, kube-trigger's, unchanged |
| `resource-watcher` | `apiVersion`, `kind`, `name`, `matchingLabels`, `events` | built in; the Application's own namespace on the hub; a kind the [allowlist](#which-kinds) allows |
| `helm-repository` | `registry`, `chart`, `version` (a semver range), `interval` | installed; the highest chart version in range |
| `oci` | `registry`, `repository`, `version` or `tag`, `interval` | installed; the highest tag in range, or one tag's digest |
| `git` | `registry`, `ref` or a `version` range over tags, `path`, `interval` | installed; a branch's commit, or the highest tag in range; with `path`, the newest of the branch's last 100 commits that changed it, so only a change there fires |
| `http` | `url`, `field`, `interval` | installed; a URL's body, or one JSON field of it, through guarded `vela/http` |
| `config` | `name` | installed; a change to a `Config`'s spec in the Application's namespace, never its properties |
| `secret` | `name` | installed; a change to a Secret's data, recorded as a digest of the watch's hashes, never a value |
| `app-event` | `name`, `events`, `step` | installed; what happens to an Application, this one when `name` is unset or another in the namespace: `deployed` (running, newly or on a new revision), `unhealthy`, `healthy` (after unhealthy), `workflow-failed`, `workflow-suspended`, `workflow-terminated`, `deleted`; `step` narrows the workflow events to one step |
| `component-event` | `name`, `component`, `events` | installed; a component turning `unhealthy` or `healthy`, each cluster's copy on its own; one fires only once it has been seen, so a new component does not |
| `crate` | `registry`, `crate`, `version`, `interval` | installed; a crate's highest published version in range |
| `addon` | `registry`, `addon`, `version`, `interval` | installed; an addon's highest version in range, in a Helm repository or OCI addon registry |
| `job` | `name` or `matchingLabels` | installed; a Job succeeding or failing; Jobs must be allowed in the [kinds](#which-kinds), and vela-core given list and watch on them |
| `certificate` | `name` | installed; a cert-manager Certificate issued again and ready; allowed and granted as `job` is |
| `metric` | `config`, `query`, `above` or `below`, `interval` | installed; an instant Prometheus query, `state` moving between `ok`, `firing` and `none` as it crosses the threshold; filter on `context.data.state` for one direction |
| `webhook` | | **not in core**: it needs an endpoint reachable from outside the cluster; it stays in the standalone controller |
| `source-changed` | | **dropped**: `$(triggers...)` and `autoUpdate` on a source (KEP-2.16) cover it |

**A `TriggerDefinition` is a source's template.** Its CUE declares exactly one of three primitives the engine
runs, from the parameters alone, and an optional `schema`:

| Declares | The engine | The template, per event |
|---|---|---|
| `watch: {apiVersion, kind, name?, matchingLabels?, events?, changes?}` | a resource watch, shared as a `resource-watcher`'s is, and held to the same allowlist and namespace | runs with the event in `context`, an update's `old` object and `changed` patch included, and the Application's `appName` and `namespace`, which the declaration may use too; `changes` lists the paths an update must change to be evaluated at all; `fire` (default true) decides whether it reaches the filter, and `output` is recorded either way |
| `poll: {interval?}` | calls the template every interval (default 5m, at least 1m) | its `output` is the result: a change fires, and the first records without firing |
| `schedule: {schedule, timeZone?}` | a cron entry | as for `watch` |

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

The template is read at each run, so a changed one applies from the next poll or event. It runs as the
controller, held to the Application's namespace, with the packages a source needs and no more:

| Package | What a source gets |
|---|---|
| `vela/kube` | `#Get` and `#List` only, in the Application's namespace |
| `vela/registry` | `#ChartVersions`, `#Tags`, `#Digest`, `#Refs`, `#PathCommit`, `#CrateVersions`, `#AddonVersions`, over a registry the namespace is granted, with its stored credentials |
| `vela/semver` | `#Highest`, `#Satisfies` (kubevela/pkg); with no range, releases only |
| `vela/prometheus` | `#Query`, an instant query against a Prometheus whose URL is a Config in `vela-system`, so the platform team says which endpoints exist |
| `vela/config` | Configs the namespace may consume |
| `vela/http` | guarded: no loopback or cluster-internal addresses |
| `base64`, `ext`, `util` | as everywhere |

At admission the template is compiled with no provider called: the declaration, the closed `parameter` and the
interval are checked, and nothing reaches a registry. The `Package`s in `vela-system` are loaded too, as for an
action, so which a source may call beyond these is the platform team's choice.

Under authentication a template reads Configs as the Application's user, so a Config outside its namespace (the
`metric` source's Prometheus) needs that user granted `get` on it. A shared poll is keyed by type, properties,
namespace and that user, since what a template may read depends on all four.

A watch vela-core is refused, such as a kind allowed in the kinds ConfigTemplate that its RBAC does not cover, is
the trigger's `message` until a list or watch succeeds.

**Registry sources** name a registry KubeVela already knows, from the addon registry list (`vela addon registry
add`) or the crate registry list, and use its stored credentials. So that a private registry's token is not
every team's, **a registry is usable from an Application's namespace only if it grants it:** `vela addon registry
add --namespaces team-a,team-b`. Unset, only `vela-system`. A registry not granted is the trigger's error from its
first poll. Triggers in one namespace polling one `TriggerDefinition` with the same properties share one poll;
two namespaces never do, since each is read as its own namespace sees it.

**A trigger's properties may read sources and context.** `chart: '$(source.release.data.chart)'` resolves on
the hub each reconcile, once the Application's sources are known, through the same resolver a component uses.
The trigger waits, and its status says why, until they resolve; a running trigger keeps its last properties
while a source fails, so it keeps what it found. When the value changes the trigger points at the new target and
starts a new baseline. A trigger's properties may not read `triggers`, and admission refuses a trigger whose
source reads that trigger back, directly, through a chained source or through another trigger, since neither
would resolve.

### What a trigger found

A `TriggerDefinition`'s last `output` is recorded in `status.triggers[].observed`, as the template wrote it (strings,
numbers, lists, objects), and
every expression surface may read it as `$(triggers.<name>.<field>)`: components and traits, source properties,
workflow steps, and every kind of policy. Its `schema` says which fields there are, as a `SourceDefinition`'s does;
it is optional, but without one admission can only check that the trigger exists. Among the installed ones:

| Source | Fields |
|---|---|
| `helm-repository` | `registry`, `chart`, `version` |
| `oci` | `registry`, `repository`, `tag`, `digest`, `version` (with a range) |
| `git` | `registry`, `ref` or `tag` and `version`, `commit`, and with `path`, `path` and `tree` |
| `http` | `url`, `statusCode`, `digest` |
| `config` | `name`, `generation` |
| `secret` | `name`, `digest` |
| `app-event` | `name`, `event`, `revision`, `phase`, and `step` and `message` where they apply |
| `component-event` | `name`, `revision`, `components`, each `component`, `cluster`, `event`, `message` |
| `crate`, `addon` | `registry`, `crate` or `addon`, `version` |
| `job` | `name`, `result`, `completedAt` |
| `certificate` | `name`, `revision`, `notAfter` |
| `metric` | `query`, `state`; the value itself is not recorded, or every change in it would fire |

So a new tag can re-render a component and restart its workflow without anyone writing the tag into the spec,
which is what keeps GitOps sane: the spec names the range, the trigger finds the version.

- Before the first poll a component reading it waits, as for a component read; a built-in policy reading it
  fails the parse until the poll lands.
- Every surface of one reconcile reads the same values; a workflow run that spans reconciles can see a newer
  value partway through.
- A component that reads a trigger, directly, through a source, or through a policy, is applied on every run,
  so the new value reaches the cluster even when nothing else about the component changed.
- Admission refuses a trigger the Application does not have, a built-in source, which records nothing
  (`resource-watcher`, `cronjob`), and a field outside its `TriggerDefinition`'s `schema`.

### Which kinds

A `resource-watcher` may watch the kinds Configs of the `vela-core-trigger-kinds` ConfigTemplate allow. The chart
installs the template, system-scoped.

| Config in | Means |
|---|---|
| `vela-system` | the kinds for every namespace; with none, `Secret` and `ConfigMap` |
| an Application's namespace | narrows those for that namespace; it cannot widen them |

```bash
vela config create trigger-kinds --template vela-core-trigger-kinds --namespace vela-system \
  'kinds=[{apiVersion: v1, kind: Secret}, {apiVersion: v1, kind: ConfigMap}, {apiVersion: apps/v1, kind: Deployment}]'
```

Admission and the controller read the same Configs, and a refusal names the template. A changed Config applies
at each Application's next reconcile.

### Watches that scale

kube-trigger started informers per `TriggerService`, and a worker Deployment for each. Per Application, that does
not survive a hub with thousands of them.

- **One informer per kind and cluster**, shared by every trigger on that kind, with subscriptions indexed by
  namespace and then matched on name, labels and event type. The cache drops `managedFields` and holds a
  Secret's values as hashes, which a filter can still compare.
- **One poll per target**, shared by every trigger in a namespace polling one `TriggerDefinition` with the same properties.
- **Debounce and cooldown** per trigger, so a rollout's burst of updates fires once.
- On a kind's first use the informer starts; on its last trigger going, it stops.
- **A template is built once per trigger** and each event filled into it, rebuilt when its definition changes and
  every 1000 events, since a CUE context keeps every field name it sees.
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

The prototype's benchmark: 50 `TriggerService`s watching Secrets went from 50 worker pods and 50 Secret watch
streams to none and one.

### Status

```yaml
status:
  triggers:
    - name: restart-on-secret
      lastFired: "2026-12-16T02:00:00Z"
      lastResult: Succeeded
    - name: new-image
      observed: {registry: images, repository: api, tag: 1.1.0, version: 1.1.0, digest: "sha256:..."}
    - name: undo-bad-release
      message: "rollback returns to an earlier publishVersion: set app.oam.dev/publishVersion first"
```

`message` carries a refusal, the last action's error, or what a trigger waits on; `nextFire` shows a schedule's
next run; `suspended` marks a suspended trigger. The engine's changes are written by a status writer of their
own, at most once a second per Application, so firing does not wait for a reconcile.

The CLI reads and acts on the same fields:

| Command | Does |
|---|---|
| `vela status APP` | lists the triggers after the sources (when, does, state, last fired, next), and says when reconciliation is paused |
| `vela status APP --triggers [-o json]` | each trigger with its last five firings and what its source last found |
| `vela trigger ls [-A]` | every trigger across Applications |
| `vela trigger suspend\|resume APP TRIGGER` | sets `spec.triggers[].suspend` |
| `vela app pause\|resume APP` | sets or clears `controller.core.oam.dev/pause`, as the reconciliation actions do |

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
runs it. Expressions in trigger properties and `$(triggers...)` also need `EnableCelExpressions` and the
Application's `app.oam.dev/cel-expressions` annotation, as every expression does.

### Testing a trigger

`vela def test` runs a trigger over one event, offline, with `test.#Trigger`: the Application (its file or inline),
the trigger's name, and the event, a resource's create, update or delete, a poll's previous and current result,
an application phase, or the schedule. The trigger is admitted as the webhook admits it, then run through the
engine's own `Evaluate`, the matching and filter context a real firing gets, so a test cannot pass where the
controller would not fire.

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
registry grants depend on time or the cluster, and are e2e's. A `TriggerDefinition` source is declared from the
test's event (a poll, a watch on the object's kind, or a schedule), so its `fire` and `output` run as they would.

### Repositories

The shape workflow has: an engine imported by KubeVela, and standalone variants over it.

| | Before | After |
|---|---|---|
| `kubevela/kube-trigger` | a controller with its own CRDs, definitions and actions | **the engine** (`pkg/engine`: shared watches and polls, filters, debounce, cooldown, owner events, the work queue) as a library; the `TriggerService` manager on it, without a worker each; the `kubetrigger` binary on it (`--engine=false` keeps the old loop for a release) |
| the generic `Definition` CRD | `definitions.core.oam.dev`, short name `def`, for actions and workers | `ActionDefinition` for actions, the worker built in, and a new `TriggerDefinition` for sources ([below](#definitions)) |
| `kubevela` | none | `spec.triggers`, the installed actions and sources, `triggers` reads, on the engine |
| `workflow` | imports `api/v1alpha1` for `EventListener` | imports the engine; a `WorkflowRun` trigger fires on the same sources |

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

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: ActionDefinition
metadata: {name: patch-resource, namespace: vela-system}
spec:
  templates:
    main.cue: |
      ...
```

Both are `spec.templates` and `spec.attributes`, with no `type`, since the kind says it, and drop the `trigger-action-`
prefix the loader looked for first. The worker template, the one `type: worker` held, is built into kube-trigger: it
was never a choice a user made. No short names are registered. Both stay in `core.oam.dev`, where `Definition` was,
beside the X-Definitions they sit with in a hub. Application triggers read both in vela-system only; the standalone
controller reads `ActionDefinition` and runs only the built-in sources for now.

Core's chart installs both CRDs. `helm upgrade` adds no CRD, so an upgrade applies `charts/vela-core/crds/`.

**Migration.** kube-trigger reads `ActionDefinition` only. For one release the `Definition` CRD stays installed and
kube-trigger copies each `trigger-action` `Definition` in `vela-system` to its `ActionDefinition` (renamed without the
prefix, marked `trigger.oam.dev/migrated-from`): the manager watches them, `kubetrigger` copies at startup, and a copy
refused for want of rights is logged, not fatal. A `trigger-worker` `Definition` is skipped, since the worker is built
in. A copy follows its `Definition`; an `ActionDefinition` without the mark is never overwritten; the old objects stay
for a downgrade. The release after drops the copying and the CRD. The types and their loaders move from kubevela/pkg
into kube-trigger (`api/core/v1alpha1`, `pkg/definition`), since kube-trigger is their only user.

## Milestones

| # | Milestone | State |
|---|---|---|
| 0 | kube-trigger's engine: shared watches, debounce, owner events, cooldown, shared polls; `TriggerService` manager and `kubetrigger` binary onto it | prototyped |
| 1 | `spec.triggers` with `resource-watcher` (hub), `cronjob` and `application` (folded into `app-event` in 5), the seven actions, admission, status, the kinds ConfigTemplate, the chart gate | prototyped |
| 2 | registry sources with namespace grants; `$(triggers...)` on every surface; `$(source)` in trigger properties; `test.#Trigger` in `vela def test` | prototyped |
| 3 | actions as Operations | after #7610 |
| 4 | `resource-watcher` on spokes, on the [rules above](#spokes) | 1.13, with agent dispatch and KEP-2.37 |
| 5 | `Definition` split into `ActionDefinition` (copied over for a release) and `TriggerDefinition`; the installed sources as `TriggerDefinition`s, `vela/registry` listings, `vela/semver`, `schema` checks on reads | prototyped |
| 6 | workflow's `EventListener` onto the engine | S |
| 7 | VelaUX: triggers on the Application page, firing history | M |

## Alternatives

| Option | Why not |
|---|---|
| Keep kube-trigger standalone, document it better | the problem is not documentation: a trigger about an Application belongs in it |
| Triggers as a trait or policy | a trait patches a component's output and a policy shapes a render; a trigger is neither, and it would hide in properties where admission cannot check it |
| An Application's actions built in only, anything else an `OperationTemplate` | a team then writes Go or an Operation for what kube-trigger's actions already do; an `ActionDefinition` runs as the Application's identity in its own namespace, so it reaches only what the Application's owner already could |
| A separate `Trigger` CRD beside the Application | it is `TriggerService` again; the point is that the trigger is part of what the Application declares |
| What a trigger found as a `trigger` source type | needs a new source cache-key field, so new cache-key rules and every shipped definition restamped; a root read from status needs neither, and every render sees what fired |
| Writing a new version into the spec | breaks GitOps, which owns the spec; the spec names a range and the trigger finds the version |

## Open questions

1. **What happens while no engine runs.** A polled trigger compares its first poll with what status recorded, so
   a version published meanwhile fires. A watch has no such record: an object changed while vela-core restarts or
   hands over leadership (about 15s) never fires. Missed cron runs are the same question: fire once on recovery,
   each missed run, or none?
2. **A changed kinds Config** applies at each Application's next reconcile. Should the namespace's Applications
   be requeued at once, so a narrowing stops a watch straight away?
3. **Triggers on a spoke when the hub is down.** Hub-side watching means no triggers while the hub is
   unreachable. The agent-dispatch design's spoke agent could run them; out of scope here.
4. **kube-trigger's `TriggerService` users.** Its triggers now take debounce, cooldown, concurrency and suspend,
   and its status keeps history across restarts, as an Application's do. Offer a converter to Applications with
   triggers as well?
5. **Registry grants for `git-file`.** The shipped `git-file` source reads a registry from any namespace today
   (kubevela#8065); applying the same grant there breaks Applications that read one now, so it is a 1.13 change.

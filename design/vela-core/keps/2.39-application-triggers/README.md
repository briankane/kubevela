> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.39: Triggers in Applications

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)
**Related:** KEP-2.15 (operations), KEP-2.16 (`SourceDefinition`), KEP-2.37 (one access model), KEP-2.7 (`WorkflowRun`)

kube-trigger watches for something, filters it with CUE and acts. It works, and as a product of its own it is a
hard sell: a separate controller, a separate CRD, its own definition kind, its own install, for a job most
people want next to the Application it concerns. This KEP puts triggers in the Application, as
`spec.triggers`, and makes their action an Operation (KEP-2.15) rather than a new set of actions. kube-trigger
goes the way workflow did: an engine KubeVela imports, with a thin standalone controller on top for anyone who
wants triggers without KubeVela.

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
| a nightly backup of a component's data | a hand-written CronJob, outside the Application |
| re-render when a source's data changes (KEP-2.16) | nothing |
| run a runbook when something happens | nothing |

Each sits outside the Application it is about, so it is not in its spec, its status, its permissions or its
history.

## Goals

- Triggers declared in the Application, shown in its status and in VelaUX beside it.
- One way to act: a trigger runs an Operation, so permissions, identity, audit and records are KEP-2.15's.
- Watches that scale to thousands of Applications on one hub.
- kube-trigger's engine shared by KubeVela, workflow and the standalone controller, so there is one
  implementation of sources and filters.

## Non-goals

- Generic actions in an Application. `patch-resource` and friends stay in the standalone controller.
- Webhook sources in core (see [Sources](#sources)).
- Event routing or a bus. A trigger fires an Operation; it does not fan events out to other systems.

## Proposal

### In the Application

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: shop, namespace: payments-api}
spec:
  components:
    - {name: assets, type: aws-s3-bucket, properties: {...}}
    - {name: api, type: webservice, properties: {...}}
  triggers:
    - name: nightly-backup
      source: {type: cron, properties: {schedule: "0 2 * * *", timeZone: Europe/Dublin}}
      operation:
        template: vela-system.s3-backup
        component: assets
    - name: restart-on-secret
      source:
        type: resource-watcher
        properties: {kind: Secret, name: db-creds, events: [update]}
      filter: context.data.diff.data != _|_       # only when the data itself changed
      operation:
        template: vela-system.workflow-restart
    - name: failover-on-alert
      source:
        type: resource-watcher
        properties: {apiVersion: monitoring.coreos.com/v1, kind: Alert, matchingLabels: {app: shop}}
      operation:
        template: vela-system.dr-failover
        parameters: {reason: "$(event.labels.alertname)"}
      concurrency: Forbid                          # one at a time; later events while one runs are dropped
```

| Field | Means |
|---|---|
| `source` | what to watch: a type and its properties, as kube-trigger has them |
| `filter` | optional CUE over the event; the trigger fires when it evaluates true |
| `operation` | the `OperationTemplate` to run, its target (the Application, or one `component`), and parameters, which may read the event |
| `concurrency` | `Allow`, `Forbid` (drop while one runs), `Replace` (cancel and start again), as a CronJob's |
| `suspend` | stop firing without removing the trigger |

### The action is an Operation

A trigger creates an `Operation`, as a person would, with `spec.trigger` naming it. Everything else follows
from KEP-2.15:

| Concern | Comes from |
|---|---|
| what may run | the template, and its `impact` |
| the identity it runs as | the template's `runAs`; by default its home (KEP-2.15 Design 05, Change 4) |
| the record | the `Operation`: when, why (the event), what happened |
| concurrency with people | KEP-2.15's lease per component and cluster |
| listing | `vela operation list --trigger nightly-backup` |

**Who invokes.** KEP-2.15 defers operations with no human invoker, because "the controller did it" is an
escalation. Under KEP-2.37 the invoker is the Application's project: the `Operation` is admitted as the
project's `vela-project` ServiceAccount, so the project must hold `invoke` on the template, `operate` on the
target and on its clusters, granted on the Tenant like any other. A trigger can therefore never run what its
project could not. Without KEP-2.37 the trigger is admitted as the Application's writer, as recorded by the
writer stamp, which is weaker and is documented as such.

**Admission checks the trigger when the Application is written,** not only when it fires: an Application
naming a template its project may not invoke is refused at `kubectl apply`, so a trigger does not sit there
waiting to fail at two in the morning.

### Sources

| Source | In core | Notes |
|---|---|---|
| `cron` | yes | `schedule`, `timeZone`, as a CronJob's; missed runs follow `startingDeadlineSeconds` |
| `resource-watcher` | yes | namespaced to the Application's namespace and its targets' env namespaces on spokes; `clusters` limited to the project's targets |
| `source-changed` | yes, with KEP-2.16 | fires when a `SourceDefinition` the Application reads resolves to a new value |
| `application` | yes | the Application's own transitions: `healthy`, `unhealthy`, `workflowFailed`; replaces polling in runbooks |
| `webhook` | **no** | needs an endpoint reachable from outside the cluster, and a GitHub webhook cannot authenticate to the Kubernetes API; it stays in the standalone controller, or comes later through an ingress addon |

**A watch reads as the project.** A `resource-watcher` on a spoke reads through cluster-gateway as the
project (KEP-2.37), so an Application cannot watch what its project cannot read. On the hub the same holds
through the checker.

### Watches that scale

kube-trigger starts informers per `TriggerService`. Per Application, that does not survive a hub with
thousands of them.

- **One informer per kind and cluster**, shared by every trigger on that kind, metadata-only unless a filter
  reads the object's body; the body is fetched on a match.
- **An allowlist of kinds**, in the controller's config. A trigger on a kind not listed is refused at
  admission with the list. Default: `Secret`, `ConfigMap`, `Deployment`, `StatefulSet`, the Application's own
  kinds.
- **Indexed matching.** Triggers are indexed by kind, namespace, name and labels, so an event is matched
  against the triggers that could want it, not all of them.
- **Debounce.** Events for one trigger inside a window (default 10s) fire once.

### Status

```yaml
status:
  triggers:
    - name: nightly-backup
      lastFired: "2026-12-16T02:00:00Z"
      lastOperation: shop-nightly-backup-x7k2p
      lastResult: Succeeded
      nextFire: "2026-12-17T02:00:00Z"
    - name: failover-on-alert
      lastFired: null
      condition: {type: Ready, status: "False", reason: NotGranted,
                  message: "payments-api may not invoke vela-system.dr-failover"}
```

### Repositories

The shape workflow has: an engine imported by KubeVela, and a standalone variant over it.

| | Today | After |
|---|---|---|
| `kubevela/kube-trigger` | a controller with its own CRDs, definitions and actions | **the engine** (`pkg/engine`: sources, CUE filters, matching index, debounce, work queue) as a library, plus `cmd/kube-trigger`, the standalone controller |
| standalone `TriggerService` | the product | kept, on the engine, with its generic actions; for users without KubeVela |
| the generic `Definition` CRD | `definitions.core.oam.dev`, short name `def` | renamed `TriggerDefinition` ([below](#definitions)) |
| `kubevela` | none | `spec.triggers`, sources, Operation creation, on the engine |
| `workflow` | imports `api/v1alpha1` for `EventListener` | imports the engine; a `WorkflowRun` trigger fires on the same sources |

### Definitions

**The generic `Definition` becomes `TriggerDefinition`.** Today it is a kind called `Definition`, short name `def`,
in `core.oam.dev`, beside `ComponentDefinition` and the rest. In a KubeVela hub that name says nothing and clashes
with everything:

| Clash | With |
|---|---|
| `kubectl get definitions` | KEP-2.38's `definitions.vela.oam.dev`, the view of what a project may use; kubectl picks one by group order |
| `kubectl get def` | the short name every KubeVela user reads as "a definition", any kind |
| `vela def` | KubeVela's own definition commands, which never see it |
| the API itself | `core.oam.dev/v1alpha1 Definition` reads as the base of the X-Definitions, and is not |

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: TriggerDefinition
metadata: {name: patch-resource, namespace: vela-system}
spec:
  type: action            # action, worker, or source
  templates:
    main.cue: |
      ...
```

`spec` is unchanged. `type` loses its `trigger-` prefix, since the kind now says it, and the name drops the
`trigger-action-` prefix the loader looks for first today. No short name is registered.

| Type | Used by |
|---|---|
| `action` | the standalone controller only; in an Application the action is an `OperationTemplate` |
| `worker` | the standalone controller only |
| `source` | both, once a source beyond the built-in ones is needed; so sources need no kind of their own |

Source types are built in for the first release: `cron`, `resource-watcher`, `application`, `source-changed`.
Core installs the `TriggerDefinition` CRD with the first `type: source` it honours, not before.

**Migration.** The standalone controller reads both kinds for one minor release, `TriggerDefinition` winning on a
name clash, and `kube-trigger migrate` rewrites `Definition`s in place. The type moves from
`kubevela/pkg/apis/oam/v1alpha1` to kube-trigger's `api/`, with the loader in `pkg/util/template/definition`, since
kube-trigger is its only user.

## Milestones

| # | Milestone | Size |
|---|---|---|
| 0 | kube-trigger split: `pkg/engine` with the shared informer, index and debounce; standalone controller onto it; `Definition` renamed `TriggerDefinition`, both read for a release | M |
| 1 | `spec.triggers` with `cron` and `application`, creating Operations; admission and status | M, after KEP-2.15 |
| 2 | `resource-watcher` on the hub, with the allowlist | M |
| 3 | `resource-watcher` on spokes through cluster-gateway, as the project | M, with KEP-2.37 |
| 4 | `source-changed` | S, with KEP-2.16 |
| 5 | workflow's `EventListener` onto the engine | S |
| 6 | VelaUX: triggers on the Application page, firing history | M |

## Alternatives

| Option | Why not |
|---|---|
| Keep kube-trigger standalone, document it better | the problem is not documentation: a trigger about an Application belongs in it |
| Triggers as a trait or policy | a trait patches a component's output and a policy shapes a render; a trigger is neither, and it would hide in properties where admission cannot check the template grant |
| Bring kube-trigger's actions into core | a generic `patch-resource` inside an Application bypasses the abstraction; a team needing it writes an `OperationTemplate`, checked like any other |
| A separate `Trigger` CRD beside the Application | it is `TriggerService` again; the point is that the trigger is part of what the Application declares |

## Open questions

1. **Missed cron runs across a controller outage.** Fire once on recovery, fire each missed run, or none?
   A CronJob's `startingDeadlineSeconds` is proposed as the field; the default is open.
2. **Parameters from events.** `$(event.labels.alertname)` reuses KEP-2.21's expression syntax. Is a CUE
   `parameters` block better where the mapping is more than a lookup?
3. **Triggers on a spoke when the hub is down.** Hub-side watching means no triggers while the hub is
   unreachable. The agent-dispatch design's spoke agent could run them; out of scope here.
4. **kube-trigger's `TriggerService` users.** Keep the API unchanged on the engine, or offer a converter to
   Applications with triggers?
5. **`TriggerDefinition`'s group.** `core.oam.dev`, beside the X-Definitions and where `Definition` is today, or
   `standard.oam.dev` with `TriggerService`, since only the standalone controller uses it until a custom source
   lands in core.

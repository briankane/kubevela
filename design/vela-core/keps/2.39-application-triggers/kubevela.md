# KEP-2.39: vela-core (API, controller and admission)

Part of [KEP-2.39: Triggers in Applications](README.md). This file is vela-core's side: the Application API, the
controller that runs triggers in kube-trigger's engine, and admission. The catalogue of installed TriggerDefinitions and
ActionDefinitions, and the CueX packages they import, are in their own part; so are the CLI and VelaUX. Here those
appear only as far as vela-core loads and runs a definition.

Everything below is read from kubevela `feat/application-triggers` at **9aeec8d37** (on the fork, no PR), branched from
upstream master **65a913f2b**, 64 commits. Snippets carry their path and that commit.

## Status

| Part | State |
|---|---|
| `spec.triggers`, `status.triggers`, the CRDs | built, on the fork |
| Engine embedded in the Application controller, behind `EnableApplicationTriggers` | built, on the fork |
| Status writer, history, Events, restart keeps history and cooldown | built, on the fork |
| Actions as ActionDefinitions, run as the Application, held to its namespace | built, on the fork |
| Sources as TriggerDefinitions (watch, poll, schedule) | built, on the fork |
| `vela-core-trigger-kinds` ConfigTemplate | built, on the fork |
| Registry namespace grants | built, on the fork |
| `$(source...)` and `$(context...)` in trigger properties, cycle refusal | built, on the fork |
| `$(triggers.<name>.<field>)` on every surface, readers applied on every run | built, on the fork |
| Admission checks | built, on the fork |
| Actions as Operations (KEP-2.15) | proposed, after #7610 merges |
| Watches on spokes | proposed, deferred to 1.13 with agent dispatch |
| A CEL rule for unique trigger names | not built: a duplicate is refused per trigger by admission and the controller instead |

## What vela-core adds

An Application may declare `spec.triggers`. Each names a **source** (what fires it), an optional **filter**, and an
**action** (what it does). vela-core hands every Application's triggers to one embedded kube-trigger engine, which
shares one informer per kind and one poll per target across all of them, and writes what happened back to
`status.triggers`. What a source last found is readable everywhere an expression is, as `$(triggers.<name>.<field>)`.

```mermaid
flowchart LR
  A[Application spec.triggers] -->|reconcile: Build + Sync| E[kube-trigger engine]
  E -->|shared informer per kind| K[(hub API server)]
  E -->|shared poll per key| T[TriggerDefinition template]
  E -->|filter passed| X[ActionDefinition template]
  X -->|vela/application, vela/kube as the Application| A
  E -->|OnChange, at most 1/s| S[status.triggers]
  S -->|Scope on the reconcile ctx| R["$(triggers.x.y) in components, sources, policies, steps"]
```

## API

### `spec.triggers[]`

`apis/core.oam.dev/v1beta1/application_trigger_types.go` @ 9aeec8d37:

```go
type ApplicationTrigger struct {
	// Name is unique in the Application.
	Name   string                   `json:"name"`
	Source ApplicationTriggerSource `json:"source"`
	// +optional
	Filter string                   `json:"filter,omitempty"`
	Action ApplicationTriggerAction `json:"action"`
	// +optional
	Debounce *metav1.Duration `json:"debounce,omitempty"`
	// +optional
	// +kubebuilder:validation:Enum=Allow;Forbid
	Concurrency string `json:"concurrency,omitempty"`
	// +optional
	Cooldown *metav1.Duration `json:"cooldown,omitempty"`
	// +optional
	Suspend bool `json:"suspend,omitempty"`
}

type ApplicationTriggerSource struct {
	Type string `json:"type"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
}

type ApplicationTriggerAction struct {
	// +kubebuilder:validation:MinLength=1
	Type string `json:"type"`
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
}
```

`apis/core.oam.dev/v1beta1/application_types.go` adds `Triggers []ApplicationTrigger json:"triggers,omitempty"` to
`ApplicationSpec`, after `Workflow`.

| Field | Type | Default | Validation | Absent means |
|---|---|---|---|---|
| `name` | string | | required (CRD); unique in the Application (admission and controller: `field.Duplicate`) | |
| `source.type` | string | | required (CRD); `resource-watcher` or `cronjob` (built into the engine, these names win), else the name of a TriggerDefinition in `vela-system` | |
| `source.properties` | object, unknown fields kept | | for the built-ins, the engine's parser; for a TriggerDefinition, its closed `parameter`; may hold `$(source...)`, `$(context...)` | built-in parsed with none; definition parameter `{}` |
| `filter` | string | | CUE, or CEL written `$( )`, compiled by the engine | every event fires |
| `action.type` | string | | `minLength: 1` (CRD); a DNS-1123 subdomain; an ActionDefinition in `vela-system` must exist | |
| `action.properties` | object | | the ActionDefinition's closed `parameter`; may read the event with `$( )` | `{}` |
| `debounce` | duration | 10s for a resource source (`DefaultDebounce`), none otherwise | | |
| `concurrency` | `Allow` or `Forbid` | unset: one after another, in order | enum (CRD); `rollback` refuses `Allow` | serial |
| `cooldown` | duration | 10m for `rollback` (`DefaultRollbackCooldown`), none otherwise | | none |
| `suspend` | bool | false | | runs |

No CEL `x-kubernetes-validations` rules are declared on these types. Everything past the CRD schema is admission's.

### `status.triggers[]`

`apis/core.oam.dev/common/types.go` @ 9aeec8d37, added to `AppStatus` after `AppliedApplicationPolicies`:

```go
// Triggers is what the controller knows about each of spec.triggers.
// +optional
Triggers []ApplicationTriggerStatus `json:"triggers,omitempty"`

type ApplicationTriggerStatus struct {
	Name string `json:"name"`
	LastFired *metav1.Time `json:"lastFired,omitempty"`
	// LastResult is Succeeded, Failed, or Dropped for an event refused while
	// the last action ran.
	LastResult string `json:"lastResult,omitempty"`
	Message string `json:"message,omitempty"`
	NextFire *metav1.Time `json:"nextFire,omitempty"`
	// Suspended is true while spec.triggers[].suspend is.
	Suspended bool `json:"suspended,omitempty"`
	// Observed is the last output of the trigger's TriggerDefinition ...
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Type=object
	Observed *runtime.RawExtension `json:"observed,omitempty"`
	// History is the trigger's last five firings, newest first, those
	// dropped included.
	History []ApplicationTriggerFiring `json:"history,omitempty"`
}

type ApplicationTriggerFiring struct {
	Time    metav1.Time `json:"time"`
	Result  string      `json:"result"` // Succeeded, Failed or Dropped
	Message string      `json:"message,omitempty"`
}
```

All of it is set by vela-core only, one entry per `spec.triggers[]` entry, in spec order. Times are truncated to the
second.

| Field | Set from | Empty means |
|---|---|---|
| `lastFired` | the engine, when an event passed the filter and was handed to the action | never fired |
| `lastResult` | `Succeeded`, `Failed`, `Dropped` (Forbid while running, cooldown, full queue) | never fired |
| `message` | in this order: admission-style refusal (`spec.triggers[i]...: Invalid value: ...`), what it waits on (properties, a poll, a watch), else the engine's last error | running, nothing to say |
| `nextFire` | a schedule's next run | not a schedule |
| `suspended` | copied from `spec.triggers[].suspend` | |
| `observed` | the TriggerDefinition's last `output`, as the template wrote it (strings, numbers, lists, objects) | nothing found yet, or a built-in source |
| `history` | the engine's last `HistoryLength` (5) firings | |

### CRDs

`charts/vela-core/crds/core.oam.dev_applications.yaml` (and `core.oam.dev_applicationrevisions.yaml`, which embeds the
spec) gain, under `spec.properties`:

```yaml
triggers:
  items:
    properties:
      action:
        properties:
          properties: {type: object, x-kubernetes-preserve-unknown-fields: true}
          type: {minLength: 1, type: string}
        required: [type]
        type: object
      concurrency: {enum: [Allow, Forbid], type: string}
      cooldown: {type: string}
      debounce: {type: string}
      filter: {type: string}
      name: {type: string}
      source:
        properties:
          properties: {type: object, x-kubernetes-preserve-unknown-fields: true}
          type: {type: string}
        required: [type]
        type: object
      suspend: {type: boolean}
    required: [action, name, source]
    type: object
  type: array
```

and under `status.properties.triggers.items`: `history` (items with `message`, `result`, `time` date-time, required
`result`, `time`), `lastFired` (date-time), `lastResult`, `message`, `name` (required), `nextFire` (date-time),
`observed` (`type: object`, `x-kubernetes-preserve-unknown-fields: true`), `suspended` (boolean).

The chart also installs `core.oam.dev_actiondefinitions.yaml` and `core.oam.dev_triggerdefinitions.yaml`, copied from
the pinned kube-trigger module by `make sync-crds` (`makefiles/dependency.mk`, `TRIGGER_MODULE`). Both are namespaced
`core.oam.dev/v1alpha1`, no short names, `spec.templates` (map of file name to CUE; `main.cue` is the one run) and
`spec.attributes` (free-form, nullable). `helm upgrade` adds no CRD: an upgrade applies `charts/vela-core/crds/`
server-side by hand.

### `$(triggers.<name>.<field>)`

A new expression root, `triggers` (`propexpr.TriggersIdent`). `triggers.<name>` is that trigger's
`status.triggers[].observed` object. It is offered on every surface but a trigger's own properties
(`sources.SurfaceReadsTriggers`): component and trait properties, source properties (chained), workflow steps and
sub-steps, built-in, Application-scoped and rendered policies. Like every expression it needs `EnableCelExpressions`
and, while `RequireCelExpressionOptIn` is on (the default), the Application's `app.oam.dev/cel-expressions: "true"`.
Index syntax reads hyphenated names: `$(triggers["new-image"].tag)`.

## Settings

| Kind | Name | Value |
|---|---|---|
| Feature gate | `EnableApplicationTriggers` | Alpha, default false (`pkg/features/controller_features.go`) |
| Chart value | `featureGates.enableApplicationTriggers` | `false`; rendered as `--feature-gates=EnableApplicationTriggers=<value>` |
| Also needed for expressions | `EnableCelExpressions` (`featureGates.enableCelExpressions`), annotation `app.oam.dev/cel-expressions: "true"` | |
| Controller flags | none added | `cluster-health` reads the existing cluster metrics manager (`--enable-cluster-metrics`, chart `multicluster.metrics.enabled`) |
| Webhook path | none added | the Application's existing `/validating-core-oam-dev-v1beta1-applications`; no webhook on ActionDefinition or TriggerDefinition |
| RBAC | none added | without authentication vela-core is `cluster-admin`; with `authentication.enabled` its `:manager` ClusterRole already covers `core.oam.dev/*`, `config.oam.dev/*`, Secrets and ConfigMaps. Any other kind allowed for a watch (Jobs, Pods, cert-manager Certificates, WorkflowRuns) needs `list` and `watch` granted to vela-core by the administrator; actions that write as the Application need the Application's identity to hold the rights |
| ConfigTemplate | `vela-core-trigger-kinds` | installed by `charts/vela-core/templates/trigger-kinds-config.yaml`, `scope: system` in `vela-system` (else `namespace`) |
| Registry grant | `namespaces` on an addon or crate registry | `vela addon registry add --namespaces team-a,team-b`; `"*"` is every namespace; unset is `vela-system` only |
| Label | `controller.core.oam.dev/pause: "true"` | set and cleared by `pause-reconciliation` / `resume-reconciliation` (`ctrlrec.LabelPause`) |
| Annotation | `app.oam.dev/publishVersion` | required by `update-revision` and `rollback`; written by `update-revision` |
| Pod template annotation | `kubectl.kubernetes.io/restartedAt` | written by `restart-component` |
| Status field | `status.workflowRestartScheduledAt` | written by `restart-workflow` |
| Field manager | `vela-trigger` | server-side apply from an action's `vela/kube.#Apply` |

### The kinds ConfigTemplate

`charts/vela-core/config-templates/trigger-kinds.cue` @ 9aeec8d37:

```cue
metadata: {
	name:        "vela-core-trigger-kinds"
	alias:       "Application Trigger Kinds"
	description: "The kinds an Application's resource-watcher triggers may watch."
	scope:       "system"
	sensitive:   false
}
template: parameter: kinds: [...{apiVersion: string, kind: string}]
```

`apptrigger.KindsIn` (`pkg/apptrigger/settings.go`) is the one reading, shared by admission and the controller:

| Configs of the template in | Effect |
|---|---|
| `vela-system`, none | the defaults: `v1/Secret`, `v1/ConfigMap`, `config.oam.dev/v1alpha1/Config`, `core.oam.dev/v1beta1/Application` |
| `vela-system`, some | the union of their `kinds`, replacing the defaults |
| the Application's namespace | the union of its own Configs, intersected with the above: they narrow, never widen |

A Config counts when `templateRef.name` is `vela-core-trigger-kinds` and `templateRef.namespace` is empty or
`vela-system`, and it is not being deleted. One whose properties do not parse lists nothing, so it narrows. With no
Config kind served, the defaults hold. Properties are read straight from the Config CR, not an output object.

### Events on the Application

From `appTriggers.firing`, once per firing the engine records:

| Reason | Type | Message |
|---|---|---|
| `TriggerFired` | Normal | `trigger <name> fired` |
| `TriggerFailed` | Warning | `trigger <name>: <error>` |
| `TriggerDropped` | Normal | `trigger <name> dropped an event: <why>` |

### Messages

Admission returns `field.ErrorList` entries rendered as `<path>: <type>: <message>`. Exact messages:

| Where | Message |
|---|---|
| gate off (warning, admitted) | `spec.triggers: the EnableApplicationTriggers feature gate is off, so no trigger runs` |
| `spec.triggers[i].name` | `Duplicate value: "<name>"` |
| `...source.properties.kind` | `a trigger in this namespace may watch <kinds> only; Configs of the vela-core-trigger-kinds ConfigTemplate set them` (kinds as `v1/Secret, v1/ConfigMap, ...`) |
| same, none allowed | `no kind may be watched by a trigger in this namespace; Configs of the vela-core-trigger-kinds ConfigTemplate set them` |
| `...source.properties.namespace` | `a trigger watches the Application's own namespace only` |
| `...source.properties.clusters` | `Forbidden: a trigger watches the hub only` |
| `...source` (definition) | `no TriggerDefinition <type> in vela-system`, `TriggerDefinition <type> has no main.cue`, `the TriggerDefinition CRD is not installed`, `TriggerDefinition <type> must declare one of watch, poll or schedule`, `TriggerDefinition <type>: watch: the namespace is the Application's or vela-system, not <ns>`, `interval <d> is below the minimum, 1m0s`, `properties: <field> is required`, `properties: <field>: <cue message>` |
| `...action.properties.step` | `Required value: restart-step needs a step`; `the workflow has no step "<step>"` |
| `...action.properties.component` | `the Application has no component "<name>"` |
| `...action.type` | `rollback returns to an earlier publishVersion: set app.oam.dev/publishVersion first`; `update-revision changes app.oam.dev/publishVersion: set app.oam.dev/publishVersion first`; `no ActionDefinition <type> in vela-system`; `the ActionDefinition CRD is not installed`; DNS-1123 messages |
| `...action.type` (permissions) | `Forbidden: user "<user>" cannot get ActionDefinition "<type>" in namespace "vela-system"` |
| `...action.properties` | `must be an object`; the closed `parameter`'s CUE error, such as `field not allowed` |
| `...concurrency` | `rollback runs one at a time: use Forbid` |
| `spec.<surface>` read | `the application has no trigger named "<name>"`; `trigger "<name>" has a <type> source, which records nothing to read; a TriggerDefinition's output does`; `a <type> trigger records <fields>`; `read a field of one trigger, such as triggers.<name>.version` |
| `...source.properties` | `a trigger's properties are resolved before it runs, so they cannot read triggers`; `trigger <name> reads a source that waits on it (<a -> b -> a>), so neither would ever resolve` |

Runtime messages in `status.triggers[].message` or `history[].message`:

| Message | When |
|---|---|
| `waiting for its properties to resolve` / `waiting for its properties to resolve: <err>` | expressions in source properties not answered yet |
| `the last poll failed: <err>` | a poll errored |
| `registry "<r>" does not grant namespace "<ns>": add it to the registry's namespaces` | registry grant missing |
| `cannot watch <resource> in cluster <c>: <err>` | the watch's list or watch call is refused, such as RBAC |
| `the last firing was still running` | `Forbid` drop |
| `cooling down until <RFC3339>` | cooldown drop |
| `the Application was deleted and made again since the trigger was synced` | UID changed |
| `<type> is not available in this controller` | a workflow action with no operator wired |
| `vela/application runs in a trigger's action only`, `vela/kube runs in a trigger's action only` | a package called outside an action |
| `a trigger's action reaches the Application's own namespace (<ns>) only, not <other>`; `... and <Kind> is cluster-scoped`; `a trigger's action reaches the hub only, not cluster <c>` | an action's `vela/kube` call out of bounds |
| `the Application has no app.oam.dev/publishVersion to update`; `app.oam.dev/publishVersion "<v>" is not an integer to add one to: give the trigger a version`; `version rendered empty for this event` | `update-revision` |
| `component "<c>" runs no Deployment, StatefulSet or DaemonSet in the current revision`; `restart <Kind> <name> in cluster <c>: <err>` | `restart-component` |
| `the workflow has not run yet` | `restart-step` before any run |

## Flows

### Embedding and start

`Setup` in the Application controller builds `appTriggers` when the gate is on, and adds two Runnables to the manager:
the engine and the status writer. Both say `NeedLeaderElection() true`, so they run on the leader only, beside the
reconciler. Under sharding each shard's controller has its own engine and runs only the Applications it reconciles,
since the hook sits after `matchControllerRequirement`.

```mermaid
sequenceDiagram
  participant M as manager
  participant S as Setup
  participant T as appTriggers
  participant E as engine
  S->>T: newAppTriggers(mgr, recorder) when EnableApplicationTriggers
  T->>T: dynamic client, uncached client "direct", DefaultSettings, DefinitionSources{direct}
  T->>T: register RegistryLister (crate.ResolveRegistry over direct)
  T->>E: engine.New(Clients, OnChange: markPending, OnFiring: firing)
  T->>M: mgr.Add(engine), mgr.Add(appTriggers)
  M-->>E: Start on leader election
  M-->>T: Start (1s ticker) on leader election
```

`pkg/controller/core.oam.dev/v1beta1/application/triggers.go` @ 9aeec8d37:

```go
direct, err := client.New(mgr.GetConfig(), client.Options{Scheme: mgr.GetScheme(), Mapper: mapper})
t.direct = direct
t.settings.Sources = apptrigger.DefinitionSources{Client: direct}
registry.RegisterAs[cuexregistry.Lister](apptrigger.RegistryLister{
	Registries: func(ctx context.Context, name string) (component.Registry, error) {
		return crate.ResolveRegistry(ctx, crate.NewStore(direct), name)
	},
	Crates: crateservice.NewService(crate.NewStore(direct)).ListVersions,
})
t.engine, err = engine.New(engine.Options{
	Clients:  func(context.Context, string) (dynamic.Interface, meta.RESTMapper, error) { return cli, mapper, nil },
	OnChange: t.markPending,
	OnFiring: t.firing,
})
```

The definitions and registries are read through `direct`, an uncached client: the manager's cache would watch every
ConfigMap and Secret to read the few a registry is stored in. The workflow operator for suspend, resume, terminate,
restart-step and rollback lives in `pkg/workflow/operation`, which imports the controller package, so the binary wires
it: `cmd/core/app/triggers.go` sets `application.NewTriggerOperator = operation.NewTriggerOperator` in `init()`.

Engine defaults vela-core takes (kube-trigger `pkg/engine/types.go` at e1578c5): 4 dispatch workers (one trigger's
events are filtered in order by one of them), 4 action workers, queue 1000, 10 QPS per worker, 60s action timeout, no
retries, a missing kind retried every 30s, Secret values held as hashes, watches cluster-wide (one informer per kind).

### A reconcile

```mermaid
sequenceDiagram
  participant R as Reconcile
  participant T as appTriggers
  participant E as engine
  R->>R: Get app; IsPaused? return
  R->>R: matchControllerRequirement? else T.remove, return
  alt deletionTimestamp set
    R->>T: remove(key)
  else
    R->>T: sync(app)
    T->>T: KindsIn(namespace) via cache (10s timeout); error: log, keep running triggers
    T->>T: Build(app, settings, newAction, resolutions)
    T->>E: Sync(owner, built triggers)
    T->>T: Status(app, engine.Status, built); changed: markPending
    R->>R: ctx = WithTriggerScope(ctx, Scope(app)) if any triggers
  end
  R->>R: generateAppFile, source cache store
  R->>T: resolve(app, appfile) if triggers; changed: sync(app) again
  R->>R: policies, render, workflow (all read the scope)
```

`apptrigger.Build` (`pkg/apptrigger/apptrigger.go`) walks `spec.triggers` in order and, per trigger:

1. A name seen before is refused (`field.Duplicate`).
2. If the trigger has a resolution that is still waiting, only its action is checked; it is recorded as waiting and left
   out of the engine.
3. A resolved trigger takes its resolved properties in place of the written ones.
4. The source is built: `resource-watcher` and `cronjob` by `engine.ParseSource`; anything else by
   `Settings.Sources.Source`, which reads the TriggerDefinition.
5. A resource source must be an allowed kind, in the Application's namespace (or, for a TriggerDefinition with a Shaper,
   `vela-system`), with no `clusters`. An empty namespace becomes the Application's.
6. The action is checked (`checkAction`) and made (`NewDefinitionAction`).
7. Defaults: debounce 10s for a resource source; for `rollback`, `Forbid` (refusing `Allow`) and a 10m cooldown.
8. `engine.Check(t)` runs the engine's own validation (filter compiles, schedule parses).
9. A suspended trigger is checked and left out of the engine.

The engine's `Sync` diffs against what the owner had. A trigger whose `Source` is deep-equal keeps its watch, poll or
schedule and takes the new filter and action in place; a changed source stops the old one and starts a new one. A new
trigger starts from `Recorded`, the status the Application last wrote. Removing an Application, it going terminating,
or another controller taking it calls `engine.Remove`, and with its last subscriber gone an informer or poll stops.

### Trigger properties reading `$(source...)` and `$(context...)`

A trigger's source properties are a new expression surface, `trigger` (`sources.SurfaceTrigger`,
`propexpr.TriggerContext`: `#AppIdentity` and `#ClusterIdentity`, the hub, so cache keys match a component's). Roots:
`context` and `source`, not `triggers`. The surface is consumable, so a SourceDefinition's `consumableFrom` may name it.

```mermaid
stateDiagram-v2
  [*] --> Waiting: properties hold $( ), no resolution yet
  Waiting --> Running: resolve() answers them after generateAppFile
  Running --> Running: same answer, nothing changes
  Running --> Restarted: answer changes (new target, new baseline)
  Restarted --> Running
  Running --> Running: a source fails, the last properties are kept
  Running --> Waiting: the written properties change
  Waiting --> Refused: reads triggers, or a read loop
```

- At the start of a reconcile, `sync` builds from the last resolution held in memory per Application
  (`appTriggers.resolved`). A trigger with none, or whose written properties no longer match the resolution's `For`,
  waits with `waiting for its properties to resolve` and keeps its previous `observed`.
- Once the appfile exists, `resolve` answers each trigger through `sources.ResolveSourceExpressions` on a basic context
  from the appfile, the same resolver a render uses, then syncs again if anything changed.
- A source that fails while the trigger already runs on the same written properties keeps the last resolution, so the
  trigger keeps its baseline and still fires on the next change.
- Admission plans the blobs like any other surface (undeclared source, bad field), skips target typing (the trigger's own
  parse checks the resolved value at reconcile), and leaves the source of such a trigger unchecked: it is checked once
  resolved.

`pkg/controller/core.oam.dev/v1beta1/application/triggers.go` @ 9aeec8d37:

```go
res := resolveTrigger(ctx, af, at, refused[at.Name])
// A source that fails for a while leaves a running trigger as it was,
// so it keeps what it found and fires on the next change.
if prev, ok := had[at.Name]; ok && res.Waiting != "" && refused[at.Name] == "" &&
	prev.Properties != nil && bytes.Equal(prev.For, res.For) {
	res = prev
}
```

Resolving before `sync` was rejected (no appfile yet), and so was moving `sync` after the parse: a policy waiting on a
trigger's first poll fails the parse, so the trigger would never start.

### Cycle refusal

`apptrigger.ValidateSourceReads` (`pkg/apptrigger/resolve.go`), run by admission and again by the controller
(`RefusedSourceReads`) for an Application stored without admission. For each trigger it walks the sources its
properties read, breadth first through chained sources, and collects the `triggers.<name>` those sources read. A cycle
from a trigger back to itself is refused with the path.

```go
for _, at := range app.Spec.Triggers {
	seen := map[string]bool{}
	queue := names("source", at.Source.Properties)
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		if seen[s] {
			continue
		}
		seen[s] = true
		queue = append(queue, names("source", sourceProps[s])...)
		waitsOn[at.Name] = append(waitsOn[at.Name], names("triggers", sourceProps[s])...)
	}
}
```

### An action's run

```mermaid
sequenceDiagram
  participant E as engine executor
  participant D as DefinitionAction
  participant K as API server
  participant C as ActionCompiler
  E->>D: Run(ev)
  D->>K: Get Application (direct, as the controller); UID must match
  D->>K: LoadAction(type) from vela-system, every firing
  D->>D: render action.properties with $( ) over ev.Context
  D->>C: compile template + parameter + context, providers off: check closed parameter
  D->>D: DropUnboundIdentity(app); ctx = ContextWithUserInfo(app) + actionScope
  D->>C: compile with providers on
  C->>K: vela/kube calls: hub, own namespace, as the Application
  C->>K: vela/application calls: as the controller, on this Application only
```

`pkg/apptrigger/definition_action.go` @ 9aeec8d37:

```go
template, err := LoadAction(ctx, a.client, a.typ)
props, err := a.properties.Eval(ctx, ev.Context)
event := maps.Clone(ev.Context)
event["appName"], event["namespace"] = app.Name, app.Namespace
// Declared, so both are filled into the built value rather than exported to
// CUE text and parsed back.
template += "\nparameter: _\ncontext: _\n"
opts := []cuex.CompileOption{cuex.WithData("parameter", props), cuex.WithData("context", event)}
if err := checkParameter(ctx, template, opts...); err != nil {
	return err
}
stamp, _ := ev.Context["timestamp"].(string)
auth.DropUnboundIdentity(app)
ctx = withActionScope(auth.ContextWithUserInfo(ctx, app), actionScope{client: a.client, namespace: app.Namespace,
	owner: ev.Owner, ops: a.ops, timestamp: stamp})
v, err := ActionCompiler.Get().CompileStringWithOptions(ctx, template, opts...)
```

| Concern | Rule |
|---|---|
| Which definitions | ActionDefinitions in `vela-system` only, by `action.type` |
| When read | at every firing: a changed template applies from the next event; no cache, no watch |
| Template's `context` | the engine's event context (`sourceType`, `event`, `data`, `timestamp`, `changed` and `old` for an update, `output`) plus `appName` and `namespace` |
| Identity | `vela/kube` calls go through the uncached client with the Application's identity on the context (`auth.ContextWithUserInfo`), so under authentication they run as its recorded user; with authentication off they run as the controller, still bounded |
| Namespace bound | `vela/kube` (`#Apply`, `#Get`, `#List`, `#Patch`) reaches the hub only, namespaced kinds only, the Application's namespace only; an empty namespace becomes it |
| `#Apply` | server-side apply, field owner `vela-trigger`, `ForceOwnership` |
| `#List` | at most 1000 objects, else `more than 1000 <Kind> objects: narrow it with matchingLabels` |
| `vela/application` | acts on the firing Application only, as the controller (`request.WithUser(ctx, nil)`), as `vela workflow` does, since a rollback writes revisions and trackers the Application's identity may not reach |
| Other packages | `vela/notify`, guarded `vela/http`, `base64`, `ext`, `util`, plus the `Package`s in `vela-system`, loaded with the workflow compiler's rules (`velacuex.LoadExternalPackages`: no Tenant Package, no shadowing a built-in, provider calls through the outbound HTTP guard). A Package's provider is called by vela-core, so the namespace bound holds for `vela/kube` only |

`vela/application`'s calls map to Go actions in `pkg/apptrigger` (`action_application.go`):

| Call | Go | Writes |
|---|---|---|
| `#RestartWorkflow` | `RestartWorkflow` | merge patch of `status.workflowRestartScheduledAt: now` with `metadata.uid` as a precondition; metadata untouched |
| `#UpdateRevision` | `UpdateRevision` | `app.oam.dev/publishVersion`, optimistic lock, retried on conflict; equal version writes nothing |
| `#RestartComponent` | `RestartComponent` | `kubectl.kubernetes.io/restartedAt` on the component's Deployments, StatefulSets, DaemonSets from the current ResourceTracker, every cluster, as the Application |
| `#PauseReconciliation`, `#ResumeReconciliation` | `Reconciliation` / `SetPaused` | `controller.core.oam.dev/pause`, optimistic lock |
| `#Suspend`, `#Resume`, `#Terminate`, `#RestartStep`, `#Rollback` | `WorkflowAction` over `operation.TriggerOperator` | what `vela workflow` writes; nothing when there is nothing to act on (suspend a finished workflow) |

### A TriggerDefinition's run

`apptrigger.DefinitionSources.Source` reads the template from `vela-system` and compiles it with the properties as
`parameter`, `context: {appName, namespace, ...}`, and provider calls off, so it runs in admission too. It reads exactly
one of three declarations:

| Declares | Becomes | Per event |
|---|---|---|
| `watch: {apiVersion, kind, name?, namespace?, matchingLabels?, events?, changes?}` | an engine `ResourceSource`, under the same kinds and namespace rules; `vela-system` allowed only here, and then the object is hidden (`Shaped.Hide`) | the template (a `templateRun`, the engine's `Shaper`) runs with the event in `context`; `fire` (default true) passes it to the filter, `output` becomes `context.output` and `observed` either way |
| `poll: {interval?}` | an engine `PollSource`, interval default 5m, at least 1m | the template runs; its `output` is the poll's result; a change fires, the first records without firing |
| `schedule: {schedule, timeZone?}` | an engine cron entry | as for watch |

Runs are scoped (`templateRun.scope`): `cuexregistry.WithNamespace`, `velaconfig.WithConsumerNamespace`, under
authentication `velaconfig.WithConsumerUser` with the Application's user, and the same `actionScope` bound for `vela/kube`
(`#Get`, `#List` only). A poll is shared by key: type, namespace, properties (sorted JSON) and, under authentication, the
user and sorted groups, since what a template may read depends on all four. The template is built once per trigger and
each event filled into it (`FillPath("context", ...)`), and rebuilt when the definition's text changes or every 1000
events (`rebuildEvery`), since a CUE context keeps every field name it sees. `TriggerPackages()` is: `vela/kube` (reads),
`vela/registry`, `vela/config`, guarded `vela/http`, `vela/semver`, `vela/prometheus`, `vela/cluster`, `base64`, `ext`,
`util`, plus the `vela-system` Packages. Their catalogue is the definitions part's.

`Schema(typ)` compiles the template with `context: _` and `parameter: _` and lists the fields of `schema`, so admission
can check reads.

### Status writer

`sync` and the engine's `OnChange` mark an Application pending. Every second (`statusFlushInterval`) the writer drains
the set and, per Application: gets it from the cache, re-reads the kinds, builds again, merges with the engine's status,
and if `status.triggers` differs, merge-patches the status subresource with `{"status":{"triggers":[...]}}` alone. So a
firing never waits for a reconcile, and an Application's status is written for triggers at most once a second.

`applicationUpdateNeedsReconcile` copies `Status.Triggers` from the old object before comparing, so these writes do not
enqueue a reconcile.

### Paused Applications

`Reconcile` returns at `ctrlrec.IsPaused(app)` before the trigger hook. So:

- triggers already in the engine keep firing, and their actions run (a `resume-reconciliation` schedule can let a paused
  Application go again);
- the status writer still patches `status.triggers`, since it never checks the label, and each firing is an Event;
- an edit to `spec.triggers` is not synced until the Application is resumed;
- a paused Application's triggers are not in a new engine: after a vela-core restart or leader handover nothing syncs
  them until it is resumed by hand. Open, below.

### History and restart

`Build` hands each trigger `Recorded`, read from the Application's stored `status.triggers` (`recordedStatus`):
`lastFired`, `lastResult`, `observed` and `history`, and `message` as `LastError` only when the last result was
`Failed` or `Dropped`. The engine starts the trigger from it, so after a restart or handover the history stays, a
cooldown runs from the recorded firing, and a poll compares its first result with the recorded `observed`, so a version
published while nothing ran fires. A watch has no such record: an object changed while no engine ran never fires.

### Reading `$(triggers...)` on every surface

```mermaid
flowchart TD
  S[status.triggers observed] -->|apptrigger.Scope| C[reconcile ctx: WithTriggerScope]
  C -->|evalWhatIsKnown| P1[built-in and app-scoped policies]
  C -->|resolver triggerReadsFor| P2[rendered policies, chained sources]
  C -->|StepExpressions resolver| W[workflow steps, sub-steps]
  C -->|withTriggerScope per component| R[component and trait renders]
  R -->|readsTriggers: WithTriggerReader| D[applied on every run]
```

- `Scope(app)` maps every trigger name to its `observed` object, or `nil` before its first find. It is never nil for an
  Application with triggers, so "no such trigger" is told apart from "no scope handed".
- The scope goes on the reconcile's context right after `sync`, so every surface of one reconcile reads the same values;
  a workflow run spanning reconciles reads each reconcile's values as it goes.
- `AnswerTriggerReads`: unknown name is an error (`the Application has no trigger named "<n>"`); a `nil` entry, or a
  field missing from it, is `ComponentReadNotReady` (`waiting for trigger <n> to find something`), so a component waits.
  No scope at all is `triggers are read only while the controller reconciles an Application with triggers`.
- Built-in and Application-scoped policies are read in `evalWhatIsKnown`: without a scope (dry run) the read is left as
  written; with one, a trigger that has found nothing fails the parse until its first poll.

**A component that reads a trigger is applied on every run.** `readsTriggers(comp)` is true when the component or its
traits read `triggers`, or any policy reads `triggers`, or the component reads a source while any of the Application's
sources reads `triggers`. Such a render is marked `WithTriggerReader`; `componentReadsRequestRedispatch` then sends it to
apply on every workflow run, and an explicit `deploy` step's health check (`deployHealthCheck`) returns not-healthy for
it so it is applied rather than skipped. An unchanged render is not rewritten, since its render hash matches. Only
readers get the scope in their render; the rest are skipped while healthy and unchanged as before.

`pkg/controller/core.oam.dev/v1beta1/application/generator.go` @ 9aeec8d37:

```go
h.renderAsRequester(ctx, wl)
if applyReaders && sources.ReadsTriggers(wl.Ctx.GetCtx()) {
	return false, nil, nil, nil, nil
}
```

### Admission, in order

The Application webhook (`pkg/webhook/core.oam.dev/v1beta1/application/validation.go`) runs, for create and update:

```mermaid
flowchart TD
  A[ValidateAnnotations] --> B["ValidateDefinitionPermissions (gate ValidateDefinitionPermissions): get on each ActionDefinition"]
  B -->|Forbidden| Z[return only the refusals]
  B --> C[ValidateInstallers]
  C --> D["validateContent: ... validateSources: expression plan incl. trigger surface; ValidateReads; ValidateSourceReads"]
  D --> E["... ValidateWorkflow, names, traits ..."]
  E --> F["ValidateTriggers: gate, KindsIn, Build, CheckDefinition per trigger"]
  F --> G[validateRendering]
```

1. **Permissions** (only with `ValidateDefinitionPermissions` on): a SubjectAccessReview per trigger for `get` on
   `actiondefinitions.core.oam.dev/<type>` in `vela-system` as the requester. A refusal returns only the refusals.
2. **Expressions** (in `validateSources`, with expressions enabled for the Application): each trigger's source
   properties are planned on the `trigger` surface; then `ValidateReads` checks every `triggers.<name>.<field>` read in
   components and traits, sources, policies and workflow steps and sub-steps against the trigger list and each
   TriggerDefinition's `schema`; then `ValidateSourceReads` refuses `triggers` in trigger properties and read loops.
3. **Triggers** (`ValidateTriggers`, last in `validateContent`): with the gate off, a warning and nothing else. Otherwise
   `KindsIn` for the namespace (a read error is an internal error), `Build` with the definition sources and a no-op
   action, and for every trigger not already refused `CheckDefinition`: the ActionDefinition exists and, unless the
   properties hold an expression, its closed `parameter` takes them (compiled with providers off, `context` left open).
   Triggers whose source properties hold an expression skip the source check ("resolved at reconcile").

On update, problems already in the stored Application pass when the spec is unchanged (the existing ratchet).

## Rules that are easy to get wrong

| Rule | Why |
|---|---|
| `restart-workflow` writes `status.workflowRestartScheduledAt`, never the `app.oam.dev/restart-workflow` annotation | metadata stays as GitOps wrote it, and a user's own restart annotation is never clobbered; a recurring one keeps its schedule |
| Every write an action makes checks the Application's UID against the trigger's owner | an Application deleted and made again under the same name must not be acted on by the old one's trigger |
| A workflow action reads the Application again and retries on a conflict | a trigger on the Application's own events fires while the controller is still writing it |
| `restart-component` patches workloads as the Application, not the controller | with authentication on, vela-core may only read workloads; the Application's identity writes them, as it does when it applies |
| `restart-component` stamps the firing event's timestamp, not now | a retry after one cluster failed writes what the others already have, and rolls them no further |
| `run-workflowrun` names its run `<workflow>-<event time digits>` | a retry applies the same run |
| Trigger and action properties are decoded with `k8s.io/apimachinery/pkg/util/json` | whole numbers stay int64, so an `int` parameter takes `3`; `encoding/json` made it a float CUE refused |
| `observed` is the output as written, decoded from CUE and stored as an object | a list (component-event's components) printed as Go text could not be read back by `$(triggers...)` or on restart |
| Status keeps one `message`; on restart it becomes the last error only after `Failed` or `Dropped` | otherwise a waiting message would be replayed as an error |
| History, cooldown and `observed` are handed back to the engine from stored status | a vela-core restart must not forget the last firings or let a rollback fire again inside its cooldown |
| A package added to a compiler (`vela/semver` in the workload and workflow compilers) is added to every pinned provider list, `vela def test`'s included (`pkg/definition/cuetest/{apppolicies,mock}_test.go`) | the package-set tests pin each compiler's list on purpose, so a package cannot arrive unnoticed |
| A component reading a trigger, directly, through a source or beside a policy that does, is applied on every run, and the deploy step's health check sends it to apply | an explicit `deploy` step skips a healthy, tracked component before redispatch is ever decided, so the new tag never rendered |
| The engine's informer transform is idempotent (hashing a hash returns it) | on a real API server the transform ran twice, so a label change read as a data change (kube-trigger 6c7f0ab) |
| A debounced burst runs the Shaper on each event, not only the last | a Config's status write ate its spec change (kube-trigger e540ecd) |
| A refused list or watch is the trigger's `message` until a list or watch succeeds | a refused watch was silent (kube-trigger 2504968, 41c5ca8) |
| The built-in source names win; a TriggerDefinition named `resource-watcher` or `cronjob` is never read | no webhook guards TriggerDefinitions, so a shipped-definitions test refuses such names |
| An Application with no workflow of its own takes any step name | its steps come from policies, which only the controller knows |
| A TriggerDefinition may watch `vela-system`; a `resource-watcher` may not | the objects there are KubeVela's own, so the Application's filter and action see only the definition's output |
| A watch of an allowed kind still needs vela-core's RBAC | the kinds Config says what may be watched; the ClusterRole says what can be |

## Interfaces

| With | Seam | Rule |
|---|---|---|
| kube-trigger engine (`pkg/engine`) | `engine.New`, `Sync(owner, triggers)`, `Remove`, `Status`, `Check`, `Evaluate`, `Options.OnChange`/`OnFiring`, `Trigger.Recorded`, `Shaper` | the engine knows nothing of Applications; vela-core is the only writer of status |
| kube-trigger `pkg/definition` | `LoadAction`, `LoadTrigger`, `Namespace = "vela-system"`, `api/core/v1alpha1` types and CRDs | both kinds read from `vela-system` only |
| KEP-2.16 sources | `ResolveSourceExpressions` on the `trigger` surface; `triggers` root offered to sources | trigger properties may read sources; sources may read triggers; no loop |
| KEP-2.15 operations | none yet | actions become Operations in a follow-up once #7610 merges; the shipped actions stay as shorthand |
| KEP-2.37 access | the Application's identity for actions and template Config reads | spokes, when built, go through cluster-gateway as the project |
| `vela workflow` operator | `operation.TriggerOperator` via `application.NewTriggerOperator` | the same operations a person runs |
| Addon and crate registries | `component.Registry.Namespaces`, `CheckUsableFrom` | a registry is usable from a namespace only if granted |
| Cluster metrics manager | `multicluster.ClustersHealth`, `vela/cluster.#Health` | in-memory record, restarts with vela-core |

## Dependencies

| Repo | Version | How |
|---|---|---|
| kube-trigger | fork `feat/trigger-definitions` at e1578c5, stacked on kubevela/kube-trigger#96 (`feat/engine`) | `replace` in a `Chore:` pin commit, never merged |
| kubevela/pkg | fork `feat/semver` at 44e91e2 (`vela/semver`) | `replace` in a `Chore:` pin commit, never merged |

`go.mod` @ 9aeec8d37:

```
	github.com/kubevela/kube-trigger v0.1.2-0.20261009024712-394932042ab6
```

```
replace github.com/kubevela/kube-trigger => github.com/briankane/kube-trigger v0.0.0-20261224075101-e1578c551de7

replace github.com/kubevela/pkg => github.com/briankane/pkg v0.0.0-20261223213629-44e91e2f3301
```

Both swap for upstream versions once those merge. `pkg/utils/common` adds `triggerv1alpha1.AddToScheme(Scheme)`.

## Files

| Path | What |
|---|---|
| `apis/core.oam.dev/v1beta1/application_trigger_types.go` | `ApplicationTrigger`, source, action |
| `apis/core.oam.dev/v1beta1/application_types.go` | `spec.triggers` |
| `apis/core.oam.dev/common/types.go` | `status.triggers`, `ApplicationTriggerStatus`, `ApplicationTriggerFiring` |
| `charts/vela-core/crds/*` | Applications and revisions regenerated; ActionDefinition and TriggerDefinition CRDs copied |
| `makefiles/dependency.mk` | `sync-crds` copies the two CRDs from the kube-trigger module |
| `charts/vela-core/values.yaml`, `README.md`, `templates/kubevela-controller.yaml` | `featureGates.enableApplicationTriggers` and its flag |
| `charts/vela-core/config-templates/trigger-kinds.cue`, `templates/trigger-kinds-config.yaml` | the kinds ConfigTemplate |
| `pkg/features/controller_features.go` | `EnableApplicationTriggers` |
| `pkg/apptrigger/apptrigger.go` | `Build`, `Status`, `Scope`, `checkAction`, `RestartWorkflow`, `Reconciliation`, `SetPaused`, `SetSuspended`, `recordedStatus` |
| `pkg/apptrigger/settings.go` | `KindsIn`, `vela-core-trigger-kinds` |
| `pkg/apptrigger/resolve.go` | `Resolution`, `ValidateSourceReads`, loops |
| `pkg/apptrigger/reads.go` | `ValidateReads` against schemas |
| `pkg/apptrigger/definition_action.go` | `DefinitionAction`, `CheckDefinition`, property decoding |
| `pkg/apptrigger/action_packages.go`, `action_kube.cue` | `ActionCompiler`, the action's `vela/kube`, `actionScope` |
| `pkg/apptrigger/action_application.go`, `.cue` | `vela/application` |
| `pkg/apptrigger/action_notify.go`, `.cue` | `vela/notify` |
| `pkg/apptrigger/workflow.go` | `WorkflowAction`, `WorkflowOperator`, `workflowHasStep`, rollback cooldown |
| `pkg/apptrigger/update_revision.go`, `restart_component.go` | those actions |
| `pkg/apptrigger/trigger_definition.go`, `trigger_kube.cue` | `DefinitionSources`, `TriggerCompiler`, `templateRun`, `pollTarget` |
| `pkg/apptrigger/registry_lister.go` | registry listings with the namespace grant |
| `pkg/apptrigger/preview.go` | what an action would do, for `vela def test` |
| `pkg/controller/.../application/triggers.go` | `appTriggers`: engine, sync, resolve, status writer, Events |
| `pkg/controller/.../application/application_controller.go` | the hooks, `Setup`, update predicate |
| `pkg/controller/.../application/component_reads.go`, `apply.go`, `generator.go`, `dispatcher.go` | trigger scope on renders, readers applied every run, deploy health check |
| `cmd/core/app/triggers.go` | wires `NewTriggerOperator` |
| `pkg/workflow/operation/trigger.go` | `TriggerOperator` |
| `pkg/sources/source_trigger_reads.go` | scope and reader on the Go context, `AnswerTriggerReads` |
| `pkg/sources/source_surfaces.go`, `source_resolver.go`, `source_engine.go`, `source_expressions.go`, `source_workflow_steps.go`, `component_read.go` | the `trigger` surface, the `triggers` root everywhere else, `RootReads`, `TriggerReads` |
| `pkg/definition/propexpr/{roots.go,context.cue,context.go,optional.go}` | `TriggersIdent`, `TriggerContext` |
| `pkg/appfile/parser.go` | `evalWhatIsKnown` reads `triggers` in policies |
| `pkg/webhook/.../application/validation*.go` | `ValidateTriggers`, `validateTriggerPermissions`, trigger blobs planned |
| `pkg/registry/component/registry.go`, `references/cli/addon-registry.go` | `Namespaces`, `UsableFrom`, `--namespaces` |
| `pkg/cue/cuex/compiler.go`, `pkg/workflow/providers/compiler.go` | `LoadExternalPackages` exported; `vela/semver` in both compilers |
| `pkg/cue/cuex/providers/{prometheus,clusterhealth,registry}`, `pkg/multicluster/cluster_health.go` | packages trigger templates use |
| `vela-templates/definitions/{actions,triggers}/*.yaml`, `vela-templates/gen_definitions.sh` | shipped definitions, copied as `charts/vela-core/definitions/{action,trigger}-<name>.yaml` |
| `pkg/definition/cuetest/*` | `test.#Trigger` for `vela def test` |

**Build order**, each step testable alone:

1. Pin the engine; API types, deepcopy, CRDs; gate and chart value.
2. `pkg/apptrigger`: `Build`, `Status`, `KindsIn`, `RestartWorkflow`; `appTriggers` with engine, sync and status
   writer; controller hooks and update predicate; `ValidateTriggers`.
3. Workflow actions and `update-revision`, with `TriggerOperator` and its wiring; history, Events, `Recorded`.
4. ActionDefinitions: `DefinitionAction`, `ActionCompiler`, `vela/kube` and `vela/application`, the shipped actions,
   permissions check.
5. TriggerDefinitions: `DefinitionSources`, `TriggerCompiler`, registry grants and listings, shipped triggers.
6. `$(triggers...)`: scope, `triggers` root on every surface, readers applied every run, `ValidateReads`.
7. The `trigger` surface, `resolve`, `ValidateSourceReads`.
8. `test.#Trigger`.

## Tests

| File | Covers |
|---|---|
| `pkg/apptrigger/apptrigger_test.go` | a watch pinned to the Application; refusals (kind, namespace, clusters, bad filter); twice-used name; suspended checked not run; status in spec order with history; `restart-workflow` writes status, not metadata; pause and resume; `update-revision` (integer bump, event version, literal and mixed, empty refused, non-integer refused, recreated Application refused); `Recorded` handed back; message as error only after failure |
| `pkg/apptrigger/workflow_test.go` | step rules; rollback is Forbid with a cooldown; operates on the stored Application; retries a conflict on a fresh read |
| `pkg/apptrigger/definition_action_test.go` | runs with the event; applies, gets, lists; held to the namespace, namespaced kinds, the hub (table above); runs as the Application under authentication; a whole number meets `int`; `CheckDefinition`; the action package set is deliberate |
| `pkg/apptrigger/action_packages_test.go` | only `vela-system` Packages are imported |
| `pkg/apptrigger/restart_component_test.go` | stamps its workloads; refuses no component or no workload; stamps the event's time; patches as the Application |
| `pkg/apptrigger/resolve_test.go` | waits until properties resolve; runs on resolved ones; a resolution of other properties is not used; a waiting trigger keeps `observed`; `ValidateSourceReads` |
| `pkg/apptrigger/settings_test.go` | `KindsIn` union and narrowing; the refusal names the ConfigTemplate |
| `pkg/apptrigger/trigger_definition_test.go` | building definition sources; shipped triggers in the chart; polls (Helm, git, crate, addon, metric); template reads as the user; `observed` keeps its shape; `ValidateReads` on every surface; only a definition watches `vela-system`; each shipped trigger's events |
| `pkg/apptrigger/shipped_definitions_test.go` | each shipped action exists and calls what it says; closed parameters refuse the rest |
| `pkg/controller/.../triggers_events_test.go` | each firing is an Event with the right reason and type |
| `pkg/controller/.../triggers_resolve_test.go` | resolutions held, kept on a failing source, reset on changed properties |
| `pkg/controller/.../dispatcher_redispatch_test.go` | trigger readers request redispatch; the scope goes only to a reader |
| `pkg/sources/source_trigger_reads_test.go` | reads resolve; nothing found waits; a missing field waits; an unknown trigger is refused; every surface but `trigger` reads `triggers`; scope carried across contexts |
| `pkg/sources/source_workflow_steps_test.go` (`TestAStepReadsTriggers`), `pkg/appfile/parser_test.go` (`TestPolicyExpressionsReadTriggers`) | steps and policies read triggers |
| `pkg/webhook/.../validation_trigger_definitions_test.go` | the ActionDefinition is checked when the Application is written; get permission needed |
| `pkg/webhook/.../validation_trigger_reads_test.go` | trigger properties read sources; need expressions enabled |
| `pkg/workflow/operation/trigger_test.go` | leaves a finished workflow; terminates, resumes a step, suspends |
| `pkg/registry/component/grant_test.go` | no grant is `vela-system` only; named or `*`; stored with the registry |
| `pkg/definition/cuetest/triggers_test.go` | trigger cases pass, a wrong expectation fails, a refused case fails at load |

### Live scenario

A k3d cluster, the chart from this branch, image built from `cmd/core/main.go` for the node's arch. It proves, on a real
API server: the allowlist and its ConfigTemplate, one shared watch, the filter on changed data, history and Events,
schedules, `update-revision`, workflow actions, registry polls with grants, `$(triggers...)` on every surface and
source-driven trigger properties. Last full run of the original harness: 26/26; the broader shipped-definitions run on
9aeec8d37 with authentication on: 92 ok (its one FAIL was the script expecting 20 TriggerDefinitions, 19 is right).
Manifests below use the API as it stands at 9aeec8d37 (`app-event` replaces the removed `application` source; `step` and
`version` are action properties).

**Up.**

```bash
k3d cluster create kt-e2e --no-lb --k3s-arg '--disable=traefik@server:0' --wait
k3d image import -c kt-e2e kt-e2e/vela-core:triggers
helm upgrade --install kubevela charts/vela-core -n vela-system --create-namespace --wait --timeout 10m \
  --set image.repository=kt-e2e/vela-core --set image.tag=triggers --set image.pullPolicy=IfNotPresent \
  --set multicluster.enabled=false \
  --set featureGates.enableApplicationTriggers=true --set featureGates.enableCelExpressions=true
```

Check both gates appear in the Deployment's args. Create namespaces `shop` and `billing`, each with Secret `db-creds`
(`password=start`).

**1. Allowlist.** Apply in `shop`; expect a refusal containing
`a trigger in this namespace may watch v1/Secret, v1/ConfigMap, config.oam.dev/v1alpha1/Config, core.oam.dev/v1beta1/Application only`:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: refused, namespace: shop}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: refused}}]}}]
  triggers:
    - name: on-deploy
      source: {type: resource-watcher, properties: {apiVersion: apps/v1, kind: Deployment}}
      action: {type: restart-workflow}
```

Then a Config in `vela-system` allowing Secret, ConfigMap and Deployment; the same Application (named `on-deploy`) is
admitted in `billing`. A Config in `shop` listing Secret and ConfigMap only; it is refused in `shop` with
`may watch v1/Secret, v1/ConfigMap only`. Delete both Configs.

```yaml
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: trigger-kinds, namespace: vela-system}
spec:
  templateRef: {name: vela-core-trigger-kinds}
  properties: {kinds: [{apiVersion: v1, kind: Secret}, {apiVersion: v1, kind: ConfigMap}, {apiVersion: apps/v1, kind: Deployment}]}
```

**2. Shared watch, filter, history.** In each of `shop` and `billing` (name = namespace):

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: shop, namespace: shop}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: shop-settings}, data: {a: b}}]}}]
  triggers:
    - name: restart-on-secret
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: Secret, name: db-creds, events: [update]}}
      filter: context.changed.data != _|_
      debounce: 2s
      action: {type: restart-workflow}
    - name: every-20s
      source: {type: cronjob, properties: {schedule: "@every 20s"}}
      suspend: true
      action: {type: restart-workflow}
```

| Step | Expect |
|---|---|
| wait for `running` | `status.triggers[*].name` is `restart-on-secret every-20s`; `[1].suspended` is true |
| vela-core log since start | exactly one `watching /v1, Resource=secrets in cluster local` for both Applications |
| label `db-creds` in `shop` | `status.workflow.startTime` unchanged after 8s |
| patch `stringData.password=rotated` | `startTime` changes within 60s; `history[0].result` is `Succeeded`; an Event `TriggerFired` with `trigger restart-on-secret fired`; `lastResult` `Succeeded`; no `app.oam.dev/restart-workflow` annotation; `billing` unchanged |
| set `billing`'s `spec.triggers[1].suspend` false | `lastFired` and `nextFire` set within 60s |
| delete both Applications | log `stopped watching /v1, Resource=secrets in cluster local` |

**3. update-revision.** Without a publishVersion, refused with `set app.oam.dev/publishVersion first`. With ConfigMap
`release` (`release=2026.12.18`, `note=a`) in `billing`:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: pinned, namespace: billing, annotations: {app.oam.dev/publishVersion: "2026.12.18"}}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: pinned}}]}}]
  triggers:
    - name: new-revision
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release, events: [update]}}
      debounce: 2s
      action: {type: update-revision, properties: {version: "$(context.data.data.release)"}}
```

Patching `note` leaves publishVersion and `status.latestRevision.name` alone; patching `release=2026.12.19` sets
publishVersion to it and makes a new revision.

**4. Workflow actions.** An approval gate, ConfigMap `approval` (`approved=no`):

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: gated, namespace: billing}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: gated}}]}}]
  workflow:
    steps:
      - {name: approve, type: suspend}
      - {name: deploy, type: apply-component, properties: {component: cm}}
  triggers:
    - name: approved
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: approval, events: [update]}}
      filter: context.data.data.approved == "yes"
      debounce: 1s
      action: {type: resume, properties: {step: approve}}
```

It waits at `workflowSuspending`; a `note` patch leaves it there; `approved=yes` takes it to `running` and ConfigMap
`gated` exists. Then an Application whose only step is `{name: hold, type: suspend}` with
`source: {type: app-event, properties: {events: [workflow-suspended]}}` and `action: {type: terminate}` reaches
`workflowTerminated` with `lastResult` `Succeeded`; changing `events` to `[suspended]` is refused by the closed enum.
Rollback: `undo` at publishVersion `"1"` reaches `running`; re-applied at `"2"` with a `hold` suspend step and the trigger
`{source: {type: app-event, properties: {events: [workflow-suspended]}}, action: {type: rollback}}`, it returns to
publishVersion `1`, `running`, and `spec.workflow` empty.

**5. Registries.** Apply the in-cluster registries, wait for each Service to resolve in the cluster (CoreDNS lags a new
Service, and a first poll on "no such host" fails), publish redis `1.0.0` in the Helm index, commit `one` to git, push
chart `api:1.0.0` to the OCI registry through a port-forward on 15000.

```yaml
apiVersion: v1
kind: Namespace
metadata: {name: kt-registries}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: charts, namespace: kt-registries}
spec:
  selector: {matchLabels: {app: charts}}
  template:
    metadata: {labels: {app: charts}}
    spec: {containers: [{name: nginx, image: nginx:1.27-alpine, ports: [{containerPort: 80}]}]}
---
apiVersion: v1
kind: Service
metadata: {name: charts, namespace: kt-registries}
spec: {selector: {app: charts}, ports: [{port: 80}]}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: oci, namespace: kt-registries}
spec:
  selector: {matchLabels: {app: oci}}
  template:
    metadata: {labels: {app: oci}}
    spec: {containers: [{name: registry, image: registry:2.8.3, ports: [{containerPort: 5000}]}]}
---
apiVersion: v1
kind: Service
metadata: {name: oci, namespace: kt-registries}
spec: {selector: {app: oci}, ports: [{port: 5000}]}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: git, namespace: kt-registries}
spec:
  selector: {matchLabels: {app: git}}
  template:
    metadata: {labels: {app: git}}
    spec:
      containers:
        - name: git
          image: alpine/git:2.47.2
          command: [sh, -c]
          args:
            - |
              apk add --no-cache -q git-daemon && mkdir -p /srv && git init -q --bare -b main /srv/config.git &&
              git -C /srv/config.git config daemon.uploadpack true &&
              exec git daemon --reuseaddr --export-all --base-path=/srv /srv
          ports: [{containerPort: 9418}]
          readinessProbe: {tcpSocket: {port: 9418}, periodSeconds: 2}
---
apiVersion: v1
kind: Service
metadata: {name: git, namespace: kt-registries}
spec: {selector: {app: git}, ports: [{port: 9418}]}
```

Registries, granted to `billing` only. In ConfigMap `vela-addon-registry` (key `registries`, merged with what is there):
`charts` (`helm.url: http://charts.kt-registries.svc`) and `config` (`git.url: git://git.kt-registries.svc/config`), both
`namespaces: [billing]`. In `vela-crate-registry`: `images` (`helm.url: http://oci.kt-registries.svc:5000`,
`namespaces: [billing]`). An `http://` registry is plain-HTTP OCI only from the crate list, which is why the OCI one sits
there.

Applications in `billing` with one trigger `follow` and `action: {type: restart-workflow}`: `chart-a` and `chart-b`
(`helm-repository`, `{registry: charts, chart: redis, version: "^1", interval: 1m}`), `image` (`oci`,
`{registry: images, repository: api, version: "^1", interval: 1m}`), `config` (`git`, `{registry: config, ref: main,
interval: 1m}`); `chart-shop` the same as `chart-a` in `shop`. Then the readers:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: follow-all, namespace: billing, annotations: {app.oam.dev/cel-expressions: "true"}}
spec:
  sources:
    - {name: rel, type: configmap-local, properties: {name: 'rel-$(triggers["new-image"].tag)'}}
  components:
    - name: by-policy
      type: k8s-objects
      properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: by-policy}, data: {v: unset}}]}
    - name: by-source
      type: k8s-objects
      properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: by-source}, data: {v: '$(source.rel.data.note)'}}]}
  policies:
    - name: env
      type: override
      properties:
        components:
          - name: by-policy
            properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: by-policy}, data: {v: '$(triggers["new-image"].tag)'}}]}
  workflow:
    steps:
      - {name: deploy, type: deploy, properties: {policies: [env]}}
      - name: by-step
        type: apply-object
        properties: {value: {apiVersion: v1, kind: ConfigMap, metadata: {name: by-step, namespace: billing}, data: {v: '$(triggers["new-image"].tag)'}}}
  triggers:
    - name: new-image
      source: {type: oci, properties: {registry: images, repository: api, version: "^1", interval: 1m}}
      action: {type: restart-workflow}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: chart-from-source, namespace: billing, annotations: {app.oam.dev/cel-expressions: "true"}}
spec:
  sources:
    - {name: which, type: configmap-local, properties: {name: which-chart}}
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: chart-from-source}}]}}]
  triggers:
    - name: follow
      source: {type: helm-repository, properties: {registry: charts, chart: '$(source.which.data.chart)', version: "^1", interval: 1m}}
      action: {type: restart-workflow}
```

with ConfigMaps `rel-1.0.0` (`note=first`), `rel-1.1.0` (`note=second`), `which-chart` (`chart=redis`), plus
`follow-tag`, a single component rendering `data.image: 'api:$(triggers["new-image"].tag)'` with the same `new-image`
trigger.

| Step | Expect |
|---|---|
| first polls | `observed.version` 1.0.0 (chart-a), `observed.tag` 1.0.0 (image), `observed.commit` set (config), without firing; chart-from-source polls `redis` |
| `chart-loop`: a source named `chart-$(triggers.follow.version)` read by trigger `follow`'s `chart` | refused: `neither would ever resolve` |
| log | one `polling helm-repository|...` line for the shared redis `^1` poll |
| `chart-shop` | `message` contains `does not grant namespace "shop"`, `observed` empty |
| `follow-tag` | ConfigMap `data.image` is `api:1.0.0`; `$(triggers.nope.tag)` elsewhere is refused with `no trigger named` |
| `follow-all` | `by-policy`, `by-source`, `by-step` read `1.0.0 first 1.0.0` |
| publish redis 1.1.0 and 2.0.0, push `api:1.1.0`, commit `two` | `observed` moves to 1.1.0 (not 2.0.0), 1.1.0, the new commit; each workflow restarted; `follow-tag` renders `api:1.1.0` with its spec untouched; `follow-all` reads `1.1.0 second 1.1.0` |

Tear down: delete the Applications, `k3d cluster delete kt-e2e`.

## Decisions

| Chosen | Rejected | Why |
|---|---|---|
| One engine in vela-core, a Runnable on the leader | a worker per Application, a separate controller | 50 TriggerServices on workers took 50 pods, 725 MiB and 55 Secret watch streams; on the engine, none, 17 MiB and 1 |
| Kinds from a ConfigTemplate, vela-system sets, namespaces narrow | a controller flag | policy knobs are system settings, readable by admission and controller alike |
| `restart-workflow` through `status.workflowRestartScheduledAt` | the restart annotation | no GitOps drift |
| Status written by its own 1s writer, ignored by the update predicate | a reconcile per firing | firing should not wait on, or cause, a full reconcile |
| `$(triggers...)` as an expression root from status | a `trigger` source type | a source needs a new cache-key context field, so a new rules version and every shipped definition restamped; a root needs neither, and every render sees what fired |
| Actions as ActionDefinitions, as the Application, own namespace, hub only | built-in Go actions only, then OperationTemplates | a team writes CUE for what it needs, bounded to what the Application's owner could do |
| `vela/application` acts as the controller | as the Application | rollback writes revisions and trackers the identity may not reach; it only ever acts on the firing Application |
| Definitions read at each firing | cached or watched | a changed template applies from the next event |
| Registry grants per namespace, default `vela-system` | any namespace | a private registry's token is not every team's |
| Readers applied on every run | skip healthy, unchanged components | the render follows what the trigger found, not the spec |

## Open

1. A watched object changed while no engine runs (restart, leader handover, about 15s) never fires; missed cron runs are
   the same question.
2. A paused Application's triggers are not synced into a new engine after a restart or handover, so a
   `resume-reconciliation` schedule set before a restart does not fire until someone resumes it by hand.
3. A changed kinds Config applies at each Application's next reconcile; nothing requeues the namespace's Applications.
4. No webhook on TriggerDefinition or ActionDefinition: a user's TriggerDefinition named after a built-in is silently
   unread.
5. A unique-name CEL rule on `spec.triggers` is not declared; duplicates are refused by admission and reported per trigger.
6. Actions as Operations, after #7610 (KEP-2.15).
7. Spoke watches, deferred to 1.13: topology clusters only, the namespace deployed to there, kinds Configs per cluster,
   through cluster-gateway as the project.
8. The cluster health record restarts with vela-core, so a `cluster-health` grace period begins afresh.

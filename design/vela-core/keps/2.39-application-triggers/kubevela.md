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

Admission joins its `field.ErrorList` with `mergeErrors` (`pkg/webhook/core.oam.dev/v1beta1/application/validating_handler.go`
@ 9aeec8d37), one numbered line per error, field and detail only, and appends the request's UID:

```go
fmt.Fprintf(&s, "\n  %d) %q: %s.", i+1, err.Field, err.Detail)
// then: admission.Errored(http.StatusBadRequest, fmt.Errorf("%w (requestUID=%s)", mergedErr, req.UID))
```

So `kubectl apply` of a Deployment watch prints, in full:

```text
Error from server: error when creating "app.yaml": admission webhook "validating.core.oam.dev.v1beta1.applications" denied the request:
  1) "spec.triggers[0].source.properties.kind": a trigger in this namespace may watch v1/Secret, v1/ConfigMap, config.oam.dev/v1alpha1/Config, core.oam.dev/v1beta1/Application only; Configs of the vela-core-trigger-kinds ConfigTemplate set them. (requestUID=<uid>)
```

The same error in `status.triggers[].message` (a refusal `Build` finds at reconcile) is `field.Error.Error()`, the
long form: `spec.triggers[0].source.properties.kind: Invalid value: "apps/v1/Deployment": a trigger in this namespace may watch ...`.

The details, by field:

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
| `...source.properties` | `a trigger's properties are resolved before it runs, so they cannot read triggers` (field `triggers.<first read>`) |
| `spec.triggers[i]` (loop) | `trigger <name> reads a source that waits on it (<loop>), so neither would ever resolve`, where `<loop>` is `strings.Join(loop, " -> ")` starting and ending at the trigger, so `(follow -> follow)` for one trigger and one source |
| `...action.type`, not a DNS-1123 subdomain | `field.Invalid` with `validation.IsDNS1123Subdomain`'s messages joined by `"; "`, such as `a lowercase RFC 1123 subdomain must consist of lower case alphanumeric characters, '-' or '.', and must start and end with an alphanumeric character (e.g. 'example.com', regex used for validation is '[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*')`. Only ActionDefinition types are checked so; a source type is a name looked up as is |
| `spec.triggers[i]`, a negative `debounce` or `cooldown` | `trigger <name>: debounce and cooldown cannot be negative` (the engine's `Check`, wrapped as `field.Invalid(path, name, err.Error())`, like every `Check` error: `trigger <name> needs an action`, `trigger <name>: filter: <err>`, `trigger <name>: schedule: <err>`) |
| `debounce`/`cooldown` that is not a duration | never reaches the validator: the CRD types them as strings and the webhook's decode into `metav1.Duration` fails, `failed to decode: time: invalid duration "<v>" (requestUID=<uid>)` |

Runtime messages in `status.triggers[].message` or `history[].message`:

| Message | When |
|---|---|
| `waiting for its properties to resolve` / `waiting for its properties to resolve: <err>` | expressions in source properties not answered yet |
| `the last poll failed: <err>` | a poll errored; `observed` keeps what the last good poll found |
| `the last poll failed: ...registry "<r>" does not grant namespace "<ns>": add it to the registry's namespaces` | registry grant missing: a poll error, wrapped by the provider call |
| `waiting for trigger <n> to find something` | a component, trait, source or step reads a trigger that has found nothing yet (`ComponentReadNotReady`, so it waits) |
| `policy "<policy>": waiting for trigger <n> to find something` | a policy reads it: the parse fails, a `FailedParse` Event and a false `Parsed` condition until the first poll |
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
| `failed to find previous succeeded revision for application <ns>/<name>` | `rollback` with no earlier succeeded revision carrying a publishVersion |

One trigger shows one message. `Status` takes the first that applies, never joining them: a `Build` refusal
(`field.Error.Error()`); else what its properties wait on (and `observed` from the stored status); else the engine's,
which is `LastError` overwritten by the engine's waiting text when there is one (`cannot watch ...`, `the last poll
failed: ...`).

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

The types and signatures, `pkg/apptrigger` @ 9aeec8d37:

```go
type NewAction func(v1beta1.ApplicationTriggerAction) (engine.Action, error)

type Settings struct {
	Kinds   []schema.GroupVersionKind // a resource-watcher may name these, as KindsIn gives them
	Sources Sources                   // builds TriggerDefinition sources; nil refuses them
}

// Secret, ConfigMap, Config and Application; Sources nil.
func DefaultSettings() Settings

type Resolution struct {
	For        []byte                // the properties as written that this answers
	Properties *runtime.RawExtension // the answered properties; nil while Waiting
	Waiting    string                // what the trigger waits on
}
type Resolutions map[string]Resolution // by trigger name

type Built struct {
	Triggers []engine.Trigger
	Refused  map[int]*field.Error // by index in spec.triggers
	Waiting  map[int]string
}
func (b Built) Errors() field.ErrorList // the refusals in spec order

func Build(ctx context.Context, app *v1beta1.Application, s Settings, newAction NewAction, resolved Resolutions) Built
func Status(app *v1beta1.Application, engineStatus []engine.TriggerStatus, b Built) []common.ApplicationTriggerStatus
func KindsIn(ctx context.Context, cli client.Reader, mapper meta.RESTMapper, namespace string) ([]schema.GroupVersionKind, error)
func Scope(app *v1beta1.Application) map[string]interface{}

type Sources interface {
	Source(ctx context.Context, app *v1beta1.Application, typ string, props *runtime.RawExtension) (engine.Source, engine.Shaper, error)
	Schema(ctx context.Context, typ string) (fields []string, declared bool, err error)
}
```

The engine's `Sync` diffs against what the owner had. A trigger whose `Source` is deep-equal keeps its watch, poll or
schedule and takes the new filter and action in place; a changed source stops the old one and starts a new one. A new
trigger starts from `Recorded`, the status the Application last wrote. Removing an Application, it going terminating,
or another controller taking it calls `engine.Remove`, and with its last subscriber gone an informer or poll stops.

### Triggers and revisions

**`spec.triggers` is not part of a revision** (decided 2026-12-31, built at e27621fc3 on `feat/application-triggers`,
local). A trigger says what fires, not what is deployed, so a trigger change never cuts a revision or reruns the
workflow, and a rollback keeps the triggers the Application has now. The revision still stores the spec it was cut
from, triggers included, as a record; nothing reads its triggers back.

```go
// pkg/controller/core.oam.dev/v1beta1/application/revision.go @ e27621fc3
// revisionedSpec is the part of an Application's spec a revision records: all of it but its triggers, which say what
// fires, not what is deployed, so a trigger change never makes a revision or reruns the workflow.
func revisionedSpec(spec v1beta1.ApplicationSpec) v1beta1.ApplicationSpec {
	spec.Triggers = nil
	return spec
}
```

| Where | Rule |
|---|---|
| `ComputeAppRevisionHash` | hashes `revisionedSpec(appRevision.Spec.Application.Spec)` |
| `deepEqualAppSpec`, used by `currentAppRevIsNew` | sets both copies' `Triggers` to nil before comparing |
| `revisionLooksNew` (`application_policies.go`), the policy render's early view | hashes `revisionedSpec` of both, so a trigger edit, which bumps the generation, does not take the live policies as a new revision would |
| `unchangedRevision` (`application_controller.go`), running on a revision while a definition pin finds no release | accepts a generation that moved when `revisionedSpec` of both is equal |
| `generateAppFile`, held at a revision by a failing mandatory global policy | puts the revision's spec back but keeps the Application's triggers |
| `appWorkflowOperator.Rollback` (`pkg/workflow/operation/operation.go`), both paths | sets the revision's spec and puts the Application's triggers back on it |
| `RollbackApplicationWithRevision` (`pkg/utils/app/operation.go`, behind `vela up --revision` and VelaUX's rollback), at 4c27e7a10 | the same |
| `Parser.GenerateAppFile` (`pkg/appfile/parser.go`), a pinned Application rendering from its latest revision, at 4c27e7a10 | the same, so `resolve`, which syncs again when a property resolution changes, syncs the live triggers |

**Every path that sets an Application's spec from a revision keeps the Application's own triggers**: a new one must do
the same. (`holdResourceKeeper` copies a revision's spec only to build the resource keeper, which reads no trigger.) On
feature/next the workflow CLI branch's `operation.RollbackTo` (`rollback_plan.go`) is one more, fixed there.

So:

| Change | No `publishVersion` | With `publishVersion` |
|---|---|---|
| add, edit, remove, suspend or resume a trigger | no new revision, no restart; the reconcile re-syncs the engine | the same |
| `rollback`, or `vela workflow rollback` | the deployed spec returns to the revision's; the triggers stay as they are | the same |

Tests: `revision_triggers_test.go` (`TestATriggerChangeIsNotANewRevision`, `TestATriggerEditDoesNotLookLikeANewRevision`)
and `pkg/workflow/operation/rollback_triggers_test.go` (`TestARollbackKeepsTheCurrentTriggers`, both paths). On k3d,
[examples/vela-core-revisions.sh](examples/vela-core-revisions.sh) (after `vela-core-e2e.sh up`, `VELA` set to a CLI built
from the branch) checks five things, all passing at 4c27e7a10 on 2026-12-31: a suspend cuts no revision and does not
restart; an added trigger on a pinned Application runs with neither; a component change still cuts one;
`vela workflow rollback` and `vela up --revision` put an earlier spec back and keep the current triggers.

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
| `$( )` in `action.properties` | kube-trigger's `pkg/expression`: kubevela/pkg's CEL engine with one root, `context` (the same event context a filter sees), planned once per action and rendered per event. It is not vela-core's expression resolver, so it needs neither `EnableCelExpressions` nor `app.oam.dev/cel-expressions`; `source`, `triggers` and the render `context` are not readable there. A property that holds an expression is not checked against `parameter` at admission, only at each firing |
| `filter` | CEL when it is exactly one `$( )` expression with only space around it (same engine, root `context`; it must return a bool, and reading a missing field is an error, `has()` tests for one), else CUE; compiled once by the engine at `Sync`. Neither gate nor annotation applies |
| Template's `context` | the engine's event context (`sourceType`, `event`, `data`, `timestamp`, `changed` and `old` for an update, `output`) plus `appName` and `namespace` |
| Identity | `vela/kube` calls go through the uncached client with the Application's identity on the context (`auth.ContextWithUserInfo`), so under authentication they run as its recorded user; with authentication off they run as the controller, still bounded |
| Namespace bound | `vela/kube` (`#Apply`, `#Get`, `#List`, `#Patch`) reaches the hub only, namespaced kinds only, the Application's namespace only; an empty namespace becomes it |
| `#Apply` | server-side apply, field owner `vela-trigger`, `ForceOwnership` |
| `#List` | at most 1000 objects, else `more than 1000 <Kind> objects: narrow it with matchingLabels` |
| `vela/application` | acts on the firing Application only, as the controller (`request.WithUser(ctx, nil)`), as `vela workflow` does, since a rollback writes revisions and trackers the Application's identity may not reach |
| Other packages | `vela/notify`, `vela/http` (guarded: no loopback or cluster-internal addresses), `vela/base64`, `vela/cue` (kubevela/pkg's CUE helpers; no package is called `ext`), `vela/util`, plus the `Package`s in `vela-system`, loaded with the workflow compiler's rules (`velacuex.LoadExternalPackages`: no Tenant Package, no shadowing a built-in, provider calls through the outbound HTTP guard). A Package's provider is called by vela-core, so the namespace bound holds for `vela/kube` only |

`vela/application`'s calls map to Go actions in `pkg/apptrigger` (`action_application.go`):

| Call | Go | Writes |
|---|---|---|
| `#RestartWorkflow` | `RestartWorkflow` | merge patch of `status.workflowRestartScheduledAt: now` with `metadata.uid` as a precondition; metadata untouched |
| `#UpdateRevision` | `UpdateRevision` | `app.oam.dev/publishVersion`, optimistic lock, retried on conflict; equal version writes nothing |
| `#RestartComponent` | `RestartComponent` | `kubectl.kubernetes.io/restartedAt` on the component's Deployments, StatefulSets, DaemonSets from the current ResourceTracker, every cluster, as the Application |
| `#PauseReconciliation`, `#ResumeReconciliation` | `Reconciliation` / `SetPaused` | `controller.core.oam.dev/pause`, optimistic lock |
| `#Suspend`, `#Resume`, `#Terminate`, `#RestartStep`, `#Rollback` | `WorkflowAction` over `operation.TriggerOperator` | what `vela workflow` writes; see below for when there is nothing to act on |

`operation.TriggerOperator` (`pkg/workflow/operation/trigger.go` @ 9aeec8d37) implements `apptrigger.WorkflowOperator`:

```go
type WorkflowOperation struct {
	Type string // suspend, resume, terminate, restart-step, rollback
	Step string // restart-step's step; suspend and resume take one too
}
type WorkflowOperator interface {
	Operate(ctx context.Context, app *v1beta1.Application, action WorkflowOperation) error
}
```

With `running := wf != nil && !wf.Finished && !wf.Terminated`:

| Operation | Nothing to act on (returns nil, writes nothing) | Otherwise | Errors |
|---|---|---|---|
| `suspend` | `!running`, or already suspended | suspends, or the step | the step operator's: `the workflow in application is not running` |
| `resume` | no workflow status, or terminated | resumes, or the step | the step operator's |
| `terminate` | `!running` | terminates | |
| `restart-step` | never | restarts from the step | `the workflow has not run yet` with no workflow status; `step can not be empty` |
| `rollback` | never: always calls `Rollback` | sets the spec to the last succeeded revision's | `can not rollback a running workflow`, `failed to find previous succeeded revision for application <ns>/<name>`, `cannot find resource tracker for previous revision <rev>, unable to rollback`, `previous revision <rev> is being recycled, unable to rollback` |
| anything else | | | `<type> is not a workflow action` |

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
events (`rebuildEvery`), since a CUE context keeps every field name it sees. `TriggerPackages()` is, by import path: `vela/kube`
(`#Get`, `#List`), `vela/registry`, `vela/velaconfig` (`#Read`), `vela/http` (the source variant, `guardedhttp.SourcePackage`,
refusing methods that change what they call), `vela/semver`, `vela/prometheus`, `vela/cluster` (`#Health`),
`vela/base64`, `vela/cue`, `vela/util`, plus the `vela-system` Packages. An internal package's import path is
`vela/<name>` (`cuexruntime.VelaPrefix`); there is no `vela/config` and no bare `ext`. Their catalogue is the definitions part's.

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

`Reconcile` returns at `ctrlrec.IsPaused(app)` (`application_controller.go:190` @ 9aeec8d37) before the trigger hook
(`:208`). The status writer (`pkg/controller/core.oam.dev/v1beta1/application/triggers.go`) has no pause check: the
engine's `OnChange` calls `markPending` (`:113`), the ticker started at `:295` calls `writeStatus` (`:308`), and
`writeStatus` (`:321`) ends in `t.cli.Status().Patch` (`:339`). So:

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
apply on every workflow run, and an explicit `deploy` step's health check returns not-healthy for it so it is applied
rather than skipped. An unchanged render is not rewritten, since its render hash matches. Only
readers get the scope in their render; the rest are skipped while healthy and unchanged as before.

The skip is upstream's: `applyComponents` in `pkg/workflow/providers/multicluster/deploy.go` (and its copy under
`providers/legacy/multicluster/`) health-checks every task first, and a task found healthy is never applied:

```go
// pkg/workflow/providers/multicluster/deploy.go, upstream master 65a913f2b, unchanged on the branch
healthy, _, output, outputs, err := healthCheck(ctx, task.component, nil, task.placement.Cluster, task.placement.Namespace)
...
for _, task := range tasks {
	if healthy, ok := taskHealthyMap[task.key()]; healthy && ok {
		continue
	}
```

The branch changes what that `healthCheck` is, in `GenerateApplicationSteps`
(`pkg/controller/core.oam.dev/v1beta1/application/generator.go`):

```diff
-		ComponentHealthCheck: h.checkComponentHealth(appParser, af),
+		ComponentHealthCheck: h.deployHealthCheck(appParser, af),
```

`deployHealthCheck` is new on the branch (683b3185f, `Feat: read triggers in sources, workflow steps and every policy`): the same check with
`applyReaders` true, which answers not-healthy for a reader. `pkg/controller/core.oam.dev/v1beta1/application/generator.go` @ 9aeec8d37:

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
   The source's TriggerDefinition is not checked: `validateTriggerPermissions` asks about the action alone. That is a
   gap, not a rule: a TriggerDefinition's template runs as vela-core with `vela/http`, `vela/prometheus` and the
   registries, which is the reason the gate checks other definitions, so it should ask `get` on
   `triggerdefinitions.core.oam.dev/<type>` too (Open).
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
| kube-trigger engine (`pkg/engine`) | `engine.New`, `Sync(owner, triggers)`, `Remove`, `Status`, `Check`, `Evaluate`, `Options.OnChange`/`OnFiring`, `Trigger.Recorded`, `Shaper`, `PollSource`/`PollResult` | the engine knows nothing of Applications; vela-core is the only writer of status. vela-core never calls `Engine.Emit` and builds no `OwnerSource`: `app-event` is a watch TriggerDefinition on the Application itself, and `PollResult.Allows` is left nil, since the poll key holds the namespace and a grant is checked inside the poll |
| kube-trigger `pkg/definition` | `LoadAction`, `LoadTrigger`, `Namespace = "vela-system"`, `api/core/v1alpha1` types and CRDs | both kinds read from `vela-system` only |
| KEP-2.16 sources | `ResolveSourceExpressions` on the `trigger` surface; `triggers` root offered to sources | trigger properties may read sources; sources may read triggers; no loop |
| KEP-2.15 operations | none yet | actions become Operations in a follow-up once #7610 merges; the shipped actions stay as shorthand |
| KEP-2.37 access | the Application's identity for actions and template Config reads | spokes, when built, go through cluster-gateway as the project |
| `vela workflow` operator | `operation.TriggerOperator` via `application.NewTriggerOperator` | the same operations a person runs |
| Addon and crate registries | `component.Registry.Namespaces`, `CheckUsableFrom` (from `RegistryLister.get`, `pkg/apptrigger/registry_lister.go`) | a registry is usable from a namespace only if granted. A refusal is the provider call's error, so the poll fails: the trigger shows `the last poll failed: ...does not grant namespace...`, keeps any `observed` it had, and never fires; a grant added later is seen at the next poll |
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

[`examples/vela-core-e2e.sh`](examples/vela-core-e2e.sh) runs it end to end on k3d, with the in-cluster registries in
[`examples/vela-core-registries.yaml`](examples/vela-core-registries.yaml) (nginx serving an `index.yaml` the script
writes, `registry:2.8.3`, and a git daemon on `alpine/git` with a bare `config.git`). Every Application it applies is
inline in the script, in the API as it stands at 9aeec8d37.

```bash
export KUBEVELA=<a kubevela checkout of feat/application-triggers>
examples/vela-core-e2e.sh all     # image (docker build of the repo's Dockerfile), up (k3d + chart with both gates), test
examples/vela-core-e2e.sh down
```

| Step | Proves |
|---|---|
| allowlist | a Deployment watch is refused with the default kinds named; a `vela-system` Config allowing Deployments admits it in `billing`; `shop`'s own Config narrows it back |
| watch | two Applications, one `watching /v1, Resource=secrets in cluster local` log line; a label change does not fire (filter `context.changed.data != _\|_`), a data change restarts the workflow once; `history[0].result` `Succeeded`, a `TriggerFired` Event, no restart annotation; the other namespace untouched; unsuspending a schedule fires it with `nextFire` (at e27621fc3 with no new revision); deleting both stops the watch |
| update-revision | refused without a publishVersion; `version: "$(context.data.data.release)"` sets it from the ConfigMap; an unchanged release writes nothing |
| workflow actions | a ConfigMap releases a `suspend` step (`resume`, `properties.step`); `app-event` `workflow-suspended` fires `terminate`; an unknown event is refused by the closed enum; `rollback` returns from publishVersion `2` to `1`, spec and all |
| registries | grants to `billing` in `vela-addon-registry` (Helm, git) and `vela-crate-registry` (plain-HTTP OCI); first polls record without firing; three Applications in `billing` share one `polling helm-repository\|billing\|...` poll; `shop` waits on `the last poll failed: ... does not grant namespace "shop"` and sees nothing; `chart-loop` is refused with `trigger follow reads a source that waits on it (follow -> follow), so neither would ever resolve`; a read of `triggers.nope` is refused; a component, an override policy, a source and a step render `1.0.0`, then `1.1.0` (not `2.0.0`) after the registries move, with no spec edit |

Not yet run in this form. The harness it was rewritten from passed 26/26 on the API as it was before `app-event` replaced
the built-in `application` source and `step`/`version` moved into action properties; the broader shipped-definitions run
on 9aeec8d37 with authentication on passed 92 checks (its one failure was the script expecting 20 TriggerDefinitions; 19
is right).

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
9. **Fixed at e27621fc3:** suspending or editing a trigger restarted the workflow, as `spec.triggers` was in the revision
   hash; see [Triggers and revisions](#triggers-and-revisions).
10. **Fixed at 959b56838:** under `ValidateDefinitionPermissions` a trigger needs `get` on its source's TriggerDefinition
    (`triggerdefinitions`, `core.oam.dev/v1alpha1`, vela-system) as well as its ActionDefinition, refused at
    `spec.triggers[i].source.type` with `user "<u>" cannot get TriggerDefinition "<type>" in namespace "vela-system"`.
    `resource-watcher` and `cronjob` (`apptrigger.IsBuiltinSource`) have no definition and are not checked.

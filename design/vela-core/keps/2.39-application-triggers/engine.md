# KEP-2.39: the kube-trigger engine

Back to the KEP: [README.md](README.md)

This is the kube-trigger side of KEP-2.39: `pkg/engine`, the library KubeVela imports to run `spec.triggers`, and the
`TriggerService` manager and `kubetrigger` binary that sit on it. It is written so the engine can be rebuilt from
kube-trigger upstream `main` (f449e60) with nothing else to hand.

## Status

| Part | Where | Status |
| --- | --- | --- |
| `pkg/engine`: shared watches, matching, trimmed cache, debounce, cooldown, concurrency, owner events, shared polls, schedules, `Evaluate`, `Check`, history, restart from recorded status | kube-trigger `feat/engine` at 77b8ac8 | built and on the fork, PR kubevela/kube-trigger#96 open |
| `TriggerService` in the manager's engine, timing fields, suspend, status history, printer columns | `feat/engine` at 77b8ac8 | built and on the fork, in #96 |
| `kubetrigger` binary on the engine (`--engine`, `--keep-secret-data`) | `feat/engine` at 77b8ac8 | built and on the fork, in #96 |
| `ActionDefinition` in place of the generic `Definition`, worker template built in, legacy copy (`controllers/legacydefinition`, `definition.MigrateAll`) | `feat/engine` at 77b8ac8 | built and on the fork, in #96 |
| `TriggerDefinition` CRD and loader, `Shaper`, `context.old`, watch `changes`, compile-once CUE filters, refused watches as `Waiting`, debounce after shaping, `Shaped.Hide` | kube-trigger `feat/trigger-definitions` at e1578c5, stacked on #96 | built and on the fork, no PR |
| Webhooks, `for`, trigger results, dry runs, cron catch-up, `http-request`, `kube-trigger test`, Events, metrics | kube-trigger `feat/engine-extras` at a82c98c, on `feat/engine` 2a206f1 | **built locally, not agreed**, unpushed; [own section](#engine-extras-built-locally-not-agreed) |
| Evaluating a `TriggerDefinition`'s CUE (the `Shaper` and poll target KubeVela hands the engine) | kubevela `feat/application-triggers` | built and on the fork; described by the KubeVela side of this KEP, only its seam here |

Everything below describes `feat/trigger-definitions` at **e1578c5** unless it says otherwise. Code snippets carry
that commit. What came with #96 and what came with the stacked branch:

| Commit range | Brings |
| --- | --- |
| #96, `upstream/main..77b8ac8` (30 commits) | the engine, the manager and binary on it, `ActionDefinition`, the legacy copy, the 30 review fixes |
| stacked, `77b8ac8..e1578c5` (8 commits) | `TriggerDefinition` and `Shaper` (6d19ca2), debounce after shaping (e540ecd), refused watches (2504968, 41c5ca8), `context.old` (6b8fc10), `changes` (dccbc27), compiled filters (5bcf340), `Hide` (e1578c5) |

`git diff upstream/main...e1578c5 --stat`: 62 files, 7633 insertions, 257 deletions. The stacked part alone is 16
files, 818 insertions, 45 deletions.

## What it is for

Today (f449e60) every `TriggerService` gets a worker Deployment, a ServiceAccount and a config ConfigMap of its own.
Each worker opens its own informers and caches full objects, Secret values in plain text. Any spec change rewrites the
ConfigMap and restarts the pod. Each event that passes a filter GETs the action's `Definition` from the API server.

After this, one process runs every owner's triggers: one informer per cluster and kind, one poll per target, one cron,
one executor. A `TriggerService` edit swaps its subscriptions in place. KubeVela imports the same engine for
Application triggers, the way it imports workflow, and the standalone controller and binary stay on top for anyone who
wants triggers without KubeVela.

```mermaid
flowchart LR
  TS[TriggerService reconciler] -- "Sync / Remove per TriggerService" --> E[pkg/engine]
  KT[kubetrigger binary] -- "Sync one owner from the config file" --> E
  KV[KubeVela Application controller] -- "Sync / Remove per Application" --> E
  E -- "one informer per cluster+GVR" --> API[(API servers via cluster-gateway)]
  E -- "Action.Run in the shared executor" --> A[actions]
  E -- "OnChange(owner)" --> SW[owner's status writer]
```

## Files

Build in this order; each step compiles and tests on its own.

| # | Path | What it is |
| --- | --- | --- |
| 1 | `pkg/engine/types.go` | `Owner`, `Trigger`, `Source` and its four kinds, `Shaper`/`Shaped`, `Action`, `TriggerStatus`, `Firing`, `Options` and defaults, source validation |
| 2 | `pkg/engine/transform.go` | the informer transform: strip managedFields and last-applied, hash Secret values |
| 3 | `pkg/engine/watch.go` | `watchPool`: shared informers keyed by (cluster, GVR), subscriptions by namespace, matching, `changes`, Waiting on refused calls |
| 4 | `pkg/engine/poll.go` | `pollPool`: shared polls by key, baseline, recorded comparison, wake on a faster subscriber |
| 5 | `pkg/filter/filter.go` (changed) | `filter.Compile`: a CUE filter built once, each event filled in, rebuilt every 1000 events |
| 6 | `pkg/engine/evaluate.go` | the context builders every path uses, and `Evaluate` over one event without a cluster |
| 7 | `pkg/engine/engine.go` | `Engine`: `New`, `Start`, `Sync`, `Remove`, `Status`, `Emit`, `Check`, `Validate`, dispatch queues, firing, cooldown, concurrency, history |
| 8 | `pkg/engine/source.go`, `meta.go`, `tzdata.go` | `ParseSource` (`resource-watcher`, `cronjob`), `FromMeta` from a `TriggerMeta`, the time zone database built in (`time/tzdata`, renamed from `pkg/types/types.go`) |
| 9 | `api/core/v1alpha1/` | `ActionDefinition`, `TriggerDefinition`, group `core.oam.dev`; CRDs in `config/crd/core.oam.dev_*.yaml` |
| 10 | `pkg/definition/definition.go`, `legacy.go` | `LoadAction`, `LoadTrigger`; `Migrate`, `MigrateAll`, `LegacyGVK`, `MigratedFrom` |
| 11 | `pkg/action/engine.go` (and `action.go`, `pkg/config/config.go`, `pkg/util/client/client.go` changed) | `CUEAction`, an `ActionDefinition` as an `engine.Action`; old loaders swapped for `definition.LoadAction` |
| 12 | `api/v1alpha1/triggerservice_types.go` | `TriggerMeta` timing fields, `TriggerServiceStatus`, printer columns; `Worker.Template` removed |
| 13 | `controllers/triggerservice/engine.go`, `definitions.go`, `worker.cue`, `triggerservice_controller.go` | the reconciler's engine path, status writer, `ActionDefinition` watch, built-in worker template |
| 14 | `controllers/legacydefinition/controller.go` | watches `Definition`s in vela-system and copies each |
| 15 | `cmd/manager/main.go` | flags, `newEngine`, `gatewayClients` (a REST mapper per remote cluster) |
| 16 | `pkg/cmd/cmd.go`, `options.go` | `kubetrigger --engine`, `--keep-secret-data`, `runEngine`, the startup copy |
| 17 | `config/definition/*.yaml`, `config/manager/role.yaml`, `README.md` | built-in actions as `ActionDefinition`s (`default.yaml`, the worker `Definition`, deleted), RBAC, docs |

## Engine API

The exported Go API is what importers use. KubeVela calls `New`, `Start` (as a controller-runtime Runnable), `Sync`,
`Remove`, `Status`, `Check`/`Validate`, `Evaluate`, `ParseSource`, and implements `Action`, `Shaper` and
`PollTarget`.

```go
// pkg/engine/types.go @ e1578c5
type Owner struct {
	Kind      string
	Namespace string
	Name      string
	UID       types.UID
}
// String is the owner's key in the engine: Kind/Namespace/Name (the UID is not part of it).

type Trigger struct {
	Name        string        // unique within its owner
	Source      Source
	Shape       Shaper        // from a source's definition, runs before the filter; nil passes every event
	Filter      string        // CUE, or CEL written $( ); empty passes every event
	Action      Action
	Debounce    time.Duration // fire once per burst on one object, with the last event; zero fires each
	Cooldown    time.Duration // drop an event less than this after the last firing; zero has none
	Concurrency Concurrency
	Recorded    *TriggerStatus // what the owner last wrote; read once, when the trigger is made
}

type Source struct { // exactly one
	Resource *ResourceSource
	Schedule *ScheduleSource
	Owner    *OwnerSource
	Poll     *PollSource
}

type ResourceSource struct {
	APIVersion, Kind string
	Namespace        string // empty is every namespace the engine watches
	Name             string
	MatchingLabels   map[string]string
	Events           []rwtypes.EventType // empty is create, update and delete
	Clusters         []string            // empty is "local"
	Changes          []string            // update paths that must change, such as data or status.status
}

type ScheduleSource struct{ Schedule, TimeZone string }
type OwnerSource struct {
	Kind   string   // names the events, such as application
	Events []string // empty is every event of the kind
}
type PollSource struct {
	Kind     string        // the event's sourceType, such as helm-repository; required
	Target   PollTarget
	Interval time.Duration // zero is DefaultPollInterval, 5m
}
type PollTarget interface {
	Key() string // targets with one key are polled once for all
	Poll(ctx context.Context) (PollResult, error)
}
type PollResult struct {
	State  string                 // only compared
	Data   map[string]interface{} // context.data, and the trigger's Observed
	Allows func(Owner) error      // nil allows every owner
}

type Shaper interface {
	Shape(ctx context.Context, c map[string]interface{}) (Shaped, error)
}
type Shaped struct {
	Fire   bool                   // pass the event on to the filter
	Output map[string]interface{} // context.output and the trigger's Observed, fired or not
	Hide   bool                   // drop data, old and changed: filter and action see only output
}

type Concurrency string // "" serial, in order; "Allow" side by side; "Forbid" drops while running

type Action interface{ Run(ctx context.Context, ev Event) error }
type Event struct {
	Owner   Owner
	Trigger string
	Context map[string]interface{}
}

type Result string // "Succeeded", "Failed", "Dropped"
type TriggerStatus struct {
	Name       string
	LastFired  *time.Time
	LastResult Result
	LastError  string
	NextFire   *time.Time
	Observed   map[string]interface{}
	Waiting    string
	History    []Firing // last HistoryLength (5), newest first, drops included
}
type Firing struct {
	Time   time.Time
	Result Result
	Error  string
}

type ClusterClients func(ctx context.Context, cluster string) (dynamic.Interface, meta.RESTMapper, error)
```

```go
// pkg/engine/engine.go, evaluate.go @ e1578c5
func New(opts Options) (*Engine, error)                       // "engine needs Clients" without Options.Clients
func (e *Engine) Start(ctx context.Context) error             // controller-runtime Runnable
func (e *Engine) NeedLeaderElection() bool                    // true: the leader runs triggers
func (e *Engine) Sync(o Owner, triggers []Trigger) error      // desired state for o
func (e *Engine) Remove(o Owner)
func (e *Engine) Status(o Owner) []TriggerStatus              // copies, in no set order
func (e *Engine) Emit(o Owner, kind, event string, data interface{})
func (e *Engine) Validate(t Trigger) error                    // Check plus the engine's namespace rule
func Check(t Trigger) error                                   // for admission webhooks
func Evaluate(ctx context.Context, t Trigger, in Input) (Evaluation, error)
func ParseSource(typ string, properties *runtime.RawExtension) (Source, error)
func FromMeta(name string, tm v1alpha1.TriggerMeta, action Action) (Trigger, error)
func (e *Engine) Watches() map[string]int                     // "cluster/gvr" -> subscriptions
func (e *Engine) Polls() map[string]int                       // key -> triggers
const SourceTypeResourceWatcher = "resource-watcher"
const SourceTypeCron = "cronjob"
const DefaultPollInterval = 5 * time.Minute
const HistoryLength = 5
```

`Options` (defaults in brackets): `Clients` (required), `Namespace` (every namespace), `KeepSecretData` (false),
`DispatchWorkers` (4), `Workers` (4), `QueueSize` (1000), `PerWorkerQPS` (10), `Timeout` (60s), `RetryFailed`
(false), `MaxRetries` (0 runs once; negative becomes 0), `RetryDelay` (1s), `RetryInterval` (30s; zero or negative
takes it), `OnChange func(Owner)` and `OnFiring func(Owner, string, Firing)`, both must not block.

`Evaluate` takes an `Input` with exactly one of `Resource *ResourceInput{Type, Old, New, Cluster}`,
`Poll *PollInput{Previous, Current, PreviousState, CurrentState, Key}`, `Owner *OwnerInput{Event, Data}` or
`Schedule bool`, plus `KeepSecretData`. It returns `Evaluation{Context, Fires, Skipped, Output}`.

`Skipped` is set when the event never reaches the Shaper or filter (`Fires` false); these are all its texts:

| Source | `Skipped` |
| --- | --- |
| resource | `the source watches %s %s, not %s %s` (source apiVersion and kind, then the object's) |
| resource | `the source watches namespace %s only` |
| resource | `the source does not watch cluster %s` (an empty `Cluster` is `local`) |
| resource | `the source's name, labels or events leave it out` |
| resource | `the update changes none of <changes joined with ", ">` |
| poll | `the first poll is the baseline` (a nil `Previous`; `Context` is still set) |
| poll | `the poll reported no change` (states equal when either is given, else the data deeply equal) |
| owner | `the source fires on %v only` (the source's `Events`) |

A Shaper that returns `Fire: false`, or a filter that drops the event, gives `Fires: false` with `Skipped` empty. A
create given to `Evaluate` is matched as if made after the trigger (an object without a `creationTimestamp` gets now).
Errors, not skips: `trigger %s: give one event: a resource change, a poll, an owner event or the schedule`,
`trigger %s watches resources: give a resource change`, `trigger %s polls %s: give a poll`,
`trigger %s fires on %s events: give an owner event`, `trigger %s runs on a schedule: give the schedule`,
`trigger %s: a create needs the new object`, `trigger %s: an update needs the old and new objects`,
`trigger %s: a delete needs the old object`, `trigger %s: event type %q is not create, update or delete`.

### The context a filter and action read

Every path builds it with the same four functions in `evaluate.go`, and `Evaluate` calls them too, so an offline test
cannot pass where a live firing would not.

| Key | Resource | Poll | Owner | Schedule |
| --- | --- | --- | --- | --- |
| `sourceType` | `resource-watcher` | the poll's `Kind` | the owner source's `Kind` | `cronjob` |
| `event` | `{type, cluster}` | `{type: "changed", key}` | `{type}` | `{schedule, timeZone, timeFired}` |
| `data` | the trimmed object | the poll's `Data` | what `Emit` was given | the cron event |
| `old` | the object before, updates only | | | |
| `changed` | the JSON merge patch old to new, updates only | | | |
| `previous` | | the data it replaces (nil on a first poll) | | |
| `output` | a `Shaper`'s output, any source with a `Shape` | | | |
| `timestamp` | RFC 3339, now | now | now | the fire time |

## TriggerService API

All in `api/v1alpha1/triggerservice_types.go`, built with #96. `standard.oam.dev/v1alpha1`, short name `ts`, status
subresource on.

```go
// api/v1alpha1/triggerservice_types.go @ e1578c5
// +kubebuilder:printcolumn:name="Triggers",type=string,JSONPath=`.status.summary`
// +kubebuilder:printcolumn:name="Last Fired",type=date,JSONPath=`.status.lastFired`
// +kubebuilder:printcolumn:name="Failing",type=integer,JSONPath=`.status.failing`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type TriggerService struct { ...; Status TriggerServiceStatus `json:"status,omitempty"` }

type TriggerMeta struct {
	// Name is unique in its TriggerService; it defaults to trigger-<index>.
	Name   string     `json:"name,omitempty"`
	Source Source     `json:"source"`
	Filter string     `json:"filter,omitempty"`
	Action ActionMeta `json:"action"`
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('0s')",message="cannot be negative"
	Debounce *metav1.Duration `json:"debounce,omitempty"`
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('0s')",message="cannot be negative"
	Cooldown *metav1.Duration `json:"cooldown,omitempty"`
	// +kubebuilder:validation:Enum=Allow;Forbid
	Concurrency string `json:"concurrency,omitempty"`
	Suspend     bool   `json:"suspend,omitempty"`
}

type TriggerServiceStatus struct {
	Triggers  []TriggerStatus `json:"triggers,omitempty"`
	LastFired *metav1.Time    `json:"lastFired,omitempty"` // latest of any trigger
	Failing   int             `json:"failing"`             // cannot start, or last action Failed
	Summary   string          `json:"summary,omitempty"`   // "3" or "3 (1 suspended)"
}

type TriggerStatus struct {
	Name       string            `json:"name"`
	LastFired  *metav1.Time      `json:"lastFired,omitempty"`
	LastResult string            `json:"lastResult,omitempty"` // Succeeded, Failed, Dropped
	LastError  string            `json:"lastError,omitempty"`
	NextFire   *metav1.Time      `json:"nextFire,omitempty"`
	Waiting    string            `json:"waiting,omitempty"`
	Error      string            `json:"error,omitempty"`      // why it could not start
	Suspended  bool              `json:"suspended,omitempty"`
	Observed   map[string]string `json:"observed,omitempty"`   // values as fmt.Sprint gives them
	History    []TriggerFiring   `json:"history,omitempty"`
}
type TriggerFiring struct {
	Time   metav1.Time `json:"time"`
	Result string      `json:"result"`
	Error  string      `json:"error,omitempty"`
}

// Worker runs the TriggerService's triggers in a Deployment of its own, from kube-trigger's worker template.
type Worker struct {
	Properties *runtime.RawExtension `json:"properties,omitempty"` // Template is gone
}
```

Times in status are truncated to the second. Only a TriggerService run in the engine has a status; one run by a
worker has none, and leaving the engine for a worker clears it.

```
NAME      TRIGGERS          LAST FIRED   FAILING   AGE
ts-demo   2 (1 suspended)   89s          0         96s
```

The source types a TriggerService takes are still `resource-watcher` and `cronjob` (`ParseSource`). A
`resource-watcher`'s properties are kube-trigger's `rwtypes.Config` (apiVersion, kind, namespace, matchingLabels,
events, clusters) plus `name` and `changes`, both engine only. A `cronjob` takes `schedule` and `timeZone`.
`ParseSource` refuses anything else with `no source type %q: want resource-watcher or cronjob`.

## ActionDefinition and TriggerDefinition

Group `core.oam.dev`, version `v1alpha1`, namespaced, no short names, one printer column (`Age`). Both are read from
`vela-system` only, by name, and run `spec.templates["main.cue"]`.

```go
// api/core/v1alpha1/actiondefinition_types.go @ e1578c5  (with #96)
// ActionDefinition is the CUE template of an action a trigger runs, found by
// its name, the action's type, in vela-system.
type ActionDefinitionSpec struct {
	// Templates by file name; main.cue is the one run.
	Templates map[string]string `json:"templates"`
	// +optional
	// +nullable
	// +kubebuilder:pruning:PreserveUnknownFields
	Attributes *runtime.RawExtension `json:"attributes,omitempty"`
}

// api/core/v1alpha1/triggerdefinition_types.go @ e1578c5  (stacked branch)
// TriggerDefinition is the CUE template of a trigger source, found by its
// name, the source's type, in vela-system. Its template declares what to
// watch, poll or schedule, decides on each event whether the trigger fires,
// and gives an output that the trigger records.
type TriggerDefinitionSpec struct {
	Templates  map[string]string     `json:"templates"`
	Attributes *runtime.RawExtension `json:"attributes,omitempty"` // same markers as above
}
```

`spec.templates` is required; `spec` is required. There is no `type` field: the kind says it.

| Loader (`pkg/definition`) | Not found | No `main.cue` |
| --- | --- | --- |
| `LoadAction(ctx, cli, name)` | `no ActionDefinition <name> in vela-system` | `ActionDefinition <name> has no main.cue` |
| `LoadTrigger(ctx, cli, name)` | `no TriggerDefinition <name> in vela-system` | `TriggerDefinition <name> has no main.cue` |

`action.NewCUEAction` wraps a load error as `no such action found: <type>: ...`. The action's template is loaded and
its `$( )` property expressions planned once, at `Sync`, not per event. An `ActionDefinition` applied or changed later
reconciles every TriggerService whose triggers name it (`usersOf`), so one synced before its action existed recovers.

kube-trigger itself reads `TriggerDefinition` nowhere but `LoadTrigger`: the standalone controller runs only the
built-in sources. Its user is KubeVela, which compiles the template into an `engine.Source` and an `engine.Shaper`.

### The built-in actions and the worker

`config/definition/` holds `bump-application-revision`, `create-event-listener`, `patch-resource`, `record-event` and
`task`, each now `kind: ActionDefinition` named without the `trigger-action-` prefix and without `spec.type`.
`config/definition/default.yaml` (the `trigger-worker` Definition) is deleted: the worker template is
`controllers/triggerservice/worker.cue`, embedded with `go:embed`. It renders the worker Deployment from
`spec.worker.properties`: `name`, `labels`, `annotations`, `image` (default `oamdev/kube-trigger:latest`), `resource`
(cpu 10m/500m, memory 64Mi/128Mi), `serviceAccount` (default `kube-trigger`), `config` (`maxRetry` 5, `retryDelay` 2,
`perWorkerQPS` 2, `queueSize` 50, `timeout` 10, `workers` 4, `logLevel`, `multiClusterConfigType`
`cluster-gateway` or `cluster-gateway-secret`), `imagePullSecrets`, `hostAliases`.

### Migration from the generic Definition

kube-trigger reads `ActionDefinition` only. For one release `config/crd/core.oam.dev_definitions.yaml` stays and
kube-trigger copies each action `Definition` in `vela-system` to its `ActionDefinition`. The next release drops the
copy, `pkg/definition/legacy.go`, `controllers/legacydefinition` and the CRD.

| Where | When |
| --- | --- |
| manager, `controllers/legacydefinition` | watches `core.oam.dev/v1alpha1 Definition` in vela-system (predicate on namespace) and calls `definition.Migrate` per object; with no `Definition` CRD installed (`meta.IsNoMatchError`) it is not set up; logs `copying Definitions in vela-system to ActionDefinitions` when it is |
| `kubetrigger`, `copyDefinitions` | `definition.MigrateAll` once at startup; a failure is logged (`cannot copy Definitions to ActionDefinitions: ...`) and the binary starts anyway |

```go
// pkg/definition/legacy.go @ e1578c5
func Migrate(ctx context.Context, cli client.Client, old *unstructured.Unstructured) (Migration, error) {
	if old.GetNamespace() != Namespace { return Skipped, nil }
	if typ, _, _ := unstructured.NestedString(old.Object, "spec", "type"); typ != legacyType { // "trigger-action"
		return Skipped, nil
	}
	...
	name := strings.TrimPrefix(old.GetName(), legacyPrefix) // "trigger-action-"
	...
	from, copied := cur.Annotations[MigratedFrom] // "trigger.oam.dev/migrated-from"
	if !copied {
		return Kept, nil // an ActionDefinition someone wrote is never overwritten
	}
	// A prefixed name outranks the unprefixed one it was copied from.
	outranks := from == name && old.GetName() != name
	if from != old.GetName() && !outranks {
		return Kept, nil
	}
	...
}
```

The rules of a copy:

| Rule | How |
| --- | --- |
| Only actions in vela-system | `spec.type` other than `trigger-action`, or another namespace, is `Skipped`; `trigger-worker` Definitions are never copied |
| Named without the prefix | `trigger-action-patch-resource` becomes `patch-resource` |
| Marked | annotation `trigger.oam.dev/migrated-from: <Definition name>` |
| Follows its Definition | templates, attributes, labels and annotations; `kubectl.kubernetes.io/last-applied-configuration` left out |
| Never overwrites | an `ActionDefinition` without the mark is `Kept`; the manager logs `ActionDefinition of this name already exists, Definition not copied` |
| Prefixed outranks unprefixed | as the old lookup tried the prefixed name first; `MigrateAll` copies unprefixed names first so the prefixed one lands last |
| Attributes compare exactly | JSON decoded with `UseNumber`, so large integers are not floats |
| Old objects stay | for a downgrade; nothing deletes a `Definition` |

`Migration` results: `skipped`, `created`, `updated`, `unchanged`, `kept`. Editing a copy by hand means removing the
annotation first, which stops the copying.

## Flows

### Sync

`Sync(o, triggers)` is the desired state for one owner. It validates everything before touching anything, so a bad
trigger refuses the whole call; callers that want the rest to run call `Validate` per trigger first and leave the bad
one out (the TriggerService reconciler and the binary do).

```mermaid
flowchart TD
  S[Sync o, triggers] --> V{each: named once, check passes, namespace rule}
  V -- "any fails" --> X[return error, nothing changed]
  V -- ok --> D{existing trigger of that name?}
  D -- "same Source (DeepEqual)" --> K[swap spec and compiled filter in place: watch kept]
  D -- "new, or Source changed" --> N[new trigger from Recorded: subscriptions, poll sub or schedule]
  D -- "no longer given" --> R[stop it]
  N --> SUB[subscribe to the pool, poll pool, cron]
  R --> STOP[unsubscribe, stopped=true, cron entry and debounce timers gone]
```

`check` refuses, as these exact messages:

| Case | Message |
| --- | --- |
| no name | `a trigger needs a name` |
| two names alike | `trigger %s is named twice` |
| two sources | `a source is exactly one of a resource watch, a schedule, owner events or a poll` |
| none | `a trigger needs a source` |
| poll without target / kind | `a poll source needs a target` / `a poll source needs a kind` |
| owner without kind | `an owner source needs a kind` |
| resource without apiVersion or kind | `a resource source needs apiVersion and kind` |
| bad event | `a resource source fires on create, update or delete, not %q` |
| schedule empty / unparsable | `a schedule source needs a schedule` / `schedule: <cron error>` |
| no action | `trigger %s needs an action` |
| concurrency | `trigger %s: concurrency is Allow, Forbid or unset, not %q` |
| negative timing | `trigger %s: debounce and cooldown cannot be negative` |
| filter | `trigger %s: filter: <compile error>` |
| `Validate` only, engine with `Options.Namespace` | `trigger %s: this engine watches namespace %s only` |

A trigger the engine already ran keeps its live status across a `Sync`; `Recorded` is read only when a trigger is
made, and then only `LastFired`, `LastResult`, `LastError`, `Observed` and `History` (capped at 5). `NextFire` and
`Waiting` are worked out again.

### Shared watches and matching

```mermaid
flowchart LR
  T1[trigger A: Secret, ns team-1] -- subscription --> W
  T2[trigger B: Secret, ns team-2] -- subscription --> W
  T3[trigger C: Secret, every ns] -- subscription --> W
  W["sharedWatch key (local, v1/secrets) byNS: team-1, team-2, ''"] -- "one list+watch" --> API[(API server)]
  API -- "event in team-2" --> W
  W -- "byNS[team-2] and byNS['']: name, labels, events, since, changes" --> T2
  W -- "same" --> T3
```

| Piece | Rule |
| --- | --- |
| Key | `watchKey{cluster, gvr}`; the kind resolves to a GVR through the cluster's REST mapper |
| Clusters | each entry in `Clusters` is its own subscription; empty is `local`; sorted and de-duplicated |
| Start and stop | the first subscription to a key makes and runs the informer; the last to go cancels it and logs `stopped watching %s in cluster %s: no trigger wants it` |
| Index | `byNS[namespace]`, `""` for every namespace; a cluster-scoped object's event only reaches `""` |
| Matching | event type in the set, then `Name`, then the label selector, then for a create the object's `creationTimestamp` must be after the subscription was made, so a new watch does not fire for what is already there |
| `changes` | an update passes only if its merge patch has one of the dotted paths (`patchHas`: a key set or set to null; a path below a value the patch replaces whole counts as changed); creates, deletes and an update whose patch could not be computed pass |
| No-op updates | an update with an unchanged `resourceVersion` (a resync) is dropped |
| Namespace limit | `Options.Namespace` lists and watches that one namespace only |
| Kind not installed | the subscription is pending, logged `cannot watch %s %s in cluster %s yet, trying again every %s: %s`, retried every `RetryInterval`; its error is the trigger's `Waiting` |
| Refused calls | each list and watch call records its error on the shared watch; while set, every trigger on it shows `Waiting: cannot watch <resource> in cluster <cluster>: <error>`; the first call that succeeds clears it and notifies the owners |
| List semantics | `cache.ToListWatcherWithWatchListSemantics`, so an informer falls back to a list where the client cannot stream one over a watch |
| Cluster routing | every call carries `multicluster.WithCluster(ctx, cluster)` |

### The trimmed cache

```go
// pkg/engine/transform.go @ e1578c5
func cacheTransform(gvr schema.GroupVersionResource, keepSecrets bool) cache.TransformFunc {
	hashSecrets := gvr == secretResource && !keepSecrets // v1 secrets
	return func(in interface{}) (interface{}, error) {
		u, ok := in.(*unstructured.Unstructured)
		if !ok {
			return in, nil
		}
		u.SetManagedFields(nil)
		// drop the kubectl.kubernetes.io/last-applied-configuration annotation
		...
		if hashSecrets {
			hashSecretData(u.Object)
		}
		return u, nil
	}
}

func hashSecretData(obj map[string]interface{}) {
	delete(obj, "stringData")
	data, ok := obj["data"].(map[string]interface{})
	...
	for k, v := range data {
		s, _ := v.(string)
		if strings.HasPrefix(s, hashedPrefix) { // "sha256:"
			continue
		}
		sum := sha256.Sum256([]byte(s))
		data[k] = hashedPrefix + hex.EncodeToString(sum[:8])
	}
}
```

A Secret value is held as `sha256:` and 16 hex characters (the first 8 bytes of the digest of the base64 value).
`context.changed.data` still names the keys that changed; no value sits in memory. `--keep-secret-data` keeps them,
and `--engine=false` sees objects whole. This is by design and documented in the README, not a gap.

### Firing

```mermaid
sequenceDiagram
  participant Src as watch / poll / cron / Emit
  participant Q as dispatch queue (fnv32a(owner/trigger) mod 4)
  participant F as fire
  participant X as executor
  participant O as owner (OnChange)
  Src->>Q: firing{trigger, context}
  Q->>F: one worker per queue, in order
  F->>F: stopped? drop
  F->>F: Shaper (output -> Observed, OnChange if it changed)
  F->>F: filter
  F->>F: Forbid and running? Dropped. Cooldown? Dropped
  F->>X: AddJob (ID owner/trigger); LastFired=now, running++
  F->>O: changed: the firing is recorded before the action ends
  X->>X: Action.Run (timeout); retry while attempts <= MaxRetries
  X->>O: finish: result into LastResult and History
```

| Step | Rule |
| --- | --- |
| Queues | `DispatchWorkers` queues; a trigger's firings all go to the queue `fnv32a(owner.String()+"/"+name) % n`, so a serial trigger's events are filtered and handed to the executor in the order they came |
| Stopped | a trigger removed, suspended (left out of `Sync`) or replaced is `stopped`; firings already queued for it are dropped, checked before the filter and again before the hand-off |
| Shaper | runs before the filter; `Output` becomes `context.output` and `Observed` whether it fires or not; `Hide` deletes `data`, `old` and `changed`; a Shaper error is logged as `trigger %s of %s: source: <error>` |
| Filter | empty passes; `$( )` is CEL (`expression.NewFilter`); anything else CUE (`filter.Compile`); an error is logged as `trigger %s of %s: filter: <error>` and the event is not kept |
| Forbid | `LastResult: Dropped`, `LastError: the last firing was still running`, recorded in History |
| Cooldown | measured from `LastFired`, which is set at hand-off; `LastError: cooling down until <RFC 3339 UTC>`; a dropped event does not move `LastFired` |
| Executor | jobs of one trigger share an ID, so the executor runs them one at a time unless `Concurrency` is `Allow` (`AllowConcurrency`) |
| Full queue | `AddJob` fails and the firing finishes `Dropped` with that error |
| Retries | the job returns its error to the executor while `attempts <= MaxRetries`, so `running` stays counted (Forbid stays closed) and History gets one entry, the last attempt's |
| Deadline | an action that returns nil after its context ended is `Failed` with the context error |
| History | each recorded firing is put first, capped at 5, and handed to `OnFiring` once |

### Debounce

```mermaid
flowchart TD
  E[watch event] --> W{Debounce > 0?}
  W -- no --> Q[queue]
  W -- "yes, no Shaper" --> T["timer per cluster/ns/name: reset on each event, fires the last"]
  W -- "yes, with a Shaper" --> SQ[queue unshaped]
  SQ --> SH{Shaper fires?}
  SH -- no --> DROP[dropped, not debounced]
  SH -- yes --> T
  T -- "quiet for the window" --> Q2[queue shaped: Shaper not run again]
```

Debounce applies to watch events only. The engine has no default; KubeVela sets 10s for its resource triggers
(`apptrigger.DefaultDebounce`). Removing a trigger stops its timers.

### Schedules

One `robfig/cron/v3` `cron.Cron` for every schedule. `scheduleSpec` prefixes `TZ=<timeZone> ` unless the schedule
already starts with `TZ=` or `CRON_TZ=`, which then wins, as the old `cronjob` source did. `time/tzdata` is linked in,
since distroless and Alpine images have no zoneinfo. `NextFire` is the cron entry's next run.

### Owner events

`Emit(o, kind, event, data)` queues a firing for each of `o`'s triggers with an `OwnerSource` of that `Kind` whose
`Events` is empty or holds `event`.

Nothing calls `Emit` now. KubeVela used it for its `application` source (eb51993eb) and dropped it when `app-event`
and `component-event` became watch `TriggerDefinition`s (391935f82); `git grep 'Emit('` on kubevela
`feat/application-triggers` 9aeec8d37 finds no caller, and kube-trigger's own controller and binary never had one.
Owner sources and `Emit` stay in the engine API, covered by `engine_test.go` and `evaluate_test.go` only. Keep them or
drop them before #96 merges: that is open.

### Shared polls

```mermaid
stateDiagram-v2
  [*] --> Unseeded: subscribe
  Unseeded --> Seeded: first result, equal to Recorded or none recorded (no fire)
  Unseeded --> Seeded: first result differs from Recorded (fires, previous=Recorded)
  Seeded --> Seeded: same State (quiet)
  Seeded --> Seeded: State differs (fires, previous=last data)
  Unseeded --> Refused: Allows(owner) errors
  Seeded --> Refused: Allows(owner) errors
  Refused --> Unseeded: allowed again (a new baseline)
```

| Rule | How |
| --- | --- |
| Key | `PollTarget.Key()`; every trigger whose target gives one key shares one goroutine. The importer decides what a key holds: KubeVela's is `type`, namespace, the properties as JSON, and with `AuthenticateApplication` the user and sorted groups, joined by `|` |
| Interval | the shortest any subscriber asks for, default 5m; a subscriber asking for less wakes the sleeping poll so it need not wait out a long interval |
| Late subscriber | a poll that has already reported gives a new trigger its state at once; it fires only if that differs from what the trigger recorded |
| Recorded comparison | `sameFound` compares as `fmt.Sprint` strings, since a TriggerService records `observed` as `map[string]string`; a trigger whose source changed while the engine ran is not compared, its record being of the old source |
| Refusal | `PollResult.Allows(owner)` erroring, on every result the poll reports, for that owner only: its `Observed` is set to nil (so `status.triggers[].observed` empties), its `Waiting` is the error text exactly as `Allows` returned it, with no prefix, and it never fires. It is unseeded, so the first result after it is allowed again is a new baseline and fires nothing; a trigger refused before its first result keeps its `Recorded` and is still compared with it. Other owners on the same poll are unaffected |
| Failure | the poll's last good state and every subscriber's baseline and `Observed` stay as they were; each subscriber's `Waiting` is `the last poll failed: <error>`; logged `poll of %s failed: %s` (Warn). The next good result clears `Waiting` and is compared with the baseline from before the failure, so a change made during it fires |
| Where it shows | a TriggerService's `status.triggers[].waiting`; KubeVela shows the same string in its `message` |
| Status reported | the owner is notified when a poll fires, and also when it only sets a baseline or starts or stops failing, so a restart finds the baseline recorded |
| Stop | last subscriber gone cancels the goroutine, logged `stopped polling %s: no trigger wants it` |

### Compiled filters

```go
// pkg/filter/filter.go @ e1578c5
const rebuildEvery = 1000 // a CUE context keeps every field name it has seen

func Compile(filter string) (*Filter, error) {
	template, err := BuildFilterTemplate(filter)
	...
	// Declared, so the context is filled into the built value rather than
	// exported to CUE text and parsed back.
	return &Filter{template: template + "\ncontext: _\n", calls: strings.Contains(template, "import")}, nil
}

func (f *Filter) Apply(ctx context.Context, contextData map[string]interface{}) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.built || f.used >= rebuildEvery {
		v, err := cuex.CompileStringWithOptions(ctx, f.template, cuex.DisableResolveProviderFunctions{})
		...
		f.value, f.built, f.used = v, true, 0
	}
	f.used++
	filterVal := f.value.FillPath(cue.ParsePath("context"), contextData)
	if f.calls { // an imported package's calls resolve per event
		filterVal, err = cuex.DefaultCompiler.Get().Resolve(ctx, filterVal)
	}
	... // filter, or filter.filter; a non-bool result passes
}
```

A one-line filter went from 0.9 ms and 2105 allocations an event to 0.25 ms and 683 (`BenchmarkApplyFilter` against
`BenchmarkCompiledFilter`). `filter.ApplyFilter` stays for the old loop and compiles per call.

### Clusters

The manager reaches every cluster through cluster-gateway with one dynamic client wrapped in
`multicluster.NewTransportWrapper()`. A cluster other than local gets a REST mapper of its own, built from a config
wrapped with `multicluster.ForCluster(cluster)` (discovery sends no context), cached per cluster, since a kind
installed there may not be installed on the hub. The binary uses `k8sresourcewatcher.NewMultiClustersGetter`, so both
multi-cluster config types still work.

### TriggerService in the manager

```mermaid
flowchart TD
  R[Reconcile ts] --> G{found?}
  G -- "not found, or deleting" --> RM[Engine.Remove]
  G -- yes --> M{Engine set and no spec.worker?}
  M -- yes --> B["per trigger: name or trigger-i, duplicate?, suspend?, NewCUEAction, FromMeta, Recorded, Validate"]
  B --> DW[delete old worker Deployments owned by ts UID]
  DW --> SY[Engine.Sync with the triggers that passed]
  SY --> WS[writeStatus]
  M -- no --> RM2[Engine.Remove, clear status if set]
  RM2 --> WK[worker path: Deployment from worker.cue]
```

| Rule | How |
| --- | --- |
| Which path | `Engine != nil` (`--engine`, the default) and `spec.worker` unset runs in the engine; `spec.worker` set, or `--engine=false`, gets a worker |
| One bad trigger | reported on that trigger's `status.triggers[].error`; the others run |
| Duplicate names | the second is refused with `trigger %s is named twice: an unnamed trigger is named trigger-<index>`, written or generated |
| Suspended | left out of `Sync`; keeps the status it recorded; `suspended: true` |
| Old worker first | Deployments in the TriggerService's namespace labelled `trigger.oam.dev/name: <ts>` whose ownerReference has the TriggerService's UID and kind are deleted **before** `Sync`, so the two paths never both run (the worker's pod may still finish its grace period); logged `deleted worker %s/%s: TriggerService %s now runs in the manager`. `createWorker` marks no controller, so matching is by UID, not the controller flag |
| Worker lookup | the worker path lists Deployments in the TriggerService's own namespace; on f449e60 it listed every namespace, so a same-named TriggerService elsewhere never got a worker |
| A trigger that cannot start | keeps the firings its status recorded (`priorStatus`) |
| Reconcile triggers | `GenerationChangedPredicate` or `AnnotationChangedPredicate` on the TriggerService (so a status write does not reconcile), an `ActionDefinition` it names, and the engine's status events |
| Deletion | no finalizer; a deleting or missing TriggerService is removed from the engine (the old finalizer branch was dead code) |

#### The status writer

```mermaid
sequenceDiagram
  participant E as engine
  participant N as notices (set per TriggerService)
  participant F as forwardStatus
  participant C as controller
  E->>N: OnChange(owner): Notify, never blocks
  N->>F: kick (chan of 1)
  F->>F: swap the pending set
  F->>C: GenericEvent per TriggerService (chan 1024)
  C->>C: Reconcile: Sync (unchanged triggers stay), writeStatus
  C->>C: skip the write if status is semantically equal
```

Requests are coalesced per TriggerService in a set, never dropped when the channel is full. `Notify` ignores owners
of another kind and a controller with no engine.

#### History across a restart

On a restart every trigger is made afresh with `Recorded` taken from `status.triggers[]` by name, so its last
firings, result, error, observed and cooldown carry over. A cooldown runs from the recorded `lastFired`, not from the
restart. The engine notifies the owner when a firing is handed to its action, not only when it ends, so a restart
between the two still finds `lastFired` recorded. A poll compares its first result with `observed` and fires on what
was published while nothing ran. A watched object changed while no engine ran fires nothing, and missed cron runs are
not made up (KEP open question 2).

### The kubetrigger binary

`cmd/kubetrigger`, also what a worker Deployment runs, syncs its config file's triggers as one owner,
`engine.Owner{Kind: "Config", Name: "kube-trigger"}`, and starts the engine. Each trigger is named as written or
`trigger-<index>`; a suspended one logs `trigger %s is suspended`; one that cannot start logs
`trigger %s cannot start: %v` and the rest run. `--engine=false` keeps the per-source loop of earlier releases.

## Rules from the fix commits

Each is a bug that was fixed; the rule is what now holds.

| Rule | Commit |
| --- | --- |
| A Secret value is hashed once however often the informer runs its transform: a value starting `sha256:` is left alone (base64 has no colon). Hashing a hash made a label change read as a data change, on a real API server only | 6c7f0ab |
| The worker path finds a TriggerService's worker in its own namespace | 8b69dd3 |
| The time zone database is built into the engine | e5d65fc |
| A trigger starts from the status its owner recorded | d1d0c9d |
| A poll's first result after a restart is compared with what status recorded, and fires with the record as `previous` when they differ | 5d1db89 |
| A firing already queued for a trigger removed, suspended or replaced is dropped, from a watch, a poll or the owner | 1533ff2 |
| A retried action records one result, stays counted as running until its last attempt and keeps Forbid closed between attempts; `MaxRetries` 0 runs once; negative options take their defaults (a negative `RetryInterval` panicked `time.NewTicker`) | 1533ff2 |
| `OnChange` is called when a firing is handed to an action, and when a poll sets its baseline or starts or stops failing | 1533ff2 |
| A trigger joining a poll that has already reported fires on what its record missed; a shorter interval brings the next poll forward | 1533ff2 |
| `Check` refuses unknown resource events, unknown concurrency, negative debounce or cooldown, a poll with no kind | 1533ff2 |
| `ParseSource` reads a `RawExtension` given as an object (`MarshalJSON`, not `Raw`); a schedule with its own `TZ=` ignores `timeZone` | 1533ff2 |
| `Evaluate` compares poll states when given, as the engine does | 1533ff2 |
| `Status` returns copies of `History` and `Observed`; cron and poll callbacks never read a trigger's spec unlocked | 1533ff2 |
| The old worker is deleted before the triggers start in the engine | 407ba7e |
| A duplicate trigger name is reported on that trigger and the others run (not enforced at admission: generated names make a CEL rule awkward) | 407ba7e |
| A trigger that cannot start keeps its recorded firings; leaving the engine for a worker clears the engine's status | 407ba7e |
| Status requests are coalesced per TriggerService, never dropped | 407ba7e |
| A remote cluster's kinds are discovered against that cluster | 407ba7e, 0300cc4 |
| The CRD refuses a negative debounce or cooldown | 407ba7e |
| `kubetrigger` takes `--keep-secret-data` with the engine and refuses `--retry-delay=0` (`retry-delay must be greater than 0`), which the executor never accepted | 407ba7e |
| A Definition copy never overwrites another's: an action and a worker sharing a name after the prefix goes no longer collide; a copy keeps attributes and annotations except kubectl's record | a3a1fd6 |
| A copy follows labels too, and compares attributes with numbers as written | 2a206f1 |
| An action definition change reconciles every TriggerService naming it; a failed TriggerService list is logged (`cannot list the TriggerServices that may name an ActionDefinition`) | a3a1fd6, 2a206f1 |
| The old worker is matched by owner UID, not the controller flag; a serial trigger's actions run in the order its events came; a failed startup copy is logged, not fatal | 52431ac |
| A debounced source's Shaper decides each event of a burst, and only those it fires are debounced, so a spec change followed by a status write still fires | e540ecd |
| A watch the API server refuses (RBAC, say) is its triggers' `Waiting`, from a list or a watch call, and a call that succeeds clears it | 2504968, 41c5ca8 |

The cubic review of #96 raised 30 findings; 29 were fixed in 1533ff2 and 407ba7e, and one (the trimmed cache removing
fields a filter could read) was kept by design and documented.

## Settings

### Manager flags (`cmd/manager`)

| Flag | Default | Meaning |
| --- | --- | --- |
| `--engine` | `true` | Run every TriggerService that names no worker in this process, sharing one watch per cluster and kind. Off, each TriggerService gets a worker Deployment. |
| `--keep-secret-data` | `false` | Keep Secret values in the engine's watch cache. Off, each value is held as its hash, which filters can compare. |
| `--watch-namespace` | `""` | Limit the engine's watches to one namespace, for an install without cluster-wide list rights. |
| `--engine-workers` | `4` | Actions the engine runs at once, across every TriggerService. |
| `--action-timeout` | `1m` | How long one action may run. |

### kubetrigger flags (`pkg/cmd`)

| Flag | Env | Default | Meaning |
| --- | --- | --- | --- |
| `--engine` | `ENGINE` | `true` | Run the triggers in the shared engine: one watch per cluster and kind, one poll per target, debounce and cooldown. Off, the per-source loop of earlier releases runs them |
| `--keep-secret-data` | | `false` | With `--engine`, keep Secret values in the watch cache |
| `--workers`, `--queue-size`, `--per-worker-qps`, `--timeout` | | as before | passed to `Options.Workers`, `QueueSize`, `PerWorkerQPS`, `Timeout` (seconds) |
| `--action-retry`, `--max-retry`, `--retry-delay` | | as before | `RetryFailed`, `MaxRetries`, `RetryDelay` (seconds, must be above 0) |

### Labels, annotations, RBAC

| Name | Where |
| --- | --- |
| `trigger.oam.dev/name` | label on a worker Deployment, the TriggerService's name |
| `trigger.oam.dev/migrated-from` | annotation on an `ActionDefinition` copied from a `Definition` |
| `trigger.oam.dev/cel-expressions` | annotation opting a TriggerService into `$( )` expressions (unchanged) |
| `kubectl.kubernetes.io/last-applied-configuration` | dropped from the watch cache and from copies |
| `config/manager/role.yaml` | adds `core.oam.dev` `actiondefinitions` (create, get, list, update, watch) and `definitions` (get, list, watch) |

### Log lines

The engine logs through logrus with a field `engine` of `watch-pool`, `poll-pool` or `trigger`. A GVR prints as
`schema.GroupVersionResource.String()` gives it, `<group>/<version>, Resource=<resource>`, so a Secret watch on the hub
logs `watching /v1, Resource=secrets in cluster local`.

| Level | Text | When |
| --- | --- | --- |
| Info (`watch-pool`) | `watching %s in cluster %s` | an informer starts: the first subscription to a key, or at `Start` for those made before it |
| Info (`watch-pool`) | `stopped watching %s in cluster %s: no trigger wants it` | the last subscription goes |
| Warn (`watch-pool`) | `cannot watch %s %s in cluster %s yet, trying again every %s: %s` | apiVersion, kind, cluster, `RetryInterval`, mapping error |
| Error (`watch-pool`) | `cannot compute changed fields for an update of %s, handling it without: %s` | the merge patch failed |
| Info (`poll-pool`) | `polling %s` | a shared poll starts (its key) |
| Info (`poll-pool`) | `stopped polling %s: no trigger wants it` | its last trigger goes |
| Warn (`poll-pool`) | `poll of %s failed: %s` | a poll errors |
| Error (`trigger`) | `trigger %s of %s: %s` | a Shaper (`source: ...`) or filter (`filter: ...`) error; owner as `Kind/namespace/name` |
| Info (manager) | `deleted worker %s/%s: TriggerService %s now runs in the manager` | an old worker goes |
| Info (manager) | `copying Definitions in vela-system to ActionDefinitions` | the legacy controller is set up |
| Info (manager) | `copied Definition to ActionDefinition` with keys `definition`, `result` (`created` or `updated`) | a copy is written |
| Info (manager) | `ActionDefinition of this name already exists, Definition not copied` with key `definition` | `kept` |
| Info (kubetrigger) | `copied %d Definitions to ActionDefinitions` | the startup copy wrote any |
| Warn (kubetrigger) | `cannot copy Definitions to ActionDefinitions: %s` | it failed |
| Info / Error (kubetrigger) | `trigger %s is suspended` / `trigger %s cannot start: %v` | per trigger at start |

The benchmark asserts none of these: it checks pods, memory, watch streams and EventListeners. They are what to look
for when a trigger does not fire.

There are no conditions, finalizers or Events on this branch: `OnFiring` exists for importers (KubeVela emits Events
from it), and the manager does not set it. The `trigger.oam.dev/trigger-service-finalizer` constant is gone.

## Interfaces

| With | Through | Rule at the seam |
| --- | --- | --- |
| KubeVela Application triggers | `engine.New/Start/Sync/Remove/Status/Check/Evaluate` | the engine knows nothing of who owns a trigger; KubeVela names its owner `Application`, builds `Recorded` from `status.triggers`, writes status from `OnChange`, sets the 10s default debounce; it calls no `Emit` (an Application's phase is watched through `app-event`) |
| KubeVela `TriggerDefinition` sources | `engine.Shaper`, `engine.PollTarget`, `engine.ParseSource` | KubeVela compiles a `TriggerDefinition`'s `watch`, `poll` or `schedule` into a `Source` and hands its template as the `Shaper`; a watch on `vela-system` sets `Hide`, so the Application sees only the output |
| KubeVela admission | `engine.Check` | the same refusals a `Sync` would give, before a controller runs it |
| `vela def test` (`test.#Trigger`) | `engine.Evaluate` | same context builders as a live firing; debounce, cooldown and concurrency are left out |
| cluster-gateway | `multicluster.WithCluster`, `ForCluster` | every list and watch names its cluster; discovery per remote cluster |

## Dependencies

kube-trigger off upstream `main` f449e60: Go 1.27.1, `k8s.io/client-go` v0.37.1, `sigs.k8s.io/controller-runtime`
v0.25.2, `cuelang.org/go` v0.14.1, `github.com/kubevela/pkg` v1.11.1-0.20261008070215-80dd3658496b (cuex,
multicluster), `github.com/robfig/cron/v3` v3.0.1. No `go.mod` change on either branch; kubevela/pkg's `Definition`
type is no longer imported. KubeVela pins the fork's commit through a `replace` in a `Chore:` commit until #96 merges.

## Tests

Unit tests, all `go test` (envtest not needed; fake dynamic and controller-runtime clients):

| File | Covers |
| --- | --- |
| `pkg/engine/engine_test.go` | two owners share one watch; swap in place when only the action changes; the watch moves when the source does; create fires only for objects made after the trigger; name and label match; Secret values hashed with `changed` still showing; label change leaves data unchanged; hashing idempotent; debounce once per burst; schedule fires and reports next; Forbid; kind not installed waits; `Sync` refusals; `Emit`; cooldown; shared polls (first sight, two owners, late owner, refusal, failure, missed while nothing ran, quiet when nothing changed, new source ignores the old record); debounce keeps the last event the Shaper fires; refused watch and refused watch call are Waiting |
| `pkg/engine/firing_test.go` | stopped and replaced triggers drop queued firings; retries record one result and keep Forbid closed; zero retries runs once; negative retry interval; firing reported at hand-off; baseline-only poll reported; late owner fires on what it missed; faster subscriber wakes a slow poll; `Observed` copied; `Check` refuses what can never fire; serial order kept; Shaper decides and records; `Evaluate` runs the Shaper |
| `pkg/engine/history_test.go` | last five newest first; drops recorded; History copied; `OnFiring` once per firing; start from recorded; record read only when made |
| `pkg/engine/lifecycle_test.go` | kind installed later; delete fires; cluster-scoped kinds; CEL filter; failing filter keeps nothing; cache trims; transform passes other objects; full queue drops; removal cancels debounce; `Sync` drops absent triggers; recorded history capped; time zones; namespace rule; `New` needs clients; option defaults; incomplete sources; poll default interval |
| `pkg/engine/evaluate_test.go` | resource update (value rotation fires, label change does not); hashing as the watch does; source matched first; poll, owner, schedule; refusals; context equals a live firing's; poll states; every resource branch; `context.old`; `changes`; `Hide` |
| `pkg/engine/source_test.go`, `meta_test.go` | `ParseSource` incl. an object `RawExtension` and inline `TZ=`; `FromMeta` timing and unknown sources |
| `pkg/filter/filter_test.go` | `changed` on create and update, labels, integers kept; `BenchmarkApplyFilter` and `BenchmarkCompiledFilter` |
| `pkg/definition/definition_test.go`, `legacy_test.go` | `LoadAction`, `LoadTrigger`; copy under the new name, follow changes, never touch one not copied, prefixed outranks, skip what was never read, `MigrateAll` with and without the CRD, attributes and annotations, labels and large numbers |
| `controllers/triggerservice/engine_test.go` | runs in the engine with no Deployment; bad trigger reported; old worker deleted; a worker takes triggers out of the engine; deleted TriggerService leaves; suspended does not run; failing counted; restart keeps recorded status |
| `controllers/triggerservice/engine_review_test.go` | duplicate name; failed trigger keeps record; old worker before engine; leaving clears status; Notify coalesces; ignores other owners; `forwardStatus` stops; unchanged status not written; unreadable source reported |
| `controllers/triggerservice/definitions_test.go`, `worker_test.go`, `cel_expressions_test.go` | an `ActionDefinition` reconciles its users; a worker when another namespace has one of the name; CEL opt-in and the built-in worker template |
| `controllers/legacydefinition/controller_test.go` | a Definition is copied |
| `cmd/manager/clients_test.go` | a remote cluster's kinds resolve against that cluster, never the hub |
| `pkg/cmd/engine_test.go`, `copy_test.go` | config file runs in the engine; flags reach `Options`; zero retry delay refused; a forbidden copy is logged, not fatal |
| `pkg/action/builtin_actions_test.go` | the built-in `ActionDefinition`s compile and run |

`pkg/workqueue` tests fail under `-race` on upstream main as well; #96 does not touch them.

### Live checks (k3d)

Run on #96 before the `ActionDefinition` rename (unit tests cover the rename): a TriggerService with a cooldown and a
suspended trigger, the manager restarted between changes, history and cooldown kept across it; `Definition`s copied
at startup, one applied later copied and its edit followed, a hand-written definition of the same name left alone; a
TriggerService firing an action through its definition; one naming a worker getting its Deployment. KubeVela's
Application triggers run on the stacked branch with their own e2e.

## Benchmark: a worker per TriggerService against the engine

One k3d node (110 pods cap, so 50 teams rather than 100), arm64, k3s with traefik disabled, metrics-server on.

| | worker per TriggerService (main f449e60) | engine (#96) |
| --- | --- | --- |
| pods | 50 | 0 (the manager only) |
| memory, workers + manager | 725 MiB | 17 MiB |
| Secret WATCH streams on the API server | 55 | 6 (5 are k3s's own) |
| team-7's Secret update reaches team-7, and not team-8 | yes | yes |
| editing team-3's TriggerService | its pod restarts | nothing restarts |

To rerun, with [`examples/engine-bench/`](examples/engine-bench/) (needs k3d, kubectl, Docker and Go 1.27.1):

```sh
export BASE_SRC=<kube-trigger checkout at upstream main f449e60> SRC=<kube-trigger checkout at the engine branch>
examples/engine-bench/build.sh arm64   # kt-bench/manager:base, kt-bench/worker:base, kt-bench/manager:engine
examples/engine-bench/bench.sh base 50
examples/engine-bench/bench.sh engine 50
examples/engine-bench/bench.sh down
```

| File | What it is |
| --- | --- |
| `build.sh` | `CGO_ENABLED=0 GOOS=linux go build` of `./cmd/manager` and `./cmd/kubetrigger` from `BASE_SRC`, and `./cmd/manager` from `SRC`, each packaged by the Dockerfiles below |
| `Dockerfile.manager` | `alpine:3.24`, the binary at `/manager`, `USER 65532` (the Deployment sets `runAsNonRoot`), entrypoint `/manager` |
| `Dockerfile.worker` | the same with `/kube-trigger` as entrypoint: the worker template passes arguments only |
| `trigger-role.yaml` | the worker ServiceAccount `kube-trigger` in vela-system, bound to `cluster-admin` (as kube-trigger ships it) |
| `bench.sh` | the run below; each mode installs CRDs, definitions, RBAC and the manager from its own checkout, since main reads `Definition`s and the engine branch `ActionDefinition`s |

The images the published numbers came from were not kept; these Dockerfiles rebuild the same shape (alpine plus the
static binary). The numbers above were taken on #96 before the `ActionDefinition` rename, when both modes could share
one checkout's definitions. Each run:

1. Deletes every TriggerService, every `team-*` namespace and the manager; applies `config/crd` (server side),
   `config/definition`, `config/manager/rbac.yaml` and `trigger-role.yaml`, and the manager Deployment with its image
   swapped.
2. Applies, for i in 1..50 (base adds `worker: {properties: {image: <worker:base>}}` to each spec; every
   TriggerService has its own name, since main finds workers by name across namespaces):

   ```yaml
   apiVersion: v1
   kind: Namespace
   metadata: {name: team-$i}
   ---
   apiVersion: v1
   kind: Secret
   metadata: {name: db-creds, namespace: team-$i}
   stringData: {password: start}
   ---
   apiVersion: standard.oam.dev/v1alpha1
   kind: EventListener
   metadata: {name: db-creds, namespace: team-$i}
   ---
   apiVersion: standard.oam.dev/v1alpha1
   kind: TriggerService
   metadata: {name: redeploy-$i, namespace: team-$i}
   spec:
     triggers:
       - source:
           type: resource-watcher
           properties: {apiVersion: v1, kind: Secret, namespace: team-$i, events: [update]}
         action: {type: record-event}
   ```
3. Base waits for 50 ready workers (`-l trigger.oam.dev/name`); both then wait 45s for watches to settle.
4. Counts `team-*` pods, sums `kubectl top pods` for `team-*` and `kube-trigger-manager`, and sums
   `apiserver_longrunning_requests{resource="secrets",verb="WATCH"}` from `/metrics`.
5. Patches team-7's Secret (`password: rotated`), waits up to 60s for team-7's EventListener to hold an event, and
   checks team-8's holds none.
6. Adds `filter: context.event.type == "update"` to `redeploy-3`, waits 10s, and counts team-3 pods aged in seconds.
7. Prints one line; exits 1 if team-7 did not fire or team-8 did.

## Decisions

| Chosen | Rejected, and why |
| --- | --- |
| Full-object informers with a trimming transform | metadata-only informers: filters read `data` and `status`, and `changed` needs both copies |
| Secret values hashed by default | keeping them: 100 namespaces' Secrets in plain text in one process; `--keep-secret-data` for those who need it |
| `spec.worker` kept as an opt-in dedicated pod | removing workers: some want a separate pod or account |
| One engine Sync per owner, diffed by source | restarting watches on any change: an edit cost a pod restart and a relist |
| `ActionDefinition` and `TriggerDefinition`, kube-trigger's own kinds in `core.oam.dev` | the generic `Definition`: `kubectl get def` reads as any KubeVela definition, `vela def` never sees it |
| Copy `Definition`s for one release | a clean break (first built, 01fe87a), then reversed so an addon's old Definitions keep working; no dual read |
| Worker template built in | `spec.worker.template`: never a choice a user made |
| Duplicate names reported at runtime | a CEL admission rule: generated `trigger-<index>` names make it awkward |
| Engine has no default debounce | the caller sets one (KubeVela 10s) |

Open: an object changed while no engine runs fires no watch trigger; missed cron runs are not made up (KEP open
question 1; the extras' `catchUp` is one answer for schedules). catalog's `addons/kube-trigger` still ships the
`definitions.core.oam.dev` CRD and needs its own follow-up.

## Engine extras (built locally, not agreed)

kube-trigger `feat/engine-extras` at **a82c98c**, five commits on `feat/engine` 2a206f1, local only, no PR, awaiting a
verdict. It sits on #96 as it was before `ActionDefinition` (e174019) and before the per-trigger dispatch queues
(52431ac): it uses a single dispatch queue, and actions there are still the `TriggerDefinition` kind of 01fe87a.
Snippets below carry a82c98c. 42 files, 3427 insertions, 121 deletions.

| Commit | Adds |
| --- | --- |
| 800d4be | engine: `webhook-trigger` and `trigger-result` sources, `for`, `dryRun`, cron `catchUp`, `context.trigger`, firing `Event`, `Engine.Collector` |
| b484c44 | `http-request` action, `Previewer` for dry runs |
| 7500973 | manager: `--webhook-bind-address`, Service, Events per firing, metrics registered, loops reported |
| 2adecbc | `kubetrigger test` |
| a82c98c | README and examples |

### API added

`TriggerMeta` gains:

```go
// api/v1alpha1/triggerservice_types.go @ a82c98c
// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('0s')",message="cannot be negative"
For *metav1.Duration `json:"for,omitempty"` // fire once the filter has held this long on one object
DryRun bool `json:"dryRun,omitempty"`        // record what the action would be given, do not run it
```

`TriggerFiring` and `engine.Firing` gain `Event` ("update Secret team-a/db") and `Message` (a dry run's preview).
`Result` gains `DryRun`. `NextFire` also shows when the first object a `for` waits on will have held long enough. A
`cronjob` takes `catchUp` (a duration). Every context gains `trigger: {name, kind, namespace, owner}`.

| Source | Properties | Rules |
| --- | --- | --- |
| `webhook-trigger` | `auth: {type: token \| hmac-sha256, header?, secretRef: {name, key}}`, `eventHeader?`, `events?` | auth is mandatory; the Secret is read from the owner's namespace per request, uncached by the manager and held 5s by the engine; an empty value proves nothing; a token defaults to `Authorization: Bearer`, a signature to `X-Hub-Signature-256` (`sha256=<hex>`); the event comes from `eventHeader`, else `X-GitHub-Event`, `X-Gitlab-Event`, `Ce-Type`, else `received` |
| `trigger-result` | `triggers`, `results?` (Succeeded, Failed, Dropped; default Succeeded and Failed) | fires on another trigger of the same owner's result; `engine.Loops` refuses triggers that hear their own result, directly or through others: `listens for its own result: a <- b <- a` |

```go
// pkg/engine/webhook.go @ a82c98c
// WebhookHandler serves the webhook triggers of owners of one kind at
// /<namespace>/<owner>/<trigger>. A request is answered 202 once its trigger
// has the event, before the filter and action run. One that names no webhook
// trigger and one that fails its check are both answered 401, so a caller
// cannot tell which triggers there are.
func (a WebhookAuth) verify(proof string, secret, body []byte) bool {
	if a.Type == WebhookAuthHMAC {
		got, err := hex.DecodeString(strings.TrimPrefix(proof, "sha256="))
		...
		mac := hmac.New(sha256.New, secret)
		_, _ = mac.Write(body)
		return hmac.Equal(got, mac.Sum(nil))
	}
	got, want := sha256.Sum256([]byte(proof)), sha256.Sum256(secret)
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}
```

Webhook answers: `405 POST only`, `413 the body is over 1MiB`, `400 cannot read the body`, `401 unauthorized`,
`415 the body must be application/json`, `400 the body is not JSON`, `202` accepted. A Secret that cannot be read is
the trigger's `Waiting`: `cannot check the last request: <error>`.

`for` refusals: `for cannot be negative`, `for needs a source that watches resources`,
`a trigger with for follows an object's state: leave out the source's events`, `for and debounce cannot be used together`,
`for needs a filter: the state that has to hold`. Its filter runs on the watch path, not a dispatch worker, so an
object's states are judged in order. `catchUp` fires once when a trigger starts from recorded status and a run came
due while no engine ran, no longer ago than `catchUp` (`a schedule's catchUp cannot be negative`).

### http-request

Built into the engine (`pkg/action/http.go`), since it reads Secrets in its trigger's namespace. Properties: `url` or
`urlFrom: {name, key}` (exactly one), `method`, `header`, `headerFrom: {<header>: {name, key}}`, `body`. It follows no
redirects, refuses loopback and link-local addresses (`address %s is not allowed: it is local to kube-trigger or its node`),
and leaves the URL and response body out of errors (`the request failed: ...`, `the server answered <status>`). A dry
run previews up to 512 bytes of its rendered properties.

### Manager

| Setting | Value |
| --- | --- |
| `--webhook-bind-address` | empty receives none, and a trigger with a webhook source does not start; `config/manager/deployment.yaml` sets `:8082` and container ports `metrics` 8080 and `webhooks` 8082; `config/manager/webhook-service.yaml` adds Service `kube-trigger-webhooks` port 80 to `webhooks` |
| Path | `/hooks/<namespace>/<triggerservice>/<trigger>`, served on the leader only |
| Events | on the TriggerService, recorder `kube-trigger`: `Normal TriggerFired` `trigger %s fired on %s`; `Warning TriggerFailed` `trigger %s failed on %s: %s`; `Normal TriggerDropped` `trigger %s dropped %s: %s`; `Normal TriggerDryRun` `trigger %s on %s would run %s`; action `Run <trigger>` (128 bytes), note first line up to 1024 bytes. The action names the trigger because client-go folds events alike in reason and action |
| Metrics | `kube_trigger_firings_total{owner_kind, owner_namespace, owner, trigger, result}`, `kube_trigger_action_duration_seconds{owner_kind, result}` (buckets 0.01 x3, 9), `kube_trigger_watch_triggers{watch}`, `kube_trigger_poll_triggers{poll}`, `kube_trigger_pending_events`; series of a removed owner are dropped |
| `--engine=false` | refuses `dryRun` and `for` (`trigger %s: dryRun and for need the engine`), since the old loop would run the action at once |

### kubetrigger test

`kubetrigger test -f triggers.yaml -e events.yaml [-d config/definition]` runs triggers over written events with no
cluster and no action run. Outcomes per trigger and case: `Fires`, `Filtered`, `Skipped`, `Invalid`; a case's
`expect` checks them and the command exits 1 on any difference. A case is exactly one of `resource`, `webhook`,
`result` and `schedule`.

```yaml
# examples/test-on-failure.yaml @ a82c98c, over examples/triggerservice-on-failure.yaml
cases:
  - name: settings change
    resource:
      type: update
      old: {apiVersion: v1, kind: ConfigMap, metadata: {name: app-settings, namespace: default}, data: {color: blue}}
      new: {apiVersion: v1, kind: ConfigMap, metadata: {name: app-settings, namespace: default}, data: {color: green}}
    expect:
      copy-settings: Fires
      record-failure: Skipped
  - name: the copy fails
    result:
      trigger: copy-settings
      result: Failed
      error: not found
      context: {data: {metadata: {name: app-settings}}}
    expect:
      record-failure: Fires
```

### Tests and proof

`pkg/engine/webhook_test.go`, `hold_test.go`, `result_test.go`, `pkg/action/http_test.go`, `pkg/cmd/test_test.go`,
`pkg/config/engine_only_test.go`, `controllers/triggerservice/engine_extras_test.go` (Events, e.g.
`Normal TriggerFired "Run rotate" "trigger rotate fired on update Secret team-a/db"`). A k3d demo (`up`, `run`,
`down`, building its own image) passed every check on its last run.

### Open in the extras

- A `for` that still holds is reported again after a manager restart.
- Webhooks have no replay protection and are served by the leader only.
- `http-request` can reach in-cluster services; dry-run messages show rendered properties.
- For KubeVela to re-pin onto it: admission should call `engine.Loops`, since `Sync` errors on loops; webhooks need
  `Options.Secrets`; kubevela's `TestBuildRefuses/an_unknown_source` uses `webhook-trigger` as its unknown type and
  would fail.
- It needs rebasing onto `ActionDefinition` and the per-trigger dispatch queues before it can stack on #96's head.

# KEP-2.34: build specification

How to build what the [README](README.md) designs: types, grammar, flows, settings, messages and files. The contract
schemas are in [contracts.md](contracts.md).

**Status: proposed. Nothing here is built.** Statements about existing code were checked against upstream master at the
end of December 2026. Where this file had to choose something the README's decisions don't settle, the choice is
numbered P1 to P22 and listed in [Proposed choices](#proposed-choices); those are not agreed yet.

- [Files and build order](#files-and-build-order)
- [Markers](#markers)
- [Addon metadata](#addon-metadata)
- [The in-use guard](#the-in-use-guard)
- [`+secretRef` at render](#secretref-at-render)
- [References](#references)
- [Component providers](#component-providers)
- [Dependencies](#dependencies)
- [Retention and existing installs](#retention-and-existing-installs)
- [Requirements and injection](#requirements-and-injection)
- [Settings](#settings)
- [Messages](#messages)
- [CLI and VelaUX](#cli-and-velaux)
- [Tests and the live scenario](#tests-and-the-live-scenario)
- [Proposed choices](#proposed-choices)

## Files and build order

Each row builds and passes its tests without the rows below it.

| Order | Phase | Files | What for |
| --- | --- | --- | --- |
| 1 | 1 | `pkg/schema/markers/parse.go` (new), `pkg/schema/hints.go` | one parser for every enforced marker; `parseDoc` lifts the marker lines out of descriptions. A package of its own that imports nothing of KubeVela's: `pkg/schema` imports `pkg/appfile`, which needs the markers too |
| 2 | 1 | `pkg/schema/markers/check.go` (new) | `CheckValues`: old and new values against markers, no cluster access |
| 3 | 1 | `pkg/webhook/core.oam.dev/v1beta1/application/markers.go` (new), `immutable.go` | the check on Applications |
| 4 | 1 | `pkg/webhook/config.oam.dev/v1alpha1/config/validating_handler.go` | the check on Configs |
| 5 | 1 | `pkg/addon/parameter_markers.go` (new), called from `enableAddon` (`pkg/addon/addon.go`) and the addon component's renderer (`pkg/addon/service/renderer.go`) | the check on addon parameters |
| 6 | 1 | `pkg/addon/conditions.go`, `lifecycle.go` (new), `plan.go`, `conditions_lint.go` | read, plan and lint the new `metadata.cue` blocks |
| 7 | 1 | `pkg/addon/inuse.go` (new) | `CheckInUse`: everything using an addon, on every cluster it's on. In `pkg/addon`, since it uses that package's plan and usage checks and `DisableAddon` calls it |
| 8 | 1 | `pkg/webhook/core.oam.dev/v1beta1/application/addon_delete.go` (new), the chart, `hack/debug-webhook-setup.sh`, `cmd/core/app/server.go` | the DELETE webhook. The webhook and the controller don't import `pkg/addon` today; `server.go`, which does, hands both the check as a function |
| 9 | 1 | `application_controller.go` (`handleFinalizers`), `pkg/oam/labels.go` | the finalizer |
| 10 | 1 | `pkg/addon/helper.go` (`DisableAddon`), `references/cli/addon.go` | the CLI on the same check |
| 10a | 1 | `pkg/controller/.../application/secret_refs.go` (new) | the render check for `+secretRef` |
| 10b | 1 | `pkg/cue/cuex/providers/addon/addon.go`, `pkg/addon/service/api/api.go`, `vela-templates/definitions/internal/component/addon.cue` | `forceMutate` on the `addon` component |
| 10c | 1 | `pkg/config/factory.go`, `pkg/workflow/providers/config` | `#ReadConfig` and a `+sensitive` property |
| 11 | 2 | `apis/core.oam.dev/common/types.go`, `pkg/refs/` (new) | `status.references`; the resolver |
| 12 | 2 | `pkg/controller/.../application/generator.go`, `pkg/cue/process/{handle,keyword}.go`, `pkg/webhook/.../application/validation.go` | `context.refs` in the render and at admission |
| 13 | 2 | `pkg/addon/render.go`, `pkg/definition/cuetest/` | `context.refs` in addon templates and in tests |
| 14 | 3 | `apis/core.oam.dev/v1beta1/{componentdefinition,traitdefinition}_types.go`, `pkg/controller/.../application/provides.go` (new) | component providers |
| 15 | 3 | `pkg/addon/dependency_step.go` (new), `pkg/cue/cuex/providers/addon/`, `vela-templates/definitions/internal/workflowstep/check-addon-dependencies.cue` | the dependency wait |
| 16 | 3 | `pkg/addon/retention.go`, `existing.go` (new) | generated garbage-collect rules; the existing-install check |
| 17 | 4 | `pkg/addon/offerings.go` (new), `pkg/addon/intf/` (new) | `+require`, `+inject` |

After changing `apis/`: `make generate manifests`, then `kubevela-core-api` at the next release. No other repo changes for
phases 1 and 2 except VelaUX and the docs. Repos: kubevela for all of it, velaux for the screens, catalog for the
contracts and the addons that move.

## Markers

### Grammar

A marker is one whole comment line on a field:

```ebnf
marker = "+" name [ "=" value ] { ";" option } ;
name   = "ref" | "secretRef" | "sensitive" | "immutable" | "confirm" | "platformOnly" | "perCluster" | "require" | "inject" ;
option = key "=" value ;
```

- Space around each part is trimmed. The name must match in full, so `+secretRef-foo` is not `+secretRef`.
- A value can't contain `;`. **`where` is the exception**: it must be the last option, and takes the rest of the line, so
  a CEL expression needs no escaping.
- `scope` takes a comma-separated list. An option given twice, an unknown option, or one marker twice on a field is an
  error.
- `+confirm`'s text is `[a-z0-9-]{3,63}`.

| Marker | Value | Options | Type the field must have |
| --- | --- | --- | --- |
| `+ref` | `kind:[<group>/]<version>/<Kind>`, `config:<template>`, `capability:<name>[@<version>]` | `scope`, `ready`, `where` | a struct with `name: string`; `namespace?: string` for a namespaced target; `component?: string` to allow a sibling |
| `+secretRef` | unset, or the keys it needs, comma-separated | | `string` (the Secret's name), or `{name: string, key?: string}` |
| `+sensitive` | unset, or the sibling field to use instead | `enforce=refuse` (default) or `warn` | `string` |
| `+immutable` | none | | any |
| `+confirm` | the text | | any with a default |
| `+platformOnly` | none | | any |
| `+perCluster` | none | | any, addon parameters only |

`+sensitive` can't sit with `+ref` or `+secretRef` (one holds a value, the others a name), nor on a field with a non-empty
default. `+confirm` with `+immutable` is refused: a field that can't change has nothing to confirm. Any other pair is
allowed, and each is checked on its own.

### One parser

```go
// pkg/schema/markers/parse.go, package markers

// Marker is one enforced marker on a parameter field.
type Marker struct {
	Name    string            // "ref", "secretRef", ...
	Value   string
	Options map[string]string
	// Path is the field's, dotted. A list element shares its list's path with
	// "[]" added, "users[].password"; a pattern's is "*", "labels.*".
	Path string
	Pos  token.Pos
}

// Markers returns the markers of block ("parameter", or "template.parameter" in
// a ConfigTemplate). A template that does not parse, a malformed marker, or one
// that sits where the walk does not reach is an error, never an empty result.
func Parse(template, block string) ([]Marker, error)
```

KubeVela has three readers of comment markers today: the syntax walk in `pkg/schema/immutable.go`, `parseDoc` in
`hints.go` and `RetrieveComments` in `pkg/cue/convert.go`. Enforcement uses the new one only, and
`ImmutableFieldsFromTemplate` becomes a call to it.

**Where it looks.** Nested structs, list elements, `[string]:` patterns, every branch of a disjunction, and fields added by
`if` and `for`. `collectSensitivePaths` (`pkg/sources/source_sensitive.go`) is the nearest walk today; it has no patterns or
disjunctions, and writes a list's path without `[]`. A marker applies when its field is set, whichever branch was taken. It doesn't follow `parameter: #X` or a field
typed by a `#Definition`. So nothing is silently unenforced, any enforced marker in the file that the walk did not
reach is an error, naming its line. **One exception:** `+sensitive` in a SourceDefinition's `schema:` or `output:`, which has a
meaning of its own (below) and which the shipped `vela-config` source uses.

**Failing.** `immutable.go` returns no markers when a template doesn't parse, so its check passes. The new one returns the
error: definition admission refuses such a definition, and an Application using one already stored is refused with the
definition's name.

**`extends`.** A definition has its own markers and those of every ancestor, applied to what each ancestor receives, as
`checkAncestorImmutableParams` does for `+immutable`. A child can add markers and can't drop one. That function covers
components and traits only, and skips a definition it can't load; both change here: policies and steps are covered, and one that
can't be loaded refuses the update, except on a write that leaves its properties as they were.

**The existing `+sensitive`.** SourceDefinitions already honour `// +sensitive` in their `schema:` and `output:` blocks,
where it redacts a value from status. This one is read in `parameter:` only. The blocks don't overlap, so both stand.

### Checking values

```go
// pkg/schema/markers/check.go

type CheckInput struct {
	Old, New map[string]any    // Old is nil on create
	Markers  []Marker
	Defaults map[string]any    // by path; a field without one is absent
	Platform bool              // the writer is the platform: +platformOnly passes
	Confirmed map[string]string // path to text, given with this write
	Forced   map[string]bool   // +immutable paths let through
}
type Violation struct {
	Path, Marker, Message string
	Warn                  bool
}
func CheckValues(in CheckInput) []Violation
```

| Marker | A violation when | Not a violation |
| --- | --- | --- |
| `+sensitive` | the new value is a non-empty string, a `$(...)` expression included, since what it resolves to is rendered too | absent or empty; an update that leaves the stored value as it is, which warns |
| `+immutable` | the old value was set and the new one differs or is gone | setting a field for the first time, as today. `Defaults` is not consulted, so a change away from a default is a first set |
| `+confirm` | the effective value (the default where unset) changed to one that isn't the default, and `Confirmed` has no matching text | changing back to the default; removing the field |
| `+platformOnly` | the effective value isn't the default, or is set where there is no default, and `Platform` is false | an update that leaves the stored value as it is, which warns |

A message about a field that is also `+sensitive` never quotes the value: it prints `***`. List elements compare by index.

`CheckInput` and `Violation` use paths from the parameter's root, with list indexes as numbers (`users.0.password`); a marker's
`users[].password` matches each. The webhook strips and adds the `components.<name>.properties.` in front.

### Where each surface is checked

| What a person writes | Checked in | `Platform` | Notes |
| --- | --- | --- | --- |
| component, trait, policy and step properties of an Application | the Application webhook, CREATE and UPDATE | the Application is in the system namespace | the walk of `ValidateImmutableFields`. Traits still compare by index |
| what an override policy sets | the same, against the overridden component's definition | the same | and again at render, on the final properties, for `+sensitive` and `+platformOnly`. Render is the authority |
| addon parameters: CLI, VelaUX, the `addon` component | `pkg/addon/parameter_markers.go`, before anything renders | the **requesting** namespace is the system namespace (`AddonRequest.Namespace` for a component) | see below |
| a Config's `spec.properties` | the Config webhook, against its template | the Config is in the system namespace | a `+sensitive` property must come through `spec.propertiesFrom`, and since a Config takes one or the other, so do the rest of its properties. `+immutable` compares `spec.properties` only |

**Addon parameters are not on the Application.** They're in the Secret `addon-secret-<addon>` (`Addon2SecName`), so
admission of the addon's Application can't see them. The check runs in the code every enable goes through, against
`installedParameters`. Someone who writes the *rendered* addon Application by hand bypasses it, as they bypass
the addon's parameters altogether. An `addon` component is rendered as an empty placeholder at admission, so its
violations show on the component at render, not on `kubectl apply`. One that only warns becomes a Warning Event,
`ParameterWarning`, on the parent Application, once per revision.

**Reading a Config back.** `config.#ReadConfig` already refuses a Config that uses `propertiesFrom`. For one stored before its
template gained the marker, with the value still in `properties`, it returns the rest and leaves the marked property out,
with `secret: <name>` beside them. An enabled `capability` Config never meets this: contracts hold no values.

**The system namespace** is `oam.SystemDefinitionNamespace` everywhere, `vela-system` unless
`--system-definition-namespace` says otherwise.

### Bypasses

| Marker | How | Recorded |
| --- | --- | --- |
| `+immutable`, Application | the annotation `app.oam.dev/force-param-mutations: "true"`, as today: every field at once | it's the annotation |
| `+immutable`, addon | `--force-mutate <path>=<new value>`, repeatable; the component's `forceMutate: [...string]`, in the same form | `addons.oam.dev/forced-parameters`, the paths, comma-separated. It lets through that one value, so an entry left in an `addon` component doesn't cover the next change. For a struct or list the value is JSON |
| `+confirm`, Application | the annotation `app.oam.dev/confirm`, a JSON object of path to text | an entry counts **only on the write that adds or changes it** (P9), so one left in git doesn't cover the next change |
| `+confirm`, addon | `--acknowledge <path>=<text>` | `addons.oam.dev/acknowledged` |

```yaml
metadata:
  annotations:
    app.oam.dev/confirm: '{"components.storage.properties.wipeOnDelete": "yes-really-destroy-data"}'
```

A key per path (`confirm.oam.dev/<component>.<path>`) doesn't work: an annotation name stops at 63 characters, and
component names may hold dots. Paths are `components.<name>.properties.<path>`,
`components.<name>.traits.<index>.properties.<path>`, `policies.<name>.properties.<path>` and
`workflow.steps.<name>.properties.<path>`.

**`--acknowledge` takes three kinds of name.** One with `=` is a confirmation. One without is a breaking upgrade boundary
(KEP-2.33) or a retention entry, and lint refuses an addon that uses one name for both. A name that matches nothing is
ignored, as today.

## Addon metadata

### Types

```go
// pkg/addon/conditions.go: two fields join Conditions
	Provides  []ConditionalProvide `json:"provides,omitempty"`
	Lifecycle *Lifecycle           `json:"lifecycle,omitempty"`

// ConditionalProvide is a provides entry.
type ConditionalProvide struct {
	Capability string `json:"capability"`       // required
	Version    string `json:"version"`          // required, e.g. v1alpha1
	Via        string `json:"via,omitempty"`    // a ComponentDefinition's object name, or crate/line/name; no globs
	Conditional `json:",inline"`
}

// ConditionalDependency gains these. Exactly one of Name and Capability is set.
type ConditionalDependency struct {
	Dependency  `json:",inline"`                        // Name, Version, and now Registry
	Capability  string `json:"capability,omitempty"`    // Version is then the contract's version, and required
	Parameter   string `json:"parameter,omitempty"`     // path of the +ref; exactly one of these two with Capability
	Require     string `json:"require,omitempty"`       // name of the +require field
	Optional    bool   `json:"optional,omitempty"`      // Name only
	Conditional `json:",inline"`
}

// pkg/addon/lifecycle.go
type Lifecycle struct {
	InUse     []InUseEntry     `json:"inUse,omitempty"`
	Retention []RetentionEntry `json:"retention,omitempty"`
	Existing  *ExistingInstall `json:"existing,omitempty"`
}
type InUseEntry struct {
	Kind       string   `json:"kind"`                 // [<group>/]<version>/<Kind>, required
	Namespaces []string `json:"namespaces,omitempty"` // unset: all. Ignored for a cluster-scoped kind
	Where      string   `json:"where,omitempty"`      // CEL over object, compiled when the file is read
	Conditional `json:",inline"`
}
type RetentionEntry struct {
	Name      string            `json:"name"`                // [a-z0-9-]+, unique in the addon
	What      string            `json:"what"`                // required
	Default   string            `json:"default"`             // keep or wipe, required
	Parameter string            `json:"parameter,omitempty"` // a boolean parameter: true keeps, false wipes
	Objects   []RetainedObject  `json:"objects,omitempty"`
	Conditional `json:",inline"`
}
type RetainedObject struct{ Kind, Name, Namespace string } // Kind as in InUseEntry
type ExistingInstall struct {
	HelmReleases []HelmReleaseRef `json:"helmReleases"`         // {name, namespace}, at least one
	OnExisting   string           `json:"onExisting,omitempty"` // refuse (default) or adopt
}
```

`readEntry` (`conditions.go`) returns strings and one list of strings. It's extended to return booleans and lists of
structs, with its wording: `<path>: optional must be true or false`. `checkBlocks` accepts `provides` and `lifecycle`.
The file is data, so a default is applied by the reader and never written as CUE (`onExisting: "adopt"`, not
`*"refuse" | "adopt"`).

### In the plan

The plan is recorded in the annotation `addons.oam.dev/plan`. It's the only thing the guard reads, so it works with the
registry down:

```go
// pkg/addon/plan.go: Plan gains
	InUse     []InUseEntry      `json:"inUse,omitempty"`     // those whose scenario holds
	Retention []PlannedRetention `json:"retention,omitempty"` // name, what, keep (bool), objects
	Provides  []ConditionalProvide `json:"provides,omitempty"`
// PlannedDependency gains Capability, Registry, Optional, and Target {Namespace, Name}
```

`Target` is the reference's resolved value: a name, so safe to record. Resolving it reads the cluster, so it happens
after `PlanAddon`, which still never does. Capability entries are kept out of `pkg.Dependencies`: the installer refuses a
dependency with no name.

### Lint

`LintAddon` gains these. Each fails.

| Finding |
| --- |
| `metadata.cue uses <block>, which needs system.vela ">=1.14.0"; metadata.yaml has <range>` |
| `<path>: +ref=capability:<c> has no dependencies entry with parameter: "<path>"`, and the reverse, `dependencies[<i>]: parameter "<path>" is not a +ref=capability:<c>` |
| `<file>:<line>: +<marker> is on a field KubeVela does not check; markers work on fields written inside parameter` |
| `provides[<i>]: via "<v>" is not a ComponentDefinition this addon ships`, or it doesn't declare the capability |
| `lifecycle.inUse[<i>]: where does not compile: <error>` |
| `lifecycle.retention: "<name>" is also a breaking upgrade boundary; --acknowledge could not tell them apart` |

## The in-use guard

### One check

```go
// pkg/addon/inuse.go
type InUseOptions struct {
	Timeout time.Duration // per cluster
	Limit   int           // matches named per cluster, 5
	// Registry reads the registry for an addon that recorded no definitions, as
	// disable does today. Set by the CLI only; nil skips it.
	Registry *rest.Config
}
type InUseResult struct {
	Dependents   []string  // addons, "spire (scenario cert-manager-ca)"
	Applications []string  // namespace/name, using its definitions
	Consumers    []string  // Applications and addons naming its capability Configs (phase 2)
	Objects      []Match   // Cluster, Kind, Namespace, Name
	More         map[string]bool // clusters with more than Limit
	Unchecked    map[string]string // cluster to why
}
func (r InUseResult) InUse() bool     // any of the first four, or Unchecked, is not empty
func (r InUseResult) Message() string // sorted, so the same state gives the same text
// hub answers for Applications, definitions and plans; clusters for the inUse kinds.
func CheckInUse(ctx context.Context, hub client.Client, clusters client.Reader, app *v1beta1.Application, o InUseOptions) (InUseResult, error)
```

| Rule | Why |
| --- | --- |
| It runs for an addon's **own** Application only, picked with `addonutil.AddonApplications` (kubevela#8165) | everything an addon renders carries `addons.oam.dev/name`, its crate Applications included |
| The four parts all run, and one message lists what each found | someone clearing it sees everything at once |
| Clusters are the hub plus those in `status.appliedResources` | where it's placed now. One it was moved off isn't checked |
| Reads are uncached, through `multicluster.NewClusterReader` (below), as vela-core, with the Application's user cleared from the context | an informer per kind would hold every PersistentVolume in memory |
| Each kind is listed in pages of 500, and stops at `Limit` + 1 matches | the answer is "yes", not a census |
| Objects labelled as this addon's own (`app.oam.dev/name` and `app.oam.dev/namespace`) are skipped | otherwise an addon that ships a CR could never be disabled |
| Objects being deleted count | their finalizers may need the operator that's about to go |
| A kind the cluster doesn't serve is "nothing there" | the CRD is gone, so are its objects |
| `Forbidden`, a timeout or an unreachable cluster goes in `Unchecked`, and blocks | "couldn't look" isn't "nothing there" |
| `where` that errors on an object counts it as a match | fail closed. An author guards optional fields with `has()` |
| `where` has `object` only, and Kubernetes' own cost limit for one call (`PerCallLimit` in `k8s.io/apiserver/pkg/apis/cel`); over it is an error, so a match | one expression can't tie up a delete |
| `checkAddonHasBeenUsed`'s fallback that reads the registry (`findLegacyAddonDefs`) runs in the CLI only | admission can't wait on a registry |

vela-core has no uncached reader that follows the cluster in a context: the manager's `GetAPIReader` always reads the hub, and
its client answers from the cache. This adds one to `pkg/multicluster/utils.go`, a plain client over a rest.Config wrapped
with kubevela/pkg's multicluster transport:

```go
// NewClusterReader reads past any cache, from the cluster its context names: the hub without one.
func NewClusterReader(cfg *rest.Config, mapper meta.RESTMapper) (client.Reader, error)
```

**Under `authentication.enabled`** vela-core is not cluster-admin and can't list arbitrary kinds: such a kind comes back
`Forbidden` and blocks. The chart value `authentication.addonInUseRules`, a list of RBAC rules (default empty), is added
to its ClusterRole for the kinds of the addons a platform uses. On a spoke the read is whatever the cluster gateway's
credential allows.

### Admission

The Application webhook can't take this on as it is: it isn't registered for DELETE, `Handle` decodes `req.Object` first
(empty on a DELETE, so every delete would be refused), and its timeout is 10 seconds. The guard is a webhook of its own
(P6):

```yaml
# validatingWebhookConfiguration.yaml, and the same in hack/debug-webhook-setup.sh
- name: validating.core.oam.dev.v1beta1.addonapplications
  clientConfig:
    {{- include "kubevela.webhookCABundle" ... }}      # both helpers as every other entry uses them
    service: {name: ..., namespace: ..., path: /validating-core-oam-dev-v1beta1-addonapplications}
  {{- include "kubevela.webhookFailurePolicy" ... }}
  admissionReviewVersions: [v1beta1, v1]
  rules:
    - {apiGroups: [core.oam.dev], apiVersions: [v1beta1], resources: [applications], operations: [DELETE]}
  objectSelector: {matchExpressions: [{key: addons.oam.dev/name, operator: Exists}]}
  namespaceSelector: {matchLabels: {kubernetes.io/metadata.name: vela-system}}
  timeoutSeconds: 30        # the most Kubernetes allows
  sideEffects: None
```

The debug script's entry has the same rules with `clientConfig.url`, as its others do. `register_paths_test.go` compares the path
in Go, the chart and the script. With `failurePolicy: Fail` and vela-core down, no addon can be deleted, `--force` included.
That's a change from today, when a delete is a bare delete, but nothing would clean up after it either. The selector keeps every other Application's
delete from depending on vela-core.

```
Handle(req):
  app = DecodeRaw(req.OldObject)
  if app is not the addon's own Application:                    allow
  if annotations[addons.oam.dev/force-disable] == "true":      allow
  if app has the finalizer app.oam.dev/orphan-resource:        allow   # nothing is removed
  if app.deletionTimestamp is set:                             allow   # already going; the finalizer has it
  r = CheckInUse(app)
  if r.InUse(): deny with r.Message(), 403
  allow
```

- A dry-run delete gets the same answer.
- vela-core's own deletes are **not** exempt. Removing an `addon` component deletes the addon's Application, so while the
  addon is in use the parent's garbage collection is refused, retries, and shows the message.
- `vela uninstall --force` sets `force-disable` on each addon first.

### The finalizer

`addons.oam.dev/in-use-guard`, on an addon's own Application whose plan has `inUse` entries.

- **The controller alone adds and removes it**, in `handleFinalizers`, from the recorded plan: added while a live Application's
  plan has entries, removed once it has none. `RenderApp` must not write it. Through the `addon` component an
  Application is applied as a merge patch, where a rendered `finalizers` list replaces the live one and would drop KubeVela's
  own. An addon deleted before its first reconcile has nothing to guard yet.
- **Addons enabled before 1.14** have no `inUse` in their plan, and could not: the `metadata.cue` reader of those
  versions refuses the block. They get the guard on their next upgrade to a version that declares it. The other parts of
  the check (dependents, definitions in use) cover them at admission from the first day.

In `handleFinalizers`, in the deleting branch, **before** the resource-tracker finalizer is looked at:

```
if app has in-use-guard:
  if force-disable == "true" or app has orphan-resource: r = clear
  else r = CheckInUse(app)
  if r.InUse():
     want = condition InUse: True, reason, r.Message()
     if the stored condition's reason or message differs: set it, one Warning Event AddonInUse
     patch status with phase deleting
     requeue after backoff(now - app.deletionTimestamp)
     return, having deleted nothing
  if there was a condition InUse: remove it, one Normal Event AddonReleased
  remove the finalizer and Update
go on to the resource-tracker branch, in the same reconcile
```

```go
// The wait grows with how long the delete has been waiting. It comes from the
// object, so a restart or a changed message doesn't reset it.
func backoff(held time.Duration) time.Duration { return min(max(held/2, 10*time.Second), 5*time.Minute) }
```

- It goes on to garbage collection **in the same reconcile**. Stopping after the update can stall: removing a finalizer doesn't
  change the generation, and `applicationUpdateNeedsReconcile` drops such an update while the phase is `rendering`.
- `Message()` is sorted, so "changed" is a comparison with the stored condition, and no other state is kept between restarts.
- The phase is `deleting`, which `GetAddonStatus` shows as `disabling`.
- `ConditionedStatus` can only set a condition; removing one needs a new `RemoveCondition(type)` in
  `apis/core.oam.dev/condition`.
- KEP-2.15's removal hook comes after it: an addon that's staying never runs the hook that clears its data.
- A **paused** Application, or one another controller version owns, returns before `handleFinalizers` and stays held
  until it's resumed. `--force` doesn't change that; the CLI says so.
- **Setting `force-disable` must wake it.** `applicationUpdateNeedsReconcile` drops annotation changes while the phase is
  `rendering`; it gains a check beside the controller-requirement one, for a changed `force-disable`.
- **Downgrading** to a version without this code leaves a finalizer nobody removes. `hack/downgrade-from-1.14.sh` strips
  it from every addon Application, and the release note says to run it first.

| State | `InUse` condition |
| --- | --- |
| never held | absent |
| held, something uses it | `True`, reason `InUse`, the message |
| held, a cluster couldn't be checked and nothing else was found | `True`, reason `CheckFailed`, the message |
| released | removed |

### `--force`

1. A metadata patch: `addons.oam.dev/force-disable: "true"`. Any other value is ignored. If it's refused, nothing is deleted and
   the error is shown. An Application that no longer validates isn't in the way: an update that leaves the spec as it was is
   let through with its stored problems.
2. Delete. If that fails, the CLI removes the annotation again and reports both errors if it can't.

It skips all four parts, as `--force` does today. Enabling the addon again replaces its annotations, so an old one can't
linger. Anyone who may update the Application may set it: they could remove the finalizer as well.

On a terminating Application the webhook refuses every change but finalizers and a few routing keys. `changesTerminatingApp`
gains one exception, before it calls `withoutRouting`: for an addon's own Application, when the old object lacks
`force-disable` and the new one has it as `"true"`, the key is dropped from the new object before the two are compared. It isn't
added to `withoutRouting`, which strips a key from both sides and would allow removing it or any other value too.

## `+secretRef` at render

Phase 1, without the resolver of phase 2. Admission checks the **shape** only, which the schema mostly does: a name must be a
valid Secret name. Whether the Secret exists is asked at render, on the cluster the component runs on, in
`prepareWorkloadAndManifests`:

```
for each +secretRef set in the component's and its traits' final properties:
  metadata-and-keys GET of <namespace the component is placed in>/<name>, uncached
  not found, or a needed key absent → NotReady{message}: the component waits, as for a component read
```

- The keys needed are the marker's list, or the value's own `key` where it has one.
- Values are never kept: only the key names leave the function.
- Policies and steps get the shape check alone.
- **An addon parameter** is checked by the enabling code, on the hub and each cluster in `clusters`, in the namespace the addon
  installs into (`context.addon.namespace`). A missing Secret only warns there: an addon may make the namespace itself.

## References

### Value

```cue
{name: string, namespace?: string}   // everything but a sibling
{component: string}                  // a component in the same Application
```

**A sibling is named by `component`, not `name`** (P3). With `{name}` for both, a sibling and a Config of one name can't
be told apart, and adding a component would silently move a consumer to another provider. Exactly one of `name` and
`component` is set. An unset `namespace` is the Application's namespace, whatever `scope` says: `scope` limits which
namespaces are accepted and what a picker lists, and never searches.

### Resolver

```go
// pkg/refs/refs.go
type State string // Bound, Pending, Missing, WrongType, Refused
type Reference struct {
	Marker              markers.Marker
	Name, Namespace     string
	Component           string
}
type Result struct {
	State   State
	Value   map[string]any // what context.refs holds; nil unless Bound or Pending
	Hash    string         // of Value
	Message string
}
type Resolver struct {
	Hub      client.Reader                 // Configs
	Clusters client.Reader                  // kind: targets, on the component's cluster
	Siblings func(component string) (view map[string]any, healthy bool, exists bool)
}
func (r *Resolver) Resolve(ctx context.Context, appNamespace, cluster string, refs []Reference) []Result
```

| Target | Found by | Healthy when | `value` |
| --- | --- | --- | --- |
| `kind:` | a live GET of that version on the component's cluster | `resourcehealth.KStatus` says healthy | absent; `kind`, `apiVersion`, `name`, `namespace` only |
| `config:`, `capability:` | GET the Config, and compare its `templateRef` | `status.phase` is `Available` and `observedGeneration` is current | its properties with the template's defaults applied |
| a legacy Config (a Secret, no `Config`) | the label `config.oam.dev/type` | always | as above, unless sensitive |
| `component` | the component, whose definition `provides` the capability | the component is healthy | its [mapping](#component-providers) |

- **A Config of a `sensitive` template** gives `name`, `namespace` and `secret` (the name of its Secret), and no `value`.
- **WrongType** is a Config of another template, or a component that doesn't provide the capability. A `kind:` target is never
  WrongType: an object is looked up by its kind, so one of another kind is just Missing.
- **`where` false** is Missing, saying `<kind> <name> does not match <expression>`.
- **Refused**: a namespace that is neither the Application's nor the system namespace, or one `scope` leaves out. For a
  Config, `AllowConfigAccess` is asked as well, and may refuse further (a namespace-scoped template's Config in `vela-system`). Its
  wider case, a user who may read the other namespace, isn't taken up: KEP-2.37's `read` is what opens that.

### `context.refs`

At the path of the parameter, with a list where the parameter is one:

```cue
context: refs: {
	datastore: {kind: "Config", name: "orders-db-postgres", namespace: "payments", value: {...}}
	issuer:    {kind: "ClusterIssuer", apiVersion: "cert-manager.io/v1", name: "letsencrypt"}
	stores: [{...}, {...}]
}
```

A reference that isn't set has no field, so a template tests its parameter: `if parameter.datastore != _|_`. There is no
`provider` field: what a consumer may rely on is the contract.

### In the render

It extends the wait that `$(component.<name>)` reads already have. In `prepareWorkloadAndManifests`
(`generator.go`), beside `componentReads().deliver`:

```
for the component, then each of its traits: refs = markers "ref" of its definition, over its final properties
results = resolver.Resolve(...)
record each in status.references
any WrongType or Refused → return an error: the component fails
any Missing or Pending   → return refs.NotReady{message}, which matches celengine.ErrNotReady
else push context.refs, and set app.oam.dev/refs-hash on the workload
```

The component and each trait get a `context.refs` of their own, with their own parameters' paths. Any one not ready holds the whole
component. `+ref` is for components, traits and addon parameters: lint and definition admission refuse it in a policy, a
workflow step or a source, where nothing would resolve it.

`sources.IsComponentReadNotReady` then already makes the component wait: not applied, `healthy: false`, the message in
`status.services[].message`. The workflow step's own backoff retries it.

```go
// apis/core.oam.dev/common/types.go: AppStatus gains References []ReferenceStatus `json:"references,omitempty"`
type ReferenceStatus struct {
	Component string      `json:"component"`
	Path      string      `json:"path"`              // "properties.datastore", "traits.0.properties.issuer"
	Cluster   string      `json:"cluster,omitempty"`
	Target    string      `json:"target"`            // "capability:postgres payments/orders-db-postgres"
	State     string      `json:"state"`             // Bound, Pending, Missing, WrongType, Refused
	Since     metav1.Time `json:"since"`             // when it entered State; survives a restart
	Message   string      `json:"message,omitempty"`
}
```

A component's status is only healthy or not, with a message, so **"failed after the timeout" is the condition
`ReferencesResolved`**: absent with no references, `True` when all are Bound, otherwise `False` with reason `Waiting`,
then `Missing` once a reference has been Missing for `--reference-missing-timeout`, with one Warning Event. The workflow
keeps running and picks the target up when it appears.

| Event | What happens |
| --- | --- |
| a referenced Config changes or appears | the controller watches Configs, and maps each to the Applications whose `status.references` name it, through a field index over `status.references` keyed `<namespace>/<name>`, for Config and capability targets |
| a `kind:` target changes | nothing wakes it: seen on the workflow's retry, or the periodic resync (`--application-re-sync-period`) |
| the resolved value changes after the workflow finished | `app.oam.dev/refs-hash` differs, so the component is re-applied outside the workflow by `reapplyComponents`, unless `app.oam.dev/publishVersion` pins the Application |
| a Bound target goes away | nothing is re-applied: what runs keeps running. The state goes Missing and the component reports unhealthy |
| the Application's revision | refs are not in it, nor in the component's hash: a target's change is not a change to the Application |

**Ordering.** A sibling reference adds an edge as a component read does: in memory, in `StepsWithReadDependencies` and
`ComponentsWithReadDependencies`, never in the stored spec, and left out where it would close a cycle. It's recorded in
the Appfile's dependencies with the new source `DependencySourceReference` (`"reference"`). `readEdges` returns early unless the
Application opted into expressions, and `readDependencies` takes expression sources only: a reference passes both. In a
workflow run in order there's no edge, as for a read, and a sibling applied later is waited for at render until the
workflow's own timeout.

**Admission** resolves for real, through the uncached reader. WrongType and Refused refuse the Application. Bound and
Pending render with the value. With any Missing, that component's render check is skipped, since there's no value to give
its template, and the warning goes back to the client.

### In an addon's template

An addon's template is rendered by whoever enables it (the CLI, VelaUX or the `addon` component), not by the Application
controller, and with plain CUE. `RenderApp` resolves the references of the addon's parameters first, and adds
`context.refs` in `formatContext`.

| State | CLI and VelaUX | `addon` component |
| --- | --- | --- |
| Bound | renders | renders |
| Pending | renders: a Config's properties are known before its Secret is written. `check-addon-dependencies` does the waiting | the same |
| Missing | refuses, with the message | the component waits, as any |
| WrongType, Refused | refuses | fails |

**An addon keeps what it was rendered with.** A provider that moves later shows as render drift in `vela addon status`,
beside the facts it compares today, and enabling the addon again picks it up. This is why phase 4 needs handles.

## Component providers

`attributes` is compiled on its own, without the template (`FromCUEString`), so a mapping that reads `parameter` or
`context` can't be written there. The definition **declares** in `attributes` and **maps** in its template (P1):

```cue
"object-store": {
	type: "component"
	attributes: {
		workload: definition: {apiVersion: "ceph.rook.io/v1", kind: "CephObjectStore"}
		provides: [{capability: "object-store", version: "v1alpha1"}]
	}
}
template: {
	parameter: {...}
	output: {...}
	outputs: user: {...}
	// Evaluated once the component is healthy, with its live output and outputs.
	provides: "object-store": {
		endpoint:  "http://rook-ceph-rgw-\(context.name).rook-ceph.svc"
		pathStyle: true
		credentials: {
			secret: context.outputs.user.status.info.secretName
			keys: {accessKey: "AccessKey", secretKey: "SecretKey"}
		}
	}
}
```

```go
// ComponentDefinitionSpec gains Provides []ProvidedCapability `json:"provides,omitempty"`
type ProvidedCapability struct {
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	Capability string `json:"capability"`
	// +kubebuilder:validation:Pattern=`^v\d+(alpha\d+|beta\d+)?$`
	Version string `json:"version"`
	// Creates is phase 4: "within" or "whole".
	// +kubebuilder:validation:Enum=within;whole
	Creates string `json:"creates,omitempty"`
}
```

Only components provide. `FromCUE` decodes strictly, so an older `vela` refuses the field; an older API server given the
YAML drops it.

**Definition admission** refuses a declared capability with no `provides` block, a block that isn't declared, one
capability twice, and a block that can't unify with the contract. A contract that isn't installed is a warning.

**The Config** is written in the controller after `collectHealthStatus` reports the component healthy, since live
`status` is only in the health context:

```
evaluate template.provides with parameter, context, context.output and context.outputs (live)
unify with the contract's parameter; not concrete, or in conflict → the component is unhealthy with the message
Config <component>-<capability>, in the Application's namespace
  labels: capability.oam.dev/name, capability.oam.dev/version, app.oam.dev/name, app.oam.dev/namespace, app.oam.dev/component
  annotation: capability.oam.dev/cluster: <where the component runs>
  spec: {templateRef: {name: capability-<capability>-<version>, namespace: vela-system}, properties: <the result>}
dispatch through resourceKeeper on the hub, so the ResourceTracker records it and garbage collection removes it
```

- **It's named `<component>-<capability>`** (P2), not `<component>`. A Config writes a Secret of its own name, and a
  component often makes one named after itself: the catalog's Valkey component keeps its password in one.
- An object of that name the Application doesn't own is refused, as any dispatch conflict is.
- It's written again whenever the result changes. A component that turns unhealthy keeps its Config, so consumers don't
  lose their details over a restart.
- **A component placed on more than one cluster, or replicated, isn't a provider** (P5): there's one Config and no single
  answer. The component stays healthy; the condition `CapabilityProvided` is `False`, reason `SeveralPlacements`.

**Cluster-scoped outputs.** 1.12 already lets a definition in the system namespace list the cluster-scoped kinds it
renders, in the annotation `definition.oam.dev/allowed-cluster-scoped-types`
(`StorageClass.v1.storage.k8s.io,VolumeSnapshotClass.v1.snapshot.storage.k8s.io`), honoured with
`controllerArgs.enableDefinitionClusterScopedTypes: true`, off by default. It refuses what a tenant definition rendered
and what a trait patched. That is what `attributes.clusterOutputs` set out to do, so **this file builds nothing for
`clusterOutputs`** (P4): rook-ceph's `block-pool` and `filesystem` take the annotation.

## Dependencies

| Entry field | Rule |
| --- | --- |
| `registry` | must be configured on the hub under that name; otherwise refused, never a fallback. If it isn't the addon's own registry the person is still asked to confirm, as today |
| `registry` unset | as today: the addon's own registry if it lists the name at all, else the others |
| already installed | its version is checked, whichever registry it came from |
| parameters passed to a dependency | `clusters` only, as today |
| `optional` | never installed or refused on. `vela addon enable` prints `Note: works with <name> <range>, which is not enabled`. Not looked at again until the next enable |
| `parameter` | the entry applies when that parameter is set |
| contract version | matched exactly: `v1` doesn't satisfy `v1alpha1`. `+ref=capability:<c>` without `@<version>` takes its entry's; in a definition, which has no entry, the version is required |

An `addon` component still doesn't install dependencies: it refuses with what's missing, as today.

**The wait.** `enableAddon` moves to the next addon without waiting for health. `RenderApp` adds a step when the plan has a
dependency that isn't optional. It's written into the Application when the addon is enabled, not generated by the controller, so
upgrading KubeVela changes no addon that's already running.

- An addon with no workflow gets the default one written out, as `writeExplicitWorkflow` (`crate_workflow.go`) does for crates.
- The step goes first. In a DAG, the default mode, being first holds nothing back, so every other top-level step gains
  `dependsOn: [check-addon-dependencies]`.
- An addon whose workflow is a `ref` can't take the step: enabling refuses, as it does for crates.

```cue
import ("vela/addon", "vela/builtin")

"check-addon-dependencies": {type: "workflow-step", labels: "custom.definition.oam.dev/ui-hidden": "true"}
template: {
	parameter: addon: string
	check: addon.#CheckDependencies & {$params: addon: parameter.addon}
	message: builtin.#Message & {$params: message: check.$returns.message}
	wait: builtin.#ConditionalWait & {$params: continue: check.$returns.ready}
}
```

`#CheckDependencies` returns `{ready: bool, message: string}` from the addon's recorded plan: every such addon is enabled, in
range and healthy as `GetAddonStatus` reads it, and each capability target is Bound. It joins the `vela/addon` package,
which both compilers already have. There's no timeout of its own. The message is `waiting for addon <name>: <not enabled | version <v> is outside
<range> | <phase>>`, one per line. The definition ships hidden from pickers, as other internal steps do.

**Dependents.** `vela addon disable` already refuses while another enabled addon's recorded plan depends on this one
(`addonDependents`). `CheckInUse` calls it, so `kubectl delete` and GitOps get it too, and gains:

- an upgrade check, `CheckDependentsOf(pkg)`, called in `enableAddon` beside `CheckUpgrade` and not inside it, since that returns at
  once for an addon with no upgrade rules: refused when the new version is outside a dependent's range, or its plan no longer
  `provides` a capability a dependent takes from it;
- capability entries, matched through `Target`.

An addon with no `metadata.cue` records no plan and still doesn't count.

## Retention and existing installs

`parameter` true means **keep**, always. An entry with neither the parameter set nor `parameter` uses `default`.

For each planned `keep` with `objects`, `RenderApp` puts a rule at the front of the addon's `garbage-collect` policy, or
adds a policy named `addon-retention` when it has none:

```yaml
- selector: {resourceTypes: [PersistentVolumeClaim], resourceNames: [data-gitea-0]}
  strategy: never
```

- The first matching rule wins, so this one beats a rule the author wrote for the same object. That's intended: what the disable
  dialog promised is what happens. Lint warns of the overlap.
- A rule's selector has no namespace or group, so lint refuses an entry that also matches another object the addon renders.
- What a Helm chart or an operator made isn't KubeVela's to keep: `objects` naming one is a lint warning. Such an entry
  is only text, for the chart's own `keep`.
- A `never` rule strips `app.oam.dev/name` when the Application goes. **Two changes are needed** for the next enable to take
  the object back (kubevela#8064): `RenderApp` labels each `objects` entry `addons.oam.dev/name`, and the ownership check in
  `pkg/utils/apply` accepts an object with no owning Application whose label names the addon being applied.
- A `wipe` is refused by `vela addon disable` and VelaUX without `--acknowledge <name>`. `kubectl delete` isn't asked: the
  person has gone round the tools that could.

`existing` is checked in `enableAddon` and the component's renderer, on a **first** enable only, on the hub and each cluster
in `clusters`: a Secret labelled `owner=helm,name=<name>` in the release's namespace that the addon's Application didn't
make. `refuse` stops. `adopt` goes on, and leaves the taking over to the shared install.

## Requirements and injection

Phase 4. Firm enough to build from, except where the README's open questions say otherwise.

- **Types.** `intf.#ObjectStore` and the rest are the [contracts](contracts.md), each with an optional `request?: {...}` that a
  contract itself doesn't have, as CUE definitions in `pkg/addon/intf`,
  loaded into the addon's build in `newValueWithMainAndFiles`, which today resolves no imports; `vela/intf` is also
  registered with both cuex compilers, for definitions.
- **Handles.** Before rendering, `pkg/addon` fills each field of a `+require` or `+inject` with
  `$(refs.<field>.<path>)`. `refs` becomes a root of the expression engine (`pkg/definition/celexpr`), and the addon's
  Application gets the annotation `app.oam.dev/cel-expressions`. It needs `EnableCelExpressions`.
- **The request.** A provider's mapping sits in its template beside `provides`, and reads `context.request`:
  `fulfil: "object-store": {name: context.request.bucket, secretNamespace: context.request.secretNamespace}`. It's
  evaluated on enable to make the component's properties.
- **The generated parameter** is `{from: string} | {use: string}`, added to the addon's parameter before validation, so
  the CLI, VelaUX and the schema see it.
- **The choice** is recorded as `Plan.Requirements[].Choice`: `{field, offering, component}`. Changing `from` is refused:
  `store was made with seaweedfs; it can't move to rook-ceph. Point it at an existing one with store.use, once its data is there`.
- **An offering** is a Config of `capability-offering` ([schema](contracts.md#capability-offering)) or an enabled addon's
  `provides` entry whose definition says `creates: within`. Two default offerings for a capability: neither is used, and
  enabling stops, naming both.

`secret.value`, phase 5, has one rule that decides whether it's safe. The swap must be the last thing before the API
call, in **both** `Dispatch` and `StateKeep`: state-keep re-applies from the ResourceTracker, whose copy has the placeholder,
and without the swap it would write the placeholder over the live value. The pre-dispatch dry run gets the placeholder,
which is a valid string.

| What holds the object | What it gets |
| --- | --- |
| the Application, its revisions, the ResourceTracker | the placeholder |
| the render hash | the placeholder plus the provider's version of the secret, so a rotation is applied |
| `app.oam.dev/last-applied-configuration` | the placeholder copy. Secrets never had one |
| errors from the API server | redacted before they reach status, an Event or a log |
| the live object, a Secret only | the value |

## Settings

| Kind | Name | Default | Phase |
| --- | --- | --- | --- |
| Feature gate | `EnforceParameterMarkers` | on, beta (P7) | 1 |
| | `AddonInUseGuard` | on, beta (P7) | 1 |
| | `TypedReferences` | off, alpha | 2 |
| | `CapabilityProviders` | off, alpha | 3 |
| | `AddonRequirements` | off, alpha | 4 |
| Flag, chart value | `--in-use-check-timeout`, `controllerArgs.inUseCheckTimeout` | `20s` (P6) | 1 |
| | `--reference-missing-timeout`, `controllerArgs.referenceMissingTimeout` | `10m` | 2 |
| Chart value | `authentication.addonInUseRules` | `[]` | 1 |
| Webhook | `/validating-core-oam-dev-v1beta1-addonapplications`, DELETE, 30s | | 1 |
| Finalizer | `addons.oam.dev/in-use-guard` | | 1 |
| Annotation, Application | `addons.oam.dev/force-disable`: `"true"` | | 1 |
| | `addons.oam.dev/forced-parameters`, `addons.oam.dev/acknowledged` | | 1, 2 |
| | `app.oam.dev/confirm`: JSON, path to text | | 2 |
| Annotation, workload | `app.oam.dev/refs-hash` | | 2 |
| Label, ConfigTemplate and Config | `capability.oam.dev/name`, `capability.oam.dev/version` | | 0 |
| Annotation, Config | `capability.oam.dev/cluster` | | 3 |
| Condition, Application | `InUse`: `InUse`, `CheckFailed` | | 1 |
| | `ReferencesResolved`: `Resolved`, `Waiting`, `Missing`, `WrongType`, `Refused` | | 2 |
| | `CapabilityProvided`: `Provided`, `SeveralPlacements`, `DoesNotFit` | | 3 |
| Event | Warning `AddonInUse`, Normal `AddonReleased`, Warning `ParameterWarning`, Warning `ReferenceMissing` | | 1, 2 |

With a gate off the piece does nothing: markers are comments, the webhook allows, the controller removes the finalizer
without checking. An addon that relies on one lists it in `metadata.yaml`'s `system.featureGates`.

An addon using a new block needs `system.vela: ">=1.14.0"`, as an older reader refuses the file. A **marker** on an older
KubeVela isn't enforced, and its line shows in the parameter's description in `vela show` and VelaUX, since `parseDoc`
keeps lines it doesn't know.

**RBAC.** None new with the default cluster-admin binding. Under `authentication.enabled`: `authentication.addonInUseRules`,
and `get` on the kinds `+ref=kind:` names, which are read as the Application's user.

## Messages

As written, `%` parts filled in.

| When | Message |
| --- | --- |
| `+sensitive`, refused | `<path> takes no value: it would be stored in plain text. Put it in a Secret and name it in <ref field>` (without a reference field, the last part is `Put it in a Secret`) |
| `+sensitive`, `enforce=warn` or a stored value | `<path> holds a value that is stored in plain text; it will be refused in a later version. Name a Secret in <ref field> instead` |
| `+immutable` | as today: `immutable field cannot be changed (current: <old>, new: <new>)`, `immutable field cannot be removed (current: <old>)`; for an addon, prefixed `<path>: ` and followed by `; use --force-mutate <path>=<value> to change it anyway`. For a parameter an ancestor marked, the wording it has today, naming the ancestor |
| `+confirm`, Application | `<path> needs confirming: set the annotation app.oam.dev/confirm to {"<full path>": "<text>"} in the same update` |
| `+confirm`, addon | `<path> needs confirming: --acknowledge <path>=<text>` |
| `+platformOnly` | `<path> can only be set by the platform, in an Application in vela-system` |
| `+secretRef`, waiting | `<path>: waiting for Secret <ns>/<name>`; keys missing: `<path>: Secret <ns>/<name> has no key <key>; it has <keys>` |
| a reference, Pending | `<path>: waiting for <kind> <ns>/<name> to be healthy` |
| a reference, Missing | `<path>: there is no <what> <ns>/<name>. In <ns>: <names>; in vela-system: <names>`, five names each, then for a capability `. Addons that provide <c>: <names>` |
| a reference, WrongType | `<path>: <ns>/<name> is a Config of <template>, not <wanted>` |
| a reference, Refused | `<path>: an Application in <ns> can't refer to <other ns>; use its own namespace or vela-system` |
| a contract label outside the system namespace | `config template <ns>/<name>: capability.oam.dev labels are for contracts, which live in vela-system` |

A `+secretRef` that isn't a Secret's name is refused at admission: `<path>: "<value>" is not a Secret name`.

The in-use message has a line per part, and only the parts that found something:

```
addon rook-ceph is in use:
  addons: loki, velero
  applications using its definitions: vela-system/platform-data
  on local: CephBlockPool rook-ceph/replicated, PersistentVolume pvc-3f1c, and more
  not checked: eu-2 (timed out after 20s)
Remove what uses it, or disable it with --force to leave all of that unmanaged.
```

## CLI and VelaUX

| Command | Phase | Does |
| --- | --- | --- |
| `vela addon enable\|upgrade ... --force-mutate <path>=<value>` | 1 | [bypasses](#bypasses) |
| `vela addon enable\|upgrade\|disable ... --acknowledge <name>[=<text>]` | 1, 2 | `disable` gains the flag |
| `vela addon disable <addon>` | 1 | runs the check itself, then deletes, then reads the `InUse` condition for 5 seconds in case the finalizer holds it |
| `vela addon status <addon>` | 1, 2 | adds `In use`, `Provides`, `Needs` (each target and its state) |
| `vela addon list --capability <c>` | 2 | addons in the registries and on the hub whose `provides` has it: `NAME REGISTRY VERSION STATUS CAPABILITY` |
| `vela config list --template capability-postgres-v1alpha1` | 0 | the providers of a contract; exists today |
| `vela status <app>` | 2 | a `References` block, from `status.references` |

Someone who can run them today can still: they act as the kubeconfig's user. The check needs `list` on the `inUse` kinds;
where the user has none the CLI says `can't check <kind> as you; the server will`, and goes on to the delete, which
admission judges.

| VelaUX screen | Phase | Shows | API |
| --- | --- | --- | --- |
| every generated form | 1 | `+sensitive` masked, with a link to the reference field; `+immutable` locked on edit; `+platformOnly` hidden outside the system project | the markers, as `x-vela-markers` in the schema `GET /api/v1/definitions/:name` and `/addons/:name` return |
| Disable Addon dialog | 1 | the check's result by part, what's kept, a text box per confirmation | new `GET /api/v1/enabled_addon/:name/in_use`; `POST /api/v1/addons/:name/disable` gains `force` and `acknowledge` |
| Addon page, held | 1 | "Waiting: still in use" with the message, and Force Disable for those who may | the `InUse` condition |
| a `+ref` field | 2 | candidates by scope with their health; New Config; the addons that would provide it | new `GET /api/v1/references?target=&namespace=&project=` |
| Addon page | 2 | Provides and Needs | the addon detail |
| Application, Components | 2 | each reference and its state | `status.references` |

```ts
// x-vela-markers, on a property of the OpenAPI schema
{ sensitive?: { use?: string, enforce: 'refuse' | 'warn' }, immutable?: true, platformOnly?: true, perCluster?: true,
  confirm?: string, secretRef?: { keys?: string[] }, ref?: { target: string, scope?: string[], ready: 'healthy' | 'exists', where?: string } }

// GET /api/v1/enabled_addon/:name/in_use
{ inUse: boolean, message: string, dependents: string[], applications: string[], consumers: string[],
  objects: { cluster: string, kind: string, namespace?: string, name: string }[], more: string[],
  unchecked: { cluster: string, reason: string }[], retention: { name: string, what: string, keep: boolean }[] }

// GET /api/v1/references?target=&namespace=&project=
{ candidates: { group: 'application' | 'namespace' | 'project' | 'shared', kind: string, name: string, namespace?: string,
    component?: string, healthy: boolean, message?: string, from?: string }[],
  addons: { name: string, registry: string, version: string }[] }
```

The candidates are listed **as the signed-in user**, through VelaUX's impersonated client, so a picker never shows a name
the person couldn't read. The in-use result is computed as vela-core would and shown only to someone who may disable the
addon, since it names objects in every namespace.

```
┌ Disable rook-ceph ────────────────────────────────────────┐
│ It can't be disabled yet. It's used by:                   │
│   Addons        loki, velero                              │
│   Applications  vela-system/platform-data                 │
│   On local      CephBlockPool rook-ceph/replicated        │
│                 PersistentVolume pvc-3f1c, and more       │
│                                                           │
│ Kept when it goes                                         │
│   Ceph's data on the OSD disks and in /var/lib/rook       │
│                                                           │
│                         [ Cancel ]  [ Force Disable ... ] │
└───────────────────────────────────────────────────────────┘
┌ Datastore ────────────────────────────────────────────────┐
│ In This Namespace   orders-db-postgres      ● Healthy     │
│ Shared              platform-db-postgres    ● Healthy     │
│ ───────────────────────────────────────────────────────── │
│ + New Postgres Config                                     │
│   Addons That Provide One: cloudnative-pg      [ Enable ] │
└───────────────────────────────────────────────────────────┘
```

## Tests and the live scenario

| File | Proves |
| --- | --- |
| `pkg/schema/markers/parse_test.go` | the grammar, each error, `where` holding `;` and quotes, every place the walk reaches, an unreached marker refused, a broken template an error |
| `pkg/schema/markers/check_test.go` | each row of [Checking values](#checking-values), old and new; `***` for a sensitive one |
| `pkg/webhook/.../application/markers_test.go` | components, traits, policies, steps, an override policy, `extends`; a stale confirmation refused |
| `pkg/addon/parameter_markers_test.go` | the CLI and component paths give the same answer; `Platform` from the requesting namespace |
| `pkg/addon/lifecycle_test.go` | each field's error; what the plan records; lint |
| `pkg/addon/inuse_test.go` | each rule of the table, and one message whatever the listing order |
| `pkg/webhook/.../application/addon_delete_test.go` | the decision table; a crate Application of the addon let through; an empty `req.Object` |
| `application_controller_test.go` (envtest) | held with nothing deleted, one Event over ten reconciles, release and garbage collection in one reconcile, phase `rendering` included, KubeVela's own finalizer kept, `force-disable` on a terminating Application, a finalizer re-added |
| `pkg/refs/refs_test.go` | each target and state |
| `pkg/controller/.../application/refs_test.go` (envtest) | Missing then Bound through the Config watch; a changed value re-applied, not when pinned; a target removed changing nothing that runs |
| `pkg/controller/.../application/provides_test.go` (envtest) | the Config written, changed and collected; a foreign object of that name refused; two placements |

`vela def test` cases gain `refs`, given as `context.refs` would be. An addon case already has a field `inUse`, for crate
definitions in use, so the new one is `lifecycle`, under `expect.plan`.

**The live scenario**, on k3d. Steps 1 to 8 are phase 1; `retention` and what 8 and 9 say of it are phase 3, so leave that block out
until then. It takes one hub, one joined spoke named `eu-1`, and this addon in a local folder. It needs
no other addon.

```yaml
# guarded/metadata.yaml
name: guarded
version: 1.0.0
description: Shows the in-use guard
system: {vela: ">=1.14.0"}
```

```cue
// guarded/metadata.cue
lifecycle: {
	inUse: [{kind: "v1/ConfigMap", where: "has(object.metadata.labels) && 'guarded.example/widget' in object.metadata.labels"}]
	retention: [{name: "settings", what: "The settings ConfigMap", default: "keep", objects: [{kind: "v1/ConfigMap", name: "guarded-settings", namespace: "vela-system"}]}]
}
```

```cue
// guarded/parameter.cue
parameter: {
	clusters?: [...string]
	// +usage=Goes into every ID
	// +immutable
	domain: string
	// +usage=Name a Secret in passwordSecret
	// +sensitive=passwordSecret
	password?: string
	// +secretRef=password
	passwordSecret?: {name: string, key: *"password" | string}
}
```

```cue
// guarded/template.cue
package main
output: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
	spec: {
		components: [{name: "settings", type: "k8s-objects", properties: objects: [{
			apiVersion: "v1", kind: "ConfigMap"
			metadata: {name: "guarded-settings", namespace: "vela-system"}
			data: domain: parameter.domain
		}]}]
		policies: [{name: "placement", type: "topology", properties: clusters: *parameter.clusters | ["local"]}]
	}
}
```

| # | Do | Expect |
| --- | --- | --- |
| 1 | `vela addon enable ./guarded domain=a.example password=hunter2` | refused: `password takes no value: ...`; no Application |
| 2 | `vela addon enable ./guarded domain=a.example clusters={local,eu-1}` | enabled; the finalizer is on `addon-guarded` |
| 3 | the same with `domain=b.example` | refused, naming `--force-mutate domain=b.example` |
| 4 | on `eu-1`: `kubectl create cm w1; kubectl label cm w1 guarded.example/widget=1`, then `vela addon disable guarded` | refused: `on eu-1: ConfigMap default/w1` |
| 5 | `kubectl delete application addon-guarded -n vela-system` | the same words from admission |
| 6 | delete the webhook entry, then step 5 again | admitted, and held: `InUse` is `True`, one Event, `guarded-settings` still there |
| 7 | `k3d cluster stop` the spoke | still held: reason `CheckFailed`, and the message is `not checked: eu-1 (...)` in place of `w1` |
| 8 | start the spoke again (garbage collection needs it, forced or not), then `vela addon disable guarded --force` | gone. Phase 1: `guarded-settings` goes too. Phase 3: it's kept, with `addons.oam.dev/name` |
| 9 | put the webhook back, step 2 with `local` only | enabled. Phase 3: it adopts `guarded-settings` |

## Proposed choices

What this file had to settle beyond D1 to D28. **None is agreed yet.** The first five change something a decision or the
README's design said.

| # | Choice | Instead of | Because |
| --- | --- | --- | --- |
| **P1** | the provider's mapping is a `provides` block in the template; `attributes` only declares | `attributes.provides[].from` (D5) | `attributes` is compiled without the template and can't read `parameter` or `context` |
| **P2** | the Config is `<component>-<capability>` | `<component>` (D5's text) | its Secret takes the same name, which a component's own often has |
| **P3** | a sibling is `{component: x}` | `{name: x}` (D14) | a sibling and a Config of one name look the same |
| **P4** | no `clusterOutputs`; use 1.12's `definition.oam.dev/allowed-cluster-scoped-types` | D9 | it exists and does the same |
| **P5** | a component on several clusters isn't a provider | unsaid | one Config, several answers |
| P6 | a DELETE webhook of its own, 30s, and a check of 20s | the Application webhook, a check of 30s (D19's text) | the check has to finish inside the webhook's timeout, and Kubernetes caps that at 30s |
| P7 | phase 1's two gates are on by default, the rest off | unsaid | each only acts where an author asked for it |
| P8 | `+sensitive;enforce=warn` for a released parameter | warning by when it was released (D18) | KubeVela can't know when a parameter was released; the author does |
| P9 | a confirmation counts on the write that adds it; one annotation, in JSON | an annotation per path (D11) | 63 characters; and one left in git would cover the next change |
| P10 | the guard's backfill on upgrade goes; the finalizer comes with the first version that declares `inUse` | D22 | no older plan can hold `inUse` |
| P11 | contracts stay in the `capabilities` addon | moving to the vela-core chart in phase 2 | Helm refuses to take over objects another owner made, and removing the addon would delete the contracts in use |
| P12 | vela-core's own deletes are guarded too | exempting it | removing an `addon` component is a disable like any other |
| P13 | a marker where it can't be checked is an error | ignoring it | an author would believe it was enforced |
| P14 | `where` is last and takes the rest of the line | an escape character | expressions stay readable |
| P15 | an addon keeps the reference values it was rendered with | re-rendering it from the controller | only whoever enables it can render it |
| P16 | `parameter: true` in retention always means keep | an extra field | the only addon parameter it was drawn from, `keepDataOnDisable`, reads that way |
| P17 | an expression in a `+sensitive` field is refused too | letting it resolve | the value would be rendered |
| P18 | `ReferencesResolved` and `status.references` carry the failure | a failed state on the component | a component's status is healthy or not |
| P19 | a target that goes away changes nothing that runs | taking the consumer down | losing a Config shouldn't cause an outage |
| P20 | dependencies resolve across registries as 1.12 does; `registry` is the only addition | searching every registry by range | the own-registry-first rule is a supply-chain rule |
| P21 | `--force-mutate` takes the new value | a path alone | a path left in an `addon` component would switch the check off for good |
| P22 | a reference reaches only the Application's namespace and `vela-system`, whoever it runs as | what `AuthenticateApplication`'s user may read | KEP-2.37 decides who reads across projects |

# KEP-2.39: the vela CLI and VelaUX for triggers

Part of [KEP-2.39, Triggers in Applications](README.md).

This page is how a person sees and changes an Application's `spec.triggers` without writing YAML: the `vela` commands
and the VelaUX screens. Everything here reads and writes the API in the README (`spec.triggers`, `status.triggers`,
the `controller.core.oam.dev/pause` label and the trigger Events); neither client has logic of its own that the
controller does not also have.

## Status

| Part | Where | Status |
| --- | --- | --- |
| `vela status APP` Triggers section, `vela status --triggers`, `vela trigger ls\|suspend\|resume`, `vela app pause\|resume` | kubevela `feat/application-triggers` at `9aeec8d37` | built, on the fork |
| `vela trigger create\|edit\|delete\|show\|history\|types\|actions`, `--as-role/--reason/--for` on every write, the shared prompt kit | kubevela `feat/trigger-cli` at `63c378bb9` | built locally, unpushed |
| `pkg/apptrigger` `Check`, `Add`/`Replace`/`Remove`/`Edit`, `SourceSchema`/`ActionSchema` | kubevela `feat/trigger-cli` at `63c378bb9` | built locally, unpushed |
| VelaUX Triggers tab, dialog, suspend, status page, overview, graph, Webhooks rename | velaux `feat/app-triggers` at `588adb26` | built, on the fork; built against an older kubevela API, see [VelaUX lags the API](#velaux-lags-the-api) |
| VelaUX type and schema routes, `AppTriggerRefusal` from `apptrigger.Check`, the dialog drawn from schemas | [design below](#velaux-lags-the-api) | proposed |
| `vela def` for TriggerDefinition and ActionDefinition | | proposed |
| Admission refusals sent as 403 exit 1; `vela trigger suspend\|resume` refuse a VelaUX Application | kubevela `feat/trigger-cli` at `63c378bb9` (`Fix(cli): an admission refusal exits 1, and suspend and resume refuse a VelaUX Application`) | built locally, unpushed |
| `spec.triggers` replacing VelaUX webhooks | | open question |

## Contents

- [The CLI](#the-cli)
  - [Shared rules](#shared-rules)
  - [Reading: status, ls, show, history, types, actions](#reading)
  - [Writing: create, edit, delete, suspend, resume, pause](#writing)
  - [Acting in a role](#acting-in-a-role)
  - [Exit codes and messages](#exit-codes-and-messages)
- [VelaUX](#velaux)
  - [Server routes and permissions](#server-routes-and-permissions)
  - [Screens](#screens)
  - [VelaUX lags the API](#velaux-lags-the-api)
- [Rules that are easy to get wrong](#rules-that-are-easy-to-get-wrong)
- [Files](#files)
- [Dependencies](#dependencies)
- [Tests](#tests)
- [Decisions and open questions](#decisions-and-open-questions)

---

## The CLI

Two layers. The read commands and the three small writes (`suspend`, `resume`, `vela app pause|resume`) are on the
fork with the controller. The full set of writes, and every write taking a role, sit on a local branch that merges
the controller branch with the shared CLI kit and the role-assumption layer from the access work.

| Command | Layer | Reads | Writes |
| --- | --- | --- | --- |
| `vela status APP` | fork | Application | |
| `vela status APP --triggers [-o json\|yaml\|jsonpath]` | fork | Application | |
| `vela trigger ls [APP] [-A] [-o json\|yaml\|jsonpath]` | fork | Applications | |
| `vela trigger suspend\|resume APP TRIGGER` | fork, roles local | Application | `spec.triggers[i].suspend` |
| `vela app pause\|resume APP` | fork, roles local | Application | label `controller.core.oam.dev/pause` |
| `vela trigger show APP TRIGGER [-o]` | local | Application | |
| `vela trigger history APP [TRIGGER] [-o] [--watch]` | local | Application, Events | |
| `vela trigger types [ls\|show NAME]` | local | TriggerDefinitions in `vela-system` | |
| `vela trigger actions [ls\|show NAME]` | local | ActionDefinitions in `vela-system` | |
| `vela trigger create APP [NAME]` | local | Application, definitions | `spec.triggers` (append) |
| `vela trigger edit APP TRIGGER` | local | Application, definitions | `spec.triggers[i]` |
| `vela trigger delete\|rm APP TRIGGER` | local | Application | `spec.triggers` (remove) |

`vela trigger` is command order 3 under the CD commands; `vela app` is order 9 under the App commands
(`references/cli/cli.go`). Its long help on the local branch:

> Work with the triggers Applications declare in spec.triggers: list, show and see the firings of them, add, change or
> remove one, suspend or resume one, and see the source and action types a trigger can use. Plane and shared
> infrastructure triggers are under the cluster commands.

A trigger lives inside an Application, so every verb takes `APP` first and there is no cluster-wide `create`.
Plane and shared-infrastructure triggers (`ClusterPlaneTrigger`) are a different shape and stay under the cluster
commands; `vela trigger ls` lists Applications only.

### Shared rules

These come from the CLI plan every new `vela` command follows, and the trigger commands keep them.

**Interactive in a terminal, plain in a script.** A run is a script when stdin or stderr is not a terminal, `CI` is
set, or `--no-input` is given (`pkg/cmd/ui/ui.go`, `ui.New`). The global flags are `--yes`/`-y` ("Assume yes for all
user prompts") and `--no-input` ("Never prompt; a command that lacks something fails and says what").

| | Terminal | Script, CI or `--no-input` |
| --- | --- | --- |
| Missing APP or TRIGGER | a picker of the Applications in the namespace (with triggers, for edit, delete, show, history) or of the app's triggers | `a application is required: name it as the first argument` (exit 2) |
| Missing source or action type | a picker of `vela trigger types` / `actions`, each with its description | `a source is required: --source TYPE` (exit 2) |
| Parameters | a form drawn from the type's parameter schema, as VelaUX draws one | `--set` and `--values`; what is missing is named, exit 2 |
| The change | shows the diff, asks | needs `--yes`: `this needs --yes: Add trigger nightly to shop/shop?` (exit 2) |

`--yes` answers only the final confirmation. It never picks an Application, a type or a role, and never fills a form.

**Output is data on stdout, everything else on stderr.** Notes such as `Trigger nightly added to shop/shop.` go to
stderr through `ui.Notef`; tables and `-o` documents go to stdout.

### Reading

#### `vela status APP`

After the sources, a Triggers section, one row per `spec.triggers` entry in spec order
(`references/cli/trigger.go`, `printTriggersOverview`, `9aeec8d37`):

```
Triggers:

  NAME          	WHEN                                       	DOES                 	STATE        	LAST FIRED	NEXT
  on-db-rotate  	resource-watcher: Secret db-creds (update) 	restart-workflow     	✅  Fired    	13s ago   	-
  nightly       	cronjob: 0 2 * * * Europe/Dublin           	restart-workflow     	✅  Watching 	-         	in 10h
  weekend-freeze	cronjob: 0 18 * * 5                        	suspend              	⛔  Suspended	-         	-
  freeze        	resource-watcher: ConfigMap freeze (update)	pause-reconciliation 	✅  Watching 	-         	-
```

A Failed trigger with a message gets a line under the table: `  <name>: <message>`. No triggers, no section.

When the Application carries `controller.core.oam.dev/pause=true`, `vela status` says so before the workflow:

```
Reconciliation is paused (controller.core.oam.dev/pause=true): status is as it was when paused, and changes wait. Resume with: vela app resume checkout -n shop
```

**What pausing stops, as the controller has it** (kubevela `9aeec8d37`). The Application reconcile returns at once for
a paused Application (`application_controller.go`, `if ctrlrec.IsPaused(app) { return ctrl.Result{}, nil }`), so
nothing is applied, nothing is collected, the rest of its status is not written, and a change to `spec.triggers` is not
handed to the engine until it resumes. The triggers already running keep running, and their status keeps being
written: the engine's `OnChange` marks the Application pending, and a separate status writer
(`triggers.go`, `appTriggers.Start`, once a second) patches `status.triggers` alone with a merge patch, with no check of
the pause label. So `status.triggers` (last fired, last result, history, observed) stays current while everything
else in status is as it was. The paused lines above say "status is as it was when paused" without that exception;
see [open questions](#open).

**State** is one word, worked out the same way in every view:

```go
// references/cli/trigger.go @ 9aeec8d37
func triggerState(t v1beta1.ApplicationTrigger, st *common.ApplicationTriggerStatus) string {
	if t.Suspend || (st != nil && st.Suspended) {
		return "Suspended"
	}
	if st == nil {
		return "Pending"
	}
	switch st.LastResult {
	case "Succeeded":
		return "Fired"
	case "":
		return "Watching"
	}
	return st.LastResult
}
```

| State | Means | Mark |
| --- | --- | --- |
| `Pending` | in the spec, not yet in `status.triggers` | ⏳ |
| `Watching` | in status, never fired | ✅ |
| `Fired` | last result `Succeeded` | ✅ |
| `Failed`, `Dropped` | last result as written | ❌, ⛔ |
| `Suspended` | `spec.triggers[].suspend` or `status.triggers[].suspended` | ⛔ |

**WHEN** is the source type and a few words from its properties: `resource-watcher` gives `<kind> <name> (<events>)`,
`cronjob` gives `<schedule> <timeZone>`, `helm-repository` gives `<registry>/<chart> <version>`, `oci` gives
`<registry>/<repository>:<tag>` or `<registry>/<repository> <version>`, `git` gives `<registry> <ref or version>`, any
other type gives nothing after the colon. **DOES** is the action type, then ` <step>` when its properties carry
`step`, or ` to <version>` when they carry `version` (`triggerWhen`, `triggerDoes`).

#### `vela status APP --triggers`

Each trigger with its status detail: the table, then per trigger its message, what its source last found
(`status.triggers[].observed`, sorted by key, strings as they are and anything else as JSON) and its last firings.

```
$ vela status checkout -n shop --triggers
Triggers of shop/checkout:

+----------------+------------------+---------------------------+-----------------------+-----------+------------+--------+
|      NAME      |      SOURCE      |           WHEN            |         DOES          |   STATE   | LAST FIRED |  NEXT  |
+----------------+------------------+---------------------------+-----------------------+-----------+------------+--------+
| on-db-rotate   | resource-watcher | Secret db-creds (update)  | restart-workflow      | Fired     | 13s ago    | -      |
| nightly        | cronjob          | 0 2 * * * Europe/Dublin   | restart-workflow      | Watching  | -          | in 10h |
...
on-db-rotate:
  Last firings:
    2026-12-20 15:21:02Z  ✅  Succeeded
```

Paused, it adds: `Reconciliation is paused: triggers keep firing, but their status is as it was when paused; Events show
the firings since.` The middle of that line is wrong against the controller: trigger status is still written while
paused (see above). With no triggers: `Application <ns>/<app> has no triggers.`

`-o json|yaml|jsonpath` prints an object, not a bare list, since jsonpath cannot address a bare list's items:

```go
// references/cli/trigger.go @ 9aeec8d37
type triggersOutput struct {
	Name      string        `json:"name"`
	Namespace string        `json:"namespace"`
	Paused    bool          `json:"paused"`
	Triggers  []triggerView `json:"triggers"`
}

type triggerView struct {
	App       string                           `json:"app,omitempty"`
	Namespace string                           `json:"namespace,omitempty"`
	Name      string                           `json:"name"`
	Source    string                           `json:"source"`
	When      string                           `json:"when"`
	Does      string                           `json:"does"`
	State     string                           `json:"state"`
	Spec      v1beta1.ApplicationTrigger       `json:"spec"`
	Status    *common.ApplicationTriggerStatus `json:"status,omitempty"`
}
```

```
$ vela status checkout -n shop --triggers -o jsonpath={.triggers[*].state}
Fired Watching Watching Suspended Watching Watching
```

#### `vela trigger ls [APP]`

Every trigger of every Application in the namespace, `-A` for all namespaces, or one Application's. Sorted by
namespace then Application, spec order within one. `-o json|yaml|jsonpath` gives `{"triggers": [...]}` (an empty list,
never null); the table:

```
$ vela trigger ls -A
NAMESPACE	APP     	TRIGGER       	WHEN                                       	DOES                 	STATE    	LAST FIRED
shop     	checkout	on-db-rotate  	resource-watcher: Secret db-creds (update) 	restart-workflow     	Fired    	13s ago
shop     	checkout	nightly       	cronjob: 0 2 * * * Europe/Dublin           	restart-workflow     	Watching 	-
```

Nothing found: `No triggers found.` It reads with one `List` of `applications.core.oam.dev`.

#### `vela trigger show APP TRIGGER`

One trigger: `Trigger`, `Application`, `State`, `Source` (type and raw properties), `Action`, `Filter`, `Debounce`,
`Cooldown`, `Concurrency`, `Last fired`, `Next`, `Message`, `Last found:` and `Last firings:`, each row only when it
has a value. `-o json|yaml` gives the `triggerView` with `app` and `namespace` added. An unknown trigger:
`application shop/shop has no trigger "x"`.

#### `vela trigger history APP [TRIGGER] [--watch]`

Firings newest first: the last five that `status.triggers[].history` keeps for each trigger, plus the older firings
that only an Event still records (status keeps five; Events keep more, until the API server's Event TTL). The
command's help says it shows "those only an Event records, as while the Application is paused" (the code comment on
`firings` adds "when no status is written"); the status writer writes trigger status while paused, so that is wrong, and the Events matter for firings beyond the five
status keeps, and for a firing whose status write failed.

The controller's Events on the Application are read back by reason and message:

| Reason | Message | Result |
| --- | --- | --- |
| `TriggerFired` | `trigger <name> fired` | `Succeeded` |
| `TriggerFailed` | `trigger <name>: <error>` | `Failed` |
| `TriggerDropped` | `trigger <name> dropped an event: <why>` | `Dropped` |

An Event counts only when it is for this Application (`involvedObject.kind` Application, its name, and its UID when the
Event has one) and is more than one second newer than the newest firing status holds for that trigger, since the Event
is recorded just after status is:

```go
// references/cli/trigger_edit.go @ 63c378bb9
for _, e := range events {
	f, ok := eventFiring(e)
	if !ok || (trigger != "" && f.Trigger != trigger) {
		continue
	}
	// An Event's time is when it was recorded, just after status was.
	if !f.Time.After(latest[f.Trigger].Add(time.Second)) {
		continue
	}
	out = append(out, f)
}
```

Columns `TIME`, `AGO`, `TRIGGER`, `RESULT`, `MESSAGE`; an Event that stands for several firings shows `Fired (x3)`.
`-o` gives `{"firings": [{"trigger","time","result","message","count","from"}]}` with `from` being `status` or `event`.
Empty: `No firings recorded.` (on stderr). `--watch`/`-w` reads again every two seconds until Ctrl-C and ignores `-o`.
In a terminal the list is redrawn in place, a mark per line (`✓` Succeeded, `✗` Failed, `·` Dropped). In a script (or
with `ACCESSIBLE=1` or `TERM=dumb`) each firing is printed to stderr once, when it first appears or its text changes, as

```
<time UTC, 2006-01-02 15:04:05Z>  <trigger> <Fired|Failed|Dropped>[: <message>]
```

for example `2026-12-20 15:21:02Z  nightly Fired`. No mark is printed there, and nothing goes to stdout.

#### `vela trigger types` and `vela trigger actions`

`types` lists what can fire a trigger: the engine's own `cronjob` and `resource-watcher`, marked `(built in)`, and every
TriggerDefinition in `vela-system`, described by its `definition.oam.dev/description` annotation. `actions` lists the
ActionDefinitions in `vela-system`. Both take `ls` and `show NAME`; `show` prints the parameters as `--set
source.<parameter>=` (or `action.`) sets them, and `-o json` gives the OpenAPI schema.

```
$ vela trigger types show cronjob
PARAMETER  TYPE    REQUIRED  DEFAULT  DESCRIPTION
schedule   string  yes                When to fire, as a cron schedule such as "0 2 * * *"
timeZone   string                     The IANA time zone the schedule is read in, such as Europe/Dublin; UTC by default
```

A built-in source has no TriggerDefinition, so its parameter is written in CUE beside the schema code, in the same
shape a TriggerDefinition declares its own:

```cue
// pkg/apptrigger/schema_cronjob.cue @ 63c378bb9
parameter: close({
	// +usage=When to fire, as a cron schedule such as "0 2 * * *"
	schedule: string
	// +usage=The IANA time zone the schedule is read in, such as Europe/Dublin; UTC by default
	timeZone?: string
})
```

```cue
// pkg/apptrigger/schema_resource_watcher.cue @ 63c378bb9
parameter: close({
	// +usage=The API version of the objects to watch, such as v1
	apiVersion: string
	// +usage=The kind of the objects to watch, one the namespace allows triggers to watch
	kind: string
	// +usage=The one object to watch, by name; every object of the kind by default
	name?: string
	// +usage=Labels the objects carry
	matchingLabels?: [string]: string
	// +usage=The changes to fire on; create, update and delete by default
	events?: [...("create" | "update" | "delete")]
	// +usage=Fire on an update only when it changes one of these paths, such as data or status.phase
	changes?: [...string]
})
```

The schema is the template's `parameter` alone, compiled with no provider calls and no context, then put through the
same CUE-to-OpenAPI generator components use:

```go
// pkg/apptrigger/schema.go @ 63c378bb9
func parameterSchema(ctx context.Context, compiler *cuex.Compiler, template string) ([]byte, error) {
	v, err := compiler.CompileStringWithOptions(ctx, template+"\ncontext: _\nparameter: _\n", cuex.DisableResolveProviderFunctions{})
	if err != nil {
		return nil, err
	}
	p := v.LookupPath(cue.ParsePath("parameter"))
	if err := p.Err(); err != nil {
		return nil, fmt.Errorf("the parameter: %w", err)
	}
	// Only the parameter, so the template's other fields need not evaluate.
	b, err := common.GenOpenAPI(v.Context().CompileString("{}").FillPath(cue.ParsePath("parameter"), p))
	...
}
```

An unknown type is a usage error: `there is no source type "x": vela trigger types lists them` (exit 2).

### Writing

Every write follows one path:

```mermaid
sequenceDiagram
    participant P as person
    participant CLI as vela trigger
    participant API as kube-apiserver
    participant W as vela-core webhook
    CLI->>API: get Application (own client)
    Note over CLI: who.client: access review for get + patch,<br/>offer a role if refused
    CLI->>CLI: refuse if app.oam.dev/source-of-truth=from-velaux
    CLI->>P: pickers and forms for what is missing
    CLI->>API: patch spec.triggers, dryRun=All, optimistic lock
    API->>W: validate
    W-->>CLI: admitted, or refused with field errors (exit 1)
    CLI->>P: diff, "Add trigger X to ns/app?"
    P-->>CLI: yes (or --yes)
    CLI->>API: same patch, for real
    API-->>CLI: written
    CLI->>P: "Trigger X added to ns/app."
```

The CLI has no check of its own: a server-side dry run of the very patch it will make is what refuses, so admission
gives the same answer it would give the write, with its own field paths. Only after the dry run passes is the change
shown and asked about.

```go
// references/cli/trigger_edit.go @ 63c378bb9
func writeTrigger(ctx context.Context, u *ui.UI, cli client.Client, app *v1beta1.Application, question string,
	before, after *v1beta1.ApplicationTrigger, edit func([]v1beta1.ApplicationTrigger) ([]v1beta1.ApplicationTrigger, error)) error {
	if err := refuseVelaUXApp(app); err != nil {
		return err
	}
	key := types.NamespacedName{Namespace: app.Namespace, Name: app.Name}
	if _, err := apptrigger.Edit(ctx, cli, key, edit, client.DryRunAll); err != nil {
		return writeError(err)
	}
	if err := u.Confirm(ctx, question, triggerDiff(before, after)); err != nil {
		return err
	}
	_, err := apptrigger.Edit(ctx, cli, key, edit)
	return writeError(err)
}
```

`apptrigger.Edit` reads the Application, applies the edit to `spec.triggers`, and patches with a JSON merge patch
guarded by `resourceVersion` (`client.MergeFromWithOptimisticLock`), reading again and retrying on conflict. The edit
functions are pure list helpers that VelaUX can share:

```go
// pkg/apptrigger/check.go @ 63c378bb9
func Add(triggers []v1beta1.ApplicationTrigger, t v1beta1.ApplicationTrigger) ([]v1beta1.ApplicationTrigger, error)     // "there is already a trigger %q"
func Replace(triggers []v1beta1.ApplicationTrigger, name string, t v1beta1.ApplicationTrigger) ([]v1beta1.ApplicationTrigger, error) // keeps its place
func Remove(triggers []v1beta1.ApplicationTrigger, name string) ([]v1beta1.ApplicationTrigger, error) // "there is no trigger %q"
```

`apptrigger.Check(ctx, c, app)` is admission's trigger check moved out of the webhook so both clients can call it:
the kinds the namespace allows (`KindsIn`), each source's TriggerDefinition and each action's ActionDefinition. With a
nil client it checks against `DefaultSettings()` and leaves both definitions out. A source whose properties hold an
expression, on an Application with expressions on, is left to reconcile (`Unresolved`, `"resolved at reconcile"`). The
CLI does not call `Check` itself (the dry run reaches it through the webhook); it is there for VelaUX's service to move
onto.

#### `vela trigger create APP [NAME]`

Flags: `--source TYPE`, `--action TYPE`, `--set name=value` (repeatable), `--values FILE|-`, `-n/--namespace`, `-e/--env`,
`--as-role`, `--reason`, `--for`. Every trigger and app command takes `-n/--namespace` ("specify the Kubernetes namespace
to use") and `-e/--env` ("specify environment name for application", from `addNamespaceAndEnvArg`): `-n` wins, else the
namespace of the vela env `-e` names, else of the current vela env (`GetFlagNamespace`, then `GetNamespaceFromEnv`).
`-e` only picks the namespace; it does not pick a VelaUX environment.

```
# Run the backup workflow every night
vela trigger create shop nightly --source cronjob --set source.schedule="0 2 * * *" \
  --set source.timeZone=Europe/Dublin --action run-workflowrun --set action.workflow=backup --set cooldown=1h

# From a file holding one spec.triggers entry
vela trigger create shop nightly --values nightly.yaml --yes
```

Order: pick the Application (any, with or without triggers) with the person's own client; get it in the acting role;
refuse a VelaUX Application; ask for the name in a terminal if not given; check it is a DNS-1123 label
(`trigger name "X": <reasons>`, exit 2); refuse a name already there (`shop/shop already has a trigger "nightly": vela
trigger edit changes it`, exit 2); build the trigger; write.

**`--set`** names one of three things:

| `--set` | Goes to | Typed by |
| --- | --- | --- |
| `source.<parameter>=v` | `source.properties` | the source type's parameter schema |
| `action.<parameter>=v` | `action.properties` | the action type's parameter schema |
| `filter`, `debounce`, `cooldown`, `concurrency`, `suspend` | the trigger's own field | durations by `time.ParseDuration`, `suspend` by `strconv.ParseBool` |

Values are parsed by Helm's strvals as strings, then typed by the schema, so `07` stays a string where the parameter is
a string and becomes 7 where it is an integer. Lists are `{a,b}`; `--set source.events={}` gives an empty list. A bare
`--set source=x` says `--set source: set its parameters as source.<parameter>=<value>`; anything else says `--set X: a
trigger has no X; set source.<parameter>, action.<parameter> or one of filter, debounce, cooldown, concurrency, suspend`.
All exit 2.

**`--values`** takes one `spec.triggers` entry as YAML, read strictly (`--values F is not a spec.triggers entry: ...`,
exit 2); a name in it must match the command's (`--values names trigger "a", not "b"`). `--source` and `--action` go
over the file, and `--set` over both.

**Forms.** Each part (source, action) is filled through the kit's `params.Form`, drawn with `form.FromOpenAPI` from the
type's parameter schema, with the prefix `source.` or `action.`, so a prompt and an error name the field as `--set` would.
Nothing given opens the form; some given asks only for what is missing. In a script, a missing required parameter is
named and the command exits 2. A required list left empty is refused there, before the dry run (exit 2).

CUE's OpenAPI encoder cannot encode a list that must hold an item (`[_, ...]`), so five shipped TriggerDefinitions,
`app-event`, `cluster-event`, `component-event`, `definition-update` and `workflowrun-event`, take a plain list and
refuse an empty one in a guard instead (local branch, commit `99e2cb99e`):

```cue
// vela-templates/definitions/triggers/app-event.yaml @ 63c378bb9
events: [...("deployed" | "unhealthy" | "healthy" | "workflow-failed" | "workflow-suspended" | "workflow-terminated" | "deleted")]
_atLeastOne: true & [if len(parameter.events) == 0 {"app-event needs at least one event"}, true][0]
```

The other four read the same, with their own list and name; [definitions.md](definitions.md) has each definition in
full. The guard is what admission and `vela def test` see; the form refuses first, from the field being required.

On success: `Trigger nightly added to shop/shop.`

#### `vela trigger edit APP TRIGGER`

Flags as create, plus `--unset NAME` (repeatable, named as `--set` names it).

```
# Fire an hour later
vela trigger edit shop nightly --set source.schedule="0 3 * * *"

# No cooldown any more
vela trigger edit shop nightly --unset cooldown --yes
```

- `--set`/`--unset` change single values and leave the rest.
- `--source` or `--action` with a different type starts that part afresh: its parameters start empty.
- `--values` replaces the whole trigger.
- A part the flags do not name is left as it is.
- Given nothing, a terminal opens every setting at its current value (`form.ModeEdit`); a script exits 2 with
  `nothing to change: give --set, --unset, --source, --action or --values`.
- No difference after building: `Trigger nightly of shop/shop is unchanged.` and nothing is written.

The question shows the change as YAML lines, `-` for what goes and `+` for what comes. On success:
`Trigger nightly of shop/shop changed.`

#### `vela trigger delete APP TRIGGER` (alias `rm`)

Removes the entry. A firing already running finishes. Question `Remove trigger nightly from shop/shop?`; on success
`Trigger nightly removed from shop/shop.`

#### `vela trigger suspend|resume APP TRIGGER`

Sets `spec.triggers[i].suspend` (`apptrigger.SetSuspended`, optimistic lock, retried on conflict). No confirmation, as
before the kit. Messages: `Trigger nightly of shop/checkout suspended.`, or `... is already suspended.` when nothing
changed (`resumed` likewise). An unknown trigger: `application shop/checkout has no trigger "x"`.

#### `vela app pause|resume APP`

Sets or clears the `controller.core.oam.dev/pause=true` label (`apptrigger.SetPaused`), the label the
`pause-reconciliation` action and VelaUX's Pause also use. The help says: "Nothing is applied or garbage collected, and
its status is not written, until it is resumed; its triggers keep firing." True of everything but `status.triggers`,
which the trigger status writer keeps writing. Messages: `Reconciliation of shop/checkout
paused.`, `... resumed.`, `... is already paused.`

Every write's long help says a GitOps tool applying the Application will set the change back: these commands patch the
live object.

### Acting in a role

Every write (create, edit, delete, suspend, resume, `vela app pause|resume`) takes `--as-role <project>/<role>`,
`--reason`, `--for` (local branch, `references/cli/trigger_acting.go` and `acting.go`).

- The person's own rights come first. The CLI runs an access review for `get` and `patch` on
  `applications.core.oam.dev` named `APP` in the namespace. Only when that says no does it look for roles the person may
  assume that would allow it. A 403 on its own never offers a role, since an admission webhook gives one for reasons no
  role fixes.
- The review runs before any form opens, so nobody fills in a form and is then refused.
- In a terminal it offers the role: `You may not change applications shop in shop. You can assume a role that may.`
  then `Assume developer in shop (up to 1h, needs a reason)?`, asks the reason and the length (default `30m`, or the
  role's longest if shorter; at least `10m`), and says `Using developer in shop until 3:12PM.` After an offered role
  it prints how to do it again without being asked:

  ```
  To do this again:
    vela trigger create shop nightly -n shop --source cronjob --set 'source.schedule=0 2 * * *' --as-role shop/developer --reason INC-42
  ```

- In a script it never assumes a role it was not told to. It exits 3 with the command that would work:

  ```
  you may not change applications web in payments-api. This would work:
    vela trigger delete web nightly -n payments-api --as-role payments-api/developer --reason ...
  ```

  With no role to offer: `you may not change applications web in payments-api, and there is no role you may assume
  that would let you` (exit 3). A role waiting for approval exits 4: `<role> in <ns> is <message>. Run this again once
  it is approved; vela access end <role> withdraws it`.
- With `--as-role` the Application is read and written in that role from the first `get` on.

### What the trigger commands use from the CLI kit and the role layer

Neither is upstream, and neither is designed here: the kit (`pkg/cmd/ui`, `pkg/cmd/ui/params`, `pkg/schema/form`) is
the CLI plan's, on kubevela `feat/cli-kit` `f57093ad3` and `feat/cli-params` `671279c6b`; the role layer
(`references/cli/acting.go`, `pkg/access/assume`, `AccessRole`, `AccessSession`, `vela access end`) is the access
model's, specified in KEP-2.37 (`2.37-access-model`, its README and `as-built.md`) and built on `feat/cli-assume`
`5f5cab4a9`. What follows is the contract the trigger commands rely on, read at `63c378bb9`, so a rebuild against
another version of either can tell what must hold.

**Kit calls** (`pkg/cmd/ui` @ `63c378bb9`):

| Call | Signature | What triggers rely on |
| --- | --- | --- |
| UI | `func New(streams util.IOStreams, o Options) *UI`, `Options{NoInput, Yes bool}` | interactive only when `!NoInput`, `CI` unset, and stdin and stderr are both terminals; plain (accessible) prompts when `ACCESSIBLE` is set or `TERM=dumb`. `cli.go`'s `NewUI` passes the global `--no-input` and `--yes/-y` |
| Pick | `func (u *UI) Pick(ctx, what, usage string, of []Option) (string, error)`, `Option{Value, Label, Note}` | in a script: `Usagef("a %s is required: %s", what, usage)`, exit 2 (`a source is required: --source TYPE`); no options: `there is no %s to pick`, exit 1; a list of 8 or more is filterable; the answer stays on screen as `Source: cronjob` |
| Confirm | `func (u *UI) Confirm(ctx, question, detail string) error` | `--yes` returns nil before anything else; in a script without it `Usagef("this needs --yes: %s", question)`; No is `ErrCancelled`; `detail` is the diff, printed to stderr first in accessible mode |
| Ask | `func (u *UI) Ask(ctx, question string) (bool, error)` | `--yes` does not answer it; a script reads no. Used for "Change N advanced settings?" and "Assume <role> in <ns> (...)?" |
| Fill | `func (u *UI) Fill(ctx, fields []Field, values map[string]any) (map[string]any, error)` | in a script, missing required fields with no default are `missing a, b: set with --set <name>=<value> or --values <file>` (exit 2); in a terminal, required and plain fields first, advanced ones only after a yes |
| Field | `Field{Name, Title, Description, Kind, Required, Secret, Advanced, Default, Current, Items, Options, Suggest, Pattern, Check}` | `Secret` is masked as typed and never printed |
| Notef | `func (u *UI) Notef(format string, args ...any)` | stderr, one line, terminal escapes stripped but colour kept |
| Print | `func (u *UI) Print(format string, data any, table Table) error`, `Table{Columns, Rows, Empty}` | `json` (two-space indent) and `yaml` print `data` to stdout; table or empty prints rows through a tabwriter, an empty cell as `-`; no rows prints `Empty` to stderr and nothing to stdout; any other `-o` is `-o x is not one of table, json, yaml` (exit 2) |
| Watch | `func (u *UI) Watch(ctx, every time.Duration, read func(ctx) ([]Line, bool, error)) error`, `Line{Name, Mark, State, Note}` | in a terminal, redrawn in place on stderr with a mark (`·` waiting, `~` running, `✓` done, `✗` failed); else each line printed to stderr once per change as `<Name> <State>[: <Note>]` |
| Repeat | `func (u *UI) Repeat(command string, args ...Arg)` | prints `To do this again:` and the line to stderr only when interactive |
| Command | `func Command(command string, args ...Arg) string`, `Arg{Flag, Value string; Secret bool}` | `Secret` with `--set` renders `--set <name>=...` (Value holds the name only); `Secret` otherwise renders `<flag> ...`; values are single-quoted unless every character is in `a-zA-Z0-9-_./:=@,+%` |
| errors | `ExitError{Code int; Err error}`, `Exit(code, format, ...)`, `Usagef(format, ...)`, `ExitCode(err) int`, `ErrCancelled` | codes 1 failed, 2 usage, 3 not permitted, 4 awaiting approval, 5 suspended; `ExitCode` takes the code from an `ExitError` anywhere in the chain, else 3 for any `Forbidden`, else 1 |

**Form calls** (`pkg/cmd/ui/params`, `pkg/schema/form` @ `63c378bb9`):

| Call | Signature | What triggers rely on |
| --- | --- | --- |
| schema | `func form.FromOpenAPI(api *openapi3.Schema) schema.UISchema` | a type's parameter schema (from `apptrigger.SourceSchema`/`ActionSchema`) drawn as a form: required first, then by how many sub-parameters, then by label |
| modes | `type form.Mode string`; `form.ModeNew = "new"`, `form.ModeEdit = "edit"` | create fills in `ModeNew`; edit in `ModeEdit` with `Stored` set to the trigger's current properties, so `+immutable` parameters lock once deployed |
| Form | `params.Form{Schema schema.UISchema; Prefix string; Mode form.Mode; Stored form.Values; Deployed *bool; Enabled func(string) bool; Choices func(ctx, *schema.UIParameter) ([]ui.Option, error)}` | triggers set `Schema`, `Mode`, `Stored`, and `Prefix` `source.` or `action.`, so a prompt or error names `source.schedule` as `--set` does |
| Fill | `func (f Form) Fill(ctx, u *ui.UI, given form.Values) (form.Values, error)` | nothing given, at a terminal: the whole form (or, in an edit, a pick of what to change); some given: only what is missing; script: nothing asked, missing is exit 2; every value checked against the schema before it returns |
| Flags | `params.Flags{Files, Sets []string}`, `AddTo(fs)`, `func (f *Flags) Read(s schema.UISchema, stdin io.Reader) (form.Values, error)` | `--values` files in order (`-` for stdin), then `--set` over them; the schema says each `--set` value's kind, so a string parameter keeps `07` and `1.10` as written |

The diff shown before a write is the trigger as YAML before and after, line by line through `difflib`, prefixed `- `,
`+ ` or two spaces (`triggerDiff`, `references/cli/trigger_edit.go`).

**Role calls** (`references/cli/acting.go`, `pkg/access/assume` @ `63c378bb9`):

| Call | Signature | What triggers rely on |
| --- | --- | --- |
| flags | `func (a *acting) addFlags(cmd *cobra.Command)` | `--as-role` ("Do this in a role you may assume, <project>/<role>, the project by its namespace. In a terminal you are offered one where you need it."), `--reason` ("Why you need the role; some roles require one."), `--for` ("How long the role is assumed for, at least 10m; 30m when unset, or the role's longest if that is shorter.") |
| need | `func on(verb string, gvr schema.GroupVersionResource, namespace, name string) assume.Need`, `Need{Verb, Group, Resource, Subresource, Name, Namespace}` | trigger writes ask for `on("get", applications, ns, app)` and `on("patch", applications, ns, app)` |
| as | `func (a *acting) as(cmd, args, u *ui.UI, f velacmd.Factory, c common.Args, needs ...assume.Need) (velacmd.Factory, common.Args, error)` and `asArgs(cmd, args, u, c, needs...) (common.Args, error)` | returns clients for whoever may do every need: the person, else a kept session, else a role; with no hub host (a fake client in tests) returns `f, c` unchanged; in a role it prints `Using <role> in <ns> until <3:04PM>.` |
| review | `func (l *Layer) Ensure(ctx, needs ...Need) (*Identity, error)` | an **access review** is one `SelfSubjectAccessReview` per need, as the person; nothing refused returns the person. Else each session kept under `~/.vela/sessions` with over a minute left is tried, nearest namespace first, and dropped if the hub says 401. Else `Hub.Candidates` lists the `AccessRole`s the person may assume that allow every need |
| offer | `Chooser`, set only when `u.Interactive()` | **a role is offered only** in a terminal, only after the review refused, and only when a candidate exists: one is asked with `Ask`, several with `Pick` (`--as-role <project>/<role>` as the script hint); then reason (only if the role requires one) and length through `Fill` |
| named | `func (l *Layer) As(ctx, role Role, ask Ask, needs ...Need)`, `Ask{Reason, For, Exemption, Wait}`, `Hub.Resolve(ctx, "<project>/<role>")` | `--as-role` skips the review of the person and opens or reuses a session in that role; a bad reference is exit 2 (`--as-role: a role is <project>/<role>, ...`); `Wait` is `approvalWait`, 30s |
| refused | `assume.NotPermitted{Needs; Candidates}`, `Error()` is `you may not <what>` plus `, and there is no role you may assume that would let you` when there are none | `explain` turns it into exit 3, adding `This would work:` (or `This may work` when the hub could not be asked and the role is only likely; `, once somebody approves the role` when it needs approval) and the command with `--as-role`, `--reason ...` where required |
| pending | `assume.Pending{Role; Session, Message}` | exit 4: `<role> in <ns> is <message>. Run this again once it is approved; vela access end <ns>/<role> withdraws it` |

`What(needs)` names the last need, `patch`/`update` read as `change`: `you may not change applications shop in shop`.

**Secrets in the repeated command.** The line is built from the Application, the trigger, `-n`, `--source`,
`--action`, `--values` and each `--set`/`--unset`:

```go
// references/cli/trigger_acting.go @ 63c378bb9
var secretParameter = regexp.MustCompile(`(?i)password|passwd|token|secret|credential|private|api-?key|auth`)

for _, s := range w.in.sets {
	name, value, _ := strings.Cut(s, "=")
	if secretParameter.MatchString(name) {
		out = append(out, ui.Arg{Flag: "--set", Value: name, Secret: true})
		continue
	}
	if u, err := url.Parse(value); err == nil && u.User != nil {
		value = u.Redacted()
	}
	out = append(out, ui.Arg{Flag: "--set", Value: name + "=" + value})
}
```

A `--set` whose name matches anywhere in its path prints as `name=...`; a URL with credentials prints redacted; every
other value prints as given, quoted where a shell needs it. So `--set action.apiToken=s3cret` becomes
`--set action.apiToken=...`. Commands without trigger flags (pause, suspend) fall back to the kit's rule, which hides
every `--set` value.

**Refusing an Application made in VelaUX.** VelaUX deploys from its own copy, so an edit made elsewhere is lost at its
next deploy. Every trigger write refuses an Application labelled `app.oam.dev/source-of-truth: from-velaux`:

```
shop/ux is managed in VelaUX, whose next deploy would undo this: change its triggers there
```

Exit 1. Reads work on it. `suspend` and `resume` refuse it too, after reading the Application in the acting role.
`vela app pause|resume` do not, on purpose: VelaUX keeps the pause label through a deploy
(`application_reconciliation.go` keeps `controller.core.oam.dev/pause` from the live object when it renders), so a pause
made in the CLI survives.

### Exit codes and messages

| Code | Means | Trigger commands |
| --- | --- | --- |
| 0 | done | |
| 1 | failed | admission refused (the dry run, whether the webhook answers 400 or 403); VelaUX Application; Application or trigger not found |
| 2 | wrong usage | missing argument in a script; bad `--set`; unknown type; a write without `--yes` in a script; bad name; duplicate name; nothing to change; missing required parameter |
| 3 | not permitted | the access review said no and no role was given; RBAC refused the patch |
| 4 | waiting for approval | an assumed role awaiting approval |
| 5 | a workflow suspended | not used here |

```go
// references/cli/trigger_edit.go @ 63c378bb9
// writeError is a refused write with the code to exit with: not permitted where RBAC refused it, failed where
// admission did, since no role changes admission's answer.
func writeError(err error) error {
	if !apierrors.IsForbidden(err) {
		return err
	}
	if strings.Contains(err.Error(), "admission webhook") {
		return &ui.ExitError{Code: ui.CodeFailed, Err: err}
	}
	return &ui.ExitError{Code: ui.CodeNotPermitted, Err: err}
}
```

vela-core's Application webhook refuses field errors with 400 (`admission.Errored(http.StatusBadRequest, ...)`) and some
refusals, such as an Application being deleted, with 403 (`admission.Denied`). Both exit 1: the API server's message for
a webhook refusal always holds `admission webhook "<name>" denied the request`, and `writeError` marks it before
`ui.ExitCode` would map a bare Forbidden to 3. Every trigger write goes through `writeError`: create, edit, delete,
suspend, resume and `vela app pause|resume`.

## VelaUX

VelaUX keeps an Application's spec in its own database and renders the Application at each deploy, so its triggers
follow the same path as its components and sources.

```mermaid
flowchart LR
    CR[Application CR<br/>spec.triggers] -- "sync (CR2UX): copies spec.triggers" --> DB[(VelaUX app row<br/>Triggers JSON column)]
    UI[Triggers tab] -- "POST/PUT/DELETE /app-triggers" --> DB
    DB -- "Deploy: renderOAMApplication writes spec.triggers" --> CR
    CR -- "status.triggers via GET .../envs/{env}/status" --> ST[status page, overview, graph]
```

### Server routes and permissions

All under `/api/v1/applications`. `app-triggers` are the Application's `spec.triggers`; the older `/triggers` stay
VelaUX's webhooks (`pkg/server/interfaces/api/application.go`, `588adb26`).

| Route | VelaUX permission | Does |
| --- | --- | --- |
| `GET /{appName}/app-triggers` | `appTrigger:list` | `{"triggers": [...]}` in spec order, from VelaUX's row |
| `GET /{appName}/app-triggers/{appTriggerName}` | `appTrigger:detail` | one `ApplicationTrigger`; 404 bcode 10037 |
| `POST /{appName}/app-triggers` | `appTrigger:create` | appends, after the check |
| `PUT /{appName}/app-triggers/{appTriggerName}` | `appTrigger:update` | replaces in place, name kept from the path |
| `DELETE /{appName}/app-triggers/{appTriggerName}` | `appTrigger:delete` | removes |
| `GET /{appName}/envs/{envName}/status`, `GET /{appName}/status` (existing) | `envBinding:status` | the Application's status, now with `status.triggers` |

The resource is `project:<p>/application:<a>/appTrigger:<name>`, path parameter `appTriggerName`
(`service/rbac.go`). The built-in `applications-read` key set grants `list` and `detail` on
`application:*/appTrigger:*`. Writes need a permission with `appTrigger` create, update or delete on that resource. No new permission or role
was added for them: the seeded ones already cover `appTrigger` through their wildcards (`service/rbac.go`,
`defaultProjectPermissionTemplate` and the roles made with each project):

| Built-in project role | Permissions | `appTrigger` |
| --- | --- | --- |
| `project-admin` | includes `app-management` (`project:{projectName}/application:*/*`, actions `*`) | list, detail, create, update, delete |
| `app-developer` | includes `app-management` | list, detail, create, update, delete |
| `project-viewer` | `app-view` (`application:*/*`, `detail` and `list`) | list, detail |

The platform `admin` role (its `admin` permission: resources `*`, actions `*`) has all of them. **Storage.** The triggers are a field of VelaUX's
application row, `Triggers []v1beta1.ApplicationTrigger` with `gorm:"serializer:json"`
(`pkg/server/domain/model/application.go`): one JSON text column, `triggers`, added by gorm's `AutoMigrate` at start on
MySQL and Postgres, and a field of the stored document on the Kubernetes (ConfigMap) and MongoDB datastores. There is
no hand-written migration; an older row reads as no triggers.

New bcodes (`pkg/server/utils/bcode/001_application.go`):

| Code | HTTP | Message |
| --- | --- | --- |
| 10036 | 400 | `the application already has a trigger of that name` |
| 10037 | 404 | `the application has no trigger of that name` |
| 10038 | 400 | `the trigger is not valid`, with the message replaced by why |
| 10035 (existing) | 400 | `this needs a newer KubeVela` |

**Kubernetes calls.** The `app-triggers` routes touch only VelaUX's database: `Store.Put` on the application row. The
cluster sees the change at the next Deploy, when `renderOAMApplication` sets `application.Spec.Triggers =
appModel.Triggers` and VelaUX applies the Application as it always does, through its kube client, which impersonates
the signed-in user when the request carries one. Status reads go through the same client.

**Writes need a KubeVela that runs triggers.** `ControllerCapabilities.ApplicationTriggers` is true for a vela-core
at `v1.13.0-alpha.0` or later, or one whose version cannot be read. Create and update call `needsController` and
return 10035 otherwise; reads and delete are not gated.

**A KubeVela new enough, with the gate off.** The capability is read from vela-core's version only, so a 1.13 vela-core
started without `--feature-gates=EnableApplicationTriggers=true` passes it: the tab offers New Trigger, and create and
update succeed into VelaUX's row. At Deploy vela-core's webhook admits the triggers with the warning
`spec.triggers: the EnableApplicationTriggers feature gate is off, so no trigger runs` (`ValidateTriggers` in
`pkg/webhook/core.oam.dev/v1beta1/application/validation.go`), and the controller never builds its trigger runner
(`newAppTriggers` is called only with the gate on), so no trigger fires and `status.triggers` stays empty. VelaUX
collects admission warnings on a deploy (`clients.WithWarnings`) and shows them in a toast that stays until dismissed,
"Application deployed, with warnings" (`utils/deploy.tsx`, `notifyDeployed`), so the gate's warning is the one place
VelaUX says so. The status page then shows no Triggers section, and the overview shows each trigger as "Not fired
yet".

**The check.** Create and update refuse a trigger as KubeVela's admission would, but leave the kinds a
`resource-watcher` may watch to admission at deploy, since they depend on the namespace it deploys to:

```go
// pkg/server/domain/service/application_app_trigger.go @ 588adb26
func (c *applicationServiceImpl) checkAppTrigger(ctx context.Context, app *model.Application, t v1beta1.ApplicationTrigger) error {
	if errs := validation.IsDNS1123Label(t.Name); len(errs) > 0 {
		return bcode.ErrInvalidAppTrigger.SetMessage("name: " + strings.Join(errs, "; "))
	}
	cr := &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: app.Name, Annotations: map[string]string{oam.AnnotationPublishVersion: "1"}},
		Spec:       v1beta1.ApplicationSpec{Triggers: []v1beta1.ApplicationTrigger{t}},
	}
	steps, err := c.workflowSteps(ctx, app) // every step and sub-step of every workflow the app has
	...
	if len(steps) > 0 {
		cr.Spec.Workflow = &v1beta1.Workflow{Steps: steps}
	}
	s := apptrigger.DefaultSettings()
	// the source's own kind is added to the allowed kinds; its namespace is the CR's
	...
	b := apptrigger.Build(cr, s, func(v1beta1.ApplicationTriggerAction) (engine.Action, error) {
		return engine.ActionFunc(nil), nil
	}, nil)
	if errs := b.Errors(); len(errs) > 0 {
		return bcode.ErrInvalidAppTrigger.SetMessage(errs.ToAggregate().Error())
	}
	return nil
}
```

Every VelaUX deploy sets a `publishVersion`, so the check sets one and the actions that need it may be chosen.
VelaUX keeps workflows apart from the CR, so the check builds them in: without a workflow KubeVela takes any step name.

### Screens

#### Triggers tab

`/applications/<app>/config/triggers`, the first tab of the Configure group, before Webhooks, Sources, Components and
Policies (`layout/Application/components/AppTabs/add.ts`, `appTabs`; upstream main has `appTabs` in `AppTabs/index.tsx`,
and this branch moves it to `add.ts` beside the helpers it already held, with a test of the order in
`utils/_test/apptabs.test.ts`). Its `+` opens the dialog. The hint reads "Run a workflow action when something
changes: an object, a schedule, a new chart or image."

![The Triggers tab](images/01-triggers-list.png)

Each row (`AppTriggerList`): name and source type, a Suspended badge, **When** (the same summary as the CLI's, with the
filter after `if`), **Does**, and row actions Suspend or Resume, Edit, Delete. A row expands to the source's
properties and its timing (debounce, cooldown, concurrency).

![A row expanded](images/02-triggers-row-expanded.png)

| Action | Shown when | Calls |
| --- | --- | --- |
| New Trigger | not read-only, KubeVela runs triggers, `appTrigger:*` create | opens the dialog |
| Suspend / Resume | not read-only, `appTrigger:<name>` update | `PUT .../app-triggers/<name>` with `suspend` flipped; toast "Trigger suspended" / "Trigger resumed" |
| Edit | not read-only | opens the dialog |
| Delete | not read-only, `appTrigger:<name>` delete | confirm "Are you sure want to delete this trigger?", then `DELETE`; toast "Trigger deleted" |

On a KubeVela without triggers the tab warns "This cluster's KubeVela does not run triggers: they need KubeVela 1.13
or later." and offers no New Trigger. While the application has VelaUX webhooks the tab says "Webhooks that start this
application's workflow are now under Webhooks." with a link. Empty: "There are no triggers".

![Suspending a trigger](images/07-nightly-suspended.png)

#### Add and edit dialog

`AppTriggerDialog`, titled New Trigger or Edit Trigger, in two cards. **When**: Name (required, `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`,
"Lower case letters, numbers and hyphens", locked in an edit), Source, the source's fields, and Filter ("Fires only
when true: CUE, or CEL written $( ), over context.event, context.data and context.changed."). **Then**: Action, a Step
for `suspend`, `resume` and `restart-step` (required for `restart-step`, else "Empty acts on the whole workflow."), a
Version for `update-revision` ("Empty bumps the last number of the publishVersion.", which is wrong: see below), Debounce ("Wait for quiet."),
Cooldown ("Least time between firings."), both checked as Go durations ("A duration, such as 30s or 10m"), Concurrency
(Allow or Forbid, empty reads "One after another"), and "Suspended: kept, but does not fire".

| Source | Fields |
| --- | --- |
| `resource-watcher` | API Version*, Kind*, Object Name ("Empty watches every one in the namespace."), Events ("Empty fires on every event.") |
| `cronjob` | Schedule*, Time Zone ("Empty is UTC.") |
| `application` | Phases ("Fires when the application moves into one of these. Empty is every phase.") |
| `helm-repository` | Registry*, Chart*, Version (a semver range), Poll Every ("Empty is 5m.") |
| `oci` | Registry*, Repository*, Tag ("Fires when the tag moves. Or give a version range."), Version, Poll Every |
| `git` | Registry*, Branch, Version, Poll Every |

**The update-revision hint is wrong.** With no version, the controller's `update-revision` parses the whole
`app.oam.dev/publishVersion` as an integer and adds one; anything else fails the firing with
`app.oam.dev/publishVersion "v1.4" is not an integer to add one to: give the trigger a version`
(`pkg/apptrigger/update_revision.go`, the same at the `4e8046881` VelaUX pins and at `9aeec8d37`). So `7` becomes `8`,
and `1.2.3` is refused, not made `1.2.4`. The hint should read "Empty adds one to a whole-number publishVersion."

Properties the form does not edit (such as `matchingLabels`) are kept while the source type stays the same; a new type
starts afresh (`utils/appTrigger.ts`, `fromForm`).

![New trigger, resource-watcher](images/03-new-trigger-resource-watcher.png)

![New trigger, oci with update-revision](images/04-new-trigger-oci-update-revision.png)

![Editing a trigger](images/06-edit-trigger.png)

Choosing `pause-reconciliation` shows "Stops applying changes until resumed. Triggers keep firing, so another can
resume it." This is the pause reconciliation action in VelaUX: a pair of triggers (`pause-reconciliation`,
`resume-reconciliation`), not a pause with a duration.

![The pause-reconciliation action](images/14-pause-reconciliation-action.png)

**Refused, with the reason.** The service's check answers in admission's words, which the dialog shows as the error
toast and stays open:

![Refused with the reason](images/05-refused-with-reason.png)

#### Status page

On an environment's status page, a Triggers section after Sources
(`TriggerStatusList`), from `status.triggers` of that environment's Application. Columns Name, State, Last Fired,
Next, Found. A row expands to its message, what a registry source last found as the values `triggers.<name>.<key>`
reads, and "Last firings" (time, result, message), or "Not fired yet".

![Status page Triggers section](images/09-status-triggers.png)

State reads (`utils/triggerStatus.ts`): `suspended` gives Suspended; else the last result (Succeeded reads Fired,
Failed, Dropped); else a message reads Waiting; else Watching. Found is the observed `version`, else `tag`, else the
first seven characters of `commit`. VelaUX shows status history only; it does not read Events, so firings while paused
are not shown there.

#### Overview card

The application overview counts triggers beside Environments, Targets and the rest, and lists the spec's triggers,
in spec order, in one bordered card (`TriggerOverviewList`, `index.less`). Each row is a link to the Triggers tab and a
four-column grid: a blue thunderbolt icon (`#2563eb`); the name in bold; what fires it, an arrow, and what it does in
code type (`sourceSummary(t) → actionSummary(t)`, cut with an ellipsis); and the latest firing. That last column is a
Suspended badge for a suspended trigger; else, once it has fired in any environment, a badge for the result with how
long ago, plus the environment's name when the application has more than one; else "Not fired yet" in grey. When the
latest firing did not fail but one in another environment did, a Failed badge follows, its title naming the
environments (`triggerOverview` in `utils/triggerStatus.ts` reads every environment's `status.triggers`).

Tones are the shared `StatusBadge` ones (`components/StatusBadge/index.less`): healthy `#16a34a`, progressing
`#2563eb`, suspended `#d97706`, failed `#dc2626`, neutral `#94a3b8`. A result maps as Succeeded to Fired (healthy),
Failed (failed), Dropped (suspended), anything else neutral (`firingResult`). A trigger's state maps as Suspended
(neutral), then the last result as above, then Waiting when it has a message (progressing), else Watching (neutral)
(`triggerState`).

![Overview with triggers](images/11-overview-triggers.png)

#### Graph nodes

On the Application Graph, the triggers an environment runs are one card with a row each, linked once to the
Application node, which every action acts on (`ApplicationGraph/triggers.ts`, `triggerGroup`). The card is built from
that environment's `status.triggers`, with each row's spec found by name in `spec.triggers` (read with
`GET .../app-triggers` when the graph loads); with no status entries there is no card. A trigger still in status but
gone from the spec is drawn without its action.

What changed in `TreeGraph` (`components/TreeGraph`):

| File | Change |
| --- | --- |
| `interface.tsx` | a node type `triggers`, and `triggerRows?: Array<{status: ApplicationTriggerStatus; spec?: ApplicationTrigger}>` on a node |
| `utils.tsx` | a triggers node is 300 wide and `46 + 60 × rows` high, so the layout leaves it room |
| `index.tsx` | `renderTriggersNode`: a head (thunderbolt, "Triggers"), then a row per trigger: name and a `StatusBadge` for `triggerState`, over `actionSummary` in code type; each row is the hover target of a `Balloon` with `triggerTooltip`. The card goes in `root.detached`, the nodes with no parent in the tree, beside the data-flow nodes. Edges into the Application node now end at its round icon, which overhangs its box by 10px on the left |
| `component-node.less`, `index.less` | the card on `#f8fafc` with no icon column or tone of its own; the head 36px, white, bold `#334155` text, blue icon; each row a white 52px card with a 3px left edge in its state's tone (healthy `#16a34a`, failed `#dc2626`, suspended `#d97706`, progressing `#2563eb`, else `#cbd5e1`) |
| `tooltip.ts` | `triggerTooltip(status, spec?)`: title the trigger's name, then Kind Trigger, When, Does, Suspended (Yes only when it is), Last fired and Next in local time, Last result, Found, and the status message below |

The tooltip claims no health; the badge carries the state. Hovering a row shows Kind Trigger, When,
Does, Suspended, Last fired, Last result, Next and Found; the tooltip claims no health, the badge carries the state.

![Graph, triggers as one card](images/15-application-graph-grouped.png)

![Graph, hovering a trigger](images/16-application-graph-grouped-hover.png)

The tooltip's fields, from the first layout, which drew one node per trigger:

![Tooltip fields](images/13-application-graph-trigger-hover.png)

#### Webhooks tab

VelaUX's own webhook triggers (`model.ApplicationTrigger`, its database, the `/triggers` routes) move to a Webhooks tab
at `/config/webhooks`, button New Webhook, hint "Webhooks that start a workflow from outside." Only the label and route
change: the model, table and API names stay.

![The Webhooks tab](images/08-webhooks-tab.png)

### VelaUX lags the API

The VelaUX branch pins kubevela `briankane/kubevela v0.0.0-20261220121905-4e8046881ce6`, from before ActionDefinitions
and TriggerDefinitions. Rebuilt on `9aeec8d37` it must change in three places, below. **Everything in this section is
proposed**: none of it is built.

| VelaUX at `588adb26` | API at `9aeec8d37` | Change |
| --- | --- | --- |
| `action: {type, step?, version?}` | `action: {type, properties?}` | step and version move into `action.properties`; the TS type and `fromForm`/`toForm` follow |
| six hand-drawn sources (`application` among them) | `cronjob`, `resource-watcher` and every TriggerDefinition (`app-event` replaces `application`) | forms drawn from schemas the server serves |
| nine hand-listed actions | the ActionDefinitions in `vela-system` | listed from the cluster |
| `apptrigger.Build(cr, s, ...)` | `Build(ctx, ...)`, and `apptrigger.Check` | the service calls `Check` |

#### Routes for the types and their schemas (proposed)

Four read routes, under `/api/v1/app-trigger-types`, answering what `vela trigger types|actions [-o json]` answers, so
the CLI and VelaUX list the same thing from the same functions:

| Route | VelaUX permission | Answers |
| --- | --- | --- |
| `GET /sources` | `definition:*` list (`definition-view`, which every built-in project role has) | `{"types": [{"name", "builtin", "description"}]}`: `cronjob` and `resource-watcher` (`apptrigger.BuiltinSources`), then every TriggerDefinition in `vela-system`, its description from `definition.oam.dev/description`, sorted by name |
| `GET /sources/{type}` | `definition:<type>` detail | `{"name", "builtin", "description", "schema", "uiSchema"}` |
| `GET /actions` | `definition:*` list | the ActionDefinitions in `vela-system`, the same shape |
| `GET /actions/{type}` | `definition:<type>` detail | the same shape as a source's |

`schema` is the OpenAPI schema of the type's parameter, `apptrigger.SourceSchema(ctx, cli, type)` or
`ActionSchema(ctx, cli, type)` unmarshalled into `*openapi3.Schema`; `uiSchema` is that schema drawn as VelaUX draws any
definition without a generated UI schema, `renderDefaultUISchema` (`service/definition.go`), with the same `+ui:` hints.
The DTO reuses `DetailDefinitionResponse`'s `schema` and `uiSchema` fields, so the existing form renderer
(`components/UISchema`) reads it unchanged. An unknown type is 404 with a new bcode. The reads go through VelaUX's kube
client, which impersonates the signed-in user, so they also need `get` and `list` on `triggerdefinitions` and
`actiondefinitions` in `vela-system`: KubeVela's reader roles should carry that, and the routes report a 403 from the
API server as it is rather than as an empty list.

#### The check's result (proposed)

Create and update call `apptrigger.Check(ctx, c, cr) field.ErrorList`, with `cr` the Application as
`renderOAMApplication` would write it, holding the one trigger and the steps of every workflow VelaUX stores apart
(the only part of today's `checkAppTrigger` that stays). Today the service flattens a refusal into bcode 10038's
message. Instead it answers 400, bcode 10038, with the errors kept apart:

```go
// pkg/server/interfaces/api/dto/v1 (proposed)
// AppTriggerRefusal is why a trigger was refused, one entry a field, in admission's words.
type AppTriggerRefusal struct {
	BusinessCode int32             `json:"BusinessCode"`
	Message      string            `json:"Message"` // errs.ToAggregate().Error(), as admission would say it
	Fields       []AppTriggerField `json:"fields"`
}

type AppTriggerField struct {
	// Field is the form's own path: source.properties.schedule reads as source.schedule, action.properties.step as
	// action.step, and name, filter, debounce, cooldown, concurrency stay as they are.
	Field  string `json:"field"`
	Reason string `json:"reason"` // field.ErrorType: FieldValueRequired, FieldValueInvalid, FieldValueNotSupported, ...
	Detail string `json:"detail"`
}
```

`Field` is `field.Error.Field` with the `spec.triggers[0].` prefix taken off and `properties.` folded away, so the
dialog can mark the input it names. A `field.InternalError` (the kinds a namespace may watch could not be read) is 500,
not a refusal. `Check` with a nil client checks against `DefaultSettings` only; the service always passes its client,
so the source's TriggerDefinition and the action's ActionDefinition are checked as admission checks them.

#### The dialog drawn from schemas (proposed)

```mermaid
sequenceDiagram
    participant D as AppTriggerDialog
    participant S as VelaUX server
    participant K as vela-system
    D->>S: GET /app-trigger-types/sources, /actions
    S->>K: list TriggerDefinitions, ActionDefinitions
    S-->>D: types for the Source and Action selects
    D->>S: GET /app-trigger-types/sources/{type} on a pick
    S->>K: read the definition, SourceSchema
    S-->>D: schema, uiSchema
    D->>S: POST /applications/{app}/app-triggers
    S->>S: apptrigger.Check
    S-->>D: 200, or 400 AppTriggerRefusal with fields
```

- **When** keeps Name and Filter, and **Then** keeps Debounce, Cooldown, Concurrency and Suspended: those are the
  trigger's own fields, not a type's, so they stay hand-drawn.
- The Source select lists `GET /sources`, the description as each option's note; the source's fields are the
  `UISchema` form for its `uiSchema`, writing `source.properties`. The Action select and fields likewise, writing
  `action.properties`, which replaces today's Step and Version inputs (and the wrong update-revision hint, which then
  comes from the ActionDefinition's own `+usage`).
- Changing a type keeps no properties, as today; an edit opens with the stored properties, unknown ones kept as
  `fromForm` keeps them now.
- A refusal marks each `fields[].field` on its input with its `detail`, and shows `Message` in the toast as today.
- With no TriggerDefinitions installed the Source select still offers the two built-in sources, which need none.

## Rules that are easy to get wrong

| Rule | Why the obvious approach fails |
| --- | --- |
| VelaUX stores `spec.triggers` on its app row: the sync copies them and the render writes them back. | VelaUX renders the whole Application and applies it as a three-way merge, so a field it never stored is removed when the last-applied record holds it: an Application given triggers with `vela up` lost them on its next VelaUX deploy. |
| A CLI write is refused by a server-side dry run of the same patch, never by a client copy of the check. | A second copy drifts from admission; the dry run gives admission's own words and field paths. |
| The access review runs before any form opens. | Otherwise somebody fills a form and is then refused. |
| A 403 alone never offers a role. | An admission webhook also answers 403, for reasons no role fixes. |
| `--yes` answers only the last confirmation. | It must never pick an Application, a type or a role for a script. |
| A `--set` whose name says it is secret prints as `name=...` in the repeated command; a URL prints redacted. | The repeated line is printed to the terminal and lands in scrollback and logs. |
| `trigger history` takes an Event only when it is over a second newer than status's newest firing of that trigger. | The controller records the Event as the engine reports the firing, about when the status writer picks it up, so without the margin every firing shows twice. |
| `-o` output is an object (`{"triggers": [...]}`), never a bare list. | jsonpath cannot address a bare list's items. |
| VelaUX's service check sets a `publishVersion` and builds every workflow's steps into the CR. | Every VelaUX deploy sets one; and KubeVela takes any step name when the CR has no workflow, so a bad step would pass. |
| VelaUX's check leaves the watched kind to admission at deploy. | The kinds allowed depend on the namespace the app deploys to, which differs per environment. |
| A paused Application's status is stale except `status.triggers`, which a separate writer keeps current. | The reconcile returns early for a paused Application, but the engine keeps firing and its status writer patches `status.triggers` alone. A client that reads the pause as "all status frozen" shows trigger status as stale when it is not. |

## Files

Build in this order: the shared package, then the read commands, then the writes, then VelaUX.

| # | File | Branch | What |
| --- | --- | --- | --- |
| 1 | `pkg/apptrigger/apptrigger.go` | fork | `SetPaused`, `SetSuspended`, `ObservedOf` |
| 2 | `pkg/apptrigger/check.go` | local | `Check`, `Unresolved`, `Index`, `Add`, `Replace`, `Remove`, `Edit` |
| 3 | `pkg/apptrigger/schema.go`, `schema_cronjob.cue`, `schema_resource_watcher.cue` | local | `SourceSchema`, `ActionSchema`, `BuiltinSources` |
| 4 | `references/cli/trigger.go` | fork | views, `vela status` section and `--triggers`, `ls`, `suspend`/`resume`, `vela app pause`/`resume` |
| 5 | `references/cli/status.go` | fork | `--triggers` flag, the overview call |
| 6 | `references/cli/trigger_edit.go` | local | create, edit, delete, show, history, types, actions |
| 7 | `references/cli/trigger_acting.go` | local | role assumption on trigger writes, the repeated command |
| 8 | `references/cli/acting.go`, `pkg/access/assume` | local (from the access work) | the shared assume layer |
| 9 | `pkg/cmd/ui`, `pkg/cmd/ui/params`, `pkg/schema/form` | local (the CLI kit) | prompts, forms, output, exit codes |
| 10 | velaux `pkg/server/domain/model/application.go`, `event/sync/convert.go`, `service/application.go` | fork | `Triggers` column, sync, render |
| 11 | velaux `service/application_app_trigger.go`, `interfaces/api/application.go`, `dto/v1/types.go`, `bcode/001_application.go`, `service/rbac.go`, `service/permission_set.go`, `service/capabilities.go` | fork | routes, check, permissions, capability |
| 12 | velaux-data `api/application.ts`; velaux-ui `api/application.ts` | fork | types and calls |
| 13 | velaux-ui `ApplicationConfig/components/AppTriggerList`, `AppTriggerDialog`, `TriggerOverviewList`, `ApplicationConfig/index.tsx`, `utils/appTrigger.ts` | fork | Triggers tab, dialog, overview |
| 14 | velaux-ui `ApplicationStatus/components/TriggerStatusList`, `utils/triggerStatus.ts` | fork | status page |
| 15 | velaux-ui `ApplicationStatus/components/ApplicationGraph/triggers.ts`, `components/TreeGraph/*` | fork | graph card and tooltip |
| 16 | velaux-ui `layout/Application/components/AppTabs/add.ts`, `index.tsx` | fork | tab order, Webhooks tab |

## Dependencies

| Piece | Needs |
| --- | --- |
| kubevela `feat/application-triggers` `9aeec8d37` (fork) | kube-trigger fork, pkg fork, as the README's Dependencies say |
| kubevela `feat/trigger-cli` `63c378bb9` (local) | merges `feat/application-triggers` `9aeec8d37`, `feat/cli-params` `671279c6b` (the kit plus `params`, off upstream master), `feat/cli-assume` `5f5cab4a9` (which brings `feat/tenants-prototype`). go.mod carries `replace github.com/kubevela/kube-trigger => github.com/briankane/kube-trigger v0.0.0-20261224075101-e1578c551de7` and `replace github.com/kubevela/pkg => github.com/briankane/pkg v0.0.0-20261223213629-44e91e2f3301` |
| building `feat/trigger-cli` | only through a workspace file over `kubevela-cli` and pkg `feat/trigger-cli-pkg` `58f327d` (local: the trigger pkg fork `44e91e2` merged with `feat/tenants-call-check` `983405c`), with `replace github.com/docker/docker => github.com/docker/docker v28.3.3+incompatible` and `replace github.com/kubevela/workflow => github.com/kubevela/workflow v0.8.0`. `GOWORK=off` fails until both pkg sides are pushed and pinned |
| velaux `feat/app-triggers` `588adb26` (fork, off upstream main) | pin commits `4915f43d` and `0fccbaec` (not for merge): `replace github.com/oam-dev/kubevela => github.com/briankane/kubevela v0.0.0-20261220121905-4e8046881ce6`, `replace github.com/kubevela/kube-trigger => github.com/briankane/kube-trigger v0.0.0-20261220121806-e4d3920104b7`, workflow `v0.8.0`, pkg `v1.12.0`. Swapped for upstream versions once KEP-2.39 lands |

## Tests

### Unit

| File | Covers |
| --- | --- |
| `references/cli/trigger_test.go` | what WHEN, DOES and STATE say; Pending before status; the status overview and a failed trigger's reason; no section without triggers; the paused line; `--triggers` history and what was found; `-o json`; `ls -A` |
| `references/cli/trigger_edit_test.go` | create from flags; a string parameter kept as written (`07`); create naming what is missing; create from `--values`; edit with set, unset and a type change; delete; writes refusing a VelaUX Application; show; history adding what only Events have; types and actions; create asking at a terminal; `--set x={}` gives an empty list |
| `references/cli/trigger_acting_test.go` | a script's refused write is told the role that would let it, with `action.apiToken=...` and never the value, and assumes nothing; with `--as-role` the Application is read and written in the role |
| `pkg/apptrigger/check_test.go` | `Check` refuses as admission does; the list edits; `Edit` writes only without dry run; schemas of the built-in sources; every shipped definition has a schema; an `app-event` trigger needs an event |
| velaux `service/application_test.go` "Test application triggers" | create, duplicate (10036), a step no workflow has (message names the step), update, not found (10037), delete; the pause-reconciliation actions accepted |
| velaux `event/sync/cr2ux_test.go` | the sync keeps `spec.triggers` |
| velaux `interfaces/api/testdata/route_access.txt` | each `app-triggers` route and its permission |
| velaux-ui `appTrigger.test.ts`, `triggerStatus.test.ts`, `triggergraph.test.ts`, `apptabs.test.ts` | form round trip, kept properties, fresh type, dropped step or version; summaries; state, results, found; overview across environments; one graph node linked once; Triggers before Webhooks |

### Live CLI check

19 checks against a real vela-core on k3d, as an admin, as a reader and against a VelaUX Application. Proven
2026-12-27 at `0d071ff7a`, before the `63c378bb9` fix: all pass. The fix's two rules (an admission 403 exits 1; suspend
and resume refuse a VelaUX Application) are covered by unit tests only (`TestAnAdmissionRefusalExitsFailedAndAnRBACOneNotPermitted`,
the suspend and resume cases of `TestTriggerWritesRefuseAnApplicationVelaUXManages`); the live check has not been run
again.

**Cluster.** A k3d cluster `kt-builtins` without traefik, the vela-core image built from `feat/trigger-cli` imported,
and the chart from that branch:

```sh
k3d cluster create kt-builtins --no-lb --k3s-arg '--disable=traefik@server:0' \
  --kubeconfig-update-default=false --kubeconfig-switch-context=false --wait
k3d kubeconfig get kt-builtins > ~/.config/k3d/kubeconfig-kt-builtins.yaml
export KUBECONFIG=~/.config/k3d/kubeconfig-kt-builtins.yaml
k3d image import -c kt-builtins kt-defs/vela-core:dev4
helm upgrade --install kubevela charts/vela-core -n vela-system --create-namespace --wait --timeout 8m \
  --set image.repository=kt-defs/vela-core --set image.tag=dev4 --set image.pullPolicy=IfNotPresent \
  --set multicluster.enabled=true --set multicluster.metrics.enabled=true \
  --set authentication.enabled=true --set authentication.withUser=true \
  --set featureGates.enableApplicationTriggers=true --set featureGates.enableCelExpressions=true
```

**Applications.** Two in namespace `shop`, `shop` and `ux`, the second labelled as made in VelaUX:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata:
  name: shop          # and again as ux
  namespace: shop
spec:
  components:
    - name: web
      type: k8s-objects
      properties:
        objects:
          - apiVersion: v1
            kind: ConfigMap
            metadata: {name: shop-web}
```

```sh
kubectl -n shop label applications.core.oam.dev ux app.oam.dev/source-of-truth=from-velaux --overwrite
```

**Reader.** A ServiceAccount with `get`,`list` on Applications in `shop` and on the two definition kinds cluster-wide,
used through a kubeconfig with its token:

```sh
kubectl -n shop create sa reader
kubectl -n shop create role app-reader --verb=get,list --resource=applications.core.oam.dev
kubectl -n shop create rolebinding reader --role=app-reader --serviceaccount=shop:reader
kubectl create clusterrole trigger-defs-reader --verb=get,list \
  --resource=triggerdefinitions.core.oam.dev,actiondefinitions.core.oam.dev
kubectl create clusterrolebinding reader-defs --clusterrole=trigger-defs-reader --serviceaccount=shop:reader
```

**Checks**, each by exit code and an output pattern:

| # | Command | Exit | Output matches |
| --- | --- | --- | --- |
| 1 | `vela trigger types` | 0 | `cronjob.*built in` |
| 2 | `vela trigger types show cronjob` | 0 | `schedule +string +yes` |
| 3 | `vela trigger actions ls` | 0 | `run-workflowrun` |
| 4 | `vela trigger create shop nightly -n shop --source cronjob --set 'source.schedule=0 2 * * *' --action restart-workflow` (no `--yes`, script) | 2 | `needs --yes` |
| 5 | same with `--set 'source.schedule=not a schedule' -y` | 1 | `admission webhook\|schedule` |
| 6 | `spec.triggers` of `shop` after 5 | | empty: a refused create writes nothing |
| 7 | `vela trigger create shop deploys -n shop --source app-event --set 'source.events={}' --action restart-workflow -y` | 2 | `source.events` |
| 8 | `vela trigger create shop nightly -n shop --source cronjob --set 'source.schedule=0 2 * * *' --set source.timeZone=Europe/Dublin --action restart-workflow --set cooldown=1h -y` | 0 | `added to shop/shop` |
| 9 | `spec.triggers[0].source.properties.timeZone` | | `Europe/Dublin` |
| 10 | `vela trigger edit shop nightly -n shop --set 'source.schedule=0 3 * * *' --unset cooldown -y` | 0 | `changed` |
| 11 | `spec.triggers[0]` | | schedule `0 3 * * *`, no cooldown |
| 12 | `vela trigger show shop nightly -n shop` | 0 | `Source: +cronjob` |
| 13 | `vela trigger show shop nightly -n shop -o json` | 0 | `"app": "shop"` |
| 14 | `vela trigger history shop -n shop` | 0 | `No firings recorded\|firings` |
| 15 | `vela trigger create ux nightly -n shop --source cronjob --set 'source.schedule=0 2 * * *' --action restart-workflow -y` | 1 | `managed in VelaUX` |
| 16 | as reader: `vela trigger show shop nightly -n shop` | 0 | `Trigger: +nightly` |
| 17 | as reader: `vela trigger delete shop nightly -n shop -y` | 3 | `forbidden\|you may not change` |
| 18 | `vela trigger delete shop nightly -n shop -y` | 0 | `removed from shop/shop` |
| 19 | `spec.triggers` of `shop` | | empty |

Check 17 printed: `you may not change applications shop in shop, and there is no role you may assume that would let you`.

### The read commands on a live Application

Recorded 2026-12-20 on an Application `checkout` in `shop` with six triggers, against the build of that day (source
`application` has since become `app-event`, and step and version have moved into `action.properties`):

```
$ vela trigger suspend checkout nightly -n shop
Trigger nightly of shop/checkout suspended.
Trigger nightly of shop/checkout is already suspended.

$ vela app pause checkout -n shop
Reconciliation of shop/checkout paused.

$ vela app resume checkout -n shop
Reconciliation of shop/checkout resumed.
```

### VelaUX

Proven on k3d with the screenshots above (2026-12-20): add, edit, refuse with the reason, suspend, status, overview and
graph against a running controller. A `freeze`/`thaw` pair of ConfigMap triggers set and cleared
`controller.core.oam.dev/pause`, and `thaw` fired while paused.

## Decisions and open questions

### Decided

| Decision | Rejected | Why |
| --- | --- | --- |
| A trigger write is checked by a server-side dry run | a client copy of admission's check | one source of truth, admission's words |
| Every write refuses an Application VelaUX manages, with no link yet | editing it anyway | VelaUX's next deploy undoes it; a link needs `vela login` |
| An RBAC refusal exits 3; an admission refusal, which no role fixes, exits 1 | one code for both | a script can tell "ask for a role" from "fix the trigger" |
| `--set source.X`/`action.X` for parameters, bare names for the trigger's own fields | flat names | a source and an action may share a parameter name |
| Forms drawn from each type's parameter schema | hand-drawn forms per type | every shipped or custom type gets a form |
| VelaUX: spec.triggers take the Triggers tab; webhooks become Webhooks | a second tab name for spec.triggers | Triggers is what KubeVela calls them; label and route only, so nothing in VelaUX's database moves |
| History in `status.triggers[].history` (last five) plus Events | VelaUX keeping its own history | the CLI and VelaUX read the same thing |
| Pause as a pair of actions | pause with a duration | a paused app's triggers keep firing, so a second trigger resumes it |
| Overview and graph both show triggers; the graph tooltip claims no health | one or the other | |
| `vela trigger` covers Applications only; planes get `vela plane trigger` | one noun for both | a different shape, edited as part of a plane version |

### Open

1. **Should `spec.triggers` replace VelaUX's webhooks?** VelaUX webhooks are `model.ApplicationTrigger` rows in
   VelaUX's own database, routes `/{appName}/triggers`, a token URL that starts a workflow, with payload types (custom,
   ACR, Harbor, DockerHub, JFrog) that can set a component's image. They live only in VelaUX: an Application applied with
   `vela up` has none, and they are lost if VelaUX's database is. `spec.triggers` already does the actions
   (`restart-workflow`, `update-revision` with a version from the event) and the registry case (`oci` polls for new
   tags). A `webhook` source type, served by vela-core or a small receiver, would make them plain Application triggers:
   in the spec, in GitOps, in `vela def test`. To settle first:
   - who receives the call: vela-core has no public ingress, VelaUX does; a receiver in VelaUX that only hands the event
     to the engine keeps the URL where registries already point;
   - auth: VelaUX's per-webhook token against a Secret-backed token the trigger names;
   - the image-setting payloads: an action that patches a component's image is a spec write, which `update-revision`
     avoids on purpose (GitOps drift);
   - migrating existing webhook rows, and the Webhooks tab.
   The README keeps `webhook` out of core for the first reason.
2. **VelaUX writes reach the cluster at the next Deploy.** Add, edit, delete and suspend in VelaUX change VelaUX's row
   only, and the toast ("Trigger suspended") does not say a deploy is needed. Either say so, or apply `spec.triggers`
   to the deployed Applications directly.
3. **The CLI's paused messages overstate the pause.** `vela status`, `vela status --triggers`, `vela app pause --help`
   and `vela trigger history --help` say status is not written while paused, or that firings since show only as
   Events; the controller keeps writing `status.triggers` while paused. The messages should say "status, but for its
   triggers', is as it was when paused" and drop the Events claim.
4. **Editing a trigger makes the editor the Application's identity** where AuthenticateApplication stamps whoever last
   wrote it, so an assumed role becomes the identity actions run as. The CLI should say so when the editor is not the
   stamped user; the access work to confirm this is wanted.
5. **Using a type** needs `use` on the TriggerDefinition and ActionDefinition once definition access (KEP-2.29, KEP-2.37)
   covers these kinds; today any installed type is allowed.
6. **`vela def`** does not know TriggerDefinition or ActionDefinition (`list`, `get`, `apply`, `render`); `vela def test`
   already has `test.#Trigger`.
7. **The CLI's "do this again" line** prints only after a role was offered in a terminal, not after every interactive
   create, as the CLI plan's example shows.
8. **VelaUX's status page reads no Events,** so firings beyond the five status keeps show only in `vela trigger history`.
9. **A change to `spec.triggers` while paused waits.** The engine keeps the triggers it had; a trigger added or edited
   while paused starts only on resume. The CLI's paused line says "changes wait", but VelaUX's Triggers tab does not.
10. **VelaUX's update-revision hint is wrong**: see the dialog section.

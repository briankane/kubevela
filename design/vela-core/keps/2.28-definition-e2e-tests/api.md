# KEP-2.28 API reference: `vela/test` scenarios

Every name a scenario file can use, with its fields, what it does, and an example. The [KEP](README.md) explains
why the API is shaped this way; this page is the reference to write against. The two change together: a change
to the API changes both, in the same commit.

**Status.** Nothing here has shipped. Each entry is one of:

| Mark | Means |
| --- | --- |
| (none) | In the KEP as agreed |
| **Proposed** | Discussed and being trialled, not yet in the KEP |

Signatures are written as CUE: `?` is optional, `*x` is the default, `|` separates choices.

- [Conventions](#conventions)
- [Files and cases](#files-and-cases)
- [Checks](#checks)
- [What a check reads](#what-a-check-reads)
- [Matchers](#matchers)
- [Actions](#actions)
- [Building applications](#building-applications)
- [Controller and upgrades](#controller-and-upgrades) (proposed)
- [Running scenarios](#running-scenarios)

## Conventions

These hold for every entry below, so the entries do not repeat them.

| Convention | Rule |
| --- | --- |
| Fields at the top level | Every `vela/test` action takes its fields at the top level (`test.#WorkflowSuspend & {app: "shop"}`) and mirrors each into `$params`, which the provider reads. Writing `$params` works too; writing both is fine when they agree |
| `$returns` | What an action or check produced, for later steps: `deploy.$returns`, `found.$returns[0]` |
| Addressing an app | `app` takes an Application's name or an [`#App` handle](#handles); `namespace?` defaults to the scenario's namespace; `component` names one of its components |
| Addressing an object | `object` takes `apiVersion`, `kind`, `metadata.name` and optionally `metadata.namespace` (the scenario's by default), so a full manifest works as its own address |
| Durations | Go duration strings: `"30s"`, `"2m"` |
| Identity | Every step runs as the runner unless it sets [`as`](#as) |
| Cleanup | What a step creates is deleted, newest first, when the scenario ends (or the file, from a hook), pass or fail; what it changes is restored. Nothing needs deleting by hand |
| No sleeping | There is no `#Sleep`. Anything worth waiting for is a check |

## Files and cases

### Scenario files

```
web.cue               the definition
web_test.cue          unit cases: render, status    vela def test ./
web_e2e_test.cue      scenarios: a cluster          vela def test --e2e --kwok ./
```

A file ending `_e2e_test.cue` holds scenarios, hooks and hidden helpers. `--e2e` loads only these; without it,
only the unit files.

### `test.#Scenario`

```cue
test.#Scenario & {
	steps: {[name=string]: <action> | <check> | test.#Group}
	controller?: {flags?: {...}, gates?: {...}}   // proposed, see Controller and upgrades
}
```

One spec, as a Ginkgo `It`. Steps run in the order the struct literal writes them; each step's field name is how
the report and failures name it. The scenario gets a fresh namespace and is labelled `scenario`.

```cue
"web scales with the scaler trait": test.#Scenario & {
	steps: {
		deploy:  _app.#Deploy
		healthy: _app.#Healthy
		scaled:  test.#Eventually & {actual: _app.components.web.#Resources & {kind: "Deployment"}, should: [{status: readyReplicas: 2}]}
	}
}
```

The runner refuses a `steps` struct unified from more than one literal (`_base & {extra: ...}`), naming it, since
CUE does not keep a dependable field order across unification. Reuse steps with hooks or groups instead.

### `test.#Group`

```cue
test.#Group & {[name=string]: <action> | <check> | test.#Group}
```

Steps reused in the middle of scenarios, as a Go helper function would be. Placed whole as one step; runs its
steps in its own order and reports them as `<step>.<name>`.

```cue
_release: test.#Group & {
	update:  _app.components.web.#Update & {properties: image: "nginx:1.27"}
	healthy: _app.#Healthy
}

"rolls forward": test.#Scenario & {steps: {deploy: _app.#Deploy, release: _release}}
```

### Hooks

| Attribute | Runs | Ginkgo |
| --- | --- | --- |
| `@before()` | Once, before the file's first scenario; cleaned up after its last | `BeforeAll` |
| `@after()` | Once, after the file's last scenario | `AfterAll` |
| `@beforeEach()` | Before each scenario, in that scenario's namespace | `BeforeEach` |
| `@afterEach()` | After each scenario | `AfterEach` |

A hook is a step, a group, or a struct of steps, and may hold checks as well as actions.

```cue
registry: test.#Registry & {name: "e2e"} @before()

_up: {
	deploy:  _app.#Deploy
	healthy: _app.#Healthy
} @beforeEach()
```

### Scheduling and requirements

| Attribute | Does | Ginkgo |
| --- | --- | --- |
| `@label(a, b)` | Labels for `--label-filter` | `Label` |
| `@pending(reason)` | Skipped, reported with the reason | `Pending` |
| `@serial()` | Never runs beside another scenario | `Serial` |
| `@flakeAttempts(n)` | Retried up to `n` times | `FlakeAttempts` |
| `@mustPassRepeatedly(n)` | Passes `n` runs in a row | `MustPassRepeatedly` |
| `@requires(containers)` | Needs running containers: an acceptance scenario, skipped on `--kwok` | |
| `@requires(clusters: 2)` | Needs that many clusters | |

A target that cannot meet a requirement skips the scenario by name and reason, never by timing out. The runner
refuses an attribute it does not know, so a typo fails the file instead of being ignored.

### `as`

```cue
as?: {user: string, groups?: [...string]} | {serviceAccount: string}   // "<namespace>/<name>"
```

A field on any step: every call the step makes (including an action read as a check's `actual`) impersonates
that identity. It is a field, not an attribute, because CUE never checks attributes.

```cue
refused: test.#Expect & {
	actual: test.#Apply & {object: _teamAApp}
	should: test.#MatchError & {message: =~"not permitted"}
	as: {user: "bob", groups: ["team-b"]}
}
```

## Checks

A check reads something (its `actual`) and matches it (its `should` or `shouldNot`), in Gomega's words. Every
check returns the last value it read as `$returns`.

### `test.#Eventually`

```cue
test.#Eventually & {
	actual:     <actual>
	should?:    <matcher>
	shouldNot?: <matcher>
	timeout?:   *"2m" | string
	polling?:   *"1s" | string
	reconcile?: *false | bool
}
```

Passes when a read of `actual` matches before `timeout`. `reconcile: true` stamps `app.oam.dev/requestreconcile`
on the Application being read, once the controller has left it unchanged for a quiet period, so a check after a
change the controller polls for (an operator's status, a resync) does not wait for the resync period.

```cue
scaled: test.#Eventually & {
	actual:  _app.components.web.#Resources & {kind: "Deployment"}
	should:  [{spec: replicas: 3}]
	timeout: "60s"
}
```

### `test.#Consistently`

```cue
test.#Consistently & {actual: <actual>, should? | shouldNot?: <matcher>, duration?: *"10s" | string, polling?: *"1s" | string, reconcile?: *false | bool}
```

Passes when every read of `actual` matches for `duration`. "Wait until it matches, then check it stays" is an
`#Eventually` followed by a `#Consistently`.

```cue
kept: test.#Consistently & {actual: _web, should: [{spec: replicas: 3}], duration: "30s", reconcile: true}
```

### `test.#Expect`

```cue
test.#Expect & {actual: <actual>, should? | shouldNot?: <matcher>}
```

Reads once. For what is already settled: an action's outcome, a value computed from earlier steps, or a state
an earlier `#Eventually` reached. Anything the controller still has to do is an `#Eventually`.

```cue
notRunning: test.#Expect & {actual: _app.#Object, shouldNot: status: status: "running"}
```

### `test.#Healthy`

```cue
test.#Healthy & {app: string | #App, timeout?: *"2m" | string, after?: <#WorkflowRestart $returns>}
```

Shorthand for the check nearly every scenario makes: `#Eventually` of the Application with
[`#BeHealthy`](#behealthy). A handle carries it as `app.#Healthy`.

```cue
healthy: test.#Healthy & {app: "shop"}
rerun:   _shop.#Healthy & {after: restart.$returns}
```

## What a check reads

An `actual` is read on every poll.

| Actual | Fields | Reads |
| --- | --- | --- |
| [`#Object`](#object) | `apiVersion`, `kind`, `metadata: {name, namespace?}` | The object, or nothing |
| [`#ObjectList`](#objectlist) | `apiVersion`, `kind`, `namespace?`, `labels?` | Matching objects, as a list |
| [`#Resources`](#resources) | `app`, `component?`, `kind?`, `apiVersion?` | What the app owns, as a list |
| [`#Resolution`](#resolution) | `app`, `component` | The definition a component rendered from |
| [`#DefinitionRevisions`](#definitionrevisions) | `name`, `type?` | A definition's revisions |
| [`#Pods`](#pods) | `app`, `component?` | A component's pods |
| [`#HTTP`](#http) | `app`, `component`, `path`, `port?`, `method?`, `body?` | A request to the component's Service |
| [`#Logs`](#logs) | `app`, `component?`, `container?` | Pod logs, as one string |
| [`#Exec`](#exec) | `app`, `component?`, `container?`, `command` | A command run in a pod |
| [`#Requests`](#requests) | `sink` | What a `#Sink` received |
| [`#Events`](#events) (proposed) | `object` | The object's events |
| [`#ControllerLogs`](#controllerlogs) (proposed) | `since?` | vela-core's log |
| An action | as the action | Runs it on each read, for `#Succeed` or `#MatchError` |
| A plain value | | Itself; only with `#Expect` |

### `#Object`

The object, as `kubectl get -o yaml` would show it, or nothing when it is not there (`shouldNot: test.#Exist`).
A manifest unifies straight in, so `test.#Object & _app` works.

```cue
release: test.#Eventually & {
	actual: test.#Object & {apiVersion: "helm.toolkit.fluxcd.io/v2beta1", kind: "HelmRelease", metadata: name: "podinfo"}
	should: test.#HaveCondition & {type: "Ready"}
}
```

### `#ObjectList`

Every object of a kind, optionally in one namespace and with matching labels, as a list.

```cue
defs: test.#Eventually & {
	actual: test.#ObjectList & {apiVersion: "core.oam.dev/v1beta1", kind: "ComponentDefinition", namespace: "vela-system",
		labels: "definition.oam.dev/module": "s3"}
	should: test.#HaveLen & {n: >=1}
}
```

### `#Resources`

What the Application (or one component) owns, read from its ResourceTracker as `vela status --tree` reads it,
so objects in other namespaces and clusters are found. After the Application is deleted it reports what of its
last list still exists: `should: []` for all gone. Found by ownership, so the scenario never depends on what a
definition names its objects.

```cue
gone: test.#Eventually & {actual: _app.#Resources & {kind: "Deployment"}, should: []}
```

### `#Resolution`

```cue
{module: string, apiVersion: string, name: string, version: string, revision: string}
```

The definition a component rendered from: its module and API line, its `spec.version`, and the
DefinitionRevision the app's current revision recorded. Read the way admission resolves names.

```cue
recorded: test.#Expect & {actual: _shop.components.web.#Resolution, should: version: "1.1.0"}
locked:   test.#Eventually & {actual: test.#Resolution & {app: "data", component: "data"}, should: {module: "aws-s3", apiVersion: "v1"}}
```

### `#DefinitionRevisions`

A definition's revisions in `vela-system`, as a list of `{name, version, revision}`. Match on `version` rather
than spelling a revision's name.

```cue
v110: test.#Eventually & {actual: test.#DefinitionRevisions & {name: "shop-web"}, should: [{version: "1.1.0"}] @contains()}
```

### `#Pods`

The component's pods, found through its workloads as `vela logs` finds them. Usually matched with
[`#BeReady`](#beready).

```cue
steady: test.#Consistently & {actual: _shop.components.web.#Pods, should: test.#BeReady & {restarts: 0}, duration: "20s"}
```

### `#HTTP`

```cue
{status: int, body: string, headers: {[string]: [...string]}}
```

A request to the component's Service through the API server's service proxy, so no port-forward or ingress is
needed. Needs containers.

```cue
serves: test.#Eventually & {actual: _shop.components.web.#HTTP & {path: "/healthz"}, should: status: 200}
```

### `#Logs`

The component's pod logs as one string. Needs containers.

```cue
started: test.#Eventually & {actual: _shop.components.web.#Logs, should: =~"listening on :8080"}
```

### `#Exec`

```cue
{stdout: string, stderr: string, exitCode: int}
```

Runs `command` in one of the component's pods, again on each read. Needs containers.

```cue
config: test.#Eventually & {actual: _shop.components.web.#Exec & {command: ["cat", "/etc/shop/mode"]}, should: stdout: "live\n"}
```

### `#Requests`

What a [`#Sink`](#outside-the-application) received, as a list of `{method, path, headers, body}`.

```cue
told: test.#Eventually & {actual: test.#Requests & {sink: "hooks"}, should: [{method: "POST", body: =~"\"shop\""}] @contains()}
```

### `#Events`

**Proposed.** The object's events, newest first, as a list of `{type, reason, message, count}`. Matched with
[`#HaveEvent`](#haveevent).

```cue
warned: test.#Eventually & {actual: test.#Events & {object: _app.#Object}, should: test.#HaveEvent & {type: "Warning", reason: "FailedApply"}}
```

### `#ControllerLogs`

**Proposed.** vela-core's log since the scenario started (or `since`, a step's `$returns`), as one string. Catches
what works but complains: a permission the controller is denied shows up only here.

```cue
quiet: test.#Expect & {actual: test.#ControllerLogs, shouldNot: =~"forbidden"}
```

### Actions as `actual`

An action given as `actual` runs only when the check reads it, on every read, as Gomega calls the function it is
given. Matched with `#Succeed` or `#MatchError`.

```cue
admitted: test.#Eventually & {actual: test.#Apply & {object: _app}, should: test.#Succeed}
```

### Plain values

A value computed from earlier steps' `$returns`, with `#Expect`.

```cue
let s = {for st in healthy.$returns.status.workflow.steps {(st.name): st}}
ordered: test.#Expect & {actual: s.database.lastExecuteTime <= s.backend.firstExecuteTime, should: true}
```

## Matchers

`should` and `shouldNot` take a CUE value or a named matcher.

### CUE values

The unit tier's matcher, unchanged:

| Writing | Matches |
| --- | --- |
| `{spec: replicas: 3}` | A subset: these fields have these values; others are ignored |
| `[{...}, {...}]` | A list of exactly that length, element by element |
| `[{...}, ...]` | At least those elements first |
| `f?: _\|_` | Field `f` is absent |
| `>=2`, `=~"^Ready"`, `"a" \| "b"` | CUE constraints |
| `@exact()` | Exactly this value, no extra fields |
| `@contains()` | The list contains these elements, in any order |
| `@not()` | Anything but this value |

### Named matchers

| Matcher | Fields | Matches | Gomega |
| --- | --- | --- | --- |
| `#Succeed` | | The action ran without error | `Succeed()` |
| `#MatchError` | `message` | The action failed with a matching message | `MatchError()` |
| `#Exist` | | The object is there | |
| `#BeEmpty` | | An empty list or string | `BeEmpty()` |
| `#HaveLen` | `n` | Length matches `n`, a number or a constraint | `HaveLen()` |
| `#HaveEach` | `match` | Every element matches | `HaveEach()` |
| `#And`, `#Or` | `all`, `any` | All, or any, of a list of matchers | `And()`, `Or()` |
| [`#BeHealthy`](#behealthy) | `after?` | A healthy Application, with current status | |
| [`#HaveStep`](#havestep) | `name`, `phase`, `message?` | A workflow step in that phase | |
| [`#HaveComponent`](#havecomponent) | `name`, `healthy?`, `message?`, `details?` | A component's health entry | |
| [`#HaveCondition`](#havecondition) | `type`, `status?`, `reason?`, `message?` | An entry in `status.conditions` | |
| [`#BeReady`](#beready) | `restarts?` | Pods all ready | |
| [`#HaveWarning`](#havewarning) | `message` | A write's admission warning | |
| [`#HaveEvent`](#haveevent) (proposed) | `type?`, `reason?`, `message?` | An event in the list | |

```cue
refused:  test.#Expect & {actual: test.#Apply & {object: _bad}, should: test.#MatchError & {message: =~"Form 3"}}
gone:     test.#Eventually & {actual: test.#Object & _def, shouldNot: test.#Exist}
some:     test.#Eventually & {actual: _list, should: test.#HaveLen & {n: >=1}}
both:     test.#Eventually & {actual: _app.#Object, should: test.#And & {all: [test.#BeHealthy, {status: services: [_, _, _]}]}}
```

### `#BeHealthy`

An Application:

- whose status describes its current spec (`status.observedGeneration` equals `metadata.generation`);
- whose `status.status` is `running`;
- whose workflow has finished, with every step and sub-step `succeeded`;
- whose services and traits are all healthy.

Right after a change, an Application still carries its old status, healthy included. The generation rule covers
every spec change. A workflow restart changes no spec, so `#WorkflowRestart` returns the run it replaced, and
`after: restart.$returns` passes only on a run that started later.

```cue
restart: _shop.#Restart
rerun:   _shop.#Healthy & {after: restart.$returns}
```

### `#HaveStep`

A named workflow step (or sub-step) in a phase: `succeeded`, `failed`, `running`, `suspending`, `skipped`.

```cue
waiting: test.#Eventually & {actual: _app.#Object, should: test.#HaveStep & {name: "approve", phase: "suspending"}}
```

### `#HaveComponent`

A component's entry in `status.services`, including the `status.details` its definition reports.

```cue
broken: test.#Eventually & {actual: _shop.#Object, should: test.#HaveComponent & {name: "web", healthy: false}}
```

### `#HaveCondition`

An entry in the object's `status.conditions`. `status` defaults to `"True"`.

```cue
ready:      test.#Eventually & {actual: test.#Object & _package, should: test.#HaveCondition & {type: "Ready"}}
deprecated: test.#Eventually & {actual: _addon.#Object, should: test.#HaveCondition & {type: "Deprecated", message: =~"api line v1"}}
```

### `#BeReady`

Pods that are all ready, with container restarts matching `restarts` (`0`, `<=1`).

```cue
ready: test.#Eventually & {actual: _shop.components.web.#Pods, should: test.#BeReady}
```

### `#HaveWarning`

A warning the API server returned on a write. Every write action's `$returns.warnings` holds them.

```cue
near: test.#Expect & {actual: create.$returns.warnings, should: test.#HaveWarning & {message: =~"quota"}}
```

### `#HaveEvent`

**Proposed.** An event among those [`#Events`](#events) read.

```cue
test.#HaveEvent & {type: "Warning", reason: "FailedApply", message: =~"invalid"}
```

## Actions

### Objects

| Action | Fields | Does | Same as |
| --- | --- | --- | --- |
| `#Apply` | `object` | Server-side applies the object | `kubectl apply`, `kube.#Apply` |
| `#Patch` | `object`, `patch`, `type?: *"merge" \| "json" \| "strategic"` | Patches the object | `kubectl patch` |
| `#Delete` | `object` | Deletes the object, mid-scenario | `kubectl delete` |
| `kube.#Read`, `kube.#List` | `$params` | As in workflows | |

```cue
deploy: test.#Apply & {object: _manifest}
scale:  test.#Patch & {object: found.$returns[0], patch: spec: replicas: 3}
```

### Changing an application

| Action | Fields | Does | Same as |
| --- | --- | --- | --- |
| `#UpdateComponent` | `app`, `component`, `properties` | Merges `properties` into the component, retrying on conflict | editing the app, `vela up` |
| `#AddTrait` | `app`, `component`, `trait: {type, properties?}` | Adds or replaces a trait by type | editing the app |
| `#RemoveTrait` | `app`, `component`, `type` | Removes a trait | editing the app |
| `#Label`, `#Annotate` | `object`, `labels` / `annotations` | Merge-patches metadata; `null` removes a key | `kubectl label` |
| `#Reconcile` | `object` | Stamps `app.oam.dev/requestreconcile` | |
| `#Publish` | `object`, `version` | Sets `app.oam.dev/publishVersion` | `vela up --publish-version` |
| `#AppDelete` | `app`, `orphan?` | Deletes the Application as the CLI does | `vela delete [--orphan]` |

```cue
release: _shop.components.web.#Update & {properties: image: "ghcr.io/acme/shop:1.5.0"}
sidecar: test.#AddTrait & {app: _shop, component: "web", trait: {type: "sidecar", properties: {name: "log", image: "busybox"}}}
publish: test.#Publish & {object: _app, version: "v2"}
orphan:  test.#AppDelete & {app: _shop, orphan: true}
```

### Workflow control

| Action | Fields | Does | Same as |
| --- | --- | --- | --- |
| `#WorkflowSuspend` | `app` | Suspends the running workflow | `vela workflow suspend` |
| `#WorkflowResume` | `app`, `step?` | Resumes the workflow, or one suspended step | `vela workflow resume` |
| `#WorkflowTerminate` | `app` | Terminates the workflow | `vela workflow terminate` |
| `#WorkflowRestart` | `app` | Restarts the workflow; `$returns` marks the run it replaced | `vela workflow restart` |
| `#WorkflowRollback` | `app`, `revision?` | Back to the last successful revision, or to `revision` | `vela workflow rollback` |

```cue
approve:  _app.#Resume
restart:  _shop.#Restart
rollback: _shop.#Rollback & {revision: "shop-v1"}
```

### Outside the application

| Action | Fields | Does |
| --- | --- | --- |
| `#Sink` | `name` | Starts an HTTP receiver in the namespace; `$returns.url` is its in-cluster URL. Read it with `#Requests`. Needs containers |
| `#SetStatus` | `object`, `status` | Merge-patches the status subresource, standing in for an operator that is not running |
| `#HelmInstall`, `#HelmUninstall` | `release`, `chart`, `version?`, `values?` / `release` | A Helm release made or removed behind vela's back, with the Helm SDK |
| `#Vela` | `args`, `stdin?` | Runs a `vela` command; `$returns` is `{stdout, stderr, exitCode}` |
| `#Seed`, `#InstallCRDs` | as in unit hooks | Objects and CRDs a scenario needs first |
| `#Load` | `file` \| `glob` | Reads YAML (multi-document too) when the step runs; `$returns.objects` |
| `#ApplyFiles` | `glob` | Applies every object in the matched files |

```cue
hooks:   test.#Sink & {name: "hooks"}
phase:   test.#SetStatus & {object: _widget, status: phase: "Ready"}
diff:    test.#Expect & {actual: test.#Vela & {args: ["live-diff", "shop"]}, should: stdout: =~"image"}
crd:     test.#InstallCRDs & {paths: ["testdata/widget-crd.yaml"]} @before()
```

YAML read when the file is evaluated uses CUE's own embedding: `_app: _ @embed(file="testdata/app.yaml")`, with
`@extern(embed)` at the top of the file.

### Installing what is under test

Each runs the code its CLI command runs. `path` is relative to the test file.

| Action | Fields | Same as |
| --- | --- | --- |
| `#DefApply` | `paths` | `vela def apply` |
| `#DefDel` | `name`, `type?` | `vela def del` |
| `#DefApplyModule` | `path` \| `module: "<repo>@<version>"`, `prefix?`, `types?` | `vela def apply-module` |
| `#AddonEnable` | `path` \| (`name`, `version?`, `registry?`), `parameter?`, `instance?`, `clusters?` | `vela addon enable`; `$returns.application` is its Application |
| `#AddonUpgrade` | `name`, `to: {path} \| {version, registry?}`, `parameter?` | `vela addon upgrade` |
| `#AddonDisable` | `name` | `vela addon disable` |
| `#AddonPush` | `path` \| `from: {registry, name, version}`, `registry`, `version?` | `vela addon push` |
| `#AddonRegistryAdd` | `name`, `url`, `type?` | `vela addon registry add` |
| `#ModulePublish` | `path`, `registry?`, `version?`, `force?` | `vela module publish` |
| `#ModuleDeploy` | `module`, `registry?`, `version?`, `clusters?`, `clusterSelector?`, `allowEmpty?` | `vela module deploy` |
| `#ModuleRegistryAdd` | `name`, `url` | `vela module registry add` |
| `#PackagePush` | `path`, `registry` | `vela cuex package push` |

```cue
definitions: test.#DefApply & {paths: ["shop-web.cue"]}
released:    test.#AddonEnable & {name: "aws-s3", version: "1.4.0", registry: "e2e"}
upgrade:     test.#AddonUpgrade & {name: "aws-s3", to: path: "."}
publish:     test.#ModulePublish & {path: ".", registry: "e2e"}
```

### `test.#Registry`

```cue
test.#Registry & {name: string, type?: *"oci" | "helm", for?: [...("addon" | "module" | "package")]}
```

Runs a registry in the scenario's namespace (`registry:2`, or ChartMuseum for `helm`) and registers it under
`name` with the addon, module and package configs (all, unless `for` narrows it). `$returns.url` is its
in-cluster URL. Plain HTTP, no credentials. `--e2e-registry <name>=<url>` swaps it for a real one.

```cue
registry: test.#Registry & {name: "e2e"} @before()
```

## Building applications

### `#App`, `#Component`, `#Trait`, `#Policy`

```cue
test.#App & {
	name:         string
	labels?:      {...}
	annotations?: {...}
	components:   {[name=string]: test.#Component}
	policies?:    {[name=string]: test.#Policy}
	workflow?:    {steps: [...]}             // as the Application writes it
}
test.#Component & {type: string, properties?: {...}, dependsOn?: [...string], traits?: {[label=string]: test.#Trait}}
test.#Trait & {type: string, properties?: {...}, enabled?: *true | bool}
test.#Policy & {type: string, properties?: {...}, enabled?: *true | bool}
```

Components, traits and policies are keyed, so a base extends by unifying: CUE cannot unify two lists of different
lengths. The builder turns keys back into the Application's lists. `enabled: false` leaves a trait or policy out,
which is how a variant removes one. `type` is always written by the author; `properties` are checked by
admission when the step runs, not at evaluation.

```cue
_shop: test.#App & {
	name: "shop"
	components: web: test.#Component & {
		type: "webservice"
		properties: image: *"ghcr.io/acme/shop:1.4.0" | string
		traits: replicas: test.#Trait & {type: "scaler", properties: replicas: *2 | int}
	}
}

_canary: _shop & {components: web: properties: image: "ghcr.io/acme/shop:1.5.0"}
```

A base is overridable where it marks a value `*default`; a concrete value cannot be changed by unifying, only by
copying with [`#Override`](#merge-and-override).

### Handles

An `#App` carries actions and actuals that already know its names. Each takes its own fields at the top level.

| Handle | Is |
| --- | --- |
| `app.#Deploy` | `#Apply` of the built Application |
| `app.#Delete` | `#AppDelete` of it; `orphan?` |
| `app.#Object` | `#Object` of it |
| `app.#Healthy` | `#Healthy` of it; `timeout?`, `after?` |
| `app.#Resources` | `#Resources` of the whole app; `kind?`, `apiVersion?` |
| `app.#Restart`, `#Suspend`, `#Resume`, `#Terminate`, `#Rollback` | The workflow actions; `step?`, `revision?` |
| `app.#Reconcile`, `app.#Publish` | `#Reconcile`, `#Publish & {version}` |
| `app.components.<name>.#Update` | `#UpdateComponent` |
| `app.components.<name>.#Resources`, `#Resolution`, `#Pods`, `#HTTP`, `#Logs`, `#Exec` | The actual, scoped to that component |
| `app.components.<name>.#Owned` | The Application the component renders (a `module` component's), with `.#Object`, `.#Healthy`, `.#Resources` |
| `test.#Addon & {name, instance?}` | An addon's Application, with `.#Object`, `.#Healthy`, `.#Resources` |

A misspelled component in a handle fails at evaluation as `undefined field`, before anything reaches the cluster.

```cue
steps: {
	deploy:   _shop.#Deploy
	healthy:  _shop.#Healthy
	serves:   test.#Eventually & {actual: _shop.components.web.#HTTP & {path: "/healthz"}, should: status: 200}
	release:  _shop.components.web.#Update & {properties: image: "ghcr.io/acme/shop:1.5.0"}
	rollback: _shop.#Rollback & {revision: "shop-v1"}
}
```

### `#Merge` and `#Override`

```cue
(test.#Merge & {in: _, with: _}).out
(test.#Override & {in: <Application>, components?: {...}, policies?: {...}, metadata?: {...}, add?: {components?, policies?}}).out
```

Copy a value while replacing parts of it, for bases that are all concrete values (a manifest from a file).
`#Merge` replaces `with`'s fields one level deep. `#Override` knows the Application's shape: components and
policies matched by name, traits by type, properties merged; `null` removes; `add` adds. A name the input does
not have is an error (`component wbe is not in the input`), never a silent addition.

```cue
_file: _ @embed(file="testdata/shop.yaml")
_once: (test.#Override & {in: _file, add: policies: once: {type: "apply-once", properties: enable: true}}).out
```

## Controller and upgrades

**Proposed**, and being trialled on KWOK. Restarting vela-core is the most expensive thing a scenario can do, so
the API batches restarts across scenarios rather than running one per scenario.

### `test.#UpgradeScenario`

```cue
test.#UpgradeScenario & {
	before: {[name=string]: <step>}    // on the version being upgraded from
	after:  {[name=string]: <step>}    // on the version being upgraded to
}
```

The runner runs every upgrade scenario's `before` in parallel, upgrades the controller once, then runs every
`after` in parallel. A scenario keeps its namespace across both halves. The upgrade is what a user's is: the old
controller stops, the chart is upgraded, its CRDs are applied server-side (`helm upgrade` never updates them),
and the new controller starts with the flags the new chart renders. Swapping `--upgrade-from` and
`--upgrade-to` runs the same scenarios as a downgrade test.

```cue
"an app deployed before the upgrade keeps its revision": test.#UpgradeScenario & {
	before: {
		deploy:  _shop.#Deploy
		healthy: _shop.#Healthy
	}
	after: {
		healthy: _shop.#Healthy
		unmoved: test.#Consistently & {actual: _shop.#Object, should: status: latestRevision: name: "shop-v1", duration: "30s", reconcile: true}
	}
}
```

```bash
vela def test --e2e --kwok --upgrade-from 1.11.1 ./upgrade     # to the working tree
vela def test --e2e --kwok --upgrade-from . --upgrade-to 1.11.1 ./upgrade
```

A trial on KWOK ran five upgrade scenarios from 1.11.1 to upstream master (a running app, a trait's change,
apply-once, a suspended workflow, a pinned definition revision): `before` halves 7s in parallel, one upgrade
46s, `after` halves 34s in parallel; all passed. Restarting per scenario would have spent about 4 minutes on
upgrades alone. It also showed that "the workload did not change" means its spec, not its generation: the upgrade
writes owner labels onto every workload once, which bumps the generation without a rollout.

### `controller`

```cue
controller?: {flags?: {[string]: string | null}, gates?: {[string]: bool}}
```

A field on `#Scenario`: the controller settings it needs, laid over the run's own. The runner groups scenarios
by settings and restarts once per distinct group, so the cost is the number of configurations, not of scenarios.
A target that cannot restart the controller skips them.

```cue
"a healthy app notices a change at the resync period": test.#Scenario & {
	controller: flags: "application-re-sync-period": "30s"
	steps: {...}
}
```

### `test.#ControllerRestart`

```cue
test.#ControllerRestart & {version?: string, flags?: {...}, gates?: {...}}
```

A restart as a step, for the test where the restart is the subject ("a further restart changes nothing"). Makes
its scenario `@serial()`. Cleanup restores the run's own controller. Prefer the two forms above.

## Running scenarios

| Flag | Does |
| --- | --- |
| `--e2e` | Runs `*_e2e_test.cue` scenarios instead of unit cases. Needs a target |
| `--kwok` | Target: a KWOK cluster made for the run, vela-core on the host |
| `--context`, `--kubeconfig` | Target: a real cluster. The current context alone is refused |
| `--e2e-allow-context=<regex>` | Only these contexts are accepted |
| `--dry-run` | Evaluates every scenario and prints its steps; no cluster |
| `--focus`, `--skip`, `--label-filter`, `--focus-file` | As Ginkgo's |
| `--procs n` | Scenarios in parallel |
| `--keep` | Skips cleanup and prints what was left |
| `--e2e-replace` | Lets an install replace a version already on the cluster, reinstalled afterwards |
| `--e2e-registry name=url` | Swaps a `#Registry` for a real one |
| `--default-eventually-timeout`, `--default-eventually-polling-interval`, `--default-consistently-duration`, `--default-consistently-polling-interval` | Check defaults: 2m, 1s, 10s, 1s |
| `--json` | Results and failure diagnostics as JSON |
| `--upgrade-from`, `--upgrade-to` (proposed) | Versions for upgrade scenarios: a release, or `.` for the working tree (the default `to`) |

From Go: `ginkgotest.DescribeScenarios(path, ginkgotest.WithKubeconfig(...))` runs scenario files as specs
beside a suite's Go specs.

A failed check reports what it last read, the matcher's differences, and for an Application its workflow steps,
service health and newest events:

```
FAIL  web_e2e_test.cue:12  web runs and scales with the scaler trait
  step healthy (test.#Healthy), timed out after 2m0s
  actual: Application shop-ab12c/shop, last read 1s ago
  should: test.#BeHealthy
    status.status: expected "running", got "runningWorkflow"
  workflow:
    deploy  failed  "Deployment.apps \"shop\" is invalid: ..."
```

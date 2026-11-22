# KEP-2.28 API reference: `vela/test` scenarios

Every name a scenario file can use, with its fields, what it does, and an example. The [KEP](README.md) explains
why the API is shaped this way; this page is the reference to write against. The two change together: a change
to the API changes both, in the same commit.

**Status.** Agreed, not yet shipped. Every entry here is in the KEP.

Signatures are written as CUE: `?` is optional, `*x` is the default, `|` separates choices.

**What this API tests.** Scenarios test what runs on KubeVela: definitions, addons, modules, packages and the
applications built from them. They are written in CUE, the language of the thing under test, and need no Go
toolchain. KubeVela itself (its controllers, webhooks, CLI, sharding, multi-cluster) is tested in Go, as it is
today, and its suites share this runner's simulated-cluster harness in Docker rather than this API; see
[Not in this API](#not-in-this-api).

**Tiers.** The same files run on both; a scenario's needs decide where, never the author.

| Tier | Runs on | Holds | When |
| --- | --- | --- | --- |
| **E2E** | A simulated cluster: a real API server, etcd, controller-manager and scheduler; nodes and pods simulated | Every scenario that does not need running containers | Every change, locally in about a minute |
| **Acceptance** | k3d | Scenarios marked `@requires(containers)`, plus a small smoke set | CI and before a release |

- [Conventions](#conventions)
- [Files and cases](#files-and-cases)
- [Checks](#checks)
- [What a check reads](#what-a-check-reads)
- [Matchers](#matchers)
- [Actions](#actions)
- [Building applications](#building-applications)
- [Controller settings and upgrades](#controller-settings-and-upgrades)
- [Running scenarios](#running-scenarios)
- [How a run is organised](#how-a-run-is-organised)
- [Not in this API](#not-in-this-api)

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
| Cluster | Every step takes `cluster?`, the local cluster by default. Reserved for multi-cluster: any other value is refused for now |
| Cleanup | What a step creates is deleted, newest first, when the scenario ends (or the file, from a hook), pass or fail; what it changes is restored. Deleting an Application waits for it to go, so the resources it manages go with it. A cleanup that fails fails the scenario. Nothing needs deleting by hand |
| No sleeping | There is no `#Sleep`. Anything worth waiting for is a check |

## Files and cases

### Scenario files

```
web.cue               the definition
web_test.cue          unit cases: render, status    vela def test ./
web_e2e_test.cue      scenarios: a cluster          vela def test --e2e ./
```

A file ending `_e2e_test.cue` holds scenarios, hooks and hidden helpers. `--e2e` loads only these; without it,
only the unit files.

### `test.#Scenario`

```cue
test.#Scenario & {
	steps: {[name=string]: <action> | <check> | test.#Group}
	controller?: {flags?: {...}, gates?: {...}}   // see Controller settings and upgrades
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
| `@requires(containers)` | Needs running containers: an Acceptance scenario, skipped on a simulated cluster | |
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
| [`#Events`](#events) | `object` | The object's events |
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
needed. Plain HTTP only. Needs containers.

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

The object's events, newest first, as a list of `{type, reason, message, count}`. Matched with
[`#HaveEvent`](#haveevent).

```cue
warned: test.#Eventually & {actual: test.#Events & {object: _app.#Object}, should: test.#HaveEvent & {type: "Warning", reason: "FailedApply"}}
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
| [`#HaveEvent`](#haveevent) | `type?`, `reason?`, `message?` | An event in the list | |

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

An event among those [`#Events`](#events) read.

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
| `#Seed`, `#InstallCRDs` | as in unit hooks | Objects and CRDs a scenario needs first |
| `#Load` | `file` \| `glob` | Reads YAML (multi-document too) when the step runs; `$returns.objects` |
| `#ApplyFiles` | `glob` | Applies every object in the matched files |

```cue
hooks:   test.#Sink & {name: "hooks"}
phase:   test.#SetStatus & {object: _widget, status: phase: "Ready"}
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
which is how a variant removes one. `type` is always written by the author; with `#Component`, `properties`
are checked by admission when the step runs, not at evaluation.

Each definition the run loads also gets a closed builder named for it, built in memory from its `parameter`:
`test.#Webservice & {properties: imge: "..."}` fails at evaluation as `field not allowed`, before anything
reaches the cluster. A defkit module's definitions get the same. `vela def lsp` builds them too, so an editor
completes and checks properties; nothing is generated on disk.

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

## Controller settings, upgrades, restarts and Helm

Trialled in Docker on a simulated cluster. A controller restart is the most expensive thing a run does, so no step
restarts one: a scenario declares the settings it needs, or that it is about an upgrade, a restart or the
chart itself, and the runner groups it with others that declare the same, doing each change once for all of
them (see [How a run is organised](#how-a-run-is-organised)).

| Kind | Changes the controller | How | Cost | For |
| --- | --- | --- | --- | --- |
| `#Scenario` with `controller` | Never; started with the settings | The runner starts vela-core | Shared | A definition needing a gate or a flag |
| `#UpgradeScenario` | Once, between `before` and `after` | Swapped directly, from release to release | 6 to 15s, shared | "Does what we built survive the upgrade?" |
| `#RestartScenario` | Once, same version | Restarted, `restartWith` laid over | 3 to 4s, shared | Surviving a restart, or a gate switched on under it |
| `#HelmScenario` | Once per stage | Real `helm install`, `upgrade`, `rollback`, hooks included | 30 to 90s a stage, a cluster each | The chart's own path: KubeVela's or an addon's |

```mermaid
flowchart LR
  subgraph shared["Shared by every scenario in the group"]
    direction LR
    B["every before<br/>(in parallel)"] --> X{"one change"}
    X -- upgrade --> U["controller swapped<br/>from -> to"]
    X -- restart --> R["controller restarted<br/>+ restartWith"]
    U --> A["every after<br/>(in parallel)"]
    R --> A
  end
  A --> C["cleanup, per scenario"]
```

### `test.#UpgradeScenario`

```cue
test.#UpgradeScenario & {
	versions?: {from?: string, to?: string}   // semver ranges the scenario applies to
	before: {[name=string]: <step>}           // on the version being upgraded from
	after:  {[name=string]: <step>}           // on the version being upgraded to
}
```

For the question a platform team asks before every upgrade: does what we built on KubeVela survive it? The
runner runs every upgrade scenario's `before` in parallel, upgrades the controller once, then runs every `after`
in parallel. A scenario keeps its namespace across both halves, and is cleaned up after `after`.

The versions belong to the project and the run, not to each scenario, so a file stays true across releases:

| Version | Taken from, first that is set |
| --- | --- |
| `from` | `--upgrade-from`; the project's pinned release (`vela.version`), the one it runs today |
| `to` | `--upgrade-to`; the CLI's own release, when it is newer than `from` |

With no `to` (a CLI no newer than the pin), upgrade scenarios are skipped, saying so. A team that pins 1.11.1
and installs the 1.12 CLI tests that upgrade on its next run with no flags; CI can set `--upgrade-from` to
test from several releases with the same files.

A scenario about particular releases, a migration that only 1.12 makes, says which with `versions`, as semver
ranges. The runner checks them (CUE compares strings, not versions) and skips the scenario, with the reason,
on a run outside them. A range includes pre-releases only when it names one: `>=1.12.0-0` covers
`1.12.0-alpha.1`, `>=1.12.0` does not.

```cue
"1.12 labels workloads made before it, without a rollout": test.#UpgradeScenario & {
	versions: {from: "<1.12.0-0", to: ">=1.12.0-0"}
	before: {...}
	after: {...}
}
```

The upgrade is the one a user runs, from published artefacts:

```mermaid
sequenceDiagram
  participant R as Runner
  participant K as Simulated cluster
  participant O as vela-core (from)
  participant N as vela-core (to)
  R->>K: apply the from chart (CRDs, RBAC, definitions), less controller and hooks
  R->>O: start, with the from chart's flags
  R->>K: every before, in parallel
  R->>O: stop
  R->>K: the to chart's CRDs server-side, its objects and definitions
  R->>N: start, with the to chart's flags
  R->>K: every after, in parallel
  R->>K: cleanup, per scenario
```

1. Fetch both releases: the `vela-core` chart from the KubeVela chart repository and the
   `oamdev/vela-core` image, each cached after the first run.
2. Install the `from` release: render its chart, apply its CRDs, RBAC and built-in definitions, start its
   controller with the flags its chart renders.
3. Run every `before`.
4. Stop the controller, apply the `to` release's CRDs server-side (`helm upgrade` never updates them), apply its
   rendered chart and built-in definitions, and start its controller with the flags the `to` chart renders.
5. Run every `after`.

Swapping the versions runs the same scenarios as a downgrade test; a downgrade leaves the newer CRDs in
place, as `helm rollback` does. The chart's own install and upgrade, hooks included, is
[`test.#HelmScenario`](#testhelmscenario).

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
vela def test --e2e ./upgrade                                                # pinned release -> the CLI's
vela def test --e2e --upgrade-from 1.10.4 ./upgrade                          # from an older release
vela def test --e2e --upgrade-from 1.12.0 --upgrade-to 1.11.1 ./upgrade      # as a downgrade
```

A downgrade runs the same files; a scenario whose `versions` only fit going up is skipped.

In the trial, 84 upgrade scenarios from 1.11.1 to 1.12.0-alpha.1 took 1m1s for the `before` halves, 14s for
the one upgrade, and 41s for the `after` halves. In a later run, of two scenarios with `versions` on a
1.11.1 to 1.12.0-alpha.1 upgrade, the one for 1.12 ran and passed and the one for 1.13 was skipped with its reason. "The workload did not change" means its spec, not its
generation: 1.12 writes owner labels onto every workload once, which bumps the generation without a rollout.

### `test.#RestartScenario`

```cue
test.#RestartScenario & {
	controller?:  {flags?: {...}, gates?: {...}}    // the settings `before` runs with, as on #Scenario
	restartWith?: {flags?: {...}, gates?: {...}}    // laid over them when the controller comes back
	before: {[name=string]: <step>}
	after:  {[name=string]: <step>}
}
```

The same two halves as an upgrade, with the same version on both sides. The controller loses everything it
held in memory (caches, queued work, its leader lease) and rebuilds from the cluster, as it does after a
crash, a node drain or a rollout. A platform team asks whether what it built survives that, and, with
`restartWith`, whether it survives a setting changing under it: a gate switched on for an estate that
already exists.

The runner runs every `before` in its group in parallel, stops the controller, starts it again with
`restartWith` laid over `controller`, then runs every `after`. Scenarios with the same `controller` and
`restartWith` share one cluster and one restart. On a cluster the runner did not install, the restart is
`kubectl rollout restart`, and `restartWith` a `helm upgrade` of the same chart with the changed values.

```mermaid
stateDiagram-v2
  direction LR
  [*] --> Running: start with controller
  Running --> Stopped: every before done
  Stopped --> Restarted: start with controller + restartWith
  note right of Stopped
    caches, queued work and the
    leader lease are gone
  end note
  Restarted --> [*]: every after, then cleanup
```

```cue
"an app survives the controller losing its memory": test.#RestartScenario & {
	before: {
		deploy:  _shop.#Deploy
		healthy: _shop.#Healthy
	}
	after: {
		healthy: _shop.#Healthy
		unmoved: test.#Consistently & {actual: _shop.#Object, should: status: latestRevision: name: "shop-v1", duration: "30s", reconcile: true}
	}
}

"existing apps when AuthenticateApplication is switched on": test.#RestartScenario & {
	restartWith: {
		flags: "authentication-with-user": "true"
		gates: AuthenticateApplication:    true
	}
	before: {
		deploy:  _shop.#Deploy
		healthy: _shop.#Healthy
	}
	after: {
		untouched: test.#Consistently & {actual: _shop.#Object, shouldNot: metadata: annotations: "app.oam.dev/username": string, duration: "20s"}
		touch:     test.#Patch & {object: _shop.#Object, patch: metadata: labels: touched: "yes"}
		recorded:  test.#Eventually & {actual: _shop.#Object, should: metadata: annotations: "app.oam.dev/username": string}
	}
}
```

In the trial, the five upgrade scenarios run across a restart instead took 7s for `before`, 3s for the
restart and 33s for `after`. The `AuthenticateApplication` scenario showed what a team would want to know
before flipping that gate: an app nobody touches keeps running as the controller, and the first update
records the updater, whom the controller then acts as, so a user without rights in the namespace leaves the
app failing, and undeletable, until granted them.

### `test.#HelmScenario`

```cue
test.#HelmScenario & {
	chart?:    string                       // a chart path or name; the project's own by default
	helm?:     {version: string}            // the Helm to run, fetched and cached; --helm-version overrides
	versions?: {from?: string, to?: string} // as on #UpgradeScenario, checked against the stages' releases
	stages: [...#Stage]                     // run in order, each one Helm change then its checks
}

#Stage: {
	install?:  {version: string, values?: {...}}   // first stage only
	upgrade?:  {version?: string, values?: {...}}  // either may be left out; values are laid over the release's
	rollback?: {revision?: int}                    // the previous revision by default
	then: {[name=string]: <step>}                  // checks and actions, once the change is rolled out
}
```

For the chart itself: the question an addon author or KubeVela's own release asks of its chart, not of what
runs on it. Each stage makes one Helm change and waits as `--wait` does, then runs its `then`. The stages read
as the commands a user types, so a scenario is the upgrade runbook with its checks written in.

| Stage | Runs | Notes |
| --- | --- | --- |
| `install` | `helm install` | Must come first; `version` is a release or `"branch"`, the working tree's chart and a build of it |
| `upgrade` | `helm upgrade --reuse-values` | No `version` keeps the release: a values-only upgrade is a restart with new settings, as users make one |
| `rollback` | `helm rollback` | The release Helm records, CRDs left as they are |

`"branch"` follows the same rule as an upgrade's `to`: on a CLI built from a release it is that release. A
`versions` range is checked against the first install and the last upgrade, and a run outside it skips the
scenario with its reason.

```cue
"configs survive 1.11 -> branch -> a gate -> rollback": test.#HelmScenario & {
	versions: {from: "<1.12.0-0"}
	helm: version: "3.6.3"  // CI's; the first rollback fails differently under Helm 4
	stages: [{
		install: version: "1.11.0"
		then: seed: _seed.#Steps
	}, {
		upgrade: version: "branch"
		then: {
			secrets: _legacy.#Unchanged
			app:     _consumer.#Healthy
		}
	}, {
		upgrade: values: featureGates: autoMigrateLegacyConfigs: true
		then: adopted: test.#Eventually & {actual: _late.#Object, should: status: phase: "Available"}
	}, {
		rollback: {}
		then: {
			legacy: _legacy.#Unchanged
			app:    _consumer.#Healthy
		}
	}]
}
```

```mermaid
flowchart LR
  I["install 1.11.0<br/>hooks run"] --> T1["then: seed"]
  T1 --> U1["upgrade to branch<br/>pre-upgrade hooks,<br/>new pod rolls out"]
  U1 --> T2["then: unchanged,<br/>healthy"]
  T2 --> U2["upgrade values<br/>gate on"]
  U2 --> T3["then: adopted"]
  T3 --> RB["rollback<br/>post-rollback hooks"]
  RB --> T4["then: unchanged,<br/>healthy"]
```

A Helm scenario changes the whole install, so each gets a cluster of its own in a Helm lane, and costs far
more than the other kinds: every stage waits for a real pod to roll out. It is for the chart's path, not for
everyday definition tests, which want `#UpgradeScenario` and `#RestartScenario`.

On a simulated cluster, every pod in the release's namespace runs for real on the [container node](README.md#the-container-node),
so Helm sees what it sees on any cluster: the controller's pod rolls out, hook Jobs run to completion, and
webhooks are served through their Service.

```mermaid
flowchart LR
  H["helm"] -->|install, upgrade, rollback| API["kube-apiserver<br/>(simulated cluster)"]
  API -->|"egress: HTTP CONNECT<br/>over a Unix socket"| SQ["proxy on the<br/>cluster network"]
  SQ --> SVC["webhook Service<br/>-> vela-core pod"]
  SQ --> KL["node kubelet API<br/>logs, exec"]
  subgraph node["container node (Docker network)"]
    SVC
    JOB["hook Jobs<br/>run to completion"]
    CG["cluster-gateway pod"]
  end
  API -->|schedules| JOB
```

In the trial, KubeVela's own config upgrade job ran as these four stages on a simulated cluster, its Go suite unchanged,
with Helm v3.6.3 as CI pins it: 10 of 10 passed in about 7.5 minutes. `helm install` took 34s and the
upgrade to the branch 80s, hooks included. It reproduced the chart's known rollback quirk exactly: the first
rollback fails on `no ComponentDefinition with the name "cron-task"`, and the second, once the webhook
configuration is deleted, brings back 1.11.0. With Helm v4 the first rollback fails differently, on
server-side apply conflicts with the built-in definitions Job's field manager, which a scenario pinning its
Helm version is how a team would catch.

### `controller`

```cue
controller?: {flags?: {[string]: string | null}, gates?: {[string]: bool}}
```

A field on `#Scenario`: the controller settings it needs, laid over the chart's. Feature gates are controller
arguments like any other, read once at startup, so they are grouped on the same way. For a definition that
needs a gated feature (`EnableDefinitionInheritance`, `EnableCelExpressions`), or behaviour that depends on a
setting (a resync period, a revision limit).

```cue
"a hand-deleted Deployment comes back within a resync": test.#Scenario & {
	controller: flags: "application-re-sync-period": "15s"
	steps: {...}
}

"a definition extends its parent": test.#Scenario & {
	controller: gates: EnableDefinitionInheritance: true
	steps: {...}
}
```

A setting equal to the chart's own value is no setting: `"300s"` for a 5m resync, or a gate written as its
chart default, puts the scenario with the defaults. On a target the runner does not manage (`--context`), a
scenario with settings is skipped unless the cluster already runs with them.

## Running scenarios

### Targets

| Flag | Target | Tier |
| --- | --- | --- |
| `--simulated` (the default with `--e2e`) | Simulated clusters and vela-core controllers in Docker, made for the run and removed after it; a container node runs the pods that must really run | E2E |
| `--k3d` | A k3d cluster, made or reused, with KubeVela installed by Helm | Acceptance |
| `--context`, `--kubeconfig` | A cluster you already have, with KubeVela installed; the current context alone is refused | Acceptance |

On `--simulated` and `--k3d` the runner owns the controller, so it can apply `controller` settings and run upgrades.
On `--context` it does not, and skips what needs either, by name and reason.

### Versions

| Situation | The controller the run uses |
| --- | --- |
| Nothing set | The release matching the CLI: CLI 1.12.0 runs `oamdev/vela-core:v1.12.0` |
| `--vela-version 1.11.1` | That release, for a team on 1.11 with a newer CLI |
| Pinned in the project (`vela.version` in the module or addon metadata) | That release, so CI and every developer test against the same one. Recommended |
| `--context` | Whatever is installed. The first line of the run names it, and warns when it differs from the CLI |
| A CLI built from source | Has no matching image: `--vela-core-image` names one |

Install actions (`#DefApply`, `#AddonEnable`, `#ModulePublish`) run the CLI's own code, as the commands do. A
newer CLI against an older controller is what a user with a newer laptop than cluster does; the report names
both versions.

### Commands

| Command | Runs |
| --- | --- |
| `vela def test --e2e <dir>` | Scenarios beside definitions, defkit modules and addons |
| `vela test <dir>` | A team's own application scenarios, a folder of `*_e2e_test.cue`; the same runner and flags |
| `vela cuex package test --e2e` | A package project's scenarios |

### Flags

| Flag | Does |
| --- | --- |
| `--e2e` | Runs `*_e2e_test.cue` scenarios instead of unit cases |
| `--e2e-allow-context=<regex>` | Only these contexts are accepted |
| `--dry-run` | Evaluates every scenario and prints its steps; no cluster |
| `--plan` | Prints how the run would be organised (groups, controllers, clusters, budget) and exits |
| `--focus`, `--skip`, `--label-filter`, `--focus-file` | As Ginkgo's |
| `--procs n` | Scenarios in parallel per controller |
| `--keep` | Skips cleanup, leaves clusters running, and prints what was left |
| `--e2e-replace` | Lets an install replace a version already on the cluster, reinstalled afterwards; on a cluster the runner did not make, refused without `--e2e-allow-context` |
| `--e2e-registry name=url` | Swaps a `#Registry` for a real one |
| `--default-eventually-timeout`, `--default-eventually-polling-interval`, `--default-consistently-duration`, `--default-consistently-polling-interval` | Check defaults: 2m, 1s, 10s, 1s |
| `--json` | Results and failure diagnostics as JSON |
| `--vela-version`, `--vela-core-image` | The controller release, or an image for a source build |
| `--upgrade-from`, `--upgrade-to` | Versions for upgrade scenarios; `from` defaults to the pinned release, `to` to the CLI's when newer |
| `--chart-repo`, `--image-registry` | Mirrors for the chart and images, for air-gapped setups |
| `--max-memory`, `--max-cpu` | Memory and cores for clusters and controllers; default 4Gi and 80% of the cores Docker has free, measured at start; a larger `--max-cpu` is capped at what is free, with a warning |
| `--cpu-ceiling` | Back-pressure: while every container together is above this share of Docker's cores, new scenarios wait; default 0.9 |
| `--shard i/N` | Runs the i-th of N parts of the plan, for CI matrix jobs; `--merge` joins their JSON reports |
| `--helm-version` | The Helm every `#HelmScenario` runs, over a scenario's `helm.version`; with neither, the one the CLI vendors |
| `--controllers-per-cluster`, `--cluster-inflight` | How much one cluster's API server takes: default 4 controllers and 120 scenarios in flight |
| `--reserved-controllers` | Controllers kept up for the whole run; default one per version in use, or only the busiest version's when the budget cannot hold them all |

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

## How a run is organised

Trialled in Docker. On `--simulated` the runner turns a suite into clusters and controllers by
itself; nobody writes a plan.

```mermaid
flowchart TB
  F["*_e2e_test.cue files"] --> L["load and evaluate<br/>(--dry-run stops here)"]
  L --> N["normalise settings<br/>against the chart's"]
  N --> G["group by version<br/>and settings"]
  G --> P["place: main controller,<br/>shard, own cluster,<br/>upgrade, restart, Helm lane"]
  P --> S["schedule within<br/>memory and CPU budget<br/>(--plan stops here)"]
  S --> R["run lanes in parallel"]
  R --> REP["report (--json)"]
```

### Grouping

1. **Collect** each scenario's version and `controller` settings.
2. **Normalise**: drop settings equal to the chart's, spell durations one way (`30s` and `0.5m` are one setting).
3. **Group** scenarios whose settings match, however many files they came from.
4. **Place** each group on the cheapest host that can run it.

### Placement

| A group needing | Runs on | Why |
| --- | --- | --- |
| Nothing | The version's main controller | |
| Settings only the Application controller reads: resync period, revision limit, `GzipApplicationRevision`, `EnableSuspendOnFailure` | A shard on a cluster that hosts shards | A shard runs only the Application controller, and costs one container |
| Settings the Application webhooks read: `AuthenticateApplication`, `authentication-with-user`, `EnableCueValidation` | A shard, with a webhook replica beside it | See [Admission per shard](#admission-per-shard); costs a second container |
| Anything the definition webhooks or another controller reads: `ValidateResourcesExist` | A cluster of its own | Definitions are cluster-wide, so their webhooks cannot be split by Application |
| Another version | That version's main controller, on its own cluster | |
| An upgrade | A cluster of its own | The upgrade replaces its controller mid-run |

A group too large for one controller (250 scenarios by default) spreads over several with the same settings, in
even parts. Every app on a sharded cluster is labelled for its controller
(`controller.core.oam.dev/scheduled-shard-id`), since the main controller then handles only those labelled
`master`.

Shards are cheap but share their cluster's API server, so a cluster takes at most four controllers
(`--controllers-per-cluster`) and 120 scenarios in flight across them (`--cluster-inflight`). A group that would
go past either starts a new cluster, and that cluster takes later groups' shards in turn, so a suite with many
small groups fills a few clusters rather than taking one each. Only a cluster whose own controller runs a
shardable group hosts shards.

### Admission per shard

A sharded vela-core serves its webhooks only from the master; worker shards run the Application controller and
nothing else. A shard whose admission settings differ from its cluster's main controller therefore gets a
**webhook replica**: a second vela-core started as master with the shard's settings. The main controller runs
with leader election and holds the lease, so the replica runs no controllers; webhooks need no lease, so it
serves them.

The API server does the routing. The runner writes each Application webhook once per replica, selected by the
shard label every Application on the cluster carries, and once for the main controller with the remaining
labels:

```yaml
- name: master.validating.core.oam.dev.v1beta1.applications
  objectSelector: {matchExpressions: [{key: controller.core.oam.dev/scheduled-shard-id, operator: NotIn, values: [s3]}]}
  clientConfig: {url: "https://vd-1-master:9443/validating-core-oam-dev-v1beta1-applications"}
- name: s3.validating.core.oam.dev.v1beta1.applications
  objectSelector: {matchLabels: {controller.core.oam.dev/scheduled-shard-id: s3}}
  clientConfig: {url: "https://vd-1-s3w:9443/validating-core-oam-dev-v1beta1-applications"}
```

Every other webhook goes to the main controller. Two settings keep a sharded cluster admitting as an unsharded
one does:

| Setting | Why |
| --- | --- |
| `failurePolicy: Fail` on every webhook | The chart installs them `Ignore` and its patch Job, which the runner skips, sets `Fail`. Without it a webhook that is down lets every request through, silently |
| `ValidateComponentWhenSharding=true` on every controller of a sharded cluster | Under sharding the Application webhook skips component validation unless it is on |

### Budget

Clusters and controllers share one budget of memory (`--max-memory`) and cores (`--max-cpu`, by default 80% of
what Docker has free when the run starts). A unit starts only when both fit. Memory alone is not enough: a run
that fitted in memory still starved every cluster of CPU, and timed out instead of failing. Free, not total:
the runner samples what other containers are using (another cluster, a build) and books only the rest, since
a developer's machine is rarely idle.

Bookings are estimates, so the runner also watches what is really used. While every container together is
above `--cpu-ceiling` of Docker's cores, new scenarios wait for a slot, though a cluster always keeps eight in
flight so none stalls. The report says how long each lane was held.

```mermaid
flowchart LR
  D["docker stats<br/>sampled twice"] --> F["free cores =<br/>total - others"]
  F --> B["budget = 80% of free<br/>(--max-cpu capped at free)"]
  B --> Q{"unit fits<br/>memory and cores?"}
  Q -- yes --> ST["start cluster<br/>or controller"]
  Q -- no --> W["queue"]
  ST --> RUN["scenarios"]
  M["all containers<br/>above 90%?"] -->|yes, and more than 8 in flight| H["hold new scenarios"]
  H --> RUN
```

| | Uses | Starts |
| --- | --- | --- |
| **Reserved** | Each version's main controller and cluster, and upgrade clusters (the longest running) | At once, never queued |
| **Dynamic** | Shards and clusters for settings groups | Largest group first, smaller ones filling whatever is free; a unit books its whole cost before it starts |

When the budget cannot hold every reserved controller (a CI runner), only the busiest version's main controller
is reserved and the rest queue like any other cluster. A shard books its share only once its cluster's main
controller has started, so waiting shards never hold what that controller needs. A run that still cannot place
a unit refuses to start, naming the groups, rather than waiting forever.

| Estimate | Default | Flag |
| --- | --- | --- |
| A busy simulated cluster | 600 MB, 2 cores (it averages about 0.9; see Measured) | `--cluster-mb`, `--cluster-cpu` |
| A busy controller | 120 MB, 0.3 cores | `--controller-mb`, `--controller-cpu` |

### What `--plan` shows

```
plan: 3013 scenarios from 3005 files -> 14 settings groups -> 22 controllers on 8 clusters
budget 6144 MB: 2160 MB reserved, 3984 MB dynamic (cluster 600 MB, controller 120 MB)
budget 9.6 cores (cluster 2.0, controller 0.3)

  cluster  controller  version  kind      scenarios  MB    settings (files)
  vd-1     master      1.12.0   main          233    720*  defaults (2088)
  vd-1     s1..s3      1.12.0   shard         233    120   defaults (2088)
  vd-2     master      1.12.0   cluster       233    720   defaults (2088)
  vd-3     s1          1.12.0   shard         172    120   --application-re-sync-period=30s (172)
  vd-4     master      1.11.1   main          112    720*  defaults (112)
  vd-5     master      1.11.1   upgrade        84    720*  upgrade 1.11.1 -> 1.12.0 (80)
  vd-6     s3          1.12.0   shard          55    240   EnableCueValidation=true (55)
  vd-7     master      1.12.0   cluster        43    720   ValidateResourcesExist=true (43)
  ...
  (* reserved; a 240 MB shard brings a webhook replica)
```

### Measured

From the trial: generated scenarios with the settings a real suite would have, on one 12-core laptop.

| Run | Result |
| --- | --- |
| 12 hand-written scenarios, 5 groups, at most 4 controllers | 12 passed in 1m0s |
| 3,034 scenarios, 22 controllers on 19 clusters, 6 GB and 9.6 cores | 3,033 passed in 8m4s; the busiest cluster ran 935 scenarios in 6m |
| The same suite on 8 clusters, with webhook replicas and webhooks failing closed | 3,035 passed in 10m5s |
| 630 scenarios on a public CI runner's budget: 3.2 cores, `--max-cpu` enforced | 645 checks passed in 10m53s; peak 2.8 cores, 1.4 GB |
| 5,040 scenarios, budget 8.7 of 12 cores (3.3 in use by another cluster), back-pressure on | 5,040 passed, 0 failed, in 19m17s; peak 8.1 cores |
| The CI-sized suite again, with the free-CPU budget and back-pressure | 657 passed in 9m5s |
| The upgrade lane alone, 149 scenarios | 149 passed in 2m48s |
| KubeVela's config upgrade suite: direct swaps (1.11.0, branch, a gate restart, back to 1.11.0) | 10 of 10 in 6m9s; each swap 12 to 20s |
| The same suite as a `#HelmScenario`: real Helm v3.6.3, every vela-system pod on the container node | 10 of 10 in about 7.5m; install 34s, upgrade 80s, rollback 20s |

| | Cost |
| --- | --- |
| A simulated cluster container | Ready in 3 to 4s; about 300 MB idle, 1.3 GB with four controllers and 120 scenarios in flight |
| Installing a release's chart | 1 to 2s |
| A vela-core controller | Ready in 1 to 5s, a shard in 1s; 90 to 190 MB; about 0.2 cores on average |
| Upgrading a cluster's controller | 6 to 15s, once for all its upgrade scenarios |
| Restarting a cluster's controller | 3 to 4s, once for all its restart scenarios |
| A Helm stage on the container node | `helm install` 30 to 35s, `helm upgrade` to a new image 80 to 100s, `helm rollback` about 20s |

What the trial taught the runner:

| Without | What happened |
| --- | --- |
| Cleanup after each case | Every app stayed live; 3,000 of them filled the cluster |
| A wider Service range | The simulator's default `/24` holds 254 Services; the runner starts clusters with a `/12` |
| Per-cluster limits | 15 controllers on one cluster pushed its API server to 2 GB and most cases timed out |
| A CPU budget | Eight clusters within the memory budget used all 12 cores and starved each other |
| `failurePolicy: Fail` | Every webhook failed open: a request routed to a controller serving nothing was admitted unchecked |
| A replica per shard's admission settings | Worker shards serve no webhooks; an authenticated app on a shard was admitted with no user recorded |
| A wider pod limit on the simulated node | The node's default 110 pods left an upgrade lane's held apps Pending: 43 failures in 5,000 |
| Concurrent cleanup | An upgrade lane cleaned up one scenario at a time, about 4s each, and took 18 minutes |
| A budget from free cores, and back-pressure | Another session's cluster used 2 to 3.6 cores; booking against total cores gave 8 etcd timeouts |

What the defaults rest on: 1,500 generated scenarios on 6 GB and 9.6 cores, one setting changed per run.

| Run | Wall time | Failures | Shows |
| --- | --- | --- | --- |
| Defaults: 4 controllers a cluster, clusters booked at 2 cores | 5m32s, and 5m31s again | 0 | Repeat runs agree to within seconds |
| 2 controllers a cluster | 5m25s | 0 | The controller count barely matters: a cluster ran about 2.5 scenarios a second either way |
| Clusters booked at 1 core, their measured mean | 8m35s | 80 | The mean hides bursts (startup, cleanup) that coincide; book the peak |
| 240 scenarios in flight a cluster | 7m2s | 46 | A cluster does not go faster with more in flight; its API server saturates |
| Scenarios spread evenly over clusters | 5m59s | 0 | With reserved clusters holding half the budget, one busy cluster with the rest backfilling around it is already the shortest order |

A check that something does not happen is the weakest kind: under load, any reconcile can do what the test said
would not. Prove a setting by what it makes happen, within a window. The trial's own
check of this kind (a deleted Deployment stays gone for 45s under the default resync) failed in five of seven
runs, and was dropped.

## Not in this API

KubeVela's own tests stay in Go, and these belong to them rather than to scenarios:

| Once in this API | Where it is instead |
| --- | --- |
| `#ControllerRestart` | [`test.#RestartScenario`](#testrestartscenario): surviving a restart is a scenario kind, done once for every scenario that shares it, like an upgrade. A restart in the middle of a spec, for vela-core's own caches, stays in the Go harness |
| `#ControllerLogs` | The Go harness: the controller's log is KubeVela's to assert on |
| `#Vela` | The Go suites, which test the CLI directly |
| `#HelmInstall`, `#HelmUninstall` | Installing, upgrading and rolling back a chart under test is [`test.#HelmScenario`](#testhelmscenario). Adopting a vanilla Helm release behind vela's back stays in the Go suites, with the Helm SDK |

The Go suites use the same runner underneath: the simulated clusters in Docker, grouping by settings, the budget.
A Go spec declares its settings as a label (`Label("controller:EnableModuleComponent=false")`) instead of
switching the controller mid-suite.


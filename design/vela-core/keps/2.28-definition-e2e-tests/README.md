> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.28: End-to-End Definition Tests

**Status:** Drafting (Not ready for consumption)
**Parent:** [vNext Roadmap](../README.md)
**Extends:** [KEP-2.11](../2.11-definition-testing/README.md) (definition testing)
**Related:** [KEP-2.13](../2.13-addons/README.md) (addons), [KEP-2.20](../2.20-module-versioning/README.md) (modules and API lines), [KEP-2.22](../2.22-multi-instance-addons/README.md) (addon instances), [KEP-2.25](../2.25-cuex-packages/README.md) (CueX packages), [KEP-2.26](../2.26-definition-permissions/README.md) (definition permissions), [KEP-2.27](../2.27-cue-schema-compatibility/README.md) (schema compatibility)

`vela def test` proves what a definition renders, how it reports health, and what a workflow step does, all without KubeVela running. This KEP adds the tier above it: **scenarios**, written in the same CUE and kept in the same directory, that install what is under test on a real KubeVela (CUE definitions, a defkit module, an addon with its modules and API lines, a CueX package) and check what the controllers make of it. Apply an Application, wait until it is running, annotate it, ask for a reconcile, wait again, upgrade the addon to the version in the working tree, check the old API line is deprecated but still serving, delete it all, and check what it leaves behind.

## Problem

A definition author has two places to test today, and the gap between them is where most real failures live.

| Tier | Tool | Proves | Cannot prove |
| --- | --- | --- | --- |
| Unit | `vela def test` (`*_test.cue`) | Render output, health and status from a given observed state, a step's calls and phase, addon render, sources | That the controller applies it, that health ever turns true, that traits, policies and workflow agree on a real cluster, that an addon enables |
| End to end | Go suites (`test/e2e-*`, Ginkgo) | Everything | Nothing, but only Go authors with this repo checked out can write them |

The Go suites follow one shape, almost without exception. Across `test/` there are 588 `Eventually(func` and 19 `Consistently(func`. The most common labels and annotations they set or read are `app.oam.dev/name|component`, `publishVersion`, `restart-workflow`, `autoUpdate`, the addon labels and `requestreconcile`. Stripped of Go, a spec is:

```
apply something  ->  change it (label, annotation, patch)  ->  poll until part of some object matches
                 ->  sometimes, check it stays that way      ->  clean up
```

That is a small vocabulary, and nothing in it needs Go. An addon author shipping definitions, or a platform team keeping its own definitions in a repo, should be able to write it beside the definitions, in the language they already write the definitions and their unit tests in, and run it with the CLI they already have.

The Go suites also carry hard-won knowledge that every new spec has to rediscover: poll rather than read once (the flake class behind [#7393](https://github.com/kubevela/kubevela/issues/7393)), request a reconcile only when the controller has gone quiet (`test/e2e-framework` `reconcileRequester`), give every spec a fresh namespace, wait until the controller has stamped a definition before using it (`ApplyDefinition`). A declarative tier puts that knowledge in the runner, once.

Outside this repo the gap is wider. `vela-go-definitions`, the defkit module of KubeVela's own definitions, carries 940 lines of Go helpers (`test/e2e/helpers_test.go`) to apply YAML Applications and poll for YAML expectations, and every other defkit module would write its own. And the versioned artefacts KubeVela is gaining have behaviour that only a cluster shows:

| Artefact | Behaviour no unit test can see |
| --- | --- |
| Modules and API lines (KEP-2.20) | A `type` resolving to the right `(module, apiVersion, name)` and staying locked; a line removed in an upgrade going deprecated while its Applications keep running; admission refusing a new Application on a deprecated line, an ambiguous `v1/bucket`, or a breaking change within a line |
| CueX packages (KEP-2.25) | A `Package` resolving its range and going `Ready`; a definition importing it rendering in the controller; a package that is not `Ready` failing the renders that import it, with its condition as the error |
| defkit modules | What `vela def apply-module` generates and applies, including placement and name prefixes, being what Applications then use |
| Addons (KEP-2.13, KEP-2.22) | Enable, upgrade from the released version to the working tree, multiple instances side by side, disable and what it leaves |

### What users test

A platform team proves its definitions by doing what its users will do with them, so the vocabulary has to cover what users check, not only what the controller's own suites check. Going through the end-user docs (workflow operations, version control, policies, multi-environment delivery, debugging), the samples, and `vela-go-definitions`' fixtures, the same journeys keep coming up.

| # | Journey | What "passing" looks like |
| --- | --- | --- |
| 1 | It comes up | Workflow finished, every step succeeded, every component healthy with the right message |
| 2 | It works | The endpoint answers, pods are ready and not restarting, the logs show the startup line |
| 3 | It renders what I meant | Component X's Deployment, Service and Ingress carry these fields |
| 4 | A change rolls out | New image or replicas, a trait added or removed: a new revision, the old resource gone, the new one ready |
| 5 | Versions | `publishVersion`, `vela up --revision`, `vela workflow rollback` to the last good revision |
| 6 | Workflow control | A `suspend` step waits until resumed, `terminate` stops, `restart` reruns; timeouts fail; `if` skips; outputs reach inputs |
| 7 | Notifications and external calls | A `webhook` or `notification` step actually delivered its payload |
| 8 | Bad input | An invalid parameter is refused; a broken image leaves the component unhealthy with a useful message |
| 9 | Policies | `apply-once` keeps a hand edit, `garbage-collect` keeps what it is told to, shared and taken-over resources, overrides per environment |
| 10 | Self-healing | A managed resource deleted or edited by hand comes back |
| 11 | Dependencies | `dependsOn` order holds; an output from one component reaches the next |
| 12 | Config and secrets | The app consumes a Secret or Config; changing it rolls out |
| 13 | Multi-environment, multi-cluster | Each target gets its overrides |
| 14 | Delete | Everything the app owned is gone, or kept where policy says |
| 15 | Addons | Enable with parameters, a sample app works, disabling is refused while apps still use it |

Two things follow. Users address what they test by **application and component**, never by the names a definition happens to give what it renders. And the question they most want answered is "does it work", which no object match can say. `vela-go-definitions`' e2e suite shows the first: every fixture runs the same check (all workflow steps succeeded, each component's workload exists with its image), then a list of expectations by kind and name.

## Goals

- **Scenarios in CUE, beside the definitions**, run by `vela def test`, sharing its matcher, hooks, labels, `@pending` and reporting.
- **The common e2e vocabulary as declarations**: apply, patch, label, annotate, delete, request a reconcile, restart a workflow, wait for a match, wait for absence, hold a match for a while, expect a refusal.
- **Steps in the user's terms**: wait for an application to be healthy, edit a component, add a trait, resume a workflow, roll back, find what a component made, all by application and component name.
- **Write an app once, vary it per scenario**: builders, reusable step groups, and the team's existing YAML, loaded and copied with changes.
- **"It works", not only "it's there"**: pods ready, an endpoint answering, a log line, a command inside the container, a webhook received.
- **Everything KubeVela installs can be under test**: CUE definitions, defkit modules, addons with their modules, API lines and instances, and CueX packages, each installed from the working tree or a released version, with **upgrade from released to working tree** as a first-class step.
- **Polling by construction.** No step reads once and judges; every assertion against the cluster has a timeout.
- **Failure output that explains itself**: the last object seen, the paths that did not match, and for an Application its workflow steps, service health and recent events.
- **Safe to point at a cluster**: an explicit target, a namespace per scenario, cleanup by default.
- **Usable from Go**, through `ginkgotest`, so KubeVela's own suites can adopt it spec by spec.

## Non-goals

- **Replacing the unit tier.** Rendering and status logic is cheaper and more precise to test offline; a scenario that only checks a render belongs in a `*_test.cue` case.
- **Installing KubeVela.** The target cluster runs vela-core (and any addon dependencies) before the run; `_scripts/e2e-setup.sh` and `make e2e-setup-core` already do this.
- **Load, soak or chaos testing.**
- **A general Kubernetes test framework.** Chainsaw exists for that (see [Alternatives](#alternatives)). Scenarios know about Applications, definitions, modules, addons and packages, and that is what earns them a place in `vela`.
- **Replacing the Go suites wholesale.** Specs that drive the controller in ways a declaration cannot (fault injection, controller restarts, metrics) stay in Go.

## Proposal

### Where scenarios live

Scenario files end in `_e2e_test.cue`. The `_test.cue` ending keeps them out of the definition package, exactly as unit test files are kept out today; the `_e2e` part keeps them out of a plain `vela def test` run, which stays offline and fast.

```
definitions/
  web.cue
  web_test.cue         # unit: render, status          vela def test ./definitions
  web_e2e_test.cue     # e2e: scenarios on a cluster   vela def test --e2e --context k3d-dev ./definitions
addons/aws-s3/
  modules/aws-s3/v1/...    # KEP-2.20 API lines
  modules/aws-s3/v2/...
  aws-s3_test.cue          # unit: #AddonRender
  aws-s3_e2e_test.cue      # e2e: enable, resolve, upgrade, deprecate, disable
my-defkit-module/          # go.mod, module.yaml
  components/web.go
  components/web_e2e_test.cue
naming/                    # a CueX package project (KEP-2.25): cuex.yaml
  naming_test.cue          # unit: #PackageCall
  naming_e2e_test.cue      # e2e: install, Ready, a definition importing it renders
```

The two tiers never mix in one run. `--e2e` loads only `*_e2e_test.cue`; without it, only the rest. Mixing them would make the cheap run depend on a cluster.

### A scenario

`test.#Scenario` is a new case kind in `vela/test`. Its `steps` are provider calls, the same calls hooks already run (`kube.#Apply`, `test.#Seed`), in the order written, each able to read an earlier one's `$returns`.

```cue
import (
	"vela/kube"
	"vela/test"
)

_app: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
	metadata: name: "shop"
}

"web runs and scales with the scaler trait": test.#Scenario & {
	steps: {
		definitions: test.#ApplyDefinitions & {$params: paths: ["web.cue", "scaler.cue"]}

		deploy: kube.#Apply & {$params: value: _app & {spec: components: [{
			name: "shop", type: "web"
			properties: image: "nginx:1.25"
			traits: [{type: "scaler", properties: replicas: 2}]
		}]}}

		healthy: test.#WaitHealthy & {$params: app: "shop"}

		scaled: test.#WaitResources & {$params: {
			app: "shop", component: "shop", kind: "Deployment"
			each: status: readyReplicas: 2
		}}

		serves: test.#HTTP & {$params: {app: "shop", component: "shop", path: "/", expect: status: 200}}
	}
}
```

The scenario never names the Deployment: `#WaitResources` finds what component `shop` owns, so the test holds whatever the definition calls it.

Steps are named fields, not a list, for the same reasons hooks are: a step's name appears in the report and the failure, and the ordered-struct convention is already how hooks run in sequence.

#### Order, and reusing steps

Steps run in the order CUE gives their fields, and that order is only dependable within one struct literal. Once more steps are unified into a struct that already has some, CUE does not agree with itself: extending a base scenario `{deploy, healthy}` with `serves` lists `serves, deploy, healthy` through a comprehension or `cue export`, and `deploy, healthy, serves` through the Go API, and adding `extra` to a group gives `deploy, extra, healthy`. So a scenario's order always comes from its own literal, and steps are reused as **groups**, placed whole:

```cue
_up: test.#Group & {
	deploy:  kube.#Apply & {$params: value: _app}
	healthy: test.#WaitHealthy & {$params: app: "shop"}
}

"serves": test.#Scenario & {steps: {
	up:     _up
	serves: test.#HTTP & {$params: {app: "shop", component: "shop", path: "/", expect: status: 200}}
}}

"rolls back": test.#Scenario & {steps: {
	up:       _up
	release:  test.#UpdateComponent & {$params: {app: "shop", component: "shop", properties: image: "nginx:1.27"}}
	rollback: test.#Rollback & {$params: app: "shop"}
}}
```

A group runs its steps in its own order, and reports them as `up.deploy`, `up.healthy`. A group is marked with `test.#Group` rather than recognised by shape, since an empty provider call and an empty group look the same. The runner refuses a scenario or group whose steps were unified from more than one literal (`_up & {extra: ...}`), naming the struct, rather than running them in an order nobody wrote. It tells the two apart by counting the conjuncts that declare fields (`Value.Expr`); a spike flagged exactly the extended and grown cases and none of the single-literal ones, including a group referenced by name.

The case's other fields follow the unit cases: `@label(...)`, `@pending(reason)`, and hidden fields shared across scenarios in a file. Each scenario is automatically labelled `scenario`.

### Steps

Everything in `vela/kube` works as a step, unmocked: `#Apply`, `#Patch`, `#Read`, `#List`, `#Delete`. `vela/test` adds the functions the e2e suites keep writing by hand, and the ones users reach for through `vela` every day. The steps that install what is under test are in [What a scenario installs](#what-a-scenario-installs).

Steps address things two ways:

- **By application**: `app` is an Application's name in the scenario's namespace (`namespace?` overrides it), and `component` one of its components. These are the steps users think in.
- **By object**: `object` names any object the way `expect.resources` already names one: `apiVersion`, `kind`, `metadata.name`, and `metadata.namespace` defaulting to the scenario's namespace.

#### Changing an application

| Step | `$params` | Does | Same as |
| --- | --- | --- | --- |
| `#UpdateComponent` | `app`, `component`, `properties` | Merges `properties` into that component, retrying on conflict | editing the app and `vela up`; a merge patch cannot reach one entry of `spec.components` |
| `#AddTrait`, `#RemoveTrait` | `app`, `component`, `trait: {type, properties?}` / `type` | Adds or replaces a trait by type, or removes it | editing the app |
| `#Label`, `#Annotate` | `object`, `labels`/`annotations` | Merge-patches metadata only; `null` removes a key | get, mutate, update, retry on conflict |
| `#Reconcile` | `object` | Stamps `app.oam.dev/requestreconcile` | `RequestReconcileNow` |
| `#Publish` | `object`, `version` | Sets `app.oam.dev/publishVersion` | `vela up --publish-version` |
| `#Rollback` | `app`, `revision?` | Without `revision`, back to the last successful revision; with one, to that revision | `vela workflow rollback`; `vela up --revision` |

#### Workflow control

| Step | `$params` | Does | Same as |
| --- | --- | --- | --- |
| `#Suspend` | `app` | Suspends the running workflow | `vela workflow suspend` |
| `#Resume` | `app`, `step?` | Resumes the workflow, or one suspended step | `vela workflow resume` |
| `#Terminate` | `app` | Terminates the workflow | `vela workflow terminate` |
| `#RestartWorkflow` | `object` | Sets `app.oam.dev/restart-workflow` | `vela workflow restart` |

#### Waiting on an application

| Step | `$params` | Polls until | Replaces |
| --- | --- | --- | --- |
| `#WaitHealthy` | `app` | `status.status` is `running`, the workflow has finished with every step and sub-step `succeeded`, and every service and trait is healthy | `vela-go-definitions`' autoValidate; the first wait of nearly every spec |
| `#WaitStep` | `app`, `step`, `phase`, `message?` | The named workflow step (or sub-step) is in `phase` | reading `status.workflow.steps` by hand |
| `#WaitComponent` | `app`, `component`, `healthy?`, `message?`, `details?` | The component's service entry matches: its health, its message, the `status.details` its definition reports | reading `status.services` by hand |
| `#WaitResolved` | `object`, `component`, `resolves` | The Application's revision locks `component` to `resolves: {module, apiVersion, name}` | reading the revision by hand |

#### Waiting on what an application made

| Step | `$params` | Polls until | Replaces |
| --- | --- | --- | --- |
| `#WaitResources` | `app`, `component?`, `kind`, `apiVersion?`, `count?`, `each?`, `any?` | The resources of that kind the app (or component) owns number `count` (a CUE constraint, so `>=1` works), every one matches `each`, and at least one matches `any`; returns them as `items` | `.expect.yaml` entries; `List` then filter by label |
| `#WaitNoResources` | `app`, `component?`, `kind?` | Nothing the app owned when the step started still exists, and nothing carries its `app.oam.dev/name` label | `Eventually(... IsNotFound ...)` per resource |

What an application owns comes from its ResourceTracker, as `vela status --tree` reads it, so a resource in another namespace or cluster is found too. The runner keeps the last contents it read, so after the Application is deleted both steps still know what it owned. A later step changes one by reference: `kube.#Patch & {$params: value: found.$returns.items[0], ...}`, which is how a scenario tampers with a managed resource to test self-healing or `apply-once`.

#### Waiting on any object

| Step | `$params` | Polls until | Replaces |
| --- | --- | --- | --- |
| `#WaitFor` | `object` | The named object exists and `object` subsumes it; returns it | `Eventually(...).Should(...)` |
| `#WaitGone` | `object` | The named object is not found | `Eventually(... IsNotFound ...)` |
| `#Holds` | `object`, `for` | Fails if the object stops matching at any poll during `for` | `Consistently(...)` |

#### Does it work

These reach the component's pods and Services through the API server, so a scenario needs no port-forward, ingress or exposed port.

| Step | `$params` | Polls until | Same as |
| --- | --- | --- | --- |
| `#PodsReady` | `app`, `component?`, `restarts?` | Every pod of the component's workloads is ready, and container restarts match `restarts` (say `0`, or `<=1`) | `kubectl get pods` |
| `#HTTP` | `app`, `component`, `port?`, `path`, `method?`, `body?`, `expect: {status?, body?, headers?}` | A request to the component's Service, through the API server's service proxy, gets a matching response | `vela port-forward` then `curl` |
| `#Logs` | `app`, `component?`, `container?`, `contains` | The component's pod logs match `contains` (a string or `=~` pattern) | `vela logs` |
| `#Exec` | `app`, `component?`, `container?`, `command`, `expect: {stdout?, exitCode?}` | The command run in one of the component's pods gives matching output | `vela exec` |

#### Outside the application

A `webhook` or `notification` step, or a definition that calls out with `http`, needs something to receive the call before a test can prove it was made.

| Step | `$params` | Does |
| --- | --- | --- |
| `#Sink` | `name` | Starts an HTTP receiver in the scenario's namespace and returns its in-cluster `url`, to pass to the Application under test |
| `#Received` | `sink`, `request: {method?, path?, headers?, body?}`, `count?` | Polls until the sink has recorded `count` (default `>=1`) requests matching `request` |

#### Admission and setup

| Step | `$params` | Does | Replaces |
| --- | --- | --- | --- |
| `#Refused` | `call`, `error` | Runs `call` (usually a `kube.#Apply` or `#UpdateComponent`) and passes only if admission refuses it with an error matching `error` | `Expect(err).To(MatchError(...))` |
| `#Seed`, `#InstallCRDs` | as today | As today; usable as steps too | |

#### Every wait

Every step that polls takes the same three options, so none needs its own variant.

| Option | Means |
| --- | --- |
| `timeout?` | How long to wait for the match (default 2m) |
| `reconcile?` | Request reconciles while waiting (see below) |
| `hold?` | Once matched, keep matching for this long; `#WaitResources & {..., hold: "30s"}` is how a scenario says "garbage-collect kept these" |

`#Holds` is the object form of a wait that must already match and keeps on matching.

### Building applications

Writing an Application out in every scenario is noise, and varying one field of it per scenario is the common case. `vela/test` ships generic builders for any definition, with `type` always written by the author:

| Builder | Fields | Notes |
| --- | --- | --- |
| `#App` | `name`, `components`, `policies`, `workflow?` | Components and policies keyed by name; `workflow` as the Application writes it |
| `#Component` | `type`, `properties`, `dependsOn?`, `traits` | Traits keyed by a label of the author's choosing |
| `#Trait`, `#Policy` | `type`, `properties`, `enabled` | `enabled: false` leaves it out |

Keys rather than lists are what make a base extendable: CUE cannot unify two lists of different lengths, so "the same app plus a trait" is impossible with lists. The builder turns the keyed form back into the lists the Application needs. Workflow steps stay a list, because their order matters and keyed fields would reorder (see [Order](#order-and-reusing-steps)).

An `#App` is also a **handle**: it carries ready-made steps that already know the app and component names, and take their own parameters at the top level.

| Handle | Is |
| --- | --- |
| `app.#Deploy` | `kube.#Apply` of the built Application |
| `app.#Healthy` | `#WaitHealthy` |
| `app.components.<name>.#HTTP`, `#Logs`, `#Exec`, `#PodsReady` | The probe, scoped to that component |
| `app.components.<name>.#Update`, `#WaitComponent` | `#UpdateComponent`, `#WaitComponent` for that component |

```cue
_shop: test.#App & {
	name: "shop"
	components: web: test.#Component & {
		type: "webservice"
		properties: image: *"ghcr.io/acme/shop:1.4.0" | string
		traits: replicas: test.#Trait & {type: "scaler", properties: replicas: *2 | int}
	}
}

"1.5 rolls out": test.#Scenario & {
	_app: _shop & {components: web: properties: image: "ghcr.io/acme/shop:1.5.0"}
	steps: {
		deploy:  _app.#Deploy
		healthy: _app.#Healthy
		serves:  _app.components.web.#HTTP & {path: "/healthz", expect: status: 200}
	}
}
```

A misspelled component in a handle (`components.wbe.#HTTP`) fails at evaluation as `undefined field: wbe`, before anything reaches the cluster. Generic builders do not check `properties` against the definition; admission does, when the step runs (see open question 12).

#### How overriding works

CUE narrows values; it never replaces them. A base is reusable exactly where it leaves room:

| To | Works? | How |
| --- | --- | --- |
| Change a value | If the base marked it a default | `image: *"…" \| string` in the base, a concrete value in the scenario |
| Change a value the base made concrete | No: `conflicting values` | Mark it `*default` in the base, or copy with `#Override` (below) |
| Add a component, trait, policy or property | Always | Unify it in |
| Remove a trait or policy | Not by deleting | `enabled: false` |
| Default on top of a default | No: two defaults leave CUE no choice (`incomplete value 2 \| 1 \| int`) | Builders carry no defaults on fields authors vary; defaults belong to the author's base |

#### Copying with changes

Where the base cannot leave room (a manifest loaded from a file, below, is all concrete values), a comprehension copies a value while replacing parts of it. `vela/test` ships two helpers, written in CUE:

| Helper | Does |
| --- | --- |
| `#Merge & {in, with}` | `.out` is `in` with `with`'s fields replacing its own, one level deep; `null` removes a field |
| `#Override & {in, components?, policies?, metadata?, add?}` | `.out` is an Application with components and policies matched by name, traits by type, properties merged with `#Merge`; `null` removes; `add: {components?, policies?}` adds new ones |

CUE has no recursion, so there is no general deep merge: `#Override` knows the Application's shape, and anything else is `#Merge` a level at a time. `#Override` fails on a name the input does not have, rather than ignoring a typo or quietly adding a component, using CUE's `error()` builtin: `component wbe is not in the input`. Adding is asked for with `add`.

### Manifests from files

A scenario can use the YAML a team already has, read either when the file is evaluated or when the scenario runs.

**At evaluation, with CUE's own `@embed`.** `vela def test` builds each test file's instance itself, with cuex's packages as its imports, its directory as the module root and CUE's embed interpreter on, so standard embedding works with no `cue.mod` on disk. A spike of this loader change passes the `cuetest` and `ginkgotest` suites and all 656 shipped definition tests unchanged, and evaluates an embedded file, a glob and a comprehension over it in unit cases. Since unit cases gain from it as much as scenarios, it can land on its own, ahead of them:

```cue
@extern(embed)

package shop

_load:      _ @embed(file="testdata/app.yaml")
_loadCopy:  (test.#Override & {in: _load, components: web: properties: image: "nginx:1.27"}).out
_manifests: _ @embed(glob="testdata/manifests/*.yaml")   // path -> document

"the 1.27 copy comes up": test.#Scenario & {
	steps: {
		deploy:  kube.#Apply & {$params: value: _loadCopy}
		healthy: test.#WaitHealthy & {$params: app: "shop"}
	}
}
```

The limits are CUE's: files must sit in the test file's directory or below (`../` is refused), and each file holds one YAML document (a multi-document file fails with `streaming not implemented`; split it and use a glob). Plain `cue eval` cannot evaluate these files in any case, since `vela/*` packages exist only inside `vela` (see [Checking without a cluster](#checking-without-a-cluster)).

**When the scenario runs, with `#Load`.** `test.#Load & {$params: file | glob}` reads multi-document files and returns `objects`, for a later step to apply or copy with `#Override`. `test.#ApplyFiles & {$params: glob}` applies everything matched, cleaned up with the scenario. Use these for multi-document files, or for YAML generated before the run.

### Checking without a cluster

`vela def test --e2e --dry-run` evaluates every scenario and prints the steps each would run, in order, with their parameters, touching no cluster. It catches type errors, conflicting overrides, missing files, misspelled components and groups whose order cannot be trusted. It is also the only way to evaluate a scenario outside a run: files import `vela/kube` and `vela/test`, which plain `cue` reports as `builtin package "vela/kube" undefined`, because CUE reserves import paths without a dot for its standard library and no module can supply one.

A step runs as the runner's identity unless it carries `@as(user="alice", groups="team-a")` or `@as(serviceAccount="team-a/deployer")`, which impersonates that identity for every call the step makes, including the `call` inside a `#Refused`. That is how a scenario checks definition permissions and restrictions (KEP-2.26): the same `kube.#Apply` passes as one team and is `#Refused` as another.

#### Matching

Every wait (`object`, `each`, `any`, `expect`, `request`, `details`) uses the unit tier's matcher, unchanged: subset by default, `f?: _|_` for absent, `@exact()`, `@not()`, `@contains()`, and CUE constraints such as `>=2` or `=~"^Ready"`. An author learns one way of saying "looks like this".

#### Waiting and reconciling

| Setting | Default | Flag |
| --- | --- | --- |
| Poll interval | 1s | `--e2e-interval` |
| Wait timeout | 2m | `--e2e-timeout`, or `timeout` on the step |
| `#Holds` window | 12s | `for` on the step |

`reconcile: true` on any wait requests reconciles of the object while polling, only once the controller has left it unchanged for a quiet period, as `test/e2e-framework`'s `reconcileRequester` does: a request that lands mid-reconcile makes that reconcile's status write conflict and loses its progress. This cuts the wait for a step backoff or a resync without fighting the controller. It is off by default, so a scenario proves the controller gets there by itself unless the author says otherwise.

### What a scenario installs

Each kind of artefact has an install, an upgrade and a removal step (CUE definitions upgrade by applying again). Each takes its source as either a **path** in the working tree, relative to the test file, or a **released** version, and returns once the artefact is ready, so the next step can use it.

| Artefact | Install | Upgrade | Remove | Source | Ready when |
| --- | --- | --- | --- | --- | --- |
| CUE definitions | `#ApplyDefinitions` | `#ApplyDefinitions` again | `#DeleteDefinitions` | `paths` | the controller has stamped each, as `ApplyDefinition` waits today |
| defkit module | `#ApplyModule` | `#UpgradeModule` | `#DeleteModule` | `path`, or `module: "github.com/acme/defs@v1.2.0"`; `prefix?`, `types?` as `vela def apply-module` takes them | every definition the module generates is stamped |
| Addon | `#EnableAddon` | `#UpgradeAddon` | `#DisableAddon` | `path`, or `name` and `version` from a registry; `parameter?`, `instance?` (KEP-2.22) | the addon is enabled and its definitions stamped (see open question 2) |
| CueX package | `#InstallPackage` | `#UpgradePackage` | `#UninstallPackage` | `path`, or `registry`, `package` and `version` as a `Package` names them | the `Package` is `Ready` (and `ServerReady` for a server runtime) |

An upgrade step takes `to` with the same source fields, so the most useful compatibility test a module or addon can have is two lines: install the released version, upgrade `to: path: "."`. The same step with an older `to` is a downgrade test.

Install steps install through the same code their CLI commands use (`vela def apply-module`, `vela addon enable`, the `Package` resource), so a scenario tests what a user would get, not a test-only path.

### Modules and API lines

Scenarios need nothing special to use KEP-2.20's type references: an Application in a step may say `type: bucket`, `type: v1/bucket` or `type: aws-s3/v1/bucket`, and admission resolves it as it would for anyone. What they add is a way to assert on resolution and on the line lifecycle.

| To check | Use |
| --- | --- |
| A reference resolved to the intended definition, and stays locked | `#WaitResolved`, then `#Holds` on it across an upgrade |
| Form 1 against a module definition, or an ambiguous Form 2, is refused | `#Refused` with the admission message |
| An upgrade that drops a line deprecates it rather than removing it | `#UpgradeAddon`, then `#WaitFor` on the addon's deprecation condition and `#Holds` on the existing Application |
| A new Application on a deprecated line is refused, and `app.oam.dev/allow-deprecated-definitions` lets it through | `#Refused`, then the same `kube.#Apply` with the annotation |
| A line gated on cluster context goes inactive when the context changes | `kube.#Apply` of the context Config, then `#WaitFor` on the line's state; the runner restores the Config afterwards (see [Isolation](#isolation-and-cleanup)) |
| A breaking change within a line is caught by the parameter schema check (KEP-2.27) | `#UpgradeAddon` to a tree with the break, `#Refused` (reject mode) or `#WaitFor` the warning (warn mode) |

A scenario that must hold for every API line is a CUE comprehension, not a new feature:

```cue
for line in ["v1", "v2"] {
	"bucket \(line) provisions": test.#Scenario & {
		steps: {
			deploy: kube.#Apply & {$params: value: _app & {spec: components: [{name: "data", type: "aws-s3/\(line)/bucket"}]}}
			ready:  test.#WaitFor & {$params: object: _app & {status: status: "running"}}
		}
	}
}
```

The case name carries the line, so `--focus 'bucket v2'` runs one.

Modules installed in a namespace of their own (`vela-module-<name>`, KEP-2.20 design 01) are removed with the module.

### Packages

The unit tier already tests a package's functions (`test.#PackageCall`) and lets a definition's unit cases import a local package (`vela def test --package`, KEP-2.25). Scenarios add the cluster half: the `Package` object, its runtime, and the controller compiling templates against it.

- `#InstallPackage & {$params: path: "."}` builds the project as `vela cuex package build` does, pushes it to the registry named by `--e2e-registry` (a k3d registry is the expected case), creates a registry Config for it, and applies the `Package`. From a released source it only applies the `Package`.
- Then any step can rely on it: apply a definition that imports `acme.com/naming@v2`, deploy an Application using it, and `#WaitFor` what it renders.
- The failure paths are ordinary steps: a range resolving to the expected `status.version`, a `Package` that is not `Ready` surfacing as the Application's error, an upgrade of a server runtime keeping the Application healthy (`#Holds`).
- `vela cuex package test --e2e` runs a package project's `*_e2e_test.cue` files the same way; the scenarios install the project themselves, with `#InstallPackage & {$params: path: "."}`, as in the [example](#a-package-installs-and-a-definition-importing-it-renders-in-the-controller).

### defkit modules

A defkit module is Go, but what it puts on the cluster is definitions, so its scenarios are the same CUE files, kept beside the Go sources.

- `#ApplyModule & {$params: path: ".."}` from `components/web_e2e_test.cue` (or a `@before` hook doing it once for the file) installs the module rooted there from the working tree exactly as `vela def apply-module` would: generation, `--prefix`, `--types`, placement and parents first for inherited definitions.
- `vela def test --e2e ./` at a module root finds the scenario files under it as it does anywhere else; the module is installed by the steps that ask for it, never implicitly.
- Go-first teams run the same files from the module's own Go suite with `ginkgotest.DescribeScenarios`. `vela-go-definitions`' fixtures map one to one: the YAML Application onto `kube.#Apply`, its autoValidate check onto `#WaitHealthy`, and each `.expect.yaml` entry onto a `#WaitResources` or `#WaitStep`. That is the port milestone 6 uses to prove this.

### The target cluster

Running against a real cluster is the one thing here that can hurt, so the target is never implied.

- `--e2e` requires `--context` or `--kubeconfig`. The current context alone is refused, since it is too often a real cluster.
- Before any scenario runs, the runner checks the target has the KubeVela CRDs and a ready vela-core, and prints the cluster's server URL, the vela-core version and the context name on the first line of output.
- `--e2e-allow-context=<regex>` (and the same in a config file) narrows which contexts are accepted at all, for CI and for teams that want `k3d-.*` only.

### Isolation and cleanup

| Rule | Why |
| --- | --- |
| Each scenario gets a fresh namespace, `<scenario-slug>-<random>`, created with `CreateFreshNamespace`'s collision rules | Scenarios run in parallel and rerun without colliding |
| An object without a namespace is in the scenario's | As hooks and checks already behave |
| What steps create is deleted newest first when the scenario ends, pass or fail, then the namespace | The k3d 110-pod ceiling, and leftovers that fail the next run |
| Cluster-scoped objects, definitions, modules, addons and packages a scenario installs are removed the same way | They outlive a namespace |
| An object that existed before a step changed it (a cluster context Config, a shared ConfigMap) is snapshotted first and restored afterwards | A scenario must not leave the platform different from how it found it |
| Installing an artefact that is already on the target (another version of the addon, module or package) is refused unless the run passes `--e2e-replace`, in which case the previous version is reinstalled afterwards | A test run must not silently replace what a shared cluster depends on |
| `--keep` skips cleanup and prints what it left | Debugging a failure on the cluster |

Hooks work as they do in unit files: `@before`/`@after` around the file, `@beforeEach`/`@afterEach` around each scenario, unmocked, with the same cleanup rules. An addon most scenarios in a file need is enabled once in `@before`.

### Failure output

A failed wait reports what was last seen, not only that time ran out.

```
FAIL  web_e2e_test.cue:12  web runs and scales with the scaler trait
  step running (test.#WaitFor), timed out after 2m0s
  Application shop-ab12c/shop, last seen 1s ago
    status.status: expected "running", got "runningWorkflow"
    status.services[0].healthy: expected true, got false
  workflow:
    deploy  failed  "Deployment.apps \"shop\" is invalid: spec.template.spec.containers[0].image: Required value"
  events (newest first):
    Warning  FailedApply  23s  application  ...
```

For an Application the report adds its workflow steps and service health; for any object, its conditions and its last five events. `--json` carries the same fields.

### CLI and Go

```bash
# offline unit cases, as today
vela def test ./definitions

# check every scenario and print its steps; no cluster
vela def test --e2e --dry-run ./definitions

# scenarios only, against an explicit cluster, four at a time
vela def test --e2e --context k3d-dev -p 4 ./definitions

# one scenario, by line; leave its objects on failure
vela def test --e2e --context k3d-dev --keep --focus-file web_e2e_test.cue:12 ./definitions

# an addon's scenarios, allowed to replace the version already on the cluster
vela def test --e2e --context k3d-dev --e2e-replace ./addons/aws-s3

# a package project's scenarios, pushing the build to the k3d registry
vela cuex package test --e2e --context k3d-dev --e2e-registry k3d-registry.localhost:5000
```

`ginkgotest` gains `DescribeScenarios(path, opts...)` with `WithKubeconfig`, so a Go suite runs scenario files as specs, in parallel under `ginkgo -p`, beside its Go specs. KubeVela's own suites can then move a spec at a time where the scenario reads better.

### Implementation sketch

| Piece | Where |
| --- | --- |
| `#Scenario` and the step functions | `pkg/definition/cuetest/schema.cue`, provider `test` |
| Scenario runner | `pkg/definition/cuetest`, beside the hook runner it reuses |
| Polling, reconcile requests, fresh namespaces, definition readiness | Moved out of `test/e2e-framework` into a package without Ginkgo or Gomega, so the `vela` binary can use them; `test/e2e-framework` becomes a thin Gomega wrapper over it |
| Addon enable, upgrade and disable | `pkg/addon`, as `vela addon enable` calls it |
| Module apply and delete | The `vela def apply-module` code in `references/cli`, moved to a package the runner can call |
| Package build, push and install | KEP-2.25's `vela cuex package` code |
| `#WaitResolved` | Reads KEP-2.20's lock wherever the revision keeps it, so scenarios do not depend on its layout |
| `#UpdateComponent`, `#AddTrait`, `#RemoveTrait` | Read, edit the component by name, update, retry on conflict |
| Workflow control, `#Rollback` | The code behind `vela workflow` and `vela up --revision`, moved to a package the runner can call |
| `#WaitResources`, `#WaitNoResources` | The ResourceTracker read `vela status --tree` already does |
| `#PodsReady`, `#Logs`, `#Exec` | Pods found through the component's workloads, as `vela logs` and `vela exec` find them; the `log` and `exec` subresources |
| `#HTTP` | The API server's service proxy (`services/<name>:<port>/proxy`), the Service found among the component's resources |
| `#Sink`, `#Received` | A small receiver image built from this repo, a Deployment and Service per sink, recorded requests read back through the service proxy |
| `#Group`, the order check | Runner; whether a struct came from more than one literal is read from the value's expression (`Value.Expr`) |
| `#App`, `#Component`, `#Trait`, `#Policy`, handles, `#Merge`, `#Override` | Plain CUE in `schema.cue`; nothing in Go |
| `@embed` | The test loader builds each file's instance itself rather than through `CompileStringWithOptions` (which builds a rootless one, where embedding fails with `cannot embed files when not in a module`): cuex's imports, the file's directory as root, CUE's embed interpreter. About 30 lines in `pkg/definition/cuetest/load.go`; no `kubevela/pkg` change. `cue/load` is not an option: it cannot see cuex's packages |
| `#Load`, `#ApplyFiles` | Runner, reading files relative to the test file |
| `--dry-run` | The scenario loader and the step ordering, without the provider calls |
| `@as` | A per-call impersonating client |
| Diagnostics | New, shared by the CLI and `ginkgotest` |

## Examples

The first three are what a team writes about its own applications, all from one file sharing one base; the rest test definitions, addons and packages.

### An app deploys, serves, takes a bad image, and rolls back

```cue
@extern(embed)

package shop

import (
	"vela/kube"
	"vela/test"
)

_shop: test.#App & {
	name: "shop"
	components: web: test.#Component & {
		type: "webservice"
		properties: {image: *"ghcr.io/acme/shop:1.4.0" | string, ports: [{port: 8080, expose: true}]}
	}
}

_up: test.#Group & {
	deploy:  _shop.#Deploy
	healthy: _shop.#Healthy
}

"shop survives a bad release": test.#Scenario & {
	steps: {
		up:      _up
		serves:  _shop.components.web.#HTTP & {path: "/healthz", expect: status: 200}
		started: _shop.components.web.#Logs & {contains: "listening on :8080"}

		release: _shop.components.web.#Update & {properties: image: "ghcr.io/acme/shop:1.5.0-missing"}
		broken:  _shop.components.web.#WaitComponent & {healthy: false}

		rollback: test.#Rollback & {$params: {app: "shop", revision: "shop-v1"}}
		restored: test.#WaitResources & {$params: {app: "shop", component: "web", kind: "Deployment",
			each: spec: template: spec: containers: [{image: "ghcr.io/acme/shop:1.4.0"}]}}
		steady: _shop.components.web.#PodsReady & {restarts: 0, hold: "20s"}
	}
}
```

### Approval gates the deploy, and the team hears about it

The same base, with a workflow. `workflow` is a list, so the scenario gives the whole of it.

```cue
"nothing ships before approval": test.#Scenario & {
	_app: _shop & {workflow: steps: [
		{name: "approve", type: "suspend"},
		{name: "deploy", type: "apply-component", properties: component: "web"},
		{name: "notify", type: "webhook", properties: url: value: steps.hooks.$returns.url},
	]}
	steps: {
		hooks:   test.#Sink & {$params: name: "hooks"}
		deploy:  _app.#Deploy
		waiting: test.#WaitStep & {$params: {app: "shop", step: "approve", phase: "suspending"}}
		nothing: test.#WaitNoResources & {$params: {app: "shop", hold: "10s"}}
		approve: test.#Resume & {$params: app: "shop"}
		healthy: _app.#Healthy
		told:    test.#Received & {$params: {sink: "hooks", request: {method: "POST", body: =~"\"shop\""}}}
	}
}
```

### Policies, from the team's own YAML

The app's manifest already exists as `testdata/shop.yaml`. The scenarios load it once and copy it with a policy added; the same `#Override` would change its values.

```cue
_file: _ @embed(file="testdata/shop.yaml")
_once: (test.#Override & {in: _file, add: policies: once: {type: "apply-once", properties: enable: true}}).out

"apply-once leaves a hand-scaled Deployment alone": test.#Scenario & {
	steps: {
		deploy:  kube.#Apply & {$params: value: _once}
		healthy: test.#WaitHealthy & {$params: app: "shop"}
		found:   test.#WaitResources & {$params: {app: "shop", component: "web", kind: "Deployment", count: 1}}
		scale:   kube.#Patch & {$params: {value: found.$returns.items[0], patch: {type: "merge", data: spec: replicas: 3}}}
		kept:    test.#WaitResources & {$params: {app: "shop", component: "web", kind: "Deployment",
			each: spec: replicas: 3, hold: "30s", reconcile: true}}
	}
}

"garbage-collect keeps the PVC after delete": test.#Scenario & {
	_app: _shop & {
		components: web: traits: data: test.#Trait & {type: "storage",
			properties: pvc: [{name: "data", mountPath: "/var/lib/shop"}]}
		policies: keep: test.#Policy & {type: "garbage-collect",
			properties: rules: [{selector: resourceTypes: ["PersistentVolumeClaim"], strategy: "never"}]}
	}
	steps: {
		deploy:  _app.#Deploy
		healthy: _app.#Healthy
		delete:  kube.#Delete & {$params: value: _app.#Deploy.$params.value}
		pods:    test.#WaitNoResources & {$params: {app: "shop", kind: "Deployment"}}
		kept:    test.#WaitResources & {$params: {app: "shop", kind: "PersistentVolumeClaim", count: 1, hold: "20s"}}
	}
}
```

The Application's ResourceTracker goes with it, but the runner keeps what it last read there, so both steps still know what the app owned.

### An addon enables, serves its definitions, and disables cleanly

```cue
import (
	"vela/kube"
	"vela/test"
)

_addonApp: {apiVersion: "core.oam.dev/v1beta1", kind: "Application",
	metadata: {name: "addon-fluxcd", namespace: "vela-system"}}

fluxcd: test.#EnableAddon & {$params: path: "."} @before()

"the addon application runs": test.#Scenario & {
	steps: ready: test.#WaitFor & {$params: {object: _addonApp & {status: status: "running"}, timeout: "5m"}}
}

"a helm component reconciles": test.#Scenario & {
	_app: {apiVersion: "core.oam.dev/v1beta1", kind: "Application", metadata: name: "podinfo"}
	steps: {
		deploy: kube.#Apply & {$params: value: _app & {spec: components: [{
			name: "podinfo", type: "helm"
			properties: {repoType: "helm", url: "https://stefanprodan.github.io/podinfo", chart: "podinfo", version: "6.7.0"}
		}]}}
		running: test.#WaitFor & {$params: object: _app & {status: status: "running"}}
		release: test.#WaitFor & {$params: object: {
			apiVersion: "helm.toolkit.fluxcd.io/v2beta1", kind: "HelmRelease", metadata: name: "podinfo"
			status: conditions: [{type: "Ready", status: "True"}] @contains()
		}}
	}
}

"disabling removes the definitions": test.#Scenario & {
	steps: {
		disable: test.#DisableAddon & {$params: name: "fluxcd"}
		gone:    test.#WaitGone & {$params: object: {apiVersion: "core.oam.dev/v1beta1",
			kind: "ComponentDefinition", metadata: {name: "helm", namespace: "vela-system"}}}
	}
} @label(destructive)
```

### Publish a version, restart a workflow, and check nothing else moves

```cue
"publishVersion pins a revision": test.#Scenario & {
	steps: {
		deploy:  kube.#Apply & {$params: value: _app & {spec: components: [{name: "shop", type: "web", properties: image: "nginx:1.25"}]}}
		first:   test.#WaitFor & {$params: object: _app & {status: status: "running"}}
		publish: test.#Publish & {$params: {object: _app, version: "v2"}}
		pinned:  test.#WaitFor & {$params: object: _app & {status: latestRevision: name: "shop-v2"}}
		restart: test.#RestartWorkflow & {$params: object: _app}
		rerun:   test.#WaitFor & {$params: {object: _app & {status: {status: "running", workflow: finished: true}}, reconcile: true}}
		stable:  test.#Holds & {$params: {object: _app & {status: latestRevision: name: "shop-v2"}, for: "20s"}}
	}
}
```

### Upgrade an addon from its release to the working tree, dropping API line v1

```cue
_data: {apiVersion: "core.oam.dev/v1beta1", kind: "Application", metadata: name: "data"}

"v1 keeps serving after the upgrade removes it": test.#Scenario & {
	steps: {
		released: test.#EnableAddon & {$params: {name: "aws-s3", version: "1.4.0"}}
		deploy:   kube.#Apply & {$params: value: _data & {spec: components: [{name: "data", type: "aws-s3/v1/bucket"}]}}
		locked:   test.#WaitResolved & {$params: {object: _data, component: "data", resolves: {module: "aws-s3", apiVersion: "v1", name: "bucket"}}}
		running:  test.#WaitFor & {$params: object: _data & {status: status: "running"}}

		upgrade: test.#UpgradeAddon & {$params: {name: "aws-s3", to: path: "."}}
		deprecated: test.#WaitFor & {$params: object: {
			apiVersion: "core.oam.dev/v1beta1", kind: "Addon", metadata: {name: "aws-s3", namespace: "vela-system"}
			status: conditions: [{type: "Deprecated", status: "True", message: =~"api line v1"}] @contains()
		}}
		stillRuns: test.#Holds & {$params: {object: _data & {status: status: "running"}, for: "30s", reconcile: true}}

		newOnV1: test.#Refused & {$params: {
			call: kube.#Apply & {$params: value: {apiVersion: "core.oam.dev/v1beta1", kind: "Application",
				metadata: name: "late"
				spec: components: [{name: "late", type: "aws-s3/v1/bucket"}]}}
			error: =~"deprecated"
		}}
	}
} @label(upgrade)
```

The Addon kind and its condition follow KEP-2.13 and KEP-2.20 as drafted; the scenario changes with them.

### A package installs, and a definition importing it renders in the controller

```cue
// naming/naming_e2e_test.cue, in the package project
naming: test.#InstallPackage & {$params: path: "."} @before()

"a component names its Service through the package": test.#Scenario & {
	steps: {
		ready: test.#WaitFor & {$params: object: {
			apiVersion: "cue.oam.dev/v1alpha1", kind: "Package", metadata: {name: "naming-v2", namespace: "vela-system"}
			status: {version: =~"^2\\.", conditions: [{type: "Ready", status: "True"}] @contains()}
		}}
		definition: test.#ApplyDefinitions & {$params: paths: ["testdata/named-web.cue"]}
		deploy: kube.#Apply & {$params: value: _app & {spec: components: [{
			name: "shop", type: "named-web", properties: service: "Payments API"
		}]}}
		named: test.#WaitFor & {$params: object: {apiVersion: "v1", kind: "Service", metadata: name: "payments-api"}}
	}
}
```

### A team can use its own definitions and not another's (KEP-2.26)

```cue
"team-b cannot use team-a's definition": test.#Scenario & {
	steps: {
		allowed: kube.#Apply & {$params: value: _app & {spec: components: [{name: "a", type: "team-a-web"}]}} @as(user="ann", groups="team-a")
		refused: test.#Refused & {$params: {
			call:  kube.#Apply & {$params: value: _app & {metadata: name: "b", spec: components: [{name: "b", type: "team-a-web"}]}}
			error: =~"not permitted"
		}} @as(user="bob", groups="team-b")
	}
}
```

### Porting a Go spec: two from `test/e2e-application-test`

Two real specs, ported as they stand. The first tests a definition, the second an application feature.

#### A trait: `json-patch` (`trait_test.go`)

The Go spec reads `docs/examples/traits/json-patch/example.yaml`, creates it in a fresh namespace, then polls the Deployment by its rendered name:

```go
app, err := readAppFromFile("../../docs/examples/traits/json-patch/example.yaml")
app.SetNamespace(namespace)
Expect(k8sClient.Create(ctx, app)).Should(Succeed())
Eventually(func(g Gomega) {
	deploy := &appsv1.Deployment{}
	g.Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: namespace, Name: "busybox"}, deploy)).Should(Succeed())
	g.Expect(deploy.Spec.Replicas).Should(Equal(ptr.To(int32(3))))
	g.Expect(deploy.Spec.Template.ObjectMeta.Labels["pod-label-key"]).Should(Equal("pod-label-modified-value"))
	g.Expect(deploy.Spec.Template.ObjectMeta.Labels["to-delete-label-key"]).ShouldNot(Equal("to-delete-label-value"))
	g.Expect(len(deploy.Spec.Template.Spec.Containers)).Should(Equal(2))
	g.Expect(deploy.Spec.Template.Spec.Containers[1].Name).Should(Equal("busybox-sidecar"))
	g.Expect(deploy.Spec.Template.Spec.Containers[1].Image).Should(Equal("busybox:1.34"))
	g.Expect(deploy.Spec.Template.Spec.Containers[1].Command).Should(Equal([]string{"sleep", "864000"}))
}, 60*time.Second).Should(Succeed())
```

The scenario sits beside the trait, as `vela-templates/definitions/internal/trait/json-patch_e2e_test.cue`, next to the unit cases in `json-patch_test.cue`:

```cue
import "vela/test"

_busybox: test.#App & {
	name: "busybox"
	components: busybox: test.#Component & {
		type: "webservice"
		properties: {
			image: "busybox"
			cmd: ["sleep", "86400"]
			labels: {"pod-label-key": "pod-label-value", "to-delete-label-key": "to-delete-label-value"}
		}
		traits: patch: test.#Trait & {
			type: "json-patch"
			properties: operations: [
				{op: "add", path: "/spec/replicas", value: 3},
				{op: "replace", path: "/spec/template/metadata/labels/pod-label-key", value: "pod-label-modified-value"},
				{op: "remove", path: "/spec/template/metadata/labels/to-delete-label-key"},
				{op: "add", path: "/spec/template/spec/containers/1", value: {
					name: "busybox-sidecar", image: "busybox:1.34", command: ["sleep", "864000"]
				}},
			]
		}
	}
}

"json-patch reshapes the Deployment the controller applies": test.#Scenario & {
	steps: {
		deploy: _busybox.#Deploy
		patched: test.#WaitResources & {$params: {
			app: "busybox", component: "busybox", kind: "Deployment", count: 1, timeout: "60s"
			each: spec: {
				replicas: 3
				template: {
					metadata: labels: {"pod-label-key": "pod-label-modified-value", "to-delete-label-key"?: _|_}
					spec: containers: [{}, {name: "busybox-sidecar", image: "busybox:1.34", command: ["sleep", "864000"]}]
				}
			}
		}}
	}
}
```

The closed list `[{}, {...}]` is the length check (the unit matcher fixes a list's length unless it ends in `...`), and `"to-delete-label-key"?: _|_` says the label is gone, which is stricter than the Go spec: it only checked the label no longer held its old value. The namespace, its cleanup and the 60-second poll are the runner's.

Ported, it also shows a layering problem the Go spec hid: every one of these assertions is already a unit case in `json-patch_test.cue`, which renders the same operations offline in milliseconds. What only a cluster proves is that the controller applies the trait's patch to the workload it dispatches. Once the unit cases cover the operations, the scenario can shrink to one of them (`replicas: 3`). `json-merge-patch` ports the same way.

#### An application feature: `dependsOn` on a failing component (`application_test.go`)

The Go spec applies `testdata/app/app_component_depends_on_fail.yaml`, sleeps for 30 seconds, then reads the workflow's step list by hand:

```go
applyApp(ctx, namespaceName, "app_component_depends_on_fail.yaml", &app)
time.Sleep(30 * time.Second)
Eventually(func() bool {
	// get the app, then walk testApp.Status.Workflow.Steps:
	//   "failing-database" must be Failed; "dependent-backend" must not be Succeeded
	...
}, 120*time.Second, 5*time.Second).Should(BeTrue())
Expect(testApp.Status.Phase).ShouldNot(Equal(oamcomm.ApplicationRunning))
```

```cue
import "vela/test"

_app: test.#App & {
	name: "app-component-depends-on-fail"
	components: {
		"failing-database": test.#Component & {
			type: "webservice"
			properties: {image: "", ports: [{port: 3306, expose: false}]}
		}
		"dependent-backend": test.#Component & {
			type: "webservice"
			dependsOn: ["failing-database"]
			properties: {image: "nginx:1.20", ports: [{port: 8080, expose: false}]}
		}
	}
}

"dependsOn holds a component back while its dependency fails": test.#Scenario & {
	steps: {
		deploy: _app.#Deploy
		failed: test.#WaitStep & {$params: {app: _app.name, step: "failing-database", phase: "failed"}}
		held: test.#WaitResources & {$params: {
			app: _app.name, component: "dependent-backend", kind: "Deployment", count: 0, hold: "30s"
		}}
		notRunning: test.#WaitFor & {$params: object: {
			apiVersion: "core.oam.dev/v1beta1", kind: "Application"
			metadata: name: _app.name
			status: status: !="running"
		}}
	}
}
```

`held` replaces the sleep with the claim the sleep stood in for: once the dependency has failed, nothing of `dependent-backend` appears for 30 seconds. That is also what a user sees, which the step phase is only a proxy for.

#### What porting found

| In the Go spec | Effect | In the scenario |
| --- | --- | --- |
| `time.Sleep(30 * time.Second)` before polling | 30 seconds spent on every run, and still no proof anything stayed blocked | `hold: "30s"` after the failure is seen |
| `if testApp.Status.Workflow != nil { ... }` around the checks | The success spec's step checks are skipped, and it passes, when there is no workflow status | `#WaitStep` fails when the step is not there |
| `Name: "busybox"` in a `Get` | Breaks if the definition names its Deployment differently | `component: "busybox"`, found from the ResourceTracker |
| 60 lines of namespace setup, teardown and polling per file | | The runner's |

## Alternatives

| Option | For | Against |
| --- | --- | --- |
| **CUE scenarios in `vela def test` (proposed)** | One language and one matcher with the definitions and their unit tests; reuses hooks, labels, `@pending`, focus, JSON and `ginkgotest`; knows Applications, definitions and addons | KubeVela builds and maintains polling, cleanup and diagnostics |
| [Chainsaw](https://github.com/kyverno/chainsaw) YAML | Mature: apply, assert, wait, patch, script, timeouts, catch/finally diagnostics | A second language and matcher (JMESPath) beside CUE; no notion of a definition, module, addon or package under test, of API line resolution, or of an Application's workflow in a failure |
| Keep Go only | Nothing to build | Definition and addon authors outside this repo get no e2e tier at all |

The proposal takes Chainsaw's model (a step is an action or a polling assertion with a timeout, diagnostics are collected on failure) and none of its syntax.

## Risks

- **Flakes look like the framework's fault.** Defaults (poll, never read once; quiet-period reconciles; a fresh namespace) carry the lessons of #7393, and the failure output says what was last seen, so a slow controller reads as slow rather than broken.
- **A destructive scenario on the wrong cluster.** Mitigated by the explicit target, the readiness check, the printed target line and `--e2e-allow-context`. Cluster-scoped and addon steps are the risky ones; `@label(destructive)` lets CI select or skip them.
- **Moving `test/e2e-framework` helpers** touches every Go suite. The move keeps the existing Gomega API as a wrapper, so specs do not change.
- **Moving targets.** KEP-2.13, 2.20 and 2.25 are drafts. The steps that depend on them (`#UpgradeAddon`'s deprecation checks, `#WaitResolved`, the package steps) land only with them, and `#WaitResolved` hides where the lock is stored so a change there does not break scenarios.
- **Scope creep toward a general framework.** The step tables are the contract; additions need a recurring use in definition, addon or application testing. The runtime probes reach only an Application's own components, which keeps them from becoming a general cluster probe.
- **Probes and sinks run things on the target.** `#Sink` starts a pod, and `#HTTP` and `#Exec` need `services/proxy` and `pods/exec` rights. Air-gapped clusters need the sink image mirrored (see open question 10).

## Milestones

| # | Delivers | Proven by |
| --- | --- | --- |
| 1 | This KEP agreed, open questions settled | Review |
| 2 | Polling, reconcile and namespace helpers moved out of `test/e2e-framework`, Go suites unchanged | Existing e2e suites green |
| 3 | `#Scenario`, `#Group` and the order check, kube steps, `#WaitFor`/`#WaitGone`/`#Holds`, `#WaitHealthy`/`#WaitStep`/`#WaitComponent`, `#WaitResources`/`#WaitNoResources`, `hold`, `#Label`/`#Annotate`/`#Reconcile`/`#RestartWorkflow`/`#Publish`, `@embed`, `#Load`/`#ApplyFiles`, target checks, cleanup, failure output, `--e2e`, `--dry-run` | Three specs from `test/e2e-test` ported and run on k3d; a scenario extending a base refused by `--dry-run` |
| 4 | `#App`/`#Component`/`#Trait`/`#Policy` and handles, `#Merge`/`#Override`, `#UpdateComponent`/`#AddTrait`/`#RemoveTrait`, `#Suspend`/`#Resume`/`#Terminate`/`#Rollback`, `#PodsReady`/`#HTTP`/`#Logs`/`#Exec`, `#Sink`/`#Received` | The three application examples above run on k3d |
| 5 | `#Refused`, `@as`, snapshot and restore, `--e2e-replace`; install steps for CUE definitions and addons, with upgrade from a release to a path | `test/e2e-addon-test/addon_readiness_test.go` ported; an addon upgraded from its catalog release to the working tree |
| 6 | `#ApplyModule`/`#UpgradeModule`/`#DeleteModule`, `ginkgotest.DescribeScenarios`, parallel runs, a CI job on k3d | `vela-go-definitions`' `test/e2e` YAML suite ported to scenarios, run from its Go suite |
| 7 | `#WaitResolved` and the API line checks | With KEP-2.20's resolution and deprecation: resolve, upgrade, deprecate and refuse scenarios against an addon with two lines |
| 8 | `#InstallPackage`/`#UpgradePackage`/`#UninstallPackage`, `--e2e-registry`, `vela cuex package test --e2e` | With KEP-2.25: a library, a WebAssembly and a server package installed from a path and used by a definition |
| 9 | Docs: a page beside "Testing CUE Definitions", an end-user page on testing applications, and the defkit testing page's E2E section rewritten around scenarios | Docs review |

Milestones 7 and 8 follow their KEPs; 2 to 6 depend on nothing unshipped.

## Open questions

1. **`$params` everywhere, or sugar?** Steps as provider calls make `$returns` chaining and hooks work unchanged, at the cost of `$params:` on every line. Handles (see [Building applications](#building-applications)) already take their parameters at the top level, in plain CUE, with no help from the runner. Should every step get a top-level form the same way, or only handles?
2. **Does `#EnableAddon` wait for the addon's Application?** Explicit (`#EnableAddon` then `#WaitFor`) matches the rest of the design; implicit matches what every author will write next.
3. **Multi-cluster.** A `cluster` field on each step from the start, or later? The multicluster suite is the biggest Go suite that would benefit.
4. **One command or two?** `vela def test --e2e`, or a separate `vela def e2e`, given the target and safety flags apply only to scenarios.
5. **KEP-2.11.** Its draft predates the shipped `vela def test`; should this KEP fold into a refreshed 2.11 rather than stand beside it?
6. **Which of KubeVela's own Go suites move**, if any, once milestone 6 lands.
7. **A local package needs a registry.** `--e2e-registry` pointing at a k3d registry is simple and honest (the controller pulls as it would in production). The alternative, the runner starting a throwaway in-cluster registry, needs no setup but is more to build and to clean up.
8. **`--e2e-replace` on a shared cluster.** Reinstalling the previous version afterwards is best effort: an upgrade with a one-way effect (a line removed and deprecated) cannot be fully undone. Should `--e2e-replace` be refused outside `--e2e-allow-context`, or is the flag warning enough?
9. **A defkit builder for scenarios?** Go-first authors may prefer `defkit.Scenario(...)` emitting the same CUE, as defkit emits definitions. The CUE builders and handles cover most of what it would give; worth it only if CUE scenarios still prove a barrier in the `vela-go-definitions` port.
10. **How `#HTTP` reaches a component.** The API server's service proxy (proposed) needs no pod and works on any cluster the runner can reach, but carries plain HTTP only and goes through the API server's own timeouts. A short-lived probe pod handles any protocol and calls the Service as a neighbour would, but needs an image, scheduling, and cleanup. The same image question applies to `#Sink`: does an air-gapped cluster get `--e2e-image-registry`, or is mirroring left to the user?
11. **Where application scenarios live.** A team testing its own applications has no definitions directory. Do they run `vela def test --e2e` on a folder of `*_e2e_test.cue`, or does this want `vela test` (or `vela app test`), sharing the runner? This leans on question 4.
12. **Typed builders generated from definitions.** `#Component` cannot check `properties`. `vela def test` could generate a closed builder per definition (`#Webservice` from its `parameter`, and the same for a defkit module's output), so a misspelled property fails at evaluation. Is that worth a generation step, and where do the generated builders live?
13. ~~`#Override`'s error for a misspelled name.~~ Settled: CUE's `error()` builtin names it (`component wbe is not in the input`).
14. **Plain `cue` and editors.** Publishing the `vela/*` schemas as a CUE module at a dotted path would let plain `cue eval` read scenarios, at the price of two import paths for one package. `vela def lsp` already resolves `vela/*`, and `--dry-run` covers checking, so this is proposed as not needed.

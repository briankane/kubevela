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
- **The common e2e vocabulary, in Ginkgo and Gomega's words**: actions (apply, patch, label, annotate, delete, request a reconcile, restart a workflow) and checks as `Eventually`, `Consistently` and `Expect` with matchers, so an author who writes Go e2e specs already knows it.
- **Steps in the user's terms**: wait for an application to be healthy, edit a component, add a trait, resume a workflow, roll back, find what a component made, all by application and component name.
- **Write an app once, vary it per scenario**: builders, reusable step groups, and the team's existing YAML, loaded and copied with changes.
- **"It works", not only "it's there"**: pods ready, an endpoint answering, a log line, a command inside the container, a webhook received.
- **Everything KubeVela installs can be under test**: CUE definitions, defkit modules, addons with their modules, API lines and instances, and CueX packages, each installed from the working tree or a released version, with **upgrade from released to working tree** as a first-class step.
- **Polling by default.** A check of anything the controller still has to do is an `Eventually` with a timeout; `Expect`, which reads once, is for what is already settled.
- **Failure output that explains itself**: the last object seen, the paths that did not match, and for an Application its workflow steps, service health and recent events.
- **Safe to point at a cluster**: an explicit target, a namespace per scenario, cleanup by default.
- **Usable from Go**, through `ginkgotest`, so KubeVela's own suites can adopt it spec by spec.

## Non-goals

- **Replacing the unit tier.** Rendering and status logic is cheaper and more precise to test offline; a scenario that only checks a render belongs in a `*_test.cue` case.
- **Installing KubeVela on a cluster you already have.** The runner installs releases only on the clusters it makes; a `--context` target runs vela-core (and any addon dependencies) before the run, as `_scripts/e2e-setup.sh` and `make e2e-setup-core` already arrange.
- **Load, soak or chaos testing.**
- **A general Kubernetes test framework.** Chainsaw exists for that (see [Alternatives](#alternatives)). Scenarios know about Applications, definitions, modules, addons and packages, and that is what earns them a place in `vela`.
- **Replacing the Go suites wholesale.** Specs that drive the controller in ways a declaration cannot (fault injection, a restart in the middle of a spec, metrics) stay in Go.

## Proposal

Every name, field and matcher, with an example of each, is in the [API reference](api.md), which changes with this document.

The whole thing, end to end:

```mermaid
flowchart LR
  subgraph proj["A definition, addon or module project"]
    D["definitions/*.cue"]
    S["*_e2e_test.cue<br/>scenarios"]
  end
  S --> CLI["vela def test --e2e"]
  D --> CLI
  CLI --> PL["planner<br/>group, place, budget"]
  PL --> L1["lane 1"]
  PL --> L2["lane 2"]
  PL --> LN["lane n"]
  subgraph docker["Docker on the developer's machine or a CI runner"]
    L1 --> K1["Simulated cluster<br/>+ vela-core"]
    L2 --> K2["Simulated cluster<br/>+ vela-core + shards"]
    LN --> K3["Simulated cluster<br/>+ container node"]
  end
  K1 --> REP["one report<br/>text or --json"]
  K2 --> REP
  K3 --> REP
```

### Where scenarios live

Scenario files end in `_e2e_test.cue`. The `_test.cue` ending keeps them out of the definition package, exactly as unit test files are kept out today; the `_e2e` part keeps them out of a plain `vela def test` run, which stays offline and fast.

```
definitions/
  web.cue
  web_test.cue         # unit: render, status          vela def test ./definitions
  web_e2e_test.cue     # e2e: scenarios on a cluster   vela def test --e2e ./definitions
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

`test.#Scenario` is a new case kind in `vela/test`: one spec, what Ginkgo calls an `It`. Its `steps` run in the order written, and are of two kinds:

- **Actions** change something. They are provider calls, the same calls hooks already run (`kube.#Apply`, here wrapped as `test.#Apply`, and `test.#Seed`), named after the `vela` command they stand for, returning `$returns` for later steps.
- **Checks** read something and match it, in Gomega's words: `test.#Eventually`, `test.#Consistently` and `test.#Expect`, each with an `actual` (what to read) and a `should` or `shouldNot` (the matcher). The scenario runner runs checks itself, not through a provider, so their fields sit at the top level.

```mermaid
sequenceDiagram
  participant R as Runner
  participant NS as Fresh namespace
  participant C as vela-core
  R->>NS: create (one per scenario)
  loop each step, in the order written
    alt action
      R->>NS: apply, patch, delete, publish...
      NS-->>R: $returns for later steps
    else check
      R->>NS: read actual
      C-->>NS: reconciles meanwhile
      R->>R: match should, poll until timeout
    end
  end
  R->>NS: delete what steps made, newest first, then the namespace
```

```cue
import "vela/test"

_app: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
	metadata: name: "shop"
}

"web runs and scales with the scaler trait": test.#Scenario & {
	steps: {
		definitions: test.#DefApply & {paths: ["web.cue", "scaler.cue"]}

		deploy: test.#Apply & {object: _app & {spec: components: [{
			name: "shop", type: "web"
			properties: image: "nginx:1.25"
			traits: [{type: "scaler", properties: replicas: 2}]
		}]}}

		healthy: test.#Eventually & {
			actual: test.#Object & _app
			should: test.#BeHealthy
		}

		scaled: test.#Eventually & {
			actual: test.#Resources & {app: "shop", component: "shop", kind: "Deployment"}
			should: [{status: readyReplicas: 2}]
		}

		serves: test.#Eventually & {
			actual: test.#HTTP & {app: "shop", component: "shop", path: "/"}
			should: status: 200
		}
	}
}
```

Read as Go, `scaled` is `Eventually(Resources(...)).Should(...)`: the closed list says the component owns exactly one Deployment, and that it has two ready replicas. The scenario never names the Deployment: `#Resources` finds what component `shop` owns, so the test holds whatever the definition calls it.

Steps are named fields, not a list, for the same reasons hooks are: a step's name appears in the report and the failure, as a `By(...)` would, and the ordered-struct convention is already how hooks run in sequence.

### For Ginkgo and Gomega users

Every concept that has a name in Ginkgo or Gomega keeps that name, so an author who writes Go e2e specs learns only what is new: reading Applications and what they own.

| Ginkgo / Gomega | In a scenario |
| --- | --- |
| `It("...", func() {...})` | `"...": test.#Scenario & {steps: {...}}` |
| `By("deploy")` | The step's field name, `deploy:` |
| `BeforeEach`, `AfterEach`, `BeforeAll`-style once per file | `@beforeEach()`, `@afterEach()`, `@before()`, `@after()`, as unit files already use them |
| `Label("slow")`, `Pending`, `Serial`, `FlakeAttempts(n)`, `MustPassRepeatedly(n)` | `@label(slow)`, `@pending(reason)`, `@serial()`, `@flakeAttempts(n)`, `@mustPassRepeatedly(n)` |
| `--focus`, `--skip`, `--label-filter`, `--focus-file`, `--procs` | The same flags on `vela def test` |
| `Eventually(actual).Should(m)` | `test.#Eventually & {actual: ..., should: m}` |
| `Consistently(actual).ShouldNot(m)` | `test.#Consistently & {actual: ..., shouldNot: m}` |
| `Expect(actual).To(m)` | `test.#Expect & {actual: ..., should: m}` |
| `.WithTimeout(t)`, `.WithPolling(p)`, Consistently's duration | `timeout:`, `polling:`, `duration:` |
| `SetDefaultEventuallyTimeout(t)` and friends | `--default-eventually-timeout` and friends |
| komega's `Object(obj)`, `ObjectList(list)` | `test.#Object`, `test.#ObjectList` |
| `Succeed()`, `MatchError(...)`, `BeEmpty()`, `HaveLen(n)`, `HaveEach(m)`, `And(...)`, `Or(...)`, `Not(m)` | `test.#Succeed`, `test.#MatchError`, `test.#BeEmpty`, `test.#HaveLen`, `test.#HaveEach`, `test.#And`, `test.#Or`, `shouldNot` or `@not()` |
| `ContainElements(...)` | `@contains()`, as in unit cases |
| `MatchFields`-style struct matching | A CUE value: the unit tier's matcher, subset by default |

What has no Gomega name is named the Gomega way: matchers are `Be...` for a state and `Have...` for a part (`#BeHealthy`, `#HaveStep`), and what a check reads is named for what it is (`#Resources`, `#HTTP`).

#### Order, and reusing steps

Steps run in the order CUE gives their fields, and that order is only dependable within one struct literal. Once more steps are unified into a struct that already has some, CUE does not agree with itself: extending a base scenario `{deploy, healthy}` with `serves` lists `serves, deploy, healthy` through a comprehension or `cue export`, and `deploy, healthy, serves` through the Go API, and adding `extra` to a group gives `deploy, extra, healthy`. So a scenario's order always comes from its own literal, and steps are shared the Ginkgo way: setup every scenario in a file needs is a `@beforeEach` hook, run in each scenario's own namespace.

```cue
_up: {
	deploy:  test.#Apply & {object: _app}
	healthy: test.#Eventually & {actual: test.#Object & _app, should: test.#BeHealthy}
} @beforeEach()

"serves": test.#Scenario & {steps: {
	serves: test.#Eventually & {
		actual: test.#HTTP & {app: "shop", component: "shop", path: "/"}
		should: status: 200
	}
}}

"rolls back": test.#Scenario & {steps: {
	release:  test.#UpdateComponent & {app: "shop", component: "shop", properties: image: "nginx:1.27"}
	rollback: test.#WorkflowRollback & {app: "shop"}
}}
```

In scenario files a hook may hold checks as well as actions, since the scenario runner runs both.

Steps reused in the middle of a scenario, where Ginkgo would call a helper function, are a **group**, placed whole: `release: _release` where `_release: test.#Group & {...}`. A group runs its steps in its own order and reports them as `release.update`, `release.healthy`. It is marked with `test.#Group` rather than recognised by shape, since an empty provider call and an empty group look the same. The runner refuses a scenario, group or hook whose steps were unified from more than one literal (`_release & {extra: ...}`), naming the struct, rather than running them in an order nobody wrote. It tells the two apart by counting the conjuncts that declare fields (`Value.Expr`); a spike flagged exactly the extended and grown cases and none of the single-literal ones, including a group referenced by name.

The case's other fields follow the unit cases: `@label(...)`, `@pending(reason)`, and hidden fields shared across scenarios in a file. Each scenario is automatically labelled `scenario`.

### Actions

Everything in `vela/kube` works as an action, unmocked: `#Apply`, `#Patch`, `#Read`, `#List`, `#Delete`. `vela/test` wraps the three that scenarios write all the time with top-level fields, and adds the actions the e2e suites keep writing by hand and the ones users reach for through `vela` every day. The actions that install what is under test are in [What a scenario installs](#what-a-scenario-installs).

| Action | Fields | Does | Same as |
| --- | --- | --- | --- |
| `#Apply` | `object` | Server-side applies the object | `kube.#Apply & {$params: value: object}`, `kubectl apply` |
| `#Patch` | `object`, `patch`, `type?` | Patches the object; `type` is `"merge"` (default), `"json"` or `"strategic"` | `kube.#Patch`, `kubectl patch` |
| `#Delete` | `object` | Deletes the object | `kube.#Delete`, `kubectl delete` |

Nothing an action creates needs deleting by hand: the runner removes it when the scenario (or, from a hook, the file) ends, pass or fail, and restores what it changed. `#Delete` is for deleting mid-scenario, which is then skipped at cleanup. See [Isolation and cleanup](#isolation-and-cleanup).

**Named for the CLI command.** Where `vela` has a command for it, an action is named `#<Noun><Verb>` after it, so `vela workflow suspend` is `test.#WorkflowSuspend` and `vela addon enable` is `test.#AddonEnable`, and its fields are the command's arguments and flags. Actions with no command of their own (`#UpdateComponent`, `#Label`) are named for what they do.

**Top-level fields, `$params` underneath.** `vela/test`'s actions take their fields at the top level, `test.#WorkflowSuspend & {app: "shop"}`, and mirror each into `$params`, which is what the provider reads. `$params` works too, since it is the same value: writing both is fine when they agree and a conflict when they do not, a typo is `field not allowed`, and an optional field is mirrored only when set. A spike ran both forms through the real hook runner, including a `kube` read whose namespace the runner fills into `$params`, with `$returns` chaining across them. `vela/kube` comes from the workflow engine and keeps `$params`; `test.#Apply`, `#Patch` and `#Delete` cover the calls scenarios make, so `$params` rarely appears in one.

Actions address things two ways:

- **By application**: `app` is an Application's name in the scenario's namespace (`namespace?` overrides it), or an `#App` handle (`app: _shop`), and `component` one of its components. These are the steps users think in. With a handle the name is written once, and a handle carries each of these actions ready-made (see [Building applications](#building-applications)).
- **By object**: `object` names any object the way `expect.resources` already names one: `apiVersion`, `kind`, `metadata.name`, and `metadata.namespace` defaulting to the scenario's namespace.

#### Changing an application

| Action | Fields | Does | Same as |
| --- | --- | --- | --- |
| `#UpdateComponent` | `app`, `component`, `properties` | Merges `properties` into that component, retrying on conflict | editing the app and `vela up`; a merge patch cannot reach one entry of `spec.components` |
| `#AddTrait`, `#RemoveTrait` | `app`, `component`, `trait: {type, properties?}` / `type` | Adds or replaces a trait by type, or removes it | editing the app |
| `#Label`, `#Annotate` | `object`, `labels`/`annotations` | Merge-patches metadata only; `null` removes a key | get, mutate, update, retry on conflict |
| `#Reconcile` | `object` | Stamps `app.oam.dev/requestreconcile` | `RequestReconcileNow` |
| `#Publish` | `object`, `version` | Sets `app.oam.dev/publishVersion` | `vela up --publish-version` |

#### Workflow control

| Action | Fields | Does | Same as |
| --- | --- | --- | --- |
| `#WorkflowSuspend` | `app` | Suspends the running workflow | `vela workflow suspend` |
| `#WorkflowResume` | `app`, `step?` | Resumes the workflow, or one suspended step | `vela workflow resume` |
| `#WorkflowTerminate` | `app` | Terminates the workflow | `vela workflow terminate` |
| `#WorkflowRestart` | `app` | Restarts the workflow; `$returns` marks the run it replaced, for `#BeHealthy`'s `after` | `vela workflow restart` |
| `#WorkflowRollback` | `app`, `revision?` | Without `revision`, back to the last successful revision; with one, to that revision | `vela workflow rollback`; `vela up --revision` |

#### Outside the application, and setup

A `webhook` or `notification` step, or a definition that calls out with `http`, needs something to receive the call before a test can prove it was made.

| Action | Fields | Does |
| --- | --- | --- |
| `#Sink` | `name` | Starts an HTTP receiver in the scenario's namespace and returns its in-cluster `url`, to pass to the Application under test; `#Requests` reads what it received |
| `#Seed`, `#InstallCRDs` | as today | As today; usable as steps too |

### Checks

| Check | Fields | Passes when | Gomega |
| --- | --- | --- | --- |
| `#Eventually` | `actual`, `should` or `shouldNot`, `timeout?`, `polling?`, `reconcile?` | A read of `actual` matches before `timeout` | `Eventually(actual).WithTimeout(t).WithPolling(p).Should(m)` |
| `#Consistently` | `actual`, `should` or `shouldNot`, `duration?`, `polling?`, `reconcile?` | Every read of `actual` matches for `duration` | `Consistently(actual).WithTimeout(d).Should(m)` |
| `#Expect` | `actual`, `should` or `shouldNot` | One read of `actual` matches | `Expect(actual).To(m)` |

A check returns the last value it read as `$returns`, so a later step can use it: `test.#Patch & {object: found.$returns[0], ...}`. "Wait until it matches, then check it stays that way", which garbage-collect and `apply-once` scenarios need, is an `#Eventually` followed by a `#Consistently`, as in Go.

`test.#Healthy & {app, timeout?, after?}` is the check nearly every scenario makes: `#Eventually` of the Application with `#BeHealthy`. A handle carries it as `app.#Healthy`.

`#Expect` reads once, so it is for what is already settled: the outcome of an action (a refusal), or a state an earlier `#Eventually` reached. Anything the controller still has to do is an `#Eventually`.

#### What a check reads

| `actual` | Fields | Reads | Same as |
| --- | --- | --- | --- |
| `#Object` | `apiVersion`, `kind`, `metadata: {name, namespace?}`, as the object writes them, so `test.#Object & _app` works | The object, or nothing when it is not there | komega's `Object` |
| `#ObjectList` | `apiVersion`, `kind`, `namespace?`, `labels?` | Its items, as a list | komega's `ObjectList` |
| `#Resources` | `app`, `component?`, `kind?`, `apiVersion?` | The resources the app (or component) owns, of that kind if given, as a list | `.expect.yaml` entries; `List` then filter by label |
| `#Resolution` | `app`, `component` | `{module, apiVersion, name, version, revision}` of the definition the component rendered from: its module and API line, its `spec.version`, and the DefinitionRevision the app's current revision recorded | reading the definition's labels, then the ApplicationRevision's snapshot, by hand |
| `#DefinitionRevisions` | `name`, `type?` | The definition's revisions as a list of `{name, version, revision}`; `#DefApply` returns the same for what it applied | listing DefinitionRevisions by label |
| `#Pods` | `app`, `component?` | The component's pods, as a list | `kubectl get pods` |
| `#HTTP` | `app`, `component`, `port?`, `path`, `method?`, `body?` | `{status, body, headers}` of a request to the component's Service, through the API server's service proxy | `vela port-forward` then `curl` |
| `#Logs` | `app`, `component?`, `container?` | The component's pod logs, as one string | `vela logs` |
| `#Exec` | `app`, `component?`, `container?`, `command` | `{stdout, stderr, exitCode}` of the command in one of the component's pods; it runs again on each read | `vela exec` |
| `#Requests` | `sink` | What a `#Sink` has received, as a list of `{method, path, headers, body}` | |
| Any action | as the action | Runs the action on each read; matched with `#Succeed` or `#MatchError` | `Expect(k8sClient.Create(...)).To(...)` |
| A plain value | | Itself, usually computed from earlier steps' `$returns`; only with `#Expect` | `Expect(x)` on a Go variable |

An action as `actual` runs only when the check reads it, on every read, as Gomega calls the function it is given. `#Eventually & {actual: test.#Apply & {...}, should: test.#Succeed}` retries an apply a webhook is not ready for yet.

What an application owns comes from its ResourceTracker, as `vela status --tree` reads it, so a resource in another namespace or cluster is found too. The runner keeps the last list it read there and reads each resource on it again, so after the Application is deleted `#Resources` is what of it still exists: `should: []` for "all gone", `should: [_]` for "garbage-collect kept one".

`#Pods`, `#HTTP`, `#Logs` and `#Exec` reach the component's pods and Services through the API server, so a scenario needs no port-forward, ingress or exposed port.

#### Matchers

`should` and `shouldNot` take either a CUE value, matched by the unit tier's matcher unchanged (subset by default, `f?: _|_` for absent, a list without `...` fixes the length, `@exact()`, `@not()`, `@contains()`, and constraints such as `>=2` or `=~"^Ready"`), or a named matcher:

| Matcher | Matches | Gomega |
| --- | --- | --- |
| `#Succeed` | The action ran without error | `Succeed()` |
| `#MatchError & {message}` | The action failed with a message matching `message` | `MatchError(...)` |
| `#Exist` | The object is there; `shouldNot: test.#Exist` for gone | |
| `#BeEmpty` | An empty list or string | `BeEmpty()` |
| `#HaveLen & {n}` | Length matches `n`, a number or a constraint such as `>=1` | `HaveLen(n)` |
| `#HaveEach & {match}` | Every element matches | `HaveEach(m)` |
| `#And & {all}`, `#Or & {any}` | All, or any, of a list of matchers | `And(...)`, `Or(...)` |
| `#BeHealthy & {after?}` | An Application whose status describes its current spec (`status.observedGeneration` equals `metadata.generation`), whose `status.status` is `running`, whose workflow has finished with every step and sub-step `succeeded`, and whose services and traits are all healthy. With `after`, a `#WorkflowRestart`'s `$returns`, the run must also have started after that restart | `vela-go-definitions`' autoValidate |
| `#HaveCondition & {type, status?, reason?, message?}` | An object whose `status.conditions` has a matching entry; `status` defaults to `"True"` | reading `status.conditions` by hand |
| `#HaveStep & {name, phase, message?}` | An Application whose named workflow step (or sub-step) matches | reading `status.workflow.steps` by hand |
| `#HaveComponent & {name, healthy?, message?, details?}` | An Application whose component's service entry matches, including the `status.details` its definition reports | reading `status.services` by hand |
| `#BeReady & {restarts?}` | Pods that are all ready, with container restarts matching `restarts` (say `0`, or `<=1`) | |

**Stale status.** Right after a change, an Application still carries the status of what it ran before, healthy included. `#BeHealthy` refuses a status written for an older generation, which covers every spec change. A workflow restart changes no spec: it clears the workflow status and the next reconcile starts a new run. So `#WorkflowRestart` returns the run it replaced, and `#BeHealthy & {after: restart.$returns}` passes only on a run that started later. Without either rule, "healthy after the change" passes before the change has been looked at.

One way of saying "looks like this" serves both tiers: a unit case's `expect` and a check's `should` are matched by the same code.

### Building applications

Writing an Application out in every scenario is noise, and varying one field of it per scenario is the common case. `vela/test` ships generic builders for any definition, with `type` always written by the author:

| Builder | Fields | Notes |
| --- | --- | --- |
| `#App` | `name`, `labels?`, `annotations?`, `components`, `policies`, `workflow?` | Components and policies keyed by name; `workflow` as the Application writes it |
| `#Component` | `type`, `properties`, `dependsOn?`, `traits` | Traits keyed by a label of the author's choosing |
| `#Trait`, `#Policy` | `type`, `properties`, `enabled` | `enabled: false` leaves it out |

Keys rather than lists are what make a base extendable: CUE cannot unify two lists of different lengths, so "the same app plus a trait" is impossible with lists. The builder turns the keyed form back into the lists the Application needs. Workflow steps stay a list, because their order matters and keyed fields would reorder (see [Order](#order-and-reusing-steps)).

An `#App` is also a **handle**: it carries ready-made actions and `actual`s that already know the app and component names, and take their own parameters at the top level.

| Handle | Is |
| --- | --- |
| `app.#Deploy`, `app.#Delete` | `test.#Apply` or `test.#Delete` of the built Application |
| `app.#Object` | `test.#Object` of the Application, for `#BeHealthy`, `#HaveStep` and `#HaveComponent` |
| `app.#Healthy` | `test.#Healthy` of the Application; takes `timeout` and `after` |
| `app.#Resources` | `#Resources` of the whole Application; `kind` and `apiVersion` narrow it |
| `app.#Restart`, `#Suspend`, `#Resume`, `#Terminate`, `#Rollback`, `#Reconcile`, `#Publish` | The workflow and application actions for this app, taking their own fields (`step`, `revision`, `version`) at the top level |
| `app.components.<name>.#Resources`, `#Pods`, `#HTTP`, `#Logs`, `#Exec`, `#Resolution` | The `actual`, scoped to that component |
| `app.components.<name>.#Update` | `#UpdateComponent` for that component |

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
		serves:  test.#Eventually & {actual: _app.components.web.#HTTP & {path: "/healthz"}, should: status: 200}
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
		deploy:  test.#Apply & {object: _loadCopy}
		healthy: test.#Healthy & {app: "shop"}
	}
}
```

The limits are CUE's: files must sit in the test file's directory or below (`../` is refused), and each file holds one YAML document (a multi-document file fails with `streaming not implemented`; split it and use a glob). Plain `cue eval` cannot evaluate these files in any case, since `vela/*` packages exist only inside `vela` (see [Checking without a cluster](#checking-without-a-cluster)).

**When the scenario runs, with `#Load`.** `test.#Load & {file | glob}` reads multi-document files and returns `objects`, for a later step to apply or copy with `#Override`. `test.#ApplyFiles & {glob}` applies everything matched, cleaned up with the scenario. Use these for multi-document files, or for YAML generated before the run.

### Checking without a cluster

`vela def test --e2e --dry-run` evaluates every scenario and prints the steps each would run, in order, with their parameters, touching no cluster. It catches type errors, conflicting overrides, missing files, misspelled components and groups whose order cannot be trusted. It is also the only way to evaluate a scenario outside a run: files import `vela/kube` and `vela/test`, which plain `cue` reports as `builtin package "vela/kube" undefined`, because CUE reserves import paths without a dot for its standard library and no module can supply one.

A step runs as the runner's identity unless it sets `as: {user: "alice", groups: ["team-a"]}` or `as: serviceAccount: "team-a/deployer"`, which impersonates that identity for every call the step makes, including an action read as a check's `actual`. It is a field, not an attribute, because CUE never checks attributes: a misspelled `@as(usr="bob")` would run the step as the runner, and a permissions test would pass for the wrong reason. For the same reason the runner refuses any attribute it does not know, on a scenario, step or hook. That is how a scenario checks definition permissions and restrictions (KEP-2.26): the same `test.#Apply` succeeds as one team and fails with `#MatchError` as another.

#### Defaults and reconciling

| Field | Default | Flag | Gomega |
| --- | --- | --- | --- |
| `#Eventually`'s `timeout` | 2m | `--default-eventually-timeout` | `SetDefaultEventuallyTimeout` |
| `#Eventually`'s `polling` | 1s | `--default-eventually-polling-interval` | `SetDefaultEventuallyPollingInterval` |
| `#Consistently`'s `duration` | 10s | `--default-consistently-duration` | `SetDefaultConsistentlyDuration` |
| `#Consistently`'s `polling` | 1s | `--default-consistently-polling-interval` | `SetDefaultConsistentlyPollingInterval` |

Gomega's own defaults (1s, 10ms, 100ms) suit code in the same process; a controller reconciling on a cluster needs these, which is what KubeVela's Go suites set too.

`reconcile: true` on `#Eventually` or `#Consistently` requests reconciles of the object while polling, only once the controller has left it unchanged for a quiet period, as `test/e2e-framework`'s `reconcileRequester` does: a request that lands mid-reconcile makes that reconcile's status write conflict and loses its progress. This cuts the wait for a step backoff or a resync without fighting the controller. It is off by default, so a scenario proves the controller gets there by itself unless the author says otherwise. It has no Gomega counterpart, since it is about the controller, not the poll.

### What a scenario installs

Each kind of artefact is installed, upgraded and removed by the actions named for its CLI commands, through the same code those commands run, so a scenario tests what a user would get, not a test-only path. A source is either a **path** in the working tree, relative to the test file, or a **released** version. An install returns once the CLI would: whether the artefact is ready is a check, like anything else.

| Artefact | Actions | CLI | Source fields |
| --- | --- | --- | --- |
| CUE definitions | `#DefApply`, `#DefDel` | `vela def apply`, `vela def del` | `paths`; applying again is the upgrade |
| defkit module | `#DefApplyModule` | `vela def apply-module` | `path`, or `module: "github.com/acme/defs@v1.2.0"`; `prefix?`, `types?`. Applying again is the upgrade; the CLI has no delete, so removal is the scenario's cleanup |
| Addon | `#AddonPush`, `#AddonEnable`, `#AddonUpgrade`, `#AddonDisable`, `#AddonRegistryAdd` | `vela addon push`, `enable`, `upgrade`, `disable`, `registry add` | `path`, or `name`, `version` and `registry`; `parameter?`, `instance?` (KEP-2.22), `clusters?` |
| Module | `#ModulePublish`, `#ModuleDeploy`, `#ModuleRegistryAdd` | `vela module publish`, `deploy`, `registry add` | Publish: `path`, `registry?`, `version?`, `force?`. Deploy: `module`, `registry?`, `version?`, `clusters?`, `clusterSelector?`, `allowEmpty?` |
| CueX package | `#PackagePush`, then `#Apply` of the `Package` | `vela cuex package push`, then applying the `Package` (KEP-2.25) | `path`, `registry` |

`#AddonUpgrade` takes `to` with the same source fields, so the most useful compatibility test an addon can have is two lines: enable the released version, upgrade `to: path: "."`. The same action with an older `to` is a downgrade test; with the same source and a new `parameter` it changes the addon's parameters. A module upgrades by changing `version` on its component with `#UpdateComponent`, which is how a user upgrades one.

#### Registries

Addons, modules and packages all reach the cluster through a registry, so a scenario starts one of its own rather than needing one to exist. `test.#Registry` is a step, usually a `@before` hook, that runs a registry in the scenario's namespace and registers it with `vela` under `name`, as `vela addon registry add` and `vela module registry add` would. Every push and install in the file then names that registry, and nothing leaves the cluster.

| Field | Is |
| --- | --- |
| `name` | What steps refer to it by (`registry: "e2e"`), and its name in `vela`'s registry config |
| `type` | `"oci"` (default) or `"helm"`: an OCI distribution registry, or ChartMuseum |
| `for?` | Which registry configs it is added to: `addon`, `module`, `package`; all by default |
| `$returns` | `url`, the in-cluster endpoint stored in the config, e.g. `http://e2e.<ns>.svc:5000` |

| Action | CLI | Does |
| --- | --- | --- |
| `#AddonPush` | `vela addon push` | Packages an addon `path` and pushes it to `registry`, at the version in its `metadata.yaml` or `version?` |
| `#ModulePublish` | `vela module publish` | As before, to `registry` |
| `#PackagePush` | `vela cuex package push` | As before, to `registry` |

Released versions come from the same place: `#AddonPush & {from: {registry: "kubevela", name: "fluxcd", version: "2.3.0"}}` copies a published addon into the scenario's registry first, so an upgrade test is a scenario-local pair of versions and does not depend on the catalog being reachable or unchanged.

```cue
registry: test.#Registry & {name: "e2e"} @before()

"aws-s3 upgrades from its released version": test.#Scenario & {
	steps: {
		released: test.#AddonPush & {from: {registry: "kubevela", name: "aws-s3", version: "1.4.0"}, registry: "e2e"}
		current:  test.#AddonPush & {path: ".", registry: "e2e"}

		enable: test.#AddonEnable & {name: "aws-s3", version: "1.4.0", registry: "e2e"}
		ready: test.#Eventually & {actual: enable.$returns.application, should: test.#BeHealthy}

		upgrade:  test.#AddonUpgrade & {name: "aws-s3", to: {version: current.$returns.version, registry: "e2e"}}
		upgraded: test.#Eventually & {actual: enable.$returns.application, should: test.#BeHealthy}
	}
}
```

Installing from a `path` is the shortcut (no registry, as `vela addon enable ./dir` is); pushing first is the test that the packaged addon, its chart and the registry's index say what the source does.

What this does not cover yet, on purpose:

- **Credentials.** The mock serves plain HTTP with no auth, which module registries allow only without credentials. Registries that need a token, and the Secrets carrying it, need TLS and a CA the controller trusts; they are open question 7.
- **Git registries** (`git`, `gitlab`, `gitee`). These would need a git server in the cluster; `path` covers what most of them are used for in a test.

`--e2e-registry <name>=<url>` swaps a mock for a real registry, so CI can point `e2e` at a k3d or cloud registry without editing the file.

#### What an addon or a module made

Both install through an Application of their own: enabling an addon creates `addon-<name>` in `vela-system`, and a component of type `module` renders an owned Application, `module-<name>` in `vela-system`. Scenarios reach them by handle, never by writing those names out:

| Handle | Is |
| --- | --- |
| `#AddonEnable`'s `$returns.application` | The addon's Application, as a `test.#Object` |
| `test.#Addon & {name, instance?}` | The same, with `.#Object`, `.#Healthy` and `.#Resources`, for an addon enabled elsewhere (a `@before` hook, another file) |
| `app.components.<name>.#Owned` | The Application that component renders, with `.#Object`, `.#Healthy` and `.#Resources`: a `module` component's, or an addon's module components |

```cue
_platform: test.#App & {
	name: "platform"
	components: s3: test.#Component & {type: "module", properties: {module: "s3", registry: "e2e"}}
}

"the s3 module installs its v1 line": test.#Scenario & {
	steps: {
		publish: test.#ModulePublish & {path: ".", registry: "e2e"}
		deploy:  _platform.#Deploy
		healthy: _platform.components.s3.#Owned.#Healthy
		defs: test.#Eventually & {
			actual: test.#ObjectList & {apiVersion: "core.oam.dev/v1beta1", kind: "ComponentDefinition",
				namespace: "vela-system", labels: {"definition.oam.dev/module": "s3", "definition.oam.dev/module-api-version": "v1"}}
			should: test.#HaveLen & {n: >=1}
		}
	}
}
```

`#ModuleDeploy` builds the same Application as `vela module deploy`; `_platform` writes it out, which is the same thing made explicit.

### Modules and API lines

Scenarios need nothing special to use module type references: an Application in a step says `type: bucket` (Form 1) or `type: s3/v1/bucket` (Form 3), and admission resolves it as it would for anyone. What ships today, and what a scenario checks of it:

| To check | Use |
| --- | --- |
| A Form 3 reference renders from the definition of that module and line | `#Eventually` on `#Resolution`, or on the rendered resources |
| A bare name that resolves to a module definition is refused, pointing at Form 3 | `#Expect` the apply, `should: test.#MatchError & {message: =~"Form 3"}` |
| A two-segment reference (`v1/bucket`) is refused | `#Expect` with `#MatchError`; it fails when parsed |
| An Application naming a module registry that is not configured is refused | `#Expect` with `#MatchError` |
| A module's definitions carry its module and API line labels | `#Eventually` on an `#ObjectList`, as above |
| A module's hub and runtime objects land where its placement says (#7516) | `#Resources` on the owned Application, with `cluster` once open question 3 is settled |

The line lifecycle KEP-2.20 still drafts adds rows when it lands, with no new steps: an upgrade that drops a line deprecates it (`#AddonUpgrade` or `#UpdateComponent`, then `#Eventually` on the deprecation condition and `#Consistently` on the existing Application), a new Application on a deprecated line is refused unless `app.oam.dev/allow-deprecated-definitions` lets it through, and a breaking change within a line is caught by the parameter schema check (KEP-2.27).

A scenario that must hold for every API line is a CUE comprehension, not a new feature:

```cue
for line in ["v1", "v2"] {
	"bucket \(line) provisions": test.#Scenario & {
		steps: {
			deploy: test.#Apply & {object: _app & {spec: components: [{name: "data", type: "s3/\(line)/bucket"}]}}
			ready:  test.#Eventually & {actual: test.#Object & _app, should: test.#BeHealthy}
		}
	}
}
```

The case name carries the line, so `--focus 'bucket v2'` runs one.

### Packages

The unit tier already tests a package's functions (`test.#PackageCall`) and lets a definition's unit cases import a local package (`vela def test --package`, KEP-2.25). Scenarios add the cluster half: the `Package` object, its runtime, and the controller compiling templates against it.

- `#PackagePush & {path: "."}` builds and pushes the project as `vela cuex package push` does; `test.#Apply` of the `Package` then installs it, as KEP-2.25 has a user do.
- Then any step can rely on it: apply a definition that imports `acme.com/naming@v2`, deploy an Application using it, and `#Eventually` on what it renders.
- The failure paths are ordinary steps: a range resolving to the expected `status.version`, a `Package` that is not `Ready` surfacing as the Application's error, an upgrade of a server runtime keeping the Application healthy (`#Consistently`).
- `vela cuex package test --e2e` runs a package project's `*_e2e_test.cue` files the same way; the scenarios push and install the project themselves, as in the [example](#a-package-installs-and-a-definition-importing-it-renders-in-the-controller).

### defkit modules

A defkit module is Go, but what it puts on the cluster is definitions, so its scenarios are the same CUE files, kept beside the Go sources. "Module" means two things in `vela`, and the action names keep them apart as the CLI does: `#DefApplyModule` is a defkit module (`vela def apply-module`), `#Module...` a module (`vela module`).

- `#DefApplyModule & {path: ".."}` from `components/web_e2e_test.cue` (or a `@before` hook doing it once for the file) installs the module rooted there from the working tree exactly as `vela def apply-module` would: generation, `--prefix`, `--types`, placement and parents first for inherited definitions.
- `vela def test --e2e ./` at a module root finds the scenario files under it as it does anywhere else; the module is installed by the steps that ask for it, never implicitly.
- Go-first teams run the same files from the module's own Go suite with `ginkgotest.DescribeScenarios`. `vela-go-definitions`' fixtures map one to one: the YAML Application onto `test.#Apply`, its autoValidate check onto an `#Eventually` with `#BeHealthy`, and each `.expect.yaml` entry onto an `#Eventually` on `#Resources`, or with `#HaveStep`. That is the port milestone 6 uses to prove this.

### The target cluster

Running against a real cluster is the one thing here that can hurt, so a real cluster is never implied: by default the run makes its own.

- `--e2e` runs on simulated clusters the runner makes and removes (`--simulated`, the default), on k3d (`--k3d`), or on a cluster named with `--context` or `--kubeconfig`. The current context alone is refused, since it is too often a real cluster.
- Before any scenario runs, the runner checks the target has the KubeVela CRDs and a ready vela-core, and prints the cluster's server URL, the vela-core version and the context name on the first line of output.
- `--e2e-allow-context=<regex>` (and the same in a config file) narrows which contexts are accepted at all, for CI and for teams that want `k3d-.*` only. `--e2e-replace` on a cluster the runner did not make is refused without it.

### Targets: e2e and acceptance

Two tiers, named for what they test, and named for where they run so nobody has to ask:

| Tier | Runs on | Tests |
| --- | --- | --- |
| **E2E** | Simulated clusters in Docker, with a container node | Everything KubeVela touches is real: the API server, Kubernetes' controllers, vela-core as its own ServiceAccount, its webhooks, cluster-gateway and a second cluster. Pods are simulated unless a scenario needs them to run; those run for real on the [container node](#the-container-node): registries, sinks, operators, the chart's own pods and hook Jobs, and anything a scenario probes with `#HTTP`, `#Logs` or `#Exec`. Every scenario belongs here first |
| **Acceptance** | k3d, or a cluster of your own | What only a real node does: liveness restarts, resource limits and OOM kills, scheduling across nodes, network policy, a range of Kubernetes versions. Small and deliberate, and a confidence run before a release rather than a gate on every change |

```mermaid
flowchart TB
  subgraph unit["Unit: vela def test, offline"]
    U1["render, status, health<br/>milliseconds a case"]
  end
  subgraph e2e["E2E: vela def test --e2e, simulated clusters in Docker"]
    E1["admission, rendering,<br/>controller state"]
    E2["upgrades, restarts,<br/>Helm stages"]
    E3["real pods on the<br/>container node"]
  end
  subgraph acc["Acceptance: --k3d or --context"]
    A1["liveness, OOM, limits,<br/>network policy, k8s versions"]
  end
  unit --> e2e --> acc
```

The same files run on both. A scenario's needs, not its directory, decide where it runs: `@requires(containers)` sends its pods to the container node on a simulated cluster, and to a real node on k3d; `@requires(node)` marks what only a real node can show, and keeps the scenario to Acceptance. A team may point Acceptance at its own cluster with `--context`; k3d is what is documented, run in CI and supported.

#### Simulated clusters, in Docker

Most scenarios need an API server, the Kubernetes controllers and vela-core, but never a running container. A **simulated cluster** is exactly that: a real kube-apiserver, etcd, controller-manager and scheduler, with a fake kubelet that moves pods through their lifecycle without starting anything. The prototype and every measurement here used [KWOK](https://kwok.sigs.k8s.io); the design needs only a real control plane with simulated nodes, so any tool that provides one fits.

```mermaid
flowchart LR
  subgraph net["one Docker network per lane"]
    subgraph sim["Simulated cluster container"]
      API["kube-apiserver"]
      ETCD["etcd"]
      KCM["controller-manager,<br/>scheduler"]
      FK["fake kubelet<br/>(simulated pods)"]
    end
    VC["vela-core<br/>(release image,<br/>chart's flags)"]
    SH["shards and<br/>webhook replicas"]
  end
  RUN["runner on the host"] -->|"admin client"| API
  API -->|"webhooks, by name,<br/>failurePolicy: Fail"| VC
  VC -->|"ServiceAccount token"| API
  SH --> API
```

`vela def test --e2e` runs it all in Docker, from published artefacts only, so a definition or addon author needs no Go toolchain and no KubeVela checkout:

1. Fetch the release's `vela-core` chart and `oamdev/vela-core` image, cached after the first run.
2. Start a simulated cluster in a container, on a Docker network of its own.
3. Render the chart and apply it, less the controller's Deployment, Service and hook Jobs; do what the hook Jobs would: apply the built-in definitions and set the webhooks to `failurePolicy: Fail`.
4. Start vela-core as a container on that network, with the flags the chart renders and the run's own laid over them. Webhooks point at the container by name, with a CA the runner makes; a shard whose settings change admission gets a webhook replica of its own, routed by label ([Admission per shard](api.md#admission-per-shard)).
5. Run the scenarios, then remove the containers and the network, pass or fail.

Which release runs, how upgrade scenarios fetch two, and how a suite is spread over clusters and controllers within a memory and CPU budget, is in the [API reference](api.md#running-scenarios) and [How a run is organised](api.md#how-a-run-is-organised).

A scenario says what it needs (`@requires(containers)`, `@requires(clusters: 2)`), and a target that cannot provide it skips the scenario by name and reason, never by a timeout.

Failure is scripted through the simulated pod lifecycle: pods whose image is on an `.invalid` host sit in `ImagePullBackOff`, so a scenario makes a component unhealthy the way it would on a real cluster, and the same file runs on both.


#### The container node

Some pods have to run: a registry a module is published to, a webhook sink, an operator a definition depends on, the chart's own controller and hook Jobs, a component that `#HTTP`, `#Logs` or `#Exec` reaches. On a simulated cluster they run on a **container node**: a second node in the cluster whose pods are Docker containers on the cluster's network, beside a CoreDNS and a kube-proxy of their own, so they find each other by Service name as they would on any cluster.

```mermaid
flowchart TB
  API["kube-apiserver (simulated cluster)"] -->|"pods selected by namespace<br/>or label: scheduled here"| CN
  subgraph CN["container node: one Docker network"]
    DNS["CoreDNS"]
    KP["kube-proxy<br/>(Service IPs)"]
    SQ["proxy<br/>(for the host and<br/>the API server)"]
    P1["registry pod"]
    P2["vela-core pod<br/>(Helm scenarios)"]
    P3["hook Job pod"]
    P4["a component's pod"]
  end
  CN -->|"status, readiness probes,<br/>exit codes"| API
  RUNNER["runner on the host"] -->|"HTTP_PROXY"| SQ
  API -->|"egress over a Unix socket:<br/>webhooks, Services, kubelet"| SQ
  P1 -.->|names| DNS
  P4 -.->|Service IPs| KP
```

| Part | Does |
| --- | --- |
| Scheduling | A mutating webhook sends pods matching the run's selectors (a namespace, a label, `@requires(containers)`) to the node; every other pod stays simulated |
| Pods | Pulls each image first (a failed pull is `ErrImagePull`, as a kubelet reports it), mounts Secrets, ConfigMaps (optional ones too), projected tokens and the downward API, runs init containers then containers, and reports status, readiness probes (exec and HTTP) and exit codes, so Jobs complete |
| Services | CoreDNS answers Service names; kube-proxy routes Service IPs and NodePorts |
| The host | A proxy on the network lets the runner reach Services by name |
| The API server | An egress selector sends the API server's cluster traffic (webhooks, aggregated APIs, the kubelet API for `logs`, `exec` and `port-forward`) through the same proxy, over a Unix socket, so a webhook served by a pod works as it does on any cluster |

It is a kubelet of our own, so it does what the suites need and no more: no liveness restarts, no resource limits, no network policy. Those are what Acceptance is for.

What the trials showed:

| Trial | Result |
| --- | --- |
| `test/e2e-definition-test`, unchanged Go specs on a simulated cluster | 70 of 70 passed, 33s |
| `test/e2e-source-test` | 64 of 64 passed, 154s |
| `test/e2e-multicluster-test`, hub and worker simulated clusters with cluster-gateway | 77 of 77 passed, the container node running the 8 that need real pods |
| 12 scenarios in 5 settings groups, Docker, at most 4 controllers | 12 passed in 1m0s |
| 3,034 generated scenarios on 22 controllers and 19 clusters, one 12-core laptop | 3,033 passed in 8m4s |
| The same on 8 clusters, settings that change admission on shards with webhook replicas | 3,035 passed in 10m5s |
| 630 scenarios on a public CI runner's 4 vCPU | All passed in 10m53s |
| Restart scenarios: five across a plain restart, one switching `AuthenticateApplication` on | All passed; each restart 3 to 4s |
| 5,040 generated scenarios, a free-CPU budget of 8.7 of 12 cores, back-pressure on | All passed in 19m17s |
| The CI-sized suite again | 657 passed in 9m5s |
| `test/e2e-config-upgrade-test`, controller swapped directly | 10 of 10 in 6m9s |
| The same, as a `#HelmScenario`: real Helm v3.6.3, every vela-system pod and hook Job on the container node | 10 of 10 in about 7.5m |

They also found three things the runner now does for itself: the chart's built-in definitions arrive through a hook Job, which on a simulated cluster completes without running, so the runner applies them; the simulator's default Service range holds 254 Services, so clusters start with a wider one; and every case cleans up as it goes, or a large suite fills the cluster.

Every one of kubevela's Go e2e suites then ran on simulated clusters, specs unchanged, with the container node for the pods that must run:

| Suite | Specs | Passed | What ran for real |
| --- | --- | --- | --- |
| e2e-definition-test | 70 | 70 | |
| e2e-source-test | 64 | 64 | |
| e2e-multicluster-test | 77 | 77 | cluster-gateway; CLI and rollback pods |
| e2e-config-test | 32 | 32 | Nacos |
| e2e-application-test | 54 | 54 | pods with bad images; exec readiness probes |
| e2e-module-test | 56 | 56 | an OCI registry |
| e2e-addon-test | 3 | 1 (1 failed, 1 pending) | Flux, terraform-controller, vela-workflow |
| e2e-helm-test | 70 | 70 | ChartMuseum, authenticated ChartMuseum, zot |
| e2e-addon-component-test | 35 | 35 | ChartMuseum |
| e2e-addon-module-test | 127 | 127 | `registry:2`, ChartMuseum; six controller restarts |
| e2e-config-upgrade-test | 10 | 10 | the 1.11.0 and branch charts, by Helm |
| `e2e/` (addon, registry, plugin, application, env, workload, addon-component) | 86 | 86 | a mock registry; the CLI's apps |
| **All** | **684** | **682 of the 683 run** | |

The one failure is in the test, not the harness or KubeVela: it re-enables `terraform-alibaba` without its arguments, which `enable` does not reuse, so the addon renders nothing and its Provider is collected. No suite needed a real cluster.

### KubeVela's own suites

Scenarios test what runs on KubeVela: definitions, addons, modules, packages, and the applications built from them. KubeVela itself (controllers, webhooks, CLI, sharding, multi-cluster) stays tested in Go, as today, by contributors who are Go developers and whose tests reach into internals no CUE API should expose. Its suites share the runner's harness rather than its API: the simulated clusters in Docker, the grouping by controller settings, and the budget.

So the scenario API stops where the Go suites' needs are KubeVela's own:

```mermaid
flowchart LR
  subgraph go["KubeVela's Go suites"]
    GS["specs, Gomega,<br/>internals"]
  end
  subgraph cue["Scenarios"]
    SC["*_e2e_test.cue"]
  end
  subgraph harness["Shared harness"]
    H1["Simulated clusters in Docker"]
    H2["container node"]
    H3["grouping by settings,<br/>budget, lanes"]
    H4["controller swaps:<br/>upgrade, restart, Helm"]
  end
  GS --> harness
  SC --> harness
```

| Need in the Go suites | Where it is met |
| --- | --- |
| A command's output: `dry-run`, `live-diff`, `show`, `status --tree`, a prompt answered `n` (~60 specs) | The Go suites, which test the CLI directly |
| A vanilla Helm release adopted or taken over behind vela's back | The Go suites, with the Helm SDK |
| The chart's own install, upgrade and rollback, hooks included (`e2e-config-upgrade-test`) | `test.#HelmScenario`; in Go, the same harness behind `VELA_E2E_CONTROLLER`, which a spec calls to restart the controller or switch a gate instead of calling Helm itself |
| Restarting the controller in the middle of a spec, to empty its caches; reading its log | The Go harness |
| Surviving a restart, or a setting changed across one | `test.#RestartScenario`, done once for every scenario that shares it |
| Gates and flags a spec needs | The scenario's `controller` field, and in Go a label (`Label("controller:EnableModuleComponent=false")`), both grouped by the runner instead of switching the controller mid-suite |
| Admission warnings | `$returns.warnings` on every write; `#HaveWarning{message}` |
| Deleting as users do (`vela delete --orphan`) | `#AppDelete & {app, orphan?}` |
| Multi-cluster: `multicluster` (77 specs), addon dependency clusters, module placement | Weighs on open question 3 |
| Registries with credentials, and registries failing | Weighs on open question 7 |

Upgrading KubeVela is both: the Go suites test the upgrade machinery, and `test.#UpgradeScenario` answers the platform team's question, whether what they built survives it. Restarts are the same: `test.#RestartScenario` asks whether it survives the controller losing its memory, or a gate switched on under it.

### Resources nothing operates

A definition that outputs a custom resource reports health from the resource's status, which its operator writes. The evaluation itself is the unit tier's job: `test.#ComponentStatus` with `observed: output: status` runs the controller's own health, message and details code with no cluster. What a scenario adds is the loop: the resource is created, its status changes, and the Application notices.

A scenario either installs the real operator (Acceptance, `@requires(containers)`), or stands in for it:

| Action | Fields | Does |
| --- | --- | --- |
| `#SetStatus` | `object`, `status` | Merge-patches the object's `status` subresource, as its operator would |

```cue
_app: test.#App & {
	name: "widgets"
	components: w: test.#Component & {type: "widget", properties: size: "large"}
}

_widget: _app.components.w.#Resources & {kind: "Widget"}

crd: test.#InstallCRDs & {paths: ["testdata/widget-crd.yaml"]} @before()

"a widget's health follows its operator's phase": test.#Scenario & {
	steps: {
		deploy: _app.#Deploy
		waiting: test.#Eventually & {
			actual: _app.#Object
			should: status: services: [{healthy: false, message: "waiting for the operator"}]
		}

		provisioning: test.#SetStatus & {object: _widget, status: phase: "Provisioning"}
		saysSo: test.#Eventually & {
			actual: _app.#Object
			should: status: services: [{healthy: false, message: "phase Provisioning"}]
			reconcile: true
		}

		ready: test.#SetStatus & {object: _widget, status: {phase: "Ready", endpoint: "w.example.com"}}
		healthy: test.#Eventually & {
			actual: _app.#Object
			should: test.#And & {all: [test.#BeHealthy, {status: services: [{details: endpoint: "w.example.com"}]}]}
			reconcile: true
		}

		degraded: test.#SetStatus & {object: _widget, status: phase: "Degraded"}
		noticed: test.#Eventually & {
			actual: _app.#Object
			should: status: services: [{healthy: false, message: "phase Degraded"}]
			reconcile: true
		}
	}
}
```

**Prompt the reconcile.** KubeVela polls health and does not watch an output's status. A spike on a simulated cluster, with the app re-synced every 30s, measured:

| Change | Noticed |
| --- | --- |
| A status change while the app is unhealthy | 1s at first, 19s later on, as the unhealthy requeue backs off |
| A status change once the app is healthy | 30s, the resync period (the chart's default is 5m) |
| The same, with `app.oam.dev/requestreconcile` stamped | at once |

So a check after `#SetStatus` takes `reconcile: true`; without it the scenario passes or times out depending on the controller's resync period, not on the definition.

**Only where nothing else writes it.** Standing in for an operator that is running fights it, and the scenario's result depends on who writes last. The runner cannot tell whether an operator is running, so it is the scenario's choice, and a scenario that installs the operator does not use `#SetStatus` on its resources.

### Isolation and cleanup

| Rule | Why |
| --- | --- |
| Each scenario gets a fresh namespace, `<scenario-slug>-<random>`, created with `CreateFreshNamespace`'s collision rules | Scenarios run in parallel and rerun without colliding |
| An object without a namespace is in the scenario's | As hooks and checks already behave |
| What steps create is deleted newest first when the scenario ends, pass or fail, then the namespace | The k3d 110-pod ceiling, and leftovers that fail the next run |
| Cluster-scoped objects, definitions, modules, addons and packages a scenario installs are removed the same way | They outlive a namespace |
| An object that existed before a step changed it (a cluster context Config, a shared ConfigMap) is snapshotted first and restored afterwards | A scenario must not leave the platform different from how it found it |
| Installing an artefact that is already on the target (another version of the addon, module or package) is refused unless the run passes `--e2e-replace`, in which case the previous version is reinstalled afterwards. On a cluster the runner did not make, `--e2e-replace` also needs `--e2e-allow-context` | A test run must not silently replace what a shared cluster depends on |
| `--keep` skips cleanup and prints what it left | Debugging a failure on the cluster |

Hooks work as they do in unit files: `@before`/`@after` around the file, `@beforeEach`/`@afterEach` around each scenario, unmocked, with the same cleanup rules. An addon most scenarios in a file need is enabled once in `@before`.

### Failure output

A failed wait reports what was last seen, not only that time ran out.

```
FAIL  web_e2e_test.cue:12  web runs and scales with the scaler trait
  step healthy (test.#Eventually), timed out after 2m0s
  actual: test.#Object Application shop-ab12c/shop, last read 1s ago
  should: test.#BeHealthy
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

# a team's own application scenarios: the same runner and flags, no definitions directory
vela test ./e2e

# check every scenario and print its steps; no cluster
vela def test --e2e --dry-run ./definitions

# how the run would be spread over clusters and controllers, then stop
vela def test --e2e --plan ./definitions

# E2E: simulated clusters in Docker, made and removed by the run, at the project's pinned release
vela def test --e2e ./definitions

# Acceptance: what only a real node shows, on k3d
vela def test --e2e --k3d --label-filter node ./definitions

# CI: the third of four matrix jobs, then the merged report
vela def test --e2e --shard 3/4 --json ./definitions > shard-3.json
vela def test --merge shard-*.json

# one scenario, by line; leave its objects and clusters on failure
vela def test --e2e --keep --focus-file web_e2e_test.cue:12 ./definitions

# an addon's scenarios, across the upgrade from the pinned release to the CLI's
vela def test --e2e ./addons/aws-s3

# the same, from an older release
vela def test --e2e --upgrade-from 1.10.4 ./addons/aws-s3

# a package project's scenarios, with the file's "e2e" registry swapped for a real one
vela cuex package test --e2e --e2e-registry e2e=http://registry.example.com:5000
```

#### In CI

A public GitHub runner has 4 vCPU and 16 GB, and the limits that matter are per job (6 hours) and per account
(20 concurrent jobs on the free plan), so a large suite is spread over a matrix rather than squeezed into one
job. `--shard i/N` plans the whole suite, then runs the i-th of N parts: whole lanes, balanced by their
measured cost, so an upgrade lane or a Helm lane is never split. Each job writes `--json`; a final job merges
them into one report.

```mermaid
flowchart LR
  P["plan: every lane<br/>with its cost"] --> S1["job 1: --shard 1/4"]
  P --> S2["job 2: --shard 2/4"]
  P --> S3["job 3: --shard 3/4<br/>(the Helm lane)"]
  P --> S4["job 4: --shard 4/4<br/>(addon-module, serial)"]
  S1 --> M["merge job:<br/>one report"]
  S2 --> M
  S3 --> M
  S4 --> M
```

`ginkgotest` gains `DescribeScenarios(path, opts...)` with `WithKubeconfig`, so a Go suite runs scenario files as specs, in parallel under `ginkgo -p`, beside its Go specs: `vela-go-definitions` runs its definitions' scenarios from its Go suite this way.

### Implementation sketch

| Piece | Where |
| --- | --- |
| `#Scenario` and the step functions | `pkg/definition/cuetest/schema.cue`, provider `test` |
| Scenario runner | `pkg/definition/cuetest`, beside the hook runner it reuses |
| Polling, reconcile requests, fresh namespaces, definition readiness | Moved out of `test/e2e-framework` into a package without Ginkgo or Gomega, so the `vela` binary can use them; `test/e2e-framework` becomes a thin Gomega wrapper over it |
| `vela/test` actions | Each mirrors its top-level fields into `$params` in `schema.cue`, written out per field (CUE cannot copy a struct's fields onto itself generically), and could be generated from the provider's Go parameter types |
| Addon enable, upgrade, disable, registry add | `pkg/addon`, as `vela addon` calls it |
| Module publish, deploy, registry add | `pkg/module` and the `vela module` code in `references/cli`, moved to a package the runner can call |
| `#DefApply`, `#DefDel`, `#DefApplyModule` | The `vela def apply`, `del` and `apply-module` code in `references/cli`, moved to a package the runner can call |
| `#PackagePush` | KEP-2.25's `vela cuex package push` code |
| `#Resolution`, `#DefinitionRevisions` | The definition the component rendered from, read through the same resolution admission uses (`pkg/appfile` `ResolveModuleType`), so scenarios do not depend on how names are derived; `version` and `revision` from the current ApplicationRevision's snapshot of its definitions |
| `#Addon`, `#Owned` | The addon's Application from `pkg/addon`'s naming; a component's owned Application from its rendered output among the parent's resources |
| `#UpdateComponent`, `#AddTrait`, `#RemoveTrait` | Read, edit the component by name, update, retry on conflict |
| Workflow control, `#WorkflowRollback` | The code behind `vela workflow` and `vela up --revision`, moved to a package the runner can call |
| `#Eventually`, `#Consistently`, `#Expect`, the matchers | The scenario runner, which walks steps itself. The hook walk cannot run checks: `cueutil.Iterate` visits children before parents, so a call inside a check's `actual` would run once, on its own, before the check |
| `#Resources` | The ResourceTracker read `vela status --tree` already does |
| `#Pods`, `#Logs`, `#Exec` | Pods found through the component's workloads, as `vela logs` and `vela exec` find them; the `log` and `exec` subresources |
| `#HTTP` | The API server's service proxy (`services/<name>:<port>/proxy`), the Service found among the component's resources |
| `#Sink`, `#Requests` | A small receiver image built from this repo, a Deployment and Service per sink, recorded requests read back through the service proxy |
| `#Registry` | A `registry:2` or ChartMuseum Deployment and Service per registry, entries added through the same code as `vela addon registry add` and `vela module registry add` and removed at cleanup; the runner reaches it through a port-forward (open question 15) |
| `#AddonPush` | `pkg/addon`'s `PushCmd`, with `from` pulling through the named registry first |
| `#Group`, the order check | Runner; whether a struct came from more than one literal is read from the value's expression (`Value.Expr`) |
| `#App`, `#Component`, `#Trait`, `#Policy`, handles, `#Merge`, `#Override` | Plain CUE in `schema.cue`; nothing in Go |
| `@embed` | The test loader builds each file's instance itself rather than through `CompileStringWithOptions` (which builds a rootless one, where embedding fails with `cannot embed files when not in a module`): cuex's imports, the file's directory as root, CUE's embed interpreter. About 30 lines in `pkg/definition/cuetest/load.go`; no `kubevela/pkg` change. `cue/load` is not an option: it cannot see cuex's packages |
| `#Load`, `#ApplyFiles` | Runner, reading files relative to the test file |
| `--dry-run` | The scenario loader and the step ordering, without the provider calls |
| `as` | A per-call impersonating client; the loader refuses attributes it does not know |
| `#Apply`, `#Patch`, `#Delete` | `vela/kube`'s calls, with top-level fields mirrored into `$params` like the other actions |
| `#BeHealthy`'s generation and `after` rules, `#HaveCondition`, `#Healthy` | Runner matchers; `#WorkflowRestart` records `status.workflow.startTime` before it restarts, and `after` requires a later one |
| Diagnostics | New, shared by the CLI and `ginkgotest` |
| Simulated clusters in Docker | A cluster container per lane on its own network, the chart rendered with Helm's SDK and applied less the controller and hooks, vela-core started from the release image with the chart's flags; shared with the Go suites' harness |
| Releases | The chart from the KubeVela chart repository and the image from the registry, cached; `--chart-repo` and `--image-registry` for mirrors |
| Grouping, placement, budget | Normalise each scenario's settings against the chart's, group, place on the version's main controller, a shard, or a cluster of its own, and schedule within the memory and CPU budget |
| `#UpgradeScenario` | Every `before`, one controller swap per cluster, every `after`; CRDs applied going forward, kept going back |
| `#RestartScenario` | The upgrade's two halves around a restart of the same version, with `restartWith` laid over the settings; on a cluster the runner did not install, `kubectl rollout restart`, or `helm upgrade` with changed values |
| `#HelmScenario` | Helm's SDK on a cluster of its own, every pod in the release's namespace on the container node; a stage waits as `--wait` does, then runs its `then` |
| Container node | A node registered on the simulated cluster, a scheduling webhook, CoreDNS, kube-proxy and a proxy on the lane's network; pods as containers, with volumes, probes and exit codes; the kubelet API for `logs`, `exec` and `port-forward`; an egress selector for the API server |
| `--shard`, `--merge` | Whole lanes split by measured cost; reports joined by scenario |

## Examples

The first three are what a team writes about its own applications, all from one file sharing one base, run with `vela test`; the rest test definitions, addons and packages, run with `vela def test --e2e`.

### An app deploys, serves, takes a bad image, and rolls back

```cue
@extern(embed)

package shop

import "vela/test"

_shop: test.#App & {
	name: "shop"
	components: web: test.#Component & {
		type: "webservice"
		properties: {image: *"ghcr.io/acme/shop:1.4.0" | string, ports: [{port: 8080, expose: true}]}
	}
}

"shop survives a bad release": test.#Scenario & {
	steps: {
		deploy:  _shop.#Deploy
		healthy: _shop.#Healthy
		serves:  test.#Eventually & {actual: _shop.components.web.#HTTP & {path: "/healthz"}, should: status: 200}
		started: test.#Eventually & {actual: _shop.components.web.#Logs, should: =~"listening on :8080"}

		release: _shop.components.web.#Update & {properties: image: "ghcr.io/acme/shop:1.5.0-missing"}
		broken:  test.#Eventually & {actual: _shop.#Object, should: test.#HaveComponent & {name: "web", healthy: false}}

		rollback: _shop.#Rollback & {revision: "shop-v1"}
		restored: test.#Eventually & {
			actual: _shop.components.web.#Resources & {kind: "Deployment"}
			should: [{spec: template: spec: containers: [{image: "ghcr.io/acme/shop:1.4.0"}]}]
		}
		ready:  test.#Eventually & {actual: _shop.components.web.#Pods, should: test.#BeReady}
		steady: test.#Consistently & {actual: _shop.components.web.#Pods, should: test.#BeReady & {restarts: 0}, duration: "20s"}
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
		hooks:   test.#Sink & {name: "hooks"}
		deploy:  _app.#Deploy
		waiting: test.#Eventually & {actual: _app.#Object, should: test.#HaveStep & {name: "approve", phase: "suspending"}}
		nothing: test.#Consistently & {actual: _app.#Resources, should: [], duration: "10s"}
		approve: _app.#Resume
		healthy: _app.#Healthy
		told: test.#Eventually & {
			actual: test.#Requests & {sink: "hooks"}
			should: [{method: "POST", body: =~"\"shop\""}] @contains()
		}
	}
}
```

### Policies, from the team's own YAML

The app's manifest already exists as `testdata/shop.yaml`. The scenarios load it once and copy it with a policy added; the same `#Override` would change its values.

```cue
_file: _ @embed(file="testdata/shop.yaml")
_once: (test.#Override & {in: _file, add: policies: once: {type: "apply-once", properties: enable: true}}).out
_web: test.#Resources & {app: "shop", component: "web", kind: "Deployment"}

"apply-once leaves a hand-scaled Deployment alone": test.#Scenario & {
	steps: {
		deploy:  test.#Apply & {object: _once}
		healthy: test.#Healthy & {app: "shop"}
		found:   test.#Eventually & {actual: _web, should: [_]}
		scale:   test.#Patch & {object: found.$returns[0], patch: spec: replicas: 3}
		kept:    test.#Consistently & {actual: _web, should: [{spec: replicas: 3}], duration: "30s", reconcile: true}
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
		delete:  _app.#Delete
		gone:    test.#Eventually & {actual: _app.#Resources & {kind: "Deployment"}, should: []}
		kept:    test.#Consistently & {actual: _app.#Resources & {kind: "PersistentVolumeClaim"}, should: [_], duration: "20s"}
	}
}
```

The Application's ResourceTracker goes with it, but the runner keeps what it last read there, so `#Resources` still knows what the app owned.

### An addon enables, serves its definitions, and disables cleanly

```cue
import "vela/test"

_fluxcd: test.#Addon & {name: "fluxcd"}

fluxcd: test.#AddonEnable & {path: "."} @before()

"the addon application runs": test.#Scenario & {
	steps: ready: _fluxcd.#Healthy & {timeout: "5m"}
}

"a helm component reconciles": test.#Scenario & {
	_app: {apiVersion: "core.oam.dev/v1beta1", kind: "Application", metadata: name: "podinfo"}
	steps: {
		deploy: test.#Apply & {object: _app & {spec: components: [{
			name: "podinfo", type: "helm"
			properties: {repoType: "helm", url: "https://stefanprodan.github.io/podinfo", chart: "podinfo", version: "6.7.0"}
		}]}}
		running: test.#Healthy & {app: "podinfo"}
		release: test.#Eventually & {
			actual: test.#Object & {apiVersion: "helm.toolkit.fluxcd.io/v2beta1", kind: "HelmRelease", metadata: name: "podinfo"}
			should: test.#HaveCondition & {type: "Ready"}
		}
	}
}

"disabling removes the definitions": test.#Scenario & {
	steps: {
		disable: test.#AddonDisable & {name: "fluxcd"}
		gone: test.#Eventually & {
			actual:    test.#Object & {apiVersion: "core.oam.dev/v1beta1", kind: "ComponentDefinition", metadata: {name: "helm", namespace: "vela-system"}}
			shouldNot: test.#Exist
		}
	}
} @label(destructive)
```

### Publish a version, restart a workflow, and check nothing else moves

```cue
_shopApp: test.#Object & _app

"publishVersion pins a revision": test.#Scenario & {
	steps: {
		deploy:  test.#Apply & {object: _app & {spec: components: [{name: "shop", type: "web", properties: image: "nginx:1.25"}]}}
		first:   test.#Eventually & {actual: _shopApp, should: status: status: "running"}
		publish: test.#Publish & {object: _app, version: "v2"}
		pinned:  test.#Eventually & {actual: _shopApp, should: status: latestRevision: name: "shop-v2"}
		restart: test.#WorkflowRestart & {app: "shop"}
		rerun:   test.#Healthy & {app: "shop", after: restart.$returns}
		stable:  test.#Consistently & {actual: _shopApp, should: status: latestRevision: name: "shop-v2", duration: "20s"}
	}
}
```

### Upgrade an addon from its release to the working tree, dropping API line v1

```cue
_data: {apiVersion: "core.oam.dev/v1beta1", kind: "Application", metadata: name: "data"}

"v1 keeps serving after the upgrade removes it": test.#Scenario & {
	steps: {
		released: test.#AddonEnable & {name: "aws-s3", version: "1.4.0"}
		deploy:   test.#Apply & {object: _data & {spec: components: [{name: "data", type: "aws-s3/v1/bucket"}]}}
		locked: test.#Eventually & {
			actual: test.#Resolution & {app: "data", component: "data"}
			should: {module: "aws-s3", apiVersion: "v1", name: "bucket"}
		}
		running: test.#Healthy & {app: "data"}

		upgrade: test.#AddonUpgrade & {name: "aws-s3", to: path: "."}
		deprecated: test.#Eventually & {
			actual: test.#Object & {apiVersion: "core.oam.dev/v1beta1", kind: "Addon", metadata: {name: "aws-s3", namespace: "vela-system"}}
			should: test.#HaveCondition & {type: "Deprecated", message: =~"api line v1"}
		}
		stillRuns: test.#Consistently & {actual: test.#Object & _data, should: status: status: "running", duration: "30s", reconcile: true}

		newOnV1: test.#Expect & {
			actual: test.#Apply & {object: {apiVersion: "core.oam.dev/v1beta1", kind: "Application",
				metadata: name: "late"
				spec: components: [{name: "late", type: "aws-s3/v1/bucket"}]}}
			should: test.#MatchError & {message: =~"deprecated"}
		}
	}
} @label(upgrade)
```

The Addon kind and its condition follow KEP-2.13 and KEP-2.20 as drafted; the scenario changes with them.

### A package installs, and a definition importing it renders in the controller

```cue
// naming/naming_e2e_test.cue, in the package project
naming: {
	push:    test.#PackagePush & {path: "."}
	install: test.#Apply & {object: {apiVersion: "cue.oam.dev/v1alpha1", kind: "Package", metadata: {name: "naming-v2", namespace: "vela-system"}, spec: source: {registry: "e2e", package: "naming", version: "^2.0.0"}}}
} @before()

"a component names its Service through the package": test.#Scenario & {
	steps: {
		ready: test.#Eventually & {
			actual: test.#Object & {apiVersion: "cue.oam.dev/v1alpha1", kind: "Package", metadata: {name: "naming-v2", namespace: "vela-system"}}
			should: test.#And & {all: [{status: version: =~"^2\\."}, test.#HaveCondition & {type: "Ready"}]}
		}
		definition: test.#DefApply & {paths: ["testdata/named-web.cue"]}
		deploy: test.#Apply & {object: _app & {spec: components: [{
			name: "shop", type: "named-web", properties: service: "Payments API"
		}]}}
		named: test.#Eventually & {
			actual: test.#Object & {apiVersion: "v1", kind: "Service", metadata: name: "payments-api"}
			should: test.#Exist
		}
	}
}
```

### A definition that imports a package moves to its next revision

The whole path a platform team ships: a package, a definition importing it, an addon whose trait the app uses, then a new revision of the definition picked up by a workflow restart. The app references `shop-web@v1` with `app.oam.dev/autoUpdate`, so any reconcile moves it to the newest `1.x`; the restart is the user's way of asking for one now.

```cue
// labels/labels.cue: the CueX package project (KEP-2.25), acme.com/labels
package labels

_managed: "app.kubernetes.io/managed-by": "kubevela"

#Labels: {
	app: string
	out: _managed & {"app.kubernetes.io/name": app}
}
```

```cue
// definitions/shop-web.cue
import "acme.com/labels@v1"

"shop-web": {
	type:        "component"
	description: "The shop's web tier."
	attributes: {
		version: "1.0.0"
		workload: definition: {apiVersion: "apps/v1", kind: "Deployment"}
	}
}
template: {
	output: {
		apiVersion: "apps/v1"
		kind:       "Deployment"
		metadata: labels: (labels.#Labels & {app: context.name}).out & {
			"shop.acme.io/definition-version": "1.0.0"
		}
		spec: {
			selector: matchLabels: "app.oam.dev/component": context.name
			template: {
				metadata: labels: "app.oam.dev/component": context.name
				spec: containers: [{name: "web", image: parameter.image}]
			}
		}
	}
	parameter: image: string
}
```

`testdata/shop-web-1.1.0.cue` is the same definition with `version: "1.1.0"`, the label to match, and a readiness probe.

```cue
// definitions/shop-web_e2e_test.cue
import "vela/test"

_labels: {
	apiVersion: "cue.oam.dev/v1alpha1"
	kind:       "Package"
	metadata: {name: "labels-v1", namespace: "vela-system"}
	spec: source: {registry: "e2e", package: "labels", version: "~1.0"}
}

_shop: test.#App & {
	name: "shop"
	annotations: "app.oam.dev/autoUpdate": "true"
	components: web: test.#Component & {
		type: "shop-web@v1"
		properties: image: "ghcr.io/acme/shop:1.4.0"
		traits: gateway: test.#Trait & {type: "shop-gateway", properties: host: "shop.example.com"}
	}
}

_deployment: _shop.components.web.#Resources & {kind: "Deployment"}

"shop-web moves to its new revision when the workflow restarts": test.#Scenario & {
	steps: {
		// The package the definitions import.
		push: test.#PackagePush & {path: "../labels"}
		install: test.#Apply & {object: _labels}
		packageReady: test.#Eventually & {actual: test.#Object & _labels, should: test.#HaveCondition & {type: "Ready"}}

		// The definition at 1.0.0.
		definitions: test.#DefApply & {paths: ["shop-web.cue"]}
		v100: test.#Eventually & {
			actual: test.#DefinitionRevisions & {name: "shop-web"}
			should: [{version: "1.0.0"}]
		}

		// The addon that ships the shop-gateway trait.
		addon: test.#AddonEnable & {path: "../addons/shop-platform"}
		addonHealthy: test.#Eventually & {actual: addon.$returns.application, should: test.#BeHealthy, timeout: "5m"}

		// The Application, rendered by 1.0.0.
		deploy: _shop.#Deploy
		healthy: _shop.#Healthy
		first: test.#Expect & {actual: _shop.#Object, should: status: latestRevision: name: "shop-v1"}
		renders100: test.#Expect & {
			actual: _deployment
			should: [{metadata: labels: {
				"shop.acme.io/definition-version": "1.0.0"
				"app.kubernetes.io/managed-by":    "kubevela"
			}}]
		}

		// A new revision of the definition.
		publish: test.#DefApply & {paths: ["testdata/shop-web-1.1.0.cue"]}
		v110: test.#Eventually & {
			actual: test.#DefinitionRevisions & {name: "shop-web"}
			should: [{version: "1.1.0"}] @contains()
		}

		// Restart the workflow, and wait for a healthy run that started after it.
		restart:  _shop.#Restart
		rerun:    _shop.#Healthy & {after: restart.$returns}
		revision: test.#Expect & {actual: _shop.#Object, should: status: latestRevision: name: "shop-v2"}

		// The new revision recorded 1.1.0, and what runs was rendered by it.
		recorded: test.#Expect & {actual: _shop.components.web.#Resolution, should: version: "1.1.0"}
		renders110: test.#Eventually & {
			actual: _deployment
			should: [{
				metadata: labels: "shop.acme.io/definition-version": "1.1.0"
				spec: template: spec: containers: [{name: "web", readinessProbe: httpGet: path: "/healthz"}]
			}]
		}
	}
}
```

Three things here are worth seeing. `rerun` passes `after`: right after the restart the old run's healthy status is still there, and without it `#BeHealthy` would pass on that. `recorded` reads `#Resolution`, which comes from the new ApplicationRevision's snapshot of the definitions, so the test proves which definition revision the controller used, not only what the Deployment looks like. And every wait for something the controller does (the `Package` going `Ready`, the definition controller minting the 1.1.0 revision) is a check, as `waitForDefinitionRevision` is in the Go suite; `v110` matches the version and never spells the revision's name.

### A team can use its own definitions and not another's (KEP-2.26)

```cue
"team-b cannot use team-a's definition": test.#Scenario & {
	steps: {
		allowed: test.#Apply & {
			object: _app & {spec: components: [{name: "a", type: "team-a-web"}]}
			as: {user: "ann", groups: ["team-a"]}
		}
		refused: test.#Expect & {
			actual: test.#Apply & {object: _app & {metadata: name: "b", spec: components: [{name: "b", type: "team-a-web"}]}}
			should: test.#MatchError & {message: =~"not permitted"}
			as: {user: "bob", groups: ["team-b"]}
		}
	}
}
```

### Porting a Go spec: two from `test/e2e-application-test`

Two real specs, written as scenarios to show what a definition or application author would write. KubeVela's own suites stay in Go; these are examples, not a migration. The first tests a definition, the second an application feature.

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
		patched: test.#Eventually & {
			actual: _busybox.components.busybox.#Resources & {kind: "Deployment"}
			should: [{spec: {
				replicas: 3
				template: {
					metadata: labels: {"pod-label-key": "pod-label-modified-value", "to-delete-label-key"?: _|_}
					spec: containers: [{}, {name: "busybox-sidecar", image: "busybox:1.34", command: ["sleep", "864000"]}]
				}
			}}]
			timeout: "60s"
		}
	}
}
```

Line for line it is the Go spec: `Eventually` with a 60-second timeout, `Should` a match. The outer closed list says the component owns exactly one Deployment and the inner one is the containers length check (the unit matcher fixes a list's length unless it ends in `...`). `"to-delete-label-key"?: _|_` says the label is gone, which is stricter than the Go spec: it only checked the label no longer held its old value. The namespace, its cleanup and the polling are the runner's.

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
		failed: test.#Eventually & {
			actual: _app.#Object
			should: test.#HaveStep & {name: "failing-database", phase: "failed"}
		}
		held: test.#Consistently & {
			actual:   _app.components."dependent-backend".#Resources
			should:   []
			duration: "10s"
		}
		notRunning: test.#Expect & {
			actual:    _app.#Object
			shouldNot: status: status: "running"
		}
	}
}
```

The sleep has no counterpart. The step only reaches `failed` after the workflow's retries (ten, with backoff), and that is the window in which `dependent-backend` could wrongly have started; once the step has failed the workflow stops. `held` keeps a short `#Consistently` as belt and braces, and `notRunning` is an `#Expect`, as in the Go spec, because the state is already settled.

#### What porting found

| In the Go spec | Effect | Fix, in Go and in the scenario |
| --- | --- | --- |
| `time.Sleep(30 * time.Second)` before polling | 30 seconds on every run, spent before anything has failed, so it proves nothing stayed blocked | Delete it; optionally a short `Consistently` after the failure |
| `if testApp.Status.Workflow != nil { ... }` around the step checks in the success and multiple-dependency specs | With no workflow status the checks are skipped and the spec passes | `Expect(testApp.Status.Workflow).ShouldNot(BeNil())` first; `#HaveStep` fails when the step is not there |
| Order checked by walking `status.workflow.steps` in list order | Tests the list's order, which may not be the order the steps ran in | Compare the steps' `firstExecuteTime` and `lastExecuteTime` |
| `Name: "busybox"` in a `Get` | Breaks if the definition names its Deployment differently | `#Resources` by component, from the ResourceTracker |
| Namespace setup, teardown and polling in every file | | The runner's |

The success spec ports whole, order check included, as `#Expect`s on plain values: an earlier check's `$returns` is the Application it last read, and comparing two of its steps' times is ordinary CUE (RFC 3339 times compare as strings).

```cue
import "vela/test"

_app: test.#App & {
	name: "app-component-depends-on-success"
	components: {
		database: test.#Component & {
			type: "webservice"
			properties: {image: "nginx:1.20", ports: [{port: 3306, expose: false}]}
		}
		backend: test.#Component & {
			type: "webservice"
			dependsOn: ["database"]
			properties: {image: "nginx:1.20", ports: [{port: 8080, expose: false}]}
		}
		frontend: test.#Component & {
			type: "webservice"
			dependsOn: ["backend"]
			properties: {image: "nginx:1.20", ports: [{port: 80, expose: true}]}
		}
	}
}

"dependsOn runs each component after the one it depends on": test.#Scenario & {
	steps: {
		deploy: _app.#Deploy
		healthy: test.#Eventually & {
			actual: _app.#Object
			should: test.#And & {all: [test.#BeHealthy, {status: services: [_, _, _]}]}
			timeout: "3m"
		}
		let s = {for st in healthy.$returns.status.workflow.steps {(st.name): st}}
		backendAfterDatabase: test.#Expect & {
			actual: s.database.lastExecuteTime <= s.backend.firstExecuteTime
			should: true
		}
		frontendAfterBackend: test.#Expect & {
			actual: s.backend.lastExecuteTime <= s.frontend.firstExecuteTime
			should: true
		}
	}
}
```

## Later: beyond tests

Two things here look useful outside tests, and are left for later on purpose.

**The actions, as general providers.** Most of them are what a workflow wants too: one Application suspending and resuming another around a migration, rolling one back when a canary check fails, a platform Application enabling its addons, a CI WorkflowRun publishing and deploying a module. Today that takes the `vela-cli` step, which runs any `vela` command in a Job as `kubevela-vela-core`. The actions start in `vela/test`, named and shaped so a later move to `vela/workflow`, `vela/addon`, `vela/module` and `vela/def` is a move, not a redesign: package for the CLI noun, function for the verb (`addon.#Enable`). That move needs its own KEP, because a workflow step must settle what a test does not:

- **Identity.** A step acting on another Application, or enabling an addon, must run as the Application's own service account and within KEP-2.26's definition permissions, with acting on another namespace granted explicitly. Running as the controller would make every app author a cluster admin.
- **Steps do not block.** A provider returns at once and a waiting step is retried, so waits stay with `depends-on-app`-style steps in workflows and with `#Eventually` in tests.
- **Steps run again.** A completed step can run a second time, so every action must be idempotent.
- **Both compilers.** Each package is registered with the controller's and with `vela`'s, or it compiles in one and fails in the other.

**Top-level fields as a provider convention.** The mirror `vela/test` uses (top-level fields, `$params` underneath, either accepted) could become the convention for every provider, `vela/kube` included, so `kube.#Apply & {value: ...}` works beside today's form; `test.#Apply`, `#Patch` and `#Delete` already wrap the three calls scenarios make. It is a schema change only, providers still read `$params`, but it touches the workflow engine's packages and every provider's CUE, so it waits until the form has proven itself in tests.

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
- **Moving targets.** KEP-2.13, 2.20 and 2.25 are drafts. The steps that depend on them (the line deprecation checks and the package actions) land only with them, and `#Resolution` hides where the lock is stored so a change there does not break scenarios.
- **Scope creep toward a general framework.** The step tables are the contract; additions need a recurring use in definition, addon or application testing. The runtime probes reach only an Application's own components, which keeps them from becoming a general cluster probe.
- **Probes, sinks and registries run things on the target.** `#Sink` and `#Registry` start pods, and `#HTTP` and `#Exec` need `services/proxy` and `pods/exec` rights. Air-gapped clusters need the sink and registry images mirrored (see open question 10).

## Milestones

| # | Delivers | Proven by |
| --- | --- | --- |
| 1 | This KEP agreed, open questions settled | Review |
| 2 | Polling, reconcile and namespace helpers moved out of `test/e2e-framework`, Go suites unchanged | Existing e2e suites green |
| 3 | Simulated clusters in Docker: releases fetched and cached, the chart applied, vela-core started from its image, `--plan`, grouping and the budget; `#Scenario`, `#Group` and the order check, hooks running checks, `#Apply`/`#Patch`/`#Delete`, `#Eventually`/`#Consistently`/`#Expect`/`#Healthy`, `#Object`/`#ObjectList`/`#Resources`, the Gomega-named matchers, `#BeHealthy` with its generation and `after` rules, `#HaveStep`/`#HaveComponent`/`#HaveCondition`, the scheduling attributes and the unknown-attribute check, `cluster?` on every step (local only), `#Label`/`#Annotate`/`#Reconcile`/`#Publish`, `@embed`, `#Load`/`#ApplyFiles`, target checks, cleanup, failure output, `--e2e`, `--dry-run` | Three specs from `test/e2e-test` written as scenarios and run on a simulated cluster; a scenario extending a base refused by `--dry-run` |
| 4 | `vela test`, typed builders per definition, `controller` settings, `#UpgradeScenario` with `versions` and `--upgrade-from`/`--upgrade-to`, `#RestartScenario` with `restartWith`, `--vela-version`; `#App`/`#Component`/`#Trait`/`#Policy` and handles, `#Merge`/`#Override`, `#UpdateComponent`/`#AddTrait`/`#RemoveTrait`, `#WorkflowSuspend`/`#WorkflowResume`/`#WorkflowTerminate`/`#WorkflowRestart`/`#WorkflowRollback`, `#Pods`/`#BeReady`/`#HTTP`/`#Logs`/`#Exec`, `#Sink`/`#Requests` | The three application examples above run on a simulated cluster, their runtime probes on k3d; an upgrade scenario from 1.11 to 1.12; a restart scenario switching a gate on |
| 5 | `#Succeed`/`#MatchError` on actions, `as`, snapshot and restore, `--e2e-replace`; definition and addon actions, with upgrade from a release to a path, and the `#Addon` handle | `test/e2e-addon-test/addon_readiness_test.go` ported; an addon upgraded from its catalog release to the working tree |
| 6 | `#DefApplyModule`, `ginkgotest.DescribeScenarios`, parallel runs, the container node, `#HelmScenario` with its `helm: version` pin, `--shard`/`--merge`, `--k3d`, CI jobs for both tiers | `vela-go-definitions`' `test/e2e` YAML suite ported to scenarios, run from its Go suite |
| 7 | `#Registry`, `#AddonPush`, `#ModulePublish`/`#ModuleDeploy`/`#ModuleRegistryAdd`, `#Owned`, `#Resolution`, `#DefinitionRevisions`, `--e2e-registry` | A module with two lines published from a path and deployed on k3d: Form 3 renders from its line, a bare name and a two-segment reference are refused, an unconfigured registry is refused; the deprecation checks follow KEP-2.20's line lifecycle |
| 8 | `#PackagePush`, `vela cuex package test --e2e` | With KEP-2.25: a library, a WebAssembly and a server package installed from a path and used by a definition |
| 9 | Docs: a page beside "Testing CUE Definitions", an end-user page on testing applications, and the defkit testing page's E2E section rewritten around scenarios | Docs review |

Milestone 8 follows KEP-2.25, and milestone 7's deprecation checks follow KEP-2.20's line lifecycle; everything else depends on nothing unshipped.

## Open questions

1. ~~`$params` everywhere, or sugar?~~ Settled: everything takes its fields at the top level. Actions mirror them into `$params`, which the provider reads and which still works; checks are the runner's and take `actual` and `should` as Gomega's sentence reads. `vela/kube` keeps `$params`; `test.#Apply`, `#Patch` and `#Delete` cover it in scenarios.
2. ~~Does `#AddonEnable` wait for the addon's Application?~~ Settled: it returns when `vela addon enable` would, and readiness is a check, `#Eventually` on its `$returns.application`, like anything else.
3. ~~Multi-cluster.~~ Settled: every step takes `cluster?` from the start, defaulting to the local cluster, and the first release refuses any other value. Turning it on later changes no schema; the multicluster suite already passes on the harness (77 of 77).
4. ~~One command or two?~~ Settled: one runner, two commands named for who runs them. Definition, addon and module authors run `vela def test --e2e`; a team testing its own applications runs `vela test` (question 11). Both take the same target, safety and run flags.
5. ~~KEP-2.11.~~ Settled: this KEP stands on its own and extends 2.11, which points here for the tier above unit cases.
6. ~~Which of KubeVela's own Go suites move?~~ Settled: none. They test KubeVela itself and stay in Go, sharing the runner's harness (simulated clusters in Docker, grouping, the budget); scenarios are for what runs on KubeVela.
7. ~~Registries with credentials.~~ Deferred: `#Registry` ships as plain HTTP with no auth. TLS, tokens and rotation come when someone needs to test them, as a follow-up rather than part of milestone 7.
8. ~~`--e2e-replace` on a shared cluster.~~ Settled: on a cluster the runner did not make, `--e2e-replace` is refused unless `--e2e-allow-context` is also set. Putting the previous version back is best effort, so replacing it has to be deliberate.
9. ~~A defkit builder for scenarios?~~ Deferred: decided after the `vela-go-definitions` port (milestone 6). Built only if CUE scenarios prove a barrier there.
10. ~~How `#HTTP` reaches a component.~~ Settled: through the API server's service proxy, plain HTTP only. A probe pod comes later, if a protocol needs one. `#Sink`'s receiver image comes through `--image-registry` like every other image, so an air-gapped cluster needs no new flag.
11. ~~Where application scenarios live.~~ Settled: `vela test <dir>` runs a folder of `*_e2e_test.cue` with the same runner and flags; no definitions directory needed.
12. ~~Typed builders generated from definitions.~~ Settled: the runner builds a closed builder per definition in memory as it loads them (`#Webservice` from its `parameter`, the same for a defkit module's output), and `vela def lsp` does the same for editors. No generated files, so nothing to place or keep in step.
13. ~~`#Override`'s error for a misspelled name.~~ Settled: CUE's `error()` builtin names it (`component wbe is not in the input`).
14. ~~Plain `cue` and editors.~~ Settled: not needed. One import path; `vela def lsp` and `--dry-run` are the tooling.
15. **Reaching the mock from the runner.** The controller reaches `#Registry` by its Service name; the runner, on the host, cannot resolve it, and must push to it and, for `#AddonEnable`, pull from it with the same URL the config stores. The plan is a port-forward the runner dials that host through, which works only if `pkg/addon`, `pkg/module` and the package code let the caller supply the HTTP transport. To be spiked before milestone 7 starts; nothing before it depends on the answer.
16. ~~Containers on a simulated cluster.~~ Settled: a container node runs the pods that must run, and every Go e2e suite passed on it (682 of the 683 specs run, the one failure a test defect). See [The container node](#the-container-node); Acceptance keeps what only a real node does.
17. **A first CI trial.** Every result so far is from one 12-core arm64 laptop. One or two of the heavy suites (addon-module, the Helm config upgrade) should run in a GitHub Actions job before `--shard` is sized: 4 vCPU, amd64, and a Docker that is not Docker Desktop. The container node's networking (the host gateway, the proxy's hosts file, the egress socket's path) was built on Docker Desktop and is the part most likely to differ.
18. ~~Which Helm a `#HelmScenario` runs.~~ Settled: a scenario pins it with `helm: version`, since its result can depend on it, and `--helm-version` overrides the pin for a run. With neither, the CLI's own Helm.

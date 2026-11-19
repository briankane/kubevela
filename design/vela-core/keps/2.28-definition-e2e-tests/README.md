> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.28: End-to-End Definition Tests

**Status:** Drafting (Not ready for consumption)
**Parent:** [vNext Roadmap](../README.md)
**Extends:** [KEP-2.11](../2.11-definition-testing/README.md) (definition testing)

`vela def test` proves what a definition renders, how it reports health, and what a workflow step does, all without KubeVela running. This KEP adds the tier above it: **scenarios**, written in the same CUE and kept in the same directory, that run definitions and addons on a real KubeVela and check what the controllers make of them. Apply an Application, wait until it is running, annotate it, ask for a reconcile, wait again, delete it, and check what it leaves behind.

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

## Goals

- **Scenarios in CUE, beside the definitions**, run by `vela def test`, sharing its matcher, hooks, labels, `@pending` and reporting.
- **The common e2e vocabulary as declarations**: apply, patch, label, annotate, delete, request a reconcile, restart a workflow, enable and disable an addon, wait for a match, wait for absence, hold a match for a while.
- **Polling by construction.** No step reads once and judges; every assertion against the cluster has a timeout.
- **Failure output that explains itself**: the last object seen, the paths that did not match, and for an Application its workflow steps, service health and recent events.
- **Safe to point at a cluster**: an explicit target, a namespace per scenario, cleanup by default.
- **Usable from Go**, through `ginkgotest`, so KubeVela's own suites can adopt it spec by spec.

## Non-goals

- **Replacing the unit tier.** Rendering and status logic is cheaper and more precise to test offline; a scenario that only checks a render belongs in a `*_test.cue` case.
- **Installing KubeVela.** The target cluster runs vela-core (and any addon dependencies) before the run; `_scripts/e2e-setup.sh` and `make e2e-setup-core` already do this.
- **Load, soak or chaos testing.**
- **A general Kubernetes test framework.** Chainsaw exists for that (see [Alternatives](#alternatives)). Scenarios know about Applications, definitions and addons, and that is what earns them a place in `vela`.
- **Replacing the Go suites wholesale.** Specs that drive the controller in ways a declaration cannot (fault injection, controller restarts, metrics) stay in Go.

## Proposal

### Where scenarios live

Scenario files end in `_e2e_test.cue`. The `_test.cue` ending keeps them out of the definition package, exactly as unit test files are kept out today; the `_e2e` part keeps them out of a plain `vela def test` run, which stays offline and fast.

```
definitions/
  web.cue
  web_test.cue         # unit: render, status          vela def test ./definitions
  web_e2e_test.cue     # e2e: scenarios on a cluster   vela def test --e2e --context k3d-dev ./definitions
addons/fluxcd/
  definitions/...
  fluxcd_test.cue      # unit: #AddonRender
  fluxcd_e2e_test.cue  # e2e: enable, reconcile, disable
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

		running: test.#WaitFor & {$params: object: _app & {status: {
			status: "running"
			services: [{healthy: true}]
		}}}

		scaled: test.#WaitFor & {$params: object: {
			apiVersion: "apps/v1", kind: "Deployment", metadata: name: "shop"
			status: readyReplicas: 2
		}}
	}
}
```

Steps are named fields, not a list, for the same reasons hooks are: a step's name appears in the report and the failure, CUE cannot unify two lists of different lengths so a shared `_base` scenario could not be extended, and the ordered-struct convention is already how hooks run in sequence.

The case's other fields follow the unit cases: `@label(...)`, `@pending(reason)`, and hidden fields shared across scenarios in a file. Each scenario is automatically labelled `scenario`.

### Steps

Everything in `vela/kube` works as a step, unmocked: `#Apply`, `#Patch`, `#Read`, `#List`, `#Delete`. `vela/test` adds the functions the e2e suites keep writing by hand.

| Step | `$params` | Does | Replaces |
| --- | --- | --- | --- |
| `#WaitFor` | `object`, `timeout?`, `reconcile?` | Polls until the named object exists and `object` subsumes it; returns it | `Eventually(...).Should(...)` |
| `#WaitGone` | `object`, `timeout?` | Polls until the named object is not found | `Eventually(... IsNotFound ...)` |
| `#Holds` | `object`, `for` | Fails if the object stops matching at any poll during `for` | `Consistently(...)` |
| `#Label`, `#Annotate` | `object`, `labels`/`annotations` | Merge-patches metadata only; `null` removes a key | get, mutate, update, retry on conflict |
| `#Reconcile` | `object` | Stamps `app.oam.dev/requestreconcile` | `RequestReconcileNow` |
| `#RestartWorkflow` | `object` | Sets `app.oam.dev/restart-workflow` | hand-written patch |
| `#Publish` | `object`, `version` | Sets `app.oam.dev/publishVersion` | hand-written patch |
| `#ApplyDefinitions` | `paths` | Applies definition files from the test's directory, waits until the controller has stamped each | `ApplyDefinition` |
| `#EnableAddon`, `#DisableAddon` | `path` or `name`, `parameter?`, `version?` | Enables an addon from a local directory (the one under test) or a registry, as `vela addon enable` does | the addon suite's setup |
| `#Seed`, `#InstallCRDs` | as today | As today; usable as steps too | |

An object is named the way `expect.resources` already names one: `apiVersion`, `kind`, `metadata.name`, and `metadata.namespace` defaulting to the scenario's namespace.

#### Matching

`#WaitFor` and `#Holds` use the unit tier's matcher, unchanged: subset by default, `f?: _|_` for absent, `@exact()`, `@not()`, `@contains()`, and CUE constraints such as `>=2` or `=~"^Ready"`. An author learns one way of saying "looks like this".

#### Waiting and reconciling

| Setting | Default | Flag |
| --- | --- | --- |
| Poll interval | 1s | `--e2e-interval` |
| `#WaitFor`/`#WaitGone` timeout | 2m | `--e2e-timeout`, or `timeout` on the step |
| `#Holds` window | 12s | `for` on the step |

`reconcile: true` on `#WaitFor` and `#Holds` requests reconciles of the object while polling, only once the controller has left it unchanged for a quiet period, as `test/e2e-framework`'s `reconcileRequester` does: a request that lands mid-reconcile makes that reconcile's status write conflict and loses its progress. This cuts the wait for a step backoff or a resync without fighting the controller. It is off by default, so a scenario proves the controller gets there by itself unless the author says otherwise.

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
| Cluster-scoped objects and addons a scenario enables are undone the same way | Definitions and addons outlive a namespace |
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

# scenarios only, against an explicit cluster, four at a time
vela def test --e2e --context k3d-dev -p 4 ./definitions

# one scenario, by line; leave its objects on failure
vela def test --e2e --context k3d-dev --keep ./definitions/web_e2e_test.cue:12
```

`ginkgotest` gains `DescribeScenarios(path, opts...)` with `WithKubeconfig`, so a Go suite runs scenario files as specs, in parallel under `ginkgo -p`, beside its Go specs. KubeVela's own suites can then move a spec at a time where the scenario reads better.

### Implementation sketch

| Piece | Where |
| --- | --- |
| `#Scenario` and the step functions | `pkg/definition/cuetest/schema.cue`, provider `test` |
| Scenario runner | `pkg/definition/cuetest`, beside the hook runner it reuses |
| Polling, reconcile requests, fresh namespaces, definition readiness | Moved out of `test/e2e-framework` into a package without Ginkgo or Gomega, so the `vela` binary can use them; `test/e2e-framework` becomes a thin Gomega wrapper over it |
| Addon enable and disable | `pkg/addon`, as `vela addon enable` calls it |
| Diagnostics | New, shared by the CLI and `ginkgotest` |

## Examples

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
			apiVersion: "helm.toolkit.fluxcd.io/v2", kind: "HelmRelease", metadata: name: "podinfo"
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

## Alternatives

| Option | For | Against |
| --- | --- | --- |
| **CUE scenarios in `vela def test` (proposed)** | One language and one matcher with the definitions and their unit tests; reuses hooks, labels, `@pending`, focus, JSON and `ginkgotest`; knows Applications, definitions and addons | KubeVela builds and maintains polling, cleanup and diagnostics |
| [Chainsaw](https://github.com/kyverno/chainsaw) YAML | Mature: apply, assert, wait, patch, script, timeouts, catch/finally diagnostics | A second language and matcher (JMESPath) beside CUE; no notion of a definition under test, an addon from a local path, or an Application's workflow in a failure |
| Keep Go only | Nothing to build | Definition and addon authors outside this repo get no e2e tier at all |

The proposal takes Chainsaw's model (a step is an action or a polling assertion with a timeout, diagnostics are collected on failure) and none of its syntax.

## Risks

- **Flakes look like the framework's fault.** Defaults (poll, never read once; quiet-period reconciles; a fresh namespace) carry the lessons of #7393, and the failure output says what was last seen, so a slow controller reads as slow rather than broken.
- **A destructive scenario on the wrong cluster.** Mitigated by the explicit target, the readiness check, the printed target line and `--e2e-allow-context`. Cluster-scoped and addon steps are the risky ones; `@label(destructive)` lets CI select or skip them.
- **Moving `test/e2e-framework` helpers** touches every Go suite. The move keeps the existing Gomega API as a wrapper, so specs do not change.
- **Scope creep toward a general framework.** The step table is the contract; additions need a recurring use in definition or addon testing.

## Milestones

| # | Delivers | Proven by |
| --- | --- | --- |
| 1 | This KEP agreed, open questions settled | Review |
| 2 | Polling, reconcile and namespace helpers moved out of `test/e2e-framework`, Go suites unchanged | Existing e2e suites green |
| 3 | `#Scenario`, kube steps, `#WaitFor`/`#WaitGone`/`#Holds`, `#Label`/`#Annotate`/`#Reconcile`/`#RestartWorkflow`/`#Publish`, target checks, cleanup, failure output, `--e2e` | Three specs from `test/e2e-test` ported and run on k3d |
| 4 | `#ApplyDefinitions`, `#EnableAddon`/`#DisableAddon` | `test/e2e-addon-test/addon_readiness_test.go` ported |
| 5 | `ginkgotest.DescribeScenarios`, parallel runs, a CI job on k3d | A suite mixing Go specs and scenarios |
| 6 | Docs: a page beside "Testing CUE Definitions" | Docs review |

## Open questions

1. **`$params` everywhere, or sugar?** Steps as provider calls make `$returns` chaining and hooks work unchanged, at the cost of `$params:` on every line. A step could instead accept its parameters at the top level (`test.#WaitFor & {object: ...}`), with the runner moving them. Readability versus one rule for every call.
2. **Does `#EnableAddon` wait for the addon's Application?** Explicit (`#EnableAddon` then `#WaitFor`) matches the rest of the design; implicit matches what every author will write next.
3. **Multi-cluster.** A `cluster` field on each step from the start, or later? The multicluster suite is the biggest Go suite that would benefit.
4. **One command or two?** `vela def test --e2e`, or a separate `vela def e2e`, given the target and safety flags apply only to scenarios.
5. **KEP-2.11.** Its draft predates the shipped `vela def test`; should this KEP fold into a refreshed 2.11 rather than stand beside it?
6. **Which of KubeVela's own Go suites move**, if any, once milestone 5 lands.

> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.42: GitOps Promotion Primitives

**Status:** Drafting (Not ready for consumption)
**Parent:** [vNext Roadmap](../README.md)

Three capabilities that GitOps-driven promotion needs and KubeVela does not provide.

| Capability | Question it answers | Shape |
|---|---|---|
| **Git write** | how does a workflow record a decision back into a repository | `WorkflowStepDefinition` over a CueX provider function |
| **Dependency check** | are this addon's declared dependencies deployed and healthy here | CueX function, workflow step, and admission |
| **Dependent check** | would this version break anything already depending on it here | same three surfaces |

**Deliberately primitives, not a pipeline.** How they are composed into a promotion flow,
which environments exist, who triggers a promotion and what the approval model is are all
platform concerns and out of scope. This KEP covers only the pieces KubeVela is missing.

## Motivation

Addons are published independently to a registry and declare dependencies on one another:

```yaml
# metadata.yaml
name: aws-s3
version: 2.0.0
dependencies:
  - name: aws
    version: ">= 2.0.0, < 3.0.0"
```

`vela addon enable` resolves those dependencies itself and installs the latest satisfying
version from the registry. Any platform that owns installation ordering must bypass that,
rendering addons to Applications via `--dry-run` instead, because self-resolution means
not knowing what is deployed where.

Having bypassed it, three things become impossible:

- **Nothing can check the constraint.** `aws-s3` 2.0 needs `aws >= 2.0.0` deployed *and
  healthy* in the target environment. There is no supported way to ask.
- **Nothing can check the reverse.** The `aws` author cannot see the twelve addons
  depending on `aws`, so nobody can tell them that shipping 3.0 strands four of them.
  This is the check no developer can perform for themselves, which is why it has to be
  platform-side.
- **Nothing can write back to git.** A workflow can decide something and has no supported
  way to record it.

## Git Write

A workflow step that commits content to a repository. Useful well beyond addon promotion:
recording a rendered manifest, publishing status, propagating configuration.

### An Ordinary Workflow Step

Side effects in workflow steps are already the norm: `op.#Apply` applies resources,
`#HTTPDo` makes requests. A commit is no different, and the engine tracks step completion,
so a step that writes and succeeds is not re-evaluated.

```cue
// WorkflowStepDefinition: git-write
template: {
  parameter: {
    repo:      string
    branch:    *"main" | string
    path:      string
    content:   string
    message:   string
    secretRef: string
  }
  write: addongraph.#GitWrite & {$params: parameter}
}
```

```cue
#GitWrite: {
  #do: "git-write"
  #provider: "addon-graph"
  $params:  {repo: string, branch: string, path: string, content: string, message: string, secretRef: string}
  $returns: {commit: string, changed: bool}
}
```

**Keep the write and any wait in separate steps.** A template that both writes and holds
itself in `running` with `#ConditionalWait` recompiles on every reconcile, and
`Compiler.Resolve` calls each unresolved `#do` on every compile, so the write would re-fire
for as long as the wait persists. That is a decomposition mistake rather than a property of
git writes, but an easy one to make.

**Make the operation declarative.** "Ensure this path has this content" rather than
"append" or "commit". Steps are at-least-once across controller restart and retry, and
committing identical content is a no-op, so a declarative operation is idempotent without further work
and needs no deduplication machinery. `changed` in the return distinguishes a real commit
from a no-op without the caller having to diff.

**Open:** provider coverage (GitHub, GitLab, Bitbucket, generic git over SSH), whether
content is whole-file or a patch, branch versus pull-request mode, and whether the
provider should hold write access to production repositories at all or only open pull
requests for approval. Pull-request mode is the one case that genuinely does not complete
synchronously, and it would need a wait step against the PR's state rather than a different
write mechanism.

## Addon Graph Checks

Two questions, deliberately separate functions.

```cue
#CheckDependencies: {
  #do: "check-dependencies"
  #provider: "addon-graph"
  $params:  {addon: string, version: string}
  $returns: {satisfied: bool, message: string, unmet: [...{name: string, want: string, have: string}]}
}

#CheckDependents: {
  #do: "check-dependents"
  #provider: "addon-graph"
  $params:  {addon: string, version: string}
  $returns: {allowed: bool, message: string, blocking: [...{name: string, version: string, requires: string}]}
}
```

**Not merged into one `#CheckAddon`.** The semantics diverge (see below), a merged verdict
has to be demultiplexed in CUE, and the two run at different call sites. Share the layer
underneath instead: one graph resolution, called by both handlers.

### Wait Versus Fail

| Check | On violation | Why |
|---|---|---|
| dependencies | **wait** | Clears by itself when someone deploys the dependency |
| dependents | **fail** | Never clears without a human deciding to upgrade or retire the dependent |

That difference is why there are two functions rather than one, and it should be visible
in the step definitions: `#ConditionalWait` for the first, `#Fail` for the second.

`message` is what a developer reads when nothing is moving, so it must carry the actual
gap: `waiting: aws 1.9.2 installed, need >= 2.0.0`. The structured `unmet` and `blocking`
lists exist so a UI does not have to parse prose.

### Source of the Graph

The natural source is cluster state, not an external ledger. [KEP-2.13](../2.13-addons/README.md)'s
`Addon` CR records the installed version and its status records health; addon metadata
records dependencies. So a check evaluated **in the environment being deployed to** reads
local `Addon` CRs and needs nothing else.

That matters: it removes any need for a central record of what is deployed where, for this
purpose. A platform may still want one for visibility across environments, but the check
itself does not depend on it.

Constraint resolution happens server-side with a real semver library, against the range
declared in `metadata.yaml`. Constraints must not be duplicated into pipeline
configuration; generate any pipeline config from the artifact instead.

### Two Surfaces

| Surface | Role |
|---|---|
| **Admission on `Addon`** | Enforcement. Cannot be bypassed, applies to `kubectl apply` and GitOps alike. |
| **CueX function / workflow step** | Pre-flight. Lets a pipeline *wait* on an unmet dependency rather than fail, and check before committing anything. |

Both are wanted, and they are not redundant. Admission alone forces a pipeline to fail and
retry where waiting is the correct behaviour. A workflow step alone is advisory and
bypassable.

If [KEP-2.23](../2.23-plugins/README.md) lands, the admission surface is an extension point
rather than bespoke webhook code, and organisations can extend the checks with their own
rules.

### Finding: Fail-Closed Is Not Enough

`ExternalProviderFn.Call` returns an error on transport failure, which `Resolve` wraps as
`NewFunctionCallError` and surfaces as a **step failure**. That is correct for the
dependent check and wrong for the dependency check, where the intent is to keep waiting and
a failed step is not waiting.

So the provider must answer `satisfied: false` with a message for every condition it can
evaluate, and genuine unreachability needs handling at the step level rather than being
allowed to terminate the run. "Fail closed" is not a sufficient statement of intent; the
two failure modes land differently.

## Delivery

A Go service serving all three functions, so the read path gets a cache and the git
credentials live somewhere other than vela-core. A controller only becomes necessary if
pull-request mode is built, since that is the one operation that does not complete within
a step.

It is also exactly the shape [KEP-2.23](../2.23-plugins/README.md) calls a plugin with a
runtime: it serves CueX functions, runs a workload, and offers a package. If that lands,
this becomes a `Plugin` and inherits activation, budget, circuit breaking and failure
policy without reimplementing them.

## Deployment Findings

- **`--list-watch-external-cue-package` defaults to `false`.** Without it the compiler loads
  `Package` objects once at startup, so editing the provider's CUE templates needs a
  vela-core restart. Turn it on from the start for anything that will be iterated.
- **`DefaultClientInsecureSkipVerify` defaults to `true`** for the external provider client.
  A check that gates production deployment should be authenticated and verified.
- **External `Package` names collide with built-ins.** `LoadInternalPackages` and
  `GetProviders` key by package name with no collision check, and externals are appended
  after internals, so a `Package` named `kube` would replace the built-in provider
  cluster-wide.
- **External packages are not limited to `WorkflowStepDefinition`s.**
  `EnableExternalPackageForDefaultCompiler` defaults to `true`, so they load into the
  default compiler and are available wherever it is used. Worth verifying, since it is
  commonly assumed to be a limitation.
- **Import path.** `#ConditionalWait` lives in `builtin`
  (`workflow/pkg/providers/builtin/workspace.cue`), with a legacy copy under
  `providers/legacy/workspace` reachable as `vela/op`. Confirm which the target version
  resolves.
- **`publishVersion` and in-flight runs.** Updating `publishVersion` is understood to
  terminate the previous workflow run and start a fresh one, which would make a single
  long-lived Application unable to hold several versions at different stages
  simultaneously. Unverified, and load-bearing for anyone designing a promotion flow around
  Applications rather than around these primitives. Also unverified: whether
  Application-embedded suspends inherit the standalone engine's 24 hour timeout.

## Relationship to Other KEPs

| KEP | Relationship |
|---|---|
| [2.13 Declarative Addons](../2.13-addons/README.md) | Supplies the `Addon` CR the checks read, and is where the admission surface belongs. Its version pinning and `deletionPolicy` interact directly. |
| [2.20 Module & API Line Versioning](../2.20-module-versioning/README.md) | Owns the deprecation lifecycle a dependent-check failure pushes a team toward. The two should share vocabulary rather than each inventing one. |
| [2.22 Multi-Instance Addons](../2.22-multi-instance-addons/README.md) | Per-instance naming changes what the graph keys on. |
| [2.23 Plugin Extension Points](../2.23-plugins/README.md) | Would supply the admission extension point and the runtime tier this operator needs. Second worked example of a pod-backed plugin. |

## Open Questions

- **Are addon migrations cumulative or step-wise?** This determines whether skipping a
  version is safe, and it is currently implicit per author, which means the platform cannot
  reason about it. It needs to be declared in `metadata.yaml` before any gate can enforce
  anything about skips.
- **Health, not just presence.** "Deployed and healthy" needs a definition. The `Addon` CR
  has a phase; whether that is sufficient, and what happens during an upgrade, is open.
- **Multi-cluster.** With `deployTo.runtimeCluster: true` an addon lands in managed
  clusters, so a check must cover every cluster in scope rather than only the hub. That
  reintroduces the cross-cluster read problem unless the check runs where the addon lands.
- **Visibility.** Developer-led promotion only works if developers can see what is deployed
  where and what is blocking them. If the answer requires reading YAML across several
  repositories they will promote blind. This is the usually underestimated cost, and it may
  be the deciding factor between building on these primitives and adopting something
  off the shelf.
- **Credential scoping for git writes.** Per repository, and whether the controller should
  hold write access to production at all rather than opening pull requests.

## Verified Versus Asserted

**Verified by reading code.** That `Compiler.Resolve` calls each unresolved `#do` on every
compile, which is what makes a write-shaped provider function unsafe; that
`ExternalProviderFn.Call` surfaces transport failure as an error rather than a value; that
`EnableExternalPackageWatchForDefaultCompiler` defaults to `false` and
`EnableExternalPackageForDefaultCompiler` to `true`; that `DefaultClientInsecureSkipVerify`
defaults to `true`; that external package names can collide with built-in providers; that
`#ConditionalWait` exists in `workflow/pkg/providers/builtin` with a legacy copy under
`providers/legacy/workspace`.

**Asserted, not verified.** That the workflow engine does not re-evaluate a step once it
has succeeded is asserted from the engine's model, not confirmed against the code, and the
git-write design depends on it. The `publishVersion` termination behaviour and the 24 hour suspend timeout are both from
working notes and unconfirmed. Semver range behaviour is assumed to match whichever library
is chosen and has not been checked against the constraint syntax in existing
`metadata.yaml` files. That `Addon` status is a sufficient health signal for a gate has not
been checked against KEP-2.13's reconcile semantics.

# Design 07: Evidence

**Companion to:** [KEP-2.32](../README.md)

> **TL;DR**
> - The prototype is tested in layers, cheapest first, each with a check that it would fail (sabotage, mutation).
> - Every claim in the KEP has a test or a cluster run behind it. Every bug a layer found got a failing test at the lowest layer that could see it, then the fix.
> - The record below is what ran, on what, and what it found, including what it found in KubeVela and in other repos.

## Layers

```mermaid
flowchart TB
    U["Unit: schema, reader, engine, SDKs<br/>shipped ports, round trips"] --> C["Corpus: every legacy definition in the workspace<br/>+ generated definitions, all five SDKs"]
    C --> M["Mutation: every field of every converted crate,<br/>the checks must notice"]
    M --> G["Generated crates and edges"]
    G --> E["KubeVela's own e2e suites,<br/>fixtures swapped for converted crates"]
    E --> L["Lifecycle: upgrades and rollbacks<br/>across languages"]
    L --> H["Hub and spoke"]
    H --> A["Catalog addons on a cluster, both ways"]
    A --> F["feature/next: every 1.13 feature with v2 Definitions"]
```

## Definitions

| Test | Covers | Result |
| --- | --- | --- |
| Shipped ports | 79 hand ports against their shipped `_test.cue` suites, generated in five SDKs | 395 of 395 |
| Shipped conversion | all 91 shipped definitions through FromLegacy, then their shipped suites | 91 of 91 |
| `TestCuetestSuitesConverted` | cuetest's own suites on converted definitions | 5 named, expected differences |
| `TestCorpusPublishesAsBefore` | every legacy definition here (374), original and converted rendered with sampled parameters, all five SDKs | 215 render the same in every language; the rest broken as shipped, named |
| `TestGeneratedPublishAsBefore` | 81 snippets, seeded and grammar generators | 1,959 definitions, 9,795 publishes |
| Code round trip | 105 shipped + 6 generated | 111 of 111 decompile back to the same code |
| Triggers and actions | all 32 shipped | convert, compile to the same fields, decompile with no raw CUE in all five |
| Mapping guards | every marked field forward and back; every role field marked | pass; checked to fail on an unmarked field |

The corpus and generated tests are gated (`VELA_DEFINITION_CORPUS_TESTS=1`) and run by a path-filtered workflow with all five toolchains required.

## Crates

| # | Layer | Result | Found |
| --- | --- | --- | --- |
| 1 | Mutation: every field of every converted crate dropped, edited, reordered | 7,966 mutations over 25 crates, none unseen | the checks compared too little (switched-off lines) |
| 2 | Generated trees: lines on and off, placement at three levels, `hub/`, CUE and YAML members | 3,000 tree documents; 329 crates through all five SDKs and back | 13 bugs in the reader, documents and SDKs |
| 3 | Edges: keywords in every SDK, big ints, floats, nulls, unicode, long names | all five | ints past 2^53 became floats; TypeScript BigInt; Kotlin `Long.MIN_VALUE`; `true`/`null` as names |
| 4 | e2e suites, Go crate.json | crate 56/56, addon-crate 132/132 | Form 1 didn't see v2 Definitions; header labels dropped; v2 members missing from ApplicationRevisions |
| 5 | Every language | 56/56 each for TS, Python, Kotlin, Rust | none |
| 6 | Lifecycle, versions from different sources (1.0.0 a tree, 1.1.0 Go, 1.2.0 TypeScript, rollback onto the tree) | 132/132 and 56/56 at two offsets | none |
| 7 | Hub and spoke through cluster-gateway | placement 20/20, addon scenarios 13/13, for tree, Go and Rust | a spoke lacking the install namespace (now the namespaces tier) |

## Addons

| Run | Result |
| --- | --- |
| Offline render oracle | 85 of 92 catalog addons render offline; the 7 others are broken as shipped |
| Read, write back, render | 85 of 85 the same, 278 definitions converted |
| Five SDKs | 85 of 85, 0 raw parts |
| Parameter samples | 115 samples, all the same |
| On k3d, original then written back, hub and spoke | 0 differences for every addon below |

| Addon | Applied | On the spoke | Owned | Uses | Differences |
| --- | --- | --- | --- | --- | --- |
| fluxcd | 66 | 33 | 10 | 1 | 0 |
| cert-manager | 6 | 3 | 0 | 0 | 0 |
| kruise-rollout (schemas) | 4 | 2 | 5 | 1 | 0 |
| terraform | 2 | 0 | 0 | 0 | 0 |
| terraform-aws (66 terraform definitions) | 0 | 0 | 69 | 0 | 0 |
| vela-prism | 10 | 0 | 0 | 0 | 0 |
| o11y-definitions (role clash kept legacy) | 0 | 0 | 13 | 0 | 0 |

The cluster found three things the offline layers couldn't: a written-back addon shipping v2 Definitions wouldn't enable; a v2 trait's `podDisruptive` was ignored on a fresh render; and a terraform schematic converted to a Definition with no schematic (the offline check converted both sides the same way, so it looked equal).

## Functions

`acme-web` and `hello-kit` on k3d: the crate installs the Package, Deployment and Service on the hub and the greeter Definition; an Application using it renders a ConfigMap holding the server pod's answer. Every SDK's server answers a real CueX call in a test.

## 1.13 features (feature/next)

| Feature | v2 path | Checked by |
| --- | --- | --- |
| Compositions | `#Component` `type: composition`, `#apply`/`#read`/`#delete` | engine and composition tests |
| Operations | idempotent steps; v2 steps revisioned and pinned; Form 3 template names | resolver, StepDefinitions, Operation template tests |
| Triggers and actions | two roles, stored as Definitions, pinned by revision | apptrigger tests, 32 shipped |
| Plane requirements | header field on components and traits | appfile |
| Application and Operation templates | crate members | crate reader, all five SDKs |
| Access rules | v2 checked as its role's legacy kind; `Repeatable` reads the header | webhook, access controller, views |
| CueX confinement | v2 confined as legacy, naming the Definition | providers test |
| Component dispatch | the dispatched status program | componenthealth, Component controller |
| vela/platform, definitions view, `vela def get` | list and show v2 | each package's tests |
| Policies and sources | converted into the revision | util, v2definition controller, appfile, webhook |

The last full run over those packages: 96 passing. The failures left are not from this work: gen_sdk's "append apis" fails at the base too, and two admission time-budget tests fail only under load.

## Found elsewhere

Bugs the prototype's tests found that are not its own, each confirmed against the original:

| Where | What |
| --- | --- |
| feature/next, compositions | the judge put `context:` before the health policy, so a policy importing a package never compiled |
| feature/next, v2 engine | a status program that failed to compile was read as healthy |
| kubevela/pkg `cue/upgrade` | `list.Concat` shadowed inside a field named `list` (grafana-dashboard, import-grafana-dashboard); list addition through a hidden field missed (samples java-war); exponential in nesting depth |
| vela-go-definitions | five steps read a field set in a sibling `if`, which CUE never resolves (defkit writes each `SetIf` as its own `if`) |
| CUE v0.14.1 | a comprehension declared before the field it reads evaluates to `[]` (fixed in v0.18.0) |
| cuex | provider calls held in a `let` are never resolved |
| vela-core chart | Packages installed after start aren't seen with the watch off (now reloaded on apply) |
| catalog | 9 experimental addons on API fields KubeVela dropped; 5 addons broken as shipped |

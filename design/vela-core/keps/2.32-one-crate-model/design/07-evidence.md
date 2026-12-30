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

<!-- code-links:begin -->
## Tests

Each layer above, as the tests that run it, at [`9f07bb87b`](https://github.com/briankane/kubevela/commit/9f07bb87b8686375a51a3d599b77296b7137b946). `make test-definition-corpus` runs the gated corpus; [`Definition-Corpus`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/.github/workflows/definition-corpus.yml) runs it in CI with all five toolchains.

### Definitions

| Covers | Test |
| --- | --- |
| Shipped ports | [`TestShippedPorts`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/shipped_test.go#L65) |
| cuetest suites converted | [`TestCuetestSuitesConverted`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/cuetest_converted_test.go#L48) |
| Corpus (gated) | [`TestCorpusPublishesAsBefore`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/corpus_test.go#L76) |
| Generated (gated) | [`TestGeneratedPublishAsBefore`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/generated_test.go#L37) |
| Code round trip | [`TestDecompiledDefinitionsRoundTrip`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/decompile_test.go#L76) |
| Mapping forward and back | [`TestMappingRoundTrip`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/mapping_test.go#L33) |
| Every role field mapped | [`TestEveryRoleFieldIsMapped`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/mapping_test.go#L77) |
| Shipped triggers and actions | [`TestShippedTriggersAndActionsAsDefinitions`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/apptrigger/v2_definitions_test.go#L71) |
| Big numbers stay numbers | [`TestAFloatIsWrittenAsOne`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/numbers_test.go#L29) |

### Crates

| Covers | Test |
| --- | --- |
| Mutation | [`TestCrateChecksCatchMutations`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/mutation_test.go#L295) |
| Generated trees | [`TestGeneratedCratesPublish`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/generated_test.go#L79) |
| Ported crates | [`TestPortedCratesPublish`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/trees_test.go#L212) |
| Every language | [`TestCrateInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/crates_test.go#L514) |
| Placement partitions | [`TestRenderApplication_HubMarkerPartitionsWithoutARequest`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate/service/render_placement_test.go#L131) |
| Live line conditions | [`TestTheLiveConditionFollowsTheCluster`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate/service/live_condition_test.go#L135) |
| Templates install with the line | [`TestTemplatesInstallWithTheLinesDefinitions`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate/service/render_templates_test.go#L29) |
| e2e: crates | [`test/e2e-crate-test/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/test/e2e-crate-test) |
| e2e: addon crates | [`test/e2e-addon-crate-test/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/test/e2e-addon-crate-test) |

### Addons and functions

| Covers | Test |
| --- | --- |
| Catalog addons, every language | [`TestCatalogAddonsInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/addons_test.go#L286) |
| Addons carrying crates | [`TestAddonWithCratesInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/addon_crates_test.go#L32) |
| Functions, every language | [`TestCrateFunctionsInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/functions_test.go#L80) |
| A crate calls its own package | [`TestCrateCallsItsOwnPackageInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/functions_test.go#L86) |
| Servers answer real calls | [`TestFunctionServersInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/serve_test.go#L123) |
| Packages reload | [`TestPackagesAppliedReloadsTheCompilers`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/cuex/packages_applied_test.go#L30) |
| Calls held in lets | [`TestCompleteResolvesACallHeldInALet`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/definition/lets_test.go#L39) |

### 1.13 features

| Covers | Test |
| --- | --- |
| Compositions | [`TestCompositionOfADefinition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/application/composition_v2_test.go#L39) |
| Operation steps pinned | [`TestAV2StepIsPinnedAndRuns`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/oam/operation/v2_steps_test.go#L40) |
| Operation template by reference | [`TestACrateTemplateIsFoundByItsReference`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/oam/operation/crate_template_test.go#L34) |
| Triggers and actions pinned | [`TestAV2TriggerOrActionIsPinnedByRevision`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/apptrigger/v2_definitions_test.go#L191) |
| Access, admission | [`TestAV2DefinitionIsHeldToTheSameAccess`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/webhook/core.oam.dev/v1beta1/application/validation_access_v2_test.go#L53) |
| Access, generated roles | [`TestV2DefinitionsAreGrantedAsTheirKind`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/access/generator_v2_test.go#L39) |
| Component dispatch health | [`TestAV2ComponentIsJudgedByItsSnippets`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1alpha1/component/health_v2_test.go#L34) |
| kstatus | [`TestAV2DefinitionsKStatusJudgesItsObjects`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/engine/kstatus_test.go#L72) |
| ApplicationRevision records | [`TestRevisionRecordsV2Definitions`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/application/revision_v2_test.go#L69) |
| Definitions view | [`TestAProjectSeesTheV2DefinitionsItMayUse`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/apiserver/views/views_v2_test.go#L35) |
| `vela/platform` | [`TestV2DefinitionsAreReadAsTheirKind`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/cuex/providers/platform/reader/reader_v2_test.go#L49) |
| `vela def get` | [`TestDefGetReadsV2Definitions`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli/def_get_v2_test.go#L37) |
| Policies and sources, controller | [`TestAV2PolicyOrSourceRunsAsItsXDefinition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/definitions/v2definition/converted_test.go#L47) |
| Policies and sources, read back | [`TestAV2PolicyOrSourceIsReadAsItsConvertedDefinition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/oam/util/v2_converted_test.go#L42) |
| Status rules may import (feature/next bug) | [`TestStatusRulesMayImport`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/composition/judge_test.go#L27) |

<!-- code-links:end -->

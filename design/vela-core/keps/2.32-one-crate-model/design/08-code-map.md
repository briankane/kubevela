# Design 08: Code Map

**Companion to:** [KEP-2.32](../README.md)

> **TL;DR**
> - The prototype is 23 commits on `spike/one-crate-model-next`, over the `feature/next` it was built on (1511 files changed, 250153 insertions(+), 167 deletions(-)).
> - Every link in this KEP is pinned to [`9f07bb87b`](https://github.com/briankane/kubevela/commit/9f07bb87b8686375a51a3d599b77296b7137b946), so line numbers hold.
> - Start with the reading order below; each design doc ends with the code for what it describes.

## Reading order

```mermaid
flowchart LR
    S["schema.cue<br/>markers.go"] --> R["read.go<br/>synth.go"]
    R --> C["v2definition controller<br/>revison.go"]
    C --> A["appfile: type_resolution.go<br/>template.go"]
    A --> AR["application: revision.go<br/>composition.go"]
    S --> L["legacy.go<br/>join.go"]
    L --> SDK["sdk/ ts/ python/<br/>kotlin/ rust/"]
    SDK --> D["crate/document.go<br/>parse.go"]
    D --> RN["crate/service/render.go<br/>decide.go"]
```

| Step | Read | For |
| --- | --- | --- |
| 1 | [`#Component`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schema.cue#L188) | What a definition is |
| 2 | [`slots`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/markers.go#L40), [`roleContext`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/markers.go#L102) | How the schema says what the runtime fills in |
| 3 | [`Synthesize`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go#L37) | What the runtime evaluates |
| 4 | [`Reconcile`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/definitions/v2definition/definition_controller.go#L53) | Revisions |
| 5 | [`ResolveType`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/type_resolution.go#L125), [`loadDefinition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/template.go#L270) | How an Application finds and loads one |
| 6 | [`FromLegacy`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/legacy.go#L81) | How the old form maps on |
| 7 | [`DecompileDefinition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/join.go#L150) | How code comes back |
| 8 | [`Crate.Line`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/builders_gen.go#L55), [`Main`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/functions.go#L138) | Writing a crate |
| 9 | [`Document`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate/document.go#L58), [`ParseCrate`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate/parse.go#L52) | What a crate is on the wire |
| 10 | [`RenderApplication`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate/service/render.go#L245), [`Decide`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate/decide.go#L94) | How it deploys |

## Running it

From the spike checkout, with the CLI built from it (`go build -o bin/vela ./references/cmd/cli`):

```bash
# A shipped step, unchanged, as Python and Rust
bin/vela def decompile vela-templates/definitions/internal/workflowstep/suspend.cue --lang python
bin/vela def decompile vela-templates/definitions/internal/workflowstep/suspend.cue --lang rust

# The acme-web crate: run its program, then describe and deploy the document it prints
cd pkg/definition/sdk/crates/acme-web
mkdir -p /tmp/acme-web
go run ./go > /tmp/acme-web/crate.json
PYTHONPATH=../../python python3 py/crate.py > /tmp/acme-web/crate.json   # the same crate, from Python
../../../../../bin/vela crate describe /tmp/acme-web
../../../../../bin/vela crate deploy /tmp/acme-web --dry-run              # needs a cluster to read
cd -

# A catalog addon as a program per language, and back
bin/vela crate decompile ../catalog/addons/fluxcd /tmp/fluxcd-code --lang go,python
(cd /tmp/fluxcd-code/py && PYTHONPATH=$OLDPWD/pkg/definition/sdk/python python3 addon.py) > /tmp/fluxcd.json
bin/vela crate addon /tmp/fluxcd.json /tmp/fluxcd-again                 # definitions/ comes back as v2 Definitions

# The test layers
go test ./pkg/definition/structured/ -run 'TestShippedPorts|TestDecompiledDefinitionsRoundTrip|TestMappingRoundTrip'
go test ./pkg/definition/sdk/crates/                                    # skips a language whose toolchain is missing
make test-definition-corpus                                             # the gated corpus, about twenty minutes
```

`vela crate describe` reads a crate directory offline; `deploy --dry-run` prints the Application but reads the hub's version first. A directory is a crate when it holds a `_crate.cue` or a `crate.json` ([`isCrateDir`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli/crate-describe.go#L170)).

## By area

| Area | Code | Files changed | What |
| --- | --- | --- | --- |
| API and CRDs | [`apis/definition.oam.dev/v2alpha1/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/apis/definition.oam.dev/v2alpha1), [`charts/vela-core/crds/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/charts/vela-core/crds) | 5 | The Definition kind; DefinitionRevision and Component fields |
| Schema, reader, synthesis, conversion | [`pkg/definition/structured/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured) | 133 | `vela/definition`, markers, FromLegacy, decompilers, generators for all five SDKs |
| Role engine | [`pkg/definition/structured/engine/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/engine) | 3 | Renders synthesized roles at runtime |
| Go SDK, and the folder every SDK and port sits in | [`pkg/definition/sdk/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk) | 1213 | Builders, roles, kinds, stdlib (generated), functions, crates |
| TypeScript SDK | [`pkg/definition/sdk/ts/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/ts) | 17 |  |
| Python SDK | [`pkg/definition/sdk/python/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/python) | 23 |  |
| Kotlin SDK | [`pkg/definition/sdk/kotlin/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/kotlin) | 18 |  |
| Rust SDK | [`pkg/definition/sdk/rust/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/rust) | 20 |  |
| Hand ports and generated ports | [`pkg/definition/sdk/ported/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/ported), [`pkg/definition/sdk/crates/ported/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/ported) | 1022 | The shipped definitions and crates in every SDK |
| Crates | [`pkg/crate/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate), [`pkg/crate/service/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/crate/service) | 27 | Documents, trees, decide, live conditions, render |
| Addons | [`pkg/addon/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/addon) | 7 | Inline crates, addon documents |
| Application controller | [`pkg/controller/core.oam.dev/v1beta1/application/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/application) | 11 | Revisions, compositions, dispatch, package reload |
| Definition controller | [`pkg/controller/core.oam.dev/v1beta1/core/definitions/v2definition/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/definitions/v2definition) | 3 | Revisions for v2 Definitions |
| Appfile | [`pkg/appfile/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile) | 20 | Resolution, templates, validation, plane needs |
| Operations | [`pkg/oam/operation/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/oam/operation) | 5 | Pins, repeatable steps, template references |
| Triggers | [`pkg/apptrigger/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/apptrigger) | 4 | v2 triggers and actions |
| Access | [`pkg/access/roles/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/access/roles), [`pkg/controller/access/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/access), [`pkg/webhook/core.oam.dev/v1beta1/application/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/webhook/core.oam.dev/v1beta1/application) | 8 | Roles, generator, admission |
| CueX | [`pkg/cue/cuex/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/cuex), [`pkg/cue/definition/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/definition) | 13 | Package reload, held lets, compilers |
| CLI | [`references/cli/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli) | 16 | `vela def` and `vela crate` commands |
| Shipped definitions | [`vela-templates/definitions/internal/component/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/vela-templates/definitions/internal/component), [`vela-templates/definitions/internal/source/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/vela-templates/definitions/internal/source) | 5 | `crate`, `crate-line`, `crate-line-installed` |

## Commits

| # | Commit | What |
| --- | --- | --- |
| 1 | [`aa0e57151`](https://github.com/briankane/kubevela/commit/aa0e57151ae05d581e095d2768a72729d6e4f341) | definitions, addons and packages as members of one crate |
| 2 | [`99193169e`](https://github.com/briankane/kubevela/commit/99193169e99d673c5974bbc0d09b44b73d2649a4) | line conditions are master's enabled, re-read live |
| 3 | [`d470fc7d7`](https://github.com/briankane/kubevela/commit/d470fc7d77db6d5a46b563a932030f53690a3067) | v2 definitions get their render scope and kstatus |
| 4 | [`d283f89fd`](https://github.com/briankane/kubevela/commit/d283f89fdf13dff23e9a4dd36fc363958c5b1ccf) | merge feature/next |
| 5 | [`e3db4a794`](https://github.com/briankane/kubevela/commit/e3db4a7940ac47ae7db143ad683d0f496f6929fc) | idempotent steps and plane requirements in v2 |
| 6 | [`f0f02af09`](https://github.com/briankane/kubevela/commit/f0f02af09ef603bf8f5693f11eb79032fb41b74c) | compositions as v2 components |
| 7 | [`9ab2501ab`](https://github.com/briankane/kubevela/commit/9ab2501ab193441e33f92cd73277157950c412a2) | triggers and actions as v2 roles |
| 8 | [`30b8fb229`](https://github.com/briankane/kubevela/commit/30b8fb229c0d680c721f5f812f0b907555cf7b5a) | a crate's triggers and actions read with their packages |
| 9 | [`3cfe13882`](https://github.com/briankane/kubevela/commit/3cfe13882776538531345c57126a437e02a333d6) | OperationTemplates and ApplicationTemplates as crate members |
| 10 | [`1013117e9`](https://github.com/briankane/kubevela/commit/1013117e90890dce0b461ed17d8532095a865955) | DefinitionRevisions for v2 Definitions |
| 11 | [`305df6c17`](https://github.com/briankane/kubevela/commit/305df6c17f7034bc341c390dc7b2e0cf3ae777d3) | Applications pin v2 definitions by revision |
| 12 | [`ed1ad46ff`](https://github.com/briankane/kubevela/commit/ed1ad46fffb7235e5de263f79cf3832cc598351c) | v2 Definitions held to the access rules |
| 13 | [`8ed1a81ca`](https://github.com/briankane/kubevela/commit/8ed1a81ca9717f4a25b644f0c589c1c26ca71d6e) | a project's definitions view lists v2 Definitions |
| 14 | [`ee41b295d`](https://github.com/briankane/kubevela/commit/ee41b295df2682be645395615fac0028bab3bc07) | dispatched v2 components carry their health program |
| 15 | [`9c12507ce`](https://github.com/briankane/kubevela/commit/9c12507ce0574792b3121b0df4e7832daa1369d8) | vela/platform reads v2 Definitions |
| 16 | [`324521b0b`](https://github.com/briankane/kubevela/commit/324521b0b21c9b3a5759726328ab22a60bd3a640) | a step type with no Definitions kind falls back as missing |
| 17 | [`372c6c258`](https://github.com/briankane/kubevela/commit/372c6c258cd044304087f619de7443903423883b) | vela def get reads v2 Definitions and their revisions |
| 18 | [`abecc8ba0`](https://github.com/briankane/kubevela/commit/abecc8ba0a35b81d4aaba09abd192b7fb74c850e) | generated Go kinds and stdlib as gofmt writes them |
| 19 | [`5edbf8439`](https://github.com/briankane/kubevela/commit/5edbf84397b214e4a6f9a68824ce658e0dccbfae) | an Operation names a crate template by its reference |
| 20 | [`2e5988c7b`](https://github.com/briankane/kubevela/commit/2e5988c7bf7f5a720e6bd5649ef50f3f35347ada) | v2 triggers and actions pinned by revision |
| 21 | [`d372400e7`](https://github.com/briankane/kubevela/commit/d372400e7de867e665546b8930d0ba3d9c12c42c) | v2 policies and sources run as the X-Definitions they convert to |
| 22 | [`578105e45`](https://github.com/briankane/kubevela/commit/578105e450994717f55682a9b4a767451116b7fe) | vela crate deploy and describe take a crate document directory |
| 23 | [`9f07bb87b`](https://github.com/briankane/kubevela/commit/9f07bb87b8686375a51a3d599b77296b7137b946) | dispatched v2 components carry health in the legacy snippets |

## Per design

| Design | Code section |
| --- | --- |
| Design 01: Schema and Authoring | [01-schema-and-authoring.md](01-schema-and-authoring.md#code) |
| Design 02: Definitions at Runtime | [02-definitions-at-runtime.md](02-definitions-at-runtime.md#code) |
| Design 03: Roles | [03-roles.md](03-roles.md#code) |
| Design 04: Crates and Lines | [04-crates-and-lines.md](04-crates-and-lines.md#code) |
| Design 05: Packages and Functions | [05-packages-and-functions.md](05-packages-and-functions.md#code) |
| Design 06: Conversion and Round Trips | [06-conversion.md](06-conversion.md#code) |
| Design 07: Evidence | [07-evidence.md](07-evidence.md#tests) |

## Related prototypes

| KEP | What 2.32 builds on | Where |
| --- | --- | --- |
| [KEP-2.15](../../2.15-operations/README.md) | Operations and OperationTemplates | `pkg/oam/operation/` |
| KEP-2.39 | Triggers and actions | `pkg/apptrigger/` |
| KEP-2.40 | Compositions | `pkg/composition/` |
| KEP-2.25 | CueX packages and external providers | `pkg/cue/cuex/` |
| [KEP-2.20](../../2.20-crate-versioning/README.md) | Crate lines and Form 3 names | `pkg/crate/`, `pkg/appfile/type_resolution.go` |
| [KEP-2.13](../../2.13-addons/README.md) | Addons and inline crates | `pkg/addon/` |
| [KEP-2.16](../../2.16-source-definition/README.md) | SourceDefinitions | `pkg/cue/cuex/compiler.go` |
| [KEP-2.30](../../2.30-kstatus-health/README.md) | kstatus health | `pkg/cue/definition/health/kstatus.go` |

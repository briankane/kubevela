# KEP-2.32: One Crate Model

**Status:** Drafting, prototyped
**Parent:** [vNext Roadmap](../README.md)
**Builds on:** [KEP-2.13](../2.13-addons/README.md) (addons), [KEP-2.15](../2.15-operations/README.md) (operations), [KEP-2.16](../2.16-source-definition/README.md) (sources), [KEP-2.20](../2.20-crate-versioning/README.md) (crates and API lines), KEP-2.25 (CueX packages), KEP-2.39 (triggers), KEP-2.40 (compositions), KEP-2.41 (DefinitionSchema)

Addons, CueX packages, X-Definitions and crates are one thing at different sizes: a versioned bundle of types, logic and resources that someone installs. Each grew its own format, its own authoring tool and its own installer. This KEP makes the **crate** the one unit of distribution, and everything else a **member** of one of its API lines, written against one schema per member kind, in any of six languages, through SDKs generated from those schemas.

Nothing changes for the people using a platform. An Application still names `type: acme-web/v1/web-service`; a definition still imports a package. What changes is what platform teams write, and how much of KubeVela they have to learn to write it.

![scaler, one trait in seven spellings](images/scaler-seven-spellings.png)

*One shipped trait as KubeVela has it today, written against the `vela/definition` schema, and generated in Go, TypeScript, Python, Kotlin and Rust. All seven install the same Definition and pass the trait's shipped tests.*

## Contents

| Document | Covers |
| --- | --- |
| This README | The model, goals, phases, the prototype at a glance, alternatives, open questions |
| [Design 01: Schema and authoring](design/01-schema-and-authoring.md) | The `vela/definition` schema, markers, slots, contexts, the definition document, the six languages, checks, origins |
| [Design 02: Definitions at runtime](design/02-definitions-at-runtime.md) | The `Definition` API, synthesis and conversion, revisions and pins, resolution, ApplicationRevisions, admission, access, confinement, health, the CLI and views |
| [Design 03: Roles](design/03-roles.md) | Each of the seven roles, compositions, triggers and actions, policies and sources, templates as members |
| [Design 04: Crates and lines](design/04-crates-and-lines.md) | The crate document, render tiers, the install component, bootstrap, line conditions and their lifecycle, placement, addons carrying crates |
| [Design 05: Packages and functions](design/05-packages-and-functions.md) | Package members, CueX functions served in any SDK, package reload, typed local bindings |
| [Design 06: Conversion and round trips](design/06-conversion.md) | Legacy definitions, crate trees and catalog addons to SDK code and back, and what "the same" means |
| [Design 07: Evidence](design/07-evidence.md) | Every test layer the prototype ran, its results, and the bugs it found in KubeVela and elsewhere |
| [Design 08: Code map](design/08-code-map.md) | Where the prototype's code is: a reading order, every area, every commit, pinned links |

## Mental Model

```
crate acme-web 1.4.0                     the unit: versioned, published, installed
├── requires: vela >=1.13, acme-net ^2
├── parameter                             what the installer sets; conditions read it
├── install component                     renders objects from the parameters
├── auxiliary resources                   crate-wide objects
├── line v1                               a stability contract (KEP-2.20)
│   ├── component  web-service            a Definition
│   ├── trait      scaler                 a Definition
│   ├── step       rollout                a Definition, revisioned, usable by Operations
│   ├── trigger    on-config-change       a Definition (KEP-2.39)
│   ├── package    naming                 types and actions (KEP-2.25)
│   ├── functions  hello                  a package served by the crate's own image
│   ├── operation template  pause         a member (KEP-2.15)
│   └── resources                         line-specific objects
└── line v2   enabled: <expression>       decided at install, then re-read live
    └── component  web-service
```

```mermaid
flowchart LR
    subgraph Author["Platform team writes"]
        direction TB
        CUE[CUE tree]
        GO[Go]
        TS[TypeScript]
        PY[Python]
        KT[Kotlin / Java]
        RS[Rust]
    end

    DOC[["crate document<br/>(one JSON shape)"]]
    READ{{"one Go reader<br/>FromJSON, Read, checks"}}

    CUE --> READ
    GO --> DOC
    TS --> DOC
    PY --> DOC
    KT --> DOC
    RS --> DOC
    DOC --> READ

    subgraph Runtime["What KubeVela already runs"]
        direction TB
        APP[crate Application]
        DEF[Definition objects]
        REV[DefinitionRevisions]
        PKG[cuex Packages]
        RES[resources]
        SRC[line condition Sources]
    end

    READ -->|vela crate publish / deploy| APP
    APP --> DEF
    APP --> PKG
    APP --> RES
    APP --> SRC
    DEF --> REV

    USER([Application author]) -->|"type: acme-web/v1/web-service"| DEF
```

Every member is addressed by the crate, the line and its name. Every member is written against a schema that says what each of its fields means. Every author, in every language, produces the same data, and one reader in Go turns it into what KubeVela already runs.

## Problem

| | Definitions | CueX packages | Crates | Addons |
| --- | --- | --- | --- | --- |
| Format | Five CRDs (seven with triggers and actions), CUE template with conventions (`parameter`, `output`, comment markers) | Package CR, CUE templates, provider endpoint | `_crate.cue`, `v<N>/_version.cue`, `auxiliary/`, `definitions/` | `metadata.yaml`, `metadata.cue`, `parameter.cue`, `template.cue`, `resources/`, `definitions/`, `schemas/`, `views/` |
| Authored in | CUE, or Go through defkit | CUE, plus Go/wasm for the provider | CUE | CUE and YAML |
| Checked | At render, by whoever hits the branch | At import | At publish | At enable |
| Installed by | `vela def apply`, `vela def apply-module` | Registry pull | `vela crate deploy` | `vela addon enable` |
| Versioned by | DefinitionRevision, `@vN` | Major in the import path | Semver crate, API lines | Addon version |

Four formats means four things for a platform team to learn, four sets of conventions that drift apart, and four places a fix has to land. Some of the pain is structural:

- **Definitions are CUE with conventions on top.** A misspelt field, a wrong `context` read or a bad health path is valid CUE. It shows up when an Application happens to take that branch, in someone else's namespace.
- **defkit models CUE in Go.** About 22k lines of builder API that still leaks CUE text, covers definitions only, and has to track every CUE idiom by hand. Crates had to invent `type: "defkit"` and an `apiLine` import workaround because defkit cannot express a line.
- **Addons duplicate crates.** An addon's `template.cue` renders an Application from its parameters, which is what a crate's install does, with a different file layout and a different lifecycle. Since 1.12 a crate takes parameters of its own (`_crate.cue`'s `parameter`) and an addon passes them through `metadata.cue`, so the two already share half the model.
- **Packages stand apart.** A package's types are the most reusable thing a platform has, and they live outside the versioning and delivery model everything else uses.
- **Each new feature adds a kind.** 1.13's features (compositions, triggers, actions, operation templates, application templates) each bring a CRD or a template convention of their own. Without one model, each also brings its own authoring story, its own versioning and its own packaging.

## Goals

- One unit of distribution, the crate, with members of every kind: definitions of every role, packages, functions, templates, resources and an install component over the crate's parameters.
- One schema per member kind that says what each field means, read by the engine, the checks and the SDK generators alike.
- Typed authoring in CUE, Go, TypeScript, Python, Kotlin (and Java through it) and Rust, all publishing the same document, with no CUE knowledge needed outside of CUE itself.
- Mistakes refused when authoring (by the language's own compiler) and when applying (by one Go reader), never first at render.
- Nothing new at runtime: a crate deploys as an Application, and its members render to the objects KubeVela already reconciles.
- Every existing format keeps working, side by side, until its owners move, and converts mechanically, proved against its own tests.

## Non-Goals

- Changing the Application API. Applications keep `type:`, `traits:`, `policies:` and `workflow:` as they are.
- Open, user-defined roles. The roles are a closed set; a role means controller code. 1.13 adds two (trigger and action), each with the controller that runs it.
- Removing the legacy definition CRDs, the addon format or defkit in this KEP. Deprecation of each is a later decision.
- Replacing CUE as the runtime language.

## The Model

### Members

| Member | Schema | Renders to | Today's equivalent |
| --- | --- | --- | --- |
| Definition | `vela/definition`: one type per role (`#Component`, `#Trait`, `#Policy`, `#WorkflowStep`, `#Source`, `#Trigger`, `#TriggerAction`) | `definition.oam.dev/v2alpha1` `Definition`, revisioned | ComponentDefinition and friends, TriggerDefinition, ActionDefinition |
| Package | `vela/package`: types, actions (`#do`, `$params`, `$returns`), a provider binding | `Package` CR (KEP-2.25) | A hand-written Package |
| Functions | A package whose actions are typed signatures, served by the crate's own image | `Package` plus a Deployment and Service on the hub | A hand-run external provider |
| Operation template | The `OperationTemplate` spec, decoded strictly | `OperationTemplate` (KEP-2.15) | A hand-written OperationTemplate |
| Application template | The `ApplicationTemplate` spec, decoded strictly | `ApplicationTemplate` (KEP-2.9) | A hand-written ApplicationTemplate |
| Resource | Kubernetes OpenAPI (built-in kinds) or a CRD's (through `vela def gen-types`) | The object itself | `auxiliary/`, addon `resources/` |
| Install component | `vela/definition`'s `#Component`, its params the crate's `parameter` | A component of the crate's Application, given the parameters as decided | Addon `template.cue` over `parameter.cue` |

### Roles

Seven roles, each a type in the schema. Three groups, by how the controller runs them:

```mermaid
flowchart TB
    subgraph S["Synthesized: the engine renders a prepared program"]
        C["#Component<br/>(incl. compositions)"]
        T["#Trait"]
        W["#WorkflowStep"]
    end
    subgraph V["Converted: the revision records the legacy object it runs as"]
        P["#Policy"]
        SO["#Source"]
    end
    subgraph D["Stored as Definitions, run by their own engine"]
        TR["#Trigger"]
        AC["#TriggerAction"]
    end
    S --> E1[v2 engine, legacy render path]
    V --> E2[PolicyDefinition / SourceDefinition<br/>from the revision]
    D --> E3[apptrigger, reads the Definition<br/>before the legacy kind]
```

See [Design 03](design/03-roles.md) for each.

### Crate and lines

A crate carries what KEP-2.20 and 1.12 give `_crate.cue` and `_version.cue` (name, semver version, `parameter`, `enabled`, `system` requirements, `kstatus`, `metadata`, `labels`, placement; per line `apiVersion`, `enabled`, `system`, `kstatus`, placement, and a published definition module as `source`), plus:

| Field | Meaning |
| --- | --- |
| `description`, `maintainers`, `categories` | Shown by `vela crate` and VelaUX |
| `requires.crates` | Other crates, with a version range. A member may read another crate's members by name (`import "acme-net/v2/policy"`, `type: acme-net/v2/gateway`). This is a dependency between crates, distinct from the ordering KEP-2.20 made structural. |
| `install` | A component member whose params are the crate's `parameter`: it renders the crate's objects from them, as an addon's `template.cue` does |
| `hooks.preApply`, `hooks.postApply` | Manifests to apply, optionally waited on. No scripts: a crate deployed through the render service runs on the cluster, not the installer's machine. |

Per line, beside definitions and resources: `packages` (with `functions` and a `server`), `operationTemplates`, `applicationTemplates`, `placement` and `condition`. See [Design 04](design/04-crates-and-lines.md).

### Names

Every member is addressed in KEP-2.20's Form 3, `crate/apiVersion/name`, and only so. A bare name never resolves to a member of a crate.

```yaml
components:
  - name: shop
    type: acme-web/v1/web-service
    traits:
      - type: acme-web/v1/scaler
workflow:
  steps:
    - type: acme-web/v1/rollout@v3     # a revision pin, outside crates only
```

Stored names follow KEP-2.20's derivation (`acme-web-v1-web-service`), with the crate labels, so the existing resolution and "use Form 3" refusal apply unchanged. Form 1 (a bare short name) sees v2 Definitions as it sees legacy ones, so it refuses as ambiguous across lines either way. An Operation names a crate's template the same way (`template: acme-web/v1/pause`). A line may hold legacy definitions and members side by side; a name clash inside a line is refused.

Packages are the open naming question: KEP-2.25 imports them by path and major version (`import "acme.com/labels@v1"`). The prototype imports a package member by its Form 3 path (`acme-web/v1/naming`). See [Open Questions](#open-questions).

### Line conditions

A condition is the `enabled` expression 1.12 already reads, on the crate or on a line: CUE over the crate's `parameter`, the injected `context` (cluster version, namespace) and read-only `vela/kube`. There is one way to write it, in a tree or in any SDK:

```cue
// v2/_version.cue
apiVersion: "v2"
enabled: parameter.edition == "enterprise" && context.cluster.kubernetesVersion.minor >= 30
```

1.12 decides it once, when the crate is installed or upgraded. This KEP keeps a line's condition live where it can change: one that imports `vela/kube` reads the cluster, so once the line installs, the crate's Application carries the same expression as a Source (KEP-2.16), with its `parameter` and `context` bound to the values the install decided with, and re-reads it as the source refreshes. A condition over `parameter` and `context` alone cannot change between two decisions and is not re-read.

```mermaid
stateDiagram-v2
    [*] --> Decided: install, upgrade,<br/>parameter change
    Decided --> NotInstalled: false
    Decided --> Installed: true
    NotInstalled --> Decided: next decision
    Installed --> Installed: live source true
    Installed --> Deprecated: live source false<br/>(reads the cluster only)
    Deprecated --> Installed: live source true
    Deprecated --> Decided: next decision
    note right of Deprecated
        members kept and working,
        annotated deprecated,
        nothing removed automatically
    end note
```

A line decided off waits for the next decision (an install, an upgrade, a parameter change), since its auxiliary objects install ahead of its members and only the members are held back live. The crate's own `enabled` is decided once. When a condition turns false, the line is kept deprecated as 1.12 keeps a line an addon leaves out (`deprecatedLines`). The installer's `onlyLines` and `skipLines` narrow the candidates; each still needs its condition.

## Authoring

Each schema is CUE, and comment markers on its fields say what they mean. The engine interprets markers over a fixed slot vocabulary, and the SDKs are generated from types plus markers. A feature that is a header path or a slot is a field and a marker and nothing more: 1.12's `appliesToComponents`, `replaces`, `legacyErrors` and `kstatus`, and 1.13's idempotent steps, plane requirements and compositions went in that way.

Every language publishes one JSON document, and the same component reads the same in each:

```ts
const p = params({
  image: t.string().describe("Image to run"),
  port: t.int().min(1).max(65535).default(8080),
  replicas: t.int().default(1).optional(),
});

component({
  name: "web-service",
  params: p,
  workload: (p, ctx): Deployment => ({
    apiVersion: "apps/v1", kind: "Deployment",
    spec: { replicas: p.replicas, template: { spec: { containers: [{ name: ctx.name, image: p.image }] } } },
  }),
  status: (out) => ({
    healthy: out.status.readyReplicas.default(0).gt(0),
    message: fmt`Ready: ${out.status.readyReplicas.default(0)}`,
  }),
});
```

Mistakes are caught twice:

| When | By | Catches |
| --- | --- | --- |
| Authoring | The language's compiler (go build, tsc, mypy, kotlinc, rustc) | Wrong field, wrong type, a patch on a component, a param read that doesn't exist, a misspelt status read |
| Applying | One Go reader, at `vela crate publish` and at admission | Everything above for CUE authors; context reads against the role's context; status reads against the output's type; every branch opened with concrete samples, so a mistake under an `if` is refused before anyone sets the parameter that reaches it |

See [Design 01](design/01-schema-and-authoring.md).

## Runtime

A crate deploys as an Application (KEP-2.13 Design 03). Its parameters, as the installer set them over their defaults, are its install component's properties. It renders:

- a `Definition` per definition member, revisioned by the Definition controller;
- a `Package` per package member, plus a Deployment and Service per functions package;
- an `OperationTemplate` or `ApplicationTemplate` per template member;
- its resources, through 1.12's tiers: hub and runtime placement, kstatus gates, the namespaces a runtime tier needs;
- its install component;
- a Source per conditional line that reads the cluster.

Health, GC, placement, drift correction and deprecation are existing Application mechanisms. The only new controller is the Definition controller (revisions, with the converted legacy object for policies and sources), plus admission.

```mermaid
sequenceDiagram
    autonumber
    actor PE as Platform team
    participant CLI as vela crate deploy
    participant API as API server + admission
    participant AC as Application controller
    participant DC as Definition controller
    actor Dev as Application author

    PE->>CLI: crate (tree, crate.json or OCI)
    CLI->>CLI: read, check, decide conditions
    CLI->>API: bootstrap members, then the crate Application
    API->>AC: reconcile crate Application
    AC->>API: Definitions, Packages, templates, resources (by tier)
    API->>DC: Definition created
    DC->>API: DefinitionRevision v1, status.latestRevision
    Dev->>API: Application, type: acme-web/v1/web-service
    API->>API: admission reads the Definition
    API->>AC: reconcile
    AC->>AC: render through the role's engine
    AC->>API: workload, ApplicationRevision (synthesized legacy form)
```

See [Design 02](design/02-definitions-at-runtime.md) for what each piece does, and how every 1.13 feature (revisions and pins, Operations, access rules, confinement, Component dispatch, vela/platform, views) meets a v2 Definition.

## Tooling

| Command | Does | Prototype |
| --- | --- | --- |
| `vela crate init --lang go\|ts\|py\|kt\|rs\|cue` | Scaffolds a crate | `init` exists for trees; `--lang` not built |
| `vela crate publish <dir \| crate.json>` | Reads, checks and pushes | Built: a crate document reads where a tree does |
| `vela crate deploy <crate> --version --lines --types --set` | Installs; selects lines and roles; sets the crate's parameters | `--version`, `--set` and a single `--line` built, for documents too; several lines and `--types` not built |
| `vela crate addon <document> <dir>` | Writes an addon directory from an SDK's addon document | Built |
| `vela crate decompile <addon dir> <out dir> --lang` | An addon (with its crates) as a program in each SDK | Built |
| `vela def decompile <doc \| .cue \| .yaml \| name> --lang` | A definition, legacy or v2, as code in one SDK | Built |
| `vela def get <name> [--revisions] [--revision N]` | Shows a v2 Definition, its revisions, and the Definition a revision holds | Built |
| `vela def apply <file>` | Stores a v2 Definition (any role) from a `vela/definition` file | Built |
| `vela def gen-types -f crd.yaml --lang` | Typed kinds from a CRD | Built |
| `vela cuex gen -f package --lang` | Typed bindings for a package outside the crate | Built |
| `vela crate convert <addon \| defkit module \| definitions>` | Converts a legacy format in place, proved against its own tests | Covered by the decompilers; one command not built |

## Migration

Every existing format keeps its reader and runs side by side. Conversion is per format, and each conversion is proved the way the prototype proved definitions: the converted form must pass the original's own tests.

```mermaid
flowchart LR
    L1[Legacy X-Definitions<br/>CUE or YAML] -->|FromLegacy| V2[vela/definition CUE]
    L2[defkit modules] -->|their CUE| L1
    L3[crate trees] -->|TreeDocument| CD[crate document]
    L4[catalog addons] -->|addon reader| AD[addon document]
    L5[TriggerDefinition / ActionDefinition] -->|TemplatesSource| L1
    V2 --> CD
    CD --> AD
    V2 -->|Decompile| SDK[Go / TS / Python / Kotlin / Rust]
    CD -->|DecompileCrate| SDK
    AD -->|DecompileAddon| SDK
    SDK -->|publish| DOC[same document]
    DOC -.->|"decompile again: same code"| SDK
```

| From | To | Proof | Prototype result |
| --- | --- | --- | --- |
| Shipped definitions | Definition members | The definition's `_test.cue` | All 91 convert and pass their shipped suites |
| Every legacy definition in the workspace | Definition members | Original and converted rendered with sampled parameters | 215 render the same in all five SDKs; the rest broken as shipped |
| Shipped triggers and actions | `#Trigger`/`#TriggerAction` members | Same top-level fields under the trigger and action compilers | All 32 |
| defkit modules | Crates in Go | The same tests, through the generated SDK | Via their generated CUE |
| Crate trees | Crate documents | KubeVela's crate e2e suites, swapped | 56/56 and 132/132, every language |
| Catalog addons | Addon programs | The addon's rendered Application and objects, equal; enabled on a cluster | 85 of 85 that render; 7 enabled on hub and spoke, 0 differences |
| Packages | Package members | The package's own tests and its consumers' renders | acme-web's packages |

See [Design 06](design/06-conversion.md).

## Phases

| Phase | Delivers | Usable alone |
| --- | --- | --- |
| 1 | Definitions inside crates: the `Definition` API and controller, revisions and pins, admission, Form 3 names, crates in every SDK, revisions in ApplicationRevisions, access and confinement for v2, live line conditions, the converters | Yes: crates of definitions of every role, typed in six languages |
| 2 | Packages and functions as members | Yes: a crate's own types, actions and served functions |
| 3 | Templates as members; addons as crates with an install component; the catalog converted | Yes: catalog addons as crates |
| 4 | defkit retired behind the generated SDKs | |

## Prototype

A spike branch, `spike/one-crate-model-next` at [`9f07bb87b`](https://github.com/briankane/kubevela/commit/9f07bb87b8686375a51a3d599b77296b7137b946), proves phases 1 to 3 in full, over every feature 1.13 has in flight (feature/next): compositions, Operations, triggers and actions, plane requirements, application templates, access rules, CueX APIs and Component dispatch. [Design 08](design/08-code-map.md) maps its code.

| Claim | Evidence | Tests |
| --- | --- | --- |
| One schema drives the engine, the checks and five SDKs | All 91 shipped definitions and all 32 shipped triggers and actions convert; the definitions pass their own shipped suites | [`schema.cue`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schema.cue#L188), [`TestShippedPorts`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/shipped_test.go#L65) |
| Six languages, one document | 79 hand ports generated in Go, TypeScript, Python, Kotlin and Rust, 395 of 395 passing; 1,959 generated definitions publish the same in all five | [`TestGeneratedPublishAsBefore`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/generated_test.go#L37) |
| The code comes back as written | 105 of 105 shipped definitions decompile back to the same code in all five, comments aside | [`TestDecompiledDefinitionsRoundTrip`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/decompile_test.go#L76) |
| A crate in every language | acme-web written in CUE and the five SDKs renders the same install; 19 crate trees and 329 generated crates round trip | [`TestCrateInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/crates_test.go#L514), [`TestGeneratedCratesPublish`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/generated_test.go#L79) |
| Crates converted behave as trees | KubeVela's crate and addon-crate e2e suites (188 specs) pass on converted crates from every language, mixed across versions, and hub and spoke | [`e2e-crate-test`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/test/e2e-crate-test), [`e2e-addon-crate-test`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/test/e2e-addon-crate-test) |
| Addons are crates with install parameters | 85 catalog addons decompile to five languages and render the same; fluxcd, cert-manager, kruise-rollout, terraform, terraform-aws, vela-prism and o11y-definitions enable on k3d with 0 differences | [`TestCatalogAddonsInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/addons_test.go#L286) |
| Every role runs | A v2 component, trait, step, policy, source, trigger and action each run as its legacy form does, with revisions and `@vN` pins | [`TestRevisionRecordsV2Definitions`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/application/revision_v2_test.go#L69), [`TestAV2PolicyOrSourceRunsAsItsXDefinition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/definitions/v2definition/converted_test.go#L47), [`TestAV2TriggerOrActionIsPinnedByRevision`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/apptrigger/v2_definitions_test.go#L191) |
| 1.13 features hold | Operations pin v2 steps; access rules check v2 Definitions; dispatched v2 components report health; vela/platform and the definitions view list v2 Definitions | [`TestAV2StepIsPinnedAndRuns`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/oam/operation/v2_steps_test.go#L40), [`TestAV2DefinitionIsHeldToTheSameAccess`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/webhook/core.oam.dev/v1beta1/application/validation_access_v2_test.go#L53), [`TestAV2ComponentIsJudgedByItsSnippets`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1alpha1/component/health_v2_test.go#L34) |
| Functions in any language | A CueX package served from a crate's own image, written in each SDK, answered a render on k3d | [`TestFunctionServersInEveryLanguage`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/crates/serve_test.go#L123) |

[Design 07](design/07-evidence.md) has the full record.

## Alternatives Considered

| Alternative | Why not |
| --- | --- |
| Keep four formats, improve each | Four conventions keep drifting; a fix lands four times; nothing is typed across them |
| Extend defkit to crates and packages | Its cost is modelling CUE in Go, which grows with every idiom and still leaks; it stays one language |
| jsii for multi-language SDKs | No generics in the public API (`Ref<T>`, `Expr<T>`), a Node runtime for every language, and the SDKs here are thin by design |
| CDKTF's approach as is | Deprecated December 2025; the idea worth keeping (any language to a schema through an intermediate) is the one this KEP takes |
| A CRD and controller per member kind | KEP-2.13 Design 03 shows the residual controller job is render-an-Application, which a component already does |
| Open, user-defined roles | A role without controller code to use it has no meaning |
| A v2 resource of its own for access (`definition.oam.dev/definitions`) | Every grant and ceiling doubled, and a project could hold `use` on a name through one kind and not the other; v2 Definitions are granted as the legacy kind their role is |
| Synthesizing policies and sources at runtime | The policy and source engines read PolicyDefinition and SourceDefinition; converting once, into the revision, leaves both engines unchanged |
| Materialising a legacy object beside each Definition | Two sources of truth and name clashes; the revision holds the converted form instead |

## Open Questions

1. **Package names.** KEP-2.25 imports packages by path and major (`acme.com/labels@v1`); crates address members as `crate/apiVersion/name`. Options: a package member is imported by its Form 3 name (the prototype); a package member declares the KEP-2.25 path it publishes under; or both, with one canonical. Must keep "one name, one thing".
2. **Where crate-wide types live.** A type shared by every line (a crate's `#Probe`) is either a package member of each line or a crate-level member outside the lines.
3. **Selection gaps.** `--types` can leave a member pointing at an unselected one (a trait's `appliesTo`). Refuse the selection, or warn.
4. **Dependency resolution.** A missing required crate: refuse the install, or install it.
5. **The `definition.oam.dev` group.** `core.oam.dev/Definition` is taken by kubevela/pkg's internal definition storage, and `core.oam.dev/v2alpha1` now holds Operations. The prototype keeps `definition.oam.dev/v2alpha1`.
6. **Exact contract checks.** KEP-2.20's parameter contract check is a best-effort AST comparison for legacy definitions. For members it can be exact, comparing parameter data. Worth making the default for members.
7. **Role and name.** A v2 Definition has one name across roles, so an addon shipping a component and a trait of one name (o11y-definitions' `grafana-dashboard`) cannot convert both. Key on role and name, or refuse the clash.
8. **Access for v2 Definitions.** Decided: a v2 Definition is granted and checked as the legacy kind its role is, and its roles are generated as that kind's are today, so a grant on ComponentDefinitions covers v2 Components too. Triggers and actions have no access kind; they run as the Application, through apptrigger's own checks.
9. **The revision lag for policies and sources.** A v2 policy or source runs from its revision, so it is usable only once the controller records one. Admission could wait, or read the Definition through the same conversion.
10. **What still reads legacy objects only.** Definition restrictions, the addon pending label, and VelaUX's Sources page. Each needs a v2 read before the legacy kinds can be deprecated.

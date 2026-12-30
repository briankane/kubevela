# Design 01: Schema and Authoring

**Companion to:** [KEP-2.32](../README.md), KEP-2.41 (DefinitionSchema)

> **TL;DR**
> - One CUE file, `vela/definition`, declares a type per role. Markers on its fields say what each one means to the controller.
> - The engine, the apply-time checks, the legacy converter and five SDK generators all read that one file. A feature that is a header path or a runtime slot is a field and a marker, nothing more.
> - Every language publishes the same JSON document. One Go reader turns it into CUE, checks it, and hands it to the controller.

## The pipeline

```mermaid
flowchart TB
    SCHEMA[["schema.cue<br/>types + markers"]]
    CTX[["context.cue<br/>context registry"]]

    SCHEMA --> GEN[SDK generators]
    CTX --> GEN
    GEN --> SDKS["Go · TypeScript · Python · Kotlin · Rust<br/>role types, context types, k8s kinds,<br/>providers, stdlib, builders"]

    SDKS -->|author's program runs| JSON[definition / crate / addon document]
    CUESRC[CUE written by hand] --> READ
    JSON -->|FromJSON| CUEOUT[vela/definition CUE]
    CUEOUT --> READ

    SCHEMA --> READ{{"Read<br/>shape, markers, context reads,<br/>status reads, sampled branches, lets"}}
    CTX --> READ
    READ -->|synthesized roles| SYN[Synthesize: prepared program]
    READ -->|converted roles| CONV[Convert: legacy object]
    READ --> SPEC[Definition spec]

    SCHEMA --> LEG[FromLegacy: legacy CUE to vela/definition]
```

## The schema

`pkg/definition/structured/schema.cue` holds one type per role and the shared pieces they are built from:

| Type | Role (`+kind`) | Context (`+context`) |
| --- | --- | --- |
| `#Component` | `component` | `component` (`composition-template` when `type: "composition"`) |
| `#Trait` | `trait` | `trait` |
| `#WorkflowStep` | `workflow-step` | `workflowstep-template` |
| `#Policy` | `policy` | `policy-template` |
| `#Source` | `source` | `source-template` |
| `#Trigger` | `trigger` | `trigger-template` |
| `#TriggerAction` | `action` | `action-template` |

Shared pieces: `#Base` (description, alias, labels, annotations, `replaces`, `params` or a whole `parameter`), `#Parameter`, `#Status`, `#Workload`, `#Resource`.

### Markers

| Marker | Means |
| --- | --- |
| `+kind=<k>` | The role a type declares, written as the header's type |
| `+context=<s>` | The context the role's logic reads, from the context registry |
| `+header=<path>` | Copy the value to this path of the stored header, both ways |
| `+gvk=<path>` | Derive an apiVersion and kind from this resource into the header path, when both are literals |
| `+render=<slot>` | Feeds a runtime slot (below) |
| `+template=<path>` | A path of the legacy template that feeds no runtime slot (policy `config.enabled`, source `storage`) |
| `+written` | Kept as source text (source `schema`) |
| `+params` / `+parameter` | Holds the parameters, as named fields or as one whole type |
| `+expr` | Takes a runtime expression of its type |
| `+cue` | Holds CUE source, such as a type |
| `+internal` | The engine's, not an author's |
| `+builtin` | A type KubeVela supplies for parameters, mirrored by every SDK |

### Slots

`+render` may name only what the controller knows how to use:

| Group | Slots |
| --- | --- |
| Render | `output`, `outputs`, `patch`, `patchOutputs`, `errs`, `legacyErrs` |
| Status | `health`, `message`, `details`, `kstatus` |
| Programs | `run` (lifted to the template's top level, where the workflow engine runs it) |
| Compositions | `#apply`, `#read`, `#delete` (definitions, so the engine resolves them only when it runs them) |
| Triggers | `watch`, `poll`, `schedule`, `schema`, `fire` |

### The markers are the mapping table

The markers are also how a legacy X-Definition and a v2 Definition map onto each other. There is no second table:

```mermaid
flowchart LR
    M[["markers on schema fields"]]
    M -->|forward lines, generated| FWD["v2 → legacy header and template<br/>(Synthesize, Convert)"]
    M -->|read by Go| REV["legacy → v2<br/>(FromLegacy)"]
    M -->|guard| G1[TestMappingRoundTrip:<br/>every marked field set, forward, back, equal]
    M -->|guard| G2[TestEveryRoleFieldIsMapped:<br/>every role field has a marker]
```

### Features that went in as a field and a marker

| Feature | Field | Marker |
| --- | --- | --- |
| A trait limited to component types (1.12) | `#Trait.appliesToComponents` | `+header=attributes.appliesToComponents` |
| Older names a definition takes over (1.12) | `#Base.replaces` | `+header=replaces` |
| Refusals a `--legacy-*` flag lets through (1.12) | `legacyErrors` | `+render=legacyErrs` |
| kstatus health (1.12) | `#Status.kstatus` | `+render=kstatus` |
| VelaUX form hints (1.12) | `#Parameter.ui` | written as `+ui:` comments |
| Idempotent steps (1.13, Operations) | `#WorkflowStep.idempotent` | `+header=attributes.idempotent` |
| Plane requirements (1.13) | `requirements` on `#Component`, `#Trait` | `+header=attributes.requirements` |
| Compositions (1.13) | `#Component.type`, `#apply`, `#read`, `#delete` | `+header=attributes.type`, `+render=#apply` and kin |
| Triggers (1.13) | `#Trigger` | a new role; slots `watch`, `poll`, `schedule`, `schema`, `fire` |
| Actions (1.13) | `#TriggerAction` | a new role; `run` |

## Contexts

`pkg/definition/propexpr/context.cue` registers what each kind of template may read from `context`. A role's `+context` names its entry, and `Read` refuses a read the entry doesn't offer. The SDKs generate a typed context from the same entries, so `ctx.appName` compiles and `ctx.appNmae` doesn't.

| Context | Read by | Notable fields |
| --- | --- | --- |
| `component`, `trait` | components, traits | identity, `output`, `outputs`, `components` |
| `composition-template` | compositions | name, path, namespace, cluster, appName, appNamespace, records, observeOnly, createKey, observed |
| `workflowstep-template` | steps | identity, step and stage names |
| `policy-template` | policies | both policy renders: `artifacts` for a policy that renders resources, `appComponents`, `appWorkflow`, `appPolicies` and its own revision for an Application-scoped one |
| `source-template` | sources | app and cluster identity, `name` |
| `trigger-template` | triggers | the event (`sourceType`, `event`, `data`, `timestamp`, `changed`, `old`, `previous`), appName, namespace |
| `action-template` | actions | the same event, appName, namespace |

A role has one `+context`, so a policy reads against the union of both renders. That is no looser than today, where a legacy policy template is not checked at all.

## The definition document

Every SDK publishes JSON in one encoding. Data is plain JSON; anything that isn't data is a `$` key:

| Key | Means |
| --- | --- |
| `$p`, `$ctx` | A parameter or context read |
| `$if`, `$for`, `$let`, `$embed N` | Conditions, loops, lets, embeddings |
| `$and`, `$oneOf`, `$default` | `&`, `\|`, `*` |
| `$call`, `$params`, `$returns` | A provider or package call |
| `$keys`, `$keys k1` | A map type, or a map built from its key |
| `$attr <field>` | Attributes such as `@step(n)` |
| `$doc` | A field's doc comment |
| `$cue` | CUE source, where no term says it (the raw escape) |
| `$at` | Where in the author's code a value was made (opt in, `VELA_ORIGINS=1`) |

`FromJSON` writes it back as `vela/definition` CUE, and `Read` takes it from there.

## Six languages, one shape

The SDKs are generated, not written. Each has the same parts:

| Part | Generated from |
| --- | --- |
| Role types (`TraitDefinition`, `defineTrait`, `define_trait`...) | `schema.cue`, `gen_roles.go` |
| Context types | `context.cue` |
| Kubernetes kinds | Kubernetes OpenAPI |
| A CRD's kinds | the CRD, through `vela def gen-types` |
| Provider calls (`BuiltinSuspend`, `kube.#Get`...) | the providers compilers' packages |
| Package bindings | any CueX package, through `vela cuex gen` |
| CUE's standard library (`strings`, `list`, `path`, `time`...) | a table, `stdlib_gen` |
| Attributes (`@step`, `@go`, `vela def test`'s `@exact`, `@pending`...) | `attributes.cue` |
| Crate and addon builders (`Crate`, `Line`, `Addon`) | one table, `gen_builders.go`, guarded against the Go document types |

Hand-written per language, and unlikely to change: the data check (no `$` keys in a resource), JSON assembly, and the function servers.

![scaler in seven spellings](../images/scaler-seven-spellings.png)

Every term the decompiler needs has a name in all five: div, mod, quo and rem; slices; sized number types (`Int64Type`...); bounds as types (`IntType.Min(1024).Max(65535)`, `AnyType.Above(0)`, `NotEqual`); `Satisfies`/`Is`; `unifies`; `Fail` for CUE's `error(msg)`; map types from keys; attributes. No shipped definition, trigger or action needs the raw escape.

### Crates in code

```go
crate := &sdk.Crate{Name: "acme-web", Version: "1.4.0"}
crate.Install(Settings()) // a component; its params are the crate's parameter

crate.Line("v1").
    Package("naming", namingTemplates).
    Functions("hello", sdk.Server{Image: "ghcr.io/acme/web-fns:1.4.0"}, greet).
    Definition(WebService()).        // any role: component, trait, step, trigger...
    Definition(Scaler()).
    OperationTemplate(pause).
    Resource(sdk.NewConfigMap(...))

crate.Line("v2").
    Condition(`enabled: parameter.edition == "enterprise"`).
    Definition(WebServiceV2())

sdk.Main(crate) // publishes, or serves the functions when the image runs it
```

The builders (`Crate`, `Line`, `Addon`) are generated from one table, so the five languages offer the same calls, spelt in each language's idiom.

## Checked twice

```mermaid
sequenceDiagram
    autonumber
    actor A as Author
    participant L as Language compiler
    participant P as Program
    participant R as Read (Go)
    participant K as Admission

    A->>L: build
    L-->>A: wrong field, wrong type, misspelt read
    A->>P: run
    P->>R: document (vela crate publish)
    R->>R: FromJSON, shape against the role
    R->>R: context reads against the role's context
    R->>R: status reads against the output's type
    R->>R: every branch, with sampled parameters
    R->>R: each let validated as a field (calls held in lets)
    R-->>A: refusal, traced to file:line with VELA_ORIGINS=1
    R->>K: Definition
    K->>K: rebuild the source from the spec, read it again
    K-->>K: spec must equal what its own body says
```

What the reader refuses that CUE accepts:

| Mistake | Why CUE misses it | How Read finds it |
| --- | --- | --- |
| A read of `context.appNmae` | `context` is open | the role's context entry |
| A status read of `output.status.readyReplica` | the output is open at render | the output's generated type |
| A wrong value under `if parameter.x` | the branch only evaluates when `x` is set | sampled parameters open every branch |
| A call with wrong `$params` held in a `let` | CUE doesn't report a sibling's conflict when one field is selected | each let checked as a hidden field |
| A refusal (`true & [if bad {"why"}, true][0]`) read as a mistake | sampling sets conflicting parameters on purpose | the true-vs-reason conflict alone is dropped |
| Stray top-level CUE | ignored | refused, with the line |

### Origins

With `VELA_ORIGINS=1`, each SDK writes `"$at": "file:line"` on the values it makes. The reader keeps each origin under the CUE path of its value, and a refusal points at the nearest one: the author's line, not the generated CUE. Go walks the stack, Rust uses `#[track_caller]`, TypeScript, Python and Kotlin read their own stack traces. Off by default, so documents stay byte-identical across languages.

<!-- code-links:begin -->
## Code

Pinned to the prototype at [`9f07bb87b`](https://github.com/briankane/kubevela/commit/9f07bb87b8686375a51a3d599b77296b7137b946) ([Design 08](08-code-map.md) maps the whole change).

### The schema

| What | Where |
| --- | --- |
| The role schemas every definition unifies with | [`#Component`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schema.cue#L188) in [schema.cue](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schema.cue) |
| Trait, Policy, WorkflowStep, Trigger, Source | [`#Trait`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schema.cue#L228) in [schema.cue](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schema.cue) |
| Runtime slots | [`slots`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/markers.go#L40) in [markers.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/markers.go) |
| Marker keys | [`markerKeys`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/markers.go#L49) in [markers.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/markers.go) |
| A role's context | [`roleContext`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/markers.go#L102) in [markers.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/markers.go) |
| The contexts (component, trait, policy-template, ...) | [`templates`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/propexpr/context.cue#L373) in [context.cue](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/propexpr/context.cue) |
| The wire form | [`pkg/definition/structured/schemas/wire.cue`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schemas/wire.cue) in [wire.cue](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schemas/wire.cue) |
| Component header fields | [`pkg/definition/structured/schemas/component/header.cue`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schemas/component/header.cue) in [header.cue](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/schemas/component/header.cue) |

### Reading and synthesis

| What | Where |
| --- | --- |
| Read a `vela/definition` file | [`Read`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/read.go#L122) in [read.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/read.go) |
| The role a file declares | [`RoleOf`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/read.go#L129) in [read.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/read.go) |
| Roles the engine synthesizes | [`Synthesized`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/read.go#L117) in [read.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/read.go) |
| Synthesize the runtime CUE | [`Synthesize`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go#L37) in [synth.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go) |
| The program the runtime evaluates | [`Program`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go#L68) in [synth.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go) |
| The status program | [`statusProgram`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go#L520) in [synth.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go) |
| Errors traced back to the author's line | [`Trace`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/origins.go#L61) in [origins.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/origins.go) |

### SDKs

| What | Where |
| --- | --- |
| Go: builders (generated) | [`Crate.Line`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/builders_gen.go#L55) in [builders_gen.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/builders_gen.go) |
| Go: roles (generated) | [`pkg/definition/sdk/roles_gen.go`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/roles_gen.go) in [roles_gen.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/roles_gen.go) |
| Go: define | [`pkg/definition/sdk/define.go`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/define.go) in [define.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/define.go) |
| TypeScript | [`pkg/definition/sdk/ts/index.ts`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/ts/index.ts) in [index.ts](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/ts/index.ts) |
| Python | [`pkg/definition/sdk/python/vela_definitions/__init__.py`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/python/vela_definitions/__init__.py) in [__init__.py](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/python/vela_definitions/__init__.py) |
| Kotlin | [`pkg/definition/sdk/kotlin/src/io/kubevela/definitions/Define.kt`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/kotlin/src/io/kubevela/definitions/Define.kt) in [Define.kt](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/kotlin/src/io/kubevela/definitions/Define.kt) |
| Rust | [`pkg/definition/sdk/rust/src/lib.rs`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/rust/src/lib.rs) in [lib.rs](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/rust/src/lib.rs) |
| Role code for every SDK, from the schema | [`GenerateGoRoles`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/gen_roles.go#L212) in [gen_roles.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/gen_roles.go) |
| `vela def gen-types` | [`NewDefinitionGenTypesCommand`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli/def_gen_types.go#L151) in [def_gen_types.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli/def_gen_types.go) |
| Mistakes that must not compile | [`TestMistakesDoNotCompile`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/mistakes_test.go#L65) in [mistakes_test.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/mistakes_test.go) |
| The scaler in every SDK | [`pkg/definition/sdk/ported/`](https://github.com/briankane/kubevela/tree/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/sdk/ported) |

<!-- code-links:end -->

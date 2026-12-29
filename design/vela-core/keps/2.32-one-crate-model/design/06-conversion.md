# Design 06: Conversion and Round Trips

**Companion to:** [KEP-2.32](../README.md)

> **TL;DR**
> - Every legacy format converts mechanically: X-Definitions (CUE or YAML, all seven kinds), crate trees and catalog addons.
> - Anything converted can be written as code in any of the five SDKs, and that code publishes what it came from.
> - The bar is "same render, stable code": the converted thing installs and renders as the original, and decompiling the code's own output gives the same code back.

![vela def decompile, a legacy step to Python and Rust](../images/decompile-suspend.png)

*A shipped WorkflowStepDefinition, unchanged, decompiled by the CLI to Python and Rust. `idempotent`, the category annotation, the optional parameters and the typed `vela/builtin` call all come through.*

## The chain

```mermaid
flowchart LR
    subgraph Legacy
        X[X-Definition CUE]
        Y[X-Definition YAML]
        TA[TriggerDefinition /<br/>ActionDefinition]
        TREE[crate tree]
        ADDON[catalog addon]
    end
    Y -->|ToCUEString| X
    TA -->|TemplatesSource| X
    X -->|"upgrade, then FromLegacy"| V2[vela/definition CUE]
    TREE -->|TreeDocument| CD[crate document]
    ADDON -->|addon reader| AD[addon document]
    V2 --> CD --> AD

    V2 -->|DecompileDefinition| CODE
    CD -->|DecompileCrate| CODE
    AD -->|DecompileAddon| CODE
    CODE[["Go · TS · Python · Kotlin · Rust"]] -->|run| PUB[published document]
    PUB -->|FromJSON| V2B[vela/definition CUE]
    V2B -.->|"same render as the original"| X
    PUB -.->|"decompile again: same code, comments aside"| CODE
```

## Legacy definitions

`structured.FromLegacy` maps the old form onto the schema. The mapping is the schema's markers ([Design 01](01-schema-and-authoring.md)); the rest is wire-level:

| Old | New |
| --- | --- |
| `type` | the role |
| header description, alias, labels, annotations | the same; a CUE header's own keys install as `custom.definition.oam.dev/<key>`, as the legacy reader installs them |
| known `attributes.*` | the marked field; the rest pass through `attributes` |
| `status.healthPolicy`, `customStatus`, `details` | `status: {healthy, message, details}` |
| `parameter: {...}` | `params`, in order: optional, defaulted or required, with `+usage`, `+short`, `+ignore`, `+ui:` |
| `parameter` as one type (`*A \| B`, a map of any names, `{...}`) | a whole `parameter` |
| a read of a parameter never declared | declared, `{type: _, optional, hidden}` |
| component `output`, `outputs` | `workload`, `outputs: {n: resource: r}` |
| trait `patch`, `patchOutputs`, `errs` | the same, `errors` |
| step, source, action template | `run` |
| composition `#apply`, `#read`, `#delete` | the same, kept as definitions |
| `#defs` and helpers | the file's top level, lets |

The old source is upgraded first, as the controller upgrades it. A non-CUE schematic (terraform, helm, kube) is refused, so such a file stays as written; a YAML definition's own metadata (`type: terraform`, `cloud-resource/*`) is kept verbatim.

`vela def decompile` takes a document, a v2 Definition, a legacy `.cue`, an X-Definition YAML, or a name in the cluster.

## The code comes back as written

Two decompiles must give the same code: from the legacy file, and from what that code publishes. Over 111 walked definitions (105 shipped, 6 generated):

| Change | Identical code |
| --- | --- |
| before | 10 |
| role fields in the schema's order | 51 to 58 |
| loop variables named after what they loop over (`for buildArg in p.buildArgs`) | 91 to 101 |
| a typed call's params in its type's order | 101 |
| a call's params read across every struct it unifies with | 102 |
| a map pattern's alias named `name` | 105 |
| ifs around a lone object loop folded into the loop | 110 |
| comprehension lets named | 111 |

Comments are not carried (JSON has none), by design. Loop names are derived, not numbered: `for x in p.buildArgs` is `buildArg`, a map loop `key`/`value`, anything else `item`, with a suffix only on a clash.

## No raw CUE

The decompiler can always fall back to a raw escape, and `SDKCode.Raw` lists what went through it. The list was worked down to empty for every real definition: div, mod, quo, rem; slices; bytes; bottom; negative literals; bounds as types; sized number types; `path` and `time`; `Satisfies`; `@step(n)` as `StepOrder`; map types from keys; aliases rewritten to lets; attributes from a table; `Fail`; `unifies`. A grammar mode in the generator then drew CUE nobody writes yet (aliases, nested comprehensions, `and()`/`or()`, number forms, raw strings, `x!:`, regex key patterns), 81 snippets, none raw.

## Crate trees

```
crate tree ──TreeDocument──> crate.json ──DecompileCrate──> go/ ts/ py/ kt/ rs/
                                 ▲                                │ run
                                 └──────────── publish ◄──────────┘
```

A tree installs its definitions as legacy X-Definitions, a document as v2 Definitions under the same Form 3 names. So "the same" is checked on what an Application gets from them, not on the stored objects:

| Check | Passes when |
| --- | --- |
| Same crate | name, version, placement, lines, conditions, every object in order, definitions by name, type and metadata |
| Same renders | each definition, legacy render against v2 render on the same inputs |
| Every SDK | the other four install exactly what Go's does |
| Code round trip | the same code, comments aside |
| Cluster | the same objects, in the same places |
| Invalid trees | refused with the parser's own error |

## Addons

The addon document says a whole addon:

| Part | In the document | Written back as |
| --- | --- | --- |
| `metadata.yaml` | `metadata`, every key | as is |
| `parameter.cue` | params, typed | `parameter.cue` with every top-level declaration it reads |
| `template.cue` / `.yaml`, `resources/*.cue` in package main | `application`, the CUE package as fields | `template.cue` / `template.yaml` |
| `resources/*.cue` outside package main | `components` | the same file, no package clause |
| `resources/*.yaml` | `resources` | as is |
| `definitions/` | v2 Definitions where FromLegacy can say it; as written otherwise | `definitions/<name>.yaml` |
| `crates/<name>/` | `crates`, read as crate documents | `crates/<name>/crate.json` |
| `schemas/` | `schemas`, by name | `schemas/` |
| config templates, views, NOTES, README, docs | `files`, `binaryFiles` | as written |

An addon template is a program over `parameter` with free top-level helpers, not a definition, so it is carried as its own member, decompiled field by field. Pushing it through the component converter rendered 28 of 46 identically; as its own member, all 85.

`vela crate decompile <addon dir> <out dir> --lang` writes the addon as a program per language; `vela crate addon` writes a program's output back as a directory.

## Known limits

| Limit | Status |
| --- | --- |
| Comments | Not carried, by design |
| A component and a trait of one name in one addon | Both stay legacy, with a warning (open question 7) |
| A non-CUE schematic | Stays as written |
| The addon Application as a typed data literal | Not yet the CRD-generated Application type; the document doesn't change for it |
| Output tidy-up | Package names, SDK import paths and the header comment want flags before use outside the repo |

<!-- code-links:begin -->
## Code

Pinned to the prototype at [`578105e45`](https://github.com/briankane/kubevela/commit/578105e450994717f55682a9b4a767451116b7fe) ([Design 08](08-code-map.md) maps the whole change).

### Definitions

| What | Where |
| --- | --- |
| `FromLegacy` | [`FromLegacy`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/legacy.go#L81) in [legacy.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/legacy.go) |
| `FromLegacyObject` (YAML metadata kept) | [`FromLegacyObject`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/legacy.go#L105) in [legacy.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/legacy.go) |
| Legacy straight to code | [`DecompileLegacy`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/legacy.go#L1420) in [legacy.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/legacy.go) |
| The role mappings, from the markers | [`mappingOf`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/mapping.go#L61) in [mapping.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/mapping.go) |
| `DecompileDefinition` | [`DecompileDefinition`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/join.go#L150) in [join.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/join.go) |
| `FromJSON` | [`FromJSON`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/fromjson.go#L74) in [fromjson.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/fromjson.go) |
| Aliases to lets | [`unalias`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/unalias.go#L33) in [unalias.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/unalias.go) |
| Unread lets dropped | [`dropUnreadLets`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/lets.go#L75) in [lets.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/lets.go) |
| `vela def decompile` | [`NewDefinitionDecompileCommand`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/references/cli/def_decompile.go#L58) in [def_decompile.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/references/cli/def_decompile.go) |

### Crates and addons

| What | Where |
| --- | --- |
| `DecompileCrate` | [`DecompileCrate`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/crate_decompile.go#L89) in [crate_decompile.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/crate_decompile.go) |
| `DecompileAddon` | [`DecompileAddon`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/addon_decompile.go#L68) in [addon_decompile.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/structured/addon_decompile.go) |
| Addon CUE read as a document | [`ReadCUEAddonFS`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/addon/document.go#L97) in [document.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/addon/document.go) |
| `vela crate decompile` | [`NewCrateDecompileCommand`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/references/cli/crate-decompile.go#L41) in [crate-decompile.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/references/cli/crate-decompile.go) |

<!-- code-links:end -->

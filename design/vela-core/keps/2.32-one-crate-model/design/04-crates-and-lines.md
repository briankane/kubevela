# Design 04: Crates and Lines

**Companion to:** [KEP-2.32](../README.md), [KEP-2.13](../../2.13-addons/README.md), [KEP-2.20](../../2.20-crate-versioning/README.md)

> **TL;DR**
> - A crate document (`crate.json`, or `crate.cue`) says everything a crate tree says, plus member kinds a tree can't hold. It reads through `ParseCrate`, so publish, OCI fetch, inline addon crates and render take it unchanged.
> - A crate deploys as an Application, rendered in tiers. The install component renders the crate's objects from its parameters; members the crate's own Application needs install beside it.
> - A line's condition is decided at install and kept live where it reads the cluster, through a Source generated from the same expression.

## The document

```json
{
  "crate": "acme-web", "version": "1.4.0",
  "parameter": "...",
  "install": {"name": "acme-web-install", "params": [...], "workload": {...}},
  "placement": "hub",
  "auxiliary": [...],
  "lines": [
    {
      "apiVersion": "v1",
      "definitions": [{"role": "#Component", "name": "web-service", ...}],
      "packages": [{"name": "naming", "templates": {...}},
                   {"name": "hello", "server": {"image": "...", "port": 8080}, "functions": [...]}],
      "operationTemplates": [{"name": "pause", "spec": {...}}],
      "applicationTemplates": [{"name": "shop", "spec": {...}}],
      "resources": [...]
    },
    {"apiVersion": "v2", "condition": "enabled: parameter.edition == \"enterprise\"\n", "definitions": [...]},
    {"apiVersion": "v3", "source": {"name": "acme-web-defs", "version": "^3"}}
  ]
}
```

| Tree | Document |
| --- | --- |
| `_crate.cue`: crate, version, parameter, enabled, placement | `crate`, `version`, `parameter`, `condition`, `placement` |
| `auxiliary/`, `auxiliary/hub/` | `auxiliary`; the hub mark travels on the object |
| `v<N>/_version.cue` | a `lines` entry with its `apiVersion` |
| `v<N>/definitions/*.cue`, `*.yaml` | `definitions`, as v2 documents |
| `v<N>/auxiliary/` | `resources` |
| (none) | `packages`, `functions`, `operationTemplates`, `applicationTemplates`, `install` |

`crate.TreeDocument` reads a tree as a document, with its warnings, so every tree converts ([Design 06](06-conversion.md)).

Objects must be whole (apiVersion, kind, metadata.name) in both forms, refused with the file and the missing field. A name YAML reads as a boolean (`no`, `n`, `on`) is called out as one. A YAML document with neither kind nor metadata (a `Chart.yaml` under `auxiliary/`) is skipped with a warning.

## Deploying

```mermaid
flowchart TB
    DOC[crate document / tree / OCI] --> PC[ParseCrate]
    PC --> DEC["Decide: crate and line conditions<br/>over parameter and context"]
    DEC --> BOOT["Bootstrap members<br/>(install component, condition sources)"]
    DEC --> APP[crate Application]

    BOOT -->|"applied ahead"| API[(cluster)]
    APP --> API

    subgraph Tiers["crate Application, in tiers"]
        direction TB
        T1["auxiliary (hub, runtime)"]
        T2["{crate}-namespaces<br/>when placement reaches another cluster"]
        T3["line v1 -defs<br/>Definitions, Packages, functions server,<br/>then templates"]
        T4["line v2 via crate-line component<br/>enabled from $(source.v2_enabled.enabled)"]
        T5["install component<br/>properties = decided parameters"]
        T1 --> T3
        T2 --> T1
        T3 --> T4
    end
    APP --> Tiers
```

| Piece | Behaviour |
| --- | --- |
| Install component | A component member, `<crate>-install`, whose outputs are the objects its params render (the addon's `template.cue`, as a definition). The crate Application gets a component of that type with the install values as properties, so changing a value re-renders live. |
| Bootstrap | Members the crate's own Application uses (the install component, condition sources) install beside it, not inside it: the render returns them with the Application, `vela crate deploy` applies them first, and an addon's inline crate puts them ahead of the Application in its `k8s-objects`. Pre-dispatch dry run reads them, so they are a component of their own. |
| Packages | In the line's tier, ahead of its definitions, so definitions check against them |
| Namespaces | When placement can reach a cluster other than the hub, a `{crate}-namespaces` runtime tier creates a Namespace per namespace the runtime objects use; take-over and shared-resource let it adopt one that is there, and a `never` GC rule keeps them all when the crate goes |
| Hub placement | A hub mark is where a flat render installs anyway, so only a runtime mark partitions the render; a crate with install params can carry hub objects (a functions server) |

## One parameter schema

`_crate.cue`'s `parameter` is the crate's only schema: its conditions read it, its install component takes it, VelaUX draws its form from it. A document carries `parameter` only when there is no install component, whose params are the schema otherwise. An addon's `parameter.cue` stays the addon's own, and `metadata.cue` passes the crate what it needs, as 1.12 does.

## Line conditions

| Condition reads | Decided | Live |
| --- | --- | --- |
| `parameter`, `context` only | At install, upgrade, parameter change | No: it cannot change in between |
| The cluster (imports `vela/kube`) | Same | Yes, once the line installs |

```mermaid
sequenceDiagram
    participant CLI as vela crate deploy
    participant D as Decide
    participant S as Source v2-enabled
    participant CL as crate-line component
    participant API as cluster

    CLI->>D: parameter, context
    D->>D: evaluate enabled per line
    D-->>CLI: v2 on, reads vela/kube
    D->>S: SourceDefinition acme-web-v2-enabled<br/>(the same expression, parameter and context bound)
    CLI->>API: bootstrap (source), then the Application
    loop source refresh
        S->>API: vela/kube read (confined to the app's namespace)
        S-->>CL: enabled: true / false
        CL->>CL: install line v2's members, or keep them deprecated
    end
```

```mermaid
stateDiagram-v2
    [*] --> Decided
    Decided --> Off: false
    Decided --> On: true
    Off --> Decided: install / upgrade / parameter change
    On --> Deprecated: live false
    Deprecated --> On: live true
    On --> Decided: next decision
    Deprecated --> Decided: next decision
```

Decided against: a live turn-on for a line decided off (its auxiliary objects install ahead of its members, and only members are gated live; gating auxiliary objects live would rework every tier); the crate's own `enabled` live (nothing needs it yet); `enabled` as bool-or-string in the document (a separate `condition` key keeps the two explicit).

What the cluster found that unit tests didn't: `crate-line`'s `enabled` needs a default (admission evaluates with defaults only); a source binding is read as `source.<name>`, so names must be identifiers (`v2_enabled`); a crate with a conditional line must opt its Application in to expressions; a source's cache key is derived from its name, so a member is named as stored before it is read.

## Placement, hub and spoke

Placement is a field on the crate and on each line, in the document and every SDK builder. Placement and runtime tiers work as in 1.12; the prototype ran the placement suites with a joined spoke cluster:

```mermaid
flowchart LR
    subgraph Hub
        DEF[Definitions, Packages,<br/>functions server, templates]
        HUBOBJ[hub-marked objects]
    end
    subgraph Spoke
        NS["Namespace (namespaces tier)"]
        RT[runtime objects]
    end
    CA[crate Application] --> DEF
    CA --> HUBOBJ
    CA -->|"topology: spoke"| NS --> RT
```

Every hub object, definitions included, lands on the hub and not the spoke; every runtime object on the spoke and not the hub; for trees and for converted crates from Go and Rust.

## Addons carrying crates

An addon is a crate with install parameters plus the parts only addons have (metadata, schemas, views, config templates, notes). The SDK's `Addon` builder writes the whole thing, and `vela crate addon` writes it back as an addon directory:

```mermaid
flowchart LR
    PROG[addon program<br/>any SDK] -->|addon document| W[vela crate addon]
    W --> DIR["metadata.yaml, parameter.cue,<br/>template.cue, resources/,<br/>definitions/*.yaml (v2), schemas/,<br/>crates/&lt;crate&gt;/crate.json, files"]
    DIR -->|vela addon enable / type: addon| APP[addon Application]
```

Open: `vela addon enable ./dir` (the CLI's local path) renders no inline crates; only the `type: addon` component does.

<!-- code-links:begin -->
## Code

Pinned to the prototype at [`578105e45`](https://github.com/briankane/kubevela/commit/578105e450994717f55682a9b4a767451116b7fe) ([Design 08](08-code-map.md) maps the whole change).

### The document

| What | Where |
| --- | --- |
| `Document` | [`Document`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/document.go#L58) in [document.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/document.go) |
| `LineDocument` | [`LineDocument`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/document.go#L81) in [document.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/document.go) |
| Reading a document | [`ReadDocument`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/document.go#L307) in [document.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/document.go) |
| `ParseCrate`, tree or document | [`ParseCrate`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/parse.go#L52) in [parse.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/parse.go) |
| A tree as a document | [`TreeDocument`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/tree_document.go#L42) in [tree_document.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/tree_document.go) |
| SDK crate builder (Go) | [`pkg/definition/sdk/crate.go`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/crate.go) in [crate.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/definition/sdk/crate.go) |

### Deploying

| What | Where |
| --- | --- |
| Deciding conditions | [`Decide`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/decide.go#L94) in [decide.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/decide.go) |
| Bootstrap members | [`Bootstrap`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/service/render.go#L159) in [render.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/service/render.go) |
| Install component render | [`RenderInstall`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/service/render.go#L184) in [render.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/service/render.go) |
| The crate Application, in tiers | [`RenderApplication`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/service/render.go#L245) in [render.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/service/render.go) |
| `vela/crate` provider | [`Render`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/cuex/providers/crate/crate.go#L94) in [crate.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/cue/cuex/providers/crate/crate.go) |
| `vela crate deploy` | [`NewCrateDeployCommand`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/references/cli/crate-deploy.go#L225) in [crate-deploy.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/references/cli/crate-deploy.go) |

### Line conditions

| What | Where |
| --- | --- |
| Does a condition read the cluster | [`readsTheCluster`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/live_condition.go#L32) in [live_condition.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/live_condition.go) |
| The Source a live condition becomes | [`conditionSource`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/live_condition.go#L40) in [live_condition.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/live_condition.go) |
| `crate-line` component | [`vela-templates/definitions/internal/component/crate-line.cue`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/vela-templates/definitions/internal/component/crate-line.cue) in [crate-line.cue](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/vela-templates/definitions/internal/component/crate-line.cue) |
| `crate-line-installed` source | [`vela-templates/definitions/internal/source/crate-line-installed.cue`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/vela-templates/definitions/internal/source/crate-line-installed.cue) in [crate-line-installed.cue](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/vela-templates/definitions/internal/source/crate-line-installed.cue) |

### Addons

| What | Where |
| --- | --- |
| Inline crates in an addon | [`RenderInlineCrateComponents`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/addon/crate_inline.go#L199) in [crate_inline.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/addon/crate_inline.go) |
| Addon document, read | [`ReadDocumentDir`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/addon/document_read.go#L48) in [document_read.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/addon/document_read.go) |
| Addon document, written back | [`WriteDocumentDir`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/addon/document.go#L133) in [document.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/addon/document.go) |
| `vela crate addon` | [`NewCrateAddonCommand`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/references/cli/crate-addon.go#L34) in [crate-addon.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/references/cli/crate-addon.go) |

<!-- code-links:end -->

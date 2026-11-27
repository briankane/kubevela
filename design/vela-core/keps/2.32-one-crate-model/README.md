# KEP-2.32: One Crate Model

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)
**Builds on:** [KEP-2.13](../2.13-addons/README.md) (addons), [KEP-2.16](../2.16-source-definition/README.md) (sources), [KEP-2.20](../2.20-crate-versioning/README.md) (crates and API lines), KEP-2.25 (CueX packages)

Addons, CueX packages, X-Definitions and crates are one thing at different sizes: a versioned bundle of types, logic and resources that someone installs. Each grew its own format, its own authoring tool and its own installer. This KEP makes the **crate** the one unit of distribution, and everything else a **member** of one of its API lines, written against one schema per member kind, in any of six languages, through SDKs generated from those schemas.

Nothing changes for the people using a platform. An Application still names `type: acme-web/v1/web-service`; a definition still imports a package. What changes is what platform teams write, and how much of KubeVela they have to learn to write it.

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
│   ├── package    naming                 types and actions (KEP-2.25)
│   └── resources                         line-specific objects
└── line v2   enabled: <expression>       decided at install, then re-read live
    └── component  web-service
```

Every member is addressed by the crate, the line and its name. Every member is written against a schema that says what each of its fields means. Every author, in every language, produces the same data, and one reader in Go turns it into what KubeVela already runs.

## Problem

| | Definitions | CueX packages | Crates | Addons |
| --- | --- | --- | --- | --- |
| Format | Five CRDs, CUE template with conventions (`parameter`, `output`, comment markers) | Package CR, CUE templates, provider endpoint | `_crate.cue`, `v<N>/_version.cue`, `auxiliary/`, `definitions/` | `metadata.yaml`, `metadata.cue`, `parameter.cue`, `template.cue`, `resources/`, `definitions/`, `schemas/`, `views/` |
| Authored in | CUE, or Go through defkit | CUE, plus Go/wasm for the provider | CUE | CUE and YAML |
| Checked | At render, by whoever hits the branch | At import | At publish | At enable |
| Installed by | `vela def apply`, `vela def apply-module` | Registry pull | `vela crate deploy` | `vela addon enable` |
| Versioned by | DefinitionRevision, `@vN` | Major in the import path | Semver crate, API lines | Addon version |

Four formats means four things for a platform team to learn, four sets of conventions that drift apart, and four places a fix has to land. Some of the pain is structural:

- **Definitions are CUE with conventions on top.** A misspelt field, a wrong `context` read or a bad health path is valid CUE. It shows up when an Application happens to take that branch, in someone else's namespace.
- **defkit models CUE in Go.** About 22k lines of builder API that still leaks CUE text, covers definitions only, and has to track every CUE idiom by hand. Crates had to invent `type: "defkit"` and an `apiLine` import workaround because defkit cannot express a line.
- **Addons duplicate crates.** An addon's `template.cue` renders an Application from its parameters, which is what a crate's install does, with a different file layout and a different lifecycle. Since 1.12 a crate takes parameters of its own (`_crate.cue`'s `parameter`) and an addon passes them through `metadata.cue`, so the two already share half the model.
- **Packages stand apart.** A package's types are the most reusable thing a platform has, and they live outside the versioning and delivery model everything else uses.

## Goals

- One unit of distribution, the crate, with members of every kind: definitions, packages, resources and an install component over the crate's parameters.
- One schema per member kind that says what each field means, read by the engine, the checks and the SDK generators alike.
- Typed authoring in CUE, Go, TypeScript, Python, Kotlin (and Java through it) and Rust, all publishing the same document, with no CUE knowledge needed outside of CUE itself.
- Mistakes refused when authoring (by the language's own compiler) and when applying (by one Go reader), never first at render.
- Nothing new at runtime: a crate deploys as an Application, and its members render to the objects KubeVela already reconciles.
- Every existing format keeps working, side by side, until its owners move.

## Non-Goals

- Changing the Application API. Applications keep `type:`, `traits:`, `policies:` and `workflow:` as they are.
- New definition roles. Component, Trait, Policy, WorkflowStep and Source are the closed set; a role means controller code.
- Removing the legacy definition CRDs, the addon format or defkit in this KEP. Deprecation of each is a later decision.
- Replacing CUE as the runtime language.

## The Model

### Members

| Member | Schema | Renders to | Today's equivalent |
| --- | --- | --- | --- |
| Definition | `vela/definition`: one type per role (`#Component`, `#Trait`, `#Policy`, `#WorkflowStep`, `#Source`) | `definition.oam.dev/v2alpha1` `Definition` | ComponentDefinition and friends |
| Package | `vela/package`: types, actions (`#do`, `$params`, `$returns`), a provider binding | `Package` CR (KEP-2.25) | A hand-written Package |
| Resource | Kubernetes OpenAPI (built-in kinds) or a CRD's (through `vela def gen-types`) | The object itself | `auxiliary/`, addon `resources/` |
| Install component | `vela/definition`'s `#Component`, its params the crate's `parameter` | A component of the crate's Application, given the parameters as decided | Addon `template.cue` over `parameter.cue` |

### Crate and lines

A crate carries what KEP-2.20 and 1.12 give `_crate.cue` and `_version.cue` (name, semver version, `parameter`, `enabled`, `system` requirements, `kstatus`, `metadata`, `labels`, placement; per line `apiVersion`, `enabled`, `system`, `kstatus`, placement, and a published definition module as `source`), plus:

| Field | Meaning |
| --- | --- |
| `description`, `maintainers`, `categories` | Shown by `vela crate` and VelaUX |
| `requires.crates` | Other crates, with a version range. A member may read another crate's members by name (`import "acme-net/v2/policy"`, `type: acme-net/v2/gateway`). This is a dependency between crates, distinct from the ordering KEP-2.20 made structural. |
| `install` | A component member whose params are the crate's `parameter`: it renders the crate's objects from them, as an addon's `template.cue` does |
| `hooks.preApply`, `hooks.postApply` | Manifests to apply, optionally waited on. No scripts: a crate deployed through the render service runs on the cluster, not the installer's machine. |

### Names

Every member is addressed in KEP-2.20's Form 3, `crate/apiVersion/name`, and only so. A bare name never resolves to a member of a crate.

```yaml
components:
  - name: shop
    type: acme-web/v1/web-service
    traits:
      - type: acme-web/v1/scaler
```

Stored names follow KEP-2.20's derivation (`acme-web-v1-web-service`), with the crate labels, so the existing resolution and "use Form 3" refusal apply unchanged. A line may hold legacy definitions and members side by side; a name clash inside a line is refused.

Packages are the open naming question: KEP-2.25 imports them by path and major version (`import "acme.com/labels@v1"`). See [Open Questions](#open-questions).

### Line conditions

A condition is the `enabled` expression 1.12 already reads, on the crate or on a line: CUE over the crate's `parameter`, the injected `context` (cluster version, namespace) and read-only `vela/kube`. There is one way to write it, in a tree or in any SDK:

```cue
// v2/_version.cue
apiVersion: "v2"
enabled: parameter.edition == "enterprise" && context.cluster.kubernetesVersion.minor >= 30
```

1.12 decides it once, when the crate is installed or upgraded. This KEP keeps a line's condition live where it can change: one that imports `vela/kube` reads the cluster, so once the line installs, the crate's Application carries the same expression as a Source (KEP-2.16), with its `parameter` and `context` bound to the values the install decided with, and re-reads it as the source refreshes. A condition over `parameter` and `context` alone cannot change between two decisions and is not re-read. A line decided off waits for the next decision (an install, an upgrade, a parameter change), since its auxiliary objects install ahead of its members and only the members are held back live. The crate's own `enabled` is decided once.

In a crate document, and so in every SDK, the condition is the same CUE file under `condition` (`Line("v2").Condition(...)`), and a crate with no install component writes its schema under `parameter`, as `_crate.cue` does.

When a condition turns false, the line is kept deprecated as 1.12 keeps a line an addon leaves out (`deprecatedLines`, recorded as `addon:<addon>@<version>`): members stay and keep working while Applications use them, and nothing is removed automatically. The installer's `onlyLines` and `skipLines` narrow the candidates; each still needs its condition.

## Authoring

### One schema per member kind, with markers

Each schema is CUE, and comment markers on its fields say what they mean:

```cue
// +kind=component
// +context=component
#Component: {
    #Common
    workload: #Workload
}

#Status: {
    // +expr
    // +render=health
    healthy?: bool
    // +expr
    // +render=message
    message?: string
}
```

| Marker | Means |
| --- | --- |
| `+kind=<k>` | The role a type declares |
| `+context=<surface>` | The context the role's logic reads, from the context registry |
| `+header=<path>` | Copied to the stored object's header |
| `+render=<slot>` | Feeds a runtime slot: output, outputs, patch, patchOutputs, errs, legacyErrs, health, message, details, kstatus, run |
| `+params` | Holds the member's parameters |
| `+expr` | Takes a runtime expression of its type |
| `+builtin` | A type KubeVela supplies, mirrored by every SDK |

The engine interprets markers over a fixed slot vocabulary. SDKs are generated from types plus markers. A feature that is a header path or a slot is a field and a marker and nothing more: 1.12's `appliesToComponents` (`+header=attributes.appliesToComponents`), `replaces` (`+header=replaces`), `legacyErrors` (`+render=legacyErrs`) and `status.kstatus` (`+render=kstatus`) went in that way. A parameter's `ui` list holds its `+ui:` hints, written back as the comments VelaUX reads. Logic stays CUE at runtime: there is no builder DSL modelling CUE in another language.

### The crate document

Every language publishes one JSON document:

```json
{
  "crate": "acme-web", "version": "1.4.0",
  "system": {"velaVersion": ">=1.13"}, "requires": {"crates": {"acme-net": "^2"}},
  "install": {"kind": "component", "params": [...], "workload": {...}},
  "auxiliary": [...],
  "lines": {
    "v1": {"members": [{"kind": "component", "name": "web-service", "spec": {...}}]},
    "v2": {"condition": "enabled: parameter.edition == \"enterprise\"\n", "members": [...]},
    "v3": {"source": {"name": "acme-web-defs", "version": "^3"}}
  }
}
```

A Go reader turns it into the model `vela crate publish` already builds from a source tree, so publishing and deploying are unchanged. CUE authors keep the tree.

### Six languages, one shape

```go
crate := sdk.Crate{Name: "acme-web", Version: "1.4.0",
    System: sdk.System{Vela: ">=1.13"}, Requires: sdk.Requires{Crates: sdk.Deps{"acme-net": "^2"}}}
crate.Install(settings) // a component; its params are the crate's parameter

v1 := crate.Line("v1")
v1.Package(naming)
v1.Component(webService)
v1.Trait(scaler)
v1.Resource(sdk.NewConfigMap(...))

crate.Publish()
```

A component in TypeScript, typed end to end, with no CUE:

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

The same in Go, Python, Kotlin and Rust differs only in each language's idiom. Kubernetes kinds, a CRD's kinds (`vela def gen-types`), package actions (`vela cuex gen`) and the context are all generated types, so a misspelt field, a count used as an image, or a status read of `readyReplica` does not compile.

### Checked twice

| When | By | Catches |
| --- | --- | --- |
| Authoring | The language's compiler (go build, tsc, mypy, kotlinc, rustc) | Wrong field, wrong type, a patch on a component, a param read that doesn't exist |
| Applying | One Go reader, at `vela crate publish` and at admission | Everything above for CUE authors; context reads against the role's surface; status reads against the output's type; every branch opened with concrete samples, so a mistake under an `if` is refused before anyone sets the parameter that reaches it |

## Runtime

A crate deploys as an Application (KEP-2.13 Design 03). Its parameters, as the installer set them over their defaults, are its install component's properties. It renders:

- a `Definition` per definition member, rendered by the legacy engine of its role with the prepared program, so traits, policies and workflows meet it exactly as they meet a legacy definition today;
- a `Package` per package member;
- its resources, through 1.12's tiers: hub and runtime placement, kstatus gates, the namespaces a runtime tier needs;
- its install component;
- a Source per conditional line.

Health, GC, placement, drift correction and deprecation are existing Application mechanisms. No new controller is needed beyond the Definition controller (revisions, the published parameter schema) and admission.

### Definitions

| Piece | Behaviour |
| --- | --- |
| `Definition` | `definition.oam.dev/v2alpha1`, one kind for every role. Spec: role, name, header (from `+header`), params in declared order, slots, helpers, body, run. |
| Admission | Rebuilds the source from the spec and reads it: the spec must equal what its own body says, and every apply-time check runs. |
| `DefinitionRevision` | `definition.oam.dev/v2alpha1`, per change: revision, hash, role, the spec snapshot, the synthesized legacy form and the runtime program. A crate member's version is the crate's, set by the Application that installs it, so a revision pin on a Form 3 type is refused as 1.12 refuses it (`--allow-crate-revision-pins` aside). |
| ApplicationRevision | Records the synthesized legacy definition from the revision that rendered, so its CRD does not change. |
| Parameter schema | Published from the param data to the ConfigMap VelaUX and the CLI already read, `+ui:` hints included. |
| Confinement | A Definition is confined as 1.12 confines a legacy one: its reads stay in the Application's namespace unless a `--legacy-*` flag lets them through, and `legacyErrors` says what that flag lets through. |

### Packages

A package member is the types and actions a definition imports, plus its provider binding (CUE-only, wasm or server, as KEP-2.25 defines). Its SDK form is the same generated bindings the definitions use, so a crate's own package is typed for the crate's own definitions in the same build.

### Parameters

A crate's `parameter` is its one schema: its conditions read it, its install component takes it, VelaUX draws its form from it. An addon's `parameter.cue` stays the addon's own, and `metadata.cue` passes the crate what it needs (`crates: "acme-web": parameters: team: parameter.team`), as 1.12 does. An addon written by an SDK writes both files, and its `template.cue` becomes the crate's install component.

## Tooling

| Command | Does |
| --- | --- |
| `vela crate init --lang go\|ts\|py\|kt\|rs\|cue` | Scaffolds a crate |
| `vela crate publish <dir \| crate.json>` | Reads, checks and pushes |
| `vela crate deploy <crate> --version --lines --types --set` | Installs; selects lines and roles; sets the crate's parameters |
| `vela def gen-types -f crd.yaml --lang` | Typed kinds from a CRD |
| `vela cuex gen -f package --lang` | Typed bindings for a package outside the crate |
| `vela crate convert <addon \| defkit module \| definitions>` | Converts a legacy format, proved against its own tests |

## Migration

Every existing format keeps its reader and runs side by side. Conversion is per format, and each conversion is proved the way the prototype proved definitions: the converted form must pass the original's own tests.

| From | To | Proof |
| --- | --- | --- |
| Legacy definitions | Definition members | The definition's `_test.cue` |
| defkit modules | Crates in Go | The same tests, through the generated SDK |
| Addons | Crates with an install component | The addon's rendered Application, equal before and after |
| Packages | Package members | The package's own tests and its consumers' renders |

## Phases

| Phase | Delivers | Usable alone |
| --- | --- | --- |
| 1 | Definitions inside crates: Form 3 names, crates in every SDK, admission, the name rule, DefinitionRevision, revisions in ApplicationRevisions, live line conditions | Yes: crates of definitions, typed in six languages |
| 2 | Packages as members | Yes: a crate's own types and actions |
| 3 | Addons as crates with an install component; the catalog converted | Yes: catalog addons as crates |
| 4 | defkit retired behind the generated SDKs | |

## Prototype

A prototype on a spike branch proves phase 1's core:

- the `vela/definition` schema and markers, the `Definition` CRD, and an engine behind `definition.AbstractEngine`;
- 79 of the 91 shipped definitions ported, each passing its own shipped tests; ten wait on parameter alternatives (oneOf), and two are the crate-line sources the prototype adds;
- the same 79 generated in Go, TypeScript, Python, Kotlin and Rust, 395 of 395 passing, with no CUE in any generated port;
- typed Kubernetes kinds, typed CRD kinds through `vela def gen-types`, typed package bindings, typed action results;
- a 2.0 component, a legacy trait, a legacy step and a 2.0 step in one Application, running on a cluster.

## Alternatives Considered

| Alternative | Why not |
| --- | --- |
| Keep four formats, improve each | Four conventions keep drifting; a fix lands four times; nothing is typed across them |
| Extend defkit to crates and packages | Its cost is modelling CUE in Go, which grows with every idiom and still leaks; it stays one language |
| jsii for multi-language SDKs | No generics in the public API (`Ref<T>`, `Expr<T>`), a Node runtime for every language, and the SDKs here are thin by design |
| CDKTF's approach as is | Deprecated December 2025; the idea worth keeping (any language to a schema through an intermediate) is the one this KEP takes |
| A CRD and controller per member kind | KEP-2.13 Design 03 shows the residual controller job is render-an-Application, which a component already does |
| Open, user-defined roles | A role without controller code to use it has no meaning |

## Open Questions

1. **Package names.** KEP-2.25 imports packages by path and major (`acme.com/labels@v1`); crates address members as `crate/apiVersion/name`. Options: a package member is imported by its Form 3 name; a package member declares the KEP-2.25 path it publishes under; or both, with one canonical. Must keep "one name, one thing".
2. **Where crate-wide types live.** A type shared by every line (a crate's `#Probe`) is either a package member of each line or a crate-level member outside the lines.
3. **Selection gaps.** `--types` can leave a member pointing at an unselected one (a trait's `appliesTo`). Refuse the selection, or warn.
4. **Dependency resolution.** A missing required crate: refuse the install, or install it.
5. **The `definition.oam.dev` group.** `core.oam.dev/Definition` is taken by kubevela/pkg's internal definition storage. Reconcile the two, or keep the new group.
6. **Exact contract checks.** KEP-2.20's parameter contract check is a best-effort AST comparison for legacy definitions. For members it can be exact, comparing parameter data. Worth making the default for members.

> **Early concept draft.** This KEP is an early-stage exploration. It is incomplete and may be inaccurate, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour.

# KEP-2.41: DefinitionSchema

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)
**Builds on:** KEP-2.32 (one crate model), [KEP-2.20](../2.20-crate-versioning/README.md) (crates and API lines)
**Related:** KEP-2.25 (CueX packages), KEP-2.27 (CUE schema compatibility), KEP-2.35 (schema-attached traits), KEP-2.36 (projects and tenants), KEP-2.37 (one access model)

### Introduction

KEP-2.32 has every definition written against one schema: a CUE type per role (`#Component`, `#Trait`,
`#Policy`, `#WorkflowStep`, `#Source`), with comment markers on its fields that say where each one goes. The
engine reads the markers to check a definition and write its runtime program, and the SDK generators read
the same schema to give every language its types.

Today that schema is a file compiled into vela-core. This KEP makes it a cluster object, `DefinitionSchema`,
so a platform can read the schema its cluster checks definitions against, version it, add its own rules to
a role, and generate SDKs from what the cluster actually runs.

### Background

#### What the schema does

| Reader | What it takes from the schema |
| --- | --- |
| Apply and admission | The role's type, closed, so a misspelt field is refused; the `+context` surface, so a misspelt `context.x` read is refused |
| The engine | `+header` and `+gvk` build the stored header; `+render` feeds the runtime slots (output, outputs, patch, patchOutputs, errs, health, message, details, run); `+params` and `+parameter` hold the parameters |
| Conversion | A role's computed parts, CUE reading `_def` (a component's workload kind from its resource), and the wiring of parameters to values |
| SDK generators | Types and markers to Go, TypeScript, Python, Kotlin and Rust: a definition type per role, the builtin types (`+builtin`), which fields take expressions (`+expr`) |

The markers are a closed vocabulary in Go. An unknown marker or slot is refused when the schema loads.

#### Why embedded is not enough

1. **The shape of a role moves with vela-core releases.** A new optional field on `#Trait`, or a narrower
   type, waits for a release, and every cluster on that release gets it whether it wants it or not.
2. **A platform cannot add its own rules to a role.** "Every component names its team" is written into
   each definition today, or into a validating policy outside KubeVela. Neither is typed in the SDKs.
3. **Nothing can ask the cluster which schema it runs.** SDK generation, VelaUX's forms and `vela def lsp`
   take the schema from whatever binary they were built with. A hub on one version and a laptop on another
   disagree about what a valid definition is, and nothing says so.
4. **A definition does not say which schema checked it.** Two definitions applied a release apart were
   checked against different schemas, and the revision cannot tell them apart.

#### Prior art

| What | Where | Relevance |
| --- | --- | --- |
| `cue.oam.dev/v1alpha1` Package | kubevela/pkg | CUE files keyed by name under an import path, loaded into the compilers. The shape a schema's CUE could take. |
| `core.oam.dev/v1alpha1` Definition | kubevela/pkg `apis/oam/v1alpha1` | `{type, templates, attributes}`: a directory of CUE files as an object. Also why KEP-2.32 uses `definition.oam.dev`. |
| ConfigTemplate | `config.oam.dev` | A schema held as a CR and checked at admission (KEP-2.18) |
| CRDs | Kubernetes | A schema as an object, served back to clients, with a version per shape |

### Goals & Non-Goals

**Goals**

- The schema a cluster checks definitions against is an object anyone with read access can see.
- A platform can extend a built-in role with its own rules: required fields, narrower types, defaults. Its
  definitions are checked against them on write, and its SDKs are typed by them.
- A schema version is immutable. A definition's revision records the schema version that checked it.
- One source for apply, admission, the engine, the SDK generators, VelaUX's forms and `vela def lsp`.
- Offline tooling keeps working with no cluster: the built-in schema still ships in the binary.

**Non-Goals**

- **New roles.** Roles stay a closed set in Go: a role with no controller code to use it means nothing. A
  schema names a role; it cannot invent one.
- **New markers or slots.** The vocabulary is Go's. A schema uses it; it does not extend it.
- **Typed expressions.** Expression fields stay CUE (or CEL, separately).
- **Legacy X-Definitions.** Giving `ComponentDefinition` and friends built-in schemas, with the identity as
  their conversion, is a natural follow-on, left open below.

### Proposal

#### The object

```yaml
apiVersion: definition.oam.dev/v2alpha1
kind: DefinitionSchema
metadata:
  name: vela-definition-v1         # cluster-scoped
spec:
  path: vela/definition            # the import path definitions use
  version: v1                      # with path, unique; the spec is immutable once written
  extends: ""                      # another DefinitionSchema this one refines
  templates:                       # one CUE package, as a Package holds it
    schema.cue: |
      package definition
      // +kind=component
      // +context=component
      #Component: {
        #Common
        workload: #Workload
        ...
      }
      ...
  conversions:                     # per role: what conversion computes rather than maps
    component:
      header.cue: |
        header: attributes: workload: { ... }
status:
  observedGeneration: 1
  roles:                           # what the controller read from the markers
  - role: component
    type: "#Component"
    context: component
    slots: [outputs, errs, health, message, details]
  conditions:
  - type: Ready
    status: "True"
```

#### Who reads it

| Reader | Today | With DefinitionSchema |
| --- | --- | --- |
| `Definition` admission | The embedded schema | The schema its import resolves to |
| Engine (`Read`, `Synthesize`) | The embedded schema | Same, passed in rather than a package variable |
| `DefinitionRevision` | Nothing recorded | `spec.schema: {name, hash}` |
| SDK generators | The embedded schema | `--schema <name>` from the cluster, or a file; the built-in copy by default |
| VelaUX, `vela def lsp` | The binary they were built with | The cluster's |

The runtime program a definition stores already carries an open copy of the schema it was checked against,
so a revision renders on its own, on any cluster. Spokes never need the DefinitionSchema.

#### The built-in schema

vela-core ships `vela-definition-v1` in its binary, as it does today, and applies it on start, the way it
applies its built-in definitions. The controller owns it: writes from anyone else are refused, and a drifted
copy is put back. Offline tools (`vela def apply --dry-run`, `vela crate publish`, the SDK generators) read
the embedded copy unless told otherwise.

A change to the built-in schema ships as a new version (`vela-definition-v2`) beside the old one, never as an
edit, so a definition checked against v1 stays checkable.

#### Platform schemas

A platform schema refines a built-in one. It names its parent in `spec.extends`, and its types unify with
the parent's:

```cue
package definition

import base "vela/definition"

// +kind=component
// +context=component
#Component: base.#Component & {
	// +header=labels."acme.com/team"
	team!: string
	// +header=labels."acme.com/cost-centre"
	costCentre!: =~"^CC-[0-9]{4}$"
}
```

| Rule | Why |
| --- | --- |
| Add-only over the parent: new fields, narrower types, defaults. Nothing removed or loosened | A definition valid against the platform schema is valid against its parent, so the engine's own reading of the role holds. Checked with KEP-2.27's compatibility machinery. |
| A new field needs a marker that places it (`+header`, `+template`), or is a check only | Every field ends up somewhere the engine already knows |
| The `+kind` and `+context` of each role stay the parent's | The role and its context are Go's |

A definition picks its schema by import path, as it imports any package:

```cue
import definition "acme.com/definition"

web: definition.#Component & {
	team:       "payments"
	costCentre: "CC-0042"
	...
}
```

#### Admission of a schema

| Check | How |
| --- | --- |
| Every CUE file is within the nesting limit | `pkg/cue/nesting`, as definitions, addons and a revision's ancestor definitions are held to it |
| Every marker and slot is known | As the loader does today |
| Every `+kind` names a Go role; every `+context` a registered surface | Against the role table and the context registry |
| Conversions compile against the schema | Compiled together on write |
| `extends`: add-only over the parent, and every level of the chain checked | KEP-2.27; each parent is read and held to the same limits, as `spec.extends` on definitions does since #8009 |
| The SDK generators can model it | The generators' model built on write, so a shape no SDK can express is refused here, not in a build |
| `spec` is unchanged on update | Versions are immutable; a change is a new object |

Who may create one is KEP-2.37's question: a DefinitionSchema changes what every definition importing it may
say, so it is a platform grant, not a project one.

#### Risks

- **Cost on every write.** Admission compiles the schema with each definition, as apply does now. Compiled
  schemas are cached by hash.
- **A platform schema that is valid CUE but awkward in some language.** Caught by building the generators'
  model at admission, above.
- **Two copies of the built-in schema** (binary and object). The binary is the source; the object is
  reconciled from it.

#### Alternatives considered

| Alternative | Why not |
| --- | --- |
| Keep the schema embedded | The four problems in Background stay |
| Store the schema as a `cue.oam.dev` Package | Reuses loading and import paths, but markers, conversions, the role table and the add-only rule are not a Package's job, and a Package is importable at render by anything. Possible as the storage under a DefinitionSchema; open below. |
| One object per role | `#Base`, `#Parameter`, `#Status` and the builtins are shared by every role; splitting them means cross-object references for the common case |
| Platform rules as admission policies (Kyverno, ValidatingAdmissionPolicy) | Untyped in the SDKs and invisible to `vela def lsp`; the rule lives apart from the schema it constrains |

#### Open questions

1. **Scope.** Cluster-scoped here. Tenants with their own house rules (KEP-2.36) would want namespaced
   schemas, or a tenant-level default.
2. **How a definition picks its schema.** By import path only, or also a namespace or crate default, so
   authors keep writing `vela/definition`.
3. **Legacy kinds.** Give `ComponentDefinition` and the rest built-in schemas whose conversion is the
   identity, so the loader has one path. Now, or with their deprecation.
4. **Package underneath.** A DefinitionSchema could render a `cue.oam.dev` Package for its CUE and keep only
   the role table and conversions itself.
5. **The group.** `definition.oam.dev` follows KEP-2.32's open question on `core.oam.dev`.

### Examples

**A definition missing a field its platform schema requires**

```console
$ vela def apply web.cue
Error: web: acme.com/definition@v1 #Component: team: field is required but not present
```

**The generated Go type for the platform's component**, from `vela def gen-sdk --schema acme-definition-v1 --lang go`:

```go
// ComponentDefinition is a definition of the component role, under acme.com/definition v1.
type ComponentDefinition struct {
	Name       string
	Team       string // required
	CostCentre string // required, ^CC-[0-9]{4}$
	Params     Params
	Workload   Workload
	// ...
}
```

### Progress / Timeline / Milestones

| Phase | Delivers | Usable alone |
| --- | --- | --- |
| 1 | The engine takes its schema as a value, not a package variable; the `DefinitionSchema` CRD; the built-in schema applied on start; admission of a schema | Yes: the cluster's schema is readable |
| 2 | Definition admission and the engine resolve the schema by import; `DefinitionRevision` records it | Yes: revisions say what checked them |
| 3 | Platform schemas: `extends`, the add-only check, header placement of new fields | Yes: house rules, typed |
| 4 | SDK generators, VelaUX forms and `vela def lsp` read the cluster's schema | |

### Prototype

The spike branch for KEP-2.32 holds the embedded schema this KEP turns into an object, and everything that
reads it:

| Piece | Path |
| --- | --- |
| The schema, types and markers | `pkg/definition/structured/schema.cue` |
| Conversion parts | `pkg/definition/structured/schemas/` (`wire.cue`, `component/header.cue`) |
| Marker loader and slot vocabulary | `pkg/definition/structured/markers.go` |
| Reading and checking a definition | `pkg/definition/structured/read.go` |
| The runtime program, with its open schema | `pkg/definition/structured/synth.go` |
| A definition type per role, five languages | `pkg/definition/structured/gen_roles.go` |
| The `Definition` API | `apis/core.oam.dev/v2alpha1/definition_types.go` |

It proves the schema can drive apply, admission, the engine and five SDKs from one file: all 91 shipped
definitions convert to it, the ported ones pass their own shipped tests, and the same ports are generated
in Go, TypeScript, Python, Kotlin and Rust from the schema's types and markers. It has no DefinitionSchema object, no platform schemas and no schema recorded on revisions.

Rebased onto master, it took in five definition features that landed meanwhile. Where the legacy form was a
header path or a template slot, the feature is a field and a marker in `schema.cue` and nothing else:

| Feature | Schema field | Beyond the field |
| --- | --- | --- |
| A trait limited to component types (#7941) | `#Trait.appliesToComponents`, `+header=attributes.appliesToComponents` | Nothing |
| Older names a definition takes over (#7790) | `#Base.replaces`, `+header=replaces` | Stamping the labels resolution reads on the installed object |
| Refusals a `--legacy-*` flag lets through (#7925) | `legacyErrors`, `+render=legacyErrs` | A new slot name |
| kstatus health (#7790) | `#Status.kstatus`, `+render=kstatus` | Written into the health policy beside `isHealth`, and counted when set under an `if` |
| VelaUX form hints (#7830) | `#Parameter.ui` | Written as `+ui:` comments, and a `ui(...)` modifier in each SDK |

The last two are the cost of a legacy form that is not a path: comments, and a field read inside another
program. A platform schema's new fields are placed by `+header` or `+template`, or only check, so they are
always of the first kind.

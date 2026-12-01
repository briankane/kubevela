# KEP-2.33: Addons Conditioned on Their Parameters

**Status:** Drafting
**Target:** KubeVela 1.12, alongside crates
**Parent:** [vNext Roadmap](../README.md)
**Issue:** [kubevela/kubevela#7778](https://github.com/kubevela/kubevela/issues/7778)
**Builds on:** [KEP-2.13](../2.13-addons/README.md) (addons), [KEP-2.20](../2.20-crate-versioning/README.md) (crates, API lines, line deprecation)
**Sits beside:** KEP-2.32 (One Crate Model), see [Relationship to KEP-2.32](#relationship-to-kep-232)
**Repos:** kubevela/kubevela (`pkg/addon`, `pkg/crate`, `pkg/cue/condition`, the `crate` component, `vela addon`), kubevela/velaux (addon page, enable and upgrade forms), kubevela/catalog (`hack/addon-optional`, `hack/addon-docs`, the addons), kubevela.github.io (addon authoring docs)

What an addon installs often depends on how it is enabled, but only its `template.cue` and `resources/` can see the
parameters. This KEP adds an optional `metadata.cue` beside `metadata.yaml`. It names the addon's **scenarios**, each
a way the addon can be enabled with a `when`, a CUE expression over `parameter`; the entries in it
(a dependency, a system requirement, a definition, a crate's API line) each name the scenarios they apply in. Every
scenario is evaluated once the parameters are validated and before anything is installed.

```cue
// metadata.cue
scenarios: {
	flux: {label: "Installed with Flux", when: parameter.installWith == "flux", example: parameter: installWith: "flux"}
	"crossplane-1": {label: "Crossplane 1.x", when: parameter.version =~ "^[^0-9]*1([^0-9]|$)", example: parameter: version: "1.20.15"}
	"crossplane-2": {label: "Crossplane 2.x or later", when: parameter.version =~ "^[^0-9]*[2-9]([^0-9]|$)", example: parameter: version: "^2"}
}
dependencies: [
	{name: "fluxcd", version: ">=4.0.0", scenario: "flux"},
]
requirements: [
	{kubernetes: ">=1.31.0", scenario: "crossplane-2"},
]
crates: crossplane: lines: {
	v1alpha1: scenario: "crossplane-1"
	v2alpha1: scenario: "crossplane-2"
}
```

`when` and the values an addon passes a crate's parameters are the only expressions in the file. Everything else is
static data, so the CLI, VelaUX and the doc generator can list every scenario and every entry under it without any
parameters. `metadata.yaml` keeps the name, the
version and the `system.vela` floor, which is what older KubeVela reads, and older KubeVela ignores `metadata.cue`.

It ships in 1.12, as its own PR: `pkg/addon` and the `crate` component on the KubeVela side, the addon page and forms
on the VelaUX side. No new CRD.

## Problem

### How an addon is read and installed today

`vela addon enable`, `vela addon upgrade` and VelaUX all go through `pkg/addon` (`EnableAddon` → `Installer.enableAddon`);
the `addon` component goes through `pkg/addon/service`:

```
load              metadata.yaml       yaml.Unmarshal into Meta (Dependency is {name, version}; system is {vela, kubernetes})
                  definitions/        every .cue and .yaml file, unread beyond its extension
                  crates/             inline crates parsed; _imports.cue read as literal data
                  parameter.cue       kept as text
                  │
check system      checkAddonVersionMeetRequired(Meta.SystemRequirements)       no parameters involved
                  │
dependencies      installDependency: returns after the first one it installs (#7783)
                  │
render            RenderApp: parameter.cue unified with the args, template.cue + resources/   first time parameters are read
                  RenderDefinitions: every file in definitions/
                  crate components: every line the crate's literal `enabled` leaves on
                  │
apply             Application, definitions, schemas, views, args Secret
```

Two things follow. **Parameters are first validated at render**, after dependencies are already installed, so a typo
in an argument can leave a dependency enabled and the addon not. And **only the template sees them**, so nothing else
can vary with them.

### Scenarios from the catalog revamp

| Scenario | Example | What addons do today |
| --- | --- | --- |
| A definition only when a parameter is on | cert-manager's `cert-manager-default-issuer` with `namespaceIssuers=true`; KServe's `llm-inference-service` with `llm=true` | `optional/<param>/` rendered into `resources/` as a component, guarded by the parameter (catalog `hack/addon-optional`) |
| Definitions that differ by version | Crossplane 1 and 2 ([kubevela/catalog#830](https://github.com/kubevela/catalog/pull/830)): `crossplane-xrd` has a body per major, `crossplane-activation-policy` exists only on 2 | `conditional/<name>.cue` with a `// +if` marker, generated into `resources/conditional.cue` the same way |
| A dependency for one installer only | `installWith=flux` needs Flux 2.3 or later; `installWith=argo` needs Argo CD | Docs only |
| A dependency for one feature only | KServe's LLM path needs Gateway API and Envoy Gateway; Kueue's `hamiQuotas` needs HAMi | Docs only |
| Requirements that differ by version | A Kubernetes floor that is higher on a tool's newer major | One `system` floor for the whole addon, the highest |
| A different chart or setting per mode | KServe: the `vela` installer uses the minimal CRD chart (#7782), Flux the full one | In the template; works today |
| Showing what will be installed | VelaUX lists every definition an addon ships | It can't tell which apply for the parameters chosen |

Rendering definitions into `resources/` installs the right ones, but they stop being definitions to the tooling: the
doc generator only reads `definitions/`, VelaUX's addon page doesn't list them, and they skip the definition path
(ownership, the definition-name conflict check).

## Goals

- An addon names the ways it can be enabled (its scenarios) once, and every conditional entry refers to them by name.
- A dependency is required and installed only when its condition holds.
- A system requirement is checked only when its condition holds.
- A definition, or a crate's API line, is installed only when its condition holds, and stays a definition everywhere
  else (docs, VelaUX, conflict checks, `vela def test`).
- Crates stay independent of addons: an addon can narrow which of a crate's lines install, never widen them.
- Parameters validated before anything touches the cluster.
- The CLI and VelaUX list every entry with its condition without parameters, and show what applies for the parameters
  chosen, before enabling and on upgrade.
- Upgrades re-evaluate: something that stops applying is removed, or kept and deprecated while in use.
- An addon can say which version moves an upgrade may make, and which need acknowledging.
- Older addons unchanged; older KubeVela refuses a new addon cleanly rather than installing the wrong thing.

## Non-Goals

- Conditions that watch the cluster live. "Does this cluster support it" is KEP-2.32's line conditions. Here the
  person enabling the addon decides, through its parameters. What the cluster serves (a Gateway API
  implementation, Argo CD put in outside KubeVela) is a parameter too: see [No discovery](#no-discovery).
- Changing the template. A chart per mode (KServe) is already the template's job and stays there.
- Passing parameters to a dependency (issue question 6). A dependency is required, not configured: two addons
  wanting different settings on one shared fluxcd has no good answer, and the dependency's own enable is where its
  settings belong.
- Disabling a dependency that stops applying. Something else may use it.
- Conditions on `resources/` or `template.cue`, which see the parameters already.

## Design

### Two files, one addon

| File | Holds | Read by |
| --- | --- | --- |
| `metadata.yaml` | Name, version, description, tags, unconditional `dependencies`, `system.vela` and `system.kubernetes` floors, `system.featureGates`, everything it holds today | Every KubeVela version |
| `metadata.cue` (optional) | `scenarios`, and the entries that name them: `dependencies`, `requirements`, `definitions`, `crates`; plus `upgrades` and the parameters each crate takes | KubeVela with this KEP; older versions skip it |

The two merge: `metadata.cue`'s dependencies are added to `metadata.yaml`'s, its conditional requirements are added to
the floors. An entry in `metadata.cue` that names no scenario always applies, though anything unconditional is better in
`metadata.yaml`, where every reader sees it. Name, version, the floors and the other `metadata.yaml` fields are refused
in `metadata.cue`: they are what an older KubeVela needs to see.

#### Conditions as data

| Rule | Why |
| --- | --- |
| A condition is a named scenario: `scenarios.<name>: {when, label?, description?, hidden?, qualifier?, example?}` | One condition, written once, shared by every entry it applies to; "Installed with Flux" reads the same on a dependency and a requirement |
| `when`, and the values in `crates.<crate>.parameters`, are the only expressions in the file; every other field must be static | The listing reads every scenario's `when` source and every entry's fields without evaluating anything |
| An entry names its scenarios with `scenario: "flux"` or `scenario: ["flux", "argo"]`, and applies when any of them holds | So `dependencies[1]`, `requirements[0]` and `crates.crossplane.lines.v2alpha1` are each one entry, and an `or` across scenarios needs no new scenario |
| An `if` field anywhere is refused, naming the path and pointing at `scenario` | The earlier draft's shape; refusing it is clearer than ignoring it |
| A scenario name is a DNS label; naming an undeclared scenario is refused at load | A misspelt reference would otherwise make an entry quietly unconditional or never apply |
| No comprehensions (`if x {...}`, `for`), no imports | A comprehension hides the entry until it is evaluated, which is exactly what the listing can't do |
| `label` names a listed scenario, `description` a sentence more | VelaUX and the docs show "Crossplane 2.x or later" rather than a regex; the expression otherwise |
| `hidden: true` marks a scenario that combines others | Docs and forms list its entries under the scenarios it reads rather than as a choice of its own; its `qualifier` says what it adds to them ("with the Envoy Gateway the addon installs"); `label` is refused on a hidden scenario and `qualifier` on a listed one |
| `example` is a parameter set under which the scenario holds | Lint and `vela def test` check every scenario holds under its example; nothing installs from it |
| `system` in `metadata.cue`, an example's `apis` and a `requirements` entry's `api` are refused at load, pointing at a parameter | See [No discovery](#no-discovery) |

The file is parsed, not evaluated, by `addon.ParseConditions`; each `when` is parsed by `condition.ParseExpression`
against the addon's scope and evaluated later, against the plan's inputs, by the same package.

### The shared condition evaluator

One evaluator backs every condition in this KEP and every crate `enabled`: `pkg/cue/condition`. Each caller states a
`Scope` (the roots a condition may read, the packages it may import, the parameter schema its paths must exist in), so
what a condition reads is checked when it is parsed.

```
                     load (no parameters)                                plan (per enable or upgrade)
                     ────────────────────                                ───────────────────────────
metadata.cue ──► addon.ParseConditions ──► Conditions{Scenarios, entries} ─┐
                   each when: condition.ParseExpression(scope)              │   Inputs{
                   scope: root parameter                                    ├──►   Parameter: args over parameter.cue defaults
                          no imports                                        │   }
                          Parameters: parameter.cue                         │
                   refuses: other identifiers,                              │        │
                            undeclared parameter.<path>,                    │        ▼
                            non-static fields, if                           └──► addon.PlanAddon ──► Plan: each scenario's
                                                                                        │              result, and what applies
                                                                            *condition.Error{Where, Field, Source, Err}
```

| Rule | Why |
| --- | --- |
| Addon conditions read `parameter`, nothing else | `parameter` is what the person asked for, and the same arguments give the same plan on any cluster. KubeVela and Kubernetes versions and feature gates stay requirements (`system` in `metadata.yaml`, `requirements` in `metadata.cue`), not conditions |
| `parameter` is the args over `parameter.cue`'s defaults, exactly what `resources/` see | One meaning of `parameter.x` in the whole addon; a defaulted parameter is set |
| Every `parameter.<path>` read must be declared in `parameter.cue`, refused at load otherwise | A misspelt parameter would otherwise make a condition quietly false |
| A term that reads a parameter left unset (and with no default) is false; the rest of the expression still counts | `parameter.a == "x" \|\| parameter.b` is true when `a` is `"x"` and `b` is unset; `parameter.llm == true` and `!parameter.llm` are both false when `llm` is unset. In CUE `==` on a missing field is an incomplete error and `&&` does not short-circuit, so authors couldn't guard it in the expression; the evaluator does it per term |
| Any other error, or a non-`bool`, refuses the enable with a `*condition.Error` naming the scenario and the expression: `metadata.cue: scenarios.hami: when parameter.hamiQuotas: not a bool (found "yes")`. A crate's `enabled` names its file and field instead: `v2/_version.cue: enabled: ...` | |
| Crates use the same package with their own scope (below) | One meaning of "condition" across addons and crates |

### Where conditions go

| Block | Entry | No `scenario` means |
| --- | --- | --- |
| `dependencies` | `{name, version?, scenario?}` | Always applies |
| `requirements` | `{vela?, kubernetes?, featureGates?, scenario?}`, at least one of the three | Always checked |
| `definitions` | `{name, scenario?}`, naming a definition the addon ships: its object name (`definitions/` or `godef/`), or a member of an inline crate as `crate/line/name`, `crate/*/name` (that member in every line) or `crate/line/*` (every member of a line) | Unnamed definitions always apply |
| `crates.<crate>.lines` | Keyed by line, `<line>: {scenario?}`; a list is refused, naming the keyed form | An unlisted line stays as the crate decides |
| `crates.<crate>.parameters` | A struct of values for the crate's parameters, each a literal or an expression over `parameter` | The crate's defaults |

A crate's members are narrowed through the top-level `definitions`, not under `crates`: `crates.<crate>.definitions` is
refused, pointing at the `crate/line/name` spelling. Two `definitions` entries that could select the same definition
(the same name twice, or `crate/*/name` beside `crate/v1/name`) are refused at load; one entry lists every scenario it
needs. Members of an imported crate can't be selected: an imported crate installs whole lines, so select its lines.

`schemas/`, `views/` and `config-templates/` (issue question 4) follow their definition: a definition's UI schema is
skipped when its definition is. Views and config templates are not definitions and aren't conditioned in 1.12; none
of the catalog scenarios needs it.

The same addon may list a dependency twice under different scenarios (`fluxcd >=2.3.0` for flux, a newer range for a
feature that needs it); every entry that applies must be met.

#### Dependencies

```cue
// addons/kserve/parameter.cue (in part)
parameter: {
	installWith: *"vela" | "flux"
	llm:         *false | bool
	// +usage=The Gateway API implementation LLM serving routes through: one the addon installs, or one already on the cluster.
	gatewayAPI: *"envoy-gateway" | "existing"
}

// addons/kserve/metadata.cue
scenarios: {
	flux: {label: "Installed with Flux", when: parameter.installWith == "flux", example: parameter: installWith: "flux"}
	llm: {label: "LLM serving", when: parameter.llm, example: parameter: llm: true}
	"llm-envoy-gateway": {
		qualifier: "with the Envoy Gateway the addon installs"
		hidden:    true
		when:    parameter.llm && parameter.gatewayAPI == "envoy-gateway"
		example: parameter: {llm: true, gatewayAPI: "envoy-gateway"}
	}
}
dependencies: [
	{name: "fluxcd", version: ">=2.3.0", scenario: "flux"},
	{name: "envoy-gateway", scenario: "llm-envoy-gateway"},
]
```

| Args | Dependencies that apply |
| --- | --- |
| `installWith=vela` | `metadata.yaml`'s only |
| `installWith=flux` | plus `fluxcd >=2.3.0` |
| `installWith=flux llm=true` | plus `fluxcd`, `envoy-gateway` |
| `installWith=flux llm=true gatewayAPI=existing` (Istio, say) | plus `fluxcd` only |

Every applying dependency is installed, not just the first: that is #7783, fixed on its own ahead of this KEP.

#### System requirements

```cue
// addons/crossplane/metadata.cue
scenarios: "crossplane-2": {label: "Crossplane 2.x or later", when: parameter.version =~ "^[^0-9]*[2-9]([^0-9]|$)", example: parameter: version: "^2"}
requirements: [{kubernetes: ">=1.31.0", scenario: "crossplane-2"}]

// addons/cert-manager/metadata.cue: a vela-core feature gate, for one scenario only
requirements: [{featureGates: ["EnableApplicationScopedPolicies", "EnableGlobalPolicies"], scenario: "namespace-issuers"}]
```

| Rule | Why |
| --- | --- |
| A `featureGates` entry refuses when a named vela-core gate is off; lint refuses a name that isn't a KubeVela gate | A scenario can need a gate the rest of the addon doesn't, as cert-manager's namespace issuers need global policies |
| `vela` and `kubernetes` in `metadata.yaml` stay the floor every choice needs; a `requirements` entry adds to it. `system` belongs to `metadata.yaml` alone and is refused in `metadata.cue` | Older KubeVela reads the floor; see [What older KubeVela does](#what-older-kubevela-does) |

#### No discovery

An earlier draft let a scenario read what the cluster serves (`system.apis.gateway`, from one discovery read per plan).
It is refused instead: `system` in `metadata.cue`, an example's `apis`, a `requirements` entry's `api`, and `system.apis` in a
crate's `_crate.cue` or `_version.cue`, each with a message pointing at a parameter.

| Reason | |
| --- | --- |
| What a hub can discover narrows as permissions do | VelaUX on a narrowed role, or a hub reading a spoke through the cluster gateway, would see a different cluster from the CLI, and plan differently for the same arguments |
| A plan nobody can reproduce | `vela addon plan` offline, the doc generator and `vela def test` would each have to guess, or report every branch |
| The person enabling knows | Whether to install Envoy Gateway or use the Istio already there is a choice, and a parameter shows it in the form with its default |

```
metadata.cue: system belongs in metadata.yaml; a requirement for some scenarios is written requirements: [{vela?, kubernetes?, featureGates?, scenario?}]
_crate.cue: system.apis: a crate cannot require the cluster's APIs; read a parameter instead
```

KServe's `gatewayAPI: *"envoy-gateway" | "existing"` ([Dependencies](#dependencies)) is the shape: the default
installs what the addon needs, and `existing` says the cluster already has it.

#### Crate parameters

An addon passes a crate values for the crate's parameters, inline and imported alike, in `metadata.cue`. A value may
read the addon's parameters; `_imports.cue` stays literal data.

```cue
// addons/crossplane/metadata.cue
crates: crossplane: {
	lines: v2alpha1: scenario: "crossplane-2"
	parameters: {
		provider: parameter.provider
		region:   parameter.region
		strict:   true
	}
}
```

| Rule | Why |
| --- | --- |
| `parameters` is a struct of fields; each value is a literal or an expression over `parameter`, checked against `parameter.cue` at load. A comprehension or embedded value is refused | The listing can name every field without evaluating anything, as for `when` |
| A field reading a parameter left unset (and with no default) is left out | The crate's own default applies, as a scenario's term reading it is false |
| The plan computes the values once (`CratePlan.parameters`); an inline crate's are checked against its schema then, an imported crate's where it is fetched | `addon kit: crate kit-inline parameters: region: conflicting values ...`. A crate refuses a parameter it does not declare |
| An inline crate decides its lines over them; an imported crate's `type: crate` component carries them as `parameters` | The crate's `enabled` reads its own `parameter`, never the addon's |
| `vela addon plan` and `--dry-run` print them on the crate's row; `#AddonRender` shows them under `expect.plan` | `Crates  crossplane: line v2alpha1; parameters provider=aws, region=eu-west-1, strict=true` |
| The `addons.oam.dev/plan` annotation leaves them out | They are computed from the arguments, which only the arguments Secret holds |

#### Definitions

```cue
// addons/cert-manager/metadata.cue
scenarios: "namespace-issuers": {
	label:       "A default issuer per namespace"
	description: "A namespace names its issuer in an annotation, and the certificate trait uses it"
	when:        parameter.namespaceIssuers
	example: parameter: namespaceIssuers: true
}
definitions: [{name: "cert-manager-default-issuer", scenario: "namespace-issuers"}]
```

The definition stays in `definitions/` as an ordinary file. Keyed by name, the same entry covers a `godef/` definition,
so Go-authored definitions need nothing of their own. Two files that define one name are refused at load when
`metadata.cue` names it; a definition that differs by version is what crate lines are for.

#### Crates and their lines

Crates stay independent of addons. A crate decides which of its lines it can install; the addon installing it can
only narrow that set.

```cue
// addons/crossplane/metadata.cue
crates: crossplane: lines: {
	v1alpha1: scenario: "crossplane-1"
	v2alpha1: scenario: "crossplane-2"
}

// addons/kserve/metadata.cue: one member of an inline crate, in every line, only on the LLM path
definitions: [{name: "kserve/*/llm-inference-service", scenario: "llm"}]
```

**The effective set is the crate's own `enabled` AND the installer's selection.**

| Crate's `enabled` | Installer's selection | Installed |
| --- | --- | --- |
| true | listed, a scenario holds | yes |
| true | listed, no scenario holds | no |
| true | not listed | yes |
| false | anything | no: the installer can never force a line on |

| Rule | Why |
| --- | --- |
| A crate's own `enabled` (`_crate.cue`, `v<N>/_version.cue`) sees only its own `parameter`, `context.crate`, `context.apiVersion`, `context.namespace`, `context.cluster`, and the read-only `vela/kube` package | There is no `context.addon`: a crate behaves the same whoever installs it |
| A literal `enabled: true` stays valid | Every crate published so far |
| Selection is by crate name, for inline (`crates/<name>/`) and imported (`crates/_imports.cue`) crates alike; members only for inline crates | One rule wherever the crate comes from; an imported crate is fetched at render, so its members aren't known when the plan is made |
| A selection naming a line the crate doesn't have is refused: at plan for an inline crate, when it is fetched for an imported one | A crate upgrade that drops `v1` shouldn't make the addon's `v1` entry quietly mean nothing |
| A standalone install narrows lines the same way, through the `crate` component's `onlyLines` or `skipLines` property | One mechanism: the addon's plan sets `skipLines` (and `deprecatedLines`, below) on each `type: crate` component it renders |

```yaml
# A standalone install, narrowed to Crossplane 2's line
components:
  - name: crossplane
    type: crate
    properties:
      version: 1.0.0
      skipLines: [v1alpha1]          # unlisted lines stay as the crate decides; none is ever forced on
```

`skipLines` names the lines to leave out, so a line the crate adds in a later version installs unless someone turned it
off, which is what "the crate decides" means. `onlyLines` is the allow-list for a standalone install that wants exactly
those lines; the two cannot be set together, and an addon's plan only ever writes `skipLines`. The component also takes `deprecatedLines`,
`{<line>: "<addon>@<version>"}`: lines kept, marked deprecated, for the Applications that still use them (see
[Upgrades](#upgrades-and-what-stops-applying)). An addon upgrade sets it; nobody writes it by hand. The component has no
`definitions` property: narrowing members is for an addon's inline crates.

### Evaluation order

```
1  load          metadata.yaml, metadata.cue (ParseConditions), parameter.cue, definitions/, godef/, crates/
                 refused: identifiers other than parameter, undeclared parameter paths, system, undeclared
                 scenarios, non-static fields, if, overlapping definitions entries
2  args          enable: the user's args.  upgrade: the stored args Secret merged with the new ones (as today)
3  validate      parameter.cue unified with the args, alone; defaults filled.  A conflict refuses here
4  plan          PlanAddon: each scenario evaluated once; the dependencies, requirements, definitions and crate
                 selections that apply, and each crate's parameters; crate selections and parameters checked
                 against the inline crates.
                 Then, on an upgrade, the move checked against metadata.cue's upgrades rules (below)
5  system        the floor, then each applying requirements entry
6  dependencies  each applying one: version checked, enabled if missing (all of them, #7783)
7  render        template.cue + resources/, only the applying definitions and their schemas, the type: crate
                 components carrying skipLines, deprecatedLines and parameters
8  crates        per crate, per line: its own enabled (condition.ParseFile, the crate's scope, over the parameters
                 the addon passes it) AND the selection
9  apply         the Application and the applying objects; what stopped applying is pruned, or kept deprecated while
                 in use (below)
10 record        args Secret as today; the plan, without crate parameters, as the addons.oam.dev/plan annotation on
                 the addon Application, read by status and VelaUX
```

Steps 3 to 5 touch nothing. `vela addon enable --dry-run` stops after 5 and prints the plan. Step 8 runs where the
crate renders: eagerly in `pkg/addon` for inline crates, in the `crate` component's provider for imported ones.

### Failure messages

Each names the scenario or entry and, for an expression, its source, so the fix is obvious:

| Step | Message |
| --- | --- |
| 1 | `addon crossplane: metadata.cue: scenarios.crossplane-2: when: reads parameter.verison, which the parameters do not declare` |
| 1 | `addon kserve: metadata.cue: scenarios.llm: when: may read only parameter; found context` |
| 1 | `addon kserve: metadata.cue: scenarios.llm: when: reads system.apis.gateway: a condition cannot read the cluster's APIs; read a parameter instead` |
| 1 | `addon kserve: metadata.cue: only scenarios.<name>.when and crates.<name>.parameters may be expressions: ...` |
| 1 | `addon kserve: metadata.cue: dependencies[1].if: conditions are written as scenarios; name one with scenario` |
| 1 | `addon kserve: metadata.cue: dependencies[0]: scenario "fluxx" is not declared; declared: flux, llm, llm-envoy-gateway` |
| 3 | `addon crossplane: parameter version: conflicting values 2 and string (from version=2)` |
| 4 | `addon kueue: metadata.cue: scenarios.hami: when parameter.hamiQuotas: not a bool (found "yes")` |
| 4 | `addon crossplane: crate crossplane parameters: regoin: the crate declares no such parameter; it declares provider, region, strict` |
| 4 | `addon crossplane: metadata.cue: crates.crossplane.lines[0] selects line v1alpha1, which crate crossplane does not have; it has v2alpha1` |
| 4 | `addon crossplane cannot upgrade from 1.19.2 to 2.0.1: a major version upgrade is not allowed`, followed by a route through the allowed moves when the chart's versions are known |
| 5 | `addon crossplane requires kubernetes >=1.31.0 for Crossplane 2.x or later: ...` (the version check's own message follows) |
| 6 | `addon crossplane requires fluxcd >=2.3.0 for Flux installer; fluxcd 2.1.0 is installed` |

An unmet requirement that applies is a refusal, not a warning (issue question 7): it is checked before anything is
installed, so refusing costs nothing and a warning would leave a half-working addon. `--skip-version-validating` still
skips step 5, as today.

### Upgrades and what stops applying

The addon Application already records the definition names it installed (`passDefInAppAnnotation`); the recorded plan
adds the crate lines and members. After an upgrade re-plans:

| Change | Result |
| --- | --- |
| Something starts applying | Installed |
| A definition stops applying, unused | Deleted |
| A definition stops applying, used by an Application | Kept, labelled `definition.oam.dev/deprecated` with `definition.oam.dev/deprecated-by: addon:<addon>@<version>`; admission refuses new uses of it. It stays until deleted by hand |
| A crate line or member stops applying, unused | Removed, with the line's auxiliary objects |
| A crate line or member stops applying, used | Kept, deprecated the same way; the next upgrade removes it once nothing uses it |
| A deprecated definition, line or member applies again | Restored: the marks are cleared |
| A dependency stops applying | Left installed. The CLI says so: `fluxcd was installed for the Flux installer and crossplane no longer needs it; disable it if nothing else does` |
| A system requirement stops applying | Nothing to do |

"Used" is a per-definition version of the check `vela addon disable` already makes (`checkAddonHasBeenUsed`): every
Application whose spec names the definition, resolved as admission resolves it. Definitions are pruned because the
addon owns them and the scenarios say exactly which (issue question 2); dependencies are not, because the addon doesn't
own them. `vela addon status <addon>` lists what is kept deprecated and the Applications using each.

#### Upgrade rules: `upgrades`

An upgrade can also be refused for the move itself: Crossplane goes from 1.20 to 2.0 and no further in one step, and a
chart downgrade is rarely safe. `metadata.cue`'s `upgrades` block says which moves an upgrade may make:

```cue
// addons/crossplane/metadata.cue
upgrades: {
	version: parameter.version   // the version compared; absent compares the addon's own version
	chart: {repo: "https://charts.crossplane.io/stable", name: "crossplane"}
	defaults: {major: "deny", skipMinor: "deny", downgrade: "deny", patchDowngrade: "deny"}
	allow: [{
		from:   "~1.20.0"
		to:     "~2.0.0"
		reason: "Crossplane 2 upgrades from 1.20, and the crossplane/v1alpha1 definitions keep working"
	}]
	breaking: [{name: "crossplane-2", from: "<2.0.0", to: ">=2.0.0", message: "Crossplane 2 removes native patch-and-transform"}]
}
```

| Field | Meaning |
| --- | --- |
| `version` | The parameter compared, as `parameter.<path>`, declared in `parameter.cue`. Absent compares the addon's own version |
| `chart` | `{repo, name}`: a Helm chart whose published versions resolve a range given as the parameter (`^2`) to the version it installs |
| `defaults` | Per kind of move, `"allow"` or `"deny"`: `patch`, `minor`, `skipMinor`, `major`, `patchDowngrade`, `downgrade`. Every kind is allowed unless the addon says otherwise |
| `allow`, `deny` | `{from, to, reason}`, semver ranges. A matching `deny` refuses, else a matching `allow` permits, else the default for the kind of move |
| `breaking` | `{name, from, to, message}`: an allowed move that crosses it still needs `vela addon upgrade <addon> --acknowledge <name>` (or on enable with changed parameters) |

The version compared is recorded in the plan (`upgradeVersion`), so the next upgrade is checked from it. A refusal names
the move and the rule's reason, and suggests a route through allowed moves where it can.

#### How a deselected line meets KEP-2.20's line deprecation

KEP-2.20 says a line whose `enabled` turns false enters a reversible deprecation: its definitions stay, existing
Applications keep working, and admission blocks new references. An installer turning a line off is the same event:
the line is no longer enabled for this install, for a reason that can be undone. 1.12 builds this part of KEP-2.20's
lifecycle for the installer's selection:

| | 1.12 |
| --- | --- |
| Line deselected, unused | Its definitions and auxiliary objects are removed |
| Line deselected, in use | Deprecated: the `type: crate` component (or inline crate render) carries it in `deprecatedLines`, so it keeps installing, its definitions marked; existing Applications carry on, new uses are refused unless listed in `app.oam.dev/allow-deprecated` |
| Deprecated line no longer used | Removed by the next upgrade |
| Line selected again | Back to active, its marks cleared, as 2.20's `disabled-by-context` path |

Both guarantee that no running Application loses its definition. Explicit removal of a deprecated line that is still
in use stays KEP-2.20's future work, and nothing in `metadata.cue` changes when it lands.

## Worked example: Crossplane 1 and 2 as crate lines

### The layout

Today (catalog#830) the version-specific definitions sit in `conditional/` with `// +if` markers, and
`hack/addon-optional/sync.sh` renders them into `resources/conditional.cue` as `addon-def-*` outputs:

```
addons/crossplane/                        addons/crossplane/
  metadata.yaml                             metadata.yaml        system.vela >=1.12.0
  parameter.cue                             metadata.cue         scenarios, crates: crossplane: lines, requirements, upgrades
  template.cue                              parameter.cue
  conditional/                              template.cue
    crossplane-activation-policy.cue        crates/crossplane/
    crossplane-xrd-v1.cue           ──►       _crate.cue
    crossplane-xrd-v2.cue                     v1alpha1/_version.cue apiVersion: "v1alpha1"
  definitions/                                v1alpha1/definitions/ composition, function, provider, runtime-config, xrd (1's body)
    crossplane-composition.cue                v2alpha1/_version.cue apiVersion: "v2alpha1"
    crossplane-function.cue                   v2alpha1/definitions/ composition, function, provider, runtime-config, xrd (2's body),
    crossplane-provider.cue                                              activation-policy
    crossplane-runtime-config.cue           resources/
  resources/                                  install.cue, migrate/   (conditional.cue gone)
    conditional.cue  (generated)
    install.cue, migrate/
```

Each line is a whole Crossplane major: the four definitions both majors share sit in both lines, since a line is
self-contained.

### Through an upgrade and back

| | `version=1.20.0` | upgrade to `version=2.0.1` | back to `version=1.20.0`, where the rules allow it |
| --- | --- | --- | --- |
| Line `v1alpha1` (`crossplane/v1alpha1/*`) | installed | deselected: removed if unused, kept deprecated if used | installed, marks cleared |
| Line `v2alpha1` (`crossplane/v2alpha1/*`, incl. `activation-policy`) | not installed | installed | deselected: removed if unused, kept deprecated if used |
| `requirements` kubernetes `>=1.31.0` | not checked | checked first; a refusal changes nothing | not checked |
| `fluxcd` (with `installWith=flux`) | installed | unchanged | unchanged |
| `upgrades` rules | | allowed by `~1.20.0` to `~2.0.0`; straight to `2.5.0` is refused, since `major` is denied | refused by crossplane's own rules (`downgrade` is denied); the column shows an addon whose rules allow it |

On the move from 1 to 2, Applications using a `crossplane/v1alpha1/*` definition carry on: the line stays, deprecated,
and admission refuses new uses of it, which is the honest answer, since those Applications target Crossplane 1's API.
Once the last of them moves to `crossplane/v2alpha1/*`, the next upgrade removes the line. The way back is refused by
the addon's own `upgrades` rules, not by the planner: a Crossplane downgrade isn't safe.

## Migration from `conditional/` and `hack/addon-optional`

| Today | After |
| --- | --- |
| `conditional/<name>.cue` with `// +if <expr>`, one name per major (Crossplane) | A crate under `crates/<addon>/` with a line per major; a scenario per major in `metadata.cue`, named by `crates.<addon>.lines` |
| `conditional/<name>.cue` with `// +if <expr>`, one optional definition | Moved to `definitions/<name>.cue` with the marker removed; the expression becomes a scenario's `when`, and a `definitions` entry names the scenario |
| `optional/<param>/<name>.cue` | Moved to `definitions/<name>.cue`; `scenarios: <name>: {when: parameter.<param>, example: parameter: <param>: true}` and `{name: "<name>", scenario: "<name>"}` in `metadata.cue` |
| `+if-label` / `+if-text` | The scenario's `label` and `description` |
| `resources/conditional.cue`, `resources/optional-<param>.cue` (generated) | Deleted |
| `hack/addon-optional/sync.sh` and its `--check` in catalog CI | Retired; `hack/addon-docs` reads `metadata.cue` through `addon.ParseConditions` |
| `system.vela` | Raised to `>=1.12.0` |

For a plain `definitions/` move, users see no change: the same definitions install under the same names, owned by the
same addon Application. The first upgrade after the move applies them through the definition path instead of as
`addon-def-*` outputs, so they are recorded and conflict-checked from then on.

For a move into crate lines, the names change (`crossplane-xrd` becomes `crossplane-v2alpha1-xrd`, or `type:
crossplane/v2alpha1/xrd`). Crossplane's revamp hasn't shipped, so landing the crate layout in catalog#830 before its first
release means no user ever has the flat names.

## CLI and VelaUX

### CLI

```
$ vela addon enable crossplane version=2.5.0 installWith=flux --dry-run
Plan for crossplane 1.0.0
  Requirements  vela >=1.12.0 ok, kubernetes >=1.31.0 (Crossplane 2) ok
  Dependencies  fluxcd >=2.3.0 (Flux installer) will install 2.6.0
  Crates        crossplane: line v2alpha1 (Crossplane 2); v1alpha1 not selected
  Definitions   all apply
```

The plan prints on `--dry-run`, as comments ahead of the rendered objects. `vela addon status <name> --verbose` (`-v`) shows the
recorded plan, and `vela addon upgrade` prints what it will install, update and prune before doing it.

### VelaUX

VelaUX reads addons through `pkg/addon`, so the parser and evaluator are shared. A new `pkg/addon` function,
`PlanAddon(pkg, args)`, returns the plan the CLI prints and backs one VelaUX endpoint.

| Where | Shows |
| --- | --- |
| Addon page, not enabled | Every scenario from `metadata.cue` with the entries under it: "fluxcd, for Installed with Flux", "Line v2alpha1, for Crossplane 2.x or later", the expression where there's no label. No plan call: the list endpoints carry the parsed `Conditions` |
| Enable form | Re-plans as the parameters change: which dependencies will be installed, which lines and definitions apply, requirements not met, before Enable is pressed |
| Addon page, enabled | What is installed, from the recorded plan; entries that don't apply are greyed with their condition |
| Upgrade form | What will be installed, updated and pruned; anything that would be pruned but is in use, with its Applications |

`UIData` gains the parsed `Conditions` (scenarios, with what each `when` reads, and the entries), so `GET /addons` and `GET /addons/<name>` carry them without evaluating anything.

## What older KubeVela does

Every reader goes through `ClassifyItemByPattern`, which keeps only files matching a known pattern and skips the
rest: the git, OSS, Gitee and GitLab readers, a local directory, and a versioned (Helm) registry through
`loadAddonPackage`'s `MemoryReader`. `metadata.cue` matches no pattern on any released version:

| Version | Where | `metadata.cue` | `crates/` |
| --- | --- | --- | --- |
| v1.10.10 | `source.go:151`, patterns at `addon.go:173`, prefix match | Skipped (not a prefix of `metadata.yaml`) | Skipped: no pattern |
| v1.11.2 | `source.go:222`, patterns at `addon.go:179`, prefix match | Skipped | Skipped: no pattern |
| v1.12.0-alpha.3 | `source.go:22`, patterns at `addon.go:175`, exact or `dir/` match | Skipped | Parsed; every line its literal `enabled` leaves on is installed |

So the floor does the work (issue question 1). Every version since `system` existed checks `system.vela` first, and
an addon using `metadata.cue` sets `system.vela: ">=1.12.0"`, which refuses 1.10, 1.11 and every 1.12 pre-release
before this KEP with today's version message, offering the newest addon version that fits. With
`--skip-version-validating` an older version installs only `metadata.yaml`'s dependencies and requirements; 1.10 and
1.11 install no crates at all, and 1.12.0-alpha.3 installs every line. `vela addon package` and catalog CI refuse an
addon with a `metadata.cue` and a lower floor; enabling one from a local directory warns.

VelaUX checks `system.vela` against its own version (its Dockerfile stamps kubevela's `version.VelaVersion` with
VelaUX's). A VelaUX release must therefore pin a kubevela with this KEP before it ships under a version number the
floor admits.

Old addons on new KubeVela are unchanged: no `metadata.cue` means every entry applies, which is today's behaviour. The
only visible difference is step 3: a bad argument is refused before dependencies install, not after.

## Security

- Addon conditions, and the values an addon passes its crates, are pure CUE over `parameter`: no imports, no
  `context`, no providers, no other identifiers, refused at parse. Nothing reads the cluster to plan.
- A crate's parameters are computed from the arguments, so the plan annotation leaves them out; an imported crate's
  `type: crate` component carries them, as a hand-written one would.
- A crate's `enabled` may import CueX's read-only packages, through the compiler the crate provider already uses; the
  scope refuses any other import at parse.
- Evaluated in the CLI, VelaUX or controller process, bounded by the nesting check the addon render already applies
  (`pkg/cue/nesting`) and a size limit on `metadata.cue`.
- A condition only selects among what the addon declares, and a selection only narrows what a crate allows. Neither can
  add a dependency, a definition, a line or a requirement, so nothing widens beyond what a reviewer of the addon or the
  crate already saw, and every listing shows every entry with its condition.
- The plan endpoint evaluates registry CUE against caller-supplied args, as rendering an addon does today, and needs
  the same permission as reading the addon's details.
- Pruning deletes only what the addon Application records as its own, and never a definition in use.

## Implementation

kubevela files the change touches, with lines on `master` at `2bfc63ef2`:

| Area | File:line | Change |
| --- | --- | --- |
| Patterns | `pkg/addon/addon.go:175` (`Patterns`), `:198` (`GetPatternFromItem`) | Add `metadata.cue` |
| Metadata loading | `pkg/addon/addon.go:496` (`readMetadata`), `:270` (`GetUIDataFromReader`), `:315` (`GetInstallPackageFromReader`); `pkg/addon/type.go:107` (`Meta`), `:134` (`Dependency`), `:146` (`SystemRequirements`), `:51` (`InstallPackage`) | Read `metadata.cue` through `addon.ParseConditions` (each `when` through `condition.ParseExpression`), compiled `parameter.cue` as the scope's schema; carry the scenarios and entries on `UIData` and `InstallPackage` |
| Enable path | `pkg/addon/helper.go:61` (`EnableAddon`), `:119` (`PrepareLocalInstallPackage`), `:147` (`EnableAddonByLocalDir`); `pkg/addon/addon.go:888` (`enableAddon`) | Validate, plan (`PlanAddon`) and check the `upgrades` rules before the system check at `:895`; the plan passed down |
| System check | `pkg/addon/addon.go:1748` (`checkAddonVersionMeetRequired`); `pkg/addon/service/renderer.go:611` (`validateSystemRequirements`) | Floor plus applying `requirements` |
| Dependency install | `pkg/addon/addon.go:970` (`installDependency`), early returns at `:1035` and `:1060` (#7783); `:1078` (`validateAddonDependencies`), `:1432` (`checkDependency`) | Only applying dependencies; every one installed |
| Definition rendering | `pkg/addon/addon.go:613` (`RenderDefinitions`), `:445` (`readDefFile`); `pkg/addon/addon.go:1475` (`dispatchAddonResource`: `RenderApp` at `:1476`, `RenderDefinitions` at `:1492`, `passDefInAppAnnotation` at `:1525`) | Skip definitions and their schemas that don't apply; record the plan |
| Template context | `pkg/addon/render.go:313` (`RenderApp`) | Parameter validation split out as step 3 |
| Prune and in-use | `pkg/addon/utils.go:57` (`passDefInAppAnnotation`), `:93` (`checkAddonHasBeenUsed`) | Per-definition use check; prune if unused, keep deprecated if used |
| Crates in the addon | `pkg/addon/crate_import.go:103` (`parseCrateImports`), `:217` (`RenderCrateComponents`); `pkg/addon/crate_inline.go:50` (`readInlineCratesDir`), `:176` (`RenderInlineCrateComponents`); `pkg/addon/service/renderer.go:330` (`resolveAndRender`, crates at `:383` and `:409`) | Set `lines` and `deprecatedLines` on each `type: crate` component from the plan; inline crate members narrowed from `definitions` entries |
| Crate side | `pkg/crate/parse.go:117` (`enabled` read as a literal bool), `pkg/crate/crate.go:31` (`Line.Enabled`), `pkg/crate/service/render.go:368` (`enabledLines`); `vela-templates/definitions/internal/component/crate.cue:127` (`parameter`) | `enabled` through `condition.ParseFile`; the `lines` property ANDed in; `deprecatedLines` kept and marked |
| Evaluator | `pkg/cue/condition` (`f6422eea1`, local) | Used as is |

## Test Plan

Test tiers as the workspace names them: E2E runs against simulated clusters, Acceptance against a real one.

| Tier | Covers |
| --- | --- |
| Unit, `pkg/cue/condition` | Already in place: listing without parameters, select, an unset term is false, refusals at parse, errors naming entry and expression, file conditions through a compiler |
| Unit, `pkg/addon` | `metadata.cue` read through every reader (git, local dir, versioned registry); merge with `metadata.yaml`; floors refused in `metadata.cue`; the plan, table-driven per scenario above; crate selection AND (the four rows of the table); a selection naming a missing line refused; same-name collisions; order (a fake installer shows step 3 refuses before step 7 calls anything); every applying dependency installed (fails today, #7783); prune and deprecate decisions per row of the upgrade table; `upgrades` rules per kind of move, `allow`/`deny` and `breaking` |
| Unit, compatibility | An addon tree with `metadata.cue` and `crates/` classified by v1.10.10's, v1.11.2's and v1.12.0-alpha.3's pattern rules: `metadata.cue` dropped, the floor read |
| Unit, `pkg/crate` | `_version.cue` and `_crate.cue` `enabled` as an expression through `condition.ParseFile`; a literal still works; `context.addon` refused; the `lines` property narrowing `enabledLines` |
| Envtest, `pkg/addon` | Enable and upgrade against an API server: the plan annotation written; a deselected, unused line removed; a deselected line in use kept and marked deprecated, then removed by the next upgrade once unused |
| Unit, VelaUX | The plan endpoint; the list endpoints carry entries and conditions |
| E2E (simulated clusters) | An addon with conditional `fluxcd` enabled with `installWith=flux` and `argo`; cert-manager `namespaceIssuers` on, off, on; Crossplane's worked example through the `addon` component and the CLI; a standalone `type: crate` with `lines: {v1: false}` |
| Acceptance (k3d) | Crossplane 1 and 2 from the migrated catalog addon, through the CLI and VelaUX, upgrade and back; KServe with and without `llm`; screenshots of the enable form re-planning |
| Catalog CI | Every addon with `metadata.cue` has the floor; the doc generator lists conditioned entries with their labels |

## Relationship to KEP-2.32

KEP-2.32 makes the crate the one unit of distribution and turns an addon into a crate with install parameters (its
phase 3). This KEP works on today's addon format and is written so that it carries over; it competes with nothing in
2.32.

| | KEP-2.33 condition | KEP-2.32 line condition |
| --- | --- | --- |
| Question it answers | Did the person enabling this ask for it? | Does this cluster support it? |
| Reads | `parameter` | The cluster, through a Source (KEP-2.16) |
| Evaluated | Once per enable or upgrade, before installing | Live, re-checked as the Source refreshes |
| When it turns false | Pruned if unused, kept deprecated while used (KEP-2.20's marks) | The line is deprecated (KEP-2.20) |

The two compose: under 2.32 a member installs when its line holds **and** the installer's selection holds. The
mapping for `vela crate convert <addon>` is one to one, and 2.32's conversion proof (the rendered Application equal
before and after) covers it:

| 2.33 (addon) | 2.32 (crate) |
| --- | --- |
| `metadata.cue` `scenarios` | Named install-parameter conditions, the same `when` |
| `metadata.cue` `definitions[]` | The scenario on the member |
| `metadata.cue` `dependencies[]` | The scenario on a `requires.crates` entry |
| `crates.<name>.lines` | The same selection on a `requires.crates` entry |
| `system.vela`, `requirements[]` | `requires.vela`, with the same conditional entries |
| `pkg/cue/condition` | Reused for every install-parameter condition |

KEP-2.20 says `crates/_imports.cue`'s `enabled` may read `parameter.*`. This KEP puts addon parameters in
`metadata.cue` instead, line selections and the values passed to each crate's parameters alike, so `_imports.cue`
stays literal data, as `parseCrateImports` reads it today. An import that names no `registry` resolves as every crate
source does: the only configured registry, or the one named `catalog` when there are several.

## Alternatives Considered

| | A: `if` in `metadata.yaml` + `// +if` on files (the previous draft) | B: all metadata as CUE | C: the template declares its requirements | Chosen: `metadata.cue` overlay, conditions as data |
| --- | --- | --- | --- | --- |
| Shape | One CUE expression per YAML entry or file comment | `metadata.cue` replaces `metadata.yaml`, evaluated over `parameter` | `requires: {...}` beside `output` | `metadata.yaml` unchanged; `metadata.cue` names scenarios, each with one `when` expression, and entries that name them |
| Listing without parameters | Yes | Only by evaluating per parameter set | Needs a render | Yes: `ParseConditions` reads every scenario and entry |
| Older vela | Reads `if:` as data and ignores it; a list under `system.kubernetes` would break its parse | Can't read the addon: `metadata.yaml` is what names it | Ignores the output silently | Skips the file; reads the floor and refuses |
| Conditions inside crates | A `// +if` in a crate's definition reads the addon's parameters, tying the crate to one installer | | | The installer narrows from outside; the crate stays independent |
| Where a definition's condition lives | Beside the definition | | | In one file, by name, for CUE, YAML and `godef/` alike |

**A** kept each condition beside what it guards, but split conditions over two syntaxes (a YAML field and a comment
marker), needed a `system.conditional` sibling key in `metadata.yaml` purely to keep older parsers happy, and made
crates depend on addon parameters the moment a crate member carried a marker. **B** answered the listing problem only
with a second, static metadata, which is what `metadata.yaml` already is: keeping it and adding conditions as data is
B's strength without its cost. **C** makes "what could this addon install" answerable only by rendering every
combination.

### Why conditions are named scenarios, not an `if` per entry

An earlier draft of this KEP put an `if` expression on every entry. Built that way, Crossplane 2's regex appeared on its
line, its Kubernetes floor and anything else that came with it, each a copy to keep in step, and VelaUX had no name to
group them under. A scenario is the condition written once, with the label, description and example that go with it;
entries name it, and an entry needing either of two conditions lists both rather than writing an `||`. A hidden
scenario covers the combinations (`parameter.llm && parameter.gatewayAPI == "envoy-gateway"`) without offering them as
a choice of their own. The parse and the listing are no harder: `when` is still the only condition.

### Why per-definition conditions sit in `metadata.cue`, not `// +if`

Per-definition conditions stay: KServe's `llm-inference-service` belongs to the same line as the rest of KServe and
only installs with `llm=true`, and cert-manager's default issuer is one optional definition, not a version. They are
written as `metadata.cue` entries by name rather than as `// +if` comments, because:

- a crate's definition file can't read the addon's parameters, so a marker in `crates/` would break crate
  independence, while a `definitions` entry naming `crate/line/name` narrows from outside;
- one file holds every condition an addon has, so VelaUX, the doc generator and catalog CI read one place with one
  parser (`ParseConditions`) instead of walking every file's comments;
- keyed by name, the same entry covers `godef/` definitions, so defkit needs no marker of its own;
- a comment can't be checked by `cue fmt` or `cue vet`, and CUE's own file-level `@if(...)` already means a build tag.

## Decisions

| Question | Decision |
| --- | --- |
| Where conditions go | An optional `metadata.cue` beside `metadata.yaml`; named `scenarios`, each with a `when`, the only expression; entries name their scenarios, every other field static; `if` refused |
| Release | 1.12, alongside crates, as its own PR (`pkg/addon` and the `crate` component, plus VelaUX) |
| The evaluator | `pkg/cue/condition`, shared with crates; addon scope is `parameter`, no imports |
| An unset parameter | Makes the term that reads it false; the rest of the expression still counts. Defaults from `parameter.cue` apply first; typos are caught by the declared-path check |
| Crates | Independent of addons: no `context.addon`; the addon narrows lines and members by crate name, and passes its parameters computed from the addon's; effective set is the crate's `enabled` AND the selection |
| Per-definition conditions | Kept, as `metadata.cue` `definitions` entries by name: an object name, or `crate/line/name` (`*` for every line, or every member of one) for an inline crate's members; `crates.<crate>.definitions` refused; `// +if` retired |
| What the cluster serves | Not read: `system.apis` is refused, and an addon takes it as a parameter (KServe's `gatewayAPI`) |
| Something in use that stops applying | Kept, marked deprecated (KEP-2.20's marks), new uses refused; a crate line or member is removed by the next upgrade once unused, an addon definition by hand |
| Which version moves an upgrade may make | `metadata.cue` `upgrades`: per kind of move defaults, `allow`/`deny` ranges, `breaking` boundaries acknowledged with `--acknowledge` |
| Requirements on vela-core feature gates | `featureGates` in `metadata.yaml`'s `system`, and on a `requirements` entry |
| The `installDependency` early return | Its own bug, #7783, fixed ahead of this KEP |
| `godef/` modules | Covered by name through `metadata.cue`; nothing Go-specific |

Which lines a crate installed is visible after the fact: the crate's Application carries a `crates.oam.dev/lines` annotation, and the `vela-app` source reports `crate: {name, version, lines}` (kubevela `fix/crate-type-resolution`, d5d6b7147).

## Open Questions

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | ~~Crates have no `parameter`.~~ Settled: `_crate.cue` declares `parameter`, and a crate's `enabled` reads are checked against it at parse (kubevela `fix/crate-type-resolution`). | Closed. |
| 2 | Which cluster is `context.cluster` for a crate's `enabled`, when its runtime objects go to placement clusters? | The hub (`local`), where its definitions install. Per-placement-cluster evaluation is 2.32's live line conditions. |
| 3 | Should `metadata.cue` gate a whole crate (`crates.<name>.scenario`)? | Not in 1.12. Deselecting every line does it, and `crates.<name>` takes only `lines` and `parameters` today. |
| 4 | ~~`_imports.cue`'s `sources[].versions` as an allow-list of lines.~~ Settled: an import is written flat, `{crate, version?, registry?, enabled?, runtimeClusters?, modules?}`, generates the component `crate-<name>`, and names no lines. The alpha.3 `sources` shape is read until v1.13; its `versions` is accepted, ignored with a warning, and never narrows. | Closed: lines are narrowed in `metadata.cue` only. |
| 5 | The `addon` component path (`pkg/addon/service`) never installs dependencies. | Refuse there when an applying dependency isn't installed, naming it and its condition; installing from inside a render is out of scope. |
| 6 | The CLI enable (`dispatchAddonResource`) doesn't render crate components on master; only `pkg/addon/service` does. | Crate selection lands where crates render; whether the CLI path renders crates is the crates work's call, not this KEP's. |
| 7 | Crossplane as two whole lines duplicates four definitions. | Accept it: a line is self-contained and `vela def test` runs per line. The alternative, shared ones in `definitions/` beside the lines, mixes `crossplane-provider` and `crossplane-v2alpha1-xrd` naming. |
| 8 | Should addon conditions see any `context` (addon name, namespace)? | No in 1.12: none of the scenarios needs it, and the scope can add `context` later without changing a file. |
| 9 | Views and config templates under a condition. | Not in 1.12; add `views` and `configTemplates` blocks with the same entry shape when an addon needs them. |

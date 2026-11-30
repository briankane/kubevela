# KEP-2.33: Addons Conditioned on Their Parameters

**Status:** Drafting
**Target:** KubeVela 1.12, alongside crates
**Parent:** [vNext Roadmap](../README.md)
**Issue:** [kubevela/kubevela#7778](https://github.com/kubevela/kubevela/issues/7778)
**Builds on:** [KEP-2.13](../2.13-addons/README.md) (addons), [KEP-2.20](../2.20-crate-versioning/README.md) (crates, API lines, line deprecation)
**Sits beside:** KEP-2.32 (One Crate Model), see [Relationship to KEP-2.32](#relationship-to-kep-232)
**Repos:** kubevela/kubevela (`pkg/addon`, `pkg/crate`, `pkg/cue/condition`, the `crate` component, `vela addon`), kubevela/velaux (addon page, enable and upgrade forms), kubevela/catalog (`hack/addon-optional`, `hack/addon-docs`, the addons), kubevela.github.io (addon authoring docs)

What an addon installs often depends on how it is enabled, but only its `template.cue` and `resources/` can see the
parameters. This KEP adds an optional `metadata.cue` beside `metadata.yaml`: the entries in it (a dependency, a system
requirement, a definition, a crate's API line) each carry an `if`, a CUE expression over `parameter` and
`system.apis`, evaluated once the parameters are validated and before anything is installed.

```cue
// metadata.cue
dependencies: [
	{name: "fluxcd", version: ">=2.3.0", if: parameter.installWith == "flux"},
]
system: conditional: [
	{kubernetes: ">=1.31.0", if: parameter.version =~ "^[^0-9]*2([^0-9]|$)", label: "Crossplane 2"},
]
crates: crossplane: lines: [
	{apiVersion: "v1alpha1", if: parameter.version =~ "^[^0-9]*1([^0-9]|$)", label: "Crossplane 1"},
	{apiVersion: "v2alpha1", if: parameter.version =~ "^[^0-9]*2([^0-9]|$)", label: "Crossplane 2"},
]
```

`if` is a field, not a CUE comprehension. Everything else in the file is static data, so the CLI, VelaUX and the doc
generator can list every entry with its condition without any parameters. `metadata.yaml` keeps the name, the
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

- A dependency is required and installed only when its condition holds.
- A system requirement is checked only when its condition holds.
- A definition, or a crate's API line, is installed only when its condition holds, and stays a definition everywhere
  else (docs, VelaUX, conflict checks, `vela def test`).
- Crates stay independent of addons: an addon can narrow which of a crate's lines install, never widen them.
- Parameters validated before anything touches the cluster.
- The CLI and VelaUX list every entry with its condition without parameters, and show what applies for the parameters
  chosen, before enabling and on upgrade.
- Upgrades re-evaluate: something that stops applying is removed, or refused while in use.
- Older addons unchanged; older KubeVela refuses a new addon cleanly rather than installing the wrong thing.

## Non-Goals

- Conditions that watch the cluster live. "Does this cluster support it" is KEP-2.32's line conditions. Here the
  person enabling the addon decides, through its parameters, plus one discovery read per plan (`system.apis`).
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
| `metadata.yaml` | Name, version, description, tags, unconditional `dependencies`, `system.vela` and `system.kubernetes` floors, everything it holds today | Every KubeVela version |
| `metadata.cue` (optional) | `dependencies`, `system.apis`, `system.conditional`, `definitions`, `crates`: entries that may carry an `if` | KubeVela with this KEP; older versions skip it |

The two merge: `metadata.cue`'s dependencies are added to `metadata.yaml`'s, its conditional requirements are added to
the floors. An entry in `metadata.cue` with no `if` always applies, though anything unconditional is better in
`metadata.yaml`, where every reader sees it. Name, version and the floors are refused in `metadata.cue`: they are what
an older KubeVela needs to see.

#### Conditions as data

| Rule | Why |
| --- | --- |
| An entry is a list element struct, or any struct with an `if` field | So `dependencies[1]`, `system.conditional[0]` and `crates.crossplane.lines[1]` are each one entry, with one condition |
| `if` is an expression; every other field must be static | The listing reads each entry's fields and its `if` source without evaluating anything |
| No comprehensions (`if x {...}`, `for`), no imports | A comprehension hides the entry until it is evaluated, which is exactly what the listing can't do |
| `label` beside `if` is display text | VelaUX and the docs show "Crossplane 2" rather than a regex; the expression otherwise |
| `system.apis` declares what to look for; inside an `if` it reads the result, a `bool` | The evaluator binds its own `system.apis`, never the file's fields, so the two never meet |

The file is parsed, not evaluated, by `condition.ParseDocument`; each `if` is evaluated later, against the plan's
inputs, by the same package.

### The shared condition evaluator

One evaluator backs every condition in this KEP and every crate `enabled`: `pkg/cue/condition`. Each caller states a
`Scope` (the roots a condition may read, the packages it may import, the parameter schema its paths must exist in), so
what a condition reads is checked when it is parsed.

```
                     load (no parameters)                                plan (per enable or upgrade)
                     ────────────────────                                ───────────────────────────
metadata.cue ──► condition.ParseDocument(scope) ──► Document.Entries ─┐
                   scope: roots parameter, system                     │   Inputs{
                          no imports                                  ├──►   Parameter: args over parameter.cue defaults
                          Parameters: parameter.cue                   │      APIs:      system.apis from discovery
                   refuses: other identifiers,                        │   }
                            undeclared parameter.<path>,              │        │
                            non-static fields                         │        ▼
                                                                      └──► Document.Select ──► entries that apply
                                                                                 │
                                                                     *condition.Error{Where, Source, Err}
```

| Rule | Why |
| --- | --- |
| Addon conditions read `parameter` and `system.apis`, nothing else | `parameter` is what the person asked for; `system.apis` is what one discovery read found. KubeVela and Kubernetes versions stay in `system` requirements, not conditions |
| `parameter` is the args over `parameter.cue`'s defaults, exactly what `resources/` see | One meaning of `parameter.x` in the whole addon; a defaulted parameter is set |
| Every `parameter.<path>` read must be declared in `parameter.cue`, refused at load otherwise | A misspelt parameter would otherwise make a condition quietly false |
| A term that reads a parameter left unset (and with no default) is false; the rest of the expression still counts | `parameter.a == "x" \|\| parameter.b` is true when `a` is `"x"` and `b` is unset; `parameter.llm == true` and `!parameter.llm` are both false when `llm` is unset. In CUE `==` on a missing field is an incomplete error and `&&` does not short-circuit, so authors couldn't guard it in the expression; the evaluator does it per term |
| Any other error, or a non-`bool`, refuses the enable with a `*condition.Error` naming the entry and the expression | |
| Crates use the same package with their own scope (below) | One meaning of "condition" across addons and crates |

### Where conditions go

| Block | Entry | A missing `if` means |
| --- | --- | --- |
| `dependencies` | `{name, version, if, label}` | Always applies |
| `system.conditional` | `{vela?, kubernetes?, api?, if, label}` | Always checked |
| `system.apis` | `<name>: {group, kind}`, no `if` | Declared, so conditions may read it |
| `definitions` | `{name, if, label}`, naming a definition the addon ships (`definitions/` or `godef/`) | Unnamed definitions always apply |
| `crates.<crate>.lines` | `{apiVersion, if, label}` | An unlisted line stays as the crate decides |
| `crates.<crate>.definitions` | `{name, if, label}`, naming a member definition by its short name | An unlisted definition stays as the crate decides |

`schemas/`, `views/` and `config-templates/` (issue question 4) follow their definition: a definition's UI schema is
skipped when its definition is. Views and config templates are not definitions and aren't conditioned in 1.12; none
of the catalog scenarios needs it.

The same addon may list a dependency twice under different conditions (`fluxcd >=2.3.0` for flux, a newer range for a
feature that needs it); every entry that applies must be met.

#### Dependencies

```cue
// addons/kserve/metadata.cue
dependencies: [
	{name: "fluxcd", version: ">=2.3.0", if: parameter.installWith == "flux", label: "Flux installer"},
	{name: "envoy-gateway", if: parameter.llm && !system.apis.gateway, label: "LLM serving, no Gateway API yet"},
]
system: apis: gateway: {group: "gateway.networking.k8s.io", kind: "Gateway"}
```

| Args | Dependencies that apply |
| --- | --- |
| `installWith=vela` | `metadata.yaml`'s only |
| `installWith=flux` | plus `fluxcd >=2.3.0` |
| `installWith=flux llm=true`, cluster serves no `Gateway` | plus `fluxcd`, `envoy-gateway` |
| `installWith=flux llm=true`, cluster serves `Gateway` (Istio, say) | plus `fluxcd` only |

Every applying dependency is installed, not just the first: that is #7783, fixed on its own ahead of this KEP.

#### System requirements and `system.apis`

Some requirements are an API being served, whoever installed it: Argo CD put in outside KubeVela, or any Gateway API
implementation. `system.apis` names them, and the plan reads them from discovery once, as it reads the Kubernetes
version.

```cue
// addons/crossplane/metadata.cue
system: {
	apis: argocd: {group: "argoproj.io", kind: "Application"}
	conditional: [
		{kubernetes: ">=1.31.0", if: parameter.version =~ "^[^0-9]*2([^0-9]|$)", label: "Crossplane 2"},
		{api: "argocd", if: parameter.installWith == "argo", label: "Argo CD installer"},
	]
}
```

| Rule | Why |
| --- | --- |
| Each API is named by a CUE identifier, its result a `bool` at `system.apis.<name>` | Conditions read `system.apis.gateway`, not a quoted group path |
| A condition reading an undeclared name is refused at load | As for an undeclared parameter |
| The template sees the same results as `context.system.apis` | A template can render for what is there (an `HTTPRoute` only when Gateway API is served) without its own cluster read |
| A dependency's own plan sees the results of the addon that brought it in | One discovery per enable, so an addon and its dependencies agree on what the cluster serves |
| Results are recorded with the plan on the addon Application | Upgrade compares old and new results as it compares parameters; VelaUX shows what was found |
| Offline (`vela addon plan`, the doc generator) takes `--apis gateway=true` or reports each branch | The same inputs still give the same plan |
| An `api` entry refuses when not served, naming its condition | As for the Kubernetes floor |
| `vela` and `kubernetes` in `metadata.yaml` stay the floor every choice needs; a `system.conditional` entry adds to it | Older KubeVela reads the floor; see [What older KubeVela does](#what-older-kubevela-does) |

#### Definitions

```cue
// addons/cert-manager/metadata.cue
definitions: [
	{name: "cert-manager-default-issuer", if: parameter.namespaceIssuers, label: "Namespace issuers"},
]
```

The definition stays in `definitions/` as an ordinary file. Keyed by name, the same entry covers a `godef/` definition,
so Go-authored definitions need nothing of their own. Two files that define one name are refused at load when
`metadata.cue` names it; a definition that differs by version is what crate lines are for.

#### Crates and their lines

Crates stay independent of addons. A crate decides which of its lines it can install; the addon installing it can
only narrow that set.

```cue
// addons/crossplane/metadata.cue
crates: crossplane: lines: [
	{apiVersion: "v1alpha1", if: parameter.version =~ "^[^0-9]*1([^0-9]|$)", label: "Crossplane 1"},
	{apiVersion: "v2alpha1", if: parameter.version =~ "^[^0-9]*2([^0-9]|$)", label: "Crossplane 2"},
]

// addons/kserve/metadata.cue: one member of a line, only on the LLM path
crates: kserve: definitions: [
	{name: "llm-inference-service", if: parameter.llm, label: "LLM serving"},
]
```

**The effective set is the crate's own `enabled` AND the installer's selection.**

| Crate's `enabled` | Installer's selection | Installed |
| --- | --- | --- |
| true | listed, `if` holds | yes |
| true | listed, `if` false | no |
| true | not listed | yes |
| false | anything | no: the installer can never force a line on |

| Rule | Why |
| --- | --- |
| A crate's own `enabled` (`_crate.cue`, `v<N>/_version.cue`) sees only its own `parameter`, `context.crate`, `context.apiVersion`, `context.namespace`, `context.cluster`, `system.apis` and CueX's read-only packages | There is no `context.addon`: a crate behaves the same whoever installs it |
| A literal `enabled: true` stays valid | Every crate published so far |
| Selection is by crate name, for inline (`crates/<name>/`) and imported (`crates/_imports.cue`) crates alike | One rule wherever the crate comes from |
| A selection naming a line or definition the crate doesn't have is refused at plan | A crate upgrade that drops `v1` shouldn't make the addon's `v1` entry quietly mean nothing |
| A standalone install narrows the same way, through the `crate` component's `lines` and `definitions` properties | One mechanism: the addon's plan sets those properties on the `type: crate` component it renders |

```yaml
# A standalone install, narrowed to Crossplane 2's line
components:
  - name: crossplane
    type: crate
    properties:
      version: 1.0.0
      lines: {v1: false}             # unlisted lines stay as the crate decides; true never forces one on
      definitions: {}                # same shape, by definition short name
```

The properties are maps from name to `bool` rather than allow-lists, so a line the crate adds in a later version
installs unless someone turned it off, which is what "the crate decides" means.

### Evaluation order

```
1  load          metadata.yaml, metadata.cue (ParseDocument), parameter.cue, definitions/, godef/, crates/
                 refused: identifiers other than parameter and system, undeclared parameter paths, undeclared
                 system.apis names, non-static fields, two files defining a name metadata.cue conditions
2  args          enable: the user's args.  upgrade: the stored args Secret merged with the new ones (as today)
3  validate      parameter.cue unified with the args, alone; defaults filled.  A conflict refuses here
4  discover      system.apis: one discovery read (a dependency inherits its parent's results)
5  plan          Document.Select: the dependencies, requirements, definitions and crate selections that apply
                 crate selections checked against the crates' lines and definitions
6  system        the floor, then each applying system.conditional entry
7  dependencies  each applying one: version checked, enabled if missing (all of them, #7783)
8  render        template.cue + resources/ (with context.system.apis), only the applying definitions and their
                 schemas, the type: crate components carrying lines and definitions
9  crates        per crate, per line: its own enabled (condition.ParseFile, the crate's scope) AND the selection
10 apply         the Application and the applying objects; what stopped applying is pruned or refused (below)
11 record        args Secret as today; the plan as an annotation on the addon Application, read by status and VelaUX
```

Steps 3 to 6 touch nothing. `vela addon enable --dry-run` stops after 6 and prints the plan. Step 9 runs where the
crate renders: eagerly in `pkg/addon/service` for inline crates, in the `crate` component's provider for imported ones.

### Failure messages

Each names the entry and its expression, from `*condition.Error`, so the fix is obvious:

| Step | Message |
| --- | --- |
| 1 | `addon crossplane: metadata.cue: crates.crossplane.lines[1] (v2alpha1): reads parameter.verison, which the parameters do not declare` |
| 1 | `addon kserve: metadata.cue: dependencies[1] (envoy-gateway): may read only parameter, system; found context` |
| 1 | `addon kserve: metadata.cue: dependencies[1]: fields other than if must be static` |
| 3 | `addon crossplane: parameter version: conflicting values 2 and string (from version=2)` |
| 5 | `addon kueue: metadata.cue: dependencies[0] (hami): if parameter.hamiQuotas: not a bool (found "yes")` |
| 5 | `addon crossplane: metadata.cue: crates.crossplane.lines[0] selects line v1alpha1, which crate crossplane 2.0.0 does not have` |
| 6 | `addon crossplane requires kubernetes >=1.31.0 for Crossplane 2 (parameter.version =~ "^[^0-9]*2([^0-9]\|$)"); the cluster runs 1.30.4` |
| 7 | `addon crossplane requires fluxcd >=2.3.0 for Flux installer; fluxcd 2.1.0 is installed` |
| 10 | `addon crossplane: line v2alpha1 of crate crossplane no longer applies (version is 1.20.0) but crossplane-v2alpha1-xrd is used by Applications shop/infra, ops/mrap; move them off it or keep version on 2.x` |

An unmet requirement that applies is a refusal, not a warning (issue question 7): it is checked before anything is
installed, so refusing costs nothing and a warning would leave a half-working addon. `--skip-version-validating` still
skips step 6, as today.

### Upgrades and what stops applying

The addon Application already records the definition names it installed (`passDefInAppAnnotation`); the recorded plan
adds the crate lines and members. After an upgrade re-plans:

| Change | Result |
| --- | --- |
| Something starts applying | Installed |
| A definition stops applying, unused | Deleted |
| A definition stops applying, used by an Application | The upgrade is refused before anything changes, naming the Applications |
| A crate line or member stops applying | As a definition, in 1.12; see below for how this meets KEP-2.20 |
| A dependency stops applying | Left installed. The CLI says so: `fluxcd was installed for the Flux installer and crossplane no longer needs it; disable it if nothing else does` |
| A system requirement stops applying | Nothing to do |

"Used" is the check `vela addon disable` already makes (`checkAddonHasBeenUsed`), per definition rather than per
addon. Definitions are pruned because the addon owns them and the conditions say exactly which (issue question 2);
dependencies are not, because the addon doesn't own them.

#### How a deselected line meets KEP-2.20's line deprecation

KEP-2.20 says a line whose `enabled` turns false enters a reversible deprecation: its definitions stay, existing
Applications keep working, and admission blocks new references. An installer turning a line off is the same event:
the line is no longer enabled for this install, for a reason that can be undone.

| | 1.12 (no line deprecation yet) | Once KEP-2.20's deprecation lands |
| --- | --- | --- |
| Line deselected, unused | Its definitions and auxiliary objects are removed | Deprecated; removed only by the explicit removal action |
| Line deselected, in use | The upgrade is refused, naming the Applications | Deprecated, nothing refused: existing Applications carry on, new ones are blocked |
| Line selected again | Installed | Back to Active, as 2.20's `disabled-by-context` path |

The refusal is the 1.12 stand-in for deprecation: both guarantee that no running Application loses its definition.
When deprecation ships, the plan records a deselected line as deprecated instead of refusing, and nothing in
`metadata.cue` changes.

## Worked example: Crossplane 1 and 2 as crate lines

### The layout

Today (catalog#830) the version-specific definitions sit in `conditional/` with `// +if` markers, and
`hack/addon-optional/sync.sh` renders them into `resources/conditional.cue` as `addon-def-*` outputs:

```
addons/crossplane/                        addons/crossplane/
  metadata.yaml                             metadata.yaml        system.vela >=1.12.0
  parameter.cue                             metadata.cue         crates: crossplane: lines, system.conditional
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

| | `version=1.20.0` | upgrade to `version=2.5.0` | back to `version=1.20.0` |
| --- | --- | --- | --- |
| Line `v1alpha1` (`crossplane-v1alpha1-*`) | installed | deselected: removed if unused, refused if used | installed |
| Line `v2alpha1` (`crossplane-v2alpha1-*`, incl. `activation-policy`) | not installed | installed | deselected: removed if unused, refused if used |
| `system.conditional` kubernetes `>=1.31.0` | not checked | checked first; a refusal changes nothing | not checked |
| `fluxcd` (with `installWith=flux`) | installed | unchanged | unchanged |

On 1.12 the upgrade from 1 to 2 refuses while any Application uses a `crossplane-v1alpha1-*` definition, which is the honest
answer: those Applications target Crossplane 1's API. Once line deprecation lands, the same upgrade deprecates `v1alpha1`
instead, and they carry on.

## Migration from `conditional/` and `hack/addon-optional`

| Today | After |
| --- | --- |
| `conditional/<name>.cue` with `// +if <expr>`, one name per major (Crossplane) | A crate under `crates/<addon>/` with a line per major; `metadata.cue` `crates.<addon>.lines` carries the expressions |
| `conditional/<name>.cue` with `// +if <expr>`, one optional definition | Moved to `definitions/<name>.cue` with the marker removed; a `metadata.cue` `definitions` entry carries the expression |
| `optional/<param>/<name>.cue` | Moved to `definitions/<name>.cue`; `{name: "<name>", if: parameter.<param>}` in `metadata.cue` |
| `+if-label` / `+if-text` | `label` on the entry; `+if-text` is dropped (the expression is shown when there's no label) |
| `resources/conditional.cue`, `resources/optional-<param>.cue` (generated) | Deleted |
| `hack/addon-optional/sync.sh` and its `--check` in catalog CI | Retired; `hack/addon-docs` reads `metadata.cue` through `condition.ParseDocument` |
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

A real enable prints the dependency and crate lines only; `-v` adds the rest. `vela addon status <name> -v` shows the
recorded plan, and `vela addon upgrade` prints what it will install, update and prune before doing it.

### VelaUX

VelaUX reads addons through `pkg/addon`, so the parser and evaluator are shared. A new `pkg/addon` function,
`PlanAddon(pkg, args)`, returns the plan the CLI prints and backs one VelaUX endpoint.

| Where | Shows |
| --- | --- |
| Addon page, not enabled | Every entry from `metadata.cue` with its condition: "fluxcd, for Flux installer", "Line v2alpha1, for Crossplane 2", the expression where there's no label. No plan call: the list endpoints carry `Document.Entries` |
| Enable form | Re-plans as the parameters change: which dependencies will be installed, which lines and definitions apply, requirements not met, before Enable is pressed |
| Addon page, enabled | What is installed, from the recorded plan; entries that don't apply are greyed with their condition |
| Upgrade form | What will be installed, updated and pruned; anything that would be pruned but is in use, with its Applications |

`UIData` gains the parsed entries, so `GET /addons` and `GET /addons/<name>` carry them without evaluating anything.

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

- Addon conditions are pure CUE over `parameter` and `system.apis`: no imports, no `context`, no providers, no other
  identifiers, refused at parse. Discovery reads only which API kinds are served, with the identity already enabling
  the addon.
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
| Metadata loading | `pkg/addon/addon.go:496` (`readMetadata`), `:270` (`GetUIDataFromReader`), `:315` (`GetInstallPackageFromReader`); `pkg/addon/type.go:107` (`Meta`), `:134` (`Dependency`), `:146` (`SystemRequirements`), `:51` (`InstallPackage`) | Read `metadata.cue` through `condition.ParseDocument`, compiled `parameter.cue` as the scope's schema; carry the entries on `UIData` and `InstallPackage` |
| Enable path | `pkg/addon/helper.go:61` (`EnableAddon`), `:119` (`PrepareLocalInstallPackage`), `:147` (`EnableAddonByLocalDir`); `pkg/addon/addon.go:888` (`enableAddon`) | Validate, discover, plan before the system check at `:895`; the plan passed down |
| System check | `pkg/addon/addon.go:1748` (`checkAddonVersionMeetRequired`); `pkg/addon/service/renderer.go:611` (`validateSystemRequirements`) | Floor plus applying `system.conditional`, `api` entries through discovery |
| Dependency install | `pkg/addon/addon.go:970` (`installDependency`), early returns at `:1035` and `:1060` (#7783); `:1078` (`validateAddonDependencies`), `:1432` (`checkDependency`) | Only applying dependencies; every one installed; `system.apis` results inherited |
| Definition rendering | `pkg/addon/addon.go:613` (`RenderDefinitions`), `:445` (`readDefFile`); `pkg/addon/addon.go:1475` (`dispatchAddonResource`: `RenderApp` at `:1476`, `RenderDefinitions` at `:1492`, `passDefInAppAnnotation` at `:1525`) | Skip definitions and their schemas that don't apply; record the plan |
| Template context | `pkg/addon/render.go:313` (`RenderApp`) | `context.system.apis`; parameter validation split out as step 3 |
| Prune and in-use | `pkg/addon/utils.go:57` (`passDefInAppAnnotation`), `:93` (`checkAddonHasBeenUsed`) | Per-definition use check; refuse before apply |
| Crates in the addon | `pkg/addon/crate_import.go:103` (`parseCrateImports`), `:217` (`RenderCrateComponents`); `pkg/addon/crate_inline.go:50` (`readInlineCratesDir`), `:176` (`RenderInlineCrateComponents`); `pkg/addon/service/renderer.go:330` (`resolveAndRender`, crates at `:383` and `:409`) | Set `lines` and `definitions` on each `type: crate` component from the plan |
| Crate side | `pkg/crate/parse.go:117` (`enabled` read as a literal bool), `pkg/crate/crate.go:31` (`Line.Enabled`), `pkg/crate/service/render.go:368` (`enabledLines`); `vela-templates/definitions/internal/component/crate.cue:127` (`parameter`) | `enabled` through `condition.ParseFile`; `lines` and `definitions` properties ANDed in |
| Evaluator | `pkg/cue/condition` (`f6422eea1`, local) | Used as is |

## Test Plan

Test tiers as the workspace names them: E2E runs against simulated clusters, Acceptance against a real one.

| Tier | Covers |
| --- | --- |
| Unit, `pkg/cue/condition` | Already in place: listing without parameters, select, an unset term is false, refusals at parse, errors naming entry and expression, file conditions through a compiler |
| Unit, `pkg/addon` | `metadata.cue` read through every reader (git, local dir, versioned registry); merge with `metadata.yaml`; floors refused in `metadata.cue`; the plan, table-driven per scenario above; crate selection AND (the four rows of the table); a selection naming a missing line refused; same-name collisions; order (a fake installer shows step 3 refuses before step 7 calls anything); every applying dependency installed (fails today, #7783); prune and refuse decisions per row of the upgrade table |
| Unit, compatibility | An addon tree with `metadata.cue` and `crates/` classified by v1.10.10's, v1.11.2's and v1.12.0-alpha.3's pattern rules: `metadata.cue` dropped, the floor read |
| Unit, `pkg/crate` | `_version.cue` and `_crate.cue` `enabled` as an expression through `condition.ParseFile`; a literal still works; `context.addon` refused; `lines` and `definitions` properties narrowing `enabledLines` |
| Envtest, `pkg/addon` | Enable and upgrade against an API server: the plan annotation written; a deselected, unused line removed; a deselected line in use refused with the Applications named and nothing changed; `system.apis` from real discovery with a CRD installed and not |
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
| Reads | `parameter`, and `system.apis` from one discovery per plan | The cluster, through a Source (KEP-2.16) |
| Evaluated | Once per enable or upgrade, before installing | Live, re-checked as the Source refreshes |
| When it turns false | Pruned if unused, refused if used; deprecated once 2.20's lifecycle lands | The line is deprecated (KEP-2.20) |

The two compose: under 2.32 a member installs when its line holds **and** the installer's selection holds. The
mapping for `vela crate convert <addon>` is one to one, and 2.32's conversion proof (the rendered Application equal
before and after) covers it:

| 2.33 (addon) | 2.32 (crate) |
| --- | --- |
| `metadata.cue` `definitions[]` | `if` on the member |
| `metadata.cue` `dependencies[]` | `if` on a `requires.crates` entry |
| `crates.<name>.lines[]` | The same selection on a `requires.crates` entry |
| `system.vela`, `system.conditional[]` | `requires.vela`, with the same conditional entries |
| `pkg/cue/condition` | Reused for every install-parameter condition |

KEP-2.20 says `crates/_imports.cue`'s `enabled` may read `parameter.*`. This KEP puts addon parameters in
`metadata.cue` instead, so `_imports.cue` stays literal data, as `parseCrateImports` reads it today.

## Alternatives Considered

| | A: `if` in `metadata.yaml` + `// +if` on files (the previous draft) | B: all metadata as CUE | C: the template declares its requirements | Chosen: `metadata.cue` overlay, conditions as data |
| --- | --- | --- | --- | --- |
| Shape | One CUE expression per YAML entry or file comment | `metadata.cue` replaces `metadata.yaml`, evaluated over `parameter` | `requires: {...}` beside `output` | `metadata.yaml` unchanged; `metadata.cue` adds entries whose `if` is an expression |
| Listing without parameters | Yes | Only by evaluating per parameter set | Needs a render | Yes: `ParseDocument` reads every entry |
| Older vela | Reads `if:` as data and ignores it; a list under `system.kubernetes` would break its parse | Can't read the addon: `metadata.yaml` is what names it | Ignores the output silently | Skips the file; reads the floor and refuses |
| Conditions inside crates | A `// +if` in a crate's definition reads the addon's parameters, tying the crate to one installer | | | The installer narrows from outside; the crate stays independent |
| Where a definition's condition lives | Beside the definition | | | In one file, by name, for CUE, YAML and `godef/` alike |

**A** kept each condition beside what it guards, but split conditions over two syntaxes (a YAML field and a comment
marker), needed a `system.conditional` sibling key in `metadata.yaml` purely to keep older parsers happy, and made
crates depend on addon parameters the moment a crate member carried a marker. **B** answered the listing problem only
with a second, static metadata, which is what `metadata.yaml` already is: keeping it and adding conditions as data is
B's strength without its cost. **C** makes "what could this addon install" answerable only by rendering every
combination.

### Why per-definition conditions sit in `metadata.cue`, not `// +if`

Per-definition conditions stay: KServe's `llm-inference-service` belongs to the same line as the rest of KServe and
only installs with `llm=true`, and cert-manager's default issuer is one optional definition, not a version. They are
written as `metadata.cue` entries by name rather than as `// +if` comments, because:

- a crate's definition file can't read the addon's parameters, so a marker in `crates/` would break crate
  independence, while `crates.<crate>.definitions` narrows from outside;
- one file holds every condition an addon has, so VelaUX, the doc generator and catalog CI read one place with one
  parser (`ParseDocument`) instead of walking every file's comments;
- keyed by name, the same entry covers `godef/` definitions, so defkit needs no marker of its own;
- a comment can't be checked by `cue fmt` or `cue vet`, and CUE's own file-level `@if(...)` already means a build tag.

## Decisions

| Question | Decision |
| --- | --- |
| Where conditions go | An optional `metadata.cue` beside `metadata.yaml`; `if` is a field, every other field static |
| Release | 1.12, alongside crates, as its own PR (`pkg/addon` and the `crate` component, plus VelaUX) |
| The evaluator | `pkg/cue/condition`, shared with crates; addon scope is `parameter` and `system`, no imports |
| An unset parameter | Makes the term that reads it false; the rest of the expression still counts. Defaults from `parameter.cue` apply first; typos are caught by the declared-path check |
| Crates | Independent of addons: no `context.addon`; the addon narrows lines and members by crate name; effective set is the crate's `enabled` AND the selection |
| Per-definition conditions | Kept, as `metadata.cue` `definitions` and `crates.<crate>.definitions` entries by name; `// +if` retired |
| Requirements that aren't addons | `system.apis`, visible to conditions, to dependencies' plans and to the template |
| Something in use that stops applying | Refused before anything changes, naming the Applications; for crate lines this becomes KEP-2.20 deprecation when that lands |
| The `installDependency` early return | Its own bug, #7783, fixed ahead of this KEP |
| `godef/` modules | Covered by name through `metadata.cue`; nothing Go-specific |

Which lines a crate installed is visible after the fact: the crate's Application carries a `definition.oam.dev/crate-lines` annotation, and the `vela-app` source reports `crate: {name, version, lines}` (kubevela `fix/crate-type-resolution`, d5d6b7147).

## Open Questions

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | ~~Crates have no `parameter`.~~ Settled: `_crate.cue` declares `parameter`, and a crate's `enabled` reads are checked against it at parse (kubevela `fix/crate-type-resolution`). | Closed. |
| 2 | Which cluster is `context.cluster` for a crate's `enabled`, when its runtime objects go to placement clusters? | The hub (`local`), where its definitions install. Per-placement-cluster evaluation is 2.32's live line conditions. |
| 3 | Should `metadata.cue` gate a whole crate (`crates.<name>.if`)? | Not in 1.12. Deselecting every line does it, and a struct with an `if` and nested conditional entries isn't an entry `ParseDocument` can read today. |
| 4 | `_imports.cue`'s `sources[].versions` is an allow-list of lines (unlisted off), not enforced today (`crate_import.go:131` warns). | Enforce it through the same `lines` property in 1.12, unchanged in meaning, as the static narrowing; `metadata.cue` narrows further. |
| 5 | The `addon` component path (`pkg/addon/service`) never installs dependencies. | Refuse there when an applying dependency isn't installed, naming it and its condition; installing from inside a render is out of scope. |
| 6 | The CLI enable (`dispatchAddonResource`) doesn't render crate components on master; only `pkg/addon/service` does. | Crate selection lands where crates render; whether the CLI path renders crates is the crates work's call, not this KEP's. |
| 7 | Crossplane as two whole lines duplicates four definitions. | Accept it: a line is self-contained and `vela def test` runs per line. The alternative, shared ones in `definitions/` beside the lines, mixes `crossplane-provider` and `crossplane-v2alpha1-xrd` naming. |
| 8 | Should addon conditions see any `context` (addon name, namespace)? | No in 1.12: none of the scenarios needs it, and the scope can add `context` later without changing a file. |
| 9 | Views and config templates under a condition. | Not in 1.12; add `views` and `configTemplates` blocks with the same entry shape when an addon needs them. |

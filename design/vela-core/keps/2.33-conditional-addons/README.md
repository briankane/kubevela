# KEP-2.33: Addons Conditioned on Their Parameters

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)
**Issue:** [kubevela/kubevela#7778](https://github.com/kubevela/kubevela/issues/7778)
**Builds on:** [KEP-2.13](../2.13-addons/README.md) (addons), [KEP-2.20](../2.20-crate-versioning/README.md) (`_imports.cue` `enabled`)
**Sits beside:** KEP-2.32 (One Crate Model), see [Relationship to KEP-2.32](#relationship-to-kep-232)
**Repos:** kubevela/kubevela (`pkg/addon`, `vela addon`), kubevela/velaux (addon page, enable form), kubevela/catalog (`hack/addon-optional`, `hack/addon-docs`, the addons), kubevela.github.io (addon authoring docs)

What an addon installs often depends on how it is enabled, but only its `template.cue` and `resources/` can see the
parameters. This KEP lets the rest of an addon depend on them too: a definition file, a dependency and a system
requirement can each carry a condition, a CUE expression over `parameter`, evaluated once the parameters are validated
and before anything is installed.

```cue
// definitions/crossplane-activation-policy.cue
// +if parameter.version =~ "^[^0-9]*2([^0-9]|$)"
"crossplane-activation-policy": {
	type: "component"
	...
}
```

```yaml
# metadata.yaml
dependencies:
  - name: cert-manager
    version: ">=3.0.0"
  - name: fluxcd
    version: ">=2.3.0"
    if: parameter.installWith == "flux"
system:
  vela: ">=1.13.0"
  kubernetes: ">=1.33.0"
  conditional:
    - if: parameter.version =~ "^[^0-9]*2([^0-9]|$)"
      kubernetes: ">=1.35.0"
```

It targets today's addon format on the 1.x line. No new CRD, no controller change.

## Problem

### How an addon is read and installed today

`vela addon enable`, `vela addon upgrade` and VelaUX all go through `pkg/addon` (`EnableAddon` → `Installer.enableAddon`):

```
load              metadata.yaml       yaml.Unmarshal into Meta (Dependency is {name, version}; system is {vela, kubernetes})
                  definitions/        every .cue and .yaml file, unread beyond its extension
                  parameter.cue       kept as text
                  │
check system      checkAddonVersionMeetRequired(Meta.SystemRequirements)       no parameters involved
                  │
dependencies      installDependency: every entry, before anything renders
                  │
render            RenderApp: parameter.cue unified with the args, template.cue + resources/   first time parameters are read
                  RenderDefinitions: every file in definitions/
                  │
apply             Application, definitions, schemas, views, args Secret
```

Two things follow. **Parameters are first validated at render**, after dependencies are already installed, so a typo
in an argument can leave a dependency enabled and the addon not. And **only the template sees them**, so nothing else
can vary with them.

### Scenarios from the catalog revamp

| Scenario | Example | What addons do today |
| --- | --- | --- |
| A definition only when a parameter is on | cert-manager's `cert-manager-default-issuer` policy, with `namespaceIssuers=true` | `optional/<param>/` rendered into `resources/` as a component, guarded by the parameter (catalog `hack/addon-optional`) |
| Definitions that differ by version | Crossplane 1 and 2 ([kubevela/catalog#830](https://github.com/kubevela/catalog/pull/830)): `crossplane-xrd` has a body per major, `crossplane-activation-policy` exists only on 2; `version`'s major picks them | `conditional/<name>.cue` with a `// +if` marker, generated into `resources/` the same way |
| A dependency for one installer only | `installWith=flux` needs Flux 2.3 or later; `installWith=argo` needs Argo CD | Docs only |
| A dependency for one feature only | KServe's LLM path needs Gateway API and Envoy Gateway; Kueue's `hamiQuotas` needs HAMi | Docs only |
| Requirements that differ by version | A Kubernetes or KubeVela floor that is higher on a tool's newer major | One `system` floor for the whole addon, the highest |
| A different chart or setting per mode | KServe: the `vela` installer uses the minimal CRD chart (#7782), Flux the full one | In the template; works today |
| Showing what will be installed | VelaUX lists every definition an addon ships | It can't tell which apply for the parameters chosen |

Rendering definitions into `resources/` installs the right ones, but they stop being definitions to the tooling: the
doc generator only reads `definitions/`, VelaUX's addon page doesn't list them, and they skip the definition path
(ownership, the definition-name conflict check).

## Goals

- A definition file applies only when its condition holds, and stays a definition everywhere else (docs, VelaUX,
  conflict checks, `vela def test`).
- A dependency is required and installed only when its condition holds.
- A system requirement is checked only when its condition holds.
- Parameters validated before anything touches the cluster.
- The CLI and VelaUX show what applies for the parameters chosen, before enabling and on upgrade.
- Upgrades re-evaluate: a definition that stops applying is removed, safely.
- Older addons unchanged; older KubeVela refuses a new addon cleanly rather than installing the wrong thing.

## Non-Goals

- Conditions that read the cluster. "Does this cluster support it" is KEP-2.32's line conditions; here the person
  enabling the addon decides, through its parameters.
- Changing the template. A chart per mode (KServe) is already the template's job and stays there.
- Passing parameters to a dependency (issue question 6). A dependency is required, not configured: two addons
  wanting different settings on one shared fluxcd has no good answer, and the dependency's own enable is where its
  settings belong.
- Disabling a dependency that stops applying. Something else may use it.
- Conditions on `resources/` or `template.cue`, which see the parameters already.

## Options

| | A: `if` in `metadata.yaml` + `// +if` on files | B: `metadata.cue`, evaluated with the parameters | C: the template declares its requirements in an output |
| --- | --- | --- | --- |
| Shape | One CUE expression per entry or file | All metadata as CUE over `parameter` | `requires: {addons: [...], definitions: [...]}` beside `output` |
| Listing an addon (no parameters yet) | Every entry, each with its condition: VelaUX can show "fluxcd, when `installWith` is `flux`" | Only with parameters; the listing needs a second, static metadata | Needs a render; the possible set is not knowable |
| Static checks | Each expression parsed at load, its `parameter` paths checked against `parameter.cue` | Whole-file CUE, harder to say what is conditional | Only by rendering every combination |
| Older vela | Ignores `if` and `+if` (reads them as data and comments), checks the floor | Can't read the addon at all: `metadata.yaml` is what names it | Ignores the output silently |
| Doc generator | Reads the same keys and comment | Evaluates CUE per combination | Renders per combination |
| Where a definition's condition lives | Beside the definition | Away from it, mapped by file name | Away from it, mapped by file name |
| Cost | Small: a condition field, a marker reader, one evaluator | A new metadata format alongside the old | Render before dependencies, which today render after |

**Recommendation: A.** It keeps the condition where the thing it guards is written, keeps `metadata.yaml` readable
without evaluating anything, and lets every reader (CLI, VelaUX, doc generator, catalog CI) list all entries with
their conditions. B and C both make "what could this addon install" a question you can only answer per parameter
set.

### Why a comment, not `@if(...)`

CUE already has a file-level `@if(...)` attribute: a build constraint over `-t` tags. A file starting
`@if(parameter.version ...)` means something else to `cue eval` and `cue vet`, and drops the file when no tag is set.
The comment form follows the markers definition tooling already reads (`+usage`, `+ignore`, `+immutable`), and the
catalog's `conditional/` files use it already. YAML files take `# +if <expr>`.

## Design

### Conditions

A condition is one CUE expression that must evaluate to a `bool`.

| Rule | Why |
| --- | --- |
| It sees `parameter` and `system.apis` | `parameter` is what the person asked for; `system.apis` is what discovery found (below), read once per plan and recorded with it. `clusters` is a parameter already, so it is visible. KubeVela and Kubernetes versions stay in `system` requirements, not conditions. |
| `parameter` is the args over `parameter.cue`'s defaults, exactly what `resources/` see | One meaning of `parameter.x` in the whole addon |
| Imports, other identifiers and `context` are refused at load | No reads beyond `parameter` and the discovery the plan already did |
| Every `parameter.<path>` it reads must be declared in `parameter.cue`, refused at load otherwise | A misspelt parameter would otherwise make a condition quietly false |
| An optional parameter left unset makes the condition false | `parameter.llm == true` reads naturally; in CUE `==` on a missing field is an incomplete error, and `&&` does not short-circuit, so authors could not guard it in the expression |
| Any other error, or a non-`bool`, refuses the enable | |
| One `+if` per file, in the file's first comment group | Write `&&` to combine; two markers is ambiguous |
| `+if-label` and `+if-text` beside it are display text | The catalog uses them already ("Crossplane 2"); VelaUX and the docs show the label where there is one, the expression otherwise |

### Requirements that aren't addons: `system.apis`

Some requirements are an API being served, whoever installed it: Argo CD put in outside KubeVela, or any Gateway API
implementation. `system.apis` names them, and the plan reads them from discovery once, as it reads the Kubernetes
version.

```yaml
system:
  apis:
    argocd:      {group: argoproj.io, kind: Application}
    gateway:     {group: gateway.networking.k8s.io, kind: Gateway}
  conditional:
    - api: argocd                    # refuse unless served
      if: parameter.installWith == "argo"
dependencies:
  - name: envoy-gateway
    if: parameter.llm && !system.apis.gateway   # install one only if none is there
```

| Rule | Why |
| --- | --- |
| Each entry is named, and its result is a `bool` at `system.apis.<name>` | Conditions on dependencies, other requirements and definitions read it: "install an implementation only if there isn't one" |
| The template sees the same results as `context.system.apis` | A template can render for what is there (an `HTTPRoute` only when Gateway API is served) without its own cluster read |
| A dependency's own plan sees the results of the addon that brought it in | One discovery per enable, so an addon and its dependencies agree on what the cluster serves |
| Results are recorded with the plan on the addon Application | Upgrade compares old and new results as it compares parameters; VelaUX shows what was found |
| Offline (`vela addon plan`, the doc generator) takes `--apis gateway=true` or reports each branch | The same inputs still give the same plan |
| An `api` entry under `conditional` refuses when not served, naming the condition | As for the Kubernetes floor |

### Where conditions go

| Place | Form | A missing condition means |
| --- | --- | --- |
| `definitions/*.cue`, `definitions/*.yaml` | `// +if` / `# +if` | Always applies, as now |
| `config-templates/`, `schemas/`, `views/` | The same marker | Always applies |
| `metadata.yaml` `dependencies[]` | `if:` on the entry | Always applies |
| `metadata.yaml` `system` | `vela` and `kubernetes` stay strings, the floor every choice needs; `system.conditional[]` entries add `if:` plus `vela` and/or `kubernetes` | Only the floor applies |

`schemas/`, `views/` and `config-templates/` are in scope (issue question 4) because the loader applies them wholesale
too. A UI schema follows nothing implicitly: a definition's schema file carries the same marker as the definition.

The same addon may list a dependency twice under different conditions (`fluxcd >=2.3.0` for flux, a newer range for a
feature that needs it); every entry that applies must be met.

#### Why `system.conditional`, not a list under `kubernetes`

#7778 sketches `kubernetes:` as a list of `{version, if}`. Older vela unmarshals `system.kubernetes` into a string, so a
list there fails `metadata.yaml` outright: the addon drops out of every older listing with a registry read error,
and its `system.vela` floor is never read, so the user never sees the message that says why. Keeping the scalars and
adding a sibling key keeps older vela reading the floor and refusing with the message it already has.

### Evaluation order

```
1  load          metadata.yaml, parameter.cue, every file and its marker
                 conditions parsed; imports, stray identifiers, undeclared parameter paths refused
2  args          enable: the user's args.  upgrade: the stored args Secret merged with the new ones (as today)
3  validate      parameter.cue unified with the args, alone.  A conflict refuses here, before anything is installed
4  plan          every condition evaluated: the dependencies, requirements and files that apply
                 two applying files that define the same name: refused
5  system        the floor, then each applying conditional entry
6  dependencies  each applying one: version checked, enabled if missing
7  render        template.cue + resources/ (unchanged), and only the applying definitions/, schemas/, views/, config-templates/
8  apply         the Application and the applying objects; definitions that stopped applying pruned (below)
9  record        args Secret as today; the plan as an annotation on the addon Application, read by status and VelaUX
```

Steps 3 to 5 touch nothing. A dry run (`vela addon enable --dry-run`) stops after 4 and prints the plan.

Today's `installDependency` returns after the first dependency it installs, so an addon with two missing dependencies
gets one of them per run. Step 6 installs every applying dependency; the fix is worth landing on its own first, with
its own test.

### Failure messages

Each names the parameter that brought the thing in, so the fix is obvious:

| Step | Message |
| --- | --- |
| 1 | `addon crossplane: definitions/crossplane-xrd-v2.cue: +if reads parameter.verison, which parameter.cue does not declare` |
| 1 | `addon kserve: dependencies[2] (envoy-gateway): if may read only parameter, found context.cluster` |
| 3 | `addon crossplane: parameter version: conflicting values 2 and string (from version=2)` |
| 4 | `addon crossplane: definitions/crossplane-xrd-v1.cue and definitions/crossplane-xrd-v2.cue both apply and both define crossplane-xrd` |
| 4 | `addon kueue: dependencies[0] (hami): if parameter.hamiQuotas: not a bool (found "yes")` |
| 5 | `addon crossplane requires kubernetes >=1.35.0 when version is 2.x (parameter.version =~ "^[^0-9]*2([^0-9]|$)"); the cluster runs 1.33.4` |
| 6 | `addon crossplane requires fluxcd >=2.3.0 when installWith is flux; fluxcd 2.1.0 is installed` |
| 8 | `addon crossplane: crossplane-activation-policy no longer applies (version is 1.20.0) but is used by Applications shop/infra, ops/mrap; move them off it or keep version on 2.x` |

An unmet requirement that applies is a refusal, not a warning (issue question 7): it is checked before anything is
installed, so refusing costs nothing and a warning would leave a half-working addon. `--skip-version-validating` still
skips step 5, as today.

### Upgrades and what stops applying

The addon Application already records the definition names it installed (`passDefInAppAnnotation`). After an upgrade
re-plans:

| Change | Result |
| --- | --- |
| A file starts applying | Installed |
| A name still applies, from a different file (`crossplane-xrd` 1 → 2) | Updated in place: same name, new body. Applications using it carry on |
| A definition stops applying, unused | Deleted |
| A definition stops applying, used by an Application | The upgrade is refused before anything changes, naming the Applications |
| A dependency stops applying | Left installed. The CLI says so: `fluxcd was installed for installWith=flux and crossplane no longer needs it; disable it if nothing else does` |
| A system requirement stops applying | Nothing to do |

"Used" is the check `vela addon disable` already makes (`checkAddonHasBeenUsed`), per definition rather than per
addon. Schemas, views and config templates that stop applying are deleted; nothing references them by use. This is
issue question 2's answer: definitions are pruned because the addon owns them and the conditions say exactly which;
dependencies are not, because the addon doesn't own them.

#### Worked example: Crossplane 1 to 2 and back

| | `version=1.20.0` | upgrade to `version=2.1.0` | back to `version=1.20.0` |
| --- | --- | --- | --- |
| `crossplane-xrd` | v1 body | v2 body, updated in place | v1 body, updated in place |
| `crossplane-activation-policy` | not installed | installed | deleted if unused; refused, naming Applications, if used |
| `system.conditional` kubernetes `>=1.35.0` | not checked | checked first; refusal changes nothing | not checked |
| `fluxcd` (with `installWith=flux`) | installed | unchanged | unchanged |

## CLI and VelaUX

### CLI

```
$ vela addon enable crossplane version=2.1.0 installWith=flux --dry-run
Plan for crossplane 1.0.0
  Requirements  vela >=1.13.0 ok, kubernetes >=1.33.0 ok, kubernetes >=1.35.0 (Crossplane 2) ok
  Dependencies  cert-manager >=3.0.0 installed 3.0.0
                fluxcd >=2.3.0 (installWith is flux) will install 2.6.0
  Definitions   14 of 15 apply; skipped: crossplane-xrd (Crossplane 1, replaced by Crossplane 2's)
```

A real enable prints the dependency and skipped-definition lines only; `-v` adds the rest. `vela addon status <name>
-v` shows the recorded plan, and `vela addon upgrade` prints what it will install, update and prune before doing it.

### VelaUX

VelaUX reads addons through `pkg/addon`, so the evaluator is shared. A new `pkg/addon` function, `PlanAddon(pkg,
args)`, returns the plan the CLI prints, and backs one VelaUX endpoint.

| Where | Shows |
| --- | --- |
| Addon page, not enabled | Every dependency and definition, each with its condition ("Installed when `installWith` is `flux`", or its `+if-label`) |
| Enable form | Re-plans as the parameters change: which dependencies will be installed, which definitions apply, requirements that aren't met, before Enable is pressed |
| Addon page, enabled | What is installed, from the recorded plan; definitions that don't apply are shown greyed with their condition |
| Upgrade form | What will be installed, updated and pruned; definitions that would be pruned but are in use, with their Applications |

`UIData`'s definition files and `Dependency` gain their condition and label, so the list endpoints carry them without a
plan call.

## Backward Compatibility

### Old addons on new vela

Unchanged. No marker and no `if` means always applies, which is today's behaviour. The only visible difference is
step 3: a bad argument is refused before dependencies install, not after.

### New addons on old vela

| The new addon uses | Old vela does |
| --- | --- |
| `if:` on a dependency | Ignores the key; installs every dependency |
| `// +if` on a file | Ignores the comment; applies every file, and where two share a name the last one wins |
| `system.conditional` | Ignores it; checks the floor |
| `system.vela` at the first release with this KEP | Refuses with today's version message, and offers the newest addon version that fits |

The floor is the whole mechanism (issue question 1): every version since `system` existed checks it first, so an
addon that uses conditions raises `system.vela` and old vela never gets as far as ignoring them. `vela addon package`
and catalog CI refuse an addon that uses a condition with a lower floor; enabling one from a local directory warns.
No new refusal for unknown keys is needed, and none could reach versions already released.

VelaUX checks `system.vela` against its own version (its Dockerfile stamps kubevela's `version.VelaVersion` with
VelaUX's). A VelaUX release must therefore pin a kubevela with this KEP before it ships under a version number the
floor admits.

### The catalog's `optional/` and `conditional/`

| Today | After |
| --- | --- |
| `conditional/<name>.cue`, `// +if <expr>` | Moved to `definitions/<name>.cue`, unchanged: the marker is already the native one |
| `optional/<param>/<name>.cue` | Moved to `definitions/<name>.cue` with one line added: `// +if parameter.<param>` |
| `resources/conditional.cue`, `resources/optional-<param>.cue` (generated) | Deleted |
| `hack/addon-optional/sync.sh` | Retired; `hack/addon-docs` reads `+if` from `definitions/` |
| `system.vela` | Raised to the first release with this KEP |

Users see no change: the same definitions install under the same names, owned by the same addon Application. The
first upgrade after the move applies them through the definition path instead of as `addon-def-*` outputs, so they
are recorded and conflict-checked from then on, and Applications using them carry on.

## Security

- Conditions are pure CUE over `parameter` and `system.apis`: no imports, no `context`, no CueX providers, no other identifiers. Discovery reads only which API kinds are served, with the identity already enabling the addon.
  Evaluated in the CLI or VelaUX process with plain `cuecontext`, bounded by the nesting check the addon render
  already applies to its parameters (`pkg/cue/nesting`) and a size limit on the expression.
- A condition only selects among what the addon declares. It cannot add a dependency, a file or a requirement, so it
  widens nothing a reviewer of the addon didn't already see, and every listing shows every entry with its condition.
- The plan endpoint evaluates registry CUE against caller-supplied args, as rendering an addon does today, and needs
  the same permission as reading the addon's details.
- Pruning deletes only definitions the addon Application records as its own, and never one in use.

## Test Plan

| Layer | Covers |
| --- | --- |
| Unit, `pkg/addon` | Marker parsing (CUE and YAML, first comment group, two markers refused, label and text); conditions (true, false, unset optional is false, non-bool, undeclared path, `context` and imports refused); `system.conditional` (floor plus entries, ANDed); the plan, table-driven per scenario above; same-name collisions; order (a fake installer shows step 3 refuses before step 6 calls anything); every applying dependency installed (fails today); prune decisions per row of the upgrade table |
| Unit, compatibility | New `metadata.yaml` unmarshalled into the old `Meta`: parses, floor read, conditional keys dropped |
| Unit, VelaUX | The plan endpoint; the list endpoints carry conditions |
| E2E (simulated clusters) | Crossplane's worked example end to end; cert-manager `namespaceIssuers` on, off, on; an addon with a conditional `fluxcd` enabled with `installWith=flux` and `argo`; an upgrade refused for an in-use definition, changing nothing |
| Acceptance (k3d) | Crossplane 1 and 2 from the migrated catalog addon, through the CLI and VelaUX; screenshots of the form re-planning |
| Catalog CI | Every conditioned addon has the floor; the doc generator lists conditioned definitions with their labels |

## Relationship to KEP-2.32

KEP-2.32 makes the crate the one unit of distribution and turns an addon into a crate with install parameters (its
phase 3). This KEP fixes today's addon format and is written so that it carries over unchanged; it competes with
nothing in 2.32.

| | KEP-2.33 condition | KEP-2.32 line condition |
| --- | --- | --- |
| Question it answers | Did the person enabling this ask for it? | Does this cluster support it? |
| Reads | `parameter`, and `system.apis` from one discovery per plan | The cluster, through a Source (KEP-2.16) |
| Evaluated | Once per enable or upgrade, before installing | Live, re-checked as the Source refreshes |
| When it turns false | Definition pruned if unused, refused if used | The line is deprecated (KEP-2.20); nothing is removed |

The two compose: under 2.32 a member installs when its line holds **and** its own condition holds. The mapping for
`vela crate convert <addon>` is one to one, and 2.32's conversion proof (the rendered Application equal before and
after) covers it:

| 2.33 (addon) | 2.32 (crate) |
| --- | --- |
| `// +if` on a definition, schema, view or config template | `if` on the member |
| `dependencies[].if` | `if` on a `requires.crates` entry |
| `system.vela`, `system.conditional[]` | `requires.vela`, with the same conditional entries |
| The evaluator and its rules | Reused for every install-parameter condition |

Two smaller ties. KEP-2.20 says `crates/_imports.cue`'s `enabled` may read `parameter.*`; today's
`parseCrateImports` reads it as literal data. This KEP's evaluator is what backs that, under the same rules. And 2.32's
open question 4 (a missing required crate: refuse or install) has a precedent here: addons install what applies, and
refuse what can't be found.

## Decisions

| Question | Decision |
| --- | --- |
| Where conditional requirements go | A sibling `system.conditional` list, so older vela still reads `system.vela` and refuses the addon cleanly. #7778 updated to match. |
| An unset optional parameter | Makes the condition false; typos are caught by the declared-path check. |
| Release | 1.13. The catalog keeps `hack/addon-optional` until it ships. |
| The `installDependency` early return | Filed as its own bug, #7783, to fix ahead of this KEP. |
| Requirements that aren't addons | `system.apis` in this KEP; its results are visible to conditions, to dependencies' plans and to the template. |
| A definition that stops applying but is in use | The upgrade is refused before anything changes, naming the Applications, as `vela addon disable` refuses today. |
| `godef/` modules | Aligned with CUE files: the same condition and evaluator, set per definition through defkit and emitted as the same `+if` marker, so the plan and VelaUX treat both alike. |

## Open Questions

None left from the draft; new ones go here.

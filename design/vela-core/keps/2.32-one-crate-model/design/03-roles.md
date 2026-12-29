# Design 03: Roles

**Companion to:** [KEP-2.32](../README.md), [KEP-2.15](../../2.15-operations/README.md), KEP-2.39 (triggers), KEP-2.40 (compositions)

> **TL;DR**
> - Seven roles, each a type in `vela/definition`. The set is closed: a role is controller code.
> - Components, traits and steps are synthesized into a program the legacy render path runs. Policies and sources are converted, once, into the legacy object their revision records. Triggers and actions are stored as Definitions and compiled by apptrigger.
> - 1.13's additions (compositions, idempotent steps, plane requirements, triggers, actions, operation and application templates) each fit as a field, a slot, a role or a member.

## At a glance

| Role | Stored as | Runs through | Revisioned | Pinned by | Context |
| --- | --- | --- | --- | --- | --- |
| `#Component` | Definition | v2 engine → component render | Yes | `@vN` | `component` / `composition-template` |
| `#Trait` | Definition | v2 engine → trait render | Yes | `@vN` | `trait` |
| `#WorkflowStep` | Definition | v2 engine → step definition (`V2StepDefinition`) | Yes | `@vN`, Operations | `workflowstep-template` |
| `#Policy` | Definition | PolicyDefinition from the revision | Yes | `@vN` | `policy-template` |
| `#Source` | Definition | SourceDefinition from the revision | Yes | `@vN`, Operations | `source-template` |
| `#Trigger` | Definition | apptrigger | Yes | `@vN` | `trigger-template` |
| `#TriggerAction` | Definition | apptrigger | Yes | `@vN` | `action-template` |

Crates and `vela def apply` of a legacy `.cue` keep installing policies and sources as the legacy kinds, since VelaUX's Sources page lists SourceDefinitions. `vela def apply` of a `vela/definition` file stores any role as a Definition.

## Components

```cue
import "vela/definition"

"web-service": definition.#Component & {
	description: "Runs a stateless web service"
	params: {
		image: {type: string, description: "Image to run"}
		port:  {type: int & >=1 & <=65535, default: 8080}
	}
	workload: resource: {
		apiVersion: "apps/v1"
		kind:       "Deployment"
		spec: template: spec: containers: [{name: context.name, image: params.image.value}]
	}
	status: {
		healthy: output.status.readyReplicas > 0
		message: "Ready: \(output.status.readyReplicas)"
	}
}
```

The workload's apiVersion and kind are derived into the header (`+gvk`), as a legacy definition's `workload.definition` is written by hand.

### Compositions (KEP-2.40)

A composition is a component with `type: "composition"` and three programs:

```mermaid
flowchart LR
    C["#Component<br/>type: composition"] --> A["#apply<br/>+render=#apply"]
    C --> R["#read<br/>+render=#read"]
    C --> D["#delete<br/>+render=#delete"]
    A & R & D --> CTX[composition-template context:<br/>records, observed, observeOnly, createKey...]
    C --> ENG[controller loader: compositionOf<br/>program from v2engine.Program<br/>status from CompositionJudge]
```

One role, not two. The programs are CUE definitions (`#apply`), not regular fields: cuex resolves provider calls in every regular field, hidden ones too, so an `apply` field would make its calls on every run and a `delete` field would delete during an apply. A definition runs only when the engine asks for it, as in the legacy form.

Found while building it, both in feature/next and fixed with failing tests first: the composition judge put `context:` ahead of the health policy, so a policy importing a package never compiled; and the v2 engine's status never checked for a compile error, so a broken status program called the component healthy.

## Traits

As today, with `appliesTo`, `appliesToComponents`, `podDisruptive`, `stage`, `workloadRefPath`, `requirements` as header fields, and `patch`, `patchOutputs`, `outputs`, `errors` as slots. Everything the controller reads off a TraitDefinition (dispatch stage, pod-disruptive restart hash, the trait label) is read off the Definition's header for a v2 trait.

## Workflow steps

```cue
rollout: definition.#WorkflowStep & {
	description: "Rolls out a component"
	idempotent:  true          // KEP-2.15: safe for an Operation to repeat
	params: component: {type: string}
	run: {
		apply: kube.#Apply & {$params: {...}}
	}
}
```

`run` is lifted to the template's top level, where the workflow engine runs its tasks. `idempotent` reaches the header (`attributes.idempotent`), the revision's step definition, and the access check that decides whether a step must wait for approval.

```mermaid
sequenceDiagram
    actor SRE
    participant O as Operation controller
    participant R as ResolveWorkflowStepRevision
    participant SD as StepDefinitions
    participant WF as workflow engine

    SRE->>O: Operation, template acme-web/v1/pause
    O->>O: FindTemplate: naming.DefinitionNameOf
    O->>R: step type rollout@v3
    R->>R: WorkflowStepDefinition? no
    R->>R: DefinitionRevision rollout-v3,<br/>role #WorkflowStep
    R-->>SD: revision holding a Definition
    SD->>SD: V2StepDefinition (idempotent kept)
    SD-->>WF: step definition
    WF->>WF: run
```

## Policies and sources

Neither is synthesized. The Definition controller converts them once, when it records the revision:

```mermaid
flowchart LR
    D["Definition<br/>role #Policy or #Source"] --> DC[Definition controller]
    DC --> J["Join: the source back from the spec"]
    J --> CV["Convert: vela/definition → legacy CUE"]
    CV --> FC["FromCUEString:<br/>PolicyDefinition / SourceDefinition<br/>(sources get their cache key stamped)"]
    FC --> REV["DefinitionRevision<br/>spec.definition + spec.policyDefinition<br/>or spec.sourceDefinition"]
    REV --> G1["GetCapabilityDefinition<br/>(latest or @vN)"]
    REV --> G2["ResolveSourceRevision<br/>(Operations, blueprints)"]
    G1 --> PE[policy engine, AppRevisions]
    G2 --> SE[sources engine]
```

So the policy engine, the sources engine, Operations' source pins, blueprints and ApplicationRevisions read exactly what they read today.

Their contexts:

| Context | Offers | Why |
| --- | --- | --- |
| `policy-template` | app, tenancy, delivery and cluster identity, published context, policy name and revision, `artifacts`, `appComponents`, `appWorkflow`, `appPolicies` | A policy renders in one of two places: with the components' rendered resources (`artifacts`), or Application-scoped with the Application's spec. A role has one context, so it is the union |
| `source-template` | app and cluster identity, `name` | What the sources engine pushes |

Rejected: converting at read time in `pkg/appfile` (it cannot import `pkg/definition`, and a copy of `FromCUE` with its cache key stamping would drift); materialising a legacy object beside the Definition (two sources of truth, name clashes).

Open: a v2 policy or source runs from its revision, so it can be used only once the controller records one.

## Triggers and actions (KEP-2.39)

TriggerDefinition and ActionDefinition (kube-trigger's CRDs, `spec.templates` with a `main.cue`) become two roles:

| Role | Slots | Context |
| --- | --- | --- |
| `#Trigger` | `watch`, `poll`, `schedule`, `schema`, `fire`, `output` | `trigger-template`: the event (`sourceType`, `event`, `data`, `timestamp`, `changed`, `old`, `previous`), appName, namespace |
| `#TriggerAction` | `run` (lifted, as a step's is) | `action-template`: the same |

`#TriggerAction`, not `#Action`: the Go SDK already has `sdk.Action`, a provider call.

```mermaid
flowchart TB
    APP["Application spec.triggers<br/>type: on-config-change[@vN]"] --> LT[apptrigger.LoadTrigger / LoadAction]
    LT --> PIN{"@vN?"}
    PIN -->|yes| RV["revision name-vN<br/>(refused if absent or another role)"]
    PIN -->|no| V2{"Definition in vela-system<br/>with the right header type?"}
    V2 -->|yes| USE[compile the stored program]
    V2 -->|"no, NoMatch, NotRegistered,<br/>or another role"| LEG[TriggerDefinition / ActionDefinition]
    RV --> USE
    LEG --> USE2[compile main.cue]
```

`structured.TemplatesSource` turns a `main.cue` plus its description and attributes into legacy CUE, so the converter and the decompiler treat the two kinds as any other. A crate member compiles with the packages of its role: apptrigger registers its trigger and action package sets with the crate reader (`crate.RegisterRolePackages`), so a trigger importing `vela/prometheus` or an action importing `vela/notify` can be a member.

Proof: all 32 shipped triggers and actions convert, read, and compile to the same top-level fields as their `main.cue` under the trigger and action compilers; a v2 action runs as its ActionDefinition does; all 32 decompile to all five SDKs with no raw escape and publish what Go does.

## Templates as members

OperationTemplates (KEP-2.15) and ApplicationTemplates (KEP-2.9) are crate members, not roles: they are not rendered by an engine, they are objects other controllers read.

| Piece | Behaviour |
| --- | --- |
| Document | `operationTemplates` and `applicationTemplates` on a line: `{name, labels, annotations, spec}`; also in `crate.cue` |
| Reader | The spec decoded strictly into the CRD type, so a misspelt field is refused, not pruned; DNS-label names, unique per kind in a line; a template needs steps or files |
| References | A `<this crate>/v<N>/<name>` reference (an OperationTemplate's steps and sources, an ApplicationTemplate's `requires.definitions`) must name a member of that type on that line; another crate's, or a bare name, is the cluster's |
| Render | In the line's definitions tier, after its definitions, so a template shares the line's condition and comes up with what it names |
| Names | Stored crate-prefixed (`acme-web-v1-pause`), with the definition identity; an Operation names it `acme-web/v1/pause` |
| SDKs | `OperationTemplate`, `ApplicationTemplate` on the Line builder in all five |

```mermaid
flowchart LR
    subgraph line["acme-web line v1"]
        STEP["step rollout"]
        SRC["source replicas"]
        OT["operation template pause"]
        AT["application template shop"]
        WS["component web-service"]
    end
    OT -->|"steps: acme-web/v1/rollout"| STEP
    OT -->|"sources: acme-web/v1/replicas"| SRC
    AT -->|"requires.definitions"| WS
    OP([Operation]) -->|"template: acme-web/v1/pause"| OT
```

<!-- code-links:begin -->
## Code

Pinned to the prototype at [`578105e45`](https://github.com/briankane/kubevela/commit/578105e450994717f55682a9b4a767451116b7fe) ([Design 08](08-code-map.md) maps the whole change).

### Components and compositions

| What | Where |
| --- | --- |
| Compositions in the Application controller | [`AppHandler.isComposition`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/controller/core.oam.dev/v1beta1/application/composition.go#L105) in [composition.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/controller/core.oam.dev/v1beta1/application/composition.go) |
| The composition engine | [`Engine.Reconcile`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/composition/engine.go#L332) in [engine.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/composition/engine.go) |
| Plane requirements from the header | [`v2Requirements`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/appfile/plane_needs.go#L56) in [plane_needs.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/appfile/plane_needs.go) |

### Steps and Operations

| What | Where |
| --- | --- |
| A v2 step as a WorkflowStepDefinition | [`V2StepDefinition`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/appfile/template.go#L295) in [template.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/appfile/template.go) |
| Idempotent from the header | [`V2Idempotent`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/appfile/template.go#L287) in [template.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/appfile/template.go) |
| Steps safe to run again | [`Repeatable`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/oam/operation/repeat.go#L41) in [repeat.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/oam/operation/repeat.go) |
| Pinning an Operation's steps | [`PinSteps`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/oam/operation/repeat.go#L171) in [repeat.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/oam/operation/repeat.go) |
| Operation template by Form 3 name | [`FindTemplate`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/oam/operation/target.go#L38) in [target.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/oam/operation/target.go) |
| Workflow step loader | [`WorkflowStepLoader.LoadTemplate`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/workflow/template/load.go#L54) in [load.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/workflow/template/load.go) |

### Policies and sources

| What | Where |
| --- | --- |
| Recorded on the revision | [`recordConverted`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/controller/core.oam.dev/v1beta1/core/revison.go#L305) in [revison.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/controller/core.oam.dev/v1beta1/core/revison.go) |
| Read back as the converted X-Definition | [`getConverted`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/oam/util/helper.go#L307) in [helper.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/oam/util/helper.go) |

### Triggers and actions

| What | Where |
| --- | --- |
| A v2 trigger or action's template | [`v2Template`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/apptrigger/v2_definitions.go#L53) in [v2_definitions.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/apptrigger/v2_definitions.go) |
| Pinned by revision | [`pinnedDefinition`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/apptrigger/v2_definitions.go#L78) in [v2_definitions.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/apptrigger/v2_definitions.go) |
| Loading a trigger | [`LoadTrigger`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/apptrigger/trigger_definition.go#L140) in [trigger_definition.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/apptrigger/trigger_definition.go) |
| Loading an action | [`LoadAction`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/apptrigger/definition_action.go#L116) in [definition_action.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/apptrigger/definition_action.go) |

### Templates as members

| What | Where |
| --- | --- |
| `TemplateDocument` | [`TemplateDocument`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/templates.go#L36) in [templates.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/templates.go) |
| Template member and its references | [`templateMember`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/templates.go#L128) in [templates.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/templates.go) |
| References must name the crate's own | [`checkCrateRefs`](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/templates.go#L162) in [templates.go](https://github.com/briankane/kubevela/blob/578105e450994717f55682a9b4a767451116b7fe/pkg/crate/templates.go) |

<!-- code-links:end -->

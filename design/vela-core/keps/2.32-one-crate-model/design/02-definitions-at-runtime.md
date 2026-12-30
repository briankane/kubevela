# Design 02: Definitions at Runtime

**Companion to:** [KEP-2.32](../README.md)

> **TL;DR**
> - One kind, `definition.oam.dev/v2alpha1` `Definition`, holds a definition of any role as data.
> - It is revisioned with the `DefinitionRevision` KubeVela already has, so `@vN` pins, Operations, ApplicationRevisions and revision cleanup all work as they do for legacy definitions.
> - Everything downstream (rendering, admission, access, confinement, dispatch, the CLI, VelaUX's views) meets a v2 Definition through the same accessors it uses for a legacy one. Where something read a legacy kind directly, the prototype found it and routed it through.

## The object

```yaml
apiVersion: definition.oam.dev/v2alpha1
kind: Definition
metadata:
  name: acme-web-v1-web-service          # Form 3, stored as KEP-2.20 derives it
  namespace: vela-system
  labels:
    definition.oam.dev/crate: acme-web
    definition.oam.dev/crate-api-version: v1
  annotations:
    definition.oam.dev/crate-full-name: acme-web-v1-web-service
    definition.oam.dev/description: Runs a stateless web service   # from the header
spec:
  role: "#Component"
  name: web-service
  crate: acme-web
  apiVersion: v1
  header: {type: component, description: ..., attributes: {workload: {...}}}
  params:                                 # in declared order
    - {name: image, type: string, required: true, description: Image to run}
    - {name: port, type: "int & >=1 & <=65535", default: "8080", ui: ["+ui:advanced"]}
  slots: {output: workload.resource, health: status.healthy, message: status.message}
  imports: ["vela/k8s"]
  helpers: "..."
  body: "..."                              # the definition as written, CUE
status:
  latestRevision: {name: acme-web-v1-web-service-v3, revision: 3, revisionHash: ...}
```

| Field | Holds |
| --- | --- |
| `role` | The schema type: `#Component`, `#Trait`, `#WorkflowStep`, `#Policy`, `#Source`, `#Trigger`, `#TriggerAction` |
| `header` | The header the `+header` markers build, raw JSON, written canonically before hashing |
| `params` / `parameter` | Named parameters in declared order, or one whole type (`labels`, `json-merge-patch`) |
| `slots` | Which body path feeds which runtime slot |
| `imports`, `helpers`, `body`, `run` | The source as written, in pieces, so `Join` puts it back together and `vela def decompile` can print it |

The description and alias are set as annotations from the header, so `vela def list` and VelaUX need no change. Header labels and annotations reach the object's metadata, which carries placement and redispatch marks.

## From document to running program

```mermaid
flowchart TB
    IN[vela def apply · crate member · addon member] --> READ{{Read}}
    READ --> SPEC[Definition spec]
    SPEC --> API[(API server)]
    API --> ADM{{admission:<br/>Join, Read again,<br/>spec must equal its own body}}
    API --> DC[Definition controller]
    DC --> REV[(DefinitionRevision<br/>spec.definition)]

    DC -->|"#Policy / #Source"| LEG["LegacyOf: Join → Convert → FromCUEString<br/>(sources get their cache key)"]
    LEG --> REV

    subgraph Run["at render"]
        direction TB
        SYN["#Component · #Trait · #WorkflowStep<br/>Synthesize → prepared program →<br/>the role's legacy engine"]
        CONV["#Policy · #Source<br/>PolicyDefinition / SourceDefinition<br/>read from the revision"]
        TRG["#Trigger · #TriggerAction<br/>apptrigger compiles the stored program"]
    end
    API --> SYN
    REV --> CONV
    API --> TRG
```

Two ways a role reaches the controller:

| How | Roles | Why |
| --- | --- | --- |
| **Synthesized**: the v2 engine builds a prepared program and hands it to the role's legacy render path | component, trait, workflow step | The render paths take a template; the program is one |
| **Converted**: the revision records the legacy object the Definition converts to, and the runtime reads that | policy, source | The policy and source engines read PolicyDefinition and SourceDefinition whole (cache keys, scopes, schema); converting once leaves both unchanged, and `pkg/appfile` cannot import the converter |

Triggers and actions are stored as Definitions and compiled by apptrigger from the stored program ([Design 03](03-roles.md)).

## Revisions

The Definition controller (`core/definitions/v2definition`) reuses `ReconcileDefinitionRevision` whole: numbering, reuse after delete, cleanup past the revision limit.

```mermaid
stateDiagram-v2
    [*] --> Applied
    Applied --> Hashed: GatherRevisionInfo<br/>(header written canonically)
    Hashed --> SameRevision: hash equals latest
    Hashed --> NewRevision: hash differs
    SameRevision --> Recorded
    NewRevision --> Recorded: DefinitionRevision name-vN<br/>spec.definition = snapshot<br/>+ policyDefinition / sourceDefinition<br/>for converted roles
    Recorded --> Applied: Definition edited
    Recorded --> Cleaned: past the revision limit,<br/>unreferenced
    Cleaned --> [*]
```

| Revision field | Value |
| --- | --- |
| `definitionType` | `Definition` |
| `spec.definition` | The Definition as it was |
| `spec.policyDefinition` / `spec.sourceDefinition` | The converted legacy object, for those roles |
| label `definition.definition.oam.dev/name` | The Definition's name |
| name | `<name>-v<n>` |

The API server re-encodes the raw header with sorted keys, so the controller hashes the header canonically (sorted keys, numbers kept); otherwise an unchanged Definition would make a second revision.

## Resolution and pins

An Application, an Operation or a trigger names a type. The lookup is the legacy one, with the v2 Definition beside it:

```mermaid
flowchart TB
    N["type as written"] --> F3{"Form 3?<br/>crate/vN/name"}
    F3 -->|yes| DN["naming.DefinitionNameOf →<br/>crate-vN-name"]
    F3 -->|no| F1{"bare name of a<br/>crate member?"}
    F1 -->|"in two lines"| AMB[refused: ambiguous, use Form 3]
    F1 -->|no| BARE[name as written]
    DN --> PIN
    BARE --> PIN{"@vN?"}
    PIN -->|yes| RV["DefinitionRevision name-vN"]
    RV --> RK{"holds a legacy kind<br/>or a Definition?"}
    RK -->|legacy| L1[legacy definition from the revision]
    RK -->|Definition of the role| V1[v2 Definition from the revision]
    RK -->|another role| REF[refused]
    PIN -->|no| LG{"legacy kind<br/>by name?"}
    LG -->|found| L2[legacy definition]
    LG -->|"not found, or NoMatch /<br/>NotRegistered"| V2{"Definition of<br/>the role?"}
    V2 -->|found| V3[v2 Definition, live]
    V2 -->|no| NF[not found]
```

| Who | Pins a v2 Definition with | Built |
| --- | --- | --- |
| Application component, trait, step | `name@vN` | Yes (`GetCapabilityDefinition`) |
| Application policy | `name@vN` | Yes, the converted PolicyDefinition from revision N |
| Operation step and source | `name@vN`, as for legacy | Yes (`ResolveWorkflowStepRevision`, `ResolveSourceRevision`) |
| Trigger and action | `name@vN` | Yes; new, legacy TriggerDefinitions have no revisions |
| A crate member | Not by revision: the crate's version is its version | Refused, as 1.12 refuses it (`--allow-crate-revision-pins` aside) |

A cluster or scheme with no Definition kind (no CRD, or a client built without it) counts as "no v2 Definition", so every lookup falls back cleanly. That rule came from a clusterrollout test which found the fallback erroring instead.

## ApplicationRevisions

An ApplicationRevision records every definition a render used, so a later render from the revision works with the definition gone. A v2 component or trait is recorded as the legacy definition it synthesizes to, under the Definition's name, labels and annotations, so the ApplicationRevision CRD does not change.

```mermaid
sequenceDiagram
    participant AC as Application controller
    participant AF as appfile
    participant E as v2 engine
    participant AR as ApplicationRevision

    AC->>AF: parse, type acme-web/v1/web-service
    AF->>AF: Definition (live or @vN)
    AF->>E: Synthesize
    E-->>AF: prepared program, header attributes
    AF->>AC: render workload and traits
    AC->>AR: record the synthesized legacy ComponentDefinition
    Note over AR: a render from the revision needs no Definition
```

The prototype's crate e2e suite found this gap: a crate removed while an Application still pointed at its revision failed to render ("component definition not found in app revision").

## Admission

| Check | v2 |
| --- | --- |
| Definition admission | Rebuilds the source from the spec, reads it, and requires the spec to equal what its own body says; every apply-time check runs |
| Application admission | Reads v2 Definitions as it reads legacy ones; an Application using a v2 Definition is not using a missing one (ratcheting) |
| Name rule | One name per role per namespace |
| Dry run | v2 components, traits and steps render through the same path |

## Access

Under `--access-mode=enforce` (Access Rules, 1.13), a v2 Definition is granted and checked **as the legacy kind its role is**:

| Role | Checked as |
| --- | --- |
| `#Component` | `componentdefinitions` |
| `#Trait` | `traitdefinitions` |
| `#WorkflowStep` | `workflowstepdefinitions` |
| `#Policy` | `policydefinitions` |
| `#Source` | `sourcedefinitions` |
| `#Trigger`, `#TriggerAction` | no access kind: they run as the Application, through apptrigger's own checks |

```mermaid
flowchart LR
    APP[Application uses<br/>acme-web/v1/web-service] --> DH["definitionHome:<br/>legacy kind or v2 Definition"]
    DH --> KIND["roles.KindOfV2Role<br/>#Component → componentdefinitions"]
    KIND --> GRANT{"use granted on<br/>that kind and name?"}
    GRANT -->|yes| OK[admitted]
    GRANT -->|no| NO[refused, vela access why explains]
```

So grants, tenant ceilings, `vela access why` and the generated per-thing roles work unchanged. The prototype found the gap this closes: the check looked only for the legacy kind, found nothing, and let any v2 Definition through. `vela-access` lists and watches v2 Definitions too. A step's "safe to repeat" (`Repeatable`) reads the v2 header's `idempotent`, so a v2 step that says it's safe isn't held for approval.

## Confinement and health

| Concern | v2 |
| --- | --- |
| CueX confinement (1.12) | A v2 component calling `kube.#Get` is refused as a legacy one is, naming the Definition; steps run with their Definition's namespace as home; tenant outputs name the Definition and its namespace |
| kstatus | The v2 engine runs `status.kstatus` first, puts its results in `context.status.kstatus`, and ANDs the verdict into health, as `GetStatus` does |
| A status program that does not compile | An error and unhealthy (it read every slot as missing and called the component healthy before) |
| Component dispatch (1.13) | The dispatched `Component` carries a v2 component's health in the fields a legacy one uses (`healthPolicy`, `customStatus`, `details`), each the prepared program reading its status slot, as a synthesized definition stores them; the Component CRD and vela-agent are unchanged, so a dispatched v2 component reports its real health |

```mermaid
sequenceDiagram
    participant Hub as Component controller (hub)
    participant C as Component CR
    participant Ag as vela-agent (spoke)
    Hub->>C: health subject: healthPolicy, customStatus, details<br/>(for v2, the program reading each slot)
    C->>Ag: dispatched
    Ag->>Ag: evaluate the snippets against the live object
    Ag->>C: status: healthy, message, details
```

## Reads and views

| Reader | v2 |
| --- | --- |
| `vela def get <name>` | The Definition as stored, when no X-Definition has the name |
| `vela def get <name> --revisions` | v2 revisions beside the legacy kinds'; `--type` filters by the role's kind |
| `vela def get <name> --revision N` | The Definition revision N holds |
| `vela def decompile <name>` | A Definition (or legacy object) in the cluster, as code in any SDK |
| `vela/platform` `#Definitions`, `#Definition` | v2 Definitions of the asked role beside the legacy kind; parameters described from the program |
| A project's definitions view | v2 Definitions beside the legacy kind their role is, with the same grants |
| Workload and trait labels, a trait's stage, `podDisruptive`, `workloadRefPath` | Read from the Definition's header |
| `DefinitionExists`, missing-definition checks | See v2 Definitions of every role |

<!-- code-links:begin -->
## Code

Pinned to the prototype at [`9f07bb87b`](https://github.com/briankane/kubevela/commit/9f07bb87b8686375a51a3d599b77296b7137b946) ([Design 08](08-code-map.md) maps the whole change).

### API

| What | Where |
| --- | --- |
| `Definition` | [`Definition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/apis/definition.oam.dev/v2alpha1/definition_types.go#L34) in [definition_types.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/apis/definition.oam.dev/v2alpha1/definition_types.go) |
| `DefinitionSpec` | [`DefinitionSpec`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/apis/definition.oam.dev/v2alpha1/definition_types.go#L70) in [definition_types.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/apis/definition.oam.dev/v2alpha1/definition_types.go) |
| CRD | [`charts/vela-core/crds/definition.oam.dev_definitions.yaml`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/charts/vela-core/crds/definition.oam.dev_definitions.yaml) in [definition.oam.dev_definitions.yaml](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/charts/vela-core/crds/definition.oam.dev_definitions.yaml) |
| `DefinitionRevision.spec.definition` | [`Definition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/apis/core.oam.dev/v1beta1/definitionrevision_types.go#L54) in [definitionrevision_types.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/apis/core.oam.dev/v1beta1/definitionrevision_types.go) |

### Revisions

| What | Where |
| --- | --- |
| The Definition controller | [`Reconcile`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/definitions/v2definition/definition_controller.go#L53) in [definition_controller.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/definitions/v2definition/definition_controller.go) |
| Revision generation, shared with X-Definitions | [`GenerateDefinitionRevision`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/revison.go#L64) in [revison.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/revison.go) |
| Policies and sources recorded as what they run as | [`recordConverted`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/revison.go#L305) in [revison.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/core/revison.go) |

### Resolution and pins

| What | Where |
| --- | --- |
| Type resolution, all forms | [`ResolveType`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/type_resolution.go#L125) in [type_resolution.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/type_resolution.go) |
| Form 3 | [`resolveForm3`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/type_resolution.go#L142) in [type_resolution.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/type_resolution.go) |
| Form 1 | [`resolveForm1`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/type_resolution.go#L221) in [type_resolution.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/type_resolution.go) |
| Loading a v2 Definition as a template | [`loadDefinition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/template.go#L270) in [template.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/appfile/template.go) |
| ApplicationRevision records v2 members | [`recordedDefinition`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/application/revision.go#L881) in [revision.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/application/revision.go) |

### Access, health, reads

| What | Where |
| --- | --- |
| v2 granted and checked as its legacy kind | [`V2Role`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/access/roles/desired.go#L116) in [desired.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/access/roles/desired.go) |
| The role generator | [`Generator.Reconcile`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/access/generator.go#L122) in [generator.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/access/generator.go) |
| Admission access check | [`definitionHome`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/webhook/core.oam.dev/v1beta1/application/validation_access.go#L285) in [validation_access.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/webhook/core.oam.dev/v1beta1/application/validation_access.go) |
| v2 health as the legacy snippets | [`StatusSnippets`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go#L610) in [synth.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/structured/synth.go) |
| Put on the dispatched Component | [`healthSubject`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/application/component_dispatch_handler.go#L300) in [component_dispatch_handler.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/controller/core.oam.dev/v1beta1/application/component_dispatch_handler.go) |
| Health evaluated where it runs | [`Evaluate`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/componenthealth/componenthealth.go#L82) in [componenthealth.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/componenthealth/componenthealth.go) |
| kstatus for v2 | [`JudgeKStatus`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/definition/health/kstatus.go#L118) in [kstatus.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/definition/health/kstatus.go) |
| Project definitions view | [`Views.v2Definitions`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/apiserver/views/views.go#L206) in [views.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/apiserver/views/views.go) |
| `vela/platform` reads | [`Catalogue.v2Definitions`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/cuex/providers/platform/reader/reader.go#L174) in [reader.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/cue/cuex/providers/platform/reader/reader.go) |
| Legacy view of a v2 Definition | [`LegacyOf`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/definition.go#L612) in [definition.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/pkg/definition/definition.go) |
| `vela def get` | [`NewDefinitionGetCommand`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli/def.go#L952) in [def.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli/def.go) |
| `vela def apply` for v2 | [`defApplyV2`](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli/def_v2.go#L72) in [def_v2.go](https://github.com/briankane/kubevela/blob/9f07bb87b8686375a51a3d599b77296b7137b946/references/cli/def_v2.go) |

<!-- code-links:end -->

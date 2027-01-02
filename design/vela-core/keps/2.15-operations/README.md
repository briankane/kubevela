# KEP-2.15: OperationTemplate & Operation

**Status:** Ready for Review
**Parent:** [vNext Roadmap](../README.md)

| To read | Has |
|---|---|
| This page | what it does, why it is this way, and [what is built](#what-is-built) |
| [API reference](api.md) | every field, with its default and its validation |
| [Building it](implementation.md) | how it is put together: files, the order to build them in, flows, the code that matters, and the rules that are easy to get wrong |
| [Inside a run](controller.md) | the controller's hard cases: who each request is made as, what waits for an approval, children, restarts, context |
| [Changes that wait](changes.md) | the hooks in code: how each controller holds a removal, an upgrade or a change of type |
| [VelaUX](velaux.md) | its routes and bodies, and the rules its screens go by |
| [Messages](messages.md) | what a person is told, word for word |
| [Tests](tests.md) and [examples](examples/) | what proves it, and the manifests to run |
| [Design notes](design/) | the Application wrapper, permission scenarios and Cluster scope |

**A `ComponentDefinition` is an act of encapsulation.** Its author takes expertise about a thing: how an S3 bucket should be configured, what a Postgres instance needs, which knobs a Kafka topic exposes, and packages it so that consumers get the benefit without acquiring the expertise. That is the whole point of the abstraction, and it is why the same author also declares `healthPolicy`; judging whether the thing is *working* is expertise too, and it is theirs.

**That authority currently stops at deployment, and the boundary is arbitrary.** The person who knows how a Postgres instance should be configured is the same person who knows how it is backed up, restored, failed over, and how its credentials are rotated. The definition already reaches past deployment to say what healthy means; it simply has no way to say what *operating* means. So the knowledge lands somewhere else: runbooks, Confluence pages, reactive automations, where it is separated from the component it describes, versioned separately if at all, and free to drift.

`OperationTemplate` and `Operation` close that gap. Day 2 procedures are authored by the component author, shipped with the `ComponentDefinition`, versioned with it, and attached to it, so a team consuming the component inherits its operational knowledge the same way they inherit its configuration. KubeVela does not perform the work; it links the operation to its target, resolves that target's OAM context, and delegates execution to `WorkflowStepDefinition` primitives that call out to whatever actually does the job (Argo Workflows, Crossplane claims, cloud APIs).

```mermaid
graph LR
    CA([Component Author]) -->|authors| CD[ComponentDefinition]
    CA -->|authors| OT[OperationTemplate]
    OT -.->|attach| CD

    subgraph App["Application"]
        Comp["Component"]
    end
    Comp -->|invokes template| CD

    App -.->|name, labels, revision| CTX[OAM context]
    Comp -.->|status and outputs| CTX

    OP([Operator]) -->|creates| O[Operation]
    O -->|references| OT
    O -->|targets| Comp
    CTX -.->|uses context| O

    O -->|runs on| W[Workflow Engine]
    W -.->|reports status| O
```

The dotted edge from `OperationTemplate` to `ComponentDefinition` is the attachment, which under Component scope is `attach.allowedComponentTypes`. The definition determines the status shape, the template is written against it, and the two are authored and versioned together.

A template may instead attach to the Application, selected by label, in which case it coordinates rather than does the work: its steps dispatch child operations against the components underneath. The picture above is the component case because that is where the encapsulation argument lives; see [Composition and Fan-out](#composition-and-fan-out) for the other.

The OAM context is not a thing anyone declares. It falls out of the Application and the Component that already exist: the app contributes its name, labels and revision, the component contributes the live status and outputs of whatever it rendered. An `Operation` consumes that rather than being told it, which is why an operator invoking a backup does not have to know a bucket name to run one.

The consequence for consumers is the one that matters. A team adopting a `postgres` component today gets deployment and health assessment from its author, and is left to write their own failover. Under this KEP they get the failover too, and when the component author learns something (a new pause-writes step, a corrected ordering), that improvement reaches every consumer through the same upgrade path as any other change to the definition.

## The Feature at a Glance

```mermaid
flowchart TB
    subgraph START["What starts one"]
        P(["A person<br/>CLI, VelaUX, kubectl"])
        J(["A pipeline<br/>or CronJob"])
        PO(["Another Operation, for<br/>a component under it"])
        H(["KubeVela, for a change<br/>that has a hook"])
    end
    CHK["Admission: who, what and where<br/>are all answered before anything runs"]
    subgraph RUN["The operation-controller, on the hub"]
        SNAP["keeps its own copy of the<br/>template and definitions"] --> LEASE["takes the target's lease"]
        LEASE --> GATE["waits where the template says to:<br/>a delay, a person, an approval"]
        GATE --> W1["workflow for<br/>one cluster"]
        GATE --> W2["workflow for<br/>the next"]
    end
    REC["The record: steps,<br/>attempts, who did what"]
    EFF["The work itself,<br/>which nothing undoes"]
    P --> CHK
    J --> CHK
    PO --> CHK
    H --> CHK
    CHK --> SNAP
    W1 --> REC
    W1 --> EFF
    W2 --> REC
    W2 --> EFF
```

| To find out | Read |
|---|---|
| what an author writes | [OperationTemplate](#operationtemplate), [Where Inputs Come From](#where-inputs-come-from) |
| what an operator does | [CLI](#cli), [Re-execution](#re-execution), [Addendum: The Screens](#addendum-the-screens) |
| what states a run goes through | [The life of an Operation](#the-life-of-an-operation) |
| who may do what | [Permissions](#permissions) |
| what KubeVela runs by itself | [Hooks](#hooks), [Component Migrations](#component-migrations) |
| what is built, and what isn't | [What Is Built](#what-is-built) |

## Who Does What

```mermaid
graph LR
    PE([Platform Engineer]) -->|authors| CD[ComponentDefinition]
    PE -->|authors| OT[OperationTemplate]

    DEV([Developer]) -->|writes| APP[Application]
    APP -->|uses| CD

    OT -.->|"attach, scope: Component"| CD
    OT -.->|"attach, scope: Application"| APP

    SRE([Operator / SRE]) -->|creates| OPN[Operation]
    OPN -->|invokes| OT
    OPN -->|targets| APP
    OPN -->|runs in| VC[VirtualCluster]

    ADM([Platform Administrator]) -.->|grants who may invoke| OT
    ADM -.->|grants who may operate on| APP
    ADM -.->|grants where they may operate| VC
```

One author, two consumers. The platform engineer publishes a component and the operations that go with it; the developer consumes the first, the operator consumes the second, and both paths converge on the same running Application without either consumer reading what the platform engineer wrote.

| Role | Writes | So that |
|---|---|---|
| **Platform engineer** | `ComponentDefinition`, `WorkflowStepDefinition`, and the `OperationTemplate`s that accompany them | a component arrives with both how to deploy it and how to run it |
| **Developer** | `Application`, naming component types | they get a working deployment without acquiring the expertise behind it |
| **Operator / SRE** | `Operation`, against a component or an application | they get the runbook without acquiring that expertise either |
| **Platform administrator** | RBAC grants on templates, targets and clusters | who may run what, and where, is a decision rather than a convention |

The first two rows are the model KubeVela already has, and [KEP-2.9](../2.9-app-templates/README.md) sets out the same split for delivery: platform engineers publish capability, developers consume it.

**The third row is new.** The delivery KEPs stop at the developer, because delivery stops when the thing is running. Operations add a second consumer of the same encapsulation, arriving later and asking a different question. A developer asks *what can I deploy*; an operator asks *what can I do to what is already deployed*. Both are answered by artifacts the platform engineer wrote, and neither has to read them.

The operator is frequently not the developer and frequently not on the same team, which is why [discovery](#what-this-requires) and [permissions](#permissions) carry as much weight in this KEP as the execution model does. An operation nobody can find, or that anyone can run, fails the person in the third row regardless of how well the first two are served.

## What This Requires

Four things. The first three make the encapsulation real; the fourth is what makes it safe to hand to anyone.

**1. Operations must be declarative.** Platforms sprawl. Runbooks and automations get distributed and lost across disparate systems and teams. Declared rather than programmed, an operation lives beside the definition it accompanies, reviewable in a pull request and versioned with the component, so the knowledge travels from the people who build the component to the people who run it.

**2. Operations must be discoverable.** Encapsulation only pays off if the consumer can find what they have been given. Someone holding a component should be able to ask *what can I do to this?* and be told, without reading the definition's source, and without prior knowledge that a failover procedure exists at all. That means operations are queryable against a target and surfaceable as a list of offered actions, not a set of files somebody has to already know about.

Discoverability is also a safety property rather than only a convenience. If the platform knows which operations apply to which components, it can decline the ones that do not, and nobody is offered a failover for something with no replica to promote.

**3. Operations must be context aware and integrated with OAM concepts.** An operation attached to a bucket should know that bucket's name and region without an operator retyping them; a failover should know the instance's replicas. This is what separates an operation from a `WorkflowRun` that happens to be filed nearby: it participates in the OAM model, reading the target's live state through the same context that component rendering and health assessment already use. Without it the component author's expertise cannot actually be encoded, because the procedure would have to ask its user for the very details the abstraction exists to hide.

**4. Operations must be permissioned.** Day 2 procedures are not uniformly safe. Reading a backup manifest and promoting a replica during an incident are different acts, and the platform has to be able to tell one set of people apart from another. Three distinct questions, all of which need answering:

- *May this user act on this target?* An operation changes a running Application, so being allowed to run backups in general says nothing about being allowed to run one against `payments`. The target is checked in its own right.
- *May this user invoke this operation?* The privileged act is not creating an `Operation`, it is utilising a particular `OperationTemplate` within an Operation. Permission therefore belongs on the template, checked against the invoking user at admission, exactly as an `Application` is checked against the X-Definitions it references today.
- *What may the operation do once it runs?* By default, whatever the template was written to do, under an identity the platform provides. Requiring every operation to impersonate its invoker would mean a developer needed direct RBAC over Jobs and Secrets before they could run a backup, which is the low-level access the abstraction exists to remove. So the grant on the template is the decision, and the identity it runs under bounds the damage if that decision was wrong. Templates that warrant a named human behind them can [ask to assume the invoker's identity instead](#choosing-the-identity-per-template), and a cluster can require it of everything.

The first two are independent and both required. Holding a template does not let you point it at somebody else's application, and owning an application does not let you run procedures nobody granted you.

Requirements 1, 2 and 4 are largely settled and are covered in [Attachment](#attachment), [CLI](#cli) and [Permissions](#permissions). Requirement 3 has [three viable answers](#injecting-the-oam-context-three-options), differing in where coupling sits, how much CUE an author has to write, and what they depend on.

## Scope: Orchestration, Not Execution

KubeVela has no opinion on how an operation actually does its work, and should acquire none. It contributes four things: the **attachment** that links a procedure to the component it belongs to, the **OAM context** that tells the procedure what it is operating on, the **workflow engine** that runs the steps, and the **record** of what happened. The work itself is somebody else's.

Whether a backup turns out to be a Kubernetes Job, an Argo Workflow, a Crossplane claim, a call to a vendor API or an HTTP request to an internal CI system or service is entirely the template author's business. `WorkflowStepDefinition` is already an open vocabulary, and this KEP adds no blessed execution substrate, no `backup` primitive, and no notion of what a correct operation looks like.

**The value is derived from context and attachment, not execution.** What is powerful here is the unification of what is deployed with how it is managed: one description, versioned in one place, for the whole life of the thing. That is what reins platform sprawl back into a single declarative system, and no execution engine can supply it, because the knowledge lives in the OAM model rather than in whatever runs the steps.

**Existing investment can be adopted rather than rewritten.** A team whose backups already run as a GitHub Actions workflow does not port that into an `OperationTemplate`. They wrap the dispatch in a step, attach the template to the component, and get discovery, permissioning, context and a record on top of what they already run.

**Correctness of the procedure is not KubeVela's to guarantee.** It orchestrates, records and refuses to run what the target does not match. Whether the backup is actually restorable, or the failover ordering is right, belongs to the author, which is precisely why [requirement 1](#what-this-requires) insists the procedure be readable enough for a team to check it.

## Mental Model

| Layer | Artifact | Author | Responsibility |
|---|---|---|---|
| Template | `OperationTemplate` | Component / platform author | Declares attachment rules, parameter schema, and the workflow to run |
| Invocation | `Operation` | Operator | Names a template and, unless the template is unattached, a target; supplies parameters; records the result |
| Execution | embedded workflow engine | Controller | Builds the target's context (if any) and runs the workflow to completion |

The separation matters: an `OperationTemplate` is a high-trust artifact published alongside a `ComponentDefinition`, carrying arbitrary workflow steps. An `Operation` is low-trust: it names a template and supplies parameters against a validated schema, and cannot alter what the template does.

**"Target" means the Component, Application or cluster an operation was pointed at**, per `attach.scope`, which defaults to `Component`. An Application-scoped operation coordinates; a Component-scoped one does the work; a `None`-scoped one has no target at all and runs its steps directly. See [Composition and Fan-out](#composition-and-fan-out) and [Scope: None](#scope-none-the-unattached-case).

**A target names its parent.** A Component target carries `application`, the Application it belongs to, because a component name is only unique inside its Application: two Applications in one namespace may both have a `db`. An Application target is just `{kind: Application, name}`. `kind` is explicit and admission refuses one that differs from the template's `attach.scope`, a Component without a parent, and a parent field on anything else. The CLI already asks for the same pair, `--app` and `--component`.

A target may also be a cluster, `{kind: Cluster, name: eu-west-1}`, for a template of [Cluster scope](#cluster-scope). It fixes where the Operation runs, so `spec.clusters` is left out, or names that cluster alone.

One further form is reserved for the Cluster KEP, and refused until it lands: a Component whose parent is a cluster, `{kind: Component, cluster: eu-west-1, name: ingress}`. Adding it later widens validation rather than changing a field.

How the objects refer to one another:

```mermaid
classDiagram
    class OperationTemplate {
        attach
        parameters.cue
        sources
        workflow
        runAs
        approval
        onClusterFailure
        concurrency
    }
    class Operation {
        spec.template
        spec.target
        spec.clusters
        spec.parameters
        spec.invoker
        spec.retention
        status.request
    }
    class ClusterWorkflow["status.workflows[]"] {
        cluster
        status
        steps
        sources
        children
    }
    class Child["Operation, a child"] {
        spec.target, a component
    }
    class Lease {
        one per target per cluster
    }
    class Application {
        components
        status.operationStatus
    }
    Operation --> OperationTemplate : names, then keeps a copy
    Operation --> Application : targets, and may write its status
    Operation *-- ClusterWorkflow : one per cluster
    Operation --> Lease : holds until it is over
    ClusterWorkflow *-- Child : dispatches
```

## Injecting the OAM Context: Three Options

All three deliver the same capability and differ in how a workflow step obtains the target's data. Options 1 and 3 are adopted together and Option 2 is dropped ([Open Questions](#open-questions)); all three stay described here because the comparison is the reason for the choice. The first examples use **Option 1** because it requires nothing that does not already exist.

### Option 1: Static template, context read by the step definition

The `OperationTemplate` is static YAML naming steps. Each `WorkflowStepDefinition` reads `context` in its own CUE template, exactly as a `healthPolicy` does.

```yaml
- name: backup
  # a step written specifically for aws-s3-bucket components: the template names
  # it and passes a destination, but the step is what knows that a bucket's name
  # lives at status.atProvider.bucketName on the target
  type: s3-backup-job
  properties:
    destination: acme-archive
```

```cue
// s3-backup-job.cue, ships with the aws-s3-bucket ComponentDefinition
template: {
  parameter: destination: string
  output: {
    apiVersion: "batch/v1", kind: "Job"
    spec: template: spec: containers: [{
      image: "my-org/backup-s3:1.4.0"
      env: [
        {name: "SRC_BUCKET",  value: context.output.status.atProvider.bucketName},
        {name: "DEST_BUCKET", value: parameter.destination},
      ]
    }]
  }
}
```

**Coupling moves into the step definition.** `s3-backup-job` knows where an S3 bucket keeps its name, so it is effectively part of the S3 component's crate ([KEP-2.20](../2.20-module-versioning/README.md)'s module), shipped by the same author, versioned together. That is coherent when the two genuinely belong together.

**The cost is that the step library multiplies with the components.** A step can only read `context` for a shape it was written against, so *every* operation needing target data needs a step written for that component type. A given component might need to offer backup, restore, failover, promote-replica and rotate-credentials, so its crate ships five or more bespoke `WorkflowStepDefinition`s, each a CUE file to write, test, scope-label, version and maintain. The next component along ships its own five, differing only in where a hostname or an identifier happens to live.

Worse, it puts the platform's existing step library largely out of reach. `notification`, `request`, `webhook`, `apply-object` and `read-object` all work fine, until the message needs to contain the bucket name, or the URL needs the instance endpoint. At that point there is no way to pass the value in, so the author writes `s3-notification` and `postgres-request`, and the generic steps get reimplemented once per component type.

The counter-argument is real: a well-factored crate ships a handful of good steps and reuses them across its own operations, and a step that encapsulates "how we back up S3" is genuinely valuable. But the reuse stops at the crate boundary: nothing in `s3-backup-job` is available to any component that is not an S3 bucket, however similar the procedure.

Works today. No dependency on any other KEP. Detailed in [Two ways a step gets its data](#two-ways-a-step-gets-its-data).

### Option 2: CUE template rendered at invocation

The `OperationTemplate` is a CUE template producing a workflow, as [KEP-2.9](../2.9-app-templates/README.md)'s `ApplicationTemplate` produces an Application spec. It is evaluated per `Operation`, with the target's context and the operator's parameters concrete.

```cue
template: {
  parameter: {destination: string, verify: *true | bool}
  output: workflow: steps: [
    {
      name: "backup"
      type: "job"                 // generic step, as in Option 3
      properties: {
        name:  "backup-\(context.operationName)"
        image: "my-org/backup-s3:1.4.0"
        env: {
          SRC_BUCKET:  context.output.status.atProvider.bucketName
          DEST_BUCKET: parameter.destination
        }
      }
    },
    // only this option can decide whether a step exists at all
    if parameter.verify {
      {name: "verify", type: "job", properties: {
        image: "my-org/backup-s3:1.4.0"
        env: {MODE: "verify", DEST_BUCKET: parameter.destination}
      }}
    },
  ]
}
```

**The most powerful, and the most to maintain.** Steps can be generated and conditional: the `if` above, or "one snapshot step per PVC this component happens to have", which no other option could express before the workflow engine gained `forEach`. Note the step itself is the same generic `job` as Option 3 uses; what differs is that the workflow around it is computed. The costs are real: authors write and test non-trivial CUE, errors move from `kubectl apply` to the middle of a running operation, and the stored template is opaque to the API server, so no structural validation and no `kubectl explain`.

It also stops being a new kind of object. In this form the artifact is an X-Definition, and should be named `OperationDefinition`, inheriting `vela def`, `DefinitionRevision`, and distribution through the addon and crate machinery that already ships `ComponentDefinition`s.

**Dropped.** The workflow engine's `forEach` and its `each` root now cover per-item steps: "one snapshot step per PVC" is a `forEach` over an expression, which was the one thing only this option could do. `spec.workflow` stays static, and there is no `OperationDefinition`.

### Option 3: Expressions carry context into generic steps

The `OperationTemplate` stays static YAML, but step properties may contain the [CEL](https://github.com/google/cel-spec) expressions [KEP-2.16](../2.16-source-definition/README.md) introduces, so context and platform data can be passed into steps that know nothing about the component.

```yaml
- name: backup
  type: job                       # generic step; the template supplies the data
  properties:
    name:  'backup-$(context.operationName)'
    image: my-org/backup-s3:1.4.0
    env:
      SRC_BUCKET:  '$(context.output.status.atProvider.bucketName)'
      DEST_BUCKET: acme-archive
```

**Coupling stays visible in the template and is checked at admission.** CEL's checker gives every expression a type without running it, so paths and types are checked before an `Operation` is ever created. An expression gives a value, so it can fill a step and not generate one.

All three examples above run the same container with the same environment. What differs is where the line `SRC_BUCKET = context.output.status.atProvider.bucketName` is written:

| | Where that line lives | Consequence |
|---|---|---|
| 1 | inside `s3-backup-job.cue` | written once, reused by every operation on that component type, invisible to anyone reading the operation |
| 2 | in the template's CUE | visible, and the surrounding workflow can be computed from it |
| 3 | in the template's YAML | visible and admission-checked, but restated by every operation that needs it |

```mermaid
flowchart LR
    B[("The bucket's status")]
    subgraph O1["Option 1"]
        direction LR
        T1["template<br/>names a step"] --> S1["s3-backup-job<br/>reads the name itself"]
    end
    subgraph O2["Option 2"]
        direction LR
        T2["CUE template<br/>reads the name"] --> R2["generated workflow"] --> S2["generic step"]
    end
    subgraph O3["Option 3"]
        direction LR
        T3["YAML template<br/>an expression reads the name"] --> S3["generic step"]
    end
    B --> S1
    B --> T2
    B --> T3
    S1 --> C["the same container,<br/>the same environment"]
    S2 --> C
    S3 --> C
```

It is not three architectures; it is one line of knowledge and three places to keep it.

> **The `job` step is hypothetical.** There is no built-in `job` `WorkflowStepDefinition` today. The examples above use one because a step taking a name, an image and some environment reads clearly and keeps the comparison about where knowledge lives rather than about YAML. In practice the equivalent is `apply-object` carrying a `batch/v1` Job, or a purpose-built step of the kind Option 1 requires anyway. The same applies to `s3-backup-job` and the other named steps throughout this KEP: they are illustrative, not proposed additions to the built-in library.

Detailed in [Option 3 in detail](#option-3-in-detail-expression-based-inputs).

### Comparison

| | 1: Static + step reads context | 2: CUE template | 3: Expressions |
|---|---|---|---|
| Where the component coupling lives | `WorkflowStepDefinition` | the template | the template |
| Visible at the call site | no | yes | yes |
| Checked before running | no | no | yes, at admission |
| Generic steps usable | no | yes | yes |
| Can generate / loop steps | no | **yes** | no |
| Author must write CUE | for each step | for the template | no |
| Existing step library usable with target data | no | yes | yes |
| Steps to write and maintain | one or more **per component type × operation** | none beyond what exists | none beyond what exists |
| Depends on other KEPs | none | none | KEP-2.16 extensions |
| Available today | **yes** | needs a renderer | needs KEP-2.16 |

The step-count row is the one that compounds. Options 2 and 3 let an operation author reach for whatever already exists: the platform's steps, another crate's steps, a step they wrote for something else, and supply the differences declaratively. Option 1 requires that any step touching target data be written for that component type, so the library grows with the product of components and operations rather than staying a shared set. At one component it is invisible; at twenty it is the dominant maintenance cost of the feature.

They are not mutually exclusive. Option 1 and Option 3 compose: a template can pass some values explicitly and let a bespoke step read others, which is a feature when a crate ships its own steps, and a hazard if it becomes the path of least resistance in both directions. Option 2 would have subsumed both and replaced the template format.

### What does not depend on this choice

Most of this KEP. Attachment, the `Operation` CR, execution through the workflow SDK, re-execution, the CLI, status and retention are identical under all three. The decision is scoped to how a step obtains its data, not to three competing designs, and can be revisited without disturbing the rest.

## OperationTemplate

`OperationTemplate` is a namespaced CRD in the `core.oam.dev/v2alpha1` API version. Operations are alpha: the `EnableOperations` feature gate turns them on, `operations.enabled` in the chart, and it is off by default.

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: s3-backup
  namespace: payments-prod
spec:
  # shown by `vela op list` and VelaUX
  description: Back up bucket contents to the archive

  # ── what this operation may attach to ──
  attach:
    scope: Component
    allowedComponentTypes: [aws-s3-bucket]

  # ── operation flags. Anything describing the target is read from the
  #    context by the steps themselves, not asked of the operator. ──
  parameters:
    cue: |
      parameter: {
        // Verify the backup after writing it
        verify: *true | bool
        retentionDays: *30 | int
      }

  # ── what it does ──
  workflow:
    steps:
      - name: backup
        # reads context.output.status.atProvider.* for the bucket and region,
        # and context.operationParams.retentionDays. See the definition below
        type: s3-backup-job
        properties:
          destination: acme-archive

      - name: verify
        if: context.operationParams.verify
        type: s3-verify-backup

      - name: record
        type: write-status
        properties:
          patch:
            lastBackup:
              status: success

      - name: cleanup
        if: always
        type: clean-jobs
        properties:
          labelSelector:
            operation.oam.dev/name: '$(context.operationName)'

  # ── how it runs. Both values are the defaults. ──
  onClusterFailure: continue    # or failFast
  concurrency: Wait             # or Allow
```

The fields beyond `attach`, `parameters`, `sources` and `workflow`:

| Field | Default | Meaning |
|---|---|---|
| `description` | none | What the operation does, for [discovery](#cli). |
| `onClusterFailure` | `continue` | What a failure in one cluster does to the others: `continue` or `failFast`. See [Cluster Targeting](#cluster-targeting). |
| `concurrency` | `Wait` | Whether an `Operation` waits for another on the same target and cluster: `Wait` or `Allow`. See [Concurrency](#concurrency). |
| `approval` | none | `{count, before, expiresAfter, rules}`: how many approvers, the step to hold at, how long to wait, and [where to ask for more](#asking-for-more-where-it-matters). Without it, a run waits for nobody. See [Approval by somebody else](#approval-by-somebody-else). |
| `startSuspended` | `false` | Has a run wait before its first step until somebody resumes it. See [Starting later](#starting-later-suspended-or-after-a-delay). |
| `startDelay` | none | How long a run waits before its first step, such as `30s`, so that one started by mistake can be terminated first. See [Starting later](#starting-later-suspended-or-after-a-delay). |
| `runAs` | the platform's account | The identity the steps run under. See [Choosing the identity](#choosing-the-identity-per-template). |
| `requireDirectGrant` | `false` | Refuses to be dispatched on a parent's grant alone. See [Requiring a direct grant](#requiring-a-direct-grant-instead). |
| `suspendTargetReconciliation` | `false` | Has the Application leave the target as the steps make it until the run is over. See [Drift Correction](#drift-correction-during-an-operation). |

The step definitions read the target Component's live state directly, the same way that component's own `healthPolicy` would. That is not a figure of speech: it is the same context map, built by the same call.

`Component.GetTemplateContext` (`pkg/appfile/appfile.go`) asks the rendering engine for the component's live objects and adds its parameters, and `Component.EvalStatus` evaluates the CUE against the result. The application-controller reaches it through `collectWorkloadHealthStatus` and `collectHealthStatus` (`pkg/controller/core.oam.dev/v1beta1/application/apply.go`), which is what populates `context.output` and `context.outputs` for a `healthPolicy` today. An operation's step templates are handed the same map, so a component author who has written one already knows how to write the other. The full chain is in [Reusing the health-evaluation path](#reusing-the-health-evaluation-path).

```cue
// s3-backup-job.cue
"s3-backup-job": {
  type: "workflow-step"
  labels: "scope.oam.dev/operation": "true"
}
template: {
  // the step's own properties, from the workflow spec
  parameter: destination: string

  output: {
    apiVersion: "batch/v1"
    kind:       "Job"
    metadata: {
      name: "backup-\(context.operationName)"
      labels: "operation.oam.dev/name": context.operationName
    }
    spec: template: spec: {
      restartPolicy: "Never"
      containers: [{
        name:  "backup"
        image: "my-org/backup-s3:1.4.0"
        env: [
          {name: "SRC_BUCKET",     value: context.output.status.atProvider.bucketName},
          {name: "SRC_REGION",     value: context.output.status.atProvider.region},
          {name: "DEST_BUCKET",    value: parameter.destination},
          {name: "DEST_PREFIX",    value: "\(context.appName)/\(context.componentName)"},
          {name: "RETENTION_DAYS", value: "\(context.operationParams.retentionDays)"},
        ]
      }]
    }
  }
}
```

Almost everything here works against the feature set that exists today. The one expression is the `$( )` in the `cleanup` step, which is [Option 3](#option-3-in-detail-expression-based-inputs); every other step property is a literal. `if:` is the engine's own CUE, evaluated at step time with `context` in scope; and step templates read `context` exactly as component and trait templates already do. Apart from that one expression, nothing in this example depends on [KEP-2.16](../2.16-source-definition/README.md) or on any change to it.

> **This example uses [Option 1](#option-1-static-template-context-read-by-the-step-definition).** Under [Option 3](#option-3-in-detail-expression-based-inputs) the `backup` step would name a generic step and receive `SRC_BUCKET` as a property, so there would be no `s3-backup-job.cue` at all. The `attach` and `parameters` blocks, and everything from [`Operation`](#operation) onward, are identical under both.

> **Design exploration (not yet accepted):** [Design 01](./design/01-application-wrapper.md) proposes an alternative execution model in which an `Operation` renders a temporary `Application` and lets the Application controller run the workflow, gaining `components`, `traits`, and policy-driven placement and resource lifecycle. It is a strict superset of the model described here (the `attach`, `parameters` and `sources` blocks are identical), so it remains available as a later increment. This KEP's direct workflow execution remains the baseline.

### Parameters

`spec.parameters` declares what an operator may supply. It is optional, and when present it holds `cue`, a CUE `parameter: {}` block: the same spelling every X-Definition uses, so an author's CUE moves between a `ComponentDefinition` and an `OperationTemplate` unchanged.

```yaml
parameters:
  cue: |
    parameter: {
      destination: string
      verify: *true | bool
    }
```

Admission checks what is supplied, and the controller resolves it when it first looks at the `Operation`. The supplied values are unified with the block, defaults are filled in, and anything that does not fit is refused with CUE's own error text, before the operation runs. A key the block does not declare is refused too, by name, so a typo never passes as a default. The result is written once to `status.resolved.parameters` and never re-read from the spec. Steps read it as `context.operationParams`, and template properties as `$(context.operationParams.x)`, where `x` is a field of the `parameter` block.

**OpenAPI is derived, as it is for every definition.** For a `ComponentDefinition` the controller compiles the CUE `parameter{}` block and writes an OpenAPI v3 schema into a companion ConfigMap. A template has no ConfigMap: the [`operationtemplates` view](#cli) works the schema out as it is asked for, and that is what `vela op list` shows parameters from and VelaUX draws its form from. The derived schema is a lossy view of the CUE, as it already is for every definition: constraints CUE can state and OpenAPI cannot are checked at admission and simply absent from the form.

**A declared `openAPIV3` form is deferred, not rejected.** v1 refuses it at admission. The case for it is real: the template is a YAML manifest, OpenAPI is what a Kubernetes user already reads, and a schema in the object could be validated structurally by the API server, which it cannot do for a CUE string. Against that, no other KubeVela artifact declares its inputs that way, and two declared forms are two paths to keep behaving alike, for a gain the derived schema already delivers to discovery and forms.

`parameters` stays a struct rather than a bare string so that `openAPIV3` can join later without a breaking change, following the shape `Schematic` uses for `cue` and `terraform` (`apis/core.oam.dev/common/types.go`). If it does, exactly one of the two must be set and admission must say so. `Schematic` itself is the precedent not to follow there: it permits both, and `pkg/appfile/template.go` lets Terraform quietly win.

The broader question, whether KubeVela should declare OpenAPI generally rather than deriving it, is wider than one KEP.

### Attachment

`spec.attach` declares what the operation may be run against. It answers *availability*: is this operation offered for this target at all, and nothing more. A template never acts on anything; the `Operation` does, and only against a target the template admits.

**Component and Application scope attach to different kinds of thing, which is worth noticing.** Component scope binds to a component *type*, so a template written against an `aws-s3-bucket` is applicable wherever that definition is used and nowhere else. Application scope has no type to bind to, so it selects Application *instances* by label. `Cluster` attaches to [one cluster](#cluster-scope). `None` attaches to nothing at all; see [below](#scope-none-the-unattached-case).

Three more scopes, `Tenant`, `Project` and `Addon`, are for [hooks](#hooks) only. Nobody can run a template of one of them, so what follows is about the others. A template of scope `Component`, `Application` or `Cluster` can be a hook too, for a [migration](#component-migrations), a removal ([a component's](#removing-a-component), [an Application's](#removing-an-application) or [a cluster's](#removing-a-cluster)) or [a cluster's upgrade](#upgrading-a-cluster), and nobody can run that either.

That asymmetry follows from what exists. A `ComponentDefinition` is the contract a component-scoped template is written against, and reading its status shape is the whole point. There is no equivalent contract for an Application: two Applications carrying the same label may contain entirely different components. So an application-scoped template can assert what must be present (`requiredComponentTypes`) but cannot be written against a declared shape the way a component-scoped one is, and its steps [dispatch to components](#composition-and-fan-out) rather than reading the Application directly.

```mermaid
flowchart TD
    A{"What is the procedure about?"}
    A -->|"one component, whose<br/>status it reads"| C["scope: Component<br/>picked by component type"]
    A -->|"an Application as a whole"| B{"Does it act on the<br/>Application only once?"}
    A -->|"one cluster, whose version,<br/>planes or labels it reads"| CL["scope: Cluster<br/>picked by clusterSelector"]
    A -->|"none of these: a report,<br/>a bare workflow"| N["scope: None<br/>no target"]
    A -->|"a change KubeVela<br/>is about to make"| H["a hook<br/>nobody can run it"]
    B -->|no| AP["scope: Application<br/>picked by labels, usually<br/>dispatches to components"]
    B -->|"yes, its workflow<br/>for instance"| RO["scope: Application<br/>runOnce: true"]
```

**Component scope** restricts by component type:

```yaml
attach:
  scope: Component
  allowedComponentTypes: [aws-s3-bucket]   # empty means unrestricted
```

**Application scope** restricts by label, annotation and the presence of component types:

```yaml
attach:
  scope: Application
  selector:
    matchLabels:
      dr.oam.dev/enabled: "true"
    matchExpressions:
      - {key: env, operator: In, values: [prod, staging]}
  annotations:
    dr.oam.dev/runbook: "reviewed"         # exact key and value
  requiredComponentTypes: [postgres]       # all listed types must be present
```

`selector` is a standard `metav1.LabelSelector` and holds nothing else. `annotations` and `requiredComponentTypes` sit beside it, and an Application must satisfy all three.

**Either scope may also constrain clusters.** `allowedComponentTypes` and `selector` say what the template understands on the target axis; `clusterSelector` says the same on the cluster axis, and it is optional in both scopes:

```yaml
attach:
  scope: Component
  allowedComponentTypes: [aws-ebs-volume]
  clusterSelector:
    matchLabels:
      provider: aws                        # this snapshot procedure is not portable
```

It is evaluated by listing clusters and matching their labels, which works today: a `VirtualCluster` carries `Labels`, and `FindVirtualClustersByLabels` (`pkg/multicluster/virtual_cluster.go`) is the existing lookup. Nothing about it requires cluster metadata in the CUE context, which is a separate question owned by [KEP-2.20 Design 04](../2.20-module-versioning/design/04-cluster-context.md) and still open. `clusterSelector` is meaningful under `None` too, in the narrower sense of restricting which clusters the operator may pass in `spec.clusters`; see [below](#scope-none-the-unattached-case).

**A cluster excluded by `clusterSelector` is refused, not skipped.** That is a deliberate difference from the [operator's own selector](#running-across-clusters), where a cluster matching `--clusters region=eu` but not running the component is skipped and reported. The operator's net was wide and being in an EU cluster without the component is not an error. `clusterSelector` is the author saying the procedure does not work there, so naming such a cluster explicitly fails at admission rather than quietly dropping it. Skip when the operator's net was wide; fail when the author's constraint was crossed. Leaving `spec.clusters` out asserts nothing about any one cluster, so there the run takes the clusters the selector allows and the reply carries a warning naming the ones it left out. A `clusterSelector` that excludes every cluster the target is on is refused, naming the selector, since there would be nothing to run.

```mermaid
flowchart TD
    S["The clusters the target is in"] --> Q{"How were clusters asked for?"}
    Q -->|"left out"| L["take those clusterSelector allows,<br/>warn about the rest"]
    Q -->|"by label, --clusters region=eu"| M["take the matches it runs in,<br/>report the rest as skipped"]
    Q -->|"by name"| N{"Is the target there, and does<br/>clusterSelector allow it?"}
    N -->|no| R["refused"]
    N -->|yes| K["take it"]
    L --> E{"any left?"}
    M --> E
    E -->|no| R
    E -->|yes| W["written into spec.clusters"]
    K --> W
```

**The hub has no labels to match.** `local` isn't a joined cluster, so a selector asking for a label never picks it, and one that only rules labels out (`region!=eu`) does.

#### Cluster scope

Some procedures are about a cluster: rotate its certificates, check it before a change, take an audit log off it. The target is one `SpokeCluster`, the Cluster KEP's object for a cluster KubeVela looks after:

```yaml
kind: OperationTemplate
metadata: {name: rotate-certificates, namespace: vela-system}
spec:
  attach:
    scope: Cluster
    clusterSelector: {matchLabels: {platform: k3s}}      # which clusters, as anywhere else
  workflow:
    steps:
      - name: rotate
        type: rotate-certs
        properties: {version: "$(context.spokeCluster.kubernetesVersion)"}
---
kind: Operation
metadata: {name: rotate-eu-west, namespace: vela-system}    # the SpokeCluster's own namespace
spec:
  template: rotate-certificates
  target: {kind: Cluster, name: eu-west}
```

It runs in that cluster, one Operation at a time, and its steps read [`context.spokeCluster`](#context-surfaces). Whoever runs it needs `invoke` on the template and `operate` on the cluster. A step can't dispatch, since a cluster has no components of its own. To run one procedure on several clusters at once, use [`None`](#scope-none-the-unattached-case) and name them in `spec.clusters`. [Design 04](./design/04-cluster-scope.md) has the reasoning.

#### Choosing a scope

`scope` defaults to `Component`. An Application-scoped operation exists to coordinate: its workflow dispatches [child operations](#composition-and-fan-out) against the components underneath, and it is the level at which "fail this application over" is a single reviewable thing rather than a script.

**Every workflow runs on the hub, whatever its scope.** An Application-scoped operation [fans out to a workflow per cluster](#cluster-targeting) like any other, and each of those workflows acts on its cluster through cluster-gateway. The [failover example](#worked-example-dr-failover-with-a-human-gate) names only the surviving region in `spec.clusters`, so there is one workflow, for that region, and its steps reach the other region by naming it. Scope decides what a workflow does once it is running, dispatch children or act directly; it does not decide where it runs. Running workflows on the spoke is a non-goal of this KEP, so an operation needs the hub to be up: a platform that expects to lose its hub with a region needs its hub somewhere else.

**One kind with a scope field, not a kind for each.** They all share parameters, workflow, sources, permissions, `runAs`, retention and status; what differs is `attach`, part of the context, and which steps make sense. That is a mode rather than a different artifact, so splitting them would duplicate a schema to express one field. It also keeps RBAC, discovery and the webhook path singular, and makes another scope a value rather than another CRD, as `Cluster` was. `None` in particular earns its keep only because it is a value here rather than a second controller with its own schema, RBAC and CLI verb; see [Execution Model](#execution-model) for what that convergence is worth.

**One kind does make discovery harder**: `spec.attach.scope` is a spec field, and the API server cannot select on it, so finding the templates for an Application would mean fetching every template and reading its spec. `OperationTemplate` avoids that by **mirroring `scope` into a label**, `operation.oam.dev/scope`, for the same reason [step scope](#workflowstepdefinition-scope) belongs in labels: they are server-side selectable. Discovery then filters with a selector rather than fetching and inspecting, and nobody has to build an index to answer "which of these apply to an Application" (or, for `None`, "which of these need no target at all"). The mutating webhook sets the label from `attach.scope` and refuses a change to it, so discovery can trust it. Authors never write it.

Fields that are only meaningful in one scope, `selector`, `annotations` and `requiredComponentTypes` under Application and `allowedComponentTypes` under Component, are rejected in the wrong one at admission; under `None` all of them are rejected. `clusterSelector` is the exception, being meaningful in every scope, `None` included. That is the same validation obligation as the [parameters union](#parameters), and the same two ways of discharging it.

Two enforcement points, serving the two requirements attachment exists for:

- **Discovery**, `vela operation list --app <name>` and VelaUX offer only the templates whose selector matches, so a consumer can ask what can be done to a component and be told. This is requirement 2, and it is the primary purpose of the selector rather than a by-product of it.
- **Admission** rejects an `Operation` whose target does not match. An operator is never offered a failover for something with no replica to promote, and cannot construct one by hand either.

Attachment is therefore doing two jobs that look similar and are not: describing what an operation *understands* (which component types expose the status shape it reads), and controlling what it is *offered for*. Both are expressed here because they coincide in the common case, but a template that understands a type it should not be routinely offered on, a destructive repair procedure, say, is a real case, and one the selector should be able to express without widening what admission permits.

### Running once for the whole Application

An Application-scoped operation gets [a workflow per cluster](#cluster-targeting), which is wrong for something the Application has only one of. Its own workflow is the case in point: restarting it from two clusters restarts it twice.

```yaml
attach:
  scope: Application
  runOnce: true
```

`runOnce` gives the operation one workflow, on the hub, whichever clusters the Application is in, and before it is in any. It is refused outside Application scope and alongside `clusterSelector`, and an `Operation` from such a template that names clusters is refused as well.

**The invoker still needs `operate` on every cluster the Application is in.** One workflow says how the work is done, not how far it reaches: rolling an Application back changes it everywhere.

Under `concurrency: Wait`, a run-once operation waits for other operations on the hub only.

### The workflow controls

`vela workflow suspend`, `resume`, `restart`, `terminate` and `rollback` are the first Day 2 operations KubeVela had, and with Operations on the chart installs each as a template in `vela-system`: `workflow-suspend` and `workflow-resume` (the whole workflow, or the `step` it is given), `workflow-restart` (from the start, or from the `step` it is given), `workflow-terminate` and `workflow-rollback` (to the last revision that succeeded, or to the `revision` it is given). So who may roll `payments` back is a [grant on a template](#may-the-invoker-use-the-template), and who did is on record.

Each has one step, `application-workflow`, which takes an `action`, the `step` to suspend, resume or restart from, and the `revision` to roll back to. Suspending or resuming one step leaves the Application's rollouts as they are. They are run-once, `concurrency: Allow` so that a stuck failover cannot hold up a suspend, and safe to run again. `workflow-suspend` is `Safe` and the others are `Disruptive`, `resume` included, since it may carry an Application past a manual gate.

**A rollback goes to the last revision that succeeded, or to one somebody names**, as `shop-v3`, `v3` or `3`. Going to a named one deletes no revisions, and an Application with a publish version gets a new one, `rollback-<revision>-<start of the Operation's UID>`, so the same Operation run again rolls back once. An Application managed in VelaUX is refused a named revision, with its page there in the message, since VelaUX would undo the rollback on its next deploy.

**They run as `vela-workflow-controls`, which may read Applications and write their status, and nothing else.** That is enough to suspend, resume, restart or terminate a workflow. A rollback, a restart from one step and pausing the rollouts take more: revisions, trackers, the workflow's context. KubeVela does those itself, with its own access, but only for a template in `vela-system`. In any other template the same step can do what its [`runAs`](#choosing-the-identity-per-template) account can, since otherwise whoever may write a template would have KubeVela's access through it.

Whoever may use `workflow-rollback` on an Application may take it to any revision it still has, not only the last good one. There is no separate grant for choosing.

**A person who may not write an Application's status uses these without having to know it.** `vela workflow` and VelaUX make the change as the person where they may, and start the matching Operation as them where they may not, so no project role writes an Application's status to pass a manual approval. VelaUX's webhook triggers do the same as themselves, in their Application's project. An approval made this way is on record as an Operation, with who made it. Rollback in VelaUX is not one of these: VelaUX deploys the earlier revision again.

```mermaid
sequenceDiagram
    participant P as A developer
    participant V as vela CLI or VelaUX
    participant K as API server
    participant O as Operation (workflow-resume)
    participant A as Application shop
    P->>V: resume shop's workflow
    V->>K: may they write shop's status?
    alt they may
        V->>A: resume it, as them
    else they may not
        V->>O: start workflow-resume, as them
        O->>O: may they use the template on shop?
        O->>A: resume it, as vela-workflow-controls
        O-->>V: Succeeded, with who asked on record
    end
    V-->>P: resumed
```

With Tenants on (KEP-2.36 and KEP-2.37), the account is bound in each project and nowhere else. Without them it is bound across the hub.

### Scope: None, the unattached case

`scope: None` is what makes `Operation` capable of everything `WorkflowRun` does today, inside the same primitive rather than a neighboring one:

```yaml
attach:
  scope: None   # no target, no context, no placement resolution
```

**`spec.target` is optional, and only under this scope.** Every other scope requires it; `None` is the one case where an `Operation` may be created without one. When it is absent, the controller skips both steps that a target would otherwise drive: it does not build a CUE context from a target's live status (there is no target to read), and it does not resolve placement from a topology policy (there is nothing to place). The workflow's steps run directly, against whatever they name themselves, exactly as a `WorkflowRun`'s steps do today.

**Its namespace is its own in every cluster it runs in.** A definition may only read in the namespaces that are the Operation's, and with no topology to say which those are on a joined cluster, `spec.clusters` says it: an unattached operation in `payments`, run in `eu-west`, reads in `payments` there and nowhere else.

**This is parity, not a reduced mode.** Permissions, discovery, retention, `runAs`, and the CLI are unchanged: an unattached operation is checked against the invoker exactly as an attached one is, [`clusterSelector`](#attachment) still restricts which clusters an operator may name in `spec.clusters` (there is no target to fan out over, but nothing stops an operator asking for a step to run in more than one), and it shows up in `vela operation list` and `status` like any other. What it does not get, because there is nothing for it to get, is a populated `context.output`/`context.outputs` and automatic multi-cluster placement; a step wanting either has to be pointed at a target instead, which is what the other two scopes are for.

**Why this, and not a fourth CRD or an upstream change to `WorkflowRun`.** `WorkflowRun` is delivered as an optional addon precisely so an install can omit it (KEP-2.7); extending its type would either force every install to carry the controller or leave `Operation` unable to rely on it being present, and the type itself lives in a separately-released module (`github.com/kubevela/workflow`), so the change would need upstream coordination before it reached here at all. `scope: None` needs none of that: it is a value on a type this KEP already introduces, checked by the webhook this KEP already specifies, so the cost of the unattached case is the cost of making `None` a first-class value rather than a fourth CRD, a second controller, or a second release train.

## Operation

`Operation` is a namespaced, run-to-completion CR. Each represents a single execution. Recurring operations are achieved by creating new `Operation` CRs (via CronJob, automation, or `vela operation run`).

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: Operation
metadata:
  name: backup-payments-db-20260804
  namespace: payments-prod
spec:
  template: s3-backup

  # target names the Component or Application this operation attaches to.
  # kind must match the template's attach.scope. A Component also names its
  # parent, since a component name is only unique inside its Application.
  # Required for every scope except None, where it is omitted entirely:
  # see [Scope: None](#scope-none-the-unattached-case).
  target:
    kind: Component
    application: payments
    name: payments-db

  # clusters restricts which of the target's clusters are operated on.
  # Omitted means every cluster the target is dispatched to. Under scope
  # None there is no target to dispatch from, so clusters names them directly.
  clusters: [eu-west-1, eu-central-1]

  # Who asked. Stamped by the webhook from the request; a value set by the
  # client is refused. A child copies its parent's.
  invoker:
    user: aoife@acme.example
    groups: [payments-sre]
    # person and credential too, where they asked from a role: who is behind it,
    # and the session they used

  # Flags only. Nothing here describes the bucket: the steps read that from
  # the target's own context. Values are literals, never expressions.
  parameters:
    retentionDays: 90
    verify: true

  # retention governs the Operation record itself, not the resources it creates.
  retention:
    ttlSecondsAfterFinished: 3600
    onFailure: Retain     # the default; or Delete
```

**The spec is immutable once created.** An `Operation` is a record, so changing its parameters or target after admission would make the record describe something that never ran. A CEL rule on the CRD (`self == oldSelf`) enforces it with no webhook involved. To run something different, create another `Operation`.

**`spec.invoker` says who asked, and nothing else.** The identity the steps run under is [`runAs`](#choosing-the-identity-per-template)'s business and is recorded separately, so the two are never confused.

## Execution Model

The operation-controller executes the workflow using the **embedded workflow engine**, the Go library described in [KEP-2.7](../2.7-workflowrun/README.md), which vela-core has already for Applications. The workflows run on the hub, in the operation-controller, and reach member clusters through cluster-gateway. No other cluster needs a workflow engine: one that components are dispatched to ([KEP-2.2](../2.2-spoke-controller/README.md)) runs `vela-agent`, which has none.

It deliberately does **not** create a `WorkflowRun`. KEP-2.7 makes the standalone WorkflowRun controller *optional* (bundled by default, disableable). An `Operation` that depended on it would silently fail to run wherever it had been switched off. The embedded engine has no such failure mode, and the Application controller already embeds it for an Application's workflow, so this follows an established pattern rather than introducing one.

**`Operation` and `WorkflowRun` converge rather than staying permanently separate features.** An early draft of this KEP drew a hard boundary ("an `Operation` is hub-orchestrated and cluster-aware; a `WorkflowRun` is spoke-local and single-cluster") and treated the two as different kinds of thing for different jobs. That is the wrong place to draw it. `WorkflowRun`'s own KEP describes it as "an independent controller for running arbitrary workflows outside Component/Application scope" (KEP-2.7), which is exactly [`scope: None`](#scope-none-the-unattached-case): no target, no context, no placement resolution, steps that run as they are written. An `Operation` under that scope *is* what a `WorkflowRun` is today, inside the primitive this KEP already specifies, with the same permissions, discovery, retention and CLI every other scope gets for free.

Three implementation paths were weighed for closing this gap:

- **Extend `WorkflowRun` itself** to be target- and cluster-aware. Rejected: the type lives in `github.com/kubevela/workflow`, a separately-released module, so this is a coordinated upstream change rather than a local one; it also reverses KEP-2.7's own rationale for keeping the controller optional, since an `Operation` depending on it would fail silently wherever it was disabled; and once extended this way it is `Operation` under a different name, which is the "two ways to do one thing" drift this KEP rejects everywhere else, one level up.
- **Let `Operation` support the unattached case**, via `scope: None`. Adopted. One controller, one CLI, one permissions model, whether or not a given operation has a target. The cost is low because the machinery is being built either way; what changes is treating `None` as a first-class value rather than a validation-skipping afterthought.
- **Client-side execution**, where the CLI itself fetches a template and runs its steps against the invoker's own kubeconfig rather than an on-cluster controller. Considered and deferred: it trades away exactly the property this KEP exists to provide, a durable, resumable, auditable record of what ran, for simpler RBAC. Out of scope for this KEP.

**Migration is incremental, not a flag day.** The `WorkflowRun` addon stays available and unchanged while `scope: None` operations are proven out; it is deprecated only once parity is confirmed, at which point a cluster can retire the addon without losing anything a bare workflow could do. Nothing here requires migrating existing `WorkflowRun`s on any particular timeline.

So attachment is something an `Operation` usually has rather than what defines it, and there is a real class of work with an OAM target of neither kind: fleet-wide reads, cluster bootstrap checks, anything whose subject is the cluster. That is distinct from the unattached case above, since the cluster *is* a target, just not a Component or Application one. That is [`scope: Cluster`](#cluster-scope), which [Design 04](./design/04-cluster-scope.md) works through. It is secondary to the thesis of this KEP, and shares its machinery rather than extending its argument.

### The shape of a reconcile

Admission is covered by the two decision trees under [Permissions](#permissions) and is not repeated here. This is what the controller does each time it looks at an `Operation` that was admitted. It looks when a request is made of it or a child of it changes, every 5 seconds while the run is `Pending` or going, and every 30 while it is suspended. A run stopped half way through an unsafe step isn't looked at on a timer: it waits, and so does its approval's expiry, until somebody asks something of it:

```mermaid
flowchart TB
    START(["Look at the Operation"]) --> DEL{"being deleted?"}
    DEL -->|yes| TEAR["end it, its children, its lease;<br/>let the record go"]
    DEL -->|no| REQ["answer status.request, if there is one"]
    REQ --> HT{"hook's timeout passed?"}
    HT -->|yes| CAN["Cancelled"]
    HT -->|no| CUT{"stopped half way through<br/>an unsafe step?"}
    CUT -->|yes| HOLD["Suspended, naming the step"]
    CUT -->|no| END{"approval lapsed, or<br/>starter's session over?"}
    END -->|yes| CAN
    END -->|no| SNAP["the first time only: copy the template,<br/>its children and their definitions;<br/>fix parameters and identity"]
    SNAP --> TGT{"is the target there?"}
    TGT -->|no| FAIL["Failed: TargetDeleted"]
    TGT -->|yes| LEASE{"lease on it<br/>in every cluster?"}
    LEASE -->|no| PEND["Pending, naming the holder"]
    LEASE -->|yes| ID["work out the identity again,<br/>and which approval rules apply"]
    ID --> WAIT{"startDelay or<br/>startSuspended?"}
    WAIT -->|"still waiting"| SUSP["Suspended"]
    WAIT -->|no| PER

    subgraph PER["For each cluster's workflow, isolated from the others"]
        direction TB
        CTX["build context from the target"] --> RUN["run the steps that are due"]
        RUN --> STEP{"what is the step?"}
        STEP -->|"one to be approved"| GATE["hold"]
        STEP -->|suspend| GATE
        STEP -->|dispatch-operations| KIDS["create children, wait for them"]
        STEP -->|"any other"| DO["read its sources, run it"]
    end

    PER --> REC["record this cluster"]
    REC --> PH["work out the phase"]
    PH -->|"not over"| AGAIN(["look again later,<br/>from the top"])
    PH -->|over| FIN["release the lease,<br/>keep the record for its TTL"]
```

**A run is never restarted by itself.** What is over stays over until somebody asks.

Three things in that flow are the ones worth arguing with, and each is stated elsewhere in this KEP rather than only in the picture.

**Parameters and the template are fixed at creation; nothing else is.** `spec.parameters` evaluate once and are recorded, and the template is snapshotted along with every template it can dispatch, so a `restart` runs the same procedure with the same arguments. `context` and sources deliberately are *not* fixed: both resolve when a step executes, so a re-run observes the world as it is now. See [Stability across steps](#resolution-timing-by-root), where freezing sources was considered and rejected.

**Clusters fan out, children do not.** One `Operation` becomes N workflows because it is one procedure applied in several places. Dispatched children are separate `Operation` objects because they are *different* procedures against different targets. Those two multiplicities are easy to conflate and behave differently under failure.

**A child is an ordinary `Operation`.** It is created by the controller, admitted like any other, and finalized like any other, which is why the parent cannot go until its children have. What child admission does *not* do is re-litigate the invoker's grants: those were settled when the parent was applied, [`requireDirectGrant`](#requiring-a-direct-grant-instead) included, so a permission refusal does not surface mid-run. The clusters its steps name are asked about then too, `operate` on each. What can still fail at dispatch is anything that depends on the state at that moment, a target that no longer matches `attach`. A [lease](#concurrency) held by someone else is not a failure: the child waits, `Pending`, up to the dispatch step's `timeout`.

### The life of an Operation

```mermaid
stateDiagram-v2
    state "Not over" as Going {
        state "Pending" as P
        state "Running" as R
        state "Suspended" as S
        [*] --> P: lease held by another
        [*] --> R: lease taken
        P --> R: its turn comes
        R --> S: has to wait
        S --> R: goes on
    }
    state "Over" as Over {
        state "Succeeded" as OK
        state "Failed" as F
        state "Cancelled" as C
    }
    R --> OK: every cluster succeeded
    R --> F: over, not all succeeded
    S --> F: the target has gone
    Going --> C: ended by a person or by KubeVela
    Over --> R: restart
```

`Succeeded`, `Failed` and `Cancelled` are where a run is over. A restart is the only way back from any of them (with force, from `Succeeded`), a suspended run can be restarted too, and [somebody always asks for it](#re-execution).

What puts a run in each:

| Phase | Because |
|---|---|
| `Pending` | another Operation holds its [lease](#concurrency), named in `waitsFor` |
| `Running` | at least one cluster has work under way |
| `Suspended` | its [`startDelay` or `startSuspended`](#starting-later-suspended-or-after-a-delay); an [approval](#approval-by-somebody-else); a `suspend` step; somebody suspended it; or KubeVela [stopped half way through an unsafe step](#executing-the-workflow) |
| `Succeeded` | every cluster succeeded |
| `Failed` | a cluster failed; the target has gone; its template, parameters or identity couldn't be settled at the start; or [who it runs as](#choosing-the-identity-per-template) would have changed half way |
| `Cancelled` | somebody terminated or [skipped](#a-hook-that-doesnt-succeed) it; its approval lapsed; its hook's `timeout` passed; the [role session](#permissions) it started from ended before its first step; the change it was for was taken back; or it was deleted |

**An error that may pass changes nothing.** A network failure, a timeout, throttling or a 5xx is tried again, less and less often, for as long as it takes. A step's own error is shown on the step meanwhile. One from what the controller itself reads is in KubeVela's log only, and the status stays as it was. Any other ends that cluster's workflow, or the whole run if it hasn't started.

#### From the clusters to the phase

Each cluster's workflow has a status of its own, in the engine's words. The Operation's phase is worked out from them, first match first:

```mermaid
flowchart TD
    A{"every cluster<br/>succeeded?"} -->|yes| OK["Succeeded"]
    A -->|no| B{"every cluster over:<br/>succeeded, failed<br/>or terminated?"}
    B -->|yes| F["Failed<br/>failed in eu-west; succeeded in us-east"]
    B -->|no| C{"any of the rest<br/>at work?"}
    C -->|yes| R["Running"]
    C -->|"no, all of them wait"| S["Suspended"]
```

So a run with one cluster waiting for a person and another still working is `Running`, and can be resumed all the same. Under `failFast`, the clusters that never started end `terminated`, saying which one failed.

### Type reuse

Neither CRD introduces a type that already exists. The novel surface is small and deliberately so:

| Field | Type | Source |
|---|---|---|
| `spec.workflow` | `WorkflowSpec` | `github.com/kubevela/pkg`, `apis/oam/v1alpha1/workflow_types.go` |
| `spec.workflow.steps[]` | `WorkflowStep` | same |
| `spec.sources[]` | source binding | `name`, `type` and `properties`, as in [KEP-2.16](../2.16-source-definition/README.md)'s `Application.spec.sources[]` |
| `spec.parameters.cue` | CUE `parameter: {}` block | the block every X-Definition declares; its OpenAPI is derived when it is [asked for](#cli) |
| `status.workflows[].` (status, steps, contextBackend) | `WorkflowRunStatus` | `github.com/kubevela/workflow`, the same status an Application stores, with its own spellings: the phase is under `status`, and step phases are lowercase |
| **`spec.attach`** | new | the only genuinely new concept |
| **`spec.onClusterFailure`, `spec.concurrency`, `spec.approval`, `spec.startSuspended`, `spec.startDelay`** | new | how a run behaves across clusters and beside others, who else must agree, and when it starts |
| **`spec.runAs`, `spec.requireDirectGrant`** | new | who the steps act as, and whether a parent's grant is enough |
| **`spec.invoker`** | new | who asked, stamped by the webhook |
| **`spec.migration`, `spec.removal`, `spec.upgrade`** | new | what change a [hook](#hooks) is for. Only KubeVela writes them |
| **`spec.retention`, `attempts[]`, `children[]`** | new | run-to-completion lifecycle and composition |

An `Operation` is close to *`Application` minus `components`, `policies` and `traits`, plus `attach`*. Where the two overlap they are the same types, so a change to `WorkflowStep` reaches both without a porting step.

**The subtraction is where this most likely goes next.** An `Operation` is an Application with a short lifecycle, and the fields it currently lacks are exactly the ones that would let a template reach for the platform's definition library instead of hand-written step YAML: `components` for the work itself, `traits` for what surrounds it. That would close the [step-count problem](#comparison) at its root rather than working around it, since a `task` component brings a parameter schema, a health policy and a status reader that somebody already maintains.

[Design 01](./design/01-application-wrapper.md) sets out what that buys and the one thing that makes it hard: owning resources means collecting them, and an operation whose purpose is to leave something behind must not silently revert on success. That is a solvable problem rather than a reason to rule it out, and it is why this KEP treats the omission as a starting point rather than a boundary.

`policies` is the exception and should stay subtracted. It is [a compilation target, not an authoring surface](./design/01-application-wrapper.md#policies-are-compiled-never-exposed): the moment a template can write raw policies, an `Operation` becomes an Application with extra steps and the abstraction stops earning anything.

### Workflow reuse

An `Operation`'s workflow is not an Application's workflow, but it is not a lookalike either. `OperationTemplate.spec.workflow` is `WorkflowSpec` from `github.com/kubevela/pkg` (`apis/oam/v1alpha1/workflow_types.go`), the same Go type an `Application` and a `WorkflowRun` use, so there is no translation layer between the template and the engine and nothing to drift.

Everything a step can do in an Application workflow it can do here:

| Field | Notes for Operations |
|---|---|
| `name`, `type`, `properties` | as in an Application |
| `if` | including `always`, which supplies cleanup and compensation. It is [checked when the template is applied](#a-steps-if-is-checked-too) |
| `timeout` | per-step bound, including on a `dispatch-operations` step waiting on children, so nothing waits forever unless it was told to |
| `dependsOn` | explicit ordering independent of list order |
| `inputs` / `outputs` | step-to-step data passing, a snapshot step emits an identifier the restore step consumes |
| `subSteps` + `mode` | `DAG` or `StepByStep`, so a fan-out group runs in parallel while the operation as a whole stays ordered |
| `meta.alias` | human-facing label |

`inputs`/`outputs` matter more here than they might appear. An operation is often a chain where each step's result is the next step's argument: a snapshot ID, a lease token, a promoted endpoint, and that already works without a bespoke mechanism.

Consistency is the default, and deviating from it is what needs justifying: a step author writing for both surfaces should not have to learn two shapes, and the engine should not need an adapter that can drift.

### Executing the workflow

The operation-controller follows the same sequence the application-controller uses (`pkg/controller/core.oam.dev/v1beta1/application/generator.go` and `application_controller.go`). The differences are in what is supplied, not in how it is driven.

```go
// 1. Build the CUE process context. This is what steps see as `context`.
//    The Application builds it from the app; the Operation builds it from the
//    target, plus the parameters fixed on the CR.
pCtx := velaprocess.NewContext(generateContextDataFromOperation(ctx, op, target))

// 1a. Say who the steps are. It is put on the context, and only the client that
//     the providers are given looks at it: the engine keeps its own records as
//     KubeVela. In a joined cluster the same client asks again, by the path.
ctx = auth.WithHubStepUser(ctx, account, away)
ctx = auth.WithClusterCheck(ctx, mayReach)

// 2. Inject runtime capabilities. An Operation needs a strict subset of the
//    Application's: it renders no components, so ComponentApply and
//    ComponentRender are omitted. WorkloadRender and ComponentHealthCheck are
//    retained: they are how context.output and .outputs are populated,
//    the same routine that serves healthPolicy.
ctx.SetContext(oamprovidertypes.WithRuntimeParams(ctx.GetContext(), oamprovidertypes.RuntimeParams{
    WorkloadRender:       ...,   // renders the target component
    ComponentHealthCheck: ...,   // reads its live objects
    KubeHandlers:         &providertypes.KubeHandlers{Apply: h.Apply, Delete: h.Delete},
    ConfigFactory:        ...,
    KubeClient:           h.Client,
    // ComponentApply / ComponentRender / Appfile / App: not supplied
}))

// 3. Build the WorkflowInstance. ChildOwnerReferences point at the Operation,
//    so the engine's context backend is collected with the Operation record.
instance := &wfTypes.WorkflowInstance{
    WorkflowMeta: wfTypes.WorkflowMeta{
        Name: instanceName(op, cluster),   // one for each cluster: <operation>-<hash>
        Namespace: op.Namespace, UID: op.UID,
        Labels: op.Labels, Annotations: op.Annotations,
        ChildOwnerReferences: []metav1.OwnerReference{ /* → Operation */ },
    },
    Steps: template.Workflow.Steps,
    Mode:  template.Workflow.Mode,
}
instance.Status = copyWorkflowStatusToInstance(op)   // resume across reconciles
executor.InitializeWorkflowInstance(instance)

// 4. Generate runners and execute.
runners, err := generator.GenerateRunners(ctx, instance, wfTypes.StepGeneratorOptions{
    Compiler:       providers.DefaultCompiler.Get(),
    ProcessCtx:     pCtx,
    TemplateLoader: template.NewWorkflowStepTemplateRevisionLoader(...),
})
state, err := executor.New(instance).ExecuteRunners(authCtx, runners)
```

Five points where an Operation differs:

**The process context is built from the target, not the app.** `generateContextDataFromOperation` is the analogue of `generateContextDataFromApp`, and it is the single place the OAM context the KEP is built on gets assembled: target output and outputs from the health-assessment routine, the operation's parameters, cluster metadata. Sources are not in it. They only exist at all under [Option 3](#option-3-in-detail-expression-based-inputs), and there they resolve per step as their expressions are evaluated rather than being assembled into the context up front.

**Status round-trips through `WorkflowRunStatus`.** `copyWorkflowStatusToInstance` restores phase, suspend state, step statuses, and the context backend reference across reconciles, exactly as the Application does, which is what makes suspend/resume and re-execution work without bespoke state. Each entry in `Operation.status.workflows[]` holds the same fields, with the cluster, children and sources beside them, and each step's earlier attempts on the step.

**The execution identity is explicit.** The application-controller takes the identity it applies with from annotations on the Application. An Operation's comes from [`runAs`](#choosing-the-identity-per-template) on the template: a named service account, the invoker, the project, or the hub's default. It goes only on the requests that steps make. [Who a request is made as](controller.md#who-a-request-is-made-as) has the code.

**An unsafe step never runs twice unasked.** A step whose definition doesn't say [`idempotent: true`](#idempotency-is-not-assumed) is written to `status.starting` before each time it is evaluated, and cleared in the same write that records what it did. A controller that finds a step there on starting up can't tell whether the replica was promoted, so the `Operation` goes `Suspended` with a message naming the step. A person looks, then `vela op resume` runs it again, or `vela op terminate` ends it there. If the start can't be written, the step doesn't run. A step that is only waiting, on a Job say, was recorded when it last looked, so a restart in between costs nothing.

**The engine's own retries are for safe steps only.** It tries a step that errors up to ten times by default, and a request that timed out may well have been acted on. So an unsafe step fails at its first error and the run ends `Failed`, for a person to restart with `--force`. That includes errors where nothing was done, a refused connection for one, because the engine can't tell those apart.

**Terminal handling differs.** The Application maps `WorkflowStateSucceeded` back to `ApplicationRunning` and keeps reconciling. The Operation maps it to `Succeeded`, records `completionTime`, stops, and lets `spec.retention` govern the record. This and the restart rule above are the behavioural differences between the two controllers.

### Observability additions go in `meta`

Where Operations do need more than an Application, the extension point is `WorkflowStepMeta`, which already exists for `alias` and is the designated home for human-facing metadata. Adding optional fields there keeps `WorkflowStep` itself identical for the engine, which ignores `meta` entirely, while the CLI and UI render it.

```yaml
- name: promote-replica
  type: promote-replica-job
  meta:
    alias: Promote replica
    description: >
      Promotes the read replica to primary. Writes are unavailable
      until this completes, and it cannot be undone by re-running.
    impact: Irreversible
```

| Field | Purpose |
|---|---|
| `alias` | existing, short label |
| `description` | what the step does and why, rendered by `vela operation status`. A runbook read during an incident is read by someone who did not write it. |
| `impact` | `Safe` / `Disruptive` / `Irreversible`. Renders in `status`. `Irreversible` asks the invoker for [`operate-irreversible`](#may-the-invoker-act-on-the-target). It holds nothing by itself: a template that wants somebody else's word first says so in [`approval`](#approval-by-somebody-else). |

`impact` is the one with teeth. `vela operation status` showing which steps have already had irreversible effects is the difference between an operator who can reason about a half-failed failover and one who is guessing. It is deliberately author-declared rather than inferred, the engine cannot know, and a wrong inference here is worse than none.

These are additive optional fields on a shared type, so an `Application` gains them too and simply does not render them. That is preferable to forking `WorkflowStep` for Operations, which would put the two surfaces on a path to drifting.

### Fields worth adding to `StepStatus`

`StepStatus` (`github.com/kubevela/workflow`, `api/v1alpha1/types.go`) is `{ID, Name, Type, Phase, Message, Reason, FirstExecuteTime, LastExecuteTime}`. Everything a step wants to say beyond phase has to go through free-text `Message`, which callers then parse. Three additions would serve Applications and `WorkflowRun` as much as Operations, and each has precedent in `ApplicationComponentStatus` or an existing engine behaviour that is computed but discarded.

| Field | Why | Precedent |
|---|---|---|
| `Details map[string]string` | Structured progress without string-parsing a message, e.g. `deploy` with `parallelism` reporting per-batch counts. **Two-part change:** the field on `StepStatus`, plus a writer on the `Action` interface, which today exposes only string-valued methods. | `ApplicationComponentStatus.Details` |
| `Retries int` | The engine already computes retry state (`failedAfterRetries`, `checkFailedAfterRetries` in `pkg/executor/workflow.go`) but persists only a message constant. How many times a step retried before succeeding is currently unknowable from status. | behaviour exists; only the count is missing |
| `Cluster string` | Which cluster the step executed against. Absent today, and needed the moment a workflow targets more than one, true for multi-cluster Applications as much as for Operations. | `ApplicationComponentStatus.Cluster` |

`Retries` is the strongest of the three: the information already exists inside the executor and is discarded at the status boundary, which is a pure loss and the first question anyone asks about a step that eventually went green.

`Details` is explicitly **not** required by this KEP. [Child status](#child-status-and-lifecycle) is aggregated by the controller from objects it owns rather than reported by the step, which is the more durable path anyway. `Details` is worth having for steps with nothing to aggregate from, batch and parallel ones especially, but nothing here is blocked on it, and it is the largest of the three changes.

**`Retries` and `attempts[]` are different things** and should not be conflated. `Retries` counts the engine's own retries *within a single execution*; `attempts[]` records operator-triggered re-runs *across executions*, each with its own trigger and timestamps. A step can legitimately show two attempts where the second itself has `retries: 3`.

These are types in `github.com/kubevela/workflow`, a separate repository on its own release cycle, and consumed here through a pinned version rather than a local replace, so the change lands upstream first and arrives later. And status fields are API surface: additive and optional is cheap, removal is not. That argues for taking the three with clear precedent and leaving speculative ones (execution attribution, structured outputs) until something concrete needs them.

### Resource ownership and cleanup

Resources created by workflow steps are **not tracked**. There is no ResourceTracker, no owning Application, and no garbage collection. The consequences are deliberate:

- Anything a step applies **persists until something removes it**. An operation whose purpose is to leave something behind, a restored PVC, a rotated Secret, a promoted replica, does so by default, with no policy required.
- Cleanup of transient resources is the template author's responsibility, expressed as a step. The workflow engine supports `if: always` (`pkg/executor/workflow.go`), which gives ordinary finally semantics:

```yaml
- name: cleanup
  if: always
  type: clean-jobs
  properties:
    labelSelector:
      operation.oam.dev/name: '$(context.operationName)'
```

The failure polarity of this choice is the reason for it. If an author forgets to think about lifecycle, the failure is a leaked Job, visible in `kubectl get jobs` and cleanable. The alternative model, in which the operation owns its resources and collects them on completion, fails the other way: a forgotten retention marker means a successful restore silently reverts itself. See [Design 01](./design/01-application-wrapper.md) for how that model addresses it and what it costs.

## Option 3 in Detail: Expression-Based Inputs

Adopting [Option 3](#option-3-expressions-carry-context-into-generic-steps) means step properties may carry KEP-2.16's expressions, and the `OperationTemplate` gains `spec.sources[]` bindings. It is adopted alongside Option 1. Expressions use the grammar and context registry KEP-2.16 shipped (`pkg/definition/propexpr`).

**What it solves.** Under Option 1 alone, a step needing target or platform data must read it itself, which means a purpose-built `WorkflowStepDefinition` per data shape. That is right when the step ships alongside the component it understands, and wrong when the step is generic. There is no way to hand `apply-object` a bucket name without writing an `s3-apply-object`.

**What it adds.** Expressions in step properties, plus declarative source bindings:

```yaml
spec:
  sources:
    - name: backupArchive
      type: backup-archive-reader
      properties: {scope: platform}

  workflow:
    steps:
      - name: notify-start
        type: notification              # generic step, no bespoke definition
        properties:
          slack:
            url: '$(source.backupArchive.slackWebhook)'
            message:
              text: 'Backing up $(context.componentName)'
```

The gain is that data flow becomes visible at the call site and checkable at admission, and generic steps become usable where a bespoke one would otherwise be required.

**What it costs.** One dependency Option 1 does not carry: the operation surfaces in KEP-2.16's context registry, `context.operationParams` among them. And, alongside Option 1, a second way to do one job, which is the drift KEP-2.16 itself warns about; the [rule for choosing](#open-questions) answers it.

**It is on wherever Operations are.** An Application needs the `EnableCelExpressions` gate and the `app.oam.dev/cel-expressions` annotation, because Applications already existed with `$(VAR)` in them for Kubernetes to expand. No `OperationTemplate` predates expressions, and the whole feature is alpha, so there is nothing to protect and neither is asked for.

The remainder of this section specifies its behaviour.

### Source resolution

Sources behave as [KEP-2.16](../2.16-source-definition/README.md) specifies. A step of an Operation is a workflow step, so `consumableFrom: [workflowstep]` on a `SourceDefinition` covers it. Resolution is **lazy and just-in-time**: a source is processed when a surface referencing it is rendered, here, when a workflow step that carries the expression executes, checking the cache first and executing the `SourceDefinition`'s `template:` only on a miss or expiry.

Laziness is not incidental and should not be optimised away. A step guarded by `if: false` never renders, so its sources are never resolved and their `template:` blocks, which perform real I/O, never run. An operation-controller that eagerly resolved every declared binding at creation would execute network calls for sources no executed step ever reads, and could fail an operation on a source irrelevant to the path it actually took.

**Once read, a source stays as it was read for the rest of the run**, in that cluster. Two steps of one failover must not be given two answers, and an Application's workflow already works this way. What KEP-2.16 pins until the Application's next revision, an Operation pins until it is over: its target may well be updated half way through, and that must not change what the run sees. Restarting the whole workflow reads its sources anew; restarting from one step keeps what was read, unless it is asked to [refresh them](#parameters-are-reused-not-re-resolved).

**KubeVela reads a source with its own access, confined to the Operation's namespace**, as it does for an Application, and never as the account the steps run as. What a source reads goes to a cache that every Application shares, so a read made with a privileged account would leak through it. The template's author must be allowed to use each `SourceDefinition` it names. With the access model on, a definition calls packages with the grants of the namespace it is installed in, not those of the project the Operation runs in (KEP-2.37), so a source from `vela-system` works in every project that may use it.

```mermaid
sequenceDiagram
    participant S1 as Step 1
    participant R as The run, in one cluster
    participant C as Shared cache
    participant D as SourceDefinition
    participant S2 as Step 4
    S1->>R: $(source.archive.bucket)
    R->>C: a value still in date?
    alt there is
        C-->>R: value
    else there isn't
        C->>D: run it, as KubeVela, in the Operation's namespace
        D-->>C: value
        C-->>R: value
    end
    R->>R: keep it for the rest of the run
    R-->>S1: value
    S2->>R: $(source.archive.bucket)
    R-->>S2: the same value, whatever the cache holds by now
```

What was read is recorded per cluster in `status.workflows[].sources[]`: whether it resolved, when, and which steps read it. It never holds a value. Fields a `SourceDefinition` marks as sensitive are kept for the run in a `Secret` the Operation owns.

### The template is snapshotted, not referenced

`Operation.spec.template` names a template; it does not mean the controller re-reads it. At creation, the operation-controller copies the template into `status.template` **with its expressions intact, unresolved**. Every subsequent reconcile executes from that snapshot. What gets resolved when is [a separate question](#resolution-timing-by-root), and keeping the snapshot unresolved is what makes both answers available.

Snapshotting the source text rather than a render also keeps the record legible: `status.template` diffs directly against the `OperationTemplate` it came from, so "did this run use the version I think it did" is answerable by eye, not by reconstructing a render.

Referencing live would be wrong in three separate ways:

| | Failure if the template is read live |
|---|---|
| Mid-run edit | Steps 1 to 4 came from one template, step 5 from another. The run is incoherent and nothing records that it happened. |
| Re-execution | `restart --step` an hour later replays against whatever the template says *now*, so the attempt history describes runs that never occurred. |
| Audit | "What ran?" has no answer once the template has moved on, the worst case being the failed operation you retained precisely in order to investigate. |

This follows the established rule rather than inventing one: KEP-2.9 specifies that re-renders and rollbacks "always use the snapshotted Definition versions, not whatever is currently installed in the cluster", and `DefinitionRevision` exists for the same reason.

**Inline the render rather than pinning a revision.** Both would be correct; inlining suits this object better. An `Operation` is short-lived with a TTL, so the storage cost is bounded and temporary, and inlining makes the record self-contained, readable without chasing a revision that may itself have been garbage-collected, which KEP-2.9 notes is an active concern for template revisions. It also avoids making `OperationTemplate` grow its own revision and GC machinery before anything needs it.

The template's `name`, `namespace` and `generation` are recorded alongside its spec. The namespace says which tier it [resolved from](#templates-resolve-two-tier-identity-does-not), and the generation says which version of it ran.

**The snapshot covers what the template can dispatch.** Every child template the workflow can name is checked at admission, and copied with it when the controller first looks at the `Operation`, a moment later. A child runs from the copy its parent hands it. Without that, the coordinating template would be frozen while the `promote-replica` underneath it moved. Step definitions are pinned by revision at the same moment, and so are the `SourceDefinition`s the template names.

#### The definitions are kept too

A pin on its own isn't enough. Uninstalling a crate or an addon takes its `DefinitionRevision`s with it, and an Operation that was waiting for approval would then fail for want of a step it had already been promised. So the Operation keeps **a copy of every step and source definition it pinned**, its own and those of the templates it can dispatch, in `status.definitions`, and it runs from those.

- **They are compressed**, as nobody reads them there: `status.template.stepDefinitions` has the names and revisions in the clear, and whether each step is safe to run again. The ones tried so far came to 1.5 to 3 KB.
- **They are in the status** because the webhook already keeps everybody but KubeVela from writing it, and they go when the `Operation` goes. A separate object would need both of those again.
- **They are written once**, when the Operation starts. A child gets the ones it needs from its parent's copy, not from the cluster.
- **What a definition calls isn't copied.** An external CueX `Package` or a controller it relies on is used as it is when the step runs.

**Editing a template does not affect operations already running, by design.** To run a changed template, create a new `Operation`, `restart` replays what this run was, which is the only thing that makes its attempt history meaningful.

### Resolution timing by root

**Every expression in a workflow resolves at the same moment: when the step carrying it executes.** (The conditions of [approval rules](#asking-for-more-where-it-matters) belong to no step, and are worked out once, when the run starts.) There is no substitution pass at creation and the snapshot in `status.template` is never rewritten. Whether a root's value came from the CR, a cache, or a live read is invisible to the expression, all operands are concrete by the time it is evaluated.

| Root | Where the value comes from at step time |
|---|---|
| `context.operationParams.*` | the `Operation` CR (`status.resolved.parameters`), fixed for the life of the object |
| `source.*` | the first step to read it: KEP-2.16 resolution, a cache hit within `storageTTL` or the `SourceDefinition` executing. Every later step: [what that one read](#source-resolution) |
| other `context.*` | a live read of the target |

```mermaid
sequenceDiagram
    participant W as Webhook
    participant C as Controller
    participant S as Steps
    participant T as The target
    W->>W: check every expression's path and type
    Note over W: a mistake is refused here
    C->>C: fix parameters, copy the template and definitions
    Note over C: fixed for the life of the Operation
    S->>T: step 1 reads context
    T-->>S: as it is now
    S->>T: step 3 promotes a replica
    S->>T: step 5 reads context
    T-->>S: the new primary
    Note over S,T: context is read afresh for every step
```

So an expression mixing roots poses no question at all:

```yaml
target: '$(source.backupArchive.bucket + "/" + context.componentName)'
```

One evaluation, when the step runs. This is the main reason not to resolve roots at different times: a two-pass scheme would make this expression ill-defined *and* would mean rewriting the template snapshot mid-run, destroying the property that makes it worth keeping.

**A source is steady for the run and the target is not.** The two are different things: a source is what the platform told this run, and the target is what the run is changing.

The case that forces live `context` is concrete: a failover promotes a replica at step 3, then at step 5 wants the new primary's endpoint. Determined at start, `context.output` describes the world as it was *before the operation ran*, and step 5 silently uses a pre-promotion endpoint. Reading it at each step is the correct behaviour, not a convenience, and it costs nothing structurally, since each step's CUE template is already evaluated at execution time by the engine.

The early-failure property this KEP cares about is preserved by admission, not by resolution timing. Every expression's path, type and surface are checked at `kubectl apply` (KEP-2.16's admission rules, unchanged), so configuration errors are rejected before an `Operation` is ever created: an undeclared binding, a mistyped parameter, a path not in a source's schema. What remains at run time is failure of the *external system*: a source that cannot be reached, or a path absent because the world is not yet in the expected shape. Neither is knowable in advance under any resolution scheme.

**Suspend is the sharp edge.** An operation held overnight for approval and resumed at 09:00 reads its target again, against a world that has moved on, which is usually right since the approver is approving what happens *now*. A source it had already read stays as it was the evening before; one it had not is read at 09:00. A template that needs what the *target* was when the run started must have captured it in a step output before suspending. This is worth calling out in author-facing documentation, because "it was fine in testing, where the whole thing took ninety seconds" is exactly how this class of bug reaches production.

`read-object` remains available and is still the right tool for reading something that is *not* the target, a related resource, a lease, another component's state. `context` covers the target; steps cover everything else.

### Sources belong to the template

`spec.sources[]` is on the `OperationTemplate` only, published and reviewed with it, and each binding has a `name`, a `type` and `properties`. KEP-2.16's ordering rules apply unchanged: declaration order, forward references only. An Application's `autoUpdate` and `statusPolicy` are absent, since a run reads once and its status never holds a value.

An `Operation` has neither sources nor expressions. Whoever runs one writes the values, and nothing yet needs a parameter worked out from somewhere else. Adding them later would not change what a template means.

As in KEP-2.16, an expression naming a binding that is not declared is rejected at admission. A template that consumes `$(source.platformEndpoints.slackWebhook)` must declare `platformEndpoints` in its own `spec.sources[]`. A binding's name has to be a CEL identifier, so it can't have a hyphen: `source.platform-endpoints` would read as a subtraction.

### Expressions

Consumption uses KEP-2.16's `$( )` expressions, unchanged in grammar and type-checking. They are read in a step's `properties`, its `if` and its `forEach.items`.

**Parameters are a context surface, not a new root.** Template expressions read the operation's parameters as `$(context.operationParams.x)`, the same name a step definition reads. The operation surfaces in KEP-2.16's context registry carry `operationParams`, typed per template from its own parameter schema: sentinels are materialised from the schema and the result kind is compared against the consuming step parameter exactly as it is for source fields today. No `parameter` root is added; a general one, and the KEP-2.9 `fromParameter` / KEP-2.16 disagreement behind it, stays with those KEPs.

It buys admission-time detection of the errors that would otherwise surface mid-operation:

| Written | Rejected at admission with |
|---|---|
| `days: '$(context.operationParams.retentionDayz)'` | *not declared in the template's parameter schema* |
| `replicas: '$(context.operationParams.secondaryRegion)'` | *is string but step "scale" parameter expects int* |
| `region: '$(context.operationParams.optionalRegion)'` | *may be absent and feeds required … guard it with `has(…) ? … : <fallback>`* |

**A dispatch step's `cluster` is worked out at admission** when it reads nothing but `context.operationParams`, as the [failover's](#worked-example-dr-failover-with-a-human-gate) does. The invoker is asked for `operate` on that cluster before anything runs, rather than being refused half way. One that reads anything else is checked when the child is created.

#### A step's if is checked too

An `if` can be an expression or, as in an Application, plain CUE. The engine skips a step whose CUE it can't read, so a mistake in one would show only when the step was needed: a clean-up that never runs, or a rollback that is quietly passed over. The webhook compiles each `if` as the engine does and refuses the template where one can't be read:

| Written | Refused at admission because |
|---|---|
| `status.promot.failed` | there is no step `promot` |
| `status.promote.fialed` | a step's status has no `fialed` |
| `context.operationParams.regoin == "eu"` | the template has no parameter `regoin` |
| `inputs.snapshot == "done"`, in a step with no such input | the step has no input from `snapshot` |
| `failure()` | nothing of that name exists |
| `status.promote.message` | it is a string, and has to be true or false |

The passes of a `forEach` are only known once it runs, so any name that starts with the loop's own is let through. An `if` that reads a step which has yet to run when its turn comes is let through as well, and its step is skipped, even where it says `!status.later.failed`. In a `DAG`, `dependsOn` puts the step it reads first.

**What expressions cannot do.** An expression may compare, choose and call CEL's functions, and its type is still known at admission. What it gives is always a value: it can fill a step, and it cannot add one, or emit one step per item in a list. Whether a step runs is its `if`.

Generating steps from a list, which was [Option 2](#option-2-cue-template-rendered-at-invocation)'s unique case, is the workflow engine's `forEach` with the `each` root: the expression names the list and the engine runs the step once per item.

## Where Inputs Come From

This is the centre of the feature, and the easiest thing to get wrong when authoring a template. Inputs have distinct origins, and confusing them produces runbooks that ask an operator to retype what the platform already knows.

| Origin | Answers | Example |
|---|---|---|
| **Target context** | *What is this thing?* | the bucket's name, its region, the database's endpoint, the current replica count |
| **Parameters** | *What should this run do?* | verify or not, retention days, dry-run, which region to fail over to |
| **Sources** *(optional layer)* | *What does the platform provide?* | the backup archive, the Slack webhook, the PagerDuty URL |

Under [Option 1](#option-1-static-template-context-read-by-the-step-definition), target context and parameters both reach a step through `context`, read by the step's own template, and platform data has no dedicated mechanism, a step needing it reads it as any controller would, with a `read-object` or `read-config` step. [Option 3](#option-3-in-detail-expression-based-inputs) makes both declarative, at the call site. The distinction between the three origins holds under both.

**If an operator could not answer a question without looking it up in the cluster, it is not a parameter.** A backup that asks for `--bucket` when it is attached to a bucket component has pushed the platform's own knowledge onto the person least placed to supply it, and re-introduces exactly the manual data-passing this KEP exists to remove.

Parameters remain the right home for operation-specific flags and for genuine decisions, a failover's target region is a choice, not a lookup.

### The target's context is built the same way health assessment builds it

The operation-controller does not define a context shape of its own. It fills the existing one with the target's values, using the same status-collection call that serves `healthPolicy` and `customStatus`, so `context.output` and `context.outputs.<name>` mean in a step template exactly what they mean in `task.cue` or `expose.cue`. See [CUE Context](#cue-context) for the field list, including the one field whose meaning is operation-specific, and [Reusing the health-evaluation path](#reusing-the-health-evaluation-path) for the call chain.

The trade is that an `OperationTemplate` reads the component's raw status shape, so it is coupled to the component type, which is what `attach.allowedComponentTypes` is really guarding. A declared contract would decouple them; [KEP-2.17](../2.17-component-exports/README.md)'s `exports` is the obvious candidate if and when it lands, and would let an operation attach to any component type satisfying a shape rather than to a named list.

### Two ways a step gets its data

A `WorkflowStepDefinition`'s CUE template has `context` in scope, so there are two ways for target data to reach a step.

**Implicit, the step reads `context` itself. This is the baseline.** The template names only the step; the step definition knows the shape. It requires nothing that does not already exist.

```yaml
- name: backup
  type: s3-backup-job          # reads context.output.status.atProvider.* internally
```

```cue
// s3-backup-job.cue
template: {
  output: {
    apiVersion: "batch/v1"
    kind:       "Job"
    spec: template: spec: containers: [{
      env: [{name: "SRC_BUCKET", value: context.output.status.atProvider.bucketName}]
    }]
  }
}
```

| | Explicit | Implicit |
|---|---|---|
| What the template shows | the data the step consumes | the step's name |
| Coupling to the component's status shape | in the `OperationTemplate`, per use | in the `WorkflowStepDefinition`, once |
| Admission checking | expression path and type validated against the step's `parameter` schema | none. There is no expression to check |
| Reuse | generic step, many component types | one step per shape it understands |
| Verbosity | high | minimal |

**The coupling exists either way. The question is where it is declared, and whether it is visible.** Explicit puts it in the template, where a reviewer reading the runbook can see what it touches and admission can check it. Implicit moves it into the step definition, where it is checked by nothing and invisible to anyone reading the operation.

Implicit is nonetheless the right choice in one clear case: a step shipped *alongside* the `ComponentDefinition` whose status it reads, by the same author, as part of the same crate. There the coupling is internal rather than across a boundary, and forcing the shape out into every template that uses the step would spread a private detail across artifacts that should not know it. A `postgres` crate shipping `postgres-promote` is the shape to expect.

The KEP already uses both, and the split is a reasonable model to follow: [`write-status`](#status-writeback) reads its target implicitly: it always writes to the operation's target, which is not a parameter, while taking its `patch` explicitly, because that is the caller's decision rather than the platform's.

**Implicit steps make `scope` load-bearing.** A step presuming an Operation's context will misbehave in an Application workflow, where `context.output` is the rendered component being applied rather than an operation's target, and it will do so silently, since there is no expression whose path could fail. Any step reading `context` directly should declare `scope.oam.dev/operation` and rely on [enforcement in the template loader](#workflowstepdefinition-scope). This is the strongest argument in the KEP for promoting scope from advisory metadata to something the generator refuses.

This is the same trade-off as a workflow reference that can be handed additional context: convenient, and it works, but what the callee actually reads stops being visible at the call site. Neither form is wrong; the cost is paid in different places, and it should be a deliberate choice rather than whichever the author reached for first.

Resolution timing is identical either way: a step's CUE template is evaluated when the step executes, which is exactly when its expressions would have been. Choosing implicit changes what is visible, not what is fresh.

### `$( )` collides with Kubernetes env expansion

Operations apply Pod specs far more often than Applications do, so a collision that is theoretical elsewhere is routine here: **Kubernetes expands `$(VAR)` in container `args` and `env` itself**, using the same delimiter as KEP-2.16 expressions and the same `$$(` escape.

An unescaped `$(SRC_BUCKET)` in a container's args is read as an expression, fails to name a declared root, and is rejected at admission with "write `$$(SRC_BUCKET)`", which is the good case. The rule is:

| Written | Resolved by |
|---|---|
| `$(context.componentName)` | the operation-controller, before the workflow runs |
| `$$(SRC_BUCKET)` | Kubernetes, when the container starts |

Shell command substitution in a `command:` array has the same problem and the same fix. This should be prominent in author-facing documentation rather than discovered.

## CUE Context

**The context is the existing one, populated for the target.** No `context.target` namespace, no parallel vocabulary. `velaprocess.ContextData` (`pkg/cue/process/handle.go`) already carries `AppName`, `CompName`, `AppLabels`, `AppAnnotations`, `Cluster` and `Output`, and `process.NewContext` maps `CompName` to `context.componentName`. An Operation fills the same struct with its target's values.

The payoff is that a `ComponentDefinition` author who has written a `healthPolicy` against `context.output.status` already knows how to write an operation. The spelling is identical, and snippets move between the two unchanged.

Where each part comes from:

```mermaid
graph LR
    OP["Operation"] -->|names| C["Component<br/>in one cluster"]
    C --> R["render it and read<br/>its live objects"]
    R -->|output, outputs| CTX(["context"])

    OP -.->|"parameters, operationName, startTime"| CTX
    APP["owning Application"] -.->|"appName, labels, annotations"| CTX
    CL["target cluster"] -.->|"cluster name"| CTX

    CTX --> S["workflow steps"]
```

The solid path is the only part that does any work: the target is rendered and its live objects read, which is where `context.output` and `context.outputs` come from. Everything else is copied in from what the `Operation` already knows.

| Field | Populated with | Scope | Existing? |
|---|---|---|---|
| `context.name` | the `Operation`'s name, the thing this execution is about | every one | existing (`CompName`) |
| `context.operationName` | `Operation` CR name | every one | **new** |
| `context.operationParams` | the `Operation`'s resolved parameters, validated against the template's schema | every one | **new** |
| `context.operationScope` | the template's `attach.scope`: `Component`, `Application`, `Cluster` or `None`, and `Tenant`, `Project` or `Addon` in a [hook](#hooks) | every one | **new** |
| `context.startTime` | when the run was first taken up (`status.startTime`), as ISO8601. A delay or an approval is waited for after it, and a restart leaves it as it is | every one | **new** |
| `context.stepName` | the name of the step currently executing | every one | existing |
| `context.appName` | owning Application name | Component, Application | existing |
| `context.namespace` | the target's namespace in this cluster, which a placement can make other than its Application's; the `Operation`'s own where the target has none | every one | existing |
| `context.appNamespace` | the `Operation`'s own namespace, which is its Application's. Secrets that an HTTP request sends, and what the shipped steps read or write on the hub, are there | every one | existing |
| `context.appLabels` / `context.appAnnotations` | owning Application labels / annotations | Component, Application | existing |
| `context.appRevision` / `context.appRevisionNum` | the Application revision the target was rendered from | Component, Application | existing |
| `context.components` | the Application's components. A step definition can read it, and an expression can't | Component, Application | existing |
| `context.cluster` | the name of the cluster this execution is targeting, as a string | every one | existing |
| `context.clusterVersion` | the target cluster's Kubernetes version | every one | existing |
| `context.spokeCluster` | the target cluster: its version, blueprint, planes and Applications. See [below](#context-surfaces) | Cluster | **new** |
| `context.componentName` | the target Component's name | Component | KEP-2.16 (`#ComponentIdentity`) |
| `context.componentType` | the target's component type; `allowedComponentTypes` matches the one in the Application's spec, whatever an override makes it in a cluster | Component | existing |
| `context.componentParams` | the target component's own `properties`, as its `healthPolicy` sees them | Component | existing (`comp.Params`) |
| `context.revision` | the target's component revision | Component | existing |
| `context.replicaKey` | the replica key, where the target is replicated | Component | existing |
| `context.output` | the target's live workload object | Component | existing |
| `context.outputs` | the target's trait and auxiliary resources, keyed by name | Component | existing |
| `context.status.healthy` | whether the target's own `healthPolicy` says it is healthy | Component | existing (`StatusResult`) |
| `context.status.message` | the target's `customStatus` message | Component | existing (`StatusResult`) |
| `context.status.details` | the target's structured `details`, values keeping their CUE types | Component | existing (`templateContext["status"]["details"]`) |

### Context Surfaces

The table above should not be restated in Go. [KEP-2.16](../2.16-source-definition/README.md) introduces exactly this problem and solves it: its `pkg/definition/propexpr/context.cue` declares every context field once, in groups (`#AppIdentity`, `#ClusterIdentity`, `#ComponentIdentity`, `#StepIdentity`) composed into a type per call site, and Go reads that file rather than repeating it, so the types an expression is checked against at admission and the values it is evaluated against at render come from one place and cannot disagree.

Operations are two more surfaces in that model, not a parallel mechanism:

```cue
#OperationIdentity: {operationName: string, operationScope: string, operationParams: {...}, startTime: string, namespace: string}

surfaces: {
    operationCluster:     {#OperationIdentity, #TenancyIdentity, #ClusterIdentity}      // attach.scope: None
    operationSpokeCluster: {surfaces.operationCluster, spokeCluster: #SpokeCluster}      // attach.scope: Cluster
    operationApplication: {surfaces.operationCluster, #AppIdentity}
    operationComponent:   {surfaces.operationApplication, #OperationTarget}
}
```

**A hook's template reads one thing more**, added for that template alone and refused in any other: `context.migration` ([from and to](#one-template-a-migrate-step)), `context.removal` (what is going: a [Tenant or project](#removing-a-tenant-or-a-project), a [component](#removing-a-component), an [Application](#removing-an-application), an [addon](#removing-an-addon) or a [cluster](#removing-a-cluster)) or `context.upgrade` (the versions of an [addon](#upgrading-an-addon), or of a [Tenant's](#upgrading-a-tenant) or a [cluster's](#upgrading-a-cluster) blueprint).

**A template of Cluster scope reads its cluster as `context.spokeCluster`.** `context.cluster` stays what it is everywhere, the name of the cluster a step runs in. Every field is there, empty where nothing is known, so no step has to ask first:

| `context.spokeCluster` | |
|---|---|
| `name`, `namespace`, `labels` | the `SpokeCluster`'s |
| `kubernetesVersion`, `platform`, `region` | what KubeVela last found there |
| `blueprint.name`, `blueprint.version` | the blueprint and the version it is on now. After `upgrade-target`, that is the new one |
| `planes.<name>.outputs` | what each plane gives. No output holds a credential |
| `applications` | the `name` and `namespace` of each Application with something there |

It is read again for each step, so one sees what the step before it did. A removal is the exception: there it stays as it was when the removal was asked for, so a step can still read it once the cluster has gone.

`operationParams` is an open struct in the registry and takes its type from each template's own parameter schema. An expression is offered a little less than a step definition: `context.name`, `stepName` and `clusterVersion` are not on these surfaces, so a template naming one is refused. A test runs a real step that reads every field a surface offers, so none can be declared and then missing. `context.outputs` is there, and empty, for a component with no other objects.

Each scope is a surface, and they nest: Application scope is Component scope minus `#ComponentIdentity`, and `None` is that minus `#AppIdentity` again. [Cluster scope](#cluster-scope) is `None` with `context.spokeCluster`. The Scope column is therefore the context set itself, and admission validates against it exactly as it does for Applications.

**This subsumes much of what step `scope` was being asked to do.** A `WorkflowStepDefinition` reading `context.operationParams` fails unification against the Application workflow surface, at admission, with a message naming the field. No label needs consulting, and the check cannot drift from the values the step is later evaluated against, because both come from one declaration.

What `scope` is still needed for is the case context typing cannot see: a step that reads nothing operation-specific but is semantically wrong elsewhere. `write-status` is the example. It would type-check perfectly well in an Application workflow and still has no business there. So both mechanisms remain, doing different jobs: the surface model catches what a step *reads*, `scope` catches what a step *means*.

**Everything component-facing is absent under Application scope**, because there is no single component to read it from. An Application-scoped operation knows which components exist (`context.components`) but not the shape, status or parameters of any one of them.

That is not a gap to be filled later. It is the same fact that makes an [application-scoped template a coordinator](#attachment): with no component in hand there is nothing for its steps to act on directly, so they [dispatch to child operations](#composition-and-fan-out) which do have one. A template author reaching for `context.output` under Application scope has written the wrong kind of template, and admission can tell them so.

**`context.status` is the component author's own assessment, and operations should prefer it to re-deriving one.** `EvalStatus` returns `health.StatusResult{Healthy, Message, Details}` (`pkg/cue/definition/health/health.go`), evaluated from the `healthPolicy`, `customStatus` and `details` blocks the same author wrote in the `ComponentDefinition`. It is already computed on the path an Operation uses to build `context.output`, so exposing it costs nothing.

It is also the right thing for a runbook to read. A backup that should not run against a degraded database can say `if: context.status.healthy`, and a step that needs to know *why* has the author's own structured diagnostics in `context.status.details` rather than having to interpret a raw workload status it does not understand. Re-deriving health from `context.output` would mean a template guessing at what the definition already states.

**The component's objects are read as they are in the cluster; its type and properties, as the Application last deployed them.** The definitions that read it come from the Application's latest revision too, so an upgrade or removal of a definition doesn't change how a running Operation sees its target. For the objects, two things follow. A component that the rollout under way hasn't come to yet is still read, from what an earlier revision applied. And an object that has gone, because a step removed it for instance, is left out of `context.output` or `context.outputs` while the rest is there to read: `context.status.healthy` is then `false`, and the message names it (`ConfigMap assets-endpoint is gone`). A step that needs an object which may have gone tests for it. Failing to read an object for any other reason is an error, since that says nothing about whether it is there.

**`details` must be the typed form, not the stringified one.** `getStatusMap` (`pkg/cue/definition/health/health.go`) produces both from a single evaluation: `detailsMap map[string]interface{}`, decoded so an int stays an int, and `status map[string]string`, formatted for display. The typed map is the one already placed in the template context (`statusContext["details"] = detailsMap`); the stringified map is what surfaces on `ApplicationComponentStatus` for `vela status` to print.

An Operation must receive the first. A step writing `if: context.status.details.replicaCount > 2` needs an integer, and handing it `"2"` turns a comparison into either a type error or, worse, a lexicographic one. The same applies to booleans, where the stringified form makes every value truthy.

**The `operation`-prefixed keys exist only here, and that makes some steps incompatible with Application workflows.** A `WorkflowStepDefinition` reading `context.operationName` or `context.operationParams` cannot run in an Application's workflow, because those keys are not populated there. It is not a matter of taste: the step will fail, and depending on how the CUE is written it may fail obscurely rather than clearly.

That is caught by declaring Operations as [surfaces in KEP-2.16's context model](#context-surfaces), where a step reading a field the surface does not carry fails unification at admission. [`scope` on `WorkflowStepDefinition`](#workflowstepdefinition-scope) remains for the narrower case that typing cannot see, a step that reads nothing operation-specific but still belongs nowhere near an Application workflow.

Note the Application workflow already sets `CompName: app.Name` (`generateContextDataFromApp`, `generator.go`), so `context.name` meaning "the thing this execution is about" is established behaviour rather than a reinterpretation. In an Application workflow it is the Application; in an Operation it is the `Operation`, with `context.operationName` as the explicit alias exactly as `context.appName` is in the other. What the operation is acting *on* is `context.componentName`.

**The operation's parameters are `context.operationParams` everywhere.** A template expression and a step definition use the same name.

| Where | Spelling | Why |
|---|---|---|
| Template properties, [Option 3](#option-3-in-detail-expression-based-inputs) | `$(context.operationParams.retentionDays)` | Typed at admission by the operation surfaces |
| Inside a `WorkflowStepDefinition` | `context.operationParams.retentionDays` | `parameter` is already the step's own properties |

`parameter` is not an option inside a step definition. `apply-component.cue` declares `parameter: {component: string, cluster: *"" | string, ...}`, populated from the step's `properties:` block, so a step template cannot also use `parameter` for the operation's parameters without breaking every step definition that exists.

The component's own properties are a third thing again, and they are available as `context.componentParams`. `Component.GetTemplateContext` already sets them (`templateContext[velaprocess.ParameterFieldName] = comp.Params`, `pkg/appfile/appfile.go`), which is what a `healthPolicy` reads as `parameter`; an Operation surfaces the same values under a name that does not collide.

They are not the same as `context.output.spec`. That is the *rendered* workload, the output of the component's template, so a property like `version: "15"` may be transformed, renamed or absorbed on the way through and never appear verbatim. A step that needs what the component was configured with should read `context.componentParams`; one that needs what actually exists in the cluster should read `context.output`.

**Both are the component as its cluster has it.** Where an override policy changes the component in one cluster, an Operation there reads the changed type, properties, traits and objects, and one in another cluster reads its own. KubeVela works it out from the Application's deploy steps: the last one to put the component in that cluster and namespace says which overrides apply, and a step the workflow skipped says nothing. A component no deploy step puts there is read as the Application's spec has it. `context.components` is the Application's own list, the same in every cluster.

So there are three parameter-shaped things in scope, and they answer different questions:

| | Answers |
|---|---|
| `parameter` | what was passed to *this step* |
| `context.operationParams` | what the operator supplied when running the operation |
| `context.componentParams` | what the component was configured with when it was deployed |

### Reusing the health-evaluation path

The target's `output`, `outputs` and status are not re-derived. They come from the same call the workflow engine already makes for health checks, exposed as the `ComponentHealthCheck` runtime parameter:

```
oamprovidertypes.ComponentHealthCheck                        (runtime param)
  └─ AppHandler.checkComponentHealth(appParser, af)          generator.go
       ├─ prepareWorkloadAndManifests(...)                   renders the component
       ├─ renderComponentsAndTraits(...)                     workload + traits
       └─ AppHandler.collectHealthStatus(...)                apply.go
            └─ collectWorkloadHealthStatus(...)              apply.go
                 ├─ Component.GetTemplateContext(...)        appfile.go
                 │    └─ engine.GetTemplateContext(...)      reads the live objects
                 └─ Component.EvalStatus(templateContext)    appfile.go
                      evaluates healthPolicy / customStatus
               returns (status, output, outputs, isHealth, err)
```

`GetTemplateContext` is the bottom of it, and the reason the claim about `healthPolicy` is literal rather than analogous. It asks the rendering engine for the component's live objects and sets `parameter` to the component's own params, producing exactly the map a `healthPolicy` is evaluated against.

Its return values are the Operation context, more or less directly:

| `collectHealthStatus` returns | Becomes |
|---|---|
| `*common.ApplicationComponentStatus` | `context.status.healthy` / `.message` / `.details` |
| workload `*unstructured.Unstructured` | `context.output` |
| traits `[]*unstructured.Unstructured` | `context.outputs` |

`generateContextDataFromOperation` calls it and maps the result onto `ContextData.Output` and the outputs hook. Nothing about status collection is reimplemented, so if health evaluation changes, operations follow.

This is also why the Operation controller retains `WorkloadRender` and `ComponentHealthCheck` in its runtime params while omitting `ComponentApply`. See [Executing the workflow](#executing-the-workflow).

**`context.componentName` is new, and it is what makes the identity unambiguous.** No such key exists today; a component's name is `context.name` in its own render. Giving the target its own key means a `SourceDefinition` keyed on the component resolves against the component, while `context.name` resolves against the operation, and neither can be mistaken for the other. The earlier alternative, letting `context.name` mean the component inside an Operation, would have keyed a shared cache entry under an identity its author did not intend.

## Cluster Targeting

A component dispatched to several clusters has several live instances, and they are not interchangeable. `context.output` is the target's live workload, read under `multicluster.ContextWithClusterName` (`generator.go`), so a component in three clusters has three different `context.output` values. A bucket name or endpoint read in one cluster is simply wrong in another.

**So one `Operation` runs one workflow per target cluster.** Same template, same parameters, a different context each time. `spec.clusters` names them, and omitting it means every cluster the target is dispatched to, or the hub for a template with no target. All of them run on the hub and act on their cluster through cluster-gateway, which works today without a controller on the spoke.

This is a multiplicity within one operation rather than several operations, because it is one thing the operator asked for happening in several places. There is one record to watch, one thing to restart, and one place the failures are visible together. `status.workflows[]` is where they live, keyed by cluster.

```yaml
status:
  workflows:
    - {cluster: eu-west-1,    status: succeeded}
    - {cluster: eu-central-1, status: failed, message: "AccessDenied: bucket policy"}
```

**KubeVela writes the list in when it is left out.** The mutating webhook resolves it from what the Application has dispatched and puts the names in `spec.clusters`, so the clusters the invoker is [checked for](#may-the-invoker-act-on-the-target-there) are exactly the ones it runs in, and the record says where it ran without anybody working it out later. A component dispatched somewhere new after that is not picked up by a run already created.

```mermaid
flowchart LR
    OP["Operation<br/>clusters: eu-west, eu-central"]
    subgraph HUB["The hub: every workflow runs here"]
        W1["workflow eu-west"]
        W2["workflow eu-central"]
    end
    OP --> W1
    OP --> W2
    W1 -->|cluster-gateway| C1[("eu-west<br/>its own context.output")]
    W2 -->|cluster-gateway| C2[("eu-central<br/>its own context.output")]
```

**A component in two namespaces of one cluster is refused**, with a message naming both. An Operation has one workflow a cluster, and choosing a namespace silently could back up the wrong database.

**A cluster KubeVela can't reach holds up only itself.** The others don't wait for it. What becomes of its own workflow depends on what KubeVela knows:

| The run is on | The cluster | Its workflow |
|---|---|---|
| several clusters | is known to be down (`status.connection` on its `SpokeCluster`) | ends `failed` at once, as `ClusterDisconnected`, so the run can finish |
| one cluster | the same | waits, says why, and carries on when the cluster is back |
| any number | isn't known to be down: it has no `SpokeCluster`, or the Cluster KEP's gate is off | the same: waits, and carries on |

**Steps therefore run once per cluster, and template authors must expect that.** An operation that calls an external API will call it once per cluster. Usually right, since each instance genuinely needs the work done. Where it is not, the operation names a single cluster.

### An author consideration: CueX calls do not know which cluster you mean

A step definition's CueX operations take an explicit cluster and default to the hub when it is omitted. `read-object` passes `cluster: parameter.cluster` into `kube.#Read`, with `parameter.cluster: *"" | string` (`vela-templates/definitions/internal/workflowstep/read-object.cue`), and empty means local. `apply-object` is the same.

In an Application workflow that default is usually harmless. In an Operation it is a trap in both directions, because the step body runs once per target cluster.

**A step that means the target must say so.** A `kube.#Read` or `kube.#Apply` without a cluster reads or writes on the hub, not on the cluster the workflow is running for. It will not error; it will quietly operate on the wrong place, and on a single-cluster setup where hub and target coincide it will even appear to work. Anything acting on the target passes `cluster: context.cluster`.

**A step that means the hub must expect to run N times.** Writing a platform-side record, or calling an external API, executes once per cluster workflow. Idempotent writes are fine. Appends, counters, ticket creation and notifications are not, and three tickets for one failover is the sort of thing that gets a feature turned off.

Gating is ordinary workflow syntax. For "only when acting centrally", test the hub; for "exactly once regardless of targets", name a cluster and test that, because a hub test does not fire when the hub is not a target:

```yaml
- name: sync-platform-inventory
  if: context.cluster == "local"                                  # only on the hub
  type: write-platform-record

- name: open-incident
  if: context.cluster == context.operationParams.primaryCluster   # exactly once
  type: create-ticket
```

None of this is new machinery, and none of it is checkable by admission: a missing `cluster` parameter is valid CUE that means something else. It belongs in author-facing documentation for `WorkflowStepDefinition`s intended for Operations, and it is a reason to prefer steps that take the cluster explicitly over steps that assume one.

Which clusters an operator gets is a CLI concern rather than a template one, and `--clusters` takes either explicit names or a label selector: see [Running across clusters](#running-across-clusters) and, for recovering from a single cluster's failure, [Restarting a single cluster](#restarting-a-single-cluster).

**Partial failure across clusters needs a policy**, and the template states it in `spec.onClusterFailure`:

| `onClusterFailure` | Behaviour |
|---|---|
| `continue` (default) | Run every cluster side by side and report the failures. Right for a backup, where two of three succeeding is worth having. |
| `failFast` | Run one cluster at a time, in the order `spec.clusters` gives, and start no more once one fails. Right where clusters are not independent and a half-applied change is worse than none. |

Three clusters, where the second fails:

```mermaid
gantt
    dateFormat  mm
    axisFormat  %M min
    section continue
    eu-west succeeds          :done, a1, 00, 4m
    eu-central fails          :crit, a2, 00, 2m
    us-east succeeds          :done, a3, 00, 4m
    section failFast
    eu-west succeeds          :done, b1, 00, 4m
    eu-central fails          :crit, b2, after b1, 2m
    us-east never starts      :milestone, b3, after b2, 0m
```

`failFast` goes one at a time because stopping at the first failure saves nothing when every cluster has already started. The price is a longer run. It also means a cluster KubeVela can't reach holds up those after it.

`continue` is the default because it is right for the common case, a backup, and because stopping halfway is itself a decision an author should make on purpose. A template whose clusters depend on each other sets `failFast`. Isolation holds either way: a failure in one cluster does not corrupt another's record, and `restart --cluster` re-runs one without touching the others.

`context.cluster` is populated per workflow, so a step may branch on where it is running. The useful comparison is usually against `local`, the hub's name (`multicluster.Local`, `types.ClusterLocalName`), because that is the line between acting centrally and acting alongside the workload:

```yaml
# hub side: touch platform-owned state
- name: record-centrally
  if: context.cluster == "local"
  type: write-platform-record

# on a member cluster: act on the workload where it actually lives
- name: pause-writes
  if: context.cluster != "local"
  type: pause-writes
```

`if:` is the engine's own CUE, evaluated with `context` in scope when the step runs, so this needs nothing beyond what exists.

Note what `== "local"` does and does not mean. It fires when *this* workflow is running for a hub-dispatched instance, so it is the right gate for "only relevant on the hub". It is not a way to run something once: if the operation targets two spokes and not the hub, it never fires at all. Running exactly once across a multi-cluster operation needs a designated cluster, not a hub test.

**Branching on cluster *labels* is not available and this KEP does not add it.** `ContextData.Cluster` (`pkg/cue/process/handle.go`) is a string, the cluster's name, and nothing in KubeVela exposes cluster labels to CUE today. [KEP-2.20 Design 04](../2.20-module-versioning/design/04-cluster-context.md) proposes exactly that as its baseline, and records a blocking prerequisite: the hub has no cluster-metadata entry, so label-based context would resolve on spokes and not on the hub. Inventing a second version of it here would be the cross-KEP drift this repository keeps getting bitten by.

Until it lands, a template that needs more about a cluster than its name reads it explicitly, with a `read-object` step or a `SourceDefinition` keyed on `context.cluster`. That is more verbose and it is honest about doing I/O. If Design 04 ships, `context.cluster` gains structure and these templates get simpler without any of them breaking.

## Composition and Fan-out

An `Operation`'s workflow may dispatch child `Operation`s. This is how an Application-scoped operation acts across the components underneath it, and it is a different multiplicity from the per-cluster one above:

| Across | Because | Shape |
|---|---|---|
| **Clusters** | Same procedure, different context | N workflows inside one `Operation` |
| **Components** | Different procedures. `postgres` pauses writes, `aws-s3-bucket` snapshots | Child `Operation`s, one per component |

Neither collapses into the other. Child CRs per cluster would misrepresent one action happening in three places; parallel workflows per component would misrepresent genuinely different operations as one.

`dispatch-operations` takes a selector and a template, creates one child `Operation` per matching component, and waits. It may also name a `cluster`, which is what makes an asymmetric operation expressible: a failover pauses writes in one region and promotes in another, so the children of a single workflow can target different clusters. Omitted, a child inherits the cluster of the workflow that dispatched it.

| Property | Meaning |
|---|---|
| `selector` | the components to dispatch to, by component type and by the labels of the component's main object. A type with no version is any version of it |
| `template` | the template each child runs, of scope Component. Written in the step and never fed from an input, since the author is [checked against it](#dispatched-children-inherit-the-grant) |
| `cluster` | the cluster the children act on; the workflow's own when omitted, or [every one the Application is in](#removing-an-application) when it is being removed. The step fails if no such cluster is joined |
| `parameters`, `inheritParameters` | values for the children, given here or copied from the parent |
| `onChildFailure` | [what a failed child does](#partial-failure) to the step; `continue` when omitted, except that [each has to succeed](#removing-an-application) when an Application is being removed |
| `onMissing` | `Fail` or `Skip`, when the selector matches no component; `Skip` when omitted, and the step's message says so |
| `retention` | the children's own retention; the parent's when omitted |

**A child template is looked up beside its parent template, then in `vela-system`**, never in the namespace of the `Operation`. A project that writes a `pause-writes` of its own cannot slip it under the platform's failover.

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: dr-failover
spec:
  attach:
    scope: Application
    selector:
      matchLabels:
        dr.oam.dev/enabled: "true"
    requiredComponentTypes: [postgres]

  parameters:
    cue: |
      parameter: {
        secondaryRegion: string
      }

  workflow:
    steps:
      - name: pause-database-writes
        type: dispatch-operations
        properties:
          selector: {componentType: postgres}
          template: pause-writes
          onChildFailure: failFast

      - name: snapshot-buckets
        type: dispatch-operations
        properties:
          selector: {componentType: aws-s3-bucket}
          template: s3-backup
          parameters: {retentionDays: 90}

      - name: promote-replicas
        type: dispatch-operations
        properties:
          selector: {componentType: postgres, matchLabels: {role: replica}}
          template: promote-replica
          # inheritParameters copies named parameters from the parent into each
          # child, so a value the operator supplied once reaches every child.
          inheritParameters: [secondaryRegion]
          onChildFailure: failFast

      - name: resume-writes
        if: always
        type: dispatch-operations
        properties:
          selector: {componentType: postgres}
          template: resume-writes
```

Ordering is step ordering, branching is `if:`, and compensation is `if: always`. There is no phase state machine, because the workflow language already has all three.

VelaUX shows which child failed, in which cluster, and why:

![A backup that succeeded in one cluster and failed in the other, with the child that failed and its message](./images/child-failed.png)

### Dispatch is explicit, and that has a cost

Each `dispatch-operations` step names a component type and the template to run against it. That needs nothing from component authors and is obvious to read, but the application-level template has to enumerate the types it expects. Add a component type to the application tomorrow and this failover runs, reports success, and silently does not touch it, because no selector matched.

For a backup, the place that is discovered is a restore. Mitigations, in increasing order of ambition:

- `onMissing: Fail` on a step, so a selector matching nothing is an error rather than a no-op. Cheap, and it catches the case where a type was renamed.
- A template-level assertion that every component in the target was covered by some step. Still explicit, but the gap becomes loud.
- Role-based dispatch, where component authors declare which of their operations fulfils `backup`, and the application-level step asks for the role rather than the type. That closes it properly and is [deferred](#role-based-dispatch), because it needs a vocabulary and an ecosystem-wide ask.

### Child status and lifecycle

Children carry both an owner reference to the parent and a label identifying it. The two do different jobs, and only the label makes them findable:

| Mechanism | Provides | Does not provide |
|---|---|---|
| `ownerReferences` | cascade delete, provenance, and `Owns(&Operation{})` so a child's phase change reconciles the parent | any way to *list* children; the API server has no owner index |
| `operation.oam.dev/parent` label | `client.MatchingLabels` lookup, server-side | lifecycle; a label is not ownership |

This is the pattern `ResourceTracker` already uses: owner-referenced by its Application for lifecycle, found by `client.MatchingLabels{oam.LabelAppName, oam.LabelAppNamespace}` (`pkg/resourcetracker/app.go`), with a field index over those labels when list optimisation is on (`cache.AppIndex`, `pkg/cache/optimize.go`).

The loop, where a child's change of phase wakes its parent:

1. A child reaches a terminal phase.
2. The `Owns()` watch reconciles the parent.
3. The controller lists children by label and rebuilds `status.workflows[].children[]`.
4. The workflow re-executes; the `dispatch-operations` step lists the same children and either calls `Action.Wait` again or completes.

```mermaid
sequenceDiagram
    participant P as Parent's workflow
    participant K as API server
    participant A as Child, payments-db
    participant B as Child, orders-db
    P->>P: which components match the selector?
    P->>K: create both, by fixed names
    K-->>P: created, or already there
    par
        A->>A: takes its lease, runs
    and
        B->>B: takes its lease, runs
    end
    A-->>P: Succeeded: phase and message copied to the parent
    B-->>P: Failed: phase and message copied to the parent
    P->>P: onChildFailure decides the step
```

**Child creation must be idempotent.** The step re-executes on every reconcile while waiting, so a child is named `<parent>-<step>-<component>-<cluster>`, cut to 63 characters with a short hash when it is longer, and a create on the second pass is a no-op rather than a duplicate. The parent's name is what makes it unique to the run: tomorrow's backup never meets a child today's one kept. The step's name is there because two steps may each act on one component, as pausing and resuming writes do. Where a step names a cluster other than its workflow's own, the name ends in `-from-<workflow's cluster>`, so that two workflows acting on one cluster don't meet. A name somebody else already has gets the hash as well.

**A child is told which run it is for.** Each child records the restart that began the parent's run, by its number. If KubeVela stops after it created a child and before it wrote that down, it finds the child and its run again, and starts nothing twice.

**Only KubeVela writes the marks of a child.** The owner reference, the label and the depth are refused from anybody else, on create and on update, and a child is held to its live parent: the same invoker, a template the parent took when it started, and a component of the same Application.

**A child does not outlive its step.** When the step is over and children are not, because of `failFast`, a `timeout` or a terminate, they are terminated, and the parent gives up its [lease](#concurrency) only once they have ended. Suspending the parent starts no more children; those already started go on, as a Job a step started would.

**A busy component is waited for.** A child whose [lease](#concurrency) somebody else holds stays `Pending`, naming the holder, up to the dispatch step's `timeout`, and then counts as failed.

**The webhook being down is not a failed child.** A create refused because the webhook is unavailable is retried with backoff. The step stays running with a message saying so, and a child still not started at its `timeout` counts as failed.

**Terminal children are snapshotted, not just referenced.** A child copies its parent's `retention` unless the dispatch step sets one, and either way it can be collected before its parent, so a parent that only re-derived from a live list would watch its own record hollow out as children are collected. Once a child is terminal its name, template, component, cluster, phase and message are written into the parent's status and kept; only non-terminal children are re-read live.

**Recursion must be bounded.** A template that dispatches itself, directly or through a cycle, spawns without limit. Since a step names its template outright, admission follows every one a template can reach and refuses a cycle, a child template that is not there, and more than 16 in all. The last bound is what keeps `status.childTemplates`, the copies the parent takes when it starts, a size the API server accepts. How deep children may go is capped as well: the webhook sets the label `operation.oam.dev/depth` to the parent's plus one, and `--operation-max-depth` (Helm `operations.maxDepth`, default 3) is the most it allows. 0 lets no `Operation` dispatch another.

### Partial failure

This is the hardest question in composed operations. It is the difference between an operation that is safe to run at 3am and one that is not.

When a `dispatch-operations` step fans out to twelve children and three fail, the right behaviour depends entirely on the operation:

| Operation | Desired behaviour when 3 of 12 fail |
|---|---|
| Backup | Continue. Nine backups are worth having; report the three. |
| Failover | Stop, and ideally undo. A half-promoted set is worse than a clean failure. |
| Credential rotation | Ambiguous: depends on whether consumers tolerate mixed credentials. |

So the step carries an explicit policy:

| `onChildFailure` | Behaviour |
|---|---|
| `continue` | Run all children; the step succeeds if any did; failures are reported. |
| `failFast` | Cancel outstanding children on first failure; the step fails. |
| `threshold: <n>` | Run all children; the step succeeds if at least *n* did. It fails before starting any when fewer than *n* components are selected. `0` succeeds whatever they do, for work that is worth trying but must not hold up what comes next. |

```mermaid
flowchart TD
    F["A child fails"] --> Q{"onChildFailure"}
    Q -->|continue| C["let the others finish"]
    Q -->|"threshold: n"| C2["let the others finish"]
    Q -->|failFast| X["terminate the others"]
    C --> C1{"did any succeed?"}
    C1 -->|yes| OK["the step succeeds,<br/>naming those that failed"]
    C1 -->|no| BAD["the step fails"]
    C2 --> C3{"did at least n?"}
    C3 -->|yes| OK
    C3 -->|no| BAD
    X --> BAD
```

**A child that isn't over at the step's `timeout` has failed.** It is terminated, and once every child is over the policy above decides the step, as it would have without the timeout. So a backup that reached eleven databases of twelve in its hour succeeds, and says which one it missed.

A child the webhook refuses is a failed child, with what the webhook said as its message. The step's own message names the children that failed, and why.

**There is no rollback primitive, and this KEP does not propose one.** `if: always` can run a compensating step, but compensation is the template author's code and can itself fail. An operation that cannot tolerate partial application must be written so its irreversible step is last and singular, or must not be written as a fan-out at all. That constraint belongs in author-facing documentation, not in a footnote.

## Worked Example

One application, two component types, two clusters, using [Option 3](#option-3-in-detail-expression-based-inputs) expressions throughout. The application `payments` runs in `eu-west-1` and `eu-central-1`, with a `postgres` component and an `aws-s3-bucket` component in each.

### The coordinating template

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: payments-backup
  namespace: payments-prod
spec:
  attach:
    scope: Application
    selector:
      matchLabels:
        backup.oam.dev/enabled: "true"
    requiredComponentTypes: [postgres, aws-s3-bucket]

  # two of three regions backed up is worth having
  onClusterFailure: continue

  parameters:
    cue: |
      parameter: {
        retentionDays: *30 | int
      }

  sources:
    - name: platform
      type: platform-endpoint-reader
      properties: {scope: notifications}

  workflow:
    steps:
      - name: notify-start
        type: notification
        properties:
          slack:
            url: '$(source.platform.slackWebhook)'
            message:
              text: 'Backing up $(context.appName) in $(context.cluster)'

      - name: back-up-databases
        type: dispatch-operations
        properties:
          selector: {componentType: postgres}
          template: pg-dump
          inheritParameters: [retentionDays]
          onChildFailure: continue

      - name: back-up-buckets
        type: dispatch-operations
        properties:
          selector: {componentType: aws-s3-bucket}
          template: s3-snapshot
          inheritParameters: [retentionDays]
          onChildFailure: continue
```

It coordinates and nothing else. It knows there are databases and buckets and what order to do them in; it knows nothing about where a Postgres endpoint or a bucket name lives.

### The two component templates

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: pg-dump
spec:
  attach:
    scope: Component
    allowedComponentTypes: [postgres]

  parameters:
    cue: |
      parameter: {
        retentionDays: *30 | int
      }

  sources:
    - name: archive
      type: backup-archive-reader
      properties: {scope: platform}

  workflow:
    steps:
      - name: dump
        type: job
        properties:
          name:  'pg-dump-$(context.operationName)'
          image: my-org/pg-backup:2.1.0
          env:
            PGHOST:         '$(context.output.status.atProvider.endpoint)'
            PGDATABASE:     '$(context.output.status.atProvider.dbName)'
            DEST_BUCKET:    '$(source.archive.bucket)'
            DEST_PREFIX:    '$(context.appName)/$(context.componentName)/$(context.cluster)'
            RETENTION_DAYS: '$(context.operationParams.retentionDays)'

      - name: record
        type: write-status
        properties:
          patch:
            lastBackup: {status: success}
```

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: s3-snapshot
spec:
  attach:
    scope: Component
    allowedComponentTypes: [aws-s3-bucket]

  parameters:
    cue: |
      parameter: {
        retentionDays: *30 | int
      }

  sources:
    - name: archive
      type: backup-archive-reader
      properties: {scope: platform}

  workflow:
    steps:
      - name: sync
        type: job
        properties:
          name:  'snapshot-$(context.operationName)'
          image: my-org/backup-s3:1.4.0
          env:
            SRC_BUCKET:     '$(context.output.status.atProvider.bucketName)'
            SRC_REGION:     '$(context.output.status.atProvider.region)'
            DEST_BUCKET:    '$(source.archive.bucket)'
            DEST_PREFIX:    '$(context.appName)/$(context.componentName)/$(context.cluster)'
            RETENTION_DAYS: '$(context.operationParams.retentionDays)'
```

Each knows exactly one component type's status shape, and neither knows anything about the other or about the application above it. That is the encapsulation the KEP is for: the `postgres` crate ships `pg-dump`, the `aws-s3-bucket` crate ships `s3-snapshot`, and neither had to agree with the other about anything beyond the parameter name they both accept.

### Invoking it

A nightly CronJob creates this:

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: Operation
metadata:
  name: payments-backup-20260806-a3f9
  namespace: payments-prod
spec:
  template: payments-backup
  target:
    kind: Application
    name: payments
  clusters: [eu-west-1, eu-central-1]
  parameters:
    retentionDays: 90
  retention:
    ttlSecondsAfterFinished: 86400
    onFailure: Retain
```

By hand, the CLI creates the same thing under a [generated name](#generated-names):

```
$ vela op run payments-backup -a payments --clusters eu-west-1,eu-central-1 --set retentionDays=90 --ttl 24h
created operation payments-backup-payments-20260806-7d20
  eu-west-1     pending
  eu-central-1  pending
```

### What exists at runtime

```
Operation payments-backup-20260806-a3f9        (1 record, the thing you watch)
├── workflow  eu-west-1
│   ├── notify-start
│   ├── back-up-databases  → Operation payments-backup-20260806-a3f9-payments-db-eu-west-1
│   └── back-up-buckets    → Operation payments-backup-20260806-a3f9-payments-assets-eu-west-1
└── workflow  eu-central-1
    ├── notify-start
    ├── back-up-databases  → Operation payments-backup-20260806-a3f9-payments-db-eu-central-1
    └── back-up-buckets    → Operation payments-backup-20260806-a3f9-payments-assets-eu-central-1
```

One `Operation` the operator created, two workflows because the application spans two clusters, four child `Operation`s because two component types are dispatched in each. Both multiplicities are visible, and they arise for different reasons: the workflows are the same procedure in different places, the children are different procedures.

### When one cluster fails

```
$ vela op status payments-backup-20260806-a3f9
CLUSTER       PHASE      STEP             CHILDREN       MESSAGE
eu-west-1     Succeeded                   2/2 succeeded
eu-central-1  Failed     back-up-buckets  1/2 succeeded  0 of 1 Operations succeeded; Operation payments-backup-20260806-a3f9-… failed: AccessDenied: archive bucket policy, and 1 must

$ vela op status payments-backup-20260806-a3f9 --cluster eu-central-1
STEP                PHASE      MESSAGE
notify-start        succeeded  -
back-up-databases   succeeded  1 of 1 Operations succeeded
back-up-buckets     failed     0 of 1 Operations succeeded; Operation payments-backup-20260806-a3f9-… failed: AccessDenied: archive bucket policy, and 1 must

$ vela op restart payments-backup-20260806-a3f9 --cluster eu-central-1 --failed-only
```

The three succeeded children are untouched, the failed one is restarted in place, with a second attempt on its own record, and the record still describes a single thing the operator asked for.

## Worked Example: DR Failover With a Human Gate

The backup above is symmetric and short. A failover is neither: it acts on two regions differently, and the interesting part is the days-long pause in the middle. Like that example, this one presumes [Option 3](#option-3-in-detail-expression-based-inputs) and therefore the KEP-2.16 work it depends on.

`payments` runs in `eu-west-1` (primary) and `eu-central-1` (standby). The primary has degraded. The operator fails over now, and fails back whenever the primary is trustworthy again, which might be an hour or a week.

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: dr-failover
spec:
  attach:
    scope: Application
    selector:
      matchLabels: {dr.oam.dev/enabled: "true"}
    requiredComponentTypes: [postgres]

  # one workflow, for the surviving region, so there is nothing to continue to
  onClusterFailure: failFast

  # one person, other than whoever runs it, agrees before the promotion
  approval: {before: promote-standby}

  parameters:
    cue: |
      parameter: {
        // Region being failed away from
        from: string
        // Region taking over
        to: string
      }

  workflow:
    steps:
      - name: pause-writes-in-primary
        type: dispatch-operations
        timeout: 2m
        meta:
          alias: Pause writes in the primary
          impact: Disruptive
        properties:
          selector: {componentType: postgres}
          cluster: '$(context.operationParams.from)'
          template: pause-writes
          # The primary may already be unreachable, which is why we are here: try for
          # two minutes, then go on whatever came of it.
          onChildFailure: {threshold: 0}

      - name: promote-standby
        type: dispatch-operations
        meta:
          alias: Promote the standby to primary
          impact: Irreversible
        properties:
          selector: {componentType: postgres}
          cluster: '$(context.operationParams.to)'
          template: promote-replica
          onChildFailure: failFast

      - name: switch-routing
        type: job
        meta: {alias: Point traffic at the new primary, impact: Disruptive}
        properties:
          name:  'route-$(context.operationName)'
          image: my-org/dns-switch:3.0.1
          env:
            TARGET_REGION: '$(context.operationParams.to)'

      # ── everything above is the failover. Everything below is the failback. ──

      - name: await-primary-recovery
        type: suspend
        meta:
          alias: Wait for the primary region to recover
          description: >
            Holds here until an operator confirms the old primary is healthy
            and ready to take traffic again. There is no timeout: an operation
            waiting is a truer record than one that gave up.

      - name: resync-primary
        type: dispatch-operations
        meta: {alias: Rebuild the old primary from the new one, impact: Disruptive}
        properties:
          selector: {componentType: postgres}
          cluster: '$(context.operationParams.from)'
          template: rebuild-replica
          onChildFailure: failFast

      - name: switch-routing-back
        type: job
        meta: {alias: Return traffic to the original primary, impact: Disruptive}
        properties:
          name:  'route-back-$(context.operationName)'
          image: my-org/dns-switch:3.0.1
          env:
            TARGET_REGION: '$(context.operationParams.from)'
```

```mermaid
sequenceDiagram
    actor O as Operator
    actor A as Approver
    participant F as dr-failover, on the hub
    participant W as eu-west-1, the primary
    participant C as eu-central-1, the standby
    O->>F: vela op run dr-failover
    F->>W: pause-writes
    W--xF: no answer in 2 minutes: goes on
    Note over F: Suspended: Waiting for Approval
    A->>F: vela op approve
    F->>C: promote-replica
    F->>F: switch routing
    Note over F: Suspended at await-primary-recovery, for a week perhaps
    O->>F: vela op resume
    F->>W: rebuild-replica, from the new primary
    F->>F: switch routing back
    Note over F: Succeeded
```

Note `cluster` differing between steps. `pause-writes-in-primary` dispatches into the region being abandoned, `promote-standby` into the one taking over, from a single workflow. Without per-child cluster targeting this would have to be two operations with a human holding the ordering in their head.

### Running it

```
$ vela op run dr-failover -a payments --clusters eu-central-1 \
    --set from=eu-west-1 --set to=eu-central-1
created operation dr-failover-payments-20260806-c41d

$ vela op status dr-failover-payments-20260806-c41d --tree
dr-failover-payments-20260806-c41d                  Application/payments        Suspended
└─ eu-central-1                                                                 Suspended
   ├─ pause-writes-in-primary                       dispatch-operations    0/1  succeeded
   │  └─ …-payments-db-eu-west-1-from-eu-central-1  Component/payments-db       Cancelled
   │     primary unreachable
   ├─ promote-standby                               dispatch-operations    1/1  succeeded
   │  └─ …-payments-db-eu-central-1                 Component/payments-db       Succeeded
   ├─ switch-routing                                job                         succeeded
   └─ await-primary-recovery                        suspend                     suspended
      Wait for the primary region to recover
```

`spec.clusters` names only `eu-central-1`, so there is one workflow, for the surviving region. It runs on the hub, and the children reach into `eu-west-1` because their steps say so.

**The primary being down stopped nothing.** Its cluster didn't answer, so the child waited there until the step's `timeout` and was then terminated. With `threshold: 0` the step succeeds all the same, and its message says what became of the child. Left at `continue`, the step would have failed, since no child succeeded, and the promotion would have been skipped. That is the one moment the template exists for.

**Someone else approved the promotion.** The template's `approval` names `promote-standby`, so the operation paused writes, then held for an [approval](#approval-by-somebody-else), which the person who ran the failover could not give themselves. A team that would rather lose the second opinion than the minutes leaves `approval` out.

The operation now sits suspended, for as long as it takes. When the primary is back:

```
$ vela op resume dr-failover-payments-20260806-c41d
```

### What a long pause actually means

**The record stays open, and retention does not touch it.** `retention.ttlSecondsAfterFinished` applies to finished operations. A suspended one has not finished, so nothing collects it, however long it waits, and `vela op list` shows an operation mid-flight rather than an absence.

**Editing the template changes nothing.** `status.template` was [snapshotted at creation](#the-template-is-snapshotted-not-referenced), so a week of ordinary work on `dr-failover` does not alter the run that is waiting. Neither does work on `rebuild-replica`: the templates it dispatches were copied at the same moment. The failback that executes is the failback that was reviewed when the failover started.

**It keeps its lease.** No other operation on the `payments` Application runs for that region while the failover waits, a second failover included. Bounding the wait is the `timeout` on the suspend step, which this template leaves out on purpose.

**It notices if its target goes.** Deleting `payments` while the operation waits ends it as `Failed` with reason `TargetDeleted`, so nobody resumes a failback against nothing.

**Post-resume steps see the world as it is now.** `context` is read [per step](#resolution-timing-by-root), so `resync-primary` observes the recovered primary rather than the wreckage that was there when the operation began. For a failback that is not a nicety, it is the entire point.

**Sources stay as they were read, and that is the sharp edge.** What the failover read before the pause is [what the failback gets](#source-resolution), a week later too. That keeps one run from being given two answers, but a value that has moved on since, a rotated endpoint say, is the old one. A failback that needs today's value belongs in an operation of its own, or in a child the step dispatches, which reads its sources afresh. This is worth saying loudly in author-facing documentation, because it will never show up in testing, where the whole thing takes ninety seconds.

### Who may resume

Resuming is an act of the same weight as invoking: it releases `promote-replica` and a routing change. It is therefore permission-checked the same way, against the [template](#may-the-invoker-use-the-template) and the [target](#may-the-invoker-act-on-the-target), and not merely against whoever can edit the `Operation`.

The resumer is often not the person who started it, which is the point of an approval gate. The operation continues to run under the identity resolved at creation, so the change of hands is recorded, in `by` on the [attempt](#attempts), rather than silently changing what the workflow can do. Resuming never changes the identity, which would quietly widen or narrow an operation's reach midway through. If a setting, or the project the namespace is in, would have it go on as somebody else, the run ends `Failed` and says so: *started as X and would go on as Y*. A restart doesn't put that right, unless its steps run as the invoker: start a new one, which works out the identity afresh.

## Hooks

**A hook is a procedure that a change waits for.** KubeVela is about to do something that is hard to undo. It holds the change, runs an `OperationTemplate` the platform wrote for it, then carries on. A person never runs one, and the rules here are the same whatever the change is:

| | |
|---|---|
| Who writes one | the platform, or an addon it installs: only a template in `vela-system` counts, and it is never offered to anybody to run |
| Who runs it | KubeVela alone creates the Operation, and records whose change set it off |
| Which change | `attach.hook` names it, with `scope` saying what it is a change to |
| Who makes the change | a step of the template, named for it: `migrate-component`, `remove-target` or `upgrade-target`. A template that uses another change's step is refused |
| Approval | only if the template [asks for it](#approval-by-somebody-else) |
| No template matches | the change goes ahead as it always has |
| Two match | the second is refused when it is applied, where that can be told. For an Application or a cluster it can't, since two selectors may overlap for a few only, and [the change is held](#which-applications-it-is-for). For a component, the platform's own goes before [the one its type came with](#whose-hook-it-is) |

The changes that can have one:

| Change | `attach` |
|---|---|
| A component moves to another type | `scope: Component`, `hook: {migrate: {from, to, leftovers}}`: [Component Migrations](#component-migrations) |
| A Tenant or a project is removed | `scope: Tenant` or `scope: Project`, `hook: {remove: {}}`: [Removing a Tenant or a Project](#removing-a-tenant-or-a-project) |
| A component leaves a cluster | `scope: Component`, `hook: {remove: {}}`: [Removing a component](#removing-a-component) |
| An Application is deleted | `scope: Application`, `hook: {remove: {}}`: [Removing an Application](#removing-an-application) |
| An addon is removed | `scope: Addon`, `hook: {remove: {addon}}`: [Removing an addon](#removing-an-addon) |
| An addon moves to a later version | `scope: Addon`, `hook: {upgrade: {addon, from, to}}`: [Upgrading an addon](#upgrading-an-addon) |
| A Tenant moves to a later version of its blueprint | `scope: Tenant`, `hook: {upgrade: {blueprint, from, to}}`: [Upgrading a Tenant](#upgrading-a-tenant) |
| A cluster is deleted, or leaves the hub | `scope: Cluster`, `hook: {remove: {}}`: [Removing a cluster](#removing-a-cluster) |
| A cluster moves to a later version of its blueprint | `scope: Cluster`, `hook: {upgrade: {blueprint, from, to}}`: [Upgrading a cluster](#upgrading-a-cluster) |

**What belongs here has to wait.** The setup and teardown of a component made of others belong to its composition (KEP-2.40), and reacting to something that has already happened, without holding it, is a trigger (KEP-2.39).

The field is `hook` and not `on`, because YAML as Kubernetes reads it takes a bare `on` for `true`: the key would arrive as `true` and the hook would be dropped.

The change and its Operation go through the same states, whatever the change is. "Time is up" is the template's `timeout` passing, where it says `onTimeout: Continue`:

```mermaid
stateDiagram-v2
    state "Asked for" as Asked
    state "Held" as Held
    state "Failed, still held" as Failed
    state "Let go" as Let
    [*] --> Asked: somebody makes the change
    Asked --> Let: no template matches
    Asked --> Held: Operation created
    Held --> Let: the change's own step runs, skip, or time is up
    Held --> Failed: a step before it fails
    Failed --> Held: restart
    Failed --> Let: skip, or time is up
    Let --> [*]: the change is made
```

### A hook that doesn't succeed

**The change stays held until somebody deals with it.** Restarting the Operation is the usual way out. There are two ways to go on without it:

| | Who decides | What happens |
|---|---|---|
| `vela op skip <name>` | somebody who holds `skip` on the template | the run is ended if it isn't over, and the change goes on |
| `hook.timeout` with `onTimeout: Continue` | the template's author, beforehand | the same, once the change has waited that long |

```yaml
attach:
  scope: Component
  hook:
    migrate: {from: cache/v1/redis, to: cache/v2/valkey, leftovers: Delete}
    timeout: 2h
    onTimeout: Continue               # Hold, the default, ends the run and leaves the change waiting
```

- **`skip` is a verb of its own, which nobody holds by default.** Whoever may restart a hook, or approve one, can't skip it. The `vela:operations:skip` role gives it for every template, and no other role gathers it.
- **A skip is on the record.** `status.skipped` says who and when, and the phase stays as it was: one that `Failed` still says so. A skipped Operation can't be restarted, since what waited for it has gone on.
- **Nothing is undone, and nothing is done in its place.** A run ended half way leaves what it did. What it had yet to do is up to whoever skipped it: a migration that would have removed an object the new type can't patch leaves it there, and the rollout fails on it until somebody does.
- **The timeout runs from when the Operation is created**, whatever it is waiting for, and a restart starts it again. One that fails early is given the rest of its time, so that somebody can still fix it.
- **`onTimeout: Continue` is refused beside `approval`**: whoever waits long enough would go on without it.
- A migration that is skipped still treats the old type's [leftovers](#a-handover-not-a-replacement) as its template says. One skipped before it had read its template keeps them.

Skipping names what won't be done:

![The skip dialog, listing the step that has not succeeded](./images/skip.png)

### Removing a Tenant or a Project

A Tenant that leaves takes its namespaces, its access and whatever its blueprint set up with it. The hook is where the platform gets its data out first, while all of that is still there:

```yaml
kind: OperationTemplate
metadata: {name: offboard, namespace: vela-system}
spec:
  attach: {scope: Tenant, hook: {remove: {}}}       # or scope: Project
  runAs: {serviceAccountName: offboarding}
  workflow:
    steps:
      - name: export
        type: export-namespaces
        properties: {namespaces: "$(context.removal.projects.map(p, p.namespace))"}
      - {name: remove, type: remove-target}         # KubeVela lets it go, and this waits until it has
      - {name: tell, type: notification, properties: {text: "$(context.tenant.name) has left"}}
```

```mermaid
sequenceDiagram
  participant P as Tenant admin
  participant C as Tenant controller
  participant O as Operation (vela-system)
  P->>C: delete Tenant acme
  Note over C: RemovalHeld: True. Everything stays as it is
  C->>O: create, with what is going
  O->>O: export
  O->>C: remove-target is running
  Note over C: RemovalHeld: False. Projects, planes, access and namespaces go
  C-->>O: gone
  O->>O: tell
```

**Held means untouched.** Until the Operation reaches `remove-target`, people keep their access, quotas and network policies stay, and nobody else can claim the namespaces. With `approval: {before: remove}` that is once somebody has approved it, not when the step comes up. Once let go it isn't held again, even where a later step fails, since some of it is already gone. `deletionPolicy` decides what happens to the namespaces, as it does without a hook.

The `RemovalHeld` condition on the Tenant or project says how it stands:

| Status | Reason | What it waits for |
|---|---|---|
| True | `WaitingForOthers` | a Tenant below it, or one of its projects, that is being removed by itself |
| True | `WaitingForOperation` | the Operation it names |
| True | `OperationFailed` | somebody to [restart](#restarting-a-failed-removal) or skip it. The condition gives the Operation's name and not what went wrong, since a Tenant's admins can read it |
| True | `RestartRefused` | the platform. Somebody asked for a restart and KubeVela couldn't do it, because a step isn't safe to run again for instance. The condition doesn't say why; the Operation's `attempts` do |
| True | `OperationRefused` | the platform to put something right, two templates for the same removal for instance. It is tried again by itself |
| False | `Released` | nothing: it is going |

What its admins see meanwhile:

![A Tenant being removed whose Operation failed, still working as before, with a Restart button](./images/tenant-removal-failed.png)

**A project that goes with its Tenant runs no hook of its own.** The Tenant's has them all in `context.removal`, and runs after the Tenants below it have gone. A project moved to another Tenant isn't removed, so it runs none either.

**The steps read what was there, not what is left.** KubeVela writes it into the Operation when the removal starts, so a step after `remove-target` can still read it:

| | Tenant | Project |
|---|---|---|
| `context.tenant` | its name, path and attributes | those of the Tenant it is in |
| `context.project` | empty | the project |
| `context.removal.namespace` | the namespace of its shared objects | the project's own |
| `context.removal.projects` | every project: name, namespace, attributes, environments and their clusters | the one |

There is no Application, so none of `context.output` and its like.

**It runs in `vela-system`, on the hub, as the account the template names.** The usual answer, the project's own identity, is part of what is going, so `runAs.serviceAccountName` is required. What `runAs.requires` lists is checked in the namespace of what is being removed. The Operation is named `remove-<name>-<hash>`, belongs to nothing, and is kept until somebody deletes it: it may be the only record that the Tenant existed.

**Deleting the Operation while it holds the removal starts it over**, with the template as it now is. If the template has gone by then the removal goes ahead without one. Deleting only the template lets nothing go: an Operation that has started still holds. It keeps the copy of the template it started with, so it can still be restarted, and skipping it, or [getting round it](#getting-round-it), still takes `skip` on that template. Deleting both does let it go, so who may delete Operations and templates in `vela-system` is the platform's to keep to itself.

| Who may | |
|---|---|
| set it off | whoever may delete the Tenant or project. They need nothing on the template |
| restart it once it has failed | the same, [through the Tenant or project](#restarting-a-failed-removal) |
| suspend or terminate it, or restart it with `force` | the same, if they may also write to Operations in `vela-system`. As a rule that's a hub admin |
| approve | who the template [says](#approval-by-somebody-else), but never [whoever deleted it](#who-removed-it) |
| skip | holders of `skip`, as for any hook. To be let delete a Tenant isn't to be let do it without the export |

#### Restarting a failed removal

The people who delete Tenants usually have no access to `vela-system`, and shouldn't be given it for this: whoever can write to an Operation is shown all of it, error included. **So a restart is asked of the thing being removed**, which they can already change:

```shell
vela tenant restart-removal acme
vela project restart-removal acme/api
```

```mermaid
sequenceDiagram
  participant P as Tenant admin
  participant A as Admission
  participant C as Tenant controller
  participant O as Operation (vela-system)
  P->>A: tenant.oam.dev/restart-removal: lee, on Tenant acme
  A->>A: is it lee? may lee delete acme? has its Operation failed?
  A->>C: admitted
  C->>O: restart from the step that failed, by lee
  C->>C: take the annotation off
```

- **Being able to change it isn't enough.** A project's admins may edit their Project and not delete it, so admission checks for `delete` as well.
- **It's on the record as theirs.** The annotation has to be the name the API server knows them by, and that is what goes in `by` on the [attempt](#attempts).
- **It never forces.** Where a restart needs `force`, KubeVela refuses, the reason becomes `RestartRefused`, and a hub admin takes it from there. The change stays held.
- The CLI, `kubectl annotate` and VelaUX all go this way, so none of them needs rights of its own.

The platform's own Tenant (KEP-2.36) is never held. If Operations is turned off, whatever is held goes as it would without a hook.

### Removing an addon

An addon's operator is often the only thing that can clean up after it. Take the addon away in one go and the operator goes with the rest: a custom resource whose finalizer it would have cleared is then stuck for good, and the addon with it. The hook runs while the operator is still up:

```yaml
kind: OperationTemplate
metadata: {name: drain-kafka, namespace: vela-system}
spec:
  attach: {scope: Addon, hook: {remove: {addon: kafka}}}    # which addon is required
  runAs: {serviceAccountName: kafka-drain}
  workflow:
    steps:
      - {name: drain, type: delete-and-wait, properties: {kind: Kafka}}   # the operator clears each one
      - {name: remove, type: remove-target}                               # now the addon goes
```

```mermaid
sequenceDiagram
    participant P as Whoever disables it
    participant C as Application controller
    participant O as Operation (vela-system)
    participant K as Kafka's operator
    P->>P: is anything using it? (--force skips this check)
    P->>C: delete Application addon-kafka
    Note over C: RemovalHeld: True. The operator stays up
    C->>O: create drain-kafka
    O->>K: delete each Kafka
    K-->>O: finalizers cleared, all gone
    O->>C: remove-target is running
    Note over C: RemovalHeld: False. The addon goes
    C-->>O: gone
```

It works as a [Tenant's](#removing-a-tenant-or-a-project) does: nothing goes before `remove-target`, one that was let go isn't held again, the template names its account, and the Operation is kept. What differs:

| | An addon |
|---|---|
| Where it is held | its Application, `addon-<name>` in `vela-system`, before KubeVela collects anything. The CLI, VelaUX, `kubectl`, GitOps and the `addon` component all remove an addon by deleting that, so none of them is a way round |
| Where it says so | `RemovalHeld` on the Application, with [those reasons](#removing-a-tenant-or-a-project) that apply, and `vela addon status`. The Application's phase is `deleting` meanwhile |
| What the steps read | `context.removal`: `addon`, `version`, `namespace`, and the `clusters` it has objects in. Its parameters are left out, as they may hold credentials |
| Who may restart it | whoever may delete that Application, with `vela op restart`. There is no `restart-removal`: somebody who manages addons works in `vela-system` already |

**In use comes first.** `vela addon disable` still refuses while something uses the addon, and so will the guard of KEP-2.34, so the hook never clears the data of an addon that is staying. `--force` skips those checks and not the hook: "I know it's in use" isn't "leave the data behind". Going on without the hook is `vela op skip`, as for any other.

**The platform or the addon may supply it.** One the addon ships is installed, and removed, with it. A second for the same addon is refused, whoever wrote it, and if both are there all the same, the removal is held until one is deleted. An addon's own has one limit: **a step that follows `remove-target` can't run as the addon's account.** The account went in that step, so a later one needs the platform's, or the run ends `Failed`, though the addon is gone. The addon's step definitions are fine there, as [the Operation keeps its own copy](#the-definitions-are-kept-too).

**KubeVela can't be uninstalled from under one.** `vela uninstall --force` removes every addon and then KubeVela, which would leave nothing to run a hook. So it stops, names the addons that have one, and says what to do: disable each first, or delete its template to go without it.

**Two things it doesn't cover:**

- An addon installed long ago under another Application name isn't recognised, and goes as it always has.
- A foreground delete (`kubectl delete --cascade=foreground`) has Kubernetes itself remove what the Application owns, which is the addon's definitions and its parameters Secret, without asking KubeVela. The rest is held.

### Removing a component

A cluster is taken out of `shop`'s topology, and the database it had there goes with it. Nobody deleted a database, and whoever made the change may not have thought of it as one. So the hook belongs to the component's type. Whoever writes `postgres` writes this once, and no Application author has to remember it:

```yaml
kind: OperationTemplate
metadata: {name: postgres-last-backup, namespace: vela-system}
spec:
  attach:
    scope: Component
    allowedComponentTypes: [postgres]               # required: one for every type would hold everything
    hook: {remove: {}}
  workflow:
    steps:
      - name: backup
        type: pg-dump
        if: $(context.componentParams.environment == "prod")   # the type's author decides what is worth one
      - {name: remove, type: remove-target}         # now it goes from this cluster
```

**It runs whenever a cluster is about to lose the component**, whatever the reason:

```mermaid
flowchart TD
    C1["its cluster is taken out of the topology"] --> L
    C2["it is taken out of the Application"] --> L
    C3["the Application is deleted"] --> L
    L{"Is there a hook<br/>for its type?"}
    L -->|no| G["it goes, as it always has"]
    L -->|yes| H["it is held in that cluster,<br/>and its Operation runs there"]
    H -->|"remove-target, or skip"| G
```

There is one Operation for each component in each cluster it leaves, as there is for a migration. A backup that fails in `eu-west` doesn't hold `us-east`:

```mermaid
sequenceDiagram
    actor D as Developer
    participant A as Application shop
    participant E as eu-west
    participant O as Operation remove-shop-db
    D->>A: take eu-west out of the topology
    A->>A: roll the change out everywhere else
    Note over A,E: db is held in eu-west. All else that was there goes
    A->>O: create, for db in eu-west
    O->>E: backup
    O->>A: remove-target is running
    A->>E: delete db
    A-->>O: gone
```

**Only what is leaving is held.** The rest of the change is out by then, and the Application is `running`. What `db` depends on, directly or through another component, waits with it, so that its Secret or its operator is still there for the backup. That is so whether the Application is changed or deleted.

| | |
|---|---|
| Where the Operation is | the Application's namespace. It doesn't belong to the Application, so it is still there to read after it |
| Who it runs as | the project, unless the template names an account |
| What the steps read | the component as it last was in that cluster: `context.output`, `context.componentParams` and so on, though it is no longer in the Application, and `context.removal`: `namespace`, `component` and `type`. KubeVela keeps the revision they come from for as long as the component is held. `context.output` can't be read after `remove-target` |
| Who may restart it | whoever may [operate on the Application](#may-the-invoker-act-on-the-target) |
| What it may not do | dispatch: it is for one component in one cluster |

**The Application says what is still there.** A component that has left the spec has no other place to say so. A failed one keeps a database running that no Application mentions, and it costs money, so the condition `ComponentRemovalHeld` and `status.leaving` stay until it is dealt with:

```yaml
status:
  phase: running
  leaving:
    - component: db
      type: postgres
      cluster: eu-west
      revision: shop-v7                   # what put it there, kept until it goes
      operation: remove-shop-db-3f9c1a2b7d
      state: Failed                       # Waiting | Failed | Refused
      message: "Operation shop/remove-shop-db-3f9c1a2b7d did not succeed: restart it, or skip it to go on without it"
```

`vela status` prints it. `vela dry-run` says it beforehand, for the Application as it would be: *component db (postgres) leaves cluster eu-west once OperationTemplate postgres-last-backup has run*. VelaUX says the same in its Deploy and Recycle dialogs:

![The Deploy dialog, saying that a database leaves two clusters once its last backup reaches the step that removes it](./images/component-leaving-before.png)

The page of an environment then has a card for each component that is held, with Restart for whoever may restart its Operation, and Skip for whoever [may skip](#a-hook-that-doesnt-succeed) it:

![A database still up in one cluster because its Operation failed, with Restart and Skip, the rest of the Application gone](./images/component-leaving-held.png)

**The change can be taken back.** Put `eu-west` back while `db` is held there, and its Operation is ended and `db` stays, never having been touched. Taking it out again later starts another.

#### A part that leaves a composition

A composition's parts are components too, so **a type's hook covers a part of that type as well.** Say a new version of `shop` has no `store`, or calls it `archive`. The old part is held where it is, and its Operation runs, before its own `#delete` does:

```mermaid
flowchart TD
    N["a new version of shop has no store"] --> Q{"Is there a hook<br/>for store's type?"}
    Q -->|no| D["store's #delete runs"]
    Q -->|yes| H["store is held.<br/>The rest of shop goes on"]
    H --> O["Operation: target shop,<br/>part shop/store"]
    O -->|"remove-target, or skip"| D
```

| | |
|---|---|
| The Operation | its target is the component, and `spec.removal.component.part` is the part's path, `shop/store` |
| What the steps read | the part's own `context.componentName`, `output` and the rest, as it last was |
| The rest of the composition | goes on as usual. New parts come up beside the one that is held |
| `status.leaving` | has a line for the part, with its `part` |
| The part is put back | its Operation is ended and it stays, as for a component |
| The whole component leaves, or its Application is deleted | the hooks of its parts run too, beside the component's own |
| The part changes type | that is a [migration](#a-part-inside-a-composition), which stands for the removal of the old one: no second Operation runs for it |

![An environment page saying that a part of a component is leaving a cluster, and stays there until its Operation lets it go](./images/part-leaving.png)

#### When it doesn't run

| Case | Why |
|---|---|
| The component stays in the cluster, but drops an object | the component isn't leaving. A database that turns off its replica is still there |
| Its type changes | a [migration](#component-migrations) covers that, or it [isn't allowed](#a-change-that-no-migration-covers). The migration has the old type's data to look after, and its `leftovers` |
| `vela delete --orphan`, a `garbage-collect` rule that keeps it, or an object another Application shares | nothing is deleted |
| The namespace is being deleted | Kubernetes lets no Operation be created there: see [below](#which-applications-it-is-for) |
| The cluster is detached | KubeVela lets go of what is there without deleting it. The [cluster has a hook of its own](#removing-a-cluster) |
| An Application in `vela-system` | it is the platform's own |

A cluster that can't be reached holds the component too, since its Operation can't run. Skipping is the way on.

**Placement moving it is one more way it leaves.** Where KubeVela picks the cluster (the Cluster KEP), a component it moves comes up in the new one first. Only then is the hook asked about the copy that is left, which stays until its Operation lets it go. A pool that is taking the old cluster away waits for that as well. If the new copy isn't up by the pool's `drainTimeout`, no Operation has been asked for, and the cluster goes without one.

#### Whose hook it is

A type's crate or addon may ship one, and the platform may want its own, with its own bucket or an [approval](#approval-by-somebody-else). **The platform's runs, and the shipped one doesn't.** KubeVela tells them apart by the labels it puts on what it installs. Two of the platform's for one type are refused when the second is applied, and so are two that were shipped.

### Removing an Application

The components of an Application look after their own data, [each with its type's hook](#removing-a-component). What no single type knows is about all of them: that somebody has to agree first, that one goes before another, that a person is told once it is over. That is the platform's to say, and this hook is where it does:

```yaml
kind: OperationTemplate
metadata: {name: decommission, namespace: vela-system}
spec:
  attach:
    scope: Application
    selector: {matchLabels: {tier: production}}     # which Applications, as for any template of this scope
    hook: {remove: {}}
  approval: {before: remove}
  workflow:
    steps:
      - {name: remove, type: remove-target}         # now the Application goes
      - {name: tell, type: notification, properties: {text: "$(context.appName) is gone"}}
```

```mermaid
sequenceDiagram
    actor D as Developer
    actor P as Approver
    participant A as Application shop
    participant O as Operation remove-shop
    participant C as Its components' Operations
    D->>A: delete
    Note over A: RemovalHeld: True. Everything keeps running
    A->>O: create, in the Application's namespace
    P->>O: approve
    O->>A: remove-target is running
    Note over A: RemovalHeld: False. KubeVela collects it
    A->>C: create, for each component whose type has a hook
    C-->>A: backed up, let go
    A-->>O: gone
    O->>O: tell. It stays as the record
```

**The Application's hook runs first, then its components'.** Theirs start once it reaches `remove-target`, and that step waits for all of them, so `tell` runs when everything has gone. Its `timeout` ends there: a slow backup is held to its own template's, not to this one's. A composition's own teardown (KEP-2.40) comes after the hook of its type: its `#delete` runs once `remove-target` is reached, and the parts it made stay until then too.

| | A component's hook | An Application's |
|---|---|---|
| Written by | whoever writes the type, or the platform | the platform |
| For | that type's data | an approval, an order across components, one message at the end |
| Runs | once for each component in each cluster it leaves | once, on the hub |
| When | whenever a cluster is about to lose it | only when the Application is deleted |

**Nothing goes until `remove-target`.** Its workloads keep running in every cluster, and once it is let go its own hook never holds it again. An Application that is being deleted can't be changed, and its drift isn't corrected, so a step may stop `web` without asking for that. Kubernetes has no way to take a delete back: the ways on are to finish, to restart or to [skip](#a-hook-that-doesnt-succeed). A hook that fails, or that nobody approves, therefore leaves `shop` running, and costing money, until somebody deals with it, and `hook.timeout` is there for a template that would rather not.

The Application's own page says so, and leads to the Operation:

![An Application being recycled whose Operation failed: everything it runs is still up, with a button to open the Operation](./images/application-removal-held.png)

Once the Application has gone, its Operation is still there to read among the project's.

It differs from the removal of a [Tenant](#removing-a-tenant-or-a-project) or an [addon](#removing-an-addon), because the namespace and its project are staying:

| | A Tenant, project or addon | An Application |
|---|---|---|
| Where the Operation is | `vela-system` | the Application's namespace, where its people can see it |
| Who it runs as | an account the template has to name | the project, unless the template names an account |
| Who may restart it | whoever may delete it | whoever may [operate on it](#may-the-invoker-act-on-the-target) |
| What the steps read | `context.removal`, and the tenant or project | `context.appName`, and `context.removal`: `namespace`, `components` (`name` and `type`) and `clusters`. No properties, as they may hold credentials |

The steps read the same before and after it has gone. The Operation doesn't belong to the Application, or Kubernetes would delete it too before `tell` had run, and it is kept until somebody deletes it.

**It is for the Application everywhere it is.** The Operation runs once, on the hub, and what it dispatches goes further than a dispatch step usually does:

| A dispatch step that doesn't say | In the removal of an Application | Anywhere else |
|---|---|---|
| `cluster` | every cluster the Application is in | the workflow's own |
| `onChildFailure` | every child has to succeed | `continue`: one is enough |

A hook that has every component stop taking orders first is one that dispatches. With the usual defaults it would stop those on the hub, or one of two, and then delete them all. A template that can live with that writes `onChildFailure: continue`. A dispatch step after `remove-target` is refused when the template is applied, as there is nothing left to dispatch to. Other steps there may still act in the clusters the Application was in, in its own namespace.

#### Which Applications it is for

| Case | What happens |
|---|---|
| No template matches | it is deleted as it always was, with no delay |
| One matches | it runs |
| Two match | it is held with `OperationRefused`, naming both, until the platform mends one. Two selectors can overlap for a few Applications only, which can't be told when a template is applied. Two that match everything can, and applying the second gets a warning |
| An addon's Application | the [addon's hook](#removing-an-addon), and no other |
| Any other Application in `vela-system` | never matched: it is the platform's own |
| `vela delete --orphan` | no hook. The workloads stay, so nothing is lost |
| Another Operation is still running on it | the removal waits for that to end. People can still start one while it is held, to mend something for instance, and it waits for that too |
| A [migration](#component-migrations) is half way | it is ended, since the rollout it belongs to never will be |

**One that goes with its namespace runs no hook.** Kubernetes lets nothing be created in a namespace that is being deleted, the Operation included, so holding the Application there would only hang the namespace:

```mermaid
flowchart TD
    D{"What is deleted?"}
    D -->|"the Application"| H["its hook runs"]
    D -->|"its namespace"| N["no hook, it just goes"]
    D -->|"its Tenant or project"| P{"deletionPolicy"}
    P -->|"Retain, the default"| K["the Application stays"]
    P -->|Delete| T["the Tenant's or project's hook<br/>runs, and not the Application's"]
```

The same goes for its components' hooks. So a platform that counts on a backup wants one in the [Tenant's or project's hook](#removing-a-tenant-or-a-project) as well.

#### Getting round it

An Application stays for its hook because of KubeVela's finalizer, and anybody who can edit the Application could take that off. It would go at once, leaving its workloads behind. **So while it is held, taking the finalizer off takes `skip` on the template**, which is what it comes to, or on each template that holds one of its components. The same goes for an addon's Application. `vela delete --force` works that way, so it stops and says what the removal waits for.

Somebody who takes the finalizer off before deleting it can still get past, if they delete it before KubeVela puts it back a moment later. Where the hook must hold against people who can edit the Application, keep `delete` from them.

### Upgrading an addon

Some upgrades need something done first, while the old version is still running: a backup, an export, custom resources moved to a schema the new operator can read. Afterwards is too late, and a page of upgrade notes is easy to miss. The hook does it, and nothing of the new version is there until it has:

```yaml
kind: OperationTemplate
metadata: {name: kafka-to-2, namespace: vela-system}
spec:
  attach:
    scope: Addon
    hook: {upgrade: {addon: kafka, from: "<2.0.0", to: ">=2.0.0"}}   # from and to may be left out
  runAs: {serviceAccountName: kafka-upgrade}
  workflow:
    steps:
      - {name: backup, type: backup-topics, properties: {before: $(context.upgrade.to)}}
      - {name: upgrade, type: upgrade-target}          # KubeVela rolls 2.x out, and this waits until it has
      - {name: check, type: check-topics}
```

```mermaid
sequenceDiagram
  participant P as whoever upgrades it
  participant C as Application controller
  participant O as Operation (vela-system)
  P->>C: vela addon upgrade kafka
  Note over C: UpgradeHeld: True. 1.x stays, definitions and all
  C->>O: create, with the versions
  O->>O: backup
  O->>C: upgrade-target is running
  Note over C: apply the 2.x definitions, roll 2.x out
  C-->>O: a revision of 2.x has finished
  O->>O: check
```

**`from` and `to` are ranges of versions**, as an addon's own `system` requirements are, and either may be left out for any version. Write them for the jump and not the step: somebody on 1.4 may go straight to 3.0, which `to: ">=2.0.0, <3.0.0"` would miss. A pre-release counts as coming before its release. Two templates whose ranges overlap are refused when the second is applied. Going back to an earlier version isn't an upgrade, and runs nothing.

**The version it comes from is the one that last finished rolling out**, not the one last asked for. So an upgrade on top of another that is still held, or that failed, starts from what is really there.

**Held means the old version, whole.** The addon's Application is neither rendered nor applied, so its workloads stay as they were, and its definitions do too. Those aren't in the Application: the CLI and VelaUX apply them beside it. Where a hook covers the upgrade they put them in a Secret instead, with the parameters the new version was given, `addon-<name>-staged-<digest>`, which the controller applies once the hook lets it go, with the access it applies the Application with, and then deletes. Somebody who can't list `OperationTemplate`s can't tell whether a hook covers it, so theirs always go that way, and are applied at once where none does. The Application names the Secret by its digest, so one that was changed is refused. Until then the addon keeps the parameters it is installed with, and its status says the version that is installed.

While it is held, the Application has the condition `UpgradeHeld`, with [those reasons](#removing-a-tenant-or-a-project) that apply. The condition goes once the upgrade does. `vela addon upgrade` says what it waits for and returns, and `vela addon status` shows it.

| | |
|---|---|
| Where it is held | the Application `addon-<name>` in `vela-system`, so the CLI, VelaUX and the `addon` component all wait |
| What the steps read | `context.upgrade`: `addon`, `from`, `to`, `namespace`, and the `clusters` it has objects in |
| The Operation | `upgrade-<addon>-<hash>` in `vela-system`. It belongs to the addon's Application, so it is kept for as long as the addon is |
| Who may set it off | whoever may upgrade the addon. They need nothing on the template |
| Once it fails | `vela op restart` or `vela op skip`, or go back to the version that is installed |
| Cancelling it | VelaUX puts the Application back as its last finished revision has it, so nothing is rolled out and the parameters are the ones it had. `vela addon upgrade --version` with the installed version does it from the CLI, and rolls that out again. An Operation that is still open is ended |
| Trying again after that | a new Operation, whatever became of the last one |
| Another version meanwhile | the open Operation is ended, and one for the new move starts if a template covers it |
| Removing the addon meanwhile | the same: the Operation is ended, and a hook for the removal runs if there is one |

![An addon still at its old version, with its Operation failed and the choice to open it or cancel the upgrade](./images/addon-upgrade-held.png)

**A failure after `upgrade-target` holds nothing.** The new version is there by then, so what is left is a failed Operation for somebody to look at. Restarting it from a step before `upgrade-target` while the rollout is still going holds the rest of the rollout until that step has passed again.

**The hook has to be there before the upgrade is.** It comes from the platform, or from the version that is installed. The new version can't bring the one that guards its own upgrade, since applying it would be the start of the upgrade. An addon author who needs one ships it in a release of the old line first, or gives platforms the template to apply. A template written while a rollout is already going doesn't stop it half way.

**What it doesn't cover:**

- **Definitions applied some other way.** Anything that applies the output of `vela addon enable --dry-run`, a GitOps tool for instance, applies the definitions itself, so only the Application is held. An `addon` component has everything in the Application, and is held whole.
- **A new version's own workflow steps.** A step type the addon's Application uses and the hub doesn't have is still installed ahead, marked pending. It replaces nothing.
- **An addon whose versions can't be compared**, with a hook there for it, is held and says why: KubeVela can't tell whether the hook applies.
- **Drift isn't corrected while it is held.** Nothing about the addon is applied, the old version included.
- **An addon with no finished revision left**, or installed under another Application name, is taken for a first install and goes as it always has.

### Upgrading a Tenant

A Tenant follows a blueprint (KEP-2.36), and unless it is pinned it takes a new version as soon as one is published. So publishing `standard-team` 1.3 moves every Tenant on it at once. With a hook, each stays on the version it has until its own Operation says go:

```yaml
kind: OperationTemplate
metadata: {name: standard-team-to-1-3, namespace: vela-system}
spec:
  attach:
    scope: Tenant
    hook: {upgrade: {blueprint: standard-team, from: "<1.3.0", to: ">=1.3.0"}}   # from and to may be left out
  runAs: {serviceAccountName: tenant-upgrade}
  workflow:
    steps:
      - name: backup
        type: backup-namespaces
        properties: {namespaces: "$(context.upgrade.projects.map(p, p.namespace))"}
      - {name: upgrade, type: upgrade-target}         # KubeVela sets 1.3 up for this Tenant, and this waits until it has
      - {name: check, type: check-team}
```

```mermaid
sequenceDiagram
  participant P as whoever publishes 1.3
  participant C as Tenant controller
  participant O as Operation (vela-system)
  P->>C: TenantBlueprint standard-team, version 1.3
  Note over C: Tenant acme: UpgradeHeld: True. It is kept on 1.2
  C->>O: create for acme, with the versions
  O->>O: backup
  O->>C: upgrade-target is running
  Note over C: set 1.3 up for acme
  C-->>O: acme is on 1.3, and ready
  O->>O: check
```

**Every Tenant has an Operation of its own, and they all start together.** One that fails holds only its own Tenant. The exception is a Tenant below another on the same blueprint: the one above goes first, and those below wait until its Operation is over. One that stays on another version is not waited for.

**Held means kept on the version it has, and not left alone.** Drift is still put right, and a project made meanwhile gets what 1.2 sets up. An addon that is held isn't corrected, because its Application is one thing that is applied or not. A Tenant's blueprint is worked out from a published revision, which is still there. A blueprint names exact versions of its planes, so those are held with it. If the revision it is on has been deleted, what it set up stays as it is and `BlueprintReady` says so, until the upgrade goes ahead.

The ranges work [as an addon's do](#upgrading-an-addon). `namespace` says where the blueprint is, where that isn't `vela-system`. While it is held the Tenant has the condition `UpgradeHeld`, with [those reasons](#removing-a-tenant-or-a-project) that apply, and `WaitingForOthers` is the Tenant above it.

| | |
|---|---|
| What the steps read | `context.upgrade`: `blueprint`, `from`, `to`, the `namespace` of its shared objects, its `projects` as [a removal has them](#removing-a-tenant-or-a-project), and all the `clusters` those are in. `context.tenant` is the Tenant |
| The Operation | `upgrade-<tenant>-<hash>` in `vela-system`. It belongs to the Tenant, so it is kept for as long as that is |
| Who sets it off | whoever publishes the version, or changes which one the Tenant follows. They need nothing on the template |
| Once it fails | restart it, skip it, or pin the Tenant to the version it is on |
| Who may restart it | whoever may change the Tenant, with `vela tenant restart-upgrade acme`. It is asked of the Tenant, [as a removal's is](#restarting-a-failed-removal), so they need no access to `vela-system` |
| A newer version meanwhile | before `upgrade-target`, the Operation is ended and one for the longer move starts. After it, that upgrade finishes first and the next one follows |
| Taken back meanwhile | the Operation is ended. Moving forward again later starts a new one |
| Deleting the Tenant meanwhile | the Operation is ended, and a hook for the removal starts once it has |

On the Tenant's page, its own admin can restart it:

![A Tenant still at the version it had, because its Operation failed, with Restart](./images/tenant-upgrade-held.png)

**What isn't held:** a Tenant's first blueprint, since there is nothing to move from; an earlier version; another blueprint altogether; and the platform's own Tenant.

**A failure after `upgrade-target` holds nothing**, and nothing is put back. The Tenant is on the new version by then. Pinning it to the old one takes it back, without an Operation.

### Removing a cluster

A cluster is deleted from the hub, and its audit log goes with it. Whether KubeVela destroys the cluster or only lets go of it, this is the last moment anything can be read from it through the hub:

```yaml
kind: OperationTemplate
metadata: {name: archive-before-leaving, namespace: vela-system}
spec:
  attach:
    scope: Cluster
    clusterSelector: {matchLabels: {env: prod}}     # which clusters. Left out, EVERY cluster on the hub
    hook: {remove: {}}
  runAs: {serviceAccountName: cluster-offboarding}  # required: a removal runs in no project
  workflow:
    steps:
      - {name: archive, type: export-audit-log, properties: {from: $(context.spokeCluster.name)}}
      - {name: remove, type: remove-target}         # now its planes go, where they are to, and it leaves the hub
```

**Give it a `clusterSelector`.** With none, the template holds the removal of every cluster on the hub, a short-lived one in a pool included, and one that is out of reach then waits for somebody to skip it.

**The hook is asked last.** A deletion can already wait: for another object that needs the cluster, or for the Applications and data on a cluster that is to be destroyed. If the hook went first, its archive could be weeks old by the time the rest was settled:

```mermaid
flowchart TD
    D["SpokeCluster is deleted"] --> R{"Still needed, or with<br/>something on it?"}
    R -->|yes| W1["waits, as it always has"]
    W1 --> R
    R -->|no| O[["its Operation"]]
    O -->|fails| W2["stays connected,<br/>planes and all"]
    W2 -->|restart| O
    W2 -->|skip| X
    O -->|remove-target| X["planes taken down where<br/>it is destroyed, then detached"]
```

![A cluster that has not been removed because its Operation failed, still connected and working. Its health says Degraded, since its deletion is blocked](./images/cluster-removal-held.png)

| | |
|---|---|
| What the steps read | `context.spokeCluster`, as it was, and `context.removal`: its `namespace`, and `destroyed`, whether the cluster itself is destroyed |
| The Operation | `remove-<cluster>-<hash>`, in the `SpokeCluster`'s namespace. It outlives the cluster |
| While it is held | the condition `RemovalHeld` on the `SpokeCluster`, and its health says what the deletion waits for. `vela cluster show` has it as `Deleting` |
| Who may restart it | whoever may delete the `SpokeCluster` |
| A cluster nobody can reach | its Operation starts, and a step that goes there fails. Restart it once the cluster is back, or skip it |
| A cluster KubeVela never reached | no hook: there is nothing in it to keep |
| Its namespace is being deleted | no hook, as Kubernetes lets no Operation be created there |
| Its upgrade was waiting | that Operation is ended |

- **A deletion can't be taken back.** Kubernetes has no way to. A failed archive leaves the cluster connected and working, but the only ways on are Restart and Skip, and a cloud goes on charging for it meanwhile.
- **Letting go of a cluster doesn't run its components' hooks**, since what runs there goes on running. A cluster that is destroyed is empty by then, so a backup of what was on it belongs in [its components' own hooks](#removing-a-component).
- **It needs vela-core.** The hook holds the `SpokeCluster` with a finalizer, `cluster.oam.dev/removal`, which is only there where a template is for that cluster. Such a cluster can't be detached while vela-core is down.
- **Taking that finalizer off is a skip.** While the removal is held it takes `skip` on the template, [as for an Application](#getting-round-it), and with the same gap: somebody who takes it off before deleting the cluster can get past, if they delete it before KubeVela puts it back. vela-core answers for this check and for no other change to a cluster, so the rest can still be edited while it is down.
- **Take the templates away before going back to an older KubeVela.** One without this hook doesn't know that finalizer, so a cluster that still has it never finishes being deleted. Delete the `OperationTemplate`s that hook a cluster's removal first, and KubeVela takes the finalizer off every cluster that isn't being deleted. After a downgrade it has to be taken off by hand:

  ```bash
  kubectl -n vela-system get spokecluster eu-1 -o jsonpath='{.metadata.finalizers}'
  kubectl -n vela-system edit spokecluster eu-1   # remove cluster.oam.dev/removal, and leave the others
  ```
- **A pool's own `beforeRemove` runs first**, and the hook after it. The platform's rule holds whatever a pool names. VelaUX shows each in turn on the pool's page, under the cluster that waits.

### Upgrading a cluster

A cluster is on a version of a `ClusterBlueprint`, and moving to the next one can replace its network or its storage driver. The hook runs in the cluster first:

```yaml
kind: OperationTemplate
metadata: {name: snapshot-before-2, namespace: vela-system}
spec:
  attach:
    scope: Cluster
    hook: {upgrade: {blueprint: base, from: "<2.0.0", to: ">=2.0.0"}}   # from and to may be left out
  runAs: {serviceAccountName: cluster-upgrade}
  workflow:
    steps:
      - {name: snapshot, type: snapshot-volumes}
      - {name: upgrade, type: upgrade-target}       # it moves, and this waits until every plane is healthy
      - {name: check, type: smoke-test, properties: {version: $(context.spokeCluster.blueprint.version)}}
```

The ranges work [as an addon's do](#upgrading-an-addon). `namespace` says where the blueprint is, where that isn't `vela-system`. The steps also read `context.upgrade`: `blueprint`, `from`, `to` and `namespace`.

**A cluster moves in one of two ways, and a failure differs between them:**

```mermaid
flowchart TD
    A["somebody pins it<br/>to a later version"] --> H1[["its Operation"]]
    B["a ClusterRollout<br/>gets to it"] --> P["its pool's own beforeUpdate"] --> H2[["its Operation"]]
    H1 -->|upgrade-target, or skip| M["it moves"]
    H2 -->|upgrade-target, or skip| M
    H1 -->|fails| S["held on the version it has:<br/>restart, skip, or pin it back"]
    H2 -->|fails| F["a failed cluster in that rollout,<br/>on the version it has"]
    F --> N["the next rollout<br/>starts a new Operation"]
```

Pinned by hand, it has the condition `UpgradeHeld` until it moves, and `vela cluster show` has it as `Upgrade`:

![A healthy cluster still at the version it had, because its Operation failed](./images/cluster-upgrade-held.png)

In a rollout, the rollout says it, and its own rules on failures decide what happens to the clusters after it. What a pool runs itself differs by when:

| It fails | The cluster in the rollout |
|---|---|
| the pool's `beforeUpdate` | `Waiting`, on the version it has, until somebody restarts or skips it. It doesn't count as a failure |
| the hook | failed, on the version it has |
| the pool's `afterUpdate` | failed, on the new version |

A pool's own Operations come from templates with no hook, of scope `None` or `Cluster`. With `Cluster`, the cluster is the target, and the steps read `context.spokeCluster`.

 The step's `timeout` starts once the Operation has let the cluster go, as snapshots take as long as they take.

| | |
|---|---|
| The Operation | `upgrade-<cluster>-<hash>`, in the `SpokeCluster`'s namespace |
| Who may restart it | whoever may change the `SpokeCluster`, or `operate` on the cluster |
| Another version meanwhile | the open Operation is ended, and one for the new move starts if a template covers it. One that is past `upgrade-target` finishes first |
| Pinned back meanwhile | the Operation is ended |
| The cluster isn't connected | it waits to be, before the Operation starts |

**What isn't held:** its first blueprint, an earlier version, another blueprint altogether, and a rollout putting clusters back after a failure. A pool whose template names another version doesn't move its clusters: it makes new ones and deletes the old, which get [their removal hook](#removing-a-cluster).

**A failure after `upgrade-target`** leaves the cluster on the new version and puts nothing back. The rollout counts it by the cluster's health, as it does any other.

## Operations a Crate Ships

The people who write a component type know how to back it up, so the operations belong in the same crate (KEP-2.13). Each line of a crate may have an `operations/` folder beside its `definitions/`:

```
ops-pg/
  v1/
    definitions/
      database.cue        # the component type ops-pg/v1/database
      dump.cue            # a step type, ops-pg/v1/dump
    operations/
      backup.yaml         # an OperationTemplate named backup
  v2/
    definitions/
      database.cue
      load.cue
    operations/
      from-v1.yaml        # moves a component from v1 to v2
```

Files are YAML or CUE, and one may hold several templates. The folder holds nothing but `OperationTemplate`s, two in a line may not share a name, and sub-folders aren't read (packaging warns about one). An `OperationTemplate` in `definitions/` or `auxiliary/` is refused, with a message saying where it goes. A line still needs at least one definition: operations alone don't make one.

### Naming

A crate's template is named as its component types are. `backup` in line `v1` of `ops-pg` is `ops-pg/v1/backup` wherever a template is named: `Operation.spec.template`, `dispatch-operations`, and the CLI.

```bash
vela op run ops-pg/v1/backup --app shop --component orders
```

The object in the cluster is `ops-pg-v1-backup`, again as for a definition. Grants name that object, since RBAC knows nothing of crates.

With the access model on (KEP-2.37), `vela:operations:module:ops-pg` covers everything the crate ships, and what a later version adds. A project's or a Tenant's `spec.operations` names it. Whether that is needed depends on the hub's `defaultOperations`:

| Hub | `defaultOperations` | A crate's operations, once it is installed |
|---|---|---|
| New install | `vela:operations:module:workflow` | nobody's until they are granted |
| Upgraded, with no `access-roles` Config yet | `vela:operations:all` | project members', each up to the impact their role allows |

### The order they install in

**Operations go in after the definitions**, because the webhook checks that a template's step types exist and that its author may use them. Were they in `auxiliary/`, which goes first, a crate's first install would wait on itself.

**A template goes in after any template it dispatches**, in the same line or another, for the same reason. Templates that dispatch each other in a circle are refused before anything is installed, with the circle spelled out: *operation s3/v1/one dispatches s3/v1/two, which dispatches s3/v1/one again, which would never end*.

**They are installed on the hub only**, whatever clusters the crate's definitions go to, because that is where Operations run. A placement annotation on one is ignored, with a warning.

```mermaid
flowchart LR
    AUX["auxiliary/"] --> DEF["definitions/<br/>component and step types"]
    DEF --> CH["operations/<br/>templates others dispatch"]
    CH --> PA["operations/<br/>templates that dispatch them"]
    PA -.->|"each is checked by the webhook:<br/>its steps and children must be there"| OK(["usable"])
```

A line that is kept because something still uses it keeps its operations. A KubeVela from before this feature doesn't read the folder, so the same crate installs there without them. With Operations turned off they are installed all the same, and nothing runs.

### A migration to a new line

The template for a [move between lines](#component-migrations) ships in the line being moved to, since that is the version that knows both:

```yaml
# ops-pg/v2/operations/from-v1.yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: from-v1
spec:
  attach:
    scope: Component
    hook:
      migrate: {from: ops-pg/v1/database, to: ops-pg/v2/database, leftovers: Delete}
  workflow:
    steps:
      - name: dump
        type: ops-pg/v1/dump
        properties:
          name: $(context.componentName)-moving
          rows: $(context.output.data.rows)
      - name: switch
        type: migrate-component
      - name: load
        type: ops-pg/v2/load
        properties:
          name: $(context.output.metadata.name)
          from: $(context.componentName)-moving
```

Its steps come from both lines, so the crate still ships `v1`. Upgrading the crate changes no component. One moves when somebody edits its type from `ops-pg/v1/database` to `ops-pg/v2/database`, and KubeVela runs this then.

### Upgrading or uninstalling the crate during a run

A run isn't affected. It has [its own copy](#the-definitions-are-kept-too) of the template and of the definitions its steps use, so an Operation that is suspended while the crate is upgraded, or uninstalled, still ends on what it began with. What it doesn't keep is anything else the crate installed: a step that needs the crate's account or its controller fails without it.

## Component Migrations

A component moves to another type with one edit: `type: object-store/v1/bucket` becomes `type: object-store/v2/bucket`, or `type: aws-storage/v1/bucket` becomes `type: gcp-storage/v1/bucket`. Without Operations that edit is a re-render: the new type's resources are applied and whatever only the old one had is collected. That is fine when v2 is v1 with a new field, data loss when an S3 bucket becomes a GCS bucket, and an outage when the new type wants the same object in a shape the old one can't be patched into.

**Whoever knows both types is the only person who knows how to get from one to the other.** For a new line of a crate that is the crate's author. Between crates it is whoever runs the platform and decided on the move. Either way it is the same encapsulation argument this KEP makes for day 2 procedures, and a migration is one: a declarative procedure, attached to the thing it acts on, and recorded when it runs. So it is an `OperationTemplate` attached to the change of type, and the platform runs it when a component makes that change.

Nothing else in this KEP depends on it. It compares the type a component names with [what it last had](#which-type-it-had), so it doesn't need KEP-2.20's lock. Where that lock is in place, it has to let through a change of type that a migration covers, and [a change that none covers](#a-change-that-no-migration-covers) is refused with or without it.

### Attaching to a change of type

A template names the type a component has and the one it moves to, each as an Application writes it:

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: bucket-aws-to-gcp
  namespace: vela-system
spec:
  attach:
    scope: Component
    hook:
      migrate:
        from: aws-storage/v1/bucket
        to: gcp-storage/v1/bucket
        leftovers: Delete             # or Keep: what only the old type had, once this succeeds

  runAs:
    serviceAccountName: bucket-migrator

  workflow:
    steps:
      - name: export
        type: s3-export               # the old type is live: context.output is the S3 bucket
        outputs:
          - name: archive
            valueFrom: output.archiveURI

      - name: migrate
        type: migrate-component       # applies the new type and waits for it to be healthy

      - name: import
        type: gcs-import              # the new type is live: context.output is the GCS bucket
        inputs:
          - from: archive
            parameterKey: source
```

`attach.hook` is what makes this a [hook](#hooks) rather than something a person runs. The same three fields cover every move:

| From | To |
|---|---|
| `object-store/v1/bucket` | `object-store/v2/bucket`: a new line of the same crate |
| `aws-storage/v1/bucket` | `gcp-storage/v1/bucket`: another crate |
| `aws-storage/v[1-2]/bucket` | `gcp-storage/v1/bucket`: from either of two lines |
| `webservice` | `apps/v1/web`: a definition of no crate, into one |

**The line in `from` may be a pattern** of `*`, `?` and `[ ]`, matched as a file name is. `v[1-2]` is `v1` and `v2`, and neither `v10` nor `v1beta1`. The steps can tell which it was from `context.migration.from`. A template that writes the type out goes before one whose pattern matches it, so a line that needs a procedure of its own can have it. Two patterns with a line in common are refused at admission.

Only the line may be a pattern, and only in `from`. `to` is written out, because the steps are written for what they move to. `v*` deserves care for the same reason: it also matches lines that don't exist yet, whose data nobody has seen, and for a move within one crate, newer lines than `to`. `v[1-2]` says what was tested.

`hook.migrate` replaces `allowedComponentTypes`, since it names the type itself, and the two are rejected together. A type is written without a version, and stands for all of them: a new revision of the same definition is not a migration. Every parameter needs a default, since nobody is there to give it.

The properties change along with the type, in the same edit. The new type's are checked as any component's are, and the steps read the new ones once `migrate-component` has run. The rest of this section says v1 and v2 for the old type and the new one, whichever crates they are from.

### One template, a migrate step

**Before and after are positions in one workflow, not two templates.** Steps ahead of `migrate-component` run against v1; steps after it run against v2. The backup location found before the migration reaches the restore after it through ordinary step `outputs` and `inputs`, with nothing to hand between two Operations.

It falls out of rules this KEP already has. Context is [rebuilt per step](#resolution-timing-by-root), so `context.output` is the S3 bucket while `export` runs and the GCS bucket while `import` runs, with no special casing. `context.migration` adds `{from, to, part}` for a step that wants to say which way it is going. `part` is for a [part of a composition](#a-part-inside-a-composition). Only a migration template can read it, and `from` is the type the component had, never the template's pattern.

Before the step everything the steps read of the Application, its properties and its revision included, is as the old revision has it. A restart from a step before `migrate-component` reads v1 again, and one from a step after it reads v2.

**It covers a change in place and a total move alike.** What differs is what the steps do, not how the platform treats them:

| | v2 takes over v1's objects | v2 is somewhere else |
|---|---|---|
| Before `migrate-component` | back up, reshape or remove what v2 can't patch | export the data |
| `migrate-component` | the same objects are updated | v2's objects are created beside v1's |
| After it | verify | import the data, verify it |
| Leftovers | none, or the few v2 dropped | all of v1's |

A one-sided migration is the same shape with nothing on one side: a template that only snapshots before the change ends with `migrate-component`, and one that only seeds the new line starts with it. A template with no `migrate-component` step is rejected at admission, since the migration would never happen.

### The sequence

```mermaid
sequenceDiagram
  participant U as App author
  participant A as Admission
  participant C as Application controller
  participant O as Migration Operation
  U->>A: type: gcp-storage/v1/bucket
  A->>A: may U use the new type?
  A-->>U: admitted
  C->>C: type changed, migration template found
  C->>O: rollout reaches the component: create, hands off
  O->>O: export (v1 live)
  O->>C: migrate-component
  C->>C: apply v2, wait healthy
  O->>O: import (v2 live)
  O-->>C: Succeeded
  C->>C: leftovers deleted or kept, drift corrected again
```

The component goes through these states in each cluster, where "it" is the `migrate-component` step. Drift isn't corrected between leaving one version and settling on the other. Putting the type back after the switch brings back v1's objects, not its data.

```mermaid
stateDiagram-v2
    state "On v1" as V1
    state "Migrating, v1 live" as M1
    state "Migrating, v2 live" as M2
    state "MigrationFailed" as MF
    state "On v2" as V2
    [*] --> V1
    V1 --> V2: no template
    V1 --> M1: Operation created
    M1 --> V1: type put back
    M1 --> M2: migrate-component
    M1 --> MF: a step fails
    M2 --> V2: succeeds
    M2 --> MF: it or a later step fails
    MF --> M1: restart from before it
    MF --> M2: restart from it, or later
    MF --> V1: type put back
```

1. The author changes the type string. Admission checks that they may use the v2 definition. That is the author's only gate.
2. The Application's rollout gets to the component in a cluster, sees that its type differs from the one it had there, and finds a migration template for it. It creates an `Operation` against that component in that cluster, owned by the Application, and **takes its hands off the component**: it doesn't apply v2, and it stops correcting drift on v1's objects. Until the rollout gets there v1 is reconciled as before.
3. The steps before `migrate-component` run with v1 live, and are free to change it.
4. `migrate-component` lets the Application's rollout apply v2, and waits for it to be healthy, exactly as `apply-component` waits today. The step says why while it isn't, or why v2 can't be applied.
5. The steps after it run with v2 live.
6. When the Operation succeeds the rollout goes on, and drift is corrected again, against v2 alone. v1's leftovers go or stay as the template says when the rollout finishes, which is when an Application collects anything.

With no migration template for the change, [it is refused](#a-change-that-no-migration-covers).

`spec.migration` on the Operation says what it is for. Only KubeVela writes it:

```yaml
kind: Operation
spec:
  target: { name: assets }              # the component
  clusters: [eu-west]
  migration:
    from: aws-storage/v1/bucket         # what it was, where the template has a pattern
    to: gcp-storage/v1/bucket
    revision: shop-v7                   # the ApplicationRevision that holds the old type
    changedBy: ann                      # who changed the type, and so can't approve this
    # part: shop/store                  # only for a part of a composition: which one
```

The Operation is kept until its Application goes, since it is the record that this move was made. One that succeeded can't be restarted.

### Which type it had

**It is the type in the Application's last revision that finished rolling out**, by when it finished, since going back to an earlier spec uses that spec's revision again. That counts only where the Application's ResourceTrackers have something of the component in that cluster, so a cluster it is new to has nothing to migrate.

A rollout that didn't finish may have applied the component too, so any after the last finished one are looked at as well:

| The edits | What happens |
|---|---|
| v1, then v2 | v1 to v2 |
| v1, then v2, and the properties edited half way | still v1 to v2, and the Operation already running goes on |
| v1, then v2, back to v1 half way | no migration: see [Failure](#failure) |
| v1, then v2, then v3 once the rollout had applied v2 | refused: it is half way between two types, so one of the two moves has to finish first |

Where a migration might be due and the old type can't be worked out, because its revision is gone, the component isn't applied and the Application says why. A hub that keeps no revisions (`--optimize-disable-application-revision`) could never tell, so migration templates are refused there at admission.

A type that an override policy gives a component in some clusters is not a change of the component's type, and starts no migration.

### A change that no migration covers

**A deployed component can't become another type unless a migration covers it.** It holds for every component, a composition or not: what the old type made is deleted or orphaned by such an edit, and nobody has said which is right. It is refused as it is saved:

```text
spec.components[0].type: Forbidden: a component can't change from object-store/v1/bucket to object-store/v2/bucket, as no migration covers it.
Put it back to object-store/v1/bucket, or have an OperationTemplate in vela-system with attach.hook.migrate from object-store/v1/bucket to object-store/v2/bucket
```

```mermaid
flowchart TD
    E["type changes"] --> S{"same definition?<br/>another version, or one<br/>that replaces it"}
    S -->|yes| OK["applied as any edit is"]
    S -->|no| D{"is anything<br/>of it deployed?"}
    D -->|no| OK
    D -->|yes| B{"back to what it was<br/>in the last rollout<br/>that finished?"}
    B -->|yes| OK
    B -->|no| M{"does a migration<br/>template cover it?"}
    M -->|yes| O["its Operation runs"]
    M -->|no| R["refused, naming both types"]
```

| The edit | |
|---|---|
| `bucket@v1` to `bucket@v2` | fine: another version of the same definition |
| a type to the definition that replaces it, or back | fine: it is the same definition |
| `object-store/v1/bucket` to `object-store/v2/bucket` | needs a migration: a new line may be incompatible |
| `webservice` to `worker` | needs a migration |
| back to `v1` once the move to `v2` is done | needs a migration of its own, from v2 to v1. The same goes for going back to an earlier revision of the Application |
| back to `v1` while the move is half way | fine: see [Failure](#failure) |

**Where a change is harmless, say so with a template whose only step is `migrate-component`.** It runs by itself, and is on record.

**The webhook refuses early, and the controller checks again before it applies anything.** The controller's check is the one that counts, since a template can go between the two, or the webhook be switched off. It leaves what is there alone and says the same in the component's status.

**It doesn't apply** with Operations switched off, or on a hub that keeps no revisions, where there are no migrations: a change of type is the re-render it always was. An addon's own Application is exempt too, since its components are the addon author's to change between releases, and an [addon has an upgrade hook](#hooks) for what that needs.

### A handover, not a replacement

**KubeVela makes no assumption about what the migration does to v1's objects.** It may move them, reshape them or remove them, so putting them back as v1 rendered them would undo the work half way through. From when the Operation starts until it succeeds, nothing of that component is reconciled in that cluster but what `migrate-component` applies. Every other component of the Application is corrected as usual whenever the Application itself would do so.

**What v2 applies is recorded for the new revision, and that record is what counts from then on.** v1's objects fall into three kinds:

| v1's object | What becomes of it |
|---|---|
| also rendered by v2 | updated in place, and never collected: the newer record holds it |
| removed by the migration | nothing: there is nothing left to collect |
| only v1's, and still there | `leftovers` decides: `Delete` collects it, `Keep` lets go of it and leaves it running |

```mermaid
flowchart LR
    subgraph V1["What v1 had"]
        A["Service assets"]
        B["ConfigMap exporter"]
        C["S3 Bucket"]
    end
    A -->|"v2 renders it too"| A2["updated in place, kept"]
    B -->|"the migration removed it"| B2["nothing left to do"]
    C -->|"only v1 had it"| Q{"leftovers"}
    Q -->|Delete| D["collected, once the<br/>whole Operation has succeeded"]
    Q -->|Keep| K["left running,<br/>no longer KubeVela's"]
```

**`leftovers` is required and has no default.** Deleting by default could lose data, and keeping by default would leave a bucket nobody knows about. Only the template's author knows which is right, so they say.

**`Delete` acts only once the whole Operation has succeeded**, not at `migrate-component`. An import that fails half way still has its source to retry from. The Application's `garbage-collect` policy still counts: what it says to keep is kept under `Delete` too.

**A composition that becomes another composition** (KEP-2.40) follows the same rule. What the old one made is recorded beside what the new one makes until the rollout finishes. With `Delete`, the old type's `#delete` runs then, for whatever the new type hasn't taken over. With `Keep`, it never runs. A `#delete` that fails is tried again, and the component's status says so. If the old type's definition has been removed by then, the status names it: putting it back lets the delete run. A preview of the change (`vela dry-run`) lists all of this beforehand, as deletes or as what is kept.

A composition may have a part that runs once at the hub for every cluster it is in. **That part goes with the last cluster to finish changing**, deleted or kept as `leftovers` says. If the new type asks for a part of the same name and type at the hub, it takes the old one over and nothing is deleted. If it asks for one of another type under that name, the old one stays until the last cluster has changed. The new one is made then, and the old one goes as `leftovers` says.

A part inside a composition that changes type is [migrated on its own](#a-part-inside-a-composition).

What `Keep` lets go of is nobody's from then on. It loses KubeVela's labels, and deleting the Application doesn't delete it.

**v2 is applied only while `migrate-component` runs.** An edit to its properties before that is what gets applied. One made while later steps run waits until the Operation is over, so that KubeVela doesn't change v2 under an import. After a failure it waits for a restart of the step, which applies the component as it is by then: that is how to fix a v2 that was given the wrong properties.

v1 and v2 may render an object of the same name. Where the old one can't be patched into the new one, an immutable field for instance, the migration removes it before `migrate-component`, having saved what it needs. The steps in between [still read the rest of v1](#context-surfaces).

The Application's rollout is running for as long as the migration is, and steps or components that depend on the migrated one wait for it.

### Failure

| Fails | Component | Operation | Way out |
|---|---|---|---|
| Before `migrate-component` | v1, as the migration left it; v2 not applied | `Failed`, retained | restart it, [skip it](#a-hook-that-doesnt-succeed), or revert the type string |
| At `migrate-component` (v2 unhealthy) | v2 applied, v1's leftovers still there | `Failed`, retained | restart from the step, or revert |
| After `migrate-component` | v2 applied, v1's leftovers still there | `Failed`, retained | restart from the failed step, or revert |

**Drift stays uncorrected after a failure too.** v1 may be half moved, and putting it back is a decision for a person.

**A fix to the template or its steps needs a new Operation.** A restart runs the [copies the Operation keeps](#the-template-is-snapshotted-not-referenced), faults included. Once the fix is installed, delete the failed Operation: the Application still asks for the move, so KubeVela starts another from what is installed now.

A restart checks first that the Application still asks for v2, and runs nothing if it doesn't.

There is no automatic rollback, for the reason [Partial failure](#partial-failure) gives: whether undoing is safe is a property of the procedure. The component's status on the Application says how it stands, `Migrating` while the Operation is under way and `MigrationFailed` once one ends without succeeding, and `vela status` shows it. It goes once the component has moved, or has gone back:

```yaml
status:
  services:
    - name: assets
      healthy: false
      message: "was not migrated from aws-storage/v1/bucket to gcp-storage/v1/bucket: Operation shop-assets-4c1f is Failed: ..."
      migration:
        state: MigrationFailed
        operation: shop-assets-4c1f
        from: aws-storage/v1/bucket
        to: gcp-storage/v1/bucket
```

![A failed migration, with Restart and Go Back to the Old Type](./images/migration-failed.png)

Reverting the type string to v1 terminates the Operation, waits for it to end so that the two don't get in each other's way, applies v1 again as it is rendered, and collects what only v2 had. Taking the component out of the Application ends its migration too, and so does a workflow that finishes without applying it. **It puts back v1's objects, not its data**: whatever the migration changed in a database or a bucket stays changed. A `v2` to `v1` migration doesn't run here, since the component never finished becoming v2. It is for going back once the move to v2 is done, and then runs like any other.

**A migration the Application has moved on from can't be restarted.** Once the component's type has gone back, or on to a third one, a restart is refused as it is asked for, saying which type the component is now, so the record of what ran stays as it was. Change the type again to migrate again.

### A part inside a composition

A composition's parts are components too, and a new version of it may have one as another type. Say `shop` had its `store` part as an `aws-bucket`, and its new version has a `gcp-bucket` under the same name. **The template that migrates a component from `aws-bucket` to `gcp-bucket` migrates the part as well.** It isn't told apart and nobody opts in: its steps read the part through the same `context` as they would a component of that type.

```mermaid
flowchart LR
    subgraph shop["shop, in eu-west"]
        direction TB
        DB["db<br/>aws-postgres"]
        ST["store<br/>aws-bucket to gcp-bucket"]
        PG["page<br/>reads store's address"]
    end
    OP["Operation<br/>target shop, part shop/store"] -->|"migrates"| ST
    DB -.->|"goes on as usual"| DB
    PG -.->|"reads the old store until<br/>the Operation has succeeded"| ST
```

What is different from a component:

| | |
|---|---|
| Who may edit the composition | nothing is asked of them that wasn't before. The webhook sees only the component, as its parts are known once its `#apply` has run |
| The Operation | its target is still the component, and `spec.migration.part` is the part's path, `shop/store`. `context.migration.part` has the same, and is `""` where a whole component is migrated |
| `context.componentName`, `output`, `status` | the part's own. Before `migrate-component` they are the old part's, and after it the new one's |
| The rest of the composition | is reconciled as usual, but for the parts that read the one being migrated. They stay as they are, and go on reading the old part, until the whole Operation has succeeded |
| Two parts at once | an Operation each, side by side. Where one reads the other, the second starts once the first is over |
| A part that runs once at the hub | one Operation, at the hub. Every cluster whose component asks for it waits for that one |
| The old part's leftovers | `Delete` runs its own `#delete`, when the rollout has finished. `Keep` lets go of it |
| The component | unhealthy until it is over, so its Application's rollout waits. `status.services` has a line for the part, with its `migration` |
| The type put back | as for a component: the old part is picked up where it was, and only what the new one made is deleted |
| Skip | the part becomes the new type at once, without the steps |
| The component is removed, or changes type itself, half way | the part's Operation is ended first |
| The Application is deleted half way | the Operation goes with it, and both the old part's `#delete` and the new one's run |

![A part whose migration failed: the component is unhealthy, and the card names the part and its Operation](./images/part-migration-failed.png)

**Whoever last changed the component can't approve it.** A part can change type because somebody edited the component, or because the platform published a new version of the composition. The Application's author may not know which. So the webhook keeps a second annotation, `app.oam.dev/component-changed-by`, which names whoever last changed each component in any way, and `spec.migration.changedBy` is taken from that. Where the Application takes new versions by itself (`app.oam.dev/autoUpdate`) and the component is as it was last rolled out, nobody in it led to the change, so nobody is named and anybody with approval rights may give it.

**Going back from a new version is the composition's to do.** The type isn't the author's to put back, so VelaUX doesn't offer them the old type. They restart or skip the Operation, or name the old version of the composition.

`vela dry-run` names it, and the template that does it, ahead of what is made and deleted:

```text
#   > shop.web.store["eu-west"] is migrated from aws-bucket to gcp-bucket first, by an Operation of bucket-to-gcp
#   + shop.web.store["eu-west"] (gcp-bucket)
#   - shop.web.store["eu-west"] (aws-bucket)
```

**Where no template covers the change, the part is held.** Applying the new type would leave the old bucket behind with nobody to delete it. So KubeVela keeps the part as the type it is. Its drift is corrected, and the parts that read its outputs still get them. The component is unhealthy until this is settled, and its status says why, as does a preview:

```text
store: can't change from aws-bucket to gcp-bucket, as what it made would be left behind: put the type back in the composition, give the new part another name, or have an OperationTemplate that migrates the one to the other
```

| The part | With a template | Without |
|---|---|---|
| `aws-bucket` to `gcp-bucket` | migrated | held |
| `aws-bucket@v1` to `aws-bucket@v2` | applied: another version of the same definition | the same |
| a type to the definition that replaces it, or back | applied: it is the same definition | the same |
| one that has made nothing yet | applied as the new type | the same |
| `store` removed, and `archive` added as a `gcp-bucket` | applied: `archive` is made, then the `aws-bucket`'s own `#delete` runs. Nothing is copied | the same |

With Operations switched off, or on a hub that keeps no revisions, no template can run and every such part is held. There, a component that becomes another composition is taken over in place, and its parts are held in the same way.

### A platform act, not an operator's

**The author asked for v2, not for a migration.** Consuming v2 is what the author is permitted or not; moving the data is something the platform must do to honour that, the same way it renders the new line's resources without asking the author whether they may create a GCS bucket. So none of the [invoker checks](#permissions) apply: there is no invoker. For the same reason restarting, suspending or terminating one takes `operate` on the Application and the cluster and nothing on the template: its template is granted to nobody, and whoever may change the type sets off as much. A migration runs unattended, whatever its steps do, unless its template asks for an [approval](#approval-by-somebody-else). Where it does, whoever changed the type can't be the one to give it, nor approve anything the migration [dispatches](#dispatched-children-inherit-the-grant).

**KubeVela records who that is when the edit is made.** The Application's mutating webhook keeps an annotation, `app.oam.dev/component-type-changed-by`, that names whoever last changed each component's type. Nothing else can write it, a policy included, and later edits by other people don't take a name off it. It stays on the Application: the objects it renders don't get a copy. Taking a component out and putting it back as another type counts as changing it. The rollout copies the name to the Operation. For a [part of a composition](#a-part-inside-a-composition) it is whoever last changed the component at all. Where a tool makes the edit, a GitOps controller for instance, the name on record is the tool's account: KubeVela can't see who merged the change, so the review there has to be the second pair of eyes.

That puts the weight on the template, and three rules keep it there:

- **The account is decided as for any template.** It is the project the component is in, or the one the template names, under the [`use` grant](#choosing-the-identity-per-template) checked against whoever applied the template.
- **Only templates in `vela-system`.** That is where the platform's administrators, and the crates and addons they install, put things. The [two-tier lookup](#templates-resolve-two-tier-identity-does-not) does not apply, so a namespace cannot shadow the platform's migration with its own, nor add one.
- **Only the Application controller creates them.** An `Operation` naming a migration template is admitted only from the application-controller's identity, and migration templates never appear in `vela op list` or `vela op run`. Offering a migration to a person would be actively wrong.

That is also the answer to [System-Invoked Operations](#system-invoked-operations): what differs is what the template attaches to, not what kind of thing it is, so `attach` has a `hook` and no `type` discriminator is needed.

### Across clusters

**Each cluster gets an Operation of its own, started when the rollout reaches the component there.** This is where a migration differs from an operation a person runs, which [fans out](#cluster-targeting) from one object. An Application often rolls out in stages: staging, an approval, then production. One Operation over every cluster would migrate production the moment the rollout got to staging.

| The rollout | Its migrations |
|---|---|
| staging, then an approval, then production | staging's runs; production's starts once the approval is given |
| two clusters at once | both run side by side, as two Operations |
| a cluster the same edit adds | none: v2 is applied, since nothing is there to migrate |
| a cluster the same edit drops | none: v1 is collected there, as for any dropped cluster |

```mermaid
sequenceDiagram
    participant R as The rollout of shop v8
    participant S as Migration in staging
    participant P as Migration in production
    R->>S: reaches staging: create
    S-->>R: Succeeded
    Note over R: waits for the rollout's own approval step
    R->>P: reaches production: create
    P-->>R: Succeeded
    R->>R: rollout finished: leftovers go or stay, in both
```

A failure in one cluster holds the rollout as a component that isn't healthy does, and says nothing about the others. Leftovers wait for the end of the rollout, which doesn't come until every migration in it has succeeded.

## Deferred

### Role-Based Dispatch

[Dispatch is explicit](#dispatch-is-explicit-and-that-has-a-cost): an application-scoped template names a component type and the template to run against it. The gap is that adding a component type means it is silently not covered.

The design that closes it has component authors declare what *role* an operation fulfils, so the application-level step dispatches by intent rather than by name:

```yaml
# on the OperationTemplate the aws-s3-bucket crate ships
spec:
  role: backup

# in an application-scoped template
- name: back-up-everything
  type: dispatch-operations
  properties:
    selector: {all: true}
    role: backup
    onMissing: Fail          # Skip | Report | Fail
```

"Back up this application" then means "run each component's own backup, whatever that is". A new component type is covered the day it is added, because it brought its backup with it.

It is deferred rather than rejected because it needs a role vocabulary agreed across the ecosystem, and every crate publishing templates has to adopt it before it is worth more than explicit dispatch. Explicit dispatch works today with no ecosystem ask, and the two compose: a step can name a template or a role, and role-based dispatch can arrive without changing anything already written.

### Invoker-Chosen Identity

An operator cannot currently choose the identity an operation runs under; the template and the platform decide between them. A `vela op run --as system:serviceaccount:ns:name` would let them, checked by the ordinary `impersonate` rule against the invoker, so they could only ever assume something they already hold.

It has real uses in both directions. An operator could *narrow* deliberately, running a risky procedure under a restricted account rather than the template's broader one. Or they could reach an account the template does not name, which is bounded by their own rights and therefore not an escalation.

Deferred because it changes who owns the decision. Identity is currently a property of the template and the platform, which is what makes [`OperationsRunAsInvoker`](#two-settings-not-one) and [`requireDirectGrant`](#requiring-a-direct-grant-instead) meaningful as floors: a template author and a platform administrator can reason about what an operation will run as. Letting the invoker override it means both of those need to say whether they permit it, which is a third dimension on an already three-dimensional model.

**Delegation chains are a separate idea, and a worse one.** The variant worth naming is a namespace holding an account that may in turn impersonate a central one, so a team reaches `vela-system:op-failover` through their own account rather than being granted it directly.

It solves nothing that is still open. Bounding a central account per team is already what `RoleBinding`s do: a namespace that grants `op-failover` nothing gives it nothing there, so the namespace administrator already decides both whether it acts and what it may do.

And it trades away the property this model is built on. With direct grants, *who can reach `op-failover`* is a query: list the subjects holding `impersonate` on it. With chains it is a graph traversal, and a binding added anywhere can open a path nobody reviewed. A permission model whose central claim is that granting a template is a weighable decision should not make the set of people holding that grant expensive to enumerate.

It is also not free mechanically. Impersonation does not chain within a request, so reaching an account through another means the controller authenticating as the first and requesting the second, with the API server checking the first's rights over it.

### System-Invoked Operations

Operations triggered by something other than a person. The first case, a migration when a component moves from one type to another, is a [component migration](#component-migrations), which answers both assumptions this section raised: there is no invoker because the platform performs it, and discovery never offers it. Other triggers (a schedule, an alert) are not designed here; each needs the same two answers.

## Status

The `Operation` CR is the durable record of the run.

```yaml
status:
  phase: Failed               # Pending | Running | Suspended | Succeeded | Failed | Cancelled
  message: "eu-central-1: AccessDenied: bucket policy"   # the line the CLI and VelaUX show
  conditions:
    - {type: Admitted,  status: "True"}
    - {type: LeaseHeld, status: "False"}   # released when the operation finished
    - {type: Ready,     status: "False"}
  startTime: "2026-08-04T02:00:00Z"
  completionTime: "2026-08-04T02:04:11Z"

  # the template as copied at creation, expressions intact
  template:
    name: s3-backup
    namespace: payments-prod  # the tier it resolved from
    generation: 7
    spec: {...}

  # the step and source definitions it started with, compressed: see The definitions are kept too
  definitions: {type: zstd, data: KLUv/QBY...}

  # fixed for the life of the Operation
  resolved:
    parameters:
      verify: true
      retentionDays: 30
    # which of the template's approval rules apply, by place, and the first cluster each matched in
    approval:
      rules:
        - {rule: 0, cluster: eu-west-1}

  # only while Pending behind another Operation: which one, and the cluster where it has the target
  waitsFor: null

  # only while the template's startDelay runs out: when the first step may start
  startsAt: null

  # unsafe steps being run at this moment, each as {cluster, step}: see Executing the workflow
  starting: []

  # a component migration only: how v2 stands for the migrate-component step that waits for it.
  # The Application's rollout writes it
  migration: {stepSession: x7vsmh9ucj, healthy: false, message: "waiting for the bucket"}

  # a hook only: who had the change go on without this, or no name where the template's timeout did
  skipped: null

  # what a person asks for, the one field of the status they may write
  request: {action: restart, cluster: eu-central-1, step: backup, force: true}

  # one entry per request answered: see Attempts
  attempts: []

  # one workflow execution per target cluster. Each carries the fields of the engine's
  # WorkflowRunStatus, plus the cluster it ran against and any
  # child Operations its steps dispatched.
  workflows:
    - cluster: eu-west-1
      status: succeeded
      finished: true
      contextBackend: {name: workflow-backup-payments-db-20260804-3f9c1e07ab-context, kind: ConfigMap}
      # the sources this cluster's workflow read, and never what they held
      sources:
        - name: backupArchive
          phase: Resolved
          resolvedAt: "2026-08-04T02:00:14Z"   # when a step first read it
          readBySteps: [notify-start, backup, verify]
      steps:
        - {name: backup,  type: s3-backup-job,    phase: succeeded, meta: {impact: Disruptive}}
        - {name: verify,  type: s3-verify-backup, phase: skipped, message: 'if: false'}
        - {name: record,  type: write-status,     phase: succeeded}
        - {name: cleanup, type: clean-jobs,       phase: succeeded, meta: {impact: Safe}}
      # dispatched by this workflow. `cluster` is the child's own target, which
      # may differ from the workflow that dispatched it: a failover run in one
      # region legitimately promotes a replica in another.
      children:
        - {name: backup-payments-db-20260804-pause-payments-db-eu-west-1, step: pause, template: pause-writes,
           component: payments-db, cluster: eu-west-1, phase: Succeeded}

    - cluster: eu-central-1
      status: failed
      message: "AccessDenied: bucket policy"
      steps: [...]
```

Who writes which part of it:

```mermaid
flowchart LR
    P(["A person<br/>CLI or VelaUX"]) -->|"asks"| REQ["request"]
    WH["Webhook"] -->|"checks it,<br/>and says who asked"| REQ
    REQ -->|"answered, then cleared"| CT["Operation controller"]
    CT --> ATT["attempts"]
    CT --> PH["phase, message, conditions"]
    CT --> FIX["template, definitions,<br/>resolved: once, at the start"]
    CT --> WF["workflows"]
    AC["Application controller"] -->|"a migration only"| MIG["migration"]
```

And how long the record lasts:

```mermaid
stateDiagram-v2
    state "Going, or waiting" as Going
    state "Over" as Over
    state "Kept" as Kept
    [*] --> Going
    Going --> Over: Succeeded, Failed or Cancelled
    Over --> Going: restart, which resets the clock
    Over --> Kept: no TTL, or it went wrong and onFailure is Retain
    Over --> [*]: TTL runs out
    Kept --> Going: restart
    Kept --> [*]: somebody deletes it
```

Every `Operation` has `workflows[]` with one or more entries, so a single-cluster backup is one entry rather than a different shape. `vela op status` collapses it for display when there is only one.

The list is named for what it holds. Each entry has a status, steps and children, which is a workflow execution; the cluster is one of its attributes. Naming it `clusters[]` would name the discriminator instead of the object, and would then have to explain why a cluster has steps.

`spec.retention` governs this record, not the resources the operation created. `ttlSecondsAfterFinished` deletes it that many seconds after it finishes, an integer in the same unit as a Job's; an `Operation` that sets none gets the cluster default, which `--default-operation-ttl-seconds` sets, and `0` keeps the record. (A Job's `0` deletes it at once. For a record of what was done, keeping it is the safer reading.) `onFailure` says what the TTL does to a run that ended `Failed` or `Cancelled`: `Retain`, the default, keeps it past the TTL so a failure is always available for diagnosis, and `Delete` lets the TTL collect it like any other. A suspended operation has not finished, so neither applies and it is never collected.

### Status fields in full

The example shows what a reader meets most. The rest:

| Field | What it holds |
|---|---|
| `firstStepTime` | when a step first ran. From then on the [role session](#permissions) the run started from no longer matters |
| `restarted` | [who the run is for now](#permissions), once somebody has restarted it: the user, their groups, the person and session behind a role, and when |
| `childTemplates[]` | the copies of the templates it can [dispatch](#composition-and-fan-out), 16 at most |
| `template.stepDefinitions[]`, `template.sourceDefinitions[]` | each definition's name, namespace and revision, and whether a step is `idempotent` |
| `resolved.runAs` | the account or person the steps act as |
| `approval` | while one is asked for, and after: `waitingFor[]` (cluster and step), `needed`, `since`, `expiresAt`, `approvals[]` (who and when), and `restartedBy`, who can't give one |
| `droppedAttempts` | how many `attempts` were left out, past the last 50 |
| `workflows[].namespace` | the target's namespace in that cluster |
| `workflows[].mode`, `suspend`, `suspendState`, `terminated`, `startTime`, `endTime`, `conditions` | the engine's own state |
| `workflows[].stepAttempts` | the history of steps a restart has yet to come to again |
| `workflows[].sourcesRefreshedAt` | when somebody last asked for its [sources to be read again](#parameters-are-reused-not-re-resolved) |
| `request.by`, `person`, `invoker`, `time` | who asked, written by the webhook |

`kubectl get op` (or `vop`) shows the template, target, clusters, phase and age. `opt` is short for `operationtemplate`.

## CLI

`vela operation` mirrors `vela workflow` (`references/cli/workflow.go`), which already provides `suspend`, `resume`, `terminate`, `restart`, `rollback`, `logs`, `debug` and `list`, with a `--step/-s` flag on the verbs that support step scoping.

It is aliased to **`vela op`**, following the convention the CLI already uses for its longer nouns (`vela components` is aliased `comp`, `vela config-template` is `ct`). Operations are typed most often during an incident, by someone who wants the shortest thing that works.

```
vela op run [template] [-a|--app <app> [-C|--component <comp>] | --cluster-target <cluster> | --pool <pool> | --shared <infrastructure>]
            [--clusters <names|selector>]
            [--set <name=value> ...] [--values params.yaml]
            [--ttl <duration>] [--on-failure Retain|Delete]
vela op list           [the target, as for run]
vela op history        [the target, as for run] [--status <phase>] [--started-by <who>] [-A] [-o json|yaml]
vela op status  <name> [--step <step>] [--cluster <c>] [-t, --tree]
vela op logs    <name> [--step <step>] [--cluster <c>] [-o default|raw|json]
vela op suspend <name> [--step <step>]
vela op resume  <name> [--step <step>]
vela op restart <name> [--cluster <c>] [--step <step>] [--only] [--failed-only] [--refresh-inputs]
                        [--force [-y|--yes]]
vela op terminate <name>
vela op approve <name>
vela op skip <name>                 # a hook only: let the change go on without it
vela op render  <template> [the flags of run]                          # dry run

vela tenant restart-removal <tenant>                # by whoever may delete it, without access to the Operation
vela project restart-removal <tenant>/<project>
vela tenant restart-upgrade <tenant>                # by whoever may change it, without access to the Operation
```

The target is named by flags, `-a|--app` and `-C|--component`, with the component's name alone, since `--app` already says which Application it belongs to. `--app` takes `-a` rather than `-A`, because `-A` means `--all-namespaces` across the vela CLI, as it does in kubectl.

**The flags follow the template's scope**: `-a` for an Application, `-a` with `-C` for a Component, `--cluster-target` for a Cluster, and none of them for `None`. `--cluster-target` is what an Operation is about, where `--clusters` is where one about something else runs. A mismatch is refused, saying which the template wants.

**What waits for a hook says so.** `vela cluster show` and `vela tenant show` have a row for an upgrade or a deletion that is held, with its Operation, and `vela cluster delete` names what runs first.

`--ttl` and `--on-failure` set `spec.retention`. `--ttl` takes a duration such as `24h` and writes seconds.

**Step scoping is a flag, not a sub-noun.** `vela operation status --step backup` rather than `vela operation step status`. This is not a preference: operators already know the `vela workflow --step` form, and a second convention for the same concept in an adjacent command is a papercut that never gets fixed.

`vela operation list` is [requirement 2](#what-this-requires) made concrete: it filters by what `attach` admits, so it answers *what can I do to this component* for someone who does not already know the answer. It is the command a consumer runs first, and the one VelaUX renders as a list of offered actions. Its output carries each template's description and its parameters, marking those that must be given, enough to choose between operations without opening any of them:

```
$ vela op list -a payments -C payments-db
NAME              DESCRIPTION                                  PARAMETERS
s3-backup         Back up bucket contents to the archive         bucket (required), retentionDays
promote-replica   Promote a read replica to primary            (none)
rotate-creds      Rotate the instance's generated credentials  notifyChannel
```

**It lists what the person asking may invoke**, not what their project may. The answer comes from `operationtemplates.vela.oam.dev`, a view beside those of KEP-2.38, which gives each template's name, home, description, `attach`, impact, parameters, and what a run waits for (`approval`, `startSuspended`, `startDelay`). Getting one template adds its parameters' OpenAPI schema and its steps: name, type, alias, impact, condition and dependencies, and which of them run at the same time (`parallel`, and `parallelPasses` for a loop), but not the properties they are given. It adds the template's `runAs` too, so that somebody whose run is refused for want of access can say exactly what to ask a platform admin for. That is what a form is drawn from. A plain access review can't give it, as it misses what the hub grants everybody by default. The view answers under every access mode, as admission does. A template of the namespace hides the one of the same name in `vela-system`, and migration templates are left out, since only KubeVela runs those. Where the view isn't served, the CLI reads the templates and asks the API server about each one.

**`run` waits until the run is over, or until it needs somebody.** It exits zero only when the run Succeeded. At an approval, or a suspension with no end of its own, it stops, says which command goes on with it, and exits non-zero, so a pipeline never takes a run that is waiting for one that is done. A `startDelay`, or a suspend step with a duration, is waited out.

```mermaid
flowchart TD
    R["vela op run"] --> AD{"admitted?"}
    AD -->|no| E1["prints why, exits non-zero"]
    AD -->|yes| W["follows the run"]
    W --> Q{"what happens?"}
    Q -->|Succeeded| E0["exits 0"]
    Q -->|"Failed or Cancelled"| E2["exits non-zero"]
    Q -->|"needs an approval,<br/>or a person to resume it"| E3["prints the command that<br/>goes on with it, exits non-zero"]
    Q -->|"a delay, or a timed suspend"| W
```

The same from VelaUX, which works out the plan before anything runs: what each step does, where the approval falls, and what can't be undone.

![The run form for a failover: clusters to pick, its steps with their impact, and the approval it waits for](./images/run-form-approval.png)

### Supplying parameters

Parameters come only through flags, the ones the rest of the CLI has: a repeatable `--set name=value`, or `--values` for a file, or `-` for stdin. `--param` and `-f` do the same. Values go through the same parser `vela addon enable` uses, `strvals.ParseInto` (`references/cli/addon.go`), which brings nested keys, list indices and type coercion without inventing anything. There are no positional parameters, so nothing on the line is a parameter unless a flag says so.

```
vela op run s3-backup -a payments -C payments-db --set retentionDays=90 --set verify=false
```

`--values` takes the same as YAML, for anything long enough that a shell line stops being readable, or for values a team wants to keep in version control rather than retype:

```
vela op run s3-backup -a payments -C payments-db --values dr-params.yaml
```

Values are checked against the template's schema at admission, not in the CLI. A wrong type or a missing required parameter is refused by the same check whether the `Operation` came from `vela op run`, `kubectl apply`, a CronJob or VelaUX, so there is one answer rather than one per entry point. The CLI's job is to render that error legibly and to have said what was needed beforehand, which is what the `PARAMETERS` column of `vela op list` is for.

`vela op render` takes the flags of `run` and prints the `Operation` as the API server would have stored it, without creating it. It goes through admission, so it is refused for whatever `run` would be.

### Generated names

An `Operation` made by `vela op run` or VelaUX is named `<template>-<target or op>-<yyyymmdd>-<4 hex>`, for example `s3-backup-payments-db-20260806-8f2a`, with `op` standing in where there is no target. A crate's template has its slashes turned to dashes there: `ops-pg-v1-backup-orders-20261227-7c7e`. One rule means a name says what ran, on what and when, wherever it was started from. Dispatched children follow [their own rule](#child-status-and-lifecycle), because theirs must come out the same every time.

### Running across clusters

An `Operation` runs [one workflow per target cluster](#cluster-targeting), so operating across clusters is one object, not many. `--clusters` maps straight onto `spec.clusters` and accepts either form:

| | |
|---|---|
| `--clusters eu-west-1,eu-central-1` | explicit names |
| `--clusters region=eu` | a label selector, resolved to names before the `Operation` is created |
| *(omitted)* | every cluster the target is dispatched to |

The two are told apart by the `=`, which a cluster name cannot contain. Parameters always sit behind `--set`, so a selector is never mistaken for one.

Someone who may not list the hub's clusters has the selector matched against those their project deploys to, from the `destinations` view.

**A project's members see only the cluster labels the platform shows them.** A label can say something about a cluster that a Tenant shouldn't know, such as whose it is, so none is shown until the platform lists its key in the `access-roles` Config:

```yaml
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: access-roles, namespace: vela-system}
spec:
  properties:
    visibleClusterLabels: [region]
```

A selector on any other label is refused, and asks for the clusters' names instead. To someone who can't see `customer`, `--clusters 'customer!=acme'` would otherwise match the very clusters it is meant to leave out.

Resolving a selector client-side is deliberate: the `Operation` always records the concrete list it targeted. Reading the record in six months tells you which clusters were operated on, rather than a selector that would resolve differently now.

```
$ vela op run s3-backup -a payments -C payments-db --clusters region=eu --set retentionDays=90
created operation s3-backup-payments-db-20260806-8f2a
  eu-west-1     pending
  eu-central-1  pending
skipped
  eu-north-1    component not dispatched there
```

A cluster matching the selector but not running the component is skipped and reported rather than treated as an error. The operator asked for "the EU clusters", and being told which of them were not applicable is more useful than a refusal. Naming a cluster explicitly that the component is not in is an error, because there the operator asserted something untrue rather than described a set. A selector that leaves no cluster at all is an error too, naming the selector, since an operation that ran nowhere should never report success.

On an Application's Operations page, what a run dispatched folds under it:

![An Application's Operations, with the children of two runs shown under them](./images/list-with-children.png)

### Seeing the whole thing at once

`vela op status <name> --tree` renders the operation, its workflows and its children as one tree. `--tree/-t` is the flag `vela status` already has, and `--cluster` narrows the tree to one cluster.

```
$ vela op status payments-backup-20260806-a3f9 --tree
payments-backup-20260806-a3f9                    Application/payments         Failed
├─ eu-west-1                                                                  Succeeded
│  ├─ notify-start         notification                                       succeeded
│  ├─ back-up-databases    dispatch-operations                     1/1        succeeded
│  │  └─ …-payments-db-eu-west-1                 Component/payments-db        Succeeded
│  └─ back-up-buckets      dispatch-operations                     1/1        succeeded
│     └─ …-payments-assets-eu-west-1             Component/payments-assets    Succeeded
└─ eu-central-1                                                               Failed
   ├─ notify-start         notification                                       succeeded
   ├─ back-up-databases    dispatch-operations                     1/1        succeeded
   │  └─ …-payments-db-eu-central-1              Component/payments-db        Succeeded
   └─ back-up-buckets      dispatch-operations                     0/1        failed
      └─ …-payments-assets-eu-central-1          Component/payments-assets    Failed
         AccessDenied: archive bucket policy
```

A child is shown as `…` and the component and cluster its name ends in, since the rest is the parent's name and the step's; one whose name had to be shortened is shown in full. A message has a line of its own, under what it is about, and a step's is left out where its children have said it all. Three levels, each of which is a real object or execution rather than a rendering conceit: the `Operation`, its per-cluster workflows, and the child `Operation`s its steps dispatched. Because a child is itself an `Operation`, the tree recurses, bounded by the same [depth cap](#child-status-and-lifecycle) that bounds dispatch.

**It renders from status, not from live objects.** A child that started others is the one thing read again, to draw what is under it, and is a leaf once it is gone. Children are [snapshotted when they reach a terminal phase](#child-status-and-lifecycle), so the tree still draws correctly after their own TTL has collected them. A post-mortem an hour later shows what happened rather than an increasingly empty tree, which is the failure mode a purely live view would have.

**One command answers "what is going on".** The flat `vela op status` output is better for a single-cluster operation and for scripting; the tree is what an operator wants when a composed operation has partly failed and they need to see where. Both read the same status, so neither can disagree with the other.

**A loop is one line, with a count, and the passes that need looking at.** A `forEach` over two hundred volumes would bury everything else, so the passes that succeeded or were skipped are left out, in the tree and in the flat output:

```
STEP          PHASE      MESSAGE
save          failed     2/3 succeeded
  save-data   failed     no space left on device
tell          skipped
```

While the loop is still going the count is only how many are done, since how many there will be isn't in the status yet. The sub-steps of a plain `step-group` are all shown.

**`--step` tells everything about one step**, in each cluster or in the one `--cluster` names: its type, when it started, every pass or sub-step, every child by its full name, and its earlier attempts. It takes a pass or a sub-step by name too.

### Logs

`vela op logs <name>` shows the logs of a step whose definition says where they are, with `util.#Log`: pods, by name or by label and in any cluster, or a URL. Of what KubeVela ships, `vela-cli` and `build-push-image` do. It works as `vela workflow logs` does, but ends once the step is over and what it logged has been shown.

A pod's logs are read in the cluster the step names, and followed until the command is interrupted.

| Asked | What happens |
|---|---|
| no `--step`, and one step has logs | It shows them |
| no `--step`, and several have | It names them |
| a loop or a group | The same, among its passes or sub-steps |
| a step that dispatched children | It names the children, whose logs are their own |
| an operation in several clusters | `--cluster` is needed |

**The logs are read as the person asking.** Reading a pod's logs takes `pods/log` where the pod is. A project's roles give that in its own namespaces and where it deploys to; being allowed to run one template doesn't. What a step prints through KubeVela itself (`util.#Log` with `data`) is in the controller's log, so only a platform admin can read it. A step meant to be followed by its users puts its logs in a pod.

### Restarting a single cluster

Because each cluster is its own workflow, failure and recovery are per cluster:

```
$ vela op status s3-backup-payments-db-20260806-8f2a
CLUSTER       PHASE      STEP     MESSAGE
eu-west-1     Succeeded  -        -
eu-central-1  Failed     backup   AccessDenied: bucket policy

$ vela op restart s3-backup-payments-db-20260806-8f2a --cluster eu-central-1
```

That re-runs one workflow and leaves the succeeded one alone, which is the behaviour that makes a multi-cluster operation recoverable rather than all-or-nothing. `--cluster` combines with `--step` to re-run a single step in a single cluster. Whoever asks needs `operate` on that cluster only.

**It waits until the whole run is over.** Restarting one cluster while another is still going would ask for a [new approval](#approval-by-somebody-else) and close the gate on a step the other is in the middle of.

**Restarting everything after a partial failure needs `--force`**, as it runs again what already succeeded somewhere. Naming the failed cluster needs it only for the usual reason, a step that isn't [`idempotent`](#idempotency-is-not-assumed).

## Re-execution

An `Operation` is a record of one execution, but not necessarily of one *attempt*. Re-running a step after fixing an external system is the normal recovery path for an operational runbook, and it needs to be first-class rather than a matter of deleting the CR and starting over.

### Attempts

Attempts are kept at two levels, because they answer two questions. The `Operation` records who did what to the run. Each step records how it went each time it ran, its result being the latest of several with the earlier ones retained:

```yaml
status:
  phase: Succeeded
  # what people did to the run
  attempts:
    - action: restart             # restart | resume | suspend | terminate | approve | skip
      by: niamh@acme.example      # stamped by the webhook
      startTime: "2026-08-04T03:10:00Z"
      endTime: "2026-08-04T03:14:20Z"
      cluster: eu-west-1          # left out for the whole run
      step: backup                # where it started from
  workflows:
    - cluster: eu-west-1
      status: succeeded
      steps:
        - name: backup
          type: s3-backup-job
          phase: succeeded
          # how the step went each time
          attempts:
            - {attemptNumber: 1, phase: failed,    startTime: "...", message: "AccessDenied: bucket policy"}
            - {attemptNumber: 2, phase: succeeded, startTime: "..."}   # who asked is in status.attempts
```

**A person asks through one field.** `vela op restart` and the rest write `status.request`, with the action, the cluster, the step, `force`, `failedOnly`, `only` and `refreshInputs`. The webhook refuses one the run's state doesn't allow, or from someone who may not invoke the template (for an approval, may not `approve` it), and refuses any other write to the status that isn't KubeVela's. The controller answers the request before it runs anything, clears it, and records it in `attempts[]`. One that no longer fits by then is recorded with `refused` and the reason.

```mermaid
sequenceDiagram
    participant P as niamh
    participant W as Webhook
    participant O as Operation
    participant C as Controller
    P->>W: status.request = restart, step backup
    W->>W: may niamh do this? does the run's state allow it?
    alt refused
        W-->>P: what is in the way, cause by cause
    else admitted
        W->>O: request stored, by niamh
        C->>O: does it still fit?
        C->>O: attempts gets an entry, request is cleared
        C->>C: only then runs anything
    end
```

**A refusal says what is in the way, one cause at a time.** The message is for reading, and `status.details.causes` in the API server's answer is for a client that wants to list the steps or word them its own way:

| `type` | `field` | Given when |
|---|---|---|
| `OperationSucceeded` | `status.workflows[<cluster>]` | A restart needs `force`, as the run has Succeeded there |
| `OperationStepNotRepeatable` | `status.workflows[<cluster>].steps[<step>]` | A restart needs `force`, as it runs this step again and nothing says that is safe |
| `OperationStepNotAlone` | `status.workflows[<cluster>].steps[<step>]` | `only` is refused, because of how this other step stands |
| `OperationLacksAccess` | `spec.template` | The account the template runs as may not do this, given as `<verb> <resource>`, which `runAs.requires` lists |

Someone who may not run the operation gets no causes, only that they may not. Where the template is one their Tenant may not see, the refusal names the Operation and leaves the template out.

The Operation's list holds the last 50, with `droppedAttempts` counting the rest. `by` comes from the request and a client cannot set it. Progress is meant to go out as Kubernetes Events too, which is [not built yet](#what-is-built). The API server's audit log stays the system of record.

Retaining failed attempts is the point. An operation that succeeded on the third try is a materially different fact from one that succeeded first time, and the record should say so.

### Parameters are reused, not re-resolved

Because parameters are evaluated once at creation, a re-run uses the values already recorded in `status.resolved` by default. A step re-executed an hour later writes to the same bucket, with the same prefix, as the step it replaces, which is the entire reason for fixing them.

This applies to `parameter` values and to the template snapshot. `context` resolves when the step runs ([Resolution timing](#resolution-timing-by-root)), so a re-run sees the world as it is now. That is usually why it is run again: something about the world was fixed.

A `source` sits between the two. The run [keeps what it read](#resolution-timing-by-root), so by default a restart from a step hands that step the same values as before.

| Restart | What its steps read from a source |
|---|---|
| from a step | What the run read before |
| of the whole workflow | Whatever KubeVela's shared cache holds, or the source itself once that has expired |
| either, with `--refresh-inputs` | The source itself |

**`--refresh-inputs` drops what the run kept, and does not believe the shared cache about anything it read before the request.** The next step to read a source runs its `SourceDefinition`, the run keeps the new value, and so does the cache, for everybody. No cache entry is deleted: `status.workflows[].sourcesRefreshedAt` holds the time, and an older entry counts as not there. So an old value never stands in when the source fails, whatever its `onStaleFailure` says.

### Idempotency is not assumed

Re-running `notify-start` is harmless. Re-running `promote-replica` promotes twice. The engine cannot tell these apart, so the step author declares it:

```yaml
# WorkflowStepDefinition
spec:
  idempotent: true      # safe to run again. Unset means it is not
```

**Only `idempotent: true` is safe.** A step that says nothing is treated as unsafe, so a forgotten declaration costs a confirmation and never a second promotion. The declaration decides two things: whether a re-run needs `--force`, and whether [KubeVela](#executing-the-workflow) may run the step again on its own, after a restart or an error. Every built-in step definition declares it explicitly, `true` or `false`, each backed by a test.

In CUE it goes under `attributes`, and in DefKit it is `Idempotent(true)` on the workflow step:

```go
defkit.NewWorkflowStep("notify-start").Idempotent(true)
```

A KubeVela release without Operations refuses a definition with the field, as with any other it does not know. An addon that has to install on such a release leaves it out, and its steps ask for `--force`.

Re-running any other step requires `--force` and an interactive confirmation naming the step. This is deliberately more friction than `vela workflow restart --step`, because an Application workflow step re-runs against a convergent desired state, whereas an operation step re-runs against whatever the world looks like now.

```mermaid
flowchart TD
    R["Restart asked for"] --> S{"Did the run succeed<br/>in a cluster it covers?"}
    S -->|yes| F["needs --force"]
    S -->|no| I{"Is every step it would run<br/>again idempotent: true?"}
    I -->|no| F
    I -->|yes| GO["runs"]
    F -->|given| GO
    F -->|"not given"| N["refused, naming the steps"]
```

### Scope of a re-run

| Invocation | Behaviour |
|---|---|
| `restart <name>` | Re-runs the whole workflow from the first step. |
| `restart <name> --step <s>` | Re-runs from `<s>` onward. Downstream steps re-execute. |
| `restart <name> --step <s> --only` | Re-runs `<s>` alone; every other step keeps its result. |
| `restart <name> --cluster <c>` | Re-runs one cluster's workflow, leaving the others as they are. |
| `restart <name> --failed-only` | Goes back to the first `dispatch-operations` step with a child that did not succeed, and restarts only those children, each in place with a new attempt. |

Any other restart of a `dispatch-operations` step restarts all its children in place. A child that would now be given other parameters is replaced, since a spec is immutable. `--force` is needed when a child would run something unsafe again, as if the parent ran it itself.

VelaUX asks the same questions, and wants a tick wherever the CLI wants `--force`:

![The restart dialog, warning that a step is not marked safe to run twice](./images/restart-from-a-step.png)

**`--only` is for a step that failed on something external while the steps after it went ahead**, or one whose effect was lost since. The rest of the record then describes a run that differs from what happened, so it is never the default. It is refused, with or without `--force`, where running one step would not be the whole story:

| Another step | Why not |
|---|---|
| has not finished | The workflow would go on into it |
| comes after it and failed | It would stay failed. Restart from the step instead |
| comes after it and was skipped because it failed | The run would be called Succeeded without it |

One skipped by its own `if`, or a failure before the step, is no obstacle. `--only` takes a step, and does not combine with `--failed-only`. A step that isn't idempotent still needs `--force`.

**One pass of a loop can be named like any other step.** A `forEach` step records each pass by its item's `key`, or by its number where it has none: `save-eu-west-1` or `save-0`, and `save-0-dump` for a sub-step of a looped group.

| Invocation | What runs again |
|---|---|
| `--step save` | The whole loop, with its list worked out again, and what comes after it |
| `--step save-1`, passes in order | That pass, the passes after it, and the steps after the loop |
| `--step save-1`, passes in parallel | That pass, and the steps after the loop |
| `--step save-1 --only` | That pass |

From a pass, the loop goes on with the list it had, so an item added since is not picked up. `--only` has the same rule as above: it is refused where later passes were skipped because this one failed, or where the loop was cut short. Whether `--force` is needed depends on the step the loop repeats, and for a looped group on each of its sub-steps.

**In a `DAG` workflow, what comes after a step is what depends on it**, whether through `dependsOn`, `inputs` or an expression that reads its output.

### Permitted states

| Phase | `suspend` | `resume` | `approve` | `terminate` | `restart` | `skip`, a hook only |
|---|---|---|---|---|---|---|
| `Pending` | no | no | no | yes | no | yes |
| `Running` | yes | where one cluster is suspended | where one cluster waits for it | yes | no | yes |
| `Suspended` | no | yes, but not past an approval | while one is waited for | yes | yes | yes |
| `Succeeded` | no | no | no | no | with `--force`, and never a hook | no |
| `Failed` | no | no | no | no | yes | yes |
| `Cancelled` | no | no | no | no | yes | yes |

One that was skipped can't be restarted, or skipped again. A single cluster of several is restarted only once the whole run is over.

**Requests are taken one at a time.** While one waits to be answered, another is refused, but for a terminate, which replaces whatever is waiting.

`Suspended` arises from the `suspend` step type, which gives an operation a human approval gate, a natural fit for failover, where the decision to promote is often a person's rather than a controller's. It also arises from an [approval](#approval-by-somebody-else), from a template whose runs [start later](#starting-later-suspended-or-after-a-delay), and from a [controller restart](#executing-the-workflow) that found an unsafe step half done.

**A run whose template was deleted before it started can only be deleted.** From its start a run has its own copy. Before that there is none, so there is nothing to say who may ask what of it, and every request is refused.

**Terminate is sticky.** Nothing replaces a terminate that is waiting: a resume made at the same moment or later is refused with a message saying so.

**A restart reopens the record.** It clears `completionTime` and resets the TTL clock, so a restarted operation is never collected mid-run. When each step finished before stays in the step's own attempts.

### What you may do with a run

**Looking at a run is not an attempt to change it.** A page that shows only the actions somebody may take has to know what the hub would say to each. Trying them with a dry run does no harm, but each no is a refusal in the hub's audit log. Somebody who leaves a waiting run open then looks like somebody who keeps trying to approve it, and a real attempt is lost among them.

So a client asks, and no is an ordinary answer. An [`OperationReview`](api.md#operationreview) says which actions whoever creates it may take on a run now, why not, and whether a restart takes `--force`. VelaUX asks with one for its buttons, and `vela op restart` before it asks anybody to confirm. Nothing is stored, and the answer lets nobody do anything: [the same code](implementation.md#asking-what-you-may-do) decides again when the request is really made, and refuses it then with a 403.

It can't say what an admission policy of the hub's own would make of a request. The action is offered, and refused in the policy's words.

KubeVela's API server answers it, and that is installed with Tenants. On a hub without them, on an older KubeVela, and while that server is down, clients go back to dry runs. **When looking for refused attempts in the audit log of such a hub, leave out requests with `dryRun=All` in their `requestURI`.** Checking a new run's form is a dry run everywhere, as it takes the whole of admission, so the same goes for those.

## Concurrency

**By default, at most one operation runs against a given target in a given cluster at a time, and the next one waits.** Two backups racing is untidy; a backup racing a failover is a corrupt restore. The unit is the target *in a cluster*, since the same component in two regions is two independent things.

**A template may opt out.** `spec.concurrency` is `Wait` unless the template says `Allow`, and an operation from an `Allow` template takes no lease and waits for none. The author decides, because only the author knows the procedure is safe beside others: a read-only report is, a restore is not. The default is the safe one, so two failovers never overlap because nobody thought of it.

Admission alone cannot enforce this. Two `Operation`s created at the same moment both pass a "is anything else running against this target" check, because admission is not serialised. Something atomic is required, and Kubernetes already provides it: creating an object with a specific name either succeeds or fails with `AlreadyExists`.

So there are two layers, doing different jobs:

**A `Lease` is the lock.** `coordination.k8s.io/v1`, named `op-<short hash>`, the hash covering the namespace, scope, target and cluster. Labels say what it is for: `operation.oam.dev/scope`, `application`, `component` and `cluster`, less any that doesn't apply or can't be a label's value. Hashing keeps long names within limits and stops two different targets ever joining up into one name. There is one lease per target per cluster, whatever the template. The controller acquires them all before the first step executes, in order of cluster name so two operations never each hold what the other waits for, and gives it up when the operation is over or deleted.

**The lease goes by its holder, not by the clock.** It names the `Operation` that has it, and it is held for as long as that `Operation` exists and isn't over. Leader election renews a lease because nobody can see whether the holder is still alive; here anybody can read the holder. An expiry would do harm as well: after KubeVela had been down for an hour, whichever operation was looked at first would take the target from a half-done failover. Nothing blocks a target for good either, since a terminated or deleted operation lets go. A *suspended* operation keeps its target, which is correct: a week-long failover gate should block a second failover of the same Application.

```mermaid
sequenceDiagram
    participant A as Operation A, a failover
    participant L as Lease for payments in eu-west
    participant B as Operation B, a backup
    A->>L: create
    L-->>A: held by A
    B->>L: create
    L-->>B: AlreadyExists: held by A
    Note over B: Pending, waitsFor: A
    Note over A: Suspended for a week. The lease stays A's
    A->>L: over: released
    B->>L: create
    L-->>B: held by B
    Note over B: Running
```

**Admission is the courtesy.** It lists non-terminal `Operation`s on the same target and admits with a warning naming the one already running, so whoever applied it knows straight away that it will wait. The lease is what makes it correct; admission is what makes it pleasant.

An `Operation` that cannot acquire its lease goes `Pending` with the holder named, rather than failing. Automation colliding with an incident should wait or be cancelled by a person, not disappear.

In VelaUX:

![A Pending Operation, naming the one that has its target](./images/waiting-behind-another.png)

### Lock granularity, and why it does not deadlock

| Scope | Locks |
|---|---|
| Component | the target component in the target cluster |
| Application | the Application, not the components underneath it |

If an Application-scoped operation took locks on the components it was about to dispatch to, it would hold exactly the locks its own children then need, and deadlock on its first step. Locking one level up keeps the hierarchy strict: such a parent never holds anything a child wants, and the children serialise against each other and against any directly-invoked component operation.

A Component-scoped operation may dispatch as well, and there a child could be after the very component its parent holds. Admission refuses a child whose target an operation anywhere above it has.

```mermaid
flowchart TB
    subgraph L1["Application level"]
        A["dr-failover holds<br/>payments in eu-west"]
    end
    subgraph L2["Component level"]
        C1["its child holds<br/>payments-db in eu-west"]
        C2["its child holds<br/>orders-db in eu-west"]
        X["a backup somebody runs on<br/>payments-db waits for the child"]
    end
    A --> C1
    A --> C2
    X -.->|waits| C1
```

The consequence is that two application-scoped operations on the same Application are mutually exclusive, which is what anyone would want, and a component-scoped backup can still run while an unrelated application-scoped operation is in flight, up until the moment that operation dispatches a child to the same component.

### Declaring what a template needs, without minting it

A template can state the access its steps require:

```yaml
spec:
  runAs:
    mode: Platform
    serviceAccountName: op-s3-backup
    requires:
      - {apiGroups: [""], resources: [secrets], verbs: [get], resourceNames: [payments-db-creds]}
      - {apiGroups: ["batch"], resources: [jobs], verbs: [create, get, list]}
```

This is worth having for three reasons that have nothing to do with creating anything. It makes the template self-describing, so a reviewer can see what a runbook will reach for without reading its steps. It lets admission check, when an `Operation` is created, that the account it would run as holds those permissions in that namespace, so a missing grant is refused by name at `kubectl apply` rather than as a `Forbidden` halfway through a failover. And it gives the platform administrator granting the template a concrete list to weigh, rather than a name.

The list comes to 100 single accesses at most, counting each group, resource, name and verb.

It also pairs with the [`use` check](#choosing-the-identity-per-template): that one establishes the author was granted the account, this one establishes the account can actually do the job. Together they answer both halves of "is this the right identity", and both fail at apply time rather than mid-run.

**Provisioning it is a component.** The account, its `Role` and its `RoleBinding`s are ordinary Kubernetes objects, so a platform can deliver them as an `Application` like anything else. KubeVela ships an `operation-permissions` `ComponentDefinition` that takes the same shape as `requires:`:

```yaml
components:
  - name: backup-permissions
    type: operation-permissions
    properties:
      serviceAccountName: op-backup
      namespaces: [payments-prod, orders-prod]
      rules:
        - {apiGroups: [""], resources: [secrets], verbs: [get]}
        - {apiGroups: ["batch"], resources: [jobs], verbs: [create, get, list]}
```

A service account has no permissions of its own. It is an identity, and what it may do in a namespace comes entirely from `RoleBinding`s in *that* namespace. So `op-backup` lives in `vela-system`, while the Jobs it creates and the Secrets it reads are in whichever namespace the target Component lives in:

```
vela-system                    payments-prod                  reporting-dev
└── ServiceAccount/op-backup   ├── Role/operation-op-backup   (nothing)
      identity only,           │     get secrets
      zero permissions         │     create jobs                op-backup can
                               └── RoleBinding                  do nothing here
                                     subject:
                                       vela-system/op-backup
```

That is what the `namespaces` parameter is: the namespaces this account is permitted to operate in, one `Role` and `RoleBinding` pair rendered into each. The alternative is a `ClusterRole` and `ClusterRoleBinding`, which would grant those powers in every namespace including ones that never wanted operations running in them. Listing them is the bounded version, and it is the same mechanism that made a `Local` mode unnecessary: a namespace that is not in the list refuses the operation.

The definition is unremarkable: a `ServiceAccount`, a `Role` and `RoleBinding` pair looped into each listed namespace, and the `use` grant. [Design 03](./design/03-permission-components.md) has all it takes, and its consumer-side sibling.

Applied in `vela-system`, it yields the account there, a `Role` and `RoleBinding` in every namespace it serves, and the `use` grant that lets a named group author templates naming it:

```yaml
kind: Application
metadata: {name: backup-permissions, namespace: vela-system}
spec:
  components:
    - name: op-backup
      type: operation-permissions
      properties:
        serviceAccountName: op-backup
        namespaces: [payments-prod, orders-prod]   # where it may operate
        rules:
          - {apiGroups: [""], resources: [secrets], verbs: [get]}
          - {apiGroups: ["batch"], resources: [jobs], verbs: [create, get, list]}
        templateAuthors:
          - {kind: Group, name: platform-engineers}
```

Three grants, one object: what the account may do, where it may do it, and who may point a template at it. Removing the Application removes all of it, which is the part a hand-rolled set of `RoleBinding`s across four namespaces tends not to get right.

**VelaUX makes the same Application from the Run form.** Where a run is refused because the template's account lacks access, somebody who may change Applications in `vela-system` can grant it there: VelaUX keeps one Application per account, and adds the namespace and whatever `requires` it lacks. It writes as that person, never with its own access. Anyone else gets the YAML to hand to an admin. Three things follow from the component having one list of rules:

- A rule added for one namespace counts in every other the account serves, so the form says which those are before anything is granted.
- Two templates that name one account share all of its access. Give them an account each where that is too much.
- VelaUX leaves alone an account or an Application it didn't make, or one a GitOps tool manages, and gives YAML for a separate `Role` and `RoleBinding`.

A template that names no account runs as the project, so what it lacks is a matter for the project's roles.

```mermaid
flowchart LR
    TA(["Template author"]) -->|use| SA["ServiceAccount"]
    OP(["Operator"]) -->|create| O["operations"]
    OP -->|invoke| T["OperationTemplate"]
    OP -->|operate| APP["Application"]
    OP -->|operate| VC["VirtualCluster"]
    AP(["Approver"]) -->|approve| T
    SK(["Whoever may go on<br/>without a hook"]) -->|skip| T
    CT["operation-controller"] -->|impersonate| SA
    SA -->|"Role per namespace"| W["what the steps touch"]
```

**Who needs which grant**, since five different subjects need different things and they are easy to conflate:

| Subject | Needs | Resource | For |
|---|---|---|---|
| template author | `use` | the `ServiceAccount` | naming it in `runAs`. Checked at template apply. Confers no API access |
| operator | `invoke` | the `OperationTemplate` | running it. The service account never appears in their RBAC |
| operator | `operate` | the target `Application` | acting on it, distinct from editing it |
| operator | `operate` | the clusters it runs in, as `virtualclusters` | running it there |
| operator | `create` | `operations` in the namespace | the coarse gate, an ordinary API write |
| approver | `approve` | the `OperationTemplate` | letting somebody else's Operation start, where the template asks for that |
| the service account | `Role` + `RoleBinding` per namespace | whatever the steps touch | what the operation actually does |
| the operation-controller | `impersonate` | `serviceaccounts` | assuming the account at run time. Already in the chart when `authentication.enabled` |

`invoke`, `operate` and `approve` are all asked in the namespace operated on, a template by its qualified name there.

Four of those are verbs Kubernetes does not define, and `create` is not. `create` on `operations` is a real API write and the API server enforces it, so it stays standard. `use`, `invoke`, `operate` and `approve` are authorization decisions that map to no request, so each gets its own verb and nothing else confers it.

The operator's four rows are the whole consumer-facing model: `invoke` on the procedure, `operate` on the thing it acts upon and on where it runs, and `create` where the record lands. Everything else is arranged beforehand by people they never have to talk to.

**Those are a component too**, as a sibling that grants rather than provisions:

```yaml
kind: Application
metadata: {name: payments-oncall, namespace: vela-system}
spec:
  components:
    - name: oncall
      type: operation-access
      properties:
        subjects: [{kind: Group, name: payments-oncall}]
        namespace: payments-prod              # where the Applications and Operations are
        templates:                            # invoke
          - {names: [s3-backup, restart-workload, dr-failover]}
        applications: [payments]              # operate
```

Which renders one `Role` and `RoleBinding` in `payments-prod`. `invoke` is asked in the namespace operated on, by the template's qualified name (`vela-system.s3-backup`), so nothing is written beside the template. `approves` grants approval the same way, and `clusters` limits where. It is refused outside `vela-system`, since a team could otherwise grant itself any template. Where [projects](#permissions) are in use their roles already say who may run what, and this is for a grant that fits none. [Design 03](./design/03-permission-components.md) has both components in full.

Two components, split by who owns them. `operation-permissions` is the platform administrator's, changes when a runbook needs a new API, and lives with the crate. `operation-access` follows the rota: it changes when someone joins it, and says nothing of what the account may touch. Rolling them into one would tie an on-call change to a re-review of what the service account may touch.

The pairing is the point: the template *declares* what it needs, the component *provisions* it, and the two are the same list. A crate can then ship its `ComponentDefinition`, the `OperationTemplate`s that go with it, and the permissions those templates require, as one reviewable unit. That completes the thesis rather than extending it, since today a template travels with its component and the RBAC that makes it work does not.

It is safest where KubeVela applies as the person or project: Kubernetes prevents a subject creating a `Role` granting more than it holds, which binds the *applier* only when the platform impersonates them. With `authentication.enabled` off, an Application applies with the controller's identity and that check does not bite. So `operation-permissions` itself refuses, outside `vela-system`, to give an account anything in another namespace, or the verbs that lead to more.

**The controller does not create the service account, and should not.** Generating one per operation, binding the declared rules to it, and tearing it down afterwards is the obvious next step and it inverts the security model. Kubernetes prevents privilege escalation through RBAC: a subject cannot create a Role granting permissions it does not itself hold, absent the `escalate` verb. So a controller that mints bindings from template declarations must hold the union of everything any template might ever declare, and anyone able to publish a template can then reach it.

That is strictly worse than what this KEP proposes, where the controller borrows an identity rather than being able to grant one. It would also need a policy bounding what a template may request, which is a subsystem in its own right, and it does not deliver the ephemerality it promises: a [suspended operation](#worked-example-dr-failover-with-a-human-gate) holds its account for as long as it waits, which may be a week.

Declaring requirements and verifying them keeps the useful half. The service account remains something a platform administrator creates deliberately, once, with a name the template refers to.

## Drift Correction During an Operation

An `Application` is convergent: it re-applies its desired state and corrects drift. An `Operation` deliberately changes that state. Left alone, the two fight, and the Application wins, because it reconciles forever and the operation finishes.

**This is not a problem for most operations, and that matters.** A backup creates a Job the Application does not own and calls an external API; nothing it does is drift. Suspending reconciliation for it would be pure cost, and worse than cost: a component that starts crash-looping mid-backup would not be repaired, because repair is exactly what was switched off.

It bites for the operations that mutate what the Application manages. Promoting a replica, scaling for a maintenance window, patching a CR in place: the operation succeeds, the Application state-keeps, and the change is reverted somewhere between immediately and the next resync. From the operator's side the operation reported success and nothing happened.

### Not automatic

Auto-suspending reconciliation while an operation runs is the tempting answer and the wrong one, for two reasons.

It is usually unnecessary, as above, and a default that is wrong most of the time trains people to ignore it.

And it removes self-healing at the moment risk is highest. An operation is a deliberate change to a running system; that is precisely when you want the platform still watching.

### Declared on the template, not stepped in the workflow

Where an operation needs drift left alone, the template says so:

```yaml
spec:
  attach:
    scope: Component
    allowedComponentTypes: [postgres]
  suspendTargetReconciliation: true    # default false
```

```mermaid
sequenceDiagram
    participant O as Operation, promote-replica
    participant A as Application controller
    participant D as The database
    Note over O: waits for approval. Drift is still corrected
    O->>O: write down that the first step starts
    O->>D: promote the replica
    A->>O: is anything of mine being worked on?
    Note over A,D: the database is left alone,<br/>the other components are not
    O->>O: over, or deleted half way
    A->>D: put back what the Application doesn't agree with
```

**It covers the target and nothing else.** An operation on one component leaves the rest of the Application corrected as always. One on the Application covers all of it.

**So a run whose steps touch more than one component is one on the Application.** Restoring a database is the usual case: `web` and `worker` are stopped, `db` is restored, and the two are started again. As an operation on `db`, the Application would start `web` and `worker` again in the middle of the restore:

| Target | `db` | `web` and `worker` |
|---|---|---|
| Component `db` | left alone | started again by the Application, during the restore |
| the Application | left alone | left alone |

There is no setting for how much to leave alone, because the target already says it.

| | Is drift in the target corrected? |
|---|---|
| Before the first step: waiting for an approval, a delay, a resume or another run | yes |
| From just before the first step in any cluster until the run is over in this one, a suspend or an approval half way included | no |
| In a cluster the run has yet to reach, once it has started in another | no |
| In a cluster the run has finished in | yes |
| Once it has `Succeeded`, `Failed`, been `Cancelled` or been deleted | yes, at once |
| After a restart | not from its first step on |

**Every cluster is left alone from the first step in any of them**, and not each from its own. A run reaches the next cluster moments after the first, or after hours where it takes [one at a time](#cluster-targeting), and doesn't wait there for the Application. A correction already on its way to that cluster would land on top of its first step.

A template with [`runOnce`](#running-once-for-the-whole-application) works for every cluster from the hub, so it covers the Application in all of them.

**The end puts things back.** Whatever the Application doesn't agree with by then is undone, after a failure as after a success. A step whose change is to last changes the Application too, or is one the Application has no opinion on, as a promoted replica often is.

**A deployment still goes ahead.** Somebody who changes the Application half way through a run means to, so its rollout applies the target like any other component. What is held is KubeVela re-applying what was deployed before: drift correction, and a refresh for a source or a policy whose value has changed.

**The Application says so while it lasts**, in a condition that goes when the run is over:

```yaml
status:
  conditions:
    - type: TargetReconciliationSuspended
      status: "True"
      reason: OperationRunning
      message: component db in eu-west-1 is left as it is until Operation promote-replica-x7k2 is over
```

VelaUX says it on the Application's page, and in the form before the run is started:

![An Application's page during a run on all of it: the whole application is left as it is in local and spoke until the Operation is over](./images/target-paused.png)

It is for scope `Component` or `Application`, and refused on a template of any other.

#### Why it is not a pair of steps

A `suspend-reconciliation` / `resume-reconciliation` step pair would be more flexible and is the wrong shape, because it can leak. If the workflow dies between the two, or the controller restarts, or a step panics, reconciliation stays off with nothing left running to turn it back on. `if: always` narrows that window without closing it.

Declaring it on the template leaves nothing to turn back on. No mark is put on the Application: each time it is about to correct drift it reads which Operations have a step under way on it, past its cache, and leaves what they work on. An `Operation` that is over, or gone, holds nothing. Where they can't be read, nothing is corrected until they can.

## Deletion

Deleting an `Operation` deletes what it created *as records*, and does not undo what it did.

**A finalizer orders the teardown.** `operation.oam.dev/finalizer` on the `Operation` holds deletion until, in order: running workflows are terminated, child `Operation`s are deleted and confirmed gone, and the lease is released. An Application that [left the target alone](#drift-correction-during-an-operation) corrects it again from when the run ends. Children have the same finalizer, so a tree tears down depth-first without the parent's record vanishing while its children are still running.

```mermaid
flowchart LR
    D["kubectl delete operation"] --> T["stop running<br/>workflows"] --> C["delete children,<br/>wait until they're gone"] --> L["release<br/>the lease"] --> G(["the record goes"])
    G -.- E["what the steps did stays"]
```

Owner references alone would not be enough. They give cascade deletion, but in the default background propagation the parent disappears immediately and the children are collected whenever the garbage collector gets to them. For an operation that is mid-promotion, "the record is gone but the work is still happening" is the worst available state.

**Deletion is not rollback.** Resources a step created are [untracked](#resource-ownership-and-cleanup), so they persist. Deleting a failover does not fail back, and deleting a restore does not un-restore. This is the same property that makes an operation's effects durable, seen from the other side, and it belongs in author-facing documentation because "delete the Operation" is exactly what someone will try when a run goes wrong.

**It works with Operations turned off.** KubeVela then still ends, cleans up and lets go of an `Operation` that is being deleted, and does nothing else with any of them. Otherwise the finalizer would hold the `Operation`, and the namespace it is in, until somebody turned the feature back on.

**A KubeVela from before Operations can't let go of one.** Nothing in it knows the finalizer, so delete every `Operation` before a downgrade. One that is left has to have `operation.oam.dev/finalizer` taken off by hand before it, or its namespace, can go.

**The record outlives its target.** An `Operation` references its Application, it is not owned by it, so deleting the Application does not delete the history of what was done to it. An operation whose target is deleted mid-run has its workflow in each cluster ended with the reason `TargetDeleted`, and ends `Failed`, rather than failing obscurely on a context it can no longer build, and `onFailure` decides how long it is kept. A `Suspended` operation watches its target too and ends the same way.

## Status Writeback

`write-status` is a step that records something about the operation's target on its Application, where people already look: when a component was last backed up, how the last restore went, when a credential was rotated. No custom controller is needed.

```yaml
- name: record
  type: write-status
  properties:
    patch:
      lastBackup:
        status: success
        time: '$(context.startTime)'
        operation: '$(context.operationName)'
```

```yaml
# the Application
status:
  operationStatus:
    - component: payments-db         # empty for an Application-scoped operation
      cluster: eu-west-1             # empty for a run-once one
      operation: s3-backup-payments-db-20260806-8f2a
      time: "2026-08-06T02:04:11Z"
      values:
        lastBackup: {status: success, time: "2026-08-06T02:00:00Z", operation: s3-backup-payments-db-20260806-8f2a}
```

**It is a list, with an entry for each component in each cluster.** One backup runs in two clusters at once, and a single object would leave whichever finished last. `patch` is merged into the entry's `values` as a JSON merge patch: a field set to `null` goes, a list replaces the one before it, and what other operations recorded stays. `operation` and `time` say who wrote it last, and when.

**The target is implicit.** `write-status` always writes to the operation's target, in the cluster the step runs in. An explicit parameter would let an operation write status onto an object it has no relationship with. An operation with [no target](#scope-none-the-unattached-case) has nowhere to write, and the step fails and says so.

**KubeVela writes it, not the [`runAs`](#choosing-the-identity-per-template) account.** This is the one step where that is so for every template. Kubernetes has no permission for one field of a status, so an account that could write this could write all of the Application's status, its workflow included. As the step has no say in where it writes, there is nothing more for it to be lent.

**The Application keeps it.** The Application controller never writes `operationStatus`, isn't woken by a change to it, and takes it as it finds it when the two write at once, so recording a backup cannot cost a running workflow the record of a step it ran. A rollback keeps it too: the backup was still taken. All of an Application's entries may take 64 KiB between them, since a status too large to store would stop its controller, and a step that would go past that fails. Anybody who can read the Application can read what is recorded, so it is no place for a credential.

## WorkflowStepDefinition Scope

Restricting which steps may run in an Operation versus an Application uses the `scope` label that step definitions already carry. No new API field is required.

**What exists today.** A definition's CUE `labels:` block is written to the CR's `metadata.labels` by `vela def` (`pkg/definition/definition.go`, `case "labels"`, `SetLabels`) and read back on round-trip. So this:

```cue
// vela-templates/definitions/internal/workflowstep/apply-component.cue
labels: {
  "scope": "Application"
}
```

is present on the object, queryable, and stable across `vela def get` / `apply`. Eight of the built-in step definitions declare it. Definition lookup by label is also already a pattern in the same file (`client.MatchingLabels`), so scope can be resolved with a server-side selector rather than by fetching and filtering.

**What is missing is enforcement, not data.** Nothing in the controller reads the label today, the only Go reference that touches it is `references/cli/dryrun.go`, which sets it. It is currently descriptive metadata for tooling.

Enforcement belongs at admission, where the cost of being wrong is a rejected apply rather than a runbook that fails halfway. An `Application` or `OperationTemplate` whose workflow names a step the scope excludes is refused, in the same webhook that already checks the definitions an Application references.

The step generator is the backstop. `GenerateRunners` loads templates through a `TemplateLoader`, the single point every step passes through, so anything that reaches execution without having been admitted still fails to load with a named error rather than running where it does not belong. **The Operation's side of this is built and the Application's [is not yet](#what-is-built).** Between them, this keeps `write-status` and `application-workflow` out of application delivery workflows and `apply-component` out of Operations.

**Multi-scope needs one key per scope.** A label value holds a single token, Kubernetes label values are alphanumeric plus `-_.`, so a delimited list is not available, and plenty of steps (`notification`, `request`, `suspend`, `read-object`) are legitimately valid everywhere. The shape that stays in labels and stays selectable is one key per permitted context:

```cue
labels: {
  "scope.oam.dev/application": "true"
  "scope.oam.dev/operation":   "true"
}
```

with the legacy bare `scope: X` read as `scope.oam.dev/<x>: "true"`, so the eight existing definitions keep their meaning unchanged.

**Absence stays permissive.** The 24 built-ins that declare no scope remain unrestricted. Tightening that default is a breaking change this KEP does not make, but it is worth deciding early, because "unset means anywhere" is far harder to reverse once definition authors outside the repo rely on it.

## Permissions

Three separate questions, answered with existing mechanisms rather than new ones. The first two are both checked at admission and both must pass. A fourth, who else has to agree, applies only where the [template asks it](#approval-by-somebody-else).

**The webhook fails closed.** Its `failurePolicy` is `Fail`, and the chart refuses to install with Operations on and `Ignore` set, so no `Operation` is ever admitted unchecked. The checks here also run whether or not [`AuthenticateOperation`](#two-settings-not-one) is on: that setting decides who executes, not who may ask.

**The controller checks that it did.** An `Operation` with no invoker or no clusters never went through the webhook, one made while the webhook's configuration was missing for instance, and ends `Failed` with nothing run.

**The webhook says who asked.** It stamps `spec.invoker` from the request on create, and `by` on every [attempt](#attempts), and refuses either from a client. A child copies its parent's `invoker`, or whoever restarted the parent where somebody has.

**An `Operation` started from a role needs its session until it starts.** Somebody who has assumed a role (KEP-2.37) asks as the role's ServiceAccount, which every holder shares and which outlives their session. So the webhook also records the person behind it (`invoker.person`) and the ID of the credential they used (`invoker.credential`), and the controller looks at that session until a step has run:

| The session ends | The `Operation` |
|---|---|
| before its first step, whatever it waits for: an approval, its `startDelay`, a resume, or another Operation on the target | ends `Cancelled`, saying whose session ended and to start a new one. A newer session of the same role doesn't rescue it |
| after a step has run (`status.firstStepTime`), even if it then waits for an approval | goes on to its end, and so do its children |

```mermaid
flowchart TD
    A["ann assumes the role dba,<br/>and starts a failover"] --> W["it waits: for approval, a delay,<br/>a resume or another Operation"]
    W --> Q{"is ann's session still open<br/>when the first step is due?"}
    Q -->|yes| R["runs, to its end,<br/>whatever the session does now"]
    Q -->|no| C["Cancelled: ann's session ended,<br/>start a new one"]
    Q -->|"can't tell just now"| W
```

Where the sessions can't be read just then, it waits: it is neither run nor refused.

**A restart runs for whoever makes it.** Ann starts a failover and it fails overnight; Bob restarts it in the morning. From then on it is Bob's run: with `runAs.mode: Invoker` its steps act as Bob, and it is Bob who is asked about for each cluster, whatever the template runs as. If Bob did it from a role, that session has to be open when the first step the restart runs does, as for a new `Operation`. Where the steps would act as Bob, Bob must hold what `runAs.requires` lists too, or the restart is refused. KubeVela writes Bob to `status.restarted`, and `spec.invoker` still says that Ann started it.

```mermaid
sequenceDiagram
    actor Ann
    actor Bob
    participant O as Operation
    Ann->>O: run (mode: Invoker)
    Note over O: spec.invoker: ann. Steps act as ann
    O->>O: Failed overnight
    Bob->>O: restart
    O->>O: may bob run it, there, and has he what runAs.requires lists?
    Note over O: status.restarted: bob. Steps act as bob
    Note over O: spec.invoker is still ann: she started it
```

Two restarts are nobody's own. One that a parent makes of its child is for whoever the parent runs for. One of an `Operation` that KubeVela started for a change, such as a migration or a removal, stays KubeVela's.

This mirrors what creating an `Application` requires when a platform has opted in: RBAC on the `Application` resource itself, *and* a `SubjectAccessReview` against every X-Definition it references. An `Operation` is the same shape, with the target in place of the Application and the template in place of the definitions. Note the Application check is gated on `authorization.definitionValidationEnabled`, which defaults to `false`, so wherever this document says Applications already do something, it means they can be configured to.

Two paths, checked at two different moments against two different people. [Design 02](./design/02-permission-scenarios.md) works the whole model through five scenarios with real roles and grants, including the ones that get refused.

**Applying an `OperationTemplate`**, checked against its author:

```mermaid
flowchart TD
    A1(["Author applies a template"]) --> L{"in a project that may not<br/>author templates?"}
    L -->|yes| R
    L -->|no| V["Is it sound?"]
    V --> V1["parameters are valid CUE, selectors parse,<br/>fields fit the scope, runOnce and hook rules hold,<br/>approval.before is a step it has,<br/>each step's if can be read"]
    V1 --> H{"a hook?"}
    H -->|yes| H1["in vela-system, its change's step exactly once,<br/>every parameter with a default,<br/>no second template for the same change"]
    H -->|no| S
    H1 --> S["Each step: does its type exist,<br/>may it be used in an Operation,<br/>do its expressions and sources fit?"]
    S --> P["May the author do this?"]
    P --> P1["use each step type and source"]
    P --> P2["use the account runAs names"]
    P --> P3["invoke each template it dispatches"]
    P1 --> D
    P2 --> D
    P3 --> D{"dispatches: no cycle, none<br/>missing, 16 at most?"}
    D -->|"all of it holds"| OK["admitted, with the scope<br/>written into a label"]
    D -->|"anything doesn't"| R["refused, naming every<br/>problem found at once"]
```

**Creating an `Operation`**, checked against its invoker:

```mermaid
flowchart TD
    B1(["Operator creates an Operation"]) --> M["The webhook writes in who asked,<br/>and the clusters where they were left out"]
    M --> T{"is there such a template?<br/>own namespace, then vela-system"}
    T -->|no| R["refused"]
    T -->|yes| G["May they do this?"]
    G --> G1["invoke the template"]
    G --> G2["operate on the target, or<br/>operate-irreversible"]
    G --> G3["operate on every cluster,<br/>those its steps name included"]
    G --> G4["invoke each child marked<br/>requireDirectGrant"]
    G1 --> Q{"all four?"}
    G2 --> Q
    G3 --> Q
    G4 --> Q
    Q -->|no| R
    Q -->|yes| L{"a project's own, where it may<br/>no longer author templates?"}
    L -->|yes| R
    L -->|no| H{"is the template a hook's?"}
    H -->|yes| R
    H -->|no| I{"is there somebody to run it as,<br/>holding what runAs.requires lists?"}
    I -->|no| R
    I -->|yes| F{"does it fit? parameters, scope,<br/>target, attach, clusters"}
    F -->|no| R
    F -->|yes| OK["admitted, with a warning if it will wait<br/>for another run, or for an approval"]
```

Everything down to *admitted* happens in the webhook, so a refusal costs a `kubectl apply` and nothing else. The [lease](#concurrency) is acquired later by the controller, before the first step, because that is the only place it can be held for the duration of the run.

Note what is absent from the second path: the steps, the service account, and every child not marked [`requireDirectGrant`](#requiring-a-direct-grant-instead). All were checked once, against the author, when the template was applied.

### May the invoker act on the target

An `Operation` names a target and then changes it. Permission to run backups in the abstract is not permission to run one against a particular application, so the target is checked in its own right: on admission, a `SubjectAccessReview` for the invoking user against the target `Application`.

The verb is `operate`, its own verb for the same reason `invoke` is: `update` on an `Application` means permission to edit its spec, which is a different capability. Conflating them would mean an SRE cannot fail over an application unless they can also rewrite it, and that anyone who can rewrite it can fail it over.

Severity is expressed by naming distinct verbs rather than by reusing the read/write pair, so the KEP's [`meta.impact`](#observability-additions-go-in-meta) vocabulary carries through: a template whose steps are all `Safe` asks for `operate`, and one carrying anything `Irreversible` asks for `operate-irreversible`. A role can then permit routine procedures against an application while withholding the destructive ones, which naming `get` and `update` cannot express at all. That settles who may *start* an irreversible operation. An [approval](#approval-by-somebody-else), where the template asks for one, comes on top and settles who else has to agree.

```yaml
kind: Role
rules:
  - apiGroups: ["core.oam.dev"]
    resources: ["applications"]
    resourceNames: ["payments"]
    verbs: ["operate"]                 # routine procedures only
```

**Targets stay namespace-local.** An `Operation` targets an Application in its own namespace. Cross-namespace targeting would need a permission model of its own and buys little that a second `Operation` does not, so it is out of scope here.

### May the invoker act on the target *there*

Which clusters an operation runs in is derived from where the component landed, not from anything the invoker was granted. So an Application spanning staging and production means `operate` on that Application is `operate` on it in production, and the model has no way to say otherwise.

The cluster is therefore checked in its own right, with the same verb against the object cluster-gateway already serves:

```yaml
kind: ClusterRole
rules:
  - apiGroups: ["cluster.core.oam.dev"]
    resources: ["virtualclusters"]
    resourceNames: ["eu-west-1", "eu-central-1"]   # non-prod only
    verbs: ["operate"]
```

`VirtualCluster` is the right object for three reasons. It carries no credentials, its spec being alias, endpoint, acceptance and credential *type*, so granting on it is not granting a kubeconfig the way granting on a cluster secret would be. It is uniform across backings, since it is already the abstraction unifying cluster secrets and OCM `ManagedCluster`s. And it is served by cluster-gateway, which is the multicluster substrate rather than an optional component, so the gate exists wherever multiclustering does. It is also where `clusterSelector` reads its labels, so selection and permission point at one object rather than two.

**This makes the model uniform across every scope:**

| Scope | act on the target | run the procedure | run it there |
|---|---|---|---|
| Component | `operate` on the `Application` | `invoke` on the `OperationTemplate` | `operate` on each `VirtualCluster` |
| Application | `operate` on the `Application` | `invoke` on the `OperationTemplate` | `operate` on each `VirtualCluster` |
| None | no target, so no check | `invoke` on the `OperationTemplate` | `operate` on each `VirtualCluster` named in `spec.clusters` |
| [Cluster](./design/04-cluster-scope.md) | the cluster *is* the target | `invoke` on the `OperationTemplate` | the same check, collapsed |

`None` drops the first gate rather than collapsing it: there is no target object to check the invoker against, only the template grant and, if `spec.clusters` names any, the cluster grant. Cluster scope is a different collapse, where the first and third gates ask the same question about the same object. Neither needs permission machinery beyond what Component and Application scope already require.

**The hub counts as a cluster.** An operation in `local` needs `operate` on `virtualclusters/local`, so a role that names its clusters lists the hub too if its people work there. Nobody is told which clusters a target is in unless they may operate on the target.

#### A step that leaves its own cluster

A step mostly works in `context.cluster`, and [`dispatch-operations`](#composition-and-fan-out) is how one run works in two. But a step may also name another cluster itself, in `apply-object` or its own CUE, and a check on `spec.clusters` alone would never see that. **KubeVela refuses what it can before the run starts, and its clients are the last protection:**

- **At admission** the invoker is asked for `operate` on each cluster in `spec.clusters`, each that a dispatch step names, and each that a step of KubeVela's own names (`apply-object`, `read-object`, `apply-deployment`, `clean-jobs`, `export2config`, `export2secret`), written out or [worked out from `context.operationParams`](#expressions). A step with an `if` is left for later, since it may never run, and so is anybody else's step type, whose `cluster` may mean something else.
- **As the run goes** the client asks again, on every request a step makes to a joined cluster, whether it reads or writes and whatever admission let through:

| The cluster a step reaches | What happens |
|---|---|
| the hub | nothing new: it acts as the run's account there |
| any joined cluster, the Operation's own included | the invoker needs `operate` on it, by the same roles. Without it nothing is sent, and the step gets the `Forbidden` the API server would give |
| any joined cluster, in a run nobody started | its own cluster goes ahead, since KubeVela chose it. Any other has to be one of what is changing: the migrated component's Application, the addon, or the environments of the projects that go |

```
virtualclusters.cluster.core.oam.dev "eu-west" is forbidden: ann may not operate on cluster eu-west for payments
```

```mermaid
flowchart TD
    subgraph AD["Admission: fail early"]
        A1["spec.clusters"] --> AQ{"operate on each?"}
        A2["clusters dispatch steps name"] --> AQ
        A3["clusters KubeVela's own steps name"] --> AQ
    end
    AQ -->|no| R["refused, nothing ran"]
    AQ -->|yes| S["a step runs"]
    subgraph CL["The client: the last protection"]
        S --> Q1{"a joined cluster?"}
        Q1 -->|"no, the hub"| ACT["acts as the run's account"]
        Q1 -->|yes| Q2{"did a person start it?"}
        Q2 -->|yes| Q3{"may they operate there?"}
        Q2 -->|no| Q4{"is it one of the clusters<br/>being changed?"}
    end
    Q3 -->|yes| OK["the request is sent"]
    Q3 -->|no| F["Forbidden, nothing is sent"]
    Q4 -->|yes| OK
    Q4 -->|no| F
```

- **A run can still be refused half way**, where a cluster is only known once the step gets to it, or is named by a step with an `if` or a step type that is not KubeVela's. An author who wants the answer before anything starts names the cluster outright or by a parameter, and one whose own step type goes there has it [ask first](#a-step-that-asks-first).
- **It is asked as the run goes, not once.** Somebody who loses `operate` on a cluster loses it for the runs they have going too, in the clusters those run in as in any other. KubeVela asks once for each cluster each time it looks at an Operation.
- **A child counts as its parent's.** One that a person's run dispatched goes by that person, and one that a migration dispatched by the migration, wherever the child itself runs.
- **It applies inside a project and out.** In a project the step still acts as the project there, so it needs both.
- **`--access-mode=audit` only logs it**, as it only warns at admission. Audit lets a missing grant by and nothing else: an operation with nobody to run as, an account that lacks what `runAs.requires` lists, a target that doesn't fit and an approval of one's own run are refused all the same.
- **A cluster's own refusal says who was refused.** Where the step gets past this check and the RBAC of a cluster, the hub included, refuses it, KubeVela adds to the message who the Operation acts as there and what would let it: a role that has the access, or, for an account, the access itself or `runAs.mode: Invoker`.
- **A source is not a step.** KubeVela reads [sources](#source-resolution) with its own access, confined to the Operation's namespace, whichever cluster they name.

#### A step that asks first

A step definition may ask what its runner may do before it does anything, with **`vela/access`**. There is a function for each kind of thing, so an author need not know that operating on a cluster is a verb on `virtualclusters`:

```cue
import (
	"vela/access"
	"vela/kube"
)

standby: access.#Cluster & {$params: name: parameter.standby}
promote: kube.#Apply & {...}   // not reached if they may not operate on standby
```

| Function | Asks whether whoever runs the Operation may |
|---|---|
| `#Cluster` | operate on the cluster `name` |
| `#Application` | operate on the Application `name`, in the Operation's namespace |
| `#OperationTemplate` | run the template `name`, in `namespace` (`vela-system` if unset) |

**A no ends the step and the run**, with the client's own words and without trying again, and the calls written after it are not made. With `optional: true` it answers instead, so that a step can take another path:

```cue
standby: access.#Cluster & {$params: {name: parameter.standby, optional: true}}
if standby.$returns != _|_ if !standby.$returns.allowed {
	skipped: standby.$returns.reason   // ann may not operate on cluster eu-west for payments
}
```

- **It is advice, not a gate.** The client asks again whatever a step asked, or did not, and both go by the same answer for as long as KubeVela is looking at the Operation.
- **It asks only about whoever runs the Operation.** There is no parameter for anybody else, or whoever can write a step could look up everybody's access.
- **In a run nobody started** it says whether the change takes it there: the clusters above, the Application being migrated, and the templates its own dispatches.
- **It works in a step of an Operation only**, and is an error anywhere else. A component that asked would render differently for different people, and nobody runs an Application's workflow that KubeVela could ask about.
- **It says nothing about whether a thing exists.** A role for every cluster is a yes for a cluster that was never joined.

**A platform that does not want the distinction pays nothing for it.** Granting `operate` on `virtualclusters` with no `resourceNames` covers every cluster, so the check passes always and the gate costs one rule per role. The verbosity only arrives when a platform actually wants to draw the line, which is the right way round.

### Who removed it

**Whoever removes something can't approve its removal, and whoever moves something to another version can't approve its upgrade.** KubeVela creates the Operation for both, so it has to know who is behind it. Kubernetes doesn't say who deleted an object, so the webhooks write it down as it happens:

```mermaid
sequenceDiagram
    actor A as Ann
    actor B as Bob
    participant W as Webhook
    participant T as Tenant acme
    participant O as Operation remove-acme
    A->>T: delete
    T->>W: Ann is deleting this
    W->>T: app.oam.dev/deleted-by: ann
    T->>O: created, removedBy: ann
    A->>O: approve
    O--xA: refused: ann removed it
    B->>O: approve
    O->>T: remove-target
```

| What happens | Where the name is kept | On the Operation |
|---|---|---|
| A Tenant, a project, a cluster or an Application is deleted | `app.oam.dev/deleted-by` on it | `spec.removal.removedBy` |
| A component is taken out of an Application | `app.oam.dev/component-removed-by` on the Application | the same |
| A component leaves a cluster, as the policies changed | `app.oam.dev/placement-changed-by` on the Application | the same |
| A part leaves a composition | whoever last changed the component, as for a [migration](#a-part-inside-a-composition) | the same |
| An addon, a Tenant or a cluster moves to another version | `app.oam.dev/version-changed-by` on it. For a Tenant that follows the newest version, it is whoever published that, or had the Tenant follow it, whichever came last. For a cluster that a rollout moves, it is whoever started the rollout | `spec.upgrade.changedBy` |

Only KubeVela can write these. What somebody writes themselves is dropped, or refused. An approval by somebody who was in a role counts as that person's, as it does for [any approval](#approval-by-somebody-else), and the rule holds for what the Operation dispatches as well.

What happens where there is no one person to name:

| | May anybody with `approve` approve it? |
|---|---|
| Kubernetes or KubeVela did it: a namespace is deleted, or a new version arrives by itself | yes |
| A role did, with nobody to name behind it | no, until somebody who can be named does it again |
| The webhook was down for the delete | no. The delete goes on, and deleting it again, by anybody, records a name |
| An upgrade has nobody on record | yes: whoever holds `approve` is the second person already |

The webhook that notes a delete never refuses one, so nobody is kept from deleting something by KubeVela being down. The one for versions does hold up a change of version until KubeVela is back, and nothing else.

![An Operation that removes a part, shown to whoever removed it: Terminate is there and Approve isn't, and the page says why](./images/removed-by.png)

**What this doesn't stop.** Two people who agree to it, which is the point of asking for two. Only the last person to change an Application's policies is on record. And relabelling a cluster, or changing an environment, can move a component with no name kept.

### Approval by somebody else

Some procedures should not run on one person's word. Which ones is the author's call, so nothing waits for an approval unless its template has an `approval` block, and a template used by a schedule, or by a [migration](#component-migrations), runs from end to end without one. KubeVela mandates none, not even before an `Irreversible` step: a hub-wide rule would hold a nightly backup until somebody got up.

```yaml
spec:
  approval:
    count: 2                  # 1 if unset
    before: promote-standby   # the first step if unset
    expiresAfter: 4h
```

With `before`, the steps ahead of that one run as normal, so the approver sees how far the run has got. It names a top-level step, since a group waits as a whole, and a template that names one it doesn't have is refused.

```yaml
kind: Role
rules:
  - apiGroups: ["core.oam.dev"]
    resources: ["operationtemplates"]
    resourceNames: ["vela-system.dr-failover"]
    verbs: ["approve"]
```

An approver holds `approve` on the template, as an invoker holds `invoke`, so a platform can say who approves a failover without letting them approve everything. By default a project's admins approve what their project may run, given to it or to a Tenant above it, and nothing else: `approveImpact` in the project roles' settings narrows that, or gives it to another role. An Operation that removes a Tenant, a Project or an addon runs in the system namespace, outside any project, so the platform binds its approvers itself. A child carries its parent's invoker, so nobody approves their own work one level down.

**It is people that are compared, not usernames.** Somebody who has assumed a role, or has two linked accounts, is one person whichever they use:

| Who can't approve | |
|---|---|
| whoever created the Operation | |
| whoever restarted it | for the approval that restart needs |
| whoever changed the component's type | for a [migration](#a-platform-act-not-an-operators) |
| [whoever removed it](#who-removed-it), or moved it to another version | for the hook of a removal or an upgrade |
| whoever has approved it already | `count: 2` means two people |
| a role with nobody to name behind it | the approval doesn't count, and says to assume the role again |

Where nobody can be named for the Operation's creator, nobody may approve it at all: it has to be created again.

| `spec.approval` | Default | Means |
|---|---|---|
| `count` | `1`, or what the [rules](#asking-for-more-where-it-matters) ask for | How many people must approve. |
| `before` | the first step | The step the run holds at. |
| `expiresAfter` | never | How long to wait. A run nobody approved in that time ends `Cancelled`. |
| `rules[]` | none | Where to ask, or to ask for more, by [condition](#asking-for-more-where-it-matters). |

**An approval covers the children.** The parent is held before a step whose child's template asks for one, so failing over twelve databases is approved once. A child that [requires a direct grant](#requiring-a-direct-grant-instead) is the exception, and is approved by itself. An `Irreversible` step in a child counts for the parent too: its invoker needs `operate-irreversible`, and whoever applies a parent that does not say so is warned.

```mermaid
sequenceDiagram
    actor R as rory, who started it
    actor I as ivy
    actor J as jo
    participant O as Operation, count: 2
    R->>O: run
    O->>O: steps ahead of promote-standby
    Note over O: Suspended: 0 of 2 approvals
    R->>O: approve
    O--xR: refused: rory started it
    I->>O: approve
    Note over O: 1 of 2
    R->>O: resume
    O--xR: refused: it waits for an approval
    J->>O: approve
    Note over O: 2 of 2: promote-standby runs
```

One approval covers the whole run, and a held run is `Suspended`; a resume doesn't get past it. **A restart is approved again**, by somebody who is neither the invoker nor the one who asked for the restart. A step its `if` would skip asks nobody, and the wait is no part of a step's `timeout`.

What an approver sees, once they have approved and one more is needed:

![An Operation waiting for approval, with one of two given](./images/approval-one-of-two.png)

#### Asking for more where it matters

The same template often deserves two approvers in production and one, or none, everywhere else. `rules` says so in the template, without a copy of it per environment:

```yaml
spec:
  approval:
    count: 1
    rules:
      - when: '$(context.cluster.startsWith("prod-"))'
        count: 2
      - when: '$(context.operationParams.deleteData == true)'
```

That is two people in production and one anywhere else. Leave out the `count` beside `rules`, and a run no rule matches asks nobody.

| Question | Answer |
|---|---|
| What can a rule do? | Ask for `count` people, 1 if it doesn't say. It never asks for fewer than the template's own `count`. |
| Several apply? | The strictest counts: the highest `count`. |
| Several clusters? | A rule that matches in one of them applies to the whole run, since one approval covers it. |
| What can `when` read? | `context`, so parameters, the cluster, and the target with its labels. A source or a step is refused when the template is applied: nothing has run yet, and an approval should not hang on what an outside system answers. |
| When is it worked out? | Once, when the run starts, and recorded in `status.resolved.approval`. Relabelling the Application meanwhile is no way past it. A restart works it out again. |
| It can't be worked out? | It applies, and the record says why. A cluster out of reach must not be a way past an approval. |
| The template is dispatched by another? | All its rules count for the parent, which is approved before the child's cluster and parameters are known. |

A field that may be absent, such as a label, has to be guarded with `has()`, as in a step's `if`.

### Starting later, suspended or after a delay

Two more things a template may ask for, each off unless set. Neither is an approval: whoever started the run may let it go.

| | `startSuspended: true` | `startDelay: 30s` |
|---|---|---|
| For | a run to be set up now and set off later | a slip of the finger, caught before it does anything |
| The first step waits | until somebody resumes the run | that long, then goes by itself |
| `vela op resume` | starts it | starts it at once |
| `vela op terminate` | ends it, with nothing done | ends it, with nothing done |

A waiting run is `Suspended`, and its message says which it is: `starts at 2026-08-06T09:14:30Z: terminate it to cancel, or resume it to start now`, with the time in `status.startsAt` too. The two together are refused, since a run that waits for a person has no use for a clock.

```mermaid
stateDiagram-v2
    direction LR
    state "Waiting for its turn" as Turn
    state "Suspended: startSuspended" as SS
    state "Suspended: startDelay" as SD
    state "Running" as Run
    state "Cancelled, nothing done" as Can
    [*] --> Turn
    Turn --> SS: lease taken
    Turn --> SD: lease taken
    Turn --> Run: lease taken, neither set
    SS --> Run: resume
    SD --> Run: time is up, or resume
    SS --> Can: terminate
    SD --> Can: terminate
```

- **It holds its [lease](#concurrency) while it waits**, so nothing changes the target between the decision and the first step.
- **It is for a run's first start.** A restart was asked for by somebody who has just looked at the run, and a [child](#dispatched-children-inherit-the-grant) starts when its parent gets there, so neither waits.
- **A migration honours both.** Set on its template, `startDelay` leaves a moment to put the old type back.
- **An approval before the first step is asked for while the delay runs**, so nobody waits for one and then the other. One that comes early does not cut the delay short.

### May the invoker use the template

**The `OperationTemplate` is what carries the permission, not the `Operation`.** Creating an `Operation` is an ordinary namespaced write and can be granted broadly; what matters is which template it names, because that is what decides whether the act is reading a backup manifest or promoting a replica mid-incident. RBAC cannot distinguish those on the `Operation` resource, since both are `create` on `operations` and the thing that differs is a field value.

This is the model KubeVela offers for Applications and the X-Definitions they reference. `checkDefinitionPermission` (`pkg/webhook/core.oam.dev/v1beta1/application/validation.go`) issues a `SubjectAccessReview` for the submitting user against the referenced definition, checking the system namespace and then the Application's own. It runs only when `authorization.definitionValidationEnabled` is set, which is not the default, so for Applications this is a posture a platform chooses rather than one it gets.

Operations follow the same shape with one difference: the verb is `invoke`, not `get`. Granting someone the ability to run backups is then an ordinary RBAC rule naming the templates:

```yaml
kind: Role
rules:
  - apiGroups: ["core.oam.dev"]
    resources: ["operationtemplates"]
    resourceNames: ["vela-system.s3-backup", "vela-system.rotate-creds"]
    verbs: ["invoke"]
```

**Why `invoke` and not `get`.** Using a data-access verb as an authorization decision means every bulk grant of that verb confers the decision. A read-only role carrying `resources: ["*"], verbs: ["get", "list", "watch"]`, one of the most common shapes in any cluster, would be able to run every operation published on the platform. Auditors, dashboards and monitoring integrations would acquire the ability to fail over production without anyone deciding they should.

This is the same reasoning as [`use` on the service account](#choosing-the-identity-per-template), and it generalises into one rule this KEP follows throughout:

> An authorization decision gets a verb of its own. Data-access verbs are granted in bulk, for reasons that have nothing to do with the decision, so reusing one silently hands the decision to whoever holds it.

An on-call role adds `dr-failover`; a developer role does not have it. Nothing new to learn, and it composes with whatever the cluster already does for definitions.

This also has to bound [discovery](#cli): `vela operation list` should show what the caller may actually run. A list including operations that admission will refuse is worse than not listing them, because it advertises capability that is not there and does so during an incident.

### May the project have templates of its own

A Tenant says which kinds of definition its projects may author, and `operation` is one of them (`localDefinitions`, KEP-2.36). It asks about the project, not the person, so it holds for a cluster admin and a GitOps tool as well:

```yaml
kind: Tenant
metadata: {name: payments}
spec:
  localDefinitions: [trait, policy]   # its projects run the platform's templates and write none
```

| | Under `--access-mode=enforce` | Under `audit` |
|---|---|---|
| Writing or changing a template in the project's namespace | refused | refused |
| Starting an `Operation` with one already there | refused, even where `vela-system` has one of the same name | admitted, with a warning |
| An `Operation` admitted before the kind was taken away, that KubeVela has yet to pick up | ends `Failed`, saying why | runs |
| One it has picked up, whether running or waiting for an approval, a delay or another run | goes on to its end, and may be restarted, on [the copy it took](#the-template-is-snapshotted-not-referenced) | the same |

Nothing is deleted, and giving the kind back lets the templates run again. The Platform's templates in `vela-system` are never affected. Nor is a template in a namespace the project shares with its Tenant, which is the Tenant's.

### The template author is checked against its steps, the invoker is not

An `Application` submitter can be permission-checked against every definition their spec references, workflow steps included: `ValidateDefinitionPermissions` handles a `workflowStepLocation` case alongside components, traits and policies (`pkg/webhook/core.oam.dev/v1beta1/application/validation.go`), when `authorization.definitionValidationEnabled` is set.

Operations split that check across two moments, because two different people are making two different choices.

| Moment | Who | Checked against |
|---|---|---|
| `OperationTemplate` applied | the template author | every `WorkflowStepDefinition` and `SourceDefinition` it references (`get` on it, or in a project under the access model, the project's own `use`), the service account `runAs` names, and any [child templates](#dispatched-children-inherit-the-grant) it dispatches |
| `Operation` created | the invoker | the template, and the target |

**The author is choosing the steps, so the author is checked.** This is the same check an Application submitter gets, applied to the person actually writing the references. It means a template cannot smuggle in a step its author was not permitted to use, which matters because the template is then handed to operators as a single grantable unit.

**The invoker is not choosing them, so the invoker is not checked.** An operator naming `dr-failover` did not select `promote-replica-job`; the author did, weeks earlier. Requiring the operator to hold permission on every step inside would mean reading the template to know what to ask for, and being granted its internals one by one. That is the same mistake as [impersonating the invoker](#what-the-operation-may-do-when-it-runs): an abstraction whose consumer must hold every permission it uses is not an abstraction.

The template stays the unit of trust. Grant it and you have granted what it contains, which is why [granting it is a decision worth weight](#what-the-operation-may-do-when-it-runs) rather than a formality.

### Dispatched children inherit the grant

An application-scoped operation dispatches child `Operation`s. Those children are created by the controller, not by the operator, so whose authorisation applies to them?

**The parent's, and no separate grant is needed.** An operator granted `dr-failover` can run it, including the `promote-replica` children it dispatches, without being granted `promote-replica` in its own right.

This is the default because it is usually the more useful posture. Being permitted to promote a replica *as one step of a reviewed, ordered failover* is a different privilege from being permitted to promote any replica at any time, and a platform usually wants to grant the first without the second. Inheritance is what expresses that difference.

**The safety comes from checking the parent's author, not its invoker.** Dispatch is [explicit](#dispatch-is-explicit-and-that-has-a-cost): a parent template names the child templates it dispatches, so its author knows exactly what they are composing. They are therefore checked against those child templates when the parent is applied, exactly as they are against its step definitions:

| Moment | Who | Checked against |
|---|---|---|
| `OperationTemplate` applied | the template author | its `WorkflowStepDefinition`s, the service account `runAs` names, **and every child template it dispatches** |
| `Operation` created | the invoker | the template, and the target |

Without that check, composition would be an escalation path: anyone able to publish a parent could wrap a template they were never granted and hand it out.

**Each child resolves its own identity.** A child runs under the `runAs` its own template declares, not the parent's, because a child template knows what it needs and the parent may dispatch several that need different things. [`OperationsRunAsInvoker`](#two-settings-not-one) still applies to all of them, so a child can be stricter than the parent and never looser.

### Requiring a direct grant instead

Inheritance is a default, not a rule. Some procedures should not be reachable by being wrapped, and there are two places to say so.

**A child template can refuse to be dispatched transitively:**

```yaml
# on promote-replica
spec:
  requireDirectGrant: true    # default false
```

Any parent dispatching it then requires the invoker to hold `promote-replica` as well as the parent. This belongs on the child because that is where the knowledge is: the author of a destructive procedure knows it is destructive, and does not need to anticipate which parents might wrap it.

**A cluster can require it of everything**, with `--operation-require-direct-grant` (Helm `operations.requireDirectGrant`, off by default), for platforms that want no transitive grants at all. The cost is verbosity rather than impossibility: a parent dispatches a handful of children, so granting an on-call role a failover becomes five RBAC rules instead of one.

The default stays inheritance because the alternative makes the common case worse for the common platform, and because a parent template is itself a reviewed artifact whose author was [checked against every child it names](#dispatched-children-inherit-the-grant). Requiring a direct grant is the answer when that review is not trusted to be enough, which is a real position for some operations and some organisations, and the wrong one to impose on everybody.

### What the operation may do when it runs

**What the template was written to do, and not by impersonating the person who asked.** This follows the trust model the rest of the ecosystem already uses: authoring a definition is a high-trust act, referencing one is a narrow act, and permission to reference an abstraction is permission for what that abstraction does. [KEP-2.16](../2.16-source-definition/README.md) states the same split for `SourceDefinition`, where a binding author "cannot alter its resolution logic" but is trusted with its results.

Impersonating the invoker would defeat the feature. A developer permitted to run `s3-backup` would then also need direct RBAC to create Jobs, read the bucket's Secret and patch status, which is precisely the low-level access the component author encapsulated so that nobody would need it. An abstraction that requires its consumer to hold every permission it uses is not an abstraction.

So the identity is the platform's, not the invoker's. KubeVela already has the mechanism: `auth.ContextWithUserInfo` (`pkg/auth`) attaches an identity to the context used for applying resources, sourced from `app.oam.dev/service-account-name` or `app.oam.dev/username` on the object (`pkg/oam/labels.go`), and the application-controller threads it through rendering, health collection and dispatch (`generator.go`). An `Operation` resolves the same way, from a service account named by the template or configured for the namespace.

**Granting access to a template grants its capability in full.** There is no partial trust: if `dr-failover` can promote a replica, then anyone holding that template and a qualifying target can promote a replica, whatever their own RBAC over the underlying resources says. That is the design working as intended, and it is why the gates sit [on the target](#may-the-invoker-act-on-the-target) and [on the template](#may-the-invoker-use-the-template) rather than anywhere downstream. It also puts real weight on those two grants, which is the right place for it.

**The service account bounds the blast radius, so it should be scoped per template.** A template able to promote replicas does not need permission to delete namespaces. Running every operation under one broad account would make the template gate the only control that matters; a narrow account per template means an over-permissive grant is still bounded by what that operation can actually reach. Steps calling outward to cloud APIs authenticate with credentials read under the same identity, so the same bound applies to them.

### Choosing the identity, per template

Operations differ too much in risk for one cluster-wide answer. Forcing every operation to run as its invoker would mean a developer needed `create` on Jobs and `get` on Secrets before they could trigger a routine backup, which is exactly the low-level access [requirement 3](#what-this-requires) set out to remove. Forcing every operation to run as a platform account is too loose for the procedures that genuinely warrant a named human behind them.

So the template declares it:

```yaml
spec:
  runAs:
    mode: Platform                    # Platform (default) | Invoker
    serviceAccountName: op-s3-backup  # only meaningful with mode: Platform
```

| `mode` | Runs as | Suits |
|---|---|---|
| `Platform` (default) | the service account the template names, or the platform's configured default | Routine procedures where the point is that a consumer needs no low-level RBAC. |
| `Invoker` | the user who created the `Operation`, impersonated | Destructive or audited procedures, where the act should be attributable to a person and bounded by what that person could already do. |

`mode: Invoker` together with `serviceAccountName` is rejected at admission. That mirrors the rule Applications apply when `authentication.enabled` is set, where the mutating handler refuses the `service-account-name` annotation: *"service-account annotation is not permitted when authentication enabled"* (`pkg/webhook/core.oam.dev/v1beta1/application/mutating_handler.go`). It defaults to `false`. Allowing both would let a caller name an account more powerful than themselves and escalate straight past the identity they were supposed to assume.

**Naming a service account requires being granted it.** Without that, `mode: Platform` is unbounded: it is the easier choice for an author, so every author takes it, and pointing it at an existing privileged account would raise the ceiling of every template they publish.

There is no ordinary RBAC for this. Verbs on `serviceaccounts` govern get, list, create and delete of the *object*, not using one as an identity. Kubernetes has the same gap for Pods, where anyone who can create a Pod in a namespace can set `serviceAccountName` to any account in it, checked by nothing.

So on applying an `OperationTemplate` that names an account, the author is checked against it with a `use` verb:

```yaml
# SubjectAccessReview issued for the applying author
verb:      use
group:     ""
resource:  serviceaccounts
name:      op-s3-backup
namespace: <the template's namespace>
```

Choosing what a template runs as is then a granted act rather than a side effect of being able to write a template.

**`use` rather than `impersonate`, and the difference matters.** `impersonate` is real authority: a subject holding it can `kubectl --as` that account and do everything it does, so checking with it would hand the template author the very permissions the abstraction exists to hide. Granting someone the right to write a backup template would grant them Secret access.

RBAC verbs are free-form strings and the API server enforces only those that map to a request. `use` on `serviceaccounts` maps to nothing, so it confers no API access whatever: it is an authorization marker that only this webhook consults, following the pattern `PodSecurityPolicy` established with `use` on `podsecuritypolicies`. The author is granted permission to *name* the account, and nothing else.

`impersonate` remains what the *controller* needs, to actually assume the account at run time, and it already holds it (`charts/vela-core/templates/kubevela-controller.yaml`).

**Not `get` either, though it is the tempting choice.** It is standard, `kubectl auth can-i get serviceaccount/op-backup` answers it without explanation, and KubeVela already uses `get` as its authorization signal for definitions in `checkDefinitionPermission`. Consistency points that way.

The problem is that `get` is granted in bulk. A read-only role carrying `resources: ["*"], verbs: ["get", "list", "watch"]` is one of the most common shapes in any cluster, and making `get` the signal would silently give every such role the authority to name any service account in a template. Auditors and dashboards would acquire it without anyone deciding.

Custom verbs are an ordinary RBAC extension point rather than a trick. Verbs are matched as strings, so a rule may carry any word, and a webhook may ask about any word through a `SubjectAccessReview`. Kubernetes uses this itself for verbs that map to no HTTP request at all: `impersonate` on subjects, `bind` and `escalate` on roles, and `use` on `podsecuritypolicies` before it was removed. `kubectl auth can-i use serviceaccount/op-backup` works against a cluster that has never heard of the verb, and answers `no` until someone grants it.

A verb nothing else consults cannot be granted by accident. That is the same reasoning that led `PodSecurityPolicy` to `use` rather than `get`, and it is worth the unfamiliarity: a `RoleBinding` carrying `verbs: ["use"]` on a named service account is doing exactly one thing, and a reviewer can see what it is.

The exception is `verbs: ["*"]`, which matches custom verbs like any other. A cluster-admin-shaped role therefore carries `use` implicitly, which is the correct outcome: the point is that it is not acquired by roles enumerating `get`, `list` and `watch`, not that it is unreachable.

**This is stricter than Applications are today, deliberately.** Nothing checks whether an Application submitter may use the account named in `app.oam.dev/service-account-name`: `handleIdentity` (`pkg/webhook/core.oam.dev/v1beta1/application/mutating_handler.go`) rejects the annotation on *presence* when authentication is enabled and ignores it entirely when it is not, and never looks at the name. The same gap should be closed there, and doing it for Applications first would be the more coherent order, at the cost of a breaking change for anyone relying on the current behaviour.

Resolution, in full:

```mermaid
graph TB
    A{"OperationsRunAsInvoker<br/>set on the cluster?"}
    A -->|yes| B["the invoker<br/>any serviceAccountName is rejected"]
    A -->|no| C{"template runAs.mode"}

    C -->|Invoker| D["the invoker, with AuthenticateOperation on<br/>refused at admission with it off"]
    C -->|"Platform, the default"| E{"does the template name<br/>a service account?"}

    E -->|yes| F["that account<br/>its author held use on it"]
    E -->|no| G{"is a platform default<br/>configured?"}

    G -->|yes| H["the platform default account"]
    G -->|no| I{"AuthenticateOperation"}

    I -->|true| J["refused at admission<br/>error names the setting"]
    I -->|"false, the default"| K["cannot happen: the controller<br/>does not start without one"]
```

On the hub, an operation never runs as the controller itself. Which outcome you get is a platform decision at every branch except the second. A template chooses only between running as its invoker and running as a platform account; everything about *which* platform account, and what happens when it names none, belongs to whoever installed KubeVela.

**A template that names nothing uses a platform default, configured once:**

```
--default-operation-service-account=vela-operations
```

The platform administrator provisions that account in the namespaces operations run in and binds whatever operations legitimately need. It is a deliberate, reviewable grant, and it means the common template carries no `serviceAccountName` at all. The Helm chart creates a narrowly scoped one, so an install works before anybody has thought about it.

**On a member cluster nobody grants that account anything.** A step there has KubeVela's own access, or the project's in a project, the same as an Application's components: reaching clusters is what KubeVela abstracts, for an operation as much as for a Deployment. The account limits what a step may do on the hub, and `operate` on a cluster limits who may start an operation there, or have [a step of theirs reach it](#a-step-that-leaves-its-own-cluster). [`AuthenticateOperation`](#two-settings-not-one) changes that for a platform that wants the account checked on each cluster too.

**What happens when it is not configured is what `AuthenticateOperation` actually decides.**

| `AuthenticateOperation` | A template naming no account |
|---|---|
| `false` (default) | Cannot arise: the controller refuses to start without `--default-operation-service-account` |
| `true` | Refused at admission, with an error naming the setting to configure |

Neither row falls back to the controller's own identity, which is where Operations part from Applications. With `authentication.enabled` off, an `Application` deploys as the controller, so anyone who can create one effectively borrows it. If naming an account required a `use` grant while naming none silently yielded something broader, the cheap path would be the privileged one and the check would be decoration. The easy thing should be to use the account the platform provisioned.

The namespace's `default` account appears in neither row deliberately. It is safe only while it is powerless, and the moment a platform grants it enough for operations to work, every Pod in that namespace without an explicit account inherits those permissions, which is a well-known anti-pattern rather than a configuration mistake.

**The account resolves in the template's namespace, not the `Operation`'s.** Those can differ, and getting it wrong means the account you checked is not the account that runs. Step by step.

**1. The platform publishes the template centrally.** The account it names lives beside it:

```
vela-system
├── ServiceAccount/op-backup              provisioned by the platform admin,
│                                         bound to exactly what backups need
└── OperationTemplate/s3-backup
      runAs:
        mode: Platform
        serviceAccountName: op-backup
```

On apply, the author is checked against that account, in that namespace:

```
    may the author use
    the service account vela-system/op-backup ?       -> yes, admit
```

**2. An operator invokes it from their own namespace.**

```
sre-tools
├── Application/payments
└── Operation/backup-payments-0806
      template: s3-backup        -> resolves to vela-system/s3-backup
      target:   payments         -> must be in sre-tools, targets stay local
```

**3. Resolving the bare name locally is the bug.** If the controller simply copies `op-backup` onto the `Operation` as a service-account name, `GetUserInfoInAnnotation` builds the subject from *that object's* namespace:

```
    Operation is in sre-tools
    annotation: app.oam.dev/service-account-name: op-backup
                                  |
                                  v
    system:serviceaccount:sre-tools:op-backup
                          ^^^^^^^^^
                          a different account, in a different namespace,
                          which nobody checked and which may not even exist
```

**4. Resolving in the template's namespace is the fix**, and it needs no new machinery. `GetUserInfoInAnnotation` prefers `app.oam.dev/username` over the service-account name, so the controller resolves the account where the template lives and stamps the fully-qualified subject:

```
    annotation: app.oam.dev/username:
                  system:serviceaccount:vela-system:op-backup
                                  |
                                  v  (username wins, no local resolution)
    system:serviceaccount:vela-system:op-backup
                          ^^^^^^^^^^^
                          exactly the account the author was checked against
```

```mermaid
flowchart LR
    AU(["Author"]) -->|"holds use"| SA["ServiceAccount<br/>vela-system/op-backup"]
    AU -->|writes| T["OperationTemplate<br/>vela-system/s3-backup"]
    T -->|names| SA
    OP(["Operator"]) -->|"holds invoke"| T
    OP -->|creates| O["Operation<br/>sre-tools/backup-payments"]
    O -->|"runs as"| SA
    RB["RoleBinding in sre-tools"] -->|"says what it may do there"| SA
```

It also gives the better operational shape: a template published once uses one account, provisioned once, rather than requiring an identically-named account in every namespace it might be invoked from.

### Templates resolve two-tier, identity does not

An `Operation` finds its template the way everything else in KubeVela finds a definition: the `Operation`'s own namespace first, then `vela-system`. A team can publish or shadow a template locally, and the platform's copy is the fallback. Nothing surprising, and it is what an author will expect. A template a crate ships is [named as the crate's component types are](#naming), and found the same way.

**Service accounts deliberately do not work that way**, and the difference is worth being explicit about because the inconsistency will look like an oversight otherwise.

Two-tier lookup would mean whoever creates an account decides whose authority a procedure runs with. A team could create `op-backup` in their own namespace, bind it to something narrower, differently scoped, or simply wrong, and the platform's template would silently use it instead. There is no escalation in that, since a namespace admin can only bind what they already hold, but the procedure now runs as an identity its author never chose and nothing anywhere says so.

It fails in the other direction too. A platform publishing `dr-failover` with DNS credentials attached has no way to insist the procedure uses *that* account, because any consuming namespace can shadow it.

So the account is exactly the one the template names, in the template's namespace, and nowhere else is consulted.

| | Resolution |
|---|---|
| the template | local namespace, then `vela-system` |
| the service account | exactly where the template names it |

Shadowing a definition is overriding *code*, which is a familiar and deliberate act. Silently picking up whichever account happens to exist is overriding *authority*, which is a different kind of thing and should not happen by accident.

**Bounding a central account per team needs no extra mechanism.** A `ServiceAccount` in `vela-system` holds, in any given namespace, exactly what that namespace's `RoleBinding`s grant it. So one centrally published template with one central account is already bounded team by team, by each team's own administrator:

```
payments-prod                            reporting-dev
└── RoleBinding/allow-restarts           (no binding for op-local)
      subjects:
        - kind: ServiceAccount
          name: op-local
          namespace: vela-system
      roleRef: can-delete-pods
```

`restart-workload` then works in `payments-prod` and fails with a clear `Forbidden` in `reporting-dev`, without the template knowing either namespace exists. An earlier draft proposed a `serviceAccountNamespace: Local` mode to get this; it was removed because ordinary RBAC already does it, in the place a Kubernetes administrator would look.

So the two namespaces do two different jobs:

| Namespace | Determines |
|---|---|
| the template's | which service account the operation runs as, and where that grant was checked |
| the `Operation`'s | which Applications it may [target](#may-the-invoker-act-on-the-target), since targets stay local |

An operator in `sre-tools` therefore gets the template's provisioned identity, which may be more capable than anything they hold themselves, while still only being able to point it at Applications in `sre-tools`. The identity is bounded by what the template was built to do; the blast radius is bounded by where the operator can create an `Operation`.

### Two settings, not one

`AuthenticateApplication` conflates two decisions: *resolve a real identity* and *force the submitter's identity*. Applications separate the second into `authentication.withUser`; Operations name both. That is why it defaults to `false` (`pkg/features/controller_features.go`), because turning it on to get the first also imposes the second. Operations separate them:

| Setting | Default | Means |
|---|---|---|
| `AuthenticateOperation` | `false` | Whether the operation's identity is carried all the way to member clusters, and `mode: Invoker` is available. |
| `OperationsRunAsInvoker` | `false` | The strict posture: every operation runs as its invoker and `serviceAccountName` is rejected, whatever the template asked for. |

| | `AuthenticateOperation` off | `AuthenticateOperation` on |
|---|---|---|
| a template naming no account | runs as `--default-operation-service-account`, without which the controller does not start | runs as the default if there is one, refused at admission if not |
| a `mode: Invoker` template | refused at admission, with a message saying to turn the setting on | runs as the invoker |
| member clusters see | what they see for an Application's components: KubeVela's own access, or the project in a project | the `runAs` identity, impersonated |
| the [admission checks](#permissions) | all run | all run |

**`AuthenticateOperation` defaults off because of what it asks of member clusters.** Impersonating the `runAs` identity there means somebody binding roles for it in every one of them, and abstracting member permissions away is KubeVela's job. It is also how Applications behave by default, and an Operation follows them: with `AuthenticateApplication` on, its identity is carried as well, and in a project (KEP-2.37) it is the project's, which KubeVela grants on each cluster itself. An account a template names is for the hub. In a project its steps act as the project on a joined cluster, so they reach the clusters the project deploys to and can't do there what the project never allowed. Off does not mean open: `invoke`, `operate`, the cluster check, `use` on a named account, `runAs.requires` and the approval all still apply, and nothing on the hub runs as the controller.

**VelaUX always acts as the person signed in.** It creates, resumes and terminates Operations by impersonating them, whatever this setting says, so its own role holds `impersonate` and not `create` on `operations`. Otherwise `spec.invoker` would name VelaUX every time, and the approval check would compare an approver against the wrong user.

The removal of an addon has one addition. VelaUX's Administrators enable and disable addons without rights of their own on the hub, so they may also open, restart and skip [the Operation that removes one](#removing-an-addon). VelaUX asks as them first, and where the hub refuses, asks again under their own name in its admin group. They approve nothing that way, and the removal of a Tenant or a Project stays with whoever the hub lets.

They may also read [the Operation that removed a cluster](#removing-a-cluster) once that cluster has gone, since its page went with it. That is reading only: anything they ask of it is asked as themselves, and the hub decides.

`OperationsRunAsInvoker` stays off by default, because forcing every operation to run as its invoker means a developer needs `create` on Jobs and `get` on Secrets before they can trigger a backup, which is the low-level access [requirement 3](#what-this-requires) exists to remove. A template may be stricter than the platform default, never looser.

The existing `skipUsers` list on the handler covers controller and system identities, and applies unchanged.

## What Is Built

A prototype runs everything in this KEP, in KubeVela, the CLI and VelaUX, but for what is listed here. It has been run on a hub with one joined cluster, with and without Tenants. [Cluster scope](#cluster-scope) and its two hooks need the prototype of the Cluster KEP too, and its `EnableClusterInfrastructure` gate. [Building it](implementation.md) has the branches, the forks they need and how to build it again.

**Described here and not built:**

| | What happens today |
|---|---|
| [Kubernetes Events](#attempts) for a run's progress | None are sent. The record has it all |
| The [step scope](#workflowstepdefinition-scope) check on an Application | Only the Operation's side of it: a template can't use a step meant for Applications, and nothing yet stops an Application naming one meant for Operations |
| The [`vela def vet` warning](#open-questions) for a step that reads `context.output` outside its crate | No warning |
| `Details`, `Retries` and `Cluster` on [`StepStatus`](#fields-worth-adding-to-stepstatus) | The fields aren't in the workflow library |

[Role-based dispatch](#role-based-dispatch) and [invoker-chosen identity](#invoker-chosen-identity) are put off on purpose.

### The switches

All three gates are alpha, and off by default.

| Gate | Chart value | What it does |
|---|---|---|
| `EnableOperations` | `operations.enabled` | turns the feature on |
| `AuthenticateOperation` | `operations.authenticate` | [carries the run's identity](#two-settings-not-one) to joined clusters, and allows `mode: Invoker` |
| `OperationsRunAsInvoker` | `operations.runAsInvoker` | [every run is as its invoker](#two-settings-not-one) |

| Flag | Chart value | Default |
|---|---|---|
| `--default-operation-service-account` | `operations.defaultServiceAccount` | one the chart creates, with the rules in `operations.defaultServiceAccountRules` |
| `--operation-max-depth` | `operations.maxDepth` | `3` |
| `--operation-require-direct-grant` | `operations.requireDirectGrant` | off |
| `--default-operation-ttl-seconds` | none yet | `0`, which keeps the record |

### Limits to know about

| | |
|---|---|
| **A cluster refused half way** | One that is only known as a step runs is caught by the [client](#a-step-that-leaves-its-own-cluster), so a run can stop with some of its work done |
| **Sources** | KubeVela reads them [with its own access](#source-resolution), confined to the Operation's namespace. A value read before access to it was withdrawn is served from the shared cache until it expires |
| **Overrides** | `attach.allowedComponentTypes` checks the type in the Application's spec, and `context.components` is the Application's own list, whatever an override makes of either in one cluster |
| **An `if` that reads a step yet to run** | It is [admitted](#a-steps-if-is-checked-too), and its step is skipped |
| **A correction already on its way** | An Application in the middle of correcting drift when the first step starts can still finish, and undo what that step does. It takes the two happening within moments of each other |
| **A composition in a cluster that no longer exists** (KEP-2.40) | One that placement moves off such a cluster is taken to be gone, and its `#delete` doesn't run. A part that ran at the hub for that cluster alone is still there to delete, so its `#delete` does run, and KubeVela tries again if it fails. The Application's `CompositionOrphaned` condition, with the reason `ClusterGone`, lists what it had made outside the cluster, for a person to remove |
| **A cluster cluster-gateway can't reach** | Every step runs on the hub and goes out through cluster-gateway. This is so for a cluster that components are dispatched to as well (KEP-2.2), where `vela-agent` runs no steps of any kind. A cluster that only pulls from the hub can't be operated on |
| **Clusters with no `SpokeCluster`** | One joined with `vela cluster join` alone is no target, and has no hooks |
| **Tried only in tests** | A rollout to a pool's cluster with both the pool's own `beforeUpdate` and the hook. The rest of [removing](#removing-a-cluster) and [upgrading](#upgrading-a-cluster) a cluster has been run on one, a pool's `beforeRemove` with the hook after it among them |
| **What an attempt records** | not whether it was forced, and a step's attempt has a start and no end |
| **`runAs.requires`** | 100 single accesses at most, counting each group, resource, name and verb |

## Open Questions

1. **Which of the three rendering approaches to adopt.** Resolved: Options 1 and 3 are adopted together. A step shipped in the same crate as the ComponentDefinition it reads (`postgres-promote` beside `postgres`) may read `context` directly; a generic step (`apply-object`, `notification`, `request`) gets target, parameter and platform data through `$( )` expressions in its properties. Both may appear in one template. [Option 2](#option-2-cue-template-rendered-at-invocation) is dropped: `forEach` covers its one unique case.

   With it:

   - **Options 1 and 3 coexist, with one rule for choosing:** steps shipped in a component's crate read context; generic steps are fed by expressions. The author docs state it, and `vela def vet` is to warn ([not built yet](#what-is-built)) when a `WorkflowStepDefinition` reads `context.output` or `context.outputs` and is not shipped in the same crate as a `ComponentDefinition`. Admission does not enforce it.
   - **Parameters are declared in CUE only**, as a `parameter: {}` block under `parameters.cue`, the spelling every X-Definition uses. OpenAPI for discovery and forms is derived from it, and a declared `openAPIV3` form is deferred. See [Parameters](#parameters).
   - **Parameters reach expressions as `context.operationParams`**, through the operation surfaces in KEP-2.16's context registry, so no new expression root is needed. That surface work is tracked as work, not as an open question.

2. **Whether reconciliation pausing needs finer granularity than an Application.** Resolved: it has it. [`suspendTargetReconciliation`](#drift-correction-during-an-operation) covers the target component, in the clusters a run is for and isn't over in, and the rest of the Application is corrected as always.

3. **How a [component migration](#component-migrations) behaves when only some clusters succeed.** Resolved: [each cluster has its own Operation](#across-clusters), and leftovers go or stay when the rollout finishes, so none go while a cluster is still to be migrated. A component can be on different types in different clusters while the rollout is part way, as it can with any staged rollout, and the Operations say which cluster is where.

## Addendum: The Screens

VelaUX as it is in the prototype, taken against a running hub with one joined cluster, `spoke`. The names starting `vx-` are test templates. The screens show only where the hub runs Operations.

| Where | What a person does there |
|---|---|
| **Operations** in the sidebar | sees every run in a project or in all of them, filtered by status or environment, with those that need them on top. Removals and upgrades show to people who may read them |
| **Operations** on an Application | the same for one Application, and **Run Operation** |
| A component's row | runs one on that component, or sees that it is migrating |
| **An Operation** | reads what it is doing in each cluster, as a list or a graph, with logs, parameters and history. One card on top says what it needs now |
| **Tenant Settings**, **Addons**, **Clusters** and **Rollouts** | what runs before a removal or an upgrade, what holds one, and how to go on |

### Starting a run

![Six screens: the list of operations to run, the run form with its approval, a missing grant, setting up access, and a delayed start before and after it is created](./images/collage-1-starting.png)

### Watching a run

![Six screens: runs with their children, a run per cluster, one waiting behind another, one of two approvals given, a failed child, and the graph view](./images/collage-2-watching.png)

### Running something again

![Four screens: restarting from a step, one step refused, only what failed, and the attempts on record](./images/collage-3-recovering.png)

### Changes that wait for a run

![Nine screens: a failed migration, deleting a Tenant, a held Tenant, skipping, and an addon upgrade before, while held and after](./images/collage-4-hooks.png)

![The page of an Operation that migrates a part, with the part as its target](./images/part-migration-operation.png)

### Tenants and clusters that wait for a run

![Six screens: a Tenant held at its version, the platform's list of Tenants that wait, picking a cluster's new version, the cluster held, the rollout it failed in, and a removal that waits](./images/collage-6-clusters.png)

### Operations a crate ships

![Three screens: a crate's operations offered by name, their runs, and a migration between two lines](./images/collage-5-crates.png)

## Addendum: Two Stories, Start to Finish

Both were run on the prototype and filmed, with narration. The recordings are too big for this repo, so here is what is in them. Each is a good test of a new build: if it can do these, it does what this KEP is for.

### A certificate renewed on every cluster of a pool

A pool, `web`, has three clusters. Their certificates have six days left.

| | What happens | What it shows |
|---|---|---|
| 1 | A plane's trigger starts `check-certificates` every morning. Its log says 6 days | an Operation nobody starts, and [`vela op logs`](#logs) |
| 2 | Sarah may look at the clusters, and is refused any change by hand. They run `renew-certificates` on the pool | [`operate` on each cluster](#may-the-invoker-act-on-the-target-there), not access to it |
| 3 | The new certificate is made, and the run waits. Sarah can't approve it, David can, once for all three | [`approval.before`](#approval-by-somebody-else) |
| 4 | The first cluster is done. The second fails: the authority doesn't know it. The third is never started | [`onClusterFailure: failFast`](#cluster-targeting) |
| 5 | Sarah puts it right and restarts the run, with `--force` as one cluster has succeeded. That one has nothing left to do. David approves again | [restarting](#re-execution): a second go needs a second yes |
| 6 | One record has every cluster, both attempts, who started each and who approved | [attempts](#attempts) |

```
vela op run renew-certificates --pool web
vela op logs <name> --cluster <cluster>
vela op approve <name>              # as David
vela op restart <name> --force
```

### A bucket moved from one cloud to another

`book-covers` has a bucket of one crate's type, and a page that reads it.

| | What happens | What it shows |
|---|---|---|
| 1 | Emma changes the bucket's `type` to the other crate's, one line, and applies it | nobody runs anything: the platform's [migration](#component-migrations) does |
| 2 | The Application waits. Files are copied to the new bucket while the page still reads the old one | the new type isn't applied until the `migrate-component` step |
| 3 | The connection goes with 14 files of 24 across. The copy fails and the switch never runs | [failure](#failure): the page never noticed |
| 4 | James may operate the Application and not change it. Skipping is refused them; they can restart, and Emma could go back to the old type | [who may do what](#a-platform-act-not-an-operators) |
| 5 | James restarts from `copy`, with no `--force` as that step is `idempotent`. All 24 arrive, and the page switches | [idempotency is said, not assumed](#idempotency-is-not-assumed) |
| 6 | The old bucket and its files are still there | [`leftovers`](#a-handover-not-a-replacement) is about what KubeVela applied. This bucket's own definition makes the bucket and never deletes it |

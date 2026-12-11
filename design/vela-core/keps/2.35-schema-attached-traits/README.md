> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.35: Schema-Attached Traits

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)

A trait should say what shape of resource it works on, not which named types it has met.
This KEP lets a TraitDefinition declare a CUE schema for the component output it patches,
for example `spec: replicas: int`, and attaches the trait to any component whose output
meets that schema: built-in, third-party or a CRD nobody on the trait's side has heard of.

## Background

Today a trait is tied to components by name. `spec.appliesToWorkloads` lists workload
kinds (`deployments.apps`, `statefulsets.apps`, ...) and the trait applies to those, or to
everything when the list is empty.

That has three problems.

| Problem | What it looks like |
|---|---|
| **The list is never complete** | `scaler` patches `spec.replicas`. It works just as well on a CloneSet, an Argo Rollout, a KServe predictor or a platform team's own CRD, but only if someone edits the trait's list for each one. In practice the list stays at whatever the author tested, and every new workload type is either left out or added by hand. |
| **The list says the wrong thing** | A kind is a proxy for the fields the trait reads and writes. Two kinds with the same `spec.template.spec.containers` are interchangeable to a sidecar trait; the same kind under a component that renders it without a pod template is not. The list cannot express either. |
| **Nothing enforces it** | `appliesToWorkloads` is advisory. It filters VelaUX's trait picker and `vela traits`, and is copied through `extends`, but the controller never checks it. A trait attached to a component it does not fit renders anyway and fails at patch time with a CUE conflict that names neither the trait's assumption nor the component. |

The information needed to do better already exists. Since #7423 KubeVela generates the
schema of a definition's `output` and `outputs` (`schema.GenerateOutputSchemas`) and stores
it in the definition's ConfigMap. What is missing is a way for a trait to state its side of
the contract, and a rule for matching the two.

## Goals & Non-Goals

**Goals**

- A trait declares the output shape it needs as a CUE schema, in the definition.
- A trait with a schema applies to any component whose output meets it, with no list to keep.
- The match is checked, not advisory: early where it can be known from the definitions,
  at render where it can only be known from the values.
- A mismatch names the trait, the component and the path that does not fit.
- Existing traits keep working unchanged; `appliesToWorkloads` keeps its meaning.

**Non-Goals**

- Changing how a trait patches. `patch`, `outputs`, `workloadRefPath` and `stage` are untouched.
- Matching on traits' own outputs (a trait that needs another trait's resource). Possible later on
  the same mechanism; see [Open questions](#open-questions).
- Retiring `appliesToWorkloads` in this KEP. It becomes expressible as a schema (below), so a later
  release can deprecate it, but not this one.

## Proposal

### The field

`TraitDefinition.spec.appliesToSchema` holds a CUE schema the component's `output` must meet.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: TraitDefinition
metadata:
  name: scaler
spec:
  appliesToSchema: |
    spec: replicas: int
  schematic:
    cue:
      template: |
        parameter: replicas: *1 | int
        patch: spec: replicas: parameter.replicas
```

The schema is open: it constrains the paths it names and says nothing about the rest.
`spec: replicas: int` means "the output has a `spec.replicas` that is an int"; it does not
mean "the output is only that".

In CUE templates written with defkit, the same thing is `AppliesToSchema(...)` on the trait
builder, taking either CUE text or a Go type.

### What "meets" means

A component's output is known at two times, and the match is checked at both.

| When | What is known | Check | Result |
|---|---|---|---|
| **Definition time** (admission of an Application, VelaUX, `vela traits`) | The component's output *schema*, from `GenerateOutputSchemas` | Unify the trait's schema with the output schema | **fits**, **does not fit**, or **unknown** |
| **Render time** (each reconcile) | The component's rendered output *value* | Unify the trait's schema with the concrete output | **fits** or **does not fit** |

The definition-time check has three outcomes because a component's output schema is not always
precise enough to decide:

| Component output declares | Trait schema `spec: replicas: int` | Outcome |
|---|---|---|
| `spec: replicas: int` | | **fits** |
| `spec: replicas: *1 \| int` | | **fits** (a default is still an int) |
| `spec: replicas?: int` | | **fits**: the field can be set, and the trait's patch is what sets it |
| `spec: replicas: string` | | **does not fit**: unification fails |
| `kind: "Service"`, no `spec.replicas` and a closed `spec` | | **does not fit** |
| `{...}` or a value built from `parameter` (`k8s-objects`, `raw`) | | **unknown** |

- **fits**: shown as usable; admitted.
- **does not fit**: hidden from pickers; an Application attaching it is refused at admission, with
  the path that failed.
- **unknown**: shown as usable, admitted, and decided at render.

At render a non-fit fails the trait, and through it the component, with a condition such as:

```
trait "scaler" does not apply to component "db": output spec.replicas: field not found
(the trait requires: spec: replicas: int)
```

Render time is the authority. The definition-time check only moves a certain failure earlier;
it never admits something the render would refuse, and it never refuses something the render
would accept.

### Why unification, not subsumption

The stricter rule would be "every output this component can produce satisfies the trait's
schema" (CUE subsumption). It refuses the common case: most component outputs declare
optional fields, and a trait's whole job is often to set one (`replicas?: int` in the
component, `replicas: 3` from the trait). Unification asks the right question for patching:
"can this output and this trait's requirement both hold at once?"

### Patches stay inside the schema

A trait that declares `appliesToSchema` should patch only what its schema names. If `scaler`
declares `spec: replicas: int` and its `patch` also writes `spec.template.metadata.labels`,
the schema is lying about what the trait needs, and the match means nothing.

At TraitDefinition admission, the webhook compares the paths `patch` writes with the paths
`appliesToSchema` declares:

- **Phase 1:** a warning naming the paths outside the schema.
- **Phase 2:** refused, unless the path is marked as created by the patch (open question below).

### Relationship to `appliesToWorkloads`

A kind list is a narrow schema, so the old field can be read as the new one:

| `appliesToWorkloads` | Equivalent `appliesToSchema` |
|---|---|
| `deployments.apps` | `apiVersion: "apps/v1", kind: "Deployment"` |
| `deployments.apps`, `statefulsets.apps` | `apiVersion: "apps/v1", kind: "Deployment" \| "StatefulSet"` |
| `*` or empty | none (applies to everything, as today) |

When a trait sets both, both must hold. Existing traits set only `appliesToWorkloads`, and it
stays advisory for them in this KEP, so nothing that renders today stops rendering.

### Inheritance

Through `extends`, a child trait inherits its parent's `appliesToSchema` and may only narrow
it: the child's effective schema is parent & child. This follows the add-only rule for
inherited definitions (#7609); a child that widened the schema could patch components the
parent was never checked against.

### Discovery

- **VelaUX** filters the trait picker for a component by the definition-time check, reading the
  component's stored output schema. **unknown** traits are listed, marked as checked at deploy.
- **`vela traits --component <type>`** does the same in the CLI.
- **`vela def test`** gains a case kind that renders a trait against a fixture output and
  expects fits or does not fit, so a trait author can pin the components they mean to support.

### Feature gate

`EnableSchemaAttachedTraits`, alpha, default off. With the gate off the field is stored but
ignored. Only traits that set the field are affected when it is on.

## Examples

**Any workload with replicas.**

```cue
// scaler
appliesToSchema: spec: replicas: int
```

Fits `webservice`, `worker`, `statefulset`, a CloneSet component, an Argo Rollout component,
or any CRD with an integer `spec.replicas`. Does not fit `cron-task` (CronJob) or `daemon`
(DaemonSet), with no list to say so.

**Anything with a pod template.**

```cue
// sidecar, env, resource, labels on pods
appliesToSchema: spec: template: spec: containers: [...{name: string, image?: string}]
```

Fits Deployment, StatefulSet, DaemonSet, Job, CloneSet and anything else shaped like them.
CronJob's pod template sits at `spec.jobTemplate.spec.template`, so it does not fit; see the
first open question.

**A CRD the trait author has never seen.** A platform team ships a `ModelServer` component
whose output declares `spec: replicas: int`. `scaler` attaches to it the day the component is
installed, and VelaUX offers it, with no change to `scaler`.

## Progress / Milestones

| # | Step | Size |
|---|---|---|
| 1 | API field, gate, defkit builder, CRD and api.md | S |
| 2 | Render-time check, with the condition message | M |
| 3 | Definition-time check (fits / does not fit / unknown) in `pkg/schema`, on `GenerateOutputSchemas`, cached by definition UID and resourceVersion | M |
| 4 | Admission refusal for **does not fit** | S |
| 5 | TraitDefinition webhook: patch paths against the schema (warning) | M |
| 6 | VelaUX picker and `vela traits --component` | M |
| 7 | `vela def test` fit cases; schemas on the shipped traits that patch a fixed shape (`scaler`, `sidecar`, `env`, `resource`, ...) | M |
| 8 | Docs: authoring a schema-attached trait | S |

## Open questions

1. **Alternative shapes.** CronJob carries its pod template one level deeper than a Deployment.
   Should a trait be able to declare several schemas, each with its own patch (`appliesTo: [{schema, patch}]`),
   or should that stay two traits?
2. **`outputs` as targets.** Should a trait be able to attach to an auxiliary output
   (`outputs.<name>`) that meets its schema, not only to `output`? That would let an ingress
   trait attach to whichever output is a Service.
3. **Paths the patch creates.** A trait that adds `spec.template.spec.volumes` to a pod that has none
   writes a path the component never declared. Phase 2 needs a way to mark a path as created rather
   than required (`volumes?: [...]` in the trait's schema may be enough).
4. **Traits needing traits.** The same match could let a trait require a resource another trait
   produces. Worth a follow-up KEP, or out of scope for good?
5. **Field name.** `appliesToSchema` sits beside `appliesToWorkloads` and reads as its successor.
   The alternative is a structured `appliesTo: {schema: ...}` that leaves room for question 1.

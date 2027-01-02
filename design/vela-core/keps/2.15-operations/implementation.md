# Building KEP-2.15

How the prototype is put together, for whoever builds it again. The [KEP](README.md) says what it does and why, the [API reference](api.md) has every field, [Inside a run](controller.md), [Changes that wait](changes.md) and [VelaUX](velaux.md) go further into three parts of it, [Messages](messages.md) has the exact words a person sees, and [Tests](tests.md) says what proves it. The manifests those tests run are in [examples](examples/).

Every snippet here is the prototype's own, at commit `65df55234` of `feat/cluster-operations`, which is upstream `d3e52d8f1` with the Permissions and Cluster KEPs' prototypes under it. Each says which file it is from.

- [What it is built on](#what-it-is-built-on)
- [The files](#the-files)
- [The order to build it in](#the-order-to-build-it-in)
- [Turning it on](#turning-it-on)
- [Admission](#admission)
- [The Operation controller](#the-operation-controller)
- [Who the steps are](#who-the-steps-are)
- [Leases](#leases)
- [Steps that aren't safe to run twice](#steps-that-arent-safe-to-run-twice)
- [Approval](#approval)
- [Acting on a run](#acting-on-a-run)
- [Dispatching children](#dispatching-children)
- [Changes that wait](#changes-that-wait)
- [Pausing the target's reconciliation](#pausing-the-targets-reconciliation)
- [Conditions and reasons](#conditions-and-reasons)
- [Names that are worked out](#names-that-are-worked-out)
- [Step definitions and CUE packages](#step-definitions-and-cue-packages)
- [Crates](#crates)
- [Roles](#roles)
- [CLI](#cli)
- [VelaUX](#velaux)
- [Rules that are easy to get wrong](#rules-that-are-easy-to-get-wrong)
- [Where it meets the other KEPs](#where-it-meets-the-other-keps)

## What it is built on

| | Version | For |
|---|---|---|
| Go | 1.27.1 | |
| `kubevela/workflow` | v0.8.0, as released | the engine. It runs `forEach`, sub-steps, retries and suspension. Nothing in it is changed |
| controller-runtime, Kubernetes | 0.25.3, 0.37.1 | |
| `kubevela/pkg` | `replace github.com/kubevela/pkg => github.com/briankane/pkg v0.0.0-20261230121407-7768563e05f5` | this KEP needs one field of it, `StepMeta.Impact` ([here](api.md#workflowstepdefinition-and-steps)). The rest of that fork serves the other KEPs |
| `kube-trigger`, `cluster-gateway` | forks, by `replace` | nothing here. They are for the Triggers and Cluster KEPs |
| VelaUX | `replace github.com/oam-dev/kubevela => github.com/briankane/kubevela v0.0.0-20261231114419-4dc1db74dfc0`, and the same `kubevela/pkg` | the API types and `pkg/oam/operation` |

Upstream already has some of what it leans on: `pkg/workflow/operation` (what `vela workflow restart` and its like call), the step template loader for a pinned revision (`NewWorkflowStepTemplateRevisionLoader`), and CEL expressions in step properties (`ExpressionOptions`). It doesn't have [`spec.idempotent`](api.md#workflowstepdefinition-and-steps) on a WorkflowStepDefinition, nor any of `apis/core.oam.dev/v2alpha1`, `pkg/oam/operation`, `pkg/access` or `pkg/tenancy`.

**Without the Permissions KEP** there are no Tenants, no Projects and no `use`, `invoke`, `operate`, `approve` or `skip` roles to hand out, though the verbs are plain RBAC and a `ClusterRole` can still grant them. What asks for one goes through a small interface, `access.Decider`, whose plain form is a `SubjectAccessReview`. Build that first if the Permissions KEP isn't there. **Without the Cluster KEP**, leave out scope `Cluster` and its two hooks. A component's removal hook uses two more things of that work, and does without them: an Application's `status.placements`, which says that placement moved a component to another cluster (drop `Moved`, `movedOff` and the wait for the move in `leaving.go`), and the `SpokeCluster` cases in `hold.go`.

**What else the snippets call.** A few names in them belong to other work in flight, and can be dropped when this is built alone: `oam.HasRecordOwner` (who may own a record), and `BeforeDelete`, `CollectContext` and `asReaderOf` in the garbage collection (compositions, and reads as the Application's own account).

## The files

```mermaid
flowchart TB
    subgraph API["apis/core.oam.dev/v2alpha1"]
        T["OperationTemplate, Operation"]
    end
    subgraph RULES["pkg/oam/operation: the rules, with no controller in them"]
        R["targets, parameters, identity, leases,<br/>repeating, dispatch, hooks, migrations"]
    end
    subgraph ACTS["who applies them"]
        WH["webhooks<br/>pkg/webhook/.../operation"]
        OC["Operation controller<br/>pkg/controller/.../v2alpha1/operation"]
        AC["Application, Tenant and<br/>cluster controllers"]
        CLI["references/cli and VelaUX"]
    end
    ACT["pkg/workflow/operation<br/>restart, resume, approve, skip"]
    ENG["kubevela/workflow engine"]
    RULES --> API
    WH --> RULES
    OC --> RULES
    AC -->|"hold a change, start its Operation"| RULES
    CLI -->|"write status.request"| ACT
    WH -->|"check a request"| ACT
    OC -->|"carry one out"| ACT
    OC -->|"run steps"| ENG
```

`pkg/oam/operation` has no controller, no webhook and no server in it, so that the webhook, the controllers, the CLI and VelaUX all give the same answer to the same question. Keep it that way: most of the bugs found in the prototype were two places answering one question differently.

| Where | What it has |
|---|---|
| `apis/core.oam.dev/v2alpha1/` | the two kinds ([in full](api.md)) |
| **`pkg/oam/operation/`** | |
| `target.go`, `clusters.go`, `cluster.go`, `selector.go` | finding a template (the Operation's namespace, then the system one), the target, and where it is placed |
| `parameters.go`, `offered.go`, `conditions.go`, `expressions.go` | the CUE parameters, what a form is made from, and checks of a step's `if` and expressions |
| `identity.go`, `ask.go`, `refusal.go` | who the steps are, who may do what, and the causes in a refusal |
| `lease.go`, `pause.go` | one run at a time on a target, and leaving it alone meanwhile |
| `repeat.go`, `definitions.go`, `localdefs.go` | what is safe to run twice, and the copies of the definitions a run keeps |
| `approval.go` | which steps wait, and for how many people |
| `dispatch.go`, `passing.go` | children, and which errors are only passing |
| `hook.go`, `hold.go`, `removal.go`, `upgrade.go`, `leaving.go`, `migration.go` | the changes that wait for a run |
| `removedby.go`, and `pkg/oam/deletedby/` | who made the change that waits |
| **`pkg/controller/core.oam.dev/v2alpha1/operation/`** | |
| `operation_controller.go`, `start.go`, `generator.go` | the reconcile, what is settled as it starts, and the engine's instance and context |
| `request.go`, `lease.go`, `ttl.go`, `session.go`, `controls.go`, `writestatus.go` | requests, Leases, cleaning up, role sessions, and the two steps that write to an Application |
| `approval.go`, `sources.go`, `reach.go` | runners that hold a step, sources read once, and the check before each request to a cluster |
| `dispatch.go`, `hook.go`, `migration.go`, `removal.go`, `upgrade.go` | the steps that wait for something else |
| **`pkg/webhook/core.oam.dev/v2alpha1/operation/`** | |
| `mutating.go` | who asked, the clusters, and the scope label |
| `operation.go`, `child.go`, `migration.go`, `removal.go`, `upgrade.go`, `pool.go` | whether one may be created |
| `status.go`, `template.go` | whether a request may be made, and whether a template makes sense |
| `pkg/webhook/core.oam.dev/v1beta1/clusterremoval/` | letting a held cluster go takes `skip` |
| `pkg/webhook/core.oam.dev/v1beta1/{deletion,versionchange}/` | who deletes something, and who moves it to another version |
| `pkg/webhook/core.oam.dev/v1beta1/application/{held_removal,validation_operation,mutating_handler}.go` | the same for an Application, checks of a template's expressions, and who changed a component's type |
| **`pkg/workflow/operation/`** | `operation_v2alpha1.go`, `approval.go`, `controls.go`, `rollback_plan.go`, `status.go`: what each action does to a run, and what a workflow control does to an Application |
| **`pkg/controller/core.oam.dev/v1beta1/application/`** | `migration.go`, `leaving.go`, `removal.go`, `part_migration.go`, `part_removal.go`, `pause.go`, `addon_upgrade.go`: the Application's side of each hook |
| **`pkg/controller/tenancy/{removal,upgrade}.go`**, **`pkg/controller/clusterblueprint/{removal,upgrade}.go`**, `pkg/controller/clusterrollout/operations.go` | the Tenant's and the cluster's side |
| `pkg/resourcekeeper/options.go` and its `gc.go` | `WaitGCOption`, `KeepGCOption` and `MovedGCOption`: garbage collection asks before it deletes |
| `pkg/workflow/providers/{operation,access}/` | the CUE packages `vela/operation` and `vela/access` |
| `pkg/auth/{stepuser,review}.go` | requests made as the step's account, and a check of every request that leaves the hub |
| `pkg/crate/operations.go`, `pkg/crate/service/operations.go` | the `operations/` folder of a crate |
| `pkg/access/roles/operations.go` | the roles made for each template |
| `pkg/apiserver/views/operationtemplates.go` | what a person may run, for the CLI and VelaUX |
| `references/cli/operation*.go`, `delete_held.go`, `addon_{removal,upgrade}.go` | `vela op`, and what `vela delete` and the addon commands say of a held change |
| `vela-templates/definitions/internal/workflowstep/` | the shipped steps |
| `charts/vela-core/operation-templates/`, `templates/{operations,workflow-controls}.yaml` | the shipped templates and accounts |

## The order to build it in

Each step can be tried on its own before the next.

1. **The kinds**, `pkg/oam/operation`'s `target.go` and `parameters.go`, the gate and the chart's switch. A template can be applied.
2. **The mutating webhook, then the validating one**, with `spec` immutable and `spec.invoker` stamped. Do this before the controller: an Operation nobody checked must never run.
3. **The controller**, for one cluster and one scope: snapshot, target, context, engine, status. Then its finalizer and `SetupTearDown`.
4. **Identity** (`runAs`), with the default account.
5. **Requests**: `status.request`, the attempts, restart with `idempotent`. Then recording an unsafe step before it runs.
6. **Leases**, then several clusters.
7. **Expressions, sources, `forEach`**.
8. **Approval, delay, start suspended, sessions**.
9. **Dispatch**, then roles for templates, and `requireDirectGrant`.
10. **`write-status`, the workflow controls and `suspendTargetReconciliation`**.
11. **Hooks**: migration, then removal of an Application and an addon, then of a component, then upgrades. The Tenant's and the cluster's come with their own KEPs.
12. **Crates**, the CLI and VelaUX, which can start as soon as step 5 is done.

## Turning it on

The switches are [in the KEP](README.md#the-switches). What each does as KubeVela starts:

```go
// cmd/core/app/server.go
// checkOperations refuses to run with EnableOperations on where an Operation could be created without the webhook being
// asked: it is the webhook alone that checks who may run one. A worker shard serves no webhook, since the master shard
// does for every shard.
func checkOperations(enabled, workerShard bool, webhook *config.WebhookConfig) error {
	if enabled {
		if err := checkOperationIdentity(); err != nil {
			return err
		}
	}
	const why = ": the webhook is what checks who may run an Operation, and against what"
	switch {
	case !enabled || workerShard:
		return nil
	case !webhook.UseWebhook:
		return errors.New("the EnableOperations feature gate needs --use-webhook" + why +
			". Turn the webhook on (admissionWebhooks.enabled in the chart) or the gate off (operations.enabled)")
	case webhook.FailurePolicy == string(admissionregistrationv1.Ignore):
		return errors.New("the EnableOperations feature gate does not go with --webhook-failure-policy=Ignore" + why +
			". Set the failure policy to Fail (admissionWebhooks.failurePolicy in the chart) or turn the gate off (operations.enabled)")
	}
	return nil
}

// checkOperationIdentity refuses to run where an Operation's steps could have nobody to run as but the controller, or
// the depth they may dispatch to makes no sense.
func checkOperationIdentity() error {
	authenticate := utilfeature.DefaultMutableFeatureGate.Enabled(features.AuthenticateOperation)
	switch {
	case oamoperation.MaxDepth < 0:
		return fmt.Errorf("--operation-max-depth must be >= 0, got %d", oamoperation.MaxDepth)
	case utilfeature.DefaultMutableFeatureGate.Enabled(features.OperationsRunAsInvoker) && !authenticate:
		return errors.New("the OperationsRunAsInvoker feature gate needs AuthenticateOperation, which is what lets an Operation run as its invoker")
	case oamoperation.DefaultServiceAccount == "" && !authenticate && !oamoperation.ProjectsRunSteps():
		return errors.New("the EnableOperations feature gate needs --default-operation-service-account (operations.defaultServiceAccount in the chart): " +
			"the account steps run as when their template names none")
	}
	return nil
}
```

With the gate off, the controller still starts if the CRD is there, with `TearDownOnly`. An Operation has a finalizer only its controller takes off, so without that a deleted Operation, and its namespace, would never go.

The chart's own values and objects, as they are:

```yaml
{{- with .Values.operations | default dict }}
{{- if and .enabled .defaultServiceAccount }}
{{- /* What an Operation's steps run as when their template, in this namespace, names no account. */}}
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{ .defaultServiceAccount }}
  namespace: {{ $.Release.Namespace }}
  labels:
    {{- include "kubevela.labels" $ | nindent 4 }}
automountServiceAccountToken: false
{{- with .defaultServiceAccountRules }}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: {{ include "kubevela.fullname" $ }}:operations
  labels:
    {{- include "kubevela.labels" $ | nindent 4 }}
rules:
  {{- toYaml . | nindent 2 }}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: {{ include "kubevela.fullname" $ }}:operations
  labels:
    {{- include "kubevela.labels" $ | nindent 4 }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: {{ include "kubevela.fullname" $ }}:operations
subjects:
  - kind: ServiceAccount
    name: {{ $.Values.operations.defaultServiceAccount }}
    namespace: {{ $.Release.Namespace }}
{{- end }}
{{- end }}
{{- end }}
```

```yaml
{{- $operations := (.Values.operations | default dict).enabled }}
{{- if or .Values.tenancy.enabled $operations }}
# vela-workflow-controls (KEP-2.37): the account the workflow controls' OperationTemplates run as. With tenancy the Tenant
# controller binds it in each project that may use the controls; without, it may control any Application's workflow, and
# who does so is up to who may invoke the templates. KubeVela impersonates it, so it needs no token.
apiVersion: v1
kind: ServiceAccount
metadata:
  name: vela-workflow-controls
  namespace: {{ include "systemDefinitionNamespace" . }}
automountServiceAccountToken: false
{{- end }}
{{- if and $operations (not .Values.tenancy.enabled) }}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: {{ include "kubevela.fullname" . }}:workflow-controls
  labels:
    {{- include "kubevela.labels" . | nindent 4 }}
rules:
  - apiGroups: ["core.oam.dev"]
    resources: ["applications"]
    verbs: ["get"]
  - apiGroups: ["core.oam.dev"]
    resources: ["applications/status"]
    verbs: ["get", "patch", "update"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: {{ include "kubevela.fullname" . }}:workflow-controls
  labels:
    {{- include "kubevela.labels" . | nindent 4 }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: {{ include "kubevela.fullname" . }}:workflow-controls
subjects:
  - kind: ServiceAccount
    name: vela-workflow-controls
    namespace: {{ include "systemDefinitionNamespace" . }}
{{- end }}
```

```yaml
operations:
  enabled: false
  defaultServiceAccount: vela-operations
  defaultServiceAccountRules:
    - apiGroups: [""]
      resources: ["pods", "pods/log", "services", "events"]
      verbs: ["get", "list", "watch"]
    - apiGroups: ["batch"]
      resources: ["jobs", "cronjobs"]
      verbs: ["get", "list", "watch"]
    - apiGroups: ["apps"]
      resources: ["deployments", "statefulsets", "daemonsets", "replicasets"]
      verbs: ["get", "list", "watch"]
    - apiGroups: ["core.oam.dev"]
      resources: ["applications"]
      verbs: ["get", "list", "watch"]
  maxDepth: 3
  requireDirectGrant: false
  authenticate: false
  runAsInvoker: false
```

`helm install` fails with `operations.enabled` where `admissionWebhooks.enabled` is off, or its `failurePolicy` is `Ignore`, for the reason the server gives above.

### Webhooks

All of them have `failurePolicy: Fail` and `sideEffects: None`, but for the one on deletes. A path is written in three places, the Go registration, the chart and `hack/debug-webhook-setup.sh`, and `pkg/webhook/core.oam.dev/register_paths_test.go` compares them.

| Path | On |
|---|---|
| `/mutating-core-oam-dev-v2alpha1-operations` | CREATE `operations`, UPDATE `operations/status` |
| `/mutating-core-oam-dev-v2alpha1-operationtemplates` | CREATE and UPDATE `operationtemplates` |
| `/validating-core-oam-dev-v2alpha1-operations` | CREATE and UPDATE `operations` and `operations/status` |
| `/validating-core-oam-dev-v2alpha1-operationtemplates` | CREATE and UPDATE `operationtemplates` |
| `/validating-core-oam-dev-v1beta1-clusterremovals` | UPDATE `spokeclusters`, only where a match condition says the update takes `cluster.oam.dev/removal` off |
| `/validating-core-oam-dev-v1beta1-deletions` | DELETE `applications`, `tenants`, `projects` and `spokeclusters`. It writes down who asked, so it has `failurePolicy: Ignore` and `sideEffects: NoneOnDryRun` |
| `/mutating-core-oam-dev-v1beta1-versionchanges` | CREATE and UPDATE `tenants`, `tenantblueprints` and `spokeclusters`, only where a match condition says the version changes |

The rest ride on the Application's own webhooks.

## Admission

```mermaid
flowchart TB
    C["CREATE Operation"] --> M["mutating: stamps the invoker and the person<br/>behind a role, fills in the clusters"]
    M --> K{"what is it?"}
    K -->|"a change: migration,<br/>removal, upgrade"| KV["only KubeVela's own account,<br/>and only as it would write it"]
    K -->|"a child"| CH["only KubeVela, and only<br/>what its parent dispatches"]
    K -->|"a person's"| T["find the template, and<br/>all it can dispatch"]
    T --> G["may they: invoke the template,<br/>operate the target, operate each cluster"]
    G --> TA["was the template taken<br/>away from the project"]
    TA --> H["a hook, or one that<br/>dispatches what is broken: refused"]
    H --> I["whom the steps act as, and what<br/>they lack of runAs.requires"]
    I --> F["parameters, target,<br/>labels, clusters"]
    F --> OK["admitted, with warnings: who it<br/>waits for, and who has to approve"]
```

The order matters. **Somebody who may not run a template learns nothing of the target**, so the target is looked at last. **Under `--access-mode=audit`** a refusal about grants becomes a warning, while one about identity stays a refusal, since the run could not finish.

```go
// pkg/webhook/core.oam.dev/v2alpha1/operation/operation.go
// mayRun is what refusals says, or, to somebody it refuses nothing, that tmpl is not to be run by anybody.
func (v *Validator) mayRun(ctx context.Context, req admission.Request, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate, reached []*v2alpha1.OperationTemplate) (field.ErrorList, error) {
	refusals, err := v.refusals(ctx, req, op, tmpl, reached)
	if err != nil || len(refusals) > 0 {
		return refusals, err
	}
	why, err := oamoperation.TakenAway(ctx, v.Client, tmpl)
	if err != nil || why == "" {
		return nil, err
	}
	return field.ErrorList{field.Forbidden(field.NewPath("spec", "template"), why)}, nil
}

// underMode is what is left of refusals under --access-mode, and the warnings audit makes of the rest.
func underMode(refusals field.ErrorList) (field.ErrorList, []string) {
	if access.AccessMode != access.ModeAudit {
		return refusals, nil
	}
	var warnings []string
	for _, r := range refusals {
		warnings = append(warnings, "--access-mode=enforce would refuse "+r.Error())
	}
	return nil, warnings
}

// identity is why op has nobody to run as, or what whoever it has lacks of what the template requires. It is refused
// under audit too: it could not finish.
func (v *Validator) identity(ctx context.Context, ns string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, []metav1.StatusCause, error) {
	at := field.NewPath("spec", "template")
	who, err := oamoperation.RunsAs(ctx, ns, tmpl.Namespace, tmpl.Spec.RunAs, op.Spec.Invoker)
	if errors.Is(err, oamoperation.ErrProjectNotRead) {
		return nil, nil, err
	}
	if err != nil {
		return field.ErrorList{field.Forbidden(at, err.Error())}, nil, nil
	}
	lacks, err := oamoperation.Lacks(ctx, v.Client, ns, who, tmpl.Spec.RunAs)
	if err != nil || len(lacks) == 0 {
		return nil, nil, err
	}
	causes := make([]metav1.StatusCause, len(lacks))
	for i, l := range lacks {
		causes[i] = metav1.StatusCause{Type: oamoperation.CauseLacksAccess, Field: at.String(), Message: l}
	}
	return field.ErrorList{field.Forbidden(at, fmt.Sprintf("OperationTemplate %s/%s runs as %s, which may not in %s: %s",
		tmpl.Namespace, tmpl.Name, who.GetName(), ns, strings.Join(lacks, ", ")))}, causes, nil
}

// refusals are the checks of KEP-2.37 the invoker fails, for op and for all it may dispatch, which reached is. Whoever is
// told a template is not there is told nothing else.
//
// Of a migration, or the removal of an Application or a component, only the Application and the clusters are asked about: its template is
// granted to nobody, and whoever may change the Application, or delete it, sets off as much.
func (v *Validator) refusals(ctx context.Context, req admission.Request, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate, reached []*v2alpha1.OperationTemplate) (field.ErrorList, error) {
	if op.Spec.Removal != nil && op.Spec.Removal.Application == nil && op.Spec.Removal.Component == nil {
		return v.changerRefusals(ctx, req, op, "delete")
	}
	if op.Spec.Upgrade != nil {
		return v.changerRefusals(ctx, req, op, "update")
	}
	ns, who, spec := req.Namespace, req.UserInfo.Username, field.NewPath("spec")
	ask, err := v.asker(ctx, req)
	if err != nil {
		return nil, err
	}
	var errs field.ErrorList
	hook := oamoperation.OfAChange(op)
	if !hook {
		refusal, err := v.mayUse(ctx, req, ask, access.VerbInvoke, op, tmpl)
		switch {
		case err != nil:
			return nil, err
		case refusal != nil && refusal.Type == field.ErrorTypeNotFound:
			return field.ErrorList{refusal}, nil
		case refusal != nil:
			errs = append(errs, refusal)
		}
	}
	if op.Spec.Target.OfApplication() {
		app, verb := op.Spec.Target.ApplicationName(), access.VerbOperate
		for _, t := range append([]*v2alpha1.OperationTemplate{tmpl}, reached...) {
			if worst, err := irreversible(t); err != nil {
				return nil, err
			} else if worst && !hook {
				verb = access.VerbOperateIrreversible
			}
		}
		ok, err := ask(verb, "applications", app)
		if err != nil {
			return nil, err
		}
		if !ok {
			// Where the target is dispatched, which the clusters may tell, is not for them to know.
			return append(errs, field.Forbidden(spec.Child("target"), fmt.Sprintf("%s may not %s on Application %s in %s", who, verb, app, ns))), nil
		}
	}
	for i, c := range op.Spec.Clusters {
		ok, err := ask(access.VerbOperate, oamoperation.ClusterResource, c)
		if err != nil {
			return nil, err
		}
		if !ok {
			errs = append(errs, field.Forbidden(spec.Child("clusters").Index(i), oamoperation.NotOnCluster(who, c, ns)))
		}
	}
	if tmpl.Spec.Attach.Once() && op.Spec.Target != nil {
		away, err := v.unasked(ctx, ns, op)
		if err != nil {
			return nil, err
		}
		for _, c := range away {
			ok, err := ask(access.VerbOperate, oamoperation.ClusterResource, c)
			if err != nil {
				return nil, err
			}
			if !ok {
				errs = append(errs, field.Forbidden(spec.Child("target"), fmt.Sprintf("%s may not operate on cluster %s, which Application %s is in, for %s",
					who, c, op.Spec.Target.ApplicationName(), ns)))
			}
		}
	}
	if hook {
		return errs, nil
	}
	below, err := childRefusals(ask, ns, who, op, tmpl, reached)
	return append(errs, below...), err
}
```

An update of `spec` is refused, by the CRD and by the webhook, since Helm never updates a CRD it has installed. An update of `status` by anybody but KubeVela may change `status.request` and nothing else, [below](#acting-on-a-run).

A template is checked when it is written, all of its problems at once. If its spec is unchanged it is let through, so a rule added later does not stop a label being changed on an old one. What is checked: that parameters compile; that selectors, the hook and `runAs` fit the scope; that each step's type exists, may run in an Operation and reads only sources it declares; that each `if` and expression compiles against what an Operation offers; that what it dispatches exists, fits, doesn't come back to itself and isn't too deep; and that its author holds `use` on the account it names, and may use each step's and each source's definition: a `get` on it, or the project's own `use` where the access model is on.

## The Operation controller

One reconcile takes a run as far as it goes for now, and comes back in 5 seconds while it runs or is `Pending`, in 2 while children are ending, and in 30, or when its approval lapses, while it is suspended. A run stopped half way through an unsafe step sets no timer: only a request brings it back.

```mermaid
flowchart TB
    G["read the Operation live, past the cache"] --> D{"being deleted?"}
    D -->|yes| TD["end the run, its children, its Leases,<br/>then take the finalizer off"]
    D -->|no| Q{"status.request?"}
    Q -->|yes| A["carry it out and record it,<br/>in a write of its own"]
    Q -->|no| H
    A --> H["has its hook's timeout passed?"]
    H --> O{"over?"}
    O -->|yes| F["finish: children, Leases, TTL"]
    O -->|no| S{"status.starting?"}
    S -->|yes| X["KubeVela stopped during an unsafe step:<br/>suspend, and say so"]
    S -->|no| N{"approval lapsed, or<br/>role session over?"}
    N -->|yes| F
    N -->|no| T["first time: copy the template, the children's<br/>and the definitions; resolve parameters"]
    T --> R["resolve the target, take the Leases,<br/>wait for the start"]
    R --> W["each cluster in turn: write what the last did,<br/>then run what can run"]
    W --> F2["conclude, and write the status"]
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/operation_controller.go
// advance takes op, which hook has a change wait for until at, as far as it goes for now.
func (r *Reconciler) advance(logCtx monitorContext.Context, op *v2alpha1.Operation, hook *v2alpha1.OperationHook, at *time.Time) (ctrl.Result, error) {
	read := op.DeepCopy()
	if at != nil && due(op, hook) && !time.Now().Before(*at) {
		expire(op, hook)
	}
	if op.IsTerminal() {
		return r.finish(logCtx, read, op)
	}
	if controllerutil.AddFinalizer(op, v2alpha1.OperationFinalizer) {
		if err := r.Patch(logCtx, op, client.MergeFromWithOptions(read, client.MergeFromWithOptimisticLock{})); err != nil {
			return ctrl.Result{}, err
		}
		read = op.DeepCopy()
	}
	if len(op.Status.Starting) > 0 {
		return r.cutShort(logCtx, read, op)
	}
	if lapsed(op) {
		workflowoperation.Lapse(op)
		return r.finish(logCtx, read, op)
	}
	if why, err := r.sessionOver(logCtx, op); err != nil {
		return ctrl.Result{}, err
	} else if why != "" {
		workflowoperation.Cancel(op, why)
		return r.finish(logCtx, read, op)
	}

	// The template comes first: its scope decides whether a target is required at all.
	if op.Status.Template == nil {
		if op.Spec.Invoker == nil {
			return r.fail(logCtx, read, op, errors.New("the Operation names no invoker, so it was created while KubeVela's webhook was not asked, and nobody checked it"))
		}
		if len(op.Spec.Clusters) == 0 {
			return r.fail(logCtx, read, op, errors.New("the Operation names no clusters, so it was created while KubeVela's webhook was not asked, and nobody checked where it may run"))
		}
		if err := r.settle(logCtx, op); err != nil {
			if errors.Is(err, oamutil.ErrDefinitionNotRecorded) {
				return r.wait(logCtx, read, op, err)
			}
			return r.failOrRetry(logCtx, read, op, err)
		}
	}
	return r.run(logCtx, read, op)
}

// run takes op's target and does what it can of op's steps, which are settled.
func (r *Reconciler) run(logCtx monitorContext.Context, read, op *v2alpha1.Operation) (ctrl.Result, error) {
	kept, err := opoperation.ReadDefinitions(op.Status.Definitions)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}
	defs, err := stepDefinitions(op, kept)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}

	target, err := r.resolveTarget(logCtx, op, &op.Status.Template.Spec)
	if err != nil {
		if errors.Is(err, opoperation.ErrNoTarget) {
			workflowoperation.LoseTarget(op, err.Error())
		}
		return r.failOrRetry(logCtx, read, op, err)
	}

	heldBy, where, err := r.acquire(logCtx, op)
	if err != nil {
		return ctrl.Result{}, err
	}
	if heldBy != "" {
		// Those taken before it are given up when op ends, whether or not it ever starts.
		setCondition(op, v2alpha1.OperationConditionLeaseHeld, false, "Waiting", "")
		op.Status.WaitsFor = &v2alpha1.OperationWaitsFor{Operation: heldBy, Cluster: where}
		why := fmt.Errorf("waiting for operation %s, which has the same target", heldBy)
		if len(op.Spec.Clusters) > 1 {
			why = fmt.Errorf("%w in cluster %s", why, where)
		}
		return r.wait(logCtx, read, op, why)
	}
	started, err := begin(op, target)
	if err != nil {
		return r.fail(logCtx, read, op, err)
	}
	if started {
		if err := r.record(logCtx, read, op); err != nil {
			return ctrl.Result{}, err
		}
		read = op.DeepCopy()
	}

	stepCtx, err := r.stepContext(logCtx.GetContext(), op, target, defs)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}
	logCtx.SetContext(stepCtx)
	gate, err := r.approvalGate(logCtx.GetContext(), op, target)
	if err != nil {
		return r.failOrRetry(logCtx, read, op, err)
	}

	if left := untilStart(op, gate); left > 0 {
		op.Status.Phase = v2alpha1.OperationPhaseSuspended
		op.Status.Message = fmt.Sprintf("starts at %s: terminate it to cancel, or resume it to start now", op.Status.StartsAt.UTC().Format(time.RFC3339))
		if !equality.Semantic.DeepEqual(read.Status, op.Status) {
			if err := r.record(logCtx, read, op); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{RequeueAfter: min(left, suspendedRequeueInterval)}, nil
	}

	failFast := op.Status.Template.Spec.OnClusterFailure == v2alpha1.OperationClusterFailureFailFast
	down := r.disconnected(logCtx, op)
	for i := range op.Status.Workflows {
		if opoperation.WorkflowOver(&op.Status.Workflows[i]) {
			continue
		}
		// What one cluster did is on record before the next begins, so a stop leaves only one in doubt.
		if !equality.Semantic.DeepEqual(read.Status, op.Status) {
			conclude(op, gate)
			if err := r.record(logCtx, read, op); err != nil {
				return ctrl.Result{}, err
			}
			read = op.DeepCopy()
			if op.Status.Request != nil {
				// Somebody asked for something meanwhile, which comes first.
				return ctrl.Result{RequeueAfter: time.Second}, nil
			}
		}
		ws := &op.Status.Workflows[i]
		gate.enter(ws.Cluster, func(step string) error { return r.starting(logCtx, read, ws.Cluster, step) })
		if ws.StartTime.IsZero() && down[ws.Cluster] {
			workflowoperation.End(op, ws, workflowv1alpha1.WorkflowStateFailed, workflowoperation.StatusReasonDisconnected, "not run, since the cluster is disconnected")
		} else if err := r.runIn(logCtx, op, ws, target, defs, gate); err != nil {
			logCtx.Error(err, "run operation", "cluster", ws.Cluster)
			if ws.Message = err.Error(); ws.Phase == "" {
				ws.Phase = workflowv1alpha1.WorkflowStateInitializing
			}
			if !opoperation.Passing(err) {
				workflowoperation.End(op, ws, workflowv1alpha1.WorkflowStateFailed, wfTypes.StatusReasonTerminate, err.Error())
			}
		}
		noteFirstStep(op, ws, gate)
		if failFast && ws.Phase != workflowv1alpha1.WorkflowStateSucceeded {
			if opoperation.WorkflowOver(ws) {
				stopRest(op, ws.Cluster)
			}
			break
		}
	}

	conclude(op, gate)
	if op.IsTerminal() {
		return r.finish(logCtx, read, op)
	}
	if _, err := r.endChildren(logCtx, op); err != nil {
		// The next look finds them as they are.
		logCtx.Error(err, "end the Operations of steps that are over")
	}
	if err := r.record(logCtx, read, op); err != nil {
		return ctrl.Result{}, err
	}
	if op.Status.Phase == v2alpha1.OperationPhaseSuspended {
		return ctrl.Result{RequeueAfter: untilLapse(op, suspendedRequeueInterval)}, nil
	}
	return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
}

// runIn does what it can of op's steps in ws's cluster. An error is about the cluster or what is in it, and leaves the
// other clusters be.
func (r *Reconciler) runIn(logCtx monitorContext.Context, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus,
	target *resolvedTarget, defs map[string]*v1beta1.WorkflowStepDefinition, gate *approvalGate) error {
	dispatcher := &dispatcher{Reconciler: r, ctx: logCtx.GetContext(), op: op, ws: ws, target: target, late: map[string]bool{}}
	stepCtx := oamprovidertypes.WithDispatchOperations(logCtx.GetContext(), dispatcher.dispatch)
	stepCtx = oamprovidertypes.WithControlWorkflow(stepCtx, r.workflowControl(logCtx.GetContext(), op))
	stepCtx = oamprovidertypes.WithWriteStatus(stepCtx, r.statusWriter(logCtx.GetContext(), op, ws.Cluster))
	migrated := false
	stepCtx = oamprovidertypes.WithMigrateComponent(stepCtx, migration(op, func() { migrated = true }))
	stepCtx = oamprovidertypes.WithRemoveTarget(stepCtx, r.removal(logCtx.GetContext(), op))
	stepCtx = oamprovidertypes.WithUpgradeTarget(stepCtx, r.upgrade(logCtx.GetContext(), op))
	logCtx.SetContext(stepCtx)
	if gone, err := r.goneFrom(stepCtx, op, target, ws.Cluster); err != nil {
		return err
	} else if gone != "" {
		workflowoperation.End(op, ws, workflowv1alpha1.WorkflowStateFailed, workflowoperation.StatusReasonTargetDeleted, gone)
		return nil
	}
	if ws.Suspend && ws.StartTime.IsZero() {
		// The engine takes a workflow that has not started for one nobody suspended.
		ws.Phase = workflowv1alpha1.WorkflowStateSuspending
		return nil
	}

	pCtx, err := buildProcessContext(stepCtx, op, ws, target)
	if err != nil {
		return err
	}
	expressions, err := r.expressions(stepCtx, op, ws, pCtx)
	if err != nil {
		return err
	}
	instance := buildWorkflowInstance(op, ws)
	executor.InitializeWorkflowInstance(instance)

	runners, err := wfgenerator.GenerateRunners(logCtx, instance, wfTypes.StepGeneratorOptions{
		Compiler:       providers.DefaultCompiler.Get(),
		ProcessCtx:     pCtx,
		TemplateLoader: template.NewWorkflowStepTemplateRevisionLoader(opoperation.HoldStepDefinitions(op, defs), r.Client.RESTMapper()),
		Expressions:    expressions,
	})
	if err != nil {
		return err
	}
	runners = dispatcher.untilTimeout(gate.guard(withFreshTarget(runners, func() error {
		if migrated {
			if err := r.moved(stepCtx, op, ws, target, pCtx); err != nil {
				return err
			}
			migrated = false
		}
		return target.fill(stepCtx, pCtx, ws)
	})))

	phase, execErr := executor.New(instance).ExecuteRunners(logCtx, runners)
	*ws = operationWorkflowStatusFromEngine(instance.Status, *ws)
	// The engine leaves both to whoever runs it.
	ws.Phase = phase
	ws.Finished = opoperation.WorkflowOver(ws)
	if execErr != nil {
		logCtx.Error(execErr, "execute operation workflow", "cluster", ws.Cluster)
		ws.Message = execErr.Error()
	}
	return nil
}
```

What is easy to miss in those three:

- **The first read is live.** The cache may still have the status from before this controller's own last write, and a step would run twice.
- **A cluster's result is written before the next cluster begins**, so that if KubeVela stops, one cluster at most is in doubt.
- **An error is put on the cluster, not the Operation**, unless it is about reaching something, in which case it is tried again (`Passing`, below).
- **A cluster known to be down fails at once only when there are others**, which it would hold up. A run on that cluster alone may be what repairs it.
- **`status.template` is the copy it runs.** Nothing read after it is set comes from the live template.

```go
// pkg/oam/operation/passing.go
// Passing reports whether err is about reaching what KubeVela reads rather than about what was asked of it.
func Passing(err error) bool {
	var several utilerrors.Aggregate
	if errors.As(err, &several) {
		return slices.ContainsFunc(several.Errors(), Passing)
	}
	var network net.Error
	var answered kerrors.APIStatus
	if errors.As(err, &answered) && answered.Status().Code >= http.StatusInternalServerError {
		return true
	}
	return errors.As(err, &network) || errors.Is(err, ErrProjectNotRead) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		kerrors.IsServerTimeout(err) || kerrors.IsTimeout(err) || kerrors.IsTooManyRequests(err) ||
		kerrors.IsServiceUnavailable(err) || kerrors.IsInternalError(err)
}
```

What starts a run is settled once, and written before any step:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/start.go
// settle records in op's status what every later reconcile and restart runs from: the template, the definitions its steps
// and sources stand for, the parameters, and who the steps act as.
func (r *Reconciler) settle(ctx context.Context, op *v2alpha1.Operation) error {
	tmpl, below, defs, err := r.takeTemplates(ctx, op)
	if err != nil {
		return err
	}
	params, err := opoperation.ResolveParameters(tmpl.Spec.Parameters, op.Spec.Parameters)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return errors.Wrap(err, "record the parameters")
	}
	op.Status.Template, op.Status.ChildTemplates, op.Status.Definitions = tmpl, below, defs
	who, err := opoperation.RunsAs(ctx, op.Namespace, tmpl.Namespace, tmpl.Spec.RunAs, op.CurrentInvoker())
	if err != nil {
		return errors.Wrap(err, "find who the steps run as")
	}
	op.Status.Resolved = &v2alpha1.OperationResolved{RunAs: who.GetName()}
	if params != nil {
		op.Status.Resolved.Parameters = &runtime.RawExtension{Raw: raw}
	}
	return nil
}
```

The target is read as it was **deployed**: its Application is parsed from the latest ApplicationRevision, which has the definitions it was rendered with, and a component is read as each cluster's override policies have it. `context` is filled in again before every step, so that a step sees what the one before it did:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/generator.go
func withFreshTarget(runners []wfTypes.TaskRunner, refresh func() error) []wfTypes.TaskRunner {
	ran, out := false, make([]wfTypes.TaskRunner, len(runners))
	for i, r := range runners {
		out[i] = freshRunner{TaskRunner: r, ran: &ran, refresh: refresh}
	}
	return out
}

// Run implements wfTypes.TaskRunner.
func (r freshRunner) Run(ctx wfContext.Context, options *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	if *r.ran {
		if err := r.refresh(); err != nil {
			return workflowv1alpha1.StepStatus{}, nil, err
		}
	}
	*r.ran = true
	return r.TaskRunner.Run(ctx, options)
}

// fill writes what is read of the target cluster, or of the target component's live objects in ws's cluster, into pCtx, replacing what an earlier
// fill wrote.
func (t *resolvedTarget) fill(ctx context.Context, pCtx process.Context, ws *v2alpha1.OperationWorkflowStatus) error {
	if t != nil && t.cluster != nil {
		return t.fillCluster(ctx, pCtx)
	}
	if t == nil || t.component == nil {
		return nil
	}
	// Spelt as they were at dispatch, since that is how the objects are found again.
	cluster, namespace := ws.Cluster, ws.Namespace
	if p := t.in(ws.Cluster); p != nil {
		cluster = p.Recorded
	}
	ran := t.app.Status.Workflow
	if ran != nil && ran.AppRevision != t.handler.CurrentAppRevision().Name {
		// It is of a revision other than the one the target is read as.
		ran = nil
	}
	if namespace == t.app.Namespace {
		namespace = ""
	}
	var (
		comp    common.ApplicationComponent
		err     error
		healthy bool
		status  *common.ApplicationComponentStatus
		output  *unstructured.Unstructured
		outputs []*unstructured.Unstructured
	)
	if t.op != nil {
		part, err := opoperation.PartOf(ctx, t.client, t.app, t.op, !t.migrated)
		if err != nil {
			return err
		}
		if part == nil {
			if m := t.op.Spec.Migration; m != nil {
				return fmt.Errorf("%s is no longer to be migrated to %s", m.Part, m.To)
			}
			return fmt.Errorf("%s is no longer to be removed", opoperation.PartLeaving(t.op))
		}
		if comp, status, output, outputs, err = t.handler.ReadPart(ctx, t.appParser, t.appFile, part); err != nil {
			return errors.Wrapf(err, "read %s", part.Path)
		}
	} else if comp, err = multicluster.DeployedComponent(ctx, t.client, t.appFile, ran, *t.component, ws.Cluster, ws.Namespace); err != nil {
		return errors.Wrapf(err, "find what component %s is in cluster %s", t.component.Name, ws.Cluster)
	} else if healthy, status, output, outputs, err = t.handler.CheckComponentHealth(t.appParser, t.appFile)(ctx, comp, nil, cluster, namespace); err != nil {
		return errors.Wrapf(err, "read component %s", comp.Name)
	}
	if status == nil {
		status = &common.ApplicationComponentStatus{Healthy: healthy}
	}
	details := t.handler.StatusDetails(comp.Name)
	if details == nil {
		details = map[string]interface{}{}
	}
	params, err := util.RawExtension2Map(comp.Properties)
	if err != nil {
		return errors.Wrapf(err, "read the properties of component %s", comp.Name)
	}
	if params == nil {
		params = map[string]interface{}{}
	}
	fields := map[string]interface{}{
		velaprocess.ContextComponentName:   comp.Name,
		velaprocess.ContextComponentType:   comp.Type,
		velaprocess.ContextComponentParams: params,
		velaprocess.ContextStatus: map[string]interface{}{
			"healthy": status.Healthy, "message": status.Message, "details": details,
		},
	}
	if output != nil && output.Object != nil {
		fields[velaprocess.OutputFieldName] = output.Object
		fields[velaprocess.ContextCompRevisionName] = output.GetLabels()[oam.LabelAppComponentRevision]
	}
	// Each output keeps the name its template or trait gave it.
	named := make(map[string]interface{}, len(outputs))
	for _, o := range outputs {
		if o == nil {
			continue
		}
		key := o.GetLabels()[oam.TraitResource]
		if key == "" {
			key = o.GetName()
		}
		named[key] = o.Object
	}
	fields[velaprocess.OutputsFieldName] = named
	if _, ok := fields[velaprocess.OutputFieldName]; !ok {
		pCtx.RemoveData(velaprocess.OutputFieldName)
	}
	for key, value := range fields {
		pCtx.PushData(key, value)
	}
	return nil
}
```

The status is written with its own retries, and goes on when the reconcile's context is cancelled, as what a step did must not be lost:

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/request.go
// record writes how op's status differs from read, whatever else was written since: a request made while the steps ran
// must neither be lost nor cost the record of what they did. It tries for a while, and on past KubeVela being told to
// stop, since the steps cannot be asked again.
func (r *Reconciler) record(ctx context.Context, read, op *v2alpha1.Operation) error {
	summarise(op)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	want := op.DeepCopy()
	return retry.OnError(recordBackoff, opoperation.Passing, func() error {
		want.DeepCopyInto(op)
		return r.Status().Patch(ctx, op, client.MergeFrom(read))
	})
}
```

What wakes it is a request on its own Operation, and a child's change. The Application it targets and a Lease it waits for are not watched: it looks at them each time it comes back.

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/operation_controller.go
// asksSomething passes over the writes of the Reconciler itself, which comes back in its own time. A rollout that has applied
// what a migration waits for asks for a look at it.
func asksSomething(e event.UpdateEvent) bool {
	was, ok := e.ObjectOld.(*v2alpha1.Operation)
	is, ok2 := e.ObjectNew.(*v2alpha1.Operation)
	return !ok || !ok2 || was.Generation != is.Generation || was.DeletionTimestamp.IsZero() != is.DeletionTimestamp.IsZero() ||
		is.Status.Request != nil && !equality.Semantic.DeepEqual(was.Status.Request, is.Status.Request) ||
		!equality.Semantic.DeepEqual(was.Status.Migration, is.Status.Migration)
}

// childMoved passes over the changes to a child that its parent has no use for.
func childMoved(e event.UpdateEvent) bool {
	was, ok := e.ObjectOld.(*v2alpha1.Operation)
	is, ok2 := e.ObjectNew.(*v2alpha1.Operation)
	return !ok || !ok2 || was.Status.Phase != is.Status.Phase || was.Status.Message != is.Status.Message
}

// SetupWithManager sets up the controller with the Manager.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v2alpha1.Operation{}, builder.WithPredicates(predicate.Funcs{UpdateFunc: asksSomething})).
		Owns(&v2alpha1.Operation{}, builder.WithPredicates(predicate.Funcs{UpdateFunc: childMoved, CreateFunc: func(event.CreateEvent) bool { return false }})).
		Complete(r)
}
```

## Who the steps are

```go
// pkg/oam/operation/identity.go
// RunsAs is who the steps of an Operation in namespace act as, for invoker, with a template in templateNamespace. It is
// never KubeVela itself: with nobody to act as, it is an error.
func RunsAs(ctx context.Context, namespace, templateNamespace string, runAs *v2alpha1.OperationRunAs, invoker *v2alpha1.OperationInvoker) (user.Info, error) {
	if err := CheckRunAs(runAs); err != nil {
		return nil, err
	}
	if AsInvoker(runAs) {
		if invoker == nil || invoker.User == "" {
			return nil, errors.New("the Operation names no invoker to run as")
		}
		return &user.DefaultInfo{Name: invoker.User, Groups: invoker.Groups}, nil
	}
	if runAs != nil && runAs.ServiceAccountName != "" {
		return serviceAccount(templateNamespace, runAs.ServiceAccountName), nil
	}
	if ProjectsRunSteps() {
		// Applications of the hub's own project act as KubeVela, so ProjectIdentity does not name it.
		if namespace == oam.SystemDefinitionNamespace {
			return serviceAccount(namespace, access.ProjectServiceAccount), nil
		}
		if auth.ProjectIdentity != nil {
			if u, ok := auth.ProjectIdentity(ctx, namespace); ok {
				if u.GetName() == tenancy.UnreadProject {
					return nil, ErrProjectNotRead
				}
				return u, nil
			}
		}
	}
	if DefaultServiceAccount == "" {
		return nil, errors.New("the template names no runAs.serviceAccountName, and no --default-operation-service-account is configured (operations.defaultServiceAccount in the chart)")
	}
	return serviceAccount(templateNamespace, DefaultServiceAccount), nil
}

// RunsAwayAs is who the steps of an Operation in namespace act as on joined clusters, for one that runs as who on the hub,
// or nil for KubeVela's own access. It goes by what an Application there does with its components: they are the project's
// in a project, and somebody's where Applications are authenticated.
func RunsAwayAs(ctx context.Context, namespace string, who user.Info) (user.Info, error) {
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.AuthenticateOperation) {
		return who, nil
	}
	if auth.ProjectIdentity != nil {
		if u, ok := auth.ProjectIdentity(ctx, namespace); ok {
			if u.GetName() == tenancy.UnreadProject {
				return nil, ErrProjectNotRead
			}
			return u, nil
		}
	}
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.AuthenticateApplication) {
		return who, nil
	}
	return nil, nil
}

// Lacks is what runAs.requires lists that who may not do in namespace, each as "<verb> <resource>".
func Lacks(ctx context.Context, c client.Client, namespace string, who user.Info, runAs *v2alpha1.OperationRunAs) ([]string, error) {
	if runAs == nil {
		return nil, nil
	}
	groups := who.GetGroups()
	if ns, _, err := serviceaccount.SplitUsername(who.GetName()); err == nil && len(groups) == 0 {
		// The groups the API server gives an impersonated ServiceAccount, which a review does not add.
		groups = append(serviceaccount.MakeGroupNames(ns), user.AllAuthenticated)
	}
	var lacks []string
	for _, a := range accesses(runAs.Requires) {
		a.Namespace = namespace
		ok, err := auth.UserCan(ctx, c, authnv1.UserInfo{Username: who.GetName(), Groups: groups}, a)
		if err != nil {
			return nil, err
		}
		if !ok {
			lacks = append(lacks, describe(a))
		}
	}
	return lacks, nil
}
```

The identity travels on the request's context. The workflow keeps its own records as KubeVela, and only a step's provider calls are made as the account. On a joined cluster, the client itself asks again before each request, by the path rather than by what the step said:

```go
// pkg/auth/stepuser.go
// WithHubStepUser is WithStepUser for steps that act as u on the hub only. On a joined cluster they act as away, or, where
// it is nil, with KubeVela's own access, as an Application's components do.
func WithHubStepUser(ctx context.Context, u, away user.Info) context.Context {
	return context.WithValue(WithStepUser(ctx, u), awayStepUserKey{}, awayStepUser{away})
}

// clusterAt is the joined cluster a request to p, a clean path, goes to, or "" for one that stays on the hub. It goes by
// the path rather than the cluster on the context, which a step chooses and which may name one while the request stays.
func clusterAt(p string) string {
	rest, ok := strings.CutPrefix(p, gatewayPath)
	if !ok {
		return ""
	}
	cluster, rest, _ := strings.Cut(rest, "/")
	if multicluster.IsLocal(cluster) || (rest != "proxy" && !strings.HasPrefix(rest, "proxy/")) {
		return ""
	}
	return cluster
}

// refusedAt is the API error that a request to p with ctx is answered with in place of being sent, or nil.
func refusedAt(ctx context.Context, p string) (*kerrors.StatusError, error) {
	check, ok := ctx.Value(clusterCheckKey{}).(ClusterCheck)
	if _, named := NamedUserFrom(ctx); !ok || !named {
		return nil, nil
	}
	cluster := clusterAt(path.Clean(p))
	if cluster == "" {
		return nil, nil
	}
	refusal, err := check(multicluster.WithCluster(request.WithUser(ctx, nil), multicluster.Local), cluster)
	if err != nil {
		return nil, fmt.Errorf("ask whether the step may reach cluster %s: %w", cluster, err)
	}
	if refusal == "" {
		return nil, nil
	}
	return kerrors.NewForbidden(schema.GroupResource{Group: clustergatewayconfig.MetaApiGroupName, Resource: "virtualclusters"}, cluster, errors.New(refusal)), nil
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/reach.go
// mayNotUse is why a step of op may not use what, or "".
func (r *Reconciler) mayNotUse(ctx context.Context, op *v2alpha1.Operation, what oamprovidertypes.AccessTo) (string, error) {
	first, err := r.dispatchedFirst(ctx, op)
	if err != nil {
		return "", err
	}
	if opoperation.OfAChange(first) {
		return r.outsideChange(ctx, op, first, what)
	}
	who, ns := op.CurrentInvoker(), op.Namespace
	if who == nil {
		return "the Operation names no invoker", nil
	}
	var verb, resource, refusal string
	name := what.Name
	switch what.Kind {
	case oamprovidertypes.AccessToCluster:
		verb, resource, refusal = access.VerbOperate, opoperation.ClusterResource, opoperation.NotOnCluster(who.User, name, ns)
	case oamprovidertypes.AccessToApplication:
		verb, resource, refusal = access.VerbOperate, "applications", fmt.Sprintf("%s may not operate on Application %s in %s", who.User, name, ns)
	case oamprovidertypes.AccessToOperationTemplate:
		verb, resource, refusal = access.VerbInvoke, "operationtemplates", fmt.Sprintf("%s may not run OperationTemplate %s/%s for %s", who.User, what.Namespace, name, ns)
		name = access.QualifiedName(what.Namespace, name)
	default:
		return "", fmt.Errorf("nobody can be asked about a %s", what.Kind)
	}
	ask, err := opoperation.AskerFor(ctx, r.Client, r.Decider, ns, access.Subject{User: who.User, Groups: who.Groups})
	if err != nil {
		return "", err
	}
	if ok, err := ask(verb, resource, name); err != nil || ok {
		return "", err
	}
	return refusal, nil
}

// outsideChange is why a step of op, which a change came to through first, may not use what, or "".
func (r *Reconciler) outsideChange(ctx context.Context, op, first *v2alpha1.Operation, what oamprovidertypes.AccessTo) (string, error) {
	switch what.Kind {
	case oamprovidertypes.AccessToCluster:
		// KubeVela chose where first runs. Where a child runs is up to the template.
		if slices.Contains(first.Spec.Clusters, what.Name) {
			return "", nil
		}
		in, err := opoperation.ClustersOfChange(ctx, r.Client, first)
		if err != nil || slices.Contains(in, what.Name) {
			return "", err
		}
		return fmt.Sprintf("nobody started it, so it may not reach cluster %s, which what it changes is not in", what.Name), nil
	case oamprovidertypes.AccessToApplication:
		if first.Spec.Target != nil && first.Spec.Target.ApplicationName() == what.Name {
			return "", nil
		}
		return fmt.Sprintf("nobody started it, so it may not operate on Application %s, which it does not change", what.Name), nil
	case oamprovidertypes.AccessToOperationTemplate:
		if slices.ContainsFunc(op.Status.ChildTemplates, func(t v2alpha1.OperationTemplateSnapshot) bool {
			return t.Namespace == what.Namespace && t.Name == what.Name
		}) {
			return "", nil
		}
		return fmt.Sprintf("nobody started it, so it may not run OperationTemplate %s/%s, which its own does not dispatch", what.Namespace, what.Name), nil
	}
	return "", fmt.Errorf("nobody can be asked about a %s", what.Kind)
}
```

An answer is kept for the length of one reconcile, and no longer, so a grant taken away stops a run at its next look. The default account must hold only what the hub's templates need: whoever may invoke one needs none of it themselves.

## Leases

```go
// pkg/oam/operation/lease.go
// Exclusive reports whether op, of a template with spec, runs only when nothing else does against its target.
func Exclusive(op *v2alpha1.Operation, spec *v2alpha1.OperationTemplateSpec) bool {
	return op.Spec.Target != nil && spec.Concurrency != v2alpha1.OperationConcurrencyAllow
}

// LeaseName names the Lease on op's target in cluster, whichever template op is of.
func LeaseName(op *v2alpha1.Operation, cluster string) string {
	t := op.Spec.Target
	// A slash is in none of them, so no two targets join up into one name.
	sum := sha256.Sum256([]byte(strings.Join([]string{op.Namespace, string(t.Kind), t.ApplicationName() + t.Tenant, t.Name, cluster}, "/")))
	return "op-" + hex.EncodeToString(sum[:])[:16]
}

// SameTarget reports whether a and b run against the same thing in some cluster.
func SameTarget(a, b *v2alpha1.Operation) bool {
	return a.Spec.Target != nil && b.Spec.Target != nil && LeaseName(a, "") == LeaseName(b, "") &&
		slices.ContainsFunc(a.Spec.Clusters, func(c string) bool { return slices.Contains(b.Spec.Clusters, c) })
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/lease.go
// acquire takes the Lease on op's target in each cluster op has yet to finish in, or names the Operation that has one of
// them, and where. They are taken by the cluster's name, so that no two Operations hold what the other waits for.
func (r *Reconciler) acquire(ctx context.Context, op *v2alpha1.Operation) (heldBy, cluster string, err error) {
	if !opoperation.Exclusive(op, &op.Status.Template.Spec) {
		return "", "", nil
	}
	clusters := slices.Clone(op.Spec.Clusters)
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; opoperation.WorkflowOver(ws) {
			clusters = slices.DeleteFunc(clusters, func(c string) bool { return c == ws.Cluster })
		}
	}
	slices.Sort(clusters)
	for _, c := range clusters {
		if heldBy, err := r.acquireIn(ctx, op, c); err != nil || heldBy != "" {
			return heldBy, c, err
		}
	}
	return "", "", nil
}

// acquireIn takes the Lease on op's target in cluster, or names the Operation that has it. The Lease is held for as long
// as its holder is there and not over, and never by the clock: after KubeVela was down, a run cut short still has its
// target.
func (r *Reconciler) acquireIn(ctx context.Context, op *v2alpha1.Operation, cluster string) (heldBy string, err error) {
	key := client.ObjectKey{Namespace: op.Namespace, Name: opoperation.LeaseName(op, cluster)}
	now := metav1.NowMicro()
	lease := &coordinationv1.Lease{}
	err = r.APIReader.Get(ctx, key, lease)
	missing := kerrors.IsNotFound(err)
	if err != nil && !missing {
		return "", err
	}
	if !missing {
		who := ptr.Deref(lease.Spec.HolderIdentity, "")
		if who == holder(op) && meta.IsStatusConditionTrue(op.Status.Conditions, v2alpha1.OperationConditionLeaseHeld) {
			return "", nil
		}
		if who != holder(op) {
			name, live, err := r.holds(ctx, op.Namespace, who)
			if err != nil || live {
				return name, err
			}
		}
	}
	lease.Namespace, lease.Name, lease.Labels = key.Namespace, key.Name, opoperation.LeaseLabels(op, cluster)
	lease.OwnerReferences = []metav1.OwnerReference{{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.OperationKind, Name: op.Name, UID: op.UID}}
	lease.Spec = coordinationv1.LeaseSpec{HolderIdentity: ptr.To(holder(op)), AcquireTime: &now, RenewTime: &now}
	// Either write fails if another Operation got there first, and the next look finds out which.
	if missing {
		err = r.Create(ctx, lease)
	} else {
		err = r.Update(ctx, lease)
	}
	return "", err
}

// holds reports whether who still holds its Lease, and its name.
func (r *Reconciler) holds(ctx context.Context, namespace, who string) (string, bool, error) {
	name, uid, _ := strings.Cut(who, "_")
	if name == "" {
		return "", false, nil
	}
	other := &v2alpha1.Operation{}
	if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, other); err != nil {
		return "", false, client.IgnoreNotFound(err)
	}
	return name, string(other.UID) == uid && !other.IsTerminal(), nil
}

func (r *Reconciler) releaseIn(ctx context.Context, op *v2alpha1.Operation, cluster string) error {
	lease := &coordinationv1.Lease{}
	key := client.ObjectKey{Namespace: op.Namespace, Name: opoperation.LeaseName(op, cluster)}
	if err := r.APIReader.Get(ctx, key, lease); err != nil {
		return client.IgnoreNotFound(err)
	}
	if ptr.Deref(lease.Spec.HolderIdentity, "") != holder(op) {
		return nil
	}
	err := r.Delete(ctx, lease, client.Preconditions{UID: &lease.UID, ResourceVersion: &lease.ResourceVersion})
	if kerrors.IsConflict(err) {
		return nil
	}
	return client.IgnoreNotFound(err)
}
```

- **There is no time on a Lease.** A clock can't say whether a failover that waits for a person is over. A Lease is free when its holder is over, gone, or another object of the same name.
- **Clusters are taken in one order**, by name, so two runs can't each hold what the other wants.
- One that waits looks again every 5 seconds and is `Pending`, with `status.waitsFor` naming the other.

## Steps that aren't safe to run twice

A step type is safe to repeat if its definition says `idempotent: true`, a group or loop if all in it are, and `dispatch-operations` if all it can start is. Everything else is **unsafe**: put on record before it runs, tried once, and never run again unless somebody forces it, or resumes a run that stopped half way through it (`status.starting`).

```go
// pkg/oam/operation/repeat.go
// Assess reads what taken's steps are, and what those of the templates it can dispatch, all in children, are.
func Assess(taken *v2alpha1.OperationTemplateSnapshot, children []v2alpha1.OperationTemplateSnapshot) (*Assessment, error) {
	return assess(taken, children, map[client.ObjectKey]bool{})
}

// assess is Assess, below the templates in above: one that is dispatched again under itself adds nothing to them.
func assess(taken *v2alpha1.OperationTemplateSnapshot, children []v2alpha1.OperationTemplateSnapshot, above map[client.ObjectKey]bool) (*Assessment, error) {
	a := &Assessment{Repeatable: Repeatable(taken), dispatched: map[string]childRisk{}}
	if taken == nil {
		return a, nil
	}
	dispatches, err := Dispatches(&taken.Spec)
	if err != nil {
		return nil, err
	}
	key := client.ObjectKey{Namespace: taken.Namespace, Name: taken.Name}
	above[key] = true
	defer delete(above, key)
	for _, d := range dispatches {
		child := TakenChild(taken, children, d.Template)
		if child == nil {
			// The step can start nothing.
			a.dispatched[d.Step] = childRisk{}
			continue
		}
		var risk childRisk
		if !above[client.ObjectKey{Namespace: child.Namespace, Name: child.Name}] {
			c, err := assess(child, children, above)
			if err != nil {
				return nil, fmt.Errorf("step %s: %w", d.Step, err)
			}
			for _, s := range child.Spec.Workflow.Steps {
				risk.unsafe = risk.unsafe || !c.SafeAgain(s.Name, s.Type)
				for _, sub := range s.SubSteps {
					risk.unsafe = risk.unsafe || !c.SafeAgain(sub.Name, sub.Type)
				}
			}
			if !NeedsDirectGrant(&child.Spec) {
				// The child is approved with its parent, before what its rules ask about is known.
				_, risk.needed = c.Held(&child.Spec, nil)
			}
		}
		a.dispatched[d.Step] = risk
	}
	return a, nil
}

// Unrepeatable are the top-level steps of spec that are, or hold, one of a type not in repeatable.
func Unrepeatable(spec *v2alpha1.OperationTemplateSpec, repeatable map[string]bool) []oamv1alpha1.WorkflowStep {
	var out []oamv1alpha1.WorkflowStep
	for _, s := range spec.Workflow.Steps {
		safe := repeatable[s.Type]
		for _, sub := range s.SubSteps {
			safe = safe && repeatable[sub.Type]
		}
		if !safe {
			out = append(out, s)
		}
	}
	return out
}

// PinStepDefinitions finds the revision each step type of tmpl stands for. The types are looked up from the template's
// namespace, where its author was checked against them: an Operation's namespace may hold another definition of the
// same name, which would run as the template's identity.
func PinStepDefinitions(ctx context.Context, cli client.Client, tmpl *v2alpha1.OperationTemplate) ([]v2alpha1.OperationStepDefinition, error) {
	return PinSteps(ctx, cli, tmpl.Namespace, tmpl.Annotations, tmpl.Spec.Workflow.Steps)
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/approval.go
// Run implements wfTypes.TaskRunner.
func (u unsafeRunner) Run(ctx wfContext.Context, options *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	own := *options
	own.Engine = unsafeEngine{Engine: options.Engine, gate: u.gate}
	if u.outer {
		return u.TaskRunner.Run(ctx, &own)
	}
	own.PreCheckHooks = append(slices.Clone(options.PreCheckHooks), func(oamv1alpha1.WorkflowStep, *wfTypes.PreCheckOptions) (*wfTypes.PreCheckResult, error) {
		if err := u.gate.starting(u.Name()); err != nil {
			return &wfTypes.PreCheckResult{Wait: true, Message: fmt.Sprintf("not run yet, as its start could not be recorded: %s", err)}, nil
		}
		return &wfTypes.PreCheckResult{}, nil
	})
	return u.TaskRunner.Run(onceContext{ctx}, &own)
}

// IncreaseCountValueInMemory implements wfContext.Context.
func (c onceContext) IncreaseCountValueInMemory(paths ...string) int {
	n := c.Context.IncreaseCountValueInMemory(paths...)
	if len(paths) > 0 && paths[0] == wfTypes.ContextPrefixFailedTimes {
		return max(n, wfTypes.MaxWorkflowStepErrorRetryTimes)
	}
	return n
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/request.go
// starting writes that step is about to run in cluster, beside any others of this reconcile, and into read, so that the record of
// what they did clears it.
func (r *Reconciler) starting(ctx context.Context, read *v2alpha1.Operation, cluster, step string) error {
	if ref := (v2alpha1.OperationStepRef{Cluster: cluster, Step: step}); !slices.Contains(read.Status.Starting, ref) {
		read.Status.Starting = append(read.Status.Starting, ref)
	}
	raw, err := json.Marshal(map[string]interface{}{"status": map[string]interface{}{"starting": read.Status.Starting}})
	if err != nil {
		return err
	}
	return r.Status().Patch(ctx, read.DeepCopy(), client.RawPatch(types.MergePatchType, raw))
}

// cutShort leaves op Suspended on the steps KubeVela stopped during.
func (r *Reconciler) cutShort(ctx context.Context, read, op *v2alpha1.Operation) (ctrl.Result, error) {
	if op.Status.FirstStepTime == nil {
		now := metav1.Now()
		op.Status.FirstStepTime = &now
	}
	op.Status.Phase = v2alpha1.OperationPhaseSuspended
	op.Status.Message = fmt.Sprintf("KubeVela stopped while %s ran, and cannot tell whether it finished: look, then resume to run it again, or terminate",
		opoperation.StepNames(op, op.Status.Starting))
	if equality.Semantic.DeepEqual(read, op) {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, r.record(ctx, read, op)
}
```

The engine tries a failed step again up to ten times. `onceContext` tells it, for these, that it has done so already.

## Approval

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/approval.go
// matchRules works out, once for a run, which approval rules of op's template apply to it. One that matches in any
// cluster does, and so does one that cannot be worked out: a cluster out of reach is no way past an approval.
func matchRules(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget) (*v2alpha1.OperationResolvedApproval, error) {
	approval := op.Status.Template.Spec.Approval
	if approval == nil || len(approval.Rules) == 0 {
		return nil, nil
	}
	if op.Status.Resolved == nil {
		op.Status.Resolved = &v2alpha1.OperationResolved{}
	}
	if op.Status.Resolved.Approval != nil {
		return op.Status.Resolved.Approval, nil
	}
	evaluator, err := expressions.NewEvaluator(wfTypes.ExpressionOptions{}, nil, "")
	if err != nil {
		return nil, err
	}
	found := &v2alpha1.OperationResolvedApproval{}
	matched := make([]bool, len(approval.Rules))
	for i := range op.Status.Workflows {
		ws := &op.Status.Workflows[i]
		pCtx, unread := buildProcessContext(ctx, op, ws, target)
		for n, rule := range approval.Rules {
			if matched[n] {
				continue
			}
			holds, err := false, unread
			if err == nil {
				holds, err = evaluator.Condition(ctx, wfTypes.ExpressionStep{Name: "approval"}, rule.When, nil, pCtx, nil)
			}
			if matched[n] = holds || err != nil; !matched[n] {
				continue
			}
			match := v2alpha1.OperationMatchedRule{Rule: int32(n), Cluster: ws.Cluster} //nolint:gosec // there are 16 at most
			if err != nil {
				match.Message = err.Error()
			}
			found.Rules = append(found.Rules, match)
		}
	}
	op.Status.Resolved.Approval = found
	return found, nil
}

// Run implements wfTypes.TaskRunner.
func (h heldRunner) Run(ctx wfContext.Context, options *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	held, checks := *options, options.PreCheckHooks
	held.PreCheckHooks = []wfTypes.TaskPreCheckHook{func(step oamv1alpha1.WorkflowStep, o *wfTypes.PreCheckOptions) (*wfTypes.PreCheckResult, error) {
		for _, check := range checks {
			result, err := check(step, o)
			// Its timeout has not begun: the step has not.
			if err != nil || result.Skip || result.Fail || result.Wait {
				return result, err
			}
		}
		h.gate.reached = append(h.gate.reached, v2alpha1.OperationStepRef{Cluster: h.gate.cluster, Step: h.Name()})
		return &wfTypes.PreCheckResult{Wait: true, Message: h.gate.message()}, nil
	}}
	return h.TaskRunner.Run(ctx, &held)
}
```

- **A rule that can't be worked out applies.** A cluster out of reach is no way past an approval.
- **A step waits only once its own `if` has let it that far**, so a step that is skipped is never approved.
- **Approvals count people, not accounts.** The webhook records the person behind a role, and the identity links say which names are one person. Where nobody can be named, nobody may approve.

```go
// pkg/workflow/operation/approval.go
// CheckApprover is why whoever made request may not approve op, or nil: nobody approves a run they asked for or
// restarted, one that removes what they removed or upgrades what they moved, one that their change of the component led to, or the same one twice, whichever of their names they use and in
// or out of a role. Where nobody can be named for a role, the approval does not count.
func CheckApprover(op *v2alpha1.Operation, request *v2alpha1.OperationRequest, links people.Links) error {
	a, who := op.Status.Approval, people.Recorded(request.By, request.Person)
	if a == nil {
		return nil
	}
	if op.Spec.Invoker == nil {
		return fmt.Errorf("operation %s does not say who created it, so nobody may approve it", op.Name)
	}
	if who == "" {
		return fmt.Errorf("nobody can be named for %s, so its approval does not count: assume the role again", request.By)
	}
	changedBy, changed := "", "migrates the component whose type was changed by"
	if op.Spec.Migration != nil {
		changedBy = op.Spec.Migration.ChangedBy
		if op.Spec.Migration.Part != "" {
			changed = "migrates a part of the component that was last changed by"
		}
	}
	same := func(name string) bool { return name != "" && links.Person(name) == links.Person(who) }
	for _, did := range []struct{ what, user, person string }{
		{"was created by", op.Spec.Invoker.User, op.Spec.Invoker.Person},
		{changed, changedBy, ""},
		{"was restarted by", a.RestartedBy, ""},
	} {
		if did.user == "" {
			continue
		}
		person := people.Recorded(did.user, did.person)
		if person == "" {
			return fmt.Errorf("operation %s %s %s, and nobody can be named for that, so nobody may approve it: create it again", op.Name, did.what, did.user)
		}
		if same(person) {
			return fmt.Errorf("operation %s %s %s, so somebody else must approve it", op.Name, did.what, who)
		}
	}
	if why := TheirChange(op, who, links); why != "" {
		return fmt.Errorf("operation %s %s", op.Name, why)
	}
	if slices.ContainsFunc(a.Approvals, func(g v2alpha1.OperationApprovalGiven) bool { return same(g.By) }) {
		return fmt.Errorf("%s has approved operation %s already, and it needs %d people", who, op.Name, a.Needed)
	}
	return nil
}

// whoAsked is the username to keep for whoever made request: whoever is behind a role, or else as it was made.
func whoAsked(request *v2alpha1.OperationRequest) string {
	if request.Person != "" {
		return request.Person
	}
	return request.By
}

// approve records request's approval, and lets the run go on once it is the last one needed. The steps it held start their
// clocks then: a step's timeout is for its work, not for the wait.
func approve(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) {
	a := op.Status.Approval
	given := v2alpha1.OperationApprovalGiven{By: whoAsked(request), Time: metav1.Now()}
	if request.Time != nil {
		given.Time = *request.Time
	}
	a.Approvals = append(a.Approvals, given)
	if int32(len(a.Approvals)) < a.Needed { //nolint:gosec // one a person
		return
	}
	for _, ws := range selected(op, "") {
		held := unstarted(op, ws.Cluster)
		for i := range ws.Steps {
			if held[ws.Steps[i].Name] {
				ws.Steps[i].FirstExecuteTime = metav1.Now()
			}
		}
	}
	a.WaitingFor, a.ExpiresAt = nil, nil
	if !anySuspended(op) {
		op.Status.Phase, op.Status.Message = v2alpha1.OperationPhaseRunning, ""
	}
}
```

```go
// pkg/webhook/core.oam.dev/v2alpha1/operation/status.go
// ledToBy is why who may not approve op, which a migration, a removal or an upgrade above it dispatched, or "". The invoker of those is
// KubeVela, so that alone does not name whoever they are for.
func (v *Validator) ledToBy(ctx context.Context, ns string, op *v2alpha1.Operation, asked *v2alpha1.OperationRequest, links people.Links) (string, error) {
	who := people.Recorded(asked.By, asked.Person)
	for at := op; oamoperation.IsChild(at); {
		parent, err := v.parentOf(ctx, ns, at)
		if apierrors.IsNotFound(err) {
			return "the Operation that dispatched " + at.Name + " is gone", nil
		}
		if err != nil {
			return "", err
		}
		if m := parent.Spec.Migration; m != nil && links.Person(m.ChangedBy) == links.Person(who) {
			why := "the component because " + who + " changed its type"
			if m.Part != "" {
				why = m.Part + " because " + who + " changed the component it is in"
			}
			return fmt.Sprintf("operation %s is part of %s, which migrates %s, so somebody else must approve it", op.Name, parent.Name, why), nil
		}
		if why := workflowoperation.TheirChange(parent, who, links); why != "" {
			return fmt.Sprintf("operation %s is part of %s, which %s", op.Name, parent.Name, why), nil
		}
		at = parent
	}
	return "", nil
}
```

`ledToBy` adds those whose change caused a migration: they may not approve it.

## Acting on a run

Nobody edits a run. They write `status.request`, the webhook stamps it and checks it, and the controller carries it out.

```mermaid
sequenceDiagram
    participant P as Person
    participant W as Webhook
    participant A as API server
    participant C as Controller
    P->>W: PATCH operations/status, request.action = restart
    W->>W: stamp by, person, time
    W->>W: only the request changed? is another waiting?
    W->>W: operate, or approve, or skip
    W->>W: can this be done now? (Check)
    W->>A: stored
    C->>A: sees it, checks once more
    C->>A: applies it, clears it, adds an attempt
    C->>C: goes on with the run
```

One request at a time, but for `terminate`, which may replace any other. The same `Check` runs in the webhook, in the answer to [what somebody may ask](#asking-what-you-may-do), and in the controller, where a refusal goes on record as an attempt with `refused`.

```go
// pkg/workflow/operation/operation_v2alpha1.go
// Check is why request cannot be done to op as it stands, or nil. steps is what is known of op's (operation.Assess).
func Check(op *v2alpha1.Operation, request *v2alpha1.OperationRequest, steps *oamoperation.Assessment) error {
	phase := op.Status.Phase
	if phase == "" {
		phase = v2alpha1.OperationPhasePending
	}
	if err := checkQualifiers(op, request, phase); err != nil {
		return err
	}
	switch request.Action {
	case v2alpha1.OperationActionTerminate:
		if op.IsTerminal() {
			return fmt.Errorf("operation %s is already %s", op.Name, phase)
		}
		if request.Step != "" {
			return fmt.Errorf("a terminate ends the whole run, so it names no step")
		}
		return nil
	case v2alpha1.OperationActionSuspend:
		if phase != v2alpha1.OperationPhaseRunning {
			return fmt.Errorf("operation %s is %s, and only a Running one can be suspended", op.Name, phase)
		}
	case v2alpha1.OperationActionResume:
		// One cluster may be Suspended while another goes on.
		if phase != v2alpha1.OperationPhaseSuspended && (phase != v2alpha1.OperationPhaseRunning || !anySuspended(op)) {
			return fmt.Errorf("operation %s is %s, and only a Suspended one can be resumed", op.Name, phase)
		}
		if len(op.Status.Starting) > 0 {
			if request.Step != "" {
				return fmt.Errorf("operation %s goes on as a whole after KubeVela stopped during a step, so a resume names no step", op.Name)
			}
			return nil
		}
		if op.AwaitsApproval() && !anySuspended(op) {
			return fmt.Errorf("operation %s waits for approval, not to be resumed", op.Name)
		}
	case v2alpha1.OperationActionApprove:
		return checkApproval(op, request)
	case v2alpha1.OperationActionSkip:
		return checkSkip(op, request)
	case v2alpha1.OperationActionRestart:
		if op.Status.Skipped != nil {
			return fmt.Errorf("operation %s was skipped, and what waited for it has gone on", op.Name)
		}
		if op.Spec.Migration != nil && phase == v2alpha1.OperationPhaseSucceeded {
			return fmt.Errorf("operation %s has migrated %s to %s, and the type it had is gone", op.Name, oamoperation.Migrant(op), op.Spec.Migration.To)
		}
		if op.Spec.Pool != nil && phase == v2alpha1.OperationPhaseSucceeded {
			return fmt.Errorf("operation %s has Succeeded, and pool %s has gone on", op.Name, op.Spec.Pool.Name)
		}
		if op.Spec.Removal != nil && phase == v2alpha1.OperationPhaseSucceeded {
			return fmt.Errorf("operation %s has removed %s %s", op.Name, op.Spec.Target.Kind, op.Spec.Target.Name)
		}
		if up := op.Spec.Upgrade; up != nil && phase == v2alpha1.OperationPhaseSucceeded {
			return fmt.Errorf("operation %s has upgraded %s %s to %s", op.Name, strings.ToLower(string(op.Spec.Target.Kind[:1]))+string(op.Spec.Target.Kind[1:]), op.Spec.Target.Name, up.To)
		}
		switch phase {
		case v2alpha1.OperationPhaseSucceeded, v2alpha1.OperationPhaseFailed, v2alpha1.OperationPhaseCancelled, v2alpha1.OperationPhaseSuspended:
		default:
			return fmt.Errorf("operation %s is %s: terminate or suspend it before restarting it", op.Name, phase)
		}
	default:
		return fmt.Errorf("unknown action %q", request.Action)
	}
	return checkSteps(op, request, steps)
}

// checkSkip is why request cannot have the change that waits for op go on without it, or nil.
func checkSkip(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) error {
	switch {
	case !op.Hooked():
		return fmt.Errorf("nothing waits for operation %s", op.Name)
	case request.Step != "":
		return fmt.Errorf("a skip is of the whole run, so it names no step")
	case op.Status.Phase == v2alpha1.OperationPhaseSucceeded:
		return fmt.Errorf("operation %s has Succeeded, and what waited for it has gone on", op.Name)
	case op.Status.Skipped != nil:
		return fmt.Errorf("operation %s was skipped already", op.Name)
	}
	return nil
}

// checkSteps is why request cannot act on op's steps as they stand, or nil.
func checkSteps(op *v2alpha1.Operation, request *v2alpha1.OperationRequest, steps *oamoperation.Assessment) error {
	acts := acting(op, request)
	if request.Step != "" && len(acts) == 0 {
		return fmt.Errorf("operation %s has run no step %s%s", op.Name, request.Step, inCluster(request.Cluster))
	}
	if request.Action != v2alpha1.OperationActionRestart {
		return nil
	}
	if request.Only {
		for _, ws := range acts {
			if why := notAlone(op, ws, request.Step); len(why) > 0 {
				said := make([]string, len(why))
				for i := range why {
					said[i] = why[i].Message
				}
				return &oamoperation.Refusal{Causes: why, Message: fmt.Sprintf("operation %s cannot run step %s alone%s: %s. Restart from it instead",
					op.Name, request.Step, inCluster(ws.Cluster), strings.Join(said, ", "))}
			}
		}
	}
	from := startingPoints(acts, request)
	if request.FailedOnly && len(from) == 0 {
		return fmt.Errorf("operation %s started no other Operation%s that did not succeed", op.Name, inCluster(request.Cluster))
	}
	if busy := stillRunning(from); len(busy) > 0 {
		return fmt.Errorf("operation %s started %s, not over yet: terminate it, or wait, before restarting it", op.Name, strings.Join(busy, ", "))
	}
	if request.Force {
		return nil
	}
	var why []string
	var causes []metav1.StatusCause
	done := succeeded(acts)
	switch {
	case request.FailedOnly:
		// What succeeded is left as it is.
	case len(op.Status.Workflows) > 1 && len(done) > 0:
		why = append(why, "it has Succeeded in "+strings.Join(done, ", "))
	case op.Status.Phase == v2alpha1.OperationPhaseSucceeded:
		why = append(why, "it has Succeeded")
	}
	if len(why) > 0 {
		for _, c := range done {
			causes = append(causes, oamoperation.ClusterCause(oamoperation.CauseSucceeded, c, "it has Succeeded"))
		}
	}
	if again := runAgain(op, from, request, steps); len(again) > 0 {
		why = append(why, fmt.Sprintf("this runs %s again, and no definition says that is safe (idempotent: true)", oamoperation.StepNames(op, again)))
		for _, ref := range again {
			causes = append(causes, oamoperation.StepCause(oamoperation.CauseNotRepeatable, ref, "no definition says step "+ref.Step+" is safe to run again"))
		}
	}
	if len(why) > 0 {
		return &oamoperation.Refusal{Causes: causes, Message: fmt.Sprintf("restarting operation %s needs force: %s", op.Name, strings.Join(why, "; "))}
	}
	return nil
}

// notAlone is what keeps step of ws from running with every other step left as it is: one that is not over, which would run
// too, and one after it that failed, or was skipped because it did, which would stay so.
func notAlone(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, step string) []metav1.StatusCause {
	because := func(name, is string) metav1.StatusCause {
		return oamoperation.StepCause(oamoperation.CauseNotAlone, v2alpha1.OperationStepRef{Cluster: ws.Cluster, Step: name}, name+is)
	}
	written := op.Status.Template.Spec.Workflow.Steps
	_, follow, _, err := resetSteps(written, ws, loopKeys(written, ws), step, false)
	if err != nil {
		return []metav1.StatusCause{oamoperation.ClusterCause(oamoperation.CauseNotAlone, ws.Cluster, err.Error())}
	}
	after, ran, holder := map[string]bool{}, map[string]workflowv1alpha1.StepStatus{}, workflowv1alpha1.WorkflowStepStatus{}
	for _, s := range follow {
		after[s.Name] = true
		for _, sub := range s.SubStepsStatus {
			after[sub.Name] = true
		}
	}
	for _, s := range ws.Steps {
		ran[s.Name] = s.StepStatus
		for _, sub := range s.SubStepsStatus {
			ran[sub.Name] = sub
			if sub.Name == step {
				holder = s.WorkflowStepStatus
			}
		}
	}
	var why []metav1.StatusCause
	var others []string
	for _, s := range written {
		switch {
		case s.Name != holder.Name:
			others = append(others, s.Name)
		case s.ForEach == nil:
			for _, sub := range s.SubSteps {
				others = append(others, sub.Name)
			}
		default:
			if holder.Reason == wfTypes.StatusReasonTerminate {
				why = append(why, because(s.Name, " has not finished"))
			}
			for _, pass := range holder.SubStepsStatus {
				others = append(others, pass.Name)
			}
		}
	}
	for _, name := range others {
		s := ran[name]
		switch {
		case name == step:
		case !wfTypes.IsStepFinish(s.Phase, s.Reason):
			why = append(why, because(name, " has not finished"))
		case after[name] && s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed:
			why = append(why, because(name, " failed"))
		case after[name] && s.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped && ran[step].Phase == workflowv1alpha1.WorkflowStepPhaseFailed:
			why = append(why, because(name, " was skipped when it failed"))
		}
	}
	return why
}

// Apply does request to op's status, for the caller to write. A restart also clears, through cli, what the steps to run
// again recorded; live reads that record past any cache. Doing it twice is the same as doing it once.
func Apply(ctx context.Context, live client.Reader, cli client.Client, op *v2alpha1.Operation, request *v2alpha1.OperationRequest) error {
	steps, err := oamoperation.Assess(op.Status.Template, op.Status.ChildTemplates)
	if err != nil {
		return err
	}
	if err := Check(op, request, steps); err != nil {
		return err
	}
	if request.Action == v2alpha1.OperationActionApprove {
		links, err := people.LoadLinks(ctx, live)
		if err != nil {
			return err
		}
		if err := CheckApprover(op, request, links); err != nil {
			return err
		}
	}
	o := operator{live: live, cli: cli, operation: op}
	switch request.Action {
	case v2alpha1.OperationActionSuspend:
		return o.suspend(request.Step)
	case v2alpha1.OperationActionResume:
		return o.resume(request.Step)
	case v2alpha1.OperationActionTerminate:
		o.terminate()
		return nil
	case v2alpha1.OperationActionApprove:
		approve(op, request)
		return nil
	case v2alpha1.OperationActionSkip:
		skip(op, request)
		return nil
	default:
		if err := o.restart(ctx, request); err != nil {
			return err
		}
		op.Status.Approval = nil
		if op.Status.Resolved != nil {
			op.Status.Resolved.Approval = nil
		}
		goOnFor(op, request)
		if request.StepSession == "" || op.Status.Template != nil && oamoperation.NeedsDirectGrant(&op.Status.Template.Spec) {
			op.Status.Approval = &v2alpha1.OperationApprovalStatus{RestartedBy: whoAsked(request)}
		}
		return nil
	}
}

// restart does request: the workflows it acts on start over, or go on from its step.
func (wo operator) restart(ctx context.Context, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	acts := acting(op, request)
	op.Status.CompletionTime = nil
	op.Status.Message = ""
	op.Status.StartsAt = nil
	op.Status.Starting = slices.DeleteFunc(op.Status.Starting, func(ref v2alpha1.OperationStepRef) bool {
		return request.Cluster == "" || ref.Cluster == request.Cluster
	})
	if len(op.Status.Starting) == 0 {
		op.Status.Starting = nil
	}
	if len(op.Status.Workflows) == 0 {
		// It failed before its first step, so it starts over.
		op.Status.Phase = v2alpha1.OperationPhasePending
		return nil
	}
	for _, ws := range startingPoints(acts, request) {
		if request.RefreshInputs {
			at := metav1.Now()
			if request.Time != nil {
				at = *request.Time
			}
			ws.Sources, ws.SourcesRefreshedAt = nil, &at
		} else if ws.step == "" {
			ws.SourcesRefreshedAt = nil
		}
		if err := wo.restartFrom(ctx, ws.OperationWorkflowStatus, ws.step, request); err != nil {
			return err
		}
	}
	op.Status.Phase = v2alpha1.OperationPhaseRunning
	return nil
}

// restartFrom resets step of ws and what follows it, or the whole workflow when step is empty: only step itself
// when request says so, and with its failedOnly less the children step started that succeeded.
func (wo operator) restartFrom(ctx context.Context, ws *v2alpha1.OperationWorkflowStatus, step string, request *v2alpha1.OperationRequest) error {
	op := wo.operation
	if step != "" {
		if err := wo.restartFromStep(ctx, ws, step, request); err != nil {
			return err
		}
	} else {
		// Whole-workflow restart: every recorded step is being re-attempted,
		// so snapshot everything before the wipe. Mirrors RestartWorkflow's
		// whole-workflow path exactly, including deleting the old
		// context-backend ConfigMap -- the wipe below drops the reference to
		// it, so leaving the object behind would just leak it.
		if ws.ContextBackend != nil {
			cm := &corev1.ConfigMap{}
			err := wo.live.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: ws.ContextBackend.Name}, cm)
			switch {
			case err == nil:
				if err := client.IgnoreNotFound(wo.cli.Delete(ctx, cm)); err != nil {
					return err
				}
			case !kerrors.IsNotFound(err):
				return err
			}
		}
		snapshotAttempts(ws, ws.Steps)
		ws.Mode = oamv1alpha1.WorkflowExecuteMode{}
		ws.Phase = ""
		ws.Message = ""
		ws.Suspend = false
		ws.SuspendState = ""
		ws.Terminated = false
		ws.Finished = false
		ws.ContextBackend = nil
		ws.Steps = nil
		ws.Children = nil
		ws.Sources = nil
		ws.StartTime = metav1.Time{}
		ws.EndTime = metav1.Time{}
	}
	return nil
}

// resetSteps takes step out of the status of ws, to run again, with every step that follows it unless only is given. It
// returns the status left, what was taken out, and kept, the workflow's context, without what those steps wrote to it. ws is
// not changed. step may be a sub-step, or a pass of a loop.
func resetSteps(steps []oamv1alpha1.WorkflowStep, ws *v2alpha1.OperationWorkflowStatus, kept *corev1.ConfigMap, step string, only bool) (left, taken []v2alpha1.OperationWorkflowStepStatus, _ *corev1.ConfigMap, err error) {
	mode := ws.Mode
	if only {
		steps, mode = independent(steps)
	} else {
		steps = wfexpressions.StepsWithReadDependencies(steps, &mode, celexpr.Roots...)
	}
	was, found := make([]workflowv1alpha1.WorkflowStepStatus, len(ws.Steps)), false
	restart := func(s *workflowv1alpha1.StepStatus) {
		if s.Name == step {
			// The engine restarts a workflow from a failed step only. An Operation may from any.
			s.Phase, found = workflowv1alpha1.WorkflowStepPhaseFailed, true
		}
	}
	for i := range ws.Steps {
		was[i] = *ws.Steps[i].WorkflowStepStatus.DeepCopy()
		restart(&was[i].StepStatus)
		for j := range was[i].SubStepsStatus {
			restart(&was[i].SubStepsStatus[j])
		}
	}
	if !found {
		return nil, nil, nil, fmt.Errorf("step %s not found", step)
	}
	is, kept, err := wfUtils.CleanStatusFromStep(steps, was, mode, kept, step)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, s := range ws.Steps {
		i := slices.IndexFunc(is, func(l workflowv1alpha1.WorkflowStepStatus) bool { return l.Name == s.Name })
		if i < 0 {
			taken = append(taken, s)
			continue
		}
		left = append(left, v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: is[i], Attempts: s.Attempts})
		for _, sub := range s.SubStepsStatus {
			if !slices.ContainsFunc(is[i].SubStepsStatus, func(l workflowv1alpha1.StepStatus) bool { return l.Name == sub.Name }) {
				taken = append(taken, v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: sub}})
			}
		}
	}
	return left, taken, kept, nil
}
```

A restart asks whoever makes it, not who started the run, and for all that starting it would take, on the run's own copy of the template. So do suspend, resume and terminate. [Which action takes what](controller.md#who-may-ask-what-of-a-run) is on its own page. From then on the run is theirs, `op.CurrentInvoker()`.

The last 50 attempts are kept, with `status.droppedAttempts` counting the rest.

### Asking what you may do

An `OperationReview` ([the API](api.md#operationreview)) is answered by the webhook's own code. `decide` is what KubeVela says to one request, and it has two callers: the webhook, once it has checked that the request is stamped with who made it, and `Answers`, which stamps one itself and throws it away.

```mermaid
flowchart TB
    R[OperationReview] --> K{May they read the Operation,<br/>and write its status?}
    K -->|can't read it| N[Not found]
    K -->|can't write its status| No[Every action: no]
    K -->|yes| A[Answers: as if they had asked]
    A --> F[decide: roles, state,<br/>who may approve, restarts]
    W[A real request] --> S[Webhook: who asked,<br/>and nothing else changed] --> F
```

```go
// pkg/webhook/core.oam.dev/v2alpha1/operation/answer.go
// Answer is what Validator would say to a request of an Operation, were it made now.
type Answer struct {
	Allowed bool
	// NeedsForce is set on a restart that is allowed only with force. Reason and Causes then say why it takes it.
	NeedsForce bool
	Reason     string
	Causes     []metav1.StatusCause
	Warnings   []string
}

// Answers are what v would say to each of requests, made of op by who. None of them is made. A restart is answered with and
// without force, whichever it has. What Kubernetes' RBAC and other admission say is not in them.
func (v *Validator) Answers(ctx context.Context, who authnv1.UserInfo, op *v2alpha1.Operation, requests []v2alpha1.OperationRequest) ([]Answer, error) {
	person, err := people.Behind(ctx, v.Live, who)
	if err != nil {
		return nil, err
	}
	once := *v
	once.Decider = &remembering{Decider: v.Decider, said: map[string]access.Decision{}}
	out := make([]Answer, len(requests))
	for i, request := range requests {
		now := metav1.Now()
		request.By, request.Person, request.Time = who.Username, person, &now
		request.Invoker, request.StepSession = restarts(&request, who, person), ""
		if out[i], err = once.answer(ctx, who, op, request); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (v *Validator) answer(ctx context.Context, who authnv1.UserInfo, op *v2alpha1.Operation, request v2alpha1.OperationRequest) (Answer, error) {
	if pending := op.Status.Request; waits(&request, pending) {
		return Answer{Reason: notDone(pending)}, nil
	}
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Update, SubResource: statusSubresource,
		Namespace: op.Namespace, Name: op.Name, UserInfo: who}}
	decide := func(force bool) (Answer, error) {
		asked, made := op.DeepCopy(), request
		made.Force = force
		asked.Status.Request = &made
		d, err := v.decide(ctx, req, asked)
		if err != nil {
			return Answer{}, err
		}
		return Answer{Allowed: len(d.refusals) == 0, Reason: reasonOf(d.refusals), Causes: d.causes, Warnings: d.warnings}, nil
	}
	if request.Action != v2alpha1.OperationActionRestart {
		return decide(request.Force)
	}
	plain, err := decide(false)
	if err != nil || plain.Allowed {
		return plain, err
	}
	forced, err := decide(true)
	if err != nil || !forced.Allowed {
		return forced, err
	}
	plain.Allowed, plain.NeedsForce = true, true
	return plain, nil
}
```

Kubernetes' own RBAC stands ahead of the webhook, so the reviewer asks that first. A person who can't read the Operation is told it isn't there.

```go
// pkg/apiserver/views/operationreviews.go
// OperationReviewer says what somebody may ask of an Operation, by the rules its webhook holds them to.
type OperationReviewer struct {
	Client client.Client
	// Live reads past the cache.
	Live    client.Reader
	Decider access.Decider
}

// Answer fills in o for user.
func (r *OperationReviewer) Answer(ctx context.Context, ns string, o *views.OperationReview, user authenticationv1.UserInfo) (*views.OperationReview, error) {
	requests, err := requestsOf(o.Spec)
	if err != nil {
		return nil, err
	}
	missing := apierrors.NewNotFound(v2alpha1.Resource("operations"), o.Spec.Operation)
	if ok, err := r.may(ctx, user, "get", "operations", ns, o.Spec.Operation); err != nil {
		return nil, apierrors.NewInternalError(err)
	} else if !ok {
		return nil, missing
	}
	op := &v2alpha1.Operation{}
	if err := r.Live.Get(ctx, client.ObjectKey{Namespace: ns, Name: o.Spec.Operation}, op); apierrors.IsNotFound(err) {
		return nil, missing
	} else if err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	out := o.DeepCopyObject().(*views.OperationReview)
	out.Status = views.OperationReviewStatus{}
	writes, err := r.may(ctx, user, "patch", "operations/status", ns, op.Name)
	if err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	if !writes {
		why := fmt.Sprintf("%s may not ask anything of Operation %s: no role they hold grants patch on operations/status in %s", user.Username, op.Name, ns)
		for _, request := range requests {
			out.Status.Actions = append(out.Status.Actions, views.OperationReviewAction{Action: string(request.Action), Reason: why})
		}
		return out, nil
	}
	answers, err := (&operation.Validator{Client: r.Client, Live: r.Live, Decider: r.Decider}).Answers(ctx, user, op, requests)
	if err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	for i, a := range answers {
		out.Status.Actions = append(out.Status.Actions, views.OperationReviewAction{Action: string(requests[i].Action), Allowed: a.Allowed,
			NeedsForce: a.NeedsForce, Reason: a.Reason, Causes: reviewCauses(a.Causes), Warnings: a.Warnings})
	}
	return out, nil
}
```

A client asks with `workflowoperation.Review`, which says when there was nobody to ask. That is a hub without Tenants, where KubeVela's API server isn't installed, an older KubeVela, or one whose API server is down.

```go
// pkg/workflow/operation/review.go
// Review is what whoever cli acts as may ask of op: everything, or only request where there is one. It asks for none of it.
//
// answered is false where the hub has nothing to answer with: it serves no OperationReviews, or can't just now. What they may
// ask is then found only by asking with a dry run, which leaves a refusal in the hub's audit log.
func Review(ctx context.Context, cli client.Client, op *v2alpha1.Operation, request *v2alpha1.OperationRequest) (actions []views.OperationReviewAction, answered bool, err error) {
	review := &views.OperationReview{Spec: views.OperationReviewSpec{Operation: op.Name}}
	review.Namespace = op.Namespace
	if request != nil {
		review.Spec.Request = &views.OperationReviewRequest{Action: string(request.Action), Cluster: request.Cluster, Step: request.Step,
			FailedOnly: request.FailedOnly, Only: request.Only, RefreshInputs: request.RefreshInputs}
	}
	raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(review)
	if err != nil {
		return nil, false, err
	}
	u := &unstructured.Unstructured{Object: raw}
	u.SetGroupVersionKind(views.SchemeGroupVersion.WithKind("OperationReview"))
	switch err := cli.Create(ctx, u); {
	case err == nil:
	case ctx.Err() != nil, errors.IsBadRequest(err), isGone(err):
		return nil, false, err
	default:
		klog.V(4).InfoS("the hub did not say what may be asked of an Operation", "operation", klog.KObj(op), "err", err)
		return nil, false, nil
	}
	got := &views.OperationReview{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, got); err != nil {
		return nil, false, err
	}
	return got.Status.Actions, true, nil
}
```

## Dispatching children

```go
// pkg/oam/operation/dispatch.go
// Reach are the templates that tmpl can dispatch, and those they can in turn. Each is looked for beside the template that
// names it, then in vela-system, so that nobody can put their own in the way of one the platform's templates name. tmpl
// is among them if it can reach itself.
func Reach(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) ([]*v2alpha1.OperationTemplate, error) {
	var out []*v2alpha1.OperationTemplate
	seen := map[client.ObjectKey]bool{}
	for queue := []*v2alpha1.OperationTemplate{tmpl}; len(queue) > 0; queue = queue[1:] {
		from := queue[0]
		dispatches, err := Dispatches(&from.Spec)
		if err != nil {
			return nil, err
		}
		for _, d := range dispatches {
			child, err := FindTemplate(ctx, cli, from.Namespace, d.Template)
			if kerrors.IsNotFound(err) {
				where := from.Namespace
				if where != oam.SystemDefinitionNamespace {
					where += " or " + oam.SystemDefinitionNamespace
				}
				return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches OperationTemplate %s, and there is none in %s", d.Template, where)}
			}
			if err != nil {
				return nil, fmt.Errorf("step %s: read OperationTemplate %s: %w", d.Step, d.Template, err)
			}
			if scope := Scope(&child.Spec.Attach); scope != v2alpha1.OperationAttachScopeComponent {
				return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches OperationTemplate %s, whose scope is %s: only one of scope Component can be dispatched", d.Template, scope)}
			}
			if child.Spec.Attach.Hook != nil {
				return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches OperationTemplate %s, a hook, which only KubeVela starts", d.Template)}
			}
			if key := client.ObjectKeyFromObject(child); !seen[key] {
				if len(out) == MaxReached {
					return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches one template too many: at most %d can be reached from one", MaxReached)}
				}
				seen[key] = true
				out, queue = append(out, child), append(queue, child)
			}
		}
	}
	return out, nil
}

// Take is tmpl as an Operation starting now records it, and those it can reach.
func Take(ctx context.Context, cli client.Client, tmpl *v2alpha1.OperationTemplate) (*v2alpha1.OperationTemplateSnapshot, []v2alpha1.OperationTemplateSnapshot, error) {
	reached, err := Reach(ctx, cli, tmpl)
	if err != nil {
		return nil, nil, err
	}
	var out []v2alpha1.OperationTemplateSnapshot
	for _, t := range append([]*v2alpha1.OperationTemplate{tmpl}, reached...) {
		pins, err := PinStepDefinitions(ctx, cli, t)
		if err != nil {
			return nil, nil, err
		}
		sources, err := PinSourceDefinitions(ctx, cli, t)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, v2alpha1.OperationTemplateSnapshot{
			Name: t.Name, Namespace: t.Namespace, Generation: t.Generation, Spec: *t.Spec.DeepCopy(), StepDefinitions: pins, SourceDefinitions: sources,
		})
	}
	if len(out) == 1 {
		return &out[0], nil, nil
	}
	return &out[0], out[1:], nil
}

// ChildNames are what the Operation that parent's step starts for component in cluster is called, and what it is called
// instead when that name is taken: "b-c" and "d" come to the same as "b" and "c-d".
func ChildNames(parent, step, component, cluster string) (name, otherwise string) {
	full := strings.Join([]string{parent, step, component, cluster}, "-")
	fit := notInAName.ReplaceAllString(strings.ToLower(full), "-")
	otherwise = shorten(fit, strings.Join([]string{parent, step, component, cluster}, "/"))
	if fit != full || len(full) > maxChildName {
		return otherwise, otherwise
	}
	return full, otherwise
}

// shorten is name with a hash of of, in as many characters as a label value may have.
func shorten(name, of string) string {
	sum := sha256.Sum256([]byte(of))
	return strings.TrimRight(name[:min(len(name), maxChildName-hashLength-1)], "-.") + "-" + hex.EncodeToString(sum[:])[:hashLength]
}

// NewChild is the Operation that parent's dispatch step d starts for c, in the run of the step called session.
func NewChild(parent *v2alpha1.Operation, d *DispatchProperties, c v2alpha1.OperationChild, session string) (*v2alpha1.Operation, error) {
	params := map[string]interface{}{}
	if len(d.InheritParameters) > 0 && parent.Status.Resolved != nil && parent.Status.Resolved.Parameters != nil {
		has := map[string]interface{}{}
		if err := json.Unmarshal(parent.Status.Resolved.Parameters.Raw, &has); err != nil {
			return nil, fmt.Errorf("read status.resolved.parameters: %w", err)
		}
		for _, name := range d.InheritParameters {
			if v, ok := has[name]; ok {
				params[name] = v
			}
		}
	}
	for name, v := range d.Parameters {
		params[name] = v
	}
	child := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{
		Namespace: parent.Namespace, Name: c.Name,
		Labels:      map[string]string{v2alpha1.LabelOperationParent: ParentLabel(parent.Name)},
		Annotations: map[string]string{v2alpha1.AnnotationOperationStep: c.Step, v2alpha1.AnnotationOperationStepSession: session},
		OwnerReferences: []metav1.OwnerReference{{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.OperationKind,
			Name: parent.Name, UID: parent.UID, Controller: ptr.To(true), BlockOwnerDeletion: ptr.To(true)}},
	}}
	child.Spec = v2alpha1.OperationSpec{
		Template: d.Template,
		Target:   &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: parent.Spec.Target.ApplicationName(), Name: c.Component},
		Invoker:  parent.CurrentInvoker().DeepCopy(), Clusters: []string{c.Cluster}, Retention: parent.Spec.Retention.DeepCopy(),
	}
	if d.Retention != nil {
		child.Spec.Retention = d.Retention.DeepCopy()
	}
	if len(params) > 0 {
		raw, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("write the parameters: %w", err)
		}
		child.Spec.Parameters = &runtime.RawExtension{Raw: raw}
	}
	return child, nil
}
```

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/dispatch.go
func (d *dispatcher) advance(step string, what opoperation.DispatchProperties) (message string, waiting bool, err error) {
	if !d.target.inApplication() {
		return "", false, errors.New("an Operation without a target has no components to dispatch to")
	}
	if opoperation.TakenChild(d.op.Status.Template, d.op.Status.ChildTemplates, what.Template) == nil {
		return "", false, fmt.Errorf("no dispatch-operations step of OperationTemplate %s named OperationTemplate %s when the Operation started", d.op.Status.Template.Name, what.Template)
	}
	live, err := d.children(d.ctx, d.op)
	if err != nil {
		return "", false, err
	}
	run, failure := runOf(d.op, d.ws.Cluster), what.Failure(d.op)
	if len(d.of(step)) == 0 {
		chosen, err := d.choose(step, &what, live, run)
		if err != nil {
			return "", false, err
		}
		if len(chosen) == 0 {
			where := what.ClustersIn(d.op, d.ws.Cluster)
			in := "in cluster "
			if len(where) > 1 {
				in = "in clusters "
			}
			missing := fmt.Sprintf("no component of Application %s %s%s %s", d.target.app.Name, in, strings.Join(where, ", "), describe(what.Selector))
			if what.OnMissing == opoperation.OnMissingFail {
				return "", false, errors.New(missing)
			}
			return missing + ": nothing to do", false, nil
		}
		if need := failure.Threshold; need != nil && *need > len(chosen) {
			return "", false, fmt.Errorf("%d must succeed, and there are only %d to start", *need, len(chosen))
		}
		d.ws.Children = append(d.ws.Children, chosen...)
	}
	var held error
	for i := range d.ws.Children {
		c := &d.ws.Children[i]
		if c.Step != step {
			continue
		}
		if d.late[step] {
			if err := d.cutOff(c, live[c.Name], run); err != nil {
				return "", false, err
			}
		} else if !c.Over() {
			if err := d.bringOn(c, &what, live, run); err != nil {
				// It may be the webhook that is away: that is no fault of the child's.
				held = fmt.Errorf("start Operation %s: %w", c.Name, err)
			}
		}
		if failure.FailFast && c.Over() && c.Phase != v2alpha1.OperationPhaseSucceeded {
			return "", false, errors.New(ended(c))
		}
	}
	return d.outcome(step, failure, held)
}

// bringOn does the next thing for c, which is not over: starts it, starts it again, or sees how it stands. An error is to
// be tried again.
func (d *dispatcher) bringOn(c *v2alpha1.OperationChild, what *opoperation.DispatchProperties, live map[string]*v2alpha1.Operation, run string) error {
	want, err := opoperation.NewChild(d.op, what, *c, run)
	if err != nil {
		c.Phase, c.Message = v2alpha1.OperationPhaseFailed, err.Error()
		return nil //nolint:nilerr // another try would end the same, so it is the child's end
	}
	child := live[c.Name]
	if child != nil && !startedAs(child, want) {
		child = nil
	}
	switch {
	case child == nil && c.Phase != "":
		see(c, nil)
		return nil
	case child == nil:
		if child, err = d.create(c, want); err != nil || child == nil {
			return err
		}
	}
	switch {
	case ranFor(child, run):
		if why := refusedRun(child, run); why != "" {
			c.Phase, c.Message = v2alpha1.OperationPhaseFailed, "not run again: "+why
			return nil
		}
		see(c, child)
		return nil
	case child.DeletionTimestamp != nil || !child.IsTerminal():
		// Of an earlier run, which ends first.
		return nil
	case !sameWork(child, want):
		return client.IgnoreNotFound(d.Delete(d.ctx, child, client.Preconditions{UID: &child.UID}))
	}
	c.Phase, c.Message = v2alpha1.OperationPhasePending, "to be run again"
	if r := child.Status.Request; r != nil && r.StepSession == run {
		return nil
	}
	who := d.op.CurrentInvoker()
	return d.ask(d.ctx, child, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Force: true, By: askedBy(d.op, d.ws.Cluster),
		Person: who.Person, Invoker: who, StepSession: run})
}

// endChildren ends those of op's children whose step is over: a child does not outlive its step. It reports whether any
// is still ending, and records how they stand in op's status, which it leaves to the caller to write.
func (r *Reconciler) endChildren(ctx context.Context, op *v2alpha1.Operation) (busy bool, err error) {
	if op.Status.Template == nil || len(op.Status.ChildTemplates) == 0 {
		return false, nil
	}
	over := op.IsTerminal()
	var live map[string]*v2alpha1.Operation
	listed := map[string]bool{}
	for i := range op.Status.Workflows {
		ws := &op.Status.Workflows[i]
		run := runOf(op, ws.Cluster)
		for j := range ws.Children {
			c := &ws.Children[j]
			listed[c.Name] = true
			if c.Over() || !over && !opoperation.WorkflowOver(ws) && !stepOver(ws, c.Step) {
				continue
			}
			if live == nil {
				if live, err = r.children(ctx, op); err != nil {
					return false, err
				}
			}
			child := live[c.Name]
			switch {
			case child == nil && c.Phase == "":
				c.Phase, c.Message = v2alpha1.OperationPhaseCancelled, "not started, since its step was over"
				continue
			case child != nil && !ranFor(child, run) && child.IsTerminal() && child.Status.Request == nil:
				c.Phase, c.Message = v2alpha1.OperationPhaseCancelled, "not run again, since its step was over"
				continue
			}
			if child == nil || child.Status.Request == nil || child.Status.Request.Action != v2alpha1.OperationActionRestart {
				if see(c, child); c.Over() {
					continue
				}
			}
			busy = true
			if err := r.end(ctx, op, child); err != nil {
				return true, err
			}
		}
	}
	if !over {
		return busy, nil
	}
	// One that KubeVela started and stopped before it had it on record.
	if live == nil {
		if live, err = r.children(ctx, op); err != nil {
			return false, err
		}
	}
	for name, child := range live {
		if !listed[name] && !child.IsTerminal() {
			busy = true
			if err := r.end(ctx, op, child); err != nil {
				return true, err
			}
		}
	}
	return busy, nil
}
```

- **Every template a run can reach is copied as it starts**, sixteen at most, so a child made an hour later is the one that was checked.
- **A child's name comes from its parent, its step, its component and its cluster**, so a second look finds the first's child rather than making another.
- **A child is ended with the step that started it**, when that times out, when `failFast` stops it, or when the run is terminated. A restart doesn't end one: it is refused while a child still runs, *operation X started Y, not over yet: terminate it, or wait, before restarting it*.
- **An Operation of that name that isn't the parent's own is never taken over.** The child gets the longer name, with a hash, and fails only if that is taken as well.

## Changes that wait

Every hook follows one pattern: the controller that owns the thing asks `pkg/oam/operation` whether to hold it, and that starts the Operation if there is none.

```mermaid
stateDiagram-v2
    [*] --> Asked: something is being removed or upgraded
    Asked --> Released: no template is for it
    Asked --> OperationRefused: two are, or it can't be created
    Asked --> WaitingForOthers: what is below it has to go first
    WaitingForOthers --> WaitingForOperation
    Asked --> WaitingForOperation: its Operation is created
    OperationRefused --> WaitingForOperation: somebody puts it right
    WaitingForOperation --> Released: got to its remove-target or upgrade-target step
    WaitingForOperation --> OperationFailed
    OperationFailed --> WaitingForOperation: restarted
    OperationFailed --> RestartRefused: KubeVela could not restart it
    RestartRefused --> WaitingForOperation: a hub admin restarts it
    OperationFailed --> Released: skipped, or onTimeout is Continue
    Released --> [*]
```

```go
// pkg/oam/operation/hold.go
// HoldRemoval is how the removal r stands with its Operation, which it starts if there is a template for one.
func HoldRemoval(ctx context.Context, cli client.Client, r Removal) (Hold, error) {
	target, uid := r.Target, r.UID
	id := v2alpha1.OperationRemoved{UID: uid}
	if r.Application != nil {
		id.Namespace = r.Application.Namespace
	}
	if r.Cluster != nil {
		id.Namespace = r.Cluster.Namespace
	}
	op := NewRemoval("", target, id)
	refused := func(err error) Hold {
		return Hold{Held: true, Reason: tenancy.RemovalOperationRefused, Message: err.Error()}
	}
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(op), op); {
	case apierrors.IsNotFound(err):
	case err != nil:
		return Hold{}, err
	case op.Spec.Removal == nil || op.Spec.Removal.UID != uid:
		return refused(fmt.Errorf("the Operation %s/%s has the name of the one that removes it, and is another: delete it", op.Namespace, op.Name)), nil
	default:
		if r.Asked != nil {
			if err := r.Asked(op); err != nil {
				return Hold{}, err
			}
		}
		return standing(op), noteRemover(ctx, cli, op, r.By)
	}
	tmpl, err := r.template(ctx, cli)
	if err != nil {
		return refused(err), nil
	}
	if tmpl == nil {
		return Hold{Reason: tenancy.RemovalReleased}, nil
	}
	removed, first := r.Describe()
	if first != "" {
		return Hold{Held: true, Reason: tenancy.RemovalWaitingForOthers, Message: first}, nil
	}
	op = NewRemoval(TemplateReference(tmpl), target, *removed)
	op.Spec.Removal.RemovedBy = r.By
	if err := cli.Create(ctx, op); err != nil && !apierrors.IsAlreadyExists(err) {
		return refused(fmt.Errorf("OperationTemplate %s holds the removal, and its Operation cannot be created: %w", tmpl.Name, err)), nil
	}
	return standing(op), nil
}

// holdersOf is the template of op, a removal, or where there is no such Operation yet what matching finds.
func holdersOf(ctx context.Context, cli client.Reader, op *v2alpha1.Operation, matching func() ([]*v2alpha1.OperationTemplate, error)) ([]*v2alpha1.OperationTemplate, error) {
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(op), op); {
	case apierrors.IsNotFound(err):
		return matching()
	case err != nil:
		return nil, err
	case RemovalLetGo(op):
		return nil, nil
	}
	tmpl, err := holderOf(ctx, cli, op)
	if err != nil || tmpl == nil {
		return nil, err
	}
	return []*v2alpha1.OperationTemplate{tmpl}, nil
}

// HoldUpgrade is how up, an upgrade of owner, which is target, stands with its Operation, which it starts if there is a
// template for one. held is whether up, or another upgrade owner was in until now, is held already: one that is only starting
// is not told by an Operation that is over how it went when it was last tried. first is what it waits for before its Operation
// is started, such as "waits for Tenant acme to go first", or "".
func HoldUpgrade(ctx context.Context, cli client.Client, owner client.Object, target v2alpha1.OperationTarget, up v2alpha1.OperationUpgraded, held bool, first string) (Hold, error) {
	last, err := CurrentUpgrade(ctx, cli, owner, &up)
	if err != nil {
		return Hold{}, err
	}
	if last != nil && (UpgradeLetGo(last) || !endedBy(last, owner) && (held || !last.IsTerminal())) {
		return standing(last), nil
	}
	op := NewUpgrade("", owner, target, up, last)
	refused := func(err error) Hold {
		return Hold{Held: true, Reason: tenancy.RemovalOperationRefused, Message: err.Error()}
	}
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(op), op); {
	case apierrors.IsNotFound(err):
	case err != nil:
		return Hold{}, err
	case op.Spec.Upgrade == nil || !metav1.IsControlledBy(op, owner):
		return refused(fmt.Errorf("the Operation %s/%s has the name of the one that upgrades it, and is another: delete it", op.Namespace, op.Name)), nil
	default:
		return standing(op), nil
	}
	if first != "" {
		return Hold{Held: true, Reason: tenancy.RemovalWaitingForOthers, Message: first}, nil
	}
	if app, addon := owner.(*v1beta1.Application); addon {
		if begun, err := rolloutBegun(ctx, cli, app, up.To); err != nil {
			return Hold{}, err
		} else if begun {
			// A template written since would hold what is half done.
			return Hold{Reason: tenancy.RemovalReleased}, nil
		}
	}
	find := FindUpgrade
	if sc, cluster := owner.(*v1beta1.SpokeCluster); cluster {
		find = func(ctx context.Context, cli client.Reader, of Upgradable, from, to string) (*v2alpha1.OperationTemplate, error) {
			return FindClusterUpgrade(ctx, cli, sc, of, from, to)
		}
	}
	tmpl, err := find(ctx, cli, UpgradableOf(&target, &up), up.From, up.To)
	if err != nil {
		return refused(err), nil
	}
	if tmpl == nil {
		return Hold{Reason: tenancy.RemovalReleased}, nil
	}
	op = NewUpgrade(TemplateReference(tmpl), owner, target, up, last)
	if err := cli.Create(ctx, op); err != nil && !apierrors.IsAlreadyExists(err) {
		return refused(fmt.Errorf("OperationTemplate %s holds the upgrade, and its Operation cannot be created: %w", tmpl.Name, err)), nil
	}
	return standing(op), nil
}

// standing is what op, as it is, makes of the removal or the upgrade that waits for it. A Tenant's own admins read it, so it
// says nothing of what op holds.
func standing(op *v2alpha1.Operation) Hold {
	name := op.Namespace + "/" + op.Name
	switch last := len(op.Status.Attempts) - 1; {
	case LetGo(op):
		return Hold{Reason: tenancy.RemovalReleased}
	case op.IsTerminal() && op.Status.Request != nil && op.Status.Request.Action == v2alpha1.OperationActionRestart:
		return Hold{Held: true, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation " + name + " to run again", Operation: name}
	case op.IsTerminal() && last >= 0 && op.Status.Attempts[last].Action == v2alpha1.OperationActionRestart && op.Status.Attempts[last].Refused != "":
		return Hold{Held: true, Reason: tenancy.RemovalRestartRefused, Message: fmt.Sprintf("Operation %s did not succeed, and KubeVela could not restart it: a hub admin has to restart or skip it", name), Operation: name}
	case op.IsTerminal():
		return Hold{Held: true, Reason: tenancy.RemovalOperationFailed, Message: fmt.Sprintf("Operation %s did not succeed: restart it, or skip it to go on without it", name), Operation: name}
	}
	return Hold{Held: true, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation " + name, Operation: name}
}
```

Two templates for one change are never chosen between: it is held, and the message names both.

**A step that waits for approval has not been got to**, though the engine has it as `running`. Everything that asks whether a step has begun goes through one function, which leaves out what `status.approval.waitingFor` names:

```go
// pkg/oam/operation/migration.go
// stepsOfType are the steps of op in ws of type typ that have begun. One that waits for approval has not, though the engine has
// it as running.
func stepsOfType(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, typ string) []workflowv1alpha1.StepStatus {
	var out []workflowv1alpha1.StepStatus
	for i := range ws.Steps {
		if awaitsApproval(op, ws.Cluster, ws.Steps[i].Name) {
			continue
		}
		for _, s := range append([]workflowv1alpha1.StepStatus{ws.Steps[i].StepStatus}, ws.Steps[i].SubStepsStatus...) {
			if s.Type == typ {
				out = append(out, s)
			}
		}
	}
	return out
}

// awaitsApproval reports whether step waits in cluster for somebody to approve it.
func awaitsApproval(op *v2alpha1.Operation, cluster, step string) bool {
	return op.Status.Approval != nil && slices.Contains(op.Status.Approval.WaitingFor, v2alpha1.OperationStepRef{Cluster: cluster, Step: step})
}

// waitingStep is the ID of the run of op's step of type typ that waits for KubeVela, or "".
func waitingStep(op *v2alpha1.Operation, typ string) string {
	if op.IsTerminal() {
		return ""
	}
	for i := range op.Status.Workflows {
		for _, s := range stepsOfType(op, &op.Status.Workflows[i], typ) {
			if s.Phase == workflowv1alpha1.WorkflowStepPhaseRunning {
				return s.ID
			}
		}
	}
	return ""
}
```

### Where each is asked

| Change | Asked in | What waits |
|---|---|---|
| An Application is deleted | `application_controller.go`, before its finalizer is worked on: `holdRemoval` | everything. Its status goes on being written |
| An addon is disabled | the same, by the addon's name | the same |
| An addon is upgraded | `application_controller.go`, before anything is rendered: `holdUpgrade` | the whole rollout. What is there stays as it is |
| A component leaves a cluster | garbage collection, through `WaitGCOption` | only that component's objects there, and what they need |
| A part leaves its composition | before its `#delete`, and the parts in it: `Engine.awaitRemoval` | that part, and those made before it that go too |
| A component changes type | `apply` in `generator.go` and `apply.go`: `migrations.applying` | that component, in that cluster |
| A Tenant or Project is deleted | `pkg/controller/tenancy/removal.go` | from the bottom up: a Tenant waits for those below |
| A Tenant moves to a version of its blueprint | `pkg/controller/tenancy/upgrade.go`: `follows` | from the top down: one below waits for the one above |
| A cluster is deleted | `pkg/controller/clusterblueprint/controller.go`: `holdRemoval` | its planes, then what provisioned it |
| A cluster moves to a revision | the same: `holdUpgrade` | the dispatch of the new revision |

**An Application deleted with `--orphan` waits for nothing**, since its workloads stay, and nor does one whose namespace is going, where Kubernetes lets no Operation be created. In `vela-system`, only addons are held: the rest there is the platform's own.

```go
// pkg/controller/core.oam.dev/v1beta1/application/removal.go
// holdRemoval is whether app, which is being deleted, waits for an Operation, which it starts. Nothing of app may go until
// then. One that is let go is never held again, since some of it may be gone.
func (r *Reconciler) holdRemoval(ctx context.Context, app *v1beta1.Application) (operation.Hold, error) {
	var none operation.Hold
	was := app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status
	begun := was == corev1.ConditionUnknown && app.Status.Phase == common.ApplicationDeleting
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || was == corev1.ConditionFalse || begun {
		return none, nil
	}
	var hold operation.Hold
	var err error
	if app.Namespace == oam.SystemDefinitionNamespace {
		hold, err = r.holdAddon(ctx, app, was == corev1.ConditionTrue)
	} else {
		hold, err = r.holdApplication(ctx, app)
	}
	if err != nil {
		return none, fmt.Errorf("find what the removal of Application %s waits for: %w", app.Name, err)
	}
	if !hold.Held && was == corev1.ConditionUnknown {
		// Nothing was ever for it, so there is nothing to say.
		return none, nil
	}
	cond := condition.Condition{Type: tenancy.ConditionRemovalHeld, Status: corev1.ConditionFalse, LastTransitionTime: metav1.Now(),
		Reason: condition.ConditionReason(hold.Reason), Message: hold.Message}
	if hold.Held {
		cond.Status = corev1.ConditionTrue
	}
	app.Status.SetConditions(cond)
	if err := r.patchStatus(ctx, app, common.ApplicationDeleting); err != nil {
		return none, fmt.Errorf("say what the removal of Application %s waits for: %w", app.Name, err)
	}
	return hold, nil
}

// holdApplication is holdRemoval of an app that is no addon's. One whose workloads stay loses nothing, and in a namespace that
// is going Kubernetes lets no Operation be created.
func (r *Reconciler) holdApplication(ctx context.Context, app *v1beta1.Application) (operation.Hold, error) {
	free := operation.Hold{Reason: tenancy.RemovalReleased}
	if meta.FinalizerExists(app, oam.FinalizerOrphanResource) {
		return free, nil
	}
	ns := &corev1.Namespace{}
	err := r.reader().Get(ctx, client.ObjectKey{Name: app.Namespace}, ns)
	gone := apierrors.IsNotFound(err)
	if err != nil && !gone {
		return free, fmt.Errorf("read namespace %s: %w", app.Namespace, err)
	}
	if gone || ns.DeletionTimestamp != nil {
		free.Message = "namespace " + app.Namespace + " is being deleted, and nothing can run in it"
		return free, nil
	}
	first, err := r.lastRuns(ctx, app)
	if err != nil {
		return free, err
	}
	hold, err := operation.HoldRemoval(ctx, r.Client, operation.Removal{
		Target: v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app.Name}, UID: app.UID, By: operation.DeletedBy(app), Application: app,
		Describe: func() (*v2alpha1.OperationRemoved, string) {
			was := &v2alpha1.OperationRemovedApplication{Clusters: clustersOf(app)}
			for _, c := range app.Spec.Components {
				was.Components = append(was.Components, v2alpha1.OperationRemovedComponent{Name: c.Name, Type: c.Type})
			}
			return &v2alpha1.OperationRemoved{UID: app.UID, Namespace: app.Namespace, Application: was}, first
		}})
	if err == nil && !hold.Held && first != "" && app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionTrue {
		// Somebody started one while it was held.
		return operation.Hold{Held: true, Reason: tenancy.RemovalWaitingForOthers, Message: first}, nil
	}
	return hold, err
}

// lastRuns says which Operations that run on app it waits for, or "". A migration among them is asked to end, since the rollout
// it is part of never will.
func (r *Reconciler) lastRuns(ctx context.Context, app *v1beta1.Application) (string, error) {
	running, err := operation.RunningOn(ctx, r.Client, app)
	if err != nil || len(running) == 0 {
		return "", err
	}
	names := make([]string, 0, len(running))
	for _, op := range running {
		if operation.MigrationOf(op, app) {
			if err := operation.EndOperation(ctx, r.Client, app, op); err != nil {
				return "", err
			}
		}
		names = append(names, op.Namespace+"/"+op.Name)
	}
	return "waits for Operation " + strings.Join(names, ", ") + " to be over", nil
}
```

### The hook's deadline

```go
// pkg/controller/core.oam.dev/v2alpha1/operation/hook.go
// hookOf is what op's template says of the change that waits for op, or nil where nothing does. One whose template is gone
// waits for as long as it takes.
func (r *Reconciler) hookOf(ctx context.Context, op *v2alpha1.Operation) (*v2alpha1.OperationHook, error) {
	if !op.Hooked() {
		return nil, nil
	}
	if op.Spec.Pool != nil {
		return &v2alpha1.OperationHook{Timeout: op.Spec.Pool.Timeout}, nil
	}
	if op.Status.Template != nil {
		return op.Status.Template.Spec.Attach.Hook, nil
	}
	tmpl, err := opoperation.TemplateOf(ctx, r.Client, op.Namespace, op)
	if err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	return tmpl.Spec.Attach.Hook, nil
}

// deadline is when the change that waits for op has waited as long as hook has it, or nil if that is never. A restart
// starts the wait again.
func deadline(op *v2alpha1.Operation, hook *v2alpha1.OperationHook) *time.Time {
	if hook == nil || hook.Timeout == nil {
		return nil
	}
	from := op.CreationTimestamp.Time
	for _, a := range op.Status.Attempts {
		if a.Action == v2alpha1.OperationActionRestart && a.Refused == "" && a.StartTime != nil && a.StartTime.After(from) {
			from = a.StartTime.Time
		}
	}
	at := from.Add(hook.Timeout.Duration)
	return &at
}

// due reports whether op is still to be looked at when its deadline comes. That of a removal does not count once it has let go:
// op waits for the target then, not the other way around.
func due(op *v2alpha1.Operation, hook *v2alpha1.OperationHook) bool {
	return !op.LetsGo() && !opoperation.ReachedRemoval(op) && (!op.IsTerminal() || hook.OnTimeout == v2alpha1.OperationOnTimeoutContinue)
}

// expire ends op, whose deadline has passed, and lets the change go on if hook says so.
func expire(op *v2alpha1.Operation, hook *v2alpha1.OperationHook) {
	if !op.IsTerminal() {
		workflowoperation.Cancel(op, fmt.Sprintf("did not succeed within %s", hook.Timeout.Duration))
	}
	if hook.OnTimeout == v2alpha1.OperationOnTimeoutContinue {
		op.Status.Skipped = &v2alpha1.OperationSkipped{Time: metav1.Now()}
	}
}
```

### A component that leaves

Garbage collection hands over everything it is about to delete, before it deletes any of it:

```go
// pkg/resourcekeeper/options.go
// Doomed is a resource that a pass of the garbage collection is about to delete: Object, which Tracker records as Resource.
type Doomed struct {
	Tracker  *v1beta1.ResourceTracker
	Resource v1beta1.ManagedResource
	Object   *unstructured.Unstructured
}

// WaitGCOption is asked, before a pass deletes anything, which of what it is about to delete is to wait. That is neither deleted
// nor let go of, and its tracker stays. It is asked when there is nothing to delete too. With an error, nothing is deleted.
type WaitGCOption func(trackers resourcetracker.Trackers, doomed []Doomed) (waits func(v1beta1.ManagedResource) bool, err error)

// KeepGCOption has a resource that is no longer wanted, which rt records last as mr and is obj, let go of rather than
// deleted where it says so. An error leaves the resource for another pass.
type KeepGCOption func(rt *v1beta1.ResourceTracker, mr v1beta1.ManagedResource, obj client.Object) (bool, error)

// MovedGCOption reports whether the owner is about to delete, itself, a resource that a tracker which stays records, as its
// component was moved. WaitGCOption is asked about those too. The collection does not delete them.
type MovedGCOption func(v1beta1.ManagedResource) bool
```

```go
// pkg/controller/core.oam.dev/v1beta1/application/leaving.go
// ask is a resourcekeeper.WaitGCOption. It says in the Application's status what waits.
func (l *leavings) ask(trackers resourcetracker.Trackers, doomed []resourcekeeper.Doomed) (func(v1beta1.ManagedResource) bool, error) {
	l.trackers = trackers
	var err error
	if l.ops, err = operation.LeavingOf(l.ctx, l.cli, l.app); err != nil {
		return nil, err
	}
	if err := l.takeBack(); err != nil {
		return nil, err
	}
	l.composed = l.composedGoing()
	held, err := l.held(slices.DeleteFunc(doomed, func(d resourcekeeper.Doomed) bool { return d.Tracker.DeletionTimestamp == nil && !l.due(d.Resource) }))
	if err != nil {
		return nil, err
	}
	l.asked = true
	parts, err := l.parts.waiting()
	if err != nil {
		return nil, err
	}
	l.app.Status.Leaving = slices.Concat(held, parts)
	sayHeld(l.app, l.app.Status.Leaving)
	return l.has, nil
}

// held are the components that wait. It has what each has there wait too, and what those depend on.
func (l *leavings) held(doomed []resourcekeeper.Doomed) ([]common.LeavingComponent, error) {
	if len(doomed) == 0 && len(l.composed) == 0 {
		return nil, nil
	}
	free, err := nothingWaits(l.ctx, l.cli, l.app)
	if err != nil || free {
		return nil, err
	}
	if l.templates, err = operation.ComponentRemovals(l.ctx, l.cli); err != nil {
		return nil, err
	}
	if len(l.templates) == 0 && len(l.ops) == 0 {
		return nil, nil
	}
	if l.revisions, err = appkeeper.ListApplicationRevisions(l.ctx, l.cli, l.app.Name, l.app.Namespace); err != nil {
		return nil, fmt.Errorf("list the Application's revisions: %w", err)
	}
	for _, e := range l.composed {
		doomed = append(doomed, l.asDoomed(e))
	}
	if l.migrations, err = operation.Migrations(l.ctx, l.cli); err != nil {
		return nil, err
	}
	if l.moves, err = migrationsOf(l.ctx, l.cli, l.app); err != nil {
		return nil, err
	}
	leavers, err := l.leavers(doomed)
	if err != nil {
		return nil, err
	}
	var out []common.LeavingComponent
	for _, of := range leavers {
		hold, name, err := operation.HoldLeaving(l.ctx, l.cli, l.app, of.Left, of.made, of.placed, l.ops, l.templates)
		if err != nil {
			return nil, fmt.Errorf("find what the removal of %s from cluster %s waits for: %w", of.Component, of.Cluster, err)
		}
		if !hold.Held {
			continue
		}
		for _, k := range of.keys {
			l.waits[k] = true
		}
		l.holdNeeded(of.Left, doomed)
		out = append(out, common.LeavingComponent{Component: of.Component, Type: of.Is.Type, Cluster: of.Cluster, Namespace: of.Is.Namespace, Revision: of.Is.Revision,
			Operation: name, State: leavingState(hold.Reason), Message: hold.Message})
	}
	l.holdParts()
	return out, nil
}

// left is what leaves with d, or nil where that is only something its component no longer has.
func (l *leavings) left(d *resourcekeeper.Doomed) (*operation.Left, error) {
	mr := &d.Resource
	if mr.Component == "" {
		return nil, nil
	}
	left := &operation.Left{Component: mr.Component, Cluster: normaliseCluster(mr.Cluster)}
	was := l.going(left.Component, left.Cluster)
	if len(was) == 0 {
		// A trait's, kept in another cluster than the component.
		home := l.home(left.Component)
		if home == "" {
			return nil, nil
		}
		left.Cluster, was = home, l.going(left.Component, home)
	}
	rev := operation.RecordedFor(d.Tracker, mr)
	if rev == "" {
		rev = d.Object.GetLabels()[oam.LabelAppRevision]
	}
	of := revisionIn(l.revisions, rev)
	if of == nil {
		klog.InfoS("deleting what an Application's component had without looking for an Operation: its ApplicationRevision is gone",
			"application", klog.KObj(l.app), "component", mr.Component, "cluster", left.Cluster, "revision", rev)
		return nil, nil
	}
	typ, there, err := typeOf(of, mr.Component)
	if err != nil || !there {
		return nil, err
	}
	left.Is = v2alpha1.OperationLeavingComponent{Type: bare(typ), Revision: rev}

	var stays []v1beta1.ManagedResource
	if l.app.DeletionTimestamp == nil {
		stays = operation.Placed(l.app, l.trackers, left.Component, left.Cluster)
	}
	if len(stays) == 0 {
		left.Is.Namespace = l.namespaceOf(was, mr)
		return left, nil
	}
	now, _ := typeIn(l.nowRevision(), mr.Component)
	if sameType(now, typ) {
		// It has left only if the same is in another namespace.
		if mr.Namespace == "" || !slices.ContainsFunc(stays, func(o v1beta1.ManagedResource) bool { return operation.Twins(&o, mr) }) {
			return nil, nil
		}
		left.Is.Namespace = mr.Namespace
		return left, nil
	}
	if covered, err := l.migrated(left, now); covered || err != nil {
		return nil, err
	}
	left.Is.Namespace = l.namespaceOf(was, mr)
	return left, nil
}
```

```go
// pkg/oam/operation/leaving.go
// HoldLeaving is how the removal of left stands with its Operation, which it starts if one of templates is for it. ops are what
// LeavingOf gives, to which it adds that. made is when the newest of what left has was created: what an Operation let go before
// then was there before. placed is when app was last rolled out with it there, or when placement took it off: an Operation from
// before then was for an earlier change, that was taken back.
func HoldLeaving(ctx context.Context, cli client.Client, app *v1beta1.Application, left Left, made, placed metav1.Time, ops map[string]*v2alpha1.Operation, templates []*v2alpha1.OperationTemplate) (Hold, string, error) {
	op := NewLeaving("", app, left, 0)
	for again := 1; ops[op.Name] != nil && overBefore(ops[op.Name], app, made, placed); again++ {
		op = NewLeaving("", app, left, again)
	}
	if is := ops[op.Name]; is != nil {
		return standing(is), is.Name, noteRemoverOf(ctx, cli, app, is)
	}
	op.Spec.Removal.RemovedBy = TakenOutBy(app, left)
	return startLeaving(ctx, cli, app, op, ops, templates)
}

// overBefore reports whether op was for an earlier time its component left: app took that back, or op let go of it before what is
// there now was made.
func overBefore(op *v2alpha1.Operation, app *v1beta1.Application, made, placed metav1.Time) bool {
	if op.IsTerminal() && (endedBy(op, app) || op.CreationTimestamp.Before(&placed)) {
		return true
	}
	switch {
	case op.Status.Skipped != nil:
		return op.Status.Skipped.Time.Before(&made) || op.Status.Skipped.Time.Before(&placed)
	case op.Status.Phase == v2alpha1.OperationPhaseSucceeded && op.Status.CompletionTime != nil:
		return op.Status.CompletionTime.Before(&made)
	}
	return false
}

// StillThere is what a cluster still has of what op removes, a component of app or a part of one, that was let go, such as "ConfigMap db", or "".
func StillThere(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation) (string, error) {
	left := LeftOf(op)
	if left.Is.Part != "" {
		if e, err := PartOf(ctx, cli, app, op, false); err != nil || e == nil {
			return "", err
		}
		return "what " + left.Is.Part + " made", nil
	}
	if _, moved := Moved(app, left.Component, left.Cluster); moved && app.DeletionTimestamp == nil {
		// KubeVela says so for as long as anything of it is there. Its tracker no longer says whose a resource is once that is deleted.
		return "what " + left.Component + " has", nil
	}
	tracked := appkeeper.NewAppResourceTracker(app)
	trackers, err := tracked.LoadTrackers(ctx, cli)
	if err != nil {
		return "", fmt.Errorf("find where Application %s is dispatched: %w", app.Name, err)
	}
	if trackers.Root != nil {
		now := rolledOut(app, trackers)
		for _, e := range trackers.Root.Spec.Compositions {
			if e.Path == left.Component && clusterName(e.Cluster) == left.Cluster && !e.Orphan && !KeepsComposition(app, e, now) {
				return "what " + left.Component + " made", nil
			}
		}
	}
	stays := map[string]bool{}
	var going []v1beta1.ManagedResource
	for _, rt := range append(slices.Clone(trackers.History), trackers.Root, trackers.Current) {
		if rt == nil {
			continue
		}
		for _, mr := range rt.Spec.ManagedResources {
			switch {
			case mr.Deleted || mr.Component != left.Component || clusterName(mr.Cluster) != left.Cluster:
			case rt.DeletionTimestamp == nil:
				stays[mr.ResourceKey()] = true
			case !mr.SkipGC:
				going = append(going, mr)
			}
		}
	}
	for i := range going {
		mr := &going[i]
		elsewhere := mr.Namespace != left.Is.Namespace && slices.ContainsFunc(going, func(o v1beta1.ManagedResource) bool { return o.Namespace == left.Is.Namespace && Twins(&o, mr) })
		if stays[mr.ResourceKey()] || elsewhere {
			continue
		}
		live := mr.ToUnstructured()
		if err := cli.Get(multicluster.ContextWithClusterName(ctx, left.Cluster), mr.NamespacedName(), live); err != nil {
			if multicluster.IsNotFoundOrClusterNotExists(err) || meta.IsNoMatchError(err) {
				continue
			}
			return "", fmt.Errorf("look for %s in cluster %s: %w", mr.DisplayName(), left.Cluster, err)
		}
		if tracked.ControlledBy(live) == tracked.Key() || apply.ContainsSharer(live.GetAnnotations()[oam.AnnotationAppSharedBy], tracked.Key()) {
			return mr.Kind + " " + mr.Name, nil
		}
	}
	return "", nil
}
```

A component that leaves, comes back and leaves again gets a second Operation: one that was over before it was last placed belongs to the earlier departure. A change of type does not count as leaving.

### A component that changes type

```go
// pkg/controller/core.oam.dev/v1beta1/application/migration.go
// plan is how comp is to be migrated in cluster, or nil if it is not. It is an error if comp may not be what it is now.
func (m *migrations) plan(comp common.ApplicationComponent, cluster string) (*migrationPlan, error) {
	// A type an override policy gives a placement is not the component's.
	if typ, there := typeIn(m.now, comp.Name); !there || typ != comp.Type {
		return nil, nil
	}
	had, err := m.had(comp.Name, comp.Type, cluster)
	if err != nil {
		if !m.reachable(comp.Type) {
			return nil, nil
		}
		return nil, err
	}
	var plans []*migrationPlan
	for _, h := range had {
		p := &migrationPlan{move: v2alpha1.OperationMove{From: bare(h.typ), To: bare(comp.Type), Revision: h.revision}}
		p.name = operation.MigrationName(m.app, comp.Name, cluster, &p.move, h.finished)
		// One that was started goes on, whatever became of its template since.
		if m.ops[p.name] == nil {
			if p.tmpl, err = operation.PickMigration(m.templates, p.move.From, p.move.To); err != nil {
				return nil, err
			}
			if p.tmpl == nil {
				may, err := m.mayChange(p.move.From, p.move.To)
				if err != nil {
					return nil, err
				}
				if !may {
					return nil, unbackedError{from: p.move.From, to: p.move.To}
				}
				continue
			}
		}
		plans = append(plans, p)
	}
	switch len(plans) {
	case 0:
		return nil, nil
	case 1:
		return plans[0], nil
	}
	return nil, fmt.Errorf("it was half way from %s to %s when it was changed to %s. Go back to either and let that finish first",
		plans[0].move.From, plans[1].move.From, bare(comp.Type))
}

// had are the types component, now typ, had in cluster: in the last rollout that finished, and then in those after it that
// got as far as applying it. There are none if it has been typ all along, or is again what it was in the last rollout that
// finished.
func (m *migrations) had(component, typ, cluster string) ([]hadType, error) {
	applied := m.applied(component, cluster)
	last, after := operation.LastFinished(m.revisions), int64(-1)
	var out []hadType
	lastNum := -1
	if last != nil {
		lastNum, _ = oamutil.ExtractRevisionNum(last.Name, "-")
		for _, rt := range m.trackers.History {
			if rt.Labels[oam.LabelAppRevision] == last.Name {
				after = max(after, rt.Spec.ApplicationGeneration)
			}
		}
		was, there, err := typeOf(last, component)
		if err != nil {
			return nil, err
		}
		if there && sameType(was, typ) {
			return nil, nil
		}
		if there && (slices.ContainsFunc(applied, func(a appliedBy) bool { return m.by(a, component, was) }) || m.migrates(component, typ, cluster, last)) {
			out = append(out, hadType{typ: was, revision: last.Name, finished: last.Status.Workflow.EndTime})
		}
	}
	for _, a := range applied {
		if a.composed != "" {
			rev := latestAs(m.revisions, component, a.composed)
			if rev == nil || sameType(a.composed, typ) {
				continue
			}
			if n, _ := oamutil.ExtractRevisionNum(rev.Name, "-"); n > lastNum {
				out = slices.DeleteFunc(out, func(h hadType) bool { return sameType(h.typ, a.composed) })
				out = append(out, hadType{typ: a.composed, revision: rev.Name})
			}
			continue
		}
		if last != nil && (a.kept || a.generation <= after) {
			continue
		}
		rev := m.revision(a.revision)
		if rev == nil {
			if last != nil || a.kept {
				// Older than the last to finish, or it would not have been trimmed; or nothing says whose it is.
				continue
			}
			return nil, fmt.Errorf("ApplicationRevision %q, which it was applied for, is not there to say which type it was", a.revision)
		}
		was, there, err := typeOf(rev, component)
		if err != nil {
			return nil, err
		}
		if !there || sameType(was, typ) {
			continue
		}
		// The latest of a type stands for it.
		out = slices.DeleteFunc(out, func(h hadType) bool { return sameType(h.typ, was) })
		out = append(out, hadType{typ: was, revision: rev.Name})
	}
	return out, nil
}

// applying is apply, but for a component that is to be migrated: that is applied only while its Operation has a
// migrate-component step waiting for it, which is told how it went. It is not healthy to the rollout until the Operation has
// Succeeded.
func (m *migrations) applying(h *AppHandler, apply oamprovidertypes.ComponentApply) oamprovidertypes.ComponentApply {
	return func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, cluster, namespace string) (*unstructured.Unstructured, []*unstructured.Unstructured, bool, string, error) {
		why := m.run(comp, cluster)
		if why == "" {
			return apply(ctx, comp, patcher, cluster, namespace)
		}
		defer func() { h.recordMigration(comp.Name, cluster, namespace, m.status(comp, cluster)) }()
		if op := m.running(comp, cluster); op != nil {
			_, _, healthy, message, err := apply(ctx, comp, patcher, cluster, namespace)
			if err != nil {
				message = err.Error()
			} else if !healthy && message == "" {
				message = h.messageOf(comp.Name, cluster, namespace)
			}
			if tellErr := m.tell(op, healthy, message); err == nil {
				err = tellErr
			}
			if err != nil || !healthy {
				return nil, nil, false, message, err
			}
			why = appliedAs(bare(comp.Type), op)
		}
		h.recordWaiting(comp, cluster, namespace, errors.New(why))
		return nil, nil, false, why, nil
	}
}

// leaves reports whether obj, which rt records as mr, is of the type that op migrated its component from.
func (m *migrations) leaves(op *v2alpha1.Operation, rt *v1beta1.ResourceTracker, mr *v1beta1.ManagedResource, obj client.Object) (bool, error) {
	from := op.Spec.Migration.From
	if op.Spec.Target.Name != mr.Component || !slices.Contains(op.Spec.Clusters, normaliseCluster(mr.Cluster)) {
		return false, nil
	}
	if slices.ContainsFunc(m.app.Spec.Components, func(c common.ApplicationComponent) bool { return c.Name == mr.Component && sameType(c.Type, from) }) {
		// It has gone back to that type, whose resources come and go as any component's.
		return false, nil
	}
	if rt.Spec.Type != v1beta1.ResourceTrackerTypeRoot && op.CreationTimestamp.Before(&rt.CreationTimestamp) {
		return false, nil
	}
	name := obj.GetLabels()[oam.LabelAppRevision]
	if name == "" {
		return false, nil
	}
	rev := m.revision(name)
	if rev == nil {
		// Revisions are trimmed oldest first, so it is from before what the component is now.
		return true, nil
	}
	typ, there, err := typeOf(rev, mr.Component)
	return there && sameType(typ, from), err
}
```

```go
// pkg/oam/operation/migration.go
// linesOf are the lines pattern matches, of those a crate is at all likely to have.
func linesOf(pattern string) []string {
	var out []string
	add := func(line string) {
		if ok, err := path.Match(pattern, line); ok && err == nil {
			out = append(out, line)
		}
	}
	for major := 1; major <= 20; major++ {
		line := fmt.Sprintf("v%d", major)
		add(line)
		for n := 1; n <= 10; n++ {
			add(fmt.Sprintf("%salpha%d", line, n))
			add(fmt.Sprintf("%sbeta%d", line, n))
		}
	}
	return out
}

// comesFrom reports whether a component of type typ is one that from names, and whether from writes it out.
func comesFrom(from, typ string) (matches, exact bool) {
	if SameType(from, typ) {
		return true, true
	}
	if isType(from) {
		return false, false
	}
	name, _, _ := strings.Cut(typ, "@")
	ok, err := path.Match(from, name)
	return ok && err == nil, false
}

// PickMigration is FindMigration among all, which are migrations.
func PickMigration(all []*v2alpha1.OperationTemplate, from, to string) (*v2alpha1.OperationTemplate, error) {
	var exact, matching []*v2alpha1.OperationTemplate
	for _, t := range all {
		m := t.Spec.Attach.Migration()
		if !SameType(m.To, to) {
			continue
		}
		switch ok, written := comesFrom(m.From, from); {
		case written:
			exact = append(exact, t)
		case ok:
			matching = append(matching, t)
		}
	}
	found := exact
	if len(found) == 0 {
		found = matching
	}
	if len(found) > 1 {
		names := make([]string, 0, len(found))
		for _, t := range found {
			names = append(names, t.Name)
		}
		return nil, fmt.Errorf("more than one OperationTemplate in %s migrates %s to %s: %s", oam.SystemDefinitionNamespace, from, to, strings.Join(names, ", "))
	}
	if len(found) == 0 {
		return nil, nil
	}
	return found[0], nil
}

// MigrationName is the name of the Operation that migrates app's component through move in cluster. Another rollout of
// the same revision, which finished at another time, gives another name.
func MigrationName(app *v1beta1.Application, component, cluster string, move *v2alpha1.OperationMove, finished metav1.Time) string {
	at := ""
	if !finished.IsZero() {
		at = finished.UTC().Format(time.RFC3339)
	}
	return shorten(notInAName.ReplaceAllString(strings.ToLower(app.Name+"-"+component), "-"),
		strings.Join([]string{string(app.UID), component, cluster, move.Revision, at, move.To}, "/"))
}

// Abandoned is why op is no longer wanted: the revision app rolls out does not give the component the type op migrates it to, or
// has the component that op removes where it was. It is "" for one that is still wanted, and for one that is for neither.
func Abandoned(ctx context.Context, cli client.Client, op *v2alpha1.Operation, app *v1beta1.Application) (string, error) {
	if op.Spec.Migration == nil && !IsLeaving(op) || app.Status.LatestRevision == nil || IsLeaving(op) && app.DeletionTimestamp != nil {
		return "", nil
	}
	if m := op.Spec.Migration; m != nil && m.Part != "" {
		if e, err := PartOf(ctx, cli, app, op, false); err != nil || e != nil {
			return "", err
		}
		return fmt.Sprintf("%s is no longer to be migrated to %s", m.Part, m.To), nil
	}
	if part := PartLeaving(op); part != "" {
		if e, err := PartOf(ctx, cli, app, op, false); err != nil || e != nil || RemovalLetGo(op) || ReachedRemoval(op) {
			return "", err
		}
		return part + " is no longer to be removed", nil
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
		return "", fmt.Errorf("get the ApplicationRevision that is rolled out: %w", err)
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return "", fmt.Errorf("read ApplicationRevision %s: %w", rev.Name, err)
	}
	if IsLeaving(op) {
		return stays(ctx, cli, op, app, rev)
	}
	name, to, is := op.Spec.Target.Name, op.Spec.Migration.To, "has no such component"
	for _, c := range rev.Spec.Application.Spec.Components {
		if c.Name == name && SameType(to, c.Type) {
			return "", nil
		}
		if c.Name == name {
			is = "has it as " + c.Type
		}
	}
	return fmt.Sprintf("%s is no longer to be migrated to %s: Application %s %s", name, to, app.Name, is), nil
}
```

A change of type that no template covers is [refused](changes.md#a-new-type), by the webhook and again here.

`had` is what the component was, there: its type in the last rollout that finished, if a tracker still has something of it, and every type applied since. Two of them with a template each means it was changed again half way, and it is refused until one is finished.

The new type is applied while the Operation is at its `migrate-component` step, and not before. Until the Operation has succeeded the component counts as unhealthy, so the Application's workflow waits, and nothing of the old type is collected.

A part inside a composition goes the same way, from an entry rather than a component: [A part inside a composition](changes.md#a-part-inside-a-composition).

### An upgrade

```go
// pkg/oam/operation/upgrade.go
// CurrentUpgrade is the Operation that takes owner through up, the last one started where there have been several, or nil.
func CurrentUpgrade(ctx context.Context, cli client.Reader, owner client.Object, up *v2alpha1.OperationUpgraded) (*v2alpha1.Operation, error) {
	ops, err := UpgradesOf(ctx, cli, owner)
	if err != nil {
		return nil, err
	}
	var current *v2alpha1.Operation
	for _, op := range ops {
		if !sameUpgrade(op.Spec.Upgrade, up) {
			continue
		}
		// Two of the same second are one that is over and the one after it.
		if current == nil || current.CreationTimestamp.Before(&op.CreationTimestamp) || (current.CreationTimestamp.Equal(&op.CreationTimestamp) && endedBy(current, owner)) {
			current = op
		}
	}
	return current, nil
}

// endedBy reports whether owner asked for op to end, and nobody has had it run again since.
func endedBy(op *v2alpha1.Operation, owner client.Object) bool {
	if r := op.Status.Request; r != nil {
		return r.Action == v2alpha1.OperationActionTerminate && r.By == EndedFor(owner)
	}
	for _, a := range slices.Backward(op.Status.Attempts) {
		if a.Refused == "" {
			return a.Action == v2alpha1.OperationActionTerminate && a.By == EndedFor(owner)
		}
	}
	return false
}

// NewUpgrade is the Operation that takes owner, which is target, through up with the OperationTemplate called template. It goes
// with owner. Another upgrade between the same versions has another Operation, once an addon's revision has finished between
// the two or a Tenant or a cluster went back, or where after, the one before it, no longer counts.
func NewUpgrade(template string, owner client.Object, target v2alpha1.OperationTarget, up v2alpha1.OperationUpgraded, after *v2alpha1.Operation) *v2alpha1.Operation {
	of := []string{string(up.UID), up.Revision, up.From, up.To}
	if up.Tenant != nil {
		of = append(of, up.Tenant.BlueprintNamespace, up.Tenant.Blueprint, sinceOf(up.Tenant.Since))
	}
	in := multicluster.Local
	if up.Cluster != nil {
		of, in = append(of, up.Cluster.Blueprint, sinceOf(up.Cluster.Since)), target.Name
	}
	if after != nil {
		of = append(of, after.Name)
	}
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: upgradesIn(owner), Name: shorten("upgrade-"+target.Name, strings.Join(of, "/")),
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(owner, ownerKind(owner))}},
		Spec: v2alpha1.OperationSpec{
			Template: template,
			Target:   &target,
			Clusters: []string{in},
			Upgrade:  &up,
			// That it Succeeded is why the new version may be rolled out, so it is on record for as long as owner is there.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// EndOperation asks for op, which owner no longer wants, to end.
func EndOperation(ctx context.Context, cli client.Client, owner client.Object, op *v2alpha1.Operation) error {
	if op.DeletionTimestamp != nil || op.Status.Request != nil && op.Status.Request.Action == v2alpha1.OperationActionTerminate {
		return nil
	}
	was, now := op.DeepCopy(), metav1.Now()
	asks := op.DeepCopy()
	asks.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: EndedFor(owner), Time: &now}
	err := cli.Status().Patch(ctx, asks, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{}))
	if apierrors.IsConflict(err) || apierrors.IsNotFound(err) {
		// The next reconcile sees what it has become.
		return nil
	}
	if err != nil {
		return fmt.Errorf("end Operation %s, which is no longer wanted: %w", op.Name, err)
	}
	op.Status.Request = asks.Status.Request
	return nil
}

// UpgradeLetGo reports whether op, an upgrade, no longer holds the new version: it has got to its upgrade-target step, or
// somebody or its timeout went on without it. A restart from before the step takes it back.
func UpgradeLetGo(op *v2alpha1.Operation) bool {
	return op.LetsGo() || slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool {
		return slices.ContainsFunc(stepsOfType(op, &ws, UpgradeStepType), func(s workflowv1alpha1.StepStatus) bool {
			// A step before it that failed has it skipped.
			return s.Phase != "" && s.Phase != workflowv1alpha1.WorkflowStepPhasePending && s.Phase != workflowv1alpha1.WorkflowStepPhaseSkipped
		})
	})
}
```

Its Operation is owned by what it upgrades, and named from the versions and when the last finished, so going back and forward again runs it again. Changing the version while it waits ends it and starts the next.

## Pausing the target's reconciliation

```go
// pkg/oam/operation/pause.go
// MayPause reports whether op could have app leave its target as it is, now or once a step runs.
func MayPause(op *v2alpha1.Operation, app *v1beta1.Application) bool {
	return op.Namespace == app.Namespace && op.Spec.Target.OfApplication() && op.Spec.Target.ApplicationName() == app.Name && !op.IsTerminal() &&
		(op.Status.Template == nil || op.Status.Template.Spec.SuspendTargetReconciliation)
}

// PausedIn are the clusters where op's target is left as it is: from the first step in any of them, all those the run is
// not over in. One it has yet to reach is among them, since its first step there doesn't wait for a correction that is
// under way. A run that waits before its first step, for approval or to be resumed, leaves the Application to it.
func PausedIn(op *v2alpha1.Operation) []string {
	if op.IsTerminal() || op.Status.Template == nil || !op.Status.Template.Spec.SuspendTargetReconciliation || !op.Spec.Target.OfApplication() {
		return nil
	}
	var in []string
	begun := false
	for i := range op.Status.Workflows {
		ws := &op.Status.Workflows[i]
		begun = begun || begunIn(op, ws)
		if !WorkflowOver(ws) {
			in = append(in, ws.Cluster)
		}
	}
	if !begun {
		return nil
	}
	return in
}

// Pauses reports whether op has the Application leave component as it is in cluster. A component of "" is what the
// Application has beside its components.
func Pauses(op *v2alpha1.Operation, component, cluster string) bool {
	in := PausedIn(op)
	if len(in) == 0 || op.Spec.Target.Kind == v2alpha1.OperationTargetComponent && op.Spec.Target.Name != component {
		return false
	}
	// A template that runs once does so in the hub, for every cluster the Application is in.
	return op.Status.Template.Spec.Attach.Once() || slices.Contains(in, cluster)
}
```

```go
// pkg/controller/core.oam.dev/v1beta1/application/pause.go
// findPauses reads which Operations pause something of the Application now. Whether a step has started is read past the
// cache, since the step doesn't wait for the cache to hear of it.
func (h *AppHandler) findPauses(ctx context.Context) (pauses, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return nil, nil
	}
	ctx = multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName)
	list := &v2alpha1.OperationList{}
	if err := h.Client.List(ctx, list, client.InNamespace(h.app.Namespace)); err != nil {
		return nil, fmt.Errorf("find the Operations that run on the Application: %w", err)
	}
	var out pauses
	for i := range list.Items {
		op := &list.Items[i]
		if !operation.MayPause(op, h.app) {
			continue
		}
		if h.apiReader != nil {
			live := &v2alpha1.Operation{}
			if err := h.apiReader.Get(ctx, client.ObjectKeyFromObject(op), live); client.IgnoreNotFound(err) != nil {
				return nil, fmt.Errorf("read Operation %s, which runs on the Application: %w", op.Name, err)
			} else if err != nil {
				continue
			}
			op = live
		}
		if len(operation.PausedIn(op)) > 0 {
			out = append(out, op)
		}
	}
	slices.SortFunc(out, func(a, b *v2alpha1.Operation) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// by is the Operation that pauses component in cluster, or nil.
func (p pauses) by(component, cluster string) *v2alpha1.Operation {
	for _, op := range p {
		if operation.Pauses(op, component, normaliseCluster(cluster)) {
			return op
		}
	}
	return nil
}

// withholding is apply, but for what is paused, which it leaves waiting.
func (p pauses) withholding(apply oamprovidertypes.ComponentApply) oamprovidertypes.ComponentApply {
	if len(p) == 0 {
		return apply
	}
	return func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, cluster, namespace string) (*unstructured.Unstructured, []*unstructured.Unstructured, bool, string, error) {
		if op := p.by(comp.Name, cluster); op != nil {
			return nil, nil, false, "left as it is until Operation " + op.Name + " is over", nil
		}
		return apply(ctx, comp, patcher, cluster, namespace)
	}
}

// report has status say what is paused, and for which Operations.
func (p pauses) report(status *common.AppStatus) {
	if len(p) == 0 {
		status.Conditions = slices.DeleteFunc(status.Conditions, func(c condition.Condition) bool { return c.Type == operation.ConditionTargetPaused })
		return
	}
	var says []string
	for _, op := range p {
		what := "the Application"
		if op.Spec.Target.Kind == v2alpha1.OperationTargetComponent {
			what = "component " + op.Spec.Target.Name
		}
		where := " in " + strings.Join(operation.PausedIn(op), ", ")
		if op.Status.Template.Spec.Attach.Once() {
			where = ""
		}
		says = append(says, fmt.Sprintf("%s%s is left as it is until Operation %s is over", what, where, op.Name))
	}
	status.SetConditions(condition.Condition{Type: operation.ConditionTargetPaused, Status: corev1.ConditionTrue, LastTransitionTime: metav1.Now(),
		Reason: "OperationRunning", Message: strings.Join(says, "; ")})
}
```

It counts from the first step in **any** cluster, in all the clusters the run is for. Counting each cluster by itself lets the Application put back what the first steps in the next one have just done.

## Conditions and reasons

| Kind | Condition | True when | Reasons |
|---|---|---|---|
| Operation | `Admitted` | the webhook checked it, and its template was found. The controller sets it | `Checked`, `Refused` |
| Operation | `LeaseHeld` | it holds its target in each cluster | `Acquired`, `Waiting`, `Restarted`, `Released` |
| Operation | `Ready` | it succeeded | its phase |
| Application, SpokeCluster, Tenant, Project | `RemovalHeld` | its deletion waits | the six below |
| Application | `ComponentRemovalHeld` | a component's does | `WaitingForOperation`, `OperationFailed` (a refused restart too), `OperationRefused`, `Released` |
| Application, SpokeCluster, Tenant | `UpgradeHeld` | its upgrade does | the six below |
| Application | `TargetReconciliationSuspended` | a run has it leave something alone | `OperationRunning` |

| Reason for a held change | Means | What a person does |
|---|---|---|
| `WaitingForOthers` | something else has to go, or move, first | nothing |
| `WaitingForOperation` | its Operation runs, or waits for a person | look at the Operation |
| `OperationFailed` | it did not succeed | restart or skip it |
| `RestartRefused` | KubeVela tried to restart it for them, and may not | a hub admin restarts or skips it |
| `OperationRefused` | it could not be started: two templates match, or the namespace has another of that name | what the message says |
| `Released` | nothing waits. The condition is `False` | |

A removal's conditions become `False` when it is let go. `UpgradeHeld` is taken off.

A refusal by the webhook has machine-readable causes in `status.details.causes`, which VelaUX and the CLI go by rather than by the words: `OperationSucceeded`, `OperationStepNotRepeatable`, `OperationStepNotAlone` (with the step) and `OperationLacksAccess` (one for each access).

```go
// pkg/oam/operation/refusal.go
// Refusal is an error made up of causes.
type Refusal struct {
	Message string
	Causes  []metav1.StatusCause
}

// Causes are those of the Refusal in err, if there is one.
func Causes(err error) []metav1.StatusCause {
	var r *Refusal
	if errors.As(err, &r) {
		return r.Causes
	}
	return nil
}

// StepCause is a cause of type typ that is about step.
func StepCause(typ metav1.CauseType, step v2alpha1.OperationStepRef, message string) metav1.StatusCause {
	return metav1.StatusCause{Type: typ, Message: message, Field: workflows.Key(step.Cluster).Child("steps").Key(step.Step).String()}
}

// StepOf is the step that cause is about, if it is about one.
func StepOf(cause metav1.StatusCause) (v2alpha1.OperationStepRef, bool) {
	rest, ok := strings.CutPrefix(cause.Field, workflows.String()+"[")
	if !ok {
		return v2alpha1.OperationStepRef{}, false
	}
	cluster, step, ok := strings.Cut(rest, "].steps[")
	if !ok || !strings.HasSuffix(step, "]") {
		return v2alpha1.OperationStepRef{}, false
	}
	return v2alpha1.OperationStepRef{Cluster: cluster, Step: strings.TrimSuffix(step, "]")}, true
}
```

## Names that are worked out

Names are worked out from what they are for, so that a second look, or a second controller, finds the first's object. Most are kept to 63 characters, and end in 10 of a SHA-256 of what they stand for. The exceptions are in the table: an instance's name is cut to 200, a Lease has 16, and a child has a hash only where its name is too long or taken.

| What | Name |
|---|---|
| An Operation a person runs | `<template>-<target>-<yyyymmdd>-<suffix>`, made by the CLI or VelaUX |
| The engine's instance, for each cluster | `<operation>-<10 hex>`, the name cut to 200, with a hash of its UID, name and cluster. Its ConfigMap is `workflow-<that>-context`, and the Secret with sensitive source fields `workflow-<that>-sources` |
| What an addon's upgrade staged | `<application>-staged-<10 of the digest>` |
| A Lease | `op-` and 16 hex characters of `sha256(namespace/kind/application+tenant/name/cluster)` |
| A removal | `remove-<name>`, with a hash of its kind and UID. In `vela-system` for a Tenant, Project or addon, else beside its target |
| An upgrade | `upgrade-<name>`, with a hash of what is upgraded, both versions, and the upgrade before it. Beside its owner, or in `vela-system` for a Tenant |
| A migration | `<application>-<component>`, with a hash of the Application's UID, the cluster, the revision it leaves and when that finished, and the type it goes to |
| A child | from its parent, step, pass of the loop, component and cluster |

```go
// pkg/oam/operation/removal.go
// NewRemoval is the Operation that removes target, which removed says more of, with the OperationTemplate called template.
// It is in vela-system, which outlives the target, or in the Application's or the SpokeCluster's own namespace, whose people it
// is for. Another target of the same name has another Operation.
func NewRemoval(template string, target v2alpha1.OperationTarget, removed v2alpha1.OperationRemoved) *v2alpha1.Operation {
	on := target.Name
	if target.Tenant != "" {
		on = target.Tenant + "-" + target.Name
	}
	namespace, in := oam.SystemDefinitionNamespace, multicluster.Local
	if target.Kind == v2alpha1.OperationTargetApplication || target.Kind == v2alpha1.OperationTargetCluster {
		namespace = removed.Namespace
	}
	if target.Kind == v2alpha1.OperationTargetCluster {
		in = target.Name
	}
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: shorten("remove-"+on, string(target.Kind)+"/"+string(removed.UID))},
		Spec: v2alpha1.OperationSpec{
			Template: template,
			Target:   &target,
			Clusters: []string{in},
			Removal:  &removed,
			// That it Succeeded is why the target may go, so it is not collected before KubeVela has seen it.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// TargetKey is where the Tenant, the Project, the Application, the SpokeCluster or the addon's that target, of an Operation in namespace,
// names is.
func TargetKey(namespace string, target *v2alpha1.OperationTarget) client.ObjectKey {
	switch target.Kind { //nolint:exhaustive // the rest are removed by nobody
	case v2alpha1.OperationTargetProject:
		return client.ObjectKey{Namespace: tenancy.TenantNamespace(target.Tenant), Name: target.Name}
	case v2alpha1.OperationTargetAddon:
		return client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: addonutil.Addon2AppName(target.Name)}
	case v2alpha1.OperationTargetApplication, v2alpha1.OperationTargetCluster:
		return client.ObjectKey{Namespace: namespace, Name: target.Name}
	}
	return client.ObjectKey{Name: target.Name}
}
```

```go
// pkg/oam/operation/target.go
// RunName is what an Operation somebody starts of template against target is called: what ran, on what and when, and
// suffix to tell two of them apart. The first part is cut for the whole to fit a label.
func RunName(template string, target *v2alpha1.OperationTarget, now time.Time, suffix string) string {
	on := "op"
	if target != nil {
		on = target.Name
	}
	end := now.UTC().Format("-20060102-") + suffix
	what := naming.DefinitionNameOf(template) + "-" + on
	return strings.TrimRight(what[:min(len(what), maxChildName-len(end))], "-.") + end
}
```

Those KubeVela starts for a change keep their record (`ttlSecondsAfterFinished: 0`), since the change is told from its record that it need not wait again.

## Step definitions and CUE packages

`vela/operation` has the steps that need the controller. Each call is answered from the context, by the controller that runs the step, so outside an Operation they fail with a message that says so. **Register the packages with both compilers**, `pkg/cue/cuex/compiler.go` and `pkg/workflow/providers/compiler.go`: with one only, a definition compiles in the controller and fails everywhere else.

```cue
// operation.cue
// Starts an Operation for each component it selects, and waits for them. In a step of an Operation only.
#Dispatch: {
	#provider: "operation"
	#do:       "dispatch"

	$params: {
		// Which components, by all that is given.
		selector: {
			componentType?: string
			matchLabels?: [string]: string
		}
		// The OperationTemplate each child runs, which the template of this Operation must name in a step.
		template: string
		// The cluster the children act on. The step's own, if left out.
		cluster?: string
		parameters?: {...}
		inheritParameters?: [...string]
		onChildFailure?: "continue" | "failFast" | {threshold: int & >=0}
		onMissing?:      "Fail" | "Skip"
		retention?: {...}
	}

	$returns?: {
		succeeded: int
		failed:    int
		children: [...{
			name:      string
			step:      string
			template:  string
			component: string
			cluster:   string
			phase?:    string
			message?:  string
		}]
	}
}

// Suspends, resumes, restarts, terminates or rolls back the workflow of the Application this Operation runs against. In a
// step of an Operation only. A rollback and a restart from one step need more than the Application's status: KubeVela does
// them itself for a template in the system namespace, and for any other they are done as whoever its steps run as.
#ControlWorkflow: {
	#provider: "operation"
	#do:       "control"

	$params: {
		action: "suspend" | "resume" | "restart" | "terminate" | "rollback"
		// The step to suspend, resume or restart from. The whole workflow, and for the first two its rollouts, if left out or empty.
		step?: string
		// The revision to roll back to, by its name or number, such as v3. The last that succeeded, if left out or empty.
		// No revision is deleted for one that is named.
		revision?: string
	}
}

// Has the component this Operation migrates applied as its new type, and waits for it to be healthy. In a step of an
// Operation whose template has attach.hook.migrate only. The Application's rollout applies it, as it would without a migration.
#MigrateComponent: {
	#provider: "operation"
	#do:       "migrate"

	$params: {}
}

// Lets the Tenant or the Project this Operation removes go, and waits until it is gone. In a step of an Operation whose
// template has attach.hook.remove only.
#RemoveTarget: {
	#provider: "operation"
	#do:       "remove"

	$params: {}
}

// Rolls out the new version of the addon, or of the blueprint of the Tenant or the cluster, this Operation upgrades, and waits
// until that has finished. In a step of an Operation whose template has attach.hook.upgrade only.
#UpgradeTarget: {
	#provider: "operation"
	#do:       "upgrade"

	$params: {}
}

// Records something on the target of this Operation: in status.operationStatus of its Application, in the entry for this
// component and cluster. In a step of an Operation only. KubeVela writes it, whoever the steps run as, and nowhere else.
#WriteStatus: {
	#provider: "operation"
	#do:       "write-status"

	$params: {
		// What to record. Merged into what is there: a field set to null is taken out, and a list replaces the one before it.
		patch: {...}
	}
}
```

```cue
// access.cue
// These ask what whoever runs the Operation may do, before the step does it. In a step of an Operation only. In one that
// nobody started, such as a migration or an addon's hook, they say whether what it changes takes it there. A no ends the
// step and the run, and the calls written after it are not made, unless optional is true: allowed then says so, and reason
// why. KubeVela checks each cluster again when a step reaches it, so leaving these out allows nothing more.

// Whether they may operate on a cluster. It does not say that the cluster exists.
#Cluster: {
	#provider: "access"
	#do:       "cluster"

	$params: {
		name:     string & !=""
		optional: *false | bool
	}

	$returns?: {
		allowed: bool
		reason:  string
	}
}

// Whether they may operate on an Application in the Operation's namespace.
#Application: {
	#provider: "access"
	#do:       "application"

	$params: {
		name:     string & !=""
		optional: *false | bool
	}

	$returns?: {
		allowed: bool
		reason:  string
	}
}

// Whether they may run an OperationTemplate.
#OperationTemplate: {
	#provider: "access"
	#do:       "operation-template"

	$params: {
		name:      string & !=""
		namespace: *"vela-system" | string
		optional:  *false | bool
	}

	$returns?: {
		allowed: bool
		reason:  string
	}
}
```

`vela/access` lets a step author ask whether whoever runs the Operation may reach something, and give a better message than the client would. It is a courtesy: the client asks whatever the step does.

The shipped steps, each `idempotent: true` and labelled `scope.oam.dev/operation: "true"`:

```cue
import (
	"vela/operation"
)

"dispatch-operations": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Start an Operation for each component selected, and wait for them. In an OperationTemplate only."
}
template: {
	dispatch: operation.#Dispatch & {
		$params: parameter
	}

	parameter: {
		// +usage=Which of the Application's components to act on, by all that is given
		selector: {
			// +usage=The type of the components, such as postgres. One with no version is any version of it
			componentType?: string
			// +usage=Labels that the component's main object has
			matchLabels?: [string]: string
		}
		// +usage=The OperationTemplate each component gets, of scope Component: its name, or <crate>/<line>/<name> for one a crate ships. It has to be written here, not come from an input
		template: string
		// +usage=The cluster to act on. If left out, the one this workflow runs in, or in the removal of an Application each one it is in
		cluster?: string
		// +usage=Parameters for the OperationTemplate
		parameters?: {...}
		// +usage=Names of this Operation's own parameters to pass on with their values
		inheritParameters?: [...string]
		// +usage=What happens when some fail: continue succeeds if any did, failFast stops the others and fails, and threshold succeeds if at least so many did, 0 being whatever they do. It is continue if left out, but each must succeed in the removal of an Application. One not over at the step's timeout is ended, and has failed
		onChildFailure?: "continue" | "failFast" | close({threshold: int & >=0})
		// +usage=What happens when no component is selected
		onMissing: *"Skip" | "Fail"
		// +usage=How long each Operation is kept once over. As this one, if left out
		retention?: {
			ttlSecondsAfterFinished?: int & >=0
			onFailure?:               "Retain" | "Delete"
		}
	}
}
```

```cue
import (
	"vela/operation"
)

"write-status": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Record something about what an Operation runs against, such as when it was last backed up, in its Application's status. In an OperationTemplate only."
}
template: {
	write: operation.#WriteStatus & {
		$params: patch: parameter.patch
	}

	parameter: {
		// +usage=What to record, merged into what is there. A field set to null is taken out. Never put a credential here: whoever can read the Application can read it
		patch: {...}
	}
}
```

```cue
import (
	"vela/operation"
)

"migrate-component": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Apply the component an Operation migrates as the type it moves to, and wait for it to be healthy. In an OperationTemplate with attach.hook.migrate only."
}
template: {
	migrate: operation.#MigrateComponent & {
		$params: {}
	}

	parameter: {}
}
```

```cue
import (
	"vela/operation"
)

"remove-target": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Let the Tenant, Project, addon or Application an Operation removes go, or the component of one leave its cluster, and wait until it is gone. In an OperationTemplate with attach.hook.remove only."
}
template: {
	remove: operation.#RemoveTarget & {
		$params: {}
	}

	parameter: {}
}
```

```cue
import (
	"vela/operation"
)

"upgrade-target": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Roll out the new version of what an Operation upgrades, and wait until that has finished. In an OperationTemplate with attach.hook.upgrade only."
}
template: {
	upgrade: operation.#UpgradeTarget & {
		$params: {}
	}

	parameter: {}
}
```

```cue
import (
	"vela/operation"
)

"application-workflow": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Suspend, resume, restart, terminate or roll back the workflow of the Application an Operation runs against. In an OperationTemplate only."
}
template: {
	control: operation.#ControlWorkflow & {
		$params: parameter
	}

	parameter: {
		// +usage=What to do. A rollback puts the Application back to its last revision that succeeded, or to the one given
		action: "suspend" | "resume" | "restart" | "terminate" | "rollback"
		// +usage=The step to suspend, resume or restart from. The whole workflow, if left out or empty
		step?: string
		// +usage=The revision to roll back to, by its name or number, such as v3. The last that succeeded, if left out or empty
		revision?: string
	}
}
```

The templates the chart ships for an Application's own workflow:

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: workflow-restart
  namespace: '{{ include "systemDefinitionNamespace" . }}'
  annotations:
    definition.oam.dev/description: Run the Application's workflow again, from the start or from one step.
  labels:
    definition.oam.dev/crate: workflow
spec:
  description: Run the Application's workflow again, from the start or from one step.
  attach:
    scope: Application
    runOnce: true
  runAs:
    serviceAccountName: vela-workflow-controls
  concurrency: Allow
  parameters:
    cue: |
      parameter: {
      	// +usage=The step to restart from. From the start, if left out
      	step: *"" | string
      }
  workflow:
    steps:
      - name: restart
        type: application-workflow
        meta:
          impact: Disruptive
        properties:
          action: restart
          step: $(context.operationParams.step)
```

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata:
  name: workflow-rollback
  namespace: '{{ include "systemDefinitionNamespace" . }}'
  annotations:
    definition.oam.dev/description: Put the Application back to its last revision that succeeded, or to one you choose.
  labels:
    definition.oam.dev/crate: workflow
spec:
  description: Put the Application back to its last revision that succeeded, or to one you choose.
  attach:
    scope: Application
    runOnce: true
  runAs:
    serviceAccountName: vela-workflow-controls
  concurrency: Allow
  parameters:
    cue: |
      parameter: {
      	// +usage=The revision to go back to, by its name or number, such as v3. The last that succeeded, if left out
      	revision: *"" | string
      }
  workflow:
    steps:
      - name: rollback
        type: application-workflow
        meta:
          impact: Disruptive
        properties:
          action: rollback
          revision: $(context.operationParams.revision)
```

`workflow-suspend`, `workflow-resume` and `workflow-terminate` are the same with another `action`.

## Crates

Each line of a crate may have an `operations/` folder, `v1/operations/` say, of OperationTemplates in YAML or CUE. There is none for all lines, and folders within it aren't read. They are installed after the crate's definitions, in tiers, so that one is there before another that dispatches it.

```go
// pkg/crate/operations.go
// readOperationsDir reads the OperationTemplates of every file directly in
// dir, in filename order. Files take the forms auxiliary/ takes. A missing
// dir means the line has no operations.
func readOperationsDir(fsys fs.FS, dir string, warnings *[]string) ([]map[string]interface{}, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read operations dir: %w", err)
	}
	var out []map[string]interface{}
	seen := map[string]bool{}
	for _, entry := range entries {
		p := path.Join(dir, entry.Name())
		if entry.IsDir() {
			notePlacement(warnings, fmt.Sprintf("%s is not read; operations/ does not recurse into sub-folders", p))
			continue
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", p, err)
		}
		decoded, err := decodeAuxiliaryFile(entry.Name(), data)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", p, err)
		}
		for _, obj := range decoded {
			if err := checkOperation(obj, p, warnings); err != nil {
				return nil, err
			}
			name := memberName(obj)
			if seen[name] {
				return nil, fmt.Errorf("%s: the line already has an operation %s", p, name)
			}
			seen[name] = true
			out = append(out, obj)
		}
	}
	return out, nil
}

// checkOperation rejects an object of operations/ that is not an
// OperationTemplate a crate can name, naming the file at p.
func checkOperation(obj map[string]interface{}, p string, warnings *[]string) error {
	if !isOperationTemplate(obj) {
		return fmt.Errorf("%s holds a %v; operations/ takes OperationTemplates only", p, obj["kind"])
	}
	name := memberName(obj)
	if name == "" {
		return fmt.Errorf("operation template in %s has an empty metadata.name", p)
	}
	if errs := validation.IsDNS1123Subdomain(name); len(errs) > 0 {
		return fmt.Errorf("operation template in %s has invalid metadata.name %q: %s", p, name, strings.Join(errs, "; "))
	}
	if len(name) > naming.MaxLabelValueLen {
		return fmt.Errorf("operation template in %s has metadata.name %q longer than %d characters; crate references use it as a label value", p, name, naming.MaxLabelValueLen)
	}
	if err := checkObjectPlacement(obj, p); err != nil {
		return err
	}
	if value, marked, _ := objectPlacementValue(obj); marked && value == oam.PlacementRuntime {
		notePlacement(warnings, fmt.Sprintf("%s has placement annotation %q; an operation stays on the hub, so the annotation is ignored", p, value))
	}
	return nil
}
```

```go
// pkg/crate/service/operations.go
// operationsTiers arranges the operations of lines, those parsed installs,
// into tiers, each after every tier it needs.
func operationsTiers(parsed *crate.Crate, lines []string) ([]*operationsTier, error) {
	var all []*plannedOperation
	operations, definitions := map[string]*plannedOperation{}, map[string]string{}
	for _, v := range lines {
		line := parsed.Lines[v]
		if len(line.Definitions) == 0 {
			continue
		}
		for _, def := range line.Definitions {
			definitions[installedName(parsed.Name, v, def)] = v
		}
		for _, obj := range line.Operations {
			op := &plannedOperation{line: v, ref: naming.Reference(parsed.Name, v, shortName(obj)), object: obj, definitions: []string{v}}
			all = append(all, op)
			operations[installedName(parsed.Name, v, obj)] = op
		}
	}
	for _, op := range all {
		if err := op.link(operations, definitions); err != nil {
			return nil, fmt.Errorf("render crate %s: operation %s: %w", parsed.Name, op.ref, err)
		}
	}
	for _, op := range all {
		if err := op.settle(nil); err != nil {
			return nil, fmt.Errorf("render crate %s: %w", parsed.Name, err)
		}
	}

	slices.SortStableFunc(all, func(a, b *plannedOperation) int { return a.depth - b.depth })
	var tiers []*operationsTier
	last := map[string]*operationsTier{}
	depth := map[*operationsTier]int{}
	for _, op := range all {
		t := last[op.line]
		if t == nil || depth[t] != op.depth {
			nth := 1
			if t != nil {
				nth = t.nth + 1
			}
			t = &operationsTier{line: op.line, nth: nth}
			tiers = append(tiers, t)
			last[op.line], depth[t] = t, op.depth
		}
		op.tier = t
		t.objects = append(t.objects, op.object)
		for _, v := range op.definitions {
			if !slices.Contains(t.definitions, v) {
				t.definitions = append(t.definitions, v)
			}
		}
		for _, below := range op.dispatches {
			if !slices.Contains(t.operations, below.tier) {
				t.operations = append(t.operations, below.tier)
			}
		}
	}
	return tiers, nil
}

// settle works out p's depth, below the operations in above.
func (p *plannedOperation) settle(above []*plannedOperation) error {
	if p.depth > 0 {
		return nil
	}
	if i := slices.Index(above, p); i >= 0 {
		said := "operation " + p.ref
		for n, next := range append(slices.Clone(above[i+1:]), p) {
			if n > 0 {
				said += ", which"
			}
			said += " dispatches " + next.ref
		}
		return fmt.Errorf("%s again, which would never end", said)
	}
	deepest := 0
	for _, below := range p.dispatches {
		if err := below.settle(append(slices.Clone(above), p)); err != nil {
			return err
		}
		deepest = max(deepest, below.depth)
	}
	p.depth = deepest + 1
	return nil
}

func installedName(crateName, line string, obj map[string]interface{}) string {
	return naming.DefinitionName(crateName, line, shortName(obj))
}
```

## Roles

The Permissions KEP's generator writes these from the templates there are. An aggregated role costs nothing to keep: it follows its labels.

| Role | Grants |
|---|---|
| `vela:operations:all`, `:module:<m>`, `:category:<c>`, `:<namespace>.<name>` | `invoke` on all, a crate's, a category's or one template |
| any of them with `:impact:<safe, disruptive or irreversible>` | the same, only those whose highest step impact is that |
| `vela:operations:approve`, and `:approve:` before any level | `approve`. Made only for templates that can wait for it |
| `vela:operations:skip` | `skip`, on everything. It isn't in any of the others |
| `<a cluster's use role>:operate` | `operate` on the clusters that role is for |

```go
// pkg/access/roles/operations.go
// ImpactRank orders impacts; an unknown one ranks highest, so it is never invoked by accident.
func ImpactRank(i v1alpha1.OperationImpact) int {
	for n, x := range Impacts {
		if x == i {
			return n
		}
	}
	return len(Impacts)
}

// ApproveRole names the role that approves what an operation role runs: vela:operations:approve:module:postgres beside
// vela:operations:module:postgres.
func ApproveRole(operationRole string) string {
	if operationRole == RoleOperationsAll {
		return RoleOperationsApprove
	}
	return RoleOperationsApprove + ":" + strings.TrimPrefix(operationRole, operationsPrefix)
}

// approvals writes the roles that approve Operations: one for each template that can wait for it, and the levels that have
// such a template in them.
func (b *builder) approvals() {
	approve := []string{access.VerbApprove}
	b.add(RoleOperationsSkip, []rbacv1.PolicyRule{rule([]string{access.VerbSkip}, GroupCore, "operationtemplates")}, nil)
	b.add(RoleOperationsApprove, []rbacv1.PolicyRule{rule(approve, GroupCore, "operationtemplates")}, nil)
	level := func(role string, labels map[string]string) {
		b.aggregate(ApproveRole(role), metav1.LabelSelector{MatchLabels: labels})
	}
	for _, t := range b.in.OperationTemplates {
		if !t.Held {
			continue
		}
		q, impact := access.QualifiedName(t.Namespace, t.Name), string(t.Impact)
		lbls := map[string]string{LabelApprovalImpact: impact}
		if t.Namespace == b.in.SystemNamespace {
			lbls[LabelApproval] = "true"
			level(ImpactRole("", t.Impact), map[string]string{LabelApproval: "true", LabelApprovalImpact: impact})
			if m := LabelValue(t.Module); m != "" {
				lbls[LabelApprovalModule] = m
				level(OperationModuleRole(m), map[string]string{LabelApprovalModule: m})
				level(ImpactRole(OperationModuleRole(m), t.Impact), map[string]string{LabelApprovalModule: m, LabelApprovalImpact: impact})
			}
			if c := LabelValue(t.Category); c != "" {
				lbls[LabelApprovalCategory] = c
				level(OperationCategoryRole(c), map[string]string{LabelApprovalCategory: c})
				level(ImpactRole(OperationCategoryRole(c), t.Impact), map[string]string{LabelApprovalCategory: c, LabelApprovalImpact: impact})
			}
		}
		r := b.add(ApproveRole(OperationRole(t.Namespace, t.Name)), []rbacv1.PolicyRule{rule(approve, GroupCore, "operationtemplates", q)}, lbls)
		r.Annotations = map[string]string{AnnotationName: t.Namespace + "/" + t.Name}
	}
}
```

A template's impact is the highest among its steps. An impact nobody knows counts as the highest.

## CLI

`vela op` (or `vela operation`). Each asks as the person in the kubeconfig, and the webhook decides.

| Command | Flags of its own | What it does |
|---|---|---|
| `run [template]` | the target: `-a/--app` with or without `-C/--component`, `--cluster-target`, `--pool` or `--shared`; `--clusters`, `--set name=value`, `--values <file>`, `--ttl`, `--on-failure` | creates one, and follows it until it is over or needs somebody. In a terminal it asks for what is left out |
| `render [template]` | the same | a server-side dry run: prints what `run` would create, or why it would be refused |
| `list` | the target | what the person may run there |
| `history` | the target, `--status`, `--started-by`, `-A`, `-o` | runs there have been |
| `status <name>` | `--cluster`, `-s/--step`, `-t/--tree` | the run, or a tree with its children |
| `logs <name>` | `-s/--step`, `--cluster`, `-o` | a step's pods. Ends when the step does |
| `restart <name>` | `-s/--step`, `--only`, `--failed-only`, `--cluster`, `--refresh-inputs`, `--force` | asks first when it is forced, unless `--yes` |
| `suspend`, `resume <name>` | `-s/--step` | |
| `terminate`, `approve`, `skip <name>` | | `skip` is for a held change only |

`vela delete` and `vela addon disable` and `upgrade` say when they are held and by what, and how to go on. Neither waits for good.

## VelaUX

The server asks the hub as the person, so the hub's answer is the one that counts. VelaUX's own permission is a first check, and decides what is shown.

Services are `pkg/server/domain/service/operation*.go` and `addon_{removal,upgrade*}.go`. Screens are `packages/velaux-ui/src/pages/Operations/` and `ClusterInfra/`. [VelaUX](velaux.md) has every route and body, when each button and badge shows, and which file has what. [What each screen shows](README.md#addendum-the-screens) is in the KEP.

## Rules that are easy to get wrong

Each was a bug in the prototype, or nearly one, and has a test.

| Rule | What happens without it |
|---|---|
| **Read the Operation live at the start of each reconcile** | A stale status runs a step again |
| **Put an unsafe step on record before it runs** | KubeVela restarts in the middle of it, and does it a second time |
| **Pin the definitions, children's templates and sources as it starts** | An upgrade of an addon changes a run half way |
| **Read the target from its latest revision, not from the definitions of now** | Removing a component's crate breaks the operation that would back it up |
| **Read a component as each cluster's overrides have it** | A step reads another cluster's values, or looks for an object by the wrong name |
| **`context.namespace` is the target's, `context.appNamespace` the Application's** | A placement elsewhere is looked for in the wrong namespace |
| **An outage that comes back as several errors in one is still an outage** | A run ends Failed because a cluster was out of reach for a moment |
| **A pause counts in every cluster from the first step in any** | The Application undoes the first step in the second cluster |
| **A step that waits for approval is `running` to the engine.** Ask `stepsOfType`, never the phase alone | `approval: {before: remove}` lets the target go before anybody has approved it |
| **An approval compares people, not usernames** | Somebody assumes the admin role and approves their own |
| **Ask who may reach a cluster in the client, by the request's path** | A step names one cluster and writes to another |
| **A template's own account is the project on a joined cluster** | A template takes a project past its own access |
| **A restart is as whoever restarts it** | It runs with the rights of somebody who left |
| **A request's patch names every field, and clears those left out** | `--only` is lost, and every step after runs too |
| **Reset steps with the engine's own code, not a copy** | Later passes of a loop stay skipped |
| **Taking the finalizer off a held removal takes `skip`, on the run's own copy of the template once that is deleted** | Anybody who may edit an Application gets past its backup |
| **A second departure is a second Operation** | The second time, nothing is backed up |
| **A component moved by placement is a removal too, and asked about** | It is deleted with no Operation |
| **Probe writes keep when a revision was dispatched** | One cluster upgrade is taken for another |
| **A rollout marks a pool's cluster as updated only as it moves it** | `afterUpdate` runs on a cluster that never moved |
| **With the gate off, a deleted Operation can still go** | Its namespace never finishes deleting |
| **Logs are read in the cluster and namespace the pod is in** | A project's member is refused, or reads another's |
| **The API server keeps whole seconds**, so round a start up | A run starts before its delay is over |
| **Follow a step's log beside the step** | `vela op logs` never returns |

## Where it meets the other KEPs

| KEP | Which calls which | The rule |
|---|---|---|
| 2.36 Projects and Tenants | their controller calls `HoldRemoval` and `HoldUpgrade` | a Tenant is removed from the bottom up and upgraded from the top down. Its admins are told that it waits and may restart, but nothing of what the hub's Operation holds |
| 2.37 Access | this asks its `Decider`: `invoke`, `operate`, `operate-irreversible`, `approve`, `skip`, `use`. It makes the roles | `--access-mode` softens what is about grants, and nothing else |
| 2.1 to 2.5 Cluster and dispatch | the blueprint and rollout controllers call `HoldRemoval` and `HoldUpgrade`. A pool's own `beforeUpdate`, `afterUpdate` and `beforeRemove` are Operations with `spec.pool`, from templates of scope `None` or `Cluster` | the pool's own runs first, then the platform's hook. A failed `beforeUpdate` leaves the cluster `Waiting` in its rollout; a failed hook or `afterUpdate` fails it. Every step runs on the hub, on a cluster with its own component-controller too |
| 2.39 Triggers | a trigger creates an Operation | as its own account, which needs `invoke` as anybody does |
| 2.40 Compositions | `pruneCompositions` runs ahead of garbage collection, and asks the removal hook first. `migrations.applied` and `AppHandler.leave` read a tracker's composition entries as well as its resources | what is made and deleted with a resource belongs to a composition, what somebody does to it to an Operation |
| 2.16 Expressions | this gives its context surface | `context.operationParams`, `context.migration`, `context.removal`, `context.upgrade` exist only here |

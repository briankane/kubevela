# Design 05: Alignment with the Access Model

**Status:** In progress. A design consideration raised while drafting [KEP-2.37](../../2.37-access-model/README.md),
not yet agreed for KEP-2.15. Nothing in the KEP depends on it, and each change can be taken or left on its own.
The RBAC behaviour Changes 1 and 2 rely on (a review in the Operation's namespace answered by a `RoleBinding` there,
for a cluster-scoped resource too, and the escalation check on custom verbs) has been run on a cluster; see KEP-2.37's
[Checked on a cluster](../../2.37-access-model/README.md#checked-on-a-cluster).

**Companion to:** [KEP-2.15](../README.md), in particular [Permissions](../README.md#permissions), and
[Design 03](./03-permission-components.md#the-administrative-shape-this-implies).

> **TL;DR**
> - KEP-2.37 generates a role per thing there is to grant and grants it from a Tenant. `OperationTemplate`s fit as they
>   are: a role per template, `invoke` unchanged, `operate` and `operate-irreversible` unchanged.
> - **Change 1:** check `invoke` in the `Operation`'s namespace, not the template's. A team's grant then lives with the
>   team, and Kubernetes' own escalation check still stops a team granting itself a template it was not given.
> - **Change 2:** check cluster `operate` in the `Operation`'s namespace too, and derive it from the project's targets,
>   so "may operate on `prod-eu`" is granted per project, not cluster-wide.
> - **Applications need no role of their own.** `operate` on every Application in a namespace is one rule in a project
>   role; the project is the unit of trust.
> - **Change 3:** ship the workflow controls (`suspend`, `resume`, `restart`, `rollback`, `terminate`) as
>   `OperationTemplate`s. Today they are client-side writes to the Application, its status and its tracker, so anyone
>   who can run them can also rewrite what they touch.
> - **Change 4:** a template that names no account runs as its home's identity, not a platform default.

## What KEP-2.37 needs from operations

KEP-2.37 gives people roles in projects (`viewer`, `operator`, `developer`, `admin`) and gives projects grants, written
by a Tenant controller as ordinary RBAC. For operations it adds no checks. It generates the roles KEP-2.15's checks ask
about and grants them:

| KEP-2.15 check | Unchanged verb | Role KEP-2.37 generates |
|---|---|---|
| may the invoker use the template | `invoke` on `operationtemplates` | `vela:operations:<template>`, plus levels by module, category and impact |
| may they act on the target | `operate`, `operate-irreversible` on `applications` | carried by the project roles |
| may they act on it there | `operate` on `virtualclusters` | one per named cluster set |

For one invocation (alice runs `s3-backup` against `payments` in `payments-prod`), the three checks and what grants each:

| Check | SubjectAccessReview | Granted by | Generated role |
|---|---|---|---|
| template | `invoke` `operationtemplates/vela-system.s3-backup` in `payments-prod` | the Tenant's `operations` list for the project | one per template, and levels |
| target | `operate` `applications/payments` in `payments-prod` | her project role | none |
| clusters | `operate` `virtualclusters/prod-eu` in `payments-prod`, for each cluster the operation runs in | the project's targets | one per cluster and cluster set |

Three facts on the Tenant (her role, the project's operations, the project's targets) and no hand-written RBAC.

The `operator` project role is the one operations most need: `operate` on the project's Applications and the safe and
disruptive templates, without the right to edit an Application. Both changes below exist to make that role real.

## Change 1: check `invoke` where the Operation is

### Today

`invoke` is checked in the template's namespace, because an RBAC grant lives where the resource it protects lives.
[Design 03](./03-permission-components.md#the-administrative-shape-this-implies) sets out what that costs: a team's
access is split across two namespaces, the `invoke` half sits in `vela-system` beside every other team's, and adding a
template to a team's rota needs write access to `vela-system`. It accepts that cost for one reason, that a team must
not be able to grant itself any template on the cluster.

### Proposed

The `SubjectAccessReview` for `invoke` names the `Operation`'s namespace instead. The template is still named, so the
grant is a `ClusterRole` naming it, bound by a `RoleBinding` in the team's namespace:

```yaml
kind: ClusterRole
metadata: {name: "vela:operations:vela-system.s3-backup"}
rules:
  - apiGroups: [core.oam.dev]
    resources: [operationtemplates]
    resourceNames: ["vela-system.s3-backup"]
    verbs: [invoke]
---
kind: RoleBinding
metadata: {name: payments-oncall-s3-backup, namespace: payments-prod}
roleRef: {kind: ClusterRole, name: "vela:operations:vela-system.s3-backup"}
subjects: [{kind: Group, name: payments-oncall}]
```

### Why a team still cannot grant itself a template

Kubernetes refuses a `RoleBinding` to a role whose permissions the writer does not hold in that namespace, unless they
hold `bind` on the role, and it refuses a `Role` whose rules exceed the writer's. The check compares verbs as strings,
so it covers `invoke` as it covers `get`. A team admin who holds `invoke` on `s3-backup` can share it inside their
namespace; one who does not hold `dr-failover` cannot write a binding or a role that grants it. The property Design 03
pays for is kept, without the split.

Under KEP-2.37 the Tenant controller writes these bindings from the Tenant's `operations` list, labelled as managed,
so the grant has one owner as well as one place.

### Naming

Two namespaces can hold templates of the same name, and the check's namespace no longer says which one is meant. The
resource name therefore carries the template's namespace: `<namespace>.<name>`. A namespace cannot contain a dot, so
the split is unambiguous, and it matches KEP-2.37's `<cluster>.<env>` for targets. The role name follows it, since a
`/` is not allowed there.

### What moves

| | Today | Proposed |
|---|---|---|
| `invoke` checked in | the template's namespace | the `Operation`'s namespace |
| A team's grant lives in | `vela-system` (or wherever the template is) | the team's namespace |
| Who may add a template to a team | someone with write access to the template's namespace | someone holding `invoke` on it, or `bind` on its role, in the team's namespace; under KEP-2.37 the tenant admin |
| `operation-access` (Design 03) | writes a pair of objects in each template namespace | writes everything in the team's namespace |
| Resource name | `<name>` | `<namespace>.<name>` |

### Migration

A hub that has run KEP-2.15 as written has `invoke` Roles in template namespaces. Each one's subjects also hold
`operate` somewhere, which says where they work. `vela access migrate` writes the equivalent binding in each of those
namespaces and reports any subject with `invoke` and no `operate`, rather than guessing.

## Applications need no role of their own

`operate` on an Application is already scoped by its namespace, and under KEP-2.37 the namespace is the project. The
`operator`, `developer` and `admin` project roles carry `operate` on `applications` with no `resourceNames`: every
Application in the project, including the ones created later, in one rule. Generating a role per Application would
follow every Application's creation and deletion, and would draw distinctions inside a project, which KEP-2.37 keeps to
one unit of trust: if on-call should operate on only some of a project's Applications, those belong in a project of
their own.

KEP-2.15's `resourceNames: [payments]` keeps working for a hub that wants it, as a hand-written `Role`. The Tenant
does not generate one.

## Change 2: check cluster `operate` where the Operation is

### Today

[May the invoker act on the target *there*](../README.md#may-the-invoker-act-on-the-target-there) grants `operate` on
`virtualclusters` in a `ClusterRole`, bound cluster-wide. Whoever may operate on `prod-eu` may do so for every
namespace's Applications, and each grant is a `ClusterRoleBinding`, which Kubernetes walks on every request in the
cluster.

### Proposed

The `SubjectAccessReview` for the cluster names the `Operation`'s namespace, as for `invoke` in Change 1. The rule
still names the `VirtualCluster`, for all the reasons KEP-2.15 gives for choosing it; only where it is bound moves:

```yaml
kind: ClusterRole
metadata: {name: "vela:clusters:prod-eu:operate"}
rules:
  - apiGroups: [cluster.core.oam.dev]
    resources: [virtualclusters]
    resourceNames: [prod-eu]
    verbs: [operate]
---
kind: RoleBinding
metadata: {name: operate-prod-eu, namespace: payments-prod}
roleRef: {kind: ClusterRole, name: "vela:clusters:prod-eu:operate"}
subjects: [{kind: Group, name: payments-oncall}]
```

RBAC matches a request's namespace attribute without asking whether the resource is namespaced, so a `RoleBinding` in
`payments-prod` answers a review for `virtualclusters/prod-eu` in `payments-prod` and nothing else. "Payments'
on-call may operate on `prod-eu`, for payments' Applications" becomes something the model can say.

### Derived from the project's targets

Under KEP-2.37 a project is granted targets, and its Applications deploy only there. So the Tenant controller binds
`operate` on each target's cluster to the project's operator-level people by default: whoever may operate in the
project may operate where the project runs. The Tenant can narrow it:

```yaml
spec:                      # Tenant payments
  projects:
    - name: payments-prod
      targets: [{cluster: prod-eu, envs: [payments]}, {cluster: dev, envs: [payments-dev]}]
      operateClusters:
        admin: [prod-eu]    # only admins operate on prod-eu; operators keep dev
```

Cluster scope ([Design 04](./04-cluster-scope.md)) and `scope: None` keep the check as it is, since their clusters come
from the invoker rather than from a project's targets: there the cluster roles are granted by cluster set on the
Tenant, as KEP-2.37 grants any other cluster role.

### What moves

| | Today | Proposed |
|---|---|---|
| Cluster `operate` checked in | no namespace (cluster-wide) | the `Operation`'s namespace |
| Granted as | a `ClusterRoleBinding` per grant | a `RoleBinding` in the project |
| For Component and Application scope, comes from | a hand-written grant | the project's targets, narrowed on the Tenant |
| A grant on `prod-eu` covers | every namespace's Applications | the project's |

## Change 3: the workflow controls as templates

### Today

The workflow controls run in the CLI, with the person's own credentials, as writes to the Application
(`pkg/workflow/operation/operation.go`):

| Control | Writes |
|---|---|
| `suspend`, `resume`, `terminate` | patch `applications/status` |
| `restart` | update `applications/status`; a step restart also updates the workflow context `ConfigMap` |
| `rollback` | update the `Application` from a revision, its status, and the `ResourceTracker` |

So whoever can suspend a workflow can write any of the Application's status, and whoever can roll back can rewrite its
spec and its tracker. RBAC cannot tell a rollback from an edit, and an `operator` role without edit rights cannot exist.

### Proposed

Ship each as an `OperationTemplate` in `vela-system`, scope `Application` (a `step` parameter where the control takes
one), running as `vela-system`'s identity (Change 4):

| Template | Impact |
|---|---|
| `workflow-suspend`, `workflow-resume` | `Safe` |
| `workflow-restart`, `workflow-terminate`, `workflow-rollback` | `Disruptive` |

`vela workflow suspend` and the rest create the `Operation` and wait on it, so the command line does not change. The
controls gain what every operation has: an `invoke` grant per template, `operate` on the target, a record of who ran
what and why, and a place in `vela operation list`.

Once they are templates, a person no longer needs write access to `applications/status` or `resourcetrackers` at all,
and KEP-2.37's project roles drop it: only the controller writes them.

### What it costs

- **A round trip.** A suspend becomes an `Operation` the controller picks up, rather than a patch. Seconds, not
  minutes, but not instant.
- **Scripts that patch directly.** Anything that patches the status to suspend a workflow keeps working until a hub
  takes the status write away from people. That is a hub's choice, made when it tightens access, not a default.
- **The feature has to be on.** A hub without operations enabled keeps the client-side controls exactly as today.

## Change 4: a template runs as its home by default

`runAs: {mode: Platform}` with no `serviceAccountName` runs as a platform-configured default account today. Under
KEP-2.37 every namespace that can hold a template (`vela-system`, or a project) already has an identity, its
`vela-project` ServiceAccount, holding exactly what that home has been granted. So a template that names no account
runs as its home's identity: a hub template as `vela-system`, a team's own template as its project. That is the
definer's rights KEP-2.37 applies to definitions, and it means a team's template can never reach further than the team.

Naming an account stays as KEP-2.15 has it, checked with `use` on the account; `mode: Invoker` is unchanged.

## Open

1. **The impact of `terminate`.** It stops the workflow and undoes nothing, so `Disruptive`; but a terminated
   workflow cannot be resumed. Is that `Irreversible` in the sense `operate-irreversible` is meant to guard?
2. **Rollback's tracker write.** As a template it runs as the platform identity, which then needs `update` on
   `resourcetrackers`. Is that a step definition of its own, or does rollback stay a controller-native action the
   template only triggers?

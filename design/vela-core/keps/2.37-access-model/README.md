> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.37: One Access Model for KubeVela

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)
**Related:** KEP-2.25 (restricted CueX packages), KEP-2.29 (who may use a definition), KEP-2.36 (projects, tenants and targets)

KubeVela has grown a permission check per feature: namespace restrictions on definitions,
quotas, a `get` check on definitions behind a gate, restricted packages, cluster privileges
written by hand into each spoke. Each answers one question in its own way, and none of them
compose. This KEP replaces them with one model built on Kubernetes RBAC: every thing you can
use gets a role, roles are bundled by label, and bundles are granted to tenants, projects and
people. KubeVela asks one question everywhere it needs to know, with two verbs: `use` and `read`.

## Background

### What exists

| Control | Covers | How | Falls short |
|---|---|---|---|
| `spec.restrictions.namespaces` / `namespaceSelector` | definitions | a field on each definition | namespaces only; cannot tell people apart; edited per definition |
| `spec.restrictions.quota` | definitions | a field on each definition | counts, not who |
| `ValidateDefinitionPermissions` (alpha, off by default) | definitions | the writer may `get` each definition | `get` is also what VelaUX and the CLI need to show a schema, so seeing means using |
| Restricted packages (KEP-2.25) | CueX package functions | a list on the package | its own grant shape |
| `requireRoles` / `requireGrant` (KEP-2.29, proposed) | definitions | fields on each definition | definitions only |
| Project targets (KEP-2.36, proposed) | clusters and envs | lists on Project and Tenant | its own grant shape again |
| `vela auth grant-privileges` | clusters | RBAC written into each spoke, per user | by hand; only with authentication on |
| VelaUX roles and permissions | everything in the UI | VelaUX's own datastore | invisible outside VelaUX |

Six mechanisms, three of them proposed and not yet built. Each new kind of thing (sources,
crates, packages, clusters, envs) has so far brought its own. The next ones will too unless we stop.

### What platform teams ask

All of these are the same question, *may this subject use this thing, here?*:

- Only the data team may use `aws-rds`.
- Payments may deploy to `prod-eu` and `prod-us`; everyone may deploy to `dev`.
- Nobody but platform may use `k8s-objects` or the `kube` package's write functions.
- This GitOps service account may install the `observability` crate, nothing else.

## Goals & Non-Goals

**Goals**

- One question, one check: *may subject S `use` (or `read`) thing T in project P?* `use` is for things a
  project asks for or deploys to; `read` is for reaching into another project or env.
- Every kind KubeVela controls is a thing T: definitions of each kind, packages (and their
  restricted functions), crates, clusters, envs, targets, projects.
- Grants are Kubernetes RBAC. `kubectl auth can-i use componentdefinitions/aws-rds -n payments-api`
  answers the question, and any RBAC tooling (GitOps, audit, policy engines) works on it.
- Bundling by label, so "the database components" or "the prod clusters" is one grant that picks up
  new members as they are installed.
- Grants flow down: tenant sets the ceiling, project narrows it, people get it through membership.
- Existing installs keep working: the default grants everything to everyone, as today.

**Non-Goals**

- What a thing does once used. A definition still renders with the controller's credentials; this KEP
  decides who may ask for it, not what it may then touch.
- Replacing RBAC on Kubernetes resources. Who may create an Application in a namespace stays plain RBAC.
- Quotas. `restrictions.quota` stays as it is.

## Proposal

### The question

Every check is a SubjectAccessReview:

| Field | Value |
|---|---|
| user, groups | the Application's writer, stamped by the admission webhook (spoof-proof: the webhook overwrites it) |
| verb | `use`, or `read` when crossing into another project or env (below) |
| group, resource | the thing's kind, e.g. `core.oam.dev`, `componentdefinitions` |
| name | the thing's name |
| namespace | the project (the Application's namespace) |

Because the namespace is the project, a RoleBinding in a project namespace grants use *in that
project*, and a ClusterRoleBinding grants it everywhere. RBAC evaluates `use` on a resource name
like any other verb; no Kubernetes change is needed.

| Thing | group / resource | name |
|---|---|---|
| Component, trait, policy, workflow step, source definition | `core.oam.dev` / `componentdefinitions`, `traitdefinitions`, ... | definition name |
| CueX package | `cue.oam.dev` / `packages` | package path |
| Restricted package function | `cue.oam.dev` / `packages/functions` (subresource) | `<package>.<function>` |
| Crate | `core.oam.dev` / `crates` | crate name |
| Cluster | `cluster.core.oam.dev` / `clusters` | cluster name |
| Env | `core.oam.dev` / `envs` | env (namespace) name |
| Target | `core.oam.dev` / `targets` | `<cluster>.<env>` |
| Project | `core.oam.dev` / `projects` | project name |

### Roles per thing

A controller, `vela-access`, watches each kind above and writes one ClusterRole per thing:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: vela:use:componentdefinition:aws-rds
  labels:
    access.oam.dev/kind: componentdefinition
    access.oam.dev/managed: "true"
    # copied from the definition, so bundles can select on them
    definition.oam.dev/category: database
    custom.definition.oam.dev/vendor: aws
  ownerReferences: [{kind: ComponentDefinition, name: aws-rds, ...}]
rules:
  - apiGroups: [core.oam.dev]
    resources: [componentdefinitions]
    resourceNames: [aws-rds]
    verbs: [use]
```

The role goes when the thing goes (owner reference). Envs and targets, which are not objects,
get roles as projects and tenants grant them (KEP-2.36).

### Bundles

A bundle is an aggregated ClusterRole, the Kubernetes mechanism for exactly this:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: vela:bundle:databases
aggregationRule:
  clusterRoleSelectors:
    - matchLabels: {access.oam.dev/kind: componentdefinition, definition.oam.dev/category: database}
```

A new database component is installed, its role is written with `category: database`, and the
API server aggregates it into `vela:bundle:databases`. Nobody edits a grant.

KubeVela ships a small set of bundles:

| Bundle | Holds |
|---|---|
| `vela:bundle:everything` | every role `vela-access` writes |
| `vela:bundle:standard` | definitions and packages not labelled `access.oam.dev/privileged` |
| `vela:bundle:privileged` | those labelled privileged: `k8s-objects`, `read-object`, `configmap` sources, `kube` write functions, ... |
| `vela:bundle:clusters:<label>` | written on request by `vela access bundle clusters --selector ...` |

An optional `AccessBundle` resource is sugar for writing an aggregated ClusterRole from a selector
across kinds, for people who would rather not write `aggregationRule` by hand.

### Levels: from a whole module to one function

A grant must work at whatever level makes sense: a whole module, one kind of definition in it, or
a single definition; a whole package, its read functions, one category, or a single function. Each
level is a role `vela-access` writes automatically, aggregating the per-thing roles beneath it by
label, so granting a level inherits everything in it, including what is installed later.

**Definitions**

| Level | Role | Aggregates per-thing roles labelled |
|---|---|---|
| Every definition | `vela:use:definitions` | `access.oam.dev/class: definition` |
| A module | `vela:use:module:<module>` | `access.oam.dev/module: <module>` |
| One kind in a module | `vela:use:module:<module>:<kind>` | module and `access.oam.dev/kind: <kind>` |
| One kind everywhere | `vela:use:<kind>s` (`vela:use:traitdefinitions`) | `access.oam.dev/kind: <kind>` |
| A category | `vela:use:category:<category>` | `definition.oam.dev/category: <category>` |
| One definition | `vela:use:<kind>:<name>` | (the per-thing role itself) |

**Packages**

| Level | Role | Aggregates function roles labelled |
|---|---|---|
| Every package | `vela:use:packages` | `access.oam.dev/class: package` |
| A package | `vela:use:package:<package>` | `access.oam.dev/package: <package>` |
| Its read or write functions | `vela:use:package:<package>:read` / `:write` | package and `access.oam.dev/effect: read` / `write` |
| A category of its functions | `vela:use:package:<package>:category:<category>` | package and `access.oam.dev/category: <category>` |
| One function | `vela:use:function:<package>.<function>` | (the per-thing role itself) |

A function's effect and category come from the package's own declaration (KEP-2.25's function
metadata). A function that declares no effect is treated as `write`, so an unlabelled function is
never handed out by a read grant.

The same pattern gives crates (a crate, its definitions, its packages) and clusters (all, by label,
one) their levels.

RBAC only adds. "This module except `k8s-objects`" cannot be written as a deny; it is written by
labelling the exception `access.oam.dev/privileged`, which every shipped level role excludes from its
selector. See open question 6.

### Grants flow down

```
Tenant "acme"              grants: standard, databases, aws, clusters:org=acme      (ceiling)
  └── Tenant "payments"    grants: standard, databases, clusters:team=payments    (ceiling, inside acme's)
        └── Project "payments-api"   grants: standard, databases, target prod-eu.payments-api
              └── members: group payments-api-devs (developer)
```

| Level | Grants | Written as |
|---|---|---|
| **Hub** | what everyone may use | ClusterRoleBinding of a bundle to `system:authenticated` (the default install binds `everything`) |
| **Tenant** | the ceiling for its projects and child tenants | `Tenant.spec.grants`: bundles and roles, inside its parent's; nothing is bound from here. Tenants nest (KEP-2.36): an organisation is a top-level tenant |
| **Project** | what its members may use in it | `Project.spec.grants`, each checked to sit inside the tenant's; the project controller writes a RoleBinding per grant in the project namespace, to every member subject |
| **Person** | anything extra | a plain RoleBinding in the project namespace, by a project admin, also held inside the tenant ceiling by the webhook |

The ceiling is checked when a grant is written, not on every use: a Project or RoleBinding that
grants a role outside its tenant's bundles is refused by admission. The use check itself is then
a plain SubjectAccessReview.

### The KubeVela tenant and `vela-system`

`vela-system` is a project like any other, in a top-level tenant named `kubevela` that the install creates.

- KubeVela's admins are the members of the `vela-system` project. Being a KubeVela admin is being a
  member there; there is no separate admin list.
- The `kubevela` tenant's ceiling is `everything`, and `vela-system` is granted it. Addons, which
  render into `vela-system`, keep working with no exemption in the checker.
- Definitions, packages and crates installed into `vela-system` are the hub-wide ones. Other tenants
  reach them only through grants, which is what the hub default binding provides.

### Crossing boundaries

By default a project reaches only itself: its own namespace on the hub, and its own granted targets.
Crossing out of that is a grant like any other, on the project or env being crossed into, with a
second verb, `read`, beside `use`.

| Boundary | Example | Needs |
|---|---|---|
| **Project to project** | an Application in `payments-api` reads a Config, a source or a component output from `payments-batch` | `read` on `projects/payments-batch`, in `payments-api` |
| **Project to project, writing** | an Application in `payments-api` places resources in `payments-batch`'s hub namespace | `use` on `projects/payments-batch`, in `payments-api` |
| **Env to env** | a component deployed to `dev` reads an object or output that lives in `prod` (a `ref-objects` component, a source, a `$(component.x)` read across targets) | `read` on `envs/<prod env>` (or `targets/<cluster>.<env>`), in the project |
| **Tenant to tenant** | either of the above where the two projects sit in different tenants | the grant above, and the ceilings of every tenant between each project and their nearest common ancestor include it |

Who may grant a crossing:

- Within a tenant, a tenant admin, by writing the grant into the reaching project's `spec.grants`.
  The tenant decides its own internal boundaries; its projects cannot widen them.
- Across tenants, an admin of their nearest common ancestor tenant: payments to data, both under acme, is
  acme's call. Neither tenant can speak for the other, but their parent can.
- Across organisations (top-level tenants with no common ancestor), only a hub admin (a member of
  `vela-system`).

The checker applies the crossing rules wherever KubeVela reads or writes outside the Application's own
project and targets today: config reads (`vela/config`), sources, `ref-objects`, component reads, and
topology into another namespace. Each of these is a place the tenancy fixes from the 1.12 release testing
already had to close by hand; under this model they all ask the same question.

### Where it is checked

| Check | Today | With this KEP |
|---|---|---|
| Application admission | restrictions, the `get` gate | `use` on every definition, package, crate and target the Application names, for its writer |
| Render | restrictions, restricted package functions | `use` on each package function as it is called |
| Dispatch | nothing (or spoke RBAC with authentication on) | `use` on each resource's target, at apply time |
| Addon / crate enable | nothing | `use` on the crate |
| VelaUX and CLI listing | VelaUX's own permissions | SelfSubjectRulesReview: show what you may use; keep `get` for viewing a schema |

All of them call one function in `pkg/access`, with a short-lived cache keyed on subject and
resource. The decision is logged with the role that allowed it, so "why could they use this"
has an answer.

### Modes

| `--access-mode` | Behaviour |
|---|---|
| `off` (default) | Nothing checked. Today. |
| `audit` | Checked and logged; Applications get a warning naming what would be refused. |
| `enforce` | Refused. |

With the default install binding `vela:bundle:everything` to `system:authenticated`, even `enforce`
changes nothing until a platform team removes that binding. Tightening is a change to bindings,
never to definitions.

### What it replaces

| Existing | Becomes |
|---|---|
| `restrictions.namespaces` / `namespaceSelector` | a grant to the projects concerned; the field stays and is checked as well, deprecated later |
| `ValidateDefinitionPermissions` gate | removed; `use` replaces the `get` check, so seeing and using come apart |
| KEP-2.29 `requireRoles`, `requireGrant` | not built: `requireGrant` is this KEP for every definition; `requireRoles` is a bundle |
| KEP-2.25 restricted packages | `use` on `packages/functions` |
| KEP-2.36 project and tenant target lists | grants of target and cluster roles |
| `vela auth grant-privileges` for clusters | grants of cluster roles, checked on the hub; spoke RBAC stays as an optional second check |
| VelaUX permissions | VelaUX roles map onto project membership and bundles; VelaUX asks the API server, not its datastore |

## Examples

**Only the data team may use `aws-rds`.** Label the definition `access.oam.dev/privileged: "true"` so it
leaves `standard`, then grant it to the team's project:

```yaml
spec:            # Project data-platform
  grants:
    - clusterRole: vela:use:componentdefinition:aws-rds
```

```
$ kubectl auth can-i use componentdefinitions/aws-rds -n payments-api --as alice
no
$ kubectl auth can-i use componentdefinitions/aws-rds -n data-platform --as dana
yes
```

**A GitOps service account that installs one crate.**

```yaml
kind: RoleBinding
metadata: {name: flux-observability, namespace: vela-system}
roleRef: {kind: ClusterRole, name: vela:use:crate:observability}
subjects: [{kind: ServiceAccount, name: flux, namespace: flux-system}]
```

## Progress / Milestones

| # | Step | Size |
|---|---|---|
| 1 | `pkg/access`: the SubjectAccessReview check, cache, decision log; writer stamp on Application | M |
| 2 | `vela-access` controller: roles per definition, package, crate, cluster | M |
| 3 | Shipped bundles, `privileged` labels on the shipped definitions and packages | S |
| 4 | Admission and render checks, `--access-mode` | M |
| 5 | Dispatch check on targets (with KEP-2.36) | M |
| 6 | Tenant ceiling and project grants (with KEP-2.36) | M |
| 7 | `vela access` CLI: `can-i`, `why`, bundle helpers | S |
| 8 | VelaUX on SelfSubjectRulesReview; its roles onto bundles | L |
| 9 | Docs: securing KubeVela for many teams | M |

## Open questions

1. **Roles per thing, or bundles with resource names.** One ClusterRole per thing scales to a few
   thousand objects comfortably, and lets aggregation do the bundling. The alternative is no per-thing roles:
   `AccessBundle` resolves its selector and writes the resource names straight into one role. Fewer
   objects, but every bundle must be rewritten when a thing is installed. Per-thing roles are proposed.
2. **Who is the subject for a controller's write.** When VelaUX, a workflow step or the addon installer
   writes an Application, is the subject the human behind it (impersonated) or the service account? VelaUX
   impersonates today; the addon installer does not.
3. **Re-checking existing Applications.** When a grant is removed, does the next reconcile of an Application
   that uses the thing fail, or only its next update? Failing protects; holding avoids an outage from a
   RoleBinding edit.
4. **Envs as roles before they exist.** A target role is written when a grant names it. Should `vela-access`
   instead discover envs from the spokes?
5. **Which reads cross an env.** A component output read across targets is plainly a crossing. Is a Config
   distributed to every target one? Is a workflow step on the hub reading a spoke's status one?
6. **Exceptions.** RBAC cannot deny, so "a module except one definition" relies on the exception being
   labelled privileged. Is that enough, or do we need a deny list on the tenant, checked after the
   SubjectAccessReview?

Settled: `vela-system` is a project in the `kubevela` tenant, with `everything`; its members are the
KubeVela admins.

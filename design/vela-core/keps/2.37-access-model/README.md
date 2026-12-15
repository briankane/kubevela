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
A tenant may go further and hold nobody to standing access: people assume a role for a short session
instead, as with IAM role assumption.

## Background

### What exists

| Control | Covers | How | Falls short |
|---|---|---|---|
| `spec.restrictions.namespaces` / `namespaceSelector` | definitions | a field on each definition | namespaces only; cannot tell people apart; edited per definition |
| `spec.restrictions.quota` | definitions | a field on each definition | counts, not who |
| `ValidateDefinitionPermissions` (alpha, off by default) | definitions | the writer may `get` each definition | `get` is also what VelaUX and the CLI need to show a schema, so seeing means using |
| Restricted packages (KEP-2.25) | CueX package functions | a list on the package | its own grant shape |
| `requireRoles` / `requireGrant` (KEP-2.29, proposed) | definitions | fields on each definition | definitions only |
| Project targets (KEP-2.36, proposed) | clusters and envs | lists on the Tenant and its projects | its own grant shape again |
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
- No standing privilege where a tenant asks for it: people assume a role for a session that expires on its own,
  with conditions (length, reason, approval) on the privileged ones.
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
| user, groups | on a write, the Application's writer; on a reconcile, the writer from the stamp plus the project's group ([Who is asking](#who-is-asking)) |
| verb | `use`, or `read` when crossing into another project or env (below) |
| group, resource | the thing's kind, e.g. `core.oam.dev`, `componentdefinitions` |
| name | the thing's name |
| namespace | the project (the Application's namespace) |

Because the namespace is the project, a RoleBinding in a project namespace grants use *in that
project*, and a ClusterRoleBinding grants it everywhere. RBAC evaluates `use` on a resource name
like any other verb; no Kubernetes change is needed.

### Who is asking

| When | user | groups |
|---|---|---|
| An Application is created or updated | the writer, from the request | the writer's groups, from the request |
| Render and dispatch on every reconcile | the writer, from the stamp | the writer's stamped groups, plus `vela:project:<project>` |

- **The stamp.** The admission webhook writes the writer's user and groups onto the Application and
  overwrites whatever the request carried, so it cannot be spoofed; it is signed, so the controller can
  tell it from one written by hand.
- **The project's group.** `vela:project:<project>` is the project as a subject. The Tenant controller
  binds each of the project's `grants` (its entry in `Tenant.spec.projects`) to it in the project namespace,
  as well as to the members. No identity
  provider issues it: the stamp refuses any group with the `vela:` prefix, so nobody signs in holding a
  project's grants.
- **Why the writer as well.** A person may hold grants of their own beyond the project's (a RoleBinding
  given to them alone). They let the person write the Application, so they keep it running; with the
  project's group alone it would pass admission and fail its first reconcile.
- **The groups are as of the write.** They come from the identity provider and cannot be read back later,
  so a person who leaves a group keeps that group's grants on what they already wrote, until it is next
  written. A grant taken from a role, a person or a project is gone on the next reconcile.
- **Sessions.** A write made in a session has the role's ServiceAccount as its writer
  ([Assumed roles](#assumed-roles)). A SubjectAccessReview needs no token, so the session ending changes
  nothing: the role's bindings still answer. Hub roles are the exception: their grants stop counting when
  the session ends ([Hub roles](#assumed-roles)).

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

**Names RBAC will not take.** A check carries the thing's real name, `vela/kube` or `vela/kube.#Apply`.
A rule's `resourceNames` and a review take any string, and `kubectl auth can-i use packages/vela/kube`
splits on the first `/` only, so the check itself needs nothing. Two places are stricter:

| Where | Rule | Written as |
|---|---|---|
| Role names | no `/` or `%` | a name that breaks either rule becomes its last path element and the first 8 hex of its SHA-256: `vela:use:package:kube-1f3a9c2e` |
| Label values | at most 63 characters of `[A-Za-z0-9._-]` | the same short form |

Package paths may hold any character a Go import path does, so no one-character swap for `/` is safe; the hash
is. The role carries the real name in an `access.oam.dev/name` annotation, and `vela-access` refuses to write
a role whose short form another name already has. Nobody writes these by hand: level roles select on them, and
`vela access roles --package vela/kube` prints what to grant.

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
        └── project payments-api     grants: standard, databases, target prod-eu.payments-api
              └── members: group payments-api-devs (developer)
```

| Level | Grants | Written as |
|---|---|---|
| **Hub** | what everyone may use | ClusterRoleBinding of a bundle to `system:authenticated` (the default install binds `everything`) |
| **Tenant** | the ceiling for its projects and child tenants | `Tenant.spec.grants`: bundles and roles, inside its parent's; nothing is bound from here. Tenants nest (KEP-2.36): an organisation is a top-level tenant |
| **Project** | what its members may use in it | `grants` on the project's entry in `Tenant.spec.projects`, each checked to sit inside the tenant's; the Tenant controller writes a RoleBinding per grant in the project namespace, to every member subject and to the project's group |
| **Person** | anything extra | a plain RoleBinding in the project namespace, by a project admin, also held inside the tenant ceiling by the webhook; it counts on reconcile too, for what that person wrote |
| **Role** | a set of grants people assume for a session | an `AccessRole` in the project namespace ([Assumed roles](#assumed-roles)), held inside the tenant ceiling |

The ceiling is checked when a grant is written, not on every use: a Tenant or RoleBinding that
grants a role outside its tenant's bundles is refused by admission. The use check itself is then
a plain SubjectAccessReview.

Everything a tenant admin decides is on the one Tenant (KEP-2.36), beside its projects and targets:

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: Tenant
metadata: {name: payments}
spec:
  parent: acme
  grants: [vela:bundle:standard, vela:bundle:databases, vela:bundle:clusters:team=payments]   # ceiling
  standingGrants: true
  home: payments-shared            # a project whose Configs and definitions every project below may read
  projects:
    - name: payments-api
      members: [{subject: {kind: Group, name: payments-api-devs}, role: developer}]
      grants: [vela:bundle:standard, vela:bundle:databases, vela:use:target:prod-eu.payments-api]
      reads: [payments-batch]      # crossings inside this tenant
    - name: payments-batch
    - name: payments-shared
  crossings:                       # between child tenants, decided here as their common ancestor
    - {from: risk/scoring, to: data/warehouse, verb: read}
status:
  projects: [...]                  # resolved grants, crossings in and out, RoleBindings added by project admins
```

The controller writes all of it as RBAC: grants and crossings as RoleBindings to the project's group, labelled as
managed. Admission refuses a hand edit to a managed binding, so the Tenant and the bindings a project admin adds
never overlap, and `vela access why` names which of the two allowed a use.

**Wildcards already hold `use`.** RBAC matches `verbs: ["*"]` against any verb, `use`, `read` and `assume`
included, and `resources: ["*"]` against every resource in the group. So `cluster-admin`, and any role
with a wildcard on `core.oam.dev`, `cue.oam.dev`, `cluster.core.oam.dev` or `access.oam.dev`, holds `use` on
everything and may assume any role, whatever the bundles say. KubeVela's own controller role is one (`*` on
every `core.oam.dev` resource); it is never the subject of a check, so it does no harm there. The ceiling
cannot catch these: it checks grants as they are written, and these were written before this KEP or name no
KubeVela role. Holding such a wildcard is being a KubeVela admin, and the tooling says so:

- `vela access migrate` and `vela access list --wildcards` report every binding to a role with a wildcard
  verb or resource on those groups, with its subjects.
- The decision log names the wildcard rule when it is what allowed a use, so a platform team tightening
  access sees which grants are not theirs.

### Assumed roles

Everything above can be granted to people directly, and by default it is. A tenant can go further:
nobody holds anything standing, and people hold only the right to *assume* a role for a short session,
as with IAM role assumption.

| Piece | What it is |
|---|---|
| **Role** | A ServiceAccount in the project namespace, `payments-api/developer`, with a set of grants bound to it rather than to people. |
| **Assume** | The only right a person or group holds: verb `assume` on `roles.access.oam.dev/<role>`, in the project, checked by the same SubjectAccessReview as `use`. Project membership (KEP-2.36) grants it. |
| **Session** | An `AccessSession` recording who, which role, why and until when. Creating one checks `assume` and the role's conditions, then mints a token for the role's ServiceAccount through the TokenRequest API. |
| **Expiry and revocation** | The API server enforces the token's expiry itself, so there is nothing to clean up. The token is bound to a Secret per session; deleting the session deletes the Secret, and the token stops working at once. |

```yaml
apiVersion: access.oam.dev/v1alpha1
kind: AccessRole
metadata: {name: developer, namespace: payments-api}
spec:
  grants: [vela:bundle:standard, vela:bundle:databases, vela:use:target:prod-eu.payments-api]
  maxDuration: 1h
  assumableBy:
    - {kind: Group, name: payments-api-devs}
---
apiVersion: access.oam.dev/v1alpha1
kind: AccessRole
metadata: {name: break-glass, namespace: vela-system}
spec:
  grants: [vela:bundle:everything]
  maxDuration: 30m
  requireReason: true
  requireApproval: {from: {kind: Group, name: platform-leads}, count: 1}
  assumableBy:
    - {kind: Group, name: platform-oncall}
```

`AccessRole` is sugar: `vela-access` writes the ServiceAccount, a RoleBinding per grant to it, and the
`assume` RoleBinding to `assumableBy`. The ceilings apply to the role's grants exactly as to a project's.

**Hub roles.** A RoleBinding in `vela-system` grants nothing in `payments-api`, and the check's namespace is
the project, so a role bound like any other could only reach `vela-system`. An `AccessRole` in `vela-system`
is a hub role instead: `vela-access` binds its grants with ClusterRoleBindings, so it reaches every project,
across every tenant. Only members of `vela-system` may write one, which is the hub admin's reach already
([Crossing boundaries](#crossing-boundaries)).

A hub role is for getting through an incident, not for owning what it wrote, so its grants count on an
Application only while the session that wrote it lasts:

| When | Subject of the reconcile check |
|---|---|
| The session is open | the role's ServiceAccount, plus the project's group |
| The session has ended | the project's group alone |

The stamp records the session, so the controller knows when it ends. After that, anything the project does
not hold is refused on the next reconcile, and the Application's `AccessGranted` condition names it. A refused
render applies and deletes nothing, so what break-glass applied keeps running; it is no longer kept in step.
The fix is a grant to the project or a rewrite by someone who holds it, and the condition says which is missing.

**Why tokens, and not a RoleBinding on the person with the controller impersonating.** A RoleBinding
added to a person for an hour has to be deleted on time, and one that is missed is standing access.
Impersonating on the person's behalf needs a controller allowed to impersonate anyone, the most valuable
thing on the hub to take over, and `kubectl` pointed at the API server goes round it. A token for the
role's ServiceAccount has none of these: Kubernetes expires it, and every client sends it the same way.

**Who mints the tokens.** Minting a token for a ServiceAccount is acting as it, so the right to mint is worth
as much as the right to impersonate, unless it is held to role ServiceAccounts. Impersonation cannot be held
that way: RBAC limits it by exact name only, and impersonation passes through no admission. Minting can:

- A component of its own, `vela-access-sessions`, mints the tokens. Its ServiceAccount may `create`
  `serviceaccounts/token`, read `AccessRole`s and `AccessSession`s, and nothing else. `vela-access`, which
  writes the roles and their bindings, never holds the right to mint.
- Role ServiceAccounts are named `vela-role-<role>`. A ValidatingAdmissionPolicy on `serviceaccounts/token`
  refuses a TokenRequest from `vela-access-sessions` for any other name, or for longer than the hub's session
  limit.
- A `vela-role-*` ServiceAccount that `vela-access` did not write gains its writer nothing: its bindings are
  only what that writer could bind already, and a session for it still needs `assume` on an `AccessRole`.

**Using a session.**

- **CLI.** `vela access kubeconfig --role payments-api/developer` writes a kubeconfig whose user is an exec
  credential plugin, `vela access token`, which opens and refreshes the session. `kubectl` and `vela` then
  work unchanged. `vela access assume <role> --for 30m --reason "..."` does it by hand.
- **VelaUX.** Opens a session on sign-in, or when the user picks a role, and sends the token. Where it still
  impersonates, its `impersonate` right is limited to role ServiceAccounts by resource name, with the person
  passed in `Impersonate-Extra`.
- **Machines.** Flux, CI and workflow steps have no person to start a session. A ServiceAccount may keep
  standing grants, or assume a role through a federated identity (an OIDC token from GitHub Actions or a
  cloud workload identity) named in `assumableBy`. Both are allowed.

**Writing is checked against the session; reconciling against the project.** An Application reconciles
for as long as it exists, long after any session ends, so it cannot depend on one. The split is:

| When | Subject of the check |
|---|---|
| An Application is created or updated | the writer: the session's role, or the person or ServiceAccount with standing grants |
| Render and dispatch on every reconcile | the writer from the stamp (the role's ServiceAccount, the person or the ServiceAccount) plus the project's group ([Who is asking](#who-is-asking)) |

A session expiring changes nothing that is running, except under a hub role (above). Taking a thing out of the role's grants and the project's
does, on the next reconcile, which is the behaviour a platform team removing access expects. The writer stamp
records both the role and the person who assumed it (`access.oam.dev/role`, `access.oam.dev/assumed-by`).

**Audit.** Kubernetes audit shows the role's ServiceAccount and, on current releases, the token's credential ID.
The `AccessSession` maps that ID to the person and their reason, so every write traces to someone and why.

**Opting in.** `Tenant.spec.standingGrants: false` refuses any grant to a person or group below that tenant,
leaving `assume` as the only way in. Machine ServiceAccounts can be allowed by name. The default is `true`, so
nothing changes for an existing install.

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

- Within a tenant, a tenant admin, as `reads` or `uses` on the reaching project's entry in the Tenant.
  The tenant decides its own internal boundaries; its projects cannot widen them.
- Across tenants, an admin of their nearest common ancestor tenant, as a `crossings` entry on that ancestor's
  Tenant: payments to data, both under acme, is acme's call. Neither tenant can speak for the other, but their
  parent can.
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
| Render | restrictions, restricted package functions | `use` on each package function as it is called, for the project |
| Dispatch | nothing (or spoke RBAC with authentication on) | `use` on each resource's target, at apply time, for the project |
| Session start | nothing | `assume` on the role, and its conditions |
| Addon / crate enable | nothing | `use` on the crate |
| VelaUX and CLI listing | VelaUX's own permissions | SelfSubjectRulesReview: show what you may use; keep `get` for viewing a schema |

All of them call one function in `pkg/access`, which asks one of two deciders, chosen by
`--access-authorizer`:

| Decider | How | For |
|---|---|---|
| `local` (default) | RBAC evaluated in process, from informers on ClusterRoles, ClusterRoleBindings and the RoleBindings in project namespaces; rules matched with `k8s.io/component-helpers/auth/rbac/validation.Covers`, the API server's own rule comparison | every hub whose `use` grants are RBAC |
| `api-server` | a SubjectAccessReview per check, cached briefly on subject and request | hubs that grant or deny through an authorization webhook |

An Application names a dozen or so things, its render calls functions and its dispatch names targets, all
again on every reconcile. A review per check is an API call per item per reconcile, across every Application
on the hub. The local decider resolves a subject's rules in a project once (the bindings naming the user, one
of its groups or the project's group, and their roles' rules), and every check after that is a lookup, so the
cost follows the bindings, not the Applications. Aggregated ClusterRoles need nothing extra: the API server
writes the aggregated rules into the role, and the informer sees them.

The local decider sees RBAC only. `kubectl auth can-i` and `vela access can-i` always ask the API server, and
`vela access why` asks both and says when they disagree.

The decision is logged with the role that allowed it, so "why could they use this" has an answer.

### Modes

| `--access-mode` | Behaviour |
|---|---|
| `off` (default) | Nothing checked. Today. |
| `audit` | Checked and logged; Applications get a warning naming what would be refused. |
| `enforce` | Refused. |

With the default install binding `vela:bundle:everything` to `system:authenticated`, even `enforce`
changes nothing until a platform team removes that binding. Tightening is a change to bindings,
never to definitions.

### First phase: access rules (1.12.1)

1.12 confined renders and dispatch to the Application's namespace. Loosening that takes either an annotation on each
Namespace or a cluster-wide `--legacy-*` flag. The first phase of this KEP fills the gap before projects, tenants and
`pkg/access` exist: an admin writes rules once, in vela-system, and they apply to every namespace they match.

Three ConfigTemplates in vela-system, shipped in the chart. They are `scope: namespace`, not `system`: a system template
is usable from every namespace, and these must only be written where only admins write. The controller reads only
Configs in vela-system, and admission refuses a Config of these templates anywhere else.

| Template | Grants, to the matched namespaces | Covers today |
|---|---|---|
| `namespace-access` | reads and writes into other namespaces: `readableFrom`, `writableFrom`, each with `except` kinds; Secrets still need their own grant | `--legacy-cross-namespace-reads`, `--legacy-cross-namespace-writes`; the `definition.oam.dev/readable-*` and `writable-*` annotations |
| `cluster-scoped-access` | cluster-scoped kinds to `write` and `read`; `refObjects` for ref-objects components naming cluster-scoped kinds | `--legacy-cluster-scoped-writes`, `--legacy-cluster-scoped-reads`, `--legacy-ref-objects-cluster-scoped`; the `app.oam.dev/allowed-cluster-scoped-types` annotation |
| `template-capabilities` | what templates rendering for them may call: `kube #Get/#List` and `velaconfig #Read` in component, trait and policy templates; privileged verbs in the service-account trait's Role | `--legacy-workload-read-providers`, `--legacy-service-account-role-verbs` |

```yaml
rules:                    # Config of cluster-scoped-access, in vela-system
  - name: crossplane-tenants
    namespaces:
      matchLabels: {platform.example.com/crossplane: "true"}
      names: ["team-*"]   # globs; a bare * is refused
    write: [ClusterRole.v1.rbac.authorization.k8s.io, "*.aws.upbound.io"]
    read: [Namespace.v1]
    report: true          # optional: log, Event and metric on each use
    expires: "2027-03-01" # optional
```

- **Rules only grant.** A rule, a Namespace annotation or the flag can each allow; nothing takes a grant away.
- **A Config that does not parse grants nothing**, with a Warning Event on it. An expired rule is ignored the same way.
- **A name glob grants whoever can create a matching namespace.** Where tenants create their own namespaces,
  match on labels set by whatever provisions them.
- **Cost.** Rules are matched when a namespace's cache entry is built (labels and annotations, 10s, shared by the
  render and dispatch checks), never per check; a Config change is re-evaluated from the cache without a refetch.
- **Stays a flag:** `namespaced-packages`, `package-provider-insecure-tls`, `revision-writes`,
  `platform-policy-helm`, `flux-tree-labels`, `pinned-revision-owner`, `workflow-context-reference`,
  `terraform-shared-cache`: cluster-wide by nature, or compatibility only.

**Tenants share their own namespace.** A fourth template, `namespace-sharing`, is `scope: system`, so any namespace
can hold a Config of it. A Config in namespace N opens N, and only N, to the namespaces it names (`readableBy`,
`writableBy`, by name glob or label, each with `except` kinds). The namespace doing the reading or writing cannot write
a Config in N, so it still cannot grant itself access. Secrets keep their per-Secret grant, and the built-in write
exclusions are never granted. Sharing is on by default; an admin's `namespace-access` Config can turn it off or cap who
tenants may share with, which is the tenant ceiling of this KEP. In this KEP's terms it is the side being crossed into
offering `read` or `use` within its ceiling, beside the reaching side's grants in Crossing boundaries.

**Configs are shared on their own.** Sharing a namespace's objects never shares its Configs. A fifth template,
`config-sharing` (`scope: system`), lets a namespace name who may read its Configs, by template or Config name; the
admin's `namespace-access` rules have a `configs` section for the same and to cap it. It is checked where Config reads
are already decided (`config.AllowConfigAccess`), above the storage, so it covers the legacy Secret-backed Configs and
the `Config` CRs alike. Reads only; sensitive templates are never shared. In this KEP's terms it is `read` on the
project's `configs`, a resource of its own.

**An admin can isolate a namespace.** `app.oam.dev/isolated: "true"` on a Namespace stops every grant into it: its
own `namespace-sharing` Configs (refused at admission), admin rules matching it, its grant annotations and per-Secret
grants, and the cluster-wide flags. It is inbound only: the namespace's own Applications keep what others grant them.
Applications in vela-system still reach it. It is the one place a lock beats a grant, and in this KEP's terms it is a
project whose ceiling allows no crossings into it.

A namespace is a project here, so each rule is already a grant in this KEP's terms, written before the API to hold it
exists:

| Rule | Becomes |
|---|---|
| `namespaces` (labels, globs) | a selector grant over projects (see Migration) |
| `namespace-access` `readableFrom` / `writableFrom` | `read` / `use` on `projects/<target>`, in the reaching project |
| `cluster-scoped-access` `write` / `read` | `use` / `read` on the cluster-scoped kind, on the hub target |
| `namespace-sharing` `readableBy` / `writableBy` | `reads` / `uses` on each reaching project in their Tenant, or `crossings` on their common ancestor; the sharing project's admin no longer decides it alone (open question 12) |
| `template-capabilities` | `use` on the package functions (`vela/kube` `#Get`, `#List`; `vela/velaconfig` `#Read`) and on the trait's privileged verbs |

`vela access migrate` turns each rule into those grants. Until then the checker reads the Configs as one more source of
grants, so nothing a rule allows is lost when `pkg/access` arrives.

### What it replaces

| Existing | Becomes |
|---|---|
| `restrictions.namespaces` / `namespaceSelector` | a grant to the projects concerned; the field stays and is checked as well, deprecated later |
| `ValidateDefinitionPermissions` gate | removed; `use` replaces the `get` check, so seeing and using come apart |
| KEP-2.29 `requireRoles`, `requireGrant` | not built: `requireGrant` is this KEP for every definition; `requireRoles` is a bundle |
| KEP-2.25 restricted packages | `use` on `packages/functions` |
| KEP-2.36 project and tenant target lists | grants of target and cluster roles |
| `vela auth grant-privileges` for clusters | grants of cluster roles, checked on the hub; spoke RBAC stays as an optional second check |
| `vela auth` | `vela access` (below) |
| VelaUX permissions | VelaUX roles map onto project membership and bundles; VelaUX asks the API server, not its datastore |

### The CLI: `vela access` replaces `vela auth`

`vela auth` is small and maps across one for one:

| `vela auth` today | Does | Becomes |
|---|---|---|
| `gen-kubeconfig` | issues a kubeconfig for a user or service account | `vela access kubeconfig`, same behaviour |
| `list-privileges` | lists the Kubernetes RBAC a subject holds, per cluster | `vela access list`: tenant, project, `use` and `read` grants by level, with spoke RBAC as its own section |
| `grant-privileges` | writes ClusterRoleBindings and RoleBindings into spokes | `vela access grant`: writes project, tenant or person grants on the hub, inside the ceilings; the old behaviour stays as `--spoke-rbac` |

```
vela access
  can-i <verb> <thing> [--as alice] [--project payments-api]   yes or no, exit code 0 or 1
  why   <verb> <thing> --as alice --project payments-api       the binding and role that decided it
  list  [--user|--group|--serviceaccount] [--project]          everything a subject holds
  list  --wildcards                                            every subject holding use through a wildcard rule
  grant <role|level|target> --to project/payments-api          checked against the ceilings; a refusal names why
  revoke ...
  roles [--module aws | --package kube]                        the level roles there are to grant
  bundle create <name> --selector ...                          an aggregated role across kinds
  kubeconfig ...                                               moved from vela auth
  migrate [--dry-run]                                          see Migration
  assume <role> [--for 30m] [--reason ...]                     open a session (Assumed roles)
  token  <role>                                                the exec credential plugin behind kubeconfig --role
  sessions [--role] [--user]                                   open sessions; sessions end <name> revokes one
vela project ...   vela tenant ...                             structure, from KEP-2.36
```

Everything takes `--json` and exits non-zero on a refusal, so CI and GitOps checks can call `can-i`
directly. `vela env` goes the same way, as an alias for `vela project use` (KEP-2.36).

**Deprecation over three releases.**

1. `vela access` ships. Each `vela auth` command still works with its current flags (`--user`, `--group`,
   `--serviceaccount`, `--for-cluster`, `--for-namespace`, `--readonly`) and prints one line to stderr
   naming its replacement.
2. `vela auth` is hidden from help, still works.
3. Removed.

`grant-privileges` writes Kubernetes RBAC into spokes; `vela access grant` writes `use` grants on the hub.
Pointing one at the other quietly would change what an existing script does, so the alias maps onto
`vela access grant --spoke-rbac`, the same behaviour, and the deprecation line points at the hub grant.

### Migration

Almost everything that decides access today is bound to a namespace, and a project is a namespace, so most
of it carries over one for one.

| Today | Becomes | Notes |
|---|---|---|
| `restrictions.namespaces` on a definition | a grant to each named project | Direct. |
| `restrictions.namespaceSelector` | a selector grant: `vela-access` keeps the RoleBinding in every project whose namespace matches | A RoleBinding is fixed and a selector is not, so the controller keeps them in step. Useful beyond migration. |
| `ValidateDefinitionPermissions` gate | the default `everything` grant to `system:authenticated` | The gate is off by default, so this is exact parity. Turning each `get` holder into a `use` grant would over-grant: nearly everyone has `get` through view roles. |
| Requester annotations (`app.oam.dev/username`, `app.oam.dev/group`) | the writer stamp | Same idea; kept, and owned by the webhook. |
| Cross-namespace rules written into the code (config reads, Applications reading `vela-system`) | default `read` grants, such as every project reading `vela-system` | Rules nobody could see become grants anyone can. |
| Access rules (`namespace-access`, `cluster-scoped-access`, `template-capabilities` Configs) | selector grants of `read` and `use`, as in First phase | One for one; the Configs are read as grants until migrated. |
| VelaUX project members and roles | Tenant members (KEP-2.36) | A VelaUX project becomes a Tenant. |
| VelaUX envs | projects of that Tenant, on the env's existing namespace | Nothing moves (KEP-2.36, VelaUX). |
| VelaUX targets | project targets | The same pair of cluster and namespace. |
| VelaUX platform-wide roles | membership of `vela-system` | |
| Authentication off ("deploy anywhere") | `everything` includes every target | Parity until someone tightens it. |

**What does not carry over cleanly.**

- **Spoke privileges from `vela auth grant-privileges`.** They can be read back, but they are cluster-wide on
  the spoke and belong to no project, so migration cannot know which project to grant them in. They stay
  where they are as the optional second check on the spoke; migration reports them and writes no hub grant.
- **VelaUX custom permission patterns.** Most govern VelaUX's own API, which is plain RBAC on Applications,
  not `use`. Those map onto Kubernetes roles; anything else is reported, never guessed.

Not migrated: quotas stay as they are, and KEP-2.25's restricted packages and KEP-2.29's fields never shipped.

**Running it.**

1. `vela access migrate --dry-run` reads the definitions, the VelaUX datastore and the spoke privileges, and
   writes Tenants, Projects and grants as manifests, with a report of what it could not map and of every
   subject that holds `use` through a wildcard.
2. Apply them and run `--access-mode=audit`: the old checks and the new both run, and every disagreement is
   logged.
3. Move to `enforce` once audit has been quiet for a while.

The default install starts at parity, so nobody is pushed through this. It matters only to platform teams
that want to tighten.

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
| 0 | First phase: the three access-rule ConfigTemplates, the shared namespace cache, rules consulted where a `--legacy-*` flag is checked; 1.12.1 | M |
| 1 | `pkg/access`: the local RBAC decider and the SubjectAccessReview one, decision log; writer stamp on Application | M |
| 2 | `vela-access` controller: roles per definition, package, crate, cluster | M |
| 3 | Shipped bundles, `privileged` labels on the shipped definitions and packages | S |
| 4 | Admission and render checks, `--access-mode` | M |
| 5 | Dispatch check on targets (with KEP-2.36) | M |
| 6 | Tenant ceiling and project grants (with KEP-2.36) | M |
| 7 | `vela access` CLI: `can-i`, `why`, `list`, `grant`, bundle helpers; `vela auth` deprecated onto it | M |
| 8 | `vela access migrate`, with the dry-run report | M |
| 9 | VelaUX on SelfSubjectRulesReview; its roles onto bundles | L |
| 10 | Assumed roles: `AccessRole`, `AccessSession`, `vela-access-sessions` and its admission policy, bound tokens, the exec plugin, `standingGrants`, approvals | L |
| 11 | Docs: securing KubeVela for many teams | M |

## Open questions

1. **Roles per thing, or bundles with resource names.** One ClusterRole per thing scales to a few
   thousand objects comfortably, and lets aggregation do the bundling. The alternative is no per-thing roles:
   `AccessBundle` resolves its selector and writes the resource names straight into one role. Fewer
   objects, but every bundle must be rewritten when a thing is installed. Per-thing roles are proposed.
2. **Who is the subject for a controller's write.** When VelaUX, a workflow step or the addon installer
   writes an Application, is the subject the human behind it (impersonated) or the service account? VelaUX
   impersonates today; the addon installer does not.
3. **Re-checking existing Applications.** Proposed in [Who is asking](#who-is-asking): reconciles check the
   writer and the project, so a grant removed from both fails the next reconcile, and a session ending fails nothing.
   Open: should a removal hold for a grace period, with a warning condition, before it fails?
4. **Envs as roles before they exist.** A target role is written when a grant names it. Should `vela-access`
   instead discover envs from the spokes?
5. **Which reads cross an env.** A component output read across targets is plainly a crossing. Is a Config
   distributed to every target one? Is a workflow step on the hub reading a spoke's status one?
6. **Exceptions.** RBAC cannot deny, so "a module except one definition" relies on the exception being
   labelled privileged. Is that enough, or do we need a deny list on the tenant, checked after the
   SubjectAccessReview?
7. **Session length floor.** TokenRequest will not mint a token shorter than 10 minutes. Is that short enough
   for break-glass, or does revocation by deleting the session cover the gap?
8. **Approvals in scope.** `requireApproval` needs somewhere to ask and answer (CLI, VelaUX, a chat hook).
   Ship it in the first phase, or ship `requireReason` alone and add approvals later?
9. **One role per project member role, or free-form.** Should each project get `admin`, `developer` and
   `viewer` roles written from KEP-2.36's member roles, with `AccessRole` only for extras, or are all roles
   written by hand?
10. **A group of its own for the checks.** Asking for `use` in a group nobody holds wildcards on today
    (`access.oam.dev`, resource `componentdefinitions`) would leave existing wildcard roles out, `cluster-admin`
    aside, at the cost of longer names: `kubectl auth can-i use componentdefinitions.access.oam.dev/aws-rds`.
    Reporting wildcard holders is proposed; the separate group is the stricter option.
11. **Hub-role writes after the session.** Proposed: the project's group alone answers once the session ends,
    and the Application stops being kept in step until someone grants or rewrites. The alternative is to keep
    the role's grants on that Application for good, which leaves standing privilege behind every incident.
    Should a project role be able to opt into the same rule (`spec.afterSession: project`)?
12. **A project opening itself.** The first phase lets a namespace share itself (`namespace-sharing`). On the
    Tenant, crossings are the tenant admin's call. Should a project admin keep a way to offer `read` into their own
    project, inside the tenant's ceiling, or is the tenant admin the only one who opens a project?

Settled: `vela-system` is a project in the `kubevela` tenant, with `everything`; its members are the
KubeVela admins.

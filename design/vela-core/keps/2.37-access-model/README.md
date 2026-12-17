> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.37: One Access Model for KubeVela

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)
**Related:** KEP-2.15 (operations), KEP-2.38 (a core API server), KEP-2.25 (restricted CueX packages), KEP-2.29 (who may use a definition), KEP-2.36 (tenants, projects and targets)

KubeVela has grown a permission check per feature: namespace restrictions on definitions,
quotas, a `get` check on definitions behind a gate, restricted packages, cluster privileges
written by hand into each spoke. Each answers one question in its own way, and none of them
compose. This KEP replaces them with one model built on Kubernetes RBAC. KubeVela generates a role
for everything there is to use; a Tenant says who gets what; a controller writes the bindings. People
hold roles in projects. Projects hold what KubeVela may do for them, and KubeVela acts as the project
when it does it. Authors decide what their definitions do, bounded by where they write them. A tenant
may go further and hold nobody to standing access: people assume a role for a short session instead,
as with IAM role assumption.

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

All of these are the same question, *may this project use this thing, here?*:

- Only the data team may use `aws-rds`.
- Payments may deploy to `prod-eu` and `prod-us`; everyone may deploy to `dev`.
- Nobody but platform may use `k8s-objects` or the `kube` package's write functions.
- This GitOps service account may install the `observability` crate, nothing else.

## Goals & Non-Goals

**Goals**

- Two subjects, each asked one question. A **person** is asked *may they act in this project?*, and holds a
  role there. A **project** is asked *may KubeVela do this for it?*, and holds grants. Nothing grants a
  person a capability directly.
- **Authors bound what their definitions do.** A definition calls packages and functions with its home's
  grants, not its caller's, so a project consumes an abstraction without holding what it is built from.
- Every kind KubeVela controls is a thing to grant: definitions of each kind, packages (and their
  functions), crates, clusters, envs, targets, projects.
- Grants are Kubernetes RBAC, and KubeVela acts as the project, so the API server enforces what it can
  natively and `kubectl auth can-i` answers the rest.
- Grants at any level, from everything to one function, by label where RBAC cannot select, picking up new
  things as they are installed.
- Grants flow down: a tenant sets the ceiling, its projects take from it.
- No standing privilege where a tenant asks for it: people assume a project role for a session that
  expires on its own, with conditions (length, reason, approval) on the privileged ones.
- Existing installs keep working: the default grants everything to everyone, as today.

**Non-Goals**

- Replacing RBAC on Kubernetes resources. Who may create an Application in a namespace stays plain RBAC,
  through the person's project role.
- Telling people apart inside a project. The project is the unit of trust; a capability one member
  should not have belongs in another project.
- Quotas. `restrictions.quota` stays as it is.

## Proposal

### Personas and subjects

| Persona | Holds | Decides |
|---|---|---|
| **Admin** (hub or tenant) | admin of a tenant, or membership of `vela-system` | what each project and home may use: grants, targets, crossings |
| **Author** | the `author` role in a home: `vela-system` for the hub catalog, or a project for its own definitions | what a definition does, bounded by what its home may use |
| **User** | a role in a project: `admin`, `developer`, `operator` or `viewer` | what to deploy, from what the project may consume, and how to operate it |

Every check asks one of two subjects:

| Subject | Is | Asked |
|---|---|---|
| **A person** | the request's user and groups | may they write here: Applications in a project (their project role), definitions in a home (the `author` role), a Tenant (tenant admin). Plain RBAC on Kubernetes resources. |
| **A project** | `system:serviceaccount:<project>:vela-project`, a ServiceAccount the Tenant controller writes in each project namespace | may KubeVela, for this project, use a definition, call a function, deploy to a target, cross into another project |

- **The writer is recorded, not consulted.** The admission webhook stamps the writer's user and groups onto
  each Application and definition, overwriting whatever the request carried, and signs it. It answers "who
  did this" in audit. It decides nothing: the project's grants do, on the write and on every reconcile alike,
  so the two cannot disagree, and a person leaving breaks nothing they wrote.
- **The project is a real identity.** Being a ServiceAccount, it needs no synthetic group, and every RBAC tool
  can ask about it: `kubectl auth can-i use componentdefinitions/vela-system.aws-rds -n payments-api --as
  system:serviceaccount:payments-api:vela-project`. `vela access can-i --project payments-api` says the same
  thing shorter.
- **Tenant groups.** The checker adds `vela:tenant:<tenant>` for the project's tenant and each of its
  ancestors, so a grant to a whole tenant is one binding. No identity provider issues a `vela:` group: the
  stamp refuses any request that carries one. Given groups, the API server drops the ServiceAccount's own
  `system:serviceaccounts` groups, so the project acts as its name, its tenant groups and `system:authenticated`,
  and a binding to `system:serviceaccounts` never reaches it.

### The question

| Field | Value |
|---|---|
| user, groups | the project's ServiceAccount, plus its tenant groups; or the person, for a person check |
| verb | `use`; `read` when crossing into another project or env; `assume` for a session |
| group, resource | the thing's kind, e.g. `core.oam.dev`, `componentdefinitions` |
| name | the thing's name |
| namespace | the project |

Because the namespace is the project, a RoleBinding in a project namespace grants use *in that
project*, and a ClusterRoleBinding grants it everywhere. RBAC evaluates `use` on a resource name
like any other verb; no Kubernetes change is needed.

| Thing | group / resource | name |
|---|---|---|
| Component, trait, policy, workflow step, source definition | `core.oam.dev` / `componentdefinitions`, `traitdefinitions`, ... | `<namespace>.<name>` of the definition |
| Operation template (KEP-2.15) | `core.oam.dev` / `operationtemplates` | `<namespace>.<name>` of the template |
| CueX package | `cue.oam.dev` / `packages` | package path |
| Package function | `cue.oam.dev` / `packages/functions` (subresource) | `<package>.<function>` |
| Crate | `core.oam.dev` / `crates` | crate name |
| Cluster | `cluster.core.oam.dev` / `clusters` | cluster name |
| Env | `core.oam.dev` / `envs` | env (namespace) name |
| Target | `core.oam.dev` / `targets` | `<cluster>.<env>` |
| Project | `core.oam.dev` / `projects` | project name |

**Names carry their home.** A definition or template is named with its namespace, `vela-system.aws-rds` or
`payments-api.checkout`, because two namespaces may hold the same name and a check by bare name would not say which
was meant. Resolution is unchanged (the Application's namespace, then `vela-system`); the check names what resolution
found, so a project's own `aws-rds` never shares a hub `aws-rds`'s grant. A namespace cannot contain a dot, so the
split is unambiguous.

**Names RBAC will not take.** A check carries the thing's real name, `vela/kube` or `vela/kube.#Apply`.
A rule's `resourceNames` and a review take any string, and `kubectl auth can-i use packages/vela/kube`
splits on the first `/` only, so the check itself needs nothing. Two places are stricter:

| Where | Rule | Written as |
|---|---|---|
| Role names | no `/` or `%` | a name that breaks either rule becomes its last path element and the first 8 hex of its SHA-256: `vela:packages:kube-1f3a9c2e:all` |
| Label values | at most 63 characters of `[A-Za-z0-9._-]` | the same short form |

Package paths may hold any character a Go import path does, so no one-character swap for `/` is
safe; the hash is. The role carries the real name in an `access.oam.dev/name` annotation, and `vela-access`
refuses to write a role whose short form another name already has. Nobody writes these by hand: `vela access
roles --package vela/kube` prints what to grant.

### Generated roles

A controller, `vela-access`, writes the roles there are to grant. RBAC has wildcards in a rule's verbs, groups
and resources, and a rule with no `resourceNames` covers every name, now and later. It has none in
`resourceNames`, a binding's role or its subjects, and it cannot select by label. So roles come in four shapes:

| Shape | Roles | How |
|---|---|---|
| **Everything of a kind** | `vela:all`, `vela:definitions:all`, `vela:definitions:components:all` (`traits`, `policies`, `workflowsteps`, `sources`), `vela:packages:all`, `vela:crates:all`, `vela:blueprints:all`, `vela:clusters:all` | one rule with no `resourceNames`; never grows |
| **KubeVela's own structure** | `vela:definitions:standard`, `vela:definitions:module:<module>`, `vela:definitions:components:module:<module>`, `vela:definitions:category:<category>` | an aggregated ClusterRole over per-definition roles, by labels `vela-access` sets from KubeVela's own fields |
| **What `vela-access` already knows** | a package's effects and groups, named sets | one role listing the names directly, rewritten when its members change |
| **One thing** | `vela:definitions:components:vela-system.aws-rds`, `vela:blueprints:vela-system.standard-team`, `vela:clusters:prod-eu`, `vela:targets:prod-eu.payments-api`, `vela:projects:payments-batch:read` | one rule, one `resourceName` |

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: vela:definitions:components:vela-system.aws-rds
  labels:
    access.oam.dev/kind: componentdefinition
    access.oam.dev/module: aws
    access.oam.dev/category: database
  annotations:
    access.oam.dev/name: vela-system/aws-rds
  ownerReferences: [{kind: ComponentDefinition, name: aws-rds, ...}]
rules:
  - {apiGroups: [core.oam.dev], resources: [componentdefinitions], resourceNames: [vela-system.aws-rds], verbs: [use]}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: vela:definitions:category:database
aggregationRule:
  clusterRoleSelectors:
    - matchLabels: {access.oam.dev/category: database}
```

A new database component is installed, its role is written with `access.oam.dev/category: database`, and the API
server aggregates it into `vela:definitions:category:database`. Nobody edits a grant. A per-thing role goes when its
thing goes (owner reference). Aggregated roles chain, as Kubernetes' own `view`, `edit` and `admin` do.

- **Labels on roles are only `vela-access`'s.** It writes kind, module, category, `privileged` and nothing else,
  each from a field KubeVela owns. No label is copied from the thing: labels are free-form, their values are not
  always for showing, and a thing's labels are only as trustworthy as its writer.
- **Aggregation is kept for definitions only**, where things come and go freely and the levels are KubeVela's own.
  Packages and sets change rarely and `vela-access` resolves them itself, so their roles list names directly.
- **`all` includes the privileged ones.** A wildcard cannot exclude, so `vela:definitions:all` covers
  `k8s-objects`. "Everything but privileged" is the aggregated `vela:definitions:standard`, which selects on
  `access.oam.dev/privileged` with `DoesNotExist`. Privileged comes from the shipped list and the `access-roles`
  Config, never from the definition, and admission refuses the label on one.
- **RBAC only adds.** "This module except `k8s-objects`" is written by marking the exception privileged and granting
  it on purpose. There is no deny.

### Package functions: effects and groups

A function is not an object, and needs not be one: a rule's `resourceNames` and a review are strings, and nothing
looks the function up. `vela-access` learns a package's functions from the package itself, from two fields beside
the `#do` and `#provider` that already identify a cuex function:

```cue
#Get: {
	#do:       "get"
	#provider: "kube"
	#effect:   "read"         // read | list | write; unset is write
	#groups:   ["objects"]    // any names; a function may sit in several
}
#List: {
	#do:       "list"
	#provider: "kube"
	#effect:   "list"
	#groups:   ["objects"]
}
#Apply: {
	#do:       "apply"
	#provider: "kube"
	#effect:   "write"
	#groups:   ["objects"]
}
```

| Field | Answers | Values |
|---|---|---|
| `#effect` | what the function does to the world | `read` (a known object), `list` (enumerates, as Kubernetes keeps `list` apart from `get`), `write`. Unset is `write`, so a read grant never hands out an undeclared function. |
| `#groups` | what it belongs with | names the package author chooses, in role-name characters |

| Role | Holds |
|---|---|
| `vela:packages:<pkg>:all` | every function |
| `vela:packages:<pkg>:read` / `:list` / `:write` | by effect, across the package |
| `vela:packages:<pkg>:group:<g>` | the group, any effect |
| `vela:packages:<pkg>:group:<g>:read` / `:list` / `:write` | the group, one effect |
| `vela:packages:<pkg>:functions:<fn>` | one function, written only when a Tenant grants it |

RBAC cannot intersect two roles, so the group-by-effect roles are generated, not composed at grant time: groups times
three, only where they have members. Each lists its functions by name:

```yaml
kind: ClusterRole
metadata: {name: vela:packages:kube-1f3a9c2e:group:objects:read}
rules:
  - {apiGroups: [cue.oam.dev], resources: [packages/functions], resourceNames: ["vela/kube.#Get"], verbs: [use]}
```

- **The schema checks both fields.** `#effect` is an enum, so a misspelling fails to load rather than quietly
  becoming something else.
- **Built-ins are declared in Go too.** The provider registration names each function's effect, and a test fails if
  it disagrees with the CUE, so an edit to `kube.cue` cannot move `#Apply` into read grants. An external package's
  fields are trusted as far as its author, who holds the `author` role in its home. The `access-roles` Config can
  override either field for any function.
- **The call is checked where it is made.** The runtime resolves `#do` and `#provider` to dispatch the call, and
  checks the function there, so the role and the call cannot disagree.
- **A package upgrade can widen a group.** A grant of a bare group covers any effect, so a write added to `objects`
  widens every grant of `group:objects` with no Tenant edit. `vela-access` compares the package before and after,
  and notes a group that gained a write on the package's status and on every Tenant granting it. A Tenant that means
  only to read grants `group:objects:read`, which an upgrade cannot widen.
- **Ownership.** A `Package` CR's roles are owned by it. Built-in packages have no object: their roles carry
  `access.oam.dev/builtin`, are rewritten at startup, and lose functions an upgrade dropped.

### Named sets

Clusters, definitions or anything else picked by labels are a **named set**: a name someone chooses, a kind and a
selector. The role is named after the set, never after label values, which are free-form and not always for showing.

```yaml
sets:                               # in the access-roles Config (hub) or on a Tenant
  - name: payments-clusters
    kind: clusters
    selector: {matchLabels: {team: payments}}
  - name: eu-prod
    kind: clusters
    selector: {matchLabels: {region: eu, tier: prod}}
```

| Declared in | Role | Members |
|---|---|---|
| the `access-roles` Config | `vela:clusters:set:eu-prod` | everything the selector matches |
| a Tenant's `spec.sets` | `vela:tenant:payments:clusters:set:payments-clusters` | what the selector matches inside that tenant's ceiling; members outside it are dropped and reported on the Tenant |

`vela-access` evaluates the selector and writes the members' names into the role, and re-evaluates when a member's
labels change, so a cluster relabelled into `team: payments` joins at the next sync and leaves the same way. The
selector lives only in the Config or the Tenant; the role name says what its writer chose to say. A tenant's set can
be granted only within that tenant and those below it.

**What it costs.** ClusterRoles are fetched by name from a binding, so their number costs nothing per request.
ClusterRoleBindings are walked on every request in the cluster, so the design keeps them few: one per tenant, one per
granted cluster (below) and the default. An aggregated role holds a copy of every rule it selects, so targets, the
one per-thing kind that multiplies (clusters times envs), are never aggregated, and every role stops growing at the
Config's `maxRulesPerRole`, reported when reached.

### Controlling generation: the `access-roles` Config

What `vela-access` generates is set by one Config of the `access-roles` template, in `vela-system`. The template
is `scope: namespace`, as the first phase's rules are: a `system` template's Configs can be written in any
namespace, and this one reshapes the hub.

```yaml
defaultGrant: vela:definitions:standard   # bound to system:authenticated; vela:all | <any role> | none
wildcards:
  all: false                              # no vela:all: nobody is granted everything in one go
  definitions: true
  packages: false
  clusters: true
levels:
  modules: true
  categories: true
  packageEffects: true
  packageGroups: true
perThing:
  functions: false                        # packages are granted by effect or group, never by function
  targets: true
sets: [...]                               # Named sets, above
privileged:                               # added to the shipped list; kept out of :standard
  - componentdefinitions/raw-helm
overrides:                                # the hub's word on a package's own declarations
  - {function: "example.com/github.#Repos", effect: list, groups: [metadata]}
limits:
  maxRulesPerRole: 2000
```

- **Fresh installs start tighter than upgrades.** The chart writes this Config on install only, with
  `defaultGrant: vela:definitions:standard`, so a new hub grants no privileged definition until someone does. An
  upgraded hub has no Config and keeps parity, `vela:all`, until its admins write one.
- **`vela-access` owns every role**, the wildcard ones included, since a Config can turn them off.
- **Turning off a role in use is reported, not silent.** RBAC reads a binding to a missing role as granting
  nothing. A disabled role still named by a Tenant is flagged on the Config and on that Tenant's status, and
  admission refuses new grants of it.
- **The Config cannot lock the hub out.** It is refused if it disables the role its own `defaultGrant` names.
  `vela-system` holds `vela:system`, an internal role no Config turns off, so addons and hub admins keep
  working.
- **A bad Config keeps the last good one**, with a Warning Event. Falling back to the defaults would switch
  `vela:all` back on.
- **It does not reach hand-written wildcards.** Turning `vela:all` off removes KubeVela's own way to grant
  everything; a hand-written role with `verbs: ["*"]` on `core.oam.dev` still holds `use`. See Wildcards below.

### Tenants and the bindings they generate

Roles say what can be granted. The Tenant (KEP-2.36) says who gets what. The Tenant controller writes the
bindings, labelled as managed, and admission refuses a hand edit to a managed binding.

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: Tenant
metadata: {name: payments}
spec:
  parent: acme
  admins:  [{kind: Group, name: payments-leads}]
  ceiling: [vela:definitions:standard, vela:definitions:category:database, vela:clusters:set:eu-prod]
  grants:  [vela:definitions:standard]          # to every project in the tenant
  sets:                                         # inside the ceiling; vela:tenant:payments:clusters:set:payments-eu
    - {name: payments-eu, kind: clusters, selector: {matchLabels: {team: payments}}}
  members: [{subject: {kind: Group, name: payments-oncall}, role: viewer}]
  standingGrants: true
  home: payments-shared                         # its Configs and definitions are readable by every project below
  projects:
    - name: payments-api
      members: [{subject: {kind: Group, name: payments-api-devs}, role: developer}]
      grants:  [vela:definitions:category:database]
      targets: [{cluster: prod-eu, envs: [payments-api]}]
      reads:   [payments-batch]                 # a crossing inside this tenant
    - name: payments-batch
    - name: payments-shared
      members: [{subject: {kind: Group, name: payments-platform}, role: author}]
  crossings:                                    # between child tenants, decided here as their common ancestor
    - {from: risk/scoring, to: data/warehouse, verb: read}
```

| Field | Bound? | Means |
|---|---|---|
| `ceiling` | **no** | the most the tenant and anything under it may be granted; inside its parent's; checked when a grant is written |
| `grants` | yes | given to every project in the tenant, as one ClusterRoleBinding to `vela:tenant:payments` |
| `projects[].grants`, `targets`, `reads` | yes | given to that project, as RoleBindings to its ServiceAccount |
| `admins`, `members`, `projects[].members` | yes | people's roles, as RoleBindings in each project namespace |
| `blueprints` | no | checked, not bound: the tenant's group must hold `use` on each `tenantblueprints/<home>.<name>` (from its own or an ancestor's `grants`), and the stamped Applications run as the blueprint's home (KEP-2.36) |

What the controller writes for `payments-api`:

| Where | Binding | Subjects |
|---|---|---|
| cluster | `vela:tenant:payments:admin` (edit this Tenant and those below it) | `payments-leads` |
| cluster | `vela:definitions:standard` | group `vela:tenant:payments` |
| `payments-api` | `vela-project-admin` | `payments-leads` |
| | `vela-project-developer` | `payments-api-devs` |
| | `vela-project-viewer` | `payments-oncall` |
| | `vela:definitions:category:database` | `payments-api/vela-project` |
| | `vela:targets:prod-eu.payments-api` | `payments-api/vela-project` |
| | `vela:projects:payments-batch:read` | `payments-api/vela-project` |
| | `vela:projects:payments-shared:read` (the home) | `payments-api/vela-project` |

Plus the target's bindings on the hub's cluster proxy and on the spoke ([Acting as the project](#acting-as-the-project)).

**Why a controller at all.** Kubernetes RBAC has almost no nesting: ClusterRoles aggregate, but roles do not
contain roles, groups are strings an identity provider asserts with no group objects behind them, and namespaces
inherit nothing. The tenant tree is one RBAC cannot express. The controller flattens it: people's roles become a
binding in every project namespace they reach, rewritten when the tree changes; tenant-wide grants become one
binding to a tenant group, which the checker asserts only for projects under that tenant.

**The ceiling is checked when a grant is written**, not on every use: a Tenant that grants a role outside its
ceiling is refused at admission, naming it. A parent that narrows its ceiling is not refused for what sits below;
the children that no longer fit are reported on its status. Kubernetes' own escalation check adds a floor
underneath: nobody can bind `use` they do not hold themselves.

**Project admins add people, not capability.** A project admin may bind more people to the shipped project roles
in their namespace. Grants to the project come only from the Tenant.

**Wildcards already hold `use`.** RBAC matches `verbs: ["*"]` against any verb, `use`, `read` and `assume`
included, and `resources: ["*"]` against every resource in the group. So `cluster-admin`, and any role
with a wildcard on `core.oam.dev`, `cue.oam.dev`, `cluster.core.oam.dev` or `access.oam.dev`, holds `use` on
everything and may assume any role, whatever the Tenants say. KubeVela's own controller role is one (`*` on
every `core.oam.dev` resource); it is never the subject of a check, so it does no harm there. Neither the
ceiling nor the `access-roles` Config can catch these. Holding such a wildcard is being a KubeVela admin, and
the tooling says so:

- `vela access migrate` and `vela access list --wildcards` report every binding to a role with a wildcard
  verb or resource on those groups, with its subjects.
- VelaUX has a report of the same for hub admins: each wildcard role, who holds it, and what it reaches that
  the Tenants do not grant.
- The decision log names the wildcard rule when it is what allowed a use.

### Authors and what their definitions do

A definition is checked as its **home**, the project or `vela-system` it is written in, not as the project that
uses it. This is a stored procedure's definer's rights: the caller is checked on whether it may call the
definition, and the author on what the definition does.

| Check | Subject |
|---|---|
| May this person write a definition, package or crate in home H | the person: the `author` role in H |
| May the definition import a package, call a function, `extend` a parent or bring in types (at write time, and on every call at render) | **H's** ServiceAccount |
| May an Application use the definition | the Application's project |

So `payments-api` can be granted `k8s-objects` without holding a single `vela/kube` write function: the definition
makes those calls as `vela-system`, and the project needs only `use` on the definition.

- **The author role** ships as `vela-project-author`, aggregating `vela-project-developer` with create and update on
  packages and crates in its namespace. Developers do not author by default.
- **Which kinds a project authors is the Tenant's** (KEP-2.36, local definitions). The chart ships one ClusterRole
  per kind, `vela-project-author:component`, `:trait`, `:policy`, `:workflowstep`, `:source`, `:operation`, and
  the Tenant controller binds a project's authors to the kinds its `localDefinitions` allows, so a disallowed kind
  is a plain 403. The definition webhooks refuse it from anyone else, and the renderer skips one already there.
  Local definitions stay bounded by the project's grants whatever the setting: it governs the catalogue, not
  what a project can reach.
- **An `extends` chain checks each level as its own home.** A project definition extending a hub one makes the
  parent's calls as `vela-system` and its own added calls as the project, and the child's home needs `use` on the
  parent. KEP-2.25's owner per compile carries this; this KEP moves its subject from the writer to the home.
- **A definition is an API its author answers for.** One that takes raw input (`k8s-objects`, an `http` step
  taking any URL) passes its home's power to every caller. That is what `privileged` is for: such a definition
  stays out of `standard` and is granted on purpose.
- **A home losing a grant breaks its consumers.** Every Application using the definition fails on its next
  reconcile, so the definition carries an `AccessGranted` condition naming what its home lacks, for its author to
  see first.
- **`context.tenant` and `context.project` name, they do not grant.** A definition may read the tenant, the
  project and their attributes (KEP-2.36) for labels and defaults. A definition that gates what a tenant may do on
  them has made a permission outside this model, which `can-i` cannot see; that is a grant, here.
- **`vela-system` authors can call anything,** since `vela-system` holds `vela:system`. A hub that wants its catalog
  authors held tighter needs a catalog home other than `vela-system` (open question 5).

### Acting as the project

KubeVela impersonates the project's ServiceAccount for what it writes and dispatches, so the API servers, on the hub
and on each spoke, enforce what RBAC can, and the checker answers only what they cannot (`use` of definitions,
packages and functions, which are not API calls).

| Action | Done as | Enforced by |
|---|---|---|
| Render reads from the cache | the controller, checked as the project | the checker |
| Writes on the hub (topology into a namespace, Configs, outputs) | the project's ServiceAccount | the hub API server: a write outside the project fails unless a crossing grants it |
| Dispatch to a spoke | the project's ServiceAccount, through cluster-gateway | the hub API server for the cluster, the spoke's for the namespace |
| Garbage collection | the controller | nothing: GC is never blocked |

Impersonated reads would bypass the controller's shared cache, so reads stay cached and go through the checker;
writes are uncached anyway. A crossing is then enforced the same way at every call site, rather than closed by hand
at each one as the 1.12 tenancy fixes had to.

**Through cluster-gateway.** cluster-gateway passes the hub caller's identity to the spoke (`Impersonate-User`,
`-Group`, `-Extra`) when the request asks for it (`impersonate=true`) or its `ClientIdentityPenetration` gate is on.
A request that does neither acts on the spoke as the hub's cluster credential, so a person granted a cluster's proxy
would hold everything that credential holds. With access on, the chart therefore turns the gate on and exempts only
the controller's own ServiceAccount, for garbage collection and its cached reads:

```yaml
kind: ClusterGatewayProxyConfiguration     # --cluster-gateway-proxy-config
spec:
  clientIdentityExchanger:
    rules:
      - name: vela-core
        source: {user: "system:serviceaccount:vela-system:kubevela-vela-core"}   # the chart's ServiceAccount
        type: PrivilegedIdentityExchanger  # no impersonation: the cluster credential
```

No client has to remember a query parameter, and a person reaching a spoke through the gateway reaches it as
themselves. A target is then two bindings, each enforced by an API server:

| Half | Enforced by | Binding |
|---|---|---|
| **Cluster** (`prod-eu`) | the hub API server, before the request leaves the hub | `create` and `get` on `clustergateways/proxy` (`cluster.core.oam.dev`), `resourceNames: [prod-eu]`. Cluster-scoped, so one ClusterRoleBinding per cluster, its subjects every project granted it. |
| **Env** (`payments-api` on `prod-eu`) | the spoke API server | a RoleBinding in that namespace to a shipped `vela-deployer` ClusterRole, subject the project's ServiceAccount, written by the controller through the gateway when the target is granted and deleted when it is removed |
| Cluster-scoped kinds, if granted | the spoke | a ClusterRoleBinding per kind, only for projects granted any |

The ServiceAccount need not exist on the spoke: RBAC matches it by name. In pull mode the agent writes the same
bindings on its own spoke. The cluster credential the hub holds must be allowed to impersonate on the spoke, and
`--spoke-enforcement` says what happens when it is not:

| `--spoke-enforcement` | A cluster whose credential cannot impersonate |
|---|---|
| `enforce` (default) | is refused as a target until fixed, with the reason on the Cluster |
| `hub-only` | is used with the hub check alone, reported on the Cluster |

With `--access-mode=off`, the default, nothing is impersonated, so the setting changes nothing until a hub opts
in. cluster-gateway's identity exchange
rules can map the project to an identity the spoke's owner prefers, but they are static, one rule per project per
cluster, so pass-through is the default.

**Targets name envs exactly.** RBAC has no prefixes, so a project's targets list env names; prefixes
(`payments-*`) stay in a tenant's ceiling, which is data and never bound.

### Operations

Day 2 operations are KEP-2.15's `OperationTemplate` and `Operation`, and so is their permission model: an operation
is a person acting on a thing, checked as that person at admission. This KEP adds nothing to the checks; it generates
the roles they ask about and grants them from the Tenant, as for definitions.

| KEP-2.15 check | Verb | This KEP |
|---|---|---|
| may the invoker use the template | `invoke` on `operationtemplates/<name>` | a generated role per template, with levels, granted to people through project roles |
| may they act on the target | `operate` on the `Application`, `operate-irreversible` when the template has an `Irreversible` step | carried by the `operator`, `developer` and `admin` project roles, bound in the project |
| may they act on it there | `operate` on each `virtualclusters/<name>` | a generated `operate` role per cluster and cluster set, granted from the project's targets |
| may the author use the steps and `runAs` | `use` on step definitions, `use` on `serviceaccounts/<name>` | the template is checked as its home, as a definition is ([Authors](#authors-and-what-their-definitions-do)), and with no account named it runs as its home's `vela-project` |

For one invocation (alice runs `s3-backup` against `payments` in `payments-prod`), the three checks and what grants
each, all asked in the `Operation`'s namespace:

| Check | SubjectAccessReview | Granted by | Generated role |
|---|---|---|---|
| template | `invoke` `operationtemplates/vela-system.s3-backup` in `payments-prod` | the Tenant's `operations` for the project | one per template, and levels |
| target | `operate` `applications/payments` in `payments-prod` | her project role | none |
| clusters | `operate` `virtualclusters/prod-eu` in `payments-prod`, for each cluster the operation runs in | the project's targets | one per cluster and cluster set |

Three facts on the Tenant (her role, the project's operations, the project's targets) and no hand-written RBAC.
Templates are named `<namespace>.<name>`, since two namespaces may hold templates of the same name and a namespace
cannot contain a dot.

**Roles per template.** `vela-access` writes a role for each `OperationTemplate`, as for a definition, and levels over
them by crate, module and category:

| Role | Holds |
|---|---|
| `vela:operations:all` | `invoke` on every template (one wildcard rule) |
| `vela:operations:module:<module>`, `vela:operations:category:<category>` | aggregated, by `vela-access`'s own labels |
| `vela:operations:impact:safe` / `:disruptive` / `:irreversible` | aggregated by the highest `impact` among a template's steps, which its author declares |
| `vela:operations:module:<module>:impact:<impact>`, `vela:operations:category:<category>:impact:<impact>` | aggregated on both labels: a granted level at one impact. These are what project roles are bound to |
| `vela:operations:s3-backup` | `invoke` on one template |

So a postgres crate that ships `backup`, `restore` and `failover` gives its consumers `vela:operations:module:postgres`
to grant whole, or each template alone.

**Who holds them.** Project roles carry the target half; the Tenant says which templates each role may invoke:

| Project role | Target | Templates, by default | Edits |
|---|---|---|---|
| `viewer` | none | none | no |
| `operator` | `operate` on the project's Applications | `Safe` and `Disruptive` | **no** |
| `developer` | `operate` | `Safe` and `Disruptive` | yes |
| `admin` | `operate` and `operate-irreversible` | every template granted to the project | yes |

The impacts each role may invoke are configurable, as below.

```yaml
spec:                      # Tenant payments
  projects:
    - name: payments-api
      operations: [vela:operations:module:postgres]   # templates its people may invoke
```

The Tenant controller binds the granted template roles in the project namespace, to the project-role subjects, so the
check's namespace is the project, as for `use`.

**The grant and the impact meet in one role.** RBAC only adds bindings together, so binding `operator` to
`vela:operations:impact:disruptive` beside the Tenant's `module:postgres` would give on-call every disruptive template
on the hub. Instead, for each level granted to a project and each impact a role may invoke, the Tenant controller binds
that role's people to the combined role: `operator` in `payments-api` gets `vela:operations:module:postgres:impact:safe`
and `:impact:disruptive`, never `:impact:irreversible`. An aggregation selector ANDs its labels, so the combined roles
need no rules of their own. A one-template grant is bound only to the roles whose impacts include the template's, and
`vela:operations:all` falls back to the plain impact roles. The impact roles alone are never bound to a project role. Kubernetes' escalation check still stops a project admin granting a
template they do not hold. KEP-2.15 checks `invoke` in the template's namespace and cluster `operate` cluster-wide;
moving both to the Operation's namespace is [KEP-2.15 Design 05](../2.15-operations/design/05-access-model-alignment.md),
in progress.

`operator` is the role on-call needs: run the runbooks against the project's Applications at three in the morning
without being able to change what runs. Under `standingGrants: false`, assuming `operator` for half an hour with a
reason is break-glass for operations, with nothing added.

**Applications need no role of their own.** `operate` on an Application is already scoped by its namespace, which is
the project, so the project roles carry it with no `resourceNames`: every Application in the project, the ones created
later included, in one rule. A role per Application would follow every creation and deletion, and would draw
distinctions inside a project: if on-call should operate on only some of a project's Applications, those belong in a
project of their own. A hand-written `Role` with `resourceNames` still works for a hub that wants one.

**Clusters from the project's targets.** `vela-access` writes an `operate` role on `virtualclusters` beside each
cluster's and cluster set's `use` role. The cluster check is asked in the `Operation`'s namespace, so the Tenant
controller binds it per project with a `RoleBinding`: RBAC matches a request's namespace without asking whether the
resource is namespaced, so "payments' on-call may operate on `prod-eu`, for payments' Applications" can be said, and
no grant costs a `ClusterRoleBinding`. By default a project's operator-level people may operate on each of its target
clusters, since that is where its Applications run; the Tenant narrows it:

```yaml
spec:                      # Tenant payments
  projects:
    - name: payments-prod
      targets: [{cluster: prod-eu, envs: [payments]}, {cluster: dev, envs: [payments-dev]}]
      operateClusters:
        admin: [prod-eu]    # only admins operate on prod-eu; operators keep dev
```

Cluster-scoped operations and `scope: None` take their clusters from the invoker, not a project, so their cluster roles
are granted by cluster set on the Tenant, as any other cluster role is; hub admins hold `vela:clusters:all`.

**Built-in workflow controls.** `vela workflow suspend`, `resume`, `restart`, `rollback` and `terminate` patch the
Application today, so RBAC sees them as edits. Shipped as `OperationTemplate`s in `vela-system`, they would be invoked
and checked like any other operation, and `operator` could restart a workflow without edit rights. That is a change
to KEP-2.15's scope, proposed in the same design.

They are granted to every project by the hub, as `defaultGrant` grants definitions, and a hub that wants them
listed per Tenant sets it to `none`:

```yaml
defaultOperations: vela:operations:module:workflow   # access-roles Config; bound in every project | none
```

Each declares its impact as any template does, so a role still invokes only the ones its impacts allow.

### Project roles are configurable

What each project role carries beyond its fixed core (reading, editing, `operate`) is set in the `access-roles`
Config for the hub, and may be overridden on a Tenant for its projects:

```yaml
projectRoles:                  # access-roles Config: the hub's defaults
  operator:
    operationImpact: [safe, disruptive]
    targetAccess: [logs]
  developer:
    operationImpact: [safe, disruptive]
    targetAccess: [logs, port-forward, exec]
  admin:
    operationImpact: [safe, disruptive, irreversible]
    targetAccess: [logs, port-forward, exec]
---
spec:                          # Tenant payments: on-call here needs a shell
  projectRoles:
    operator: {targetAccess: [logs, exec]}
```

The project roles themselves stay fixed and shipped. The configurable parts are building blocks (`vela-target-logs`,
`vela-target-port-forward`, `vela-target-exec`, and the impacts, which pick among the combined
`vela:operations:<level>:impact:*` roles above), and the Tenant controller binds the ones each role is set to carry
to that role's people in each project. A Tenant's choice therefore costs bindings in its
own projects and no role of its own, and a Tenant may give its roles only what its ceiling allows.

### Assumed roles

By default people hold their project roles standing. A tenant can go further: nobody holds anything standing, and
people hold only the right to *assume* a project role for a short session, as with IAM role assumption. A session
gives a person a role in a project; it never gives a project anything.

| Piece | What it is |
|---|---|
| **Role** | A ServiceAccount, `vela-role-<role>`, in the project namespace, bound to one of the shipped project roles. |
| **Assume** | The only right a person or group holds: verb `assume` on `roles.access.oam.dev/<role>`, in the project, checked by the same SubjectAccessReview as `use`. Under `standingGrants: false` the Tenant's members get this instead of their role. |
| **Session** | An `AccessSession` recording who, which role, why and until when. Creating one checks `assume` and the role's conditions, then mints a token for the role's ServiceAccount through the TokenRequest API. |
| **Expiry and revocation** | The API server enforces the token's expiry itself, so there is nothing to clean up. The token is bound to a Secret per session; deleting the session deletes the Secret, and the token stops working at once. |

```yaml
apiVersion: access.oam.dev/v1alpha1
kind: AccessRole
metadata: {name: developer, namespace: payments-api}
spec:
  role: developer
  maxDuration: 1h
  assumableBy:
    - {kind: Group, name: payments-api-devs}
---
apiVersion: access.oam.dev/v1alpha1
kind: AccessRole
metadata: {name: break-glass, namespace: vela-system}
spec:
  grants: [vela:all]
  maxDuration: 30m
  requireReason: true
  requireApproval: {from: {kind: Group, name: platform-leads}, count: 1}   # once approvals ship (open question 4)
  assumableBy:
    - {kind: Group, name: platform-oncall}
```

`vela-access` writes each role's ServiceAccount, its binding and the `assume` binding to `assumableBy`. The Tenant
controller writes an `AccessRole` per member role for each project under `standingGrants: false`, so only extras are
written by hand.

**Hub roles.** An `AccessRole` in `vela-system` is a hub role: it carries `grants`, not a project role, bound with
ClusterRoleBindings, so it reaches every project. Only members of `vela-system` may write one. It is the one place a
person's session widens what KubeVela does for a project, so it is held to the session: while it is open, the
controller acts for an Application the session wrote as the hub role's ServiceAccount; when it ends, as the project
again. Anything the project does not hold is then refused on the next reconcile, and the Application's
`AccessGranted` condition names it. A refused render applies and deletes nothing, so what break-glass applied keeps
running; it is no longer kept in step. The fix is a grant to the project, and the condition says which.

**Why tokens, and not a RoleBinding on the person.** A RoleBinding added to a person for an hour has to be deleted on
time, and one that is missed is standing access. A token for the role's ServiceAccount has none of that: Kubernetes
expires it, and every client sends it the same way.

**Who mints the tokens.** Minting a token for a ServiceAccount is acting as it, so the right to mint is worth as much
as the right to impersonate, unless it is held to role ServiceAccounts. Impersonation cannot be held that way: RBAC
holds it by exact name (and a ServiceAccount's namespace), never by prefix, and impersonation passes through no
admission. Minting can:

- A component of its own, `vela-access-sessions`, mints the tokens. Its ServiceAccount may `create`
  `serviceaccounts/token`, read `AccessRole`s and `AccessSession`s, and nothing else. `vela-access`, which
  writes the roles and their bindings, never holds the right to mint.
- A ValidatingAdmissionPolicy on `serviceaccounts/token` refuses a TokenRequest from `vela-access-sessions` for any
  name but `vela-role-*`, or for longer than the hub's session limit.
- A `vela-role-*` ServiceAccount that `vela-access` did not write gains its writer nothing: its bindings are only what
  that writer could bind already, and a session for it still needs `assume` on an `AccessRole`.

The controller's own right to impersonate project ServiceAccounts is a different matter: it already holds the most
power on the hub, and nothing user-facing shares it. It is still held as narrowly as RBAC allows: `impersonate` on
`serviceaccounts/vela-project` by a RoleBinding the Tenant controller writes in each project namespace, so the
controller cannot act as a `vela-project` in a namespace that is not a project, and on `groups` by a ClusterRole
naming each tenant group, kept current by the Tenant controller.

**Using a session.**

- **CLI.** `vela access kubeconfig --role payments-api/developer` writes a kubeconfig whose user is an exec
  credential plugin, `vela access token`, which opens and refreshes the session. `kubectl` and `vela` then
  work unchanged. `vela access assume <role> --for 30m --reason "..."` does it by hand.
- **VelaUX.** Opens a session on sign-in, or when the user picks a role, and sends the token.
- **Machines.** Flux, CI and workflow steps have no person to start a session. A ServiceAccount may keep a standing
  project role, or assume one through a federated identity (an OIDC token from GitHub Actions or a cloud workload
  identity) named in `assumableBy`. Both are allowed.

A session ending changes nothing that is running: what an Application may do was always the project's. The stamp
records the role and the person who assumed it (`access.oam.dev/role`, `access.oam.dev/assumed-by`).

**Audit.** Kubernetes audit shows the role's ServiceAccount and, on current releases, the token's credential ID.
The `AccessSession` maps that ID to the person and their reason, so every write traces to someone and why.

**Opting in.** `Tenant.spec.standingGrants: false` refuses any standing project role to a person or group below that
tenant, leaving `assume` as the only way in. Machine ServiceAccounts can be allowed by name. The default is `true`, so
nothing changes for an existing install.

### The KubeVela tenant and `vela-system`

`vela-system` is a project like any other, in a top-level tenant named `kubevela` that the install creates.

- KubeVela's admins are the members of the `vela-system` project. Being a KubeVela admin is being a
  member there; there is no separate admin list.
- `vela-system` holds `vela:system`, which no Config can turn off. Addons, which render into `vela-system`,
  keep working with no exemption in the checker.
- Definitions, packages and crates installed into `vela-system` are the hub-wide ones, and their home is
  `vela-system`. Other projects use them through grants, which is what the hub default binding provides.

### Crossing boundaries

By default a project reaches only itself: its own namespace on the hub, and its own granted targets.
Crossing out of that is a grant like any other, on the project or env being crossed into, with a
second verb, `read`, beside `use`.

| Boundary | Example | Needs |
|---|---|---|
| **Project to project** | an Application in `payments-api` reads a Config, a source or a component output from `payments-batch` | `read` on `projects/payments-batch`, for `payments-api` |
| **Project to project, writing** | an Application in `payments-api` places resources in `payments-batch`'s hub namespace | `use` on `projects/payments-batch`, for `payments-api` |
| **Env to env** | a component deployed to `dev` reads an object or output that lives in `prod` (a `ref-objects` component, a source, a `$(component.x)` read across targets) | `read` on `envs/<prod env>` (or `targets/<cluster>.<env>`), for the project |
| **Tenant to tenant** | either of the above where the two projects sit in different tenants | the grant above, and the ceilings of every tenant between each project and their nearest common ancestor include it |

The controller writes each crossing twice: the `read` or `use` role for the checker, and the Kubernetes access it
implies (a RoleBinding in `payments-batch` to `vela-project-reader` for `payments-api`'s ServiceAccount), so the API
server enforces the same crossing on what KubeVela writes.

Who may grant a crossing:

- Within a tenant, a tenant admin, as `reads` or `uses` on the reaching project's entry in the Tenant.
  The tenant decides its own internal boundaries; a project cannot open itself, nor widen them.
- Across tenants, an admin of their nearest common ancestor tenant, as a `crossings` entry on that ancestor's
  Tenant: payments to data, both under acme, is acme's call. Neither tenant can speak for the other, but their
  parent can.
- Across organisations (top-level tenants with no common ancestor), only a hub admin, on the `kubevela` tenant.

### Where it is checked

| Check | Today | With this KEP | Subject |
|---|---|---|---|
| Application admission | restrictions, the `get` gate | `use` on every definition, crate and target the Application names | the project |
| Definition admission | nothing | `use` on every package, function and parent definition it names | its home |
| Render | restrictions, restricted package functions | `use` on each function as it is called | the definition's home |
| Hub writes | the 1.12 call-site checks | the API server, as the project | the project |
| Dispatch | nothing (or spoke RBAC with authentication on) | the hub API server on the cluster proxy, the spoke's on the namespace | the project |
| Session start | nothing | `assume` on the role, and its conditions | the person |
| An `Operation` (KEP-2.15) | `invoke`, `operate` | the same checks, against roles generated per template and granted from the Tenant | the person |
| Addon / crate enable | nothing | `use` on the crate | the project it installs into |
| VelaUX and CLI listing | VelaUX's own permissions | SelfSubjectRulesReview for the person's projects; keep `get` for viewing a schema | the person, then the project |

The checks the API servers do not make go through one function in `pkg/access`, which asks one of two deciders,
chosen by `--access-authorizer`:

| Decider | How | For |
|---|---|---|
| `local` (default) | RBAC evaluated in process, from informers on ClusterRoles, ClusterRoleBindings and the RoleBindings in project namespaces; rules matched with `k8s.io/component-helpers/auth/rbac/validation.Covers`, the API server's own rule comparison | every hub whose `use` grants are RBAC |
| `api-server` | a SubjectAccessReview per check, cached briefly on subject and request | hubs that grant or deny through an authorization webhook |

An Application names a dozen or so things, and its render calls functions, all again on every reconcile. A review
per check is an API call per item per reconcile, across every Application on the hub. The local decider resolves a
project's rules once (the bindings naming its ServiceAccount or one of its tenant groups, and their roles' rules),
and every check after that is a lookup, so the cost follows the bindings, not the Applications. Aggregated
ClusterRoles need nothing extra: the API server writes the aggregated rules into the role, and the informer sees
them.

The local decider sees RBAC only. `kubectl auth can-i` and `vela access can-i` always ask the API server, and
`vela access why` asks both and says when they disagree. Every decision is logged with the role that allowed it,
so "why could they use this" has an answer.

### Modes

| `--access-mode` | Behaviour |
|---|---|
| `off` (default) | Nothing checked, and nothing impersonated. Today. |
| `audit` | Checked and logged; Applications get a warning naming what would be refused. Writes and dispatch still run as the controller. |
| `enforce` | Refused, and writes and dispatch run as the project. |

With the default `defaultGrant`, `vela:all`, bound to `system:authenticated`, even `enforce` changes nothing until a
platform team changes it. `vela:all` is one wildcard rule, so the binding every authenticated request passes through
costs one rule, not one per thing. Tightening is a change to the `access-roles` Config and to Tenants, never to
definitions.

### First phase: access rules (1.12.1)

1.12 confined renders and dispatch to the Application's namespace. Loosening that takes either an annotation on each
Namespace or a cluster-wide `--legacy-*` flag. The first phase of this KEP fills the gap before projects, tenants and
`pkg/access` exist: an admin writes rules once, in vela-system, and they apply to every namespace they match.

Two ConfigTemplates in vela-system, shipped in the chart. They are `scope: namespace`, not `system`: a system template
is usable from every namespace, and these must only be written where only admins write. The controller reads only
Configs in vela-system, and admission refuses a Config of these templates anywhere else.

| Template | Grants, to the matched namespaces | Covers today |
|---|---|---|
| `namespace-access` | reads and writes into other namespaces: `readableFrom`, `writableFrom`, each with `except` kinds; Secrets still need their own grant | `--legacy-cross-namespace-reads`, `--legacy-cross-namespace-writes`; the `definition.oam.dev/readable-*` and `writable-*` annotations |
| `cluster-scoped-access` | cluster-scoped kinds to `write` and `read`; `refObjects` for ref-objects components naming cluster-scoped kinds | `--legacy-cluster-scoped-writes`, `--legacy-cluster-scoped-reads`, `--legacy-ref-objects-cluster-scoped`; the `app.oam.dev/allowed-cluster-scoped-types` annotation |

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
- **No rule for:** `workload-read-providers` (cluster reads from component, trait and policy templates) and
  `service-account-role-verbs` (privileged verbs in the service-account trait's Role). Neither is something a
  template should be doing, so neither is ever granted per namespace; the flags stay until they are removed.

**Tenants share their own namespace.** A third template, `namespace-sharing`, is `scope: system`, so any namespace
can hold a Config of it. A Config in namespace N opens N, and only N, to the namespaces it names (`readableBy`,
`writableBy`, by name glob or label, each with `except` kinds). The namespace doing the reading or writing cannot write
a Config in N, so it still cannot grant itself access. Writing one needs `update` on N itself, a namespace
admin's right, checked at admission, so a developer who writes Configs in N cannot open it. Secrets keep their per-Secret grant, and the built-in write
exclusions are never granted. Sharing is on by default; an admin's `namespace-access` Config can turn it off or cap who
tenants may share with, which is the tenant ceiling of this KEP. In this KEP's terms it is the side being crossed into
offering `read` or `use` within its ceiling, beside the reaching side's grants in Crossing boundaries.

**Configs are shared on their own.** Sharing a namespace's objects never shares its Configs: `readableBy` and
`writableBy` never cover them, their Secrets or the legacy config Secrets. The same `namespace-sharing` Config has a
`configs` section that names who may read the namespace's Configs, by template or Config name; the admin's
`namespace-access` rules have a `configs` section for the same and to cap it. It is checked where Config reads are
already decided (`config.AllowConfigAccess`), above the storage, so it covers the legacy Secret-backed Configs and the
`Config` CRs alike. Reads only; sensitive templates are never shared. In this KEP's terms it is `read` on the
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
| `namespace-sharing` `readableBy` / `writableBy` | `reads` / `uses` on each reaching project in their Tenant, or `crossings` on their common ancestor; decided by the tenant admin, not the sharing project |
| `namespace-sharing` `configs` | `read` on the project's `configs`, in each reaching project |

`vela access migrate` turns each rule into those grants. Until then the checker reads the Configs as one more source of
grants, so nothing a rule allows is lost when `pkg/access` arrives.

### What it replaces

| Existing | Becomes |
|---|---|
| `restrictions.namespaces` / `namespaceSelector` | a grant to the projects concerned; the field stays and is checked as well, deprecated later |
| `ValidateDefinitionPermissions` gate | removed; `use` replaces the `get` check, so seeing and using come apart |
| KEP-2.29 `requireRoles`, `requireGrant` | not built: `requireGrant` is this KEP for every definition; `requireRoles` is a labelled level |
| KEP-2.25 restricted packages | `use` on `packages/functions`, for the definition's home |
| KEP-2.36 target checks in `pkg/project` | target grants, enforced by the cluster proxy and spoke bindings |
| `vela auth grant-privileges` for clusters | members' bindings on their projects' targets, written and kept by the controller |
| Requester impersonation with authentication on | acting as the project; the requester is stamped for audit |
| `vela auth` | `vela access` (below) |
| VelaUX permissions | VelaUX roles map onto project roles; VelaUX asks the API server, not its datastore |

### The CLI

The CLI today reads with whatever the person's kubeconfig allows. `vela ls -A`, `vela def list`, `vela status`,
`vela logs`, `vela exec` and `vela port-forward` either see everything the person's raw RBAC reaches, or fail
on a spoke until `vela auth grant-privileges` writes that person in by hand. Neither follows the abstraction:
the person is a member of projects, and what they should see is their projects, what those projects may use,
and where those projects deploy.

**People reach their projects' targets as themselves.** A person's role is to a project, and a project includes
its targets, so the Tenant controller carries members' roles down to the targets as it does the project's own
grants:

| Access | On the hub | On each of the project's targets | By default |
|---|---|---|---|
| `logs` | `get` on `clustergateways/proxy` for the target's clusters | a RoleBinding in the env namespace to `vela-target-logs`: read workloads, events and logs | every project role |
| `port-forward` | the same | `vela-target-port-forward` | `developer`, `admin` |
| `exec` | the same | `vela-target-exec` | `developer`, `admin` |

Which project role gets which is configurable ([Project roles are configurable](#project-roles-are-configurable)).

`vela logs`, `vela exec`, `vela port-forward` and `vela status --tree` then work for members holding them, on their projects'
targets and nowhere else, with no hand-written spoke RBAC, and so does `kubectl` pointed through the gateway. These
are reads and debugging rights, never writes: a person changes what runs only by writing the Application, which
KubeVela applies as the project. Under `standingGrants: false` the same bindings go to the role's ServiceAccount.

**Commands show the abstraction.** The CLI has a current project (`vela project use`, replacing `vela env`), and
the commands that list or render follow it:

| Command | Shows |
|---|---|
| `vela ls`, `vela status` | Applications in the projects the person is a member of; `-A` means all of those, not all namespaces |
| `vela def list`, `vela components`, `vela traits` | what the current project may use; `--all` adds the rest, marked as not granted, with the grant that would allow it |
| `vela show <definition>` | the schema, as today (`get`), with whether the current project may use it |
| `vela dry-run`, `vela def render` | a render checked as the current project, and as each definition's home for its calls |

**What the project may use, and renders, come from vela-core's API server.** A person need hold no raw access to
definitions, packages or clusters: a `RoleBinding` in the project cannot match a read in `vela-system`, and `list`
ignores `resourceNames`. So the CLI and VelaUX read them through [KEP-2.38](../2.38-core-api-server/README.md)'s
namespaced views (`definitions`, `packages`, `targets`), which answer for the project, and `viewer` carries `get` and
`list` on them. A local render calls provider functions with the person's own credentials, which are neither the
project's nor the definition's home's, and the person cannot impersonate either; so the CLI creates a `render` there,
the same render a reconcile would make, whenever it can reach a hub. Offline, or with
`--local`, it renders on the machine with provider functions that reach the cluster switched off, as admission
already does, and says so.

Plain RBAC still applies underneath. A person who holds raw `get` on every namespace still has it, through
`kubectl` or anything else; the CLI stops being the thing that hands it out, and `vela access list` shows it.

**The CLI never impersonates.** It calls the hub with the person's own credentials. Through a cluster, the gateway
forwards the person ([Acting as the project](#acting-as-the-project)), so the CLI sets nothing. `vela access can-i
--as alice` and `--project` create a `SubjectAccessReview`, which needs `create` on `subjectaccessreviews`, not the
right to impersonate alice or the project; `vela access why` reads bindings, which `view` on RBAC covers.

### `vela access` replaces `vela auth`

`vela auth` is small and maps across one for one:

| `vela auth` today | Does | Becomes |
|---|---|---|
| `gen-kubeconfig` | issues a kubeconfig for a user or service account | `vela access kubeconfig`, same behaviour |
| `list-privileges` | lists the Kubernetes RBAC a subject holds, per cluster | `vela access list`: a person's project roles and what they reach, or a project's grants, by tier, with spoke bindings as their own section |
| `grant-privileges` | writes ClusterRoleBindings and RoleBindings into spokes | membership of a project, written on the Tenant; the old behaviour stays as `vela access grant --spoke-rbac` |

```
vela access
  can-i <verb> <thing> [--project p | --as alice]               yes or no, exit code 0 or 1
  why   <verb> <thing>  --project p                             the binding and role that decided it
  list  [--project p | --user | --group | --serviceaccount]     what a project or a person holds
  list  --wildcards                                             every subject holding use through a wildcard rule
  roles [--module aws | --package vela/kube | --set eu-prod]
                                                                the generated roles there are to grant
  kubeconfig ...                                                moved from vela auth
  migrate [--dry-run]                                           see Migration
  assume <role> [--for 30m] [--reason ...]                      open a session (Assumed roles)
  token  <role>                                                 the exec credential plugin behind kubeconfig --role
  sessions [--role] [--user]                                    open sessions; sessions end <name> revokes one
vela tenant ...   vela project ...                              structure, from KEP-2.36; grants are written there
```

Grants are written on the Tenant, by `vela tenant` or GitOps, so `vela access` has no `grant` of its own beyond the
`--spoke-rbac` compatibility path. Everything takes `--json` and exits non-zero on a refusal, so CI and GitOps
checks can call `can-i` directly.

**Deprecation over three releases.**

1. `vela access` ships. Each `vela auth` command still works with its current flags (`--user`, `--group`,
   `--serviceaccount`, `--for-cluster`, `--for-namespace`, `--readonly`) and prints one line to stderr
   naming its replacement.
2. `vela auth` is hidden from help, still works.
3. Removed.

`grant-privileges` writes Kubernetes RBAC into spokes for one person. Pointing it quietly at project membership
would change what an existing script does, so its alias is `vela access grant --spoke-rbac`, the same behaviour,
and the deprecation line points at project membership.

### Migration

Almost everything that decides access today is bound to a namespace, and a project is a namespace, so most
of it carries over one for one.

| Today | Becomes | Notes |
|---|---|---|
| `restrictions.namespaces` on a definition | a grant to each named project | Direct. |
| `restrictions.namespaceSelector` | a selector grant: the Tenant controller keeps the RoleBinding in every project whose namespace matches | A RoleBinding is fixed and a selector is not, so the controller keeps them in step. |
| `ValidateDefinitionPermissions` gate | `defaultGrant: vela:all` | The gate is off by default, so this is exact parity. Turning each `get` holder into a `use` grant would over-grant: nearly everyone has `get` through view roles. |
| Requester annotations (`app.oam.dev/username`, `app.oam.dev/group`) | the writer stamp | Kept, owned by the webhook, and used for audit only. |
| Cross-namespace rules written into the code (config reads, Applications reading `vela-system`) | default `read` grants, such as every project reading `vela-system` | Rules nobody could see become grants anyone can. |
| Access rules (`namespace-access`, `cluster-scoped-access`, `namespace-sharing` Configs) | grants on the Tenants, as in First phase | One for one; the Configs are read as grants until migrated. |
| VelaUX project members and roles | Tenant members (KEP-2.36) | A VelaUX project becomes a Tenant. |
| VelaUX envs | projects of that Tenant, on the env's existing namespace | Nothing moves (KEP-2.36, VelaUX). |
| VelaUX targets | project targets | The same pair of cluster and namespace. |
| VelaUX platform-wide roles | membership of `vela-system` | |
| Authentication off ("deploy anywhere") | `vela:all` includes every target | Parity until someone tightens it. |

**What does not carry over cleanly.**

- **Spoke privileges from `vela auth grant-privileges`.** They can be read back, but they are cluster-wide on
  the spoke and belong to no project, so migration cannot know which project they stand for. They stay
  where they are; migration reports them, and the person's project memberships replace them over time.
- **Grants to a person.** There is nowhere for them to go: capability belongs to projects. Migration reports each,
  with the project it would have to be granted to.
- **VelaUX custom permission patterns.** Most govern VelaUX's own API, which is plain RBAC on Applications,
  not `use`. Those map onto Kubernetes roles; anything else is reported, never guessed.

Not migrated: quotas stay as they are, and KEP-2.25's restricted packages and KEP-2.29's fields never shipped.

**Running it.**

1. `vela access migrate --dry-run` reads the definitions, the VelaUX datastore and the spoke privileges, and
   writes Tenants and the `access-roles` Config as manifests, with a report of what it could not map and of every
   subject that holds `use` through a wildcard.
2. Apply them and run `--access-mode=audit`: the old checks and the new both run, and every disagreement is
   logged.
3. Move to `enforce` once audit has been quiet for a while.

The default install starts at parity, so nobody is pushed through this. It matters only to platform teams
that want to tighten.

## Examples

**Only the data team may use `aws-rds`.** Add it to the privileged list in the `access-roles` Config, so it leaves
`standard`, then grant it to the data team's project on its Tenant:

```yaml
spec:              # Tenant data
  projects:
    - name: data-platform
      grants: [vela:definitions:components:vela-system.aws-rds]
```

```
$ vela access can-i use componentdefinitions/vela-system.aws-rds --project payments-api
no: not in vela:definitions:standard (privileged); granted to data/data-platform
$ kubectl auth can-i use componentdefinitions/vela-system.aws-rds -n data-platform --as system:serviceaccount:data-platform:vela-project
yes
```

**A project that may run `k8s-objects` without the `kube` package.** The definition lives in `vela-system`, so its
`vela/kube` calls are checked as `vela-system`. The project is granted the definition alone:

```yaml
grants: [vela:definitions:components:k8s-objects]
```

**A GitOps service account that installs one crate.** Flux is a member of the project the crate installs into, and
that project is granted the crate:

```yaml
spec:              # Tenant platform
  projects:
    - name: observability
      members: [{subject: {kind: ServiceAccount, namespace: flux-system, name: flux}, role: developer}]
      grants: [vela:crates:observability]
```

## Progress / Milestones

| # | Step | Size |
|---|---|---|
| 0 | First phase: the three access-rule ConfigTemplates, the shared namespace cache, rules consulted where a `--legacy-*` flag is checked; 1.12.1 | M |
| 1 | `pkg/access`: the local RBAC decider and the SubjectAccessReview one, decision log; the writer stamp for audit | M |
| 2 | `vela-access`: the generated roles, `#effect` and `#groups` with the Go-side declarations and upgrade widening, named sets (hub and tenant), the `access-roles` Config | M |
| 3 | Tenant controller (with KEP-2.36): project ServiceAccounts, people's roles, grants, tenant groups, crossings, the ceiling check | M |
| 4 | Admission and render checks: the project for Applications, the home for definitions and their calls; `--access-mode` | M |
| 5 | Acting as the project: impersonated hub writes, dispatch through cluster-gateway with `ClientIdentityPenetration` and the controller exempted, the cluster proxy and spoke bindings | L |
| 6 | The CLI: members' target bindings, the current project, listings and renders that follow it, `--server` dry run | M |
| 7 | `vela access`: `can-i`, `why`, `list`, `roles`; `vela auth` deprecated onto it | M |
| 8 | `vela access migrate`, with the dry-run report | M |
| 9 | VelaUX on SelfSubjectRulesReview; its roles onto project roles; the wildcard report | L |
| 10 | Operations (with KEP-2.15): roles per `OperationTemplate` and their levels, the `operator` role, `operations` and `operateClusters` on the Tenant, cluster `operate` from targets | M |
| 11 | Assumed roles: `AccessRole`, `AccessSession`, `vela-access-sessions` and its admission policy, bound tokens, the exec plugin, `standingGrants`, hub roles, approvals | L |
| 12 | Docs: securing KubeVela for many teams | M |

## Checked on a cluster

The RBAC this KEP and [KEP-2.15 Design 05](../2.15-operations/design/05-access-model-alignment.md) rest on, run
against Kubernetes 1.35 (k3s) with cluster-gateway 1.9.1, a hub and a spoke:

| Claim | Result |
|---|---|
| A `RoleBinding` in a namespace answers a review in that namespace for a cluster-scoped resource (`virtualclusters/prod-eu`), and nothing cluster-wide or elsewhere | holds |
| `<namespace>.<name>` in `resourceNames` matches only that string; no CRD need exist | holds |
| The escalation check covers custom verbs: a namespace admin binds `invoke` or cluster `operate` only where they hold it, and cannot write a `Role` granting more | holds |
| Impersonating the project's ServiceAccount with `vela:tenant:*` groups: both its own and the group's bindings apply | holds; its `system:serviceaccounts` groups are dropped |
| The impersonator held to named groups, to `vela-project`, and by a RoleBinding to project namespaces | holds |
| Through cluster-gateway: a spoke binding to a ServiceAccount that exists only on the hub, and to a tenant group | holds |
| The hub refuses the proxy to a tenant without the cluster's grant | holds |
| A proxy request without `impersonate=true` | runs as the hub's credential; with `ClientIdentityPenetration` on and the controller exempted, as the caller |

## Open questions

1. **Which reads cross an env.** A component output read across targets is plainly a crossing. Is a Config
   distributed to every target one? Is a workflow step on the hub reading a spoke's status one?
2. **Session length floor.** TokenRequest will not mint a token shorter than 10 minutes. Is that short enough
   for break-glass, or does revocation by deleting the session cover the gap?
3. **Approvals.** `requireApproval` waits for somewhere to ask and answer (VelaUX, the CLI, a chat hook). Which
   comes first?
4. **Catalog homes other than `vela-system`.** Definitions resolve from the Application's namespace, then
   `vela-system`, so hub-wide definitions are written as `vela-system`, which holds everything. A catalog project
   with narrower grants needs definitions to resolve from a project granted to the consumer. Left for a later KEP.

Settled:

- `vela-system` is a project in the `kubevela` tenant, holding `vela:system`; its members are the KubeVela admins.
- People hold roles in projects; projects hold grants; KubeVela acts as the project. Nobody holds a capability of
  their own, and the writer stamp is for audit.
- A definition's calls are checked as its home, each level of an `extends` chain as its own.
- Hub-role grants count only while the session that wrote the Application is open.
- A removed grant refuses the next reconcile, with no grace period; a refused render applies and deletes nothing.
- No deny: exceptions are marked privileged and granted on purpose.
- Crossings are the tenant admin's call; a project cannot open itself.
- Wildcard holders are reported (CLI, migrate, VelaUX), and the checks stay in KubeVela's own groups.
- Target roles are written when a Tenant names them; envs are not discovered from spokes.
- Spokes enforce by default (`--spoke-enforcement=enforce`); fresh installs default to `vela:definitions:standard`,
  upgrades keep `vela:all`.
- Sets may be declared by the hub and by tenants, inside their ceiling. Assumed roles ship `requireReason` first.
- The CLI's dry run renders on the hub as the project when it can.
- Operations are KEP-2.15's, with its verbs (`invoke`, `operate`, `operate-irreversible`); this KEP generates and grants the roles.
- Definitions and operation templates are named `<namespace>.<name>` in checks and roles.
- A template that names no account runs as its home's identity: definer's rights, as for definitions.
- What each project role carries (operation impacts, logs, port-forward, exec) is configurable: hub defaults in
  `access-roles`, overridden per Tenant.
- `operate` on Applications is blanket per project. Narrowing is by template and impact, by cluster and by project role;
  app groups, if a case ever needs them, would be named lists the Tenant owns, never labels.

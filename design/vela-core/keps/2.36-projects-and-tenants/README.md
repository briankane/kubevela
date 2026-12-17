> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.36: Tenants, Projects and Targets in KubeVela

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)

Projects exist today, but only in VelaUX's database. KubeVela itself has no idea who owns an
Application or where it is allowed to deploy, so any Application can place itself on any
cluster the controller can reach. This KEP adds the tenant as a KubeVela API, with its projects
as namespaces it creates, renames what we deploy to as **cluster**, **env** and **target**, and
lets a tenant and its projects be held to the targets they were granted.

## Background

### What we have

| Concept | Where it lives today | What it is |
|---|---|---|
| **Project** | VelaUX datastore only | A name, an owner and a hub namespace. Members and roles are VelaUX's own; nothing in the cluster knows about them. |
| **Env** (VelaUX) | VelaUX datastore | A hub namespace for the project's Applications in that env, plus a list of targets. One Application per env. |
| **Target** (VelaUX) | VelaUX datastore | A project's named pair of cluster and namespace. |
| **Env** (`vela env`) | A label on a hub namespace (`namespace.oam.dev/env`) | A named namespace for the CLI to default to. Unrelated to VelaUX's env. |
| **Cluster** | cluster-gateway's cluster Secrets, the `Cluster` API from prism | A joined spoke. |
| **Placement** | `topology` policy (`clusters`, `clusterLabelSelector`, `namespace`) | Where one Application's resources go. Free text, chosen by whoever writes the Application. |

### What goes wrong

- **Nothing limits placement.** With authentication off (the default), the controller applies
  with its own identity, so an Application in any namespace can name any joined cluster and any
  namespace there. With authentication on, the limit is RBAC that `vela auth grant-privileges`
  writes into each spoke, per user, by hand. Neither says "this team deploys to dev and staging,
  not prod".
- **Two meanings of env.** VelaUX's env is a hub namespace with targets; the CLI's env is a
  labelled hub namespace. Neither is the thing people mean when they say "deploy to prod":
  a namespace on a cluster.
- **Projects stop at the UI.** A project's members, its targets and its definitions are invisible
  to `kubectl`, GitOps and the CLI. Anything applied outside VelaUX bypasses them, and VelaUX's
  multi-hub work (KEP-2.31) has to carry the model across hubs in its own storage.
- **No grouping above a project.** An organisation with many teams has no way to say "these
  twelve projects belong to Payments, and Payments may use these clusters".

## Goals & Non-Goals

**Goals**

- Tenant as a KubeVela API, usable from `kubectl`, GitOps, the CLI and VelaUX alike, and the one
  place a tenant's structure is written: its projects, their members and their targets.
- A project is a hub namespace the tenant creates, carrying as little of its own as possible.
- One vocabulary: **cluster** is a cluster, **env** is a namespace on a cluster, **target** is the pair.
- A tenant is granted targets; its projects take a subset; an Application may only place resources
  on its project's targets. Checked at admission and enforced at dispatch.
- What a tenant gets when it is created (quotas, network policies, env namespaces, shared services) declared
  once, versioned, and kept in step across every tenant that uses it.
- No change for installs that do not opt in.

**Non-Goals**

- Who may use which definitions, packages and crates, and crossings between projects. That is KEP-2.37,
  which adds its grants to the same Tenant.
- A quota model of KubeVela's own. Quotas are Kubernetes `ResourceQuota`s, which a blueprint writes.
- Replacing Kubernetes RBAC. Members map to RoleBindings; RBAC stays the authority on the hub.

## Proposal

### The model

```
Tenant "acme"                           (top level: the organisation)   ceiling: clusters org=acme
  │
  ├── Tenant "payments"   parent: acme   ceiling: clusters prod-eu, prod-us, dev; envs payments-*
  │     ├── project payments-api    ── hub namespace payments-api
  │     │       targets: dev/payments-api-dev, prod-eu/payments-api, prod-us/payments-api
  │     └── project payments-batch  ── hub namespace payments-batch
  │             targets: dev/payments-batch-dev
  │
  └── Tenant "data"       parent: acme   ceiling: clusters team=data; envs data-*
        └── project data            ── hub namespace data (one project, named after the tenant)
```

| Term | Is | API |
|---|---|---|
| **Tenant** | An organisational group. Lists its projects, their members and targets, sets the ceiling on what they and its child tenants may target, names its admins. Tenants nest: an organisation is a top-level tenant, a division or team a tenant under it. | `Tenant`, cluster-scoped, new |
| **Project** | One hub namespace, where its Applications live, created by its tenant. Belongs to exactly one tenant. | an entry in `Tenant.spec.projects`; the namespace carries one label |
| **Cluster** | A joined cluster, `local` for the hub. | unchanged |
| **Env** | A namespace on a cluster. | a name, not an object |
| **Target** | A cluster and an env together: `prod-eu/payments-api`. | a pair in a grant, optionally a named `Target` (open question 1) |
| **Blueprint** | What a tenant gets set up for it: quotas, policies, env namespaces, shared services, stamped per tenant, project and target. | `TenantBlueprint`, namespaced, new, referenced from the Tenant |

### Tenant

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: Tenant
metadata:
  name: payments
spec:
  parent: acme                  # optional; omitted for a top-level tenant
  admins:
    - {kind: Group, name: payments-leads}
  members:                      # members of every project below; each project may add its own
    - {subject: {kind: Group, name: payments-oncall}, role: viewer}
  targets:                      # the ceiling for its projects and child tenants
    - clusterSelector: {matchLabels: {team: payments}}
      envs: ["payments-*"]
    - cluster: dev
      envs: ["payments-*"]
  projectNames: ["payments-*"]  # optional; names its projects may take
  attributes:                   # given to every render below, as context.tenant.attributes
    costCentre: "4410"
    tier: regulated
  localDefinitions: [trait, policy, operation]   # kinds its projects may author; the ceiling below
  blueprints:                   # what is set up for it, per tenant, project and target
    - {name: vela-system.standard-team, version: "1.2.0", properties: {quotaCpu: "40"}}
  projects:
    - name: payments-api        # the hub namespace
      description: Payments public API
      attributes: {logIndex: payments-api}        # context.project.attributes
      localDefinitions: [trait]                   # narrower only
      members:
        - {subject: {kind: Group, name: payments-api-devs}, role: developer}
      targets:
        - cluster: dev
          envs: [payments-api-dev]
        - clusterSelector: {matchLabels: {region: eu, tier: prod}}
          envs: [payments-api]
    - name: payments-batch
      targets:
        - {cluster: dev, envs: [payments-batch-dev]}
  deletionPolicy: Retain        # Retain (default) | Delete
status:
  projects:
    - name: payments-api
      namespace: Ready
      targets: [dev/payments-api-dev, prod-eu/payments-api]   # selectors as they resolve now
```

- **A tenant of one project needs no list.** With `projects` left out, the tenant has one project named after
  itself, with the tenant's members and targets. That is the common case, and it is one short object.
- **Members.** Each member gets a RoleBinding in the project namespace to one of the ClusterRoles shipped with the
  chart (`vela-project-admin`, `vela-project-developer`, `vela-project-viewer`). Tenant-level members get it in
  every project of the tenant. Under `standingGrants: false` (KEP-2.37, assumed roles), a member gets the right to
  assume the project's role for a session instead.
- **Targets.** A project's `targets` list what Applications in its namespace may place resources on. Clusters by
  name or by label selector; envs by exact name, since each becomes RBAC and RBAC has no prefixes. A tenant's
  `targets` is a ceiling and may use prefixes (`payments-*`), since it is data and never bound: a project or child
  tenant asking for more is refused at admission, naming the target outside it.
- **Project admins add, not edit.** RBAC is per object, so editing the Tenant is the tenant admin's right. A
  project admin adds members of their own as RoleBindings in the project namespace, to the shipped roles; those
  bindings are held inside the tenant's ceiling at admission (KEP-2.37), and `status` lists them beside the
  Tenant's own.

### Project namespaces

The Tenant controller creates each project's namespace and keeps it. The namespace carries one label, and the
controller writes one ServiceAccount in it, `vela-project`, which is the project as an identity: KubeVela acts as it
for the project (KEP-2.37). Nothing else of KubeVela's is there:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: payments-api
  labels:
    tenant.oam.dev/name: payments
```

| Rule | Means |
|---|---|
| **Created, not claimed** | A tenant admin can create projects under names nobody holds yet, inside `projectNames`. Bringing an existing namespace into a tenant needs a hub admin, since it hands the tenant's admins whatever runs there already; `vela tenant adopt` and the VelaUX migration do it. |
| **The label is the controller's** | Admission refuses adding, changing or removing `tenant.oam.dev/name` by anyone but the Tenant controller, and the controller puts it back if it drifts. Without the label a namespace is not a project, so removing it would leave the tenant's ceiling. |
| **Projects need no namespace rights** | Tenant admins edit their Tenant; they never hold `create namespaces`. The controller does, and the admission check stays on Tenants, off the core Namespace path except for the one label. |
| **Removing a project keeps its namespace** | Under `deletionPolicy: Retain` (the default), taking a project out of `projects`, or deleting the Tenant, removes the label and the bindings the controller wrote and leaves the namespace and its Applications running, reported on the parent tenant's status. `Delete` deletes the namespace. No owner reference is set, so garbage collection never deletes a namespace on its own. |
| **One namespace, one project** | A project is exactly one hub namespace. A team that wants several namespaces has several projects in one tenant. |

### Tenants nest

There is no separate Organisation kind and no organisation field. A tenant may name a `parent`
tenant, and an organisation is simply a tenant with no parent. Organisation, division and team are
then as many levels as a company actually has, rather than a fixed two.

| Rule | Means |
|---|---|
| **Ceilings narrow down the chain** | A tenant's `targets` and `projectNames` must sit inside its parent's; each project's targets inside its tenant's. Checked when a Tenant is written, walking up the chain. |
| **Admin delegates down** | A tenant's admins may edit its projects and create and edit the child tenants under it, at any depth, and nothing outside it. Hub admins create top-level tenants. |
| **No cycles, bounded depth** | A tenant cannot be its own ancestor; the chain is at most 5 deep. |
| **Moving is checked** | Changing a tenant's `parent` is refused if anything under it no longer fits the new parent's ceiling, naming what does not fit. |
| **Narrowing is reported** | A parent that narrows its ceiling is not refused for what sits below it; the children that no longer fit are reported in its status, and dispatch already holds them to the new ceiling. |
| **Small hubs need none of it** | A single-organisation hub can skip the top level entirely: its tenants have no parent and the hub is the root, as before. |

The use check at apply time does not walk the chain: ceilings are enforced when grants are written,
so the check stays one lookup however deep the tree.

An organisation that spans several hubs is outside this model: the KEP-2.31 portal, which knows which
hubs belong to whom, carries that. Within one hub, nesting covers it.

### Attributes and the render context

Definitions often want to know whose they are rendering for: a cost-centre tag, a log index, a quota class. A
render gets the tenant and the project in `context`, from the Tenant and from nothing else:

```cue
context: {
	tenant: {
		name:       "payments"
		path:       ["acme", "payments"]        // root first
		attributes: {costCentre: "4410", tier: "regulated"}
	}
	project: {
		name:       "payments-api"
		attributes: {logIndex: "payments-api"}
	}
}
```

| Rule | Means |
|---|---|
| **Attributes live on the Tenant, and are approved** | A tenant's `attributes` and each project's are fields of the Tenant, so whoever may edit the Tenant has set them. Project people cannot write the Tenant, so they cannot set their own project's attributes. |
| **Inherited down the chain, never overridden** | `context.tenant.attributes` is the tenant's merged with its ancestors'. A child tenant adds keys; one that sets a key an ancestor set is refused at admission, so `tier: regulated` holds all the way down. |
| **Never from namespaces** | Labels and annotations on a project namespace, or any namespace, are never passed to a render. `context.namespace` stays the name alone. A namespace label is whatever its last writer put there, Helm, Argo CD or a person; the Tenant is the one object with an owner. |
| **Always set** | Outside a project (`--project-mode=off`, or a namespace no tenant holds) both are present and empty: `name: ""`, `path: []`, `attributes: {}`. A definition never has to test whether `context.tenant` exists, which in CUE is an error rather than `false`. |
| **The consumer's, not the definition's** | `context.project` is the project whose Application is rendering, whatever the definition's home. |
| **The same on every render path** | The controller, KEP-2.38's server-side render, `vela dry-run` and `vela def render` set them from the Tenant. `--local` takes `--tenant` and `--project` and reads nothing, or leaves them empty and says so. |
| **Strings only, small, never secrets** | Values land in rendered objects and the ResourceTracker. Keys and values are strings, bounded in number and length at admission. |
| **A change re-renders** | Changing an attribute, or moving a tenant to another parent, changes every render under it, and may roll workloads whose definitions write it into a pod template. The Tenant controller reports the number of Applications a change touches on the Tenant's status. |

**For naming and defaults, not for access.** Nothing stops a definition writing `if context.tenant.attributes.tier
== "regulated" { ... }`, and a definition that decides what a tenant may do that way has made a permission nobody
can see: `vela access can-i` does not know about it and `why` cannot explain it. What a tenant may do is a grant
(KEP-2.37). `vela def vet` warns on a field whose presence depends on `context.tenant` or `context.project`.

### Local definitions

A project may hold definitions of its own, authored in its namespace and rendering as the project (KEP-2.37's
definer's rights). Under KEP-2.37 a local definition can do no more than the project's own Applications could,
so this is not a security setting. It is a catalogue one: a team writing its own `webservice` goes around the
platform's, with none of its defaults, labels or guardrails. So a Tenant says which kinds its projects may author.

| Rule | Means |
|---|---|
| **By kind** | `component`, `trait`, `policy`, `workflowstep`, `source`, `operation` (KEP-2.15's `OperationTemplate`). The kinds bypass different things: a trait adds to a platform component, a component replaces the abstraction, a step or operation runs code as the project. |
| **A ceiling, narrowing down** | A project's list sits inside its tenant's, a child tenant's inside its parent's. Omitted, a project or tenant has its parent's; a top-level tenant omitting it has the hub's default. |
| **The hub default is today** | `--local-definitions` defaults to every kind, so turning on tenants changes nothing here until a hub narrows it. |
| **Enforced three times** | KEP-2.37's author role grants `create` only on the kinds allowed; the definition webhooks refuse a disallowed kind in a project namespace from anyone, including a GitOps tool applying as itself; and the renderer skips a local definition its project may no longer author. |
| **Narrowing keeps what exists** | Definitions already there are not deleted. The Tenant's status lists the ones now outside the ceiling, and an Application using one fails its next render, naming the definition and the setting. |

### Blueprints

A Tenant says who and where. A blueprint says what they get: the env namespaces with their quotas and network
policies, a `LimitRange` in each project, default Configs, a log index, a Grafana folder. Today that is a script
run after a tenant is made, and nothing keeps it in step afterwards.

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: TenantBlueprint
metadata: {name: standard-team, namespace: vela-system}
spec:
  version: "1.2.0"
  parameter: {quotaCpu: *"20" | string}       # CUE, as a definition's
  scopes:
    tenant:                                    # once, for the tenant that names it: shared infrastructure
      components:
        - {name: dashboards, type: grafana-folder, properties: {name: "$(context.tenant.name)"}}
    project:                                   # once per project under it, in its hub namespace
      components:
        - {name: limits, type: limit-range, properties: {defaultCpu: 500m}}
    target:                                    # once per env under it, on its cluster
      components:
        - {name: env, type: k8s-namespace}
        - {name: quota, type: resource-quota, properties: {cpu: "$(parameter.quotaCpu)"}}
        - {name: isolation, type: network-policy, properties: {allowFrom: sameTenant}}
```

**It is an Application, stamped.** For each scope the Tenant controller writes an ordinary Application from the
scope's components, one for the tenant, one per project, one per target, so rendering, health, workflow,
revisions and VelaUX are an Application's. Each reads `context.tenant`, `context.project` and, for a target,
`context.target` (`{cluster, env}`), with the approved attributes, so a blueprint is written once and the tenant's
own values come from the Tenant.

| Rule | Means |
|---|---|
| **Runs as its home** | A blueprint renders and dispatches as its home's identity (`vela-system` here), as a definition does (KEP-2.37). Not as the project: a project that writes its own quota can lift it. |
| **Choosing one is a grant** | A tenant admin may name a blueprint only with `use` on `tenantblueprints/<home>.<name>`, granted down the chain like any other. Otherwise naming one would borrow its home's power. |
| **Stamped Applications live in the blueprint's home** | Not in the project namespace, where project people write Applications. They carry `tenant.oam.dev/name`, `/project`, `/target` and `/blueprint` labels, and their health is on the Tenant's status, per scope. |
| **What it stamps is not the project's to change** | Admission refuses project people editing or deleting an object carrying `tenant.oam.dev/blueprint`. The shipped project roles leave out `resourcequotas` and `limitranges`; `networkpolicies` stay in `developer` for the project's own, and the label guards the blueprint's. |
| **Shared at the parent, a floor below it** | The scope decides how far a blueprint reaches. Its `tenant` scope is stamped once, for the tenant that names it: `acme`'s log index or Grafana folder is shared by every tenant under `acme`, not copied into each. Its `project` and `target` scopes reach every project and env under that tenant, children's included, so "every env gets isolation" holds across the tree. A child names its own blueprints for its own infrastructure; it cannot drop a parent's, re-pin it or set its properties, which are the parent's. |
| **Versioned and pinned** | A published version is immutable; a new `spec.version` is a new revision, as `ClusterBlueprint`'s are. A Tenant pins the version, so a platform rolls `standard-team` 1.3.0 out a tenant at a time; leaving `version` out follows the latest. |
| **Follows the Tenant** | A new project is stamped, a new target set up; one removed is torn down under the Tenant's `deletionPolicy`, like its namespace. |
| **Before workloads** | Dispatch to a target waits until that target's stamp is first healthy, so an Application never lands in an env before its quota and policies. The Application shows `WaitingForBlueprint` meanwhile. |
| **Degraded is not a gate** | Once a stamp has been healthy, dispatch carries on if it degrades (a drifted quota, a policy deleted by hand): the stamp's own Application reconciles it back, and each Application dispatching to that target shows `BlueprintDegraded`. Pausing instead would let one broken stamp stop every rollout in the tenant. |
| **Optional** | A Tenant with no blueprints behaves as without this section: env namespaces are made by `topology.namespace` as today. |

`ClusterBlueprint` (the cluster infrastructure design) is the other axis: per cluster, reconciled on the spoke.
A tenant blueprint is a slice across every cluster a tenant targets, rendered on the hub. They share the revision
and rollout mechanism, not the kind.

### Enforcement

Placement is decided in two places, so it is checked in two.

| When | Checks | On failure |
|---|---|---|
| **Admission** of an Application | Every `(cluster, namespace)` its topology policies and component placement can resolve to now, against the project's targets | Refused, naming the component, cluster and namespace |
| **Dispatch** (resourcekeeper, each apply) | Each resource's actual cluster and namespace, as the project's identity | That resource is not applied; the Application gets a `TargetNotAllowed` condition |

Dispatch is the authority. Cluster labels change after admission, and a selector that matched
`dev` yesterday can match `prod` today; only the check at apply time sees that. The admission
check exists so the common mistake fails at `kubectl apply` instead of one reconcile later.

Each target the controller grants is written as RBAC (KEP-2.37, Acting as the project): a binding on the hub's
cluster-gateway proxy for the cluster, and a RoleBinding in the env namespace on the spoke. Dispatch runs as the
project through cluster-gateway, so the hub API server refuses a cluster the project was not granted and the
spoke refuses a namespace. Admission asks the same grants through `pkg/access`, so the two cannot disagree.

Garbage collection is never blocked: a resource already on a target that a project later loses
can still be deleted (and is, when the Application stops rendering it).

### Opting in

| Hub setting (`--project-mode`) | Behaviour |
|---|---|
| `off` (default) | Tenants can be created; nothing is enforced. Today's behaviour. |
| `enforce-where-defined` | Namespaces that belong to a tenant are enforced; other namespaces behave as today. |
| `required` | Applications are only admitted in namespaces that belong to a tenant. |

The CRD ships behind an alpha gate, `EnableTenants`.

### Env and target, renamed

| Today | Becomes |
|---|---|
| `topology.namespace` | the env |
| `topology.clusters` / `clusterLabelSelector` | the cluster(s) |
| A VelaUX target (cluster + namespace) | a target, unchanged in meaning, now readable from the Tenant |
| A VelaUX env (hub namespace + targets) | a project of the tenant (see VelaUX) |
| `vela env` (labelled hub namespace) | `vela project use <name>`; `vela env` kept as an alias for one release |

A `target` policy type is added as shorthand for the pair:

```yaml
policies:
  - type: target
    properties:
      targets: [dev/payments-api-dev]
```

### VelaUX

VelaUX stops storing projects, envs, targets and members itself and reads and writes Tenants. Its
layout carries over without moving anything:

| VelaUX today | Becomes |
|---|---|
| A project | a Tenant, with the project's members as tenant members |
| An env, with its own hub namespace | a project of that Tenant, on the same namespace, with the env's targets |
| A project with no envs | a Tenant of one project |
| Platform-wide roles | membership of `vela-system` (KEP-2.37) |

No Application changes namespace, so nobody using envs takes downtime from the migration. VelaUX keeps
showing a tenant as "a project with envs" where that is what its users know. The one-time migration writes
the Tenants, adopts the existing namespaces (a hub admin's right, which the migration runs as) and leaves
VelaUX's own tables read-only for a release. With KEP-2.31, every hub then carries its own tenants and the
global portal reads them per hub.

### Relationship to other KEPs

| KEP | How it fits |
|---|---|
| 2.37 One access model | Adds `grants`, crossings and `standingGrants` to the same Tenant, and writes them as RBAC. Targets here are shorthand for its target grants. |
| 2.38 A core API server | Its server-side render sets `context.tenant` and `context.project`; its `definitions` view lists a project's local definitions only of kinds it may author. |
| 2.31 VelaUX across many hubs | Tenants live on each hub; the portal aggregates them rather than storing them. |
| 2.24 Policies as transforms | The `target` policy is a transform onto placement; the project check runs after transforms. |
| Agent dispatch (pull mode) | The spoke agent re-checks the target against the tenant's project the hub sends with the work, so a hub that is wrong cannot widen it. |

## Examples

**A developer tries to ship to prod from a dev-only project.**

```
$ kubectl apply -f app.yaml -n payments-batch
Error from server: admission webhook "applications.core.oam.dev" denied the request:
component "worker": target prod-eu/payments-batch is not allowed in project "payments-batch"
of tenant "payments" (allowed: dev/payments-batch-dev)
```

**A team with one namespace.**

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: Tenant
metadata: {name: search}
spec:
  parent: acme
  admins: [{kind: Group, name: search-leads}]
  members: [{subject: {kind: Group, name: search-devs}, role: developer}]
  targets: [{cluster: dev, envs: [search]}, {clusterSelector: {matchLabels: {tier: prod}}, envs: [search]}]
```

The controller creates namespace `search`, labelled `tenant.oam.dev/name: search`, binds `search-devs` as
developers, and holds its Applications to the two targets.

**A cluster is relabelled into prod.** A project targets `clusterSelector: {tier: staging}`. Someone
labels `eu-2` as `tier: staging` by mistake. Admission did not see `eu-2`, so the Application was
admitted. At the next reconcile the dispatch check resolves the selector, finds `eu-2`, and applies
there only if `eu-2/<env>` is inside the tenant's ceiling. If it is not, nothing is applied to `eu-2`
and the Application reports `TargetNotAllowed`.

## Progress / Milestones

| # | Step | Size |
|---|---|---|
| 1 | `Tenant` CRD, gate, api.md | M |
| 2 | Tenant controller: project namespaces and their label, member RoleBindings, shipped ClusterRoles, `deletionPolicy`, status | M |
| 3 | Admission: the Tenant ceiling and nesting checks, the namespace label guard, `projectNames`, adoption by hub admins | M |
| 4 | Target resolution: selectors to clusters, written as target grants (KEP-2.37) | M |
| 5 | Admission check on Application, through `pkg/access` | M |
| 6 | Dispatch as the project through cluster-gateway, `TargetNotAllowed` condition | M |
| 7 | `target` policy type; `vela tenant` and `vela project` CLI | S |
| 7a | `context.tenant` and `context.project` with attributes on every render path; local definition kinds | M |
| 7b | `TenantBlueprint`: revisions, stamping per scope, the label guard, dispatch waiting on a target's stamp | L |
| 8 | VelaUX: tenants, projects, targets and members over the CRD; migration | L |
| 9 | Docs: running KubeVela for many teams | M |

## Open questions

1. **Named targets.** Is a target only ever a pair in a grant, or a named object (`Target`) a project
   lists by name, so that `prod-eu` can be redefined in one place? Named targets help the UI; pairs keep
   the API small.
2. **Env as created or existing.** Should KubeVela create the env namespace on the spoke when a project
   first deploys there (today's behaviour, via `topology.namespace`), or only deploy to namespaces that
   already exist? Creating is convenient; requiring it to exist lets a cluster admin keep the list. A blueprint's
   `target` scope is a third answer: the platform creates it, with its quota and policies, before anything
   deploys. Should that become the only way once a tenant has a blueprint?
3. **Tenant size.** A tenant holds every project's entry, so a tenant with hundreds of projects is a large
   object that many people edit. Is splitting into child tenants guidance enough, or should a limit be
   enforced?
4. **Living beside Capsule.** The catalog now has a Capsule addon, and Capsule overlaps this KEP in three
   places. How do we keep a cluster running both sane?
   - **The same kind name.** `tenants.core.oam.dev` and `tenants.capsule.clastix.io` are both `Tenant`, so
     `kubectl get tenants` reaches whichever the API server's discovery puts first, as `kubectl get app`
     does with Argo CD installed. Do we rename ours, give it a short name and say to use the full resource
     name, or accept the clash?
   - **Both create and label namespaces.** Our Tenant controller creates project namespaces and guards
     `tenant.oam.dev/name`; Capsule's webhook guards `capsule.clastix.io/tenant` and lets only a tenant's
     owners or a Capsule administrator put a namespace in a tenant. A namespace in both needs vela-core to
     be a Capsule administrator, and then any Application can put a namespace into any Capsule tenant.
     Is the guidance enough (project namespaces on the hub, Capsule tenants on the clusters workloads run
     in, no namespace in both), or should the controller refuse a namespace that already carries Capsule's
     label?
   - **Opposite deletion rules.** We set no owner reference, and `deletionPolicy: Retain` keeps a project
     namespace when its project or Tenant goes. Capsule sets an owner reference from each namespace to its
     Tenant and deletes every namespace when the Tenant is deleted. A namespace in both is deleted by
     whichever rule is harsher, so `Retain` promises something it can't keep there.
   - **Both copy resources into tenants.** Capsule's `TenantResource` and `GlobalTenantResource` replicate objects
     into a tenant's namespaces, as a blueprint's `project` scope does. Two writers of one `ResourceQuota`
     fight; the guidance has to say which owns what.

5. **Required attributes.** Should a hub be able to declare attribute keys every tenant must set, with their
   types, so that definitions can read `context.tenant.attributes.costCentre` without a default? Or are
   defaults in the definition enough?

Settled: attributes are fields of the Tenant, approved by whoever may edit it, inherited without override, and
namespace labels and annotations are never passed to a render. A project is a hub namespace the Tenant creates, with no CRD of its own; VelaUX's envs become
projects of one tenant, so nothing moves (was blocking). Dispatch runs as the project, not the requester, and
the spoke's RBAC enforces the namespace (KEP-2.37).

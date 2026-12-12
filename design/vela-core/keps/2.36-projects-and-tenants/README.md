> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.36: Projects, Tenants and Targets in KubeVela

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)

Projects exist today, but only in VelaUX's database. KubeVela itself has no idea who owns an
Application or where it is allowed to deploy, so any Application can place itself on any
cluster the controller can reach. This KEP moves the project into KubeVela as an API, adds
the tenant above it, renames what we deploy to as **cluster**, **env** and **target**, and
lets a tenant or project be held to the targets it was granted.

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

- Project and Tenant as KubeVela APIs, usable from `kubectl`, GitOps, the CLI and VelaUX alike.
- One vocabulary: **cluster** is a cluster, **env** is a namespace on a cluster, **target** is the pair.
- A tenant is granted targets; a project takes a subset of its tenant's; an Application may only
  place resources on its project's targets. Checked at admission and enforced at dispatch.
- No change for installs that do not opt in.

**Non-Goals**

- Who may use which definitions. That is KEP-2.29; a project is where its grants would attach.
- Quotas and resource limits on a project. Possible later on the same object.
- Replacing Kubernetes RBAC. Members map to RoleBindings; RBAC stays the authority on the hub.

## Proposal

### The model

```
Tenant "acme"                           (top level: the organisation)   ceiling: clusters org=acme
  │
  ├── Tenant "payments"   parent: acme   ceiling: clusters prod-eu, prod-us, dev; envs payments-*
  │     │
  │     ├── Project "payments-api"  ── hub namespace payments-api
  │     │       targets: dev/payments-api-dev, prod-eu/payments-api, prod-us/payments-api
  │     │
  │     └── Project "payments-batch" ── hub namespace payments-batch
  │             targets: dev/payments-batch-dev
  │
  └── Tenant "data"       parent: acme   ceiling: clusters team=data; envs data-*
```

| Term | Is | API |
|---|---|---|
| **Tenant** | An organisational group. Owns projects and child tenants, sets the ceiling on what they may target, names its admins. Tenants nest: an organisation is a top-level tenant, a division or team a tenant under it. | `Tenant`, cluster-scoped, new |
| **Project** | One namespace on the hub, where its Applications live. Belongs to at most one tenant. | `Project`, cluster-scoped, new; its name is the namespace |
| **Cluster** | A joined cluster, `local` for the hub. | unchanged |
| **Env** | A namespace on a cluster. | a name, not an object |
| **Target** | A cluster and an env together: `prod-eu/payments-api`. | a pair in a grant, optionally a named `Target` (open question 2) |

### Project

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: Project
metadata:
  name: payments-api            # the hub namespace; created if absent
spec:
  tenant: payments
  description: Payments public API
  members:
    - subject: {kind: Group, name: payments-api-devs}
      role: developer           # project-admin | developer | viewer
  targets:
    - cluster: dev
      envs: [payments-api-dev]
    - clusterSelector: {matchLabels: {region: eu, tier: prod}}
      envs: [payments-api]
```

- The controller creates the namespace and a RoleBinding per member, from fixed ClusterRoles
  shipped with the chart (`vela-project-admin`, `vela-project-developer`, `vela-project-viewer`).
  Under a tenant with `standingGrants: false` (KEP-2.37, assumed roles), a member gets the right to
  assume the project's role for a session instead of a standing RoleBinding to it.
- `targets` lists what Applications in the namespace may place resources on. Clusters by name or
  by label selector; envs by name or by prefix (`payments-*`).
- `status` lists the targets as they resolve now (selectors evaluated against the current clusters).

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
  targets:
    - clusterSelector: {matchLabels: {team: payments}}
      envs: ["payments-*"]
    - cluster: dev
      envs: ["payments-*"]
```

- A tenant's `targets` is a ceiling. A project in the tenant may only list targets inside it; a
  project that asks for more is refused at admission, naming the target outside the ceiling.
- A project without a tenant has no ceiling, only its own list.

### Tenants nest

There is no separate Organisation kind and no organisation field. A tenant may name a `parent`
tenant, and an organisation is simply a tenant with no parent. Organisation, division and team are
then as many levels as a company actually has, rather than a fixed two.

| Rule | Means |
|---|---|
| **Ceilings narrow down the chain** | A tenant's `targets` must sit inside its parent's; a project's inside its tenant's. Checked when a Tenant or Project is written, walking up the chain. |
| **Admin delegates down** | A tenant's admins may create and edit the projects and child tenants under it, at any depth, and nothing outside it. Hub admins create top-level tenants. |
| **No cycles, bounded depth** | A tenant cannot be its own ancestor; the chain is at most 5 deep. |
| **Moving is checked** | Changing a tenant's `parent` is refused if anything under it no longer fits the new parent's ceiling, naming what does not fit. |
| **Small hubs need none of it** | A single-organisation hub can skip the top level entirely: its tenants have no parent and the hub is the root, as before. |

The use check at apply time does not walk the chain: ceilings are enforced when grants are written,
so the check stays one lookup however deep the tree.

An organisation that spans several hubs is outside this model: the KEP-2.31 portal, which knows which
hubs belong to whom, carries that. Within one hub, nesting covers it.

### Enforcement

Placement is decided in two places, so it is checked in two.

| When | Checks | On failure |
|---|---|---|
| **Admission** of an Application | Every `(cluster, namespace)` its topology policies and component placement can resolve to now, against the project's targets | Refused, naming the component, cluster and namespace |
| **Dispatch** (resourcekeeper, each apply) | Each resource's actual cluster and namespace, against the project's targets as they resolve at that moment | That resource is not applied; the Application gets a `TargetNotAllowed` condition |

Dispatch is the authority. Cluster labels change after admission, and a selector that matched
`dev` yesterday can match `prod` today; only the check at apply time sees that. The admission
check exists so the common mistake fails at `kubectl apply` instead of one reconcile later.

Both checks use the same function, in `pkg/project`, so they cannot disagree.

Garbage collection is never blocked: a resource already on a target that a project later loses
can still be deleted (and is, when the Application stops rendering it).

### Opting in

| Hub setting (`--project-mode`) | Behaviour |
|---|---|
| `off` (default) | Projects and tenants can be created; nothing is enforced. Today's behaviour. |
| `enforce-where-defined` | Namespaces that are a Project are enforced; other namespaces behave as today. |
| `required` | Applications are only admitted in namespaces that are a Project. |

The CRDs ship behind an alpha gate, `EnableProjects`.

### Env and target, renamed

| Today | Becomes |
|---|---|
| `topology.namespace` | the env |
| `topology.clusters` / `clusterLabelSelector` | the cluster(s) |
| A VelaUX target (cluster + namespace) | a target, unchanged in meaning, now readable from the Project |
| A VelaUX env (hub namespace + targets) | a named group of the project's targets; open question 1 |
| `vela env` (labelled hub namespace) | `vela project use <name>`; `vela env` kept as an alias for one release |

A `target` policy type is added as shorthand for the pair:

```yaml
policies:
  - type: target
    properties:
      targets: [dev/payments-api-dev]
```

### VelaUX

VelaUX stops storing projects, targets and members itself and reads and writes the CRDs. Its
project pages, its target pages and its member management become views over `Project` and
`Tenant`. The one-time migration writes a Project per VelaUX project, folds its targets and
members in, and leaves VelaUX's own tables read-only for a release. With KEP-2.31, every hub
then carries its own projects and the global portal reads them per hub.

### Relationship to other KEPs

| KEP | How it fits |
|---|---|
| 2.29 Who May Use a Definition | Its grants attach to a Project or Tenant subject, instead of a bare namespace. |
| 2.31 VelaUX across many hubs | Projects live on each hub; the portal aggregates them rather than storing them. |
| 2.24 Policies as transforms | The `target` policy is a transform onto placement; the project check runs after transforms. |
| Agent dispatch (pull mode) | The spoke agent re-checks the target against the Project the hub sends with the work, so a hub that is wrong cannot widen it. |

## Examples

**A developer tries to ship to prod from a dev-only project.**

```
$ kubectl apply -f app.yaml -n payments-batch
Error from server: admission webhook "applications.core.oam.dev" denied the request:
component "worker": target prod-eu/payments-batch is not allowed in project "payments-batch"
(allowed: dev/payments-batch-dev)
```

**A cluster is relabelled into prod.** A project targets `clusterSelector: {tier: staging}`. Someone
labels `eu-2` as `tier: staging` by mistake. Admission did not see `eu-2`, so the Application was
admitted. At the next reconcile the dispatch check resolves the selector, finds `eu-2`, and applies
there only if `eu-2/<env>` is inside the tenant's ceiling. If it is not, nothing is applied to `eu-2`
and the Application reports `TargetNotAllowed`.

## Progress / Milestones

| # | Step | Size |
|---|---|---|
| 1 | `Project` and `Tenant` CRDs, gate, api.md | M |
| 2 | Project controller: namespace, member RoleBindings, shipped ClusterRoles, status | M |
| 3 | `pkg/project` target resolution, shared by admission and dispatch | M |
| 4 | Admission check on Application; Project/Tenant ceiling check | M |
| 5 | Dispatch check in resourcekeeper, `TargetNotAllowed` condition | M |
| 6 | `target` policy type; `vela project` CLI | S |
| 7 | VelaUX: projects, targets and members over the CRDs; migration | L |
| 8 | Docs: running KubeVela for many teams | M |

## Open questions

1. **VelaUX's per-env hub namespace (blocking).** VelaUX keeps one Application per env, each in its own hub
   namespace, so a VelaUX project spans several namespaces today. Migration (KEP-2.37) cannot run until
   this is decided, and it is tied to question 4. The options:
   - **A project over several namespaces:** VelaUX's layout carries over unmoved; RBAC and grants are
     written into each of the project's namespaces.
   - **Move into the project namespace, one Application per env** (names suffixed by env): what users have
     now, but every Application is moved, with the downtime risk that carries for anyone using envs.
   - **Move into the project namespace, one Application with a target per env:** simplest for the model,
     the biggest change for users.
2. **Named targets.** Is a target only ever a pair in a grant, or a named object (`Target`) a project
   lists by name, so that `prod-eu` can be redefined in one place? Named targets help the UI; pairs keep
   the API small.
3. **Env as created or existing.** Should KubeVela create the env namespace on the spoke when a project
   first deploys there (today's behaviour, via `topology.namespace`), or only deploy to namespaces that
   already exist? Creating is convenient; requiring it to exist lets a cluster admin keep the list.
4. **Project to namespace, one to one.** Is one hub namespace per project enough, or do larger teams need
   a project over several? One-to-one keeps RBAC trivial. Answered with question 1.
5. **Identity at dispatch.** With authentication on, should dispatch also impersonate the requester on the
   spoke (so spoke RBAC is a second check), or is the project check the only one?

> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.38: A Core API Server

**Status:** Drafting
**Parent:** [vNext Roadmap](../README.md)
**Related:** KEP-2.36 (tenants, projects and targets), KEP-2.37 (one access model), KEP-2.15 (operations)

Much of what a project uses lives outside its namespace: definitions in `vela-system`, packages, clusters,
the targets it may deploy to. Kubernetes RBAC cannot hand a person "what my project may use" of those, so
today a person sees either everything or nothing, and every client (the CLI, VelaUX, an IDE) works it out
for itself. This KEP adds an aggregated API server to vela-core that answers those questions per
namespace, renders an Application server-side as its project would, and takes over the parts of prism
that are core: `ApplicationResourceTracker` and `Cluster`. Prism keeps its observability APIs as an addon.

## Background

### What exists

| Piece | Ships | Serves |
|---|---|---|
| cluster-gateway | **vela-core's chart**, its own Deployment and `APIService` (`charts/vela-core/templates/cluster-gateway/`) | `cluster.core.oam.dev`: `clustergateways` and their `proxy` |
| prism | the `vela-prism` addon (`catalog/addons/vela-prism`), its own chart | `prism.oam.dev`: `ApplicationResourceTracker`, `Cluster`; `o11y.prism.oam.dev`: Grafana, dashboards, datasources |
| VelaUX | an addon | its own API server, which impersonates the signed-in user |

So vela-core already runs an aggregated API server on every hub. Prism is the second, and it is optional:
VelaUX reads its `Cluster` API (`velaux/pkg/server/domain/service/cluster.go`), and nothing in vela-core
may depend on it.

Prism's `ApplicationResourceTracker` is already the pattern this KEP generalises. A `ResourceTracker` is
cluster-scoped, so it cannot be granted per namespace; the `ApplicationResourceTracker` is a namespaced
projection of it, with no storage of its own, so it can.

### Why RBAC cannot answer "what may my project use"

A person under KEP-2.37 holds roles in a project. The project holds grants. A person should see what their
project may use, and a raw read cannot give them that:

| Need | Why plain RBAC falls short |
|---|---|
| `get componentdefinitions/aws-rds -n vela-system` | authorised in `vela-system`, so a `RoleBinding` in the project matches nothing; granting it means bindings for people in `vela-system` |
| "list the definitions my project may use" | `list` ignores `resourceNames`: a person may list all of a kind in a namespace or none |
| "which clusters and envs may I deploy to" | `VirtualCluster`s are cluster-scoped, and targets are a pair that no object holds |
| "would this Application render" | `vela dry-run` renders on the person's machine, with their credentials, which are neither the project's nor the definitions' homes |

Each client answering these alone is how the CLI and VelaUX drift. They should ask one place.

## Goals

- One API, built into vela-core, that tells a person what their project may use and renders as the project.
- Authorised by the hub API server like any other request: no endpoint of KubeVela's own to secure, and
  `kubectl` can call it.
- `ApplicationResourceTracker` and `Cluster` served by core, so VelaUX depends on core only.
- Useful before KEP-2.37 lands: with access off, it answers by today's rules.

## Non-goals

- Observability. `o11y.prism.oam.dev` stays in the prism addon.
- Writes. Applications, Tenants and definitions stay CRDs, written to the hub API server as today. The one
  `create` here, a render, writes nothing.
- Replacing VelaUX's API server.

## Proposal

### Shape

```
 vela CLI, VelaUX, kubectl ──▶ hub kube-apiserver ── authenticates, checks RBAC on the request
                                     │
                     APIService      │ request + caller identity (front-proxy headers)
                                     ▼
                       vela-core apiserver   (same image as vela-core, its own Deployment)
                         ├─ reads through a shared cache, as itself
                         ├─ filters by the project's grants (KEP-2.37's checker)
                         └─ renders with the controller's rendering code, as the project
```

- **Same image, own Deployment.** `vela-core apiserver`, in vela-core's chart, beside cluster-gateway. It
  runs every replica (no leader election), with a `PodDisruptionBudget`.
- **Not in the controller's process.** An unavailable aggregated API breaks discovery for every client on
  the hub: `kubectl` warns on every call and namespace deletion stalls. Its availability must not follow
  controller restarts or leader changes.
- **Serving certificate** the same way cluster-gateway's is: cert-manager when enabled, else the chart's
  self-signed `secureTLS` job.

### Resources

One group, `vela.oam.dev/v1alpha1` (name open, [below](#open-questions)):

| Resource | Scope | Verbs | Returns |
|---|---|---|---|
| `definitions` | namespaced | `get`, `list`, `watch` | the definitions the namespace's project may use, from `vela-system` and the namespace itself (only of kinds its Tenant lets it author, KEP-2.36), with their parameter schemas; `kind` as a label for selection |
| `packages` | namespaced | `get`, `list` | the packages and functions the project may call, with each function's `#effect` and `#groups` |
| `targets` | namespaced | `get`, `list` | the `<cluster>.<env>` pairs the project may deploy to, with the cluster's alias and whether it is reachable |
| `renders` | namespaced | `create` | the body is an Application; the result is what the controller would apply, rendered as the project, nothing written |
| `applicationresourcetrackers` | namespaced | `get`, `list`, `watch` | as prism's today |
| `clusters` | cluster | `get`, `list` | as prism's today |

```
$ kubectl get definitions.vela.oam.dev -n payments-api
NAME                      KIND        HOME          MODULE
vela-system.webservice    component   vela-system   core
vela-system.aws-rds       component   vela-system   aws
payments-api.checkout     component   payments-api
vela-system.gateway       trait       vela-system   core
```

Names carry their home (`<namespace>.<name>`), as KEP-2.37 names definitions in checks, since a project's
own definition and a hub one may share a name.

**A view, not a replacement.** The definition CRDs stay the stored truth and the only write path: authors, GitOps
and the controller use `componentdefinitions.core.oam.dev` and the rest as today, and anyone holding raw RBAC on
them keeps it. The view is derived, with no storage of its own, as `ApplicationResourceTracker` is over
`ResourceTracker`. What changes is what roles hand out: project roles carry `get` and `list` on the view in the
project, not raw reads in `vela-system`.

**Tables for every client.** Lists return server-side tables (`HOME`, `KIND`, `MODULE`, `GRANTED`), so `kubectl
get`, k9s and anything else that asks for a table shows the columns rather than a bare name.

### Who may call what

The hub API server authorises the caller on these resources in the namespace, with ordinary RBAC. The
server then reads as itself and answers for the namespace's project:

| Caller holds | In | Sees |
|---|---|---|
| `get`, `list` on `definitions`, `packages`, `targets` | the project | what the **project** may use, not what the caller could read raw |
| `create` on `renders` | the project | a render as the **project**, and as each definition's home for its calls |

KEP-2.37's project roles carry these: `viewer` the reads, `developer` the render. A person with no raw
access to `componentdefinitions` at all still gets `vela def get aws-rds` through their project, which is
the point.

**Before KEP-2.37, or with `--access-mode=off`,** "may use" means what it means today: a definition's
`spec.restrictions.namespaces` and `namespaceSelector`. The API still answers per namespace, and clients
use it from the first release it ships in.

### Rendering

`renders` runs the controller's rendering code, not a copy: components, traits and policies, as
`vela dry-run` does today. It does not run workflow steps.

- **With the project's context.** `context.tenant` and `context.project`, with their attributes, are set from the
  Tenant as the controller sets them (KEP-2.36).
- **As the project.** Provider calls are made as each definition's home and checked as they would be on a
  reconcile, so a render that succeeds here is not refused by the controller for permissions.
- **Bounded.** A deadline per request, a cap on concurrent renders per replica, and a request size limit,
  each a flag. A render past its deadline returns `504` with how far it got.
- **Reads, never writes.** Provider functions whose `#effect` is `write` are not called; the result marks
  each output that depends on one.

### Clients

| Client | Uses |
|---|---|
| `vela def get`, `vela components`, `vela traits`, `vela show` | `definitions`; `vela def get --raw` reads the CRD, with its CUE template, and needs the author role in its home |
| `vela dry-run`, `vela def render` | `renders`; `--local` still renders offline |
| `vela project targets` (new) | `targets` |
| `vela status --tree` | `applicationresourcetrackers` |
| VelaUX | `clusters`, `definitions` for its pickers, `renders` for its dry run |
| The VS Code extension | `definitions` and `packages` for completion |
| `kubectl vela` (the `kubectl-vela` plugin on krew) | the same as `vela`: it is the same command tree |
| `kubectl`, k9s, client-go | every resource here, with no plugin: the hub API server serves them like any other |

**A hub without it.** The CLI checks discovery once per command. Where the API is not registered (an older hub),
it falls back to today's raw reads and local render, and says so. Where it is registered but unavailable, the CLI
fails and says why, pointing at `--local`: falling back there would show the person their raw RBAC, the wrong
answer, as if it were the project's.

## Prism

| Prism today | After |
|---|---|
| `prism.oam.dev/v1alpha1`: `ApplicationResourceTracker`, `Cluster` | served by vela-core under `vela.oam.dev`; `prism.oam.dev` kept as an alias for one minor release, then dropped |
| `o11y.prism.oam.dev`: Grafana, dashboards, datasources | unchanged, in the prism addon |
| dynamic resources | moves with whichever of the two uses it |
| the `vela-prism` addon | o11y only; its `APIService` for `prism.oam.dev` removed |

Two `APIService`s cannot both claim one group and version, so the handover is one step: the vela-core
release that serves `prism.oam.dev` is the one whose prism addon stops serving it. The addon declares the
vela-core version it needs, and `vela addon upgrade` refuses the old addon on a new core.

VelaUX is the only known consumer of `prism.oam.dev`. It moves to `vela.oam.dev` in the release that pins
the vela-core version serving it.

## Alternatives

| Option | Why not |
|---|---|
| Serve it from the controller process | ties API availability to controller restarts and leader election; an unavailable aggregated API breaks discovery hub-wide |
| `create Application ?dryRun=All`, rendered in the webhook | webhooks have short timeouts and declare `sideEffects: None`; a render calls provider functions |
| An HTTP endpoint on vela-core of its own | its own authentication, TLS and exposure outside the cluster, all of which the hub API server already does |
| Make the prism addon a required dependency | core cannot depend on an addon, and prism's o11y half is not core |
| Grant raw reads of `vela-system` to everyone | shows the whole catalogue, not what a project may use, and cannot express KEP-2.37's grants |

## Risks

- **Another thing that must stay up.** Mitigated as cluster-gateway is: replicas, a disruption budget,
  readiness that waits for the cache.
- **Render cost.** A render is real work on the hub. Bounded per request and per replica, and every render
  is attributed to its caller in the API server's audit log.
- **Two views of one thing.** `definitions.vela.oam.dev` and `componentdefinitions.core.oam.dev` both
  exist. The CRD is what authors write; the view is what consumers read. `kubectl get definitions` needs
  the group to be unambiguous, so no short name is registered that collides.

## Milestones

| # | Milestone | Size |
|---|---|---|
| 0 | `vela-core apiserver` subcommand, chart Deployment, `APIService`, certificates, e2e on k3d | M |
| 1 | `definitions` with today's restriction rules; CLI and VelaUX pickers onto it | M |
| 2 | `renders`; `vela dry-run` and VelaUX's dry run onto it | M |
| 3 | `applicationresourcetrackers`, `clusters`; `prism.oam.dev` alias; prism addon release without them | S |
| 4 | `packages`, `targets` | S |
| 5 | KEP-2.37's checker behind every "may use" answer | S, with KEP-2.37 |

## Open questions

1. **The group name.** `vela.oam.dev` is short and unclaimed; `core.oam.dev` cannot be shared with its CRDs.
2. **`--all`.** Should the API list definitions the project may not use, marked as such with the grant that
   would allow it? Useful for discovery; some hubs will not want every project seeing the catalogue. A hub
   setting either way.
3. **Watch on derived views.** `definitions` changes when a grant changes as well as when a definition does.
   Watch needs both as sources; is `list` with a resource version enough for the first release?
4. **The prism repository.** Archive once the o11y addon is folded into catalog, or keep it as the o11y
   addon's source.

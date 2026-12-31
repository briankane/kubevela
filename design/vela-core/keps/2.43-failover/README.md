> ⚠️ **Early concept draft.** Nothing here is built. The direction is mostly settled, the details are not, and none of it is a promise of behaviour. It follows the [Cluster KEP](../../kep-cluster-infrastructure.md), and nothing in that waits for it.

# KEP-2.43: Failover for Pools and Components

**Status:** Drafting. The database's part was [tried by hand](#what-was-tried)
**Parent:** [vNext Roadmap](../README.md)
**Needs:** the [Cluster KEP](../../kep-cluster-infrastructure.md) (pools, placement by component, data protection), [KEP-2.15](../2.15-operations/README.md) (Operations)

A pool of clusters runs in one place. When that place is lost, KubeVela today can start a component without data on another cluster, if there is one. It has nowhere to send a whole pool, and a component with data stays where it is. This KEP adds both:

| | What it is |
| --- | --- |
| **Pools: `failovers`** | Other places the pool can run, with clusters kept ready there |
| **Components: `copies`** | A component keeps a copy of itself on another cluster. When its own is lost or given up, the copy takes over |

Each is of use by itself. A pool of websites needs no copies, and a database in a pool with one region can still keep a copy on a second cluster.

| More | |
| --- | --- |
| [Building it](design/01-building-it.md) | Go types, each controller's steps, rules that are easy to get wrong, messages, the files to change in order, tests |
| [The trials](design/02-trials.md) | What was tried by hand, with every manifest and command, and what is still to try |

- [Goals](#goals)
- [Pools: failovers](#pools-failovers)
- [Components: copies](#components-copies)
- [What goes around a switch](#what-goes-around-a-switch)
- [Two primaries](#two-primaries)
- [Failing over and back](#failing-over-and-back)
- [What was tried](#what-was-tried)
- [API](#api)
- [Changes to placement](#changes-to-placement)
- [Milestones](#milestones)
- [Alternatives](#alternatives)
- [Open questions](#open-questions)

## Goals

- Move a pool to another region or cloud with one command, whether the first is lost or both are there.
- Have a database's copy take over, with the loss known and agreed to beforehand.
- Never have KubeVela itself make two primaries.
- Say before anything happens what will move, what takes over, what stays, and why.
- Go back the same way.

**Not goals:**

- Copying data. The database does that itself: KubeVela sets up both sides and says which is in charge.
- Sending visitors to the new place. That is [traffic](../../kep-cluster-infrastructure.md#traffic-to-a-pools-clusters), and a failover is not whole without it.
- Serving from several regions at once.
- A hub that survives its own region. Nothing here works while the hub is down, so it has to be somewhere else.
- Systems that sort it out by themselves over three or more clusters, such as a MongoDB replica set spread over regions. KubeVela must not interfere there.

## Pools: Failovers

```yaml
kind: ClusterPool
metadata: { name: web, namespace: vela-system }
spec:
  replicas: 3
  template:
    placementLabels: { pool: web }
    spec:
      mode: provision
      blueprintRef: { name: web }
      properties: { cluster: { region: eu-west-1 } }
      credential: { ... }
  failovers:                         # in order of preference
    - name: us-east
      replicas: 1                    # kept ready. 0 makes them when needed
      template:                      # only what differs
        spec:
          properties: { cluster: { region: us-east-1 } }
```

```mermaid
flowchart TD
    P["ClusterPool web<br/>active: primary"]
    P --> A
    P --> B
    subgraph A["primary: eu-west-1"]
        A1["web-1"]
        A2["web-2"]
        A3["web-3"]
    end
    subgraph B["failover us-east: 1 kept ready"]
        B1["web-us-east-1<br/>blueprint only"]
    end
    T["Applications"] -->|placed here| A
    T -.->|"copies only"| B
```

- **A standby is a cluster with its blueprint and nothing else on it**, but for copies. It has no `placementLabels`, so nothing lands there by accident.
- **It can be somewhere else altogether**: with a `blueprintRef` and a `credential` of its own it is on another cloud.
- **It is updated with the pool.** A `ClusterRollout` includes it, and a strategy can take standbys first by the label `clusterpool.core.oam.dev/standby`, as nobody is using them. One that keeps a copy is changed in place like any other. If the change needs a new cluster, it is passed over for its data. A strategy that takes standbys first therefore takes the copies first. A change to the pool's template reaches each place, within `updateStrategy` for each.
- **Autoscaling measures the active place only.** A failover starts from the size the pool had before.
- **The place that is left becomes the standby**, with as many clusters as the other had: 3 and 1 become 1 and 3. Clusters with data are kept: they count as part of that number, and any more of them stay on top of it.

### One command, two speeds

There is no switch for "planned" or "lost". Each old cluster is treated by whether it answers:

```mermaid
flowchart TD
    A["failover --to us-east"] --> B["Make clusters up to the pool's size.<br/>Open each one as it gets ready"]
    B --> C{"Does this old<br/>cluster answer?"}
    C -->|no| D["Closed as soon as one<br/>new cluster is open"]
    C -->|yes| E["Once the new place has the pool's size, copies take over.<br/>Closed after that"]
    D --> F["Kept as it is.<br/>Emptied when it answers again"]
    E --> G["Emptied"]
    F --> G
    G --> H["Shrunk to the standby size,<br/>but for clusters with data"]
```

If the new place can't grow, for a quota say, clusters that answer stay open, both places serve, and the status says what is wrong. Pointing the pool back at `primary` at any moment turns it around.

### How the two templates are put together

| | |
| --- | --- |
| `labels`, `placementLabels`, `properties`, `shared` | Merged key by key. A list is replaced |
| `credential` | Replaced whole. Merging one cloud's into another's would give neither |
| A `blueprintRef` of its own | The pool's `properties` and `shared` aren't taken over, as they are for the other blueprint's planes |

The pool's webhook puts them together, and refuses what isn't valid.

## Components: Copies

| Kind of component | Example | Its cluster is lost |
| --- | --- | --- |
| No data | A website | [Started elsewhere](../../kep-cluster-infrastructure.md#when-a-cluster-doesnt-answer), or in the new place |
| **One in charge, others follow** | Postgres | **Its copy takes over** |
| Sorts it out by itself | A MongoDB replica set over regions | Nothing for KubeVela to do |
| Data and no copy | A volume with files | Stays, or comes back from a backup by hand |

The Application's author asks for a copy where they already say where components go:

```yaml
components:
  - name: orders-db
    type: cloudnative-pg/v1alpha1/cluster
    properties:
      storage: { size: 20Gi }
      backup: { objectStore: orders-backups }     # in neither region
policies:
  - name: prod
    type: topology
    properties:
      clusterLabelSelector: { pool: web }
      components:
        - { name: orders-db, maxClusters: 1, copies: 1 }
```

The copy goes to a standby cluster of the pool's first failover, or, once the pool runs there, to its primary place. In a pool with no failovers it goes to another of its clusters, which covers losing one cluster. A type that can't keep a copy is refused, by name.

**It takes over when the pool fails over, or when somebody says so**, for a cluster that is lost or one that is to be given up. Placement never moves a component with a copy by itself, whatever labels its cluster loses, and a pool still never replaces a cluster with data on it. Moving a database to a new cluster, for an upgrade say, is then: give it a copy there, have that take over, and have the old side [made again elsewhere](design/01-building-it.md#replacing-a-cluster-with-a-database).

### What a component is told

A component is already rendered once for each cluster it goes to, and is told which. It is told its role the same way:

| Context | |
| --- | --- |
| `context.role` | `primary` or `copy`. Always there: without `copies`, it is `primary` |
| `context.failover` | Only with `copies`: |
| `context.failover.primary` | Who is in charge: its `cluster`, `namespace`, `term`, and what it [shares](#what-the-two-sides-know-of-each-other) |
| `context.failover.copies` | The copies, with the same |
| `context.failover.term` | A number that goes up at each switch, and each time a copy is made or deleted |
| `context.failover.made` | The term during which this side was made. It stays as it is when a copy takes over |
| `context.failover.planned` | Whether the old side answered, and handed over |
| `context.failover.handover` | On a planned switch: what the old primary gave, so that nothing is lost |

```cue
if context.role == "copy" {
	replica: {self: Me, primary: Other, source: Other}
	bootstrap: recovery: source: Other      // made from the primary's backup, never as a new database
}
```

The definition reports back whether a copy follows, how far behind it is, and whether it has to be made again. One that knows nothing of any of this is rendered as it is today.

### What keeps a copy a copy

**A copy never decides anything.** It becomes the primary only when KubeVela renders it again as one. If the hub is down, or the copy loses sight of the primary, it stays a copy. In Postgres that is a real read-only mode: it refuses every write.

| What could go wrong | What stops it |
| --- | --- |
| Both are told `primary` | The roles come from one record, which names one cluster |
| The copy is raised before the old one is lowered | The new role is not rendered until the old side says it has stopped. Where it doesn't answer, only once a person has agreed |
| The type knows nothing of roles, and would start a second, empty, database | The definition has to declare that it can keep a copy, or `copies` is refused |
| Nobody can say who is in charge: a lost record, a dry run | With `copies` asked for, that is an error. It never falls back to `primary` |
| A copy starts before there is a primary to follow | It isn't rendered until the primary is healthy, has shared what it shares, and says that it can be copied: its first backup is complete, say |
| Placement, the pool and a person all move it at once | Only one thing changes roles or where a copy is: a pass of its own in the Application's controller |
| The lost side comes back when all of it is long over | Each pass compares every side with the record, and tells one that is behind before it does anything else there |
| Something beside it acts as the primary: a scheduled backup, a migration Job | Traits read the same role. Components that go `with` it, or read it, go to the primary only |
| The copy runs, and quietly doesn't follow | Its health is whether it follows. If it doesn't, it isn't offered |

**Who is in charge is written down twice**: in the Application's status, and with the term on the objects in each cluster. If the status is lost, or the two disagree, KubeVela changes no roles and says so.

### What the two sides know of each other

Both get the same properties, as they are one component. What a copy can't know is what came of them on the other cluster. So the definition says what each side shares:

```cue
attributes: status: failover: share: {
	host:   "\(context.output.status.writeService).\(context.namespace)"
	folder: "\(context.name)-\(context.cluster)-\(context.failover.made)"
}

// and in the template
if context.role == "copy" {
	externalClusters: [{name: "primary", plugin: parameters: serverName: context.failover.primary.share.folder}]
}
```

- **It is written down while the primary is healthy.** A copy is rendered from the last known values when the primary doesn't answer, so it doesn't change or break just then. That is also why it isn't simply given the primary's `output`.
- **It is followed.** When a shared value changes, the other side is rendered again. After a switch the two change places.
- **It is never a credential.** Whoever may read the Application can read these. Passwords, keys and access to a bucket are named, as Configs or Secrets which each cluster has, and a value marked as sensitive is refused.

### The switch

```mermaid
sequenceDiagram
    participant K as KubeVela
    participant A as Old primary
    participant B as Copy
    participant W as What reads it
    alt The old one answers
        K->>A: you are a copy now
        A-->>K: stopped writing, and here is the handover
        K->>B: you are the primary, with this handover
        Note over A,B: A follows B from here on
    else It doesn't
        K->>B: you are the primary
        Note over B: Loses what it hadn't received
    end
    B-->>K: takes writes
    K->>W: here is its new address
    opt The lost one returns
        K->>A: you are a copy now
        A-->>K: can't follow
        Note over A: Has to be made again, which deletes what<br/>never got across: a person agrees
    end
```

## What Goes Around a Switch

**Roles are for what is, an Operation is for what is done.** KubeVela keeps the roles, because it renders the objects: an Operation that promoted a copy by itself would be undone by the next pass. An Operation does what isn't a state but an act. It has the shape of a [component migration](../2.15-operations/README.md), with one step in the middle that hands back to KubeVela:

```yaml
kind: OperationTemplate
metadata: { name: postgres-failover, namespace: vela-system }
spec:
  attach:
    scope: Component
    allowedComponentTypes: [cloudnative-pg/v1alpha1/cluster]
    hook:
      failover: {}                 # or failback: {}
      timeout: 5m
      onTimeout: Continue
  workflow:
    steps:
      - { name: hold-writes, type: pause-pooler, if: "context.failover.planned" }
      - { name: switch-off-old, type: stop-instances, if: "!context.failover.planned" }
      - { name: switch, type: switch-roles }       # KubeVela renders both sides again, and waits
      - { name: check, type: run-query }
      - { name: release, type: resume-pooler, if: "context.failover.planned" }
```

(The step types but `switch-roles` are examples, and how a step's `if` reads the context is to be settled.)

| | `hook.failover` | `hook.failback` |
| --- | --- | --- |
| When | The component's copy takes over | It returns to the pool's `primary` place |
| The old side | May not answer | Answers, and the copy there has caught up |
| Typical steps | Switch the old side off, switch roles, check | Hold writes, switch roles, let writes go on |
| Hurry | Yes: `onTimeout: Continue` | None: it can wait for an approval or a quiet hour |
| No such template | KubeVela only switches the roles | The `failover` one runs, with `planned` true |

- **Nobody runs either by hand.** A person fails the pool or the component over, and KubeVela runs the template, so that the roles and the steps can't part.
- **It runs on the hub**, since the old cluster may not answer.
- **If it fails before `switch-roles`** no role has changed, and somebody restarts or skips it, as with any hook. **After it**, the new primary stays in charge: roles never go back by themselves.
- A pool without `failovers` has no place to return to, so there it is always a `failover`.
- A database that is promoted by commands and not by its manifest has them here.
- What a pool needs once, such as one DNS change, is for the [pool's own Operations](../../kep-cluster-infrastructure.md#operations-a-pool-waits-for).

## Two Primaries

KubeVela can't stop a side it can't reach. If a region is cut off and not down, its database goes on taking writes from whoever still gets to it, and those are lost later.

| What helps | |
| --- | --- |
| One address for visitors, turned away from the old side **before** the copy takes over | Needs [traffic](../../kep-cluster-infrastructure.md#traffic-to-a-pools-clusters). Until then somebody does it by hand, and the preview says so |
| Switching the old side off through the cloud's API, which may work when the cluster doesn't answer | A step in the `failover` Operation, where somebody writes one |
| A person decides | A switch that may lose data never starts by itself |

**A hub restored from a backup** can have a record from before the last switch. If the cluster in charge doesn't answer just then, and the other side was never told of that switch, nothing contradicts the record, and KubeVela would make the old side a primary. Whoever restores a hub has to compare the clusters with the record before it is let loose.

## Failing Over and Back

```
$ vela cluster pool failover web --to us-east

  Pool web: primary -> us-east

  us-east       1 cluster ready, 2 to create
  primary       3 clusters not answering for 4m. They are kept

  Moves         shop/website, shop/api
  Takes over    shop/orders-db      on web-us-east-k4d9t
                loses the writes since 10:42:07, 27s before web-x7k2p stopped answering
  Stays         shop/uploads        has data, and keeps no copy
  Won't follow  ops/dashboard       names its clusters: web-x7k2p

  web-x7k2p can't be told to stop. If it is still running, it still takes writes:
  send no visitors there before you go on.

  Move the pool, and lose those writes? (y/N)
```

| | |
| --- | --- |
| **Who may** | Whoever may change the pool and shrink it, as clusters go. Agreeing to lose a component's writes takes more, and [how much is a setting](design/01-building-it.md#who-may-agree-to-a-loss): by default `operate-irreversible` on its Application, which a project's admins have and its developers don't. Those where the person may not are listed, and wait for somebody who may. An on-call person assumes a role for it |
| **In a script** | `--yes` doesn't agree to losing writes. That takes `--accept-data-loss` |
| **By itself** | Off, unless the pool sets `failoverAfter`. It then moves only from `primary`, if no cluster there answers and a ready standby does, and it waits for a person where a component has a copy |
| **Going back** | Always a person. The side that was lost is made again as a copy and catches up well before |
| **Practising** | The same command, with both places there |

## What Was Tried

Postgres 18 under CloudNativePG 1.31, one instance on each side, with a client outside both writing about 40 rows a second. The primary's cluster was killed outright, and the copy was told to take over without anything from the old side:

| How the copy follows | Writes lost | Clients could write again after |
| --- | --- | --- |
| Through a bucket, sent every 5 minutes (the default) | The last 4 min 33 s, 12,241 rows | 3.8 s |
| Through a bucket, sent every 30 seconds | The last 27 s, 1,253 rows | 2.2 s |
| Directly | None | 3.0 s |

Each is one run, on k3d and by hand, with nothing in KubeVela. Both bucket runs were stopped just before the next send, which is the worst moment. The times start at the kill and leave out what takes longest in practice, which is somebody deciding. Both clusters were on one machine, so copying directly had no distance to cover: between regions, the last moments of writes would be lost.

| # | Found | So |
| --- | --- | --- |
| 1 | The old primary takes writes again when its region returns. In one run it did so 20 s after the return, and stopped 4 s after it was told that it is a copy, which was held back until 35 s. Left alone it doesn't stop | [Two primaries](#two-primaries), until the hub gets through |
| 2 | The old side can't rejoin, even when nothing was lost: it writes a little as it starts, and its history then parts from the new primary's | It is always made again as a copy, which took about 20 s for a small database |
| 3 | CloudNativePG calls the old side "in healthy state" while its Postgres is stopped, or runs and follows nothing | Health has to come from whether the copy follows |
| 4 | A copy made again can't use its old folder in the bucket: "Expected empty archive" | Each side has a folder of its own, named by its cluster and by when it was made, and shared |
| 5 | The writes that were lost are still on the old side's disk, until it is made again | Making it again deletes data, so a person agrees |
| 6 | The copy sets the application's password from its own Secret when it takes over. For copying directly, it also needs new keys each time the other side is made again | No password has to travel. The keys are a reason to begin with a bucket |

**Through a bucket comes first**, sent every 30 seconds: it needs no network between the regions, and the bucket is a backup as well. Copying directly comes later, as a parameter. A planned move was tried too, directly, from one cluster to a new one on a later Kubernetes: no acknowledged write was lost, and writes stood still twice, for 9 and 15 seconds. It took a network between the two, and an address for the database that belonged to neither.

**To find out before building on it:**

1. Can the hub tell how far behind a copy is, through a bucket?
2. Does a planned switch through a bucket lose nothing?
3. Do the roles in a manifest do all of it: does a copy start as one, refuse writes, stay one when the primary or the hub is gone, and take over when told?

Whether the MySQL and Valkey addons can do the same is not looked into.

## API

**ClusterPool**

| Field | Default | Meaning |
| --- | --- | --- |
| `spec.failovers[].name` | required | Used in the command and in the names of its clusters. `primary` is taken |
| `spec.failovers[].replicas` | 0 | Clusters kept ready while it is a standby |
| `spec.failovers[].template` | the pool's | What differs: `labels`, `placementLabels`, `spec.blueprintRef`, `spec.properties`, `spec.shared`, `spec.credential` |
| `spec.active` | `primary` | Where the pool should run. The command sets it. It is best left out of Git, as `replicas` is under an autoscaler |
| `spec.failoverAfter` | unset: never | Fails over by itself after no cluster has answered for this long |
| `status.active` | | Where it runs now. It differs from `spec.active` while it moves |
| `status.places[]` | | For each place, `primary` too: ready, wanted, and what holds it up |

The template of a failover needs a type of its own: `SpokeClusterSpec` has defaults, such as `mode: connect`, which the API server would fill into a partial one. Its clusters carry the label `clusterpool.core.oam.dev/failover: us-east`. Those of `primary` carry none, so adding `failovers` to a pool replaces nothing.

**Topology policy:** `components[].copies`, 0 by default. **ComponentDefinition:** `attributes.status.failover`, with `share` and `status`. **Application status:** in `placements[]`, `clusters` has the primary's cluster, as today, beside `term`, `made`, `copies[]` with how far behind each is, `shared` and `switch`. **Application annotations**, by which somebody asks: `app.oam.dev/fail-over`, `app.oam.dev/accept-data-loss`, `app.oam.dev/rebuild-copy`, `app.oam.dev/set-primary`. **OperationTemplate:** `attach.hook.failover`, `attach.hook.failback`. **Steps:** `switch-roles`.

## Changes to Placement

Six things in how pools and placement work today would stop a failover:

| # | Now | Needed |
| --- | --- | --- |
| 1 | A component may not leave a cluster that no longer suits it while there may be data there, and one that doesn't answer counts as having data. The deploy stops | In a lost region that refuses every Application. The rule below, for clusters that a failover closes |
| 2 | Applications leave a pool's cluster only when it is removed | A state in which it is closed, and kept |
| 3 | "Was never opened to Applications" is how a cluster is known to have no data | A closed one stays marked as opened before, and a standby counts as in use, since a copy may be on it |
| 4 | A component is placed on clusters that have the labels its topology asks for | One with a copy stays where the record says, and its standby has no such labels |
| 5 | Any volume in the namespace counts as every component's data, so a website beside a database is held too | [Whose it is](design/01-building-it.md#placing) is looked up. One that nobody can be matched to still counts for all |
| 6 | A component that placement moves is deleted where it was, once it is up elsewhere | The old side of a switch becomes the copy, and is never deleted by itself |

| On a cluster that a failover closes, a component that | |
| --- | --- |
| Has a copy where the pool goes | Has it take over, before the cluster is closed |
| Has a copy somewhere else | Stays, and is named |
| Had no data of its own there when last looked at | Moves |
| Has data there and no copy, or was never looked at | Stays, and is named. The others still move |
| Reads one that stays | Stays with it |
| Runs on every cluster | Runs on the new ones. What it has on the old one goes when that answers, or stays if it has data |
| Has `startElsewhereAfter: never`, and its cluster doesn't answer | Stays: it must never run twice |

`app.oam.dev/move-off` has one that stays go all the same, and it starts empty. `$(component.db.placements())` gives the primary only.

## Milestones

| # | | Done when |
| --- | --- | --- |
| 0 | The three trials | Each has an answer, and this KEP is corrected by them |
| 1 | `failovers`: standbys made and kept | A change to the pool's template reaches both places, and adding `failovers` replaces nothing |
| 2 | Moving a pool: closed and kept, the two speeds, turning around | Components without data move and come back |
| 3 | `copies`: roles, terms and what is shared | A copy follows, and nothing makes it a primary |
| 4 | The switch: lost, planned, and the lost side returning | Every acknowledged write is counted |
| 5 | `failover` and `failback` hooks | |
| 6 | The Postgres definition | |
| 7 | CLI and VelaUX | |
| 8 | `failoverAfter` | |

A cluster known not to answer has to be passed over at once before 4: with one frozen cluster in the Cluster KEP's prototype, each pass over an Application on it took about 50 seconds, all of it downtime here.

## Alternatives

**A pool for each place, and a pool over them.** Drafted before, with a weight and a minimum for each. Two pools with the same `placementLabels` already give Applications the clusters of both. A pool over them would add an exact split and one limit for all, for much more to understand.

**All of a takeover in an Operation.** It would still need KubeVela to know the roles, or the next pass would undo it. Then most of the Operation is gone.

**`copies` on the pool.** Whoever owns the database knows whether it needs one, and what loss is acceptable. The pool's owner doesn't.

**Going back by itself** once `primary` is healthy. It can go back and forth, and each time writes stand still.

## Open Questions

- [Building it](design/01-building-it.md#three-things-that-act) has roles change outside the Application's workflow, so that one that waits for an approval doesn't hold up a database. What goes with the component, or reads it, still follows by the workflow. Is that right for both?
- There is one copy, on the first place that isn't the primary's. A pool that goes to another leaves the component where it is, named, until its copy was made there by hand.
- **Clusters with a database may stay on old versions**, as a person has to start each move and nobody may. Should an upgrade have the copy take over by itself? [The concern, and what would have to hold](design/01-building-it.md#replacing-a-cluster-with-a-database). To be decided once the switch was run on real clusters.
- A component with a copy needs an Application with only one topology, and can't read others. Both could be lifted later, for more to get wrong.
- Two pools that fail over together, one with the databases and one with what uses them.
- Whether `copies` may name where they go, by labels.
- Reading from a copy: `$(component.db.copies())`?
- Which step types KubeVela ships for holding writes and switching a side off.

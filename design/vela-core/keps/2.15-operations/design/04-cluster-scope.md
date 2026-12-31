# Design 04: Cluster Scope

**Status:** Built in the prototype, on the Cluster KEP's `SpokeCluster`. It is secondary to the case [KEP-2.15](../README.md) argues for, and shares its machinery.

**Companion to:** [KEP-2.15](../README.md), in particular [Attachment](../README.md#attachment) and [Execution Model](../README.md#execution-model).

> **TL;DR**
> - A scope for operations whose subject is one cluster, not a Component or an Application.
> - The target is a `SpokeCluster`. The Operation is in its namespace, and runs in that cluster.
> - The context loses everything about an Application, and gains `context.spokeCluster`.
> - It needs no permission model of its own: the target gate and the cluster gate are one check.
> - KubeVela runs one before a cluster [is removed](../README.md#removing-a-cluster) or [moves to a later version of its blueprint](../README.md#upgrading-a-cluster).

## The case

A procedure whose subject is a cluster has no Component or Application to attach to: rotate its certificates, take an audit log off it, check that it is ready for the next version of its network plane.

`WorkflowRun` is the obvious home and cannot be it. It runs per instance, where its controller is, with no path from a joined cluster back to the hub. The hub orchestration, the identity model and the run to completion already exist in an `Operation`.

A template of scope [`None`](../README.md#scope-none-the-unattached-case) with a `clusterSelector` comes close, and is still the one for a sweep over many clusters. What it can't do is say that the cluster is the subject:

| | `None`, with `spec.clusters` | `Cluster` |
|---|---|---|
| Clusters | any number, one workflow each | one |
| What a step knows of it | its name and Kubernetes version | `context.spokeCluster`: labels, platform, blueprint, planes and Applications too |
| Two at once on one cluster | both run | the second waits |
| A cluster joined with no `SpokeCluster`, and the hub | yes | no |
| A [hook](../README.md#hooks) | never | removal and upgrade |

```mermaid
flowchart TD
    Q{"What is it about?"}
    Q -->|"one cluster"| C["scope: Cluster<br/>target: eu-west"]
    Q -->|"every cluster in a region"| N["scope: None<br/>clusters: eu-west, eu-central"]
    Q -->|"what runs on a cluster"| A["scope: Component or Application<br/>clusters: eu-west"]
```

## Shape

```yaml
apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata: {name: record-cluster, namespace: vela-system}
spec:
  attach:
    scope: Cluster
    clusterSelector: {matchLabels: {env: prod}}
  runAs: {serviceAccountName: op-cluster-reader}
  workflow:
    steps:
      - name: record-on-hub
        type: apply-object
        properties:
          cluster: local                    # explicit, or it goes to the target
          value:
            apiVersion: v1
            kind: ConfigMap
            metadata: {name: "about-$(context.spokeCluster.name)", namespace: vela-system}
            data:
              version: "$(context.spokeCluster.kubernetesVersion)"
              blueprint: "$(context.spokeCluster.blueprint.version)"
---
apiVersion: core.oam.dev/v2alpha1
kind: Operation
metadata: {name: record-eu-west, namespace: vela-system}
spec:
  template: record-cluster
  target: {kind: Cluster, name: eu-west}
```

From the CLI, `vela op run record-cluster --cluster-target eu-west`. In VelaUX it is on the cluster's own Operations tab.

- **The target fixes where it runs.** `spec.clusters` is left out, or names the target alone. Anything else is refused.
- **`clusterSelector` is matched against the `SpokeCluster`'s labels.** A cluster it doesn't select is refused as a target.
- **It can't dispatch.** A cluster has no components of its own, and its Applications have their own people. A step that has to reach them reads `context.spokeCluster.applications` and says what it found.
- **Pools and planes may name one.** What a `ClusterPool` runs as a cluster joins, updates or leaves, and what a plane's trigger starts, takes a template of scope `Cluster` or `None`, and no hook.

## Why `SpokeCluster` and not `VirtualCluster`

`VirtualCluster` is what cluster-gateway shows for any joined cluster, and it is what [permission is asked on](../README.md#may-the-invoker-act-on-the-target-there). It is a view, so nothing can hold it, and it has no version, blueprint or status to read. `SpokeCluster` is an object of its own, with all three and a finalizer to wait on. A cluster that has only a `VirtualCluster` can still be reached with scope `None`.

## Context

`context.spokeCluster` is described with the [other surfaces](../README.md#context-surfaces). It isn't called `context.cluster`, because that is the name of the cluster a step runs in, everywhere in KubeVela, and has to stay a string.

`context.clusterVersion` and the `context.operation*` keys are there as in every scope. Nothing about an Application or a component is.

## Permissions

Nothing specific to the scope is needed. [KEP-2.15's gates](../README.md#may-the-invoker-act-on-the-target-there) apply:

| | Component, Application | Cluster |
|---|---|---|
| act on the target | `operate` on the `Application` | the cluster *is* the target |
| run the procedure | `invoke` on the `OperationTemplate` | unchanged |
| run it there | `operate` on each `VirtualCluster` | the same check, now doing both jobs |
| coarse gate | `create` on `operations` in the namespace | unchanged |

```yaml
kind: ClusterRole
rules:
  - apiGroups: ["cluster.core.oam.dev"]
    resources: ["virtualclusters"]
    resourceNames: ["eu-west"]
    verbs: ["operate"]
```

The `runAs` account's own RBAC inside the cluster is the enforcement underneath, as in every other scope.

## What this does not do

**Collect from many clusters, then write one summary.** One Operation is about one cluster, and with `None` each workflow writes its own row: nothing carries their results to a step on the hub. A reduce step is a design with failure semantics of its own, principally what a summary of eight clusters in ten means. It is not proposed here.

## The risk worth naming

KEP-2.15 argues that Day 2 knowledge belongs with the component, and attachment is what makes that argument. The danger is that this scope becomes the easy way out: an author who can't be bothered to model attachment writes `scope: Cluster` and passes the component as a parameter.

Two things hold it in check. Choosing this scope costs the author every key about a component, so a procedure that really is about one is worse to write this way. And `scope` is mirrored into a label, so "how many of our templates are about clusters" is a query rather than an audit.

## Open questions

1. **What a cluster excluded while its run is going means.** `clusterSelector` is resolved at admission, and a label can change while a long operation is suspended. The run goes on today.
2. **Whether aggregation belongs here later.** If it does, this design should not foreclose it.

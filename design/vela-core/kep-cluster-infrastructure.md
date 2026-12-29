# KEP: Cluster Infrastructure Abstraction

**Authors**: Anoop Gopalakrishnan
**Status**: Draft
**Created**: 2025-12-24
**Last Updated**: 2026-03-25

## Table of Contents

- [Introduction](#introduction)
  - [The Problem](#the-problem)
  - [The Orchestration Gap](#the-orchestration-gap)
  - [The Approach](#the-approach)
  - [CRDs Introduced](#crds-introduced)
  - [How They Fit Together](#how-they-fit-together)
  - [What Is Built](#what-is-built)
- [Prerequisites and Architecture Overview](#prerequisites-and-architecture-overview)
  - [Prerequisites](#prerequisites)
  - [Architecture Overview](#architecture-overview)
  - [Bootstrap Sequence](#bootstrap-sequence)
  - [What Lives Where](#what-lives-where)
  - [Provisioning Controller Flexibility](#provisioning-controller-flexibility)
  - [VelaRuntime ClusterPlane](#velaruntime-clusterplane)
  - [Definition Distribution to Spoke Clusters](#definition-distribution-to-spoke-clusters)
- [Background](#background)
  - [The Problem with Application-Centric Only](#the-problem-with-application-centric-only)
  - [What Platform Teams Need](#what-platform-teams-need)
  - [Relationship to Existing Multi-Cluster Architecture](#relationship-to-existing-multi-cluster-architecture)
  - [Controller Ownership Model (Circular Reference Prevention)](#controller-ownership-model-circular-reference-prevention)
- [Goals](#goals)
- [Non-Goals](#non-goals)
- [Proposal](#proposal)
  - [Core CRDs](#core-crds)
    - [SpokeCluster (hub-side handle)](#spokecluster-hub-side-handle)
    - [Cluster](#1-cluster)
    - [ClusterPlane](#2-clusterplane)
    - [ClusterPlane Versioning Strategy](#clusterplane-versioning-strategy)
    - [ClusterPlaneRevision CRD](#clusterplanerevision-crd)
    - [Cross-Cluster Dependency Handling](#cross-cluster-dependency-handling)
    - [Shared Infrastructure](#shared-infrastructure)
    - [ClusterPlane Workflow and Deployment Order](#clusterplane-workflow-and-deployment-order)
    - [ClusterBlueprint](#3-clusterblueprint)
    - [ClusterBlueprint Versioning Strategy](#clusterblueprint-versioning-strategy)
    - [Version Constraint Resolution](#version-constraint-resolution)
    - [ClusterBlueprintRevision CRD](#clusterblueprintrevision-crd)
    - [ClusterRollout](#4-clusterrollout)
    - [ClusterRolloutStrategy](#5-clusterrolloutstrategy)
    - [ClusterPool](#6-clusterpool)
      - [Operations a Pool Waits For](#operations-a-pool-waits-for)
      - [Failovers](#failovers)
      - [Several Regions at Once](#several-regions-at-once)
      - [Losing a Region](#losing-a-region)
      - [Looking Up a Pool's Clusters](#looking-up-a-pools-clusters)
      - [Traffic to a Pool's Clusters](#traffic-to-a-pools-clusters)
    - [Maintenance Window Enforcement](#maintenance-window-enforcement)
  - [Cluster Lifecycle Management](#cluster-lifecycle-management)
    - [Mode 1: Provision](#mode-1-provision---create-new-cluster)
      - [Which Clusters Each Component Goes To](#which-clusters-each-component-goes-to)
    - [Mode 2: Adopt](#mode-2-adopt---connect-to-existing-cluster)
    - [Mode 3: Connect](#mode-3-connect---manage-existing-cluster)
    - [Cluster Lifecycle Phases: clusterInit, planeProvisioning, healthValidation](#cluster-lifecycle-phases-clusterinit-planeprovisioning-healthvalidation)
    - [ClusterProviderDefinition](#clusterproviderdefinition)
  - [Definition Types](#definition-types)
    - [Definition Scope Model](#definition-scope-model)
    - [Definition Resolution for ClusterPlane](#definition-resolution-for-clusterplane)
    - [Infrastructure ComponentDefinition](#infrastructure-componentdefinition)
    - [Infrastructure TraitDefinition](#infrastructure-traitdefinition)
    - [Infrastructure PolicyDefinition](#infrastructure-policydefinition)
    - [Infrastructure WorkflowStepDefinition](#infrastructure-workflowstepdefinition)
  - [Workflow and Rollout](#workflow-and-rollout)
  - [Multi-Tenancy and Team Ownership](#multi-tenancy-and-team-ownership)
    - [Who May Do What](#who-may-do-what)
    - [Platform People's Access on Clusters](#platform-peoples-access-on-clusters)
  - [Health Checking and Observability](#health-checking-and-observability)
    - [Health Hierarchy](#health-hierarchy)
    - [ObservabilityProviderDefinition](#observabilityproviderdefinition)
    - [Health Check Configuration](#health-check-configuration-in-clusterplane)
  - [Drift Detection and Remediation](#drift-detection-and-remediation)
    - [Drift Detection CLI](#drift-detection-cli)
    - [What-If Blueprint Comparison](#what-if-blueprint-comparison)
    - [Fleet-Wide Drift Analysis](#fleet-wide-drift-analysis)
    - [Drift Exceptions](#drift-exceptions)
- [Use Cases](#use-cases)
- [Edge Cases and Considerations](#edge-cases-and-considerations)
- [API Reference](#api-reference)
- [Implementation Plan](#implementation-plan)

---

## Introduction

### The Problem

KubeVela's `Application` CRD excels at deploying workloads, but it assumes clusters are already provisioned and configured. In practice, platform teams must manage a complex stack of infrastructure _beneath_ the application layer — networking (CNI, ingress, service mesh), security (OPA, cert-manager, network policies), observability (Prometheus, Grafana, logging), and the clusters themselves (VPC, EKS/GKE, node pools). Today, this is stitched together with a mix of Terraform, Helm charts, GitOps tools, and custom scripts, each solving one piece without a unifying model for:

1. **Composability** — Combining networking + security + observability into a coherent cluster specification
2. **Team ownership** — Letting the networking team own their layer independently from the security team
3. **Versioned rollouts** — Rolling out infrastructure changes progressively (canary, wave-based) across a fleet, not all-or-nothing
4. **Cross-cluster dependencies** — Sharing cloud resources (VPC, IAM) across clusters and wiring outputs between layers

> **Positioning:**
>
> 1. KubeVela does **not** provision clusters directly
> 2. KubeVela orchestrates **composition + ordering + rollout + ownership** across clusters and infrastructure layers
> 3. Provisioning is delegated to CAPI / Crossplane / Terraform / KRO / cloud-native operators (pluggable)

### The Orchestration Gap

Cluster provisioning tools exist. Cloud resource management tools exist. What's missing is the orchestration layer that composes them:

| Problem                                | Existing Solutions                             | This KEP's Role         |
| -------------------------------------- | ---------------------------------------------- | ----------------------- |
| **Cluster provisioning**               | CAPI, Crossplane, Terraform, KRO               | Delegate to these tools |
| **Cloud resource management**          | ACK (AWS), Config Connector (GCP), ASO (Azure) | Delegate to these tools |
| **Fleet blueprint composition**        | Gap (duct-taped together)                      | **Solve**               |
| **Team-owned infrastructure slices**   | Gap (no clear boundaries)                      | **Solve**               |
| **Rollout orchestration across fleet** | Gap (app-level only via Argo/Flagger)          | **Solve**               |
| **Cross-cluster dependencies**         | Gap (manual wiring)                            | **Solve**               |

KubeVela's job is to sequence components, gate rollouts, enforce ownership boundaries, and aggregate status across the fleet — not to replace the underlying infrastructure controllers:

| Example Definition     | Delegates To     | KubeVela Does NOT             |
| ---------------------- | ---------------- | ----------------------------- |
| Wraps tf-controller    | tf-controller    | Run Terraform or manage state |
| Wraps Crossplane XR    | Crossplane       | Call cloud APIs directly      |
| Wraps CAPI resources   | Cluster API      | Provision machines            |
| Wraps KRO instances    | KRO              | Manage resource graphs        |
| Wraps ACK resources    | ACK              | Call AWS APIs                 |
| Wraps Config Connector | Config Connector | Call GCP APIs                 |
| Wraps ASO resources    | ASO              | Call Azure APIs               |

### The Approach

This KEP extends OAM's abstraction model to cluster infrastructure by introducing a layered composition model:

- A **SpokeCluster** is the hub-side handle for a managed cluster: the fleet object an operator lists on the hub (`kubectl get spokeclusters`) and the dispatcher that hands a blueprint revision down to a spoke. The hub owns the SpokeCluster and learns spoke state by querying the spoke on demand, not by receiving pushes from it.

- A **Cluster** is the spoke-side, self-reconciling representation of that managed cluster. The spoke runs `vela-cluster-core`, which reconciles the dispatched `ClusterBlueprint` into a `Cluster` and keeps it converged locally. Reconciliation runs entirely on the spoke and never calls back to the hub, so it keeps going even while the hub is offline. Each cluster moves through lifecycle phases: the spoke installs the foundational controllers and charts the planes depend on (`clusterInit`), the spoke applies its blueprint by provisioning each `ClusterPlane` the blueprint declares (`planeProvisioning`), and an acceptance and health gate runs before the cluster is marked ready (`healthValidation`).

- A **ClusterPlane** is a composable infrastructure layer owned by a team: for example, a networking plane (Cilium, CoreDNS, ingress), a security plane (OPA, cert-manager), or an observability plane (Prometheus, Grafana). Each plane has its own components, versioning, health checks, and outputs. A plane is a template: it makes nothing until a cluster follows a blueprint that has it.

- A **ClusterBlueprint** composes multiple ClusterPlanes into a complete cluster specification. It defines which planes make a cluster and which run on it, their dependency ordering, and version constraints. Blueprints are immutable once published — changes create new revisions.

- A **SharedInfrastructure** is something that several clusters use and none of them owns, such as a region's VPC. Its plane is written inside it and set up once, on the hub. Clusters name the ones they use.

- A **ClusterRollout** moves the clusters that follow a blueprint to one of its versions, or starts other rollouts that do, and keeps the record of it. A **ClusterRolloutStrategy** is how one goes, as workflow steps that many rollouts can use.

Infrastructure definitions reuse the existing KubeVela definition CRDs (`ComponentDefinition`, `TraitDefinition`, etc.) with a scope annotation (`definition.oam.dev/scope: cluster`) to distinguish them from application definitions. Existing tooling, RBAC, and the definition revision system work unchanged.

### CRDs Introduced

**Core CRDs:**

| CRD                            | Description                                                                                |
| ------------------------------ | ------------------------------------------------------------------------------------------ |
| **`SpokeCluster`**             | Hub-side handle for a managed cluster: fleet listing and blueprint dispatcher, one per spoke |
| **`Cluster`**                  | Spoke-side, self-reconciling representation of a cluster, built from the dispatched blueprint |
| **`ClusterPlane`**             | A composable infrastructure layer owned by a team (e.g., networking plane, security plane) |
| **`ClusterPlaneRevision`**     | Immutable snapshot of a ClusterPlane at a specific version                                 |
| **`ClusterBlueprint`**         | A complete cluster specification composed of multiple ClusterPlanes                        |
| **`ClusterBlueprintRevision`** | Immutable snapshot of a ClusterBlueprint at a specific version                             |
| **`ClusterRollout`**           | Moves the clusters that follow a blueprint to a version of it, or starts other rollouts, and keeps the record |
| **`ClusterRolloutStrategy`**   | Workflow steps that rollouts go by                                                         |
| **`ClusterPool`**              | A number of clusters made from one template, sized by hand or by load, each a `SpokeCluster` |
| **`SharedInfrastructure`**     | Infrastructure that several clusters use and none owns, set up once on the hub |
| **`ClusterRolloutCheckpoint`** | Deferred, with maintenance windows in rollouts                                             |

**New Definition CRDs (Extensibility):**

| CRD                                   | Description                                                      |
| ------------------------------------- | ---------------------------------------------------------------- |
| **`ClusterProviderDefinition`**       | Defines cloud provider integration for cluster provisioning      |
| **`ObservabilityProviderDefinition`** | Defines observability provider types (Prometheus, Datadog, etc.) |

**Existing Definition CRDs Extended with Scope Annotation (`definition.oam.dev/scope: cluster`):**

Existing KubeVela definition CRDs are reused with a scope annotation (see [Definition Scope Model](#definition-scope-model)):

| Existing CRD                 | Infrastructure Role (with `scope: cluster`)                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| **`ComponentDefinition`**    | Defines component types for ClusterPlanes (e.g., `helm-release`, `kustomization`, `k8s-objects`) |
| **`TraitDefinition`**        | Defines trait types for ClusterPlanes (e.g., `resource-quota`, `namespace-labels`)               |
| **`PolicyDefinition`**       | Defines policy types for ClusterPlanes (e.g., `apply-order`, `health-check`)                     |
| **`WorkflowStepDefinition`** | Defines workflow steps for cluster lifecycle (e.g., `apply-plane`, `validate-plane`, `suspend`)  |

**Runtime CRDs:**

| CRD                         | Description                                                       |
| --------------------------- | ----------------------------------------------------------------- |
| **`ObservabilityProvider`** | Instance of an observability provider with connection details     |
| **`ClusterDriftReport`**    | Report of detected drift between desired and actual cluster state |
| **`ClusterDriftException`** | Allowlist for expected drift that should not trigger alerts       |

---

### How They Fit Together

```mermaid
flowchart LR
    subgraph write["Written by platform teams"]
        PL["ClusterPlane<br/>one layer, one team"]
        BP["ClusterBlueprint<br/>planes, in order"]
        ST["ClusterRolloutStrategy<br/>steps to go by"]
    end
    subgraph hub["Kept by the hub"]
        SI["SharedInfrastructure<br/>a VPC, a DNS zone"]
        PO["ClusterPool<br/>how many clusters"]
        SC["SpokeCluster<br/>one for each cluster"]
        RO["ClusterRollout<br/>one move to a version"]
    end
    CL[("The real cluster")]
    AP["Application"]

    PL -->|published version| BP
    BP -->|followed by| SC
    ST -->|taken by| RO
    RO -->|assigns a version to| SC
    PO -->|makes and removes| SC
    SI -->|its outputs are read by| SC
    SC -->|provisions, connects, sets up| CL
    AP -->|placed by labels and planes| CL
```

| To change | You change | What moves it |
| --- | --- | --- |
| What runs on clusters | A plane, then the blueprint that has it | A `ClusterRollout` |
| How many clusters there are | A pool's `replicas` or its autoscaling | The pool |
| One cluster | Its `SpokeCluster` | At once |
| What several clusters share | The `SharedInfrastructure` | At once, and the clusters that read it follow |

### What Is Built

A proof of concept was built on this design. Each section says what was proved, and on what.

| Part | State |
| --- | --- |
| `SpokeCluster`, planes, blueprints, shared infrastructure, provisioning | Built, proved on k3d with vClusters. Nothing has run against a real cloud |
| Rollouts, strategies, rollouts of rollouts | Built, proved on k3d |
| Pools: scaling, replacement, held by minimums and by data | Built, proved on k3d. Autoscaling was not tried on the present engine |
| VelaUX pages and the [CLI](#as-built) | Built |
| [Platform people's access on clusters](#platform-peoples-access-on-clusters) | Built, proved on k3d |
| [Placement by component](#which-clusters-each-component-goes-to) | Built and proved on k3d, VelaUX included |
| [Operations a pool waits for](#operations-a-pool-waits-for), [failovers](#failovers), [looking up a pool's clusters](#looking-up-a-pools-clusters) | Proposed |
| [Losing a region](#losing-a-region) with a database in it | Proposed. The database's part was tried by hand on k3d |
| [Several regions at once](#several-regions-at-once) | Later |
| The spoke-side `Cluster`, adopting, drift reports, maintenance windows, observability providers | Deferred |

---

## Prerequisites and Architecture Overview

### Prerequisites

Before using the CRDs defined in this KEP, the following must be in place:

| Prerequisite             | Description                                                                           | Responsibility                                                                           |
| ------------------------ | ------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| **Hub Cluster**          | A Kubernetes cluster that serves as the management/control plane                      | Platform team bootstraps using Terraform, eksctl, cloud console, CAPI, or any other tool |
| **KubeVela Installed**   | vela-core and cluster-gateway installed on the hub cluster                            | `vela install` or Helm chart                                                             |
| **Cloud Credentials**    | Credentials for cloud providers where spoke clusters will be provisioned or connected | Stored as Secrets in hub cluster                                                         |
| **Network Connectivity** | Hub cluster must be able to reach spoke cluster API servers                           | VPC peering, transit gateway, or public endpoints                                        |

> **Important**: KubeVela does NOT bootstrap the hub cluster. The hub cluster is created and configured using your existing infrastructure-as-code tooling (Terraform, Pulumi, eksctl, gcloud, az cli, cloud console, etc.). Once the hub exists, KubeVela is installed on it, and then the CRDs in this KEP can be used to manage the fleet.

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                           HUB-SPOKE ARCHITECTURE                                 │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ┌─────────────────────────────────────────────────────────────────────────┐    │
│  │                     HUB / MANAGEMENT CLUSTER                             │    │
│  │                                                                          │    │
│  │   Bootstrapped externally via:                                           │    │
│  │   • Terraform / Pulumi / CloudFormation                                  │    │
│  │   • eksctl / gcloud / az aks create                                      │    │
│  │   • Cloud Console (AWS/GCP/Azure)                                        │    │
│  │                                                                          │    │
│  │   ┌──────────────────────────────────────────────────────────────────┐   │    │
│  │   │  KubeVela Components (installed on hub)                          │   │    │
│  │   │                                                                  │   │    │
│  │   │  • vela-core controller                                          │   │    │
│  │   │  • cluster-gateway (multi-cluster connectivity)                  │   │    │
│  │   │  • SpokeClusterController (this KEP)                             │   │    │
│  │   │  • ClusterPlaneController (this KEP)                             │   │    │
│  │   │  • ClusterBlueprintController (this KEP)                         │   │    │
│  │   │  • ClusterRolloutController (this KEP)                           │   │    │
│  │   └──────────────────────────────────────────────────────────────────┘   │    │
│  │                                                                          │    │
│  │   ┌──────────────────────────────────────────────────────────────────┐   │    │
│  │   │  CRDs on the hub (Cluster is spoke-resident)                     │   │    │
│  │   │                                                                  │   │    │
│  │   │  • SpokeCluster           (hub handle, one per spoke)            │   │    │
│  │   │  • ClusterPlane      (infrastructure layers)                     │   │    │
│  │   │  • ClusterBlueprint  (composed specifications)                   │   │    │
│  │   │  • ClusterRollout    (progressive rollout state)                 │   │    │
│  │   │  • *Definition CRDs  (extensibility)                             │   │    │
│  │   └──────────────────────────────────────────────────────────────────┘   │    │
│  │                                                                          │    │
│  │   ┌──────────────────────────────────────────────────────────────────┐   │    │
│  │   │  Optional: Provisioning Controllers (delegated)                  │   │    │
│  │   │                                                                  │   │    │
│  │   │  • Crossplane (for cloud resources)                              │   │    │
│  │   │  • Cluster API (for Kubernetes clusters)                         │   │    │
│  │   │  • tf-controller (for Terraform modules)                         │   │    │
│  │   │  • ACK / Config Connector / ASO (cloud-native)                   │   │    │
│  │   │  • KRO (Kube Resource Orchestrator)                              │   │    │
│  │   └──────────────────────────────────────────────────────────────────┘   │    │
│  │                                                                          │    │
│  └───────────────────────────────┬──────────────────────────────────────────┘    │
│                                  │                                               │
│                    Hub manages spoke clusters via                                │
│                    Kubernetes API (through cluster-gateway)                      │
│                                  │                                               │
│         ┌────────────────────────┼────────────────────────┐                     │
│         │                        │                        │                      │
│         ▼                        ▼                        ▼                      │
│  ┌─────────────┐          ┌─────────────┐          ┌─────────────┐              │
│  │   SPOKE 1   │          │   SPOKE 2   │          │   SPOKE N   │              │
│  │             │          │             │          │             │              │
│  │  prod-east  │          │  prod-west  │          │  staging    │              │
│  │             │          │             │          │             │              │
│  │ Created via:│          │ Created via:│          │ Created via:│              │
│  │ • Crossplane│          │ • CAPI      │          │ • Terraform │              │
│  │ • Terraform │          │ • Terraform │          │ • eksctl    │              │
│  │ • Manual    │          │ • KRO       │          │ • Manual    │              │
│  │             │          │             │          │             │              │
│  │ Receives:   │          │ Receives:   │          │ Receives:   │              │
│  │ • Blueprints│          │ • Blueprints│          │ • Blueprints│              │
│  │ • Planes    │          │ • Planes    │          │ • Planes    │              │
│  └─────────────┘          └─────────────┘          └─────────────┘              │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Bootstrap Sequence

The following sequence must be followed to set up the hub and begin managing spoke clusters:

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                           BOOTSTRAP SEQUENCE                                     │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  STEP 1: Create Hub Cluster (EXTERNAL TO KUBEVELA)                              │
│  ─────────────────────────────────────────────────                              │
│  Platform team uses existing tooling:                                           │
│                                                                                  │
│    # AWS EKS example                                                            │
│    $ eksctl create cluster --name hub-cluster --region us-east-1                │
│                                                                                  │
│    # GKE example                                                                │
│    $ gcloud container clusters create hub-cluster --region us-central1          │
│                                                                                  │
│    # AKS example                                                                │
│    $ az aks create --name hub-cluster --resource-group platform-rg              │
│                                                                                  │
│    # Terraform example                                                          │
│    $ terraform apply -target=module.hub_cluster                                 │
│                                                                                  │
│  STEP 2: Install KubeVela on Hub                                                │
│  ───────────────────────────────                                                │
│    $ vela install                                                               │
│    # Or via Helm:                                                               │
│    $ helm install vela kubevela/vela-core -n vela-system                        │
│                                                                                  │
│  STEP 3: Install Cluster Infrastructure Controllers (This KEP)                  │
│  ─────────────────────────────────────────────────────────────                  │
│    $ vela addon enable cluster-infrastructure                                   │
│    # Installs: vela-cluster-core and its reconcilers                            │
│                                                                                  │
│  STEP 4: (Optional) Install Provisioning Controllers                            │
│  ───────────────────────────────────────────────────                            │
│    # If you want to provision spoke clusters from hub:                          │
│    $ helm install crossplane crossplane-stable/crossplane                       │
│    # Or:                                                                        │
│    $ clusterctl init --infrastructure aws                                       │
│    # Or:                                                                        │
│    $ helm install tf-controller tf-controller/tf-controller                     │
│                                                                                  │
│  STEP 5: Configure Cloud Credentials                                            │
│  ───────────────────────────────────                                            │
│    # Store credentials for spoke cluster access/provisioning                    │
│    $ kubectl create secret generic aws-credentials \                            │
│        --from-literal=AWS_ACCESS_KEY_ID=xxx \                                   │
│        --from-literal=AWS_SECRET_ACCESS_KEY=yyy \                               │
│        -n vela-system                                                           │
│                                                                                  │
│  STEP 6: Create/Connect Spoke Clusters (via this KEP's CRDs)                    │
│  ───────────────────────────────────────────────────────────                    │
│    # Now you can use SpokeCluster CRD to provision or connect spoke clusters    │
│    $ kubectl apply -f cluster-spoke-production.yaml                             │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### What Lives Where

| Resource                                       | Location                                                              | Notes                                                                                                                                                                                                                                         |
| ---------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| KubeVela cluster engine (`vela-cluster-core`)  | Every cluster in the fleet                                            | One engine, two roles, activated by the CRs a cluster holds. Hub-role reconciles `SpokeCluster` (blueprint dispatch and fleet) plus `ClusterPlane`, `ClusterBlueprint`, and `ClusterRolloutStrategy`. Spoke-role reconciles the dispatched `ClusterBlueprint` into the local `Cluster`, keeps it converged, and never pushes status to the hub. A cluster holding `SpokeCluster` objects acts as a hub for those children; one holding its own `Cluster` acts as a spoke; a mid-tier cluster does both. |
| KubeVela Core (`vela-core`)                    | Hub always; spokes if running Application workloads                   | The hub always runs vela-core. Spoke clusters that run KubeVela `Application` workloads also need vela-core and X-Definitions — see [VelaRuntime ClusterPlane](#velaruntime-clusterplane)                                                    |
| Provisioning controllers                                     | Hub always; spokes if Application workloads provision cloud resources | Crossplane, CAPI, tf-controller, KRO (optional, user's choice). The hub needs these for [provisioning clusters](#mode-1-provision---create-new-cluster) and [shared infrastructure](#shared-infrastructure). Spokes also need them if Application components provision cloud resources (e.g., a database via Crossplane or ACK) |
| Cloud credentials                              | Hub always; spokes if provisioning cloud resources                    | Secrets for provider access. Hub credentials are for cluster provisioning. Spoke credentials are for Application-scoped cloud resources                                                                                                       |
| ClusterPlane definitions                       | Hub cluster only                                                      | Existing `ComponentDefinition`, `TraitDefinition`, etc. with `definition.oam.dev/scope: cluster` in `vela-system`                                                                                                                             |
| X-Definitions for Application workloads        | Hub always; spokes if running Application workloads                   | `ComponentDefinition`, `TraitDefinition`, etc. needed wherever `Application` CRDs are processed — see [Definition Distribution](#definition-distribution-to-spoke-clusters)                                                                   |
| Deployed infrastructure                        | Spoke clusters                                                        | CNI, ingress, cert-manager, security policies, etc.                                                                                                                                                                                           |
| Workload Applications                          | Spoke clusters                                                        | Your actual applications (managed via KubeVela `Application` CRD)                                                                                                                                                                             |

> **The hub cluster is the single pane of glass** for managing your entire fleet. The hub holds the desired state (each `SpokeCluster` references an immutable `ClusterBlueprint` revision) and dispatches that blueprint down to the spoke. The spoke is the actor: `vela-cluster-core` reconciles the blueprint into a `Cluster` and keeps it converged. The hub reads spoke state by querying on demand, and the spoke never pushes status back, so hub downtime never stops a spoke from reconciling.
>
> **Important**: If spoke clusters run KubeVela `Application` workloads (not just raw Kubernetes resources), those spokes need the KubeVela application runtime (`vela-core` + X-Definitions) installed alongside `vela-cluster-core`. This is handled declaratively via a `vela-runtime` ClusterPlane (see [VelaRuntime ClusterPlane](#velaruntime-clusterplane)).

A `SpokeCluster` is a hub-role object, one per managed cluster. Because the topology is a tree rather than a star, a spoke that itself acts as a hub for downstream clusters holds `SpokeCluster` objects for those children. A cluster hosts `SpokeCluster` objects for whichever children it is a hub to, at any level of the tree.

### Provisioning Controller Flexibility

This KEP is **agnostic** to which provisioning controller you use. The planes that [provision a cluster](#mode-1-provision---create-new-cluster), and those of [shared infrastructure](#shared-infrastructure), can use any of these through their components:

| Controller                   | Use Case                            | How It Integrates                                     |
| ---------------------------- | ----------------------------------- | ----------------------------------------------------- |
| **Crossplane**               | Cloud-native resource management    | A `ComponentDefinition` for the Crossplane XR         |
| **Cluster API (CAPI)**       | Kubernetes-native cluster lifecycle | A `ComponentDefinition` for the CAPI resources        |
| **tf-controller**            | Terraform modules in Kubernetes     | A `ComponentDefinition` for the Terraform resources   |
| **ACK/Config Connector/ASO** | Cloud-specific operators            | A `ComponentDefinition` for the cloud's CRDs          |
| **KRO**                      | Kube Resource Orchestrator          | A `ComponentDefinition` for the KRO instance          |
| **None (Connect mode)**      | Pre-existing clusters               | No provisioning; just connect with kubeconfig         |

The platform team chooses which provisioning tools to install. KubeVela orchestrates **composition, ordering, rollout, and ownership** - it does NOT replace these tools.

### VelaRuntime ClusterPlane

If spoke clusters need to run KubeVela `Application` workloads (not just raw Kubernetes resources managed from the hub), they require the KubeVela runtime: `vela-core` controller and the relevant X-Definitions (`ComponentDefinition`, `TraitDefinition`, etc.).

Rather than requiring manual installation, this is expressed declaratively as a **ClusterPlane component** using the existing `helm` ComponentDefinition:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: vela-runtime
  namespace: vela-system
spec:
  description: "KubeVela application runtime for spoke clusters"
  components:
    - name: vela-core
      type: helm
      properties:
        chart: vela-core
        repoType: helm
        url: https://kubevela.github.io/charts
        version: "1.9.0"
        targetNamespace: vela-system
        releaseName: kubevela
        values:
          # Spoke-specific configuration: no cluster-gateway needed,
          # only the Application controller and definition loader
          multicluster:
            enabled: false
          clusterGateway:
            enabled: false
```

A blueprint for spoke clusters that run Application workloads includes this plane:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
spec:
  planes:
    - name: vela-runtime # Install KubeVela runtime first
      ref:
        name: vela-runtime
        version: "1.0.0"
    - name: vela-definitions # Then push X-Definitions
      ref:
        name: vela-definitions
        version: "1.0.0"
    - name: networking
      ref:
        name: networking
        version: "2.3.1"
    # ... other planes
  workflow:
    steps:
      - name: deploy-vela-runtime
        type: deploy-plane
        properties:
          plane: vela-runtime
      - name: deploy-vela-definitions
        type: deploy-plane
        properties:
          plane: vela-definitions
        dependsOn:
          - deploy-vela-runtime # Definitions require vela-core to be running
      - name: deploy-networking
        type: deploy-plane
        properties:
          plane: networking
        dependsOn:
          - deploy-vela-definitions # Infrastructure planes can depend on runtime
```

> **Note**: Spoke clusters that only receive raw Kubernetes resources (Deployments, Services, ConfigMaps) dispatched from the hub do NOT need `vela-runtime`. The hub's vela-core renders the resources and applies them directly via cluster-gateway. The `vela-runtime` plane is only needed when spokes independently process `Application` CRDs.

### Definition Distribution to Spoke Clusters

When spoke clusters run their own vela-core (via the `vela-runtime` plane), they also need the X-Definitions (`ComponentDefinition`, `TraitDefinition`, etc.) that their Applications reference. There are two approaches:

**Approach 1: Definitions as a ClusterPlane**

Package the definitions as a Helm chart or Kustomize overlay and deploy them as a ClusterPlane component:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: vela-definitions
  namespace: vela-system
spec:
  description: "KubeVela X-Definitions for spoke Application workloads"
  components:
    - name: core-definitions
      type: helm
      properties:
        chart: vela-definitions
        repoType: helm
        url: https://kubevela.github.io/charts
        version: "1.9.0"
        targetNamespace: vela-system
        releaseName: vela-definitions
    - name: custom-definitions
      type: helm
      properties:
        chart: my-org-definitions
        repoType: helm
        url: https://charts.my-org.com
        version: "2.1.0"
        targetNamespace: vela-system
        releaseName: my-org-definitions
```

**Approach 2: Definition Module Push**

Use KubeVela's Go-based definition modules (`vela def apply-module`) to push definitions from the hub to spokes as part of a ClusterPlane workflow step:

```yaml
# A WorkflowStepDefinition (with scope: cluster) that pushes a definition module to the target cluster
- name: push-definitions
  type: push-definition-module
  properties:
    module: github.com/my-org/vela-definitions@v2.1.0
    targetNamespace: vela-system
```

---

## Background

### The Problem with Application-Centric Only

KubeVela's `Application` CRD is designed for workload deployment. It assumes:

- A cluster already exists and is configured
- Cluster-level infrastructure (CNI, ingress, cert-manager, etc.) is pre-installed
- Platform capabilities are available

But who configures the cluster? Today, platform teams use:

- **Terraform/Pulumi** - For cloud resources, but not Kubernetes-native
- **Helm charts** - No composition, no progressive rollout, version conflicts
- **GitOps tools** - Apply manifests, but no abstraction or rollout strategies
- **Custom scripts** - Fragile, hard to maintain

Each approach lacks:

1. **Composability** - Can't easily combine networking + security + observability
2. **Ownership boundaries** - No clear "this team owns this layer"
3. **Progressive rollout** - All-or-nothing applies, no canary for infra changes
4. **Unified abstraction** - Different tools for different layers

### What Platform Teams Need

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         PLATFORM TEAM STRUCTURE                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐              │
│  │  Networking     │  │    Security     │  │  Observability  │              │
│  │     Team        │  │      Team       │  │      Team       │              │
│  │                 │  │                 │  │                 │              │
│  │  - Ingress      │  │  - OPA/Gatekeeper│ │  - Prometheus   │              │
│  │  - CNI          │  │  - Cert-manager │  │  - Grafana      │              │
│  │  - Service Mesh │  │  - Secrets mgmt │  │  - Logging      │              │
│  │  - DNS          │  │  - Network Pol  │  │  - Tracing      │              │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘              │
│           │                    │                    │                       │
│           ▼                    ▼                    ▼                       │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                        ClusterBlueprint                             │    │
│  │                                                                     │    │
│  │   Composes: NetworkingPlane + SecurityPlane + ObservabilityPlane    │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                    │                                        │
│                                    ▼                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                         ClusterRollout                              │    │
│  │                                                                     │    │
│  │   Strategy: Canary 10% → 50% → 100%                                 │    │
│  │   Monitoring: Error rate < 1%, Latency p99 < 100ms                  │    │
│  │   Rollback: Automatic on SLO breach                                 │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                    │                                        │
│                                    ▼                                        │
│           ┌────────────┬────────────┬────────────┬────────────┐             │
│           │ cluster-1  │ cluster-2  │ cluster-3  │ cluster-N  │             │
│           └────────────┴────────────┴────────────┴────────────┘             │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

### Relationship to Existing Multi-Cluster Architecture

KubeVela currently uses **cluster-gateway** (`github.com/oam-dev/cluster-gateway`) for multi-cluster connectivity. It's important to understand how the proposed `Cluster` CRD relates to the existing architecture:

#### Current Architecture: VirtualCluster

```
┌────────────────────────────────────────────────────────────────────────┐
│                    CURRENT: cluster-gateway                            │
├────────────────────────────────────────────────────────────────────────┤
│                                                                        │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ Secret (vela-system)                                            │   │
│  │   name: cluster-production-us-east-1                            │   │
│  │   labels:                                                       │   │
│  │     cluster.core.oam.dev/cluster-credential-type: X509          │   │
│  │   data:                                                         │   │
│  │     endpoint: <base64>                                          │   │
│  │     ca.crt: <base64>                                            │   │
│  │     tls.crt: <base64>                                           │   │
│  │     tls.key: <base64>                                           │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                              │                                         │
│                              ▼                                         │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ VirtualCluster (cluster-gateway CRD)                            │   │
│  │   - Provides API proxy to remote cluster                        │   │
│  │   - Handles authentication/authorization                        │   │
│  │   - No infrastructure state, just connectivity                  │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                        │
└────────────────────────────────────────────────────────────────────────┘
```

**Limitations of current approach:**

- No declarative "what should be on this cluster"
- No versioned infrastructure specification
- No progressive rollout for cluster changes
- No composition or team ownership boundaries
- Clusters are just connection endpoints, not managed resources

#### Proposed Architecture: Spoke-Reconciled Cluster

> This is where the design ends up. A first release has the hub apply the planes: see [Cluster](#1-cluster).

**Key Architectural Decision:** the hub does not reconcile spoke infrastructure. The hub owns a `SpokeCluster` that wraps the desired `ClusterBlueprint` revision for a spoke and dispatches it. The spoke runs `vela-cluster-core`, which reconciles that blueprint into a self-sufficient `Cluster` and keeps it converged locally. The hub never receives a status push from the spoke; when it needs live state it queries the spoke on demand.

```
HUB
  SpokeCluster (core.oam.dev/v1beta1)
    spec.blueprintRef:         production-standard-v2.3.0   (desired)
    spec.credential:           how to reach the spoke
    status.dispatchedRevision: production-standard-v2.3.0   (last sent)
    status.connection:         Connected  (observed by on-demand probe)
        |
        |  dispatch blueprint revision  (push or pull)
        v
SPOKE  (runs vela-cluster-core)
    ClusterBlueprint (dispatched copy)
        |  reconciled locally
        v
    Cluster (core.oam.dev/v1beta1)  =  self-sufficient
        reconciles all planes from the blueprint
        keeps itself converged with or without the hub
        status.inventory / status.health  =  local truth

Status is read UP only on demand (the hub probes the spoke).
The spoke never pushes; hub downtime does not stop spoke reconciliation.
```

This keeps the connectivity self-sufficiency of the earlier design (no dependency on a separate `VirtualCluster` object) and extends it. The spoke is now self-sufficient for reconciliation as well, not just for connectivity: the `Cluster` is built and maintained where it runs.

#### Design Principles

1. **Self-Sufficient**: the spoke reconciles its own `Cluster` from the dispatched blueprint and stays converged independently of the hub.
2. **Central Intent, Local Truth**: the hub `SpokeCluster` carries the desired blueprint revision and dispatches it; live state is read from the spoke on demand.
3. **One-Way Reconciliation Boundary**: the spoke never writes to hub objects. Loose coupling holds in both directions, so hub downtime does not break the spoke and spoke downtime does not break the hub registry.
4. **Pluggable connectivity**: `SpokeCluster` authenticates to the spoke through a discriminated credential model keyed by auth method, with a directly supplied kubeconfig alongside cloud-native identity for each supported provider. Provider-specific settings, such as the auth mode, are scoped to their provider so invalid combinations cannot be expressed.
5. **Clear ownership boundaries**: controllers never modify `spec` fields they do not own, so no reconciliation cycle crosses the hub/spoke boundary.

**Connectivity substrate.** The hub reaches spoke API servers through cluster-gateway, the aggregated API server KubeVela already uses for multi-cluster. It is hub-initiated and agent-free, so the spoke runs nothing for connectivity and never pushes to the hub. Fleets where the hub cannot route to the spoke, for example across accounts or networks, are not addressed by cluster-gateway and would call for an agent-based substrate such as Open Cluster Management.

**Hub-to-spoke authentication.** Each cloud provider authenticates through its native workload identity and assumes a per-cluster scoped identity, so a credential reaches only the cluster it is meant for. For AWS this is EKS Pod Identity, with IRSA as an alternative; Azure and GCP use their workload-identity equivalents. Each provider's auth modes appear in the matching arm's `authMode`.

#### Controller Ownership Model (Circular Reference Prevention)

Ownership now spans two clusters. The hub owns desired state and dispatch; the spoke owns reconciliation and live status. No controller writes a `spec` it does not own, and nothing flows from spoke to hub except on an explicit hub-initiated read.

| Component                          | Owner                     | Who writes it                                   |
| ---------------------------------- | ------------------------- | ----------------------------------------------- |
| `ClusterBlueprint` (hub)           | User/GitOps               | Never modified after publish (immutable)        |
| `SpokeCluster.spec.blueprintRef`   | User/GitOps               | Never modified by controllers (desired state)   |
| `SpokeCluster.status` (dispatchedRevision, connection) | `SpokeClusterController` (hub) | Set on dispatch and on-demand probe |
| `Cluster.status` (inventory, health) | `vela-cluster-core` (spoke) | Set by local reconciliation, on the spoke     |

No edge ever writes from spoke to hub. The hub reads spoke state by querying it, which removes the cycle risk that a push-back path would create.

**The Correct Flow (No Cycle):**

1. User or GitOps has `SpokeCluster.spec.blueprintRef` name a blueprint on the hub, and creates a `ClusterRollout` to a revision of it.
2. A `ClusterRollout` assigns the revision to the cluster, in `SpokeCluster.status.assignedBlueprint`, when its steps get to it.
3. `SpokeClusterController` dispatches the assigned revision to the spoke, once the clusters it requires are ready.
4. The spoke's `vela-cluster-core` reconciles the blueprint into its `Cluster` and keeps it converged locally.
5. `SpokeClusterController` records `status.dispatchedRevision` and reads spoke health on demand, which the steps of a rollout wait for. It never writes the spoke's spec, and the spoke never writes the hub.

**Key Invariants:**

| Invariant                                | Description                                                                                                                |
| ---------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| **ClusterBlueprint is immutable**        | Once created, a blueprint revision never changes. New versions create new `ClusterBlueprintRevision` objects.              |
| **spec.blueprintRef is user-owned**      | Only users or GitOps set the desired revision on the hub `SpokeCluster`. Controllers never modify it.                      |
| **The spoke owns reconciliation**        | Only the spoke's `vela-cluster-core` reconciles the blueprint into the `Cluster`. The hub does not apply plane resources.  |
| **No status push-back**                  | The spoke never writes hub objects. The hub reads spoke state by querying on demand.                                       |
| **A rollout assigns, and leaves spec alone** | `ClusterRolloutController` writes only the assigned revision, in status. It never modifies spec or blueprints. |

#### Assigned and Pinned Revisions

`spec.blueprintRef` is the user's. The revision a cluster is to be on is in `status.assignedBlueprint`:

| `spec.blueprintRef` | What happens |
| --- | --- |
| Names no revision | The cluster starts on the newest published revision, and only a rollout moves it from there. Publishing a revision moves nothing by itself |
| Names a revision | The cluster is pinned to it. Rollouts pass it over and say how many they passed over. Changing it in Git moves that cluster at once, with no rollout to gate it |
| Had a revision, and it was taken out | The cluster stays where it is until a rollout moves it |

A rollout writes the assigned revision and never `spec`, so it does not fight GitOps. A cluster pinned while a rollout is moving it is left as it was set, and the rollout fails and puts the others back. An assigned revision that no longer exists is reported, and the cluster is not moved to another.

Where an example in this document names a revision in a `SpokeCluster`'s `blueprintRef` and has a rollout move it, read it without the revision.

#### Migration Path

| Stage                     | Hub object                            | Spoke                                  | Behavior                                                              |
| ------------------------- | ------------------------------------- | -------------------------------------- | -------------------------------------------------------------------- |
| **Stage 0** (current)     | None                                  | Manual kubeconfig                      | Current behavior, no change                                          |
| **Stage 1** (connect)     | `SpokeCluster` with `mode: connect`   | No spoke engine yet                    | Hub registers and probes the spoke; fleet listing works              |
| **Stage 2** (dispatch)    | `SpokeCluster` with `blueprintRef`    | `vela-cluster-core` installed          | Hub dispatches the blueprint; the spoke reconciles its `Cluster`     |
| **Stage 3** (provisioned) | `SpokeCluster` with `mode: provision` | `vela-cluster-core` installed at bootstrap | Hub provisions the cluster, then dispatches the blueprint to it  |

#### Controller Reconciliation

The model runs two controllers on two clusters.

**Hub `SpokeClusterController` reconcile algorithm:**

1. Establish connectivity to the spoke (using `spec.credential`).
2. If `mode: connect` with no blueprint set, probe the spoke, record connection status, and stop.
3. If the revision the cluster is to be on (`spec.blueprintRef.revision` where it is pinned, `status.assignedBlueprint` otherwise) differs from `status.dispatchedRevision`:
   - Check what the revision [requires of other clusters](#cross-cluster-dependency-handling), and that no other cluster requires the one it is on.
   - If either does not hold: stay on the revision it has, say why, and look again.
   - Otherwise: dispatch the spoke-reconciled blueprints (`clusterInit`, then the main blueprint) to the spoke, then record `status.dispatchedRevision`.
4. Probe the spoke on demand for `status.connection` and a health summary used for rollout progression.

**Spoke `vela-cluster-core` reconcile algorithm:**

1. Read the dispatched `ClusterBlueprint` and resolve it into planes.
2. Reconcile every plane into the local `Cluster`, in dependency order.
3. Keep the `Cluster` converged on every resync, independent of hub availability.
4. Maintain `Cluster.status.inventory` and `Cluster.status.health` as local truth.

**Key ownership boundaries:**

- The hub `SpokeClusterController` READS `spec.blueprintRef`, WRITES `SpokeCluster.status`, and dispatches the blueprint. It does not write spoke objects beyond delivering the blueprint.
- The spoke `vela-cluster-core` owns the `Cluster` and its status. It never writes hub objects.
- `ClusterRolloutController` assigns revisions through hub status fields only.

#### Controller Responsibilities Matrix

**Critical Design Principle:** a `ClusterPlane` is only reconciled on a spoke when a dispatched blueprint references it. Creating a `ClusterPlane` on the hub does not create infrastructure; the dispatched blueprint, reconciled by the spoke, is the trigger.

| Controller                          | Responsibilities                                                                                                                                                                                                  | Does NOT Do                                                                                          |
| ----------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| **SpokeClusterController** (hub)    | - Owns the `SpokeCluster` fleet object<br>- Dispatches the blueprint revision to the spoke when rollout permits<br>- Records `status.dispatchedRevision` and `status.connection`<br>- Probes the spoke on demand   | - Never reconciles spoke planes itself<br>- Never requires or receives a status push from the spoke  |
| **vela-cluster-core** (spoke)       | - Reconciles the dispatched `ClusterBlueprint` into the local `Cluster`<br>- Resolves Blueprint to Planes and applies them in order<br>- Keeps the cluster converged with or without the hub<br>- Owns `Cluster.status` as local truth | - Never writes hub objects<br>- Never pushes status to the hub                            |
| **ClusterPlaneController** (hub)    | - Creates `ClusterPlaneRevision` on publishVersion<br>- Validates inputs/outputs schema                                                                                                                            | - Does NOT create infrastructure resources<br>- Does NOT dispatch to clusters                        |
| **ClusterBlueprintController** (hub)| - Creates `ClusterBlueprintRevision` on publishVersion<br>- Validates plane composition                                                                                                                            | - Does NOT reconcile spoke infrastructure<br>- Does NOT modify SpokeCluster specs                    |
| **ClusterRolloutController** (hub)  | - Runs the steps of each `ClusterRollout`<br>- Assigns blueprint revisions to its clusters, and puts them back<br>- Keeps two rollouts off the same cluster | - Does NOT dispatch blueprints<br>- Does NOT modify SpokeCluster specs |

---

## Goals

1. **Enable infrastructure-as-code with OAM patterns** - Components, traits, policies, workflows for cluster infrastructure
2. **Full cluster lifecycle management** - Provision new clusters, or connect to pre-existing ones. Adopting a cluster is deferred (see [Mode 2](#mode-2-adopt---connect-to-existing-cluster))
3. **Team ownership boundaries** - Each ClusterPlane is owned by a team, versioned independently
4. **Composable blueprints** - Combine planes into complete cluster specifications
5. **Progressive rollout** - Canary, blue-green, rolling updates for infrastructure changes
6. **Observability-driven rollout** - Automatic rollback based on SLO breaches
7. **Multi-cluster fleet management** - Apply blueprints across cluster groups
8. **Minimal bootstrapping requirements** - Create clusters with just cloud credentials; everything else is inferred or defaulted
9. **Compatibility with existing KubeVela** - Reuse definition system, workflow engine, policy framework

## Non-Goals

1. **Replacing Application CRD** - This is complementary, not a replacement
2. **Node-level configuration** - We focus on Kubernetes API objects, not OS-level config
3. **Full GitOps implementation** - We provide the CRDs; GitOps tools can manage them
4. **Implementing cloud provider APIs** - We integrate with existing providers (Crossplane, KRO, ACK, Terraform etc) rather than reimplementing

---

## Proposal

### Core CRDs

> **Hub and spoke objects.** The hub owns a `SpokeCluster` per managed cluster (the fleet handle and blueprint dispatcher). The spoke owns the `Cluster` (the self-reconciling representation built from the dispatched blueprint). The hub-side `SpokeCluster` is summarized first; the numbered CRDs below describe the spoke-side `Cluster` and the shared plane, blueprint, and rollout objects.

#### SpokeCluster (hub-side handle)

The `SpokeCluster` CRD lives on the hub, one per managed cluster. It carries the credential used to reach the spoke, the desired `blueprintRef` it dispatches, per-cluster `patches`, the rollout reference, and the `maintenance` windows that gate dispatch. It is what an operator lists with `kubectl get spokeclusters`. The hub `SpokeClusterController` dispatches the referenced blueprint revision to the spoke, and records connection, dispatch, and pulled `health` on `status`; it never receives a status push from the spoke.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: production-us-east-1
  namespace: vela-system
  labels:
    environment: production
    region: us-east-1
    provider: aws
spec:
  # connect attaches to a cluster that already exists and never creates one.
  # provision creates the cluster when it is absent.
  mode: connect

  # How the hub authenticates to the spoke. Exactly one of the two is set.
  credential:
    type: credentialProvider      # kubeconfig | credentialProvider
    # A provider registered with cluster-gateway. Its settings are checked against
    # the schema it registered, and no credential is stored on the hub.
    credentialProvider:
      name: aws
      config:
        clusterName: production-us-east-1
        region: us-east-1
    # A kubeconfig in a Secret, in this object's own namespace.
    # kubeconfig:
    #   secretRef: { name: production-us-east-1-kubeconfig, key: kubeconfig }

  # Desired blueprint revision to dispatch to the spoke (user/GitOps owned).
  blueprintRef:
    name: production-standard
    revision: production-standard-v2.3.0

  # Per-cluster overrides applied on top of the dispatched blueprint.
  patches:
    - plane: networking
      component: ingress-nginx
      properties:
        values:
          controller:
            replicaCount: 5

  # Update windows that gate WHEN a new revision is dispatched to this spoke.
  maintenance:
    windows:
      - name: weekend-maintenance
        start: "02:00"
        end: "06:00"
        timezone: America/New_York
        days: [Sat, Sun]
    allowEmergencyUpdates: true
    enforceWindow: true

status:
  connection: Connected # observed by an on-demand probe, not pushed by the spoke
  dispatchedRevision: production-standard-v2.3.0
  clusterInfo: # summary pulled from the spoke on demand
    kubernetesVersion: v1.28.5
    nodeCount: 12
    platform: eks
    region: us-east-1
  health: # pulled from the spoke Cluster on demand while connected
    status: Healthy
    planesHealthy: 3
    planesTotal: 3
    lastPulledAt: "2024-12-24T10:00:00Z"
```

`credential.type` says how the hub authenticates to the spoke. With `credentialProvider`, cluster-gateway asks the named provider (`aws`, `spire`, `vcluster` and so on) for a short-lived token when it needs one, and the hub stores only the provider's settings. A new cloud is a new provider, with no change to this API. With `kubeconfig`, the hub reads a kubeconfig from a Secret, which suits k3s, kind and any cluster that has no provider. The cluster's flavour (eks, gke, aks, kind, k3s) is discovered and reported in status; it is not a credential type.

Use a provider wherever there is one: a kubeconfig usually means a long-lived credential on the hub for each cluster. For a cluster that KubeVela makes, see [how the hub gets the credential](#how-the-hub-gets-the-credential).

![The Clusters page in VelaUX, listing clusters with status, blueprint and planes](../resources/cluster-infrastructure/clusters.png)

*The fleet in VelaUX, with sample data. Outdated clusters follow an older version, and pinned ones are passed over by rollouts.*

#### 1. Cluster

> **Deferred.** The spoke-side `Cluster` is not needed for a first release. Until it is built the hub applies the planes itself through cluster-gateway, and looks at them again regularly, so a plane changed by hand on a connected spoke is put back. `SpokeCluster.status` has the health of each plane.
>
> What that costs: a spoke cut off from the hub keeps running what it has, but nothing there repairs it until it is back, and the hub does the work for the whole fleet. Delivery sits behind one interface in the hub's controller, so that moving it to the spoke changes neither planes nor blueprints. Where this document says `vela-cluster-core` reconciles a blueprint on the spoke, it describes that later step.

The `Cluster` CRD is the **spoke-side, self-reconciling representation** of a managed cluster. It lives on the spoke, where `vela-cluster-core` reconciles it from the dispatched `ClusterBlueprint`, and it is the local source of truth for cluster state, inventory, and applied infrastructure. The hub does not host a `Cluster`; it hosts the `SpokeCluster` summarized above.

> **Hub vs spoke fields.** Everything about how the hub reaches, schedules, or provisions a spoke (`mode`, `credential`, the dispatched `blueprintRef`, `patches`, `rolloutStrategyRef`, `maintenance`) lives on the hub `SpokeCluster` above. The spoke-side `Cluster` below carries only what the spoke reconciles locally: the `clusterInit`, `planeProvisioning`, and `healthValidation` phases (driven by the dispatched blueprint) plus its observed status. Cluster-level policies are part of the blueprint, not a separate `Cluster` field.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Cluster
metadata:
  name: production-us-east-1
  namespace: vela-system
  labels:
    # Discovery labels
    environment: production
    region: us-east-1
    provider: aws
    tier: standard
spec:
  # The spoke reconciles these phases locally with vela-cluster-core, from the
  # blueprint the hub dispatched (SpokeCluster.blueprintRef). The hub does not
  # reconcile them; it dispatches and then reads status by pull. Fields about
  # reaching, scheduling, or provisioning the spoke (credential,
  # patches, rolloutStrategyRef, maintenance) live on the hub SpokeCluster, not here.

  # clusterInit: the foundational layer the planes depend on.
  clusterInit:
    blueprintRef:
      name: cluster-foundation # CNI, base controllers/operators, Helm runtime, CRDs

  # planeProvisioning: the cluster planes, reconciled on top of clusterInit.
  planeProvisioning:
    blueprintRef:
      name: production-standard
      revision: production-standard-v2.3.0

  # healthValidation: acceptance and smoke checks. The verdict is read by the
  # hub on demand (pull); the spoke never pushes it up.
  healthValidation:
    blueprintRef:
      name: cluster-validation

status:
  # Local source of truth for this cluster. The hub reads it on demand; the
  # spoke never pushes status to the hub.

  # Cluster information (auto-discovered)
  clusterInfo:
    kubernetesVersion: "v1.28.5"
    platform: "eks" # eks, gke, aks, kind, k3s, etc.
    region: "us-east-1"
    nodeCount: 12
    totalCPU: "96"
    totalMemory: "384Gi"
    apiServerEndpoint: "https://XXXXX.eks.amazonaws.com"

  # Applied blueprint status
  blueprint:
    name: production-standard
    revision: production-standard-v2.3.0
    appliedAt: "2024-12-24T08:00:00Z"
    status: Synced # Synced, OutOfSync, Updating, Failed

  # Per-plane inventory and status
  planes:
    - name: networking
      revision: networking-v2.3.1
      status: Running
      lastUpdated: "2024-12-24T08:00:00Z"
      components:
        - name: ingress-nginx
          type: helm-release
          status: Running
          version: "4.8.3"
          healthy: true
          resources:
            - apiVersion: apps/v1
              kind: Deployment
              name: ingress-nginx-controller
              namespace: ingress-nginx
              ready: "3/3"
            - apiVersion: v1
              kind: Service
              name: ingress-nginx-controller
              namespace: ingress-nginx
              type: LoadBalancer
              externalIP: "52.x.x.x"
        - name: cilium
          type: helm-release
          status: Running
          version: "1.14.4"
          healthy: true
          resources:
            - apiVersion: apps/v1
              kind: DaemonSet
              name: cilium
              namespace: kube-system
              ready: "12/12"
        - name: external-dns
          type: helm-release
          status: Running
          version: "1.14.3"
          healthy: true

    - name: security
      revision: security-v1.8.0
      status: Running
      components:
        - name: cert-manager
          type: helm-release
          status: Running
          version: "1.13.3"
          healthy: true
        - name: gatekeeper
          type: helm-release
          status: Running
          version: "3.14.0"
          healthy: true

    - name: observability
      revision: observability-v3.1.0
      status: Running
      components:
        - name: prometheus-stack
          type: helm-release
          status: Running
          version: "55.5.0"
          healthy: true
        - name: loki
          type: helm-release
          status: Running
          version: "5.41.0"
          healthy: true

  # Aggregated health
  health:
    status: Healthy # Healthy, Degraded, Unhealthy, Unknown
    planesHealthy: 3
    planesTotal: 3
    componentsHealthy: 8
    componentsTotal: 8

  # Drift detection
  drift:
    detected: false
    lastCheckTime: "2024-12-24T10:00:00Z"
    # If drift detected:
    # driftedResources:
    #   - resource: "Deployment/ingress-nginx-controller"
    #     field: "spec.replicas"
    #     expected: 5
    #     actual: 3

  # Resource usage summary
  resources:
    cpu:
      capacity: "96"
      allocatable: "94"
      requested: "45"
      usage: "32"
    memory:
      capacity: "384Gi"
      allocatable: "380Gi"
      requested: "180Gi"
      usage: "145Gi"
    pods:
      capacity: 1100
      running: 487

  # Conditions
  conditions:
    - type: BlueprintApplied
      status: "True"
      lastTransitionTime: "2024-12-24T08:00:00Z"
    - type: Healthy
      status: "True"
      lastTransitionTime: "2024-12-24T08:05:00Z"
    - type: DriftFree
      status: "True"
      lastTransitionTime: "2024-12-24T10:00:00Z"

  # History of changes
  history:
    - revision: production-standard-v2.3.0
      appliedAt: "2024-12-24T08:00:00Z"
      appliedBy: "rollout/ingress-upgrade-v2.3"
      status: Succeeded
    - revision: production-standard-v2.2.0
      appliedAt: "2024-12-20T08:00:00Z"
      appliedBy: "rollout/security-patch"
      status: Succeeded
```

**Key Design Decisions for Cluster CRD:**

1. **Local source of truth** - The spoke `Cluster` holds the actual reconciled state of its own cluster
2. **Rich inventory** - Full component and resource inventory with versions
3. **Auto-discovery** - Cluster info, node count, versions are discovered automatically
4. **Blueprint-driven** - Phases are reconciled from the blueprint the hub dispatched; the desired `blueprintRef` lives on `SpokeCluster`
5. **Spoke-local reconciliation** - `vela-cluster-core` reconciles locally; per-cluster `patches` come from the hub `SpokeCluster`
6. **Health aggregation** - Roll-up health status from planes and components
7. **History tracking** - Full audit trail of what was applied when

#### 2. ClusterPlane

A `ClusterPlane` represents a composable infrastructure layer, typically owned by one team.

##### Reconciliation Trigger Model

**Critical:** A ClusterPlane is a **template**, not a self-reconciling resource. Creating a ClusterPlane CRD does NOT create infrastructure resources.

| Action                                        | What Happens                                                         | What Does NOT Happen           |
| --------------------------------------------- | -------------------------------------------------------------------- | ------------------------------ |
| Create ClusterPlane                           | Validates schema, creates ClusterPlaneRevision if publishVersion set | Does NOT create infrastructure |
| Update ClusterPlane                           | Re-validates, creates new revision if version bumped                 | Does NOT update infrastructure |
| Cluster references Blueprint containing Plane | **NOW infrastructure is created**                                    | —                              |
| Delete ClusterPlane                           | Its revisions stay, and what uses them is not touched                | Does NOT remove infrastructure |

**When is a ClusterPlane reconciled?**

```
ClusterPlane created → Nothing happens (it's just a template)
                       │
                       │  Later...
                       ▼
SpokeCluster created with blueprintRef → hub dispatches it; vela-cluster-core on the spoke resolves the Blueprint into planes
                       │
                       ▼
               Each plane in the blueprint is reconciled for THIS cluster

SharedInfrastructure created → the hub reconciles the plane in it once, itself
```

This **pull model** ensures:

- ClusterPlanes are reusable templates
- No orphaned infrastructure (every resource tied to a SpokeCluster or a SharedInfrastructure)
- Clear lifecycle (SpokeCluster deletion triggers cleanup)

##### Parameters, Values and Outputs

A plane takes parameters as a definition does, and a blueprint fills them in with `properties`, as an Application does for a component:

```yaml
kind: ClusterPlane
spec:
  parameter: |
    replicas: *2 | int
  components:
    - name: ingress
      type: helmchart
      properties:
        values: { controller: { replicaCount: $(parameter.replicas) } }
  outputs:
    - name: address
      valueFrom:
        component: ingress
        kind: Service
        fieldPath: status.loadBalancer.ingress[0].hostname
---
kind: ClusterBlueprint
spec:
  planes:
    - name: ingress
      ref: { name: ingress }
      properties: { replicas: 3 }
    - name: dns
      ref: { name: dns }
      dependsOn: [ingress]
```

| Instead of | Now | Why |
| --- | --- | --- |
| A blueprint's `patches` into a plane's components | `properties`, checked against the plane's `parameter` | The plane's team decides what may be set, and can change what is inside without breaking blueprints |
| `inputs` and `{{ inputs.vpcId }}` | `$(context.planes.<plane>.<output>)`, for the planes it depends on | One syntax for every value, and `dependsOn` already gives the order |

A plane also reads `$(context.cluster.name)` and `$(context.cluster.labels.<label>)`, which cover much of what `SpokeCluster.spec.patches` is for. Those are deferred until something needs more.

**Sources.** What a plane needs and nobody should have to copy into a blueprint, such as a registry's address, an account ID or a value in a Config, it reads with `sources`, as an Application does:

```yaml
kind: ClusterPlane
spec:
  sources:
    - name: registry
      type: vela-config
      properties: { name: "registry-$(context.cluster.labels.region)" }
  components:
    - name: ingress
      type: helmchart
      properties:
        values: { image: { registry: $(source.registry.properties.host) } }
```

| | How it works |
| --- | --- |
| **Which sources** | Any `SourceDefinition`. Which version of it is used is [as for any definition](#clusterplane-workflow-and-deployment-order) |
| **Where they are read** | On the hub, with KubeVela's own access, for each cluster. A definition that can read the cluster itself, as `configmap-local` does with `from: placement`, reads it in the plane's namespace |
| **What their properties may read** | What a component's may, and `$(source.<name>.<field>)` of another source |
| **When a changed value applies** | When the plane's [workflow](#clusterplane-workflow-and-deployment-order) next runs on the cluster. It is read as the workflow runs, and kept until it runs again. With `autoUpdate: true` on the source, as soon as it is seen, which takes some minutes |
| **A component that reads both kinds** | When a source with `autoUpdate` changes, each component that reads it is applied again whole, so it takes the waiting values of its other sources too. Keep the two kinds in separate components |
| **How a waiting value shows** | The source's status says `updateAvailable` until the workflow runs again. A source with `autoUpdate` never says it. An Application's `status.sources[]` says the same |
| **When the workflow runs again** | When the plane's version changes, or what it is given on the cluster does: its values, labels it reads, or outputs of other planes. Also when somebody restarts it. Every source of the plane is then read again. A new version of the blueprint with the plane as it was does not run it, so its approvals are not asked for again |
| **How long a value can wait** | Until one of those happens, however long that is. Use `autoUpdate` for a value that should not wait |
| **What it is called** | Letters, digits and `_`, not starting with a digit. In an expression `$(source.allow-list.x)` would be a subtraction, so a name with a hyphen is refused |
| **When it can't be read** | What is on the cluster already stays, and the cluster's status says why. A component that needs the value is not set up without it |
| **Where values are kept** | Where an Application's are. What is recorded of the plane for the cluster has `$(source...)` in it, not the value |
| **Sensitive values** | They are in no status, and an output can't show a field that was set from one |
| **What it needs** | KubeVela's `EnableCelExpressions` feature gate, as sources do in any Application |

*Why a changed value waits.* Say every cluster reads its registry from one Config, and somebody mistypes the address. If it applied at once, every cluster would break within minutes, with no waves, health checks or undo. Waiting, it goes out as any other change does: publish a new version of the plane, with nothing else changed, and one of the blueprint that has it, and roll that out. The first cluster fails and the rollout stops, with the rest still on the address they had. To take the value on one cluster only, restart the plane's workflow there.

Undoing the rollout does not undo the Config. A cluster that is put back on the plane's version before runs its workflow again, so it reads the address as it is now: correct the Config first. A value that has to go back with the version belongs in the blueprint's `properties`, not in a source.

`autoUpdate` is for values that have to be the same everywhere at once and are safe to change, such as a feature flag.

Each cluster reads its sources when its turn in the rollout comes and its workflow runs, so a value changed halfway reaches the clusters still to go. Each of those is still held to the rollout's health checks.

**Triggers.** A plane can say what is to be done on each cluster that has it, and when. A trigger starts an [Operation](keps/2.15-operations/README.md) from an `OperationTemplate`, in that one cluster:

```yaml
kind: ClusterPlane
metadata: { name: database }
spec:
  parameter: |
    backupAt: *"0 2 * * *" | string
  triggers:
    - name: nightly-backup
      source:
        type: cronjob
        properties: { schedule: $(parameter.backupAt), timeZone: Europe/Dublin }
      operation:
        template: etcd-backup
        serviceAccountName: database-operations
        parameters: { bucket: "backups-$(context.cluster.labels.region)" }
```

| | How it works |
| --- | --- |
| **What fires one** | `cronjob`, a schedule, or `resource-watcher`, a change to an object on the hub in the plane's own namespace. A Secret can't be watched. Both are as in an Application (KEP-2.39), with the same `filter` and `cooldown` |
| **What it does** | Creates an Operation beside the `SpokeCluster`, with `spec.clusters` set to that cluster, or to the hub for `SharedInfrastructure`. The template has `attach.scope: None`. There is no other action, so a trigger can't change the plane, its version or the blueprint |
| **Who it runs as** | The Operation is created as `serviceAccountName`, a ServiceAccount in the plane's namespace, which is then its invoker. It needs what a person would: `create` on Operations, `invoke` on the template and `operate` on the cluster |
| **Who may publish one** | Somebody who may `use` that ServiceAccount and `invoke` the template. Otherwise anyone who may write a plane could run any template that the account may |
| **What it may read** | `$(parameter...)` and `$(context...)`, as a component does. It can't read `$(source...)`, since an Operation's parameters are kept in full |
| **When the last one hasn't finished** | It is skipped, and the skip is recorded |
| **When the cluster is out of reach** | Nothing is created, and the failure is recorded |
| **Where to see it** | `status.triggers` of the cluster, by plane and name: when each fires next, and its last five firings, each with the Operation it started or why it started none |

*Why a trigger is part of the plane.* The platform team wants a nightly backup of every persistence cluster. As a job somewhere else, it needs its own list of clusters, and a cluster that joins is not backed up until somebody remembers. In the plane, a cluster has the trigger from the moment it has the database, loses it with the database, and a pool's new member needs nothing done. A changed schedule is a new version of the plane, so it is rolled out, and undone, as anything else in it.

*Why an Operation.* A trigger acts while nobody is watching. An Operation has a template somebody reviewed, approvals, a record of who ran what, and an account whose rights can be taken away without publishing the plane again.

*What changes with KEP-2.39.* A plane runs on the same engine as an Application, so an Application's own triggers can be offered in planes once they are merged. Until then a plane's triggers start Operations, as above, and nothing else.

Limits for now: a trigger can't watch objects in the cluster itself, which waits for KEP-2.39's rules for spokes; one missed while KubeVela was down or restarting is not run late; and one schedule fires on every cluster in the same minute, so a large fleet should set the time by a label or an entry in `properties`.

**TenantPlanes.** A ClusterPlane may have a `TenantPlane` among the objects of a `k8s-objects` component, as it may any other resource. It goes to the hub, not to the clusters, once, when the ClusterPlane is published. Only platform admins do this; a Tenant has no say in it.

##### GitOps Integration

The SpokeCluster CRD is designed to work seamlessly with GitOps. Since dispatch is triggered by **SpokeCluster CRD changes**, standard GitOps workflows apply:

```
Git repo (spokecluster.yaml, updated)
  → Flux/ArgoCD syncs the change to the hub API
  → SpokeClusterController detects the SpokeCluster change and dispatches the
    blueprint revision to the spoke; vela-cluster-core on the spoke reconciles.

Examples:
  • Update spec.blueprintRef.revision → hub dispatches the new revision
  • Create a SpokeCluster             → hub connects or provisions, then dispatches
  • Delete a SpokeCluster             → phased cleanup on the spoke
```

**Supported GitOps Tools:**

| Tool              | Integration Pattern                                            |
| ----------------- | -------------------------------------------------------------- |
| **Flux CD**       | `Kustomization` or `HelmRelease` syncing Cluster CRDs from Git |
| **Argo CD**       | `Application` tracking Cluster manifests in Git repository     |
| **Rancher Fleet** | `GitRepo` with paths to Cluster definitions                    |
| **Jenkins X**     | Pipeline-driven `kubectl apply` of Cluster CRDs                |

**Example: Flux CD Integration**

```yaml
# flux-system/cluster-infrastructure.yaml
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: cluster-infrastructure
  namespace: flux-system
spec:
  interval: 5m
  sourceRef:
    kind: GitRepository
    name: infrastructure-repo
  path: ./clusters/production
  prune: true
  # Flux syncs SpokeCluster CRDs → the hub dispatches, the spoke reconciles
```

**Example: Argo CD Integration**

```yaml
# argocd/cluster-app.yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: production-clusters
  namespace: argocd
spec:
  project: infrastructure
  source:
    repoURL: https://github.com/org/cluster-definitions
    targetRevision: main
    path: clusters/production
  destination:
    server: https://kubernetes.default.svc
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    # ArgoCD syncs SpokeCluster CRDs → the hub dispatches, the spoke reconciles
```

**Key Principle:** GitOps tools manage the **desired state** (SpokeCluster CRDs in Git); on the hub the SpokeClusterController dispatches the referenced blueprint, and the spoke's vela-cluster-core manages the **actual state** (local reconciliation). This separation lets teams use their existing GitOps workflows without modification.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: networking
  namespace: vela-system
  labels:
    plane.oam.dev/owner: networking-team
    plane.oam.dev/category: networking
  annotations:
    # Publishing follows Application's publishVersion pattern
    # No annotation = draft (mutable), with annotation = creates immutable ClusterPlaneRevision
    plane.oam.dev/publishVersion: "2.3.1"
spec:
  # Description for documentation
  description: "Core networking infrastructure including ingress, CNI, and service mesh"

  # Changelog for this version (optional but recommended)
  changelog: |
    ## 2.3.1
    - Updated ingress-nginx to 4.8.3 (security patch)
    - Fixed Cilium hubble relay configuration

    ## 2.3.0
    - Added external-dns component
    - Upgraded Cilium to 1.14.4

  # Components that make up this plane (like Application components)
  # Follows the same model as Application: components can have dependsOn
  components:
    - name: cilium
      type: helm-release
      # No dependsOn - deploys first (or in parallel with others that have no deps)
      properties:
        chart: cilium
        repo: https://helm.cilium.io/
        version: "1.14.4"
        namespace: kube-system
        values:
          hubble:
            enabled: true
            relay:
              enabled: true

    - name: ingress-nginx
      type: helm-release
      dependsOn: [cilium] # <-- Wait for CNI to be ready before deploying ingress
      properties:
        chart: ingress-nginx
        repo: https://kubernetes.github.io/ingress-nginx
        version: "4.8.3"
        namespace: ingress-nginx
        values:
          controller:
            replicaCount: 2
            metrics:
              enabled: true
      traits:
        - type: resource-quota
          properties:
            cpu: "2"
            memory: "4Gi"

    - name: external-dns
      type: helm-release
      dependsOn: [cilium] # <-- Also waits for CNI; deploys in parallel with ingress-nginx
      properties:
        chart: external-dns
        repo: https://kubernetes-sigs.github.io/external-dns/
        version: "1.14.3"
        namespace: external-dns

  # An Application's policies, for all components in this plane. No topology: a plane goes where its blueprint is used
  policies:
    - name: keep-crds
      type: garbage-collect
      properties:
        order: dependency
        rules:
          - selector:
              resourceTypes: [CustomResourceDefinition]
            strategy: never

  # Optional: an Application's workflow. Without one, each component is set up once those in its dependsOn are healthy.
  # See "ClusterPlane Workflow and Deployment Order"
  # workflow:
  #   steps:
  #     - name: cni
  #       type: apply-component
  #       properties: { component: cilium }
  #     - name: approve
  #       type: suspend
  #     - name: ingress
  #       type: apply-component
  #       properties: { component: ingress-nginx }
  #     - name: dns
  #       type: apply-component
  #       properties: { component: external-dns }

  # Outputs exposed to other planes or blueprints
  outputs:
    - name: ingressClass
      valueFrom:
        component: ingress-nginx
        fieldPath: status.ingressClassName

    - name: clusterDNS
      valueFrom:
        component: external-dns
        fieldPath: status.dnsZone

status:
  # ClusterPlane is a template — its status reflects publishing state, not runtime.
  # Runtime state (phase, workflow, component health, outputs) is in status.planes[]
  # of each SpokeCluster that has the plane.
  phase: Published # Draft, Published, Deprecated

  # Current published revision
  currentRevision: networking-v2.3.1
  currentVersion: "2.3.1"

  # Revision history (immutable snapshots)
  revisions:
    - name: networking-v2.3.1
      version: "2.3.1"
      created: "2024-12-24T10:00:00Z"
      createdBy: "jane@company.com"
      digest: "sha256:abc123..." # Hash of spec for integrity
      changelog: "Updated ingress-nginx to 4.8.3 (security patch)"

    - name: networking-v2.3.0
      version: "2.3.0"
      created: "2024-12-20T14:30:00Z"
      createdBy: "bob@company.com"
      digest: "sha256:def456..."
      changelog: "Added external-dns component"

    - name: networking-v2.2.0
      version: "2.2.0"
      created: "2024-11-15T09:00:00Z"
      createdBy: "jane@company.com"
      digest: "sha256:ghi789..."
      changelog: "Upgraded Cilium to 1.14.x"

  # How many revisions to keep
  revisionHistoryLimit: 10

  observedGeneration: 3
  lastUpdated: "2024-12-24T10:00:00Z"
```

##### Cloud Infrastructure as a ClusterPlane

All cluster infrastructure, including cloud resources like VPC, EKS, and node pools, is expressed as ClusterPlane components. There are three stages. What differs is where a plane's components go, and when:

| Stage | Runs | Goes to | Where it is written | For example |
| --- | --- | --- | --- | --- |
| **Shared** | First, once for many clusters | The hub | Inside a [SharedInfrastructure](#shared-infrastructure) | A VPC, a DNS zone |
| **Provision** | Next, once for each cluster | The hub | A `ClusterPlane` with `stage: provision` | IAM, the control plane, node pools |
| **Deploy** | Once the cluster is connected | The cluster | A `ClusterPlane` with `stage: deploy`, which is the default | CNI, ingress, monitoring |

A blueprint lists planes of both the last two stages, and is all that a cluster follows. The stage is on the plane, since its components work in one place only: an EKS control plane can't be made from inside the cluster it is for. It can't change from one version of a plane to the next.

The plane below is for the Provision stage. It makes a VPC for each cluster; where several share one, the VPC is shared infrastructure instead. [Mode 1](#mode-1-provision---create-new-cluster) has how a cluster is made from such planes.

1. **Composability**: Cloud infrastructure uses the same model as application infrastructure
2. **Versioning**: VPC/cluster changes are versioned and can be rolled back
3. **Separation of concerns**: Cloud provisioning is a plane owned by the platform team
4. **Blueprint integration**: Everything is in a blueprint, not scattered across CRDs

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: aws-foundation
  namespace: vela-system
  labels:
    plane.oam.dev/owner: platform-team
    plane.oam.dev/category: cloud-infrastructure
  annotations:
    plane.oam.dev/publishVersion: "1.2.0"
spec:
  description: "AWS cloud infrastructure foundation - VPC, EKS cluster, and node pools"

  # Its components go to the hub, before there is a cluster
  stage: provision

  changelog: |
    ## 1.2.0
    - Upgraded to Kubernetes 1.28
    - Added GPU node pool for ML workloads

  # Cloud infrastructure expressed as components
  # Uses terraform-module or crossplane-resource component types
  components:
    - name: vpc
      type: terraform-module
      properties:
        source: "terraform-aws-modules/vpc/aws"
        version: "5.0.0"
        values:
          name: "${cluster.name}-vpc"
          cidr: "10.0.0.0/16"
          azs:
            [
              "${provider.region}a",
              "${provider.region}b",
              "${provider.region}c",
            ]
          private_subnets: ["10.0.1.0/24", "10.0.2.0/24", "10.0.3.0/24"]
          public_subnets: ["10.0.101.0/24", "10.0.102.0/24", "10.0.103.0/24"]
          enable_nat_gateway: true
          single_nat_gateway: false
          enable_dns_hostnames: true
          tags:
            "kubernetes.io/cluster/${cluster.name}": "shared"

    - name: eks-cluster
      type: terraform-module
      dependsOn: [vpc] # Wait for VPC to be ready
      properties:
        source: "terraform-aws-modules/eks/aws"
        version: "19.0.0"
        values:
          cluster_name: "${cluster.name}"
          cluster_version: "1.28"
          vpc_id: "${vpc.outputs.vpc_id}"
          subnet_ids: "${vpc.outputs.private_subnets}"
          cluster_endpoint_public_access: false
          cluster_endpoint_private_access: true
          enable_irsa: true
          cluster_addons:
            coredns:
              most_recent: true
            kube-proxy:
              most_recent: true
            vpc-cni:
              most_recent: true

    - name: node-pool-system
      type: terraform-module
      dependsOn: [eks-cluster]
      properties:
        source: "terraform-aws-modules/eks/aws//modules/eks-managed-node-group"
        values:
          name: "system"
          cluster_name: "${eks-cluster.outputs.cluster_name}"
          subnet_ids: "${vpc.outputs.private_subnets}"
          instance_types: ["m5.large"]
          min_size: 3
          max_size: 6
          desired_size: 3
          labels:
            role: system
          taints:
            - key: CriticalAddonsOnly
              value: "true"
              effect: NO_SCHEDULE

    - name: node-pool-workload
      type: terraform-module
      dependsOn: [eks-cluster]
      properties:
        source: "terraform-aws-modules/eks/aws//modules/eks-managed-node-group"
        values:
          name: "workload"
          cluster_name: "${eks-cluster.outputs.cluster_name}"
          subnet_ids: "${vpc.outputs.private_subnets}"
          instance_types: ["m5.xlarge", "m5.2xlarge"]
          min_size: 2
          max_size: 20
          desired_size: 3
          capacity_type: "SPOT" # Cost optimization
          labels:
            role: workload

  # Outputs used by other planes and for connectivity setup
  outputs:
    - name: vpcId
      valueFrom:
        component: vpc
        fieldPath: outputs.vpc_id

    - name: clusterEndpoint
      valueFrom:
        component: eks-cluster
        fieldPath: outputs.cluster_endpoint

    - name: clusterCertificateAuthority
      valueFrom:
        component: eks-cluster
        fieldPath: outputs.cluster_certificate_authority_data

    - name: clusterName
      valueFrom:
        component: eks-cluster
        fieldPath: outputs.cluster_name

status:
  # ClusterPlane is a template; runtime state (component health, outputs) lives on
  # each spoke Cluster's status.planes[] for the clusters using this plane.
  phase: Published
  currentRevision: aws-foundation-v1.2.0
  currentVersion: "1.2.0"
```

**Why Cloud Infrastructure as a ClusterPlane?**

| Concern        | Without (clusterSpec)            | With (ClusterPlane)                         |
| -------------- | -------------------------------- | ------------------------------------------- |
| Versioning     | Embedded in Cluster CRD          | Independent versioning, immutable revisions |
| Reusability    | Copy-paste across clusters       | Reference same plane revision               |
| Team ownership | Platform owns entire Cluster CRD | Networking team owns VPC, platform owns EKS |
| Testing        | Test entire cluster provisioning | Test VPC plane independently                |
| Rollback       | Rollback entire cluster          | Rollback just the component that failed     |
| GitOps         | Large Cluster CRDs in git        | Modular plane definitions                   |

##### ClusterPlane Versioning Strategy

ClusterPlane uses semantic versioning with immutable revisions, following the same pattern as KubeVela's Application CRD. Version publishing is controlled via the `plane.oam.dev/publishVersion` annotation.

**Version Semantics (SemVer):** MAJOR (breaking changes), MINOR (new features), PATCH (bug fixes)

**Publishing Flow:**

1. **Draft mode**: No annotation → iterate freely, no revision created
2. **Publish**: Add `plane.oam.dev/publishVersion: "2.3.1"` → creates immutable `ClusterPlaneRevision/networking-v2.3.1`
3. **Continue**: Bump version to "2.4.0" → new revision, previous remains available

**Version Collision Rules:**

| Scenario                                | Result                            |
| --------------------------------------- | --------------------------------- |
| Same version + same content             | SUCCESS (idempotent, GitOps-safe) |
| Same version + different content        | REJECTED (must bump version)      |
| Delete revision referenced by blueprint | REJECTED                          |

**Admission Webhook for Version Validation:**

```yaml
# Admission webhook validates version changes and collision prevention
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingWebhookConfiguration
metadata:
  name: clusterplane-version-validation
webhooks:
  - name: version.plane.oam.dev
    rules:
      - apiGroups: ["core.oam.dev"]
        resources: ["clusterplanes"]
        operations: ["CREATE", "UPDATE"]
    # Validates:
    # 1. If publishVersion annotation exists, check for collision
    # 2. Same version + different content = REJECT
    # 3. Same version + same content = ALLOW (idempotent)
  - name: revision.plane.oam.dev
    rules:
      - apiGroups: ["core.oam.dev"]
        resources: ["clusterplanerevisions"]
        operations: ["DELETE"]
    # Prevents deletion of revisions referenced by blueprints
```

**How Teams Publish Versions:**

```yaml
# STEP 1: Draft mode - iterate on the plane without publishing
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: networking
  # No publishVersion annotation = draft mode
spec:
  owner:
    team: platform-networking
    contacts: ["netops@company.com"]

  components:
    - name: ingress-nginx
      type: helm-release
      properties:
        chart: ingress-nginx
        version: "4.9.0"
    # ... rest of components
---
# STEP 2: Ready to publish - add the annotation
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: networking
  annotations:
    # Publish version using resource-specific annotation
    plane.oam.dev/publishVersion: "2.4.0"
spec:
  owner:
    team: platform-networking
    contacts: ["netops@company.com"]

  # Changelog documents what changed (recommended but optional)
  changelog: |
    ## 2.4.0
    - Added Gateway API support
    - Upgraded ingress-nginx to 4.9.0
    - BREAKING: Removed legacy annotation support

  components:
    - name: ingress-nginx
      type: helm-release
      properties:
        chart: ingress-nginx
        version: "4.9.0"
    # ... rest of components
```

**Publishing with kubectl apply (GitOps-compatible):**

```bash
# Draft mode: Apply without publishVersion annotation
$ kubectl apply -f clusterplane-networking.yaml
clusterplane.core.oam.dev/networking created

# Make changes, iterate...
$ kubectl apply -f clusterplane-networking.yaml
clusterplane.core.oam.dev/networking configured

# Ready to publish: Add annotation and apply
$ kubectl apply -f clusterplane-networking.yaml  # now has publishVersion: "2.4.0"
clusterplane.core.oam.dev/networking configured
clusterplanerevision.core.oam.dev/networking-v2.4.0 created

# Verify the revision was created
$ kubectl get clusterplanerevision -l core.oam.dev/plane-name=networking
NAME                 VERSION   AGE
networking-v2.4.0    2.4.0     5s
networking-v2.3.1    2.3.1     2d

# Try to republish same version with different content = ERROR
$ kubectl apply -f clusterplane-networking-modified.yaml  # has publishVersion: "2.4.0"
Error from server: admission webhook "version.plane.oam.dev" denied the request:
version "2.4.0" already published with different content. Use a new version (e.g., 2.4.1).
```

**Referencing Versions in Blueprints:**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
spec:
  planes:
    # Option 1: Pin to exact revision (recommended for production)
    - name: networking
      ref:
        name: networking
        revision: networking-v2.3.1 # Explicit revision

    # Option 2: Pin to version (resolves to revision)
    - name: security
      ref:
        name: security
        version: "1.8.0" # Resolves to security-v1.8.0

    # Option 3: Use latest (for dev/staging, auto-updates)
    - name: observability
      ref:
        name: observability
        # No revision or version = latest

    # Option 4: Version constraint (auto-upgrade within range)
    - name: storage
      ref:
        name: storage
        versionConstraint: ">=1.0.0 <2.0.0" # Any 1.x version
```

**CLI Commands for Versioning:**

```bash
# Publish a new version (sets publishVersion annotation)
# This is equivalent to kubectl apply with plane.oam.dev/publishVersion annotation
$ vela plane publish networking --version 2.4.0 --changelog "Added Gateway API support"

Publishing networking v2.4.0...
  → Setting annotation: plane.oam.dev/publishVersion: "2.4.0"
  → Creating ClusterPlaneRevision/networking-v2.4.0

✓ Published networking-v2.4.0

# List all revisions of a plane
$ vela plane revisions networking

REVISION              VERSION   CREATED                 BY                  ACTIVE
networking-v2.4.0     2.4.0     2024-12-25 09:00:00    jane@company.com    ✓
networking-v2.3.1     2.3.1     2024-12-24 10:00:00    jane@company.com
networking-v2.3.0     2.3.0     2024-12-20 14:30:00    bob@company.com
networking-v2.2.0     2.2.0     2024-11-15 09:00:00    jane@company.com

# Show diff between versions
$ vela plane diff networking --from v2.3.0 --to v2.3.1

--- networking-v2.3.0
+++ networking-v2.3.1
@@ spec.components[0].properties @@
-  version: "4.8.2"
+  version: "4.8.3"

@@ spec.components[1].properties.values.hubble.relay @@
+  enabled: true

# Rollback to previous version (creates new revision by setting new publishVersion)
$ vela plane rollback networking --to-revision networking-v2.3.0

Rolling back networking to v2.3.0...
  → Resetting spec to v2.3.0 configuration
  → Setting annotation: plane.oam.dev/publishVersion: "2.3.2"
  → Creating new revision networking-v2.3.2 (based on v2.3.0)

Proceed? [y/N]: y
✓ Rollback complete. New revision: networking-v2.3.2

# Promote a plane version to blueprints (updates blueprint's plane reference)
$ vela plane promote networking --version 2.4.0 --blueprint production-standard

Promoting networking v2.4.0 to blueprint production-standard...
  → Blueprint currently uses: networking-v2.3.1
  → Will update to: networking-v2.4.0

Changes in v2.4.0:
  - Added Gateway API support
  - Upgraded ingress-nginx to 4.9.0
  - BREAKING: Removed legacy annotation support

⚠ This is a MAJOR version change. Proceed with caution.
Proceed? [y/N]:
```

##### ClusterPlaneRevision CRD

As cluster fleets scale, storing revision history directly in `status.revisions` encounters Kubernetes etcd size limits (~1MB per object). To address this, we introduce `ClusterPlaneRevision` as a separate CRD—following the same pattern as `ApplicationRevision`.

**Why a Separate CRD?**

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    CLUSTERPLANEREVISION RATIONALE                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  PROBLEM: Status.revisions grows unbounded                                  │
│  ─────────────────────────────────────────────                              │
│  • Each revision stores: spec snapshot, component versions, outputs         │
│  • 10 revisions × 100KB each = 1MB (etcd limit)                             │
│  • Fleet of 100+ clusters amplifies this issue                              │
│                                                                             │
│  SOLUTION: Separate ClusterPlaneRevision CRDs                               │
│  ─────────────────────────────────────────────                              │
│  • ClusterPlane status stores only: currentRevision, revisionCount          │
│  • Full history stored in ClusterPlaneRevision objects                      │
│  • Enables compression (like ApplicationRevision)                           │
│  • Garbage collection via revisionHistoryLimit                              │
│                                                                             │
│  RELATIONSHIP:                                                              │
│                                                                             │
│  ClusterPlane (networking)                                                  │
│    │                                                                        │
│    ├── ClusterPlaneRevision (networking-v2.3.1) ◄── currentRevision         │
│    ├── ClusterPlaneRevision (networking-v2.3.0)                             │
│    ├── ClusterPlaneRevision (networking-v2.2.0)                             │
│    └── ... (up to revisionHistoryLimit)                                     │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

**ClusterPlaneRevision Spec:**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlaneRevision
metadata:
  name: networking-v2.3.1
  namespace: vela-system
  labels:
    core.oam.dev/plane-name: networking
    core.oam.dev/plane-version: "2.3.1"
  ownerReferences:
    - apiVersion: core.oam.dev/v1beta1
      kind: ClusterPlane
      name: networking
      uid: abc-123-def
spec:
  # Immutable snapshot of the ClusterPlane spec at this version
  planeSnapshot:
    version: "2.3.1"
    owner:
      team: platform-networking
      contacts: ["netops@company.com"]

    components:
      - name: ingress-nginx
        type: helm-release
        properties:
          chart: ingress-nginx
          repo: https://kubernetes.github.io/ingress-nginx
          version: "4.8.3"
          values:
            controller:
              replicaCount: 2

      - name: cilium
        type: helm-release
        properties:
          chart: cilium
          repo: https://helm.cilium.io
          version: "1.14.4"

    outputs:
      - name: ingressClass
        valueFrom:
          component: ingress-nginx
          fieldPath: status.ingressClassName

  # Metadata about this revision
  revisionMeta:
    created: "2024-12-24T10:00:00Z"
    createdBy: "jane@company.com"
    changelog: "Updated ingress-nginx to 4.8.3 (security patch CVE-2024-1234)"
    digest: "sha256:abc123def456..." # Hash of spec for integrity verification
    parentRevision: "networking-v2.3.0" # Previous revision (for diff)

  # Compression settings (optional, for large specs)
  compression:
    type: gzip # or zstd, none
    # When enabled, planeSnapshot is compressed in storage

status:
  # Whether this revision was successfully applied
  succeeded: true

  # Which clusters are currently using this revision
  activeInClusters:
    - name: production-us-east-1
      syncedAt: "2024-12-24T10:05:00Z"
    - name: production-us-west-2
      syncedAt: "2024-12-24T10:06:00Z"

  # Outputs produced by this revision (cached for cross-plane references)
  outputs:
    ingressClass: nginx
    clusterDNS: "cluster.example.com"

  # What it made on each cluster is tracked by ResourceTrackers that the SpokeCluster owns
```

**Updated ClusterPlane Status (Lightweight):**

With `ClusterPlaneRevision` CRDs, the ClusterPlane status becomes lightweight:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: networking
spec:
  # ... (unchanged)
status:
  phase: Published # Draft, Published, Deprecated

  # Reference to current published revision (not embedded)
  currentRevision:
    name: networking-v2.3.1
    version: "2.3.1"
    digest: "sha256:abc123..."

  # Total revision count (for monitoring/alerting)
  revisionCount: 15

  # How many revisions to keep (GC deletes oldest beyond this)
  revisionHistoryLimit: 10

  observedGeneration: 3
  lastUpdated: "2024-12-24T10:00:00Z"
```

**Revision Lifecycle:**

1. **Create**: On publishVersion annotation, controller creates immutable ClusterPlaneRevision with spec snapshot, content digest, and OwnerReference
2. **Deploy**: For each target cluster, run the plane's workflow, record what it makes, and update `activeInClusters`
3. **GC**: When `revisionCount > revisionHistoryLimit`, delete oldest revisions where `activeInClusters` is empty and not referenced by blueprints

**CLI Commands:**

```bash
vela plane revisions <name>                      # List revisions
vela plane revision <rev> --show-spec            # Show details
vela plane diff <name> --from v1 --to v2         # Compare revisions
vela plane gc <name> --keep 5                    # Force GC

Garbage collecting old revisions...
  → Keeping: networking-v2.3.1, networking-v2.3.0, networking-v2.2.0,
             networking-v2.1.0, networking-v2.0.0
  → Deleting: networking-v1.9.0, networking-v1.8.0

✓ Deleted 2 old revisions
```

##### Cross-Cluster Dependency Handling

Some clusters cannot do their work without others: a workload cluster needs the database its region's persistence cluster runs, and an endpoint of the LLM cluster. A blueprint says so in `requires`:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: workload
  namespace: vela-system
  annotations:
    blueprint.oam.dev/publishVersion: "3.0.0"
spec:
  requires:
    - name: db
      blueprint: persistence
      version: ">=2.0.0 <3.0.0"
      sameLabels: [region]
    - name: llm
      blueprint: llm
      version: "^1.4.0"
      use: all
  planes:
    - name: apps
      ref: { name: apps }
---
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: apps
  namespace: vela-system
spec:
  components:
    - name: database-config
      type: k8s-objects
      properties:
        objects:
          - apiVersion: v1
            kind: ConfigMap
            metadata: { name: database, namespace: apps }
            data: { host: $(context.requires.db.planes.postgres.host) }
```

| Field | Meaning |
| --- | --- |
| `name` | What the planes read it by. Letters, digits and underscores |
| `blueprint` | The `ClusterBlueprint`, in the same namespace, that the other cluster follows |
| `version` | The semver range its version has to be in |
| `sameLabels` | Labels whose values both clusters have to share. A cluster that lacks one of them is sent nothing |
| `use` | `one` (default): exactly one cluster has to match. `all`: every one that does is used, and there has to be at least one |

It names a blueprint and labels, never a cluster, as clusters in a pool are replaced and their names are not used again. It is part of the blueprint's version, so what a version needs is fixed when it is published.

What isn't a cluster, such as the region's VPC, is [shared infrastructure](#shared-infrastructure). A cluster names that in `shared`, and no blueprint requires it.

**When it is published.** A blueprint is not published if a requirement's range is not valid, if it would require itself, directly or through others, or if one of its planes reads a requirement it does not have.

**What a cluster waits for.** A cluster is sent a revision once what it requires is there: following that blueprint at a version in the range, connected, healthy, and in no running rollout. Until then it stays on the revision it has, and says why. This holds however the revision was assigned: by a rollout, by a pool making a new member, or by a cluster joining. With `use: one`, several matches hold the cluster too: picking one of them would be a guess.

```mermaid
flowchart TD
    A["A revision is assigned"] --> B{"Clusters on the blueprint it requires,<br/>in the version range,<br/>with the same labels?"}
    B -->|none| W["Stays on the revision it has,<br/>and says what it waits for"]
    B -->|"several, and use: one"| W
    B -->|"one, or use: all"| C{"Connected, healthy,<br/>and in no running rollout?"}
    C -->|no| W
    C -->|yes| D["Matched, and its outputs are read"]
    D --> E["The revision is sent"]
    W -->|looked at again| B
```

**What it reads.** `$(context.requires.<name>.planes.<plane>.<output>)` is an output of a plane there. With `use: all`, `$(context.requires.<name>)` is a list of `{cluster, planes}`, read whole. When an output changes, the clusters that read it are brought up to date. Outputs are kept in status, so they are never credentials: an output gives an address and the name of a Secret or identity, and each cluster gets the credential itself from its secret store.

**Once it is running.** A cluster keeps what it was given:

| What happens to the other cluster | The cluster that requires it |
| --- | --- |
| It is unhealthy or out of reach | Is left running, with the values it has. An outage in one cluster does not spread by changing others |
| It is to leave the range, be detached or be deleted | That is refused, naming who requires it |
| It is on its way out of its pool, and one other cluster meets the requirement | Moves to that one |
| It is on its way out, and none or several do | Keeps what it has |

**Doing it all the same.** `spec.breakRequirements` on a `ClusterRollout`, or the annotation `cluster.oam.dev/break-requirements: "true"` on the `SpokeCluster`, lets the change through. It is never the default: the rollout lists what it broke in `status.brokenRequirements`, and the cluster gets a `RequirementsBroken` event.

A `SpokeCluster` shows what it was matched with, and what it waits for:

```yaml
status:
  requirements:
    - name: db
      revision: workload-v3.0.0 # the revision of its own blueprint that asks for it
      blueprint: persistence
      version: ">=2.0.0 <3.0.0"
      use: one
      clusters:
        - name: eu-persistence-k7x2p
          revision: persistence-v2.1.0
          planes:
            - name: postgres # only planes that are read
              outputs: { host: pg.eu.internal }
      met: true
```

A cluster that waits for its next revision has the entries of both, told apart by `revision`.

![The Cluster Graph in VelaUX, with shared infrastructure on the left and the clusters that read it](../resources/cluster-infrastructure/cluster-graph.png)

*What clusters need of each other, and of shared infrastructure. Sample data.*

**Not covered.** A requirement is on a blueprint's version, not on that of one plane in it. The order in which several blueprints are rolled out is a `ClusterRollout`'s; `requires` keeps it safe whatever that order is.

This replaces `crossClusterInputs`, which named a cluster and a plane in each `ClusterPlane`, and had caches and fallbacks of its own. A plane that names a cluster cannot be reused, and a fallback value hides that something is missing.

##### Shared Infrastructure

> **Status:** built in the POC and proved on k3d, with a stand-in for the VPC: a pool that waits for it, an edit that reaches its clusters with none replaced, deletion refused while it is used, and a pool moved from one VPC to another. Reading `$(context.shared...)` in the `spec.credential` of a cluster in no pool is not built, and nothing here has run against a real cloud.

Some infrastructure belongs to no one cluster: a region's VPC, a transit gateway, a DNS zone. Several clusters use it, it has to be there before the first of them, and it outlives every one. A `SharedInfrastructure` is one such thing. Its plane is written inside it, and is set up once, on the hub:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SharedInfrastructure
metadata:
  name: network-us-east
  namespace: vela-system
  labels: { region: us-east-1 }
spec:
  # What a ClusterPlane has, apart from a parameter and a version
  plane:
    components:
      - name: vpc
        type: crossplane-vpc
        properties:
          name: $(context.infrastructure.name)
          region: us-east-1
          cidr: 10.20.0.0/16
    outputs:
      - name: vpcId
        valueFrom: { component: vpc, fieldPath: status.vpcId }
  # delete (default) or orphan: what becomes of what it made when it is deleted
  deletionPolicy: orphan
```

A cluster says what it uses in `shared`, by name, and reads what that gives:

```yaml
kind: ClusterPool
metadata: { name: web, namespace: vela-system }
spec:
  template:
    spec:
      shared:
        network: { name: network-us-east }
        dns: { name: dns-global }
      blueprintRef: { name: production-standard }
      properties:
        cluster: { vpcId: $(context.shared.network.vpcId) }
```

```
SharedInfrastructure network-us-east ◄──┬── ClusterPool web        shared.network
                                        ├── ClusterPool batch      shared.network
                                        └── SpokeCluster legacy-1  shared.network
```

| | How it works |
| --- | --- |
| **Which one a cluster uses** | The one it names, in its own namespace. Nothing is matched or guessed |
| **In a pool** | `shared` is in `template.spec`, as it is a `SpokeCluster`'s field, so every member uses the same |
| **Who can read it** | `$(context.shared.<name>.<output>)` is for a `SpokeCluster`'s spec and for the `properties` in a blueprint. A plane can't read it, and takes a parameter instead, so that it works anywhere |
| **A blueprint that reads it** | Needs every cluster that follows it to have that name in `shared`. One without is refused, and a rollout leaves it and says why |
| **Waiting** | A cluster is made, and its planes are sent, once everything in `shared` is healthy. A pool makes no member until then |
| **Changing it** | An edit is applied at once, as to an `Application`. See [below](#changing-what-is-shared) |
| **Deletion** | Refused while a cluster, a pool or other shared infrastructure names it. After that, `deletionPolicy` applies |
| **On other shared infrastructure** | It may have `shared` too: a network that needs the DNS zone for all regions. A circle is refused |
| **What its plane reads** | `$(context.infrastructure.name)`, its labels, its sources, and `$(context.shared...)`. There is no `context.cluster` |
| **Who may make one** | Platform admins, in `vela-system` or another namespace of the platform's. One in a project's namespace is refused. Its plane runs on the hub with KubeVela's own rights, so making one is as powerful as any change to the hub |

`requires` in a blueprint is for [other clusters](#cross-cluster-dependency-handling), and never matches shared infrastructure.

###### Where Shared Things Go

| | Where it goes |
| --- | --- |
| One cluster uses it | A [Provision plane](#mode-1-provision---create-new-cluster) in the cluster's blueprint |
| Several clusters or pools use it | A `SharedInfrastructure` |
| It has a service of its own, that others use too | [That service](#what-has-its-own-service-cloud-accounts), asked by a plane |

###### What Has Its Own Service: Cloud Accounts

Every EKS cluster needs an AWS account to be in, and one account has room for several. Accounts take a while to make, so spares have to be ready, and how much still fits in one depends on its quotas.

**KubeVela doesn't manage them.** Accounts carry billing, security policy, quotas and an owner, and things that aren't clusters use them too. An organisation that has many has a service for them, and a pool in KubeVela would be a second one, with its own idea of what is free. So a cluster asks that service for an account, and gives it back:

```
new cluster ──► plane account ──► "an account for web-k7x2p, 3000 vCPUs"
                    │                          │
                    │                    the service picks one, keeps spares ready,
                    │                    knows the limits, and cleans up
                accountId ◄────────────────────┘
                    │
                    ▼
                plane cluster ──► EKS

cluster deleted ──► its other planes are gone ──► "web-k7x2p is done with it"
```

It is the first Provision plane of the blueprint, and the others read its output:

```yaml
kind: ClusterBlueprint
metadata: { name: llm }
spec:
  planes:
    - name: account
      ref: { name: aws-account }
    - name: cluster
      ref: { name: eks-cluster }
      dependsOn: [account]
    # ... and what runs on it
```

What the service has to do:

| | Why |
| --- | --- |
| Give the same account when asked again for the same cluster | KubeVela asks again after an error or a restart |
| Be able to say that it isn't ready yet | The cluster waits, and doesn't fail |
| Take an account back, more than once if need be | Planes go in reverse order, so this is last, once nothing of the cluster is left in the account |

**How the plane asks.** The component has to do something when it is deleted. A workflow step doesn't: nothing runs it again then. Crossplane or Terraform does where there is a provider for the service. For any other HTTP API it is what KEP-2.40, Compositions, is for: `#apply` asks, and `#delete` gives back.

> **To be proven.** Compositions are a draft of their own, and have not been run from a plane. The call needs a credential, which may be in no output, status or log.

###### Changing What Is Shared

There is one VPC, so every cluster in it gets a change together. A version or a rollout would not alter that, so a `SharedInfrastructure` has neither.

| | What happens |
| --- | --- |
| **An edit** | Applied at once. Its workflow runs again, and a `suspend` step in it asks for an approval first |
| **An output's value changes** | *Read by a Deploy plane:* that plane is applied again. *Read by a Provision plane:* the cluster keeps what it was made with. In a pool it is outdated, and is replaced as `updateStrategy` says, unless the plane that takes the value can [change it in place](#in-place-or-a-new-cluster) |
| **An output is taken away** | Refused while anything reads it |
| **Undo** | Apply the former spec again. That can't bring back what the cloud has deleted |
| **A canary** | Another one: a second network, with one pool moved onto it first |

> **Open: edits that destroy.** A new address range makes most providers delete the VPC and make another, under every cluster in it. A provider's own guard against that is the best one, where it has one. Whether KubeVela should have a list of what may be changed, as `inPlace` is for clusters, is not settled.

###### Objects That More Than One of Them Makes

> **Status:** built in the POC and proved on k3d with a Namespace that two of them make.

Two networks in two regions may both need the Namespace `networking` and the same cloud `ProviderConfig` on the hub. What the planes of shared infrastructure make is therefore shared, in the way the `shared-resource` policy does it for Applications, with no policy to write:

| | What happens |
| --- | --- |
| The first to apply an object | Makes it, and owns it |
| The next | Is added to its `app.oam.dev/shared-by`, and changes nothing else |
| One of them is deleted | It comes off the list. If it owned the object, the next on the list does now |
| The last one is deleted | The object goes too |

**They have to want the same thing.** If the second wants an object that differs from what the owner applied, its plane is `Failed`, and says which object, who owns it and which fields differ. The policy ignores such a difference. Here that would be a VPC that looks healthy with the wrong address range, which changes under running clusters on the day its first owner is deleted.

An object that belongs to an Application is refused, unless the Application shares it as well.

###### Why It Is a Kind of Its Own

Earlier drafts had a `scope: shared` on the `ClusterPlane`. The first cluster to refer to the plane created it, and the plane's status held its outputs and consumers.

**A plane is a template, and a VPC is a thing.** A VPC has health, outputs, clusters that use it and an end. With `scope: shared`, one template can be only one VPC. A second region needs a copy of the plane, then a copy of the plane that names it, and of the blueprint that lists that.

| Option | For | Against |
| --- | --- | --- |
| **`scope: shared` on the plane** (earlier drafts) | No extra object. Made when first needed, cleaned up when last used | One of each. The copies spread to whatever uses it. Two blueprints can ask for different versions of the one thing |
| **`scope: shared`, one for each region** (or other label) | One plane for all regions, with no object to write | A VPC is made because a cluster has a label, so a mistyped one makes a VPC. What differs by region has no place to be written |
| **It follows a blueprint, found through `requires`** (the POC) | One definition for all regions, versions, rollouts, and a range that is checked | Three objects for one VPC. There are few of each shared thing, so little is reused, and a rollout has nothing to go through in steps. Two that match leave the clusters waiting |
| **A `shared` blueprint owned by the pool** | Nothing to make beside the pool | Two pools can't share it, and moving from one to the other replaces every cluster |
| **A `SpokeCluster` that stands for the hub** | Little to build | Every `SpokeCluster` is a real cluster, and people and code rely on it: placement, pools, metrics, credentials, fleet counts |
| **An `Application` on the hub, with its IDs copied by hand** | Works today, and is right for infrastructure that never changes | Nothing ties it to its clusters: no waiting, no refusal to delete, and a copied ID goes stale silently |
| **Owned by a cluster** | One object fewer, and a clear owner | Clusters are replaced routinely, and the VPC would go with its owner |
| **`SharedInfrastructure` with its plane inside** | One object for each real thing. Each cluster says in plain words which it uses | One more kind. Two regions have the plane written twice. No versions, and no range to check |

###### Scenarios

Each has the same setup unless it says otherwise: the VPC of `us-east-1`, a pool `web` of three clusters in it, and a pool `batch` of two that is another team's.

**1. The first cluster in a new region.** The platform team opens `eu-west-1` with a second `SharedInfrastructure` and a pool that names it. Both may be applied together: the pool waits, and says `shared.network: network-eu-west is not healthy`.

**2. The VPC changes under running clusters.** All five get the change together. An approval in its workflow is the place to stop and look, and another region is the place to try it.

**3. Two teams want different things.** `web` is ready for new route tables, `batch` is not. One VPC can't be both, so `web` moves to a second one, as in scenario 7.

**4. A pool replaces a member.** The new cluster needs the VPC's ID before it exists. The pool fills it in as it makes the member. **A pool can't add or replace members while something in its `shared` is unhealthy**, so a health check there should report only what would stop a new cluster from working.

**5. The pools are scaled to zero overnight, and back up in the morning.** The VPC stays, and so does its cost. It goes only when someone deletes it. A pool with no members still counts as using it.

**6. An output changes.** See [Changing What Is Shared](#changing-what-is-shared). A Provision plane should read only what a cluster is made with: reading a value that changes often replaces the pool each time.

**7. Moving to a new VPC, blue/green.** Make `network-us-east-b` and change the name in `web`'s `shared`. The members are outdated, and are replaced one at a time on the new VPC and drained from the old one. When nothing names the old VPC and no member made in it is left, it can be deleted. A cluster in no pool can't be moved, and the change is refused there.

**8. The VPC is unhealthy, or the hub is down.** Running clusters are left alone, with the values they have, in both cases. New clusters wait.

**9. The VPC is deleted while in use.** Refused, naming what uses it. The override is the one there is for clusters: `cluster.oam.dev/break-requirements: "true"`. A cluster counts until what its Provision planes made is gone, since a cloud refuses to delete a VPC that a cluster is still being removed from. `status.members[].shared` on the pool names what each was made with. The check is made again when the deletion is carried out, as a cluster may have been made in between.

**10. The VPC is already there, made by another team.** A `SharedInfrastructure` whose plane makes nothing in the cloud: a `ConfigMap` with the ID, which its output reads, or a source that looks it up. Moving it under KubeVela later changes nothing for the clusters.

**11. A Tenant wants to use it.** Tenants don't see any of this. Their Applications run on clusters that are in the VPC, and only platform admins write clusters and pools.

###### Deferred: Pools of Shared Infrastructure

Some shared things run out, and another is needed. Accounts were the case for it, and they [have a service of their own](#what-has-its-own-service-cloud-accounts). Nothing else has turned up that needs it yet, so there is no kind for it. This is what was worked out, for when something does:

| | |
| --- | --- |
| **The shape** | An `InfrastructurePool` makes `SharedInfrastructure`s from a template, as a `ClusterPool` makes `SpokeCluster`s. A cluster writes `shared: { network: { pool: vpcs } }` and is given one, which it keeps |
| **How it scales** | What runs out differs: accounts by quota, VPCs by addresses, log stores by load. So there is a plain form, `capacity` and `spare`, and CUE for the rest, which answers two questions: how many should there be, and does this cluster fit in that one |
| **Where its facts come from** | [Sources](#parameters-values-and-outputs), which cache and keep the last good answer. The CUE decides, and fetches nothing |
| **What the CUE can't change** | The pool stays between `min` and `max`, never takes away one that is in use, and does nothing when the rules fail |
| **Left out** | One cluster that takes several, such as bare-metal hosts, and moving a cluster from one to another |

`shared` is a map of objects, `{ name: ... }`, so that `pool` can be added without changing what clusters already say.

###### Limits and Open Points

- **Outputs are strings.** A list, such as a VPC's subnets, can't be read as one. Until it can, a cluster's component finds subnets by tag, or each has an output.
- **One namespace.** `shared` names something in the cluster's own namespace, so clusters in another can't use what is in `vela-system`.
- **The hub's failure.** Shared infrastructure is reconciled by the hub alone. While the hub is down nothing corrects drift in it, and a hub that is rebuilt has to take over what is there.
- **To be proven in the cloud.** The POC uses a stand-in for the VPC on k3d. That shows the ordering and the refusals, not how a cloud behaves when a real one changes.

![A shared VPC in VelaUX, with its outputs, components and the clusters and pool that use it](../resources/cluster-infrastructure/shared-infrastructure.png)

*One VPC, what it gives, and what uses it. Sample data.*

###### What It Replaces

| Earlier drafts | Now |
| --- | --- |
| `ClusterPlane.spec.scope`, `sharedWith` | Neither. A plane that is shared is written in a `SharedInfrastructure` |
| `ClusterPlane.status.consumers`, `sharedInstance` | `SharedInfrastructure.status`: health, outputs and components. What uses it is worked out from the clusters and pools, and VelaUX shows it |
| `SpokeCluster.spec.infraProvisioning` | `shared` for what is shared, and [Provision planes](#mode-1-provision---create-new-cluster) in the cluster's own blueprint for making it. The field is accepted and not used |

##### ClusterPlane Workflow and Deployment Order

**A plane deploys itself, on the engine that runs Applications.** The components, traits, policies, workflow and sources of a plane are an Application's, and the same code renders them, runs the workflow, checks health and cleans up. Only the topology differs: a plane goes to the one cluster whose blueprint lists it, or to the hub. There is no Application object for it. Its state is in the status of the `SpokeCluster` or `SharedInfrastructure`, which also owns the records of what the plane made.

> **Status:** built in the POC and proved on k3d clusters: a workflow with an approval, restart, terminate, sources, triggers, rollouts, shared infrastructure, another blueprint, and detaching a cluster and adding it again. Planes that had an Application from an earlier build were taken over with nothing deployed again. Not tried on this engine: replacing or scaling a pool, pausing, and sharding.
>
**How a plane stands on a cluster:**

```mermaid
stateDiagram-v2
    [*] --> Waiting
    Waiting --> Progressing: what it depends on is healthy
    Progressing --> Healthy: its components are healthy
    Progressing --> Failed: it can't be worked out or applied
    Failed --> Progressing: restarted, or sent something new
    Healthy --> Progressing: another version or value
    Healthy --> Degraded: a component stops being healthy
    Degraded --> Healthy: it is healthy again
    Healthy --> Held: the blueprint drops it while it is in use
    Healthy --> Removing: the blueprint drops it
    Held --> Removing: nothing uses it any more
    Removing --> [*]
```

**Acting on a plane.** Approving a step, restarting a workflow or terminating it is asked for in `status.planeRequest`, of a `SpokeCluster` or a `SharedInfrastructure`: `action` (`Resume`, `Restart` or `Terminate`), `plane`, and the `step` to resume. KubeVela does it, clears it, and keeps the last ten in `status.planeRequests`. Who may is RBAC on `spokeclusters/status` and `sharedinfrastructures/status`. A webhook records who asked and when, refuses a request that can't be done, and refuses any other write to the status that KubeVela did not make, so that right gives nobody the rest of the status. One request waits at a time; only a `Terminate` replaces another, of the same plane. From the CLI it is `vela cluster plane approve`, `restart` and `terminate`.

```
ClusterBlueprint production ─► SpokeCluster prod-us-east-1
                                 ├─ status.planes[networking] ──► cluster prod-us-east-1
                                 └─ status.planes[security]   ──► cluster prod-us-east-1
                               SpokeCluster prod-eu-west-1
                                 ├─ status.planes[networking] ──► cluster prod-eu-west-1
                                 └─ status.planes[security]   ──► cluster prod-eu-west-1
```

| | How it works |
| --- | --- |
| **What is run** | The plane at its published revision, with `$(parameter...)` and `$(context...)` filled in for the cluster. `$(source...)` is read as the workflow runs |
| **Where it goes** | The cluster, always. A topology, env-binding or replication policy is refused when the plane is published, as is an `apply-component` step that names a cluster |
| **When its workflow runs** | When what the cluster is sent changes: another revision of the plane, another value, a label it reads, an output of a plane it depends on or, for a plane with sources, another version of the blueprint |
| **On the hub** | The plane of a `SharedInfrastructure`, and those that [provision a cluster](#mode-1-provision---create-new-cluster), work the same way, with their components going to the hub |
| **Which definitions it uses** | One with a `spec.version` is kept at the version it had when the plane was published. A crate's type names its API line. Any other is the latest, taken when the workflow next runs. A plane never names a definition's revision. This covers components, traits, sources and what an `override` policy names. A cluster put back to an earlier version gets the old definition only where that has a version |
| **What it may write** | What any Application may. From outside `vela-system`, a cluster-scoped object needs `app.oam.dev/allowed-cluster-scoped-types` on the plane's Namespace, and a definition from outside `vela-system` can write to another Namespace only if that one allows it with `definition.oam.dev/writable-from` |
| **Who changes it** | Whoever may change the plane or the blueprint's `properties`. There is no copy for each cluster to edit |
| **What is recorded** | ResourceTrackers for what the plane made, ApplicationRevisions for what it was rendered from, and the workflow's context. The cluster's object owns them all |

![The workflow of an ingress plane on one cluster, with a step that waits for approval](../resources/cluster-infrastructure/plane-workflow.png)

*The workflow of one plane on one cluster. Sample data.*

**With no workflow**, each component has one `apply-component` step, which waits for the components in its `dependsOn` to be healthy. Those that wait for nothing are set up side by side. Given A, then B on A, then C and D on B, the order is A, B, then C and D together. If the plane has an `override` policy there is one `deploy` step for all of them instead, since only `deploy` heeds overrides, and it keeps to `dependsOn` as well.

**With a workflow**, the steps are an Application's, in the order they are written unless `mode` says otherwise. It is for what `dependsOn` can't say: a check between two components, an approval, or a message when something fails.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: networking
  annotations:
    plane.oam.dev/publishVersion: "2.4.0"
spec:
  namespace: networking
  components:
    - name: gateway-api-crds
      type: k8s-objects
      properties: { ... }
    - name: cilium
      type: helmchart
      properties: { ... }
    - name: cni-check
      type: task
      properties:
        image: quay.io/cilium/cilium-cli:v0.16.0
        cmd: ["cilium", "status", "--wait"]
    - name: ingress-nginx
      type: helmchart
      properties: { ... }

  workflow:
    steps:
      # Each waits until its component is healthy
      - name: crds
        type: apply-component
        properties: { component: gateway-api-crds }

      - name: cni
        type: apply-component
        properties: { component: cilium }

      # A Job in the cluster, healthy once it succeeds. Without a timeout the step would wait for good
      - name: check
        type: apply-component
        timeout: 5m
        properties: { component: cni-check }

      # Only production clusters wait for somebody
      - name: approve
        type: suspend
        if: '"$(context.cluster.labels.environment)" == "production"'
        properties:
          message: The CNI is checked. Resume to set up the ingress

      - name: ingress
        type: apply-component
        properties: { component: ingress-nginx }

      - name: tell-the-team
        type: notification
        if: status.check.failed
        properties:
          slack:
            url: { secretRef: { name: platform-alerts, key: url } }
            message: { text: "The CNI check failed on $(context.cluster.name)" }
```

| Step | What to know in a plane |
| --- | --- |
| `apply-component` | Goes to the cluster, and to the plane's `namespace` unless it names another. It waits for the steps that apply what its component depends on, whatever they are called |
| `deploy` | Applies all of the plane's components. `policies` may name the plane's `override` policies, and the cluster is added to them. It has no `components` |
| `suspend` | Waits for somebody to resume the plane's workflow on that cluster, or for its `duration` |
| `apply-object`, `read-object` and others that take a `cluster` | Go to the hub unless they say `cluster: $(context.cluster.name)` |
| `notification`, `request` and other calls | Are made from the hub, so they can't reach a Service in the cluster. A check from inside it is a component, as `cni-check` is |
| Any other `WorkflowStepDefinition` | Works as in an Application |

A `workflow.ref` is refused: what it names can change after the plane is published, and a published plane may not.

**What a rollout makes of it.** The plane's phase in the cluster's status comes from its workflow and components:

| What happens | The plane | The rollout |
| --- | --- | --- |
| Its workflow is running | `Progressing` | Waits |
| Its workflow is suspended | `Progressing`, with the step it is suspended at | Waits until somebody resumes it |
| A step failed, or somebody terminated the workflow | `Failed`, with the step and why. The step is tried a few times more. After that the plane stays `Failed` until its workflow is restarted or it gets another version | Stops, as its strategy says |
| Its workflow is done and its components are healthy | `Healthy` | Goes on |
| It was healthy on this revision and no longer is | `Degraded`, with the component and why | Counts the cluster as unhealthy |

```yaml
kind: SpokeCluster
status:
  planes:
    - name: networking
      revision: networking-v2.4.0
      phase: Progressing
      message: "suspended at step approve: The CNI is checked. Resume to set up the ingress"
      components:
        - { name: gateway-api-crds, phase: Healthy }
        - { name: cilium, phase: Healthy }
        - { name: cni-check, phase: Healthy }
        - { name: ingress-nginx, phase: Waiting }
```

**What goes, and in what order.**

| What happens | What becomes of what it made |
| --- | --- |
| A new revision leaves a component out | It is deleted once the new revision's workflow has run |
| The blueprint leaves the plane out | Everything it made is deleted |
| Either, in a plane with no `garbage-collect` policy | What depends on something goes before it, by `dependsOn` |
| Either, in a plane with a `garbage-collect` policy | That policy decides, the order too: say `order: dependency` in it to keep the order |
| The cluster is detached from its blueprint | Everything stays running. The hub's records of it go, and nothing is asked of the cluster, which may be out of reach |

**Instead of fields of its own.** An earlier draft gave planes their own ways to handle failure and clean up. What an Application has covers both:

| Instead of | Now |
| --- | --- |
| `spec.failurePolicy` | `timeout` and `if` on a step, and the rollout's strategy for what happens to the fleet |
| `spec.garbageCollection` | A `garbage-collect` policy, whose rules can keep a resource by component, trait or type |
| `workflow.onFailure` | A step with `if: status.<step>.failed`, or `if: always` |
| A `health` policy | The health check in each component's and trait's definition, as for any Application |

*Why the same engine.* A platform team writes a plane as it writes an Application, and expects it to behave as one. Take three things that teams ask of planes:

- Check the CNI before the ingress goes on, and ask somebody first in production. That is a workflow, with suspend, resume, timeouts and conditions.
- Leave the CRDs when a plane is removed, so that nobody's custom resources go with them. That is a garbage-collect policy.
- See why one cluster of fifty is stuck. That is the workflow's steps, the resource tree and the logs, shown as they are for an Application.

What Applications gain later, such as pull delivery (Component dispatch), is gained in the engine, so planes can have it too.

*What was turned down.*

| Option | Why not |
| --- | --- |
| **An Application on the hub for each plane on each cluster** | Two objects say what a cluster should have. The Applications have to be hidden from lists, protected from edits and matched back to their cluster, and 200 clusters with 8 planes each is 1,600 of them. Nobody asked for an Application: they asked for a cluster |
| **An engine for planes alone** | A second implementation of ordering, health, garbage collection, sources, suspend and resume. Each would differ from an Application's in small ways that somebody finds out during an incident, and every new feature would be built twice or be missing from planes |

*What it costs.* The Application controller has to be split, so that running an application no longer depends on an `Application` object being there. Applications must behave exactly as before, which their existing tests have to show unchanged.

The hub still keeps records for each plane on each cluster:

| 200 clusters with 8 planes each | On the hub |
| --- | --- |
| Applications | None |
| ApplicationRevisions, with 2 old ones kept | Up to 1,600 × 3 = 4,800 |
| ResourceTrackers | At least 1,600 |
| Workflow runs, when a new blueprint changes every plane | 1,600, spread over the rollout's waves |

One `SpokeCluster` also has the state of all its planes in its status, so many planes with many components make a large object that changes often. None of this is measured yet. It has to be before anybody is told a fleet size that works.

#### 3. ClusterBlueprint

A `ClusterBlueprint` composes multiple `ClusterPlanes` into a complete cluster specification. **ClusterBlueprints are immutable templates**—once a version is created, it never changes. New versions create new `ClusterBlueprintRevision` objects.

**Key Design Points:**

| Principle                         | Description                                                                                                                                              |
| --------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Template, not live state**      | ClusterBlueprint defines _what_ a cluster should look like. It is a template, not a live configuration.                                                  |
| **Immutable versioning**          | Once a blueprint version is created, it never changes. Modifications create new versions.                                                                |
| **Blueprint dispatch**            | Each hub `SpokeCluster` declares the blueprint it follows via `spec.blueprintRef`; the hub dispatches that revision to the spoke, which reconciles it locally. |
| **Never modified by controllers** | No controller (including `ClusterRolloutController`) ever modifies a `ClusterBlueprint`. Only users or GitOps automation create/update blueprints.       |

**From an edit to the clusters:**

```mermaid
flowchart LR
    E["Edit a plane"] --> U["Unpublished changes,<br/>on no cluster"]
    U -->|discard| E
    U -->|publish| V["A version of the plane"]
    V --> BE["Update the blueprint<br/>to that version"]
    BE -->|publish| BV["A version of the blueprint"]
    BV --> N["New clusters<br/>start on it"]
    BV --> R["ClusterRollout"]
    R --> C["Clusters that follow it move"]
    BV -.->|passed over| P["Pinned clusters stay"]
```

Publishing moves nothing that is running. It is a permission apart from editing, so somebody can prepare a version that another person publishes.

![A blueprint in VelaUX, with its Provision planes above its Deploy planes](../resources/cluster-infrastructure/blueprint.png)

*A blueprint, with the planes that make the cluster and those that go on it. Sample data.*

**Important**: The `spec.blueprintRef` on a `SpokeCluster` is the **desired state** owned by users/GitOps. The applied `status.blueprint` on the spoke `Cluster` is the **actual state**, reconciled by `vela-cluster-core`. This separation prevents circular references; see [Controller Ownership Model](#controller-ownership-model-circular-reference-prevention).

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
  namespace: vela-system
  labels:
    tier: production
  annotations:
    # Publishing follows Application's publishVersion pattern
    # No annotation = draft (mutable), with annotation = creates immutable ClusterBlueprintRevision
    blueprint.oam.dev/publishVersion: "2.3.0"
spec:
  description: "Standard production cluster configuration"

  # Changelog for this version
  changelog: |
    ## 2.3.0
    - Updated networking plane to v2.3.1 (security patches)
    - Added storage plane for AWS clusters
    - Increased ingress replica count to 3

    ## 2.2.0
    - Added observability plane
    - Updated security plane to v1.8.0

  # Reference planes with optional version pinning
  # All of these run on the cluster, so this blueprint is for one that is there already.
  # One that also makes the cluster lists planes with stage: provision (EKS, nodes) too
  planes:
    # Networking plane - CNI, ingress, DNS
    - name: networking
      ref:
        name: networking
        revision: networking-v2.3.1
      patches:
        - component: ingress-nginx
          properties:
            values:
              controller:
                replicaCount: 3 # Override for production

    # Security plane - cert-manager, policies
    - name: security
      ref:
        name: security
        revision: security-v1.8.0

    # Observability plane
    - name: observability
      ref:
        name: observability
      dependsOn: [networking, security]

    # Storage plane - conditional for AWS clusters
    - name: storage
      ref:
        name: storage
      when: "context.cluster.labels.provider == 'aws'"

  # Blueprint-level policies
  policies:
    - name: resource-governance
      type: resource-limits
      properties:
        maxTotalCPU: "100"
        maxTotalMemory: "200Gi"

  # Blueprint-level workflow (orchestrates plane deployment)
  # Note: If not specified, workflow is auto-generated from plane dependsOn
  workflow:
    steps:
      # Step 1: Deploy core infrastructure planes (networking + security in parallel)
      - name: deploy-networking
        type: apply-plane
        properties:
          plane: networking

      - name: deploy-security
        type: apply-plane
        properties:
          plane: security

      - name: wait-for-core
        type: suspend
        properties:
          duration: "60s"
          message: "Waiting for core infrastructure to stabilize"
        dependsOn: [deploy-networking, deploy-security]

      # Step 2: Deploy observability
      - name: deploy-observability
        type: apply-plane
        properties:
          plane: observability
        dependsOn: [wait-for-core]

      # Step 3: Validation
      - name: validation
        type: validate-cluster
        properties:
          checks:
            - name: dns-resolution
              type: dns-probe
              endpoint: "kubernetes.default.svc"
            - name: ingress-health
              type: http-probe
              endpoint: "http://ingress-nginx.ingress-nginx.svc/healthz"
        dependsOn: [deploy-observability]

status:
  # ClusterBlueprint is a template; runtime state lives on the spoke Cluster's status.
  phase: Published

  # Current published revision
  currentRevision: production-standard-v2.3.0
  currentVersion: "2.3.0"

  # Resolved plane revisions for this blueprint version
  resolvedPlanes:
    - name: networking
      revision: networking-v2.3.1
      version: "2.3.1"
    - name: security
      revision: security-v1.8.0
      version: "1.8.0"
    - name: observability
      revision: observability-v3.1.0
      version: "3.1.0"

  # Revision history
  revisions:
    - name: production-standard-v2.3.0
      version: "2.3.0"
      created: "2024-12-24T10:00:00Z"
      createdBy: "sre-team@company.com"
      digest: "sha256:abc123..."
      changelog: "Updated networking plane, added storage plane"
      planeRevisions: # Snapshot of which plane versions were used
        networking: networking-v2.3.1
        security: security-v1.8.0
        observability: observability-v3.1.0
        storage: storage-v1.2.0

    - name: production-standard-v2.2.0
      version: "2.2.0"
      created: "2024-12-01T14:30:00Z"
      createdBy: "platform-lead@company.com"
      digest: "sha256:def456..."
      changelog: "Added observability plane"
      active: false
      planeRevisions:
        networking: networking-v2.2.0
        security: security-v1.8.0
        observability: observability-v3.1.0

  revisionHistoryLimit: 10

  # List of SpokeClusters using this blueprint (computed from SpokeCluster CRs)
  clusters:
    total: 5
    byRevision:
      production-standard-v2.3.0: 3 # Already on latest
      production-standard-v2.2.0: 2 # Still updating
    synced: 3
    updating: 2
    failed: 0
  observedGeneration: 5
```

##### ClusterBlueprint Versioning Strategy

ClusterBlueprint versioning follows the same annotation-based pattern as ClusterPlane, using `blueprint.oam.dev/publishVersion` for explicit version publishing. This aligns with KubeVela's Application `app.oam.dev/publishVersion` pattern while using a resource-specific annotation namespace.

**Annotation:** `blueprint.oam.dev/publishVersion: "2.3.0"` → creates immutable `ClusterBlueprintRevision/production-standard-v2.3.0`

**Blueprint version captures:** Composition of plane revisions + patches + policies. Example: production-standard v2.3.0 includes networking-v2.3.1, security-v1.8.0, observability-v3.1.0.

**When to bump:** Change plane references, add/remove planes, modify patches/policies, change workflow. **Not needed:** Unpinned plane updates (tracked in status), metadata changes.

**Publishing Flow:** Same as ClusterPlane - draft mode (no annotation) → publish (add annotation) → new versions (bump annotation).

**Version Collision Handling (same as ClusterPlane):**

- Same version + Same content → SUCCESS (idempotent, GitOps-safe)
- Same version + Different content → REJECTED
- Delete revision referenced by Cluster → REJECTED

**How Teams Publish Blueprint Versions:**

```yaml
# STEP 1: Draft mode - iterate on the blueprint without publishing
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
  # No publishVersion annotation = draft mode
spec:
  planes:
    - name: networking
      ref:
        name: networking
        revision: networking-v2.3.1

    - name: security
      ref:
        name: security
        revision: security-v1.8.0
---
# STEP 2: Ready to publish - add the annotation
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
  annotations:
    # Publish version using resource-specific annotation
    blueprint.oam.dev/publishVersion: "2.3.0"
spec:
  # Changelog documents what changed (recommended but optional)
  changelog: |
    ## 2.3.0
    - Upgraded networking plane to v2.3.1
    - Added conditional storage plane for AWS clusters

  planes:
    - name: networking
      ref:
        name: networking
        revision: networking-v2.3.1

    - name: security
      ref:
        name: security
        revision: security-v1.8.0

    # New conditional plane
    - name: storage
      ref:
        name: storage
        revision: storage-v1.2.0
      condition: "cluster.labels.cloud == 'aws'"
```

**Publishing with kubectl apply (GitOps-compatible):**

```bash
# Draft mode: Apply without publishVersion annotation
$ kubectl apply -f clusterblueprint-production.yaml
clusterblueprint.core.oam.dev/production-standard created

# Make changes, iterate...
$ kubectl apply -f clusterblueprint-production.yaml
clusterblueprint.core.oam.dev/production-standard configured

# Ready to publish: Add annotation and apply
$ kubectl apply -f clusterblueprint-production.yaml  # now has publishVersion: "2.3.0"
clusterblueprint.core.oam.dev/production-standard configured
clusterblueprintrevision.core.oam.dev/production-standard-v2.3.0 created

# Verify the revision was created
$ kubectl get clusterblueprintrevision -l core.oam.dev/blueprint-name=production-standard
NAME                            VERSION   CLUSTERS   AGE
production-standard-v2.3.0      2.3.0     0          5s
production-standard-v2.2.0      2.2.0     2          2d

# Try to republish same version with different content = ERROR
$ kubectl apply -f clusterblueprint-production-modified.yaml  # has publishVersion: "2.3.0"
Error from server: admission webhook "version.blueprint.oam.dev" denied the request:
version "2.3.0" already published with different content. Use a new version (e.g., 2.3.1).
```

**Cluster Reference Options:**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: production-us-east-1
spec:
  blueprintRef:
    # Option 1: Pin to exact revision (recommended for production)
    name: production-standard
    revision: production-standard-v2.3.0

    # Option 2: Pin to version
    # name: production-standard
    # version: "2.3.0"

    # Option 3: Use latest (for dev/staging clusters)
    # name: production-standard
    # (no revision or version = always use latest)

    # Option 4: Version constraint
    # name: production-standard
    # versionConstraint: ">=2.0.0 <3.0.0"  # Any 2.x version
```

**CLI Commands for Blueprint Versioning:**

```bash
# List all blueprint revisions
$ vela blueprint revisions production-standard

REVISION                        VERSION   CREATED                 CLUSTERS   STATUS
production-standard-v2.3.0      2.3.0     2024-12-24 10:00:00    3/5        Active
production-standard-v2.2.0      2.2.0     2024-12-01 14:30:00    2/5        Updating
production-standard-v2.1.0      2.1.0     2024-11-15 09:00:00    0/5        Archived

# Show what planes are in each blueprint version
$ vela blueprint show production-standard --revision v2.3.0

Blueprint: production-standard v2.3.0
Created: 2024-12-24 10:00:00 by sre-team@company.com

Planes:
  NAME            REVISION              VERSION   PINNED
  networking      networking-v2.3.1     2.3.1     ✓
  security        security-v1.8.0       1.8.0     ✓
  observability   observability-v3.1.0  3.1.0
  storage         storage-v1.2.0        1.2.0     (AWS only)

Patches:
  - networking/ingress-nginx: replicaCount=3

Clusters using this revision: 3
  - production-us-east-1 (synced)
  - production-us-west-2 (synced)
  - production-eu-west-1 (synced)

# Diff between blueprint versions
$ vela blueprint diff production-standard --from v2.2.0 --to v2.3.0

--- production-standard-v2.2.0
+++ production-standard-v2.3.0

Plane changes:
  networking: v2.2.0 → v2.3.1
  + storage: v1.2.0 (new, conditional: AWS only)

Patch changes:
  + networking/ingress-nginx.replicaCount: 3

# Upgrade clusters to new blueprint version
$ vela blueprint upgrade production-standard --to-version 2.3.0 \
    --clusters production-us-east-1,production-us-west-2

Upgrading 2 clusters to production-standard v2.3.0...

Cluster                   Current      Target       Status
production-us-east-1      v2.2.0       v2.3.0       Pending
production-us-west-2      v2.2.0       v2.3.0       Pending

This creates a ClusterRollout, which goes by ClusterRolloutStrategy 'production-canary':
  1. canary: production-us-west-2
  2. rest:   production-us-east-1

Proceed? [y/N]:

# Create new blueprint version from current state (CLI method)
# This is equivalent to kubectl apply with publishVersion annotation
$ vela blueprint publish production-standard --version 2.4.0 \
    --changelog "Upgraded observability to v4.0.0"

Publishing production-standard v2.4.0...
  → Setting annotation: blueprint.oam.dev/publishVersion: "2.4.0"
  → Snapshotting current plane references
  → Recording changelog

✓ Created production-standard-v2.4.0

# Alternative: Use kubectl apply with annotation (GitOps-compatible)
$ cat production-standard.yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
  annotations:
    blueprint.oam.dev/publishVersion: "2.4.0"
spec:
  planes: [...]

$ kubectl apply -f production-standard.yaml
clusterblueprint.core.oam.dev/production-standard configured
clusterblueprintrevision.core.oam.dev/production-standard-v2.4.0 created
```

##### Version Constraint Resolution

When using `versionConstraint` instead of pinning to a specific revision, the system resolves which version to use using semver constraints (e.g., `>=2.0.0 <3.0.0`). Resolution occurs on blueprint apply, when new plane versions are published, or via manual trigger.

**Resolution Spec:**

```yaml
spec:
  planes:
    - name: networking
      ref:
        name: networking
        versionConstraint: ">=2.0.0 <3.0.0"
        resolution:
          strategy: highest # highest | lowest | latest-created | oldest-created
          fallback: fail # fail | use-current | use-latest
          autoUpgrade:
            enabled: true
            allowedBumps: [patch]
            requireApproval:
              minor: true
              major: true
```

Supported constraint operators: `=`, `>`, `>=`, `<`, `<=`, `~` (patch), `^` (minor), `||` (or), `*` (any).

##### ClusterBlueprintRevision CRD

Just as `ClusterPlane` requires a separate `ClusterPlaneRevision` CRD to handle scaling concerns, `ClusterBlueprint` needs `ClusterBlueprintRevision` to store immutable snapshots of complete infrastructure compositions. This is critical because:

1. **Composition Complexity**: A blueprint references multiple planes, each with their own versions
2. **Audit Trail**: Enterprise environments require complete history of what was deployed to which clusters
3. **Rollback Precision**: Rollbacks must restore the exact combination of plane versions

**Key Insight:** Each ClusterBlueprintRevision captures the EXACT ClusterPlaneRevision names (not just version strings), enabling precise rollbacks to the exact combination of plane states.

**ClusterBlueprintRevision Spec:**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprintRevision
metadata:
  name: production-standard-v2.3.0
  namespace: vela-system
  labels:
    core.oam.dev/blueprint-name: production-standard
    core.oam.dev/blueprint-version: "2.3.0"
  ownerReferences:
    - apiVersion: core.oam.dev/v1beta1
      kind: ClusterBlueprint
      name: production-standard
      uid: blueprint-123-abc
spec:
  # Immutable snapshot of the ClusterBlueprint at this version
  blueprintSnapshot:
    version: "2.3.0"

    # Exact plane revisions used in this blueprint version
    # These are ClusterPlaneRevision names, not version strings
    planeRevisions:
      - name: networking
        revision: networking-v2.3.1
        version: "2.3.1"
        digest: "sha256:abc123..."
        pinned: true # Was this explicitly pinned?

      - name: security
        revision: security-v1.8.0
        version: "1.8.0"
        digest: "sha256:def456..."
        pinned: true

      - name: observability
        revision: observability-v3.1.0
        version: "3.1.0"
        digest: "sha256:ghi789..."
        pinned: false # Used latest at time of creation

      - name: storage
        revision: storage-v1.2.0
        version: "1.2.0"
        digest: "sha256:jkl012..."
        conditional: true
        condition:
          matchLabels:
            cloud-provider: aws

    # Blueprint-level patches captured at this version
    patches:
      - plane: networking
        component: ingress-nginx
        patch:
          values:
            controller:
              replicaCount: 3

    # Policies active in this version
    policies:
      - name: topology-spread
        type: topology
        properties:
          clusters: ["production-*"]
          constraints:
            maxSkew: 1

  # Metadata about this revision
  revisionMeta:
    created: "2024-12-24T10:00:00Z"
    createdBy: "sre-team@company.com"
    changelog: |
      - Upgraded networking plane to v2.3.1 (security patch)
      - Added observability plane v3.1.0
      - Increased ingress replicas to 3
    digest: "sha256:blueprint-hash-xyz..."
    parentRevision: "production-standard-v2.2.0"

  # Compression for large blueprints
  compression:
    type: gzip

status:
  # Deployment status
  succeeded: true

  # Clusters using this specific blueprint revision
  activeInClusters:
    - name: production-us-east-1
      syncedAt: "2024-12-24T10:10:00Z"
      planeStatus:
        networking: Synced
        security: Synced
        observability: Synced

    - name: production-us-west-2
      syncedAt: "2024-12-24T10:12:00Z"
      planeStatus:
        networking: Synced
        security: Synced
        observability: Synced

    - name: production-eu-west-1
      syncedAt: "2024-12-24T10:15:00Z"
      planeStatus:
        networking: Synced
        security: Synced
        observability: Updating
```

**Updated ClusterBlueprint Status (Lightweight):**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
spec:
  # ... (unchanged)
status:
  phase: Published

  # Reference to current active revision
  currentRevision:
    name: production-standard-v2.3.0
    version: "2.3.0"
    digest: "sha256:blueprint-hash-xyz..."

  # Quick reference to plane versions in current revision
  currentPlaneVersions:
    networking: "2.3.1"
    security: "1.8.0"
    observability: "3.1.0"

  # Total revision count
  revisionCount: 12

  # Cluster deployment summary
  clusters:
    total: 5
    synced: 4
    updating: 1
    failed: 0

  observedGeneration: 8
  lastUpdated: "2024-12-24T10:00:00Z"
```

**Blueprint Revision Lifecycle:**

1. **Trigger**: Revision created when `blueprint.oam.dev/publishVersion` annotation is set via kubectl apply, `vela blueprint publish`, or GitOps sync
2. **Snapshot**: Controller captures current plane revisions, patches, policies, and computes content digest
3. **Deploy**: Clusters referencing this revision get exactly those plane versions
4. **GC**: Revisions older than `revisionHistoryLimit` are deleted if not referenced by any cluster

**CLI Commands:**

```bash
vela blueprint revisions <name>                    # List revisions
vela blueprint revision <rev> --show-planes        # Show details
vela blueprint diff <name> --from v1 --to v2       # Compare revisions
vela blueprint rollback-plan <name> --to-revision <rev>  # Preview rollback
```

**SpokeCluster ← Blueprint Relationship:**

Multiple SpokeClusters can reference the same ClusterBlueprint. The Blueprint defines WHAT (planes to deploy); each SpokeCluster declares WHICH blueprint the hub dispatches. On the spoke, vela-cluster-core reconciles the actual state.

#### 4. ClusterRollout

A `ClusterRollout` moves the clusters that follow a blueprint to one of its versions, once, and stays as the record of it. How it goes is a list of workflow steps: canaries, waves, approvals, checks and undoing are all steps, not fields of their own.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterRollout
metadata:
  name: production-standard-2-4
  namespace: vela-system
spec:
  targetBlueprint:
    name: production-standard
    revision: production-standard-v2.4.0 # the newest published, if left out
  clusterSelector: # every cluster that follows the blueprint, if left out
    matchLabels: { environment: production }
  strategyRef: { name: canary-then-rest }
```

| `spec` | Meaning |
| --- | --- |
| `targetBlueprint` | The blueprint and revision its clusters are moved to. For one that [makes clusters](#in-place-or-a-new-cluster), they are changed in place or replaced |
| `targetBlueprints` | The same for several, where its steps start a rollout for each. Not together with `targetBlueprint` |
| `clusterSelector` | Which of the clusters that follow the blueprint. Pinned ones are passed over |
| `strategyRef` or `workflow` | The strategy it goes by, or steps of its own. With neither, every cluster is moved at once, and put back if one is not healthy in time |
| `paused` | Keeps it from doing more. Clusters already moved carry on |
| `breakRequirements` | Lets it move a cluster out of the versions [others require](#cross-cluster-dependency-handling) |
| `invoker` | Who created it, with the `person` behind it where that is a role they assumed. KubeVela writes it, and nobody can write another |

**What is fixed when it starts.** Its revision, clusters, steps and the revisions of the step definitions, all in status. Publishing a blueprint or editing the strategy meanwhile changes nothing that is running.

**Who may.** Every cluster is moved only if whoever created the rollout may `update` that `SpokeCluster` or `operate` the cluster (on `virtualclusters` of `cluster.core.oam.dev`, in the rollout's namespace), asked again as each one is moved. So an operator can move clusters to a published version without being let change them. Other steps act as a ServiceAccount of the rollout's namespace.

**One rollout to a cluster.** A rollout takes all its clusters when it starts, or none. While another has one of them it stays `Pending` and says which. Of those that wait for the same clusters, or list the same blueprints, the oldest goes first, even where the clusters of a newer one are free before. One that is paused, or whose version or strategy is missing, holds up no other. What a running rollout starts does not queue behind those from outside, which may be waiting for it. `status.waitsFor` names the rollouts, and a preview does before one is started.

**Steps.** Any workflow step can be used. These work on the fleet:

| Step | Does |
| --- | --- |
| `roll-clusters` | Moves clusters and waits until they are healthy. `matchLabels` and `maxClusters` say which, `batchSize` how many at a time, `timeout` how long each has to become healthy, `healthyFor` how long it has to stay so |
| `undo-rollout` | Puts the clusters the rollout moved back on the revision each was on, and waits until they are healthy |
| `start-cluster-rollout` | Starts another rollout and waits for it |

They are thin definitions over the CueX package `vela/fleet`, which a platform team's own steps can use too:

| | Functions |
| --- | --- |
| Clusters | `#GetCluster`, `#ListClusters`, `#SelectClusters`, `#MoveClusters`, `#WaitClusters`, `#RollClusters` |
| Rollouts | `#CurrentRollout`, `#GetRollout`, `#StartRollout`, `#WaitRollout`, `#RunRollout`, `#UndoRollout` |
| Blueprints and pools | `#GetBlueprint`, `#GetPool`, `#ListPools`, `#ScalePool`, `#WaitPool`, `#ScalePoolAndWait`, `#ReplaceMember`, `#ReplaceMemberAndWait` |

Only definitions in `vela-system` may use it. A definition in another namespace could otherwise move clusters its author has no access to.

**Approval.** A `suspend` step holds the rollout until somebody asks it to resume, in `status.request`. Who may is RBAC on `clusterrollouts/status`, and who did and when is kept in `status.requests`.

```yaml
status:
  phase: Progressing
  targetRevision: production-standard-v2.4.0
  counts: { total: 5, updated: 1, putBack: 0, failed: 0 }
  clusters:
    - name: production-canary-1
      step: canary
      from: production-standard-v2.3.0
      to: production-standard-v2.4.0
      movedAt: "2026-12-24T10:00:00Z"
      healthySince: "2026-12-24T10:04:00Z"
      status: Moved
    - name: production-us-east-1
      from: production-standard-v2.3.0
      to: production-standard-v2.4.0
      status: Waiting
```

![A rollout in VelaUX that waits for approval after staging and Europe](../resources/cluster-infrastructure/rollout-approval.png)

*A rollout that waits for somebody to approve the rest. Sample data.*

##### Rollouts of Rollouts

Some releases take several blueprints: persistence clusters first, then the LLM and workload clusters that need them. A rollout whose steps start other rollouts does that. It is the same kind, going by the same kind of strategy:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterRolloutStrategy
metadata: { name: platform, namespace: vela-system }
spec:
  workflow:
    steps:
      - name: persistence
        type: start-cluster-rollout
        properties: { blueprint: persistence, strategy: one-at-a-time }
      - name: approve
        type: suspend
      - name: llm
        type: start-cluster-rollout
        properties: { blueprint: llm, strategy: canary-then-rest }
      - name: workload
        type: start-cluster-rollout
        properties: { blueprint: workload, strategy: canary-then-rest }
---
apiVersion: core.oam.dev/v1beta1
kind: ClusterRollout
metadata: { name: platform-january, namespace: vela-system }
spec:
  strategyRef: { name: platform }
  targetBlueprints:
    - { name: persistence, revision: persistence-v2.1.0 }
    - { name: llm, revision: llm-v1.5.0 }
    - { name: workload, revision: workload-v3.0.0 }
```

```mermaid
flowchart LR
    subgraph P["platform-january"]
        direction LR
        A["persistence v2.1.0<br/>one at a time"] --> B{{"approve"}}
        B --> C
        subgraph C["llm v1.5.0"]
            direction LR
            C1["canary"] --> C2["check"] --> C3["the rest"]
        end
        C --> D["workload v3.0.0<br/>canary, then the rest"]
    end
    C -->|fails| X["llm puts its own clusters back,<br/>workload does not start"]
```

A rollout is nested because it records which rollout and step started it, in `status.parent`, and the one that started it lists it in `status.children`. No step type is special: a definition of the platform team's that starts rollouts nests them in the same way, and one step may start several.

| `targetBlueprints` | |
| --- | --- |
| Given | The versions are settled when the rollout starts. A step for a blueprint that is not listed starts nothing and says so. One that is listed but for which nothing was started makes the rollout `Failed`. Another rollout that lists one of the same blueprints waits until this one is over |
| Left out | Each rollout takes the newest version when it is started, unless its step names one |

| Case | What happens |
| --- | --- |
| One fails | It puts its own clusters back, if its steps say so, and the steps after it do not run. Earlier ones stay as they are |
| All are to be undone | `undo-rollout` in the parent undoes the last one first. What cannot be undone is left, and the parent is `Failed` |
| The parent is running | The clusters of the rollouts it started stay its own until it is over, so that they can be undone |
| Two parents each wait for clusters the other has | One of them fails, naming both, and the other goes on |
| How deep | One level. A rollout that was started by another cannot start more |

![A rollout of three blueprints in VelaUX, with the steps of the one inside it](../resources/cluster-infrastructure/rollout-of-rollouts.png)

*A rollout of three blueprints. The one that is running is opened up in its step. Sample data.*

The order is a matter of convenience, not of safety: whatever it is, no cluster is sent a revision before what that [requires](#cross-cluster-dependency-handling) is ready.

##### Starting One From an Operation

An `OperationTemplate` can wrap a rollout, to offer it with parameters and access rules of its own. `blueprint-rollout` is one: it creates the `ClusterRollout`, waits, and reports. The state of the fleet stays in the `ClusterRollout`, as an Operation is cleaned up after a while.

#### 5. ClusterRolloutStrategy

A `ClusterRolloutStrategy` is workflow steps that rollouts go by. It names no blueprint version, so many rollouts can use it:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterRolloutStrategy
metadata:
  name: canary-then-rest
  namespace: vela-system
spec:
  description: One canary, then the rest five at a time once somebody approves
  workflow:
    steps:
      - name: canary
        type: roll-clusters
        properties:
          matchLabels: { tier: canary }
          maxClusters: 1
          healthyFor: 30m
      - name: approve
        type: suspend
      - name: rest
        type: roll-clusters
        properties: { batchSize: 5 }
      - name: undo
        type: undo-rollout
        if: status.canary.failed || status.rest.failed
```

`spec` has only a `description` and the `workflow`, whose steps run in order. What earlier drafts had as fields is a step:

| Field in earlier drafts | Now |
| --- | --- |
| `waves`, `clusterSelector`, `maxClusters`, `waitFor.wave` | `roll-clusters` steps, in order |
| `batching` | `batchSize` |
| `waitFor.healthyDuration` | `healthyFor` |
| `pause.duration`, `approval` | `suspend` steps, with or without a duration |
| `analysis` | Steps that check, such as `check-metrics`, or a step definition of the platform team's |
| `rollback` | `undo-rollout`, with an `if` |
| `notification`, `alerts` | `notification` steps |
| `blueGreen`, `trafficSwitch` | [Rolling replacement in a pool](#6-clusterpool), and steps of the platform team's for traffic |

A cluster does not name a strategy: the rollout does. `SpokeCluster.spec.rolloutStrategyRef` is accepted and not used.

---

#### 6. ClusterPool

A `ClusterPool` keeps a number of clusters made from one template. Each member is an ordinary `SpokeCluster`, so provisioning, credentials, blueprints, health and rollouts work as they do for any other. A member that goes is replaced.

**The pool only scales.** It makes no cluster itself: it stamps out `SpokeCluster`s, and each one provisions itself. What its clusters share is [made apart from it](#what-a-pools-clusters-share).

| The pool decides | Each `SpokeCluster` does for itself |
| --- | --- |
| How many there are | Waits for what it shares, and for what its blueprint requires |
| Their names, numbers and labels | [Provisions the real cluster](#mode-1-provision---create-new-cluster) |
| Which are outdated, and how fast they are replaced | Works out its credential, and connects |
| Which goes when there are too many | Sets up the planes of its blueprint, and says how it is |
| When a member is drained, and deleted | Takes down its planes, then the real cluster |

> **Status:** built in the POC and proved on k3d with vClusters: members that make themselves, scaling, replacement, `properties` changed on the members with none replaced, a rollout that has the pool replace them, and members with data or that a minimum needs kept while the pool shrinks, is rolled or is deleted. Not tried: autoscaling on this engine.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPool
metadata:
  name: web
  namespace: vela-system
spec:
  # replicas or autoscaling, not both
  autoscaling:
    minReplicas: 3
    maxReplicas: 10
    scaleUpAfter: 30s
    scaleDownAfter: 10m
    metrics:
      - { type: Utilization, resource: cpu, target: 60 }
  drainTimeout: 5m
  template:
    namePrefix: $(context.cluster.labels.region)-web
    labels: { region: eu }
    # On a member only while Applications may be placed there
    placementLabels: { pool: web }
    # The spec of each member's SpokeCluster
    spec:
      mode: provision
      blueprintRef: { name: production-standard }
      properties:
        cluster: { cidr: 10.$(context.cluster.index).0.0/16 }
      credential:
        type: credentialProvider
        credentialProvider:
          name: aws
          config: { clusterName: $(context.planes.cluster.clusterName), region: eu-west-1 }
```

![A pool in VelaUX that adds a cluster because CPU is over its target](../resources/cluster-infrastructure/pool.png)

*A pool that adds a cluster. Sample data.*

**The life of a member:**

```mermaid
stateDiagram-v2
    [*] --> Creating: the pool is short of one
    Creating --> Joining: the real cluster is there
    Joining --> Ready: connected and healthy, opened to Applications
    Ready --> NotReady: unhealthy or out of reach
    NotReady --> Ready: healthy again
    Creating --> Leaving: too many
    Joining --> Leaving: too many
    Ready --> Leaving: too many, or replaced
    NotReady --> Leaving: too many, or replaced
    Leaving --> [*]: drained, taken down, deleted

    note right of Leaving
        Not entered while a minimum
        or data holds the member
    end note
```

**The template.** `template.spec` is a `SpokeCluster`'s spec, with every field it has. The pool fills in `$(context.cluster...)` for each member as it makes it: the name, number and labels. `$(context.shared...)`, for [what they share](#what-a-pools-clusters-share), and `$(context.planes...)` are left as they are for the member to read. A changed output so reaches a member without the template changing.

A member that can't be provisioned stays, and its status says why. The pool counts it as not available, so a replacement goes no further.

**Autoscaling.** The pool is sized as a `HorizontalPodAutoscaler` sizes a Deployment: for as many members as bring what is used to the target. Clusters take minutes to make, so a short spike makes none.

```mermaid
flowchart TD
    M["Average use of the ready members"] --> Q{"Against the target"}
    Q -->|"over it for scaleUpAfter"| U["Add members,<br/>at most doubling the pool"]
    Q -->|"fewer would do for scaleDownAfter"| D["Take one away"]
    Q -->|on target| S["Stay, and start both waits again"]
    U --> L["Kept within minReplicas and maxReplicas"]
    D --> L
    D --> H["Only one that nothing holds"]
```

| Field | Default | Meaning |
| --- | --- | --- |
| `scaleUpAfter` | `30s` | How long the target has to be exceeded before members are added, at most doubling the pool at a time. `0s` adds them at once |
| `scaleDownAfter` | `10m` | How long fewer members have to be enough before one goes. They go one at a time, each after a wait of its own |

A reading back on target starts either wait again.

**Names and numbers.** A member is called `<namePrefix>-<random characters>`. The prefix is the pool's name unless it is set, and may be a CEL expression. No name is used again, so a new cluster cannot pick up the DNS, metrics or identity of an old one. `context.cluster.index` is the lowest number no other member has, given again once nothing is left of its member, for what has to be small and not overlap, such as networks and zones. A replacement is made before the old member goes, so numbers pass the pool's size.

**Opening and closing a member.** A member gets its `placementLabels` once it is connected and its blueprint is healthy, and the Applications whose topology selects them run again to be placed there. A member that is to go loses the labels first, is left by its Applications, and only then is detached and deleted. `drainTimeout` bounds the wait.

**May a member go?** Two things hold it: a component that would be left on too few clusters, and data.

```mermaid
flowchart TD
    A["The pool has one too many,<br/>or replaces a member"] --> B{"Does another cluster<br/>rely on it?"}
    B -->|yes| K["It stays, and<br/>status.message says why"]
    B -->|no| C{"Would a component fall<br/>below its minClusters?"}
    C -->|"yes, and the pool is not<br/>over maxHeldReplicas"| K
    C -->|"no, or the pool is<br/>over maxHeldReplicas"| D{"Is there a bound<br/>volume claim on it?"}
    D -->|"yes, or it doesn't answer"| E{"Is the claim disposable,<br/>or deletion allowed?"}
    E -->|no| K
    D -->|no| F
    E -->|yes| F["Closed to Applications"]
    F --> G["Applications leave,<br/>up to drainTimeout"]
    G --> I{"Data looked for again"}
    I -->|found| K
    I -->|none| J["Planes, then the cluster, are taken down"]
```

**Minimums hold it.** A member isn't removed while a component would be left on fewer clusters than its [`minClusters`](#which-clusters-each-component-goes-to). `status.message` says why: "can't remove web-x: component website of shop/bookshop needs 2 clusters". Every ready cluster that suits the component counts, not only those it is on, so one with `maxClusters` moves first. A minimum never makes a pool grow.

Any Application may hold a pool so, and `maxHeldReplicas` bounds what that costs: the pool is held at that size and no higher. Unset, there is no bound; `0` pays no heed to minimums.

Replacing a member brings the new one up first, so a minimum doesn't stand in its way. With `maxSurge: 0` at the minimum nothing can move, and the pool says so. Detaching or deleting one cluster is refused with the components named, unless it is [done all the same](#cross-cluster-dependency-handling). Deleting the pool goes ahead, and lists them first.

**Data holds it.** A cluster isn't deleted while there is data on it: a volume claim that is bound, in any namespace, those of its planes included. A pool that needs one fewer takes a member without data, and where there is none it keeps them and `status.message` names the claims: "can't remove clusters with data on them: web-x (team/pg-1)". A cluster that doesn't answer counts as having data, since nobody can tell.

| To let data go | Where | For |
| --- | --- | --- |
| `cluster.oam.dev/disposable-data: "true"` | A volume claim, or a Namespace for all of its claims | What can be made again: a cache, metrics kept elsewhere |
| `cluster.oam.dev/delete-data: "true"` | A `SpokeCluster` | One cluster |
| `spec.deleteData: true` | A `ClusterPool` | A pool that never keeps anything. Turning it on takes leave to delete clusters |

The check covers every way a cluster goes: a pool that shrinks, replaces a member or is deleted, a member marked by hand, and a `SpokeCluster` whose `provision.deletionPolicy` is `delete`. A member with data stays open to Applications, and `drainTimeout` doesn't wear it down. It is looked at again just before the cluster is deleted, as a claim may have been made meanwhile. A pool that would lose data is refused when it is deleted. For a `SpokeCluster`, which may be deleted without a hub that reaches it, the deletion waits and its status says for what; the CLI refuses beforehand. A cluster that is left running keeps its data, so nothing is checked for it.

![A pool's delete dialog in VelaUX, listing the clusters with data](../resources/cluster-infrastructure/pool-delete.png)

*Deleting a pool that holds data: the claims are listed, and the box has to be ticked. Sample data.*

The rollout preview names the clusters that stay as well:

![The rollout preview in VelaUX, with the cluster that stays until its data is moved or deleted](../resources/cluster-infrastructure/rollout-data.png)

*Three clusters are to be replaced, and one stays until its data is moved or deleted. Sample data.*

**Rolling replacement.** A changed template is brought in by replacing members, apart from what is said below:

1. Make a new member from the new template.
2. Wait until it is available: provisioned, connected, its blueprint healthy, and every Application whose topology selects it healthy on it.
3. Drain and delete one old member. Repeat.

```mermaid
sequenceDiagram
    participant P as Pool
    participant N as New member
    participant A as Applications
    participant O as Old member
    P->>N: make it from the new template
    N-->>P: provisioned, connected, blueprint healthy
    P->>N: open it with placementLabels
    A->>N: placed there
    A-->>P: healthy on it
    P->>O: close it
    A->>O: leave
    P->>O: delete it, unless data holds it
    Note over P,O: repeated until none is outdated
```

```yaml
spec:
  updateStrategy:
    type: RollingUpdate
    maxSurge: 1
    maxUnavailable: 0
```

| Field | Default | Meaning |
| --- | --- | --- |
| `type` | `RollingUpdate` | `OnDelete` leaves members as they are, and only a member that is replaced for another reason gets the new template |
| `maxSurge` | 1 | Members past the pool's size, those still leaving included. A number or a percentage, rounded up. `100%` gives blue/green |
| `maxUnavailable` | 0 | How many available members may be missing meanwhile. A number or a percentage, rounded down |

If both come to 0, one member may be unavailable, or nothing could move.

Any change to the template replaces members, with two exceptions. `namePrefix` is for new members only. A change to `properties` that is for Deploy planes only, or that Provision planes [can take in place](#in-place-or-a-new-cluster), is made on the members, one at a time, with none replaced. A new version of a blueprint is not a change to the template: a `ClusterRollout` brings it in, and has the pool replace members where a changed Provision plane needs that. `status.outdatedReplicas` counts the members still on another template, and `status.members[].outdated` names them.

![A pool in VelaUX that replaces two outdated clusters and waits for the new one to connect](../resources/cluster-infrastructure/pool-replacing.png)

*A replacement that waits: no old member goes until the new one is available. Sample data.*

**A template that does not work stops there.** If the new member is refused, never comes up, or an Application is not healthy on it, no old member is touched and `status.message` says which member waits and for what. An Application that was unhealthy or suspended before the change holds a replacement up in the same way. Putting the former template back removes the new member and keeps the old ones.

**A cluster with a database is upgraded in place.** That is the way to a new Kubernetes version or a new blueprint version for it, wherever its Provision planes [can take the change](#in-place-or-a-new-cluster). It was tried with cloudnative-pg on k3d, with three instances and one synchronous replica. A client wrote every 20ms, and every acknowledged write was counted afterwards:

| Upgrade | Longest wait for a write | Writes lost |
| --- | --- | --- |
| Kubernetes, nodes drained one by one | 8 to 16s | None |
| The operator, a patch version, in place | 0.2s | None |
| The operator, a minor version | 14s | None |
| A move to a new cluster on a later Kubernetes | 9s, then 15s | None |

The database was upgraded by hand, not through a rollout or a pool. A short wait is left at each switch of the primary, so clients have to retry.

**Moving data.** Volumes do not follow an Application to another cluster, so a member [with data on it](#6-clusterpool) is not replaced until somebody has moved the data, by replication or by a backup and a restore. A rollout passes it over, names the claims and updates the rest of the pool. Once the data is gone, another rollout replaces it. [An Operation could move it](#operations-a-pool-waits-for).

![A finished rollout in VelaUX, with one of three clusters skipped](../resources/cluster-infrastructure/rollout-skipped.png)

*Two of a pool's three vClusters were replaced. The third is skipped for the claim on it. From the k3d run.*

##### Operations a Pool Waits For

> **Status:** proposed, not built. It comes after [placement by component](#which-clusters-each-component-goes-to).

A pool can run an [Operation](keps/2.15-operations/README.md) on a member at a point in its life, and wait for it:

```yaml
kind: ClusterPool
spec:
  operations:
    - { when: join, template: smoke-test, serviceAccountName: pool-operations }
    - { when: beforeUpdate, template: check-backups, serviceAccountName: pool-operations }
    - { when: afterUpdate, template: smoke-test, serviceAccountName: pool-operations }
    - { when: beforeRemove, template: export-audit-log, serviceAccountName: pool-operations }
```

```mermaid
flowchart LR
    subgraph rem["A member goes"]
        direction LR
        C1["Picked"] --> C2[["beforeRemove"]] --> C4[["move, of each<br/>component with one"]] --> C5{"Does data or<br/>a minimum hold it?"}
        C5 -->|no| C6["Drained and deleted"]
        C5 -->|yes| C7["Stays"]
    end
    subgraph chg["A member is changed in place"]
        direction LR
        B1["Its turn"] --> B2[["beforeUpdate"]] --> B3["Changed, and<br/>healthy again"] --> B4[["afterUpdate"]] --> B5["The next one"]
    end
    subgraph add["A member comes"]
        direction LR
        A1["Connected<br/>and healthy"] --> A2[["join"]] --> A3["Opened to<br/>Applications"]
    end
```

| `when` | The point | Until it is over |
| --- | --- | --- |
| `join` | A new member is connected and its blueprint is healthy | It is not opened to Applications, and no old member goes for it |
| `beforeUpdate` | A member is about to be [changed in place](#in-place-or-a-new-cluster), by the pool or by a `ClusterRollout` | The member is not touched |
| `afterUpdate` | That is done, and its blueprint is healthy | The next member waits |
| `beforeRemove` | A member is to go, because the pool shrinks or replaces it | It stays, and stays open to Applications |

Each creates one Operation beside the `SpokeCluster`, with `spec.clusters` set to it, as a plane's trigger does and under the same rules for who it runs as and who may name it. Several for one point run in the order they are listed.

**A component brings its own move.** A pool can't know how a Postgres database gets to another cluster, and shouldn't have to. Its crate does, and ships a template for it, as it would for a [migration to another type](keps/2.15-operations/README.md): `attach.hook.move`, for components of that type. Before a member goes, KubeVela looks at which components have to leave it, and runs the template of each that has one, with the cluster it is on and the one [chosen for it](#which-clusters-each-component-goes-to). For Postgres that is:

1. Start a copy in the new cluster that follows the old one, and wait until it has caught up.
2. Hold writes, and let the copy take over.
3. Send readers to it, and let writes go on.
4. Remove the old one.

```mermaid
sequenceDiagram
    participant K as KubeVela
    participant O as Operation
    participant A as Old primary
    participant B as New copy
    participant C as Clients
    K->>O: move db from web-1 to web-4
    O->>B: start a copy that follows the old one
    A-->>B: catches up
    C->>A: read and write
    O->>C: hold writes
    A-->>B: the last writes arrive
    O->>B: take over
    O->>C: point at the new one, let writes go on
    C->>B: read and write
    O->>A: remove
    O-->>K: succeeded
    K->>K: is anything left that holds web-1?
```

Any other component moves as it does today: started on the new cluster, then taken off the old.

| | How it works |
| --- | --- |
| **It fails, or is refused** | The member stays as it is, `status.message` names the Operation, and nothing is removed. Somebody restarts it, or skips it with `vela op skip`, as with [any hook](keps/2.15-operations/README.md) |
| **It succeeds, or is skipped** | What holds a member is looked at all the same. An Operation that says it moved the data and left a volume claim behind has not freed the member |
| **It needs an approval** | The pool waits for it. `drainTimeout` counts from when the Operations are over |
| **How many at once** | As many as members that may go or change at once, by `updateStrategy` |
| **A cluster is lost** | Nothing can be run on it, so no Operation is started. What was there comes back from a backup, or from a copy that was elsewhere already |

A move was tried by hand with cloudnative-pg, from one cluster to a new one on a later Kubernetes: no acknowledged write was lost, and writes stood still twice, for 9 and 15 seconds. It takes a network between the two clusters, and an address for the database that belongs to neither.

*Why the pool, and not a rollout's strategy.* A strategy says how a version reaches the fleet. A pool also shrinks and replaces members when there is no rollout.

**Open:**

- Whether a `SpokeCluster` in no pool has `operations` too.
- Whether a deletion of the whole pool runs `beforeRemove`, or only says what is lost, as now.
- Whether the time an Operation takes to move data counts towards the pool's size, since both clusters are paid for meanwhile.

![The Operations tab of a pool in VelaUX, with a result for each cluster](../resources/cluster-infrastructure/pool-operations.png)

*Operations can be run by hand on a pool's clusters today. Having the pool wait for one is what is proposed. Sample data.*

##### What a Pool's Clusters Share

Clusters that are alike often need one network or one DNS zone between them. That is [shared infrastructure](#shared-infrastructure), and the pool's template names it:

```yaml
kind: ClusterPool
metadata: { name: llm, namespace: vela-system }
spec:
  replicas: 3
  template:
    spec:
      mode: provision
      # There already, and used by every member
      shared:
        network: { name: network-us-east }
      # Makes each cluster, and what runs on it
      blueprintRef: { name: llm }
      properties:
        cluster: { vpcId: $(context.shared.network.vpcId) }
      credential: { ... }
```

The pool makes and replaces none while something it names is missing or unhealthy, and `status.message` says which. What is shared outlives the pool, and other pools may use it.

Naming another one, or a changed output, makes the members whose Provision planes read it outdated. They are replaced as `updateStrategy` says, unless the plane that takes the value [can change it in place](#in-place-or-a-new-cluster). Where only Deploy planes read it, no member is replaced.

##### Failovers

> **Status:** proposed, not built. It comes after [placement by component](#which-clusters-each-component-goes-to). Losing a region with a database in it [was tried by hand](#losing-a-region).

A pool runs in one place. `failovers` lists the places it can go to when that one is lost, in order of preference:

```yaml
kind: ClusterPool
metadata: { name: web, namespace: vela-system }
spec:
  autoscaling: { minReplicas: 3, maxReplicas: 10, metrics: [ ... ] }
  template:
    placementLabels: { pool: web, region: eu-west-1 }
    spec:
      blueprintRef: { name: web }
      provision: { properties: { region: eu-west-1, nodes: 3 } }
  failovers:
    - name: us-east
      replicas: 1
      template:
        placementLabels: { region: us-east-1 }
        spec:
          provision: { properties: { region: us-east-1 } }
```

| Field | Default | Meaning |
| --- | --- | --- |
| `failovers[].name` | required | What it is called in a failover, and in the names of its clusters. `primary` is taken: it is the pool's own `template` |
| `failovers[].replicas` | 0 | Clusters kept ready there while it is a standby. With 0 they are made when needed |
| `failovers[].template` | the pool's own | Only what differs. The rest comes from the pool's `template`, so a change to that reaches both, and a standby can't fall behind |
| `status.active` | `primary` | Where the pool runs now |

```mermaid
flowchart TD
    P["ClusterPool web<br/>active: primary"]
    P --> A
    P --> B
    subgraph A["primary: eu-west-1, as many as the load needs"]
        A1["web-1"]
        A2["web-2"]
        A3["web-3"]
    end
    subgraph B["failover us-east: us-east-1, replicas 1"]
        B1["web-us-east-1<br/>blueprint only"]
    end
    T["Applications"] -->|placed here| A
    T -.->|"only components that ask<br/>to be on a standby"| B
```

- **A standby is a cluster with its blueprint and nothing else on it.** Applications aren't placed there. A component may ask to be, as the copy of a database has to.
- **After a failover it has the pool's own size.** `replicas` or `autoscaling` then apply to it, and it grows from what it had.
- **It can be somewhere else altogether.** With a `blueprintRef` and a `credential` of its own it is on another cloud.
- **It is updated with the pool.** A `ClusterRollout` includes the standby clusters, and a strategy can take them first by their labels: nobody is using them.

```mermaid
stateDiagram-v2
    [*] --> Primary
    Primary: On primary
    Growing: Growing the failover
    Failover: On the failover
    Back: Growing primary again
    Primary --> Growing: failover --to us-east
    Growing --> Failover: ready, and Applications placed
    Failover --> Back: failover --to primary
    Back --> Primary: ready, and Applications placed
    note right of Failover
        Clusters of primary that
        still answer are drained.
        The rest are kept until
        somebody says they are gone
    end note
```

**A person starts it**, with `vela cluster pool failover web --to us-east`, or on the pool's page. From the hub, a region that is lost looks the same as one it can't reach, and failing over in the second case leaves the pool running in both. For Applications that may safely run twice, a pool can say so and do it by itself: `failover: { after: 15m }`.

A failover may [run an Operation](#operations-a-pool-waits-for), such as the one that has a database take over.

*Why not a pool for each place, and a pool over them.* That was drafted here before, with a weight, a minimum and a "make up the number" for each pool. Two pools with the same `placementLabels` already give Applications the clusters of both. A pool over them would add an exact split, one limit for all and growing ahead of the load, for much more to understand. It is worth another look if several clouds are to serve at once.

##### Several Regions at Once

> **Status:** a later option. Neither part is built.

For a pool that serves from more than one region at the same time, `regions` spreads one template over them:

```yaml
spec:
  replicas: 5
  regions: [eu-west-1, us-east-1]     # 3 and 2
```

- **The split is even**, and no region has more than one cluster over another. A new cluster goes where there are fewest, and one is removed where there are most. A replacement stays in its region.
- **Each cluster has its region as a label**, `region`, which the template can use: `$(context.cluster.labels.region)`. Whether that also works for the name of what is [shared](#shared-infrastructure) is still to be checked.

`spreadBy` in a topology does the same for a component. One with `maxClusters` goes to clusters with different values of that label first:

```yaml
      components:
        - { name: website, minClusters: 2, maxClusters: 2, spreadBy: region }
```

It is a preference: with one region left, the component runs there, and the status says "website: 2 clusters in 1 region". A region that comes back moves nothing by itself.

A component without data on a cluster that doesn't answer [starts on another](#which-clusters-each-component-goes-to), in whichever region that is.

##### Losing a Region

> **Status:** proposed. The database's part was tried by hand on two k3d clusters. Nothing in KubeVela does it yet.

[Failovers](#failovers) bring the clusters, which is enough for components without data once traffic follows. A database has to be there already. It does the copying itself: KubeVela would set up both sides, and say which one is in charge.

```mermaid
flowchart LR
    C(["Clients"]) --> LB["One address"]
    LB -->|now| P
    LB -.->|after a failover| S
    subgraph EU["primary: eu"]
        P[("Postgres<br/>primary")]
    end
    subgraph US["failover: us"]
        S[("Postgres<br/>copy")]
    end
    B[/"Bucket, in neither region"/]
    P -->|"changes, every few minutes"| B --> S
    P -.->|"or directly, as they happen"| S
```

**What was tried.** Postgres 18 under CloudNativePG 1.31, one instance on each side, with a client outside both writing about 40 rows a second. The primary's cluster was killed outright, and the copy was told to take over without anything from the old side:

| How the copy follows | Writes lost | Clients could write again after |
| --- | --- | --- |
| Through a bucket, sent every 5 minutes (the default) | The last 4 min 33 s, 12,241 rows | 3.8 s |
| Through a bucket, sent every 30 seconds | The last 27 s, 1,253 rows | 2.2 s |
| Directly | None | 3.0 s |

Each is one run, and both bucket runs were stopped just before the next send, which is the worst moment. The times start at the kill and leave out what takes longest in practice, which is somebody deciding. Both clusters were on one machine, so copying directly had no distance to cover: between regions, the last moments of writes would be lost.

**What it showed:**

| # | Found | So |
| --- | --- | --- |
| 1 | The old primary takes writes again when its region returns. In one run it did so 20 s after the return, and stopped 4 s after it was told that it is a copy, which we held back until 35 s. Left alone it doesn't stop | There are two primaries until the hub gets through. Clients must have one address, which stops pointing at the old side before the copy takes over |
| 2 | The old side can't rejoin, even when nothing was lost: it writes a little as it starts, and its history then parts from the new primary's | It is always made again as a copy, which took about 20 s for a small database |
| 3 | CloudNativePG calls the old side "in healthy state" while its Postgres is stopped, or runs and follows nothing | A component's health has to come from whether the copy follows, and how far behind it is |
| 4 | A copy made again can't use its old folder in the bucket: "Expected empty archive" | Each time it needs a new folder, and the other side has to be told its name |
| 5 | The writes that were lost are still on the old side's disk, until it is made again | Making it again deletes data, so it [needs the same leave](#6-clusterpool) as removing a cluster with data on it |
| 6 | The copy sets the application's password from its own Secret when it takes over. For copying directly, it also needs new keys each time the other side is made again | The component hands both sides the same credentials, and renews the keys |

```mermaid
sequenceDiagram
    participant A as Somebody
    participant K as KubeVela
    participant L as One address
    participant E as eu
    participant U as us
    Note over E: The region is lost
    A->>K: fail over to us-east
    K->>L: stop sending to eu
    K->>U: take over, without eu
    U-->>K: takes writes
    K->>L: send to us
    K->>U: grow to the pool's size
    Note over E: The region returns, as a primary
    K->>E: you are a copy now
    Note over E: Takes no more writes, but can't follow
    A->>K: what is only on eu may go
    K->>E: made again, as a copy of us
    Note over E,U: Going back is a planned move,<br/>and loses nothing
```

**Still missing:**

| # | Missing | What it is for |
| --- | --- | --- |
| 1 | [Traffic](#traffic-to-a-pools-clusters) | The one address. Without it, finding 1 stands |
| 2 | A hub that outlives the region | Clusters go on without the hub, but nothing here can be done without it. It has to be in neither region, or be restored elsewhere |
| 3 | A database component that has a copy | Which side is in charge, the bucket and its folders, the keys, and health as in finding 3 |
| 4 | An Operation for the failover | The steps above, with `eu` not answering. [A move](#operations-a-pool-waits-for) needs both clusters, so it doesn't cover this |

Through a bucket is the better start: it needs no network between the regions, and the bucket is a backup as well. Which loss is acceptable is for whoever owns the database to say.

Two pools that fail over together, such as one with the databases and one with what uses them, are one Operation that does the databases first.

A failover that was never tried can't be relied on, so it should be possible to do one on purpose, with both regions there.

##### Looking Up a Pool's Clusters

> **Status:** proposed, not built.

An Application may need what a pool's clusters have, such as the address of a database that a blueprint put on them. A `SourceDefinition` named `cluster-pool` would look it up:

```yaml
sources:
  - name: db
    type: cluster-pool
    properties: { pool: persistence, sameLabels: [region] }
components:
  - name: website
    type: webservice
    properties:
      env:
        - { name: DB_HOST, value: "$(source.db.outputs.postgres.host)" }
```

| Who needs it | How |
| --- | --- |
| A cluster, from another cluster | [`requires`](#cross-cluster-dependency-handling) in its blueprint. Built. It names a blueprint, not a pool |
| An Application, from a pool's clusters | `cluster-pool` |
| A component, from another in the same Application | [Where that component is](#which-clusters-each-component-goes-to) |

- **`sameLabels`** picks the cluster that has the same value as the one the component is on, so that each region uses its own database.
- **Addresses and the names of Secrets only**, never what is in them.
- **It checks who asks.** A pool says which projects may look it up, and none may unless it does.
- **It only looks.** It doesn't keep a cluster from going, and what it found may be up to 15 minutes old. After a failover that is too long, so a database should be reached by an address that stays the same.

##### Traffic to a Pool's Clusters

> **Status:** proposed. The shape below is agreed. The hub's own load balancer has been tried as a prototype; the rest isn't built.

KubeVela places Applications on a pool's clusters, and doesn't send visitors to them. A pool needs an address in front of it that takes in a cluster once the component is healthy there, and stops sending to it before it is drained. KubeVela keeps the list of clusters for that, and stays out of the way of the traffic itself.

```mermaid
flowchart LR
  subgraph fronts["In front of the pool, one or more"]
    cloud["Cloud load balancer<br/>public"]
    hub["A Service on the hub<br/>internal, or to try things out"]
  end
  vela["KubeVela<br/>which clusters are healthy"] -. "keeps the same list for each" .-> cloud
  vela -.-> hub
  cloud --> a["eu-1"] & b["eu-2"]
  hub --> a & b
```

**What stands in front is a choice, and there can be more than one.** Each follows the same list, so adding or swapping one doesn't change the Application or the pool.

| In front | Good for | Know that |
| --- | --- | --- |
| **A cloud load balancer** | Anything users depend on. The advice for production | It costs money, and a plane has to set it up |
| **One per region, with DNS or a global load balancer over them** | Pools over several regions, and [failovers](#failovers) | DNS takes as long as its records live to move visitors |
| **The hub's own** | Internal routing, demos, small tools in one region | See below |

A pool can have a public cloud load balancer and an internal one, one for each region, or the hub's and a cloud one side by side while it moves from the first to the second.

**The hub's own is a plain Kubernetes Service**, without a selector. KubeVela fills its EndpointSlices with the address of each healthy cluster, and takes a cluster out before draining it. It needs nothing installed, and is kept simple on purpose:

- When the hub is down or being upgraded, nobody reaches the Application through it, though the Application still runs on every cluster.
- All of its traffic goes through the hub's nodes.
- KubeVela checks the clusters for it, so while KubeVela is down a cluster that stops answering stays on the list. A cloud load balancer checks for itself.
- Requests already on their way to a cluster that dies wait until they time out.
- The clusters see the hub's address rather than the visitor's.
- A cluster has to have an IP address, and AWS gives its load balancers names. Those need a proxy on the hub, such as Envoy, or a cloud load balancer in front.

**What the prototype showed**, on k3d with two clusters behind the hub's Service and 50 requests a second:

| What happened | Requests that failed | How long |
| --- | --- | --- |
| A cluster joins the pool | 0 | On the list 5s after its component was applied |
| A cluster leaves the pool | 0 | Off the list in 2s, its component removed 10s later |
| The component moves to the other cluster (`moveOff`) | 0 | 8s, start to finish |
| KubeVela is down for 75s | 0 | Nothing to notice |
| A cluster drops off the network | 203 of 850 | Off the list in 9s |
| The only cluster it is on hangs, `startElsewhereAfter: 1m` | All, until it runs on the other | 1m51s: 40s to notice, 71s to wait and start |
| A cluster hangs, with another beside it | About half, until it is off the list | Off the list in about 5s, or 7s after KubeVela starts if it was down too |

Two things it settled:

- **The check has to be a real request.** A machine that hangs still accepts connections, so a check that only connects never takes it off. HTTP Services are asked for a page, by default `/`.
- **Removing waits for the list.** What a component leaves behind on a cluster is kept while the cluster is on the list, and for 10 seconds after, so requests under way can finish.

Use an external load balancer for anything that needs high availability, spans regions, or that people outside the company depend on.

To settle: how a pool names what is in front of it (a load balancer that is [shared infrastructure](#shared-infrastructure) outlives the pool, which is what an address needs), how a cloud load balancer reads the list, and who may use which hostname.

### Fleet Scale Controls

At scale, reconciling many clusters simultaneously can overwhelm the hub API server or downstream provisioning systems. This section provides guidance on scaling the controller architecture.

#### When Do You Need Scale Controls?

| Fleet Size       | Recommendation                                     |
| ---------------- | -------------------------------------------------- |
| <50 clusters     | Single controller instance is sufficient           |
| 50-200 clusters  | Add rate limiting to smooth API server load        |
| 200-500 clusters | Shard controllers (2-5 replicas)                   |
| 500+ clusters    | Sharding + status aggregation + consider multi-hub |
| 1000+ clusters   | Multi-hub architecture (regional GitOps instances) |

#### Primary Mechanism: Controller Sharding

**Sharding is the simplest and most effective approach.** Each controller instance watches a subset of clusters based on labels:

```yaml
# Deploy multiple controller replicas, each handling a partition
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cluster-controller
spec:
  replicas: 3 # 3 shards
  template:
    spec:
      containers:
        - name: controller
          args:
            - --shard-id=$(SHARD_ID)
            - --total-shards=3
          env:
            - name: SHARD_ID
              valueFrom:
                fieldRef:
                  fieldPath: metadata.labels['shard-id']
```

SpokeClusters are assigned to shards via consistent hashing or explicit labels:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: prod-us-east-1
  labels:
    cluster.oam.dev/shard: "1" # Explicit shard assignment
```

This pattern is proven at scale (ArgoCD uses `--application-controller-shard`).

#### Secondary Mechanism: Rate Limiting

For smoother API server load within each shard, configure rate limiting using standard controller-runtime options:

```yaml
# Controller configuration (ConfigMap or flags)
apiVersion: v1
kind: ConfigMap
metadata:
  name: cluster-controller-config
data:
  # Max concurrent reconciles per controller instance
  maxConcurrentReconciles: "10"

  # Rate limiter settings (token bucket)
  rateLimitQPS: "5"
  rateLimitBurst: "10"
```

#### Rollout-Level Controls

`batchSize` on a `roll-clusters` step is how many clusters are on their way at a time. A limit across all running rollouts, or on how many start in a minute, is not designed yet.

#### Implementation Notes

These controls leverage **existing Kubernetes primitives**—no custom implementation required:

| Mechanism       | Implementation                                          |
| --------------- | ------------------------------------------------------- |
| Sharding        | Label selectors on controller watch + multiple replicas |
| Rate limiting   | client-go's `workqueue.RateLimiter` (built-in)          |
| Max concurrency | controller-runtime's `MaxConcurrentReconciles`          |
| Jitter          | Random delay before requeue (`time.Sleep` + jitter)     |

For fleets >500 clusters, consider **status aggregation** to reduce how much spoke state the hub pulls and records on each SpokeCluster:

```yaml
spec:
  statusAggregation:
    # Only write aggregated status every 30s instead of per-cluster
    aggregationInterval: 30s
    # Store detailed per-cluster status in external store
    detailedStatusRef:
      kind: ConfigMap
      name: fleet-detailed-status
```

---

### Maintenance Window Enforcement

> **Not built, and open:** how a rollout goes by the windows of its clusters. Fields on a strategy, as below, no longer fit now that a strategy is steps. `roll-clusters` could pass over, or wait for, a cluster outside its window. `ClusterRolloutCheckpoint` is deferred with it.

Maintenance windows control **when** a SpokeCluster's updates are dispatched. The SpokeClusterController computes and exposes the window state (`SpokeCluster.status.maintenance.inWindow`), which the ClusterRolloutController checks before permitting a dispatch.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: production-us-east-1
spec:
  maintenance:
    windows:
      - name: weekend-maintenance
        start: "02:00"
        end: "06:00"
        timezone: "America/New_York" # IANA timezone
        days: [Sat, Sun]
        dstPolicy: extend # extend | shrink | skip
    enforceWindow: true
    allowEmergencyUpdates: true
status:
  maintenance:
    inWindow: true
    currentWindow: { name: weekend-maintenance, endsAt: "2024-12-28T11:00:00Z" }
    nextWindow:
      { name: weeknight-maintenance, startsAt: "2024-12-30T08:00:00Z" }
```

**In-Progress Update Strategies** (when window ends during update):

| Strategy     | Behavior                                           |
| ------------ | -------------------------------------------------- |
| `continue`   | Complete the update (default)                      |
| `graceful`   | Complete current step, pause before next           |
| `checkpoint` | Pause immediately, create checkpoint, resume later |

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterRolloutStrategy
spec:
  maintenanceWindows:
    respectClusterWindows: true
    skipIfOutsideWindow: true
    maxWaitTime: "168h"
    inProgressUpdateStrategy: graceful
```

---

### Cluster Lifecycle Management

The `Cluster` CRD supports the full cluster lifecycle, from provisioning new clusters to adopting existing ones, via three modes of operation.

#### Cluster Modes

```
CLUSTER LIFECYCLE MODES (set on SpokeCluster.spec.mode)

MODE 1: PROVISION  -  "create a new cluster from scratch"
  input: blueprint with Provision planes + credential
  flow:  wait for what is required → Provision planes (hub) → connect
         → clusterInit + planeProvisioning (spoke reconciles the dispatched blueprint)
         → healthValidation (spoke; hub reads by pull)  → Cluster ready

MODE 2: ADOPT (deferred)  -  "take over an existing cluster created elsewhere"
  input: kubeconfig or Terraform state + blueprint
  flow:  setup on the hub (IAM, RBAC, discovery / state import)
         → clusterInit + planeProvisioning (spoke)
         → healthValidation (spoke; hub reads by pull)

MODE 3: CONNECT  -  "just manage what is already in the cluster"
  input: kubeconfig (+ optional blueprint)
  flow:  healthValidation only (spoke; hub reads by pull)

clusterInit, planeProvisioning, and healthValidation are reconciled by
vela-cluster-core on the spoke (see Lifecycle Phases).
```

**Component Execution Model**

The lifecycle phase determines where each ClusterPlane's resources are reconciled. Shared infrastructure is reconciled on the hub and has no phases; the rest is reconciled by `vela-cluster-core` on the spoke (see [Cluster Lifecycle Phases](#cluster-lifecycle-phases-clusterinit-planeprovisioning-healthvalidation)):

| Execution Context                         | Lifecycle Phase            | Reconciled On | Resources Land On            | Examples                                                                    |
| ----------------------------------------- | -------------------------- | ------------- | ---------------------------- | --------------------------------------------------------------------------- |
| **Shared infrastructure**                 | N/A                        | Hub           | Cloud provider               | VPC, IAM roles, DNS zones                                                   |
| **Provisioning**                          | Before the phases          | Hub           | Cloud provider               | Control plane, node pools, the cluster's own IAM roles                      |
| **Foundational layer**                    | `clusterInit`              | Spoke         | Spoke cluster                | CNI, base controllers/operators, Helm runtime, base CRDs                    |
| **Cluster planes**                        | `planeProvisioning`        | Spoke         | Spoke cluster                | Cilium, cert-manager, ingress controller, monitoring agents                 |
| **Acceptance and health**                 | `healthValidation`         | Spoke         | Spoke cluster (read by hub)  | Validation apps, smoke tests, readiness checks                              |
| **Application workloads**                 | N/A, uses Application CRD  | Spoke         | Spoke cluster                | Databases, message queues, application services                             |

- **Shared infrastructure**: the plane in a [SharedInfrastructure](#shared-infrastructure), which the hub reconciles against cloud APIs. It is there before the clusters that use it.
- **Provisioning**: the blueprint's Provision planes, which the hub runs once for each cluster. See [Mode 1](#mode-1-provision---create-new-cluster).
- **Foundational layer**: `vela-cluster-core` on the spoke reconciles `clusterInit`, the CNI, base operators, Helm runtime, and CRDs that the cluster planes depend on.
- **Cluster planes**: `vela-cluster-core` reconciles the dispatched blueprint's Deploy planes (networking, security, observability) into the local `Cluster`. The hub only dispatches; it does not render or apply the planes.
- **Acceptance and health**: `healthValidation` runs on the spoke; the hub reads the verdict on demand (pull), never by push.
- **Application workloads**: not part of ClusterPlane. Application-scoped infrastructure (databases, caches, queues) is managed through the existing `Application` CRD using standard `ComponentDefinition` and `TraitDefinition` resources. These depend on cluster-level infrastructure being in place first.

#### Mode 1: Provision - Create New Cluster

> **Status:** built in the POC and proved on k3d with vClusters and the vCluster credential provider, with a stand-in for the service that hands out accounts. Nothing here has run against a real cloud.

A `SpokeCluster` in `provision` mode makes its own cluster. Its blueprint has the planes that make the cluster, run on the hub, and the planes that go on it.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: prod-us-east-1
  namespace: vela-system
  labels: { region: us-east-1, environment: production }
spec:
  mode: provision

  # What it uses that is there already
  shared:
    network: { name: network-us-east }

  # What makes the cluster, and what goes on it
  blueprintRef: { name: production-standard }
  # By plane, over the blueprint's own. Checked against the plane's parameter
  properties:
    cluster: { vpcId: $(context.shared.network.vpcId) }
    node-pools: { nodeCount: 5 }

  # How the hub reaches it, with what the Provision planes gave
  credential:
    type: credentialProvider
    credentialProvider:
      name: aws
      config:
        clusterName: $(context.planes.cluster.clusterName)
        region: us-east-1

  provision:
    # delete or orphan: what becomes of the real cluster. No default
    deletionPolicy: orphan
---
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
  namespace: vela-system
  annotations: { blueprint.oam.dev/publishVersion: "1.2.0" }
spec:
  planes:
    # These have stage: provision
    - name: iam
      ref: { name: eks-iam }
    - name: cluster
      ref: { name: eks-cluster }
      dependsOn: [iam]
    - name: node-pools
      ref: { name: eks-node-pools }
      dependsOn: [cluster]
    # These have stage: deploy
    - name: networking
      ref: { name: networking }
      dependsOn: [cluster]
    - name: security
      ref: { name: security }
      dependsOn: [networking]
```

**The order:**

```mermaid
flowchart LR
    S[("shared<br/>network")] --> P1
    subgraph P["Provision: on the hub, once per cluster"]
        direction LR
        P1["iam"] --> P2["cluster"] --> P3["node-pools"]
    end
    P3 --> C["Connect:<br/>the credential"]
    C --> D1
    subgraph D["Deploy: on the cluster"]
        direction LR
        D1["networking"] --> D2["security"]
    end
    D2 --> R(["Healthy, open to Applications"])
```

| | How it works |
| --- | --- |
| **What it waits for** | What it names in `shared`, and what its blueprint `requires`, before anything is made |
| **What the planes are** | Ordinary [ClusterPlanes](#cloud-infrastructure-as-a-clusterplane), with workflows, policies, sources and outputs. Those of the Provision stage go to the hub, where Crossplane, Cluster API, Terraform or vCluster does the work |
| **What they read** | `$(context.cluster.name)`, its labels, `$(parameter...)`, `$(context.requires...)`, and outputs of the planes they depend on. What is shared reaches them as a parameter |
| **Between the stages** | A Deploy plane may depend on a Provision plane, and read its outputs. The other way round is refused when the blueprint is published. Every Deploy plane waits for the cluster to be connected, whether it depends on a Provision plane or not |
| **When it connects** | Once all the Provision planes are healthy and each output that `spec.credential` reads is there and not empty. Until then the status says what it waits for |
| **When it fails** | The plane is `Failed` with the step and why, as any plane is. Nothing is sent to the cluster, and what was made so far stays for the next try |
| **Which blueprints fit** | In `provision` mode, one with at least one Provision plane. In `connect` mode, one with none, or KubeVela would try to make a cluster that is there. Another is refused, and a rollout of a version that no longer fits leaves the cluster and says why |

![A cluster that is being made in VelaUX: one Provision plane is healthy, one progresses and the Deploy planes wait](../resources/cluster-infrastructure/cluster-provisioning.png)

*A cluster that is being made. Its Deploy planes wait for it to be connected. Sample data.*

*Why it is on the cluster and not on the pool.* A pool is for many clusters that are alike. One production cluster that is never replaced has to be made too, and needs the same planes, history, health and Operations. With provisioning on the cluster, both are made the same way, and [a pool only scales](#6-clusterpool).

*Why one blueprint.* What runs on a cluster depends on how it was made. Model servers need GPU nodes, and a database needs the right disks. In one blueprint that is a `dependsOn` like any other:

```yaml
kind: ClusterBlueprint
metadata: { name: llm }
spec:
  planes:
    - name: cluster
      ref: { name: eks-cluster }
    - name: gpu-nodes
      ref: { name: eks-gpu-nodes }
      dependsOn: [cluster]
    - name: gpu-operator
      ref: { name: gpu-operator }
      dependsOn: [gpu-nodes]
    - name: model-serving
      ref: { name: model-serving }
      dependsOn: [gpu-operator]
```

Without `gpu-nodes` it can't be published, since `gpu-operator` depends on a plane that isn't there.

| Option | For | Against |
| --- | --- | --- |
| **One blueprint for both** (chosen) | One version and one rollout for each cluster. What depends on what is written once, and checked when it is published | Its list of planes is repeated for each cloud and each kind of cluster |
| **Two: one makes the cluster, the other runs on it** (an earlier draft) | Three ways to make a cluster and three things to run are six blueprints, not nine | Not every pair works, and nothing says so: `llm-infra` on a cluster with no GPUs stays `Pending`. Each cluster is on two versions |
| **Two, each saying what it provides and needs** | Bad pairs are refused | A list of capabilities to agree on and keep, with conditions, since the same blueprint has GPUs or not by its `properties` |

*What it costs.*

- **Repetition.** A plane is what is reused, so only the list is repeated. A new version of the CNI's plane still has to be published in each blueprint that has it.
- **Two kinds of change in one version.** See [below](#in-place-or-a-new-cluster): one version can't both be safe for a running cluster and need a new one. Publish the two changes as two versions, the safe one first.
- **Connected clusters** need a blueprint of their own, with the same Deploy planes and none that provision.

Should the combinations become many, a blueprint could take in the planes of another. That is not designed.

*What it replaces.* In the first published version of this KEP, `infraProvisioning` named a second blueprint, while the examples had one blueprint with an `aws-foundation` plane that made the cluster for the others to wait on. This keeps the examples' way. What is new is that a plane says which stage it is for, and that what is shared is [SharedInfrastructure](#shared-infrastructure).

*Why several planes and not one.* IAM, the control plane and node pools can each have their own team and version.

##### How the Hub Gets the Credential

Names and addresses pass through KubeVela. The secret itself never does.

**With a kubeconfig.** The tool that makes the cluster writes the kubeconfig to a Secret on the hub. The plane's output is only that Secret's name:

```mermaid
sequenceDiagram
    participant P as Provision plane
    participant T as Cluster API
    participant S as Secret on the hub
    participant C as SpokeCluster controller
    participant G as cluster-gateway
    P->>T: make the cluster
    T->>S: write the kubeconfig
    P-->>C: output kubeconfigSecret, the name only
    C->>S: read it, and nothing else does
    C->>C: check it
    C->>G: store the credential
    G-->>C: connected
```

```yaml
# The plane
kind: ClusterPlane
metadata: { name: capi-cluster }
spec:
  stage: provision
  components:
    - name: cluster
      type: capi-cluster
      properties: { name: $(context.cluster.name) }
  outputs:
    - name: kubeconfigSecret
      valueFrom:
        component: cluster
        # Cluster API names the Secret <cluster>-kubeconfig. The definition puts that in an annotation
        fieldPath: metadata.annotations.kubeconfigSecret
---
# The cluster
kind: SpokeCluster
spec:
  credential:
    type: kubeconfig
    kubeconfig:
      secretRef:
        name: $(context.planes.cluster.kubeconfigSecret)
        key: value # where Cluster API puts it. The default is kubeconfig
```

**With a credential provider.** The outputs are plain facts about the cluster, which the provider's settings read. The provider gets short-lived tokens by itself, and there is no kubeconfig to copy:

```yaml
spec:
  credential:
    type: credentialProvider
    credentialProvider:
      name: spire
      config:
        endpoint: $(context.planes.cluster.endpoint)
        caData: $(context.planes.cluster.caData) # a CA certificate, which is public
```

| | How it works |
| --- | --- |
| **What can be read** | `$(context.planes.<plane>.<output>)` of a Provision plane, in `spec.credential` only. A Deploy plane has no outputs until the hub is connected |
| **Secrets** | An output is never secret. Outputs and provider settings are stored in the clear, so one that reads a Secret's content is refused |
| **Where the kubeconfig Secret is** | In the `SpokeCluster`'s own namespace. Another is refused, or anyone who can make a `SpokeCluster` could use any kubeconfig on the hub. So the plane has to tell the tool where to write: vCluster, for one, writes to the virtual cluster's namespace unless told otherwise |
| **When the kubeconfig is rotated** | The hub takes the new one. In cluster-gateway's namespace (`vela-system` by default) the Secret is watched, so this is at once. In any other it is at the next periodic check |
| **When an output changes** | The hub connects with the new value. If it goes away, or the plane is not healthy, the last one stays and the status says so |
| **Which to use** | A provider wherever there is one. A kubeconfig usually means a long-lived credential on the hub for each cluster |

##### In Place or a New Cluster

A change to a Deploy plane is always made on the cluster. For a Provision plane it depends: another node is safe to add to a real cluster, and a new address range is not. Unless the plane says a change is safe, it takes a new cluster:

```yaml
kind: ClusterPlane
metadata:
  name: eks-node-pools
  annotations: { plane.oam.dev/publishVersion: "1.4.0" }
spec:
  stage: provision
  inPlace:
    # Clusters on these versions of the plane can be moved to this one
    from: ^1.2
    # Values that can be changed on a cluster that is there
    parameters: [nodeCount]
```

| The change | A pool's cluster | A cluster in no pool |
| --- | --- | --- |
| To Deploy planes only | Made on the cluster | Made on the cluster |
| To Provision planes, with `inPlace` covering each one it touches | Made on the cluster | Made on the cluster |
| Any other, to the cluster's `properties` or `shared` | Replaced, as the pool's `updateStrategy` says | Refused, with the reason |
| Any other, from a rollout of a new version | Replaced, when the rollout gets to it | Stays on the version it has, and the rollout says why |

`parameters` covers a parameter whatever its value comes from, a shared output included. What a Provision plane reads straight in a component can't be marked as safe. For a label of the cluster, make it a parameter. For an output of another plane there is no way yet. A default that comes with a new version is for `from` to allow.

The plane's team decides, since only they know what the tool underneath does with a change. A Provision plane that a version adds or takes away is not covered by any `inPlace`, so it takes a new cluster.

**A new version moves by `ClusterRollout`.** Publishing one moves nothing, a new cluster starts on the newest, and a `blueprintRef` with a `revision` is pinned. The rollout compares the Provision planes of the two versions, and what each is given:

```mermaid
flowchart TD
    A["ClusterRollout llm 1.2 to 1.3<br/>gets to a cluster"] --> B{"Did a Provision plane change?"}
    B -->|no| I["Changed in place,<br/>waited for until healthy"]
    B -->|yes| C{"Does inPlace cover<br/>every change?"}
    C -->|yes| I
    C -->|no| D{"Is it in a pool?"}
    D -->|yes| R["The pool makes one on 1.3"]
    D -->|no| L["Left on 1.2, and named in<br/>the rollout's status with the reason"]
    R --> H{"Does data hold the old one?"}
    H -->|no| G["The old one is drained and deleted"]
    H -->|yes| K["The old one stays until<br/>the data is moved"]
```

- **The rollout says which clusters go and when, the pool how.** Waves, approvals and checks are the rollout's. The pool's `updateStrategy` still bounds how many of its members are replaced at once. With `OnDelete` a member that has to be replaced is left, and named in the same way.
- **A replacement counts as the cluster it stands for.** The rollout waits for the new one to be healthy, as it would have for the old.
- **Undo is a move to the earlier version, under the same rules.** The earlier version's `inPlace.from` seldom covers a later one, so an undo usually replaces a pool's clusters. A cluster in no pool that was changed in place can't be put back unless the earlier version says it can: the undo leaves it, says so, and ends as `Failed`. Many clouds can't take a Kubernetes version back at all, so put an approval before those clusters.

- **Where both stages change, Provision goes first.** The Deploy planes are sent once the changed Provision planes are healthy.
- **A cluster in no pool can be left behind.** If 1.3 needs a new cluster, one that can't be replaced stays on 1.2, and gets nothing that later versions bring to its Deploy planes either. Its status and the rollout say so. Somebody has to make its successor, or publish fixes for 1.2 as 1.2.1 and pin it to that.

*Why not leave it to the pool.* Every pool that uses `llm` would start to replace its clusters as soon as 1.3 was published, with no canary and nobody asked. And a cluster in no pool would have nothing to say when it takes a change that is safe.

##### What a Blueprint Needs of the Cluster

> **Status:** built in the POC. A rollout stopped by a cluster that is too old is proved on k3d, the rest by tests.

A plane or a blueprint can say which Kubernetes version it needs:

```yaml
kind: ClusterBlueprint
metadata: { name: llm }
spec:
  requirements:
    kubernetes: { minVersion: "1.33" }
```

A blueprint needs the highest that it or any of its Deploy planes asks for. For a Provision plane it is the hub's version that counts. It is part of what is published, so a later version can ask for more.

| When | What happens on a cluster that is too old |
| --- | --- |
| Its `blueprintRef` is set to the blueprint | Refused, with both versions |
| A rollout gets to it | It is not moved, and the rollout counts it as failed |
| It has just been provisioned, or connected for the first time | It is connected, no Deploy plane is sent, and its status says why |
| It can't be reached, so its version is not known | Nothing is sent until it is |

What a plane needs of another plane is a `dependsOn` in the blueprint, [as above](#mode-1-provision---create-new-cluster).

##### What an Application Needs of the Cluster

> **Status:** built in the POC and proved on k3d: Applications placed by labels skip a cluster without the plane, one that names it is refused, a rollout that takes the plane away is refused with the Applications named, and a cluster that gains the plane gets them.

An LLM service belongs on a cluster that can serve models. Its definition says so, by naming the plane it needs:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ComponentDefinition
metadata: { name: llm-service, namespace: vela-system }
spec:
  requirements:
    planes: [model-serving]
```

Whoever writes the Application doesn't have to know:

```mermaid
flowchart LR
    A["Application with an llm-service,<br/>placed by region: eu"] --> B["eu-llm-7f3ka<br/>has model-serving, healthy"] --> Y["Deployed"]
    A --> C["eu-web-q92md<br/>has no such plane"] --> N["Skipped"]
    A -.->|no cluster left| E["Not deployed: llm-service needs the plane<br/>model-serving, which no cluster in region eu has"]
```

| | How it works |
| --- | --- |
| **What is matched** | The plane's `name` in the cluster's blueprint, not the `ClusterPlane` it refers to. On AWS and GCP `model-serving` may be two different planes with one name |
| **Placed by labels** | Clusters without the plane are skipped. With none left the Application is not deployed, and says what it needs |
| **A cluster named directly** | Refused, with the plane that is missing |
| **The plane is not healthy** | Nothing new is placed there until it is, and the deploy waits. What runs there already is left alone |
| **A cluster gets the plane later** | Once it is healthy, the Applications that need it and select the cluster, and have nothing on it, run their workflow again |
| **A version takes the plane away** | The rollout doesn't move a cluster with Applications that need it, and names them. It can be [done all the same](#cross-cluster-dependency-handling) with `breakRequirements`. What runs there then stays until the Application is next deployed, which skips the cluster |
| **A cluster with no blueprint** | Has no planes, so nothing that needs one goes there. This includes the hub |
| **Traits** | A `TraitDefinition` has the same field, and what a component and its traits need is added up, with what the definitions they extend need |

*Why a plane and not a capability.* The planes are known already, with their health, so there is no second list to agree on. The price is that blueprints have to use the same name for the same thing.

*What it doesn't check.* Whether there is room. An LLM cluster with every GPU taken still has the plane, and the Pod waits as it would on any cluster.

##### Which Clusters Each Component Goes To

> **Status:** agreed and built. All of it is proved on k3d clusters, pools held at a minimum included.
A topology policy sends every component to every cluster it matches. It can also say how many clusters each component needs, how many it may have, and which of the matching ones suit it:

```yaml
policies:
  - name: prod
    type: topology
    properties:
      clusterLabelSelector: { env: prod }
      minClusters: 2                 # each component
      components:                    # and those that differ
        - { name: worker, maxClusters: 2 }
        - { name: cache, with: website }
        - { name: db, clusterLabelSelector: { storage: persistent }, minClusters: 1, maxClusters: 1 }
```

With five `env: prod` clusters, one of them also `storage: persistent`, `website` and `cache` are on all five, `worker` on two and `db` on the one.

```mermaid
flowchart LR
    subgraph app["Application"]
        W["website"]
        CA["cache<br/>with website"]
        WO["worker<br/>max 2"]
        DB[("db<br/>storage: persistent, max 1")]
    end
    subgraph prod["env: prod"]
        C1["prod-1"]
        C2["prod-2"]
        C3["prod-3"]
        C4["prod-4"]
        C5["prod-5<br/>storage: persistent"]
    end
    W & CA --> C1 & C2 & C3 & C4 & C5
    WO --> C1 & C2
    DB --> C5
```

| Field | Default | Meaning |
| --- | --- | --- |
| `minClusters` | none | How many clusters a component needs. With fewer it runs where it can, and the Application says "website: 1 of 2 clusters" |
| `maxClusters` | none | How many it may be on. KubeVela chooses which |
| `startElsewhereAfter` | `5m` | How long its cluster may not answer before it [starts on another](#when-a-cluster-doesnt-answer), or `never`. Goes with `maxClusters` |
| `components[].name` | | The component that differs. Its own counts take the place of those above |
| `components[].clusterLabelSelector` | none | Labels a cluster needs for this component, besides what the topology asks. It narrows the choice and never widens it |
| `components[].with` | none | The component whose clusters it shares. It then has no counts or labels of its own |

![The topology form in VelaUX, with a component picked from the application](../resources/cluster-infrastructure/placement-form.png)

*The Placement tab of the topology policy. Sample data.*

They go with `clusterLabelSelector`, an `environment` or `targets`, and are refused with `clusters`, which names the clusters already. Clusters are counted, not namespaces, and each topology counts by itself.

**How clusters are chosen for a component:**

```mermaid
flowchart TD
    A["Clusters the topology matches"] --> B["Those with the component's own labels"]
    B --> C["Those with the planes its definition needs"]
    C --> D["Those where what it reads,<br/>or goes with, is"]
    D --> E{"Any left?"}
    E -->|no| F["Not deployed: names the<br/>component and what is missing"]
    E -->|yes| G{"More than maxClusters?"}
    G -->|no| H["All of them"]
    G -->|yes| I["Those it is on already, then ready ones,<br/>then those with the fewest components, then by name"]
    H --> J["Recorded in status.placements"]
    I --> J
    J --> K{"Fewer than minClusters?"}
    K -->|yes| L["Runs where it can, and says<br/>1 of 2 clusters"]
    K -->|no| M["Done"]
```

| | How it works |
| --- | --- |
| **Choosing** | Clusters it is on already come first, then those that are ready, then those with the fewest components, then by name. There is no reckoning of room or zones |
| **The choice is kept** | It is recorded for each component in the Application's status, and stands for as long as the clusters match. A new cluster moves nothing |
| **Moving** | A component moves when its cluster is leaving a pool, is detached or deleted, or no longer matches the topology. One that doesn't answer is not left, but the component may [start elsewhere](#when-a-cluster-doesnt-answer) meanwhile. What the component had there is removed once it runs in its new place, and nothing else is. Where it leaves data behind it is [held](#6-clusterpool), unless the cluster itself goes |
| **A cluster loses a label the component itself asked for** | The component stays, and the status says so, until somebody allows the move with `app.oam.dev/move-off: "db/prod-5"` on the Application and runs its workflow again. Volumes would not go with it |
| **No cluster suits it** | The Application is not deployed, and says which component and which labels |
| **Planes** | What a definition [needs of a cluster](#what-an-application-needs-of-the-cluster) counts for that component alone. A database that needs `persistence` keeps nothing else off the other clusters |
| **Access** | Whoever deploys needs access to every cluster that matches, so a later move can't be refused |
| **Access that is taken away later** | An Application whose project may no longer use any of its clusters keeps running there. Its page and `vela status` say "Access Withdrawn" and name the cluster |

![Where each component runs, on an Application's page in VelaUX](../resources/cluster-infrastructure/placement.png)

*Where components run, on the Application's page: one stays on a cluster that lost its label, one is moving, and one is short of a cluster. Sample data.*

**When a cluster changes under a component:**

```mermaid
flowchart TD
    A["Something changed about<br/>a cluster it is on"] --> B{"What?"}
    B -->|"doesn't answer"| Q{"For startElsewhereAfter,<br/>no data there when last seen,<br/>and another cluster is up?"}
    Q -->|no| S["Stays"]
    Q -->|yes| N
    B -->|"leaves its pool, or is detached"| M["Moves"]
    B -->|"the Application asks for<br/>something else"| M
    B -->|"lost a label the<br/>component asked for"| H["Stays, and says so"]
    B -->|"no longer matches the topology,<br/>or lost a plane it needs"| D{"Is there data in the<br/>component's namespaces?"}
    D -->|no| M
    D -->|"yes, or it can't be told"| E["The deploy stops,<br/>and names the volume claims"]
    H -->|"app.oam.dev/move-off"| M
    E -->|"app.oam.dev/move-off"| M
    M --> N["Runs in the new place,<br/>then is taken off the old one"]
```

Any volume claim in the namespace counts, since KubeVela can't tell whose it is. A component that moves along with the one it reads is not looked at for data of its own.

###### When the Clusters Themselves Change

> **Status:** built in the POC and proved on k3d clusters, by labels, environments and targets.

An Application that names its clusters stays on those. One that has them found is placed again when what it finds changes, in a pool or not:

| Its topology goes by | It is placed again when |
| --- | --- |
| `clusterLabelSelector` | A cluster with those labels is ready, one loses or gets them, or one is detached |
| `environment` | The project's environment comes to other clusters |
| `targets` | The target does |

Each deploy step records what its topologies came to in the Application's status:

```yaml
status:
  topologies:
    - name: prod
      places: [prod-1/shop-web-prod, prod-2/shop-web-prod]   # <cluster>/<namespace>, or the cluster alone by labels
```

Once they come to something else, the workflow runs again.

```mermaid
flowchart TD
    A["A cluster, environment<br/>or target changed"] --> B{"Same clusters as<br/>last deployed to?"}
    B -->|yes| S["Nothing runs"]
    B -->|no| C{"Any cluster left?"}
    C -->|no| S2["Stays where it is"]
    C -->|yes| D{"Workflow over?"}
    D -->|no| W["Looked at again<br/>once it is"]
    D -->|yes| E["The workflow runs again"]
    E --> F["New clusters get it. Those it left are<br/>cleaned up, unless there is data"]
```

| | How it works |
| --- | --- |
| **The whole workflow runs** | Its approvals, notifications and other steps too, as when a pool opens a member. An Application that shouldn't move by itself names its clusters |
| **Data on a cluster it leaves** | The deploy stops and names the volume claims, until the move is allowed with `app.oam.dev/move-off`. Any claim in the namespace counts, so a website beside a database is held as well |
| **A cluster in a pool** | The pool opens and empties its members for topologies that go by labels. Environments and targets are followed all the same |
| **It comes to no cluster** | It stays where it is. Taking the last cluster from an environment doesn't remove what runs there |
| **A detached cluster** | What runs there is left running, as the hub can't reach it any more |
| **KubeVela restarts or is upgraded** | Nothing runs again. An Application deployed before there was a record is followed from its next deploy |
| **Not followed** | A topology in a `Policy` object of its own, or written into a step |

###### When a Cluster Doesn't Answer

A component with `maxClusters` starts on another cluster once its own has not answered for `startElsewhereAfter`. That is 5 minutes unless the topology says, which is what Kubernetes gives the Pods of a node that is lost.

```yaml
      startElsewhereAfter: 10m          # for all of them
      components:
        - { name: website, maxClusters: 2 }
        - { name: importer, maxClusters: 1, startElsewhereAfter: never }
```

| It starts elsewhere only if | Why |
| --- | --- |
| It had no data on the cluster when that was last looked at | A copy without the data is no use, and two that each take writes are worse. KubeVela looks for volume claims in the component's namespaces from a minute after each deploy, and again as it checks the Application. A cluster that was never looked at counts as having data. A claim made since the last look, a few minutes at most, is missed |
| Another suitable cluster is known to be up | If the hub loses its own network, every cluster goes quiet at once, and nothing moves |
| The cluster gave no answer at all | One that refuses the hub's credential is up, and so is what runs on it |

> **Two copies for a while.** If the old cluster was up all along, and only the hub couldn't reach it, the component is on more clusters than `maxClusters` until it answers again. Its old copy is then removed. For work that must never run twice, use `never`.

`SpokeCluster.status.unansweredSince` says since when. A cluster connected without a `SpokeCluster` has nobody to notice, so components stay on it.

**Reading another component.** `dependsOn`, inputs and a plain `$(component.db.output...)` are about the component in the same cluster and namespace. The reader so goes only where what it reads is, and is refused if it asks for more clusters than that. `$(component.db.cluster("east")...)` reads it in a cluster that is named. Where KubeVela chooses the cluster there is no name to write, and `placements()` gives the places it is in:

```yaml
# The one place of a component with maxClusters: 1
host: '$(component.db.placements()[0].output.data.host)'
# Every place
hosts: '$(component.cache.placements().map(p, p.output.data.host))'
```

Each place has `cluster`, `namespace`, `output` and `outputs`, and they are sorted by cluster and namespace. A place is listed once the component has been healthy there, and until the component leaves it. The reader waits for as many as `minClusters`, or for one. `[0]` on a component that may be in several places is let through with a warning.

- The reader is rendered again in the same deploy step until it has seen every place, and in each run after that. With a deploy step for each region, a reader in an earlier step sees only the places there were by then, until the next run.
- A value in its Pods' environment then restarts them, so for a component on every cluster of an autoscaled pool one shared address is the better choice.
- Only the value crosses clusters. The address in it has to be one the reader's cluster can reach.
- A component can't read its own places.

###### In a Step of Your Own

The `deploy` and `deploy-components` steps go by all of this. A platform team's own step definition can too, with these CueX functions:

| Function | What it does |
| --- | --- |
| `vela/multicluster.#PlaceComponents` | Decides where components go, exactly as `deploy` does, and records it. It applies nothing: the step does that, with `vela/oam.#ApplyComponent` |
| `vela/multicluster.#ComponentPlacements` | Reads which clusters each component is on, which others could take it, and which it is staying on or leaving |
| `vela/multicluster.#Deploy` | The whole `deploy` step. `moveOff` has components leave a cluster |
| `vela/fleet.#GetCluster` | Reads a cluster: its planes, health, and since when it hasn't answered |
| `vela/fleet.#ClusterData` | Says whether a cluster has volume claims that would go with it |

The `vela/multicluster` ones work in the workflow of an Application, and the `vela/fleet` ones in definitions installed in `vela-system`.

```cue
import (
	"vela/multicluster"
	"vela/oam"
)

app: oam.#LoadComponets

places: multicluster.#PlaceComponents & {
	$params: {
		policies: ["eu-clusters"]
		components: ["frontend"]
		moveOff: [{component: "frontend", cluster: "eu-1"}]
	}
}

apply: {
	for c in places.$returns.components for p in c.placements {
		"\(c.name)-\(p.cluster)-\(p.namespace)": oam.#ApplyComponent & {
			$params: {value: app.$returns.value[c.name], cluster: p.cluster, namespace: p.namespace}
		}
	}
}
```

`moveOff` fails the step where the component has data on the cluster, or where the cluster can't say, unless it sets `withData: true`. A component with `maxClusters` gets another cluster in its place, and keeps to it. One that goes to every cluster is back on the one it left at the next deploy without `moveOff`.

`deploy-components` places each component by itself, so it doesn't hold a component to the clusters of another that it reads and that the step names separately. `deploy` does.

##### Deleting a Cluster that Was Provisioned

A `SpokeCluster` takes itself down in the reverse order: its Applications are drained, then its Deploy planes go, then its Provision planes, and the real cluster with them. Shared infrastructure stays.

```mermaid
flowchart LR
    A["Deletion asked for"] --> B{"Required by another cluster,<br/>needed for a minimum,<br/>or data on it?"}
    B -->|yes| W["Waits, and says for what"]
    B -->|no| C["Applications leave"] --> D["Deploy planes go"]
    D --> E{"provision.deletionPolicy"}
    E -->|delete| F["Provision planes go,<br/>and the real cluster"]
    E -->|orphan| G["The real cluster is<br/>left running"]
```

`provision.deletionPolicy` says what becomes of the real cluster:

| | |
| --- | --- |
| `delete` | It is destroyed, with everything on it |
| `orphan` | It is left running, and KubeVela forgets it |

There is no default outside a pool. Leaving it out is refused, since neither guess is safe with a real cluster. In a pool it is always `delete`, and may be left out: a member is replaceable, and one left behind would only cost money.

This is apart from `spec.deletionPolicy` (`detach` or `orphan`), which is about the hub's registration of a cluster and is there in every mode.

#### Mode 2: Adopt - Connect to Existing Cluster

> **Deferred.** Adopt stays in the design and is not built until a case needs it.
>
> **Open question: is it needed at all?** Clusters here are ephemeral: a [ClusterPool](#6-clusterpool) replaces its members and does not repair them. A cluster created elsewhere can be connected as it is, pool members opened beside it, its Applications moved over, and the old cluster retired. What would argue for adopting is a cluster that cannot be replaced that way, such as one whose data cannot be moved. Component discovery, mapping what is installed onto planes, `adoptionStatus` and Terraform state import are deferred with it.

Connect to an existing cluster and bring it under management. The SpokeClusterController manages connectivity through cluster-gateway (hub-initiated).

**Connectivity Options:**

| Option                     | Description                                | Use Case                     |
| -------------------------- | ------------------------------------------ | ---------------------------- |
| `credential` (inline)      | Credentials directly in spec               | Simple, self-contained       |
| `credential.secretRef`     | Reference to kubeconfig secret             | Standard Kubernetes pattern  |
| `credential.cloudProvider` | Cloud-native auth (IAM, workload identity) | Production cloud deployments |

**Option 1: Inline Credentials:**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: new-partner-cluster
spec:
  mode: adopt

  # Inline credential - controller manages connectivity directly
  credential:
    type: X509 # X509, ServiceAccountToken, Bearer
    endpoint: "https://partner.k8s.example.com:6443"
    caData: "LS0tLS1CRUdJTi..."
    certData: "LS0tLS1CRUdJTi..."
    keyData: "LS0tLS1CRUdJTi..."

  blueprintRef:
    name: partner-minimal
```

**Option 2: Secret Reference (Standard Kubernetes pattern):**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: production-us-east-1
spec:
  mode: adopt

  # Reference any kubeconfig secret
  credential:
    secretRef:
      name: prod-cluster-kubeconfig
      namespace: vela-system
      key: kubeconfig # Optional, defaults to "kubeconfig"

  blueprintRef:
    name: production-standard
```

**Option 3: Cloud Provider Native Auth (Recommended for cloud):**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: eks-production
spec:
  mode: adopt

  # Use cloud-native authentication (no static credentials)
  credential:
    cloudProvider:
      type: aws-eks
      clusterName: my-eks-cluster
      region: us-east-1
      # Uses workload identity / IRSA - no credentials stored
      # SpokeClusterController assumes the per-cluster IAM role (EKS Pod Identity)

  blueprintRef:
    name: production-standard
```

**Step-by-Step Adoption Workflow:**

```yaml
# Step 1: Create Cluster CRD with credentials (no CLI needed)
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: legacy-production
  namespace: vela-system
spec:
  mode: adopt
  credential:
    secretRef:
      name: legacy-production-kubeconfig
  adoption:
    existingResources:
      mode: discover
  blueprintRef:
    name: production-standard
    reconcileMode: dryRun

---
# Step 2: After reviewing status.adoptionStatus.discoveredComponents:

apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: legacy-production
spec:
  mode: adopt
  credential:
    secretRef:
      name: legacy-production-kubeconfig
  adoption:
    existingResources:
      mode: reconcile # Now actually reconcile
  blueprintRef:
    name: production-standard
    reconcileMode: gradual
    gradualReconcile:
      order:
        - action: upgrade
          components: [ingress-nginx, cert-manager]
        - action: install
          components: [gatekeeper]
        - action: install
          components: [prometheus-stack]
      pauseBetweenPhases: "1h"
      progression: manual
```

#### Mode 3: Connect - Manage Existing Cluster

Connect to an existing cluster without adopting infrastructure management. Uses the same connectivity options as Mode 2. connect asserts that the cluster already exists and attaches to it; it never creates a cluster. Creating a cluster when it is absent is the role of provision. This makes `mode` the seam between attaching and provisioning.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: partner-cluster
  namespace: vela-system
spec:
  # MODE: Just connect and manage Kubernetes resources
  mode: connect

  # Any connectivity option works (see Mode 2 for all options)
  credential:
    secretRef:
      name: partner-cluster-kubeconfig

  # Or use cloud provider auth:
  # credential:
  #   cloudProvider:
  #     type: gcp-gke
  #     projectId: my-project
  #     clusterName: partner-cluster
  #     region: us-central1

  # What to manage (optional - limits scope)
  managementScope:
    namespaces:
      include:
        - vela-managed-*
        - platform-*
      exclude:
        - kube-system
        - kube-public
    labelSelector:
      matchLabels:
        managed-by: vela

  # Blueprint (optional)
  blueprintRef:
    name: partner-minimal

status:
  mode: connect
  connectionStatus: Connected
  managementScope:
    managedNamespaces: 5
    managedResources: 47
```

#### Cluster Lifecycle Phases: clusterInit, planeProvisioning, healthValidation

A managed cluster moves through these lifecycle phases. What it [shares with other clusters](#shared-infrastructure), and the cluster itself, are made on the hub before the first of them. `clusterInit` runs on the spoke: `vela-cluster-core` installs the foundational layer the planes depend on, such as Kubernetes controllers, operators, Helm charts, and CRDs. `planeProvisioning` also runs on the spoke: once the blueprint is dispatched, `vela-cluster-core` reconciles every plane into the local `Cluster` on top of that foundation and keeps it converged. `healthValidation` gates readiness with acceptance and smoke checks; the hub reads the verdict by probing the spoke on demand.

```yaml
# Hub: the SpokeCluster dispatches the blueprint. It does not carry the spoke-reconciled phases.
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: prod-us-east-1-a
  namespace: vela-system
  labels:
    region: us-east-1
    environment: production
spec:
  mode: provision
  provision:
    deletionPolicy: delete
  credential:
    type: credentialProvider
    credentialProvider:
      name: aws
      config:
        clusterName: $(context.planes.cluster.clusterName)
        region: us-east-1

  # The hub runs its Provision planes. Its Deploy planes are dispatched to the
  # spoke, which reconciles them locally.
  blueprintRef:
    name: production-eks
---
# Spoke: vela-cluster-core reconciles these phases locally from the dispatched
# blueprint. The hub reads their status by pull; it is never pushed up.
apiVersion: core.oam.dev/v1beta1
kind: Cluster
metadata:
  name: prod-us-east-1-a
  namespace: vela-system
spec:
  clusterInit: # foundational layer the planes depend on
    blueprintRef:
      name: cluster-foundation # CNI, base controllers/operators, Helm runtime, CRDs
  planeProvisioning: # the cluster planes, on top of clusterInit
    blueprintRef:
      name: production-eks # Cilium, cert-manager, monitoring
  healthValidation: # acceptance and smoke checks; verdict read by the hub via pull
    blueprintRef:
      name: cluster-validation
```

**Lifecycle Phases:**

```
clusterInit  (Spoke)
  - vela-cluster-core installs the foundational layer the planes depend on:
    Kubernetes controllers, operators, Helm charts, and base CRDs.
  - Runs on the spoke and is reconciled locally, like planeProvisioning.
  - Must converge before planeProvisioning, which builds on this foundation.

planeProvisioning  (Spoke)
  - The hub dispatches the Deploy planes of blueprintRef to the spoke.
  - vela-cluster-core reconciles every plane into the local Cluster and keeps
    it converged. Reads what the blueprint requires as $(context.requires...).

healthValidation  (Spoke; hub reads the verdict by pull)
  - vela-cluster-core runs acceptance apps, smoke tests, and readiness checks on
    the spoke; the hub reads the health verdict on demand and never receives a push.

For mode: adopt / connect
  - clusterInit and blueprintRef are dispatched for the spoke to reconcile.
  - healthValidation runs after the spoke converges.
  - Connectivity is available from the start (credentials provided).
```

**Deletion Order:**

When a SpokeCluster is deleted, phases are cleaned up in reverse order:

1. **healthValidation** resources removed.
2. **planeProvisioning** resources cleaned up on the spoke.
3. **clusterInit** foundational resources removed from the spoke.
4. In `provision` mode, the Provision planes, and the real cluster with them unless [`provision.deletionPolicy`](#deleting-a-cluster-that-was-provisioned) is `orphan`.

What it shared with other clusters is left alone: it is a `SharedInfrastructure`, deleted by itself.

#### ClusterProviderDefinition

> **Open question: is this CRD needed?** A cluster is made by [planes](#mode-1-provision---create-new-cluster), whose components are ordinary `ComponentDefinition`s, and it is reached through a credential provider registered with cluster-gateway. Between them they cover what this kind was for.

To support multiple cloud providers, we introduce `ClusterProviderDefinition`:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterProviderDefinition
metadata:
  name: aws-eks
  namespace: vela-system
spec:
  description: "Provision EKS clusters on AWS"

  # Provider type
  provider: aws

  # What credentials are required
  credentials:
    required:
      - name: accessKeyId
        description: "AWS Access Key ID"
      - name: secretAccessKey
        description: "AWS Secret Access Key"
    optional:
      - name: sessionToken
        description: "AWS Session Token (for temporary credentials)"
      - name: roleArn
        description: "IAM Role ARN to assume"

  # Provisioning schematic
  schematic:
    # Option 1: Use Crossplane
    crossplane:
      compositionRef:
        name: eks-cluster-composition

    # Option 2: Use Terraform (via tf-controller)
    # terraform:
    #   moduleSource: "terraform-aws-modules/eks/aws"
    #   version: "19.0.0"

    # Option 3: Native implementation
    # native:
    #   controllerImage: "kubevela/cluster-provider-aws:v1.0.0"

  # Default values for this provider
  defaults:
    kubernetesVersion: "1.28"
    instanceType: "m5.large"
    minNodes: 3
    maxNodes: 10
    networking:
      vpcCidr: "10.0.0.0/16"
      privateSubnets: true
      publicSubnets: true
      natGateway: single # single, perAz, none

  # Capabilities this provider supports
  capabilities:
    - privateEndpoint
    - publicEndpoint
    - managedNodeGroups
    - fargateProfiles
    - spotInstances
    - gpuNodes
    - armNodes

  # Status mappings
  statusMappings:
    # Map provider-specific status to standard status
    provisioning:
      - CREATING
      - UPDATING
    ready:
      - ACTIVE
    failed:
      - FAILED
      - DELETING

---
# GCP GKE Provider
apiVersion: core.oam.dev/v1beta1
kind: ClusterProviderDefinition
metadata:
  name: gcp-gke
spec:
  provider: gcp
  schematic:
    crossplane:
      compositionRef:
        name: gke-cluster-composition
  defaults:
    kubernetesVersion: "1.28"
    machineType: "e2-standard-4"
    minNodes: 3

---
# Azure AKS Provider
apiVersion: core.oam.dev/v1beta1
kind: ClusterProviderDefinition
metadata:
  name: azure-aks
spec:
  provider: azure
  schematic:
    crossplane:
      compositionRef:
        name: aks-cluster-composition
  defaults:
    kubernetesVersion: "1.28"
    vmSize: "Standard_D4s_v3"
    minNodes: 3

---
# Local development (kind)
apiVersion: core.oam.dev/v1beta1
kind: ClusterProviderDefinition
metadata:
  name: kind
spec:
  provider: kind
  schematic:
    native:
      controllerImage: "kubevela/cluster-provider-kind:v1.0.0"
  defaults:
    kubernetesVersion: "1.28"
    nodes: 1
  capabilities:
    - localDevelopment
```

#### CLI for Cluster Lifecycle

```bash
# ============================================
# PROVISION NEW CLUSTER
# ============================================

# Minimal - just credentials and region
vela cluster create production-us-east-1 \
  --provider aws \
  --credentials aws-platform-creds \
  --region us-east-1 \
  --blueprint production-standard

# With options
vela cluster create production-us-east-1 \
  --provider aws \
  --credentials aws-platform-creds \
  --region us-east-1 \
  --kubernetes-version 1.28 \
  --node-type m5.xlarge \
  --min-nodes 5 \
  --max-nodes 20 \
  --blueprint production-standard

# Watch provisioning progress
vela cluster watch production-us-east-1
Cluster: production-us-east-1
Phase: Provisioning (12m elapsed)

Infrastructure:
  ✓ VPC created (vpc-0123456789)
  ✓ Subnets created (3 AZs)
  ✓ Security groups configured
  ⟳ EKS cluster creating... (est. 8m remaining)
  ○ Node group pending
  ○ Blueprint pending

# ============================================
# ADOPT EXISTING CLUSTER
# ============================================

# Step 1: Discover what's in the cluster
vela cluster adopt legacy-production \
  --kubeconfig ./legacy-kubeconfig \
  --blueprint production-standard \
  --dry-run

Adopting cluster: legacy-production
Mode: Discovery (dry-run)

Cluster Info:
  Provider:    AWS EKS
  Region:      us-east-1
  K8s Version: v1.27.8
  Nodes:       8

Discovered Components:
  ┌────────────────────┬─────────────────┬───────────┬─────────────────────────────┐
  │ COMPONENT          │ VERSION         │ PLANE     │ BLUEPRINT STATUS            │
  ├────────────────────┼─────────────────┼───────────┼─────────────────────────────┤
  │ ingress-nginx      │ 4.7.1           │ networking│ Upgrade available (→4.8.3)  │
  │ aws-cni            │ 1.14.0          │ networking│ ✓ Matches                   │
  │ cert-manager       │ 1.12.0          │ security  │ Upgrade available (→1.13.3) │
  │ prometheus         │ (custom)        │ -         │ ⚠ Non-standard deployment   │
  └────────────────────┴─────────────────┴───────────┴─────────────────────────────┘

Missing from Blueprint:
  - gatekeeper (security plane)
  - loki (observability plane)
  - prometheus-stack (observability plane) - replaces custom prometheus

Recommended Actions:
  1. Upgrade ingress-nginx: 4.7.1 → 4.8.3
  2. Upgrade cert-manager: 1.12.0 → 1.13.3
  3. Install gatekeeper for policy enforcement
  4. Replace custom prometheus with prometheus-stack
  5. Install loki for logging

Proceed with adoption? (y/n):

# Step 2: Actually adopt
vela cluster adopt legacy-production \
  --kubeconfig ./legacy-kubeconfig \
  --blueprint production-standard \
  --reconcile gradual \
  --confirm

# Step 3: Monitor adoption
vela cluster adoption-status legacy-production
Adoption Progress:
  Phase 1: Upgrades (in progress)
    ✓ ingress-nginx upgraded to 4.8.3
    ⟳ cert-manager upgrading... (1.12.0 → 1.13.3)

  Phase 2: Security (pending)
    ○ gatekeeper installation pending

  Phase 3: Observability (pending)
    ○ prometheus migration pending
    ○ loki installation pending

# ============================================
# CONNECT TO EXISTING CLUSTER
# ============================================

vela cluster connect partner-cluster \
  --kubeconfig ./partner-kubeconfig \
  --managed-namespaces "platform-*" \
  --blueprint partner-minimal

# ============================================
# IMPORT FROM TERRAFORM
# ============================================

vela cluster import-terraform production-us-east-1 \
  --state-backend s3 \
  --bucket terraform-state \
  --key clusters/production/terraform.tfstate \
  --blueprint production-standard
```

#### Provisioning Integration Architecture

```
SpokeCluster prod-us-east-1 (hub)
   │
   ├─ 1. waits for what it names in shared, and for the clusters its blueprint requires
   │
   ├─ 2. runs its blueprint's Provision planes, on the hub
   │        └─ their components ──► Crossplane │ Cluster API │ Terraform │ vCluster │ ...
   │                                     └──► EKS │ GKE │ AKS │ a virtual cluster
   │
   ├─ 3. reads their outputs into spec.credential, and connects through cluster-gateway
   │        ├─ kubeconfig:          the Secret that the tool wrote, by its name
   │        └─ credentialProvider:  the cluster's name or address. The provider gets the tokens
   │
   └─ 4. sets up its blueprint's Deploy planes, on the cluster
```

See [Mode 1: Provision](#mode-1-provision---create-new-cluster) for each step.

#### Cluster Decommissioning Workflow

Safe, reversible cluster removal with rollback checkpoints. Decommissioning is a first-class lifecycle operation.

**Phase Progression:**

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                      DECOMMISSIONING PHASES                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│   ACTIVE ──► CORDONED ──► DRAINING ──► SNAPSHOTTED ──► DEPROVISIONED       │
│                 │            │             │                │               │
│                 │            │             │                └─ Infra        │
│                 │            │             │                   deleted      │
│                 │            │             └─ State backed up               │
│                 │            └─ Workloads evicted                           │
│                 └─ New deployments blocked                                  │
│                                                                             │
│   ◄──────────── ROLLBACK POSSIBLE ─────────────►│◄───── NO ROLLBACK ──►    │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

| Phase            | Actions                                                        | Rollback? | Gate                         |
| ---------------- | -------------------------------------------------------------- | --------- | ---------------------------- |
| `Cordoned`       | Block new Applications, mark cluster unhealthy for scheduling  | ✅ Yes    | Automatic or manual approval |
| `Draining`       | Evict workloads respecting PDBs, wait for graceful termination | ✅ Yes    | All pods evicted or timeout  |
| `Snapshotted`    | Create ClusterBlueprint snapshot, backup etcd/state            | ✅ Yes    | Snapshot verified            |
| `Deprovisioning` | Trigger infrastructure deletion via provisioning backend       | ❌ No     | Manual approval required     |
| `Decommissioned` | Remove from fleet inventory, cleanup cross-cluster references  | ❌ No     | Infrastructure deleted       |

**Cluster Decommission Spec:**

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: prod-us-east-1
spec:
  decommission:
    enabled: true
    strategy: graceful # graceful | force | drain-only

    # Drain configuration
    drainTimeout: 1h
    respectPodDisruptionBudgets: true
    deleteLocalData: false # Evict pods with emptyDir

    # Snapshot before destruction
    snapshotBefore: true
    snapshotStorageRef:
      name: cluster-snapshots-bucket

    # Orphaned resource handling
    orphanedResourceCheck:
      enabled: true
      resourceTypes:
        - LoadBalancer
        - PersistentVolume
        - DNSRecord

status:
  decommission:
    phase: Draining
    startedAt: "2024-12-28T10:00:00Z"

    # Rollback checkpoint (can restore to this phase)
    checkpoint: Cordoned
    checkpointCreatedAt: "2024-12-28T10:05:00Z"

    # Drain progress
    drainProgress:
      total: 150
      evicted: 120
      pending: 30
      blocked: 0

    # Blockers preventing progress
    blockers: []
    # Example blockers:
    # - type: PDB
    #   name: budget-service
    #   namespace: production
    #   message: "PDB blocks eviction, minAvailable=3, current=3"
    # - type: RequiredByCluster
    #   cluster: prod-us-west-2
    #   message: "prod-us-west-2 requires persistence >=2.0.0 <3.0.0"

    # Orphaned resource warnings
    orphanedResources:
      - type: LoadBalancer
        name: ingress-nginx
        cloudId: "arn:aws:elasticloadbalancing:..."
        action: "Will be deleted with cluster"
```

**Decommission Strategies:**

| Strategy     | Behavior                                                | Use Case                                   |
| ------------ | ------------------------------------------------------- | ------------------------------------------ |
| `graceful`   | Full phase progression with gates                       | Normal planned decommission                |
| `force`      | Skip drain/snapshot, proceed directly to deprovisioning | Emergency (security breach, cost)          |
| `drain-only` | Cordon and drain but don't delete infrastructure        | Temporary maintenance, cluster replacement |

**Rollback:**

```yaml
# To rollback from Draining to Active:
spec:
  decommission:
    enabled: false # Disabling triggers rollback
    rollbackTo: Active # Or "Cordoned" to stay cordoned
```

**Cross-Cluster Dependency Check:**

A cluster that others [require](#cross-cluster-dependency-handling) is not decommissioned while they do. The refusal names those that require it, and the annotation `cluster.oam.dev/break-requirements: "true"` lets it through.

One with data on it is not either, and that takes an annotation of its own: `cluster.oam.dev/delete-data: "true"`.

**CLI Commands:**

```bash
# Initiate graceful decommission
vela cluster decommission prod-us-east-1 --strategy graceful

# Check decommission status
vela cluster decommission-status prod-us-east-1
Phase: Draining (45m elapsed)
Progress: 120/150 pods evicted
Blockers: None
Checkpoint: Cordoned (rollback available)

# Rollback to active
vela cluster decommission-rollback prod-us-east-1 --to Active

# Force decommission (emergency)
vela cluster decommission prod-us-east-1 --strategy force --confirm
```

**Garbage Collection Policy:**

When a Cluster is deleted, ClusterPlanes and their components must be cleaned up in the correct order to respect dependencies. Within a plane this is KubeVela's garbage collection for Applications, since [a plane runs on the same engine](#clusterplane-workflow-and-deployment-order): what depends on something goes before it, unless the plane has a `garbage-collect` policy of its own. The policy below is for the cluster as a whole.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: prod-us-east-1
spec:
  garbageCollection:
    # Deletion policy
    policy: cascading # cascading | orphan | keep-snapshots
    # cascading      = Delete all planes and components (default)
    # orphan         = Delete Cluster CR but leave planes running
    # keep-snapshots = Delete everything except snapshots/backups

    # Plane deletion order
    planeDeletionOrder: dependency-aware # dependency-aware | parallel
    # dependency-aware = Delete in reverse order of dependsOn (safe, slower)
    # parallel         = Delete all planes simultaneously (fast, risky)

    # Component deletion within planes that have no garbage-collect policy
    componentDeletionOrder: dependency-aware # dependency-aware | parallel

    # Timeout for each plane deletion
    planeGracePeriod: 10m

    # Cloud resource handling
    orphanedCloudResources:
      action: delete # delete | detach | warn-only
      # delete     = Delete cloud resources (LoadBalancers, EBS, etc.)
      # detach     = Remove from KubeVela tracking but leave in cloud
      # warn-only  = Emit events but don't block deletion

      # Resource-specific exemptions
      exemptions:
        - type: PersistentVolume
          action: detach # Keep PVs for data safety
          retentionDays: 30

        - type: Snapshot
          action: keep # Always keep snapshots
          retentionDays: 90

        - type: LoadBalancer
          action: delete # Clean up LBs to avoid cost

    # Finalizer behavior
    finalizers:
      - cluster.oam.dev/plane-cleanup
      - cluster.oam.dev/orphaned-resource-check
```

**Deletion Order Example:**

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         GARBAGE COLLECTION ORDER                            │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  1. VALIDATE DELETION                                                       │
│     ✓ Check that no other cluster requires this one                         │
│                                                                             │
│  2. DELETE PLANES (reverse dependency order)                                │
│     ┌──────────────────────────────────────────────────────────────┐        │
│     │  Plane: observability (no dependencies)                      │        │
│     │    ├─ Component: prometheus (deleted)                        │        │
│     │    └─ Component: loki (deleted)                              │        │
│     └──────────────────────────────────────────────────────────────┘        │
│                              ▼                                              │
│     ┌──────────────────────────────────────────────────────────────┐        │
│     │  Plane: security (nothing depends on it now)                 │        │
│     │    ├─ Component: cert-manager (deleted)                      │        │
│     │    └─ Component: gatekeeper (deleted)                        │        │
│     └──────────────────────────────────────────────────────────────┘        │
│                              ▼                                              │
│     ┌──────────────────────────────────────────────────────────────┐        │
│     │  Plane: networking (last on the cluster)                     │        │
│     │    ├─ Component: aws-load-balancer-controller (deleted)      │        │
│     │    ├─ Component: external-dns (deleted)                      │        │
│     │    └─ Component: cilium (deleted)                            │        │
│     └──────────────────────────────────────────────────────────────┘        │
│                              ▼                                              │
│     ┌──────────────────────────────────────────────────────────────┐        │
│     │  Plane: aws-foundation (made the cluster)                    │        │
│     │    ├─ Component: node-pool-workload (deleted)                │        │
│     │    ├─ Component: node-pool-system (deleted)                  │        │
│     │    ├─ Component: eks-cluster (deleted)                       │        │
│     │    └─ Component: vpc (deleted last)                          │        │
│     └──────────────────────────────────────────────────────────────┘        │
│                                                                             │
│  3. CLEAN UP ORPHANED CLOUD RESOURCES                                       │
│     ✓ Scan for LoadBalancers, EBS volumes, DNS records                      │
│     ✓ Delete according to orphanedCloudResources policy                     │
│                                                                             │
│  4. REMOVE FINALIZERS AND DELETE SPOKECLUSTER CR                            │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

**Clusters Others Require:**

Deleting a `SpokeCluster` that another cluster [requires](#cross-cluster-dependency-handling) is refused at admission, as detaching it from its blueprint is. Where detaching is allowed, everything the planes made stays running on the cluster, and only the hub's records of it go. Deleting its whole namespace is not.

**Shared Infrastructure:**

A [SharedInfrastructure](#shared-infrastructure) can't be deleted while a cluster, a pool or other shared infrastructure names it.

**Everything Else:**

| Resource | Deletion |
| --- | --- |
| `ClusterPlane` | Allowed. Clusters go by its revisions |
| `ClusterBlueprint` | Refused while a cluster follows it |
| `ClusterBlueprintRevision` | Refused while a cluster is on it |

**Orphaned Resource Detection:**

After plane deletion, scan for orphaned cloud resources that weren't properly cleaned up:

```yaml
status:
  garbageCollection:
    phase: CleaningOrphanedResources
    orphanedResources:
      - type: LoadBalancer
        name: a1b2c3d4e5f6.elb.amazonaws.com
        cloudId: "arn:aws:elasticloadbalancing:us-east-1:..."
        action: deleting
        reason: "Created by ingress-nginx, not cleaned up by controller"

      - type: EBSVolume
        cloudId: "vol-0abc123def456"
        action: detached
        reason: "PersistentVolume exemption policy"

      - type: Snapshot
        cloudId: "snap-0xyz789"
        action: kept
        retentionUntil: "2025-03-28T10:00:00Z"
```

**CLI Support:**

```bash
# Check what will be deleted
vela cluster delete prod-us-east-1 --dry-run
Deletion Plan:
  Planes (reverse dependency order):
    1. observability (2 components)
    2. security (2 components)
    3. networking (3 components)
  Provisioning planes, and the real cluster with them:
    4. aws-foundation (4 components)

  Orphaned Resources:
    - 2 LoadBalancers (will be deleted)
    - 5 PersistentVolumes (will be detached, kept for 30d)
    - 1 Snapshot (will be kept for 90d)

# Delete with custom policy
vela cluster delete prod-us-east-1 --gc-policy orphan
Warning: Cluster CR will be deleted but planes will remain running.
         You must clean up cloud resources manually.

# Force delete (skip finalizers - dangerous)
vela cluster delete prod-us-east-1 --force --confirm
```

**Cluster Replacement Pattern (Blue/Green):**

For in-place cluster upgrades, use decommissioning with a replacement cluster:

```yaml
# Step 1: Create replacement cluster with same blueprint
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: prod-us-east-1-v2
spec:
  blueprintRef:
    name: production-standard
  # ... same config as original
```

Once the new cluster is healthy and its Applications have moved, decommission the original. A [ClusterPool](#6-clusterpool) does this for its members, one at a time.

---

### Definition Types

#### Definition Scope Model

> **Changed: a field and an admission check.** Where a definition may be used is a field of its spec, not a label and an annotation: `application`, `cluster` or `both`. An Application that uses a `cluster` definition is refused at admission, and a `ClusterPlane` that uses an `application` one is not published. The label and annotation described below are replaced by it.
>
> **Proposed default: `both`.** Planes use the definitions KubeVela already ships, such as `helmchart` and `k8s-objects`, and nothing written before the field stops working.
>
> **Open: the field's name.** `PolicyDefinition.spec.scope` exists already and means something else (`Application`: the policy transforms the Application), so the new field needs a name that is free on all four kinds.

The existing KubeVela definition CRDs are extended with a **scope annotation** to distinguish infrastructure definitions from application definitions. The definition system remains a single, unified type system — the scope annotation partitions it by usage context.

**Label and Annotation:** `definition.oam.dev/scope`

| Value         | Meaning                                                                                   |
| ------------- | ----------------------------------------------------------------------------------------- |
| `application` | (Default, implied if absent) Used by the Application controller for app-level composition |
| `cluster`     | Used by the ClusterPlane controller for infrastructure-level composition                  |
| `both`        | Available to both Application and ClusterPlane controllers                                |

The value is set as both a **label** (for efficient list/watch filtering via `labelSelector`) and an **annotation** (for human-readable display via `kubectl describe`):

```yaml
metadata:
  labels:
    definition.oam.dev/scope: cluster
  annotations:
    definition.oam.dev/scope: cluster
    definition.oam.dev/description: "Deploy a Helm chart as a ClusterPlane component"
```

**Why reuse existing definition CRDs:**

1. **Same rendering engine.** Infrastructure definitions use the same `spec.schematic.cue.template` and `spec.workload` fields as application definitions. The CUE evaluator, parameter schema generation, and `defkit` SDK all work unchanged.
2. **Existing tooling works.** `vela def list`, `vela def get`, `DefinitionRevision` tracking, and the `defkit` Go SDK all work without modification. A new CRD would require duplicating all of this.
3. **Consistent with existing conventions.** KubeVela already treats definitions in `vela-system` as globally available via the two-level namespace lookup (`GetDefinition()` in `pkg/oam/util/helper.go`). Infrastructure definitions follow this same pattern.
4. **Naming convention prevents collisions.** Infrastructure definitions use distinct names (e.g., `helm-release` for Flux HelmRelease rendering vs. the app-level `helm` for inline Helm chart rendering). The scope annotation adds a second layer of safety.

**App-specific fields on TraitDefinition:**

`TraitDefinitionSpec` includes fields that are application-specific (`RevisionEnabled`, `WorkloadRefPath`, `PodDisruptive`, `ManageWorkload`, `ControlPlaneOnly`, `Stage`). For `scope: cluster` traits:

- These fields are **ignored** by the ClusterPlane controller.
- A **validation webhook** rejects `scope: cluster` TraitDefinitions that set `PodDisruptive`, `ManageWorkload`, `ControlPlaneOnly`, or `Stage` to non-zero values, preventing confusion.
- `AppliesToWorkloads` and `ConflictsWith` remain meaningful and are respected by the ClusterPlane controller.

#### Definition Resolution for ClusterPlane

The existing `GetDefinition()` function resolves definitions with a two-level namespace fallback (application namespace → `vela-system`). This is **unchanged** for the Application controller.

The ClusterPlane controller uses a new helper, `GetInfraDefinition()`, which:

1. Searches **only** in `vela-system` (infrastructure definitions are always global).
2. Filters by label `definition.oam.dev/scope` matching `cluster` or `both`.
3. Returns an error if the definition exists but has `scope: application` (explicit rejection, not a silent miss).

```go
// GetInfraDefinition retrieves a definition scoped for cluster infrastructure.
// It only looks in vela-system and requires scope=cluster or scope=both.
func GetInfraDefinition(ctx context.Context, cli client.Reader, definition client.Object, definitionName string) error {
    if err := cli.Get(ctx, types.NamespacedName{
        Name:      definitionName,
        Namespace: oam.SystemDefinitionNamespace,
    }, definition); err != nil {
        return err
    }
    scope := definition.GetLabels()["definition.oam.dev/scope"]
    if scope != "cluster" && scope != "both" {
        return fmt.Errorf("definition %q exists but has scope=%q, not usable for ClusterPlane", definitionName, scope)
    }
    return nil
}
```

**DefinitionRevision:** The existing `DefinitionRevision` CRD (namespaced, in `vela-system`) is reused without changes. Revisions of `scope: cluster` definitions are tracked identically to application definitions.

The following subsections show the built-in infrastructure definitions that ship with the `cluster-infrastructure` addon:

#### Infrastructure ComponentDefinition

Defines component types available in ClusterPlanes. Uses the existing `ComponentDefinition` CRD with `scope: cluster`.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ComponentDefinition
metadata:
  name: helm-release
  namespace: vela-system
  labels:
    definition.oam.dev/scope: cluster
  annotations:
    definition.oam.dev/scope: cluster
    definition.oam.dev/description: "Deploy a Helm chart as a ClusterPlane component"
spec:
  workload:
    type: autodetect # The Helm chart determines the workload type

  schematic:
    cue:
      template: |
        import "encoding/yaml"

        output: {
          apiVersion: "helm.toolkit.fluxcd.io/v2beta1"
          kind: "HelmRelease"
          metadata: {
            name: context.name
            namespace: parameter.namespace
          }
          spec: {
            interval: parameter.interval
            chart: {
              spec: {
                chart: parameter.chart
                version: parameter.version
                sourceRef: {
                  kind: "HelmRepository"
                  name: context.name + "-repo"
                }
              }
            }
            if parameter.values != _|_ {
              values: parameter.values
            }
          }
        }

        outputs: {
          "helm-repo": {
            apiVersion: "source.toolkit.fluxcd.io/v1beta2"
            kind: "HelmRepository"
            metadata: {
              name: context.name + "-repo"
              namespace: parameter.namespace
            }
            spec: {
              interval: "1h"
              url: parameter.repo
            }
          }
        }

        parameter: {
          chart: string
          repo: string
          version: string
          namespace: *"default" | string
          interval: *"5m" | string
          values?: {...}
        }
```

#### Infrastructure TraitDefinition

Defines traits that can be applied to ClusterPlane components. Uses the existing `TraitDefinition` CRD with `scope: cluster`.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: TraitDefinition
metadata:
  name: resource-quota
  namespace: vela-system
  labels:
    definition.oam.dev/scope: cluster
  annotations:
    definition.oam.dev/scope: cluster
    definition.oam.dev/description: "Apply resource quotas to plane component namespace"
spec:
  appliesToWorkloads:
    - helm-release
    - kustomization

  schematic:
    cue:
      template: |
        outputs: {
          "resource-quota": {
            apiVersion: "v1"
            kind: "ResourceQuota"
            metadata: {
              name: context.name + "-quota"
              namespace: context.output.metadata.namespace
            }
            spec: {
              hard: {
                if parameter.cpu != _|_ {
                  "requests.cpu": parameter.cpu
                  "limits.cpu": parameter.cpu
                }
                if parameter.memory != _|_ {
                  "requests.memory": parameter.memory
                  "limits.memory": parameter.memory
                }
                if parameter.pods != _|_ {
                  pods: parameter.pods
                }
              }
            }
          }
        }

        parameter: {
          cpu?: string
          memory?: string
          pods?: string
        }
```

#### Infrastructure PolicyDefinition

Defines policies applicable at the plane or blueprint level. Uses the existing `PolicyDefinition` CRD with `scope: cluster`.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: PolicyDefinition
metadata:
  name: apply-order
  namespace: vela-system
  labels:
    definition.oam.dev/scope: cluster
  annotations:
    definition.oam.dev/scope: cluster
    definition.oam.dev/description: "Define component apply order within a plane"
spec:
  schematic:
    cue:
      template: |
        // This policy is processed by the plane controller
        // to determine component ordering

        #ApplyOrderPolicy: {
          rules: [...{
            component: string
            dependsOn: [...string]
          }]
        }

        output: #ApplyOrderPolicy & {
          rules: parameter.rules
        }

        parameter: {
          rules: [...{
            component: string
            dependsOn: [...string]
          }]
        }
```

#### Infrastructure WorkflowStepDefinition

Defines workflow steps for cluster/plane operations. Uses the existing `WorkflowStepDefinition` CRD with `scope: cluster`.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: WorkflowStepDefinition
metadata:
  name: apply-plane
  namespace: vela-system
  labels:
    definition.oam.dev/scope: cluster
  annotations:
    definition.oam.dev/scope: cluster
    definition.oam.dev/description: "Apply a ClusterPlane to target clusters"
spec:
  schematic:
    cue:
      template: |
        import "vela/op"

        // Get plane reference
        plane: op.#Read & {
          value: {
            apiVersion: "core.oam.dev/v1beta1"
            kind: "ClusterPlane"
            metadata: {
              name: parameter.plane
              namespace: "vela-system"
            }
          }
        }

        // Apply to each target cluster
        apply: op.#Steps & {
          for cluster in context.clusters {
            "apply-\(cluster.name)": op.#Apply & {
              cluster: cluster.name
              value: plane.value
            }
          }
        }

        // Wait for health
        wait: op.#ConditionalWait & {
          continue: apply.status.healthy == true
        }

        parameter: {
          plane: string
          timeout?: string
        }
```

---

### Workflow and Rollout

#### Plane Deployment Workflow

The workflow engine is extended to support plane-level operations:

```yaml
workflow:
  steps:
    # Deploy a plane
    - name: deploy-networking
      type: apply-plane
      properties:
        plane: networking
        waitForHealthy: true
        timeout: "10m"

    # Validate deployment
    - name: validate-networking
      type: validate-plane
      properties:
        plane: networking
        checks:
          - type: pods-ready
            namespace: ingress-nginx
          - type: service-available
            service: ingress-nginx-controller
            namespace: ingress-nginx

    # Conditional step
    - name: deploy-istio
      type: apply-plane
      if: context.blueprint.features.serviceMesh == true
      properties:
        plane: service-mesh

    # Human approval for production
    - name: production-approval
      type: suspend
      if: context.clusters[0].labels.environment == "production"
      properties:
        message: "Approve deployment to production clusters"
        approvers:
          - platform-leads

    # Parallel deployment to remaining planes
    - name: deploy-remaining
      type: step-group
      subSteps:
        - name: observability
          type: apply-plane
          properties:
            plane: observability
        - name: security
          type: apply-plane
          properties:
            plane: security
```

#### Rollout State Machine

```mermaid
stateDiagram-v2
    [*] --> Pending
    Pending --> Progressing: its clusters are free
    Pending --> Failed: it cannot start
    Progressing --> Paused: paused, or a step is suspended
    Paused --> Progressing: resumed
    Progressing --> Succeeded: steps done
    Progressing --> RolledBack: all it moved is back
    Progressing --> Failed: a step failed, or it was ended
    Succeeded --> RollingBack: its parent undoes it
    Failed --> RollingBack: its parent undoes it
    RollingBack --> RolledBack
    RollingBack --> Failed: not all could be put back
```

| Phase | Meaning |
| --- | --- |
| `Pending` | Waits for a cluster another rollout has or is to have first, or for a blueprint, strategy or step type that is not there yet |
| `RolledBack` | Everything it moved is back on what it was on |
| `Failed` | It did not get there, and something it moved is still moved |
| `RollingBack` | It was over, and the rollout that started it is undoing it |

Somebody may pause it, resume it or end it. Ending it leaves each cluster on the revision it is on; to go back, roll out the earlier revision.

---

### Multi-Tenancy and Team Ownership

#### Ownership Model

```yaml
# Networking team's plane
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: networking
  namespace: platform-networking # Team's namespace
  labels:
    plane.oam.dev/owner: networking-team
    plane.oam.dev/category: networking
  annotations:
    plane.oam.dev/contact: "networking@example.com"
    plane.oam.dev/oncall: "https://pagerduty.com/networking"
spec:
  # Only networking team can modify this plane
  # Enforced via RBAC on the namespace
```

#### RBAC Configuration

```yaml
# Role for plane owners
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: plane-owner
  namespace: platform-networking
rules:
  - apiGroups: ["core.oam.dev"]
    resources: ["clusterplanes"]
    verbs: ["*"]
  - apiGroups: ["core.oam.dev"]
    resources: ["componentdefinitions", "traitdefinitions"] # scope: cluster definitions in vela-system
    verbs: ["get", "list", "watch"]

---
# Role for blueprint composers (SRE/Platform leads)
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: blueprint-composer
rules:
  - apiGroups: ["core.oam.dev"]
    resources: ["clusterblueprints", "clusterrollouts"]
    verbs: ["*"]
  - apiGroups: ["core.oam.dev"]
    resources: ["clusterplanes"]
    verbs: ["get", "list", "watch"] # Can reference but not modify
```

---

#### Who May Do What

Everything is RBAC on the kinds above. KEP-2.37 has three roles for it, to be bound or assumed for a while:

| Role | May |
| --- | --- |
| `vela-clusters-viewer` | Read clusters, planes, blueprints, pools, rollouts, strategies and shared infrastructure |
| `vela-clusters-operator` | That, start and answer rollouts, and run Operations on clusters |
| `vela-clusters-admin` | Change all of them. As strong as KubeVela itself, since what a plane has is applied with KubeVela's access |

| Action | What is asked |
| --- | --- |
| Move a cluster in a rollout | `update` on the `SpokeCluster`, or `operate` on the cluster, asked for each cluster as its turn comes |
| Approve, pause or end a rollout | `clusterrollouts/status`, held by a webhook to the request alone |
| Approve, restart or end a plane's workflow | `spokeclusters/status` or `sharedinfrastructures/status`, held in the same way |
| Publish a version | In VelaUX `cluster:publish`, apart from `cluster:update` |
| Shrink a pool, or apply a changed template | In VelaUX `cluster:delete`, since clusters go |
| Let data go | Leave to delete clusters |

#### Platform People's Access on Clusters

> **Status:** built and proved on k3d. It is part of KEP-2.37.

Somebody on the platform team has access on the hub. What they have on each cluster is a list of rules on the hub, a Config in `vela-system` that only hub admins write:

```mermaid
flowchart LR
    R["Config of rules,<br/>on the hub"] --> C["Controller"]
    C -->|"always: view"| S1["Cluster eu-prod-1"]
    C -->|"always: view"| S2["Cluster us-prod-1"]
    P(["Platform engineer"]) -->|"assumes clusters-full,<br/>with a reason and an approval"| T["Session, 1h at most"]
    T --> C
    C -->|"for the session:<br/>cluster-admin"| S1
```

- **By default** platform admins read on every cluster, and have full access only in a role they assume.
- **A cluster that joins** gets its rules at once, by whatever way it joined. `PlatformAccessReady` on the `SpokeCluster` says when.
- **A cluster that is detached** has them taken off first, before the credential goes. One that can't be reached doesn't hold that up.
- **An Operation run as its invoker** has what that person has, so one that changes a cluster is started from a session.

---

### Health Checking and Observability

> **Health works as it does for an Application.** A plane's components use ordinary definitions, and a component is healthy when its definition's `healthPolicy` says so. A plane is healthy when its components are, and a cluster when its planes are. There is no second health engine.
>
> **Deferred, and questioned:** `ObservabilityProviderDefinition`, `ObservabilityProvider`, health scores and weighted aggregation. A metric that has to hold before a rollout goes on is a workflow step of that rollout.

A critical requirement is understanding the health of clusters at multiple levels, from the overall cluster down to individual resources. Health is local truth on the spoke `Cluster`, aggregated there by `vela-cluster-core`; the hub reads it on demand (pull) and records a snapshot on `SpokeCluster.status.health`, so the spoke never pushes health to the hub. The health model must support:

1. **Hierarchical health aggregation** - the spoke `Cluster` rolls health up from planes, planes from components, components from resources
2. **Pluggable observability providers** - Support Prometheus, Datadog, New Relic, Dynatrace, CloudWatch, and custom providers
3. **Drill-down capability** - Quickly isolate issues by navigating the health hierarchy
4. **Multiple health dimensions** - Availability, performance, saturation, errors

#### Health Hierarchy

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           HEALTH HIERARCHY                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  CLUSTER LEVEL                                                              │
│  ─────────────                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Cluster: production-us-east-1                                       │    │
│  │ Health: Degraded (1 of 3 planes unhealthy)                          │    │
│  │                                                                     │    │
│  │ Aggregated from:                                                    │    │
│  │   ✓ networking: Healthy                                             │    │
│  │   ✗ security: Degraded (cert-manager unhealthy)                     │    │
│  │   ✓ observability: Healthy                                          │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│           │                                                                 │
│           ▼                                                                 │
│  PLANE LEVEL (drill down into security plane)                               │
│  ───────────                                                                │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Plane: security                                                     │    │
│  │ Health: Degraded (1 of 3 components unhealthy)                      │    │
│  │                                                                     │    │
│  │ Aggregated from:                                                    │    │
│  │   ✓ gatekeeper: Healthy                                             │    │
│  │   ✗ cert-manager: Unhealthy (certificate renewal failing)           │    │
│  │   ✓ external-secrets: Healthy                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│           │                                                                 │
│           ▼                                                                 │
│  COMPONENT LEVEL (drill down into cert-manager)                             │
│  ───────────────                                                            │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Component: cert-manager                                             │    │
│  │ Health: Unhealthy                                                   │    │
│  │                                                                     │    │
│  │ Health Checks:                                                      │    │
│  │   ✓ Deployment ready: 3/3 replicas                                  │    │
│  │   ✓ Pod health: All pods running                                    │    │
│  │   ✗ Functional: Certificate renewal error rate > 5%                 │    │
│  │   ✗ SLO: ACME challenge success rate < 99%                          │    │
│  │                                                                     │    │
│  │ Resources:                                                          │    │
│  │   ✓ Deployment/cert-manager: 3/3 ready                              │    │
│  │   ✓ Deployment/cert-manager-webhook: 1/1 ready                      │    │
│  │   ✓ Deployment/cert-manager-cainjector: 1/1 ready                   │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

#### ObservabilityProviderDefinition

To support multiple observability backends, we introduce `ObservabilityProviderDefinition`. Each definition specifies connection schema, query templates, and built-in metrics.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ObservabilityProviderDefinition
metadata:
  name: prometheus
  namespace: vela-system
spec:
  type: prometheus
  connectionSpec:
    properties:
      endpoint: { type: string, required: true }
      auth:
        {
          type: object,
          properties:
            {
              type: { enum: [none, basic, bearer] },
              secretRef: { type: object },
            },
        }
  queryTemplate: |
    query: { type: "instant" | "range", promql: string }
  builtinMetrics:
    - name: error-rate
      query: 'sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) * 100'
```

Additional providers (Datadog, New Relic, CloudWatch, custom-webhook) follow the same pattern with provider-specific query languages.

#### ObservabilityProvider Instance

Create instances of providers with connection details:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ObservabilityProvider
metadata:
  name: central-prometheus
  namespace: vela-system
spec:
  # Reference to provider definition
  definitionRef:
    name: prometheus

  # Connection configuration
  connection:
    endpoint: "http://prometheus.monitoring.svc:9090"
    auth:
      type: none

  # Health check for the provider itself
  healthCheck:
    interval: "30s"
    timeout: "10s"

---
apiVersion: core.oam.dev/v1beta1
kind: ObservabilityProvider
metadata:
  name: datadog-prod
  namespace: vela-system
spec:
  definitionRef:
    name: datadog

  connection:
    site: "datadoghq.com"
    apiKeyRef:
      name: datadog-credentials
      key: api-key
    appKeyRef:
      name: datadog-credentials
      key: app-key

---
apiVersion: core.oam.dev/v1beta1
kind: ObservabilityProvider
metadata:
  name: newrelic-prod
  namespace: vela-system
spec:
  definitionRef:
    name: newrelic

  connection:
    accountId: "1234567"
    region: "US"
    apiKeyRef:
      name: newrelic-credentials
      key: api-key
```

#### Health Check Configuration in ClusterPlane

Each `ClusterPlane` can define health checks using any registered observability provider:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: networking
spec:
  components:
    - name: ingress-nginx
      type: helm-release
      properties:
        chart: ingress-nginx
        version: "4.8.3"

      # Component-level health checks
      healthChecks:
        # Kubernetes resource health (built-in)
        - name: deployment-ready
          type: kubernetes
          kubernetes:
            # Check deployment readiness
            resourceRef:
              apiVersion: apps/v1
              kind: Deployment
              name: ingress-nginx-controller
              namespace: ingress-nginx
            condition:
              type: Available
              status: "True"

        # Prometheus-based SLO check
        - name: error-rate-slo
          type: metrics
          metrics:
            providerRef:
              name: central-prometheus
            query: |
              sum(rate(nginx_ingress_controller_requests{status=~"5.."}[5m]))
              / sum(rate(nginx_ingress_controller_requests[5m])) * 100
            threshold:
              operator: "<"
              value: 1 # Error rate < 1%
            for: "5m" # Must be true for 5 minutes

        # Datadog APM check (alternative provider)
        - name: latency-slo
          type: metrics
          metrics:
            providerRef:
              name: datadog-prod
            query: "p99:nginx.http.request.duration{service:ingress-nginx}"
            threshold:
              operator: "<"
              value: 0.5 # p99 < 500ms

        # HTTP endpoint health check
        - name: healthz-endpoint
          type: http
          http:
            url: "http://ingress-nginx-controller.ingress-nginx.svc/healthz"
            method: GET
            expectedStatus: 200
            timeout: "5s"
            interval: "30s"

        # Custom CUE-based health policy (KubeVela native)
        - name: custom-policy
          type: cue
          cue:
            healthPolicy: |
              deployment: context.outputs.deployment
              isHealth: deployment.status.readyReplicas >= deployment.spec.replicas

  # Plane-level health configuration
  health:
    # How to aggregate component health
    aggregation:
      # Plane is healthy if all components healthy
      strategy: all # all, any, majority, weighted

      # Or use weighted scoring
      # strategy: weighted
      # weights:
      #   ingress-nginx: 50
      #   cilium: 30
      #   external-dns: 20
      # threshold: 80  # Healthy if score >= 80%

    # Grace period before marking unhealthy
    gracePeriod: "2m"

    # How often to evaluate health
    checkInterval: "30s"
```

#### Health Status on the spoke Cluster CRD

The spoke `Cluster` status is the local source of truth for health at all levels. The hub reads it on demand and mirrors a summary onto `SpokeCluster.status.health`; the example below is the spoke-side `Cluster`:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Cluster
metadata:
  name: production-us-east-1
status:
  # Top-level health summary
  health:
    status: Degraded # Healthy, Degraded, Unhealthy, Unknown, Progressing
    reason: "PlaneUnhealthy"
    message: "1 of 3 planes is unhealthy: security"
    lastCheckTime: "2024-12-24T10:00:00Z"

    # Aggregated scores (if using weighted)
    score: 85

    # Quick summary
    summary:
      planesHealthy: 2
      planesTotal: 3
      componentsHealthy: 7
      componentsTotal: 8

    # SLO status
    sloStatus:
      withinBudget: true
      errorBudgetRemaining: "45%"

  # Per-plane health (drill-down level 1)
  planes:
    - name: networking
      health:
        status: Healthy
        score: 100
        lastCheckTime: "2024-12-24T10:00:00Z"
      components:
        - name: ingress-nginx
          health:
            status: Healthy
            checks:
              - name: deployment-ready
                status: Passing
                message: "3/3 replicas ready"
              - name: error-rate-slo
                status: Passing
                value: 0.2
                threshold: "< 1%"
              - name: latency-slo
                status: Passing
                value: 0.12
                threshold: "< 0.5s"
        - name: cilium
          health:
            status: Healthy
            checks:
              - name: daemonset-ready
                status: Passing
                message: "12/12 nodes ready"

    - name: security
      health:
        status: Degraded
        reason: "ComponentUnhealthy"
        message: "cert-manager failing health checks"
        score: 66
      components:
        - name: gatekeeper
          health:
            status: Healthy
        - name: cert-manager
          health:
            status: Unhealthy
            reason: "HealthCheckFailed"
            message: "Certificate renewal error rate exceeds threshold"
            checks:
              - name: deployment-ready
                status: Passing
                message: "3/3 replicas ready"
              - name: certificate-renewal-rate
                status: Failing
                value: 8.5
                threshold: "< 5%"
                message: "ACME challenge failures detected"
                since: "2024-12-24T09:45:00Z"
        - name: external-secrets
          health:
            status: Healthy

    - name: observability
      health:
        status: Healthy
        score: 100
      components:
        - name: prometheus-stack
          health:
            status: Healthy
        - name: loki
          health:
            status: Healthy

  # Health history for trend analysis
  healthHistory:
    - timestamp: "2024-12-24T10:00:00Z"
      status: Degraded
      score: 85
    - timestamp: "2024-12-24T09:55:00Z"
      status: Degraded
      score: 85
    - timestamp: "2024-12-24T09:50:00Z"
      status: Healthy
      score: 100
    # ... last 24 hours

  # Active health alerts
  alerts:
    - name: cert-manager-renewal-failing
      severity: warning
      component: security/cert-manager
      message: "Certificate renewal error rate > 5%"
      since: "2024-12-24T09:45:00Z"
      runbook: "https://runbooks.example.com/cert-manager-renewal"
```

#### CLI for Health Inspection

```bash
# ============================================
# CLUSTER HEALTH OVERVIEW
# ============================================

$ vela cluster health production-us-east-1

Cluster: production-us-east-1
Status: Degraded
Score: 85/100

Planes:
  ┌────────────────┬──────────┬───────┬────────────────────────────────┐
  │ PLANE          │ STATUS   │ SCORE │ MESSAGE                        │
  ├────────────────┼──────────┼───────┼────────────────────────────────┤
  │ networking     │ Healthy  │ 100   │ All components healthy         │
  │ security       │ Degraded │ 66    │ cert-manager unhealthy         │
  │ observability  │ Healthy  │ 100   │ All components healthy         │
  └────────────────┴──────────┴───────┴────────────────────────────────┘

Active Alerts:
  ⚠ cert-manager-renewal-failing (warning) - since 15m ago
    Certificate renewal error rate > 5%

Use 'vela cluster health production-us-east-1 --plane security' to drill down

# ============================================
# DRILL DOWN INTO PLANE
# ============================================

$ vela cluster health production-us-east-1 --plane security

Plane: security
Status: Degraded (1 of 3 components unhealthy)

Components:
  ┌─────────────────┬────────────┬─────────────────────────────────────────┐
  │ COMPONENT       │ STATUS     │ HEALTH CHECKS                           │
  ├─────────────────┼────────────┼─────────────────────────────────────────┤
  │ gatekeeper      │ ✓ Healthy  │ deployment-ready: ✓                     │
  │                 │            │ policy-violations: ✓ (< 10)             │
  ├─────────────────┼────────────┼─────────────────────────────────────────┤
  │ cert-manager    │ ✗ Unhealthy│ deployment-ready: ✓ (3/3)               │
  │                 │            │ certificate-renewal: ✗ (8.5% > 5%)      │
  │                 │            │ acme-success-rate: ✗ (91% < 99%)        │
  ├─────────────────┼────────────┼─────────────────────────────────────────┤
  │ external-secrets│ ✓ Healthy  │ deployment-ready: ✓                     │
  │                 │            │ sync-success-rate: ✓ (99.9%)            │
  └─────────────────┴────────────┴─────────────────────────────────────────┘

Use 'vela cluster health production-us-east-1 --component security/cert-manager' for details

# ============================================
# DRILL DOWN INTO COMPONENT
# ============================================

$ vela cluster health production-us-east-1 --component security/cert-manager

Component: cert-manager
Plane: security
Status: Unhealthy
Since: 2024-12-24T09:45:00Z (15 minutes ago)

Health Checks:
  ┌──────────────────────┬────────┬──────────┬───────────┬─────────────────────┐
  │ CHECK                │ STATUS │ VALUE    │ THRESHOLD │ PROVIDER            │
  ├──────────────────────┼────────┼──────────┼───────────┼─────────────────────┤
  │ deployment-ready     │ ✓ Pass │ 3/3      │ all ready │ kubernetes          │
  │ webhook-ready        │ ✓ Pass │ 1/1      │ all ready │ kubernetes          │
  │ certificate-renewal  │ ✗ Fail │ 8.5%     │ < 5%      │ prometheus          │
  │ acme-success-rate    │ ✗ Fail │ 91%      │ > 99%     │ prometheus          │
  │ memory-usage         │ ✓ Pass │ 256Mi    │ < 512Mi   │ prometheus          │
  └──────────────────────┴────────┴──────────┴───────────┴─────────────────────┘

Resources:
  Deployment/cert-manager: 3/3 ready
  Deployment/cert-manager-webhook: 1/1 ready
  Deployment/cert-manager-cainjector: 1/1 ready

Recent Events:
  09:45:00  Warning  CertificateRenewalFailed  Failed to renew certificate: ACME challenge failed
  09:47:00  Warning  ACMEChallengeFailed       DNS-01 challenge: timeout waiting for DNS propagation
  09:50:00  Warning  CertificateRenewalFailed  Failed to renew certificate: ACME challenge failed

Suggested Actions:
  1. Check DNS provider connectivity
  2. Verify ACME account credentials
  3. Review cert-manager logs: kubectl logs -n cert-manager deploy/cert-manager

Runbook: https://runbooks.example.com/cert-manager-renewal

# ============================================
# FLEET-WIDE HEALTH VIEW
# ============================================

$ vela cluster health --all

Fleet Health Summary
Total Clusters: 18

  ┌──────────────────────────┬──────────┬───────┬─────────────────────────────┐
  │ CLUSTER                  │ STATUS   │ SCORE │ ISSUES                      │
  ├──────────────────────────┼──────────┼───────┼─────────────────────────────┤
  │ production-us-east-1     │ Degraded │ 85    │ security/cert-manager       │
  │ production-us-west-2     │ Healthy  │ 100   │ -                           │
  │ production-eu-west-1     │ Healthy  │ 100   │ -                           │
  │ staging-us-east-1        │ Healthy  │ 100   │ -                           │
  │ canary-us-east-1         │ Degraded │ 90    │ networking/ingress-nginx    │
  │ ...                      │          │       │                             │
  └──────────────────────────┴──────────┴───────┴─────────────────────────────┘

By Status:
  Healthy:    15 clusters
  Degraded:   2 clusters
  Unhealthy:  0 clusters
  Unknown:    1 cluster

Common Issues:
  1. security/cert-manager (2 clusters) - Certificate renewal failures
  2. networking/ingress-nginx (1 cluster) - High latency

# ============================================
# HEALTH USING SPECIFIC PROVIDER
# ============================================

$ vela cluster health production-us-east-1 --provider datadog-prod

Using Datadog provider: datadog-prod

Cluster: production-us-east-1
APM Health:
  Services:     12 monitored
  Error Rate:   0.3%
  Latency p99:  145ms
  Throughput:   1,250 req/s

Traces with Errors (last 15m):
  - POST /api/certificates/renew - 23 errors
  - GET /api/secrets - 2 errors

Dashboards:
  - https://app.datadoghq.com/dashboard/abc123
```

#### Health-Based Rollout Integration

`roll-clusters` waits for each cluster to be healthy, as `SpokeCluster.status.health` has it, and with `healthyFor` to stay so. A metric that has to hold before a rollout goes on is a step between two of them:

```yaml
- name: canary
  type: roll-clusters
  properties: { matchLabels: { tier: canary }, healthyFor: 10m }
- name: error-rate
  type: check-metrics
  properties:
    query: sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))
    metricEndpoint: http://prometheus-server.o11y-system.svc:9090
    condition: "< 0.01"
    duration: 5m
- name: rest
  type: roll-clusters
```

---

### Drift Detection and Remediation

Drift detection is a critical capability for managing fleet-wide cluster infrastructure. It ensures clusters remain consistent with their assigned blueprints and enables proactive identification of configuration variance.

#### Drift Detection CLI

The `vela cluster drift` command provides comprehensive drift detection:

```bash
# Check drift against assigned blueprint
$ vela cluster drift production-us-east-1

# Output shows current state vs expected state from blueprint
Cluster: production-us-east-1
Blueprint: production-standard-v2.3.0
Status: No Drift Detected ✓
```

#### What-If Blueprint Comparison

The `--blueprint` flag supports **what-if analysis**, comparing a cluster against any blueprint, not just its assigned one:

- **Upgrade planning**: See what would change if you moved a cluster to a new blueprint version
- **Standardization analysis**: Compare a non-standard cluster against the standard blueprint
- **Migration assessment**: Evaluate impact before reassigning a cluster to a different blueprint

```bash
# Compare against a different blueprint (what-if analysis)
$ vela cluster drift production-us-east-1 --blueprint staging-standard

# This shows what would need to change if this cluster were to adopt staging-standard
```

#### Fleet-Wide Drift Analysis

For upgrade planning across an entire fleet:

```bash
# Compare ALL clusters against a specific blueprint
$ vela cluster drift --all --blueprint production-standard-v2.4.0

# Output shows upgrade impact summary:
# - Which clusters are already compliant
# - Which need updates and what changes are required
# - How many clusters a rollout would have to change
```

This enables platform teams to assess the impact of a new blueprint version before initiating a rollout.

#### Drift Exceptions

Not all drift is unintentional. Some clusters may have legitimate reasons for configuration differences (cost optimization, regional requirements, etc.). The drift exceptions feature allows teams to:

1. **Accept known drift**: Mark specific configuration differences as intentional
2. **Document reasons**: Provide context for why the drift exists
3. **Exclude from alerts**: Prevent false positives in monitoring

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterDriftException
metadata:
  name: production-eu-west-1-replica-exception
  namespace: platform-clusters
spec:
  # References the hub SpokeCluster; drift is detected on the spoke, read by the hub.
  clusterRef:
    kind: SpokeCluster
    name: production-eu-west-1
  exceptions:
    - resource:
        apiVersion: apps/v1
        kind: Deployment
        name: ingress-nginx-controller
        namespace: ingress-nginx
      fields:
        - path: spec.replicas
          reason: "Scaled down for cost optimization in EU region"
          approvedBy: platform-admin@example.com
          expiresAt: "2025-03-01T00:00:00Z" # Optional expiration
```

#### ClusterDriftReport CRD

Drift detection results are persisted hub-side as `ClusterDriftReport` resources, derived from the spoke `Cluster`'s local `status.drift`:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterDriftReport
metadata:
  name: production-us-east-1-drift-2024-12-24
  namespace: platform-clusters
spec:
  # The hub SpokeCluster this report is about (drift observed on its spoke).
  clusterRef:
    kind: SpokeCluster
    name: production-us-east-1
  blueprintRef:
    name: production-standard
    revision: v2.3.0
  comparisonType: assigned # or "what-if"
status:
  driftDetected: true
  lastChecked: "2024-12-24T10:00:00Z"
  summary:
    totalPlanes: 3
    driftedPlanes: 1
    totalComponents: 8
    driftedComponents: 2
  planeDrifts:
    - planeName: networking
      status: drifted
      componentDrifts:
        - componentName: ingress-nginx
          resourceDrifts:
            - apiVersion: apps/v1
              kind: Deployment
              name: ingress-nginx-controller
              namespace: ingress-nginx
              fields:
                - path: spec.replicas
                  expected: 3
                  actual: 5
                  severity: warning
                  exception: false
    - planeName: security
      status: synced
    - planeName: observability
      status: synced
```

---

## Use Cases

### Use Case 1: Networking Team Updates Ingress Controller

```yaml
# 1. Networking team updates their plane
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: networking
  namespace: platform-networking
spec:
  components:
    - name: ingress-nginx
      type: helm-release
      properties:
        chart: ingress-nginx
        version: "4.9.0" # Updated from 4.8.3
        # ... rest unchanged

---
# 2. SRE creates a rollout for this change
apiVersion: core.oam.dev/v1beta1
kind: ClusterRollout
metadata:
  name: ingress-upgrade-4.9.0
spec:
  # Target the blueprint that references this plane
  targetBlueprint:
    name: production-standard

  # A canary that has to stay healthy for an hour, then the rest
  workflow:
    steps:
      - name: canary
        type: roll-clusters
        properties: { matchLabels: { tier: canary }, healthyFor: 1h }
      - name: rest
        type: roll-clusters
      - name: undo
        type: undo-rollout
        if: status.canary.failed || status.rest.failed
```

### Use Case 2: New Cluster Onboarding

```yaml
# 1. Register new cluster using the Cluster CRD (connect mode)
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: production-ap-south-1
  labels:
    environment: production
    region: ap-south-1
    tier: standard
spec:
  mode: connect
  credential:
    type: kubeconfig
    kubeconfig:
      secretRef:
        name: prod-ap-south-1-kubeconfig
  # spec.blueprintRef is user-owned - user specifies desired blueprint
  blueprintRef:
    name: production-standard

---
# 2. The hub SpokeClusterController dispatches the blueprint; vela-cluster-core on the spoke reconciles it
# (the spoke Cluster's status.blueprint is the applied state; SpokeCluster.spec.blueprintRef is desired)

# 3. Status shows onboarding progress
status:
  blueprint:
    name: production-standard
    revision: production-standard-v2.3.0
    status: Provisioning
    workflow:
      currentStep: deploy-networking
      progress: "2/5 planes deployed"
```

### Use Case 3: Emergency Rollback

A rollout that is over is a record, so going back is another rollout, to the earlier revision. With no strategy, it moves every cluster at once:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterRollout
metadata:
  name: production-standard-back-to-2-3
  namespace: vela-system
spec:
  targetBlueprint:
    name: production-standard
    revision: production-standard-v2.3.0
```

A rollout that is still running holds its clusters, so end that one first.

#### Rollback Granularity: Blueprint vs Plane

Rollout and rollback operate at the **blueprint level**, not individual planes. This is deliberate — a `ClusterBlueprintRevision` captures the exact combination of plane revisions that were tested and validated together.

**For rollback to a known-good state**, roll back the entire blueprint to a previous revision. This restores the exact combination of plane versions that was previously healthy:

```bash
# Roll the clusters that follow it out to a known-good revision
$ vela rollout create --blueprint production-standard --revision production-standard-v2.2.0
```

**When only one plane is at fault** (e.g., networking team's update is bad but security plane is fine), the recommended approach is to **roll forward** with a new blueprint that pins only the problematic plane to its older revision:

```yaml
# Create a new blueprint version that reverts only the networking plane
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
  annotations:
    core.oam.dev/publishVersion: "2.4.1" # New version, not a rollback
spec:
  planes:
    - name: networking
      ref:
        name: networking
        version: "2.3.0" # Reverted to older version
    - name: security
      ref:
        name: security
        version: "1.8.0" # Unchanged — keep the good version
    - name: observability
      ref:
        name: observability
        version: "3.1.0" # Unchanged
```

This roll-forward approach is preferred because:

1. **Auditability** — every change is a new revision, not a destructive rollback
2. **Team responsibility** — each team is responsible for the health of their plane and can publish a fixed version independently
3. **No side effects** — rolling back an entire blueprint might undo good changes from other teams that happened to be in the same revision

Each team owns their plane's revision history and can publish fixes independently. The blueprint owner (typically SRE) composes the known-good versions into new blueprint revisions.

### Use Case 4: Replacing Clusters for a Major Upgrade

A Kubernetes upgrade is a new version of the plane that makes the cluster, and of the blueprint that has it, moved by a [ClusterRollout](#in-place-or-a-new-cluster), or a change to a property in a pool's template. Where it can't be made in place, the pool makes new members beside the old ones and removes an old one only once a new one is good, as [Rolling replacement](#6-clusterpool) has it. `maxSurge` at the pool's whole size makes all the new ones first, which is blue/green.

### Use Case 5: Multi-Cluster Shared VPC Infrastructure

Three production EKS clusters in `us-east-1` share one VPC, and each has its own control plane and nodes. Why it works this way is in [Shared Infrastructure](#shared-infrastructure).

> **Status:** `SharedInfrastructure` and pools that name it are built in the POC and proved on k3d with a stand-in for the VPC. This AWS example has not been run.

```
us-east-1
┌──────────────────────────────────────────────────────────────┐
│ VPC 10.20.0.0/16, subnets, NAT gateways                      │
│ SharedInfrastructure network-us-east                         │
│                                                              │
│  ┌────────────────┐  ┌────────────────┐  ┌────────────────┐  │
│  │ EKS web-k7x2p  │  │ EKS web-m4d9q  │  │ EKS web-t8w3n  │  │
│  └────────────────┘  └────────────────┘  └────────────────┘  │
│  ClusterPool web                                             │
└──────────────────────────────────────────────────────────────┘
```

**Step 1: the VPC.** Another region is another of these.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SharedInfrastructure
metadata:
  name: network-us-east
  namespace: vela-system
  labels: { region: us-east-1 }
spec:
  plane:
    components:
      - name: vpc
        type: crossplane-vpc
        properties:
          name: $(context.infrastructure.name)
          region: $(context.infrastructure.labels.region)
          cidr: 10.20.0.0/16
          natGateways: true
    outputs:
      - name: vpcId
        valueFrom: { component: vpc, fieldPath: status.vpcId }
```

**Step 2: the clusters' blueprint.** Its first plane makes a cluster in the VPC it is given, and the others go on that.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: eks-cluster
  namespace: vela-system
  annotations: { plane.oam.dev/publishVersion: "1.0.0" }
spec:
  stage: provision
  parameter: |
    vpcId: string
  components:
    - name: cluster
      type: crossplane-eks
      properties:
        name: $(context.cluster.name)
        region: $(context.cluster.labels.region)
        # Its subnets are found by the VPC's tags
        vpcId: $(parameter.vpcId)
  outputs:
    - name: clusterName
      valueFrom: { component: cluster, fieldPath: status.clusterName }
---
apiVersion: core.oam.dev/v1beta1
kind: ClusterBlueprint
metadata:
  name: production-standard
  namespace: vela-system
  annotations: { blueprint.oam.dev/publishVersion: "1.0.0" }
spec:
  planes:
    - name: cluster
      ref: { name: eks-cluster }
    - name: networking
      ref: { name: networking }
    - name: observability
      ref: { name: observability }
```

**Step 3: the clusters.** The pool names the VPC, and hands its ID to the plane that makes each cluster.

```yaml
apiVersion: core.oam.dev/v1beta1
kind: ClusterPool
metadata:
  name: web
  namespace: vela-system
spec:
  replicas: 3
  template:
    labels: { region: us-east-1, environment: production }
    spec:
      mode: provision
      shared:
        network: { name: network-us-east }
      blueprintRef: { name: production-standard }
      properties:
        cluster: { vpcId: $(context.shared.network.vpcId) }
      credential:
        type: credentialProvider
        credentialProvider:
          name: aws
          config: { clusterName: $(context.planes.cluster.clusterName), region: us-east-1 }
```

**What happens.** All three steps may be applied together. The pool makes nothing until `network-us-east` is healthy, then makes its three clusters with its VPC's ID.

**Changing the VPC.** Edit it. All three clusters get the change together, so put a `suspend` step in its workflow where someone should approve first.

**Deleting it.** `network-us-east` can't be deleted while the pool is there, even with no members.

**Another pool in the same VPC** names `network-us-east` too.

---

## Edge Cases and Considerations

| #   | Problem                                                       | Solution                                                                                     |
| --- | ------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| 1   | **Circular Dependencies**: Plane A → B → A                    | Validation webhook rejects; topological sort detects cycles                                  |
| 2   | **Partial Plane Failure**: 2/3 components fail                | The plane is `Failed` or `Progressing` and says which component; `timeout` and `if` on its workflow's steps; the rollout stops |
| 3   | **Version Conflicts**: Plane needs K8s 1.28+, cluster is 1.27 | `requirements.kubernetes.minVersion` on the plane or blueprint; [refused if unmet](#what-a-blueprint-needs-of-the-cluster)                         |
| 4   | **Rollout During Incident**: Metrics skewed                   | `incidentIntegration.pauseOnIncident: [P1, P2]`; baseline comparison mode                    |
| 5   | **Disruptive Upgrades**: CNI requires node restart            | `upgradeStrategy: nodeByNode` with `maxUnavailable`, PDB awareness                           |
| 6   | **Orphaned Resources**: Component removal leaves resources    | Deleted in dependency order; a `garbage-collect` policy in the plane keeps what must stay     |
| 7   | **State Drift**: Cluster 3/10 drifts                          | `driftDetection.enabled: true`; auto-remediation with rate limiting                          |
| 8   | **Multi-Timezone Rollout**: Avoid business hours per region   | Per-cluster `maintenance.windows[]` with IANA timezones; rollout respects windows            |
| 9   | **Secrets Distribution**: Components need credentials         | `secrets[].distribution.type: perCluster` with templates                                     |
| 10  | **Provisioning Failure**: VPC created, EKS fails              | `provisioningPolicy.onFailure: retry\|cleanup\|pause`; `partialInfrastructure.retain: true`  |
| 11  | **Conflicting Components**: Cluster has old ingress-nginx     | `adoption.conflictResolution.strategy: prompt\|upgrade\|replace`                             |
| 12  | **Credential Rotation**: Credentials expire mid-provision     | `credentialPolicy.refresh.enabled: true`; `onFailure: pause`                                 |
| 13  | **Unknown Components**: Custom deployments discovered         | `adoption.unknownComponents.action: discover\|import\|ignore`                                |
| 14  | **Air-gapped Provisioning**: No internet access               | `networkPolicy.airgapped: true`; private registry/helm repo mirrors                          |
| 15  | **Cluster Deletion**: Clean up but preserve audit logs        | `deletionPolicy.clusterDeletion: delete`; `retain: [cloudwatchLogs, s3Backups]`              |
| 16  | **Shared Infrastructure Deletion**: clusters still use it     | Refused, naming what uses it. See [the scenarios](#scenarios)                               |
| 17  | **Shared Infrastructure Not Ready**: clusters need its values | Clusters and pools wait, and say what for                                                    |

---

## API Reference

### SpokeCluster

The hub-side fleet object: how to reach the spoke, the dispatched blueprint, rollout, and maintenance windows. Listed with `kubectl get spokeclusters`.

| Field | Type | Description |
| --- | --- | --- |
| `spec.mode` | string | Lifecycle mode: `provision`, `adopt`, or `connect` |
| `spec.credential.type` | string | `kubeconfig` or `credentialProvider` |
| `spec.credential.kubeconfig.secretRef` | SecretKeyRef | The Secret with the kubeconfig, in the `SpokeCluster`'s namespace: `name`, `key` (default `kubeconfig`). May read `$(context.planes...)` of Provision planes |
| `spec.credential.credentialProvider` | object | A provider registered with cluster-gateway: `name`, and its settings in `config` or `configFrom`. `config` may read `$(context.planes...)` of Provision planes |
| `spec.shared` | map | The [shared infrastructure](#shared-infrastructure) it uses, by the name that `$(context.shared...)` reads it by: `{ name }` |
| `spec.provision.deletionPolicy` | string | `delete` or `orphan`: what becomes of the real cluster. Required, except in a pool's template, where it is `delete` |
| `spec.infraProvisioning` | object | Accepted and not used: see [Provision planes](#mode-1-provision---create-new-cluster) and [Shared Infrastructure](#shared-infrastructure) |
| `spec.blueprintRef` | BlueprintRef | The blueprint it follows (desired state). The hub runs its Provision planes, and dispatches its Deploy planes to the spoke |
| `spec.properties` | map | Values for its planes' parameters, by plane, over the blueprint's |
| `spec.patches` | []PlanePatch | Per-cluster overrides applied on top of the dispatched blueprint |
| `spec.rolloutStrategyRef` | StrategyRef | Accepted and not used: a `ClusterRollout` names its strategy |
| `spec.maintenance` | MaintenanceSpec | Windows that gate when a new revision is dispatched |
| `spec.maintenance.windows[]` | []MaintenanceWindow | Scheduled windows (`name`, `start`, `end`, `timezone`, `days`, `dstPolicy`) |
| `spec.maintenance.enforceWindow` | bool | Block dispatch outside the window |
| `spec.maintenance.allowEmergencyUpdates` | bool | Allow forced dispatch with `--force` |
| `status.connection` | string | Connection observed by an on-demand probe: `Connected`, `Disconnected` |
| `status.assignedBlueprint` | BlueprintRef | Blueprint revision the cluster is to be on, set by rollouts where `spec.blueprintRef` names none |
| `status.dispatchedRevision` | string | Blueprint revision last dispatched to the spoke |
| `status.planes[]` | []Plane | Each plane it has: `name`, `stage`, `revision`, `phase`, `message`, `outputs`, and those below |
| `status.planes[].workflow` | WorkflowStatus | How its workflow is on this cluster: its steps, and what it waits for |
| `status.planes[].components[]` | []PlaneComponent | How each component is: `name`, `phase` (`Healthy`, `Progressing`, `Degraded`, `Waiting`), `message` |
| `status.planes[].sources[]` | []PlaneSource | How each source was last read: `name`, `readAt` (left out with `autoUpdate`), `updateAvailable` when it has another value now, `message` when it can't be read |
| `status.planeRequest`, `status.planeRequests[]` | PlaneRequest | What somebody asked of a plane (`Resume`, `Restart` or `Terminate`), and the last ten done, with who and when |
| `status.requirements` | []ClusterRequirement | What its blueprint requires of other clusters: `name`, `revision`, `blueprint`, `version`, `use`, `clusters[]`, `met`, `message` |
| `status.adoptionStatus` | AdoptionStatus | Adoption discovery and reconciliation status (adopt mode) |
| `status.clusterInfo` | ClusterInfo | Cluster info pulled from the spoke on demand |
| `status.health` | HealthStatus | Health snapshot pulled from the spoke `Cluster` while connected |
| `status.maintenance` | MaintenanceStatus | Computed window state (`inWindow`, `currentWindow`, `nextWindow`, `lastEvaluatedAt`, `timezoneInfo`) |

### Cluster

The spoke-side, self-reconciling representation. `vela-cluster-core` reconciles these phases locally from the dispatched blueprint; the hub reads status by pull, never by push.

| Field | Type | Description |
| --- | --- | --- |
| `spec.clusterInit.blueprintRef` | BlueprintRef | Foundational layer the planes depend on (CNI, base controllers/operators, Helm runtime, CRDs), reconciled on the spoke |
| `spec.planeProvisioning.blueprintRef` | BlueprintRef | The dispatched blueprint's cluster planes, reconciled on the spoke on top of clusterInit |
| `spec.healthValidation.blueprintRef` | BlueprintRef | Acceptance and smoke checks; the verdict is read by the hub on demand |
| `status.blueprint` | BlueprintStatus | Applied blueprint revision and sync state |
| `status.planes` | []PlaneInventory | Full inventory of planes and components |
| `status.health` | HealthStatus | Aggregated local health (planes, components, resources) |
| `status.drift` | DriftStatus | Local drift detection results |
| `status.conditions` | []Condition | Conditions such as BlueprintApplied, Healthy, DriftFree |
| `status.resources` | ResourceUsage | CPU, memory, pod usage |
| `status.history` | []HistoryEntry | Blueprint application history |

### ClusterPool

A number of clusters made from one template.

| Field | Type | Description |
| --- | --- | --- |
| `spec.replicas` | int | How many clusters. Not together with `autoscaling` |
| `spec.autoscaling` | object | `minReplicas`, `maxReplicas`, `metrics[]` (`type`, `resource`, `target`, `memberCapacity`), `scaleUpAfter` and `scaleDownAfter` |
| `spec.drainTimeout` | Duration | How long Applications have to leave a member |
| `spec.maxHeldReplicas` | int | The size up to which components' minimums may hold the pool. No bound if unset |
| `spec.deleteData` | bool | Lets clusters go with the data on them |
| `spec.updateStrategy` | object | `type` (`RollingUpdate` or `OnDelete`), `maxSurge`, `maxUnavailable` |
| `spec.template` | object | `namePrefix`, `labels`, `placementLabels`, and the `spec` of each `SpokeCluster` |
| `status.replicas`, `readyReplicas`, `outdatedReplicas`, `desiredReplicas` | int | Members that are not leaving, those that are ready, those on another template, and how many there are to be |
| `status.members[]` | []Member | `name`, `index`, `phase` (`Creating`, `Joining`, `Ready`, `NotReady`, `Leaving`), `outdated`, `message` |
| `status.metrics[]` | []Metric | `resource`, `average` and `target`, as last measured |
| `status.moreSince`, `fewerSince`, `lastScaleTime` | Time | Since when it needs more or fewer, and when it last scaled |
| `status.replacing[]` | []Replacement | Members a rollout has it replace, and the revision the new one starts on |
| `status.requirements[]` | []Requirement | As on a `SpokeCluster` |
| `status.message` | string | What it is doing, or why it can't |

### Placement of an Application's Components

In a `topology` policy, `minClusters`, `maxClusters`, `startElsewhereAfter` and `components[]`, as [above](#which-clusters-each-component-goes-to). In the Application's `status.placements[]`, for each component and topology:

| Field | Type | Description |
| --- | --- | --- |
| `component`, `topology` | string | The component, and the name of the policy |
| `clusters` | []string | Where it goes. The hub is `local` |
| `minClusters` | int | How many it needs |
| `suitable` | []string | All it could go to, where `maxClusters` has it on fewer |
| `withoutData` | []string | Those of `clusters` where it had no data when last looked at, so that it may [start elsewhere](#when-a-cluster-doesnt-answer) |
| `staying` | []string | Those of `clusters` that lost a label it asks for |
| `leaving` | []string | Those it was on, that still have something of it |
| `selection` | string | A hash of what the topology asked for, which tells a changed Application from a changed cluster |

`status.readPlaces[]` has the places where a component that others read with `placements()` has been healthy.

### SharedInfrastructure

Infrastructure that several clusters use, set up once on the hub.

| Field | Type | Description |
| --- | --- | --- |
| `spec.plane` | object | What it is made of: `components`, `policies`, `workflow`, `sources`, `triggers` and `outputs`, each as in a [ClusterPlane](#clusterplane) |
| `spec.shared` | map | Other shared infrastructure that it uses, as on a `SpokeCluster` |
| `spec.deletionPolicy` | string | `delete` (default) or `orphan`: what becomes of what it made |
| `status.health` | Health | As on a `SpokeCluster` |
| `status.outputs` | map | What clusters read |
| `status.workflow`, `status.components[]`, `status.sources[]` | | As in `status.planes[]` on a `SpokeCluster` |
| `status.planeRequest`, `status.planeRequests[]` | PlaneRequest | As on a `SpokeCluster`, without `plane` |

### ClusterPlane

| Field                                   | Type              | Description                                                |
| --------------------------------------- | ----------------- | ---------------------------------------------------------- |
| `spec.description`                      | string            | Human-readable description                                 |
| `spec.sources`                          | []PlaneSource     | What it reads from outside: `name`, `type`, `properties`, `autoUpdate` |
| `spec.triggers`                         | []PlaneTrigger    | Operations started on each cluster: `name`, `source`, `filter`, `cooldown`, `operation` |
| `spec.stage`                            | string            | `deploy` (default), on the cluster, or `provision`, on the hub to make the cluster. The same in every version |
| `spec.inPlace`                          | object            | For a Provision plane: `from`, the versions a cluster can be moved from, and `parameters`, the values that can be changed, without a new cluster |
| `spec.components`                       | []PlaneComponent  | Components in this plane                                   |
| `spec.policies`                         | []AppPolicy       | An Application's policies. `topology`, `env-binding` and `replication` are refused |
| `spec.workflow`                         | Workflow          | An Application's workflow: `mode` and `steps`. `ref` is refused |
| `spec.outputs`                          | []PlaneOutput     | Values exposed to other planes                             |
| `spec.requirements`                     | Requirements      | What it needs of the cluster, or of the hub for a Provision plane: `kubernetes.minVersion` |
| `status.latestRevision` | string | The newest published revision |
| `status.conditions` | []Condition | Whether it was published, and why not |

How a plane is on a cluster, with its components and outputs, is in that `SpokeCluster`'s `status.planes[]`.

### ClusterBlueprint

| Field                    | Type              | Description                    |
| ------------------------ | ----------------- | ------------------------------ |
| `spec.planes`            | []PlaneRef        | Referenced planes with patches |
| `spec.requires`          | []Requirement     | Other clusters that one following the blueprint needs: `name`, `blueprint`, `version`, `sameLabels`, `use` |
| `spec.requirements`      | Requirements      | What it needs of the cluster: `kubernetes.minVersion`. The highest of its own and its Deploy planes' counts |
| `spec.policies`          | []BlueprintPolicy | Blueprint-level policies       |
| `spec.workflow`          | Workflow          | Deployment workflow            |
| `status.planes`          | []PlaneStatus     | Per-plane status               |
| `status.appliedClusters` | []ClusterStatus   | Per-cluster status             |

### ClusterRolloutStrategy

| Field | Type | Description |
| --- | --- | --- |
| `spec.description` | string | Human-readable description |
| `spec.workflow.steps` | []WorkflowStep | Run in order. Each rollout takes them as it starts |

### ClusterRollout

| Field | Type | Description |
| --- | --- | --- |
| `spec.targetBlueprint` | BlueprintRef | Blueprint and revision its clusters are moved to |
| `spec.targetBlueprints` | []BlueprintRef | Blueprints and revisions its steps start rollouts for. Not together with `targetBlueprint` |
| `spec.clusterSelector` | LabelSelector | Which of the clusters that follow the blueprint |
| `spec.strategyRef` | StrategyRef | The `ClusterRolloutStrategy` it goes by |
| `spec.workflow` | Workflow | Steps of its own, instead of a strategy |
| `spec.paused` | bool | Keeps it from doing more |
| `spec.breakRequirements` | bool | Lets it, and those it starts, break what other clusters require |
| `spec.invoker` | Invoker | Who created it: `user`, `groups` and, where the user is a role somebody assumed, `person`. Written by KubeVela |
| `status.phase` | string | `Pending`, `Progressing`, `Paused`, `RollingBack`, `Succeeded`, `Failed`, `RolledBack` |
| `status.waitsFor` | []string | The rollouts to finish before it starts, while nothing else keeps it from starting |
| `status.message` | string | What it waits for, why it failed, or what it came to |
| `status.targetRevision` | string | The revision settled when it started |
| `status.targetBlueprints` | []BlueprintRef | The same for each of `spec.targetBlueprints` |
| `status.steps`, `status.stepDefinitions` | | The steps and the revisions of their definitions, as they were when it started |
| `status.workflow` | WorkflowStatus | How far the steps are |
| `status.counts` | Counts | `total`, `updated`, `putBack`, `failed`: of its clusters, or of all those of its children |
| `status.clusters[]` | []RolloutCluster | `name`, `step`, `from`, `to`, `movedAt`, `heldSince`, `healthySince`, `putBack`, `status` (`Waiting`, `Moving`, `Moved`, `Failed`, `PassedOver`), `message` |
| `status.children[]` | []RolloutChild | Rollouts its steps started: `name`, `step`, `blueprint`, `revision`, `strategy`, `phase`, `message`, `counts`, `startTime`, `completionTime` |
| `status.parent` | RolloutParent | The rollout and step that started it |
| `status.undo` | RolloutUndo | How far its parent is with undoing it |
| `status.brokenRequirements[]` | []BrokenRequirement | What `spec.breakRequirements` let it break: `cluster`, `revision`, `requiredBy`, `name`, `version` |
| `status.request`, `status.requests[]` | Request | What somebody asked of it (`Resume` or `Terminate`), and those done, with who and when |

### ClusterRolloutCheckpoint

Deferred, with [maintenance windows in rollouts](#maintenance-window-enforcement).

### ObservabilityProviderDefinition

| Field                         | Type             | Description                                                                 |
| ----------------------------- | ---------------- | --------------------------------------------------------------------------- |
| `spec.description`            | string           | Human-readable description                                                  |
| `spec.type`                   | string           | Provider type: `prometheus`, `datadog`, `newrelic`, `cloudwatch`, `webhook` |
| `spec.connectionSpec`         | ConnectionSchema | JSON schema for connection configuration                                    |
| `spec.queryTemplate`          | string           | CUE template for query execution                                            |
| `spec.responseTemplate`       | string           | CUE template for response parsing                                           |
| `spec.builtinMetrics`         | []MetricTemplate | Pre-defined metric queries                                                  |
| `spec.builtinMetrics[].name`  | string           | Metric name                                                                 |
| `spec.builtinMetrics[].query` | string           | Query in provider's query language                                          |
| `spec.builtinMetrics[].unit`  | string           | Unit of measurement                                                         |

### ObservabilityProvider

| Field                       | Type          | Description                                  |
| --------------------------- | ------------- | -------------------------------------------- |
| `spec.definitionRef`        | DefinitionRef | Reference to ObservabilityProviderDefinition |
| `spec.connection`           | Connection    | Provider-specific connection configuration   |
| `spec.connection.endpoint`  | string        | Provider endpoint URL                        |
| `spec.connection.auth`      | AuthConfig    | Authentication configuration                 |
| `spec.healthCheck.interval` | Duration      | How often to check provider health           |
| `spec.healthCheck.timeout`  | Duration      | Timeout for health checks                    |
| `status.phase`              | string        | `Ready`, `Unhealthy`, `Unknown`              |
| `status.lastCheckTime`      | Time          | Last successful connection time              |

### HealthCheck (Component-level)

| Field                    | Type        | Description                                        |
| ------------------------ | ----------- | -------------------------------------------------- |
| `name`                   | string      | Health check identifier                            |
| `type`                   | string      | Check type: `kubernetes`, `metrics`, `http`, `cue` |
| `kubernetes.resourceRef` | ResourceRef | Reference to Kubernetes resource                   |
| `kubernetes.condition`   | Condition   | Expected condition                                 |
| `metrics.providerRef`    | ProviderRef | Reference to ObservabilityProvider                 |
| `metrics.query`          | string      | Query in provider's query language                 |
| `metrics.threshold`      | Threshold   | Expected value threshold                           |
| `metrics.for`            | Duration    | Duration threshold must hold                       |
| `http.url`               | string      | HTTP endpoint to check                             |
| `http.expectedStatus`    | int         | Expected HTTP status code                          |
| `cue.healthPolicy`       | string      | CUE expression returning `isHealth: bool`          |

### HealthStatus (Status structures)

| Field                | Type          | Description                                                  |
| -------------------- | ------------- | ------------------------------------------------------------ |
| `status`             | string        | `Healthy`, `Degraded`, `Unhealthy`, `Unknown`, `Progressing` |
| `reason`             | string        | Machine-readable reason code                                 |
| `message`            | string        | Human-readable message                                       |
| `score`              | int           | Health score 0-100 (for weighted aggregation)                |
| `lastCheckTime`      | Time          | Last health evaluation time                                  |
| `checks`             | []CheckResult | Individual health check results                              |
| `checks[].name`      | string        | Check name                                                   |
| `checks[].status`    | string        | `Passing`, `Failing`, `Unknown`                              |
| `checks[].value`     | string        | Current value                                                |
| `checks[].threshold` | string        | Expected threshold                                           |
| `checks[].since`     | Time          | When current status began                                    |

### ClusterDriftReport

| Field                                  | Type             | Description                             |
| -------------------------------------- | ---------------- | --------------------------------------- |
| `spec.clusterRef`                      | ClusterRef       | Reference to the cluster being analyzed |
| `spec.blueprintRef.name`               | string           | Blueprint name for comparison           |
| `spec.blueprintRef.revision`           | string           | Blueprint revision for comparison       |
| `spec.comparisonType`                  | string           | `assigned` (default) or `what-if`       |
| `status.driftDetected`                 | bool             | Whether any drift was detected          |
| `status.lastChecked`                   | Time             | When drift was last evaluated           |
| `status.summary.totalPlanes`           | int              | Total number of planes in blueprint     |
| `status.summary.driftedPlanes`         | int              | Number of planes with drift             |
| `status.summary.totalComponents`       | int              | Total number of components              |
| `status.summary.driftedComponents`     | int              | Number of components with drift         |
| `status.planeDrifts`                   | []PlaneDrift     | Per-plane drift details                 |
| `status.planeDrifts[].planeName`       | string           | Name of the plane                       |
| `status.planeDrifts[].status`          | string           | `synced`, `drifted`, `missing`, `extra` |
| `status.planeDrifts[].componentDrifts` | []ComponentDrift | Per-component drift details             |

### ClusterDriftException

| Field                                   | Type             | Description                           |
| --------------------------------------- | ---------------- | ------------------------------------- |
| `spec.clusterRef`                       | ClusterRef       | Reference to the cluster              |
| `spec.exceptions`                       | []Exception      | List of accepted drift exceptions     |
| `spec.exceptions[].resource`            | ResourceRef      | Reference to the drifted resource     |
| `spec.exceptions[].fields`              | []FieldException | Specific fields to exclude from drift |
| `spec.exceptions[].fields[].path`       | string           | JSONPath to the field                 |
| `spec.exceptions[].fields[].reason`     | string           | Reason for accepting this drift       |
| `spec.exceptions[].fields[].approvedBy` | string           | Who approved the exception            |
| `spec.exceptions[].fields[].expiresAt`  | Time             | Optional expiration for the exception |

---

## Implementation Plan

### Phase 1: Core CRDs and Controllers

1. Define and implement CRD schemas
   - Cluster (with mode: provision, adopt, connect)
   - ClusterPlane
   - ClusterBlueprint
   - ClusterRolloutStrategy
   - ClusterRollout
   - ClusterProviderDefinition

2. Implement Cluster controller
   - Connection management (kubeconfig handling)
   - Inventory discovery
   - Health aggregation
   - Status reconciliation

3. Implement ClusterPlane controller
   - Component rendering
   - Trait application
   - Health checking

4. Implement ClusterBlueprint controller
   - Plane composition
   - Workflow execution
   - Multi-cluster dispatch

### Phase 2: Cluster Lifecycle

1. Provisioning backend integration
   - Crossplane integration for AWS/GCP/Azure
   - Terraform controller integration
   - Native kind/k3s provider

2. Cluster provisioning workflow
   - VPC/networking creation
   - Cluster creation
   - Node pool management
   - Kubeconfig generation

3. Cluster adoption workflow (deferred, see [Mode 2](#mode-2-adopt---connect-to-existing-cluster))
   - Component discovery
   - Version detection
   - Mapping to planes
   - Terraform state import

4. Connect mode
   - Kubeconfig validation
   - Namespace scoping
   - RBAC integration

### Phase 3: Definition System

1. Add `definition.oam.dev/scope` label/annotation convention to existing definition CRDs
   - Scope values: `application` (default, backward-compatible), `cluster`, `both`
   - Validation webhook rejects invalid field combinations for `scope: cluster` (e.g., `PodDisruptive`, `ManageWorkload`, `Stage` on TraitDefinition)
   - Existing definitions without the annotation continue to work unchanged (implicit `scope: application`)

2. Implement scope-aware definition resolution for ClusterPlane controller
   - `GetInfraDefinition()` helper: searches only in `vela-system`, filters by `scope=cluster` or `scope=both`
   - Existing `GetDefinition()` for Application controller unchanged
   - Label-based list/watch filtering in ClusterPlane controller informers

3. Ship built-in infrastructure definitions as existing CRDs with `scope: cluster`
   - ComponentDefinition: `helm-release`, `kustomization`, `k8s-objects`, `terraform-module`, `crossplane-resource`
   - TraitDefinition: `resource-quota`, `namespace-labels`, `monitoring-annotations`
   - PolicyDefinition: `apply-order`, `health-check`
   - WorkflowStepDefinition: `apply-plane`, `validate-plane`, `wait`, `suspend`, `notification`, `health-check`, `script`, `http`, `webhook`, `step-group`

4. Built-in provider definitions (aws-eks, gcp-gke, azure-aks, kind) as `ClusterProviderDefinition`

### Phase 4: Rollout Engine

1. `ClusterRollout` controller: runs a rollout's steps in the workflow engine, assigns revisions, puts clusters back, keeps two rollouts off one cluster
2. `ClusterRolloutStrategy`, taken by a rollout as it starts
3. `vela/fleet`, and the steps `roll-clusters`, `undo-rollout` and `start-cluster-rollout` over it
4. Rollouts of rollouts, and `targetBlueprints`
5. Admission: who created a rollout, and what it would break
6. The `blueprint-rollout` OperationTemplate
7. Open: maintenance windows, and limits across rollouts

### Phase 5: Health Checking and Observability

Health roll-up comes with planes in Phase 1, from the components' own definitions. The provider CRDs, scoring and aggregation strategies below are deferred.

1. ObservabilityProviderDefinition and ObservabilityProvider CRDs
   - Provider definitions for Prometheus, Datadog, New Relic, CloudWatch
   - Custom webhook provider for extensibility
   - Connection management and authentication

2. Hierarchical health aggregation
   - Cluster → Plane → Component → Resource health roll-up
   - Configurable aggregation strategies (all, any, majority, weighted)
   - Health scoring (0-100)

3. Health check types
   - Kubernetes resource checks (deployment ready, conditions)
   - Metrics-based checks (any observability provider)
   - HTTP endpoint checks
   - CUE-based custom health policies

4. Health CLI and API
   - `vela cluster health` with drill-down capability
   - Fleet-wide health dashboard
   - Health history and trend analysis

5. Operational features
   - Prometheus metrics for clusters/planes/blueprints/rollouts
   - Drift detection and remediation
   - Cost tracking integration
   - Active alerts and runbook integration

### Phase 6: Drift Detection and Remediation

1. ClusterDriftReport and ClusterDriftException CRDs
   - Drift report generation and persistence
   - Exception management for intentional drift
   - Automatic drift detection scheduling

2. Drift detection engine
   - Deep comparison of cluster state vs blueprint
   - Plane-level and component-level diff
   - Resource-level field comparison
   - Integration with Terraform state for adopted clusters

3. What-if blueprint comparison
   - Compare cluster against any blueprint (`--blueprint` flag)
   - Fleet-wide upgrade impact analysis (`--all --blueprint`)
   - How many clusters a rollout would have to change

4. Drift remediation
   - `vela cluster remediate` for automatic correction
   - Selective remediation by plane/component
   - Drift exception workflow

### Phase 7: CLI and Operations

1. CLI commands
   - `vela cluster create/adopt/connect` - Cluster lifecycle
   - `vela cluster health` - Health inspection with drill-down
   - `vela cluster drift` - Drift detection with `--blueprint` comparison
   - `vela cluster remediate` - Drift remediation
   - `vela plane` - Plane management
   - `vela rollout` - Rollout management
   - `vela observability-provider` - Provider management

2. Operational dashboards
   - Grafana dashboards for fleet health
   - Per-cluster detail views
   - Rollout progress visualization
   - Drift status and history

### Phase 8: Integration and Documentation

1. Integration tests
2. E2E tests (provisioning, adoption, rollout scenarios)
3. Documentation
4. Migration guide from Terraform/manual clusters

---

## Appendix: CLI Commands

### As Built

These work in the POC. The sections after this one are from earlier drafts, and `adopt`, `decommission`, `drift` and `remediate` in them are not built.

| Command | Does |
| --- | --- |
| `vela cluster` `create`, `show`, `edit`, `delete` | One cluster: made or connected, its health and planes, the blueprint it follows |
| `vela cluster plane` `show`, `approve`, `restart`, `terminate` | A plane on one cluster, and its workflow |
| `vela cluster pool` `list`, `show`, `create`, `edit`, `scale`, `delete` | Pools |
| `vela cluster shared` `list`, `show`, `create`, `edit`, `delete`, `trigger` | Shared infrastructure |
| `vela plane` and `vela blueprint` `list`, `show`, `versions`, `create`, `edit`, `diff`, `discard`, `publish`, `delete` | Versions of planes and blueprints. `vela plane trigger` has a plane's triggers |
| `vela rollout` `preview`, `start`, `watch`, `show`, `list`, `approve`, `pause`, `resume`, `terminate` | Rollouts. `vela rollout strategy` lists and shows strategies |
| `vela op` `run`, `status`, `logs`, `history`, `approve`, `restart`, `skip` and others | Operations, on clusters and pools too |

A release from start to end:

```bash
vela plane edit ingress                       # saved, on no cluster yet
vela plane diff ingress                       # what publishing would change
vela plane publish ingress
vela blueprint edit production                # take the new version of the plane
vela blueprint publish production
vela rollout preview production               # updated in place, replaced, or left
vela rollout start production
```

| | In a terminal | In a script |
| --- | --- | --- |
| Something is missing | Asked for, in a form | An error that names it |
| It changes or deletes clusters | Shows what, then asks | Needs `--yes`, which never agrees to break a requirement or to lose data |
| You may not | Offers a role you may assume | Exits 3 |

It exits 0 when done, 1 when it failed, 2 for wrong usage, 3 when not permitted, 4 when it waits for approval, and 5 when a workflow is suspended.

### Cluster Management (kubectl compatible)

```bash
# List all clusters with summary
$ kubectl get clusters -A
NAMESPACE     NAME                    PROVIDER   VERSION    BLUEPRINT            STATUS     HEALTH    AGE
vela-system   production-us-east-1    eks        v1.28.5    production-standard  Synced     Healthy   45d
vela-system   production-us-west-2    eks        v1.28.5    production-standard  Synced     Healthy   45d
vela-system   production-eu-west-1    eks        v1.28.3    production-standard  Synced     Healthy   30d
vela-system   staging-us-east-1       eks        v1.29.0    staging-standard     Synced     Healthy   60d
vela-system   development-local       kind       v1.28.0    dev-minimal          Synced     Healthy   90d

# Get wide output with more details
$ kubectl get clusters -o wide
NAME                    PROVIDER   VERSION    NODES   CPU     MEMORY    BLUEPRINT            PLANES   COMPONENTS   STATUS
production-us-east-1    eks        v1.28.5    12      96      384Gi     production-standard  3        8            Synced
production-us-west-2    eks        v1.28.5    10      80      320Gi     production-standard  3        8            Synced

# Describe cluster for full inventory
$ kubectl describe cluster production-us-east-1
Name:         production-us-east-1
Namespace:    vela-system
Labels:       environment=production
              provider=aws
              region=us-east-1
              tier=standard

Spec:
  Blueprint Ref:
    Name:      production-standard
    Revision:  production-standard-v2.3.0
  Credential:
    Secret Ref:
      Name:       production-us-east-1-kubeconfig
      Namespace:  vela-system

Status:
  Connection Status:  Connected
  Latency:            45ms

  Cluster Info:
    Kubernetes Version:  v1.28.5
    Platform:            eks
    Region:              us-east-1
    Node Count:          12
    Total CPU:           96
    Total Memory:        384Gi

  Blueprint:
    Name:       production-standard
    Revision:   production-standard-v2.3.0
    Applied At: 2024-12-24T08:00:00Z
    Status:     Synced

  Planes:
    Name:          networking
    Revision:      networking-v2.3.1
    Status:        Running
    Last Updated:  2024-12-24T08:00:00Z
    Components:
      Name:     ingress-nginx
      Type:     helm-release
      Version:  4.8.3
      Status:   Running
      Healthy:  true
      Resources:
        - Deployment/ingress-nginx-controller (ingress-nginx) [3/3]
        - Service/ingress-nginx-controller (ingress-nginx) [LoadBalancer: 52.x.x.x]

      Name:     cilium
      Type:     helm-release
      Version:  1.14.4
      Status:   Running
      Healthy:  true
      Resources:
        - DaemonSet/cilium (kube-system) [12/12]
        - DaemonSet/cilium-operator (kube-system) [2/2]

    Name:          security
    Revision:      security-v1.8.0
    Status:        Running
    Components:
      Name:     cert-manager
      Type:     helm-release
      Version:  1.13.3
      Healthy:  true

      Name:     gatekeeper
      Type:     helm-release
      Version:  3.14.0
      Healthy:  true

    Name:          observability
    Revision:      observability-v3.1.0
    Status:        Running
    Components:
      Name:     prometheus-stack
      Type:     helm-release
      Version:  55.5.0
      Healthy:  true

      Name:     loki
      Type:     helm-release
      Version:  5.41.0
      Healthy:  true

  Health:
    Status:              Healthy
    Planes Healthy:      3/3
    Components Healthy:  8/8

  Drift:
    Detected:         false
    Last Check Time:  2024-12-24T10:00:00Z

  Resources:
    CPU:
      Capacity:     96
      Requested:    45
      Usage:        32
    Memory:
      Capacity:     384Gi
      Requested:    180Gi
      Usage:        145Gi
    Pods:
      Capacity:     1100
      Running:      487

Events:
  Type    Reason            Age   From              Message
  ----    ------            ----  ----              -------
  Normal  BlueprintApplied  2d    cluster-controller Blueprint production-standard-v2.3.0 applied successfully
  Normal  HealthCheck       5m    cluster-controller All planes and components healthy
```

### Vela CLI Commands

```bash
# ============================================
# CLUSTER OPERATIONS - Full inventory view
# ============================================

# List all clusters with health status
vela cluster list
NAME                    STATUS      BLUEPRINT            VERSION     PLANES   HEALTH
production-us-east-1    Connected   production-standard  v2.3.0      3        Healthy
production-us-west-2    Connected   production-standard  v2.3.0      3        Healthy
staging-us-east-1       Connected   staging-standard     v2.1.0      2        Healthy
dev-local               Connected   dev-minimal          v1.0.0      1        Healthy

# Show full cluster inventory
vela cluster show production-us-east-1
Cluster: production-us-east-1
  Provider:    eks
  Region:      us-east-1
  K8s Version: v1.28.5
  Nodes:       12

Blueprint:
  Name:     production-standard
  Revision: production-standard-v2.3.0
  Status:   Synced

Planes:
  ┌─────────────────┬──────────────────────┬──────────┬─────────────────────────────────┐
  │ PLANE           │ REVISION             │ STATUS   │ COMPONENTS                      │
  ├─────────────────┼──────────────────────┼──────────┼─────────────────────────────────┤
  │ networking      │ networking-v2.3.1    │ Running  │ ingress-nginx (4.8.3)          │
  │                 │                      │          │ cilium (1.14.4)                 │
  │                 │                      │          │ external-dns (1.14.3)           │
  ├─────────────────┼──────────────────────┼──────────┼─────────────────────────────────┤
  │ security        │ security-v1.8.0      │ Running  │ cert-manager (1.13.3)           │
  │                 │                      │          │ gatekeeper (3.14.0)             │
  ├─────────────────┼──────────────────────┼──────────┼─────────────────────────────────┤
  │ observability   │ observability-v3.1.0 │ Running  │ prometheus-stack (55.5.0)       │
  │                 │                      │          │ loki (5.41.0)                   │
  └─────────────────┴──────────────────────┴──────────┴─────────────────────────────────┘

Health: ✓ Healthy (3/3 planes, 8/8 components)
Drift:  ✓ No drift detected

# Show component versions across all clusters
vela cluster components --component ingress-nginx
CLUSTER                 PLANE        COMPONENT       VERSION   STATUS    HEALTHY
production-us-east-1    networking   ingress-nginx   4.8.3     Running   ✓
production-us-west-2    networking   ingress-nginx   4.8.3     Running   ✓
production-eu-west-1    networking   ingress-nginx   4.8.3     Running   ✓
staging-us-east-1       networking   ingress-nginx   4.9.0     Running   ✓

# Compare clusters
vela cluster diff production-us-east-1 production-us-west-2
Comparing: production-us-east-1 ↔ production-us-west-2

Differences:
  Cluster Info:
    - Nodes: 12 vs 10
    - Region: us-east-1 vs us-west-2

  Plane Patches:
    networking/ingress-nginx:
      - controller.replicaCount: 5 vs 3

  Blueprint: Same (production-standard-v2.3.0)
  Planes: Same versions
  Components: Same versions

# ============================================
# DRIFT DETECTION AND COMPARISON
# ============================================

# Check drift against cluster's assigned blueprint
$ vela cluster drift production-us-east-1

Cluster: production-us-east-1
Blueprint: production-standard-v2.3.0
Status: No Drift Detected ✓

Last Check: 2024-12-24T10:00:00Z
Next Check: 2024-12-24T10:05:00Z (in 4m)

# Check drift against a DIFFERENT blueprint (what-if analysis)
$ vela cluster drift production-us-east-1 --blueprint staging-standard

Cluster: production-us-east-1
Comparing against: staging-standard-v2.1.0 (NOT the assigned blueprint)

Drift Report:
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

PLANES COMPARISON:
  ┌───────────────┬────────────────────────────┬────────────────────────────┐
  │ PLANE         │ CLUSTER (current)          │ BLUEPRINT (target)         │
  ├───────────────┼────────────────────────────┼────────────────────────────┤
  │ networking    │ networking-v2.3.1          │ networking-v2.1.0          │
  │               │ ⚠ Ahead of blueprint       │                            │
  ├───────────────┼────────────────────────────┼────────────────────────────┤
  │ security      │ security-v1.8.0            │ security-v1.8.0            │
  │               │ ✓ Match                    │                            │
  ├───────────────┼────────────────────────────┼────────────────────────────┤
  │ observability │ observability-v3.1.0       │ (not in blueprint)         │
  │               │ ⚠ Extra plane              │                            │
  └───────────────┴────────────────────────────┴────────────────────────────┘

COMPONENT DIFFERENCES:
  networking/ingress-nginx:
    - Current: 4.8.3, Target: 4.6.0
    - Drift: Version ahead by 2 minor versions

  networking/cilium:
    - Current: 1.14.4, Target: 1.13.0
    - Drift: Version ahead by 1 minor version

  observability/prometheus-stack:
    - Current: 55.5.0, Target: (missing)
    - Drift: Component not in target blueprint

CONFIGURATION DIFFERENCES:
  networking/ingress-nginx:
    spec.values.controller.replicaCount:
      Current: 5
      Target:  2
    spec.values.controller.metrics.enabled:
      Current: true
      Target:  false

SUMMARY:
  Planes:     1 match, 1 ahead, 1 extra
  Components: 2 version differences, 1 missing
  Config:     2 field differences

This is a comparison only. No changes will be made.
To apply this blueprint, use: vela cluster update production-us-east-1 --blueprint staging-standard

# Detailed drift with specific output format
$ vela cluster drift production-us-east-1 --blueprint production-standard-v2.4.0 --output yaml

apiVersion: core.oam.dev/v1beta1
kind: ClusterDriftReport
metadata:
  name: production-us-east-1-drift
  generatedAt: "2024-12-24T10:15:00Z"
spec:
  cluster: production-us-east-1
  currentBlueprint: production-standard-v2.3.0
  targetBlueprint: production-standard-v2.4.0
  comparisonType: upgrade  # upgrade, downgrade, lateral
status:
  hasDrift: true
  summary:
    planesMatching: 2
    planesDrifted: 1
    componentsDrifted: 3
    configurationDrifted: 5
  planes:
    - name: networking
      status: Drifted
      currentRevision: networking-v2.3.1
      targetRevision: networking-v2.4.0
      components:
        - name: ingress-nginx
          status: VersionBehind
          currentVersion: "4.8.3"
          targetVersion: "4.9.0"
          configDrift:
            - path: spec.values.controller.config.use-gzip
              current: null
              target: "true"
        - name: cilium
          status: Match
    - name: security
      status: Match
    - name: observability
      status: Match

# Check drift for all clusters
$ vela cluster drift --all

Fleet Drift Summary
Total Clusters: 18

  ┌──────────────────────────┬─────────────────────────────┬──────────┬─────────────────────────────────────┐
  │ CLUSTER                  │ BLUEPRINT                   │ DRIFT    │ DETAILS                             │
  ├──────────────────────────┼─────────────────────────────┼──────────┼─────────────────────────────────────┤
  │ production-us-east-1     │ production-standard-v2.3.0  │ ✓ None   │ -                                   │
  │ production-us-west-2     │ production-standard-v2.3.0  │ ✓ None   │ -                                   │
  │ production-eu-west-1     │ production-standard-v2.3.0  │ ⚠ Config │ ingress-nginx replicas: 3→2         │
  │ staging-us-east-1        │ staging-standard-v2.1.0     │ ✓ None   │ -                                   │
  │ canary-us-east-1         │ production-standard-v2.4.0  │ ⚠ Behind │ Updating to v2.4.0 (in progress)    │
  └──────────────────────────┴─────────────────────────────┴──────────┴─────────────────────────────────────┘

By Status:
  No Drift:       15 clusters
  Config Drift:   2 clusters
  Version Behind: 1 cluster

# Compare ALL clusters against a specific blueprint (upgrade planning)
$ vela cluster drift --all --blueprint production-standard-v2.4.0

Comparing 18 clusters against: production-standard-v2.4.0

Upgrade Impact Analysis:
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

CLUSTERS ALREADY AT v2.4.0: 1
  - canary-us-east-1 (updating)

CLUSTERS NEEDING UPGRADE: 14
  From production-standard-v2.3.0 (12 clusters):
    Changes:
      - networking/ingress-nginx: 4.8.3 → 4.9.0
      - networking plane config: +use-gzip, +http2
    Impact: Low risk, minor version bump

  From production-standard-v2.2.0 (2 clusters):
    Changes:
      - networking/ingress-nginx: 4.7.0 → 4.9.0
      - security/cert-manager: 1.12.0 → 1.13.3
    Impact: Medium risk, multiple upgrades

CLUSTERS ON DIFFERENT BLUEPRINTS: 3
  - staging-us-east-1 (staging-standard) - Would switch blueprint families
  - dev-cluster-1 (dev-minimal) - Not comparable
  - dev-cluster-2 (dev-minimal) - Not comparable

Recommended Rollout Order:
  1. canary-us-east-1 (already in progress)
  2. staging-us-east-1 (staging tier)
  3. 12 clusters from v2.3.0 (low risk)
  4. 2 clusters from v2.2.0 (medium risk, needs review)

# Filter drift by plane
$ vela cluster drift production-us-east-1 --plane networking

Cluster: production-us-east-1
Plane: networking

  ┌─────────────────┬─────────────┬─────────────┬────────────────────────────────┐
  │ COMPONENT       │ CURRENT     │ EXPECTED    │ DRIFT                          │
  ├─────────────────┼─────────────┼─────────────┼────────────────────────────────┤
  │ ingress-nginx   │ 4.8.3       │ 4.8.3       │ ✓ Version match                │
  │                 │             │             │ ⚠ Config: replicas 5→3         │
  ├─────────────────┼─────────────┼─────────────┼────────────────────────────────┤
  │ cilium          │ 1.14.4      │ 1.14.4      │ ✓ No drift                     │
  ├─────────────────┼─────────────┼─────────────┼────────────────────────────────┤
  │ external-dns    │ 1.14.3      │ 1.14.3      │ ✓ No drift                     │
  └─────────────────┴─────────────┴─────────────┴────────────────────────────────┘

# Show what resources actually drifted
$ vela cluster drift production-eu-west-1 --show-resources

Cluster: production-eu-west-1
Blueprint: production-standard-v2.3.0
Status: Configuration Drift Detected

Drifted Resources:
  ┌────────────────────────────────────────────┬─────────────────────────┬─────────────────────┐
  │ RESOURCE                                   │ FIELD                   │ DRIFT               │
  ├────────────────────────────────────────────┼─────────────────────────┼─────────────────────┤
  │ Deployment/ingress-nginx-controller        │ spec.replicas           │ 3 → 2 (manual edit) │
  │ Deployment/ingress-nginx-controller        │ spec.template.spec.     │ 512Mi → 256Mi       │
  │                                            │ containers[0].resources │                     │
  │                                            │ .limits.memory          │                     │
  ├────────────────────────────────────────────┼─────────────────────────┼─────────────────────┤
  │ ConfigMap/ingress-nginx-controller         │ data.use-gzip           │ "true" → (deleted)  │
  └────────────────────────────────────────────┴─────────────────────────┴─────────────────────┘

Drift detected at: 2024-12-24T08:30:00Z
Likely cause: Manual kubectl edit or external controller

Actions:
  1. Remediate: vela cluster remediate production-eu-west-1
  2. Accept drift: vela cluster drift accept production-eu-west-1 --resource Deployment/ingress-nginx-controller
  3. Update blueprint: vela blueprint update production-standard --from-cluster production-eu-west-1

# Remediate drift
$ vela cluster remediate production-eu-west-1

Remediating drift on production-eu-west-1...
  ⟳ Deployment/ingress-nginx-controller: restoring spec.replicas to 3
  ⟳ Deployment/ingress-nginx-controller: restoring memory limit to 512Mi
  ⟳ ConfigMap/ingress-nginx-controller: restoring use-gzip setting
  ✓ All resources remediated

Verification:
  ✓ Deployment/ingress-nginx-controller: 3/3 replicas ready
  ✓ ConfigMap/ingress-nginx-controller: restored

# Remediate with dry-run
$ vela cluster remediate production-eu-west-1 --dry-run

DRY RUN - No changes will be made

Would remediate:
  - Deployment/ingress-nginx-controller:
      spec.replicas: 2 → 3
      spec.template.spec.containers[0].resources.limits.memory: 256Mi → 512Mi
  - ConfigMap/ingress-nginx-controller:
      data.use-gzip: (add) "true"

To apply these changes, run without --dry-run

# Accept intentional drift (exclude from future detection)
$ vela cluster drift accept production-eu-west-1 \
    --resource Deployment/ingress-nginx-controller \
    --field spec.replicas \
    --reason "Scaled down for cost optimization in EU region"

Drift exception created:
  Cluster:  production-eu-west-1
  Resource: Deployment/ingress-nginx-controller
  Field:    spec.replicas
  Reason:   Scaled down for cost optimization in EU region
  Created:  2024-12-24T10:20:00Z
  By:       admin@example.com

This field will be excluded from drift detection until the exception is removed.
To remove: vela cluster drift exceptions remove production-eu-west-1 --id exc-123

# List all drift exceptions
$ vela cluster drift exceptions --all

  ┌──────────────────────────┬─────────────────────────────────────┬────────────────────┬─────────────────────────────────────┐
  │ CLUSTER                  │ RESOURCE                            │ FIELD              │ REASON                              │
  ├──────────────────────────┼─────────────────────────────────────┼────────────────────┼─────────────────────────────────────┤
  │ production-eu-west-1     │ Deployment/ingress-nginx-controller │ spec.replicas      │ Cost optimization in EU             │
  │ staging-us-east-1        │ ConfigMap/prometheus-config         │ data.scrape_interval│ Faster scraping for testing        │
  └──────────────────────────┴─────────────────────────────────────┴────────────────────┴─────────────────────────────────────┘

# Export drift report for review/audit
$ vela cluster drift production-us-east-1 --blueprint production-standard-v2.4.0 --output json > drift-report.json

# Compare with Terraform state (for adopted clusters)
$ vela cluster drift production-legacy --include-terraform

Cluster: production-legacy
Mode: Adopted (with Terraform state tracking)

Kubernetes Drift:
  ✓ No drift from blueprint

Terraform Infrastructure Drift:
  ⚠ EKS cluster:
      - instance_types: ["m5.large"] → ["m5.xlarge"] (changed outside Terraform)
  ⚠ VPC:
      - No drift
  ⚠ Security Groups:
      - Ingress rule added: 0.0.0.0/0:443 (not in Terraform)

Actions:
  1. Import to Terraform: terraform import ...
  2. Accept infrastructure drift: vela cluster drift accept --terraform ...

# View cluster history
vela cluster history production-us-east-1
REVISION                       APPLIED AT            APPLIED BY                  STATUS
production-standard-v2.3.0     2024-12-24T08:00:00Z  rollout/ingress-upgrade     Succeeded
production-standard-v2.2.0     2024-12-20T08:00:00Z  rollout/security-patch      Succeeded
production-standard-v2.1.0     2024-12-15T08:00:00Z  manual                      Succeeded

# ============================================
# PLANE MANAGEMENT
# ============================================

vela plane list
NAME           CATEGORY        OWNER              VERSION     COMPONENTS   CLUSTERS
networking     networking      networking-team    v2.3.1      3            5
security       security        security-team      v1.8.0      2            5
observability  observability   platform-team      v3.1.0      2            5
storage        storage         storage-team       v1.2.0      2            3

vela plane show networking
Plane: networking
  Category: networking
  Owner:    networking-team
  Version:  networking-v2.3.1

Components:
  NAME            TYPE          VERSION   DESCRIPTION
  ingress-nginx   helm-release  4.8.3     NGINX Ingress Controller
  cilium          helm-release  1.14.4    eBPF-based CNI
  external-dns    helm-release  1.14.3    External DNS management

Policies:
  - health-check (health)
  - dependency-order (apply-order)

Outputs:
  - ingressClass: nginx
  - clusterDNS: cluster.example.com

Used By Blueprints:
  - production-standard (5 clusters)
  - staging-standard (2 clusters)

vela plane apply -f networking-plane.yaml
vela plane status networking
vela plane diff networking  # Show pending changes

# ============================================
# BLUEPRINT MANAGEMENT
# ============================================

vela blueprint list
NAME                 PLANES   CLUSTERS   LATEST REVISION              STATUS
production-standard  3        5          production-standard-v2.3.0   Running
staging-standard     2        2          staging-standard-v2.1.0      Running
dev-minimal          1        3          dev-minimal-v1.0.0           Running

vela blueprint show production-standard
Blueprint: production-standard
  Description: Standard production cluster configuration
  Revision:    production-standard-v2.3.0

Planes:
  NAME           REVISION             PATCHES
  networking     networking-v2.3.1    controller.replicaCount: 3
  security       security-v1.8.0      -
  observability  observability-v3.1.0 -

Clusters Using This Blueprint:
  NAME                    REVISION     STATUS
  production-us-east-1    v2.3.0       Synced
  production-us-west-2    v2.3.0       Synced
  production-eu-west-1    v2.3.0       Synced
  production-ap-south-1   v2.3.0       Synced
  production-ap-north-1   v2.3.0       Synced

vela blueprint apply -f blueprint.yaml
vela blueprint status production-standard
vela blueprint clusters production-standard

# ============================================
# ROLLOUT MANAGEMENT
# ============================================

vela rollout list
NAME                    BLUEPRINT            TARGET        STATUS        PROGRESS
ingress-upgrade-4.9.0   production-standard  v2.4.0        Progressing   10% (1/5 clusters)
security-patch-dec      production-standard  v2.3.1        Succeeded     100%

vela rollout create --blueprint production-standard --revision v2.4.0
vela rollout status ingress-upgrade-4.9.0
Rollout:   ingress-upgrade-4.9.0
Target:    production-standard-v2.4.0
Strategy:  canary-then-rest
Phase:     Paused, waiting for approval at step approve
Clusters:  1 of 5 updated

CLUSTER               STEP     STATUS    FROM     TO
production-canary     canary   Moved     v2.3.0   v2.4.0
production-us-east             Waiting   v2.3.0   v2.4.0
production-us-west             Waiting   v2.3.0   v2.4.0
production-eu-west             Waiting   v2.3.0   v2.4.0
production-ap-south            Waiting   v2.3.0   v2.4.0

vela rollout pause ingress-upgrade-4.9.0
vela rollout resume ingress-upgrade-4.9.0
vela rollout end ingress-upgrade-4.9.0      # leaves each cluster where it is
vela rollout history production-standard
```

### kubectl vela Plugin

The kubectl vela plugin provides seamless integration:

```bash
# All vela cluster commands work with kubectl
kubectl vela cluster list
kubectl vela cluster show production-us-east-1
kubectl vela plane list
kubectl vela blueprint show production-standard
kubectl vela rollout status ingress-upgrade-4.9.0

# Direct kubectl commands also work
kubectl get clusters -A
kubectl get clusterplanes -A
kubectl get clusterblueprints -A
kubectl get clusterrollouts -A
kubectl describe cluster production-us-east-1
```

---

## Appendix A: Backward Compatibility with cluster-gateway

For organizations currently using `vela cluster join` and cluster-gateway secrets, backward compatibility is provided through the optional `clusterGatewayRef` field.

### Migration Options

| Current State                            | Migration Path                                                          | Effort                     |
| ---------------------------------------- | ----------------------------------------------------------------------- | -------------------------- |
| Clusters joined via `vela cluster join`  | Create SpokeCluster CRD with `clusterGatewayRef` pointing to existing secret | Minimal                    |
| cluster-gateway secrets in `vela-system` | Use `clusterGatewayRef`, or migrate to `credential.secretRef`           | Optional                   |
| Custom cluster-gateway configurations    | Reference existing secrets OR migrate to cloud-native auth              | Choose based on preference |

### Example: Referencing Existing cluster-gateway Secret

```yaml
apiVersion: core.oam.dev/v1beta1
kind: SpokeCluster
metadata:
  name: my-existing-cluster
spec:
  mode: connect
  # Reference existing cluster-gateway secret
  clusterGatewayRef:
    name: my-existing-cluster # Same name as vela cluster join created
    namespace: vela-system
```

### Key Points

- **No forced migration**: Existing cluster-gateway secrets continue to work
- **Incremental adoption**: Teams can migrate clusters at their own pace
- **Future-proof**: New clusters should use `credential` options (inline, secretRef, cloudProvider)

---

## References

- [OAM Spec](https://github.com/oam-dev/spec)
- [KubeVela Application CRD](https://kubevela.io/docs/core-concepts/application)
- [Argo Rollouts](https://argoproj.github.io/argo-rollouts/)
- [Flux HelmRelease](https://fluxcd.io/flux/components/helm/)
- [Crossplane Compositions](https://docs.crossplane.io/latest/concepts/compositions/)
- [Platform Engineering](https://platformengineering.org/platform-tooling)

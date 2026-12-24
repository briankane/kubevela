# Design 03: Permission Components

**Status:** Two `ComponentDefinition`s that KubeVela ships. They are the permission model of [KEP-2.15](../README.md) as ordinary Kubernetes objects, and nothing in the controller depends on them.

**Companion to:** [KEP-2.15](../README.md), in particular [Permissions](../README.md#permissions) and [Declaring what a template needs](../README.md#declaring-what-a-template-needs-without-minting-it). Worked scenarios are in [Design 02](./02-permission-scenarios.md).

> **TL;DR**
> - `operation-permissions` makes the account an operation runs as. `operation-access` says who may run it, or approve it.
> - Three subjects end up holding three separate sets of permissions: the template's author, the operator and the account.
> - An Application outside `vela-system` can give an account access to its own namespace and no other, and can grant nobody access to a template.
> - Where projects and Tenants are in use, their roles already say who may run what. `operation-access` is for a hub without them, or for a grant that fits no role.

## Why two components

| | `operation-permissions` | `operation-access` |
|---|---|---|
| Answers | what may this operation do | who may run it, and against what |
| Makes | the `ServiceAccount`, a `Role` in each namespace, the `use` grant | one `Role` in the namespace operated on |
| Owned by | whoever writes the runbook | whoever keeps the on-call rota |
| Changes when | a runbook needs a new API | somebody joins the rota |
| Applied in | the template's namespace | `vela-system` |

Rolling them into one would tie a rota change to a re-review of what the account may touch.

## `operation-permissions`

| Property | | |
|---|---|---|
| `serviceAccountName` | optional | What `runAs.serviceAccountName` says. The component's name if left out |
| `namespaces` | required | Where it may do this. A `Role` and `RoleBinding` go in each |
| `rules` | required | What it may do, written as the template's `runAs.requires` is |
| `templateAuthors` | optional | Who may write a template that names it. They get the `use` verb and nothing else |

`namespaces` is the bounded alternative to a `ClusterRole`. A namespace that isn't listed refuses the operation, and there is no way to ask for all of them.

It belongs on the hub, beside the template. In the clusters an operation reaches, its steps have KubeVela's own access, or the project's.

## `operation-access`

| Property | | |
|---|---|---|
| `namespace` | required | Where the Applications are, and the Operations are created |
| `subjects` | required | Groups, users or ServiceAccounts |
| `templates` | optional | The templates they may run, by namespace. `vela-system` if none is given |
| `applications` | optional | Against which Applications. Every one in the namespace if left out |
| `clusters` | optional | In which clusters. Every one if left out |
| `allowIrreversible` | `false` | Whether a template with an `Irreversible` step is included |
| `approves` | optional | The templates whose Operations they may approve |

One of `templates` and `approves` is needed. Approvers are usually other people than operators, so usually a component of their own, and one with `approves` alone can start nothing.

**It all goes in one namespace, the one operated on.** `invoke` and `approve` are asked there, on the template's qualified name, `vela-system.s3-backup`. So the same person can run a template against one project and not another, and nothing is written beside the template. KEP-2.37 names definitions the same way.

**An empty list grants none.** That goes for templates, Applications and clusters alike. An empty `resourceNames` means everything to Kubernetes, so the rule is left out instead.

**Clusters are asked about too.** An Operation needs `operate` on every cluster it runs in, so leaving `clusters` out has to mean every one, or a grant would let nobody do anything.

## Both, for one runbook

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata:
  name: payments-operations
  namespace: vela-system
spec:
  components:
    - name: op-backup
      type: operation-permissions
      properties:
        namespaces: [payments-prod]
        rules:
          - {apiGroups: [""], resources: [secrets], verbs: [get]}
          - {apiGroups: ["batch"], resources: [jobs], verbs: [create, get, list]}
        templateAuthors:
          - {kind: Group, name: platform-engineers}

    - name: payments-oncall
      type: operation-access
      properties:
        namespace: payments-prod
        subjects:
          - {kind: Group, name: payments-oncall}
        applications: [payments]
        templates:
          - {names: [s3-backup, restart-workload]}
```

```
vela-system                                    payments-prod
├── ServiceAccount/op-backup                    ├── Role/operation-op-backup
│     no permissions of its own                 │     get secrets, create jobs
├── Role/use-op-backup                          ├── RoleBinding/operation-op-backup
│     serviceaccounts/op-backup: [use]          │     subject: vela-system/op-backup
└── RoleBinding/use-op-backup                   ├── Role/operations-payments-oncall
      subject: Group/platform-engineers         │     vela-system.s3-backup,
                                                │     vela-system.restart-workload: [invoke]
                                                │     applications/payments: [get, operate]
                                                │     every cluster: [operate]
                                                │     operations: create, read, delete, and ask
                                                └── RoleBinding/operations-payments-oncall
                                                      subject: Group/payments-oncall
```

`platform-engineers` can name `op-backup` in a template and can't create a Job. `payments-oncall` can run `s3-backup` against `payments` and holds nothing that mentions `op-backup`. `op-backup` can create Jobs, and nobody logs in as it. Deleting the Application removes the lot.

## What stops somebody granting themselves more

Kubernetes stops anyone creating a `Role` that grants more than they hold. That binds whoever applies the Application only when KubeVela applies it as them, which is so in a project, or with `authentication.enabled` on. Otherwise KubeVela applies with its own access, and the check never bites. So the components refuse it themselves:

| An Application outside `vela-system` | |
|---|---|
| `operation-permissions` for its own namespace | Allowed |
| for another namespace | Refused |
| with `escalate`, `bind` or `impersonate`, or `*` on roles, accounts or everything | Refused, as the `service-account` trait does |
| `operation-access` at all | Refused |

This closes the way through these two components only. Somebody who may apply any object at all through KubeVela can write the same `Role` by hand, which is true with or without Operations, and is what [authentication](../README.md#permissions) or a project is for.

## Ways to run it

| Model | How |
|---|---|
| Projects and Tenants | their members' roles say who may run what; `operation-permissions` for the accounts |
| The platform team grants | both components in `vela-system`, and teams ask for changes |
| Locked down by procedure | names everywhere, and `requireDirectGrant` on the templates that warrant it |

## Left out

- **Granting by label rather than by name**, so that a crate's new template is picked up. It would take away the review that naming forces. With KEP-2.37 there are roles by module, category and impact for it.
- **`resourceNames` on creating Operations.** Kubernetes can't apply it to a create, since the name isn't known when it asks.

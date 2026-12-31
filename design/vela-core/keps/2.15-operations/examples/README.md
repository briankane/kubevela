# KEP-2.15 examples

The manifests the prototype was tested with, as they were. [Tests](../tests.md) says which test applies which.

| Folder | For |
|---|---|
| [one-hub](one-hub/) | a hub with no Tenants. `vela-system/` has the templates, steps and account; `app.yaml` the target; `operation.yaml` a run of it. `addon-mover` and `addon-broker.yaml` are for the addon hooks |
| [tenants](tenants/) | a hub with Tenants and a joined cluster called `spoke`. Apply `base.yaml` and `projects.yaml` first, then the one to try |
| [clusters](clusters/) | a hub with the Cluster KEP's prototype. Apply them in order, `3-cluster.yaml` between the two versions of the blueprint |

| To see | Look at |
|---|---|
| The smallest template and run | `one-hub/vela-system/operationtemplate.yaml`, `one-hub/operation.yaml` |
| Data passed from one step to the next | `one-hub/vela-system/operationtemplate-io.yaml` |
| Children, one for each component | `tenants/operation-dispatch.yaml` |
| A failover with two approvals | `tenants/operation-failover.yaml` |
| A loop, and running one pass again | `tenants/operation-loop.yaml` |
| A migration between two crates, with its data | `tenants/operation-migration.yaml` |
| The target left alone while a run changes it | `tenants/operation-pause.yaml` |
| A backup before an Application, or a component, goes | `tenants/operation-app-removal.yaml`, `tenants/operation-component-removal.yaml` |
| Off-boarding a Tenant, and what runs before its blueprint moves | `tenants/operation-removal.yaml`, `tenants/operation-tenant-upgrade.yaml` |
| A step that reaches another cluster | `tenants/operation-reach.yaml` |

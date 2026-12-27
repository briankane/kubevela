> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.9: Application Templates (`ApplicationTemplate`)

**Status:** Drafting (Not ready for consumption)
**Parent:** [vNext Roadmap](../README.md)
**Builds on:** KEP-2.36 (Tenants, projects, attributes), KEP-2.37 (one access model). Both are optional: without them a
template is for the whole hub and "project" below means a namespace.

An `ApplicationTemplate` is a ready-made Application: a few components behind a short form, with a version, a readme and an
icon. A platform team publishes one, a team picks it from a library, fills in the form and gets an Application of its
own. It is written as a folder of files, as an addon is.

## Motivation

A team that wants a Redis, a preview environment or a standard web service has two choices today: write the whole
Application, or copy one. Definitions cover one component or trait each, and nothing covers the set of them.

An addon looks like the answer, since it is parameterised, versioned and has a form. It is made for something else:

| | Addon | Application template |
|---|---|---|
| For | extending the Platform: operators, CRDs, definitions | an app a team runs |
| Installed by | the Platform | a team, for itself |
| Runs as | KubeVela | the project |
| How many | one a hub | as many as wanted, or one if the template says so |
| Lives in | `vela-system` | the project's namespace |

They work together: an addon can carry templates, so the Redis addon installs the operator and brings a `redis` template
that uses it.

### Goals

- A platform team, or a Tenant's admins, publish a versioned template; teams install it with a few parameters.
- An install does no more than its project may.
- A template says whether it may be installed once or many times, and which Tenants it is for.
- An install stays on a version, or follows new ones, as whoever installs it chooses.

### Non-Goals

- Installing operators, CRDs or definitions. That is an addon.
- Setting something up for every Tenant without being asked. That is a TenantBlueprint (KEP-2.36).
- Adding components beside a template's in one Application. They go in another Application.
- Installing straight from a registry. A template is published to the hub first, so the Platform chooses what teams see.
- Enabling an addon or changing a blueprint to meet what a template needs. It says what is missing and stops there.

## Writing a template

```
redis/
  metadata.yaml       # name, version, what it is, how many, who for
  parameter.cue       # what can be set, with +ui: hints
  template.cue        # components, policies, workflow, triggers
  README.md           # shown in the library
  NOTES.cue           # optional, shown after an install
  icon.svg            # optional, or a URL in metadata.yaml
  redis_test.cue      # optional, vela template test
```

Any other `.cue` file at the top of the folder is part of the same package, so a long template can be split up.

```yaml
# metadata.yaml
name: redis
version: 1.2.0
title: Redis
description: A small Redis cache
category: database
tags: [cache]
instances: Many                       # Many | OnePerProject | OnePerTenant
tenants:                              # leave out for every Tenant that is granted it
  matchAttributes: {tier: [standard, regulated]}
requires:                             # what has to be there already
  vela: ">=1.13"
  addons: [{name: redis-operator, version: ">=2.0"}]
  definitions: [{kind: component, name: redis-cluster, version: ">=1.2 <2"}]
```

```cue
// parameter.cue
parameter: {
	// +usage=Memory for the cache
	// +ui:label=Memory
	memory: *"1Gi" | "2Gi" | "4Gi"
	// +usage=Keep a copy on disk
	persistent: *false | bool
}
```

```cue
// template.cue
output: {
	components: [{
		name: "redis"
		type: "redis-cluster"
		properties: {
			memory: parameter.memory
			if parameter.persistent {storage: "10Gi"}
		}
	}]
}
```

`output` holds `components`, `policies`, `workflow`, `sources`, `triggers`, and `metadata.labels` and `metadata.annotations` for the
Application. A label the team sets on its own Application wins over the template's.

| Read by a template | Is |
|---|---|
| `parameter` | what the install sets |
| `context.install.name` | the Application's name |
| `context.install.uniqueName` | a name no other install on the hub has ([Names](#names)) |
| `context.install.previousVersion` | the version it is upgrading from, empty on an install |
| `context.tenant`, `context.project` | with their attributes, as every render has them |

**A template never takes a password.** An Application keeps its parameters in plain text, so a credential is a Config, made from a
ConfigTemplate, and the parameter holds its name:

```cue
// +usage=The user name and password it is made with
// +ui:optionsFrom=configs:db-login
login: string
```

The form lists the project's Configs of that template and makes a new one, and VelaUX and `vela template install` send the one chosen to wherever the install runs.
`vela template lint`, `push` and `publish` refuse a parameter with `+ui:type=Password`.

A template renders on the hub, the same way each time: it may use CueX packages that only read or compute, and
none that writes. A component of type `addon` or `crate` is refused, since those extend the Platform.

### Tests

A folder's `*_test.cue` files say what the template makes of its parameters. `vela template test` runs them with no cluster, as `vela def
test` does.

```cue
import "vela/test"

"a copy on disk": test.#TemplateRender & {
	context: install: name: "cache"
	parameter: persistent: true
	expect: components: redis: properties: {memory: "1Gi", storage: "10Gi"}
}

"a size that is not offered": test.#TemplateRender & {
	parameter: memory: "3Gi"
	expect: error: =~"parameter.memory"
}
```

`expect` holds `components`, `policies`, `sources` and `triggers`, each by name, and `workflow`. It stops there: what a component makes is
for its definition's own tests. A template's tests stay in its folder; a registry's package and the hub's version leave them out.

### Registries

A registry is where templates are shared. The hub is where the Platform decides which of them its teams may use.

```
folder ── vela template push ──> Git, Helm or OCI registry
                                        │  vela template publish catalog/redis --version 1.2.0
                                        ▼
                        the hub: what it requires is checked, then ApplicationTemplateRevision
                                        ▼
                                a project's Library ──> install
```

- **They are the registries addons and crates use**, read and signed in to by the same code. `push` goes to Helm and OCI; a Git
  registry is written to with Git. An OSS bucket keeps no versions, so it holds no templates.
- **A template's package is `app-template-<name>`**, so an addon and a template can both be called `redis` in one registry, and nothing
  that lists addons offers a template as one.

| Registry | `redis` 1.2.0 is |
|---|---|
| OCI | `<registry>/app-template-redis:1.2.0` |
| Helm | the chart `app-template-redis` at 1.2.0, a library chart, which Helm will not install |
| Git | the folder `<path>/app-template-redis` at the tag `app-template-redis-1.2.0` |

- **Listing a registry** works for Git, Helm, and the OCI registries that can list what they hold. GHCR, Docker Hub and ECR cannot, so
  there a template is read by its name.
- **With no `--version`, the newest release is read**, never a pre-release. The version in `metadata.yaml` must be the one asked
  for, so a Git tag that got ahead of its folder is refused.
- **A new version in a registry reaches nobody** until it is published to the hub, whatever range an install follows.
- **A package holds no definition revisions.** `redis-cluster@v3` counts the changes made on one hub, and is something else on
  another. It says what it needs as version ranges, and each hub records what it resolved them to.

### Publishing

`vela template publish` takes a folder, or a template in a registry, and makes one `ApplicationTemplate` of it. `vela template
package ./redis` writes the same object as YAML for a Git repository.

```yaml
apiVersion: core.oam.dev/v1alpha1
kind: ApplicationTemplate
metadata:
  name: redis
  namespace: vela-system
  annotations: {template.oam.dev/publishVersion: "1.2.0"}   # makes ApplicationTemplateRevision redis-v1.2.0
spec:
  title: Redis
  description: A small Redis cache
  category: database
  instances: Many
  tenants: {matchAttributes: {tier: [standard, regulated]}}
  files: {parameter.cue: "...", template.cue: "...", README.md: "...", NOTES.cue: "..."}
```

| Rule | Means |
|---|---|
| **A version never changes** | It is an `ApplicationTemplateRevision`. The same version with other content is refused. With no `publishVersion` the template is a draft, which nothing can install. |
| **Only KubeVela makes one** | An admission policy in the chart refuses a revision from anyone but vela-core, so none skips these checks. Restoring revisions from a backup needs `applicationTemplates.protectVersions=false` first. |
| **Its definitions are fixed with it** | Publishing records the revision of every definition it can use, so an upgraded definition reaches an install with a new template version. One naming a type its home may not `use` is refused. |
| **In use, it stays** | A revision an install, a retained ApplicationRevision or another template names is not deleted. Others are collected past the newest ten. |
| **What it requires is there** | Checked before a revision is made ([What it requires](#what-it-requires)). |
| **Its tests pass first** | `vela template publish` and `push` run a folder's tests, and `vela template lint` renders it with its defaults. |
| **What it opens up is said** | `vela template publish` lists the definitions its installs use with the home's rights, since a project needs no grant on those itself. |
| **A parameter reaches no other type** | Rendering refuses a component, trait, policy, step, source, trigger or action of a type that `requires.definitions` does not list, KubeVela's built-in ones aside. A parameter can choose among those, and nothing else. |

### What it requires

```yaml
requires:
  vela: ">=1.13"
  addons:        [{name: redis-operator, version: ">=2.0"}]
  definitions:   [{kind: component, name: redis-cluster, version: ">=1.2 <2"}]
  tenantPlanes:  [{name: log-index, version: ">=1.1 <2"}]
  clusterPlanes: [{name: networking, version: ">=3.0 <4"}]
```

| Requirement | Checked against | When |
|---|---|---|
| `vela`, `addons`, `definitions` | the hub | Publishing. One that is not met is not published, and says what is missing. |
| `tenantPlanes` | the planes set up for the project's Tenant, by the blueprint it follows or one above it does | Installing and upgrading |
| `clusterPlanes` | every cluster the install goes to: the version it runs, and that it is healthy | Installing, upgrading, and each deploy |

- **Planes, not blueprints.** A blueprint is one hub's bundle. Requiring one would refuse a Tenant following another blueprint with the
  same plane, mean nothing on the next hub, and move with every plane it holds.
- **Every definition it uses is listed.** `vela template lint` fails on one that is not, as rendering does. One with no version of its own is listed by
  name, and lint warns that only rendering can check it.
- **Triggers list what they use too**, as kinds `trigger` (a `TriggerDefinition`) and `action` (an `ActionDefinition`). These have no versions, so they take
  no range and are not pinned: an install uses them as they are. A hub with triggers turned off does not publish a template that has any.
- **A version in range can still not fit**, so publishing also renders the defaults and the test cases against the hub's own definitions.
- **Publishing cannot settle the planes**, as Tenants and clusters differ. It says how far the template reaches: "Fits 14 of 20
  Tenants, 6 of 8 clusters".
- **What is missing is shown**, in the library and when an install is refused: "Needs networking 3.0 on `prod-eu`". A project is told of
  no cluster that it may not deploy to. This is unlike a filter, which hides the template.
- **All of the clusters or none.** Where a selector picks five and one lacks the plane, the deploy is held and names that one.
- **What runs goes on running.** If something required is later removed or goes out of range, installs are reported and their next
  deploy is held. Planning a blueprint rollout lists the installs it would leave short.

A template that needs a Postgres, whoever provides it, should ask for that and not for a plane. `requires.capabilities` is kept for
it, once KEP-2.34 has capabilities.

### One template from another

A platform often wants the same thing with some choices made. `extends` takes another template at one version and fixes
values in it, which then leave the form:

```yaml
# metadata.yaml, with no template.cue
name: redis-small
version: 1.0.0
extends: {name: redis, version: 1.2.0, values: {memory: 1Gi}}
```

It has its own name, readme, filter, `instances` and grants. A team that is granted `redis-small` need not be granted, or
told of, `redis`.

## Who owns what

| | Lives in | Who manages it |
|---|---|---|
| **A Platform template** | `vela-system` | Platform authors, or an addon that carries it |
| **A Tenant's template** | the Tenant's namespace, `vela-tenant-<tenant>` | the Tenant's admins, and whoever they let author there, where the Tenant's `localDefinitions` has the kind `template` |
| **An install** | the project's namespace, as an Application | the project's people. The Tenant's admins see every install across its projects. |

A name is looked for in the project's Tenant, then in each Tenant above, then in `vela-system`, as a definition's is.

**From an addon.** An addon's `templates/<name>/` folders are published to `vela-system` when it is enabled, each at the version in
its own `metadata.yaml`. Disabling an addon whose templates have installs is refused, as it is for its definitions.

### Who may install it

Two things decide it, and both must hold:

| | Decides | Set by |
|---|---|---|
| **A grant** | who may | `use` on `applicationtemplates/<home>.<name>`, through a role such as `vela:templates:vela-system.redis`, `vela:templates:category:database` or `vela:templates:all`, granted down through Tenants as any other (KEP-2.37). A Tenant's own templates are its projects' to use. |
| **A filter** | who it is meant for | `tenants.matchAttributes`: every key must be an attribute of the Tenant, its ancestors' included, with one of the values |

A filter only ever narrows. It is checked when an Application is admitted, not just when the library is drawn, but it gives nobody
anything: that takes a grant. A template a project may not install, for either reason, is not listed and is refused as
one that does not exist.

The filter and `instances` are read from the newest published version, whatever version is being installed. If either
changes, or a grant goes, installs already there carry on and are reported.

### What an install can do

| | Runs as |
|---|---|
| **The template's use of definitions** | the template's home, as a definition's calls do. A project needs `use` on the template and not on what is inside it. |
| **Everything the install applies** | the project. A cluster-scoped object, or a namespace the project may not reach, is refused as it is for any of its Applications. |

A project's people see an install's components by name and the objects it made. The components' types are in the ApplicationRevision,
which whoever may read an Application's revisions can read.

## Installing one

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: cache, namespace: payments-api}
spec:
  template: {name: redis, version: 1.x}
  parameters: {memory: 2Gi}
```

```
vela template install redis --project payments/api --name cache --version 1.x --set memory=2Gi
```

| Field | Means |
|---|---|
| `spec.template.name` | the template |
| `spec.template.namespace` | its home. Left out, the nearest of that name is used, and recorded in the status. |
| `spec.template.version` | required: an exact version, or a range ([Upgrades](#upgrades)) |
| `spec.parameters` | checked against the template's `parameter` on admission |
| `spec.policies` | placement alone: `topology` policies. Anything else is the template's. |
| `spec.triggers` | the team's own, beside the template's ([Triggers](#triggers)) |

`components`, `workflow` and `sources` beside `template` are refused. `components` becomes optional in the CRD, with a rule that
an Application has one of the two.

The controller renders the template, and what comes out is reconciled as an Application written by hand is: same workflow, health,
revisions, garbage collection and rollback. The ApplicationRevision holds the rendered spec, the template revision and the
parameters, so a rollback needs nothing that has since changed.

#### Triggers

A template can make triggers (KEP-2.39), with a parameter for whatever a team may change:

```cue
// triggers.cue
output: triggers: [
	if parameter.refresh.enabled {
		{
			name: "refresh"
			source: {type: "cronjob", properties: schedule: parameter.refresh.schedule}
			action: type: "restart-workflow"
		}
	},
]
```

A team adds its own in `spec.triggers`, and they follow the template's.

| Rule | How it holds |
|---|---|
| **Names are shared** | A trigger with the name of one the template makes is refused. A new version that takes a name the team uses does not render until the team renames theirs. |
| **The template's are the template's** | A team cannot suspend or change one, except by a parameter the author gives. `vela trigger suspend` says so. |
| **Same limits as any trigger** | Checked on admission. Each runs as its Application, in its own namespace. |
| **Access** | Whoever installs needs no access to the actions a template's triggers run, as with its definitions, and does need it for those they add. |
| **A rollback puts back only the team's** | The ApplicationRevision holds both, with `fromTemplate` on the template's. Nobody may write that field in an Application. |
| **They outlive a template that stops rendering** | The triggers that run go on running, as what is deployed does. |

**Where it goes** is the team's choice, not the template's. With no `topology` policy it goes to the project's default environment. A template with
a workflow of its own names the placements it expects, and an install must bring a `topology` policy for each:

```yaml
# metadata.yaml
placements: [staging, prod]
```

A template that names a cluster or a namespace itself is refused at publish.

### Names

A project's namespace is already `<tenant>-<project>`, so an install inside it needs no prefix: `cache` in `payments-api`
cannot meet `cache` in `payments-batch`. Things outside the namespace do need one, such as a bucket, a DNS record or a Grafana
folder. `context.install.uniqueName` is for those: `payments-api-cache-x7k2f`.

- **It ends in a hash of the namespace and name.** Without it `cache` in `payments-api` and `api-cache` in `payments` would both be
  `payments-api-cache`.
- **It is at most 53 characters**, which leaves room for a suffix in a DNS label. A longer one is cut before the hash.
- **It never changes.** It is recorded on the Application when it is installed, so a project that moves to another Tenant keeps
  its bucket.

### One or many

| `instances` | Means | How it is held |
|---|---|---|
| `Many` | A project installs it as often as it likes, under names it chooses. The default. | |
| `OnePerProject` | One in each project. | The Application must have the template's name, so the API server refuses a second. |
| `OnePerTenant` | One project of the Tenant has it, for something shared such as a message broker. | A claim in the Tenant's namespace, named for the template and written before anything is rendered. |

For `OnePerTenant`:

- The Tenant is the project's own. A child Tenant has one of its own.
- A second install is refused when it is admitted. If two arrive together, one gets the claim and the other shows
  `TemplateReady=False` (`AlreadyInstalled`). Both messages name the project that has it only to someone who may see that project.
- The claim goes when the Application has gone, after what it made. Moving a project to a Tenant that already has one is refused.
- Something every Tenant should have without asking belongs in a TenantBlueprint instead.

Publishing a version that lowers `instances` leaves the installs there as they are. No new ones are allowed until there are few enough.

### Upgrades

The version decides whether an install stays put or follows. A team that wants staging first follows a range there and keeps an
exact version in production; the Platform has no way to order everybody's installs, which could be added to the template
later without changing them.


| `version` | Means |
|---|---|
| `1.2.0` | Stays on 1.2.0 until somebody changes it. The library says when a newer one is out. |
| `1.x`, `~1.2`, `>=1.2 <3` | Takes the newest published version in the range. |

The library and CLI ask, with staying put as the default, and offer the current major (`1.x`) as the range. A GitOps tool sees no
drift either way: the controller never writes the version it chose into `spec`, only into `status.template`.

| When following | Means |
|---|---|
| **It is an ordinary rollout** | A new ApplicationRevision, through the Application's workflow, so approval and suspend steps hold as they do for any change. |
| **Prereleases are not followed** | Unless the range names one, as `>=2.0.0-beta.1` does. |
| **It never goes down** | If the version it runs is withdrawn it stays there, and says so. |
| **One that does not fit is held** | Where the parameters no longer pass, a needed placement is missing, something it requires is not there or it does not render, the install stays as it is with `TemplateUpgradeHeld` and the reason. |
| **One that turns out unhealthy** | Is reported and left where it is, as for any Application. It is not rolled back by itself. |
| **Not all at once** | Installs of one template are taken a few at a time, so publishing a version does not re-render a hub of 2,000 Applications together. |
| **An Application that sets `publishVersion`** | Looks for a new version only when that annotation changes, as it does for everything else. |

A rollback goes to an earlier ApplicationRevision, template version included. In VelaUX, Settings opens with that revision's version and
values and shows what changes before it is saved. One that follows a range stays there until a version newer
than the one it left is published, so it does not upgrade straight back into the problem.

### Status

```yaml
status:
  template:
    name: redis
    namespace: vela-system
    version: 1.2.0
    revision: redis-v1.2.0
    available: 2.0.0                 # the newest published, where it is newer
  conditions:
    - {type: TemplateReady, status: "True", reason: Rendered}
    - {type: TemplateUpgradeHeld, status: "False", reason: UpToDate}
```

## In VelaUX

| Page | Shows |
|---|---|
| **Library**, in a project | The templates it may install, by category, with icon and search. Opening one gives its readme, versions and **Install**: a name, where it goes, which versions to take, and the form. One that is `OnePerTenant` and taken shows where it is, if the person may know. |
| **An install's Application page** | The template and version, **Update Available**, and the form in place of the component editor. Graphs, logs and rollback are the same as for any Application. |
| **Tenant Settings, Templates** | The Tenant's own templates, and every install across its projects. |
| **Extension, Templates**, for the Platform | Every template, its versions, who is granted it, and how many installs are on each version. It publishes a version from a registry, first listing the definitions installers will use and anything the hub lacks, and grants a template to a Tenant. What is installed is shown to platform admins only. |

## In the CLI

| Command | Does |
|---|---|
| `vela template init`, `lint`, `test` | Start, check and test a folder, with no cluster |
| `vela template push` | Put it in a Helm or OCI registry |
| `vela template publish`, `package` | Publish it to the hub, from a folder or a registry, or write the object as YAML |
| `vela template list`, `show` | The templates on the hub, by words or `--category`, or with `--registry` in a registry; and one's needs, parameters and readme |
| `vela template install`, `upgrade` | Write the Application, or change its version and parameters, with `--dry-run` to see what would change |
| `vela template installs` | What is made from templates in a project or in all of them, and with `--outdated` what has a newer version |

In a terminal, `install` and `upgrade` ask for what they were not told: the project, the template, where it goes, and its parameters in the
form VelaUX draws. They show what it makes or changes and ask before writing, then follow it until it is healthy. A password is never shown.
In a script, or with `--no-input`, nothing is asked: a parameter that is needed and not given is refused before the hub is called.

`--to` says where an install goes, as a cluster or `<cluster>.<namespace>`, and may be repeated. `--wait` makes how it went the exit
code: 0 healthy, 1 failed or out of time, 4 waiting for approval, 5 suspended. A template the project was not granted exits 3.

An upgrade keeps the parameters it is not told to change, and `--set name=null` takes one out. It goes to the newest release unless
`--version` names one, never down unless told to. For an Application that sets `publishVersion` it asks for the new one, since nothing
is deployed until that changes.

Somebody with a role in a project and nothing in the hub's own namespace reads templates through the core API server (KEP-2.38), and the
commands above work for them the same:

| Request | Answers |
|---|---|
| `list` `templates.vela.oam.dev` in the project's namespace | The templates the project may install: name, versions, title, description, category, tags, icon and what grants it |
| `get` `<home>.<name>`, or `<home>.<name>-v<version>` for one version | The same with its parameter schema, the form for it and its readme, never its CUE or the definitions it uses. One the project may not install is not found. |
| `create` a `render` of an Application with `spec.template` | The objects it would make, which is what an upgrade's `--dry-run` compares |

`vela delete` removes an install, as it does any Application.

## Application parameters

`spec.parameters` holds values an Application's parts share, such as a region, a tier or a cost centre. For an Application from a
template it is the template's `parameter`, checked against it, and every property is rendered in CUE, so `parameter.*` is all a template needs.

### Without a template

Non-templated Applications also accept `spec.parameters` as a free-form map. Property values may reference parameters via `fromParameter`, an explicit substitution directive that sits inline within `properties`:

```yaml
apiVersion: core.oam.dev/v1beta1
kind: Application
spec:
  parameters:
    region: us-west-2
    tier: production
    enableMultiAz: true

  components:
    - name: my-db
      type: aws-rds
      properties:
        # regular value, no substitution
        instanceClass: db.t3.medium
        # fromParameter resolves before Definition rendering
        region:
          fromParameter: region
        multiAz:
          fromParameter: enableMultiAz

    - name: my-cache
      type: elasticache
      properties:
        region:
          fromParameter: region
        tier:
          fromParameter: tier
```

The Application controller resolves all `fromParameter` references before handing properties to the Definition renderer. If a referenced key is absent from `spec.parameters`, the controller surfaces a validation error at reconcile time with a clear message identifying the missing key.

`fromParameter` is valid within `properties` at any depth, including nested objects and array entries. It is not valid as a map key, only as a value.

#### In Operations

`spec.parameters` is available in Operations via `context.appParams`. For templated Applications with a known schema, `OperationDefinition` authors may declare `requiredAppDefinition` to rely on specific keys safely. For non-templated Applications, authors should use CUE defaults (`context.appParams.region | "us-east-1"`) or declare dependencies explicitly in the Operation's own `parameter{}` schema and have callers wire them via `fromParameter` or explicit values.

`fromParameter` is not available in `OperationDefinition` templates; Operations use `context.appParams` directly.

Captured as part of `KEP-2.3: Hub application-controller integration`.

## Relationship to other KEPs

| KEP | |
|---|---|
| 2.3 Hub controller | Renders `spec.template` before anything else it does with an Application. |
| 2.10, 2.40 Compositions | A composition is one component made of others, used inside an Application. A template is the Application. |
| 2.11 Definition testing | `vela template test` runs the same cases against a rendered Application. |
| 2.13 Addons | An addon carries `templates/`. A template is never an addon's install. |
| 2.15 Operations | An `OperationTemplate` is the same idea for a procedure. The two should share a file layout and publishing rules where they can. |
| 2.22 Multi-instance addons | Its `tenant-infra` case is a blueprint and its per-team `aws-s3` case is a template with `Many`, so what is left of it is an addon the Platform itself installs twice. |
| 2.32 One crate model | A crate can carry templates as it does definitions, once an addon is one. |
| 2.34 Addon interfaces | Capabilities, for `requires.capabilities`. |
| 2.36 Tenants and projects | Attributes for the filter, the Tenant's namespace as a home, `template` as a kind in `localDefinitions`, and the TenantPlanes that `requires` names. |
| Cluster infrastructure (draft) | The ClusterPlanes that `requires` names, with the version and health each cluster reports. |
| 2.37 One access model | `applicationtemplates` as a thing with `use`, and the `vela:templates:*` roles. |
| 2.38 Core API server | A `templates` view, and `renders` that take an Application made from a template. |
| 2.39 Application triggers | What a template's `triggers` and an install's own are made of. |

This replaces the earlier draft's `ApplicationDefinition`, a single CUE file named by `spec.definition`.

## Milestones

| # | Piece | Size |
|---|---|---|
| 1 | `ApplicationTemplate`, its revisions, `requires` on the hub (`vela`, `addons`, `definitions`), pinned definitions, collection | M |
| 2 | `spec.template` and `spec.parameters`: render, admission, revision, status, rollback | L |
| 3 | `vela template`, the folder format, lint and tests | M |
| 4 | Registries: Git, Helm and OCI | M |
| 5 | `instances`, the Tenant claim, `uniqueName` | M |
| 6 | Version ranges: following, holding, pacing | M |
| 7 | `extends` | S |
| 8 | Grants, filters and Tenants' own templates (after KEP-2.36 and 2.37) | M |
| 9 | `requires.tenantPlanes` (after KEP-2.36), then `requires.clusterPlanes` (after cluster infrastructure) | M |
| 10 | Addons carrying `templates/`, and the first ones in the catalog: Redis, Postgres on CloudNativePG, a preview environment | M |
| 11 | VelaUX: Library, the install page, Tenant and Platform lists | L |
| 12 | Docs | M |

## Open questions

1. **Size.** The files are in one object, which etcd limits to about 1.5 MB. Images in a readme would have to be links. Is that enough?
2. **Turning an existing Application into an install.** Setting `spec.template` on one whose components have the same names could adopt what is there.
   Useful for a team moving to a template, and easy to get wrong.

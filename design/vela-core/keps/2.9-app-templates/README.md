# KEP-2.9: Application Templates (`ApplicationTemplate`)

**Status:** partly built, on branches. Nothing is merged or released. [What is built](#what-is-built) says which parts.
**Parent:** [vNext Roadmap](../README.md)
**Builds on:** KEP-2.36 (Tenants and projects), KEP-2.37 (one access model) and KEP-2.38 (the core API server). All three are optional: without them a template is for
the whole hub, and "project" below means a namespace.

An `ApplicationTemplate` is a ready-made Application: a few components behind a short form, with a version, a readme and an icon. A platform team publishes one. A team picks it
from a library, fills in the form and gets an Application of its own.

| Page | Has |
|---|---|
| This one | What it is for, how it fits together, a worked example, decisions, and what is left |
| [api.md](api.md) | Every kind and field, the folder, what a template may do, tests and registries |
| [flows.md](flows.md) | What each controller, webhook and server does, with the code, and the rules that are easy to get wrong |
| [clients.md](clients.md) | The CLI and VelaUX |
| [build.md](build.md) | What to build in what order, settings, tests, and a scenario to run |
| [starters/](starters) | The three templates that ship in catalog |
| [proposed.md](proposed.md) | What is designed and not built |

## The problem

A team that wants a Redis, a preview environment or a standard web service writes the whole Application, or copies one. Definitions cover one component or trait each,
and nothing covers the set of them.

An addon looks like the answer, since it has parameters, versions and a form. It is made for something else:

| | Addon | Application template |
|---|---|---|
| For | extending the Platform: operators, CRDs, definitions | an app a team runs |
| Installed by | the Platform | a team, for itself |
| Runs as | KubeVela | the project |
| How many | one a hub | as many as wanted |
| Lives in | `vela-system` | the project's namespace |

They work together: the valkey addon installs the operator and its definitions, and a `redis` template uses them.

### What people can do afterwards

- A platform team publishes a versioned template, and says which Tenants may install it.
- A developer, with a role in one project and nothing in `vela-system`, installs it with a few parameters and upgrades it when they choose.
- They need no grant on the definitions inside it, and it can do no more than their project may.
- An upgraded definition reaches nobody until the template is published again, so what was tested is what runs. Types from an addon's crates are the
  exception, and the Platform is shown when one has changed: see [what is not pinned](#what-is-not-pinned).
- Templates are shared between hubs through the registries addons use.

### Not for

- Installing operators, CRDs or definitions. That is an addon.
- Setting something up for every Tenant without being asked. That is a TenantBlueprint (KEP-2.36).
- Adding components beside a template's in one Application. They go in another Application.
- Installing straight from a registry. A template is published to the hub first, so the Platform chooses what teams see.
- Enabling an addon to meet what a template needs. It says what is missing and stops there.

## How it fits together

```mermaid
flowchart TD
    F[a folder] -->|vela template push| R[(Git, Helm or<br/>OCI registry)]
    F -->|vela template publish| T
    R -->|"publish, from the<br/>CLI or VelaUX"| T[ApplicationTemplate]
    T -->|"the publisher checks what it<br/>requires, and pins definitions"| V[ApplicationTemplateRevision<br/>redis-v1.2.0]
    V -->|"the templates view, held<br/>to the project's grants"| L[the project's Library]
    L -->|install, as the person| A["Application<br/>spec.template, spec.parameters"]
    A -->|"admission, then the controller,<br/>expand it in memory"| O[components, policies,<br/>workflow, triggers]
    V --> O
    O -->|as for any Application| C[clusters]
```

- **The Application holds the choice, not the result**: a template, a version and parameters. What they make is worked out on each reconcile, and kept in the
  ApplicationRevision.
- **A version is fixed**, with the revision of every definition that has one.
- **From there on it is an ordinary Application**: workflow, health, garbage collection and rollback are what they were.

## An example

It is [scenario/cache](scenario/cache), and [scenario/run.sh](scenario/run.sh) runs it with everything below.

```yaml
name: cache
version: 1.0.0
title: Cache
description: A small in-memory cache for one application
category: database
tags: [valkey, redis]
requires:
  vela: ">=1.13.0-0"
  definitions:
    - {kind: component, name: cache-server, version: ">=1.2 <2"}
```

```cue
parameter: {
	// +usage=Memory for the cache
	// +ui:label=Memory
	memory: *"64Mi" | "128Mi" | "256Mi"
}
```

```cue
output: components: [{
	// Named after the install, so that two in one namespace don't clash.
	name: context.install.name
	type: "cache-server"
	properties: memory: parameter.memory
}]
```

The Platform publishes it:

```
$ vela template publish cache
Published cache 1.0.0 from folder cache

Whoever may install it uses these through it, with no grant on them:
  component     cache-server@v1.4.0
```

The Tenant `payments` is granted `vela:templates:category:database`. A developer in its project `api` installs it:

```
$ vela template install cache -n payments-api --name sessions --set memory=128Mi --wait
Installed cache 1.0.0 as sessions in namespace payments-api
sessions running
sessions Healthy
```

What is stored, and what its ApplicationRevision records:

```yaml
spec:
  template: {name: cache, version: 1.0.0}
  parameters: {memory: 128Mi}
```

```json
{
  "components": [
    {"name": "sessions", "type": "cache-server@v1.4.0", "properties": {"memory": "128Mi"}}
  ],
  "template": {"name": "cache", "version": "1.0.0"},
  "parameters": {"memory": "128Mi"}
}
```

A project of the Tenant `risk`, which was granted nothing, does not see it, and the hub refuses it one written by hand:

```
$ kubectl create -f risk.yaml
Error from server: error when creating "risk.yaml": admission webhook "validating.core.oam.dev.v1beta1.applications" denied the request:
  1) "spec.template": project risk/scoring may not use template cache: no role it holds grants use of applicationtemplates vela-system.cache.
```

1.1.0 comes out with a `connections` parameter. The install stays at 1.0.0 until somebody moves it:

```
$ vela template installs --project payments-api --outdated
NAME       NAMESPACE      TEMPLATE   VERSION   NEWER   STATUS
sessions   payments-api   cache      1.0.0     1.1.0   running

$ vela template upgrade sessions -n payments-api --set connections=2000 --wait
Moved sessions from cache 1.0.0 to cache 1.1.0
sessions running
sessions Healthy
```

The same from VelaUX, before it is saved:

![Settings, showing what the upgrade changes](images/settings.png)

The whole of it, refusals included, is in [scenario/output.txt](scenario/output.txt). More screens are in [clients.md](clients.md#velaux).

## What is built

| Part | State | Where |
|---|---|---|
| Publishing, versions, `requires` for KubeVela, addons and definitions | Built | kubevela 0e07458c3 |
| Installing: `spec.template`, admission, reconcile, rollback | Built | kubevela 0e07458c3 |
| Protecting versions in use, and pinned definitions | Built | kubevela 0e07458c3 |
| Registries: Git, Helm and OCI | Built | kubevela 0e07458c3 |
| Grants on templates, by name, category or all | Built | kubevela 76cf7b853, in KEP-2.37's branch, and 4f9489c88 for the published category |
| The `templates` view, and renders | Built | kubevela 9ca38c5ec, on KEP-2.38 |
| The CLI, with forms, tests and Configs | Built | kubevela 9ca38c5ec |
| Showing which definitions have changed since a template was published | Built | kubevela 5370c3f2c, velaux 0e1f4a033 |
| Triggers in templates | Built | kubevela a21e57cf1, ff0305a29, on KEP-2.39 |
| VelaUX: Templates, Library, an Application's Settings | Built | velaux 58be9914 |
| Starter templates | Built, not tagged | catalog ddf25191 |
| Publishing user documentation | Not started | |
| `instances`, ranges, `extends`, filters, a Tenant's own templates, planes, capabilities, placements, addons carrying templates | Proposed | [proposed.md](proposed.md) |

### Known faults

What the branches do today that this document would not ask for:

| Fault | Effect |
|---|---|
| `status.template.available` can name a prerelease, as it is the newest by semver | `vela template upgrade`, `installs --outdated` and VelaUX go by the newest release, so they can disagree with it |
| `vela dry-run`, `vela live-diff` and the MCP server's tools read the stored spec, which has no components for an install | They show or check nothing of what the template makes. `vela template upgrade --dry-run` does. `vela ls` reads the ApplicationRevision, so is right. |
| The hub's own checks on a template applied with `kubectl` are fewer than a folder's | See [api.md](api.md#checked-on-the-hub) |
| Opening `/library/<name>` in VelaUX with no project picked | It loads for ever. It should ask for a project. A platform admin who belongs to no project has no project picker there either, so has nothing to pick with. |
| VelaUX's labels for the definitions a template uses (`AppTemplates/templates.ts`, `kindOf`) look for `workflow-step`, where the kind is `workflowstep`, and have none for `trigger` and `action` | Those show their raw kind |
| `vela template upgrade --set connections=null`, to a version without that parameter | It works, and also says `connections is not a parameter this definition describes`, which is needless and calls a template a definition |
| A trigger that is refused is counted with the template's first | `spec.triggers[2]` in the error can be the project's first |
| Quotas on definitions (KEP-2.36) count an Application's own components | What a template makes is not counted |
| A definition pinned by its revision number that later takes a `spec.version` | The pin no longer resolves. Publish the template again. |
| Publishing and password checks are written twice, in the CLI and in VelaUX | They can drift. They belong in `pkg/apptemplate`. |

#### What is not pinned

A definition from an addon's crate (`valkey/v1alpha1/cluster`) is used as the hub has it, since the addon upgrades it in place and its line promises to stay compatible. This is
when an upgrade of the addon reaches an Application, whether or not a template made it:

| Application | Gets the upgraded definition |
|---|---|
| A new install, at any version of the template | At once |
| One already there | At its next change, such as a parameter. Not at a resync, nor when what it made is deleted and put back. |
| One with `app.oam.dev/autoUpdate: "true"` | At once |

So the next small change to an install can bring a definition nobody has tested the template with. The Platform is shown that it can: the published version records the hash of the
definition's revision, and `vela template show` and VelaUX's Templates pages say which have changed since. Testing the template and publishing a new version clears it. So does
putting the definition back. A version published before the hash was recorded says nothing.

A TriggerDefinition or ActionDefinition has no revisions, is used as it is too, and is not shown as changed. All other definitions are pinned.

And limits that follow from the design:

- **Deleting a template leaves its versions, and takes away the roles for it**, which are generated from the template. What runs carries on. With Tenants on, nobody can
  install or change one after that, except through `vela:templates:all`.
- **Deleting the version a template is at has it made again**, so delete the template first.
- **The category that counts is the newest release's**, or the newest prerelease's where there is no release. A grant is to a template and not to a version, so publishing a release
  in another category moves the older versions with it. An edit that is not published moves nothing.
- **A version that only a rollback needs is not protected.**
- **While vela-core is downgraded** to one from before templates, an install keeps running and cannot be deleted, as the older controller leaves it alone.
- **What an install made and somebody deleted comes back at the next resync**, five minutes by default, as for any Application.
- **An install and its template are under etcd's limit together**, so a template is held to 1 MiB. Images in a readme have to be links.

## With other KEPs

| KEP | At the seam |
|---|---|
| 2.3 Hub controller | Expands `spec.template` after finalizers and before anything else it does with an Application. |
| 2.10, 2.40 Compositions | A composition is one component made of others, used inside an Application. A template is the Application, and may use one, listed in `requires.definitions` like any component. |
| 2.11 Definition testing | `test.#TemplateRender` is a case kind of `vela/test`. What a component makes is for its definition's tests. |
| 2.13 Addons | A template requires addons by name and range, and never installs one. An addon is an Application in `vela-system` with `addons.oam.dev/version`, which is what is read. |
| 2.15 Operations | An `OperationTemplate` is the same idea for a procedure, and is a kind of its own. A template cannot make Operations, except by a trigger whose action runs one. |
| 2.22 Multi-instance addons | Its `tenant-infra` case is a blueprint and its per-team `aws-s3` case is a template, so what is left is an addon the Platform installs twice. |
| 2.32 One crate model | Templates go through the crate registries' code as `KindTemplate`, under `app-template-<name>`. A crate cannot hold one. |
| 2.34 Addon interfaces | Capabilities, for `requires.capabilities` (proposed). |
| 2.36 Tenants and projects | Gives `context.tenant` and `context.project`, and the versions' naming and hashing, which its blueprints share. |
| 2.37 One access model | The thing is `applicationtemplates` in `core.oam.dev`, named `<namespace>.<template>` whatever the version, with the verb `use`. It generates `vela:templates:all`, `vela:templates:<namespace>.<name>` and `vela:templates:category:<category>`. What a template uses is not checked against the project. |
| 2.38 Core API server | Serves `templates`, read only, and takes an Application with `spec.template` in a `renders` request. Both follow `EnableApplicationTemplates` there. |
| 2.39 Application triggers | A template's triggers and the project's go through one check and one engine. `fromTemplate` tells them apart. The names are shared, so a clash is refused. |
| Cluster infrastructure (draft) | ClusterPlanes, for `requires.clusterPlanes` (proposed). |

This replaces the earlier draft's `ApplicationDefinition`, one CUE file named by `spec.definition`.

## Decisions

| Chosen | Over | Because |
|---|---|---|
| A new kind, and an ordinary Application for the install | A definition type for whole Applications | It has a life of its own (versions, who may install, a readme), and everything that works on an Application works on an install |
| Rendering on each reconcile, in memory | Writing the components into the Application | A GitOps tool sees no drift, an upgrade is one field, and nobody edits half of it |
| A folder with `metadata.yaml` and CUE | One CUE file | It is an addon's shape, so tests, readme and registries come with it |
| Versions as objects that cannot change, written only by KubeVela | A version field on one object | What is tested is what runs, and a version cannot skip the checks |
| Pinned definition revisions | Resolving them at each install | A definition upgraded for one team would otherwise change everybody's installs. |
| A crate's definitions left as the hub has them, and shown when they change | Pinning their revisions | The addon's operator is upgraded with them, so an old definition would run against a newer operator. KubeVela refuses `@v<n>` on a crate's type for that reason, unless `allowCrateRevisionPins` is set. |
| Showing that they changed | Saying nothing | An install would change at somebody's next edit with nobody at the Platform knowing to test it |
| `requires` as version ranges | Definition revisions | `@v3` counts the changes made on one hub, and is something else on the next |
| Every type listed | Working the types out from the CUE | A type can come from a parameter, so what it can reach is known only by rendering every value. A list can be checked and pinned. |
| `use` on the template alone | `use` on what is inside it too | The Platform could not offer a template without opening up its parts |
| A view of what a project may install | Letting everybody read templates in `vela-system` | A project would see names, CUE and definitions that a ceiling hides |
| Marking what a template made with `fromTemplate` | A prefix on names, or rendering again to compare | A prefix changes names people see, and rendering again gives another answer after an upgrade |
| A Config's or Secret's name | A password parameter | An Application keeps its parameters in plain text, and its revisions keep them for longer |
| An admission webhook for a version in use | A finalizer | A finalizer lets the delete begin, and it cannot be taken back |
| An annotation that older controllers already obey | Failing their CRD check | It is what every release since the check exists does, so a downgrade stops and deletes nothing |
| The addons' and crates' registries | A registry of its own | One sign-in, one listing, and Git, Helm and OCI at once. An OSS bucket keeps no versions, so it is left out. |
| `app-template-<name>` for the package | The plain name, or `<name>-template` | An addon and a template can both be `redis`, and a prefix sorts them together and can be told from a tag |
| Git written to with Git | `push` for Git too | A push to a branch skips the review and tags that the repository has |
| VelaUX's Settings page | The usual component pages made read only | Half of what they show cannot be changed there, and the form is what a person came for |
| No order between installs | Waves of upgrades | A team can put staging and production at different versions today. Waves can be added to the template later. |
| Planes, when they come | Blueprints | A blueprint is one hub's bundle |

### Open

1. **Turning an existing Application into an install.** Setting `spec.template` on one whose components have the same names could adopt what is there. Useful for a team
   moving to a template, and easy to get wrong.
2. **Is 1 MiB enough?** It is for the three starters by a long way.
3. **Collecting old versions.** Nothing does yet. Whether ten unused ones is the right number depends on how often people publish.
4. **Where shared publishing code goes**, so the CLI and VelaUX cannot drift.

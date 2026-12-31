# Proposed, and not built

Part of [KEP-2.9](README.md). None of this exists. Each piece can be added without changing what is built, and `metadata.yaml` refuses its fields until it is there,
so nobody relies on a filter that nothing applies.

| Piece | Size | After |
|---|---|---|
| [One or many](#one-or-many), and [names](#names-outside-the-namespace) | M | |
| [Following a range](#following-a-range) | M | |
| [One template from another](#one-template-from-another) | S | |
| [Who it is meant for](#who-it-is-meant-for), and [a Tenant's own](#a-tenants-own-templates) | M | KEP-2.36, KEP-2.37 |
| [Planes and capabilities](#planes-and-capabilities) | M | KEP-2.36, cluster infrastructure, KEP-2.34 |
| [Placements](#placements) | S | |
| [Addons that carry templates](#addons-that-carry-templates) | M | |
| [Parameters without a template](#parameters-without-a-template) | S | |
| [Smaller things](#smaller-things) | S each | |

```yaml
# metadata.yaml, with all of it
instances: Many                       # Many | OnePerProject | OnePerTenant
tenants:                              # leave out for every Tenant that is granted it
  matchAttributes: {tier: [standard, regulated]}
placements: [staging, prod]
requires:
  tenantPlanes:  [{name: log-index, version: ">=1.1 <2"}]
  clusterPlanes: [{name: networking, version: ">=3.0 <4"}]
```

## One or many

| `instances` | Means | How it is held |
|---|---|---|
| `Many` | A project installs it as often as it likes, under names it chooses. The default, and how every template works today. | |
| `OnePerProject` | One in each project | The Application must have the template's name, so the API server refuses a second |
| `OnePerTenant` | One project of the Tenant has it, for something shared such as a message broker | A claim in the Tenant's namespace, named for the template and written before anything is rendered |

For `OnePerTenant`:

- The Tenant is the project's own. A child Tenant has one of its own.
- A second install is refused at admission. If two arrive together, one gets the claim and the other shows `TemplateReady=False`. Both messages name the
  project that has it only to someone who may see that project.
- The claim goes when the Application has gone, after what it made. Moving a project to a Tenant that already has one is refused.
- Something every Tenant should have without asking is a TenantBlueprint's.

Publishing a version that lowers `instances` leaves the installs there as they are. No new ones are allowed until there are few enough.

## Names outside the namespace

An install inside `payments-api` cannot meet one in `payments-batch`. A bucket, a DNS record or a Grafana folder can. `context.install.uniqueName` is for those, such as
`payments-api-cache-x7k2f`.

- **It ends in a hash of the namespace and name.** Without it `cache` in `payments-api` and `api-cache` in `payments` would both be `payments-api-cache`.
- **It is at most 53 characters**, which leaves room for a suffix in a DNS label. A longer one is cut before the hash.
- **It never changes.** It is recorded when the Application is installed, so a project that moves to another Tenant keeps its bucket.

`context.install.previousVersion` would be the version being upgraded from, and empty on an install.

## Following a range

`spec.template.version` takes a range as well: `1.x`, `~1.2` or `>=1.2 <3` runs the newest published version in it. The version chosen is written to `status.template` and
never to `spec`, so a GitOps tool sees no drift.

| When following | Means |
|---|---|
| **It is an ordinary rollout** | A new ApplicationRevision through the Application's workflow, so approval and suspend steps hold |
| **Prereleases are not followed** | Unless the range names one, as `>=2.0.0-beta.1` does |
| **It never goes down** | If the version it runs is withdrawn it stays there, and says so |
| **One that does not fit is held** | The parameters no longer pass, or it does not render: the install stays, with the condition `TemplateUpgradeHeld` and the reason |
| **One that turns out unhealthy** | Is reported and left, as for any Application |
| **Not all at once** | A few installs at a time, so one publish does not render 2,000 Applications together |
| **With a `publishVersion`** | It looks for a new version only when that annotation changes |

An install that is rolled back stays there until a version newer than the one it left is published. Asking for order across installs (staging first, then
production) is left out: a team follows a range in staging and keeps an exact version in production. Waves could be added to the template later.

## One template from another

```yaml
# metadata.yaml, with no template.cue
name: redis-small
version: 1.0.0
extends: {name: redis, version: 1.2.0, values: {memory: 256}}
```

`values` are fixed and leave the form. It has its own name, readme, filter, `instances` and grants. A team granted `redis-small` need not be granted, or
told of, `redis`. A version that another template extends is in use, and is not deleted.

## Who it is meant for

A grant says who may install. `tenants.matchAttributes` says who it is meant for: every key must be an attribute of the Tenant, its ancestors' included, with one of
the values. It only narrows, and is checked at admission too. A template hidden by it is refused as one that does not exist. The filter and `instances` are read from the
newest published version, whichever is being installed.

## A Tenant's own templates

They live in the Tenant's namespace, where its `localDefinitions` has the kind `template`, managed by its admins. `spec.template.namespace` names the home. Left out,
the name is looked for in the project's Tenant, then each Tenant above, then `vela-system`. Such a template may use only what its home may `use`, and is its projects' to use
without a grant.

## Planes and capabilities

| Requirement | Checked against | When |
|---|---|---|
| `tenantPlanes` | the planes set up for the project's Tenant, by the blueprint it follows or one above it does | Installing and upgrading |
| `clusterPlanes` | every cluster it goes to: the version it runs, and that it is healthy | Installing, upgrading and each deploy |

- **Planes, not blueprints.** A blueprint is one hub's bundle. Requiring one would refuse a Tenant that has the same plane from another blueprint, mean nothing on the
  next hub, and move with every plane it holds.
- **Publishing cannot settle them**, since Tenants and clusters differ. It says how far the template reaches: `Fits 14 of 20 Tenants, 6 of 8 clusters`.
- **What is missing is shown**, unlike a filter: `Needs networking 3.0 on prod-eu`. A project is told of no cluster that it may not deploy to.
- **All of the clusters or none.** Where one of five lacks the plane, the deploy is held and names it.
- **What runs goes on running.** If a plane is later removed, installs are reported and their next deploy is held. Planning a blueprint rollout lists the installs it
  would leave short.

A template that needs a Postgres, whoever provides it, should ask for that and not for a plane. `requires.capabilities` is kept for it, once KEP-2.34 has capabilities.

## Placements

Where an install goes is the team's choice. A template with a workflow that promotes between places would name them (`placements: [staging, prod]`), and an install must then bring a
`topology` policy of each name. Today a template cannot refer to a placement by name.

## Addons that carry templates

An addon's `templates/<name>/` folders would be published when it is enabled, each at the version in its own `metadata.yaml`. Disabling an addon whose templates have
installs is refused, as it is for its definitions.

## Parameters without a template

`spec.parameters` on an Application written by hand, for values its parts share, read by `fromParameter` anywhere inside `properties`:

```yaml
spec:
  parameters: {region: us-west-2}
  components:
    - name: db
      type: aws-rds
      properties:
        region: {fromParameter: region}
```

A reference to a key that is not there is an error naming it. It is a value and never a map key. Operations (KEP-2.15) would read the same map as `context.appParams`.
Today `spec.parameters` without `spec.template` is refused.

## Smaller things

| | |
|---|---|
| Old versions | Collect what nothing uses past the newest ten. Today they are kept until deleted. |
| `NOTES.cue` | Shown after an install |
| `icon.svg` in the folder | Beside a URL |
| CueX packages that only read or compute | So a template could look something up. Needs functions to declare it, as kubevela/pkg 983405c56a83 starts to. |
| Assumed roles | `vela template` taking on a role for one command, as the rest of the CLI will (KEP-2.37) |
| `vela template publish` asking first | Listing the definitions it opens up before it writes, as VelaUX does |
| `--param` as another name for `--set` | |
| Publish And Install | One button in VelaUX |

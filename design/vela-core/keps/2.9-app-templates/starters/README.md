# Application templates

Ready-made Applications for KubeVela. A platform team publishes one to its hub, and projects then install it by filling in a
few parameters. They need a KubeVela with the `EnableApplicationTemplates` feature gate on.

| Template | Makes | Needs |
| --- | --- | --- |
| [Web Service](app-template-web-service) | your image, with an address, health checks and autoscaling | nothing more |
| [Redis](app-template-redis) | a Redis-compatible cache or store | the `valkey` addon |
| [PostgreSQL](app-template-postgres) | a database, on one server or three | the `cloudnative-pg` addon |

## Use them

Add this repository as a registry, then publish what you want to offer:

```shell
vela crate registry add starters --git https://github.com/kubevela/catalog.git --path templates
vela template list --registry starters
vela template publish starters/postgres
```

The `valkey` addon runs servers only in the namespaces you list, so give it those of the projects that may install Redis:

```shell
vela addon enable valkey namespaces='{valkey,payments-api}'
```

VelaUX offers the same registry on its Templates page. A template that needs an addon can be published only once that addon is
enabled.

## Change or add one

Each folder is `app-template-<name>`, and holds `metadata.yaml`, `parameter.cue`, `template.cue`, a `README.md` and its tests:

```shell
vela template init templates/app-template-shop --name shop
vela template lint templates/app-template-shop
vela template test templates/app-template-shop
```

A template never takes a password. It names a Secret or a Config, or lets the operator behind it make one.

A change needs a new `version` in `metadata.yaml`. Once it is merged, that version is tagged `app-template-<name>-<version>`,
which is how registries find it.

# KEP-2.31: Building VelaUX Across Many Hubs

This page says how to build KEP-2.31 again from nothing, as it was built at velaux `764a4728`
([kubevela/velaux#1031](https://github.com/kubevela/velaux/pull/1031), squash-merged 2026-12-07, Fixes #1025, #1026, #1027).
It covers what the build depends on, which files it touches, the order to build it in, and the UI.

- Models, endpoints, flags, headers and error codes are in [reference.md](reference.md).
- Flows, code and the rules each part must keep are in [design.md](design.md).
- Tests and live scenarios are in [testing.md](testing.md).

## 1. Dependencies

### velaux `go.mod` at 764a4728

The module is `github.com/kubevela/velaux`, Go `1.27.1`.

| Module | Version | Note |
| --- | --- | --- |
| `github.com/oam-dev/kubevela` | `v1.12.0-alpha.4.0.20261207125914-c41186d8b893` | Upstream master. Fork pins used while building were dropped in the PR's last section commit. |
| `github.com/kubevela/workflow` | `v0.8.0-alpha.3` | Replaced, see below. |
| `github.com/kubevela/pkg` | `v1.11.1-0.20261126171820-6b8007f3ec60` | |
| `github.com/kubevela/prism` | `v1.7.1-0.20261008155615-dba749127f62` | |
| `github.com/oam-dev/cluster-gateway` | `v1.10.0-alpha.1` | |
| `github.com/oam-dev/terraform-controller` | `v0.9.1` | |
| `sigs.k8s.io/controller-runtime` | `v0.25.3` | No replace for it. |

The `replace` lines:

```
replace (
	cloud.google.com/go => cloud.google.com/go v0.100.2
	github.com/distribution/distribution/v3 => github.com/distribution/distribution/v3 v3.1.2
	github.com/docker/cli => github.com/docker/cli v24.0.9+incompatible
	github.com/docker/distribution => github.com/docker/distribution v2.8.1+incompatible
	github.com/docker/docker => github.com/docker/docker v28.3.3+incompatible
	github.com/docker/docker-credential-helpers => github.com/docker/docker-credential-helpers v0.7.0
	github.com/emicklei/go-restful/v3 => github.com/emicklei/go-restful/v3 v3.8.0
	github.com/go-kit/kit => github.com/go-kit/kit v0.12.0
	github.com/moby/sys/user => github.com/moby/sys/user v0.4.1
	github.com/sigstore/timestamp-authority/v2 => github.com/sigstore/timestamp-authority/v2 v2.1.4
	github.com/wercker/stern => github.com/oam-dev/stern v1.13.3-0.20261007155744-2c166cd8b945
	go.uber.org/atomic => go.uber.org/atomic v1.9.0
	sigs.k8s.io/apiserver-network-proxy/konnectivity-client => sigs.k8s.io/apiserver-network-proxy/konnectivity-client v0.0.36
)

replace github.com/kubevela/workflow => github.com/kubevela/workflow v0.8.0-alpha.1.0.20261201111329-0800eb52324f
```

velaux#1068 (merged 2026-12-21) later moved velaux to the KubeVela 1.12 release. A rebuild on today's main starts from that.

### KubeVela PRs the build needed

| PR | What it gives | Merged | Used by |
| --- | --- | --- | --- |
| kubevela#7790 | Conditional addons and crates (the `addon` component, crate resolution) | 2026-12-03 | Release installs of addons and crates |
| kubevela#7748 | An addon with its own workflow keeps its definitions (fixes #7747) | 2026-11-28 | Releasing an addon such as DefKit |
| kubevela#7830 | `+ui:` hints | 2026-12-07 | Rides along in the squash (forms), not KEP-2.31 |
| kubevela#7848 | Config distribution keeps Secrets out of its tracker | 2026-12-05 | Rides along in the squash (configs), not KEP-2.31 |

### Hubs and their KubeVela

| What | KubeVela on the hub |
| --- | --- |
| A hub behind a Global Portal | 1.10 to 1.12, the range VelaUX 1.12 supports. Proven live on 1.11.2 and 1.12.0-alpha.2. |
| Per-hub capabilities | `reconcileInterval` and `workflowRestart` from v1.11.0, as the base already reports them. An unreadable version means all on. 764a4728 also adds `workflowLoops` and `globalSharedWorkflows` (from v1.12.0-alpha.1); they belong to the workflow loops and shared workflows features, not KEP-2.31. |
| Releases (Rollouts) | 1.12 or later. Older hubs, or hubs of unknown version, are skipped and never called. |
| Release installs of addons and crates | The hub needs the `addon` (or `crate`) ComponentDefinition and the controller gate `EnableAddonComponent` (or `EnableCrateComponent`). |
| The portal's own cluster | Needs no KubeVela at all. |

The KubeVela version (`kubeVelaVersion`, without a leading `v`) is the first readable semver of, in order:

1. the annotation `core.oam.dev/kubevela-version` on ConfigMap `vela-system/kubevela-feature-gates`;
2. the controller Deployment's `app.kubernetes.io/version` label;
3. the image tag of its `kubevela` container, or of any container where none has that name.

Failing all three, it is the first of them that says anything, and empty when there is no controller. It is read at
most once a minute: one cached value per process, reused while the same client asks
(`svc/kubevela_version.go`, `cachedKubeVelaVersion`). `systemVersion.kubeVelaVersion` and `capabilities.velaCoreVersion`
both carry it, and the portal's health check stores it per hub. VelaUX's ServiceAccount therefore needs to read that
ConfigMap and list Deployments in vela-system.

### Dex

Live tests ran Dex `v2.41.1` in Docker with memory storage. The dex addon installs its chart 0.15.3 and reads only the
`dex-config` Secret.

`--dex-config-secret` (default `dex-config`) names the one Secret in vela-system that every part of the server reads and
writes for Dex: sign-in, Platform settings and `TrustForHubs` all use the package variable it sets
(`svc/service.go`). The chart chooses it per mode: `dexConfigSecret` empty is `dex-config` on a hub and
`velaux-portal-dex-config` on a portal. So a hub and a portal on one cluster never write the same Secret, and a portal
that signs in through the dex addon sets `dexConfigSecret=dex-config`. See README Decisions.

### Catalog

The addon side is on the fork only: `briankane/catalog` branch `feat/velaux-narrow-role` at `75f1eb2f`, 37 commits over
upstream master, no PR, not merged. Upstream catalog has no `addons/velaux-portal` and no narrow role in `addons/velaux`.

| Addon | What the branch carries |
| --- | --- |
| `addons/velaux` | The narrow role in `resources/privileges.cue` (the chart's `kubevela:ux:server` rules plus `workloaddefinitions`; Secret rules gated on `serviceTLS` or `joinLocalPortal`). New parameters: `serviceTLS`, `joinLocalPortal`, `localHubName`, `dexServer`, `dexConfigSecret`, `tokenIntegrations`, `enableImpersonation: *true`, `enableRollouts: *false`, `portal{url, hubName, hubURL, hubAlias, hubLabels, keyAllowedFrom, joinTokenSecret, hubCABundle, portalCASecret}`, `portalAllowedConnectors`, `portalRequiredGroups`, `trustedProxies`, `serviceKeyLifetime: *"2160h"`, `rateLimits`, `sso`, `disablePasswordLogin`, `publicURL`, `initAdminSecret`, `platformRoles`. Also `server.cue`, `sign-in.cue`, `token-integrations.cue` and CUE tests. |
| `addons/velaux-portal` (new) | The Global Portal: version `v1.9.5`, `system.vela: ">=v1.9.0"`. velaux's parameters plus `localHub`, `serviceAccountName: *"kubevela-ux-portal"`, `hubKeyRenewAt` (1 to 99), `allHubsCacheSize` (MiB), `database` (never `vela-system`), `dexConfigSecret` (unset is `velaux-portal-dex-config`) and the Secret `velaux-local-hub-join`. Resources `made`, `param`, `privileges`, `server`, `sign-in`, `token-integrations`, a UI schema and tests. |

The datastore namespace in both addons needs a garbage-collect `never` rule and a take-over rule, or `vela addon disable`
deletes every record. velaux's chart and the addons must agree: `make test-chart-parity` runs
`go test ./pkg/chart/ -run TestTheChartInstallsWhatTheAddonsDo` against `VELAUX_ADDONS_DIR` (default `../catalog/addons`).
The addons' contents (`server.cue`, `sign-in.cue`, `token-integrations.cue`, the UI schema, CUE tests, and the GC and
take-over policies) are not written out in this KEP: they are on that branch only. A rebuild of the velaux side alone
builds and tests the chart, and runs the parity test once the catalog side is rebuilt or merged.

`_kubevela_own`'s `feat/velaux-2` (experimental velaux 2.0.0 on VelaUX's own chart) refuses `values.mode` and points at the
velaux-portal addon, so the portal addon lives only on `feat/velaux-narrow-role` for now.

## 2. Files map

Paths are relative to the velaux repo. `svc/` is `pkg/server/domain/service/`, `api/` is `pkg/server/interfaces/api/`,
`model/` is `pkg/server/domain/model/`, UI paths are under `packages/velaux-ui/src/`. Tests are listed in
[testing.md](testing.md).

### Narrow role and impersonation

| File | What it does |
| --- | --- |
| `pkg/features/server.go` | `EnableImpersonation` Beta, default true; new `EnableRollouts` Alpha, default false. |
| `pkg/server/utils/auth.go` | Groups `kubevela:ux` (legacy), `kubevela:ux:admin`, `kubevela:ux:reader`, `kubevela:ux:role:<role>`, the project group; `AsVelaUXAdmin`; user `kubevela:ux:server`. |
| `pkg/server/utils/auth_server.go` (new) | `NewServerClient`: a client that always acts as VelaUX's own ServiceAccount. |
| `svc/role_groups.go` (new) | A group per writing platform role; the upgrade binds each to cluster-admin once. |
| `svc/rbac.go` | Resources `serviceKey`, `portalTrust`, `tokenIntegration`, `permissionSet`; `allows`, `creatorAllows`, `keysReadOnly`; effective permissions. |
| `charts/velaux/templates/rbac-hub.yaml` (new) | Hub RBAC: `kubevela:ux:server` ClusterRole and Role, `kubevela:ux:admin` and legacy `kubevela:ux` bindings, or `kubevela:ux:server-admin` when impersonation is off. |
| `charts/velaux/templates/rbac-portal.yaml` (new) | Portal Role `kubevela:ux:portal` in vela-system. |
| `charts/velaux/templates/store.yaml` | Datastore Namespace (kept on uninstall) and its `kubevela:ux:store` or `kubevela:ux:portal-store` Role. |
| `pkg/server/event/sync/worker.go` | An application sync that fails with `ErrNoAdminUser` is retried every 10s without counting toward the 5 retries, so a hub installed before its first admin exists (a headless join) still syncs its applications once the admin is made. |

### Access keys, permission sets, machine access, rate limits

| File | What it does |
| --- | --- |
| `model/service_key.go` (new) | `ServiceKey`; scopes `portal`, `personal`, `service`; old permission names. |
| `model/permission_set.go` (new) | `PermissionSet`, `PermissionRule`, `PermissionSetGrant`. |
| `model/token_integration.go` (new) | `MachineAccess`, `TokenIntegration`, `TokenRule`, `ClaimMatch`. |
| `model/last_use.go` (new) | `LastUse`, kept apart from the credential. |
| `model/user.go` | `Service`, `FromPortal`, `ViaPortal`, `Installed`, `CallLimit`, groups, SCIM fields, `DexSub`. |
| `svc/service_key.go` (new) | Create, list, delete, rotate, verify `vsk_` keys; expiry, allowed networks, holder checks. |
| `svc/key_limit.go` (new) | `KeyLimit` on the context, `X-VelaUX-Limit`, `withinKeySets`, `ReachesHubs`. |
| `svc/permission_set.go` (new) | Built-in sets, old-name mapping, CRUD, grants, `Init`. |
| `svc/last_use.go` (new) | Records a use at most once a minute per address or subject. |
| `svc/user.go`, `svc/user_id.go` (new) | Service accounts, call limits, acting users, install-owned account guard, last-admin guard. `newUserID(prefix)` is a name no user holds yet, the prefix and 12 random hex, for users made on someone else's word (SCIM's `scim-`). |
| `svc/authentication.go` | Service accounts and disabled users can't sign in. |
| `api/authentication.go` | `authTokenCheck` (`authenticate` plus `callAllowed`), the key path, provider tokens, `callerAddress`, rate limits. |
| `api/key_gate.go` (new) | `KeyReachesOnlyChecked` and `KeyMayList`. |
| `api/service_key.go`, `api/permission_set.go`, `api/rbac.go`, `api/project.go` | `/service_keys`, `/portal_trust`, `/permission_sets`, `/effective_permissions`, `/projects/{p}/permission_sets`. |
| `pkg/server/utils/ratelimit/ratelimit.go` (new) | Per-key token buckets on `golang.org/x/time/rate`. |
| `pkg/server/utils/bcode/026_service_key.go`, `029_rate_limit.go`, `031_permission_set.go` (new); `012_authentication.go`, `014_user.go` | Error codes. |

### Acting as a user, trust and identity

| File | What it does |
| --- | --- |
| `model/portal_trust.go` (new) | `PortalTrust` (one per hub) and `JoinToken`. |
| `svc/portal_trust.go` (new) | Hub side: trust CRUD, `Identify`, connector and group gates, job accounts, ceiling choice, `portal-<hash>` users, service-account copies, sign and verify. |
| `svc/portal_identity.go` (new) | Portal side: `IdentityFor`, `LimitFor`, `GroupsOf` (the login provider groups a user signed in with, and whether they are held to them), kept login Secrets, the Ed25519 signing key. |
| `svc/portal_ceiling.go` (new) | Ceiling values on the context, `portalViewable`, `withinCeiling`. |
| `svc/portal_scim_groups.go` (new) | `X-VelaUX-Groups`: `GroupsFor` signs a user's SCIM groups for one hub (empty for a service account); the hub takes them. |
| `svc/hub_groups.go` (new) | Portal: hides and refuses hubs whose required groups a user lacks. |
| `svc/group_mapping.go` | Platform roles from groups; portal-only groups held to their own ceiling; ConfigMap names from flags. |
| `svc/background.go` (new) | `X-VelaUX-Background`. |
| `pkg/server/utils/bcode/027_hub.go` (new) | Hub and join error codes. |

### Portal mode, joining, forwarding, health

| File | What it does |
| --- | --- |
| `cmd/server/app/server.go` | Waits up to 25s on SIGTERM for the server to stop. |
| `pkg/server/config/config.go` | Every new flag; `Validate` refuses bad combinations. |
| `pkg/server/server.go` | `runPortal`, `/hubs/` routing, http and https listeners, `joinPortal`, `keepLocalHubToken`, portal forces impersonation off. |
| `pkg/server/join_source.go` (new) | Reads the join token and portal CA from env, file or Secret on each attempt. |
| `pkg/server/portal_leader.go` (new) | Leader election over the Lease `<lock-name>-release-watches`. |
| `api/interfaces.go` | `InitAPIBean(mode)`: a portal registers only its own APIs. |
| `model/hub.go`, `svc/hub.go` | `Hub` and `HubSettings`; registry CRUD, key Secrets `velaux-hub-<name>`, `TrustForHubs`. |
| `svc/hub_health.go` | 30s health checks, key renewal at `--hub-key-renew-at`, trust drift. |
| `svc/hub_join.go`, `svc/hub_local.go` (new) | Join tokens, `JoinHub`, `JoinPortal`; the local hub's token. |
| `api/hub.go`, `api/hub_forward.go` (new) | `/hubs`, `/hub_settings`, `/hub_join`; the reverse proxy for `/hubs/<hub>/...`. |
| `model/system_info.go`, `svc/system_info.go`, `api/system_info.go` | Mode, capabilities, experimental features, password sign-in switch, install claim. |
| `svc/capabilities.go`, `svc/kubevela_version.go` | Controller capabilities from its version. |
| `pkg/server/utils/servingtls/servingtls.go` (new) | Serves https from a Secret, generating and renewing a CA and certificate. |
| `pkg/server/installed_integrations.go` (new) | Applies the install's token integrations at start and every 5 minutes. |
| `model/lease.go`, `svc/lease.go` (new) | Lease records for one-at-a-time work across replicas. |

### All Hubs

| File | What it does |
| --- | --- |
| `svc/all_hubs.go` (new) | Fan-out (15s, 25 at once), per-replica cache, `callAs`, 429 handling. |
| `svc/all_hubs_group.go` (new) | Definitions and addons grouped by name and version, diffs. |
| `svc/all_hubs_page.go` (new) | Paging across hubs, 3s wait for slow hubs, filters. |
| `api/all_hubs.go` (new) | `/api/v1/all/...`, NDJSON streaming. |

### Token integrations

| File | What it does |
| --- | --- |
| `svc/token_integration.go` (new) | Machine access and integrations: OIDC verification, rule matching, test token. |
| `svc/token_integration_installed.go` (new) | Install-declared integrations, accounts and `*` grants. |
| `api/token_integration.go` (new) | `/token_integrations`, `test_token`, `machine_access`. |
| `pkg/server/utils/bcode/028_token_integration.go` (new) | Error codes. |
| `charts/velaux/templates/token-integrations.yaml` (new) | The install's integrations ConfigMap, always rendered. |

### SCIM

| File | What it does |
| --- | --- |
| `model/scim.go` (new) | `ScimSecret`, `ScimGroup`, `ScimSettings`. |
| `svc/scim_users.go`, `scim_groups.go`, `scim_settings.go`, `scim_secret.go` (new) | SCIM Users, Groups, settings and secrets; writes take the `scim-writes` lease. |
| `api/scim.go`, `scim_secret.go`, `scim_settings.go`, `dto/v1/scim.go` (new) | `/scim/v2`, SCIM error bodies, admin routes. |

### Releases (shown as Rollouts)

| File | What it does |
| --- | --- |
| `model/release.go`, `release_watch.go`, `artifact_registry.go` (new) | Releases, watches, registries. |
| `svc/release.go` (new) | Stage, deploy, promote, stop, acknowledge; 1.12 skip; 8 hubs at once per step. |
| `svc/release_watch.go` (new) | OCI tag polling, newest semver tag. |
| `svc/release_install.go` (new) | Hub side: Application `portal-<kind>-<name>` in vela-system, stamped for drift. |
| `svc/artifact_registry.go` (new) | Registry credentials in Secret `velaux-registry-<name>`. |
| `api/release.go`, `release_watch.go`, `release_install.go`, `artifact_registry.go` (new) | Routes; `releasesOn` and `rolloutsGate` filters. |

### Datastores

| File | What it does |
| --- | --- |
| `pkg/server/infrastructure/datastore/datastore.go` | `DBError.Unwrap`, so a caller can test for the store's own error (the API server's conflict). |
| `pkg/server/infrastructure/datastore/kubeapi/kubeapi.go` | An index value is lower-cased; where it is still not a valid label value, or already reads `h-<40 hex>`, it becomes `h-` plus the first 40 hex digits of its SHA-256. Writes and lookups both pass through it. Sorting compares string fields (ascending or descending), and records whose sort fields are all equal compare as not less. |
| `pkg/server/infrastructure/datastore/mongodb/mongodb.go` | `Add` sets `_id` to the record's primary key, so of two adds of one key at once one fails with a duplicate key, returned as `ErrRecordExist`. |
| `pkg/server/infrastructure/datastore/sql/driver.go` | `Put` writes every column but `CreateTime` (`Select("*").Omit("CreateTime")`), so a field set back to false, zero or empty is stored. |

### Chart

| File | What it does |
| --- | --- |
| `charts/velaux/` (new) | The whole chart: `values.yaml`, `values.schema.json`, `_helpers.tpl` (names per mode, server flags), `deployment.yaml`, `service.yaml`, `serviceaccount.yaml`, `ingress.yaml`, `NOTES.txt`, `validate.yaml` (install-time refusals), `portal-made.yaml` (empty Secrets, ConfigMap and Lease the portal fills), `platform-roles.yaml` (the `platformRoles` ConfigMap), `token-integrations.yaml`, plus the RBAC and store templates above. |
| `hack/chart/publish.sh` (new) | Packages the chart into a kubevela/charts checkout on each `v*` tag. |
| `pkg/chart/` (new) | Chart render and parity tests. |
| `Makefile` | `test-chart-parity`. |

### UI: hub base, mode and layout

| File | What it does |
| --- | --- |
| `utils/hubBase.ts` (new) | `hubBase`, `hubName`, `hubPath`, `hubOwnPage`, `switchHubPath`, All Hubs page pairing, server mode, `menuAt`, `pageMode`. |
| `services/BackendService.ts` | axios base is `hubBase() + APIBASE`; the per-method base is gone; token refresh goes to the serving server. |
| `api/request.ts` | `rootGet`, `rootPost`, `rootPut` with `rootConfig`. |
| `api/authentication.ts` | Sign-in calls go to the root; `signInLoginType`, `signInDexConfig`. |
| `services/LocationService.ts` | History basename `hubBase() || '/'`. |
| `services/PluginService.ts` | SystemJS base `hubBase() + '/public'`. |
| `services/MenuService.tsx`, `packages/velaux-data/src/types/menus.ts` | Portal menus, menu fields `portal`, `allHubs`, `experimental`, `onlyOnHubs`. |
| `layout/index.tsx`, `layout/LayoutRouter/index.tsx`, `layout/LeftMenu/index.tsx`, `layout/Header/index.tsx` | Top bar with the hub picker, new routes, greyed menus at the portal root. |
| `layout/CloudShell/onHub.tsx` (new), `model/cloudshell.js` | Cloud Shell opens the hub's own VelaUX. |
| `model/user.ts` | Records server mode and experimental features. |
| `components/HubPicker/`, `WrongMode/`, `Refused/` (new) | The switcher and the two stand-in pages. |
| `utils/pageRefusal.ts`, `capabilities.ts`, `hubReads.ts`, `experimental.ts`, `harbourSign.ts` (new or changed); `components/ExperimentalTag/` (new) | Refusals, capabilities, hub label helpers and read ages, experimental switches, the Refused page's sign. |
| `utils/permission.ts` | `impliedParts`, as on the server: `detail` also allows the read parts, `update` applying a definition's spec. |

### UI: pages

| File | What it does |
| --- | --- |
| `pages/PortalHubs/` (new) | Portal home. |
| `pages/ManageHubs/` (new) | Hub registry, join tokens, trust. |
| `pages/AllHubsApplications/`, `AllHubsProjects/`, `AllHubsClusters/`, `AllHubsDefinitions/`, `AllHubsAddons/` (new); `components/AllHubs/` (new) | All Hubs lists and their shared parts. |
| `pages/Releases/` (new) | Rollouts, path, watches, registries. `kind.ts` names a release's kind; `next.ts` is the next move a rollout offers and whether a conflict blocks it. |
| `pages/PlatformSetting/components/Experimental.tsx`, `components/Scim/` (new); `components/ScimExpiryNotice/` (new); `pages/PlatformSetting/index.tsx` | Experimental switch, SCIM. (The password sign-in switch in `index.tsx` is not KEP-2.31.) |
| `pages/ServiceKeys/`, `PermissionSets/`, `ProjectPermissionSets/`, `TokenIntegrations/` (new) | Service Keys (`expiry.ts`: the expiry choices up to `--service-key-lifetime`; `permissions.ts`: set labels and the key kinds offered), Permission Sets, a project's Permission Sets tab, Integrations. |
| `layout/Project/index.tsx` | The project's Permission Sets tab, shown with `project:<p>/permissionSet:*` list. |
| `components/PermissionPicker/`, `RuleEditor/`, `RulesField/` (new) | Rule pickers. |
| `pages/Users/`, `pages/Login/` | Service accounts, portal copies, SCIM users; sign-in from the root. |
| `api/{hub,permission_set,release,scim,service_key,token_integration}.ts` and `packages/velaux-data/src/api/...` (new) | Clients and types. |
| `utils/authError.ts` | Sign-out titles per refusal code (section 4, UI text). |

### What in the squash is KEP-2.31

The squash (716 files) carries other features beside this one: the PR's sections were the portal and narrow role;
releases, machine access, SCIM and permission sets; the chart, https and sign-in; addons and crates; generated forms;
configs; and fixes. Each file falls in one of three groups.

**Build: KEP-2.31.** Every file in the tables above, and the tests [testing.md](testing.md) lists for them, except the
lines this section names below.

**Build: rides along, and KEP-2.31 relies on it.** Not designed in this KEP, but a flow here breaks without it.

| What | Files | Why KEP-2.31 needs it |
| --- | --- | --- |
| Names per install: `--rbac-configmap`, `--customisation-configmap`, `--platform-roles-configmap`, `--dex-config-secret`, the signing key `velaux-token-signing-key-<16 hex>` (the old shared `velaux-token-signing-key` is never read, so every session ends on upgrade) | `pkg/server/config/config.go`, `svc/group_mapping.go`, `svc/customisation.go` (the name only), `svc/system_info.go`, `svc/service.go` | A portal and a hub on one cluster (`localHub`, `joinLocalPortal`). |
| Disabled users refused at sign-in, on their tokens and on refresh (14012) | `svc/authentication.go`, `api/authentication.go`, `bcode/014_user.go` | Identity refusals, SCIM deactivation, L16 checks 6 and 7. |
| Platform roles from groups: the `platformRoles` key, `User.GroupPlatformRoles`, `SyncUserGroupMappings`, `PlatformRolesFor` | `svc/group_mapping.go`, `model/user.go`, `charts/velaux/templates/platform-roles.yaml` | SCIM groups giving platform roles; the portal's group roles held to their ceiling. |
| The last-admin guard (14020) | `svc/user.go`, `svc/scim_users.go`, `svc/scim_groups.go` | SCIM may never deactivate or demote the last admin who can sign in. |
| Read actions `health`, `status`, `resources`, `schema`, `spec`, `properties`, and `detail` implying the first five | `svc/rbac.go`, `utils/permission.ts` | Permission sets and the portal roles ceiling are written in them. |
| Built-in sets `health-reader`, `catalog-reader`, `schema-reader` | `svc/permission_set.go` | No flow here uses them, but they ship with permission sets and are in every `GET /api/v1/permission_sets`. |
| A JSON body that can't be read is 400 | `api/json_body.go` | Every new route takes JSON. |
| Sync waits for the first admin | `pkg/server/event/sync/worker.go` | A headless hub has no admin until one is made. |

**Leave out: not KEP-2.31.** Leaving these out drops their routes from `route_access.txt` and their fields from
`SystemInfoResponse`; regenerate the golden after.

| Feature | Files |
| --- | --- |
| Sign-in hardening: `--sso`, `--disable-password-login`, `--public-url`, `--init-admin-secret`, the password sign-in switch (`PUT /api/v1/system_info/password_sign_in`, 12014 to 12017), login set by the install (12018) | Those parts of `pkg/server/config/config.go`, `svc/authentication.go`, `svc/system_info.go`, `api/system_info.go`, `bcode/012_authentication.go`; `pages/PlatformSetting/index.tsx` (the switch), the 12017 title in `utils/authError.ts` |
| Config distribution and Config CRDs | `svc/config.go` (part), `svc/config_crd.go`, `config_distribution.go`, `config_secrets.go`, `api/config.go`, `bcode/016_config.go`; UI `pages/Configs/`, `pages/ProjectSummary/components/ConfigDistribution/` and `Configs/`, `extends/ImageSecretSelect/`, `utils/configDistribution.ts`, `configSource.ts` |
| Addon plans, upgrades, drift, registries, install-with | `svc/addon.go` (part), `addon_plan.go`, `addon_upgrade.go`, `crate_owner.go`, `api/addon.go`, `bcode/005_addon.go`; UI `pages/Addons/components/` (`detail`, `drift`, `plan`, `registry-manage`), `components/InstallWithChoice/`, `UpgradeAcknowledgeDialog/`, `utils/addonDocs.ts`, `addonDrift.ts`, `chartSource.ts`, `conditions.ts`, `enabledAddons.ts`, `installWith.ts`, `latest.ts`, `upgradeAcknowledge.ts` |
| Definitions, crates and DefKit | `svc/definition.go` (part), `definition_doc.go`, `definition_place.go`, `definition_redirect.go`, `definition_usage.go`, `defkit.go`, `trait_applies_to.go`, `pkg/server/utils/definition_type.go`, `bcode/007_definition.go`, `api/definition.go` (part); UI `components/RedirectTag/`, `RedirectedNotice/`, `RequiresAddon/`, `TypeLabel/`, `VersionSelect/`, `DefinitionCode/`, `layout/DefinitionDetails/`, `pages/Definitions/`, `utils/definitionLifecycle.ts`, `definitionSearch.ts`, `definitionType.ts`, `sha256.ts`, `redirects.ts`, `requiresAddon.ts`, `stepTypeName.ts`, `utils/utils.ts` (pickers) |
| Generated forms | `components/UISchema/`, `DefinitionPropertiesForm/`, `extends/*`, `utils/formLayout.ts`, `formProperties.ts`, `fallbackUIType.ts`, `generate.ts`, `oneOf.ts`, `optionLabels.ts`, `kvList.ts`, `quantity.ts`, `schedule.ts`, `switchMap.ts`, `yamlMap.ts`, `propertiesSource.ts`, `rowTitle.ts`, `i18nOptions.ts` |
| Applications, workflows, expressions, reports | `svc/application.go` (part), `application_reconciliation.go`, `application_source.go`, `expression.go`, `expression_components.go`, `shared_workflow.go`, `workflow.go` (part), `pipeline.go` (part), `report.go` (part), `repository/workflow.go`, `api/application.go`, `api/pipeline.go`, `--enable-cel-expressions`, the `workflowLoops` and `globalSharedWorkflows` capabilities; UI `pages/ApplicationConfig/`, `ApplicationInstanceList/`, `ApplicationList/`, `ApplicationStatus/`, `ApplicationWorkflowStudio/`, `PipelineStudio/`, `PipelineListPage/`, `SharedWorkflows/`, `Reports/`, `EnvPage/`, `components/WorkflowStudio/`, `WorkflowYAML/`, `TreeGraph/`, `layout/Application/`, `utils/expressionMode.ts`, `sharedWorkflows.ts`, `source.ts` |
| Customisation and menus of other features | `svc/customisation.go`, `services/CustomisationService.ts`, `pages/PlatformSetting/components/Customisation/`, `utils/terminology.ts`, `docsLink.ts`, `theme-default.less`; in `MenuService.tsx`, the Provisioning and Operations sections, Modules, DefKit, Packages, Reports and Project Access |
| Fixes | `pkg/server/domain/query/secrets.go` (Secret values hidden in VelaQL views), `pkg/server/event/sync/store.go` (records sharing a name), `utils/telemetry.ts`, `scripts/webpack/webpack.common.js` |
| Repo plumbing | `.github/dependabot.yml`, `.github/workflows/back-port.yml`, `issue-commands.yml`, the codecov bump in `server-test.yml` |
| Chinese strings | `locals/Zh/zh.json`, for every feature; keep the KEP-2.31 ones |

A file marked (part) carries KEP-2.31 changes beside the other feature's. In such a file, KEP-2.31 is: the user on the
request context, reads and writes as VelaUX (`AsVelaUXAdmin`, `NewServerClient`), platform definitions read as VelaUX,
and the RBAC checks on the routes.

## 3. Build order

Each step ends in something testable on its own. Later steps assume the earlier ones.

```mermaid
flowchart LR
  A[1 Narrow role] --> B[2 Keys]
  B --> C[3 Acting as a user]
  C --> D[4 Runtime API base]
  D --> E[5 Portal mode and joining]
  E --> F[6 Switcher]
  E --> G[7 All Hubs]
  C --> H[8 Integrations and jobs]
  C --> I[9 SCIM]
  G --> J[10 Releases]
```

| # | Step | What to build | Proof |
| --- | --- | --- | --- |
| 1 | Narrow role | Impersonation on by default. The user on every request context; VelaUX's own work through `NewServerClient` or `AsVelaUXAdmin`. Split `kubevela:ux` into `kubevela:ux:admin`, `kubevela:ux:reader` and `kubevela:ux:role:<role>`, with the upgrade migration. `rbac-hub.yaml`. Platform definitions read as VelaUX, written as the user. | Unit: `auth_impersonation_test.go`, `rbac_as_velaux_test.go`, `definition_read_test.go`, `pipeline_context_test.go`, `features/server_test.go`. Live: the narrow-role sweep and the upgrade run (L1, L2 in [testing.md](testing.md)). |
| 2 | Keys | `vsk_` keys of three scopes, permission sets, the key gate closed by default, the creator ceiling, machine access, last use, rate limits and call limits. Service Keys, Permission Sets and Integrations pages on a lone hub. | Unit: `service_key_test.go`, `key_sets_test.go`, `key_creator_test.go`, `key_gate_test.go`, `ratelimit_test.go`, the key fuzz targets. Live: L3 (keys on a lone hub), L12 (rate limits). |
| 3 | Acting as a user | `PortalTrust` on the hub; a portal-scope key carrying `X-VelaUX-Identity` (IdP ID token or portal-signed Ed25519 JWS), `-Groups`, `-Limit`, `-Job`, `-Background`; `portal-<hash>` users; the portal roles ceiling; connector and group gates. | Unit: `portal_trust_test.go`, `portal_ceiling_test.go`, `hub_connectors_test.go`, `hub_required_groups_test.go`, `portal_token_fuzz_test.go`. Live: the attack checks (L16) with a hand-made portal key. |
| 4 | Runtime API base | `hubBase()` from the address; axios base, history basename and SystemJS base all from it; `rootConfig` for sign-in; drop the per-method base. | UI: `hubBase.test.ts`. Live: the stand-in proxy spike (L4): no request leaves `/hubs/eu`. |
| 5 | Portal mode and joining | `--mode=portal`, `InitAPIBean(mode)`, the hub registry, key Secrets, the forwarder with header stripping, 30s health, renewal by share of life, trust drift, join tokens, the hub's start-up join, local hub, serving TLS, the chart in both modes. | Unit: `hub_join_test.go`, `hub_local_test.go`, `join_wait_test.go`, `hub_forward_test.go`, `hub_health_test.go`, `portal_mode_test.go`, `pkg/chart/*`. Live: L5, L7, L8, L13, L19, L20. |
| 6 | Switcher | `HubPicker` in the top bar, `menuAt`, `pageMode`, `WrongMode`, `Refused`, `pageRefusal`, the portal home and Manage Hubs. | UI: `hubBase.test.ts`, `pageRefusal.test.ts`. Live: L21 (UI walk and wrong-mode pages). |
| 7 | All Hubs | Fan-out as the user, per-replica cache keyed by everything that changes the answer, paging with a 3s wait, definitions and addons grouped by hash, NDJSON. | Unit: `all_hubs_*_test.go`, benchmarks. Live: L6 (two real hubs), L9 (50-hub fleet), L18 (hub down). |
| 8 | Integrations and jobs | Token integrations keyed by issuer and audience, rules to accounts, installed integrations, CI jobs through the portal with hub-pinned issuers. | Unit: `token_integration_test.go`, `token_integration_installed_test.go`. Live: L10, L11. |
| 9 | SCIM | `/scim/v2` on portal and hub, secrets, leases, personal details, groups to roles, groups carried to hubs; a hub behind a portal refuses SCIM secrets. | Unit: `scim_*_test.go`, `portal_scim_groups_test.go`, `lease_test.go`. Live: L14, L15. |
| 10 | Releases | Release path, stage (server-side dry run on each hub), deploy, promote, stop, conflicts, drift stamps, watches with a leader, registries, hub release installs; behind `EnableRollouts` and the experimental switch. | Unit: `release_*_test.go`, `portal_leader_test.go`. Live: L17. |

## 4. VelaUX

### Routes and pages

"Where" says where the page renders. A portal page opened on a hub, or a hub page opened at the portal root, renders
`WrongMode` instead of calling an API that isn't there. Permissions are the menu's (`MenuService.tsx`); the server's own
check for each route is in `pkg/server/interfaces/api/testdata/route_access.txt`.

| Route | Page | Shows | API | Permission | Where |
| --- | --- | --- | --- | --- | --- |
| `/` | Hubs (`PortalHubs`) | A card per hub: alias, name, Reachable or "unreachable since", URL, labels, KubeVela version, Checked time, Clusters and Open links. | `GET /api/v1/hubs` | Signed in | Portal root. A hub redirects to `/applications`. |
| `/settings/hubs` | Manage Hubs | Hub table (Hub, Labels, URL, CA bundle, Trust, Required groups, Key ends, Added, Actions), Add Hub, Join Token, Group hubs by, What each hub should trust. | `GET/POST /api/v1/hubs`, `PUT/DELETE /api/v1/hubs/{hub}`, `POST /api/v1/hubs/join_tokens`, `GET/PUT /api/v1/hub_settings`, `GET /api/v1/hub_settings/trust` | Menu `hub:*` create; Join Token `hub:*` join; Group hubs by `hub:*` update; Edit and Remove `hub:<name>` update and delete | Portal only |
| `/all/applications` | All Hubs Applications | Every hub's applications: search, hub filter, labels, health chips, read progress and age. | `GET /api/v1/all/applications` (paged) | Signed in | Portal root |
| `/all/projects` | All Hubs Projects | Projects per hub. | `GET /api/v1/all/projects` | Signed in | Portal root |
| `/all/clusters` | All Hubs Clusters | Clusters per hub, with detail. | `GET /api/v1/all/clusters`; detail `GET /hubs/{hub}/api/v1/clusters/{c}` | Signed in | Portal root |
| `/all/definitions` | All Hubs Definitions | Definitions grouped by name and version: "<k> versions" where hubs disagree, with the paths that differ. | `GET /api/v1/all/definitions`, `GET /api/v1/all/definitions/{name}/versions/{id}` | Signed in | Portal root |
| `/all/addons` | All Hubs Addons | Addons grouped by name and version, "On n of m". | `GET /api/v1/all/addons` | Signed in | Portal root |
| `/all/releases`, `/all/releases/:releaseID` | Rollouts and a rollout | Rollout path, Rollouts, Watches and Registries tabs; a rollout's conflicts and per-hub results. | `/api/v1/releases...`, `/api/v1/release_watches...`, `/api/v1/artifact_registries...`, `PUT /api/v1/hub_settings/release_path`, `GET /api/v1/hubs`, `GET /api/v1/users` | `release:*` list; menu shown only when the experimental feature is on | Portal only |
| `/service-keys` | Service Keys | Keys of each kind (Personal, Service and Portal Access Key), permission sets, hub labels (portal), allowed networks, expiry, last use, revoke; Portal trust on a hub. | `GET/POST /api/v1/service_keys`, `DELETE /api/v1/service_keys/{id}`, `GET/PUT /api/v1/portal_trust` (hub), `GET /api/v1/permission_sets`, `GET /api/v1/token_integrations/machine_access`, `GET /api/v1/users` | `serviceKey:*` list; Portal trust needs `portalTrust:*` update | Both |
| `/integrations` | Integrations | How machines sign in here, integrations, rules, test a token. | `/api/v1/token_integrations...`, `GET /api/v1/permission_sets`, `GET /api/v1/users` | `tokenIntegration:*` list | Both |
| `/permission-sets` | Permission Sets | Sets, grants, Check Access. | `/api/v1/permission_sets...`, `GET /api/v1/permission_actions`, `GET /api/v1/effective_permissions`, `GET /api/v1/projects` | `permissionSet:*` list | Hub only in the UI (gap, below) |
| `/projects/:projectName/permission-sets` | A project's permission sets | The project's grants. | `GET /api/v1/projects/{p}/permission_sets`, grant and revoke | Project tab | Hub only |
| `/settings` | Platform settings | Adds User provisioning (SCIM), and Experimental features at the portal root. The Password sign-in switch beside them is sign-in hardening, not KEP-2.31. | `PUT /api/v1/system_info/password_sign_in`, `PUT /api/v1/system_info/experimental_features/{f}`, `/api/v1/scim_secrets...`, `/api/v1/scim_settings` | `systemSetting` update | Both |
| `/users` | Users | Service accounts (no password or email), "Service account, Global Portal" copies, SCIM-managed users. | `POST /api/v1/users` with `service: true` | `user:*` list | Both |
| `/roles` | Platform Roles | Unchanged page, now on the portal too. | as before | `role:*` list | Both |
| `/settings/group-mappings` | Group Mappings | Unchanged. | as before | `role:*` update | Hub only |
| `/hubs/<hub>/...` | Any hub page | The hub's own page, through the portal's forwarder, as the signed-in user. | The hub's API under `/hubs/<hub>/api/...` | The user's roles on that hub | Portal |

### Menus

`Menu` (`packages/velaux-data/src/types/menus.ts`) gains four optional fields:

| Field | Type | Meaning |
| --- | --- | --- |
| `portal` | `'only' \| 'also'` | Where the menu shows when VelaUX is a portal. `only`: at the portal root and nowhere else. `also`: at the root as well as on hubs. Unset: on hubs only. |
| `allHubs` | `string` | The All Hubs page (`/all/...`) the menu opens at the portal root, in place of its hub page. |
| `experimental` | `string` | The experimental feature the menu belongs to (`releases`). The menu shows, marked Experimental, only while an admin has switched it on. |
| `onlyOnHubs` | `boolean` | Set by `menuAt`, not declared: the menu is greyed at the portal root because only a hub's pages have it. |

`menuAt(menu, portalRoot)` (`utils/hubBase.ts`) decides how a menu shows:

| Where | Menu | Shows as |
| --- | --- | --- |
| A hub page, or a lone VelaUX | `portal: 'only'` | Not shown. |
| A hub page, or a lone VelaUX | Anything else | As declared. |
| Portal root | `portal` set | As declared, with its permission checked. |
| Portal root | `allHubs` set | Its `to` and `relatedRoute` become the All Hubs page, `comingSoon` off, no permission check. |
| Portal root | Workspace `admin`, no `portal`, no `allHubs` | Not shown. |
| Portal root | Anything else | Greyed (`comingSoon` and `onlyOnHubs` on), no permission check, with the hint "Open a hub to use this". |

A menu is then left out when its permission fails (`checkPermission(..., '?')`), or when it names an experimental feature
that is off. The sidebar shows every workspace's sections but the admin workspace's, which open from the user's menu.
Plugin menus are never loaded at the portal root.

`pageMode(menus, path, portalRoot)` is whether a page belongs where it was opened: `ok`, `hubs-only` or `portal-only`.
`/` and any path no menu's `relatedRoute` matches are `ok` everywhere. At the portal root a menu's All Hubs page is
`ok`; otherwise a page is `ok` if any menu naming it has `portal` set, else `hubs-only`. Anywhere else a page is `ok` if
any menu naming it is not `portal: 'only'`, else `portal-only`. A page that is not `ok` renders `WrongMode`.

The KEP-2.31 menus:

| Label | Section | Workspace | `to` | Permission | `portal` | Other |
| --- | --- | --- | --- | --- | --- | --- |
| Hubs | Global Portal | `continuous-delivery` | `/` | none | `only` | relatedRoute `^/$` |
| Manage Hubs | Global Portal | `continuous-delivery` | `/settings/hubs` | `hub:*` create | `only` | |
| Rollouts | Global Portal | `continuous-delivery` | `/all/releases` | `release:*` list | `only` | `experimental: 'releases'` |
| Users | Admin | `admin` | `/users` | `user:*` list | `also` | |
| Platform Roles | Admin | `admin` | `/roles` | `role:*` list | `also` | |
| Permission Sets | Admin | `admin` | `/permission-sets` | `permissionSet:*` list | unset (gap, below) | |
| Service Keys | Admin | `admin` | `/service-keys` | `serviceKey:*` list | `also` | |
| Integrations | Admin | `admin` | `/integrations` | `tokenIntegration:*` list | `also` | |
| Settings | Admin | `admin` | `/settings` | `systemSetting` update | `also` | |

The Global Portal section comes first. These existing menus gain `allHubs`: Applications (`/all/applications`), Addons
(`/all/addons`), Definitions (`/all/definitions`), Clusters (`/all/clusters`) and Projects (`/all/projects`). Icons come
from `react-icons` and are free to choose.

The portal home and the switcher:

![Hubs, the portal home](images/portal-hubs.png)

![The hub switcher open at the portal root](images/portal-switcher.png)

Manage Hubs and a join token:

![Manage Hubs](images/portal-manage-hubs.png)

![Join Token dialog with the hub's start command](images/join-token.png)

All Hubs:

![All Hubs Applications](images/portal-all-applications.png)

![All Hubs Definitions grouped by version](images/all-definitions.png)

Rollouts (releases):

![Rollouts with the rollout path](images/releases-rollouts.png)

![Stage a rollout](images/releases-stage.png)

![A rollout with conflicts and a skipped hub](images/rollout-detail.png)

Service Keys and Portal trust on a hub:

![New access key](images/new-key.png)

![Portal trust on a hub](images/portal-trust.png)

Integrations and machine access:

![Integrations with How machines sign in here](images/machine-access.png)

![An integration and its rules](images/integrations.png)

Permission Sets, Check Access:

![Permission Sets with Check Access](images/permission-sets-check.png)

SCIM on a portal, and on a hub behind one:

![User provisioning (SCIM)](images/scim.png)

![SCIM on a hub behind a Global Portal](images/hub-scim.png)

### Hub base

The hub comes only from the address. Nothing is set at build time beyond `BASE_DOMAIN` (`getDomain().APIBASE`, usually
empty).

| Piece | Where | How |
| --- | --- | --- |
| `hubBase()` | `utils/hubBase.ts` | `/^\/hubs\/([^/]+)/` on `window.location.pathname`; `/hubs/<hub>` or `''`. |
| API client | `services/BackendService.ts` | axios `baseURL = hubBase() + APIBASE`. Methods pass the URL alone, so the base is applied once. |
| Token refresh | `services/BackendService.ts` | `${APIBASE}/api/v1/auth/refresh_token`: the token belongs to whoever served the page. |
| `rootConfig` | `api/request.ts` | `{ baseURL: getDomain().APIBASE }` per call, for calls that must reach the portal from a hub page. Used by sign-in, sign-out, admin setup, `signInLoginType`, `signInDexConfig`, the picker's `GET /api/v1/hubs`, `Refused` and Cloud Shell's `GET /api/v1/hubs/{hub}`, and `GET /api/v1/hub_settings`. |
| Router | `services/LocationService.ts` | `createBrowserHistory({ basename: hubBase() || '/' })`. |
| Plugins | `services/PluginService.ts` | SystemJS `baseURL: hubBase() + '/public'`. Plugin menus are skipped at the portal root. |
| Mode | `model/user.ts`, `utils/hubBase.ts` | `GET /api/v1/system_info` goes through the hub base, so a hub page records that hub's mode, experimental features and capabilities. `isPortalRoot` is `mode === 'portal' && hubBase() === ''`. No page mounts before the mode is known. |
| Sign-in | `ResetLogin` | Sends the user to `/login` at the root, so sign-in always happens on the portal. Hub pages still ask the hub for its login type, Dex config and the user's permissions. |
| Capabilities | `utils/useCapabilities.ts` (from #1003), `utils/capabilities.ts` | Read through the hub base, so a 1.10 hub hides resync and restart while a 1.12 hub beside it shows them. |

### Hub picker as built

- It sits in the top bar (`layout-topbar-start`, beside the project picker), not in the sidebar.
- Options: "All hubs" first, then hubs grouped by the portal's group-by label (default `region`), each with its alias and
  KubeVela version. Search covers name, alias, labels and version.
- Hubs closed to the user (required groups) are left out.
- There is no reachability badge. "Unreachable since" shows only on the portal home cards.
- It reads `GET /api/v1/hubs` from the root and leaves out hubs marked `closed`. With no hubs, or on a lone VelaUX, it
  is not drawn.
- Picking is a full page load (`window.location.assign`): the router, API client and plugins all read the hub from the
  address. Where it goes:

  | From | Picked | Goes to |
  | --- | --- | --- |
  | A hub page `/hubs/<a>/<section>/...` | Hub `b` | `/hubs/<b>/<section>` (`switchHubPath`: the first path segment is kept, not the object, which `b` may not have) |
  | A hub page | All hubs | The All Hubs page paired with the page (`allHubsPath`), or `/` |
  | A portal page (`/`, `/all/...`, `/settings/hubs`) | Hub `b` | `/hubs/<b>` plus the hub page paired with the All Hubs page (`hubPathFromAllHubs`), or `/hubs/<b>/` |
  | The same hub, or All hubs at the root | | Nothing |

  The pairs (`allHubsPages`), matched as the path or a path under it:

  | All Hubs page | Hub page |
  | --- | --- |
  | `/all/applications` | `/applications` |
  | `/all/projects` | `/platform/projects` |
  | `/all/clusters` | `/clusters` |
  | `/all/definitions` | `/definitions` |
  | `/all/addons` | `/addons` |

- A hub that refuses the user shows `Refused` with "Pick another hub".
- Cloud Shell on a hub page offers to open the same page on the hub's own VelaUX. The footer item is hidden at the
  portal root.

### All Hubs pages

Each page is, top to bottom: a title and subtitle; `HubWarnings`; a filter bar (search, a Hub select whose options show
each read hub's count, Hub labels, Refresh); `HubReadProgress`; the list; and `HubPageMore` ("Showing <n> of <total>
<noun>" with Show more, 50 at a time, at most 500 kept).

- A hub still being read is `pending`. It counts in the progress line, not in "n of m", and the page asks the portal
  again every 2s while any hub is pending, otherwise every 30s while the tab is visible.
- "n of m" counts hubs read and answered (no error, not pending) that the hub label filter keeps. It shows only with no
  single hub chosen.
- Definitions: "Across hubs" is "<k> versions" where hubs hold more than one, "On n of m hubs" where some lack it, or
  "Same everywhere". A row opens a version table: Version (number and id), Hubs (each with its KubeVela), "Differs from
  version 1 in" (the `differs` paths), View spec (a dialog titled `<name> @ <id>`, "Held by" the hubs, the spec as
  YAML), and a Missing row naming hubs without it. A Type select filters Component, Trait, Policy, Workflow Step.
- Addons: "Enabled on" lists hubs (by version where versions differ); "Across hubs" is "Versions differ", "On n of m" or
  "Same".
- Applications: Card or Table view, health chips with counts from the page, Labels filter.
- Clusters: cards with the cluster's status ("Healthy", "Unhealthy", else neutral, "Unknown" when none); a card opens
  `ClusterDetails`, which reads the hub's `GET /hubs/<hub>/api/v1/clusters/<name>`.
- Hub lists show 5 hubs then "+N more", and "Show fewer" once opened past 6. A hub's hover shows its name, labels and
  KubeVela version.

### Permission picker and rule editor

- `RulesField` gets what a rule may name from `ruleChoices`: on a hub or lone VelaUX, its own `GET
  /api/v1/permission_actions` and projects. At the portal root, the union (`mergeKnown`) of its own actions and every
  hub's `GET /hubs/<hub>/api/v1/permission_actions` (resources and actions joined, each hub's failure ignored), with
  projects from `GET /api/v1/all/projects`. A key's rules are checked on the hubs, so the picker offers what they have.
- `PermissionPicker` nests each resource under the nearest resource its path is below, and groups the top level:
  Delivery (`project`, `sharedWorkflow`, `release`, `releaseWatch`), Platform (`cluster`, `target`, `hub`, `addon`,
  `addonRegistry`, `definition`, `defkit`, `package`, `config`, `configTemplate`, `artifactRegistry`, `cloudshell`,
  `managePlugin`, `systemSetting`), Access (`user`, `role`, `permission`, `permissionSet`, `serviceKey`,
  `tokenIntegration`), and Other. A filter ("Filter, such as workflows or clusters") keeps matching rows and their
  parents.
- Each resource has a level: None, Read (`list`, `detail`, `status`, `health`, where the resource has them), Write
  (Read plus `create`, `update`, `apply`), Manage (`*`), or Custom (any other set of actions). A level that grants
  nothing, or the same as the level before, is not offered.
- Picked actions become one Allow rule per resource, every name `*` except `project:{projectName}`, or one resource per
  picked project. Rules the picker cannot show (a Deny, a named resource below a project, projects differing between
  rules) open in `RuleEditor` instead: Allow or Deny, resources, actions, and Add rule.

### UI text a rebuild must match

Strings the code shows, quoted exactly. Most go through `Translation` or `i18n.t` and have a Chinese entry in
`locals/Zh/zh.json`; some are plain text in the JSX, and the files named say which.

**Signed out** (`utils/authError.ts`, the dialog title by business code):

| Code | Title |
| --- | --- |
| 12013 | `Your session has ended(12013)` |
| 12004 | `The token is invalid(12004)` |
| 12017 | `Password sessions were ended; sign in through SSO(12017)` (sign-in hardening) |
| 14012 | `Your account is disabled(14012)` |
| any other, or a failed refresh | `The token is expired(12010)` |

**Refused** (`components/Refused/`). A page refused as a whole shows the harbour picture with the hub's alias (or name)
on its sign, `Harbour` on a lone VelaUX, then:

- heading `Forbidden`;
- for a page whose menu permission the user lacks: `You may not open this page here:` and the menu's label;
- through a portal, a button `Pick another hub`, which goes to `/`.

A hub refuses who is signed in when a read answers 403 with code 26018, 26020, 26023 or 26025, or 403 on
`/api/v1/auth/user_info`. The first such answer refuses every page once; the hub's message (or `This hub refuses you.`)
is kept but not shown, since what a hub requires would tell an outsider how to get in. The picture's label is
`<name> turns the ship away`, or `The harbour turns the ship away` with no name.

**Wrong mode** (`components/WrongMode/`):

| Mode | Where | Text |
| --- | --- | --- |
| `hubs-only` | Portal root | `This page belongs to a hub, not the Global Portal. Pick a hub above to open it there.` |
| `portal-only` | A hub page under a portal | `This page is on the Global Portal, not a hub.` then a link `Open it there` to the same path at the root |
| `portal-only` | A lone hub | `This page is only on a Global Portal, and this VelaUX is a hub.` |

**Cloud Shell on a hub page** (`layout/CloudShell/onHub.tsx`): a confirm titled `Cloud Shell runs on the hub`, saying
`Cloud Shell opens on {{hub}} itself, not through the Global Portal. You may need to sign in there.`, with OK labelled
`Open {{hub}}` (the alias, or name). OK opens `hubOwnPage(hub.url)` in a new tab. A hub with no URL gives the error
`This hub has no address to open`.

**All Hubs** (`components/AllHubs/`): the warning title `<failed> of <total> hubs could not be read in full; the rest
are shown` (not translated), then one line per distinct error, `<error>:` and the hubs. While reading: `Reading hubs
<done> / <total>`, with ` (<n> failed)` when some failed. Once read, where the oldest answer is a minute old or more:
`Hub data as of <n> min ago. Refresh reads every hub live.`

**Join token** (`pages/ManageHubs/`): a dialog titled `Join token`:

> One hub may join with this token, until <expiry>. It is shown only now. The hub makes its own portal access key and
> trusts this Global Portal's key, so there is nothing else to copy.

then the token with a copy button, `On the hub's cluster:` and this command, with the portal's origin and the token
filled in:

```
kubectl -n vela-system create secret generic velaux-join \
  --from-literal=token=<token>
vela addon enable velaux \
  portal.url=<portal origin> \
  portal.joinTokenSecret=velaux-join \
  portal.hubName=<name> portal.hubURL=https://<hub's VelaUX>
```

**Keys off.** On Service Keys, while personal or service keys are off, a warning: `Personal and service access keys
are` (or `Personal access keys are`, or `Service access keys are`) `switched off here, so they are refused, made or
used; machines sign in through Integrations. Portal access keys still work.` On Integrations, under `How machines sign
in here`:

| Switch | Help |
| --- | --- |
| `Allow personal access keys` | `Off refuses every key a person makes to act as themselves, made or used.` |
| `Allow service access keys` | `Off refuses every key for a service account, made or used, so machines sign in only through integrations. Either way keys are kept, so switching back restores them, and portal access keys are never affected.` |
| `Allow glob patterns in rules` | `Off, rules match a claim exactly or by how it starts, and any glob rule stops matching.` |
| `Read-only keys for` (users, groups) | `Personal and service keys made by these users, or by anyone in these groups, may only list and read, however much their permission sets allow. Their keys already made are held to it too.` |

**Manage Hubs values.** CA bundle: `Own CA` or `System`. Trust: `Needs fixing (<n>)` with the issues on hover and `Fix
it on the hub: Service Keys, Portal trust. The values are under What each hub should trust, above.`; `As needed` once
checked; `Not told` for a reachable hub too old to say; else `Not known yet`. Required groups: the groups, or
`Anyone`. Key ends: the date, `Never: replace it`, or `Not known yet`.

**Elsewhere.** Hub picker: `All hubs`. Portal home badges: `Checking`, `Reachable`, `Unreachable`, with
`Unreachable since <time>` or `Never reached`; empty: `No hubs yet. An admin adds them under Manage Hubs.` Key kinds:
`Personal Access Key`, `Service Access Key`, `Portal Access Key`. Experimental tag: `Experimental`, with the hint
`Switched on in Platform settings, and it may change.` The Experimental features card: `Experimental features are off
until switched on here, and may change. Switching one off hides it and keeps what it holds.`, its one feature
`Rollouts`, and `Switched on; reloading` or `Switched off; reloading`. SCIM on a hub behind a portal: `This hub takes
people and groups from its Global Portal. Point your identity provider at the portal instead.`

Form labels, help text and the remaining strings of these pages are in the files named; the screenshots above show them
in place.

### Known UI gaps

| Gap | Detail |
| --- | --- |
| Plugin logos load from the root | `hubPath()` exists and is tested but no production code calls it; `utils/icon.tsx` doesn't exist. Logos render as `'/' + src` (`plugin-card/index.tsx`, `AppRootPage/index.tsx`), so through a portal they load from the portal, not `/hubs/<hub>/public/plugins/...`. |
| Permission Sets missing on the portal | The portal serves every `/api/v1/permission_sets` route, but the menu has no `portal` key, so `/permission-sets` at the portal root shows "This page belongs to a hub". Portal sets are chosen only from the Service Keys and Integrations forms. |
| Webhook and Dex URLs from `window.location` | The trigger webhook URL is built from the browser's host with no `/hubs/<hub>`, and the portal has no webhook route. The Dex issuer default in platform settings is built the same way. They need the hub's own address from the registry. The SCIM endpoint is built the same way, harmless since a hub behind a portal refuses SCIM secrets. |
| Rollouts and releases | The menu, page title and tab say Rollouts. The route (`/all/releases`), the API and the server say releases. |
| A down hub | Opening a hub that is down gives the forwarder's unreachable error as a toast on each call; there is no page-level stand-in. |

## 5. CLI

None is built. The CLI parity plan agreed `vela hub`, `vela release`, `vela service-key`, `vela user`, `vela pipeline` and
`vela login` as a later stage; it is not started.

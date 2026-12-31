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
| Per-hub capabilities | `reconcileInterval` and `workflowRestart` from v1.11.0; `workflowLoops` and `globalSharedWorkflows` from v1.12.0-alpha.1. An unreadable version means all on. |
| Releases (Rollouts) | 1.12 or later. Older hubs, or hubs of unknown version, are skipped and never called. |
| Release installs of addons and crates | The hub's controller needs `EnableAddonComponent`; crates also need the crate component gate. |
| The portal's own cluster | Needs no KubeVela at all. |

The KubeVela version is read from the controller Deployment in vela-system, so VelaUX's ServiceAccount needs `list` on
Deployments there.

### Dex

Live tests ran Dex `v2.41.1` in Docker with memory storage. The dex addon installs its chart 0.15.3 and reads only the
`dex-config` Secret. The portal's own Dex config Secret is `velaux-portal-dex-config`, so SSO through the dex addon needs
`dexConfigSecret=dex-config`.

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
| `pkg/server/event/sync/` | Requeue waits for the admin binding at start. |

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
| `svc/user.go`, `svc/user_id.go` (new) | Service accounts, call limits, acting users, install-owned account guard, last-admin guard, `newUserID`. |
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
| `svc/portal_identity.go` (new) | Portal side: `IdentityFor`, `LimitFor`, `GroupsOf`, kept login Secrets, the Ed25519 signing key. |
| `svc/portal_ceiling.go` (new) | Ceiling values on the context, `portalViewable`, `withinCeiling`. |
| `svc/portal_scim_groups.go` (new) | `X-VelaUX-Groups`: the portal signs SCIM groups, the hub takes them. |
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
| `pkg/server/infrastructure/datastore/...` | Add-if-absent on every store (MongoDB `_id` is the primary key), SQL serialisers for list fields, kubeapi index values hashed into valid labels, sort by string field. |

### Chart

| File | What it does |
| --- | --- |
| `charts/velaux/` (new) | The whole chart: `values.yaml`, `values.schema.json`, `_helpers.tpl` (names per mode, server flags), `deployment.yaml`, `validate.yaml` (install-time refusals), `portal-made.yaml` (empty Secrets, ConfigMap and Lease the portal fills). |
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
| `utils/pageRefusal.ts`, `capabilities.ts`, `hubReads.ts`, `experimental.ts` (new or changed); `components/ExperimentalTag/` (new) | Refusals, capabilities, hub label helpers, experimental switches. |

### UI: pages

| File | What it does |
| --- | --- |
| `pages/PortalHubs/` (new) | Portal home. |
| `pages/ManageHubs/` (new) | Hub registry, join tokens, trust. |
| `pages/AllHubsApplications/`, `AllHubsProjects/`, `AllHubsClusters/`, `AllHubsDefinitions/`, `AllHubsAddons/` (new); `components/AllHubs/` (new) | All Hubs lists and their shared parts. |
| `pages/Releases/` (new) | Rollouts, path, watches, registries. |
| `pages/PlatformSetting/components/Experimental.tsx`, `components/Scim/` (new); `components/ScimExpiryNotice/` (new); `pages/PlatformSetting/index.tsx` | Experimental switch, SCIM, password sign-in switch. |
| `pages/ServiceKeys/`, `PermissionSets/`, `ProjectPermissionSets/`, `TokenIntegrations/` (new) | Access Keys, Permission Sets, Integrations. |
| `components/PermissionPicker/`, `RuleEditor/`, `RulesField/` (new) | Rule pickers. |
| `pages/Users/`, `pages/Login/` | Service accounts, portal copies, SCIM users; sign-in from the root. |
| `api/{hub,permission_set,release,scim,service_key,token_integration}.ts` and `packages/velaux-data/src/api/...` (new) | Clients and types. |
| `utils/authError.ts`, `utils/sha256.ts` | Sign-out titles per refusal code; hashing. |

### In the squash but not KEP-2.31

The squash carries other features. Name them only; nothing in KEP-2.31 depends on them.

- Config distribution and Config CRDs (`ConfigDistribution`, `CreateConfigDialog/SecretSource`, `svc/config_*`).
- DefKit and definition UX (redirects, usage, `RequiresAddon`, `TypeLabel`, `VersionSelect`, crate renames).
- Addon plans, upgrades, drift, registries and install-with (`svc/addon_plan.go` and friends).
- Trait applies-to, expression components, shared workflows, reports.
- Generated forms (`UISchema`, `extends/*`, `utils/formLayout.ts` and the rest).
- Customisation, the Application config page and list, workflow studio, Chinese strings, a telemetry fix.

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
| 2 | Keys | `vsk_` keys of three scopes, permission sets, the key gate closed by default, the creator ceiling, machine access, last use, rate limits and call limits. Access Keys, Permission Sets and Integrations pages on a lone hub. | Unit: `service_key_test.go`, `key_sets_test.go`, `key_creator_test.go`, `key_gate_test.go`, `ratelimit_test.go`, the key fuzz targets. Live: L3 (keys on a lone hub), L12 (rate limits). |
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
| `/settings/hubs` | Manage Hubs | Hub table (Hub, Labels, URL, CA bundle, Trust, Required groups, Key ends, Added, Actions), Add Hub, Join Token, Group hubs by, What each hub should trust. | `GET/POST /api/v1/hubs`, `PUT/DELETE /api/v1/hubs/{hub}`, `POST /api/v1/hubs/join_tokens`, `GET/PUT /api/v1/hub_settings`, `GET /api/v1/hub_settings/trust` | `hub:*` create | Portal only |
| `/all/applications` | All Hubs Applications | Every hub's applications: search, hub filter, labels, health chips, read progress and age. | `GET /api/v1/all/applications` (paged) | Signed in | Portal root |
| `/all/projects` | All Hubs Projects | Projects per hub. | `GET /api/v1/all/projects` | Signed in | Portal root |
| `/all/clusters` | All Hubs Clusters | Clusters per hub, with detail. | `GET /api/v1/all/clusters`; detail `GET /hubs/{hub}/api/v1/clusters/{c}` | Signed in | Portal root |
| `/all/definitions` | All Hubs Definitions | Definitions grouped by name and version, "Differs" where hubs disagree. | `GET /api/v1/all/definitions`, `GET /api/v1/all/definitions/{name}/versions/{id}` | Signed in | Portal root |
| `/all/addons` | All Hubs Addons | Addons grouped by name and version, "On n of m". | `GET /api/v1/all/addons` | Signed in | Portal root |
| `/all/releases`, `/all/releases/:releaseID` | Rollouts and a rollout | Rollout path, Rollouts, Watches and Registries tabs; a rollout's conflicts and per-hub results. | `/api/v1/releases...`, `/api/v1/release_watches...`, `/api/v1/artifact_registries...`, `PUT /api/v1/hub_settings/release_path`, `GET /api/v1/hubs`, `GET /api/v1/users` | `release:*` list; menu shown only when the experimental feature is on | Portal only |
| `/service-keys` | Access Keys | Keys of each kind, permission sets, hub labels (portal), allowed networks, expiry, last use, revoke; Portal trust on a hub. | `GET/POST /api/v1/service_keys`, `DELETE /api/v1/service_keys/{id}`, `GET/PUT /api/v1/portal_trust` (hub), `GET /api/v1/permission_sets`, `GET /api/v1/token_integrations/machine_access`, `GET /api/v1/users` | `serviceKey:*` list; Portal trust needs `portalTrust:*` update | Both |
| `/integrations` | Integrations | How machines sign in here, integrations, rules, test a token. | `/api/v1/token_integrations...`, `GET /api/v1/permission_sets`, `GET /api/v1/users` | `tokenIntegration:*` list | Both |
| `/permission-sets` | Permission Sets | Sets, grants, Check Access. | `/api/v1/permission_sets...`, `GET /api/v1/permission_actions`, `GET /api/v1/effective_permissions`, `GET /api/v1/projects` | `permissionSet:*` list | Hub only in the UI (gap, below) |
| `/projects/:projectName/permission-sets` | A project's permission sets | The project's grants. | `GET /api/v1/projects/{p}/permission_sets`, grant and revoke | Project tab | Hub only |
| `/settings` | Platform settings | Adds the password sign-in switch, User provisioning (SCIM), and Experimental at the portal root. | `PUT /api/v1/system_info/password_sign_in`, `PUT /api/v1/system_info/experimental_features/{f}`, `/api/v1/scim_secrets...`, `/api/v1/scim_settings` | `systemSetting` update | Both |
| `/users` | Users | Service accounts (no password or email), "Service account, Global Portal" copies, SCIM-managed users. | `POST /api/v1/users` with `service: true` | `user:*` list | Both |
| `/roles` | Roles | Unchanged page, now on the portal too. | as before | `role:*` list | Both |
| `/settings/group-mappings` | Group Mappings | Unchanged. | as before | `role:*` update | Hub only |
| `/hubs/<hub>/...` | Any hub page | The hub's own page, through the portal's forwarder, as the signed-in user. | The hub's API under `/hubs/<hub>/api/...` | The user's roles on that hub | Portal |

At the portal root `menuAt` keeps a hub's sidebar sections. A menu with an All Hubs page points there with no permission.
Any other non-admin menu is greyed with "Open a hub to use this". Admin menus without a `portal` key are dropped.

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

Access Keys and Portal trust on a hub:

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
- Picking a hub is a full page load: the router, API client and plugins all read the hub from the address. The section
  is kept, not the object. "All hubs" opens the All Hubs page that matches the current page, or `/`.
- A hub that refuses the user shows `Refused` with "Pick another hub".
- Cloud Shell on a hub page offers to open the same page on the hub's own VelaUX. The footer item is hidden at the
  portal root.

### Known UI gaps

| Gap | Detail |
| --- | --- |
| Plugin logos load from the root | `hubPath()` exists and is tested but no production code calls it; `utils/icon.tsx` doesn't exist. Logos render as `'/' + src` (`plugin-card/index.tsx`, `AppRootPage/index.tsx`), so through a portal they load from the portal, not `/hubs/<hub>/public/plugins/...`. |
| Permission Sets missing on the portal | The portal serves every `/api/v1/permission_sets` route, but the menu has no `portal` key, so `/permission-sets` at the portal root shows "This page belongs to a hub". Portal sets are chosen only from the Access Keys and Integrations forms. |
| Webhook and Dex URLs from `window.location` | The trigger webhook URL is built from the browser's host with no `/hubs/<hub>`, and the portal has no webhook route. The Dex issuer default in platform settings is built the same way. They need the hub's own address from the registry. The SCIM endpoint is built the same way, harmless since a hub behind a portal refuses SCIM secrets. |
| Rollouts and releases | The menu, page title and tab say Rollouts. The route (`/all/releases`), the API and the server say releases. |
| A down hub | Opening a hub that is down gives the forwarder's unreachable error as a toast on each call; there is no page-level stand-in. |

## 5. CLI

None is built. The CLI parity plan agreed `vela hub`, `vela release`, `vela service-key`, `vela user`, `vela pipeline` and
`vela login` as a later stage; it is not started.

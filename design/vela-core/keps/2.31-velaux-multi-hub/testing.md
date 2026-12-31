# KEP-2.31: Testing VelaUX Across Many Hubs

This page lists the tests that ship with KEP-2.31 at velaux `764a4728`
([kubevela/velaux#1031](https://github.com/kubevela/velaux/pull/1031)), the live scenarios it was proven with, and what is
still not proven. The build order and files are in [build.md](build.md); models, endpoints and error codes are in
[reference.md](reference.md); flows and rules are in [design.md](design.md).

## 1. Test inventory

Run the Go tests with `make unit-test-server-local` (on a Mac; it passes `-gcflags=all=-l` for gomonkey), or
`go test -gcflags=all=-l ./pkg/... ./cmd/...`. The service package's Ginkgo suites need envtest assets in
`KUBEBUILDER_ASSETS` (`make setup-test-server` fetches them). Run the UI tests with `yarn test` in
`packages/velaux-ui`.

Paths: `svc/` is `pkg/server/domain/service/`, `api/` is `pkg/server/interfaces/api/`. All files below were added by
the PR unless marked (M), modified.

### Go tests by area

**Narrow role, impersonation and ceilings**

| File | Behaviour covered |
| --- | --- |
| `pkg/server/utils/auth_impersonation_test.go`, `auth_server_test.go`, `auth_client_test.go` (M) | Every auth-client call is made as the user; no user means VelaUX itself; project group rules; the server client acts as VelaUX. |
| `svc/rbac_as_velaux_test.go` | Grants, namespaces, own Secrets and global configs written or read as VelaUX's admin; a webhook trigger deploys as its project. |
| `svc/cluster_ux_test.go` | VelaUX is granted on each joined cluster; clusters read as VelaUX's admin; upgrade keeps bindings. |
| `svc/definition_read_test.go` | System definitions are read as VelaUX. |
| `svc/pipeline_context_test.go` | A run's context is read as the request's user. |
| `svc/velaql_scope_test.go` (M) | VelaQL in a project, every project, or as admin. |
| `svc/rbac_grants_test.go` (M), `svc/rbac_test.go` (M) | Upgrade gives built-in roles management; detail covers read parts; config template is its own resource. |
| `svc/portal_ceiling_test.go`, `portal_ceiling_mutants_test.go` | A hub admin through the portal acts within the portal roles ceiling; view-only checks on actions and wildcards. |
| `svc/portal_project_roles_test.go` | Project roles from portal groups are held to their ceiling; unknown roles refused; IdP-signed group roles taken whole. |
| `pkg/features/server_test.go` | Impersonation on by default; rollouts off by default. |
| `pkg/chart/chart_test.go`, `parity_test.go`, `render_test.go` | The chart is a hub by default, a portal reads only named Secrets, values for the other mode are refused; parity with the catalog's `velaux` and `velaux-portal` addons. |
| `pkg/server/event/sync/requeue_test.go` | Requeue waits for the admin. |

**Keys and permission sets**

| File | Behaviour covered |
| --- | --- |
| `svc/service_key_test.go` | Round trip, refusals, acting user made on demand, a user made at the same moment as a service account refused, allowed networks, default expiry. |
| `svc/service_key_mutants_test.go` | No personal key when the hub can't say keys are on; a new caller address recorded at once. |
| `svc/service_key_concurrency_test.go` | A key rotated twice at once has one successor. |
| `svc/key_sets_test.go` | Key permissions are built-in sets; old names map to sets; a key is held to its sets; upgrade gives keys their sets. |
| `svc/key_creator_test.go` | A key is held to its creator; read-only makers' keys only read. |
| `svc/key_limit_test.go` | A hub reads the sets a portal signed. |
| `svc/last_use_test.go` | Using a key, SCIM secret or integration never rewrites its record. |
| `svc/machine_keys_refusals_test.go` | Unknown keys, keys read back without their secret, deleted integrations, a tested token on a disabled account. |
| `svc/permission_set_test.go` | Grants in a project or every project, edits reach every grant, built-in sets, permission actions match what routes check. |
| `api/authentication_service_key_test.go` | A key acts as the named user; acting user made with no roles; caller address through trusted proxies; a portal call held to signed sets. |
| `api/authentication_mutants_test.go` | Malformed Authorization refused; one answer per bearer refusal; view cookie Secure only over HTTPS; keys refused until every check is wired. |
| `api/key_creator_test.go` | A key's call carries its creator; a portal key needs portal trust. |
| `api/key_gate_test.go` | A key reaches only checked routes and lists only what its sets list. |
| `api/portal_routes_refusals_test.go` | Only a key reads or rotates itself; portal trust only from a well-formed body; the hub list marks hubs closed to the user. |
| `pkg/server/utils/ratelimit/ratelimit_test.go`, `ratelimit_bench_test.go` | Per-key buckets and own rates. |

**Acting as a user**

| File | Behaviour covered |
| --- | --- |
| `svc/portal_trust_test.go` | Identity from the login provider; the hub follows the provider's key rotation; portal-signed identity; a stable name across calls; a newcomer's concurrent calls; bad key refused. |
| `svc/portal_trust_mutants_test.go` | A person's identity naming a job refused; a job account no longer a service account refused; sign-in refused while the provider is unreachable; a limit taken only while current. |
| `svc/portal_trust_log_test.go` | A hub logs the issuer it does not trust. |
| `svc/portal_identity_test.go`, `portal_identity_mutants_test.go`, `portal_identity_refusals_test.go` | The portal signs for local users; one renewal for many hubs; renewal by share of life; an SSO user's token passed on; kept sign-ins and their failures. |
| `svc/service_account_test.go` | No sign-in for service accounts; portal service accounts copied to hubs with no roles; nobody acts as one by name; a key never passes to a new user of the same name; per-account call limit. |
| `svc/hub_connectors_test.go` | A hub takes portal sign-ins only from its connectors. |
| `svc/hub_required_groups_test.go` | A hub takes only members of its required groups; password users refused; service accounts untouched. |
| `svc/hub_groups_test.go`, `hub_groups_portal_test.go` | Group mapping applied once per token; the portal learns hubs' required groups and hides closed hubs, All Hubs included. |
| `svc/user_id_mutants_test.go` | A `portal-` ID is never handed out when the store can't say it's free. |

**Joining, forwarding, registry and health**

| File | Behaviour covered |
| --- | --- |
| `svc/hub_join_test.go` | Hubs join with a token; a label-limited key sees only those hubs; one join per token; the portal CA trusted or refused when unreadable. |
| `svc/hub_local_test.go` | The portal keeps a join token for its local hub until it joins; reissue and revoke. |
| `pkg/server/join_source_test.go` | Token and CA read from file, env or Secret each time. |
| `pkg/server/join_wait_test.go` | A hub joins only once serving; graceful stop; backoff capped at a minute. |
| `api/hub_test.go` | A join token is minted whatever the body. |
| `pkg/server/config/mode_test.go` | Mode is hub or portal; a local hub belongs to a portal, with its Secret. |
| `cmd/server/app/shutdown_test.go` | The server waits for its own stop on SIGTERM. |
| `api/hub_forward_test.go`, `hub_forward_mutants_test.go` | Forwarder, hub CA trust, hub path, users kept out of closed hubs, an unreachable hub's error. |
| `svc/hub_test.go`, `hub_labels_test.go` | Registry, labels, hub settings, what hubs should trust, release path; plain HTTP only on loopback. |
| `svc/hub_health_test.go` | Health, refused key, hubs that don't trust the portal flagged, keys renewed before expiry. |
| `svc/kubevela_version_test.go` | KubeVela version reported and reused per cluster. |
| `svc/portal_mode_test.go`, `api/interfaces_test.go` (M) | A portal initialises only its own data and registers only its own APIs. |
| `pkg/server/utils/servingtls/servingtls_test.go` | Serving TLS from a Secret, a generated CA, renewal. |

**All Hubs**

| File | Behaviour covered |
| --- | --- |
| `svc/all_hubs_test.go` | A hub's own refusal reason kept; keys held to their sets across hubs; job token and groups carried. |
| `svc/all_hubs_scale_test.go` | Bounded concurrent reads, per-user cache, stale while refreshing, failures cached briefly, single flight. |
| `svc/all_hubs_page_test.go` | Paging across hubs, filters and counts, a brief wait for a slow hub, a warm page decodes nothing. |
| `svc/all_hubs_group_test.go` | Definitions and addons grouped by version. |
| `svc/all_hubs_busy_test.go` | The portal's refreshes marked as its own; short waits waited; a busy hub keeps its last answer. |
| `svc/all_hubs_bench_test.go` | Benchmarks for the applications and definitions pages. |
| `api/all_hubs_test.go`, `all_hubs_refusals_test.go` | NDJSON lines, early error, only enabled users read, bad pages refused before any hub is read. |

**Token integrations**

| File | Behaviour covered |
| --- | --- |
| `svc/token_integration_test.go` | Each key kind switched off alone; first matching rule; only trusted tokens; globs only when allowed; test token names the rule. |
| `svc/token_integration_installed_test.go` | Install-declared integrations applied idempotently, changed only by the install, dropped ones retired. |
| `pkg/server/installed_integrations_test.go` | Read from their ConfigMap; unknown fields or a missing key refused. |

**SCIM**

| File | Behaviour covered |
| --- | --- |
| `svc/scim_users_test.go`, `scim_users_mutants_test.go` | Okta and Entra users, takeover of a signed-in user, deactivation ends sessions, filters, default projects. |
| `svc/scim_groups_test.go` | Groups and membership; platform roles follow membership; names unique. |
| `svc/scim_details_test.go` | Personal details off by default, erased when switched off. |
| `svc/scim_secret_test.go`, `scim_secret_mutants_test.go` | At most two live secrets; a hub behind a portal takes none. |
| `svc/scim_concurrency_test.go` | A user created twice at once is one user; concurrent member adds kept. |
| `svc/portal_scim_groups_test.go` | The portal signs a user's groups for a hub; never an identity; refuses groups for someone else. |
| `api/scim_test.go` | Only a live SCIM secret; secret refused outside SCIM; SCIM on portal and hub. |
| `svc/lease_test.go` | Leases held by one, expiry, SCIM writes take turns, one successor on many replicas. |

**Releases**

| File | Behaviour covered |
| --- | --- |
| `svc/release_test.go` | Stage, deploy, promote; stop at a failed step; conflicts block; addon or crate by pinned version; only 1.12 hubs. |
| `svc/release_install_test.go` | A hub installs a released addon as an Application; component gates; outside installs are drift; dry run through the hub's webhook. |
| `svc/release_watch_test.go`, `release_watch_refusals_test.go` | Each new version staged once; ranges; registry errors; intervals. |
| `svc/definition_apply_test.go` | A release stamps what it applies so drift shows. |
| `svc/artifact_registry_test.go` | Credentials in a Secret; OCI address required. |
| `svc/experimental_test.go` | Releases switched on in settings; off without the gate. |
| `pkg/server/portal_leader_test.go` | One portal replica polls watches. |
| `api/route_perms_test.go` (M) | Release dry run needs only read; releases answer only while switched on. |

**Sign-in, stores and plumbing**

| File | Behaviour covered |
| --- | --- |
| `svc/sso_only_test.go`, `authentication_refusals_test.go`, `install_login_test.go`, `init_admin_secret_test.go`, `last_admin_test.go`, `token_signing_key_test.go`, `signing_key_test.go`, `dex_config_test.go` (M) | SSO-only sign-in, refusals, install-owned settings, first and last admin, per-install signing key, Dex client secret. `sso_only_test.go`, `install_login_test.go` and `init_admin_secret_test.go` test sign-in hardening, which is not KEP-2.31 (build.md, What in the squash is KEP-2.31); the rest ride along. |
| `svc/group_admins_test.go`, `group_mapping_*_test.go`, `project_group_test.go`, `user_login_time_test.go`, `user_info_test.go` | Group roles and sign-in bookkeeping. |
| `pkg/server/infrastructure/datastore/add_race_test.go`, `mongodb/add_race_test.go` | Concurrent Add of one key lets one in, on every store. |
| `.../datastore/sql/schema_test.go` | Every model has a SQL schema. |
| `.../kubeapi/label_test.go`, `sort_test.go` | Index values are valid labels; sort by string field. |
| `svc/system_info_once_test.go`, `init_data_test.go` | One install from replicas starting together; init reruns after losing a race. |
| `pkg/server/config/configmaps_test.go`, `login_test.go` | ConfigMap names per install; login flags. |
| `api/json_body_test.go` | A non-JSON body is a bad request. |
| `api/route_auth_test.go` (M) | Every route needs authentication and asks for a permission (the golden below). |
| `svc/mut_store_test.go` | A fault-injecting store for the mutant tests. |

### UI tests

| File | Behaviour covered |
| --- | --- |
| `utils/_test/hubBase.test.ts` (26 cases) | `hubBase`, `hubPath`, `switchHubPath`, `isPortalRoot`, `menuAt`, `whenServerMode`, All Hubs pairing, `pageMode`, `hubOwnPage`, `hubName`. |
| `utils/_test/hubReads.test.ts` | "+N more", grouping by label, label pairs, oldest read age. |
| `utils/_test/pageRefusal.test.ts` | Menu refusals; hub identity refusals refuse every page once; other refusals left to toasts. |
| `utils/_test/capabilities.test.ts` | Reported, assumed, none reported. |
| `utils/_test/experimental.test.ts`, `releaseKind.test.ts`, `releaseNext.test.ts` | Experimental switches; release kinds; next move and conflict blocking. |
| `utils/_test/expiry.test.ts` | Key expiry choices up to the longest allowed. |
| `utils/_test/authError.test.ts`, `harbourSign.test.ts` | Sign-out titles per refusal code; the Refused page's text. |
| `utils/_test/permission.test.ts`, `api/_test/request.test.ts` | Detail covers read parts; custom error handling. |
| `components/PermissionPicker/picker.test.ts`, `components/RuleEditor/rules.test.ts`, `pages/PermissionSets/sets.test.ts` | Rule picking and merging across hubs; rule drafts; subjects and actions. |
| `pages/ServiceKeys/permissions.test.ts` | Built-in sets first, hub sets only on a portal, which key kinds are offered. |
| `pages/PlatformSetting/components/Scim/scim.test.ts` | Endpoint, live secrets, expiry, group origins, erasures. |

Each `describe` and `it` name states one behaviour, so the case names are the list of what a file covers. For example
`hubBase.test.ts`'s 26 cases are, by function: `hubBase` (2), `hubPath` (3), `switchHubPath` (2), `isPortalRoot` (2),
`menuAt` (5), `whenServerMode` (1), `allHubsPath` and `hubPathFromAllHubs` (3), `pageMode` (5), `hubOwnPage` (2),
`hubName` (1). The rules they check are written out in build.md (Menus, Hub picker as built).

There are no React component tests for the new pages, and no e2e tests: `e2e-test/` holds only an application and a
config test. What a page shows rests on build.md (All Hubs pages, UI text) and the screenshots.

### Golden: `testdata/route_access.txt`

`pkg/server/interfaces/api/testdata/route_access.txt` has one line per route per mode,
`<mode> <METHOD> <path> <access>`, where access is the RBAC `resource:action` the route's filters ask for, `signed-in`,
`public` or `scim-secret`. It has 416 lines: 307 hub, 109 portal. A copy at `764a4728` is beside this file:
[route-access.txt](route-access.txt). It is the statement of every route's access; a rebuild compares against it.

The test keeps a reason for each exception. `public` routes (`publicRoutes`) answer without a token; KEP-2.31 adds one:

| Route | Reason |
| --- | --- |
| `POST /api/v1/hub_join/` | a hub joining a portal, authenticated by the single-use join token it carries |

Every route under `/scim/v2` is `scim-secret`: it takes only a live `vsc_` secret, and every other route refuses one
(`TestEveryOtherRouteRefusesAScimSecret`). `signed-in` routes (`signedInRoutes`) answer for the caller alone; KEP-2.31
adds `GET /api/v1/service_keys/self` ("the key the caller came with"), `GET /api/v1/service_keys/self/trust` ("what the
hub takes from the key the caller came with"), `POST /api/v1/service_keys/self/rotate` ("rotates the key the caller came
with"), `GET /api/v1/hub_settings/` ("how the hub picker groups hubs"), and the three `GET /api/v1/all/...` routes ("asks
each hub as the caller, so each hub's own permissions apply"). `TestEveryRouteAsksForAPermission`
(`api/route_auth_test.go`) builds both modes' routes and compares. It guards three things:

- a route that asks for no permission at all;
- a route quietly added to, or dropped from, the portal's reduced API set;
- any change to a route's access, which shows in review as a diff of this file.

Rewrite it with `go test ./pkg/server/interfaces/api -run TestEveryRouteAsksForAPermission -update-route-access`.

### Fuzz, race and mutation tiers

| Tier | What | How to run |
| --- | --- | --- |
| Route golden | Above. | `go test ./pkg/server/interfaces/api -run TestEveryRouteAsksForAPermission` |
| Unit | Everything above; 77% coverage of the 113 changed Go files at the time. | `make unit-test-server-local` |
| Fuzz | 15 targets, 5 minutes each. They found 5 bugs, among them case-blind key IDs and malleable portal-signed token text. | `go test ./pkg/server/domain/service -run '^$' -fuzz '^FuzzScimPatchGroup$' -fuzztime 5m`, one target at a time. |
| Race | The whole suite under `-race`; it found 3 concurrency bugs, now covered by the concurrency tests. | `go test -race -gcflags=all=-l ./pkg/...` |
| Mutation | A go/ast mutator over the trust code, about 1400 mutants; survivors were killed by the `*_mutants_test.go` files: in `svc/` `portal_ceiling`, `portal_identity`, `portal_trust`, `scim_secret`, `scim_users`, `service_key`, `user_id`; in `api/` `authentication`, `hub_forward`. The mutator and its list of mutants do not ship, so this tier can't be rerun as it was; the mutants tests stay, and run in the unit tier. | To redo it: mutate one operator, condition or return at a time in the files those tests cover, run their tests, list survivors. |

Fuzz targets and what each holds to. Seeds are the `f.Add` calls in each file; `FuzzScimPatchGroup` also has a saved
corpus in `svc/testdata/fuzz/FuzzScimPatchGroup/`.

| Target | Holds |
| --- | --- |
| `FuzzPortalTokenTamper` | A portal token altered in one byte, or with one byte inserted, never verifies as anything it did not say before. |
| `FuzzPortalTokenBytes` | Arbitrary text never verifies as any portal token, and never panics. |
| `FuzzPortalTokenKinds` | Each kind of token verifies only as its own kind, only for its own key id, and only from the portal's key. |
| `FuzzPortalTokenExpiry` | Each kind verifies only from 60s before it was issued until it ends, and only when it lasts at most the identity lifetime (5 minutes). |
| `FuzzScimUserFilter`, `FuzzScimGroupFilter` | A filter is refused with 400 `invalidFilter`, or returns a subset, each item matching it. |
| `FuzzScimFilterValue` | A value written as a JSON string, as providers send it, is the value the filter matches on. |
| `FuzzApplyScimUserOp` | One PATCH operation never panics, is refused only with a 4xx SCIM error, and never touches the user's id. |
| `FuzzScimPatchUser` | A whole PATCH, saved, is refused only with a 4xx SCIM error and never changes the user's name, `Provisioned`, `Service` or roles. |
| `FuzzApplyScimGroupOp` | One group PATCH operation never panics and is refused only with a 4xx SCIM error. |
| `FuzzScimPatchGroup` | A whole group PATCH, saved, is refused only with a 4xx SCIM error, keeps the group's id, and leaves it only members who are people here. |
| `FuzzVerifyScimSecret` | Only the live SCIM secret, exactly as issued, verifies; every other string is refused as an invalid SCIM secret. |
| `FuzzVerifyServiceKey` | Only the live service key, exactly as issued, verifies; every other string, a SCIM secret among them, is refused as an invalid service key. |
| `FuzzVerifyValue` (`datastore/kubeapi/label_fuzz_test.go`) | Every index value becomes a valid label value, the same one each time whatever its case, and two values meant to differ never share one. |
| `FuzzAuthenticateClassifies` (`api/authentication_fuzz_test.go`) | Every `Authorization` header goes to at most one check, the one its token's shape names, and a token every check refuses never authenticates. |

The four portal token targets are in `svc/portal_token_fuzz_test.go`, the SCIM ones in `svc/scim_fuzz_test.go`, the two
verify ones in `svc/secret_token_fuzz_test.go`.

The mutants tests, and the behaviour each pins. A rebuild writes a test for each line; together they are the assertions
the mutation tier left behind.

| File | Each test pins |
| --- | --- |
| `svc/portal_ceiling_mutants_test.go` | A permission naming no action is not view-only. A wildcard at the top level is not viewable. |
| `svc/portal_identity_mutants_test.go` | A token is fresh only while most of its life is left. Only a well-formed ID token names groups. The portal keeps a sign-in with either token (ID or refresh). Signing in again replaces the token sent to hubs. Forgetting a sign-in fails when its Secret can't be deleted; keeping one fails when its Secret can't be read. No identity is sent when the portal can't prove it. A user who can't be read is not treated as free of groups. An ended sign-in is not judged by its groups. A portal-signed identity is reused as the clock moves, until it is no longer fresh. A provider reply with no ID token sends no identity. A renewal keeps the old refresh token when the provider sends none, and the new one when it does. A renewal that can't be kept is not sent. The portal renews with the login provider it is configured with. |
| `svc/portal_trust_mutants_test.go` | A person's identity naming a job is refused. A job account that is no longer a service account is refused. A role with a permission the hub can't read is held to the view ceiling. A sign-in is refused while the provider can't be reached. A portal limit is taken only while current and only as a limit; a portal identity only while current and only as an identity. A key limit that can't be checked is refused. A valid user name has 2 to `datastore.PrimaryKeyMaxLength` characters (`ab` passes, `a` and `A!` fail). A portal service account made by another call is found; one is refused when the store fails. Everyone the portal sends gets a name; nobody is made when the store fails. A portal user is found whatever the case of their email. A newcomer made by another call is found, and no one else. A portal visitor leaves the hub's admin setup open; a portal visitor made admin closes it. |
| `svc/scim_secret_mutants_test.go` | A hub that can't read its portal trust makes no SCIM secret. A hub trusting only a login provider (an issuer, no portal key) is behind a portal. No secret is made or listed when the store fails, and one is refused when the store can't read it. A secret with no ID is invalid. A new caller address is recorded at once. |
| `svc/scim_users_mutants_test.go` | A filter value may hold an escaped quote. The email sign-in matches is the primary one. A provisioned user joins the default projects; a user not provisioned joins none. A replaced user keeps an email. A PATCH with no path applies every attribute. The last admin is not deleted. |
| `svc/service_key_mutants_test.go` | No personal key is made when the hub can't say keys are on. A new caller address is recorded at once. |
| `svc/user_id_mutants_test.go` | No user ID is handed out when the store can't say it is free. A user ID is the prefix and twelve hex digits. |
| `api/authentication_mutants_test.go` | A malformed `Authorization` header is refused even with a view token. Each refusal of a bearer token is one answer. A provider token is refused where no integration is wired. The view cookie is `Secure` only over https. A portal key posts as itself only to rotate. Every service key is refused until all its checks are wired. A portal call is background only when it says so. |
| `api/hub_forward_mutants_test.go` | The forwarder answers with the error when it can't prove the caller, and for a hub it can't reach. Only a hub's groups refusal (26025) has the portal read the hub's groups again. |


## 2. Live scenarios

These were run by hand against real clusters, and the results given are what those runs found. They are written here so
they can be run again. The S numbers name the original runs each scenario merges.

The harness scripts (`run.sh`, `upgrade.sh`, the L9 fake fleet, the stand-in OIDC and CI issuers, the L16 harnesses,
`walk.js`, and the recorded Okta and Entra sequences) are not in the velaux repo or this KEP. Each scenario gives the
steps and what to expect, which is what a rebuilt harness must do. Counts (calls, checks, timings, "about 70 OK") are
what the original runs found on their machines: a scenario passes when each expected statement holds, not when a count
matches. Where an expected result rests on a Known gap, the scenario says so; a rebuild that fixes the gap expects the
fixed behaviour there instead.

No per-check list exists beyond what each scenario gives: L10's 28 checks, L14's 32, and L16's 40 and 44 are the
original harnesses' counts over the items listed, and the original check lists did not survive. A rebuilt harness
checks every item its scenario names, at least once each, and need not reach the same count.

The cluster set-up commands, the request bodies for adding a hub by hand and for a portal key, and the stand-in issuers
and registry (L10, L11, L17) are rebuilt from what the original runs did, not copied from their scripts. Run each once
before relying on it, and correct this file where it differs.

### Shared environment

| Piece | Value |
| --- | --- |
| Tools | k3d, kubectl, helm, `vela` CLI, Go 1.27.1, Node 18 with yarn, Python 3, Docker, Chrome for Playwright. |
| Clusters | `vela-narrow` (KubeVela 1.12 line, v1.12.0-alpha.2 or later; holds the portal and hub `eu`), `vela-portal-us` (KubeVela 1.11.2), `vela-portal-ap` (KubeVela 1.12.0-alpha.2), `narrow-spoke` (a cluster joined to `eu`). |
| Ports | portal `8240`, hub `eu` `8222`, hub `us` "US East" `8223`, hub `ap` "Asia Pacific" `8227`, lone hubs `8224` to `8226`, UI-walk hub `8221`. |
| Datastores | kubeapi: portal `velaux-portal`, eu `kubevela-keys`, us `kubevela-velaux`, lone `velaux-scim` or `velaux-lone`. |
| Labels | eu `env=prod,group=platform,region=eu-west-1`; us `env=prod,group=platform,region=us-east-1`; ap `env=prod,group=platform,region=ap-southeast-1`. |
| Admin | `admin` / `VelaUX12345`, `admin@example.com`. |

Set up the clusters:

```bash
k3d cluster create vela-narrow
k3d cluster create narrow-spoke
k3d cluster create vela-portal-us
k3d cluster create vela-portal-ap
# KubeVela 1.12 on vela-narrow and vela-portal-ap
KUBECONFIG=$(k3d kubeconfig write vela-narrow) vela install --version v1.12.0-alpha.2
KUBECONFIG=$(k3d kubeconfig write vela-portal-ap) vela install --version v1.12.0-alpha.2
# KubeVela 1.11.2 on vela-portal-us
helm repo add kubevela https://kubevela.github.io/charts
KUBECONFIG=$(k3d kubeconfig write vela-portal-us) helm install kubevela kubevela/vela-core \
  --version 1.11.2 -n vela-system --create-namespace --wait
# narrow-spoke joins eu's KubeVela
KUBECONFIG=$(k3d kubeconfig write vela-narrow) vela cluster join $(k3d kubeconfig write narrow-spoke) --name spoke
```

A cluster joined with `vela cluster join` needs a kubeconfig whose server is reachable from inside the hub cluster (the
spoke's container address, not `0.0.0.0`).

Build VelaUX from the velaux checkout:

```bash
go build -o bin/velaux-server ./cmd/server
cd packages/velaux-ui && yarn install && NODE_OPTIONS=--openssl-legacy-provider yarn build
```

The server serves the UI from `public/build`, so start it from the velaux checkout. A hub on the host, with
`KUBECONFIG` pointing at its cluster:

```bash
KUBECONFIG=$(k3d kubeconfig write vela-narrow) bin/velaux-server \
  --bind-addr=127.0.0.1:8222 --datastore-type=kubeapi --datastore-database=kubevela-keys
```

A portal on the host:

```bash
KUBECONFIG=$(k3d kubeconfig write vela-narrow) bin/velaux-server --mode=portal \
  --bind-addr=127.0.0.1:8240 --datastore-type=kubeapi --datastore-database=velaux-portal
```

First admin on each, then a session token:

```bash
curl -s -X PUT -H 'Content-Type: application/json' \
  -d '{"name":"admin","password":"VelaUX12345","email":"admin@example.com"}' \
  http://127.0.0.1:8222/api/v1/auth/init_admin
TOKEN=$(curl -s -H 'Content-Type: application/json' -d '{"username":"admin","password":"VelaUX12345"}' \
  http://127.0.0.1:8222/api/v1/auth/login | python3 -c 'import json,sys;print(json.load(sys.stdin)["accessToken"])')
```

A hub with impersonation on (the default) needs its no-user calls covered. A hub installed by the chart or the addon
binds this itself. A hub run by hand on a cluster that never had them needs:

```bash
kubectl create clusterrolebinding kubevela:ux:admin --clusterrole=cluster-admin --group=kubevela:ux:admin
kubectl create clusterrolebinding kubevela:ux --clusterrole=cluster-admin --group=kubevela:ux
```

Without them every call is refused; start-up says which group to bind.

Add a hub to the portal by hand (before joining exists, or to skip it): on the hub, make a key of scope `portal` on the
Service Keys page (it needs `portalTrust:*` update), set Portal trust to the portal's Ed25519 public key (shown under What
each hub should trust on the portal's Manage Hubs), then on the portal:

```bash
curl -s -X POST -H "Authorization: Bearer $PORTAL_TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"eu","alias":"EU West","url":"http://127.0.0.1:8222","key":"vsk_...","labels":{"env":"prod","group":"platform","region":"eu-west-1"}}' \
  http://127.0.0.1:8240/api/v1/hubs
```

Rate limits are on by default. Scenarios that fire many calls start servers with
`--rate-limit-calls=0 --rate-limit-sign-ins=0 --rate-limit-source-sign-ins=0`.

Stop every server and delete the k3d clusters when done.

### L1. Narrow role against cluster-admin (S1, S2)

Proves VelaUX works with only `kubevela:ux:server` and is refused nothing.

Setup: on `vela-narrow`, apply the hub ClusterRole and Role from `charts/velaux/templates/rbac-hub.yaml` rendered
(`helm template velaux charts/velaux -n vela-system`), make a ServiceAccount `vela-system/velaux-narrow`, and bind it.

The harness script `run.sh <admin|narrow|ux-none>` did this, in order:

1. Kill whatever listens on the port; delete namespaces `kubevela` and `psw-ns` on the hub and `psw-ns`, `psw-ns-extra`
   on the spoke; delete Secret `vela-system/spoke`; recreate namespace `kubevela`.
2. Apply the role, create the ServiceAccount, and bind it to `cluster-admin` (`admin`, the baseline) or the narrow role
   (`narrow`, `ux-none`).
3. Bind `kubevela:ux:admin` to cluster-admin on hub and spoke. Leave `kubevela:ux:reader` unbound so its refusals list
   what it needs. In `ux-none`, delete every binding of `kubevela:ux`, so each refusal names who needed it.
4. Mint a 24h token for the ServiceAccount and write a kubeconfig with only that token.
5. Start VelaUX with that kubeconfig, `--feature-gates=EnableImpersonation=true` and rate limits off.
6. Run the API sweep: about 300 calls in 15 areas (applications, envs, targets, clusters including the spoke, addons,
   definitions, configs, pipelines, projects and members, users and roles, VelaQL, workflows and logs, system settings),
   first as admin, then as a project member.
7. Grep the server log for `User "system:serviceaccount:vela-system:velaux-narrow" cannot ...` and count distinct
   refusals; also list every refusal by user.

Then walk the UI as admin and as a project member (L21's walker) under the narrow role.

Expected: the baseline and narrow runs pass the same calls (the original runs: about 290 to 294 OK, with 30 failures
unrelated to RBAC that fail in the baseline too), and the ServiceAccount is refused nothing, for anyone. The check is
that the two runs agree call by call, not a count. The member walk shows no refusal of the
ServiceAccount (it once found platform definitions read as the user, and a project-less VelaQL read as the ServiceAccount).

### L2. Upgrading the `kubevela:ux` split

Proves an install from before the split starts and keeps its roles.

The harness `upgrade.sh` (45 checks) took an old binary (velaux `24d0cf0a`) and the new one:

1. Set up the narrow ServiceAccount as in L1, and an `up-kv` ConfigTemplate in vela-system:

   ```yaml
   apiVersion: config.oam.dev/v1alpha1
   kind: ConfigTemplate
   metadata:
     name: up-kv
     namespace: vela-system
   spec:
     alias: up-kv
     template: |
       metadata: {
         name: "up-kv"
         alias: "up-kv"
       }
       template: {
         parameter: {
           value: string
         }
         output: {}
       }
   ```

2. Make the cluster look like an old install on hub and spoke: delete every `kubevela:ux:admin`, `kubevela:ux:reader`
   and `kubevela:ux:role:*` binding and the `kubevela:ux:reader` ClusterRole; bind `kubevela:ux` to cluster-admin as
   `clustergateway:kubevela:ux`.
3. Start the old binary; as admin, make a writing platform role `deployer`, a reading role `watcher`, users holding
   them, configs from `up-kv`, and join the spoke.
4. Start the new binary on the same store. Expect: it starts; `kubevela:ux:admin` is bound to cluster-admin on hub and
   spoke; `kubevela:ux:reader` is bound; `kubevela:ux:role:deployer` is bound to cluster-admin; `watcher` gets no binding;
   the `kubevela:ux` binding is left alone; no role warning in the log; each user does what they did before.
5. Make a new writing role `fresh` after the upgrade and restart. Expect the log line
   `platform role fresh changes the cluster, but its group kubevela:ux:role:fresh is bound to nothing`; bind it to a
   ClusterRole over Secrets, ConfigMaps, Configs and ConfigTemplates, and the user can write configs.
6. Bind `kubevela:ux` to `view` only and nothing else. Expect start-up to refuse with
   `bind the group kubevela:ux:admin to cluster-admin, or start VelaUX with --feature-gates=EnableImpersonation=false`.
7. Bind the ServiceAccount to cluster-admin and start with impersonation off. Expect nothing impersonated
   (`kubevela:ux:server` absent from the log) and every user check passing.

### L3. Keys and service accounts on a lone hub (S4)

On a lone hub (`8222`, datastore `kubevela-keys`):

1. As admin, make a service key for the admin account and call `GET /api/v1/applications` with it. Expect 200.
2. Make a portal-scope key. Let the trust take names: `PUT /api/v1/portal_trust` with `{"allowNames": true}` (a trust
   with no issuer and no portal key is valid; 26011 checks only what is given). Call with the portal key and
   `X-VelaUX-Act-As: aoife`. Expect `aoife` made with no roles, and the call 403.
3. Call with the portal key and no identity or act-as on a user route. Expect 401, code 26003.
4. Change one character of the secret. Expect 401, 26001.
5. Revoke the key and call again. Expect 401 at once.

### L4. Spike: a hub behind a plain proxy (S3)

Proves the UI keeps every request under its hub prefix, before the portal exists.

Run a stand-in portal on `8230`: a small HTTP server that serves the UI build and forwards
`/hubs/<hub>/{api,proxy,public/plugins,dex}/...` to the hub with the prefix stripped; root `/api` goes to the first hub,
standing in for the portal's own sign-in; any other path gets `index.html`. Start the hub on `8221` with `--plugin-path`
pointing at two demo plugins. With Playwright, sign in and open 11 hub pages under `/hubs/eu/...`, recording every request.

Expected: no request leaves `/hubs/eu`, none carries a doubled prefix, and no API call gets HTML back. Known misses at
the time: plugin logos (still open, see [build.md](build.md)) and sign-in calls (fixed by `rootConfig`).

### L5. Portal forwarding and service accounts (S5, S12)

1. Portal on `8240` (datastore `velaux-portal`), hub `eu` on `8222` added by hand with a portal key named
   `portal-local`. Open `/hubs/eu/applications` signed in to the portal. Expect every call to go to
   `/hubs/eu/api/...`, and the hub's log to show the call acting as the portal user.
2. On the portal make service account `ci-bot` and a service key for it. On `eu`, give `ci-bot`'s copy `project-viewer`
   in project `default`. Expect the key, through `/api/v1/all/applications`, to read eu's two applications and nothing
   on `us`.
3. On the portal make `us-bot` with platform role admin, not a member of any project on `us`. Expect it to read no
   applications until made a member: membership, not platform role, decides the application list.

### L6. Two real hubs with differing definitions (S6)

Hubs `eu` (1.12) and `us` (1.11.2) on the portal. Open All Hubs Definitions and Addons.

Expected: on Definitions, `cron-task` shows "2 versions", and its version table lists `schematic.cue.template` under
"Differs from version 1 in"; on Addons, an addon enabled on one hub shows "On 1 of 2".

### L7. Joining (S9)

1. On the portal, Manage Hubs, Join Token (or `POST /api/v1/hubs/join_tokens`). Copy the `vjt_` token.
2. Start a hub that joins at start:

   ```bash
   VELAUX_PORTAL_JOIN_TOKEN=vjt_... KUBECONFIG=... bin/velaux-server \
     --bind-addr=127.0.0.1:8224 --datastore-type=kubeapi --datastore-database=velaux-lone \
     --portal-url=http://127.0.0.1:8240 --hub-name=lone --hub-alias="Lone Hub" \
     --hub-url=http://127.0.0.1:8224 --hub-labels=env=ci \
     --hub-key-allowed-from=127.0.0.1/32
   ```

   Plain HTTP is accepted only on loopback.

Expected: the hub appears on Manage Hubs with its alias and labels; its Portal trust is filled in. Reusing the token on
another hub is refused. Restarting the hub with the same token and URL does not join again. A hub started before the
portal is listening retries every 10s, doubling to a minute.

### L8. Key renewal and key scoping (S10, S11)

1. Start the joined hub with `--service-key-lifetime=3h` and the portal with `--hub-key-renew-at=1`. Expect the hub's
   key to be replaced within a minute (Manage Hubs, Key ends, moves) and the hub to stay reachable.
2. On the portal, make a service key held to the `hubs-join` set and labels `env=ci`. Expect it refused listing and
   deleting hubs, refused a join of a hub labelled `env=prod`, and a join of an `env=ci` hub to succeed.

### L9. Fifty hubs (S7)

A fake fleet: a Python server per port (`8300` to `8347`, 48 hubs), any bearer accepted, each answer delayed 0.2 to 2.5s,
one hub failing and one slow at 3 to 5.5s, two hubs refusing the user. Definitions come from five JSON files (component,
trait, policy, workflowstep, source), varied per hub: `helmchart` missing on every ninth hub, `cron-task` patched on
every fifth, `webservice` with a different health policy on some. KubeVela versions cycle through `1.12.0-alpha.2`,
`1.11.2`, `1.10.10`.

Register them (and later remove them) with a loop of:

```bash
curl -s -X POST "$PORTAL/api/v1/hubs" -H "Authorization: Bearer $T" -H 'Content-Type: application/json' \
  -d '{"name":"fake-07","alias":"Fake 07","url":"http://127.0.0.1:8307","key":"vsk_0123456789abcdef_fake"}'
curl -s -X DELETE "$PORTAL/api/v1/hubs/fake-07" -H "Authorization: Bearer $T"
```

Adding a hub checks only the key's `vsk_` prefix and never calls the hub, so a fake key is taken. Then label them (`region` cycling five regions, `env` prod, prod, staging, dev, `group` payments, retail, platform) with
`PUT /api/v1/hubs/<name>`. Seed `eu` and `us` with real applications (`shop-web` on two envs, `billing`, `shop-api`, and
`checkout` with a broken image).

Expected, on All Hubs Applications: first rows cold in about 0.9s, every hub in about 5.2s; a new page in 0.5s; going
back in 50ms; the oldest answer shown 28 to 32s old; the failing hub listed under "N of M hubs could not be read in
full"; the two refusing hubs' reasons kept.

### L10. Token integrations (S13)

1. A stand-in OIDC issuer on `127.0.0.1:8299` (discovery, JWKS, and tokens minted with chosen claims). Make an
   integration for it with rules mapping claims to service accounts. 28 checks: matching rules, first rule wins,
   arrays, prefixes, globs only with Allow glob patterns in rules on, an unknown issuer refused, a rule acting only as an
   account made here, Test a token naming the rule.
2. A real Kubernetes token: `kubectl create token default --audience velaux`, with the issuer's JWKS reached through
   `kubectl proxy --port=8399`. Expect it accepted by an integration with that issuer and audience `velaux`.
3. A portal integration `gh-ci` to a portal service account. Expect it to reach `us` through the portal, and `eu`,
   which has its own local account `gh-ci`, to refuse it with 403, 26020.

### L11. The portal roles ceiling and CI jobs (S14, S15)

1. On `eu` and `us`, set Platform roles on the Global Portal's word to View only. On the portal make a platform role
   `portal-reader` by hand from the built-in permissions `global-definition-view`, `cluster-view`, `addon-view` and
   `target-view`, and give it to `ci-bot`. Expect All Hubs Definitions grouped, each name once with its version count,
   and any write 403. (The original run, with what eu and us had installed then: 9 names, 4 with two versions; about
   5.6KB against 200KB ungrouped.)
2. A stand-in CI issuer on `127.0.0.1:8250` minting job tokens with a `repository` claim. On the portal, an integration
   with rule `repository acme/defs` to `deployer`. On `eu`, under CI jobs through the Global Portal, add the issuer
   (`http://127.0.0.1:8250`, audience `velaux`) and allow account `deployer`, with its own roles. A trust takes https
   issuers, or http to localhost or a loopback IP, so these stand-ins are accepted.
   Expected: the job reads eu's 9 definitions; on `us`, which pins nothing, it falls back to the portal-made `deployer`
   copy and is refused; a write held to view is 403; a job from another repository is 403.

### L12. Rate limits (S16)

Start `eu` with `--rate-limit-calls=0.5 --rate-limit-call-burst=2`. Fire 100 calls at once with one key.

Expected: 429 with `Retry-After: 2`; All Hubs waits once for 2s and then reports the hub busy; about 70 OK and 30 x 429
over the run. The sign-in throttle is in L16.

### L13. Connectors and groups (S17)

1. Start `eu` with `--portal-allowed-connectors=okta-eu`. Sign in to the portal through another connector and open
   `/hubs/eu`. Expect 403, 26018, and no user record on `eu`. Restart with `--portal-allowed-connectors=mock,local` and
   expect the user let in.
2. Start `eu` with `--portal-required-groups=eu-access`, then `authors`. Sign in as someone outside the group. Expect
   `eu` gone from the switcher and All Hubs, a direct `/hubs/eu/...` link refused by the portal with no call to `eu`, and
   the refusal not naming the groups: `EU West takes only members of certain groups, and you are in none of them`
   (alias `EU West`). Sign in with a portal password account too: as built it is refused by `eu` whatever its SCIM
   groups (README Known gaps, Open question 5). That stays the expected result until Open question 5 is answered; L23
   sets no required groups, so it does not depend on it.
3. A refused connector, with the proposed fix (README Known gaps; not agreed): as step 1 with
   `--portal-allowed-connectors=okta-eu`, expect `eu` gone from the switcher and All Hubs for a person signed in through
   `mock`, and a direct link refused by the portal with 403, 26018, `EU West does not take sign-ins from the login
   provider you used`, with no call to `eu`. As built, `eu` still shows, and the hub itself refuses with 26018.

### L14. SCIM (S18, S26)

1. A lone hub on `8224`, datastore `velaux-scim`. Make a SCIM secret under User provisioning (SCIM). Replay recorded
   Okta and Entra provisioning sequences (create, patch, deactivate, group push, change of email by delete and recreate),
   32 checks, twice.
2. Run scim2-tester 0.6.6 against `/scim/v2`: with personal details off, 97 pass, 4 skipped, 1 known failure; on, 126,
   4, 1. The known failure is a PATCH removing `active`, refused on purpose with 400 `mutability` ("a user is always
   active or not, so active cannot be removed"). The 4 skips are root `POST /scim/v2/.search`, which answers 501;
   `/Users/.search` and `/Groups/.search` work.
3. Behind the portal: provision people and groups on the portal; map a group to `portal-reader` on `eu`. Expect groups
   to arrive on `eu` with the person, `portal-reader` taken, and a writing role dropped under View only (8 checks). The
   run used a hand-made platform role `definition-rollout` that updates definitions; it is not built in.
   The hub's SCIM card reads "This hub takes people and groups from its Global Portal".
4. Group roles: two SCIM groups give `app-developer` and `project-viewer` in project `shop-eu`. Leaving one drops one
   role; deleting both groups removes the membership (8 checks); under the ceiling, 9 checks.

### L15. SCIM on two replicas (S19)

Two hubs on `8224` and `8225` sharing one datastore. Fire concurrent SCIM creates of the same user and concurrent member
adds through both. Expected: one user, every member kept, writes taking turns through the `scim-writes` lease (9 of 9).

### L16. Escalation and attacks

Two harnesses against portal `8240`, `eu` `8222`, `us` `8223`. Both print only failures and a summary, and exit 1 on any
failure. `PORTAL_TOKEN` is a portal admin session where the portal takes no password.

Escalation (40 checks), in sections:

1. A read-only service key (`applications:read`) does nothing else: posting or deleting applications, users, keys, hubs,
   join tokens, projects, portal trust, on the portal or through `/hubs/eu/`, is 403 or 404.
2. A `hubs:*` key for an account with no roles lists hubs (every signed-in user does) but can't mint a join token, edit
   or remove a hub.
3. A key labelled `env=dev` reads no hub (All Hubs leaves hubs outside its labels out without a word) and is refused
   `/hubs/eu/...` with 404, 27001, as if the hub were not there.
4. Nobody signs in as a service account, on the portal or a hub's copy (400, 14013); neither can be given a password or
   email.
5. A hub copy given admin on `eu` reads but writes nothing beyond its ceiling; `eu` refuses to make a key for the
   portal's copy (400, 26019); a portal account named after an `eu` person, or a `us` service account, is refused
   (403, 26020); keys naming the wrong kind of account are refused (26019).
6. A disabled account's key gets 401, 14012; enabled again, 200; deleted, 401, 26001; a new user of the same name does
   not inherit the key.
7. A disabled person's unexpired sign-in reads no hub, cached or not.

Attacks (44 checks):

1. The portal's key alone answers only for itself (its own system info).
2. Naming a user with `X-VelaUX-Act-As` where the hub takes no names is refused.
3. Forged identities: signed by another key, `alg: none`, HS256 with the portal's public key as the secret, a hub
   session passed as an identity. All refused.
4. A personal key is its maker whatever headers say.
5. Wrong kinds of token: a refresh token as access, a session from another hub, a tampered expiry. All refused.
6. A SCIM secret works only on SCIM; a session or portal key does not work on SCIM; a hub behind a portal refuses to make
   a SCIM secret (409, 32005).
7. A revoked key stops at once.
8. Sign-in attempts are throttled (429 with `Retry-After`) and a forged `X-Forwarded-For` does not reset the throttle.
9. A join token with the wrong secret is refused; a token joins once only.
10. Rotation, with the proposed fix (design.md section 2 rule 16; not agreed). `POST /api/v1/service_keys/self/rotate`
    with a personal key and with a service key: each answers 200 with a new key carrying the same sets, rules, account
    and networks, and the old key keeps working for 1h. With a session token: 401, 26001. As built, the two keys get
    403, 26016, and only a portal key rotates.

### L17. Releases (S20 to S24)

Setup: hubs `eu`, `us`, `ap` on the portal; `EnableRollouts` on portal and hubs; Rollouts switched on under Experimental
on the portal's settings. Release path `canary` (`region=eu-west-1`) then `prod` (`env=prod`).

1. Definitions (S20): stage a definition release as a CI job (L11's setup). Expect unreleased drift reported on both
   hubs; acknowledge it; deploy to canary; promote to prod; each object stamped with `velaux.oam.dev/release` and
   `velaux.oam.dev/release-digest`. Edit the definition by hand on `us`: the next stage shows
   "changed on the hub since release <id>".
2. Watches and addon installs (S21): run `docker run -d -p 127.0.0.1:5055:5000 --name portal-registry registry:2`, push
   an addon as OCI tags, add the registry on Registries and a watch for `observability` acting as `release-watcher`.
   Expect rc tags and bursts of tags skipped and only the newest version staged. Then watch `foo` with
   `EnableAddonComponent` on `eu` and the hub reaching an `http://` Helm repo: deploy makes Application
   `portal-addon-foo`, then `addon-foo`, then its ConfigMap. Stop the release: expect state `stopped` and nothing on the
   hub changed. VelaUX has no route that deletes a release or what it installed; to remove the install, delete
   Application `vela-system/portal-addon-foo` on the hub with kubectl, and what goes with it is KubeVela's garbage
   collection of the `addon` component, not VelaUX's. A hub can't pull an `oci://` addon registry over plain HTTP.
   Bursts of tags staging only the newest rests on a Known gap (design.md section 9, gap 13).
3. Across three hubs (S22): stage on `eu` (1.12), `us` (1.11.2), `ap` (1.12). Join `ap` while it is still starting: the
   first attempt is refused before it listens, the 10s retry joins. Expect `eu` changed and applied, `ap` created and
   applied, `us` Skipped with "KubeVela 1.11.2; rollouts need 1.12 or later".
4. DefKit (S23): release addon `defkit` 0.1.0 (`ghcr.io/kubevela/defkit-render:v0.1.0`, tag `defkit-render-v0.1.0`) with
   `EnableAddonComponent` on `eu` and `ap`. Expect 0.1.0 created on both, `us` skipped; then 0.1.1 stages as "Would
   change: version".
5. A version the hub's registry lacks (S24): stage DefKit 9.9.9. Expect `ap` to refuse "this hub's registry does not
   serve that version", and a hub with required groups the stager lacks to show Won't apply; Deploy to canary stays
   disabled until each conflict is acknowledged (as in the rollout screenshot in [build.md](build.md)).
6. A crate (not yet run live). Stage a crate release to a hub without `EnableCrateComponent`. Expect a Won't apply
   conflict for it: "this hub's KubeVela has the EnableCrateComponent feature gate off, so it would not install the
   crate". On a hub with the gate and the `crate` ComponentDefinition, deploy makes Application
   `vela-system/portal-crate-<name>`: one component of type `crate` with properties `crate`, `version` and `registry`,
   a `take-over` policy over Applications, and the release stamps. The hub route is
   `PUT /api/v1/release_installs/crate/{definitionName}`, which needs `definition:update`.
7. The definition gate (a Known gap; the fix is proposed, not agreed). Start `us` without `EnableRollouts` and stage a
   definition release that reaches it. As built, `us` dry-runs and applies it like any hub. With the proposed fix
   (design.md section 9 rule 12), expect a Won't apply conflict on `us` whose detail is "Rollouts is an experimental
   feature that is not enabled; start VelaUX with --feature-gates=EnableRollouts=true", the row "Would fail", and
   nothing written on `us` after acknowledging and deploying (its hub row "Failed" with the same message).
8. Two replicas (a Known gap; the fix is proposed, not agreed). Run the portal as two replicas on one datastore and send
   deploy to both at once. As built, both may move the release. With the proposed lease, expect one to move it and the
   other to answer 409, 27035.

### L18. A hub goes down (S27)

Stop `us` while the portal runs. Expected: `/api/v1/all/*` still answers 200 in about a second, with `us` listed as
unreadable; `/hubs/us/...` answers 502; the portal home shows `us` unreachable since the last check.

### L19. Portal and hub on one cluster, with TLS (S28)

On a fresh k3d cluster `portal-colo` with KubeVela installed, enable both addons from the catalog branch with a local
image:

```bash
vela addon enable <catalog>/addons/velaux-portal repo=localdev localHub=true serviceTLS=true
vela addon enable <catalog>/addons/velaux repo=localdev serviceTLS=true joinLocalPortal=true \
  portalCASecret=velaux-portal-server-tls
```

With the chart instead, `joinLocalPortal: true` passes `--portal-url=https://velaux-portal-server.vela-system.svc:8443
--hub-url=https://velaux-server.vela-system.svc:8443 --portal-join-token-secret=velaux-local-hub-join
--portal-ca-secret=velaux-portal-server-tls`.

Expected: the hub joins `https://velaux-portal-server.vela-system.svc:8443` and is reachable at
`https://velaux-server.vela-system.svc:8443`, its CA bundle shown as "Own CA". On a fresh cluster the hub waits on the
two Secrets (about 50s) and joins at the second try. The local hub's token Secret is emptied, not deleted, once joined.

Also, a portal on a cluster with no KubeVela, as the addon's ServiceAccount with only the addon's RBAC: apply the rendered
addon objects, mint a token for `vela-system/kubevela-ux-portal`, start the portal with
`--mode=portal --datastore-database=velaux-portal-check` on that kubeconfig, init the admin, sign in, and read
`/api/v1/hubs`, `/users`, `/roles`, `/system_info`. Expect it to start, every read 200, and no `forbidden` in its log.

### L20. Headless joining, install hardening and upgrades (S29 to S32)

1. Headless (S29): on k3s with `anonymous-auth=true` and a discovery binding for `system:unauthenticated`, a
   ServiceAccount `hub-bootstrap` mints the join token through a token integration installed with the portal. Expect
   another ServiceAccount's token refused (403); the joining key unable to delete hubs; remove the hub, mint a new
   token, restart the hub, and it joins again.
2. Install hardening (S30): 11 checks on installs by chart and addon. All passed, and they found three issues now
   fixed: in-flight requests drained on SIGTERM; the local portal's join token and CA Secrets read through the API, not
   mounts, so a hub enabled first doesn't hang; an unused local-hub join token revoked, so a removed local hub can rejoin
   at once.
3. Re-check (S31), with an image built from the PR head: rejoin in about 5s after removal; hub-first install by addon and
   by chart; 6 restart rounds of 2 portal and 2 hub replicas, each back in 4 to 17s; SIGTERM drains a 9s request; no TLS
   handshake errors; no RBAC refusals.
4. Upgrade migration (S32): from KubeVela 1.11.2's velaux addon, with Helm 4.2.3, move to the new addon. Expect the
   datastore namespace kept and taken over (the garbage-collect `never` and take-over rules), every record still there.

### L21. UI walk, wrong-mode pages and the refusal page (S2, S33)

The walker is a Playwright script over every router page (`/applications` and its sub-pages, projects and their tabs,
`/platform/projects`, pipelines, shared workflows, envs, targets, clusters, configs, addons, definitions and their
sub-pages, DefKit, packages, integrations, reports, roles, users, service keys, permission sets, settings, group
mappings, `/settings/hubs`, project access, plugins, and every `/all/...` page), with parameters taken from the first of
each thing. It takes places as `name=base[,token=<file>][,prefix=/hubs/<hub>]`, signs in (password, or a session from
the file), and reports page errors, console errors, 5xx answers and refused API calls, exiting 1 on a page error or 5xx:

```bash
node walk.js out portal=http://127.0.0.1:8240,token=portal.tok \
  eu=http://127.0.0.1:8240,token=portal.tok,prefix=/hubs/eu lone=http://127.0.0.1:8224
```

Expected: no page error or 5xx anywhere. At the portal root, hub pages render "This page belongs to a hub, not the Global
Portal. Pick a hub above to open it there."; `/hubs/us/settings/hubs` renders "This page is on the Global Portal, not a
hub." with "Open it there"; a lone hub's `/settings/hubs` renders "This page is only on a Global Portal, and this VelaUX
is a hub."; none makes a failed call. A
hub that refuses the user (26018, 26020, 26023, 26025, or 403 on `user_info`) shows the Refused page once, not a toast
per read, with "Pick another hub".

### L22. Cloud Shell (S34)

Enable the cloudshell addon on `vela-portal-ap`. From the portal open `/hubs/ap/applications` and Cloud Shell. Expected:
a confirm titled "Cloud Shell runs on the hub", with "Open Asia Pacific", then a new tab at the same page on the hub's
own VelaUX (`http://127.0.0.1:8227/applications`, which sends a signed-out user to its `/login`).

### L23. SSO through the portal (S8, S25)

1. Dex `v2.41.1` in Docker (memory storage) behind the portal's `/dex` path, issuer `http://127.0.0.1:8240/dex`, client
   `velaux`, and a `mockCallback` connector from Secret `vela-system/sso-test-mock`. The http issuer is accepted because
   it is on loopback. On `eu` and `us`, Portal trust's Login provider (issuer) is that issuer and Portal client ID (audience) is `velaux`.
   Expected: an SSO admin reads both hubs as admin; a mock user (`kilgore@kilgore.trout`) is made on each hub with no
   roles; a fan-out across every hub refreshes the user's Dex token once, not once per hub; restarting Dex under warm
   hubs causes no refusals (hubs reread JWKS on a signature failure).
2. Password fallback (S25): an admin signed in through Dex's local password connector; delete the kept login Secret on
   the portal and restart it. Expected: reading `ap` still works, held to the ceiling (the hub logs "held to project"),
   rather than failing with 26013.

## 3. What is not proven

- **No e2e in CI.** Portal, joining, forwarding, All Hubs, SCIM and releases are covered by unit tests and by the live
  runs above, which are not automated and not in the repo.
- **The catalog addons.** `addons/velaux-portal` and the narrow role in `addons/velaux` are on an unmerged fork branch.
  Chart parity is a test, but the addons themselves are proven only by L1, L19 and L20.
- **The UI gaps** in [build.md](build.md): plugin logos through a portal, the Permission Sets page on the portal,
  webhook and Dex URLs on hub pages. A down hub's page in a browser was never checked.
- **Crate releases.** L17.6 is written from the code and has not been run.
- **Two portal replicas moving one release at once.** Watches lead by Lease, but staging and promoting hold only a
  per-replica guard.
- **Rotation of personal and service keys.** Only the portal's own renewal path (`/service_keys/self/rotate`) is
  exercised; the key gate looks like it blocks the others, with no test either way.
- **`--portal-required-groups` with portal password users.** Every portal-signed person is refused there, since SCIM
  groups aren't counted; this is read from code, not run.
- **Hubs on KubeVela 1.10** behind a portal: only 1.11.2 and 1.12 were run live; 1.10 was a fake-fleet version.
- **The narrow ServiceAccount's own token.** `impersonate` can't be narrowed to group prefixes, so a leaked VelaUX
  token is still cluster-admin-equivalent. The narrow role protects the default path, not a compromised VelaUX.
- **Microsoft's SCIM validator** could not be reached; Entra was proven by replay only.
- **Scale beyond 50 hubs** and the All Hubs cache under memory pressure.
- **MySQL and Postgres** stores for the portal were covered by schema and race tests, not run live.

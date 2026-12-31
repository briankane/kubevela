# KEP-2.31: VelaUX Across Many Hubs

**Status:** Built and merged in velaux ([kubevela/velaux#1031](https://github.com/kubevela/velaux/pull/1031), merge commit
`764a4728`, 2026-12-07). The catalog side (the `velaux` addon's narrow role and the `velaux-portal` addon) is built but
unmerged. Data residency is proposed only. See [Status](#status) for each part.
**Parent:** [vNext Roadmap](../README.md)
**Repos:** velaux (server, UI, Helm chart `charts/velaux`), catalog (`addons/velaux`, `addons/velaux-portal`)
**KubeVela versions:** each hub may run any release VelaUX supports (1.10 to 1.12); releases need 1.12 on the hub.

| File | Holds |
| --- | --- |
| This README | What and why, the shape, each part in outline, interfaces with other KEPs, decisions, status |
| [design.md](design.md) | Each flow step by step, with diagrams, the code that carries it, and the rules that are easy to get wrong |
| [reference.md](reference.md) | The contract: datastore models, REST API, flags, chart values, headers, token formats, RBAC, error codes |
| [route-access.txt](route-access.txt) | Every route's access in each mode, the route golden at `764a4728` |
| [scim.md](scim.md) | The SCIM endpoint in full |
| [build.md](build.md) | Dependencies, files map, build order, VelaUX pages, CLI |
| [testing.md](testing.md) | Tests by area and the live scenarios to rerun, with commands |
| [images/](images/) | Screenshots of the merged build |

Everything here describes velaux at `764a4728` unless it says otherwise.

### Rebuilding from this KEP

This KEP is written so the feature can be built again from it alone. Read it this way:

- **"The same behaviour" means the behaviour as designed**, not every detail of `764a4728`. Where the code and the
  design differ, design.md, build.md and this README mark the difference **Known gap**. A Known gap is a bug, not
  behaviour to copy; [Known gaps](#known-gaps-in-the-merged-code) gives a proposed fix for each, not yet agreed. Where a
  fix changes an answer (a route's access, an error's text, a scenario's expected result), update the route golden and
  the scenario with it.
- **Scope is KEP-2.31 only.** The squash carried other features. build.md lists, by file, what is KEP-2.31, what rides
  along because KEP-2.31 relies on it, and what to leave out.
- **Fork-only work is not part of it.** `--hub-identity`, `WithOwnGroups` and `--portal-catalog-account` are on velaux
  fork branches, not in `764a4728` (Interfaces, below). Leave them out.
- **Counts in testing.md are what the original runs found**, not pass marks. A scenario passes when each expected
  statement holds.
- **The catalog side is outlined, not written out.** The `velaux` addon's narrow role and the `velaux-portal` addon are
  on an unmerged branch; build.md gives their parameters and resources, not their CUE.

## What it gives people

Today an organisation with a hub per region has one VelaUX per hub: one browser tab, one sign-in and one set of
bookmarks each, and no page that answers "what's unhealthy anywhere right now?". With this KEP:

- A person signs in once, at a **Global Portal**, picks a hub from the picker, and works on that hub's own pages exactly as
  on the hub's own VelaUX. Each hub's own roles still decide what they see.
- **All Hubs** pages read every hub at once (applications, projects, clusters, definitions, addons) and survive a hub
  being down.
- A definition, addon or crate goes out to hubs in order as a **release**: staged with conflicts listed, deployed to the
  first step, promoted step by step, each hub applying it as the person who gave the go.
- Machines sign in without a stored secret, through **token integrations** (GitHub Actions, Okta, Kubernetes
  ServiceAccount tokens, any OIDC issuer), or with **access keys** where they must.
- An identity provider provisions users and groups once, over **SCIM**, at the portal.
- A hub's VelaUX is no longer cluster-admin.

"Global Portal" is the name people see; the code and flags say `portal` (`--mode=portal`). It is not a cluster in the
Cluster API sense: each hub manages its spokes, and the Global Portal manages hubs.

![The portal's home: every hub, its reachability and KubeVela version](images/portal-hubs.png)

## Motivation

The obvious fix, one VelaUX with a client per hub, falls apart on contact with the code: 22 services and about 166 call
sites hang off a single injected `kubeClient`, and the one VelaUX would hold a strong credential for every hub. That is a
big refactor to build a single point of compromise. The hubs already have a good API each, their own VelaUX. What's
missing is a way to sign in once, pick a hub, and read across them.

### Goals

- One sign-in for every hub, through the identity provider the organisation already uses.
- Every existing VelaUX page works against any hub, unchanged.
- All Hubs pages that read every hub at once and survive a hub being down.
- Each hub keeps its own users, projects and roles: an admin on one hub is nothing on another.
- No Kubernetes credential leaves its hub. The portal holds VelaUX keys only.
- Hubs on different KubeVela releases side by side, each showing what it supports.

### Non-Goals

- Writes from All Hubs pages, except releases. They show and link; changes happen on the hub's own pages.
- Syncing users, projects or roles between hubs.
- Hubs the portal can't reach over HTTPS. Dial-out from hub to portal waits for agent-dispatch (KEP-2.2 to 2.4); the
  portal's hub client sits behind one interface so it can be swapped.
- Replacing a hub's own VelaUX. It still works alone, with or without a portal.

## Shape

```mermaid
flowchart TB
  B[Browser] -->|one sign-in: local or Dex| P[Global Portal<br/>VelaUX --mode=portal]
  P -->|/hubs/eu/api/v1/...<br/>portal key + identity token| EU[VelaUX eu]
  P -->|same| US[VelaUX us]
  P -->|same| AP[VelaUX ap]
  EU -->|impersonates the user| HEU[(hub eu, KubeVela 1.12)]
  US -->|impersonates the user| HUS[(hub us, 1.11)]
  AP -->|impersonates the user| HAP[(hub ap, 1.10)]
```

| Layer | What | Who runs it | Does |
| --- | --- | --- | --- |
| Hub | VelaUX as today, on a narrow role | Each hub's platform team | Talks to its own hub and spokes; owns its users, projects, roles |
| Hub access | Portal Access Key (`vsk_...`, scope `portal`) | The hub makes it on joining; the portal keeps it in a Secret and renews it | Lets the portal call the hub, always naming who it acts for |
| Global Portal | VelaUX in portal mode, same image | Platform owner | Sign-in, hub registry, forwarding, All Hubs pages, releases, SCIM |
| UI | The same `velaux-ui` build | | On a hub page its API base is `/hubs/<hub>`, so every existing call lands on that hub |

## The parts

Each part in outline. The flows, code and rules are in [design.md](design.md); names and numbers in
[reference.md](reference.md).

### A hub VelaUX that isn't cluster-admin

A portal makes a hub's VelaUX reachable from further away, so the hub's VelaUX stops being cluster-admin first.

- **Impersonation is on by default** (`EnableImpersonation`, beta). Kubernetes calls act as the signed-in user. A call
  impersonates only when the request context carries a user, so the RBAC filter puts the user on every request, and
  VelaUX's own work uses an explicit server client.
- **`kubevela:ux` is split by who is acting:**

  | Acting | Kubernetes user and groups | Bound to |
  | --- | --- | --- |
  | VelaUX's own writes (records, grants) | user `kubevela:ux:server`, group `kubevela:ux:admin` | cluster-admin |
  | VelaUX's own reads with no user | its ServiceAccount | `kubevela:ux:server` ClusterRole (narrow) |
  | A platform admin | the user, group `kubevela:ux:admin` | cluster-admin |
  | Anyone else outside a project | the user, groups `kubevela:ux:reader` plus `kubevela:ux:role:<role>` per writing platform role | reader role; each writing role's group bound on upgrade |
  | Anyone in a project | the user, the project's groups | the project's bindings |

  `kubevela:ux` itself stays bound to cluster-admin as a legacy group (`clustergateway:kubevela:ux`) for older VelaUX
  builds on the same cluster.
- **Platform definitions are read as VelaUX and written as the user**, so a project member sees the catalogue without a
  Kubernetes role in `vela-system`.
- **The velaux Helm chart ships the role** (`charts/velaux/templates/rbac-hub.yaml`); the catalog addon mirrors it. Rules
  are in [reference.md](reference.md#38-rbac).
- **Joining a cluster** binds VelaUX's groups on it, so spokes answer impersonated calls as the hub does.

The ServiceAccount's `impersonate` right can't be narrowed to group prefixes (RBAC matches exact names; project groups
are made at run time), so a leaked ServiceAccount token can still reach cluster-admin through `kubevela:ux:admin`. The
narrow role closes the default path, not a compromised VelaUX.

Proved by an API sweep (about 290 calls across 15 areas) and a browser walk of every page as admin and as a project
member: VelaUX's own account was refused nothing, and the results matched the cluster-admin baseline
([testing.md](testing.md)).

### Access keys

A key is a credential for a machine, sent as `Authorization: Bearer vsk_<id>_<secret>`. `authTokenCheck` takes the key
path on the `vsk_` prefix and the JWT path otherwise.

| Kind | `scope` | Made on | Acts as | May do |
| --- | --- | --- | --- | --- |
| Portal Access Key | `portal` | a hub, by the hub on joining | whoever the portal proves is signed in, per request | that person's roles on the hub |
| Personal Access Key | `personal` | a hub or the portal | its maker | its permission sets, within its maker's roles now |
| Service Access Key | `service` | a hub or the portal | a service account made there | its permission sets, within the account's roles **and** its creator's rights now |

- At rest: SHA-256 of the secret (high entropy, so no slow hash). The secret is shown once.
- Expiry up to `--service-key-lifetime` (default 2160h, minimum 2h). Allowed networks per key; `X-Forwarded-For` counts
  only from `--trusted-proxies`.
- Making a key needs `serviceKey:create`; a portal key also needs `portalTrust:update`.
- Rotation is `POST /api/v1/service_keys/self/rotate`, made with the key itself: the portal uses it to renew its keys. The
  successor's id is derived from the old one, so two rotations give one successor; the old key works for one more hour.
- A portal key on its own acts as nobody: every request must name who it acts for, or it is refused.
- Personal and service keys name at least one **permission set** and may carry rules of their own. Built-in sets:
  `applications-read`, `projects-read`, `clusters-read`, `definitions-read`, `addons-read`, `definitions-write`,
  `health-reader`, `catalog-reader`, `schema-reader`, and on the portal only `hubs-read`, `hubs-write`, `hubs-delete`,
  `hubs-join`. Their rules are in [reference.md](reference.md). An admin may also grant a set to a user, group or
  service account in one project or every project.
- On the portal a key may also name hub labels (`env=prod`): it then reaches only hubs carrying all of them.
- A VelaUX can switch personal and service keys off, each kind by itself. Existing keys are refused, not deleted.
  Portal keys and integrations keep working. The same settings name users and groups whose keys may only read.

![Keys off, glob rules and read-only keys](images/machine-access.png)

### Service accounts

A user for machines, made on the Users page, with no password or email. It never signs in by password, Dex or act-as.
Through the portal, a service account reaches each hub as that hub's copy of it: the portal signs `sub` = its name with
`svc: true`; the hub finds or makes a user of that name marked as the portal's copy, with no roles. A hub user of that
name that is not such a copy is refused, and a copy may not hold platform roles. The same name is the same account on
every hub, and each hub's admin decides what it may read.

### Token integrations

A machine whose platform already gives it a token signs in with that token, so VelaUX keeps no secret for it.

| Thing | Made | Holds |
| --- | --- | --- |
| Integration | once per (issuer, audience), on each VelaUX that takes its tokens | type (Okta, GitHub Actions, Kubernetes, OIDC), issuer, audience, enabled; a JWKS URL and CA where discovery can't reach the keys |
| Rule | per integration, in order | claims to match (`equals`, `prefix`, or `glob` where globs are on), the service account it acts as, permission sets, hub labels |

A JWT whose unverified `iss` is not VelaUX's own is tried against the integrations with that issuer: signature (RS, ES
or PS, 256 to 512 only), audience, expiry; then the rules in order, first match wins, no match refused. A rule acts only
as the account it was saved for. Integrations can also be **installed** with the chart (`tokenIntegrations`): those are
read-only in the API, applied at start and every 5 minutes, and make and retire their own service accounts, granting
their sets in every project.

![Integrations](images/integrations.png)

### Acting as a user

Every request the portal sends with a portal key carries `X-VelaUX-Identity`, a token saying who is signed in:

| Identity | When | The hub checks |
| --- | --- | --- |
| The person's own ID token from the identity provider | The portal and hub share a provider and the hub's trust names its issuer and audience | Signature by OIDC discovery, audience, expiry, `email_verified` true |
| A token the portal signs (Ed25519) | Local users, service accounts, and SSO users whose SSO session has ended under a password session | Signature against the portal's key from the join, `iss` `velaux-portal`, audience the hub's key id, at most 5 minutes |

The hub then finds the user: people by email (case-insensitive), made on first visit as `portal-<12 hex>` (an HMAC of
the email keyed by the hub's install id) with no roles; service accounts by name as copies; disabled users refused. The
user then goes through the normal RBAC filter and impersonation.

Beside the identity, signed headers carry what else the hub must know: `X-VelaUX-Groups` (the person's groups on the
portal, from SCIM), `X-VelaUX-Limit` (the sets a key or integration is held to), `X-VelaUX-Job` (a CI job's own
token), `X-VelaUX-Background` (the portal's cache refreshes, counted in a rate-limit share of their own). The portal
strips these, `Authorization` and cookies from every browser request.

**What a portal-signed identity may hold.** A hub trusts the portal to say who is signed in, not to make anyone an
admin. Platform roles reaching a hub on a portal-signed identity are held to the hub's `portalRoles` setting: unset
allows nothing, `view` allows list and detail on definitions, clusters, namespaces, targets, addons, addon registries
and projects, `all` takes them whole. Project roles given only by the portal's groups are held the same way by
`portalProjectRoles`. Roles given by hand, and an SSO identity's roles, are not held.

A hub may also refuse the portal's people by sign-in connector (`--portal-allowed-connectors`) or by group
(`--portal-required-groups`), before it keeps any record of them. `X-VelaUX-Act-As: <username>` names a hub user with no
proof; a hub honours it only when its trust allows names, off by default and switched off on joining.

![A hub's Portal Trust settings](images/portal-trust.png)

### Joining

```mermaid
sequenceDiagram
  participant A as Portal admin
  participant P as Global Portal
  participant H as Hub VelaUX
  A->>P: mint join token (vjt_..., 1h, hashed)
  Note over H: starts with --portal-url and the token
  H->>H: make its own portal key
  H->>P: POST join: token, key, name, URL, labels
  P->>P: claim token by deleting it
  P->>H: GET /system_info with the brought key
  alt hub unreachable
    P->>P: put the token back
    P-->>H: 502, hub retries
  else reachable
    P->>P: save hub, key in Secret velaux-hub-<name>
    P-->>H: issuer, audience (Dex only), portal public key
    H->>H: save as its portal trust
  end
```

A hub joins again only when given a different token or portal URL, and drops the earlier key. Each join resets the
hub's portal roles, project roles and CI job settings to their defaults. The portal checks the hub's certificate against
`--hub-ca-bundle`; the hub checks the portal's with `--portal-ca-bundle` (or its file, env or Secret forms). The portal
renews each hub's key at `--hub-key-renew-at` (67% of its life) and flags a hub whose trust has drifted (issuer or key
mismatch, names allowed, `portalRoles=all`).

A portal and a hub can share one cluster (`localHub` on the portal, `joinLocalPortal` on the hub), joining over the
in-cluster Service with VelaUX's own TLS (`--tls-secret`, self-signed when absent). A hub can also join headless, with
its token from a Secret or file.

![Minting a join token](images/join-token.png)

### The portal

| Part | Behaviour |
| --- | --- |
| Sign-in | The portal's own, local or Dex. Its session token never leaves it; hubs refuse it. |
| Hub registry | Records in the portal's datastore: name, alias, URL (https, or http to loopback), CA bundle, labels in Kubernetes label syntax. The key is in Secret `velaux-hub-<name>`. The portal groups hubs by one label key, `region` by default. |
| Forwarding | `/hubs/<hub>/api/v1/...` and `/hubs/<hub>/proxy/plugins/...` go to the hub with its key and the identity. `/hubs/<hub>/public/plugins/...` goes with neither (static files). Anything else under `/hubs/<hub>/` serves the portal's UI. |
| Health | Each hub's `/system_info` every 30s: reachable, last seen, KubeVela version, error, key expiry, trust issues. The same pass renews keys and learns each hub's required groups. |
| Served on the portal itself | sign-in, users, roles, permission sets, keys, integrations, hubs, All Hubs, releases, registries, release watches, SCIM, settings |

![Manage Hubs](images/portal-manage-hubs.png)

### Hub pages and the picker

The portal serves the same `velaux-ui`. On a hub page the UI reads `/hubs/<hub>` from the address (`hubBase()`) and uses
it as the router basename, the API client's base and the plugin loader's base, so no page is rewritten. Sign-in and token
refresh go to whoever served the page. Each hub's pages are gated on that hub's own capabilities, read from its
`/system_info`, so a 1.10 hub hides resync and restart while a 1.12 hub beside it shows them.

The hub picker is in the top bar beside the project picker. It lists the hubs the person may enter, with alias and
KubeVela version, plus "All hubs". Cloud Shell can't run through the portal: on a hub page it offers to open the same
page on the hub's own VelaUX.

![The hub picker](images/portal-switcher.png)

### All Hubs pages

| Page | Reads from each hub | Notes |
| --- | --- | --- |
| Hubs (home, `/`) | the portal's own records and health | Reachability, labels, KubeVela, last checked |
| Applications | the application list | Hub is a column and a filter; health chips filter to what's unhealthy |
| Projects, Clusters | their lists | |
| Definitions, Addons | their lists, compared by hash | Grouped by name; one at different versions shows how many, and each opens its detail |
| Rollouts | the portal's releases | Experimental, see Releases |

Each hub has 15s to answer, at most 25 are read at once, and a page waits 3s before listing slow hubs as pending. A hub
that fails shows in one warning line ("N of M hubs could not be read in full"); the page never fails as a whole. Answers
are cached per replica and per caller: an answer under 30s old is served as is (a `fresh=true` read takes the cache only
within 10s of the last good read), served stale up to 60s old while reread, kept warm for 10 minutes
after last asked, failures remembered for 30s, bounded by `--all-hubs-cache-size` (512 MiB).

![All Hubs applications](images/portal-all-applications.png)

### Releases (experimental)

A release takes a definition, or an addon or crate at a pinned version, to hubs along the portal's release path: steps
chosen by hub labels, such as `env=dev` then `env=prod`. A hub goes in the first step whose labels it carries.

```mermaid
stateDiagram-v2
  [*] --> staged: stage (dry run on every step)
  staged --> staged: deploy refused, 409 until conflicts are acknowledged
  staged --> deployed: deploy, first step applied cleanly
  staged --> failed: deploy, a hub errored
  staged --> done: deploy, path of one step
  deployed --> deployed: promote to the next step
  deployed --> failed: promote, a hub errored
  deployed --> done: promote, last step applied
  failed --> deployed: promote retries the same step
  failed --> done: promote retries the last step
  staged --> stopped: stop
  deployed --> stopped: stop
  failed --> stopped: stop
  done --> [*]
  stopped --> [*]
```

Stop only marks a release stopped: nothing on any hub changes, and there is no route that deletes a release or what it
installed.

1. Staging dry-runs on each hub (server-side, so the hub's webhook answers) and lists conflicts: drift from the last
   release, another release in flight, or a hub it won't apply on. Each must be acknowledged; new ones found at a later
   step must be too.
2. Each step applies through each hub's own API as the person who gave the go, up to 8 hubs at once.
3. A release watch polls an OCI registry and stages the newest new tag as a service account. Deploying stays with people.

Hubs below KubeVela 1.12, or whose version isn't known yet, are skipped and say why. Releases appear only when VelaUX
starts with the `EnableRollouts` feature gate (chart `enableRollouts`, off) and an admin switches them on in the portal's
settings. The UI calls them Rollouts; the API says release.

![Staging a release](images/releases-stage.png)

### SCIM

Each VelaUX serves SCIM 2.0 at `/scim/v2`, with its own bearer secrets (`vsc_...`, at most two live). Behind a portal
the provider points at the portal: a hub that trusts a portal (its `PortalTrust` has an `issuer` or a `portalKey`, whatever the server mode) refuses to make SCIM secrets (32005; one made before it joined keeps working), and the portal's groups reach
each hub on every request in `X-VelaUX-Groups`. Group roles a hub gives are recorded as given by groups, so leaving a
group takes them away and roles given by hand stay. Personal details beyond name, email and groups are dropped unless an
admin keeps them field by field; on delete they are cleared by default.

![SCIM settings](images/scim.png)

### Data residency (proposed, not built)

A hub bound to a region could be marked residency-bound in the registry: forwarded live as any other hub, but its
answers never cached, left out of All Hubs merged lists and shown as a row of its own fetched on demand. Nothing of this
exists in the code at `764a4728`.

## Worked example

Aoife signs in to the portal through the company's Dex. She opens All Hubs, Applications. The portal sends
`GET /api/v1/applications` to eu, us and ap, each with that hub's portal key and Aoife's ID token as her identity. Each
hub checks its key and her token, finds her by email, loads her roles, and impersonates her against its own cluster. eu
and us answer; ap misses the 15s timeout. She sees the eu and us rows and the warning "1 of 3 hubs could not be read in
full; the rest are shown". She clicks `shop` on eu and lands on `/hubs/eu-west/applications/shop`, eu's own page, with
eu's rules deciding what she can do.

Ciarán has never opened us-east. When the portal first acts as him there, us-east makes him as `portal-<12 hex>` with no
roles, so its row is empty for him until us-east's admin adds him to a project.

## Security

| Risk | Answer |
| --- | --- |
| A stolen portal key | Acts only as people it names, each held to their hub roles and the portal ceiling; revocable per hub; allowed networks; last use recorded; kept in Secrets on the portal's cluster |
| A forged identity header from a browser | Honoured only with a portal key; the portal strips them from every browser request |
| The portal making someone a hub admin | Platform roles on a portal-signed identity are held to `portalRoles`, none by default |
| A taken-over portal repointing hubs | A hub never pulls its trust from the portal again; drift is flagged on the portal and fixed by hand on the hub |
| The portal holding refresh tokens | In Secrets `velaux-login-*` in the portal's datastore namespace, only for SSO users |
| A portal admin naming any person | The portal is trusted to say who is signed in, as an SSO reverse proxy is; hub logs show every act-as |
| Name clashes across hubs | People are matched by email, never by username |
| A hub VelaUX holding cluster-admin | The narrow role and the `kubevela:ux` split, on by default; a leaked ServiceAccount token is still a risk (above) |
| A provider token used beyond intent | Only configured issuers; each rule names the claims it accepts; no rule, no access; keys can be switched off |

## Interfaces with other KEPs

| KEP | Seam | Rule | State |
| --- | --- | --- | --- |
| KEP-2.37 access model, "VelaUX acts under the name the hub knows" | Which Kubernetes name a VelaUX user acts under | One person, one name on a hub | **Gap.** The hub-identity work (`--hub-identity`, velaux fork commits 7ba580a2, 1eb7e911, not upstream) sets the hub name only for session tokens. A person reaching a hub through the portal acts as `portal-<12 hex>`, so Kubernetes grants to their provider name miss them. To settle: whether a forwarded provider ID token counts as signing in through the connector, and which name a portal-signed person acts under |
| KEP-2.37, tenancy impersonating a person's own groups | Groups in impersonation and grants | `system:`, `kubevela:`, `vela:` never; the hub's own sign-in, provider-token and SCIM groups as they are; portal-signed groups only where `portalProjectRoles` is `all` (design.md section 5, rule 25) | Agreed 2026-12-31. 2.37 states it under "Which groups VelaUX passes on"; its fix for impersonation is on a local velaux branch (`test/portal-groups-ceiling`), not merged. Permission set grants still match portal-signed groups at `764a4728`: Known gap below |
| KEP-2.36 Projects and Tenants | Tenants per hub | The portal reads Tenants per hub and never syncs them | 2.31 has no Tenant pages yet; a hub's `/tenants/<tenant>/...` pages nest under `/hubs/<hub>/`. "Platform roles" in the ceiling become Platform Tenant membership there |
| KEP-2.2 to 2.4 agent-dispatch | Hub dial-out | The portal's hub client is one interface | Not used yet |
| KEP-2.33 conditional addons and crates | Release kinds | Releases install through the `addon` and `crate` components | Built against kubevela#7790 |
| CLI parity plan | `vela login`, `vela hub`, `vela release`, `vela service-key`, `vela user`, `vela pipeline` call VelaUX's REST API | One portal token reaches every hub; the kubeconfig context picks the hub | Agreed as a later stage, not started |
| Backstage catalog | `--portal-catalog-account` reads All Hubs for Backstage | | velaux fork branch `feat/backstage-catalog`, not upstream |

`--hub-identity`, `WithOwnGroups` and `--portal-catalog-account` are not in `764a4728` and not part of KEP-2.31. A
rebuild leaves them out; they are named here only for the seams they will meet.

## Decisions

### Chosen

| Decision | Why |
| --- | --- |
| A portal in front of hub VelaUXes, not one VelaUX with a client per hub | 166 call sites on one client, and one credential for every hub |
| The hub verifies who is signed in itself; email is the identifier | Usernames clash across hubs |
| Local portal users get a portal-signed Ed25519 token valid 5 minutes | No shared provider to prove them |
| Platform roles narrowed through the portal, not refused | Refusal left a hub admin unable to read through the portal |
| A limit is its own signed token, not a claim in the identity | A person's identity can be their provider's token, which the portal can't add to |
| A hub never re-pulls trust from the portal | A taken-over portal could point hubs at its own provider |
| CI jobs: the hub pins the issuer and the accounts jobs may act as; the job token travels as is | The hub never trusts the portal for who a job is |
| Rules map tokens to existing accounts; only installed integrations make accounts | Nothing gets access unless an admin wrote it down |
| Leader-free once-only writes through the store's add-if-absent (SCIM lease, rotation successor id, install claim, join token by delete) | Works on every store; `resourceVersion` is kubeapi only |
| Release watches on a Lease leader | One replica polls |
| Releases replace wave rollouts; each step runs as whoever gives the go | No stored credential to run later waves |
| The drift stamp lives on the hub's object | Drift survives a portal rebuild |
| SCIM with its own `vsc_` secret, matched by email, deprovision disables | A SCIM client is not a service account |
| `velaux-portal` its own addon; one Helm chart with `mode: hub|portal` | Each install owns its RBAC and Secrets |
| VelaUX serves TLS itself, self-signing when no certificate | A hub on the portal's cluster joins over its Service |
| "Global Portal" over "Management Cluster" | Cluster API uses that for each hub |
| Hub labels in Kubernetes label syntax, the portal picks a group key | Regions are one label among many |
| Each install has its own Dex config Secret: `dex-config` on a hub, `velaux-portal-dex-config` on a portal (chart `dexConfigSecret`, flag `--dex-config-secret`). A portal and a hub share `dex-config` only when the portal signs in through the dex addon, which reads that Secret alone. | Each VelaUX writes its own static client and connectors into the Secret, so two installs on one Secret contend for it, as they would for one group mappings ConfigMap or signing key |

### Rejected

| Option | Why not |
| --- | --- |
| Hubs dial out to a central VelaUX | Needs an agent on every hub; revisit with agent-dispatch |
| The portal forwards the person's own hub token | A session per hub is the problem being solved |
| Syncing users to every hub | Couples hubs; making them on first visit with no roles keeps access explicit |
| Per-connector sign-ins on the portal | One person with two providers is the provider's job |
| A fixed view role for portal-signed admins | Would hand a configs-only user definitions and clusters |
| Re-joining as the drift fix | Needs a token per hub, and a taken-over portal could repoint |
| Pushing integrations from the portal to hubs | The hub would trust the portal for the issuer |
| A join token replacing a hub's key | `hubs-join` would become `hubs-write` |
| Pages of hub groups, k-way merge, a portal index | Uneven pages, N calls per page, visibility is per hub |
| Renewal at a share of the portal's lifetime | Each hub sets its own |
| A key's own rules as a layer over all its sets | Their Deny would narrow the sets |

## Status

| Part | State |
| --- | --- |
| Narrow hub role, impersonation on, `kubevela:ux` split, upgrade migration | Merged (velaux `764a4728`, chart included) |
| Catalog `addons/velaux` narrow role and `addons/velaux-portal` | Built, unmerged: catalog `feat/velaux-narrow-role` at 75f1eb2f on the briankane fork, no PR |
| Access keys, permission sets and grants, keys off, read-only keys, rate limits | Merged |
| Token integrations, installed integrations, CI jobs through the portal | Merged |
| Acting as a user, ceilings, groups, limits, act-as | Merged |
| Portal mode, joining, renewal, health, trust drift, local hub, TLS, headless join | Merged |
| Runtime API base, hub picker, per-hub capabilities, All Hubs pages and cache | Merged |
| SCIM, personal details | Merged |
| Releases, release watches, artifact registries | Merged, experimental behind `EnableRollouts` |
| Sign-in hardening (SSO from the first start, password sign-in off, init admin Secret, login set by the install) | Merged in the same squash; not KEP-2.31 (build.md) |
| Data residency | Proposed, not built |
| Hub identity through the portal (KEP-2.37 seam) | Not settled, see Interfaces |
| CLI | Not built; planned |
| Narrated video or interactive demo | None. Idea: a walk-through page with the eu/us/ap fleet from [testing.md](testing.md) |

### Known gaps in the merged code

Each is a bug in `764a4728`: don't copy it. The right-hand column is the proposed fix, not yet agreed; where it says "not settled", leave the behaviour open. design.md marks more Known gaps in place, each
in the same sense.

| Gap | Where | Proposed fix |
| --- | --- | --- |
| With `--portal-required-groups` set, every portal-signed person is refused (portal SCIM groups are not consulted) | `portal_trust.go`; no test covers it | Not settled: Open question 5 |
| The portal hides a hub for a missing group, not for a refused connector | `hub_groups.go` | Hide and refuse a hub whose connectors refuse the person, as for a missing group. The data is there: `checkTrust` reads `PortalTrust.allowedConnectors` from `GET /service_keys/self/trust` and would keep it beside `requiredGroups`; the person's connector is the portal's `User.SignIn` (`sso:<connector>`, or `password` as `local`). The portal refuses with 403, 26018, as `ClosedTo` does for groups, its message `<alias> does not take sign-ins from the login provider you used`, the connectors only in the log (proposed, not agreed) |
| Error 26006 says "a service key may live at most 90 days" whatever `--service-key-lifetime` is | `bcode/026_service_key.go` | The message names the lifetime in force: "a service key may live at most <lifetime> here; rotate it before then" (design.md section 2 rule 15) |
| Personal and service keys can't reach `/service_keys/self/rotate` (no permission filter on the route) | `service_key.go`; no test covers it | Every kind of key may rotate itself there: the handler passes the key limit once it has found the caller's key; the golden lines stay `signed-in` (design.md section 2 rule 16) |
| A definition release applies on a hub without `EnableRollouts`: `PUT /api/v1/definitions/{name}` is ungated | `release.go` | The route takes `rolloutsGate`, so such a hub answers 404, 27033, as release installs do; the golden is unchanged (design.md section 9 rule 12) |
| The running guard on a release is per replica, so two replicas can move one release at once | `release.go` | A store-row lease `release-<id>` held for each move, 10 minutes, no wait; a held one answers 409, 27035 "another VelaUX replica is moving this release; try again shortly" (design.md section 9 rule 11) |
| A definition release's `version` and the All Hubs version of the same definition can differ: staging hashes the spec as given, All Hubs the hub's typed re-marshal | `release.go` | Staging round-trips the spec through the kind's typed `v1beta1` spec before hashing; the spec stored and sent stays as given (reference.md section 2.8) |
| A person whose email changes at the IdP becomes a new user with no roles on each hub; the old one is left behind | `portal_trust.go` (`userByEmail`) | Not settled: Open question 6 |
| Plugin logos load from the root, not under `/hubs/<hub>` | `plugin-card`, `AppRootPage` | Logos go through `hubPath()` |
| The Permission Sets menu is missing on the portal, though its API is served | `MenuService.tsx` | The menu has `portal: 'also'` |
| Webhook and Dex URLs on hub pages are built from the browser's address | `TriggerList`, `PlatformSetting` | Not settled: Open question 1 |
| A permission set granted to a group applies to anyone the portal signs into that group, whatever `portalProjectRoles` says (`grantedTo`, `permission_set.go`) | `permission_set.go`, `portal_scim_groups.go` | Match portal-signed groups only where `portalProjectRoles` is `all`, and for a grant in every project only where `portalRoles` is `all` too: [velaux#1088](https://github.com/kubevela/velaux/pull/1088), open (design.md section 5, rule 26) |
| The picker shows no reachability badge | `HubPicker` | The picker shows each hub's reachability, as the portal home does (build.md, Known UI gaps) |
| Removing a hub on the portal deletes the portal's key Secret but leaves the key on the hub, where it works until it expires or is revoked there | `hub.go` | The UI says to revoke it there: the remove confirm already ends "revoke the key there too"; the `Hub removed` toast becomes `Hub removed. Revoke its key on the hub: Service Keys.` (proposed, not agreed). The portal can't revoke it: a portal key reaches only the four `keyOnly` routes as itself, and `DELETE /api/v1/service_keys/{id}` needs a hub user with `serviceKey:delete`. A self-revoke route (`DELETE /api/v1/service_keys/self`, `keyOnly`, golden `signed-in`) would let it; proposed, not agreed |
| The chart's `dbType` takes `mysql`, but `Validate` refuses any datastore type but `kubeapi`, `mongodb` and `postgres`, so a MySQL install never starts | `pkg/server/config/config.go` | `Validate` takes `mysql`, which the server already opens |

## Open questions

1. Webhook and Dex URLs on hub pages need the hub's own address from the registry.
2. The KEP-2.37 seam above: which name a person acting through the portal has on a hub with hub identity on.
3. Direct OIDC as the default sign-in, with Dex optional: agreed in direction, not planned.
4. With every hub in a step skipped, "Promote" promotes to nobody; should it skip the step?
5. With `--portal-required-groups` set, should a hub count the SCIM groups the portal signs (`X-VelaUX-Groups`) for a
   portal-signed person, or keep counting only groups a login provider signed, and so refuse every portal-signed person?
   Today it refuses them.
6. When a person's email changes at the IdP, should a hub carry their roles to the new `portal-<hex>` user (matching
   by the portal's stable user ID as well as by email), or keep treating them as a newcomer, as it does today?

### Answered

| Question | Answer |
| --- | --- |
| Bind a key to the portal's address? | By network: the key a hub makes on joining carries `--hub-key-allowed-from`. No mTLS. |
| How long may a fan-out wait? | 15s per hub, with the cache so most pages never wait |
| Does the portal need roles of its own? | It uses VelaUX's RBAC: hubs, releases, release watches, portal trust, keys, integrations and permission sets are resources like any other. Everyone may list hubs; All Hubs pages need only a signed-in user, since each hub decides what it returns. |
| May a hub have integrations beside the portal's? | Yes: each VelaUX has its own. Through the portal, the portal signs for the account, so hubs need none for that. |
| Does Cloud Shell go through the portal? | It links out to the hub's own VelaUX |
| Should a portal and a hub on one cluster share `dex-config`? | No, by default: each install has its own Dex config Secret (Decisions). They share it only when the portal signs in through the dex addon. |

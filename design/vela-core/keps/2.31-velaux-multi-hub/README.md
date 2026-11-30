> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.31: VelaUX Across Many Hubs

**Status:** Drafting (Not ready for consumption)
**Parent:** [vNext Roadmap](../README.md)
**Repos:** velaux (Global Portal, access keys, acting as a user, releases, SCIM), catalog (`addons/velaux`: the hub's RBAC and `portal.*` to join; `addons/velaux-portal`: the portal, its RBAC and settings)
**KubeVela versions:** each hub may run any release VelaUX supports (today 1.10 to 1.12)

One Global Portal (a VelaUX in portal mode) in front of N hub VelaUXes. A user signs in once, picks a hub from the
sidebar, and works on it exactly as they would on that hub's own VelaUX. All Hubs pages read
every hub at once. The portal never holds a Kubernetes credential: each hub's VelaUX stays
the only thing that talks to its hub, and the Global Portal reaches it with a Portal Access
Key, acting as the signed-in user.

"Global Portal" is the user-facing name; the code and flags say `portal` (`--mode=portal`).
It is not a cluster in the Cluster API sense: each hub is the cluster managing its spokes,
and the Global Portal manages hubs.

| Layer | Artefact | Who runs it | Responsibility |
|---|---|---|---|
| Hub | VelaUX, as today, on a narrow role | Each hub's platform team | Talks to its own hub and spokes; owns its users, projects and roles |
| Hub access | Portal Access Key | The hub makes it on joining (or its admin does); the Global Portal keeps it in a Secret and renews it | Lets the Global Portal call the hub's API, acting as the signed-in user |
| Global Portal | VelaUX in portal mode | Platform owner | One login, hub registry, hub switcher, All Hubs pages, forwarding |
| UI | The same `velaux-ui` build | | Runs against one hub at a time, through the portal's per-hub API base |

## Motivation

Organisations running KubeVela in several regions end up with a hub per region (or per
fleet), each with its own VelaUX. Today that means one browser tab, one login and one set
of bookmarks per hub, and no page that answers "what's unhealthy anywhere right now?".

The obvious fix, one VelaUX with a client per hub, falls apart on contact with the code:
22 services and about 166 call sites hang off a single injected `kubeClient`, and the one
VelaUX would hold a strong credential for every hub in the estate. That's a big refactor
to build a single point of compromise.

The hubs already have a perfectly good API each: their own VelaUX. What's missing is a
way to sign in once, pick a hub, and read across them.

### Goals

- One sign-in for every hub, through the identity provider the organisation already uses.
- Every existing VelaUX page works against any hub, unchanged, picked from the sidebar.
- All Hubs pages that read every hub at once and survive a hub being down.
- Each hub keeps its own users, projects and roles: being an admin on one hub grants
  nothing on another.
- No Kubernetes credential leaves its hub. The portal holds service keys only.
- Hubs on different KubeVela releases sit side by side, each showing what it supports.

### Non-Goals

- Writes from All Hubs pages. They show and link; changes happen on the hub's own
  pages. The one change made across hubs is a release (below), applied on each hub as the
  user who asked, through that hub's own API.
- Syncing users, projects or roles between hubs.
- Hubs that can't be reached from the portal over HTTPS. Dial-out from hub to portal waits
  for the agent-dispatch work (KEP-2.2 to 2.4); the portal's hub client
  sits behind one interface so it can be swapped.
- Replacing a hub's own VelaUX. It still works on its own, with or without a portal.

## Shape

```
                      browser
                         │  one login (local or OIDC/Dex)
                         ▼
                ┌──────────────────┐
                │   VelaUX portal  │  hub registry: name, labels, URL, service key (Secret)
                │  hub switcher,   │  forwards /hubs/<hub>/api/v1/... to that hub
                │  All Hubs pages  │  fan-out with a per-hub timeout
                └───┬─────┬─────┬──┘
     service key +  │     │     │   acting as the signed-in user
                    ▼     ▼     ▼
              VelaUX eu  VelaUX us  VelaUX ap      each: own datastore, own users/projects,
                 │          │          │           /system_info capabilities
                 ▼          ▼          ▼
               hub eu     hub us     hub ap        VelaUX on a narrow role, impersonating
              (1.12)     (1.11)     (1.10)         the user for everything else
```

## Prerequisite: a hub VelaUX that isn't cluster-admin

A portal makes a hub's VelaUX reachable from further away, so the hub's VelaUX has to
stop being cluster-admin first. That piece stands on its own and is built:

| Change | Where |
|---|---|
| Impersonation is on by default (`EnableImpersonation`, now beta). Every request acts as the signed-in user; VelaUX acts as itself only for its own records and platform reads. | velaux |
| Platform definitions are read as VelaUX, behind VelaUX's own definition permissions, so a project member can see the catalogue without a Kubernetes role in `vela-system`. | velaux |
| Joining a cluster binds `kubevela:ux` on it, so spokes answer impersonated calls the way the hub does. | velaux |
| The addon gives VelaUX's ServiceAccount a narrow role (`kubevela:ux:server`): impersonate, read Applications, ResourceTrackers, definitions and CueX packages, write ConfigMaps in `vela-system` and its datastore namespace, the leader lease. `enableImpersonation: false` keeps today's cluster-admin binding. | catalog |

Verified with an API sweep (about 290 calls across 15 areas) and a browser walk of every
page as an admin and as a project member: VelaUX's own account was refused nothing, and
the results matched the cluster-admin baseline.

One gap remains, and it does not block this KEP: `kubevela:ux`, the group admins act as, is
still bound to `cluster-admin`, so a leaked ServiceAccount token can still reach cluster-admin
through impersonation. Narrowing it is separate work.

A pipeline run's context is read as the user too, so the role has no cluster-wide ConfigMap
`get`.

## Access keys

An access key is a credential for a machine, not a person. There are three kinds:

| Kind | `scope` | Made on | Acts as | May do |
|---|---|---|---|---|
| Portal Access Key | `portal` | a hub | whoever the Global Portal proves is signed in | whatever that user's roles on the hub allow |
| Personal Access Key | `personal` | a hub or the Global Portal | the user who made it | what its permissions name, never more than its maker's roles |
| Service Access Key | `service` | a hub or the Global Portal | a service account made there | what its permissions name, never more than the account's roles |

A Personal or Service Access Key names at least one permission set, and may carry rules of
its own beside them. A permission set is a named list of rules (resources, actions, allow or
deny) that an admin may also grant to a user, group or service account in one project or in
every project. These are built in and cannot be changed:

| Set | Where | Allows |
|---|---|---|
| `applications-read`, `projects-read`, `clusters-read`, `definitions-read`, `addons-read` | hub, Global Portal | Reading those, as a key could before sets; on the Global Portal also their All Hubs pages and the same reads on each hub |
| `definitions-write` | hub, Global Portal | Applying a global definition's spec, and staging and moving releases |
| `hubs-read`, `hubs-write`, `hubs-delete`, `hubs-join` | Global Portal only | Reading, adding and editing, removing hubs; minting join tokens |
| `health-reader`, `catalog-reader`, `schema-reader` | hub, Global Portal | For grants: application health, the project and application catalogue without specs or values, and definition and config template schemas |

Keys made before permission sets named the same permissions as `applications:read` and so
on; each reads as the set of the same name.

On the Global Portal it may also name hub labels (`env=prod`): it then reaches only hubs
carrying all of them, other hubs are not found to it, and a join token it mints registers
only a hub carrying them. A hub refuses the `hubs:*` permissions and labels, having no hubs.
Through the Global Portal a personal key reaches each hub as its maker, proved as for a
signed-in user, so each hub's own roles still decide what it sees.

A Service Access Key acts as a service account: a user for machines, made on the Users page,
with no password or email. It never signs in; local login, Dex and act-as by name all refuse
it, and it may be made whichever way people sign in. An admin grants it roles as for anyone,
and a key may only name an account made on the same VelaUX. Disabling or deleting the account
stops its keys.

Through the Global Portal, a service account reaches each hub as that hub's copy of it:

1. The portal signs a token for the account: `sub` is its name, `svc` is true, and it carries
   no email.
2. The hub finds a user of that name marked as the portal's service account, or makes one with
   no roles.
3. A hub user of that name that is not such a copy (a person, or the hub's own service
   account) is refused, never mapped. A copy holding platform roles is refused too; the hub's
   admin grants it project roles.

So the same name means the same account on every hub, and each hub's admin decides what it
may read there. A hub's own service accounts may hold any role, since no portal is involved.

| Property | Value |
|---|---|
| Format | `vsk_<id>_<secret>`: the prefix makes leaked keys easy to scan for, the id finds the record without the secret |
| At rest | SHA-256 of the secret in the datastore. The secret is shown once, on creation. (High-entropy, so no slow hash needed.) |
| Limits | Expiry (at most the configured key lifetime), allowed networks, and for personal keys permissions and hub labels. A key with no known scope is refused. |
| Lifecycle | Created and revoked by an admin. Last-used time and address recorded. Rotation keeps every limit. |
| Sent as | `Authorization: Bearer vsk_...`, the same header as a login token |
| Checked in | `authTokenCheck`, beside the JWT path: a `vsk_` prefix takes the key path, anything else the JWT path as today |

A Portal Access Key on its own acts as nobody. Every request with one must also say who it
acts for (below); a request without that is refused. That keeps a stolen key from being an
admin session on its own: it is only as strong as the users it can name.

## Token integrations

A machine whose platform already gives it a token signs in with that token, so VelaUX keeps
no secret for it: an Okta API service app (client credentials), a GitHub Actions job, a pod
with a projected Kubernetes ServiceAccount token, or any other OIDC issuer.

| Thing | Made | Holds |
|---|---|---|
| Integration | once per provider, on each VelaUX that takes its tokens | type (Okta, GitHub Actions, Kubernetes, OIDC), issuer, audience, enabled; a JWKS URL and CA where discovery cannot reach the keys |
| Service account | once per machine | roles, as above |
| Rule | per integration, one or many | claims to match, the service account it acts as, permissions, hub labels |

A request with `Authorization: Bearer <token>` from a configured issuer is handled as:

1. Pick the integration by the token's issuer; none, or one disabled, is refused.
2. Verify the signature with the issuer's published keys (by OIDC discovery, or at the
   integration's JWKS URL), then the audience and expiry. Only asymmetric signatures count, never
   `none` or a shared secret.
3. Check the integration's rules in order against the token's claims. The first match acts
   as its service account with its permissions and hub labels, exactly as a Service Access
   Key would; no match is refused.
4. Through the Global Portal, the portal then signs for the account to each hub as it does for
   a key. Hubs need no integration of their own for that.

A rule matches every claim it names, each by `equals` or `starts with`, or by glob where the
VelaUX allows globs (off by default; switching it off stops glob rules matching rather than
deleting them). A claim holding a list matches if any of it does; a number or object never
matches. The type suggests the
claims worth matching on: GitHub `repository`, `ref`, `environment`, `workflow`; Okta `cid`
(the client ID) and `scp`; Kubernetes the namespace and ServiceAccount in `sub`. A rule never
makes a service account: it names one an admin made, so nothing gets access unless an admin
wrote a rule for it. A rule acts only as the account it was saved for: delete the account and
make another of the same name, and the rule refuses until it is saved again. A token from these issuers carries no verified email, so it is never
taken for a person's sign-in.

The integrations page tests a pasted token against the rules, showing which would match and
why, without signing anything in.

### Switching keys off

Once machines use integrations, a VelaUX can switch Personal and Service Access Keys off, each
kind by itself, so no long-lived secret for a script exists at all. Switching off service keys
alone is the usual step: machines move to integrations, and people keep keys for their own
scripts.

| | Allowed (default) | Switched off |
|---|---|---|
| Making a key of that kind | as today | refused |
| Existing keys of that kind | work | refused, not deleted; switching back restores them until they expire |
| Portal Access Keys | work | work: they carry the Global Portal's calls to hubs, not a script's |
| Integrations | work | work |

It is set per VelaUX, so each hub and the Global Portal decide for themselves. The default
keeps upgrades working. The same settings name users and groups whose keys may only read,
whatever their permission sets allow, and a key never does more than the person who made it
may do at the time of each call.

### Running several replicas

A VelaUX, hub or Global Portal, runs as several replicas sharing one store, with no leader.
The few writes that must happen once take their turn through the store itself, using the one
thing every store (kubeapi, MongoDB, MySQL, Postgres) lets only one caller do at once: add a
record under a given key.

| Write | How replicas agree |
|---|---|
| SCIM's changes | A lease record, held for at most 30s; a provider's request that waits 20s without it is answered 503, and providers retry |
| Rotating a key | The successor's ID is derived from the old key's, so one rotation adds it and the rest are told the key was rotated |
| An install's first record | Replicas claim the install ID first; one claim goes in, and every replica makes the install under it |
| Joining a hub | The join token is claimed by deleting it, which one join can do |

Rate limits are not shared: each replica counts calls and sign-in tries on its own, so a
caller reaching three replicas gets up to three times the limit. Set them for one replica.

## Joining

A hub joins a Global Portal once, at its own start, with a join token:

1. A portal admin (or a key with `hubs-join`) mints a join token, `vjt_...`. It lasts an hour,
   is stored hashed, and may carry hub labels the hub must have.
2. The hub starts with `--portal-url`, the token in `VELAUX_PORTAL_JOIN_TOKEN`, its name,
   alias, URL and labels, and optionally a CA bundle the portal should check its certificate
   against (`--hub-ca-bundle`) and the networks its key may be used from
   (`--hub-key-allowed-from`).
3. The hub makes the Portal Access Key itself and sends it with the token to the portal.
4. The portal claims the token by deleting it, so only one join can use it, and reads the
   hub's `/system_info` with the key it was brought. If the hub can't be reached that way the
   token is put back and the join is refused with the reason, and the hub retries.
5. The portal answers with what the hub should trust: its issuer, audience and public key.
   The hub saves that as its portal trust and never joins again.

The portal keeps the key in a Secret and replaces it itself at `--hub-key-renew-at` (67% of
its life by default). Its health check also compares each hub's trust with what the portal
needs, and flags a hub whose trust has drifted.

## Acting as a user

A Portal Access Key on its own acts as nobody. Every request the portal sends with it also
carries `X-VelaUX-Identity`, a token saying who is signed in, and the hub handles the request
exactly as if that person had signed in to it. The identity is one of two tokens:

| Identity | When | The hub checks |
|---|---|---|
| The user's own ID token from the identity provider | The portal and the hub share an identity provider, and the hub's trust names its issuer and audience | Signature by OIDC discovery, audience, expiry, and a verified email |
| A token the portal signs | Anyone else: local users, and service accounts | Ed25519 signature against the portal's key from the join, audience the hub's key ID, at most 5 minutes old |

The portal keeps each SSO user's refresh token in a Secret so it can renew their ID token.
When an SSO sign-in has ended, the user is asked to sign in again. A password session falls
back to a portal-signed identity.

The hub then finds the user:

1. People are matched by their verified email, never by username. Someone the hub has not
   seen is made as `portal-<hash of the email>`, with no roles, so they see nothing until the
   hub's admin grants access.
2. A service account is matched by name, as the hub's copy of the portal's account (above).
3. A disabled user is refused, as a disabled user's login is.
4. The user goes on the request and through the normal RBAC filter and impersonation.
   Nothing downstream can tell a portal request from a login.

A hub may also refuse the portal's users by how they signed in (`--portal-allowed-connectors`)
or by group (`--portal-required-groups`). The portal then leaves that hub out for them.

### Groups, limits and jobs

Anything else a hub must know travels as its own signed header beside the identity:

| Header | Carries | The hub |
|---|---|---|
| `X-VelaUX-Groups` | The user's groups on the portal (from SCIM), signed by the portal for that email | Applies them once per token: platform and project roles from its group mappings |
| `X-VelaUX-Limit` | The permission sets and rules a key or token integration is held to | Holds the request to them; each set must exist on the hub |
| `X-VelaUX-Job` | A CI job's own token, beside a service-account identity whose `job` claim is its hash | Checks the job token itself if it pins that issuer, and the account must be one it allows for jobs |
| `X-VelaUX-Background` | Marks the portal's own refresh calls | Counts them in a rate-limit share of their own |

The portal strips every `X-VelaUX-*` header, `Authorization` and cookies from what the browser
sends, and each header is honoured only alongside a Portal Access Key.

### What a portal-signed identity may hold

A hub trusts the portal to say who is signed in, but not to make anyone a platform admin.
Platform roles that reach a hub on a portal-signed identity are held to the hub's portal
roles setting:

| Portal roles | Platform roles from the portal |
|---|---|
| Unset (default) | Allow nothing |
| `view` | List and read definitions, clusters, namespaces, targets, addons, addon registries and projects |
| `all` | Taken in full |

Project roles that only the portal's groups give, through the hub's group mappings, are held
the same way by a setting of their own, also none by default; at view, a role is given only if
each of its permissions only lists or views. Roles given by hand are taken in full. Roles from
a group in the user's own identity provider token are not held, since the hub checks that
token against the provider itself.

### Naming a user directly

`X-VelaUX-Act-As: <username>` names a hub user directly with no proof of who is signed in. A
hub honours it only if its trust allows names, which is off by default and switched off on
joining. The portal never sends it.

## The portal

The portal is VelaUX started in its own mode, from the same image, so it shares the UI
build, the login code and the datastore drivers.

| Part | Behaviour |
|---|---|
| Login | The portal's own, local or OIDC through Dex, issuing its own session tokens. A session token never leaves the portal; the user's identity provider token may go to a hub, as an identity. |
| Hub registry | Hubs as records in the portal's datastore (kube driver by default): name, labels (key=value, such as `region` or `env`, which the picker groups and filters by), URL, CA bundle, and a reference to a Secret holding the key. The portal picks one label key to group hubs by, `region` by default. |
| Forwarding | `/hubs/<hub>/api/v1/...` goes to that hub's `/api/v1/...` with the hub's key and the signed-in user's identity, plus groups or limits where they apply. The browser's own token, cookies and `X-VelaUX-*` headers are stripped. |
| Plugins | `/hubs/<hub>/public/plugins/...` and `/hubs/<hub>/proxy/plugins/...` are forwarded the same way, since two hubs may run different plugins. |
| What stays on the portal | `/api/v1/auth/*`, the portal's own user and hub admin, the All Hubs endpoints (`/api/v1/all/*`). |
| Health | Each hub's `/system_info` polled every 30s in the background: reachable or not, its VelaUX and KubeVela versions, its capabilities, its key's age, and whether its trust matches the portal's. |

### Hub pages

The portal serves the same `velaux-ui`. On a hub page the UI's API base becomes
`/hubs/<hub>`, so every call the page already makes lands on that hub. No page is rewritten.

A spike ran one hub behind a plain reverse proxy at `/hubs/eu`, with the UI reading the
prefix from the address (`hubBase()`) for its router base, API client and plugin loading.
Every page walked (applications, the resource graph across two clusters, projects,
clusters, addons, definitions, plugin management and two plugin pages) stayed under
`/hubs/eu` and worked:

| Finding | Where | Status |
|---|---|---|
| Every data call goes through one axios instance with a `baseURL` | `velaux-ui/src/services/BackendService.ts` | Done in the spike: the base comes from the address, not `BASE_DOMAIN` at build time |
| The client applied its base twice (per method and through axios), unseen while the base was empty or a full URL | `BackendService.ts` | Fixed in the spike |
| Plugins call the API through the same client, including `/proxy/plugins/...` | `plugins/node-dashboard` | Works unchanged |
| Plugin modules load from a fixed `/public` | `PluginService.ts` (SystemJS `baseURL`) | Done in the spike |
| Routes have no hub segment | the router | Done in the spike: `/hubs/<hub>` is the history basename |
| Plugin logos come from the server as absolute `/public/plugins/...` | `utils/icon.tsx` | Done: root paths are put under the hub (`hubPath()`) |
| Sign-in went to the hub | `api/authentication.ts`, `BackendService.ts` | Done: the sign-in page and token refresh go to whoever served the page; hub pages still ask the hub for its own login type, Dex config and the user's permissions |
| Webhook and Dex URLs are built from `window.location` | `TriggerList`, `PlatformSetting` | With the portal: they need the hub's own address, from the registry |

### UI

The hub is picked from a dropdown at the top of the sidebar, like a workspace switcher. The
hub is also in the URL (`/hubs/eu-west/applications/shop`), so a link opens the same page
for whoever follows it.

```
┌──────────────────┬─────────────────────────────┐
│ ▾ eu-west (1.12) │  Applications               │
│   ● eu-west      │  shop      healthy          │
│   ● us-east      │  billing   progressing      │
│   ○ ap-south ⚠   │                             │
│ ──────────────── │  /hubs/eu-west/applications │
│ All Hubs         │                             │
│ Applications     │                             │
│ Projects         │                             │
│ Definitions      │                             │
└──────────────────┴─────────────────────────────┘
```

- Each hub in the dropdown shows its KubeVela version, and a warning badge when it can't be
  reached. Picking a hub that's down shows "unreachable since ..." rather than a page of
  errors.
- Ordinary pages always show one hub. The picker's "All hubs" opens the All Hubs section,
  which reads every hub at once. "Fleet" is avoided: a hub already has Fleets, groups of
  clusters.
- Each hub's pages are gated on that hub's own capabilities, so a 1.10 hub hides resync and
  restart while a 1.12 hub beside it shows them.

### All Hubs pages

| Page | Read from each hub | Notes |
|---|---|---|
| Hubs | `/system_info` | The portal's home: version, capabilities, reachable or not, key age |
| Applications | the application list (health, workflow) | Hub is a column and a filter, and health chips filter to what's unhealthy now. An application is hub + namespace + name, in the portal only. |
| Projects, Clusters | the project and cluster lists | |
| Definitions, Addons | the definition and addon lists | Grouped by name; one at different versions across hubs shows how many, and each version opens its detail |
| Releases | the portal's own records | Below |

Each hub has 15s to answer and at most 25 are read at once. A hub that misses it shows as
unreachable on its row, and the page never fails as a whole. Rows link to the hub's own page.

Answers are cached per replica: fresh for 30s, served stale for up to 60s while they are read
again in the background, and kept warm for 10 minutes after anyone last asked. Failures are
remembered for 30s, so a hub that is down isn't asked on every page load. The cache is
bounded by `--all-hubs-cache-size` (512 MiB by default), least recently used first.

### Data residency

A hub bound to a region can be marked residency-bound in the hub registry. The portal still
forwards that hub's pages to it live, so its own users see it as any other hub, but it never
caches what the hub answers. All Hubs pages leave a residency-bound hub out of the merged
lists and show it as a row of its own that fetches on demand, when someone opens it, and is
not kept afterwards.

## Releases

A release takes a definition, or an addon or module at a pinned version, to hubs in order,
along the portal's release path: steps chosen by hub labels, such as `env=dev` then
`env=prod`.

1. Staging dry-runs it on every hub in the path and lists conflicts: a hub whose copy has
   drifted, another release in flight, or a hub it won't apply on. Each must be acknowledged
   before it goes on.
2. Deploying applies it to the first step's hubs, through each hub's own API as the person
   who deployed it. Promoting moves it to the next step; stopping ends it.
3. A watch can stage a release for each new tag in an OCI registry, as a service account.
   Deploying stays with people.

Hubs below KubeVela 1.12, and hubs whose version isn't known yet, are skipped and say why.
Releases are experimental. VelaUX offers them only when started with the `EnableRollouts` feature gate
(each addon's `enableRollouts`, off by default), and then an admin switches them on in the portal's
settings. A hub without the gate refuses the installs a release makes.

## SCIM

Each VelaUX serves SCIM 2.0 at `/scim/v2`, so an identity provider can make, disable and group
users before they sign in. Behind a Global Portal, the provider is pointed at the portal
instead: a hub that trusts a portal refuses to make SCIM secrets of its own, and the portal's
groups reach each hub on every request as `X-VelaUX-Groups`. Group roles a hub gives are
recorded as given by groups, so leaving a group takes them away and roles given by hand stay.

## Worked example

Aoife signs in to the portal through the company's Dex. She opens All Hubs, Applications. The
portal sends `GET /api/v1/applications` to eu, us and ap, each with that hub's `portal` key
and Aoife's ID token as her identity. Each hub checks its key and her token, finds her by
email, loads her roles from its own datastore, and impersonates her against its own cluster.
eu and us answer; ap misses the 15s timeout. She sees the eu and us rows and "ap-south: unreachable". She clicks `shop` on
eu and lands on `/hubs/eu-west/applications/shop`, eu's own app page, with eu's rules
deciding what she can do there.

Ciarán has never opened us-east. When the fan-out first acts as him there, us-east creates
him (as `portal-<hash>`, found by his email from then on) with no roles, so its row is empty
for him until us-east's admin adds him to a project.

## Security

| Risk | Mitigation |
|---|---|
| A stolen portal key | Acts only as users it names, each limited by their hub roles; revocable per hub; last-used recorded; keys live in Secrets on the portal's cluster |
| A forged identity header from a browser | Honoured only alongside a `portal` key; the portal strips every `X-VelaUX-*` header from inbound requests |
| The portal making someone a hub admin | Platform roles on a portal-signed identity are held to the hub's portal roles, none by default |
| A stolen portal key used from elsewhere | `--hub-key-allowed-from` limits it to the portal's networks; `X-Forwarded-For` counts only from `--trusted-proxies` |
| The portal holding users' refresh tokens | Kept in Secrets in the portal's datastore namespace, only for SSO users, so it can renew their ID tokens |
| A hub that wants only some of the portal's users | It refuses by sign-in connector or group, and the portal leaves it out for them |
| A portal admin naming any user | The portal is trusted to say who is signed in, as a reverse proxy doing SSO is. Its admin must be someone every hub admin trusts with that. Hub logs show every act-as. |
| Name collisions across hubs | People are matched by verified email, never by username |
| A portal session token reaching a hub | Never forwarded; hubs don't accept the portal's session tokens at all |
| A hub VelaUX holding cluster-admin | The narrow role above, on by default |
| A provider token used beyond what was meant | Only issuers an admin configured; each rule names the claims it accepts and what it may do; no rule, no access; keys can be switched off so no long-lived script secret exists |

## Alternatives

| Option | Why not (for now) |
|---|---|
| One VelaUX, a client per hub | About 166 call sites on one injected client across 22 services; and one VelaUX holding a strong credential for every hub |
| Hubs dial out to a central VelaUX | Needs an agent on every hub; revisit with agent-dispatch. The portal's hub client is an interface so this can slot in. |
| Portal forwards the user's own hub token | The user would need a session per hub, which is the problem being solved |
| Users synced from the portal to every hub | Couples hubs together and makes access implicit; auto-creating with no roles keeps it explicit |

## Milestones

All built, on local branches (velaux `feat/velaux-portal`, catalog `feat/velaux-narrow-role`):

| # | What |
|---|---|
| 1 | Narrow hub role, impersonation on by default |
| 2 | Access keys: model, admin API and page, `authTokenCheck` path; permission sets |
| 3 | Acting as a user: identity tokens, matching by email, groups, limits, the portal roles ceiling |
| 4 | Runtime API base and hub-aware plugin loading in `velaux-ui` |
| 5 | Portal mode: registry, login, forwarding, health, joining and key renewal |
| 6 | Sidebar hub switcher, per-hub capabilities |
| 7 | All Hubs pages, cached |
| 8 | Token integrations and CI jobs through the portal |
| 9 | SCIM on hubs and through the portal |
| 10 | Releases (experimental) |

## Open Questions

1. Webhook and Dex URLs on hub pages are still built from the browser's address; they need
   the hub's own address from the registry.
2. May a hub configure its own integrations beside the Global Portal's, or should the portal
   be the one place? The proposal allows both, as keys do.

### Answered

| Question | Answer |
|---|---|
| Should a key be bound to the portal's address? | By network: the key a hub makes on joining carries `--hub-key-allowed-from` CIDRs. No mTLS. |
| How long may a fan-out wait? | 15s per hub, with the cache above so most pages never wait. |
| Does the portal need its own roles? | It uses VelaUX's own RBAC: hubs, releases, release watches, portal trust, keys, integrations and permission sets are resources like any other, held by admins by default. Everyone may list hubs, and All Hubs pages need only a signed-in user, since each hub decides what it returns. |
| What of hubs bound to a region's data? | A hub can be marked residency-bound: forwarded live, never cached, and fetched only on demand on All Hubs pages. See Data residency. |
| Does Cloud Shell go through the portal? | It links out: on a hub page it offers to open the same page on the hub's own VelaUX, where the terminal runs. |

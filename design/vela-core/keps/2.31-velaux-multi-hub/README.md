> ⚠️ **Early concept draft.** This KEP is an early-stage exploration. It is **incomplete and may be inaccurate**, its direction is unsettled, and it should not be relied upon for implementation or as a description of committed behaviour. Expect substantial change.

# KEP-2.31: VelaUX Across Many Hubs

**Status:** Drafting (Not ready for consumption)
**Parent:** [vNext Roadmap](../README.md)
**Repos:** velaux (Global Portal, access keys, acting as a user), catalog (`addons/velaux` RBAC)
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
| Hub access | Portal Access Key | Hub admin creates (or the hub, on joining), Global Portal stores | Lets the Global Portal call the hub's API, acting as the signed-in user |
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
  pages. (Revisit once read-only has been used in anger.)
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

Two gaps remain, and neither blocks this KEP:

- `kubevela:ux`, the group admins act as, is still bound to `cluster-admin`, so a leaked
  ServiceAccount token can still reach cluster-admin through impersonation. Narrowing it is
  separate work.
- The workflow library reads a run's context with `context.Background()`, losing the user,
  so the role keeps a cluster-wide ConfigMap `get`. Fixing that upstream drops the rule.

## Access keys

An access key is a credential for a machine, not a person. There are three kinds:

| Kind | `scope` | Made on | Acts as | May do |
|---|---|---|---|---|
| Portal Access Key | `portal` | a hub | whoever the Global Portal proves is signed in | whatever that user's roles on the hub allow |
| Personal Access Key | `personal` | a hub or the Global Portal | the user who made it | what its permissions name, never more than its maker's roles |
| Service Access Key | `service` | a hub or the Global Portal | a service account made there | what its permissions name, never more than the account's roles |

A Personal or Service Access Key names at least one permission:

| Permission | Where | Allows |
|---|---|---|
| `applications:read` | hub, Global Portal | `GET /api/v1/applications/**`; on the Global Portal also `GET /api/v1/all/applications` and `GET /hubs/<hub>/api/v1/applications/**` |
| `hubs:join` | Global Portal | minting join tokens |
| `hubs:read` | Global Portal | listing and reading hubs |
| `hubs:write` | Global Portal | adding and editing hubs |
| `hubs:delete` | Global Portal | removing hubs |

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

## Acting as a user

A Portal Access Key may send `X-VelaUX-Act-As: <username>`. The hub then handles the
request exactly as if that user had signed in to it:

1. Check the key: known, not revoked or expired, `portal` scope.
2. Look up the user in the hub's own datastore.
   - Missing: create it, with no roles. The user sees nothing on this hub until its admin
     grants access, so access stays explicit per hub.
   - Disabled: refuse, as a disabled user's login is refused.
3. Put the user on the request, then carry on through the normal RBAC filter and
   impersonation. Nothing downstream can tell a portal request from a login.

The header is ignored on any request without a `portal` key, so a browser can't use it.
Every act-as request is logged on the hub with the key id and the user.

**Usernames must mean the same person on every hub.** The simplest way, and the one the
docs will recommend, is pointing the portal and every hub at the same identity provider.
Local users on hubs work too, but then "aoife" on eu and "aoife" on us had better be the
same Aoife.

## The portal

The portal is VelaUX started in its own mode, from the same image, so it shares the UI
build, the login code and the datastore drivers.

| Part | Behaviour |
|---|---|
| Login | The portal's own, local or OIDC through Dex, issuing its own tokens. A portal token is never sent to a hub. |
| Hub registry | Hubs as records in the portal's datastore (kube driver by default): name, labels (key=value, such as `region` or `env`, which the picker groups and filters by), URL, CA bundle, and a reference to a Secret holding the key. The portal picks one label key to group hubs by, `region` by default. |
| Forwarding | `/hubs/<hub>/api/v1/...` goes to that hub's `/api/v1/...` with the hub's key and `X-VelaUX-Act-As` set to the signed-in user. The user's own token is stripped. |
| Plugins | `/hubs/<hub>/public/plugins/...` and `/hubs/<hub>/proxy/plugins/...` are forwarded the same way, since two hubs may run different plugins. |
| What stays on the portal | `/api/v1/auth/*`, the portal's own user and hub admin, the All Hubs endpoints (`/api/v1/all/*`). |
| Health | Each hub's `/system_info` polled in the background: reachable or not, its VelaUX and KubeVela versions, its capabilities. |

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
| Hubs | `/system_info` | Version, capabilities, reachable or not, key age |
| Applications | the application list (health, workflow) | Hub is a column and a filter. An application is hub + namespace + name, in the portal only. |
| Unhealthy now | the same, filtered | The page someone on call opens first |
| Definitions drift | the definition list | The same definition at different versions across hubs |

Each fan-out has a per-hub timeout. A hub that misses it shows as unreachable on its row,
and the page never fails as a whole. Rows link to the hub's own page.

## Worked example

Aoife signs in to the portal through the company's Dex. She opens All Hubs, Applications. The
portal sends `GET /api/v1/applications` to eu, us and ap, each with that hub's `portal` key
and `X-VelaUX-Act-As: aoife`. Each hub checks its key, loads Aoife's roles from its own
datastore, and impersonates her against its own cluster. eu and us answer; ap misses the
3s timeout. She sees the eu and us rows and "ap-south: unreachable". She clicks `shop` on
eu and lands on `/hubs/eu-west/applications/shop`, eu's own app page, with eu's rules
deciding what she can do there.

Ciarán has never opened us-east. When the fan-out first acts as him there, us-east creates
him with no roles, so its row is empty for him until us-east's admin adds him to a project.

## Security

| Risk | Mitigation |
|---|---|
| A stolen portal key | Acts only as users it names, each limited by their hub roles; revocable per hub; last-used recorded; keys live in Secrets on the portal's cluster |
| The act-as header from a browser | Honoured only alongside a `portal` key; stripped by the portal from inbound requests |
| A portal admin naming any user | The portal is trusted to say who is signed in, as a reverse proxy doing SSO is. Its admin must be someone every hub admin trusts with that. Hub logs show every act-as. |
| Name collisions across hubs | One identity provider for the portal and every hub (recommended in the docs) |
| A portal token reaching a hub | Never forwarded; hubs don't accept the portal's tokens at all |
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

| # | What | Depends on |
|---|---|---|
| 1 | Narrow hub role, impersonation on by default | done, local branches |
| 2 | Service keys: model, admin API and page, `authTokenCheck` path | the disabled-user login fix (same auth code) |
| 3 | Acting as a user, with auto-create and the disabled check | 2 |
| 4 | Runtime API base and hub-aware plugin loading in `velaux-ui`, proven against one hub through a plain reverse proxy | done; hub addresses for webhooks and Dex move to 5 |
| 5 | Portal mode: registry, login, forwarding, health | 2, 3, 4 |
| 6 | Sidebar hub switcher, per-hub capabilities | 5, VelaUX's KubeVela compatibility work |
| 7 | All Hubs pages | 5 |

## Open Questions

1. Should a key be bound to the portal's address (mTLS, or an allow-list on the hub), or is
   the key enough?
2. How long may a fan-out wait? 3s per hub is a guess.
3. Does the portal need its own roles (who may see All Hubs, who may add hubs), or is "portal
   admin" and "everyone else" enough to start?
4. Cloud Shell opens a terminal on the hub. Does it go through the portal, or link out to
   the hub's own VelaUX?
5. May a hub configure its own integrations beside the Global Portal's, or should the portal
   be the one place? The proposal allows both, as keys do.

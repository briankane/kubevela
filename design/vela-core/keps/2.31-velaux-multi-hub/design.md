# KEP-2.31 design: VelaUX across many hubs, as built

This page holds what a rebuild needs beyond the [README](README.md): the flows, the code that
carries the design, and the rules that are easy to get wrong. It describes velaux at
`764a4728` (kubevela/velaux#1031). Models, endpoints, flags, headers, Secrets, numbers and
error codes are in [reference.md](reference.md); this page names them only where a flow turns
on them.

Each area below has four parts:

- **Flow**: numbered steps, from what wakes it to what it writes, with what happens on
  failure, on restart and in a race.
- **Diagram**: where a flow has more than three parties or branches. One claim per diagram.
- **Code**: excerpts at `764a4728`, trimmed with `...` where lines carry nothing of the design.
- **Rules**: each a present-tense statement, then why the obvious approach fails.

Where the code and the intended design differ, the code is described and the difference is
marked **Known gap:**.

Contents:

1. [Narrow hub role and impersonation](#1-narrow-hub-role-and-impersonation)
2. [Access keys](#2-access-keys)
3. [Permission sets and grants](#3-permission-sets-and-grants)
4. [Token integrations](#4-token-integrations)
5. [Acting as a user](#5-acting-as-a-user)
6. [Joining and key renewal](#6-joining-and-key-renewal)
7. [Portal forwarding and health](#7-portal-forwarding-and-health)
8. [All Hubs fan-out and cache](#8-all-hubs-fan-out-and-cache)
9. [Releases and release watches](#9-releases-and-release-watches)
10. [SCIM](#10-scim)
11. [Running several replicas](#11-running-several-replicas)
12. [Sign-in](#12-sign-in)

---

## 1. Narrow hub role and impersonation

### Flow

1. The `EnableImpersonation` gate is beta and on by default (`pkg/features/server.go`). A
   portal forces it off at start (`server.go`), since a portal talks to no KubeVela.
2. Every request passes the auth filter, which puts the caller's name on the context
   (`apis.CtxKeyUser`). The RBAC filter (`RBACService.CheckPerm`) then loads the user from
   the store and records name, roles and project on the request
   (`SetUsernameAndProjectInRequestContext`), so every client built from the raw kubeconfig
   impersonates that user too.
3. Each Kubernetes call goes through `ContextWithUserInfo`, which picks who the call is made as:

   | Call | Kubernetes user | Groups |
   |---|---|---|
   | VelaUX's own work, no user on the context | VelaUX's ServiceAccount | its own |
   | A grant or namespace VelaUX writes for an action it has already authorised (`AsVelaUXAdmin`) | `kubevela:ux:server` | `kubevela:ux:admin` |
   | The same, on an old install where only `kubevela:ux` is bound (`AsUXDefaultGroup`) | `kubevela:ux:server` | `kubevela:ux` |
   | A platform admin outside a project, or in one with `EnableAdminImpersonation` on | the user | `kubevela:ux:admin` |
   | Anyone in a project | the user | `kubevela:project:<project>`, the KubeVela client group |
   | A non-admin outside a project | the user | `kubevela:ux:reader`, plus `kubevela:ux:role:<role>` per platform role |

4. At start, and on each cluster join, `grantUXOnEveryCluster` writes, as
   `kubevela:ux:admin`, on the hub and each joined cluster: ClusterRoleBinding
   `kubevela:ux:admin` to `cluster-admin`, ClusterRole `kubevela:ux:reader` (read
   Applications, ResourceTrackers, definitions, Configs, ConfigTemplates, CueX packages and the
   addon registry ConfigMap; never Secrets) and its binding. If the hub refuses with Forbidden
   it tries once more in `kubevela:ux`, so an install that bound only that group needs nothing
   by hand. A cluster that can't be reached is left for its next join or start. A refusal on
   the hub itself fails the start with the fix in the message.
5. Migration `2026-11-30-writing-role-groups` runs once: each platform role that writes to the
   cluster gets ClusterRoleBinding `kubevela:ux:role:<role>` to `cluster-admin`, which is what
   its members held through `kubevela:ux` before the split. Every later start warns, in the
   log, for each writing role whose group is bound to nothing.
6. The velaux chart ships the narrow role, when not in portal mode (`charts/velaux/templates/rbac-hub.yaml`):
   ClusterRole `kubevela:ux:server` (impersonate users, groups and service accounts; get
   namespaces; read Applications, ApplicationRevisions, ResourceTrackers, the five definition
   kinds and DefinitionRevisions, CueX packages; the cluster-gateway proxy) and Role
   `kubevela:ux:server` in `vela-system` (ConfigMaps, read Workflows and Deployments, the
   `apiserver-lock` Lease, the TLS and local-join Secrets by name). With the kubeapi store a
   `kubevela:ux:store` Role covers ConfigMaps in the datastore namespace. It also keeps the
   legacy `clustergateway:kubevela:ux` binding (`kubevela:ux` to `cluster-admin`) for older
   VelaUX. `enableImpersonation: false` binds the ServiceAccount to `cluster-admin` instead
   (`kubevela:ux:server-admin`). The catalog's `addons/velaux` carries the same rules. The full
   rules are in [reference.md](reference.md).
7. Platform definitions are read as VelaUX and written as the user (`definitionPlace` holds a
   `read` and a `write` client), behind VelaUX's own definition permissions.
8. A pipeline run's context ConfigMap is read with VelaUX's client as the request's user. The
   application workflow sync has no caller, so it reads the context as VelaUX's admin.
9. A portal runs with impersonation off and writes no KubeVela grants. Its Role
   `kubevela:ux:portal` in `vela-system` reads ConfigMaps and gets or updates only the named
   Secrets, the branding ConfigMap and the release-watch Lease; the chart creates those
   objects empty (`portal-made.yaml`).

### Code

`pkg/server/utils/auth.go` at 764a4728:

```go
func ContextWithUserInfo(ctx context.Context) context.Context {
	if !features.APIServerFeatureGate.Enabled(features.APIServerEnableImpersonation) {
		return ctx
	}
	if old, _ := ctx.Value(asUXDefaultGroupKey).(bool); old {
		return request.WithUser(ctx, &user.DefaultInfo{Name: UXServerUser, Groups: []string{UXDefaultGroup}})
	}
	if admin, _ := ctx.Value(asVelaUXAdminKey).(bool); admin {
		return request.WithUser(ctx, &user.DefaultInfo{Name: UXServerUser, Groups: []string{UXAdminGroup}})
	}
	username, ok := UsernameFrom(ctx)
	if !ok || username == "" {
		return request.WithUser(ctx, nil)
	}
	userInfo := &user.DefaultInfo{Name: username}
	roles, _ := UserRoleFrom(ctx)
	admin := false
	for _, role := range roles {
		admin = admin || role == model.RoleAdmin
	}
	project, _ := ProjectFrom(ctx)
	switch {
	case admin && (project == "" || features.APIServerFeatureGate.Enabled(features.APIServerEnableAdminImpersonation)):
		userInfo.Groups = []string{UXAdminGroup}
	case project != "":
		userInfo.Groups = []string{KubeVelaProjectGroupPrefix + project, auth.KubeVelaClientGroup}
	default:
		userInfo.Groups = []string{UXReaderGroup}
		for _, role := range roles {
			userInfo.Groups = append(userInfo.Groups, UXRoleGroupPrefix+role)
		}
	}
	return request.WithUser(ctx, userInfo)
}
```

`pkg/server/domain/service/cluster_ux.go` at 764a4728:

```go
func grantUXOnCluster(ctx context.Context, cli client.Client, cluster string) error {
	ctx = multicluster.ContextWithClusterName(ctx, cluster)
	reader := &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: utils.UXReaderGroup}}
	... // create or update kubevela:ux:reader with uxReaderRules
	if err := bindGroup(ctx, cli, utils.UXAdminGroup, "cluster-admin"); err != nil {
		return err
	}
	return bindGroup(ctx, cli, utils.UXReaderGroup, utils.UXReaderGroup)
}

func (c *clusterServiceImpl) grantUXOnEveryCluster(ctx context.Context) error {
	err := grantUXOnCluster(utils.AsVelaUXAdmin(ctx), c.K8sClient, multicluster.ClusterLocalName)
	if kerrors.IsForbidden(err) {
		err = grantUXOnCluster(utils.AsUXDefaultGroup(ctx), c.K8sClient, multicluster.ClusterLocalName)
	}
	if err != nil {
		return fmt.Errorf("VelaUX could not give its groups their rights on this cluster: bind the group %s to cluster-admin, "+
			"or start VelaUX with --feature-gates=EnableImpersonation=false: %w", utils.UXAdminGroup, err)
	}
	... // then each joined cluster, skipping those that can't be reached
}
```

`pkg/server/domain/service/role_groups.go` at 764a4728:

```go
var clusterResources = []string{"*", "cluster", resourceAddon, "addonRegistry", resourceConfig, resourceDefinition, "sharedWorkflow", "defkit", "package"}

func writesToCluster(perm *model.Permission) bool {
	if perm.Effect == permissionDeny {
		return false
	}
	writes := slices.ContainsFunc(perm.Actions, func(a string) bool {
		return a != actionDetail && a != actionList && a != actionProperties
	})
	return writes && slices.ContainsFunc(perm.Resources, func(r string) bool {
		return slices.Contains(clusterResources, strings.SplitN(r, ":", 2)[0])
	})
}

func migrateWritingRoleGroups(ctx context.Context, p *rbacServiceImpl) error {
	if p.Portal {
		return nil
	}
	missing, err := p.writingRolesWithoutTheirGroup(ctx)
	...
	for _, role := range missing {
		if err := bindGroup(utils.AsVelaUXAdmin(ctx), p.KubeClient, utils.UXRoleGroupPrefix+role, "cluster-admin"); err != nil {
			return err
		}
	}
	return nil
}
```

`writingRolesWithoutTheirGroup` lists the platform roles with a writing permission
(`writesToCluster`) for which the hub has no ClusterRoleBinding named
`kubevela:ux:role:<role>`. `bindGroup(group, role)` creates or updates the ClusterRoleBinding
named after the group, binding that group to ClusterRole `role`.

### Rules

1. Impersonation happens only when the request context carries a user; kubevela's
   `auth.NewImpersonatingRoundTripper` checks `request.UserFrom`, so a call with no user runs as
   the ServiceAccount whatever the gate says. The RBAC filter puts the user on every request
   context, and VelaUX's own reads use an explicit server client (`NewServerClient`).
2. Platform definitions are read as VelaUX and written as the user; impersonating every read
   breaks the application page for project members, who hold no role in `vela-system`.
3. A VelaQL query with no project reads as the admin who asked; stripping the user makes the
   resource tree's leaf reads run as the ServiceAccount and be refused.
4. kubevela/pkg's `singleton.KubeClient` stays as it is; setting it to VelaUX's client never
   reaches the workflow context read and breaks deleting a deployed application.
5. A run's context is read with VelaUX's own client; the workflow library's `LoadContext` reads
   with `context.Background()`, so the user is lost and the ServiceAccount would need a
   cluster-wide ConfigMap `get`.
6. Pipeline runs are listed and read as the caller in the pipeline's project; listing with
   `context.Background()` runs as the ServiceAccount.
7. `kubevela:ux` is split into `kubevela:ux:admin`, `kubevela:ux:reader` and a group per
   platform role; one group bound to `cluster-admin` hands it to every non-admin call made
   outside a project.
8. The upgrade binds each existing writing role's group once, and only warns afterwards; a
   warning alone breaks every custom writing role on upgrade. "Writing" is any action other
   than `detail`, `list` and `properties` on `*`, cluster, addon, addonRegistry, config,
   definition, sharedWorkflow, defkit or package.
9. The ServiceAccount's `impersonate` right covers every user and group; RBAC matches exact
   names and project groups are made at run time, so it can't be narrowed by prefix. A leaked
   ServiceAccount token can still impersonate `kubevela:ux:admin` or `system:masters`: the
   narrow role fixes the default path, not a compromised VelaUX.
10. A name-taken check runs as VelaUX and returns the real error; run as the user, a 403 reads
    as "the name exists".
11. VelaUX writes to the cluster at start even with impersonation off: ClusterRoles
    `kubevela:writer`, `kubevela:writer:application`, `kubevela:writer:binding`, the report
    ConfigMaps, the group mappings ConfigMap, the Dex config Secret and the signing Secret. An install on a borrowed
    cluster has to allow those.
12. The KubeVela version is read from the controller's Deployment in `vela-system`, which needs
    `list` on Deployments there; without it the version reads empty and the 1.12 release gate
    skips every hub.
13. A hub with impersonation on needs `kubevela:ux:admin` bound; without the chart's or addon's
    narrow role every call is refused. **Known gap:** VelaUX fails only when
    `grantUXOnEveryCluster` is refused, not on a binding removed later, and no start-up check
    names a missing binding.
14. A portal runs with impersonation off and writes no KubeVela grants; with impersonation on it
    impersonates `system:anonymous` and holds no impersonate right, so it can't start.
15. Project membership, not a platform role, decides what the application list shows; a
    platform-admin service account reads nothing until it is a member of a project.

---

## 2. Access keys

### Flow

1. `authTokenCheck` runs `authenticate`, then `callAllowed`. `authenticate` reads
   `Authorization: Bearer <token>` (view pages may also use `?token=` or the
   `velaux_view_token` cookie) and sends the token down exactly one path:

   ```mermaid
   flowchart TD
     T[Bearer token] --> A{prefix vsk_?}
     A -- yes --> K[serviceKeyCheck]
     A -- no --> B{prefix vsc_?}
     B -- yes --> R[refused 32006: SCIM secrets are for /scim/v2 only]
     B -- no --> C{three-part JWT whose unverified iss is not vela-issuer?}
     C -- yes --> P[providerTokenCheck: token integrations, section 4]
     C -- no --> S[VelaUX session JWT, as before]
   ```

2. `VerifyServiceKey` parses `vsk_<id>_<secret>`, gets the record by ID, compares the ID
   exactly (the store finds records case-blind), compares `sha256(secret)` in constant time,
   refuses an unknown scope, refuses a kind that is switched off, checks the holder, checks the
   caller's address against `AllowedFrom`, checks expiry, then records last use. Every refusal
   is 401 26001 except the switch-off and disabled-holder codes. The caller's address is the
   socket address, or `X-Forwarded-For` only from `--trusted-proxies`.
3. The holder is the creator for a personal key and the account for a service key. It must
   exist, not be disabled (14012), not be newer than the key, and for a service key be a
   service account made here (`Service && !FromPortal`).
4. The scope decides who the call acts as. A personal key acts as its creator and a service
   key as its account, both through `limitedKeyCheck`, which puts the key's sets and rules
   (`WithKeyLimit`), hub labels and creator on the context. A portal key goes on to
   identity (section 5); with no identity it reaches only the four key-only routes:
   `GET /api/v1/system_info`, `GET /api/v1/service_keys/self`,
   `POST /api/v1/service_keys/self/rotate` and `GET /api/v1/service_keys/self/trust`.
5. **Create.** `serviceKey:create` makes a key; a portal key also needs `portalTrust:update`.
   `keyLimits` refuses a portal key carrying sets, rules or labels, and refuses a personal or
   service key with no sets and no rules, labels on a hub, an unknown set, or a hub-management
   set (`hubs-*`) on a hub (all 26015). Zero `expiresAt` takes the full
   `--service-key-lifetime`; more than that plus a minute is refused (26006). A bare IP in
   `allowedFrom` becomes `/32` or `/128`. The secret is 32 random bytes in hex, shown once.
6. **Ceiling.** Every permission check on a call with a key runs `allows`: the acting user's
   roles allow it, then the creator, as they stand now, allows it (`creatorAllows`), then one of
   the key's sets or its own rules, each taken alone in every project, allows it
   (`withinKeySets`). A pass marks the limit (`limit.Pass()`).
7. A container filter, `KeyReachesOnlyChecked`, wraps every handler: a call with a limit that no
   check has passed is refused with 403 26016. Lists that filter by project in the handler (the
   application list, enabled addons) carry a route filter, `KeyMayList`, which passes the limit
   when one of the key's sets allows `list` on that resource in the project the query names, or
   in every project, and answers 26016 otherwise. All Hubs routes carry `enabledUser`, which
   refuses a caller who no longer exists (401) or is disabled (14012) and passes the limit, since
   each hub holds the call to the key's sets itself.
8. **Rotation.** `POST /api/v1/service_keys/self/rotate`, made with the key itself, adds a
   successor whose ID is `hex(sha256("rotated:"+id)[:8])`. It keeps every limit and the old
   key's original life capped at the current lifetime. The old key gets `RotatedTo` and ends an
   hour later. A second rotation hits the existing successor ID and is refused with 409 26007,
   on this replica or any other.
9. **Keys off.** `vela_machine_access` holds `personalKeysOff` and `serviceKeysOff`, set through
   `PUT /api/v1/token_integrations/machine_access`. A switched-off kind can't be made, rotated or
   used; its keys are kept and work again when switched back, until they expire. Portal keys and
   integrations are never switched off.
10. **Read-only keys.** The same record names users and groups whose keys may only read. It is
    judged per call against the key's creator (`keysReadOnly`): the creator's name is in
    `ReadOnlyUsers`, or one of the creator's `Groups` (sign-in groups and SCIM groups together)
    is in `ReadOnlyGroups`, both matched exactly. Then an action outside `list`, `detail`,
    `health`, `status`, `resources`, `schema` and `spec` is refused. `properties` is not a read.
11. **Last use.** `recordUse` writes `vela_last_use` (`servicekey-<id>`), at most once a minute
    for the same address, at once for a new address. Revoking the key deletes it.
12. **Rate limits.** `callAllowed` counts once per request, after `authenticate`. Each count is
    a token bucket keyed as below:

    | Caller | Bucket key | Rate |
    |---|---|---|
    | Portal key with `X-VelaUX-Background: true` | `background\x00<keyID>` | the server's (`allowed`) |
    | Any other call with a key | `user\x00<user>\x00<keyID>` | the user's own, else the server's (`allowedFor`) |
    | A session or provider token | `user\x00<user>` | the user's own, else the server's (`allowedFor`) |
    | `POST /api/v1/auth/login` with a name | `<name>\x00<address>`, then `<address>` | the sign-in rates (`signInAllowed`) |
    | `POST /api/v1/auth/login` with no name (a Dex code) | `<address>` | the per-address sign-in rate |

    `allowed` takes one token from the bucket at the server's rate. `allowedFor` does the same at
    the user's own `callLimit` where one is set on the Users API (re-read every 30s per replica);
    `perSecond: 0` there is no limit. The background share always runs at the server's rate,
    whatever the user's own limit. Every sign-in try counts, before the password is checked, and
    a success resets nothing; a try refused for its name costs the address bucket nothing. A
    refusal is 429 29001 with `Retry-After` in whole seconds. Limits are per replica. Numbers are
    in [reference.md](reference.md).

### Code

`pkg/server/interfaces/api/authentication.go` at 764a4728:

```go
func authTokenCheck(req *http.Request, res http.ResponseWriter) bool {
	return authenticate(req, res) && callAllowed(req, res)
}

func authenticate(req *http.Request, res http.ResponseWriter) bool {
	...
	if strings.HasPrefix(tokenValue, service.ServiceKeyPrefix) {
		return serviceKeyCheck(req, res, tokenValue)
	}
	if strings.HasPrefix(tokenValue, service.ScimSecretPrefix) {
		bcode.ReturnHTTPError(req, res, bcode.ErrScimSecretElsewhere)
		return false
	}
	if service.ProviderToken(tokenValue) {
		return providerTokenCheck(req, res, tokenValue)
	}
	... // VelaUX session JWT
}

func callAllowed(req *http.Request, res http.ResponseWriter) bool {
	if req.Context().Value(counted{}) != nil {
		return true
	}
	user, _ := req.Context().Value(&apis.CtxKeyUser).(string)
	id, _ := req.Context().Value(&apis.CtxKeyServiceKey).(string)
	var ok bool
	switch {
	case service.InBackground(req.Context()):
		ok = allowed(req, res, callLimits, "background\x00"+id)
	case id != "":
		ok = allowedFor(req, res, user, "user\x00"+user+"\x00"+id)
	default:
		ok = allowedFor(req, res, user, "user\x00"+user)
	}
	...
	*req = *req.WithContext(context.WithValue(req.Context(), counted{}, true))
	return true
}
```

`pkg/server/domain/service/service_key.go` at 764a4728:

```go
func (s *serviceKeyServiceImpl) VerifyServiceKey(ctx context.Context, token, from string) (*model.ServiceKey, error) {
	id, secret, ok := strings.Cut(strings.TrimPrefix(token, ServiceKeyPrefix), "_")
	if !strings.HasPrefix(token, ServiceKeyPrefix) || !ok || id == "" || secret == "" {
		return nil, bcode.ErrServiceKeyInvalid
	}
	key := &model.ServiceKey{ID: id}
	if err := s.Store.Get(ctx, key); err != nil { ... }
	// The datastore finds records case-blind; an id is exact.
	if key.ID != id {
		return nil, bcode.ErrServiceKeyInvalid
	}
	if subtle.ConstantTimeCompare([]byte(hashSecret(secret)), []byte(key.Hash)) != 1 {
		return nil, bcode.ErrServiceKeyInvalid
	}
	if !knownScope(key.Scope) {
		return nil, bcode.ErrServiceKeyInvalid
	}
	if err := s.checkKeysOn(ctx, key.Scope); err != nil {
		return nil, err
	}
	if err := s.checkHolder(ctx, key); err != nil {
		return nil, err
	}
	if !allowsFrom(key.AllowedFrom, from) {
		return nil, bcode.ErrServiceKeyInvalid
	}
	now := time.Now()
	if !key.ExpiresAt.IsZero() && now.After(key.ExpiresAt) {
		return nil, bcode.ErrServiceKeyInvalid
	}
	recordUse(ctx, s.Store, model.LastUseServiceKey, key.ID, from, serviceKeyUseInterval)
	return key, nil
}

func (s *serviceKeyServiceImpl) RotateServiceKey(ctx context.Context, id string) (*apisv1.CreateServiceKeyResponse, error) {
	... // load old; refuse if old.RotatedTo != "", if the kind is off, or if the holder fails
	created, err := s.addKeyAs(ctx, successorID(old.ID), &model.ServiceKey{
		Name: old.Name, Scope: old.Scope, Creator: old.Creator, Account: old.Account,
		ExpiresAt: time.Now().Add(s.successorLifetime(old)), AllowedFrom: old.AllowedFrom,
		Permissions: old.Permissions, Rules: old.Rules, HubLabels: old.HubLabels,
	})
	if errors.Is(err, datastore.ErrRecordExist) {
		return nil, bcode.ErrServiceKeyRotated
	}
	...
	old.RotatedTo = created.ID
	if end := time.Now().Add(serviceKeyRotationOverlap); old.ExpiresAt.IsZero() || old.ExpiresAt.After(end) {
		old.ExpiresAt = end
	}
	...
}
```

Called above, in `service_key.go`:

- `hashSecret`: hex sha256 of the secret.
- `knownScope`: the scope is `personal`, `service` or `portal`.
- `checkKeysOn`: refuses a personal key while personal keys are off (403 26026) and a service
  key while service keys are off (403 26022); a portal key always passes.
- `checkHolder`: the holder (creator of a personal key, account of a service key) exists, is not
  disabled (14012), was made no later than the key and, for a service key, is a service account
  made here (`Service && !FromPortal`); each other failure is 401 26001 with the reason logged. A
  portal key has no holder and passes.
- `allowsFrom`: no `AllowedFrom` lets every address in; otherwise the caller's address must
  parse as an IP and fall in one of the CIDRs. Go's `IPNet.Contains` matches an IPv4-mapped IPv6
  address against an IPv4 network.
- `recordUse`: writes `vela_last_use` for the key unless this replica wrote the same address
  within the interval (a minute) or the stored record already says so; a lost add to another
  replica is taken as done.
- `successorID`: `hex(sha256("rotated:"+id)[:8])`.
- `addKeyAs`: adds the key under that ID with a new 32-byte hex secret; the store refuses an ID
  already taken.
- `successorLifetime`: the old key's own life (`ExpiresAt - CreateTime`) when that is known and
  shorter than `--service-key-lifetime`, else the full lifetime.

`pkg/server/domain/service/rbac.go` at 764a4728:

```go
func (p *rbacServiceImpl) allows(ctx context.Context, ra *RequestResourceAction, permissions []*model.Permission, user *model.User, projectName string) (bool, []string, error) {
	allowed, roles, err := p.allowsUser(ctx, ra, permissions, user, projectName)
	if err == nil && allowed {
		allowed, err = p.creatorAllows(ctx, ra, projectName)
	}
	limit := KeyLimitFrom(ctx)
	if err != nil || !allowed || limit == nil {
		return allowed, roles, err
	}
	within, err := withinKeySets(ctx, p.Store, limit, ra)
	if err != nil || !within {
		return false, nil, err
	}
	limit.Pass()
	return true, roles, nil
}

func (p *rbacServiceImpl) creatorAllows(ctx context.Context, ra *RequestResourceAction, projectName string) (bool, error) {
	name := KeyCreatorFrom(ctx)
	if name == "" {
		return true, nil
	}
	creator := &model.User{Name: name}
	... // gone or disabled: false
	if !apiserverutils.SliceIncludeSlice(readActions, ra.actions) {
		readOnly, err := keysReadOnly(ctx, p.Store, creator)
		if err != nil || readOnly {
			return false, err
		}
	}
	if user, _ := apiserverutils.UsernameFrom(ctx); user == name {
		return true, nil
	}
	permissions, err := p.GetUserPermissions(ctx, creator, projectName, true)
	...
	return ra.Match(permissions), nil
}
```

`allowsUser` is whether the acting user's permissions allow the call, held to any portal ceiling
(section 5, step 7). `GetUserPermissions(ctx, user, project, withPlatform)` is the permissions of
the user's roles in `project`, plus their platform roles' when `withPlatform` is true; the creator
is judged with both. `keysReadOnly` is step 10's check. `readActions` is the seven read actions
of step 10.

`pkg/server/interfaces/api/key_gate.go` at 764a4728:

```go
func KeyReachesOnlyChecked(req *restful.Request, res *restful.Response, chain *restful.FilterChain) {
	target := chain.Target
	chain.Target = func(req *restful.Request, res *restful.Response) {
		if limit := service.KeyLimitFrom(req.Request.Context()); limit != nil && !limit.Passed() {
			bcode.ReturnError(req, res, bcode.ErrServiceKeyAction)
			return
		}
		target(req, res)
	}
	chain.ProcessFilter(req, res)
}
```

### Rules

1. A key checks its holder is the same record, made before the key, and enabled; checking by
   name alone lets a key pass to a later user of the same name.
2. Every check on a personal or service key also asks the key's creator, as they stand at that
   call; without it `serviceKey:create` is admin-equivalent, since a new key could hold more
   than its maker. A creator gone or disabled allows nothing.
3. A portal key needs `portalTrust:update` to make, a separate resource; a portal key acts as
   whoever the portal names, so making one is as strong as the trust.
4. Key and secret IDs are compared exactly and parsed in one spelling; the store finds records
   case-blind, so a looser compare accepts a key it never issued.
5. A rotation's successor ID is derived from the old key's, so the store's add refuses a second
   successor; a `resourceVersion` check works on kubeapi only.
6. A rotated key keeps its predecessor's life, capped at the current lifetime; a fresh full life
   on each rotation lets a key outlive any lifetime change.
7. `--service-key-lifetime` is at least 2h, since a rotated key overlaps its successor by an
   hour and renewal must land inside the remaining life.
8. Using a credential never writes the credential record; last use lives in `vela_last_use`, or
   every call rewrites the key and races its rotation.
9. The key gate is closed by default: a route with no permission check is shut to personal and
   service keys. Routes that filter in the handler call `KeyMayList`; without it the gate shuts
   them, which is how the application list was found broken.
10. A key's own rules are one more set, taken alone; laid over all its sets, their Deny would
    narrow every set rather than only themselves.
11. Read-only keys are judged per call, so switching a creator to read-only holds their existing
    keys at once.
12. A portal key with no identity reaches only the four key-only routes; it is only as strong as
    the users it can name.
13. A call is counted once whatever filters it passes (the `counted` marker); a route that adds
    the auth filter twice signs in twice and costs double.
14. A changed per-account limit starts the bucket full; `x/time`'s `SetLimit` keeps spent
    tokens, which reads as a refusal for a raise.
15. **Known gap:** error 26006 says "at most 90 days" whatever `--service-key-lifetime` is.
    Proposed, not agreed: `CreateServiceKey` sets the message from `s.lifetime()`, as
    `ErrServiceKeyExpiry.SetMessage(fmt.Sprintf("a service key may live at most %s here; rotate
    it before then", lifetime))`, the lifetime written in whole days where it is a whole number
    of days (`90 days`), else as a Go duration (`36h0m0s`).
16. **Known gap:** rotation exists only as `POST /api/v1/service_keys/self/rotate`, made with
    the key itself, and that route has no permission check, so `KeyReachesOnlyChecked` refuses a
    personal or service key there with 26016. In practice only portal keys rotate. There is no
    admin rotate route and no UI action. This is read from the code; no test covers it.
    Proposed, not agreed: the rotate handler calls `Pass()` on the key limit once it has found
    the key the caller came with. A key may always replace itself: the new key carries the old
    one's sets, rules, account and networks, so it reaches nothing more. The golden lines stay
    `hub POST /api/v1/service_keys/self/rotate signed-in` and the portal's the same, since no
    permission is checked. New tests: a personal and a service key each rotate there; a session
    token gets 26001 (`ErrServiceKeyInvalid`).
17. **Known gap:** bcode messages and the type say "service key" for all three kinds
    (`ServiceKey`, `vela_service_key`).

---

## 3. Permission sets and grants

### Flow

1. At every start `Init` upserts the built-in sets from code, so edits to them in the store are
   overwritten. Custom sets live in the store. A rule's resource may use `{projectName}`.
2. A key, a token rule or a portal-signed limit names sets. Old permission names
   (`applications:read` and so on) map to the built-in set of the same name (`KeySetFor`).
3. A grant gives a set to a user, a group or a service account, in one project
   (`?project=<p>`) or in every project (`?project=` absent or `*`, which also covers the
   platform). A grant in one project carries only rules whose every resource is `project` or
   `project:{projectName}/...` (`onProject`). A user grant never matches a service account, nor
   the reverse. A group grant matches `User.Groups` (sign-in groups plus SCIM groups).
4. A set may be deleted only while no grant names it (31005). Keys and token rules naming it
   are not counted; at call time a missing set allows nothing.
5. On a hub, a portal-signed limit naming a set the hub lacks is refused with 403 31009.
6. Permission checks follow the route's resource and action. `detail` implies the read parts
   (`health`, `status`, `resources`, `schema`, `spec`) and never `properties`. Built-in
   `config-view` gains `properties` by migration, so built-in roles behave as before.
7. `GET /api/v1/permission_actions` lists what routes check, and
   `GET /api/v1/effective_permissions` says where each permission comes from.

### Code

`pkg/server/domain/service/key_limit.go` at 764a4728:

```go
// withinKeySets is whether one of limit's sets, or its own rules, each taken
// alone in every project, allows ra. A set that no longer exists allows nothing.
func withinKeySets(ctx context.Context, store datastore.DataStore, limit *KeyLimit, ra *RequestResourceAction) (bool, error) {
	if len(limit.Rules) > 0 && ra.Match(setPermissions(&model.PermissionSet{Rules: limit.Rules}, model.AllProjects)) {
		return true, nil
	}
	for _, name := range limit.Sets {
		set := builtInSet(name)
		if set == nil {
			set = &model.PermissionSet{Name: name}
			if err := store.Get(ctx, set); err != nil {
				if errors.Is(err, datastore.ErrRecordNotExist) {
					continue
				}
				return false, err
			}
		}
		if ra.Match(setPermissions(set, model.AllProjects)) {
			return true, nil
		}
	}
	return false, nil
}

// ReachesHubs is whether anything the limit allows is done on a hub: sets
// that only manage a Global Portal's hubs allow nothing there.
func (l *KeyLimit) ReachesHubs() bool {
	if l == nil || len(l.Rules) > 0 {
		return true
	}
	for _, s := range l.Sets {
		if !hubManagementSets[s] {
			return true
		}
	}
	return false
}
```

Called above, in `permission_set.go`:

- `builtInSet`: the built-in set of that name, or nil.
- `setPermissions(set, project)`: each rule of the set as a permission named `set:<name>`, with
  `{projectName}` replaced by `project`; with `model.AllProjects` (`*`) every rule is kept, and
  in one project only the rules `onProject` passes.
- `onProject`: every resource of the rule is `project` or starts `project:{projectName}/`, and
  there is at least one.
- `hubManagementSets`: `hubs-read`, `hubs-write`, `hubs-delete` and `hubs-join`.

### Rules

1. A set is checked in every project (`{projectName}` becomes `*`) and the account's own roles
   decide which projects; checking a set per project would need the set to know the account's
   projects.
2. Rule matching is exact in depth: `component:*` never reaches traits, so `applications-read`
   names `component:*/trait:*` as well; a prefix match would let a component rule reach every
   child.
3. `detail` never implies `properties`; a config's values are a separate action, or every
   reader of a config sees its secrets.
4. The grant's project is a query parameter so `CheckPerm` sees it; in the body it is read after
   the check.
5. A grant naming a missing subject is 404 31008; `ErrUsernameNotExist` is 401, which the UI
   reads as signed out.
6. A hub refuses a grant or a key naming a hub-management set; it has no hubs, and such a set
   would allow nothing there.
7. Built-in sets are code, not records, and are rewritten at start; a stored copy edited by an
   admin would drift from what routes check.
8. **Known gap:** deleting a set that a key or token rule still names is allowed; those keys
   then allow nothing for that set, silently.

---

## 4. Token integrations

### Flow

1. `authenticate` takes the integration path for a three-part JWT whose unverified `iss` is not
   `vela-issuer` (`ProviderToken`).
2. `verify` lists integrations and tries each enabled one with that issuer, in list order, until
   one verifies. (issuer, audience) is unique across integrations (28011), so at most one can
   match.
3. Each integration's verifier is cached by name until its issuer, audience, JWKS URL or CA
   change; a change saved on another replica rebuilds it there too. Keys come from OIDC
   discovery, or from the JWKS URL. Fetches time out after 10s. Issuer and JWKS URL must be
   https, or http to loopback. Allowed algorithms are RS, ES and PS at 256, 384 and 512.
4. `firstRule` returns the first rule whose every claim matches. Claims are top-level names.
   Ops are `equals`, `prefix` and `glob` (Go `path.Match`, so `*` does not cross `/`). A list
   claim matches if any element does; a number or object never matches. A rule with no claims
   never matches. Globs match only while the VelaUX allows them.
5. The rule's account must exist, be enabled, be a service account made here, and be no newer
   than the rule. An `Installed` account may be named only by an installed integration (28009).
6. The call then carries the rule's sets and rules (`WithKeyLimit`), its hub labels, the token
   (`WithJobToken`) and `CtxKeyUser = account`. There is no creator, so only the account's roles
   and the rule's sets bound it. Last use is recorded with the token's `sub`.
7. Through a portal, the portal signs a service-account identity (or a job identity) for the
   account to each hub, with the rule's sets as a limit (section 5).
8. `POST /api/v1/token_integrations/test_token` checks a pasted token and reports which rule would
   match and why, signing nothing in.
9. **Installed integrations.** The chart's or addon's `tokenIntegrations` render a ConfigMap
   (`velaux-token-integrations`, or `velaux-portal-token-integrations` on a portal), read by
   `--token-integrations-configmap` at start and every 5 minutes. Its key `integrations` is a
   YAML list of the API's `TokenIntegration` (name, alias, type, issuer, audience, jwksURL,
   caBundle, disabled, rules), unmarshalled strictly, so an unknown field fails the whole list
   and nothing changes until it is fixed. A missing key is an error too, not an empty list; the
   chart always writes the key, `[]` for none. Each rule is the API's `TokenRule`: `claims`
   (`claim`, `op`, `value`), `account`, `permissions`, `rules`, `hubLabels`. The server needs
   `op` on every claim; the chart's template fills `op: equals` where a value leaves it out. A
   rule's account is declared only by naming it in `account`; there is no separate account list.
   `ApplyInstalled` then:
   1. refuses names declared twice or already made by hand;
   2. makes each rule's account as `{Service, Installed, no roles}`, re-enables one the install
      retired, and leaves an admin-disabled one disabled; an account of that name made by hand,
      or not a service account, refuses every integration whose rules name it;
   3. saves each integration with `Installed = true`, rule IDs `r1`, `r2`... by position where a
      rule has no `id`; each rule is checked as an API save checks it;
   4. grants each account each rule set in every project, with ID
      `installed-<hex(sha256(account\0set)[:12])>` and creator `install`, and removes install-made
      grants no longer declared; a set renamed in the values is a new grant ID, so the old
      grant goes and the new one is added on the same pass;
   5. deletes installed integrations no longer declared, disables refused ones, and disables
      and marks `RetiredByInstall` installed accounts no longer named.

   Every failure is logged as one joined warning and the rest is applied. Installed integrations
   and accounts are read-only through the API (28008, 14021).
10. **Type.** `type` is one of `okta`, `github`, `kubernetes` or `oidc`. It is checked on save,
    stored and shown, and nothing else reads it: issuer, audience and JWKS handling are the same
    for every type.

### Code

`pkg/server/domain/service/token_integration.go` at 764a4728:

```go
func (s *tokenIntegrationServiceImpl) verify(ctx context.Context, token string) (in *model.TokenIntegration, claims map[string]interface{}, problem string, err error) {
	iss := unverifiedIssuer(token)
	if iss == "" {
		return nil, nil, "it is not a signed token naming its issuer", nil
	}
	all, err := s.list(ctx)
	...
	problem = "no enabled token integration has the issuer " + iss
	for _, candidate := range all {
		if candidate.Disabled || candidate.Issuer != iss {
			continue
		}
		in = candidate
		v, verr := s.verifier(ctx, candidate)
		if verr != nil {
			problem = "reading " + candidate.Name + "'s signing keys: " + verr.Error()
			continue
		}
		tok, verr := v.Verify(ctx, token)
		if verr != nil {
			problem = verr.Error()
			continue
		}
		claims = map[string]interface{}{}
		if err := tok.Claims(&claims); err != nil {
			return nil, nil, "", err
		}
		return candidate, claims, "", nil
	}
	return in, nil, problem, nil
}

func claimMatches(v interface{}, m model.ClaimMatch, globs bool) bool {
	switch x := v.(type) {
	case string:
		switch m.Op {
		case model.ClaimEquals:
			return x == m.Value
		case model.ClaimPrefix:
			return strings.HasPrefix(x, m.Value)
		case model.ClaimGlob:
			ok, err := path.Match(m.Value, x)
			return globs && err == nil && ok
		}
	case []interface{}:
		for _, e := range x {
			if claimMatches(e, m, globs) {
				return true
			}
		}
	}
	return false
}

func (s *tokenIntegrationServiceImpl) account(ctx context.Context, rule model.TokenRule) error {
	user := &model.User{Name: rule.Account}
	if err := s.Store.Get(ctx, user); err != nil { ... }
	if user.Disabled {
		return bcode.ErrUserDisabled
	}
	if !user.Service || user.FromPortal || user.CreateTime.After(rule.CreatedAt) {
		return bcode.ErrTokenAccount
	}
	return nil
}
```

### Rules

1. One integration per (issuer, audience); with two, which account acts would depend on list
   order.
2. A rule names an account an admin made and never makes one, except installed integrations,
   whose accounts the install declares; auto-creating from a claim gives access nobody wrote.
3. A rule acts only as the account it was saved for: its `CreatedAt` is kept on re-save while
   the ID and account are unchanged, and an account made after the rule is refused; matching by
   name alone passes a rule to a re-made account of the same name.
4. A provider token never sets `CtxKeyServiceKey`, so the `/service_keys/self*` routes refuse
   it; it is not a key and can't rotate.
5. A provider token carries no verified email, so it is never taken for a person.
6. Saving a glob rule while globs are off is refused (28003), and switching globs off stops glob
   rules matching without deleting them.
7. Installed integrations and accounts change only through the install; an API edit would be
   undone within 5 minutes, and an admin's disable of an installed account is kept.
8. The portal signs for the account to each hub; pulling or pushing integrations to hubs would
   leave each hub trusting the portal for the issuer anyway.
9. **Known gap:** EdDSA tokens are refused, although asymmetric.
10. Each VelaUX holds its own integrations, so a hub may take provider tokens directly beside
    the portal's (README, Open questions, Answered: "May a hub have integrations beside the portal's?").

---

## 5. Acting as a user

### Flow

A forwarded request carries the hub's portal key and one identity, plus groups, a limit and a
job token where they apply:

```mermaid
sequenceDiagram
  participant B as Browser
  participant F as Portal forwarder
  participant I as Portal identity
  participant H as Hub auth (serviceKeyCheck)
  participant R as Hub RBAC
  participant K as Hub Kubernetes API
  B->>F: /hubs/eu/api/v1/applications, portal session
  F->>F: authTokenCheck: portal user, key limit, job token
  F->>I: IdentityFor(user, keyID)
  I-->>F: IdP ID token, or portal-signed identity
  F->>I: GroupsFor(user, keyID): SCIM groups; LimitFor(sets, rules, keyID)
  I-->>F: signed groups, signed limit
  F->>H: Authorization vsk_ key, X-VelaUX-Identity, -Groups, -Limit, -Job
  H->>H: VerifyServiceKey, Identify, user made if new
  H->>H: TakeGroups, KeyLimit, ceiling on context
  H->>R: request as the hub's user
  R->>K: impersonated as that user
  K-->>B: answer, Set-Cookie stripped on the way back
```

**On the portal** (`IdentityFor`, `portal_identity.go`):

1. A missing or disabled user is refused (14012).
2. A service account with a job token gets a job identity, signed afresh each call:
   `{sub: account, svc: true, job: base64url(sha256(job token))}`.
3. A service account otherwise gets `{sub: account, svc: true}`, signed and cached.
4. An SSO user (`DexSub` set) gets their own ID token, renewed by refresh grant at 80% of its
   life, one renewal per user at a time. Refresh and ID tokens live in Secret
   `velaux-login-<hex(sha256(user)[:10])>` in the datastore namespace (keys `refreshToken` and
   `idToken`, label `velaux.oam.dev/login: "true"`, annotation `velaux.oam.dev/user`). The
   portal writes it at every Dex sign-in (`KeepLogin`, a portal only; a hub keeps none), and
   rewrites it on each renewal. Only deleting the user deletes it (`ForgetLogin`); signing out
   and a password sign-in leave it. The SSO sign-in has ended (`ErrIdentityExpired`) when the
   Secret is missing, when the kept ID token is past 80% of its life and there is no refresh
   token, when the refresh grant fails, or when the answer carries no ID token. Then a session
   that signed in by password falls through to step 5; any other gets 26013, sign in again.
5. A person with no email is refused (26012). Otherwise the portal signs
   `{sub: user, email: email}` and reuses it until 80% of its life.
6. Every portal-signed token is compact JWS, one EdDSA signature, `iss: velaux-portal`,
   `aud: <hub key ID>`, `iat`, `exp`, at most 5 minutes. The signing key is the Ed25519 seed in
   Secret `velaux-portal-signing`, made on first use; replicas racing to make it take the one
   that went in.
7. `GroupsFor` signs `{use: groups, for: email, groups}`, where `groups` is the portal user's
   SCIM groups (`ScimGroups`), `[]` when there are none. A service account or a user with no
   email gets no groups token, so jobs and service accounts never send one. `LimitFor` signs
   `{use: limit, sets, rules}` when the caller's key or rule carries a limit. A separate call,
   `GroupsOf`, is the IdP groups in the user's kept ID token and whether the user is held to
   groups at all; the portal's own closed-hub check uses it (section 7, step 6).

   | Token | Cached on the portal by | Reused until |
   |---|---|---|
   | Job identity | not cached | signed each call |
   | Service-account identity | account and hub key | 80% of its 5 minutes |
   | Portal-signed person | user and hub key | 80% of its 5 minutes |
   | SSO user's ID token | user | 80% of its own life, then refreshed |
   | Groups | user, hub key and the SCIM groups | 80% of its 5 minutes, or the groups change |
   | Limit | not cached | signed each call |

   The cache is in memory, per replica.

**On the hub** (`serviceKeyCheck`, then `Identify`):

1. With `X-VelaUX-Job`, the job token goes on the context.
2. `X-VelaUX-Identity` goes to `Identify`, which dispatches on the token's unverified issuer:

   ```mermaid
   flowchart TD
     T[X-VelaUX-Identity] --> A{iss equals the trust's IdP issuer?}
     A -- yes --> L[verify by OIDC: audience, expiry, email_verified true]
     L --> C1{connector allowed?}
     C1 -- no --> X1[403 26018]
     C1 -- yes --> G1{in a required group?}
     G1 -- no --> X2[403 26025]
     G1 -- yes --> U1[user by email; apply IdP groups; no ceiling]
     A -- no --> P{iss is velaux-portal and the trust has a portal key?}
     P -- no --> X3[401 26009]
     P -- yes --> V[verify EdDSA, aud is this key, at most 5 min, no use claim]
     V --> J{job claim and the hub pins its issuer?}
     J -- yes --> U2[pinned job account; no ceiling]
     J -- no --> S{svc?}
     S -- yes --> U3[service-account copy; ceiling]
     S -- no --> C2{local connector allowed, no required groups?}
     C2 -- no --> X4[403 26018 or 26025]
     C2 -- yes --> U4[user by email; ceiling]
   ```

   On the IdP path the connector is read from the ID token's `sub`, which Dex writes as base64
   protobuf with the connector ID in field 2 (`dexConnector`); an empty one counts as `local`,
   Dex's password database. Required groups are checked against the token's `groups` claim. The
   token's groups then become the user's `SignInGroups` (replaced whole, SCIM groups kept), with
   the platform and project roles this hub maps them to (`syncGroups`, step 8), once per token:
   the sha256 of the token is remembered for 2h, and a failed sync is forgotten so the next call
   tries again. A portal-signed person carries no connector claim and is checked as `local`.

3. **Matching by email.** `userByEmail` lists users by email and takes a case-insensitive match.
   A newcomer is made as `portal-<hex(HMAC-SHA256(InstallID, lower(email)))[:12]>`, with no
   roles and `ViaPortal` set. If that name belongs to someone with another email, the 24-hex
   form is used. If the add loses a race, the user the other call made for the same email is
   taken. Both paths make a newcomer this way: a person proven by the IdP is a `portal-<hex>`
   user with `ViaPortal` set and no `DexSub`, as a portal-signed one is, so neither counts as
   the hub's first admin until given a role (rule 20). The log line is `user %q created, with
   no roles, for %s signed in through the portal`.
   **Known gap:** a person whose email changes at the IdP is a stranger to the hub. The new email
   hashes to a new name, so the hub makes a second `portal-<hex>` user with no roles, and the
   first, with its roles and project memberships, is left behind. Nothing renames or merges
   them. The two paths can even disagree for a while: the IdP path sends the ID token's
   `email`, the portal-signed path the portal's stored `Email`, which a portal Dex sign-in
   (matched by email, then by `DexSub`) does not update. Not settled: README Open question 6.
4. **Service-account copies.** `portalServiceAccount` finds or makes `{Service, FromPortal, no
   roles}` under the account's name. A hub user of that name that is not such a copy is refused
   (26020). A copy may not hold platform roles.
5. **Jobs.** If the hub pins the job token's issuer (`PortalTrust.JobIssuers`), it verifies the
   `X-VelaUX-Job` token itself, checks its hash against the `job` claim, and acts as the
   account if it is in `JobAccounts`; pinning an account makes it on the hub. Otherwise the
   identity is treated as any portal service account.
6. A disabled user is refused (14012).
7. **Ceiling.** For portal-signed people and service accounts, `ceiling(PortalRoles, roles)`
   picks one of three:

   | Trust's `PortalRoles` | User's platform roles | Ceiling |
   |---|---|---|
   | any | none | `""`, taken whole |
   | `all` | any | `""` |
   | `view` | every allowing permission of every role is view-only (`takesRoles`) | `""` |
   | `view` | any other | `view` |
   | `""` (default) | any | `project` |

   `takesRoles` reads each role and its permissions from the store; a role or permission it
   can't read makes it false. View-only means only `list` and `detail` on the viewable resources
   (the excerpt below); a Deny is skipped. The ceiling is applied inside `allowsUser`, the first
   step of `allows` (section 2), so before the creator check and the key sets. With a ceiling, a
   call the user's permissions allow passes only if the ceiling allows it too (`withinCeiling`:
   at `view`, the call's actions are all `list` or `detail` and its resource is viewable; at
   `project`, never), or else if the user's project roles alone allow it in the call's project
   (`GetUserPermissions(..., false)`). A call outside a project then fails. With any ceiling,
   `allowsUser` hands on no platform roles, so none goes to impersonation or the Cloud Shell
   admin group.
8. **Groups.** `X-VelaUX-Groups` is read only beside an identity and only when the hub holds a
   portal key. `TakeGroups` verifies it (EdDSA by the trust's portal key, `aud` this key,
   `use: groups`, at most 5 minutes) and checks `for` equals the user's email, case-insensitive;
   a failure is 401 26009. It applies the token once: the memo key is
   `sha256("scim\0" + token + "\0" + the user's SignInGroups joined)`, kept 2h per replica and
   pruned as new keys go in. Since the portal reuses one groups token for about four minutes,
   this is about one sync per user, hub and four minutes, and a change of IdP groups syncs again
   at once. Nothing is undone when a memo entry lapses; the next token simply syncs again. A sync
   sets the token's groups as the user's `ScimGroups`, then:
   - **platform roles** (`syncGroups`): the roles the group mappings give `Groups` (sign-in and
     SCIM together), less any role that the `SignInGroups` alone don't grant and that
     `takesRoles(PortalRoles)` refuses; the result goes through `syncGroupPlatformRoles`
     (section 12), which keeps roles given by hand apart from `GroupPlatformRoles`. A role
     the IdP's groups granted at an earlier sign-in stays only while some group still grants it.
     Nothing changes when the mapping declares no `platformRoles` at all;
   - **project roles** (`SyncPortalUserGroupMappings`): as the Dex sign-in sync (section
     12), except a role a group outside `SignInGroups` grants is given only where
     `PortalProjectRoles` takes it (`takesProjectRole`: none by default; at `view`, only roles
     whose every allowing permission is `list` or `detail`; at `all`, every role, with no
     ceiling). It replaces the roles groups gave earlier, keeps roles given by hand, and deletes a
     project membership left with no roles.

   The user is saved only if groups or roles changed.
9. **Limit.** `X-VelaUX-Limit` is verified for this key; its sets and rules go on the context,
   and a set the hub lacks is 31009. It is read on every portal-key call, act-as included, so an
   act-as call is held to a limit as an identity call is.
10. **Background.** `X-VelaUX-Background: true` marks the call for the background rate-limit
    share.
11. **Act-as.** `X-VelaUX-Act-As` is honoured only when the trust's `AllowNames` is on (off by
    default, switched off on joining). `GetOrCreateActingUser` finds the named user, or makes
    them with no roles if the name is a valid user name (else 400 26027); a lost add re-reads
    the record. A service account is refused (14013), whether found or made by the other call.
    An identity wins when both are sent. Act-as with `AllowNames` off is 401 26008; no identity
    and no act-as is 401 26003. Act-as carries no groups and no ceiling, but a limit applies.
    Every portal-key call that names a user is logged as
    `service key <id> acts as "<user>": <method> <path>`.
12. The hub caches its trust for 10s per replica, so a trust change can take that long to apply.

### Code

`pkg/server/domain/service/portal_identity.go` at 764a4728:

```go
func (p *portalIdentityServiceImpl) IdentityFor(ctx context.Context, user, keyID string) (string, error) {
	u := &model.User{Name: user}
	if err := p.Store.Get(ctx, u); err != nil {
		return "", err
	}
	if u.Disabled {
		return "", bcode.ErrUserDisabled
	}
	// A job's note is signed afresh each call: jobs are many and short-lived.
	if job := JobTokenFrom(ctx); u.Service && job != "" {
		key, err := p.signingKey(ctx)
		if err != nil {
			return "", err
		}
		return signPortalJob(key, keyID, user, job, p.clock(), portalIdentityLifetime)
	}
	if u.Service {
		return p.signed(ctx, "service\x00"+user+"\x00"+keyID, func(key ed25519.PrivateKey) (string, error) {
			return signPortalServiceAccount(key, keyID, user, p.clock(), portalIdentityLifetime)
		})
	}
	if u.DexSub != "" {
		tok, err := p.loginToken(ctx, user)
		if !errors.Is(err, bcode.ErrIdentityExpired) || SignInViaFrom(ctx) != model.SignInPassword {
			return tok, err
		}
	}
	if u.Email == "" {
		return "", bcode.ErrIdentityNoEmail
	}
	return p.signed(ctx, "signed\x00"+user+"\x00"+keyID, func(key ed25519.PrivateKey) (string, error) {
		return signPortalIdentity(key, keyID, user, u.Email, p.clock(), portalIdentityLifetime)
	})
}
```

`pkg/server/interfaces/api/authentication.go` at 764a4728 (`serviceKeyCheck`; personal and
service keys leave at the scope switch, and everything after it is the portal key's path).
`actAs` starts as the header's value and is set to the found user's name before it goes on
the context, so the identity path acts as the user `Identify` returned:

```go
func serviceKeyCheck(req *http.Request, res http.ResponseWriter, token string) bool {
	...
	key, err := serviceKeys.VerifyServiceKey(req.Context(), token, callerAddress(req))
	if err != nil {
		bcode.ReturnHTTPError(req, res, err)
		return false
	}
	switch key.Scope {
	case model.ServiceKeyScopePersonal:
		return limitedKeyCheck(req, res, key, key.Creator)
	case model.ServiceKeyScopeService:
		return limitedKeyCheck(req, res, key, key.Account)
	}
	identity, actAs := req.Header.Get(IdentityHeader), req.Header.Get(ActAsHeader)
	if identity == "" && actAs == "" && keyOnly(req) {
		*req = *req.WithContext(context.WithValue(req.Context(), &apis.CtxKeyServiceKey, key.ID))
		return true
	}
	if job := req.Header.Get(JobHeader); job != "" {
		*req = *req.WithContext(service.WithJobToken(req.Context(), job))
	}
	// The user is made here, with no roles the first time, so every check
	// after this one finds them as it would a signed-in user.
	var user *model.User
	var ceiling string
	switch {
	case identity != "":
		user, ceiling, err = portalTrust.Identify(req.Context(), identity, key.ID)
	case actAs != "" && portalTrust.AllowsNames(req.Context()):
		user, err = actingUsers.GetOrCreateActingUser(req.Context(), actAs)
	case actAs != "":
		err = bcode.ErrIdentityRequired
	default:
		err = bcode.ErrActAsRequired
	}
	if err != nil {
		bcode.ReturnHTTPError(req, res, err)
		return false
	}
	actAs = user.Name
	if user.Disabled {
		bcode.ReturnHTTPError(req, res, bcode.ErrUserDisabled)
		return false
	}
	ctx := req.Context()
	if groups := req.Header.Get(service.GroupsHeader); identity != "" && groups != "" {
		if err := portalTrust.TakeGroups(ctx, user, groups, key.ID); err != nil { ... }
	}
	if token := req.Header.Get(service.KeyLimitHeader); token != "" {
		sets, rules, err := portalTrust.KeyLimit(ctx, token, key.ID)
		...
		ctx = service.WithKeyLimit(ctx, sets, rules)
	}
	klog.Infof("service key %s acts as %q: %s %s", key.ID, actAs, req.Method, req.URL.Path)
	ctx = context.WithValue(ctx, &apis.CtxKeyUser, actAs)
	ctx = context.WithValue(ctx, &apis.CtxKeyServiceKey, key.ID)
	if ceiling != "" {
		ctx = service.WithPortalCeiling(ctx, ceiling)
	}
	if req.Header.Get(service.BackgroundHeader) == flagOn {
		ctx = service.WithBackground(ctx)
	}
	*req = *req.WithContext(ctx)
	return true
}
```

`limitedKeyCheck(req, res, key, user)` puts on the context the key's sets and rules
(`WithKeyLimit`), its hub labels (`WithHubLabels`), its creator (`WithKeyCreator`), `user` as
`CtxKeyUser` and the key ID, and logs the call. `keyOnly` is whether the route is one of the four
key-only routes. `KeyLimit` is the limit token's sets and rules, verified as `TakeGroups` verifies
a groups token, with `use: limit`.

`pkg/server/domain/service/portal_trust.go` at 764a4728:

```go
func verifyPortalSigned(portalKey, token string, claims interface{}) error {
	pub, err := portalPublicKey(portalKey)
	...
	jws, err := jose.ParseSigned(token)
	...
	// One spelling per token: the parser drops whitespace and the unused
	// low bits of a final base64 character.
	if again, err := jws.CompactSerialize(); err != nil || again != token {
		return errors.New("not a token in its compact form")
	}
	if len(jws.Signatures) != 1 || jws.Signatures[0].Header.Algorithm != string(jose.EdDSA) {
		return errors.New("not an EdDSA token")
	}
	body, err := jws.Verify(pub)
	...
	return json.Unmarshal(body, claims)
}

func (p *portalTrustServiceImpl) userByEmail(ctx context.Context, email string) (*model.User, error) {
	found, err := p.Store.List(ctx, &model.User{Email: email}, &datastore.ListOptions{})
	...
	for _, e := range found {
		if u := e.(*model.User); strings.EqualFold(u.Email, email) { return u, nil }
	}
	name, err := p.portalUserID(ctx, email, false)
	...
	if taken := (&model.User{Name: name}); p.Store.Get(ctx, taken) == nil {
		if strings.EqualFold(taken.Email, email) { return taken, nil }
		if name, err = p.portalUserID(ctx, email, true); err != nil { return nil, err }
	}
	user := &model.User{Name: name, Email: email, UserRoles: []string{}, ViaPortal: true}
	if err := p.Store.Add(ctx, user); err != nil {
		made := &model.User{Name: name}
		if errors.Is(err, datastore.ErrRecordExist) && p.Store.Get(ctx, made) == nil && strings.EqualFold(made.Email, email) {
			return made, nil
		}
		return nil, err
	}
	return user, nil
}

func (p *portalTrustServiceImpl) ceiling(ctx context.Context, level string, roles []string) string {
	switch {
	case len(roles) == 0 || p.takesRoles(ctx, level, roles):
		return ""
	case level == model.PortalRolesView:
		return PortalCeilingView
	}
	return PortalCeilingProject
}
```

`portalPublicKey` decodes the trust's base64 Ed25519 public key. `portalUserID(ctx, email, long)`
is `portal-` plus the first 6 bytes (12 hex), or 12 bytes (24 hex) when `long`, of
`HMAC-SHA256(key: InstallID, lower(email))`. `takesRoles` is the ceiling table's third row
(step 7).

`viewable` in `portal_ceiling.go` at 764a4728 defines `view` by permission shape:

```go
var portalViewable = map[string]bool{resourceDefinition: true, "cluster": true, "namespace": true, "target": true, resourceAddon: true, "addonRegistry": true, "project": true}

func viewable(resource string) bool {
	segs := strings.Split(resource, "/")
	for i, seg := range segs {
		kind, _, _ := strings.Cut(seg, ":")
		if kind == "*" && i > 0 && strings.HasPrefix(segs[i-1], "cluster:") { continue }
		if !portalViewable[kind] { return false }
	}
	return true
}
```

### Rules

1. The acting user is made in the key check itself, before any permission check;
   `CheckPerm` loads the user straight from the store, and `utils.UsernameFrom` reads a key
   only `CheckPerm` sets, so code before it reads `apis.CtxKeyUser`.
2. A newcomer's name is derived from the email (`portal-` plus HMAC keyed by the install ID),
   and a lost add takes the user the other call made; concurrent first calls otherwise race
   into `ErrRecordExist` or a second, suffixed user.
3. A user name is an opaque ID, never the person; a name from the email's local part leaks the
   person and survives masking.
4. People are matched by email, case-insensitive, never by user name; names collide across
   hubs (every hub has an `admin`).
5. The portal renews one user's ID token once at a time and at 80% of its life; Dex takes each
   refresh token once, so a fan-out across 50 hubs refreshing together fails all but one, and
   "a minute left" refreshes a 1-minute token on every call.
6. A hub re-reads the IdP's signing keys on a signature failure, at most once a minute;
   go-oidc otherwise waits out Dex's Cache-Control (up to 6h) and refuses everyone after an early
   key change.
7. A hub never re-pulls its trust from the portal; a taken-over portal could point hubs at its
   own provider and pose as their admins. Drift is flagged on the portal and fixed by hand on the
   hub.
8. Platform roles on a portal-signed identity are narrowed by the ceiling, not refused; refusing
   left a hub admin unable to read through the portal, and a fixed view role would hand a
   configs-only user definitions and clusters.
9. `view` is defined by permission shape: every allowing permission only `list` or `detail` on
   definition, cluster, namespace, target, addon, addonRegistry or project, Deny ignored, `*` only
   below `cluster:`; `project:*/*` would take in configs and Secrets.
10. Project roles from portal-only groups have their own ceiling, none by default; otherwise a
    taken-over portal can put anyone in a group mapped to project-admin. Both the IdP path and
    the groups header share `syncGroups`, so neither syncs platform roles unchecked. At `view`,
    built-in `project-viewer` is left out because `config-view` holds `properties`.
11. A limit is its own signed token, not a claim in the identity, because the identity may be
    the IdP's own ID token, which the portal can't add to. An unverifiable limit refuses; it is
    never dropped.
12. An identity refuses any portal-signed token carrying `use`, and a groups token must name the
    identity's email; otherwise a groups or limit token replays as an identity.
13. A portal-signed token is accepted in one spelling only (it must re-serialise to itself);
    the JWS parser drops whitespace and low base64 bits, which makes tokens malleable.
14. A password session whose SSO sign-in has ended falls back to a portal-signed identity, held
    to the ceiling, with no groups; an SSO session gets 26013. Refusing outright locks out a
    linked password user.
15. Connector and group gates refuse before any user is made, so a refused person leaves no
    record. Required groups count only IdP-signed groups, and any one group opens the hub ("all
    of" belongs in an IdP group rule). The 26025 refusal never names the groups.
16. Dex passes only standard claims, so anything a hub keys on (a region) arrives as a group, and
    the portal app's groups filter must let it through.
17. A hub logs the issuer of an identity it refuses and the issuers it trusts; otherwise a hub
    with no issuer in its trust refuses SSO users with no trace.
18. Pinning a job account makes it on the hub; otherwise the first job call is refused before an
    admin can grant it anything.
19. Service-account copies may not hold platform roles, and a same-named hub user that is not a
    copy is refused (26020), never mapped; act-as by name refuses a service account.
20. Portal visitors (`ViaPortal`) don't count as a hub's first admin until given a role;
    otherwise a joined hub's first visitor leaves it with no admin and no way to make one.
    Installed service accounts don't count either.
21. CI jobs pin at the hub: the hub names the issuer and allowed accounts, the portal says only
    which account; pulling the portal's integrations would leave the hub trusting the portal
    for the issuer.
22. **Known gap:** with `--portal-required-groups` set, every portal-signed person is refused,
    since `Identify` checks required groups against no groups for them; SCIM groups from
    `X-VelaUX-Groups` are not consulted. Service accounts and jobs are never held to connectors
    or groups.
23. **Known gap:** act-as users get their full roles with no ceiling, and jobs whose issuer the
    hub pins skip the ceiling too.
24. **Known gap:** portal-signed people carry no email verification; the hub takes the email on
    the portal's word.
25. Which groups a hub takes for a person, wherever they are used (VelaUX roles, permission set
    grants, and Kubernetes impersonation where VelaUX impersonates groups):
    - names under `system:`, `kubevela:` and `vela:` never, whoever says the person is in them;
    - groups from the hub's own sign-in, from the person's own provider ID token (the hub checks
      it itself), and from the hub's own SCIM directory (told apart by the hub's ScimGroup
      records): as they are;
    - groups the portal signs (`X-VelaUX-Groups`): only where `portalProjectRoles` is `all`;
      `view` and unset pass none, because VelaUX can't tell whether what a group is granted only
      reads.
    A taken-over portal can put anyone in any group, so a group it signs must never grant more
    than the hub's ceiling lets the portal's word reach.
26. **Known gap:** at `764a4728` a portal-signed group is stored in `User.Groups` at every
    ceiling level (`TakeGroups`), and permission set grants to a group match on it
    (`grantedTo` in `permission_set.go`), so such a grant reaches past `portalProjectRoles`; a
    grant in every project also applies on the platform, so it reaches past `portalRoles` too.
    Fixed in velaux#1088 (open): a group held on the portal's word alone counts for a grant in
    one project only where `portalProjectRoles` is `all`, and for a grant in every project only
    where `portalRoles` is `all` too. Groups from sign-in and the hub's own SCIM directory count
    as before.

---

## 6. Joining and key renewal

### Flow

```mermaid
sequenceDiagram
  participant A as Portal admin or hubs-join key
  participant P as Portal VelaUX
  participant PS as Portal store
  participant H as Hub VelaUX
  participant HS as Hub store
  A->>P: POST join token
  P->>PS: add JoinToken (sha256 of secret, 1h, labels, maybe hub name and URL)
  P-->>A: vjt_id_secret, shown once
  Note over H: start; wait until listening
  H->>HS: create portal key (scope portal, allowedFrom)
  H->>P: POST /api/v1/hub_join: token, name, alias, URL, labels, key, CA
  P->>PS: get token; check hash, expiry, labels, name and URL
  P->>PS: delete token (the claim)
  P->>H: GET /api/v1/system_info with the brought key
  alt hub not reached
    P->>PS: put token back
    P-->>H: 502 27005 (hub retries)
  else reached
    P->>PS: CreateHub, key in Secret velaux-hub-name
    P-->>H: trust: portal key, plus IdP issuer and audience if on Dex
    H->>HS: UpdatePortalTrust, record JoinedPortal, JoinedWith, JoinedKey
    H->>HS: delete the earlier join's key, if any
  end
```

**Portal side.**

1. A join token is minted by `hubs-join` (`POST /api/v1/hubs/join_tokens`, which reads no
   body). It carries the minting key's hub labels. Only the local-hub keeper binds a token to a
   hub name and URL (`CreateJoinTokenFor`, creator `local-hub`); a token minted through the API
   or the UI is never bound. Format `vjt_<16 hex>_<64 hex>`; only the secret part is stored,
   hashed. It lasts an hour.
2. `JoinHub` (`hub_join.go`) checks the token, that the request carries the token's labels
   (26017), and the bound name and URL. It claims the token by deleting it, then reads the hub's
   `/system_info` with the brought key (10s). On failure it puts the token back and answers 502
   27005 with the reason. Then `CreateHub` stores the record and the key. A failure there puts
   the token back too.
3. The answer is `TrustForHubs`: the portal's public key always; issuer and audience only when
   the portal's login type is Dex and the portal's Dex config Secret (`--dex-config-secret`)
   holds an issuer and a static client (the audience is `StaticClients[0].ID`). The health
   loop's drift check compares each hub against the same answer.

**Hub side.**

1. With `--portal-url`, the hub runs `joinPortal` once its listener is open. Each attempt reads
   the token and the portal CA afresh: Secret (`--portal-join-token-secret`, key `token`), then
   file, then `$VELAUX_PORTAL_JOIN_TOKEN`; the CA from `--portal-ca-secret` (`ca.crt`), then
   file, then flag or `$VELAUX_PORTAL_CA_BUNDLE`.
2. If the hub serves TLS from `--tls-secret` and `--hub-ca-bundle` is unset, the hub's own CA is
   sent as the CA the portal checks the hub with.
3. `JoinPortal` returns at once if already joined to that URL with that token, or with no new
   token. Otherwise it checks the URL (https, http only on loopback), makes a portal key with
   `--hub-key-allowed-from`, and posts the join (30s).
4. A 5xx or transport error is retried; any other refusal is a `JoinRefusedError`, which stops
   the hub trying unless the token comes from a file or Secret, which may change. The wait
   starts at 10s and doubles to a minute. A refused join deletes the key it made.
5. On success the hub saves the portal's trust with `AllowNames` off and its own connectors and
   required groups kept, records the join, and deletes the key of any earlier join. The save is
   `UpdatePortalTrust`, the same call as the hub's trust page: it refuses (26011) an issuer that
   is not https or loopback http, or has no audience, a portal key that is not a base64 Ed25519
   public key, a level other than `""`, `view` or `all`, a job issuer without an audience, a job
   account that exists and is not a service account, and blank connectors or groups; it refuses
   (26024) connectors or groups that differ from those the install sets. It then makes any job
   account the hub lacks, replaces the whole trust record, and drops the 10s cache.
6. The source is read on each attempt (`attempt`): the token from `$VELAUX_PORTAL_JOIN_TOKEN`,
   replaced by `--portal-join-token-file` when that flag is set and then by the Secret when
   `--portal-join-token-secret` is set, even where they read empty; the portal CA from
   `--portal-ca-bundle` or `$VELAUX_PORTAL_CA_BUNDLE`, replaced by the file, then the Secret,
   only where those are non-empty. A missing file or Secret reads as empty, not as an error,
   and an empty token stops the attempt with `ErrNoJoinToken`, which is retried. `retriesRefusals` is
   true when the token comes from a file or a Secret. The hub's own CA comes from
   `servingtls.CAOf`, the `ca.crt` of its serving Secret, empty if there is none.

**Key renewal** (portal, in the 30s health loop, for each reachable hub):

1. `renewKey` reads `key-expires-at` and `key-created-at` from Secret `velaux-hub-<name>`. If
   unknown, it asks `GET /api/v1/service_keys/self` and records them.
2. A key with no end is never renewed. An unknown start is taken as end minus 90 days.
3. At `--hub-key-renew-at` percent of the key's life (67 by default; `Validate`
   refuses anything outside 1 to 99, so the code's fallback to 67 for 0 or 100 and above is
   never reached from the flag) it calls `POST /api/v1/service_keys/self/rotate` and stores the new key. If storing
   fails, the old key still ends within the hour; the error says to mint a new key on the hub.
4. Then `checkTrust` reads `GET /api/v1/service_keys/self/trust` and flags drift: an IdP issuer or
   audience that differs from the portal's, a portal key that differs, `AllowNames` on, or
   `PortalRoles` at `all`. A 404 means the hub is too old to say and is not flagged. It also
   records the hub's required groups.
5. No replica holds a hub key in memory. `HubConnection` (the hub record and its key) reads
   Secret `velaux-hub-<name>` on every call: forwarding, All Hubs, health and renewal. So when
   two replicas both find a key due, the first rotate wins and stores its successor; the second
   gets 409 26007, logs it and changes nothing, and every later call on any replica reads the
   winner's key from the Secret. The old key keeps working for its last hour either way.

**Local hub on one cluster.**

1. The portal (`--local-hub`, `--local-hub-token-secret`) runs `keepLocalHubToken` every 5
   minutes. While the hub is not registered, it keeps a join token bound to the local hub's name
   and `--local-hub-url` in Secret `velaux-local-hub-join`, renewed 15 minutes before it ends, or
   at once if the stored token is no longer unused. A token another replica wrote first is
   revoked; a replaced token is revoked.
2. Once the hub is registered, the Secret is emptied, not deleted.
3. The hub (`joinLocalPortal`) reads that Secret and the portal's TLS CA through the API
   (`--portal-join-token-secret`, `--portal-ca-secret`) and joins
   `https://velaux-portal-server.vela-system.svc:8443`.
4. Each install has its own group mappings and branding ConfigMaps (`--rbac-configmap`,
   `--customisation-configmap`) and its own session signing key
   (`velaux-token-signing-key-<hex(sha256(installID)[:8])>`, 16 hex). The old shared
   `velaux-token-signing-key` is never read, so every session ends on the upgrade. Every reader and writer of the Dex
   config (sign-in, Platform settings, the setup page, `TrustForHubs`) uses the one Secret
   `--dex-config-secret` names (default `dex-config`). The chart passes `dex-config` on a hub,
   the Secret the dex addon reads, and `velaux-portal-dex-config` on a portal, so a hub and a
   portal on one cluster never write the same one; `dexConfigSecret` overrides either.

**TLS.** `--tls-secret` serves https on `--tls-bind-addr` (8443) beside http on 8000. A missing
Secret is created with a new ECDSA CA (10 years) and certificate (1 year); an empty one (made by
the chart) is filled and annotated `velaux.oam.dev/generated-tls`; a generated one is renewed
under the same CA 30 days before it ends or when `--tls-hosts` gains a name; an operator's
Secret is used as is. The pair is re-read hourly. Readiness is on the plain port.

**Headless install.** An installed token integration grants `hubs-join` to a machine identity
(for example a Kubernetes ServiceAccount token), which mints the join token; nothing is typed by
hand. On k3s the API server needs `anonymous-auth=true` and a discovery binding for
`system:unauthenticated`, so VelaUX can read the cluster's OIDC discovery.

### Code

`pkg/server/domain/service/hub_join.go` at 764a4728 (portal):

```go
func (h *hubServiceImpl) JoinHub(ctx context.Context, req apisv1.JoinHubRequest) (*apisv1.PortalTrust, error) {
	id, secret, ok := strings.Cut(strings.TrimPrefix(req.Token, JoinTokenPrefix), "_")
	if !strings.HasPrefix(req.Token, JoinTokenPrefix) || !ok || id == "" || secret == "" { return nil, bcode.ErrJoinTokenInvalid }
	token := &model.JoinToken{ID: id}
	if err := h.Store.Get(ctx, token); err != nil { ... }
	if subtle.ConstantTimeCompare([]byte(hashSecret(secret)), []byte(token.Hash)) != 1 || time.Now().After(token.ExpiresAt) {
		return nil, bcode.ErrJoinTokenInvalid
	}
	if !carries(req.Labels, token.HubLabels) { return nil, bcode.ErrServiceKeyHubLabels }
	if (token.Hub != "" && req.Name != token.Hub) || (token.URL != "" && req.URL != token.URL) { return nil, bcode.ErrJoinTokenInvalid }
	// The token is claimed by deleting it, which only one join can do, and put back if the hub is refused.
	if err := h.Store.Delete(ctx, token); err != nil { ... }
	putBack := func() { _ = h.Store.Add(ctx, token) }
	...
	if err := reach(ctx, &model.Hub{Name: req.Name, URL: req.URL, CABundle: req.CABundle}, req.Key); err != nil {
		putBack()
		return nil, bcode.ErrHubUnreachable.SetMessage("the Global Portal cannot reach the hub at " + req.URL + " with the key it brought: " + err.Error())
	}
	if _, err := h.CreateHub(ctx, apisv1.CreateHubRequest{Name: req.Name, Alias: req.Alias, Labels: req.Labels, URL: req.URL, Key: req.Key, CABundle: req.CABundle}); err != nil {
		putBack()
		return nil, err
	}
	return h.TrustForHubs(ctx)
}
```

`carries(labels, want)` is whether `labels` holds every `key=value` in `want`. `reach` is
`reachHub` (a test can swap it): `GET /api/v1/system_info` with the brought key, where a 401 or
403 reads as "the hub refused the portal's service key".

`pkg/server/domain/service/hub_join.go` at 764a4728 (hub):

```go
func (p *portalTrustServiceImpl) JoinPortal(ctx context.Context, cfg JoinConfig) error {
	t, err := p.trust(ctx)
	...
	rejoin := t.JoinedPortal == cfg.PortalURL
	if rejoin && (cfg.Token == "" || t.JoinedWith == "" || hashSecret(cfg.Token) == t.JoinedWith) {
		return nil
	}
	... // portal URL https (http only on loopback); client with the portal CA
	if cfg.Token == "" {
		return ErrNoJoinToken
	}
	key, err := p.ServiceKeys.CreateServiceKey(ctx, "portal-join", apisv1.CreateServiceKeyRequest{
		Name: "portal", Scope: model.ServiceKeyScopePortal, AllowedFrom: cfg.AllowedFrom,
	})
	...
	trust, err := postJoin(ctx, client, cfg, key.Key)
	if err != nil {
		... // delete the key just made
		return err
	}
	trust.AllowNames = false
	trust.AllowedConnectors, trust.RequiredGroups = t.AllowedConnectors, t.RequiredGroups
	if _, err := p.UpdatePortalTrust(ctx, *trust); err != nil {
		return err
	}
	... // record JoinedPortal, JoinedWith = hashSecret(token), JoinedKey = key.ID
	if earlier != "" && earlier != key.ID {
		... // delete the earlier join's key
	}
	return nil
}
```

`pkg/server/server.go` at 764a4728:

```go
	// The portal calls the hub back as it joins.
	select {
	case <-ctx.Done():
		return
	case <-s.listening:
	}
	wait := 10 * time.Second
	for {
		cfg, err := src.attempt()
		if err == nil {
			// A hub serving its own certificate gives the portal its CA, unless
			// the operator gave one.
			if j.CABundle == "" && s.cfg.TLSSecret != "" {
				ca, caErr := servingtls.CAOf(ctx, s.ServerKubeClient, types.DefaultKubeVelaNS, s.cfg.TLSSecret)
				...
				cfg.CABundle = ca
			}
			err = s.PortalTrustService.JoinPortal(ctx, cfg)
		}
		var refused *service.JoinRefusedError
		switch {
		case err == nil:
			return
		case errors.As(err, &refused) && !src.retriesRefusals():
			klog.Errorf("not joining the portal at %s: %s", j.PortalURL, err.Error())
			return
		}
		... // wait, then wait = nextJoinWait(wait): doubling, at most a minute
	}
```

`pkg/server/domain/service/hub_health.go` at 764a4728:

```go
func (h *hubServiceImpl) renewAt() int {
	if h.RenewAt <= 0 || h.RenewAt >= 100 { return DefaultHubKeyRenewAt } // 67
	return h.RenewAt
}

func (h *hubServiceImpl) dueForRenewal(start, end time.Time) bool {
	if end.IsZero() { return false }
	if start.IsZero() || !start.Before(end) { start = end.Add(-DefaultServiceKeyLifetime) }
	life := end.Sub(start)
	return time.Since(start) >= life*time.Duration(h.renewAt())/100
}
```

### Rules

1. The portal joins a hub only once it reaches the hub with the brought key; otherwise a wrong
   URL makes a hub that shows as down for good.
2. The join token is claimed by `Store.Delete`, so two joins with one token join one hub; a
   check-then-mark lets both through.
3. Minting a join token (`POST /api/v1/hubs/join_tokens`) takes any content type, since it reads
   no body, so a script needs no body or content type to mint one. Using one
   (`POST /api/v1/hub_join`) takes JSON only, and the hub posts it with
   `Content-Type: application/json`.
4. A join token never replaces an existing hub's key; `hubs-join` would otherwise act as
   `hubs-write`. To move a hub, remove it on the portal and join again with a new token.
5. A hub joins again only for a different token or a different portal URL, and then deletes the
   earlier join's key; restarting with the same token changes nothing.
6. A hub retries 5xx and transport errors and stops on any other refusal, unless the token comes
   from a file or Secret; its first join races the portal's own start, and a used token will
   never work.
7. The hub joins only once its listeners are open, since the portal calls it back during the
   join.
8. VelaUX drains in-flight requests on SIGTERM (20s inside a 25s wait); a portal stopping
   mid-join otherwise leaves the hub refused.
9. The portal creates nothing in `vela-system`; a Secret create can't be limited by name and
   would let it mint a token for any ServiceAccount there. The install makes its Secrets,
   branding ConfigMap and Lease empty, and the server fills them.
10. The local hub reads the join token and CA Secrets through the API, not as mounts; webservice
    can't mark a Secret volume optional, so a hub enabled first would hang. The token Secret is
    emptied once joined, not deleted, and only the portal's install owns it.
11. A local-hub token nobody holds is revoked, and `Keep` (one pass of `keepLocalHubToken`)
    checks the stored token is unused, not only within its time; otherwise a removed local hub
    can't rejoin for up to an hour.
12. Each install on one cluster has its own group mappings, branding and Dex config names, and
    its own session signing key; shared names make a portal and a hub on one cluster contend for
    them, and a shared signing key lets sessions cross installs. A hub keeps `dex-config`, which
    it shares with the dex addon, so SSO through that addon needs no setting; a portal that signs
    in through the dex addon sets `dexConfigSecret=dex-config` and then shares it with the hub's
    VelaUX on that cluster.
13. The portal's Dex config is `velaux-portal-dex-config`, so it never overwrites a hub's
    `dex-config`; the dex addon reads only `dex-config`, so SSO through it needs
    `dexConfigSecret=dex-config`.
14. A hub URL is https, or http to loopback only; VelaUX serves TLS itself so a hub on the
    portal's cluster can join over its Service.
15. Renewal is by share of the key's own life, since each hub sets its own lifetime; a percent of
    the portal's lifetime misjudges every hub that differs.
16. The rotate call carries a JSON body and `Content-Type: application/json`; real hubs answer 406
    without it. Fakes used in tests are as strict as the real route.
17. The datastore namespace needs a `garbage-collect` `never` rule and a `take-over` rule in the
    addon; otherwise `vela addon disable` deletes every record (on a portal, the signing key and
    hub keys) and a re-enable is refused.
18. The datastore Namespace is its own addon component; with a Role in the same component,
    KubeVela's pre-dispatch dry run fails a fresh-cluster enable.
19. The addon leaves `hubKeyRenewAt`'s default to VelaUX: catalog `75f1eb2f` declares it as an optional
    field with bounds and no default, `hubKeyRenewAt?: int & >=1 & <=99`, so unset passes no flag and
    VelaUX uses 67. What breaks `vela addon enable` with a pre-1.12 CLI is a default joined to the
    bounds (`*67 | int & >=1 & <=99`); bounds on an optional field are fine.
20. `--hub-ca-bundle` is the CA the portal checks the hub with; the hub checks the portal with
    `--portal-ca-bundle`, `$VELAUX_PORTAL_CA_BUNDLE`, `--portal-ca-bundle-file` or
    `--portal-ca-secret`.
21. **Known gap:** every join, first or again, saves the portal's answer through
    `UpdatePortalTrust`, which resets `portalRoles`, `portalProjectRoles`, `jobIssuers` and
    `jobAccounts` to empty.
22. **Known gap:** a joined hub's trust is fixed at the join and doesn't follow the portal's login
    type changing later; the drift check flags it.
23. **Known gap:** both portal replicas mint a local-hub token at start; the loser revokes its own
    and warns.
24. **Known gap:** a hub installed long before its portal retries at a minute, so it joins within
    about a minute of the portal starting.

---

## 7. Portal forwarding and health

### Flow

1. **Start.** `runPortal` builds the forwarder, starts the 30s health loop, the 1s All Hubs
   refresh loop, the local-hub token keeper if set, and the release-watch leader election, then
   inits the store, the installed integrations loop, routes and HTTP.
2. **Routing.** `ServeHTTP` sends `/hubs/<hub>/api/...`, `/hubs/<hub>/proxy/plugins/...` and
   `/hubs/<hub>/public/plugins/...` to the forwarder. Any other `/hubs/...` path gets the
   portal's UI build.
3. **Forwarding.**

   ```mermaid
   flowchart TD
     R[/hubs/hub/rest/] --> PUB{rest under /public/plugins/?}
     PUB -- yes --> C[HubConnection: record and key]
     PUB -- no --> A{authTokenCheck on the portal}
     A -- refused --> X1[the portal's refusal]
     A -- ok --> C
     C -- no such hub, or outside the caller's hub labels --> X2[404 27001]
     C --> PUB2{public?}
     PUB2 -- yes --> FW[forward with no key and no identity]
     PUB2 -- no --> CL{ClosedTo: user outside the hub's required groups?}
     CL -- yes --> X3[403 26025, hub alias named]
     CL -- no --> ID[IdentityFor, GroupsFor]
     ID --> L{key limit?}
     L -- only hub-management sets --> X4[403 26016]
     L -- otherwise --> LF[LimitFor]
     L -- none --> FK
     LF --> FK[forward with key, identity, groups, limit, job]
     FK --> H{hub answers?}
     H -- no --> X5[502 27005]
     H -- 403 for groups --> RR[re-read the hub's required groups]
     H -- yes --> OK[answer, Set-Cookie stripped]
   ```

   - **Hub labels.** A personal or service key, or a token rule, with hub labels puts them on
     the context (`WithHubLabels`). Every hub lookup (`get`) then treats a hub that lacks any of
     them as missing, so the forwarder answers 404 27001, not a 403: the caller learns nothing
     of hubs outside its labels. The hub list, All Hubs and releases list only hubs carrying
     them, silently. Creating or updating a hub with labels outside them is 403 26017, and so
     is joining with a token whose labels the hub lacks. A portal session or a portal key has no
     hub labels.
   - **Closed to the user** (`ClosedTo`). The input is the hub's required groups as last read by
     the trust check, and the portal user's groups from `GroupsOf`: the `groups` claim of their
     kept SSO ID token, read without verifying it again. A service account is never held to
     groups. A password user, or an SSO user whose sign-in has ended while the session signed in
     by password, is held with no groups, so any required group shuts them out. SCIM groups are
     not consulted. A hub whose required groups are not known yet is open.
   - **Groups refusal** (`refusedForGroups`). On a 403 answer, the forwarder reads up to 64 KiB
     of the body, puts it back for the browser, and parses it as a VelaUX error; only business
     code 26025 counts. `HubRefusedGroups` then re-reads that hub's trust in the background,
     at most once every 10s per hub; other 403s change nothing.

   The rewrite drops `Authorization`, `Cookie` and six headers (`X-VelaUX-Act-As`, `-Identity`,
   `-Job`, `-Background`, `-Limit`, `-Groups`) from the browser's request, then sets the hub's
   own. Go's `Rewrite` mode also drops inbound `Forwarded` and `X-Forwarded-*`. The path is the
   rest after `/hubs/<hub>`. The transport trusts the hub's CA bundle.
4. **Hub registry.** A hub is a record (name, alias, labels, URL, CA) in `vela_hub`; its key is
   in Secret `velaux-hub-<name>` in the datastore namespace, name derived, not stored. URLs are
   https with no path, or http to loopback. Labels follow Kubernetes label syntax.
   `HubSettings` (`hubs`) holds the label key to group by (`region` when unset) and the release
   path. Hub lists are sorted in Go.

   `CreateHub` (by hand or from a join) checks only what it can without the hub: the key starts
   `vsk_` (else 27003; its ID and secret are not parsed), the URL as above (27004), the labels
   (27007) and the caller's hub labels (26017). It never calls the hub; only a join reaches it
   first. The record is added (27002 if the name is taken), then the Secret written; a failed
   Secret write deletes the record again. `UpdateHub` checks the same, and a new key replaces
   the Secret and forgets the known key end. `DeleteHub` deletes the Secret, forgets that hub's
   health, key end, trust issues and required groups on this replica, then deletes the record.
   It leaves the key on the hub, other replicas' in-memory entries for it (unused, since every
   read starts from the record), and All Hubs cache entries, which age out.
5. **Health.** Every 30s, on every replica, `CheckHubs` checks all hubs in parallel. `check`
   reads `GET /api/v1/system_info` with the key alone (10s). A hub is reachable only when it
   answers exactly 200 with a body that decodes as JSON into `SystemInfoResponse` (no field is
   required; `kubeVelaVersion` is read from `systemVersion.kubeVelaVersion`). Anything else is
   unreachable, with the error: 401 or 403 "the hub refused the portal's service key"; any other
   status, a 204 included, "the hub answered <status>"; a body that doesn't decode "the hub's
   system info could not be read: ..."; a transport failure the Go error's text. A reachable
   hub then has `lastSeen` set to the check's time, its key renewed and its trust checked
   (section 6); an unreachable one is neither renewed nor checked, and `record` keeps its
   `lastSeen` and last KubeVela version. Health lives in memory, per replica.
6. **Closed hubs.** Required groups learned in the trust check mark a hub closed to users outside
   them, by the rule in step 3. `MarkClosed` sets `closed` on each hub of a list for the user;
   `ClosedTo` refuses one hub with 403 26025, the hub's alias (or name) in the message and the
   groups only in the log. The hub list marks it, the picker hides it, and All Hubs leaves it
   out. A 403 26025 from a hub triggers a re-read at most every 10s per hub.
7. **What stays on the portal.** Auth, its own users, roles, permission sets, service keys,
   token integrations, customisation, system info, hubs and hub settings, All Hubs, releases,
   artifact registries, release watches, SCIM and its secrets and settings.
8. **Hub pages in the UI.** The UI reads `/hubs/<hub>` from the address and uses it as the router
   base, the API client's base (applied once, through axios) and the plugin loader's base. Sign-in
   and token refresh go to whoever served the page; hub pages ask the hub for its login type, Dex
   config and the user's permissions. Each hub's pages gate on that hub's own `/system_info`
   capabilities. Pages opened in the wrong mode say so instead of calling missing APIs. A refused
   hub shows one "Forbidden" page, keyed on 26018, 26020, 26023, 26025 or a 403 on `user_info`.

### Code

`pkg/server/interfaces/api/hub_forward.go` at 764a4728:

```go
var forwardedPrefixes = []string{"/api/", "/proxy/plugins/", "/public/plugins/"}

func (f *hubForwarder) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	name, rest, _ := HubPath(req.URL.Path)
	// Plugin files are public on a hub, as they are on the portal.
	public := strings.HasPrefix(rest, "/public/plugins/")
	var user string
	if !public {
		if !authTokenCheck(req, res) {
			return
		}
		user, _ = req.Context().Value(&apis.CtxKeyUser).(string)
	}
	hub, key, err := f.hubs.HubConnection(req.Context(), name)
	...
	var proof, limit, groups string
	if !public {
		if err := f.hubs.ClosedTo(req.Context(), name, user); err != nil { ... }
		if proof, err = f.identity.IdentityFor(req.Context(), user, service.KeyID(key)); err != nil { ... }
		if groups, err = f.identity.GroupsFor(req.Context(), user, service.KeyID(key)); err != nil { ... }
		if l := service.KeyLimitFrom(req.Context()); l != nil {
			if !l.ReachesHubs() {
				bcode.ReturnHTTPError(req, res, bcode.ErrServiceKeyAction)
				return
			}
			if limit, err = f.identity.LimitFor(req.Context(), l.Sets, l.Rules, service.KeyID(key)); err != nil { ... }
		}
	}
	...
	proxy := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.URL.Path, r.Out.URL.RawPath = rest, ""
			r.Out.Header.Del("Authorization")
			r.Out.Header.Del(ActAsHeader)
			r.Out.Header.Del(IdentityHeader)
			r.Out.Header.Del(JobHeader)
			r.Out.Header.Del(service.BackgroundHeader)
			r.Out.Header.Del(service.KeyLimitHeader)
			r.Out.Header.Del(service.GroupsHeader)
			r.Out.Header.Del("Cookie")
			if !public {
				r.Out.Header.Set("Authorization", "Bearer "+key)
				r.Out.Header.Set(IdentityHeader, proof)
				if limit != "" { r.Out.Header.Set(service.KeyLimitHeader, limit) }
				if groups != "" { r.Out.Header.Set(service.GroupsHeader, groups) }
				if job := service.JobTokenFrom(req.Context()); job != "" { r.Out.Header.Set(JobHeader, job) }
			}
		},
		ModifyResponse: func(r *http.Response) error {
			r.Header.Del("Set-Cookie")
			if r.StatusCode == http.StatusForbidden && refusedForGroups(r) {
				f.hubs.HubRefusedGroups(name)
			}
			return nil
		},
		...
	}
```

`pkg/server/domain/service/hub_health.go` at 764a4728:

```go
func (h *hubServiceImpl) CheckHubs(ctx context.Context) {
	entities, err := h.Store.List(ctx, &model.Hub{}, &datastore.ListOptions{})
	...
	want, err := h.TrustForHubs(ctx)
	...
	for _, e := range entities {
		name := e.(*model.Hub).Name
		wg.Add(1)
		go func() {
			defer wg.Done()
			health := h.check(ctx, name)
			if health.Reachable {
				if err := h.renewKey(ctx, name); err != nil { ... }
				if want != nil {
					if err := h.checkTrust(ctx, name, want); err != nil { ... }
				}
			}
			h.record(name, health)
		}()
	}
	wg.Wait()
}
```

### Rules

1. The forwarder strips the browser's `Authorization`, cookies and the `X-VelaUX-*` headers, then
   sets its own; and strips `Set-Cookie` from replies, so a hub can't set a cookie on the
   portal's origin.
2. The background marker is honoured only from a portal-scope key; from any other caller it
   would let a user spend the portal's share.
3. A key held to hub-management sets is refused at the forwarder; forwarded, the hub would make
   an account for it before refusing.
4. The portal's filter by required groups is pull and advisory: read in the health check,
   re-read after a groups refusal, stale harmlessly because the hub decides.
5. Hub lists are sorted in Go; the kubeapi store ignores sort by name.
6. The UI client applies its base once; applied per method and through axios it doubles, which
   stays hidden while the base is empty.
7. Pages opened by URL in the wrong mode say so, and the mode match is anchored; otherwise All
   Hubs pages from the sidebar say "This page belongs to a hub".
8. A refused hub is one page, not a toast per read; notifying per read looped to 82 calls.
9. Request helpers never throw on a refused call made with no options.
10. Cloud Shell can't run through the portal; it links out to the hub's own page, so a hub
    reachable only on an internal address needs a separate browser URL.
11. **Known gap:** `/hubs/<hub>/public/plugins/` is forwarded with no portal sign-in check and
    with no key or identity; only `/proxy/plugins/` carries them.
12. **Known gap:** header stripping is a fixed list; a new `X-VelaUX-*` header passes through
    until it is added.
13. **Known gap:** health keeps reachability, times, the KubeVela version, key end and trust
    issues; no VelaUX version and no capabilities. Hub pages read capabilities from the hub's
    own `/system_info` through the forwarder. All hubs are checked at once, with no bound.
14. **Known gap:** the portal hides a hub only for a missing group; a refused connector shows
    the hub and the hub answers 403 26018.
15. **Known gap:** plugin logos load from the root (`utils/icon.tsx` and `hubPath()` are not in
    the build), the hub picker sits in the top bar with no reachability badge, and webhook and
    Dex URLs on hub pages are still built from the browser's address (README Open Question 1).

---

## 8. All Hubs fan-out and cache

### Flow

```mermaid
sequenceDiagram
  participant B as Browser
  participant A as Portal All Hubs
  participant C as Hub read cache
  participant H as Each open hub
  B->>A: GET /api/v1/all/applications?limit=50
  A->>A: enabledUser: signed in and enabled
  A->>A: leave out hubs closed to the user
  par at most 25 at once
    A->>C: read(user, sign-in, limit, job, hub, path)
    alt fresh, or a failure under 30s old
      C-->>A: cached answer
    else stale, total age under 60s
      C-->>A: cached answer
      C->>H: refresh in the background
    else nothing usable
      C->>H: GET with key and identity, 15s
      H-->>C: answer, 429, or error
      C-->>A: answer
    end
  end
  A-->>B: page after at most 3s; hubs still out marked pending
```

1. The endpoints are `/api/v1/all/applications` and `/api/v1/all/{projects|clusters|definitions|addons}`,
   with `/api/v1/all/{resource}/{name}/versions/{id}` for one version's detail. They need only a
   signed-in, enabled user (`enabledUser`), since each hub decides what it returns.
2. Each hub read goes through `CallAs` with the hub's key, the user's identity, groups, limit and
   job token, as a forwarded call would. `CallAs` runs `ClosedTo` first, then sends the call; it
   maps a 429 to `HubBusyError`, a 403 with no VelaUX error or with 403 `ErrForbidden` to "your
   roles on this hub do not allow it", a 26025 to its message (and a trust re-read), and any
   other error body to its message. `eachHub` runs at most 25 reads at once; each has 15s.
3. `hubReadCache.read` (per replica) decides per key (`user, sign-in kind, key sets and rules,
   job hash, hub, path`):
   - `fresh=true` within 10s of the last good read is served from the cache;
   - a good answer under 30s old, or a failure under 30s old, is served;
   - a good answer under 60s total age is served and refreshed in the background, unless the
     hub asked to wait (`notBefore`);
   - a read already in flight for that key is shared;
   - otherwise the read is made and stored.
4. `RunRefresh` ticks every second: entries at least 30s old that someone used in the last 10
   minutes are refreshed in the background, those used in the last 45s (on screen) first,
   within the 25 slots. Background reads carry `X-VelaUX-Background`.
5. A 429 is `HubBusyError`, carrying the hub's `Retry-After` in seconds (a second when it gives
   none): a user's read waits once if that is at most 2s and tries again, else reports the hub
   busy; a background refresh keeps the last good answer and sets `notBefore`.
6. A read is paged only when it names `limit`. Above 500 it is taken as 500; below 1, not a
   number, a cursor that doesn't decode, or an `order` or `group` other than `name` is 400
   27009.
   Without `limit` the whole answer comes back unpaged; with `stream=true` the stream wins and
   nothing is paged. Paged reads wait at most 3s, list hubs not yet answered as `pending`, and
   let their reads finish into the cache under `context.WithoutCancel`. The cursor is
   base64url of the JSON `{"h": hub, "n": name}` (plus `"b": true` with `order=name`), so a
   late hub doesn't move earlier rows. Filters run on the portal, over what each hub answered:

   | Parameter | Matches |
   |---|---|
   | `q` | substring, any case, of name, alias or description (trimmed) |
   | `hubLabels` | hubs carrying every `key=value`, comma-separated; hubs are left out before any read |
   | `labels` | applications carrying every `key=value`, exactly; VelaUX's internal labels never count |
   | `health` | the application's `status.health` as the hub gives it, exactly, or `undeployed` where it gives none; empty or `all` is every one |

   The page's `health` counts are taken after `q` and `labels` and before `health`, so the chips
   always show every state.
7. Definitions and addons are grouped by name. A definition's version is the first 7 hex of
   sha256 over the canonical JSON (keys sorted, no spacing, numbers kept as the hub wrote them)
   of an object holding only the item's spec field from the hub's `/api/v1/definitions` list:
   whichever of `component`, `trait`, `policy`, `workflowStep` and `source` the item carries.
   An addon's version is its `version` field. The spec itself is fetched on demand. A
   definition release's `version` is meant to be the same 7-hex ID (section 9), but staging
   hashes the spec as given while this hashes the hub's typed re-marshal, so they agree only
   when the two are byte for byte the same once canonical (**Known gap**, reference.md section
   2.8).
8. `?stream=true` answers NDJSON, a hub per line, as hubs answer.
9. The cache is bounded by `--all-hubs-cache-size` (512 MiB), dropping the least recently used
   entries (not the one just kept or those in flight) until under the bound; entries older than
   60s and unused for 10 minutes go on each fill.

### Code

`pkg/server/domain/service/all_hubs.go` at 764a4728:

```go
func eachHub(n int, read func(i int)) {
	slots := make(chan struct{}, maxHubReads)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			read(i)
		}()
	}
	wg.Wait()
}

func (c *hubReadCache) read(ctx context.Context, key string, fresh bool, fetch func(context.Context) (json.RawMessage, error)) hubReadEntry {
	c.mu.Lock()
	now := c.now()
	if e, ok := c.entries[key]; ok && fresh && e.err == nil && now.Sub(e.at) < hubFreshEvery {
		fresh = false
	}
	if e, ok := c.entries[key]; ok && !fresh {
		e.used = now
		c.entries[key] = e
		age := now.Sub(e.at)
		switch {
		case e.err != nil && age <= hubReadFailedFor, e.err == nil && age <= hubReadFreshFor:
			c.mu.Unlock()
			return e
		case e.err == nil && age <= hubReadStaleFor:
			if !now.Before(e.notBefore) {
				c.backgroundLocked(key, fetch)
			}
			c.mu.Unlock()
			return e
		}
	}
	if done, busy := c.inflight[key]; busy && !fresh {
		... // wait for the in-flight read, share its answer
	}
	done := make(chan struct{})
	c.inflight[key] = done
	c.mu.Unlock()
	return c.fill(ctx, key, fetch, done, now)
}

func (c *hubReadCache) refreshDue(ctx context.Context) int {
	...
	for k, e := range c.entries {
		if now.Sub(e.at) >= hubReadRefreshAfter && now.Sub(e.used) <= hubReadKeepWarmFor && e.fetch != nil && !now.Before(e.notBefore) {
			due = append(due, k)
		}
	}
	onScreen := func(k string) bool { return now.Sub(c.entries[k].used) <= hubReadOnScreenFor }
	sort.Slice(due, func(i, j int) bool {
		if a, b := onScreen(due[i]), onScreen(due[j]); a != b { return a }
		return c.entries[due[i]].at.Before(c.entries[due[j]].at)
	})
	...
}
```

### Rules

1. The cache key holds everything that changes the answer: user, hub, path, the key's sets and
   rules, the job hash and the sign-in kind; a key without the job hash serves one job another
   caller's answer, and without the sign-in kind a password fallback reads an SSO answer.
2. A CI job's token rides into background refreshes too; refreshed without it, the cached answer
   becomes the service account's own.
3. All Hubs routes check the user is enabled on every call; the routes have no role check and the
   answers are cached, so a disabled user's unexpired sign-in would keep reading.
4. A slow hub never blocks a page; it is listed `pending` after 3s and its read carries on.
   Pages of hub groups, a k-way merge and a portal-side index were each uneven or cost N calls per
   page.
5. Definitions are compared by hash and never shipped whole; a page of 50 names fell from 67.6MB
   to 123KB.
6. The portal's own refreshes count in a rate-limit share of their own, so they cost no user's
   budget, and a busy hub keeps its last good answer.
7. The NDJSON stream is served only when `Accept` includes `application/json`; go-restful
   otherwise answers 406.
8. Reads run 25 at once; each hub is its own server, so a lower bound only slows large estates.
9. Paging is on the portal's cache, since what each user may see lives on each hub.

---

## 9. Releases and release watches

### Flow

```mermaid
stateDiagram-v2
  [*] --> staged: stage (dry run on every step)
  staged --> staged: deploy refused, 409 until conflicts are acknowledged
  staged --> deployed: deploy, step 0 applied cleanly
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

1. **Gate.** Releases need `EnableRollouts` (alpha, off) at start and the `releases` experimental
   feature switched on in Platform settings. Off, the routes answer 404 (27033 gate off, 27031
   switched off) and watches are paused.
2. **Path.** `HubSettings.ReleasePath` is a list of steps, each a name and `key=value` labels. A
   hub belongs to the first step whose labels it carries all of, and no later one.
3. **Stage.** A release is one of two shapes (`releaseOf`), 27013 for anything else:

   | Request | Kept as | `type` | `version` |
   |---|---|---|---|
   | `object`: a whole definition object; only `kind`, `metadata.name` and `spec` are read | `kind: definition` | from the object's `kind`: `ComponentDefinition` is `component`, `TraitDefinition` `trait`, `PolicyDefinition` `policy`, `WorkflowStepDefinition` `workflowstep` | the 7-hex All Hubs version of the spec (section 8, step 7) |
   | `install`: `kind` (`addon` or `crate`), `name` (a DNS label), `version`, `registry` (the hub-side registry name), `properties` (addons only) | `kind` and `type` both the install kind | the install kind | the tag as given |

   A request with both is refused. Staging needs a path (27016), gives the release a 12-hex ID,
   assigns hubs to steps, marks each hub `Skipped` if its KubeVela is unknown, unreadable or
   below 1.12 (major.minor, so prereleases count), adds an `in-flight/<id>` conflict for every
   other release of the same kind, type and name not done or stopped, and dry-runs every step as
   the staging user. The state is `staged`, step -1. Hubs that answer in the dry run keep
   `result` and `differs`; one that refuses keeps the reason as its error and becomes a
   `wont-apply` conflict.
4. **Hub side.** A definition goes to `PUT /api/v1/definitions/<name>` with
   `{type, spec, release: <release ID>}`, an install to
   `PUT /api/v1/release_installs/<kind>/<name>` with `{version, registry, properties, release}`,
   each with `?dryRun=true` when staging or checking.

   ```mermaid
   flowchart TD
     P[PUT from the portal] --> E{object on the hub?}
     E -- no --> N[result created; install: drift unreleased if the addon's or crate's own Application exists, made some other way]
     E -- yes --> D[differs: dotted paths where the hub's spec or properties and the release's differ, zero values left out]
     D --> Z{any paths?}
     Z -- no --> U[result unchanged]
     Z -- yes --> C[result changed]
     C --> R{release stamp on the hub's object?}
     R -- none --> DU[drift unreleased]
     R -- yes --> G{stamped digest equals the digest of what the hub holds now?}
     G -- no --> DC[drift changed, heldRelease names the stamp]
     G -- yes --> ND[no drift: an earlier release, untouched since]
   ```

   - **Definition** (`ApplyDefinition`). `type` maps to a kind as everywhere in VelaUX
     (`component`, `trait`, `policy`, `workflowstep`, `source`; anything else is refused). The
     spec replaces the hub's whole; labels and annotations stay the hub's. Every real apply
     naming a release then stamps the definition as the hub now holds it, unless the stamp
     already says so.
   - **Install** (`ApplyInstall`). The kind must be `addon` or `crate`, the name a DNS label,
     and `version` and `registry` set (27021). The hub then needs the kind's
     ComponentDefinition in `vela-system`, its KubeVela feature gate (`EnableAddonComponent` or
     `EnableCrateComponent`) on (both 27022), the named registry (27023), and the version
     readable from it the way KubeVela's component reads it (27034). The Application is
     `vela-system/portal-<kind>-<name>`: one component named `<name>` of type `<kind>` with
     properties `{<kind>: <name>, version, registry}` plus `properties` for an addon, and one
     policy `take-over` of type `take-over` with
     `{"rules":[{"selector":{"resourceTypes":["Application"]}}]}`, so it takes over the
     addon's or crate's own Application (`<kind>-<name>`) if something else made it. A dry run
     is a server-side dry run of the create or update, so the hub's admission webhook answers.
     An update that changes nothing, under the same release, writes nothing.
   - **Stamp.** Annotations `velaux.oam.dev/release` (the release ID) and
     `velaux.oam.dev/release-digest`. The digest is base64url, unpadded, of the first 12 bytes
     of sha256 over the JSON of the spec (definition) or the component properties (install),
     with zero values left out (empty strings, objects and lists, `false`, `0`, `null`). It is
     not the release's `version`.
   - **Answer** (`ApplyDefinitionResponse`): `result` is `created`, `changed` or `unchanged`;
     `differs` lists dotted paths such as `schematic.cue.template` (a whole value where it is not
     an object, so a list differs as one path); `heldRelease` is the stamp found; `drift` is
     `unreleased` or `changed`, set only when the request names a release and something
     differs, or (install) when it creates beside an Application made some other way.
5. **Conflicts.** Each is `drift/<hub>`, `in-flight/<id>` (step -1, every step) or
   `wont-apply/<hub>` (the hub's refusal). Acknowledging records who and when.
6. **Deploy and promote** (`advance`): deploy only from `staged` to step 0; promote from
   `deployed` to the next step, or from `failed` to the same step. The step's hubs are
   recomputed from current labels (`rejoin`), conflicts for that step and step -1 found again
   (acknowledgements kept by ID), and any unacknowledged one saves the release and answers 409
   27015. Then each hub is applied, 8 at once, as the user giving the go. Any hub error makes the
   release `failed`; the last step makes it `done`; otherwise `deployed`. In detail:
   - `rejoin` sets the target step's hubs to every hub whose labels place it in that step now
     (by the path the release was staged with). A hub already there keeps what it recorded
     (applied, by, result, error); a new one starts empty; one that has left is dropped. Each
     has `Skipped` worked out again. Other steps are not touched, so a hub relabelled into a
     step already done is never applied there.
   - The check is a dry run of the step plus the in-flight list (`inFlight`, other releases of
     the same kind, type and name that are neither done nor stopped). `refreshConflicts`
     replaces every conflict of the target step and of step -1 with what was found, keeping the
     acknowledgement of any whose ID was found before, so drift found again on the same hub
     stays acknowledged. Conflicts of other steps stay as they were.
   - `applyStep` calls every hub of the step that is not skipped, including hubs applied by an
     earlier try; an unchanged hub answers `unchanged` and writes nothing. A refusal on the real
     apply is the hub's error, never a conflict. A refusal in a dry run (staging, or the check
     before applying) is a `wont-apply/<hub>` conflict with the reason. That covers the
     portal's own refusals as much as the hub's: `CallAs` refuses a hub the stager's groups
     are shut out of (26025, `ClosedTo`) before calling it.
   - `stepFailed` is any hub of the step with an error. A skipped hub is never called, so it
     does not fail the step by being skipped.
7. **Stop** ends a release that is not done or stopped.
8. **Watches.** Only the replica holding Lease `<lock-name>-release-watches` in `vela-system`
   polls (15s lease, 10s renew, 2s retry). Every 30s it checks each watch whose interval
   (default 5 minutes, at least 1) has passed, one at a time: list tags at
   `<registry host>/<prefix>/<repository>` with the registry Secret's credentials, pick the
   newest semver tag above `LastVersion` within `Range` (prereleases only when a range is set),
   find a release another replica already staged for it or stage one as the watch's `runAs`
   service account, and record `LastVersion`, `LastRelease`, `LastChecked` and `LastError`.
   Deploying stays with people. In detail:
   - `<prefix>` is the path of the artifact registry's URL (empty for a bare host).
     `repository` defaults to the watch's `artifact`.
   - `newestTag` parses each tag with Masterminds semver, so a `v` prefix is taken; tags that
     don't parse are skipped. With no range, prereleases are skipped. The highest version wins;
     between two tags of equal version (`1.2.0` and `v1.2.0`) the first listed is kept.
   - `staged` lists the releases whose `watch` is this watch's name and takes one with the same
     version, artifact name and kind.
   - `StageWatchedRelease` is staging as step 3 does, as the watch's `runAs` account, with the
     watch's name recorded on the release (`watch`); `StageRelease` is the same with none.
   - `stageRequest` is an install: kind, `name` the artifact, the version, `registry` the
     watch's `hubRegistry`, and the watch's `properties`.
   - A failure to read tags or to stage is kept in `LastError` (and logged); `LastVersion` moves
     only on a stage, so the next check tries the same version again.
   - Watches poll only while the `releases` experimental feature is on.

### Code

`pkg/server/domain/service/release.go` at 764a4728:

```go
func (r *releaseServiceImpl) advance(ctx context.Context, user, id string, deploy bool) (*apisv1.Release, error) {
	if _, busy := r.running.LoadOrStore(id, true); busy {
		return nil, bcode.ErrReleaseNotReady
	}
	defer r.running.Delete(id)
	release, err := r.get(ctx, id)
	...
	var target int
	switch {
	case deploy && release.State == apisv1.ReleaseStaged:
		target = 0
	case !deploy && release.State == apisv1.ReleaseDeployed:
		target = release.Step + 1
	case !deploy && release.State == apisv1.ReleaseFailed:
		target = release.Step
	default:
		return nil, bcode.ErrReleaseNotReady
	}
	if err := r.rejoin(ctx, release, target); err != nil {
		return nil, err
	}
	inFlight, err := r.inFlight(ctx, release)
	...
	release.Conflicts = refreshConflicts(release.Conflicts, target, append(inFlight, r.applyStep(ctx, user, release, target, true)...))
	for _, c := range release.Conflicts {
		if c.AcknowledgedBy == "" && (c.Step == target || c.Step == -1) {
			if err := r.Store.Put(ctx, release); err != nil {
				return nil, err
			}
			return nil, bcode.ErrReleaseConflicts
		}
	}
	r.applyStep(ctx, user, release, target, false)
	release.Step = target
	switch {
	case stepFailed(release.Steps[target]):
		release.State = apisv1.ReleaseFailed
	case target == len(release.Steps)-1:
		release.State = apisv1.ReleaseDone
	default:
		release.State = apisv1.ReleaseDeployed
	}
	...
}

func releaseSkip(hub apisv1.HubBase) string {
	if hub.Health == nil || hub.Health.KubeVelaVersion == "" {
		return "KubeVela version not known yet: the hub has not answered"
	}
	v := hub.Health.KubeVelaVersion
	var major, minor int
	if _, err := fmt.Sscanf(strings.TrimPrefix(v, "v"), "%d.%d", &major, &minor); err != nil {
		return "KubeVela " + v + " is not a version rollouts can read"
	}
	if major < 1 || (major == 1 && minor < 12) {
		return "KubeVela " + v + "; rollouts need 1.12 or later"
	}
	return ""
}
```

`pkg/server/domain/service/release_watch.go` at 764a4728:

```go
func (s *releaseWatchServiceImpl) check(ctx context.Context, w *model.ReleaseWatch) error {
	now := s.clock()
	w.LastChecked, w.LastError = &now, ""
	tags, err := s.tags(ctx, w)
	if err != nil {
		w.LastError = "reading the registry: " + err.Error()
		return s.Store.Put(ctx, w)
	}
	...
	version := newestTag(tags, constraint, w.LastVersion)
	if version == "" { return s.Store.Put(ctx, w) }
	release, err := s.staged(ctx, w, version)   // already staged by another replica?
	if err == nil && release == nil {
		release, err = s.Releases.StageWatchedRelease(ctx, w.RunAs, w.Name, s.stageRequest(w, version))
	}
	if err != nil {
		w.LastError = "staging " + version + ": " + err.Error()
		return s.Store.Put(ctx, w)
	}
	w.LastVersion, w.LastRelease = version, release.ID
	return s.Store.Put(ctx, w)
}
```

### Rules

1. Each step runs as whoever gives the go; a stored credential to run later steps unattended
   would let the portal act on hubs with nobody asking.
2. The view ceiling keeps portal-signed admins from writing, so releases need a provider-proven
   caller (an SSO user, or a CI job a hub pins) or a hub whose portal roles are `all`.
3. The drift stamp lives on the hub's object (`velaux.oam.dev/release`, `release-digest`), so
   drift survives a portal rebuild; conflict IDs are `kind/hub`, so acknowledgements survive a
   re-check.
4. The install dry run is server-side, so the hub's KubeVela webhook answers at staging, and it
   first checks the named registry serves the version (27034); the webhook dry run doesn't
   resolve versions, so a missing version would stage as "Would change".
5. Hubs below 1.12, or whose version isn't known, are skipped and never called, and rechecked at
   each step; calling them first let a release reach a 1.11 hub.
6. A hub refuses a release install while KubeVela's addon or crate component gate is off (27022).
7. KubeVela 1.12 pulls `oci://` addon registries over TLS only, so a hub can't install from a
   plain-HTTP OCI registry; the portal may read one only on loopback.
8. Watches stage as a service account and never deploy; deploying is a person's decision.
9. An install dry run needs only `addon:detail` or `definition:detail`. A definition dry run
   needs `definition:apply`, the same as the real apply (one filter, `CheckPerm("definition",
   "apply")`, dry run or not), since its diff shows the spec. `update` implies `apply`, so a role
   with `update` passes; a role granted `apply` alone passes too.
10. The UI says "Rollouts"; the API, types and RBAC say "release", since an Application already
    has a canary "rollout".
11. **Known gap:** the guard against moving one release twice at once (`running sync.Map`) is per
    replica; two replicas can move the same release together. Proposed, not agreed: deploy,
    promote, stop and acknowledge hold a store-row lease named `release-<release ID>` through
    `holdLease` (as `scim-writes` does), with a 10 minute life (a step of 50 hubs at 8 at once and
    15s each needs under 2 minutes) and no wait: a held lease answers at once with a new
    `ErrReleaseBusy`, 409, 27035, "another VelaUX replica is moving this release; try again
    shortly", which also replaces the per-replica 27012 for a busy release. Staging takes no lease,
    since it makes a new release.
12. **Known gap:** definition releases go to `PUT /api/v1/definitions/{name}`, which has no
    `EnableRollouts` check, so a hub without the gate accepts them; only
    `/api/v1/release_installs/*` is gated. Proposed, not agreed: that route takes the same
    `rolloutsGate` filter after `authCheckFilter`, so such a hub answers 404, 27033, "Rollouts is
    an experimental feature that is not enabled; start VelaUX with
    --feature-gates=EnableRollouts=true", and the portal shows it as a Won't apply conflict at
    staging. Nothing else calls the route (it was added for releases), and the route golden is
    unchanged, since it records permissions, not gates.
13. **Known gap:** a watch stages only the newest tag above the last one; tags in between are
    skipped.
14. **Known gap:** with every hub in a step skipped, promote moves to that step with nobody
    applied.
15. **Known gap:** staging takes JSON only; a definition in CUE (`vela def`) format is refused.
16. **Known gap:** `rejoin` keeps a hub's recorded error when it marks the hub skipped, and
    `stepFailed` reads errors only, so a hub that failed a try and is skipped on the retry (its
    version now unreadable) keeps the step failed until it answers again.

---

## 10. SCIM

### Flow

1. Each VelaUX serves SCIM 2.0 at `/scim/v2`, authenticated by a SCIM secret `vsc_<id>_<secret>`
   (sha256 at rest, at most two live, 32003; expiry in the future, 32004). A SCIM secret is
   refused everywhere else (32006). Errors under `/scim/v2` are SCIM error bodies.
2. A hub whose trust has an issuer or a portal key refuses to make new SCIM secrets (409 32005);
   the provider is pointed at the portal instead. A secret made before the hub joined keeps
   working.
3. Every SCIM write (user create, replace, patch, delete; group create, replace, patch, delete;
   settings) takes the `scim-writes` lease first (section 11). Busy after 20s is 503 32008.
4. **Users.** The wire format (filters, PATCH paths, attribute names, discovery documents,
   paging) is in [scim.md](scim.md); this step is what a call does to VelaUX's users.
   - **Create.** `userName` and an email are required (400 `invalidValue`). The user is found
     by `externalId`, then by email (case-insensitive, masked users never match). A found user
     the provider already manages and hasn't deleted is 409 `uniqueness`; any other found user
     (made by hand, by sign-in, or deleted by the provider earlier) is adopted: marked
     `Provisioned`, `ScimDeleted` cleared, and saved as below. A user not found is made as
     `scim-<12 random hex>`, drawn again until no user holds the name (`newUserID`), with the
     platform roles and default projects a Dex newcomer gets (`DexUserDefaultPlatformRoles`,
     `DexUserDefaultProjects`).
   - **Save** (create, replace and patch alike). Email must be no other unmasked user's (409
     `uniqueness`). `userName` goes to `ScimUserName`, `externalId` to `ExternalID`. The alias
     is `displayName`; failing that `name.formatted`, then `name.givenName` and
     `name.familyName` joined, marked `AliasFromName`; failing all, the alias stays (a replace
     clears it). Personal details are kept only as the settings allow (step 6). The user name
     never changes.
   - **Active.** On create, `active: false` makes the user disabled. Afterwards
     `active: false` is `DisableUser`, which raises `TokenGeneration`, so every session and
     refresh token of the user ends at once (12013); `active: true` enables them, and they sign
     in again. Disabling the last admin who can sign in is 400 `mutability`.
   - **Delete** disables the user first (the same refusal for the last admin), then marks
     `ScimDeleted`, then by `onDelete`: `keep` leaves the details, `clear` (the default) clears
     the personal details, `mask` clears them and masks alias and email (`J*** M***`,
     `j***@example.com`) with `Masked` set. Then the user leaves every SCIM group. The user
     record stays, so their name keeps owning what they made.
   - SCIM reaches only users with `Provisioned` set, not deleted, and not service accounts.
5. **Groups.** SCIM groups (`vela_scim_group`) hold members by user name. After each group write
   every member added or removed is synced (`syncMembers`): their SCIM groups become the names
   of the groups that hold them, `Groups` is recomputed (sign-in groups, then SCIM groups not
   among them), and roles follow:
   - platform roles from the platform-role mapping (section 12), through
     `syncGroupPlatformRoles`, so roles given by hand stay;
   - project roles from the group mappings, recorded as group-given (`ProjectUser.GroupRoles`),
     so leaving a group takes them away and roles given by hand stay; a membership left with no
     role at all is deleted.

   The sync runs with zero groups too, so leaving the last group takes everything group-given.
   A group write or delete that would leave no admin able to sign in is 400 `mutability`.
6. **Personal details.** `SystemInfo.Scim`: `storeDetails` (off by default), `fields`
   (`givenName`, `familyName`, `formatted`, `title`, `department`) and `onDelete` (`keep`,
   `clear` by default, `mask`). The advertised schema follows the settings.
7. **Through the portal.** Each forwarded call carries the user's groups as a signed token for
   that hub (section 5).

### Code

`pkg/server/domain/service/scim_users.go` at 764a4728:

```go
const scimLease = "scim-writes"

func (s *scimServiceImpl) turn(ctx context.Context) (context.Context, func(), error) {
	times := s.lease
	if times == (leaseTimes{}) {
		times = defaultLease
	}
	held, release, err := holdLease(ctx, s.Store, scimLease, times)
	if errors.Is(err, errLeaseBusy) {
		return nil, nil, bcode.ErrScimBusy
	}
	return held, release, err
}
```

### Rules

1. SCIM reaches only users it made or adopted; otherwise it can patch any local user, admin
   included.
2. Users are found by `externalId` before email, and emails are unique; Entra's
   change-email-then-recreate otherwise makes `name-2` to `name-5`.
3. SCIM writes take turns through the store lease; concurrent writes lose members and make
   duplicate users.
4. Removing a group member and deleting a group keep the last admin who can sign in; a provider
   can otherwise lock everyone out.
5. Group-given project roles are recorded and removed on leaving, and the sync runs with zero
   groups; otherwise leaving the last group keeps everything.
6. A role update replaces `userRoles` whole, group-given roles included; a writer that sends only
   the roles it knows wipes the rest (an admin was lost this way).
7. Router errors under `/scim/v2` go through the container's `ServiceErrorHandler` as SCIM
   bodies; a catch-all route turns 405s into 406s.
8. A SCIM secret is its own `vsc_` credential, not a service key; it must never reach the REST
   API, and a key must never reach SCIM.
9. Personal details are off unless switched on, field by field, and a delete clears them by
   default; a directory sync otherwise copies personal data nobody asked for.
10. kubeapi index values are valid label values, so emails over 63 characters or with `+` are
    hashed, and a value spelled like a hash is hashed too (`h-<40 hex>`).
11. **Known gap:** `ErrScimBusy` carries no `Retry-After`; providers retry on their own schedule.

---

## 11. Running several replicas

### Flow

A VelaUX, hub or portal, runs as several replicas on one store. What must happen once goes
through the store's add-if-absent, which every store driver lets one caller win; one loop runs on
a leader; the rest runs on every replica.

| Write or loop | How replicas agree |
|---|---|
| SCIM writes | Lease record `scim-writes`: 30s, work under a deadline of two thirds of that, 20s wait then 503 |
| An ended lease | Taken over by whoever first adds `<name>-takeover-<token>` (1h), deleting the lease only if its token is unchanged |
| The install's first record | Claim record `install` (ends 9999-01-01) carries the install ID; every replica makes the install under it; reads take the lowest install ID |
| Key rotation | Successor ID derived from the old key's (section 2) |
| Joining a hub | Join token claimed by delete (section 6) |
| A portal visitor's user | Name derived from the email; a lost add takes the winner's record (section 5) |
| A service-account copy | Lost add re-reads the record (section 5) |
| The portal signing key | Secret create; `AlreadyExists` reads the other replica's |
| A generated TLS Secret | Secret create; `AlreadyExists` serves the other replica's |
| Release watches | Leader by Lease `<lock-name>-release-watches` (client-go leader election) |
| Hub's own controllers | Leader by Lease `apiserver-lock`, as before |
| Per replica | Rate limits, All Hubs cache, hub health and key renewal, the local-hub token keeper, the installed integrations loop, the hub's 10s trust cache, the 2h groups memory, verifier caches, the release `running` guard |

On start, `InitData` reruns whole up to five times with jittered backoff, since two replicas
starting together clash. On SIGTERM in-flight requests get 20s inside a 25s wait.

### Code

`pkg/server/domain/service/lease.go` at 764a4728:

```go
func holdLease(ctx context.Context, store datastore.DataStore, name string, times leaseTimes) (context.Context, func(), error) {
	token := utilrand.String(16)
	waitUntil := time.Now().Add(times.wait)
	for {
		expires := time.Now().Add(times.ttl)
		err := store.Add(ctx, &model.Lease{Name: name, Token: token, ExpiresAt: expires})
		if err == nil {
			held, cancel := context.WithDeadline(ctx, expires.Add(-times.ttl/3))
			return held, func() {
				cancel()
				releaseLease(context.WithoutCancel(ctx), store, name, token)
			}, nil
		}
		if !errors.Is(err, datastore.ErrRecordExist) {
			return nil, nil, err
		}
		if err := takeOverEnded(ctx, store, name); err != nil {
			return nil, nil, err
		}
		if time.Now().After(waitUntil) {
			return nil, nil, errLeaseBusy
		}
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-time.After(time.Duration(20+rand.Intn(60)) * time.Millisecond):
		}
	}
}
```

`takeOverEnded` clears an ended lease once: the replica that adds the claim record
`<name>-takeover-<token>` deletes the lease if its token is unchanged, then deletes ended claims.
`releaseLease` deletes the lease only while the token is still the holder's.

`pkg/server/domain/service/system_info.go` at 764a4728:

```go
	// Replicas starting together each claim the install with an ID of their
	// own; the store lets one claim in, and every replica makes the install
	// under that claim's ID, which the store lets one make.
	claim := &model.Lease{Name: installClaim, Token: rand.String(16), ExpiresAt: never}
	if err := u.Store.Add(ctx, claim); errors.Is(err, datastore.ErrRecordExist) {
		if err := u.Store.Get(ctx, claim); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	info := &model.SystemInfo{}
	info.InstallID = claim.Token
	...
	if err := u.Store.Add(ctx, info); err != nil && !errors.Is(err, datastore.ErrRecordExist) {
		return nil, err
	}
	return u.stored(ctx)
```

`pkg/server/portal_leader.go` at 764a4728:

```go
var portalLeaseTiming = leaseTiming{Lease: 15 * time.Second, Renew: 10 * time.Second, Retry: 2 * time.Second}

func leadReleaseWatches(ctx context.Context, lock resourcelock.Interface, timing leaseTiming, run func(context.Context)) {
	for ctx.Err() == nil {
		elector, err := leaderelection.NewLeaderElector(leaderelection.LeaderElectionConfig{
			Lock:            lock,
			LeaseDuration:   timing.Lease,
			RenewDeadline:   timing.Renew,
			RetryPeriod:     timing.Retry,
			ReleaseOnCancel: true,
			Callbacks: leaderelection.LeaderCallbacks{
				OnStartedLeading: func(ctx context.Context) {
					klog.Infof("polling release watches as %s", lock.Identity())
					run(ctx)
				},
				OnStoppedLeading: func() {},
			},
		})
		...
		elector.Run(ctx)
	}
}
```

### Rules

1. Once-only writes go through the store's add-if-absent; earliest-`CreateTime`-wins fails
   because the time is stamped before the commit, and `resourceVersion` exists on kubeapi only.
2. The install claim ends at 9999-01-01, not the zero time, since MySQL keeps no zero time.
3. MongoDB's `Add` inserts with `_id` set to the primary key, so a duplicate is refused; a
   get-then-insert with no unique index lets two adds in, and the lease depends on it.
4. List fields carry a serializer for MySQL and Postgres (`GroupPlatformRoles`, `ReleasePath`),
   or the server won't start; a schema guard test parses every model. SQL `Put` writes zero
   values too (`Select("*").Omit("CreateTime")`), or a trust can't be revoked.
5. SCIM work stops before its lease can be taken over (deadline at two thirds of the lease), so
   two replicas never write at once.
6. Release watches run on one replica by Lease, and the portal's Role grants that Lease by name;
   with no Lease granted, no replica polls.
7. Rate limits are per replica; a caller reaching three replicas gets up to three times the
   limit, so limits are set for one replica.
8. **Known gap:** every portal replica runs its own health loop, so each may try to rotate a hub
   key; the derived successor ID makes all but one fail with 26007, which is logged.
9. **Known gap:** the release `running` guard is per replica (section 9).

---

## 12. Sign-in

Every VelaUX, hub or portal, signs people in the same way. The portal needs SSO for identities a
hub can verify (section 5), and an install needs to set sign-in without anyone clicking through
Platform settings. These changes ship in the same merge, but most are outside this KEP's scope: build.md lists the
sign-in hardening (`--sso`, `--disable-password-login`, `--public-url`, `--init-admin-secret`, the password sign-in
switch, login set by the install) as work to leave out. They are described here because the portal's sign-in relies
on parts of them. build.md, "Sign-in: which pieces KEP-2.31 keeps", lists each piece below as keep or leave out;
build only the ones it keeps.

### Flow

1. **Sign-in kinds.** A session is one of two kinds, carried in every access and refresh token
   as the `via` claim, with the time it signed in as `signedInAt`:

   | Constant | Value | Meaning |
   |---|---|---|
   | `model.SignInPassword` | `password` | VelaUX's own password, or Dex's password database (connector `local`) |
   | `model.SignInSSO` | `sso` | any other Dex connector |

   A token without `via` counts as `password`; without `signedInAt`, its `nbf` is used. The
   user record keeps how they last signed in, `User.SignIn`: `password`, or `sso:<connector>`
   (for example `sso:github`). Dex's connector is read from the ID token's `sub` (section 5).
2. **Install flags.** `--sso`, `--disable-password-login` and `--public-url` set the login mode
   at every start (`LoginMode`), overriding Platform settings:

   | `--sso` | `--disable-password-login` | Mode | Login type | `SSOOnly` |
   |---|---|---|---|---|
   | not given | not given | `""`, Platform settings decide | as stored | as stored |
   | `false` | any | `local` | `local` | false |
   | `true` | not given or `false` | `dex` | `dex` | false |
   | `true` | `true` | `sso-only` | `dex` | true |

   `Validate` refuses `--disable-password-login` without `--sso`, and `--sso` without
   `--public-url` (the address Dex sends users back to). With a mode set, start-up
   (`applyInstallLogin`) writes the login type and `SSOOnly`, and for `dex` and `sso-only`
   writes the Dex config with the connectors found, `--public-url` as the address, and the
   admins' passwords only while password sign-in is allowed. No Dex connector stops the start.
   Moving to `sso-only` ends every password session (step 5). `loginSetByInstall` in
   `/api/v1/system_info` is true whenever a mode is set; Platform settings then refuse to change
   the login type, and the password switch refuses outright, both with 400 12018.
3. **Signing in** (`POST /api/v1/auth/login`, rate-limited as section 2, step 12). The handler
   is Dex when the login type is `dex` or the request carries only a code, else local. Then:

   ```mermaid
   flowchart TD
     L[login request] --> H{handler}
     H -- local --> PW[check name and password, refuse service accounts]
     H -- dex --> DX[exchange code, verify ID token, find user by email then by sub, or make one]
     DX --> GR[sync platform roles and project roles from the token's groups]
     PW --> DIS{disabled or service account?}
     GR --> DIS
     DIS -- yes --> X1[refused 14012 or 14013]
     DIS -- no --> K[on a portal: keep the Dex tokens, section 5]
     K --> SO{SSOOnly and the sign-in is password?}
     SO -- yes --> X2[400 12016]
     SO -- no --> T[issue access token 1h and refresh token 24h, with via and signedInAt]
   ```

   A Dex newcomer is named from the lower-cased `sub`, gets `DexUserDefaultPlatformRoles` and
   joins `DexUserDefaultProjects`. A Dex user whose groups grant `admin` gets the default
   project, target and env while there is no project at all, as the setup page gives the first
   admin.
4. **Every authenticated request** and every refresh checks the session (`SessionAllowed`): a
   `password` session that signed in before `PasswordSessionsEndedAt` while `SSOOnly` is on is
   401 12017. Tokens also end on a raised `TokenGeneration` (12013), which sign-out, disabling a
   user and SCIM deactivation do. A refresh carries `via` and `signedInAt` forward, so a session
   keeps its kind and start however often it refreshes.
5. **Switching password sign-in** (`PUT /api/v1/system_info/password_sign_in`,
   `{allowed, endSessions}`):
   - refused with 12018 when the install sets the mode;
   - `allowed: false` needs login type `dex` (else 12014) and an enabled admin whose
     `User.SignIn` starts `sso:` (else 12015), so someone can still sign in as admin;
   - with login type `dex`, the Dex config is rewritten with password sign-in on or off and the
     admins' passwords in it only while allowed (Dex refuses a password entry with no hash);
   - `SSOOnly` becomes `!allowed`. `allowed: true` clears `PasswordSessionsEndedAt`.
     `allowed: false, endSessions: true` sets it to now, so every password session already
     signed in is refused from its next call (12017). `allowed: false, endSessions: false`
     leaves it, so those sessions keep working until they stop refreshing.

   While `SSOOnly` is on, a password sign-in is 12016, and so is a Platform settings change to
   any login type but `dex`. The last-admin checks (deleting, disabling, SCIM) then count only
   admins who last signed in through SSO.
6. **First admin.** `--init-admin-secret <namespace>/<name>` names a Secret with keys
   `username`, `password` and `email`. At start, while there is no person (service accounts and
   portal visitors with no role don't count), VelaUX makes that admin with the default project,
   target and env. A bad name, password (8 to 16 characters with a letter and a number) or email,
   or a missing Secret, is logged and nobody is made. With the flag set, or with mode `dex` or
   `sso-only`, `/api/v1/auth/admin_configured` always says configured, so the setup page is never
   offered: the first admin comes from the Secret or the identity provider.
7. **Platform roles from groups.** The platform-role mapping is the `platformRoles` key of the
   ConfigMap in `vela-system` that `--platform-roles-configmap` names, or of the group mappings
   ConfigMap (`--rbac-configmap`, default `velaux-rbac-cm`) when that flag is empty. The chart
   always sets it: `velaux-platform-roles` on a hub, `velaux-portal-platform-roles` on a portal,
   from the `platformRoles` value. The install owns it; the UI writes only the `groups` key.
   Its value is a YAML map of group to platform roles:

   ```yaml
   platformRoles: |
     platform-admins: [admin]
     auditors: [audit-viewer]
   ```

   `PlatformRolesFor(groups)` is the union of the roles the user's groups map to, and whether
   the key exists at all. At a Dex sign-in the groups are the token's `groups`, or the user's
   `Groups` (sign-in and SCIM together) when they have SCIM groups. When the key exists,
   `syncGroupPlatformRoles` runs:
   - roles given by hand are the user's `UserRoles` not in `GroupPlatformRoles`, and stay;
   - the granted roles not among them are added, and that list becomes `GroupPlatformRoles`;
   - a role in the old `GroupPlatformRoles` that no group grants any more is dropped, and
     logged.

   So a sign-in both adds and removes roles, but only roles it gave. A role an admin gives by
   hand that a group also grants counts as given by hand. A missing key changes nothing, and a
   key that doesn't parse is logged and changes nothing.
8. **Project roles from groups.** `SyncUserGroupMappings` reads the `groups` key of the group
   mappings ConfigMap (group to `{project, role}` list) and, for each project, sets the
   membership's roles to those given by hand (not in `ProjectUser.GroupRoles`) plus those the
   groups grant now, recording the latter as `GroupRoles`. A project the groups newly grant
   gets a membership; a membership left with no role is deleted; a project that doesn't exist
   is skipped. With no groups it still runs, so leaving every group takes every group-given
   role. A sync error is logged and never fails the sign-in.

### Code

`pkg/server/domain/service/authentication.go` at 764a4728:

```go
func (a *authenticationServiceImpl) Login(ctx context.Context, loginReq apisv1.LoginRequest) (*apisv1.LoginResponse, error) {
	...
	userBase, err := handler.login(ctx)
	if err != nil {
		return nil, err
	}
	if userBase.Disabled {
		return nil, bcode.ErrUserDisabled
	}
	if userBase.Service {
		return nil, bcode.ErrServiceAccountSignIn
	}
	if dex, ok := handler.(*dexHandlerImpl); ok && a.PortalIdentityService != nil {
		if err := a.PortalIdentityService.KeepLogin(ctx, userBase.Name, dex.token); err != nil {
			klog.Warningf("keeping %q's sign-in for reading hubs: %s", userBase.Name, err.Error())
		}
	}
	if sysInfo.SSOOnly && handler.via() == model.SignInPassword {
		return nil, bcode.ErrPasswordSignInOff
	}
	...
	accessToken, refreshToken, err := a.issueTokens(user, session{via: handler.via(), signedInAt: time.Now().Unix()})
	...
}

func (a *authenticationServiceImpl) SessionAllowed(ctx context.Context, claims *model.CustomClaims) error {
	info, err := a.SysService.Get(ctx)
	if err != nil {
		return err
	}
	if info.SSOOnly && claims.SignedInVia() == model.SignInPassword && claims.SignInTime() < info.PasswordSessionsEndedAt {
		return bcode.ErrPasswordSessionEnded
	}
	return nil
}
```

`pkg/server/domain/service/group_mapping.go` at 764a4728:

```go
func syncGroupPlatformRoles(user *model.User, granted []string) {
	roles, fromGroups := groupPlatformRoles(user, granted)
	for _, role := range user.GroupPlatformRoles {
		if !slices.Contains(fromGroups, role) {
			klog.Infof("user %s no longer holds platform role %s through their groups", user.Name, role)
		}
	}
	user.UserRoles, user.GroupPlatformRoles = roles, fromGroups
}

func groupPlatformRoles(user *model.User, granted []string) (roles, fromGroups []string) {
	var byHand []string
	for _, role := range user.UserRoles {
		if !slices.Contains(user.GroupPlatformRoles, role) {
			byHand = append(byHand, role)
		}
	}
	roles = byHand
	for _, role := range granted {
		if !slices.Contains(byHand, role) {
			roles = append(roles, role)
			fromGroups = append(fromGroups, role)
		}
	}
	return roles, fromGroups
}
```

`handler.via()` is `password` for the local handler and for Dex's `local` connector, else `sso`.
`KeepLogin` writes the `velaux-login-*` Secret on a portal and does nothing on a hub.

### Rules

1. A session's kind and start are claims in its tokens, carried through every refresh; read from
   the user record instead, a later SSO sign-in would let an ended password session back in.
2. Ending password sessions is a time cut-off, not a generation bump; raising every user's
   generation would also sign out the SSO sessions the switch is meant to keep.
3. Password sign-in can be switched off only by an admin who can still sign in through SSO;
   otherwise the switch locks every admin out.
4. Dex's own password database counts as password sign-in; otherwise switching passwords off
   leaves them on through Dex. The admins' passwords leave the Dex config while it is off.
5. Settings the install sets are refused through the API (12018), not overwritten at the next
   start; a change that reverts on restart reads as a bug.
6. Group-given roles are recorded apart from roles given by hand (`GroupPlatformRoles`,
   `ProjectUser.GroupRoles`), so a sync takes away only what a sync gave; syncing the whole list
   wipes hand-given roles, and adding only never takes a role away.
7. The install owns the platform-role mapping in its own ConfigMap, and the UI writes only the
   `groups` key; a group granting `admin` is an install decision, not a form field.
8. With an init admin Secret or an SSO install the setup page is never offered; otherwise the
   first visitor to a fresh install becomes its admin.
9. **Known gap:** a portal keeps the Dex tokens even for a sign-in that `SSOOnly` then refuses,
   and keeps them after sign-out; only deleting the user deletes them.
10. **Known gap:** `endSessions: false` leaves password sessions working for as long as they keep
    refreshing, since a refresh issues a new 24h refresh token.

# KEP-2.31 reference: the contract as built

This page is the exact contract of VelaUX across many hubs as it was built and merged upstream: velaux commit
`764a4728` (kubevela/velaux#1031, squashed onto `3d8c4ec8`, merged 2026-12-07). It lists the datastore models, the REST
API, every setting (flags, env vars, feature gates, chart values, headers, token formats, Kubernetes objects and RBAC),
the timeouts and limits, and the error codes, each with the file that defines it. Read with the KEP, it is enough to
rebuild the same API, behaviour and messages on a velaux without this feature. Paths are relative to the velaux repo
root unless they name the catalog. The catalog addons live on catalog branch `feat/velaux-narrow-role` at `75f1eb2f`,
which is **not merged** and has no PR; upstream catalog has no `velaux-portal` addon and no portal content in
`addons/velaux`. Where the code differs from what a reader would expect, a line says so. Claims not checked against
the code are marked "unverified".

The same merge also carries work that is not KEP-2.31 (config distribution, defkit, addon plans and upgrades,
definition redirects, the application list). This page leaves that out except where it touches the feature.

## 1. Datastore models

`tableNamePrefix` is `vela_` (`pkg/server/domain/model/model.go:30`). The kubeapi datastore stores records under
`ShortTableName()`. Every model embeds `BaseModel` (create and update times).

### 1.1 Tables

| Model | File | TableName | Short name | Primary key | Index fields | Served on |
|---|---|---|---|---|---|---|
| `ServiceKey` | `pkg/server/domain/model/service_key.go` | `vela_service_key` | `svk` | `ID` | `id`, `scope` (when set) | hub, portal |
| `PermissionSet` | `pkg/server/domain/model/permission_set.go` | `vela_permission_set` | `permission_set` | `Name` | `name` | hub, portal |
| `PermissionSetGrant` | `pkg/server/domain/model/permission_set.go` | `vela_permission_set_grant` | `permission_set_grant` | `ID` | `id`, `set` (subjects and `*` are not label-safe, so not indexed) | hub, portal |
| `MachineAccess` | `pkg/server/domain/model/token_integration.go` | `vela_machine_access` | `machine_access` | `Name`, always `machine-access` | `name` | hub, portal |
| `TokenIntegration` | `pkg/server/domain/model/token_integration.go` | `vela_token_integration` | `token_integration` | `Name` | `name` | hub, portal |
| `LastUse` | `pkg/server/domain/model/last_use.go` | `vela_last_use` | `last_use` | `Name` = `<kind>-<id>` | `name`, `kind` | hub, portal |
| `PortalTrust` | `pkg/server/domain/model/portal_trust.go:31` | `vela_portal_trust` | `portal_trust` | `Name`, always `portal` | `name` | hub |
| `JoinToken` | `pkg/server/domain/model/portal_trust.go:86` | `vela_join_token` | `join_token` | `ID` | `id` | portal |
| `Hub` | `pkg/server/domain/model/hub.go` | `vela_hub` | `hub` | `Name` | `name` | portal |
| `HubSettings` | `pkg/server/domain/model/hub.go` | `vela_hub_settings` | `hub_settings` | `Name`, always `hubs` | `name` | portal |
| `Release` | `pkg/server/domain/model/release.go` | `vela_release` | `release` | `ID` (6 random bytes, hex) | `id`, `name`, `type`, `watch` | portal |
| `ReleaseWatch` | `pkg/server/domain/model/release_watch.go` | `vela_release_watch` | `release_watch` | `Name` | `name`, `registry` | portal |
| `ArtifactRegistry` | `pkg/server/domain/model/artifact_registry.go` | `vela_artifact_registry` | `artifact_registry` | `Name` | `name` | portal |
| `Lease` | `pkg/server/domain/model/lease.go` | `vela_lease` | `lease` | `Name` | `name` | hub, portal |
| `ScimSecret` | `pkg/server/domain/model/scim.go` | `vela_scim_secret` | `scs` | `ID` | `id` | hub, portal |
| `ScimGroup` | `pkg/server/domain/model/scim.go` | `vela_scim_group` | `scg` | `ID` | `id` | hub, portal |
| `User` (changed) | `pkg/server/domain/model/user.go` | `vela_user` | unchanged | `Name` | `name`, `email`, `dexSub` | hub, portal |
| `SystemInfo` (changed) | `pkg/server/domain/model/system_info.go` | `vela_system_info` | `sysi` | `InstallID` | `installID` | hub, portal |

`PortalTrust` and `JoinToken` are registered together (`RegisterModel(&PortalTrust{}, &JoinToken{})`); `JoinToken` is
only written on a portal. Lease names in use: `scim-writes`, `scim-writes-takeover-<token>`, and `install` (with
`ExpiresAt` 9999-01-01, claiming the install for the system info record).

Not in any model: data residency (no field, no code), a hub's key Secret reference (the Secret name is derived as
`velaux-hub-<name>`), and hub health (kept in memory, per replica).

### 1.2 Access keys, permission sets, token integrations

```go
// pkg/server/domain/model/service_key.go
const ServiceKeyScopePortal   = "portal"   // a Portal Access Key: a hub's key for its portal
const ServiceKeyScopePersonal = "personal" // acts as its creator, held to its sets
const ServiceKeyScopeService  = "service"  // acts as a service account, held to its sets
// Permission names a key could carry before permission sets; mapped by KeySetFor.
const (
	KeyReadApplications = "applications:read"
	KeyReadProjects     = "projects:read"
	KeyReadClusters     = "clusters:read"
	KeyReadDefinitions  = "definitions:read"
	KeyReadAddons       = "addons:read"
	KeyJoinHubs         = "hubs:join"
	KeyWriteDefinitions = "definitions:write"
	KeyReadHubs         = "hubs:read"
	KeyWriteHubs        = "hubs:write"
	KeyDeleteHubs       = "hubs:delete"
)
type ServiceKey struct {
	BaseModel
	ID          string           `json:"id" gorm:"primaryKey"`                       // 8 random bytes, hex
	Name        string           `json:"name"`
	Scope       string           `json:"scope"`
	Hash        string           `json:"hash"`                                       // hex SHA-256 of the secret part
	Creator     string           `json:"creator"`
	ExpiresAt   time.Time        `json:"expiresAt,omitempty"`
	AllowedFrom []string         `json:"allowedFrom,omitempty" gorm:"serializer:json"` // CIDRs; empty is any
	Account     string           `json:"account,omitempty"`                            // service scope only
	Permissions []string         `json:"permissions,omitempty" gorm:"serializer:json"` // permission set names
	Rules       []PermissionRule `json:"rules,omitempty" gorm:"serializer:json"`       // own rules, one more set
	HubLabels   []string         `json:"hubLabels,omitempty" gorm:"serializer:json"`   // key=value, portal only
	RotatedTo   string           `json:"rotatedTo,omitempty"`                          // successor key ID
}

// pkg/server/domain/model/permission_set.go
const (GrantToUser = "user"; GrantToGroup = "group"; GrantToServiceAccount = "serviceAccount")
const AllProjects = "*"
type PermissionSet struct {
	BaseModel
	Name        string           `json:"name" gorm:"primaryKey"`
	Alias       string           `json:"alias,omitempty"`
	Description string           `json:"description,omitempty"`
	BuiltIn     bool             `json:"builtIn,omitempty"`
	Rules       []PermissionRule `json:"rules" gorm:"serializer:json"` // resources may use {projectName}
}
type PermissionRule struct {
	Resources []string `json:"resources"`
	Actions   []string `json:"actions"`
	Effect    string   `json:"effect,omitempty"` // Allow or Deny; empty is Allow
}
type PermissionSetGrant struct {
	BaseModel
	ID          string `json:"id" gorm:"primaryKey"` // randomHex(8); install-made: "installed-"+hex(sha256(account+"\x00"+set)[:12])
	Set         string `json:"set"`
	SubjectKind string `json:"subjectKind"`          // user | group | serviceAccount
	SubjectName string `json:"subjectName"`
	Project     string `json:"project"`              // a project name, or "*"
	Creator     string `json:"creator,omitempty"`    // "install" for install-made grants
}

// pkg/server/domain/model/token_integration.go
type MachineAccess struct { // one record, Name "machine-access"; missing reads as all defaults
	BaseModel
	Name            string   `json:"name" gorm:"primaryKey"`
	PersonalKeysOff bool     `json:"personalKeysOff,omitempty"`
	ServiceKeysOff  bool     `json:"serviceKeysOff,omitempty"`
	Globs           bool     `json:"globs,omitempty"`  // allow glob claim matches
	ReadOnlyUsers   []string `json:"readOnlyUsers,omitempty" gorm:"serializer:json"`
	ReadOnlyGroups  []string `json:"readOnlyGroups,omitempty" gorm:"serializer:json"`
}
const (TokenIntegrationOkta = "okta"; TokenIntegrationGitHub = "github"; TokenIntegrationKubernetes = "kubernetes"; TokenIntegrationOIDC = "oidc")
const (ClaimEquals = "equals"; ClaimPrefix = "prefix"; ClaimGlob = "glob") // glob is path.Match
type TokenIntegration struct {
	BaseModel
	Name      string      `json:"name" gorm:"primaryKey"`
	Alias     string      `json:"alias,omitempty"`
	Type      string      `json:"type"`
	Issuer    string      `json:"issuer"`
	Audience  string      `json:"audience"`
	JWKSURL   string      `json:"jwksURL,omitempty"`
	CABundle  string      `json:"caBundle,omitempty"`
	Disabled  bool        `json:"disabled,omitempty"`
	Installed bool        `json:"installed,omitempty"` // declared by the install's ConfigMap
	Rules     []TokenRule `json:"rules,omitempty" gorm:"serializer:json"`
}
type TokenRule struct {
	ID          string           `json:"id"`          // randomHex(4); install-made default "r<n>"
	Claims      []ClaimMatch     `json:"claims"`
	Account     string           `json:"account"`     // a service account made here
	Permissions []string         `json:"permissions"` // permission set names
	Rules       []PermissionRule `json:"rules,omitempty"`
	HubLabels   []string         `json:"hubLabels,omitempty"`
	CreatedAt   time.Time        `json:"createdAt"`   // when last saved for its account
}
type ClaimMatch struct {
	Claim string `json:"claim"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

// pkg/server/domain/model/last_use.go: kept apart from the credential, so recording a use never overwrites an edit.
type LastUse struct {
	BaseModel
	Name string    `json:"name" gorm:"primaryKey"` // Kind + "-" + ID
	Kind string    `json:"kind"`                   // servicekey | tokenintegration | scimsecret
	ID   string    `json:"id"`                     // key ID, integration name or SCIM secret ID
	At   time.Time `json:"at"`
	By   string    `json:"by"`                     // caller address for keys, token sub for integrations
}
```

Integrations are keyed by issuer and audience together: a second integration with the same pair is refused (28011).

Built-in permission sets (`pkg/server/domain/service/permission_set.go`, upserted by `Init`, `BuiltIn: true`):

| Set | Alias | Allows |
|---|---|---|
| `health-reader` | Health Reader | projects list/detail; `project:{projectName}/application:*` list, health |
| `catalog-reader` | Catalog Reader | projects list/detail; applications list/detail/health; environments list/detail |
| `schema-reader` | Schema Reader | definitions and config templates (platform and project) list, schema |
| `applications-read` | Applications (read) | applications and everything under them (components, traits, env bindings and records, policies, revisions, sources, triggers, workflows and records): list, detail |
| `projects-read` | Projects (read) | projects list, detail |
| `clusters-read` | Clusters (read) | `cluster:*` list, detail |
| `definitions-read` | Definitions (read) | definitions and `release:*` list, detail |
| `addons-read` | Addons (read) | `addon:*` list, detail; `status` denied |
| `definitions-write` | Definitions (roll out) | definitions `apply`; `release:*` create, update |
| `hubs-read` | Hubs (read) | hubs list, detail |
| `hubs-write` | Hubs (add and edit) | hubs create, update |
| `hubs-delete` | Hubs (remove) | hubs delete |
| `hubs-join` | Hubs (join tokens) | hubs `join` |

Whether the first three belong to this feature or to the Backstage catalog work in the same squash is unverified. The
old permission names map to the sets as `applications:read` to `applications-read` and so on (`keySetNames`).

### 1.3 Portal trust and join tokens

```go
// pkg/server/domain/model/portal_trust.go (hub side: what this hub trusts)
type PortalTrust struct {
	BaseModel
	Name               string      `json:"name" gorm:"primaryKey"`               // always "portal"
	Issuer             string      `json:"issuer,omitempty"`                     // portal's SSO (Dex) issuer
	Audience           string      `json:"audience,omitempty"`                   // its client ID
	PortalKey          string      `json:"portalKey,omitempty"`                  // base64 Ed25519 public key
	AllowNames         bool        `json:"allowNames,omitempty"`                 // honour X-VelaUX-Act-As
	PortalRoles        string      `json:"portalRoles,omitempty"`                // "", "view", "all"
	PortalProjectRoles string      `json:"portalProjectRoles,omitempty"`         // "", "view", "all"
	JobIssuers         []JobIssuer `json:"jobIssuers,omitempty" gorm:"serializer:json"`
	JobAccounts        []string    `json:"jobAccounts,omitempty" gorm:"serializer:json"`
	AllowedConnectors  []string    `json:"allowedConnectors,omitempty" gorm:"serializer:json"`
	RequiredGroups     []string    `json:"requiredGroups,omitempty" gorm:"serializer:json"`
	JoinedPortal       string      `json:"joinedPortal,omitempty"` // portal URL joined
	JoinedWith         string      `json:"joinedWith,omitempty"`   // sha256 hex of the whole vjt_ token
	JoinedKey          string      `json:"joinedKey,omitempty"`    // service key ID made for that join
}
type JobIssuer struct {
	Issuer   string `json:"issuer"`
	Audience string `json:"audience"`
}
const (PortalRolesView = "view"; PortalRolesAll = "all")

// pkg/server/domain/model/portal_trust.go (portal side)
type JoinToken struct {
	BaseModel
	ID        string    `json:"id" gorm:"primaryKey"` // 8 random bytes, hex
	Hash      string    `json:"hash"`                 // sha256 hex of the 64-hex secret part
	Creator   string    `json:"creator"`
	ExpiresAt time.Time `json:"expiresAt"`            // now + 1h
	HubLabels []string  `json:"hubLabels,omitempty" gorm:"serializer:json"` // labels of the minting key
	Hub       string    `json:"hub,omitempty"`        // only this hub name may join, if set
	URL       string    `json:"url,omitempty"`        // only this hub URL may join, if set
}
```

A hub joins again whenever it is given a different token or portal URL, and drops the key it made for the earlier
join. Each join saves the portal's answer through `UpdatePortalTrust` (`pkg/server/domain/service/hub_join.go:192-222`),
which resets `portalRoles`, `portalProjectRoles`, `jobIssuers` and `jobAccounts` to empty. The `--portal-url` help
text says "once joined, it is not joined again"; that holds only while token and URL are unchanged.

### 1.4 Hubs, releases, registries

```go
// pkg/server/domain/model/hub.go
type Hub struct {
	BaseModel
	Name     string            `json:"name" gorm:"primaryKey"`
	Alias    string            `json:"alias,omitempty"`
	Labels   map[string]string `json:"labels,omitempty" gorm:"serializer:json"`
	URL      string            `json:"url"`               // https, no path; http only for localhost
	CABundle string            `json:"caBundle,omitempty"` // CA the portal checks the hub against
}
type HubSettings struct { // one record, Name "hubs"
	BaseModel
	Name        string        `json:"name" gorm:"primaryKey"`
	GroupBy     string        `json:"groupBy"`  // label key; "" groups none; "region" when no record
	ReleasePath []ReleaseStep `json:"releasePath,omitempty" gorm:"serializer:json"`
}
type ReleaseStep struct {
	Name   string   `json:"name"`
	Labels []string `json:"labels"` // key=value, all must match; the first matching step takes a hub
}

// pkg/server/domain/model/release.go
type Release struct {
	BaseModel
	ID        string              `json:"id" gorm:"primaryKey"`
	Kind      string              `json:"kind"`    // definition | addon | crate
	Type      string              `json:"type"`    // definition type, or the install kind again
	Name      string              `json:"name"`
	Version   string              `json:"version"` // definition: digest of its spec; install: the tag
	Spec      json.RawMessage     `json:"spec" gorm:"serializer:json"`
	State     string              `json:"state"`   // staged | deployed | done | failed | stopped
	Step      int                 `json:"step"`    // -1 while only staged
	Steps     []ReleaseStepStatus `json:"steps" gorm:"serializer:json"`
	Conflicts []ReleaseConflict   `json:"conflicts" gorm:"serializer:json"`
	StagedBy  string              `json:"stagedBy"`
	Watch     string              `json:"watch,omitempty"` // the release watch that staged it
}
type ReleaseStepStatus struct {
	Name   string       `json:"name"`
	Labels []string     `json:"labels"`
	Hubs   []ReleaseHub `json:"hubs"`
}
type ReleaseHub struct {
	Hub     string   `json:"hub"`
	Result  string   `json:"result,omitempty"`
	Differs []string `json:"differs,omitempty"`
	Error   string   `json:"error,omitempty"`
	Applied bool     `json:"applied,omitempty"`
	By      string   `json:"by,omitempty"`
	Skipped string   `json:"skipped,omitempty"` // why: KubeVela < 1.12 or unknown
}
type ReleaseConflict struct {
	ID             string     `json:"id"`   // "<kind>/<hub>" or "in-flight/<otherReleaseID>"
	Kind           string     `json:"kind"` // drift | in-flight | wont-apply
	Hub            string     `json:"hub,omitempty"`
	Step           int        `json:"step"` // -1 is every step
	Detail         string     `json:"detail"`
	AcknowledgedBy string     `json:"acknowledgedBy,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledgedAt,omitempty"`
}

// pkg/server/domain/model/release_watch.go
type ReleaseWatch struct {
	BaseModel
	Name        string          `json:"name" gorm:"primaryKey"`
	Registry    string          `json:"registry"`        // an ArtifactRegistry on the portal
	Repository  string          `json:"repository"`      // defaults to Artifact
	Kind        string          `json:"kind"`            // addon | crate
	Artifact    string          `json:"artifact"`
	Range       string          `json:"range,omitempty"` // semver constraint
	HubRegistry string          `json:"hubRegistry"`     // registry name each hub pulls from
	Properties  json.RawMessage `json:"properties,omitempty" gorm:"serializer:json"`
	RunAs       string          `json:"runAs"`           // must be a service account (User.Service)
	Interval    time.Duration   `json:"interval"`        // default 5m, minimum 1m
	LastVersion string          `json:"lastVersion,omitempty"`
	LastRelease string          `json:"lastRelease,omitempty"`
	LastChecked *time.Time      `json:"lastChecked,omitempty"`
	LastError   string          `json:"lastError,omitempty"`
}

// pkg/server/domain/model/artifact_registry.go
type ArtifactRegistry struct {
	BaseModel
	Name      string `json:"name" gorm:"primaryKey"`
	URL       string `json:"url"`                 // oci://host[/path]
	PlainHTTP bool   `json:"plainHTTP,omitempty"` // only to loopback
	Insecure  bool   `json:"insecure,omitempty"`  // skip TLS verification
}
// Credentials are not in the record: Secret velaux-registry-<name> (section 3.7).
```

A release watch stages only the newest matching tag at each check, not every tag it has not seen.

### 1.5 Leases and SCIM

```go
// pkg/server/domain/model/lease.go: one-at-a-time work across replicas, taken through Store.Add
type Lease struct {
	BaseModel
	Name      string    `json:"name" gorm:"primaryKey"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// pkg/server/domain/model/scim.go
type ScimSecret struct {
	BaseModel
	ID        string    `json:"id" gorm:"primaryKey"` // 8 random bytes, hex
	Hash      string    `json:"hash"`                 // hex SHA-256 of the secret part
	Creator   string    `json:"creator"`
	ExpiresAt time.Time `json:"expiresAt,omitempty"`  // zero is never
}
type ScimGroup struct {
	BaseModel
	ID          string   `json:"id" gorm:"primaryKey"`
	DisplayName string   `json:"displayName"`
	ExternalID  string   `json:"externalID,omitempty"`
	Members     []string `json:"members,omitempty" gorm:"serializer:json"` // user names
}
type ScimSettings struct { // held in SystemInfo.Scim
	StoreDetails bool     `json:"storeDetails,omitempty"`
	Fields       []string `json:"fields,omitempty"`   // givenName familyName formatted title department
	OnDelete     string   `json:"onDelete,omitempty"` // keep | clear (default) | mask
}
```

### 1.6 User and SystemInfo fields added

`pkg/server/domain/model/user.go`:

| Field | Go type | Meaning |
|---|---|---|
| `SignIn` | `string` | How the user last signed in: `SignInPassword`, or `sso:` and the Dex connector. |
| `GroupPlatformRoles` | `[]string` | Platform roles held through IdP groups, kept in step at every sign-in. |
| `Groups` | `[]string` | `SignInGroups`, then any `ScimGroups` not among them; what group grants read. |
| `SignInGroups` | `[]string` | IdP groups at the last sign-in. |
| `ScimGroups` | `[]string` | Groups set over SCIM, here or, on a hub, through its portal. |
| `Service` | `bool` | Service account: no password or email, never signs in, acts only through service access keys or token rules. |
| `FromPortal` | `bool` | Hub's copy of a portal service account of the same name. |
| `ViaPortal` | `bool` | Person the hub made, with no roles, on their first call through the portal. |
| `Installed` | `bool` | Service account the install declares for its token integrations. |
| `RetiredByInstall` | `bool` | Installed account disabled because the install stopped naming it; the only disable the install undoes. |
| `CallLimit` | `*CallLimit{PerSecond float64, Burst int}` | The user's own call limit; nil is the server's; `PerSecond` 0 is no limit. |
| `TokenGeneration` | `int64` | Only tokens issued at the current generation are accepted; raising it ends every session. |
| `Provisioned` | `bool` | Managed by an IdP over SCIM. |
| `ScimUserName`, `ExternalID` | `string` | The provider's userName and id. |
| `ScimDeleted` | `bool` | Deleted by the provider: disabled and kept, gone from SCIM. |
| `GivenName`, `FamilyName`, `FormattedName`, `Title`, `Department` | `string` | Personal details, each kept only where `ScimSettings.Fields` allows. |
| `EmailType` | `string` | Provider's type for `Email`, such as `work`. |
| `AliasFromName` | `bool` | Alias SCIM made from the name when the provider gave no displayName. |
| `Masked` | `bool` | Deleted user whose alias and email are masked. |

`CustomClaims` (VelaUX session JWT) gains `via` (`SignInPassword` or `SignInSSO`), `signedInAt` (kept through refresh) and
`generation` (the user's `TokenGeneration` at issue).

`pkg/server/domain/model/system_info.go` gains `ExperimentalFeatures []string`, `SSOOnly bool`,
`PasswordSessionsEndedAt int64` and `Scim ScimSettings`.

## 2. REST API

All routes are under `/api/v1` unless they start `/scim/v2` or `/hubs/`. The permission column is
`resource:action` as recorded in `pkg/server/interfaces/api/testdata/route_access.txt`; `signed-in` means no RBAC filter,
`public` no sign-in, `scim-secret` a SCIM secret as bearer. No built-in role but `admin` holds any of the new resources
(comments in `ResourceMaps`, `pkg/server/domain/service/rbac.go`). Request and response types are in
`pkg/server/interfaces/api/dto/v1/types.go` and `dto/v1/scim.go`.

Mode is decided by `InitAPIBean(mode)` (`pkg/server/interfaces/api/interfaces.go:77`). A portal registers only:
authentication, users, system info, RBAC, permission sets, hubs, hub settings, hub join, service keys, token
integrations, customisation, All Hubs, releases, artifact registries, release watches, SCIM secrets, SCIM settings and
SCIM. A hub registers everything it had, plus service keys, token integrations, SCIM, portal trust, permission sets
and release installs.

### 2.1 Access keys (`pkg/server/interfaces/api/service_key.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/service_keys/` | `serviceKey:list` | | `ListServiceKeysResponse{keys, maxLifetimeHours}` | both |
| POST | `/service_keys/` | `serviceKey:create`; `scope: portal` also needs `portalTrust:update` (`portalKeyAllowed`, else `ErrForbidden`) | `CreateServiceKeyRequest{name, scope, expiresAt, allowedFrom[], account, permissions[], rules[], hubLabels[]}` | `CreateServiceKeyResponse` (the token, shown once, in `key`) | both |
| GET | `/service_keys/self` | signed-in, with a key (`keyOnly`) | | `ServiceKeyBase` | both |
| GET | `/service_keys/self/trust` | signed-in, with a key | | `PortalTrust` (what this hub trusts; the portal reads it for drift) | both |
| POST | `/service_keys/self/rotate` | signed-in, with a key | `{}` | `CreateServiceKeyResponse` (old key ends 1h later) | both |
| DELETE | `/service_keys/{serviceKeyID}` | `serviceKey:delete` | | `EmptyResponse` | both |

`ServiceKeyBase{id, name, scope, creator, createTime, expiresAt, lastUsedAt, lastUsedFrom, allowedFrom, account,
permissions, rules, hubLabels}`. Rotation is only self-rotation by the key. Personal and service keys appear unable to
rotate, since `KeyReachesOnlyChecked` (`pkg/server/interfaces/api/key_gate.go`) lets a limited key reach a handler only
after a permission check passed it, and these routes have none (inferred from code; no test, unverified). The UI has
no rotate action.

### 2.2 Permission sets and grants (`pkg/server/interfaces/api/permission_set.go`, `rbac.go`, `project.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/permission_sets/` | `permissionSet:list`, or `project/permissionSet:list` with `?project=<p>` (`inProjectOrPlatform`) | | `ListPermissionSetsResponse` | both |
| POST | `/permission_sets/` | `permissionSet:create` | `PermissionSetRequest{name, alias, description, rules}` | `PermissionSet` | both |
| GET | `/permission_sets/{setName}` | `permissionSet:detail` | | `PermissionSet` | both |
| PUT | `/permission_sets/{setName}` | `permissionSet:update` | `PermissionSetRequest` | `PermissionSet` | both |
| DELETE | `/permission_sets/{setName}` | `permissionSet:delete` | | `EmptyResponse` | both |
| GET | `/permission_sets/{setName}/grants` | `permissionSet:detail`, or `project/permissionSet:list` with `?project=` | | `ListGrantsResponse` | both |
| POST | `/permission_sets/{setName}/grants` | `permissionSet:grant`, or `project/permissionSet:grant` with `?project=` | `CreateGrantRequest{subject: GrantSubject{kind, name}}` | `PermissionSetGrant` | both |
| DELETE | `/permission_sets/{setName}/grants/{grantID}` | `permissionSet:grant` / `project/permissionSet:grant` | | `EmptyResponse` | both |
| GET | `/projects/{projectName}/permission_sets` | `project/permissionSet:list` | | `ListGrantsResponse` | hub |
| GET | `/effective_permissions?kind=user\|serviceAccount\|group\|serviceKey&name=&project=` | `role:list` (the project's with `project`) | | `EffectivePermissions{subject, project, from[], rules[], account, keySets[{name, rules, missing}], keyRules}` | both |

`PermissionSet` response adds `builtIn`, `grants` (a count), `createTime`, `updateTime`. `PermissionRule.effect` is
validated `oneof=Allow Deny`. `GrantSubject.kind` is `oneof=user group serviceAccount`. The grant's project comes from
`?project=`; none or `*` is every project (`grantProject`).

### 2.3 Token integrations and machine access (`pkg/server/interfaces/api/token_integration.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/token_integrations/` | `tokenIntegration:list` | | `ListTokenIntegrationsResponse` | both |
| POST | `/token_integrations/` | `tokenIntegration:create` | `TokenIntegration` | `TokenIntegration` | both |
| POST | `/token_integrations/test_token` | `tokenIntegration:list` | `TestTokenRequest` | `TokenTestResult{integration, verified, problem, rule (1-based, 0 none), account, permissions, rules, hubLabels, claims}` | both |
| GET | `/token_integrations/machine_access` | `tokenIntegration:list` | | `MachineAccess` | both |
| PUT | `/token_integrations/machine_access` | `tokenIntegration:update` | `MachineAccess` | `MachineAccess` | both |
| GET | `/token_integrations/{integrationName}` | `tokenIntegration:detail` | | `TokenIntegration` | both |
| PUT | `/token_integrations/{integrationName}` | `tokenIntegration:update` | `TokenIntegration` | `TokenIntegration` | both |
| DELETE | `/token_integrations/{integrationName}` | `tokenIntegration:delete` | | `EmptyResponse` | both |
| POST, PUT | `/users/`, `/users/{username}` (existing) | `user:create`, `user:update` | `CreateUserRequest` gains `service`, `callLimit`; `UpdateUserRequest` gains `callLimit`, `defaultCallLimit` | `UserBase` gains `service`, `fromPortal`, `installed`, `callLimit` and the rest | both |

`TokenIntegration` DTO: `name, alias, type, issuer, audience, jwksURL, caBundle, disabled, installed, rules,
createTime, lastUsedAt, lastUsedBy`; `TokenRule{id, claims, account, permissions, rules, hubLabels}`.

A rule acts as an existing service account. The install's integrations (section 3.6) are the exception: they make,
grant (including `*` grants) and retire their own accounts.

### 2.4 Portal trust (`pkg/server/interfaces/api/service_key.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/portal_trust/` | `portalTrust:detail` | | `PortalTrust` | hub |
| PUT | `/portal_trust/` | `portalTrust:update` | `PortalTrust` | `PortalTrust` | hub |

`PortalTrust` DTO (`types.go:3068`): `issuer, audience, portalKey, allowNames, portalRoles, portalProjectRoles,
jobIssuers[{issuer, audience}], jobAccounts, allowedConnectors, connectorsSetByInstall, requiredGroups,
groupsSetByInstall`, all optional. There is no act-as endpoint: act-as is the `X-VelaUX-Act-As` header, honoured only
with `allowNames`.

### 2.5 Hubs, join tokens, hub settings (`pkg/server/interfaces/api/hub.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/hubs/` | `hub:list` | | `ListHubsResponse` (`HubBase[]`, `closed` marked for the caller) | portal |
| POST | `/hubs/` | `hub:create` | `CreateHubRequest{name, alias, labels, url, caBundle, key}` | `HubBase` | portal |
| POST | `/hubs/join_tokens` | `hub:join` | none (`Consumes("*/*")`, body ignored) | `CreateJoinTokenResponse{token, expiresAt}` | portal |
| GET | `/hubs/{hubName}` | `hub:detail` | | `HubBase` | portal |
| PUT | `/hubs/{hubName}` | `hub:update` | `UpdateHubRequest` (empty `key` keeps it) | `HubBase` | portal |
| DELETE | `/hubs/{hubName}` | `hub:delete` | | `EmptyResponse` | portal |
| POST | `/hub_join/` | public (the token stands in for sign-in) | `JoinHubRequest{token, name, alias, labels, url, key, caBundle}` | `PortalTrust` (only `issuer`, `audience`, `portalKey` set) | portal |
| GET | `/hub_settings/` | signed-in | | `HubSettings{groupBy, releasePath}` | portal |
| PUT | `/hub_settings/` | `hub:update` | `HubSettings` (only `groupBy` is read) | `HubSettings` | portal |
| PUT | `/hub_settings/release_path` | `hub:update` | `ReleasePathRequest{steps}` | `HubSettings` | portal |
| GET | `/hub_settings/trust` | `hub:create` | | `PortalTrust` (from `TrustForHubs`: what a hub should trust) | portal |
| GET | `/system_info/` | with a key and no identity header, key only | | `SystemInfoResponse` (the join reachability and health read) | hub |

`HubBase`: `name, alias, labels, url, caBundle, createTime, updateTime, health (HubHealth{reachable, checkedAt,
lastSeen, kubeVelaVersion, error}), keyExpiresAt, keyNeverEnds, trustIssues, trustChecked, requiredGroups, closed`.
The portal keeps no VelaUX version or capability list per hub. A key with hub labels may create, update and mint join
tokens only within its labels (26017).

### 2.6 Hub forwarding paths (`pkg/server/server.go` `ServeHTTP` 548-558, `pkg/server/interfaces/api/hub_forward.go`)

| Portal path | Goes to | Sign-in on the portal | Sent to the hub |
|---|---|---|---|
| `/hubs/<hub>/api/...` | `<hub.URL>/api/...` | portal session (`authTokenCheck`), then required groups (`ClosedTo`) | `Authorization: Bearer <hub key>`, `X-VelaUX-Identity`, and when they apply `X-VelaUX-Groups`, `X-VelaUX-Limit`, `X-VelaUX-Job` |
| `/hubs/<hub>/proxy/plugins/...` | `<hub.URL>/proxy/plugins/...` | same | same |
| `/hubs/<hub>/public/plugins/...` | `<hub.URL>/public/plugins/...` | **none** | no key, no identity |
| `/hubs/<hub>/<anything else>` | the portal's own UI (`index.html`) | | |

Forwarded prefixes are exactly `/api/`, `/proxy/plugins/`, `/public/plugins/` (`forwardedPrefixes`). The query string
is kept; the path becomes what follows `/hubs/<hub>`, and `RawPath` is cleared. Every request has `Authorization`,
`Cookie`, `X-VelaUX-Act-As`, `X-VelaUX-Identity`, `X-VelaUX-Job`, `X-VelaUX-Background`, `X-VelaUX-Limit` and
`X-VelaUX-Groups` removed before the portal's own are set; Go's `Rewrite` mode also drops inbound `Forwarded` and
`X-Forwarded-*`. `Set-Cookie` is removed from responses. A 403 refused for groups makes the portal re-read that hub's
required groups (`HubRefusedGroups`). A transport failure answers 27005. A key whose sets do not reach hubs is refused
with 26016. The hub's own permission checks decide everything else.

### 2.7 All Hubs (`pkg/server/interfaces/api/all_hubs.go`)

Filters: `authCheckFilter`, then `enabledUser` (the user must exist and be enabled). No role check on the portal; a
key's limits are passed to the hubs.

| Method | Path | Permission | Query | Response | Mode |
|---|---|---|---|---|---|
| GET | `/all/applications` | signed-in | `hub, fresh, stream, limit (<= 500), cursor, q, hubLabels, labels, health` | `AllHubsApplicationsResponse{hubs: HubPart[], applications: HubApplication[], page}` | portal |
| GET | `/all/{resource}` (`projects`, `clusters`, `definitions`, `addons`) | signed-in | `type` (definitions), `hub, fresh, stream, limit, cursor, q, hubLabels, order=name, group=name` | `AllHubsListResponse{hubs, items, groups, page}` | portal |
| GET | `/all/{resource}/{name}/versions/{id}` | signed-in | `type, hub, hubLabels` | `HubVersionSpec{id, hubs, spec}` | portal |

`stream=true` answers `application/x-ndjson`, one response per hub as it answers, with `Cache-Control: no-store`.
`HubPart{name, alias, labels, kubeVelaVersion, count, error, readAt, pending}`. Hub paths read: applications
`/api/v1/applications?withStatus=true&addons=exclude` plus `/api/v1/envs` and `/api/v1/targets`; projects
`/api/v1/projects`; clusters `/api/v1/clusters`; definitions `/api/v1/definitions?type=` (component, trait, policy,
workflow-step, source); addons `/api/v1/enabled_addon`.

### 2.8 Releases (`pkg/server/interfaces/api/release.go`, `release_install.go`, `definition.go`)

Portal release, registry and watch routes carry `authCheckFilter` then `releasesOn`: the `EnableRollouts` gate must be
on (else 27033), then the admin switch `releases` (else 27031).

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/releases/` | `release:list` | | `ListReleasesResponse` | portal |
| POST | `/releases/` | `release:create` | `StageReleaseRequest{object}` or `{install{kind, name, version, registry, properties}}` | `Release` | portal |
| GET | `/releases/{releaseID}` | `release:detail` | | `Release` | portal |
| POST | `/releases/{releaseID}/deploy` | `release:update` | | `Release` (409, 27015, on unacknowledged conflicts) | portal |
| POST | `/releases/{releaseID}/promote` | `release:update` | | `Release` | portal |
| POST | `/releases/{releaseID}/stop` | `release:update` | | `Release` | portal |
| POST | `/releases/{releaseID}/conflicts/{conflictKind}/{conflictOf}/acknowledge` | `release:update` | | `Release` | portal |
| PUT | `/definitions/{definitionName}` (`?dryRun=true`) | `definition:apply` | `ApplyDefinitionRequest{type, spec, release}` | `ApplyDefinitionResponse{result, differs, drift, heldRelease}` | hub |
| PUT | `/release_installs/addon/{addonName}` (`?dryRun=true`) | `addon:enable` (dry run: `addon:detail`) | `ApplyInstallRequest{version, registry, properties, release}` | `ApplyDefinitionResponse` | hub |
| PUT | `/release_installs/crate/{definitionName}` (`?dryRun=true`) | `definition:update` (dry run: `definition:detail`) | `ApplyInstallRequest` | `ApplyDefinitionResponse` | hub |

`release_installs` carry `rolloutsGate` (the hub must run with `EnableRollouts`). `PUT /definitions/{definitionName}`
does not, so a hub without the gate still takes definition releases. Staging dry-runs every step; each step moves 8
hubs at once. A hub on KubeVela before 1.12, or whose version is not known, is skipped with the reason in
`ReleaseHub.Skipped`. A release install makes or updates Application `portal-<kind>-<name>` in `vela-system`
(`pkg/server/domain/service/release_install.go`).

### 2.9 Artifact registries (`pkg/server/interfaces/api/artifact_registry.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/artifact_registries/` | `artifactRegistry:list` | | `ListArtifactRegistriesResponse` | portal |
| POST | `/artifact_registries/` | `artifactRegistry:create` | `CreateArtifactRegistryRequest{name, url, username, password, plainHTTP, insecure}` | `ArtifactRegistry` | portal |
| PUT | `/artifact_registries/{registryName}` | `artifactRegistry:update` | `UpdateArtifactRegistryRequest` | `ArtifactRegistry` | portal |
| DELETE | `/artifact_registries/{registryName}` | `artifactRegistry:delete` | | `EmptyResponse` | portal |

### 2.10 Release watches (`pkg/server/interfaces/api/release_watch.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/release_watches/` | `releaseWatch:list` | | `ListReleaseWatchesResponse` | portal |
| POST | `/release_watches/` | `releaseWatch:create` | `CreateReleaseWatchRequest{name, registry, repository, kind, artifact, range, hubRegistry, properties, runAs, intervalSeconds}` | `ReleaseWatch` | portal |
| GET | `/release_watches/{watchName}` | `releaseWatch:detail` | | `ReleaseWatch` | portal |
| PUT | `/release_watches/{watchName}` | `releaseWatch:update` | `CreateReleaseWatchRequest` | `ReleaseWatch` | portal |
| DELETE | `/release_watches/{watchName}` | `releaseWatch:delete` | | `EmptyResponse` | portal |
| POST | `/release_watches/{watchName}/check` | `releaseWatch:update` | | `ReleaseWatch` | portal |
| POST | `/release_watches/{watchName}/stage` | `release:create` | `StageWatchedVersionRequest` | `Release` | portal |

Watches are polled by one portal replica, chosen by a client-go leader election (section 3.8). A per-replica map of
running releases means two replicas can still move one release at once.

### 2.11 SCIM, SCIM secrets and SCIM settings (`pkg/server/interfaces/api/scim.go`, `scim_secret.go`, `scim_settings.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/scim_secrets/` | `systemSetting:update` | | `ListScimSecretsResponse` | both |
| POST | `/scim_secrets/` | `systemSetting:update` | `CreateScimSecretRequest{expiresAt}` | `CreateScimSecretResponse{..., secret}` | both |
| DELETE | `/scim_secrets/{scimSecretID}` | `systemSetting:update` | | `EmptyResponse` | both |
| GET, PUT | `/scim_settings/` | `systemSetting:update` | `ScimSettings` | `ScimSettingsResponse` | both |
| GET | `/scim/v2/ServiceProviderConfig`, `/scim/v2/ResourceTypes`, `/scim/v2/ResourceTypes/{name}`, `/scim/v2/Schemas`, `/scim/v2/Schemas/{id}` | `scim-secret` | | SCIM documents | both |
| GET, POST | `/scim/v2/Users` | `scim-secret` | `ScimUser` | `ScimListResponse`, `ScimUser` | both |
| GET, PUT, PATCH, DELETE | `/scim/v2/Users/{id}` | `scim-secret` | `ScimUser`, `ScimPatch` | `ScimUser` | both |
| GET, POST | `/scim/v2/Groups` | `scim-secret` | `ScimGroup` | `ScimListResponse`, `ScimGroup` | both |
| GET, PUT, PATCH, DELETE | `/scim/v2/Groups/{id}` | `scim-secret` | `ScimGroup`, `ScimPatch` | `ScimGroup` | both |
| POST | `/scim/v2/Users/.search`, `/scim/v2/Groups/.search` | `scim-secret` | `ScimSearchRequest` | `ScimListResponse` | both |
| POST | `/scim/v2/.search` | `scim-secret` | | 501 | both |

Media type `application/scim+json`. Bulk, sort, etag and changePassword are not offered; a filter returns at most 200
(`ScimMaxResults`). Errors use SCIM bodies (`urn:ietf:params:scim:api:messages:2.0:Error`, `status` as a string,
`detail`); a 401 also sets `WWW-Authenticate: Bearer`. A hub behind a portal refuses SCIM secrets (32005). Every SCIM
write holds the `scim-writes` lease.

### 2.12 System info additions (`pkg/server/interfaces/api/system_info.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/system_info/` | signed-in | | `SystemInfoResponse` | both |
| PUT | `/system_info/experimental_features/{feature}` | `systemSetting:update` | `ExperimentalFeatureRequest{enabled}` | `SystemInfo` | both |
| PUT | `/system_info/password_sign_in` | `systemSetting:update` | `PasswordSignInRequest{allowed, endSessions}` | `SystemInfo` | both |

`SystemInfoResponse` adds `mode` (`hub` or `portal`), `capabilities` (`ControllerCapabilities{velaCoreVersion,
reconcileInterval, workflowRestart, workflowLoops, globalSharedWorkflows}`) and `systemVersion.kubeVelaVersion`.
`SystemInfo` adds `experimentalFeatures`, `experimentalAvailable`, `ssoOnly`, `loginSetByInstall`. The only
experimental feature is `releases` (`service.ExperimentalReleases`), available when VelaUX runs with `EnableRollouts`.
Capabilities (`pkg/server/domain/service/capabilities.go`): `reconcileInterval` and `workflowRestart` from KubeVela
v1.11.0, `workflowLoops` and `globalSharedWorkflows` from v1.12.0-alpha.1; an unreadable version turns all on.

## 3. Settings

### 3.1 Server flags (`pkg/server/config/config.go`, defaults from `NewConfig`, checks in `Validate`)

| Flag | Default | Range or check | Meaning |
|---|---|---|---|
| `--mode` | `hub` | `hub` or `portal`, else "unknown mode %q: use hub or portal" | What this VelaUX serves. Portal forces `EnableImpersonation=false` (`server.go:243`). |
| `--tls-secret` | `""` | | Secret in vela-system to also serve https from (`tls.crt`, `tls.key`), or where a generated CA and certificate are kept. Unset serves http only. |
| `--tls-bind-addr` | `0.0.0.0:8443` | | https listener, beside `--bind-addr` (`0.0.0.0:8000`). |
| `--tls-hosts` | `[]` | | Names for a generated certificate. |
| `--service-key-lifetime` | `2160h` (90 days) | at least `2h`, else "--service-key-lifetime %s is too short: a rotated key overlaps its successor by an hour" | Longest a key made here lives, and its life unless asked for less. The hub's join key uses it. |
| `--trusted-proxies` | `[]` | each a CIDR, else "trusted proxy %q is not a CIDR" | Proxies whose `X-Forwarded-For` names the caller for allowed networks and sign-in limits. |
| `--rate-limit-calls` | `20` (per second) | 0 is no limit | Per signed-in caller, per replica. |
| `--rate-limit-call-burst` | `60` | | |
| `--rate-limit-sign-ins` | `5` (per minute) | 0 is no limit | Per name and address; divided by 60 for the limiter. |
| `--rate-limit-sign-in-burst` | `10` | | |
| `--rate-limit-source-sign-ins` | `30` (per minute) | 0 is no limit | Per address, any name. |
| `--rate-limit-source-sign-in-burst` | `30` | | |
| `--token-integrations-configmap` | `""` | | ConfigMap in vela-system whose key `integrations` lists the install's token integrations; applied at start and every 5 minutes. |
| `--portal-url` | `""` | needs `--hub-name` and `--hub-url`, hub mode only, else "--portal-url needs --hub-name and --hub-url, and a hub to join it"; https, http only on loopback | Hub: the portal to join at start. |
| `--hub-name`, `--hub-alias`, `--hub-url` | `""` | | Hub as the portal lists it. |
| `--hub-labels` | none | `key=value` pairs | Hub labels in the portal. |
| `--hub-ca-bundle` | `""` | | The CA the **portal** checks the **hub's** certificate against; unset is the hub's own CA from `--tls-secret`. The name reads the other way round. |
| `--portal-ca-bundle` | `""` | | The CA the hub checks the portal against; unset reads `$VELAUX_PORTAL_CA_BUNDLE`. |
| `--portal-ca-bundle-file` | `""` | | File with that CA, reread at each attempt; wins over the flag and env. |
| `--portal-ca-secret` | `""` | | Secret in vela-system, key `ca.crt`, reread at each attempt; wins over the file. |
| `--portal-join-token-file` | `""` | | File with the join token, reread at each attempt; wins over the env var. |
| `--portal-join-token-secret` | `""` | | Secret in vela-system, key `token`, read at each attempt; wins over the file and env. |
| `--hub-key-allowed-from` | `[]` | CIDRs | Networks the Portal Access Key the hub makes on joining may be used from. |
| `--hub-key-renew-at` | `67` | 1 to 99, else "--hub-key-renew-at %d is not a percentage from 1 to 99" | Portal: percent of a hub key's life at which it is replaced. |
| `--portal-allowed-connectors` | `[]` | | Hub: portal connectors whose users it takes (`local` is the portal's password users). Applied at each start; locks the field. |
| `--portal-required-groups` | `[]` | | Hub: one of these groups is required. Applied at each start; locks the field. |
| `--local-hub`, `--local-hub-token-secret` | `""` | set together, portal only, else "--local-hub and --local-hub-token-secret go together, on a portal" | Portal: the hub on this cluster, and the Secret (key `token`) its join token is kept in. |
| `--local-hub-url` | `https://velaux-server.vela-system.svc:8443` | | The only URL the local hub's token joins. |
| `--all-hubs-cache-size` | `512` (MiB) | not checked by `Validate`; the chart wants >= 1 | Hub answers kept per portal replica, passed as bytes (`<< 20`). |
| `--rbac-configmap` | `velaux-rbac-cm` | | Group mappings ConfigMap in vela-system. |
| `--platform-roles-configmap` | `""` | | ConfigMap whose key `platformRoles` maps groups to platform roles. |
| `--customisation-configmap` | `velaux-configuration` | | Branding ConfigMap in vela-system. |
| `--dex-server` | `http://dex.vela-system:5556` | | Dex's Service, proxied at `/dex`. |
| `--dex-config-secret` | `dex-config` | | Dex config Secret in vela-system. A portal reads its issuer and first static client for the trust it gives hubs. |
| `--init-admin-secret` | `""` | `namespace/name` | Secret with `username`, `password`, `email` for the first admin. |
| `--sso` | unset | bool, `NoOptDefVal` true; needs `--public-url` | Sign in through Dex, applied at each start and locked. |
| `--disable-password-login` | unset | bool; needs `--sso` | No password sign-in anywhere. |
| `--public-url` | `""` | | The address users reach VelaUX at. |
| `--lock-name` (existing) | `apiserver-lock` | | The portal's release-watch Lease is `<lock-name>-release-watches`. |
| `--datastore-database` (existing) | | | On a portal, the namespace holding login, signing key, hub key and registry Secrets. |

### 3.2 Env vars

| Name | Constant | Meaning |
|---|---|---|
| `VELAUX_PORTAL_JOIN_TOKEN` | `config.JoinTokenEnv` | Join token. The chart sets it from Secret `portal.joinTokenSecret`, key `token`. |
| `VELAUX_PORTAL_CA_BUNDLE` | `config.PortalCABundleEnv` | Portal CA when `--portal-ca-bundle` is unset. The chart sets it from Secret `portal.portalCASecret`, key `ca.crt`, so through the chart that Secret is read once at pod start, not at each attempt. |

### 3.3 Feature gates (`pkg/features/server.go`)

| Gate | Stage | Default | Meaning |
|---|---|---|---|
| `EnableImpersonation` | Beta (was Alpha, default false) | true | Calls run as the signed-in user. Forced false in portal mode. |
| `EnableAdminImpersonation` | Alpha | true | Unchanged. |
| `EnableRollouts` | Alpha | false | Offers releases; the admin switch `releases` must be on as well. |

### 3.4 Helm chart values (`charts/velaux/values.yaml`, `values.schema.json`, `templates/_helpers.tpl`)

The whole chart is new in this merge. "Addon" names the matching parameter on catalog `feat/velaux-narrow-role`
`75f1eb2f` (unmerged): `addons/velaux/parameter.cue` for a hub, `addons/velaux-portal/parameter.cue` for a portal.

| Value | Default | Becomes | Addon |
|---|---|---|---|
| `mode` | `hub` | `--mode=portal` on a portal | separate addons: `velaux`, `velaux-portal` |
| `serviceAccountName` | `""` | `kubevela-ux` (hub) / `kubevela-ux-portal` (portal) | `serviceAccountName` (`*"kubevela-ux"` / `*"kubevela-ux-portal"`) |
| `database` | `""` | `kubevela` (hub) / `velaux-portal` (portal); a portal's may not be `vela-system` | `database` (portal: `!="vela-system"`) |
| `createStoreNamespace` | `true` | kubeapi Namespace, kept on uninstall | none |
| `nodePort` | `""` | `30000` (hub) / `30001` (portal) | `nodePort` |
| `serviceTLS` | `false` | `--tls-secret=velaux-server-tls` or `velaux-portal-server-tls`, `--tls-hosts=<name>.vela-system.svc,<name>.vela-system.svc.cluster.local` | `serviceTLS` |
| `enableImpersonation` | `true` | `--feature-gates=EnableImpersonation=<v>`, hub only | `enableImpersonation` (hub) |
| `enableRollouts` | `false` | `--feature-gates=EnableRollouts=true` | `enableRollouts` |
| `localHub` | `false` | portal: `--local-hub=<localHubName> --local-hub-token-secret=velaux-local-hub-join` | `localHub` (portal) |
| `joinLocalPortal` | `false` | hub: `--portal-url=https://velaux-portal-server.vela-system.svc:8443 --hub-name=<localHubName> --hub-url=https://velaux-server.vela-system.svc:8443 --portal-join-token-secret=velaux-local-hub-join --portal-ca-secret=velaux-portal-server-tls` | `joinLocalPortal` (hub) |
| `localHubName` | `local` | see above | `localHubName` |
| `portal.url`, `.hubName`, `.hubURL` | unset | `--portal-url`, `--hub-name`, `--hub-url` | `portal.url`, `portal.hubName`, `portal.hubURL` |
| `portal.hubAlias`, `.hubLabels`, `.keyAllowedFrom`, `.hubCABundle` | unset | `--hub-alias`, `--hub-labels`, `--hub-key-allowed-from`, `--hub-ca-bundle` | same names under `portal` |
| `portal.joinTokenSecret` | unset | env `VELAUX_PORTAL_JOIN_TOKEN` | `portal.joinTokenSecret` |
| `portal.portalCASecret` | unset | env `VELAUX_PORTAL_CA_BUNDLE` (not `--portal-ca-secret`) | `portal.portalCASecret` |
| `portalAllowedConnectors` | `[]` | `--portal-allowed-connectors`, hub only | `portalAllowedConnectors` |
| `portalRequiredGroups` | `[]` | `--portal-required-groups`, hub only | `portalRequiredGroups` |
| `trustedProxies` | `[]` | `--trusted-proxies` | `trustedProxies` |
| `serviceKeyLifetime` | `2160h` | `--service-key-lifetime`, always passed | `serviceKeyLifetime` (`*"2160h"`) |
| `hubKeyRenewAt` | `null` | `--hub-key-renew-at`, portal only, 1 to 99 | `hubKeyRenewAt` (portal, `>=1 & <=99`) |
| `allHubsCacheSize` | `null` | `--all-hubs-cache-size`, portal only, MiB, >= 1 | `allHubsCacheSize` (portal, `>=1`) |
| `rateLimits.calls`, `.callBurst`, `.signIns`, `.signInBurst`, `.sourceSignIns`, `.sourceSignInBurst` | `{}` | the six `--rate-limit-*` flags, only for keys given | `rateLimits` with the same keys |
| `tokenIntegrations` | `[]` | ConfigMap `velaux-token-integrations` / `velaux-portal-token-integrations`, and `--token-integrations-configmap` always | `tokenIntegrations` (`op` defaults to `equals`) |
| `sso`, `disablePasswordLogin` | `null` | `--sso=<v>`, `--disable-password-login=<v>` when set | `sso`, `disablePasswordLogin` |
| `publicURL`, `dexServer` | `""` | `--public-url`, `--dex-server` | `publicURL`, `dexServer` |
| `dexConfigSecret` | `""` | `dex-config` (hub) / `velaux-portal-dex-config` (portal); passed always on a portal | `dexConfigSecret` |
| `initAdminSecret` | `""` | `--init-admin-secret=vela-system/<v>` | `initAdminSecret` |
| `platformRoles` | `{}` | ConfigMap `velaux-platform-roles` / `velaux-portal-platform-roles`, `--platform-roles-configmap` | `platformRoles` |

The chart always passes `--feature-gates=EnableCacheJSFile=true`, `--rbac-configmap` (`velaux-rbac-cm` /
`velaux-portal-rbac-cm`) and `--customisation-configmap` (`velaux-configuration` / `velaux-portal-configuration`).
Deployment names are `velaux-server` / `velaux-portal-server`; ports 8000 and, with TLS, 8443; readiness is a TCP
check on 8000. The two addons use the same object names, so either installs over the other.

`templates/validate.yaml` refuses: a release namespace other than vela-system; `mode` other than hub or portal;
`dbType` other than kubeapi, mongodb, mysql, postgres; one release switching between hub and portal; a portal datastore
namespace of vela-system; `joinLocalPortal`, `portal`, `portalAllowedConnectors` or `portalRequiredGroups` on a portal;
`localHub`, `hubKeyRenewAt` or `allHubsCacheSize` on a hub; `joinLocalPortal` with `portal`; `portal` without `url`,
`hubName`, `hubURL` and `joinTokenSecret`.

The catalog addon differs from the chart in two places: its `addons/velaux/resources/privileges.cue` adds
`workloaddefinitions` to the definitions rule of `kubevela:ux:server` (catalog `55c0c603`; the chart lacks it), and it
gates the Secret rules on `serviceTLS || joinLocalPortal`. The `velaux-portal` addon's metadata is `version: v1.9.5`,
`system.vela: ">=v1.9.0"`.

### 3.5 Headers

| Header | Constant | Carried by | Honoured when |
|---|---|---|---|
| `Authorization: Bearer <token>` | | every caller | Exactly two space-separated parts, else `ErrNotAuthorized`. `vsk_` takes the key path; `vsc_` is refused (32006); a JWT whose unverified `iss` is not `vela-issuer` takes the provider-token path; anything else is a VelaUX session. |
| `X-VelaUX-Identity` | `api.IdentityHeader` | portal to hub | After a key of scope `portal`: an SSO ID token from the trusted issuer, or a portal-signed identity. |
| `X-VelaUX-Act-As` | `api.ActAsHeader` | a portal key's caller (the forwarder strips it) | Portal key only, and only with `PortalTrust.allowNames`. |
| `X-VelaUX-Job` | `api.JobHeader` | portal to hub | Portal key only: the raw CI job token beside a service-account identity. |
| `X-VelaUX-Limit` | `service.KeyLimitHeader` | portal to hub | Portal key only: portal-signed sets and rules the call is held to. |
| `X-VelaUX-Groups` | `service.GroupsHeader` | portal to hub | Portal key with an identity header only: portal-signed SCIM groups. |
| `X-VelaUX-Background` | `service.BackgroundHeader` | portal to hub | Value `true` puts the call in the background rate share. |
| `X-Forwarded-For` | | proxies | Read only from `--trusted-proxies`; the nearest untrusted hop is the caller. |
| `Retry-After` | | hub, on 429 | Whole seconds, rounded up. The portal waits once if it is <= 2s, else reports busy; 1s when absent. SCIM's 503 (32008) sets none. |

The portal headers are read only in `serviceKeyCheck` after a `portal` key; personal and service keys return earlier
(`limitedKeyCheck`), so the headers are ignored for them (`pkg/server/interfaces/api/authentication.go`).

### 3.6 Token formats

| Token | Format | Defined in |
|---|---|---|
| Service key | `vsk_<id>_<secret>`: id 8 random bytes hex (16 chars), secret 32 bytes hex (64 chars); stored as hex SHA-256 of the secret, compared in constant time | `ServiceKeyPrefix`, `pkg/server/domain/service/service_key.go:41` |
| Rotated key ID | `hex(sha256("rotated:"+oldID)[:8])` | `successorID` |
| Join token | `vjt_<id>_<secret>`, same sizes; lasts 1h; one use (claimed by delete) | `JoinTokenPrefix`, `pkg/server/domain/service/hub_join.go:42` |
| SCIM secret | `vsc_<id>_<secret>`, same sizes; at most 2 live | `ScimSecretPrefix`, `pkg/server/domain/service/scim_secret.go:35` |
| Portal-signed token | compact JWS, one signature, `alg: EdDSA`, `iss: velaux-portal`, `aud: <keyID>` (a string), `iat`, `exp`; `exp - iat` <= 300s; `iat` up to 60s ahead; must re-serialise to itself | `portalClaims`, `verifyPortalSigned`, `pkg/server/domain/service/portal_trust.go` |
| Identity claims | person `{sub, email}`; service account `{sub, svc: true}`; CI job `{sub, svc: true, job: base64url(sha256(jobToken))}` | `portal_trust.go` |
| Limit claims | `{use: "limit", sets, rules}` | `portal_trust.go` |
| Groups claims | `{use: "groups", for: <email>, groups}` | `pkg/server/domain/service/portal_scim_groups.go:45` |

`KeyID(key)` is the part between `vsk_` and the next `_`; it is the `aud` of every portal-signed token. The portal's
Ed25519 key comes from the `seed` of Secret `velaux-portal-signing`; hubs hold its public key, base64 standard
encoding, in `PortalTrust.portalKey`. Provider tokens may be signed RS256/384/512, ES256/384/512 or PS256/384/512.

### 3.7 Secrets, ConfigMaps, Leases, Applications

| Kind and name | Namespace | Keys, labels, annotations |
|---|---|---|
| Secret `velaux-portal-signing` | portal datastore | `seed` (32-byte Ed25519 seed); made on first use, replicas race and fall back on AlreadyExists |
| Secret `velaux-login-<first 20 hex of sha256(user)>` | portal datastore | `refreshToken`, `idToken`; label `velaux.oam.dev/login: "true"`; annotation `velaux.oam.dev/user: <name>` |
| Secret `velaux-hub-<hub>` | portal datastore | `key`; label `velaux.oam.dev/hub: <hub>`; annotations `velaux.oam.dev/key-expires-at` (RFC3339 or `never`), `velaux.oam.dev/key-created-at` |
| Secret `velaux-registry-<name>` | portal datastore | `username`, `password`; label `velaux.oam.dev/registry` |
| Secret `velaux-local-hub-join` | vela-system | `token`; annotation `velaux.oam.dev/join-token-expires` (RFC3339); emptied, not deleted, once joined; made empty by the chart |
| Secret `velaux-server-tls` / `velaux-portal-server-tls` | vela-system | `tls.crt`, `tls.key`, `ca.crt`, `ca.key`; annotation `velaux.oam.dev/generated-tls: "true"` when VelaUX made it |
| Secret `<dexConfigSecret>` | vela-system | Dex config; on a portal made empty by the chart |
| ConfigMap `velaux-token-integrations` / `velaux-portal-token-integrations` | vela-system | `integrations`: YAML list of `TokenIntegration`, strictly unmarshalled; always rendered (`[]` when none); a ConfigMap without the key is an error |
| ConfigMap `velaux-rbac-cm` / `velaux-portal-rbac-cm` | vela-system | group mappings |
| ConfigMap `velaux-platform-roles` / `velaux-portal-platform-roles` | vela-system | `platformRoles` |
| ConfigMap `velaux-configuration` / `velaux-portal-configuration` | vela-system | branding; on a portal made empty by the chart |
| Lease `apiserver-lock-release-watches` | vela-system | release-watch leader; made by the chart |
| Application `portal-<addon\|crate>-<name>` | hub vela-system | release install; annotations `velaux.oam.dev/release`, `velaux.oam.dev/release-digest` |

Chart objects carry `velaux.labels` (`app.kubernetes.io/name: velaux`, `instance`, `managed-by`, `helm.sh/chart`).
`templates/portal-made.yaml` makes the empty Secrets, the branding ConfigMap and the Lease with
`helm.sh/resource-policy: keep`, skipping any that exist and belong to another release.

### 3.8 RBAC

Hub, in `charts/velaux/templates/rbac-hub.yaml` (rendered only when not a portal). With `enableImpersonation: true`:

```yaml
# ClusterRole kubevela:ux:server, bound by ClusterRoleBinding kubevela:ux:server to the ServiceAccount
rules:
  - apiGroups: [""]
    resources: ["users", "groups", "serviceaccounts"]
    verbs: ["impersonate"]
  - apiGroups: [""]
    resources: ["namespaces"]
    verbs: ["get"]
  - apiGroups: ["core.oam.dev"]
    resources: ["applications", "applicationrevisions", "resourcetrackers"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["core.oam.dev"]
    resources: ["componentdefinitions", "traitdefinitions", "policydefinitions", "workflowstepdefinitions", "sourcedefinitions", "definitionrevisions"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["cue.oam.dev"]
    resources: ["packages"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["cluster.core.oam.dev"]
    resources: ["clustergateways/proxy"]
    verbs: ["get", "create", "update", "delete"]
---
# Role kubevela:ux:server in vela-system, bound by RoleBinding kubevela:ux:server
rules:
  - apiGroups: [""]
    resources: ["configmaps"]
    verbs: ["get", "list", "watch", "create", "update", "delete"]
  - apiGroups: ["core.oam.dev"]
    resources: ["workflows"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["apps"]
    resources: ["deployments"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["coordination.k8s.io"]
    resources: ["leases"]
    verbs: ["create"]
  - apiGroups: ["coordination.k8s.io"]
    resources: ["leases"]
    resourceNames: ["apiserver-lock"]
    verbs: ["get", "update"]
  # with serviceTLS (or joinLocalPortal)
  - apiGroups: [""]
    resources: ["secrets"]
    verbs: ["create"]
  - apiGroups: [""]
    resources: ["secrets"]
    resourceNames: ["velaux-server-tls"]
    verbs: ["get", "update"]
  # with joinLocalPortal
  - apiGroups: [""]
    resources: ["secrets"]
    resourceNames: ["velaux-local-hub-join", "velaux-portal-server-tls"]
    verbs: ["get"]
```

With `enableImpersonation: false`, ClusterRoleBinding `kubevela:ux:server-admin` binds the ServiceAccount to
`cluster-admin` instead of the narrow role (named apart because `roleRef` is immutable).

Portal, in `charts/velaux/templates/rbac-portal.yaml`:

```yaml
# Role kubevela:ux:portal in vela-system, bound by RoleBinding kubevela:ux:portal
rules:
  - apiGroups: [""]
    resources: ["configmaps"]
    verbs: ["get", "list", "watch"]
  - apiGroups: [""]
    resources: ["configmaps"]
    resourceNames: ["velaux-portal-configuration"]
    verbs: ["update"]
  - apiGroups: [""]
    resources: ["secrets"]
    # dexConfigSecret; the TLS Secret with serviceTLS or localHub; velaux-local-hub-join with localHub; initAdminSecret if set
    resourceNames: ["velaux-portal-dex-config", "velaux-portal-server-tls", "velaux-local-hub-join"]
    verbs: ["get", "update"]
  - apiGroups: ["coordination.k8s.io"]
    resources: ["leases"]
    resourceNames: ["apiserver-lock-release-watches"]
    verbs: ["get", "update"]
```

Datastore namespace, in `charts/velaux/templates/store.yaml` (kubeapi only):

```yaml
# Role kubevela:ux:store (hub) or kubevela:ux:portal-store (portal) in the datastore namespace, bound by a RoleBinding of the same name
rules:
  - apiGroups: [""]
    resources: ["configmaps"]
    verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
  # portal only: hub keys, the signing key, Dex connectors and users' sign-ins
  - apiGroups: [""]
    resources: ["secrets"]
    verbs: ["get", "list", "watch", "create", "update", "delete"]
```

Impersonation groups (`pkg/server/utils/auth.go`, `ContextWithUserInfo`):

| Group | Who acts in it | Bound by | Bound to |
|---|---|---|---|
| `kubevela:ux:admin` | platform admins (outside a project, or in one while `EnableAdminImpersonation` is on), and VelaUX's own grants, namespaces and Secrets as user `kubevela:ux:server` | chart (ClusterRoleBinding `kubevela:ux:admin`); VelaUX on each joined cluster | `cluster-admin` |
| `kubevela:ux:reader` | non-admins outside a project | VelaUX itself on the hub and each cluster (`grantUXOnCluster`, `pkg/server/domain/service/cluster_ux.go`) | ClusterRole `kubevela:ux:reader` (below) |
| `kubevela:ux:role:<role>` | non-admins outside a project, one per platform role they hold | on upgrade, VelaUX binds each role that writes to the cluster to `cluster-admin` (`migrateWritingRoleGroups`, `role_groups.go`); otherwise the cluster admin | `cluster-admin` after migration, else whatever the admin binds; VelaUX logs a warning for writing roles bound to nothing |
| `kubevela:ux` (legacy) | VelaUX on installs that bound only this group (`AsUXDefaultGroup`) | chart ClusterRoleBinding `clustergateway:kubevela:ux`, kept for older VelaUX | `cluster-admin` |
| project groups (existing) | non-admins in a project | KubeVela | unchanged |

```go
// pkg/server/domain/service/cluster_ux.go: ClusterRole kubevela:ux:reader
var uxReaderRules = []rbacv1.PolicyRule{
	{APIGroups: []string{""}, Resources: []string{"configmaps"}, ResourceNames: []string{"vela-addon-registry"}, Verbs: []string{"get"}},
	{APIGroups: []string{"core.oam.dev"}, Resources: []string{"applications", "resourcetrackers", "componentdefinitions", "traitdefinitions",
		"policydefinitions", "workflowstepdefinitions", "sourcedefinitions", "definitionrevisions"}, Verbs: []string{"get", "list", "watch"}},
	{APIGroups: []string{"config.oam.dev"}, Resources: []string{"configs", "configtemplates"}, Verbs: []string{"get", "list", "watch"}},
	{APIGroups: []string{"cue.oam.dev"}, Resources: []string{"packages"}, Verbs: []string{"get", "list", "watch"}},
}
```

`bindGroup` writes a ClusterRoleBinding named after the group, and deletes and remakes it when `roleRef` differs.

### 3.9 Timeouts, limits and caches

| What | Value | Where |
|---|---|---|
| Rotation overlap | old key ends 1h after rotation, or sooner if it already would | `serviceKeyRotationOverlap`, `service_key.go:53` |
| Successor key life | the old key's original life, capped at the current lifetime | `successorLifetime` |
| Expiry slack | a requested `expiresAt` may pass now + lifetime by 1 minute | `CreateServiceKey` |
| Last-use write | at most once a minute per key or integration, sooner when the address or subject changes | `serviceKeyUseInterval`, `tokenUseInterval` |
| JWKS and discovery calls | 10s timeout; TLS >= 1.2 with a CA bundle | `verifier`, `token_integration.go` |
| OIDC keys re-read on a signature failure | at most once a minute | `providerReread` |
| Installed integrations | applied at start and every 5 minutes | `keepInstalledIntegrations`, `pkg/server/installed_integrations.go` |
| Account call-limit cache | 30s (cleared on user update) | `accountLimitFor` |
| Rate limiter | key forgotten after 10 minutes idle, sweep at most once a minute | `pkg/server/utils/ratelimit/ratelimit.go` |
| Portal-signed token life | 5 minutes, `iat` up to 60s ahead | `portalIdentityLifetime`, `portal_trust.go:50` |
| Portal reuses a signed token | until 80% of its life; a token with no `iat` needs > 1 minute left | `identityRenewAt`, `portal_identity.go:54` |
| SSO ID token refresh | at 80% of its life, single-flight per user | `renewLogin` |
| Hub trust cache | 10s per replica | `portalTrustCacheFor` |
| Groups from one token remembered | 2h | `portalTokenGroupsKept` |
| Join token life | 1h | `joinTokenLifetime` |
| Hub join call timeout | 30s | `joinTimeout` |
| Hub join retry | 10s, doubling, at most 1 minute; starts once the listener is open; a 4xx refusal is retried only when the token comes from a file or Secret | `server.go:301`, `nextJoinWait` |
| Local hub token | renewed 15 minutes before expiry; loop every 5 minutes | `localTokenRenewBefore`, `keepLocalHubToken` |
| Health checks | every 30s; 10s per hub | `RunHealthChecks`, `hubCheckTimeout`, `hub_health.go` |
| Hub transport | 60s response header timeout | `HubTransport` |
| Hub key renewal | at 67% of its life (0 or >= 100 falls back to 67); a key with no known start is taken to have lived 90 days | `DefaultHubKeyRenewAt`, `dueForRenewal` |
| Required groups re-read after a 403 | at most every 10s per hub | `hubRereadEvery`, `hub_groups.go` |
| All Hubs read | 15s per hub, 25 at once (also the background refresh slots) | `hubReadTimeout`, `maxHubReads`, `all_hubs.go` |
| All Hubs cache | fresh 30s, stale up to 60s age, refresh after 30s, kept warm 10m, on screen 45s, failure kept 30s, `fresh=true` within 10s of a good read served from cache, LRU by bytes up to 512 MiB | `hubRead*`, `hubFreshEvery`, `DefaultHubCacheBytes` |
| All Hubs refresh tick | 1s | `RunRefresh`, `server.go` |
| Hub busy wait | waits once if `Retry-After` <= 2s | `hubBusyWaitedFor` |
| All Hubs page | waits 3s for slow hubs; at most 500 per page | `hubPageWait`, `maxHubPage`, `all_hubs_page.go` |
| Version diffs | at most 10000 paths | `maxDiffs`, `all_hubs_group.go` |
| Release step | 8 hubs at once | `releaseHubsAtOnce`, `release.go` |
| Release watch poll | tick 30s; watch interval default 5m, minimum 1m | `server.go`, `defaultWatchInterval`, `minWatchInterval` |
| Release-watch leader election | lease 15s, renew 10s, retry 2s | `portalLeaseTiming`, `pkg/server/portal_leader.go` |
| SCIM lease | ttl 30s, wait 20s, work deadline 20s, retry jitter 20 to 80ms, takeover claim 1h | `defaultLease`, `pkg/server/domain/service/lease.go` |
| SCIM | at most 2 live secrets; at most 200 results | `maxLiveScimSecrets`, `ScimMaxResults` |
| KubeVela version read | cached 1 minute per reader | `kubeVelaVersionTTL`, `kubevela_version.go` |
| Shutdown | 20s grace; the command waits 25s | `shutdownGrace`, `cmd/server/app/server.go` |
| Serving TLS | CA 10 years, certificate 1 year, renewed 30 days before its end or when hosts change; ECDSA; TLS >= 1.2; checked hourly | `pkg/server/utils/servingtls/servingtls.go` |

Rate-limit keys (`callAllowed`, `authentication.go`): a portal background call `"background\x00"+keyID` (server limits
only); a call with a key `"user\x00"+user+"\x00"+keyID`; a session `"user\x00"+user`; a user's `CallLimit` replaces the
server rate, even when the server limit is 0; sign-in counts `name+"\x00"+address`, then `address` against the source
limits, and an empty name skips the first.

## 4. Error codes

Defined in `pkg/server/utils/bcode/`. Messages are exact.

### 4.1 `026_service_key.go`

| Var | HTTP | Code | Message |
|---|---|---|---|
| `ErrServiceKeyInvalid` | 401 | 26001 | the service key is invalid |
| `ErrServiceKeyScope` | 400 | 26002 | the service key scope is not supported |
| `ErrActAsRequired` | 401 | 26003 | a request with a service key must carry the identity of the user it is for |
| `ErrServiceKeyNotFound` | 404 | 26004 | the service key does not exist |
| `ErrServiceKeyAllowedFrom` | 400 | 26005 | each network a service key is limited to must be a CIDR or an IP address |
| `ErrServiceKeyExpiry` | 400 | 26006 | a service key may live at most 90 days; rotate it before then |
| `ErrServiceKeyRotated` | 409 | 26007 | the service key has been rotated already; use its replacement |
| `ErrIdentityRequired` | 401 | 26008 | a request with a service key must carry the user's identity token |
| `ErrIdentityInvalid` | 401 | 26009 | the user's identity token is not one this hub trusts; sign in again |
| `ErrPortalTrustInvalid` | 400 | 26011 | the portal trust needs https issuers with their audiences, a base64 Ed25519 portal key, and, for jobs, service accounts or names a new one may have |
| `ErrIdentityNoEmail` | 400 | 26012 | your account has no email address, and hubs know people by email; ask an admin to add one |
| `ErrIdentityExpired` | 401 | 26013 | your sign-in has ended; sign in again to read hubs |
| `ErrServiceKeyPermissions` | 400 | 26015 | a personal or service access key names the permission sets it is limited to, such as applications-read (or applications:read), and on a Global Portal the hubs-* sets and any hub labels as key=value; a portal access key names neither |
| `ErrServiceKeyAction` | 403 | 26016 | none of this key's permission sets allows that |
| `ErrServiceKeyHubLabels` | 403 | 26017 | this service key only manages hubs carrying its labels |
| `ErrIdentityConnector` | 403 | 26018 | this hub does not take sign-ins from the login provider you used |
| `ErrServiceKeyAccount` | 400 | 26019 | a service access key names a service account made on this VelaUX, and only a service access key names one |
| `ErrIdentityNameTaken` | 403 | 26020 | this hub has a user of its own with the Global Portal service account's name; rename one of them |
| `ErrServiceKeysOff` | 403 | 26022 | service access keys are switched off here; machines sign in through token integrations |
| `ErrIdentityJobAccount` | 403 | 26023 | the Global Portal maps this CI job to an account this hub does not let it act as: a hub admin can allow the account under the hub's portal trust |
| `ErrPortalTrustSetByInstall` | 400 | 26024 | the login providers and groups this hub takes are set by the install; change them there |
| `ErrIdentityGroups` | 403 | 26025 | this hub takes only members of certain groups, and you are in none of them |
| `ErrPersonalKeysOff` | 403 | 26026 | personal access keys are switched off here |
| `ErrActAsName` | 400 | 26027 | the user a service key acts as has a name no user may have |

26010, 26014 and 26021 are unused. Known bug: 26006 says "at most 90 days" whatever `--service-key-lifetime` is set
to. 26001 covers every key refusal that must not say which check failed (format, unknown or case-different ID, hash,
scope, holder gone or remade, not a service account made here, outside allowed networks, expired); a disabled holder
gives 14012 instead. On the portal, `ClosedTo` rewrites 26025 as "<hub alias or name> takes only members of certain
groups, and you are in none of them"; groups are logged, never returned. With `--portal-required-groups` set, every
portal-signed person is refused with 26025, since only IdP groups from an SSO ID token are checked, not SCIM groups
(inferred from code, unverified by test).

### 4.2 `027_hub.go`

| Var | HTTP | Code | Message |
|---|---|---|---|
| `ErrHubNotFound` | 404 | 27001 | the hub does not exist |
| `ErrHubExists` | 400 | 27002 | a hub with this name already exists |
| `ErrHubKeyInvalid` | 400 | 27003 | the hub's key must be a service key from that hub (vsk_...) |
| `ErrHubURLInvalid` | 400 | 27004 | the hub's URL must be an https address with no path (http only for localhost) |
| `ErrHubUnreachable` | 502 | 27005 | the hub cannot be reached |
| `ErrAllHubsListUnknown` | 400 | 27006 | All Hubs does not list that |
| `ErrHubLabelInvalid` | 400 | 27007 | hub labels follow Kubernetes label syntax: a key like env or example.com/team, and a value of letters, digits, '-', '_' and '.' |
| `ErrJoinTokenInvalid` | 401 | 27008 | the join token is invalid, has ended, or has been used; ask the portal's admin for a new one |
| `ErrAllHubsPage` | 400 | 27009 | a page of All Hubs takes a limit of 1 or more, and a cursor from the page before; start again from the first page |
| `ErrAllHubsVersionNotFound` | 404 | 27010 | no hub holds that version |
| `ErrReleaseNotFound` | 404 | 27011 | no such release |
| `ErrReleaseNotReady` | 400 | 27012 | the release is not ready for that: deploy comes once, after staging; promote follows a deploy; a done or stopped release goes no further |
| `ErrReleaseInvalid` | 400 | 27013 | a release is either a whole definition (a ComponentDefinition, TraitDefinition, PolicyDefinition or WorkflowStepDefinition with a name and a spec) or an addon or crate with a name, a version and a registry |
| `ErrReleasePathInvalid` | 400 | 27014 | each step on a release path needs its own name and at least one hub label, key=value |
| `ErrReleaseConflicts` | 409 | 27015 | the release has conflicts on this step; acknowledge each one before going on |
| `ErrReleasePathMissing` | 400 | 27016 | set the portal's release path before staging a release |
| `ErrReleaseConflictNotFound` | 404 | 27017 | the release has no such conflict |
| `ErrArtifactRegistryNotFound` | 404 | 27018 | no such registry |
| `ErrArtifactRegistryExists` | 400 | 27019 | a registry with this name already exists |
| `ErrArtifactRegistryInvalid` | 400 | 27020 | a registry is a lower-case name and an oci:// address (host, optional path, no query); plain http only for localhost |
| `ErrInstallInvalid` | 400 | 27021 | a release install is an addon or a crate, with a name, a version and a registry |
| `ErrInstallUnsupported` | 400 | 27022 | this hub has no component definition of that kind; installing addons and crates as components needs KubeVela v1.12.0-alpha.3 or later with EnableAddonComponent or EnableCrateComponent |
| `ErrInstallRegistryMissing` | 400 | 27023 | this hub has no registry of that name for that kind |
| `ErrArtifactRegistryInUse` | 400 | 27024 | a release watch reads this registry; remove the watch first |
| `ErrReleaseWatchNotFound` | 404 | 27025 | no such release watch |
| `ErrReleaseWatchExists` | 400 | 27026 | a release watch with this name already exists |
| `ErrReleaseWatchInvalid` | 400 | 27027 | a release watch needs a lower-case name, an addon or crate kind, an artifact, the hubs' registry name, a repository path with no '..', a semver range if any, and an interval of a minute or more |
| `ErrReleaseWatchRunAs` | 400 | 27028 | a release watch runs as a service account on the portal |
| `ErrReleaseWatchVersionNotFound` | 404 | 27029 | the watched repository holds no such version |
| `ErrExperimentalFeatureUnknown` | 400 | 27030 | no such experimental feature |
| `ErrReleasesOff` | 404 | 27031 | Rollouts is an experimental feature that is switched off; an admin can switch it on in Platform settings |
| `ErrExperimentalFeatureNotEnabled` | 400 | 27032 | this experimental feature is not enabled here; VelaUX must be started with its feature gate |
| `ErrRolloutsNotEnabled` | 404 | 27033 | Rollouts is an experimental feature that is not enabled; start VelaUX with --feature-gates=EnableRollouts=true |
| `ErrInstallVersionUnavailable` | 400 | 27034 | this hub's registry does not serve that version |

`JoinHub` replaces the 27005 message with "the Global Portal cannot reach the hub at <url> with the key it brought:
<err>".

### 4.3 `028_token_integration.go`

| Var | HTTP | Code | Message |
|---|---|---|---|
| `ErrTokenIntegrationInvalid` | 400 | 28001 | a token integration needs a name, a type (okta, github, kubernetes or oidc), an https issuer (plain http only on this machine), an audience, and any CA bundle as PEM |
| `ErrTokenRuleClaims` | 400 | 28002 | each token rule names at least one claim to match, each with a value and equals, prefix or glob |
| `ErrTokenRuleGlob` | 400 | 28003 | glob patterns in token rules are switched off here; match by equals or prefix, or switch globs on |
| `ErrTokenUntrusted` | 401 | 28004 | the token is not one this VelaUX trusts; check its issuer, audience and expiry against a token integration |
| `ErrTokenNoRule` | 403 | 28005 | the token is trusted, but no rule on its token integration matches it |
| `ErrTokenAccount` | 403 | 28006 | the token rule's service account is gone or was made again since the rule; save the rule again to point it at the account as it is now |
| `ErrTokenIntegrationNotFound` | 404 | 28007 | the token integration does not exist |
| `ErrTokenIntegrationInstalled` | 400 | 28008 | the token integration is set by VelaUX's install; change it in the install's tokenIntegrations |
| `ErrTokenAccountInstalled` | 400 | 28009 | the service account is set by VelaUX's install; only the install's token integrations act as it |
| `ErrTokenIntegrationExists` | 409 | 28010 | a token integration of that name already exists |
| `ErrTokenIntegrationSameIssuer` | 400 | 28011 | another token integration already trusts this issuer and audience, and only one could match a token; add the rules to that one |
| `ErrTokenRuleAccount` | 400 | 28012 | each token rule acts as a service account made on this VelaUX, on the Users page; make it there first |

### 4.4 `029_rate_limit.go`

| Var | HTTP | Code | Message |
|---|---|---|---|
| `ErrRateLimited` | 429 | 29001 | too many requests; wait a moment and try again |
| `ErrCallLimitInvalid` | 400 | 29002 | a call limit is 0 or more calls a second, and, above 0, a burst of 1 or more |

29001 sets `Retry-After`. 29002 comes from `callLimit` on user create and update.

### 4.5 `031_permission_set.go`

| Var | HTTP | Code | Message |
|---|---|---|---|
| `ErrPermissionSetNotFound` | 404 | 31001 | the permission set does not exist |
| `ErrPermissionSetExists` | 400 | 31002 | a permission set with this name already exists |
| `ErrInvalidPermissionSet` | 400 | 31003 | a permission set needs a name and rules, each with resources and actions |
| `ErrPermissionSetBuiltIn` | 400 | 31004 | a built-in permission set cannot be changed or deleted |
| `ErrPermissionSetGranted` | 400 | 31005 | the permission set is still granted; revoke its grants first |
| `ErrInvalidGrant` | 400 | 31006 | a grant needs a project, or * for every project, and a user, group or service account |
| `ErrGrantNotFound` | 404 | 31007 | the grant does not exist |
| `ErrSubjectNotFound` | 404 | 31008 | no user or service account has this name |
| `ErrKeySetMissing` | 403 | 31009 | this key names a permission set this hub does not hold; create it here, or take it off the key |
| `ErrKeyNotLimited` | 400 | 31010 | a Global Portal's key acts for the user each call names; check that user's access instead |

### 4.6 `032_scim.go`

| Var | HTTP | Code | Message |
|---|---|---|---|
| `ErrScimSecretInvalid` | 401 | 32001 | the SCIM secret is invalid |
| `ErrScimSecretNotFound` | 404 | 32002 | the SCIM secret does not exist |
| `ErrScimSecretLimit` | 409 | 32003 | two SCIM secrets are live already; revoke one before making another |
| `ErrScimSecretExpiry` | 400 | 32004 | a SCIM secret's expiry must be in the future |
| `ErrScimBehindPortal` | 409 | 32005 | this hub takes its users and groups from a Global Portal; provision the portal instead |
| `ErrScimSecretElsewhere` | 401 | 32006 | a SCIM secret is only for the SCIM endpoints |
| `ErrScimSettingsInvalid` | 400 | 32007 | the SCIM settings name a personal detail or a deletion VelaUX does not know |
| `ErrScimBusy` | 503 | 32008 | another VelaUX replica is applying a SCIM change; try again shortly |

SCIM route messages that are not bcodes: "a SCIM secret is required as the bearer token", "the SCIM secret is
invalid"; 500 detail "the request failed; the cause is in VelaUX's log"; `/.search` 501 "searching every resource type
at once is not offered; search /Users/.search or /Groups/.search".

### 4.7 Added to existing files

| File | Var | HTTP | Code | Message |
|---|---|---|---|---|
| `012_authentication.go` | `ErrPasswordSignInNeedsDex` | 400 | 12014 | password sign-in can only be switched off with SSO by dex as the login mode |
| `012_authentication.go` | `ErrPasswordSignInNoSSOAdmin` | 400 | 12015 | no enabled admin has signed in through SSO yet, so no admin could sign in without a password; sign in as one through SSO first |
| `012_authentication.go` | `ErrPasswordSignInOff` | 400 | 12016 | password sign-in is switched off; allow it again in Platform settings first |
| `012_authentication.go` | `ErrPasswordSessionEnded` | 401 | 12017 | password sessions were ended; sign in again through SSO |
| `012_authentication.go` | `ErrLoginSetByInstall` | 400 | 12018 | how users sign in is set by the install; change it there |
| `014_user.go` | `ErrUserDisabled` | 401 | 14012 | the user is disabled |
| `014_user.go` | `ErrServiceAccountSignIn` | 400 | 14013 | a service account never signs in, so it has no password or email; use a service access key |
| `014_user.go` | `ErrLastAdmin` | 400 | 14020 | this is the only admin who can sign in; make another admin first |
| `014_user.go` | `ErrUserInstalled` | 400 | 14021 | the service account is set by VelaUX's install; to remove it, drop it from the install's tokenIntegrations |
| `007_definition.go` | `ErrDefinitionSpecInvalid` | 400 | 70007 | a definition's spec to apply must be an object |

`ErrSessionEnded` (`012_authentication.go`) keeps its code; its comment no longer lists "disabled", since a disabled
user now gets 14012.

### 4.8 Messages that are not bcodes

| Where | Message |
|---|---|
| Hub join (logged on the hub) | "the portal URL %q must be https (http only for localhost)"; "--portal-ca-bundle holds no PEM certificate"; "the portal refused the join: <reason>" (`JoinRefusedError`, 4xx); "joining the portal: <reason>" (5xx or transport, retried); "no join token yet" (`ErrNoJoinToken`) |
| Health (`hub_health.go`) | "the hub refused the portal's service key" (401 or 403); "the hub answered <status>"; "the hub's system info could not be read: ..."; "the hub's CA bundle holds no certificate" |
| Trust drift (`checkTrust`, `hub_health.go:239`) | "does not trust this portal's login provider, so refuses everyone signed in with it"; "does not trust this portal's key, so refuses everyone with a local account here"; "lets the portal name users without proof of who they are"; "takes every platform role, admin included, on this portal's word, so whoever controls this portal controls it" |
| Identity verify (logged on the hub; the caller sees 26009) | "not an identity"; "made for another key"; "made to last too long"; "ended, or not begun"; "not a service account name"; "no email"; "not a limit"; "not a list of groups"; "not a token in its compact form"; "not an EdDSA token"; "the token carries no verified email"; "issued by <iss>; this hub trusts <issuer>, velaux-portal (portal-signed)" or "it names no issuer; ..." |
| All Hubs | "your roles on this hub do not allow it" (403); "this hub is busy; it asks to be called again in <d>" |
| Release skips | "KubeVela version not known yet: the hub has not answered"; "KubeVela <v> is not a version rollouts can read"; "KubeVela <v>; rollouts need 1.12 or later" |
| Release conflicts | drift: "the hub holds a version no release put there" (definition), "installed on the hub outside rollouts; deploying takes it over" (install), "changed on the hub since release <id>"; in-flight: the other release's ID; wont-apply: the hub's refusal |
| Release watch `lastError` | "reading the registry: ..."; "staging <v>: ..." |
| Lease | "another replica is doing this; try again shortly" (`errLeaseBusy`, internal) |
| Config `Validate` | as quoted in section 3.1, plus "--disable-password-login needs --sso: local sign-in is passwords" and "--sso needs --public-url, the address Dex sends users back to" |

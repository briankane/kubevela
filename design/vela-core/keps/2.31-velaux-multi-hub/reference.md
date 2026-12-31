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

Two files sit beside this one. [route-access.txt](route-access.txt) is the permission every route checks, copied from
the code (section 2.0). [scim.md](scim.md) is the SCIM contract in full (section 2.11).

"New" below means not in the parent commit `3d8c4ec8`; "existing" means it was there and is unchanged unless the line
says how.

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

Built-in permission sets are these, exactly (`pkg/server/domain/service/permission_set.go`; `resourceProject` is
`project:{projectName}`, `resourceDefinitions` `definition:*`, `resourceProjectDefinitions`
`project:{projectName}/definition:*`, `resourceHubs` `hub:*`; an empty `Effect` is Allow):

```go
var builtInPermissionSets = []*model.PermissionSet{
	{Name: "health-reader", Alias: "Health Reader",
		Description: "Each application's health, and the projects it is in.",
		Rules: []model.PermissionRule{
			{Resources: []string{resourceProject}, Actions: []string{actionDetail, actionList}},
			{Resources: []string{"project:{projectName}/application:*"}, Actions: []string{actionList, actionHealth}},
		}},
	{Name: "catalog-reader", Alias: "Catalog Reader",
		Description: "Projects, applications and environments as entities, with their health; no specs or values.",
		Rules: []model.PermissionRule{
			{Resources: []string{resourceProject}, Actions: []string{actionDetail, actionList}},
			{Resources: []string{"project:{projectName}/application:*"}, Actions: []string{actionList, actionDetail, actionHealth}},
			{Resources: []string{"project:{projectName}/environment:*"}, Actions: []string{actionList, actionDetail}},
		}},
	{Name: "schema-reader", Alias: "Schema Reader",
		Description: "Definition and config template schemas, for forms and validation.",
		Rules: []model.PermissionRule{
			{Resources: []string{resourceDefinitions}, Actions: []string{actionList, actionSchema}},
			{Resources: []string{"configTemplate:*"}, Actions: []string{actionList, actionSchema}},
			{Resources: []string{resourceProjectDefinitions}, Actions: []string{actionList, actionSchema}},
			{Resources: []string{"project:{projectName}/configTemplate:*"}, Actions: []string{actionList, actionSchema}},
		}},
}

// keySets stand for what keys could name before sets; init appends them to builtInPermissionSets.
var keySets = []*model.PermissionSet{
	{Name: "applications-read", Alias: "Applications (read)",
		Description: "Read applications and everything under them; nothing that changes them.",
		Rules: []model.PermissionRule{
			{Resources: []string{"project:{projectName}/application:*"}, Actions: []string{actionList, actionDetail}},
			{Resources: []string{
				"project:{projectName}/application:*/component:*",
				"project:{projectName}/application:*/component:*/trait:*",
				"project:{projectName}/application:*/envBinding:*",
				"project:{projectName}/application:*/envBinding:*/record:*",
				"project:{projectName}/application:*/policy:*",
				"project:{projectName}/application:*/revision:*",
				"project:{projectName}/application:*/source:*",
				"project:{projectName}/application:*/trigger:*",
				"project:{projectName}/application:*/workflow:*",
				"project:{projectName}/application:*/workflow:*/record:*",
			}, Actions: []string{actionList, actionDetail}},
		}},
	{Name: "projects-read", Alias: "Projects (read)", Description: "Read projects, not their members, configs or secrets.",
		Rules: []model.PermissionRule{{Resources: []string{resourceProject}, Actions: []string{actionList, actionDetail}}}},
	{Name: "clusters-read", Alias: "Clusters (read)", Description: "Read clusters.",
		Rules: []model.PermissionRule{{Resources: []string{"cluster:*"}, Actions: []string{actionList, actionDetail}}}},
	{Name: "definitions-read", Alias: "Definitions (read)", Description: "Read definitions and releases.",
		Rules: []model.PermissionRule{{Resources: []string{resourceDefinitions, "release:*"}, Actions: []string{actionList, actionDetail}}}},
	{Name: "addons-read", Alias: "Addons (read)", Description: "Read addons and which are enabled, not their status, which holds their args.",
		Rules: []model.PermissionRule{
			{Resources: []string{"addon:*"}, Actions: []string{actionList, actionDetail}},
			{Resources: []string{"addon:*"}, Actions: []string{actionStatus}, Effect: permissionDeny},
		}},
	{Name: "definitions-write", Alias: "Definitions (roll out)", Description: "Apply a global definition's spec, and stage and move releases.",
		Rules: []model.PermissionRule{
			{Resources: []string{resourceDefinitions}, Actions: []string{actionApply}},
			{Resources: []string{"release:*"}, Actions: []string{"create", "update"}},
		}},
	{Name: "hubs-read", Alias: "Hubs (read)", Description: "Read a Global Portal's hubs.",
		Rules: []model.PermissionRule{{Resources: []string{resourceHubs}, Actions: []string{actionList, actionDetail}}}},
	{Name: "hubs-write", Alias: "Hubs (add and edit)", Description: "Add and edit a Global Portal's hubs.",
		Rules: []model.PermissionRule{{Resources: []string{resourceHubs}, Actions: []string{"create", "update"}}}},
	{Name: "hubs-delete", Alias: "Hubs (remove)", Description: "Remove a Global Portal's hubs.",
		Rules: []model.PermissionRule{{Resources: []string{resourceHubs}, Actions: []string{"delete"}}}},
	{Name: "hubs-join", Alias: "Hubs (join tokens)", Description: "Mint the tokens hubs join a Global Portal with.",
		Rules: []model.PermissionRule{{Resources: []string{resourceHubs}, Actions: []string{"join"}}}},
}
```

All thirteen are part of this feature: `permission_set.go` does not exist at `3d8c4ec8`, and no built-in set did. A
rebuild ships all of them, `health-reader`, `catalog-reader` and `schema-reader` included. As built, no route checks
`health`, `schema` or `spec` (section 2.0), so `health-reader` reaches only the project and application lists, and
`schema-reader` only the definition and config template lists.

How sets behave:

- `Init` upserts every built-in set at each start: missing ones are added, and an existing record has its alias,
  description and rules overwritten and `BuiltIn` set. Built-in sets cannot be changed or deleted (31004).
- A set that is still granted cannot be deleted (31005). A grant names a set that exists, a project (`*` for all) and a
  subject; the subject itself is not checked, so a grant to a user who does not exist is accepted.
- A grant in one project carries only the set's rules whose every resource is `project:{projectName}` or starts
  `project:{projectName}/` (`onProject`), with `{projectName}` replaced. A grant on `*` carries every rule, with
  `{projectName}` replaced by `*`. Platform checks see only `*` grants (`grantedPermissions(..., withPlatform)`).
- A `user` grant matches a person of that name, never a service account; a `serviceAccount` grant matches only a
  service account; a `group` grant matches when the group is in `User.Groups` (`grantedTo`).
- `KeySetFor` maps the old key permission names to sets (`keySetNames`); any other name is taken as a set name:

  | Old name | Set | Set alias |
  |---|---|---|
  | `applications:read` | `applications-read` | Applications (read) |
  | `projects:read` | `projects-read` | Projects (read) |
  | `clusters:read` | `clusters-read` | Clusters (read) |
  | `definitions:read` | `definitions-read` | Definitions (read) |
  | `addons:read` | `addons-read` | Addons (read) |
  | `definitions:write` | `definitions-write` | Definitions (roll out) |
  | `hubs:read` | `hubs-read` | Hubs (read) |
  | `hubs:write` | `hubs-write` | Hubs (add and edit) |
  | `hubs:delete` | `hubs-delete` | Hubs (remove) |
  | `hubs:join` | `hubs-join` | Hubs (join tokens) |

  The four `hubs-*` sets (`hubManagementSets`) may be named only by keys made on a portal.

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

Release fields, as `releaseOf` and the step code fill them (`pkg/server/domain/service/release.go`):

| Field | Definition release | Install release |
|---|---|---|
| `Kind` | `definition` | `addon` or `crate` |
| `Type` | the hub's type for the kind: `component`, `trait`, `policy`, `workflowstep` (see section 2.8) | the install kind again (`addon` or `crate`) |
| `Name` | `metadata.name` of the staged object | the addon or crate name, a DNS-1123 label |
| `Version` | the All Hubs version id: the first 7 hex characters of `sha256` over the canonical JSON of `{"<field>": <spec>}`, where `<field>` is `component`, `trait`, `policy` or `workflowStep` (section 2.7) and `<spec>` is the staged `spec` as given, not round-tripped through the typed `v1beta1` spec (Known gap, section 2.8) | the tag, as given |
| `Spec` | the object's `spec`, as given | `ApplyInstallRequest{version, registry, properties}` as JSON (no `release`) |

- `ID` is `randomHex(6)` (12 hex characters). `Step` is `-1` until the first deploy. `Steps` has one entry per release
  path step, in path order; each hub sits in the first step whose labels it carries all of (`stepOf`), and a hub
  matching no step is in none.
- `ReleaseHub.Result` is the hub's `ApplyDefinitionResponse.result` (`created`, `changed`, `unchanged`) from the last
  call, dry run or not; `Differs` likewise. `Error` is the hub's refusal text, `Applied` and `By` are set only by a real
  apply. A step has failed when any of its hubs has an `Error` (`stepFailed`); skipped hubs are never called.
- Conflict IDs are `<kind>/<hub>` for `drift` and `wont-apply`, and `in-flight/<releaseID>` for `in-flight`, so the
  acknowledge route's `{conflictKind}/{conflictOf}` is the conflict ID split at its slash: `conflictOf` is a hub name,
  or for `in-flight` the other release's ID. `in-flight` conflicts have `Step` `-1` and block every step; another
  release conflicts when it has the same `Name`, `Type` and `Kind` and is neither `done` nor `stopped`.
- `wont-apply` is raised only by a dry run (staging, or the check before a deploy or promote). A real apply that a hub
  refuses leaves the step `failed`; promoting a failed release applies the same step again, to every hub in it.
- Before each deploy or promote the target step's hubs are worked out again from the current hubs and labels
  (`rejoin`): hubs that now belong are added, hubs that no longer do are dropped, and the rest keep their results. Its
  conflicts are then found again, keeping the acknowledgement of any conflict with the same ID.
- There is no delete. `stop` only sets `stopped`: nothing is uninstalled or rolled back on any hub.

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
| `SignIn` | `string` | How the user last signed in: `password` (`SignInPassword`), or `sso:` and the Dex connector ID, such as `sso:okta-eu`. |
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
| `Provisioned` | `bool` | Managed by an IdP over SCIM. |
| `ScimUserName`, `ExternalID` | `string` | The provider's userName and id. |
| `ScimDeleted` | `bool` | Deleted by the provider: disabled and kept, gone from SCIM. |
| `GivenName`, `FamilyName`, `FormattedName`, `Title`, `Department` | `string` | Personal details, each kept only where `ScimSettings.Fields` allows. |
| `EmailType` | `string` | Provider's type for `Email`, such as `work`. |
| `AliasFromName` | `bool` | Alias SCIM made from the name when the provider gave no displayName. |
| `Masked` | `bool` | Deleted user whose alias and email are masked. |

`TokenGeneration` (only tokens issued at the user's current generation are accepted) and the session JWT's
`generation` claim are existing, not new.

`User.Groups` is kept by `SetSignInGroups` and `SetScimGroups`: `SignInGroups` in order, then each `ScimGroups` entry
not already there. `ScimGroups` is stored sorted.

`CustomClaims` (VelaUX session JWT) gains `via`, `password` (`SignInPassword`) or `sso` (`SignInSSO`), read as
`password` when absent, and `signedInAt` (Unix seconds, kept through refresh, read as `nbf` when absent).

`pkg/server/domain/model/project.go`: `ProjectUser` gains `GroupRoles []string` (`json:"groupRoles,omitempty"`, JSON
serializer), the subset of `UserRoles` that group mappings gave. A group sync keeps every role in `UserRoles` that is
not in `GroupRoles` (given by hand), then adds what the groups grant now, and records those it added as the new
`GroupRoles`; a membership left with no roles is removed (`groupProjectRoles`). Platform roles work the same way
through `User.UserRoles` and `User.GroupPlatformRoles` (`groupPlatformRoles`). Reads use `UserRoles` alone, which
already holds both.

`pkg/server/domain/model/system_info.go` gains `ExperimentalFeatures []string`, `SSOOnly bool`,
`PasswordSessionsEndedAt int64` (Unix seconds) and `Scim ScimSettings`. `UpdateDexConfig` gains
`PasswordSignIn *bool`, which turns Dex's password database on or off.

### 1.7 Migrations

Migrations are recorded by name in the existing `vela_migration` table and run once each, in this order, at RBAC
`Init` (`permissionMigrations`, `pkg/server/domain/service/rbac.go`). The first three are existing; the four below are
new:

| Name | What it does |
|---|---|
| `2026-11-25-config-view-properties` | Every `config-view` permission (platform and project) that has `detail` and lacks `properties` gains `properties`. |
| `2026-11-25-role-management-permission-sets` | Every `role-management` permission gains `permissionSet:*` (platform) or `project:<p>/permissionSet:*` (project). |
| `2026-11-25-key-permission-sets` | Every service key's `Permissions`, and every token rule's, are mapped through `KeySetFor` and sorted. |
| `2026-11-30-writing-role-groups` | On a hub only: binds `kubevela:ux:role:<role>` to `cluster-admin`, where no ClusterRoleBinding of that name exists, for each platform role but `admin` that writes to the cluster. A role writes when one of its Allow permissions has an action other than `detail`, `list` or `properties` on a resource whose type is `*`, `cluster`, `addon`, `addonRegistry`, `config`, `definition`, `sharedWorkflow`, `defkit` or `package` (`writesToCluster`, `role_groups.go`). |

The defaults also change for new installs: `config-view` has `detail, list, properties`, and both `role-management`
templates name `permissionSet:*`. Every user, whatever their roles, also holds `hub:*` `list` (`hub-list`, added in
`GetUserPermissions` beside the existing `cloudshell` default), so anyone signed in to a portal can list hubs.

## 2. REST API

All routes are under `/api/v1` unless they start `/scim/v2` or `/hubs/`. The permission column is
`resource:action` as recorded in [route-access.txt](route-access.txt) (section 2.0); `signed-in` means no RBAC filter,
`public` no sign-in, `scim-secret` a SCIM secret as bearer. No built-in role but `admin` holds any of the new resources
(comments in `ResourceMaps`, `pkg/server/domain/service/rbac.go`), with one exception: every user holds `hub:*`
`list` (section 1.7). Request and response types are in `pkg/server/interfaces/api/dto/v1/types.go` and
`dto/v1/scim.go`.

Mode is decided by `InitAPIBean(mode)` (`pkg/server/interfaces/api/interfaces.go:77`). A portal registers only:
authentication, users, system info, RBAC, permission sets, hubs, hub settings, hub join, service keys, token
integrations, customisation, All Hubs, releases, artifact registries, release watches, SCIM secrets, SCIM settings and
SCIM. A hub registers everything it had, plus service keys, token integrations, SCIM, portal trust, permission sets
and release installs.

### 2.0 Route permissions and the action vocabulary

[route-access.txt](route-access.txt) is `pkg/server/interfaces/api/testdata/route_access.txt` at `764a4728`, unchanged:
416 lines, 307 for a hub and 109 for a portal. `TestEveryRouteAsksForAPermission` (`route_auth_test.go`) writes it
with `-update-route-access` and fails when the routes differ from it, so it is the access of every route, existing
and new. A rebuild that matches it has the same 403s. Each line is:

```text
<mode> <METHOD> <path> <access>
```

- `<mode>` is `hub` or `portal`: the routes `InitAPIBean(mode)` registers in that mode.
- `<path>` is the route as registered, with go-restful path parameters (`{appName}`). The parameter names matter:
  RBAC reads a resource's name from the parameter its `ResourceMaps` entry names (`pathName`).
- `<access>` is one or more `resource:action` pairs, one per permission filter on the route, separated by spaces;
  every one must pass. A `resource` with a slash is a path in `ResourceMaps` (`project/config` is `config` under
  `project`). `signed-in`, `public` and `scim-secret` are as above. The test records each filter's permission with the
  request unauthenticated, so a filter that chooses between two checks shows the one it falls back to: the config
  template reads show `config:<action>` but pass first on `configTemplate:<action>` where the caller holds it
  (`templateCheck`, `config.go`), and the release install routes show the real-apply check, not the dry-run one
  (section 2.8).

`public` routes are listed with a reason in `publicRoutes` (`route_auth_test.go`); the new one is
`POST /api/v1/hub_join/`: "a hub joining a portal, authenticated by the single-use join token it carries". `signed-in`
routes must be in `signedInRoutes`; the new ones and their reasons:

| Route | Reason |
|---|---|
| `GET /api/v1/permission_actions` | the actions there are, for the role editor |
| `GET /api/v1/system_info/` | the version, mode and sign-in settings every page reads |
| `GET /api/v1/service_keys/self` | the key the caller came with |
| `GET /api/v1/service_keys/self/trust` | what the hub takes from the key the caller came with |
| `POST /api/v1/service_keys/self/rotate` | rotates the key the caller came with |
| `GET /api/v1/hub_settings/` | how the hub picker groups hubs |
| `GET /api/v1/all/applications`, `GET /api/v1/all/{resource}` | asks each hub as the caller, so each hub's own permissions apply |
| `GET /api/v1/all/{resource}/{name}/versions/{id}` | asks the hub as the caller, so its own permissions apply |

SCIM routes are recognised by the `/scim/v2` prefix and need no entry.

**Actions.** An action is any string a route's `CheckPerm`, or a handler's `Allows`, names for a resource; each is
registered as it is named (`registerResourceAction`) and listed by `GET /permission_actions` (signed-in, both modes,
`[]PermissionAction{resource, actions, implies}`, sorted by resource, actions sorted). The base had the actions its
routes named; this merge adds:

| Action | On | Checked by |
|---|---|---|
| `status` | `addon`, `envBinding` | `GET /addons/{addonName}/status`; `GET /applications/{appName}/status` and `.../envs/{envName}/status`. All three checked `detail` at `3d8c4ec8`. |
| `resources` | `envBinding` | `GET .../envs/{envName}/resources` and `.../envs/{envName}/resource-tree`, which checked `detail` at `3d8c4ec8`. |
| `health`, `schema`, `spec` | any | No route at `764a4728`. They exist as parts of `detail` and in the built-in sets. |
| `properties` | `config`, `project/config` | Registered at start (`init` in `rbac.go`) and checked inside the handler, not by a route: `GET /configs/`, `GET /configs/{configName}` and `GET /projects/{projectName}/configs/{configName}` return a config's `properties` only to a caller holding `properties` on it, and drop them otherwise (`readsValues`, `config.go`); `?properties=exclude` drops them without a check. |
| `apply` | `definition` | `PUT /definitions/{definitionName}`, dry run included. |
| `join` | `hub` | `POST /hubs/join_tokens`. |
| `grant` | `permissionSet`, `project/permissionSet` | `POST` and `DELETE` on `/permission_sets/{setName}/grants...`. |
| `create`, `update`, `delete`, `list`, `detail` | the new resources below | their routes, as route-access.txt gives them. |

Implied actions (`impliedParts`): `detail` also allows or denies `health`, `status`, `resources`, `schema` and `spec`;
`update` also allows or denies `apply`. `properties` is not part of `detail`. `PermissionAction.implies` maps
`detail` and `update` to their parts on each resource that has them.

**Resources.** New in `ResourceMaps`, each with the path parameter that names it:

| Resource | Parent | `pathName` |
|---|---|---|
| `serviceKey` | top level | `serviceKeyID` |
| `portalTrust` | top level | none |
| `tokenIntegration` | top level | `integrationName` |
| `permissionSet` | top level | `setName` |
| `permissionSet` | `project` | `setName` |
| `configTemplate` | `project` | `templateName` |
| `hub` | top level | `hubName` |
| `release` | top level | `releaseID` |
| `artifactRegistry` | top level | `registryName` |
| `releaseWatch` | top level | `watchName` |

**Keys.** A call made with a personal or service key, or forwarded by a portal with `X-VelaUX-Limit`, carries a key
limit. `KeyReachesOnlyChecked` (`key_gate.go`) wraps every handler: such a call reaches it only once a permission
check, or a `KeyMayList` filter, has passed it, and otherwise gets 26016. So every `signed-in` route is shut to these
calls, `GET /system_info/` and the `/service_keys/self` routes included. `KeyMayList` guards the two lists that filter
by the account's projects themselves, `GET /applications` and the addon list: one of the key's sets must allow `list`
on the resource in the `?project=` named, or in every project.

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
permissions, rules, hubLabels}`; `ListServiceKeysResponse{keys: ServiceKeyBase[], maxLifetimeHours}`, where
`lastUsedAt` and `lastUsedFrom` come from the key's `LastUse` record (section 1.2) and `maxLifetimeHours` is
`--service-key-lifetime` in hours. `CreateServiceKeyResponse` is `ServiceKeyBase` plus `key`. `expiresAt` in the
request is a `time.Time`, so RFC 3339 in JSON; zero or absent takes the whole lifetime. `expiresAt` and `lastUsedAt`
in `ServiceKeyBase` are `time.Time` too, so a zero one reads `"0001-01-01T00:00:00Z"`.

Whose keys: `GET /service_keys/` lists every key on this VelaUX, portal, personal and service, whoever made it, newest
first; `serviceKey:list` is the only check. `DELETE /service_keys/{id}` revokes any key by ID on `serviceKey:delete`
alone (26001 when there is none; logged `service key %s revoked`). Making a key for a service account needs nothing
beyond `serviceKey:create`: the account must be a service account made here (`Service`, not `FromPortal`, else 26019)
and not one the install set (28009), but the creator need hold no right over it. The creator ceiling is applied when
the key is used, not when it is made: each call checks the creator as they stand then (`creatorAllows`: a missing or
disabled creator allows nothing, a read-only creator allows only reads, else the creator's own permissions). So a
service key does what the account's roles, one of the key's sets or its own rules, and its creator all allow.

The four `/service_keys/self` and `/system_info/` reads are the `keyOnly` calls (`authentication.go`): a **portal** key
with neither `X-VelaUX-Identity` nor `X-VelaUX-Act-As` reaches exactly `GET /api/v1/system_info`,
`GET /api/v1/service_keys/self`, `POST /api/v1/service_keys/self/rotate` and `GET /api/v1/service_keys/self/trust`
(the method and `URL.Path` with one trailing slash trimmed are compared; the query is not part of `URL.Path`, so any
query is ignored) as itself, naming no user. Any other call with a portal key must name a user. Personal and
service keys never take this path: they act as their user and carry a key limit, and these routes have no permission
check, so `KeyReachesOnlyChecked` refuses them with 26016 (from the code; no test covers it). As built, rotation is
therefore only for portal keys. The UI has no rotate action.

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

`EffectivePermissions.from[]` is `PermissionSource{kind, name, via, project}`: `{kind: "role", via: "platform"}` for
each platform role, `{kind: "role", via: "project", project}` for each role in the asked project, and
`{kind: "permissionSet", via: "direct" | "group:<group>", project: <p or *>}` for each grant that applies. For a
`group` subject only the group's own grants are listed, never its members' roles. `rules` is every rule of all of
those, as permissions. For `serviceKey`, `name` is the key ID: `subject` is `{kind: "serviceKey", name: <id>}`,
`account` the user it acts as, `keySets` each set it names with its rules (`missing` when this VelaUX does not hold
it), and `keyRules` its own rules; a portal key answers 31010. An unknown user or key answers 31008.

Envelopes: `ListPermissionSetsResponse{permissionSets: PermissionSet[]}`, `ListGrantsResponse{grants:
PermissionSetGrant[]}`, `ListPermissionActionsResponse{resources: PermissionAction[]}`, where `PermissionAction.implies`
is a map from an action to the actions it also allows (`{"detail": ["health", "status", ...]}`), left out when empty.

`PermissionSet` response adds `builtIn`, `grants` (a count), `createTime`, `updateTime`. `PermissionRule.effect` is
validated `oneof=Allow Deny`. `GrantSubject.kind` is `oneof=user group serviceAccount`. The grant's project comes from
`?project=`; none or `*` is every project (`grantProject`).

### 2.3 Token integrations and machine access (`pkg/server/interfaces/api/token_integration.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/token_integrations/` | `tokenIntegration:list` | | `ListTokenIntegrationsResponse` | both |
| POST | `/token_integrations/` | `tokenIntegration:create` | `TokenIntegration` | `TokenIntegration` | both |
| POST | `/token_integrations/test_token` | `tokenIntegration:list` | `TestTokenRequest{token}` | `TokenTestResult{integration, verified, problem, rule (1-based, 0 none), account, permissions, rules, hubLabels, claims}` | both |
| GET | `/token_integrations/machine_access` | `tokenIntegration:list` | | `MachineAccess` | both |
| PUT | `/token_integrations/machine_access` | `tokenIntegration:update` | `MachineAccess` | `MachineAccess` | both |
| GET | `/token_integrations/{integrationName}` | `tokenIntegration:detail` | | `TokenIntegration` | both |
| PUT | `/token_integrations/{integrationName}` | `tokenIntegration:update` | `TokenIntegration` | `TokenIntegration` | both |
| DELETE | `/token_integrations/{integrationName}` | `tokenIntegration:delete` | | `EmptyResponse` | both |
| POST, PUT | `/users/`, `/users/{username}` (existing) | `user:create`, `user:update` | `CreateUserRequest` gains `service`, `callLimit`; `UpdateUserRequest` gains `callLimit`, `defaultCallLimit` | `UserBase` gains the fields below | both |

`ListTokenIntegrationsResponse{integrations: TokenIntegration[]}`.

Users: `CallLimit{perSecond (float), burst (int)}`; `perSecond` 0 is no limit, and a negative value, a negative burst,
or a `perSecond` above 0 with a burst under 1 is `ErrCallLimitInvalid`. `CreateUserRequest` gains `service` (bool) and
`callLimit`. `UpdateUserRequest` gains `callLimit` and `defaultCallLimit`, a bool: true sets the account back on the
server's rate (`CallLimit` cleared) and wins over `callLimit`. `UserBase` gains, each left out when empty:

| Field | Type | Holds |
|---|---|---|
| `service` | bool | A service account |
| `fromPortal` | bool | Made for the portal's service account of that name |
| `installed` | bool | Made by the install's token integrations, and not since retired by it |
| `callLimit` | `CallLimit` | Its own limit; absent is the server's |
| `signIn` | string | How it last signed in: `password`, or `sso:<connector>` (sign-in hardening; leave it out with that work, build.md) |
| `provisioned` | bool | Managed over SCIM |
| `signInGroups` | string[] | Groups from the last sign-in |
| `scimGroups` | string[] | Groups from SCIM, or from the portal's `X-VelaUX-Groups` |

`viaPortal` is in the model only, never in the DTO.

`TokenIntegration` DTO: `name, alias, type, issuer, audience, jwksURL, caBundle, disabled, installed, rules,
createTime, lastUsedAt, lastUsedBy`; `TokenRule{id, claims, account, permissions, rules, hubLabels}`.

A rule acts as an existing service account. The install's integrations (section 3.7) are the exception: they make,
grant (including `*` grants) and retire their own accounts.

### 2.4 Portal trust (`pkg/server/interfaces/api/service_key.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/portal_trust/` | `portalTrust:detail` | | `PortalTrust` | hub |
| PUT | `/portal_trust/` | `portalTrust:update` | `PortalTrust` | `PortalTrust` | hub |

`PortalTrust` DTO (`types.go:3068`): `issuer, audience, portalKey, allowNames, portalRoles, portalProjectRoles,
jobIssuers[{issuer, audience}], jobAccounts, allowedConnectors, connectorsSetByInstall, requiredGroups,
groupsSetByInstall`, all optional. `PUT` checks (else 26011): an `issuer` is https, or http to `localhost` or a
loopback IP (`issuerURL`), and has an `audience`; `portalKey` decodes as a base64 Ed25519 public key; the two role
levels are `""`, `view` or `all`; each job issuer has an issuer URL by the same rule and an audience; each
`jobAccounts` name is an existing service account, or a valid user name, which is then made as a service account
from the portal (`FromPortal`); no connector or group is blank. Nothing is required, so a trust with only
`allowNames` passes. While the install sets connectors or groups, a `PUT` must repeat them exactly, else 26024. There
is no act-as endpoint: act-as is the `X-VelaUX-Act-As` header, honoured only
with `allowNames`.

### 2.5 Hubs, join tokens, hub settings (`pkg/server/interfaces/api/hub.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/hubs/` | `hub:list` | | `ListHubsResponse` (`HubBase[]`, `closed` marked for the caller) | portal |
| POST | `/hubs/` | `hub:create` | `CreateHubRequest{name, alias, labels, url, caBundle, key}` | `HubBase` | portal |
| POST | `/hubs/join_tokens` | `hub:join` | none (`Consumes("*/*")`: any content type, body ignored) | `CreateJoinTokenResponse{token, expiresAt}` | portal |
| GET | `/hubs/{hubName}` | `hub:detail` | | `HubBase` | portal |
| PUT | `/hubs/{hubName}` | `hub:update` | `UpdateHubRequest` (empty `key` keeps it) | `HubBase` | portal |
| DELETE | `/hubs/{hubName}` | `hub:delete` | | `EmptyResponse` | portal |
| POST | `/hub_join/` | public (the token stands in for sign-in) | `JoinHubRequest{token, name, alias, labels, url, key, caBundle}`, `application/json` only | `PortalTrust` (only `issuer`, `audience`, `portalKey` set) | portal |
| GET | `/hub_settings/` | signed-in | | `HubSettings{groupBy, releasePath}` | portal |
| PUT | `/hub_settings/` | `hub:update` | `HubSettings` (only `groupBy` is read) | `HubSettings` | portal |
| PUT | `/hub_settings/release_path` | `hub:update` | `ReleasePathRequest{steps}` | `HubSettings` | portal |
| GET | `/hub_settings/trust` | `hub:create` | | `PortalTrust` (from `TrustForHubs`: what a hub should trust) | portal |

`HubBase`: `name, alias, labels, url, caBundle, createTime, updateTime, health (HubHealth{reachable, checkedAt,
lastSeen, kubeVelaVersion, error}), keyExpiresAt, keyNeverEnds, trustIssues, trustChecked, requiredGroups, closed`.
`trustIssues` is a list of the trust-drift strings in section 4.8; `trustChecked` is a bool, true once a trust check
has read the hub's answer: false before the first check, and for a hub too old to serve `/service_keys/self/trust`
(shown "Not told" while reachable); `keyNeverEnds` is a bool, true when the hub says its key has no end (a key made
before keys had one). `keyExpiresAt` and `lastSeen` are absent until known.
`ListHubsResponse{hubs}` is sorted by name. `UpdateHubRequest{alias, labels, url, caBundle, key}`: everything but
`key` is replaced as given; an empty `key` keeps the stored one. `ReleasePathRequest{steps: ReleaseStep[]}`.

The portal keeps no VelaUX version or capability list per hub. It reads a hub's version from the hub's
`GET /api/v1/system_info/`, which the hub answers to the portal key with no identity header (section 2.1).

What the hub routes check, in order (`hub.go`, `hub_join.go`):

- `CreateHub`: the key starts `vsk_` (else 27003; nothing else about it is checked, and the hub is not called); the
  URL is http or https with a host, no path, no query, and http only to `localhost` or a loopback IP (27004); labels
  follow Kubernetes label syntax (27007); a key with hub labels may only create a hub carrying all of them (26017);
  the name is new (27002). The key goes into Secret `velaux-hub-<name>`, with no expiry annotations until the health
  check reads the key.
- `UpdateHub`: the same checks, with the key optional.
- `DeleteHub`: deletes Secret `velaux-hub-<name>`, then forgets the hub's health, key end, trust issues and required
  groups, then the record. The key on the hub is left alone.
- A key with hub labels sees only hubs carrying all of them: others are missing from the list and answer 27001 on
  get, update, delete and forwarding; All Hubs leaves them out without an error.
- `JoinHub`: the token is `vjt_<id>_<secret>` for a stored token whose hash matches and which has not expired (else
  27008); the hub's labels carry all of the token's (26017); the name and URL match the token's where it names them
  (27008). The token is then claimed by deleting it. The portal calls the hub with the key it brought (27005, with the
  message in section 4.2, on failure) and creates the hub as `CreateHub` would; on either failure the token is put
  back. The answer is `TrustForHubs`.
- A join token records the minting key's hub labels. The API always mints an open token (no hub name or URL); only
  the local hub's token, minted by the portal itself, is bound to `--local-hub` and `--local-hub-url`.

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

`stream=true` answers `application/x-ndjson`: each line is a whole `AllHubsApplicationsResponse` or
`AllHubsListResponse` holding one hub, `{"hubs": [<its HubPart>], "applications": [...]}` or `{"hubs": [<its
HubPart>], "items": [...]}`, with `applications` or `items` `[]` rather than null and no `page` or `groups`. Lines come
in the order hubs answer, at most 25 read at once, and there is no summary or final line. `Content-Type` and
`Cache-Control: no-store` go with the first line. An error before the first line (an unknown list or parameter, a
closed or unknown `hub`, a failure listing hubs) is an ordinary bcode JSON error with its status; a hub's own failure
is that hub's `HubPart.error` in its line. With no hubs at all the answer is 200 with an empty body (and no
`Cache-Control`). Errors after the first line are dropped.

Without `limit`, `cursor` or `stream`, a read waits for every hub, each bounded by 15s, and nothing is `pending`: a hub
that runs out of time is that hub's `error`. `page` is absent, and applications sort by hub then name. `hub` reads that
hub alone: `ClosedTo` first (403, 26025), then the hub must exist (404, 27001). Without it every hub the user isn't
shut out of is read, closed hubs left out without a word. `hubLabels` applies to paged and unpaged reads.
`HubPart{name, alias, labels, kubeVelaVersion, count, error, readAt, pending}`. Hub paths read: applications
`/api/v1/applications?withStatus=true&addons=exclude` plus `/api/v1/envs` and `/api/v1/targets`; projects
`/api/v1/projects`; clusters `/api/v1/clusters`; definitions `/api/v1/definitions?type=` (`type` is one of
`component`, `trait`, `policy`, `workflowstep`, `source`); addons `/api/v1/enabled_addon`.

Shapes (`dto/v1/types.go`):

- `HubApplication{hub, hubAlias, application: ApplicationBase, envClusters}`: `application` is the hub's own
  `ApplicationBase` from its list; `envClusters` maps each of the application's env names to the clusters that env's
  targets name, joined from the hub's `/envs` and `/targets` answers.
- `AllHubsListResponse{hubs: HubPart[], items: HubItem{hub, item}[], groups: HubGroup[], page}`. `item` is the hub's
  own JSON for one entry, unchanged. With `group=name` (definitions and addons only) each name appears once in
  `groups` as `HubGroup{name, item, versions: HubVersion{id, hubs, differs}[]}`, where `differs` is the dotted paths
  where that version differs from the first one. `item` is the copy held by the most hubs (ties by id): for
  definitions with `component`, `trait`, `policy`, `workflowStep` and `source` taken out, everything else kept; for
  addons the whole item, `version` included.
- A version id: for definitions, the first 7 hex characters of `sha256` over the canonical JSON of the item's
  `component`, `trait`, `policy`, `workflowStep` and `source` fields, those present, as one object; canonical JSON is
  `encoding/json` with numbers kept as written (`UseNumber`), keys sorted and no spacing. For addons, the id is the
  item's `version` field itself. `HubVersionSpec{id, hubs, spec}` is one version's canonical spec. The bytes hashed
  are exactly `{"<field>":<spec>}` canonicalised, where the spec is the hub's list item, a `DefinitionBase` whose
  `*v1beta1.<Kind>DefinitionSpec` was re-marshalled by the hub: a typed spec, with what the type drops gone and its
  `omitempty` rules applied. The id is the first 7 hex characters of that sha256; the full 64 key the grouping.
- `GET /all/{resource}/{name}/versions/{id}` reads the list again, through the same cache (`fresh` honoured): `GET
  /api/v1/definitions?type=<type>` or `GET /api/v1/enabled_addon`, from every open hub, or the `hub` given, kept to
  `hubLabels`, sorted by name. It waits 3s, as a page does; a hub not answered by then is left out without a word. The
  hubs whose item has that name and id are `hubs` (sorted, never empty); `spec` is the canonical `{"<field>": ...}`,
  or `{"version": "<v>"}` for an addon. No answered hub holding it is 404, 27010 "no hub holds that version", so a slow
  or failing hub can give 27010. Projects, clusters, an unknown resource or a bad `type` are 400, 27006.
- `differs` (here and in release results) is dotted paths, sorted, compared object by object; a list or scalar is
  compared whole, so a changed list element shows as the list's path. At most 10000 version pairs are remembered.
- `page` is `HubPageInfo{total, next, health, labels}`, present when `limit` or `cursor` is given. `limit` of 0 or
  more than 500 is 500. `cursor` is base64url (no padding) of the JSON `{"h": <hub>, "n": <name>, "b": <by name>}` of
  the last item; a cursor that does not decode, or names no hub, is 27009. Pages sort by hub then name, or by name then
  hub with `order=name` or `group=name`.
- `q` is trimmed, lower-cased and matched as a substring of name, alias and description, also lower-cased.
  `hubLabels` (`key=value`, repeated) reads only hubs carrying all of them. On applications, `labels` keeps
  applications carrying all of them, among their own labels (VelaUX's internal labels left out), and `health` keeps
  those whose `status.health` equals it; an application with no health is `undeployed`, and `all` or empty keeps
  every one. `page.health` is a map from each health (`status.health`, or `undeployed`) to its count, plus `all`,
  counted after `q` and `labels` and before the health filter. `page.labels` is a sorted list of distinct `key=value`
  strings, no counts, VelaUX's internal labels left out, found before the label filter.
- A hub that answers 429 is `HubBusyError`, "this hub is busy; it asks to be called again in <d>", `<d>` a Go
  duration (`1s`, `2s`, `1m0s`) from `Retry-After` read as whole seconds; any other `Retry-After`, an HTTP date
  included, is `1s`. Outside background calls `CallAs` waits and tries once more when `<d>` is 2s or less. A cached
  good answer is kept, and the hub left alone until the time it named.

### 2.8 Releases (`pkg/server/interfaces/api/release.go`, `release_install.go`, `definition.go`)

Portal release, registry and watch routes carry `authCheckFilter` then `releasesOn`: the `EnableRollouts` gate must be
on (else 27033), then the admin switch `releases` (else 27031).

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/releases/` | `release:list` | | `ListReleasesResponse{releases: Release[]}`, newest `createTime` first, each without `spec` | portal |
| POST | `/releases/` | `release:create` | `StageReleaseRequest{object}` or `{install{kind, name, version, registry, properties}}` | `Release` | portal |
| GET | `/releases/{releaseID}` | `release:detail` | | `Release` | portal |
| POST | `/releases/{releaseID}/deploy` | `release:update` | | `Release` (409, 27015, on unacknowledged conflicts) | portal |
| POST | `/releases/{releaseID}/promote` | `release:update` | | `Release` | portal |
| POST | `/releases/{releaseID}/stop` | `release:update` | | `Release` | portal |
| POST | `/releases/{releaseID}/conflicts/{conflictKind}/{conflictOf}/acknowledge` | `release:update` | | `Release` | portal |
| PUT | `/definitions/{definitionName}` (`?dryRun=true`) | `definition:apply` | `ApplyDefinitionRequest{type, spec, release}` | `ApplyDefinitionResponse{result, differs, drift, heldRelease}` | hub |
| PUT | `/release_installs/addon/{addonName}` (`?dryRun=true`) | `addon:enable` (dry run: `addon:detail`) | `ApplyInstallRequest{version, registry, properties, release}` | `ApplyDefinitionResponse` | hub |
| PUT | `/release_installs/crate/{definitionName}` (`?dryRun=true`) | `definition:update` (dry run: `definition:detail`) | `ApplyInstallRequest` | `ApplyDefinitionResponse` | hub |

`release_installs` carry `rolloutsGate` after `authCheckFilter` and before the permission check: a hub running without
`EnableRollouts` answers 404, 27033 ("Rollouts is an experimental feature that is not enabled; start VelaUX with
--feature-gates=EnableRollouts=true"). On the portal that is a Won't apply conflict at staging (the hub row reads
"Would fail" with the message), or a failed hub and a `failed` release on a real move. `PUT
/definitions/{definitionName}` has no gate, so a hub without it still takes definition releases (Known gap; design.md
section 9 rule 12 gives the proposed fix).

Each install route has one route filter that branches on `?dryRun=true`, not two filters: a dry run checks `<resource>:detail`
(`addon:detail`, or `definition:detail` for a crate), a real apply `addon:enable` or `definition:update`. The route
golden can record one permission per route, so it holds the real apply's.

Staging dry-runs the steps one after another; inside a step the hubs run in parallel, at most 8 at once
(`releaseHubsAtOnce`), and a skipped hub is not called. Deploy and promote move one step the same way. The release is
written once, with `Store.Add`, after every dry run: if that write fails the error is returned and nothing is kept, and
the dry runs changed nothing. On a move, `Store.Put` follows the real apply; if it fails, the hubs keep what they were
given and the record doesn't show it (not handled). `StagedBy` is the user staging: the person, or a watch's `runAs`
account on a timed check. A person staging from a watch (`POST /release_watches/{w}/stage`) stages as themselves, with
`Watch` set. A hub on KubeVela before 1.12, or whose version is not known, is skipped with the reason in
`ReleaseHub.Skipped`. A release install makes or updates Application `portal-<kind>-<name>` in `vela-system`
(`pkg/server/domain/service/release_install.go`).

`Release` DTO: `id, kind, type, name, version, spec (raw JSON, left out in lists), state, step (-1 while staged),
steps, conflicts, stagedBy, watch (left out when empty), createTime, updateTime`. A list reader sees everything but the
spec, conflicts and their details included.

**Staging.** `StageReleaseRequest` takes exactly one of `object` or `install` (else 27013):

- `object` is a whole definition as `kubectl` would apply it. Only `kind`, `metadata.name` and `spec` are read; the
  kind is `ComponentDefinition`, `TraitDefinition`, `PolicyDefinition` or `WorkflowStepDefinition` (a
  `SourceDefinition` is refused), the name is set, and `spec` is a JSON object. Labels, annotations and namespace are
  ignored.
- The version of an `object`: staging checks only that `spec` decodes as a non-null JSON object, then hashes
  `{"name": <metadata.name>, "<field>": <spec as given>}` with the All Hubs function (section 2.7), which keeps only the
  spec field: so the bytes hashed are the canonical JSON of `{"<field>": <spec as given>}`. The All Hubs side hashes
  the hub's typed re-marshal of the same spec. The two ids agree only when the staged spec is already what the typed
  `v1beta1.<Kind>DefinitionSpec` would marshal: no field the type drops, none it leaves out by `omitempty`, nothing it
  normalises. Nothing makes sure of that, and no test compares the two. **Known gap**; proposed, not agreed: staging
  decodes `spec` into the kind's typed spec and re-marshals it before hashing (the stored `Spec` and what each hub is
  sent stay as given), with a test that a staged release's `version` equals the All Hubs id of the same definition
  once applied.
- `install` is `StageInstall{kind: addon | crate, name (DNS-1123 label), version, registry, properties}`; `version` and
  `registry` are required. `registry` is the name of a registry on each hub, not on the portal.
- The portal must have a release path (27016). Every step is then dry-run as the stager.
- `POST /deploy`, `/promote`, `/stop` and `/acknowledge` take any content type and no body. Any of them while another
  request moves the same release on this replica answers 27012 (the not-ready message, reused for busy).
- Acknowledge: an unknown conflict ID is 27017 (404). Otherwise it is recorded and answers 200, with no state check: on
  a `done` or `stopped` release too (the UI hides the button there). Acknowledging one already acknowledged is a no-op
  that keeps the first acknowledger and time. An `in-flight` conflict whose other release has since finished stays
  stored and may still be acknowledged; the next deploy or promote reruns the in-flight check and replaces every
  conflict of step -1 and of the target step, so it goes then.
- Deploy or promote with a conflict on the target step, or on step -1 ("every step"), not acknowledged: the refreshed
  conflicts are saved, then 409, 27015.

**What a release calls on each hub** (`hubCall`), as the user moving it, through the forwarder:

| Release | Call |
|---|---|
| definition | `PUT /api/v1/definitions/<name>[?dryRun=true]` with `ApplyDefinitionRequest{type: Release.Type, spec: Release.Spec, release: Release.ID}` |
| addon or crate | `PUT /api/v1/release_installs/<kind>/<name>[?dryRun=true]` with `ApplyInstallRequest{version, registry, properties, release: Release.ID}` |

Each call goes through `HubService.CallAs`, as All Hubs reads do, without the cache: `ClosedTo` first (a hub closed to
the user is refused on the portal, 26025, without a call), then `X-VelaUX-Identity` and `X-VelaUX-Groups` for the user,
and from the request context the key limit (`X-VelaUX-Limit`), the CI job token (`X-VelaUX-Job`) and the background
flag where it holds them. So a CI job that stages or moves a release carries its job token and key limit to every hub,
and a hub that pins the job's issuer judges the call as the job's account (design.md section 9 rule 2). A watch runs on
the leader's server context, which holds none of these: it calls each hub as its `runAs` portal service account alone.

**Definition apply on a hub** (`ApplyDefinition`, `definition_apply.go`). `type` maps to a kind (`getKindAndVersion`):
`component` to ComponentDefinition, `trait` to TraitDefinition, `workflowstep` to WorkflowStepDefinition, `policy` to
PolicyDefinition, `source` to SourceDefinition, all `core.oam.dev/v1beta1`; anything else is the existing
`ErrDefinitionTypeNotSupport`. `spec` must be a JSON object (70007). The definition is in vela-system.

- None there: `result` `created`; unless a dry run, it is created with that spec, then stamped.
- There: `differs` is the dotted paths where the held spec and the new one differ, both with zero values pruned
  (empty strings, objects and lists, `false`, `0` and `null` dropped, recursively, `pruneZero`). `result` is
  `changed` when any differ, else `unchanged`. Unless a dry run, a changed spec replaces `spec` whole; labels and
  annotations stay. Then it is stamped.
- `heldRelease` is the held `velaux.oam.dev/release` annotation. With a `release` in the request and some `differs`,
  `drift` is `unreleased` when no release annotation is held, or `changed` when the held
  `velaux.oam.dev/release-digest` is not the digest of the spec held now (a hand edit since); otherwise empty.
- Stamping, only with a `release`: annotations `velaux.oam.dev/release: <release ID>` and
  `velaux.oam.dev/release-digest: <digest of the spec now held>`, written by an update unless both already match.
- The digest (`specDigest`) is base64url without padding of the first 12 bytes of `sha256` over `encoding/json` of the
  pruned spec (keys sorted): 16 characters. It is not `Release.Version`.
- A dry run needs `definition:apply` too, and is answered without calling the API server.

**Install apply on a hub** (`ApplyInstall`). Checked first, in order: the kind is `addon` or `crate`, the name a DNS-1123
label, and `version` and `registry` set (27021); `properties` (addon only) is a JSON object (27021); ComponentDefinition
`<kind>` exists in vela-system (27022, message "this hub has no <kind> component definition; installing one needs
KubeVela v1.12.0-alpha.3 or later with EnableAddonComponent or EnableCrateComponent"); the matching KubeVela gate is
on in the library VelaUX links (27022, message "this hub's KubeVela has the <gate> feature gate off, so it would not
install the <kind>"); the registry exists among the hub's addon or crate registries (27023); the version can be read
from it as KubeVela's component would (27034, the base message, then ": " and the error). The Application, when it is
made:

```go
&v1beta1.Application{
	ObjectMeta: metav1.ObjectMeta{Name: "portal-" + kind + "-" + name, Namespace: "vela-system",
		Annotations: map[string]string{ // only when the request names a release
			"velaux.oam.dev/release":        release,
			"velaux.oam.dev/release-digest": specDigest(props), // props as below, through a JSON round trip
		}},
	Spec: v1beta1.ApplicationSpec{
		Components: []common.ApplicationComponent{{Name: name, Type: kind,
			// {"addon": name} or {"crate": name}, then "version" and "registry"; "properties" for an addon when given
			Properties: &runtime.RawExtension{Raw: props}}},
		Policies: []v1beta1.AppPolicy{{Name: "take-over", Type: "take-over",
			Properties: &runtime.RawExtension{Raw: []byte(`{"rules":[{"selector":{"resourceTypes":["Application"]}}]}`)}}},
	},
}
```

- None there: `result` `created`. With a `release`, `drift` is `unreleased` when Application `<kind>-<name>` already
  exists in vela-system and is not labelled `app.oam.dev/name: portal-<kind>-<name>`,
  `app.oam.dev/namespace: vela-system` (installed some other way). A dry run is a server-side dry-run create, so the
  hub's admission webhooks answer it.
- There: `differs` compares the first component's properties, pruned, with the new ones; `result` `changed` or
  `unchanged`; `heldRelease` and `drift` as for a definition, with the digest over the held properties. When nothing
  differs and (a dry run, or the held release is this one) nothing is written; otherwise the first component's
  properties are replaced, the Application stamped, and updated (dry-run update on a dry run). Only the first
  component is touched; the policies of an existing Application are left as they are.

On the portal, `drift` becomes a `drift` conflict with detail "the hub holds a version no release put there"
(definition, `unreleased`), "installed on the hub outside rollouts; deploying takes it over" (install, `unreleased`) or
"changed on the hub since release <heldRelease>" (`changed`). A refused dry run becomes a `wont-apply` conflict whose
detail is the hub's refusal (section 4.8).

### 2.9 Artifact registries (`pkg/server/interfaces/api/artifact_registry.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/artifact_registries/` | `artifactRegistry:list` | | `ListArtifactRegistriesResponse{registries: ArtifactRegistry[]}`, by name | portal |
| POST | `/artifact_registries/` | `artifactRegistry:create` | `CreateArtifactRegistryRequest{name, url, username, password, plainHTTP, insecure}` | `ArtifactRegistry` | portal |
| PUT | `/artifact_registries/{registryName}` | `artifactRegistry:update` | `UpdateArtifactRegistryRequest{url, username, password, clearCredentials, plainHTTP, insecure}` | `ArtifactRegistry` | portal |
| DELETE | `/artifact_registries/{registryName}` | `artifactRegistry:delete` | | `EmptyResponse` | portal |

There is no route to read one registry; the list is the only read. `ArtifactRegistry{name, url, plainHTTP, insecure,
hasCredentials, createTime, updateTime}`: the username is never echoed, and `hasCredentials` is whether the
credentials Secret exists. Credentials live in Secret `velaux-registry-<name>` (keys `username`, `password`, label
`velaux.oam.dev/registry`) in the datastore namespace. On update `url` is required and checked again;
`clearCredentials` deletes the Secret; otherwise a non-empty `password` replaces username and password together, and
an empty one keeps both, so a changed username alone is ignored. The URL is stored as given, not normalised: it must be
`oci://` with a host and no query, fragment or user info, and `plainHTTP` only to `localhost` or a loopback IP (27020);
host and path are worked out where used (`u.Host`, the path trimmed of `/`). The name is a DNS-1123 label (27020); a
duplicate is 27019, an unknown one 27018, and one a watch uses can't be deleted (27024).

### 2.10 Release watches (`pkg/server/interfaces/api/release_watch.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/release_watches/` | `releaseWatch:list` | | `ListReleaseWatchesResponse{watches: ReleaseWatch[]}` | portal |
| POST | `/release_watches/` | `releaseWatch:create` | `CreateReleaseWatchRequest{name, registry, repository, kind, artifact, range, hubRegistry, properties, runAs, intervalSeconds}` | `ReleaseWatch` | portal |
| GET | `/release_watches/{watchName}` | `releaseWatch:detail` | | `ReleaseWatch` | portal |
| PUT | `/release_watches/{watchName}` | `releaseWatch:update` | `CreateReleaseWatchRequest` | `ReleaseWatch` | portal |
| DELETE | `/release_watches/{watchName}` | `releaseWatch:delete` | | `EmptyResponse` | portal |
| POST | `/release_watches/{watchName}/check` | `releaseWatch:update` | | `ReleaseWatch` | portal |
| POST | `/release_watches/{watchName}/stage` | `release:create` | `StageWatchedVersionRequest` | `Release` | portal |

- `repository` defaults to `artifact`; it is lower-case path segments with no `..`. The tags read are of
  `<host>/<registry URL path>/<repository>`, the registry URL's path being its prefix.
- `name` and `artifact` are DNS-1123 labels, `kind` is `addon` or `crate`, `hubRegistry` is required, `range` parses as
  a Masterminds semver constraint, and `intervalSeconds` of 0 is 5 minutes, else at least 60 (27027). `runAs` is an
  existing service account on the portal (27028); `registry` is a registry on the portal (27018). `ReleaseWatch` DTO: the request fields plus `lastVersion`,
  `lastRelease`, `lastChecked`, `lastError`.
- A check picks the newest tag that parses as semver, is within `range` when set, and is newer than `lastVersion` when
  set. Prereleases count only when a `range` is set and admits them. Ties go to the first tag listed.
- It stages `install{kind, name: artifact, version: <tag>, registry: hubRegistry, properties}` as `runAs`, with
  `Release.Watch` the watch's name, unless a release of that watch with the same version, name and kind already exists
  (another replica's), which it records instead.
- `POST /stage` with `StageWatchedVersionRequest{version}` stages that tag, which must be in the repository (27029).

Watches are polled by one portal replica, chosen by a client-go leader election (section 3.9). A per-replica map of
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
| GET, PUT, PATCH, DELETE | `/scim/v2/Users/{id}` | `scim-secret` | `ScimUser`, `ScimPatch` | `ScimUser` (DELETE: 204, no body) | both |
| GET, POST | `/scim/v2/Groups` | `scim-secret` | `ScimGroup` | `ScimListResponse`, `ScimGroup` | both |
| GET, PUT, PATCH, DELETE | `/scim/v2/Groups/{id}` | `scim-secret` | `ScimGroup`, `ScimPatch` | `ScimGroup` (PATCH and DELETE: 204, no body) | both |
| POST | `/scim/v2/Users/.search`, `/scim/v2/Groups/.search` | `scim-secret` | `ScimSearchRequest` | `ScimListResponse` | both |
| POST | `/scim/v2/.search` | `scim-secret` | | 501 | both |

[scim.md](scim.md) is the full SCIM contract: filters, paging, PATCH, attribute mapping, aliases and user names,
masking, the discovery documents, the portal's groups and every error body. In short: requests take
`application/scim+json` or `application/json`, responses are always `application/scim+json`. Bulk, sort, etag and
changePassword are not offered. Every list, filtered or not, `.search` included, returns at most 200
(`ScimMaxResults`); a larger `count` is cut without an error. Errors use SCIM bodies
(`urn:ietf:params:scim:api:messages:2.0:Error`, `status` as a string, `detail`); a bcode reaching a SCIM route keeps
its HTTP status and message but not its business code; a 401 also sets `WWW-Authenticate: Bearer`. SCIM routes skip
`authCheckFilter`, so the call limits do not apply to them. Every SCIM write holds the `scim-writes` lease.

A hub counts as behind a portal when its `PortalTrust` has an `issuer` or a `portalKey`. As built, only
`POST /scim_secrets/` refuses then (32005): a secret made before the trust keeps working, and SCIM keeps writing
`User.ScimGroups` beside what the portal's `X-VelaUX-Groups` sets. `ListScimSecretsResponse{secrets: ScimSecretBase[], behindPortal}` (`behindPortal` left out when false).
`expiresAt` and `lastUsedAt` are `time.Time` with `omitempty`, which Go never omits, so a secret that never ends shows
`"0001-01-01T00:00:00Z"`.

### 2.12 System info additions (`pkg/server/interfaces/api/system_info.go`)

| Method | Path | Permission | Request | Response | Mode |
|---|---|---|---|---|---|
| GET | `/system_info/` | signed-in | | `SystemInfoResponse` | both |
| PUT | `/system_info/experimental_features/{feature}` | `systemSetting:update` | `ExperimentalFeatureRequest{enabled}` | `SystemInfo` | both |
| PUT | `/system_info/password_sign_in` | `systemSetting:update` | `PasswordSignInRequest{allowed, endSessions}` | `SystemInfo` | both |

`GET /system_info/` is one route, signed-in, on both modes; a portal key with no identity header may also read it
(section 2.1), which is how a portal checks a hub's health and version.

`SystemInfoResponse` adds `mode` (`hub` or `portal`) and `systemVersion.kubeVelaVersion`. `capabilities` is existing
(`velaCoreVersion`, `reconcileInterval`, `workflowRestart`); this merge adds `workflowLoops` and
`globalSharedWorkflows`, which belong to other features in the squash and do not affect this one.

`kubeVelaVersion` (`kubevela_version.go`) is the KubeVela controller's version in vela-system without a leading `v`:
the first that parses as semver 1.0 or later of the `core.oam.dev/kubevela-version` annotation on ConfigMap
`kubevela-feature-gates`, the controller Deployment's `app.kubernetes.io/version` label, and the image tag of its
`kubevela` container (or of any container where none is so named). Failing those, the first that is not empty;
failing that, empty. The Deployment is found by the controller label, or by name for older charts. It is cached for
one minute in a single process-wide entry, kept for the last client it was read with (a read through another client
reads again). `velaCoreVersion` is still the existing image-tag read. The release gate (section 2.8) reads
`kubeVelaVersion`, through the portal's health check.

The next paragraph is the sign-in hardening as `764a4728` holds it. It is not KEP-2.31: build.md, "Sign-in: which
pieces KEP-2.31 keeps", leaves it out, the `password_sign_in` route and its golden lines with it.

`PUT /system_info/password_sign_in` with `{allowed, endSessions}` (`SetPasswordSignIn`): refused while the install
sets the login (`--sso` or `--disable-password-login` given, 12018). Turning it off needs the dex login mode (12014) and an enabled admin whose
last sign-in was SSO (12015). With dex, Dex's password database is rewritten: every enabled admin with a password
while allowed, nothing otherwise. `ssoOnly` becomes `!allowed`. `PasswordSessionsEndedAt` is cleared when allowed,
set to now when off with `endSessions`, and left as it was otherwise. While `ssoOnly`, a password sign-in is refused
(12016), and a password session that signed in before `PasswordSessionsEndedAt` is refused on every call (12017);
an SSO session is never ended by it. A system info update (`PUT /system_info/`) that changes the login type while the
install sets it answers 12018, and one that leaves dex while `ssoOnly` answers 12016.

`PUT /system_info/experimental_features/{feature}` with `{enabled}`: an unknown feature is 27030, one whose gate is
off is 27032. A feature switched on is kept while its gate is off, and reads as off.
`SystemInfo` adds `experimentalFeatures` and `experimentalAvailable` (both lists of feature names, left out when
empty), and the sign-in hardening's `ssoOnly` and `loginSetByInstall`. The only
experimental feature is `releases` (`service.ExperimentalReleases`), available when VelaUX runs with `EnableRollouts`.
Capabilities (`pkg/server/domain/service/capabilities.go`): `reconcileInterval` and `workflowRestart` from KubeVela
v1.11.0, `workflowLoops` and `globalSharedWorkflows` from v1.12.0-alpha.1; an unreadable version turns all on.

## 3. Settings

### 3.1 Server flags (`pkg/server/config/config.go`, defaults from `NewConfig`, checks in `Validate`)

Every flag below is new except those marked (existing). `Validate` returns every error at once, each as quoted; a
flag with no check there is checked only where it is used, as its row says.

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
| `--hub-labels` | none | `key=value` pairs, parsed by pflag (`StringToString`), whose own message refuses a pair without `=`; the portal checks label syntax at join (27007) | Hub labels in the portal. |
| `--hub-ca-bundle` | `""` | | The CA the **portal** checks the **hub's** certificate against; unset is the hub's own CA from `--tls-secret`. The name reads the other way round. |
| `--portal-ca-bundle` | `""` | | The CA the hub checks the portal against; unset reads `$VELAUX_PORTAL_CA_BUNDLE`. |
| `--portal-ca-bundle-file` | `""` | | File with that CA, reread at each attempt; wins over the flag and env. |
| `--portal-ca-secret` | `""` | | Secret in vela-system, key `ca.crt`, reread at each attempt; wins over the file. |
| `--portal-join-token-file` | `""` | | File with the join token, reread at each attempt; wins over the env var. |
| `--portal-join-token-secret` | `""` | | Secret in vela-system, key `token`, read at each attempt; wins over the file and env. |
| `--hub-key-allowed-from` | `[]` | not in `Validate`; each a CIDR or IP, checked when the join makes the key (26005, logged as a failed join) | Networks the Portal Access Key the hub makes on joining may be used from. |
| `--hub-key-renew-at` | `67` | 1 to 99, else "--hub-key-renew-at %d is not a percentage from 1 to 99"; 0 is refused, and leaving the flag out (the chart's `null`) is 67 | Portal: percent of a hub key's life at which it is replaced. The fallback to 67 in `dueForRenewal` (section 3.9) only guards a service built in code; no flag value reaches it. |
| `--portal-allowed-connectors` | `[]` | | Hub: portal connectors whose users it takes (`local` is the portal's password users). Applied at each start; locks the field. |
| `--portal-required-groups` | `[]` | | Hub: one of these groups is required. Applied at each start; locks the field. |
| `--local-hub`, `--local-hub-token-secret` | `""` | set together, portal only, else "--local-hub and --local-hub-token-secret go together, on a portal" | Portal: the hub on this cluster, and the Secret (key `token`) its join token is kept in. |
| `--local-hub-url` | `https://velaux-server.vela-system.svc:8443` | none | The only URL the local hub's token joins. |
| `--all-hubs-cache-size` | `512` (MiB) | not checked by `Validate`; the chart wants >= 1 | Hub answers kept per portal replica, passed as bytes (`<< 20`). |
| `--rbac-configmap` | `velaux-rbac-cm` | | Group mappings ConfigMap in vela-system: key `groups` (existing, written by the UI) and, unless `--platform-roles-configmap` is set, key `platformRoles`. |
| `--platform-roles-configmap` | `""` | | When set, the ConfigMap in vela-system whose key `platformRoles` is read instead of the one in `--rbac-configmap`. Unset reads `platformRoles` from `--rbac-configmap`. |
| `--customisation-configmap` | `velaux-configuration` | | Branding ConfigMap in vela-system. |
| `--dex-server` (existing) | `http://dex.vela-system:5556` | | Dex's Service, proxied at `/dex`. |
| `--dex-config-secret` | `dex-config` | | Dex config Secret in vela-system, which VelaUX writes and Dex reads. It replaces the base's fixed `dex-config` everywhere: it sets the process-wide `service.DexConfigSecret`, which every reader and writer uses (sign-in settings, the Dex config written on login changes, `TrustForHubs`). A portal reads its issuer and first static client for the trust it gives hubs. |
| `--init-admin-secret` | `""` | `namespace/name`, not checked by `Validate` | Secret with `username`, `password`, `email` for the first admin. |
| `--sso` | unset | bool, `NoOptDefVal` true; needs `--public-url` | Sign in through Dex, applied at each start and locked. |
| `--disable-password-login` | unset | bool; needs `--sso` | No password sign-in anywhere. |
| `--public-url` | `""` | | The address users reach VelaUX at. |
| `--lock-name` (existing) | `apiserver-lock` | | The portal's release-watch Lease is `<lock-name>-release-watches`. |
| `--datastore-database` (existing) | | | On a portal, the namespace holding login, signing key, hub key and registry Secrets. |
| `--datastore-type` (existing) | `kubeapi` | unchanged: kubeapi, mongodb or postgres, else "not support datastore type %s" | As built, `Validate` refuses `mysql`, which the chart's `validate.yaml` lets through (section 3.4). |

Help texts, as `--help` prints them (`config.go` `AddFlags`), quoted exactly; the `$...` names are the env var
constants written out. The lower-case ones start that way in the code.

| Flag | Help |
|---|---|
| `--mode` | what this VelaUX serves: hub (one KubeVela control plane) or portal (many hubs) |
| `--tls-secret` | A Secret in vela-system to also serve https from, on --tls-bind-addr: its tls.crt and tls.key, or, when it does not exist, a CA and a certificate for --tls-hosts that VelaUX makes and renews there. Unset serves plain http only. |
| `--tls-bind-addr` | The bind address https is served on, with --tls-secret, beside --bind-addr's http. |
| `--tls-hosts` | The names VelaUX is reached by, such as velaux-server.vela-system.svc, for the certificate --tls-secret makes. |
| `--trusted-proxies` | Networks (CIDRs) of the proxies in front of VelaUX, whose X-Forwarded-For names the caller a service key's networks are checked against. |
| `--service-key-lifetime` | The longest a service key made on this VelaUX lives, and how long one lives unless asked for less. |
| `--hub-key-renew-at` | In portal mode, how far through its life, in percent, each hub's key is replaced. |
| `--portal-allowed-connectors` | On a hub, the portal's sign-in connectors (such as okta-eu, or local for the portal's own password users) whose users this hub takes through the portal, applied at every start. Unset leaves it to the hub's settings. |
| `--portal-required-groups` | On a hub, the login provider groups, one of which a person signed in through the portal must be in for this hub to take them, applied at every start. Unset leaves it to the hub's settings. |
| `--local-hub` | In portal mode, the name a hub on this cluster joins as; the portal keeps a join token for it in --local-hub-token-secret until it has joined. |
| `--local-hub-url` | In portal mode, the address the local hub joins with; its join token is good for no other. |
| `--local-hub-token-secret` | In portal mode, the Secret in vela-system the local hub's join token is kept in, under the key token. |
| `--rbac-configmap` | The ConfigMap in vela-system holding the group mappings, and the platform roles groups grant unless --platform-roles-configmap is set. Give each VelaUX on a cluster its own. |
| `--platform-roles-configmap` | The ConfigMap in vela-system the install keeps the platform roles groups grant in, under the key platformRoles. |
| `--customisation-configmap` | The ConfigMap in vela-system holding how this VelaUX is branded. Give each VelaUX on a cluster its own. |
| `--all-hubs-cache-size` | the MiB of hubs' answers a portal keeps for its All Hubs pages; past it the least recently used go. |
| `--rate-limit-calls` | the calls a second each signed-in caller may make, counted by each replica on its own; 0 is no limit. |
| `--rate-limit-call-burst` | the calls each signed-in caller may make at once. |
| `--rate-limit-sign-ins` | the sign-in tries a minute for one name from one address, counted by each replica on its own; 0 is no limit. |
| `--rate-limit-sign-in-burst` | the sign-in tries for one name from one address at once. |
| `--rate-limit-source-sign-ins` | the sign-in tries a minute from one address, for any name, counted by each replica on its own; 0 is no limit. |
| `--rate-limit-source-sign-in-burst` | the sign-in tries from one address at once, for any name. |
| `--dex-server` (existing, text changed) | The address of Dex's Service, which VelaUX proxies /dex to. |
| `--token-integrations-configmap` | The ConfigMap in vela-system whose integrations key lists the token integrations the install declares, applied at start and every 5 minutes; they can be changed only there. |
| `--dex-config-secret` | The Secret in vela-system VelaUX writes Dex's config to, and Dex reads it from. |
| `--portal-url` | A portal for this hub to join at start, with the join token in $VELAUX_PORTAL_JOIN_TOKEN; once joined, it is not joined again. |
| `--hub-name` | This hub's name in the portal it joins. |
| `--hub-alias` | This hub's display name in the portal it joins. |
| `--hub-url` | Where the portal reaches this hub's VelaUX: https, with no path. |
| `--hub-labels` | This hub's labels in the portal it joins, as key=value pairs. |
| `--hub-ca-bundle` | The CA bundle the portal checks this hub's certificate against, if it is not one the portal trusts. |
| `--portal-ca-bundle` | The CA bundle this hub checks the portal's certificate against when joining it, if it is not one the system trusts; unset reads $VELAUX_PORTAL_CA_BUNDLE. |
| `--portal-join-token-file` | A file holding the join token, reread at each attempt, such as a Secret the portal writes; it is used over $VELAUX_PORTAL_JOIN_TOKEN, and a refused join is tried again with whatever it holds next. |
| `--portal-join-token-secret` | A Secret in vela-system whose token key holds the join token, read at each attempt, such as the one the portal on this cluster writes; it is used over the file and $VELAUX_PORTAL_JOIN_TOKEN. |
| `--portal-ca-secret` | A Secret in vela-system whose ca.crt the portal's certificate is checked against, read at each attempt, such as the portal's serving Secret on this cluster. |
| `--portal-ca-bundle-file` | A file holding the CA bundle the portal's certificate is checked against, reread at each attempt, such as the ca.crt of the portal's serving Secret. |
| `--hub-key-allowed-from` | The networks (CIDRs) the key made for the portal may be used from. |

Sign-in hardening's flags, for reference only (build.md leaves them out):

| Flag | Help |
|---|---|
| `--init-admin-secret` | A Secret, as namespace/name with the keys username, password and email, to make the first admin from at start-up. Set, the first visitor cannot set up the admin. |
| `--sso` | Sign in through Dex, applied at every start and then not changeable in Platform settings; --sso=false sets local sign-in the same way. Unset leaves it to Platform settings. |
| `--disable-password-login` | With --sso, no password sign-in anywhere: Dex holds no passwords and the setup page is never offered. |
| `--public-url` | The address users reach VelaUX at, such as https://velaux.example.com; needed with --sso. |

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
| `hubKeyRenewAt` | `null` | `--hub-key-renew-at`, portal only, 1 to 99 | `hubKeyRenewAt` (portal, optional with no default: `hubKeyRenewAt?: int & >=1 & <=99`) |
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

The other templates, as the render tests in `pkg/chart/chart_test.go` read them:

| Template | Holds |
|---|---|
| `deployment.yaml` | Container ports `port-8000` (8000) and, with TLS, `port-8443` (8443). `readinessProbe: {tcpSocket: {port: 8000}, periodSeconds: 3}` and nothing else, since a probe on the https port logs a TLS handshake error at every check. No liveness probe. `resources` is rendered only when set; the default `{}` sets no requests or limits. `nodeSelector`, `tolerations`, `affinity`, `podAnnotations` and `podLabels` default to empty. |
| `service.yaml` | Service named as the Deployment's app name, in vela-system, `type: <serviceType>`. Port `port-8000`, 8000 to 8000, TCP, with `nodePort` when the type is NodePort; port `port-8443`, 8443 to 8443, only while serving TLS. |
| `ingress.yaml` | Only with `domain` set, in vela-system: `ingressClassName: <gatewayDriver>`; `tls: [{hosts: [<domain>], secretName}]` whenever `secretName` is set, whatever the class; one rule, host `<domain>`, path `/` (Prefix) to the Service on port 8000. |
| `NOTES.txt` | "The VelaUX Global Portal is starting in vela-system." (portal) or "VelaUX is starting in vela-system as a hub."; "Reach it with:" and `kubectl -n vela-system port-forward svc/<name> 8000:8000`; with `domain`, "or at http[s]://<domain>" (https when `secretName` is set); without `initAdminSecret`, "The first visitor sets up the admin account."; a portal without `localHub`, "Hubs join it with a join token from Manage Hubs, set as the hub release's portal values."; a portal with `localHub`, "The hub on this cluster joins as <localHubName> once its release has joinLocalPortal: true." |

`values.schema.json`, for the keys above (shared definitions: `name` is a string matching
`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`, `strings` an array of strings, `optionalBool` boolean or null, `count` an integer
`>= 0`, `rate` a number `>= 0`):

| Key | Schema |
|---|---|
| `rateLimits` | object, `additionalProperties: false`; `calls`, `signIns`, `sourceSignIns` are `rate` (floats allowed); `callBurst`, `signInBurst`, `sourceSignInBurst` are `count`. 0 is no limit. `values.yaml` has `{}`, with the defaults 20, 60, 5, 10, 30, 30 in comments. The addon has `number & >=0` and `int & >=0`. |
| `hubKeyRenewAt` | integer or null, 1 to 99 |
| `allHubsCacheSize` | integer or null, at least 1 |
| `serviceKeyLifetime` | string, at least 1 character |
| `mode` | `hub` or `portal` |
| `dbType` | `kubeapi`, `mongodb`, `mysql` or `postgres` |
| `serviceType` | `ClusterIP`, `NodePort` or `LoadBalancer` |
| `nodePort` | `""` or an integer 30000 to 32767 |
| `gatewayDriver` | `nginx` or `traefik` |
| `localHubName`, `portal.hubName` | `name` |
| `portal` | object, `additionalProperties: false`; `url`, `hubURL`, `joinTokenSecret` at least 1 character; also `hubAlias`, `hubLabels` (map of strings), `keyAllowedFrom`, `hubCABundle`, `portalCASecret` |
| `sso`, `disablePasswordLogin` | `optionalBool` |
| `tokenIntegrations[]` | requires `name`, `type` (`okta`, `github`, `kubernetes`, `oidc`), `issuer`, `audience`, `rules`; each rule requires `claims` (at least 1), `account`, `permissions`; `op` is `equals`, `prefix` or `glob`; `additionalProperties: false` at every level |
| `imagePullSecrets[]` | a non-empty string, or `{name}` |
| `resources` | object |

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
| Join token | `vjt_<id>_<secret>`, same sizes; lasts 1h; one use (claimed by delete, put back if the join is then refused) | `JoinTokenPrefix`, `pkg/server/domain/service/hub_join.go:42` |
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
| ConfigMap `velaux-token-integrations` / `velaux-portal-token-integrations` | vela-system | `integrations`: YAML list of the `TokenIntegration` DTO (section 2.3), `yaml.UnmarshalStrict`, so an unknown field fails the whole list; always rendered (`[]` when none); a ConfigMap without the key is an error, and so is one that is missing (logged, nothing applied) |
| ConfigMap `velaux-rbac-cm` / `velaux-portal-rbac-cm` | vela-system | `groups` (existing group mappings); `platformRoles` when no platform roles ConfigMap is set |
| ConfigMap `velaux-platform-roles` / `velaux-portal-platform-roles` | vela-system | `platformRoles`: YAML map of group name to a list of platform role names, such as `platform-admins: [admin]`; a parse error is the existing group-mapping error |
| Secret `velaux-token-signing-key-<16 hex>` | the datastore namespace on a portal, else vela-system | `key`; annotation `velaux.oam.dev/install: <installID>`. The hex is the first 8 bytes of `sha256(installID)`. It replaces the base's `velaux-token-signing-key`, which is never read, so every session from before the upgrade ends |
| ConfigMap `velaux-configuration` / `velaux-portal-configuration` | vela-system | branding; on a portal made empty by the chart |
| Lease `apiserver-lock-release-watches` | vela-system | release-watch leader; made by the chart |
| Application `portal-<addon\|crate>-<name>` | hub vela-system | release install (shape in section 2.8); annotations `velaux.oam.dev/release`, `velaux.oam.dev/release-digest` |
| Definition annotations | hub vela-system | `velaux.oam.dev/release`, `velaux.oam.dev/release-digest` on a definition a release applied (section 2.8) |

Chart objects carry `velaux.labels` (`app.kubernetes.io/name: velaux`, `instance`, `managed-by`, `helm.sh/chart`).
`templates/portal-made.yaml` makes the empty Secrets, the branding ConfigMap and the Lease with
`helm.sh/resource-policy: keep`, skipping any that exist and belong to another release: it `lookup`s each and renders
it only when it is absent or its `meta.helm.sh/release-name` annotation is this release.

Install declarations (`ApplyInstalled`, `token_integration_installed.go`), applied at start and every 5 minutes:

- A name declared twice, or held by an integration made through the API, is refused; so is an integration a rule of
  which names an account that cannot be used. A refused integration that the install made earlier is disabled.
- Each rule's `account` is made as a service account (`Service`, `Installed`, no roles) when missing, enabled again
  when the install had retired it, and refused when it exists but is a person or was made through the API.
- A rule with no `id` gets `r<n>`, its 1-based place in the list.
- Each account is granted each set its rules name (through `KeySetFor`) on `*`, grant ID
  `installed-` + hex of the first 12 bytes of `sha256(account + "\x00" + set)`, creator `install`. Grants with that
  prefix that are no longer declared are deleted, so renaming a set swaps the grant.
- Installed integrations no longer declared are deleted; installed accounts no longer named are disabled and marked
  `RetiredByInstall`.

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
| Hub transport | A clone of `http.DefaultTransport` (so proxy from the environment, 30s dial and keep-alive, HTTP/2 tried, 100 idle connections, 90s idle timeout, 10s TLS handshake, 1s expect-continue) with a 60s response header timeout. Only with a CA bundle: `TLSClientConfig{RootCAs: <bundle>, MinVersion: TLS 1.2}` ("the hub's CA bundle holds no certificate" when it has none); otherwise Go's default TLS. One per hub name and CA bundle, kept for the process's life. The client has no overall timeout; each caller bounds its own (health 10s, All Hubs 15s). | `HubTransport` |
| Hub key renewal | at `--hub-key-renew-at`, default 67% of its life (a value of 0 or >= 100, which `Validate` never lets through, falls back to 67); a key with no known start is taken to have lived 90 days | `DefaultHubKeyRenewAt`, `dueForRenewal` |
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
groups, and you are in none of them"; groups are logged, never returned. 26025 is the only hub refusal the portal
rewrites: every other hub answer is passed through as the hub wrote it, by the forwarder and, as the message alone, by
All Hubs. As built, with required groups set (by `--portal-required-groups` or in the trust), every portal-signed
person is refused with 26025: `Identify` checks a portal-signed identity against no groups at all
(`inRequiredGroups(t, nil)`), before `X-VelaUX-Groups` is read, so only IdP groups in an SSO ID token can pass (from the
code; no test covers it). A portal-signed person counts as connector `local` for `allowedConnectors`; an SSO ID
token's connector is read from its Dex `sub`.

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
| `ErrInstallUnsupported` | 400 | 27022 | this hub has no component definition of that kind; installing addons and crates as components needs KubeVela v1.12.0-alpha.3 or later with EnableAddonComponent or EnableCrateComponent (never sent as is: section 2.8 gives the two messages it is replaced with) |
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
at once is not offered; search /Users/.search or /Groups/.search". Every other SCIM error detail, and go-restful's own 404, 405, 415 and 406 texts, are in [scim.md](scim.md) section 12.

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
| Chart `validate.yaml` | "install VelaUX into vela-system: it reads its Dex config and its serving and join Secrets there"; "mode %q: use hub or portal"; "dbType %q: use kubeapi, mongodb, mysql or postgres"; "this release installed a %s: install a %s as a release of its own"; "a portal's datastore namespace is its own: VelaUX holds every Secret in it, and vela-system holds KubeVela's"; "joinLocalPortal, portal, portalAllowedConnectors and portalRequiredGroups are for a hub: set them on the hub's release"; "localHub, hubKeyRenewAt and allHubsCacheSize are for a portal: set them on the portal's release, with mode: portal"; "joinLocalPortal joins the portal on this cluster, portal another one: set one"; "portal needs url, hubName, hubURL and joinTokenSecret" |
| Config `Validate` | as quoted in section 3.1, plus "--disable-password-login needs --sso: local sign-in is passwords" and "--sso needs --public-url, the address Dex sends users back to" |

### 4.9 Log lines

Logged with klog; the ones that record who did what are part of the contract, since the KEP's tests and an operator
read them.

| Where | Line |
|---|---|
| Hub, every call with a portal key that names a user | `service key %s acts as %q: %s %s` (key ID, user, method, path) |
| Hub, every call with a personal or service key | `service key %s (%s) acts as %q: %s %s` (key ID, scope, user, method, path) |
| Hub, at start (`role_groups.go`, not on a portal) | `platform role %s changes the cluster, but its group %s%s is bound to nothing there: bind it to a ClusterRole holding what the role needs` (role, `kubevela:ux:role:`, role); `could not check the platform roles' groups: %v` |
| Hub, project roles from portal groups | `user %q not given role %s in project %s through group %s: only the portal's word grants it` |
| Either, group roles | `user %s no longer holds platform role %s through their groups` |
| Portal, closed hubs | `hub %q closed to %q: in none of its required groups %v` |
| Hub, portal-signed person held to a ceiling | `portal-signed identity for %q held to %s: platform roles %v, portal roles %q` |
| Hub, portal-signed person taken whole | `portal-signed identity for %q taken with platform roles %v (portal roles: %s)` |
| Hub, platform role left out | `user %q not given platform role %s: only portal groups grant it, and portal roles are %q` |
| Hub, refused identities | `identity token from %s refused: %s`; `identity token refused: ` then the issuer text in section 4.8; `identity token for %s refused: signed in through %q, not one of %v`; `identity token for %s refused: in none of the required groups %v`; `portal-signed identity refused: %s`; `portal-signed identity for %s refused: the portal's own users are not among %v`; `portal-signed identity for %s refused: it carries no groups, and this hub requires one of %v` |
| Hub, CI jobs | `job %q from %s acts as %q, as the portal maps it`; `job %q from %s refused: the portal maps it to %q, which this hub does not allow`; `job token from %s refused: %s`; `portal-signed job identity for %q refused: the job token is missing or another` |
| Hub, users made | `user %q created, with no roles, for %s signed in through the portal`; `service account %q created, with no roles, for the portal's account of that name`; `portal service account %q refused: this hub has a user of that name of its own` |
| Hub, limits | `portal-signed limit refused: %s`; `a portal key's call names permission set %q, which this hub does not hold` |
| Hub, trust | `portal trust set: issuer %q, audience %q, portal key set %t, names allowed %t, platform roles on the portal's word %q, project roles %q, job issuers %v, job accounts %v, connectors %v, required groups %v` |
| Hub, joining | `joining the portal at %s, trying again in %s: %s`; `not joining the portal at %s: %s` |
| Hub, keys | `service key %s refused: %q no longer exists`; `service key %s refused: %q was made again after the key`; `service key %s refused: %q is not a service account made here` |
| Portal, hubs | `join token %s made by %s`; `hub %s joined with join token %s`; `hub %s not joined, the portal cannot reach it at %s: %s`; `hub %s at %s refused: join token %s is for hub %s at %s`; `the portal's key for hub %s was replaced; the new one ends %s`; `renewing the portal's key for hub %s: %s` |
| Portal, local hub | `the local hub %s has joined`; `keeping the join token of the local hub %s: %s` |
| Portal, releases | `release %s of %s %s at %s staged by %q with %d conflicts`; `release %s %s at step %s by %q`; `release %s stopped by %q`; `release %s conflict %s acknowledged by %q`; `release watch %s staged %s %s %s as release %s`; `release watch %s: %s` |
| Hub, release applies | `definition %s %s created`; `definition %s %s changed at %v`; `%s %s installed at %s`; `%s %s pinned to %s, changing %v` |
| Either, install declarations | `token integration %s removed: the install no longer declares it`; `token integration %s disabled: the install's declaration of it cannot be applied`; `service account %s made for the install's token integrations`; `service account %s enabled again: the install names it again` |

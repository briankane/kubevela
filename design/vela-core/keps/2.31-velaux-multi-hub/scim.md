# KEP-2.31 SCIM: the contract as built

This page is the SCIM part of [reference.md](reference.md), written out in full: the SCIM 2.0 service provider, its
secrets, its settings, the lease its writes take and how a Global Portal passes SCIM groups to its hubs, as built in
velaux commit `764a4728`. Every fact names the file it comes from. Paths are relative to the velaux repo root. The
tests beside each file settle behaviour where the code alone leaves room for doubt. Where the code surprises, a line
starts "As built". Where the code could not settle a point, the line says "unverified" and why.

## 1. Where SCIM is served

SCIM is served in both modes, portal and hub (`pkg/server/interfaces/api/interfaces.go`, both `RegisterAPI(NewScim())`
lines; `scim_test.go` `TestScimIsServedOnAPortalAndAHub`). `/scim/v2` is one of the API prefixes (`GetAPIPrefix`).

| Method | Path | Handler | Success |
|---|---|---|---|
| GET | `/scim/v2/ServiceProviderConfig` | `providerConfig` | 200 |
| GET | `/scim/v2/ResourceTypes` | `resourceTypes` | 200, a ListResponse |
| GET | `/scim/v2/ResourceTypes/{name}` | `resourceType` | 200; `User` or `Group` only |
| GET | `/scim/v2/Schemas` | `schemas` | 200, a ListResponse |
| GET | `/scim/v2/Schemas/{id}` | `schema` | 200; `{id}` is the schema URN |
| POST | `/scim/v2/.search` | `searchEverything` | always 501 |
| POST | `/scim/v2/Users/.search` | `searchUsers` | 200, a ListResponse |
| POST | `/scim/v2/Groups/.search` | `searchGroups` | 200, a ListResponse |
| GET | `/scim/v2/Users` | `listUsers` | 200, a ListResponse |
| POST | `/scim/v2/Users` | `createUser` | 201, the User, `Location: /scim/v2/Users/<id>` |
| GET | `/scim/v2/Users/{id}` | `getUser` | 200, the User |
| PUT | `/scim/v2/Users/{id}` | `replaceUser` | 200, the User |
| PATCH | `/scim/v2/Users/{id}` | `patchUser` | 200, the User |
| DELETE | `/scim/v2/Users/{id}` | `deleteUser` | 204, no body |
| GET | `/scim/v2/Groups` | `listGroups` | 200, a ListResponse |
| POST | `/scim/v2/Groups` | `createGroup` | 201, the Group with members, `Location: /scim/v2/Groups/<id>` |
| GET | `/scim/v2/Groups/{id}` | `getGroup` | 200, the Group |
| PUT | `/scim/v2/Groups/{id}` | `replaceGroup` | 200, the Group with members |
| PATCH | `/scim/v2/Groups/{id}` | `patchGroup` | 204, no body |
| DELETE | `/scim/v2/Groups/{id}` | `deleteGroup` | 204, no body |

All from `pkg/server/interfaces/api/scim.go`. A group PATCH answers 204 with no body because "a group's members can
run to thousands, and providers take a 204" (`patchGroup`); a user PATCH answers 200 with the user.

Paths are case-sensitive: `/scim/v2/users` is a 404 (go-restful's router; checked by running the routes at
`764a4728`).

The SCIM web service carries one filter of its own, `secretCheck`. It does not use `authCheckFilter`, so the call limits
that filter applies (`callLimits` in `pkg/server/interfaces/api/authentication.go`) do not reach SCIM. The container
filters in `pkg/server/server.go` (CORS, OPTIONS, request log, `KeyReachesOnlyChecked`) still run.

## 2. Authentication

`secretCheck` (`pkg/server/interfaces/api/scim.go`) lets a request through only with a live SCIM secret as its bearer
token.

```go
token, ok := strings.CutPrefix(req.Request.Header.Get("Authorization"), "Bearer ")
if !ok || s.ScimSecretService == nil {
	writeScimError(res, http.StatusUnauthorized, "a SCIM secret is required as the bearer token")
	return
}
if _, err := s.ScimSecretService.VerifyScimSecret(req.Request.Context(), token, callerAddress(req.Request)); err != nil {
	klog.Warningf("SCIM request to %s refused: %s", req.Request.URL.Path, err.Error())
	writeScimError(res, http.StatusUnauthorized, "the SCIM secret is invalid")
	return
}
```

| Case | Status | `detail` |
|---|---|---|
| No `Authorization` header, a scheme other than `Bearer `, or `bearer ` in lower case | 401 | `a SCIM secret is required as the bearer token` |
| A session token, a service key, an unknown, wrong, expired or revoked `vsc_` secret | 401 | `the SCIM secret is invalid` |
| The store fails while reading the secret | 401 | `the SCIM secret is invalid` |

Every 401 sets `WWW-Authenticate: Bearer` (`writeScimError`). The scheme match is exact and case-sensitive: `bearer
vsc_...` is refused (checked by running the route). As built, a store failure while verifying is a 401, not a 500:
`secretCheck` answers every error from `VerifyScimSecret` the same way.

**Token format.** `vsc_<id>_<secret>` (`ScimSecretPrefix`, `pkg/server/domain/service/scim_secret.go`). `id` is 8
random bytes in hex (16 characters), `secret` 32 random bytes in hex (64 characters), both from `randomHex`
(`service_key.go`). `VerifyScimSecret` takes the part after `vsc_`, splits it at the first `_`, and refuses
(`ErrScimSecretInvalid`) a token without the prefix, without a `_`, or with an empty id or secret. It then:

1. reads `ScimSecret{ID: id}`; not found is `ErrScimSecretInvalid`, any other store error is returned as it is;
2. refuses a stored ID that differs from `id` in case ("The datastore finds records case-blind; an id is exact");
3. compares the hex SHA-256 of the secret with the stored `Hash` in constant time (`subtle.ConstantTimeCompare`);
4. refuses a secret that is not `Live`: live is `ExpiresAt.IsZero() || now.Before(ExpiresAt)` (`model/scim.go`);
5. records the use (`recordUse`, kind `scimsecret`, by the caller's address, interval one minute,
   `serviceKeyUseInterval`). A use from a new address is written at once; the same address within the minute is not
   written again (`scim_secret_mutants_test.go` `TestAScimSecretRecordsANewAddressAtOnce`).

The caller's address is `callerAddress`, which reads `X-Forwarded-For` only from `--trusted-proxies` (reference.md 3.5).

**A SCIM secret anywhere else.** On every other route, `authTokenCheck` refuses a bearer token starting `vsc_` with
`ErrScimSecretElsewhere`, 401, 32006, `a SCIM secret is only for the SCIM endpoints`, in VelaUX's own error body
(`pkg/server/interfaces/api/authentication.go`; `scim_test.go` `TestAScimSecretIsRefusedOutsideScim`).

**Routing comes first.** go-restful matches the route before the web service's filter runs, so a path or method SCIM
does not serve is answered 404 or 405 without any secret (checked by running the routes).

## 3. Media types and error bodies

The web service `Consumes(application/scim+json, application/json)` and `Produces(application/scim+json,
application/json)` (`scim.go`). Every SCIM response that has a body is written by `writeScim`, which sets
`Content-Type: application/scim+json` whatever the request's `Accept` (both media types are accepted there). A 204 has
no body and no `Content-Type`.

A request go-restful cannot route goes through `ServiceErrors`, set as the container's `ServiceErrorHandler`
(`pkg/server/server.go`). Under `/scim/v2` it is written as a SCIM error with go-restful's own message as `detail`;
elsewhere it is written as before (`TestOnlyScimAnswersWithScimErrors`). Measured at `764a4728`:

| Request | Status | `detail` |
|---|---|---|
| A path SCIM does not serve (`/scim/v2/Widgets/1`, `/scim/v2/Bulk`, `/scim/v2/Me`, `/scim/v2/users`) | 404 | `404: Page Not Found` |
| A method a path does not take (`PUT /scim/v2/Schemas`) | 405 | `405: Method Not Allowed` |
| A body with a `Content-Type` other than the two, or with none | 415 | `415: Unsupported Media Type\n\nAvailable representations: ` |
| An `Accept` that names neither (`text/html`) | 406 | `406: Not Acceptable\n\nAvailable representations: application/scim+json, application/json` |

As built, a POST, PUT or PATCH with no `Content-Type` header is a 415.

**The error body.** `writeScimError` and `writeScimFailure` (`scim.go`):

```json
{"schemas":["urn:ietf:params:scim:api:messages:2.0:Error"],"status":"404","detail":"user \"nobody\" not found"}
```

`status` is a string. `scimType` is present only where the refusal names one. Keys come out in alphabetical order,
since the body is a Go map. `writeScimFailure` maps an error three ways:

| Error | Body |
|---|---|
| `*service.ScimError{Status, ScimType, Detail}` | its own status, `scimType` if set, `detail` |
| A `*bcode.Bcode` whose HTTP code is not 500 | its HTTP code as `status`, its `Message` as `detail`, no `scimType`, no business code |
| Anything else | 500, `the request failed; the cause is in VelaUX's log`; the cause is logged as `SCIM request failed: <err>` |

As built, a bcode's number (such as 32008) never appears in a SCIM body: only its HTTP status and message do
(`TestScimKeepsTheStatusOfVelaUXsOwnRefusals`).

**A body that is not JSON.** `readScim` decodes with `encoding/json`. A failure is 400, `scimType` `invalidSyntax`,
`detail` `the body is not a JSON resource: ` followed by the decoder's error. Unknown attributes are ignored: Okta's
`password`, `groups` and `locale` are dropped, and the password is never kept (`scim_users_test.go`
`TestOktaCreatesAUserBeforeTheirFirstSignIn`).

**Booleans.** `active` is a `ScimBool` (`dto/v1/scim.go`), which takes a JSON boolean or a string spelling one in any
case (`"True"`, `"false"`), as Entra ID sends it. Anything else fails the decode: on POST or PUT that is the
`invalidSyntax` 400 above; inside a PATCH it is `active takes a boolean`.

## 4. Discovery documents

### 4.1 ServiceProviderConfig

`providerConfig` (`scim.go`) writes, whatever the settings (output captured at `764a4728`, keys in the order Go
encodes them):

```json
{
  "authenticationSchemes": [{
    "description": "A SCIM secret made in VelaUX's settings, sent as the bearer token",
    "name": "SCIM secret",
    "primary": true,
    "type": "oauthbearertoken"
  }],
  "bulk": {"maxOperations": 0, "maxPayloadSize": 0, "supported": false},
  "changePassword": {"supported": false},
  "etag": {"supported": false},
  "filter": {"maxResults": 200, "supported": true},
  "meta": {"location": "/scim/v2/ServiceProviderConfig", "resourceType": "ServiceProviderConfig"},
  "patch": {"supported": true},
  "schemas": ["urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"],
  "sort": {"supported": false}
}
```

There is no `documentationUri`, no `specUri` in the scheme and no `created`, `lastModified` or `version` in `meta`.

### 4.2 ResourceTypes

`scimResourceTypesFor(set)` (`scim.go`). `/ResourceTypes` is a ListResponse of both, sorted by name (`Group`, then
`User`), with `totalResults` 2, `startIndex` 1, `itemsPerPage` 2. Paging and filters do not apply to it (`scimList`).

```json
{"description":"A group whose members hold it in VelaUX","endpoint":"/Groups","id":"Group",
 "meta":{"location":"/scim/v2/ResourceTypes/Group","resourceType":"ResourceType"},"name":"Group",
 "schema":"urn:ietf:params:scim:schemas:core:2.0:Group","schemas":["urn:ietf:params:scim:schemas:core:2.0:ResourceType"]}

{"description":"A person who signs in to VelaUX","endpoint":"/Users","id":"User",
 "meta":{"location":"/scim/v2/ResourceTypes/User","resourceType":"ResourceType"},"name":"User",
 "schema":"urn:ietf:params:scim:schemas:core:2.0:User","schemas":["urn:ietf:params:scim:schemas:core:2.0:ResourceType"]}
```

Where the settings keep `department` (`set.Stores("department")`), `User` also carries:

```json
"schemaExtensions":[{"required":false,"schema":"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"}]
```

`/ResourceTypes/{name}` matches `User` or `Group` exactly; anything else is 404, `no such resource type`.

### 4.3 Schemas

`scimSchemasFor(set)` (`scim.go`). The User schema lists only what VelaUX keeps under the current settings, so a
provider sends nothing it would drop (`TestScimSchemaFollowsTheSettings`). Every attribute comes from `scimAttribute`:

```go
a := map[string]interface{}{"name": name, "type": kind, "multiValued": false, "required": required,
	"caseExact": false, "mutability": "readWrite", "returned": "default", "uniqueness": "none"}
```

User (`urn:ietf:params:scim:schemas:core:2.0:User`, `name` `User`, `description` `A person who signs in to VelaUX`),
attributes in this order:

| Attribute | Type | Required | Differs from the default | Listed when |
|---|---|---|---|---|
| `userName` | string | yes | `uniqueness: server` | always |
| `externalId` | string | no | | always |
| `displayName` | string | no | | always |
| `name` | complex | no | sub-attributes `formatted`, `givenName`, `familyName`, each only where kept | at least one of the three is kept |
| `title` | string | no | | `title` is kept |
| `emails` | complex | yes | `multiValued: true`; sub-attributes `value` (string, required), `type` (string), `primary` (boolean) | always |
| `active` | boolean | no | | always |

"Kept" is `ScimSettings.Stores(field)`: `StoreDetails` on and the field in `Fields` (`model/scim.go`). With
`StoreDetails` off nothing is kept, whatever `Fields` holds.

Group (`urn:ietf:params:scim:schemas:core:2.0:Group`, `name` `Group`, `description` `A group whose members hold it in
VelaUX`), the same at every setting:

| Attribute | Type | Required | Differs from the default |
|---|---|---|---|
| `displayName` | string | yes | `uniqueness: server` |
| `externalId` | string | no | |
| `members` | complex | no | `multiValued: true`; sub-attributes `value` (string, required, `mutability: immutable`), `display` (string, `mutability: readOnly`), `$ref` (reference, `mutability: immutable`, `referenceTypes: ["User"]`) |

Enterprise User (`urn:ietf:params:scim:schemas:extension:enterprise:2.0:User`, `name` `EnterpriseUser`, `description`
`Where a person works`) is listed only where `department` is kept, with one attribute, `department` (string).

Each schema's `meta` is `{"location":"/scim/v2/Schemas/<urn>","resourceType":"Schema"}`, its `schemas`
`["urn:ietf:params:scim:schemas:core:2.0:Schema"]`. `/Schemas` is a ListResponse sorted by URN, so Group comes before
User, then the extension. `/Schemas/{id}` matches the URN exactly; anything else is 404, `no such schema`.

The discovery routes read the settings first (`s.settings`); a failure to read them goes through `writeScimFailure`.

## 5. Listing, filters, paging and projection

### 5.1 Filters

One form only, parsed by `parseScimFilter` (`pkg/server/domain/service/scim_users.go`):

```go
var scimFilterExpr = regexp.MustCompile(`^\s*([A-Za-z.]+)\s+(?i:eq)\s+"((?:[^"\\]|\\.)*)"\s*$`)
```

* The attribute is letters and dots only, matched case-blind (it is lower-cased). No URN prefix, no brackets.
* The operator is `eq`, in any case. No other operator: `co`, `sw`, `pr`, `gt` and the rest are refused.
* The value is a double-quoted string, unescaped as a Go string literal (`strconv.Unquote`), so `\"` and JSON escapes
  work (`TestAFilterValueMayHoldAnEscapedQuote`, `FuzzScimFilterValue`). If the unquote fails, the raw text between the
  quotes is used.
* No `and`, `or`, `not` and no brackets. Whitespace around the parts, tabs and newlines included, is allowed.
* An empty or all-space filter matches everything.

| Resource | Attribute (any case) | Matches |
|---|---|---|
| Users | `userName` | the user's SCIM userName, or their email where the provider never sent one (`scimUserName`), case-blind |
| Users | `externalId` | `ExternalID`, exact |
| Users | `id` | the VelaUX user name, exact |
| Users | `emails.value` or `emails` | `Email`, case-blind |
| Groups | `displayName` | `DisplayName`, case-blind |
| Groups | `externalId` | `ExternalID`, exact |
| Groups | `id` | `ID`, exact |

Refusals, both 400 with `scimType` `invalidFilter` (`parseScimFilter`, `unfilterable`):

| Filter | `detail` |
|---|---|
| Not of the one form (`userName co "a"`, `userName eq "a" and active eq true`, `active eq true`, `nonsense`) | `only one attribute eq "value" filter is supported` |
| The form, on another attribute (`title eq "x"`, `members eq "x"`) | `users cannot be filtered by <attr>` or `groups cannot be filtered by <attr>`, the attribute lower-cased |

The fuzz tests hold the invariant: a filter is either refused with 400 `invalidFilter`, or returns a subset of the
people (or groups), each matching it, none twice (`scim_fuzz_test.go` `FuzzScimUserFilter`, `FuzzScimGroupFilter`).

### 5.2 Paging and order

`scimPage` (`scim_users.go`), for users and groups alike:

| Parameter | Default | Rule |
|---|---|---|
| `startIndex` | 1 | counted from 1; below 1 is read as 1 |
| `count` | 200 | 0, below 0 or above 200 is read as 200 (`ScimMaxResults`) |

The query parameters are read with `strconv.Atoi`; one that does not parse takes the default (`intParam`, `scim.go`).
`totalResults` is every match; `startIndex` is the index used; `itemsPerPage` is how many came back; `Resources` is
always a list, `[]` when empty. A `startIndex` past the end gives `itemsPerPage` 0 and `Resources: []`.

Users are listed by VelaUX user name, groups by `DisplayName`, both in byte order (`people`, `allGroups`). `sortBy` and
`sortOrder` are ignored without an error. As built, `count` above 200 is cut to 200 silently, for any list, filtered or
not.

### 5.3 Which users and groups a list holds

SCIM sees a user only where `scimHolds(u)`: `u.Provisioned && !u.Service && !u.ScimDeleted` (`scim_users.go`). Local
users, service accounts and users the provider deleted are absent from lists and are 404 by id
(`TestListingPagesAndRefusesFiltersItCannotRead`). Every `ScimGroup` is listed.

### 5.4 `attributes` and `excludedAttributes`

`writeScimRead` applies them to GET responses and to `.search` responses only. POST, PUT and PATCH responses are never
projected. `projectScim` (`scim.go`):

* Each is a comma-separated list of names, any case, optionally with a schema URN, and with at most one sub-attribute
  (`name.givenName`). An extension attribute is named by its URN (`urn:...:enterprise:2.0:User:department`) and lives
  under that key.
* `attributes` wins: with it, `excludedAttributes` is ignored. `id` and `schemas` are always returned.
* A list response has each of its `Resources` projected.
* An unknown name selects nothing, without an error (`attributes=groups` returns only `id` and `schemas`).

For groups, `excludedAttributes` naming `members` (any case) also makes the service skip reading the members
(`withMembers`, `excludesMembers`). `attributes` that leaves `members` out does not: the members are read, then dropped.

### 5.5 `.search`

`POST /Users/.search` and `POST /Groups/.search` take a `ScimSearchRequest` body (`dto/v1/scim.go`):

```go
type ScimSearchRequest struct {
	Schemas            []string `json:"schemas,omitempty"`
	Attributes         []string `json:"attributes,omitempty"`
	ExcludedAttributes []string `json:"excludedAttributes,omitempty"`
	Filter             string   `json:"filter,omitempty"`
	StartIndex         int      `json:"startIndex,omitempty"`
	Count              int      `json:"count,omitempty"`
}
```

`startIndex` 0 is read as 1 (`readSearch`); the rest follows 5.1 to 5.4. `schemas` is not checked. `POST
/scim/v2/.search` is always 501, `searching every resource type at once is not offered; search /Users/.search or
/Groups/.search`.

## 6. Users

### 6.1 The resource VelaUX returns

`toScimUser` (`scim_users.go`):

| SCIM attribute | From the VelaUX user |
|---|---|
| `schemas` | `["urn:ietf:params:scim:schemas:core:2.0:User"]`, plus the enterprise URN where `Department` is set |
| `id` | `Name` |
| `externalId` | `ExternalID`, left out when empty |
| `userName` | `ScimUserName`, or `Email` where it is empty |
| `displayName` | `Alias`, unless `AliasFromName`, when it is left out |
| `name` | `{formatted: FormattedName, givenName: GivenName, familyName: FamilyName}`, present if any is set |
| `title` | `Title`, left out when empty |
| `emails` | one entry, `{value: Email, type: EmailType or "work", primary: true}`; none when `Email` is empty |
| `active` | `!Disabled`, always present |
| `urn:ietf:params:scim:schemas:extension:enterprise:2.0:User` | `{department: Department}`, present if set |
| `meta` | `{resourceType: "User", created: CreateTime, lastModified: UpdateTime, location: "/scim/v2/Users/<Name>"}` |

`meta.location` is a path, not an absolute URL. `meta.created` and `meta.lastModified` are `time.Time` with
`omitempty`, which `encoding/json` does not omit, so a zero time is written as `0001-01-01T00:00:00Z`. There is no
`groups` attribute on a user, and no `meta.version`.

### 6.2 What VelaUX takes from the provider

`emailOf` picks the address sign-in matches the user by:

1. the first email with `primary: true` and a non-empty `value`;
2. else the first email, if its `value` is not empty;
3. else `userName`, if it contains `@`;
4. else none.

The email's `type` is ignored when picking (`TestTheEmailSignInMatchesIsThePrimaryOne`). `aliasOf` is the name VelaUX
shows: `displayName`, else `name.formatted`, else `name.givenName + " " + name.familyName` trimmed, else empty.

`save` (`scim_users.go`) then writes, on every create, replace and patch:

| VelaUX field | Set to |
|---|---|
| `Provisioned` | `true` |
| `Email` | the picked email, as sent (its case kept) |
| `ScimUserName` | `userName`, as sent |
| `ExternalID` | `externalId`; an absent one clears it |
| `Alias`, `AliasFromName` | `displayName` and `false` if `displayName` is sent; else `aliasOf` and `true` if that is not empty; else empty and `false` if `clearAlias`; else left as they were |
| `GivenName`, `FamilyName`, `FormattedName`, `Title`, `Department` | the sent value where `ScimSettings.Stores(field)`, else empty; each is cleared before it is set |
| `EmailType` | the `type` of the first sent email whose value equals the picked email case-blind; else empty |
| `Masked` | `false` |
| `Disabled` | new user: `true` only if `active` is sent and false. Existing user: changed through `setActive` only if `active` is sent |

`clearAlias` is true for PUT, and for a PATCH with an operation `remove` on path `displayName`. The alias, the email
and its type are kept whatever the settings: they are not personal details (`TestSCIMKeepsNoPersonalDetailsByDefault`).

Before writing, `save` refuses an email another user already holds: any user but service accounts, deleted ones
included, whose email matches case-blind and who is not `Masked` gives 409, `uniqueness`, `user "<name>" has <email>
already, and sign-in finds a user by email` (`TestTwoUsersNeverShareAnEmail`).

### 6.3 Names

A user SCIM makes is named `scim-` and 12 random hex digits (`newUserID(ctx, store, "scim-")`,
`pkg/server/domain/service/user_id.go`): 6 random bytes, drawn again while a user of that name exists. The name never
carries the person's userName or email (`TestEveryProvisionedUserHasTheirOwnName`). It is the SCIM `id` and never
changes.

### 6.4 POST /Users

`CreateUser` (`scim_users.go`), under the lease (section 10):

1. No `userName`, or no email by `emailOf`: 400, `invalidValue`, `a user needs a userName and an email, which sign-in
   matches them by`.
2. `known(externalId, email)` looks among every user but service accounts, deleted ones included: first one whose
   `ExternalID` equals a non-empty `externalId` exactly, else one whose email matches case-blind and who is not
   `Masked`.
3. Found, and `Provisioned && !ScimDeleted`: 409, `uniqueness`, `the provider manages that user already, as
   "<name>"`.
4. Found otherwise (a local user, or one the provider deleted): it is taken over. `ScimDeleted` is cleared and `save`
   runs on that user, keeping its name. A local user keeps its alias unless the provider sends one
   (`TestAUserWhoSignedInAlreadyIsTakenOverNotCopied`). A deleted user found by `externalId` comes back as itself, with
   the email the provider sends now (`TestAUserIsFoundByTheirExternalIDBeforeTheirEmail`).
5. Not found: a new user `scim-<hex>` with `UserRoles` set to `SystemInfo.DexUserDefaultPlatformRoles`, then saved,
   then added to each of `SystemInfo.DexUserDefaultProjects` with that entry's roles (`joinDefaultProjects`,
   `ProjectService.AddProjectUser`). A failed project add is logged, not returned. A user whose save failed joins no
   project (`TestAUserNotProvisionedJoinsNoProject`).

The answer is 201 with the user and `Location: /scim/v2/Users/<id>`, for a take-over as for a new user. The default
roles and projects are given only to a new user, not to one taken over.

As built, a deleted user re-created without `active` stays disabled, and the 201 says `active: false`: `setActive` runs
only when `active` is sent.

Six creates of one user at once make one user; the rest get 409 (`scim_concurrency_test.go`
`TestAUserCreatedTwiceAtOnceIsOneUser`).

### 6.5 PUT /Users/{id}

`ReplaceUser`: under the lease; the user must be held by SCIM, else 404 `user "<id>" not found`; the same 400 as a
create when `userName` or the email is missing (and the stored email is kept, `TestAReplacedUserKeepsAnEmail`); then
`save` with `clearAlias` true. So a PUT without `externalId` clears it, and a PUT with neither `displayName` nor a name
clears the alias.

### 6.6 PATCH /Users/{id}

`PatchUser`: under the lease; the user must be held by SCIM, else 404; the user is turned into its SCIM form
(`toScimUser`), each operation is applied to that in order (`applyScimUserOp`), and the result is saved with `save`
(email from `emailOf`, `clearAlias` if any operation removes `displayName`). Operations are applied in memory first, so
one refused operation leaves the user as it was. The `schemas` of the PATCH body is not checked. An empty `Operations`
saves the user unchanged.

`op` is `add`, `replace` or `remove`, in any case; any other is 400, `invalidValue`, `"<op>" is not a PATCH
operation`. `add` and `replace` behave the same.

**No path.** `add` or `replace` without a `path` takes an object of attributes and applies each as if it were the path
(`applyScimUserAttrs`). The attributes are applied in no fixed order, since they are read into a Go map. A value that is not an object is 400, `invalidValue`, `a PATCH
without a path carries an object of attributes`. `remove` without a path is 400, `noTarget`, `a remove names a path`.
Okta deactivates this way: `{"op":"replace","value":{"active":false}}` (`TestOktaDeactivatesWithAPatchOfNoPath`).

**Paths.** The path is compared lower-cased (`setScimUserAttr`), so case does not matter anywhere in it, the filter
value included.

| Path | `add` / `replace` | `remove` |
|---|---|---|
| `active` | a `ScimBool`, else 400 `active takes a boolean` | 400 `mutability`, `a user is always active or not, so active cannot be removed` |
| `userName` | a string | 400 `mutability`, `<path as sent> is required` |
| `externalId` | a string | clears it |
| `displayName` | a string | clears it, and sets `clearAlias` |
| `name` | an object, else 400 `name takes an object` | clears the whole name |
| `name.formatted`, `name.givenName`, `name.familyName` | a string | clears it |
| `title` | a string | clears it |
| `urn:ietf:params:scim:schemas:extension:enterprise:2.0:User` | an object, else 400 `the enterprise extension takes an object` | clears the extension |
| `urn:ietf:params:scim:schemas:extension:enterprise:2.0:User:department` | a string | clears it |
| `emails` | a list of emails, else 400 `emails takes a list of emails`; replaces the whole list | 400 `mutability`, `<path as sent> is required` |
| `emails[type eq "work"].value`, `emails[primary eq true].value`, `emails.value` | a string; makes it the one email, keeping the first email's type or `work`; an empty string is 400 `a user keeps an email, which sign-in matches them by` | the same 400 |
| anything else | passed over, no error | passed over, no error |

A string path given a non-string is 400, `invalidValue`, `<path as sent> takes a string`. Every refusal above is a 400;
`scimType` is `invalidValue` unless the table says `mutability`.

As built, `add` and `replace` on `emails` replace the list rather than adding to it, and `emails[type eq "home"].value`
(or any value filter but the two above, or the same with other spacing) is passed over silently, leaving the email as
it was. Attributes VelaUX does not keep (`roles`, `groups`, `id`, `meta`, `schemas`) are passed over, "since providers
send them all". A personal detail the settings do not keep is accepted and then dropped by `save`.

The fuzz tests hold: one operation never panics and is refused only with a 4xx `ScimError`; a whole PATCH never changes
the user's name, `Provisioned`, `Service` or `UserRoles` (`FuzzApplyScimUserOp`, `FuzzScimPatchUser`). A PATCH by the
name of a local user is a 404 and changes nothing (`TestScimPatchKeepsLocalUsersLocal`).

### 6.7 active false and true

`setActive` (`scim_users.go`) calls the user service:

| Change | Call | Effect |
|---|---|---|
| active false, user enabled | `UserService.DisableUser` | `Disabled = true`, `TokenGeneration++`, so every session ends (`pkg/server/domain/service/user.go`) |
| active true, user disabled | `UserService.EnableUser` | `Disabled = false`; `TokenGeneration` unchanged |
| no change | none | deactivating twice is no error |

`DisableUser` first checks the user is not the last admin who can sign in (`keepAnAdmin`); `ErrLastAdmin` becomes 400,
`mutability`, `this is the last admin who can sign in, so they stay active` (`TestTheLastAdminIsNotDeactivated`). A
user created with `active: false` is stored disabled directly, without a generation change.

As built, `save` writes the user, then `setActive` writes it again; both run under the one lease.

### 6.8 DELETE /Users/{id}

`DeleteUser` (`scim_users.go`), under the lease:

1. The user must be held by SCIM, else 404 `user "<id>" not found` (so a second delete is a 404).
2. `setActive(false)`: disabled, every session ended; the last admin refusal above applies, and leaves the user as it
   was (`TestTheLastAdminIsNotDeleted`).
3. `ScimDeleted = true`.
4. By `ScimSettings.Deletes()` (empty is `clear`):

| `onDelete` | Effect |
|---|---|
| `keep` | nothing more |
| `clear` | every personal detail emptied (`clearPersonalDetails`) |
| `mask` | details emptied; `Alias = maskName(Alias)`, `Email = maskEmail(Email)`, `Masked = true` |

5. The user is written, then taken out of every SCIM group (`leaveGroups`) and their groups synced (section 7.4).

The user is kept, disabled, out of SCIM's sight (`TestDeletingAUserDisablesThemAndKeepsTheirHistory`). The mask
(`scim_settings.go`):

```go
// maskName keeps the first letter of each word: K*** T***.
func maskName(name string) string {
	words := strings.Fields(name)
	for i, w := range words {
		words[i] = string([]rune(w)[:1]) + "***"
	}
	return strings.Join(words, " ")
}

// maskEmail keeps the first letter and the domain: k***@example.com.
func maskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return maskName(email)
	}
	return string([]rune(email[:at])[:1]) + "***" + email[at:]
}
```

So `Eliot Rosewater` becomes `E*** R***`, `eliot@contoso.com` becomes `e***@contoso.com`, and an empty alias stays
empty. A masked user matches no create by email, and their masked email blocks no one, but a create with their
`externalId` brings them back unmasked (`TestAMaskedUserMatchesNoOne`, `TestWhatADeleteLeavesOfAUser`).

## 7. Groups

### 7.1 The resource

`toScimGroup` (`pkg/server/domain/service/scim_groups.go`):

```json
{"schemas":["urn:ietf:params:scim:schemas:core:2.0:Group"],"id":"3b51452d37b53913","externalId":"00g1",
 "displayName":"authors",
 "members":[{"value":"scim-be0ea8d35d60","display":"kilgore@example.com","$ref":"/scim/v2/Users/scim-be0ea8d35d60"}],
 "meta":{"resourceType":"Group","created":"2026-12-31T10:00:00Z","lastModified":"2026-12-31T10:00:00Z","location":"/scim/v2/Groups/3b51452d37b53913"}}
```

* `id` is 8 random bytes in hex, 16 characters (`randomHex(8)` in `CreateGroup`), and never changes.
* `members[].value` is the member's VelaUX user name (their SCIM `id`); `display` is their `userName` as in 6.1;
  `$ref` is the path `/scim/v2/Users/<name>`.
* Only members SCIM still holds are listed: one deleted by the provider, or outside SCIM, is left out without an error
  (`TestADeletedUserLeavesTheirGroups`, `TestAGroupOutlivesAMemberDeletedOutsideSCIM`).
* The stored record (`model.ScimGroup`) keeps `Members` as user names, sorted and without duplicates.

### 7.2 Writes

`CreateGroup`, `ReplaceGroup` and `PatchGroup` all end in `write` (`scim_groups.go`), under the lease:

1. `displayName` empty or all space: 400, `invalidValue`, `a group needs a displayName`.
2. Another group with exactly the same `displayName`: 409, `uniqueness`, `a group is named "<name>" already`.
3. Members are de-duplicated and sorted. A member with an empty `value`: 400, `invalidValue`, `each member needs a
   value, the user's id`. A member SCIM does not hold (unknown, a local user, a service account, a deleted user) is
   400, `invalidValue`, `member "<value>" is not a user here`, unless they were already a member, in which case they
   are dropped quietly.
4. The change is refused if it leaves no admin who can sign in where one could before (`keepAnAdmin`): 400,
   `mutability`, `this would leave no admin who can sign in; make another admin first`
   (`TestSCIMNeverTakesAdminFromTheLastAdminWhoCanSignIn`).
5. The group is written, then every user who was or is now a member is synced (7.4).

Only `members[].value` is read from a member; `display` and `$ref` are ignored (`memberNames`). `CreateGroup` and
`ReplaceGroup` answer with the members.

As built, the name uniqueness check is case-sensitive while the `displayName` filter is case-blind: `authors` and
`Authors` can both exist, and `displayName eq "AUTHORS"` finds both. Checked by running the service at `764a4728`.

PUT replaces `displayName`, `externalId` (absent clears it) and the whole member list (`TestReplacingAGroupSetsItsMembers`).

### 7.3 PATCH /Groups/{id}

`applyScimGroupOp` (`scim_groups.go`). `op` is `add`, `replace` or `remove`, any case; any other is 400, `invalidValue`,
`"<op>" is not a PATCH operation`.

| Path | `add` | `replace` | `remove` |
|---|---|---|---|
| none | an object of attributes, each applied as its path; `id`, `schemas` and `meta` keys skipped; not an object is 400 `a PATCH without a path carries an object of attributes` | as `add` | 400 `noTarget`, `a remove names a path` |
| `displayName` | a string, else 400 `displayName takes a string` | as `add` | 400 `mutability`, `displayName is required` |
| `externalId` | a string, else 400 `externalId takes a string` | as `add` | clears it |
| `members` | a list of members appended; not a list is 400 `members takes a list of members`; `null` or absent adds none | the list replaces the members | with a non-empty list, those values are taken out; with no value, `null` or `[]`, every member is taken out |
| `members[value eq "<v>"]` | 400 `invalidValue`, `a member is added to members, not to members[...]` | the same 400 | takes out the member whose name is exactly `<v>` |
| anything else | passed over | passed over | passed over |

The `members[...]` path is matched by

```go
var memberPath = regexp.MustCompile(`^(?i:members)\[\s*(?i:value)\s+(?i:eq)\s+"([^"]*)"\s*\]$`)
```

so the words are case-blind and the value is exact, with no escapes. Okta removes this way; Entra ID removes with a
value list (`TestMembersComeAndGoAsEachProviderSaysIt`). Okta renames with a PATCH of no path
(`TestRenamingAndDeletingAGroupReachItsMembers`). The answer is 204 with no body.

As built, `remove` on `members` with an empty list `[]` empties the group, the same as a remove with no value.

Members added by six PATCHes at once are all kept (`TestMembersAddedAtOnceAreAllKept`). The fuzz tests hold: a group
PATCH is refused only with a 4xx `ScimError`, keeps its id, leaves a non-blank name, sorted members who are all people,
and never changes a user's `Provisioned` or `Service` (`FuzzApplyScimGroupOp`, `FuzzScimPatchGroup`).

### 7.4 How membership reaches users

`syncMembers` (`scim_groups.go`) runs for each user a write touched:

1. `User.SetScimGroups(names)`, with the `displayName` of every group that has them (`scimGroupsOf`).
   `SetScimGroups` (`pkg/server/domain/model/user.go`) sorts `ScimGroups` and sets `Groups` to `SignInGroups` followed
   by any `ScimGroups` not among them. A user who has neither recorded yet has their old `Groups` moved to
   `SignInGroups` first.
2. With a group mapping service, the platform roles mapped to `Groups` are applied (`syncGroupPlatformRoles`), where
   the mapping maps anything.
3. The user is written.
4. With a group mapping service, the project roles mapped to `Groups` are applied (`SyncUserGroupMappings`); a failure
   is logged, not returned.

So group grants read `User.Groups`, which holds sign-in groups and SCIM groups together. A sign-in replaces only
`SignInGroups` and keeps what SCIM gave, with its platform roles (`TestASignInKeepsTheGroupsSCIMGave`). A removal takes
a mapped role away at once (`TestGroupPlatformRolesFollowMembership`); leaving the last group takes away the project
roles it gave (`TestLeavingTheLastGroupTakesAwayTheProjectRolesItGave`).

### 7.5 DELETE /Groups/{id}

`DeleteGroup`: under the lease; 404 `group "<id>" not found` if absent; `keepAnAdmin` with the group gone (the same 400
as 7.2); delete; sync its former members. 204 with no body.

## 8. SCIM settings

What SCIM keeps of a person: `SystemInfo.Scim`, a `model.ScimSettings` (`pkg/server/domain/model/scim.go`).

| Field | JSON | Values |
|---|---|---|
| `StoreDetails` | `storeDetails` | the master switch; off keeps nothing |
| `Fields` | `fields` | any of `givenName`, `familyName`, `formatted`, `title`, `department` (`ScimFields`) |
| `OnDelete` | `onDelete` | `keep`, `clear` or `mask`; empty is `clear` (`Deletes()`) |

Off by default: a fresh install keeps no personal details and clears them on delete.

**API** (`pkg/server/interfaces/api/scim_settings.go`), both behind `systemSetting:update` and `authCheckFilter`, in
VelaUX's own JSON (not SCIM):

| Method | Path | Body | Answer |
|---|---|---|---|
| GET | `/api/v1/scim_settings` | | `ScimSettingsResponse` |
| PUT | `/api/v1/scim_settings` | `ScimSettings` | `ScimSettingsResponse` |

```go
// dto/v1/scim.go
type ScimSettings struct {
	StoreDetails bool     `json:"storeDetails"`
	Fields       []string `json:"fields"`
	OnDelete     string   `json:"onDelete"`
}
type ScimSettingsResponse struct {
	ScimSettings
	Held   map[string]int `json:"held"`
	Erased map[string]int `json:"erased,omitempty"`
}
```

`GetSettings` (`pkg/server/domain/service/scim_settings.go`) answers the stored settings with `fields` never null and
`onDelete` resolved (`clear` where unset), and `held`: for each field, how many users (every user but service accounts,
deleted ones included) hold a non-empty value. A field no one holds is absent from `held`.

`UpdateSettings`, under the lease:

1. Any `fields` entry not in `ScimFields` is `ErrScimSettingsInvalid`, 400, 32007, `the SCIM settings name a personal
   detail or a deletion VelaUX does not know`.
2. `fields` is stored in `ScimFields` order, duplicates dropped.
3. A non-empty `onDelete` other than `keep`, `clear` or `mask` is the same 32007.
4. The settings are written to `SystemInfo`.
5. Every user (but service accounts) loses each detail the new settings no longer keep; `erased` counts them by field.
   Turning `storeDetails` off erases every field (`TestSwitchingAPersonalDetailOffErasesIt`).
6. The answer is `GetSettings` after the change, with `erased` where anything was erased.

`fields` may be stored with `storeDetails` off; nothing is kept until the switch is on. The discovery documents follow
the settings at once (4.2, 4.3).

## 9. SCIM secrets

**API** (`pkg/server/interfaces/api/scim_secret.go`), all behind `systemSetting:update` and `authCheckFilter`, in
VelaUX's own JSON:

| Method | Path | Body | Answer |
|---|---|---|---|
| GET | `/api/v1/scim_secrets` | | `ListScimSecretsResponse` |
| POST | `/api/v1/scim_secrets` | `CreateScimSecretRequest` | `CreateScimSecretResponse`, 200 |
| DELETE | `/api/v1/scim_secrets/{scimSecretID}` | | `EmptyResponse` |

```go
// pkg/server/interfaces/api/dto/v1/types.go
type CreateScimSecretRequest struct {
	ExpiresAt time.Time `json:"expiresAt,omitempty" optional:"true"` // zero is never
}
type ScimSecretBase struct {
	ID           string    `json:"id"`
	Creator      string    `json:"creator"`
	CreateTime   time.Time `json:"createTime"`
	ExpiresAt    time.Time `json:"expiresAt,omitempty"`
	LastUsedAt   time.Time `json:"lastUsedAt,omitempty"`
	LastUsedFrom string    `json:"lastUsedFrom,omitempty"`
}
type CreateScimSecretResponse struct {
	ScimSecretBase
	Secret string `json:"secret"` // shown here and nowhere else
}
type ListScimSecretsResponse struct {
	Secrets      []ScimSecretBase `json:"secrets"`
	BehindPortal bool             `json:"behindPortal,omitempty"`
}
```

As built, `expiresAt` and `lastUsedAt` are written as `0001-01-01T00:00:00Z` when zero: `omitempty` does not omit a
`time.Time`. A secret that never expires reads that way.

`CreateScimSecret` (`pkg/server/domain/service/scim_secret.go`), checked in this order:

1. A non-zero `expiresAt` not after now: `ErrScimSecretExpiry`, 400, 32004.
2. Behind a portal (below): `ErrScimBehindPortal`, 409, 32005.
3. Two or more live secrets already (expired ones do not count): `ErrScimSecretLimit`, 409, 32003.
4. A new id and secret (section 2), `Hash` the hex SHA-256 of the secret, `Creator` the caller's user name, stored.
   The answer carries `secret: "vsc_<id>_<secret>"`, the only time it is shown.

`ListScimSecrets` lists every secret, expired ones included, newest first (by `createTime`), each with its last use
(`lastUsedAt`, `lastUsedFrom`), and `behindPortal`. `DeleteScimSecret` deletes by id, expired or not; an absent one is
`ErrScimSecretNotFound`, 404, 32002. Deleting forgets its last use. A failure to read the portal trust (other than its
absence) fails both the create and the list.

**Behind a portal.** `behindPortal` reads the hub's `PortalTrust` record:

```go
return trust.Issuer != "" || trust.PortalKey != "", nil
```

No record is not behind. A record with a login provider issuer, a portal key, or both, is behind
(`TestAHubTrustingOnlyALoginProviderIsBehindAPortal`). The server mode is not consulted.

As built, being behind a portal only stops new secrets being made. `VerifyScimSecret` does not check it, so a secret made
before the hub came to trust a portal goes on working, and SCIM on that hub keeps writing `ScimGroups` that the
portal's groups token (11.2) also writes. There is no SCIM refusal with 32005: it is only ever an answer to `POST
/api/v1/scim_secrets`.

## 10. The `scim-writes` lease

Every SCIM write takes the lease `scim-writes` first (`scimLease`, `turn` in `scim_users.go`): user create, replace,
patch and delete; group create, replace, patch and delete; and `PUT /api/v1/scim_settings`. Reads take none.

`holdLease` (`pkg/server/domain/service/lease.go`) with `defaultLease{ttl: 30s, wait: 20s}`:

1. Add `Lease{Name: "scim-writes", Token: <16 random chars>, ExpiresAt: now + 30s}` with the store's add-if-absent.
   Success holds the lease; the work runs under a context that ends 20s after (`expires - ttl/3`), so it stops before
   the lease ends.
2. On `ErrRecordExist`: if the held lease has ended, try to take it over (below); if the 20s wait is out, give up;
   else sleep 20 to 79 ms and try again. A cancelled request ends the wait with its context's error.
3. Release deletes the lease only if it still holds this token.

**Takeover** (`takeOverEnded`). A lease past `ExpiresAt` is cleared by exactly one replica: the one that adds the claim
`Lease{Name: "scim-writes-takeover-<token>", ExpiresAt: now + 1h}` first. It logs `lease scim-writes ended without its
holder releasing it; taking it over`, re-reads the lease, deletes it only if the token is unchanged, and deletes every
ended claim (`clearClaims`).

A wait that runs out is `errLeaseBusy`, which `turn` makes `ErrScimBusy`: 503, 32008, `another VelaUX replica is
applying a SCIM change; try again shortly`. On a SCIM route it is a SCIM error with `status` `"503"`, that `detail`, no
`scimType`, and no `Retry-After` (`TestSCIMWritesTakeTurnsAcrossReplicas`, `TestScimKeepsTheStatusOfVelaUXsOwnRefusals`).
Work that runs past its 20s deadline fails with the context's error, a 500 on a SCIM route.

## 11. Portal and hub

### 11.1 On the portal

A Global Portal serves SCIM like any VelaUX (section 1); the identity provider is pointed at the portal. When the portal
calls a hub for a person, it signs their SCIM groups for that hub's key (`GroupsFor`,
`pkg/server/domain/service/portal_scim_groups.go`) and sends them in `X-VelaUX-Groups` (`GroupsHeader`):

* from the hub forwarder (`pkg/server/interfaces/api/hub_forward.go`) on every call that is not public, beside the
  identity header; the forwarder first strips any `X-VelaUX-Groups` the caller sent;
* from the All Hubs calls (`pkg/server/domain/service/all_hubs.go`).

`GroupsFor` answers no token for a service account or a user with no email, so no header is sent. Otherwise it signs:

```go
signPortalClaims(key, portalClaims(keyID, now, lifetime, map[string]interface{}{
	"use": "groups", "for": email, "groups": groups,
}))
```

with `iss: velaux-portal`, `aud: <keyID>`, `iat`, `exp = iat + 5m` (`portalIdentityLifetime`), Ed25519 (reference.md
3.6). `groups` is the user's `ScimGroups` only, never the sign-in groups, and `[]` rather than absent when they are in
none, so leaving every group reaches the hub (`TestThePortalSignsAUsersSCIMGroupsForAHub`). Tokens are cached per user,
key and group list. A groups token is never an identity, nor an identity a groups token (`TestAGroupsTokenIsNeverAnIdentity`).

### 11.2 On the hub

`serviceKeyCheck` (`pkg/server/interfaces/api/authentication.go`) reads `X-VelaUX-Groups` only after a key of scope
`portal`, only when `X-VelaUX-Identity` is also set, and after the identity has been resolved to a user who is not
disabled. It calls `TakeGroups` (`portal_scim_groups.go`):

1. If the hub's `PortalTrust.PortalKey` is empty, the header is ignored without an error: a hub that cannot check the
   portal's word neither takes nor refuses it (`TestAHubWithoutThePortalsKeyLeavesItsGroupsAlone`).
2. `verifyPortalGroups`: the signature against `PortalKey`; `iss` is `velaux-portal`, `use` is `groups`, `for` is not
   empty, `groups` is present; `aud` is a string equal to the calling key's ID; `exp - iat` is at most 300s; `now <
   exp` and `now >= iat - 60`. Then `for` must equal the user's email case-blind. Any failure is logged as
   `portal-signed groups for "<user>" refused: <reason>` and answered `ErrIdentityInvalid`, 401, 26009, `the user's
   identity token is not one this hub trusts; sign in again` (`TestAHubRefusesGroupsSignedForSomeoneElse`).
3. Each token is applied once: the hash of `"scim\x00" + token + "\x00" + SignInGroups joined by "\x00"` is remembered
   for 2h (`portalTokenGroupsKept`); a repeat returns at once.
4. `user.SetScimGroups(c.Groups)` (7.4), then, with a group mapping, `syncGroups`: a platform role mapped from the
   groups is given in full where the IdP-signed sign-in groups also grant it, and otherwise only as far as
   `PortalTrust.PortalRoles` takes the portal's word (`TestAHubTakesPlatformRolesFromPortalGroupsOnlyAsFarAsItTakesThePortalsWord`).
   What the IdP signed is never cut back by what the portal adds (`TestPortalGroupsNeverTakeAwayWhatTheIdPSigned`).
5. If `Groups` or `UserRoles` changed, the user is written and, with a group mapping, project roles are synced
   (`SyncPortalUserGroupMappings`, held to `PortalTrust.PortalProjectRoles`). Leaving every portal group takes away the
   project roles they gave (`TestLeavingEveryPortalGroupTakesAwayTheProjectRolesTheyGave`).

As built, step 3 records the token as applied before steps 4 and 5 run, so a store failure there is not retried for that
token until it is forgotten. The sign-in groups path (`applyGroups` in `portal_trust.go`) forgets the token on failure
instead.

**The `groups` claim.** The SCIM groups and the IdP's groups travel separately. An SSO ID token from the trusted issuer
carries the IdP's own `groups` claim (`identityClaims.Groups`, `portal_trust.go`); `Identify` checks it against
`PortalTrust.RequiredGroups` and keeps it as `SignInGroups` (`applyGroups`, `syncTokenGroups`). In
`portal_trust.go`: `inRequiredGroups(trust, groups)` is true when `RequiredGroups` is empty or any of `groups` is in it;
`applyGroups` runs `syncTokenGroups` once per ID token (its sha256 remembered 2h, forgotten on failure so the next call
retries); `syncTokenGroups` sets the token's groups as `SignInGroups`, runs `syncGroups` (platform roles, step 4), saves
the user if anything changed, then syncs project roles; `SyncPortalUserGroupMappings` (`group_mapping.go`) gives the
project roles the group mappings name, replacing roles groups gave before, keeping roles given by hand, deleting a
membership left with none, and skipping a role only a group outside `SignInGroups` grants unless
`PortalProjectRoles` takes it (at `all`, every one). A portal-signed
identity carries no groups. SCIM groups from `X-VelaUX-Groups` are taken after `Identify` and never count towards
`RequiredGroups`: with required groups set, a portal-signed person is refused (reference.md 4.1, 26025) whatever their
SCIM groups.

## 12. Every refusal

SCIM routes, in SCIM's error body (section 3). `scimType` is blank where none is sent. Files are under
`pkg/server/interfaces/api/` (`scim.go`) or `pkg/server/domain/service/`.

| Status | `scimType` | `detail` | Where |
|---|---|---|---|
| 401 | | `a SCIM secret is required as the bearer token` | `scim.go` `secretCheck` |
| 401 | | `the SCIM secret is invalid` | `scim.go` `secretCheck` |
| 400 | `invalidSyntax` | `the body is not a JSON resource: <decoder error>` | `scim.go` `readScim` |
| 400 | `invalidFilter` | `only one attribute eq "value" filter is supported` | `scim_users.go` `parseScimFilter` |
| 400 | `invalidFilter` | `users cannot be filtered by <attr>` | `scim_users.go` `unfilterable` |
| 400 | `invalidFilter` | `groups cannot be filtered by <attr>` | `scim_groups.go` via `unfilterable` |
| 404 | | `user "<id>" not found` | `scim_users.go` `scimNotFound` |
| 404 | | `group "<id>" not found` | `scim_groups.go` `scimGroupNotFound` |
| 404 | | `no such resource type` | `scim.go` `resourceType` |
| 404 | | `no such schema` | `scim.go` `schema` |
| 400 | `invalidValue` | `a user needs a userName and an email, which sign-in matches them by` | `CreateUser`, `ReplaceUser` |
| 409 | `uniqueness` | `the provider manages that user already, as "<name>"` | `CreateUser` |
| 409 | `uniqueness` | `user "<name>" has <email> already, and sign-in finds a user by email` | `save` |
| 400 | `mutability` | `this is the last admin who can sign in, so they stay active` | `setActive` |
| 400 | `invalidValue` | `"<op>" is not a PATCH operation` | `applyScimUserOp`, `applyScimGroupOp` |
| 400 | `noTarget` | `a remove names a path` | `applyScimUserAttrs`, `applyScimGroupOp` |
| 400 | `invalidValue` | `a PATCH without a path carries an object of attributes` | `applyScimUserAttrs`, `applyScimGroupOp` |
| 400 | `mutability` | `<path> is required` (userName, emails; the path as sent) | `applyScimUserOp` |
| 400 | `mutability` | `a user is always active or not, so active cannot be removed` | `applyScimUserOp` |
| 400 | `invalidValue` | `active takes a boolean` | `setScimUserAttr` |
| 400 | `invalidValue` | `<path> takes a string` | `scimPatchString`, `applyScimGroupOp` |
| 400 | `invalidValue` | `name takes an object` | `setScimUserAttr` |
| 400 | `invalidValue` | `the enterprise extension takes an object` | `setScimUserAttr` |
| 400 | `invalidValue` | `emails takes a list of emails` | `setScimUserAttr` |
| 400 | `invalidValue` | `a user keeps an email, which sign-in matches them by` | `setScimUserEmail` |
| 400 | `invalidValue` | `a group needs a displayName` | `write` |
| 409 | `uniqueness` | `a group is named "<name>" already` | `write` |
| 400 | `invalidValue` | `each member needs a value, the user's id` | `write` |
| 400 | `invalidValue` | `member "<value>" is not a user here` | `write` |
| 400 | `mutability` | `this would leave no admin who can sign in; make another admin first` | `keepAnAdmin` (`scim_groups.go`) |
| 400 | `invalidValue` | `a member is added to members, not to members[...]` | `applyScimGroupOp` |
| 400 | `mutability` | `displayName is required` | `applyScimGroupOp` |
| 400 | `invalidValue` | `members takes a list of members` | `applyScimGroupOp` |
| 503 | | `another VelaUX replica is applying a SCIM change; try again shortly` | `turn`, from `ErrScimBusy` |
| 500 | | `the request failed; the cause is in VelaUX's log` | `scim.go` `writeScimFailure` |
| 501 | | `searching every resource type at once is not offered; search /Users/.search or /Groups/.search` | `scim.go` `searchEverything` |
| 404, 405, 415, 406 | | go-restful's own text (section 3) | `scim.go` `ServiceErrors` |

`<op>`, `<id>`, `<name>` and `<value>` in quotes are written with Go's `%q`, so a quote or control character in them is
escaped.

The bcodes of `pkg/server/utils/bcode/032_scim.go`, answered in VelaUX's own body `{"BusinessCode": <code>,
"Message": "<message>"}` on the settings and secrets routes, and as in section 3 where one reaches a SCIM route:

| Var | HTTP | Code | Message | Answered by |
|---|---|---|---|---|
| `ErrScimSecretInvalid` | 401 | 32001 | `the SCIM secret is invalid` | `VerifyScimSecret`; `secretCheck` writes its own text |
| `ErrScimSecretNotFound` | 404 | 32002 | `the SCIM secret does not exist` | `DELETE /api/v1/scim_secrets/{id}` |
| `ErrScimSecretLimit` | 409 | 32003 | `two SCIM secrets are live already; revoke one before making another` | `POST /api/v1/scim_secrets` |
| `ErrScimSecretExpiry` | 400 | 32004 | `a SCIM secret's expiry must be in the future` | `POST /api/v1/scim_secrets` |
| `ErrScimBehindPortal` | 409 | 32005 | `this hub takes its users and groups from a Global Portal; provision the portal instead` | `POST /api/v1/scim_secrets` |
| `ErrScimSecretElsewhere` | 401 | 32006 | `a SCIM secret is only for the SCIM endpoints` | every route but SCIM's |
| `ErrScimSettingsInvalid` | 400 | 32007 | `the SCIM settings name a personal detail or a deletion VelaUX does not know` | `PUT /api/v1/scim_settings` |
| `ErrScimBusy` | 503 | 32008 | `another VelaUX replica is applying a SCIM change; try again shortly` | any SCIM write, `PUT /api/v1/scim_settings` |

## 13. What a conformance run meets that is not offered

What a SCIM test client such as scim2-tester would probe, and what it gets, at `764a4728`:

| Feature | Offered | What a client gets |
|---|---|---|
| Bulk (`/Bulk`) | no; `bulk.supported: false` | 404 `404: Page Not Found` |
| `/Me` | no | 404 |
| Root `.search` | no | 501 (section 5.5) |
| Sorting (`sortBy`, `sortOrder`) | no; `sort.supported: false` | ignored; the usual order (5.2) |
| ETags, `If-Match`, `meta.version` | no; `etag.supported: false` | no `ETag` header; `If-Match` ignored |
| Change password | no; `changePassword.supported: false` | a `password` sent is ignored |
| Filters beyond one `eq` | no | 400 `invalidFilter` |
| Filters on `meta.*`, `active`, `name.*`, `displayName` of users, `members` | no | 400 `invalidFilter` |
| More than 200 per page | no | cut to 200 silently |
| `groups` on a User | no | never returned; ignored on write |
| Multiple emails | one kept | the list returned holds one, marked `primary` |
| Phone numbers, addresses, roles, entitlements, x509 certificates, locale, timezone | no | ignored on write, never returned |
| Absolute `meta.location` | no | a path, `/scim/v2/...` |
| Lower-case paths, `bearer` scheme | no | 404; 401 |
| Group PATCH answering with the resource | no | 204, no body |
| `attributes` on POST, PUT, PATCH answers | no | the whole resource |

## 14. Unverified

* Whether a provider retries on the 503 without `Retry-After` is the provider's affair; nothing in the code or tests
  shows it.
* The exact go-restful texts in section 3 were captured by running the routes on a copy of `764a4728` with the
  module's pinned go-restful; a different go-restful version could word them differently.

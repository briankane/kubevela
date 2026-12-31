# API

Part of [KEP-2.9](README.md). Everything here is built unless it says otherwise. What is designed and not built is in
[proposed.md](proposed.md).

## The kinds

| Kind | Group | Scope | Written by | Is |
|---|---|---|---|---|
| `ApplicationTemplate` | `core.oam.dev/v1alpha1` | Namespaced, `vela-system` only | the Platform | the template as last sent, and whether it is published |
| `ApplicationTemplateRevision` | `core.oam.dev/v1alpha1` | Namespaced, `vela-system` only | vela-core alone | one published version, which never changes |
| `Application` | `core.oam.dev/v1beta1` | Namespaced | a project | an install, by `spec.template` |
| `Template` | `vela.oam.dev/v1alpha1` | Namespaced, a view | nobody: it is computed | a template the project in that namespace may install |

### ApplicationTemplate

```go
// apis/core.oam.dev/v1alpha1/applicationtemplate_types.go, 9ca38c5ec
// DefinitionKind is a kind of X-Definition, as a template names it.
// +kubebuilder:validation:Enum=component;trait;policy;workflowstep;source
type DefinitionKind string

// RequiredAddon is an addon a template needs enabled.
type RequiredAddon struct {
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Version is a semver range, such as ">=2.0". Any version does where it is empty.
	// +optional
	Version string `json:"version,omitempty"`
}

// RequiredDefinition is a definition a template uses.
type RequiredDefinition struct {
	Kind DefinitionKind `json:"kind"`
	// Name is the type as the template writes it.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Version is a semver range the definition's own version is in. Any does where it is empty.
	// +optional
	Version string `json:"version,omitempty"`
}

// TemplateRequires is what has to be on the hub before a template is published there.
type TemplateRequires struct {
	// Vela is a semver range of KubeVela.
	// +optional
	Vela string `json:"vela,omitempty"`
	// +optional
	// +kubebuilder:validation:MaxItems=64
	Addons []RequiredAddon `json:"addons,omitempty"`
	// Definitions are all that the template uses. A type that is not here is refused when the template is rendered.
	// +optional
	// +kubebuilder:validation:MaxItems=256
	Definitions []RequiredDefinition `json:"definitions,omitempty"`
}

// ApplicationTemplateSpec is a ready-made Application behind a form.
type ApplicationTemplateSpec struct {
	// +optional
	Title string `json:"title,omitempty"`
	// +optional
	Description string `json:"description,omitempty"`
	// +optional
	Category string `json:"category,omitempty"`
	// +optional
	Tags []string `json:"tags,omitempty"`
	// Icon is a URL.
	// +optional
	Icon string `json:"icon,omitempty"`
	// +optional
	Requires TemplateRequires `json:"requires,omitempty"`
	// Files are the template's own, by name: its CUE and its readme.
	// +kubebuilder:validation:MinProperties=1
	// +kubebuilder:validation:MaxProperties=64
	Files map[string]string `json:"files"`
}

// ApplicationTemplate is a ready-made Application that a project installs with a few parameters (KEP-2.9).
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam},shortName=apptemplate
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="TITLE",type=string,JSONPath=".spec.title"
// +kubebuilder:printcolumn:name="LATEST",type=string,JSONPath=".status.latestRevision"
// +kubebuilder:printcolumn:name="PUBLISHED",type=string,JSONPath=".status.conditions[?(@.type=='Published')].status"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ApplicationTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ApplicationTemplateSpec `json:"spec,omitempty"`
	Status PublishedStatus         `json:"status,omitempty"`
}
```

`trigger` and `action` join the `DefinitionKind` enum with trigger support (commit a21e57cf1, [Triggers](#triggers)).

| Field | Default | Absent means |
|---|---|---|
| `metadata.annotations["template.oam.dev/publishVersion"]` | none | A draft. Nothing can install it. A leading `v` is dropped, and the rest must be a full semantic version (`1.2.0`, not `1.2`). |
| `spec.title` | none | Lists show the name |
| `spec.description`, `tags`, `icon`, `category` | none | Not shown. With no `category` it is in no category's role. |
| `spec.requires.vela` | none | Any KubeVela |
| `spec.requires.addons[].version`, `definitions[].version` | none | Any version |
| `spec.requires.definitions` | none | It may use KubeVela's built-in policies and steps alone, so it renders nothing: every component has a type |
| `spec.files` | required | 1 to 64 files. Those named `*.cue`, other than `*_test.cue`, are rendered. `README.md` is the readme. Any other is carried and ignored. |

`status` is shared with KEP-2.36's blueprints and planes:

```go
type PublishedStatus struct {
	// LatestRevision is the newest published by semver, and for an Application template the newest release where it has one.
	// +optional
	LatestRevision string             `json:"latestRevision,omitempty"`
	Conditions     []metav1.Condition `json:"conditions,omitempty"`
}
```

There is one condition, `Published`. Its reasons and messages:

| Status | Reason | Message | Looked at again |
|---|---|---|---|
| True | `Published` | `version 1.2.0`. Where a parameter has no default, the pass that makes the revision adds `; not rendered here, as it has parameters that must be set`. Creating the revision wakes the publisher again, and the next pass leaves that out, so do not rely on seeing it. | on a change |
| False | `Draft` | `a draft: nothing can install it until template.oam.dev/publishVersion gives it a version` | on a change |
| False | `InvalidVersion` | `1.2 is not a semantic version, such as 1.2.0` | on a change |
| False | `NamespaceNotSupported` | `templates are published in vela-system only` | on a change |
| False | `VersionChanged` | `version 1.2.0 is published with other content: a change needs a new version`, or `redis-v1.2.0 is a revision of template <other>` | on a change |
| False | `RequirementsNotMet` | `needs addon valkey >=1.0 <2, which is not enabled; component cache-server >=2, and 1.4.0 is here`: all of them at once | every 20s |
| False | `DoesNotFit` | `with its defaults it does not render on this hub: <why>` | every 20s |
| False | `Invalid` | why it cannot be rendered at all | on a change |

### ApplicationTemplateRevision

```go
// apis/core.oam.dev/v1alpha1/applicationtemplate_types.go, 5370c3f2c
// PinnedDefinition is what this hub resolved a required definition to.
type PinnedDefinition struct {
	Kind DefinitionKind `json:"kind"`
	// Name is the type as the template writes it.
	Name string `json:"name"`
	// Type is the type an install uses, at the revision the definition had when the template was published.
	Type string `json:"type"`
	// Version is the definition's own, where it has one.
	// +optional
	Version string `json:"version,omitempty"`
	// RevisionHash is of the revision the definition had, where Type does not hold an install to it.
	// +optional
	RevisionHash string `json:"revisionHash,omitempty"`
}

// ApplicationTemplateRevisionSpec is a template as published.
type ApplicationTemplateRevisionSpec struct {
	Version string `json:"version"`
	// Hash is of the template as it was written, to tell other content under the same version.
	Hash     string                  `json:"hash"`
	Template ApplicationTemplateSpec `json:"template"`
	// +optional
	Definitions []PinnedDefinition `json:"definitions,omitempty"`
}

// ApplicationTemplateRevision is a published version of an ApplicationTemplate, which never changes.
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam},shortName=apptemplaterev
// +kubebuilder:printcolumn:name="VERSION",type=string,JSONPath=".spec.version"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ApplicationTemplateRevision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="a published version never changes: publish a new one"
	Spec ApplicationTemplateRevisionSpec `json:"spec"`
}
```

- **Name:** `<template>-v<version>`, such as `redis-v1.2.0`. **Label:** `template.oam.dev/name: redis`. The label is what says whose it is: the
  name alone is ambiguous, since a template can be called `redis-v1`.
- **`spec.hash`** is the first 16 hex characters of the SHA-256 of the template's `spec` as JSON.
- **`revisionHash`** is there for a type from a crate, and is `status.latestRevision.revisionHash` of its definition at the time. It is what says later that
  the definition has [changed](flows.md#saying-what-has-changed). A pinned type has none.
- **It has no owner reference**, so deleting the template leaves its versions, and what runs on them.

```go
// pkg/tenancy/blueprint.go, 9ca38c5ec
// RevisionName is the revision of name published at version.
func RevisionName(name, version string) string { return name + "-v" + strings.TrimPrefix(version, "v") }

// SpecHash identifies a spec, for telling another one published under the same version.
func SpecHash(spec any) string {
	b, _ := json.Marshal(spec)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:16]
}

// Newest is the highest version by semver, or empty.
func Newest(versions []string) string {
	var best *semver.Version
	out := ""
	for _, s := range versions {
		if v, err := semver.NewVersion(s); err == nil && (best == nil || v.GreaterThan(best)) {
			best, out = v, s
		}
	}
	return out
}
```

### Application

Two fields are new, and `components` is no longer required.

```go
// apis/core.oam.dev/v1beta1/application_types.go, 9ca38c5ec
	// Components are what the Application runs. With a template, they are the template's.
	// +optional
	Components []common.ApplicationComponent `json:"components,omitzero"`

	// Template makes the Application's components, policies, workflow and sources (KEP-2.9). Topology policies are all that
	// is written beside it.
	// +optional
	Template *ApplicationTemplateRef `json:"template,omitempty"`

	// Parameters are the template's, checked against what it declares.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Parameters *runtime.RawExtension `json:"parameters,omitempty"`
```

```go
// apis/core.oam.dev/v1beta1/application_template.go, 84042a402
// ApplicationTemplateRef names the template an Application is made from.
type ApplicationTemplateRef struct {
	// Name is an ApplicationTemplate in vela-system.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Version is the published version, such as 1.2.0.
	// +kubebuilder:validation:MinLength=1
	Version string `json:"version"`
}

// AsWritten is the spec as its author writes it. An Application made from a template is rendered in memory and recorded in
// its revisions with what the template makes; all that is written of it is the template, its parameters and where it goes.
func (in ApplicationSpec) AsWritten() ApplicationSpec {
	if in.Template == nil {
		return in
	}
	out := ApplicationSpec{Template: in.Template, Parameters: in.Parameters}
	for _, p := range in.Policies {
		// A template can make no topology policy, so these are the author's.
		if p.Type == v1alpha1.TopologyPolicyType {
			out.Policies = append(out.Policies, p)
		}
	}
	return out
}

// HashInclude leaves out of a hash the fields that are not set, so the hash of an Application with no template is what it
// was before there were any.
func (in ApplicationSpec) HashInclude(field string, _ interface{}) (bool, error) {
	switch field {
	case "Template":
		return in.Template != nil, nil
	case "Parameters":
		return in.Parameters != nil, nil
	}
	return true, nil
}
```

| Field | Rule |
|---|---|
| `spec.template.name`, `version` | Both required. `version` is exact, and a leading `v` is allowed and kept as written. A range is refused as a version that is not published: `no template redis 1.x is published on this hub`. |
| `spec.parameters` | Only with `spec.template`. Checked against the template's `parameter`. The CRD preserves unknown fields in it. |
| `spec.policies` | With a template, `topology` alone |
| `spec.triggers` | The project's own, beside the template's |
| `spec.components`, `sources`, `workflow` | Refused with a template |

`components` is `omitzero` and not `omitempty`: an Application written with `components: []` must be sent that way, as a CRD from before templates
requires the field.

`status.template`, set from the spec that runs:

```go
// apis/core.oam.dev/common/types.go, 9ca38c5ec
// AppTemplateStatus is the template an Application runs.
type AppTemplateStatus struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	// Revision is the ApplicationTemplateRevision.
	Revision string `json:"revision"`
	// Available is the newest version published, where it is newer than the one running.
	// +optional
	Available string `json:"available,omitempty"`
}
```

Its `conditions` gain `TemplateReady`: `True` once it rendered, `False` with the reason in its message when it could not.

### The `templates` view

Served by the core API server (KEP-2.38) in a project's namespace, and only while `EnableApplicationTemplates` is on there.

```go
// pkg/apiserver/apis/v1alpha1/types.go, 9ca38c5ec
// TemplateSpec says what the template is and what to fill in, and never its code.
type TemplateSpec struct {
	// Home is the namespace it is published in.
	Home string `json:"home"`
	Name string `json:"name"`
	// Version is the one described here: the newest release, unless another was asked for.
	Version string `json:"version"`
	// Versions are all there are to install, newest first.
	Versions    []string `json:"versions"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Category    string   `json:"category,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	// Icon is a URL.
	Icon string `json:"icon,omitempty"`
	// Granted names what lets the project install it.
	Granted string `json:"granted,omitempty"`
	// Schema is the parameter schema as OpenAPI v3 JSON, on get only.
	Schema *runtime.RawExtension `json:"schema,omitempty"`
	// UISchema is how a form asks for the parameters, from the template's +ui hints and conditions, on get only.
	UISchema *runtime.RawExtension `json:"uiSchema,omitempty"`
	// Readme is markdown, on get only.
	Readme string `json:"readme,omitempty"`
}
```

| Request | Answer |
|---|---|
| `list` | One item for each template the project may `use`, at its newest release, with no schema, form or readme |
| `get vela-system.redis` | The newest release, or the newest prerelease where there is no release, with them |
| `get vela-system.redis-v1.2.0` | That version, with them |
| Anything the project may not `use` | Left out of `list`, and 404 on `get` |

A name can hold `-v` itself, so `get` tries each reading: the whole of it as a template first, then each part before a `-v` as a template with a version of the rest. The first
that the project may use, and that has that version, is the answer.

What comes back is named `vela-system.redis` whichever version was asked for, with the version in `spec.version`, and its creation time is that revision's. `kubectl get templates` prints
`NAME`, `VERSION`, `CATEGORY` and `DESCRIPTION`.

`schema` and `uiSchema` come from `pkg/schema`'s `GenerateParameterSchemas`, given `apptemplate.Source`: the template's CUE files merged into one, sorted by name, with one
copy of each import, and `parameter` where a definition has it. If that fails the template is still answered, without them, and the server logs why.

A namespace that no project owns is answered as if Tenants were off: every template. One labelled for a project that does not hold it (yet, or any more) is answered
with none.

A `renders` request answers 403 when every reason is a refusal to use something, and 400 with `render: <the problems>` for anything else. What it returns in `status.objects` is the
objects each component makes, each with its component's name. It returns no expanded spec.

It never gives the template's CUE or the definitions it uses, since a ceiling may hide those from the project. The kind is `Template`, not
`ApplicationTemplate`, so `kubectl` never mixes the two up. `create` of a `Render` for an Application with `spec.template` expands it and checks it as
admission does.

## A template's folder

```
redis/
  metadata.yaml     required
  parameter.cue     what can be set, with +usage and +ui: hints
  template.cue      output
  README.md         shown in the Library
  redis_test.cue    optional, and never published
```

`parameter.cue` and `template.cue` are names by habit. All top-level `.cue` files but `*_test.cue` are one package, whatever `package` clause each has.
Folders inside it and files of other kinds are left out.

```go
// pkg/apptemplate/folder.go, 9ca38c5ec
// Metadata is metadata.yaml.
type Metadata struct {
	Name        string                    `json:"name"`
	Version     string                    `json:"version"`
	Title       string                    `json:"title,omitempty"`
	Description string                    `json:"description,omitempty"`
	Category    string                    `json:"category,omitempty"`
	Tags        []string                  `json:"tags,omitempty"`
	Icon        string                    `json:"icon,omitempty"`
	Requires    v1alpha1.TemplateRequires `json:"requires,omitempty"`
}
```

| Checked on load | Refused with |
|---|---|
| `metadata.yaml` has no unknown field, so a field that is only [proposed](proposed.md) is an error and not a filter nobody applies | `metadata.yaml: ... unknown field "tenants"` |
| `name` is a DNS-1123 label | `metadata.yaml: name "Redis": ...` |
| `version` is a full semantic version | `metadata.yaml: version "1.2" is not a semantic version, such as 1.2.0` |
| `icon` starts with `http://` or `https://` | `metadata.yaml: icon is not a URL` |
| Its files come to 1 MiB at most, which keeps the object and an ApplicationRevision under etcd's limit | `the template's files are N bytes, over the limit of 1048576` |
| Every version in `requires` is a range | `requires: the version of addon valkey, "new", is not a range such as ">=1.2 <2"` |
| No definition name has an `@` | `requires: redis@v3 names a revision, which means something on one hub only: give a version range` |

### Checked on the hub

A template applied with `kubectl` never was a folder, so the publisher checks it itself, with the same code. One is `Invalid` with a bad range or an `@`, with files over 1 MiB, with an icon that is not a
URL, with a parameter that takes a password, or when it does not render. The publisher and the CRD also refuse a version that is not semantic, a template outside `vela-system`, and more than 64 files.

## What a template is given, and may make

| It reads | Is |
|---|---|
| `parameter` | `spec.parameters`, over the template's defaults |
| `context.install.name` | the Application's name |
| `context.tenant`, `context.project` | as KEP-2.36 gives every render. The keys are there and empty where there is no Tenant. |

| It makes, in `output` | Notes |
|---|---|
| `components` | At least one. As in an Application, traits included. One of type `addon` or `crate` is refused, listed or not. |
| `policies` | Any but `topology` and `env-binding`. An `override` may not set a type or a trait. |
| `workflow` | Steps, not a `ref` |
| `sources` | As in an Application |
| `triggers` | KEP-2.39's, with trigger support |

Any other field in `output` is an error. `metadata` is one: labels and annotations carry an Application's identity and its `publishVersion`, so a
template may not set them.

It may import CUE's standard packages and nothing else. An import whose first element has a dot, or is `vela`, is refused: `template.cue imports
vela/kube: a template may import CUE's standard packages only`.

### Every type is listed

Rendering refuses a type that `requires.definitions` does not list with that kind, whichever value of a parameter led to it. So what a template can reach is
known when it is published, and those definitions can be pinned then. The types KubeVela builds in (`appfile.IsBuiltinPolicyType`,
`step.IsBuiltinWorkflowStepType`) need no entry.

The name listed must be the one written. `valkey/v1alpha1/cluster` and `valkey-v1alpha1-cluster` are not the same entry.

### Ranges

`requires` takes [Masterminds/semver](https://github.com/Masterminds/semver) ranges with prereleases included, compared as semver orders them:

| Range | Version here | In it |
|---|---|---|
| `>=2.0` | `2.1.0-beta.1` | yes |
| `>=2.0` | `2.0.0-beta.1` | no: it comes before 2.0.0 |
| `>=1.2 <2` | `2.0.0-beta.1` | yes, for the same reason. Write `<2.0.0-0` to keep it out. |
| `>=1.13.0-0` | `1.13.0-next` | yes. This is how to ask for 1.13 and take its prereleases. |
| `>=1.13` | a KubeVela whose version is no semantic version, such as `UNKNOWN` | not checked: that is a development build |

### Triggers

Commit a21e57cf1, on top of KEP-2.39. `output.triggers` makes triggers, and the project adds its own in `spec.triggers`.

- `ApplicationTrigger` gains `fromTemplate: bool`. Rendering sets it on the template's. Admission refuses it in a spec: `is KubeVela's to set`.
- The label `triggers` in `test.#TemplateRender`'s `expect` was already there: it takes part once `output` has them.
- `requires.definitions` gains the kinds `trigger` (a `TriggerDefinition`) and `action` (an `ActionDefinition`). They have no versions or revisions, so
  a range is refused (`... has a version range, and a definition of that kind has no version`), and an install uses them as they are now.
- Source types the engine has built in, `resource-watcher` and `cronjob`, need no entry.
- What is missing is refused with the rest: `trigger github-push: <why it cannot be loaded>`, or `action notify, and triggers are off on this hub: turn on the
  EnableApplicationTriggers feature gate`.
- `vela trigger suspend` on one a template makes answers `trigger "nightly" of application payments-api/shop is made by its template, shop: only a parameter of the template can
  change it`. `vela trigger list` shows those first, from status, with `template` as their source.

## Passwords

An Application keeps its parameters in plain text, so **a template never takes a password**. A parameter holds the name of a Config (or of a Secret), and
the form offers the ones there are:

```cue
// +usage=The user name and password it is made with
// +ui:label=Login
// +ui:optionsFrom=configs:db-login
login: string
```

| Hint | Offers | Sent to where the install runs |
|---|---|---|
| `configs:<template>[,<template>]` | the project's Configs of those ConfigTemplates | yes |
| `configs:<template>;scope=project` | the same | no |
| `configs:<template>;scope=shared` | the hub's own | no |

The hub, `vela template lint`, `push` and `publish`, and VelaUX's publish dialog all refuse a parameter with `+ui:type=Password`. A plain string that happens to be
called `password` is not caught.

## A template's tests

`vela template test` runs a folder's `*_test.cue` files with no cluster. They are a case kind of `vela/test` (KEP-2.11), so labels, `@pending`, `--focus` and
JSON output come with it.

```cue
// pkg/definition/cuetest/schema.cue, 9ca38c5ec
#TemplateRender: {
	$test: "template-render"
	// template is the template's folder, relative to the test file, which
	// is in it unless this says otherwise.
	template: *"." | string
	parameter?: {...}
	// context is what the template sees of the install: its name, and the
	// Tenant and project it is for, empty as they are outside a project.
	context: {
		install: name: *"test" | string
		tenant?: {...}
		project?: {...}
	}
	expect: {
		components?: [string]: {...}
		policies?: [string]: {...}
		workflow?: {...}
		sources?: [string]: {...}
		triggers?: [string]: {...}
		error?: _
	}
}
```

`expect` is compared as the other kinds' are: what it names must match, and the rest is free. Two parts with one
name fail the case. Its cases are labelled `template` and `render` for `--label-filter`. An example that runs is [scenario/cache/cache_test.cue](scenario/cache/cache_test.cue):

```cue
import "vela/test"

"its defaults": test.#TemplateRender & {
	expect: components: test: properties: memory: "64Mi"
}

"more memory": test.#TemplateRender & {
	context: install: name: "sessions"
	parameter: memory: "256Mi"
	expect: components: sessions: {type: "cache-server", properties: memory: "256Mi"}
}

"a size that is not offered": test.#TemplateRender & {
	parameter: memory: "3Gi"
	expect: error: =~"parameter.memory"
}
```

## Registries

| Registry | `redis` 1.2.0 is |
|---|---|
| OCI | `<registry>/app-template-redis:1.2.0` |
| Helm | the chart `app-template-redis` at 1.2.0, of type `library`, which Helm will not install, annotated `template.oam.dev/name: redis` |
| Git | the folder `<path>/app-template-redis` at the tag `app-template-redis-1.2.0` |

They are the registries addons and crates use, read through `pkg/crate/service` with the new package kind `KindTemplate`.

- **The package holds only what publishing reads**, so a version has the same hash from a folder and from any registry.
- **With no version, the newest release is read.** Where there are only prereleases it is an error that lists them: `it has only pre-releases, so name one with --version: 2.0.0-beta.2, ...`. A hub is
  looser: lists there show the newest prerelease when there is no release.
- **`metadata.yaml` must name what was asked for**, so a Git tag that got ahead of its folder is refused.
- **Addon listings leave templates out**: by the annotation in a Helm index, and in OCI and Git by the package being `app-template-<its metadata name>`. An
  addon really called `app-template-tools` is still listed. A KubeVela from before this lists a template as an addon.
- **GHCR, Docker Hub and ECR cannot list** what they hold: `registry X: it cannot list what it holds, as GHCR, Docker Hub and ECR cannot. A template in it is still read by its name`.
- **A registry nobody added** is refused with how to add it: `there is no registry "X": add it with vela addon registry add, or vela crate registry add --git for any Git host`.
- **A Git registry whose tags version everything in it** (its tag format is `v{version}`) works too. Its newest tag is read, each folder with a `metadata.yaml` is a package, and
  a template at the root is one named by its metadata. Every version in the repository is then a version of each.
- How each kind is listed:

```go
// pkg/apptemplate/registry/list.go, 9ca38c5ec
// List lists the templates in a registry, by name.
func List(ctx context.Context, store component.RegistryDataStore, registry string) ([]Listed, error) {
	reg, err := resolve(ctx, store, registry)
	if err != nil {
		return nil, err
	}
	var packages map[string][]string
	switch {
	case reg.OCIChartSource() != nil:
		packages, err = ociPackages(ctx, reg)
	case reg.ChartRepositorySource() != nil:
		packages, err = component.ListChartRepositoryPackages(ctx, reg)
	case reg.Git != nil && reg.Git.TagFormat == component.GitTagVersion:
		packages, err = releasedTogether(ctx, store, reg)
	case reg.Git != nil && reg.AddedAs() != component.AddonRegistries:
		var tags map[string]string
		tags, err = component.ListGitTags(ctx, reg.Git)
		packages = component.TaggedPackages(component.TemplatePackage(""), tags)
	default:
		packages, err = apiGitPackages(ctx, reg)
	}
	if err != nil {
		return nil, fmt.Errorf("registry %s: %w", registry, err)
	}
	var listed []Listed
	for _, pkg := range slices.Sorted(maps.Keys(packages)) {
		if name, ok := component.TemplateName(pkg); ok {
			if versions := NewestFirst(packages[pkg]); len(versions) > 0 {
				listed = append(listed, Listed{Name: name, Versions: versions})
			}
		}
	}
	return listed, nil
}

// releasedTogether lists the templates of a Git repository whose tags version all it holds, as its newest tag has them.
func releasedTogether(ctx context.Context, store component.RegistryDataStore, reg component.Registry) (map[string][]string, error) {
	versions, err := component.ListGitPackageVersions(ctx, reg.Git, "")
	if err != nil || len(versions) == 0 {
		return nil, err
	}
	newest, _ := Newest(NewestFirst(versions))
	fsys, err := service.NewService(store).ReadPackage(ctx, reg.Name, service.KindTemplate, "", newest)
	if err != nil {
		return nil, err
	}
	packages := map[string][]string{}
	dirs, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	for _, d := range dirs {
		if _, err := fs.ReadFile(fsys, path.Join(d.Name(), apptemplate.MetadataFile)); d.IsDir() && err == nil {
			packages[d.Name()] = versions
		}
	}
	// A repository of one template may keep it at the root.
	if t, err := apptemplate.LoadFS(fsys); err == nil {
		packages[component.TemplatePackage(t.Name)] = versions
	}
	return packages, nil
}

// NewestFirst sorts versions, leaving out what is not a semantic version.
func NewestFirst(versions []string) []string {
	parsed := make([]*semver.Version, 0, len(versions))
	for _, v := range versions {
		if p, err := semver.StrictNewVersion(v); err == nil {
			parsed = append(parsed, p)
		}
	}
	slices.SortFunc(parsed, func(a, b *semver.Version) int { return b.Compare(a) })
	sorted := make([]string, len(parsed))
	for i, p := range parsed {
		sorted[i] = p.Original()
	}
	return sorted
}

// Newest is the newest release among versions, newest first, or the newest of all where none is a release.
func Newest(versions []string) (version string, release bool) {
	for _, v := range versions {
		if p, err := semver.StrictNewVersion(v); err == nil && p.Prerelease() == "" {
			return v, true
		}
	}
	if len(versions) == 0 {
		return "", false
	}
	return versions[0], false
}
```

- **An OSS bucket holds none**: `registry X is an OSS bucket, which keeps no versions: share templates through a Git, Helm or OCI registry`.
- A Git read fetches the whole repository at that tag, to 50 MiB.

# The CLI and VelaUX

Part of [KEP-2.9](README.md). Everything here is built. The CLI is in kubevela's `references/cli/template*.go`, and VelaUX's part in velaux
`feat/app-templates` at 0e1f4a033.

- [The CLI](#the-cli)
- [VelaUX](#velaux)

Both write an ordinary Application as the person asking, so the hub's admission decides every install and neither client is trusted. What they add is
the form, the choices, and saying beforehand what a change does.

## The CLI

### Commands

| Command | Does | Calls | Who may |
|---|---|---|---|
| `vela template init <folder>` | Writes a template that works: a web service with its tests | nothing | anybody |
| `vela template lint <folder>` | Loads it, renders its defaults and refuses a password parameter | nothing | anybody |
| `vela template test [folder]` | Runs its `*_test.cue` | nothing | anybody |
| `vela template package <folder \| registry/name>` | Prints the `ApplicationTemplate` as YAML, for a Git repository | the registry | anybody who can read it |
| `vela template push <folder> <registry \| oci-ref>` | Runs its tests and puts it in a Helm or OCI registry | the registry | whoever may write there |
| `vela template publish <folder \| registry/name>` | Runs a folder's tests, writes the `ApplicationTemplate`, waits for the revision, and lists the definitions it opens up | create or update `applicationtemplates` in `vela-system` | write on them there |
| `vela template list [search]` | The hub's templates, a project's with `--project`, a registry's with `--registry` | `applicationtemplates`, or the `templates` view when that is refused | every project role, through the view |
| `vela template show <name \| registry/name \| ./folder>` | What it needs, its parameters and its readme | the same | the same |
| `vela template install [template]` | Writes the Application | create `applications`; `renders`, `destinations`, Configs | the project roles developer, author and admin |
| `vela template upgrade [application]` | Changes its version, its parameters, or both | update `applications`; `renders` | the same |
| `vela template installs [template]` | Applications made from templates, with the newest version of each | list `applications` | every project role, in its own projects |

| Flag | On | Does |
|---|---|---|
| `--version` | package, publish, show, install, upgrade | A version. Empty means the newest release. For `package` and `publish` it is for a template in a registry, and an error with a folder, whose version is in its `metadata.yaml`. |
| `--project`, or `-n` | list, show, install, upgrade, installs | `<tenant>/<project>`, or its namespace |
| `--name` | init, install | The template's name or the Application's. Empty means the folder's, or the template's. |
| `--set a.b=v`, `--set-string`, `--values <file>` | install, upgrade | Parameters. `--values` (`-` for stdin) goes first, `--set` over it, `--set-string` last. `--set` takes its type from the form, so a string parameter keeps `1.10`. `name=null`, which takes one out, and `list[0]=x` are read as Helm does. |
| `--to` | install | `<cluster>.<namespace>`, `<cluster>/<namespace>`, or a cluster by name or alias. Can be repeated. |
| `--dry-run` | push, install, upgrade | Has the hub check it, prints the Application or the difference, and writes nothing |
| `--wait`, `--timeout` | install, upgrade | See [waiting](#waiting) |
| `--publish-version` | upgrade | The new `app.oam.dev/publishVersion`. Needed when the Application has one, since nothing is deployed until it changes. |
| `--no-input` | all that ask | Never ask: what is needed and missing is an error |
| `--outdated`, `--all-projects` | installs | Only those with a newer version; every namespace |
| `--registry`, `--category` | list | Look in a registry; keep one category |
| `--verbose`, `--focus`, `--label-filter` | test | As in `vela def test` |
| `--force`, `--username`, `--password`, `--password-stdin` | push | Overwrite a version; sign in |
| `--timeout` | publish | 30s by default |
| `-o table\|json\|yaml` | list, show, installs | How to answer |

| Exit code | When |
|---|---|
| 0 | It worked, and with `--wait` the Application is healthy |
| 1 | It failed, was refused, or was not healthy in time |
| 2 | Wrong usage, or a parameter the form refuses |
| 3 | Not permitted: the webhook refused the template for the project or person, or Kubernetes answered Forbidden |
| 4 | Kept for a role or an Operation held for approval. No template command returns it. |
| 5 | The workflow is suspended, an approval step included |

A project that may not use a template is mostly told `there is no template cache that namespace risk-scoring may install: see vela template list --project
risk-scoring`, which exits 1. Such a person cannot read `vela-system`, so the CLI reads the view, and that does not say the template exists. Somebody who can read `vela-system` gets as far as the webhook, and exits 3.

### Waiting

| | At a terminal | In a script |
|---|---|---|
| Neither flag | Follows it, 5 minutes at most. How it goes is said, and the exit code is 0. | Does not follow. Prints `See how it is doing with: vela status sessions -n payments-api`. |
| `--wait` | Follows it, and how it goes is the exit code | the same |
| `--wait=false` | Does not follow | Does not follow |

What ends it, once `status.observedGeneration` has reached the generation that was written (until then it says `Waiting for the hub`, so an upgrade never reads how the version before it did):

```go
// references/cli/template_follow.go, 9ca38c5ec
// installEnded is whether app is as far as it goes by itself, with an error where that is not healthy.
func installEnded(app *v1beta1.Application) (bool, error) {
	message := ""
	if wf := app.Status.Workflow; wf != nil && wf.Message != "" {
		message = ": " + wf.Message
	}
	switch app.Status.Phase {
	case common.ApplicationRunning:
		return true, nil
	case common.ApplicationWorkflowFailed:
		return true, fmt.Errorf("the workflow of %s failed%s", app.Name, message)
	case common.ApplicationWorkflowTerminated:
		return true, fmt.Errorf("the workflow of %s was terminated%s", app.Name, message)
	case common.ApplicationWorkflowSuspending:
		return true, ui.Exit(ui.CodeSuspended, "the workflow of %s is suspended%s: go on with vela workflow resume %s -n %s", app.Name, message, app.Name, app.Namespace)
	case common.ApplicationDeleting:
		return true, fmt.Errorf("%s is being deleted", app.Name)
	default:
		return false, nil
	}
}
```

So `unhealthy`, a failed step that is being retried and a template that does not render (phase `rendering`, whose message is shown) are not an end: it waits for them until the timeout, then exits 1 with
`sessions is not healthy after 5m0s, and goes on: vela status sessions -n payments-api`.

`--timeout` needs `--wait`, and is 5 minutes. It is read every 2 seconds, and five failed reads in a row end it. Ctrl-C stops the following and not the install.

### Answers for scripts

`-o json` and `-o yaml` give the same fields. `list` and `installs` give an array, and `show` one object:

```go
// references/cli/template_show.go, 5370c3f2c
// listedTemplate is a template as a list answers with it.
type listedTemplate struct {
	Name  string `json:"name"`
	Title string `json:"title,omitempty"`
	// Version is its newest release.
	Version     string   `json:"version"`
	Versions    []string `json:"versions"`
	Category    string   `json:"category,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Description string   `json:"description,omitempty"`
}

// templateData is a version of a template as show answers with it: all but its code.
type templateData struct {
	listedTemplate `json:",inline"`
	From           string `json:"from"`
	Icon           string `json:"icon,omitempty"`
	// Requires is left out where the hub does not say.
	Requires *v1alpha1.TemplateRequires `json:"requires,omitempty"`
	// Definitions are what the hub resolved the ones it requires to.
	Definitions []v1alpha1.PinnedDefinition `json:"definitions,omitempty"`
	// Changed are those that have changed on the hub since this version was published.
	Changed []apptemplate.ChangedDefinition `json:"changed,omitempty"`
	// Schema is of its parameters, as OpenAPI v3.
	Schema *openapi3.Schema `json:"schema,omitempty"`
	Readme string           `json:"readme,omitempty"`
}
```

```go
// references/cli/template_installs.go, 9ca38c5ec
// templateInstalled is an Application made from a template.
type templateInstalled struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Template  string `json:"template"`
	Version   string `json:"version"`
	// Newest is the template's newest release, where the hub says.
	Newest string `json:"newest,omitempty"`
	// Outdated is that Newest is newer than Version.
	Outdated bool   `json:"outdated"`
	Status   string `json:"status,omitempty"`
}
```

`NEWER` is `newest` when that is newer: the newest release as the hub or the view has it, or `status.template.available` where neither can be read.

### Publishing and pushing

`publish` looks for the revision first. With the same content it says it is published and writes nothing. With other content it stops there, so the template on the hub is not replaced:
`version 1.0.0 of cache is published with other content: a change needs a new version`. Then it writes the template and asks every half second. If the hub's answer is a refusal it exits 1 with
`cache 1.0.0 is not published: <why>`. If there is no answer in time the reason is `nothing on the hub has looked at it: is the EnableApplicationTemplates feature gate on?`

```go
// references/cli/template.go, 84042a402
// publishTemplate applies t and waits for the hub to publish it, or to say why not.
func publishTemplate(ctx context.Context, cli client.Client, t *v1alpha1.ApplicationTemplate, timeout time.Duration) (*v1alpha1.ApplicationTemplateRevision, error) {
	rev, err := apptemplate.Published(ctx, cli, t)
	if meta.IsNoMatchError(err) {
		return nil, errNoTemplates
	}
	if err != nil || rev != nil {
		return rev, err
	}
	if err := apptemplate.Send(ctx, cli, t); err != nil {
		return nil, err
	}
	rev, err = apptemplate.Answer(ctx, cli, t, timeout)
	if errors.As(err, &apptemplate.Refused{}) || errors.Is(err, apptemplate.ErrNoAnswer) {
		return nil, fmt.Errorf("%s %s is not published: %w", t.Name, t.Annotations[v1alpha1.AnnotationTemplateVersion], err)
	}
	return rev, err
}
```

What it calls is in `pkg/apptemplate`. VelaUX calls all of it, and the publisher makes the same checks with `CheckContent`:

```go
// pkg/apptemplate/publish.go, 84042a402
// ErrNoAnswer is a hub that has neither published a version nor said why not.
var ErrNoAnswer = errors.New("nothing on the hub has looked at it: is the EnableApplicationTemplates feature gate on?")

// OtherContent is a version that is published with other content.
type OtherContent struct{ Name, Version string }

// Refused is why the hub will not publish a version.
type Refused struct{ Message string }

// Published is the hub's revision of the version t carries, or nil. It is an OtherContent where t holds something else.
func Published(ctx context.Context, cli client.Reader, t *v1alpha1.ApplicationTemplate) (*v1alpha1.ApplicationTemplateRevision, error) {
	version := t.Annotations[v1alpha1.AnnotationTemplateVersion]
	rev := &v1alpha1.ApplicationTemplateRevision{}
	err := cli.Get(ctx, client.ObjectKey{Namespace: t.Namespace, Name: tenancy.RevisionName(t.Name, version)}, rev)
	switch {
	case kerrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, err
	case rev.Spec.Hash != tenancy.SpecHash(t.Spec):
		return nil, OtherContent{Name: t.Name, Version: version}
	}
	return rev, nil
}

// Send writes t, asking the hub to publish the version it carries.
func Send(ctx context.Context, cli client.Client, t *v1alpha1.ApplicationTemplate) error {
	live := &v1alpha1.ApplicationTemplate{}
	err := cli.Get(ctx, client.ObjectKeyFromObject(t), live)
	if kerrors.IsNotFound(err) {
		return cli.Create(ctx, t.DeepCopy())
	}
	if err != nil {
		return err
	}
	if live.Annotations == nil {
		live.Annotations = map[string]string{}
	}
	live.Annotations[v1alpha1.AnnotationTemplateVersion] = t.Annotations[v1alpha1.AnnotationTemplateVersion]
	live.Spec = t.Spec
	return cli.Update(ctx, live)
}

// Answer waits for the hub to publish the version t carries. It is Refused where the hub says why not, and ErrNoAnswer where
// it says nothing in time.
func Answer(ctx context.Context, cli client.Reader, t *v1alpha1.ApplicationTemplate, timeout time.Duration) (*v1alpha1.ApplicationTemplateRevision, error) {
	sent := time.Now()
	var rev *v1alpha1.ApplicationTemplateRevision
	var refused error
	err := wait.PollUntilContextTimeout(ctx, poll, timeout, true, func(ctx context.Context) (bool, error) {
		var err error
		if rev, err = Published(ctx, cli, t); err != nil || rev != nil {
			return rev != nil, err
		}
		live := &v1alpha1.ApplicationTemplate{}
		if err := cli.Get(ctx, client.ObjectKeyFromObject(t), live); err != nil {
			return false, err
		}
		refused = nil
		c := meta.FindStatusCondition(live.Status.Conditions, ConditionPublished)
		if c != nil && c.ObservedGeneration == live.Generation && c.Status == metav1.ConditionFalse {
			refused = Refused{c.Message}
		}
		return refused != nil && time.Since(sent) > settle, nil
	})
	switch {
	case rev != nil:
		return rev, nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.As(err, &OtherContent{}):
		return nil, err
	case err != nil && !wait.Interrupted(err) && time.Since(sent) < timeout-settle:
		return nil, err
	case refused != nil:
		return nil, refused
	}
	// The client gives up a little before the deadline, with an error of its own.
	return nil, ErrNoAnswer
}
```

```go
// pkg/apptemplate/check.go, 84042a402
// PasswordParameter refuses a parameter that takes a password, which every Application made from the template would keep in
// plain text.
type PasswordParameter struct {
	// Path is the parameter's, such as db.login.
	Path string
}

// CheckContent refuses what no template may hold, whichever hub it is for.
func CheckContent(ctx context.Context, spec v1alpha1.ApplicationTemplateSpec) error {
	if err := checkFiles(spec); err != nil {
		return err
	}
	src, err := Source(spec.Files)
	if err != nil {
		return err
	}
	schemas, err := paramschema.GenerateParameterSchemas(ctx, src)
	if err != nil {
		return err
	}
	if path := passwordIn(schemas.UI, ""); path != "" {
		return PasswordParameter{Path: path}
	}
	return nil
}

func checkFiles(spec v1alpha1.ApplicationTemplateSpec) error {
	if spec.Icon != "" && !iconURL.MatchString(spec.Icon) {
		return errors.New("icon is not a URL")
	}
	size := 0
	for _, content := range spec.Files {
		size += len(content)
	}
	if size > maxSize {
		return fmt.Errorf("the template's files are %d bytes, over the limit of %d", size, maxSize)
	}
	return nil
}

// passwordIn is the path of the first parameter that takes a password, if any does.
func passwordIn(params schema.UISchema, under string) string {
	for _, p := range params {
		path := under + p.JSONKey
		if p.UIType == "Password" {
			return path
		}
		if found := passwordIn(p.SubParameters, path+"."); found != "" {
			return found
		}
		if p.AdditionalParameter != nil {
			if found := passwordIn(schema.UISchema{p.AdditionalParameter}, path+"."); found != "" {
				return found
			}
		}
	}
	return ""
}
```

`lint` warns and passes where the defaults are not enough to render it, where a definition has no range, and where there is no `README.md`. A password is refused with `parameter login.password takes a
password, which every Application made from this would keep in plain text. Take the name of a Config instead, with // +ui:optionsFrom=configs:<config template>`, however deep it is.

`show` prints, in this order: `<title>: <name> <version> from <where>`, the description, then those of `Category:`, `Tags:`, `Versions:`, `Needs:` (what `requires` has) and `Uses here:` (the pinned
definitions) that have a value, what has [changed since it was published](flows.md#saying-what-has-changed), a `Parameters` table (`NAME`, `TYPE`, `DEFAULT`, `DESCRIPTION`, a nested one by its path), and `Readme`.

```go
// references/cli/template_show.go, 5370c3f2c
func (s *shownTemplate) print(ctx context.Context, streams util.IOStreams) {
	title := s.spec.Title
	if title == "" {
		title = s.name
	}
	streams.Infof("%s: %s %s from %s\n", tl(title), tl(s.name), tl(s.version), tl(s.from))
	if s.spec.Description != "" {
		streams.Infof("%s\n", tb(s.spec.Description))
	}
	streams.Info()
	facts := newUITable()
	add := func(name string, values []string) {
		if len(values) > 0 && values[0] != "" {
			facts.AddRow(name, tl(strings.Join(values, ", ")))
		}
	}
	add("Category:", []string{s.spec.Category})
	add("Tags:", s.spec.Tags)
	add("Versions:", s.versions)
	var needs, uses []string
	if s.spec.Requires.Vela != "" {
		needs = append(needs, "KubeVela "+s.spec.Requires.Vela)
	}
	for _, a := range s.spec.Requires.Addons {
		needs = append(needs, strings.TrimSpace("addon "+a.Name+" "+a.Version))
	}
	for _, d := range s.spec.Requires.Definitions {
		needs = append(needs, strings.TrimSpace(string(d.Kind)+" "+d.Name+" "+d.Version))
	}
	for _, d := range s.pinned {
		uses = append(uses, string(d.Kind)+" "+d.Type)
	}
	add("Needs:", needs)
	add("Uses here:", uses)
	if len(facts.Rows) > 0 {
		streams.Info(facts.String())
	}
	if len(s.changed) > 0 {
		streams.Infof("\nChanged on this hub since %s was published:\n", tl(s.version))
		for _, c := range s.changed {
			streams.Infof("  %s\n", tl(changedDefinition(c)))
		}
		streams.Info("A new install uses these as they are now, and one already here does from its next change. Test the template with them, and publish a new version.")
	}

	streams.Info("\nParameters")
	params, err := s.listParameters(ctx)
	switch {
	case err != nil:
		streams.Infof("  could not be read: %s\n", tb(err.Error()))
	case len(params) == 0:
		streams.Info("  none")
	default:
		table := newUITable()
		table.AddRow("  NAME", "TYPE", "DEFAULT", "DESCRIPTION")
		for _, p := range params {
			table.AddRow("  "+tl(p.name), tl(p.typ), tl(p.byDefault), tl(p.description))
		}
		streams.Info(table.String())
	}
	if readme := strings.TrimSpace(s.spec.Files["README.md"]); readme != "" {
		streams.Infof("\nReadme\n\n%s\n", tb(readme))
	}
}
```

```go
// references/cli/template_show.go, 5370c3f2c
func changedDefinition(c apptemplate.ChangedDefinition) string {
	said := string(c.Kind) + " " + c.Name
	switch {
	case c.Gone:
		return said + ", which is not here any more"
	case c.From != "" && c.To != "":
		return said + " " + c.From + " is " + c.To
	}
	return said
}
```

After the addon behind `demo/v1alpha1/server` is upgraded it says this, for a version already published:

```text
Changed on this hub since 1.2.0 was published:
  component demo/v1alpha1/server
A new install uses these as they are now, and one already here does from its next change. Test the template with them, and publish a new version.
```

`push` takes a target with `://` in it as an OCI reference, and anything else as a registry's name. It refuses a version that is there already unless `--force` is given. For a Git registry it says to commit the folder
as `app-template-<name>` and tag it. It uses `vela crate publish`'s code, given what a template's package is called, and ends as that does: `Published <reference>`.

What `init` writes:

```go
// references/cli/template_folder.go, 9ca38c5ec
// firstTemplate is the folder init writes, by file, with NAME for the template's name.
var firstTemplate = map[string]string{
	apptemplate.MetadataFile: `name: NAME
version: 0.1.0
title: NAME
description: A web service
category: web
# Every definition the template uses. Give one a version range, such as ">=1.2 <2", if it has versions.
requires:
  definitions:
    - {kind: component, name: webservice}
    - {kind: trait, name: scaler}
`,
	"parameter.cue": `// What can be set when it is installed. The comments make its form.
parameter: {
	// +usage=The image to run
	image: *"nginx:1.27" | string
	// +usage=The port it listens on
	port: *80 | int & >0 & <65536
	// +usage=How many copies to run
	// +ui:advanced
	replicas: *1 | int & >0
}
`,
	"template.cue": `// The Application an install makes.
output: components: [{
	// Named after the install, so that two in one namespace don't clash.
	name: context.install.name
	type: "webservice"
	properties: {
		image: parameter.image
		ports: [{port: parameter.port, expose: true}]
	}
	traits: [{type: "scaler", properties: replicas: parameter.replicas}]
}]
`,
	"NAME_test.cue": `import "vela/test"

"its defaults": test.#TemplateRender & {
	expect: components: test: properties: image: "nginx:1.27"
}

"more copies": test.#TemplateRender & {
	context: install: name: "shop"
	parameter: replicas: 3
	expect: components: shop: traits: [{type: "scaler", properties: replicas: 3}]
}

"a port that is not one": test.#TemplateRender & {
	parameter: port: 70000
	expect: error: =~"parameter.port"
}
`,
	"README.md": `# NAME

What it runs, who it is for, and what to know before installing it.
```

(and the closing backtick and brace.) `NAME` is the template's name, the folder's own unless `--name` is given, in file names too. A folder with files in it is refused.

### What install does

```mermaid
flowchart TD
    A[vela template install] --> B{a terminal, and<br/>not --no-input?}
    B -->|yes| C[ask for what was not given:<br/>project, template, name, place, parameters]
    B -->|no| D[hold the flags to the form]
    D -->|"wrong or missing"| X[exit 2, nothing sent]
    C --> E[server-side dry run, and a render]
    E -->|parameters refused| C
    E --> F[show what it makes, and ask]
    D --> G[create the Application, as the person]
    F -->|yes| G
    G --> H[send each Config it names<br/>to where it runs]
    H --> I[follow it until healthy,<br/>failed or suspended]
```

- **The form is the one VelaUX draws.** `pkg/schema/form` works out from the same UI schema which fields show, which are required and what each may be. It is held to
  VelaUX's own rules by shared fixtures (`pkg/schema/form/testdata/fixtures`), and `pkg/cmd/ui/params` asks with it. `form.go` also checks a script's flags, so a
  wrong value exits 2 before the hub is called.
- **Permission is asked for first.** A `SelfSubjectAccessReview` stops somebody filling in a form that would be refused.
- **A secret is never printed**: a value whose field is a password shows as hidden, in a dry run and in the command it suggests for repeating the install.
- **An upgrade reads the Application again as it writes**, and retries on a conflict, since the controller is writing to a new one too.
- **It never goes down on its own.** With no `--version` it goes to the newest release if that is newer. An older one has to be named.
- **What the new version no longer takes** is offered for removal. A script has to remove it with `--set name=null`.

Where it goes becomes one `topology` policy for each namespace, `placement` for its own and `placement-<namespace>` for another:

```go
// references/cli/template_place.go, 9ca38c5ec
// destination is the one to names: as the hub does, <cluster>.<namespace>, or a cluster by its name or alias. One the hub
// does not list is taken as it is written, <cluster>/<namespace> or a cluster, for admission to judge.
func destination(known []views.DestinationSpec, ns, to string) (views.DestinationSpec, error) {
	var on []views.DestinationSpec
	for _, d := range known {
		if destinationName(d) == to || d.Cluster+"/"+d.Env == to {
			return d, nil
		}
		if d.Cluster == to || d.Alias == to {
			on = append(on, d)
		}
	}
	if i := slices.IndexFunc(on, func(d views.DestinationSpec) bool { return d.Env == ns }); i >= 0 {
		return on[i], nil
	}
	switch len(on) {
	case 0:
		cluster, env, ok := strings.Cut(to, "/")
		if !ok {
			env = ns
		}
		if cluster == "" || env == "" {
			return views.DestinationSpec{}, ui.Usagef("--to %q is not a destination: name a cluster, or <cluster>/<namespace>", to)
		}
		return views.DestinationSpec{Cluster: cluster, Env: env}, nil
	case 1:
		return on[0], nil
	}
	names := make([]string, len(on))
	for i, d := range on {
		names[i] = destinationName(d)
	}
	return views.DestinationSpec{}, ui.Usagef("--to %s could be any of %s", to, strings.Join(names, ", "))
}

// placementPolicies are the policies that send an Application of ns to each destination: one for each namespace it goes to.
func placementPolicies(ns string, to []views.DestinationSpec) ([]v1beta1.AppPolicy, error) {
	clusters := map[string][]string{}
	var order []string
	for _, d := range to {
		if clusters[d.Env] == nil {
			order = append(order, d.Env)
		}
		if !slices.Contains(clusters[d.Env], d.Cluster) {
			clusters[d.Env] = append(clusters[d.Env], d.Cluster)
		}
	}
	var out []v1beta1.AppPolicy
	for _, env := range order {
		name, spec := placementPolicy, v1alpha1.TopologyPolicySpec{Placement: v1alpha1.Placement{Clusters: clusters[env]}}
		if env != ns {
			name, spec.Namespace = placementPolicy+"-"+env, env
		}
		raw, err := json.Marshal(spec)
		if err != nil {
			return nil, err
		}
		out = append(out, v1beta1.AppPolicy{Name: name, Type: v1alpha1.TopologyPolicyType, Properties: &runtime.RawExtension{Raw: raw}})
	}
	return out, nil
}
```

A Config the form offered, or a script named, is sent to every namespace the Application goes to, by a config distribution called `distribute-<config>`. The
Application is written by then, so a failure is a note with the command that does it (`vela config distribute ...`), and not an error.

```go
// references/cli/template_configs.go, 9ca38c5ec
// configSourceOf is nil for a parameter that takes something else.
func configSourceOf(p *schema.UIParameter) *configSource {
	if p == nil || p.Style == nil {
		return nil
	}
	from, ok := strings.CutPrefix(p.Style.OptionsFrom, "configs:")
	if !ok {
		return nil
	}
	named, options, _ := strings.Cut(from, ";")
	out := &configSource{sent: true}
	for _, t := range strings.Split(named, ",") {
		out.templates = append(out.templates, strings.TrimSpace(t))
	}
	for _, option := range strings.Split(options, ";") {
		switch strings.ReplaceAll(option, " ", "") {
		case "scope=shared":
			out.shared, out.sent = true, false
		case "scope=project":
			out.sent = false
		}
	}
	return out
}

// configsNamed are the Configs values name that are needed wherever the Application goes, each once. Without asks they are all the
// strings, any of which may be one.
func configsNamed(asks schema.UISchema, values map[string]any) []string {
	var out []string
	add := func(v any) {
		if name, _ := v.(string); name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	for _, v := range flatParameters(asks, values) {
		if len(asks) > 0 && (v.configs == nil || !v.configs.sent) {
			continue
		}
		if list, ok := v.value.([]any); ok {
			for _, item := range list {
				add(item)
			}
			continue
		}
		add(v.value)
	}
	return out
}

// goesTo is each cluster and namespace app goes to. Clusters a policy names are taken as they are: admission has judged them,
// and whoever installs may not be able to read them.
func goesTo(ctx context.Context, cli client.Client, app *v1beta1.Application) ([]*config.ClusterTarget, error) {
	var places []v1alpha1.PlacementDecision
	for _, p := range app.Spec.Policies {
		if p.Type != v1alpha1.TopologyPolicyType {
			continue
		}
		spec := &v1alpha1.TopologyPolicySpec{}
		if p.Properties != nil {
			if err := json.Unmarshal(p.Properties.Raw, spec); err != nil {
				return nil, fmt.Errorf("policy %s: %w", p.Name, err)
			}
		}
		if len(spec.Clusters) > 0 && spec.Environment == "" && spec.Targets == nil {
			for _, cluster := range spec.Clusters {
				places = append(places, v1alpha1.PlacementDecision{Cluster: cluster, Namespace: spec.Namespace})
			}
			continue
		}
		found, err := policy.GetPlacementsFromTopologyPolicies(ctx, cli, app.Namespace, []v1beta1.AppPolicy{p}, true)
		if err != nil {
			return nil, err
		}
		places = append(places, found...)
	}
	var out []*config.ClusterTarget
	for _, at := range places {
		out = append(out, &config.ClusterTarget{ClusterName: cmp.Or(at.Cluster, types.ClusterLocalName), Namespace: cmp.Or(at.Namespace, app.Namespace)})
	}
	return out, nil
}

// sendConfigs sends each Config that app names and before did not to the namespaces app goes to. The Application is written by
// now, so what cannot be sent is said, with the command that does it. Without asks a value that is a Config's name is only said.
func (o *templateInstall) sendConfigs(ctx context.Context, f velacmd.Factory, u *ui.UI, asks schema.UISchema, app *v1beta1.Application, before, values map[string]any) {
	names := configsNamed(asks, values)
	for _, had := range configsNamed(asks, before) {
		names = slices.DeleteFunc(names, func(name string) bool { return name == had })
	}
	if len(names) == 0 {
		return
	}
	cli := f.Client()
	to, err := goesTo(ctx, cli, app)
	if err != nil {
		u.Notef("Where %s goes could not be read, so no Config was sent there: %s", app.Name, templateError(err))
		return
	}
	for _, name := range names {
		spec, added, err := newPlaces(ctx, cli, o.namespace, name, to)
		if err != nil {
			u.Notef("Whether the Config %s is where %s goes could not be read: %s", name, app.Name, templateError(err))
			continue
		}
		if len(added) == 0 {
			continue
		}
		where := make([]string, len(added))
		for i, at := range added {
			where[i] = at.ClusterName + "/" + at.Namespace
		}
		command := fmt.Sprintf("vela config distribute %s -n %s -t %s", name, o.namespace, strings.Join(where, " -t "))
		if len(asks) == 0 {
			u.Notef("What the template takes could not be read. If %s is the Config of that name, send it to %s: %s", name, strings.Join(where, " and "), command)
			continue
		}
		distribution := config.DefaultDistributionName(name)
		err = config.NewConfigFactory(cli).CreateOrUpdateDistribution(ctx, o.namespace, distribution, spec)
		if err == nil {
			err = config.SetDistributionOwner(ctx, cli, o.namespace, name, distribution)
		}
		if err != nil {
			u.Notef("The Config %s could not be sent to %s: %s\nIt is needed there: %s", name, strings.Join(where, " and "), templateError(err), command)
			continue
		}
		u.Notef("Sent the Config %s to %s", name, strings.Join(where, " and "))
	}
}

// newPlaces are those of to that the Config name of ns does not go to yet, and the distribution that takes it there as well. A name
// that is no Config's is a Secret somebody keeps themselves, and goes nowhere.
func newPlaces(ctx context.Context, cli client.Client, ns, name string, to []*config.ClusterTarget) (*config.CreateDistributionSpec, []*config.ClusterTarget, error) {
	rows, err := listConfigRows(ctx, cli, ns, "", "")
	if err != nil && !errors.Is(err, errLegacyConfigsUnreadable) {
		return nil, nil, err
	}
	if !slices.ContainsFunc(rows, func(r configRow) bool { return r.name == name }) {
		return nil, nil, nil
	}
	all, err := config.NewConfigFactory(cli).ListDistributions(ctx, ns)
	if err != nil {
		return nil, nil, err
	}
	spec := &config.CreateDistributionSpec{Configs: []*config.NamespacedName{{Name: name, Namespace: ns}}}
	for _, d := range all {
		if d.Name == config.DefaultDistributionName(name) {
			spec.Targets = slices.Clone(d.Targets)
		}
	}
	var added []*config.ClusterTarget
	for _, at := range to {
		there := func(t *config.ClusterTarget) bool { return *t == *at }
		if at.ClusterName == types.ClusterLocalName && at.Namespace == ns || slices.ContainsFunc(spec.Targets, there) {
			continue
		}
		spec.Targets, added = append(spec.Targets, at), append(added, at)
	}
	return spec, added, nil
}
```

`flatParameters` is each scalar, and each list of scalars, with the parameter that asks for it, so a Config named inside a group is found. `templateError` is the hub's words without the
webhook's preamble and request ID. `errLegacyConfigsUnreadable` is an old Secret-based Config that the person may not read, and is not an error here.

The commands say what they did: `Installed cache 1.0.0 as sessions in namespace payments-api`, `Moved sessions from cache 1.0.0 to cache 1.1.0`, `Changed the parameters of sessions, which stays at cache 1.1.0`, or
`sessions is at cache 1.1.0 already, with these parameters`.

### Lists

`list`, `show` and `install` read `ApplicationTemplate`s first. Only when Kubernetes refuses that do they read the `templates` view in the project's namespace. So
the Platform sees everything, a developer sees what the project may install, and a hub without the core API server still works for the Platform.

`vela up` applies an Application made from a template as it does any other. It refuses one that VelaUX owns and would write over:
one labelled `app.oam.dev/source-of-truth: from-velaux`, or with no such label and VelaUX's `app.oam.dev/appName` annotation. It says `payments-api/shop is managed in VelaUX, which overwrites changes made here at its next deploy.
Edit it at <page>`, where the page is a full URL if `VELAUX_URL` is set and its path if not (`pkg/utils/velaux`). An install from VelaUX's Library has neither mark, as VelaUX never writes over it, so `vela up` may change it. `vela template upgrade` does not refuse: VelaUX reads the template and parameters back from the hub.

### The other commands, and MCP

An install is stored without components, so what reads an Application has to ask what its template makes. `Running` gives the last revision's spec, or a preview where nothing has run yet.
`Preview` renders the version that is written, for a change that is still being looked at.

| Reads | What of |
|---|---|
| `vela dry-run`, `vela live-diff` (the changed side), `dryrun_application` and `diff_application` | `Preview` |
| `vela status --tree`, `vela debug`, `vela workflow` by step, and MCP's reads of an Application and of who uses a definition | `Running` |
| `vela ls` | the ApplicationRevision, which has it already |

Neither is ever written back: a restart, an apply and a GitOps document keep the Application as its author wrote it. MCP's `diff_application` also says `templateChanged` when the template, its version or
its parameters differ, so a new version that renders the same is still a change, and a direct write is held to the steps and objects that the template makes.

## VelaUX

The pages are there only when the hub reports the capability `applicationTemplates`: the gate `EnableApplicationTemplates` on the controller, and
the `templates` view served. A hub too old to say is taken not to have it.

### For the Platform: Extensions, Templates

`/app-templates` lists what the hub publishes, with who may install each, and how many installs there are and how many are behind. Those counts are for
platform admins alone, since they span projects.

![The Platform's Templates page](images/templates.png)

A template's page has its versions, the definitions each uses, who may install it and, for platform admins, its installs. **Grant To Tenant** adds
`vela:templates:vela-system.<name>` to a Tenant's grants, through the route its Access page uses (KEP-2.37), and says so when the Tenant's ceiling leaves it out.

![A template's page, with a version open](images/template.png)

When a definition that the newest release uses has [changed since it was published](flows.md#saying-what-has-changed), the list marks the template **Definitions Changed**,
and its page says which they are and what to do. One that is not on the hub any more is marked **Removed**. Each version's own definitions are marked where it is opened.

![A template whose definition has changed](images/changed.png)

**From A Registry** (`/app-templates?from=<registry>`) lists the templates in one of the registries set up for addons and crates.

![Templates in a registry](images/registry.png)

**Publish** checks before it writes: what the hub lacks, whether it renders, whether it takes a password, and whether the version is
already there with other content. It then lists the definitions that installers will use. This one is refused, as the valkey addon is not enabled:

![The Publish dialog saying what the hub lacks](images/publish.png)

### For a project: Library

`/library?project=<project>` has what the project may install, by category, with search.

With no project picked, the Library and the install page ask for one. The picker in the top bar offers whoever may see every project all of them, and not only those they belong to.

![The Library](images/library.png)

`/library/<name>?project=<project>` is the readme and the form: a name, where it goes, a version and the parameters. **What It Makes** is
the hub's own answer, asked for again as the form changes, so a refusal shows before Install is pressed.

![Installing a template, with what it makes](images/install.png)

### An Application made from one

Its Overview names the template and version, with **Update Available**. The tabs are Overview, Settings, Workflows, Environments and Revisions. There is no
component, policy or trait editor, since the template owns those.

![An Application made from a template](images/application.png)

**Settings** (`/applications/<app>/template`) is the form at any version, with what would change before it is saved. A revision's own settings open there too,
which is how to go back.

![Settings, showing what an upgrade changes](images/settings.png)

### Its server

| Route | Does | Permission |
|---|---|---|
| `GET /api/v1/app_templates` | The hub's templates, installers and counts | `appTemplate:list` |
| `GET /api/v1/app_templates/{appTemplateName}` | One, with versions, definitions and installs | `appTemplate:detail` |
| `POST /api/v1/app_templates/check` | What publishing would do | `appTemplate:create` |
| `POST /api/v1/app_templates` | Publish from a registry | `appTemplate:create` |
| `GET /api/v1/app_template_registries` | Registry names | `appTemplate:create` |
| `GET /api/v1/app_template_registries/{registry}` | A registry's templates | `appTemplate:create` |
| `GET /api/v1/projects/{p}/app_templates` | The project's Library | `project/application:list` |
| `GET /api/v1/projects/{p}/app_templates/{t}?version=` | One, with its form and places. No version is the newest release. | `project/application:list` |
| `POST /api/v1/projects/{p}/app_templates/{t}/preview` | What an install would make | `project/application:create` and `:deploy` |
| `POST /api/v1/projects/{p}/app_templates/{t}/install` | Install it | the same |
| `GET /api/v1/applications/{a}/app_template?version=&revision=` | Its template, form and values. `version` is the form's, or the one it runs. `revision` is an ApplicationRevision, whose parameters it is filled in with, at that revision's version unless `version` is given too. One made from another template, or none, is 35007. | `application:detail` |
| `POST /api/v1/applications/{a}/app_template/preview` | What a change would do | `application:update` and `:deploy` |
| `PUT /api/v1/applications/{a}/app_template` | Change it | the same |

`app-template-management` (`appTemplate:*`, any action) and `app-template-view` (`appTemplate:*`, list and detail) are new platform permissions. No role is given them: platform admins have everything already,
and anybody else is given one by an admin. The migration `2026-12-27-app-template-permissions` adds them to a hub that is
upgraded.

```go
// pkg/server/interfaces/api/dto/v1/app_template.go, 58be9914
// AppTemplate is an Application template a project may install.
type AppTemplate struct {
	Name        string   `json:"name"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Category    string   `json:"category,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	// Version is the one described: the newest release, unless another was asked for.
	Version string `json:"version"`
	// Versions are newest first.
	Versions []string `json:"versions"`
}

// ListAppTemplatesResponse are the Application templates a project may install.
type ListAppTemplatesResponse struct {
	Templates []AppTemplate `json:"templates"`
}

// AppTemplateDetail is what installing a template asks for.
type AppTemplateDetail struct {
	AppTemplate
	Readme string `json:"readme,omitempty"`
	// UISchema is the form for its parameters.
	UISchema json.RawMessage `json:"uiSchema,omitempty"`
	// Places are the project's envs, or the project alone with Tenants on.
	Places []AppTemplatePlace `json:"places"`
}

// AppTemplatePlace is an env an Application can be installed in, or with no name the project itself.
type AppTemplatePlace struct {
	Env   string `json:"env,omitempty"`
	Alias string `json:"alias,omitempty"`
	// Destinations are to choose from with Tenants on. An env goes to all of its targets.
	Destinations []AppTemplateDestination `json:"destinations,omitempty"`
}

// AppTemplateDestination is a namespace of a cluster the project may deploy to.
type AppTemplateDestination struct {
	Name      string `json:"name"`
	Cluster   string `json:"cluster"`
	Alias     string `json:"alias,omitempty"`
	Namespace string `json:"namespace"`
}

// InstallAppTemplateRequest is an Application to make from a template.
type InstallAppTemplateRequest struct {
	Name    string `json:"name" validate:"checkname"`
	Version string `json:"version,omitempty"`
	// Env is the env to install in, with Tenants off.
	Env string `json:"env,omitempty"`
	// Destinations are the names of where it goes. None is where the Application is.
	Destinations []string               `json:"destinations,omitempty"`
	Parameters   map[string]interface{} `json:"parameters,omitempty"`
}

// AppTemplatePreview is what an install would make, or why the hub refuses it.
type AppTemplatePreview struct {
	Refused string              `json:"refused,omitempty"`
	Objects []AppTemplateObject `json:"objects,omitempty"`
	// Unknown is set where the hub takes the Application and cannot say beforehand what it makes.
	Unknown bool `json:"unknown,omitempty"`
}

// AppTemplateObject is an object an install would make, without what is in it.
type AppTemplateObject struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Component string `json:"component,omitempty"`
}

// InstallAppTemplateResponse names the Application that was made.
type InstallAppTemplateResponse struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	// RunsIn are the namespaces it goes to.
	RunsIn []ClusterTarget `json:"runsIn"`
	// ConfigNamespace is where the project's Configs are, which have to be sent to any other namespace it runs in.
	ConfigNamespace string `json:"configNamespace"`
}

// ApplicationTemplateDetail is the template an application is made from, and the form that changes it. AppTemplate's version is
// the one the form is for.
type ApplicationTemplateDetail struct {
	AppTemplate
	// Installed is the version the application runs.
	Installed string `json:"installed"`
	// Update is the newest release, where the application runs an older version.
	Update string `json:"update,omitempty"`
	// Withdrawn is set where the hub has no such template, or not at this version, for the project any more.
	Withdrawn bool            `json:"withdrawn,omitempty"`
	UISchema  json.RawMessage `json:"uiSchema,omitempty"`
	// Parameters are those the version takes. A secret is held by a stand-in, which a change sends back to keep it.
	Parameters map[string]interface{} `json:"parameters"`
	// Dropped are the parameters set now that the version does not take.
	Dropped []string `json:"dropped,omitempty"`
	// Generation is of the Application this was read from.
	Generation int64 `json:"generation"`
	// Objects are what the application has made.
	Objects []ApplicationTemplateObject `json:"objects"`
	// ConfigNamespace is where the project's Configs are.
	ConfigNamespace string `json:"configNamespace"`
}

// ApplicationTemplateObject is an object an application has made.
type ApplicationTemplateObject struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
	Cluster   string `json:"cluster,omitempty"`
}

// ChangeApplicationTemplateRequest moves an application to a version of its template, with all of its parameters.
type ChangeApplicationTemplateRequest struct {
	Version    string                 `json:"version" validate:"required"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
	// Generation is of the Application the change was made to.
	Generation int64 `json:"generation" validate:"required"`
	// Revision is the one the parameters were read from, if any.
	Revision string `json:"revision,omitempty"`
}

// ApplicationTemplateChange is what a change does, or why the hub refuses it.
type ApplicationTemplateChange struct {
	Refused string `json:"refused,omitempty"`
	// Unchanged is set where there is nothing to save.
	Unchanged  bool              `json:"unchanged,omitempty"`
	From       string            `json:"from"`
	To         string            `json:"to"`
	Parameters []ParameterChange `json:"parameters"`
	// Objects are all it makes afterwards, and what it no longer makes.
	Objects []ObjectChange `json:"objects"`
	// Unknown is set where the hub takes the change and cannot say beforehand what it makes.
	Unknown bool `json:"unknown,omitempty"`
}

// The ways a parameter or an object changes.
const (
	ChangeAdded   = "added"
	ChangeRemoved = "removed"
	ChangeChanged = "changed"
)

// ParameterChange is a parameter whose value changes. A hidden one says only that it does.
type ParameterChange struct {
	Name   string      `json:"name"`
	Label  string      `json:"label,omitempty"`
	Change string      `json:"change"`
	Was    interface{} `json:"was,omitempty"`
	Is     interface{} `json:"is,omitempty"`
	Hidden bool        `json:"hidden,omitempty"`
}

// ObjectChange is an object and how it changes, or no change.
type ObjectChange struct {
```

(The last type holds an `AppTemplateObject` and `Change string`.) The Platform's side:

```go
// pkg/server/interfaces/api/dto/v1/app_template_publish.go, 0e1f4a033
// PublishedAppTemplate is an Application template on the hub, as the Platform sees it.
type PublishedAppTemplate struct {
	// Version is the newest release, and is empty where nothing has been published.
	AppTemplate
	// Problem is why the version last sent to the hub is not published.
	Problem string `json:"problem,omitempty"`
	// Installs are absent for somebody who may not list every project's Applications.
	Installs *AppTemplateInstalls `json:"installs,omitempty"`
	// Access is who may install it, and is absent with Tenants off.
	Access *AppTemplateAccess `json:"access,omitempty"`
	// Changed is that a definition its newest release uses is not what it was when that was published.
	Changed bool `json:"changed,omitempty"`
}

// AppTemplateInstalls count the Applications made from a template.
type AppTemplateInstalls struct {
	Total int `json:"total"`
	// Behind are those on a version older than the newest release.
	Behind int `json:"behind"`
}

// AppTemplateAccess is who may install a template.
type AppTemplateAccess struct {
	// Role is the one that grants it.
	Role     string      `json:"role"`
	Everyone bool        `json:"everyone,omitempty"`
	Tenants  []NameAlias `json:"tenants"`
	// Projects are those given it by themselves.
	Projects []NameAlias `json:"projects"`
}

// ListPublishedAppTemplatesResponse are the hub's Application templates.
type ListPublishedAppTemplatesResponse struct {
	Templates []PublishedAppTemplate `json:"templates"`
}

// PublishedAppTemplateDetail is a template with its versions and what is made from it.
type PublishedAppTemplateDetail struct {
	PublishedAppTemplate
	Readme   string               `json:"readme,omitempty"`
	Releases []AppTemplateRelease `json:"releases"`
	Made     []AppTemplateMade    `json:"made"`
}

// AppTemplateRelease is a published version.
type AppTemplateRelease struct {
	Version     string                  `json:"version"`
	Published   time.Time               `json:"published"`
	Installs    int                     `json:"installs"`
	Definitions []AppTemplateDefinition `json:"definitions"`
}

// AppTemplateDefinition is a definition an install uses, with no grant of its own on it.
type AppTemplateDefinition struct {
	Kind    string `json:"kind"`
	Type    string `json:"type"`
	Version string `json:"version,omitempty"`
	// Changed is that it has changed on the hub since the template was published, and Now is its version there, where it
	// has one. Gone is that the hub has it no more.
	Changed bool   `json:"changed,omitempty"`
	Now     string `json:"now,omitempty"`
	Gone    bool   `json:"gone,omitempty"`
}

// AppTemplateMade is an Application made from a template.
type AppTemplateMade struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Project   string `json:"project,omitempty"`
	Version   string `json:"version"`
	Behind    bool   `json:"behind,omitempty"`
}

// ListAppTemplateRegistriesResponse are the names of the registries templates can be published from.
type ListAppTemplateRegistriesResponse struct {
	Registries []string `json:"registries"`
}

// RegistryAppTemplate is a template in a registry.
type RegistryAppTemplate struct {
	Name string `json:"name"`
	// Versions are newest first.
	Versions []string `json:"versions"`
	// Newest is the newest release, or the newest of all where none is one.
	Newest string `json:"newest"`
	// Published are the versions the hub has under this name.
	Published []string `json:"published"`
}

// ListRegistryAppTemplatesResponse are the templates in a registry.
type ListRegistryAppTemplatesResponse struct {
	Templates []RegistryAppTemplate `json:"templates"`
}

// PublishAppTemplateRequest names a version of a template in a registry.
type PublishAppTemplateRequest struct {
	Registry string `json:"registry" validate:"required"`
	Name     string `json:"name" validate:"checkname"`
	Version  string `json:"version" validate:"required"`
}

// AppTemplatePublishCheck is what publishing a version would do, or why it would be refused.
type AppTemplatePublishCheck struct {
	AppTemplate
	Readme string `json:"readme,omitempty"`
	// Published is set where the hub has this very version.
	Published bool `json:"published,omitempty"`
	// Problems are all there is to put right first.
	Problems    []string                `json:"problems"`
	Definitions []AppTemplateDefinition `json:"definitions"`
}

// PublishAppTemplateResponse is the version published.
type PublishAppTemplateResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	// Pending is set where the hub had not answered in time.
	Pending bool `json:"pending,omitempty"`
```

(and the closing brace.)

| Code | HTTP | Message |
|---|---|---|
| 10039 | 400 | `the application is made from a template` |
| 35001 | 400 | `this hub does not serve Application templates` |
| 35002 | 404 | `the project has no such template, or no such version of it` |
| 35003 | 400 | `the project cannot install there` |
| 35004 | 409 | `an application of this name already exists. Choose another name` |
| 35005 | 400 | `the hub refused the install`, and why |
| 35006 | 409 | `this application changed since you opened it. Reload to see how it is now` |
| 35007 | 400 | `this is not made from a template` |
| 35008 | 400 | `a hidden value could not be kept. Enter it again` |
| 35009 | 400 | `the registry could not be read`, and why |
| 35010 | 400 | `this version cannot be published`, and why |

How each part works:

- **Two clients.** `KubeClient` acts as the signed-in person and `ServerKubeClient` as VelaUX. Installing, changing and publishing use the first, so the hub judges the person.
  The Library reads the view with the second, in the project's namespace, once VelaUX has checked the person's own permission on the project.
- **Preview is a server-side dry run**, then a `renders` request for what it makes. When the hub takes the Application and cannot say what it makes, the answer is
  `unknown` and Install stays open.
- **A project's namespace** is the one its claim holds with Tenants on. With Tenants off it is its env's, the person picks an env, and the install goes to all of
  that env's targets.
- **A secret is never sent to the browser.** Its place is held by `velaux:unchanged:<path>`, and a change that sends that back keeps the stored value. If a
  field stops being a secret in the new version the value is dropped and named, never shown.
- **A change carries the generation it was read at.** If the Application has moved on since, the answer is 35006. It is not merged.
- **An Application with a `publishVersion`** gets a new one with each change that changes something, or nothing would be deployed.
- **Publishing waits 20 seconds**, asking every half second, then answers that it is pending. An answer from the first 2 seconds that is about the version before is
  ignored.
- **The sync from the hub** shows an Application's components from its latest ApplicationRevision, since the stored spec has none, and keeps `template` in VelaUX's
  record.
- **Nothing else edits it**, or VelaUX's own copy would replace the template with what it once made. A filter answers 10039 on every route that would, and `RefuseFromTemplate` does the same in the services behind
  them, for a caller that comes another way:

| Under `/applications/{appName}` | |
|---|---|
| Refused | `deploy`, `reset`, `expressions` (PUT), `revisions/{r}/rollback`; adding, changing and removing `components`, their `traits`, `policies`, `sources`, `workflows` and `app-triggers`; adding and changing `envs` and `triggers` |
| Allowed | Deleting it, its name and description, removing an env or a trigger, `recycle`, `pause`, `resume`, `reconcile-interval`, `restart-workflow`, `compare`, `dry-run`, and everything that reads |

```go
// pkg/server/domain/service/app_template.go, 58be9914
// RefuseFromTemplate says why an application made from t is not edited here.
func RefuseFromTemplate(t *v1beta1.ApplicationTemplateRef) error {
	return bcode.ErrApplicationFromTemplate.SetMessage(fmt.Sprintf(
		"this application is made from the template %s %s, which decides what is in it", t.Name, t.Version))
}

// application is the Application req asks for, and what is said once it is made. Its template is one the hub lists for the project.
func (s *appTemplateServiceImpl) application(ctx context.Context, project, name string, req apisv1.InstallAppTemplateRequest) (*v1beta1.Application, *apisv1.InstallAppTemplateResponse, error) {
	places, err := s.places(ctx, project)
	if err != nil {
		return nil, nil, err
	}
	i := slices.IndexFunc(places, func(p place) bool { return p.Env == req.Env })
	if i < 0 {
		return nil, nil, bcode.ErrAppTemplatePlace
	}
	at := places[i]
	t, _, err := s.hubTemplate(ctx, at.namespace, name, req.Version)
	if err != nil {
		return nil, nil, err
	}
	to := at.to
	if at.Env == "" {
		if to = nil; len(req.Destinations) > 0 {
			for _, asked := range req.Destinations {
				j := slices.IndexFunc(at.to, func(d views.DestinationSpec) bool { return destinationName(d) == asked })
				if j < 0 {
					return nil, nil, bcode.ErrAppTemplatePlace
				}
				to = append(to, at.to[j])
			}
		}
	}
	policies, err := placementPolicies(at.namespace, to)
	if err != nil {
		return nil, nil, err
	}
	app := &v1beta1.Application{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: v1beta1.ApplicationKind},
		ObjectMeta: metav1.ObjectMeta{Namespace: at.namespace, Name: req.Name},
		Spec:       v1beta1.ApplicationSpec{Template: &v1beta1.ApplicationTemplateRef{Name: t.Spec.Name, Version: t.Spec.Version}, Policies: policies},
	}
	if len(req.Parameters) > 0 {
		raw, err := json.Marshal(req.Parameters)
		if err != nil {
			return nil, nil, err
		}
		app.Spec.Parameters = &runtime.RawExtension{Raw: raw}
	}
	configs, err := s.configNamespace(ctx, project, at)
	if err != nil {
		return nil, nil, err
	}
	made := &apisv1.InstallAppTemplateResponse{Name: app.Name, Namespace: app.Namespace, ConfigNamespace: configs}
	for _, d := range to {
		made.RunsIn = append(made.RunsIn, apisv1.ClusterTarget{ClusterName: d.Cluster, Namespace: d.Env})
	}
	if len(to) == 0 {
		made.RunsIn = []apisv1.ClusterTarget{{ClusterName: multicluster.ClusterLocalName, Namespace: app.Namespace}}
	}
	return app, made, nil
}

// templateForm is what asks for t's parameters, or nil where it takes none. The hub's own form keeps the template's +ui
// hints; a hub without one still says what the parameters are.
func templateForm(t *views.Template, u *unstructured.Unstructured) (json.RawMessage, error) {
	if form, found, _ := unstructured.NestedFieldNoCopy(u.Object, "spec", "uiSchema"); found && form != nil {
		return json.Marshal(form)
	}
	if t.Spec.Schema == nil || len(t.Spec.Schema.Raw) == 0 {
		return nil, nil
	}
	params := &openapi3.Schema{}
	if err := json.Unmarshal(t.Spec.Schema.Raw, params); err != nil {
		return nil, fmt.Errorf("the parameters of template %s could not be read: %w", t.Spec.Name, err)
	}
	return json.Marshal(renderDefaultUISchema(params))
}

// refusal is why the hub refuses an Application, or "" for an error that is not a refusal.
func refusal(err error) string {
	var status apierrors.APIStatus
	if !errors.As(err, &status) || status.Status().Code < 400 || status.Status().Code >= 500 {
		return ""
	}
	says := status.Status().Message
	if !webhookSays.MatchString(says) {
		return says
	}
	says = requestUID.ReplaceAllString(webhookSays.ReplaceAllString(says, ""), "")
	if !strings.Contains(says, "\n  2) ") {
		says = onlyProblem.ReplaceAllString(says, "")
	}
	return says
}

func (s *appTemplateServiceImpl) PreviewAppTemplate(ctx context.Context, project, name string, req apisv1.InstallAppTemplateRequest) (*apisv1.AppTemplatePreview, error) {
	app, _, err := s.application(ctx, project, name, req)
	if err != nil {
		return nil, err
	}
	if err := s.KubeClient.Create(ctx, app.DeepCopy(), client.DryRunAll); err != nil {
		if apierrors.IsAlreadyExists(err) {
			return &apisv1.AppTemplatePreview{Refused: bcode.ErrAppTemplateNameTaken.Message}, nil
		}
		if why := refusal(err); why != "" {
			return &apisv1.AppTemplatePreview{Refused: why}, nil
		}
		return nil, err
	}
	made, err := s.render(ctx, app)
	if err != nil {
		// The Application is admitted, so it can be installed all the same.
		klog.Warningf("cannot say what an install of template %s makes: %s", name, err.Error())
		return &apisv1.AppTemplatePreview{Unknown: true}, nil
	}
	out := &apisv1.AppTemplatePreview{Objects: []apisv1.AppTemplateObject{}}
	for _, o := range made {
		out.Objects = append(out.Objects, o.AppTemplateObject)
	}
	return out, nil
}

// render is what the hub says app makes.
func (s *appTemplateServiceImpl) render(ctx context.Context, app *v1beta1.Application) ([]renderedObject, error) {
	spec, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&app.Spec)
	if err != nil {
		return nil, err
	}
	render := &unstructured.Unstructured{Object: map[string]interface{}{"spec": spec}}
	render.SetGroupVersionKind(renderView)
	render.SetNamespace(app.Namespace)
	render.SetName(app.Name)
	if err := s.KubeClient.Create(ctx, render); err != nil {
		return nil, err
	}
	made := &views.Render{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(render.Object, made); err != nil {
		return nil, err
	}
	var out []renderedObject
	for _, o := range made.Status.Objects {
		u := &unstructured.Unstructured{}
		if json.Unmarshal(o.Object.Raw, &u.Object) != nil || u.GetKind() == "" {
			continue
		}
		out = append(out, renderedObject{
			AppTemplateObject: apisv1.AppTemplateObject{Kind: u.GetKind(), Name: u.GetName(), Component: o.Component},
			key:               strings.Join([]string{o.Component, u.GetAPIVersion(), u.GetKind(), u.GetNamespace(), u.GetName()}, "/"),
			body:              u.Object,
		})
	}
	return out, nil
}

func (s *appTemplateServiceImpl) InstallAppTemplate(ctx context.Context, project, name string, req apisv1.InstallAppTemplateRequest) (*apisv1.InstallAppTemplateResponse, error) {
	app, made, err := s.application(ctx, project, name, req)
	if err != nil {
		return nil, err
	}
	if err := s.KubeClient.Create(ctx, app); err != nil {
		if apierrors.IsAlreadyExists(err) {
			return nil, bcode.ErrAppTemplateNameTaken
		}
		if why := refusal(err); why != "" {
			return nil, bcode.ErrAppTemplateRefused.SetMessage(why)
		}
		return nil, err
	}
	return made, nil
}
```

`refusal` gives the hub's words for any 4xx, and nothing for the rest, which stay errors. `placementPolicies` is the CLI's, line for line.

```go
// pkg/server/domain/service/app_template_change.go, 58be9914
// change makes req's change to the Application as it is now.
func (s *appTemplateServiceImpl) change(ctx context.Context, m *model.Application, req apisv1.ChangeApplicationTemplateRequest) (*templateChange, error) {
	app, err := s.hubApplication(ctx, m)
	if err != nil {
		return nil, err
	}
	if app.Generation != req.Generation {
		return nil, bcode.ErrAppTemplateChanged
	}
	c := &templateChange{before: app.DeepCopy(), after: app}
	if c.had, err = decodeParameters(app.Spec.Parameters); err != nil {
		return nil, err
	}
	name, to := app.Spec.Template.Name, plainVersion(req.Version)
	if c.was, err = s.formOf(ctx, app.Namespace, name, app.Spec.Template.Version); err != nil {
		return nil, err
	}
	if c.is, err = s.formOf(ctx, app.Namespace, name, to); err != nil {
		return nil, err
	}
	kept := c.had
	if req.Revision != "" {
		spec, err := s.revisionSpec(ctx, m, req.Revision)
		if err != nil {
			return nil, err
		}
		if kept, err = decodeParameters(spec.Parameters); err != nil {
			return nil, err
		}
	}
	secrets, lost := map[string]interface{}{}, false
	eachSecret(c.is, kept, func(path string, v interface{}) interface{} { secrets[path] = v; return v })
	c.has = eachSecret(c.is, req.Parameters, func(_ string, v interface{}) interface{} {
		text, _ := v.(string)
		path, held := strings.CutPrefix(text, heldSecret)
		if !held {
			return v
		}
		secret, found := secrets[path]
		lost = lost || !found
		return secret
	})
	if lost {
		return nil, bcode.ErrAppTemplateSecretLost
	}
	sameParameters := len(c.had) == 0 && len(c.has) == 0 || reflect.DeepEqual(c.had, c.has)
	if c.same = sameParameters && to == plainVersion(app.Spec.Template.Version); c.same {
		return c, nil
	}
	if to != plainVersion(app.Spec.Template.Version) {
		app.Spec.Template.Version = to
	}
	if !sameParameters {
		app.Spec.Parameters = nil
		if len(c.has) > 0 {
			raw, err := json.Marshal(c.has)
			if err != nil {
				return nil, err
			}
			app.Spec.Parameters = &runtime.RawExtension{Raw: raw}
		}
	}
	// An Application with a publish version is deployed only when that changes.
	if oam.GetPublishVersion(app) != "" {
		oam.SetPublishVersion(app, utils.GenerateVersion("template"))
	}
	return c, nil
}

func (s *appTemplateServiceImpl) ChangeApplicationTemplate(ctx context.Context, m *model.Application, req apisv1.ChangeApplicationTemplateRequest) (*apisv1.InstallAppTemplateResponse, error) {
	var app *v1beta1.Application
	// The controller writes to the Application too, most of all just after it is installed.
	err := retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		c, err := s.change(ctx, m, req)
		if err != nil {
			return err
		}
		if app = c.after; c.same {
			return nil
		}
		return s.KubeClient.Update(ctx, app)
	})
	if apierrors.IsConflict(err) {
		return nil, bcode.ErrAppTemplateChanged
	}
	if err != nil {
		if why := refusal(err); why != "" {
			return nil, bcode.ErrAppTemplateRefused.SetMessage(why)
		}
		return nil, err
	}
	out := &apisv1.InstallAppTemplateResponse{Name: app.Name, Namespace: app.Namespace, RunsIn: []apisv1.ClusterTarget{}}
	if out.ConfigNamespace, err = s.configsOf(ctx, m, app); err != nil {
		return nil, err
	}
	to, err := policy.GetPlacementsFromTopologyPolicies(ctx, s.ServerKubeClient, app.Namespace, app.Spec.Policies, true)
	if err != nil {
		// The change is saved. The application itself says what is wrong with where it goes.
		klog.Warningf("cannot say where application %s goes: %s", m.Name, err.Error())
	}
	for _, d := range to {
		out.RunsIn = append(out.RunsIn, apisv1.ClusterTarget{ClusterName: d.Cluster, Namespace: cmp.Or(d.Namespace, app.Namespace)})
	}
	return out, nil
}

// eachSecret is a copy of values with every secret in it replaced by what as makes of its path and value.
func eachSecret(form schema.UISchema, values map[string]interface{}, as func(path string, v interface{}) interface{}) map[string]interface{} {
	var walk func(p *schema.UIParameter, path string, v interface{}) interface{}
	item := func(p *schema.UIParameter) *schema.UIParameter {
		if p.AdditionalParameter != nil && p.UIType != "Structs" {
			return p.AdditionalParameter
		}
		return &schema.UIParameter{SubParameters: p.SubParameters}
	}
	walk = func(p *schema.UIParameter, path string, v interface{}) interface{} {
		if p == nil {
			return v
		}
		if p.UIType == passwordInput {
			return as(path, v)
		}
		switch t := v.(type) {
		case map[string]interface{}:
			out := make(map[string]interface{}, len(t))
			for k, of := range t {
				sub := parameterNamed(p.SubParameters, k)
				if p.UIType == "StructMap" || p.AdditionalParameter != nil {
					sub = item(p)
				}
				out[k] = walk(sub, path+"."+k, of)
			}
			return out
		case []interface{}:
			out := make([]interface{}, len(t))
			for i := range t {
				out[i] = walk(item(p), fmt.Sprintf("%s[%d]", path, i), t[i])
			}
			return out
		}
		return v
	}
	out := make(map[string]interface{}, len(values))
	for k, v := range values {
		out[k] = walk(parameterNamed(form, k), k, v)
	}
	return out
}
```

`formOf` is the form of the version it runs. What was a secret there stays hidden even where the new version calls it plain text. A plain string can still hold something secret, and a version published before the hub
looked for passwords can ask for one, which is why there are secrets to hide.

Publishing, with the CLI's and the hub's own checks. Only the wording is VelaUX's:

```go
// pkg/server/domain/service/app_template_publish.go, 4a6afca19
// unfit is what is wrong with t itself, whatever hub it is for.
func unfit(ctx context.Context, t *v1alpha1.ApplicationTemplate) []string {
	if _, err := apptemplate.Render(t.Spec, apptemplate.Install{Name: t.Name}); err != nil && !errors.Is(err, apptemplate.ErrParameters) {
		return []string{err.Error()}
	}
	err := apptemplate.CheckContent(ctx, t.Spec)
	var password apptemplate.PasswordParameter
	switch {
	case errors.As(err, &password):
		return []string{fmt.Sprintf("the parameter %s takes a password, which every application made from it would keep in plain text. It should take the name of a Config", password.Path)}
	case err != nil:
		return []string{err.Error()}
	}
	return nil
}

// published is the hub's revision of the version t carries, or nil, and why t can never be that version, if it holds other content.
func (s *appTemplateServiceImpl) published(ctx context.Context, t *v1alpha1.ApplicationTemplate) (rev *v1alpha1.ApplicationTemplateRevision, other string, err error) {
	rev, err = apptemplate.Published(ctx, s.ServerKubeClient, t)
	var held apptemplate.OtherContent
	switch {
	case errors.As(err, &held):
		return nil, fmt.Sprintf("version %s is published with other content, and a published version never changes. Give the change a new version", held.Version), nil
	case meta.IsNoMatchError(err):
		return nil, "", bcode.ErrAppTemplatesNotServed
	}
	return rev, "", err
}

func (s *appTemplateServiceImpl) CheckAppTemplatePublish(ctx context.Context, req apisv1.PublishAppTemplateRequest) (*apisv1.AppTemplatePublishCheck, error) {
	t, err := s.fetch(ctx, req)
	if err != nil {
		return nil, err
	}
	out := &apisv1.AppTemplatePublishCheck{AppTemplate: describedTemplate(t.Name, req.Version, []string{req.Version}, t.Spec), Readme: t.Spec.Files[readmeFile],
		Problems: []string{}, Definitions: []apisv1.AppTemplateDefinition{}}
	rev, other, err := s.published(ctx, t)
	switch {
	case err != nil:
		return nil, err
	case other != "":
		out.Problems = append(out.Problems, other)
		return out, nil
	case rev != nil:
		out.Published, out.Definitions = true, definitionsOf(rev.Spec.Definitions)
		return out, nil
	}
	out.Problems = append(out.Problems, unfit(ctx, t)...)
	pinned, err := apptemplate.Resolve(oamutil.SetNamespaceInCtx(ctx, t.Namespace), s.ServerKubeClient, t.Spec.Requires)
	var unmet apptemplate.Unmet
	switch {
	case errors.As(err, &unmet):
		for _, u := range unmet {
			out.Problems = append(out.Problems, "this hub needs "+u)
		}
	case err != nil:
		out.Problems = append(out.Problems, err.Error())
	}
	out.Definitions = definitionsOf(pinned)
	return out, nil
}

func (s *appTemplateServiceImpl) PublishAppTemplate(ctx context.Context, req apisv1.PublishAppTemplateRequest) (*apisv1.PublishAppTemplateResponse, error) {
	t, err := s.fetch(ctx, req)
	if err != nil {
		return nil, err
	}
	out := &apisv1.PublishAppTemplateResponse{Name: t.Name, Version: req.Version}
	refuse := func(why string) error { return bcode.ErrAppTemplateNotPublished.SetMessage(why) }
	rev, other, err := s.published(ctx, t)
	switch {
	case err != nil:
		return nil, err
	case other != "":
		return nil, refuse(other)
	case rev != nil:
		return out, nil
	}
	if problems := unfit(ctx, t); len(problems) > 0 {
		return nil, refuse(problems[0])
	}
	if err := apptemplate.Send(ctx, s.KubeClient, t); err != nil {
		if why := refusal(err); why != "" {
			return nil, refuse(why)
		}
		return nil, err
	}
	_, err = apptemplate.Answer(ctx, s.ServerKubeClient, t, publishWait)
	var refused apptemplate.Refused
	switch {
	case errors.As(err, &refused):
		return nil, refuse(refused.Message)
	case errors.Is(err, apptemplate.ErrNoAnswer):
		out.Pending = true
	case err != nil:
		return nil, err
	}
	return out, nil
}
```

Who may install is worked out from the Tenants' and projects' grants. `c.holds(roles, role)` follows a role that holds others, so `vela:templates:all`, the template's category and `vela:all` all count. A Tenant
has its ancestors' grants, and every ceiling above it has to hold the role too:

```go
// pkg/server/infrastructure/datastore/tenancy/template_installers.go, 58be9914
// TemplateInstallers are who may install an application template.
type TemplateInstallers struct {
	// Everyone is set where the hub gives it to every Tenant. A Tenant's limit can still take it away.
	Everyone bool
	Tenants  []Named
	// Projects are those given it by themselves, where their Tenant is not.
	Projects []Named
}
```

```go
// pkg/server/infrastructure/datastore/tenancy/template_installers.go, 58be9914
// TemplateInstallers reads who may install the hub's templates, to ask of each by name.
func (s *Store) TemplateInstallers(ctx context.Context) (func(template string) TemplateInstallers, error) {
	h, err := s.read(ctx)
	if err != nil {
		return nil, err
	}
	c, err := s.catalogue(ctx)
	if err != nil {
		return nil, err
	}
	return func(template string) TemplateInstallers {
		role := roles.TemplateRole(oam.SystemDefinitionNamespace, template)
		out := TemplateInstallers{Everyone: c.def != "" && c.holds([]string{c.def}, role)}
		within := func(level []*v1alpha1.Tenant) bool {
			return !slices.ContainsFunc(limitsOn(level, ScopeTenant), func(l []string) bool { return !c.holds(l, role) })
		}
		has := map[string]bool{}
		for i := range h.tenants {
			t := &h.tenants[i]
			level := h.level(t.Name)
			if t.Name == kvtenancy.PlatformTenant() || !within(level) {
				continue
			}
			if out.Everyone || slices.ContainsFunc(level, func(l *v1alpha1.Tenant) bool { return c.holds(l.Spec.Grants, role) }) {
				has[t.Name] = true
				out.Tenants = append(out.Tenants, Named{Name: t.Name, Alias: alias(t)})
			}
		}
		for i := range h.projects {
			p := &h.projects[i]
			tenant := kvtenancy.ProjectTenant(p)
			if !has[tenant] && c.holds(p.Spec.Grants, role) && within(h.level(tenant)) {
				out.Projects = append(out.Projects, Named{Name: h.projectName(p), Alias: h.projectOf(p).Alias})
			}
		}
		byName := func(a, b Named) int { return cmp.Or(cmp.Compare(a.Alias, b.Alias), cmp.Compare(a.Name, b.Name)) }
		slices.SortFunc(out.Tenants, byName)
		slices.SortFunc(out.Projects, byName)
		return out
	}, nil
}
```

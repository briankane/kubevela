# How it works

Part of [KEP-2.9](README.md): what each controller, webhook and server does, in order, and what happens when something goes wrong. The code here is as
built, from kubevela `feat/template-cli-rebased` at 9ca38c5ec unless it names another commit.

- [Publishing](#publishing)
- [Rendering](#rendering)
- [Expanding an Application](#expanding-an-application)
- [Admission](#admission)
- [Reconciling an install](#reconciling-an-install)
- [Deleting a version](#deleting-a-version)
- [Keeping what is pinned](#keeping-what-is-pinned)
- [Saying what has changed](#saying-what-has-changed)
- [Who may install](#who-may-install)
- [Rules that are easy to get wrong](#rules-that-are-easy-to-get-wrong)

## Publishing

```mermaid
sequenceDiagram
    actor P as Platform
    participant CLI as vela template publish
    participant H as API server
    participant C as Publisher (vela-core)
    P->>CLI: a folder, or registry/name
    CLI->>CLI: lint, and run the folder's tests
    CLI->>H: is there a redis-v1.2.0? With other content, stop here
    CLI->>H: write ApplicationTemplate with publishVersion 1.2.0
    H-->>C: watch
    C->>H: is there a redis-v1.2.0?
    alt with other content
        C->>H: Published=False, VersionChanged
    else with the same content
        C->>H: Published=True
    else there is none
        C->>H: read the addons and definitions it requires
        C->>C: render with defaults, and with this hub's definitions
        C->>H: create redis-v1.2.0, its definitions pinned
        C->>H: Published=True, latestRevision
    end
    CLI->>H: poll until the revision or a reason is there, 30s
```

The controller is `application-template-publish`, set up in `cmd/core/app/server.go` when `EnableApplicationTemplates` is on. It wakes for a change to an
`ApplicationTemplate`, and to an `ApplicationTemplateRevision` through its `template.oam.dev/name` label, so a revision that is deleted is noticed.

```go
// pkg/controller/apptemplate/publish.go, 84042a402
// Reconcile implements reconcile.Reconciler.
func (r *Publisher) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	t := &v1alpha1.ApplicationTemplate{}
	if err := r.Client.Get(ctx, req.NamespacedName, t); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	if !t.DeletionTimestamp.IsZero() {
		return reconcile.Result{}, nil
	}
	message, err := r.publish(ctx, t)
	cond := metav1.Condition{Type: apptemplate.ConditionPublished, Status: metav1.ConditionTrue, Reason: ReasonPublished, Message: message, ObservedGeneration: t.Generation}
	var refused refusal
	switch {
	case errors.As(err, &refused):
		cond.Status, cond.Reason, cond.Message = metav1.ConditionFalse, refused.reason, refused.message
	case err != nil:
		return reconcile.Result{}, err
	}
	latest, err := r.latest(ctx, t)
	if err != nil {
		return reconcile.Result{}, err
	}
	next := t.Status.DeepCopy()
	next.LatestRevision = latest
	meta.SetStatusCondition(&next.Conditions, cond)
	if !equality.Semantic.DeepEqual(&t.Status, next) {
		t.Status = *next
		if err := r.Client.Status().Update(ctx, t); err != nil {
			return reconcile.Result{}, client.IgnoreNotFound(err)
		}
	}
	if cond.Reason == ReasonRequires || cond.Reason == ReasonDoesNotFit {
		return reconcile.Result{RequeueAfter: retry}, nil
	}
	return reconcile.Result{}, nil
}

// publish makes the revision of the template's version where there is none, and returns what to say of it.
func (r *Publisher) publish(ctx context.Context, t *v1alpha1.ApplicationTemplate) (string, error) {
	version := strings.TrimPrefix(t.Annotations[v1alpha1.AnnotationTemplateVersion], "v")
	if version == "" {
		return "", refusal{ReasonDraft, "a draft: nothing can install it until " + v1alpha1.AnnotationTemplateVersion + " gives it a version"}
	}
	if _, err := semver.StrictNewVersion(version); err != nil {
		return "", refusal{ReasonBadVersion, version + " is not a semantic version, such as 1.2.0"}
	}
	if t.Namespace != oam.SystemDefinitionNamespace {
		return "", refusal{ReasonUnsupported, "templates are published in " + oam.SystemDefinitionNamespace + " only"}
	}
	said, hash := "version "+version, tenancy.SpecHash(t.Spec)
	name := tenancy.RevisionName(t.Name, version)
	rev := &v1alpha1.ApplicationTemplateRevision{}
	err := r.Client.Get(ctx, client.ObjectKey{Namespace: t.Namespace, Name: name}, rev)
	switch {
	case err == nil && rev.Labels[oam.LabelTemplateName] != t.Name:
		return "", refusal{ReasonChanged, fmt.Sprintf("%s is a revision of template %s", name, rev.Labels[oam.LabelTemplateName])}
	case err == nil && rev.Spec.Hash != hash:
		return "", refusal{ReasonChanged, fmt.Sprintf("version %s is published with other content: a change needs a new version", version)}
	case err == nil:
		return said, nil
	case !kerrors.IsNotFound(err):
		return "", err
	}

	out, err := apptemplate.Render(t.Spec, apptemplate.Install{Name: t.Name})
	// Some of its parameters may have no default, so there is nothing to render until it is installed.
	rendered := err == nil
	if err != nil && !errors.Is(err, apptemplate.ErrParameters) {
		return "", refusal{ReasonInvalid, err.Error()}
	}
	if err := apptemplate.CheckContent(ctx, t.Spec); err != nil {
		return "", refusal{ReasonInvalid, err.Error()}
	}

	ctx = oamutil.SetNamespaceInCtx(ctx, t.Namespace)
	pinned, err := apptemplate.Resolve(ctx, r.Client, t.Spec.Requires)
	var unmet apptemplate.Unmet
	switch {
	case errors.As(err, &unmet):
		return "", refusal{ReasonRequires, unmet.Error()}
	case kerrors.ReasonForError(err) != metav1.StatusReasonUnknown:
		return "", err
	case err != nil:
		return "", refusal{ReasonInvalid, err.Error()}
	}
	if rendered {
		out.Pin(pinned)
		check := r.Check
		if check == nil {
			check = checkComponents
		}
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: t.Namespace, Name: t.Name}, Spec: out.Spec()}
		if err := check(ctx, r.Client, app); err != nil {
			return "", refusal{ReasonDoesNotFit, "with its defaults it does not render on this hub: " + err.Error()}
		}
	} else {
		said += "; not rendered here, as it has parameters that must be set"
	}
	rev = &v1alpha1.ApplicationTemplateRevision{
		ObjectMeta: metav1.ObjectMeta{Namespace: t.Namespace, Name: name, Labels: map[string]string{oam.LabelTemplateName: t.Name}},
		Spec:       v1alpha1.ApplicationTemplateRevisionSpec{Version: version, Hash: hash, Template: t.Spec, Definitions: pinned},
	}
	if err := r.Client.Create(ctx, rev); err != nil {
		if kerrors.IsInvalid(err) {
			return "", refusal{ReasonInvalid, err.Error()}
		}
		return "", err
	}
	return said, nil
}

// checkComponents renders app's components and traits with their definitions, as admission does for an Application.
func checkComponents(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	ctx = validation.WithValidationOnly(ctx)
	p := appfile.NewApplicationParser(cli)
	af, err := p.GenerateAppFile(ctx, app)
	if err != nil {
		return err
	}
	return p.ValidateCUESchematicAppfile(ctx, af)
}

// latest is the revision of the newest release of t, or of its newest prerelease where it has no release.
func (r *Publisher) latest(ctx context.Context, t *v1alpha1.ApplicationTemplate) (string, error) {
	var list v1alpha1.ApplicationTemplateRevisionList
	if err := r.Client.List(ctx, &list, client.InNamespace(t.Namespace), client.MatchingLabels{oam.LabelTemplateName: t.Name}); err != nil {
		return "", err
	}
	var versions []string
	for _, rev := range list.Items {
		versions = append(versions, rev.Spec.Version)
	}
	if newest, _ := registry.Newest(registry.NewestFirst(versions)); newest != "" {
		return tenancy.RevisionName(t.Name, newest), nil
	}
	return "", nil
}

// ofTemplate is the template a revision is of.
var ofTemplate = handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
	name := o.GetLabels()[oam.LabelTemplateName]
	if name == "" {
		return nil
	}
	return []reconcile.Request{{NamespacedName: client.ObjectKey{Namespace: o.GetNamespace(), Name: name}}}
})
```

| If | Then |
|---|---|
| An API call fails | The error is returned and the request retried. Status is left as it was, so a hiccup never reads as a refusal. |
| Something required is missing | `RequirementsNotMet`, and it looks again every 20s, so enabling the addon is enough |
| vela-core restarts between creating the revision and writing status | The next pass finds the revision with the same hash and writes the status |
| The same content is sent under a new version | Only the annotation changes, and an annotation does not change `metadata.generation`. So the controller has no generation predicate, and `observedGeneration` cannot tell a client whether an answer is about the new version. Both clients take a refusal only once it is 2 seconds old. |
| Two versions are published quickly | The template holds only the last. The first may never get a revision: wait for one before sending the next, as the CLI does. |
| A parameter has no default | It cannot be rendered yet. It is published all the same, and says so. |
| A published version is deleted while the template is still at it | It is made again within moments. Delete the template first to be rid of both. |

### What it requires

```go
// pkg/apptemplate/requires.go, 9ca38c5ec
// within reports whether version is in a range that CheckRanges passed. Prereleases are compared as semver orders them:
// 2.1.0-beta.1 is in ">=2.0", and 2.0.0-beta.1 is not.
func within(rng, version string) bool {
	if rng == "" {
		return true
	}
	c, err := semver.NewConstraint(rng)
	if err != nil {
		return false
	}
	v, err := semver.NewVersion(version)
	if err != nil {
		return false
	}
	c.IncludePrerelease = true
	return c.Check(v)
}

// Resolve checks what a template requires against the hub, and pins each definition at the revision it has there. What is
// missing is returned as Unmet, all of it at once. ctx carries the namespace the template lives in.
func Resolve(ctx context.Context, cli client.Client, r v1alpha1.TemplateRequires) ([]v1alpha1.PinnedDefinition, error) {
	if err := CheckRanges(r); err != nil {
		return nil, err
	}
	var unmet Unmet
	// A build with no release version, as in development, is not held to a range.
	if v := velaversion.VelaVersion; velaversion.IsOfficialKubeVelaVersion(v) && !within(r.Vela, v) {
		unmet = append(unmet, fmt.Sprintf("KubeVela %s, and this is %s", r.Vela, v))
	}
	for _, a := range r.Addons {
		app := &v1beta1.Application{}
		err := cli.Get(ctx, types.NamespacedName{Namespace: oam.SystemDefinitionNamespace, Name: "addon-" + a.Name}, app)
		switch version := app.Labels[oam.LabelAddonVersion]; {
		case kerrors.IsNotFound(err):
			unmet = append(unmet, ranged("addon "+a.Name, a.Version)+", which is not enabled")
		case err != nil:
			return nil, err
		case !within(a.Version, version):
			unmet = append(unmet, fmt.Sprintf("addon %s %s, and %s is enabled", a.Name, a.Version, version))
		}
	}
	var pinned []v1alpha1.PinnedDefinition
	for _, d := range r.Definitions {
		p, missing, err := pin(ctx, cli, d)
		switch {
		case err != nil:
			return nil, err
		case missing != "":
			unmet = append(unmet, missing)
		default:
			pinned = append(pinned, p)
		}
	}
	if len(unmet) > 0 {
		return nil, unmet
	}
	return pinned, nil
}

// pin finds d on the hub, or says what is missing. The version is the pinned revision's own, since the definition may have
// changed since its newest revision was made.
func pin(ctx context.Context, cli client.Client, d v1alpha1.RequiredDefinition) (v1alpha1.PinnedDefinition, string, error) {
	what := ranged(string(d.Kind)+" "+d.Name, d.Version)
	out := v1alpha1.PinnedDefinition{Kind: d.Kind, Name: d.Name}
	def, kind, err := definitionOf(d.Kind)
	if err != nil {
		return out, "", err
	}
	resolved, err := appfile.ResolveType(ctx, cli, d.Name, kind)
	if err != nil {
		return out, what + ": " + err.Error(), nil
	}
	if err := oamutil.GetDefinition(ctx, cli, def, resolved.Name); err != nil {
		if kerrors.IsNotFound(err) {
			return out, what + ", which is not on this hub", nil
		}
		return out, "", err
	}
	latest := latestRevision(def)
	if latest == nil {
		return out, what + ", which has no revision yet", nil
	}
	rev := &v1beta1.DefinitionRevision{}
	if err := cli.Get(ctx, types.NamespacedName{Namespace: def.GetNamespace(), Name: latest.Name}, rev); err != nil {
		if kerrors.IsNotFound(err) {
			return out, what + ", whose newest revision is not there yet", nil
		}
		return out, "", err
	}
	out.Version = versionIn(d.Kind, rev)
	switch {
	case d.Version != "" && out.Version == "":
		return out, what + ", and the one here has no version", nil
	case !within(d.Version, out.Version):
		return out, fmt.Sprintf("%s, and %s is here", what, out.Version), nil
	}
	out.Type = d.Name
	// A crate's type names its line, and stays on it.
	if !strings.Contains(d.Name, "/") {
		// The revision's name says how it is pinned: @v1.4.0 for a definition with a version of its own, where @v7 would mean
		// release 7, and @v7 for one without.
		out.Type = resolved.Name + "@" + strings.TrimPrefix(latest.Name, resolved.Name+"-")
	}
	return out, "", nil
}
```

`pin` ends by naming the pinned type from the definition's newest `DefinitionRevision`:

```go
// pkg/apptemplate/requires.go, 5370c3f2c
	// A crate's type names its line, and stays on it.
	if strings.Contains(d.Name, "/") {
		out.RevisionHash = latest.RevisionHash
	} else {
		// The revision's name says how it is pinned: @v1.4.0 for a definition with a version of its own, where @v7 would mean
		// release 7, and @v7 for one without.
		out.Type = resolved.Name + "@" + strings.TrimPrefix(latest.Name, resolved.Name+"-")
	}
	return out, "", nil
```

- An addon's version is the `addons.oam.dev/version` label of the Application `addon-<name>` in `vela-system`.
- `versionIn` reads `spec.version` from the definition held in the DefinitionRevision, whichever kind it is. `latestRevision` reads the definition's
  `status.latestRevision`. `ranged("addon valkey", ">=1.0")` joins the two, and leaves no space where there is no range.
- The kind's Go type and capability come from a small switch over `DefinitionKind` (`definitionOf`), which serves `pin` and `unhidden` alike.

```go
// pkg/apptemplate/requires.go, 9ca38c5ec
// CheckRanges says which version in requires is not a range.
func CheckRanges(r v1alpha1.TemplateRequires) error {
	check := func(what, version string) error {
		if version == "" {
			return nil
		}
		if _, err := semver.NewConstraint(version); err != nil {
			return fmt.Errorf("requires: the version of %s, %q, is not a range such as \">=1.2 <2\"", what, version)
		}
		return nil
	}
	if err := check("vela", r.Vela); err != nil {
		return err
	}
	for _, a := range r.Addons {
		if err := check("addon "+a.Name, a.Version); err != nil {
			return err
		}
	}
	for _, d := range r.Definitions {
		if strings.Contains(d.Name, "@") {
			return fmt.Errorf("requires: %s names a revision, which means something on one hub only: give a version range", d.Name)
		}
		if err := check(string(d.Kind)+" "+d.Name, d.Version); err != nil {
			return err
		}
	}
	return nil
}
```

## Rendering

`Render` is pure: files, an install and a context in, the parts of an Application out. It reads no cluster.

```go
// pkg/apptemplate/render.go, 9ca38c5ec
// Install is what a template is rendered for.
type Install struct {
	Name       string
	Parameters []byte
	Info       tenancyctx.Info
}

// Output is what a template makes: the parts of an Application.
type Output struct {
	Components []common.ApplicationComponent `json:"components"`
	Policies   []v1beta1.AppPolicy           `json:"policies,omitempty"`
	Workflow   *v1beta1.Workflow             `json:"workflow,omitempty"`
	Sources    []v1beta1.ApplicationSource   `json:"sources,omitempty"`
}

// Render renders a template for an install, with the types it writes. A type that requires does not list is refused.
func Render(spec v1alpha1.ApplicationTemplateSpec, in Install) (*Output, error) {
	v, err := compile(spec.Files, in)
	if err != nil {
		return nil, err
	}
	if err := v.LookupPath(cue.ParsePath(parameterField)).Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParameters, details(err))
	}
	out := v.LookupPath(cue.ParsePath(outputField))
	if !out.Exists() {
		return nil, errors.New("the template has no output")
	}
	if err := out.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("output: %s", details(err))
	}
	raw, err := out.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("output: %s", details(err))
	}
	if raw, err = asStored(raw); err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	o := &Output{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(o); err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	return o, o.check(spec.Requires.Definitions)
}

// asStored writes JSON as the API server does, with its keys sorted and its numbers in one form. An Application whose
// properties differ by a byte from its last revision's gets a new one.
func asStored(raw []byte) ([]byte, error) {
	var v any
	if err := utiljson.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return utiljson.Marshal(v)
}

// compile builds the template's CUE with the install's parameters and context.
func compile(files map[string]string, in Install) (cue.Value, error) {
	context, err := json.Marshal(map[string]any{
		"install": map[string]any{"name": in.Name},
		"tenant":  in.Info.Filled().Tenant,
		"project": in.Info.Filled().Project,
	})
	if err != nil {
		return cue.Value{}, err
	}
	inst := build.NewContext().NewInstance("", nil)
	declared := false
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if !isTemplateCUE(name) {
			continue
		}
		f, err := parser.ParseFile(name, files[name], parser.ParseComments)
		if err != nil {
			return cue.Value{}, errors.New(details(err))
		}
		if err := standardImports(f); err != nil {
			return cue.Value{}, err
		}
		found, err := asSchema(f)
		if err != nil {
			return cue.Value{}, err
		}
		declared = declared || found
		// Files are one package whatever each calls it.
		f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool { _, ok := d.(*ast.Package); return ok })
		// Printed and read again, since references were bound to the parameter before it was renamed.
		src, err := format.Node(f)
		if err != nil {
			return cue.Value{}, errors.New(details(err))
		}
		if err := add(inst, name, string(src)); err != nil {
			return cue.Value{}, err
		}
	}
	given := "context: " + string(context) + "\n"
	if !declared {
		given += parameterSchema + ": {}\n"
	}
	given += parameterField + ": " + parameterSchema + "\n"
	if err := add(inst, "-", given); err != nil {
		return cue.Value{}, err
	}
	v := cuecontext.New().BuildInstance(inst)
	if v.Err() != nil {
		return cue.Value{}, errors.New(details(v.Err()))
	}
	if len(bytes.TrimSpace(in.Parameters)) == 0 {
		return v, nil
	}
	var values map[string]any
	if err := json.Unmarshal(in.Parameters, &values); err != nil {
		return cue.Value{}, fmt.Errorf("%w: %w", ErrParameters, err)
	}
	given = string(in.Parameters)
	filled := v.FillPath(cue.ParsePath(parameterField), v.Context().CompileString(given, cue.Filename("parameters")))
	if err := filled.LookupPath(cue.ParsePath(parameterField)).Validate(); err != nil {
		return cue.Value{}, fmt.Errorf("%w: %s", ErrParameters, details(err))
	}
	return filled, nil
}

// add puts src in inst, in the one package its files share a scope through.
func add(inst *build.Instance, name, src string) error {
	f, err := parser.ParseFile(name, "package template\n"+src, parser.ParseComments)
	if err != nil {
		return errors.New(details(err))
	}
	if err := inst.AddSyntax(f); err != nil {
		return errors.New(details(err))
	}
	return nil
}

// asSchema renames the file's parameter to the schema's name, and reports whether it has one.
func asSchema(f *ast.File) (bool, error) {
	found := false
	for _, d := range f.Decls {
		field, ok := d.(*ast.Field)
		if !ok {
			continue
		}
		name, _, err := ast.LabelName(field.Label)
		switch {
		case err != nil:
			continue
		case name == "context" || name == parameterSchema:
			return false, fmt.Errorf("%s: %s is KubeVela's to set", f.Filename, name)
		case name == parameterField:
			field.Label, found = ast.NewIdent(parameterSchema), true
		}
	}
	return found, nil
}

// standardImports refuses anything but CUE's own packages, which compute and reach nothing.
func standardImports(f *ast.File) error {
	for _, spec := range f.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return err
		}
		first, _, _ := strings.Cut(p, "/")
		if strings.Contains(first, ".") || first == "vela" {
			return fmt.Errorf("%s imports %s: a template may import CUE's standard packages only", f.Filename, p)
		}
	}
	return nil
}

// isTemplateCUE is whether a file is part of what is rendered.
func isTemplateCUE(name string) bool {
	return path.Ext(name) == ".cue" && !strings.HasSuffix(name, "_test.cue")
}
```

How a value reaches the template:

```mermaid
flowchart TD
    F["the template's files<br/>parameter: {...}"] -->|"parameter renamed to<br/>#VelaTemplateParameter"| S[a closed schema]
    S -->|"parameter: #VelaTemplateParameter"| V[one CUE package]
    X["context: install, tenant, project"] -->|added as a file| V
    P["spec.parameters"] -->|"FillPath, an undeclared<br/>name is refused"| V
    V -->|output, as JSON| O[Output]
    O -->|check: every type is listed| R[components, policies,<br/>workflow, sources]
```

Messages are CUE's own, through `strings.TrimSpace(cueerrors.Details(err, nil))`, which names the parameter with its path. One about the parameters starts with `the parameters
do not fit the template: ` and is `ErrParameters`, so callers can tell a value that is wrong from a template that is.

What it then refuses, whatever it was given:

```go
// pkg/apptemplate/render.go, 9ca38c5ec
func (o *Output) uses() []typeUse {
	var out []typeUse
	for i := range o.Components {
		c := &o.Components[i]
		out = append(out, typeUse{v1alpha1.DefinitionKindComponent, "component " + c.Name, &c.Type})
		for j := range c.Traits {
			out = append(out, typeUse{v1alpha1.DefinitionKindTrait, "a trait of component " + c.Name, &c.Traits[j].Type})
		}
	}
	for i := range o.Policies {
		out = append(out, typeUse{v1alpha1.DefinitionKindPolicy, "policy " + o.Policies[i].Name, &o.Policies[i].Type})
	}
	if o.Workflow != nil {
		for i := range o.Workflow.Steps {
			s := &o.Workflow.Steps[i]
			out = append(out, typeUse{v1alpha1.DefinitionKindWorkflowStep, "step " + s.Name, &s.Type})
			for j := range s.SubSteps {
				out = append(out, typeUse{v1alpha1.DefinitionKindWorkflowStep, "step " + s.SubSteps[j].Name, &s.SubSteps[j].Type})
			}
		}
	}
	for i := range o.Sources {
		out = append(out, typeUse{v1alpha1.DefinitionKindSource, "source " + o.Sources[i].Name, &o.Sources[i].Type})
	}
	return out
}

func builtin(kind v1alpha1.DefinitionKind, typ string) bool {
	switch kind {
	case v1alpha1.DefinitionKindPolicy:
		return appfile.IsBuiltinPolicyType(typ)
	case v1alpha1.DefinitionKindWorkflowStep:
		return step.IsBuiltinWorkflowStepType(typ)
	}
	return false
}

// check refuses what a template may not make, whatever it was given.
func (o *Output) check(listed []v1alpha1.RequiredDefinition) error {
	if len(o.Components) == 0 {
		return errors.New("output has no components")
	}
	for _, c := range o.Components {
		if c.Type == "addon" || c.Type == "crate" {
			return fmt.Errorf("component %s is of type %s, which extends the Platform: a template lists what it needs in requires", c.Name, c.Type)
		}
	}
	for _, p := range o.Policies {
		switch p.Type {
		case v1alpha1.TopologyPolicyType, v1alpha1.EnvBindingPolicyType:
			return fmt.Errorf("policy %s is of type %s: where an install goes is for whoever installs it", p.Name, p.Type)
		case v1alpha1.OverridePolicyType:
			if err := overrideSetsNoType(p); err != nil {
				return err
			}
		}
	}
	if o.Workflow != nil && o.Workflow.Ref != "" {
		return errors.New("workflow.ref names an object outside the template: write the steps in it")
	}
	known := map[string]bool{}
	for _, d := range listed {
		known[string(d.Kind)+"/"+d.Name] = true
	}
	for _, u := range o.uses() {
		if !known[string(u.kind)+"/"+*u.typ] && !builtin(u.kind, *u.typ) {
			return fmt.Errorf("%s is of type %s, which requires.definitions does not list as a %s", u.at, *u.typ, u.kind)
		}
	}
	return nil
}

// overrideSetsNoType refuses an override policy that names a type, which would be one requires.definitions does not see.
func overrideSetsNoType(p v1beta1.AppPolicy) error {
	if p.Properties == nil {
		return nil
	}
	spec := v1alpha1.OverridePolicySpec{}
	if err := json.Unmarshal(p.Properties.Raw, &spec); err != nil {
		return fmt.Errorf("policy %s: %w", p.Name, err)
	}
	for _, c := range spec.Components {
		if c.Type != "" || len(c.Traits) > 0 {
			return fmt.Errorf("policy %s overrides a type or trait: write it in the template's components", p.Name)
		}
	}
	return nil
}

// Pin sets each type to the one this hub resolved it to when the template was published.
func (o *Output) Pin(pinned []v1alpha1.PinnedDefinition) {
	at := map[string]string{}
	for _, d := range pinned {
		at[string(d.Kind)+"/"+d.Name] = d.Type
	}
	for _, u := range o.uses() {
		if typ := at[string(u.kind)+"/"+*u.typ]; typ != "" {
			*u.typ = typ
		}
	}
}
```

## Expanding an Application

`Expand` is the one way an Application's template becomes its spec, for the controller, admission and the API server's renders. It works on the object in
memory, and the stored Application keeps only what its author wrote.

```go
// pkg/apptemplate/expand.go, 84042a402
// ErrOff is an Application made from a template on a hub where templates are off.
var ErrOff = errors.New("templates are off on this hub: turn on the EnableApplicationTemplates feature gate")

// NotPublished is a template version that is not on the hub.
type NotPublished struct{ Name, Version string }

// Expand sets app's spec, in memory, to what its template makes, with the topology policies app brings. It changes nothing
// of an Application that names no template, and may be called again on one already expanded.
func Expand(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if app.Spec.Template == nil {
		return nil
	}
	if !utilfeature.DefaultFeatureGate.Enabled(features.EnableApplicationTemplates) {
		return ErrOff
	}
	return expand(ctx, cli, app, utilfeature.DefaultFeatureGate.Enabled(features.EnableTenants))
}

// Preview is Expand for a client, which has none of the hub's feature gates to go by.
func Preview(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if app.Spec.Template == nil {
		return nil
	}
	return expand(ctx, cli, app, true)
}

// Running sets app's spec, in memory, to what it runs: what its latest revision records, or what its template makes where
// there is none yet. It changes nothing of an Application that names no template, and what it changes is not for writing back.
func Running(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if app.Spec.Template == nil || len(app.Spec.Components) > 0 {
		return nil
	}
	if app.Status.LatestRevision == nil {
		return Preview(ctx, cli, app)
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
		return err
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return err
	}
	app.Spec = rev.Spec.Application.Spec
	return nil
}

func expand(ctx context.Context, cli client.Client, app *v1beta1.Application, tenants bool) error {
	rev, err := published(ctx, cli, app.Spec.Template)
	if err != nil {
		return err
	}
	info := tenancyctx.From(ctx)
	if !tenancyctx.Recorded(ctx) && tenants {
		m, err := tenancy.Lookup(ctx, cli, app.Namespace)
		if err != nil {
			return err
		}
		info = m.Info()
	}
	in := Install{Name: app.Name, Info: info}
	written := app.Spec.AsWritten()
	if written.Parameters != nil {
		in.Parameters = written.Parameters.Raw
	}
	out, err := Render(rev.Spec.Template, in)
	if err != nil {
		return err
	}
	out.Pin(rev.Spec.Definitions)
	if err := out.unhidden(oamutil.SetNamespaceInCtx(ctx, app.Namespace), cli, app.Namespace, rev.Spec.Definitions); err != nil {
		return err
	}
	taken := map[string]bool{}
	for _, p := range out.Policies {
		taken[p.Name] = true
	}
	for _, p := range written.Policies {
		if taken[p.Name] {
			return fmt.Errorf("policy %s has the name of one in the template: give it another", p.Name)
		}
	}
	spec := out.Spec()
	spec.Template, spec.Parameters = written.Template, written.Parameters
	spec.Policies = append(spec.Policies, written.Policies...)
	app.Spec = spec
	return nil
}

func published(ctx context.Context, cli client.Reader, ref *v1beta1.ApplicationTemplateRef) (*v1alpha1.ApplicationTemplateRevision, error) {
	missing := NotPublished{ref.Name, ref.Version}
	rev := &v1alpha1.ApplicationTemplateRevision{}
	err := cli.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: tenancy.RevisionName(ref.Name, ref.Version)}, rev)
	switch {
	case kerrors.IsNotFound(err):
		return nil, missing
	case err != nil:
		return nil, err
	case rev.Labels[oam.LabelTemplateName] != ref.Name:
		return nil, missing
	}
	return rev, nil
}

// unhidden refuses to render a type for which a namespace nearer the Application has a definition of the same name, which
// would be used in place of the template's.
func (o *Output) unhidden(ctx context.Context, cli client.Client, namespace string, pinned []v1alpha1.PinnedDefinition) error {
	if namespace == oam.SystemDefinitionNamespace {
		return nil
	}
	used := map[string]bool{}
	for _, u := range o.uses() {
		used[string(u.kind)+"/"+*u.typ] = true
	}
	for _, d := range pinned {
		if !used[string(d.Kind)+"/"+d.Type] {
			continue
		}
		def, kind, err := definitionOf(d.Kind)
		if err != nil {
			return err
		}
		resolved, err := appfile.ResolveType(ctx, cli, d.Type, kind)
		if err != nil {
			return err
		}
		name, _, _ := strings.Cut(resolved.Name, "@")
		err = oamutil.GetDefinition(ctx, cli, def, name)
		switch {
		case kerrors.IsNotFound(err):
			return fmt.Errorf("the template uses %s %s, which is no longer on this hub", d.Kind, d.Name)
		case err != nil:
			return err
		case def.GetNamespace() != oam.SystemDefinitionNamespace:
			return fmt.Errorf("namespace %s has a %s definition %s of its own, which hides the one the template uses", def.GetNamespace(), d.Kind, name)
		}
	}
	return nil
}

// Status is what app's status says of the template it runs.
func Status(ctx context.Context, cli client.Reader, app *v1beta1.Application) (*common.AppTemplateStatus, error) {
	ref := app.Spec.Template
	if ref == nil {
		return nil, nil
	}
	version := strings.TrimPrefix(ref.Version, "v")
	st := &common.AppTemplateStatus{Name: ref.Name, Version: version, Revision: tenancy.RevisionName(ref.Name, version)}
	t := &v1alpha1.ApplicationTemplate{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: ref.Name}, t); err != nil {
		return st, client.IgnoreNotFound(err)
	}
	newest := strings.TrimPrefix(t.Status.LatestRevision, ref.Name+"-v")
	if newest != version && newest != "" && tenancy.Newest([]string{version, newest}) == newest {
		st.Available = newest
	}
	return st, nil
}
```

A version that is not there is `no template redis 1.2.0 is published on this hub`. A project under a ceiling is told the same of one it may not use.

```go
// pkg/apptemplate/expand.go, 9ca38c5ec
func (e NotPublished) Error() string {
	return fmt.Sprintf("no template %s %s is published on this hub", e.Name, e.Version)
}
```

With triggers (a21e57cf1), it marks the template's `fromTemplate: true`, puts the project's after them, and refuses a name both use: `trigger nightly has the
name of one in the template: give it another`. `unhidden` skips them, as a trigger reads its definitions from `vela-system` alone. The rest of the change:

```go
// pkg/apptemplate/requires.go, a21e57cf1
// ofTrigger is whether a kind is one that triggers use, found in vela-system by name alone.
func ofTrigger(kind v1alpha1.DefinitionKind) bool {
	return kind == v1alpha1.DefinitionKindTrigger || kind == v1alpha1.DefinitionKindAction
}

// missingOfTrigger says why a trigger here could not use d, or nothing where it could.
func missingOfTrigger(ctx context.Context, cli client.Reader, d v1alpha1.RequiredDefinition) (string, error) {
	what := string(d.Kind) + " " + d.Name
	if !utilfeature.DefaultFeatureGate.Enabled(features.EnableApplicationTriggers) {
		return what + ", and triggers are off on this hub: turn on the EnableApplicationTriggers feature gate", nil
	}
	load := apptrigger.LoadAction
	if d.Kind == v1alpha1.DefinitionKindTrigger {
		if apptrigger.IsBuiltinSource(d.Name) {
			return "", nil
		}
		load = apptrigger.LoadTrigger
	}
	_, err := load(ctx, cli, d.Name)
	switch {
	case err == nil:
		return "", nil
	case kerrors.ReasonForError(err) != metav1.StatusReasonUnknown:
		return "", err
	}
	return what + ": " + err.Error(), nil
}
```

```go
// apis/core.oam.dev/v1beta1/application_template.go, a21e57cf1
// AsWritten is the spec as its author writes it. An Application made from a template is rendered in memory and recorded in
// its revisions with what the template makes; all that is written of it is the template, its parameters, where it goes and the triggers added to it.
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
	for _, t := range in.Triggers {
		if !t.FromTemplate {
			out.Triggers = append(out.Triggers, t)
		}
	}
	return out
}
```

`uses()` adds each trigger's `source.type` as a `trigger` and its `action.type` as an `action`, `builtin()` takes `apptrigger.IsBuiltinSource`, and `pin` gives the plain name as the type. Publishing
builds the triggers without running one, and one whose properties hold an expression is left to the install:

```go
// pkg/controller/apptemplate/publish.go, a21e57cf1
// checkRendered renders app's components and traits with their definitions and builds its triggers, as admission does for
// an Application.
func checkRendered(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	ctx = validation.WithValidationOnly(ctx)
	p := appfile.NewApplicationParser(cli)
	af, err := p.GenerateAppFile(ctx, app)
	if err != nil {
		return err
	}
	if err := p.ValidateCUESchematicAppfile(ctx, af); err != nil {
		return err
	}
	return checkTriggers(ctx, cli, app)
}

// checkTriggers builds app's triggers without running any. One whose properties hold an expression is known only where it
// is installed.
func checkTriggers(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if len(app.Spec.Triggers) == 0 {
		return nil
	}
	kinds, err := apptrigger.KindsIn(ctx, cli, cli.RESTMapper(), app.Namespace)
	if err != nil {
		return err
	}
	// Whether an install sets a publishVersion, which update-revision needs, is for whoever installs it.
	app = app.DeepCopy()
	oam.SetPublishVersion(app, "check")
	unresolved := apptrigger.Resolutions{}
	for _, t := range app.Spec.Triggers {
		if sources.HoldsExpression(t.Source.Properties) {
			unresolved[t.Name] = apptrigger.Resolution{For: t.Source.Properties.Raw, Waiting: "resolved where it is installed"}
		}
	}
	errs := apptrigger.Build(ctx, app, apptrigger.Settings{Kinds: kinds, Sources: apptrigger.DefinitionSources{Client: cli}},
		func(v1beta1.ApplicationTriggerAction) (engine.Action, error) { return engine.ActionFunc(nil), nil }, unresolved).Errors()
	for i, t := range app.Spec.Triggers {
		if e := apptrigger.CheckDefinition(ctx, cli, t.Action, field.NewPath("spec", "triggers").Index(i).Child("action")); e != nil {
			errs = append(errs, e)
		}
	}
	return errs.ToAggregate()
}
```

## Admission

The Application webhook (`pkg/webhook/core.oam.dev/v1beta1/application`) runs this before the rest of its checks, and hands them the expanded copies.

```mermaid
flowchart TD
    A[create or update] --> S{"anything beside the template<br/>that is not its own?"}
    S -->|yes| R1[refused, field by field]
    S -->|no| U{spec changed?}
    U -->|no| E2[expand]
    U -->|yes| G{"may the user and the project<br/>use this template?"}
    G -->|no| R2["refused, before looking for it"]
    G -->|yes| E1[expand]
    E1 -->|fails| R3["refused: spec.template,<br/>or spec.parameters"]
    E1 -->|renders| V[the usual checks,<br/>on the expanded copy]
    E2 -->|fails| OK["admitted: a finalizer or<br/>label can still change"]
    E2 -->|renders| V
```

```go
// pkg/webhook/core.oam.dev/v1beta1/application/template.go, 9ca38c5ec
// templateShape refuses what an Application may not say beside a template.
func templateShape(app *v1beta1.Application) field.ErrorList {
	var errs field.ErrorList
	spec := field.NewPath("spec")
	if app.Spec.Template == nil {
		if app.Spec.Parameters != nil {
			errs = append(errs, field.Forbidden(spec.Child("parameters"), "are for an Application made from a template"))
		}
		return errs
	}
	const theirs = "are the template's, in an Application made from one: put others in another Application"
	if len(app.Spec.Components) > 0 {
		errs = append(errs, field.Forbidden(spec.Child("components"), theirs))
	}
	if len(app.Spec.Sources) > 0 {
		errs = append(errs, field.Forbidden(spec.Child("sources"), theirs))
	}
	if app.Spec.Workflow != nil {
		errs = append(errs, field.Forbidden(spec.Child("workflow"), "is the template's, in an Application made from one"))
	}
	for i, p := range app.Spec.Policies {
		if p.Type != v1alpha1.TopologyPolicyType {
			errs = append(errs, field.Forbidden(spec.Child("policies").Index(i).Child("type"),
				"an Application made from a template says where it goes, with topology policies: the others are the template's"))
		}
	}
	return errs
}

// expandTemplate replaces app, and the stored oldApp of an update, with copies as their template makes them, for the rest
// of validation to judge. Whoever asks and the project must be let use the template before anything is said of it. done is
// set for an update that leaves the spec alone while the template cannot be rendered: a finalizer or a label still changes.
func (h *ValidatingHandler) expandTemplate(ctx context.Context, app, oldApp *v1beta1.Application, req admission.Request) (newer, older *v1beta1.Application, done bool, errs field.ErrorList) {
	newer, older = app, oldApp
	if errs := templateShape(app); len(errs) > 0 {
		return newer, older, false, errs
	}
	unchanged := oldApp != nil && apiequality.Semantic.DeepEqual(app.Spec, oldApp.Spec)
	if app.Spec.Template != nil {
		if !unchanged {
			if errs := h.refuseTemplate(ctx, app, req); len(errs) > 0 {
				return newer, older, false, errs
			}
		}
		newer = app.DeepCopy()
		if err := apptemplate.Expand(ctx, h.Client, newer); err != nil {
			if unchanged {
				klog.InfoS("not validated: its spec is as it was, and its template cannot be rendered", "app", klog.KObj(app), "err", err)
				return app, oldApp, true, nil
			}
			path := templatePath
			if errors.Is(err, apptemplate.ErrParameters) {
				path = field.NewPath("spec", "parameters")
			}
			return newer, older, false, field.ErrorList{field.Invalid(path, app.Spec.Template.Name, err.Error())}
		}
	}
	if oldApp != nil && oldApp.Spec.Template != nil {
		expanded := oldApp.DeepCopy()
		if err := apptemplate.Expand(ctx, h.Client, expanded); err == nil {
			older = expanded
		}
	}
	return newer, older, false, nil
}

// refuseTemplate refuses a template that whoever asks, or the project, may not use, before it is looked for, so a refusal
// says nothing of whether it is there. A project under a ceiling is told only that it is not.
func (h *ValidatingHandler) refuseTemplate(ctx context.Context, app *v1beta1.Application, req admission.Request) field.ErrorList {
	ref := app.Spec.Template
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.ValidateDefinitionPermissions) &&
		(req.Operation == admissionv1.Create || req.Operation == admissionv1.Update) {
		ok, err := auth.UserCan(ctx, h.Client, req.UserInfo, authorizationv1.ResourceAttributes{Verb: "get", Group: v1alpha1.Group,
			Version: v1alpha1.Version, Resource: applicationTemplates, Namespace: oam.SystemDefinitionNamespace, Name: ref.Name})
		if err != nil {
			return field.ErrorList{field.InternalError(templatePath, err)}
		}
		if !ok {
			return field.ErrorList{field.Forbidden(templatePath, fmt.Sprintf("user %q cannot get template %s", req.UserInfo.Username, ref.Name))}
		}
	}
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode != access.ModeEnforce {
		return nil // under audit, ValidateAccess warns of it
	}
	m, err := tenancy.Lookup(ctx, h.Client, app.Namespace)
	if err != nil {
		return field.ErrorList{field.InternalError(templatePath, err)}
	}
	if !m.IsProject() {
		return nil
	}
	refused := h.templateRefusals(ctx, app, m, access.Checker{Decider: access.Logged(access.Local{Reader: h.Client})})
	if len(refused) == 0 {
		return nil
	}
	if r := refused[0]; r.failed || !tenancy.Limited(m.Chain) {
		return field.ErrorList{r.err}
	}
	klog.InfoS("template refused, answered as not published", "app", klog.KObj(app), "reason", refused[0].err.Detail)
	return field.ErrorList{field.Invalid(templatePath, ref.Name, apptemplate.NotPublished{Name: ref.Name, Version: ref.Version}.Error())}
}

// templateRefusals is what access makes of an Application made from a template: its project needs the use of the template,
// and not of the definitions in it, which are used as the template's home.
func (h *ValidatingHandler) templateRefusals(ctx context.Context, app *v1beta1.Application, m tenancy.Membership, checker access.Checker) []accessRefusal {
	name := app.Spec.Template.Name
	msg, err := checker.Use(ctx, m.Subject(), tenancy.ProjectNamespace(m.Project), v1alpha1.Group, applicationTemplates,
		access.QualifiedName(oam.SystemDefinitionNamespace, name))
	if err != nil {
		return []accessRefusal{{err: field.InternalError(templatePath, err), failed: true}}
	}
	if msg == "" {
		return nil
	}
	return []accessRefusal{{err: field.Forbidden(templatePath, fmt.Sprintf("project %s may not use template %s: %s", tenancy.ProjectRef(m.Project), name, msg)),
		kind: "template", uses: name}}
}
```

```go
// apis/core.oam.dev/v1beta1/application_template.go, f1fad7734
// WrittenPath is where the author finds what path, or a message that starts with one, names in this spec as rendered: at its
// own index where they wrote it, and under spec.template where the template makes it.
func (in ApplicationSpec) WrittenPath(path string) string {
	rest, ok := strings.CutPrefix(path, "spec.")
	if in.Template == nil || !ok || strings.HasPrefix(rest, "template") || strings.HasPrefix(rest, "parameters") {
		return path
	}
	if m := listItem.FindStringSubmatch(path); m != nil {
		i, _ := strconv.Atoi(m[2])
		// The template's come first in each list.
		if theirs, shared := in.fromTemplate(m[1]); shared && i >= theirs {
			return fmt.Sprintf("spec.%s[%d]%s", m[1], i-theirs, path[len(m[0]):])
		}
	}
	return "spec.template." + rest
}

// fromTemplate is how many of a list the template makes, and whether the author adds to it.
func (in ApplicationSpec) fromTemplate(list string) (theirs int, shared bool) {
	switch list {
	case "policies":
		return len(in.Policies) - len(in.AsWritten().Policies), true
	case "triggers":
		return len(in.Triggers) - len(in.AsWritten().Triggers), true
	}
	return 0, false
}
```

```go
// pkg/webhook/core.oam.dev/v1beta1/application/quota_installs.go, 84042a402
// installs gives what Applications made from templates run, each rendered once however many quotas count it.
type installs struct {
	cli client.Client
	// revisions reads ApplicationRevisions, of every shard.
	revisions client.Reader
	made      map[string]*v1beta1.Application
}

// of is app as its template makes it. One that cannot be rendered keeps running what it last deployed, so that is what it is.
func (i *installs) of(ctx context.Context, app *v1beta1.Application) (*v1beta1.Application, error) {
	if app.Spec.Template == nil || !countsInstalls() {
		return app, nil
	}
	key := app.Namespace + "/" + app.Name
	if made := i.made[key]; made != nil {
		return made, nil
	}
	made := app.DeepCopy()
	if err := apptemplate.Expand(ctx, i.cli, made); err != nil {
		if kerrors.ReasonForError(err) != "" || ctx.Err() != nil {
			return nil, err
		}
		klog.InfoS("a quota counts what an Application last deployed, as its template cannot be rendered", "app", klog.KObj(app), "err", err)
		if made, err = i.lastDeployed(ctx, app); err != nil {
			return nil, err
		}
	}
	if i.made == nil {
		i.made = map[string]*v1beta1.Application{}
	}
	i.made[key] = made
	return made, nil
}

func (i *installs) lastDeployed(ctx context.Context, app *v1beta1.Application) (*v1beta1.Application, error) {
	last := app.Status.LatestRevision
	if last == nil {
		return app, nil
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := i.revisions.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: last.Name}, rev); err != nil {
		return nil, err
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return nil, err
	}
	return &rev.Spec.Application, nil
}
```

- **Under `accessMode=audit`** the same check only warns, through `ValidateAccess`.
- **`ValidateDefinitionPermissions` on** (chart `authorization.definitionValidationEnabled`, off by default) also asks whether the person can `get` the template in `vela-system`. A
  project's roles do not give that, so with it on they have to be given it some other way.
- **A namespace that no project owns** is not held to grants, as for definitions: whoever may write an Application there may install any template. KEP-2.36 says how to close those.
- **A refusal points at what the author wrote.** The checks see the template's policies and triggers first, so a project's own would be counted after them. `WrittenPath` puts each back at its own index, and what
  the template makes under `spec.template`, such as `spec.template.components[0]`. A trigger's message in `status` goes through it too.
- **`fromTemplate` in a spec** is refused at `spec.triggers[n].fromTemplate`: `is KubeVela's to set`.
- **The definitions inside are not checked against the project or the user.** `ValidateDefinitionPermissions` and the project's `use` of definitions are
  skipped for an Application with a template: they are used on the template's behalf.
- **A definition's quota counts what a template makes.** An install's components are not in its spec, so it is expanded to be counted. Where its version cannot be rendered, what its last revision deployed is
  counted. The usage index keeps every install under the one key `template`, so only those are read as well.
- **What it applies is still the project's.** The namespaces, clusters and cluster-scoped kinds an install may reach are those of any Application there.

## Reconciling an install

```mermaid
sequenceDiagram
    participant A as Application
    participant C as Application controller
    participant H as Hub
    A->>C: change, or resync
    C->>C: finalizers, and deletion (needs no template)
    C->>H: mark it for older controllers, before anything is deployed
    C->>C: Expand, in memory
    alt cannot be rendered
        C->>H: event, TemplateReady=False, phase rendering
        Note over C,H: nothing else runs, so what is deployed stays
    else rendered
        C->>H: ApplicationRevision, holding what the template made
        C->>H: workflow, dispatch, health and GC, as for any Application
        C->>H: status.template, TemplateReady=True
    end
```

In `application_controller.go`, straight after `handleFinalizers`. The checks for retired definitions and for the depth of its CUE come next, and have to see what the template made:

```go
// pkg/controller/core.oam.dev/v1beta1/application/application_controller.go, 9ca38c5ec
	if err := r.holdFromOlderControllers(ctx, app); err != nil {
		return r.endWithNegativeCondition(logCtx, app, condition.ReconcileError(err), common.ApplicationStarting)
	}
	// What a template makes stands in for the spec from here on, in memory. Where it cannot be rendered nothing below runs,
	// so what the Application deployed keeps running.
	if err := apptemplate.Expand(ctx, r.Client, app); err != nil {
		r.Recorder.Event(app, event.Warning(velatypes.ReasonFailedParse, err))
		return r.endWithNegativeCondition(logCtx, app, condition.ErrorCondition(templateCondition, err), common.ApplicationRendering)
```

After the appfile is generated, since under a `publishVersion` the spec that runs is its revision's:

```go
// pkg/controller/core.oam.dev/v1beta1/application/application_controller.go, 9ca38c5ec
	// Read from the spec that runs, which under a publishVersion pin is its revision's.
	if app.Status.Template, err = apptemplate.Status(ctx, r.Client, app); err != nil {
		return r.endWithNegativeCondition(logCtx, app, condition.ReconcileError(err), common.ApplicationRendering)
	}
	if app.Spec.Template != nil {
		app.Status.SetConditions(condition.ReadyCondition(templateCondition))
```

```go
// pkg/controller/core.oam.dev/v1beta1/application/template.go, 9ca38c5ec
// keepingRendered runs a write of app's status, whose answer is the Application as stored, and leaves app with what its
// template made.
func keepingRendered(app *v1beta1.Application, write func() error) error {
	if app.Spec.Template == nil {
		return write()
	}
	rendered := *app.Spec.DeepCopy()
	defer func() { app.Spec = rendered }()
	return write()
}

// holdFromOlderControllers marks an Application made from a template, before any of it is deployed, so that a vela-core from
// before templates does not reconcile it after a downgrade. The mark goes once the Application leaves its template. A
// requirement someone else set is left as it is.
func (r *Reconciler) holdFromOlderControllers(ctx context.Context, app *v1beta1.Application) error {
	want := ""
	if app.Spec.Template != nil {
		want = oam.ControllerRequirementTemplates
	}
	if has := oam.GetControllerRequirement(app); has == want || has != "" && has != oam.ControllerRequirementTemplates {
		return nil
	}
	marked := app.DeepCopy()
	oam.SetControllerRequirement(marked, want)
	if err := r.Client.Patch(ctx, marked, client.MergeFrom(app)); err != nil {
		return errors.Wrap(err, "failed to mark the Application as made from a template")
	}
	oam.SetControllerRequirement(app, want)
	app.ResourceVersion = marked.ResourceVersion
	return nil
}
```

`keepingRendered` wraps every status write from here on: the whole of `writeStatusByMethod`, its retries on a conflict included, since one reloads the Application, and the two
`Status().Update` calls in `checkWorkflowRestart` (`workflow.go`), which clear a scheduled restart that is due or replaced. The write in `handleWorkflowRestartAnnotation` comes before `Expand`, so needs nothing. The API server answers one with the object as stored, and the client decodes that over `app`, which would lose
what the template made half way through a reconcile.

A status write is a merge patch, and a merge patch cannot remove a field. So a write that changes `status.template` is an update, or `available` outlives the
upgrade that dealt with it:

```go
// pkg/controller/core.oam.dev/v1beta1/application/application_controller.go, 9ca38c5ec
		if oldApp.Status.Template != nil && !equality.Semantic.DeepEqual(oldApp.Status.Template, app.Status.Template) {
			method = update // a merge patch would leave what the template's status no longer has
```

**Rollback.** `vela workflow rollback` and the controller's own write the revision's spec back with `AsWritten()`, so the Application holds the template,
parameters and topology policies of that revision and not what they rendered to.

**An older vela-core.** One from before templates reads such an Application as having no components, and at its next change deletes what runs. Every
release already leaves alone an Application whose `app.oam.dev/controller-version-require` is not its own version. So the value is `application-templates`,
which is nobody's version, and a controller that knows templates reads it as no requirement (`matchControllerRequirement`). It is not passed on to what the
Application deploys (`newAppFile`), or an Application it deploys would carry it too.

**Triggers** (a21e57cf1). The trigger engine reads the stored spec at the start of a reconcile, and again to write status. Both now expand it first, or either
would drop the template's triggers:

```go
// pkg/controller/core.oam.dev/v1beta1/application/triggers.go, a21e57cf1
// syncWritten is sync for app as it is stored, and returns the `triggers`
// scope of its renders, nil where it has none. A template that cannot be
// rendered leaves what runs running; the reconcile goes on to say why.
func (t *appTriggers) syncWritten(ctx context.Context, app *v1beta1.Application) map[string]interface{} {
	made, err := t.expanded(ctx, app)
	if err != nil {
		klog.V(2).Infof("the triggers of Application %s/%s stay as they are, as its template cannot be rendered: %v", app.Namespace, app.Name, err)
		return nil
	}
	t.sync(made)
	app.Status.Triggers = made.Status.Triggers
	if len(made.Spec.Triggers) == 0 {
		return nil
	}
	return apptrigger.Scope(made)
}

// expanded is app with the triggers its template makes: app itself where it
// is made from none.
func (t *appTriggers) expanded(ctx context.Context, app *v1beta1.Application) (*v1beta1.Application, error) {
	if app.Spec.Template == nil {
		return app, nil
	}
	made := app.DeepCopy()
	return made, apptemplate.Expand(ctx, t.cli, made)
}
```

## Deleting a version

A webhook refuses to delete an `ApplicationTemplateRevision` that an Application names.

```go
// pkg/webhook/core.oam.dev/v1alpha1/applicationtemplaterevision/validating_handler.go, 9ca38c5ec
// RegisterValidatingHandler serves Path. A sharded cache holds only its own shard's Applications, so under sharding they
// are read live.
func RegisterValidatingHandler(mgr manager.Manager) {
	var reader client.Reader = mgr.GetClient()
	if sharding.EnableSharding {
		reader = mgr.GetAPIReader()
	}
	mgr.GetWebhookServer().Register(Path, &webhook.Admission{Handler: &Validator{Reader: reader}})
}

// Handle implements admission.Handler.
func (v *Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Delete || req.Namespace != oam.SystemDefinitionNamespace {
		return admission.Allowed("")
	}
	apps := &v1beta1.ApplicationList{}
	if err := v.Reader.List(ctx, apps, client.UnsafeDisableDeepCopy); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	var users []string
	for i := range apps.Items {
		app := &apps.Items[i]
		// One being deleted is not rendered again.
		if ref := app.Spec.Template; ref != nil && app.DeletionTimestamp.IsZero() && tenancy.RevisionName(ref.Name, ref.Version) == req.Name {
			users = append(users, app.Namespace+"/"+app.Name)
		}
	}
	if len(users) == 0 {
		return admission.Allowed("")
	}
	slices.Sort(users)
	said := strings.Join(users[:min(named, len(users))], ", ")
	if more := len(users) - named; more > 0 {
		said += fmt.Sprintf(" and %d more", more)
	}
	return admission.Denied(fmt.Sprintf("%s is in use by %s: move them to another version first", req.Name, said))
}
```

`named` is 3: it says `cache-v1.1.0 is in use by payments-api/sessions, ... and N more: move them to another version first`.

A race is left open: an install admitted while a delete is in flight can name a version that then goes. It shows `TemplateReady=False`, and publishing the same
content again puts it right, as the hash is the same. A version that only a rollback would need is not protected.

## Keeping what is pinned

Cleaning up old definition revisions keeps those any published version pins, installed or not, since any published version can be installed.

```go
// pkg/controller/core.oam.dev/v1beta1/core/revison.go, 9ca38c5ec
// pinnedRevisions returns the names of revs that an Application or a published template pins.
func pinnedRevisions(ctx context.Context, cli client.Client, kind common.DefinitionType, def metav1.Object, revs []v1beta1.DefinitionRevision) (map[string]bool, error) {
	pinned, err := pinnedByApplications(ctx, cli, kind, def, revs)
	if err != nil || def.GetNamespace() != oam.SystemDefinitionNamespace || !utilfeature.DefaultFeatureGate.Enabled(features.EnableApplicationTemplates) {
		return pinned, err
	}
	// Any published version can be installed, so what it pins is kept whether or not one is.
	published := &v1alpha1.ApplicationTemplateRevisionList{}
	if err := cli.List(ctx, published, client.InNamespace(oam.SystemDefinitionNamespace), client.UnsafeDisableDeepCopy); err != nil {
		return nil, err
	}
	types := map[string]bool{}
	for _, t := range published.Items {
		for _, d := range t.Spec.Definitions {
			if strings.EqualFold(string(d.Kind), string(kind)) {
				types[d.Type] = true
			}
		}
	}
	for _, rev := range revs {
		if version, ok := strings.CutPrefix(rev.Name, def.GetName()+"-v"); ok && types[def.GetName()+"@v"+version] {
			pinned[rev.Name] = true
		}
	}
	return pinned, nil
}
```

## Saying what has changed

A type from a crate is not pinned, so what it is now can differ from what the template was published with ([when that reaches an install](README.md#what-is-not-pinned)).
`Changed` compares the hash each published version recorded with the hub's. Nothing is stored or watched: whoever shows a template asks.

```go
// pkg/apptemplate/changed.go, 5370c3f2c
// ChangedDefinition is a definition that is not what it was when a template using it was published.
type ChangedDefinition struct {
	Kind v1alpha1.DefinitionKind `json:"kind"`
	// Name is the type as the template writes it.
	Name string `json:"name"`
	// From and To are its own versions, where it has them and they differ.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Gone is that the hub has it no more.
	Gone bool `json:"gone,omitempty"`
}

// Changed says which of a published version's definitions have changed on the hub since. One held at a revision does not
// change for an install, so it is left out, and so is one published before its hash was recorded.
func Changed(ctx context.Context, cli client.Client, pinned []v1alpha1.PinnedDefinition) ([]ChangedDefinition, error) {
	ctx = oamutil.SetNamespaceInCtx(ctx, oam.SystemDefinitionNamespace)
	var changed []ChangedDefinition
	for _, was := range pinned {
		if was.RevisionHash == "" || was.Type != was.Name {
			continue
		}
		now, missing, err := pin(ctx, cli, v1alpha1.RequiredDefinition{Kind: was.Kind, Name: was.Name})
		c := ChangedDefinition{Kind: was.Kind, Name: was.Name}
		switch {
		case err != nil:
			return nil, err
		case missing != "":
			// One that is there and has no revision yet is being applied.
			if c.Gone, err = gone(ctx, cli, was); err != nil {
				return nil, err
			}
			if !c.Gone {
				continue
			}
		case now.RevisionHash == was.RevisionHash:
			continue
		case now.Version != was.Version:
			c.From, c.To = was.Version, now.Version
		}
		changed = append(changed, c)
	}
	return changed, nil
}

func gone(ctx context.Context, cli client.Client, was v1alpha1.PinnedDefinition) (bool, error) {
	def, kind, err := definitionOf(was.Kind)
	if err != nil {
		return false, err
	}
	resolved, err := appfile.ResolveType(ctx, cli, was.Name, kind)
	if err != nil {
		return true, nil //nolint:nilerr // what is there now is not what the type names
	}
	err = oamutil.GetDefinition(ctx, cli, def, resolved.Name)
	return kerrors.IsNotFound(err), client.IgnoreNotFound(err)
}
```

- It compares hashes and not `spec.version`, as the definitions in the catalog's addons have none. `From` and `To` are filled in where there is one.
- A definition put back to what it was has a new revision with the old hash, so it is no longer changed.
- It reads as whoever asks. The CLI says nothing to somebody who may not read definitions, and VelaUX reads with its own account.

## Who may install

The Tenant controller (KEP-2.37) generates the roles that a Tenant or project is granted:

| Role | Gives `use` on |
|---|---|
| `vela:templates:all` | every template, those to come included |
| `vela:templates:vela-system.redis` | that one, at every version |
| `vela:templates:category:database` | those of the category, by the label `access.oam.dev/template-category`, which is the category of the template's newest release |

```go
// pkg/access/roles/templates.go, 76cf7b853
func (b *builder) templates() {
	use := []string{access.VerbUse}
	b.add(RoleTemplatesAll, []rbacv1.PolicyRule{rule(use, GroupCore, "applicationtemplates")}, nil)
	for _, t := range b.in.ApplicationTemplates {
		lbls := map[string]string{}
		// As for definitions, only the hub catalog joins a category.
		if c := LabelValue(t.Category); c != "" && t.Namespace == b.in.SystemNamespace && b.in.Config.Levels.Categories {
			lbls[LabelTemplateCategory] = c
			b.aggregate(TemplateCategoryRole(c), metav1.LabelSelector{MatchLabels: map[string]string{LabelTemplateCategory: c}})
		}
		r := b.add(TemplateRole(t.Namespace, t.Name), []rbacv1.PolicyRule{rule(use, GroupCore, "applicationtemplates", access.QualifiedName(t.Namespace, t.Name))}, lbls)
		r.Annotations = map[string]string{AnnotationName: t.Namespace + "/" + t.Name}
	}
}
```

The roles are generated from the `ApplicationTemplate`s and their revisions, so vela-access watches both. One with no published version has a role and no category (4f9489c88):

```go
// pkg/controller/access/generator.go, 4f9489c88
// applicationTemplates are the templates, each in the category of its newest release, or of its newest prerelease where
// it has no release. An edit that is not published moves nobody's grant, and a template with no version has no category.
func (g *Generator) applicationTemplates(ctx context.Context) ([]roles.ApplicationTemplate, error) {
	templates, revs := &v1alpha1.ApplicationTemplateList{}, &v1alpha1.ApplicationTemplateRevisionList{}
	if err := g.Client.List(ctx, templates); err != nil {
		return nil, err
	}
	if err := g.Client.List(ctx, revs, client.UnsafeDisableDeepCopy); err != nil {
		return nil, err
	}
	categories := map[types.NamespacedName]map[string]string{}
	for i := range revs.Items {
		rev := &revs.Items[i]
		of := types.NamespacedName{Namespace: rev.Namespace, Name: rev.Labels[oam.LabelTemplateName]}
		if categories[of] == nil {
			categories[of] = map[string]string{}
		}
		categories[of][rev.Spec.Version] = rev.Spec.Template.Category
	}
	out := make([]roles.ApplicationTemplate, 0, len(templates.Items))
	for i := range templates.Items {
		t := client.ObjectKeyFromObject(&templates.Items[i])
		newest, _ := registry.Newest(registry.NewestFirst(slices.Collect(maps.Keys(categories[t]))))
		out = append(out, roles.ApplicationTemplate{Namespace: t.Namespace, Name: t.Name, Category: categories[t][newest]})
	}
	return out, nil
}
```

**Under a ceiling, a grant is worth what the two share.** A Tenant with a `ceiling` needs the template in both: `ceiling: [vela:templates:category:database, ...]` and
`grants: [vela:templates:category:database]`. With it in the grants alone, nothing is listed and an install is refused as a template that is not there.

The view uses the same decision, so what is listed is what can be installed:

```go
// pkg/apiserver/views/templates.go, 9ca38c5ec
func (v *Views) templates(ctx context.Context, ns string, which labels.Requirement) (map[string]*publishedTemplate, error) {
	s, err := v.scope(ctx, ns)
	if err != nil || s.nothing {
		return nil, err
	}
	var revs v1alpha1.ApplicationTemplateRevisionList
	if err := v.Client.List(hub(ctx), &revs, client.InNamespace(oam.SystemDefinitionNamespace),
		client.MatchingLabelsSelector{Selector: labels.NewSelector().Add(which)}); err != nil {
		if meta.IsNoMatchError(err) {
			return nil, nil
		}
		return nil, err
	}
	out, refused := map[string]*publishedTemplate{}, map[string]bool{}
	for i := range revs.Items {
		rev := &revs.Items[i]
		name := rev.Labels[oam.LabelTemplateName]
		if refused[name] {
			continue
		}
		if out[name] == nil {
			ok, why, err := v.may(ctx, s, v1alpha1.Group, "applicationtemplates", access.QualifiedName(oam.SystemDefinitionNamespace, name))
			if err != nil {
				return nil, err
			}
			if !ok {
				refused[name] = true
				continue
			}
			out[name] = &publishedTemplate{name: name, granted: why, revisions: map[string]*v1alpha1.ApplicationTemplateRevision{}}
		}
		out[name].revisions[rev.Spec.Version] = rev
	}
	for name, t := range out {
		if t.versions = registry.NewestFirst(slices.Collect(maps.Keys(t.revisions))); len(t.versions) == 0 {
			delete(out, name)
		}
	}
	return out, nil
}
```

With Tenants off there are no grants. Whoever may write an Application in a namespace may install any template.

## Rules that are easy to get wrong

Each of these was a bug, or an obvious approach that fails.

| Rule | Why |
|---|---|
| **Render JSON as the API server stores it**: keys sorted, `1.0` as `1` | ApplicationRevisions are compared by their bytes. A template whose keys were not in order made a revision and ran its workflow again every second. |
| **Leave unset fields out of the spec's hash** (`HashInclude`) | Two new fields otherwise change the hash of every Application on the hub, and each gets a revision and a deploy at the upgrade. When triggers and templates meet, `HashInclude` needs a `Triggers` case too, `len(in.Triggers) > 0`: the two branches each have one half, and Git merges them without a conflict. |
| **`components` is `omitzero`, not `omitempty`** | An explicit `[]` is dropped otherwise, and a CRD from before templates requires the field: a workflow-only Application is refused. |
| **Pin by the DefinitionRevision's name** | A definition with a `spec.version` is pinned `@v1.4.0`. `@v2` means its release 2 there, not its second revision. |
| **Read a pin such as `@v3` in an install as revision 3** | The definition can take a `spec.version` after the template is published, and `@v3` would then look for a release 3 that is not there. `WithRevisionPins` says so for an install alone, and not for what a definition itself `extends`. |
| **Never edit the stored spec** | The controller renders in memory. Writing it back would show drift to a GitOps tool, and freeze the install at today's rendering. |
| **Check access before looking the template up** | Otherwise "may not use" and "not published" tell a project which names exist. |
| **A project under a ceiling is told "not published"** | A ceiling hides what is outside it, so its refusal may not confirm the template is there. |
| **Let an unchanged spec through admission when the template cannot be rendered** | Otherwise a lost version blocks finalizers, and the Application can never be deleted. |
| **Finalizers run before expanding** | Deleting an install must work when its template is gone or the gate is off. |
| **Refuse a nearer definition of the same name** | A definition in the Application's own namespace wins over `vela-system`'s, so a project could swap what a template uses for its own and have it run unchecked. |
| **`metadata` is not in `output`** | A template that set `publishVersion` or an owner's annotation would change who runs the Application. |
| **Rename `parameter`, then print the file and read it again** | CUE's parser has already bound references to the old name, so renaming the label alone leaves them unresolved. |
| **The parameter schema is a definition (`#`)** | An open struct takes a misspelt name without a word. |
| **An upgrade retries on a conflict** | The controller writes to a new Application several times in its first seconds. |
| **Hold the whole revision `spec` in one CEL rule** | A rule on some fields left `files` open to a patch. |
| **A webhook, not a finalizer, protects a version in use** | A delete that has been asked for cannot be taken back, and a downgrade would strand the revision. |

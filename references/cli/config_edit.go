/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	paramschema "github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// configForm asks for the properties of a Config, as the person or in a role they assume.
type configForm struct {
	*ui.UI

	cmd    *cobra.Command
	args   []string
	f      velacmd.Factory
	who    *acting
	values params.Flags
	ns     string

	// asked is what a form was answered with, and asks its fields.
	asked map[string]any
	asks  uischema.UISchema
	// picked is set where part of the command was asked for.
	picked bool
}

func (r *configForm) again() []ui.Arg {
	return append(given(r.cmd, r.args), setArgs("", r.asks, r.asked)...)
}

func (r *configForm) sayAgain(flags ...ui.Arg) {
	if !r.picked && r.who.in == "" {
		return
	}
	args := r.again()
	if r.who.in != "" {
		args = append(args, r.who.roleFlags(r.who.in)...)
	}
	r.Repeat(r.cmd.CommandPath(), append(args, flags...)...)
}

func (r *configForm) typed() bool { return len(r.values.Sets)+len(r.values.Files) > 0 }

// may has what is left be done as whoever may do needs.
func (r *configForm) may(needs ...assume.Need) error {
	if r.who.in != "" {
		return nil
	}
	f, _, err := r.who.as(r.cmd, r.args, r.UI, r.f, common.Args{Schema: common.Scheme}, needs...)
	if err == nil {
		r.f = f
	}
	return err
}

// template is the Config template ref names. Whoever may not read it is told its properties alone.
func (r *configForm) template(ctx context.Context, ref config.NamespacedName) (*config.Template, error) {
	t, err := config.NewConfigFactory(r.f.Client()).LoadTemplate(ctx, ref.Name, ref.Namespace)
	if apierrors.IsForbidden(err) {
		t, err = usableTemplate(ctx, r.f, r.ns, ref.Namespace, ref.Name, err)
	}
	if errors.Is(err, config.ErrTemplateNotFound) {
		return nil, fmt.Errorf("there is no config template %s in %s", ref.Name, ref.Namespace)
	}
	return t, err
}

// form is what t asks for, drawn as VelaUX draws it.
func (r *configForm) form(ctx context.Context, t *config.Template) uischema.UISchema {
	if t == nil {
		return nil
	}
	var out uischema.UISchema
	if t.Template != "" {
		if of, err := paramschema.GenerateParameterSchemasAt(ctx, string(t.Template), "template"); err == nil {
			out = of.UI
		}
	}
	if out == nil {
		out = form.FromOpenAPI(t.Schema)
	}
	if t.Template != "" { // whoever may not read the template may not read this beside it
		out = form.ApplyCustom(ctx, r.f.Client(), t.Namespace, "config", t.Name, out)
	}
	maskPasswords(out)
	return out
}

// fill gives was with what --set, --values or the form changes.
func (r *configForm) fill(ctx context.Context, f params.Form) (map[string]any, error) {
	given, err := r.values.Read(f.Schema, r.In)
	if err != nil {
		return nil, err
	}
	was := f.Stored
	out := over(orEmpty(was), given)
	if len(f.Schema) > 0 {
		c, err := factoryArgs(r.f)
		if err != nil {
			return nil, err
		}
		f.Choices = formChoices(c, r.f.Client(), r.ns)
		if out, err = f.Fill(ctx, r.UI, given); err != nil {
			return nil, err
		}
	}
	out, _ = withoutNulls(out).(map[string]any)
	r.asks, r.asked = f.Schema, answered(was, given, out)
	if f.Hidden {
		// None of them is in the line that says how to do it again.
		r.asks = make(uischema.UISchema, len(f.Schema))
		for i, p := range f.Schema {
			secret := *p
			secret.UIType = "Password"
			r.asks[i] = &secret
		}
	}
	r.picked = r.picked || len(r.asked) > 0
	return out, nil
}

func orEmpty(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

// guided says whether `config create` asks for what is missing, or takes --set and --values, rather than reading the
// properties as name=value or from --file.
func (r *configForm) guided(o *CreateConfigCommandOptions) (bool, error) {
	old := o.File != "" || len(r.args) > 1
	if old && r.typed() {
		return false, ui.Usagef("give the properties with --set and --values, or as name=value or with --file, not both")
	}
	if len(r.args) == 0 && !r.Interactive() || len(r.args) > 0 && r.args[0] == "" {
		return false, ui.Usagef("say what to call the config: %s <name>", r.cmd.CommandPath())
	}
	return r.typed() || r.Interactive() && !old, nil
}

// create fills in o for a new Config.
func (r *configForm) create(ctx context.Context, o *CreateConfigCommandOptions) error {
	if len(r.args) > 0 {
		o.Name = r.args[0]
	}
	if o.Template == "" && !r.Interactive() {
		return ui.Usagef("--set and --values are for the properties of a template: name it with --template")
	}
	if !o.DryRun {
		needs := []assume.Need{on("get", configs, r.ns, o.Name), on("create", configs, r.ns, "")}
		if len(o.Targets) > 0 {
			dist, err := distributing(ctx, r.f.Client(), r.ns, o.Name)
			if err != nil {
				return err
			}
			needs = append(dist, needs...)
		}
		if err := r.may(needs...); err != nil {
			return err
		}
	}
	if o.Template == "" {
		if err := r.pickTemplate(ctx); err != nil {
			return err
		}
	}
	if o.Name == "" {
		answers, err := r.Fill(ctx, []ui.Field{{Name: "name", Title: "Name", Kind: ui.KindString, Required: true, Check: func(v any) error { return r.isNew(ctx, fmt.Sprint(v)) }}}, map[string]any{})
		if err != nil {
			return err
		}
		o.Name = fmt.Sprint(answers["name"])
		r.args, r.picked = []string{o.Name}, true
	}
	if !o.DryRun {
		if err := r.isNew(ctx, o.Name); err != nil {
			return err
		}
	}
	t, err := r.template(ctx, config.ParseTemplateRef(o.Template))
	if err != nil {
		return err
	}
	if o.Properties, err = r.fill(ctx, params.Form{Schema: r.form(ctx, t), Mode: form.ModeNew}); err != nil {
		return err
	}
	if !r.picked || o.DryRun {
		return nil
	}
	return r.Confirm(ctx, fmt.Sprintf("Create config %s in %s?", o.Name, r.ns), "")
}

func (r *configForm) isNew(ctx context.Context, name string) error {
	if problems := validation.IsDNS1123Subdomain(name); len(problems) > 0 {
		return ui.Usagef("%q cannot be the name of a config: %s", name, problems[0])
	}
	there, err := config.ConfigCRExists(ctx, r.f.Client(), r.ns, name)
	if there {
		return fmt.Errorf("there is a config %s in %s already: vela config edit %s -n %s changes it", name, r.ns, name, r.ns)
	}
	return notPermitted(err)
}

func (r *configForm) pickTemplate(ctx context.Context) error {
	var rows []templateRow
	for _, ns := range slices.Compact([]string{r.ns, types.DefaultKubeVelaNS}) {
		found, err := listTemplateRows(ctx, r.f.Client(), ns, "")
		if apierrors.IsForbidden(err) {
			rows, err = usableTemplateRows(ctx, r.f, r.ns, "", err)
			if err != nil {
				return err
			}
			break
		}
		if err != nil {
			return err
		}
		rows = append(rows, found...)
	}
	of := make([]ui.Option, len(rows))
	for i, t := range rows {
		of[i] = ui.Option{Value: t.namespace + "/" + t.name, Label: t.name, Note: t.alias}
		if slices.ContainsFunc(rows, func(other templateRow) bool { return other.name == t.name && other.namespace != t.namespace }) {
			of[i].Label = of[i].Value
		}
	}
	picked, err := r.Pick(ctx, "template", "", of)
	if err != nil {
		return err
	}
	r.picked = true
	return r.cmd.Flags().Set("template", picked)
}

// NewEditConfigCommand changes a Config.
func NewEditConfigCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var alias, description string
	who := &acting{ends: true}
	r := &configForm{who: who}
	cmd := &cobra.Command{Use: "edit [name]", Short: "Change a config.",
		Long: "Change a config: its properties, alias or description. In a terminal, with nothing given, it opens the form of the config's " +
			"template. Where the template is sensitive the values are never shown.",
		Example:     "vela config edit registry\nvela config edit registry --set registry=ghcr.io --yes",
		Annotations: map[string]string{types.TagCommandType: types.TypeCD},
		Args:        usageArgs(cobra.MaximumNArgs(1)),
	}
	r.values.AddTo(cmd.Flags())
	who.addFlags(cmd)
	cmd.Flags().StringVarP(&r.ns, "namespace", "n", types.DefaultKubeVelaNS, "specify the namespace of the config")
	cmd.Flags().StringVar(&alias, "alias", "", "the alias to give it, or empty for none")
	cmd.Flags().StringVar(&description, "description", "", "the description to give it, or empty for none")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r.UI, r.cmd, r.args, r.f = NewUI(streams), cmd, slices.Clone(args), f
		who.repeat = r.again
		about := cmd.Flags().Changed("alias") || cmd.Flags().Changed("description")
		switch {
		case (len(args) == 0 && !r.Interactive()) || slices.Contains(args, ""):
			return ui.Usagef("say which config: %s <name>", cmd.CommandPath())
		case !about && !r.typed() && !r.Interactive():
			return ui.Usagef("say what to change, with --set, --values, --alias or --description")
		}
		return r.edit(contextOf(cmd), func(spec *configv1alpha1.ConfigSpec) {
			if cmd.Flags().Changed("alias") {
				spec.Alias = alias
			}
			if cmd.Flags().Changed("description") {
				spec.Description = description
			}
		}, r.typed() || !about)
	}
	return cmd
}

// heldProperties are the properties a Config has.
type heldProperties struct {
	values map[string]any
	// secret holds them, where they are not in the Config itself.
	secret *corev1.Secret
	key    string
	// unread says why they are not known, so all of them have to be given again.
	unread string
}

// edit has about change what a Config says of itself, and where properties is set, asks for those.
func (r *configForm) edit(ctx context.Context, about func(*configv1alpha1.ConfigSpec), properties bool) error {
	if len(r.args) == 0 {
		name, err := r.pickConfig(ctx)
		if err != nil {
			return err
		}
		r.args, r.picked = []string{name}, true
	}
	name := r.args[0]
	if err := r.may(on("get", configs, r.ns, name), on("update", configs, r.ns, name)); err != nil {
		return err
	}
	cfg := &configv1alpha1.Config{}
	err := r.f.Client().Get(ctx, client.ObjectKey{Namespace: r.ns, Name: name}, cfg)
	if config.IsCRDTypeMissing(err) {
		return errConfigCreateCRDMissing
	}
	if apierrors.IsNotFound(err) {
		return r.noConfig(ctx, name)
	}
	if err != nil {
		return notPermitted(err)
	}
	if app := cfg.Labels[oam.LabelAppName]; app != "" {
		r.Notef("Application %s made this config, and puts back what it says when it next deploys.", app)
	}
	next := cfg.DeepCopy()
	about(&next.Spec)
	if !properties {
		return r.save(ctx, cfg, next, nil, nil, nil)
	}
	var t *config.Template
	if ref := cfg.Spec.TemplateRef; ref != nil {
		at := config.NamespacedName{Name: ref.Name, Namespace: ref.Namespace}
		if at.Namespace == "" {
			at.Namespace = types.DefaultKubeVelaNS
		}
		if t, err = r.template(ctx, at); err != nil {
			return err
		}
	}
	held, err := r.held(ctx, cfg)
	if err != nil {
		return err
	}
	sensitive := cfg.Spec.PropertiesFrom != nil || t != nil && t.Sensitive
	f := params.Form{Schema: r.form(ctx, t), Mode: form.ModeEdit, Stored: held.values, Hidden: sensitive}
	if held.unread != "" {
		r.Notef("%s Give every property it is to have: any you leave out is dropped.", held.unread)
		f.Mode, f.Stored = form.ModeNew, nil
	}
	if len(f.Schema) == 0 && !r.typed() {
		return ui.Usagef("nothing says which properties %s has: give the ones to change with --set or --values", name)
	}
	now, err := r.fill(ctx, f)
	if err != nil {
		return err
	}
	if held.unread == "" && sameJSON(orEmpty(held.values), now) {
		return r.save(ctx, cfg, next, held, nil, t)
	}
	if err := r.fits(ctx, cfg, next, t, now, sensitive); err != nil {
		return err
	}
	return r.save(ctx, cfg, next, held, now, t)
}

func (r *configForm) pickConfig(ctx context.Context) (string, error) {
	list, err := config.ListConfigCRs(ctx, r.f.Client(), r.ns, "")
	if apierrors.IsForbidden(err) {
		if err := r.may(on("list", configs, r.ns, ""), on("get", configs, r.ns, ""), on("update", configs, r.ns, "")); err != nil {
			return "", err
		}
		list, err = config.ListConfigCRs(ctx, r.f.Client(), r.ns, "")
	}
	if err != nil {
		return "", notPermitted(err)
	}
	var of []ui.Option
	for _, c := range list {
		if c.DeletionTimestamp == nil {
			note := c.Spec.Alias
			if note == "" && c.Spec.TemplateRef != nil {
				note = c.Spec.TemplateRef.Name
			}
			of = append(of, ui.Option{Value: c.Name, Note: note})
		}
	}
	return r.Pick(ctx, "config", "", of)
}

// noConfig says that there is no Config called name, or that there is one of before Configs.
func (r *configForm) noConfig(ctx context.Context, name string) error {
	secret := &corev1.Secret{}
	if err := r.f.Client().Get(ctx, client.ObjectKey{Namespace: r.ns, Name: name}, secret); err == nil && secret.Labels[types.LabelConfigCatalog] == types.VelaCoreConfig {
		return fmt.Errorf("config %s is a legacy one, kept in a Secret: vela config migrate %s -n %s, and then edit it", name, name, r.ns)
	}
	return fmt.Errorf("there is no config %s in %s", name, r.ns)
}

func (r *configForm) held(ctx context.Context, cfg *configv1alpha1.Config) (*heldProperties, error) {
	from := cfg.Spec.PropertiesFrom
	if from == nil {
		return &heldProperties{values: propsOf(cfg.Spec.Properties)}, nil
	}
	own := func() error {
		return fmt.Errorf("the properties of %s are in the Secret %s, which KubeVela did not write: change them there", cfg.Name, from.SecretRef.Name)
	}
	if from.SecretRef.Name != config.PropertiesSecretName(cfg.Name) {
		return nil, own()
	}
	secret := &corev1.Secret{}
	err := r.f.Client().Get(ctx, client.ObjectKey{Namespace: cfg.Namespace, Name: from.SecretRef.Name}, secret)
	switch {
	case apierrors.IsForbidden(err):
		return &heldProperties{unread: "You may not read the properties it has."}, nil
	case apierrors.IsNotFound(err):
		return &heldProperties{unread: "The Secret its properties were in is gone."}, nil
	case err != nil:
		return nil, err
	case !config.IsPropertiesSecretOf(secret, cfg.Name):
		return nil, own()
	}
	out := &heldProperties{secret: secret, key: from.SecretRef.Key}
	if out.key == "" {
		out.key = config.DefaultPropertiesSecretKey
	}
	if yaml.Unmarshal(secret.Data[out.key], &out.values) != nil {
		// What the parser says of it can hold a value.
		return nil, fmt.Errorf("the properties in the Secret %s are not a map", secret.Name)
	}
	return out, nil
}

// fits has the template of cfg take now, before anything is written.
func (r *configForm) fits(ctx context.Context, cfg, next *configv1alpha1.Config, t *config.Template, now map[string]any, sensitive bool) error {
	if t == nil {
		return nil
	}
	o := CreateConfigCommandOptions{Name: cfg.Name, Namespace: cfg.Namespace, Properties: now, Alias: next.Spec.Alias, Description: next.Spec.Description}
	if t.Template == "" {
		_, err := configOfUsableTemplate(ctx, r.f, t.Namespace, t.Name, o, nil)
		return err
	}
	_, err := config.NewConfigFactory(r.f.Client()).ParseConfig(ctx, t.NamespacedName, config.Metadata{
		NamespacedName: config.NamespacedName{Name: o.Name, Namespace: o.Namespace}, Properties: now, Alias: o.Alias, Description: o.Description})
	var said *config.Validation
	if err != nil && sensitive && !errors.As(err, &said) {
		// CUE names the values that do not fit.
		return fmt.Errorf("the template %s/%s does not take these properties", t.Namespace, t.Name)
	}
	return err
}

// save writes next over cfg, with the properties in now unless that is nil, once the person agrees.
func (r *configForm) save(ctx context.Context, cfg, next *configv1alpha1.Config, held *heldProperties, now map[string]any, t *config.Template) error {
	sensitive := cfg.Spec.PropertiesFrom != nil || t != nil && t.Sensitive
	flat := func(c *configv1alpha1.Config, properties map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range map[string]string{"alias": c.Spec.Alias, "description": c.Spec.Description} {
			if v != "" {
				out[k] = v
			}
		}
		if len(properties) > 0 {
			out["properties"] = properties
		}
		return out
	}
	var was, is map[string]any
	if now != nil {
		was, is = held.values, now
	}
	question := fmt.Sprintf("Change config %s in %s?", cfg.Name, r.ns)
	if now != nil && held.unread != "" {
		question = fmt.Sprintf("Replace every property of config %s in %s?", cfg.Name, r.ns)
	}
	changes := fleet.SpecChanges(flat(cfg, was), flat(next, is), false)
	if len(changes) == 0 {
		r.Notef("Nothing to change.")
		return nil
	}
	to := *r.UI
	to.Out = r.ErrOut
	_, _ = fmt.Fprint(to.Out, "\nIt changes\n")
	if err := to.Print(ui.FormatTable, nil, changeTable(changes, false)); err != nil {
		return err
	}
	if err := r.Confirm(ctx, question, ""); err != nil {
		return err
	}
	if _, err := r.unchanged(ctx, cfg); err != nil {
		return err
	}
	if now == nil {
		if err := r.write(ctx, cfg, next); err != nil {
			return err
		}
	} else if err := r.writeProperties(ctx, cfg, next, held, now, sensitive); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(r.Out, "Config %s is changed.\n", cfg.Name)
	r.sayAgain(ui.Arg{Flag: "--yes"})
	return nil
}

// unchanged is cfg as it is now, unless somebody changed what it says since it was read.
func (r *configForm) unchanged(ctx context.Context, cfg *configv1alpha1.Config) (*configv1alpha1.Config, error) {
	now := &configv1alpha1.Config{}
	if err := r.f.Client().Get(ctx, client.ObjectKeyFromObject(cfg), now); err != nil {
		return nil, err
	}
	if now.UID != cfg.UID || now.DeletionTimestamp != nil || !sameJSON(now.Spec, cfg.Spec) {
		return nil, changedMeanwhile(cfg.Name)
	}
	return now, nil
}

func changedMeanwhile(name string) error {
	return fmt.Errorf("config %s was changed meanwhile: do this again", name)
}

func (r *configForm) writeProperties(ctx context.Context, cfg, next *configv1alpha1.Config, held *heldProperties, now map[string]any, sensitive bool) error {
	raw, err := json.Marshal(now)
	if err != nil {
		return err
	}
	if !sensitive {
		next.Spec.Properties = nil
		if len(now) > 0 {
			next.Spec.Properties = &runtime.RawExtension{Raw: raw}
		}
		return r.write(ctx, cfg, next)
	}
	ref := cfg.Spec.TemplateRef
	if held.secret != nil {
		secret := held.secret.DeepCopy()
		secret.Data[held.key] = raw
		err = r.f.Client().Update(ctx, secret)
		if apierrors.IsConflict(err) {
			return changedMeanwhile(cfg.Name)
		}
		if err == nil && !sameJSON(cfg.Spec, next.Spec) {
			err = r.write(ctx, cfg, next)
		}
	} else {
		secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: config.PropertiesSecretName(cfg.Name), Namespace: cfg.Namespace,
			Annotations: map[string]string{types.AnnotationConfigPropertiesOf: cfg.Name}}, Data: map[string][]byte{config.DefaultPropertiesSecretKey: raw}}
		next.Spec.Properties = nil
		next.Spec.PropertiesFrom = &configv1alpha1.PropertiesReference{SecretRef: configv1alpha1.SecretKeySelector{Name: secret.Name}}
		err = config.UpsertConfigCR(ctx, r.f.Client(), next, secret)
	}
	if apierrors.IsForbidden(err) && ref != nil {
		home := ref.Namespace
		if home == "" {
			home = types.DefaultKubeVelaNS
		}
		return writeConfigOnHub(ctx, r.f, home, ref.Name, CreateConfigCommandOptions{Name: cfg.Name, Namespace: cfg.Namespace, Properties: now,
			Alias: next.Spec.Alias, Description: next.Spec.Description}, err)
	}
	return err
}

// write writes next, which was read as cfg. KubeVela writes the status of a Config meanwhile, so a conflict is somebody's
// change only where the spec is no longer what was read.
func (r *configForm) write(ctx context.Context, cfg, next *configv1alpha1.Config) error {
	err := r.f.Client().Update(ctx, next.DeepCopy())
	for range 10 {
		if !apierrors.IsConflict(err) {
			break
		}
		now, uerr := r.unchanged(ctx, cfg)
		if uerr != nil {
			return uerr
		}
		now.Spec = next.Spec
		err = r.f.Client().Update(ctx, now)
	}
	if apierrors.IsConflict(err) {
		return changedMeanwhile(cfg.Name)
	}
	return notPermitted(err)
}

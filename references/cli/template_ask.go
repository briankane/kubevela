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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	authzv1 "k8s.io/api/authorization/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	formrules "github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// mayWriteApplications is an error where the hub says that whoever asks may not, so that nobody fills in a form to be refused.
func mayWriteApplications(ctx context.Context, cli client.Client, verb, ns, name string) error {
	review := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
		Verb: verb, Group: v1beta1.Group, Resource: "applications", Namespace: ns, Name: name}}}
	// Where the hub will not say, it still does when the Application is written.
	if err := cli.Create(ctx, review); err != nil || review.Status.Allowed {
		return nil //nolint:nilerr // see above
	}
	return ui.Exit(ui.CodeNotPermitted, "you may not %s Applications in namespace %s", verb, ns)
}

// pickProject asks which project, or gives none where whoever asks may not list them.
func pickProject(ctx context.Context, cli client.Client, u *ui.UI) (string, error) {
	all := &v1alpha1.ProjectList{}
	if err := cli.List(ctx, all); err != nil || len(all.Items) == 0 {
		return "", nil //nolint:nilerr // the default namespace is as good as before
	}
	of := make([]ui.Option, len(all.Items))
	for i := range all.Items {
		of[i] = ui.Option{Value: tenancy.ProjectRef(&all.Items[i])}
	}
	return u.Pick(ctx, "project", "--project <tenant>/<project>", of)
}

// pickTemplate asks which of the templates that can be installed in ns.
func pickTemplate(ctx context.Context, f velacmd.Factory, ns string, u *ui.UI) (string, error) {
	var all []listedTemplate
	found, _, _, err := installableTemplates(ctx, f, ns, errViewsNotServed)
	switch {
	case errors.Is(err, errViewsNotServed):
		published, _, err := publishedTemplates(ctx, f.Client(), nil)
		if err != nil {
			return "", err
		}
		all = published
	case err != nil:
		return "", err
	}
	for _, t := range found {
		all = append(all, listedView(t))
	}
	if len(all) == 0 {
		return "", fmt.Errorf("there is no template to install in namespace %s", ns)
	}
	of := make([]ui.Option, len(all))
	for i, t := range all {
		of[i] = ui.Option{Value: t.Name, Note: strings.TrimSpace(t.Version + "  " + cmp.Or(t.Description, t.Title))}
	}
	return u.Pick(ctx, "template", "vela template install <template>", of)
}

// pickInstall asks which of the Applications in ns made from a template.
func pickInstall(ctx context.Context, f velacmd.Factory, ns string, u *ui.UI) (string, error) {
	all, err := templateInstalls(ctx, f, ns, "")
	if err != nil {
		return "", err
	}
	if len(all) == 0 {
		return "", fmt.Errorf("no Application in namespace %s is made from a template", ns)
	}
	of := make([]ui.Option, len(all))
	for i, a := range all {
		of[i] = ui.Option{Value: a.Name, Note: a.Template + " " + a.Version}
		if a.Outdated {
			of[i].Note += ", " + a.Newest + " is available"
		}
	}
	return u.Pick(ctx, "application", "vela template upgrade <application>", of)
}

func askName(ctx context.Context, u *ui.UI, template string) (string, error) {
	out, err := u.Fill(ctx, []ui.Field{{Name: "name", Title: "Name", Description: "What to call the Application.", Kind: ui.KindString, Default: template, Required: true,
		Check: func(v any) error {
			if why := validation.IsDNS1123Subdomain(fmt.Sprint(v)); len(why) > 0 {
				return errors.New(strings.Join(why, "; "))
			}
			return nil
		}}}, nil)
	if err != nil {
		return "", err
	}
	name, _ := out["name"].(string)
	return cmp.Or(name, template), nil
}

func askPublishVersion(ctx context.Context, u *ui.UI, current string) (string, error) {
	out, err := u.Fill(ctx, []ui.Field{{Name: "publish-version", Title: "Publish version", Kind: ui.KindString, Required: true,
		Description: "It is deployed only when this changes, and is " + current + " now.",
		Check: func(v any) error {
			if v == current {
				return fmt.Errorf("it is %s now: give a new one", current)
			}
			return nil
		}}}, nil)
	if err != nil {
		return "", err
	}
	version, _ := out["publish-version"].(string)
	return version, nil
}

// askDestinations asks where an Application of ns goes, where there is more than one place. None is where the Application is.
func askDestinations(ctx context.Context, f velacmd.Factory, ns string, u *ui.UI) ([]string, error) {
	known, err := installDestinations(ctx, f, ns)
	if err != nil || len(known) < 2 {
		return nil, err
	}
	of := make([]ui.Option, len(known))
	for i, d := range known {
		of[i] = ui.Option{Value: destinationName(d), Note: d.Alias}
		if d.Cluster == multicluster.ClusterLocalName && d.Env == ns {
			of[i].Note = "Where the Application is"
		}
	}
	var to []string
	for {
		picked, err := u.Pick(ctx, "destination", "--to <destination>", of)
		if err != nil {
			return nil, err
		}
		to = append(to, picked)
		of = slices.DeleteFunc(of, func(o ui.Option) bool { return o.Value == picked })
		if len(of) == 0 {
			break
		}
		if more, err := u.Ask(ctx, "Send it to another destination too?"); err != nil {
			return nil, err
		} else if !more {
			break
		}
	}
	if len(to) == 1 && to[0] == multicluster.ClusterLocalName+"."+ns {
		return nil, nil
	}
	return to, nil
}

// addedParameters are the parameters asks has that the version app runs does not.
func addedParameters(ctx context.Context, f velacmd.Factory, app *v1beta1.Application, asks schema.UISchema) []string {
	ref := app.Spec.Template
	t, err := findTemplate(ctx, f, app.Namespace, ref.Name, strings.TrimPrefix(ref.Version, "v"))
	if err != nil {
		return nil
	}
	_, had, err := t.schemas(ctx)
	if err != nil {
		return nil
	}
	var out []string
	for _, p := range asks {
		if parameterNamed(had, p.JSONKey) == nil {
			out = append(out, p.JSONKey)
		}
	}
	return out
}

// leaveOut offers to drop the values that t no longer has a parameter for, which the hub would refuse.
func leaveOut(ctx context.Context, u *ui.UI, t *shownTemplate, asks schema.UISchema, values map[string]any) error {
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if parameterNamed(asks, name) != nil {
			continue
		}
		drop, err := u.Ask(ctx, fmt.Sprintf("%s %s has no parameter %s. Leave it out?", t.name, t.version, name))
		if err != nil {
			return err
		}
		if drop {
			delete(values, name)
		}
	}
	return nil
}

func parameterNamed(of schema.UISchema, name string) *schema.UIParameter {
	for _, p := range of {
		if p.JSONKey == name {
			return p
		}
	}
	return nil
}

// refusedParameters is whether err is the hub refusing the parameters, and nothing else.
func refusedParameters(err error) bool {
	return err != nil && !kerrors.IsForbidden(err) && strings.Contains(err.Error(), "spec.parameters: ")
}

// correct says why the hub refused values, and opens them again. Changing nothing gives the refusal back.
func (o *templateInstall) correct(ctx context.Context, f velacmd.Factory, u *ui.UI, asks schema.UISchema, values map[string]any, refused error) (map[string]any, error) {
	if len(asks) == 0 {
		return nil, refused
	}
	u.Notef("%s", templateError(refused))
	form := o.form(f, asks, formrules.ModeEdit, values)
	form.Deployed = ptr.To(false)
	out, err := form.Fill(ctx, u, nil)
	if err != nil {
		return nil, err
	}
	if sameValues(values, out) {
		return nil, refused
	}
	return out, nil
}

// installMakes says what comes of app, as far as whoever asks may see, or nothing.
func installMakes(ctx context.Context, f velacmd.Factory, app *v1beta1.Application) string {
	count := func(n int, one string) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %ss", n, one)
	}
	spec, err := renderedSpec(ctx, f, app)
	if err == nil {
		says := count(len(spec.Components), "component")
		if n := len(spec.Triggers); n > 0 {
			says += " and " + count(n, "trigger")
		}
		return says
	}
	if !errors.Is(err, errWithoutCode) && !kerrors.IsForbidden(err) {
		return ""
	}
	objects, err := renderedObjects(ctx, f, app, err)
	if err != nil || len(objects) == 0 {
		return ""
	}
	return count(len(objects), "object")
}

const templateHidden = "..."

// secretsOf gives a copy of what is to be shown with each secret parameter's value hidden. One that changes is marked.
func secretsOf(ctx context.Context, f velacmd.Factory, u *ui.UI, before, after *v1beta1.Application, had, has map[string]any) func(any) any {
	was, is := map[string]bool{}, map[string]bool{}
	collect := func(app *v1beta1.Application, values map[string]any, into map[string]bool) {
		t, err := hubTemplate(ctx, f, app.Namespace, app.Spec.Template.Name, app.Spec.Template.Version)
		if err != nil {
			return
		}
		for _, v := range flatParameters(t.form(ctx, u), values) {
			if text, ok := v.value.(string); ok && v.secret && text != "" {
				into[text] = true
			}
		}
	}
	collect(before, had, was)
	collect(after, has, is)
	all := maps.Clone(was)
	maps.Copy(all, is)
	// The longest first, as one can hold another.
	order := slices.SortedFunc(maps.Keys(all), func(a, b string) int { return cmp.Or(len(b)-len(a), cmp.Compare(a, b)) })
	var hide func(v any) any
	hide = func(v any) any {
		switch t := v.(type) {
		case map[string]any:
			out := make(map[string]any, len(t))
			for k, item := range t {
				out[k] = hide(item)
			}
			return out
		case []any:
			out := make([]any, len(t))
			for i, item := range t {
				out[i] = hide(item)
			}
			return out
		case string:
			for _, secret := range order {
				as := templateHidden
				if is[secret] && !was[secret] {
					as += " (changed)"
				}
				t = strings.ReplaceAll(t, secret, as)
			}
			return t
		}
		return v
	}
	return func(v any) any {
		if len(order) == 0 {
			return v
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return templateHidden
		}
		var plain any
		if err := json.Unmarshal(raw, &plain); err != nil {
			return templateHidden
		}
		return hide(plain)
	}
}

// flatParameter is a value of a set of parameters, by its path as --set names it.
type flatParameter struct {
	path   string
	value  any
	secret bool
	// known is that a schema describes it.
	known bool
	// configs is which Configs it names one of, or nil.
	configs *configSource
}

// flatParameters are values, one for each scalar and each list of scalars.
func flatParameters(asks schema.UISchema, values map[string]any) []flatParameter {
	var out []flatParameter
	var walk func(p *schema.UIParameter, path string, v any)
	each := func(p *schema.UIParameter) *schema.UIParameter {
		if p == nil {
			return nil
		}
		if p.AdditionalParameter != nil && p.UIType != "Structs" {
			return p.AdditionalParameter
		}
		return &schema.UIParameter{SubParameters: p.SubParameters}
	}
	inside := func(p *schema.UIParameter, key string) *schema.UIParameter {
		switch {
		case p == nil:
			return nil
		case p.UIType == "StructMap" || p.AdditionalParameter != nil:
			return each(p)
		}
		return parameterNamed(p.SubParameters, key)
	}
	walk = func(p *schema.UIParameter, path string, v any) {
		switch t := v.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(t)) {
				walk(inside(p, k), path+"."+escapeSet(k, ".,=[]"), t[k])
			}
			return
		case []any:
			if slices.ContainsFunc(t, func(item any) bool {
				switch item.(type) {
				case map[string]any, []any:
					return true
				}
				return false
			}) {
				for i, item := range t {
					walk(each(p), fmt.Sprintf("%s[%d]", path, i), item)
				}
				return
			}
		}
		out = append(out, flatParameter{path: path, value: v, secret: p != nil && p.UIType == "Password", known: p != nil, configs: configSourceOf(p)})
	}
	for _, k := range slices.Sorted(maps.Keys(values)) {
		walk(parameterNamed(asks, k), escapeSet(k, ".,=[]"), values[k])
	}
	return out
}

func escapeSet(s, special string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\\' || strings.ContainsRune(special, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// repeatParameters are the flags that turn was into is, a secret without its value. What flags cannot say is left to a file.
func repeatParameters(asks schema.UISchema, was, is map[string]any) []ui.Arg {
	file := []ui.Arg{{Flag: "--values", Value: "<file>"}}
	had := map[string]any{}
	for _, v := range flatParameters(asks, was) {
		had[v.path] = v.value
	}
	same := func(a, b any) bool {
		x, _ := json.Marshal(a)
		y, _ := json.Marshal(b)
		return string(x) == string(y)
	}
	var out []ui.Arg
	for _, v := range flatParameters(asks, is) {
		before, there := had[v.path]
		delete(had, v.path)
		if v.value == nil || there && same(before, v.value) {
			continue
		}
		if v.secret {
			out = append(out, ui.Arg{Flag: "--set", Value: v.path, Secret: true})
			continue
		}
		flag, text, ok := setValue(v)
		if !ok {
			return file
		}
		out = append(out, ui.Arg{Flag: flag, Value: v.path + "=" + text})
	}
	for _, path := range slices.Sorted(maps.Keys(had)) {
		if strings.Contains(path, "[") {
			return file
		}
		out = append(out, ui.Arg{Flag: "--set", Value: path + "=null"})
	}
	return out
}

// setValue is v as a --set or --set-string flag reads it back, where one can.
func setValue(v flatParameter) (flag, text string, ok bool) {
	inList := strings.Contains(v.path, "[")
	switch t := v.value.(type) {
	case string:
		text = escapeSet(t, ",")
		if strings.HasPrefix(text, "{") {
			text = "\\" + text
		}
		// These would be read as something other than text.
		if t == "null" || !v.known || inList {
			return "--set-string", text, true
		}
		return "--set", text, t != ""
	case []any:
		items := make([]string, len(t))
		for i, item := range t {
			s, isText := item.(string)
			if !isText {
				raw, err := json.Marshal(item)
				if err != nil {
					return "", "", false
				}
				s = string(raw)
			}
			if s == "" || s == "null" || !v.known && isText || inList {
				return "", "", false
			}
			items[i] = escapeSet(s, ",{}")
		}
		return "--set", "{" + strings.Join(items, ",") + "}", len(t) > 0
	default:
		raw, err := json.Marshal(t)
		// Helm reads only whole numbers as numbers, and it is what reads an item of a list.
		return "--set", string(raw), err == nil && !((inList || !v.known) && strings.ContainsAny(string(raw), ".eE") && raw[0] != 't' && raw[0] != 'f')
	}
}

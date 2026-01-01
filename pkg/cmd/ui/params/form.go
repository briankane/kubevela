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
// Package params fills in a definition's parameters from the command line, by the same rules VelaUX's form draws them with:
// which are shown, required, locked or refused (pkg/schema/form), asked for by the prompts of pkg/cmd/ui.
package params

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// Form is the parameters of one definition, for one command.
type Form struct {
	Schema schema.UISchema
	// Prefix goes before each parameter's name in what is said, such as "source." in a command with several forms whose
	// parameters are given as --set source.<name>.
	Prefix string
	// Mode is new or edit; empty reads as new.
	Mode form.Mode
	// Stored are the values there already, in an edit.
	Stored form.Values
	// Deployed says whether what is edited has been deployed; nil is unknown.
	Deployed *bool
	// Enabled reports whether an addon is; nil takes every addon as enabled.
	Enabled func(addon string) bool
	// Hidden keeps what is stored from being shown. A field that holds some of it opens empty, and left empty keeps it.
	// Switches and choices are shown, since they can only be picked from what is there.
	Hidden bool
	// Choices looks up what a parameter takes where its schema only says where to look (+ui:optionsFrom, or a widget such as
	// ClusterSelect). None, or an error, leaves it to be typed.
	Choices func(ctx context.Context, p *schema.UIParameter) ([]ui.Option, error)
}

// Fill gives back the values to submit. With nothing given somebody at a terminal gets the whole form, or in an edit picks
// what to change; with some given, only what is still missing. In a script nothing is asked. Either way every value is
// checked before it is returned.
func (f Form) Fill(ctx context.Context, u *ui.UI, given form.Values) (form.Values, error) {
	values := merge(clone(f.Stored), given)
	top := &level{Form: f, u: u, schema: f.Schema, values: values, stored: f.Stored, path: f.Prefix, top: true}
	if u.Interactive() {
		var err error
		if f.Mode == form.ModeEdit && len(given) == 0 {
			err = top.menu(ctx, "change")
		} else {
			err = top.ask(ctx, len(given) == 0)
		}
		if err != nil {
			return nil, err
		}
	}
	var found problems
	out := top.submit(&found)
	for _, note := range found.notes {
		u.Notef("%s", note)
	}
	return out, found.err()
}

// level is one form: the definition's own, or that of a group or a list item inside it.
type level struct {
	Form
	u      *ui.UI
	schema schema.UISchema
	values form.Values
	stored form.Values
	parent *form.Scope
	path   string
	top    bool
}

func (l *level) evaluate() form.Result {
	return form.Evaluate(l.schema, form.Input{
		Values: l.values, Advanced: true, Mode: l.Mode, Deployed: l.Deployed, Stored: l.stored, Parent: l.parent,
	})
}

func (l *level) param(key string) *schema.UIParameter {
	for _, p := range l.schema {
		if p.JSONKey == key {
			return p
		}
	}
	return nil
}

// inside is the form of p's own fields, holding values.
func (l *level) inside(p *schema.UIParameter, path string, values, stored form.Values) *level {
	return &level{
		Form: l.Form, u: l.u, schema: branch(p, values), values: values, stored: stored, path: path + ".",
		parent: &form.Scope{Schema: l.schema, Values: l.values, Parent: l.parent},
	}
}

// ask goes through the form in order, working it out again after each answer another field depends on. Unless all, it asks
// only for what is required and missing.
func (l *level) ask(ctx context.Context, all bool) error {
	asked := map[string]bool{}
	tab := ""
	drives := l.drivers()
	for {
		res := l.evaluate()
		order := func(name string) int {
			return slices.IndexFunc(res.Tabs, func(t form.Tab) bool { return t.Name == name })
		}
		plain, groups := l.pending(res, asked, all)
		if len(plain)+len(groups) == 0 {
			break
		}
		// Groups come after the fields beside them, which their conditions may read.
		next := plain
		if len(next) == 0 {
			next = groups
		}
		slices.SortStableFunc(next, func(a, b form.Field) int { return order(a.Tab) - order(b.Tab) })
		if all && len(res.Tabs) > 0 && next[0].Tab != tab {
			tab = next[0].Tab
			l.u.Notef("\n%s", tab)
		}
		if len(plain) == 0 {
			asked[next[0].JSONKey] = true
			if err := l.askNested(ctx, l.param(next[0].JSONKey), all); err != nil {
				return err
			}
			continue
		}
		var batch []ui.Field
		for _, fd := range next {
			if fd.Tab != next[0].Tab {
				break
			}
			asked[fd.JSONKey] = true
			batch = append(batch, l.field(ctx, l.param(fd.JSONKey)))
			if drives[fd.JSONKey] {
				break
			}
		}
		if err := l.fill(ctx, batch); err != nil {
			return err
		}
	}
	if !all {
		return nil
	}
	return l.askAdvanced(ctx)
}

// pending are the fields still to ask for: those with one answer, and those that hold more fields.
func (l *level) pending(res form.Result, asked map[string]bool, all bool) (plain, groups []form.Field) {
	for _, fd := range res.Fields {
		p := l.param(fd.JSONKey)
		v, given := l.values[fd.JSONKey]
		nested := isGroup(p) || isItems(p)
		switch {
		case !fd.Shown, fd.Locked, asked[fd.JSONKey], !l.enabled(p):
		case given && !(isGroup(p) && isMap(v)):
		case !given && !required(p) && (!all || advanced(p)):
		case nested:
			groups = append(groups, fd)
		default:
			plain = append(plain, fd)
		}
	}
	return plain, groups
}

// askAdvanced offers the settings the form folds away.
func (l *level) askAdvanced(ctx context.Context) error {
	var rest int
	for _, fd := range l.evaluate().Fields {
		p := l.param(fd.JSONKey)
		if fd.Shown && !fd.Locked && advanced(p) && !required(p) && l.enabled(p) {
			rest++
		}
	}
	if rest == 0 {
		return nil
	}
	of := "settings"
	if rest == 1 {
		of = "setting"
	}
	if l.path != "" {
		of += " of " + strings.TrimSuffix(l.path, ".")
	}
	if more, err := l.u.Ask(ctx, fmt.Sprintf("Change %d advanced %s?", rest, of)); err != nil || !more {
		return err
	}
	return l.menu(ctx, "advanced setting", advanced)
}

// fill asks for the fields, and keeps the answers.
func (l *level) fill(ctx context.Context, fields []ui.Field) error {
	answers, err := l.u.Fill(ctx, fields, nil)
	if err != nil {
		return err
	}
	for name, v := range answers {
		l.set(strings.TrimPrefix(name, l.path), v)
	}
	return nil
}

func (l *level) set(key string, v any) {
	if v == nil {
		delete(l.values, key)
		return
	}
	l.values[key] = v
}

func (l *level) askNested(ctx context.Context, p *schema.UIParameter, all bool) error {
	path := l.path + p.JSONKey
	if isItems(p) {
		return l.askItems(ctx, p, path)
	}
	current, given := l.values[p.JSONKey].(map[string]any)
	if !given && !required(p) {
		if yes, err := l.u.Ask(ctx, fmt.Sprintf("Set %s?", label(p))); err != nil || !yes {
			return err
		}
	}
	if current == nil {
		current = form.Values{}
	}
	in, err := l.choose(ctx, p, path, current)
	if err != nil {
		return err
	}
	if err := in.ask(ctx, all && !given); err != nil {
		return err
	}
	l.values[p.JSONKey] = in.values
	return nil
}

func (l *level) askItems(ctx context.Context, p *schema.UIParameter, path string) error {
	var items []any
	for {
		if len(items) > 0 || !required(p) {
			question := fmt.Sprintf("Add to %s?", label(p))
			if len(items) > 0 {
				question = fmt.Sprintf("Add another to %s?", label(p))
			}
			more, err := l.u.Ask(ctx, question)
			if err != nil {
				return err
			}
			if !more {
				break
			}
		}
		in, err := l.choose(ctx, p, fmt.Sprintf("%s[%d]", path, len(items)), form.Values{})
		if err != nil {
			return err
		}
		if err := in.ask(ctx, true); err != nil {
			return err
		}
		items = append(items, in.values)
	}
	if len(items) > 0 {
		l.values[p.JSONKey] = items
	}
	return nil
}

// choose is the form inside p, once somebody has said which of its shapes it takes, where it is one of several.
func (l *level) choose(ctx context.Context, p *schema.UIParameter, path string, values form.Values) (*level, error) {
	in := l.inside(p, path, values, nested(l.stored, p.JSONKey))
	if len(p.SubParameterGroupOption) < 2 || len(values) > 0 {
		return in, nil
	}
	var of []ui.Option
	for _, o := range ordered(p.SubParameterGroupOption) {
		of = append(of, ui.Option{Value: o.Label})
	}
	picked, err := l.u.Pick(ctx, label(p), "", of)
	if err != nil {
		return nil, err
	}
	for _, o := range p.SubParameterGroupOption {
		if o.Label == picked {
			in.schema = form.OptionParams(p.SubParameters, o, p.SubParameterGroupOption)
		}
	}
	return in, nil
}

// menu lets somebody change the settings that matter to them, one at a time, showing what each is now.
func (l *level) menu(ctx context.Context, what string, only ...func(*schema.UIParameter) bool) error {
	for first := true; ; first = false {
		options := []ui.Option{{Value: "", Label: "Done"}}
		var locked []string
		for _, fd := range l.evaluate().Fields {
			p := l.param(fd.JSONKey)
			if !fd.Shown || !l.enabled(p) || slices.ContainsFunc(only, func(is func(*schema.UIParameter) bool) bool { return !is(p) }) {
				continue
			}
			if fd.Locked {
				locked = append(locked, label(p))
				continue
			}
			options = append(options, ui.Option{Value: fd.JSONKey, Label: label(p), Note: l.now(p)})
		}
		if first && len(locked) > 0 {
			l.u.Notef("Cannot change once deployed: %s", strings.Join(locked, ", "))
		}
		key, err := l.u.Menu(ctx, what, options)
		if err != nil || key == "" {
			return err
		}
		p := l.param(key)
		current, set := l.values[key].(map[string]any)
		switch {
		case isGroup(p) && set:
			err = l.inside(p, l.path+key, current, nested(l.stored, key)).menu(ctx, label(p))
		case isGroup(p), isItems(p) && l.values[key] == nil:
			err = l.askNested(ctx, p, true)
		default:
			err = l.fill(ctx, []ui.Field{l.field(ctx, p)})
		}
		if err != nil {
			return err
		}
	}
}

// drivers are the fields a condition beside them reads.
func (l *level) drivers() map[string]bool {
	out := map[string]bool{}
	for _, p := range l.schema {
		for _, c := range p.Conditions {
			head, _, _ := strings.Cut(c.JSONKey, ".")
			out[head] = true
		}
	}
	return out
}

func (l *level) enabled(p *schema.UIParameter) bool {
	return p.Style == nil || l.addon(p.Style.RequiresAddon)
}

func (l *level) addon(name string) bool {
	return name == "" || l.Enabled == nil || l.Enabled(name)
}

// problems are why the values cannot be submitted, and what is worth saying about those that can.
type problems struct {
	missing []string
	refused []string
	notes   []string
}

func (p problems) err() error {
	switch {
	case len(p.refused) > 0:
		return ui.Usagef("%s", strings.Join(p.refused, "\n"))
	case len(p.missing) > 0:
		return ui.Usagef("missing %s: set with --set <name>=<value> or --values <file>", strings.Join(p.missing, ", "))
	}
	return nil
}

// submit is what the form sends, with whatever is wrong added to found. A value for a field the form does not show is left
// out, as VelaUX leaves it out.
func (l *level) submit(found *problems) form.Values {
	res := l.evaluate()
	out := maps.Clone(res.Values)
	for _, key := range slices.Sorted(maps.Keys(l.values)) {
		if _, kept := res.Values[key]; !kept {
			found.notes = append(found.notes, l.path+key+" does not apply with the other values, so it is left out")
		} else if l.param(key) == nil && len(l.schema) > 0 && l.values[key] != nil {
			found.notes = append(found.notes, l.path+key+" is not one of its parameters")
		}
	}
	for _, fd := range res.Fields {
		p, name := l.param(fd.JSONKey), l.path+fd.JSONKey
		v, given := out[fd.JSONKey]
		if fd.Locked && !same(v, l.stored[fd.JSONKey]) {
			found.refused = append(found.refused, name+" cannot be changed once it is deployed")
			continue
		}
		if !fd.Shown {
			continue
		}
		if !given || v == nil || v == "" {
			switch {
			case !required(p):
			case isGroup(p) && len(p.SubParameterGroupOption) == 0:
				l.inside(p, name, form.Values{}, nil).submit(found)
			default:
				found.missing = append(found.missing, name)
			}
			continue
		}
		if !l.enabled(p) {
			addon := p.Style.RequiresAddon
			found.refused = append(found.refused, fmt.Sprintf("%s needs the %s addon: vela addon enable %s", name, addon, addon))
			continue
		}
		switch t := v.(type) {
		case map[string]any:
			if isGroup(p) {
				out[fd.JSONKey] = l.inside(p, name, t, nested(l.stored, fd.JSONKey)).submit(found)
				continue
			}
		case []any:
			if isItems(p) {
				items := make([]any, len(t))
				for i, item := range t {
					items[i] = item
					if m, ok := item.(map[string]any); ok {
						items[i] = l.inside(p, fmt.Sprintf("%s[%d]", name, i), m, nil).submit(found)
					}
				}
				out[fd.JSONKey] = items
			}
		}
		if err := l.check(p, v); err != nil {
			found.refused = append(found.refused, err.Error())
		}
	}
	return out
}

// check refuses a value VelaUX's form would.
func (l *level) check(p *schema.UIParameter, v any) error {
	name := l.path + p.JSONKey
	if expression(p, v) {
		return nil
	}
	if of := choices(p); len(of) > 0 {
		text := text(v)
		if !slices.ContainsFunc(of, func(o ui.Option) bool { return o.Value == text }) {
			names := make([]string, len(of))
			for i, o := range of {
				names[i] = o.Value
			}
			return fmt.Errorf("%s must be one of %s", name, strings.Join(names, ", "))
		}
		if p.Style != nil && !l.addon(p.Style.OptionsRequireAddon[text]) {
			addon := p.Style.OptionsRequireAddon[text]
			return fmt.Errorf("%s %s needs the %s addon: vela addon enable %s", name, text, addon, addon)
		}
	}
	if errs := form.Check(p, v); len(errs) > 0 {
		return errors.New(name + ": " + strings.Join(errs, " "))
	}
	return nil
}

func same(a, b any) bool { return reflect.DeepEqual(plain(a), plain(b)) }

func clone(v form.Values) form.Values {
	if v == nil {
		return form.Values{}
	}
	return runtime.DeepCopyJSON(plain(v).(map[string]any))
}

func merge(into, from form.Values) form.Values {
	for k, v := range from {
		a, aMap := into[k].(map[string]any)
		b, bMap := v.(map[string]any)
		if aMap && bMap {
			into[k] = merge(a, b)
			continue
		}
		into[k] = v
	}
	return into
}

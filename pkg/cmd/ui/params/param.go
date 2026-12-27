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
package params

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

func isGroup(p *schema.UIParameter) bool {
	return p != nil && len(p.SubParameters) > 0 && p.UIType != "Structs" && p.UIType != "StructMap" && !form.IsSwitchMap(p)
}

func isItems(p *schema.UIParameter) bool {
	return p != nil && len(p.SubParameters) > 0 && p.UIType == "Structs"
}

func isMap(v any) bool {
	_, ok := v.(map[string]any)
	return ok
}

func advanced(p *schema.UIParameter) bool { return p.Style != nil && p.Style.Advanced }

// required says a value has to be given: one with a default never does.
func required(p *schema.UIParameter) bool {
	return p.Validate != nil && p.Validate.Required && p.Validate.DefaultValue == nil
}

func label(p *schema.UIParameter) string {
	if p.Label == "" {
		return p.JSONKey
	}
	return p.Label
}

func nested(v form.Values, key string) form.Values {
	m, _ := v[key].(map[string]any)
	return m
}

// expression reports whether v is worked out when the definition renders, so it has nothing to check yet.
func expression(p *schema.UIParameter, v any) bool {
	s, ok := v.(string)
	return ok && strings.Contains(s, "$(") && (p.Style == nil || p.Style.Expression != "never")
}

// kindOf is how a parameter's value is typed in, from the widget VelaUX draws for it.
func kindOf(p *schema.UIParameter) (kind, items ui.Kind) {
	switch p.UIType {
	case "Switch":
		return ui.KindBool, ""
	case "Number":
		return ui.KindNumber, ""
	case "Strings", "PolicySelect":
		return ui.KindList, ui.KindString
	case "Numbers":
		return ui.KindList, ui.KindNumber
	case "Group", "Ignore", "KV", "SwitchMap", "Structs", "StructMap", "HelmValues", "K8sObjectsCode", "YAML", "ComponentPatches":
		return ui.KindObject, ""
	}
	if p.Validate != nil && len(p.Validate.Options) > 0 {
		switch p.Validate.Options[0].Value.(type) {
		case bool:
			return ui.KindBool, ""
		case string, nil:
		default:
			return ui.KindNumber, ""
		}
	}
	return ui.KindString, ""
}

// choices are the only values p takes. A Suggest widget takes others too.
func choices(p *schema.UIParameter) []ui.Option {
	if p.UIType == "Suggest" {
		return nil
	}
	return listed(p)
}

func listed(p *schema.UIParameter) []ui.Option {
	if kind, _ := kindOf(p); p.Validate == nil || kind == ui.KindList || kind == ui.KindObject {
		return nil
	}
	var out []ui.Option
	for _, o := range p.Validate.Options {
		value := text(o.Value)
		shown := o.Label
		if p.Style != nil && p.Style.OptionLabels[value] != "" {
			shown = p.Style.OptionLabels[value]
		}
		out = append(out, ui.Option{Value: value, Label: shown})
	}
	return out
}

// field is how p is asked for.
func (l *level) field(ctx context.Context, p *schema.UIParameter) ui.Field {
	kind, items := kindOf(p)
	f := ui.Field{
		Name: l.path + p.JSONKey, Title: label(p), Description: p.Description, Kind: kind, Items: items,
		Required: required(p), Secret: p.UIType == "Password", Current: l.values[p.JSONKey], Options: choices(p),
		Check: func(v any) error { return l.check(p, v) },
	}
	if l.path != "" {
		f.Title = l.path + p.JSONKey
	}
	if p.Validate != nil {
		f.Default = p.Validate.DefaultValue
	}
	for i, o := range f.Options {
		if p.Style != nil && !l.addon(p.Style.OptionsRequireAddon[o.Value]) {
			f.Options[i].Note = "Needs the " + p.Style.OptionsRequireAddon[o.Value] + " addon"
		}
	}
	if len(f.Options) == 0 {
		for _, o := range listed(p) {
			f.Suggest = append(f.Suggest, o.Value)
		}
		if l.Choices != nil && kind == ui.KindString {
			if of, err := l.Choices(ctx, p); err == nil {
				f.Options = keeping(of, f.Current, f.Default)
			}
		}
	}
	return f
}

// keeping adds the values a list that was looked up has to hold, such as one set before it changed.
func keeping(of []ui.Option, values ...any) []ui.Option {
	if len(of) == 0 {
		return nil
	}
	for _, v := range values {
		s, ok := v.(string)
		if !ok || s == "" {
			continue
		}
		found := false
		for _, o := range of {
			found = found || o.Value == s
		}
		if !found {
			of = append(of, ui.Option{Value: s})
		}
	}
	return of
}

// now is p's value as a menu notes it.
func (l *level) now(p *schema.UIParameter) string {
	v, set := l.values[p.JSONKey]
	switch {
	case set && p.UIType == "Password":
		return "Set"
	case set && (isMap(v) || isItems(p)):
		return "Set"
	case set:
		return short(text(v))
	case p.Validate != nil && p.Validate.DefaultValue != nil && !isMap(p.Validate.DefaultValue):
		return short(text(p.Validate.DefaultValue)) + " (default)"
	}
	return ""
}

func short(s string) string {
	if r := []rune(s); len(r) > 40 {
		return string(r[:39]) + "…"
	}
	return s
}

func text(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// plain is v as JSON decodes it, with whole numbers kept exact.
func plain(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	out, err := decode(b)
	if err != nil {
		return v
	}
	return out
}

func decode(b []byte) (any, error) {
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	if d.More() {
		return nil, errors.New("more than one value")
	}
	return numbers(v), nil
}

func numbers(v any) any {
	switch t := v.(type) {
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return n
		}
		n, _ := t.Float64()
		return n
	case map[string]any:
		for k := range t {
			t[k] = numbers(t[k])
		}
	case []any:
		for i := range t {
			t[i] = numbers(t[i])
		}
	}
	return v
}

// ordered puts a group's common shapes before its rarer ones.
func ordered(of []schema.GroupOption) []schema.GroupOption {
	var common, more []schema.GroupOption
	for _, o := range of {
		if o.Advanced {
			more = append(more, o)
		} else {
			common = append(common, o)
		}
	}
	return append(common, more...)
}

// branch is the fields of p for its values: all of them, or those of the shape the values were written for, where p is one
// of several. That is the shape holding the most of them, and the first of those that tie.
func branch(p *schema.UIParameter, values form.Values) schema.UISchema {
	if len(p.SubParameterGroupOption) == 0 {
		return p.SubParameters
	}
	of := ordered(p.SubParameterGroupOption)
	best, most := of[0], 0.0
	for _, o := range of {
		score := 0.0
		for key := range values {
			if contains(o.Keys, key) {
				score++
			} else {
				score -= 0.5
			}
		}
		if score > most {
			best, most = o, score
		}
	}
	return shape(p, best)
}

// shape is the fields of one shape of p. A field no other shape has is what makes it this one, so it is required here.
func shape(p *schema.UIParameter, o schema.GroupOption) schema.UISchema {
	var out schema.UISchema
	for _, key := range o.Keys {
		for _, sub := range p.SubParameters {
			if sub.JSONKey != key {
				continue
			}
			own := true
			for _, other := range p.SubParameterGroupOption {
				own = own && (other.Label == o.Label || !contains(other.Keys, key))
			}
			if own {
				with, rule := *sub, schema.Validate{}
				if sub.Validate != nil {
					rule = *sub.Validate
				}
				rule.Required = true
				with.Validate = &rule
				sub = &with
			}
			out = append(out, sub)
		}
	}
	return out
}

func contains(keys []string, key string) bool {
	for _, k := range keys {
		if k == key {
			return true
		}
	}
	return false
}

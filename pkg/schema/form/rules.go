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

package form

import (
	"slices"
	"strings"

	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// Values are a form's values by jsonKey, as JSON decodes them.
type Values = map[string]any

// Scope is a form's values for conditions to read. A nested form's scope has
// its parent's, which a condition reaches with a jsonKey starting "../".
type Scope struct {
	Schema schema.UISchema
	Values Values
	Parent *Scope
}

// Read gives the value a condition's jsonKey names: a dotted path into the
// scope's values, each unset field read as its default, climbing one scope
// for each leading "../".
func (s *Scope) Read(jsonKey string) any {
	scope, key := s, jsonKey
	for strings.HasPrefix(key, "../") {
		key = key[3:]
		if scope != nil {
			scope = scope.Parent
		}
	}
	if scope == nil {
		return nil
	}
	return valueAt(key, WithDefaults(scope.Schema, scope.Values))
}

// valueAt reads a dotted path, stopping at the first falsy value on the way.
func valueAt(key string, value any) any {
	if !truthy(value) {
		return nil
	}
	head, rest, nested := strings.Cut(key, ".")
	m, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	if nested {
		return valueAt(rest, m[head])
	}
	return m[head]
}

// ConditionsHold reports whether a parameter is shown: every enable condition
// holds and no disable condition does. A parameter whose conditions are all
// disable ones is never shown.
func ConditionsHold(conditions []schema.Condition, read func(jsonKey string) any) bool {
	if len(conditions) == 0 {
		return true
	}
	enables, enabled, disabled := 0, 0, 0
	for _, c := range conditions {
		enable := c.Action == "" || c.Action == "enable"
		if enable {
			enables++
		}
		if !conditionMatches(c, read(c.JSONKey)) {
			continue
		}
		if enable {
			enabled++
		} else if c.Action == "disable" {
			disabled++
		}
	}
	if disabled > 0 {
		return false
	}
	return enabled > 0 && enabled == enables
}

func conditionMatches(c schema.Condition, value any) bool {
	switch c.Op {
	case "in":
		list, ok := c.Value.([]any)
		return ok && slices.ContainsFunc(list, func(v any) bool { return sameValueZero(v, value) })
	case "!=":
		return !looseEqual(c.Value, value)
	default:
		return looseEqual(c.Value, value)
	}
}

// WithDefaults is values with each unset field read as its default, so a
// condition on a field the form has not drawn (one under Advanced) sees the
// value it will take.
func WithDefaults(ui schema.UISchema, values Values) Values {
	out := make(Values, len(values))
	for k, v := range values {
		out[k] = v
	}
	for _, p := range ui {
		if p.Validate == nil || p.Validate.DefaultValue == nil {
			continue
		}
		if _, ok := out[p.JSONKey]; !ok {
			out[p.JSONKey] = p.Validate.DefaultValue
		}
	}
	return out
}

// VisibleValues are the values a form submits: those of the fields it shows.
// A hidden field's value is left out, so the definition's default applies.
// Values the form does not name are kept.
func VisibleValues(ui schema.UISchema, values Values, read func(jsonKey string) any) Values {
	out := make(Values, len(values))
	for k, v := range values {
		out[k] = v
	}
	for _, p := range ui {
		if _, ok := out[p.JSONKey]; ok && !ConditionsHold(p.Conditions, read) {
			delete(out, p.JSONKey)
		}
	}
	return out
}

// HidesAsAdvanced reports whether a parameter folds away with Advanced off.
// Only one marked +ui:advanced does.
func HidesAsAdvanced(p *schema.UIParameter, advancedOn bool) bool {
	return p.Style != nil && p.Style.Advanced && !advancedOn
}

// Mode is whether a form makes something new or edits what exists.
type Mode string

// The modes a form opens in.
const (
	ModeNew  Mode = "new"
	ModeEdit Mode = "edit"
)

// ImmutableLocked reports whether a parameter is locked: KubeVela refuses to
// change an immutable parameter once a value for it has been deployed. deployed
// nil means unknown, which locks as deployed does.
func ImmutableLocked(p *schema.UIParameter, mode Mode, deployed *bool, stored Values) bool {
	if p.Validate == nil || !p.Validate.Immutable || mode != ModeEdit || deployed != nil && !*deployed {
		return false
	}
	v, ok := stored[p.JSONKey]
	return ok && v != nil && v != ""
}

// IsSwitchMap reports whether a parameter is drawn as a map of on/off switches.
func IsSwitchMap(p *schema.UIParameter) bool {
	return p.UIType == "SwitchMap" || p.UIType == "KV" && p.AdditionalParameter != nil && p.AdditionalParameter.UIType == "Switch"
}

// shortTypes are the widgets narrow enough to share a row with others.
var shortTypes = []string{
	"Input", "Number", "Select", "Switch", "Password", "Suggest", "CPU", "Memory", "CPUNumber", "MemoryNumber",
	"DiskNumber", "Duration", "Cron", "SecretSelect", "SecretKeySelect", "ClusterSelect", "ComponentSelect", "PolicySelect",
}

// IsShort reports whether a parameter shares its row: a narrow widget, or any
// whose +ui:colSpan asks for less than the whole row of 24.
func IsShort(p *schema.UIParameter) bool {
	if p.Style != nil && p.Style.ColSpan != 0 {
		return p.Style.ColSpan < 24
	}
	if IsSwitchMap(p) {
		return false
	}
	return slices.Contains(shortTypes, p.UIType) || p.Style != nil && p.Style.OptionsFrom != ""
}

// General is the first tab, holding every top-level field without one of its own.
const General = "General"

// TabOf names the tab a top-level parameter sits in: its +ui:section; General
// if it is advanced or conditional, so a choice never adds or removes a tab;
// its own, by label, if it is a list of objects or a group holding more than
// short fields; General otherwise.
func TabOf(p *schema.UIParameter) string {
	if p.Style != nil && p.Style.Section != "" {
		return p.Style.Section
	}
	if p.Style != nil && p.Style.Advanced || len(p.Conditions) > 0 {
		return General
	}
	label := p.Label
	if label == "" {
		label = p.JSONKey
	}
	if (p.UIType == "Structs" || p.UIType == "StructMap") && len(p.SubParameters) > 0 {
		return label
	}
	if p.UIType == "Group" && !IsSwitchMap(p) {
		for _, s := range p.SubParameters {
			if !disabled(s) && !IsShort(s) {
				return label
			}
		}
	}
	return General
}

// Tab is one tab of a top-level form.
type Tab struct {
	Name string `json:"name"`
	// Required says the tab holds a required field.
	Required bool `json:"required"`
}

// Tabs lists the tabs of a form's shown parameters: General first, then the
// others in the order their first parameter comes. A form with fewer than two
// tabs has none.
func Tabs(shown schema.UISchema) []Tab {
	var tabs []Tab
	for _, p := range shown {
		name := TabOf(p)
		i := slices.IndexFunc(tabs, func(t Tab) bool { return t.Name == name })
		if i < 0 {
			tabs = append(tabs, Tab{Name: name})
			i = len(tabs) - 1
		}
		if p.Validate != nil && p.Validate.Required {
			tabs[i].Required = true
		}
	}
	var ordered []Tab
	for _, t := range tabs {
		if t.Name == General {
			ordered = append(ordered, t)
		}
	}
	for _, t := range tabs {
		if t.Name != General {
			ordered = append(ordered, t)
		}
	}
	if len(ordered) < 2 {
		return nil
	}
	return ordered
}

func disabled(p *schema.UIParameter) bool {
	return p.Disable != nil && *p.Disable
}

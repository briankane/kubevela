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

package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"charm.land/huh/v2"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// Kind is what a field holds.
type Kind string

// The kinds of field.
const (
	KindString  Kind = "string"
	KindInteger Kind = "integer"
	KindNumber  Kind = "number"
	KindBool    Kind = "boolean"
	// KindObject is a map or a list, written as YAML in an editor.
	KindObject Kind = "object"
	// KindList is a list of Items, one a line.
	KindList Kind = "list"
)

// Field is one parameter of a form.
type Field struct {
	// Name is the parameter's path, such as resources.cpu.
	Name        string
	Title       string
	Description string
	Kind        Kind
	Required    bool
	// Secret is masked, and never printed.
	Secret bool
	// Advanced is asked for only when the person wants the rest.
	Advanced bool
	Default  any
	// Current is the value it has already, in an edit. Emptying it answers nil.
	Current any
	// Items is what a KindList holds.
	Items Kind
	// Options are the only values it takes.
	Options []Option
	// Suggest are values to complete from, where any other is taken too.
	Suggest []string
	Pattern string
	// Check refuses a value of the right kind.
	Check func(v any) error
}

// opens is what the field is filled in with before anybody types.
func (f Field) opens() any {
	if f.Current != nil {
		return f.Current
	}
	return f.Default
}

// answer puts what was typed into values, unless it changes nothing.
func (f Field) answer(s string, into map[string]any) error {
	if s == f.text(f.opens()) {
		return nil
	}
	if s == "" {
		if f.Current != nil {
			into[f.Name] = nil
		}
		return nil
	}
	v, err := f.Parse(s)
	if err != nil {
		return err
	}
	into[f.Name] = v
	return nil
}

func (f Field) label() string {
	if f.Title == "" {
		return f.Name
	}
	return f.Title
}

// shown is an answer as it is left on screen.
func (f Field) shown(answer string) string {
	switch {
	case f.Secret:
		return "..."
	case answer == "":
		return "not set"
	case f.Kind == KindObject:
		return "set"
	case f.Kind == KindList:
		return strings.Join(strings.Fields(answer), " ")
	}
	return answer
}

func (f Field) title() string {
	t := util.SanitizeTerminalLine(f.label())
	if f.Required {
		t += " *"
	}
	return t
}

// Missing are the required fields with neither a value nor a default.
func Missing(fields []Field, values map[string]any) []string {
	var out []string
	for _, f := range fields {
		if _, ok := values[f.Name]; !ok && f.Required && f.Default == nil {
			out = append(out, f.Name)
		}
	}
	return out
}

// Fill asks for what values does not have, and gives back values with the answers. A field left at its default, or empty,
// is left out. Without anybody to ask, what is missing is an error.
func (u *UI) Fill(ctx context.Context, fields []Field, values map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(values))
	for k, v := range values {
		out[k] = v
	}
	if !u.interactive {
		if missing := Missing(fields, values); len(missing) > 0 {
			return nil, Usagef("missing %s: set with --set <name>=<value> or --values <file>", strings.Join(missing, ", "))
		}
		return out, nil
	}
	var first, rest []Field
	for _, f := range fields {
		if _, given := values[f.Name]; given {
			continue
		}
		if f.Advanced && !(f.Required && f.Default == nil) {
			rest = append(rest, f)
		} else {
			first = append(first, f)
		}
	}
	if err := u.ask(ctx, first, out); err != nil {
		return nil, err
	}
	if len(rest) == 0 {
		return out, nil
	}
	settings := "settings"
	if len(rest) == 1 {
		settings = "setting"
	}
	if more, err := u.Ask(ctx, fmt.Sprintf("Change %d advanced %s?", len(rest), settings)); err != nil || !more {
		return out, err
	}
	return out, u.ask(ctx, rest, out)
}

func (u *UI) ask(ctx context.Context, fields []Field, into map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	answers := make([]string, len(fields))
	asked := make([]huh.Field, len(fields))
	for i, f := range fields {
		answers[i] = f.text(f.opens())
		asked[i] = f.prompt(&answers[i])
	}
	if err := u.run(ctx, asked...); err != nil {
		return err
	}
	for i, f := range fields {
		// A form that loses its input ends without checking.
		if err := f.check(answers[i]); err != nil {
			return err
		}
		if err := f.answer(answers[i], into); err != nil {
			return err
		}
		if answers[i] != f.text(f.opens()) {
			u.Notef("%s: %s", util.SanitizeTerminalLine(f.label()), util.SanitizeTerminalLine(f.shown(answers[i])))
		}
	}
	return nil
}

func (f Field) prompt(answer *string) huh.Field {
	desc := util.SanitizeTerminal(f.Description)
	of := f.Options
	if f.Kind == KindBool {
		of = []Option{{Value: "true", Label: "Yes"}, {Value: "false", Label: "No"}}
	}
	switch {
	case len(of) > 0:
		if !f.Required && *answer == "" {
			of = append([]Option{{Label: "Not set"}}, of...)
		}
		return huh.NewSelect[string]().Title(f.title()).Description(desc).Options(options(of)...).
			Height(min(len(of)+2, listHeight)).Value(answer)
	case f.Kind == KindList:
		return huh.NewText().Lines(3).Title(f.title()).Description(strings.TrimSpace(desc + "\nOne a line.")).Validate(f.check).Value(answer)
	case f.Kind == KindObject:
		return huh.NewText().Lines(3).Title(f.title()).Description(desc).EditorExtension("yaml").Validate(f.check).Value(answer)
	default:
		return huh.NewInput().Title(f.title()).Description(desc).Password(f.Secret).Suggestions(f.Suggest).Validate(f.check).Value(answer)
	}
}

func (f Field) check(s string) error {
	if s == "" {
		if f.Required {
			return fmt.Errorf("%s is required", f.Name)
		}
		return nil
	}
	_, err := f.Parse(s)
	return err
}

// text is v as it is typed.
func (f Field) text(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	}
	if l, ok := v.([]any); ok && f.Kind == KindList {
		lines := make([]string, len(l))
		for i, item := range l {
			lines[i] = Field{Kind: f.Items}.text(item)
		}
		return strings.Join(lines, "\n")
	}
	if f.Kind == KindObject {
		b, _ := yaml.Marshal(v)
		return string(b)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// Parse reads what was typed, or given with --set, as the field's kind. A string stays as it is written, so 07 keeps its
// zero.
func (f Field) Parse(s string) (any, error) {
	v, err := f.parse(s)
	if err == nil && f.Check != nil {
		err = f.Check(v)
	}
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (f Field) parse(s string) (any, error) {
	if len(f.Options) > 0 && !slices.ContainsFunc(f.Options, func(o Option) bool { return o.Value == s }) {
		return nil, fmt.Errorf("%s must be one of %s", f.Name, strings.Join(values(f.Options), ", "))
	}
	switch f.Kind {
	case KindInteger:
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s must be a whole number", f.Name)
		}
		return n, nil
	case KindNumber:
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n, nil
		}
		n, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
			return nil, fmt.Errorf("%s must be a number", f.Name)
		}
		return n, nil
	case KindBool:
		switch s {
		case "true":
			return true, nil
		case "false":
			return false, nil
		}
		return nil, fmt.Errorf("%s must be true or false", f.Name)
	case KindObject:
		var v any
		if err := yaml.Unmarshal([]byte(s), &v); err != nil {
			return nil, fmt.Errorf("%s is not YAML: %w", f.Name, err)
		}
		switch v.(type) {
		case map[string]any, []any:
			return v, nil
		}
		return nil, fmt.Errorf("%s must be a map or a list", f.Name)
	case KindList:
		item := Field{Name: f.Name, Kind: f.Items, Pattern: f.Pattern}
		list := []any{}
		for line := range strings.Lines(s) {
			if line = strings.TrimSpace(line); line == "" {
				continue
			}
			v, err := item.Parse(line)
			if err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		return list, nil
	case KindString:
	}
	if f.Pattern != "" {
		re, err := regexp.Compile(f.Pattern)
		if err == nil && !re.MatchString(s) {
			return nil, fmt.Errorf("%s must match %s", f.Name, f.Pattern)
		}
	}
	return s, nil
}

func values(of []Option) []string {
	out := make([]string, len(of))
	for i, o := range of {
		out[i] = o.Value
	}
	return out
}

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
	"fmt"
	"regexp"
	"strconv"
	"unicode/utf16"

	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// Input is the state a form is evaluated in.
type Input struct {
	// Values are the form's current values.
	Values Values `json:"values,omitempty"`
	// Advanced says the Advanced switch is on.
	Advanced bool `json:"advanced,omitempty"`
	// Mode is new or edit; empty reads as new.
	Mode Mode `json:"mode,omitempty"`
	// Deployed says whether what is edited has been deployed; nil is unknown.
	Deployed *bool `json:"deployed,omitempty"`
	// Stored are the values the form opened with, which immutable fields lock to.
	Stored Values `json:"stored,omitempty"`
	// Parent is the enclosing form's scope, for a nested form's "../" conditions.
	Parent *Scope `json:"-"`
}

// Field is one top-level parameter of an evaluated form.
type Field struct {
	JSONKey string `json:"jsonKey"`
	// Shown says the form draws it: its conditions hold and Advanced does not fold it.
	Shown bool `json:"shown"`
	// Tab is the tab it sits in, when the form has tabs.
	Tab string `json:"tab"`
	// Locked says it cannot change: an immutable parameter already deployed.
	Locked bool `json:"locked,omitempty"`
	// Required says it must be filled in.
	Required bool `json:"required,omitempty"`
	// Errors are what a save would refuse it for, checked only when shown.
	Errors []string `json:"errors,omitempty"`
}

// Result is an evaluated form.
type Result struct {
	// Fields are the parameters that are not disabled, in schema order.
	Fields []Field `json:"fields"`
	// Tabs are the tabs a top-level form draws; none for fewer than two.
	Tabs []Tab `json:"tabs,omitempty"`
	// HasAdvanced says a field the Advanced switch folds is there to fold.
	HasAdvanced bool `json:"hasAdvanced,omitempty"`
	// Values are what the form submits.
	Values Values `json:"values"`
}

// Evaluate works out a form for its current values. A nested form (a group's
// sub-parameters) is evaluated on its own, with Parent set to the outer scope.
// A field needing an addon that is not enabled is the caller's to lock: this
// package does not know which addons are.
func Evaluate(ui schema.UISchema, in Input) Result {
	scope := &Scope{Schema: ui, Values: in.Values, Parent: in.Parent}
	mode := in.Mode
	if mode == "" {
		mode = ModeNew
	}
	res := Result{Values: VisibleValues(ui, in.Values, scope.Read)}
	var shown schema.UISchema
	for _, p := range ui {
		if disabled(p) {
			continue
		}
		holds := ConditionsHold(p.Conditions, scope.Read)
		if p.Style != nil && p.Style.Advanced && holds {
			res.HasAdvanced = true
		}
		f := Field{
			JSONKey:  p.JSONKey,
			Shown:    holds && !HidesAsAdvanced(p, in.Advanced),
			Tab:      TabOf(p),
			Locked:   ImmutableLocked(p, mode, in.Deployed, in.Stored),
			Required: p.Validate != nil && p.Validate.Required,
		}
		if f.Shown {
			shown = append(shown, p)
			f.Errors = Check(p, in.Values[p.JSONKey])
		}
		res.Fields = append(res.Fields, f)
	}
	if in.Parent == nil {
		res.Tabs = Tabs(shown)
	}
	return res
}

// Check lists what a save would refuse a value for, in this order: required,
// min, max, minLength, maxLength, pattern. An empty value (unset, null, "" or
// an empty list) is refused only when required, and checked no further.
func Check(p *schema.UIParameter, value any) []string {
	v := p.Validate
	if v == nil {
		return nil
	}
	if empty(value) {
		if v.Required {
			return []string{"This field is required."}
		}
		return nil
	}
	msg := func(def string) string {
		if v.Message != "" {
			return v.Message
		}
		return def
	}
	var errs []string
	if n, ok := number(value); ok {
		if v.Min != nil && n < *v.Min {
			errs = append(errs, msg("Enter a number greater than "+jsNumber(*v.Min)))
		}
		if v.Max != nil && n > *v.Max {
			errs = append(errs, msg("Enter a number less than "+jsNumber(*v.Max)))
		}
	}
	if l, ok := length(value); ok {
		if v.MinLength > 0 && uint64(l) < v.MinLength {
			errs = append(errs, msg(fmt.Sprintf("Enter a minimum of %d characters.", v.MinLength)))
		}
		if v.MaxLength != nil && uint64(l) > *v.MaxLength {
			errs = append(errs, msg(fmt.Sprintf("Enter a maximum of %d characters.", *v.MaxLength)))
		}
	}
	if s, ok := value.(string); ok && v.Pattern != "" {
		if re, err := regexp.Compile(v.Pattern); err == nil && !re.MatchString(s) {
			errs = append(errs, msg("Please enter a value that conforms to the specification. "+v.Pattern))
		}
	}
	return errs
}

func empty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case []any:
		return len(x) == 0
	}
	return false
}

// length is a string's length as JavaScript counts it (UTF-16 code units), or a list's.
func length(v any) (int, bool) {
	switch x := v.(type) {
	case string:
		return len(utf16.Encode([]rune(x))), true
	case []any:
		return len(x), true
	}
	return 0, false
}

// jsNumber writes a number as JavaScript does in a string.
func jsNumber(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

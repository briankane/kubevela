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

	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// A parameter that is one of several structs, with +ui:oneOf, is filled in as
// a choice of sub-form: one option per branch (its SubParameterGroupOption),
// then only the fields of the chosen branch.

// SplitOptions puts the common options first and the rarer (advanced) ones,
// offered behind "More", after them.
func SplitOptions(options []schema.GroupOption) (common, more []schema.GroupOption) {
	for _, o := range options {
		if o.Advanced {
			more = append(more, o)
		} else {
			common = append(common, o)
		}
	}
	return common, more
}

// ChosenOption is the option a value was written for: the one holding the most
// of its fields, less half a point for each field it lacks, and among equals
// the first. An empty value starts on the first common option. ok is false
// when there are no options.
func ChosenOption(options []schema.GroupOption, value Values) (chosen schema.GroupOption, ok bool) {
	common, more := SplitOptions(options)
	ordered := slices.Concat(common, more)
	if len(ordered) == 0 {
		return schema.GroupOption{}, false
	}
	chosen, best := ordered[0], 0.0
	if len(value) == 0 {
		return chosen, true
	}
	for _, o := range ordered {
		score := 0.0
		for k := range value {
			if slices.Contains(o.Keys, k) {
				score++
			} else {
				score -= 0.5
			}
		}
		if score > best {
			chosen, best = o, score
		}
	}
	return chosen, true
}

// KeepForOption is a value as a newly chosen option takes it: only the fields
// that option has.
func KeepForOption(value Values, option schema.GroupOption) Values {
	out := Values{}
	for k, v := range value {
		if slices.Contains(option.Keys, k) {
			out[k] = v
		}
	}
	return out
}

// OptionParams are the fields an option shows, in its order. A field no other
// option has is what makes it this option, so it is required here, though the
// union of the branches has it optional. Options are told apart by label;
// params is not changed.
func OptionParams(params schema.UISchema, option schema.GroupOption, options []schema.GroupOption) schema.UISchema {
	own := func(k string) bool {
		for _, o := range options {
			if o.Label != option.Label && slices.Contains(o.Keys, k) {
				return false
			}
		}
		return true
	}
	var out schema.UISchema
	for _, k := range option.Keys {
		i := slices.IndexFunc(params, func(p *schema.UIParameter) bool { return p.JSONKey == k })
		if i < 0 {
			continue
		}
		p := params[i]
		if own(k) {
			cp := *p
			v := schema.Validate{}
			if p.Validate != nil {
				v = *p.Validate
			}
			v.Required = true
			cp.Validate = &v
			p = &cp
		}
		out = append(out, p)
	}
	return out
}

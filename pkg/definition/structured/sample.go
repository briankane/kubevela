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

package structured

import (
	"encoding/json"

	"cuelang.org/go/cue"
)

// maxVariants bounds the variants tried of one parameter.
const maxVariants = 32

// sample is a concrete value of type t, as JSON: its default, or a value
// tried against it that it accepts. A check pass sets a parameter to one, as
// a user would: a type alone is not set to CUE (int != _|_ is false), so
// only a concrete value opens a condition on a parameter's presence. Full,
// a struct's optional fields are set too, each where the type accepts it, and
// every bool is true, so what a switch adds is there for variants to reach.
func sample(t cue.Value, depth int, full bool) (any, bool) {
	if depth > 6 {
		return nil, false
	}
	if full && t.IncompleteKind() == cue.BoolKind && accepts(t, true) {
		return true, true
	}
	// An open list is concrete to CUE, and a disjunction defaulting to []:
	// none of them opens a loop over it.
	if d, ok := t.Default(); ok && d.IsConcrete() && !isEmptyList(d) {
		var x any
		if d.Decode(&x) == nil && accepts(t, x) {
			return x, true
		}
	}
	for _, a := range disjuncts(t, 0) {
		if x, ok := sample(a, depth+1, full); ok && !emptyList(x) && accepts(t, x) {
			return x, true
		}
	}
	if t.IsConcrete() && !isEmptyList(t) {
		var x any
		if t.Decode(&x) == nil {
			return x, true
		}
	}
	var candidates []any
	switch t.IncompleteKind() {
	case cue.StringKind:
		candidates = []any{"sample", "a", "x", "1", "default", "http://sample", "/"}
	case cue.IntKind, cue.NumberKind:
		candidates = []any{1, 80, 0, 1024, 65535}
	case cue.FloatKind:
		candidates = []any{1.5, 0.5}
	case cue.BoolKind:
		candidates = []any{true, false}
	case cue.ListKind:
		if e, ok := sample(t.LookupPath(cue.MakePath(cue.AnyIndex)), depth+1, full); ok && accepts(t, []any{e}) {
			return []any{e}, true
		}
		candidates = []any{[]any{}}
	case cue.StructKind:
		out := map[string]any{}
		it, err := t.Fields(cue.Optional(true))
		if err != nil {
			return nil, false
		}
		type field struct {
			name string
			v    cue.Value
		}
		var optional []field
		for it.Next() {
			name := it.Selector().Unquoted()
			if it.IsOptional() {
				optional = append(optional, field{name, it.Value()})
				continue
			}
			if x, ok := sample(it.Value(), depth+1, full); ok {
				out[name] = x
			}
		}
		if !accepts(t, out) {
			return nil, false
		}
		if full {
			for _, f := range optional {
				if x, ok := sample(f.v, depth+1, full); ok {
					out[f.name] = x
					if !accepts(t, out) {
						delete(out, f.name)
					}
				}
			}
		}
		return out, true
	}
	for _, c := range candidates {
		if accepts(t, c) {
			return c, true
		}
	}
	return nil, false
}

// variants are the values of type t that differ from x, a full sample of it,
// in one choice: another alternative of a disjunction, the other bool, at x
// or at any field or element within it. A pass with each opens a condition
// on a parameter's value, such as exposeType == "NodePort".
func variants(t cue.Value, x any, depth int) []any {
	if depth > 6 {
		return nil
	}
	var out []any
	add := func(v any) {
		if len(out) < maxVariants && accepts(t, v) && !same(v, x) {
			out = append(out, v)
		}
	}
	for _, a := range disjuncts(t, 0) {
		if v, ok := sample(a, depth+1, true); ok {
			add(v)
		}
	}
	switch x := x.(type) {
	case bool:
		add(!x)
	case []any:
		if len(x) > 0 {
			for _, v := range variants(t.LookupPath(cue.MakePath(cue.AnyIndex)), x[0], depth+1) {
				add([]any{v})
			}
		}
	case map[string]any:
		it, err := t.Fields(cue.Optional(true))
		if err != nil {
			break
		}
		for it.Next() {
			name := it.Selector().Unquoted()
			fx, ok := x[name]
			if !ok {
				continue
			}
			for _, v := range variants(it.Value(), fx, depth+1) {
				c := make(map[string]any, len(x))
				for k, e := range x {
					c[k] = e
				}
				c[name] = v
				add(c)
			}
		}
	}
	return out
}

// disjuncts are the alternatives of t, a disjunction, or of the disjunction
// it is a conjunct with, as a parameter's type is with the schema's _.
func disjuncts(t cue.Value, depth int) []cue.Value {
	if depth > 4 {
		return nil
	}
	switch op, args := cue.Dereference(t).Expr(); op {
	case cue.OrOp:
		return args
	case cue.AndOp:
		for _, a := range args {
			if d := disjuncts(a, depth+1); len(d) > 0 {
				return d
			}
		}
	}
	return nil
}

func isEmptyList(v cue.Value) bool {
	var x []any
	return v.IncompleteKind() == cue.ListKind && v.Decode(&x) == nil && len(x) == 0
}

func emptyList(x any) bool {
	l, ok := x.([]any)
	return ok && len(l) == 0
}

func accepts(t cue.Value, x any) bool {
	return t.Unify(t.Context().Encode(x)).Validate(cue.Concrete(true)) == nil
}

func same(a, b any) bool {
	x, errA := json.Marshal(a)
	y, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(x) == string(y)
}

// samples are the values a check pass sets parameters to, as JSON.
type samples struct {
	// min is each parameter at its smallest sample, full with its optional
	// fields set too.
	min, full map[string]string
	// variants are each parameter's other choices, from its full sample.
	variants map[string][]string
}

// sampleParams samples each parameter of type typeOf(name).
func sampleParams(params []Param, typeOf func(string) cue.Value) samples {
	s := samples{min: map[string]string{}, full: map[string]string{}, variants: map[string][]string{}}
	for _, p := range params {
		t := typeOf(p.Name)
		if j, ok := sampleJSON(t, false); ok {
			s.min[p.Name] = j
		}
		if j, ok := sampleJSON(t, true); ok {
			s.full[p.Name] = j
		}
		if x, ok := sample(t, 0, true); ok {
			for _, v := range variants(t, x, 0) {
				if bs, err := json.Marshal(v); err == nil {
					s.variants[p.Name] = append(s.variants[p.Name], string(bs))
				}
			}
		}
	}
	return s
}

// sampleJSON is sample as JSON. A list with no concrete sample is one
// element of its type, which still opens a loop over it.
func sampleJSON(t cue.Value, full bool) (string, bool) {
	x, ok := sample(t, 0, full)
	if !ok || (t.IncompleteKind() == cue.ListKind && len(x.([]any)) == 0) {
		if t.IncompleteKind() == cue.ListKind {
			return "[_]", true
		}
		return "", false
	}
	bs, err := json.Marshal(x)
	return string(bs), err == nil
}

// SampleInputs are values a user might set for t: the minimal sample, the
// full one, and each variant, as JSON.
func SampleInputs(t cue.Value) []string {
	var out []string
	seen := map[string]bool{}
	add := func(x any) {
		bs, err := json.Marshal(x)
		if err == nil && !seen[string(bs)] {
			seen[string(bs)] = true
			out = append(out, string(bs))
		}
	}
	if x, ok := sample(t, 0, false); ok {
		add(x)
	}
	if x, ok := sample(t, 0, true); ok {
		add(x)
		for _, v := range variants(t, x, 0) {
			add(v)
		}
	}
	return out
}

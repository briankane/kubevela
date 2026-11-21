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

// sample is a concrete value of type t, as JSON: its default, or a value
// tried against it that it accepts. A check pass sets a parameter to one, as
// a user would: a type alone is not set to CUE (int != _|_ is false), so
// only a concrete value opens a condition on a parameter's presence.
func sample(t cue.Value, depth int) (any, bool) {
	if depth > 6 {
		return nil, false
	}
	accepts := func(x any) bool {
		return t.Unify(t.Context().Encode(x)).Validate(cue.Concrete(true)) == nil
	}
	if d, ok := t.Default(); ok && d.IsConcrete() {
		var x any
		if d.Decode(&x) == nil && accepts(x) {
			return x, true
		}
	}
	if op, args := t.Expr(); op == cue.OrOp {
		for _, a := range args {
			if x, ok := sample(a, depth+1); ok && accepts(x) {
				return x, true
			}
		}
	}
	if t.IsConcrete() {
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
		if e, ok := sample(t.LookupPath(cue.MakePath(cue.AnyIndex)), depth+1); ok && accepts([]any{e}) {
			return []any{e}, true
		}
		candidates = []any{[]any{}}
	case cue.StructKind:
		out := map[string]any{}
		it, err := t.Fields()
		if err == nil {
			for it.Next() {
				if x, ok := sample(it.Value(), depth+1); ok {
					out[it.Selector().Unquoted()] = x
				}
			}
		}
		if accepts(out) {
			return out, true
		}
		return nil, false
	}
	for _, c := range candidates {
		if accepts(c) {
			return c, true
		}
	}
	return nil, false
}

// sampleJSON is sample as JSON. A list with no concrete sample is one
// element of its type, which still opens a loop over it.
func sampleJSON(t cue.Value) (string, bool) {
	x, ok := sample(t, 0)
	if !ok || (t.IncompleteKind() == cue.ListKind && len(x.([]any)) == 0) {
		if t.IncompleteKind() == cue.ListKind {
			return "[_]", true
		}
		return "", false
	}
	bs, err := json.Marshal(x)
	return string(bs), err == nil
}

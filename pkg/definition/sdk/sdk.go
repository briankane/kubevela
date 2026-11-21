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

// Package sdk writes Definitions 2.0 in Go. The types in types_gen.go are
// generated from the vela/definition schema; this file is the few helpers
// they need. Logic stays CUE: Cue and Param are CUE expressions, published
// as {"$cue": source} for the engine to read.
package sdk

import (
	"encoding/json"
	"go/token"
	"strconv"
)

// Cue is CUE source, an expression or a type.
type Cue string

// MarshalJSON publishes c as {"$cue": source}.
func (c Cue) MarshalJSON() ([]byte, error) { return json.Marshal(map[string]string{"$cue": string(c)}) }

// IsZero is whether c is unset.
func (c Cue) IsZero() bool { return c == "" }

// Expr is a literal T or a CUE expression of type T.
type Expr[T any] struct {
	lit *T
	cue Cue
}

// Lit is the literal v.
func Lit[T any](v T) Expr[T] { return Expr[T]{lit: &v} }

// E is the CUE expression c.
func E[T any](c Cue) Expr[T] { return Expr[T]{cue: c} }

// Any is the literal v where any type is taken, such as a default.
func Any(v any) Expr[any] { return Expr[any]{lit: &v} }

// IsZero is whether e is unset.
func (e Expr[T]) IsZero() bool { return e.lit == nil && e.cue == "" }

// MarshalJSON publishes the literal, or the expression as {"$cue": source}.
func (e Expr[T]) MarshalJSON() ([]byte, error) {
	if e.cue != "" {
		return e.cue.MarshalJSON()
	}
	return json.Marshal(e.lit)
}

// Param reads a parameter's value.
func Param(name string) Cue {
	if token.IsIdentifier(name) {
		return Cue("params." + name + ".value")
	}
	return Cue("params[" + strconv.Quote(name) + "].value")
}

// IsSet is whether c has a value.
func IsSet(c Cue) Cue { return c + " != _|_" }

// When is the key of fields present when c holds.
func When(c Cue) string { return "$if " + string(c) }

// Ctx is the render context.
var Ctx = struct{ Name, Namespace, AppName, Output Cue }{
	Name: "context.name", Namespace: "context.namespace", AppName: "context.appName", Output: "context.output",
}

// Obj and List build resources.
type (
	Obj  = map[string]any
	List = []any
)

// File is what a definition shares with others: imports and CUE pieces.
type File struct {
	Imports []string
	Prelude string
}

// Publish is the document the engine reads a definition of a kind from.
func Publish(kind, name string, spec any, f File) ([]byte, error) {
	s, err := json.Marshal(spec)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Kind    string          `json:"kind"`
		Name    string          `json:"name"`
		Imports []string        `json:"imports,omitempty"`
		Prelude string          `json:"prelude,omitempty"`
		Spec    json.RawMessage `json:"spec"`
	}{kind, name, f.Imports, f.Prelude, s})
}

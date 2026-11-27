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

package sdk

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
)

// Loop is a list or an object built from a callback run once for each
// element of a value: ListFor, ListForKV, ObjFor or ObjForKV. A callback
// returning OnlyIf(c, x) adds x only where c holds; LetIn and ThenFor carry
// on the same loop.
type Loop struct {
	obj     bool
	clauses []string
	body    any
}

// ListFor is the list of what fn gives for each element v of src.
func ListFor(src any, fn func(v Dyn) any) Loop {
	v := loopVar("v")
	return newLoop(false, "for "+v.path+" in "+cueOf(src), fn(v))
}

// ListForKV is the list of what fn gives for each index or key k and element
// v of src.
func ListForKV(src any, fn func(k, v Dyn) any) Loop {
	k, v := loopVar("k"), loopVar("v")
	return newLoop(false, "for "+k.path+", "+v.path+" in "+cueOf(src), fn(k, v))
}

// ObjFor is the object of the fields fn gives for each element v of src.
func ObjFor(src any, fn func(v Dyn) any) Loop {
	v := loopVar("v")
	return newLoop(true, "for "+v.path+" in "+cueOf(src), fn(v))
}

// ObjForKV is the object of the fields fn gives for each key or index k
// and element v of src.
func ObjForKV(src any, fn func(k, v Dyn) any) Loop {
	k, v := loopVar("k"), loopVar("v")
	return newLoop(true, "for "+k.path+", "+v.path+" in "+cueOf(src), fn(k, v))
}

// OnlyIf is v, present only when cond holds: an element of a list or a
// loop's, or a field's value.
func OnlyIf(cond, v any) Val[any] { return when[any]{cond: cueOf(cond), v: v} }

// LetIn is what fn gives for x, a value fn reads as often as it likes.
// Returned from a loop's callback, it is worked out once each time round.
func LetIn(x any, fn func(x Dyn) any) any {
	n := loopVar("x")
	return letIn{clause: "let " + n.path + " = " + cueOf(x), body: fn(n)}
}

// ThenFor, returned from a loop's callback, loops again within the same
// loop: what fn gives for each element v of src joins the enclosing list or
// object directly, not as a list or object of its own.
func ThenFor(src any, fn func(v Dyn) any) any {
	v := loopVar("v")
	return letIn{clause: "for " + v.path + " in " + cueOf(src), body: fn(v)}
}

// ThenForKV is ThenFor with each key or index k as well.
func ThenForKV(src any, fn func(k, v Dyn) any) any {
	k, v := loopVar("k"), loopVar("v")
	return letIn{clause: "for " + k.path + ", " + v.path + " in " + cueOf(src), body: fn(k, v)}
}

// letIn is a clause carrying on a loop: a let or a further for.
type letIn struct {
	clause string
	body   any
}

func newLoop(obj bool, clause string, body any) Loop {
	l := Loop{obj: obj, clauses: []string{clause}}
	for {
		switch b := body.(type) {
		case when[any]:
			l.clauses = append(l.clauses, "if "+b.cond)
			body = b.v
			continue
		case letIn:
			l.clauses = append(l.clauses, b.clause)
			body = b.body
			continue
		}
		break
	}
	l.body = body
	return l
}

// element is the loop as one element of a list.
func (l Loop) element() Obj { return Obj{{"$list " + strings.Join(l.clauses, " "), l.body}} }

// MarshalJSON writes the loop: a list of its one element, or an object of
// its one comprehension.
func (l Loop) MarshalJSON() ([]byte, error) {
	if l.obj {
		return Obj{{"$" + strings.Join(l.clauses, " "), l.body}}.MarshalJSON()
	}
	return Arr{l}.MarshalJSON()
}

// MarshalJSON writes a let or for outside a loop: the value, worked out
// once.
func (l letIn) MarshalJSON() ([]byte, error) {
	return newLoop(false, l.clause, l.body).MarshalJSON()
}

// loopElement is whether x is a list's element only a document carries.
func loopElement(x any) bool {
	switch x.(type) {
	case Loop, when[any]:
		return true
	}
	return false
}

// listElement is x as a list's element: a loop or a conditional value is a
// comprehension, anything else itself.
func listElement(x any) any {
	switch e := x.(type) {
	case Loop:
		if !e.obj {
			return e.element()
		}
	case when[any]:
		// OnlyIf of a loop is the loop, under the condition first.
		if inner, ok := listElement(e.v).(Obj); ok && isComprehension(inner) {
			return Obj{{"$list if " + e.cond + " " + strings.TrimPrefix(inner[0][0].(string), "$list "), inner[0][1]}}
		}
		return Obj{{"$list if " + e.cond, e.v}}
	}
	return x
}

func isComprehension(o Obj) bool {
	k, ok := o[0][0].(string)
	return len(o) == 1 && ok && strings.HasPrefix(k, "$list ")
}

var loopVars atomic.Int64

// loopVar is a variable of a loop, named once the document is whole, as
// nameLoopVars names it.
func loopVar(kind string) Dyn {
	return Dyn{path: "~~" + kind + strconv.FormatInt(loopVars.Add(1), 10) + "~~"}
}

var loopVarRE = regexp.MustCompile(`~~([kvx])([0-9]+)~~`)

// nameLoopVars names each loop variable in doc by its kind and the order it
// first appears in: v1, v2, k1. A document's names then depend on it alone.
func nameLoopVars(doc []byte) []byte {
	names := map[string]string{}
	count := map[string]int{}
	return loopVarRE.ReplaceAllFunc(doc, func(m []byte) []byte {
		if n, ok := names[string(m)]; ok {
			return []byte(n)
		}
		kind := string(loopVarRE.FindSubmatch(m)[1])
		count[kind]++
		n := kind + strconv.Itoa(count[kind])
		names[string(m)] = n
		return []byte(n)
	})
}

var _ json.Marshaler = Loop{}

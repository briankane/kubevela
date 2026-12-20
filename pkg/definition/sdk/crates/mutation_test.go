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

package crates_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// mutation is one change to a crate document, at a path.
type mutation struct {
	path string
	doc  []byte
}

// node is a JSON value that keeps its object keys in the order written: a
// definition's parameters are declared in the order of its params object.
type node struct {
	keys []string
	obj  map[string]*node
	list []*node
	leaf any
	kind byte // 'o' object, 'l' list, 's' scalar
}

func decodeNode(dec *json.Decoder) (*node, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch d := tok.(type) {
	case json.Delim:
		if d == '{' {
			n := &node{kind: 'o', obj: map[string]*node{}}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v, err := decodeNode(dec)
				if err != nil {
					return nil, err
				}
				k := kt.(string)
				n.keys = append(n.keys, k)
				n.obj[k] = v
			}
			_, err := dec.Token()
			return n, err
		}
		n := &node{kind: 'l'}
		for dec.More() {
			v, err := decodeNode(dec)
			if err != nil {
				return nil, err
			}
			n.list = append(n.list, v)
		}
		_, err := dec.Token()
		return n, err
	}
	return &node{kind: 's', leaf: tok}, nil
}

func (n *node) encode(b *bytes.Buffer) {
	switch n.kind {
	case 'o':
		b.WriteByte('{')
		for i, k := range n.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			b.Write(kb)
			b.WriteByte(':')
			n.obj[k].encode(b)
		}
		b.WriteByte('}')
	case 'l':
		b.WriteByte('[')
		for i, e := range n.list {
			if i > 0 {
				b.WriteByte(',')
			}
			e.encode(b)
		}
		b.WriteByte(']')
	default:
		vb, _ := json.Marshal(n.leaf)
		b.Write(vb)
	}
}

// mutations are doc with each leaf changed in turn (a string extended, a
// number nudged, a bool flipped, a null set) and each key and list item
// dropped in turn, every other key left where it was.
func mutations(t *testing.T, doc []byte) []mutation {
	parse := func() *node {
		dec := json.NewDecoder(bytes.NewReader(doc))
		dec.UseNumber()
		n, err := decodeNode(dec)
		require.NoError(t, err)
		return n
	}
	var out []mutation
	// edit applies f to the node at steps in a fresh copy of doc; f returns
	// false to drop it.
	edit := func(path string, steps []any, f func(*node) bool) {
		root := parse()
		parent, cur := (*node)(nil), root
		for _, s := range steps {
			parent = cur
			switch x := s.(type) {
			case string:
				cur = cur.obj[x]
			case int:
				cur = cur.list[x]
			}
		}
		if !f(cur) {
			switch x := steps[len(steps)-1].(type) {
			case string:
				delete(parent.obj, x)
				for i, k := range parent.keys {
					if k == x {
						parent.keys = append(parent.keys[:i:i], parent.keys[i+1:]...)
						break
					}
				}
			case int:
				parent.list = append(parent.list[:x:x], parent.list[x+1:]...)
			}
		}
		var b bytes.Buffer
		root.encode(&b)
		out = append(out, mutation{path, b.Bytes()})
	}
	var inherited, hubDefault func(steps []any, n *node) bool
	var walk func(n *node, steps []any, path string)
	walk = func(n *node, steps []any, path string) {
		st := append([]any(nil), steps...)
		if len(st) > 0 {
			name := " drop"
			if n.empty() {
				name = " drop-empty"
			} else if inherited(st, n) {
				name = " drop-inherited"
			} else if hubDefault(st, n) {
				name = " drop-default"
			}
			edit(path+name, st, func(*node) bool { return false })
		}
		switch n.kind {
		case 'o':
			if len(n.keys) > 1 {
				edit(path+" reorder", st, func(c *node) bool {
					c.keys[0], c.keys[1] = c.keys[1], c.keys[0]
					return true
				})
			}
			for _, k := range n.keys {
				walk(n.obj[k], append(append([]any(nil), steps...), k), path+"/"+k)
			}
		case 'l':
			for i, e := range n.list {
				walk(e, append(append([]any(nil), steps...), i), fmt.Sprintf("%s[%d]", path, i))
			}
		default:
			edit(path+" edit", st, func(c *node) bool {
				switch v := c.leaf.(type) {
				case string:
					c.leaf = v + "x"
				case json.Number:
					f, _ := v.Float64()
					c.leaf = f + 1
				case bool:
					c.leaf = !v
				case nil:
					c.leaf = "x"
				}
				return true
			})
		}
	}
	root := parse()
	// inherited is a line's placement the same as the crate's, which the
	// line takes when it sets none.
	inherited = func(steps []any, n *node) bool {
		crateP := root.obj["placement"]
		return len(steps) == 3 && steps[0] == "lines" && steps[2] == "placement" && crateP != nil && n.kind == 's' && n.leaf == crateP.leaf
	}
	// hubDefault is a placement of hub where leaving it out also means hub:
	// the crate's, or a line's when the crate's is hub or unset.
	hubDefault = func(steps []any, n *node) bool {
		if n.kind != 's' || n.leaf != "hub" || steps[len(steps)-1] != "placement" {
			return false
		}
		crateP := root.obj["placement"]
		return len(steps) == 1 || len(steps) == 3 && steps[0] == "lines" && (crateP == nil || crateP.leaf == "hub")
	}
	walk(root, nil, "")
	return out
}

// empty is a null, an empty string, object or list.
func (n *node) empty() bool {
	switch n.kind {
	case 'o':
		return len(n.keys) == 0
	case 'l':
		return len(n.list) == 0
	}
	return n.leaf == nil || n.leaf == ""
}

// allLinesOn is doc with every line enabled, so a line that is off installs
// and can be compared.
func allLinesOn(t *testing.T, doc []byte) []byte {
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.UseNumber()
	root, err := decodeNode(dec)
	require.NoError(t, err)
	if lines := root.obj["lines"]; lines != nil && lines.kind == 'l' {
		for _, l := range lines.list {
			if l.kind == 'o' && l.obj["enabled"] != nil {
				l.obj["enabled"] = &node{kind: 's', leaf: true}
			}
		}
	}
	var b bytes.Buffer
	root.encode(&b)
	return b.Bytes()
}

// failT is a require.TestingT whose failure stops the call it is passed to.
type failT struct{ msg string }

func (f *failT) Errorf(format string, args ...any) { f.msg = fmt.Sprintf(format, args...) }
func (f *failT) FailNow()                          { panic(f) }

// tryRendered is rendered, with a document that does not read or render as
// an error.
func tryRendered(doc []byte) (out string, err error) {
	ft := &failT{}
	defer func() {
		if r := recover(); r != nil {
			if r != ft {
				err = fmt.Errorf("panic: %v", r)
				return
			}
			err = fmt.Errorf("%s", ft.msg)
		}
	}()
	return rendered(ft, doc), nil
}

// equivalentMutation is a change that leaves a crate as it was: an empty
// field left out, a line's placement left to the crate's, a placement of hub,
// the default, left out, or the order of an object's keys anywhere but a
// definition's parameters.
func equivalentMutation(path string) bool {
	switch {
	case strings.HasSuffix(path, " drop-empty"), strings.HasSuffix(path, " drop-inherited"), strings.HasSuffix(path, " drop-default"):
		return true
	case strings.HasSuffix(path, " reorder"):
		return !strings.HasSuffix(path, "/params reorder")
	}
	return false
}

// Every change to a converted crate's document is noticed: it is refused, or
// it installs differently from the crate it came from. A change that
// installs the same would pass every check that compares installs, so the
// only ones allowed are those that mean the same crate.
func TestCrateChecksCatchMutations(t *testing.T) {
	if os.Getenv("VELA_CRATE_MUTATION_TESTS") == "" {
		t.Skip("set VELA_CRATE_MUTATION_TESTS=1: renders every mutation of every converted crate")
	}
	cases := treeCases(t)
	docs := goCrates(t, cases)
	total, refused, survived := 0, 0, map[string][]string{}
	blind := map[string][]string{}
	for _, c := range cases {
		doc := docs[c.key]
		want, wantOn := rendered(t, doc), rendered(t, allLinesOn(t, doc))
		shape := installShape(t, doc)
		for _, m := range mutations(t, doc) {
			total++
			got, err := tryRendered(m.doc)
			if err != nil {
				refused++
				continue
			}
			if got == want && !strings.Contains(m.path, "/enabled ") {
				// A line that is off installs nothing, so it is compared on.
				if gotOn, err := tryRendered(allLinesOn(t, m.doc)); err != nil || gotOn != wantOn {
					continue
				}
			}
			if got == want {
				if !equivalentMutation(m.path) {
					survived[c.key] = append(survived[c.key], m.path)
				}
				continue
			}
			// Outside a definition's spec, the tree check must see it too.
			if !strings.Contains(m.path, "/definitions[") || !strings.Contains(m.path, "/spec") {
				if installShape(t, m.doc) == shape {
					blind[c.key] = append(blind[c.key], m.path)
				}
			}
		}
	}
	t.Logf("%d mutations over %d crates: %d refused", total, len(cases), refused)
	for k, ps := range survived {
		t.Errorf("%s: %d install as before:\n  %s", k, len(ps), strings.Join(ps, "\n  "))
	}
	for k, ps := range blind {
		t.Errorf("%s: %d install differently, unseen by the tree check:\n  %s", k, len(ps), strings.Join(ps, "\n  "))
	}
}

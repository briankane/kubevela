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
	"errors"
	"fmt"
	"strings"
	"sync"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/parser"
)

// marker is one +key=value line of a field's doc comment in the schema.
type marker struct{ key, value string }

// markedField is a field of a role, by its path from the role, and its markers.
type markedField struct {
	path    []string
	markers []marker
}

// slots is the runtime vocabulary a +render marker may name: what the
// controller knows how to use. A schema maps its fields onto these.
var slots = map[string]bool{
	"output": true, "outputs": true, "patch": true, "patchOutputs": true, "errs": true, "legacyErrs": true,
	"health": true, "message": true, "details": true, "kstatus": true, "run": true,
	"#apply": true, "#read": true, "#delete": true,
	"watch": true, "poll": true, "schedule": true, "schema": true, "fire": true,
}

// markerKeys are the markers a schema may carry; usage and reason are the
// documentation markers the context registry shares with parameters.
var markerKeys = map[string]bool{"usage": true, "reason": true, "builtin": true, "kind": true, "context": true, "header": true, "gvk": true, "render": true, "params": true, "parameter": true, "expr": true, "cue": true, "internal": true,
	"template": true, "written": true}

var schemaDefs = sync.OnceValues(func() (map[string]*ast.Field, error) {
	f, err := parser.ParseFile("schema.cue", Schema, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	defs := map[string]*ast.Field{}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.Field); ok && isDefinition(fd.Label) {
			defs[labelName(fd.Label)] = fd
		}
	}
	return defs, nil
})

func markersOf(n ast.Node) ([]marker, error) {
	var out []marker
	for _, cg := range ast.Comments(n) {
		for _, c := range cg.List {
			t := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			if !strings.HasPrefix(t, "+") {
				continue
			}
			k, v, _ := strings.Cut(t[1:], "=")
			if !markerKeys[k] {
				return nil, fmt.Errorf("unknown marker +%s", k)
			}
			if k == "render" && !slots[v] {
				return nil, fmt.Errorf("+render=%s is not a runtime slot", v)
			}
			out = append(out, marker{key: k, value: v})
		}
	}
	return out, nil
}

// knownMarkers are n's markers, skipping any this schema does not define.
func knownMarkers(n ast.Node) []marker {
	var out []marker
	for _, cg := range ast.Comments(n) {
		for _, c := range cg.List {
			t := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			if k, v, _ := strings.Cut(strings.TrimPrefix(t, "+"), "="); strings.HasPrefix(t, "+") && markerKeys[k] {
				out = append(out, marker{key: k, value: v})
			}
		}
	}
	return out
}

// roleContext is the context surface a role's template reads.
func roleContext(role string) (string, error) {
	defs, err := schemaDefs()
	if err != nil {
		return "", err
	}
	ms, err := markersOf(defs[role])
	if err != nil {
		return "", err
	}
	for _, m := range ms {
		if m.key == "context" {
			return m.value, nil
		}
	}
	return "", fmt.Errorf("%s: %w", role, errNoContext)
}

// errNoContext is a role whose schema has no +context marker: it reads no
// context surface.
var errNoContext = errors.New("no +context marker")

// roleMarkers is a role's kind and its marked fields, following embedded and
// referenced schema types.
func roleMarkers(role string) (string, []markedField, error) {
	defs, err := schemaDefs()
	if err != nil {
		return "", nil, err
	}
	rf, ok := defs[role]
	if !ok {
		return "", nil, fmt.Errorf("%s is not a type of %s", role, importPath)
	}
	kind := ""
	ms, err := markersOf(rf)
	if err != nil {
		return "", nil, fmt.Errorf("%s: %w", role, err)
	}
	for _, m := range ms {
		if m.key == "kind" {
			kind = m.value
		}
	}
	if kind == "" {
		return "", nil, fmt.Errorf("%s has no +kind marker", role)
	}
	var fields []markedField
	var walk func(v ast.Expr, path []string, depth int) error
	walk = func(v ast.Expr, path []string, depth int) error {
		if depth > 8 {
			return nil
		}
		switch v := v.(type) {
		case *ast.Ident:
			if d, ok := defs[v.Name]; ok {
				return walk(d.Value, path, depth+1)
			}
		case *ast.BinaryExpr:
			if err := walk(v.X, path, depth); err != nil {
				return err
			}
			return walk(v.Y, path, depth)
		case *ast.StructLit:
			for _, e := range v.Elts {
				switch e := e.(type) {
				case *ast.EmbedDecl:
					if err := walk(e.Expr, path, depth+1); err != nil {
						return err
					}
				case *ast.Field:
					if _, pattern := e.Label.(*ast.ListLit); pattern {
						continue
					}
					p := append(append([]string{}, path...), labelName(e.Label))
					ms, err := markersOf(e)
					if err != nil {
						return fmt.Errorf("%s.%s: %w", role, strings.Join(p, "."), err)
					}
					if len(ms) > 0 {
						fields = append(fields, markedField{path: p, markers: ms})
					}
					if err := walk(e.Value, p, depth+1); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	return kind, fields, walk(rf.Value, nil, 0)
}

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
	"fmt"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// Split returns one file per definition in src, keyed by name, each carrying
// the imports, lets and #definitions it reads. ok is false when src is not
// written against vela/definition.
func Split(src string) (files map[string]string, ok bool, err error) {
	f, err := parser.ParseFile("-", src, parser.ParseComments)
	if err != nil {
		return nil, false, err
	}
	alias := definitionImport(f)
	if alias == "" {
		return nil, false, nil
	}
	var imports []*ast.ImportSpec
	var shared []ast.Decl
	var defs []*ast.Field
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.Package, *ast.CommentGroup, *ast.Attribute:
		case *ast.ImportDecl:
			imports = append(imports, d.Specs...)
		case *ast.LetClause:
			shared = append(shared, d)
		case *ast.Field:
			if isDefinition(d.Label) {
				shared = append(shared, d)
				continue
			}
			defs = append(defs, d)
		default:
			return nil, true, fmt.Errorf("unexpected %T at the top of the file", d)
		}
	}
	files = map[string]string{}
	for _, d := range defs {
		if _, ok := kindOf(d.Value, alias, topDefinitions(shared), nil); !ok {
			return nil, true, fmt.Errorf("%s: not a %s.#Component or %s.#Trait, directly or through a let or #definition", labelName(d.Label), alias, alias)
		}
		decls := closure(shared, []ast.Decl{d})
		specs := usedImports(imports, decls)
		decls = append([]ast.Decl{&ast.ImportDecl{Lparen: token.Blank.Pos(), Specs: specs, Rparen: token.Newline.Pos()}}, decls...)
		bs, err := format.Node(&ast.File{Decls: decls})
		if err != nil {
			return nil, true, err
		}
		files[labelName(d.Label)] = string(bs)
	}
	return files, true, nil
}

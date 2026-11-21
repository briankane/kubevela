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
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// LoadDir reads a directory of vela/definition files compiled together, as
// a CUE package is, and returns each definition as a file of its own.
func LoadDir(dir string) (map[string]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.cue"))
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.cue") {
			continue
		}
		bs, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		files[filepath.Base(p)] = string(bs)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: no .cue files", dir)
	}
	return SplitFiles(files)
}

// SplitFiles merges files, keyed by name, into one scope with CUE's package
// rules and returns each definition as a file of its own. #definitions and
// hidden fields are shared by every file; a let and an import belong to their
// own file, so a let two files declare is renamed in one of them and a
// reference to another file's let is refused.
func SplitFiles(files map[string]string) (map[string]string, error) {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)

	type file struct {
		name string
		ast  *ast.File
		lets map[string]bool
	}
	var parsed []file
	pkg, alias := "", ""
	letOwners := map[string][]string{}
	topNames := map[string]bool{}
	for _, n := range names {
		f, err := parser.ParseFile(n, files[n], parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if p := f.PackageName(); p != "" {
			if pkg != "" && p != pkg {
				return nil, fmt.Errorf("%s: package %s, but other files are package %s", n, p, pkg)
			}
			pkg = p
		}
		if a := definitionImport(f); a != "" {
			if alias != "" && a != alias {
				return nil, fmt.Errorf("%s: imports %s as %s, other files as %s", n, importPath, a, alias)
			}
			alias = a
		}
		lets := map[string]bool{}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.LetClause:
				lets[d.Ident.Name] = true
				letOwners[d.Ident.Name] = append(letOwners[d.Ident.Name], n)
			case *ast.Field:
				topNames[labelName(d.Label)] = true
			}
		}
		parsed = append(parsed, file{name: n, ast: f, lets: lets})
	}
	if alias == "" {
		return nil, fmt.Errorf("no file imports %s", importPath)
	}

	for _, f := range parsed {
		for ref := range references(f.ast) {
			if f.lets[ref] || topNames[ref] || len(letOwners[ref]) == 0 {
				continue
			}
			return nil, fmt.Errorf("%s: %s is a let in %s, and a let is visible only in its own file; share it as a hidden field (_%s) instead",
				f.name, ref, strings.Join(letOwners[ref], ", "), ref)
		}
	}

	var imports []*ast.ImportSpec
	seen := map[string]string{}
	var decls []ast.Decl
	for _, f := range parsed {
		for _, d := range f.ast.Decls {
			if id, ok := d.(*ast.ImportDecl); ok {
				for _, s := range id.Specs {
					path, _ := literal.Unquote(s.Path.Value)
					name := importName(s)
					if prev, ok := seen[name]; ok {
						if prev != path {
							return nil, fmt.Errorf("%s: %s names both %s and %s across files", f.name, name, prev, path)
						}
						continue
					}
					seen[name] = path
					imports = append(imports, s)
				}
			}
		}
		// A let declared by more than one file keeps its name only in the first.
		for l := range f.lets {
			if owners := letOwners[l]; len(owners) > 1 && owners[0] != f.name {
				renamed := l + "_" + strings.Map(identRune, strings.TrimSuffix(f.name, ".cue"))
				for _, d := range f.ast.Decls {
					if lc, ok := d.(*ast.LetClause); ok && lc.Ident.Name == l {
						lc.Ident = ast.NewIdent(renamed)
					}
					renameFree(d, l, renamed)
				}
			}
		}
		for _, d := range f.ast.Decls {
			switch d.(type) {
			case *ast.ImportDecl, *ast.Package:
			default:
				decls = append(decls, d)
			}
		}
	}
	merged := append([]ast.Decl{&ast.ImportDecl{Lparen: token.Blank.Pos(), Specs: imports, Rparen: token.Newline.Pos()}}, decls...)
	bs, err := format.Node(&ast.File{Decls: merged})
	if err != nil {
		return nil, err
	}
	out, ok, err := Split(string(bs))
	if err == nil && !ok {
		err = fmt.Errorf("no file imports %s", importPath)
	}
	return out, err
}

func importName(s *ast.ImportSpec) string {
	if s.Name != nil {
		return s.Name.Name
	}
	path, _ := literal.Unquote(s.Path.Value)
	return path[strings.LastIndex(path, "/")+1:]
}

func identRune(r rune) rune {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
		return r
	}
	return '_'
}

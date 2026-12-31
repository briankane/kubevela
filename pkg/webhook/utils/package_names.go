/*
 Copyright 2021. The KubeVela Authors.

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

package utils

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/build"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
)

// mostListed is how many of a package's definitions a refusal lists.
const mostListed = 12

type storedTemplateKey struct{}

// WithStoredTemplate has the validators warn, through warnings, of a template naming what its package does not have,
// rather than refuse it, when stored holds the same template: it runs as it did, and the rest of its definition can be
// changed. Every other check applies as before.
func WithStoredTemplate(ctx context.Context, stored, updated *common.Schematic, warnings *[]string) context.Context {
	if stored == nil || stored.CUE == nil || updated == nil || updated.CUE == nil || stored.CUE.Template != updated.CUE.Template {
		return ctx
	}
	return context.WithValue(ctx, storedTemplateKey{}, warnings)
}

// checkPackageNames refuses a template naming a definition its package does not have. CUE leaves such a name
// unresolved rather than failing, so a call written with one is never made and the render still succeeds. imports are
// the packages of the compiler that renders the template: a path can be a different package to each kind of definition.
// It only warns of the template already stored (see WithStoredTemplate).
func checkPackageNames(ctx context.Context, cueTemplate string, imports []*build.Instance) error {
	f, err := parser.ParseFile("-", cueTemplate)
	if err != nil {
		return err
	}
	if len(f.Imports) == 0 {
		return nil
	}
	var missing []string
	ast.Walk(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		path, ok := importedPath(sel.X)
		if !ok {
			return true
		}
		name, _, err := ast.LabelName(sel.Sel)
		if err != nil {
			return true
		}
		has, known := packageNames(path, imports)
		if !known || slices.Contains(has, name) {
			return true
		}
		msg := fmt.Sprintf("%s has no %s", path, name)
		has = slices.DeleteFunc(has, func(n string) bool { return !strings.HasPrefix(n, "#") })
		if len(has) > 0 && len(has) <= mostListed {
			msg += fmt.Sprintf(" (this kind of definition can use %s)", strings.Join(has, ", "))
		}
		if !slices.Contains(missing, msg) {
			missing = append(missing, msg)
		}
		return true
	}, nil)
	if len(missing) == 0 {
		return nil
	}
	if warnings, ok := ctx.Value(storedTemplateKey{}).(*[]string); ok {
		*warnings = append(*warnings, strings.Join(missing, ", ")+" (the stored definition already has this problem; fix it before changing the template)")
		return nil
	}
	return fmt.Errorf("%s", strings.Join(missing, ", "))
}

// importedPath is the import path of the package x names, when x names one.
func importedPath(x ast.Expr) (string, bool) {
	id, ok := x.(*ast.Ident)
	if !ok {
		return "", false
	}
	spec, ok := id.Node.(*ast.ImportSpec)
	if !ok {
		return "", false
	}
	path, err := literal.Unquote(spec.Path.Value)
	if err != nil {
		return "", false
	}
	path, _, _ = strings.Cut(path, ":")
	return path, true
}

// packageNames are the names the package at path declares, sorted, or false when it is not among imports or declares
// some in a way that has to be evaluated to be listed.
func packageNames(path string, imports []*build.Instance) (names []string, known bool) {
	for _, bi := range imports {
		if bi.ImportPath != path {
			continue
		}
		known = true
		for _, f := range bi.Files {
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.Field:
					name, _, err := ast.LabelName(d.Label)
					if err != nil {
						return nil, false
					}
					names = append(names, name)
				case *ast.EmbedDecl, *ast.Comprehension, *ast.Ellipsis:
					return nil, false
				}
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names), known
}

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

package utils

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/parser"
	upstreamcuex "github.com/kubevela/pkg/cue/cuex"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	workflowproviders "github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// CUETemplateOf is the CUE template of a definition's schematic, or empty.
func CUETemplateOf(s *common.Schematic) string {
	if s == nil || s.CUE == nil {
		return ""
	}
	return s.CUE.Template
}

// CheckSourceFunctions refuses a SourceDefinition template that uses a
// function its packages do not have. CUE leaves such a call as an error on its
// own field, so the template compiles and the call does nothing.
func CheckSourceFunctions(ctx context.Context, cueTemplate string) error {
	return checkFunctions(ctx, velacuex.SourceCompiler.Get(), "SourceDefinition", cueTemplate)
}

// CheckWorkflowStepFunctions is CheckSourceFunctions for a
// WorkflowStepDefinition template.
func CheckWorkflowStepFunctions(ctx context.Context, cueTemplate string) error {
	return checkFunctions(ctx, workflowproviders.DefaultCompiler.Get(), "WorkflowStepDefinition", cueTemplate)
}

// checkFunctions looks up every <package>.#Name of the template in the package
// compiler gives it. Only the names are compiled, so a definition a provider
// completes at run time is not mistaken for a missing one.
func checkFunctions(ctx context.Context, compiler *upstreamcuex.Compiler, kind, cueTemplate string) error {
	f, err := parser.ParseFile("-", cueTemplate)
	if err != nil {
		return err
	}
	// The import path as the template writes it, quoted, and the names used.
	used := map[string]map[string]bool{}
	ast.Walk(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		x, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		spec, ok := x.Node.(*ast.ImportSpec)
		name, isIdent := sel.Sel.(*ast.Ident)
		if !ok || !isIdent || !strings.HasPrefix(name.Name, "#") {
			return true
		}
		if used[spec.Path.Value] == nil {
			used[spec.Path.Value] = map[string]bool{}
		}
		used[spec.Path.Value][name.Name] = true
		return true
	}, nil)
	if len(used) == 0 {
		return nil
	}
	var imports, fields strings.Builder
	type use struct{ field, path, name string }
	var uses []use
	for path, names := range used {
		alias := fmt.Sprintf("p%d", len(uses))
		fmt.Fprintf(&imports, "import %s %s\n", alias, path)
		for name := range names {
			u := use{field: fmt.Sprintf("f%d", len(uses)), path: strings.Trim(path, `"`), name: name}
			fmt.Fprintf(&fields, "%s: %s.%s\n", u.field, alias, name)
			uses = append(uses, u)
		}
	}
	v, err := compiler.CompileStringWithOptions(ctx, imports.String()+fields.String(), upstreamcuex.DisableResolveProviderFunctions{})
	if err != nil {
		return err
	}
	var missing []string
	for _, u := range uses {
		if err := v.LookupPath(cue.ParsePath(u.field)).Err(); err != nil && strings.Contains(err.Error(), "undefined field: "+u.name) {
			missing = append(missing, u.path+" has no "+u.name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	sort.Strings(missing)
	return fmt.Errorf("a %s cannot use a function its packages do not offer it: %s", kind, strings.Join(missing, ", "))
}

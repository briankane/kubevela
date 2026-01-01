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

package calls

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"k8s.io/apiserver/pkg/endpoints/request"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Use is a function a template may call, named as a render's check names it.
type Use struct {
	Function string
	// Through is the package definition the template names, where that is made of Function rather than being it.
	Through string
}

func (u Use) String() string {
	if u.Through == "" {
		return u.Function
	}
	return u.Function + " (through " + u.Through + ")"
}

// packageSet is what the packages one compiler carries declare.
type packageSet struct {
	// definitions are each package path's top-level definitions, by name.
	definitions map[string]map[string][]ast.Expr
	// functions are each package path's functions, by #do.
	functions map[string]map[string]cuexruntime.Function
	// paths are the package paths of each #provider.
	paths map[string][]string
}

func newPackageSet(packages ...cuexruntime.Package) *packageSet {
	s := &packageSet{definitions: map[string]map[string][]ast.Expr{}, functions: map[string]map[string]cuexruntime.Function{}, paths: map[string][]string{}}
	for _, p := range packages {
		path := p.GetPath()
		if s.definitions[path] == nil {
			s.definitions[path], s.functions[path] = map[string][]ast.Expr{}, map[string]cuexruntime.Function{}
		}
		if !slices.Contains(s.paths[p.GetName()], path) {
			s.paths[p.GetName()] = append(s.paths[p.GetName()], path)
		}
		for do, fn := range cuexruntime.FunctionsOf(p) {
			s.functions[path][do] = declared(path, fn)
		}
		for _, bi := range p.GetImports() {
			for _, f := range bi.Files {
				for _, d := range f.Decls {
					if field, ok := d.(*ast.Field); ok {
						if name, _, err := ast.LabelName(field.Label); err == nil {
							s.definitions[path][name] = append(s.definitions[path][name], field.Value)
						}
					}
				}
			}
		}
	}
	return s
}

// builtinPackageSets are what each of vela-core's compilers carries, in builtinSets' order.
var builtinPackageSets = sync.OnceValue(func() []*packageSet {
	var out []*packageSet
	for _, set := range builtinSets() {
		out = append(out, newPackageSet(set...))
	}
	return out
})

// Library is what packages declare, for finding the functions a template uses without running it.
type Library struct{ external *packageSet }

// NewLibrary has the built-in packages and external. An external one whose templates do not build is left out, as the
// compiler leaves it.
func NewLibrary(external []cuev1alpha1.Package) *Library {
	var built []cuexruntime.Package
	for i := range external {
		if p, err := cuexruntime.NewExternalPackage(&external[i]); err == nil {
			built = append(built, p)
		}
	}
	return &Library{external: newPackageSet(built...)}
}

// composition is a component run rather than rendered, with a compiler of its own.
const composition v1alpha1.LocalDefinitionKind = v1alpha1.LocalDefinitionKind(v1beta1.ComponentTypeComposition)

// KindOf is what Uses is asked with for a definition of kind whose spec.type is typ.
func KindOf(kind v1alpha1.LocalDefinitionKind, typ string) v1alpha1.LocalDefinitionKind {
	if kind == "component" && typ == string(v1beta1.ComponentTypeComposition) {
		return composition
	}
	return kind
}

// setsFor are the sets a definition of kind is read with: its own compiler's first, since a package can name a function
// differently in each, then the rest for one its own does not carry.
func (l *Library) setsFor(kind v1alpha1.LocalDefinitionKind) []*packageSet {
	all := builtinPackageSets()
	first := map[v1alpha1.LocalDefinitionKind]int{"workflowstep": workflowSet, "source": sourceSet, "policy": tenantPolicySet, composition: compositionSet}[kind]
	return append(append([]*packageSet{all[first]}, all...), l.external)
}

// Uses are the functions template, of a definition of kind, may call, in the order it names them: every one it names, whether or not a render
// reaches it, and what each is always made of. Pure computation is left out. A template that does not parse uses none, which is
// for whatever compiles it to report.
func (l *Library) Uses(kind v1alpha1.LocalDefinitionKind, template string) []Use {
	f, err := parser.ParseFile("-", template)
	if err != nil {
		return nil
	}
	w := &usesWalk{sets: l.setsFor(kind), seen: map[string]bool{}}
	w.walk(f, "")
	return w.out
}

type usesWalk struct {
	sets    []*packageSet
	seen    map[string]bool
	through string
	out     []Use
}

// walk finds what n uses, n being in the package at path, or the template when path is empty.
func (w *usesWalk) walk(n ast.Node, path string) {
	ast.Walk(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ImportDecl:
			return false
		case *ast.Comprehension:
			// What a package does only when asked is for the check at render: whoever names it may never ask.
			if path != "" && slices.ContainsFunc(x.Clauses, func(c ast.Clause) bool { _, ok := c.(*ast.IfClause); return ok }) {
				return false
			}
		case *ast.SelectorExpr:
			if from, ok := imported(x.X); ok {
				w.definition(from, labelOf(x.Sel))
				return false
			}
			// A field of a definition, as http.#Do.$returns, is not a call. A definition inside one may be.
			if inner, ok := x.X.(*ast.SelectorExpr); ok && !strings.HasPrefix(labelOf(x.Sel), "#") {
				_, of := imported(inner.X)
				return !of
			}
		case *ast.Ident:
			if path != "" {
				w.definition(path, x.Name)
			}
		case *ast.StructLit:
			w.call(x)
		}
		return true
	}, nil)
}

// definition finds what name, of the package at path, is made of.
func (w *usesWalk) definition(path, name string) {
	at := slices.IndexFunc(w.sets, func(s *packageSet) bool { return len(s.definitions[path][name]) > 0 })
	key := path + "." + name
	if at < 0 || w.seen[key] {
		return
	}
	w.seen[key] = true
	if w.through == "" {
		w.through = key
		defer func() { w.through = "" }()
	}
	// What it is made of is its own set's, which names the function its own way.
	outer := w.sets
	w.sets = append([]*packageSet{outer[at]}, outer...)
	for _, e := range outer[at].definitions[path][name] {
		w.walk(e, path)
	}
	w.sets = outer
}

// call records st where it is a call: a struct naming a #do and its #provider.
func (w *usesWalk) call(st *ast.StructLit) {
	var do, provider string
	for _, el := range st.Elts {
		field, ok := el.(*ast.Field)
		if !ok {
			continue
		}
		switch label, _, _ := ast.LabelName(field.Label); label {
		case "#do":
			do = literalString(field.Value)
		case "#provider":
			provider = literalString(field.Value)
		}
	}
	if do == "" {
		return
	}
	for _, s := range w.sets {
		for _, path := range s.paths[provider] {
			if fn, ok := s.functions[path][do]; ok {
				w.uses(path, fn)
				return
			}
		}
	}
	// One no package has is checked at render under its #do, as a write.
	for _, s := range w.sets {
		for _, path := range s.paths[provider] {
			w.uses(path, cuexruntime.Function{Name: "#" + do, Effect: cuexruntime.EffectWrite})
			return
		}
	}
}

func (w *usesWalk) uses(path string, fn cuexruntime.Function) {
	if fn.Effect == cuexruntime.EffectNone {
		return
	}
	u := Use{Function: path + "." + fn.Name}
	if w.through != u.Function {
		u.Through = w.through
	}
	if !slices.ContainsFunc(w.out, func(o Use) bool { return o.Function == u.Function }) {
		w.out = append(w.out, u)
	}
}

// imported is the package path x names, when it is an import.
func imported(x ast.Expr) (path string, ok bool) {
	id, isIdent := x.(*ast.Ident)
	if !isIdent {
		return "", false
	}
	spec, isImport := id.Node.(*ast.ImportSpec)
	if !isImport {
		return "", false
	}
	path, err := literal.Unquote(spec.Path.Value)
	if err != nil {
		return "", false
	}
	path, _, _ = strings.Cut(path, ":")
	return path, true
}

func labelOf(l ast.Label) string {
	name, _, _ := ast.LabelName(l)
	return name
}

func literalString(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok {
		return ""
	}
	s, err := literal.Unquote(lit.Value)
	if err != nil {
		return ""
	}
	return s
}

// Lacks says which of uses a definition in namespace may not make, its home holding no role for them, or "". It answers
// alike under audit and enforce; what a refusal does is the caller's. vela-system may use anything, and a namespace that
// is no project's or Tenant's is not asked.
func (c *Check) Lacks(ctx context.Context, namespace string, uses []Use) (string, error) {
	if access.AccessMode == access.ModeOff || len(uses) == 0 || namespace == "" || namespace == oam.SystemDefinitionNamespace {
		return "", nil
	}
	hub := multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
	subject, home, ok, err := c.homeSubject(hub, namespace)
	if err != nil {
		return "", fmt.Errorf("reading the project of namespace %s: %w", namespace, err)
	}
	if !ok {
		return "", nil
	}
	var lacks []string
	for _, u := range uses {
		d, err := c.Decider.Decide(hub, access.Request{Subject: subject, Verb: access.VerbUse, Group: roles.GroupCue,
			Resource: ResourceFunctions, Name: u.Function, Namespace: home})
		if err != nil {
			return "", fmt.Errorf("checking use of %s: %w", u.Function, err)
		}
		if !d.Allowed {
			lacks = append(lacks, u.String())
		}
	}
	if len(lacks) == 0 {
		return "", nil
	}
	who, ask, err := c.owner(hub, namespace)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s may not use %s: ask %s for access", who, strings.Join(lacks, ", "), ask), nil
}

// owner names whose namespace is, and who gives it access, for a person.
func (c *Check) owner(ctx context.Context, namespace string) (who, ask string, err error) {
	tenant, err := access.TenantOf(ctx, c.Reader, namespace)
	if err != nil {
		return "", "", err
	}
	if tenant != "" {
		return "Tenant " + tenant, "a hub admin", nil
	}
	m, err := tenancy.Lookup(ctx, c.Reader, namespace)
	if err != nil {
		return "", "", err
	}
	return "project " + tenancy.ProjectRef(m.Project), "an admin of its Tenant", nil
}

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

package grants

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// What can be granted is a tree: every definition, package function, application template and operation, and the levels
// they are in. Each is one generated role, and granting it takes in a level's later members. What a level above does not
// allow is never told, nor that anything was left out.

// The trees.
const (
	TreeDefinitions = "definition"
	TreePackages    = "package"
	TreeTemplates   = "template"
	TreeOperations  = "operation"
)

// SetCatalog marks the packages in the levels that span packages.
const SetCatalog = "catalog"

// Level is what a role selects: everything matching each field set. A single definition or function names itself.
type Level struct {
	Tree string
	// Module is a definition's module, or a package.
	Module string
	// Type is a definition's type, what a function does (read, list or write), or an operation's impact.
	Type string
	// Groups are a definition's category, or what a function works with.
	Groups []string
	// Set is standard or privileged for definitions, and catalog for packages.
	Set string
	// Version is the API version a module's definition is shipped under, and Prerelease is set for an alpha or a
	// beta. A module's level with neither is its stable versions.
	Version    string
	Prerelease bool
	Name       string
}

// Covers reports whether everything in b is in a, now and later, and a is not b.
func (a Level) Covers(b Level) bool {
	if a.Tree != b.Tree || a.Name != "" {
		return false
	}
	for _, f := range [][2]string{{a.Module, b.Module}, {a.Type, b.Type}, {a.Set, b.Set}, {a.Version, b.Version}} {
		if f[0] != "" && f[0] != f[1] {
			return false
		}
	}
	if a.Tree == TreeDefinitions && a.Module != "" && a.Prerelease != b.Prerelease {
		return false
	}
	if slices.ContainsFunc(a.Groups, func(g string) bool { return !slices.Contains(b.Groups, g) }) {
		return false
	}
	return b.Name != "" || a.Module != b.Module || a.Type != b.Type || a.Set != b.Set || a.Version != b.Version || a.Prerelease != b.Prerelease || len(a.Groups) != len(b.Groups)
}

// Node is a level or a single thing, with the role that grants it.
type Node struct {
	Level
	Role string
	// Deprecated is "true", or what to use instead.
	Deprecated string
}

// Catalogue is everything on the hub that can be granted.
type Catalogue struct {
	rules map[string][]rbacv1.PolicyRule
	nodes []Node
	byID  map[string]Node
	// Default is the role the hub gives every project, if any.
	Default string
	// Operations is the role holding the operations every project may run, if any.
	Operations string
}

// Load reads the generated roles.
func Load(ctx context.Context, reader client.Reader) (*Catalogue, error) { //nolint:gocyclo // a case for each kind of role
	var list rbacv1.ClusterRoleList
	if err := reader.List(ctx, &list, client.MatchingLabels{roles.LabelManaged: "true"}); err != nil {
		return nil, err
	}
	c := &Catalogue{rules: map[string][]rbacv1.PolicyRule{}, byID: map[string]Node{}}
	segments := map[string]string{}
	for _, k := range roles.DefinitionKinds {
		segments[k.Label] = k.Segment
	}
	for _, r := range list.Items {
		c.rules[r.Name] = r.Rules
	}
	// Functions first learn their groups and whether they are the hub's, from the roles that list them.
	groups, catalog := map[string][]string{}, map[string]bool{}
	names := func(r rbacv1.ClusterRole) (out []string) {
		for _, rule := range r.Rules {
			if slices.Contains(rule.Resources, roles.ResourceFunctions) {
				out = append(out, rule.ResourceNames...)
			}
		}
		return out
	}
	for _, r := range list.Items {
		parts := strings.Split(strings.TrimPrefix(r.Name, "vela:packages:"), ":")
		switch {
		case !strings.HasPrefix(r.Name, "vela:packages:"):
		case len(parts) == 3 && parts[1] == "group":
			for _, fn := range names(r) {
				groups[fn] = append(groups[fn], parts[2])
			}
		case len(parts) == 1 && parts[0] != "all":
			for _, fn := range names(r) {
				catalog[fn] = true
			}
		}
	}
	for _, r := range list.Items {
		shown, deprecated := r.Annotations[roles.AnnotationName], r.Annotations[roles.AnnotationDeprecated]
		if kind := segments[r.Labels[roles.LabelKind]]; kind != "" {
			l := Level{Tree: TreeDefinitions, Module: r.Labels[roles.LabelModule], Type: kind, Set: "standard", Version: r.Labels[roles.LabelVersion],
				Prerelease: r.Labels[roles.LabelPrerelease] == "true", Name: strings.TrimPrefix(shown, tenancy.PlatformTenant()+"/")}
			if written := r.Annotations[roles.AnnotationType]; written != "" {
				l.Name = written
			}
			if g := r.Labels[roles.LabelCategory]; g != "" {
				l.Groups = []string{g}
			}
			if r.Labels[roles.LabelPrivileged] == "true" {
				l.Set = "privileged"
			}
			c.add(Node{Level: l, Role: r.Name, Deprecated: deprecated})
			continue
		}
		if rest, ok := strings.CutPrefix(r.Name, "vela:definitions:"); ok {
			if l, ok := definitionLevel(strings.Split(rest, ":")); ok {
				c.add(Node{Level: l, Role: r.Name})
			}
			continue
		}
		if rest, ok := strings.CutPrefix(r.Name, "vela:templates:"); ok {
			l := Level{Tree: TreeTemplates}
			if category, is := strings.CutPrefix(rest, "category:"); is {
				l.Groups = []string{category}
			} else if r.Name != roles.RoleTemplatesAll {
				name, own := strings.CutPrefix(shown, tenancy.PlatformTenant()+"/")
				if !own {
					// A Tenant's own, which is not granted here.
					continue
				}
				l.Name = name
				if g := r.Labels[roles.LabelTemplateCategory]; g != "" {
					l.Groups = []string{g}
				}
			}
			c.add(Node{Level: l, Role: r.Name})
			continue
		}
		if l, ok := operationLevel(r); ok {
			c.add(Node{Level: l, Role: r.Name})
			continue
		}
		rest, ok := strings.CutPrefix(r.Name, "vela:packages:")
		if !ok {
			continue
		}
		parts, fns := strings.Split(rest, ":"), names(r)
		if len(parts) == 1 || parts[0] == "groups" {
			l := Level{Tree: TreePackages}
			switch {
			case parts[0] == "groups":
				l.Groups, l.Set = parts[1:], SetCatalog
			case parts[0] != "all":
				l.Type, l.Set = parts[0], SetCatalog
			}
			c.add(Node{Level: l, Role: r.Name})
			continue
		}
		l := Level{Tree: TreePackages, Module: shown}
		if len(fns) > 0 && catalog[fns[0]] || slices.ContainsFunc(fns, func(fn string) bool { return catalog[fn] }) {
			l.Set = SetCatalog
		}
		switch parts[1] {
		case "none", "functions":
			// What reaches nothing is never checked; a function's own role is written once it is named.
			continue
		case "all":
			if !slices.ContainsFunc(list.Items, func(o rbacv1.ClusterRole) bool {
				e, ok := strings.CutPrefix(o.Name, "vela:packages:"+parts[0]+":")
				return ok && (e == "read" || e == "list" || e == "write")
			}) {
				continue
			}
		case "group":
			l.Groups = parts[2:3]
			if len(parts) > 3 {
				l.Type = parts[3]
			}
		default:
			l.Type = parts[1]
			for _, fn := range fns {
				one := l
				one.Name, one.Groups = strings.TrimPrefix(fn, shown+"."), groups[fn]
				role := roles.FunctionRole(shown, one.Name)
				c.rules[role] = []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{roles.GroupCue}, Resources: []string{roles.ResourceFunctions}, ResourceNames: []string{fn}}}
				c.add(Node{Level: one, Role: role, Deprecated: deprecated})
			}
		}
		c.add(Node{Level: l, Role: r.Name, Deprecated: deprecated})
	}
	sort.Slice(c.nodes, func(i, j int) bool { return c.nodes[i].Role < c.nodes[j].Role })
	b := &rbacv1.ClusterRoleBinding{}
	if err := reader.Get(ctx, client.ObjectKey{Name: roles.DefaultGrantBinding}, b); client.IgnoreNotFound(err) != nil {
		return nil, err
	}
	c.Default = b.RoleRef.Name
	cfg, err := Config(ctx, reader)
	if err != nil {
		return nil, err
	}
	if c.Operations = cfg.DefaultOperations; c.Operations == "none" {
		c.Operations = ""
	}
	return c, nil
}

func (c *Catalogue) add(n Node) {
	if _, ok := c.byID[n.Role]; !ok {
		c.byID[n.Role] = n
		c.nodes = append(c.nodes, n)
	}
}

// definitionLevel reads a level's role name after its prefix: a type, then a module and
// its version or prereleases, a category or a set.
func definitionLevel(parts []string) (Level, bool) {
	l := Level{Tree: TreeDefinitions}
	if slices.ContainsFunc(roles.DefinitionKinds, func(k roles.DefinitionKind) bool { return k.Segment == parts[0] }) {
		l.Type, parts = parts[0], parts[1:]
	}
	for len(parts) > 0 {
		switch {
		case parts[0] == "all" && len(parts) == 1:
			return l, true
		case (parts[0] == "standard" || parts[0] == "privileged") && len(parts) == 1:
			l.Set = parts[0]
			return l, true
		case parts[0] == "module" && len(parts) > 1:
			l.Module, parts = parts[1], parts[2:]
		case l.Module != "" && len(parts) == 1 && parts[0] == "prerelease":
			l.Prerelease = true
			return l, true
		case l.Module != "" && len(parts) == 1 && roles.IsVersion(parts[0]):
			l.Version, l.Prerelease = parts[0], roles.IsPrerelease(parts[0])
			return l, true
		case parts[0] == "category" && len(parts) > 1:
			l.Groups, parts = []string{parts[1]}, parts[2:]
		default:
			// A project's or Tenant's own definition, which is not granted here.
			return l, false
		}
	}
	return l, true
}

// operationLevel reads the role of an operation, or of the operations of a module or a category. Those of an impact are what
// project roles are bound to, and those that approve or skip are not granted here.
func operationLevel(r rbacv1.ClusterRole) (Level, bool) {
	rest, ok := strings.CutPrefix(r.Name, operationsPrefix)
	l := Level{Tree: TreeOperations}
	if !ok || r.Name == roles.RoleOperationsAll {
		return l, ok
	}
	kind, value, level := strings.Cut(rest, ":")
	switch {
	case !level && r.Annotations[roles.AnnotationName] != "":
		name, hubs := strings.CutPrefix(r.Annotations[roles.AnnotationName], tenancy.PlatformTenant()+"/")
		l.Name, l.Module, l.Type = name, r.Labels[roles.LabelOperationModule], r.Labels[roles.LabelImpact]
		if g := r.Labels[roles.LabelOperationCategory]; g != "" {
			l.Groups = []string{g}
		}
		// What KubeVela runs as a Tenant, a project or an addon goes is run in no project, so there is nobody here to give it to.
		return l, hubs && !slices.Contains([]string{"Tenant", "Project", "Addon"}, r.Labels[LabelOperationScope])
	case kind == "module" && !strings.Contains(value, ":"):
		l.Module = value
		return l, true
	case kind == "category" && !strings.Contains(value, ":"):
		l.Groups = []string{value}
		return l, true
	}
	return l, false
}

const operationsPrefix = "vela:operations:"

// LabelOperationScope is, on an operation's role, what its template attaches to. A role without it is listed.
const LabelOperationScope = "access.oam.dev/operation-scope"

// IsOperation tells the roles a Tenant or a project lists as operations from those it lists as grants.
func IsOperation(role string) bool { return strings.HasPrefix(role, operationsPrefix) }

// Split is the roles of all that are operations, or those that are not: a Tenant and a project list them apart.
func Split(all []string, operations bool) []string {
	var out []string
	for _, r := range all {
		if IsOperation(r) == operations {
			out = append(out, r)
		}
	}
	return out
}

// Holds reports whether the roles named allow all that role does.
func (c *Catalogue) Holds(names []string, role string) bool {
	var rules []rbacv1.PolicyRule
	for _, n := range names {
		if n == role {
			return true
		}
		rules = append(rules, c.rules[n]...)
	}
	want := c.rules[role]
	return len(want) > 0 && !slices.ContainsFunc(want, func(r rbacv1.PolicyRule) bool { return !tenancy.Covers(rules, r) })
}

// Visible are the single things every limit allows, and the levels with one of them in.
func (c *Catalogue) Visible(limits [][]string) []Node {
	var things []Node
	for _, n := range c.nodes {
		if n.Name != "" && !slices.ContainsFunc(limits, func(l []string) bool { return !c.Holds(l, n.Role) }) {
			things = append(things, n)
		}
	}
	out := slices.Clone(things)
	for _, n := range c.nodes {
		if n.Name == "" && slices.ContainsFunc(things, func(t Node) bool { return n.Covers(t.Level) }) {
			out = append(out, n)
		}
	}
	return out
}

// LevelsOf are what a role gives, as levels of the trees.
func (c *Catalogue) LevelsOf(role string) []Level {
	use := []Level{{Tree: TreeDefinitions}, {Tree: TreePackages}, {Tree: TreeTemplates}}
	switch role {
	case roles.RoleAll:
		return append(use, Level{Tree: TreeOperations})
	case roles.RoleAllUse:
		return use
	}
	if n, ok := c.byID[role]; ok {
		return []Level{n.Level}
	}
	return nil
}

// Untouched are what a first limit leaves as it was: what whoever sets it was not shown.
func (c *Catalogue) Untouched(shown map[string]Node) []string {
	var out []string
	hidden := []string{roles.RoleClustersAll, roles.ClusterOperateRole(roles.RoleClustersAll)}
	for _, n := range []string{roles.RoleOperationsAll, roles.RoleTemplatesAll} {
		if _, ok := shown[n]; !ok {
			hidden = append(hidden, n)
		}
	}
	for _, n := range hidden {
		if _, ok := c.rules[n]; ok {
			out = append(out, n)
		}
	}
	return out
}

// Granted are the nodes names grant, vela:all being every tree.
func Granted(nodes []Node, names []string) []string {
	out := []string{}
	all := slices.Contains(names, roles.RoleAll)
	for _, n := range nodes {
		if slices.Contains(names, n.Role) || all && n.Name == "" && !slices.ContainsFunc(nodes, func(o Node) bool { return o.Covers(n.Level) }) {
			out = append(out, n.Role)
		}
	}
	return out
}

// Widest are the fewest nodes covering every one.
func Widest(nodes []Node) []string {
	out := []string{}
	for _, n := range nodes {
		if !slices.ContainsFunc(nodes, func(o Node) bool { return o.Covers(n.Level) }) {
			out = append(out, n.Role)
		}
	}
	return out
}

var types = map[string]string{"components": "component", "traits": "trait", "policies": "policy", "workflowsteps": "workflowstep", "sources": "source"}

// String is what people call it: component/webservice as an Application writes one, module/aws or packages:read for a level.
func (a Level) String() string {
	typed := cmp.Or(types[a.Type], a.Type)
	name := ""
	var more []string
	switch a.Tree {
	case TreeDefinitions:
		if a.Name != "" {
			return typed + "/" + a.Name
		}
		switch {
		case a.Module != "":
			name = "module/" + a.Module
			if a.Version != "" {
				name += "/" + a.Version
			} else if a.Prerelease {
				more = append(more, "prerelease")
			}
			for _, g := range a.Groups {
				more = append(more, "category/"+g)
			}
		case len(a.Groups) > 0:
			name = "category/" + a.Groups[0]
		default:
			name = "definitions"
		}
		more = append(more, a.Set, typed)
	case TreePackages:
		switch {
		case a.Name != "":
			return "function/" + a.Module + "." + strings.TrimPrefix(a.Name, "#")
		case a.Module != "":
			name = "package/" + a.Module
		default:
			name = "packages"
		}
		more = append(slices.Clone(a.Groups), a.Type)
	case TreeTemplates, TreeOperations:
		if a.Name != "" {
			return a.Tree + "/" + a.Name
		}
		name = a.Tree + "s"
		if a.Module != "" {
			more = append(more, "module/"+a.Module)
		}
		for _, g := range a.Groups {
			more = append(more, "category/"+g)
		}
	}
	for _, m := range more {
		if m != "" {
			name += ":" + m
		}
	}
	return name
}

// Names are what people call each of nodes, by role. Two that would be called the same are called by their roles.
func Names(nodes []Node) map[string]string {
	n, out := map[string]int{}, make(map[string]string, len(nodes))
	for _, x := range nodes {
		n[x.String()]++
	}
	for _, x := range nodes {
		if out[x.Role] = x.String(); n[out[x.Role]] > 1 {
			out[x.Role] = x.Role
		}
	}
	return out
}

// Config is the access-roles Config, or what holds with none.
func Config(ctx context.Context, reader client.Reader) (roles.Config, error) {
	cfg := &configv1alpha1.Config{}
	if err := reader.Get(ctx, client.ObjectKey{Namespace: tenancy.PlatformTenant(), Name: roles.ConfigName}, cfg); apierrors.IsNotFound(err) {
		return roles.Parity(), nil
	} else if err != nil {
		return roles.Config{}, fmt.Errorf("reading the access-roles Config: %w", err)
	}
	var raw []byte
	if cfg.Spec.Properties != nil {
		raw = cfg.Spec.Properties.Raw
	}
	return roles.ParseConfig(raw)
}

// Source is what a level above gives already, and who gives it: a Tenant's alias, or the hub.
type Source struct {
	Level
	From string
}

// Gives reports whether n is part of it, or all of it.
func (s Source) Gives(n Node) bool { return s.Level.Covers(n.Level) || s.String() == n.String() }

// Hub is who gives what every project on the hub gets.
const Hub = "the hub"

// Above is what is given above a Tenant, or above one of its projects where project is set, of nodes. level is the Tenant
// and those above it.
func (c *Catalogue) Above(nodes []Node, level []*v1alpha1.Tenant, project bool) []Source {
	var out []Source
	above := func(role, from string) {
		for _, l := range c.LevelsOf(role) {
			if slices.ContainsFunc(nodes, func(n Node) bool { return n.Role == role || l.Covers(n.Level) }) {
				out = append(out, Source{Level: l, From: from})
			}
		}
	}
	for _, r := range []string{c.Default, c.Operations} {
		if r != "" {
			above(r, Hub)
		}
	}
	for i := len(level) - 1; i >= 0; i-- {
		if i > 0 || project {
			for _, g := range slices.Concat(level[i].Spec.Grants, level[i].Spec.Operations) {
				above(g, cmp.Or(level[i].Annotations[tenancy.AnnotationAlias], level[i].Name))
			}
		}
	}
	return out
}

// Limits are the ceilings of level, a Tenant and those above it.
func Limits(level []*v1alpha1.Tenant) [][]string {
	var out [][]string
	for _, t := range level {
		if len(t.Spec.Ceiling) > 0 {
			out = append(out, t.Spec.Ceiling)
		}
	}
	return out
}

// Settle is now with exactly want of nodes in it, less any that another of want holds. What is not among nodes stays.
func Settle(nodes []Node, now, want []string) []string {
	by := map[string]Node{}
	for _, n := range nodes {
		by[n.Role] = n
	}
	held := func(r string) bool {
		return slices.ContainsFunc(want, func(o string) bool { return by[o].Covers(by[r].Level) })
	}
	out := slices.DeleteFunc(slices.Clone(now), func(r string) bool {
		return r == roles.RoleAll || by[r].Role != "" && (!slices.Contains(want, r) || held(r))
	})
	for _, r := range want {
		if !held(r) && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

// Change is the roles granted, of nodes, once those called add are and those called remove are not. A name is as Names
// gives it, or a role.
func Change(nodes []Node, granted, add, remove []string) ([]string, error) {
	names, by := Names(nodes), map[string]Node{}
	for _, n := range nodes {
		by[names[n.Role]], by[n.Role] = n, n
	}
	want := slices.Clone(granted)
	for _, name := range add {
		n, ok := by[name]
		if !ok {
			// The same answer for what is not allowed as for what does not exist.
			return nil, fmt.Errorf("there is no %s to grant here", name)
		}
		if !slices.Contains(want, n.Role) {
			want = append(want, n.Role)
		}
	}
	for _, name := range remove {
		n, ok := by[name]
		if !ok || !slices.Contains(want, n.Role) {
			for _, w := range want {
				if ok && by[w].Covers(n.Level) {
					return nil, fmt.Errorf("%s is granted here as part of %s", name, names[w])
				}
			}
			return nil, fmt.Errorf("%s is not granted here", name)
		}
		want = slices.DeleteFunc(want, func(r string) bool { return r == n.Role })
	}
	return want, nil
}

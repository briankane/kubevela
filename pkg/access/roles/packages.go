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

package roles

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/oam-dev/kubevela/pkg/access"
)

// ResourceFunctions is the resource a package function is granted on, named <package path>.<function>.
const ResourceFunctions = "packages/functions"

// Package is a CueX package and the functions it declares (KEP-2.37, Package functions).
type Package struct {
	// Path is the import path, as vela/kube.
	Path string
	// Catalog is set for KubeVela's own and those in the system namespace. Only they join the levels across packages: any
	// other says for itself what its functions do.
	Catalog bool
	// Deprecated says what to use instead, where the package is deprecated.
	Deprecated string
	Functions  []Function
}

// Function is one of a package's functions: the definition declaring it, its #effect and its #groups.
type Function struct {
	Name   string
	Effect string
	Groups []string
}

// packageLevels are the names of levels across packages, which no package's roles may take.
var packageLevels = map[string]bool{"all": true, "read": true, "list": true, "write": true, "none": true, "groups": true}

// PackageGroupRole names a group's role across packages.
func PackageGroupRole(group string) string { return "vela:packages:groups:" + group }

// PackageRoleSegment is how a package's path appears in a role name: as it is, unless it holds a character RBAC
// refuses in a name, then its last element and the first 8 hex of its SHA-256.
func PackageRoleSegment(p string) string {
	if !strings.ContainsAny(p, "/%") && !packageLevels[p] {
		return p
	}
	sum := sha256.Sum256([]byte(p))
	return path.Base(p) + "-" + hex.EncodeToString(sum[:])[:8]
}

// FunctionRole names one function's role. It is written once a Tenant or Project names it.
func FunctionRole(pkg, function string) string {
	return "vela:packages:" + PackageRoleSegment(pkg) + ":functions:" + strings.TrimPrefix(function, "#")
}

// namedRoles are the roles Tenants and Projects name, in ceilings and grants.
func (b *builder) namedRoles() map[string]bool {
	out := map[string]bool{}
	add := func(names []string) {
		for _, n := range names {
			out[n] = true
		}
	}
	for i := range b.in.Tenants {
		t := &b.in.Tenants[i].Spec
		add(t.Ceiling)
		add(t.Grants)
		for _, g := range t.SelectorGrants {
			add(g.Grants)
		}
	}
	for i := range b.in.Projects {
		add(b.in.Projects[i].Spec.Grants)
	}
	return out
}

// packages writes each package's function roles: all, by effect, by group and by group and effect, each only
// where it has functions, and the levels across packages. A single function has one where it is named.
func (b *builder) packages() {
	named, across := b.namedRoles(), map[string][]string{}
	for _, p := range b.in.Packages {
		prefix := "vela:packages:" + PackageRoleSegment(p.Path) + ":"
		sets := map[string][]string{}
		for _, fn := range p.Functions {
			name := p.Path + "." + fn.Name
			sets["all"] = append(sets["all"], name)
			if one := FunctionRole(p.Path, fn.Name); named[one] {
				r := b.add(one, []rbacv1.PolicyRule{rule([]string{access.VerbUse}, GroupCue, ResourceFunctions, name)}, nil)
				r.Annotations = map[string]string{AnnotationName: name}
			}
			sets[fn.Effect] = append(sets[fn.Effect], name)
			if p.Catalog && fn.Effect != "none" {
				across["vela:packages:"+fn.Effect] = append(across["vela:packages:"+fn.Effect], name)
				for _, g := range fn.Groups {
					across[PackageGroupRole(g)] = append(across[PackageGroupRole(g)], name)
				}
			}
			for _, g := range fn.Groups {
				sets["group:"+g] = append(sets["group:"+g], name)
				sets["group:"+g+":"+fn.Effect] = append(sets["group:"+g+":"+fn.Effect], name)
			}
		}
		for suffix, names := range sets {
			sort.Strings(names)
			rules := []rbacv1.PolicyRule{rule([]string{access.VerbUse}, GroupCue, ResourceFunctions, names...)}
			if suffix == "all" {
				rules = append([]rbacv1.PolicyRule{rule([]string{access.VerbUse}, GroupCue, "packages", p.Path)}, rules...)
			}
			r := b.add(prefix+suffix, rules, nil)
			r.Annotations = map[string]string{AnnotationName: p.Path}
			if p.Deprecated != "" {
				r.Annotations[AnnotationDeprecated] = p.Deprecated
			}
		}
	}
	for role, names := range across {
		sort.Strings(names)
		b.add(role, []rbacv1.PolicyRule{rule([]string{access.VerbUse}, GroupCue, ResourceFunctions, names...)}, nil)
	}
}

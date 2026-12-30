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
	"strings"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// The Platform's two kinds of rule, as the name of one starts.
const (
	// RuleCluster is a rule of cluster-scoped-access, and RuleNamespace one of platform-namespace-access.
	RuleCluster   = "cluster-rule/"
	RuleNamespace = "namespace-rule/"
)

// Rule is one of the Platform's rules offered to a Tenant, or to a project.
type Rule struct {
	// Name is the rule's after its kind.
	Name, Title string
	// Taken is whether it is taken up here, and From who gives it already: a Tenant above, or the Platform.
	Taken bool
	From  []string
}

// Platform is who gives a project a rule that names it.
const Platform = "the Platform"

// IsRule tells the name of a rule from that of anything else.
func IsRule(name string) bool {
	return strings.HasPrefix(name, RuleCluster) || strings.HasPrefix(name, RuleNamespace)
}

// Rules are the Platform's offered to level, a Tenant and those above it, or to p, one of its projects.
func Rules(ctx context.Context, reader client.Reader, level []*v1alpha1.Tenant, p *v1alpha1.Project) ([]Rule, error) {
	clusterScoped, err := tenancy.ClusterScopedRules(ctx, reader)
	if err != nil {
		return nil, err
	}
	_, namespaces, err := tenancy.PlatformConfigs(ctx, reader)
	if err != nil {
		return nil, err
	}
	var out []Rule
	add := func(kind, name, title string, sel accessrules.TenantSelection) {
		direct := p != nil && slices.Contains(sel.Projects, tenancy.ProjectRef(p))
		if !direct && !slices.ContainsFunc(level, func(t *v1alpha1.Tenant) bool { return slices.Contains(sel.Tenants, t.Name) }) {
			return
		}
		r := Rule{Name: kind + name, Title: title}
		if p != nil {
			r.Taken = slices.Contains(taken(p.Spec.ClusterScopedRules, p.Spec.PlatformNamespaceRules, kind), name)
		}
		for i, t := range level {
			switch takes := slices.Contains(taken(t.Spec.ClusterScopedRules, t.Spec.PlatformNamespaceRules, kind), name); {
			case !takes:
			case i == 0 && p == nil:
				r.Taken = true
			default:
				r.From = append(r.From, cmp.Or(t.Annotations[tenancy.AnnotationAlias], t.Name))
			}
		}
		if direct {
			r.From = append(r.From, Platform)
		}
		// Two Configs may each hold a rule of one name, which is taken as one.
		if i := slices.IndexFunc(out, func(x Rule) bool { return x.Name == r.Name }); i >= 0 {
			for _, f := range r.From {
				if !slices.Contains(out[i].From, f) {
					out[i].From = append(out[i].From, f)
				}
			}
			return
		}
		out = append(out, r)
	}
	for _, r := range clusterScoped {
		add(RuleCluster, r.Name, r.Title, r.TenantSelection)
	}
	for _, r := range namespaces {
		add(RuleNamespace, r.Name, r.Title, r.TenantSelection)
	}
	slices.SortFunc(out, func(a, b Rule) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// taken is the list of the two that a rule of kind is written in.
func taken(clusterScoped, namespaces []string, kind string) []string {
	if kind == RuleCluster {
		return clusterScoped
	}
	return namespaces
}

// ChangeRules is the two lists with the rules called add taken up, and those called remove not. One of remove may be taken
// though it is offered no longer.
func ChangeRules(offered []Rule, clusterScoped, namespaces, add, remove []string) ([]string, []string, error) {
	clusterScoped, namespaces = slices.Clone(clusterScoped), slices.Clone(namespaces)
	list := func(name string) (*[]string, string) {
		if n, ok := strings.CutPrefix(name, RuleCluster); ok {
			return &clusterScoped, n
		}
		return &namespaces, strings.TrimPrefix(name, RuleNamespace)
	}
	for _, name := range add {
		if !slices.ContainsFunc(offered, func(r Rule) bool { return r.Name == name }) {
			return nil, nil, fmt.Errorf("there is no %s to grant here", name)
		}
		if at, n := list(name); !slices.Contains(*at, n) {
			*at = append(*at, n)
		}
	}
	for _, name := range remove {
		at, n := list(name)
		if !slices.Contains(*at, n) {
			return nil, nil, fmt.Errorf("%s is not granted here", name)
		}
		*at = slices.DeleteFunc(*at, func(x string) bool { return x == n })
	}
	return clusterScoped, namespaces, nil
}

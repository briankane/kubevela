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

package accessrules

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/pkg/errors"

	"github.com/oam-dev/kubevela/pkg/oam"
)

// labelTenant marks a namespace a Tenant owns, and tenantNamespacePrefix
// names each Tenant's own namespace (KEP-2.36).
const (
	labelTenant           = "tenant.oam.dev/name"
	tenantNamespacePrefix = "vela-tenant-"
)

type tenantSelector struct {
	tenants, projects, clusters []string
}

func (r ClusterScopedRule) selectsTenants() bool {
	return r.Tenants != nil || r.Projects != nil
}

// compileTenantSelection reads whom a rule is for: nobody, where a list is there and empty.
func compileTenantSelection(t TenantSelection, field string) (tenantSelector, error) {
	if t.Tenants == nil && t.Projects == nil {
		return tenantSelector{}, errors.Errorf("%s: set tenants, projects or both; tenants: [] is for nobody", field)
	}
	for _, p := range t.Projects {
		if tn, pn, ok := strings.Cut(p, "/"); !ok || tn == "" || pn == "" {
			return tenantSelector{}, errors.Errorf("%s.projects: %q: write a project as <tenant>/<project>", field, p)
		}
	}
	for _, c := range t.Clusters {
		if strings.HasPrefix(c, "set:") {
			return tenantSelector{}, errors.Errorf("%s.clusters: %q: name clusters; sets are not read here", field, c)
		}
	}
	return tenantSelector{tenants: t.Tenants, projects: t.Projects, clusters: t.Clusters}, nil
}

// matches reports whether ns is a project the selector takes: one listed
// directly, or one below a Tenant listed whose namespace names rule under
// optIn. A namespace no project owns never matches.
func (t *tenantSelector) matches(ns Namespace, rule, optIn string) bool {
	ref := ns.Annotations[AnnotationProjectRef]
	if ref == "" {
		return false
	}
	if slices.Contains(t.projects, ref) {
		return true
	}
	if !slices.Contains(splitList(ns.Annotations[optIn]), rule) {
		return false
	}
	return slices.ContainsFunc(splitList(ns.Annotations[AnnotationTenantChain]), func(c string) bool { return slices.Contains(t.tenants, c) })
}

func (t *tenantSelector) onCluster(cluster string) bool {
	return len(t.clusters) == 0 || slices.Contains(t.clusters, cluster)
}

// ownTenant is the nearest Tenant of the project in ns.
func ownTenant(ns Namespace) string {
	chain := splitList(ns.Annotations[AnnotationTenantChain])
	if len(chain) == 0 {
		return ""
	}
	return chain[0]
}

func splitList(s string) []string {
	var out []string
	for _, e := range strings.Split(s, ",") {
		if e = strings.TrimSpace(e); e != "" {
			out = append(out, e)
		}
	}
	return out
}

func matchesAny(globs []string, name string) bool {
	for _, g := range globs {
		if ok, _ := path.Match(g, name); ok {
			return true
		}
	}
	return false
}

func (p *Part) parsePlatformNamespaceAccess(raw []byte, src Source) error {
	var props PlatformNamespaceAccess
	if err := strictUnmarshal(raw, &props); err != nil {
		return errors.Wrap(err, "properties")
	}
	seen := map[string]bool{}
	for i, r := range props.Rules {
		field := fieldAt("rules", i)
		if err := checkRuleName(r.Name, field, seen); err != nil {
			return err
		}
		sel, err := compileTenantSelection(r.TenantSelection, field)
		if err != nil {
			return err
		}
		if len(r.Namespaces) == 0 {
			return errors.Errorf("%s.namespaces: name the namespaces", field)
		}
		for _, n := range r.Namespaces {
			if n == oam.SystemDefinitionNamespace || strings.HasPrefix(n, tenantNamespacePrefix) || strings.ContainsAny(n, "*?[") {
				return errors.Errorf("%s.namespaces: %q: name a namespace no Tenant or project owns, exactly", field, n)
			}
		}
		exp, err := parseExpiry(r.Expires, field+".expires")
		if err != nil {
			return err
		}
		s := src
		s.Rule, s.Report = r.Name, r.Report
		pr := platformRule{src: s, sel: sel, namespaces: r.Namespaces, configs: r.Configs, configMaps: r.ConfigMaps, secrets: r.Secrets, expires: exp}
		for j, k := range r.Rules {
			kf := fmt.Sprintf("%s.rules[%d]", field, j)
			if len(k.Kinds) == 0 || len(k.Verbs) == 0 {
				return errors.Errorf("%s: set kinds and verbs", kf)
			}
			ks, err := compileKinds(k.Kinds, kf+".kinds", false)
			if err != nil {
				return err
			}
			pr.kinds = append(pr.kinds, verbKinds{kinds: ks, verbs: k.Verbs})
		}
		if !pr.configs && !pr.configMaps && !pr.secrets && len(pr.kinds) == 0 {
			return errors.Errorf("%s: open configs, configMaps, secrets or rules", field)
		}
		p.platformRules = append(p.platformRules, pr)
	}
	return nil
}

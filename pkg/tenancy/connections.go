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

package tenancy

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/accessrules"
)

// PlatformConfigs are the Platform's connections between Tenants and its platform-namespace rules, from the
// Configs in vela-system. A Config that does not parse is left out.
func PlatformConfigs(ctx context.Context, c client.Reader) ([]accessrules.Connection, []accessrules.PlatformNamespaceRule, error) {
	var list configv1alpha1.ConfigList
	if err := c.List(ctx, &list, client.InNamespace(PlatformTenant())); err != nil {
		return nil, nil, client.IgnoreNotFound(err)
	}
	var conns []accessrules.Connection
	var rules []accessrules.PlatformNamespaceRule
	for i := range list.Items {
		cfg := &list.Items[i]
		template := PlatformTemplate(cfg)
		if template == "" || cfg.Spec.Properties == nil {
			continue
		}
		if _, err := accessrules.Parse(cfg.Namespace, cfg.Name, template, cfg.Spec.Properties.Raw); err != nil {
			continue
		}
		if template == accessrules.TemplateNamespaceAccess {
			var na accessrules.NamespaceAccess
			if json.Unmarshal(cfg.Spec.Properties.Raw, &na) == nil {
				conns = append(conns, na.Connections...)
			}
			continue
		}
		var pa accessrules.PlatformNamespaceAccess
		if json.Unmarshal(cfg.Spec.Properties.Raw, &pa) == nil {
			rules = append(rules, pa.Rules...)
		}
	}
	return conns, rules, nil
}

// PlatformTemplate is the access-rule template of cfg that the Tenant controller reads, namespace-access or
// platform-namespace-access, when cfg is in the system namespace; otherwise "".
func PlatformTemplate(cfg *configv1alpha1.Config) string {
	ref := cfg.Spec.TemplateRef
	if cfg.Namespace != PlatformTenant() || ref == nil || (ref.Namespace != "" && ref.Namespace != PlatformTenant()) {
		return ""
	}
	if ref.Name == accessrules.TemplateNamespaceAccess || ref.Name == accessrules.TemplatePlatformNamespaceAccess {
		return ref.Name
	}
	return ""
}

// Closed says why each part of rule, shared by tenant, reaches nobody: a receiver no connection covers, or a kind
// its connection does not open. Empty means everything in it is shared.
func Closed(tenants map[string]*v1alpha1.Tenant, conns []accessrules.Connection, tenant string, rule v1alpha1.SharingRule) []string {
	pl := &planner{s: State{Tenants: tenants, Connections: conns}}
	var out []string
	seen := map[string]bool{}
	report := func(msg string) {
		if !seen[msg] {
			seen[msg] = true
			out = append(out, msg)
		}
	}
	check := func(to string) {
		c := pl.connection(tenant, to)
		if c == nil {
			report(fmt.Sprintf("no connection to %s", to))
			return
		}
		for _, k := range []struct {
			names []string
			open  bool
			what  string
		}{{rule.Configs, c.Configs, "Configs"}, {rule.ConfigMaps, c.ConfigMaps, "ConfigMaps"}, {rule.Secrets, c.Secrets, "Secrets"}} {
			if len(k.names) > 0 && !k.open {
				report(fmt.Sprintf("connection %s does not open %s", c.Name, k.what))
			}
		}
	}
	for _, t := range rule.With.Tenants {
		check(t)
	}
	for _, p := range rule.With.Projects {
		if t, _, ok := strings.Cut(p, "/"); ok {
			check(t)
		}
	}
	return out
}

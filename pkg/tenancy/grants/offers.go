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
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Offer is one of the Platform's rules, and the Tenants and projects it is offered to.
type Offer struct {
	// Name is the rule's after its kind, and Config the one it is written in.
	Name, Title, Config string
	Tenants, Projects   []string
}

// OfferChange is who a rule is offered to from now on, and who no longer. A project is <tenant>/<project>.
type OfferChange struct {
	AddTenants, RemoveTenants, AddProjects, RemoveProjects []string
}

// Offers are the Platform's rules for Tenants and projects, as a hub admin reads them. A Config KubeVela does not read is
// left out, as nothing in it applies.
func Offers(ctx context.Context, reader client.Reader) ([]Offer, error) {
	var list configv1alpha1.ConfigList
	if err := reader.List(ctx, &list, client.InNamespace(tenancy.PlatformTenant())); err != nil {
		return nil, err
	}
	var out []Offer
	for i := range list.Items {
		cfg := &list.Items[i]
		kind := ruleKind(cfg)
		if kind == "" {
			continue
		}
		if _, err := accessrules.Parse(cfg.Namespace, cfg.Name, cfg.Spec.TemplateRef.Name, cfg.Spec.Properties.Raw); err != nil {
			continue
		}
		_, rules, err := rulesIn(cfg)
		if err != nil {
			return nil, err
		}
		for _, r := range rules {
			if !offerable(r) {
				continue
			}
			o := Offer{Config: cfg.Name, Tenants: namesIn(r, "tenants"), Projects: namesIn(r, "projects")}
			name, _ := r["name"].(string)
			o.Name = kind + name
			o.Title, _ = r["title"].(string)
			out = append(out, o)
		}
	}
	slices.SortFunc(out, func(a, b Offer) int { return strings.Compare(a.Name+" "+a.Config, b.Name+" "+b.Config) })
	return out, nil
}

// ChangeOffer writes in cfg who the rule called name is offered to, and leaves the rest of it as it is written, fields this
// KubeVela does not know included.
func ChangeOffer(cfg *configv1alpha1.Config, name string, change OfferChange) error {
	missing := fmt.Errorf("there is no %s for Tenants in Config %s", name, cfg.Name)
	kind := ruleKind(cfg)
	if kind == "" {
		return missing
	}
	props, rules, err := rulesIn(cfg)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(rules, func(r map[string]any) bool { n, _ := r["name"].(string); return offerable(r) && kind+n == name })
	if at < 0 {
		return missing
	}
	tenants, err := changeNames(namesIn(rules[at], "tenants"), change.AddTenants, change.RemoveTenants, name)
	if err != nil {
		return err
	}
	projects, err := changeNames(namesIn(rules[at], "projects"), change.AddProjects, change.RemoveProjects, name)
	if err != nil {
		return err
	}
	// An empty list says the rule is for nobody, which leaving it out would not.
	rules[at]["tenants"] = append([]string{}, tenants...)
	if delete(rules[at], "projects"); len(projects) > 0 {
		rules[at]["projects"] = projects
	}
	raw, err := json.Marshal(props)
	if err != nil {
		return err
	}
	cfg.Spec.Properties = &runtime.RawExtension{Raw: raw}
	return nil
}

func changeNames(names, add, remove []string, rule string) ([]string, error) {
	for _, n := range remove {
		if !slices.Contains(names, n) {
			return nil, fmt.Errorf("%s is not offered to %s", rule, n)
		}
	}
	names = slices.DeleteFunc(slices.Clone(names), func(n string) bool { return slices.Contains(remove, n) })
	for _, n := range add {
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	return names, nil
}

// ruleKind is how the names of cfg's rules start, or "" where it holds none.
func ruleKind(cfg *configv1alpha1.Config) string {
	ref := cfg.Spec.TemplateRef
	if ref == nil || cfg.Spec.Properties == nil || (ref.Namespace != "" && ref.Namespace != tenancy.PlatformTenant()) {
		return ""
	}
	switch ref.Name {
	case accessrules.TemplateClusterScopedAccess:
		return RuleCluster
	case accessrules.TemplatePlatformNamespaceAccess:
		return RuleNamespace
	}
	return ""
}

// rulesIn are cfg's properties, and the rules among them, as they are written: a change to a rule is one to the properties.
func rulesIn(cfg *configv1alpha1.Config) (map[string]any, []map[string]any, error) {
	var props map[string]any
	if err := json.Unmarshal(cfg.Spec.Properties.Raw, &props); err != nil {
		return nil, nil, fmt.Errorf("reading the rules of Config %s: %w", cfg.Name, err)
	}
	list, _ := props["rules"].([]any)
	var out []map[string]any
	for _, r := range list {
		if m, ok := r.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return props, out, nil
}

// offerable tells a rule for Tenants and projects from one for namespaces by their names or labels.
func offerable(rule map[string]any) bool { return rule["tenants"] != nil || rule["projects"] != nil }

func namesIn(rule map[string]any, field string) []string {
	list, _ := rule[field].([]any)
	var out []string
	for _, x := range list {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

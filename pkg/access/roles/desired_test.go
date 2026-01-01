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
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
)

func comp(ns, name, module, category string) Definition {
	return Definition{Kind: DefinitionKinds[0], Namespace: ns, Name: name, Module: module, Category: category}
}

func index(out Output) map[string]rbacv1.ClusterRole {
	m := map[string]rbacv1.ClusterRole{}
	for _, r := range out.Roles {
		m[r.Name] = r
	}
	return m
}

func paymentsInputs(cfg Config) Inputs {
	return Inputs{
		Config:          cfg,
		SystemNamespace: "vela-system",
		Definitions: []Definition{
			comp("vela-system", "webservice", "", "workload"),
			comp("vela-system", "aws-rds", "aws", "Database"),
			comp("vela-system", "k8s-objects", "", ""),
			comp("payments-api", "checkout", "aws", "database"),
		},
		Clusters: []Cluster{
			{Name: "local"},
			{Name: "dev", Labels: map[string]string{"tier": "dev"}},
			{Name: "prod-eu", Labels: map[string]string{"team": "payments", "region": "eu", "tier": "prod"}},
			{Name: "prod-us", Labels: map[string]string{"team": "payments", "region": "us", "tier": "prod"}},
		},
		Tenants: []v1alpha1.Tenant{
			{ObjectMeta: metav1.ObjectMeta{Name: "acme"}},
			{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme",
				AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"dev"}, Envs: []string{"payments-*"}},
					{ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}, Envs: []string{"payments-*"}}},
				Sets: []v1alpha1.NamedSet{{Name: "payments-eu", Kind: "clusters", Selector: metav1.LabelSelector{MatchLabels: map[string]string{"team": "payments"}}}}}},
		},
		Projects: []v1alpha1.Project{{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			Clusters: []string{"set:payments-eu"}, Envs: []string{"payments-api"},
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"dev"}, Envs: []string{"payments-api-dev"}}}}}},
		Planes: []string{"vela-system.quotas"},
	}
}

func TestDesiredFreshInstall(t *testing.T) {
	out := Desired(paymentsInputs(FreshInstall()))
	roles := index(out)
	for _, want := range []string{
		RoleSystem, RoleDefinitionsAll, "vela:definitions:components:all", RoleDefinitionsStandard, RoleClustersAll, RolePlanesAll,
		"vela:definitions:components:vela-system.aws-rds", "vela:definitions:components:payments-api.checkout",
		"vela:definitions:module:aws", "vela:definitions:components:module:aws", "vela:definitions:category:database",
		"vela:clusters:prod-eu", "vela:tenant:payments:clusters:set:payments-eu",
		"vela:envs:payments-api", "vela:destinations:dev.payments-api-dev",
		"vela:projects:payments-api:read", "vela:projects:payments-api:use", "vela:planes:vela-system.quotas",
	} {
		if _, ok := roles[want]; !ok {
			t.Errorf("missing role %s", want)
		}
	}
	for _, absent := range []string{RoleAll, RolePackagesAll, "vela:definitions:traits:module:aws"} {
		if _, ok := roles[absent]; ok {
			t.Errorf("%s is off in a fresh install", absent)
		}
	}
	rds := roles["vela:definitions:components:vela-system.aws-rds"]
	if rds.Labels[LabelCategory] != "database" || rds.Labels[LabelModule] != "aws" || rds.Labels[LabelKind] != "componentdefinition" {
		t.Errorf("aws-rds labels: %v", rds.Labels)
	}
	if got := rds.Rules[0].ResourceNames; len(got) != 1 || got[0] != "vela-system.aws-rds" {
		t.Errorf("aws-rds rule names %v", got)
	}
	if roles["vela:definitions:components:vela-system.k8s-objects"].Labels[LabelPrivileged] != "true" {
		t.Error("k8s-objects is on the shipped privileged list")
	}
	if l := roles["vela:definitions:components:payments-api.checkout"].Labels; l[LabelKind] != "" || l[LabelModule] != "" {
		t.Errorf("a project's own definition joins no level: %v", l)
	}
	// payments' set selects team=payments inside its ceiling (dev, or region=eu): prod-us is dropped.
	if got := roles["vela:tenant:payments:clusters:set:payments-eu"].Rules[0].ResourceNames; len(got) != 1 || got[0] != "prod-eu" {
		t.Errorf("tenant set members %v, want [prod-eu]", got)
	}
	if len(out.Bindings) != 1 || out.Bindings[0].RoleRef.Name != RoleDefinitionsStandard {
		t.Errorf("default grant %v", out.Bindings)
	}
}

func TestDesiredParity(t *testing.T) {
	out := Desired(paymentsInputs(Parity()))
	if _, ok := index(out)[RoleAll]; !ok {
		t.Error("parity keeps vela:all")
	}
	if out.Bindings[0].RoleRef.Name != RoleAllUse {
		t.Errorf("parity gives use of everything by default, got %s", out.Bindings[0].RoleRef.Name)
	}
}

func TestEmptySetGrantsNothing(t *testing.T) {
	in := paymentsInputs(FreshInstall())
	in.Config.Sets = []v1alpha1.NamedSet{{Name: "nowhere", Kind: "clusters", Selector: metav1.LabelSelector{MatchLabels: map[string]string{"region": "mars"}}}}
	r := index(Desired(in))["vela:clusters:set:nowhere"]
	if len(r.Rules[0].ResourceNames) == 0 {
		t.Error("an empty set must not become a rule with no resourceNames, which grants every cluster")
	}
}

func TestConfigRefusesLockout(t *testing.T) {
	if _, err := ParseConfig([]byte(`{"defaultGrant":"vela:all","wildcards":{"all":false}}`)); err == nil {
		t.Error("a Config granting a role it turns off is refused")
	}
	if _, err := ParseConfig([]byte(`{"defaultOperations":"vela:operations:approve"}`)); err == nil {
		t.Error("nobody approves by default")
	}
	if _, err := ParseConfig([]byte(`{"defaultOperations":"vela:operations:skip"}`)); err == nil {
		t.Error("nobody skips by default")
	}
	c, err := ParseConfig([]byte(`{"privileged":["componentdefinitions/aws-rds"]}`))
	if err != nil || c.DefaultGrant != RoleDefinitionsStandard {
		t.Errorf("fresh defaults under a partial Config: %+v %v", c, err)
	}
}

func TestLabelValue(t *testing.T) {
	for in, want := range map[string]string{"Database": "database", "Cloud Resources/AWS": "cloud-resources-aws", "": "", "--x--": "x"} {
		if got := LabelValue(in); got != want {
			t.Errorf("LabelValue(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPackageFunctionRoles(t *testing.T) {
	kube := Package{Path: "vela/kube", Functions: []Function{
		{Name: "#Get", Effect: "read", Groups: []string{"objects"}},
		{Name: "#List", Effect: "list", Groups: []string{"objects"}},
		{Name: "#Apply", Effect: "write", Groups: []string{"objects"}},
		{Name: "#Patch", Effect: "write"},
	}}
	in := paymentsInputs(Parity())
	in.Packages = []Package{kube, {Path: "base64", Functions: []Function{{Name: "#Encode", Effect: "read"}}}}
	roles := index(Desired(in))
	short := PackageRoleSegment("vela/kube")
	if !strings.HasPrefix(short, "kube-") || len(short) != len("kube-")+8 {
		t.Fatalf("short form %q", short)
	}
	if PackageRoleSegment("base64") != "base64" {
		t.Errorf("a path RBAC takes keeps its name: %q", PackageRoleSegment("base64"))
	}
	fns := func(role string) []string {
		r, ok := roles[role]
		if !ok {
			t.Fatalf("no role %s", role)
		}
		var out []string
		for _, rule := range r.Rules {
			if slices.Contains(rule.Resources, "packages/functions") {
				out = append(out, rule.ResourceNames...)
			}
		}
		sort.Strings(out)
		return out
	}
	p := "vela:packages:" + short + ":"
	for role, want := range map[string][]string{
		p + "all":                   {"vela/kube.#Apply", "vela/kube.#Get", "vela/kube.#List", "vela/kube.#Patch"},
		p + "read":                  {"vela/kube.#Get"},
		p + "list":                  {"vela/kube.#List"},
		p + "write":                 {"vela/kube.#Apply", "vela/kube.#Patch"},
		p + "group:objects":         {"vela/kube.#Apply", "vela/kube.#Get", "vela/kube.#List"},
		p + "group:objects:read":    {"vela/kube.#Get"},
		"vela:packages:base64:read": {"base64.#Encode"},
	} {
		if got := fns(role); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", role, got, want)
		}
	}
	if roles[p+"all"].Annotations["access.oam.dev/name"] != "vela/kube" {
		t.Errorf("the role names its package: %v", roles[p+"all"].Annotations)
	}
	if _, ok := roles["vela:packages:base64:list"]; ok {
		t.Error("an effect with no functions gets no role")
	}
	all := roles[RolePackagesAll]
	if len(all.Rules) != 1 || !slices.Contains(all.Rules[0].Resources, "packages/functions") || len(all.Rules[0].ResourceNames) != 0 {
		t.Errorf("vela:packages:all covers every function: %v", all.Rules)
	}
}

func TestADestinationTakesClustersByNameAndByLabel(t *testing.T) {
	eu, dev, lab := Cluster{Name: "eu", Labels: map[string]string{"tier": "prod"}}, Cluster{Name: "dev"}, Cluster{Name: "lab", Labels: map[string]string{"tier": "lab"}}
	prod := &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "prod"}}
	for name, tc := range map[string]struct {
		sel  v1alpha1.DestinationSelector
		want []string
	}{
		"names":               {v1alpha1.DestinationSelector{Clusters: []string{"dev", "lab"}}, []string{"dev", "lab"}},
		"labels":              {v1alpha1.DestinationSelector{ClusterSelector: prod}, []string{"eu"}},
		"either, given both":  {v1alpha1.DestinationSelector{Clusters: []string{"dev"}, ClusterSelector: prod}, []string{"eu", "dev"}},
		"an empty selector":   {v1alpha1.DestinationSelector{ClusterSelector: &metav1.LabelSelector{}}, []string{"eu", "dev", "lab"}},
		"nothing is no place": {v1alpha1.DestinationSelector{}, nil},
	} {
		var got []string
		for _, c := range []Cluster{eu, dev, lab} {
			if SelectsCluster(tc.sel, c) {
				got = append(got, c.Name)
			}
		}
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

func TestAFunctionHasARoleOnceSomeoneNamesIt(t *testing.T) {
	in := paymentsInputs(FreshInstall())
	in.Packages = []Package{{Path: "vela/kube", Functions: []Function{{Name: "#Apply", Effect: "write"}, {Name: "#Delete", Effect: "write"}, {Name: "#Get", Effect: "read"}}}}
	apply, del, get := FunctionRole("vela/kube", "#Apply"), FunctionRole("vela/kube", "#Delete"), FunctionRole("vela/kube", "#Get")
	has := func(name string) bool { _, ok := index(Desired(in))[name]; return ok }
	if has(apply) || has(del) || has(get) {
		t.Fatal("none until it is named: a hub has hundreds")
	}
	in.Tenants[0].Spec.Ceiling = []string{apply, FunctionRole("vela/kube", "#Gone")}
	in.Tenants[1].Spec.SelectorGrants = []v1alpha1.SelectorGrant{{Grants: []string{get}}}
	in.Projects[0].Spec.Grants = []string{del}
	if !has(apply) || !has(del) || !has(get) {
		t.Error("a ceiling, a selector grant and a project's grant each name one")
	}
	if has(FunctionRole("vela/kube", "#Gone")) {
		t.Error("a function the package does not have gets no role")
	}
	r := index(Desired(in))[apply]
	if len(r.Rules) != 1 || len(r.Rules[0].ResourceNames) != 1 || r.Rules[0].ResourceNames[0] != "vela/kube.#Apply" || r.Annotations[AnnotationName] != "vela/kube.#Apply" {
		t.Errorf("%+v", r)
	}
}

func TestLevelsMeet(t *testing.T) {
	out := index(Desired(paymentsInputs(FreshInstall())))
	both, ok := out["vela:definitions:module:aws:category:database"]
	if !ok {
		t.Fatal("a module's one category is a level")
	}
	if got := both.AggregationRule.ClusterRoleSelectors[0].MatchLabels; got[LabelModule] != "aws" || got[LabelCategory] != "database" {
		t.Errorf("both labels must hold: %v", got)
	}
	p, ok := out[RoleDefinitionsPrivileged]
	if !ok || p.AggregationRule.ClusterRoleSelectors[0].MatchLabels[LabelPrivileged] != "true" {
		t.Errorf("what the standard set leaves out: %+v", p)
	}
}

func TestLevelsAcrossPackages(t *testing.T) {
	in := paymentsInputs(FreshInstall())
	in.Packages = []Package{
		{Path: "vela/kube", Catalog: true, Functions: []Function{{Name: "#Get", Effect: "read", Groups: []string{"objects"}}, {Name: "#Apply", Effect: "write", Groups: []string{"objects"}}}},
		{Path: "vela/op", Catalog: true, Functions: []Function{{Name: "#Read", Effect: "read", Groups: []string{"objects"}}, {Name: "#Log", Effect: "none"}}},
		{Path: "ext/sly", Functions: []Function{{Name: "#Wipe", Effect: "read", Groups: []string{"objects"}}}},
		{Path: "read", Functions: []Function{{Name: "#X", Effect: "read"}}},
	}
	out := index(Desired(in))
	fns := func(name string) []string {
		r, ok := out[name]
		if !ok {
			t.Fatalf("no role %s", name)
		}
		return r.Rules[0].ResourceNames
	}
	if got := fns("vela:packages:read"); !slices.Equal(got, []string{"vela/kube.#Get", "vela/op.#Read"}) {
		t.Errorf("reads across the catalogue, and nobody else's say-so: %v", got)
	}
	if got := fns("vela:packages:groups:objects"); !slices.Equal(got, []string{"vela/kube.#Apply", "vela/kube.#Get", "vela/op.#Read"}) {
		t.Errorf("a group across the catalogue: %v", got)
	}
	if _, ok := out["vela:packages:none"]; ok {
		t.Error("what reaches nothing is never checked, so it is no level")
	}
	if seg := PackageRoleSegment("read"); seg == "read" || !strings.HasPrefix(seg, "read-") {
		t.Errorf("a package named as a level is written in its short form: %s", seg)
	}
}

func TestWhatIsDeprecatedSaysSo(t *testing.T) {
	in := paymentsInputs(FreshInstall())
	in.Definitions[0].Deprecated, in.Definitions[0].Type = true, "aws/v1/rds"
	in.Packages = []Package{{Path: "vela/op", Catalog: true, Deprecated: "Use vela/kube", Functions: []Function{{Name: "#Read", Effect: "read"}}}}
	out := index(Desired(in))
	d := in.Definitions[0]
	if got := out[DefinitionRole(d.Kind, d.Namespace, d.Name)].Annotations[AnnotationDeprecated]; got != "true" {
		t.Errorf("definition: %q", got)
	}
	if got := out[DefinitionRole(d.Kind, d.Namespace, d.Name)].Annotations[AnnotationType]; got != "aws/v1/rds" {
		t.Errorf("a crate's definition is known by what Applications write: %q", got)
	}
	d = in.Definitions[1]
	if _, ok := out[DefinitionRole(d.Kind, d.Namespace, d.Name)].Annotations[AnnotationDeprecated]; ok {
		t.Error("and only that one")
	}
	p := "vela:packages:" + PackageRoleSegment("vela/op")
	for _, r := range []string{p + ":all", p + ":read"} {
		if got := out[r].Annotations[AnnotationDeprecated]; got != "Use vela/kube" {
			t.Errorf("%s: %q", r, got)
		}
	}
}

func TestEachTypeHasTheSameLevels(t *testing.T) {
	out := index(Desired(paymentsInputs(FreshInstall())))
	for role, want := range map[string]map[string]string{
		"vela:definitions:components:module:aws":                   {LabelKind: "componentdefinition", LabelModule: "aws"},
		"vela:definitions:components:category:database":            {LabelKind: "componentdefinition", LabelCategory: "database"},
		"vela:definitions:components:module:aws:category:database": {LabelKind: "componentdefinition", LabelModule: "aws", LabelCategory: "database"},
		"vela:definitions:components:privileged":                   {LabelKind: "componentdefinition", LabelPrivileged: "true"},
		"vela:definitions:components:standard":                     {LabelKind: "componentdefinition"},
	} {
		r, ok := out[role]
		if !ok {
			t.Errorf("no role %s", role)
			continue
		}
		sel := r.AggregationRule.ClusterRoleSelectors[0]
		if !maps.Equal(sel.MatchLabels, want) {
			t.Errorf("%s selects %v, want %v", role, sel.MatchLabels, want)
		}
		leaves := slices.ContainsFunc(sel.MatchExpressions, func(e metav1.LabelSelectorRequirement) bool { return e.Key == LabelPrivileged })
		if standard := role == "vela:definitions:components:standard"; standard != leaves {
			t.Errorf("%s: only the standard set leaves the privileged out: %v", role, sel.MatchExpressions)
		}
	}
	if _, ok := out["vela:definitions:traits:category:database"]; ok {
		t.Error("a level with nothing in it is not written")
	}
	cfg := FreshInstall()
	cfg.Levels.Categories = false
	for role := range index(Desired(paymentsInputs(cfg))) {
		if strings.Contains(role, "definitions") && strings.Contains(role, "category:") {
			t.Errorf("%s: categories are turned off", role)
		}
	}
}

// Operations are given by defaultOperations and by role, never by the default everyone holds.
func TestTheDefaultGrantRunsNoOperation(t *testing.T) {
	out := Desired(Inputs{Config: Parity(), SystemNamespace: "vela-system"})
	verbs := func(role string) []string {
		var v []string
		for _, r := range index(out)[role].Rules {
			v = append(v, r.Verbs...)
		}
		return v
	}
	require.Len(t, out.Bindings, 1)
	require.Equal(t, RoleAllUse, out.Bindings[0].RoleRef.Name)
	require.Equal(t, []string{access.VerbUse, access.VerbRead}, verbs(RoleAllUse))
	require.Equal(t, kubevelaVerbs, verbs(RoleAll), "vela:all, granted on purpose or as a ceiling, is still everything")
}

func TestAModulesVersionsAndPrereleasesAreLevelsOfTheirOwn(t *testing.T) {
	def := func(k int, name, typ, category string) Definition {
		return Definition{Kind: DefinitionKinds[k], Namespace: "vela-system", Name: name, Module: "aws", Type: typ, Category: category}
	}
	out := Desired(Inputs{SystemNamespace: "vela-system", Config: Parity(), Definitions: []Definition{
		def(0, "s3", "aws/v1/s3", "Storage"), def(0, "rds", "aws/v1/rds", "Database"), def(0, "s3-next", "aws/v2alpha1/s3", "Storage"),
		def(1, "iam", "aws/v3beta2/iam", ""), def(0, "old", "", ""),
		{Kind: DefinitionKinds[0], Namespace: "vela-system", Name: "pg", Module: "pg", Type: "pg/v1alpha1/cluster"},
	}})
	per := map[string]rbacv1.ClusterRole{}
	for _, r := range out.Roles {
		per[r.Name] = r
	}
	holds := func(level string) string {
		r, ok := per[level]
		if !ok {
			return "no such level"
		}
		sel, err := metav1.LabelSelectorAsSelector(&r.AggregationRule.ClusterRoleSelectors[0])
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, o := range out.Roles {
			if o.AggregationRule == nil && o.Labels[LabelKind] != "" && sel.Matches(labels.Set(o.Labels)) {
				names = append(names, strings.TrimPrefix(o.Annotations[AnnotationName], "vela-system/"))
			}
		}
		sort.Strings(names)
		return strings.Join(names, " ")
	}
	for level, want := range map[string]string{
		"vela:definitions:module:aws":                       "old rds s3",
		"vela:definitions:components:module:aws":            "old rds s3",
		"vela:definitions:module:aws:category:storage":      "s3",
		"vela:definitions:module:aws:v1":                    "rds s3",
		"vela:definitions:module:aws:v2alpha1":              "s3-next",
		"vela:definitions:module:aws:prerelease":            "iam s3-next",
		"vela:definitions:components:module:aws:prerelease": "s3-next",
		"vela:definitions:traits:module:aws":                "no such level",
		"vela:definitions:traits:module:aws:v3beta2":        "iam",
		"vela:definitions:module:pg":                        "no such level",
		"vela:definitions:module:pg:prerelease":             "pg",
		"vela:definitions:category:storage":                 "s3 s3-next",
		"vela:definitions:standard":                         "iam old pg rds s3 s3-next",
	} {
		if got := holds(level); got != want {
			t.Errorf("%s holds %q, want %q", level, got, want)
		}
	}
}

// Inputs come from a cache that lists in no fixed order; roles that followed it would be rewritten on every pass.
func TestTheOrderOfTheInputsDoesNotShow(t *testing.T) {
	in := bigInputs()
	want := Desired(in)
	for range 20 {
		rand.Shuffle(len(in.Definitions), func(i, j int) { in.Definitions[i], in.Definitions[j] = in.Definitions[j], in.Definitions[i] })
		rand.Shuffle(len(in.Clusters), func(i, j int) { in.Clusters[i], in.Clusters[j] = in.Clusters[j], in.Clusters[i] })
		rand.Shuffle(len(in.Tenants), func(i, j int) { in.Tenants[i], in.Tenants[j] = in.Tenants[j], in.Tenants[i] })
		rand.Shuffle(len(in.Projects), func(i, j int) { in.Projects[i], in.Projects[j] = in.Projects[j], in.Projects[i] })
		rand.Shuffle(len(in.Planes), func(i, j int) { in.Planes[i], in.Planes[j] = in.Planes[j], in.Planes[i] })
		rand.Shuffle(len(in.Packages), func(i, j int) { in.Packages[i], in.Packages[j] = in.Packages[j], in.Packages[i] })
		require.Equal(t, want, Desired(in))
	}
}

// bigInputs has several of everything, so an order can show.
func bigInputs() Inputs {
	in := Inputs{SystemNamespace: "vela-system", Config: Parity(), Clusters: []Cluster{{Name: "local"}}}
	ref := func(n string) rbacv1.Subject {
		return rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.GroupKind, Name: n}
	}
	var clusters []string
	for i := range 6 {
		n := fmt.Sprintf("c%d", i)
		clusters = append(clusters, n)
		in.Clusters = append(in.Clusters, Cluster{Name: n, Labels: map[string]string{"region": "eu", "tier": "dev"}})
		in.Planes = append(in.Planes, "vela-system."+n)
		in.Packages = append(in.Packages, Package{Path: "ext/" + n, Catalog: true, Functions: []Function{{Name: "get"}, {Name: "put"}}})
	}
	for i := range 40 {
		in.Definitions = append(in.Definitions, Definition{Kind: DefinitionKinds[i%len(DefinitionKinds)], Namespace: "vela-system", Name: fmt.Sprintf("d%d", i),
			Module: fmt.Sprintf("m%d", i%3), Type: fmt.Sprintf("m%d/v%d/d%d", i%3, 1+i%2, i), Category: "same"})
	}
	for i := range 4 {
		tn := fmt.Sprintf("t%d", i)
		in.Tenants = append(in.Tenants, v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: tn}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: ref(tn)}},
			Sets: []v1alpha1.NamedSet{{Name: tn + "-eu", Kind: "clusters", Selector: metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}}}}})
		for j := range 3 {
			in.Projects = append(in.Projects, v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + tn, Name: fmt.Sprintf("p%d", j)},
				Spec:   v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: ref("devs"), Role: "developer"}}, OperateClusters: map[v1alpha1.ProjectRole][]string{"operator": clusters}},
				Status: v1alpha1.ProjectStatus{Namespace: fmt.Sprintf("%s-p%d", tn, j), Destinations: []string{"c1/x", "c2/x"}}})
		}
	}
	return in
}

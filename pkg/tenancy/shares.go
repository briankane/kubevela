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
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/accessrules"
)

// Reach is a Tenant that another may share with, and the connection that lets it.
type Reach struct {
	Tenant     string
	Connection accessrules.Connection
}

// SharesWith are the Tenants that tenant may share with, by name: each at or below the end of a connection from it, or from
// one above it.
func SharesWith(tenants map[string]*v1alpha1.Tenant, conns []accessrules.Connection, tenant string) []Reach {
	pl := &planner{s: State{Tenants: tenants, Connections: conns}}
	var out []Reach
	for _, to := range sortedKeys(tenants) {
		if to == tenant {
			continue
		}
		if c := pl.connection(tenant, to); c != nil {
			out = append(out, Reach{Tenant: to, Connection: *c})
		}
	}
	return out
}

// SharedWithIt are the connections to tenant, or to one above it.
func SharedWithIt(tenants map[string]*v1alpha1.Tenant, conns []accessrules.Connection, tenant string) []accessrules.Connection {
	chain := (&planner{s: State{Tenants: tenants}}).chain(tenant)
	return slices.DeleteFunc(slices.Clone(conns), func(c accessrules.Connection) bool { return !inChain(chain, c.To) })
}

// Things that can be shared: a Config, a ConfigMap, a Secret, or with verbs, an object of another kind.
const (
	ShareConfig    = "config"
	ShareConfigMap = "configmap"
	ShareSecret    = "secret"
)

// Thing is something shared: a kind of ShareConfig, ShareConfigMap or ShareSecret, or Kind.version[.group], and a name, globs
// allowed.
type Thing struct{ Kind, Name string }

// ParseThing reads <kind>/<name>.
func ParseThing(v string) (Thing, error) {
	kind, name, ok := strings.Cut(v, "/")
	if !ok || name == "" || strings.Contains(name, "/") {
		return Thing{}, fmt.Errorf("%q is not <kind>/<name>, such as config/registry or secret/api-key", v)
	}
	if _, err := path.Match(name, ""); err != nil {
		return Thing{}, fmt.Errorf("%q is not a name or a glob", name)
	}
	switch short := strings.ToLower(kind); short {
	case ShareConfig, ShareConfigMap, ShareSecret:
		return Thing{short, name}, nil
	}
	if !strings.Contains(kind, ".") {
		return Thing{}, fmt.Errorf("%q is not config, configmap, secret or another kind as Kind.version.group, such as Deployment.v1.apps", kind)
	}
	return Thing{kind, name}, nil
}

func (t Thing) String() string { return t.Kind + "/" + t.Name }

// Things are what rule shares.
func Things(rule v1alpha1.SharingRule) []Thing {
	var out []Thing
	for _, k := range []struct {
		kind  string
		names []string
	}{{ShareConfig, rule.Configs}, {ShareConfigMap, rule.ConfigMaps}, {ShareSecret, rule.Secrets}} {
		for _, n := range k.names {
			out = append(out, Thing{k.kind, n})
		}
	}
	for _, o := range rule.Objects {
		for _, n := range o.Names {
			out = append(out, Thing{o.Kind, n})
		}
	}
	return out
}

// Opens reports whether c lets things of kind through, for verbs where it is not one KubeVela shares for reading.
func Opens(c accessrules.Connection, kind string, verbs []string) bool {
	switch kind {
	case ShareConfig:
		return c.Configs
	case ShareConfigMap:
		return c.ConfigMaps
	case ShareSecret:
		return c.Secrets
	}
	return slices.ContainsFunc(c.Rules, func(r accessrules.ConnectionRule) bool {
		return slices.Contains(r.Kinds, kind) && !slices.ContainsFunc(verbs, func(v string) bool { return !slices.Contains(r.Verbs, v) })
	})
}

// Targets are whom a rule shares with: Tenants, and projects as <tenant>/<project>.
func Targets(with v1alpha1.SharingTargets) []string {
	return slices.Concat(with.Tenants, with.Projects)
}

func targets(list []string) v1alpha1.SharingTargets {
	var out v1alpha1.SharingTargets
	for _, t := range list {
		if strings.Contains(t, "/") {
			out.Projects = append(out.Projects, t)
		} else {
			out.Tenants = append(out.Tenants, t)
		}
	}
	return out
}

func sameTargets(a, b v1alpha1.SharingTargets) bool {
	x, y := Targets(a), Targets(b)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(slices.Compact(x), slices.Compact(y))
}

// names is where rule keeps the names of kind, for verbs where it takes them.
func names(rule *v1alpha1.SharingRule, kind string, verbs []string) *[]string {
	switch kind {
	case ShareConfig:
		return &rule.Configs
	case ShareConfigMap:
		return &rule.ConfigMaps
	case ShareSecret:
		return &rule.Secrets
	}
	for i := range rule.Objects {
		if o := &rule.Objects[i]; o.Kind == kind && slices.Equal(o.Verbs, verbs) {
			return &o.Names
		}
	}
	rule.Objects = append(rule.Objects, v1alpha1.SharedObjects{Kind: kind, Verbs: verbs})
	return &rule.Objects[len(rule.Objects)-1].Names
}

// Share is rules with things shared with each of with, beside what is shared already. verbs are for things of other kinds.
func Share(rules []v1alpha1.SharingRule, with []string, things []Thing, verbs []string) []v1alpha1.SharingRule {
	out := copied(rules)
	to := targets(with)
	i := slices.IndexFunc(out, func(r v1alpha1.SharingRule) bool { return sameTargets(r.With, to) })
	if i < 0 {
		out = append(out, v1alpha1.SharingRule{With: to})
		i = len(out) - 1
	}
	for _, t := range things {
		if at := names(&out[i], t.Kind, verbs); !slices.Contains(*at, t.Name) {
			*at = append(*at, t.Name)
		}
	}
	return out
}

// Unshare is rules without things for each of with, who keep the rest of what they are shared, as everybody else does. It is
// an error where one of things is not shared with one of with, by itself.
func Unshare(rules []v1alpha1.SharingRule, with []string, things []Thing) ([]v1alpha1.SharingRule, error) {
	out := copied(rules)
	for _, who := range with {
		for _, t := range things {
			if err := isShared(out, who, t); err != nil {
				return nil, err
			}
		}
		var next []v1alpha1.SharingRule
		for _, r := range out {
			has := slices.ContainsFunc(things, func(t Thing) bool { return slices.Contains(Things(r), t) })
			if !has || !slices.Contains(Targets(r.With), who) {
				next = append(next, r)
				continue
			}
			if others := slices.DeleteFunc(Targets(r.With), func(x string) bool { return x == who }); len(others) > 0 {
				rest := copied([]v1alpha1.SharingRule{r})[0]
				rest.With = targets(others)
				next = append(next, rest)
			}
			left := copied([]v1alpha1.SharingRule{r})[0]
			left.With = targets([]string{who})
			drop := func(kind string, from []string) []string {
				if from = slices.DeleteFunc(from, func(n string) bool { return slices.Contains(things, Thing{kind, n}) }); len(from) == 0 {
					return nil
				}
				return from
			}
			left.Configs, left.ConfigMaps, left.Secrets = drop(ShareConfig, left.Configs), drop(ShareConfigMap, left.ConfigMaps), drop(ShareSecret, left.Secrets)
			for i := range left.Objects {
				left.Objects[i].Names = drop(left.Objects[i].Kind, left.Objects[i].Names)
			}
			left.Objects = slices.DeleteFunc(left.Objects, func(o v1alpha1.SharedObjects) bool { return len(o.Names) == 0 })
			if len(Things(left)) > 0 {
				next = append(next, left)
			}
		}
		out = next
	}
	return out, nil
}

func isShared(rules []v1alpha1.SharingRule, who string, t Thing) error {
	tenant, _, isProject := strings.Cut(who, "/")
	wider := ""
	for _, r := range rules {
		to := Targets(r.With)
		for _, x := range Things(r) {
			same := x == t
			if covers, _ := path.Match(x.Name, t.Name); x.Kind != t.Kind || !covers && !same {
				continue
			}
			switch {
			case same && slices.Contains(to, who):
				return nil
			case slices.Contains(to, who):
				wider = fmt.Sprintf("%s is shared with %s as part of %s", t, who, x)
			case isProject && slices.Contains(to, tenant):
				wider = fmt.Sprintf("%s is shared with all of Tenant %s, not with %s by itself", x, tenant, who)
			}
		}
	}
	if wider == "" {
		wider = fmt.Sprintf("%s is not shared with %s", t, who)
	}
	return fmt.Errorf("%s", wider)
}

func copied(rules []v1alpha1.SharingRule) []v1alpha1.SharingRule {
	out := make([]v1alpha1.SharingRule, 0, len(rules)+1)
	for i := range rules {
		out = append(out, *rules[i].DeepCopy())
	}
	return out
}

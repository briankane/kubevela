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
package cli

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
)

// memberAnswer is what the hub tells a project's own people of one thing: they may read neither its bindings nor the roles.
type memberAnswer struct {
	allowed   bool
	role, why string
	from      []string
}

// askAsMember answers verb on thing for project from what the hub says is granted to it.
func askAsMember(ctx context.Context, c client.Client, verb, thing, project string) (*memberAnswer, error) {
	group, resource, name, err := parseThing(thing)
	if err != nil {
		return nil, err
	}
	kind, ok := roles.KindByResource(resource)
	if !ok || verb != access.VerbUse || group != roles.GroupCore {
		return nil, ui.Exit(ui.CodeNotPermitted, "only a hub admin may ask whether a project may %s %s. vela access grantable --project %s --granted shows what it is granted", verb, thing, project)
	}
	g, st, err := grantedTo(ctx, c, project)
	if err != nil {
		return nil, err
	}
	home, def := access.SplitQualifiedName(name)
	i := slices.IndexFunc(st.Options, func(o views.GrantOption) bool { return o.Role == roles.DefinitionRole(kind, home, def) })
	if i < 0 {
		return &memberAnswer{why: fmt.Sprintf("there is no %s %s that %s may be granted", resource, name, g)}, nil
	}
	o := st.Options[i]
	if from := grantedFrom(o); len(from) > 0 {
		return &memberAnswer{allowed: true, role: o.Role, from: from, why: fmt.Sprintf("%s has %s, %s", g, o.Name, strings.Join(from, ", "))}, nil
	}
	return &memberAnswer{role: o.Role, why: fmt.Sprintf("%s is not granted to %s. An admin of Tenant %s grants it: vela access grant %s --project %s/%s",
		o.Name, g, g.tenant, o.Name, g.tenant, g.name)}, nil
}

func grantedTo(ctx context.Context, c client.Client, project string) (*grantee, *views.GrantOptionsStatus, error) {
	g := &grantee{project: project}
	if err := g.resolve(ctx, c); err != nil {
		return nil, nil, err
	}
	st, err := grantOptions(ctx, c, g.namespace, views.GrantOptionsSpec{})
	return g, st, err
}

// grantedFrom is where a project has o from: none where it does not have it.
func grantedFrom(o views.GrantOption) []string {
	var out []string
	if o.Granted {
		out = append(out, "granted to it")
	}
	for _, x := range o.From {
		out = append(out, "from "+x)
	}
	return out
}

// listedAnyway reports whether what name gives is shown by other lines: each definition in a group has its own, and a
// package's line stands for its functions and for the parts of it, as packages does for all of them.
func listedAnyway(name string, has map[string]bool) bool {
	kind, rest, _ := strings.Cut(name, "/")
	switch {
	case has["packages"] && (kind == "package" || kind == "function" || strings.HasPrefix(name, "packages:")):
		return true
	case kind == "category", kind == "module", strings.HasPrefix(name, "definitions"):
		return true
	case kind == "function":
		i := strings.LastIndex(rest, ".")
		return i > 0 && has["package/"+rest[:i]]
	case strings.HasPrefix(name, "package"):
		whole, _, part := strings.Cut(name, ":")
		return part && has[whole]
	}
	return false
}

// listAsMember is what vela access list shows a project's own people. Who else is in it is for those who may read its bindings.
func listAsMember(ctx context.Context, c client.Client, project string) (map[string][]string, error) {
	g, st, err := grantedTo(ctx, c, project)
	if err != nil {
		return nil, err
	}
	has := map[string]bool{}
	for _, o := range st.Options {
		has[o.Name] = o.Granted || len(o.From) > 0
	}
	out := map[string][]string{}
	for _, o := range st.Options {
		if from := grantedFrom(o); len(from) > 0 && (o.Granted || !listedAnyway(o.Name, has)) {
			tier := "platform rules"
			if o.Role != "" {
				tier = tierOf(o.Role)
			}
			out[tier] = append(out[tier], o.Name+", "+strings.Join(from, ", "))
		}
	}
	people, err := projectPeople(ctx, c, g.namespace)
	switch {
	case err == nil && len(people) > 0:
		out["people"] = people
	case err != nil && !apierrors.IsForbidden(err):
		return nil, err
	}
	if m, err := belongTo(ctx, c, "projects", ""); err == nil {
		for _, x := range m.Projects {
			if x.Namespace == g.namespace {
				out["destinations now"] = x.Destinations
				out["your roles"] = []string{cmp.Or(rolesOf(x.Roles, x.Assumes), "none")}
			}
		}
	}
	return out, nil
}

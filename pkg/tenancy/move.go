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
	"slices"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

// MoveProblems are why the project in namespace ns may not move from Tenant from: what of its own it would lose. s has
// it in its new Tenant already, and before and after are the plans on either side. What the old Tenant withholds too is
// no reason to stay.
func MoveProblems(s State, before, after Plan, ns, from string) []v1alpha1.ObjectProblem {
	var out []v1alpha1.ObjectProblem
	if s.SharedNamespaces[from] == ns {
		out = append(out, v1alpha1.ObjectProblem{Kind: "Namespace", Name: ns,
			Reason: fmt.Sprintf("namespace %s also holds what Tenant %s shares: point its spec.namespace elsewhere first", ns, from)})
	}
	in, then, now := s.Projects[ns], before.Projects[ns], after.Projects[ns]
	if in == nil || now == nil {
		return out
	}
	is := func(kind, name string) func(v1alpha1.ObjectProblem) bool {
		return func(o v1alpha1.ObjectProblem) bool { return o.Kind == kind && o.Name == name }
	}
	for _, p := range now.Problems {
		if then == nil || !slices.ContainsFunc(then.Problems, is(p.Kind, p.Name)) {
			out = append(out, p)
		}
	}
	// A grant a ceiling allows in part is given in part, with nothing said of the rest.
	to := roles.Chain(ProjectTenant(in), s.Tenants)
	old := roles.Chain(from, s.Tenants)
	for _, g := range in.Spec.Grants {
		if msg := WithinCeiling(g, to, s.Roles); msg != "" && WithinCeiling(g, old, s.Roles) == "" && !slices.ContainsFunc(out, is("Grant", g)) {
			out = append(out, v1alpha1.ObjectProblem{Kind: "Grant", Name: g, Reason: msg})
		}
	}
	return out
}

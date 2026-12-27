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

package access

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
)

// What is held, indexed, answers exactly as reading its rules one by one, and names the same binding.
func TestHeldAnswersAsItsRulesDo(t *testing.T) {
	r := rand.New(rand.NewSource(7)) //nolint:gosec // a repeatable test
	pick := func(from ...string) []string {
		var out []string
		for i := 0; i <= r.Intn(2); i++ {
			out = append(out, from[r.Intn(len(from))])
		}
		return out
	}
	for round := 0; round < 300; round++ {
		var grants []grant
		for i := 0; i < 6; i++ {
			g := grant{binding: fmt.Sprint(i)}
			for j := 0; j < 3; j++ {
				rule := rbacv1.PolicyRule{Verbs: pick("use", "read", "*"), APIGroups: pick("core", "cue", "*"), Resources: pick("a", "b", "p/f", "*/f", "*")}
				if r.Intn(3) > 0 {
					rule.ResourceNames = pick("x", "y", "z")
				}
				g.rules = append(g.rules, rule)
			}
			grants = append(grants, g)
		}
		h := newHeld(grants)
		for _, verb := range []string{"use", "read", "other"} {
			for _, res := range []string{"a", "b", "p/f", "q/f", "q"} {
				for _, name := range []string{"", "x", "y", "w"} {
					req := Request{Verb: verb, Group: "core", Resource: res, Name: name}
					want := refused
					for _, g := range grants {
						if g.allows(req) {
							want = g.decision()
							break
						}
					}
					got, err := h.Decide(t.Context(), req)
					require.NoError(t, err)
					require.Equal(t, want, got, "%v of %v", req, grants)
				}
			}
		}
	}
}

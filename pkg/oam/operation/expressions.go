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

package operation

import (
	"context"
	"encoding/json"
	"strings"

	celengine "github.com/kubevela/pkg/cel"

	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

// holdsExpression reports whether s is worked out as its step starts.
func holdsExpression(s string) bool { return strings.Contains(s, "$(") }

// ClusterGiven is the cluster d names, in an Operation given params. It is "" when d names none, and when that depends on
// more than params, so cannot be told before the step starts.
func (d Dispatch) ClusterGiven(params map[string]interface{}) string {
	return clusterGiven(d.Cluster, params)
}

func clusterGiven(name string, params map[string]interface{}) string {
	if !holdsExpression(name) {
		return name
	}
	raw, err := json.Marshal(name)
	if err != nil {
		return ""
	}
	plan, err := celexpr.Vela.PlanJSON(raw)
	if err != nil {
		return ""
	}
	for _, e := range celexpr.Roots {
		for _, r := range plan.Reads(e.Name) {
			if e.Name != propexpr.ContextIdent || len(r.Path) < 2 || r.Path[0] != velaprocess.ContextOperationParams {
				return ""
			}
		}
	}
	given := celengine.ResolverFunc(func(context.Context, []celengine.Read) (interface{}, error) {
		return map[string]interface{}{velaprocess.ContextOperationParams: params}, nil
	})
	out, err := plan.Eval(context.Background(), map[string]celengine.Resolver{propexpr.ContextIdent: given}, celengine.TreeOptions{})
	if err != nil {
		return ""
	}
	cluster, _ := out.(string)
	return cluster
}

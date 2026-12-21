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

package crate

import (
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/cue/condition"
	"github.com/oam-dev/kubevela/pkg/definition"
)

// readsTheCluster says whether a line's enabled can change between two
// decisions: only a condition importing a package reads anything but the
// parameters and context Decide was given.
func readsTheCluster(cond *condition.File) bool {
	return cond != nil && len(cond.Imports()) > 0
}

// conditionSource is the SourceDefinition re-reading line apiVersion's
// enabled live: the condition with its parameter and context bound to in,
// the values Decide read it with, so only what it reads from the cluster can
// change its output.
func conditionSource(crateName, apiVersion string, cond *condition.File, in condition.Inputs) (map[string]interface{}, error) {
	imports, body, err := cond.Bound(in)
	if err != nil {
		return nil, err
	}
	name := ConditionSourceName(crateName, apiVersion)
	src := fmt.Sprintf(`%s%q: {
	type: "source"
	annotations: {}
	labels: {}
	description: %q
}

template: {
	schema: enabled: bool

	storage: {
		storageTTL:     "30s"
		onStaleFailure: "use-stale"
	}

	parameter: {}

	_condition: {
%s
	}
	output: enabled: _condition.%s
}
`, imports, name, fmt.Sprintf("Whether API line %s of crate %s still holds its enabled condition.", apiVersion, crateName),
		indent(body, "\t\t"), cond.Field)
	def := definition.Definition{Unstructured: unstructured.Unstructured{}}
	if err := def.FromCUEString(src, nil); err != nil {
		return nil, fmt.Errorf("crate %s line %s: live condition: %w", crateName, apiVersion, err)
	}
	return def.Object, nil
}

func indent(s, by string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = by + l
		}
	}
	return strings.Join(lines, "\n")
}

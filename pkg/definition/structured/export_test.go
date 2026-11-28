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

package structured

import (
	"encoding/json"

	"cuelang.org/go/cue"
)

// SampleInputs are values a user might set for t: the minimal sample, the
// full one, and each variant, as JSON.
func SampleInputs(t cue.Value) []string {
	var out []string
	seen := map[string]bool{}
	add := func(x any) {
		bs, err := json.Marshal(x)
		if err == nil && !seen[string(bs)] {
			seen[string(bs)] = true
			out = append(out, string(bs))
		}
	}
	if x, ok := sample(t, 0, false); ok {
		add(x)
	}
	if x, ok := sample(t, 0, true); ok {
		add(x)
		for _, v := range variants(t, x, 0) {
			add(v)
		}
	}
	return out
}

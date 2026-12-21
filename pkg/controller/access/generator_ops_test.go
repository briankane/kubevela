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

import "testing"

func TestTemplateImpact(t *testing.T) {
	step := func(impact string, sub ...interface{}) map[string]interface{} {
		m := map[string]interface{}{"name": "s"}
		if impact != "" {
			m["meta"] = map[string]interface{}{"impact": impact}
		}
		if len(sub) > 0 {
			m["subSteps"] = sub
		}
		return m
	}
	tmpl := func(steps ...interface{}) map[string]interface{} {
		return map[string]interface{}{"spec": map[string]interface{}{"workflow": map[string]interface{}{"steps": steps}}}
	}
	for want, obj := range map[string]map[string]interface{}{
		"safe":         tmpl(step(""), step("Safe")),
		"disruptive":   tmpl(step("Safe"), step("Disruptive")),
		"irreversible": tmpl(step("Safe", step("Irreversible"))),
	} {
		if got := TemplateImpact(obj); string(got) != want {
			t.Errorf("TemplateImpact = %s, want %s", got, want)
		}
	}
	if got := TemplateImpact(tmpl(step("Catastrophic"))); got != "irreversible" {
		t.Errorf("an unknown impact reads as the worst, got %s", got)
	}
}

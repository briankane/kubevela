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

package util

import (
	"fmt"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// NameWorkflowSteps names app's unnamed workflow steps and sub-steps after their position, and
// reports whether it named any.
func NameWorkflowSteps(app *v1beta1.Application) (modified bool) {
	if app.Spec.Workflow != nil {
		for i, step := range app.Spec.Workflow.Steps {
			if step.Name == "" {
				app.Spec.Workflow.Steps[i].Name = fmt.Sprintf("step-%d", i)
				modified = true
			}
			for j, sub := range step.SubSteps {
				if sub.Name == "" {
					app.Spec.Workflow.Steps[i].SubSteps[j].Name = fmt.Sprintf("step-%d-%d", i, j)
					modified = true
				}
			}
		}
	}
	return modified
}

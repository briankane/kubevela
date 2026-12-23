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

	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// DefaultApprovals is the default of --operation-approvals.
const DefaultApprovals = 1

// Approvals is how many people must approve a risky step, hub wide (--operation-approvals). 0 leaves it to the templates.
var Approvals int32 = DefaultApprovals

// Held are the top-level steps of spec that wait for approval, and how many people must give it. repeatable are the step
// types that are safe to run again (Repeatable). A group waits as a whole when any step in it is risky.
func Held(spec *v2alpha1.OperationTemplateSpec, repeatable map[string]bool) ([]string, int32) {
	needed, required := Approvals, false
	if a := spec.Approval; a != nil {
		required = a.Required
		if a.Count != nil {
			needed = max(needed, *a.Count)
		}
		if required {
			needed = max(needed, 1)
		}
	}
	if needed < 1 {
		return nil, 0
	}
	var held []string
	for _, s := range spec.Workflow.Steps {
		risky := required || !repeatable[s.Type] || irreversible(s.Meta)
		for _, sub := range s.SubSteps {
			risky = risky || !repeatable[sub.Type] || irreversible(sub.Meta)
		}
		if risky {
			held = append(held, s.Name)
		}
	}
	if len(held) == 0 {
		return nil, 0
	}
	return held, needed
}

func irreversible(m *oamv1alpha1.WorkflowStepMeta) bool {
	return m != nil && m.Impact == oamv1alpha1.StepImpactIrreversible
}

// WouldHold is Held for an Operation created from tmpl now.
func WouldHold(ctx context.Context, cli client.Client, tmpl *v2alpha1.OperationTemplate) ([]string, int32, error) {
	pins, err := PinStepDefinitions(ctx, cli, tmpl)
	if err != nil {
		return nil, 0, err
	}
	repeatable, err := Repeatable(ctx, cli, &v2alpha1.OperationTemplateSnapshot{Spec: tmpl.Spec, StepDefinitions: pins})
	if err != nil {
		return nil, 0, err
	}
	held, needed := Held(&tmpl.Spec, repeatable)
	return held, needed, nil
}

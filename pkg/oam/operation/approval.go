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
	"slices"

	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// DefaultApprovals is the default of --operation-approvals.
const DefaultApprovals = 1

// Approvals is how many people must approve a risky step, hub wide (--operation-approvals). 0 leaves it to the templates.
var Approvals int32 = DefaultApprovals

// Held are the top-level steps of spec, which a is of, that wait for approval, and how many people must give it. A group
// waits as a whole when any step in it is risky. A dispatch step also waits for what its children would, so that one
// approval covers them, but for a child that needs a direct grant, which waits for its own. rules is which of spec's rules
// apply. Before they are worked out it is nil, and they all do.
func (a *Assessment) Held(spec *v2alpha1.OperationTemplateSpec, rules *v2alpha1.OperationResolvedApproval) ([]string, int32) {
	own, required := Approvals, false
	if given := spec.Approval; given != nil {
		required = given.Required
		if given.Count != nil {
			own = max(own, *given.Count)
		}
		for i, rule := range given.Rules {
			if rules != nil && !slices.ContainsFunc(rules.Rules, func(m v2alpha1.OperationMatchedRule) bool { return int(m.Rule) == i }) {
				continue
			}
			required = required || rule.Required
			if rule.Count != nil {
				own = max(own, *rule.Count)
			}
		}
		if required {
			own = max(own, 1)
		}
	}
	var held []string
	var needed int32
	for _, s := range spec.Workflow.Steps {
		risky, below := required || !a.Repeatable[s.Type] || irreversible(s.Meta), a.dispatched[s.Name].needed
		for _, sub := range s.SubSteps {
			risky, below = risky || !a.Repeatable[sub.Type] || irreversible(sub.Meta), max(below, a.dispatched[sub.Name].needed)
		}
		if risky {
			below = max(below, own)
		}
		if below > 0 {
			held, needed = append(held, s.Name), max(needed, below)
		}
	}
	return held, needed
}

func irreversible(m *oamv1alpha1.WorkflowStepMeta) bool {
	return m != nil && m.Impact == oamv1alpha1.StepImpactIrreversible
}

// WouldHold is Held for an Operation created from tmpl now, were all its rules to apply.
func WouldHold(ctx context.Context, cli client.Client, tmpl *v2alpha1.OperationTemplate) ([]string, int32, error) {
	taken, children, err := Take(ctx, cli, tmpl)
	if err != nil {
		return nil, 0, err
	}
	a, err := Assess(ctx, cli, taken, children)
	if err != nil {
		return nil, 0, err
	}
	held, needed := a.Held(&tmpl.Spec, nil)
	return held, needed, nil
}

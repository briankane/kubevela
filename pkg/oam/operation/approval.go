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

	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// Held are the top-level steps of spec, which a is of, that wait for approval, and how many people must give it: those its
// template names, and a dispatch step whose children would wait, so that one approval covers them. A child that needs a
// direct grant waits for its own. rules is which of spec's rules apply. Before they are worked out it is nil, and they all do.
func (a *Assessment) Held(spec *v2alpha1.OperationTemplateSpec, rules *v2alpha1.OperationResolvedApproval) ([]string, int32) {
	own, before := int32(0), ""
	if given := spec.Approval; given != nil {
		before = given.Before
		if len(given.Rules) == 0 || given.Count != nil {
			own = ptr.Deref(given.Count, 1)
		}
		for i, rule := range given.Rules {
			if rules == nil || slices.ContainsFunc(rules.Rules, func(m v2alpha1.OperationMatchedRule) bool { return int(m.Rule) == i }) {
				own = max(own, ptr.Deref(rule.Count, 1))
			}
		}
	}
	var held []string
	var needed int32
	for _, s := range spec.Workflow.Steps {
		people := a.dispatched[s.Name].needed
		for _, sub := range s.SubSteps {
			people = max(people, a.dispatched[sub.Name].needed)
		}
		if before == "" || before == s.Name {
			people = max(people, own)
		}
		if people > 0 {
			held, needed = append(held, s.Name), max(needed, people)
		}
	}
	return held, needed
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

/*
 Copyright 2026. The KubeVela Authors.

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

// Package operation holds logic shared between the Operation controller
// (pkg/controller/core.oam.dev/v2alpha1/operation) and the `vela operation`
// CLI (references/cli/operation.go), so the two don't each carry their own
// copy of the same matching rule.
package operation

import (
	"fmt"
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// MatchesApplication names why app is not one an Application-scoped template attaches to, or returns nil.
func MatchesApplication(app *v1beta1.Application, attach *v2alpha1.OperationAttach) error {
	if attach.Selector != nil {
		selector, err := metav1.LabelSelectorAsSelector(attach.Selector)
		if err != nil {
			return fmt.Errorf("invalid operation template selector: %w", err)
		}
		if !selector.Matches(labels.Set(app.Labels)) {
			return fmt.Errorf("application %q does not match operation template's selector", app.Name)
		}
	}
	for k, want := range attach.Annotations {
		if got, ok := app.Annotations[k]; !ok || got != want {
			return fmt.Errorf("application %q does not have annotation %s=%q the operation template asks for", app.Name, k, want)
		}
	}
	for _, want := range attach.RequiredComponentTypes {
		if !slices.ContainsFunc(app.Spec.Components, func(c common.ApplicationComponent) bool { return SameType(want, c.Type) }) {
			return fmt.Errorf("application %q is missing required component type %q", app.Name, want)
		}
	}
	return nil
}

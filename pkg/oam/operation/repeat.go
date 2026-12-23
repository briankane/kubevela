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

package operation

import (
	"context"
	"fmt"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/workflow/step"
)

// Repeatable are the step types of taken that are safe to run again: the built-in ones, and those whose definition, as
// the Operation started with it, says idempotent. A definition that is gone says nothing.
func Repeatable(ctx context.Context, cli client.Reader, taken *v2alpha1.OperationTemplateSnapshot) (map[string]bool, error) {
	out := map[string]bool{}
	if taken == nil {
		return out, nil
	}
	for _, s := range taken.Spec.Workflow.Steps {
		out[s.Type] = step.IsBuiltinWorkflowStepType(s.Type)
		for _, sub := range s.SubSteps {
			out[sub.Type] = step.IsBuiltinWorkflowStepType(sub.Type)
		}
	}
	for _, pin := range taken.StepDefinitions {
		rev := &v1beta1.DefinitionRevision{}
		if err := cli.Get(ctx, client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}, rev); err != nil {
			if kerrors.IsNotFound(err) {
				continue
			}
			return nil, fmt.Errorf("step type %s: %w", pin.Type, err)
		}
		said := rev.Spec.WorkflowStepDefinition.Spec.Idempotent
		out[pin.Type] = said != nil && *said
	}
	return out, nil
}

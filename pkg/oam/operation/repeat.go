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

	"github.com/pkg/errors"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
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

// Unrepeatable are the top-level steps of spec that are, or hold, one of a type not in repeatable.
func Unrepeatable(spec *v2alpha1.OperationTemplateSpec, repeatable map[string]bool) []oamv1alpha1.WorkflowStep {
	var out []oamv1alpha1.WorkflowStep
	for _, s := range spec.Workflow.Steps {
		safe := repeatable[s.Type]
		for _, sub := range s.SubSteps {
			safe = safe && repeatable[sub.Type]
		}
		if !safe {
			out = append(out, s)
		}
	}
	return out
}

// PinStepDefinitions finds the revision each step type of tmpl stands for. The types are looked up from the template's
// namespace, where its author was checked against them: an Operation's namespace may hold another definition of the
// same name, which would run as the template's identity.
func PinStepDefinitions(ctx context.Context, cli client.Client, tmpl *v2alpha1.OperationTemplate) ([]v2alpha1.OperationStepDefinition, error) {
	ctx = oamutil.SetNamespaceInCtx(ctx, tmpl.Namespace)
	var pins []v2alpha1.OperationStepDefinition
	for _, typ := range stepTypes(tmpl.Spec.Workflow.Steps) {
		resolved, err := appfile.ResolveType(ctx, cli, typ, types.TypeWorkflowStep)
		if err != nil {
			return nil, errors.Wrapf(err, "step type %s", typ)
		}
		rev, err := oamutil.ResolveWorkflowStepRevision(ctx, cli, resolved.Name, tmpl.Annotations)
		if err != nil {
			return nil, errors.Wrapf(err, "step type %s", typ)
		}
		pins = append(pins, v2alpha1.OperationStepDefinition{Type: typ, Namespace: rev.Namespace, Revision: rev.Name})
	}
	return pins, nil
}

// stepTypes are the distinct types steps and their sub-steps have, but for the built-in ones, which no definition backs.
func stepTypes(steps []oamv1alpha1.WorkflowStep) []string {
	var out []string
	seen := map[string]bool{}
	add := func(typ string) {
		if !seen[typ] && !step.IsBuiltinWorkflowStepType(typ) {
			out = append(out, typ)
		}
		seen[typ] = true
	}
	for _, s := range steps {
		add(s.Type)
		for _, sub := range s.SubSteps {
			add(sub.Type)
		}
	}
	return out
}

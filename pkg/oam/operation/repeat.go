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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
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
		if rev.Spec.Definition != nil {
			var err error
			if said, err = appfile.V2Idempotent(rev.Spec.Definition); err != nil {
				return nil, fmt.Errorf("step type %s: %w", pin.Type, err)
			}
		}
		out[pin.Type] = said != nil && *said
	}
	return out, nil
}

// Assessment is what is known of the steps of a template that an Operation runs.
type Assessment struct {
	// Repeatable are the step types that are safe to run again.
	Repeatable map[string]bool
	// dispatched is what each dispatch step's children come to, by the step's name.
	dispatched map[string]childRisk
}

type childRisk struct {
	// unsafe is whether any step a child runs is not safe to run again.
	unsafe bool
	// needed is how many people must approve what a child does, where that is asked of its parent.
	needed int32
}

// Assess reads what taken's steps are, and what those of the templates it can dispatch, all in children, are.
func Assess(ctx context.Context, cli client.Reader, taken *v2alpha1.OperationTemplateSnapshot, children []v2alpha1.OperationTemplateSnapshot) (*Assessment, error) {
	return assess(ctx, cli, taken, children, map[client.ObjectKey]bool{})
}

// assess is Assess, below the templates in above: one that is dispatched again under itself adds nothing to them.
func assess(ctx context.Context, cli client.Reader, taken *v2alpha1.OperationTemplateSnapshot, children []v2alpha1.OperationTemplateSnapshot, above map[client.ObjectKey]bool) (*Assessment, error) {
	repeatable, err := Repeatable(ctx, cli, taken)
	if err != nil {
		return nil, err
	}
	a := &Assessment{Repeatable: repeatable, dispatched: map[string]childRisk{}}
	if taken == nil {
		return a, nil
	}
	dispatches, err := Dispatches(&taken.Spec)
	if err != nil {
		return nil, err
	}
	key := client.ObjectKey{Namespace: taken.Namespace, Name: taken.Name}
	above[key] = true
	defer delete(above, key)
	for _, d := range dispatches {
		child := TakenChild(taken, children, d.Template)
		if child == nil {
			// The step can start nothing.
			a.dispatched[d.Step] = childRisk{}
			continue
		}
		var risk childRisk
		if !above[client.ObjectKey{Namespace: child.Namespace, Name: child.Name}] {
			c, err := assess(ctx, cli, child, children, above)
			if err != nil {
				return nil, fmt.Errorf("step %s: %w", d.Step, err)
			}
			for _, s := range child.Spec.Workflow.Steps {
				risk.unsafe = risk.unsafe || !c.SafeAgain(s.Name, s.Type)
				for _, sub := range s.SubSteps {
					risk.unsafe = risk.unsafe || !c.SafeAgain(sub.Name, sub.Type)
				}
			}
			if !NeedsDirectGrant(&child.Spec) {
				// The child is approved with its parent, before what its rules ask about is known.
				_, risk.needed = c.Held(&child.Spec, nil)
			}
		}
		a.dispatched[d.Step] = risk
	}
	return a, nil
}

// SafeAgain reports whether the step called name, of type typ, may run again: it says so, and so does all that the
// children it dispatches run.
func (a *Assessment) SafeAgain(name, typ string) bool {
	if a == nil || !a.Repeatable[typ] {
		return false
	}
	risk, known := a.dispatched[name]
	return !isDispatch(typ) || (known && !risk.unsafe)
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
	return PinSteps(ctx, cli, tmpl.Namespace, tmpl.Annotations, tmpl.Spec.Workflow.Steps)
}

// PinSteps finds the revision each step type of steps, written in namespace on an object with annotations, stands for.
func PinSteps(ctx context.Context, cli client.Client, namespace string, annotations map[string]string, steps []oamv1alpha1.WorkflowStep) ([]v2alpha1.OperationStepDefinition, error) {
	ctx = oamutil.SetNamespaceInCtx(ctx, namespace)
	var pins []v2alpha1.OperationStepDefinition
	for _, typ := range stepTypes(steps) {
		resolved, err := appfile.ResolveType(ctx, cli, typ, types.TypeWorkflowStep)
		if err != nil {
			return nil, errors.Wrapf(err, "step type %s", typ)
		}
		rev, err := oamutil.ResolveWorkflowStepRevision(ctx, cli, resolved.Name, annotations)
		if err != nil {
			return nil, errors.Wrapf(err, "step type %s", typ)
		}
		pins = append(pins, v2alpha1.OperationStepDefinition{Type: typ, Namespace: rev.Namespace, Revision: rev.Name})
	}
	return pins, nil
}

// StepDefinitions reads the pinned revisions, by the type the steps write. One that is gone does not matter once over says that
// every step of its type is, as those an addon ships are after the step that removes it. Nil says that none are.
func StepDefinitions(ctx context.Context, cli client.Reader, pins []v2alpha1.OperationStepDefinition, over func(typ string) bool) (map[string]*v1beta1.WorkflowStepDefinition, error) {
	defs := make(map[string]*v1beta1.WorkflowStepDefinition, len(pins))
	for _, pin := range pins {
		rev := &v1beta1.DefinitionRevision{}
		if err := cli.Get(ctx, client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}, rev); err != nil {
			if kerrors.IsNotFound(err) && over != nil && over(pin.Type) {
				// The engine loads each step before it finds that it is over.
				def := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: pin.Namespace, Name: pin.Type}}
				def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: "parameter: {...}"}}
				defs[pin.Type] = def
				continue
			}
			if kerrors.IsNotFound(err) {
				return nil, errors.Errorf("step type %s: DefinitionRevision %s/%s, which it started with, is gone", pin.Type, pin.Namespace, pin.Revision)
			}
			return nil, errors.Wrapf(err, "step type %s", pin.Type)
		}
		def := rev.Spec.WorkflowStepDefinition.DeepCopy()
		if rev.Spec.Definition != nil {
			// A Definitions 2.0 step runs as the WorkflowStepDefinition it synthesizes.
			var err error
			if def, err = appfile.V2StepDefinition(rev.Spec.Definition); err != nil {
				return nil, errors.Wrapf(err, "step type %s", pin.Type)
			}
		}
		def.Namespace = rev.Namespace
		defs[pin.Type] = def
	}
	return defs, nil
}

// HoldStepDefinitions holds defs, for the steps of obj, as an ApplicationRevision does, which is where the step loader looks.
func HoldStepDefinitions(obj client.Object, defs map[string]*v1beta1.WorkflowStepDefinition) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: obj.GetNamespace(), Name: obj.GetName()}}
	rev.Spec.WorkflowStepDefinitions = defs
	return rev
}

// PinSourceDefinitions finds the revision each source type of tmpl stands for, looked up as PinStepDefinitions does.
func PinSourceDefinitions(ctx context.Context, cli client.Client, tmpl *v2alpha1.OperationTemplate) ([]v2alpha1.OperationStepDefinition, error) {
	ctx = oamutil.SetNamespaceInCtx(ctx, tmpl.Namespace)
	var pins []v2alpha1.OperationStepDefinition
	seen := map[string]bool{}
	for _, s := range tmpl.Spec.Sources {
		if seen[s.Type] {
			continue
		}
		seen[s.Type] = true
		resolved, err := appfile.ResolveType(ctx, cli, s.Type, types.TypeSource)
		if err != nil {
			return nil, errors.Wrapf(err, "source type %s", s.Type)
		}
		rev, err := oamutil.ResolveSourceRevision(ctx, cli, resolved.Name, tmpl.Annotations)
		if err != nil {
			return nil, errors.Wrapf(err, "source type %s", s.Type)
		}
		pins = append(pins, v2alpha1.OperationStepDefinition{Type: s.Type, Namespace: rev.Namespace, Revision: rev.Name})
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

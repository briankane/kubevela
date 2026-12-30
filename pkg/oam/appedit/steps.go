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
// Package appedit changes what an Application is made of: its components, their traits and its policies.
package appedit

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	wftypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/workflow/step"
)

// automaticStep is the name of the step written for what KubeVela does by itself.
const automaticStep = "deploy"

// Place is where a step goes. The zero Place is the end.
type Place struct {
	// First puts it ahead of the others.
	First bool
	// Before and After name the step that it goes next to.
	Before, After string
}

// CheckSteps is an error where the steps of spec are not its own to change.
func CheckSteps(spec *v1beta1.ApplicationSpec) error {
	if spec.Workflow != nil && spec.Workflow.Ref != "" {
		return fmt.Errorf("its steps are those of the workflow %s, which other applications may run too: change them there", spec.Workflow.Ref)
	}
	return nil
}

// Automatic is whether KubeVela makes the steps of spec by itself, which it does until there is one.
func Automatic(spec *v1beta1.ApplicationSpec) bool {
	return spec.Workflow == nil || spec.Workflow.Ref == "" && len(spec.Workflow.Steps) == 0
}

// Step is the step of spec called name, and the group that it is in, if any.
func Step(spec *v1beta1.ApplicationSpec, name string) (*oamv1alpha1.WorkflowStepBase, string, error) {
	if err := CheckSteps(spec); err != nil {
		return nil, "", err
	}
	if spec.Workflow != nil {
		for i := range spec.Workflow.Steps {
			s := &spec.Workflow.Steps[i]
			if s.Name == name {
				return &s.WorkflowStepBase, "", nil
			}
			for j := range s.SubSteps {
				if s.SubSteps[j].Name == name {
					return &s.SubSteps[j], s.Name, nil
				}
			}
		}
	}
	return nil, "", fmt.Errorf("there is no step %s%s", name, itHas(StepNames(spec)))
}

// StepNames are the names of the steps of spec, each group's after its own.
func StepNames(spec *v1beta1.ApplicationSpec) []string {
	var out []string
	for _, s := range steps(spec) {
		out = append(out, s.Name)
	}
	return out
}

// InOrder is whether the steps of a group of spec run one after another, or those outside any where group is empty.
func InOrder(spec *v1beta1.ApplicationSpec, group string) bool {
	if spec.Workflow == nil {
		return true // which is how they run once there is one
	}
	mode := spec.Workflow.Mode
	if group == "" {
		return mode == nil || mode.Steps != dag
	}
	for _, s := range spec.Workflow.Steps {
		if s.Name == group && s.Mode != "" {
			return s.Mode != dag
		}
	}
	return mode != nil && mode.SubSteps != "" && mode.SubSteps != dag
}

const dag = oamv1alpha1.WorkflowMode("DAG")

// WriteSteps writes out the steps that KubeVela makes by itself, which it stops doing once spec has one. They run as they did.
func WriteSteps(app *v1beta1.Application, spec *v1beta1.ApplicationSpec) error {
	if !Automatic(spec) {
		return nil
	}
	as := &v1beta1.Application{ObjectMeta: app.ObjectMeta, Spec: *spec}
	made, err := step.NewChainWorkflowStepGenerator(&step.DeployWorkflowStepGenerator{}, &step.Deploy2EnvWorkflowStepGenerator{}).Generate(as, nil)
	if err != nil {
		return err
	}
	if len(made) == 0 {
		// One step for all of the components has those that are added later too.
		made = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: automaticStep, Type: step.DeployWorkflowStep,
			Properties: util.Object2RawExtension(map[string]any{"policies": []string{}})}}}
	}
	if spec.Workflow != nil {
		spec.Workflow.Steps = made
		return nil
	}
	if len(made) > 1 {
		// Without a workflow they run at the same time, as the steps of a group do.
		group := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: automaticStep, Type: wftypes.WorkflowStepTypeStepGroup}}
		for _, s := range made {
			group.SubSteps = append(group.SubSteps, s.WorkflowStepBase)
		}
		made = []oamv1alpha1.WorkflowStep{group}
	}
	spec.Workflow = &v1beta1.Workflow{Steps: made}
	return nil
}

// AddStep adds s to spec at a place among the steps of group, which is made if there is none. Those outside any group are
// where group is empty.
func AddStep(spec *v1beta1.ApplicationSpec, group string, s oamv1alpha1.WorkflowStepBase, at Place) error {
	if err := CheckSteps(spec); err != nil {
		return err
	}
	if err := CheckName(s.Name); err != nil {
		return err
	}
	if s.Name == group || slices.Contains(StepNames(spec), s.Name) {
		return fmt.Errorf("there is a step %s already", s.Name)
	}
	if spec.Workflow == nil {
		spec.Workflow = &v1beta1.Workflow{}
	}
	on := s.DependsOn
	s.DependsOn = nil
	all := &spec.Workflow.Steps
	if group == "" {
		i, err := at.among(baseNames(*all))
		if err != nil {
			return err
		}
		*all = slices.Insert(*all, i, oamv1alpha1.WorkflowStep{WorkflowStepBase: s})
		return StepDependsOn(spec, s.Name, on)
	}
	g := slices.IndexFunc(*all, func(s oamv1alpha1.WorkflowStep) bool { return s.Name == group })
	switch {
	case g >= 0 && typeKey((*all)[g].Type) != wftypes.WorkflowStepTypeStepGroup:
		return fmt.Errorf("step %s is not a group of steps", group)
	case g < 0:
		if slices.Contains(StepNames(spec), group) {
			return fmt.Errorf("step %s is in a group itself", group)
		}
		if err := CheckName(group); err != nil {
			return err
		}
		*all = append(*all, oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: group, Type: wftypes.WorkflowStepTypeStepGroup}})
		g = len(*all) - 1
	}
	subs := &(*all)[g].SubSteps
	i, err := at.among(subNames(*subs))
	if err != nil {
		return err
	}
	*subs = slices.Insert(*subs, i, s)
	return StepDependsOn(spec, s.Name, on)
}

// among is the index of the place among the steps called names.
func (p Place) among(names []string) (int, error) {
	next := p.Before + p.After
	switch i := slices.Index(names, next); {
	case p.First:
		return 0, nil
	case next == "":
		return len(names), nil
	case i < 0:
		return 0, fmt.Errorf("there is no step %s to go next to%s", next, itHas(names))
	case p.Before != "":
		return i, nil
	default:
		return i + 1, nil
	}
}

func baseNames(all []oamv1alpha1.WorkflowStep) []string {
	out := make([]string, len(all))
	for i, s := range all {
		out[i] = s.Name
	}
	return out
}

func subNames(all []oamv1alpha1.WorkflowStepBase) []string {
	out := make([]string, len(all))
	for i, s := range all {
		out[i] = s.Name
	}
	return out
}

// Beside are the steps that the one called name runs beside, itself among them, in their order.
func Beside(spec *v1beta1.ApplicationSpec, name string) []string {
	if spec.Workflow == nil {
		return nil
	}
	for _, s := range spec.Workflow.Steps {
		if names := subNames(s.SubSteps); slices.Contains(names, name) {
			return names
		}
	}
	return baseNames(spec.Workflow.Steps)
}

// MoveStep puts the step called name at another place among those it runs beside.
func MoveStep(spec *v1beta1.ApplicationSpec, name string, to Place) error {
	_, group, err := Step(spec, name)
	if err != nil {
		return err
	}
	if to.Before == name || to.After == name {
		return fmt.Errorf("step %s can't go next to itself", name)
	}
	others := slices.DeleteFunc(Beside(spec, name), func(n string) bool { return n == name })
	at, err := to.among(others)
	if err != nil {
		return err
	}
	if group == "" {
		spec.Workflow.Steps = move(spec.Workflow.Steps, at, func(s oamv1alpha1.WorkflowStep) bool { return s.Name == name })
	} else {
		for i := range spec.Workflow.Steps {
			if s := &spec.Workflow.Steps[i]; s.Name == group {
				s.SubSteps = move(s.SubSteps, at, func(s oamv1alpha1.WorkflowStepBase) bool { return s.Name == name })
			}
		}
	}
	return checkWaits(spec, name)
}

// move puts the one of all that is it at an index among the others.
func move[S any](all []S, at int, it func(S) bool) []S {
	i := slices.IndexFunc(all, it)
	s := all[i]
	return slices.Insert(slices.Delete(slices.Clone(all), i, i+1), at, s)
}

// StepDependsOn has the step called name wait for on, instead of what it waited for.
func StepDependsOn(spec *v1beta1.ApplicationSpec, name string, on []string) error {
	s, _, err := Step(spec, name)
	if err != nil {
		return err
	}
	beside := Beside(spec, name)
	for i, dep := range on {
		if dep == name || !slices.Contains(beside, dep) {
			others := slices.DeleteFunc(slices.Clone(beside), func(n string) bool { return n == name })
			return fmt.Errorf("step %s can't depend on %s, which is not a step beside it%s", name, dep, itHas(others))
		}
		if slices.Contains(on[:i], dep) {
			return fmt.Errorf("step %s is said to depend on %s twice", name, dep)
		}
	}
	if s.DependsOn = nil; len(on) > 0 {
		s.DependsOn = slices.Clone(on)
	}
	return checkWaits(spec, name)
}

// checkWaits is an error where the step called name, or one that waits for it, would never run.
func checkWaits(spec *v1beta1.ApplicationSpec, name string) error {
	_, group, err := Step(spec, name)
	if err != nil {
		return err
	}
	beside, inOrder := Beside(spec, name), InOrder(spec, group)
	waits := map[string][]string{}
	for _, s := range steps(spec) {
		waits[s.Name] = s.DependsOn
	}
	for i, n := range beside {
		for _, dep := range waits[n] {
			if n != name && dep != name {
				continue
			}
			if reaches(waits, dep, n, map[string]bool{}) {
				return fmt.Errorf("step %s can't depend on %s, which waits for it", n, dep)
			}
			if inOrder && slices.Index(beside, dep) > i {
				return fmt.Errorf("step %s depends on %s, which would come after it: the steps run one after another", n, dep)
			}
		}
	}
	return nil
}

// RemoveStep takes the step called name out of spec, with those in it where it is a group.
func RemoveStep(spec *v1beta1.ApplicationSpec, name string) error {
	_, group, err := Step(spec, name)
	if err != nil {
		return err
	}
	gone := map[string]bool{name: true}
	outputs := map[string]bool{}
	for _, s := range spec.Workflow.Steps {
		if s.Name == group && len(s.SubSteps) == 1 {
			return fmt.Errorf("%s is the only step of the group %s: delete that instead", name, group)
		}
		if s.Name == name {
			for _, sub := range s.SubSteps {
				gone[sub.Name] = true
			}
		}
	}
	for _, s := range steps(spec) {
		for _, o := range s.Outputs {
			if gone[s.Name] {
				outputs[o.Name] = true
			}
		}
	}
	var by []string
	for _, s := range steps(spec) {
		if gone[s.Name] {
			continue
		}
		waits := slices.ContainsFunc(s.DependsOn, func(on string) bool { return gone[on] })
		takes := slices.ContainsFunc(s.Inputs, func(in oamv1alpha1.InputItem) bool {
			from, _, _ := strings.Cut(in.From, ".")
			return outputs[in.From] || outputs[from]
		})
		if waits || takes || readsStep(s, gone) {
			by = append(by, "step "+s.Name)
		}
	}
	if len(by) > 0 {
		return &InUseError{What: "step " + name, By: by}
	}
	w := spec.Workflow
	w.Steps = slices.DeleteFunc(w.Steps, func(s oamv1alpha1.WorkflowStep) bool { return s.Name == name })
	for i := range w.Steps {
		w.Steps[i].SubSteps = slices.DeleteFunc(w.Steps[i].SubSteps, func(s oamv1alpha1.WorkflowStepBase) bool { return s.Name == name })
	}
	if len(w.Steps) == 0 {
		if w.Steps = nil; w.Mode == nil {
			spec.Workflow = nil
		}
	}
	return nil
}

// readsStep is whether a condition or a value of s reads the status of one of the steps called names, as status.<name> or
// status["<name>"].
func readsStep(s oamv1alpha1.WorkflowStepBase, names map[string]bool) bool {
	raw, _ := json.Marshal(oamv1alpha1.WorkflowStepBase{If: s.If, Properties: s.Properties})
	for name := range names {
		n := regexp.QuoteMeta(name)
		if regexp.MustCompile(`\b(status|steps)(\.` + n + `([^-\w]|$)|\[\\*["']` + n + `\\*["']\])`).Match(raw) {
			return true
		}
	}
	return false
}

// Deploys is whether a step of spec deploys all of its components, or KubeVela does by itself.
func Deploys(spec *v1beta1.ApplicationSpec) bool {
	return Automatic(spec) || spec.Workflow.Ref != "" || slices.ContainsFunc(steps(spec), func(s oamv1alpha1.WorkflowStepBase) bool {
		return slices.Contains([]string{step.DeployWorkflowStep, "deploy2env"}, typeKey(s.Type))
	})
}

// StepsFor are the steps of spec that name a component.
func StepsFor(spec *v1beta1.ApplicationSpec, component string) []string {
	var by []string
	for _, s := range steps(spec) {
		if names(s.Properties, "component", component) || names(s.Properties, "components", component) {
			by = append(by, s.Name)
		}
	}
	return by
}

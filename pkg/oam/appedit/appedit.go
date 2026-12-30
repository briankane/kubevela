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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/velaux"
)

// Refuse is an error where a change to app would be undone by what keeps it, or come too late. section is the page of
// VelaUX to change it on instead.
func Refuse(app *v1beta1.Application, section string) error {
	if err := velaux.RefuseOwned(app, section); err != nil {
		return err
	}
	if addon := app.Labels[oam.LabelAddonName]; addon != "" {
		return fmt.Errorf("application %s belongs to the addon %s, which would undo this: change it with vela addon enable %s", app.Name, addon, addon)
	}
	if by := metav1.GetControllerOf(app); by != nil {
		return fmt.Errorf("application %s belongs to the %s %s, which would undo this", app.Name, by.Kind, by.Name)
	}
	if app.DeletionTimestamp != nil {
		return fmt.Errorf("application %s is being deleted", app.Name)
	}
	return nil
}

// InUseError is that something may not be removed while other parts of its Application name it.
type InUseError struct {
	// What is removed, such as component api.
	What string
	// By are the parts that name it, such as step deploy.
	By []string
}

func (e *InUseError) Error() string {
	return fmt.Sprintf("%s is used by %s: change that first", e.What, strings.Join(e.By, ", "))
}

// CheckName is an error where name can't be that of a new component or policy.
func CheckName(name string) error {
	if len(validation.IsDNS1123Label(name)) > 0 {
		return fmt.Errorf("the name %q must be lower case letters, digits and dashes, start and end with a letter or a digit, and be at most 63 long", name)
	}
	return nil
}

// SameType is whether two types name one definition, whichever version each is pinned to.
func SameType(a, b string) bool { return typeKey(a) == typeKey(b) }

func typeKey(typ string) string {
	base, _, _ := strings.Cut(typ, "@")
	return naming.DefinitionNameOf(base)
}

// Component is the component of spec called name.
func Component(spec *v1beta1.ApplicationSpec, name string) (*common.ApplicationComponent, error) {
	names := make([]string, len(spec.Components))
	for i := range spec.Components {
		if names[i] = spec.Components[i].Name; names[i] == name {
			return &spec.Components[i], nil
		}
	}
	return nil, fmt.Errorf("there is no component %s%s", name, itHas(names))
}

func itHas(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return ": it has " + strings.Join(names, ", ")
}

// AddComponent adds c to spec, after those there are.
func AddComponent(spec *v1beta1.ApplicationSpec, c common.ApplicationComponent) error {
	if err := CheckName(c.Name); err != nil {
		return err
	}
	if _, err := Component(spec, c.Name); err == nil {
		return fmt.Errorf("there is a component %s already", c.Name)
	}
	on := c.DependsOn
	c.DependsOn = nil
	spec.Components = append(spec.Components, c)
	return DependOn(spec, c.Name, on)
}

// DependOn has the component called name wait for on, instead of what it waited for.
func DependOn(spec *v1beta1.ApplicationSpec, name string, on []string) error {
	c, err := Component(spec, name)
	if err != nil {
		return err
	}
	waits := map[string][]string{}
	for _, other := range spec.Components {
		waits[other.Name] = other.DependsOn
	}
	waits[name] = on
	for i, dep := range on {
		if _, err := Component(spec, dep); err != nil {
			return fmt.Errorf("component %s can't depend on %s: %w", name, dep, err)
		}
		if slices.Contains(on[:i], dep) {
			return fmt.Errorf("component %s is said to depend on %s twice", name, dep)
		}
		if reaches(waits, dep, name, map[string]bool{}) {
			return fmt.Errorf("component %s can't depend on %s, which waits for it", name, dep)
		}
	}
	if c.DependsOn = nil; len(on) > 0 {
		c.DependsOn = slices.Clone(on)
	}
	return nil
}

func reaches(waits map[string][]string, from, to string, seen map[string]bool) bool {
	if from == to {
		return true
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	return slices.ContainsFunc(waits[from], func(next string) bool { return reaches(waits, next, to, seen) })
}

// RemoveComponent takes the component called name out of spec, with its traits.
func RemoveComponent(spec *v1beta1.ApplicationSpec, name string) error {
	c, err := Component(spec, name)
	if err != nil {
		return err
	}
	if len(spec.Components) == 1 {
		return fmt.Errorf("%s is the only component there is: delete the application instead", name)
	}
	outputs := map[string]bool{}
	for _, o := range c.Outputs {
		outputs[o.Name] = true
	}
	// An expression reads it as $(component.<name>...) or $(component["<name>"]...).
	read := regexp.MustCompile(`\$\([^)]*component(\.` + regexp.QuoteMeta(name) + `([^-\w]|$)|\[\\?["']` + regexp.QuoteMeta(name) + `\\?["']\])`)
	var by []string
	for _, other := range spec.Components {
		if other.Name == name {
			continue
		}
		raw, _ := json.Marshal(other)
		takes := slices.ContainsFunc(other.Inputs, func(in oamv1alpha1.InputItem) bool { return outputs[in.From] })
		if slices.Contains(other.DependsOn, name) || takes || read.Match(raw) {
			by = append(by, "component "+other.Name)
		}
	}
	for _, p := range spec.Policies {
		raw, _ := json.Marshal(p)
		if names(p.Properties, "components", name) || read.Match(raw) {
			by = append(by, "policy "+policyName(p))
		}
	}
	for _, s := range steps(spec) {
		raw, _ := json.Marshal(s)
		takes := slices.ContainsFunc(s.Inputs, func(in oamv1alpha1.InputItem) bool { return outputs[in.From] })
		if names(s.Properties, "component", name) || names(s.Properties, "components", name) || takes || read.Match(raw) {
			by = append(by, "step "+s.Name)
		}
	}
	if len(by) > 0 {
		return &InUseError{What: "component " + name, By: by}
	}
	spec.Components = slices.DeleteFunc(spec.Components, func(c common.ApplicationComponent) bool { return c.Name == name })
	return nil
}

// names is whether the field called key of properties is name, or a list that holds name or an object of that name.
func names(properties *runtime.RawExtension, key, name string) bool {
	if properties == nil {
		return false
	}
	var all map[string]any
	if json.Unmarshal(properties.Raw, &all) != nil {
		return false
	}
	list, ok := all[key].([]any)
	if !ok {
		list = []any{all[key]}
	}
	return slices.ContainsFunc(list, func(v any) bool {
		if m, ok := v.(map[string]any); ok {
			v = m["name"]
		}
		return v == name
	})
}

func steps(spec *v1beta1.ApplicationSpec) []oamv1alpha1.WorkflowStepBase {
	if spec.Workflow == nil {
		return nil
	}
	var out []oamv1alpha1.WorkflowStepBase
	for _, s := range spec.Workflow.Steps {
		out = append(append(out, s.WorkflowStepBase), s.SubSteps...)
	}
	return out
}

// Trait is the trait of c that is of a type.
func Trait(c *common.ApplicationComponent, typ string) (*common.ApplicationTrait, error) {
	var found *common.ApplicationTrait
	all := make([]string, len(c.Traits))
	for i := range c.Traits {
		all[i] = c.Traits[i].Type
		if !SameType(c.Traits[i].Type, typ) {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("component %s has several %s traits, which can't be told apart here: change them in its file, with vela up", c.Name, typ)
		}
		found = &c.Traits[i]
	}
	if found == nil {
		return nil, fmt.Errorf("component %s has no trait %s%s", c.Name, typ, itHas(all))
	}
	return found, nil
}

// AddTrait adds t to the component of spec called component, after those there are.
func AddTrait(spec *v1beta1.ApplicationSpec, component string, t common.ApplicationTrait) error {
	c, err := Component(spec, component)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(c.Traits, func(has common.ApplicationTrait) bool { return SameType(has.Type, t.Type) }) {
		return fmt.Errorf("component %s has the trait %s already", component, t.Type)
	}
	c.Traits = append(c.Traits, t)
	return nil
}

// RemoveTrait takes a type of trait off the component of spec called component.
func RemoveTrait(spec *v1beta1.ApplicationSpec, component, typ string) error {
	c, err := Component(spec, component)
	if err != nil {
		return err
	}
	if _, err := Trait(c, typ); err != nil {
		return err
	}
	if c.Traits = slices.DeleteFunc(c.Traits, func(t common.ApplicationTrait) bool { return SameType(t.Type, typ) }); len(c.Traits) == 0 {
		c.Traits = nil
	}
	return nil
}

func policyName(p v1beta1.AppPolicy) string {
	if p.Name == "" {
		return p.Type
	}
	return p.Name
}

// Policy is the policy of spec called name. One without a name goes by its type.
func Policy(spec *v1beta1.ApplicationSpec, name string) (*v1beta1.AppPolicy, error) {
	all := make([]string, len(spec.Policies))
	for i := range spec.Policies {
		if all[i] = policyName(spec.Policies[i]); all[i] == name {
			return &spec.Policies[i], nil
		}
	}
	return nil, fmt.Errorf("there is no policy %s%s", name, itHas(all))
}

// AddPolicy adds p to spec, after those there are.
func AddPolicy(spec *v1beta1.ApplicationSpec, p v1beta1.AppPolicy) error {
	if err := CheckName(p.Name); err != nil {
		return err
	}
	if _, err := Policy(spec, p.Name); err == nil {
		return fmt.Errorf("there is a policy %s already", p.Name)
	}
	spec.Policies = append(spec.Policies, p)
	return nil
}

// RemovePolicy takes the policy called name out of spec.
func RemovePolicy(spec *v1beta1.ApplicationSpec, name string) error {
	if _, err := Policy(spec, name); err != nil {
		return err
	}
	if by := StepsWith(spec, name); len(by) > 0 {
		// Without its topology a deploy step would deploy to the hub.
		return &InUseError{What: "policy " + name, By: by}
	}
	i := slices.IndexFunc(spec.Policies, func(p v1beta1.AppPolicy) bool { return policyName(p) == name })
	if spec.Policies = slices.Delete(spec.Policies, i, i+1); len(spec.Policies) == 0 {
		spec.Policies = nil
	}
	return nil
}

// StepsWith are the steps of the workflow that name a policy.
func StepsWith(spec *v1beta1.ApplicationSpec, policy string) []string {
	var by []string
	for _, s := range steps(spec) {
		if names(s.Properties, "policies", policy) || names(s.Properties, "policy", policy) {
			by = append(by, "step "+s.Name)
		}
	}
	return by
}

// NeedsStep is whether a policy of a type does nothing until a step of the workflow of spec names it.
func NeedsStep(spec *v1beta1.ApplicationSpec, policyType string) bool {
	if spec.Workflow == nil || len(spec.Workflow.Steps) == 0 {
		return false
	}
	return slices.Contains([]string{v1alpha1.TopologyPolicyType, v1alpha1.OverridePolicyType, v1alpha1.ReplicationPolicyType}, typeKey(policyType))
}

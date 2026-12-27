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

package appfile

import (
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
)

// PlaneNeeds are the planes a cluster has to have for the component and its traits, those of the definitions that theirs
// extend included.
func (comp *Component) PlaneNeeds() []planeneeds.Need {
	var all []planeneeds.Need
	if t := comp.FullTemplate; t != nil {
		if t.ComponentDefinition != nil {
			all = planeneeds.Add(all, comp.Type, t.ComponentDefinition.Spec.Requirements)
		}
		all = planeneeds.Add(all, comp.Type, v2Requirements(t))
		for _, d := range t.AncestorComponentDefinitions {
			all = planeneeds.Add(all, comp.Type, d.Spec.Requirements)
		}
	}
	for _, trait := range comp.Traits {
		t := trait.FullTemplate
		if t == nil {
			continue
		}
		if t.TraitDefinition != nil {
			all = planeneeds.Add(all, trait.Name, t.TraitDefinition.Spec.Requirements)
		}
		all = planeneeds.Add(all, trait.Name, v2Requirements(t))
		for _, d := range t.AncestorTraitDefinitions {
			all = planeneeds.Add(all, trait.Name, d.Spec.Requirements)
		}
	}
	return all
}

// v2Requirements are the requirements in the header of a Definitions 2.0
// Definition, nil for a legacy definition. Loading refuses a header that does
// not decode.
func v2Requirements(t *Template) *v1beta1.DefinitionRequirements {
	if t.Definition == nil {
		return nil
	}
	h, _ := headerOf(t.Definition)
	return h.Attributes.Requirements
}

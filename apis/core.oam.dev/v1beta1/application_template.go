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

package v1beta1

import (
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// ApplicationTemplateRef names the template an Application is made from.
type ApplicationTemplateRef struct {
	// Name is an ApplicationTemplate in vela-system.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Version is the published version, such as 1.2.0.
	// +kubebuilder:validation:MinLength=1
	Version string `json:"version"`
}

// AsWritten is the spec as its author writes it. An Application made from a template is rendered in memory and recorded in
// its revisions with what the template makes; all that is written of it is the template, its parameters, where it goes and the triggers added to it.
func (in ApplicationSpec) AsWritten() ApplicationSpec {
	if in.Template == nil {
		return in
	}
	out := ApplicationSpec{Template: in.Template, Parameters: in.Parameters}
	for _, p := range in.Policies {
		// A template can make no topology policy, so these are the author's.
		if p.Type == v1alpha1.TopologyPolicyType {
			out.Policies = append(out.Policies, p)
		}
	}
	for _, t := range in.Triggers {
		if !t.FromTemplate {
			out.Triggers = append(out.Triggers, t)
		}
	}
	return out
}

// HashInclude leaves out of a hash the fields that are not set, so the hash of an Application with no template is what it
// was before there were any.
func (in ApplicationSpec) HashInclude(field string, _ interface{}) (bool, error) {
	switch field {
	case "Template":
		return in.Template != nil, nil
	case "Parameters":
		return in.Parameters != nil, nil
	case "Triggers":
		return len(in.Triggers) > 0, nil
	}
	return true, nil
}

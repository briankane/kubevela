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

package application

import (
	"fmt"
	"slices"

	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
	"github.com/oam-dev/kubevela/pkg/sources"
	"github.com/oam-dev/kubevela/pkg/utils"
)

// validateClusterCounts checks what the topologies of app say of the clusters its components go to. Properties that don't
// decode are the deploy step's to report.
func validateClusterCounts(app *v1beta1.Application) field.ErrorList {
	var errs field.ErrorList
	var names []string
	for _, c := range app.Spec.Components {
		names = append(names, c.Name)
	}
	for _, p := range app.Spec.Policies {
		o := &v1alpha1.OverridePolicySpec{}
		if p.Type != v1alpha1.OverridePolicyType || p.Properties == nil || utils.StrictUnmarshal(p.Properties.Raw, o) != nil {
			continue
		}
		for _, c := range o.Components {
			names = append(names, c.Name)
		}
	}
	dependencies := sources.Dependencies(app.Spec.Components, app.Annotations)
	for i, p := range app.Spec.Policies {
		spec := &v1alpha1.TopologyPolicySpec{}
		if p.Type != v1alpha1.TopologyPolicyType || p.Properties == nil || utils.StrictUnmarshal(p.Properties.Raw, spec) != nil {
			continue
		}
		path := field.NewPath("spec", "policies").Index(i).Child("properties")
		if err := pkgpolicy.CheckClusterCounts(spec); err != nil {
			errs = append(errs, field.Invalid(path, p.Name, err.Error()))
			continue
		}
		if err := pkgpolicy.CheckReaders(spec, dependencies); err != nil {
			errs = append(errs, field.Invalid(path, p.Name, err.Error()))
		}
		for j, c := range spec.Components {
			if !slices.Contains(names, c.Name) {
				errs = append(errs, field.Invalid(path.Child("components").Index(j).Child("name"), c.Name, fmt.Sprintf("the application has no component %q", c.Name)))
			}
			if c.With != "" && !slices.Contains(names, c.With) {
				errs = append(errs, field.Invalid(path.Child("components").Index(j).Child("with"), c.With, fmt.Sprintf("the application has no component %q", c.With)))
			}
		}
	}
	return errs
}

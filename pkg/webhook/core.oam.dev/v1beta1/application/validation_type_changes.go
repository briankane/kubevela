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
	"context"

	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

// validateTypeChanges refuses a component that is deployed as one type and changes to another, unless an OperationTemplate
// migrates it there.
func (h *ValidatingHandler) validateTypeChanges(ctx context.Context, app, was *v1beta1.Application) field.ErrorList {
	if h.KeepsNoRevisions || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || operation.ChangesTypeFreely(was) {
		return nil
	}
	types := map[string]string{}
	for _, c := range was.Spec.Components {
		types[c.Name] = c.Type
	}
	var errs field.ErrorList
	for i, c := range app.Spec.Components {
		// One that was removed may still be there.
		from := types[c.Name]
		if operation.SameDefinition(from, c.Type) {
			continue
		}
		path := field.NewPath("spec", "components").Index(i).Child("type")
		had, err := operation.UnbackedType(ctx, h.Client, was, c.Name, from, c.Type)
		if err != nil {
			errs = append(errs, field.InternalError(path, err))
		} else if had != "" {
			errs = append(errs, field.Forbidden(path, operation.NoMigration(had, operation.WithoutVersion(c.Type))))
		}
	}
	return errs
}

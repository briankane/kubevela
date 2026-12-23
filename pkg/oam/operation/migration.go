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
	"context"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// MigrateStepType is the step of a migration that applies the component as its new type renders it.
const MigrateStepType = "migrate-component"

// CheckMigration is what is wrong with tmpl as a migration, or with a migrate-component step in one that is not.
func CheckMigration(tmpl *v2alpha1.OperationTemplate) field.ErrorList {
	spec := field.NewPath("spec")
	at, steps := spec.Child("attach", "migration"), spec.Child("workflow", "steps")
	var migrates []*field.Path
	for i, s := range tmpl.Spec.Workflow.Steps {
		if s.Type == MigrateStepType {
			migrates = append(migrates, steps.Index(i))
		}
		for j, sub := range s.SubSteps {
			if sub.Type == MigrateStepType {
				migrates = append(migrates, steps.Index(i).Child("subSteps").Index(j))
			}
		}
	}
	m := tmpl.Spec.Attach.Migration
	if m == nil {
		var errs field.ErrorList
		for _, p := range migrates {
			errs = append(errs, field.Forbidden(p.Child("type"), MigrateStepType+" is for a template with attach.migration"))
		}
		return errs
	}
	var errs field.ErrorList
	if tmpl.Namespace != oam.SystemDefinitionNamespace {
		errs = append(errs, field.Forbidden(at, "a migration is the platform's: it is found in "+oam.SystemDefinitionNamespace+" only"))
	}
	for _, side := range []struct{ name, typ string }{{"from", m.From}, {"to", m.To}} {
		if _, _, _, ok := naming.ParseReference(side.typ); side.typ == "" || strings.Contains(side.typ, "@") || !ok && strings.Contains(side.typ, "/") {
			errs = append(errs, field.Invalid(at.Child(side.name), side.typ, "it is a component type without a version: aws-storage/v1/bucket for a crate's, or a name such as webservice"))
		}
	}
	if m.From == m.To {
		errs = append(errs, field.Invalid(at.Child("to"), m.To, "it is the type the component has already"))
	}
	switch m.Leftovers {
	case v2alpha1.OperationLeftoversDelete, v2alpha1.OperationLeftoversKeep:
	default:
		errs = append(errs, field.NotSupported(at.Child("leftovers"), m.Leftovers, []v2alpha1.OperationLeftovers{v2alpha1.OperationLeftoversDelete, v2alpha1.OperationLeftoversKeep}))
	}
	if Scope(&tmpl.Spec.Attach) != v2alpha1.OperationAttachScopeComponent {
		errs = append(errs, field.Forbidden(at, "it is for scope Component"))
	}
	if len(tmpl.Spec.Attach.AllowedComponentTypes) > 0 {
		errs = append(errs, field.Forbidden(spec.Child("attach", "allowedComponentTypes"), "attach.migration names the definition itself"))
	}
	if tmpl.Spec.Attach.ClusterSelector != nil {
		errs = append(errs, field.Forbidden(spec.Child("attach", "clusterSelector"), "a migration runs in every cluster the component is in"))
	}
	if r := tmpl.Spec.RunAs; r != nil && r.Mode == v2alpha1.OperationRunAsInvoker {
		errs = append(errs, field.Forbidden(spec.Child("runAs", "mode"), "nobody invokes a migration"))
	}
	if _, err := ResolveParameters(tmpl.Spec.Parameters, nil); err != nil {
		errs = append(errs, field.Forbidden(spec.Child("parameters"), "nobody gives a migration its parameters, so each needs a default: "+err.Error()))
	}
	switch len(migrates) {
	case 0:
		errs = append(errs, field.Required(steps, "a migration needs a "+MigrateStepType+" step, or the component would never move"))
	case 1:
	default:
		errs = append(errs, field.Forbidden(migrates[1], "a component moves once: there is a "+MigrateStepType+" step already"))
	}
	return errs
}

// FindMigration is the template that takes a component from type from to type to, or nil.
func FindMigration(ctx context.Context, cli client.Reader, from, to string) (*v2alpha1.OperationTemplate, error) {
	found, err := migrations(ctx, cli, from, to)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	if len(found) > 1 {
		names := make([]string, 0, len(found))
		for _, t := range found {
			names = append(names, t.Name)
		}
		return nil, fmt.Errorf("more than one OperationTemplate in %s migrates %s to %s: %s", oam.SystemDefinitionNamespace, from, to, strings.Join(names, ", "))
	}
	return found[0], nil
}

// MigratesAlso is the name of another template that makes the change tmpl does, or "".
func MigratesAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	m := tmpl.Spec.Attach.Migration
	if m == nil {
		return "", nil
	}
	found, err := migrations(ctx, cli, m.From, m.To)
	if err != nil {
		return "", err
	}
	for _, t := range found {
		if t.Name != tmpl.Name {
			return t.Name, nil
		}
	}
	return "", nil
}

func migrations(ctx context.Context, cli client.Reader, from, to string) ([]*v2alpha1.OperationTemplate, error) {
	list := &v2alpha1.OperationTemplateList{}
	if err := cli.List(ctx, list, client.InNamespace(oam.SystemDefinitionNamespace)); err != nil {
		return nil, fmt.Errorf("list OperationTemplates in %s: %w", oam.SystemDefinitionNamespace, err)
	}
	var out []*v2alpha1.OperationTemplate
	for i := range list.Items {
		if m := list.Items[i].Spec.Attach.Migration; m != nil && SameType(m.From, from) && SameType(m.To, to) {
			out = append(out, &list.Items[i])
		}
	}
	return out, nil
}

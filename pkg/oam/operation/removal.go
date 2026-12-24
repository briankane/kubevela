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
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

// RemoveStepType is the step of a removal in which the target goes.
const RemoveStepType = "remove-target"

// Removable reports whether scope is one of what can be removed.
func Removable(scope v2alpha1.OperationAttachScope) bool {
	return scope == v2alpha1.OperationAttachScopeTenant || scope == v2alpha1.OperationAttachScopeProject
}

// checkRemoval is what is wrong with tmpl as a removal, or with its scope if it is none.
func checkRemoval(tmpl *v2alpha1.OperationTemplate) field.ErrorList {
	spec := field.NewPath("spec")
	at, scope := spec.Child("attach", "scope"), Scope(&tmpl.Spec.Attach)
	if !tmpl.Spec.Attach.Removal() {
		if Removable(scope) {
			return field.ErrorList{field.Forbidden(at, fmt.Sprintf("a template of scope %s runs when one is removed: give attach.hook.remove", scope))}
		}
		return nil
	}
	var errs field.ErrorList
	if !Removable(scope) {
		errs = append(errs, field.Forbidden(at, "attach.hook.remove is for scope Tenant or Project"))
	}
	if r := tmpl.Spec.RunAs; r == nil || r.ServiceAccountName == "" {
		errs = append(errs, field.Required(spec.Child("runAs", "serviceAccountName"), "a removal runs outside the project that goes, so it has none to run as"))
	}
	return errs
}

// FindRemoval is the template that runs when a target of scope is removed, or nil.
func FindRemoval(ctx context.Context, cli client.Reader, scope v2alpha1.OperationAttachScope) (*v2alpha1.OperationTemplate, error) {
	found, err := removals(ctx, cli, scope)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	if len(found) > 1 {
		names := make([]string, 0, len(found))
		for _, t := range found {
			names = append(names, t.Name)
		}
		return nil, fmt.Errorf("more than one OperationTemplate in %s is for the removal of a %s: %s", oam.SystemDefinitionNamespace, scope, strings.Join(names, ", "))
	}
	return found[0], nil
}

// RemovesAlso is the name of another template for the removal tmpl is for, or "".
func RemovesAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	if !tmpl.Spec.Attach.Removal() {
		return "", nil
	}
	found, err := removals(ctx, cli, Scope(&tmpl.Spec.Attach))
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

func removals(ctx context.Context, cli client.Reader, scope v2alpha1.OperationAttachScope) ([]*v2alpha1.OperationTemplate, error) {
	list := &v2alpha1.OperationTemplateList{}
	if err := cli.List(ctx, list, client.InNamespace(oam.SystemDefinitionNamespace)); err != nil {
		return nil, fmt.Errorf("list OperationTemplates in %s: %w", oam.SystemDefinitionNamespace, err)
	}
	var out []*v2alpha1.OperationTemplate
	for i := range list.Items {
		if t := &list.Items[i]; t.Spec.Attach.Removal() && Scope(&t.Spec.Attach) == scope {
			out = append(out, t)
		}
	}
	return out, nil
}

// NewRemoval is the Operation that removes target, which removed says more of, with the OperationTemplate called template.
// It is in vela-system, which outlives the target. Another target of the same name has another Operation.
func NewRemoval(template string, target v2alpha1.OperationTarget, removed v2alpha1.OperationRemoved) *v2alpha1.Operation {
	on := target.Name
	if target.Tenant != "" {
		on = target.Tenant + "-" + target.Name
	}
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: shorten("remove-"+on, string(target.Kind)+"/"+string(removed.UID))},
		Spec: v2alpha1.OperationSpec{
			Template: template,
			Target:   &target,
			Clusters: []string{multicluster.Local},
			Removal:  &removed,
			// That it Succeeded is why the target may go, so it is not collected before KubeVela has seen it.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// TargetKey is where the Tenant or the Project that target names is.
func TargetKey(target *v2alpha1.OperationTarget) client.ObjectKey {
	if target.Kind == v2alpha1.OperationTargetProject {
		return client.ObjectKey{Namespace: tenancy.TenantNamespace(target.Tenant), Name: target.Name}
	}
	return client.ObjectKey{Name: target.Name}
}

// Removing reports whether op has got to its remove-target step, which waits for the target to go.
func Removing(op *v2alpha1.Operation) bool {
	return waitingStep(op, RemoveStepType) != ""
}

// RemovedInfo is what the steps of a removal read as context.tenant and context.project. A Tenant's has no one project.
func RemovedInfo(op *v2alpha1.Operation) tenancyctx.Info {
	var info tenancyctx.Info
	r := op.Spec.Removal
	if r == nil || len(r.TenantPath) == 0 {
		return info.Filled()
	}
	info.Tenant = tenancyctx.Tenant{Name: r.TenantPath[len(r.TenantPath)-1], Path: r.TenantPath, Attributes: r.TenantAttributes}
	if op.Spec.Target != nil && op.Spec.Target.Kind == v2alpha1.OperationTargetProject && len(r.Projects) == 1 {
		p := r.Projects[0]
		info.Project = tenancyctx.Project{Name: p.Name, Attributes: p.Attributes, Environments: map[string]tenancyctx.Environment{}}
		for name, e := range p.Environments {
			info.Project.Environments[name] = tenancyctx.Environment{Namespace: e.Namespace, Clusters: append([]string{}, e.Clusters...)}
		}
	}
	return info.Filled()
}

// RemovalContextSchema types what RemovalContext gives.
const RemovalContextSchema = `close({
	namespace: string
	projects: [...close({
		name:      string
		namespace: string
		attributes: [string]: string
		environments: [string]: close({namespace: string, clusters: [...string]})
	})]
})`

// RemovalContext is what the steps of a removal read as context.removal. Every field is there, so that no step has to ask.
func RemovalContext(r *v2alpha1.OperationRemoved) map[string]interface{} {
	projects := make([]interface{}, 0, len(r.Projects))
	for _, p := range r.Projects {
		attributes, environments := map[string]interface{}{}, map[string]interface{}{}
		for k, v := range p.Attributes {
			attributes[k] = v
		}
		for name, e := range p.Environments {
			clusters := make([]interface{}, 0, len(e.Clusters))
			for _, c := range e.Clusters {
				clusters = append(clusters, c)
			}
			environments[name] = map[string]interface{}{"namespace": e.Namespace, "clusters": clusters}
		}
		projects = append(projects, map[string]interface{}{"name": p.Name, "namespace": p.Namespace, "attributes": attributes, "environments": environments})
	}
	return map[string]interface{}{"namespace": r.Namespace, "projects": projects}
}

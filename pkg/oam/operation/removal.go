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
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	addonutil "github.com/oam-dev/kubevela/pkg/utils/addon"
)

// RemoveStepType is the step of a removal in which the target goes.
const RemoveStepType = "remove-target"

// Removable reports whether scope is one of what can be removed.
func Removable(scope v2alpha1.OperationAttachScope) bool {
	return scope == v2alpha1.OperationAttachScopeTenant || scope == v2alpha1.OperationAttachScopeProject || scope == v2alpha1.OperationAttachScopeAddon
}

// removalOf is what the removal tmpl is for is called: a Tenant, a Project, or an addon by name.
func removalOf(scope v2alpha1.OperationAttachScope, addon string) string {
	if scope == v2alpha1.OperationAttachScopeAddon {
		return "addon " + addon
	}
	return "a " + string(scope)
}

// RemovalOf is what is removed when KubeVela runs a template with attach, a hook of a removal.
func RemovalOf(attach *v2alpha1.OperationAttach) string {
	return removalOf(Scope(attach), attach.Hook.Remove.Addon)
}

// checkRemoval is what is wrong with tmpl as a removal, or with its scope if it is none.
func checkRemoval(tmpl *v2alpha1.OperationTemplate) field.ErrorList {
	spec := field.NewPath("spec")
	at, scope := spec.Child("attach", "scope"), Scope(&tmpl.Spec.Attach)
	if !tmpl.Spec.Attach.Removal() {
		if scope == v2alpha1.OperationAttachScopeAddon {
			if tmpl.Spec.Attach.Upgrade() != nil {
				return nil
			}
			return field.ErrorList{field.Forbidden(at, "a template of scope Addon runs when one is removed or upgraded: give attach.hook.remove or attach.hook.upgrade")}
		}
		if Removable(scope) {
			return field.ErrorList{field.Forbidden(at, fmt.Sprintf("a template of scope %s runs when one is removed: give attach.hook.remove", scope))}
		}
		return nil
	}
	var errs field.ErrorList
	if !Removable(scope) {
		errs = append(errs, field.Forbidden(at, "attach.hook.remove is for scope Tenant, Project or Addon"))
	} else if named := tmpl.Spec.Attach.Hook.Remove.Addon != ""; named != (scope == v2alpha1.OperationAttachScopeAddon) {
		addon := spec.Child("attach", "hook", "remove", "addon")
		if named {
			errs = append(errs, field.Forbidden(addon, "it is for scope Addon"))
		} else {
			errs = append(errs, field.Required(addon, "say which addon's removal it is"))
		}
	}
	if r := tmpl.Spec.RunAs; r == nil || r.ServiceAccountName == "" {
		errs = append(errs, field.Required(spec.Child("runAs", "serviceAccountName"), "a removal runs in no project, so it has none to run as"))
	}
	return errs
}

// FindRemoval is the template that runs when target is removed, or nil.
func FindRemoval(ctx context.Context, cli client.Reader, target *v2alpha1.OperationTarget) (*v2alpha1.OperationTemplate, error) {
	scope, addon := v2alpha1.OperationAttachScope(target.Kind), ""
	if target.Kind == v2alpha1.OperationTargetAddon {
		addon = target.Name
	}
	found, err := removals(ctx, cli, scope, addon)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	if len(found) > 1 {
		names := make([]string, 0, len(found))
		for _, t := range found {
			names = append(names, t.Name)
		}
		return nil, fmt.Errorf("more than one OperationTemplate in %s is for the removal of %s: %s", oam.SystemDefinitionNamespace, removalOf(scope, addon), strings.Join(names, ", "))
	}
	return found[0], nil
}

// Removes reports whether a template with attach is for the removal of target.
func Removes(attach *v2alpha1.OperationAttach, target *v2alpha1.OperationTarget) bool {
	return attach.Removal() && CheckTargetKind(Scope(attach), target) == nil &&
		(target.Kind != v2alpha1.OperationTargetAddon || attach.Hook.Remove.Addon == target.Name)
}

// RemovesAlso is the name of another template for the removal tmpl is for, or "".
func RemovesAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	if !tmpl.Spec.Attach.Removal() {
		return "", nil
	}
	found, err := removals(ctx, cli, Scope(&tmpl.Spec.Attach), tmpl.Spec.Attach.Hook.Remove.Addon)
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

func removals(ctx context.Context, cli client.Reader, scope v2alpha1.OperationAttachScope, addon string) ([]*v2alpha1.OperationTemplate, error) {
	list := &v2alpha1.OperationTemplateList{}
	if err := cli.List(ctx, list, client.InNamespace(oam.SystemDefinitionNamespace)); err != nil {
		return nil, fmt.Errorf("list OperationTemplates in %s: %w", oam.SystemDefinitionNamespace, err)
	}
	var out []*v2alpha1.OperationTemplate
	for i := range list.Items {
		if t := &list.Items[i]; t.Spec.Attach.Removal() && Scope(&t.Spec.Attach) == scope && t.Spec.Attach.Hook.Remove.Addon == addon {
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

// TargetKey is where the Tenant, the Project or the addon's Application that target names is.
func TargetKey(target *v2alpha1.OperationTarget) client.ObjectKey {
	switch target.Kind { //nolint:exhaustive // the rest are removed by nobody
	case v2alpha1.OperationTargetProject:
		return client.ObjectKey{Namespace: tenancy.TenantNamespace(target.Tenant), Name: target.Name}
	case v2alpha1.OperationTargetAddon:
		return client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: addonutil.Addon2AppName(target.Name)}
	}
	return client.ObjectKey{Name: target.Name}
}

// TargetResource is the resource that the Tenant, the Project or the addon's Application that target names is one of.
func TargetResource(target *v2alpha1.OperationTarget) schema.GroupVersionResource {
	switch target.Kind { //nolint:exhaustive // the rest are removed by nobody
	case v2alpha1.OperationTargetProject:
		return v1alpha1.SchemeGroupVersion.WithResource("projects")
	case v2alpha1.OperationTargetAddon:
		return v1beta1.SchemeGroupVersion.WithResource("applications")
	}
	return v1alpha1.SchemeGroupVersion.WithResource("tenants")
}

// ReadTarget reads what target names, or gives nil where it is not there, or is another that only has its name.
func ReadTarget(ctx context.Context, cli client.Reader, target *v2alpha1.OperationTarget, uid types.UID) (*metav1.PartialObjectMetadata, error) {
	live := &metav1.PartialObjectMetadata{}
	live.SetGroupVersionKind(v1alpha1.SchemeGroupVersion.WithKind(string(target.Kind)))
	if target.Kind == v2alpha1.OperationTargetAddon {
		live.SetGroupVersionKind(v1beta1.ApplicationKindVersionKind)
	}
	if err := cli.Get(ctx, TargetKey(target), live); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if live.UID != uid {
		return nil, nil
	}
	return live, nil
}

// AddonTarget is the addon that app is, as the target of its removal, or nil for any other Application.
func AddonTarget(app client.Object) *v2alpha1.OperationTarget {
	target := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: app.GetLabels()[oam.LabelAddonName]}
	if client.ObjectKeyFromObject(app) != TargetKey(target) {
		return nil
	}
	return target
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

// RemovalContextSchema types what RemovalContext gives for a removal of scope.
func RemovalContextSchema(scope v2alpha1.OperationAttachScope) string {
	if scope == v2alpha1.OperationAttachScopeAddon {
		return `close({namespace: string, addon: string, version: string, clusters: [...string]})`
	}
	return tenancyRemovalSchema
}

const tenancyRemovalSchema = `close({
	namespace: string
	projects: [...close({
		name:      string
		namespace: string
		attributes: [string]: string
		environments: [string]: close({namespace: string, clusters: [...string]})
	})]
})`

// RemovalContext is what the steps of a removal read as context.removal. Every field is there, so that no step has to ask.
func RemovalContext(target *v2alpha1.OperationTarget, r *v2alpha1.OperationRemoved) map[string]interface{} {
	if r.Addon != nil {
		clusters := make([]interface{}, 0, len(r.Addon.Clusters))
		for _, c := range r.Addon.Clusters {
			clusters = append(clusters, c)
		}
		return map[string]interface{}{"namespace": r.Namespace, "addon": target.Name, "version": r.Addon.Version, "clusters": clusters}
	}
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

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
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/multicluster"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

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

// HookOnly reports whether scope is of what Operations run against only as it is removed or upgraded.
func HookOnly(scope v2alpha1.OperationAttachScope) bool {
	return scope == v2alpha1.OperationAttachScopeTenant || scope == v2alpha1.OperationAttachScopeProject || scope == v2alpha1.OperationAttachScopeAddon
}

// removalOf is what a removal of scope is called: a Tenant, a Project, an Application, or an addon by name.
func removalOf(scope v2alpha1.OperationAttachScope, addon string) string {
	switch scope { //nolint:exhaustive // the rest take no name and no "an"
	case v2alpha1.OperationAttachScopeAddon:
		return "addon " + addon
	case v2alpha1.OperationAttachScopeApplication:
		return "an Application it matches"
	case v2alpha1.OperationAttachScopeCluster:
		return "a cluster it matches"
	}
	return "a " + string(scope)
}

// RemovalOf is what is removed when KubeVela runs a template with attach, a hook of a removal.
func RemovalOf(attach *v2alpha1.OperationAttach) string {
	if Scope(attach) == v2alpha1.OperationAttachScopeComponent {
		return componentOf(attach.AllowedComponentTypes...)
	}
	return removalOf(Scope(attach), attach.Hook.Remove.Addon)
}

// checkRemoval is what is wrong with tmpl as a removal, or with its scope if it is none.
func checkRemoval(tmpl *v2alpha1.OperationTemplate) field.ErrorList {
	spec := field.NewPath("spec")
	at, scope := spec.Child("attach", "scope"), Scope(&tmpl.Spec.Attach)
	if !tmpl.Spec.Attach.Removal() {
		if scope == v2alpha1.OperationAttachScopeAddon || scope == v2alpha1.OperationAttachScopeTenant {
			if tmpl.Spec.Attach.Upgrade() != nil {
				return nil
			}
			return field.ErrorList{field.Forbidden(at, fmt.Sprintf("a template of scope %s runs when one is removed or upgraded: give attach.hook.remove or attach.hook.upgrade", scope))}
		}
		if HookOnly(scope) {
			return field.ErrorList{field.Forbidden(at, fmt.Sprintf("a template of scope %s runs when one is removed: give attach.hook.remove", scope))}
		}
		return nil
	}
	var errs field.ErrorList
	ofComponent := scope == v2alpha1.OperationAttachScopeComponent
	ofApplication := scope == v2alpha1.OperationAttachScopeApplication || ofComponent
	if !HookOnly(scope) && !ofApplication && scope != v2alpha1.OperationAttachScopeCluster {
		errs = append(errs, field.Forbidden(at, "attach.hook.remove is for scope Component, Application, Cluster, Tenant, Project or Addon"))
	} else if named := tmpl.Spec.Attach.Hook.Remove.Addon != ""; named != (scope == v2alpha1.OperationAttachScopeAddon) {
		addon := spec.Child("attach", "hook", "remove", "addon")
		if named {
			errs = append(errs, field.Forbidden(addon, "it is for scope Addon"))
		} else {
			errs = append(errs, field.Required(addon, "say which addon's removal it is"))
		}
	}
	if r := tmpl.Spec.RunAs; !ofApplication && (r == nil || r.ServiceAccountName == "") {
		errs = append(errs, field.Required(spec.Child("runAs", "serviceAccountName"), "a removal runs in no project, so it has none to run as"))
	}
	if ofComponent && len(tmpl.Spec.Attach.AllowedComponentTypes) == 0 {
		errs = append(errs, field.Required(spec.Child("attach", "allowedComponentTypes"), "say which types it is for: one for every type would hold every component"))
	}
	if ofApplication {
		errs = append(errs, checkNoneAfter(tmpl)...)
	}
	return errs
}

// checkNoneAfter refuses a dispatch step that comes after the remove-target step of tmpl, when no component is left.
func checkNoneAfter(tmpl *v2alpha1.OperationTemplate) field.ErrorList {
	var errs field.ErrorList
	gone := false
	for i, s := range tmpl.Spec.Workflow.Steps {
		at := field.NewPath("spec", "workflow", "steps").Index(i)
		for j, sub := range s.SubSteps {
			if gone && sub.Type == DispatchStepType {
				errs = append(errs, field.Forbidden(at.Child("subSteps").Index(j), goneBy))
			}
		}
		if gone && s.Type == DispatchStepType {
			errs = append(errs, field.Forbidden(at, goneBy))
		}
		gone = gone || s.Type == RemoveStepType || slices.ContainsFunc(s.SubSteps, func(sub oamv1alpha1.WorkflowStepBase) bool { return sub.Type == RemoveStepType })
	}
	return errs
}

const goneBy = "the Application, or all of it that is to go, is gone after the " + RemoveStepType + " step, and has no components to dispatch to"

// FindApplicationRemoval is the template that runs when app, which is no addon, is removed, or nil.
func FindApplicationRemoval(ctx context.Context, cli client.Reader, app *v1beta1.Application) (*v2alpha1.OperationTemplate, error) {
	found, err := ApplicationRemovals(ctx, cli, app)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	if len(found) > 1 {
		return nil, severalFor(found, "Application "+app.Name)
	}
	return found[0], nil
}

// ApplicationRemovals are the templates that match app, which is no addon, for its removal. What is in vela-system is the
// platform's own, and none is for it.
func ApplicationRemovals(ctx context.Context, cli client.Reader, app *v1beta1.Application) ([]*v2alpha1.OperationTemplate, error) {
	if app.Namespace == oam.SystemDefinitionNamespace {
		return nil, nil
	}
	found, err := removals(ctx, cli, v2alpha1.OperationAttachScopeApplication, "")
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(found, func(t *v2alpha1.OperationTemplate) bool { return MatchesApplication(app, &t.Spec.Attach) != nil }), nil
}

// FindClusterRemoval is the template that runs when sc is removed, or nil.
func FindClusterRemoval(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) (*v2alpha1.OperationTemplate, error) {
	found, err := removals(ctx, cli, v2alpha1.OperationAttachScopeCluster, "")
	if err != nil {
		return nil, err
	}
	var matches []*v2alpha1.OperationTemplate
	for _, t := range found {
		ok, err := MatchesCluster(sc, &t.Spec.Attach)
		if err != nil {
			return nil, fmt.Errorf("OperationTemplate %s: %w", t.Name, err)
		}
		if ok {
			matches = append(matches, t)
		}
	}
	switch len(matches) {
	case 0:
		return nil, nil
	case 1:
		return matches[0], nil
	}
	return nil, severalFor(matches, "cluster "+sc.Name)
}

// HoldsClusterRemoval reports whether the removal of sc is to wait: some template is for it, or may be, where its selector can't
// be read.
func HoldsClusterRemoval(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) (bool, error) {
	found, err := ClusterRemovals(ctx, cli, sc)
	return len(found) > 0, err
}

// ClusterRemovals are the templates that are for the removal of sc, or may be, where their selector can't be read.
func ClusterRemovals(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) ([]*v2alpha1.OperationTemplate, error) {
	found, err := removals(ctx, cli, v2alpha1.OperationAttachScopeCluster, "")
	return slices.DeleteFunc(found, func(t *v2alpha1.OperationTemplate) bool {
		ok, err := MatchesCluster(sc, &t.Spec.Attach)
		return !ok && err == nil
	}), err
}

func severalFor(found []*v2alpha1.OperationTemplate, what string) error {
	names := make([]string, 0, len(found))
	for _, t := range found {
		names = append(names, t.Name)
	}
	slices.Sort(names)
	return fmt.Errorf("more than one OperationTemplate in %s is for the removal of %s: %s", oam.SystemDefinitionNamespace, what, strings.Join(names, ", "))
}

// FindRemoval is the template that runs when target, a Tenant, a Project or an addon, is removed, or nil.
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
		return nil, severalFor(found, removalOf(scope, addon))
	}
	return found[0], nil
}

// Removes reports whether a template with attach is for the removal of target. Of an Application or a cluster it says nothing
// of whether attach selects it.
func Removes(attach *v2alpha1.OperationAttach, target *v2alpha1.OperationTarget) bool {
	return attach.Removal() && CheckTargetKind(Scope(attach), target) == nil &&
		(target.Kind != v2alpha1.OperationTargetAddon || attach.Hook.Remove.Addon == target.Name)
}

// RemovesAlso is the name of another template for the removal tmpl is for, or "". Of two that are for Applications, or for clusters, both may
// match only some, so that is for whoever deletes one to be told: see RemovesAnyAlso.
func RemovesAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	if tmpl.Spec.Attach.Removal() && Scope(&tmpl.Spec.Attach) == v2alpha1.OperationAttachScopeComponent {
		return leavesAlso(ctx, cli, tmpl)
	}
	if !tmpl.Spec.Attach.Removal() || selects(Scope(&tmpl.Spec.Attach)) {
		return "", nil
	}
	return alsoFor(ctx, cli, tmpl, func(*v2alpha1.OperationAttach) bool { return true })
}

// selects reports whether a template for the removal of what scope is may be for only some of them.
func selects(scope v2alpha1.OperationAttachScope) bool {
	return scope == v2alpha1.OperationAttachScopeApplication || scope == v2alpha1.OperationAttachScopeCluster
}

// RemovesAnyAlso is the name of another template that, as tmpl is, is for the removal of every Application, or of every
// cluster, or "".
func RemovesAnyAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	any := func(a *v2alpha1.OperationAttach) bool {
		return a.Selector == nil && len(a.Annotations) == 0 && len(a.RequiredComponentTypes) == 0 && a.ClusterSelector == nil
	}
	if a := &tmpl.Spec.Attach; !a.Removal() || !selects(Scope(a)) || !any(a) {
		return "", nil
	}
	return alsoFor(ctx, cli, tmpl, any)
}

func alsoFor(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate, is func(*v2alpha1.OperationAttach) bool) (string, error) {
	found, err := removals(ctx, cli, Scope(&tmpl.Spec.Attach), tmpl.Spec.Attach.Hook.Remove.Addon)
	if err != nil {
		return "", err
	}
	for _, t := range found {
		if t.Name != tmpl.Name && is(&t.Spec.Attach) {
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
// It is in vela-system, which outlives the target, or in the Application's or the SpokeCluster's own namespace, whose people it
// is for. Another target of the same name has another Operation.
func NewRemoval(template string, target v2alpha1.OperationTarget, removed v2alpha1.OperationRemoved) *v2alpha1.Operation {
	on := target.Name
	if target.Tenant != "" {
		on = target.Tenant + "-" + target.Name
	}
	namespace, in := oam.SystemDefinitionNamespace, multicluster.Local
	if target.Kind == v2alpha1.OperationTargetApplication || target.Kind == v2alpha1.OperationTargetCluster {
		namespace = removed.Namespace
	}
	if target.Kind == v2alpha1.OperationTargetCluster {
		in = target.Name
	}
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: shorten("remove-"+on, string(target.Kind)+"/"+string(removed.UID))},
		Spec: v2alpha1.OperationSpec{
			Template: template,
			Target:   &target,
			Clusters: []string{in},
			Removal:  &removed,
			// That it Succeeded is why the target may go, so it is not collected before KubeVela has seen it.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// TargetKey is where the Tenant, the Project, the Application, the SpokeCluster or the addon's that target, of an Operation in namespace,
// names is.
func TargetKey(namespace string, target *v2alpha1.OperationTarget) client.ObjectKey {
	switch target.Kind { //nolint:exhaustive // the rest are removed by nobody
	case v2alpha1.OperationTargetProject:
		return client.ObjectKey{Namespace: tenancy.TenantNamespace(target.Tenant), Name: target.Name}
	case v2alpha1.OperationTargetAddon:
		return client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: addonutil.Addon2AppName(target.Name)}
	case v2alpha1.OperationTargetApplication, v2alpha1.OperationTargetCluster:
		return client.ObjectKey{Namespace: namespace, Name: target.Name}
	}
	return client.ObjectKey{Name: target.Name}
}

// TargetResource is the resource that the Tenant, the Project, the Application, the SpokeCluster or the addon's that target names is one of.
func TargetResource(target *v2alpha1.OperationTarget) schema.GroupVersionResource {
	switch target.Kind { //nolint:exhaustive // the rest are removed by nobody
	case v2alpha1.OperationTargetProject:
		return v1alpha1.SchemeGroupVersion.WithResource("projects")
	case v2alpha1.OperationTargetAddon, v2alpha1.OperationTargetApplication:
		return v1beta1.SchemeGroupVersion.WithResource("applications")
	case v2alpha1.OperationTargetCluster:
		return v1beta1.SchemeGroupVersion.WithResource("spokeclusters")
	}
	return v1alpha1.SchemeGroupVersion.WithResource("tenants")
}

// ReadTarget reads what target, of an Operation in namespace, names, or gives nil where it is not there, or is another that only has its name.
func ReadTarget(ctx context.Context, cli client.Reader, namespace string, target *v2alpha1.OperationTarget, uid types.UID) (*metav1.PartialObjectMetadata, error) {
	live := &metav1.PartialObjectMetadata{}
	live.SetGroupVersionKind(v1alpha1.SchemeGroupVersion.WithKind(string(target.Kind)))
	if target.Kind == v2alpha1.OperationTargetAddon || target.Kind == v2alpha1.OperationTargetApplication {
		live.SetGroupVersionKind(v1beta1.ApplicationKindVersionKind)
	}
	if target.Kind == v2alpha1.OperationTargetCluster {
		live.SetGroupVersionKind(v1beta1.SchemeGroupVersion.WithKind("SpokeCluster"))
	}
	if err := cli.Get(ctx, TargetKey(namespace, target), live); err != nil {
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
	if client.ObjectKeyFromObject(app) != TargetKey("", target) {
		return nil
	}
	return target
}

// Removing reports whether op has got to its remove-target step, which waits for the target to go.
func Removing(op *v2alpha1.Operation) bool {
	return waitingStep(op, RemoveStepType) != ""
}

// Outlives reports whether op removes an Application, or a component of one, and has let it go, so that it goes on without it.
func Outlives(op *v2alpha1.Operation) bool {
	return op.Spec.Removal != nil && (op.Spec.Removal.Application != nil || IsLeaving(op)) && ReachedRemoval(op)
}

// ReachedRemoval reports whether op has got to its remove-target step, or past it, so that nothing waits for op any more.
func ReachedRemoval(op *v2alpha1.Operation) bool {
	return slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool {
		return slices.ContainsFunc(stepsOfType(op, &ws, RemoveStepType), func(s workflowv1alpha1.StepStatus) bool {
			return s.Phase == workflowv1alpha1.WorkflowStepPhaseRunning || s.Phase == workflowv1alpha1.WorkflowStepPhaseSucceeded
		})
	})
}

// RunningOn are the Operations that app, which is being deleted, waits for: those that have it or a component of it for their
// target and are not over, but for its own removal. Those another dispatched are part of that one.
func RunningOn(ctx context.Context, cli client.Reader, app *v1beta1.Application) ([]*v2alpha1.Operation, error) {
	list := &v2alpha1.OperationList{}
	if err := cli.List(ctx, list, client.InNamespace(app.Namespace)); err != nil {
		return nil, fmt.Errorf("list the Operations in %s: %w", app.Namespace, err)
	}
	var out []*v2alpha1.Operation
	for i := range list.Items {
		op := &list.Items[i]
		if op.Spec.Target.OfApplication() && op.Spec.Target.ApplicationName() == app.Name && op.Spec.Removal == nil && !op.IsTerminal() && !IsChild(op) {
			out = append(out, op)
		}
	}
	slices.SortFunc(out, func(a, b *v2alpha1.Operation) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// ChangedInfo is what the steps of a removal or an upgrade read as context.tenant and context.project. A Tenant's has no one
// project.
func ChangedInfo(op *v2alpha1.Operation) tenancyctx.Info {
	var info tenancyctx.Info
	if up := op.Spec.Upgrade; up != nil && up.Tenant != nil {
		info.Tenant = tenancyctx.Tenant{Name: op.Spec.Target.Name, Path: up.Tenant.Path, Attributes: up.Tenant.Attributes}
		return info.Filled()
	}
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
	if scope == v2alpha1.OperationAttachScopeComponent {
		return `close({namespace: string, component: string, type: string, part: string})`
	}
	if scope == v2alpha1.OperationAttachScopeApplication {
		return `close({namespace: string, components: [...close({name: string, type: string})], clusters: [...string]})`
	}
	if scope == v2alpha1.OperationAttachScopeCluster {
		return `close({namespace: string, destroyed: bool})`
	}
	return tenancyRemovalSchema
}

const (
	projectsSchema = `projects: [...close({
		name:      string
		namespace: string
		attributes: [string]: string
		environments: [string]: close({namespace: string, clusters: [...string]})
	})]`
	tenancyRemovalSchema = `close({namespace: string, ` + projectsSchema + `})`
)

func listOf(names []string) []interface{} {
	out := make([]interface{}, 0, len(names))
	for _, n := range names {
		out = append(out, n)
	}
	return out
}

func projectsContext(of []v2alpha1.OperationRemovedProject) []interface{} {
	projects := make([]interface{}, 0, len(of))
	for _, p := range of {
		attributes, environments := map[string]interface{}{}, map[string]interface{}{}
		for k, v := range p.Attributes {
			attributes[k] = v
		}
		for name, e := range p.Environments {
			environments[name] = map[string]interface{}{"namespace": e.Namespace, "clusters": listOf(e.Clusters)}
		}
		projects = append(projects, map[string]interface{}{"name": p.Name, "namespace": p.Namespace, "attributes": attributes, "environments": environments})
	}
	return projects
}

// RemovalContext is what the steps of a removal read as context.removal. Every field is there, so that no step has to ask.
func RemovalContext(target *v2alpha1.OperationTarget, r *v2alpha1.OperationRemoved) map[string]interface{} {
	if r.Addon != nil {
		return map[string]interface{}{"namespace": r.Namespace, "addon": target.Name, "version": r.Addon.Version, "clusters": listOf(r.Addon.Clusters)}
	}
	if r.Component != nil {
		return map[string]interface{}{"namespace": r.Namespace, "component": target.Name, "type": r.Component.Type, "part": r.Component.Part}
	}
	if r.Cluster != nil {
		return map[string]interface{}{"namespace": r.Namespace, "destroyed": r.Cluster.Destroyed}
	}
	if r.Application != nil {
		components := make([]interface{}, 0, len(r.Application.Components))
		for _, c := range r.Application.Components {
			components = append(components, map[string]interface{}{"name": c.Name, "type": c.Type})
		}
		return map[string]interface{}{"namespace": r.Namespace, "components": components, "clusters": listOf(r.Application.Clusters)}
	}
	return map[string]interface{}{"namespace": r.Namespace, "projects": projectsContext(r.Projects)}
}

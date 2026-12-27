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
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// definitionKinds pairs each definition kind with its local definition kind (KEP-2.36) and how the Application
// names it.
var definitionKinds = []struct {
	typ   reflect.Type
	local v1alpha1.LocalDefinitionKind
	used  func(*definitionUsage) map[string][]*field.Path
}{
	{reflect.TypeOf(v1beta1.ComponentDefinition{}), "component", func(u *definitionUsage) map[string][]*field.Path {
		return pathsBy(u.componentTypes, componentTypePaths)
	}},
	{reflect.TypeOf(v1beta1.TraitDefinition{}), "trait", func(u *definitionUsage) map[string][]*field.Path {
		return pathsBy(u.traitTypes, traitTypePaths)
	}},
	{reflect.TypeOf(v1beta1.PolicyDefinition{}), "policy", func(u *definitionUsage) map[string][]*field.Path {
		return pathsBy(u.policyTypes, policyTypePaths)
	}},
	{reflect.TypeOf(v1beta1.WorkflowStepDefinition{}), "workflowstep", func(u *definitionUsage) map[string][]*field.Path {
		return pathsBy(u.workflowStepTypes, workflowStepTypePaths)
	}},
	{reflect.TypeOf(v1beta1.SourceDefinition{}), "source", func(u *definitionUsage) map[string][]*field.Path {
		return pathsBy(u.sourceTypes, sourceTypePaths)
	}},
}

// kindNames are the kinds as people write them.
var kindNames = map[v1alpha1.LocalDefinitionKind]string{"component": "component", "trait": "trait", "policy": "policy",
	"workflowstep": "workflow step", "source": "source"}

func pathsBy[L any](m map[string]L, paths func(L) []*field.Path) map[string][]*field.Path {
	out := make(map[string][]*field.Path, len(m))
	for k, v := range m {
		out[k] = paths(v)
	}
	return out
}

// Access is what an Application's project makes of it.
type Access struct {
	Errs     field.ErrorList
	Warnings []string
	// As validates the Application as its project is to be answered: reading no definition the project is not told of.
	As *ValidatingHandler
	// unsaid refuses for those definitions, where nothing else has.
	unsaid field.ErrorList
}

// Refuse is errs, what As went on to find, or where that is nothing, a refusal for what the project is not told of.
func (a Access) Refuse(errs field.ErrorList) field.ErrorList {
	if len(errs) > 0 {
		return errs
	}
	return a.unsaid
}

// Client reads as As does.
func (a Access) Client() client.Client { return a.As.Client }

// ValidateAccess checks an Application as its project (KEP-2.36, KEP-2.37): the namespace is a project where the
// hub requires one and is not retired; under --access-mode, every definition it names is one the project may use;
// under --project-mode, every destination its topology resolves to is one of the project's destinations. Under
// --access-mode=audit the definition refusals are warnings.
//
// A project under a ceiling is not told of a definition it may not use: that refusal is logged, and the caller goes on
// with As, for which the definition is missing.
func (h *ValidatingHandler) ValidateAccess(ctx context.Context, app *v1beta1.Application) Access {
	a := Access{As: h}
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		return a
	}
	refuse := func(e *field.Error) Access { return Access{As: h, Errs: field.ErrorList{e}} }
	m, err := tenancy.Lookup(ctx, h.Client, app.Namespace)
	nsPath := field.NewPath("metadata", "namespace")
	if err != nil {
		return refuse(field.InternalError(nsPath, fmt.Errorf("reading the namespace's project: %w", err)))
	}
	if m.Retired {
		return refuse(field.Forbidden(nsPath, fmt.Sprintf(
			"namespace %s is retired: its project was removed, and nothing is placed from it until a hub admin adopts or releases it", app.Namespace)))
	}
	if !m.IsProject() {
		if tenancy.Mode == tenancy.ProjectModeRequired {
			return refuse(field.Forbidden(nsPath, fmt.Sprintf(
				"namespace %s belongs to no tenant, and this hub admits Applications only in project namespaces", app.Namespace)))
		}
		return a
	}
	checker := access.Checker{Decider: access.Logged(access.Local{Reader: h.Client})}
	if access.AccessMode != access.ModeOff {
		refusals, hidden := h.definitionRefusals(ctx, app, m, checker)
		if access.AccessMode == access.ModeEnforce {
			if tenancy.Limited(m.Chain) && len(hidden) > 0 {
				a.As = h.without(hidden)
				refusals = a.leaveUnsaid(app, refusals)
			}
			for _, r := range refusals {
				a.Errs = append(a.Errs, r.err)
			}
		} else {
			for _, r := range refusals {
				a.Warnings = append(a.Warnings, "--access-mode=enforce would refuse "+r.err.Error())
			}
		}
	}
	// Addons install from the Platform's project to whichever clusters they are given.
	if tenancy.Mode != tenancy.ProjectModeOff && tenancy.ProjectTenant(m.Project) != tenancy.PlatformTenant() {
		a.Errs = append(a.Errs, h.destinationRefusals(ctx, app, m)...)
	}
	return a
}

// accessRefusal refuses a definition; typ is set where it is one the project holds no role for, as the Application names it.
type accessRefusal struct {
	err *field.Error
	typ string
	// kind and uses are the definition as the Application names it, told or not; failed is set where nothing could
	// be read to judge it by.
	kind, uses string
	failed     bool
}

// leaveUnsaid keeps, of refusals, those a project under a ceiling is told, and logs the rest.
func (a *Access) leaveUnsaid(app *v1beta1.Application, refusals []accessRefusal) []accessRefusal {
	var told []accessRefusal
	for _, r := range refusals {
		if r.typ == "" {
			told = append(told, r)
			continue
		}
		klog.InfoS("definition refused, answered as not found", "app", klog.KObj(app), "field", r.err.Field, "reason", r.err.Detail)
		a.unsaid = append(a.unsaid, field.NotFound(field.NewPath(r.err.Field), r.typ))
	}
	return told
}

// without is h reading as if hidden were not there.
func (h *ValidatingHandler) without(hidden map[hiddenDefinition]bool) *ValidatingHandler {
	c := *h
	c.Client = hiding(h.Client, hidden)
	c.Live = hiding(h.Live, hidden)
	return &c
}

// definitionsUsed is every definition type app uses, by kind, with where: named in it, set by an override or env-binding
// policy, or brought in by the Workflow or Policy objects it refers to. What could not be read is returned apart.
func (h *ValidatingHandler) definitionsUsed(ctx context.Context, app *v1beta1.Application) (map[reflect.Type]map[string][]*field.Path, []unreadableReference) {
	usage, out := collectDefinitionUsage(app), map[reflect.Type]map[string][]*field.Path{}
	for _, kind := range definitionKinds {
		out[kind.typ] = kind.used(usage)
	}
	r := indirectReach(ctx, h.Client, app)
	for _, u := range r.uses {
		typ := reflect.TypeOf(u.newDef()).Elem()
		out[typ][u.defType] = append(out[typ][u.defType], u.path)
	}
	return out, r.unreadable
}

func (h *ValidatingHandler) definitionRefusals(ctx context.Context, app *v1beta1.Application, m tenancy.Membership, checker access.Checker) ([]accessRefusal, map[hiddenDefinition]bool) {
	if app.Spec.Template != nil {
		return h.templateRefusals(ctx, app, m, checker), nil
	}
	var errs []accessRefusal
	hidden := map[hiddenDefinition]bool{}
	uses, unreadable := h.definitionsUsed(ctx, app)
	for _, u := range unreadable {
		errs = append(errs, accessRefusal{err: field.InternalError(u.path, u.err), failed: true})
	}
	s := m.Subject()
	authorable := map[v1alpha1.LocalDefinitionKind]bool{}
	for _, k := range tenancy.LocalDefinitionKinds(m.Chain, m.Project) {
		authorable[k] = true
	}
	ctx = oamutil.SetNamespaceInCtx(ctx, app.Namespace)
	for _, kind := range definitionKinds {
		info := v1beta1.DefinitionTypeMap[kind.typ]
		for _, typ := range sortedTypes(uses[kind.typ]) {
			paths := uses[kind.typ][typ]
			resolution, err := appfile.ResolveType(ctx, h.Client, typ, capTypeFromDefinitionType(kind.typ))
			if err != nil {
				continue // the content checks report a type that does not resolve
			}
			name := baseDefinitionName(resolution.Name)
			home, privileged, found, err := h.definitionHome(ctx, kind.typ, info.GVR.Resource, app.Namespace, name)
			if err != nil {
				for _, p := range paths {
					errs = append(errs, accessRefusal{err: field.InternalError(p, err), failed: true})
				}
				continue
			}
			if !found {
				continue // built-in policy and step types, and missing definitions, which the content checks report
			}
			var why, unheld string
			tenant, err := access.TenantOf(ctx, h.Client, home)
			if err != nil {
				for _, p := range paths {
					errs = append(errs, accessRefusal{err: field.InternalError(p, err), failed: true})
				}
				continue
			}
			switch {
			case tenant != "" && home != oam.SystemDefinitionNamespace && !privileged:
				// A Tenant's definitions are its authors' to write, and every project below it uses them unless they
				// are privileged.
			case home == app.Namespace:
				if !authorable[kind.local] {
					why = fmt.Sprintf("project %s may not author %s definitions, so its own %s is not used", tenancy.ProjectRef(m.Project), kind.local, name)
				}
			default:
				msg, err := checker.Use(ctx, s, tenancy.ProjectNamespace(m.Project), "core.oam.dev", info.GVR.Resource, access.QualifiedName(home, name))
				if err != nil {
					for _, p := range paths {
						errs = append(errs, accessRefusal{err: field.InternalError(p, err), failed: true})
					}
					continue
				}
				if msg != "" {
					why = fmt.Sprintf("project %s may not use %s %s/%s: %s (vela access why use %s/%s --project %s)",
						tenancy.ProjectRef(m.Project), info.Kind, home, name, msg, info.GVR.Resource, access.QualifiedName(home, name), tenancy.ProjectRef(m.Project))
					unheld = typ
					hidden[hiddenDefinition{info.Kind, home, name}] = true
				}
			}
			if why != "" {
				for _, p := range paths {
					errs = append(errs, accessRefusal{err: field.Forbidden(p, why), typ: unheld, kind: kindNames[kind.local], uses: typ})
				}
			}
		}
	}
	return errs, hidden
}

// definitionHome finds where a definition resolves: the Application's namespace, each Tenant namespace above it,
// then vela-system; privileged is its access.oam.dev/privileged label. In each namespace a Definitions 2.0
// Definition of the kind's role stands for the legacy kind.
func (h *ValidatingHandler) definitionHome(ctx context.Context, typ reflect.Type, resource, namespace, name string) (home string, privileged, found bool, err error) {
	above, err := access.TenantNamespacesAbove(ctx, h.Client, namespace)
	if err != nil {
		return "", false, false, err
	}
	for _, ns := range append(append([]string{namespace}, above...), oam.SystemDefinitionNamespace) {
		obj := reflect.New(typ).Interface().(client.Object)
		err := h.Client.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, obj)
		if err == nil {
			return ns, obj.GetLabels()[roles.LabelPrivileged] == "true", true, nil
		}
		if client.IgnoreNotFound(err) != nil {
			return "", false, false, err
		}
		if role := roles.V2Role(resource); role != "" {
			d := &defv2alpha1.Definition{}
			err := h.Client.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, d)
			switch {
			case err == nil && d.Spec.Role == role:
				return ns, d.GetLabels()[roles.LabelPrivileged] == "true", true, nil
			case err != nil && !kerrors.IsNotFound(err) && !meta.IsNoMatchError(err) && !runtime.IsNotRegisteredError(err):
				return "", false, false, err
			}
		}
	}
	return "", false, false, nil
}

func (h *ValidatingHandler) destinationRefusals(ctx context.Context, app *v1beta1.Application, m tenancy.Membership) field.ErrorList {
	var errs field.ErrorList
	reach := m.Reach(app.Namespace)
	for i, p := range app.Spec.Policies {
		if p.Type != v1alpha1.TopologyPolicyType {
			continue
		}
		path := field.NewPath("spec", "policies").Index(i)
		placements, err := pkgpolicy.GetPlacementsFromTopologyPolicies(ctx, h.Client, app.Namespace, []v1beta1.AppPolicy{p}, true)
		if err != nil {
			// Unresolved placements are refused: a destination nobody could check is not one the project was granted.
			errs = append(errs, field.Forbidden(path, fmt.Sprintf("cannot check topology %s against project %s's destinations: %v", p.Name, tenancy.ProjectRef(m.Project), err)))
			continue
		}
		for _, pl := range placements {
			env := pl.Namespace
			if env == "" {
				env = app.Namespace
			}
			// A project reaches its own namespace on the hub without a grant.
			if pl.Cluster == multicluster.ClusterLocalName && env == app.Namespace {
				continue
			}
			// The controller's list, not the project's role bindings: a hub-wide default grant names no place.
			if !slices.Contains(reach, pl.Cluster+"/"+env) {
				klog.InfoS("destination refused", "app", klog.KObj(app), "cluster", pl.Cluster, "env", env)
				own := multicluster.ClusterLocalName + "/" + app.Namespace
				allowed := append([]string{own}, slices.DeleteFunc(slices.Clone(reach), func(d string) bool { return d == own })...)
				errs = append(errs, field.Forbidden(path, fmt.Sprintf(
					"topology %s places the Application in namespace %s on cluster %s, which project %s may not deploy to (allowed: %s)",
					p.Name, env, pl.Cluster, tenancy.ProjectRef(m.Project), strings.Join(allowed, ", "))))
			}
		}
	}
	return errs
}

func sortedTypes(m map[string][]*field.Path) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

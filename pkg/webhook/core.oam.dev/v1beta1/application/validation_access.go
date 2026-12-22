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

	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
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

func pathsBy[L any](m map[string]L, paths func(L) []*field.Path) map[string][]*field.Path {
	out := make(map[string][]*field.Path, len(m))
	for k, v := range m {
		out[k] = paths(v)
	}
	return out
}

// ValidateAccess checks an Application as its project (KEP-2.36, KEP-2.37): the namespace is a project where the
// hub requires one and is not retired; under --access-mode, every definition it names is one the project may use;
// under --project-mode, every destination its topology resolves to is one of the project's destinations. Under
// --access-mode=audit the definition refusals are warnings.
func (h *ValidatingHandler) ValidateAccess(ctx context.Context, app *v1beta1.Application) (field.ErrorList, []string) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		return nil, nil
	}
	m, err := tenancy.Lookup(ctx, h.Client, app.Namespace)
	nsPath := field.NewPath("metadata", "namespace")
	if err != nil {
		return field.ErrorList{field.InternalError(nsPath, fmt.Errorf("reading the namespace's project: %w", err))}, nil
	}
	if m.Retired {
		return field.ErrorList{field.Forbidden(nsPath, fmt.Sprintf(
			"namespace %s is retired: its project was removed, and nothing is placed from it until a hub admin adopts or releases it", app.Namespace))}, nil
	}
	if !m.IsProject() {
		if tenancy.Mode == tenancy.ProjectModeRequired {
			return field.ErrorList{field.Forbidden(nsPath, fmt.Sprintf(
				"namespace %s belongs to no tenant, and this hub admits Applications only in project namespaces", app.Namespace))}, nil
		}
		return nil, nil
	}
	checker := access.Checker{Decider: access.Logged(access.Local{Reader: h.Client})}
	var errs field.ErrorList
	var warnings []string
	if access.AccessMode != access.ModeOff {
		refusals := h.definitionRefusals(ctx, app, m, checker)
		if access.AccessMode == access.ModeEnforce {
			errs = append(errs, refusals...)
		} else {
			for _, r := range refusals {
				warnings = append(warnings, "--access-mode=enforce would refuse "+r.Error())
			}
		}
	}
	// Addons install from the Platform's project to whichever clusters they are given.
	if tenancy.Mode != tenancy.ProjectModeOff && tenancy.ProjectTenant(m.Project) != tenancy.PlatformTenant() {
		errs = append(errs, h.destinationRefusals(ctx, app, m)...)
	}
	return errs, warnings
}

func (h *ValidatingHandler) definitionRefusals(ctx context.Context, app *v1beta1.Application, m tenancy.Membership, checker access.Checker) field.ErrorList {
	var errs field.ErrorList
	usage := collectDefinitionUsage(app)
	s := m.Subject()
	authorable := map[v1alpha1.LocalDefinitionKind]bool{}
	for _, k := range tenancy.LocalDefinitionKinds(m.Chain, m.Project) {
		authorable[k] = true
	}
	ctx = oamutil.SetNamespaceInCtx(ctx, app.Namespace)
	for _, kind := range definitionKinds {
		info := v1beta1.DefinitionTypeMap[kind.typ]
		for _, typ := range sortedTypes(kind.used(usage)) {
			paths := kind.used(usage)[typ]
			resolution, err := appfile.ResolveType(ctx, h.Client, typ, capTypeFromDefinitionType(kind.typ))
			if err != nil {
				continue // the content checks report a type that does not resolve
			}
			name := baseDefinitionName(resolution.Name)
			home, privileged, found, err := h.definitionHome(ctx, kind.typ, app.Namespace, name)
			if err != nil {
				for _, p := range paths {
					errs = append(errs, field.InternalError(p, err))
				}
				continue
			}
			if !found {
				continue // built-in policy and step types, and missing definitions, which the content checks report
			}
			var why string
			tenant, err := access.TenantOf(ctx, h.Client, home)
			if err != nil {
				for _, p := range paths {
					errs = append(errs, field.InternalError(p, err))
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
						errs = append(errs, field.InternalError(p, err))
					}
					continue
				}
				if msg != "" {
					why = fmt.Sprintf("project %s may not use %s %s/%s: %s (vela access why use %s/%s --project %s)",
						tenancy.ProjectRef(m.Project), info.Kind, home, name, msg, info.GVR.Resource, access.QualifiedName(home, name), tenancy.ProjectRef(m.Project))
				}
			}
			if why != "" {
				for _, p := range paths {
					errs = append(errs, field.Forbidden(p, why))
				}
			}
		}
	}
	return errs
}

// definitionHome finds where a definition resolves: the Application's namespace, each Tenant namespace above it,
// then vela-system; privileged is its access.oam.dev/privileged label.
func (h *ValidatingHandler) definitionHome(ctx context.Context, typ reflect.Type, namespace, name string) (home string, privileged, found bool, err error) {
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

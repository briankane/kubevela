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

package access

import (
	"context"
	"slices"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"

	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// The Tenant controller's labels on a project's namespace.
const (
	LabelTenant  = "tenant.oam.dev/name"
	LabelRetired = "tenant.oam.dev/retired"
)

// LabelPrivate keeps a Config or ConfigTemplate in a Tenant namespace, or in vela-system, to its own namespace,
// rather than shared with every project below.
const LabelPrivate = "access.oam.dev/private"

// The Configs in vela-system that are KubeVela's own settings: those it reads by name, and those of the templates its
// access rules are written with.
var (
	settingsConfigs   = []string{"access-roles", "identity-links", "tenancy", "cluster-access", "composition-settings"}
	settingsTemplates = []string{"access-roles", "identity-links", "tenancy", "cluster-access", "composition-settings", "namespace-access", "namespace-sharing", "cluster-scoped-access", "platform-namespace-access"}
)

// IsSettings reports whether the Config name in namespace, of template, is one of KubeVela's own settings. They name
// Tenants, people and namespaces to whoever reads them, so they are never shared with projects by default.
func IsSettings(namespace, name string, template *configv1alpha1.ConfigTemplateReference) bool {
	if namespace != oam.SystemDefinitionNamespace {
		return false
	}
	return slices.Contains(settingsConfigs, name) || template != nil && (template.Namespace == "" || template.Namespace == namespace) && IsSettingsTemplate(template.Name)
}

// IsSettingsTemplate reports whether template, in vela-system, is one KubeVela's own settings are made from.
func IsSettingsTemplate(template string) bool { return slices.Contains(settingsTemplates, template) }

// ProjectNamespaceIndex indexes Projects by the hub namespaces the Tenant controller claimed for them.
const ProjectNamespaceIndex = "status.namespace"

// ProjectNamespaceIndexValue is ProjectNamespaceIndex's value for a Project.
func ProjectNamespaceIndexValue(obj client.Object) []string {
	p, ok := obj.(*v1alpha1.Project)
	if !ok {
		return nil
	}
	out := HubNamespaces(p)
	for _, ns := range adopting(p) {
		out = append(out, adoptingPrefix+ns)
	}
	return out
}

// adoptingPrefix marks, in ProjectNamespaceIndex, a namespace a Project names and does not hold. No namespace's name
// has a slash.
const adoptingPrefix = "adopting/"

// adopting are the existing hub namespaces p names, which a hub admin alone may write, that it does not hold.
func adopting(p *v1alpha1.Project) []string {
	var held, out []string
	if p.Status.Phase == v1alpha1.NamespaceReady {
		held = HubNamespaces(p)
	}
	add := func(ns string) {
		if ns != "" && !slices.Contains(held, ns) {
			out = append(out, ns)
		}
	}
	add(p.Spec.Namespace)
	for _, e := range p.Spec.Environments {
		add(e.Namespace)
	}
	return out
}

// AdoptedBy is a Project naming the hub namespace ns that does not hold it, as <tenant>/<project>, or "". The caller
// has found no Project holding it (HolderOf).
func AdoptedBy(ctx context.Context, r client.Reader, ns string) (string, error) {
	var pl v1alpha1.ProjectList
	if err := r.List(ctx, &pl, client.MatchingFields{ProjectNamespaceIndex: adoptingPrefix + ns}); err != nil {
		// As in HolderOf.
		if err := r.List(ctx, &pl); err != nil {
			if meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
				return "", nil
			}
			return "", err
		}
	}
	by := ""
	for i := range pl.Items {
		if ref := ProjectRef(&pl.Items[i]); slices.Contains(adopting(&pl.Items[i]), ns) && (by == "" || ref < by) {
			by = ref
		}
	}
	return by, nil
}

// HubNamespaces are the hub namespaces the Tenant controller claimed for p, where its Applications may be written: its
// own, and those of the environments that adopted one.
func HubNamespaces(p *v1alpha1.Project) []string {
	var out []string
	if p.Status.Namespace != "" {
		out = append(out, p.Status.Namespace)
	}
	for _, e := range p.Spec.Environments {
		if e.Namespace != "" && environmentHolds(p, e.Name, e.Namespace) {
			out = append(out, e.Namespace)
		}
	}
	return out
}

func environmentHolds(p *v1alpha1.Project, name, ns string) bool {
	return slices.ContainsFunc(p.Status.Environments, func(s v1alpha1.EnvironmentStatus) bool {
		return s.Name == name && s.Namespace == ns && s.Phase == v1alpha1.NamespaceReady
	})
}

// HubEnvironment is p's environment that adopted the hub namespace ns, or "": ns is then the project's own, or not
// its at all.
func HubEnvironment(p *v1alpha1.Project, ns string) string {
	for _, e := range p.Spec.Environments {
		if ns != p.Status.Namespace && e.Namespace == ns && environmentHolds(p, e.Name, ns) {
			return e.Name
		}
	}
	return ""
}

// HolderOf is the Project holding the hub namespace ns, or nil: the oldest Project the Tenant controller has
// claimed it for (status.namespace, or an environment's on status.environments, phase Ready). Status is the controller's alone, so naming a namespace in a
// Project, or labelling the namespace, claims nothing.
func HolderOf(ctx context.Context, r client.Reader, ns string) (*v1alpha1.Project, error) {
	var pl v1alpha1.ProjectList
	if err := r.List(ctx, &pl, client.MatchingFields{ProjectNamespaceIndex: ns}); err != nil {
		// A reader without the index (an uncached client, a fake) lists them all.
		if err := r.List(ctx, &pl); err != nil {
			// A hub that does not serve Projects has none.
			if meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
				return nil, nil
			}
			return nil, err
		}
	}
	var holder *v1alpha1.Project
	for i := range pl.Items {
		p := &pl.Items[i]
		if p.Status.Phase != v1alpha1.NamespaceReady || !slices.Contains(HubNamespaces(p), ns) {
			continue
		}
		if holder == nil || p.CreationTimestamp.Before(&holder.CreationTimestamp) ||
			(p.CreationTimestamp.Equal(&holder.CreationTimestamp) && ProjectRef(p) < ProjectRef(holder)) {
			holder = p
		}
	}
	return holder, nil
}

// maxChain bounds the walk up a Tenant chain, past the deepest chain admission allows.
const maxChain = 8

// TenantLevel is one Tenant of a chain and the namespace holding its shared objects.
type TenantLevel struct {
	Tenant, Namespace string
}

// SharedNamespace is where t's shared Configs, Secrets and definitions live: the namespace its controller claimed
// for it, else its own. The spec alone claims nothing.
func SharedNamespace(t *v1alpha1.Tenant) string {
	if t.Status.Namespace != "" {
		return t.Status.Namespace
	}
	return TenantNamespace(t.Name)
}

// TenantOf is the Tenant whose shared objects or Projects ns holds, or "".
func TenantOf(ctx context.Context, r client.Reader, ns string) (string, error) {
	if t, ok := TenantOfNamespace(ns); ok {
		return t, nil
	}
	var tl v1alpha1.TenantList
	if err := r.List(ctx, &tl); err != nil {
		// A hub that does not serve Tenants has none.
		if meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
			return "", nil
		}
		return "", err
	}
	for i := range tl.Items {
		if tl.Items[i].Status.Namespace == ns {
			return tl.Items[i].Name, nil
		}
	}
	return "", nil
}

// TenantsAbove are the Tenants above ns, nearest first: for a project's namespace its Tenant and each ancestor,
// that Tenant included where the two share the namespace; for a Tenant's its ancestors. The Platform is never
// among them: everything already falls back to vela-system. A namespace in no Tenant, or retired, has none.
func TenantsAbove(ctx context.Context, r client.Reader, ns string) ([]TenantLevel, error) {
	if ns == oam.SystemDefinitionNamespace {
		return nil, nil
	}
	parentOf := func(name string) (string, error) {
		var t v1alpha1.Tenant
		if err := r.Get(ctx, client.ObjectKey{Name: name}, &t); err != nil {
			return "", client.IgnoreNotFound(err)
		}
		return t.Spec.Parent, nil
	}
	tenant, isTenantNS := TenantOfNamespace(ns)
	if isTenantNS {
		up, err := parentOf(tenant)
		if err != nil {
			return nil, err
		}
		tenant = up
	} else {
		// A namespace that does not exist is no project's, so the Project list is left out.
		if err := r.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{}); err != nil {
			return nil, client.IgnoreNotFound(err)
		}
		p, err := HolderOf(ctx, r, ns)
		if err != nil {
			return nil, err
		}
		if p != nil {
			tenant = ProjectTenant(p)
		} else {
			owner, err := TenantOf(ctx, r, ns)
			if err != nil || owner == "" {
				return nil, err
			}
			if tenant, err = parentOf(owner); err != nil {
				return nil, err
			}
		}
	}
	var out []TenantLevel
	for i := 0; tenant != "" && tenant != oam.SystemDefinitionNamespace && i < maxChain; i++ {
		var t v1alpha1.Tenant
		if err := r.Get(ctx, client.ObjectKey{Name: tenant}, &t); err != nil {
			return append(out, TenantLevel{tenant, TenantNamespace(tenant)}), client.IgnoreNotFound(err)
		}
		out = append(out, TenantLevel{tenant, SharedNamespace(&t)})
		tenant = t.Spec.Parent
	}
	return out, nil
}

// TenantNamespacesAbove are the namespaces of TenantsAbove.
func TenantNamespacesAbove(ctx context.Context, r client.Reader, ns string) ([]string, error) {
	levels, err := TenantsAbove(ctx, r, ns)
	var out []string
	for _, l := range levels {
		out = append(out, l.Namespace)
	}
	return out, err
}

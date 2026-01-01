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

package tenancy

import (
	"context"
	"fmt"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

// ProjectMode is --project-mode.
type ProjectMode string

// The --project-mode values (KEP-2.36, Opting in).
const (
	ProjectModeOff                 ProjectMode = "off"
	ProjectModeEnforceWhereDefined ProjectMode = "enforce-where-defined"
	ProjectModeRequired            ProjectMode = "required"
)

// Mode is the hub's --project-mode.
var Mode = ProjectModeOff

// String implements pflag.Value.
func (m *ProjectMode) String() string { return string(*m) }

// Set implements pflag.Value, refusing anything but the three modes.
func (m *ProjectMode) Set(v string) error {
	switch ProjectMode(v) {
	case ProjectModeOff, ProjectModeEnforceWhereDefined, ProjectModeRequired:
		*m = ProjectMode(v)
		return nil
	}
	return fmt.Errorf("--project-mode is off, enforce-where-defined or required, not %q", v)
}

// Type implements pflag.Value.
func (m *ProjectMode) Type() string { return "mode" }

// SpokeMode is --spoke-enforcement.
type SpokeMode string

// The --spoke-enforcement values (KEP-2.37, Acting as the project).
const (
	SpokeEnforce SpokeMode = "enforce"
	SpokeHubOnly SpokeMode = "hub-only"
)

// SpokeEnforcement is the hub's --spoke-enforcement.
var SpokeEnforcement = SpokeEnforce

// String implements pflag.Value.
func (m *SpokeMode) String() string { return string(*m) }

// Set implements pflag.Value.
func (m *SpokeMode) Set(v string) error {
	switch SpokeMode(v) {
	case SpokeEnforce, SpokeHubOnly:
		*m = SpokeMode(v)
		return nil
	}
	return fmt.Errorf("--spoke-enforcement is enforce or hub-only, not %q", v)
}

// Type implements pflag.Value.
func (m *SpokeMode) Type() string { return "mode" }

// Membership is what a namespace is to the tenancy model.
type Membership struct {
	// Project is set when the namespace is a live project's.
	Project *v1alpha1.Project
	// Chain is the project's tenant and its ancestors, root first.
	Chain []*v1alpha1.Tenant
	// Retired is set for a namespace whose project was removed under Retain.
	Retired bool
	// Unheld is set for a namespace labelled a project's that no Project holds: one still being set up, or one whose
	// Project is not Ready. Applications are written in the namespaces a project holds alone.
	Unheld bool
	// Adopting is the Project, as <tenant>/<project>, naming a namespace no Project holds yet.
	Adopting string
}

// IsProject reports whether the namespace is a live project's.
func (m Membership) IsProject() bool { return m.Project != nil }

// Reach are the destinations an Application written in the project's hub namespace ns may use: the project's, or in one
// an environment adopted, that environment's alone, so that joining environments in a project widens none of them.
func (m Membership) Reach(ns string) []string {
	name := access.HubEnvironment(m.Project, ns)
	if name == "" {
		return m.Project.Status.Destinations
	}
	var out []string
	for _, e := range m.Project.Spec.Environments {
		if e.Name != name {
			continue
		}
		for _, d := range m.Project.Status.Destinations {
			cluster, env, _ := strings.Cut(d, "/")
			if len(e.AllowedDestinations) == 0 && env == ns || slices.ContainsFunc(e.AllowedDestinations, func(a v1alpha1.DestinationSelector) bool {
				return slices.Contains(a.Envs, env) && (a.ClusterSelector != nil || slices.Contains(a.Clusters, cluster))
			}) {
				out = append(out, d)
			}
		}
	}
	return out
}

// Subject is the identity the project acts and is checked as.
func (m Membership) Subject() access.Subject {
	// Under a limit it holds no group: a group would carry what the limit leaves out.
	if Limited(m.Chain) {
		return access.ProjectSubject(ProjectNamespace(m.Project), nil)
	}
	var names []string
	for _, t := range m.Chain {
		names = append(names, t.Name)
	}
	return access.ProjectSubject(ProjectNamespace(m.Project), names).WithDefault()
}

// Info is the render context for the namespace.
func (m Membership) Info() tenancyctx.Info {
	var info tenancyctx.Info
	if m.Project == nil || len(m.Chain) == 0 {
		return info
	}
	info.Tenant.Name = m.Chain[len(m.Chain)-1].Name
	info.Tenant.Attributes = map[string]string{}
	for _, t := range m.Chain {
		info.Tenant.Path = append(info.Tenant.Path, t.Name)
		for k, v := range t.Spec.Attributes {
			if _, set := info.Tenant.Attributes[k]; !set {
				info.Tenant.Attributes[k] = v
			}
		}
	}
	info.Project.Name = m.Project.Name
	info.Project.Attributes = m.Project.Spec.Attributes
	info.Project.Environments = map[string]tenancyctx.Environment{}
	for _, e := range m.Project.Status.Environments {
		if e.Phase != v1alpha1.NamespaceReady {
			continue
		}
		at := tenancyctx.Environment{Namespace: e.Namespace, Clusters: []string{}}
		for i, d := range e.Destinations {
			cluster, ns, _ := strings.Cut(d, "/")
			// An adopted environment runs in the namespace its destinations name, not its hub one.
			if i == 0 {
				at.Namespace = ns
			}
			at.Clusters = append(at.Clusters, cluster)
		}
		info.Project.Environments[e.Name] = at
	}
	return info
}

// Lookup finds what a namespace is: a project when a Project holds it (access.HolderOf), retired when the
// controller's label says so or, for an adopted namespace, its Tenant's status does. Mid-move the older Project,
// in the old Tenant, holds it until it goes.
func Lookup(ctx context.Context, c client.Reader, namespace string) (Membership, error) {
	var m Membership
	var ns corev1.Namespace
	if err := c.Get(ctx, client.ObjectKey{Name: namespace}, &ns); err != nil {
		return m, client.IgnoreNotFound(err)
	}
	if ns.Labels[LabelRetired] == "true" {
		m.Retired = true
		return m, nil
	}
	p, err := access.HolderOf(ctx, c, namespace)
	if err != nil {
		return m, err
	}
	var tl v1alpha1.TenantList
	if err := c.List(ctx, &tl); err != nil {
		// A hub that does not serve Tenants has no projects.
		if meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
			return m, nil
		}
		return m, err
	}
	tenants := map[string]*v1alpha1.Tenant{}
	for i := range tl.Items {
		tenants[tl.Items[i].Name] = &tl.Items[i]
		if p == nil && slices.Contains(tl.Items[i].Status.Retired, namespace) {
			m.Retired = true
		}
	}
	if p == nil {
		m.Unheld = !m.Retired && ns.Labels[LabelProject] != ""
		if !m.Retired && !m.Unheld {
			m.Adopting, err = access.AdoptedBy(ctx, c, namespace)
		}
		return m, err
	}
	m.Project = p
	m.Chain = roles.Chain(ProjectTenant(p), tenants)
	return m, nil
}

// RuleAnnotations gives, for a namespace a Project holds, the annotations access rules selecting Tenants and
// projects match (accessrules.Store.Tenancy), read on the hub from the Project and its Tenants.
func RuleAnnotations(c client.Reader) func(ctx context.Context, namespace string) map[string]string {
	return func(ctx context.Context, namespace string) map[string]string {
		ctx = multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
		p, err := access.HolderOf(ctx, c, namespace)
		if err != nil {
			klog.ErrorS(err, "reading the namespace's project for access rules", "namespace", namespace)
			return nil
		}
		if p == nil {
			tenant, err := access.TenantOf(ctx, c, namespace)
			if err != nil {
				klog.ErrorS(err, "reading the namespace's Tenant for access rules", "namespace", namespace)
			}
			if tenant == "" {
				return nil
			}
			return map[string]string{accessrules.AnnotationTenantNamespace: tenant}
		}
		var tl v1alpha1.TenantList
		if err := c.List(ctx, &tl); err != nil {
			klog.ErrorS(err, "reading Tenants for access rules", "namespace", namespace)
			return nil
		}
		tenants := map[string]*v1alpha1.Tenant{}
		for i := range tl.Items {
			tenants[tl.Items[i].Name] = &tl.Items[i]
		}
		return NamespaceAnnotations(p, tenants)
	}
}

// LookupOnHub is Lookup as the controller on the hub, where the tenancy model lives, whatever cluster and user ctx
// names for the write it is asked for.
func LookupOnHub(ctx context.Context, c client.Reader, namespace string) (Membership, error) {
	return Lookup(multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName), c, namespace)
}

// UnreadProject is who an Application acts as while its namespace's project cannot be read: a user nothing is bound
// to, so what it writes is refused and tried again.
const UnreadProject = "vela:project-not-read"

// ProjectIdentity returns the identity an Application in a namespace acts as: the project's ServiceAccount and
// its tenant groups, or false outside a live project. The Platform's own project is KubeVela itself: addons install
// cluster-scoped objects from it to any cluster, and only those near cluster-admin write there.
func ProjectIdentity(c client.Reader) func(ctx context.Context, namespace string) (user.Info, bool) {
	return func(ctx context.Context, namespace string) (user.Info, bool) {
		m, err := LookupOnHub(ctx, c, namespace)
		if err != nil {
			klog.ErrorS(err, "reading the namespace's project; its Applications write nothing until it can be read", "namespace", namespace)
			return &user.DefaultInfo{Name: UnreadProject}, true
		}
		if !m.IsProject() || ProjectTenant(m.Project) == PlatformTenant() {
			return nil, false
		}
		s := m.Subject()
		return &user.DefaultInfo{Name: s.User, Groups: s.Groups}, true
	}
}

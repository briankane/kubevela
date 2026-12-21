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

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"

	"sigs.k8s.io/controller-runtime/pkg/client"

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

// ProjectNamespaceIndex indexes Projects by the hub namespace the Tenant controller claimed for them.
const ProjectNamespaceIndex = "status.namespace"

// ProjectNamespaceIndexValue is ProjectNamespaceIndex's value for a Project.
func ProjectNamespaceIndexValue(obj client.Object) []string {
	if p, ok := obj.(*v1alpha1.Project); ok && p.Status.Namespace != "" {
		return []string{p.Status.Namespace}
	}
	return nil
}

// HolderOf is the Project holding the hub namespace ns, or nil: the oldest Project the Tenant controller has
// claimed it for (status.namespace, phase Ready). Status is the controller's alone, so naming a namespace in a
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
		if p.Status.Namespace != ns || p.Status.Phase != v1alpha1.NamespaceReady {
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

// TenantNamespacesAbove are the Tenant namespaces above ns, nearest first: for a project's namespace its Tenant's
// and each ancestor's, for a Tenant namespace its ancestors'. The Platform's, vela-system, is never among them:
// everything already falls back to it. A namespace in no Tenant, or retired, has none.
func TenantNamespacesAbove(ctx context.Context, r client.Reader, ns string) ([]string, error) {
	if ns == oam.SystemDefinitionNamespace {
		return nil, nil
	}
	tenant, isTenantNS := TenantOfNamespace(ns)
	if isTenantNS {
		var t v1alpha1.Tenant
		if err := r.Get(ctx, client.ObjectKey{Name: tenant}, &t); err != nil {
			return nil, client.IgnoreNotFound(err)
		}
		tenant = t.Spec.Parent
	} else {
		// A namespace that does not exist is no project's, so the Project list is left out.
		if err := r.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{}); err != nil {
			return nil, client.IgnoreNotFound(err)
		}
		p, err := HolderOf(ctx, r, ns)
		if err != nil || p == nil {
			return nil, err
		}
		tenant = ProjectTenant(p)
	}
	var out []string
	for i := 0; tenant != "" && tenant != oam.SystemDefinitionNamespace && i < maxChain; i++ {
		out = append(out, TenantNamespace(tenant))
		var t v1alpha1.Tenant
		if err := r.Get(ctx, client.ObjectKey{Name: tenant}, &t); err != nil {
			return out, client.IgnoreNotFound(err)
		}
		tenant = t.Spec.Parent
	}
	return out, nil
}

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
		var n corev1.Namespace
		if err := r.Get(ctx, client.ObjectKey{Name: ns}, &n); err != nil {
			return nil, client.IgnoreNotFound(err)
		}
		if n.Labels[LabelRetired] == "true" {
			return nil, nil
		}
		tenant = n.Labels[LabelTenant]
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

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

package operation

import (
	"context"
	"slices"

	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// DefinitionKind is what a Tenant's and a Project's localDefinitions call an OperationTemplate.
const DefinitionKind v1alpha1.LocalDefinitionKind = "operation"

// TakenAway is why tmpl, a project's own, is not to run: the project may no longer author templates (KEP-2.36, Local
// definitions). It is "" for any other, one in a namespace the project shares with a Tenant included, which is the
// Tenant's. The templates it dispatches need no asking: they are beside it, or in vela-system.
func TakenAway(ctx context.Context, c client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode == access.ModeOff || tmpl.Namespace == oam.SystemDefinitionNamespace {
		return "", nil
	}
	if tenant, err := access.TenantOf(ctx, c, tmpl.Namespace); err != nil || tenant != "" {
		return "", err
	}
	m, err := tenancy.Lookup(ctx, c, tmpl.Namespace)
	if err != nil || !m.IsProject() || slices.Contains(tenancy.LocalDefinitionKinds(m.Chain, m.Project), DefinitionKind) {
		return "", err
	}
	return tenancy.NotAuthorable(m.Project, DefinitionKind, tmpl.Name), nil
}

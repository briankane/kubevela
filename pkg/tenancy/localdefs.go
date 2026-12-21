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

	admissionv1 "k8s.io/api/admission/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
)

// LocalDefinitionRefusal says why a definition written in a project namespace is refused, or "" when it is not:
// its kind must be one the project may author (KEP-2.36, Local definitions), whoever writes it.
func LocalDefinitionRefusal(ctx context.Context, c client.Reader, req admission.Request, kind v1alpha1.LocalDefinitionKind) string {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || req.Namespace == "" {
		return ""
	}
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return ""
	}
	m, err := Lookup(ctx, c, req.Namespace)
	if err != nil {
		return fmt.Sprintf("cannot read the project of namespace %s: %v", req.Namespace, err)
	}
	if !m.IsProject() {
		return ""
	}
	allowed := LocalDefinitionKinds(m.Chain, m.Project)
	for _, k := range allowed {
		if k == kind {
			return ""
		}
	}
	return fmt.Sprintf("project %s may not author %s definitions; it may author %v, set by its Tenant and Project's localDefinitions",
		ProjectRef(m.Project), kind, allowed)
}

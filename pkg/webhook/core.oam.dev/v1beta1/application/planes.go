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

	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/policy"
)

// planesMissing refuses app where it names a cluster, or is for the hub, that lacks a plane its definitions need. An
// Application with a workflow or an override of its own decides later what goes where, and its deploy answers for that.
func (h *ValidatingHandler) planesMissing(ctx context.Context, app *v1beta1.Application, af *appfile.Appfile) error {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableClusterInfrastructure) || (app.Spec.Workflow != nil && (len(app.Spec.Workflow.Steps) > 0 || app.Spec.Workflow.Ref != "")) {
		return nil
	}
	for _, p := range app.Spec.Policies {
		if p.Type == v1alpha1.OverridePolicyType {
			return nil
		}
	}
	var needs []planeneeds.Need
	for _, c := range af.ParsedComponents {
		needs = append(needs, c.PlaneNeeds()...)
	}
	if len(needs) == 0 {
		return nil
	}
	return policy.NamedWithoutPlanes(ctx, h.Client, app.Namespace, app.Spec.Policies, needs)
}

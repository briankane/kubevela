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

package multicluster

import (
	"context"
	"slices"

	"github.com/pkg/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	"github.com/oam-dev/kubevela/pkg/utils"
	"github.com/oam-dev/kubevela/pkg/workflow/step"
)

// DeployedComponent is comp of af as the override policies of the last deploy step to put it in namespace of cluster have
// it. ran is how the Application's workflow stands: a step it skipped deployed nothing. A comp that no deploy step puts in
// that namespace may choose one of its own, so the last to put it in the cluster counts, and comp is as it is without one.
func DeployedComponent(ctx context.Context, cli client.Client, af *appfile.Appfile, ran *common.WorkflowStatus, comp common.ApplicationComponent, cluster, namespace string) (common.ApplicationComponent, error) {
	var steps [][]v1beta1.AppPolicy
	overridden := false
	for _, s := range deploySteps(af.WorkflowSteps, ran) {
		spec := &step.DeployWorkflowStepSpec{}
		if s.Properties != nil {
			if err := utils.StrictUnmarshal(s.Properties.Raw, spec); err != nil {
				return comp, errors.Wrapf(err, "read the policies of workflow step %s", s.Name)
			}
		}
		policies, err := selectPolicies(af.Policies, spec.Policies)
		if err != nil {
			return comp, errors.Wrapf(err, "workflow step %s", s.Name)
		}
		overridden = overridden || slices.ContainsFunc(policies, func(p v1beta1.AppPolicy) bool { return p.Type == v1alpha1.OverridePolicyType })
		steps = append(steps, policies)
	}
	if !overridden {
		return comp, nil
	}

	var there, inCluster *common.ApplicationComponent
	for _, policies := range steps {
		placements, err := pkgpolicy.GetPlacementsFromTopologyPolicies(ctx, cli, af.Namespace, policies, resourcekeeper.AllowCrossNamespaceResource)
		if err != nil {
			return comp, err
		}
		namespaces := pkgpolicy.PlacementNamespaces(placements, af.Namespace)[cluster]
		if len(namespaces) == 0 {
			continue
		}
		patched, err := overrideConfiguration(policies, []common.ApplicationComponent{comp})
		if err != nil {
			return comp, err
		}
		i := slices.IndexFunc(patched, func(c common.ApplicationComponent) bool { return c.Name == comp.Name })
		if i < 0 {
			continue
		}
		inCluster = &patched[i]
		if slices.Contains(namespaces, namespace) {
			there = inCluster
		}
	}
	switch {
	case there != nil:
		return *there, nil
	case inCluster != nil:
		return *inCluster, nil
	}
	return comp, nil
}

// deploySteps are the deploy steps among steps, those of a step group included, that ran did not skip.
func deploySteps(steps []wfTypesv1alpha1.WorkflowStep, ran *common.WorkflowStatus) []wfTypesv1alpha1.WorkflowStepBase {
	skipped := map[string]bool{}
	if ran != nil {
		for _, s := range ran.Steps {
			skipped[s.Name] = s.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped
			for _, sub := range s.SubStepsStatus {
				skipped[sub.Name] = sub.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped
			}
		}
	}
	var out []wfTypesv1alpha1.WorkflowStepBase
	for _, s := range steps {
		if skipped[s.Name] {
			continue
		}
		for _, b := range append([]wfTypesv1alpha1.WorkflowStepBase{s.WorkflowStepBase}, s.SubSteps...) {
			if b.Type == step.DeployWorkflowStep && !skipped[b.Name] {
				out = append(out, b)
			}
		}
	}
	return out
}

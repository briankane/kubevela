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

// Package clusterplane works out where a ClusterPlane goes and the steps that set it up there.
package clusterplane

import (
	"encoding/json"
	"fmt"
	"slices"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

const (
	// PlacementPolicy is the topology policy that puts a plane on its cluster.
	PlacementPolicy = "cluster"
	removalPolicy   = "removal-order"

	stepDeploy         = "deploy"
	stepApplyComponent = "apply-component"
)

// PlacementProblem says what of a plane as written would have it go anywhere but where its blueprint is used.
func PlacementProblem(spec v1beta1.ClusterPlaneSpec) error {
	seen := map[string]bool{PlacementPolicy: true, removalPolicy: true}
	for i, p := range spec.Policies {
		switch {
		case p.Type == v1alpha1.TopologyPolicyType || p.Type == v1alpha1.EnvBindingPolicyType || p.Type == v1alpha1.ReplicationPolicyType:
			return fmt.Errorf("policy %s: a plane goes to the cluster its blueprint is used on, so it can't have a %s policy", p.Name, p.Type)
		case p.Name == "":
			return fmt.Errorf("policy %d has no name", i)
		case seen[p.Name]:
			return fmt.Errorf("policy %s is declared twice, or has a name KubeVela uses", p.Name)
		}
		seen[p.Name] = true
	}
	if spec.Workflow == nil {
		return nil
	}
	if spec.Workflow.Ref != "" {
		return fmt.Errorf("workflow: write the steps in the plane, since what a ref names can change after the plane is published")
	}
	if len(spec.Workflow.Steps) == 0 {
		return fmt.Errorf("workflow: it has no steps")
	}
	_, err := placedSteps(spec, PlacementPolicy)
	return err
}

// Place is a plane's Application on cluster: its policies with where it goes, and the steps that set it up there. What names
// no namespace goes to namespace.
func Place(plane v1beta1.ApplicationSpec, namespace, cluster string) (v1beta1.ApplicationSpec, error) {
	spec := *plane.DeepCopy()
	where, err := json.Marshal(map[string]any{"clusters": []string{cluster}, "namespace": namespace})
	if err != nil {
		return spec, err
	}
	if !slices.ContainsFunc(spec.Policies, func(p v1beta1.AppPolicy) bool { return p.Type == v1alpha1.GarbageCollectPolicyType }) {
		spec.Policies = append(spec.Policies, v1beta1.AppPolicy{Name: removalPolicy, Type: v1alpha1.GarbageCollectPolicyType,
			Properties: &runtime.RawExtension{Raw: []byte(`{"order":"dependency"}`)}})
	}
	spec.Policies = append(spec.Policies, v1beta1.AppPolicy{Name: PlacementPolicy, Type: v1alpha1.TopologyPolicyType, Properties: &runtime.RawExtension{Raw: where}})
	workflow := &v1beta1.Workflow{}
	if spec.Workflow != nil {
		workflow = spec.Workflow
	}
	if workflow.Steps, err = placedSteps(v1beta1.ClusterPlaneSpec{Namespace: namespace, Components: spec.Components, Policies: plane.Policies, Workflow: spec.Workflow}, cluster); err != nil {
		return spec, err
	}
	if spec.Workflow == nil {
		workflow.Mode = &wfTypesv1alpha1.WorkflowExecuteMode{Steps: workflowv1alpha1.WorkflowModeDAG}
	}
	spec.Workflow = workflow
	return spec, nil
}

// Steps are the steps that set spec up, whether it has a workflow or not, as they are on no cluster in particular.
func Steps(spec v1beta1.ClusterPlaneSpec) []wfTypesv1alpha1.WorkflowStep {
	steps, _ := steps(spec)
	return steps
}

// steps are the plane's own. One with none has a step for each component, or one for them all where an override, which only a
// deploy step heeds, is to be made.
func steps(spec v1beta1.ClusterPlaneSpec) ([]wfTypesv1alpha1.WorkflowStep, error) {
	if spec.Workflow != nil {
		return spec.Workflow.DeepCopy().Steps, nil
	}
	var overrides []string
	for _, p := range spec.Policies {
		if p.Type == v1alpha1.OverridePolicyType {
			overrides = append(overrides, p.Name)
		}
	}
	step := func(name, kind string, props map[string]any) (wfTypesv1alpha1.WorkflowStep, error) {
		raw, err := json.Marshal(props)
		return wfTypesv1alpha1.WorkflowStep{WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: name, Type: kind, Properties: &runtime.RawExtension{Raw: raw}}}, err
	}
	if len(overrides) > 0 {
		deploy, err := step("deploy", stepDeploy, map[string]any{"policies": overrides})
		return []wfTypesv1alpha1.WorkflowStep{deploy}, err
	}
	var out []wfTypesv1alpha1.WorkflowStep
	for _, c := range spec.Components {
		apply, err := step(c.Name, stepApplyComponent, map[string]any{"component": c.Name})
		if err != nil {
			return nil, err
		}
		out = append(out, apply)
	}
	return out, nil
}

// placedSteps are the plane's steps, with those that apply its components doing so on cluster.
func placedSteps(spec v1beta1.ClusterPlaneSpec, cluster string) ([]wfTypesv1alpha1.WorkflowStep, error) {
	all, err := steps(spec)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if err := placeStep(&all[i].WorkflowStepBase, spec, cluster); err != nil {
			return nil, err
		}
		for j := range all[i].SubSteps {
			if err := placeStep(&all[i].SubSteps[j], spec, cluster); err != nil {
				return nil, err
			}
		}
	}
	return all, nil
}

// unset is whether a property is left out, or written empty as a form does.
func unset(v any) bool { return v == nil || v == "" }

func placeStep(s *wfTypesv1alpha1.WorkflowStepBase, spec v1beta1.ClusterPlaneSpec, cluster string) error {
	if s.Type != stepDeploy && s.Type != stepApplyComponent {
		return nil
	}
	props := map[string]any{}
	if s.Properties != nil && len(s.Properties.Raw) > 0 {
		if err := json.Unmarshal(s.Properties.Raw, &props); err != nil {
			return fmt.Errorf("step %s: %w", s.Name, err)
		}
	}
	if s.Type == stepDeploy {
		policies, _ := props["policies"].([]any)
		props["policies"] = append(policies, PlacementPolicy)
	} else {
		if !unset(props["cluster"]) {
			return fmt.Errorf("step %s: it can't name a cluster, since a plane goes to the one its blueprint is used on", s.Name)
		}
		props["cluster"] = cluster
		if unset(props["namespace"]) {
			props["namespace"] = spec.Namespace
		}
	}
	raw, err := json.Marshal(props)
	if err != nil {
		return fmt.Errorf("step %s: %w", s.Name, err)
	}
	s.Properties = &runtime.RawExtension{Raw: raw}
	return nil
}

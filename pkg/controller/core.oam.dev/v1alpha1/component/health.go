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

package component

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/util/jsonpath"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/componenthealth"
	"github.com/oam-dev/kubevela/pkg/cue/definition/health"
)

const outputsPrefix = "outputs."

// reportHealth evaluates spec.health and spec.statusPaths against the live resources and
// records the results on comp.Status.
func (r *Reconciler) reportHealth(ctx context.Context, comp *v1alpha1.Component) {
	spec, err := healthSpec(comp)
	if err == nil {
		comp.Status.Health, err = componenthealth.Evaluate(ctx, r.Client, spec)
	}
	switch {
	case err != nil:
		comp.Status.Health = nil
		setCondition(comp, ConditionHealthy, metav1.ConditionUnknown, "EvaluationFailed", err.Error())
	case comp.Status.Health.Healthy:
		setCondition(comp, ConditionHealthy, metav1.ConditionTrue, ConditionHealthy, comp.Status.Health.Message)
	default:
		setCondition(comp, ConditionHealthy, metav1.ConditionFalse, "Unhealthy", comp.Status.Health.Message)
	}
	comp.Status.Outputs = r.statusOutputs(ctx, comp)
}

// healthSpec maps spec.health onto the resources it reads: the workload's are those with no
// trait, a trait's are those it rendered, and each is found by its role.
func healthSpec(comp *v1alpha1.Component) (componenthealth.Spec, error) {
	h := comp.Spec.Health
	spec := componenthealth.Spec{Context: h.Context}
	if h.Workload != nil {
		subject, err := healthSubject(*h.Workload, comp.Spec.Resources, "")
		if err != nil {
			return spec, fmt.Errorf("workload: %w", err)
		}
		spec.Workload = &subject
	}
	for _, t := range h.Traits {
		subject, err := healthSubject(t.ComponentHealthSubject, comp.Spec.Resources, t.Type)
		if err != nil {
			return spec, fmt.Errorf("trait %s: %w", t.Type, err)
		}
		spec.Traits = append(spec.Traits, componenthealth.Trait{Type: t.Type, Subject: subject})
	}
	return spec, nil
}

func healthSubject(s v1alpha1.ComponentHealthSubject, resources []v1alpha1.ComponentResource, trait string) (componenthealth.Subject, error) {
	request := health.StatusRequest{Health: s.HealthPolicy, Custom: s.CustomStatus, Details: s.Details}
	for _, a := range s.Ancestors {
		request.Ancestors = append(request.Ancestors, health.Snippets{Health: a.HealthPolicy, Custom: a.CustomStatus, Details: a.Details})
	}
	if s.Parameter != nil && len(s.Parameter.Raw) > 0 {
		if err := json.Unmarshal(s.Parameter.Raw, &request.Parameter); err != nil {
			return componenthealth.Subject{}, fmt.Errorf("parameter: %w", err)
		}
	}
	subject := componenthealth.Subject{Status: request}
	for _, res := range resources {
		if res.Trait != trait {
			continue
		}
		ref := componenthealth.ResourceRef{APIVersion: res.APIVersion, Kind: res.Kind, Namespace: res.Namespace, Name: res.Name}
		switch {
		case res.Role == "output" && trait == "":
			subject.Output = &ref
		case strings.HasPrefix(res.Role, outputsPrefix):
			if subject.Outputs == nil {
				subject.Outputs = map[string]componenthealth.ResourceRef{}
			}
			subject.Outputs[strings.TrimPrefix(res.Role, outputsPrefix)] = ref
		}
	}
	return subject, nil
}

// statusOutputs reads each spec.statusPaths field from its live resource. A field that is
// absent, or a resource that cannot be read, is left out.
func (r *Reconciler) statusOutputs(ctx context.Context, comp *v1alpha1.Component) map[string]runtime.RawExtension {
	values := map[string]map[string]interface{}{}
	live := map[string]*unstructured.Unstructured{}
	for _, p := range comp.Spec.StatusPaths {
		res, ok := resourceForOutput(comp.Spec.Resources, p.Output)
		if !ok {
			continue
		}
		obj, ok := live[p.Output]
		if !ok {
			obj = &unstructured.Unstructured{}
			obj.SetGroupVersionKind(schema.FromAPIVersionAndKind(res.APIVersion, res.Kind))
			if err := r.Get(ctx, client.ObjectKey{Namespace: res.Namespace, Name: res.Name}, obj); err != nil {
				obj = nil
			}
			live[p.Output] = obj
		}
		if obj == nil {
			continue
		}
		if v, found := lookup(obj.Object, p.Path); found {
			if values[p.Output] == nil {
				values[p.Output] = map[string]interface{}{}
			}
			values[p.Output][p.Name] = v
		}
	}
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]runtime.RawExtension, len(values))
	for output, fields := range values {
		raw, err := json.Marshal(fields)
		if err != nil {
			continue
		}
		out[output] = runtime.RawExtension{Raw: raw}
	}
	return out
}

// resourceForOutput finds the resource an output name refers to, preferring the workload's
// over a trait's of the same name.
func resourceForOutput(resources []v1alpha1.ComponentResource, output string) (v1alpha1.ComponentResource, bool) {
	role := outputsPrefix + output
	if output == "output" {
		role = "output"
	}
	var fallback *v1alpha1.ComponentResource
	for i, res := range resources {
		if res.Role != role {
			continue
		}
		if res.Trait == "" {
			return res, true
		}
		if fallback == nil {
			fallback = &resources[i]
		}
	}
	if fallback != nil {
		return *fallback, true
	}
	return v1alpha1.ComponentResource{}, false
}

func lookup(obj map[string]interface{}, path string) (interface{}, bool) {
	jp := jsonpath.New("statusPath").AllowMissingKeys(true)
	if err := jp.Parse("{" + path + "}"); err != nil {
		return nil, false
	}
	results, err := jp.FindResults(obj)
	if err != nil || len(results) == 0 || len(results[0]) == 0 {
		return nil, false
	}
	return results[0][0].Interface(), true
}

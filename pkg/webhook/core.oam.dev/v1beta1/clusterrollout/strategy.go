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
// Package poolops runs the Operations that a ClusterPool has at a point in the life of a member, and says when that may
package clusterrollout

import (
	"context"
	"encoding/json"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/stepif"
)

// StrategyValidator refuses a ClusterRolloutStrategy with a step whose if would always have it skipped.
type StrategyValidator struct{}

// Handle implements admission.Handler.
func (StrategyValidator) Handle(_ context.Context, req admission.Request) admission.Response {
	is, was := &v1beta1.ClusterRolloutStrategy{}, &v1beta1.ClusterRolloutStrategy{}
	if err := json.Unmarshal(req.Object.Raw, is); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Update {
		if err := json.Unmarshal(req.OldObject.Raw, was); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
		if equality.Semantic.DeepEqual(is.Spec, was.Spec) {
			return admission.Allowed("")
		}
	}
	if why := ifs(&is.Spec.Workflow); why != "" {
		return admission.Denied(why)
	}
	return admission.Allowed("")
}

// ifs says which ifs of the workflow at spec.workflow would always have their steps skipped.
func ifs(w *v1beta1.ClusterRolloutWorkflow) string {
	if err := stepif.Check(field.NewPath("spec", "workflow", "steps"), w.Steps).ToAggregate(); err != nil {
		return err.Error()
	}
	return ""
}

// skips says which steps of ro would always be skipped, its own or those of its strategy as stored. A rollout waits for a
// strategy that is not there.
func (h Validator) skips(ctx context.Context, ro *v1beta1.ClusterRollout) (string, error) {
	if ro.Spec.Workflow != nil {
		return ifs(ro.Spec.Workflow), nil
	}
	if ro.Spec.StrategyRef == nil {
		return "", nil
	}
	strategy := &v1beta1.ClusterRolloutStrategy{}
	if err := h.Reader.Get(ctx, client.ObjectKey{Namespace: ro.Namespace, Name: ro.Spec.StrategyRef.Name}, strategy); err != nil {
		return "", client.IgnoreNotFound(err)
	}
	if why := ifs(&strategy.Spec.Workflow); why != "" {
		return "spec.strategyRef: Forbidden: ClusterRolloutStrategy " + strategy.Name + ": " + why, nil
	}
	return "", nil
}

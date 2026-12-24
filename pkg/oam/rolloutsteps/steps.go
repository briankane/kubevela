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

// Package rolloutsteps has which steps a ClusterRollout may have, and which rollouts they start.
package rolloutsteps

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// Start is what a start-cluster-rollout step says to start.
type Start struct {
	Step        string            `json:"-"`
	Blueprint   string            `json:"blueprint"`
	Revision    string            `json:"revision"`
	Strategy    string            `json:"strategy"`
	MatchLabels map[string]string `json:"matchLabels"`
}

// each calls do with every step and sub-step, in order.
func each(steps []wfv1alpha1.WorkflowStep, do func(wfv1alpha1.WorkflowStepBase)) {
	for _, s := range steps {
		do(s.WorkflowStepBase)
		for _, sub := range s.SubSteps {
			do(sub)
		}
	}
}

func is(s wfv1alpha1.WorkflowStepBase, what string) bool {
	name, _, _ := strings.Cut(s.Type, "@")
	return name == what
}

// Problem says why a rollout cannot have these steps. parent is whether it has no targetBlueprint, so that it moves no
// cluster itself.
func Problem(steps []wfv1alpha1.WorkflowStep, parent bool) string {
	if parent {
		_, why := Starts(steps)
		return why
	}
	why := ""
	each(steps, func(s wfv1alpha1.WorkflowStepBase) {
		if why == "" && is(s, v1beta1.StartClusterRolloutStepType) {
			why = "step " + s.Name + " starts another rollout, which only a rollout with no targetBlueprint may, and one that was started may not"
		}
	})
	return why
}

// Starts are what the steps of a rollout with no targetBlueprint start, or why it cannot have them.
func Starts(steps []wfv1alpha1.WorkflowStep) ([]Start, string) {
	var out []Start
	why := ""
	each(steps, func(s wfv1alpha1.WorkflowStepBase) {
		switch {
		case why != "":
		case is(s, v1beta1.RollClustersStepType):
			why = "step " + s.Name + " moves clusters, and the rollout has no targetBlueprint to move them to"
		case is(s, v1beta1.StartClusterRolloutStepType):
			start := Start{}
			if s.Properties != nil {
				if err := json.Unmarshal(s.Properties.Raw, &start); err != nil {
					why = fmt.Sprintf("step %s: %s", s.Name, err)
					return
				}
			}
			start.Step = s.Name
			// What they come to has to be known before the first one starts.
			for _, p := range [][2]string{{"blueprint", start.Blueprint}, {"revision", start.Revision}, {"strategy", start.Strategy}} {
				name, value := p[0], p[1]
				given := slices.ContainsFunc(s.Inputs, func(in wfv1alpha1.InputItem) bool { return in.ParameterKey == name })
				if strings.Contains(value, "$(") || given {
					why = "step " + s.Name + ": " + name + " has to be written out, since it is settled when the rollout starts"
					return
				}
			}
			if start.Blueprint == "" {
				why = "step " + s.Name + " has no blueprint"
				return
			}
			out = append(out, start)
		}
	})
	if why == "" && len(out) == 0 {
		why = "it has no targetBlueprint, and none of its steps starts another rollout"
	}
	return out, why
}

// Overlap reports whether two rollouts may be for the same cluster: they are of one blueprint, and no label tells their
// clusters apart.
func Overlap(a, b Start) bool {
	if a.Blueprint != b.Blueprint {
		return false
	}
	for k, v := range a.MatchLabels {
		if other, ok := b.MatchLabels[k]; ok && other != v && !strings.Contains(v+other, "$(") {
			return false
		}
	}
	return true
}

var notInNames = regexp.MustCompile(`[^a-z0-9]+`)

func part(s string, most int) string {
	s = notInNames.ReplaceAllString(strings.ToLower(s), "-")
	return strings.Trim(s[:min(len(s), most)], "-")
}

// ChildName is what the rollout that step of parent starts is called.
func ChildName(parent string, uid types.UID, step string) string {
	sum := sha256.Sum256([]byte(string(uid) + "/" + step))
	return part(parent, 120) + "-" + part(step, 60) + "-" + hex.EncodeToString(sum[:])[:8]
}

// ParentOf is the owner of o that is the rollout which started it, or nil.
func ParentOf(o metav1.Object) *metav1.OwnerReference {
	for _, ref := range o.GetOwnerReferences() {
		if ref.Kind == "ClusterRollout" && strings.HasPrefix(ref.APIVersion, v1beta1.Group+"/") {
			return &ref
		}
	}
	return nil
}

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

// Package rolloutchild names the ClusterRollouts that another starts, and finds the one that started a ClusterRollout.
package rolloutchild

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

var notInNames = regexp.MustCompile(`[^a-z0-9]+`)

func part(s string, most int) string {
	s = notInNames.ReplaceAllString(strings.ToLower(s), "-")
	return strings.Trim(s[:min(len(s), most)], "-")
}

// Name is what the rollout that step of parent starts for what is called, unless what says. It is the same each time the step
// asks for the same, and another one where it asks for anything else.
func Name(parent *v1beta1.ClusterRollout, step string, what oamprovidertypes.RolloutStart) (string, error) {
	if what.Name != "" {
		return what.Name, nil
	}
	// Another version of KubeVela has to come to the same name, so what is not said is left out.
	says := map[string]any{"parent": parent.UID, "step": step, "blueprint": what.Blueprint}
	if what.Revision != "" {
		says["revision"] = what.Revision
	}
	if what.Strategy != "" {
		says["strategy"] = what.Strategy
	}
	if len(what.MatchLabels) > 0 {
		says["matchLabels"] = what.MatchLabels
	}
	if what.BreakRequirements {
		says["breakRequirements"] = true
	}
	asked, err := json.Marshal(says)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(asked)
	return strings.Trim(part(parent.Name, 120)+"-"+part(step, 60), "-") + "-" + hex.EncodeToString(sum[:])[:10], nil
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

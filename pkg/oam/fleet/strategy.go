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

package fleet

import (
	"context"
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// Strategy is a ClusterRolloutStrategy, without what its steps are given, and the rollouts that went by it.
type Strategy struct {
	Metadata    Meta   `json:"metadata"`
	Description string `json:"description,omitempty"`
	Steps       []Step `json:"steps"`
	// Rollouts is how many went by it, of those that are kept, and LastUsed when the last of them was created.
	Rollouts int          `json:"rollouts,omitempty"`
	LastUsed *metav1.Time `json:"lastUsed,omitempty"`
	// Running have started, so they have its steps as they were then.
	Running []string `json:"running,omitempty"`
	// Waiting have not started, and take its steps when they do.
	Waiting []string `json:"waiting,omitempty"`
}

// ListStrategies is the strategies of a namespace, or of every one where it is "", by name.
func ListStrategies(ctx context.Context, cli client.Reader, namespace string) ([]*Strategy, error) {
	var strategies v1beta1.ClusterRolloutStrategyList
	var rollouts v1beta1.ClusterRolloutList
	for _, l := range []client.ObjectList{&strategies, &rollouts} {
		if err := cli.List(ctx, l, client.InNamespace(namespace)); err != nil {
			return nil, err
		}
	}
	out := make([]*Strategy, 0, len(strategies.Items))
	for i := range strategies.Items {
		out = append(out, showStrategy(&strategies.Items[i], rollouts.Items))
	}
	slices.SortFunc(out, func(a, b *Strategy) int { return byName(a.Metadata, b.Metadata) })
	return out, nil
}

// GetStrategy is one strategy.
func GetStrategy(ctx context.Context, cli client.Reader, namespace, name string) (*Strategy, error) {
	of := &v1beta1.ClusterRolloutStrategy{}
	if err := get(ctx, cli, KindStrategy, namespace, name, of); err != nil {
		return nil, err
	}
	var rollouts v1beta1.ClusterRolloutList
	if err := cli.List(ctx, &rollouts, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	return showStrategy(of, rollouts.Items), nil
}

func showStrategy(of *v1beta1.ClusterRolloutStrategy, rollouts []v1beta1.ClusterRollout) *Strategy {
	out := &Strategy{Metadata: MetaOf(of), Description: of.Spec.Description, Steps: showSteps(of.Spec.Workflow.Steps)}
	for i := range rollouts {
		ro := &rollouts[i]
		if ro.Namespace != of.Namespace || ro.Spec.StrategyRef == nil || ro.Spec.StrategyRef.Name != of.Name {
			continue
		}
		out.Rollouts++
		if out.LastUsed == nil || out.LastUsed.Before(&ro.CreationTimestamp) {
			out.LastUsed = &ro.CreationTimestamp
		}
		switch {
		case ro.Over() || ro.DeletionTimestamp != nil:
		case ro.Status.StartTime == nil:
			out.Waiting = append(out.Waiting, ro.Name)
		default:
			out.Running = append(out.Running, ro.Name)
		}
	}
	slices.Sort(out.Waiting)
	slices.Sort(out.Running)
	return out
}

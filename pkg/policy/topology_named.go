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

package policy

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"k8s.io/apiserver/pkg/endpoints/request"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// namedPlacements are the placements a topology's environment or targets come to for an Application in appNs, as the
// Tenant controller recorded them on the project's status.
func namedPlacements(ctx context.Context, cli client.Client, appNs string, spec *v1alpha1.TopologyPolicySpec, labels map[string]string) ([]v1alpha1.PlacementDecision, error) {
	switch {
	case spec.DeprecatedClusterSelector != nil && (spec.ClusterLabelSelector != nil || !utilfeature.DefaultMutableFeatureGate.Enabled(features.DeprecatedPolicySpec)):
		return nil, fmt.Errorf("its clusterSelector is not read, so it would go to every cluster it names: write clusterLabelSelector")
	case spec.Targets != nil && (spec.Environment != "" || spec.Namespace != "" || spec.Clusters != nil || labels != nil):
		return nil, fmt.Errorf("it names targets on their own, with no environment, namespace or clusters")
	case spec.Environment != "" && spec.Namespace != "":
		return nil, fmt.Errorf("it names an environment or namespace, not both")
	}
	// The project is the hub's to read, as KubeVela: the Application's identity may not.
	hub := multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
	p, err := access.HolderOf(hub, cli, appNs)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("namespace %s is no project's, so it has no environments or targets: name a namespace and clusters", appNs)
	}
	if spec.Targets != nil {
		return targetPlacements(p, spec.Targets)
	}
	i := slices.IndexFunc(p.Status.Environments, func(e v1alpha1.EnvironmentStatus) bool { return e.Name == spec.Environment })
	if i < 0 {
		return nil, unknown(p, "environment", spec.Environment, p.Status.Environments, func(e v1alpha1.EnvironmentStatus) string { return e.Name })
	}
	env := p.Status.Environments[i]
	if env.Phase != v1alpha1.NamespaceReady {
		return nil, fmt.Errorf("environment %s: %s", env.Name, env.Message)
	}
	at := placementsOf(env.Destinations)
	on := func(cluster string) int {
		return slices.IndexFunc(at, func(d v1alpha1.PlacementDecision) bool { return d.Cluster == cluster })
	}
	var out []v1alpha1.PlacementDecision
	switch {
	case spec.Clusters != nil:
		for _, c := range spec.Clusters {
			i := on(c)
			if i < 0 {
				return nil, fmt.Errorf("environment %s is not on cluster %s", env.Name, c)
			}
			out = append(out, at[i])
		}
	case labels != nil:
		list, err := multicluster.NewClusterClient(cli).List(hub, client.MatchingLabels(labels))
		if err != nil {
			return nil, err
		}
		for _, c := range list.Items {
			if i := on(c.Name); i >= 0 {
				out = append(out, at[i])
			}
		}
	default:
		out = at
	}
	if len(out) == 0 && !spec.AllowEmpty {
		return nil, fmt.Errorf("failed to find any cluster of environment %s it picks", env.Name)
	}
	return out, nil
}

func targetPlacements(p *v1alpha1.Project, names []string) ([]v1alpha1.PlacementDecision, error) {
	var out []v1alpha1.PlacementDecision
	for _, name := range names {
		i := slices.IndexFunc(p.Status.Targets, func(t v1alpha1.TargetStatus) bool { return t.Name == name })
		if i < 0 {
			return nil, unknown(p, "target", name, p.Status.Targets, func(t v1alpha1.TargetStatus) string { return t.Name })
		}
		t := p.Status.Targets[i]
		if t.Message != "" {
			return nil, fmt.Errorf("target %s: %s", name, t.Message)
		}
		out = append(out, placementsOf(t.Destinations)...)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("it names no target")
	}
	return out, nil
}

func placementsOf(destinations []string) []v1alpha1.PlacementDecision {
	var out []v1alpha1.PlacementDecision
	for _, d := range destinations {
		cluster, ns, _ := strings.Cut(d, "/")
		out = append(out, v1alpha1.PlacementDecision{Cluster: cluster, Namespace: ns})
	}
	return out
}

func unknown[T any](p *v1alpha1.Project, kind, name string, have []T, nameOf func(T) string) error {
	names := make([]string, 0, len(have))
	for _, h := range have {
		names = append(names, nameOf(h))
	}
	sort.Strings(names)
	has := "none"
	if len(names) > 0 {
		has = strings.Join(names, ", ")
	}
	if p.Status.ObservedGeneration != p.Generation {
		has += "; its latest change is still being read"
	}
	return fmt.Errorf("project %s has no %s %s (it has %s)", access.ProjectRef(p), kind, name, has)
}

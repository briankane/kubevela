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
	"fmt"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// Cluster is one SpokeCluster, without how it is reached.
type Cluster struct {
	Name               string            `json:"name"`
	Namespace          string            `json:"namespace"`
	Labels             map[string]string `json:"labels"`
	Connection         string            `json:"connection"`
	UnansweredSince    string            `json:"unansweredSince"`
	Blueprint          ClusterBlueprint  `json:"blueprint"`
	AssignedRevision   string            `json:"assignedRevision"`
	DispatchedRevision string            `json:"dispatchedRevision"`
	Health             ClusterHealth     `json:"health"`
	Planes             []ClusterPlane    `json:"planes"`
	Pool               string            `json:"pool"`
	Index              *int32            `json:"index,omitempty"`
}

// ClusterBlueprint is what a cluster is written to follow.
type ClusterBlueprint struct {
	Name string `json:"name"`
	// Revision is set where the cluster is pinned to it.
	Revision string `json:"revision"`
}

// ClusterHealth is that of a cluster's blueprint.
type ClusterHealth struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// ClusterPlane is one plane on a cluster.
type ClusterPlane struct {
	Name     string            `json:"name"`
	Revision string            `json:"revision"`
	Phase    string            `json:"phase"`
	Message  string            `json:"message"`
	Outputs  map[string]string `json:"outputs"`
}

// FoundCluster is what #GetCluster returns.
type FoundCluster struct {
	Cluster
	Found bool `json:"found"`
}

// Clusters is what #ListClusters returns.
type Clusters struct {
	Clusters []Cluster `json:"clusters"`
}

func clusterOf(sc *v1beta1.SpokeCluster) Cluster {
	out := Cluster{Name: sc.Name, Namespace: sc.Namespace, Labels: map[string]string{}, Connection: string(sc.Status.Connection), UnansweredSince: stamp(sc.Status.UnansweredSince),
		AssignedRevision: sc.Assigned(), DispatchedRevision: sc.Status.DispatchedRevision, Planes: []ClusterPlane{},
		Pool: sc.Labels[v1beta1.LabelClusterPool], Index: clusterpool.Index(sc)}
	for k, v := range sc.Labels {
		out.Labels[k] = v
	}
	if ref := sc.Spec.BlueprintRef; ref != nil {
		out.Blueprint = ClusterBlueprint{Name: ref.Name, Revision: ref.Revision}
	}
	if h := sc.Status.Health; h != nil {
		out.Health = ClusterHealth{Status: h.Status, Message: h.Message}
	}
	for _, p := range sc.Status.Planes {
		plane := ClusterPlane{Name: p.Name, Revision: p.Revision, Phase: string(p.Phase), Message: p.Message, Outputs: p.Outputs}
		if plane.Outputs == nil {
			plane.Outputs = map[string]string{}
		}
		out.Planes = append(out.Planes, plane)
	}
	return out
}

// GetCluster reads one cluster.
func GetCluster(ctx context.Context, params *oamprovidertypes.Params[Named]) (*oamprovidertypes.Returns[FoundCluster], error) {
	c := callerOf(ctx, params.RuntimeParams, "#GetCluster")
	ns, err := c.in(params.Params.Namespace)
	if err != nil {
		return nil, err
	}
	sc := &v1beta1.SpokeCluster{}
	found, err := c.get(ctx, v1beta1.SpokeClusterKind, ns, params.Params.Name, sc)
	if err != nil {
		return nil, err
	}
	sc.Name, sc.Namespace = params.Params.Name, ns
	return &oamprovidertypes.Returns[FoundCluster]{Returns: FoundCluster{Cluster: clusterOf(sc), Found: found}}, nil
}

// ListClusters reads the clusters of a namespace, by name.
func ListClusters(ctx context.Context, params *oamprovidertypes.Params[Listed]) (*oamprovidertypes.Returns[Clusters], error) {
	c := callerOf(ctx, params.RuntimeParams, "#ListClusters")
	ns, err := c.in(params.Params.Namespace)
	if err != nil {
		return nil, err
	}
	var list v1beta1.SpokeClusterList
	if err := c.list(ctx, v1beta1.SpokeClusterKind, ns, params.Params.Labels, &list); err != nil {
		return nil, err
	}
	if err := tooMany(c.do, len(list.Items)); err != nil {
		return nil, err
	}
	out := Clusters{Clusters: make([]Cluster, 0, len(list.Items))}
	for i := range list.Items {
		out.Clusters = append(out.Clusters, clusterOf(&list.Items[i]))
	}
	slices.SortFunc(out.Clusters, func(a, b Cluster) int { return strings.Compare(a.Name, b.Name) })
	return &oamprovidertypes.Returns[Clusters]{Returns: out}, nil
}

// DataVars is where #ClusterData looks.
type DataVars struct {
	Named
	Namespaces []string `json:"namespaces,omitempty"`
}

// ClusterData is what #ClusterData returns.
type ClusterData struct {
	Found bool `json:"found"`
	// Data is false only where the cluster was asked, and has none.
	Data    bool    `json:"data"`
	Claims  []Named `json:"claims"`
	Message string  `json:"message"`
}

// ReadClusterData says whether a cluster has data on it that would go with it.
func ReadClusterData(ctx context.Context, params *oamprovidertypes.Params[DataVars]) (*oamprovidertypes.Returns[ClusterData], error) {
	c, v := callerOf(ctx, params.RuntimeParams, "#ClusterData"), params.Params
	ns, err := c.in(v.Namespace)
	if err != nil {
		return nil, err
	}
	out := ClusterData{Data: true, Claims: []Named{}}
	if out.Found, err = c.get(ctx, v1beta1.SpokeClusterKind, ns, v.Name, &v1beta1.SpokeCluster{}); err != nil {
		return nil, err
	}
	if !out.Found {
		out.Message = fmt.Sprintf("there is no cluster %s in namespace %s", v.Name, ns)
		return &oamprovidertypes.Returns[ClusterData]{Returns: out}, nil
	}
	// Whoever may read the SpokeCluster asks as themselves on the cluster.
	data := clusterdata.On(ctx, c, v.Name, v.Namespaces...)
	if data == nil {
		out.Data = false
		return &oamprovidertypes.Returns[ClusterData]{Returns: out}, nil
	}
	out.Message = data.What()
	for _, claim := range data.Claims {
		out.Claims = append(out.Claims, Named{Name: claim.Name, Namespace: claim.Namespace})
	}
	return &oamprovidertypes.Returns[ClusterData]{Returns: out}, nil
}

// Blueprint is what #GetBlueprint returns.
type Blueprint struct {
	Found          bool                `json:"found"`
	Name           string              `json:"name"`
	Namespace      string              `json:"namespace"`
	LatestRevision string              `json:"latestRevision"`
	Revisions      []BlueprintRevision `json:"revisions"`
}

// BlueprintRevision is one that was published.
type BlueprintRevision struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// GetBlueprint reads one ClusterBlueprint and what was published of it.
func GetBlueprint(ctx context.Context, params *oamprovidertypes.Params[Named]) (*oamprovidertypes.Returns[Blueprint], error) {
	c := callerOf(ctx, params.RuntimeParams, "#GetBlueprint")
	ns, err := c.in(params.Params.Namespace)
	if err != nil {
		return nil, err
	}
	bp := &v1beta1.ClusterBlueprint{}
	out := Blueprint{Name: params.Params.Name, Namespace: ns, Revisions: []BlueprintRevision{}}
	if out.Found, err = c.get(ctx, kindBlueprint, ns, params.Params.Name, bp); err != nil {
		return nil, err
	}
	if !out.Found {
		return &oamprovidertypes.Returns[Blueprint]{Returns: out}, nil
	}
	out.LatestRevision = bp.Status.LatestRevision
	var revisions v1beta1.ClusterBlueprintRevisionList
	if err := c.list(ctx, kindBlueprintRevision, ns, nil, &revisions); err != nil {
		return nil, err
	}
	for _, r := range revisions.Items {
		if r.Name == bp.Name+"-v"+r.Spec.Version {
			out.Revisions = append(out.Revisions, BlueprintRevision{Name: r.Name, Version: r.Spec.Version})
		}
	}
	slices.SortFunc(out.Revisions, func(a, b BlueprintRevision) int { return newer(a.Version, b.Version) })
	return &oamprovidertypes.Returns[Blueprint]{Returns: out}, nil
}

// newer sorts versions newest first.
func newer(a, b string) int {
	x, errX := semver.NewVersion(a)
	y, errY := semver.NewVersion(b)
	if errX != nil || errY != nil {
		return strings.Compare(b, a)
	}
	return y.Compare(x)
}

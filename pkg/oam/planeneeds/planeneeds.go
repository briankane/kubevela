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

// Package planeneeds matches the planes that definitions need with those that clusters have.
package planeneeds

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/kubevela/pkg/multicluster"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// Need is a plane that a definition needs.
type Need struct {
	Definition, Plane string
}

// Add gives all with what definition needs, each once.
func Add(all []Need, definition string, r *v1beta1.DefinitionRequirements) []Need {
	if r == nil {
		return all
	}
	for _, p := range r.Planes {
		if n := (Need{definition, p}); !slices.Contains(all, n) {
			all = append(all, n)
		}
	}
	return all
}

// Says is "llm-service needs the plane model-serving", for all of needs.
func Says(needs []Need) string {
	out := make([]string, len(needs))
	for i, n := range needs {
		out[i] = fmt.Sprintf("%s needs the plane %s", n.Definition, n.Plane)
	}
	return strings.Join(out, ", ")
}

// Of are the needs of what app's revision has definitions of.
func Of(rev *v1beta1.ApplicationRevision) []Need {
	var all []Need
	for name, d := range rev.Spec.ComponentDefinitions {
		all = Add(all, name, d.Spec.Requirements)
	}
	for name, d := range rev.Spec.TraitDefinitions {
		all = Add(all, name, d.Spec.Requirements)
	}
	slices.SortFunc(all, func(a, b Need) int { return strings.Compare(Says([]Need{a}), Says([]Need{b})) })
	return all
}

// Clusters are the planes of each cluster.
type Clusters map[string]*v1beta1.SpokeCluster

// Load reads the clusters as KubeVela, which whoever deploys may not be allowed to.
func Load(ctx context.Context, cli client.Reader) (Clusters, error) {
	var list v1beta1.SpokeClusterList
	if err := cli.List(multicluster.WithCluster(request.WithUser(ctx, nil), multicluster.Local), &list); err != nil {
		return nil, fmt.Errorf("failed to list the planes of clusters: %w", err)
	}
	out := Clusters{}
	for i := range list.Items {
		out[list.Items[i].Name] = &list.Items[i]
	}
	return out, nil
}

// Missing are those of needs that cluster has no plane for. The hub has none.
func (c Clusters) Missing(cluster string, needs []Need) []Need {
	return c.but(cluster, needs, func(v1beta1.SpokeClusterPlane) bool { return true })
}

// Unready are those of needs whose plane is not healthy on cluster, or not there.
func (c Clusters) Unready(cluster string, needs []Need) []Need {
	return c.but(cluster, needs, func(p v1beta1.SpokeClusterPlane) bool { return p.Phase == v1beta1.SpokePlaneHealthy })
}

func (c Clusters) but(cluster string, needs []Need, is func(p v1beta1.SpokeClusterPlane) bool) []Need {
	var out []Need
	for _, n := range needs {
		sc := c[cluster]
		if sc == nil || !slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool { return p.Name == n.Plane && is(p) }) {
			out = append(out, n)
		}
	}
	return out
}

// On are the Applications with anything on sc, by name. Its own planes have trackers too, with sc's UID.
func On(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) ([]types.NamespacedName, error) {
	var trackers v1beta1.ResourceTrackerList
	if err := cli.List(ctx, &trackers, client.HasLabels{oam.LabelAppName}); err != nil {
		return nil, fmt.Errorf("failed to list what Applications have on %s: %w", sc.Name, err)
	}
	var out []types.NamespacedName
	for i := range trackers.Items {
		rt := &trackers.Items[i]
		app := types.NamespacedName{Namespace: rt.Labels[oam.LabelAppNamespace], Name: rt.Labels[oam.LabelAppName]}
		if rt.Labels[oam.LabelAppUID] != string(sc.UID) && !slices.Contains(out, app) &&
			slices.ContainsFunc(rt.Spec.ManagedResources, func(mr v1beta1.ManagedResource) bool { return mr.Cluster == sc.Name && !mr.SkipGC }) {
			out = append(out, app)
		}
	}
	slices.SortFunc(out, func(a, b types.NamespacedName) int { return strings.Compare(a.String(), b.String()) })
	return out, nil
}

// Loss is an Application that would lose planes it needs.
type Loss struct {
	Application types.NamespacedName
	Needs       []Need
}

// TakenAway says what Losses are, each in a line.
func TakenAway(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, revision string) ([]string, error) {
	losses, err := Losses(ctx, cli, sc, revision)
	var out []string
	for _, l := range losses {
		out = append(out, fmt.Sprintf("Application %s: %s", l.Application, Says(l.Needs)))
	}
	return out, err
}

// Losses are the Applications on sc that need a plane that it has and revision, a ClusterBlueprintRevision, does not. With
// no revision it is to have none.
func Losses(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, revision string) ([]Loss, error) {
	next := &v1beta1.ClusterBlueprintRevision{}
	if revision != "" {
		if err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: revision}, next); err != nil {
			// One that is not there takes nothing away yet.
			return nil, client.IgnoreNotFound(err)
		}
	}
	goes := map[string]bool{}
	for _, p := range sc.Status.Planes {
		if !slices.ContainsFunc(next.Spec.Blueprint.Planes, func(n v1beta1.ClusterBlueprintPlane) bool { return n.Name == p.Name }) {
			goes[p.Name] = true
		}
	}
	if len(goes) == 0 {
		return nil, nil
	}
	apps, err := On(ctx, cli, sc)
	if err != nil {
		return nil, err
	}
	var out []Loss
	for _, key := range apps {
		app := &v1beta1.Application{}
		if err := cli.Get(ctx, key, app); err != nil {
			if client.IgnoreNotFound(err) == nil {
				continue
			}
			return nil, err
		}
		if app.Status.LatestRevision == nil {
			continue
		}
		rev := &v1beta1.ApplicationRevision{}
		if err := cli.Get(ctx, types.NamespacedName{Namespace: key.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
			if client.IgnoreNotFound(err) == nil {
				continue
			}
			return nil, err
		}
		needs := slices.DeleteFunc(Of(rev), func(n Need) bool { return !goes[n.Plane] })
		if len(needs) > 0 {
			out = append(out, Loss{key, needs})
		}
	}
	return out, nil
}

// AdmitChange refuses to give was another blueprint, or none, that takes a plane away from Applications that need it. Where
// next says to break that, it warns of it instead. Which revision a blueprint comes to with none named is the controller's to
// look at.
func AdmitChange(ctx context.Context, cli client.Reader, was, next *v1beta1.SpokeCluster) ([]string, error) {
	from, to := was.Spec.BlueprintRef, next.Spec.BlueprintRef
	if from == nil || (to != nil && (*from == *to || to.Revision == "")) {
		return nil, nil
	}
	revision := ""
	if to != nil {
		revision = to.Revision
	}
	apps, err := TakenAway(ctx, cli, was, revision)
	if err != nil || len(apps) == 0 {
		return nil, err
	}
	who := strings.Join(apps, ", ")
	if clusterrequires.MayBreak(next) {
		return []string{"this takes away planes that are needed: " + who}, nil
	}
	return nil, fmt.Errorf("this takes away planes that are needed: %s. Annotate it with %s: \"true\" to override", who, v1beta1.AnnotationBreakRequirements)
}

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
	"hash/fnv"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

const (
	// LabelOperationPool is the pool an Operation was run on, which outlasts the clusters it had then.
	LabelOperationPool = "cluster.oam.dev/pool"
	// LabelOperationInfrastructure is the shared infrastructure an Operation was run for.
	LabelOperationInfrastructure = "cluster.oam.dev/infrastructure"
	// LabelOperationCluster is the cluster that KubeVela ran an Operation for.
	LabelOperationCluster = "cluster.oam.dev/cluster"
	// LabelOperationTrigger is the trigger that started an Operation.
	LabelOperationTrigger = "cluster.oam.dev/trigger"

	// longestName is the longest an Operation's name is, as a label holds no more.
	longestName = 63
)

// Place is a cluster, a pool or shared infrastructure that Operations run on. An Operation there has
// a cluster for its target, or none: its spec.clusters say where it runs, and it is in the namespace of the place.
type Place struct {
	// Kind is KindCluster, KindPool or KindShared.
	Kind            Kind
	Namespace, Name string
	// Clusters are those it is, or has now. Shared infrastructure has none.
	Clusters []string
	// Leaving are those of a pool that it is deleting.
	Leaving []string
}

// FindPlace reads a place. A cluster is looked for in every namespace where none is given.
func FindPlace(ctx context.Context, cli client.Reader, kind Kind, namespace, name string) (*Place, error) {
	p := &Place{Kind: kind, Namespace: namespace, Name: name}
	switch kind {
	case KindPool:
		pool := &v1beta1.ClusterPool{}
		if err := get(ctx, cli, kind, namespace, name, pool); err != nil {
			return nil, err
		}
		for _, m := range pool.Status.Members {
			p.Clusters = append(p.Clusters, m.Name)
			if m.Phase == v1beta1.PoolMemberLeaving {
				p.Leaving = append(p.Leaving, m.Name)
			}
		}
		slices.Sort(p.Clusters)
	case KindShared:
		if err := get(ctx, cli, kind, namespace, name, &v1beta1.SharedInfrastructure{}); err != nil {
			return nil, err
		}
	default:
		sc := &v1beta1.SpokeCluster{}
		if namespace == "" {
			var spokes v1beta1.SpokeClusterList
			if err := cli.List(ctx, &spokes); err != nil {
				return nil, err
			}
			found, err := FindCluster(spokes.Items, name)
			if err != nil {
				return nil, err
			}
			sc = found
		} else if err := get(ctx, cli, kind, namespace, name, sc); err != nil {
			return nil, err
		} else if clusterrequires.IsShared(sc) {
			return nil, &NotFoundError{Kind: kind, Namespace: namespace, Name: name}
		}
		p.Namespace, p.Clusters = sc.Namespace, []string{sc.Name}
	}
	return p, nil
}

// Has is whether op is one of the place's own: run on clusters of it, and on nothing in them.
func (p *Place) Has(op *v2alpha1.Operation) bool {
	if op.Spec.Target != nil && op.Spec.Target.Kind != v2alpha1.OperationTargetCluster || op.Spec.Target == nil && op.Spec.Removal != nil {
		return false
	}
	switch {
	case p.Kind == KindShared:
		return op.Labels[LabelOperationInfrastructure] == p.Name
	case p.Kind == KindPool && op.Labels[LabelOperationPool] == p.Name:
		return true
	}
	return slices.ContainsFunc(op.Spec.Clusters, func(c string) bool { return slices.Contains(p.Clusters, c) })
}

// OperationLabels are what an Operation run on the place carries, or nil.
func (p *Place) OperationLabels() map[string]string {
	switch p.Kind {
	case KindPool:
		return map[string]string{LabelOperationPool: p.Name}
	case KindShared:
		return map[string]string{LabelOperationInfrastructure: p.Name}
	default:
		return nil
	}
}

// ForClusters is whether a template that attaches so may be run on clusters. One of scope None with no
// clusterSelector says nothing of the clusters it is for, and may be meant for the hub.
func ForClusters(attach *v2alpha1.OperationAttach) bool {
	return attach.Hook == nil && (OfCluster(attach) || operation.Scope(attach) == v2alpha1.OperationAttachScopeNone && attach.ClusterSelector != nil)
}

// OfCluster is whether an Operation of a template that attaches so has one cluster for its target.
func OfCluster(attach *v2alpha1.OperationAttach) bool {
	return operation.Scope(attach) == v2alpha1.OperationAttachScopeCluster
}

// TargetIn is the target of an Operation in namespace of template that is run for cluster, or nil where the template takes
// none. The hub is no cluster to have for one.
func TargetIn(ctx context.Context, cli client.Reader, namespace, template, cluster string) (*v2alpha1.OperationTarget, error) {
	tmpl, err := operation.FindTemplate(ctx, cli, namespace, template)
	if apierrors.IsNotFound(err) {
		// Admission says so to whoever creates it.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read OperationTemplate %s: %w", template, err)
	}
	switch {
	case !OfCluster(&tmpl.Spec.Attach):
		return nil, nil
	case cluster == multicluster.ClusterLocalName:
		return nil, fmt.Errorf("OperationTemplate %s runs against a cluster, and this is run in the hub", template)
	}
	return &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: cluster}, nil
}

// SpokeClusterContext is what a step reads of sc as context.spokeCluster. Every field is there, so that no step has to ask.
func SpokeClusterContext(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) (map[string]interface{}, error) {
	info := sc.Status.ClusterInfo
	if info == nil {
		info = &v1beta1.SpokeClusterInfo{}
	}
	set := map[string]interface{}{}
	for k, v := range sc.Labels {
		set[k] = v
	}
	planes := map[string]interface{}{}
	for _, p := range sc.Status.Planes {
		outputs := map[string]interface{}{}
		for k, v := range p.Outputs {
			outputs[k] = v
		}
		planes[p.Name] = map[string]interface{}{"outputs": outputs}
	}
	on, err := ApplicationsOn(ctx, cli, sc.Name)
	if err != nil {
		return nil, fmt.Errorf("look for what is on cluster %s: %w", sc.Name, err)
	}
	apps := make([]interface{}, len(on))
	for i, a := range on {
		apps[i] = map[string]interface{}{"name": a.Name, "namespace": a.Namespace}
	}
	name, version := RunsBlueprint(sc)
	return map[string]interface{}{"name": sc.Name, "namespace": sc.Namespace, "labels": set,
		"kubernetesVersion": info.KubernetesVersion, "platform": info.Platform, "region": info.Region,
		"blueprint": map[string]interface{}{"name": name, "version": version}, "planes": planes, "applications": apps}, nil
}

// RunsBlueprint is the blueprint that sc was last sent, and its version, or "" for both.
func RunsBlueprint(sc *v1beta1.SpokeCluster) (name, version string) {
	is := sc.Status.DispatchedRevision
	for _, ref := range []*v1beta1.BlueprintReference{sc.Status.AssignedBlueprint, sc.Spec.BlueprintRef} {
		if ref != nil {
			if version = clusterrequires.VersionOf(ref.Name, is); version != "" {
				return ref.Name, version
			}
		}
	}
	// It is on its way to another blueprint.
	i := strings.LastIndex(is, "-v")
	if i < 0 {
		return "", ""
	}
	return is[:i], is[i+2:]
}

// FitsClusters are which of clusters, by name with their labels, a template that attaches so may be run on.
func FitsClusters(attach *v2alpha1.OperationAttach, clusters map[string]labels.Set) ([]string, error) {
	if !ForClusters(attach) {
		return nil, nil
	}
	of := attach.ClusterSelector
	if of == nil {
		of = &metav1.LabelSelector{}
	}
	selector, err := metav1.LabelSelectorAsSelector(of)
	if err != nil {
		return nil, err
	}
	var fits []string
	for name, set := range clusters {
		if selector.Matches(set) {
			fits = append(fits, name)
		}
	}
	slices.Sort(fits)
	return fits, nil
}

// OperationName names the Operation that KubeVela runs on a cluster for what, the same each time for one key, so that it is
// started once whoever starts it.
func OperationName(cluster, what, key string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	// A SpokeCluster's name may have dots, which some of what an Operation makes can't.
	base := strings.ReplaceAll(cluster, ".", "-") + "-" + strings.ReplaceAll(what, ".", "-")
	hash := rand.SafeEncodeString(fmt.Sprintf("%x", h.Sum64()))
	hash = hash[:min(len(hash), 10)]
	return strings.TrimRight(base[:min(len(base), longestName-1-len(hash))], "-") + "-" + hash
}

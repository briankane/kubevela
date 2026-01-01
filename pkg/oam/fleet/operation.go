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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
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

// Place is a cluster, a pool or shared infrastructure that Operations run on. An Operation there has no target: its
// spec.clusters say where it runs, and it is in the namespace of the place.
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
	if op.Spec.Target != nil || op.Spec.Removal != nil {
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

// ForClusters is whether a template that attaches so may be run on clusters. One with no clusterSelector says nothing of the
// clusters it is for, and may be meant for the hub.
func ForClusters(attach *v2alpha1.OperationAttach) bool {
	return operation.Scope(attach) == v2alpha1.OperationAttachScopeNone && attach.Hook == nil && attach.ClusterSelector != nil
}

// FitsClusters are which of clusters, by name with their labels, a template that attaches so may be run on.
func FitsClusters(attach *v2alpha1.OperationAttach, clusters map[string]labels.Set) ([]string, error) {
	if !ForClusters(attach) {
		return nil, nil
	}
	selector, err := metav1.LabelSelectorAsSelector(attach.ClusterSelector)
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

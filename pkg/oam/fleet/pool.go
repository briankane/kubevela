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
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
)

// Pool is what is shown of a ClusterPool. How its clusters are signed in to, and what its template sets, are left out.
type Pool struct {
	Metadata Meta       `json:"metadata"`
	Spec     PoolSpec   `json:"spec"`
	Status   PoolStatus `json:"status"`
	// Blueprint is the version that a new cluster starts on.
	Blueprint *BlueprintSpec `json:"blueprint,omitempty"`
	// Revision is what Blueprint is shown of. It has the values too, so it is never written out.
	Revision *v1beta1.ClusterBlueprintRevision `json:"-"`
	// Shared is what the shared infrastructure that its template names has now.
	Shared []v1beta1.SharedInfrastructureUse `json:"shared,omitempty"`
}

// PoolSpec is how many clusters a pool has, Replicas or what Autoscaling keeps it within, and what is shown of each.
type PoolSpec struct {
	Replicas        *int32                             `json:"replicas,omitempty"`
	Autoscaling     *v1beta1.ClusterPoolAutoscaling    `json:"autoscaling,omitempty"`
	DrainTimeout    *metav1.Duration                   `json:"drainTimeout,omitempty"`
	MaxHeldReplicas *int32                             `json:"maxHeldReplicas,omitempty"`
	DeleteData      bool                               `json:"deleteData,omitempty"`
	UpdateStrategy  *v1beta1.ClusterPoolUpdateStrategy `json:"updateStrategy,omitempty"`
	Operations      []PoolOperation                    `json:"operations,omitempty"`
	Template        PoolTemplate                       `json:"template"`
}

// PoolOperation is an Operation that a pool runs on each of its clusters at a point in its life.
type PoolOperation struct {
	When     v1beta1.ClusterPoolOperationWhen `json:"when"`
	Template string                           `json:"template"`
	// Sets names the template's parameters that it sets. A value can be a password, so none is here.
	Sets []string `json:"sets,omitempty"`
	// ServiceAccount is who runs it.
	ServiceAccount string           `json:"serviceAccount"`
	Timeout        *metav1.Duration `json:"timeout,omitempty"`
}

// Name tells it from the others of its pool.
func (o PoolOperation) Name() string { return string(o.When) + "/" + o.Template }

// ShowPoolOperation is o without what its parameters are set to.
func ShowPoolOperation(o v1beta1.ClusterPoolOperation) PoolOperation {
	out := PoolOperation{When: o.When, Template: o.Template, ServiceAccount: o.ServiceAccountName, Timeout: o.Timeout}
	if o.Parameters != nil {
		set, _ := decoded(o.Parameters.Raw).(map[string]any)
		out.Sets = sortedKeys(set)
	}
	return out
}

// PoolTemplate is what is shown of the template of a pool's clusters.
type PoolTemplate struct {
	NamePrefix      string            `json:"namePrefix,omitempty"`
	Labels          map[string]string `json:"labels,omitempty"`
	PlacementLabels map[string]string `json:"placementLabels,omitempty"`
	Spec            ClusterSpec       `json:"spec"`
}

// PoolStatus is how a pool stands.
type PoolStatus struct {
	Replicas        int32 `json:"replicas"`
	ReadyReplicas   int32 `json:"readyReplicas"`
	DesiredReplicas int32 `json:"desiredReplicas"`
	// OutdatedReplicas is how many clusters were made from another template than the pool has now.
	OutdatedReplicas int32                             `json:"outdatedReplicas,omitempty"`
	Metrics          []v1beta1.ClusterPoolMetricStatus `json:"metrics,omitempty"`
	LastScaleTime    *metav1.Time                      `json:"lastScaleTime,omitempty"`
	Message          string                            `json:"message,omitempty"`
	Members          []PoolMember                      `json:"members,omitempty"`
	// Requirements are what its clusters' blueprint requires. No cluster is made until all are met.
	Requirements []v1beta1.SpokeClusterRequirement `json:"requirements,omitempty"`
}

// PoolMember is a cluster of a pool, and the blueprint revision that it is on.
type PoolMember struct {
	v1beta1.ClusterPoolMember

	Revision string `json:"revision,omitempty"`
	// Operations are what the pool ran on it, for the last change of each kind.
	Operations []PoolRun `json:"operations,omitempty"`
}

// PoolRun is an Operation that a pool ran on a cluster.
type PoolRun struct {
	v1beta1.SpokeClusterPoolOperation

	// Waits is whether the cluster waits for it.
	Waits bool `json:"waits,omitempty"`
}

func poolRuns(sc *v1beta1.SpokeCluster) []PoolRun {
	var out []PoolRun
	waits := clusterpool.WaitsFor(sc)
	for _, o := range sc.Status.PoolOperations {
		out = append(out, PoolRun{SpokeClusterPoolOperation: o, Waits: waits != nil && waits.Operation == o.Operation})
	}
	return out
}

// ShowPools is every pool, by name.
func (f *Fleet) ShowPools() []*Pool {
	out := make([]*Pool, 0, len(f.Pools))
	for i := range f.Pools {
		out = append(out, f.ShowPool(&f.Pools[i]))
	}
	slices.SortFunc(out, func(a, b *Pool) int { return byName(a.Metadata, b.Metadata) })
	return out
}

// FindPool is the pool called name.
func (f *Fleet) FindPool(namespace, name string) (*v1beta1.ClusterPool, error) {
	for i := range f.Pools {
		if p := &f.Pools[i]; p.Namespace == namespace && p.Name == name {
			return p, nil
		}
	}
	return nil, &NotFoundError{Kind: KindPool, Namespace: namespace, Name: name}
}

// Members are the clusters that pool made and keeps, those on their way out included.
func (f *Fleet) Members(pool *v1beta1.ClusterPool) []*v1beta1.SpokeCluster {
	var out []*v1beta1.SpokeCluster
	for i := range f.Spokes {
		if sc := &f.Spokes[i]; sc.Namespace == pool.Namespace && metav1.IsControlledBy(sc, pool) {
			out = append(out, sc)
		}
	}
	return out
}

// DataOf is what is on the clusters of pool that may not go with it. cli has to reach them.
func (f *Fleet) DataOf(ctx context.Context, cli client.Reader, pool *v1beta1.ClusterPool) []*clusterdata.Data {
	if pool.Spec.DeleteData {
		return nil
	}
	return clusterdata.Kept(ctx, cli, clusterdata.AtStake(f.Members(pool)))
}

// ClusterData is what is on a cluster that may not go with it.
type ClusterData struct {
	Cluster string `json:"cluster"`
	// Claims are the bound volume claims, as <namespace>/<name>.
	Claims []string `json:"claims,omitempty"`
	// Unknown is why nobody can tell, which counts as there being data.
	Unknown string `json:"unknown,omitempty"`
}

// ShowData is what is shown of all.
func ShowData(all []*clusterdata.Data) []ClusterData {
	var out []ClusterData
	for _, d := range all {
		on := ClusterData{Cluster: d.Cluster}
		for _, c := range d.Claims {
			on.Claims = append(on.Claims, c.String())
		}
		if d.Err != nil {
			on.Unknown = d.Err.Error()
		}
		out = append(out, on)
	}
	return out
}

// StartsOn is the version of its blueprint that a cluster made by pool now starts on, or nil.
func (f *Fleet) StartsOn(pool *v1beta1.ClusterPool) *v1beta1.ClusterBlueprintRevision {
	ref := pool.Spec.Template.Spec.BlueprintRef
	if ref == nil {
		return nil
	}
	if ref.Revision != "" {
		return f.Revisions[types.NamespacedName{Namespace: pool.Namespace, Name: ref.Revision}]
	}
	if all := f.VersionsOf(pool.Namespace, ref.Name); len(all) > 0 {
		return all[0]
	}
	return nil
}

// ShowPool is what is shown of p.
func (f *Fleet) ShowPool(p *v1beta1.ClusterPool) *Pool {
	st, template := p.Status, p.Spec.Template
	out := &Pool{Metadata: MetaOf(p),
		Spec: PoolSpec{Replicas: p.Spec.Replicas, Autoscaling: p.Spec.Autoscaling, DrainTimeout: p.Spec.DrainTimeout, MaxHeldReplicas: p.Spec.MaxHeldReplicas, DeleteData: p.Spec.DeleteData, UpdateStrategy: p.Spec.UpdateStrategy,
			Template: PoolTemplate{NamePrefix: template.NamePrefix, Labels: template.Labels, PlacementLabels: template.PlacementLabels, Spec: ShowClusterSpec(template.Spec)}},
		Status: PoolStatus{Replicas: st.Replicas, ReadyReplicas: st.ReadyReplicas, DesiredReplicas: st.DesiredReplicas, OutdatedReplicas: st.OutdatedReplicas,
			Metrics: st.Metrics, LastScaleTime: st.LastScaleTime, Message: st.Message, Requirements: st.Requirements},
		Shared: f.Requiring(p.Namespace).Uses(template.Spec.Shared, nil),
	}
	for _, o := range p.Spec.Operations {
		out.Spec.Operations = append(out.Spec.Operations, ShowPoolOperation(o))
	}
	for _, m := range st.Members {
		member := PoolMember{ClusterPoolMember: m}
		if i := slices.IndexFunc(f.Spokes, func(sc v1beta1.SpokeCluster) bool { return sc.Namespace == p.Namespace && sc.Name == m.Name }); i >= 0 {
			member.Revision, member.Operations = On(&f.Spokes[i]), poolRuns(&f.Spokes[i])
		}
		out.Status.Members = append(out.Status.Members, member)
	}
	if rev := f.StartsOn(p); rev != nil {
		out.Revision, out.Blueprint = rev, f.showBlueprintSpec(rev.Namespace, rev.Spec.Version, rev.Spec.Blueprint)
	}
	return out
}

// WithoutOutputs leaves out of p what others gave that it reads, and keeps what each is called.
func (p *Pool) WithoutOutputs() *Pool {
	out := *p
	out.Shared = usesWithoutOutputs(p.Shared)
	out.Status.Requirements = requirementsWithoutOutputs(p.Status.Requirements)
	return &out
}

// PoolEffect is what a change to a pool does to the clusters it has.
type PoolEffect struct {
	// Deletes is whether it can delete any, now or later, which takes leave to delete clusters.
	Deletes bool
	// Fewer is how many go at once for the pool's new size.
	Fewer int
	// Replaced are those that go for a new one in their place. Kept says that they stay until they go for another reason.
	Replaced []string
	Kept     bool
}

// EffectOf is what changing pool to next does. A lower bound of a pool that is sized by use lets clusters go later, and
// deleteData those that stay for what is on them. A new namePrefix alone is for new clusters only, as KubeVela has it.
func (f *Fleet) EffectOf(pool *v1beta1.ClusterPool, next *v1beta1.ClusterPoolSpec) PoolEffect {
	replaces, outdated := f.replacesClusters(pool, next)
	out := PoolEffect{Deletes: replaces || shrinks(pool, next) || next.DeleteData && !pool.Spec.DeleteData, Kept: waits(next)}
	stay := 0
	for _, m := range pool.Status.Members {
		if m.Phase == v1beta1.PoolMemberLeaving {
			continue
		}
		stay++
		if replaces && (!outdated || m.Outdated) {
			out.Replaced = append(out.Replaced, m.Name)
		}
	}
	most := int(ptr.Deref(next.Replicas, 0))
	if next.Autoscaling != nil {
		most = int(next.Autoscaling.MaxReplicas)
	}
	out.Fewer = max(0, stay-most)
	return out
}

func waits(of *v1beta1.ClusterPoolSpec) bool {
	return of.UpdateStrategy != nil && of.UpdateStrategy.Type == v1beta1.PoolOnDelete
}

// replacesClusters is whether it takes new clusters to have next, and whether that is only for those that were left on an older
// template. Properties, and what is shared, can be changed on those there are where no Provision plane has another value for it.
func (f *Fleet) replacesClusters(pool *v1beta1.ClusterPool, next *v1beta1.ClusterPoolSpec) (replaces, onlyOutdated bool) {
	template := func(of v1beta1.ClusterPoolTemplate) any {
		of.NamePrefix, of.Spec.Properties, of.Spec.Shared = "", nil, nil
		raw, err := json.Marshal(of)
		if err != nil {
			return err
		}
		// What is kept as raw JSON can have the same fields in another order.
		return decoded(raw)
	}
	if !reflect.DeepEqual(template(pool.Spec.Template), template(next.Template)) || !reflect.DeepEqual(f.making(pool, pool.Spec.Template.Spec), f.making(pool, next.Template.Spec)) {
		return true, false
	}
	// Clusters that were left on an older template go once the pool stops waiting. Its status says so only once KubeVela has seen it.
	if !waits(&pool.Spec) || waits(next) {
		return false, false
	}
	seen := pool.Status.ObservedGeneration == pool.Generation
	return pool.Status.OutdatedReplicas > 0 || !seen, seen
}

// making is what spec gives the Provision planes of pool's clusters, by the version of the blueprint: each value that can't be
// changed in place, and which shared infrastructure stands for each name that is read.
func (f *Fleet) making(pool *v1beta1.ClusterPool, spec v1beta1.SpokeClusterSpec) map[string]any {
	revisions := []*v1beta1.ClusterBlueprintRevision{f.StartsOn(pool)}
	for _, sc := range f.Members(pool) {
		revisions = append(revisions, f.RevisionOf(sc))
	}
	out := map[string]any{}
	names := func(path string) {
		alias, _, _ := strings.Cut(path, ".")
		out[SharedPath+alias] = spec.Shared[alias].Name
	}
	if raw, err := json.Marshal(spec.Credential); err == nil {
		for _, r := range ReadsIn("", decoded(raw)) {
			if path, ok := strings.CutPrefix(r.Path, SharedPath); ok {
				names(path)
			}
		}
	}
	for _, rev := range revisions {
		if rev == nil {
			continue
		}
		for _, p := range f.ReadingsOf(rev, spec.Properties, provisions) {
			for _, r := range p.Reads {
				if path, ok := strings.CutPrefix(r.Path, SharedPath); ok {
					names(path)
				}
			}
			for name, value := range p.Given {
				if !slices.Contains(p.InPlace, name) {
					out[rev.Name+"/"+p.Name+"/"+name] = value
				}
			}
		}
	}
	return out
}

func provisions(is v1beta1.ClusterPlaneSpec) bool {
	return is.StageOf() == v1beta1.ClusterPlaneProvision
}

func shrinks(pool *v1beta1.ClusterPool, next *v1beta1.ClusterPoolSpec) bool {
	was, auto := pool.Spec.Autoscaling, next.Autoscaling
	fixed := ptr.Deref(pool.Spec.Replicas, 0)
	switch {
	case was != nil && auto != nil:
		return auto.MinReplicas < was.MinReplicas || auto.MaxReplicas < was.MaxReplicas
	case auto != nil:
		return auto.MinReplicas < fixed || auto.MaxReplicas < fixed
	case was != nil:
		return ptr.Deref(next.Replicas, 0) < max(pool.Status.DesiredReplicas, was.MinReplicas)
	}
	return ptr.Deref(next.Replicas, 0) < fixed
}

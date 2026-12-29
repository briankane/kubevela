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
	"errors"
	"fmt"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
)

// Cluster is what is shown of a cluster joined to the hub. What it leaves out of the SpokeCluster is left out on purpose: how the
// hub signs in to it, where its API server is, what its planes were given, and annotations.
type Cluster struct {
	Metadata Meta          `json:"metadata"`
	Spec     ClusterSpec   `json:"spec"`
	Status   ClusterStatus `json:"status"`

	Alias string `json:"alias,omitempty"`
	// Unmanaged is a cluster joined without a SpokeCluster: nothing is known of it but that it is joined.
	Unmanaged bool `json:"unmanaged,omitempty"`
	// Pool is the ClusterPool that made it.
	Pool *ClusterPoolRef `json:"pool,omitempty"`
	// Blueprint is the version it is on.
	Blueprint *BlueprintSpec `json:"blueprint,omitempty"`
	// Revision is what Blueprint is shown of. It has the values too, so it is never written out.
	Revision *v1beta1.ClusterBlueprintRevision `json:"-"`
	// Newest is the newest revision of the blueprint it follows.
	Newest string `json:"newest,omitempty"`
	// Rolling is whether status.rollout, the last that had the cluster, is still going.
	Rolling bool `json:"rolling,omitempty"`
}

// ClusterPoolRef names a ClusterPool.
type ClusterPoolRef struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

// ClusterSpec is what is shown of a SpokeCluster's spec.
type ClusterSpec struct {
	Mode         v1beta1.SpokeClusterMode    `json:"mode,omitempty"`
	BlueprintRef *v1beta1.BlueprintReference `json:"blueprintRef,omitempty"`
	// Shared names the shared infrastructure it uses, by the name its planes read each by.
	Shared map[string]v1beta1.SharedInfrastructureReference `json:"shared,omitempty"`
	// Properties names the parameters that it sets on each plane, by the plane's name. A value can be a password, so none is here.
	Properties map[string][]string `json:"properties,omitempty"`
	// DeletionPolicy is what becomes of a cluster that its blueprint made once its SpokeCluster is deleted.
	DeletionPolicy v1beta1.ProvisionDeletionPolicy `json:"deletionPolicy,omitempty"`
}

// ClusterStatus is what is shown of a SpokeCluster's status.
type ClusterStatus struct {
	Connection         v1beta1.ConnectionState           `json:"connection,omitempty"`
	Conditions         []metav1.Condition                `json:"conditions,omitempty"`
	ClusterInfo        *ClusterInfo                      `json:"clusterInfo,omitempty"`
	LastProbeTime      *metav1.Time                      `json:"lastProbeTime,omitempty"`
	Cloud              *v1beta1.SpokeClusterCloudStatus  `json:"cloud,omitempty"`
	AssignedBlueprint  *v1beta1.BlueprintReference       `json:"assignedBlueprint,omitempty"`
	DispatchedRevision string                            `json:"dispatchedRevision,omitempty"`
	Health             *v1beta1.SpokeClusterHealth       `json:"health,omitempty"`
	Planes             []v1beta1.SpokeClusterPlane       `json:"planes,omitempty"`
	Rollout            *v1beta1.SpokeClusterRollout      `json:"rollout,omitempty"`
	Requirements       []v1beta1.SpokeClusterRequirement `json:"requirements,omitempty"`
	Triggers           []v1beta1.SpokeClusterTrigger     `json:"triggers,omitempty"`
	Shared             []v1beta1.SharedInfrastructureUse `json:"shared,omitempty"`
	// PoolOperations are what its pool ran on it, for the last change of each kind.
	PoolOperations []v1beta1.SpokeClusterPoolOperation `json:"poolOperations,omitempty"`
	// NeedsReplacement is why it takes a new cluster to have what it is set to.
	NeedsReplacement string `json:"needsReplacement,omitempty"`
}

// ClusterInfo is what the hub found a cluster to be, without where its API server is.
type ClusterInfo struct {
	KubernetesVersion string                  `json:"kubernetesVersion,omitempty"`
	Platform          string                  `json:"platform,omitempty"`
	Region            string                  `json:"region,omitempty"`
	Nodes             *v1beta1.SpokeNodesInfo `json:"nodes,omitempty"`
}

// Joined is a cluster that the hub can reach, whatever joined it.
type Joined struct {
	Name, Alias string
	Created     *metav1.Time
}

// Unmanaged is what is shown of it where no SpokeCluster is.
func (j Joined) Unmanaged() *Cluster {
	return &Cluster{Metadata: Meta{Name: j.Name, CreationTimestamp: j.Created}, Alias: j.Alias, Unmanaged: true}
}

// Clusters is every cluster joined to the hub: the hub first, then those KubeVela manages, then the rest.
func (f *Fleet) Clusters(joined []Joined) []*Cluster {
	aliases := map[string]string{}
	for _, j := range joined {
		aliases[j.Name] = j.Alias
	}
	managed := map[string]bool{}
	out := make([]*Cluster, 0, len(joined))
	for i := range f.Spokes {
		sc := &f.Spokes[i]
		if clusterrequires.IsShared(sc) {
			continue
		}
		managed[sc.Name] = true
		out = append(out, f.ShowCluster(sc, aliases[sc.Name]))
	}
	for _, j := range joined {
		switch {
		case managed[j.Name]:
		case j.Name == multicluster.ClusterLocalName:
			out = slices.Insert(out, 0, j.Unmanaged())
		default:
			out = append(out, j.Unmanaged())
		}
	}
	return out
}

// AmbiguousError is a name that two namespaces have a cluster of. KubeVela lets only one on the hub have it.
type AmbiguousError struct {
	Name       string
	Namespaces [2]string
}

// Error implements error.
func (e *AmbiguousError) Error() string {
	return fmt.Sprintf("namespaces %s and %s both have a cluster named %s", e.Namespaces[0], e.Namespaces[1], e.Name)
}

// FindCluster is the one of spokes with a name. Shared infrastructure is none.
func FindCluster(spokes []v1beta1.SpokeCluster, name string) (*v1beta1.SpokeCluster, error) {
	var found *v1beta1.SpokeCluster
	for i := range spokes {
		if spokes[i].Name != name || clusterrequires.IsShared(&spokes[i]) {
			continue
		}
		if found != nil {
			return nil, &AmbiguousError{Name: name, Namespaces: [2]string{found.Namespace, spokes[i].Namespace}}
		}
		found = &spokes[i]
	}
	if found == nil {
		return nil, &NotFoundError{Kind: KindCluster, Name: name}
	}
	return found, nil
}

// RevisionOf is the version of its blueprint that sc is on, or nil.
func (f *Fleet) RevisionOf(sc *v1beta1.SpokeCluster) *v1beta1.ClusterBlueprintRevision {
	return f.Revisions[types.NamespacedName{Namespace: sc.Namespace, Name: On(sc)}]
}

// ShowClusterSpec is spec without how to sign in to the cluster, and with only the names of what it sets.
func ShowClusterSpec(spec v1beta1.SpokeClusterSpec) ClusterSpec {
	out := ClusterSpec{Mode: spec.Mode, BlueprintRef: spec.BlueprintRef, Shared: spec.Shared, Properties: propertyNames(spec.Properties)}
	if spec.Provision != nil {
		out.DeletionPolicy = spec.Provision.DeletionPolicy
	}
	return out
}

// propertyNames is the names of what properties sets on each plane that it sets anything on.
func propertyNames(properties *runtime.RawExtension) map[string][]string {
	if properties == nil {
		return nil
	}
	out := map[string][]string{}
	planes, _ := decoded(properties.Raw).(map[string]any)
	for plane, set := range planes {
		if names, _ := set.(map[string]any); len(names) > 0 {
			out[plane] = sortedKeys(names)
		}
	}
	return out
}

// withoutRuns is planes without how each is deployed, which is shown of one plane, and without what each was given, which can be
// a password.
func withoutRuns(planes []v1beta1.SpokeClusterPlane) []v1beta1.SpokeClusterPlane {
	out := slices.Clone(planes)
	for i := range out {
		out[i].Run, out[i].Given = nil, nil
	}
	return out
}

// ShowCluster is what is shown of sc, which is called alias.
func (f *Fleet) ShowCluster(sc *v1beta1.SpokeCluster, alias string) *Cluster {
	st := sc.Status
	out := &Cluster{
		Metadata: MetaOf(sc),
		Spec:     ShowClusterSpec(sc.Spec),
		Status: ClusterStatus{
			Connection: st.Connection, Conditions: st.Conditions, LastProbeTime: st.LastProbeTime, Cloud: st.Cloud,
			AssignedBlueprint: st.AssignedBlueprint, DispatchedRevision: st.DispatchedRevision, Health: st.Health,
			Planes: withoutRuns(st.Planes), Rollout: st.Rollout, Requirements: st.Requirements, Triggers: st.Triggers, PoolOperations: st.PoolOperations,
			Shared: st.Shared, NeedsReplacement: st.NeedsReplacement,
		},
		Alias: alias,
	}
	if i := st.ClusterInfo; i != nil {
		out.Status.ClusterInfo = &ClusterInfo{KubernetesVersion: i.KubernetesVersion, Platform: i.Platform, Region: i.Region, Nodes: i.Nodes}
	}
	if pool := madeByPool(sc); pool != "" {
		out.Pool = &ClusterPoolRef{Name: pool, Namespace: sc.Namespace}
	}
	if rev := f.RevisionOf(sc); rev != nil {
		out.Revision, out.Blueprint = rev, f.showBlueprintSpec(rev.Namespace, rev.Spec.Version, rev.Spec.Blueprint)
	}
	if ref := sc.Spec.BlueprintRef; ref != nil {
		if b := f.Blueprints[types.NamespacedName{Namespace: sc.Namespace, Name: ref.Name}]; b != nil {
			out.Newest = b.Status.LatestRevision
		}
	}
	if st.Rollout != nil {
		r := f.Rollouts[st.Rollout.UID]
		out.Rolling = r != nil && !r.Over()
	}
	return out
}

// madeByPool is the pool that made sc, or "". The pool's label could be put on anything, so its owner reference is what counts.
func madeByPool(sc *v1beta1.SpokeCluster) string {
	if by := metav1.GetControllerOf(sc); by != nil && by.Kind == PoolKind {
		if gv, err := schema.ParseGroupVersion(by.APIVersion); err == nil && gv.Group == v1beta1.Group {
			return by.Name
		}
	}
	return ""
}

// WithoutOutputs leaves out of c what its planes, and those it reads, gave, and keeps what each is called.
func (c *Cluster) WithoutOutputs() *Cluster {
	out := *c
	out.Status.Planes = slices.Clone(c.Status.Planes)
	for i := range out.Status.Planes {
		out.Status.Planes[i].Outputs = onlyNames(out.Status.Planes[i].Outputs)
	}
	out.Status.Shared = usesWithoutOutputs(c.Status.Shared)
	out.Status.Requirements = requirementsWithoutOutputs(c.Status.Requirements)
	return &out
}

func onlyNames(of map[string]string) map[string]string {
	if of == nil {
		return nil
	}
	out := make(map[string]string, len(of))
	for name := range of {
		out[name] = Hidden
	}
	return out
}

func usesWithoutOutputs(all []v1beta1.SharedInfrastructureUse) []v1beta1.SharedInfrastructureUse {
	out := slices.Clone(all)
	for i := range out {
		out[i].Outputs = onlyNames(out[i].Outputs)
	}
	return out
}

func requirementsWithoutOutputs(all []v1beta1.SpokeClusterRequirement) []v1beta1.SpokeClusterRequirement {
	out := make([]v1beta1.SpokeClusterRequirement, 0, len(all))
	for i := range all {
		r := all[i].DeepCopy()
		for j := range r.Clusters {
			for k := range r.Clusters[j].Planes {
				r.Clusters[j].Planes[k].Outputs = onlyNames(r.Clusters[j].Planes[k].Outputs)
			}
		}
		out = append(out, *r)
	}
	return out
}

// Hidden is in the place of a value that is not shown.
const Hidden = "(hidden)"

// SetBlueprint has sc follow ref, or no blueprint, which takes everything its blueprint set up out of it. Of the SpokeCluster it
// changes nothing else.
func SetBlueprint(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, ref *v1beta1.BlueprintReference, opts ...client.PatchOption) error {
	if ref != nil {
		if err := CanFollow(ctx, cli, sc.Namespace, *ref); err != nil {
			return err
		}
	}
	// A merge patch keeps what it does not name, so a revision that is to go is null.
	type to struct {
		Name     string  `json:"name"`
		Revision *string `json:"revision"`
	}
	var patch struct {
		Spec struct {
			BlueprintRef *to `json:"blueprintRef"`
		} `json:"spec"`
	}
	if ref != nil {
		patch.Spec.BlueprintRef = &to{Name: ref.Name}
		if ref.Revision != "" {
			patch.Spec.BlueprintRef.Revision = &ref.Revision
		}
	}
	raw, err := json.Marshal(patch)
	if err != nil {
		return err
	}
	return cli.Patch(ctx, sc, client.RawPatch(types.MergePatchType, raw), opts...)
}

// BlueprintChoice is a blueprint a cluster can follow, with its published revisions, the newest first.
type BlueprintChoice struct {
	Name string
	// Latest is its newest revision, as its status has it.
	Latest    string
	Revisions []*v1beta1.ClusterBlueprintRevision
}

// BlueprintChoices is the blueprints that a cluster in namespace can follow.
func BlueprintChoices(ctx context.Context, cli client.Reader, namespace string) ([]BlueprintChoice, error) {
	var blueprints v1beta1.ClusterBlueprintList
	var revisions v1beta1.ClusterBlueprintRevisionList
	for _, l := range []client.ObjectList{&blueprints, &revisions} {
		if err := cli.List(ctx, l, client.InNamespace(namespace)); err != nil {
			return nil, err
		}
	}
	f := &Fleet{Revisions: byKey(revisions.Items)}
	out := make([]BlueprintChoice, 0, len(blueprints.Items))
	for _, b := range blueprints.Items {
		out = append(out, BlueprintChoice{Name: b.Name, Latest: b.Status.LatestRevision, Revisions: f.VersionsOf(namespace, b.Name)})
	}
	slices.SortFunc(out, func(a, b BlueprintChoice) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// ErrPoolMember is a cluster that its pool made, which settles which of its own go and what they follow.
var ErrPoolMember = errors.New("the cluster belongs to a pool")

// OccupiedError is a cluster that can't be destroyed with Applications still on it.
type OccupiedError struct {
	Cluster string
	By      []types.NamespacedName
}

// Error implements error.
func (e *OccupiedError) Error() string {
	by := make([]string, len(e.By))
	for i, app := range e.By {
		by[i] = app.String()
	}
	return fmt.Sprintf("applications are still on cluster %s: %s. Remove them first", e.Cluster, strings.Join(by, ", "))
}

// DataError is a cluster that can't be destroyed for the data on it, unless v1beta1.AnnotationDeleteData says so.
type DataError struct {
	Data *clusterdata.Data
}

// Error implements error.
func (e *DataError) Error() string {
	return "data would be lost with cluster " + e.Data.Cluster + ": " + e.Data.What()
}

// Unwrap gives why nobody can tell.
func (e *DataError) Unwrap() error { return e.Data.Err }

// CanDelete is an error where sc can't be deleted: a pool made it, or it would be destroyed with Applications or data on it.
func CanDelete(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) error {
	if metav1.GetControllerOf(sc) != nil {
		return ErrPoolMember
	}
	if !sc.TakesDown() {
		return nil
	}
	// KubeVela waits for both too, so whoever may not read them is let through to that.
	if !clusterrequires.MayBreak(sc) {
		on, err := planeneeds.On(ctx, cli, sc)
		if err != nil && !apierrors.IsForbidden(err) {
			return err
		}
		if len(on) > 0 {
			return &OccupiedError{Cluster: sc.Name, By: on}
		}
	}
	if clusterdata.NeverReached(sc) {
		return nil
	}
	if data := clusterdata.Kept(ctx, cli, []*v1beta1.SpokeCluster{sc}); len(data) > 0 && !apierrors.IsForbidden(data[0].Err) {
		return &DataError{Data: data[0]}
	}
	return nil
}

// DeleteCluster deletes sc, and not another that has taken its name.
func DeleteCluster(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, opts ...client.DeleteOption) error {
	if err := CanDelete(ctx, cli, sc); err != nil {
		return err
	}
	return cli.Delete(ctx, sc, append(opts, client.Preconditions{UID: &sc.UID})...)
}

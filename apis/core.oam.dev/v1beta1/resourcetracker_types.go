/*
Copyright 2021 The KubeVela Authors.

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

package v1beta1

import (
	"encoding/json"
	"reflect"
	"strings"

	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/util/compression"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
	velaerr "github.com/oam-dev/kubevela/pkg/utils/errors"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// An ResourceTracker represents a tracker for track cross namespace resources
// +kubebuilder:printcolumn:name="TYPE",type=string,JSONPath=`.spec.type`
// +kubebuilder:printcolumn:name="APP",type=string,JSONPath=`.metadata.labels['app\.oam\.dev\/name']`
// +kubebuilder:printcolumn:name="APP-NS",type=string,JSONPath=`.metadata.labels['app\.oam\.dev\/namespace']`
// +kubebuilder:printcolumn:name="APP-GEN",type=number,JSONPath=`.spec.applicationGeneration`
// +kubebuilder:resource:scope=Cluster,categories={oam},shortName=rt
type ResourceTracker struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec ResourceTrackerSpec `json:"spec,omitempty"`
}

// ResourceTrackerType defines the type of resourceTracker
type ResourceTrackerType string

const (
	// ResourceTrackerTypeRoot means resources in this resourceTracker will only be recycled when application is deleted
	ResourceTrackerTypeRoot = ResourceTrackerType("root")
	// ResourceTrackerTypeVersioned means resources in this resourceTracker will be recycled when this version is unused and this resource is not managed by latest RT
	ResourceTrackerTypeVersioned = ResourceTrackerType("versioned")
	// ResourceTrackerTypeComponentRevision stores all component revisions used
	ResourceTrackerTypeComponentRevision = ResourceTrackerType("component-revision")
)

// ResourceTrackerSpec define the spec of resourceTracker
type ResourceTrackerSpec struct {
	Type                  ResourceTrackerType        `json:"type,omitempty"`
	ApplicationGeneration int64                      `json:"applicationGeneration"`
	ManagedResources      []ManagedResource          `json:"managedResources,omitempty"`
	Compression           ResourceTrackerCompression `json:"compression,omitempty"`
	// Compositions is what each composition run keeps between reconciles:
	// one entry per composition path and cluster. Only the root tracker
	// holds them, so an update's garbage collection never drops a record
	// that still needs #delete.
	Compositions []CompositionEntry `json:"compositions,omitempty"`
	// CompositionDefinitions are the definitions composition runs use, each
	// kept once, so a run goes on with the one its Application revision took
	// when the definition is republished.
	CompositionDefinitions []CompositionDefinition `json:"compositionDefinitions,omitempty"`

	// UndecodedReason records why Compression could not be decoded on read, or is empty; see
	// DecodeError. It is set only by UnmarshalJSON and never serialized (json:"-", so it is in
	// no CRD schema either). It is exported because apiequality.Semantic.DeepEqual, which
	// compares specs in the controller and in controller-runtime, panics on an unexported field;
	// an undecodable spec therefore compares unequal to a decoded one.
	UndecodedReason string `json:"-"`
}

// DecodeError reports why the compressed managed resources of this tracker could not be decoded
// when it was read, or nil when they were decoded or the tracker is not compressed. Such a
// tracker reads with its compressed form kept and no managed resources, rather than failing the
// whole list or watch it arrived in, so whoever uses it must check this first: taken as is, it
// would look like a tracker that manages nothing.
func (in *ResourceTrackerSpec) DecodeError() error {
	return undecodedCompressionError("ResourceTracker", in.UndecodedReason)
}

// ResourceTrackerCompression represents the compressed components in ResourceTracker.
type ResourceTrackerCompression struct {
	compression.CompressedText `json:",inline"`
}

// MarshalJSON will encode ResourceTrackerSpec according to the compression type. If type specified,
// it will encode data to compression data.
// Note: this is not the standard json Marshal process but re-use the framework function.
func (in *ResourceTrackerSpec) MarshalJSON() ([]byte, error) {
	type Alias ResourceTrackerSpec
	tmp := &struct{ *Alias }{}

	// A tracker whose compressed form could not be decoded is written back as it was read, so an
	// update does not replace its payload with an empty list.
	if in.Compression.Type == compression.Uncompressed || in.UndecodedReason != "" {
		tmp.Alias = (*Alias)(in)
	} else {
		cpy := in.DeepCopy()
		cpy.ManagedResources = nil
		err := cpy.Compression.EncodeFrom(in.ManagedResources)
		if err != nil {
			return nil, err
		}
		tmp.Alias = (*Alias)(cpy)
	}

	return json.Marshal(tmp.Alias)
}

// UnmarshalJSON will decode ResourceTrackerSpec according to the compression type. If type specified,
// it will decode data from compression data.
// Note: this is not the standard json Unmarshal process but re-use the framework function.
func (in *ResourceTrackerSpec) UnmarshalJSON(src []byte) error {
	type Alias ResourceTrackerSpec
	tmp := &struct{ *Alias }{}
	if err := json.Unmarshal(src, tmp); err != nil {
		return err
	}

	// The decode is bounded by MaxDecompressedSpecBytes(). A failure does not fail the read: one
	// bad tracker would otherwise fail every list and watch of trackers that includes it. The
	// tracker keeps its compressed form instead, and DecodeError reports the failure.
	tmp.UndecodedReason = ""
	if tmp.Compression.Type != compression.Uncompressed {
		tmp.ManagedResources = []ManagedResource{}
		if err := DecodeCompressedText(tmp.Compression.CompressedText, &tmp.ManagedResources); err != nil {
			tmp.ManagedResources = nil
			tmp.UndecodedReason = err.Error()
		} else {
			tmp.Compression.Clean()
		}
	}

	(*ResourceTrackerSpec)(tmp.Alias).DeepCopyInto(in)
	return nil
}

// CompositionDefinition is a copy of a definition composition runs used.
type CompositionDefinition struct {
	// Definition is where it was read from, namespace/name.
	Definition string `json:"definition"`
	// Revision is a hash of what the engine runs of it.
	Revision     string `json:"revision"`
	Composition  bool   `json:"composition,omitempty"`
	Template     string `json:"template"`
	HealthPolicy string `json:"healthPolicy,omitempty"`
	CustomStatus string `json:"customStatus,omitempty"`
	// Types are the types AppRevision took this copy for, so every placement
	// of that revision runs the same one.
	AppRevision string   `json:"appRevision,omitempty"`
	Types       []string `json:"types,omitempty"`
}

// CompositionEntry is one composition run's state: what it recorded outside
// the cluster, what it last observed, its outputs and its inner parts.
type CompositionEntry struct {
	// Path names the run: the component's name, then each inner part's
	// name, joined by "/".
	Path string `json:"path"`
	// Cluster is the placement the run is for.
	Cluster string `json:"cluster,omitempty"`
	// Namespace is the placement's namespace.
	Namespace string `json:"namespace,omitempty"`
	// Type is the ComponentDefinition the run used.
	Type string `json:"type"`
	// Retired is the type the component had, without a version, once it was
	// migrated from that to another composition. The entry and its parts are
	// kept beside those of the new type until their #delete has run.
	Retired string `json:"retired,omitempty"`
	// Replaced is whether Retired is the type this part itself had, rather
	// than the type of the component it is in.
	Replaced bool `json:"replaced,omitempty"`
	// Migrating is the migration of this part to another type, for as long as
	// that holds it. Type says how far it is: To once the part is of that.
	Migrating *CompositionMigration `json:"migrating,omitempty"`
	// Leaving is set from when this part is to be deleted, where an Operation
	// runs first, until it is gone or wanted again.
	Leaving *CompositionLeaving `json:"leaving,omitempty"`
	// Definition is where Type was read from, namespace/name, and
	// DefinitionRevision which copy of it, so #delete runs the definition
	// that made the entry.
	Definition         string `json:"definition,omitempty"`
	DefinitionRevision string `json:"definitionRevision,omitempty"`
	// InputHash is the hash of the inputs #apply last settled on.
	InputHash string `json:"inputHash,omitempty"`
	// Settled is whether #apply last ran to the end without waiting.
	Settled bool `json:"settled,omitempty"`
	// Healthy and Failed are what the status rules last said.
	Healthy bool `json:"healthy,omitempty"`
	Failed  bool `json:"failed,omitempty"`
	// Message is the status rules' message, or why the run is waiting.
	Message string `json:"message,omitempty"`
	// Properties are the inputs #apply last ran with, for #delete.
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Outputs *runtime.RawExtension `json:"outputs,omitempty"`
	// Records are what #Record kept, in the order they were made.
	Records []CompositionRecord `json:"records,omitempty"`
	// Observed is what #read last kept: observedAt, exists, drift, keep.
	// +kubebuilder:pruning:PreserveUnknownFields
	Observed *runtime.RawExtension `json:"observed,omitempty"`
	// Children are the inner parts, in the order they were made.
	Children []CompositionChild `json:"children,omitempty"`
	// Objects are what an inner plain component dispatched.
	Objects []common.ClusterObjectReference `json:"objects,omitempty"`
	// DeleteFailingSince is when #delete first failed, while it keeps
	// failing.
	DeleteFailingSince *metav1.Time `json:"deleteFailingSince,omitempty"`
	// AppRevision is the ApplicationRevision whose deploy last ran a root
	// entry. Once that revision's workflow has finished, a root entry from
	// an earlier one is a placement the topology no longer names.
	AppRevision string `json:"appRevision,omitempty"`
	// Hold is set while the run is held by a conflict: #apply and #read
	// wait for it to end, and each look that still conflicts doubles it.
	Hold *CompositionHold `json:"hold,omitempty"`
	// Corrections are when drift was last corrected, within the drift
	// policy's window; new inputs clear them.
	Corrections []metav1.Time `json:"corrections,omitempty"`
	// DriftHold is set while corrections are stopped: the drift policy's
	// maxCorrections were reached within its window.
	DriftHold *CompositionDriftHold `json:"driftHold,omitempty"`
	// Secrets are the Secrets #WriteSecret wrote for the run, in its
	// namespace and cluster; they are deleted with it.
	Secrets []string `json:"secrets,omitempty"`
	// CreateKey is the idempotency key of a create not yet recorded, kept
	// before #apply runs so a create repeated after a crash sends the same
	// key; it is cleared once the run records what it made.
	CreateKey string `json:"createKey,omitempty"`
	// Orphan is whether the drift policy the part last ran under keeps what
	// it made when it goes: its records are dropped and #delete never runs.
	Orphan bool `json:"orphan,omitempty"`
	// Asks are the placements asking for a hub-only part, each with the
	// inputs it asks with; the part changes only once they all agree, and
	// goes with the last of them.
	Asks []CompositionAsk `json:"asks,omitempty"`
	// PlacementsHash is the hash of context.placements as the part's last
	// #apply read it, so a change in another placement runs #apply again.
	PlacementsHash string `json:"placementsHash,omitempty"`
}

// CompositionMigration is a part's change from one type to another, which an
// Operation carries out.
type CompositionMigration struct {
	// From and To are the types, without a version.
	From string `json:"from"`
	To   string `json:"to"`
	// Operation is the name of the one that migrates it.
	Operation string `json:"operation"`
	// Revision is the ApplicationRevision that had it as From.
	Revision string `json:"revision,omitempty"`
	// Since is when the change was first seen.
	Since metav1.Time `json:"since"`
}

// CompositionLeaving is a part that is to be deleted.
type CompositionLeaving struct {
	// Operation is the name of the one that runs first. It is empty where there
	// is none, and for a part whose turn has yet to come.
	Operation string `json:"operation,omitempty"`
	// Revision is the ApplicationRevision that last had the part.
	Revision string `json:"revision,omitempty"`
	// Since is when it was first to go.
	Since metav1.Time `json:"since"`
	// Dropped is whether its composition no longer has it, rather than goes
	// itself. Order is where it was among the composition's parts then.
	Dropped bool `json:"dropped,omitempty"`
	Order   int  `json:"order,omitempty"`
	// LetGo is whether nothing holds it any more.
	LetGo bool `json:"letGo,omitempty"`
}

// CompositionAsk is one placement asking for a hub-only part.
type CompositionAsk struct {
	Cluster   string `json:"cluster"`
	InputHash string `json:"inputHash"`
}

// CompositionDriftHold stops correcting a run another writer keeps changing:
// drift is reported, not corrected, until the inputs change or the drift ends.
type CompositionDriftHold struct {
	// InputHash is the inputs the hold is for: other inputs end it.
	InputHash string `json:"inputHash"`
	// Fields are the parameters found drifted when the hold began.
	Fields []string    `json:"fields,omitempty"`
	Since  metav1.Time `json:"since"`
}

// CompositionHold is how long a run held by a conflict waits before it
// looks again.
type CompositionHold struct {
	// InputHash is the inputs the hold is for: other inputs end it.
	InputHash string `json:"inputHash"`
	// Backoff is this hold's wait; Until is when it ends.
	Backoff metav1.Duration `json:"backoff"`
	Until   metav1.Time     `json:"until"`
	// Conflicts are what the run was held for, reported while it waits.
	Conflicts []CompositionConflict `json:"conflicts,omitempty"`
}

// CompositionConflict is a run held from changing an object another
// placement of the same part recorded first, with different inputs.
type CompositionConflict struct {
	// Path and Cluster name the run held; Holder the cluster keeping it.
	Path    string `json:"path"`
	Cluster string `json:"cluster,omitempty"`
	Holder  string `json:"holder,omitempty"`
	// Kind and At name the object: its record's kind and where it is read.
	Kind string `json:"kind"`
	At   string `json:"at,omitempty"`
}

// CompositionRecord is one thing a composition made outside the cluster.
type CompositionRecord struct {
	Kind string `json:"kind"`
	// +kubebuilder:pruning:PreserveUnknownFields
	ID *runtime.RawExtension `json:"id,omitempty"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Fields *runtime.RawExtension `json:"fields,omitempty"`
	// At is where the object is read from, the URL #Resource gets it at;
	// placements recording the same kind at the same place hold one object.
	At string `json:"at,omitempty"`
	// Desired is a hash of what the placement last asked the object to be.
	Desired string `json:"desired,omitempty"`
	// Sent is a hash of the fields last sent that the object's read never
	// returns, so a change to one is sent although no read shows it.
	Sent string `json:"sent,omitempty"`
	// RecordedAt is when the object was first recorded here: of placements
	// that disagree on one object, the one that recorded it first keeps it.
	RecordedAt *metav1.Time `json:"recordedAt,omitempty"`
}

// CompositionChild is an inner part a composition asked for.
type CompositionChild struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// Outputs name what a plain inner part passes on, each read from its
	// live objects as an Application component's outputs are.
	Outputs wfTypesv1alpha1.StepOutputs `json:"outputs,omitempty"`
	// OutputsHash is the hash of the outputs this part last passed on
	// through #apply, so a change to them runs #apply again.
	OutputsHash string `json:"outputsHash,omitempty"`
	// HubOnly is whether the part runs once at the hub, shared by every
	// placement of this composition, rather than in this one.
	HubOnly bool `json:"hubOnly,omitempty"`
}

// ManagedResource define the resource to be managed by ResourceTracker
type ManagedResource struct {
	common.ClusterObjectReference `json:",inline"`
	common.OAMObjectReference     `json:",inline"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Data *runtime.RawExtension `json:"raw,omitempty"`
	// Deleted marks the resource to be deleted
	Deleted bool `json:"deleted,omitempty"`
	// SkipGC marks the resource to skip gc
	SkipGC bool `json:"skipGC,omitempty"`
}

// Equal check if two managed resource equals
func (in *ManagedResource) Equal(r ManagedResource) bool {
	if !in.ClusterObjectReference.Equal(r.ClusterObjectReference) {
		return false
	}
	if !in.OAMObjectReference.Equal(r.OAMObjectReference) {
		return false
	}
	return reflect.DeepEqual(in.Data, r.Data)
}

// DisplayName readable name for locating resource
func (in *ManagedResource) DisplayName() string {
	s := in.Kind + " " + in.Name
	if in.Namespace != "" || in.Cluster != "" {
		s += " ("
		if in.Cluster != "" {
			s += "Cluster: " + in.Cluster
			if in.Namespace != "" {
				s += ", "
			}
		}
		if in.Namespace != "" {
			s += "Namespace: " + in.Namespace
		}
		s += ")"
	}
	return s
}

// NamespacedName namespacedName
func (in *ManagedResource) NamespacedName() types.NamespacedName {
	return types.NamespacedName{Namespace: in.Namespace, Name: in.Name}
}

// ResourceKey computes the key for managed resource, resources with the same key points to the same resource
func (in *ManagedResource) ResourceKey() string {
	group := in.GroupVersionKind().Group
	kind := in.GroupVersionKind().Kind
	cluster := in.Cluster
	if cluster == "" {
		cluster = velatypes.ClusterLocalName
	}
	return strings.Join([]string{group, kind, cluster, in.Namespace, in.Name}, "/")
}

// ComponentKey computes the key for the component which managed resource belongs to
func (in *ManagedResource) ComponentKey() string {
	return strings.Join([]string{in.Cluster, in.Component}, "/")
}

// UnmarshalTo unmarshal ManagedResource into target object
func (in *ManagedResource) UnmarshalTo(obj interface{}) error {
	if in.Data == nil || in.Data.Raw == nil {
		return velaerr.ManagedResourceHasNoDataError{}
	}
	return json.Unmarshal(in.Data.Raw, obj)
}

// ToUnstructured converts managed resource into unstructured
func (in *ManagedResource) ToUnstructured() *unstructured.Unstructured {
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(in.GroupVersionKind())
	obj.SetName(in.Name)
	if in.Namespace != "" {
		obj.SetNamespace(in.Namespace)
	}
	oam.SetCluster(obj, in.Cluster)
	return obj
}

// ToUnstructuredWithData converts managed resource into unstructured and unmarshal data
func (in *ManagedResource) ToUnstructuredWithData() (*unstructured.Unstructured, error) {
	obj := in.ToUnstructured()
	if err := in.UnmarshalTo(obj); err != nil {
		if errors.Is(err, velaerr.ManagedResourceHasNoDataError{}) {
			return nil, err
		}
	}
	return obj, nil
}

// +kubebuilder:object:root=true
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// ResourceTrackerList contains a list of ResourceTracker
type ResourceTrackerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ResourceTracker `json:"items"`
}

func (in *ResourceTracker) findMangedResourceIndex(mr ManagedResource) int {
	for i, _mr := range in.Spec.ManagedResources {
		if mr.ClusterObjectReference.Equal(_mr.ClusterObjectReference) {
			return i
		}
	}
	return -1
}

func newManagedResourceFromResource(rsc client.Object) ManagedResource {
	gvk := rsc.GetObjectKind().GroupVersionKind()
	return ManagedResource{
		ClusterObjectReference: common.ClusterObjectReference{
			ObjectReference: corev1.ObjectReference{
				APIVersion: gvk.GroupVersion().String(),
				Kind:       gvk.Kind,
				Name:       rsc.GetName(),
				Namespace:  rsc.GetNamespace(),
			},
			Cluster: oam.GetCluster(rsc),
		},
		OAMObjectReference: common.NewOAMObjectReferenceFromObject(rsc),
		Deleted:            false,
	}
}

// ContainsManagedResource check if resource exists in ResourceTracker
func (in *ResourceTracker) ContainsManagedResource(rsc client.Object) bool {
	mr := newManagedResourceFromResource(rsc)
	return in.findMangedResourceIndex(mr) >= 0
}

// AddManagedResource add object to managed resources, if exists, update
func (in *ResourceTracker) AddManagedResource(rsc client.Object, metaOnly bool, skipGC bool, creator string) (updated bool) {
	mr := newManagedResourceFromResource(rsc)
	mr.SkipGC = skipGC
	if !metaOnly {
		mr.Data = &runtime.RawExtension{Object: rsc}
	}
	if creator != "" {
		mr.ClusterObjectReference.Creator = creator
	}
	if idx := in.findMangedResourceIndex(mr); idx >= 0 {
		if reflect.DeepEqual(in.Spec.ManagedResources[idx], mr) {
			return false
		}
		in.Spec.ManagedResources[idx] = mr
	} else {
		in.Spec.ManagedResources = append(in.Spec.ManagedResources, mr)
	}
	return true
}

// AddManagedResources records rscs, returning whether any record changed. It indexes the
// tracker once rather than searching it per resource, which matters for an owner with many
// resources: a tracker holds one record per resource per cluster.
func (in *ResourceTracker) AddManagedResources(rscs []client.Object, metaOnly bool, skipGC bool, creator string) (updated bool) {
	index := make(map[string]int, len(in.Spec.ManagedResources))
	for i, mr := range in.Spec.ManagedResources {
		index[managedResourceKey(mr.ClusterObjectReference)] = i
	}
	for _, rsc := range rscs {
		mr := newManagedResourceFromResource(rsc)
		mr.SkipGC = skipGC
		if !metaOnly {
			mr.Data = &runtime.RawExtension{Object: rsc}
		}
		if creator != "" {
			mr.ClusterObjectReference.Creator = creator
		}
		key := managedResourceKey(mr.ClusterObjectReference)
		if i, found := index[key]; found {
			if reflect.DeepEqual(in.Spec.ManagedResources[i], mr) {
				continue
			}
			in.Spec.ManagedResources[i] = mr
		} else {
			index[key] = len(in.Spec.ManagedResources)
			in.Spec.ManagedResources = append(in.Spec.ManagedResources, mr)
		}
		updated = true
	}
	return updated
}

// managedResourceKey identifies a recorded resource by the fields ClusterObjectReference.Equal
// compares, so indexing by it and searching with Equal find the same record.
func managedResourceKey(ref common.ClusterObjectReference) string {
	// NUL separates: an APIVersion carries a slash, so joining on one could run two fields
	// together into the same key.
	return strings.Join([]string{ref.APIVersion, ref.Kind, ref.Name, ref.Namespace, string(ref.UID), ref.Creator, ref.Cluster}, "\x00")
}

// DeleteManagedResource if remove flag is on, it will remove the object from recorded resources.
// otherwise, it will mark the object as deleted instead of removing it
// workflow   stage: resources are marked as deleted (and execute the deletion action)
// state-keep stage: resources marked as deleted and successfully deleted will be removed from resourcetracker
func (in *ResourceTracker) DeleteManagedResource(rsc client.Object, remove bool) (updated bool) {
	gvk := rsc.GetObjectKind().GroupVersionKind()
	mr := ManagedResource{
		ClusterObjectReference: common.ClusterObjectReference{
			ObjectReference: corev1.ObjectReference{
				APIVersion: gvk.GroupVersion().String(),
				Kind:       gvk.Kind,
				Name:       rsc.GetName(),
				Namespace:  rsc.GetNamespace(),
			},
			Cluster: oam.GetCluster(rsc),
		},
		Deleted: true,
	}
	if idx := in.findMangedResourceIndex(mr); idx >= 0 {
		if remove {
			in.Spec.ManagedResources = append(in.Spec.ManagedResources[:idx], in.Spec.ManagedResources[idx+1:]...)
		} else {
			if reflect.DeepEqual(in.Spec.ManagedResources[idx], mr) {
				return false
			}
			in.Spec.ManagedResources[idx] = mr
		}
	} else {
		if !remove {
			in.Spec.ManagedResources = append(in.Spec.ManagedResources, mr)
		}
	}
	return true
}

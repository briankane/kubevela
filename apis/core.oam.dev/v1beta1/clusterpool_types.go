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

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const (
	// LabelClusterPool names, on a member, the ClusterPool it is in.
	LabelClusterPool = "clusterpool.core.oam.dev/name"
	// LabelClusterPoolIndex is the number of a member: the lowest no other member had when it was made. It is
	// given again once nothing is left of the member, so one made before another goes has a number past the pool's size.
	LabelClusterPoolIndex = "clusterpool.core.oam.dev/index"
	// AnnotationPoolMemberPlaced says when the Applications that select a member were had to place again.
	AnnotationPoolMemberPlaced = "clusterpool.core.oam.dev/placed-at"
	// AnnotationPoolMemberLeaving says when a member was picked to go. Set by hand, it has the pool replace that member.
	AnnotationPoolMemberLeaving = "clusterpool.core.oam.dev/leaving-at"
	// AnnotationPoolMemberGoing says when a member was picked to go that stays, open to Applications, until what the pool runs
	// before that is over.
	AnnotationPoolMemberGoing = "clusterpool.core.oam.dev/going-at"
	// AnnotationPoolMemberUpdating says when a member was picked to be changed in place, and to what, while it waits for what the
	// pool runs before that.
	AnnotationPoolMemberUpdating = "clusterpool.core.oam.dev/updating-at"
	// AnnotationPoolMemberUpdated says when a member was changed in place that has what the pool runs after that to come.
	AnnotationPoolMemberUpdated = "clusterpool.core.oam.dev/updated-at"
	// AnnotationPoolMemberDrained says when Applications had left a member that goes, or had had their time to.
	AnnotationPoolMemberDrained = "clusterpool.core.oam.dev/drained-at"
	// AnnotationPoolMemberTemplate marks a member with the template it was made from.
	AnnotationPoolMemberTemplate = "clusterpool.core.oam.dev/template"
	// AnnotationPoolMemberRest marks a member with what else than its properties and what it shares the template came to for it.
	// Where that is the same, a changed template may be one that the member can be brought to as it is.
	AnnotationPoolMemberRest = "clusterpool.core.oam.dev/template-rest"
	// AnnotationPoolMemberChanged says when a member was last brought to a changed template as it is.
	AnnotationPoolMemberChanged = "clusterpool.core.oam.dev/changed-at"
	// AnnotationPoolMemberReplaces names the member that a rollout had a new one made for.
	AnnotationPoolMemberReplaces = "clusterpool.core.oam.dev/replaces"
	// AnnotationPoolMemberStartsOn is the blueprint revision that such a member starts on.
	AnnotationPoolMemberStartsOn = "clusterpool.core.oam.dev/starts-on"
	// AnnotationPoolMemberValues marks a member with what the template read of context.requires.
	AnnotationPoolMemberValues = "clusterpool.core.oam.dev/required-values"
	// ClusterPoolFinalizer has a ClusterPool wait for its members to go.
	ClusterPoolFinalizer = "clusterpool.core.oam.dev/finalizer"
)

// ClusterPoolSpec is how many clusters there are, and what each is.
// +kubebuilder:validation:XValidation:rule="has(self.replicas) != has(self.autoscaling)",message="set replicas or autoscaling, not both: with autoscaling, minReplicas and maxReplicas say how many"
type ClusterPoolSpec struct {
	// Replicas is how many members there are.
	// +optional
	// +kubebuilder:validation:Minimum=0
	Replicas *int32 `json:"replicas,omitempty"`
	// Autoscaling has the load of the members say how many there are.
	// +optional
	Autoscaling *ClusterPoolAutoscaling `json:"autoscaling,omitempty"`
	// DrainTimeout is how long a member that goes is waited for while Applications leave it.
	// +optional
	// +kubebuilder:default="5m"
	DrainTimeout *metav1.Duration `json:"drainTimeout,omitempty"`
	// MaxHeldReplicas is how many members at most stay because Applications need that many clusters (minClusters). Unset, there
	// is no limit; at 0 none stays for that.
	// +optional
	// +kubebuilder:validation:Minimum=0
	MaxHeldReplicas *int32 `json:"maxHeldReplicas,omitempty"`
	// DeleteData lets members be deleted with the data on them. Without it a member with a bound volume claim stays, unless it
	// is annotated with cluster.oam.dev/delete-data: "true".
	// +optional
	DeleteData bool `json:"deleteData,omitempty"`
	// UpdateStrategy is how a changed template reaches the members there are.
	// +optional
	UpdateStrategy *ClusterPoolUpdateStrategy `json:"updateStrategy,omitempty"`
	// Operations are run on a member at a point in its life, which waits for them. Those of one point run one after another,
	// in this order.
	// +optional
	Operations []ClusterPoolOperation `json:"operations,omitempty"`
	// Template is what each member is made from. A member is never changed to a new one: updateStrategy has it replaced.
	Template ClusterPoolTemplate `json:"template"`
}

// ClusterPoolOperationWhen is a point in the life of a member.
// +kubebuilder:validation:Enum=join;beforeUpdate;afterUpdate;beforeRemove
type ClusterPoolOperationWhen string

const (
	// PoolJoin is when a member is connected and its blueprint healthy. It is not opened to Applications until it is over.
	PoolJoin ClusterPoolOperationWhen = "join"
	// PoolBeforeUpdate is when a member is about to be changed in place. It is not changed until it is over.
	PoolBeforeUpdate ClusterPoolOperationWhen = "beforeUpdate"
	// PoolAfterUpdate is when a member was changed in place, and is healthy. The next member waits until it is over.
	PoolAfterUpdate ClusterPoolOperationWhen = "afterUpdate"
	// PoolBeforeRemove is when a member is to go. It stays, open to Applications, until it is over.
	PoolBeforeRemove ClusterPoolOperationWhen = "beforeRemove"
)

// ClusterPoolOperation is an Operation run on a member.
type ClusterPoolOperation struct {
	// When is the point that waits for it.
	When ClusterPoolOperationWhen `json:"when"`
	// Template is an OperationTemplate with attach.scope None and no hook, in the pool's namespace or vela-system.
	// +kubebuilder:validation:MinLength=1
	Template string `json:"template"`
	// ServiceAccountName is the ServiceAccount, in the pool's namespace, that creates the Operation and is its invoker. It
	// needs what a person doing so would. Whoever sets it has to hold use on it, and invoke on the template.
	// +kubebuilder:validation:MinLength=1
	ServiceAccountName string `json:"serviceAccountName"`
	// Parameters are the template's. They may read context.cluster (name, index, labels) and context.pool.name.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Parameters *runtime.RawExtension `json:"parameters,omitempty"`
	// Timeout is how long the Operation has to succeed. It is ended then, and the member waits for somebody to restart or
	// skip it. Left out, it has as long as it takes.
	// +optional
	// +kubebuilder:validation:XValidation:rule="duration(self) > duration('0s')",message="must be longer than 0s"
	Timeout *metav1.Duration `json:"timeout,omitempty"`
}

// ClusterPoolUpdateStrategyType is what a changed template does to the members made from another.
// +kubebuilder:validation:Enum=RollingUpdate;OnDelete
type ClusterPoolUpdateStrategyType string

const (
	// PoolRollingUpdate replaces them, a few at a time.
	PoolRollingUpdate ClusterPoolUpdateStrategyType = "RollingUpdate"
	// PoolOnDelete leaves them until they go for another reason, such as a workflow step that replaces them.
	PoolOnDelete ClusterPoolUpdateStrategyType = "OnDelete"
)

// ClusterPoolUpdateStrategy bounds how members are replaced. A new member counts as available once it is ready and the
// Applications that select it are healthy on it. While one is not, no more of the others go than maxUnavailable allows.
type ClusterPoolUpdateStrategy struct {
	// +optional
	// +kubebuilder:default=RollingUpdate
	Type ClusterPoolUpdateStrategyType `json:"type,omitempty"`
	// MaxSurge is how many clusters there may be past the pool's size, those on their way out included: a number, or a part
	// of the size such as 100%, rounded up.
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:XIntOrString
	// +kubebuilder:validation:Pattern=`^[0-9]+%$`
	MaxSurge *intstr.IntOrString `json:"maxSurge,omitempty"`
	// MaxUnavailable is how many fewer than the pool's size may be available: a number, or a part of the size, rounded down.
	// Where both this and maxSurge come to 0, this is 1.
	// +optional
	// +kubebuilder:default=0
	// +kubebuilder:validation:XIntOrString
	// +kubebuilder:validation:Pattern=`^[0-9]+%$`
	MaxUnavailable *intstr.IntOrString `json:"maxUnavailable,omitempty"`
}

// ClusterPoolAutoscaling sizes a pool as a HorizontalPodAutoscaler does a Deployment: for as many members as bring what
// is used, spread over them, to the target. Of several metrics, the one that asks for most counts.
// +kubebuilder:validation:XValidation:rule="self.minReplicas <= self.maxReplicas",message="minReplicas is more than maxReplicas"
type ClusterPoolAutoscaling struct {
	// +kubebuilder:validation:Minimum=1
	MinReplicas int32 `json:"minReplicas"`
	// +kubebuilder:validation:Minimum=1
	MaxReplicas int32 `json:"maxReplicas"`
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=8
	Metrics []ClusterPoolMetric `json:"metrics"`
	// ScaleUpAfter is how long more members have to be needed before any is added. 0s adds them at once.
	// +optional
	// +kubebuilder:default="30s"
	ScaleUpAfter *metav1.Duration `json:"scaleUpAfter,omitempty"`
	// ScaleDownAfter is how long fewer members have to be enough before one goes.
	// +optional
	// +kubebuilder:default="10m"
	ScaleDownAfter *metav1.Duration `json:"scaleDownAfter,omitempty"`
}

// ClusterPoolMetric is one measure of how busy the members are.
type ClusterPoolMetric struct {
	// +kubebuilder:validation:Enum=Utilization
	Type string `json:"type"`
	// +kubebuilder:validation:Enum=cpu;memory
	Resource string `json:"resource"`
	// Target is the percentage of a member to use.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	Target int32 `json:"target"`
	// MemberCapacity is how much a member has, as a quantity. What its Pods use is then measured against it. Without it
	// the member's nodes are measured, which for a virtual cluster are its host's.
	// +optional
	MemberCapacity string `json:"memberCapacity,omitempty"`
}

// ClusterPoolTemplate is what a member is made from. Its strings may hold CEL expressions, as $(context.cluster.name), over:
// the member's name, context.cluster.name; its number, context.cluster.index; the template's labels, context.cluster.labels;
// the pool's name, context.pool.name; and what the blueprint requires, context.requires.<name>.planes.<plane>.<output>, which
// a member keeps as it was when it was made. What reads context.shared.<name>.<output>, in spec.properties and
// spec.credential, or context.planes.<plane>.<output>, in spec.credential, is left for the member to work out, and to follow
// as it changes. Write $$( for a $( that is to stay.
// +kubebuilder:validation:XValidation:rule="self.spec.mode == 'provision' && has(self.spec.blueprintRef)",message="spec.mode has to be provision, with a blueprintRef: each cluster of a pool is made for it, by the Provision planes of its blueprint"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.provision) || self.spec.provision.deletionPolicy == 'delete'",message="spec.provision.deletionPolicy has to be delete: a pool leaves no clusters behind"
type ClusterPoolTemplate struct {
	// NamePrefix is what a member's name starts with: the pool's name, unless it is set. A dash and random characters
	// follow, so no name is used again. It may read what the rest of the template may, but for the member's name. It comes
	// to at most 40 characters: small letters, digits and dashes. A change is for the members made after it.
	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=256
	NamePrefix string `json:"namePrefix,omitempty"`
	// Labels are on the member's SpokeCluster from the start.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// PlacementLabels are on it only while Applications may be placed there: from when it is first ready until it goes.
	// An Application's topology, and a Tenant's destinations, should select by these.
	// +optional
	PlacementLabels map[string]string `json:"placementLabels,omitempty"`
	// Spec is the member's SpokeCluster, which makes its own cluster from the Provision planes of its blueprint.
	// provision may be left out: the cluster of a member that goes is always deleted.
	Spec SpokeClusterSpec `json:"spec"`
}

// ClusterPoolMemberPhase is how far a member is.
type ClusterPoolMemberPhase string

const (
	// PoolMemberCreating has its cluster made.
	PoolMemberCreating ClusterPoolMemberPhase = "Creating"
	// PoolMemberJoining connects, and has its blueprint set up.
	PoolMemberJoining ClusterPoolMemberPhase = "Joining"
	// PoolMemberReady may have Applications placed on it.
	PoolMemberReady ClusterPoolMemberPhase = "Ready"
	// PoolMemberNotReady was ready before.
	PoolMemberNotReady ClusterPoolMemberPhase = "NotReady"
	// PoolMemberLeaving goes, once Applications have left it.
	PoolMemberLeaving ClusterPoolMemberPhase = "Leaving"
)

// ClusterPoolMember is how one member stands.
type ClusterPoolMember struct {
	Name string `json:"name"`
	// Index is the member's number, which no other member has while anything is left of this one.
	// +optional
	Index *int32                 `json:"index,omitempty"`
	Phase ClusterPoolMemberPhase `json:"phase"`
	// Outdated says that it was made from another template than the pool has now.
	// +optional
	Outdated bool `json:"outdated,omitempty"`
	// +optional
	Message string `json:"message,omitempty"`
}

// ClusterPoolMetricStatus is what was last measured.
type ClusterPoolMetricStatus struct {
	Resource string `json:"resource"`
	// Average is the percentage of a member that is used, over the ready members.
	Average int32 `json:"average"`
	Target  int32 `json:"target"`
}

// ClusterPoolReplacement is a member that is to be replaced, and the blueprint revision that the new one starts on.
type ClusterPoolReplacement struct {
	Name     string `json:"name"`
	Revision string `json:"revision"`
}

// ClusterPoolStatus is how the pool stands.
type ClusterPoolStatus struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Replicas counts the members, less those that are leaving.
	// +kubebuilder:default=0
	Replicas int32 `json:"replicas"`
	// ReadyReplicas counts those that are ready.
	// +kubebuilder:default=0
	ReadyReplicas int32 `json:"readyReplicas"`
	// OutdatedReplicas counts, of the members, those made from another template than the pool has now.
	// +optional
	OutdatedReplicas int32 `json:"outdatedReplicas,omitempty"`
	// DesiredReplicas is how many there should be.
	// +kubebuilder:default=0
	DesiredReplicas int32 `json:"desiredReplicas"`
	// Replacing are the members that a rollout wants a new one for, which is not made yet.
	// +optional
	// +listType=map
	// +listMapKey=name
	Replacing []ClusterPoolReplacement `json:"replacing,omitempty"`
	// Selector picks the members' SpokeClusters.
	// +optional
	Selector string `json:"selector,omitempty"`
	// Metrics are what autoscaling went by last.
	// +optional
	Metrics []ClusterPoolMetricStatus `json:"metrics,omitempty"`
	// MoreSince is since when more members would have been needed.
	// +optional
	MoreSince *metav1.Time `json:"moreSince,omitempty"`
	// FewerSince is since when fewer members would have been enough.
	// +optional
	FewerSince *metav1.Time `json:"fewerSince,omitempty"`
	// LastScaleTime is when autoscaling last changed how many there should be.
	// +optional
	LastScaleTime *metav1.Time `json:"lastScaleTime,omitempty"`
	// Message says what holds the pool up.
	// +optional
	Message string `json:"message,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	Members []ClusterPoolMember `json:"members,omitempty"`
	// Requirements are what the template's blueprint requires. No member is made until all are met.
	// +optional
	// +listType=map
	// +listMapKey=revision
	// +listMapKey=name
	Requirements []SpokeClusterRequirement `json:"requirements,omitempty"`
}

// ClusterPool keeps a number of clusters made from one template, each a SpokeCluster. A member that goes is replaced.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.replicas,selectorpath=.status.selector
// +kubebuilder:printcolumn:name="DESIRED",type=integer,JSONPath=".status.desiredReplicas"
// +kubebuilder:printcolumn:name="CURRENT",type=integer,JSONPath=".status.replicas"
// +kubebuilder:printcolumn:name="READY",type=integer,JSONPath=".status.readyReplicas"
// +kubebuilder:printcolumn:name="OUTDATED",type=integer,JSONPath=".status.outdatedReplicas"
// +kubebuilder:printcolumn:name="USED%",type=string,JSONPath=".status.metrics[*].average"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
// +kubebuilder:validation:XValidation:rule="self.metadata.name.size() <= 40",message="a ClusterPool's name has at most 40 characters, since its members' names start with it"
type ClusterPool struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ClusterPoolSpec   `json:"spec,omitempty"`
	Status ClusterPoolStatus `json:"status,omitempty"`
}

// ClusterPoolList is a list of ClusterPools.
// +kubebuilder:object:root=true
type ClusterPoolList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterPool `json:"items"`
}

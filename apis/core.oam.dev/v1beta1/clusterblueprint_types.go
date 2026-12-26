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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// AnnotationHoldPlanesPrefix and a holder's name make an annotation that keeps planes on a SpokeCluster once its blueprint
// no longer has them. Its value is their names, separated by commas. A holder sets it before it uses a plane and takes it
// off when it is done.
const AnnotationHoldPlanesPrefix = "hold.plane.oam.dev/"

// ClusterPlaneOutput is a value read from what a plane made on a cluster, once the plane is healthy there.
type ClusterPlaneOutput struct {
	// +kubebuilder:validation:Pattern=`^[A-Za-z0-9]([-_A-Za-z0-9]*[A-Za-z0-9])?$`
	// +kubebuilder:validation:MaxLength=63
	Name      string                 `json:"name"`
	ValueFrom ClusterPlaneOutputFrom `json:"valueFrom"`
}

// ClusterPlaneOutputFrom is where an output is read. It is never a Secret: outputs are kept in status, for anyone who may
// read the SpokeCluster.
type ClusterPlaneOutputFrom struct {
	Component string `json:"component"`
	// Kind picks one of the component's objects. Without it the output is read from its workload.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self != 'Secret'",message="an output is kept in status, so it cannot come from a Secret"
	Kind string `json:"kind,omitempty"`
	// FieldPath is a JSONPath in the object, such as status.loadBalancer.ingress[0].ip.
	// +kubebuilder:validation:MinLength=1
	FieldPath string `json:"fieldPath"`
}

// ClusterPlaneSource is something outside the plane that it reads, through a SourceDefinition.
type ClusterPlaneSource struct {
	// Name is what it is read by, so it has no hyphen, which an expression takes for a minus.
	// +kubebuilder:validation:Pattern=`^[A-Za-z_][A-Za-z0-9_]*$`
	// +kubebuilder:validation:MaxLength=63
	Name string `json:"name"`
	// Type is the SourceDefinition. Publishing the plane keeps the version that it has then, where it has one.
	// +kubebuilder:validation:MinLength=1
	Type string `json:"type"`
	// Properties may read what a component's may, and $(source.<name>.<field>) of another source.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
	// AutoUpdate applies a changed value to each cluster as soon as it is seen. Without it a cluster keeps the value it read
	// when what it is sent last changed, until that changes again.
	// +optional
	AutoUpdate bool `json:"autoUpdate,omitempty"`
}

// ClusterPlaneTriggerSourceType is what kind of thing fires a trigger.
// +kubebuilder:validation:Enum=cronjob;resource-watcher
type ClusterPlaneTriggerSourceType string

const (
	// PlaneTriggerSchedule fires on a schedule.
	PlaneTriggerSchedule ClusterPlaneTriggerSourceType = "cronjob"
	// PlaneTriggerResource fires when an object on the hub, in the plane's namespace, changes.
	PlaneTriggerResource ClusterPlaneTriggerSourceType = "resource-watcher"
)

// ClusterPlaneTriggerSource is what fires a trigger.
type ClusterPlaneTriggerSource struct {
	Type ClusterPlaneTriggerSourceType `json:"type"`
	// Properties are schedule and timeZone for a cronjob, and apiVersion, kind, name, matchingLabels and events for a
	// resource-watcher, which can't watch Secrets and fires once an object has been quiet for 10 seconds. They may read what a
	// component's may, other than sources.
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties"`
}

// ClusterPlaneTriggerOperation is the Operation a trigger starts.
type ClusterPlaneTriggerOperation struct {
	// Template is an OperationTemplate with attach.scope None, in the plane's namespace or vela-system.
	// +kubebuilder:validation:MinLength=1
	Template string `json:"template"`
	// ServiceAccountName is the ServiceAccount, in the plane's namespace, that creates the Operation and is its invoker. It
	// needs what a person doing so would. Whoever publishes the plane has to hold use on it, and invoke on the template.
	// +kubebuilder:validation:MinLength=1
	ServiceAccountName string `json:"serviceAccountName"`
	// Parameters are the template's. They may read what a component's properties may, other than sources, since the Operation
	// keeps them as they are.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Parameters *runtime.RawExtension `json:"parameters,omitempty"`
}

// ClusterPlaneTrigger starts an Operation on a cluster when its source fires, unless the last one it started there has still
// to finish.
type ClusterPlaneTrigger struct {
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=63
	Name   string                    `json:"name"`
	Source ClusterPlaneTriggerSource `json:"source"`
	// Filter is a CUE expression, or a CEL one written $( ), over the event, such as context.data.status.phase == "Ready".
	// The trigger fires where it is true. Without one it fires on every event.
	// +optional
	Filter string `json:"filter,omitempty"`
	// Cooldown is how long after it fired the trigger ignores events.
	// +optional
	Cooldown *metav1.Duration `json:"cooldown,omitempty"`
	// Operation is what it starts.
	Operation ClusterPlaneTriggerOperation `json:"operation"`
}

// ClusterPlaneSpec is one team's piece of what a cluster is made of.
type ClusterPlaneSpec struct {
	// +optional
	Description string `json:"description,omitempty"`
	// Stage is where the components go, and when. With provision that is the hub, before there is a cluster, to make it. With
	// deploy, or none, it is the cluster, once that is connected. It is the same in every version of a plane.
	// +optional
	Stage ClusterPlaneStage `json:"stage,omitempty"`
	// InPlace says which changes to a Provision plane an existing cluster can take. Any other needs a new cluster. It can't be
	// set on a Deploy plane, whose changes are always made on the cluster.
	// +optional
	InPlace *ClusterPlaneInPlace `json:"inPlace,omitempty"`
	// Requirements are what the cluster has to be for the plane, or the hub for a Provision plane.
	// +optional
	Requirements *ClusterPlaneRequirements `json:"requirements,omitempty"`

	// Namespace is where what names no namespace goes. It is made on the cluster if it is not there.
	// +optional
	// +kubebuilder:default=vela-system
	Namespace string `json:"namespace,omitempty"`
	// Parameter is CUE, as a definition's parameter, and all that a blueprint's values may set.
	// +optional
	Parameter string `json:"parameter,omitempty"`
	// Sources are read on the hub, with KubeVela's own access, for each cluster. Components read them as
	// $(source.<name>.<field>).
	// +optional
	// +listType=map
	// +listMapKey=name
	Sources []ClusterPlaneSource `json:"sources,omitempty"`
	// Components are set up in dependsOn order. Their properties may read $(parameter.<name>), $(context.cluster.name),
	// $(context.cluster.labels.<label>), $(context.planes.<plane>.<output>), of a plane this one depends on, and
	// $(context.requires.<name>.planes.<plane>.<output>), of what the blueprint requires. What a cluster
	// shares with others comes in by a parameter.
	// A TenantPlane among a k8s-objects component's objects goes to the hub instead, once, when this plane is published, for
	// TenantBlueprints to name. It is taken as it is written.
	// +kubebuilder:validation:MinItems=1
	Components []common.ApplicationComponent `json:"components"`
	// Policies are an Application's, for all of the plane's components. A topology is refused: a plane goes where its
	// blueprint is used.
	// +optional
	Policies []AppPolicy `json:"policies,omitempty"`
	// Workflow is an Application's, run for each cluster when what it is sent changes. A deploy or apply-component step goes
	// to the cluster. Without a workflow each component is set up as soon as those it depends on are healthy.
	// +optional
	Workflow *Workflow `json:"workflow,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	Outputs []ClusterPlaneOutput `json:"outputs,omitempty"`
	// Triggers start Operations on each cluster that was sent the plane, for as long as it has it.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=16
	Triggers []ClusterPlaneTrigger `json:"triggers,omitempty"`
}

// ClusterPlaneInPlace is what can be changed of a Provision plane with the cluster staying.
type ClusterPlaneInPlace struct {
	// From are the versions of the plane, as a semver range such as ^1.2, that a cluster can be moved from to this one.
	// +optional
	From string `json:"from,omitempty"`

	// Parameters are those that can be given another value.
	// +optional
	// +listType=set
	Parameters []string `json:"parameters,omitempty"`
}

// ClusterPlaneStage is where a plane's components go, and when.
// +kubebuilder:validation:Enum=provision;deploy
type ClusterPlaneStage string

const (
	// ClusterPlaneProvision planes make the cluster, from the hub.
	ClusterPlaneProvision ClusterPlaneStage = "provision"
	// ClusterPlaneDeploy planes are set up on the cluster.
	ClusterPlaneDeploy ClusterPlaneStage = "deploy"
)

// StageOf is the stage of the plane, which is deploy where it doesn't say.
func (in *ClusterPlaneSpec) StageOf() ClusterPlaneStage {
	if in.Stage == "" {
		return ClusterPlaneDeploy
	}
	return in.Stage
}

// ClusterPlane is a template of what one team sets up on clusters, as part of a ClusterBlueprint. It sets nothing up itself:
// each cluster that is sent it has an Application, on the hub, that does.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="LATEST",type=string,JSONPath=".status.latestRevision"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ClusterPlane struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ClusterPlaneSpec         `json:"spec,omitempty"`
	Status v1alpha1.PublishedStatus `json:"status,omitempty"`
}

// ClusterPlaneList is a list of ClusterPlanes.
// +kubebuilder:object:root=true
type ClusterPlaneList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterPlane `json:"items"`
}

// ClusterPlaneRevisionSpec is a plane as published, each component, trait and source type at the version its
// definition had then, where it has one.
type ClusterPlaneRevisionSpec struct {
	Version string `json:"version"`
	// Hash is of the plane as it was written, to tell another spec under the same version.
	Hash  string           `json:"hash"`
	Plane ClusterPlaneSpec `json:"plane"`
}

// ClusterPlaneRevision is a published version of a ClusterPlane, which never changes.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={oam}
// +kubebuilder:validation:XValidation:rule="self.spec == oldSelf.spec",message="a published revision never changes: publish another version"
// +kubebuilder:printcolumn:name="VERSION",type=string,JSONPath=".spec.version"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ClusterPlaneRevision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec ClusterPlaneRevisionSpec `json:"spec,omitempty"`
}

// ClusterPlaneRevisionList is a list of ClusterPlaneRevisions.
// +kubebuilder:object:root=true
type ClusterPlaneRevisionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterPlaneRevision `json:"items"`
}

// ClusterBlueprintPlane is a plane in a blueprint.
type ClusterBlueprintPlane struct {
	// Name is what the blueprint, and the planes after this one, know it by.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=63
	Name string `json:"name"`
	// Ref names the ClusterPlane, in the blueprint's namespace, and its ClusterPlaneRevision. With no revision, publishing
	// the blueprint takes the newest there is.
	Ref BlueprintReference `json:"ref"`
	// DependsOn names planes of this blueprint that are healthy on a cluster before this one is set up there.
	// +optional
	DependsOn []string `json:"dependsOn,omitempty"`
	// Properties are for every cluster following the blueprint, over the plane's own defaults.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
}

// ClusterRequirementUse is how many clusters meet a requirement.
// +kubebuilder:validation:Enum=one;all
type ClusterRequirementUse string

const (
	// RequireOne asks for exactly one cluster.
	RequireOne ClusterRequirementUse = "one"
	// RequireAll takes every cluster there is, and asks for at least one.
	RequireAll ClusterRequirementUse = "all"
)

// ClusterBlueprintRequirement is another cluster that one following the blueprint cannot do without. A cluster is sent the
// blueprint once what it requires is there, connected, healthy, at a version in the range, and in no rollout.
type ClusterBlueprintRequirement struct {
	// Name is what the planes read it by. With use: one that is $(context.requires.<name>.planes.<plane>.<output>), and with
	// use: all $(context.requires.<name>) is a list of {cluster, planes}.
	// +kubebuilder:validation:Pattern=`^[A-Za-z_][A-Za-z0-9_]*$`
	// +kubebuilder:validation:MaxLength=63
	Name string `json:"name"`
	// Blueprint is the ClusterBlueprint, in this one's namespace, that the other cluster follows.
	// +kubebuilder:validation:MinLength=1
	Blueprint string `json:"blueprint"`
	// Version is the range its version has to be in, such as ^1.4.0 or >=1.4.0 <3.0.0.
	// +kubebuilder:validation:MinLength=1
	Version string `json:"version"`
	// SameLabels are the labels whose values both clusters have to share, such as region. A cluster that lacks one of them is
	// sent nothing.
	// +optional
	// +listType=set
	// +kubebuilder:validation:MaxItems=16
	SameLabels []string `json:"sameLabels,omitempty"`
	// Use is one where exactly one cluster has to match, and all where every one that does is used.
	// +optional
	// +kubebuilder:default=one
	Use ClusterRequirementUse `json:"use,omitempty"`
}

// ClusterBlueprintSpec is the planes a cluster is made of.
type ClusterBlueprintSpec struct {
	// +optional
	Description string `json:"description,omitempty"`
	// Planes with no order between them are set up at once. A blueprint with none sets nothing up.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=64
	Planes []ClusterBlueprintPlane `json:"planes,omitempty"`
	// Requires are the other clusters that one following this blueprint cannot do without.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=16
	Requires []ClusterBlueprintRequirement `json:"requires,omitempty"`
	// Requirements are what the cluster has to be. What the Deploy planes need counts too, and the highest version is taken.
	// +optional
	Requirements *ClusterPlaneRequirements `json:"requirements,omitempty"`
}

// ClusterBlueprint is what the SpokeClusters that follow it are made of. It sets nothing up itself.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="LATEST",type=string,JSONPath=".status.latestRevision"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ClusterBlueprint struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ClusterBlueprintSpec     `json:"spec,omitempty"`
	Status v1alpha1.PublishedStatus `json:"status,omitempty"`
}

// ClusterBlueprintList is a list of ClusterBlueprints.
// +kubebuilder:object:root=true
type ClusterBlueprintList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterBlueprint `json:"items"`
}

// ClusterBlueprintRevisionSpec is a blueprint as published, each plane at the revision it had then.
type ClusterBlueprintRevisionSpec struct {
	Version string `json:"version"`
	// Hash is of the blueprint as it was written, to tell another spec under the same version.
	Hash      string               `json:"hash"`
	Blueprint ClusterBlueprintSpec `json:"blueprint"`
}

// ClusterBlueprintRevision is a published version of a ClusterBlueprint, which never changes.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={oam}
// +kubebuilder:validation:XValidation:rule="self.spec == oldSelf.spec",message="a published revision never changes: publish another version"
// +kubebuilder:printcolumn:name="VERSION",type=string,JSONPath=".spec.version"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ClusterBlueprintRevision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec ClusterBlueprintRevisionSpec `json:"spec,omitempty"`
}

// ClusterBlueprintRevisionList is a list of ClusterBlueprintRevisions.
// +kubebuilder:object:root=true
type ClusterBlueprintRevisionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterBlueprintRevision `json:"items"`
}

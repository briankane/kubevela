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
	"k8s.io/apimachinery/pkg/types"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
)

const (
	// RollClustersStepType is the step type that moves clusters in a ClusterRollout.
	RollClustersStepType = "roll-clusters"
	// UndoRolloutStepType is the step type that puts them back. In a ClusterRollout of others it undoes those.
	UndoRolloutStepType = "undo-rollout"
	// ConditionRolloutSucceeded is Unknown until a ClusterRollout is over. Its reason is the phase.
	ConditionRolloutSucceeded = "Succeeded"
)

// ClusterRolloutWorkflow is how a rollout goes. A roll-clusters step moves clusters, and an undo-rollout step puts back
// those moved. The steps between them are any that a workflow has: suspend waits for somebody to resume the rollout. In a
// rollout with no targetBlueprint, a step may start other rollouts, as start-cluster-rollout does, but none moves clusters.
type ClusterRolloutWorkflow struct {
	// Steps run in order.
	// +kubebuilder:validation:MinItems=1
	Steps []wfv1alpha1.WorkflowStep `json:"steps"`
}

// ClusterRolloutStrategySpec is a way to roll out that ClusterRollouts share.
type ClusterRolloutStrategySpec struct {
	// +optional
	Description string `json:"description,omitempty"`
	// Workflow is taken by each ClusterRollout as it starts. A change is for those that start after it.
	Workflow ClusterRolloutWorkflow `json:"workflow"`
}

// ClusterRolloutStrategy is a way to roll out a ClusterBlueprint, for the ClusterRollouts of its namespace.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={oam}
// +kubebuilder:printcolumn:name="DESCRIPTION",type=string,JSONPath=".spec.description"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ClusterRolloutStrategy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec ClusterRolloutStrategySpec `json:"spec"`
}

// ClusterRolloutStrategyList is a list of ClusterRolloutStrategy.
// +kubebuilder:object:root=true
type ClusterRolloutStrategyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterRolloutStrategy `json:"items"`
}

// ClusterRolloutTarget is what the clusters are moved to.
type ClusterRolloutTarget struct {
	// Name is the ClusterBlueprint, in the rollout's namespace.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Revision is one of its ClusterBlueprintRevisions. Left out, it is the newest published when the rollout starts.
	// +optional
	Revision string `json:"revision,omitempty"`
}

// ClusterRolloutStrategyReference names a ClusterRolloutStrategy in the rollout's namespace.
type ClusterRolloutStrategyReference struct {
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// ClusterRolloutInvoker is who created a ClusterRollout.
type ClusterRolloutInvoker struct {
	User string `json:"user"`
	// +optional
	Groups []string `json:"groups,omitempty"`
	// Person is who opened the session, where User is a role they assumed, whose holders share it. KubeVela writes it.
	// +optional
	Person string `json:"person,omitempty"`
}

// ClusterRolloutSpec is what to roll out, to which clusters, and how. Only paused may change. With no targetBlueprint it
// moves nothing itself, and its steps may start others that do.
// +kubebuilder:validation:XValidation:rule="has(self.targetBlueprint) || has(self.strategyRef) || has(self.workflow)",message="set targetBlueprint, or a strategyRef or workflow whose steps start other rollouts"
// +kubebuilder:validation:XValidation:rule="!(has(self.targetBlueprint) && has(self.targetBlueprints))",message="set targetBlueprint or targetBlueprints, not both"
// +kubebuilder:validation:XValidation:rule="has(self.targetBlueprint) || !has(self.clusterSelector)",message="clusterSelector picks clusters of targetBlueprint, which is not set"
// +kubebuilder:validation:XValidation:rule="!(has(self.strategyRef) && has(self.workflow))",message="set strategyRef or workflow, not both"
type ClusterRolloutSpec struct {
	// TargetBlueprint is what the clusters that follow this ClusterBlueprint are moved to. One whose blueprintRef names a
	// revision is passed over. Left out, the rollout moves no cluster itself.
	// +optional
	TargetBlueprint *ClusterRolloutTarget `json:"targetBlueprint,omitempty"`
	// TargetBlueprints are what the rollouts that the steps start are for, one or more for each of these, and none for any
	// other. A step that would start one of another blueprint starts nothing, and the rollout fails where a blueprint here
	// had none started by the end. Another rollout that lists one of them waits until this one is over. Left out, the steps
	// start rollouts of whatever they say.
	// +optional
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +listType=map
	// +listMapKey=name
	TargetBlueprints []ClusterRolloutTarget `json:"targetBlueprints,omitempty"`
	// ClusterSelector picks some of them. Left out, it is all of them.
	// +optional
	ClusterSelector *metav1.LabelSelector `json:"clusterSelector,omitempty"`
	// StrategyRef has the rollout go as a ClusterRolloutStrategy says. With neither this nor workflow, every cluster is
	// moved at once, and those moved are put back if one is not healthy in time.
	// +optional
	StrategyRef *ClusterRolloutStrategyReference `json:"strategyRef,omitempty"`
	// Workflow is how this rollout alone goes.
	// +optional
	Workflow *ClusterRolloutWorkflow `json:"workflow,omitempty"`
	// Paused keeps the rollout from doing more. Clusters already moved carry on.
	// +optional
	Paused bool `json:"paused,omitempty"`
	// BreakRequirements lets the rollout, and those it starts, take a cluster out of the versions that other clusters require
	// of it. Without it such a rollout is refused. What was broken is in status.
	// +optional
	BreakRequirements bool `json:"breakRequirements,omitempty"`
	// Invoker is who created the rollout, who has to be allowed to update every cluster it moves. KubeVela writes it.
	// +optional
	Invoker *ClusterRolloutInvoker `json:"invoker,omitempty"`
}

// ClusterRolloutPhase is how far a rollout is.
type ClusterRolloutPhase string

const (
	// RolloutPending waits to start, while another rollout has one of the clusters.
	RolloutPending ClusterRolloutPhase = "Pending"
	// RolloutProgressing runs its steps.
	RolloutProgressing ClusterRolloutPhase = "Progressing"
	// RolloutPaused waits for somebody: spec.paused is set, or a step is suspended.
	RolloutPaused ClusterRolloutPhase = "Paused"
	// RolloutRollingBack was over, and is being undone by the rollout that started it.
	RolloutRollingBack ClusterRolloutPhase = "RollingBack"
	// RolloutSucceeded has done its steps.
	RolloutSucceeded ClusterRolloutPhase = "Succeeded"
	// RolloutFailed did not, and what it moved was not all put back.
	RolloutFailed ClusterRolloutPhase = "Failed"
	// RolloutRolledBack put back whatever it moved.
	RolloutRolledBack ClusterRolloutPhase = "RolledBack"
)

// ClusterRolloutClusterStatus is how one cluster of a rollout stands.
type ClusterRolloutClusterStatus string

const (
	// RolloutClusterWaiting has not been moved.
	RolloutClusterWaiting ClusterRolloutClusterStatus = "Waiting"
	// RolloutClusterMoving is not healthy yet on the revision it was moved, or put back, to.
	RolloutClusterMoving ClusterRolloutClusterStatus = "Moving"
	// RolloutClusterMoved was healthy on it.
	RolloutClusterMoved ClusterRolloutClusterStatus = "Moved"
	// RolloutClusterFailed was not in time, or could not be moved.
	RolloutClusterFailed ClusterRolloutClusterStatus = "Failed"
	// RolloutClusterPassedOver was detached, pinned or given another blueprint before it was moved, or would have to be replaced
	// and can't be.
	RolloutClusterPassedOver ClusterRolloutClusterStatus = "PassedOver"
)

// ClusterRolloutCluster is one cluster of a rollout, as the rollout last saw it.
type ClusterRolloutCluster struct {
	Name string `json:"name"`
	// UID tells it from a cluster that joined later by its name.
	UID types.UID `json:"uid"`
	// Step is the step that has it. None has it yet where this is empty.
	// +optional
	Step string `json:"step,omitempty"`
	// From is the revision it was on, which it is put back to.
	// +optional
	From string `json:"from,omitempty"`
	To   string `json:"to"`
	// MovedAt is when it was moved or, once putBack, when it was put back.
	// +optional
	MovedAt *metav1.Time `json:"movedAt,omitempty"`
	// HeldSince is since when what its new revision requires has kept it from being moved.
	// +optional
	HeldSince *metav1.Time `json:"heldSince,omitempty"`
	// HealthySince is since when it has been seen healthy on the revision it was last moved to.
	// +optional
	HealthySince *metav1.Time `json:"healthySince,omitempty"`
	// +optional
	PutBack bool `json:"putBack,omitempty"`
	// Replace is whether its pool makes a new cluster for it, since it can't be updated in place.
	// +optional
	Replace bool `json:"replace,omitempty"`
	// Replacement is the cluster that stands for it now.
	// +optional
	Replacement string `json:"replacement,omitempty"`
	// +optional
	ReplacementUID types.UID `json:"replacementUID,omitempty"`

	Status ClusterRolloutClusterStatus `json:"status"`
	// +optional
	Message string `json:"message,omitempty"`
}

// ClusterRolloutCounts counts the clusters of a rollout by how they stand.
type ClusterRolloutCounts struct {
	Total int32 `json:"total"`
	// Updated are healthy on the new revision.
	Updated int32 `json:"updated"`
	// PutBack were put back.
	PutBack int32 `json:"putBack"`
	Failed  int32 `json:"failed"`
}

// ClusterRolloutStepDefinition is the DefinitionRevision a step type stands for throughout a rollout.
type ClusterRolloutStepDefinition struct {
	// Type as the step writes it.
	Type string `json:"type"`
	// Namespace of the DefinitionRevision.
	Namespace string `json:"namespace"`
	// Revision is the DefinitionRevision's name.
	Revision string `json:"revision"`
}

// ClusterRolloutAction is what somebody may ask of a rollout.
// +kubebuilder:validation:Enum=Resume;Terminate
type ClusterRolloutAction string

const (
	// RolloutResume lets a suspended step go on.
	RolloutResume ClusterRolloutAction = "Resume"
	// RolloutTerminate ends the rollout, and leaves each cluster as it is.
	RolloutTerminate ClusterRolloutAction = "Terminate"
)

// ClusterRolloutRequest is something asked of a rollout.
type ClusterRolloutRequest struct {
	Action ClusterRolloutAction `json:"action"`
	// Step to resume. Left out, it is every one that is suspended.
	// +optional
	Step string `json:"step,omitempty"`
	// By is who asked. KubeVela writes it.
	// +optional
	By string `json:"by,omitempty"`
	// Person is who opened the session, where By is a role they assumed, whose holders share it. KubeVela writes it.
	// +optional
	Person string `json:"person,omitempty"`
	// Time is when they did. KubeVela writes it.
	// +optional
	Time *metav1.Time `json:"time,omitempty"`
}

// ClusterRolloutParent is the ClusterRollout that started another.
type ClusterRolloutParent struct {
	Name string    `json:"name"`
	UID  types.UID `json:"uid"`
	// Step of it that did.
	Step string `json:"step"`
}

// ClusterRolloutChild is a ClusterRollout that a step of another started, as that last saw it.
type ClusterRolloutChild struct {
	// Name of the ClusterRollout.
	Name string `json:"name"`
	// Step that started it. One step may start several.
	Step string `json:"step"`
	// UID is empty for the moment between this being written and the ClusterRollout being created.
	// +optional
	UID       types.UID `json:"uid,omitempty"`
	Blueprint string    `json:"blueprint"`
	// Revision is what it moves clusters to: the one in status.targetBlueprints, or else settled as it was started.
	Revision string `json:"revision"`
	// Strategy is the ClusterRolloutStrategy it goes by, if any.
	// +optional
	Strategy string `json:"strategy,omitempty"`
	// Phase is empty for as long as uid is.
	// +optional
	Phase ClusterRolloutPhase `json:"phase,omitempty"`
	// +optional
	Message string `json:"message,omitempty"`
	// +optional
	Counts *ClusterRolloutCounts `json:"counts,omitempty"`
	// +optional
	StartTime *metav1.Time `json:"startTime,omitempty"`
	// +optional
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`
}

// ClusterRolloutUndo is how far the rollout that started another is with undoing it.
type ClusterRolloutUndo struct {
	// Step is the undo-rollout step that does it.
	Step      string      `json:"step"`
	StartTime metav1.Time `json:"startTime"`
	// +optional
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`
}

// ClusterRolloutBrokenRequirement is a requirement of another cluster that a rollout was let break.
type ClusterRolloutBrokenRequirement struct {
	// Cluster is the one that was moved, and Revision what to.
	Cluster  string `json:"cluster"`
	Revision string `json:"revision"`
	// RequiredBy is the cluster that requires it, by the entry of its blueprint called Name.
	RequiredBy string `json:"requiredBy"`
	Name       string `json:"name"`
	// Version is the range the entry asks for.
	Version string `json:"version"`
}

// ClusterRolloutStatus is how a rollout stands. Only request may be written by anybody but KubeVela.
type ClusterRolloutStatus struct {
	// +optional
	Phase ClusterRolloutPhase `json:"phase,omitempty"`
	// Message says what it waits for, why it failed, or what it came to.
	// +optional
	Message string `json:"message,omitempty"`
	// WaitsFor are the rollouts that it waits for, by name, while nothing else keeps it from starting. Of those that wait for
	// the same clusters or blueprints the oldest starts first.
	// +optional
	WaitsFor []string `json:"waitsFor,omitempty"`
	// TargetRevision is what the clusters are moved to, settled when the rollout started.
	// +optional
	TargetRevision string `json:"targetRevision,omitempty"`
	// TargetBlueprints are those of the spec, each with the revision it was settled at when the rollout started. One that no
	// child is of is still to come.
	// +optional
	// +listType=map
	// +listMapKey=name
	TargetBlueprints []ClusterRolloutTarget `json:"targetBlueprints,omitempty"`
	// Steps are those it runs, as they were when it started.
	// +optional
	Steps []wfv1alpha1.WorkflowStep `json:"steps,omitempty"`
	// StepDefinitions are what the types of its steps stood for then.
	// +optional
	StepDefinitions []ClusterRolloutStepDefinition `json:"stepDefinitions,omitempty"`
	// Workflow is how far the steps are.
	// +optional
	Workflow *workflowv1alpha1.WorkflowRunStatus `json:"workflow,omitempty"`
	// Counts are of its clusters or, in a rollout of others, of all of theirs.
	// +optional
	Counts *ClusterRolloutCounts `json:"counts,omitempty"`
	// Clusters are those it had when it started.
	// +optional
	// +listType=map
	// +listMapKey=name
	Clusters []ClusterRolloutCluster `json:"clusters,omitempty"`
	// Children are the rollouts that its steps started, the first first.
	// +optional
	// +listType=map
	// +listMapKey=name
	Children []ClusterRolloutChild `json:"children,omitempty"`
	// Parent is the rollout that started this one. The clusters of this one stay its own until that is over.
	// +optional
	Parent *ClusterRolloutParent `json:"parent,omitempty"`
	// Undo is set once the parent undoes it.
	// +optional
	Undo *ClusterRolloutUndo `json:"undo,omitempty"`
	// BrokenRequirements are what spec.breakRequirements let it break.
	// +optional
	BrokenRequirements []ClusterRolloutBrokenRequirement `json:"brokenRequirements,omitempty"`
	// Request is what somebody asked of it, which KubeVela clears once done.
	// +optional
	Request *ClusterRolloutRequest `json:"request,omitempty"`
	// Requests are those that were done, oldest first.
	// +optional
	Requests []ClusterRolloutRequest `json:"requests,omitempty"`
	// +optional
	StartTime *metav1.Time `json:"startTime,omitempty"`
	// +optional
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// ClusterRollout moves the SpokeClusters that follow a ClusterBlueprint to one of its revisions, once, or starts other
// ClusterRollouts that do, one after another. It stays as the record of that. Deleting it frees the clusters it has for
// other rollouts, and leaves each on the revision it is on.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="REVISION",type=string,JSONPath=".status.targetRevision"
// +kubebuilder:printcolumn:name="PHASE",type=string,JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="UPDATED",type=integer,JSONPath=".status.counts.updated"
// +kubebuilder:printcolumn:name="TOTAL",type=integer,JSONPath=".status.counts.total"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="MESSAGE",type=string,JSONPath=".status.message",priority=1
type ClusterRollout struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ClusterRolloutSpec   `json:"spec"`
	Status ClusterRolloutStatus `json:"status,omitempty"`
}

// Over reports whether the rollout has ended.
func (in *ClusterRollout) Over() bool {
	return in.Status.Phase == RolloutSucceeded || in.Status.Phase == RolloutFailed || in.Status.Phase == RolloutRolledBack
}

// ClusterRolloutList is a list of ClusterRollout.
// +kubebuilder:object:root=true
type ClusterRolloutList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterRollout `json:"items"`
}

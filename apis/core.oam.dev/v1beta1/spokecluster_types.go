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
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
)

// SpokeClusterMode is the lifecycle mode of a SpokeCluster.
type SpokeClusterMode string

const (
	// SpokeClusterModeConnect attaches and observes an existing cluster.
	SpokeClusterModeConnect SpokeClusterMode = "connect"
	// SpokeClusterModeProvision creates the cluster from a blueprint.
	SpokeClusterModeProvision SpokeClusterMode = "provision"
	// SpokeClusterModeAdopt imports an externally provisioned cluster.
	SpokeClusterModeAdopt SpokeClusterMode = "adopt"
)

// CredentialType keys the discriminated credential union.
type CredentialType string

const (
	// CredentialTypeKubeconfig connects via a kubeconfig held in a Secret.
	CredentialTypeKubeconfig CredentialType = "kubeconfig"
	// CredentialTypeCredentialProvider connects through a credential provider
	// that cluster-gateway calls on request. No credential is stored on the hub.
	CredentialTypeCredentialProvider CredentialType = "credentialProvider"
)

// ConnectionState is the observed connectivity state of the spoke.
type ConnectionState string

const (
	// ConnectionStateConnected means the hub reached the spoke API server.
	ConnectionStateConnected ConnectionState = "Connected"
	// ConnectionStateDisconnected means the last probe failed.
	ConnectionStateDisconnected ConnectionState = "Disconnected"
	// ConnectionStateUnknown means the spoke has not yet been probed.
	ConnectionStateUnknown ConnectionState = "Unknown"
)

// SpokeDeletionPolicy controls what happens to a connected spoke's registration
// when its SpokeCluster is deleted.
type SpokeDeletionPolicy string

const (
	// SpokeDeletionPolicyDetach removes the hub-side registration on delete.
	SpokeDeletionPolicyDetach SpokeDeletionPolicy = "detach"
	// SpokeDeletionPolicyOrphan leaves the registration in place on delete.
	SpokeDeletionPolicyOrphan SpokeDeletionPolicy = "orphan"
)

// SpokeCluster status condition types. Its own controller sets all but PlatformAccessReady; the constants live
// here so every consumer, controller, CLI and test alike, shares one spelling.
const (
	// SpokeClusterConditionRegistered is true once the hub-side registration exists.
	SpokeClusterConditionRegistered = "Registered"
	// SpokeClusterConditionCredentialValid is true once the credential materialized.
	SpokeClusterConditionCredentialValid = "CredentialValid"
	// SpokeClusterConditionConnected is true once the hub reached the spoke.
	SpokeClusterConditionConnected = "Connected"
	// SpokeClusterConditionInfoSynced is true once cluster inventory was discovered.
	SpokeClusterConditionInfoSynced = "InfoSynced"
	// SpokeClusterConditionPlatformAccessReady is true once the platform's people have on the spoke what the hub says they do.
	SpokeClusterConditionPlatformAccessReady = "PlatformAccessReady"
)

// SpokeClusterRemovalFinalizer is on a SpokeCluster that an OperationTemplate is for the removal of. vela-core takes it off once
// no Operation holds the removal, and until then the cluster stays connected, with all that is on it.
const SpokeClusterRemovalFinalizer = "cluster.oam.dev/removal"

// SpokeClusterAccessFinalizer is on a SpokeCluster while KubeVela keeps access for the platform's people on the spoke. Once the
// spoke is about to be detached its credential Secret says so (access.oam.dev/detaching), and what keeps the access takes it
// off and lets go of this. A minute later the spoke is detached whether it has or not. An orphaned spoke keeps the access.
const SpokeClusterAccessFinalizer = "access.oam.dev/cluster-access"

// SpokeClusterSpec is the desired state of a managed cluster on the hub.
type SpokeClusterSpec struct {
	// Mode is the cluster lifecycle mode. Defaults to connect when unset. It can't be changed.
	// +kubebuilder:validation:Enum=connect;provision;adopt
	// +kubebuilder:default=connect
	// +optional
	Mode SpokeClusterMode `json:"mode,omitempty"`

	// Credential is the hub-to-spoke connectivity credential, a discriminated
	// union keyed by type. It may read $(context.cluster.name), $(context.cluster.labels.<label>),
	// $(context.shared.<name>.<output>) and, in provision mode, $(context.planes.<plane>.<output>) of a Provision plane. The
	// hub connects once each of those has a value.
	Credential CredentialSpec `json:"credential"`

	// ProbeIntervalSeconds is how often the hub probes the spoke for reachability.
	// +optional
	// +kubebuilder:default=30
	// +kubebuilder:validation:Minimum=10
	// +kubebuilder:validation:Maximum=600
	ProbeIntervalSeconds int32 `json:"probeIntervalSeconds,omitempty"`

	// ProbeTimeoutSeconds is the per-probe timeout.
	// +optional
	// +kubebuilder:default=10
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=120
	ProbeTimeoutSeconds int32 `json:"probeTimeoutSeconds,omitempty"`

	// DeletionPolicy controls the fate of the hub-side registration on delete.
	// +optional
	// +kubebuilder:validation:Enum=detach;orphan
	// +kubebuilder:default=detach
	DeletionPolicy SpokeDeletionPolicy `json:"deletionPolicy,omitempty"`

	// InfraProvisioning references the shared cloud infrastructure the hub
	// reconciles against cloud APIs before the cluster is dispatched to (VPC,
	// IAM, DNS, and cluster creation when mode is provision).
	//
	// Phase 2 stub: defined so the schema is forward-compatible. No Phase 1
	// controller reconciles it. Rejected in connect mode by both the CRD's CEL
	// rules and the admission webhook, because provisioning infrastructure is
	// what mode: provision is for, and accepting the field would imply the hub
	// was going to act on it.
	// +optional
	InfraProvisioning *InfraProvisioning `json:"infraProvisioning,omitempty"`

	// BlueprintRef references the ClusterBlueprint, in the SpokeCluster's namespace,
	// that the cluster is made of. With no revision the cluster starts on the newest
	// published, and rollouts move it from there: status.assignedBlueprint says which
	// it is on. With a revision it is pinned to that, and rollouts pass it over.
	// Taking the reference away removes what its planes made.
	// +optional
	BlueprintRef *BlueprintReference `json:"blueprintRef,omitempty"`

	// Provision is how the cluster is made. It is for provision mode, which needs it.
	// +optional
	Provision *SpokeClusterProvision `json:"provision,omitempty"`

	// Properties are for the planes' parameters, by the plane's name in the blueprint, over the blueprint's own. They may read
	// $(context.cluster.name), $(context.cluster.labels.<label>) and $(context.shared.<name>.<output>). A change to them is
	// applied at once.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Type=object
	Properties *runtime.RawExtension `json:"properties,omitempty"`

	// Shared is the SharedInfrastructure that the cluster uses, by the name that Properties and the blueprint's own read it
	// by. The cluster is sent nothing until all of it is healthy, and none of it can be deleted before the cluster.
	// +optional
	Shared map[string]SharedInfrastructureReference `json:"shared,omitempty"`

	// RolloutStrategyRef is accepted and not used: a ClusterRollout names the ClusterRolloutStrategy it goes by.
	// +optional
	RolloutStrategyRef *BlueprintReference `json:"rolloutStrategyRef,omitempty"`
}

// SpokeClusterProvision is how a cluster that KubeVela makes is made. What makes it is the Provision planes of its blueprint.
type SpokeClusterProvision struct {
	// DeletionPolicy is what becomes of the real cluster when its SpokeCluster is deleted.
	DeletionPolicy ProvisionDeletionPolicy `json:"deletionPolicy"`
}

// ProvisionDeletionPolicy is what becomes of a cluster that KubeVela made.
// +kubebuilder:validation:Enum=delete;orphan
type ProvisionDeletionPolicy string

const (
	// ProvisionDeletionPolicyDelete destroys the cluster, with everything on it.
	ProvisionDeletionPolicyDelete ProvisionDeletionPolicy = "delete"
	// ProvisionDeletionPolicyOrphan leaves the cluster running, and forgets it.
	ProvisionDeletionPolicyOrphan ProvisionDeletionPolicy = "orphan"
)

// TakesDown is whether the real cluster goes with the SpokeCluster.
func (in *SpokeCluster) TakesDown() bool {
	return in.Spec.Mode == SpokeClusterModeProvision && in.Spec.Provision != nil && in.Spec.Provision.DeletionPolicy == ProvisionDeletionPolicyDelete
}

// InfraProvisioning is the hub-reconciled shared cloud infrastructure for a
// SpokeCluster. It is applied on the hub against cloud APIs before any blueprint
// is dispatched to the spoke, and shared outputs are consumed by every
// SpokeCluster that references the same blueprint.
//
// Phase 2 stub: only the blueprint reference is modeled; provisioning behaviour
// and shared-output consumption arrive with the dispatch controller.
type InfraProvisioning struct {
	// BlueprintRef references the ClusterBlueprint that describes the shared
	// infrastructure to reconcile on the hub.
	// +optional
	BlueprintRef *BlueprintReference `json:"blueprintRef,omitempty"`
}

// BlueprintReference points at a KubeVela cluster-infrastructure object by name
// and an optional immutable revision. Blueprints are immutable once published,
// so revision pins an exact version to dispatch; leaving it empty tracks the
// object by name. It is the shared reference shape for the Phase 2 dispatch and
// rollout fields (blueprintRef, rolloutStrategyRef, and the blueprint references
// on Cluster), so a name-only consumer just omits revision.
type BlueprintReference struct {
	// Name of the referenced object.
	Name string `json:"name"`

	// Revision pins an immutable revision of the referenced object.
	// +optional
	Revision string `json:"revision,omitempty"`
}

// CredentialSpec is a discriminated union of hub-to-spoke credentials keyed by
// Type. Exactly one arm must be set.
//
// The union is enforced here, in the schema, as well as in the validating
// webhook. That is deliberate rather than redundant: the webhook can be turned
// off, and an install where vela-cluster-core manages the webhook certificate
// admits with failurePolicy Ignore until its webhook server serves, so without these rules a spec whose arm does not
// match its type is stored and only reported later by the controller as SpecInvalid, which
// makes kubectl apply look like it succeeded. Each rule names the arm the type
// requires and forbids the other in one expression, so a mismatched or missing
// arm is one error rather than several.
// +kubebuilder:validation:XValidation:rule="self.type != 'kubeconfig' || (has(self.kubeconfig) && !has(self.credentialProvider))",message="when type is 'kubeconfig', the kubeconfig arm is required and credentialProvider must not be set"
// +kubebuilder:validation:XValidation:rule="self.type != 'credentialProvider' || (has(self.credentialProvider) && !has(self.kubeconfig))",message="when type is 'credentialProvider', the credentialProvider arm is required and kubeconfig must not be set"
type CredentialSpec struct {
	// Type selects the credential arm.
	// +kubebuilder:validation:Enum=kubeconfig;credentialProvider
	Type CredentialType `json:"type"`

	// Kubeconfig holds a reference to a kubeconfig Secret.
	// +optional
	Kubeconfig *KubeconfigCredential `json:"kubeconfig,omitempty"`

	// CredentialProvider names a credential provider and carries its config.
	// +optional
	CredentialProvider *CredentialProviderCredential `json:"credentialProvider,omitempty"`
}

// CredentialProviderCredential connects to a spoke through a credential
// provider: a pod that cluster-gateway asks for a credential when it proxies a
// request. The hub stores the provider name and the config, never a credential.
//
// The schema checks only the envelope. The config is checked against the
// schema in the provider's registration by the admission webhook, by
// cluster-gateway, and by the provider itself on every request.
// +kubebuilder:validation:XValidation:rule="self.name != 'kubeconfig'",message="kubeconfig is reserved and cannot be a credential provider name; use type kubeconfig instead"
type CredentialProviderCredential struct {
	// Name is the provider to use, for example aws. It is a DNS label; it is
	// valid when a provider with that name is registered with cluster-gateway.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name"`

	// Config is the provider's own configuration for this spoke. Its fields
	// are defined by the provider, not by this API. It is merged over the
	// configFrom sources, so a key set here wins.
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Type=object
	// +optional
	Config *runtime.RawExtension `json:"config,omitempty"`

	// ConfigFrom lists objects in the SpokeCluster's namespace whose values
	// hold provider config. They are merged in list order, then config is
	// merged over them. Each source is read on every admission and every
	// reconcile, so the list is bounded.
	// +kubebuilder:validation:MaxItems=16
	// +optional
	ConfigFrom []ConfigSource `json:"configFrom,omitempty"`
}

// ConfigSource is one source of provider config. Exactly one reference is set.
// +kubebuilder:validation:XValidation:rule="has(self.configMapRef) != has(self.secretRef)",message="exactly one of configMapRef and secretRef must be set"
type ConfigSource struct {
	// ConfigMapRef reads the config from a ConfigMap key.
	// +optional
	ConfigMapRef *ConfigKeyRef `json:"configMapRef,omitempty"`

	// SecretRef reads the config from a Secret key.
	// +optional
	SecretRef *ConfigKeyRef `json:"secretRef,omitempty"`
}

// ConfigKeyRef references a key of a ConfigMap or Secret in the SpokeCluster's
// namespace. The value under the key is a JSON or YAML object.
type ConfigKeyRef struct {
	// Name is the object name.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	Name string `json:"name"`

	// Key is the data key. Defaults to "config".
	// +kubebuilder:default=config
	// +kubebuilder:validation:MaxLength=253
	// +optional
	Key string `json:"key,omitempty"`
}

// KubeconfigCredential connects to the spoke via a kubeconfig held in a Secret.
type KubeconfigCredential struct {
	// SecretRef points at the Secret holding the kubeconfig.
	SecretRef SecretKeyRef `json:"secretRef"`
}

// SecretKeyRef references a key within a Secret.
type SecretKeyRef struct {
	// Name is the Secret name.
	Name string `json:"name"`

	// Namespace is the Secret namespace. If set, it must match the
	// SpokeCluster namespace. The admission webhook rejects any other
	// value. Omit it to use the SpokeCluster's namespace.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Key is the data key within the Secret. Defaults to "kubeconfig".
	// +optional
	Key string `json:"key,omitempty"`
}

// SpokeClusterStatus is the observed state of a managed cluster.
type SpokeClusterStatus struct {
	// ObservedGeneration is the most recent generation observed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Connection is the observed connectivity state.
	// +kubebuilder:validation:Enum=Connected;Disconnected;Unknown
	// +optional
	Connection ConnectionState `json:"connection,omitempty"`

	// Conditions is the list of standard Kubernetes conditions.
	// +optional
	// +patchMergeKey=type
	// +patchStrategy=merge
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`

	// ClusterInfo is the discovered inventory of the spoke.
	// +optional
	ClusterInfo *SpokeClusterInfo `json:"clusterInfo,omitempty"`

	// LastProbeTime is when the hub last wrote a probe observation into status.
	// Healthy passes refresh it at most every five minutes so the LAST PROBE
	// column stays recent without an etcd write on every probe interval.
	// Probe failures (Connected=False, ProbeFailed) update it on every observed
	// probe. Pre-probe failures (credential or register) flip connection via
	// markConnectionUnobserved without advancing LastProbeTime.
	// +optional
	LastProbeTime *metav1.Time `json:"lastProbeTime,omitempty"`

	// UnansweredSince is since when the spoke has not answered at all. One that refuses the hub has answered.
	// +optional
	UnansweredSince *metav1.Time `json:"unansweredSince,omitempty"`

	// Cloud is the spoke's control plane as the cloud sees it, for a provider
	// spoke. cluster-gateway shows the last DescribeCluster answer on the
	// ClusterGateway object, and the controller copies it here at each
	// inventory pass; it never calls the cloud itself. It is unset for a
	// kubeconfig spoke and until cluster-gateway has an answer to show.
	// +optional
	Cloud *SpokeClusterCloudStatus `json:"cloud,omitempty"`

	// AssignedBlueprint is the blueprint, and its revision, that the cluster is to be
	// on. A rollout changes the revision here, and never spec.blueprintRef.
	// +optional
	AssignedBlueprint *BlueprintReference `json:"assignedBlueprint,omitempty"`

	// DispatchedRevision is the blueprint revision the hub last dispatched to the
	// spoke. Health and planes are of this revision.
	// +optional
	DispatchedRevision string `json:"dispatchedRevision,omitempty"`

	// DispatchedAt is when the hub first dispatched that revision, since the spoke was last on another.
	// +optional
	DispatchedAt *metav1.Time `json:"dispatchedAt,omitempty"`

	// NeedsReplacement says what the cluster can't be given without a new one being made for it, which a pool does. The
	// cluster keeps what it has.
	// +optional
	NeedsReplacement string `json:"needsReplacement,omitempty"`

	// Health is the spoke's blueprint health, read from the spoke while connected.
	// The spoke never pushes it to the hub.
	// +optional
	Health *SpokeClusterHealth `json:"health,omitempty"`

	// Planes are the blueprint's planes on the spoke, each after those it depends
	// on, then any plane that has still to go.
	// +optional
	// +listType=map
	// +listMapKey=name
	Planes []SpokeClusterPlane `json:"planes,omitempty"`

	// PlaneRequest is what somebody asked of a plane, which KubeVela clears once done.
	// +optional
	PlaneRequest *ClusterPlaneRequest `json:"planeRequest,omitempty"`

	// PlaneRequests are the last that were done, oldest first.
	// +optional
	PlaneRequests []ClusterPlaneRequest `json:"planeRequests,omitempty"`

	// Rollout is the last ClusterRollout that had this cluster. Until that is over, and any it is part of, no other may
	// have it.
	// +optional
	Rollout *SpokeClusterRollout `json:"rollout,omitempty"`

	// Requirements are the other clusters that this one requires: first those of the revision it is on, then those of the
	// revision it is to go to.
	// +optional
	// +listType=map
	// +listMapKey=revision
	// +listMapKey=name
	Requirements []SpokeClusterRequirement `json:"requirements,omitempty"`

	// Shared is what spec.shared came to.
	// +optional
	// +listType=map
	// +listMapKey=name
	Shared []SharedInfrastructureUse `json:"shared,omitempty"`

	// Triggers are those of the planes it was sent, and when they fired last.
	// +optional
	// +listType=map
	// +listMapKey=plane
	// +listMapKey=name
	Triggers []SpokeClusterTrigger `json:"triggers,omitempty"`

	// PoolOperations are what its pool ran on it, for the last change of each kind. They outlast the Operations.
	// +optional
	// +listType=map
	// +listMapKey=operation
	PoolOperations []SpokeClusterPoolOperation `json:"poolOperations,omitempty"`
}

// PoolOperationResult is what came of an Operation that a pool ran.
type PoolOperationResult string

const (
	// PoolOperationRunning is one that has not finished, or that waits for an approval.
	PoolOperationRunning PoolOperationResult = "Running"
	// PoolOperationSucceeded is one that the pool no longer waits for.
	PoolOperationSucceeded PoolOperationResult = "Succeeded"
	// PoolOperationSkipped is one that somebody had the pool go on without.
	PoolOperationSkipped PoolOperationResult = "Skipped"
	// PoolOperationFailed is one that ended otherwise. The pool waits until it is restarted or skipped.
	PoolOperationFailed PoolOperationResult = "Failed"
	// PoolOperationRefused is one that could not be created. It is tried again.
	PoolOperationRefused PoolOperationResult = "Refused"
)

// SpokeClusterPoolOperation is an Operation that the cluster's pool ran on it.
type SpokeClusterPoolOperation struct {
	// Operation is its name.
	Operation string `json:"operation"`
	// When is the point that waits for it.
	When ClusterPoolOperationWhen `json:"when"`
	// For is the change it is for. Another change has its own.
	// +optional
	For string `json:"for,omitempty"`
	// Template it was made from.
	Template string `json:"template"`
	// Result is what came of it.
	Result PoolOperationResult `json:"result"`
	// Message says why, where it did not succeed.
	// +optional
	Message string `json:"message,omitempty"`
}

// AnnotationBreakRequirements set to "true" on a SpokeCluster lets it be detached, or given another blueprint or revision,
// although other clusters require it as it is.
const AnnotationBreakRequirements = "cluster.oam.dev/break-requirements"

// AnnotationDeleteData set to "true" on a SpokeCluster lets its cluster be deleted with the data on it.
const AnnotationDeleteData = "cluster.oam.dev/delete-data"

// AnnotationDisposableData set to "true" on a volume claim, or on a namespace for all of its claims, says that what is in it
// may go with the cluster.
const AnnotationDisposableData = "cluster.oam.dev/disposable-data"

// SpokeClusterRequirement is what one entry of a blueprint's requires came to for a cluster.
type SpokeClusterRequirement struct {
	// Name is the entry's.
	Name string `json:"name"`

	// Revision is the ClusterBlueprintRevision that has it. Where that is status.dispatchedRevision, the cluster runs on what
	// the requirement gave it, and keeps that whatever becomes of the other cluster.
	Revision string `json:"revision"`

	// Blueprint, Version and Use are as the entry has them.
	Blueprint string                `json:"blueprint"`
	Version   string                `json:"version"`
	Use       ClusterRequirementUse `json:"use"`

	// Clusters are those it was matched with. Where use is one there is more than one only while it is not settled which.
	// +optional
	// +listType=map
	// +listMapKey=name
	Clusters []SpokeRequiredCluster `json:"clusters,omitempty"`

	// Met is whether the clusters were all as the entry asks when they were last looked at.
	Met bool `json:"met"`

	// Message says why it is not met.
	// +optional
	Message string `json:"message,omitempty"`
}

// SpokeRequiredCluster is a cluster that another requires.
type SpokeRequiredCluster struct {
	// Name of its SpokeCluster, in the same namespace.
	Name string `json:"name"`

	// Revision is the ClusterBlueprintRevision it was last seen on.
	// +optional
	Revision string `json:"revision,omitempty"`

	// Planes are its planes' outputs as last read, of those planes that the cluster requiring it reads.
	// +optional
	// +listType=map
	// +listMapKey=name
	Planes []SpokeRequiredPlane `json:"planes,omitempty"`
}

// SpokeRequiredPlane is the outputs of a plane of a required cluster.
type SpokeRequiredPlane struct {
	Name string `json:"name"`
	// +optional
	Outputs map[string]string `json:"outputs,omitempty"`
}

// Assigned is the revision of the blueprint spec.blueprintRef names that the cluster is to be on, or "" where that is not
// settled yet.
func (in *SpokeCluster) Assigned() string {
	ref, at := in.Spec.BlueprintRef, in.Status.AssignedBlueprint
	switch {
	case ref == nil:
		return ""
	case ref.Revision != "":
		return ref.Revision
	case at == nil || at.Name != ref.Name:
		if from := in.Annotations[AnnotationPoolMemberStartsOn]; strings.HasPrefix(from, ref.Name+"-v") {
			return from
		}
		return ""
	}
	return at.Revision
}

// SpokeClusterRollout is a cluster's place in a rollout of a blueprint revision.
type SpokeClusterRollout struct {
	// Name of the ClusterRollout, in the cluster's namespace.
	Name string `json:"name"`
	// UID tells it from another of its name.
	UID types.UID `json:"uid"`
	// Step of it that moved the cluster.
	// +optional
	Step string `json:"step,omitempty"`
	// From is the revision it was on, which it goes back to if the rollout is undone.
	// +optional
	From string `json:"from,omitempty"`
	// To is the revision being rolled out.
	To string `json:"to"`
	// MovedAt is when it was moved to To or, once PutBack, back to From.
	// +optional
	MovedAt *metav1.Time `json:"movedAt,omitempty"`
	// PutBack is whether the rollout failed and took it back to From.
	// +optional
	PutBack bool `json:"putBack,omitempty"`
	// Replace has its pool make a new cluster for it, on To or, once PutBack, on From. It stays as it is until it goes.
	// +optional
	Replace bool `json:"replace,omitempty"`
	// BreakRequirements is whether the rollout may take it out of what other clusters require.
	// +optional
	BreakRequirements bool `json:"breakRequirements,omitempty"`
}

// SpokePlanePhase is where a plane is on a spoke.
// +kubebuilder:validation:Enum=Waiting;Progressing;Healthy;Degraded;Failed;Held;Removing
type SpokePlanePhase string

const (
	// SpokePlaneWaiting means a plane it depends on is not healthy yet.
	SpokePlaneWaiting SpokePlanePhase = "Waiting"
	// SpokePlaneProgressing means its revision was sent and is not healthy yet.
	SpokePlaneProgressing SpokePlanePhase = "Progressing"
	// SpokePlaneHealthy means it is healthy at its revision.
	SpokePlaneHealthy SpokePlanePhase = "Healthy"
	// SpokePlaneDegraded means it was healthy at its revision and no longer is.
	SpokePlaneDegraded SpokePlanePhase = "Degraded"
	// SpokePlaneFailed means it could not be worked out or applied.
	SpokePlaneFailed SpokePlanePhase = "Failed"
	// SpokePlaneHeld means the blueprint no longer has it and something still uses it.
	SpokePlaneHeld SpokePlanePhase = "Held"
	// SpokePlaneRemoving means what it made is being removed. Nothing new may use it.
	SpokePlaneRemoving SpokePlanePhase = "Removing"
)

// ClusterPlaneAction is something to do with a plane that is on a cluster.
// +kubebuilder:validation:Enum=Resume;Restart;Terminate
type ClusterPlaneAction string

const (
	// ClusterPlaneResume lets it go on from a step that waits for approval.
	ClusterPlaneResume ClusterPlaneAction = "Resume"
	// ClusterPlaneRestart has its workflow run again from the start.
	ClusterPlaneRestart ClusterPlaneAction = "Restart"
	// ClusterPlaneTerminate ends its workflow where it is.
	ClusterPlaneTerminate ClusterPlaneAction = "Terminate"
)

// ClusterPlaneRequest is something asked of a plane that is on a cluster.
type ClusterPlaneRequest struct {
	Action ClusterPlaneAction `json:"action"`
	// Plane is its name in the blueprint. Left out for a SharedInfrastructure, which has one.
	// +optional
	Plane string `json:"plane,omitempty"`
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

// SpokeClusterPlane is one plane on a spoke.
type SpokeClusterPlane struct {
	// Name is the plane's in the blueprint.
	Name string `json:"name"`

	// Stage is the plane's. The components of a Provision plane are on the hub.
	// +optional
	Stage ClusterPlaneStage `json:"stage,omitempty"`

	// Revision is the ClusterPlaneRevision last sent to the spoke, in the
	// SpokeCluster's namespace. Empty until one is.
	// +optional
	Revision string `json:"revision,omitempty"`

	// Given is what a Provision plane was told of the cluster when it was last sent: its parameters by name, and what
	// else it reads by path.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Given *runtime.RawExtension `json:"given,omitempty"`

	Phase SpokePlanePhase `json:"phase"`

	// Message says what it waits for or what went wrong.
	// +optional
	Message string `json:"message,omitempty"`

	// Run is how setting the plane up is going, its workflow's steps among it.
	// Nil where nothing of the plane is on the spoke.
	// +optional
	Run *SpokeClusterPlaneRun `json:"run,omitempty"`

	// Components are how the plane's components are.
	// +optional
	// +listType=map
	// +listMapKey=name
	Components []SpokeClusterPlaneComponent `json:"components,omitempty"`

	// Outputs are the plane's outputs as last read. They never hold a credential.
	// +optional
	Outputs map[string]string `json:"outputs,omitempty"`

	// Sources are how the plane's sources were last read, never what they gave.
	// +optional
	// +listType=map
	// +listMapKey=name
	Sources []SpokeClusterPlaneSource `json:"sources,omitempty"`
}

// SpokeClusterPlaneRun is a plane as KubeVela deploys it to a spoke, which it does as it would an Application of that
// name in the SpokeCluster's namespace.
type SpokeClusterPlaneRun struct {
	// Name is what the ResourceTrackers, ApplicationRevisions and objects of the plane are labelled with, as
	// app.oam.dev/name.
	Name string `json:"name"`

	// Version stands for what is deployed. The workflow runs again when it changes.
	Version string `json:"version"`

	// Generation counts the versions there have been.
	Generation int64 `json:"generation"`

	// Order is the plane's place among those the spoke was sent: a later one is removed before an earlier.
	Order int64 `json:"order"`

	// Status is as an Application's.
	// +optional
	Status common.AppStatus `json:"status,omitempty"`
}

// SpokeClusterPlaneComponent is how a component of a plane is on a cluster.
type SpokeClusterPlaneComponent struct {
	Name string `json:"name"`

	Phase SpokePlanePhase `json:"phase"`

	// Message is what its definition says of it.
	// +optional
	Message string `json:"message,omitempty"`
}

// SpokeClusterPlaneSource is how a source of a plane was last read for a cluster.
type SpokeClusterPlaneSource struct {
	Name string `json:"name"`

	// ReadAt is when the value in use was read. Left out for one that is
	// updated automatically.
	// +optional
	ReadAt *metav1.Time `json:"readAt,omitempty"`

	// UpdateAvailable says that the source has another value now, which the
	// cluster gets when the plane's workflow next runs. Never so for one that is
	// updated automatically.
	// +optional
	UpdateAvailable bool `json:"updateAvailable,omitempty"`

	// Message says why it could not be read again. The value in use stays.
	// +optional
	Message string `json:"message,omitempty"`
}

// SpokeClusterTrigger is a trigger of a plane that a spoke was sent.
type SpokeClusterTrigger struct {
	// Plane is the plane's name in the blueprint.
	Plane string `json:"plane"`

	Name string `json:"name"`

	// Schedule is when it fires, as cron, and TimeZone whose time that is in. A trigger that watches an object has none.
	// +optional
	Schedule string `json:"schedule,omitempty"`
	// +optional
	TimeZone string `json:"timeZone,omitempty"`

	// Watches is the kind, and the name where there is one, of what it watches.
	// +optional
	Watches string `json:"watches,omitempty"`

	// Template is the OperationTemplate it starts.
	Template string `json:"template"`

	// Message says why it can't fire.
	// +optional
	Message string `json:"message,omitempty"`

	// NextFire is when a schedule fires next.
	// +optional
	NextFire *metav1.Time `json:"nextFire,omitempty"`

	// History is the last five times it fired, the latest first.
	// +optional
	// +kubebuilder:validation:MaxItems=5
	History []SpokeClusterTriggerFiring `json:"history,omitempty"`
}

// SpokeTriggerResult is what came of a trigger firing.
// +kubebuilder:validation:Enum=Started;Skipped;Failed
type SpokeTriggerResult string

const (
	// SpokeTriggerStarted means it started an Operation.
	SpokeTriggerStarted SpokeTriggerResult = "Started"
	// SpokeTriggerSkipped means the last Operation it started had still to finish.
	SpokeTriggerSkipped SpokeTriggerResult = "Skipped"
	// SpokeTriggerFailed means it could not start one.
	SpokeTriggerFailed SpokeTriggerResult = "Failed"
)

// SpokeClusterTriggerFiring is one time a trigger fired.
type SpokeClusterTriggerFiring struct {
	Time   metav1.Time        `json:"time"`
	Result SpokeTriggerResult `json:"result"`

	// Operation is the one it started, or the one still running, in the SpokeCluster's namespace.
	// +optional
	Operation string `json:"operation,omitempty"`

	// Message says why it started none.
	// +optional
	Message string `json:"message,omitempty"`
}

// SpokeCloudPhase is the state of a spoke's control plane as the cloud reports it.
// +kubebuilder:validation:Enum=Ready;Updating;Degraded;Unavailable;Unknown
type SpokeCloudPhase string

const (
	// SpokeCloudPhaseReady means the control plane is active.
	SpokeCloudPhaseReady SpokeCloudPhase = "Ready"
	// SpokeCloudPhaseUpdating means the cloud is changing the control plane, for
	// example during a version upgrade.
	SpokeCloudPhaseUpdating SpokeCloudPhase = "Updating"
	// SpokeCloudPhaseDegraded means the control plane failed or has a health issue
	// of severity Error.
	SpokeCloudPhaseDegraded SpokeCloudPhase = "Degraded"
	// SpokeCloudPhaseUnavailable means the control plane is being created or deleted.
	SpokeCloudPhaseUnavailable SpokeCloudPhase = "Unavailable"
	// SpokeCloudPhaseUnknown means the provider could not map the cloud's status.
	SpokeCloudPhaseUnknown SpokeCloudPhase = "Unknown"
)

// SpokeClusterCloudStatus is the cloud's view of a spoke's control plane, as
// cluster-gateway last received it from the credential provider.
type SpokeClusterCloudStatus struct {
	// Phase is one of Ready, Updating, Degraded, Unavailable or Unknown.
	// +optional
	Phase SpokeCloudPhase `json:"phase,omitempty"`

	// Version is the control plane version as the cloud reports it.
	// +optional
	Version string `json:"version,omitempty"`

	// Issues the cloud reports for the control plane.
	// +optional
	// +kubebuilder:validation:MaxItems=20
	Issues []SpokeClusterCloudIssue `json:"issues,omitempty"`

	// ObservedAt is when the cloud observed this status.
	// +optional
	ObservedAt *metav1.Time `json:"observedAt,omitempty"`
}

// SpokeClusterCloudIssue is one issue the cloud reports for a spoke's control plane.
type SpokeClusterCloudIssue struct {
	// Code is the cloud's issue code.
	// +optional
	Code string `json:"code,omitempty"`

	// Message describes the issue.
	// +optional
	Message string `json:"message,omitempty"`

	// Severity is Error or Warning.
	// +optional
	// +kubebuilder:validation:Enum=Error;Warning
	Severity string `json:"severity,omitempty"`
}

// The aggregate blueprint health of a spoke.
const (
	// SpokeHealthy means every plane is healthy at the dispatched revision.
	SpokeHealthy = "Healthy"
	// SpokeProgressing means some planes are still on their way.
	SpokeProgressing = "Progressing"
	// SpokeDegraded means a plane failed, or was healthy and no longer is.
	SpokeDegraded = "Degraded"
	// SpokeHealthUnknown means the spoke cannot be read.
	SpokeHealthUnknown = "Unknown"
)

// SpokeClusterHealth is the blueprint health the hub reads from the spoke. It
// summarizes how many of the dispatched blueprint's planes are healthy at the
// time of the last pull.
type SpokeClusterHealth struct {
	// Status is the aggregate blueprint health of the spoke: Healthy, Progressing,
	// Degraded or Unknown.
	// +optional
	Status string `json:"status,omitempty"`

	// Message says why it is not Healthy.
	// +optional
	Message string `json:"message,omitempty"`

	// PlanesHealthy is the number of blueprint planes reporting healthy.
	// +optional
	PlanesHealthy int `json:"planesHealthy,omitempty"`

	// PlanesTotal is the total number of blueprint planes on the spoke.
	// +optional
	PlanesTotal int `json:"planesTotal,omitempty"`

	// LastPulledAt is when the hub last pulled health from the spoke.
	// +optional
	LastPulledAt *metav1.Time `json:"lastPulledAt,omitempty"`
}

// SpokeClusterInfo is the discovered inventory of a managed cluster. Every field
// except apiServerEndpoint is read from the spoke API server through the
// cluster-gateway proxy.
type SpokeClusterInfo struct {
	// ClusterID is the UID of the spoke's kube-system namespace. A change for the
	// same SpokeCluster means the endpoint now reaches a different cluster.
	// +optional
	ClusterID string `json:"clusterID,omitempty"`

	// KubernetesVersion is the spoke API server version.
	// +optional
	KubernetesVersion string `json:"kubernetesVersion,omitempty"`

	// Platform is the discovered cluster flavour (eks, gke, aks, kind, k3s).
	// +optional
	Platform string `json:"platform,omitempty"`

	// Region is the cloud region the spoke runs in.
	// +optional
	Region string `json:"region,omitempty"`

	// Nodes summarizes the spoke's nodes.
	// +optional
	Nodes *SpokeNodesInfo `json:"nodes,omitempty"`

	// CPU is the spoke's CPU, summed over its nodes.
	// +optional
	CPU *SpokeResourceInfo `json:"cpu,omitempty"`

	// Memory is the spoke's memory, summed over its nodes.
	// +optional
	Memory *SpokeResourceInfo `json:"memory,omitempty"`

	// Pods counts the spoke's running pods and pod slots.
	// +optional
	Pods *SpokePodsInfo `json:"pods,omitempty"`

	// APIServerEndpoint is the spoke API server endpoint.
	// +optional
	APIServerEndpoint string `json:"apiServerEndpoint,omitempty"`

	// LatencyMillis is the last observed hub-to-spoke round-trip latency.
	// +optional
	LatencyMillis int64 `json:"latencyMillis,omitempty"`

	// LastSyncedTime is when this inventory was last discovered successfully.
	//
	// It advances only on a successful discovery, so it does not move while the spoke is
	// unreachable (discovery is skipped) or while discovery is failing. That is what makes
	// it the field to read for staleness: the InfoSynced condition's lastTransitionTime
	// records when discovery first started succeeding, not when it last did.
	// status.lastProbeTime is refreshed on a coarser cadence (see probeHeartbeatInterval).
	// +optional
	LastSyncedTime *metav1.Time `json:"lastSyncedTime,omitempty"`
}

// SpokeNodesInfo summarizes the nodes of a spoke. The maps count nodes per value.
type SpokeNodesInfo struct {
	// Total is the number of nodes.
	Total int `json:"total"`

	// Ready is the number of nodes whose Ready condition is True.
	Ready int `json:"ready"`

	// ByZone counts nodes per topology.kubernetes.io/zone label. Nodes without
	// the label are not counted.
	// +optional
	ByZone map[string]int `json:"byZone,omitempty"`

	// ByOSArch counts nodes per operating system and architecture, as os/arch.
	// +optional
	ByOSArch map[string]int `json:"byOSArch,omitempty"`

	// KubeletVersions counts nodes per kubelet version.
	// +optional
	KubeletVersions map[string]int `json:"kubeletVersions,omitempty"`

	// ContainerRuntimes counts nodes per container runtime version.
	// +optional
	ContainerRuntimes map[string]int `json:"containerRuntimes,omitempty"`
}

// SpokeResourceInfo is one resource summed over a spoke's nodes.
type SpokeResourceInfo struct {
	// Capacity is the sum of the nodes' status.capacity.
	// +optional
	Capacity string `json:"capacity,omitempty"`

	// Allocatable is the sum of the nodes' status.allocatable.
	// +optional
	Allocatable string `json:"allocatable,omitempty"`

	// Usage is the sum of the nodes' usage from metrics.k8s.io. Empty when the
	// metrics API is not available on the spoke.
	// +optional
	Usage string `json:"usage,omitempty"`

	// UsagePercent is usage divided by allocatable, in percent, rounded down.
	// +optional
	UsagePercent *int `json:"usagePercent,omitempty"`
}

// SpokePodsInfo counts pods on a spoke.
type SpokePodsInfo struct {
	// Running is the number of pods in phase Running.
	Running int `json:"running"`

	// Allocatable is the sum of the nodes' allocatable pod slots.
	Allocatable int `json:"allocatable"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories={oam},shortName=spc
// Printer columns, in groups. Health:
// +kubebuilder:printcolumn:name="STATUS",type=string,JSONPath=`.status.connection`
// +kubebuilder:printcolumn:name="CLOUD",type=string,JSONPath=`.status.cloud.phase`,priority=1
// +kubebuilder:printcolumn:name="LATENCY",type=integer,JSONPath=`.status.clusterInfo.latencyMillis`,priority=1
// +kubebuilder:printcolumn:name="LAST PROBE",type=date,JSONPath=`.status.lastProbeTime`,priority=1
// What it is:
// +kubebuilder:printcolumn:name="VERSION",type=string,JSONPath=`.status.clusterInfo.kubernetesVersion`
// +kubebuilder:printcolumn:name="PLATFORM",type=string,JSONPath=`.status.clusterInfo.platform`
// +kubebuilder:printcolumn:name="REGION",type=string,JSONPath=`.status.clusterInfo.region`,priority=1
// Size and load:
// +kubebuilder:printcolumn:name="READY",type=integer,JSONPath=`.status.clusterInfo.nodes.ready`
// +kubebuilder:printcolumn:name="NODES",type=integer,JSONPath=`.status.clusterInfo.nodes.total`
// +kubebuilder:printcolumn:name="CPU%",type=integer,JSONPath=`.status.clusterInfo.cpu.usagePercent`
// +kubebuilder:printcolumn:name="CPU",type=string,JSONPath=`.status.clusterInfo.cpu.allocatable`,priority=1
// +kubebuilder:printcolumn:name="MEM%",type=integer,JSONPath=`.status.clusterInfo.memory.usagePercent`
// +kubebuilder:printcolumn:name="MEMORY",type=string,JSONPath=`.status.clusterInfo.memory.allocatable`,priority=1
// +kubebuilder:printcolumn:name="SYNCED",type=date,JSONPath=`.status.clusterInfo.lastSyncedTime`,priority=1
// How the hub reaches it:
// +kubebuilder:printcolumn:name="MODE",type=string,JSONPath=`.spec.mode`
// +kubebuilder:printcolumn:name="AUTH",type=string,JSONPath=`.spec.credential.type`,priority=1
// +kubebuilder:printcolumn:name="ENDPOINT",type=string,JSONPath=`.status.clusterInfo.apiServerEndpoint`,priority=1
// Then AGE. A column with priority=1 is shown only with -o wide.
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:validation:XValidation:rule="self.metadata.name != 'local'",message="name must not be the reserved local cluster name"
// +kubebuilder:validation:XValidation:rule="!self.metadata.name.startsWith('cluster-credential-provider-')",message="name must not start with cluster-credential-provider-, which is reserved for credential provider registrations"
// +kubebuilder:validation:XValidation:rule="self.spec.mode != 'adopt'",message="mode adopt is not supported yet"
// +kubebuilder:validation:XValidation:rule="self.spec.mode == oldSelf.spec.mode",message="mode can't be changed: make another SpokeCluster"
// +kubebuilder:validation:XValidation:rule="self.spec.mode != 'provision' || (has(self.spec.blueprintRef) && has(self.spec.provision))",message="in provision mode blueprintRef and provision.deletionPolicy are required"
// +kubebuilder:validation:XValidation:rule="self.spec.mode == 'provision' || !has(self.spec.provision)",message="provision is only for provision mode"
// +kubebuilder:validation:XValidation:rule="self.spec.mode != 'connect' || !has(self.spec.infraProvisioning)",message="infraProvisioning is not supported in connect mode (Phase 2)"
// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// SpokeCluster is the first-class hub representation of one managed cluster. A
// cluster acting as a hub for downstream clusters can hold SpokeCluster
// objects at any level of the tree.
type SpokeCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SpokeClusterSpec   `json:"spec,omitempty"`
	Status SpokeClusterStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// SpokeClusterList contains a list of SpokeCluster.
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type SpokeClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SpokeCluster `json:"items"`
}

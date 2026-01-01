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

package common

import (
	"encoding/json"
	"errors"

	types "github.com/oam-dev/terraform-controller/api/types/crossplane-runtime"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// ParameterValueType refers to a data type of parameter
type ParameterValueType string

// data types of parameter value
const (
	StringType  ParameterValueType = "string"
	NumberType  ParameterValueType = "number"
	BooleanType ParameterValueType = "boolean"
)

// CUE defines the encapsulation in CUE format
type CUE struct {
	// Template defines the abstraction template data of the capability, it will replace the old CUE template in extension field.
	// Template is a required field if CUE is defined in Capability Definition.
	Template string `json:"template"`
}

// Schematic defines the encapsulation of this capability(workload/trait/scope),
// the encapsulation can be defined in different ways, e.g. CUE/HCL(terraform)/KUBE(K8s Object)/HELM, etc...
type Schematic struct {
	CUE *CUE `json:"cue,omitempty"`

	Terraform *Terraform `json:"terraform,omitempty"`
}

// Terraform is the struct to describe cloud resources managed by Hashicorp Terraform
type Terraform struct {
	// Configuration is Terraform Configuration
	Configuration string `json:"configuration"`

	// Type specifies which Terraform configuration it is, HCL or JSON syntax
	// +kubebuilder:default:=hcl
	// +kubebuilder:validation:Enum:=hcl;json;remote
	Type string `json:"type,omitempty"`

	// Path is the sub-directory of remote git repository. It's valid when remote is set
	Path string `json:"path,omitempty"`

	// WriteConnectionSecretToReference specifies the namespace and name of a
	// Secret to which any connection details for this managed resource should
	// be written. Connection details frequently include the endpoint, username,
	// and password required to connect to the managed resource.
	// +optional
	WriteConnectionSecretToReference *types.SecretReference `json:"writeConnectionSecretToRef,omitempty"`

	// ProviderReference specifies the reference to Provider
	ProviderReference *types.Reference `json:"providerRef,omitempty"`

	// DeleteResource will determine whether provisioned cloud resources will be deleted when CR is deleted
	// +kubebuilder:default:=true
	DeleteResource bool `json:"deleteResource,omitempty"`

	// Region is cloud provider's region. It will override the region in the region field of ProviderReference
	Region string `json:"customRegion,omitempty"`

	// GitCredentialsSecretReference specifies the reference to the secret containing the git credentials
	GitCredentialsSecretReference *corev1.SecretReference `json:"gitCredentialsSecretReference,omitempty"`
}

// A WorkloadTypeDescriptor refer to a Workload Type
type WorkloadTypeDescriptor struct {
	// Type ref to a WorkloadDefinition via name
	Type string `json:"type,omitempty"`
	// Definition mutually exclusive to workload.type, a embedded WorkloadDefinition
	Definition WorkloadGVK `json:"definition,omitempty"`
}

// WorkloadGVK refer to a Workload Type
type WorkloadGVK struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
}

// A DefinitionReference refers to a CustomResourceDefinition by name.
type DefinitionReference struct {
	// Name of the referenced CustomResourceDefinition.
	Name string `json:"name"`

	// Version indicate which version should be used if CRD has multiple versions
	// by default it will use the first one if not specified
	Version string `json:"version,omitempty"`
}

// A ChildResourceKind defines a child Kubernetes resource kind with a selector
type ChildResourceKind struct {
	// APIVersion of the child resource
	APIVersion string `json:"apiVersion"`

	// Kind of the child resource
	Kind string `json:"kind"`

	// Selector to select the child resources that the workload wants to expose to traits
	Selector map[string]string `json:"selector,omitempty"`
}

// Status defines the loop back status of the abstraction by using CUE template
type Status struct {
	// CustomStatus defines the custom status message that could display to user
	// +optional
	CustomStatus string `json:"customStatus,omitempty"`
	// HealthPolicy defines the health check policy for the abstraction
	// +optional
	HealthPolicy string `json:"healthPolicy,omitempty"`
	// Details stores a string representation of a CUE status map to be evaluated at runtime for display
	// +optional
	Details string `json:"details,omitempty"`
}

// ApplicationPhase is a label for the condition of an application at the current time
type ApplicationPhase string

const (
	// ApplicationStarting means the app is preparing for reconcile
	ApplicationStarting ApplicationPhase = "starting"
	// ApplicationRendering means the app is rendering
	ApplicationRendering ApplicationPhase = "rendering"
	// ApplicationPolicyGenerating means the app is generating policies
	ApplicationPolicyGenerating ApplicationPhase = "generatingPolicy"
	// ApplicationRunningWorkflow means the app is running workflow
	ApplicationRunningWorkflow ApplicationPhase = "runningWorkflow"
	// ApplicationWorkflowSuspending means the app's workflow is suspending
	ApplicationWorkflowSuspending ApplicationPhase = "workflowSuspending"
	// ApplicationWorkflowTerminated means the app's workflow is terminated
	ApplicationWorkflowTerminated ApplicationPhase = "workflowTerminated"
	// ApplicationWorkflowFailed means the app's workflow is failed
	ApplicationWorkflowFailed ApplicationPhase = "workflowFailed"
	// ApplicationRunning means the app finished rendering and applied result to the cluster
	ApplicationRunning ApplicationPhase = "running"
	// ApplicationUnhealthy means the app finished rendering and applied result to the cluster, but still unhealthy
	ApplicationUnhealthy ApplicationPhase = "unhealthy"
	// ApplicationDeleting means application is being deleted
	ApplicationDeleting ApplicationPhase = "deleting"
)

// ApplicationComponentStatus record the health status of App component
type ApplicationComponentStatus struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
	Cluster   string `json:"cluster,omitempty"`
	Env       string `json:"env,omitempty"`
	// WorkloadDefinition is the definition of a WorkloadDefinition, such as deployments/apps.v1
	WorkloadDefinition WorkloadGVK `json:"workloadDefinition,omitempty"`
	Healthy            bool        `json:"healthy"`
	// WorkloadHealthy indicates the workload health without considering trait health.
	// +optional
	WorkloadHealthy bool                     `json:"workloadHealthy,omitempty"`
	Details         map[string]string        `json:"details,omitempty"`
	Message         string                   `json:"message,omitempty"`
	Traits          []ApplicationTraitStatus `json:"traits,omitempty"`
	Scopes          []corev1.ObjectReference `json:"scopes,omitempty"`
	// Migration is the change of type the component is part way through, while an Operation migrates it and after one that
	// did not succeed.
	// +optional
	Migration *ComponentMigrationStatus `json:"migration,omitempty"`
}

// ComponentMigrationState is how a component's migration stands.
// +kubebuilder:validation:Enum=Migrating;MigrationFailed
type ComponentMigrationState string

const (
	// ComponentMigrating is a component that an Operation is migrating, or is about to.
	ComponentMigrating ComponentMigrationState = "Migrating"
	// ComponentMigrationFailed is a component whose Operation ended without having migrated it.
	ComponentMigrationFailed ComponentMigrationState = "MigrationFailed"
)

// ComponentMigrationStatus is a component's change from one type to another, and the Operation it goes through.
type ComponentMigrationStatus struct {
	State ComponentMigrationState `json:"state"`
	// Operation is the name of the Operation, in the Application's namespace.
	Operation string `json:"operation"`
	// From is the type the component had.
	From string `json:"from"`
	// To is the type it changes to.
	To string `json:"to"`
}

// Equal check if two ApplicationComponentStatus are equal
func (in ApplicationComponentStatus) Equal(r ApplicationComponentStatus) bool {
	return in.Name == r.Name && in.Namespace == r.Namespace &&
		in.Cluster == r.Cluster && in.Env == r.Env
}

// ApplicationTraitStatus records the trait health status
type ApplicationTraitStatus struct {
	Type    string            `json:"type"`
	Healthy bool              `json:"healthy"`
	Pending bool              `json:"pending,omitempty"`
	Details map[string]string `json:"details,omitempty"`
	Message string            `json:"message,omitempty"`
}

// ComponentDependencySource is where a component's dependency is declared.
type ComponentDependencySource string

const (
	// DependencySourceDependsOn is a component named in dependsOn.
	DependencySourceDependsOn ComponentDependencySource = "dependsOn"
	// DependencySourceInputs is a component whose outputs the inputs read.
	DependencySourceInputs ComponentDependencySource = "inputs"
	// DependencySourceExpression is a component a property expression reads.
	DependencySourceExpression ComponentDependencySource = "expression"
)

// ComponentDependency is one component another depends on. A dependency on a
// component beside the dependent, in its own cluster and namespace, orders the
// dependent after it. One from an expression that names a cluster or namespace
// is read there, and is ordered by the workflow instead.
type ComponentDependency struct {
	// Component is the component that depends.
	Component string `json:"component"`
	// DependsOn is the component depended on.
	DependsOn string `json:"dependsOn"`
	// Source is where the dependency is declared.
	Source ComponentDependencySource `json:"source"`
	// Cluster is the cluster an expression reads the component in, when it names one.
	// +optional
	Cluster string `json:"cluster,omitempty"`
	// Namespace is the namespace an expression reads the component in, when it names one.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// EveryPlace is that an expression reads the component in every place it is in.
	// +optional
	EveryPlace bool `json:"everyPlace,omitempty"`
}

// ApplicationSourceStatus records source resolution status.
type ApplicationSourceStatus struct {
	// Name is the spec.sources[] binding this reports on.
	Name string `json:"name"`
	// Type is the SourceDefinition that resolved it, carrying the pinned revision
	// where one was requested, e.g. "configmap@v2".
	Type string `json:"type,omitempty"`
	// Phase is Resolved, Stale, Failed or Unused. Stale means a refresh failed and
	// the previous value is still being served, which is a working Application
	// with data that has stopped moving - the case a bare healthy/unhealthy cannot
	// express.
	Phase string `json:"phase,omitempty"`
	// Resolutions are the cache entries backing this binding.
	//
	// More than one when the binding's cache key varies by something that varies -
	// most often the cluster, since a source keying on context.cluster resolves
	// separately in each. Collapsing them into a single config and expiry meant
	// status named one entry when there were three, and named it arbitrarily.
	// +optional
	Resolutions []SourceResolution `json:"resolutions,omitempty"`
	// AutoUpdate reports whether a change to this binding re-dispatches the
	// components reading it, after the feature gate, the binding's own setting and
	// any publishVersion pin have all been resolved. When it is false and the
	// binding asked for true, Message says which of them won.
	// +optional
	AutoUpdate *bool `json:"autoUpdate,omitempty"`
	// UpdateAvailable says that a component read another value than the one it
	// runs with, and keeps, since AutoUpdate is false. The next run of the
	// workflow takes it. It is worked out once the workflow has succeeded.
	// +optional
	UpdateAvailable bool `json:"updateAvailable,omitempty"`
	// Message explains a result about the binding as a whole - most often why
	// AutoUpdate is false on a binding that asked for true. A failure to resolve
	// belongs to the entry that failed, and is reported on that Resolution.
	Message string `json:"message,omitempty"`
	// ConsumedBy records who read this source and what each of them got.
	//
	// Consumption hangs off the source rather than off each consumer because the
	// consumers do not all have somewhere to put it: a workflow step's status is
	// workflowv1alpha1.WorkflowStepStatus, owned by the workflow repo, which
	// resolves a step's expressions through KubeVela's resolvers without knowing
	// what a source is.
	// +optional
	ConsumedBy []SourceConsumer `json:"consumedBy,omitempty"`
}

// SourceConsumer records one reader of a source and the values it received.
type SourceConsumer struct {
	// DefinitionKind is the kind of definition that read it: component, trait,
	// workflowstep or policy.
	DefinitionKind string `json:"definitionKind"`
	// Name identifies the reader within its kind - the component, the step, the
	// policy. A trait is named "<component>/<trait>", since a trait has no
	// identity apart from the component it is attached to.
	Name string `json:"name"`
	// Type is the reader's own definition type, e.g. "webservice", so a reader can
	// be understood without cross-referencing the spec.
	// +optional
	Type string `json:"type,omitempty"`
	// Cluster and Namespace place the read. The same binding resolves separately
	// per cluster when its cache key varies by one, so two entries here may
	// legitimately hold different values, and an override policy can put the same
	// component in two namespaces of one cluster.
	// +optional
	Cluster string `json:"cluster,omitempty"`
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// Values are what this reader took, each saying which source attribute was
	// read and which of the reader's properties received it. A list rather than a
	// map because one source attribute can feed several properties, and one
	// property can be assembled from several attributes -
	// "host: $(source.db.addr):$(source.db.port)" is two values into one
	// property, which a map cannot express.
	//
	// Attributes the definition marks sensitive, and any the binding's
	// statusPolicy masks, are redacted here exactly as they are elsewhere.
	// +optional
	Values []SourceValue `json:"values,omitempty"`
}

// SourceResolution is one stored entry backing a binding, and the state of it.
//
// Keyed by the storage key rather than by cluster because the key is what a
// resolution is. A source keyed on the cluster has an entry per cluster; one
// keyed on the component has an entry per component within a single cluster; one
// keyed on nothing has a single entry serving everything. Cluster is only ever
// one of the things a key may vary by.
type SourceResolution struct {
	// StorageKey identifies the entry, and is the name of the object holding it -
	// inspect that directly to see when it last synced. Named for the storage.key
	// a SourceDefinition author writes and vela def show reports, rather than for
	// the store it happens to live in.
	StorageKey string `json:"storageKey,omitempty"`
	// Clusters this entry served, as context. Not the identity: a cache key may
	// vary by namespace, appName, componentName or a label just as readily as by
	// cluster, so two entries can serve one cluster and one entry can serve
	// several.
	// +optional
	Clusters []string `json:"clusters,omitempty"`
	// Phase is Resolved, Stale or Failed for this entry specifically. The binding's
	// own Phase is the worst of these.
	Phase string `json:"phase,omitempty"`
	// ExpiresAt is the RFC3339 timestamp when this entry's value expires.
	// +optional
	ExpiresAt string `json:"expiresAt,omitempty"`
	// Message carries the failure when this entry is Failed or Stale.
	// +optional
	Message string `json:"message,omitempty"`
}

// SourceValue is one value taken from a source: what was read and where it went.
type SourceValue struct {
	// SourceAttr is the attribute of the source that was read, e.g. "data.image".
	SourceAttr string `json:"sourceAttr"`
	// Property is the reader's property that received it, e.g. "image" or
	// "env[0].value".
	// +optional
	Property string `json:"property,omitempty"`
	// Value is what was read, redacted where the attribute is sensitive or masked.
	//
	// Schemaless because a source value is whatever the source returns - a string,
	// a number, a list, a struct. RawExtension alone generates "type: object",
	// which rejects every scalar and takes the whole status write down with it.
	// +kubebuilder:validation:Schemaless
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	Value *runtime.RawExtension `json:"value,omitempty"`
}

// Revision has name and revision number
type Revision struct {
	Name     string `json:"name"`
	Revision int64  `json:"revision"`

	// RevisionHash record the hash value of the spec of ApplicationRevision object.
	RevisionHash string `json:"revisionHash,omitempty"`
}

// AppliedApplicationPolicy records minimal status information about an Application-scoped policy.
// This covers both global (auto-discovered) and explicit (spec-referenced) policies.
// Full details (transforms, labels, annotations, etc.) are stored in the ConfigMap referenced
// by ApplicationPoliciesConfigMap for persistent storage and observability.
type AppliedApplicationPolicy struct {
	Name      string `json:"name"`
	Type      string `json:"type,omitempty"`
	Namespace string `json:"namespace"`
	Applied   bool   `json:"applied"`
	Error     bool   `json:"error,omitempty"`
	Message   string `json:"message,omitempty"`
	Source    string `json:"source,omitempty"` // "global" or "explicit" - how the policy was applied

	SpecModified     bool `json:"specModified,omitempty"`
	LabelsCount      int  `json:"labelsCount,omitempty"`
	AnnotationsCount int  `json:"annotationsCount,omitempty"`
	HasContext       bool `json:"hasContext,omitempty"`

	// Version tracking
	// DefinitionRevisionName is the DefinitionRevision resource name if a versioned policy was used (e.g., "my-policy-v3")
	// Empty if the policy wasn't versioned (used latest PolicyDefinition)
	// +optional
	DefinitionRevisionName string `json:"definitionRevisionName,omitempty"`

	// Revision is the revision number from the DefinitionRevision (e.g. 3)
	// +optional
	Revision int64 `json:"revision,omitempty"`

	// RevisionHash is the hash of the PolicyDefinition template from the DefinitionRevision
	// This is the definitive proof of exactly what template was used
	// +optional
	RevisionHash string `json:"revisionHash,omitempty"`
}

// AppTemplateStatus is the template an Application runs.
type AppTemplateStatus struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	// Revision is the ApplicationTemplateRevision.
	Revision string `json:"revision"`
	// Available is the newest version published, where it is newer than the one running.
	// +optional
	Available string `json:"available,omitempty"`
}

// AppStatus defines the observed state of Application
type AppStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	condition.ConditionedStatus `json:",inline"`

	// The generation observed by the application controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	Phase ApplicationPhase `json:"status,omitempty"`

	// Components record the related Components created by Application Controller
	Components []corev1.ObjectReference `json:"components,omitempty"`

	// Template is the template the Application was made from.
	// +optional
	Template *AppTemplateStatus `json:"template,omitempty"`

	// Services record the status of the application services
	Services []ApplicationComponentStatus `json:"services,omitempty"`

	// Workflow record the status of workflow
	Workflow *WorkflowStatus `json:"workflow,omitempty"`

	// WorkflowRestartScheduledAt schedules a workflow restart at the specified time.
	// This field is automatically set when the app.oam.dev/restart-workflow annotation is present,
	// and is cleared after the restart is triggered. Use RFC3339 format or set to current time for immediate restart.
	// +optional
	WorkflowRestartScheduledAt *metav1.Time `json:"workflowRestartScheduledAt,omitempty"`

	// LatestRevision of the application configuration it generates
	// +optional
	LatestRevision *Revision `json:"latestRevision,omitempty"`

	// AppliedResources record the resources that the  workflow step apply.
	AppliedResources []ClusterObjectReference `json:"appliedResources,omitempty"`

	// AppliedApplicationPolicies lists Application-scoped policies (both global and explicit)
	// that were discovered and applied (or skipped) during reconciliation.
	// +optional
	AppliedApplicationPolicies []AppliedApplicationPolicy `json:"appliedApplicationPolicies,omitempty"`

	// Triggers is what the controller knows about each of spec.triggers.
	// +optional
	Triggers []ApplicationTriggerStatus `json:"triggers,omitempty"`

	// ApplicationPoliciesConfigMap references the ConfigMap containing rendered policy outputs
	// Format: "application-policies-{namespace}-{name}"
	// +optional
	ApplicationPoliciesConfigMap string `json:"applicationPoliciesConfigMap,omitempty"`

	// Sources reports each spec.sources[] binding: whether it resolved, what
	// backs it, when that expires, whether it auto-updates, and who read it.
	//
	// Application-level because a binding is declared once for the whole
	// Application. The per-component list under Services says only what that
	// component consumed.
	// +optional
	Sources []ApplicationSourceStatus `json:"sources,omitempty"`

	// Dependencies is what each component depends on: the components named in
	// its dependsOn, those whose outputs its inputs read, and those its property
	// expressions read.
	// +optional
	Dependencies []ComponentDependency `json:"dependencies,omitempty"`

	// Placements are the clusters of each component that a topology policy counts the clusters of, or finds by itself.
	// +optional
	Placements []ComponentPlacement `json:"placements,omitempty"`

	// Topologies are where the topology policies that find clusters by themselves came to when a step last deployed by them.
	// The Application is placed again once they come to others.
	// +optional
	Topologies []TopologyPlaces `json:"topologies,omitempty"`

	// ReadPlaces are the places of each component that another reads in every place: those where it has been healthy.
	// +optional
	ReadPlaces []ComponentPlaces `json:"readPlaces,omitempty"`

	// OperationStatus is what Operations recorded about the Application and its components with a
	// write-status step, such as when each was last backed up. The Application controller never writes it.
	// +optional
	OperationStatus []ApplicationOperationStatus `json:"operationStatus,omitempty"`

	// Leaving are the components that a cluster still has only because an Operation has yet to let them go: they are no longer
	// placed there, or the Application is being deleted.
	// +optional
	Leaving []LeavingComponent `json:"leaving,omitempty"`

	// PolicyStatus records the status of policy
	// Deprecated This field is only used by EnvBinding Policy which is deprecated.
	PolicyStatus []PolicyStatus `json:"policy,omitempty"`
}

// LeavingState is how the Operation of a component that leaves a cluster stands.
// +kubebuilder:validation:Enum=Waiting;Failed;Refused
type LeavingState string

const (
	// LeavingWaiting is that the Operation has yet to let it go.
	LeavingWaiting LeavingState = "Waiting"
	// LeavingFailed is that the Operation is over without having let it go. Somebody has to restart or skip it.
	LeavingFailed LeavingState = "Failed"
	// LeavingRefused is that the Operation could not be created.
	LeavingRefused LeavingState = "Refused"
)

// LeavingComponent is a component that a cluster has until an Operation lets it go.
type LeavingComponent struct {
	Component string `json:"component"`
	// Part is the path of the part of Component that leaves, as in shop/store. It is empty where all of Component does.
	// +optional
	Part string `json:"part,omitempty"`
	// Type it was there.
	Type    string `json:"type"`
	Cluster string `json:"cluster"`
	// Namespace it is in there.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// Revision is the ApplicationRevision that dispatched it there last. It is kept for as long as this is.
	Revision string `json:"revision"`
	// Operation is the name of the Operation, in the Application's namespace. It is empty if there is none yet.
	// +optional
	Operation string       `json:"operation,omitempty"`
	State     LeavingState `json:"state"`
	// Message is what it waits for.
	// +optional
	Message string `json:"message,omitempty"`
}

// ComponentPlaces are places of a component.
type ComponentPlaces struct {
	Component string `json:"component"`
	// +optional
	Places []ComponentPlace `json:"places,omitempty"`
}

// ComponentPlace is a cluster, the hub being "local", and a namespace in it.
type ComponentPlace struct {
	Cluster   string `json:"cluster"`
	Namespace string `json:"namespace"`
}

// TopologyPlaces is where a topology policy comes to.
type TopologyPlaces struct {
	// Name is the policy's.
	Name string `json:"name"`
	// Places are clusters, or <cluster>/<namespace> where the policy finds the namespace as well.
	// +optional
	Places []string `json:"places,omitempty"`
}

// ComponentPlacement is where a topology policy last had a component go.
type ComponentPlacement struct {
	Component string `json:"component"`
	// Topology is the name of the policy.
	Topology string `json:"topology"`
	// Clusters are those the component goes to, the hub being "local".
	// +optional
	Clusters []string `json:"clusters,omitempty"`
	// MinClusters is how many clusters the component needs.
	// +optional
	MinClusters int `json:"minClusters,omitempty"`
	// Suitable are all the clusters it could go to, where maxClusters has it on fewer.
	// +optional
	Suitable []string `json:"suitable,omitempty"`
	// Staying are those of Clusters that lost a label the component asks for. It stays until it is allowed to move.
	// +optional
	Staying []string `json:"staying,omitempty"`
	// Leaving are the clusters it was on and that still have something of it.
	// +optional
	Leaving []string `json:"leaving,omitempty"`
	// LeavingSince is when each of Leaving came to be there. One that is not here may yet turn out to stay.
	// +optional
	LeavingSince map[string]metav1.Time `json:"leavingSince,omitempty"`
	// WithoutData are those of Clusters that had no data beside the component when they were last looked at.
	// +optional
	WithoutData []string `json:"withoutData,omitempty"`
	// Selection is a hash of what the topology asked of clusters, which tells a changed topology from a changed cluster.
	// +optional
	Selection string `json:"selection,omitempty"`
}

// ApplicationOperationStatus is what Operations recorded about a component, or the Application as a whole, in a cluster.
type ApplicationOperationStatus struct {
	// Component is the component it is about. Empty for the Application as a whole.
	// +optional
	Component string `json:"component,omitempty"`

	// Cluster is the cluster it is about, the hub being "local". Empty for what an Operation that runs once
	// for the whole Application recorded.
	// +optional
	Cluster string `json:"cluster,omitempty"`

	// Operation is the last Operation to write it.
	Operation string `json:"operation"`

	// Time is when that was.
	Time metav1.Time `json:"time"`

	// Values is what they recorded, each merged into what was there.
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	Values *runtime.RawExtension `json:"values,omitempty"`
}

// PolicyStatus records the status of policy
// Deprecated
type PolicyStatus struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Status *runtime.RawExtension `json:"status,omitempty"`
}

// WorkflowStepDependency is one step a workflow step waits on before it starts,
// and why. Its own type rather than the workflow engine's, so that this API does
// not change with the engine's version.
type WorkflowStepDependency struct {
	Step      string `json:"step"`
	DependsOn string `json:"dependsOn"`
	// Source says why the step waits on DependsOn: dependsOn when the step names
	// it in its dependsOn, expression when one of the step's expressions reads it.
	Source string `json:"source"`
}

// WorkflowStatus record the status of workflow
type WorkflowStatus struct {
	AppRevision string                            `json:"appRevision,omitempty"`
	Mode        string                            `json:"mode"`
	Phase       workflowv1alpha1.WorkflowRunPhase `json:"status,omitempty"`
	Message     string                            `json:"message,omitempty"`

	Suspend      bool   `json:"suspend"`
	SuspendState string `json:"suspendState,omitempty"`

	Terminated bool `json:"terminated"`
	Finished   bool `json:"finished"`

	ContextBackend *corev1.ObjectReference `json:"contextBackend,omitempty"`
	// Ref is the Workflow spec.workflow.ref resolved to: the one in the Application's namespace,
	// else the shared one in the system namespace.
	Ref   *corev1.ObjectReference               `json:"ref,omitempty"`
	Steps []workflowv1alpha1.WorkflowStepStatus `json:"steps,omitempty"`
	// Dependencies is what each workflow step waits on before it starts, whether
	// named in its dependsOn or read by its expressions.
	Dependencies []WorkflowStepDependency `json:"dependencies,omitempty"`

	StartTime metav1.Time `json:"startTime,omitempty"`
	// +nullable
	EndTime metav1.Time `json:"endTime,omitempty"`
}

// DefinitionType describes the type of DefinitionRevision.
// +kubebuilder:validation:Enum=Component;Trait;Policy;WorkflowStep;Source
type DefinitionType string

const (
	// ComponentType represents DefinitionRevision refer to type ComponentDefinition
	ComponentType DefinitionType = "Component"

	// TraitType represents DefinitionRevision refer to type TraitDefinition
	TraitType DefinitionType = "Trait"

	// PolicyType represents DefinitionRevision refer to type PolicyDefinition
	PolicyType DefinitionType = "Policy"

	// WorkflowStepType represents DefinitionRevision refer to type WorkflowStepDefinition
	WorkflowStepType DefinitionType = "WorkflowStep"
	// SourceType represents DefinitionRevision refer to type SourceDefinition
	SourceType DefinitionType = "Source"
)

// ApplicationTrait defines the trait of application
type ApplicationTrait struct {
	Type string `json:"type"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
}

// ApplicationComponent describe the component of application
type ApplicationComponent struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// ExternalRevision specified the component revisionName
	ExternalRevision string `json:"externalRevision,omitempty"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`

	DependsOn []string                    `json:"dependsOn,omitempty"`
	Inputs    wfTypesv1alpha1.StepInputs  `json:"inputs,omitempty"`
	Outputs   wfTypesv1alpha1.StepOutputs `json:"outputs,omitempty"`

	// Traits define the trait of one component, the type must be array to keep the order.
	Traits []ApplicationTrait `json:"traits,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// scopes in ApplicationComponent defines the component-level scopes
	// the format is <scope-type:scope-instance-name> pairs, the key represents type of `ScopeDefinition` while the value represent the name of scope instance.
	Scopes map[string]string `json:"scopes,omitempty"`

	// ReplicaKey is not empty means the component is replicated. This field is designed so that it can't be specified in application directly.
	// So we set the json tag as "-". Instead, this will be filled when using replication policy.
	ReplicaKey string `json:"-"`
}

// ClusterSelector defines the rules to select a Cluster resource.
// Either name or labels is needed.
type ClusterSelector struct {
	// Name is the name of the cluster.
	Name string `json:"name,omitempty"`

	// Labels defines the label selector to select the cluster.
	Labels map[string]string `json:"labels,omitempty"`
}

const (
	// PolicyResourceCreator create the policy resource.
	PolicyResourceCreator string = "policy"
	// WorkflowResourceCreator create the resource in workflow.
	WorkflowResourceCreator string = "workflow"
)

// OAMObjectReference defines the object reference for an oam resource
type OAMObjectReference struct {
	Component string `json:"component,omitempty"`
	Trait     string `json:"trait,omitempty"`
}

// Equal check if two references are equal
func (in OAMObjectReference) Equal(r OAMObjectReference) bool {
	return in.Component == r.Component && in.Trait == r.Trait
}

// AddLabelsToObject add labels to object if properties are not empty
func (in OAMObjectReference) AddLabelsToObject(obj client.Object) {
	labels := obj.GetLabels()
	if labels == nil {
		labels = map[string]string{}
	}
	if in.Component != "" {
		labels[oam.LabelAppComponent] = in.Component
	}
	if in.Trait != "" {
		labels[oam.TraitTypeLabel] = in.Trait
	}
	obj.SetLabels(labels)
}

// NewOAMObjectReferenceFromObject create OAMObjectReference from object
func NewOAMObjectReferenceFromObject(obj client.Object) OAMObjectReference {
	if labels := obj.GetLabels(); labels != nil {
		return OAMObjectReference{
			Component: labels[oam.LabelAppComponent],
			Trait:     labels[oam.TraitTypeLabel],
		}
	}
	return OAMObjectReference{}
}

// ClusterObjectReference defines the object reference with cluster.
type ClusterObjectReference struct {
	Cluster                string `json:"cluster,omitempty"`
	Creator                string `json:"creator,omitempty"`
	corev1.ObjectReference `json:",inline"`
}

// Equal check if two references are equal
func (in ClusterObjectReference) Equal(r ClusterObjectReference) bool {
	return in.APIVersion == r.APIVersion && in.Kind == r.Kind && in.Name == r.Name && in.Namespace == r.Namespace && in.UID == r.UID && in.Creator == r.Creator && in.Cluster == r.Cluster
}

// RawExtensionPointer is the pointer of raw extension
type RawExtensionPointer struct {
	RawExtension *runtime.RawExtension
}

// MarshalJSON may get called on pointers or values, so implement MarshalJSON on value.
// http://stackoverflow.com/questions/21390979/custom-marshaljson-never-gets-called-in-go
func (re RawExtensionPointer) MarshalJSON() ([]byte, error) {
	if re.RawExtension == nil {
		return nil, nil
	}
	if re.RawExtension.Raw == nil {
		// TODO: this is to support legacy behavior of JSONPrinter and YAMLPrinter, which
		// expect to call json.Marshal on arbitrary versioned objects (even those not in
		// the scheme). pkg/kubectl/resource#AsVersionedObjects and its interaction with
		// kubectl get on objects not in the scheme needs to be updated to ensure that the
		// objects that are not part of the scheme are correctly put into the right form.
		if re.RawExtension.Object != nil {
			return json.Marshal(re.RawExtension.Object)
		}
		return []byte("null"), nil
	}
	// TODO: Check whether ContentType is actually JSON before returning it.
	return re.RawExtension.Raw, nil
}

// ApplicationConditionType is a valid value for ApplicationCondition.Type
type ApplicationConditionType int

const (
	// ParsedCondition indicates whether the parsing  is successful.
	ParsedCondition ApplicationConditionType = iota
	// RevisionCondition indicates whether the generated revision is successful.
	RevisionCondition
	// PolicyCondition indicates whether policy processing is successful.
	PolicyCondition
	// RenderCondition indicates whether render processing is successful.
	RenderCondition
	// WorkflowCondition indicates whether workflow processing is successful.
	WorkflowCondition
	// ReadyCondition indicates whether whole application processing is successful.
	ReadyCondition
)

var conditions = map[ApplicationConditionType]string{
	ParsedCondition:   "Parsed",
	RevisionCondition: "Revision",
	PolicyCondition:   "Policy",
	RenderCondition:   "Render",
	WorkflowCondition: "Workflow",
	ReadyCondition:    "Ready",
}

// String returns the string corresponding to the condition type.
func (ct ApplicationConditionType) String() string {
	return conditions[ct]
}

// ParseApplicationConditionType parse ApplicationCondition Type.
func ParseApplicationConditionType(s string) (ApplicationConditionType, error) {
	for k, v := range conditions {
		if v == s {
			return k, nil
		}
	}
	return -1, errors.New("unknown condition type")
}

// ReferredObject the referred Kubernetes object
type ReferredObject struct {
	// +kubebuilder:validation:EmbeddedResource
	// +kubebuilder:pruning:PreserveUnknownFields
	runtime.RawExtension `json:",inline"`
}

// ReferredObjectList a list of referred Kubernetes objects
type ReferredObjectList struct {
	// Objects a list of Kubernetes objects.
	// +optional
	Objects []ReferredObject `json:"objects,omitempty"`
}

// ContainerState defines the state of a container
type ContainerState string

const (
	// ContainerRunning indicates the container is running
	ContainerRunning ContainerState = "Running"
	// ContainerWaiting indicates the container is waiting
	ContainerWaiting ContainerState = "Waiting"
	// ContainerTerminated indicates the container is terminated
	ContainerTerminated ContainerState = "Terminated"
)

// ContainerStateToString convert the container state to string
func ContainerStateToString(state corev1.ContainerState) string {
	switch {
	case state.Running != nil:
		return "Running"
	case state.Waiting != nil:
		return "Waiting"
	case state.Terminated != nil:
		return "Terminated"
	default:
		return "Unknown"
	}
}

// DefinitionRestrictions limits where a definition may be used. Absent or empty
// means it is usable anywhere.
//
// The fields are alternatives: a namespace is allowed if it matches Namespaces or
// NamespaceSelector.
type DefinitionRestrictions struct {
	// Namespaces are the namespaces whose Applications may use this definition, as
	// names or globs ("tenant-*", matched with path.Match).
	// +optional
	Namespaces []string `json:"namespaces,omitempty"`

	// NamespaceSelector selects those namespaces by label instead, for membership
	// that is not a naming convention. An empty selector matches every namespace;
	// leave the field unset to express no opinion.
	//
	// Anyone who can label a namespace can bring it into scope, which a name glob
	// does not allow without the right to create namespaces.
	// +optional
	NamespaceSelector *metav1.LabelSelector `json:"namespaceSelector,omitempty"`

	// Quota limits how many uses of this definition one namespace may contain. The
	// first entry matching the namespace applies, so an entry with no matcher reads
	// as the default and belongs last. Absent or empty means unlimited.
	//
	// Only ComponentDefinition and TraitDefinition are counted, and a quota on any
	// other kind is rejected when the definition is written. A namespace
	// accumulates components and the traits on them; a policy, workflow step or
	// source is part of how one Application is assembled.
	//
	// The system namespace is never subject to a quota: addons install their own
	// Applications there using these definitions.
	// +optional
	Quota []NamespaceQuota `json:"quota,omitempty"`
}

// NamespaceQuota caps how many uses of a definition the namespaces it matches may
// contain. Its matcher fields carry the same meaning as the ones on
// DefinitionRestrictions, and an entry with neither matches every namespace.
//
// Warn and Limit are both optional, and at least one must be set. Warn alone never
// refuses, which is how a quota is introduced before it is enforced.
type NamespaceQuota struct {
	// Namespaces are the namespaces this entry applies to, as names or globs
	// ("tenant-*", matched with path.Match). Leave both matchers unset to make the
	// entry the default.
	// +optional
	Namespaces []string `json:"namespaces,omitempty"`

	// NamespaceSelector selects those namespaces by label instead. It and
	// Namespaces are alternatives, so either one matching selects the entry.
	// +optional
	NamespaceSelector *metav1.LabelSelector `json:"namespaceSelector,omitempty"`

	// Warn is the count at or above which the Application is admitted with a
	// warning.
	// +kubebuilder:validation:Minimum=0
	// +optional
	Warn *int32 `json:"warn,omitempty"`

	// Limit is the most uses of this definition the namespace may contain. Omit to
	// warn without ever refusing; zero forbids the type outright.
	// +kubebuilder:validation:Minimum=0
	// +optional
	Limit *int32 `json:"limit,omitempty"`
}

// ApplicationTriggerStatus is one trigger's state.
type ApplicationTriggerStatus struct {
	Name string `json:"name"`
	// +optional
	LastFired *metav1.Time `json:"lastFired,omitempty"`
	// LastResult is Succeeded, Failed, or Dropped for an event refused while
	// the last action ran.
	// +optional
	LastResult string `json:"lastResult,omitempty"`
	// +optional
	Message string `json:"message,omitempty"`
	// +optional
	NextFire *metav1.Time `json:"nextFire,omitempty"`
	// Suspended is true while spec.triggers[].suspend is.
	// +optional
	Suspended bool `json:"suspended,omitempty"`
	// Observed is the last output of the trigger's TriggerDefinition, such as
	// a version, tag, digest or commit, or a list of the components that turned.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Type=object
	Observed *runtime.RawExtension `json:"observed,omitempty"`
	// History is the trigger's last five firings, newest first, those
	// dropped included.
	// +optional
	History []ApplicationTriggerFiring `json:"history,omitempty"`
}

// ApplicationTriggerFiring is one event that passed a trigger's filter.
type ApplicationTriggerFiring struct {
	// Time the event was handed to the action, or dropped.
	Time metav1.Time `json:"time"`
	// Result is Succeeded, Failed or Dropped.
	Result string `json:"result"`
	// +optional
	Message string `json:"message,omitempty"`
}

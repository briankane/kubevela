// Code generated from the vela/definition schema; DO NOT EDIT.

package sdk

type AppIdentity struct {
	// The Application's name
	AppName string `json:"appName"`
	// The namespace being rendered for: the Application's, or the one a topology policy places the component in
	Namespace string `json:"namespace"`
	// The Application's own namespace, wherever the component is placed
	AppNamespace string `json:"appNamespace"`
	// Name of the current ApplicationRevision; empty before the first exists
	AppRevision string `json:"appRevision"`
	// Revision ordinal; 0 before the first revision exists
	AppRevisionNum int64 `json:"appRevisionNum"`
	// Labels on the Application, read by key
	AppLabels map[string]string `json:"appLabels"`
	// Annotations on the Application, read by key
	AppAnnotations map[string]string `json:"appAnnotations"`
}

type Base struct {
	Description string            `json:"description"`
	Alias       string            `json:"alias,omitzero"`
	Labels      map[string]string `json:"labels,omitzero"`
	Annotations map[string]string `json:"annotations,omitzero"`
	Params      Params            `json:"params"`
	// attributes is passed through to the definition's spec as written.
	Attributes map[string]any `json:"attributes,omitzero"`
}

type ClusterIdentity struct {
	// The cluster being rendered for
	Cluster string `json:"cluster"`
}

type Common struct {
	Base
	Extends  string  `json:"extends,omitzero"`
	Abstract *bool   `json:"abstract,omitzero"`
	Outputs  Outputs `json:"outputs,omitzero"`
	Status   Status  `json:"status,omitzero"`
}

type Component struct {
	Common
	PodDisruptive *bool    `json:"podDisruptive,omitzero"`
	Workload      Workload `json:"workload"`
}

type ComponentContext struct {
	AppIdentity
	DeliveryIdentity
	ClusterIdentity
	ComponentIdentity
	PublishedContext
	// The component being rendered
	Name string `json:"name"`
}

type ComponentIdentity struct {
	// The component being rendered
	ComponentName string `json:"componentName"`
	// The component's definition type
	ComponentType string `json:"componentType"`
	// Name of the component revision
	Revision string `json:"revision"`
	// Replica key, set by the replication policy
	ReplicaKey string `json:"replicaKey"`
}

type DeliveryIdentity struct {
	// Version of the target cluster. A struct, so never a cache-key segment
	ClusterVersion DeliveryIdentityClusterVersion `json:"clusterVersion"`
	// The publish version, when set
	PublishVersion string `json:"publishVersion"`
	// The workflow being executed, when set
	WorkflowName string `json:"workflowName"`
}

type HTTPGet struct {
	// Path to request
	Path string `json:"path"`
	// Port to request on
	Port int64 `json:"port"`
	// Host to connect to; the pod IP when unset
	Host string `json:"host,omitzero"`
	// Scheme to connect with
	Scheme string `json:"scheme,omitzero"`
}

type Output struct {
	// when, if given, decides whether the output is rendered.
	When     Expr[bool] `json:"when,omitzero"`
	Resource Resource   `json:"resource"`
}

type Outputs map[string]Output

type Parameter struct {
	// type is the CUE type of the value, with any constraints: int & >0.
	Type        Cue    `json:"type,omitzero"`
	Description string `json:"description,omitzero"`
	// required means a user must set it; a parameter with a default never is.
	Required bool `json:"required,omitzero"`
	// optional keeps a parameter with a default absent until a user sets it.
	Optional bool      `json:"optional,omitzero"`
	Default  Expr[any] `json:"default,omitzero"`
	Short    string    `json:"short,omitzero"`
	// hidden keeps the parameter out of generated docs and forms.
	Hidden bool `json:"hidden,omitzero"`
	// immutable refuses a change once an Application has set it.
	Immutable bool `json:"immutable,omitzero"`
	// final refuses any definition extending this one adding to it.
	Final bool `json:"final,omitzero"`
}

type Params map[string]Parameter

type Policy struct {
	Base
	ManageHealthCheck *bool `json:"manageHealthCheck,omitzero"`
	// scope Application makes the policy transform the Application through output.
	Scope    string `json:"scope,omitzero"`
	Global   *bool  `json:"global,omitzero"`
	Priority *int64 `json:"priority,omitzero"`
	// enabled, if given, decides whether an Application-scoped policy applies.
	Enabled Expr[bool]     `json:"enabled,omitzero"`
	Output  map[string]any `json:"output,omitzero"`
	// ctx is the shape of what output.ctx sets, read as context.custom.
	Ctx    map[string]any `json:"ctx,omitzero"`
	Status Status         `json:"status,omitzero"`
}

type PolicyIdentity struct {
	// The policy's name, from its spec.policies[] entry
	PolicyName string `json:"policyName"`
	// The policy's type
	PolicyType string `json:"policyType"`
}

type PolicyRenderedContext struct {
	AppIdentity
	DeliveryIdentity
	ClusterIdentity
	PublishedContext
	PolicyIdentity
	// The policy being rendered
	Name string `json:"name"`
}

type PolicyRevisionIdentity struct {
	PolicyRevisionName string `json:"policyRevisionName"`
	PolicyRevisionHash string `json:"policyRevisionHash"`
	PolicyRevision     int64  `json:"policyRevision"`
}

type Program map[string]any

type PublishedContext struct {
	// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
	Custom any `json:"custom"`
}

// Resource is open: any fields beside its own.
type Resource map[string]any

type Source struct {
	Base
	// schema is the shape of the source's output.
	Schema  map[string]any `json:"schema"`
	Storage Storage        `json:"storage,omitzero"`
	// run computes output, which must match schema.
	Run Program `json:"run,omitzero"`
}

type Status struct {
	Healthy Expr[bool]           `json:"healthy,omitzero"`
	Message Expr[string]         `json:"message,omitzero"`
	Details Expr[map[string]any] `json:"details,omitzero"`
}

type StepIdentity struct {
	// The step being rendered
	StepName string `json:"stepName"`
	// The step's definition type
	StepType string `json:"stepType"`
}

type StepRun struct {
	// The step being run
	StepName string `json:"stepName"`
	// The step's ID in the workflow status
	StepSessionID string `json:"stepSessionID"`
}

type Storage struct {
	StorageTTL     string `json:"storageTTL,omitzero"`
	OnStaleFailure string `json:"onStaleFailure,omitzero"`
}

type Trait struct {
	Common
	PodDisruptive   *bool                     `json:"podDisruptive,omitzero"`
	Stage           string                    `json:"stage,omitzero"`
	AppliesTo       []string                  `json:"appliesTo,omitzero"`
	ConflictsWith   []string                  `json:"conflictsWith,omitzero"`
	WorkloadRefPath string                    `json:"workloadRefPath,omitzero"`
	Patch           map[string]any            `json:"patch,omitzero"`
	PatchOutputs    map[string]map[string]any `json:"patchOutputs,omitzero"`
	Errors          Expr[[]string]            `json:"errors,omitzero"`
}

type TraitContext struct {
	ComponentContext
	TraitIdentity
}

type TraitIdentity struct {
	// The trait's definition type
	TraitType string `json:"traitType"`
}

type WorkflowStep struct {
	Base
	// category groups the step in a catalogue.
	Category string `json:"category,omitzero"`
	// scope is where the step may be used, such as Application.
	Scope string  `json:"scope,omitzero"`
	Run   Program `json:"run,omitzero"`
}

type WorkflowstepTemplateContext struct {
	AppIdentity
	DeliveryIdentity
	PublishedContext
	StepRun
	// The Application; read stepName for the step
	Name string `json:"name"`
	// The pass of a forEach running the step: the item and its index. Set only inside a forEach
	Each WorkflowstepTemplateContextEach `json:"each,omitzero"`
}

type Workload struct {
	// definition defaults to the resource's apiVersion and kind when they are literals.
	Definition WorkloadDefinition `json:"definition,omitzero"`
	Type       string             `json:"type,omitzero"`
	Resource   Resource           `json:"resource"`
}

type DeliveryIdentityClusterVersion struct {
	Major      string `json:"major"`
	Minor      int64  `json:"minor"`
	GitVersion string `json:"gitVersion"`
	Platform   string `json:"platform"`
}

type WorkflowstepTemplateContextEach struct {
	Item  any   `json:"item"`
	Index int64 `json:"index"`
	// The item's forEach.key, or its index when the loop has none.
	Key string `json:"key,omitzero"`
}

type WorkloadDefinition struct {
	ApiVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
}

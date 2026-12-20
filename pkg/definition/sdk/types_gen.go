// Code generated from the vela/definition schema and the context registry; DO NOT EDIT.

package sdk

type Base struct {
	Description string `json:"description"`
	Alias       string `json:"alias,omitzero"`
	// replaces names the definitions this one takes over from: an Application naming one resolves to this one.
	Replaces    []string          `json:"replaces,omitzero"`
	Labels      map[string]string `json:"labels,omitzero"`
	Annotations map[string]string `json:"annotations,omitzero"`
	Params      Params            `json:"params"`
	// parameter is the definition's parameter as one type, set in place of params where it is not named fields: a choice of shapes, a map of any names, or open.
	Parameter WholeParameter `json:"parameter,omitzero"`
	// attributes is passed through to the definition's spec as written.
	Attributes map[string]any `json:"attributes,omitzero"`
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
	// errors are why the component refuses what a user set, in its own words. Last, so it publishes after what it reads.
	Errors Val[[]string] `json:"errors,omitzero"`
	// legacyErrors are refusals a --legacy-* flag may let through, by the flag's name less its prefix: service-account-role-verbs.
	LegacyErrors Val[map[string][]string] `json:"legacyErrors,omitzero"`
}

type Output struct {
	// when, if given, decides whether the output is rendered.
	When     Val[bool] `json:"when,omitzero"`
	Resource Resource  `json:"resource"`
}

type Outputs map[string]Output

type Parameter struct {
	// type is the CUE type of the value, with any constraints: int & >0.
	Type        Cue    `json:"type,omitzero"`
	Description string `json:"description,omitzero"`
	// required means a user must set it; a parameter with a default never is.
	Required bool `json:"required,omitzero"`
	// optional keeps a parameter with a default absent until a user sets it.
	Optional bool     `json:"optional,omitzero"`
	Default  Val[any] `json:"default,omitzero"`
	Short    string   `json:"short,omitzero"`
	// hidden keeps the parameter out of generated docs and forms.
	Hidden bool `json:"hidden,omitzero"`
	// immutable refuses a change once an Application has set it.
	Immutable bool `json:"immutable,omitzero"`
	// final refuses any definition extending this one adding to it.
	Final bool `json:"final,omitzero"`
	// ui are the parameter's form hints, each as written after +ui: (advanced, requiresAddon=fluxcd), for the forms VelaUX draws.
	Ui []string `json:"ui,omitzero"`
	// removed is why the parameter is no longer accepted: it is not published, and setting it fails with this message.
	Removed string `json:"removed,omitzero"`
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
	Enabled Val[bool]      `json:"enabled,omitzero"`
	Output  map[string]any `json:"output,omitzero"`
	// outputs are the resources a policy reading context.artifacts renders beside output.
	Outputs Outputs `json:"outputs,omitzero"`
	// ctx is the shape of what output.ctx sets, read as context.custom.
	Ctx    map[string]any `json:"ctx,omitzero"`
	Status Status         `json:"status,omitzero"`
}

type Program map[string]any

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
	Healthy Val[bool]           `json:"healthy,omitzero"`
	Message Val[string]         `json:"message,omitzero"`
	Details Val[map[string]any] `json:"details,omitzero"`
	// kstatus, when enabled, also judges the outputs with kstatus, the readiness rules kubectl and Flux use.
	Kstatus Val[StatusKstatus] `json:"kstatus,omitzero"`
}

type Storage struct {
	StorageTTL     string `json:"storageTTL,omitzero"`
	OnStaleFailure string `json:"onStaleFailure,omitzero"`
}

type Trait struct {
	Common
	PodDisruptive       *bool                     `json:"podDisruptive,omitzero"`
	Stage               string                    `json:"stage,omitzero"`
	AppliesTo           []string                  `json:"appliesTo,omitzero"`
	AppliesToComponents []string                  `json:"appliesToComponents,omitzero"`
	ConflictsWith       []string                  `json:"conflictsWith,omitzero"`
	WorkloadRefPath     string                    `json:"workloadRefPath,omitzero"`
	Patch               map[string]any            `json:"patch,omitzero"`
	PatchOutputs        map[string]map[string]any `json:"patchOutputs,omitzero"`
	// errors are why the trait refuses what a user set, in its own words. Last, so it publishes after patch, which it reads.
	Errors Val[[]string] `json:"errors,omitzero"`
	// legacyErrors are refusals a --legacy-* flag may let through, by the flag's name less its prefix: service-account-role-verbs.
	LegacyErrors Val[map[string][]string] `json:"legacyErrors,omitzero"`
}

type WholeParameter struct {
	// type is the CUE type of the value: *#A | #B, [string]: string, {...}.
	Type        Cue    `json:"type,omitzero"`
	Description string `json:"description,omitzero"`
}

type WorkflowStep struct {
	Base
	// category groups the step in a catalogue.
	Category string `json:"category,omitzero"`
	// scope is where the step may be used, such as Application.
	Scope string  `json:"scope,omitzero"`
	Run   Program `json:"run,omitzero"`
}

type Workload struct {
	// definition defaults to the resource's apiVersion and kind when they are literals.
	Definition WorkloadDefinition `json:"definition,omitzero"`
	Type       string             `json:"type,omitzero"`
	Resource   Resource           `json:"resource"`
}

type StatusKstatusExclude struct {
	Output string `json:"output,omitzero"`
	Group  string `json:"group,omitzero"`
	Kind   string `json:"kind,omitzero"`
	Name   string `json:"name,omitzero"`
}

type StatusKstatus struct {
	Enabled bool                   `json:"enabled"`
	Strict  *bool                  `json:"strict,omitzero"`
	Exclude []StatusKstatusExclude `json:"exclude,omitzero"`
}

type WorkloadDefinition struct {
	ApiVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
}

// AppIdentity is generated.
type AppIdentity struct {
	ValOf[AppIdentity] `json:"-"`
	// The Application's name
	AppName Val[string] `json:"appName,omitzero"`
	// The namespace being rendered for: the Application's, or the one a topology policy places the component in
	Namespace Val[string] `json:"namespace,omitzero"`
	// The Application's own namespace, wherever the component is placed
	AppNamespace Val[string] `json:"appNamespace,omitzero"`
	// Name of the current ApplicationRevision; empty before the first exists
	AppRevision Val[string] `json:"appRevision,omitzero"`
	// Revision ordinal; 0 before the first revision exists
	AppRevisionNum Val[int] `json:"appRevisionNum,omitzero"`
	// Labels on the Application, read by key
	AppLabels Val[map[string]string] `json:"appLabels,omitzero"`
	// Annotations on the Application, read by key
	AppAnnotations Val[map[string]string] `json:"appAnnotations,omitzero"`
}

// AppIdentityRef reads a AppIdentity through its fields.
type AppIdentityRef struct{ Ref[AppIdentity] }

// AppIdentityAt reads r through its fields.
func AppIdentityAt(r Ref[AppIdentity]) AppIdentityRef { return AppIdentityRef{r} }

func (r AppIdentityRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r AppIdentityRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r AppIdentityRef) AppNamespace() Ref[string] { return Child[string](r.Ref, "appNamespace") }

func (r AppIdentityRef) AppRevision() Ref[string] { return Child[string](r.Ref, "appRevision") }

func (r AppIdentityRef) AppRevisionNum() Ref[int] { return Child[int](r.Ref, "appRevisionNum") }

func (r AppIdentityRef) AppLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appLabels")
}

func (r AppIdentityRef) AppAnnotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appAnnotations")
}

// ClusterIdentity is generated.
type ClusterIdentity struct {
	ValOf[ClusterIdentity] `json:"-"`
	// The cluster being rendered for
	Cluster Val[string] `json:"cluster,omitzero"`
}

// ClusterIdentityRef reads a ClusterIdentity through its fields.
type ClusterIdentityRef struct{ Ref[ClusterIdentity] }

// ClusterIdentityAt reads r through its fields.
func ClusterIdentityAt(r Ref[ClusterIdentity]) ClusterIdentityRef { return ClusterIdentityRef{r} }

func (r ClusterIdentityRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

// ComponentContextClusterVersion is generated.
type ComponentContextClusterVersion struct {
	ValOf[ComponentContextClusterVersion] `json:"-"`
	Major                                 Val[string] `json:"major,omitzero"`
	Minor                                 Val[int]    `json:"minor,omitzero"`
	GitVersion                            Val[string] `json:"gitVersion,omitzero"`
	Platform                              Val[string] `json:"platform,omitzero"`
}

// ComponentContextClusterVersionRef reads a ComponentContextClusterVersion through its fields.
type ComponentContextClusterVersionRef struct {
	Ref[ComponentContextClusterVersion]
}

// ComponentContextClusterVersionAt reads r through its fields.
func ComponentContextClusterVersionAt(r Ref[ComponentContextClusterVersion]) ComponentContextClusterVersionRef {
	return ComponentContextClusterVersionRef{r}
}

func (r ComponentContextClusterVersionRef) Major() Ref[string] { return Child[string](r.Ref, "major") }

func (r ComponentContextClusterVersionRef) Minor() Ref[int] { return Child[int](r.Ref, "minor") }

func (r ComponentContextClusterVersionRef) GitVersion() Ref[string] {
	return Child[string](r.Ref, "gitVersion")
}

func (r ComponentContextClusterVersionRef) Platform() Ref[string] {
	return Child[string](r.Ref, "platform")
}

// ComponentContext is generated.
type ComponentContext struct {
	ValOf[ComponentContext] `json:"-"`
	// The Application's name
	AppName Val[string] `json:"appName,omitzero"`
	// The namespace being rendered for: the Application's, or the one a topology policy places the component in
	Namespace Val[string] `json:"namespace,omitzero"`
	// The Application's own namespace, wherever the component is placed
	AppNamespace Val[string] `json:"appNamespace,omitzero"`
	// Name of the current ApplicationRevision; empty before the first exists
	AppRevision Val[string] `json:"appRevision,omitzero"`
	// Revision ordinal; 0 before the first revision exists
	AppRevisionNum Val[int] `json:"appRevisionNum,omitzero"`
	// Labels on the Application, read by key
	AppLabels Val[map[string]string] `json:"appLabels,omitzero"`
	// Annotations on the Application, read by key
	AppAnnotations Val[map[string]string] `json:"appAnnotations,omitzero"`
	// Version of the target cluster. A struct, so never a cache-key segment
	ClusterVersion Val[ComponentContextClusterVersion] `json:"clusterVersion,omitzero"`
	// The publish version, when set
	PublishVersion Val[string] `json:"publishVersion,omitzero"`
	// The workflow being executed, when set
	WorkflowName Val[string] `json:"workflowName,omitzero"`
	// The cluster being rendered for
	Cluster Val[string] `json:"cluster,omitzero"`
	// The component being rendered
	ComponentName Val[string] `json:"componentName,omitzero"`
	// The component's definition type
	ComponentType Val[string] `json:"componentType,omitzero"`
	// Name of the component revision
	Revision Val[string] `json:"revision,omitzero"`
	// Replica key, set by the replication policy
	ReplicaKey Val[string] `json:"replicaKey,omitzero"`
	// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
	Custom Val[any] `json:"custom,omitzero"`
	// The component being rendered
	Name Val[string] `json:"name,omitzero"`
}

// ComponentContextRef reads a ComponentContext through its fields.
type ComponentContextRef struct{ Ref[ComponentContext] }

// ComponentContextAt reads r through its fields.
func ComponentContextAt(r Ref[ComponentContext]) ComponentContextRef { return ComponentContextRef{r} }

func (r ComponentContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r ComponentContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r ComponentContextRef) AppNamespace() Ref[string] { return Child[string](r.Ref, "appNamespace") }

func (r ComponentContextRef) AppRevision() Ref[string] { return Child[string](r.Ref, "appRevision") }

func (r ComponentContextRef) AppRevisionNum() Ref[int] { return Child[int](r.Ref, "appRevisionNum") }

func (r ComponentContextRef) AppLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appLabels")
}

func (r ComponentContextRef) AppAnnotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appAnnotations")
}

func (r ComponentContextRef) ClusterVersion() ComponentContextClusterVersionRef {
	return ComponentContextClusterVersionAt(Child[ComponentContextClusterVersion](r.Ref, "clusterVersion"))
}

func (r ComponentContextRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r ComponentContextRef) WorkflowName() Ref[string] { return Child[string](r.Ref, "workflowName") }

func (r ComponentContextRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r ComponentContextRef) ComponentName() Ref[string] {
	return Child[string](r.Ref, "componentName")
}

func (r ComponentContextRef) ComponentType() Ref[string] {
	return Child[string](r.Ref, "componentType")
}

func (r ComponentContextRef) Revision() Ref[string] { return Child[string](r.Ref, "revision") }

func (r ComponentContextRef) ReplicaKey() Ref[string] { return Child[string](r.Ref, "replicaKey") }

func (r ComponentContextRef) Custom() Ref[any] { return Child[any](r.Ref, "custom") }

func (r ComponentContextRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

// ComponentIdentity is generated.
type ComponentIdentity struct {
	ValOf[ComponentIdentity] `json:"-"`
	// The component being rendered
	ComponentName Val[string] `json:"componentName,omitzero"`
	// The component's definition type
	ComponentType Val[string] `json:"componentType,omitzero"`
	// Name of the component revision
	Revision Val[string] `json:"revision,omitzero"`
	// Replica key, set by the replication policy
	ReplicaKey Val[string] `json:"replicaKey,omitzero"`
}

// ComponentIdentityRef reads a ComponentIdentity through its fields.
type ComponentIdentityRef struct{ Ref[ComponentIdentity] }

// ComponentIdentityAt reads r through its fields.
func ComponentIdentityAt(r Ref[ComponentIdentity]) ComponentIdentityRef {
	return ComponentIdentityRef{r}
}

func (r ComponentIdentityRef) ComponentName() Ref[string] {
	return Child[string](r.Ref, "componentName")
}

func (r ComponentIdentityRef) ComponentType() Ref[string] {
	return Child[string](r.Ref, "componentType")
}

func (r ComponentIdentityRef) Revision() Ref[string] { return Child[string](r.Ref, "revision") }

func (r ComponentIdentityRef) ReplicaKey() Ref[string] { return Child[string](r.Ref, "replicaKey") }

// DeliveryIdentityClusterVersion is generated.
type DeliveryIdentityClusterVersion struct {
	ValOf[DeliveryIdentityClusterVersion] `json:"-"`
	Major                                 Val[string] `json:"major,omitzero"`
	Minor                                 Val[int]    `json:"minor,omitzero"`
	GitVersion                            Val[string] `json:"gitVersion,omitzero"`
	Platform                              Val[string] `json:"platform,omitzero"`
}

// DeliveryIdentityClusterVersionRef reads a DeliveryIdentityClusterVersion through its fields.
type DeliveryIdentityClusterVersionRef struct {
	Ref[DeliveryIdentityClusterVersion]
}

// DeliveryIdentityClusterVersionAt reads r through its fields.
func DeliveryIdentityClusterVersionAt(r Ref[DeliveryIdentityClusterVersion]) DeliveryIdentityClusterVersionRef {
	return DeliveryIdentityClusterVersionRef{r}
}

func (r DeliveryIdentityClusterVersionRef) Major() Ref[string] { return Child[string](r.Ref, "major") }

func (r DeliveryIdentityClusterVersionRef) Minor() Ref[int] { return Child[int](r.Ref, "minor") }

func (r DeliveryIdentityClusterVersionRef) GitVersion() Ref[string] {
	return Child[string](r.Ref, "gitVersion")
}

func (r DeliveryIdentityClusterVersionRef) Platform() Ref[string] {
	return Child[string](r.Ref, "platform")
}

// DeliveryIdentity is generated.
type DeliveryIdentity struct {
	ValOf[DeliveryIdentity] `json:"-"`
	// Version of the target cluster. A struct, so never a cache-key segment
	ClusterVersion Val[DeliveryIdentityClusterVersion] `json:"clusterVersion,omitzero"`
	// The publish version, when set
	PublishVersion Val[string] `json:"publishVersion,omitzero"`
	// The workflow being executed, when set
	WorkflowName Val[string] `json:"workflowName,omitzero"`
}

// DeliveryIdentityRef reads a DeliveryIdentity through its fields.
type DeliveryIdentityRef struct{ Ref[DeliveryIdentity] }

// DeliveryIdentityAt reads r through its fields.
func DeliveryIdentityAt(r Ref[DeliveryIdentity]) DeliveryIdentityRef { return DeliveryIdentityRef{r} }

func (r DeliveryIdentityRef) ClusterVersion() DeliveryIdentityClusterVersionRef {
	return DeliveryIdentityClusterVersionAt(Child[DeliveryIdentityClusterVersion](r.Ref, "clusterVersion"))
}

func (r DeliveryIdentityRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r DeliveryIdentityRef) WorkflowName() Ref[string] { return Child[string](r.Ref, "workflowName") }

// HTTPGet is generated.
type HTTPGet struct {
	ValOf[HTTPGet] `json:"-"`
	// Path to request
	Path Val[string] `json:"path,omitzero"`
	// Port to request on
	Port Val[int] `json:"port,omitzero"`
	// Host to connect to; the pod IP when unset
	Host Val[string] `json:"host,omitzero"`
	// Scheme to connect with
	Scheme Val[string] `json:"scheme,omitzero"`
}

// HTTPGetRef reads a HTTPGet through its fields.
type HTTPGetRef struct{ Ref[HTTPGet] }

// HTTPGetAt reads r through its fields.
func HTTPGetAt(r Ref[HTTPGet]) HTTPGetRef { return HTTPGetRef{r} }

func (r HTTPGetRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r HTTPGetRef) Port() Ref[int] { return Child[int](r.Ref, "port") }

func (r HTTPGetRef) Host() Ref[string] { return Child[string](r.Ref, "host") }

func (r HTTPGetRef) Scheme() Ref[string] { return Child[string](r.Ref, "scheme") }

// PolicyIdentity is generated.
type PolicyIdentity struct {
	ValOf[PolicyIdentity] `json:"-"`
	// The policy's name, from its spec.policies[] entry
	PolicyName Val[string] `json:"policyName,omitzero"`
	// The policy's type
	PolicyType Val[string] `json:"policyType,omitzero"`
}

// PolicyIdentityRef reads a PolicyIdentity through its fields.
type PolicyIdentityRef struct{ Ref[PolicyIdentity] }

// PolicyIdentityAt reads r through its fields.
func PolicyIdentityAt(r Ref[PolicyIdentity]) PolicyIdentityRef { return PolicyIdentityRef{r} }

func (r PolicyIdentityRef) PolicyName() Ref[string] { return Child[string](r.Ref, "policyName") }

func (r PolicyIdentityRef) PolicyType() Ref[string] { return Child[string](r.Ref, "policyType") }

// PolicyRenderedContextClusterVersion is generated.
type PolicyRenderedContextClusterVersion struct {
	ValOf[PolicyRenderedContextClusterVersion] `json:"-"`
	Major                                      Val[string] `json:"major,omitzero"`
	Minor                                      Val[int]    `json:"minor,omitzero"`
	GitVersion                                 Val[string] `json:"gitVersion,omitzero"`
	Platform                                   Val[string] `json:"platform,omitzero"`
}

// PolicyRenderedContextClusterVersionRef reads a PolicyRenderedContextClusterVersion through its fields.
type PolicyRenderedContextClusterVersionRef struct {
	Ref[PolicyRenderedContextClusterVersion]
}

// PolicyRenderedContextClusterVersionAt reads r through its fields.
func PolicyRenderedContextClusterVersionAt(r Ref[PolicyRenderedContextClusterVersion]) PolicyRenderedContextClusterVersionRef {
	return PolicyRenderedContextClusterVersionRef{r}
}

func (r PolicyRenderedContextClusterVersionRef) Major() Ref[string] {
	return Child[string](r.Ref, "major")
}

func (r PolicyRenderedContextClusterVersionRef) Minor() Ref[int] { return Child[int](r.Ref, "minor") }

func (r PolicyRenderedContextClusterVersionRef) GitVersion() Ref[string] {
	return Child[string](r.Ref, "gitVersion")
}

func (r PolicyRenderedContextClusterVersionRef) Platform() Ref[string] {
	return Child[string](r.Ref, "platform")
}

// PolicyRenderedContext is generated.
type PolicyRenderedContext struct {
	ValOf[PolicyRenderedContext] `json:"-"`
	// The Application's name
	AppName Val[string] `json:"appName,omitzero"`
	// The namespace being rendered for: the Application's, or the one a topology policy places the component in
	Namespace Val[string] `json:"namespace,omitzero"`
	// The Application's own namespace, wherever the component is placed
	AppNamespace Val[string] `json:"appNamespace,omitzero"`
	// Name of the current ApplicationRevision; empty before the first exists
	AppRevision Val[string] `json:"appRevision,omitzero"`
	// Revision ordinal; 0 before the first revision exists
	AppRevisionNum Val[int] `json:"appRevisionNum,omitzero"`
	// Labels on the Application, read by key
	AppLabels Val[map[string]string] `json:"appLabels,omitzero"`
	// Annotations on the Application, read by key
	AppAnnotations Val[map[string]string] `json:"appAnnotations,omitzero"`
	// Version of the target cluster. A struct, so never a cache-key segment
	ClusterVersion Val[PolicyRenderedContextClusterVersion] `json:"clusterVersion,omitzero"`
	// The publish version, when set
	PublishVersion Val[string] `json:"publishVersion,omitzero"`
	// The workflow being executed, when set
	WorkflowName Val[string] `json:"workflowName,omitzero"`
	// The cluster being rendered for
	Cluster Val[string] `json:"cluster,omitzero"`
	// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
	Custom Val[any] `json:"custom,omitzero"`
	// The policy's name, from its spec.policies[] entry
	PolicyName Val[string] `json:"policyName,omitzero"`
	// The policy's type
	PolicyType Val[string] `json:"policyType,omitzero"`
	// The policy being rendered
	Name Val[string] `json:"name,omitzero"`
}

// PolicyRenderedContextRef reads a PolicyRenderedContext through its fields.
type PolicyRenderedContextRef struct{ Ref[PolicyRenderedContext] }

// PolicyRenderedContextAt reads r through its fields.
func PolicyRenderedContextAt(r Ref[PolicyRenderedContext]) PolicyRenderedContextRef {
	return PolicyRenderedContextRef{r}
}

func (r PolicyRenderedContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r PolicyRenderedContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r PolicyRenderedContextRef) AppNamespace() Ref[string] {
	return Child[string](r.Ref, "appNamespace")
}

func (r PolicyRenderedContextRef) AppRevision() Ref[string] {
	return Child[string](r.Ref, "appRevision")
}

func (r PolicyRenderedContextRef) AppRevisionNum() Ref[int] {
	return Child[int](r.Ref, "appRevisionNum")
}

func (r PolicyRenderedContextRef) AppLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appLabels")
}

func (r PolicyRenderedContextRef) AppAnnotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appAnnotations")
}

func (r PolicyRenderedContextRef) ClusterVersion() PolicyRenderedContextClusterVersionRef {
	return PolicyRenderedContextClusterVersionAt(Child[PolicyRenderedContextClusterVersion](r.Ref, "clusterVersion"))
}

func (r PolicyRenderedContextRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r PolicyRenderedContextRef) WorkflowName() Ref[string] {
	return Child[string](r.Ref, "workflowName")
}

func (r PolicyRenderedContextRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r PolicyRenderedContextRef) Custom() Ref[any] { return Child[any](r.Ref, "custom") }

func (r PolicyRenderedContextRef) PolicyName() Ref[string] { return Child[string](r.Ref, "policyName") }

func (r PolicyRenderedContextRef) PolicyType() Ref[string] { return Child[string](r.Ref, "policyType") }

func (r PolicyRenderedContextRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

// PolicyRevisionIdentity is generated.
type PolicyRevisionIdentity struct {
	ValOf[PolicyRevisionIdentity] `json:"-"`
	PolicyRevisionName            Val[string] `json:"policyRevisionName,omitzero"`
	PolicyRevisionHash            Val[string] `json:"policyRevisionHash,omitzero"`
	PolicyRevision                Val[int]    `json:"policyRevision,omitzero"`
}

// PolicyRevisionIdentityRef reads a PolicyRevisionIdentity through its fields.
type PolicyRevisionIdentityRef struct{ Ref[PolicyRevisionIdentity] }

// PolicyRevisionIdentityAt reads r through its fields.
func PolicyRevisionIdentityAt(r Ref[PolicyRevisionIdentity]) PolicyRevisionIdentityRef {
	return PolicyRevisionIdentityRef{r}
}

func (r PolicyRevisionIdentityRef) PolicyRevisionName() Ref[string] {
	return Child[string](r.Ref, "policyRevisionName")
}

func (r PolicyRevisionIdentityRef) PolicyRevisionHash() Ref[string] {
	return Child[string](r.Ref, "policyRevisionHash")
}

func (r PolicyRevisionIdentityRef) PolicyRevision() Ref[int] {
	return Child[int](r.Ref, "policyRevision")
}

// PublishedContext is generated.
type PublishedContext struct {
	ValOf[PublishedContext] `json:"-"`
	// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
	Custom Val[any] `json:"custom,omitzero"`
}

// PublishedContextRef reads a PublishedContext through its fields.
type PublishedContextRef struct{ Ref[PublishedContext] }

// PublishedContextAt reads r through its fields.
func PublishedContextAt(r Ref[PublishedContext]) PublishedContextRef { return PublishedContextRef{r} }

func (r PublishedContextRef) Custom() Ref[any] { return Child[any](r.Ref, "custom") }

// StepIdentity is generated.
type StepIdentity struct {
	ValOf[StepIdentity] `json:"-"`
	// The step being rendered
	StepName Val[string] `json:"stepName,omitzero"`
	// The step's definition type
	StepType Val[string] `json:"stepType,omitzero"`
}

// StepIdentityRef reads a StepIdentity through its fields.
type StepIdentityRef struct{ Ref[StepIdentity] }

// StepIdentityAt reads r through its fields.
func StepIdentityAt(r Ref[StepIdentity]) StepIdentityRef { return StepIdentityRef{r} }

func (r StepIdentityRef) StepName() Ref[string] { return Child[string](r.Ref, "stepName") }

func (r StepIdentityRef) StepType() Ref[string] { return Child[string](r.Ref, "stepType") }

// StepRun is generated.
type StepRun struct {
	ValOf[StepRun] `json:"-"`
	// The step being run
	StepName Val[string] `json:"stepName,omitzero"`
	// The step's ID in the workflow status
	StepSessionID Val[string] `json:"stepSessionID,omitzero"`
}

// StepRunRef reads a StepRun through its fields.
type StepRunRef struct{ Ref[StepRun] }

// StepRunAt reads r through its fields.
func StepRunAt(r Ref[StepRun]) StepRunRef { return StepRunRef{r} }

func (r StepRunRef) StepName() Ref[string] { return Child[string](r.Ref, "stepName") }

func (r StepRunRef) StepSessionID() Ref[string] { return Child[string](r.Ref, "stepSessionID") }

// TraitContextClusterVersion is generated.
type TraitContextClusterVersion struct {
	ValOf[TraitContextClusterVersion] `json:"-"`
	Major                             Val[string] `json:"major,omitzero"`
	Minor                             Val[int]    `json:"minor,omitzero"`
	GitVersion                        Val[string] `json:"gitVersion,omitzero"`
	Platform                          Val[string] `json:"platform,omitzero"`
}

// TraitContextClusterVersionRef reads a TraitContextClusterVersion through its fields.
type TraitContextClusterVersionRef struct {
	Ref[TraitContextClusterVersion]
}

// TraitContextClusterVersionAt reads r through its fields.
func TraitContextClusterVersionAt(r Ref[TraitContextClusterVersion]) TraitContextClusterVersionRef {
	return TraitContextClusterVersionRef{r}
}

func (r TraitContextClusterVersionRef) Major() Ref[string] { return Child[string](r.Ref, "major") }

func (r TraitContextClusterVersionRef) Minor() Ref[int] { return Child[int](r.Ref, "minor") }

func (r TraitContextClusterVersionRef) GitVersion() Ref[string] {
	return Child[string](r.Ref, "gitVersion")
}

func (r TraitContextClusterVersionRef) Platform() Ref[string] {
	return Child[string](r.Ref, "platform")
}

// TraitContext is generated.
type TraitContext struct {
	ValOf[TraitContext] `json:"-"`
	// The Application's name
	AppName Val[string] `json:"appName,omitzero"`
	// The namespace being rendered for: the Application's, or the one a topology policy places the component in
	Namespace Val[string] `json:"namespace,omitzero"`
	// The Application's own namespace, wherever the component is placed
	AppNamespace Val[string] `json:"appNamespace,omitzero"`
	// Name of the current ApplicationRevision; empty before the first exists
	AppRevision Val[string] `json:"appRevision,omitzero"`
	// Revision ordinal; 0 before the first revision exists
	AppRevisionNum Val[int] `json:"appRevisionNum,omitzero"`
	// Labels on the Application, read by key
	AppLabels Val[map[string]string] `json:"appLabels,omitzero"`
	// Annotations on the Application, read by key
	AppAnnotations Val[map[string]string] `json:"appAnnotations,omitzero"`
	// Version of the target cluster. A struct, so never a cache-key segment
	ClusterVersion Val[TraitContextClusterVersion] `json:"clusterVersion,omitzero"`
	// The publish version, when set
	PublishVersion Val[string] `json:"publishVersion,omitzero"`
	// The workflow being executed, when set
	WorkflowName Val[string] `json:"workflowName,omitzero"`
	// The cluster being rendered for
	Cluster Val[string] `json:"cluster,omitzero"`
	// The component being rendered
	ComponentName Val[string] `json:"componentName,omitzero"`
	// The component's definition type
	ComponentType Val[string] `json:"componentType,omitzero"`
	// Name of the component revision
	Revision Val[string] `json:"revision,omitzero"`
	// Replica key, set by the replication policy
	ReplicaKey Val[string] `json:"replicaKey,omitzero"`
	// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
	Custom Val[any] `json:"custom,omitzero"`
	// The component being rendered
	Name Val[string] `json:"name,omitzero"`
	// The trait's definition type
	TraitType Val[string] `json:"traitType,omitzero"`
}

// TraitContextRef reads a TraitContext through its fields.
type TraitContextRef struct{ Ref[TraitContext] }

// TraitContextAt reads r through its fields.
func TraitContextAt(r Ref[TraitContext]) TraitContextRef { return TraitContextRef{r} }

func (r TraitContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r TraitContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r TraitContextRef) AppNamespace() Ref[string] { return Child[string](r.Ref, "appNamespace") }

func (r TraitContextRef) AppRevision() Ref[string] { return Child[string](r.Ref, "appRevision") }

func (r TraitContextRef) AppRevisionNum() Ref[int] { return Child[int](r.Ref, "appRevisionNum") }

func (r TraitContextRef) AppLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appLabels")
}

func (r TraitContextRef) AppAnnotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appAnnotations")
}

func (r TraitContextRef) ClusterVersion() TraitContextClusterVersionRef {
	return TraitContextClusterVersionAt(Child[TraitContextClusterVersion](r.Ref, "clusterVersion"))
}

func (r TraitContextRef) PublishVersion() Ref[string] { return Child[string](r.Ref, "publishVersion") }

func (r TraitContextRef) WorkflowName() Ref[string] { return Child[string](r.Ref, "workflowName") }

func (r TraitContextRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r TraitContextRef) ComponentName() Ref[string] { return Child[string](r.Ref, "componentName") }

func (r TraitContextRef) ComponentType() Ref[string] { return Child[string](r.Ref, "componentType") }

func (r TraitContextRef) Revision() Ref[string] { return Child[string](r.Ref, "revision") }

func (r TraitContextRef) ReplicaKey() Ref[string] { return Child[string](r.Ref, "replicaKey") }

func (r TraitContextRef) Custom() Ref[any] { return Child[any](r.Ref, "custom") }

func (r TraitContextRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r TraitContextRef) TraitType() Ref[string] { return Child[string](r.Ref, "traitType") }

// TraitIdentity is generated.
type TraitIdentity struct {
	ValOf[TraitIdentity] `json:"-"`
	// The trait's definition type
	TraitType Val[string] `json:"traitType,omitzero"`
}

// TraitIdentityRef reads a TraitIdentity through its fields.
type TraitIdentityRef struct{ Ref[TraitIdentity] }

// TraitIdentityAt reads r through its fields.
func TraitIdentityAt(r Ref[TraitIdentity]) TraitIdentityRef { return TraitIdentityRef{r} }

func (r TraitIdentityRef) TraitType() Ref[string] { return Child[string](r.Ref, "traitType") }

// WorkflowstepTemplateContextClusterVersion is generated.
type WorkflowstepTemplateContextClusterVersion struct {
	ValOf[WorkflowstepTemplateContextClusterVersion] `json:"-"`
	Major                                            Val[string] `json:"major,omitzero"`
	Minor                                            Val[int]    `json:"minor,omitzero"`
	GitVersion                                       Val[string] `json:"gitVersion,omitzero"`
	Platform                                         Val[string] `json:"platform,omitzero"`
}

// WorkflowstepTemplateContextClusterVersionRef reads a WorkflowstepTemplateContextClusterVersion through its fields.
type WorkflowstepTemplateContextClusterVersionRef struct {
	Ref[WorkflowstepTemplateContextClusterVersion]
}

// WorkflowstepTemplateContextClusterVersionAt reads r through its fields.
func WorkflowstepTemplateContextClusterVersionAt(r Ref[WorkflowstepTemplateContextClusterVersion]) WorkflowstepTemplateContextClusterVersionRef {
	return WorkflowstepTemplateContextClusterVersionRef{r}
}

func (r WorkflowstepTemplateContextClusterVersionRef) Major() Ref[string] {
	return Child[string](r.Ref, "major")
}

func (r WorkflowstepTemplateContextClusterVersionRef) Minor() Ref[int] {
	return Child[int](r.Ref, "minor")
}

func (r WorkflowstepTemplateContextClusterVersionRef) GitVersion() Ref[string] {
	return Child[string](r.Ref, "gitVersion")
}

func (r WorkflowstepTemplateContextClusterVersionRef) Platform() Ref[string] {
	return Child[string](r.Ref, "platform")
}

// WorkflowstepTemplateContextEach is generated.
type WorkflowstepTemplateContextEach struct {
	ValOf[WorkflowstepTemplateContextEach] `json:"-"`
	Item                                   Val[any] `json:"item,omitzero"`
	Index                                  Val[int] `json:"index,omitzero"`
	// The item's forEach.key, or its index when the loop has none.
	Key Val[string] `json:"key,omitzero"`
}

// WorkflowstepTemplateContextEachRef reads a WorkflowstepTemplateContextEach through its fields.
type WorkflowstepTemplateContextEachRef struct {
	Ref[WorkflowstepTemplateContextEach]
}

// WorkflowstepTemplateContextEachAt reads r through its fields.
func WorkflowstepTemplateContextEachAt(r Ref[WorkflowstepTemplateContextEach]) WorkflowstepTemplateContextEachRef {
	return WorkflowstepTemplateContextEachRef{r}
}

func (r WorkflowstepTemplateContextEachRef) Item() Ref[any] { return Child[any](r.Ref, "item") }

func (r WorkflowstepTemplateContextEachRef) Index() Ref[int] { return Child[int](r.Ref, "index") }

func (r WorkflowstepTemplateContextEachRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

// WorkflowstepTemplateContext is generated.
type WorkflowstepTemplateContext struct {
	ValOf[WorkflowstepTemplateContext] `json:"-"`
	// The Application's name
	AppName Val[string] `json:"appName,omitzero"`
	// The namespace being rendered for: the Application's, or the one a topology policy places the component in
	Namespace Val[string] `json:"namespace,omitzero"`
	// The Application's own namespace, wherever the component is placed
	AppNamespace Val[string] `json:"appNamespace,omitzero"`
	// Name of the current ApplicationRevision; empty before the first exists
	AppRevision Val[string] `json:"appRevision,omitzero"`
	// Revision ordinal; 0 before the first revision exists
	AppRevisionNum Val[int] `json:"appRevisionNum,omitzero"`
	// Labels on the Application, read by key
	AppLabels Val[map[string]string] `json:"appLabels,omitzero"`
	// Annotations on the Application, read by key
	AppAnnotations Val[map[string]string] `json:"appAnnotations,omitzero"`
	// Version of the target cluster. A struct, so never a cache-key segment
	ClusterVersion Val[WorkflowstepTemplateContextClusterVersion] `json:"clusterVersion,omitzero"`
	// The publish version, when set
	PublishVersion Val[string] `json:"publishVersion,omitzero"`
	// The workflow being executed, when set
	WorkflowName Val[string] `json:"workflowName,omitzero"`
	// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
	Custom Val[any] `json:"custom,omitzero"`
	// The step being run
	StepName Val[string] `json:"stepName,omitzero"`
	// The step's ID in the workflow status
	StepSessionID Val[string] `json:"stepSessionID,omitzero"`
	// The Application; read stepName for the step
	Name Val[string] `json:"name,omitzero"`
	// The pass of a forEach running the step: the item and its index. Set only inside a forEach
	Each Val[WorkflowstepTemplateContextEach] `json:"each,omitzero"`
}

// WorkflowstepTemplateContextRef reads a WorkflowstepTemplateContext through its fields.
type WorkflowstepTemplateContextRef struct {
	Ref[WorkflowstepTemplateContext]
}

// WorkflowstepTemplateContextAt reads r through its fields.
func WorkflowstepTemplateContextAt(r Ref[WorkflowstepTemplateContext]) WorkflowstepTemplateContextRef {
	return WorkflowstepTemplateContextRef{r}
}

func (r WorkflowstepTemplateContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r WorkflowstepTemplateContextRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r WorkflowstepTemplateContextRef) AppNamespace() Ref[string] {
	return Child[string](r.Ref, "appNamespace")
}

func (r WorkflowstepTemplateContextRef) AppRevision() Ref[string] {
	return Child[string](r.Ref, "appRevision")
}

func (r WorkflowstepTemplateContextRef) AppRevisionNum() Ref[int] {
	return Child[int](r.Ref, "appRevisionNum")
}

func (r WorkflowstepTemplateContextRef) AppLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appLabels")
}

func (r WorkflowstepTemplateContextRef) AppAnnotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appAnnotations")
}

func (r WorkflowstepTemplateContextRef) ClusterVersion() WorkflowstepTemplateContextClusterVersionRef {
	return WorkflowstepTemplateContextClusterVersionAt(Child[WorkflowstepTemplateContextClusterVersion](r.Ref, "clusterVersion"))
}

func (r WorkflowstepTemplateContextRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r WorkflowstepTemplateContextRef) WorkflowName() Ref[string] {
	return Child[string](r.Ref, "workflowName")
}

func (r WorkflowstepTemplateContextRef) Custom() Ref[any] { return Child[any](r.Ref, "custom") }

func (r WorkflowstepTemplateContextRef) StepName() Ref[string] {
	return Child[string](r.Ref, "stepName")
}

func (r WorkflowstepTemplateContextRef) StepSessionID() Ref[string] {
	return Child[string](r.Ref, "stepSessionID")
}

func (r WorkflowstepTemplateContextRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r WorkflowstepTemplateContextRef) Each() WorkflowstepTemplateContextEachRef {
	return WorkflowstepTemplateContextEachAt(Child[WorkflowstepTemplateContextEach](r.Ref, "each"))
}

// HTTPGetType is the built-in type HTTPGet, for a parameter.
var HTTPGetType = TypeOf[HTTPGet]{cue: "definition.#HTTPGet"}

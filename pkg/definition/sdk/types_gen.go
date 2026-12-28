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
	PodDisruptive *bool `json:"podDisruptive,omitzero"`
	// requirements are what a cluster has to have for the definition to be used there: planes of its blueprint, by name.
	Requirements Requirements `json:"requirements,omitzero"`
	// type is composition for a component that drives an outside system through #apply, #read and #delete, rather than outputting resources.
	Type string `json:"type,omitzero"`
	// #apply makes the outside system match the parameters, as a vela/composition #Resource. Each of the three is a definition, so it makes its calls only when the composition engine runs it.
	Apply map[string]any `json:"#apply,omitzero"`
	// #read observes the outside system without changing it, as a vela/composition #Observe.
	Read map[string]any `json:"#read,omitzero"`
	// #delete removes what #apply made, once the component goes.
	Delete   map[string]any `json:"#delete,omitzero"`
	Workload Workload       `json:"workload"`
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

type Requirements struct {
	// planes are planes of the cluster's blueprint, by the name each has there.
	Planes []string `json:"planes,omitzero"`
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
	PodDisruptive *bool `json:"podDisruptive,omitzero"`
	// requirements are what a cluster has to have for the definition to be used there: planes of its blueprint, by name.
	Requirements        Requirements              `json:"requirements,omitzero"`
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

type Trigger struct {
	Base
	// watch is the objects the trigger watches; one of watch, poll and schedule says what it reads.
	Watch map[string]any `json:"watch,omitzero"`
	// poll reads output on an interval, firing when it changes.
	Poll map[string]any `json:"poll,omitzero"`
	// schedule fires on a cron schedule.
	Schedule map[string]any `json:"schedule,omitzero"`
	// schema is the shape of output, which an action's properties read.
	Schema map[string]any `json:"schema,omitzero"`
	// fire is whether an event fires the trigger; it always does when unset.
	Fire Val[bool] `json:"fire,omitzero"`
	// output is what the trigger hands its actions, as context.data.
	Output any `json:"output,omitzero"`
}

type TriggerAction struct {
	Base
	// run is the action's program: the calls it makes when a trigger fires.
	Run Program `json:"run,omitzero"`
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
	Scope string `json:"scope,omitzero"`
	// idempotent says the step is safe to run again: doing it twice leaves what doing it once does. An Operation runs a step that is not again only when somebody forces it.
	Idempotent *bool   `json:"idempotent,omitzero"`
	Run        Program `json:"run,omitzero"`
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

// ActionTemplateContext is generated.
type ActionTemplateContext struct {
	ValOf[ActionTemplateContext] `json:"-"`
	// The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind
	SourceType Val[string] `json:"sourceType,omitzero"`
	// What happened: the watch's type and cluster, a poll's changed key, or the cron's firing
	Event Val[any] `json:"event,omitzero"`
	// The object or value the event is about
	Data Val[any] `json:"data,omitzero"`
	// When the event happened, RFC 3339
	Timestamp Val[string] `json:"timestamp,omitzero"`
	// For a watch, the fields that changed since the object was last seen
	Changed Val[map[string]any] `json:"changed,omitzero"`
	// For a watch, the object as it was before
	Old Val[any] `json:"old,omitzero"`
	// For a poll, the value it read the time before
	Previous Val[any] `json:"previous,omitzero"`
	// The Application the action acts on
	AppName Val[string] `json:"appName,omitzero"`
	// The Application's namespace
	Namespace Val[string] `json:"namespace,omitzero"`
}

// ActionTemplateContextRef reads a ActionTemplateContext through its fields.
type ActionTemplateContextRef struct{ Ref[ActionTemplateContext] }

// ActionTemplateContextAt reads r through its fields.
func ActionTemplateContextAt(r Ref[ActionTemplateContext]) ActionTemplateContextRef {
	return ActionTemplateContextRef{r}
}

func (r ActionTemplateContextRef) SourceType() Ref[string] { return Child[string](r.Ref, "sourceType") }

func (r ActionTemplateContextRef) Event() Ref[any] { return Child[any](r.Ref, "event") }

func (r ActionTemplateContextRef) Data() Ref[any] { return Child[any](r.Ref, "data") }

func (r ActionTemplateContextRef) Timestamp() Ref[string] { return Child[string](r.Ref, "timestamp") }

func (r ActionTemplateContextRef) Changed() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "changed")
}

func (r ActionTemplateContextRef) Old() Ref[any] { return Child[any](r.Ref, "old") }

func (r ActionTemplateContextRef) Previous() Ref[any] { return Child[any](r.Ref, "previous") }

func (r ActionTemplateContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r ActionTemplateContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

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

// ComponentContextTenant is generated.
type ComponentContextTenant struct {
	ValOf[ComponentContextTenant] `json:"-"`
	Name                          Val[string] `json:"name,omitzero"`
	// The Tenants above it, outermost first, and itself
	Path       Val[[]string]          `json:"path,omitzero"`
	Attributes Val[map[string]string] `json:"attributes,omitzero"`
}

// ComponentContextTenantRef reads a ComponentContextTenant through its fields.
type ComponentContextTenantRef struct{ Ref[ComponentContextTenant] }

// ComponentContextTenantAt reads r through its fields.
func ComponentContextTenantAt(r Ref[ComponentContextTenant]) ComponentContextTenantRef {
	return ComponentContextTenantRef{r}
}

func (r ComponentContextTenantRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ComponentContextTenantRef) Path() Ref[[]string] { return Child[[]string](r.Ref, "path") }

func (r ComponentContextTenantRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

// ComponentContextProjectEnvironments is generated.
type ComponentContextProjectEnvironments struct {
	ValOf[ComponentContextProjectEnvironments] `json:"-"`
	Namespace                                  Val[string]   `json:"namespace,omitzero"`
	Clusters                                   Val[[]string] `json:"clusters,omitzero"`
}

// ComponentContextProjectEnvironmentsRef reads a ComponentContextProjectEnvironments through its fields.
type ComponentContextProjectEnvironmentsRef struct {
	Ref[ComponentContextProjectEnvironments]
}

// ComponentContextProjectEnvironmentsAt reads r through its fields.
func ComponentContextProjectEnvironmentsAt(r Ref[ComponentContextProjectEnvironments]) ComponentContextProjectEnvironmentsRef {
	return ComponentContextProjectEnvironmentsRef{r}
}

func (r ComponentContextProjectEnvironmentsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r ComponentContextProjectEnvironmentsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

// ComponentContextProject is generated.
type ComponentContextProject struct {
	ValOf[ComponentContextProject] `json:"-"`
	Name                           Val[string]                                         `json:"name,omitzero"`
	Attributes                     Val[map[string]string]                              `json:"attributes,omitzero"`
	Environments                   Val[map[string]ComponentContextProjectEnvironments] `json:"environments,omitzero"`
}

// ComponentContextProjectRef reads a ComponentContextProject through its fields.
type ComponentContextProjectRef struct{ Ref[ComponentContextProject] }

// ComponentContextProjectAt reads r through its fields.
func ComponentContextProjectAt(r Ref[ComponentContextProject]) ComponentContextProjectRef {
	return ComponentContextProjectRef{r}
}

func (r ComponentContextProjectRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ComponentContextProjectRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

func (r ComponentContextProjectRef) Environments() Ref[map[string]ComponentContextProjectEnvironments] {
	return Child[map[string]ComponentContextProjectEnvironments](r.Ref, "environments")
}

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
	// The Tenant the Application's project belongs to
	Tenant Val[ComponentContextTenant] `json:"tenant,omitzero"`
	// The project the Application is in
	Project Val[ComponentContextProject] `json:"project,omitzero"`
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

func (r ComponentContextRef) Tenant() ComponentContextTenantRef {
	return ComponentContextTenantAt(Child[ComponentContextTenant](r.Ref, "tenant"))
}

func (r ComponentContextRef) Project() ComponentContextProjectRef {
	return ComponentContextProjectAt(Child[ComponentContextProject](r.Ref, "project"))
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

// Event is generated.
type Event struct {
	ValOf[Event] `json:"-"`
	// The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind
	SourceType Val[string] `json:"sourceType,omitzero"`
	// What happened: the watch's type and cluster, a poll's changed key, or the cron's firing
	Event Val[any] `json:"event,omitzero"`
	// The object or value the event is about
	Data Val[any] `json:"data,omitzero"`
	// When the event happened, RFC 3339
	Timestamp Val[string] `json:"timestamp,omitzero"`
	// For a watch, the fields that changed since the object was last seen
	Changed Val[map[string]any] `json:"changed,omitzero"`
	// For a watch, the object as it was before
	Old Val[any] `json:"old,omitzero"`
	// For a poll, the value it read the time before
	Previous Val[any] `json:"previous,omitzero"`
}

// EventRef reads a Event through its fields.
type EventRef struct{ Ref[Event] }

// EventAt reads r through its fields.
func EventAt(r Ref[Event]) EventRef { return EventRef{r} }

func (r EventRef) SourceType() Ref[string] { return Child[string](r.Ref, "sourceType") }

func (r EventRef) Event() Ref[any] { return Child[any](r.Ref, "event") }

func (r EventRef) Data() Ref[any] { return Child[any](r.Ref, "data") }

func (r EventRef) Timestamp() Ref[string] { return Child[string](r.Ref, "timestamp") }

func (r EventRef) Changed() Ref[map[string]any] { return Child[map[string]any](r.Ref, "changed") }

func (r EventRef) Old() Ref[any] { return Child[any](r.Ref, "old") }

func (r EventRef) Previous() Ref[any] { return Child[any](r.Ref, "previous") }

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

// OperationIdentity is generated.
type OperationIdentity struct {
	ValOf[OperationIdentity] `json:"-"`
	// The Operation's name
	OperationName Val[string] `json:"operationName,omitzero"`
	// What the Operation acts on: Component, Application or None
	OperationScope Val[string] `json:"operationScope,omitzero"`
	// The Operation's parameters, with their defaults filled in. Typed at admission by the template's own schema
	OperationParams Val[map[string]any] `json:"operationParams,omitzero"`
	// When the Operation started, in RFC 3339
	StartTime Val[string] `json:"startTime,omitzero"`
	// The namespace the Operation is in
	Namespace Val[string] `json:"namespace,omitzero"`
}

// OperationIdentityRef reads a OperationIdentity through its fields.
type OperationIdentityRef struct{ Ref[OperationIdentity] }

// OperationIdentityAt reads r through its fields.
func OperationIdentityAt(r Ref[OperationIdentity]) OperationIdentityRef {
	return OperationIdentityRef{r}
}

func (r OperationIdentityRef) OperationName() Ref[string] {
	return Child[string](r.Ref, "operationName")
}

func (r OperationIdentityRef) OperationScope() Ref[string] {
	return Child[string](r.Ref, "operationScope")
}

func (r OperationIdentityRef) OperationParams() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "operationParams")
}

func (r OperationIdentityRef) StartTime() Ref[string] { return Child[string](r.Ref, "startTime") }

func (r OperationIdentityRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// OperationTargetStatus is generated.
type OperationTargetStatus struct {
	ValOf[OperationTargetStatus] `json:"-"`
	Healthy                      Val[bool]           `json:"healthy,omitzero"`
	Message                      Val[string]         `json:"message,omitzero"`
	Details                      Val[map[string]any] `json:"details,omitzero"`
}

// OperationTargetStatusRef reads a OperationTargetStatus through its fields.
type OperationTargetStatusRef struct{ Ref[OperationTargetStatus] }

// OperationTargetStatusAt reads r through its fields.
func OperationTargetStatusAt(r Ref[OperationTargetStatus]) OperationTargetStatusRef {
	return OperationTargetStatusRef{r}
}

func (r OperationTargetStatusRef) Healthy() Ref[bool] { return Child[bool](r.Ref, "healthy") }

func (r OperationTargetStatusRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

func (r OperationTargetStatusRef) Details() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "details")
}

// OperationTarget is generated.
type OperationTarget struct {
	ValOf[OperationTarget] `json:"-"`
	// The component acted on
	ComponentName Val[string] `json:"componentName,omitzero"`
	// The component's definition type
	ComponentType Val[string] `json:"componentType,omitzero"`
	// The component's properties
	ComponentParams Val[map[string]any] `json:"componentParams,omitzero"`
	// The component's health in this cluster
	Status Val[OperationTargetStatus] `json:"status,omitzero"`
	// The component's main object as it is now
	Output Val[any] `json:"output,omitzero"`
	// The component's other objects as they are now, by the name its template or trait gives them
	Outputs Val[map[string]any] `json:"outputs,omitzero"`
	// Replica key, set by the replication policy
	ReplicaKey Val[string] `json:"replicaKey,omitzero"`
}

// OperationTargetRef reads a OperationTarget through its fields.
type OperationTargetRef struct{ Ref[OperationTarget] }

// OperationTargetAt reads r through its fields.
func OperationTargetAt(r Ref[OperationTarget]) OperationTargetRef { return OperationTargetRef{r} }

func (r OperationTargetRef) ComponentName() Ref[string] { return Child[string](r.Ref, "componentName") }

func (r OperationTargetRef) ComponentType() Ref[string] { return Child[string](r.Ref, "componentType") }

func (r OperationTargetRef) ComponentParams() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "componentParams")
}

func (r OperationTargetRef) Status() OperationTargetStatusRef {
	return OperationTargetStatusAt(Child[OperationTargetStatus](r.Ref, "status"))
}

func (r OperationTargetRef) Output() Ref[any] { return Child[any](r.Ref, "output") }

func (r OperationTargetRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

func (r OperationTargetRef) ReplicaKey() Ref[string] { return Child[string](r.Ref, "replicaKey") }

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

// PolicyTemplateContextTenant is generated.
type PolicyTemplateContextTenant struct {
	ValOf[PolicyTemplateContextTenant] `json:"-"`
	Name                               Val[string] `json:"name,omitzero"`
	// The Tenants above it, outermost first, and itself
	Path       Val[[]string]          `json:"path,omitzero"`
	Attributes Val[map[string]string] `json:"attributes,omitzero"`
}

// PolicyTemplateContextTenantRef reads a PolicyTemplateContextTenant through its fields.
type PolicyTemplateContextTenantRef struct {
	Ref[PolicyTemplateContextTenant]
}

// PolicyTemplateContextTenantAt reads r through its fields.
func PolicyTemplateContextTenantAt(r Ref[PolicyTemplateContextTenant]) PolicyTemplateContextTenantRef {
	return PolicyTemplateContextTenantRef{r}
}

func (r PolicyTemplateContextTenantRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PolicyTemplateContextTenantRef) Path() Ref[[]string] { return Child[[]string](r.Ref, "path") }

func (r PolicyTemplateContextTenantRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

// PolicyTemplateContextProjectEnvironments is generated.
type PolicyTemplateContextProjectEnvironments struct {
	ValOf[PolicyTemplateContextProjectEnvironments] `json:"-"`
	Namespace                                       Val[string]   `json:"namespace,omitzero"`
	Clusters                                        Val[[]string] `json:"clusters,omitzero"`
}

// PolicyTemplateContextProjectEnvironmentsRef reads a PolicyTemplateContextProjectEnvironments through its fields.
type PolicyTemplateContextProjectEnvironmentsRef struct {
	Ref[PolicyTemplateContextProjectEnvironments]
}

// PolicyTemplateContextProjectEnvironmentsAt reads r through its fields.
func PolicyTemplateContextProjectEnvironmentsAt(r Ref[PolicyTemplateContextProjectEnvironments]) PolicyTemplateContextProjectEnvironmentsRef {
	return PolicyTemplateContextProjectEnvironmentsRef{r}
}

func (r PolicyTemplateContextProjectEnvironmentsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r PolicyTemplateContextProjectEnvironmentsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

// PolicyTemplateContextProject is generated.
type PolicyTemplateContextProject struct {
	ValOf[PolicyTemplateContextProject] `json:"-"`
	Name                                Val[string]                                              `json:"name,omitzero"`
	Attributes                          Val[map[string]string]                                   `json:"attributes,omitzero"`
	Environments                        Val[map[string]PolicyTemplateContextProjectEnvironments] `json:"environments,omitzero"`
}

// PolicyTemplateContextProjectRef reads a PolicyTemplateContextProject through its fields.
type PolicyTemplateContextProjectRef struct {
	Ref[PolicyTemplateContextProject]
}

// PolicyTemplateContextProjectAt reads r through its fields.
func PolicyTemplateContextProjectAt(r Ref[PolicyTemplateContextProject]) PolicyTemplateContextProjectRef {
	return PolicyTemplateContextProjectRef{r}
}

func (r PolicyTemplateContextProjectRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PolicyTemplateContextProjectRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

func (r PolicyTemplateContextProjectRef) Environments() Ref[map[string]PolicyTemplateContextProjectEnvironments] {
	return Child[map[string]PolicyTemplateContextProjectEnvironments](r.Ref, "environments")
}

// PolicyTemplateContextClusterVersion is generated.
type PolicyTemplateContextClusterVersion struct {
	ValOf[PolicyTemplateContextClusterVersion] `json:"-"`
	Major                                      Val[string] `json:"major,omitzero"`
	Minor                                      Val[int]    `json:"minor,omitzero"`
	GitVersion                                 Val[string] `json:"gitVersion,omitzero"`
	Platform                                   Val[string] `json:"platform,omitzero"`
}

// PolicyTemplateContextClusterVersionRef reads a PolicyTemplateContextClusterVersion through its fields.
type PolicyTemplateContextClusterVersionRef struct {
	Ref[PolicyTemplateContextClusterVersion]
}

// PolicyTemplateContextClusterVersionAt reads r through its fields.
func PolicyTemplateContextClusterVersionAt(r Ref[PolicyTemplateContextClusterVersion]) PolicyTemplateContextClusterVersionRef {
	return PolicyTemplateContextClusterVersionRef{r}
}

func (r PolicyTemplateContextClusterVersionRef) Major() Ref[string] {
	return Child[string](r.Ref, "major")
}

func (r PolicyTemplateContextClusterVersionRef) Minor() Ref[int] { return Child[int](r.Ref, "minor") }

func (r PolicyTemplateContextClusterVersionRef) GitVersion() Ref[string] {
	return Child[string](r.Ref, "gitVersion")
}

func (r PolicyTemplateContextClusterVersionRef) Platform() Ref[string] {
	return Child[string](r.Ref, "platform")
}

// PolicyTemplateContext is generated.
type PolicyTemplateContext struct {
	ValOf[PolicyTemplateContext] `json:"-"`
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
	// The Tenant the Application's project belongs to
	Tenant Val[PolicyTemplateContextTenant] `json:"tenant,omitzero"`
	// The project the Application is in
	Project Val[PolicyTemplateContextProject] `json:"project,omitzero"`
	// Version of the target cluster. A struct, so never a cache-key segment
	ClusterVersion Val[PolicyTemplateContextClusterVersion] `json:"clusterVersion,omitzero"`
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
	PolicyType         Val[string] `json:"policyType,omitzero"`
	PolicyRevisionName Val[string] `json:"policyRevisionName,omitzero"`
	PolicyRevisionHash Val[string] `json:"policyRevisionHash,omitzero"`
	PolicyRevision     Val[int]    `json:"policyRevision,omitzero"`
	// The policy being rendered
	Name Val[string] `json:"name,omitzero"`
	// Each component's rendered resources, by component name: ready, workload, and traits by type and resource
	Artifacts Val[map[string]map[string]any] `json:"artifacts,omitzero"`
	// The Application's components, as its spec writes them; for an Application-scoped policy
	AppComponents Val[[]map[string]any] `json:"appComponents,omitzero"`
	// The Application's workflow, as its spec writes it; for an Application-scoped policy
	AppWorkflow Val[any] `json:"appWorkflow,omitzero"`
	// The Application's policies, as its spec writes them; for an Application-scoped policy
	AppPolicies Val[[]map[string]any] `json:"appPolicies,omitzero"`
}

// PolicyTemplateContextRef reads a PolicyTemplateContext through its fields.
type PolicyTemplateContextRef struct{ Ref[PolicyTemplateContext] }

// PolicyTemplateContextAt reads r through its fields.
func PolicyTemplateContextAt(r Ref[PolicyTemplateContext]) PolicyTemplateContextRef {
	return PolicyTemplateContextRef{r}
}

func (r PolicyTemplateContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r PolicyTemplateContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r PolicyTemplateContextRef) AppNamespace() Ref[string] {
	return Child[string](r.Ref, "appNamespace")
}

func (r PolicyTemplateContextRef) AppRevision() Ref[string] {
	return Child[string](r.Ref, "appRevision")
}

func (r PolicyTemplateContextRef) AppRevisionNum() Ref[int] {
	return Child[int](r.Ref, "appRevisionNum")
}

func (r PolicyTemplateContextRef) AppLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appLabels")
}

func (r PolicyTemplateContextRef) AppAnnotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appAnnotations")
}

func (r PolicyTemplateContextRef) Tenant() PolicyTemplateContextTenantRef {
	return PolicyTemplateContextTenantAt(Child[PolicyTemplateContextTenant](r.Ref, "tenant"))
}

func (r PolicyTemplateContextRef) Project() PolicyTemplateContextProjectRef {
	return PolicyTemplateContextProjectAt(Child[PolicyTemplateContextProject](r.Ref, "project"))
}

func (r PolicyTemplateContextRef) ClusterVersion() PolicyTemplateContextClusterVersionRef {
	return PolicyTemplateContextClusterVersionAt(Child[PolicyTemplateContextClusterVersion](r.Ref, "clusterVersion"))
}

func (r PolicyTemplateContextRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r PolicyTemplateContextRef) WorkflowName() Ref[string] {
	return Child[string](r.Ref, "workflowName")
}

func (r PolicyTemplateContextRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r PolicyTemplateContextRef) Custom() Ref[any] { return Child[any](r.Ref, "custom") }

func (r PolicyTemplateContextRef) PolicyName() Ref[string] { return Child[string](r.Ref, "policyName") }

func (r PolicyTemplateContextRef) PolicyType() Ref[string] { return Child[string](r.Ref, "policyType") }

func (r PolicyTemplateContextRef) PolicyRevisionName() Ref[string] {
	return Child[string](r.Ref, "policyRevisionName")
}

func (r PolicyTemplateContextRef) PolicyRevisionHash() Ref[string] {
	return Child[string](r.Ref, "policyRevisionHash")
}

func (r PolicyTemplateContextRef) PolicyRevision() Ref[int] {
	return Child[int](r.Ref, "policyRevision")
}

func (r PolicyTemplateContextRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PolicyTemplateContextRef) Artifacts() Ref[map[string]map[string]any] {
	return Child[map[string]map[string]any](r.Ref, "artifacts")
}

func (r PolicyTemplateContextRef) AppComponents() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "appComponents")
}

func (r PolicyTemplateContextRef) AppWorkflow() Ref[any] { return Child[any](r.Ref, "appWorkflow") }

func (r PolicyTemplateContextRef) AppPolicies() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "appPolicies")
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

// SourceTemplateContext is generated.
type SourceTemplateContext struct {
	ValOf[SourceTemplateContext] `json:"-"`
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
	// The cluster being rendered for
	Cluster Val[string] `json:"cluster,omitzero"`
	// The source's name in the Application
	Name Val[string] `json:"name,omitzero"`
}

// SourceTemplateContextRef reads a SourceTemplateContext through its fields.
type SourceTemplateContextRef struct{ Ref[SourceTemplateContext] }

// SourceTemplateContextAt reads r through its fields.
func SourceTemplateContextAt(r Ref[SourceTemplateContext]) SourceTemplateContextRef {
	return SourceTemplateContextRef{r}
}

func (r SourceTemplateContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r SourceTemplateContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r SourceTemplateContextRef) AppNamespace() Ref[string] {
	return Child[string](r.Ref, "appNamespace")
}

func (r SourceTemplateContextRef) AppRevision() Ref[string] {
	return Child[string](r.Ref, "appRevision")
}

func (r SourceTemplateContextRef) AppRevisionNum() Ref[int] {
	return Child[int](r.Ref, "appRevisionNum")
}

func (r SourceTemplateContextRef) AppLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appLabels")
}

func (r SourceTemplateContextRef) AppAnnotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "appAnnotations")
}

func (r SourceTemplateContextRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r SourceTemplateContextRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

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

// TenancyIdentityTenant is generated.
type TenancyIdentityTenant struct {
	ValOf[TenancyIdentityTenant] `json:"-"`
	Name                         Val[string] `json:"name,omitzero"`
	// The Tenants above it, outermost first, and itself
	Path       Val[[]string]          `json:"path,omitzero"`
	Attributes Val[map[string]string] `json:"attributes,omitzero"`
}

// TenancyIdentityTenantRef reads a TenancyIdentityTenant through its fields.
type TenancyIdentityTenantRef struct{ Ref[TenancyIdentityTenant] }

// TenancyIdentityTenantAt reads r through its fields.
func TenancyIdentityTenantAt(r Ref[TenancyIdentityTenant]) TenancyIdentityTenantRef {
	return TenancyIdentityTenantRef{r}
}

func (r TenancyIdentityTenantRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r TenancyIdentityTenantRef) Path() Ref[[]string] { return Child[[]string](r.Ref, "path") }

func (r TenancyIdentityTenantRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

// TenancyIdentityProjectEnvironments is generated.
type TenancyIdentityProjectEnvironments struct {
	ValOf[TenancyIdentityProjectEnvironments] `json:"-"`
	Namespace                                 Val[string]   `json:"namespace,omitzero"`
	Clusters                                  Val[[]string] `json:"clusters,omitzero"`
}

// TenancyIdentityProjectEnvironmentsRef reads a TenancyIdentityProjectEnvironments through its fields.
type TenancyIdentityProjectEnvironmentsRef struct {
	Ref[TenancyIdentityProjectEnvironments]
}

// TenancyIdentityProjectEnvironmentsAt reads r through its fields.
func TenancyIdentityProjectEnvironmentsAt(r Ref[TenancyIdentityProjectEnvironments]) TenancyIdentityProjectEnvironmentsRef {
	return TenancyIdentityProjectEnvironmentsRef{r}
}

func (r TenancyIdentityProjectEnvironmentsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r TenancyIdentityProjectEnvironmentsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

// TenancyIdentityProject is generated.
type TenancyIdentityProject struct {
	ValOf[TenancyIdentityProject] `json:"-"`
	Name                          Val[string]                                        `json:"name,omitzero"`
	Attributes                    Val[map[string]string]                             `json:"attributes,omitzero"`
	Environments                  Val[map[string]TenancyIdentityProjectEnvironments] `json:"environments,omitzero"`
}

// TenancyIdentityProjectRef reads a TenancyIdentityProject through its fields.
type TenancyIdentityProjectRef struct{ Ref[TenancyIdentityProject] }

// TenancyIdentityProjectAt reads r through its fields.
func TenancyIdentityProjectAt(r Ref[TenancyIdentityProject]) TenancyIdentityProjectRef {
	return TenancyIdentityProjectRef{r}
}

func (r TenancyIdentityProjectRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r TenancyIdentityProjectRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

func (r TenancyIdentityProjectRef) Environments() Ref[map[string]TenancyIdentityProjectEnvironments] {
	return Child[map[string]TenancyIdentityProjectEnvironments](r.Ref, "environments")
}

// TenancyIdentity is generated.
type TenancyIdentity struct {
	ValOf[TenancyIdentity] `json:"-"`
	// The Tenant the Application's project belongs to
	Tenant Val[TenancyIdentityTenant] `json:"tenant,omitzero"`
	// The project the Application is in
	Project Val[TenancyIdentityProject] `json:"project,omitzero"`
}

// TenancyIdentityRef reads a TenancyIdentity through its fields.
type TenancyIdentityRef struct{ Ref[TenancyIdentity] }

// TenancyIdentityAt reads r through its fields.
func TenancyIdentityAt(r Ref[TenancyIdentity]) TenancyIdentityRef { return TenancyIdentityRef{r} }

func (r TenancyIdentityRef) Tenant() TenancyIdentityTenantRef {
	return TenancyIdentityTenantAt(Child[TenancyIdentityTenant](r.Ref, "tenant"))
}

func (r TenancyIdentityRef) Project() TenancyIdentityProjectRef {
	return TenancyIdentityProjectAt(Child[TenancyIdentityProject](r.Ref, "project"))
}

// TraitContextTenant is generated.
type TraitContextTenant struct {
	ValOf[TraitContextTenant] `json:"-"`
	Name                      Val[string] `json:"name,omitzero"`
	// The Tenants above it, outermost first, and itself
	Path       Val[[]string]          `json:"path,omitzero"`
	Attributes Val[map[string]string] `json:"attributes,omitzero"`
}

// TraitContextTenantRef reads a TraitContextTenant through its fields.
type TraitContextTenantRef struct{ Ref[TraitContextTenant] }

// TraitContextTenantAt reads r through its fields.
func TraitContextTenantAt(r Ref[TraitContextTenant]) TraitContextTenantRef {
	return TraitContextTenantRef{r}
}

func (r TraitContextTenantRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r TraitContextTenantRef) Path() Ref[[]string] { return Child[[]string](r.Ref, "path") }

func (r TraitContextTenantRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

// TraitContextProjectEnvironments is generated.
type TraitContextProjectEnvironments struct {
	ValOf[TraitContextProjectEnvironments] `json:"-"`
	Namespace                              Val[string]   `json:"namespace,omitzero"`
	Clusters                               Val[[]string] `json:"clusters,omitzero"`
}

// TraitContextProjectEnvironmentsRef reads a TraitContextProjectEnvironments through its fields.
type TraitContextProjectEnvironmentsRef struct {
	Ref[TraitContextProjectEnvironments]
}

// TraitContextProjectEnvironmentsAt reads r through its fields.
func TraitContextProjectEnvironmentsAt(r Ref[TraitContextProjectEnvironments]) TraitContextProjectEnvironmentsRef {
	return TraitContextProjectEnvironmentsRef{r}
}

func (r TraitContextProjectEnvironmentsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r TraitContextProjectEnvironmentsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

// TraitContextProject is generated.
type TraitContextProject struct {
	ValOf[TraitContextProject] `json:"-"`
	Name                       Val[string]                                     `json:"name,omitzero"`
	Attributes                 Val[map[string]string]                          `json:"attributes,omitzero"`
	Environments               Val[map[string]TraitContextProjectEnvironments] `json:"environments,omitzero"`
}

// TraitContextProjectRef reads a TraitContextProject through its fields.
type TraitContextProjectRef struct{ Ref[TraitContextProject] }

// TraitContextProjectAt reads r through its fields.
func TraitContextProjectAt(r Ref[TraitContextProject]) TraitContextProjectRef {
	return TraitContextProjectRef{r}
}

func (r TraitContextProjectRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r TraitContextProjectRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

func (r TraitContextProjectRef) Environments() Ref[map[string]TraitContextProjectEnvironments] {
	return Child[map[string]TraitContextProjectEnvironments](r.Ref, "environments")
}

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
	// The Tenant the Application's project belongs to
	Tenant Val[TraitContextTenant] `json:"tenant,omitzero"`
	// The project the Application is in
	Project Val[TraitContextProject] `json:"project,omitzero"`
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

func (r TraitContextRef) Tenant() TraitContextTenantRef {
	return TraitContextTenantAt(Child[TraitContextTenant](r.Ref, "tenant"))
}

func (r TraitContextRef) Project() TraitContextProjectRef {
	return TraitContextProjectAt(Child[TraitContextProject](r.Ref, "project"))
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

// TriggerTemplateContext is generated.
type TriggerTemplateContext struct {
	ValOf[TriggerTemplateContext] `json:"-"`
	// The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind
	SourceType Val[string] `json:"sourceType,omitzero"`
	// What happened: the watch's type and cluster, a poll's changed key, or the cron's firing
	Event Val[any] `json:"event,omitzero"`
	// The object or value the event is about
	Data Val[any] `json:"data,omitzero"`
	// When the event happened, RFC 3339
	Timestamp Val[string] `json:"timestamp,omitzero"`
	// For a watch, the fields that changed since the object was last seen
	Changed Val[map[string]any] `json:"changed,omitzero"`
	// For a watch, the object as it was before
	Old Val[any] `json:"old,omitzero"`
	// For a poll, the value it read the time before
	Previous Val[any] `json:"previous,omitzero"`
	// The Application whose trigger this is
	AppName Val[string] `json:"appName,omitzero"`
	// The Application's namespace
	Namespace Val[string] `json:"namespace,omitzero"`
}

// TriggerTemplateContextRef reads a TriggerTemplateContext through its fields.
type TriggerTemplateContextRef struct{ Ref[TriggerTemplateContext] }

// TriggerTemplateContextAt reads r through its fields.
func TriggerTemplateContextAt(r Ref[TriggerTemplateContext]) TriggerTemplateContextRef {
	return TriggerTemplateContextRef{r}
}

func (r TriggerTemplateContextRef) SourceType() Ref[string] {
	return Child[string](r.Ref, "sourceType")
}

func (r TriggerTemplateContextRef) Event() Ref[any] { return Child[any](r.Ref, "event") }

func (r TriggerTemplateContextRef) Data() Ref[any] { return Child[any](r.Ref, "data") }

func (r TriggerTemplateContextRef) Timestamp() Ref[string] { return Child[string](r.Ref, "timestamp") }

func (r TriggerTemplateContextRef) Changed() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "changed")
}

func (r TriggerTemplateContextRef) Old() Ref[any] { return Child[any](r.Ref, "old") }

func (r TriggerTemplateContextRef) Previous() Ref[any] { return Child[any](r.Ref, "previous") }

func (r TriggerTemplateContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r TriggerTemplateContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// WorkflowstepTemplateContextTenant is generated.
type WorkflowstepTemplateContextTenant struct {
	ValOf[WorkflowstepTemplateContextTenant] `json:"-"`
	Name                                     Val[string] `json:"name,omitzero"`
	// The Tenants above it, outermost first, and itself
	Path       Val[[]string]          `json:"path,omitzero"`
	Attributes Val[map[string]string] `json:"attributes,omitzero"`
}

// WorkflowstepTemplateContextTenantRef reads a WorkflowstepTemplateContextTenant through its fields.
type WorkflowstepTemplateContextTenantRef struct {
	Ref[WorkflowstepTemplateContextTenant]
}

// WorkflowstepTemplateContextTenantAt reads r through its fields.
func WorkflowstepTemplateContextTenantAt(r Ref[WorkflowstepTemplateContextTenant]) WorkflowstepTemplateContextTenantRef {
	return WorkflowstepTemplateContextTenantRef{r}
}

func (r WorkflowstepTemplateContextTenantRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r WorkflowstepTemplateContextTenantRef) Path() Ref[[]string] {
	return Child[[]string](r.Ref, "path")
}

func (r WorkflowstepTemplateContextTenantRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

// WorkflowstepTemplateContextProjectEnvironments is generated.
type WorkflowstepTemplateContextProjectEnvironments struct {
	ValOf[WorkflowstepTemplateContextProjectEnvironments] `json:"-"`
	Namespace                                             Val[string]   `json:"namespace,omitzero"`
	Clusters                                              Val[[]string] `json:"clusters,omitzero"`
}

// WorkflowstepTemplateContextProjectEnvironmentsRef reads a WorkflowstepTemplateContextProjectEnvironments through its fields.
type WorkflowstepTemplateContextProjectEnvironmentsRef struct {
	Ref[WorkflowstepTemplateContextProjectEnvironments]
}

// WorkflowstepTemplateContextProjectEnvironmentsAt reads r through its fields.
func WorkflowstepTemplateContextProjectEnvironmentsAt(r Ref[WorkflowstepTemplateContextProjectEnvironments]) WorkflowstepTemplateContextProjectEnvironmentsRef {
	return WorkflowstepTemplateContextProjectEnvironmentsRef{r}
}

func (r WorkflowstepTemplateContextProjectEnvironmentsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r WorkflowstepTemplateContextProjectEnvironmentsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

// WorkflowstepTemplateContextProject is generated.
type WorkflowstepTemplateContextProject struct {
	ValOf[WorkflowstepTemplateContextProject] `json:"-"`
	Name                                      Val[string]                                                    `json:"name,omitzero"`
	Attributes                                Val[map[string]string]                                         `json:"attributes,omitzero"`
	Environments                              Val[map[string]WorkflowstepTemplateContextProjectEnvironments] `json:"environments,omitzero"`
}

// WorkflowstepTemplateContextProjectRef reads a WorkflowstepTemplateContextProject through its fields.
type WorkflowstepTemplateContextProjectRef struct {
	Ref[WorkflowstepTemplateContextProject]
}

// WorkflowstepTemplateContextProjectAt reads r through its fields.
func WorkflowstepTemplateContextProjectAt(r Ref[WorkflowstepTemplateContextProject]) WorkflowstepTemplateContextProjectRef {
	return WorkflowstepTemplateContextProjectRef{r}
}

func (r WorkflowstepTemplateContextProjectRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r WorkflowstepTemplateContextProjectRef) Attributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "attributes")
}

func (r WorkflowstepTemplateContextProjectRef) Environments() Ref[map[string]WorkflowstepTemplateContextProjectEnvironments] {
	return Child[map[string]WorkflowstepTemplateContextProjectEnvironments](r.Ref, "environments")
}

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
	// The Tenant the Application's project belongs to
	Tenant Val[WorkflowstepTemplateContextTenant] `json:"tenant,omitzero"`
	// The project the Application is in
	Project Val[WorkflowstepTemplateContextProject] `json:"project,omitzero"`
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

func (r WorkflowstepTemplateContextRef) Tenant() WorkflowstepTemplateContextTenantRef {
	return WorkflowstepTemplateContextTenantAt(Child[WorkflowstepTemplateContextTenant](r.Ref, "tenant"))
}

func (r WorkflowstepTemplateContextRef) Project() WorkflowstepTemplateContextProjectRef {
	return WorkflowstepTemplateContextProjectAt(Child[WorkflowstepTemplateContextProject](r.Ref, "project"))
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

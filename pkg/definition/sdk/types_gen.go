// Code generated from the vela/definition schema; DO NOT EDIT.

package sdk

type Base struct {
	Description string            `json:"description"`
	Alias       string            `json:"alias,omitzero"`
	Labels      map[string]string `json:"labels,omitzero"`
	Annotations map[string]string `json:"annotations,omitzero"`
	Params      Params            `json:"params"`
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
	Healthy Expr[bool]           `json:"healthy,omitzero"`
	Message Expr[string]         `json:"message,omitzero"`
	Details Expr[map[string]any] `json:"details,omitzero"`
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

type WorkflowStep struct {
	Base
	// category and scope are shown as the category annotation and scope label.
	Category string  `json:"category,omitzero"`
	Scope    string  `json:"scope,omitzero"`
	Run      Program `json:"run,omitzero"`
}

type Workload struct {
	// definition defaults to the resource's apiVersion and kind when they are literals.
	Definition WorkloadDefinition `json:"definition,omitzero"`
	Type       string             `json:"type,omitzero"`
	Resource   Resource           `json:"resource"`
}

type WorkloadDefinition struct {
	ApiVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
}

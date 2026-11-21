package definition

@go(sdk)

// #Parameter is one property of the definition's users, keyed by its name.
#Parameter: {
	// type is the CUE type of the value, with any constraints: int & >0.
	type!: _ @go(,type=any)
	description?: string
	// required means a user must set it; a parameter with a default never is.
	required: *false | bool
	// optional keeps a parameter with a default absent until a user sets it.
	optional: *false | bool
	default?: type
	short?:   string
	// hidden keeps the parameter out of generated docs and forms.
	hidden: *false | bool
	// immutable refuses a change once an Application has set it.
	immutable: *false | bool
	// final refuses any definition extending this one adding to it.
	final: *false | bool
	// value is what the definition reads: params.<name>.value. The stored
	// parameter field checks it and supplies the default.
	value?: _ @go(-)
}

// #Params is a definition's parameters, keyed by name.
#Params: [string]: #Parameter

#Resource: {
	apiVersion: string
	kind:       string
	...
}

#Output: {
	// when, if given, decides whether the output is rendered.
	when?:    bool @go(,type=any)
	resource: #Resource
}

// #Outputs are the resources rendered beside the workload, keyed by name.
#Outputs: [string]: #Output

#Workload: {
	// definition defaults to the resource's apiVersion and kind when they are literals.
	definition?: {apiVersion: string, kind: string}
	type?:    string
	resource: #Resource
}

#Status: {
	healthy?: bool   @go(,type=any)
	message?: string @go(,type=any)
	details?: [string]: _
}

// #Program is what a workflow step or source runs: its fields become the
// template's top-level fields, which the workflow engine reads.
#Program: {...} @go(,type=any)

// #Context is open: the controller fills it at render time.
#Context: {...} @go(-)

// #Base is what every role has.
#Base: {
	description!: string
	alias?:       string
	labels?: [string]:      string
	annotations?: [string]: string
	params: #Params
	// attributes is passed through to the definition's spec as written.
	attributes?: {...}
}

// #Common is what the roles rendering resources share.
#Common: {
	#Base
	extends?:  string
	abstract?: bool @go(,optional=nillable)
	outputs?:  #Outputs
	status?:   #Status
}

#Component: {
	#Common
	podDisruptive?: bool @go(,optional=nillable)
	workload:       #Workload
}

#Trait: {
	#Common
	podDisruptive?:   bool @go(,optional=nillable)
	stage?:           "PreDispatch" | "DefaultDispatch" | "PostDispatch"
	appliesTo?:       [...string]
	conflictsWith?:   [...string]
	workloadRefPath?: string
	patch?: {...} @go(,type=any)
	patchOutputs?: [string]: {...}
	errors?: [...string] @go(,type=any)
}

#Policy: {
	#Base
	manageHealthCheck?: bool @go(,optional=nillable)
	// scope Application makes the policy transform the Application through output.
	scope?:    "Application"
	global?:   bool @go(,optional=nillable)
	priority?: int  @go(,optional=nillable)
	// enabled, if given, decides whether an Application-scoped policy applies.
	enabled?: bool @go(,type=any)
	output?: {...} @go(,type=any)
	// ctx is the shape of what output.ctx sets, read as context.custom.
	ctx?:    {...} @go(,type=any)
	status?: #Status
}

#WorkflowStep: {
	#Base
	// category and scope are shown as the category annotation and scope label.
	category?: string
	scope?:    string
	run?:      #Program @go(,type=any)
}

// #Storage is how long a source's output is kept and what happens when a
// refresh fails.
#Storage: {
	storageTTL?:     string
	onStaleFailure?: string
}

#Source: {
	#Base
	// schema is the shape of the source's output.
	schema!: {...} @go(,type=any)
	storage?: #Storage
	// run computes output, which must match schema.
	run?: #Program @go(,type=any)
}

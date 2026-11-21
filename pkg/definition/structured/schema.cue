package definition

@go(sdk)

// #Parameter is one property of the definition's users, keyed by its name.
#Parameter: {
	// type is the CUE type of the value, with any constraints: int & >0.
	type!: _ @go(,type=any)
	description?: string
	// required means a user must set it; a parameter with a default never is.
	required: *false | bool
	default?: type
	short?:   string
	// hidden keeps the parameter out of generated docs and forms.
	hidden: *false | bool
	// immutable refuses a change once an Application has set it.
	immutable: *false | bool
	// final refuses any definition extending this one adding to it.
	final: *false | bool
	// value is what the definition reads: params.<name>.value.
	value?: type @go(-)
	if default != _|_ {
		value: *default | type
	}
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

// #Context is open: the controller fills it at render time.
#Context: {...} @go(-)

#Common: {
	description!: string
	alias?:       string
	labels?: [string]:      string
	annotations?: [string]: string
	extends?:  string
	abstract?: bool @go(,optional=nillable)
	params:   #Params
	outputs?: #Outputs
	status?: #Status
	// attributes is passed through to the definition's spec as written.
	attributes?: {...}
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
	patch?: {...}
	patchOutputs?: [string]: {...}
	errors?: [...string] @go(,type=any)
}

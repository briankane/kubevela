package definition

// #Parameter is one property of the definition's users, keyed by its name.
#Parameter: {
	// type is the CUE type of the value, with any constraints: int & >0.
	type!: _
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
	value?: type
	if default != _|_ {
		value: *default | type
	}
}

#Resource: {
	apiVersion: string
	kind:       string
	...
}

#Output: {
	// when, if given, decides whether the output is rendered.
	when?:    bool
	resource: #Resource
}

#Status: {
	healthy?: bool
	message?: string
	details?: [string]: _
}

// #Context is open: the controller fills it at render time.
#Context: {...}

#Common: {
	description!: string
	alias?:       string
	labels?: [string]:      string
	annotations?: [string]: string
	extends?:  string
	abstract?: bool
	params: [string]: #Parameter
	outputs?: [string]: #Output
	status?: #Status
	// attributes is passed through to the definition's spec as written.
	attributes?: {...}
}

#Component: {
	#Common
	podDisruptive?: bool
	workload: {
		// definition defaults to the resource's apiVersion and kind when they are literals.
		definition?: {apiVersion: string, kind: string}
		type?:    string
		resource: #Resource
	}
}

#Trait: {
	#Common
	podDisruptive?:   bool
	stage?:           "PreDispatch" | "DefaultDispatch" | "PostDispatch"
	appliesTo?:       [...string]
	conflictsWith?:   [...string]
	workloadRefPath?: string
	patch?: {...}
	patchOutputs?: [string]: {...}
	errors?: [...string]
}

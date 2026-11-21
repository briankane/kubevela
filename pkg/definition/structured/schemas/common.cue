#Parameter: {
	type!:        _
	description?: string
	required:     *false | bool
	default?:     type
	short?:       string
	hidden:       *false | bool
	immutable:    *false | bool
	final:        *false | bool
	value?:       type
	if default != _|_ {
		value: *default | type
	}
}
#Params: [string]: #Parameter
#Resource: {
	apiVersion: string
	kind:       string
	...
}
#Output: {
	when?:    bool
	resource: #Resource
}
#Outputs: [string]: #Output
#Workload: {
	definition?: {apiVersion: string, kind: string}
	type?:    string
	resource: #Resource
}
#Status: {
	healthy?: bool
	message?: string
	details?: [string]: _
}
#Common: {
	description!: string
	alias?:       string
	labels?: [string]:      string
	annotations?: [string]: string
	extends?:  string
	abstract?: bool
	params:   #Params
	outputs?: #Outputs
	status?: #Status
	attributes?: {...}
}
#Component: {
	#Common
	podDisruptive?: bool
	workload:       #Workload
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

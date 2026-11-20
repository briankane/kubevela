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
#Resource: {
	apiVersion: string
	kind:       string
	...
}
#Output: {
	when?:    bool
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
	params: [string]: #Parameter
	outputs?: [string]: #Output
	status?: #Status
	attributes?: {...}
}

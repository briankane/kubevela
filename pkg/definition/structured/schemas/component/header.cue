header: {
	type:        "component"
	description: _def.description
	if _def.alias != _|_ {alias: _def.alias}
	if _def.labels != _|_ {labels: _def.labels}
	if _def.annotations != _|_ {annotations: _def.annotations}
	if _def.extends != _|_ {extends: _def.extends}
	if _def.abstract != _|_ {abstract: _def.abstract}
	attributes: {
		if _def.attributes != _|_ {_def.attributes}
		if _def.podDisruptive != _|_ {podDisruptive: _def.podDisruptive}
		workload: {
			if _def.workload.definition != _|_ {definition: _def.workload.definition}
			if _def.workload.definition == _|_ {definition: {apiVersion: _def.workload.resource.apiVersion, kind: _def.workload.resource.kind}}
			if _def.workload.type != _|_ {type: _def.workload.type}
		}
	}
}

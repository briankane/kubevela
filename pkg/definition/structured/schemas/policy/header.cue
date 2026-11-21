header: {
	type:        "policy"
	description: _def.description
	if _def.alias != _|_ {alias: _def.alias}
	if _def.labels != _|_ {labels: _def.labels}
	if _def.annotations != _|_ {annotations: _def.annotations}
	attributes: {
		if _def.attributes != _|_ {_def.attributes}
		if _def.manageHealthCheck != _|_ {manageHealthCheck: _def.manageHealthCheck}
		if _def.scope != _|_ {scope: _def.scope}
		if _def.global != _|_ {global: _def.global}
		if _def.priority != _|_ {priority: _def.priority}
	}
}

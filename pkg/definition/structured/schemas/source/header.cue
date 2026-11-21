header: {
	type:        "source"
	description: _def.description
	if _def.alias != _|_ {alias: _def.alias}
	if _def.labels != _|_ {labels: _def.labels}
	if _def.annotations != _|_ {annotations: _def.annotations}
	attributes: {
		if _def.attributes != _|_ {_def.attributes}
	}
}

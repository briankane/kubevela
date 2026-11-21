header: {
	type:        "workflow-step"
	description: _def.description
	if _def.alias != _|_ {alias: _def.alias}
	labels: {
		if _def.labels != _|_ {_def.labels}
		if _def.scope != _|_ {scope: _def.scope}
	}
	annotations: {
		if _def.annotations != _|_ {_def.annotations}
		if _def.category != _|_ {category: _def.category}
	}
	attributes: {
		if _def.attributes != _|_ {_def.attributes}
	}
}

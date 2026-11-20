header: {
	type:        "trait"
	description: _def.description
	if _def.alias != _|_ {alias: _def.alias}
	if _def.labels != _|_ {labels: _def.labels}
	if _def.annotations != _|_ {annotations: _def.annotations}
	if _def.extends != _|_ {extends: _def.extends}
	if _def.abstract != _|_ {abstract: _def.abstract}
	attributes: {
		if _def.attributes != _|_ {_def.attributes}
		if _def.podDisruptive != _|_ {podDisruptive: _def.podDisruptive}
		if _def.stage != _|_ {stage: _def.stage}
		if _def.appliesTo != _|_ {appliesToWorkloads: _def.appliesTo}
		if _def.conflictsWith != _|_ {conflictsWith: _def.conflictsWith}
		if _def.workloadRefPath != _|_ {workloadRefPath: _def.workloadRefPath}
	}
}

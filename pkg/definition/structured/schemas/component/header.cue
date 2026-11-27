// A component with no workload definition is the kind of its resource.
header: attributes: workload: {
	if _def.workload.definition == _|_ {definition: {apiVersion: _def.workload.resource.apiVersion, kind: _def.workload.resource.kind}}
}

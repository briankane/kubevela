"nullable": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
	description: "Parameters defaulting to null."
}
template: {
	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name
		if parameter.name != null {
			data: name: parameter.name
		}
	}
	parameter: {
		name:   *null | string
		limits: *null | {...}
	}
}

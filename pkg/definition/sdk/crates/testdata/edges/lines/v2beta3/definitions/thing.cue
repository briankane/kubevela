"thing": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
	description: "The v2beta3 thing."
}
template: {
	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name
		data: line: "v2beta3"
	}
	parameter: {}
}

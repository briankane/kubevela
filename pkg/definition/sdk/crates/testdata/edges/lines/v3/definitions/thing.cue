"thing": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
	description: "The v3 thing."
}
template: {
	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name
		data: line: "v3"
	}
	parameter: {}
}

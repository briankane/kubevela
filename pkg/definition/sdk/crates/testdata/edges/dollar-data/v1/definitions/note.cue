"note": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
	description: "A note."
}
template: {
	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name
		data: text: parameter.text
	}
	parameter: text: *"$HOME" | string
}

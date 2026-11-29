"a-rather-long-definition-name": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
	description: "Installed as a name of 76 characters."
}
template: {
	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name
		data: ok: "yes"
	}
	parameter: {}
}

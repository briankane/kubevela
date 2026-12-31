output: components: [{
	// Named after the install, so that two in one namespace don't clash.
	name: context.install.name
	type: "cache-server"
	properties: memory: parameter.memory
}]

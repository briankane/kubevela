output: components: [{
	name: context.install.name
	type: "cloudnative-pg/v1alpha1/cluster"
	properties: {
		instances:       parameter.servers
		postgresVersion: parameter.version
		storage: {
			size: parameter.disk
			if parameter.storageClass != _|_ {class: parameter.storageClass}
		}
		resources: {
			requests: {cpu: parameter.cpu, memory: "\(parameter.memory)Mi"}
			limits: memory: "\(parameter.memory)Mi"
		}
		parameters: shared_buffers: "\(div(parameter.memory, 4))MB"
		bootstrap: initdb: {
			database: parameter.database
			owner:    parameter.owner
		}
	}
}]

import "vela/definition"

"service-binding": definition.#Trait & {
	description: "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead."
	labels: "ui-hidden": "true"
	appliesTo: ["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"]
	params: envMappings: {
		type: [string]: {
			key?:   string
			secret: string
		}
		required:    true
		description: "The mapping of environment variables to secret"
	}
	patch: spec: template: spec: {
		// +patchKey=name
		containers: [{
			name: context.name
			// +patchKey=name
			env: [for envName, v in params.envMappings.value {
				name: envName
				valueFrom: secretKeyRef: {
					name: v.secret
					key:  *v.key | envName
				}
			}]
		}]
	}
}

import "vela/definition"

scaler: definition.#Trait & {
	description:   "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'."
	podDisruptive: false
	appliesTo: ["deployments.apps", "statefulsets.apps"]
	params: replicas: {type: int, default: 1, description: "Specify the number of workload"}
	// +patchStrategy=retainKeys
	patch: spec: replicas: params.replicas.value
}

import "vela/definition"

// scaler sets how many a workload runs.
scaler: definition.#Trait & {
	description: "Sets how many replicas a web service runs."
	appliesTo: ["deployments.apps"]
	params: replicas: {type: int, default: 1, description: "How many to run"}
	patch: spec: replicas: params.replicas.value
}

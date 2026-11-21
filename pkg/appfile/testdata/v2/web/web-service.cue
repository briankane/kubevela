package web

"web-service": _Web & {
	description: "A web app."
	params: replicas: {type: int, default: 1, optional: true, description: "Pods to run"}
	workload: resource: spec: {
		if params.replicas.value != _|_ {replicas: params.replicas.value}
	}
}

import (
	"list"
	"vela/definition"
	"vela/kube"
)

"apply-object": definition.#WorkflowStep & {
	idempotent:  true
	description: "Apply raw kubernetes objects for your workflow steps"
	category:    "Resource Management"
	params: {
		value: {type: {...}, required: true, description: "Specify Kubernetes native resource object to be applied"}
		environment: {type: string, description: "The project's environment to use, in place of a namespace"}
		cluster: {type: string, default: "", description: "The cluster you want to apply the resource to, default is the current control plane cluster"}
	}
	run: {
		// The environment's namespace and cluster, or those given.
		_place: {
			if params.environment.value == _|_ {
				cluster: params.cluster.value
			}
			if params.environment.value != _|_ {
				let at = [
					if context.project.environments[params.environment.value] != _|_ {context.project.environments[params.environment.value]},
					error("the project has no environment \(params.environment.value)"),
				][0]
				namespace: at.namespace
				cluster: [
					if params.cluster.value == "" && len(at.clusters) == 1 {at.clusters[0]},
					if params.cluster.value == "" {error("environment \(params.environment.value) is on several clusters: set cluster")},
					if list.Contains(at.clusters, params.cluster.value) {params.cluster.value},
					error("environment \(params.environment.value) is not on cluster \(params.cluster.value)"),
				][0]
			}
		}
		apply: kube.#Apply & {
			$params: {
				value:   params.value.value
				cluster: _place.cluster
				if params.environment.value != _|_ {
					value: metadata: namespace: _place.namespace
				}
			}
		}
	}
}

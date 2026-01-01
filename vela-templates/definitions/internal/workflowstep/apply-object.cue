import (
	"list"
	"vela/kube"
)

"apply-object": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Resource Management"
	}
	labels: {}
	description: "Apply raw kubernetes objects for your workflow steps"
}
template: {
	// The environment's namespace and cluster, or those given.
	_place: {
		if parameter.environment == _|_ {
			cluster: parameter.cluster
		}
		if parameter.environment != _|_ {
			let at = [
				if context.project.environments[parameter.environment] != _|_ {context.project.environments[parameter.environment]},
				error("the project has no environment \(parameter.environment)"),
			][0]
			namespace: at.namespace
			cluster: [
				if parameter.cluster == "" && len(at.clusters) == 1 {at.clusters[0]},
				if parameter.cluster == "" {error("environment \(parameter.environment) is on several clusters: set cluster")},
				if list.Contains(at.clusters, parameter.cluster) {parameter.cluster},
				error("environment \(parameter.environment) is not on cluster \(parameter.cluster)"),
			][0]
		}
	}

	apply: kube.#Apply & {
		$params: {
			value:   parameter.value
			cluster: _place.cluster
			if parameter.environment != _|_ {
				value: metadata: namespace: _place.namespace
			}
		}
	}

	parameter: {
		// +usage=Specify Kubernetes native resource object to be applied
		value: {...}
		// +usage=The project's environment to use, in place of a namespace
		environment?: string
		// +usage=The cluster you want to apply the resource to, default is the current control plane cluster
		cluster: *"" | string
	}
}

import (
	"list"
	"vela/kube"
)

"export2config": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Resource Management"
	}
	description: "Export data to specified Kubernetes ConfigMap in your workflow."
}
template: {
	// The environment's namespace and cluster, or those given.
	_place: {
		if parameter.environment == _|_ {
			namespace: [if parameter.namespace != _|_ {parameter.namespace}, context.namespace][0]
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
			value: {
				apiVersion: "v1"
				kind:       "ConfigMap"
				metadata: {
					name:      parameter.configName
					namespace: _place.namespace
				}
				data: parameter.data
			}
			cluster: _place.cluster
		}
	}
	parameter: {
		// +usage=Specify the name of the config map
		configName: string
		// +usage=The project's environment to use, in place of a namespace
		environment?: string
		// +usage=Specify the namespace of the config map
		namespace?: string
		// +usage=Specify the data of config map
		data: {}
		// +usage=Specify the cluster of the config map
		cluster: *"" | string
	}
}

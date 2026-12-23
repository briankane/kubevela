import (
	"list"
	"vela/kube"
)

"read-object": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Resource Management"
	}
	description: "Read Kubernetes objects from cluster for your workflow steps"
}
template: {
	// The environment's namespace and cluster, or those given.
	_place: {
		if parameter.environment == _|_ {
			namespace: parameter.namespace
			cluster:   parameter.cluster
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

	output: kube.#Read & {
		$params: {
			cluster: _place.cluster
			value: {
				apiVersion: parameter.apiVersion
				kind:       parameter.kind
				metadata: {
					name:      parameter.name
					namespace: _place.namespace
				}
			}
		}
	}
	parameter: {
		// +usage=Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'
		apiVersion: *"core.oam.dev/v1beta1" | string
		// +usage=Specify the kind of the object, defaults to Application
		kind: *"Application" | string
		// +usage=Specify the name of the object
		name: string
		// +usage=The project's environment to use, in place of a namespace
		environment?: string
		// +usage=The namespace of the resource you want to read
		namespace: *"default" | string
		// +usage=The cluster you want to apply the resource to, default is the current control plane cluster
		cluster: *"" | string
	}
}

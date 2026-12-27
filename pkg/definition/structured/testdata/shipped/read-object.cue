import (
	"list"
	"vela/definition"
	"vela/kube"
)

"read-object": definition.#WorkflowStep & {
	idempotent:  true
	description: "Read Kubernetes objects from cluster for your workflow steps"
	category:    "Resource Management"
	params: {
		apiVersion: {type: string, default: "core.oam.dev/v1beta1", description: "Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'"}
		kind: {type: string, default: "Application", description: "Specify the kind of the object, defaults to Application"}
		name: {type: string, required: true, description: "Specify the name of the object"}
		environment: {type: string, description: "The project's environment to use, in place of a namespace"}
		namespace: {type: string, default: "default", description: "The namespace of the resource you want to read"}
		cluster: {type: string, default: "", description: "The cluster you want to apply the resource to, default is the current control plane cluster"}
	}
	run: {
		// The environment's namespace and cluster, or those given.
		_place: {
			if params.environment.value == _|_ {
				namespace: params.namespace.value
				cluster:   params.cluster.value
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

		output: kube.#Read & {
			$params: {
				cluster: _place.cluster
				value: {
					apiVersion: params.apiVersion.value
					kind:       params.kind.value
					metadata: {
						name:      params.name.value
						namespace: _place.namespace
					}
				}
			}
		}
	}
}

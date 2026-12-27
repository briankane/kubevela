import (
	"list"
	"vela/kube"
	"vela/builtin"
)

"apply-deployment": {
	alias: ""
	annotations: {}
	description: "Apply deployment with specified image and cmd."
	annotations: {
		"category": "Resource Management"
	}
	labels: {}
	type: "workflow-step"
	attributes: idempotent: true
}

template: {
	// The environment's namespace and cluster, or those given.
	_place: {
		if parameter.environment == _|_ {
			namespace: context.namespace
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

	output: kube.#Apply & {
		$params: {
			cluster: _place.cluster
			value: {
				apiVersion: "apps/v1"
				kind:       "Deployment"
				metadata: {
					name:      context.stepName
					namespace: _place.namespace
				}
				spec: {
					selector: matchLabels: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"
					replicas: parameter.replicas
					template: {
						metadata: labels: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"
						spec: containers: [{
							name:  context.stepName
							image: parameter.image
							if parameter["cmd"] != _|_ {
								command: parameter.cmd
							}
						}]
					}
				}
			}
		}
	}
	// Kubernetes omits readyReplicas while it is zero.
	let readyReplicas = [if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]
	wait: builtin.#ConditionalWait & {
		$params: continue: readyReplicas == parameter.replicas
	}
	parameter: {
		image:    string
		replicas: *1 | int
		cluster:  *"" | string
		// +usage=The project's environment to use, in place of a namespace
		environment?: string
		cmd?: [...string]
	}
}

import (
	"list"
	"vela/definition"
	"vela/kube"
	"vela/builtin"
)

"apply-deployment": definition.#WorkflowStep & {
	idempotent:  true
	description: "Apply deployment with specified image and cmd."
	alias:       ""
	category:    "Resource Management"
	params: {
		image: {type: string, required: true}
		replicas: {type: int, default: 1}
		cluster: {type: string, default: ""}
		environment: {type: string, description: "The project's environment to use, in place of a namespace"}
		cmd: {type: [...string]}
	}
	run: {
		// The environment's namespace and cluster, or those given.
		_place: {
			if params.environment.value == _|_ {
				namespace: context.namespace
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
						replicas: params.replicas.value
						template: {
							metadata: labels: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"
							spec: containers: [{
								name:  context.stepName
								image: params.image.value
								if params.cmd.value != _|_ {
									command: params.cmd.value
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
			$params: continue: readyReplicas == params.replicas.value
		}
	}
}

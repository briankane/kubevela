import (
	"vela/definition"
	"vela/kube"
	"vela/builtin"
)

"apply-deployment": definition.#WorkflowStep & {
	description: "Apply deployment with specified image and cmd."
	alias:       ""
	category:    "Resource Management"
	params: {
		image: {type: string, required: true}
		replicas: {type: int, default: 1}
		cluster: {type: string, default: ""}
		cmd: {type: [...string]}
	}
	run: {
		output: kube.#Apply & {
			$params: {
				cluster: params.cluster.value
				value: {
					apiVersion: "apps/v1"
					kind:       "Deployment"
					metadata: {
						name:      context.stepName
						namespace: context.namespace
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

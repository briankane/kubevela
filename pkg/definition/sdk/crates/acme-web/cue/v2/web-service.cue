import (
	"vela/definition"
	"acme-web/v1/naming"
)

// web-service is v1's, with how many to run.
"web-service": definition.#Component & {
	description: "A web service, named for the team that owns it."
	params: {
		image: {type: string, required: true, description: "Image to run"}
		team: {type: string, default: "platform", description: "The team that owns it"}
		replicas: {type: int, default: 1, description: "How many to run"}
	}
	workload: {
		type: "deployments.apps"
		resource: {
			apiVersion: "apps/v1"
			kind:       "Deployment"
			metadata: labels: {
				"acme.com/owner": _owner.$returns.name
				"acme.com/line":  "v2"
			}
			spec: {
				selector: matchLabels: "app.oam.dev/component": context.name
				template: {
					metadata: labels: "app.oam.dev/component": context.name
					spec: containers: [{
						name:  context.name
						image: params.image.value
					}]
				}
				replicas: params.replicas.value
			}
		}
	}
	_owner: naming.#Name & {$params: {
		team: params.team.value
		app:  context.name
	}}
}

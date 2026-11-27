import (
	"vela/definition"
	"acme-web/v1/naming"
)

// web-service is a Deployment labelled with its owner's name, from the crate's own naming package.
"web-service": definition.#Component & {
	description: "A web service, named for the team that owns it."
	params: {
		image: {type: string, required: true, description: "Image to run"}
		team: {type: string, default: "platform", description: "The team that owns it"}
	}
	workload: {
		type: "deployments.apps"
		resource: {
			apiVersion: "apps/v1"
			kind:       "Deployment"
			metadata: labels: {
				"acme.com/owner": _owner.$returns.name
				"acme.com/line":  "v1"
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
			}
		}
	}
	_owner: naming.#Name & {$params: {
		team: params.team.value
		app:  context.name
	}}
}

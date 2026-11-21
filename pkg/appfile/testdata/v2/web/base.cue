package web

import "vela/definition"

// #Probe is shared by every file.
#Probe: {
	path: string
	port: int
}

// _Web is the mixin every web component extends.
_Web: definition.#Component & {
	params: {
		image: {type: string, required: true, description: "Image to run"}
		port: {type: int & >0 & <65536, default: 8080, description: "Port to serve on"}
		probe: {type: #Probe, description: "Readiness probe"}
	}
	workload: resource: {
		apiVersion: "apps/v1"
		kind:       "Deployment"
		spec: selector: matchLabels: "app.oam.dev/component": context.name
		spec: template: metadata: labels: "app.oam.dev/component": context.name
		spec: template: spec: containers: [{
			name:  context.name
			image: params.image.value
			ports: [{containerPort: params.port.value}]
			if params.probe.value != _|_ {
				readinessProbe: httpGet: params.probe.value
			}
		}]
	}
	status: {
		let ready = *context.output.status.readyReplicas | 0
		healthy: ready > 0
		message: "Ready: \(ready)"
	}
}

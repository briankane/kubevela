import (
	"vela/operation"
)

"roll-blueprint-wave": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Move clusters that plan-blueprint-rollout planned to the new revision, and wait until each is healthy. It fails when one is not in time."
}
template: {
	roll: operation.#RollWave & {
		$params: {
			clusters: parameter.clusters
			timeout:  parameter.timeout
		}
	}

	parameter: {
		// +usage=The clusters, as plan-blueprint-rollout returned them
		clusters: [...string]
		// +usage=How long each cluster has to be healthy
		timeout: *"10m" | string
	}
}

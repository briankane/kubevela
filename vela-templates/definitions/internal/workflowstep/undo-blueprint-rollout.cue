import (
	"vela/operation"
)

"undo-blueprint-rollout": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Put back every cluster this Operation moved to another blueprint revision, and wait until each that is connected is healthy again."
}
template: {
	undo: operation.#UndoRollout & {
		$params: {
			timeout: parameter.timeout
		}
	}

	parameter: {
		// +usage=How long each cluster has to be healthy again
		timeout: *"10m" | string
	}
}

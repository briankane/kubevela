import (
	"vela/operation"
)

"remove-target": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Let the Tenant, Project, addon or Application an Operation removes go, or the component of one leave its cluster, and wait until it is gone. In an OperationTemplate with attach.hook.remove only."
}
template: {
	remove: operation.#RemoveTarget & {
		$params: {}
	}

	parameter: {}
}

import (
	"vela/operation"
)

"migrate-component": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Apply the component an Operation migrates as the type it moves to, and wait for it to be healthy. In an OperationTemplate with attach.hook.migrate only."
}
template: {
	migrate: operation.#MigrateComponent & {
		$params: {}
	}

	parameter: {}
}

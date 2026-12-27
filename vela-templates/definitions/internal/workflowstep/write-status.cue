import (
	"vela/operation"
)

"write-status": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Record something about what an Operation runs against, such as when it was last backed up, in its Application's status. In an OperationTemplate only."
}
template: {
	write: operation.#WriteStatus & {
		$params: patch: parameter.patch
	}

	parameter: {
		// +usage=What to record, merged into what is there. A field set to null is taken out. Never put a credential here: whoever can read the Application can read it
		patch: {...}
	}
}

import (
	"vela/operation"
)

"application-workflow": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Suspend, resume, restart, terminate or roll back the workflow of the Application an Operation runs against. In an OperationTemplate only."
}
template: {
	control: operation.#ControlWorkflow & {
		$params: parameter
	}

	parameter: {
		// +usage=What to do. A rollback puts the Application back to its last revision that succeeded, or to the one given
		action: "suspend" | "resume" | "restart" | "terminate" | "rollback"
		// +usage=The step to suspend, resume or restart from. The whole workflow, if left out or empty
		step?: string
		// +usage=The revision to roll back to, by its name or number, such as v3. The last that succeeded, if left out or empty
		revision?: string
	}
}

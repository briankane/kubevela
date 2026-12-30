import "vela/test"

"asks for the action": test.#WorkflowStepExec & {
	definition: "application-workflow"
	parameter: action: "suspend"
	mocks: "vela/operation": "#ControlWorkflow": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#ControlWorkflow": [{$params: action: "suspend"}]
	}
}

"passes the step to restart from": test.#WorkflowStepExec & {
	definition: "application-workflow"
	parameter: {action: "restart", step: "deploy"}
	mocks: "vela/operation": "#ControlWorkflow": {}
	expect: calls: "vela/operation": "#ControlWorkflow": [{$params: {action: "restart", step: "deploy"}}]
}

"passes the step to resume": test.#WorkflowStepExec & {
	definition: "application-workflow"
	parameter: {action: "resume", step: "gate"}
	mocks: "vela/operation": "#ControlWorkflow": {}
	expect: calls: "vela/operation": "#ControlWorkflow": [{$params: {action: "resume", step: "gate"}}]
}

"passes the revision to roll back to": test.#WorkflowStepExec & {
	definition: "application-workflow"
	parameter: {action: "rollback", revision: "v3"}
	mocks: "vela/operation": "#ControlWorkflow": {}
	expect: calls: "vela/operation": "#ControlWorkflow": [{$params: {action: "rollback", revision: "v3"}}]
}

"an unknown action is refused": test.#WorkflowStepExec & {
	definition: "application-workflow"
	parameter: action: "delete"
	expect: phase: "failed"
}

"an action is required": test.#WorkflowStepExec & {
	definition: "application-workflow"
	parameter: {}
	expect: phase: "failed"
}

import "vela/test"

"has the target go": test.#WorkflowStepExec & {
	definition: "remove-target"
	parameter: {}
	mocks: "vela/operation": "#RemoveTarget": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#RemoveTarget": [{$params: {}}]
	}
}

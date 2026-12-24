import "vela/test"

"puts back what was moved": test.#WorkflowStepExec & {
	definition: "undo-blueprint-rollout"
	parameter: timeout: "5m"
	mocks: "vela/operation": "#UndoRollout": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#UndoRollout": [{$params: timeout: "5m"}]
	}
}

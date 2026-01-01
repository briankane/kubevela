import "vela/test"

"puts back what was moved": test.#WorkflowStepExec & {
	definition: "undo-rollout"
	parameter: timeout: "5m"
	mocks: "vela/fleet": "#UndoRollout": {}
	expect: {
		phase: "succeeded"
		calls: "vela/fleet": "#UndoRollout": [{$params: timeout: "5m"}]
	}
}

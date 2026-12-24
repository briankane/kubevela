import "vela/test"

"puts back what was moved": test.#WorkflowStepExec & {
	definition: "undo-rollout"
	parameter: timeout: "5m"
	mocks: "vela/clusterrollout": "#UndoRollout": {}
	expect: {
		phase: "succeeded"
		calls: "vela/clusterrollout": "#UndoRollout": [{$params: timeout: "5m"}]
	}
}

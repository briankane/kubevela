import "vela/test"

"has the new version rolled out": test.#WorkflowStepExec & {
	definition: "upgrade-target"
	parameter: {}
	mocks: "vela/operation": "#UpgradeTarget": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#UpgradeTarget": [{$params: {}}]
	}
}

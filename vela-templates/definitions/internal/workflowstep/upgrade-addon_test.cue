import "vela/test"

"has the new version rolled out": test.#WorkflowStepExec & {
	definition: "upgrade-addon"
	parameter: {}
	mocks: "vela/operation": "#UpgradeAddon": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#UpgradeAddon": [{$params: {}}]
	}
}

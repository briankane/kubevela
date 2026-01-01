import "vela/test"

"has the component applied": test.#WorkflowStepExec & {
	definition: "migrate-component"
	parameter: {}
	mocks: "vela/operation": "#MigrateComponent": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#MigrateComponent": [{$params: {}}]
	}
}

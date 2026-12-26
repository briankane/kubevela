import "vela/test"

"records the patch": test.#WorkflowStepExec & {
	definition: "write-status"
	parameter: patch: lastBackup: {status: "success", size: 3}
	mocks: "vela/operation": "#WriteStatus": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#WriteStatus": [{$params: patch: lastBackup: {status: "success", size: 3}}]
	}
}

"takes a field out": test.#WorkflowStepExec & {
	definition: "write-status"
	parameter: patch: lastBackup: null
	mocks: "vela/operation": "#WriteStatus": {}
	expect: calls: "vela/operation": "#WriteStatus": [{$params: patch: lastBackup: null}]
}

"a patch is required": test.#WorkflowStepExec & {
	definition: "write-status"
	parameter: {}
	expect: phase: "failed"
}

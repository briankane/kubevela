import "vela/test"

"moves the clusters it is given": test.#WorkflowStepExec & {
	definition: "roll-blueprint-wave"
	parameter: clusters: ["eu-1", "eu-2"]
	mocks: "vela/operation": "#RollWave": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#RollWave": [{$params: {clusters: ["eu-1", "eu-2"], timeout: "10m"}}]
	}
}

"gives each cluster the time it is told to": test.#WorkflowStepExec & {
	definition: "roll-blueprint-wave"
	parameter: {
		clusters: ["eu-1"]
		timeout: "30m"
	}
	mocks: "vela/operation": "#RollWave": {}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#RollWave": [{$params: {clusters: ["eu-1"], timeout: "30m"}}]
	}
}

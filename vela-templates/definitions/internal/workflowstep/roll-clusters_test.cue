import "vela/test"

"moves every cluster at once": test.#WorkflowStepExec & {
	definition: "roll-clusters"
	parameter: {}
	mocks: "vela/clusterrollout": "#RollClusters": {}
	expect: {
		phase: "succeeded"
		calls: "vela/clusterrollout": "#RollClusters": [{$params: timeout: "10m"}]
	}
}

"moves some, a few at a time": test.#WorkflowStepExec & {
	definition: "roll-clusters"
	parameter: {
		matchLabels: tier: "prod"
		maxClusters: 10
		batchSize:   2
		timeout:     "30m"
	}
	mocks: "vela/clusterrollout": "#RollClusters": {}
	expect: {
		phase: "succeeded"
		calls: "vela/clusterrollout": "#RollClusters": [{$params: {matchLabels: tier: "prod", maxClusters: 10, batchSize: 2, timeout: "30m"}}]
	}
}

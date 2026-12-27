import "vela/test"

"moves every cluster at once": test.#WorkflowStepExec & {
	definition: "roll-clusters"
	parameter: {}
	mocks: "vela/fleet": "#RollClusters": {}
	expect: {
		phase: "succeeded"
		calls: "vela/fleet": "#RollClusters": [{$params: {timeout: "10m", healthyFor?: _|_, batchSize?: _|_, maxClusters?: _|_, matchLabels?: _|_}}]
	}
}

"moves some, a few at a time": test.#WorkflowStepExec & {
	definition: "roll-clusters"
	parameter: {
		matchLabels: tier: "prod"
		maxClusters: 10
		batchSize:   2
		timeout:     "30m"
		healthyFor:  "5m"
	}
	mocks: "vela/fleet": "#RollClusters": {}
	expect: {
		phase: "succeeded"
		calls: "vela/fleet": "#RollClusters": [{$params: {matchLabels: tier: "prod", maxClusters: 10, batchSize: 2, timeout: "30m", healthyFor: "5m"}}]
	}
}

import "vela/test"

"rolls a blueprint out to every cluster": test.#WorkflowStepExec & {
	definition: "start-cluster-rollout"
	parameter: blueprint: "standard"
	mocks: "vela/fleet": "#RunRollout": {}
	expect: {
		phase: "succeeded"
		calls: "vela/fleet": "#RunRollout": [{$params: {blueprint: "standard", name?: _|_, revision?: _|_, strategy?: _|_, matchLabels?: _|_, breakRequirements?: _|_}}]
	}
}

"passes on what to roll out, where and how": test.#WorkflowStepExec & {
	definition: "start-cluster-rollout"
	parameter: {
		blueprint: "standard"
		revision:  "standard-v2.0.0"
		strategy:  "canary"
		matchLabels: region: "eu"
		breakRequirements: true
	}
	mocks: "vela/fleet": "#RunRollout": {}
	expect: {
		phase: "succeeded"
		calls: "vela/fleet": "#RunRollout": [{$params: {blueprint: "standard", revision: "standard-v2.0.0", strategy: "canary", matchLabels: region: "eu", breakRequirements: true}}]
	}
}

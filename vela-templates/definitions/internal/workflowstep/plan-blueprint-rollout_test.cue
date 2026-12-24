import "vela/test"

"plans the waves it is given": test.#WorkflowStepExec & {
	definition: "plan-blueprint-rollout"
	parameter: {blueprint: "standard", waves: [{name: "canary", matchLabels: tier: "canary", maxClusters: 1}, {name: "rest"}]}
	mocks: "vela/operation": "#PlanRollout": {$returns: {revision: "standard-v2.0.0", waves: []}}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#PlanRollout": [{$params: {blueprint: "standard", waves: [{name: "canary", matchLabels: tier: "canary", maxClusters: 1}, {name: "rest"}]}}]
	}
}
"asks for the revision it is given": test.#WorkflowStepExec & {
	definition: "plan-blueprint-rollout"
	parameter: {blueprint: "standard", revision: "standard-v1.0.0", waves: [{name: "all"}]}
	mocks: "vela/operation": "#PlanRollout": {$returns: {revision: "standard-v1.0.0", waves: []}}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#PlanRollout": [{$params: {blueprint: "standard", revision: "standard-v1.0.0", waves: [{name: "all"}]}}]
	}
}

import "vela/test"

"creates a rollout and waits for it": test.#WorkflowStepExec & {
	definition: "start-cluster-rollout"
	parameter: blueprint: "standard"
	mocks: "vela/kube": "#Apply": {}
	expect: {
		phase:   "running"
		message: =~"^ClusterRollout test-app-.+ is Pending"
		calls: "vela/kube": "#Apply": [{$params: value: {
			kind: "ClusterRollout"
			metadata: name: =~"^test-app-.+"
			spec: {
				targetBlueprint: {name: "standard", revision?: _|_}
				strategyRef?:     _|_
				clusterSelector?: _|_
			}
		}}]
	}
}

"passes on what to roll out, where and how": test.#WorkflowStepExec & {
	definition: "start-cluster-rollout"
	parameter: {
		blueprint: "standard"
		revision:  "standard-v2.0.0"
		strategy:  "canary"
		matchLabels: region: "eu"
	}
	mocks: "vela/kube": "#Apply": $returns: value: status: {phase: "Progressing", message: "step canary: 0 on standard-v2.0.0"}
	expect: {
		phase:   "running"
		message: =~"is Progressing: step canary: 0 on standard-v2.0.0"
		calls: "vela/kube": "#Apply": [{$params: value: spec: {
			targetBlueprint: {name: "standard", revision: "standard-v2.0.0"}
			strategyRef: name: "canary"
			clusterSelector: matchLabels: region: "eu"
		}}]
	}
}

"is done when the rollout is": test.#WorkflowStepExec & {
	definition: "start-cluster-rollout"
	parameter: blueprint: "standard"
	mocks: "vela/kube": "#Apply": $returns: value: status: {phase: "Succeeded", message: "3 clusters moved to standard-v2.0.0"}
	expect: {
		phase:   "succeeded"
		message: =~"is Succeeded: 3 clusters moved"
	}
}

"fails when the rollout does": test.#WorkflowStepExec & {
	definition: "start-cluster-rollout"
	parameter: blueprint: "standard"
	mocks: "vela/kube": "#Apply": $returns: value: status: {phase: "Failed", message: "bob ended it"}
	expect: {
		phase:   "failed"
		message: =~"is Failed: bob ended it"
	}
}

"fails when what was moved is put back": test.#WorkflowStepExec & {
	definition: "start-cluster-rollout"
	parameter: blueprint: "standard"
	mocks: "vela/kube": "#Apply": $returns: value: status: {phase: "RolledBack", message: "3 clusters put back"}
	expect: {
		phase:   "failed"
		message: =~"is RolledBack: 3 clusters put back"
	}
}
